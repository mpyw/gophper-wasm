//go:build !arm64 && !amd64

package p70

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p69"
	"math"
	"unsafe"
)

func Fn518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, ah, bd, H, be, bf, I, ai, bg, J, bh, bi, u, aj, bj int32
	var bk, bl, bm, ak, bn, bo, bp, bq, br, bs, bt, K, bu, bv, bw, bx int32
	var v, by, bz, w, bA, bB, al, d, am, bC, an, ao, ap, aq, bD, ar int32
	var j, bE, as, bF, at, h, au, bG, av, aw, o, ax, ay, bH, az, aA int32
	var aB, bI, bJ, aC, x, aD, bK, aE, bL, aF, y, p, bM, bN, bO, aG int32
	var bP, bQ, bR, bS, k, aH, bT, l, bU, bV, bW, L, bX, bY, bZ, b0 int32
	var e, b1, b2, aI, q, z, b3, b4, b5, f, b6, b7, b8, b9, ca, cb int32
	var cc, aJ, cd, ce, cf, cg, aK, ch, aL, ci, cj, r, ck, N, cl, cm int32
	var cn, co, cp, cq, aM, cr, cs, ct, cu, cv, O, cw, cx, cy, cz, cA int32
	var cB, aN, cC, cD, cE, cF, cG, P, cH, cI, cJ, cK, cL, cM, aO, cN int32
	var cO, cP, cQ, cR, Q, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var R, c3, S, c4, c5, T, c6, aP, c7, aQ, U, c8, c9, da, db, aR int32
	var dc, dd, de, df, dg, dh, di, aS, dj, dk, dl, A, dm, dn, do, aT int32
	var V, dp, W, dq, dr, aU, ds, aV, dt, i, aW, du, dv, dw, dx, X int32
	var dy, dz, dA, dB, Y, dC, dD, dE, B, aX, aY, dF, dG, Z, dH, aZ int32
	var aa, a0, dI, dJ, dK, dL, a1, dM, C, dN, dO, a2, dP, dQ, dR, dS int32
	var dT, dU, dV, c, dW, dX, dY, ab, dZ, D, a3, a4, ac, n, ad, s int32
	var a5, ae, a6, a7, E, F, a8, a9, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, t, G, ea, af, eb, ba, ag, bb, ec, ed, ee, ef, g int32
	var eg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bv, bQ, bV, bY, cp, cs, cA, cD, cL, cO, cW, cY, c0, da, dd
	_, _, _, _, _, _ = dh, dk, dw, dz, dU, dX
	bc = m.G0
	b = bc - 4192
	m.G0 = b
	if l1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 25528960
	u = 8623815
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	aj = Fn554(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	bk = Fn14696(m, aj, 25528960)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto D
	}
E:
	ak = Fn554(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bp = Fn14696(m, ak, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = Fn15030(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	K = Fn14691(m, br, 0, 8831683)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn15031(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
	bx = Fn28022(m, K)
	a = m.M
	v = 0
	by = Fn447(m, K, bx, b - -64, v, v, v, 8831683, v)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto j
	}
	w = Fn14348(m, b - -64, 8623239)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	bB = m.G0
	al = 512
	d = bB - al
	m.G0 = d
	am = Fn14313(m, w, d, al)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if am <= 0 {
		goto d
	}
	an = am
	ao = 0
G:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(an+d-1))) = uint8(ap)
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if uint32(aq) <= 127 {
		goto H
	}
	ar = ap
I:
	if ar == 0 {
		goto d
	}
	j = d
J:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if uint32(bE-48) < 10 {
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as == 46 {
		goto t
	}
	if as == 0 {
		goto u
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bF)
	at = j
K:
	h = at + 1
	au = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if uint32(au) <= 127 {
		goto L
	}
	av = 0
M:
	if av != 0 {
		at = h
		goto K
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aw == 0 {
		goto u
	}
	o = h
	ax = aw
N:
	ay = base.I32_extend8_s(ax)
	if uint32(ay) <= 127 {
		goto O
	}
	az = 0
P:
	if az != 0 {
		goto Q
	}
	aA = o + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB != 0 {
		o = aA
		ax = aB
		goto N
	}
	y = h
	p = 0
k:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bM == 0 {
		goto d
	}
	bN = Fn16147(m, d, y, p)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto d
	}
	aG = Fn14313(m, w, d, 512)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 0 < aG {
		an = aG
		ao = p
		goto G
	}
d:
	m.G0 = d + 512
	bQ = Fn14297(m, w)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn446(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
j:
	k = -1
	aH = 0
	bT = m.G0
	l = bT - 32
	m.G0 = l
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = Fn15030(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	L = Fn14691(m, bU, 0, 8654021)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn15031(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if L == 0 {
		r = aH
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn14690(m, b0, L)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if e != 0 {
		goto R
	}
	Fn446(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	Fn8929(m, 0, 2, 8566249, l)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	r = -1
e:
	m.G0 = l + 32
	if r == -1 {
		g = k
		goto b
	}
	if l1 == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = Fn11258(m, ck, 8765680, 10)
	a = m.M
	if N == 0 {
		goto l
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if cl != 6 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cm + 16
S:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = Fn11258(m, cv, 8526955, 15)
	a = m.M
	if O == 0 {
		goto m
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if cw != 6 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cx + 16
T:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = Fn11258(m, cG, 8526800, 14)
	a = m.M
	if P == 0 {
		goto n
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if cH != 6 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cI + 16
U:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn11258(m, cR, 8507722, 16)
	a = m.M
	if Q == 0 {
		goto o
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if cS != 4 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cT
V:
	R = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = Fn11258(m, c3, 8808562, 16)
	a = m.M
	if S == R {
		T = R
		goto v
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if c4 != 4 {
		T = R
		goto v
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = c5
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = Fn11258(m, c6, 8406846, 11)
	a = m.M
	if aP == 0 {
		goto w
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	aQ = base.B2i32(c7 == 3)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aQ
	U = 0
	if l1 == U {
		i = U
		goto c
	}
	if aQ == 0 {
		i = U
		goto c
	}
W:
	V = 0
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn11258(m, dp, 8607533, 18)
	a = m.M
	if W == V {
		i = V
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if dq != 4 {
		i = V
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = Fn548(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if aU != 0 {
		i = aU
		goto c
	}
	aV = 0
	Fn8929(m, aV, 2, 8408602, aV)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	g = k
b:
	m.G0 = b + 4192
	return g
C:
	ah = 25528960
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn11258(m, bd, 8766550, 6)
	a = m.M
	if H == 0 {
		I = ah
		goto x
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if be != 6 {
		I = ah
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	I = bf + 16
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	ai = 8623815
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn11258(m, bg, 8825127, 19)
	a = m.M
	if J == 0 {
		u = ai
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if bh != 6 {
		u = ai
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	u = bi + 16
	goto i
a:
	return 0
D:
	Fn446(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto E
F:
	g = -1
	goto b
H:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[0]))))
	ar = base.B2i32(7&bD != 0)
	goto I
t:
	j = j + 1
	goto J
u:
	y = 0
	p = ao
	goto k
L:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[0]))))
	av = base.B2i32(8&bG != 0)
	goto M
Q:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bI == 0 {
		goto X
	}
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bJ)
	aC = o
Y:
	x = aC + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if uint32(aD) <= 127 {
		goto Z
	}
	aE = 0
aa:
	if aE != 0 {
		aC = x
		goto Y
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bL != 0 {
		goto ab
	}
	aF = 0
ac:
	y = h
	p = aF
	goto k
O:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[0]))))
	az = base.B2i32(8&bH != 0)
	goto P
X:
	y = h
	p = 0
	goto k
Z:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[0]))))
	aE = base.B2i32(8&bK != 0)
	goto aa
ab:
	aF = x
	goto ac
R:
	if e == 0 {
		goto ad
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = b2
ae:
	if aI <= 0 {
		r = aH
		goto e
	}
	q = 0
af:
	z = 0
	if e == z {
		f = z
		goto p
	}
	if q < 0 {
		f = z
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 <= q {
		f = z
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+q<<2)))
	f = b5
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b7 = Fn16139(m, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = Fn16140(m, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = Fn16147(m, cc, aJ, aJ)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto q
	}
	Fn446(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = eg
	Fn8929(m, 0, 2, 8560222, l+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	r = -1
	goto e
ad:
	aI = -1
	goto ae
ag:
	r = 0
	goto e
q:
	aK = q + 1
	if e == 0 {
		goto ah
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = ch
ai:
	if aK < aL {
		q = aK
		goto af
	}
	goto ag
ah:
	aL = -1
	goto ai
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW != 0 {
		Y = aW
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = Fn15030(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	X = Fn14691(m, dv, du, 8886178)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = Fn15031(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X
	if X != 0 {
		Y = X
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = dB
aj:
	if aX == 0 {
		goto ak
	}
al:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == 0 {
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = 0
	if b+4160 != 0 {
		goto am
	}
an:
	if b+4160 != 0 {
		goto ao
	}
ap:
	dI = Fn16603(m, aZ, b+4160, Z, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto z
	}
	Fn446(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8653962
	Fn8929(m, 0, 2, 8567505, b+48)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g = k
	goto b
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	da = Fn15030(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aR = Fn14691(m, c9, c8, 8407665)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = Fn15031(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if aR == 0 {
		goto aq
	}
	A = aR
ar:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dm != 110 {
		goto f
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if dn != 111 {
		goto f
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if do != 0 {
		goto f
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aT
	i = aT
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto w
o:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 0
	cW = Fn15030(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn14692(m, cV, cU, 8507739, b+4160)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn15031(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c2
	if l1 == 0 {
		goto as
	}
	goto V
n:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cL = Fn15030(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aO = Fn14691(m, cK, cJ, 8526800)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn15031(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aO
	if aO == 0 {
		goto at
	}
au:
	if l1 == 0 {
		goto o
	}
	goto U
m:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cA = Fn15030(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aN = Fn14691(m, cz, cy, 8526955)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn15031(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aN
	if aN == 0 {
		goto av
	}
aw:
	if l1 == 0 {
		goto n
	}
	goto T
l:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = Fn15030(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aM = Fn14691(m, co, cn, 8886178)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn15031(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aM
	if aM == 0 {
		goto ax
	}
ay:
	if l1 == 0 {
		goto m
	}
	goto S
ax:
	Fn446(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ay
av:
	Fn446(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aw
at:
	Fn446(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto au
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	if l1 != 0 {
		goto W
	}
	i = 0
	goto c
aq:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = Fn15030(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aS = Fn14691(m, dg, df, 8406846)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn15031(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if aS == 0 {
		goto f
	}
	A = aS
	goto ar
y:
	dC = Fn28015(m, Y, 8710982)
	a = m.M
	if dC != 0 {
		goto az
	}
	B = 23441676
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	aX = B
	goto aj
az:
	dD = Fn544(m, Y)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	B = dD
	goto aA
ak:
	aY = Fn544(m, 9202537)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	Fn446(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto al
z:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a1
	if l1 == a1 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn11258(m, dM, 8825274, 10)
	a = m.M
	if C == 0 {
		goto g
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if dN != 6 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = Fn16139(m, dO+16)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a2
	if a2 != 0 {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ + 16
	Fn8929(m, 0, 2, 8568095, b+32)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	g = k
	goto b
am:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 25510864
	goto ap
g:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dU = Fn15030(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	c = Fn14691(m, dT, dS, 8720688)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = Fn15031(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if c == 0 {
		goto A
	}
	ab = 0
	dZ = m.G0
	D = dZ - 16
	m.G0 = D
	a3 = 9159571
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4 == 0 {
		goto aB
	}
	ac = c + 1
	n = a3
	ad = 4
	s = a4
aC:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if s != a5 {
		E = n
		F = s
		goto r
	}
	if a5 == 0 {
		E = n
		F = s
		goto r
	}
	if ad == 0 {
		E = n
		F = s
		goto r
	}
	ae = 1
	a6 = n + ae
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a7 != 0 {
		ac = ac + ae
		n = a6
		ad = ad - ae
		s = a7
		goto aC
	}
	E = a6
	F = 0
r:
	a8 = E
	a9 = F
aD:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if a9-d0 == 0 {
		goto aE
	}
	d6 = Fn28015(m, c, 8581338)
	a = m.M
	if d6 == 0 {
		goto aF
	}
	d7 = Fn28015(m, c, 8417103)
	a = m.M
	if d7 == 0 {
		goto aG
	}
	d8 = Fn28015(m, c, 8402051)
	a = m.M
	if d8 == 0 {
		goto aH
	}
	d9 = Fn28015(m, c, 8472840)
	a = m.M
	if d9 != 0 {
		G = ab
		goto s
	}
	t = -1
h:
	*(*int32)(unsafe.Add(a, _consts[9])) = t
	G = 1
s:
	m.G0 = D + 16
	if G != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8929(m, 0, 2, 8567104, b+16)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	g = k
	goto b
A:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if af == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 0
	if b+4160 != 0 {
		goto aI
	}
aJ:
	if b+4160 != 0 {
		goto aK
	}
aL:
	ec = Fn16603(m, ba, b+4160, af, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		goto B
	}
	Fn446(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = 8653954
	Fn8929(m, 0, 2, 8567505, b)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g = k
	goto b
aB:
	a8 = a3
	a9 = 0
	goto aD
aE:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if d1 == 0 {
		G = ab
		goto s
	}
	d2 = Fn28006(m, c+5, D+12, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d5 == 0 {
		t = d2
		goto h
	}
	G = ab
	goto s
aF:
	t = -10241
	goto h
aG:
	t = -5
	goto h
aH:
	t = 8192
	goto h
B:
	g = 0
	goto b
aI:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 25510864
	goto aL
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, cl, c, cm, bl, g, cn, co, cp, cq, bm, cr, d, cs, t, ct int32
	var cu, aR, cv, at, bn, bo, bp, aS, bq, br, bs, bt, cw, bu, bv, bw int32
	var b, R, S, aT, aU, bx, cx, T, cy, cz, by, cA, cB, aV, aW, U int32
	var bz, j, bA, u, bB, F, v, bC, bD, V, cC, aX, cD, au, cE, av int32
	var cF, aY, aZ, bE, cG, cH, a0, p, y, G, bF, bG, W, cI, a1, cJ int32
	var aw, cK, ax, cL, a2, a3, bH, cM, cN, a4, bI, bJ, bK, z, A, B int32
	var C, bL, bM, a5, a6, bN, H, a7, q, X, cO, cP, cQ, I, cR, cS int32
	var J, cT, cU, bO, bP, cV, cW, h, Y, ay, a8, az, cX, bQ, cY, bR int32
	var cZ, bS, Z, r, a9, aa, bT, ab, bU, ac, w, ad, ae, bV, bW, af int32
	var c0, ba, c1, aA, c2, aB, c3, aC, bb, bX, bc, c4, bd, K, ag, bY int32
	var c5, ah, ai, aD, aE, c6, bZ, D, aj, e, c7, b0, c8, c9, aF, da int32
	var b1, b2, b3, db, be, b4, dc, b5, b6, bf, dd, de, aG, df, dg, dh int32
	var aH, aI, bg, aJ, ak, aK, aL, al, aM, am, an, x, bh, bi, f, aN int32
	var ao, bj, ap, aq, di, dj, bk, k, dk, dl, ar, dm, dn, L, do, b7 int32
	var b8, b9, ca, dp, dq, aO, dr, N, cb, ds, E, aP, O, P, Q, cc int32
	var aQ, as, dt, du, cd, ce, cf, cg, ch, ci, dv, l, i, n, o, dw int32
	var dx, cj, ck int32
	_, _, _ = cE, cK, c2
	s = 0
	cl = m.G0
	c = cl - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[10])) = s
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = cm + 1
	g = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if g != 0 {
		goto m
	}
	if 32 < uint32(bl) {
		goto m
	}
	cn = 1
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	d = co
B:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = d + 56
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, _consts[13]))
	aR = Fn629(m, ct, l2, l3, 0, (cs^-1)<<11&1073741824, d, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if aR < 0 {
		goto n
	}
	if l5 == 0 {
		goto n
	}
	at = l4 + 16
	bn = l5
	bo = s
	bp = s
	aS = aR
	bq = s
	br = s
	bs = l2
C:
	if aS == 0 {
		goto D
	}
	bu = aS
E:
	bv = bn
	bw = bo
	b = bp
	R = bu
	S = bq
	aT = br
	aU = bs
F:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(cx) < uint32(bx) {
		goto G
	}
	if l6 != 0 {
		goto H
	}
	aV = bx
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	U = at + aW
	bz = S - bw + aV
	if aW == 0 {
		goto J
	}
	j = at
	bA = 0
	u = bz
	bB = 1
K:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F == 92 {
		goto o
	}
	if F == 36 {
		goto o
	}
	z = j
	A = F
	B = u
	C = bB
c:
	bL = z
	bM = A
	a5 = B + 1
	a6 = C
L:
	bN = bL + 1
	if uint32(bN) < uint32(U) {
		j = bN
		bA = bM
		u = a5
		bB = a6
		goto K
	}
	H = a5
	a7 = a6
p:
	if uint32(H) < uint32(aT) {
		h = b
		Y = aT
		goto f
	}
	if 2147483636 <= uint32(H) {
		goto M
	}
	q = H << 1
	if b == 0 {
		goto N
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cP&64 != 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if cQ != 1 {
		goto q
	}
	I = Fn9507(m, b, 1, q, 24)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if I == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	cS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cS & -513
	h = I
	Y = q
f:
	ay = l2 + aV - aU
	if 0 < ay {
		goto O
	}
	a8 = S
P:
	az = h + a8 + 16
	if a7&1 == 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bQ = cX + 1
	if bQ != 0 {
		goto R
	}
S:
	cY = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bZ = cY
T:
	D = bv - 1
	aj = bZ + a8
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e != c7 {
		goto U
	}
	b0 = l2 + e
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, _consts[13]))
	aF = Fn629(m, c8, l2, l3, e, -1073741816, d, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	b1 = 0
	if D != 0 {
		goto V
	}
	b2 = b1
W:
	if b2 != 0 {
		bv = D
		bw = e
		b = h
		R = aF
		S = aj
		aT = Y
		aU = b0
		goto F
	}
	if D != 0 {
		goto X
	}
	b3 = 0
Y:
	if b3 != 0 {
		E = h
		aP = aF
		O = d
		P = c
		Q = g
		goto g
	}
	if uint32(l3) <= uint32(e) {
		x = l1
		bh = l3
		bi = e
		f = h
		aN = aj
		ao = d
		bj = b0
		ap = c
		aq = g
		goto h
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if db&8 != 0 {
		goto Z
	}
	b5 = 1
aa:
	b6 = e + b5
ab:
	bf = l2 + e
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = Fn629(m, dd, l2, l3, b6, 1073741824, d, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if aG < 0 {
		aH = l1
		aI = l3
		bg = D
		aJ = e
		ak = h
		aK = aG
		aL = aj
		al = d
		aM = bf
		am = c
		an = g
		goto i
	}
	if D == 0 {
		aH = l1
		aI = l3
		bg = D
		aJ = e
		ak = h
		aK = aG
		aL = aj
		al = d
		aM = bf
		am = c
		an = g
		goto i
	}
	bn = D
	bo = e
	bp = h
	aS = aG
	bq = aj
	br = Y
	bs = bf
	goto C
s:
	m.G0 = ck + 16
	return cj
m:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	bm = Fn626(m, cp, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if bm != 0 {
		d = bm
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 1
	cj = 0
	ck = c
	goto s
a:
	return 0
b:
	dw = *(*int32)(unsafe.Add(a, _consts[12]))
	if dw != i {
		goto ac
	}
t:
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(o)
	cj = l
	ck = n
	goto s
u:
	Fn9443(m, cf)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	l = ce
	i = cg
	n = ch
	o = ci
	goto b
g:
	switch aP + 53 {
	case 0:
		goto ad
	default:
	case 6:
		aQ = 2
		goto j
	case 17:
		goto ae
	}
	if uint32(aP+23) < 21 {
		goto af
	}
	cc = 1
ag:
	aQ = cc
j:
	*(*int32)(unsafe.Add(a, _consts[10])) = aQ
	as = 0
	if E == as {
		l = as
		i = O
		n = P
		o = Q
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if dt&64 != 0 {
		l = as
		i = O
		n = P
		o = Q
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	cd = du - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		l = as
		i = O
		n = P
		o = Q
		goto b
	}
	ce = as
	cf = E
	cg = O
	ch = P
	ci = Q
	goto u
h:
	if x == 0 {
		goto v
	}
	if f != 0 {
		goto v
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if di&64 != 0 {
		l = x
		i = ao
		n = ap
		o = aq
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dj + 1
	l = x
	i = ao
	n = ap
	o = aq
	goto b
i:
	if aK == -1 {
		x = aH
		bh = aI
		bi = aJ
		f = ak
		aN = aL
		ao = al
		bj = aM
		ap = am
		aq = an
		goto h
	}
	if bg != 0 {
		E = ak
		aP = aK
		O = al
		P = am
		Q = an
		goto g
	}
	x = aH
	bh = aI
	bi = aJ
	f = ak
	aN = aL
	ao = al
	bj = aM
	ap = am
	aq = an
	goto h
n:
	aH = l1
	aI = l3
	bg = l5
	aJ = s
	ak = s
	aK = aR
	aL = s
	al = d
	aM = l2
	am = c
	an = g
	goto i
d:
	E = 0
	aP = R
	O = d
	P = c
	Q = g
	goto g
ah:
	Fn9443(m, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	Fn11874(m, 1, 9229755, c)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bt = 0
	Fn8929(m, bt, 8, 8536016, bt)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bu = bl
	goto E
G:
	*(*int32)(unsafe.Add(a, _consts[10])) = 1
	T = 0
	if b == T {
		l = T
		i = d
		n = c
		o = g
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cy&64 != 0 {
		l = T
		i = d
		n = c
		o = g
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	by = cz - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	if by == 0 {
		ce = T
		cf = b
		cg = d
		ch = c
		ci = g
		goto u
	}
	l = T
	i = d
	n = c
	o = g
	goto b
H:
	cA = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cA + 1
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	aV = cB
	goto I
J:
	H = bz
	a7 = 1
	goto p
o:
	if bA&255 == 92 {
		goto ai
	}
	v = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bC == v {
		goto aj
	}
	bD = base.B2i32(F != 36) | base.B2i32(bC != 123)
	if bD != 0 {
		goto ak
	}
	V = j + 1
al:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	aX = (cC - 48) & 255
	if 9 < uint32(aX) {
		goto am
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	au = cD - 48
	cE = base.B2i32(uint32(au&255) < 10)
	if uint32(au&255) < 10 {
		goto an
	}
	av = V + 2
ao:
	if bD != 0 {
		goto ap
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cF != 125 {
		bJ = j
		bK = u
		goto w
	}
	aY = av + 1
aq:
	if uint32(au&255) < 10 {
		goto ar
	}
	aZ = aX
as:
	if aZ < R {
		goto at
	}
	a0 = u
au:
	if uint32(aY) < uint32(U) {
		goto av
	}
	bI = a0
aw:
	H = bI
	a7 = v
	goto p
ai:
	bL = j
	bM = 0
	a5 = u
	a6 = 0
	goto L
aj:
	z = j
	A = F
	B = u
	C = v
	goto c
ak:
	V = j
	goto al
am:
	z = j
	A = F
	B = u
	C = v
	goto c
an:
	av = V + 3
	goto ao
w:
	z = bJ
	A = 36
	B = bK
	C = v
	goto c
ap:
	aY = av
	goto aq
ar:
	aZ = au + aX*10
	goto as
at:
	bE = t + aZ<<3
	cG = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(bE)))
	a0 = cG + u - cH
	goto au
av:
	p = aY
	y = a0
ax:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(G != 92)&base.B2i32(G != 36) != 0 {
		z = p
		A = G
		B = y
		C = v
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bF == 0 {
		z = p
		A = G
		B = y
		C = v
		goto c
	}
	bG = base.B2i32(G != 36) | base.B2i32(bF != 123)
	if bG != 0 {
		goto ay
	}
	W = p + 1
az:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	a1 = (cI - 48) & 255
	if 9 < uint32(a1) {
		z = p
		A = G
		B = y
		C = v
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	aw = cJ - 48
	cK = base.B2i32(uint32(aw&255) < 10)
	if uint32(aw&255) < 10 {
		goto aA
	}
	ax = W + 2
aB:
	if bG != 0 {
		goto aC
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cL != 125 {
		bJ = p
		bK = y
		goto w
	}
	a2 = ax + 1
aD:
	if uint32(aw&255) < 10 {
		goto aE
	}
	a3 = a1
aF:
	if a3 < R {
		goto aG
	}
	a4 = y
aH:
	if uint32(a2) < uint32(U) {
		p = a2
		y = a4
		goto ax
	}
	bI = a4
	goto aw
ay:
	W = p
	goto az
aA:
	ax = W + 3
	goto aB
aC:
	a2 = ax
	goto aD
aE:
	a3 = aw + a1*10
	goto aF
aG:
	bH = t + a3<<3
	cM = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(bH)))
	a4 = cM + y - cN
	goto aH
Q:
	if aW == 0 {
		aE = az
		goto x
	}
	Z = at
	r = az
	a9 = 0
aI:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == 92 {
		goto y
	}
	if aa == 36 {
		goto y
	}
	K = Z
	ag = aa
e:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ag)
	bY = 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ah = K + bY
	ai = r + bY
	aD = c5
k:
	if uint32(ah) < uint32(U) {
		Z = ah
		r = ai
		a9 = aD
		goto aI
	}
	aE = ai
x:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(c6)
	bZ = aE - az
	goto T
r:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bR&64 != 0 {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	if bS != 0 {
		goto d
	}
	if bR&128 == 0 {
		goto ah
	}
	Fn28045(m, b)
	a = m.M
	goto d
N:
	X = Fn9502(m, q&-8+24)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if X == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = 94489280513
	h = X
	Y = q
	goto f
q:
	J = Fn9502(m, q&-8+24)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if J == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = cU + 1
	if bO != 0 {
		goto aJ
	}
aK:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cV&64 == 0 {
		goto aL
	}
aM:
	h = J
	Y = q
	goto f
aJ:
	bP = 16
	base.MemoryCopy(m, J+bP, b+bP, bO)
	goto aK
aL:
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW - 1
	goto aM
O:
	if ay != 0 {
		goto aN
	}
aO:
	a8 = ay + S
	goto P
aN:
	base.MemoryCopy(m, h+S+16, aU, ay)
	goto aO
R:
	base.MemoryCopy(m, az, at, bQ)
	goto S
y:
	if a9 != 92 {
		goto aP
	}
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(r-bT))) = uint8(aa)
	ab = Z + bT
	if uint32(U) <= uint32(ab) {
		aE = r
		goto x
	}
	bU = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 92 {
		w = ab
		ad = ac
		ae = bU
		goto z
	}
	if ac != 36 {
		K = ab
		ag = ac
		goto e
	}
	w = ab
	ad = ac
	ae = bU
z:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bV == 0 {
		K = w
		ag = ad
		goto e
	}
	bW = base.B2i32(ad != 36) | base.B2i32(bV != 123)
	if bW != 0 {
		goto aQ
	}
	af = w + 1
aR:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	ba = (c0 - 48) & 255
	if 9 < uint32(ba) {
		K = w
		ag = ad
		goto e
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	aA = c1 - 48
	c2 = base.B2i32(uint32(aA&255) < 10)
	if uint32(aA&255) < 10 {
		goto aS
	}
	aB = af + 2
aT:
	if bW == 0 {
		goto aU
	}
	aC = aB
aV:
	if uint32(aA&255) < 10 {
		goto aW
	}
	bb = ba
aX:
	if R <= bb {
		ah = aC
		ai = r
		aD = ae
		goto k
	}
	bX = t + bb<<3
	bc = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bc == -1 {
		ah = aC
		ai = r
		aD = ae
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	bd = c4 - bc
	if bd != 0 {
		goto aY
	}
aZ:
	ah = aC
	ai = bd + r
	aD = ae
	goto k
aP:
	w = Z
	ad = aa
	ae = a9
	goto z
aQ:
	af = w
	goto aR
aS:
	aB = af + 3
	goto aT
aU:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if c3 != 125 {
		K = w
		ag = 36
		goto e
	}
	aC = aB + 1
	goto aV
aW:
	bb = aA + ba*10
	goto aX
aY:
	base.MemoryCopy(m, r, l2+bc, bd)
	goto aZ
U:
	b6 = e
	goto ab
V:
	b2 = base.B2i32(b1 <= aF)
	goto W
X:
	b3 = base.B2i32(aF != -1)
	goto Y
Z:
	be = 0
a0:
	b4 = be + 1
	dc = int32(*(*int8)(unsafe.Add(a, uint32(e+(l2+1)+be))))
	if dc < -64 {
		be = b4
		goto a0
	}
	b5 = b4
	goto aa
v:
	bk = bh - bi
	k = bk + aN
	if f != 0 {
		goto a1
	}
	aO = Fn9490(m, k&-8+24)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	N = aO
l:
	cb = N + 16
	if bk != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = k
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(k+cb))) = uint8(ds)
	l = N
	i = ao
	n = ap
	o = aq
	goto b
a1:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dk&64 != 0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if dl != 1 {
		goto A
	}
	ar = Fn9495(m, f, 1, k, 24)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = k
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = dn & -513
	N = ar
	goto l
A:
	L = Fn9490(m, k&-8+24)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(k) < uint32(b7) {
		goto a4
	}
	b8 = b7
a5:
	b9 = b8 + 1
	if b9 != 0 {
		goto a6
	}
a7:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dp&64 != 0 {
		N = L
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dq - 1
	N = L
	goto l
a4:
	b8 = k
	goto a5
a6:
	ca = 16
	base.MemoryCopy(m, L+ca, f+ca, b9)
	goto a7
a2:
	base.MemoryCopy(m, cb+aN, bj, bk)
	goto a3
ae:
	aQ = 5
	goto j
ad:
	aQ = 3
	goto j
af:
	cc = 4
	goto ag
ac:
	Fn627(m, i)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn1327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bB, F, bC, h, q, bD, bE, bF, bG, aj, G, bH, aF, aG, W, aH int32
	var aI, bI, bJ, ak, H, t, u, v, w, al, c, bK, aJ, aK, bL, P int32
	var aL, X, bM, bN, aM, f, bO, bP, bQ, aN, aO, aP, aQ, am, bR, y int32
	var an, ao, bS, r, bT, aR, aS, ap, bU, bV, bW, aT, bX, I, aU, bY int32
	var bZ, Y, b0, s, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var Q, aV, aW, cd, aq, ce, cf, cg, ch, aX, ci, cj, ar, aY, aZ, ck int32
	var R, as, cl, d, cm, a0, a1, a2, cn, z, co, cp, at, cq, a3, Z int32
	var a4, S, cr, cs, ct, aa, cu, cv, a5, cw, cx, a6, cy, cz, cA, au int32
	var cB, cC, cD, a7, a8, a9, ab, av, aw, cE, ax, J, cF, ba, bb, x int32
	var ac, i, j, g, bc, bd, cG, T, be, ad, bf, cH, ae, cI, bg, bh int32
	var cJ, ay, bi, K, az, bj, cK, cL, L, U, bk, cM, bl, cN, b, cO int32
	var cP, cQ, cR, cS, cT, e, cU, bm, bn, bo, cV, cW, N, bp, bq, cX int32
	var cY, br, cZ, bs, c0, k, c1, bt, af, c2, c3, c4, bu, c5, c6, ag int32
	var ah, aA, c7, bv, c8, c9, aB, bw, da, db, aC, A, B, C, dc, dd int32
	var de, df, dg, dh, bx, l, n, o, p, ai, by, bz, di, dj, aD, V int32
	var dk, dl, bA int32
	var aE, D, O, E, dm, dn, do, dp int64
	_, _, _, _, _ = bP, ci, co, cC, dk
	bB = l5
	F = 0
	bC = m.G0
	h = bC - 32
	m.G0 = h
	if l6 != 0 {
		goto r
	}
	q = F
s:
	bD = Fn1347(m, q)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn2948(m, h+16, 128, 20)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto t
	}
	if l0 != 0 {
		goto u
	}
v:
	W = h + 16
	aH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aH == 0 {
		goto w
	}
	aI = aH - 1
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aI
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ak = bI + bJ*aI
x:
	if ak == 0 {
		V = F
		goto f
	}
	H = ak
	t = F
	u = F
	v = F
	w = F
y:
	al = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch bK - 1 {
	case 0:
		goto z
	default:
		l = t
		n = u
		o = v
		p = w
	case 2:
		goto A
	case 7:
		goto B
	case 9:
		goto C
	}
b:
	ai = h + 16
	by = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if by == 0 {
		goto D
	}
	bz = by - 1
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bz
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	dj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aD = di + dj*bz
E:
	if aD != 0 {
		H = aD
		t = l
		u = n
		v = o
		w = p
		goto y
	}
	V = l
f:
	dk = Fn2950(m, h+16, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bA = V
F:
	m.G0 = h + 32
	return bA
r:
	q = l6 + 8
	goto s
a:
	return 0
t:
	bA = 4
	goto F
c:
	V = 4
	goto f
u:
	aj = l0
G:
	G = Fn2952(m, h+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(bB)
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	aG = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if aG != 0 {
		aj = aG
		goto G
	}
	goto v
w:
	ak = 0
	goto x
i:
	if ab != 0 {
		goto H
	}
I:
	if t != 0 {
		V = t
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bb == 0 {
		goto J
	}
	x = bb
	ac = 0
	i = u
	j = v
	g = w
K:
	bc = h + 12
	bd = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bd == 0 {
		goto L
	}
	T = bd
M:
	if T != 37 {
		goto N
	}
	be = 0
O:
	if 36 < uint32(T) {
		goto P
	}
	ad = T*40 + 20862240
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bc != 0 {
		goto R
	}
S:
	if 17 <= uint32(bf) {
		goto T
	}
	ae = ad
U:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if cI != 0 {
		goto V
	}
	K = ae
W:
	az = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if az == 0 {
		goto X
	}
	cK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(az)))
	L = cK
	U = cL
Y:
	bk = 3
	cM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 2147483646 < uint32(cM) {
		l = bk
		n = i
		o = j
		p = g
		goto b
	}
	if 2147483646 < uint32(L) {
		l = bk
		n = i
		o = j
		p = g
		goto b
	}
	bl = 4
	cN = *(*int32)(unsafe.Add(a, _consts[15]))
	b = m.T0[cN].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if b == 0 {
		l = bl
		n = i
		o = j
		p = g
		goto b
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cR = Fn12225(m, cP, K, cQ)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	if uint32(L) <= 7 {
		goto Z
	}
	bo = Fn12502(m, l1, U, L)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bo != 0 {
		N = bo
		goto g
	}
aa:
	Fn12481(m, b)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	l = bl
	n = i
	o = j
	p = g
	goto b
m:
	ab = aU
	av = aJ
	aw = f
	goto i
B:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	au = Fn12504(m, l1, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	cC = Fn12514(m, al, au)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a7 = 65535
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(a7) <= uint32(a8) {
		goto ab
	}
	a9 = a8
ac:
	*(*uint16)(unsafe.Add(a, uint32(au)+56)) = uint16(a9)
	l = t
	n = u
	o = v
	p = w
	goto b
ad:
	*(*uint16)(unsafe.Add(a, uint32(z)+56)) = uint16(at)
	l = t
	n = u
	o = v
	p = w
	goto b
C:
	a3 = 9907768
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z != 37 {
		goto ae
	}
	a4 = 0
af:
	if 36 < uint32(Z) {
		goto ag
	}
	S = Z*40 + 20862240
ah:
	if S == 0 {
		aa = a3
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cr == 0 {
		aa = a3
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if uint32(cs) < 17 {
		goto ai
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	aa = ct
j:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cv != 0 {
		goto aj
	}
	a5 = 0
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if cx != 0 {
		goto al
	}
	a6 = 0
am:
	cy = Fn12479(m, l1, aa, a5, a6)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		l = t
		n = u
		o = v
		p = w
		goto b
	}
	goto c
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 2147483646 < uint32(R) {
		goto an
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if l3 == 0 {
		goto n
	}
	if 7 < uint32(R) {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, _consts[15]))
	d = m.T0[cl].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23249744
	a1 = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3
	if as == a0 {
		z = d
		goto k
	}
	if R == 0 {
		z = d
		goto k
	}
	base.MemoryCopy(m, a1, as, R)
	z = d
k:
	co = Fn12514(m, al, z)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(at) < 65535 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = at
	cq = 65535
	*(*uint16)(unsafe.Add(a, uint32(z)+56)) = uint16(cq)
	l = t
	n = u
	o = v
	p = w
	goto b
z:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aK != 0 {
		goto ao
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = bL
ap:
	if P != 198 {
		goto aq
	}
	aL = 0
ar:
	if 197 < uint32(P) {
		goto as
	}
	X = P*40 + 21190304
at:
	bM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if 17 <= uint32(bM) {
		goto au
	}
	aM = X
av:
	f = Fn12496(m, l1, 0, aM, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	bP = Fn12514(m, al, f)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aN = 65535
	aO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aN) <= uint32(aO) {
		goto aw
	}
	aP = aO
ax:
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l4 == 0 {
		I = aQ
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if am == bR {
		I = aQ
		goto h
	}
	switch am - 2 {
	case 0:
		I = bD
		goto h
	case 1:
		goto ay
	case 2:
		y = 26
		an = 24632564
		ao = 8745660
		goto o
	default:
	}
	y = 28
	an = 24632556
	ao = 8709516
o:
	bS = *(*int32)(unsafe.Add(a, uint32(an)))
	r = Fn9490(m, y&56+24)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aR = r + 16
	if y != 0 {
		goto az
	}
aA:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(y+aR))) = uint8(aS)
	ap = Fn1348(m, q, aS, r)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bV&64 != 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = bW - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto p
	}
	Fn9443(m, r)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
p:
	if ap == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bS
	I = ap
h:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = I
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bY != 181 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ != 2 {
		goto m
	}
	if l4 != 0 {
		goto aC
	}
	ar = f
aD:
	aY = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aZ == 0 {
		ab = aU
		av = aY
		aw = ar
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+36))
	ab = ck
	av = aY
	aw = ar
	goto i
ao:
	P = aK
	goto ap
aq:
	aL = P
	goto ar
as:
	X = aL
	goto at
au:
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	aM = bN
	goto av
aw:
	aP = aN
	goto ax
ay:
	y = 34
	an = 24632560
	ao = 9081680
	goto o
az:
	base.MemoryCopy(m, aR, ao, y)
	goto aA
aB:
	I = 0
	goto h
aC:
	Y = Fn12499(m, l1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = f
	s = Fn9441(m, 24)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(s))) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b4 = Fn12689(m, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b4
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	b8 = Fn12689(m, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l6 | 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	ca = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Fn370(m, ca, s)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = m.G0
	Q = cc - 16
	m.G0 = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l6)+60))
	if aV == 0 {
		goto aE
	}
	aX = aV
aF:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(Q))) = Y
	ci = Fn11307(m, aX, base.I32_rotl(f, int32(29)), Q)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.G0 = Q + 16
	ar = Y
	goto aD
aE:
	aW = Fn9467(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+60)) = aW
	aq = 0
	Fn11260(m, aW, aq, aq, aq)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l6)+60))
	Fn11272(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l6)+60))
	aX = ch
	goto aF
an:
	V = 3
	goto f
n:
	a2 = Fn12502(m, l1, as, R)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if a2 == 0 {
		goto c
	}
	z = a2
	goto k
ae:
	a4 = Z
	goto af
ag:
	S = a4
	goto ah
ai:
	aa = S
	goto j
aj:
	a5 = cu
	goto ak
al:
	a6 = cw
	goto am
ab:
	a9 = a7
	goto ac
H:
	cE = av & 1
	ax = ab
aG:
	J = Fn2952(m, h+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	ba = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if ba != 0 {
		ax = ba
		goto aG
	}
	goto I
J:
	l = 0
	n = u
	o = v
	p = w
	goto b
aH:
	l = 0
	n = A
	o = B
	p = C
	goto b
L:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	T = cG
	goto M
N:
	be = T
	goto O
P:
	ad = be
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bf
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = cH
	goto U
V:
	bg = 58
	bh = Fn28014(m, ae, bg)
	a = m.M
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cJ == bg {
		goto aI
	}
	ay = 0
aJ:
	if ay != 0 {
		goto aK
	}
	bi = ae
aL:
	K = bi
	goto W
aI:
	ay = bh
	goto aJ
aK:
	bi = ay + 1
	goto aL
X:
	bj = 0
	L = bj
	U = bj
	goto Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = b
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bq == 7 {
		goto aM
	}
	if bp == 0 {
		A = i
		B = j
		C = g
		goto d
	}
	switch bq - 5 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
		A = i
		B = j
		C = g
	}
d:
	if ac == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = b
aQ:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dc != 2 {
		goto e
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dd != 105 {
		goto e
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if de != 100 {
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if df != 0 {
		goto e
	}
	if aJ&1 == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
e:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if bx != 0 {
		x = bx
		ac = b
		i = A
		j = B
		g = C
		goto K
	}
	goto aH
Z:
	cT = *(*int32)(unsafe.Add(a, _consts[15]))
	e = m.T0[cT].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if e == 0 {
		goto aa
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bm
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 23249744
	bn = e + 44
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 3
	if U == bm {
		N = e
		goto g
	}
	if L == 0 {
		N = e
		goto g
	}
	base.MemoryCopy(m, bn, U, L)
	N = e
	goto g
aM:
	if bp == 0 {
		goto aT
	}
aU:
	cY = Fn28015(m, K, 8527647)
	a = m.M
	if cY != 0 {
		goto aV
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bs != 0 {
		ag = bs
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[16]))
	k = Fn9467(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 124554051584
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+45)) = uint8(bt)
	dm = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = do
	dp = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(k)+37)) = dp
	af = Fn1348(m, q, bt, k)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if c3&64 != 0 {
		ag = af
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	bu = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		ag = af
		goto l
	}
	Fn9443(m, k)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ag = c6
l:
	ah = ag
	aA = g
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	c7 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = c7
	A = i
	B = j
	C = aA
	goto d
aT:
	cX = Fn28015(m, K, 8527647)
	a = m.M
	if cX != 0 {
		A = i
		B = j
		C = g
		goto d
	}
	goto aU
aV:
	if g != 0 {
		ah = g
		aA = g
		goto q
	}
	br = Fn1351(m, q, 8527647, 9213899)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ah = br
	aA = br
	goto q
aO:
	if j == 0 {
		goto aW
	}
	aC = j
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	A = i
	B = aC
	C = g
	goto d
aN:
	if i == 0 {
		goto aY
	}
	aB = i
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	A = aB
	B = j
	C = g
	goto d
aY:
	bv = Fn1351(m, q, 8722065, 8722042)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = c9
	aB = bv
	goto aZ
aW:
	bw = Fn1351(m, q, 8709409, 8874834)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = db
	aC = bw
	goto aX
aP:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = b
	goto aQ
aR:
	dg = Fn12619(m, 0, l1, U, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto e
	}
	goto aS
D:
	aD = 0
	goto E
}
func Fn1785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cC, b, e, B, am, a9, ba, p, an, ao, ap, q, C, bb, cD, bc int32
	var bd, K, aq, be, bf, bg, D, ar, bh, bi, cE, bj, r, bk, bl, bm int32
	var bn, bo, as, bp, at, L, bq, n, d, f, br, cF, bs, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, bt, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, bu, c6, c7, bv, c8, c9, da, db int32
	var dc, dd, de, bw, df, dg, bx, dh, di, dj, dk, dl, dm, by, bz, bA int32
	var bB, s, h, au, dn, do, dp, av, dq, dr, bC, ds, dt, du, E, bD int32
	var N, dv, dw, dx, dy, dz, dA, o, aw, dB, dC, ax, ay, bE, dD, bF int32
	var bG, bH, az, aA, dE, aB, bI, O, dF, dG, t, bJ, bK, P, bL, dH int32
	var Q, aC, bM, bN, u, i, aD, dI, dJ, dK, aE, dL, dM, bO, dN, dO int32
	var dP, F, bP, G, dQ, bQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, bR int32
	var eg, eh, ei, ej, ek, el, em, bS, en, eo, ep, eq, er, es, et, bT int32
	var eu, R, ev, ew, ex, aF, ey, v, bU, bV, S, bW, ez, aG, bX, bY int32
	var w, j, aH, eA, eB, eC, aI, eD, eE, bZ, eF, eG, eH, H, b0, I int32
	var eI, eJ, eK, eL, b1, eM, eN, b2, b3, x, k, aJ, eO, eP, eQ, aK int32
	var eR, eS, b4, eT, eU, eV, J, b5, T, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, aL, e5, g, b6, b7, y, e6, e7, aM, b8, b9, ca, cb, cc int32
	var e8, U, V, aN, aO, cd, aP, ce, cf, aQ, W, X, Y, aR, aS, aT int32
	var Z, aa, cg, ch, aU, ci, cj, ck, aV, aW, e9, fa, fb, fc, aX, fd int32
	var l, z, fe, ff, aY, cl, cm, cn, co, cp, fg, ab, ac, aZ, a0, cq int32
	var a1, cr, cs, a2, ad, ae, af, a3, a4, a5, ag, ah, ct, cu, a6, cv int32
	var cw, cx, a7, a8, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, c int32
	var fs, ai, ft, aj, fu, cy, fv, cz, ak, fw, fx, fy, fz, fA, A, al int64
	var cA float32
	var cB float64
	_, _, _, _, _, _, _, _, _, _, _, _ = cI, cK, cU, cW, c8, dh, dz, eh, eo, fa, fi, fl
	cC = m.G0
	b = cC - 1632
	m.G0 = b
	e = -1
	B = l1 + 160
	am = b + 608
	a9 = 512
	ba = Fn28030(m, B, 8389093)
	a = m.M
	if ba != 0 {
		goto r
	}
	as = am
	bp = a9
	at = B
s:
	L = Fn28022(m, at)
	a = m.M
	if uint32(bp) <= uint32(L) {
		n = -1
		goto d
	}
	if L != 0 {
		goto t
	}
u:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(as+L))) = uint8(bq)
	n = bq
d:
	if n == -1 {
		goto v
	}
	d = am
w:
	f = l0 + 80
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	switch br - 1 {
	case 0:
		goto x
	case 1, 6, 9:
		goto y
	case 2, 46:
		goto z
	case 3, 7, 10, 22:
		goto A
	case 4, 12, 17, 18:
		goto B
	case 5, 8, 11, 20:
		goto C
	case 13, 14, 15, 21:
		goto D
	case 16, 19:
		goto E
	case 23, 24, 25, 51:
		goto F
	case 26, 27, 28:
		goto G
	case 29, 30, 31:
		goto H
	case 32, 33, 34:
		goto I
	case 35, 36, 37:
		goto J
	default:
	case 40, 44, 45:
		goto c
	case 41, 42, 43:
		goto K
	case 47:
		goto L
	case 48, 49:
		goto M
	case 50:
		goto N
	case 54, 55, 56:
		goto O
	case 57, 58, 59:
		goto P
	case 60:
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	Fn1751(m, l0, 9252671, b)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 1632
	return c
r:
	p = -1
	an = am
	ao = a9
	ap = B
	q = ba
R:
	C = q - ap
	if uint32(ao) <= uint32(C) {
		n = p
		goto d
	}
	if C != 0 {
		goto S
	}
T:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if bb == 0 {
		n = p
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if cD != 63 {
		n = p
		goto d
	}
	bc = ao - C
	bd = an + C
	K = 5
	aq = q
U:
	be = K + q
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be-1))))
	if bf == 0 {
		n = p
		goto d
	}
	if bf != 58 {
		goto V
	}
	D = aq
	ar = 0
W:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	if bh == 0 {
		n = p
		goto d
	}
	if bh != 125 {
		goto X
	}
	if bb != 120 {
		n = p
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bj = cE & 73
	if bj != 0 {
		goto Y
	}
	r = ar
Z:
	if uint32(bc) <= uint32(r) {
		n = p
		goto d
	}
	if r != 0 {
		goto aa
	}
ab:
	bl = bc - r
	bm = r + bd
	bn = D + 6
	bo = Fn28030(m, bn, 8389093)
	a = m.M
	if bo != 0 {
		an = bm
		ao = bl
		ap = bn
		q = bo
		goto R
	}
	as = bm
	bp = bl
	at = D + 6
	goto s
S:
	base.MemoryCopy(m, an, ap, C)
	goto T
V:
	bg = 1
	K = K + bg
	aq = aq + bg
	goto U
X:
	bi = 1
	D = D + bi
	ar = ar + bi
	goto W
Y:
	r = K - 5
	goto Z
aa:
	if bj != 0 {
		goto ac
	}
	bk = be
ad:
	base.MemoryCopy(m, bd, bk, r)
	goto ab
ac:
	bk = q + 4
	goto ad
t:
	base.MemoryCopy(m, as, at, L)
	goto u
v:
	d = B
	goto w
c:
	c = 0
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_extend8_s(base.I32_wrap_i64(ai))
	fq = Fn1750(m, l0, d, b+16)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq == -1 {
		c = -1
		goto b
	}
	goto c
Q:
	fl = Fn1774(m, b+1120, 128, l1+32)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = b + 1120
	fn = Fn1750(m, l0, d, b+592)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != -1 {
		goto c
	}
	c = e
	goto b
P:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	fd = m.G0
	l = fd - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 0
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(uint32(aX) >> 11)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = int32(uint32(aX)>>5) & 63
	*(*int32)(unsafe.Add(a, uint32(l))) = aX << 1 & 62
	z = b + 1120
	fe = Fn27858(m, z, 26, 9031532, l)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto af
	}
ag:
	m.G0 = l + 48
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = z
	fj = Fn1750(m, l0, d, b+576)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj != -1 {
		goto c
	}
	c = e
	goto b
O:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	e5 = m.G0
	g = e5 - 48
	m.G0 = g
	A = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL & 31
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = int32(uint32(aL)>>9) + 80
	b6 = int32(uint32(aL)>>5) & 15
	if 4294967284 <= uint32(b6-13) {
		goto ah
	}
	b7 = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b7
	y = b + 1120
	e6 = Fn27858(m, y, 26, 9013815, g)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto aj
	}
ak:
	m.G0 = g + 48
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = y
	fb = Fn1750(m, l0, d, b+560)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != -1 {
		goto c
	}
	c = e
	goto b
N:
	Fn1762(m, b+1120, 128, f)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b + 1120
	e3 = Fn1750(m, l0, d, b+544)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != -1 {
		goto c
	}
	c = e
	goto b
M:
	Fn1761(m, b+1120, 128, f)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 1120
	e0 = Fn1750(m, l0, d, b+528)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 != -1 {
		goto c
	}
	c = e
	goto b
L:
	b2 = b + 1120
	b3 = b + 1632
	x = f
	k = b2
al:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aJ == 0 {
		T = k
		goto g
	}
	if 95 <= uint32((aJ-32)&255) {
		goto am
	}
an:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aJ)
	J = k + 1
ao:
	if uint32(b3-1) <= uint32(J) {
		T = J
		goto g
	}
	b5 = x + 1
	if uint32(b5) < uint32(l0+208) {
		x = b5
		k = J
		goto al
	}
	T = J
g:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b2
	eX = Fn1750(m, l0, d, b+512)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX != -1 {
		goto c
	}
	c = e
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = B
	eM = Fn1750(m, l0, 8580673, b+496)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM != -1 {
		goto c
	}
	c = e
	goto b
E:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bT == 0 {
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = Fn9500(m, bT, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if R == 0 {
		goto ap
	}
	aF = b + 1120
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ey&32 != 0 {
		goto aq
	}
	aG = R
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bX == 0 {
		I = aF
		goto e
	}
	bY = b + 1632
	w = aG
	j = aF
as:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aH == 0 {
		I = j
		goto e
	}
	if 95 <= uint32((aH-32)&255) {
		goto at
	}
au:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aH)
	H = j + 1
av:
	if uint32(bY-1) <= uint32(H) {
		I = H
		goto e
	}
	b0 = w + 1
	if uint32(b0) < uint32(aG+bX) {
		w = b0
		j = H
		goto as
	}
	I = H
e:
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = aF
	eJ = Fn1750(m, l0, d, b+480)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn9443(m, R)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	b1 = -1
	if eJ != b1 {
		goto c
	}
	c = b1
	goto b
J:
	cB = *(*float64)(unsafe.Add(a, uint32(f)))
	bS = Fn1799(m, d)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	switch bS + 1 {
	case 0:
		c = bS
		goto b
	default:
	case 2:
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cB
	es = Fn1750(m, l0, d, b+432)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != -1 {
		goto c
	}
	c = -1
	goto b
I:
	cA = *(*float32)(unsafe.Add(a, uint32(f)))
	bR = Fn1799(m, d)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	switch bR + 1 {
	case 0:
		c = bR
		goto b
	default:
	case 2:
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_promote_f32(cA)
	el = Fn1750(m, l0, d, b+384)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el != -1 {
		goto c
	}
	c = -1
	goto b
K:
	fA = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	ec = Fn1775(m, b+1120, fA, 2)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ec
	ee = Fn1750(m, l0, d, b+368)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee != -1 {
		goto c
	}
	c = e
	goto b
H:
	fz = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	d8 = Fn1775(m, b+1120, fz, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d8
	ea = Fn1750(m, l0, d, b+352)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != -1 {
		goto c
	}
	c = e
	goto b
G:
	fy = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	d4 = Fn1775(m, b+1120, fy, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d4
	d6 = Fn1750(m, l0, d, b+336)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != -1 {
		goto c
	}
	c = e
	goto b
D:
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+80)))
	d0 = Fn1775(m, b+1120, fx, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d0
	d2 = Fn1750(m, l0, d, b+320)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != -1 {
		goto c
	}
	c = e
	goto b
C:
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+80)))
	dW = Fn1775(m, b+1120, fw, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dW
	dY = Fn1750(m, l0, d, b+304)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != -1 {
		goto c
	}
	c = e
	goto b
B:
	by = l1 + 32
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if base.B2i32(bz != 61)&base.B2i32(bz != 33) == 0 {
		goto ay
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dy == 0 {
		goto az
	}
aA:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dG&32 != 0 {
		goto aB
	}
	Q = f
aC:
	aC = b + 1120
	bM = f - Q + 128
	if bM == 0 {
		G = aC
		goto f
	}
	bN = b + 1632
	u = Q
	i = aC
aD:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aD == 0 {
		G = i
		goto f
	}
	if 95 <= uint32((aD-32)&255) {
		goto aE
	}
aF:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aD)
	F = i + 1
aG:
	if uint32(bN-1) <= uint32(F) {
		G = F
		goto f
	}
	bP = u + 1
	if uint32(bP) < uint32(Q+bM) {
		u = bP
		i = F
		goto aD
	}
	G = F
f:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aC
	bQ = -1
	dR = Fn1750(m, l0, d, b+272)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == -1 {
		c = bQ
		goto b
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dT != 13 {
		goto c
	}
	dU = Fn1728(m, l0, l1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != -1 {
		goto c
	}
	c = bQ
	goto b
F:
	fv = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	cz = Fn1726(m, l0, l1, fv)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bw = Fn1799(m, d)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	switch bw + 1 {
	case 0:
		c = bw
		goto b
	default:
	case 2:
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	dl = Fn1750(m, l0, d, b+224)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != -1 {
		goto c
	}
	c = -1
	goto b
A:
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+80)))
	cy = Fn1726(m, l0, l1, fu)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bu = Fn1799(m, d)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	switch bu + 1 {
	case 0:
		c = bu
		goto b
	default:
	case 2:
		goto aI
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(cy)
	dc = Fn1750(m, l0, d, b+176)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != -1 {
		goto c
	}
	c = -1
	goto b
y:
	ft = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	aj = Fn1726(m, l0, l1, ft)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bt = Fn1799(m, d)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	switch bt + 1 {
	case 0:
		c = bt
		goto b
	default:
	case 2:
		goto aJ
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c0&8 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = base.I32_extend16_s(base.I32_wrap_i64(aj))
	c3 = Fn1750(m, l0, d, b+96)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != -1 {
		goto c
	}
	c = -1
	goto b
x:
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	ai = Fn1726(m, l0, l1, fs)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bs = Fn1799(m, d)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	switch bs + 1 {
	case 0:
		c = bs
		goto b
	default:
	case 2:
		goto aL
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cO&8 == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_wrap_i64(ai) & 255
	cP = Fn1750(m, l0, d, b+32)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != -1 {
		goto c
	}
	c = -1
	goto b
a:
	return 0
aL:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cH&8 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = base.I32_extend8_s(base.I32_wrap_i64(ai))
	cK = Fn9116(m, b+1120, 128, 8963206, b - -64)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 1120
	cM = Fn1750(m, l0, d, b+48)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != -1 {
		goto c
	}
	c = -1
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = base.I32_wrap_i64(ai) & 255
	cI = Fn9116(m, b+1120, 128, 8433263, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto aN
aJ:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cT&8 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = base.I32_extend16_s(base.I32_wrap_i64(aj))
	cW = Fn9116(m, b+1120, 128, 8963206, b+144)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 1120
	cY = Fn1750(m, l0, d, b+128)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != -1 {
		goto c
	}
	c = -1
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = base.I32_wrap_i64(aj) & 65535
	cU = Fn9116(m, b+1120, 128, 8433263, b+160)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto aP
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = base.I32_wrap_i64(aj) & 65535
	c1 = Fn1750(m, l0, d, b+112)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != -1 {
		goto c
	}
	c = -1
	goto b
aI:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(cy)
	if c7&8 != 0 {
		goto aQ
	}
	bv = 8963206
aR:
	c8 = Fn9116(m, b+1120, 128, bv, b+208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 1120
	da = Fn1750(m, l0, d, b+192)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != -1 {
		goto c
	}
	c = -1
	goto b
aQ:
	bv = 8433263
	goto aR
aH:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	if dg&8 != 0 {
		goto aS
	}
	bx = 8887330
aT:
	dh = Fn9116(m, b+1120, 128, bx, b+256)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 1120
	dj = Fn1750(m, l0, d, b+240)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != -1 {
		goto c
	}
	c = -1
	goto b
aS:
	bx = 8429447
	goto aT
ay:
	bA = b + 1120
	bB = b + 1632
	s = by
	h = bA
aU:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au == 0 {
		N = h
		goto h
	}
	if 95 <= uint32((au-32)&255) {
		goto aV
	}
aW:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(au)
	E = h + 1
aX:
	if uint32(bB-1) <= uint32(E) {
		N = E
		goto h
	}
	bD = s + 1
	if uint32(bD) < uint32(l1+160) {
		s = bD
		h = E
		goto aU
	}
	N = E
h:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dv)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bA
	dw = Fn1750(m, l0, d, b+288)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != -1 {
		goto c
	}
	c = -1
	goto b
aY:
	if uint32(bB-4) <= uint32(h) {
		N = h
		goto h
	}
	do = 92
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	av = 48
	dq = int32(uint32(dp)>>6) | av
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bC = 7
	ds = int32(uint32(dr)>>3)&bC | av
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	du = dt&bC | av
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(du)
	E = h + 4
	goto aX
aV:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dn&256 == 0 {
		goto aY
	}
	goto aW
az:
	dz = 9352412
	dA = m.G0
	o = dA - 32
	m.G0 = o
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aw != 0 {
		goto aZ
	}
a0:
	dC = Fn28014(m, f, base.I32_extend8_s(aw))
	a = m.M
	O = dC
i:
	m.G0 = o + 32
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(O-f+f))) = uint8(dF)
	goto aA
a1:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(o))) = ak
	ax = 9352413
	ay = aw
a2:
	bE = o + int32(uint32(ay)>>3)&28
	dD = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = int32(int64(dD) | int64(bF<<(uint(ay)%32)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bG != 0 {
		ax = ax + bF
		ay = bG
		goto a2
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bH == 0 {
		O = f
		goto i
	}
	az = f
	aA = bH
a3:
	dE = *(*int32)(unsafe.Add(a, uint32(o+int32(uint32(aA)>>3)&28)))
	if int32(uint32(dE)>>(uint(aA)%32))&1 != 0 {
		O = az
		goto i
	}
	aB = az + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bI != 0 {
		az = aB
		aA = bI
		goto a3
	}
	O = aB
	goto i
aZ:
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dB != 0 {
		goto a1
	}
	goto a0
aB:
	t = f
a4:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32(bJ-9) < 5 {
		goto j
	}
	if bJ == 32 {
		goto j
	}
	bK = Fn28022(m, t)
	a = m.M
	if bK != 0 {
		goto a5
	}
a6:
	Q = t
	goto aC
j:
	t = t + 1
	goto a4
a5:
	P = t + bK - 1
a7:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(5 <= uint32(bL-9))&base.B2i32(bL != 32) != 0 {
		dH = 0
		*(*uint8)(unsafe.Add(a, uint32(P+1))) = uint8(dH)
		goto a6
	}
	P = P - 1
	goto a7
a8:
	if uint32(bN-4) <= uint32(i) {
		G = i
		goto f
	}
	dJ = 92
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aE = 48
	dL = int32(uint32(dK)>>6) | aE
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bO = 7
	dN = int32(uint32(dM)>>3)&bO | aE
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(dN)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	dP = dO&bO | aE
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(dP)
	F = i + 4
	goto aG
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dI&256 == 0 {
		goto a8
	}
	goto aF
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_promote_f32(cA)
	eh = Fn9116(m, b+1120, 128, 8768508, b+416)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 1120
	ej = Fn1750(m, l0, d, b+400)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != -1 {
		goto c
	}
	c = -1
	goto b
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cB
	eo = Fn9116(m, b+1120, 128, 8768508, b+464)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 1120
	eq = Fn1750(m, l0, d, b+448)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != -1 {
		goto c
	}
	c = -1
	goto b
ap:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn1752(m, l0, ew)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	c = e
	goto b
aq:
	v = R
a9:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32(bU-9) < 5 {
		goto k
	}
	if bU == 32 {
		goto k
	}
	bV = Fn28022(m, v)
	a = m.M
	if bV != 0 {
		goto ba
	}
bb:
	aG = v
	goto ar
k:
	v = v + 1
	goto a9
ba:
	S = v + bV - 1
bc:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(5 <= uint32(bW-9))&base.B2i32(bW != 32) != 0 {
		ez = 0
		*(*uint8)(unsafe.Add(a, uint32(S+1))) = uint8(ez)
		goto bb
	}
	S = S - 1
	goto bc
bd:
	if uint32(bY-4) <= uint32(j) {
		I = j
		goto e
	}
	eB = 92
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aI = 48
	eD = int32(uint32(eC)>>6) | aI
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bZ = 7
	eF = int32(uint32(eE)>>3)&bZ | aI
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	eH = eG&bZ | aI
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(eH)
	H = j + 4
	goto av
at:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eA&256 == 0 {
		goto bd
	}
	goto au
be:
	if uint32(b3-4) <= uint32(k) {
		T = k
		goto g
	}
	eP = 92
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eP)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aK = 48
	eR = int32(uint32(eQ)>>6) | aK
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	b4 = 7
	eT = int32(uint32(eS)>>3)&b4 | aK
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	eV = eU&b4 | aK
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(eV)
	J = k + 4
	goto ao
am:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eO&256 == 0 {
		goto be
	}
	goto an
ah:
	b7 = b6 - 1
	goto ai
aj:
	aM = 9227599
	b8 = 25
	if (y^aM)&3 != 0 {
		goto bf
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b9)
	if b9 == 0 {
		goto bg
	}
	ca = b + 1121
	cb = 24
	cc = 9227600
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if e8 == 0 {
		W = ca
		X = cc
		Y = cb
		goto l
	}
	U = ca
	V = cc
	aN = cb
bh:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	cd = -2139062144
	if (16843008-aO|aO)&cd != cd {
		aR = U
		aS = V
		aT = aN
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aO
	aP = 4
	ce = U + aP
	cf = V + aP
	aQ = aN - aP
	if 3 < uint32(aQ) {
		U = ce
		V = cf
		aN = aQ
		goto bh
	}
	W = ce
	X = cf
	Y = aQ
l:
	if Y == 0 {
		aV = W
		aW = X
		goto n
	}
	aR = W
	aS = X
	aT = Y
m:
	Z = aR
	aa = aS
	cg = aT
bi:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(ch)
	if ch == 0 {
		aV = Z
		aW = aa
		goto n
	}
	aU = 1
	ci = Z + aU
	cj = aa + aU
	ck = cg - aU
	if ck != 0 {
		Z = ci
		aa = cj
		cg = ck
		goto bi
	}
	aV = ci
	aW = cj
n:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(e9)
	fa = Fn28022(m, aW)
	a = m.M
	goto ak
bf:
	W = y
	X = aM
	Y = b8
	goto l
bg:
	aR = y
	aS = aM
	aT = b8
	goto m
af:
	aY = 9227647
	cl = 25
	if (z^aY)&3 != 0 {
		goto bj
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cm)
	if cm == 0 {
		goto bk
	}
	cn = b + 1121
	co = 24
	cp = 9227648
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fg == 0 {
		ad = cn
		ae = cp
		af = co
		goto o
	}
	ab = cn
	ac = cp
	aZ = co
bl:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	cq = -2139062144
	if (16843008-a0|a0)&cq != cq {
		a3 = ab
		a4 = ac
		a5 = aZ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0
	a1 = 4
	cr = ab + a1
	cs = ac + a1
	a2 = aZ - a1
	if 3 < uint32(a2) {
		ab = cr
		ac = cs
		aZ = a2
		goto bl
	}
	ad = cr
	ae = cs
	af = a2
o:
	if af == 0 {
		a7 = ad
		a8 = ae
		goto q
	}
	a3 = ad
	a4 = ae
	a5 = af
p:
	ag = a3
	ah = a4
	ct = a5
bm:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cu)
	if cu == 0 {
		a7 = ag
		a8 = ah
		goto q
	}
	a6 = 1
	cv = ag + a6
	cw = ah + a6
	cx = ct - a6
	if cx != 0 {
		ag = cv
		ah = cw
		ct = cx
		goto bm
	}
	a7 = cv
	a8 = cw
q:
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(fh)
	fi = Fn28022(m, a8)
	a = m.M
	goto ag
bj:
	ad = z
	ae = aY
	af = cl
	goto o
bk:
	a3 = z
	a4 = aY
	a5 = cl
	goto p
}
func Fn2504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bB, b, C, bC, q, bD, u, aB, bE, ag, aC, aD, aE, bF, aF int32
	var ah, bG, ai, D, E, aj, bH, bI, aG, bJ, bK, ak, bL, bM, aH, bN int32
	var bO, P, aI, bP, aJ, aK, bQ, bR, j, k, F, al, aL, aM, aN, Q int32
	var v, bS, aO, bT, am, an, aP, aQ, aR, R, aS, S, aT, bU, bV, aU int32
	var aV, aW, aX, bW, bX, bY, l, n, ao, aY, aZ, a0, a1, bZ, a2, ap int32
	var b0, b1, b2, a3, a4, w, x, y, z, a5, T, aq, ar, U, V, W int32
	var o, X, b3, Y, b4, b5, as, b6, at, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, G, Z, ch, p, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, a6, cv, a7, cw, r, au, a8, a9, cx, ba, cy, aa int32
	var av, bb, g, bc, cz, h, f, cA, bd, be, bf, cB, cC, cD, cE, cF int32
	var aw, bg, cG, cH, cI, cJ, cK, e, ax, cL, ab, cM, cN, cO, cP, cQ int32
	var A, ac, bh, cR, ad, cS, cT, s, c, cU, cV, cW, bi, bj, cX, cY int32
	var ae, cZ, c0, c1, bk, c2, c3, c4, c5, bl, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, ay, dq int32
	var dr, bm, ds, bn, dt, du, dv, bo, dw, dx, dy, dz, bp, az, bq, dA int32
	var dB, dC, dD, dE, af, dF, dG, B, dH, dI, dJ, dK, br, H, dL, dM int32
	var dN, bs, dO, bt, I, bu, bv, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, i, d5, bw, d6, d7, d8, d9, ea, aA int32
	var eb, ec, ed, ee, ef, bx, by, bz, J, K, L, N, O, eg, t, eh int32
	var ei int32
	var bA int64
	var ej float64
	_, _, _, _, _, _, _, _, _, _, _, _ = b9, cj, cl, cJ, cV, c4, c8, dc, dg, dD, dF, eh
	d = 0
	bB = m.G0
	b = bB - 128
	m.G0 = b
	C = Fn25592(m, b+92)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	Fn2376(m, q)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-7) <= 4294967289 {
		goto E
	}
	ag = l0 + 48
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aC != 6 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aF != 0 {
		ah = aF
		goto m
	}
	ai = d
	D = 0
n:
	E = 1
	if u == E {
		w = d
		x = E
		y = d
		z = d
		goto b
	}
	aj = l0 - -64
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bH == 4 {
		goto G
	}
	aG = 2
	bJ = Fn9553(m, aj, b+88, aG)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		a3 = aG
		a4 = aj
		goto o
	}
H:
	if uint32(u) < 3 {
		w = d
		x = E
		y = d
		z = d
		goto b
	}
	ak = l0 + 80
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bL == 4 {
		goto I
	}
	aH = 3
	bN = Fn9553(m, ak, b+84, aH)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		a3 = aH
		a4 = ak
		goto o
	}
J:
	if u == 3 {
		w = d
		x = E
		y = d
		z = d
		goto b
	}
	P = l0 + 96
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aI != 8 {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	j = bR
	k = d
g:
	if uint32(u) < 5 {
		goto L
	}
	F = l0 + 112
	al = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aL == 8 {
		goto M
	}
	aU = aL
N:
	aV = aU & 255
	if aV != 4 {
		goto O
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	l = al
	n = 0
f:
	if u != 6 {
		w = l
		x = n
		y = j
		z = k
		goto b
	}
	ao = l0 + 128
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aY != 6 {
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a2 == 0 {
		w = l
		x = n
		y = j
		z = k
		goto b
	}
	ap = a2
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	T = ap + 16
	aq = l
	ar = n
	U = j
	V = k
	W = b0
p:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = o - 32
	Fn2376(m, X)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Y = o - 24
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b4 != 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 4294967293 < uint32(as) {
		goto q
	}
	if as&-132 == 0 {
		goto q
	}
	Fn2381(m, 1, 8829699)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	t = -1
c:
	eh = Fn25590(m, C)
	a = m.M
	ei = m.ExcPending
	if ei == 0 {
		m.G0 = b + 128
		return t
	}
a:
	return 0
e:
	Fn9530(m, J, K, N, O, L)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	t = -1
	goto c
E:
	aB = 1
	Fn9529(m, aB, 6)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	J = aB
	K = d
	L = d
	N = d
	O = 0
	goto e
r:
	J = 9
	K = by
	L = bz
	N = 0
	O = 5
	goto e
m:
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah + 16
	D = bG
	goto n
F:
	aD = 1
	if aC == aD {
		ai = d
		D = 0
		goto n
	}
	aE = Fn9547(m, ag, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aE != 0 {
		ah = aE
		goto m
	}
	by = aD
	bz = ag
	goto r
b:
	a5 = 0
	T = a5
	aq = w
	ar = x
	U = y
	V = z
	W = a5
	goto p
o:
	J = 9
	K = a3
	L = a4
	N = d
	O = 0
	goto e
G:
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	goto H
I:
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	goto J
K:
	switch aI - 1 {
	case 0:
		j = d
		k = d
		goto g
	default:
	case 5:
		goto S
	}
	aJ = 4
	aK = Fn9547(m, P, aJ)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aK != 0 {
		j = d
		k = aK
		goto g
	}
	J = 9
	K = aJ
	L = P
	N = d
	O = 35
	goto e
S:
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	j = d
	k = bP
	goto g
L:
	w = 0
	x = E
	y = j
	z = k
	goto b
T:
	b1 = *(*int32)(unsafe.Add(a, _consts[29]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	J = 8
	K = aX
	L = F
	N = b2 + 16
	O = 0
	goto e
M:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	Q = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	v = *(*int32)(unsafe.Add(a, _consts[29]))
	if Q == v {
		goto U
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if bS&1 != 0 {
		goto V
	}
	aR = Q
W:
	R = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = base.B2i32(R == v)
	if R == v {
		S = aS
		goto h
	}
	if R != 0 {
		aR = R
		goto W
	}
	S = aS
h:
	aT = S
X:
	if aT != 0 {
		goto Y
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	aU = bV
	goto N
U:
	l = aN
	n = aM
	goto f
V:
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+272))
	if aO == 0 {
		goto Z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	am = bT
	an = aO - 1
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	aQ = base.B2i32(aP == v)
	if aP == v {
		S = aQ
		goto h
	}
	if an != 0 {
		am = am + 4
		an = an - 1
		goto aa
	}
	S = aQ
	goto h
Z:
	aT = 0
	goto X
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	l = bU
	n = aM
	goto f
O:
	aW = 1
	if aV == aW {
		l = al
		n = aW
		goto f
	}
	aX = 5
	bW = Fn9553(m, F, b+80, aX)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto T
	}
	l = al
	n = 0
	goto f
P:
	aZ = 0
	if aY == 1 {
		T = aZ
		aq = l
		ar = n
		U = j
		V = k
		W = aZ
		goto p
	}
	a0 = 6
	a1 = Fn9547(m, ao, a0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if a1 == 0 {
		by = a0
		bz = ao
		goto r
	}
	ap = a1
	goto Q
R:
	Fn2382(m, X, 1, 8873231)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	t = -1
	goto c
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 4294967293 < uint32(at) {
		goto s
	}
	if at&-132 == 0 {
		goto s
	}
	Fn2381(m, 1, 8829725)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	t = -1
	goto c
s:
	if as != -2 {
		goto t
	}
	if at == -2 {
		goto t
	}
	Fn2381(m, 1, 9069980)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	t = -1
	goto c
t:
	if 157 <= uint32(D) {
		goto ab
	}
	if D == 0 {
		goto ac
	}
	G = ai
ad:
	Z = Fn2388(m, G)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if Z != 0 {
		goto ae
	}
	p = G
af:
	Fn25605(m, b+28, p)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn25598(m, C, b+28)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn25590(m, b+28)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if cn == 0 {
		goto u
	}
	switch D {
	case 0:
		goto i
	case 1:
		goto ag
	default:
	}
	co = Fn25607(m, C)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if cq != 0 {
		goto i
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn9538(m, 1, 8892172, b+16)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	i = 0
d:
	if Z != 0 {
		goto ah
	}
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bw != 0 {
		goto aj
	}
ak:
	if i == 0 {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if d7 != 0 {
		goto v
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	m.T0[d9].(func(*base.Module, int32))(m, i)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
v:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto w
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	if eb&1 == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	m.T0[ed].(func(*base.Module, int32))(m, aA)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
w:
	ef = *(*int32)(unsafe.Add(a, _consts[30]))
	if 0 < ef {
		goto al
	}
	bx = 0
am:
	t = bx
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	b9 = Fn11852(m, b+28, 0, 8518154, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2381(m, 1, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	t = -1
	goto c
ac:
	cf = Fn2387(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	G = cf
	goto ad
ae:
	p = Z
	goto af
i:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ct = Fn2510(m, aq, cs, ar, C, X, b+76, b+28, b+75)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == -1 {
		goto an
	}
	if U != 0 {
		goto x
	}
	if V != 0 {
		goto x
	}
	a6 = 0
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	if cv&1 == a6 {
		r = a6
		goto y
	}
x:
	a7 = Fn2564(m, U, V, X, 4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if a7 != 0 {
		r = a7
		goto y
	}
	i = 0
	goto d
ag:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cr != 67 {
		goto u
	}
	goto i
an:
	i = 0
	goto d
y:
	au = 0
	a8 = base.B2i32(T != au) & base.B2i32(W != au)
	if a8 == au {
		goto z
	}
	a9 = o - 28
	Fn2368(m, b+68, b - -64, T, W, a9)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba <= 0 {
		goto z
	}
	Fn2381(m, ba, 9174471)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	i = r
	goto d
z:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bc = 0
	cz = m.G0
	h = cz - 128
	m.G0 = h
	f = o - 28
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc < cA {
		H = bc
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, _consts[31]))
	if bd != 0 {
		goto ao
	}
ap:
	if aa != -2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = bb
	e = h - -64
	ax = base.B2i32(g == -1)
	cL = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	ab = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if ab == 0 {
		goto ar
	}
	if g < -1 {
		goto k
	}
	if base.B2i32(ax == 0)&base.B2i32(g == -1) != 0 {
		goto k
	}
	if ax == 0 {
		goto A
	}
	if g == -1 {
		goto A
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(ab+g<<1))))
	if cN != 0 {
		goto k
	}
	A = g
	ac = 8
B:
	if A <= 1023 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	bh = ac | -32
at:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A + base.B2i32(ax != 0)
C:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cR
	ad = Fn25472(m, 360)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if p == 0 {
		goto au
	}
	if ad == 0 {
		goto av
	}
	az = 0
	bq = Fn25594(m, h+24, p, az, az, az)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = Fn24689(m, ad, e, bq, f)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn25590(m, bq)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	af = dB
l:
	dF = Fn26714(m, e)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	B = af
D:
	if B == 0 {
		goto aw
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < dH {
		goto ax
	}
	br = B
ay:
	H = br
j:
	m.G0 = h + 128
	*(*int32)(unsafe.Add(a, uint32(Y))) = H
	if a8 != 0 {
		goto az
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bt {
		goto aA
	}
aB:
	I = *(*int32)(unsafe.Add(a, uint32(Y)))
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	if dP == 1 {
		goto aC
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	m.T0[dT].(func(*base.Module, int32, int32))(m, I, bv)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
aD:
	if r != 0 {
		goto aE
	}
aF:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(o-20))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(o-16))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o-12))) = d0
	d1 = Fn9499(m, p)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o-8))) = d1
	i = r
	goto d
ao:
	be = 0
	bf = m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, aa, av, p, be, be, bb, g, f)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if bf != 0 {
		H = bf
		goto j
	}
	goto ap
aq:
	if p == 0 {
		goto aG
	}
	aw = 0
	bg = Fn25594(m, h - -64, p, aw, aw, aw)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn23063(m, av, aa, bg)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn25590(m, bg)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	B = cH
	goto D
aG:
	cC = Fn25586(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn23063(m, av, aa, cC)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	B = cE
	goto D
ar:
	cM = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cM)
	goto C
A:
	if g != -1 {
		A = g
		ac = 8
		goto B
	}
	cP = Fn26959(m, ab)
	a = m.M
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	A = cP
	ac = cQ
	goto B
k:
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cO)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto C
as:
	bh = ac&31 | A<<5
	goto at
au:
	if ad == 0 {
		goto aH
	}
	cT = m.G0
	s = cT - 16
	m.G0 = s
	c = Fn23051(m, ad)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23939072
	cV = Fn26707(m, c+92, e)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(bi)
	bj = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = bj
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bj
	cX = Fn25586(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ae = Fn25595(m, c+284, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 0
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = bA
	Fn26696(m, c+156)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn26696(m, c+220)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bk
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+108))
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, bk, 1, s+12)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bl = 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+108))
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, bl, bl, s+12)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+108))
	dc = m.T0[db].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 2, 1, s+12)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+108))
	dg = m.T0[df].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 3, 1, s+12)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di <= 0 {
		goto aI
	}
aJ:
	dn = Fn24648(m, ae, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = dn
	Fn24686(m, c, ae, f)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ay != 0 {
		goto aK
	}
aL:
	m.G0 = s + 16
	af = c
	goto l
aH:
	af = 0
	goto l
aI:
	dj = Fn24770(m, ae)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn22874(m, dj, ae, f)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dl
	goto aJ
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+208))
	bm = m.T0[dr].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(bm)
	if bm != 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 4503599627370496
	bp = -1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = bp
	goto aL
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dt = *(*int32)(unsafe.Add(a, uint32(bn)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+212))
	ej = m.T0[du].(func(*base.Module, int32) float64)(m, bn)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = ej
	bo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dw = *(*int32)(unsafe.Add(a, uint32(bo)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+216))
	dy = m.T0[dx].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bp = dy
	goto aN
av:
	af = 0
	goto l
aw:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	H = 0
	goto j
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	m.T0[dJ].(func(*base.Module, int32))(m, B)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	br = 0
	goto ay
aA:
	Fn2381(m, bt, 8925795)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	i = r
	goto d
az:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25015(m, H, 1, dL, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs <= 0 {
		goto aB
	}
	Fn2381(m, bs, 8642790)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	i = r
	goto d
aC:
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)+68))
	m.T0[dQ].(func(*base.Module, int32, int32))(m, I, bv)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(dS)
	goto aD
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+92))
	m.T0[dW].(func(*base.Module, int32, int32))(m, I, r)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto aF
ah:
	Fn9443(m, Z)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto ai
aj:
	Fn9443(m, bw)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto ak
al:
	bx = -1
	goto am
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, aE, aF, aG, aH, aI, aJ, P, ch, ci, aK, aL, aM, aN, Q int32
	var cj, aO, aP, j, k, R, c, b, d, aQ, ck, t, o, cl, cm, cn int32
	var co, cp, aR, aS, aT, aU, aV, aW, aX, S, cq, cr, aY, aZ, G, a0 int32
	var cs, ct, u, a1, a2, T, cu, a3, a4, U, V, a5, a6, l, h, a7 int32
	var cv, W, x, y, cw, a8, cx, z, X, Y, Z, a9, A, cy, cz, aa int32
	var ab, ba, cA, cB, v, bb, ac, ad, bc, ae, bd, af, ag, cC, w, ah int32
	var ai, be, aj, bf, ak, al, cD, B, n, e, i, cE, am, bg, bh, bi int32
	var bj, bk, bl, an, cF, cG, bm, bn, H, bo, cH, cI, ao, bp, cJ, I int32
	var J, bq, br, bs, bt, bu, bv, ap, cK, cL, bw, bx, cM, K, L, by int32
	var bz, bA, bB, bC, bD, aq, cN, cO, bE, bF, ar, C, N, bG, cP, as int32
	var bH, bI, bJ, bK, bL, bM, at, cQ, cR, bN, bO, au, bP, av, bQ, bR int32
	var bS, bT, bU, bV, aw, cS, cT, bW, bX, O, ax, bY, cU, bZ, cV, ay int32
	var b0, b1, b2, b3, b4, b5, az, cW, cX, b6, b7, aA, b8, aB, b9, ca int32
	var cb, cc, cd, ce, aC, cY, cZ, cf, cg, D, aD, c0, c1, p, q, r int32
	var s, f, g int32
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(E-F) < uint32(l1) {
		goto r
	}
	aM = F
	aN = E
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q&65280 != 0 {
		goto t
	}
	aO = 0
	aP = 0
u:
	j = l0
	k = l1
	R = aP
	c = aM
	b = aO
	d = aN
n:
	if R == 0 {
		goto v
	}
	if uint32(b-12363) < 9 {
		goto f
	}
	if b == 230 {
		goto f
	}
	if uint32(b-596) < 150 {
		goto f
	}
	if b == 12791 {
		goto f
	}
	if 29 < uint32(b-12459) {
		l = j
		h = k
		goto j
	}
f:
	t = 22410800
	o = 3
w:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if cl == b {
		goto x
	}
	if o == 27 {
		l = j
		h = k
		goto j
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(t+4))))
	if b == cm {
		goto y
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(t+8))))
	if b == cn {
		goto z
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(t+12))))
	if b == co {
		u = o
		goto g
	}
	t = t + 16
	o = o + 4
	goto w
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aF = 1
	aG = E - aE - 16
	aH = int32(uint32(aG) >> (uint(aF) % 32))
	if uint32(l1) < uint32(aH) {
		goto A
	}
	aI = l1
B:
	aJ = aI + aG
	P = Fn9507(m, aE, aF, aJ, 17)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if P == 0 {
		f = F
		g = E
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aK = 16
	aL = P + aK
	aM = aL + (F - ci) - aK
	aN = aL + aJ
	goto s
A:
	aI = aH
	goto B
b:
	return
C:
	aO = cj
	aP = 1
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Q & 255
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Q)>>6)&67108860)+uint32(_consts[32]))))
	goto C
c:
	j = p
	k = q
	R = 0
	c = r
	d = s
	goto n
D:
	bZ = d - c
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cV != 3 {
		goto E
	}
	aB = e + 2
	if uint32(aB) <= uint32(bZ) {
		D = c
		aD = d
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ca = 1
	cb = d - b9 - 16
	cc = int32(uint32(cb) >> (uint(ca) % 32))
	if uint32(aB) < uint32(cc) {
		goto F
	}
	cd = aB
G:
	ce = cd + cb
	aC = Fn9507(m, b9, ca, ce, 17)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	if aC == 0 {
		f = c
		g = d
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aC
	cf = 16
	cg = aC + cf
	D = cg + (c - cZ) - cf
	aD = cg + ce
o:
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(i)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>7)&510)+uint32(_consts[33]))))
	c1 = c0 + 33
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(c1)
	p = n
	q = e
	r = D + 2
	s = aD
	goto c
k:
	bG = d - c
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cP != 2 {
		goto H
	}
	av = C + 2
	if uint32(av) <= uint32(bG) {
		O = c
		ax = d
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bR = 1
	bS = d - bQ - 16
	bT = int32(uint32(bS) >> (uint(bR) % 32))
	if uint32(av) < uint32(bT) {
		goto I
	}
	bU = av
J:
	bV = bU + bS
	aw = Fn9507(m, bQ, bR, bV, 17)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	if aw == 0 {
		f = c
		g = d
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aw
	bW = 16
	bX = aw + bW
	O = bX + (c - cT) - bW
	ax = bX + bV
p:
	bY = 8
	cU = N<<(uint(bY)%32) | int32(uint32(N&65280)>>(uint(bY)%32))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(cU)
	p = ar
	q = C
	r = O + 2
	s = ax
	goto c
K:
	if uint32(i) <= 255 {
		goto L
	}
	if 32511 < uint32(i) {
		goto D
	}
	ar = n
	C = e
	N = i
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2743, l2)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(I-J) {
		p = l
		q = h
		r = J
		s = I
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	br = 1
	bs = I - bq - 16
	bt = int32(uint32(bs) >> (uint(br) % 32))
	if uint32(h) < uint32(bt) {
		goto N
	}
	bu = h
O:
	bv = bu + bs
	ap = Fn9507(m, bq, br, bv, 17)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	if ap == 0 {
		f = J
		g = I
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	bw = 16
	bx = ap + bw
	p = l
	q = h
	r = bx + (J - cL) - bw
	s = bx + bv
	goto c
h:
	if 127 < uint32(i) {
		goto K
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cE != 0 {
		goto P
	}
	ao = c
	bp = d
Q:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(i)
	p = n
	q = e
	r = ao + 1
	s = bp
	goto c
l:
	switch b - 65093 {
	case 0:
		ar = l
		C = h
		N = 9022
		goto k
	case 1:
		goto R
	default:
	}
	if 191 < uint32(b-63773) {
		B = 0
		goto q
	}
	ah = 6
	ai = 0
S:
	be = ah + ai
	aj = int32(uint32(be) >> 1)
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be&-2)+uint32(_consts[34]))))
	if b < bf {
		goto T
	}
	if uint32(b) <= uint32(bf) {
		goto U
	}
	ak = ah
	al = aj + 1
V:
	if al <= ak {
		ah = ak
		ai = al
		goto S
	}
	B = 0
q:
	if b == 0 {
		n = l
		e = h
		i = B
		goto h
	}
	if B == 0 {
		goto M
	}
	n = l
	e = h
	i = B
	goto h
d:
	if w != 0 {
		n = l
		e = h
		i = w
		goto h
	}
	goto l
i:
	if 42663 < uint32(b-131083) {
		w = v
		goto d
	}
	if v != 0 {
		w = v
		goto d
	}
	bb = b - 131072
	ac = 302
	ad = 0
W:
	bc = ac + ad
	ae = int32(uint32(bc) >> 1)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc&-2)+uint32(_consts[35]))))
	if bb < bd {
		goto X
	}
	if uint32(bb) <= uint32(bd) {
		goto Y
	}
	af = ac
	ag = ae + 1
Z:
	if ag <= af {
		ac = af
		ad = ag
		goto W
	}
	goto l
m:
	if 12287 < uint32(b-7680) {
		w = z
		goto d
	}
	if z != 0 {
		w = z
		goto d
	}
	X = 408
	Y = 0
aa:
	Z = X + Y
	a9 = 1
	A = Z >> (uint(a9) % 32)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(Z&2147483646<<(uint(a9)%32))+uint32(_consts[36]))))
	if uint32(b) < uint32(cy) {
		goto ab
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1|2)+uint32(_consts[36]))))
	if uint32(b&65535) <= uint32(cz) {
		goto ac
	}
	aa = X
	ab = A + 1
ad:
	if ab <= aa {
		X = aa
		Y = ab
		goto aa
	}
	v = 0
	goto i
e:
	cw = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[37])))
	a8 = 1
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw+y<<(uint(a8)%32)+b<<(uint(a8)%32)))))
	z = cx
	goto m
ae:
	W = 0
	if uint32(b) < 12288 {
		z = W
		goto m
	}
	if uint32(b) < 12544 {
		x = 1
		y = -12288
		goto e
	}
	if uint32(b) < 19968 {
		z = W
		goto m
	}
	if uint32(b) < 40960 {
		x = 2
		y = -19968
		goto e
	}
	if 65280 <= uint32(b) {
		goto af
	}
	if uint32(b-64107) < 4294967204 {
		goto l
	}
	x = 4
	y = -64015
	goto e
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cv | (u<<8 + 256)
	f = c
	g = d
	goto a
j:
	a7 = 0
	if 1119 < uint32(b) {
		goto ae
	}
	x = a7
	y = a7
	goto e
g:
	if k == 0 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = 2
	T = u + (base.B2i32(b == 596)|base.B2i32(b == 652)|base.B2i32(uint32(b-601) < uint32(a2)))&base.B2i32(a1 == 769)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(a2)%32))+uint32(_consts[38]))))
	if a1 == cu {
		goto ai
	}
	a3 = T
aj:
	U = j
	V = k
	a5 = a3<<1 + 22434752
ak:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if a6 != 0 {
		n = U
		e = V
		i = a6
		goto h
	}
	l = U
	h = V
	goto j
y:
	u = o - 2
	goto g
z:
	u = o - 1
	goto g
al:
	if l3 == 0 {
		f = c
		g = d
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cp == 0 {
		f = c
		g = d
		goto a
	}
	if uint32(d-c) <= 2 {
		goto am
	}
	G = c
	a0 = d
an:
	cs = 66
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(cs)
	ct = 10267
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ct)
	f = G + 3
	g = a0
	goto a
v:
	if k == 0 {
		goto al
	}
	aQ = 1
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	j = j + 4
	k = k - aQ
	R = aQ
	b = ck
	goto n
x:
	u = o - 3
	goto g
am:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = 3
	aU = d - aR - 16
	aV = int32(uint32(aU) >> (uint(aS) % 32))
	if uint32(aV) <= uint32(aT) {
		goto ao
	}
	aW = aV
ap:
	aX = aW + aU
	S = Fn9507(m, aR, aS, aX, 17)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if S == 0 {
		f = c
		g = d
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	aY = 16
	aZ = S + aY
	G = aZ + (c - cr) - aY
	a0 = aX + aZ
	goto an
ao:
	aW = aT
	goto ap
ai:
	a4 = 1
	U = j + 4
	V = k - a4
	a5 = T<<(uint(a4)%32) + 22410736
	goto ak
ah:
	if l3 == 0 {
		goto ag
	}
	a3 = u
	goto aj
af:
	if uint32(b) <= 65509 {
		x = 3
		y = -65280
		goto e
	}
	v = W
	goto i
ac:
	ba = 0
	if A < ba {
		v = ba
		goto i
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[39]))))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[36]))))
	v = b + cA - cB
	goto i
ab:
	aa = A - 1
	ab = Y
	goto ad
Y:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[40]))))
	w = cC
	goto d
X:
	af = ae - 1
	ag = ad
	goto Z
R:
	ar = l
	C = h
	N = 9021
	goto k
U:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[41]))))
	B = cD
	goto q
T:
	ak = aj - 1
	al = ai
	goto V
P:
	am = e + 4
	if uint32(d-c) < uint32(am) {
		goto aq
	}
	H = c
	bo = d
ar:
	cH = 66
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(cH)
	cI = 10267
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	ao = H + 3
	bp = bo
	goto Q
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bh = 1
	bi = d - bg - 16
	bj = int32(uint32(bi) >> (uint(bh) % 32))
	if uint32(am) < uint32(bj) {
		goto as
	}
	bk = am
at:
	bl = bk + bi
	an = Fn9507(m, bg, bh, bl, 17)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if an == 0 {
		f = c
		g = d
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = an
	bm = 16
	bn = an + bm
	H = bn + (c - cG) - bm
	bo = bn + bl
	goto ar
as:
	bk = bj
	goto at
N:
	bu = bt
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2743, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= uint32(K-L) {
		p = n
		q = e
		r = L
		s = K
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bz = 1
	bA = K - by - 16
	bB = int32(uint32(bA) >> (uint(bz) % 32))
	if uint32(e) < uint32(bB) {
		goto au
	}
	bC = e
av:
	bD = bC + bA
	aq = Fn9507(m, by, bz, bD, 17)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	if aq == 0 {
		f = L
		g = K
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aq
	bE = 16
	bF = aq + bE
	p = n
	q = e
	r = bF + (L - cO) - bE
	s = bF + bD
	goto c
au:
	bC = bB
	goto av
H:
	as = C + 6
	if uint32(bG) < uint32(as) {
		goto aw
	}
	au = c
	bP = d
ax:
	*(*int32)(unsafe.Add(a, uint32(au))) = 1361585179
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	O = au + 4
	ax = bP
	goto p
aw:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bI = 1
	bJ = d - bH - 16
	bK = int32(uint32(bJ) >> (uint(bI) % 32))
	if uint32(as) < uint32(bK) {
		goto ay
	}
	bL = as
az:
	bM = bL + bJ
	at = Fn9507(m, bH, bI, bM, 17)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	if at == 0 {
		f = c
		g = d
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = at
	bN = 16
	bO = at + bN
	au = bO + (c - cR) - bN
	bP = bO + bM
	goto ax
ay:
	bL = bK
	goto az
I:
	bU = bT
	goto J
E:
	ay = e + 6
	if uint32(bZ) < uint32(ay) {
		goto aA
	}
	aA = c
	b8 = d
aB:
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1344807963
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	D = aA + 4
	aD = b8
	goto o
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b1 = 1
	b2 = d - b0 - 16
	b3 = int32(uint32(b2) >> (uint(b1) % 32))
	if uint32(ay) < uint32(b3) {
		goto aC
	}
	b4 = ay
aD:
	b5 = b4 + b2
	az = Fn9507(m, b0, b1, b5, 17)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	if az == 0 {
		f = c
		g = d
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = az
	b6 = 16
	b7 = az + b6
	aA = b7 + (c - cX) - b6
	b8 = b7 + b5
	goto aB
aC:
	b4 = b3
	goto aD
F:
	cd = cc
	goto G
}
func Fn4571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, bX, b, az, aA, bY, v, bZ, aB, aC, b0, aD, b1, w, aE, aF int32
	var b2, aG, x, S, T, b3, b4, aH, b5, b6, aI, aJ, aK, U, V, W int32
	var X, b7, Y, aL, Z, b8, p, b9, ca, aM, cb, aN, y, aO, aP, cc int32
	var cd, aQ, z, ce, cf, cg, aR, ch, aS, aT, q, aU, A, ci, cj, ck int32
	var cl, aV, cm, aa, aW, aX, aY, aZ, B, ab, a0, a1, cn, ac, co, cp int32
	var C, a2, ad, a3, a4, cq, ae, af, a5, D, cr, cs, ct, a6, cu, a7 int32
	var a8, a9, ba, cv, cw, g, bb, cx, cy, ag, ah, cz, bc, ai, bd, E int32
	var F, cA, be, cB, cC, bf, aj, bg, ak, G, bh, bi, cD, bj, bk, cE int32
	var c, cF, cG, bl, cH, cI, al, j, cJ, cK, cL, bm, cM, bn, bo, cN int32
	var cO, cP, cQ, cR, cS, bp, cT, cU, d, cV, cW, cX, cY, bq, cZ, br int32
	var c0, c1, bs, c2, c3, c4, c5, c6, c7, c8, c9, bt, da, bu, bv, bw int32
	var db, dc, dd, H, de, bx, by, df, dg, dh, di, r, am, bz, I, dj int32
	var dk, dl, an, dm, dn, do, dp, J, dq, dr, ds, K, bA, L, dt, du int32
	var dv, dw, dx, h, bB, dy, dz, ao, ap, dA, bC, aq, bD, N, O, dB int32
	var bE, dC, dD, bF, ar, bG, as, i, at, dE, k, dF, bH, dG, dH, dI int32
	var au, dJ, bI, dK, bJ, bK, dL, dM, e, dN, dO, bL, dP, dQ, av, l int32
	var dR, dS, dT, bM, dU, bN, dV, f, dW, dX, bO, dY, dZ, aw, n, d0 int32
	var d1, d2, bP, d3, bQ, d4, ax, d5, d6, d7, P, bR, s, d8, d9, bS int32
	var ea, eb, ec, ed, Q, bT, ee, ef, ay, eg, o, eh, bU, ei, ej, ek int32
	var t, el, em, bV, en, eo, u, ep, eq, bW, er int32
	var es float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b9, cf, cj, cs, cw, cx, cR, cT, dh, dr, dx, dy, d6, ea, ec
	R = 0
	bX = m.G0
	b = bX - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(az-3) <= 4294967293 {
		goto F
	}
	v = l0 + 48
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bZ != 6 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if aD != 0 {
		w = aD
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, 12))
	aG = 0
	x = b1
H:
	S = 5
	if az == 1 {
		p = S
		goto d
	}
	T = l0 - -64
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b3 == 4 {
		goto I
	}
	aH = 2
	b5 = Fn9553(m, T, b+84, aH)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto J
	}
	aI = 9
	aJ = T
	aK = aH
K:
	U = aI
	V = 0
	W = aJ
	X = aK
n:
	Fn9530(m, U, X, 0, V, W)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	return
o:
	aP = aN + aO
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(aP)+20)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cd
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = y
	z = y + x
	ce = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(ce) <= uint32(z) {
		goto L
	}
	aS = y
	aT = aQ
M:
	q = aG + 16
	if x != 0 {
		goto N
	}
O:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = z
	A = z + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(ci) <= uint32(A) {
		goto P
	}
	aV = aU
Q:
	cm = 95
	*(*uint8)(unsafe.Add(a, uint32(A+aV+15))) = uint8(cm)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = A
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aX = aW & -3
	aY = b + 127
	if aW < 0 {
		goto R
	}
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+127)) = uint8(cp)
	C = aX
	a2 = aY
S:
	ad = a2 - 1
	a3 = 10
	a4 = base.I32_div_u_s(C, a3)
	cq = C - a4*a3 | 48
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cq)
	if 9 < uint32(C) {
		C = a4
		a2 = ad
		goto S
	}
	ae = ad
T:
	af = aY - ae
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = af + a5
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(cr) <= uint32(D) {
		goto U
	}
	a7 = a5
	a8 = aa
V:
	if af != 0 {
		goto W
	}
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = D
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(a9+D)+16)) = uint8(ba)
	if l2 == ba {
		goto p
	}
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if cv&1 == 0 {
		goto p
	}
	cw = 25638516
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb == 0 {
		goto Y
	}
	ag = bb
Z:
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	cz = *(*int32)(unsafe.Add(a, _consts[46]))
	bc = *(*int32)(unsafe.Add(a, uint32(ah+(cz|ag)<<2)))
	if bc == -1 {
		goto aa
	}
	ai = bc + ah
	bd = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bd == g {
		ak = ai
		goto q
	}
	E = ai
	F = bd
ab:
	cA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cA != ag {
		goto f
	}
	if F == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if be != cB {
		goto f
	}
	cC = Fn28009(m, F+16, g+16, be)
	a = m.M
	if cC == 0 {
		ak = E
		goto q
	}
f:
	bf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bf == -1 {
		goto ac
	}
	aj = bf + ah
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bg != g {
		E = aj
		F = bg
		goto ab
	}
	ak = aj
q:
	G = ak
r:
	if G == 0 {
		goto ad
	}
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cW = *(*int32)(unsafe.Add(a, _consts[47]))
	if cV != cW {
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if cX&2 != 0 {
		goto ae
	}
af:
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if c5&1 != 0 {
		goto ag
	}
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bt == 0 {
		goto ai
	}
	da = *(*int32)(unsafe.Add(a, uint32(bt)+256))
	bu = da
aj:
	if bu != 1 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bv == 0 {
		goto ak
	}
	Fn27129(m, bv)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = dd
al:
	if H != 0 {
		goto am
	}
an:
	by = 0
	Fn8929(m, by, 2, 8489214, by)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dh = Fn11316(m, 25638516, dg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ep&64 != 0 {
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	bW = eq - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto g
	}
	Fn9443(m, u)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	b9 = Fn11745(m, b+88, p, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = aM
	y = p
	aO = cb
	goto o
J:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		p = S
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = aL + 5
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(Z) < uint32(b8) {
		aN = Y
		y = Z
		aO = aL
		goto o
	}
	p = Z
	goto d
F:
	aA = 1
	Fn9529(m, aA, 2)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		aI = aA
		aJ = R
		aK = R
		goto K
	}
a:
	return
m:
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b2 = Fn28022(m, w+aE)
	a = m.M
	if aF == b2 {
		aG = w
		x = aF
		goto H
	}
	U = 9
	V = aE
	W = v
	X = 1
	goto n
G:
	aB = 1
	aC = Fn9547(m, v, aB)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aC != 0 {
		w = aC
		goto m
	}
	U = 9
	V = 16
	W = v
	X = aB
	goto n
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	p = S
	goto d
L:
	cf = Fn11745(m, b+88, z, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = ch
	aT = aR
	goto M
N:
	base.MemoryCopy(m, aS+aT+16, q, x)
	goto O
P:
	cj = Fn11745(m, b+88, A, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aV = cl
	goto Q
R:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+127)) = uint8(aZ)
	B = aZ - aX
	ab = b + 126
ao:
	a0 = 10
	a1 = base.I32_div_u_s(B, a0)
	cn = B - a1*a0 | 48
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cn)
	ac = ab - 1
	if 9 < uint32(B) {
		B = a1
		ab = ac
		goto ao
	}
	co = 45
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(co)
	ae = ac
	goto T
U:
	cs = Fn11745(m, b+88, D, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = cu
	a8 = a6
	goto V
W:
	base.MemoryCopy(m, a7+a8+16, ae, af)
	goto X
ap:
	Fn9443(m, j)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto c
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if el&64 != 0 {
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	bV = em - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto c
	}
	Fn9443(m, t)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto c
t:
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ee != 0 {
		goto i
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ef != 8 {
		goto i
	}
	if Q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+240)) = bT
	*(*int32)(unsafe.Add(a, uint32(Q)+236)) = 3460
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg + 1
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	if o == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	bU = eh - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU == 0 {
		goto aq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ej&-1008 != 0 {
		goto e
	}
	Fn11215(m, o)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[50])) = ay
	goto h
p:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if dw&2 != 0 {
		goto u
	}
	dx = 25546828
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bB == 0 {
		goto ar
	}
	ao = bB
as:
	ap = *(*int32)(unsafe.Add(a, _consts[51]))
	dA = *(*int32)(unsafe.Add(a, _consts[52]))
	bC = *(*int32)(unsafe.Add(a, uint32(ap+(dA|ao)<<2)))
	if bC == -1 {
		goto at
	}
	aq = bC + ap
	bD = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bD == h {
		as = aq
		goto v
	}
	N = aq
	O = bD
au:
	dB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dB != ao {
		goto j
	}
	if O == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bE != dC {
		goto j
	}
	dD = Fn28009(m, O+16, h+16, bE)
	a = m.M
	if dD == 0 {
		as = N
		goto v
	}
j:
	bF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bF == -1 {
		goto av
	}
	ar = bF + ap
	bG = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bG != h {
		N = ar
		O = bG
		goto au
	}
	as = ar
v:
	i = as
w:
	if i == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = dE + 1
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	if k == 0 {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = dF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH == 0 {
		goto aw
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dH&-1008 != 0 {
		goto k
	}
	Fn11215(m, k)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[50])) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	if bI&65280 == 0 {
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	goto h
l:
	dq = *(*int32)(unsafe.Add(a, _consts[53]))
	dr = Fn9574(m, l1, dq)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = K - 16
	*(*int32)(unsafe.Add(a, uint32(bA))) = J
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if dt&64 == 0 {
		goto ax
	}
ay:
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(K-4))) = uint8(dv)
	*(*int32)(unsafe.Add(a, uint32(K-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(K-12))) = L
	Q = J
	bT = bA
	goto t
Y:
	cx = Fn11774(m, g)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = cy
	goto Z
aa:
	G = 0
	goto r
ac:
	G = 0
	goto r
ad:
	bh = *(*int32)(unsafe.Add(a, _consts[54]))
	if bh == -1 {
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, _consts[55]))
	if bi < bh {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn8929(m, 0, 2, 9242532, b+32)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
x:
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	if bj == -1 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, _consts[57]))
	if bk < bj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	Fn8929(m, 0, 2, 9242472, b+16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
y:
	c = Fn27117(m, q)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if c != 0 {
		goto az
	}
aA:
	if c == 0 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+732))
	if cH == 0 {
		goto aC
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+724))
	al = cI
z:
	j = Fn4572(m, al)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if c != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn8929(m, 0, 2, 9038039, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&64 != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	bn = cM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto b
	}
	if bm&128 == 0 {
		goto ap
	}
	Fn28045(m, j)
	a = m.M
	goto b
aF:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cN = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	cO = *(*int32)(unsafe.Add(a, _consts[47]))
	cP = Fn11520(m, bo+16, cN, c, cO)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto b
	}
	cR = 25546668
	cS = *(*int32)(unsafe.Add(a, _consts[55]))
	bp = 1
	*(*int32)(unsafe.Add(a, _consts[55])) = cS + bp
	cT = 25546672
	cU = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cU + bp
	J = c
	goto l
az:
	if c == 0 {
		goto aG
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+256))
	bl = cG
aH:
	if bl != 1 {
		goto aF
	}
	goto aA
aG:
	bl = 1
	goto aH
aB:
	al = 9328803
	goto z
aC:
	al = 9303208
	goto z
aD:
	Fn27116(m, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aE
ae:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = Fn27163(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if bq != 0 {
		goto aI
	}
aJ:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn27129(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto af
aI:
	br = bq
aK:
	Fn27143(m, br)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = Fn27163(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bs != 0 {
		br = bs
		goto aK
	}
	goto aJ
ag:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c7 = Fn27164(m, c6, 9207069)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn27143(m, c7)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ah
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = 0
	if r == am {
		an = am
		goto A
	}
	bz = r + 580
aL:
	I = *(*int32)(unsafe.Add(a, uint32(bz)))
	if I == 0 {
		an = am
		goto A
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dk = Fn28015(m, dj, 8669135)
	a = m.M
	if dk != 0 {
		bz = I
		goto aL
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+8))
	an = dl
A:
	es = Fn11789(m, an, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if base.F64_ge(es, float64(7.2)) == 0 {
		J = r
		goto l
	}
	dn = Fn27164(m, r, 9157087)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn27143(m, dn)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	J = r
	goto l
ai:
	bu = 1
	goto aj
ak:
	bw = Fn27117(m, q)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bw
	H = bw
	goto al
am:
	if H == 0 {
		goto aM
	}
	de = *(*int32)(unsafe.Add(a, uint32(H)+256))
	bx = de
aN:
	if bx != 1 {
		goto s
	}
	goto an
aM:
	bx = 1
	goto aN
ax:
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = du + 1
	goto ay
u:
	bJ = *(*int32)(unsafe.Add(a, _consts[54]))
	if bJ == -1 {
		goto B
	}
	bK = *(*int32)(unsafe.Add(a, _consts[55]))
	if bK < bJ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	Fn8929(m, 0, 2, 9242532, b+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
ar:
	dy = Fn11774(m, h)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = dz
	goto as
at:
	i = 0
	goto w
av:
	i = 0
	goto w
aw:
	Fn11600(m, k)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto k
B:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if dM&4 != 0 {
		goto aO
	}
	f = Fn27117(m, q)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if f != 0 {
		goto aP
	}
aQ:
	if f == 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+732))
	if dY == 0 {
		goto aS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+724))
	aw = dZ
C:
	n = Fn4572(m, aw)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if f != 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	Fn8929(m, 0, 2, 9038039, b+48)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bP&64 != 0 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	bQ = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto b
	}
	if bP&128 != 0 {
		goto aV
	}
	Fn9443(m, n)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto b
D:
	d5 = *(*int32)(unsafe.Add(a, _consts[53]))
	d6 = Fn9574(m, l1, d5)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = P - 16
	*(*int32)(unsafe.Add(a, uint32(bR))) = ax
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if d8&64 == 0 {
		goto aW
	}
aX:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(P-4))) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(P-8))) = bS
	*(*int32)(unsafe.Add(a, uint32(P-12))) = s
	ea = Fn11293(m, 25546828, s, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = 25546668
	ed = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ed + 1
	Q = ax
	bT = bR
	goto t
aO:
	e = Fn27118(m, q)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if e != 0 {
		goto aY
	}
aZ:
	if e == 0 {
		goto a0
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+732))
	if dP == 0 {
		goto a1
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+724))
	av = dQ
E:
	l = Fn4572(m, av)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if e != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	Fn8929(m, 0, 2, 9038039, b - -64)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bM&64 != 0 {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l)))
	bN = dU - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto b
	}
	if bM&128 != 0 {
		goto a4
	}
	Fn9443(m, l)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto b
aY:
	if e == 0 {
		goto a5
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+256))
	bL = dO
a6:
	if bL != 1 {
		ax = e
		goto D
	}
	goto aZ
a5:
	bL = 1
	goto a6
a0:
	av = 9328803
	goto E
a1:
	av = 9303208
	goto E
a2:
	Fn27116(m, e)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto a3
a4:
	Fn28045(m, l)
	a = m.M
	goto b
aP:
	if f == 0 {
		goto a7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+256))
	bO = dX
a8:
	if bO != 1 {
		ax = f
		goto D
	}
	goto aQ
a7:
	bO = 1
	goto a8
aR:
	aw = 9328803
	goto C
aS:
	aw = 9303208
	goto C
aT:
	Fn27116(m, f)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aU
aV:
	Fn28045(m, n)
	a = m.M
	goto b
aW:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d9 + 1
	goto aX
aq:
	Fn11600(m, o)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aK, cn, b, co, cp, cq, cr, K, cs, aL, ct, cu, cv, L, aM, N int32
	var cw, O, cx, cy, aN, cz, P, u, aO, aP, aQ, cA, cB, cC, cD, Q int32
	var aR, aS, R, cE, S, v, cF, cG, aT, cH, T, U, aU, aV, aW, cI int32
	var cJ, cK, V, aX, W, cL, X, cM, cN, aY, cO, aZ, Y, a0, cP, Z int32
	var aa, a1, cQ, a2, o, p, a3, cR, cS, g, a4, cT, cU, a5, q, w int32
	var cV, cW, x, ab, a6, ac, cX, ad, cY, cZ, a7, c0, a8, a9, ba, c1 int32
	var ae, bb, af, c2, ag, c3, c4, bc, c5, bd, ah, be, bf, c6, bg, bh int32
	var ai, c7, aj, c8, c9, da, ak, bi, db, bj, y, bk, dc, al, am, bl int32
	var z, dd, de, df, bm, dg, bn, r, bo, dh, an, bp, bq, di, d, e int32
	var br, bs, dj, dk, ao, bt, dl, dm, dn, A, do, bu, dp, ap, dq, dr int32
	var aq, ds, ar, dt, as, du, dv, dw, s, bv, dx, bw, B, dy, dz, dA int32
	var bx, dB, by, bz, bA, C, dC, dD, dE, dF, bB, dG, dH, dI, dJ, dK int32
	var bC, D, bD, at, dL, au, dM, dN, bE, dO, bF, bG, bH, bI, bJ, av int32
	var bK, aw, E, bL, bM, dP, ax, dQ, dR, bN, F, ay, bO, bP, dS, az int32
	var G, bQ, aA, dT, aB, dU, dV, bR, dW, bS, bT, bU, bV, bW, aC, dX int32
	var aD, dY, dZ, bX, d0, bY, bZ, b0, b1, b2, b3, d1, b4, b5, d2, d3 int32
	var d4, b6, c, d5, d6, b7, t, d7, aE, d8, aF, d9, ea, eb, b8, aG int32
	var ec, b9, H, ca, ed, aH, aI, cb, cc, I, ee, ef, eg, cd, eh, ce int32
	var cf, ei, cg, ch, h, aJ, ci, J, cj, ej, ek, ck, cl, i, j, k int32
	var f, l, el, n, em, en, cm, eo int32
	var ep, eq, er, es, et int64
	var eu float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cq, cx, cF, cM, cY, c3, c8, de, du, dz, dD, dM, dU, dY, d9, ef
	aK = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+24))
	if cp == aK {
		goto m
	}
	aQ = 12
	if l3&4352 != 0 {
		S = l2
		v = aQ
		goto g
	}
	cA = Fn11261(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cC = Fn4672(m, l0, l1, l2, b+48, l3&14)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == -1 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Q == 0 {
		goto o
	}
	aR = b + 48
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aS + 12
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(R) < uint32(cE) {
		T = aR
		U = Q
		aU = R
		aV = aS
		goto p
	}
	S = aR
	v = R
g:
	cF = Fn11745(m, b+40, v, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	T = S
	U = aT
	aU = v
	aV = cH
p:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aU
	aW = U + aV
	cI = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = cI
	es = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = es
	cJ = Fn4677(m, b+40, l0, l1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == -1 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = aX + 2
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(W) < uint32(cL) {
		aZ = V
		Y = W
		a0 = aX
		goto s
	}
	X = W
t:
	cM = Fn11745(m, b+40, X, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = aY
	Y = X
	a0 = cO
s:
	cP = 10272
	*(*uint16)(unsafe.Add(a, uint32(aZ+a0)+16)) = uint16(cP)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	aa = *(*int32)(unsafe.Add(a, uint32(T)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if a1 != 0 {
		goto u
	}
	al = Y
	am = Z
v:
	bl = al - 1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bl
	z = al + 9
	dd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(dd) <= uint32(z) {
		goto w
	}
	bn = bl
	r = am
x:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	bo = bn + r
	dh = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(bo)+24)) = uint16(dh)
	et = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = et
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	bp = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bp != 0 {
		goto y
	}
	aH = z
	aI = r
z:
	cb = 1
	cc = aH - cb
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cc
	I = aH + cb
	ee = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ee) <= uint32(I) {
		goto A
	}
	ce = aI
	cf = cc
B:
	ei = 15145
	*(*uint16)(unsafe.Add(a, uint32(ce+cf)+16)) = uint16(ei)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = I
	ch = I
	h = l3
	aJ = l4
	ci = cg
	J = b
C:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(ch+ci)+16)) = uint8(cj)
	if h&1536 != 0 {
		goto D
	}
E:
	ck = h & 2048
	if ck != 0 {
		goto F
	}
	cl = -1
G:
	i = h
	j = aJ
	k = cl
	f = J
	l = base.B2i32(ck == 0)
c:
	Fn11805(m, f+48)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if i&2048 == 0 {
		goto h
	}
	if l != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
d:
	m.G0 = f + 96
	return k
e:
	i = l3
	j = l4
	k = -1
	f = b
	l = 1
	goto c
m:
	cq = Fn11745(m, b+40, 12, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 12
	aL = K + cs
	ep = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = ep
	ct = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = ct
	cu = Fn4677(m, b+40, l0, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aM + 15
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(N) < uint32(cw) {
		P = N
		u = L
		aO = aM
		goto J
	}
	O = N
K:
	cx = Fn11745(m, b+40, O, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	P = O
	u = aN
	aO = cz
J:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = P
	aP = u + aO
	eq = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(aP)+23)) = eq
	er = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = er
	ch = P
	h = l3
	aJ = l4
	ci = u
	J = b
	goto C
a:
	return 0
H:
	i = l3
	j = l4
	k = -1
	f = b
	l = 1
	goto c
I:
	O = 15
	goto K
n:
	i = l3
	j = l4
	k = -1
	f = b
	l = 1
	goto c
o:
	S = b + 48
	v = aQ
	goto g
q:
	i = l3
	j = l4
	k = -1
	f = b
	l = 1
	goto c
r:
	X = 2
	goto t
u:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a2 = 0
	o = cQ
	p = Z
	a3 = a1
L:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if cR&4 != 0 {
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	g = cS
	a4 = o + 24
N:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if cT != 0 {
		goto O
	}
	y = p
P:
	bk = a3 - 1
	if bk != 0 {
		a2 = g
		o = a4
		p = y
		a3 = bk
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	al = dc
	am = y
	goto v
M:
	g = a2
	a4 = o + 16
	goto N
O:
	if g == 0 {
		goto Q
	}
	a5 = g + 16
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l3&4096 != 0 {
		goto R
	}
	if p != 0 {
		goto S
	}
	ag = q
T:
	c3 = Fn11745(m, b+40, ag, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = bc
	ah = ag
	be = c5
U:
	if q != 0 {
		goto V
	}
W:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ah
	bg = bf
	bh = ah
X:
	ai = bh + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ai) < uint32(c7) {
		ak = ai
		bi = bg
		goto Y
	}
	aj = ai
Z:
	c8 = Fn11745(m, b+40, aj, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = aj
	bi = da
Y:
	db = 44
	*(*uint8)(unsafe.Add(a, uint32(ak+bi+15))) = uint8(db)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ak
	y = bj
	goto P
Q:
	Fn11882(m, 8496680, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto e
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bg = ae
	bh = c6
	goto X
R:
	w = Fn27198(m, l0, a5, q)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if w == 0 {
		goto ab
	}
	x = Fn28022(m, w)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab != 0 {
		goto ac
	}
	ad = x
ad:
	cY = Fn11745(m, b+40, ad, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = ad
	a9 = a7
	ba = c0
ae:
	if x != 0 {
		goto af
	}
ag:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = a8
	Fn28045(m, w)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ae != 0 {
		goto aa
	}
	aj = 1
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn8929(m, 0, 8, 9270013, b+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto e
ac:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = a6 + x
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ac) < uint32(cX) {
		a8 = ac
		a9 = ab
		ba = a6
		goto ae
	}
	ad = ac
	goto ad
af:
	base.MemoryCopy(m, a9+ba+16, w, x)
	goto ag
S:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	af = bb + q
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(af) < uint32(c2) {
		bd = p
		ah = af
		be = bb
		goto U
	}
	ag = af
	goto T
V:
	base.MemoryCopy(m, bd+be+16, a5, q)
	goto W
w:
	de = Fn11745(m, b+40, z, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dg = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = dg
	r = bm
	goto x
y:
	bq = b + 95
	di = *(*int32)(unsafe.Add(a, uint32(an)+16))
	d = di
	e = r
	br = 0
	bs = bp
ah:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if dj&4 != 0 {
		goto ai
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = dk
	bt = d + 24
aj:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch dl {
	case 0:
		H = e
		goto i
	case 1:
		goto ak
	default:
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b2 == 10 {
		goto ao
	}
	b4 = d
	b5 = b2
ap:
	switch b5&255 - 2 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	case 7:
		goto ax
	case 8, 9, 13, 15:
		goto ay
	case 10:
		goto az
	case 11:
		goto aA
	case 12:
		goto aB
	case 14:
		goto aC
	case 16:
		goto aD
	case 17:
		goto aE
	default:
		b6 = 8710982
	}
aF:
	c = b6
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11880(m, 8680952, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto e
aG:
	ed = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aH = ed
	aI = H
	goto z
ai:
	ao = br
	bt = d + 16
	goto aj
i:
	ca = bs - 1
	if ca != 0 {
		d = bt
		e = H
		br = ao
		bs = ca
		goto ah
	}
	goto aG
j:
	ec = 44
	*(*uint8)(unsafe.Add(a, uint32(b8+aG+15))) = uint8(ec)
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = aG
	H = b9
	goto i
k:
	d9 = Fn11745(m, b+40, aF, 0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b8 = eb
	aG = aF
	goto j
f:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aE = d7 + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aE) < uint32(d8) {
		b8 = t
		aG = aE
		goto j
	}
	aF = aE
	goto k
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b7 != 0 {
		t = b7
		goto f
	}
	aF = 1
	goto k
am:
	eu = *(*float64)(unsafe.Add(a, uint32(d)))
	Fn11748(m, b+40, eu, 6, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto l
ak:
	if e == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = bW + 4
	dX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aC) < uint32(dX) {
		bY = bW
		bZ = aC
		b0 = e
		goto aI
	}
	aD = aC
aJ:
	dY = Fn11745(m, b+40, aD, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d0 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = d0
	bZ = aD
	b0 = bX
aI:
	*(*int32)(unsafe.Add(a, uint32(bY+b0)+16)) = 1280070990
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = bZ
	t = b1
	goto f
al:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av < 0 {
		goto aK
	}
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(dR)
	bN = bq
	F = av
aL:
	ay = bN - 1
	bO = 10
	bP = base.I32_div_u_s(F, bO)
	dS = F - bP*bO | 48
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(dS)
	if 9 < uint32(F) {
		bN = ay
		F = bP
		goto aL
	}
	az = ay
aM:
	G = bq - az
	if e != 0 {
		goto aN
	}
	aB = G
aO:
	dU = Fn11745(m, b+40, aB, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = bR
	bT = aB
	bU = dW
aP:
	if G != 0 {
		goto aQ
	}
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bT
	t = bV
	goto f
an:
	if l3&4096 != 0 {
		goto aS
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if e != 0 {
		goto aT
	}
	au = D
aU:
	dM = Fn11745(m, b+40, au, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dO = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = dO
	bG = bE
	bH = au
aV:
	if D != 0 {
		goto aW
	}
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bH
	t = bJ
	goto f
aS:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	A = Fn9493(m, dn, 2, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ap = Fn27194(m, l0, A, bu+16, dp, b - -64)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dr == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	Fn8929(m, 0, 8, 8784507, b+16)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn9443(m, A)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto e
aY:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq == 0 {
		goto aZ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = ds + 1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ar) < uint32(dt) {
		s = ar
		bv = aq
		goto a0
	}
	as = ar
a1:
	du = Fn11745(m, b+40, as, 0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = as
	bv = dw
a0:
	dx = 39
	*(*uint8)(unsafe.Add(a, uint32(s+bv+15))) = uint8(dx)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = s
	B = ap + s
	dy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(dy) <= uint32(B) {
		goto a2
	}
	by = s
	bz = bw
a3:
	if ap != 0 {
		goto a4
	}
a5:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = B
	C = B + 1
	dC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(dC) <= uint32(C) {
		goto a6
	}
	bB = bA
a7:
	dG = 39
	*(*uint8)(unsafe.Add(a, uint32(bB+C+15))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = C
	Fn9443(m, A)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto l
aZ:
	as = 1
	goto a1
a2:
	dz = Fn11745(m, b+40, B, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dB = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = dB
	bz = bx
	goto a3
a4:
	base.MemoryCopy(m, by+bz+16, A, ap)
	goto a5
a6:
	dD = Fn11745(m, b+40, C, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = dF
	goto a7
aT:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = bD + D
	dL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(at) < uint32(dL) {
		bF = bD
		bG = e
		bH = at
		goto aV
	}
	au = at
	goto aU
aW:
	bI = 16
	base.MemoryCopy(m, bF+bG+bI, bC+bI, D)
	goto aX
aK:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(bK)
	aw = b + 94
	E = bK - av
a8:
	bL = 10
	bM = base.I32_div_u_s(E, bL)
	dP = E - bM*bL | 48
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(dP)
	ax = aw - 1
	if 9 < uint32(E) {
		aw = ax
		E = bM
		goto a8
	}
	dQ = 45
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dQ)
	az = ax
	goto aM
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = bQ + G
	dT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aA) < uint32(dT) {
		bS = e
		bT = aA
		bU = bQ
		goto aP
	}
	aB = aA
	goto aO
aQ:
	base.MemoryCopy(m, bS+bU+16, az, G)
	goto aR
aH:
	aD = 4
	goto aJ
aD:
	b6 = 8705109
	goto aF
ar:
	c = 8780740
	goto b
aq:
	c = 8800673
	goto b
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	c = 8493992
	goto b
aC:
	c = 8896023
	goto b
aB:
	c = 8891287
	goto b
av:
	c = 8414685
	goto b
aA:
	c = 8839066
	goto b
az:
	c = 8839331
	goto b
ax:
	c = 8869551
	goto b
au:
	c = 8758555
	goto b
at:
	c = 8494133
	goto b
as:
	c = 8459864
	goto b
aw:
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	c = d4 + 16
	goto b
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+16)))
	b4 = b3 + 8
	b5 = d1
	goto ap
A:
	ef = Fn11745(m, b+40, I, 0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eh = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = cd
	cf = eh
	goto B
D:
	ej = Fn4678(m, J+40, l0, h&14)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		i = h
		j = aJ
		k = 0
		f = J
		l = cj
		goto c
	}
	goto E
F:
	cl = 0
	goto G
h:
	if n == 0 {
		goto d
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if em&64 != 0 {
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	cm = en - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto d
	}
	Fn9443(m, n)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aM, b8, b, b9, ca, cb, cc, cd, ce, cf, cg, ch, aN, ci, cj, f int32
	var X, ck, cl, cm, Y, Z, cn, co, cp, g, cq, cr, cs, aO, aa, ct int32
	var cu, cv, aP, cw, s, cx, cy, cz, cA, cB, aQ, cC, l, cD, cE, cF int32
	var cG, cH, aR, cI, cJ, aS, aT, aU, B, ab, cK, cL, cM, ac, ad, aV int32
	var cN, cO, cP, cQ, cR, cS, aW, cT, cU, cV, cW, cX, ae, C, D, aX int32
	var cY, cZ, c0, c1, af, c2, c3, aY, aZ, c4, ag, a0, a1, h, a2, ah int32
	var a3, c5, a4, ai, n, o, aj, E, t, a5, F, a6, a7, ak, a8, a9 int32
	var al, am, ba, c6, bb, c7, c8, c9, da, db, dc, dd, bc, G, H, de int32
	var df, dg, dh, bd, di, dj, be, bf, dk, u, bg, an, bh, dl, bi, ao int32
	var j, p, ap, aq, bj, bk, dm, I, v, bl, J, bm, bn, bo, ar, bp int32
	var as, at, bq, dn, br, do, dp, dq, dr, ds, dt, du, bs, K, L, dv int32
	var dw, dx, dy, bt, dz, dA, bu, bv, dB, N, bw, au, bx, dC, by, av int32
	var k, q, aw, ax, bz, bA, dD, O, w, bB, P, bC, bD, bE, ay, bF int32
	var az, aA, bG, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, bH, Q, R int32
	var dO, bI, dP, dQ, dR, dS, dT, bJ, bK, dU, aB, bL, aC, bM, dV, bN int32
	var aD, i, r, S, aE, bO, dW, aF, bP, bQ, x, dX, aG, y, dY, bR int32
	var aH, aI, aJ, bS, dZ, e, c, z, bT, bU, aK, d0, bV, T, bW, d1 int32
	var d2, bX, bY, bZ, b0, b1, d3, d4, d5, d6, U, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, b2, V, W, ew, ex, ey, ez, b3, eA, eB, b4, b5 int32
	var eC, eD, eE, A, eF, eG, d int32
	var b6, aL, b7, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd int64
	_, _, _, _, _, _, _, _, _, _ = b9, cb, ci, ck, cr, cy, cI, dX, d1, d4
	aM = 0
	b8 = m.G0
	b = b8 - 1328
	m.G0 = b
	b9 = Fn9253(m, l0, aM, aM)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if 4294967292 < uint32(l2-19) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	cb = Fn11852(m, b+32, 0, 8406727, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ce = Fn9266(m, cd, 2, b+304, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if ce != 0 {
		goto g
	}
	if l8 == 0 {
		goto c
	}
	aN = 0
	ci = Fn11852(m, l8, aN, 8703156, aN)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 1328
	return d
a:
	return 0
c:
	d = -1
	goto b
g:
	f = -1
	switch l2 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	case 15:
		goto o
	case 16:
		goto p
	case 17:
		goto q
	}
	if l8 == 0 {
		d = f
		goto b
	}
	eD = Fn9499(m, 8804067)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = eD
	d = f
	goto b
d:
	eF = Fn9499(m, A)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = eF
	goto c
k:
	if uint32(l4) <= 15 {
		goto r
	}
	aB = b + 32
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
	bL = 1024
	if uint32(bL) <= uint32(l1) {
		goto s
	}
	aC = l1
t:
	bM = Fn9240(m, l0, b+304, aC)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if bM != 0 {
		goto u
	}
v:
	e = b + 240
	c = b + 32
	z = b + 56
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = 63
	aK = bT & bU
	d0 = 128
	*(*uint8)(unsafe.Add(a, uint32(z+aK))) = uint8(d0)
	bV = aK + 1
	T = aK ^ bU
	if 7 < uint32(T) {
		goto w
	}
	if T != 0 {
		goto x
	}
y:
	bW = 64
	d1 = Fn7730(m, c, z, bW)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = bW
	bY = d2
	bZ = 0
z:
	b0 = bX - 8
	if b0 != 0 {
		goto A
	}
B:
	b1 = bY << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d3
	d4 = Fn7730(m, c, z, 64)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = 8
	d7 = int32(uint32(d6) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(d7)
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(d8)
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ec = int32(uint32(eb) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ec)
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(ed)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(ee)
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = int32(uint32(eg) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(eh)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(ei)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ek)
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	em = int32(uint32(el) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(em)
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(en)
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(eo)
	Fn22827(m, c, 152)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	fd = *(*int64)(unsafe.Add(a, uint32(l3+8)))
	if fa^fb|(fc^fd) == 0 {
		goto C
	}
	if l8 == 0 {
		d = f
		goto b
	}
D:
	ep = Fn9499(m, 8803719)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = ep
	d = f
	goto b
l:
	if uint32(l4) <= 19 {
		goto E
	}
	N = b + 32
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(N))) = -1167088121787636991
	bw = 1024
	if uint32(bw) <= uint32(l1) {
		goto F
	}
	au = l1
G:
	bx = Fn9240(m, l0, b+304, au)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bx != 0 {
		goto H
	}
I:
	Fn7777(m, b+240, b+32)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b+256)))
	dG = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3+8)))
	if base.I64_extend_i32_u(dF^dG)|(e6^e7|(e8^e9)) == 0 {
		goto J
	}
	if l8 == 0 {
		d = f
		goto b
	}
K:
	dH = Fn9499(m, 8803719)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dH
	d = f
	goto b
m:
	if uint32(l4) <= 31 {
		goto L
	}
	u = b + 32
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(u))) = -4942790177982912921
	bg = 1024
	if uint32(bg) <= uint32(l1) {
		goto M
	}
	an = l1
N:
	bh = Fn9240(m, l0, b+304, an)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if bh != 0 {
		goto O
	}
P:
	Fn2245(m, b+240, b+32)
	a = m.M
	eY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	e1 = *(*int64)(unsafe.Add(a, uint32(l3+8)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b+256)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l3+16)))
	e4 = *(*int64)(unsafe.Add(a, uint32(b+264)))
	e5 = *(*int64)(unsafe.Add(a, uint32(l3+24)))
	if eY^eZ|(e0^e1)|(e2^e3|(e4^e5)) == 0 {
		goto Q
	}
	if l8 == 0 {
		d = f
		goto b
	}
	br = 8803719
R:
	do = Fn9499(m, br)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = do
	d = f
	goto b
n:
	if uint32(l4) <= 63 {
		goto S
	}
	h = b + 32
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = b6
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(h))) = 7640891576956012808
	a2 = 1024
	if uint32(a2) <= uint32(l1) {
		goto T
	}
	ah = l1
U:
	a3 = Fn9240(m, l0, b+304, ah)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if a3 != 0 {
		goto V
	}
W:
	bb = 32
	Fn2255(m, b+240, b+bb)
	a = m.M
	eI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	eL = *(*int64)(unsafe.Add(a, uint32(l3+8)))
	eM = *(*int64)(unsafe.Add(a, uint32(b+256)))
	eN = *(*int64)(unsafe.Add(a, uint32(l3+16)))
	eO = *(*int64)(unsafe.Add(a, uint32(b+264)))
	eP = *(*int64)(unsafe.Add(a, uint32(l3+24)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b+272)))
	eR = *(*int64)(unsafe.Add(a, uint32(l3+bb)))
	eS = *(*int64)(unsafe.Add(a, uint32(b+280)))
	eT = *(*int64)(unsafe.Add(a, uint32(l3+40)))
	eU = *(*int64)(unsafe.Add(a, uint32(b+288)))
	eV = *(*int64)(unsafe.Add(a, uint32(l3+48)))
	eW = *(*int64)(unsafe.Add(a, uint32(b+296)))
	eX = *(*int64)(unsafe.Add(a, uint32(l3+56)))
	if eI^eJ|(eK^eL)|(eM^eN|(eO^eP))|(eQ^eR|(eS^eT)|(eU^eV|(eW^eX))) == 0 {
		goto X
	}
	if l8 == 0 {
		d = f
		goto b
	}
Y:
	c7 = Fn9499(m, 8803736)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = c7
	d = f
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	ck = Fn11852(m, b+32, 0, 8406727, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = 0
	Z = Fn9269(m, cm, 8992232, Y, Y, Y)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if Z == 0 {
		goto Z
	}
	g = Fn9257(m, Z, -1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn9235(m, Z, 3)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if g != 0 {
		goto aa
	}
ab:
	if l8 == 0 {
		goto c
	}
ac:
	A = 8949583
	goto d
o:
	X = 23440220
	goto e
p:
	X = 23440444
	goto e
q:
	X = 23440892
	goto e
ad:
	aa = Fn14356(m, g+16, aO)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aa == 0 {
		goto ae
	}
	s = Fn16214(m, aa)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn14297(m, aa)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cA&64 != 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = cB - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto h
	}
	Fn9443(m, g)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
h:
	if s == 0 {
		goto af
	}
	l = Fn15082(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if l != 0 {
		goto ag
	}
ah:
	Fn15665(m, s)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if l8 == 0 {
		goto c
	}
	A = 8931382
	goto d
Z:
	if l8 != 0 {
		goto ac
	}
	goto c
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aO != 0 {
		goto ad
	}
	goto ab
ae:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cu&64 != 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = cv - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto i
	}
	Fn9443(m, g)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
i:
	if l8 == 0 {
		goto c
	}
	A = 8915332
	goto d
af:
	if l8 == 0 {
		goto c
	}
	A = 8915332
	goto d
ai:
	aR = 0
	cI = Fn9253(m, l0, aR, aR)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if l1 == 0 {
		goto j
	}
	aS = 1024
	if uint32(aS) <= uint32(l1) {
		goto aj
	}
	aT = l1
ak:
	aU = l1
	B = aT
al:
	ab = Fn9240(m, l0, b+304, B)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if ab == 0 {
		goto j
	}
	cL = Fn15090(m, l, b+304, ab)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto am
	}
	ac = aU - ab
	if uint32(ac) < uint32(B) {
		goto an
	}
	ad = B
ao:
	if ad != 0 {
		aU = ac
		B = ad
		goto al
	}
j:
	aV = 0
	cN = Fn15695(m, l, l3, l4, s, aV, aV)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 1 {
		goto ap
	}
am:
	Fn15665(m, s)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn15083(m, l)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if l8 == 0 {
		goto c
	}
	A = 8803736
	goto d
ag:
	cE = Fn15088(m, l, X)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto ai
	}
	Fn15083(m, l)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto ah
ap:
	Fn15665(m, s)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn15083(m, l)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aW = 0
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if cT == 1 {
		goto aq
	}
	cW = Fn9493(m, l4, 2, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ae = cW
ar:
	*(*int32)(unsafe.Add(a, uint32(l6))) = ae
	if l4 != 0 {
		goto as
	}
	ag = aW
	a0 = ae
at:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+ag))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l7))) = ag
	d = a1
	goto b
aj:
	aT = aS
	goto ak
an:
	ad = ac
	goto ao
aq:
	cU = Fn9494(m, l4, 2, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ae = cU
	goto ar
as:
	C = aW
	D = l3
	aX = l4
au:
	cY = *(*int32)(unsafe.Add(a, uint32(l6)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cZ)>>4))+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(cY+C))) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	af = 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2&15)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(c1+C+af))) = uint8(c3)
	aY = C + 2
	aZ = aX - af
	if aZ != 0 {
		C = aY
		D = D + af
		aX = aZ
		goto au
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	ag = aY
	a0 = c4
	goto at
X:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if c9 == 1 {
		goto av
	}
	dc = Fn9493(m, 64, 2, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bc = dc
aw:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bc
	G = b + 240
	H = 0
ax:
	de = *(*int32)(unsafe.Add(a, uint32(l6)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(df)>>4))+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(de+H))) = uint8(dg)
	dh = *(*int32)(unsafe.Add(a, uint32(l6)))
	bd = 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di&15)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dh+H+bd))) = uint8(dj)
	be = H + 2
	if be != 128 {
		G = G + bd
		H = be
		goto ax
	}
	bf = 0
	dk = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(dk)+128)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l7))) = 128
	d = bf
	goto b
S:
	if l8 != 0 {
		goto Y
	}
	d = f
	goto b
T:
	ah = a2
	goto U
V:
	a4 = l1
	ai = ah
	n = a3
ay:
	o = b + 32
	aj = b + 304
	aL = *(*int64)(unsafe.Add(a, uint32(o)+64))
	b7 = aL + base.I64_extend_i32_u(n)<<3
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = b7
	E = int32(uint32(base.I32_wrap_i64(aL))>>3) & 127
	if uint64(b7) < uint64(aL) {
		goto az
	}
aA:
	t = 128 - E
	if uint32(t) <= uint32(n) {
		goto aB
	}
	ak = 0
	a8 = E
aC:
	a9 = n - ak
	if a9 != 0 {
		goto aD
	}
aE:
	al = a4 - n
	if uint32(al) < uint32(ai) {
		goto aF
	}
	am = ai
aG:
	ba = Fn9240(m, l0, b+304, am)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if ba != 0 {
		a4 = al
		ai = am
		n = ba
		goto ay
	}
	goto W
az:
	eH = *(*int64)(unsafe.Add(a, uint32(o)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = eH + 1
	goto aA
aB:
	a5 = b + 112
	if t != 0 {
		goto aH
	}
aI:
	Fn2250(m, o, a5)
	a = m.M
	if uint32(E^255) < uint32(n) {
		goto aJ
	}
	a7 = t
aK:
	ak = a7
	a8 = 0
	goto aC
aH:
	base.MemoryCopy(m, a5+E, aj, t)
	goto aI
aJ:
	F = t
aL:
	Fn2250(m, o, aj+F)
	a = m.M
	a6 = F + 128
	if uint32(F+255) < uint32(n) {
		F = a6
		goto aL
	}
	a7 = a6
	goto aK
aD:
	base.MemoryCopy(m, o+a8+80, aj+ak, a9)
	goto aE
aF:
	am = al
	goto aG
av:
	da = Fn9494(m, 64, 2, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bc = da
	goto aw
Q:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if dq == 1 {
		goto aM
	}
	dt = Fn9493(m, 32, 2, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = dt
aN:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bs
	K = b + 240
	L = 0
aO:
	dv = *(*int32)(unsafe.Add(a, uint32(l6)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dw)>>4))+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dv+L))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(l6)))
	bt = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz&15)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dy+L+bt))) = uint8(dA)
	bu = L + 2
	if bu != 64 {
		K = K + bt
		L = bu
		goto aO
	}
	bv = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(dB)+64)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l7))) = 64
	d = bv
	goto b
L:
	if l8 == 0 {
		d = f
		goto b
	}
	br = 8803736
	goto R
M:
	an = bg
	goto N
O:
	bi = l1
	ao = an
	j = bh
aP:
	p = b + 32
	ap = b + 304
	aq = *(*int32)(unsafe.Add(a, uint32(p)+32))
	bj = 3
	bk = aq + j<<(uint(bj)%32)
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bk
	dm = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = dm + base.B2i32(uint32(bk) < uint32(aq)) + int32(uint32(j)>>29)
	I = int32(uint32(aq)>>(uint(bj)%32)) & 63
	v = 64 - I
	if uint32(v) <= uint32(j) {
		goto aQ
	}
	bo = I
	ar = 0
aR:
	bp = j - ar
	if bp != 0 {
		goto aS
	}
aT:
	as = bi - j
	if uint32(as) < uint32(ao) {
		goto aU
	}
	at = ao
aV:
	bq = Fn9240(m, l0, b+304, at)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bq != 0 {
		bi = as
		ao = at
		j = bq
		goto aP
	}
	goto P
aQ:
	bl = b + 72
	if v != 0 {
		goto aW
	}
aX:
	Fn2244(m, p, bl)
	a = m.M
	if uint32(I^127) < uint32(j) {
		goto aY
	}
	bn = v
aZ:
	bo = 0
	ar = bn
	goto aR
aW:
	base.MemoryCopy(m, bl+I, ap, v)
	goto aX
aY:
	J = v
a0:
	Fn2244(m, p, ap+J)
	a = m.M
	bm = J - -64
	if uint32(J+127) < uint32(j) {
		J = bm
		goto a0
	}
	bn = bm
	goto aZ
aS:
	base.MemoryCopy(m, p+bo+40, ap+ar, bp)
	goto aT
aU:
	at = as
	goto aV
aM:
	dr = Fn9494(m, 32, 2, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bs = dr
	goto aN
J:
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if dJ == 1 {
		goto a1
	}
	dM = Fn9493(m, 20, 2, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bH = dM
a2:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bH
	Q = 1
	R = b + 240
a3:
	dO = *(*int32)(unsafe.Add(a, uint32(l6)))
	bI = 1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dP)>>4))+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dO+Q-bI))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(l6)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS&15)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dR+Q))) = uint8(dT)
	bJ = Q + 2
	if bJ != 41 {
		Q = bJ
		R = R + bI
		goto a3
	}
	bK = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(dU)+40)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l7))) = 40
	d = bK
	goto b
E:
	if l8 != 0 {
		goto K
	}
	d = f
	goto b
F:
	au = bw
	goto G
H:
	by = l1
	av = au
	k = bx
a4:
	q = b + 32
	aw = b + 304
	ax = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bz = 3
	bA = ax + k<<(uint(bz)%32)
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bA
	dD = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = dD + base.B2i32(uint32(bA) < uint32(ax)) + int32(uint32(k)>>29)
	O = int32(uint32(ax)>>(uint(bz)%32)) & 63
	w = 64 - O
	if uint32(w) <= uint32(k) {
		goto a5
	}
	bE = O
	ay = 0
a6:
	bF = k - ay
	if bF != 0 {
		goto a7
	}
a8:
	az = by - k
	if uint32(az) < uint32(av) {
		goto a9
	}
	aA = av
ba:
	bG = Fn9240(m, l0, b+304, aA)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if bG != 0 {
		by = az
		av = aA
		k = bG
		goto a4
	}
	goto I
a5:
	bB = b + 60
	if w != 0 {
		goto bb
	}
bc:
	Fn7776(m, q, bB)
	a = m.M
	if uint32(O^127) < uint32(k) {
		goto bd
	}
	bD = w
be:
	bE = 0
	ay = bD
	goto a6
bb:
	base.MemoryCopy(m, bB+O, aw, w)
	goto bc
bd:
	P = w
bf:
	Fn7776(m, q, aw+P)
	a = m.M
	bC = P - -64
	if uint32(P+127) < uint32(k) {
		P = bC
		goto bf
	}
	bD = bC
	goto be
a7:
	base.MemoryCopy(m, q+bE+28, aw+ay, bF)
	goto a8
a9:
	aA = az
	goto ba
a1:
	dK = Fn9494(m, 20, 2, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bH = dK
	goto a2
C:
	er = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if er == 1 {
		goto bg
	}
	eu = Fn9493(m, 16, 2, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b2 = eu
bh:
	*(*int32)(unsafe.Add(a, uint32(l6))) = b2
	V = b + 240
	W = 0
bi:
	ew = *(*int32)(unsafe.Add(a, uint32(l6)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ex)>>4))+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(ew+W))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(l6)))
	b3 = 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA&15)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(ez+W+b3))) = uint8(eB)
	b4 = W + 2
	if b4 != 32 {
		V = V + b3
		W = b4
		goto bi
	}
	b5 = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(eC)+32)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l7))) = 32
	d = b5
	goto b
r:
	if l8 != 0 {
		goto D
	}
	d = f
	goto b
s:
	aC = bL
	goto t
u:
	bN = l1
	aD = aC
	i = bM
bj:
	r = b + 32
	S = b + 304
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	bO = (aE + i) & 536870911
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	dW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dW + base.B2i32(uint32(bO) < uint32(aE)) + int32(uint32(i)>>29)
	aF = aE & 63
	if aF != 0 {
		goto bk
	}
	aG = S
	y = i
bl:
	if uint32(y) < 64 {
		goto bm
	}
	dY = Fn7730(m, r, aG, y&-64)
	a = m.M
	bR = dY
	aH = y & 63
bn:
	if aH == 0 {
		goto f
	}
	base.MemoryCopy(m, b+56, bR, aH)
f:
	aI = bN - i
	if uint32(aI) < uint32(aD) {
		goto bo
	}
	aJ = aD
bp:
	bS = Fn9240(m, l0, b+304, aJ)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bS != 0 {
		bN = aI
		aD = aJ
		i = bS
		goto bj
	}
	goto v
bk:
	bP = b + 56
	bQ = bP + aF
	x = 64 - aF
	if uint32(i) < uint32(x) {
		goto bq
	}
	if x != 0 {
		goto br
	}
bs:
	dX = Fn7730(m, r, bP, 64)
	a = m.M
	aG = S + x
	y = i - x
	goto bl
bq:
	if i == 0 {
		goto f
	}
	base.MemoryCopy(m, bQ, S, i)
	goto f
br:
	base.MemoryCopy(m, bQ, S, x)
	goto bs
bm:
	bR = aG
	aH = y
	goto bn
bo:
	aJ = aI
	goto bp
w:
	bX = T
	bY = bT
	bZ = bV
	goto z
x:
	base.MemoryFill(m, z+bV, int32(0), T)
	goto y
A:
	base.MemoryFill(m, z+bZ, int32(0), b0)
	goto B
bg:
	es = Fn9494(m, 16, 2, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b2 = es
	goto bh
}
func Fn7201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, e, c, at, gk, cS, cT, cU, a6, gl, gm, g, gn, au, gp, gq int32
	var gr, gs, gt, gu, bu, gv, gw, cV, gx, gy, cW, cX, cY, cZ, gz, c0 int32
	var c1, c2, gA, gB, c3, gC, gD, gE, c4, gF, gG, q, av, gH, gI, bv int32
	var gJ, gK, gL, gM, a7, a8, c5, c6, c7, bw, a9, c8, bx, c9, da, db int32
	var gN, dc, dd, E, b, ba, gO, h, bb, bc, F, de, aw, by, df, dg int32
	var gP, gQ, bz, dh, di, dj, bA, dk, ax, G, gR, bB, dl, dm, ay, gS int32
	var bC, dn, do, bD, dp, H, gT, y, dq, dr, ds, d, dt, f, du, dv int32
	var gU, dw, gV, bd, gW, dx, dy, az, aA, i, r, gX, gY, gZ, g0, g1 int32
	var dz, I, bE, dA, dB, g2, g3, g4, dC, J, g5, dD, g6, g7, dE, g8 int32
	var dF, bF, K, dG, aB, bG, dH, dI, g9, ha, bH, dJ, dK, dL, bI, dM int32
	var aC, L, hb, bJ, dN, dO, aD, hc, bK, dP, dQ, bL, dR, bM, dS, bN int32
	var be, dT, dU, bf, N, O, l, dV, bO, z, aE, n, bg, hd, he, hf int32
	var dW, hg, dX, hh, hi, hj, hk, dY, P, bP, dZ, d0, hl, hm, hn, d1 int32
	var Q, ho, d2, hp, hq, d3, hr, d4, bQ, R, d5, aF, bR, d6, d7, hs int32
	var ht, bS, d8, d9, ea, bT, eb, aG, S, hu, bU, ec, ed, aH, hv, bV int32
	var ee, ef, bW, eg, bX, bh, aI, eh, bY, bi, aJ, o, bZ, hw, hx, hy int32
	var ei, hz, ej, T, b0, ek, el, hA, hB, hC, em, U, hD, en, hE, hF int32
	var eo, hG, ep, b1, V, eq, aK, b2, er, es, hH, hI, b3, et, eu, ev int32
	var b4, ew, aL, W, hJ, b5, ex, ey, aM, hK, b6, ez, eA, b7, eB, b8 int32
	var bj, bk, eC, X, s, t, eD, hL, hM, Y, eE, b9, hN, hO, eF, hP int32
	var hQ, hR, ca, eG, cb, eH, hS, bl, bm, u, eI, A, hT, hU, hV, hW int32
	var eJ, Z, cc, eK, eL, hX, hY, hZ, eM, aa, h0, eN, h1, h2, eO, h3 int32
	var eP, cd, ab, eQ, aN, ce, eR, eS, h4, h5, cf, eT, eU, eV, cg, eW int32
	var aO, ac, h6, ch, eX, eY, aP, h7, ci, eZ, e0, cj, e1, ck, e2, h8 int32
	var e3, cl, e4, e5, e6, e7, B, aQ, j, v, h9, ia, e8, ib, ic, id int32
	var ie, ig, e9, ad, cm, fa, fb, ih, ii, ij, fc, ae, ik, fd, il, im int32
	var fe, in, ff, cn, af, fg, aR, co, fh, fi, io, ip, cp, fj, fk, fl int32
	var cq, fm, aS, ag, iq, cr, fn, fo, aT, ir, cs, fp, fq, ct, fr, cu int32
	var fs, cv, bn, ft, fu, ah, aU, ai, p, fv, k, bo, bp, is, it, iu int32
	var fw, iv, fx, iw, ix, iy, iz, iA, bq, fy, fz, aV, br, cw, iB, iC int32
	var iD, cx, fA, fB, aj, C, w, ak, fC, aW, cy, fD, fE, iE, iF, cz int32
	var fF, fG, fH, cA, fI, aX, al, iG, cB, fJ, fK, aY, iH, cC, fL, fM int32
	var cD, fN, cE, fO, iI, iJ, fP, am, cF, iK, iL, fQ, iM, iN, iO, cG int32
	var fR, cH, fS, an, x, fT, D, bs, iP, fU, iQ, iR, iS, iT, iU, fV int32
	var ao, cI, fW, fX, iV, iW, iX, fY, ap, iY, fZ, iZ, i0, f0, i1, f1 int32
	var cJ, aq, f2, aZ, cK, f3, f4, i2, i3, cL, f5, f6, f7, cM, f8, a0 int32
	var ar, i4, cN, f9, ga, a1, i5, cO, gb, gc, cP, gd, cQ, ge, i6, cR int32
	var gf, gg, gh, bt, i7, i8, gi, i9, ja, gj, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, a2, a3, a4, a5, jl int32
	_, _, _, _, _, _, _, _, _, _, _ = gZ, hh, hQ, hU, ib, id, iw, iy, iN, iQ, iS
	as = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(at-5) <= 4294967292 {
		goto W
	}
	cS = l0 + 48
	cT = 1
	cU = 6
	a6 = 9
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gl == 10 {
		goto X
	}
	g = cS
Y:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if gn != 7 {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	gp = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(gp) < 2 {
		goto i
	}
	gq = Fn11286(m, au)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if gs&64 != 0 {
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = gt - 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if gu == 7 {
		goto i
	}
	a2 = g
	a3 = cU
	a4 = cT
	a5 = a6
d:
	Fn9530(m, a5, a4, 0, a3, a2)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
j:
	m.G0 = c - -64
	return
W:
	Fn9529(m, 2, 4)
	a = m.M
	gk = m.ExcPending
	if gk == 0 {
		a2 = as
		a3 = as
		a4 = as
		a5 = 1
		goto d
	}
a:
	return
X:
	gm = *(*int32)(unsafe.Add(a, uint32(cS)))
	g = gm + 8
	goto Y
Z:
	a2 = g
	a3 = cU
	a4 = cT
	a5 = a6
	goto d
i:
	bu = l0 - -64
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gv == 4 {
		goto aa
	}
	cV = 2
	gx = Fn9553(m, bu, e+-48, cV)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx == 0 {
		a2 = bu
		a3 = 0
		a4 = cV
		a5 = a6
		goto d
	}
ab:
	if at == 2 {
		goto ac
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cW == 4 {
		goto ad
	}
	cX = 1
	if cW != cX {
		goto ae
	}
	if at == 4 {
		goto af
	}
	cY = 0
ag:
	cZ = cY
ah:
	gz = *(*int32)(unsafe.Add(a, uint32(g)))
	c0 = *(*int32)(unsafe.Add(a, uint32(gz)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c0
	q = c0
	av = cZ
m:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if gH == 4 {
		goto ai
	}
aj:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bv == 0 {
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if gK == 1 {
		goto k
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+27)))
	if gM != 0 {
		goto k
	}
	dc = 23161624
	dd = 7
	E = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(l1))) = dc
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if av != 0 {
		goto al
	}
	h = as
am:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = *(*int32)(unsafe.Add(a, _consts[66]))
	if de == bc {
		H = F
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, _consts[67]))
	by = 12
	df = de * by
	dg = df - by
	gP = base.I32_div_u_s(dg, by)
	if gP&1 != 0 {
		goto an
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b == gQ {
		goto ao
	}
	dj = F
ap:
	bA = dj
	dk = aw + 12
aq:
	if uint32(dg) < 12 {
		H = bA
		goto n
	}
	ax = bA
	G = dk
ar:
	gR = *(*int32)(unsafe.Add(a, uint32(G)))
	if b == gR {
		goto as
	}
	ay = ax
at:
	gS = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if b == gS {
		goto au
	}
	bD = ay
av:
	dp = G + 24
	if dp != aw+df {
		ax = bD
		G = dp
		goto ar
	}
	H = bD
n:
	gT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y < ba {
		d = y
		goto o
	}
	if 0 <= ba {
		goto aw
	}
	dq = y + ba
	dr = 0
	if dr < dq {
		goto ax
	}
	ds = dr
ay:
	d = ds
o:
	if bb < 0 {
		goto az
	}
	if uint32(y) < uint32(bb+d) {
		goto aA
	}
	dt = bb
aB:
	f = dt
aC:
	du = 0
	if du < f {
		goto aD
	}
	dv = du
aE:
	if h != 0 {
		goto aF
	}
	dw = 0
aG:
	Fn11260(m, e+-44, dw+dv, 1104, 0)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if gW&4 != 0 {
		goto aH
	}
	if d <= 0 {
		goto aI
	}
	e7 = 0
	B = bd
	aQ = H
	j = e7
	v = e7
aJ:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(h9) <= uint32(j) {
		ah = B
		aU = aQ
		ai = j
		p = v
		goto p
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	if ia != 0 {
		goto aK
	}
	cv = aQ
	bn = v
aL:
	ft = B + 24
	fu = j + 1
	if bn < d {
		B = ft
		aQ = cv
		j = fu
		v = bn
		goto aJ
	}
	ah = ft
	aU = cv
	ai = fu
	p = bn
p:
	fv = p - d
	if E != 0 {
		goto aM
	}
	if f <= fv {
		aj = ah
		C = ai
		w = p
		goto b
	}
	aV = ah
	br = ai
	cw = p
aN:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(iB) <= uint32(br) {
		aj = aV
		C = br
		w = p
		goto b
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if iC != 0 {
		goto aO
	}
	cx = cw
aP:
	fA = aV + 24
	fB = br + 1
	if cx-d < f {
		aV = fA
		br = fB
		cw = cx
		goto aN
	}
	aj = fA
	C = fB
	w = p
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fC = *(*int32)(unsafe.Add(a, _consts[66]))
	if fC == 0 {
		cE = ak
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	cy = 12
	fD = fC * cy
	fE = fD - cy
	iE = base.I32_div_u_s(fE, cy)
	if iE&1 != 0 {
		goto aQ
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b == iF {
		goto aR
	}
	fH = ak
aS:
	cA = fH
	fI = aW + 12
aT:
	if uint32(fE) < 12 {
		cE = cA
		goto q
	}
	aX = cA
	al = fI
aU:
	iG = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == iG {
		goto aV
	}
	aY = aX
aW:
	iH = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if b == iH {
		goto aX
	}
	cD = aY
aY:
	fN = al + 24
	if fN != aW+fD {
		aX = cD
		al = fN
		goto aU
	}
	cE = cD
q:
	if h == 0 {
		cH = w
		goto r
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if fO == 0 {
		cH = w
		goto r
	}
	iI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fP = fO
	am = iJ
	cF = w
aZ:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(am+8))))
	if iK != 0 {
		goto a0
	}
	cG = cF
a1:
	fR = fP - 1
	if fR != 0 {
		fP = fR
		am = am + (iI<<1&8 ^ 24)
		cF = cG
		goto aZ
	}
	cH = cG
r:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(fS) <= uint32(C) {
		goto l
	}
	an = aj
	x = C
	fT = fS
	D = cH
	bs = cE
a2:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	if iP != 0 {
		goto a3
	}
	cR = fT
	gf = D
	gg = bs
a4:
	gh = x + 1
	if uint32(gh) < uint32(cR) {
		an = an + 24
		x = gh
		fT = cR
		D = gf
		bs = gg
		goto a2
	}
l:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(i7)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bt)
	i8 = *(*int32)(unsafe.Add(a, uint32(b)))
	gi = i8 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	if gi == bt {
		goto a5
	}
	Fn11320(m, b)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ji
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jf
	jk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jk
	goto j
aa:
	gw = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gw
	goto ab
ad:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gE
	if at == 4 {
		goto a6
	}
	c4 = 0
a7:
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+24))
	q = gG
	av = c4
	goto m
ae:
	c1 = 3
	c2 = l0 + 80
	gA = Fn9553(m, c2, e+-52, c1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		a2 = c2
		a3 = cX
		a4 = c1
		a5 = a6
		goto d
	}
	if at == 4 {
		goto a8
	}
	c3 = 0
a9:
	gC = *(*int32)(unsafe.Add(a, uint32(g)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+24))
	q = gD
	av = c3
	goto m
ac:
	cZ = 0
	goto ah
af:
	cY = l0 + 96
	goto ag
a8:
	c3 = l0 + 96
	goto a9
a6:
	c4 = l0 + 96
	goto a7
ai:
	Fn11651(m, av)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto aj
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a8 <= q {
		goto ba
	}
	bw = q
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	a9 = bw
bc:
	if a7 < 0 {
		goto bd
	}
	if uint32(q) < uint32(a9+a7) {
		goto be
	}
	c8 = a7
bf:
	bx = c8
bg:
	c9 = 0
	if c9 < bx {
		goto bh
	}
	da = c9
bi:
	db = Fn11264(m, da)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dc = db
	dd = 775
	E = db
	goto ak
ba:
	if 0 <= a8 {
		goto bj
	}
	c5 = q + a8
	c6 = 0
	if c6 < c5 {
		goto bk
	}
	c7 = c6
bl:
	bw = c7
	goto bb
bj:
	a9 = a8
	goto bc
bk:
	c7 = c5
	goto bl
bd:
	bx = q + a7 - a9
	goto bg
be:
	c8 = q - a9
	goto bf
bh:
	da = bx
	goto bi
al:
	gO = *(*int32)(unsafe.Add(a, uint32(av)))
	h = gO
	goto am
an:
	bA = F
	dk = aw
	goto aq
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if uint32(bz) < uint32(F) {
		goto bm
	}
	dh = F
bn:
	if uint32(bz) < uint32(bc) {
		goto bo
	}
	di = dh
bp:
	dj = di
	goto ap
bm:
	dh = bz
	goto bn
bo:
	di = F
	goto bp
as:
	bB = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if uint32(bB) < uint32(ax) {
		goto bq
	}
	dl = ax
br:
	if uint32(bB) < uint32(bc) {
		goto bs
	}
	dm = dl
bt:
	ay = dm
	goto at
bq:
	dl = bB
	goto br
bs:
	dm = ax
	goto bt
au:
	bC = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if uint32(bC) < uint32(ay) {
		goto bu
	}
	dn = ay
bv:
	if uint32(bC) < uint32(bc) {
		goto bw
	}
	do = dn
bx:
	bD = do
	goto av
bu:
	dn = bC
	goto bv
bw:
	do = ay
	goto bx
aw:
	d = ba
	goto o
ax:
	ds = dq
	goto ay
az:
	f = y + bb - d
	goto aC
aA:
	dt = y - d
	goto aB
aD:
	dv = y - f
	goto aE
aF:
	gU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dw = gU
	goto aG
aH:
	if d <= 0 {
		goto by
	}
	dy = 0
	az = bd
	aA = H
	i = dy
	r = dy
bz:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(gX) <= uint32(i) {
		bf = az
		N = aA
		O = i
		l = r
		goto s
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(az+8))))
	if gY != 0 {
		goto bA
	}
	bN = aA
	be = r
bB:
	dT = az + 16
	dU = i + 1
	if be < d {
		az = dT
		aA = bN
		i = dU
		r = be
		goto bz
	}
	bf = dT
	N = bN
	O = dU
	l = be
s:
	dV = l - d
	if E != 0 {
		goto bC
	}
	if f <= dV {
		X = N
		s = O
		t = l
		goto c
	}
	bY = d + f
	bi = bf
	aJ = N
	o = O
	bZ = l
bD:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(hw) <= uint32(o) {
		X = aJ
		s = o
		t = l
		goto c
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bi+8))))
	if hx == 0 {
		bj = aJ
		bk = bZ
		goto t
	}
	Fn11314(m, b, bi)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	ei = bZ + 1
	if aJ != o {
		bj = aJ
		bk = ei
		goto t
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if hz != 0 {
		goto bE
	}
bF:
	b1 = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eq = *(*int32)(unsafe.Add(a, _consts[66]))
	if eq == 0 {
		b8 = V
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, _consts[67]))
	b2 = 12
	er = eq * b2
	es = er - b2
	hH = base.I32_div_u_s(es, b2)
	if hH&1 != 0 {
		goto bG
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if b == hI {
		goto bH
	}
	ev = V
bI:
	b4 = ev
	ew = aK + 12
bJ:
	if uint32(es) < 12 {
		b8 = b4
		goto u
	}
	aL = b4
	W = ew
bK:
	hJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if b == hJ {
		goto bL
	}
	aM = aL
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if b == hK {
		goto bN
	}
	b7 = aM
bO:
	eB = W + 24
	if eB != aK+er {
		aL = b7
		W = eB
		goto bK
	}
	b8 = b7
u:
	bj = b8
	bk = ei
t:
	eC = o + 1
	if bk-d < f {
		bi = bi + 16
		aJ = bj
		o = eC
		bZ = bk
		goto bD
	}
	X = bj
	s = eC
	t = l
c:
	if h == 0 {
		cb = t
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if eD == 0 {
		cb = t
		goto v
	}
	hL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Y = hM
	eE = eD
	b9 = t
bP:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	if hN != 0 {
		goto bQ
	}
	ca = b9
bR:
	eG = eE - 1
	if eG != 0 {
		Y = Y + (hL<<1&8 ^ 24)
		eE = eG
		b9 = ca
		goto bP
	}
	cb = ca
v:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(eH) <= uint32(s) {
		goto l
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bl = hS + s<<4
	bm = X
	u = s
	eI = eH
	A = cb
bS:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bl+8))))
	if hT != 0 {
		goto bT
	}
	e3 = bm
	cl = eI
	e4 = A
bU:
	e5 = u + 1
	if uint32(e5) < uint32(cl) {
		bl = bl + 16
		bm = e3
		u = e5
		eI = cl
		A = e4
		goto bS
	}
	goto l
by:
	dx = 0
	bf = bd
	N = H
	O = dx
	l = dx
	goto s
bA:
	gZ = Fn11309(m, e+-44, az)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if aA == i {
		goto bV
	}
	dS = aA
bW:
	bN = dS
	be = r + 1
	goto bB
bV:
	if i == r {
		goto e
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if g1 == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, _consts[66]))
	if dz == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	bE = 12
	dA = dz * bE
	dB = dA - bE
	g2 = base.I32_div_u_s(dB, bE)
	if g2&1 == 0 {
		goto bX
	}
	dC = I
bY:
	if uint32(dB) < 12 {
		goto e
	}
	J = dC
bZ:
	g5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if g5 != b {
		goto w
	}
	dD = J + 4
	g6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if g6 != i {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = r
w:
	g7 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if g7 != b {
		goto x
	}
	dE = J + 16
	g8 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if g8 != i {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = r
x:
	dF = J + 24
	if dF != I+dA {
		J = dF
		goto bZ
	}
e:
	bF = i + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dG = *(*int32)(unsafe.Add(a, _consts[66]))
	if dG == 0 {
		bM = K
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	bG = 12
	dH = dG * bG
	dI = dH - bG
	g9 = base.I32_div_u_s(dI, bG)
	if g9&1 != 0 {
		goto b0
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aB)))
	if b == ha {
		goto b1
	}
	dL = K
b2:
	bI = dL
	dM = aB + 12
b3:
	if uint32(dI) < 12 {
		bM = bI
		goto y
	}
	aC = bI
	L = dM
b4:
	hb = *(*int32)(unsafe.Add(a, uint32(L)))
	if b == hb {
		goto b5
	}
	aD = aC
b6:
	hc = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if b == hc {
		goto b7
	}
	bL = aD
b8:
	dR = L + 24
	if dR != aB+dH {
		aC = bL
		L = dR
		goto b4
	}
	bM = bL
y:
	dS = bM
	goto bW
bX:
	g3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if g3 != b {
		goto z
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if g4 != i {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r
z:
	dC = I + 12
	goto bY
b0:
	bI = K
	dM = aB
	goto b3
b1:
	bH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if uint32(bH) < uint32(K) {
		goto b9
	}
	dJ = K
ca:
	if uint32(bH) < uint32(bF) {
		goto cb
	}
	dK = dJ
cc:
	dL = dK
	goto b2
b9:
	dJ = bH
	goto ca
cb:
	dK = K
	goto cc
b5:
	bJ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(bJ) < uint32(aC) {
		goto cd
	}
	dN = aC
ce:
	if uint32(bJ) < uint32(bF) {
		goto cf
	}
	dO = dN
cg:
	aD = dO
	goto b6
cd:
	dN = bJ
	goto ce
cf:
	dO = aC
	goto cg
b7:
	bK = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if uint32(bK) < uint32(aD) {
		goto ch
	}
	dP = aD
ci:
	if uint32(bK) < uint32(bF) {
		goto cj
	}
	dQ = dP
ck:
	bL = dQ
	goto b8
ch:
	dP = bK
	goto ci
cj:
	dQ = aD
	goto ck
bC:
	if f <= dV {
		X = N
		s = O
		t = l
		goto c
	}
	bO = d + f
	z = bf
	aE = N
	n = O
	bg = l
cl:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(hd) <= uint32(n) {
		X = aE
		s = n
		t = bg
		goto c
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if he == 0 {
		bh = aE
		aI = bg
		goto A
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if hf != 0 {
		goto cm
	}
cn:
	dX = bg + 1
	hh = Fn11309(m, E, z)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	Fn11314(m, b, z)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if aE != n {
		bh = aE
		aI = dX
		goto A
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if hk != 0 {
		goto co
	}
cp:
	bQ = n + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d5 = *(*int32)(unsafe.Add(a, _consts[66]))
	if d5 == 0 {
		bX = R
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, _consts[67]))
	bR = 12
	d6 = d5 * bR
	d7 = d6 - bR
	hs = base.I32_div_u_s(d7, bR)
	if hs&1 != 0 {
		goto cq
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if b == ht {
		goto cr
	}
	ea = R
cs:
	bT = ea
	eb = aF + 12
ct:
	if uint32(d7) < 12 {
		bX = bT
		goto B
	}
	aG = bT
	S = eb
cu:
	hu = *(*int32)(unsafe.Add(a, uint32(S)))
	if b == hu {
		goto cv
	}
	aH = aG
cw:
	hv = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if b == hv {
		goto cx
	}
	bW = aH
cy:
	eg = S + 24
	if eg != aF+d6 {
		aG = bW
		S = eg
		goto cu
	}
	bX = bW
B:
	bh = bX
	aI = dX
A:
	eh = n + 1
	if aI-d < f {
		z = z + 16
		aE = bh
		n = eh
		bg = aI
		goto cl
	}
	X = bh
	s = eh
	t = aI
	goto c
cm:
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	hg = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = hg + 1
	goto cn
co:
	dY = *(*int32)(unsafe.Add(a, _consts[66]))
	if dY == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	bP = 12
	dZ = dY * bP
	d0 = dZ - bP
	hl = base.I32_div_u_s(d0, bP)
	if hl&1 == 0 {
		goto cz
	}
	d1 = P
cA:
	if uint32(d0) < 12 {
		goto C
	}
	Q = d1
cB:
	ho = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ho != b {
		goto D
	}
	d2 = Q + 4
	hp = *(*int32)(unsafe.Add(a, uint32(d2)))
	if hp != n {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = bO
D:
	hq = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if hq != b {
		goto E
	}
	d3 = Q + 16
	hr = *(*int32)(unsafe.Add(a, uint32(d3)))
	if hr != n {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = bO
E:
	d4 = Q + 24
	if d4 != P+dZ {
		Q = d4
		goto cB
	}
C:
	goto cp
cz:
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if hm != b {
		goto F
	}
	hn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hn != n {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bO
F:
	d1 = P + 12
	goto cA
cq:
	bT = R
	eb = aF
	goto ct
cr:
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if uint32(bS) < uint32(R) {
		goto cC
	}
	d8 = R
cD:
	if uint32(bS) < uint32(bQ) {
		goto cE
	}
	d9 = d8
cF:
	ea = d9
	goto cs
cC:
	d8 = bS
	goto cD
cE:
	d9 = R
	goto cF
cv:
	bU = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if uint32(bU) < uint32(aG) {
		goto cG
	}
	ec = aG
cH:
	if uint32(bU) < uint32(bQ) {
		goto cI
	}
	ed = ec
cJ:
	aH = ed
	goto cw
cG:
	ec = bU
	goto cH
cI:
	ed = aG
	goto cJ
cx:
	bV = *(*int32)(unsafe.Add(a, uint32(S+16)))
	if uint32(bV) < uint32(aH) {
		goto cK
	}
	ee = aH
cL:
	if uint32(bV) < uint32(bQ) {
		goto cM
	}
	ef = ee
cN:
	bW = ef
	goto cy
cK:
	ee = bV
	goto cL
cM:
	ef = aH
	goto cN
bE:
	ej = *(*int32)(unsafe.Add(a, _consts[66]))
	if ej == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, _consts[67]))
	b0 = 12
	ek = ej * b0
	el = ek - b0
	hA = base.I32_div_u_s(el, b0)
	if hA&1 == 0 {
		goto cO
	}
	em = T
cP:
	if uint32(el) < 12 {
		goto G
	}
	U = em
cQ:
	hD = *(*int32)(unsafe.Add(a, uint32(U)))
	if hD != b {
		goto H
	}
	en = U + 4
	hE = *(*int32)(unsafe.Add(a, uint32(en)))
	if hE != o {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = bY
H:
	hF = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if hF != b {
		goto I
	}
	eo = U + 16
	hG = *(*int32)(unsafe.Add(a, uint32(eo)))
	if hG != o {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = bY
I:
	ep = U + 24
	if ep != T+ek {
		U = ep
		goto cQ
	}
G:
	goto bF
cO:
	hB = *(*int32)(unsafe.Add(a, uint32(T)))
	if hB != b {
		goto J
	}
	hC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hC != o {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bY
J:
	em = T + 12
	goto cP
bG:
	b4 = V
	ew = aK
	goto bJ
bH:
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if uint32(b3) < uint32(V) {
		goto cR
	}
	et = V
cS:
	if uint32(b3) < uint32(b1) {
		goto cT
	}
	eu = et
cU:
	ev = eu
	goto bI
cR:
	et = b3
	goto cS
cT:
	eu = V
	goto cU
bL:
	b5 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if uint32(b5) < uint32(aL) {
		goto cV
	}
	ex = aL
cW:
	if uint32(b5) < uint32(b1) {
		goto cX
	}
	ey = ex
cY:
	aM = ey
	goto bM
cV:
	ex = b5
	goto cW
cX:
	ey = aL
	goto cY
bN:
	b6 = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if uint32(b6) < uint32(aM) {
		goto cZ
	}
	ez = aM
c0:
	if uint32(b6) < uint32(b1) {
		goto c1
	}
	eA = ez
c2:
	b7 = eA
	goto bO
cZ:
	ez = b6
	goto c0
c1:
	eA = aM
	goto c2
bQ:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+9))))
	if hO != 0 {
		goto c3
	}
c4:
	hQ = Fn11309(m, e+-44, Y)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	ca = b9 + 1
	goto bR
c3:
	eF = *(*int32)(unsafe.Add(a, uint32(Y)))
	hP = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = hP + 1
	goto c4
bT:
	hU = Fn11309(m, e+-44, bl)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if bm == u {
		goto c5
	}
	e2 = bm
c6:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e3 = e2
	cl = h8
	e4 = A + 1
	goto bU
c5:
	if u == A {
		goto f
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if hW == 0 {
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[66]))
	if eJ == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[67]))
	cc = 12
	eK = eJ * cc
	eL = eK - cc
	hX = base.I32_div_u_s(eL, cc)
	if hX&1 == 0 {
		goto c7
	}
	eM = Z
c8:
	if uint32(eL) < 12 {
		goto f
	}
	aa = eM
c9:
	h0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h0 != b {
		goto K
	}
	eN = aa + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if h1 != u {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = A
K:
	h2 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if h2 != b {
		goto L
	}
	eO = aa + 16
	h3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if h3 != u {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = A
L:
	eP = aa + 24
	if eP != Z+eK {
		aa = eP
		goto c9
	}
f:
	cd = u + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eQ = *(*int32)(unsafe.Add(a, _consts[66]))
	if eQ == 0 {
		ck = ab
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, _consts[67]))
	ce = 12
	eR = eQ * ce
	eS = eR - ce
	h4 = base.I32_div_u_s(eS, ce)
	if h4&1 != 0 {
		goto da
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b == h5 {
		goto db
	}
	eV = ab
dc:
	cg = eV
	eW = aN + 12
dd:
	if uint32(eS) < 12 {
		ck = cg
		goto M
	}
	aO = cg
	ac = eW
de:
	h6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b == h6 {
		goto df
	}
	aP = aO
dg:
	h7 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if b == h7 {
		goto dh
	}
	cj = aP
di:
	e1 = ac + 24
	if e1 != aN+eR {
		aO = cj
		ac = e1
		goto de
	}
	ck = cj
M:
	e2 = ck
	goto c6
c7:
	hY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if hY != b {
		goto N
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if hZ != u {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = A
N:
	eM = Z + 12
	goto c8
da:
	cg = ab
	eW = aN
	goto dd
db:
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if uint32(cf) < uint32(ab) {
		goto dj
	}
	eT = ab
dk:
	if uint32(cf) < uint32(cd) {
		goto dl
	}
	eU = eT
dm:
	eV = eU
	goto dc
dj:
	eT = cf
	goto dk
dl:
	eU = ab
	goto dm
df:
	ch = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if uint32(ch) < uint32(aO) {
		goto dn
	}
	eX = aO
do:
	if uint32(ch) < uint32(cd) {
		goto dp
	}
	eY = eX
dq:
	aP = eY
	goto dg
dn:
	eX = ch
	goto do
dp:
	eY = aO
	goto dq
dh:
	ci = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	if uint32(ci) < uint32(aP) {
		goto dr
	}
	eZ = aP
ds:
	if uint32(ci) < uint32(cd) {
		goto dt
	}
	e0 = eZ
du:
	cj = e0
	goto di
dr:
	eZ = ci
	goto ds
dt:
	e0 = aP
	goto du
aI:
	e6 = 0
	ah = bd
	aU = H
	ai = e6
	p = e6
	goto p
aK:
	e8 = *(*int32)(unsafe.Add(a, uint32(B+20)))
	if e8 == 0 {
		goto dv
	}
	id = Fn11292(m, e+-44, e8, B)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
dw:
	if aQ == j {
		goto dx
	}
	fs = aQ
dy:
	cv = fs
	bn = v + 1
	goto aL
dv:
	ib = Fn11309(m, e+-44, B)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto dw
dx:
	if j == v {
		goto g
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ig == 0 {
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[66]))
	if e9 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[67]))
	cm = 12
	fa = e9 * cm
	fb = fa - cm
	ih = base.I32_div_u_s(fb, cm)
	if ih&1 == 0 {
		goto dz
	}
	fc = ad
dA:
	if uint32(fb) < 12 {
		goto g
	}
	ae = fc
dB:
	ik = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ik != b {
		goto O
	}
	fd = ae + 4
	il = *(*int32)(unsafe.Add(a, uint32(fd)))
	if il != j {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = v
O:
	im = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if im != b {
		goto P
	}
	fe = ae + 16
	in = *(*int32)(unsafe.Add(a, uint32(fe)))
	if in != j {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = v
P:
	ff = ae + 24
	if ff != ad+fa {
		ae = ff
		goto dB
	}
g:
	cn = j + 1
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fg = *(*int32)(unsafe.Add(a, _consts[66]))
	if fg == 0 {
		cu = af
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	co = 12
	fh = fg * co
	fi = fh - co
	io = base.I32_div_u_s(fi, co)
	if io&1 != 0 {
		goto dC
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b == ip {
		goto dD
	}
	fl = af
dE:
	cq = fl
	fm = aR + 12
dF:
	if uint32(fi) < 12 {
		cu = cq
		goto Q
	}
	aS = cq
	ag = fm
dG:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b == iq {
		goto dH
	}
	aT = aS
dI:
	ir = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if b == ir {
		goto dJ
	}
	ct = aT
dK:
	fr = ag + 24
	if fr != aR+fh {
		aS = ct
		ag = fr
		goto dG
	}
	cu = ct
Q:
	fs = cu
	goto dy
dz:
	ii = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ii != b {
		goto R
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ij != j {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = v
R:
	fc = ad + 12
	goto dA
dC:
	cq = af
	fm = aR
	goto dF
dD:
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if uint32(cp) < uint32(af) {
		goto dL
	}
	fj = af
dM:
	if uint32(cp) < uint32(cn) {
		goto dN
	}
	fk = fj
dO:
	fl = fk
	goto dE
dL:
	fj = cp
	goto dM
dN:
	fk = af
	goto dO
dH:
	cr = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if uint32(cr) < uint32(aS) {
		goto dP
	}
	fn = aS
dQ:
	if uint32(cr) < uint32(cn) {
		goto dR
	}
	fo = fn
dS:
	aT = fo
	goto dI
dP:
	fn = cr
	goto dQ
dR:
	fo = aS
	goto dS
dJ:
	cs = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	if uint32(cs) < uint32(aT) {
		goto dT
	}
	fp = aT
dU:
	if uint32(cs) < uint32(cn) {
		goto dV
	}
	fq = fp
dW:
	ct = fq
	goto dK
dT:
	fp = cs
	goto dU
dV:
	fq = aT
	goto dW
aM:
	if f <= fv {
		aj = ah
		C = ai
		w = p
		goto b
	}
	k = ah
	bo = ai
	bp = p
dX:
	is = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(is) <= uint32(bo) {
		aj = k
		C = bo
		w = bp
		goto b
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if it != 0 {
		goto dY
	}
	bq = bp
dZ:
	fy = k + 24
	fz = bo + 1
	if bq-d < f {
		k = fy
		bo = fz
		bp = bq
		goto dX
	}
	aj = fy
	C = fz
	w = bq
	goto b
dY:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if iu != 0 {
		goto d0
	}
d1:
	fx = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if fx == 0 {
		goto d2
	}
	iy = Fn11292(m, E, fx, k)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
d3:
	Fn11315(m, b, k)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	bq = bp + 1
	goto dZ
d0:
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	iv = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = iv + 1
	goto d1
d2:
	iw = Fn11309(m, E, k)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto d3
aO:
	Fn11315(m, b, aV)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	cx = cw + 1
	goto aP
aQ:
	cA = ak
	fI = aW
	goto aT
aR:
	cz = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if uint32(cz) < uint32(ak) {
		goto d4
	}
	fF = ak
d5:
	if uint32(cz) < uint32(aU) {
		goto d6
	}
	fG = fF
d7:
	fH = fG
	goto aS
d4:
	fF = cz
	goto d5
d6:
	fG = ak
	goto d7
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if uint32(cB) < uint32(aX) {
		goto d8
	}
	fJ = aX
d9:
	if uint32(cB) < uint32(aU) {
		goto ea
	}
	fK = fJ
eb:
	aY = fK
	goto aW
d8:
	fJ = cB
	goto d9
ea:
	fK = aX
	goto eb
aX:
	cC = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if uint32(cC) < uint32(aY) {
		goto ec
	}
	fL = aY
ed:
	if uint32(cC) < uint32(aU) {
		goto ee
	}
	fM = fL
ef:
	cD = fM
	goto aY
ec:
	fL = cC
	goto ed
ee:
	fM = aY
	goto ef
a0:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(am+9))))
	if iL != 0 {
		goto eg
	}
eh:
	iN = Fn11309(m, e+-44, am)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	cG = cF + 1
	goto a1
eg:
	fQ = *(*int32)(unsafe.Add(a, uint32(am)))
	iM = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = iM + 1
	goto eh
a3:
	fU = *(*int32)(unsafe.Add(a, uint32(an+20)))
	if fU == 0 {
		goto ei
	}
	iS = Fn11292(m, e+-44, fU, an)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
ej:
	if x == bs {
		goto ek
	}
	ge = bs
el:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cR = i6
	gf = D + 1
	gg = ge
	goto a4
ei:
	iQ = Fn11309(m, e+-44, an)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto ej
ek:
	if x == D {
		goto h
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if iU == 0 {
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, _consts[66]))
	if fV == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
	cI = 12
	fW = fV * cI
	fX = fW - cI
	iV = base.I32_div_u_s(fX, cI)
	if iV&1 == 0 {
		goto em
	}
	fY = ao
en:
	if uint32(fX) < 12 {
		goto h
	}
	ap = fY
eo:
	iY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if iY != b {
		goto S
	}
	fZ = ap + 4
	iZ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if iZ != x {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = D
S:
	i0 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	if i0 != b {
		goto T
	}
	f0 = ap + 16
	i1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if i1 != x {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = D
T:
	f1 = ap + 24
	if f1 != ao+fW {
		ap = f1
		goto eo
	}
h:
	cJ = x + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f2 = *(*int32)(unsafe.Add(a, _consts[66]))
	if f2 == 0 {
		cQ = aq
		goto U
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[67]))
	cK = 12
	f3 = f2 * cK
	f4 = f3 - cK
	i2 = base.I32_div_u_s(f4, cK)
	if i2&1 != 0 {
		goto ep
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if b == i3 {
		goto eq
	}
	f7 = aq
er:
	cM = f7
	f8 = aZ + 12
es:
	if uint32(f4) < 12 {
		cQ = cM
		goto U
	}
	a0 = cM
	ar = f8
et:
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == i4 {
		goto eu
	}
	a1 = a0
ev:
	i5 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if b == i5 {
		goto ew
	}
	cP = a1
ex:
	gd = ar + 24
	if gd != aZ+f3 {
		a0 = cP
		ar = gd
		goto et
	}
	cQ = cP
U:
	ge = cQ
	goto el
em:
	iW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if iW != b {
		goto V
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if iX != x {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = D
V:
	fY = ao + 12
	goto en
ep:
	cM = aq
	f8 = aZ
	goto es
eq:
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if uint32(cL) < uint32(aq) {
		goto ey
	}
	f5 = aq
ez:
	if uint32(cL) < uint32(cJ) {
		goto eA
	}
	f6 = f5
eB:
	f7 = f6
	goto er
ey:
	f5 = cL
	goto ez
eA:
	f6 = aq
	goto eB
eu:
	cN = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if uint32(cN) < uint32(a0) {
		goto eC
	}
	f9 = a0
eD:
	if uint32(cN) < uint32(cJ) {
		goto eE
	}
	ga = f9
eF:
	a1 = ga
	goto ev
eC:
	f9 = cN
	goto eD
eE:
	ga = a0
	goto eF
ew:
	cO = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if uint32(cO) < uint32(a1) {
		goto eG
	}
	gb = a1
eH:
	if uint32(cO) < uint32(cJ) {
		goto eI
	}
	gc = gb
eJ:
	cP = gc
	goto ex
eG:
	gb = cO
	goto eH
eI:
	gc = a1
	goto eJ
a5:
	Fn11322(m, b)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	Fn11320(m, e+-44)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	gj = 0
	Fn11878(m, gj, 8660621, gj)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, f, q, j, G, x, H, r, I, J, K, L, y, z int32
	var N, k, O, P, Q, aq, l, R, S, T, A, U, V, B, C, W int32
	var X, n, o, Y, Z, s, aa, ab, ac, g, ad, ae, t, D, af, e int32
	var p, u, ag, ah, ai, v, aj, ak, al, am, w, an, ar, E, ao, ap int32
	var as, h, i, F int32
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b == l2 {
		goto y
	}
	c = l2 - b
	switch l0 {
	case 0:
		goto z
	default:
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	h = as
	i = b + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return h
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2 + 1
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return 0
j:
	if s == 255 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	F = ab
	goto d
l:
	if o != 255 {
		h = o
		i = ab
		goto a
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return p
E:
	e = l1 + b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((p+95)&255) <= 93 {
		goto F
	}
	switch p - 142 {
	case 0:
		goto G
	case 1:
		goto H
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto n
	case 18:
		goto I
	default:
	}
	if p != 255 {
		goto n
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
D:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 31 <= uint32((g+127)&255) {
		goto J
	}
K:
	ad = 1
	ae = b + ad
	if uint32(c) <= uint32(ad) {
		goto L
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ae))))
	if t == 127 {
		goto o
	}
	if 188 < uint32((t+-64)&255) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return g<<8 | t
B:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((o+95)&255) <= 93 {
		goto M
	}
	ab = b + 1
	ac = o - 142
	if 18 < uint32(ac) {
		goto l
	}
	if int32(1)<<(uint(ac)%32)&262147 == 0 {
		goto l
	}
	goto k
C:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((C+127)&255) <= 125 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return C
A:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((A+127)&255) <= 125 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return A
z:
	d = l1 + b
	f = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	q = f & 255
	if 0 <= f {
		goto P
	}
	if uint32(f) <= 4294967233 {
		goto Q
	}
	if uint32(f) <= 4294967263 {
		goto R
	}
	if uint32(f) <= 4294967279 {
		goto S
	}
	if uint32(f) <= 4294967284 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return q
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
R:
	if uint32(c) <= 1 {
		goto U
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -64 <= j {
		goto V
	}
	H = q << 6 & 1984
	if uint32(H) <= 127 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return H | j&63
U:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	if 0 <= j {
		x = 1
		goto p
	}
	if uint32(j) < 4294967234 {
		x = 2
		goto p
	}
	if uint32(j) < 4294967285 {
		goto X
	}
	G = 2
Y:
	x = G
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + b
	return 0
X:
	G = 1
	goto Y
W:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return 0
S:
	if 3 <= uint32(c) {
		goto Z
	}
	if c != 2 {
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if 0 <= K {
		goto b
	}
	if 50 < uint32((K+62)&255) {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
aa:
	L = q << 12 & 61440
	y = L | r&63<<6
	if uint32(y) <= 2047 {
		goto ab
	}
	z = b + 3
	N = y | I&63
	if uint32(y) < 55296 {
		h = N
		i = z
		goto a
	}
	if 57343 < uint32(L) {
		h = N
		i = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	F = z
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	return 0
Z:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if r <= -65 {
		goto ad
	}
ae:
	if 0 <= r {
		goto b
	}
	if uint32((r+62)&255) < 51 {
		goto b
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= J {
		goto c
	}
	if 50 < uint32((J+62)&255) {
		goto ac
	}
	goto c
ad:
	I = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if I < -64 {
		goto aa
	}
	goto ae
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	return 0
T:
	if 4 <= uint32(c) {
		goto af
	}
	if uint32(c) < 2 {
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	l = aq
e:
	if 0 <= base.I32_extend8_s(l) {
		goto q
	}
	if 50 < uint32((l+62)&255) {
		goto ag
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	T = 63
	return P&T | O&T<<6 | Q
ag:
	if c == 2 {
		goto r
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= R {
		goto r
	}
	if 50 < uint32((R+62)&255) {
		goto ai
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return 0
af:
	k = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < k {
		l = k
		goto e
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if -65 < O {
		l = k
		goto e
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	if -64 <= P {
		l = k
		goto e
	}
	Q = q<<18&1835008 | k&63<<12
	if 4293918719 < uint32(Q-1114112) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	return 0
ai:
	if uint32(c) < 4 {
		goto s
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	if 0 <= S {
		goto s
	}
	if 50 < uint32((S+62)&255) {
		goto aj
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	return 0
aj:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	return 0
O:
	U = 1
	V = b + U
	if uint32(c) <= uint32(U) {
		goto ak
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	if 63 <= uint32((B+-64)&255) {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return A<<8 | B
ak:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto f
al:
	if 93 < uint32((B+95)&255) {
		goto an
	}
	goto am
N:
	W = 1
	X = b + W
	if uint32(c) <= uint32(W) {
		goto ao
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	if 63 <= uint32((n+-64)&255) {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return C<<8 | n
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto g
ar:
	if n == 128 {
		goto t
	}
	if n == 255 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto g
ap:
	if 93 < uint32((n+95)&255) {
		goto ar
	}
	goto aq
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return 0
M:
	Y = 1
	Z = b + Y
	if uint32(c) <= uint32(Y) {
		goto as
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Z))))
	if uint32((s+95)&255) <= 93 {
		goto at
	}
	aa = s - 142
	if 18 < uint32(aa) {
		goto j
	}
	if int32(1)<<(uint(aa)%32)&262147 == 0 {
		goto j
	}
	goto i
as:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return o<<8 | s
au:
	D = b + 1
	af = base.I32_extend8_s(g)
	if 0 <= af {
		h = g
		i = D
		goto a
	}
	if uint32((af+95)&255) < 63 {
		h = g
		i = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	F = D
	goto d
J:
	if 28 < uint32((g+32)&255) {
		goto au
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto m
o:
	if !(uint32(t) <= 252) {
		*(*int32)(unsafe.Add(a, uint32(l4))) = -1
		*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	goto m
F:
	if uint32(c) <= 1 {
		goto av
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if 94 <= uint32((u+95)&255) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return p<<8 | u
av:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
aw:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	ag = 2
	if u != 255 {
		goto ax
	}
	ah = ag
ay:
	if u == 160 {
		goto az
	}
	ai = ah
aA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai + b
	return 0
ax:
	ah = 1
	goto ay
az:
	ai = ag
	goto aA
H:
	if 3 <= uint32(c) {
		goto aB
	}
	if c != 2 {
		goto aC
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	E = ar
u:
	ao = E & 255
	if ao == 160 {
		goto v
	}
	if ao == 255 {
		goto v
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
G:
	if uint32(c) <= 1 {
		goto aD
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if 63 <= uint32((v+95)&255) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return v | 36352
aD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	return 0
aE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	aj = 2
	if v != 255 {
		goto aF
	}
	ak = aj
aG:
	if v == 160 {
		goto aH
	}
	al = ak
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = al + b
	return 0
aF:
	ak = 1
	goto aG
aH:
	al = aj
	goto aI
v:
	if 3 <= uint32(c) {
		goto aJ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	return 0
aB:
	am = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+am))))
	if uint32((w+am)&255) < 162 {
		E = w
		goto u
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if uint32((an+1)&255) < 162 {
		E = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	return w<<8 | an | 9371648
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	return 0
aJ:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if ap == 160 {
		goto x
	}
	if ap == 255 {
		goto x
	}
	goto w
	goto w
}
func Fn8029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, ba, b, bb, bc, d, e, Q, R, bd, be, S, bf, bg, T, bh int32
	var bi, bj, U, bk, bl, V, bm, bn, bo, bp, bq, W, br, bs, X, bt int32
	var bu, bv, bw, bx, f, A, by, bz, bA, bB, Y, bC, bD, Z, B, bE int32
	var aa, ab, j, v, bF, bG, bH, r, ac, ad, ae, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, af, C, bW, ag, bX, bY, bZ int32
	var b0, b1, b2, h, s, b3, b4, b5, b6, ah, b7, b8, ai, b9, ca, k int32
	var aj, ak, cb, cc, c, cd, D, ce, al, cf, cg, am, E, ch, an, ci int32
	var cj, ao, F, ap, ck, cl, cm, cn, t, co, aq, ar, as, at, au, cp int32
	var av, G, cq, aw, cr, cs, ax, H, ay, ct, cu, cv, cw, az, cx, aA int32
	var w, cy, aB, aC, i, x, cz, cA, cB, l, aD, aE, aF, cC, g, o int32
	var cD, n, I, aG, cE, cF, aH, aI, J, cG, cH, cI, aJ, cJ, u, aK int32
	var cK, cL, aL, aM, cM, y, cN, cO, aN, aO, aP, cP, z, aQ, cQ, aR int32
	var cR, aS, aT, aU, K, L, cS, p, cT, aV, aW, aX, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, N, aY, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, q, dj, dk, dl, aZ, dm, a0, dn, do int32
	var a1, dp, dq, a2, dr, ds, dt, du, dv, dw, dx, dy, dz, a3, dA, dB int32
	var O, dC, dD, a4, a5, dE, dF, a6, a7, dG, a8, a9, dH, dI int32
	var dJ float64
	var dK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bb, bd, bf, bh, bk, bn, br, bu, bw, by, bC, bK, bM, bO, bR, bT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bZ, b1, b7, cb, ck, ct, cV, cX, c1, c4, c6, c8, db, dd, dg, dk
	_, _, _, _ = ds, du, dE, dH
	P = 0
	ba = m.G0
	b = ba - 416
	m.G0 = b
	if 2 <= l1 {
		goto r
	}
s:
	d = l0
	e = 0
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q != 10 {
		goto u
	}
	a6 = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	dG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(a6) < uint32(dG) {
		goto v
	}
	a8 = e
w:
	d = a7 + 8
	e = a8
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l1 - 1
	bb = Fn8926(m, 8990494, b+400)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		goto s
	}
a:
	return
b:
	m.G0 = b + 416
	return
x:
	if e != 0 {
		goto y
	}
	a9 = 9357320
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	dH = Fn8926(m, 9339568, b)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
u:
	switch Q - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8:
		goto I
	default:
	}
	goto x
I:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	a3 = Fn11333(m, 25642860, dz)
	a = m.M
	if a3 == 0 {
		goto J
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a3)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	O = dB
K:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if O != 0 {
		goto L
	}
	a4 = 8641338
M:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dD
	if e != 0 {
		goto N
	}
	a5 = 9357320
O:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = a5
	dE = Fn8926(m, 9345292, b+384)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
H:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+19)))
	if b3&16 == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+228))
	if b4 != 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b5
	if e != 0 {
		goto P
	}
	ah = 9357320
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ah
	b7 = Fn8926(m, 9346070, b+368)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
G:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A&64 == 0 {
		goto R
	}
S:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	if e != 0 {
		goto T
	}
	Y = 9357320
U:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Y
	bC = Fn8926(m, 9302071, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Z != 0 {
		goto V
	}
W:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&64 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C & -97
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = bW - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag == 0 {
		goto X
	}
	if C&-1008 != 0 {
		goto d
	}
	Fn11215(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
d:
	if 2 <= l1 {
		goto Y
	}
Z:
	b1 = Fn8990(m, 9301560, 2)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
F:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	if e != 0 {
		goto aa
	}
	W = 9357320
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	br = Fn8926(m, 9287891, b+96)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bu = Fn8990(m, X+16, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn8990(m, 9349437, 2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
E:
	dJ = *(*float64)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto ac
	}
	V = 9357320
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	bm = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = dJ
	bn = Fn8926(m, 9346244, b+80)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
D:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if e != 0 {
		goto ae
	}
	U = 9357320
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bk = Fn8926(m, 9346024, b - -64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
A:
	if e != 0 {
		goto ag
	}
	T = 9357320
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	bh = Fn8926(m, 9328636, b+48)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
C:
	if e != 0 {
		goto ai
	}
	S = 9357320
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	bf = Fn8926(m, 9345709, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
B:
	if e != 0 {
		goto ak
	}
	R = 9357320
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bd = Fn8926(m, 9345723, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
ak:
	R = 9273732
	goto al
ai:
	S = 9273732
	goto aj
ag:
	T = 9273732
	goto ah
ae:
	U = 9273732
	goto af
ac:
	V = 9273732
	goto ad
aa:
	W = 9273732
	goto ab
R:
	if A&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 32
		bA = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = bA + 1
		goto S
	}
	by = Fn8990(m, 9344942, 12)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
T:
	Y = 9273732
	goto U
V:
	B = l1 + 1
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = 0
	ab = Z
	j = bE
	v = P
am:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bF&4 != 0 {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	r = bG
	ac = v
	ad = bH
	ae = j + 24
ao:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bI == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(b) <= uint32(bJ) {
		goto ap
	}
	if r == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	bO = Fn8926(m, 9284452, b+144)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = Fn8990(m, r+16, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn8926(m, 9337577, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
ar:
	Fn8029(m, j, l1+2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
j:
	af = ab - 1
	if af != 0 {
		aa = r
		ab = af
		j = ae
		v = ac
		goto am
	}
	goto W
an:
	r = aa
	ac = v + 1
	ad = v
	ae = j + 16
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = B
	bK = Fn8926(m, 8630241, b+160)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	bM = Fn8926(m, 9337566, b+128)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto ar
X:
	Fn11804(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1 - 1
	bZ = Fn8926(m, 8990494, b+112)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto Z
i:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	if b9&64 != 0 {
		goto as
	}
	k = 0
at:
	if k != 0 {
		goto au
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ak&32 == 0 {
		goto av
	}
aw:
	cb = Fn8990(m, 9344942, 12)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
P:
	ah = 9273732
	goto Q
k:
	c = Fn11596(m, d, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(s)+19)))
	if ce&16 != 0 {
		goto ax
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+68))
	t = m.T0[cn].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if 1073741824 <= uint32(ar) {
		goto ay
	}
	at = 9357320
az:
	if e != 0 {
		goto aA
	}
	au = 9357320
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if c != 0 {
		goto aC
	}
	ay = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(b+336))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = t
	ct = Fn8926(m, 9302086, b+320)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cv&64 != 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	az = cw - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto e
	}
	Fn9443(m, t)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
e:
	if c == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aA != 0 {
		goto aE
	}
aF:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dp&64 != 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = dq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto f
	}
	Fn11322(m, c)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
f:
	if 2 <= l1 {
		goto aG
	}
aH:
	du = Fn8990(m, 9301560, 2)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if k != 0 {
		goto aI
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dx & -33
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak | 32
	goto k
as:
	ca = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	k = h + ca<<4 + 44
	goto at
au:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj&32 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj | 32
	goto k
ax:
	if e != 0 {
		goto aJ
	}
	al = 9357320
aK:
	cf = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c != 0 {
		goto aL
	}
	ap = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = al
	ck = Fn8926(m, 9302113, b+352)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto e
aJ:
	al = 9273732
	goto aK
aL:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am&32 != 0 {
		goto aN
	}
	an = 25638224
	if an == c {
		goto aO
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = cj
aP:
	F = ao
l:
	ap = F
	goto aM
aN:
	E = Fn11280(m, c)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E != ch {
		ao = E
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am & -33
	F = E
	goto l
aO:
	ci = Fn11280(m, an)
	a = m.M
	F = ci
	goto l
ay:
	if ar&1073741824 != 0 {
		goto aQ
	}
	as = 9292332
aR:
	at = as
	goto az
aQ:
	as = 9291735
	goto aR
aA:
	au = 9273732
	goto aB
aC:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av&32 != 0 {
		goto aS
	}
	aw = 25638224
	if aw == c {
		goto aT
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = cs
aU:
	H = ax
m:
	ay = H
	goto aD
aS:
	G = Fn11280(m, c)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G != cq {
		ax = G
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av & -33
	H = G
	goto m
aT:
	cr = Fn11280(m, aw)
	a = m.M
	H = cr
	goto m
aE:
	w = l1 + 1
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = 0
	aC = aA
	i = cy
	x = P
aV:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cz&4 != 0 {
		goto aW
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = cA
	aD = cB
	aE = x
	aF = i + 24
aX:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch cC {
	case 0:
		goto c
	default:
		p = i
	case 12:
		goto aY
	}
g:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cT == 0 {
		goto c
	}
	aV = p
	aW = 0
	aX = p + 8
aZ:
	cU = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(b) <= uint32(cU) {
		goto a0
	}
	if l == 0 {
		goto a1
	}
	cZ = Fn9858(m, l, b+408, b+412, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = w
	c1 = Fn8926(m, 9007784, b+288)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if N == 0 {
		goto n
	}
	if cZ != 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c3 == 42 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aY
	c6 = Fn8926(m, 8788638, b+272)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
o:
	df = *(*int32)(unsafe.Add(a, _consts[70]))
	dg = m.T0[df].(func(*base.Module, int32, int32) int32)(m, 9337578, 4)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
a3:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if di == 0 {
		goto a4
	}
	Fn8029(m, aV, l1+2)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
c:
	a1 = aC - 1
	if a1 != 0 {
		aB = l
		aC = a1
		i = aF
		x = aE
		goto aV
	}
	goto aF
aW:
	l = aB
	aD = x
	aE = x + 1
	aF = i + 16
	goto aX
aY:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		p = g
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	if cD&64 != 0 {
		goto a5
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+184))
	aN = *(*int32)(unsafe.Add(a, uint32(cO+(g-o-32)>>2)))
	if aN != 0 {
		L = aN
		goto a6
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+108))
	if aP != 0 {
		goto a7
	}
a8:
	aU = 0
a9:
	K = aU
ba:
	if K == 0 {
		p = g
		goto g
	}
	L = K
a6:
	cS = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if cS&33554431 == 0 {
		p = g
		goto g
	}
	aV = g
	aW = L
	aX = g + 8
	goto aZ
a5:
	n = o
bb:
	I = (g - n - 32) >> 4
	if I < 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if cE <= I {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aG)+184))
	aH = *(*int32)(unsafe.Add(a, uint32(cF+I<<2)))
	if aH == 0 {
		aM = n
		goto q
	}
	y = aH
h:
	K = y
	goto ba
q:
	cM = Fn11601(m, aM, g)
	a = m.M
	y = cM
	goto h
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+184))
	aL = *(*int32)(unsafe.Add(a, uint32(cL+(g-u-32)>>2)))
	if aL != 0 {
		y = aL
		goto h
	}
	aM = u
	goto q
p:
	aI = 0
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if J < aI {
		y = aI
		goto h
	}
	if 1073741824 <= uint32(J) {
		goto bd
	}
	u = n
	aK = J
be:
	if aK&1073741824 != 0 {
		n = u
		goto bb
	}
	goto bc
bd:
	cG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cH = Fn11333(m, 25638692, cG)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	u = aJ
	aK = cJ
	goto be
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(aO)+104))
	z = cP
	aQ = aP * 24
bf:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if cQ != 0 {
		goto bg
	}
bh:
	aS = 24
	aT = aQ - aS
	if aT != 0 {
		z = z + aS
		aQ = aT
		goto bf
	}
	goto a8
bg:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	cR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cR == g-o {
		aU = aR
		goto a9
	}
	goto bh
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = w
	cV = Fn8926(m, 8630241, b+304)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto c
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	cX = Fn8926(m, 9337566, b+240)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto a3
n:
	c8 = Fn8926(m, 9287909, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)+12))
	db = Fn8990(m, l+16, da)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = Fn8926(m, 9287909, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto o
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aY
	c4 = Fn8926(m, 8907107, b+256)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto o
a4:
	dK = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dK
	q = Fn9856(m, b+232)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = w
	dk = Fn8926(m, 9346088, b+208)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aZ&64 != 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = dm - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto c
	}
	if aZ&128 != 0 {
		goto bi
	}
	Fn9443(m, q)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto c
bi:
	Fn28045(m, q)
	a = m.M
	goto c
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1 - 1
	ds = Fn8926(m, 8990494, b+192)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aH
aI:
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dw & -33
	goto b
J:
	O = 0
	goto K
L:
	a4 = O
	goto M
N:
	a5 = 9273732
	goto O
v:
	a8 = a6
	goto w
y:
	a9 = 9273732
	goto z
}
func Fn8888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, y, H, X, a4, a5, a6, c, a7, a8, a9, ba, d, I, Y, bb int32
	var bc, aq, Z, bd, be, ar, bf, bg, aa, as, ab, at, B, C, au, av int32
	var aw, bh, z, bi, bj, bk, bl, ac, b, k, l, A, ax, e, ay, az int32
	var ad, J, ae, bm, bn, bo, bp, n, o, aA, f, aB, aC, af, K, ag int32
	var bq, br, bs, bt, p, q, aD, aE, g, aF, ah, L, ai, bu, bv, bw int32
	var bx, r, s, aG, h, aH, aI, aj, N, ak, by, bz, bA, bB, t, u int32
	var aJ, aK, i, aL, al, O, am, bC, bD, bE, bF, j, x, aM, v, bG int32
	var aN, bH, bI, an, bJ, aO, P, aP, bK, aQ, Q, aR, bL, aS, ao, bM int32
	var D, bN, aT, bO, bP, aU, bQ, bR, aV, R, bS, aW, bT, E, S, bU int32
	var aX, bV, F, T, bW, aY, bX, G, U, bY, aZ, bZ, V, W, b0, a0 int32
	var a1, b1, b2, ap, b3, a2, b4, w int32
	a3 = m.G0
	y = a3 - 32
	m.G0 = y
	H = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a8 = Fn8877(m, l1, X, a4, a5, a6, l0+692, c, a7, 8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		w = H
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if ba != 0 {
		goto v
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto w
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch I - 254 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(I) <= 250 {
		b = z
		k = I
		l = c + 1
		goto e
	}
	switch I - 252 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	b = z
	k = -1
	l = c + 1
e:
	A = d + c
	if uint32(A-l) < uint32(k) {
		goto c
	}
	if k == 0 {
		goto B
	}
	ax = k + l
	e = ax
	ay = l
	az = ax
	ad = k + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	J = c - az + d
	if J == 0 {
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(ae) <= 250 {
		n = ae
		o = e + 1
		goto f
	}
	switch ae - 251 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	if uint32(J) < 9 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+1))
	n = bp
	o = e + 9
f:
	if uint32(A-o) < uint32(n) {
		goto c
	}
	if n == 0 {
		goto G
	}
	aA = o + n
	f = aA
	aB = o
	aC = aA
	af = n + ad + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	K = c - aC + d
	if K == 0 {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(ag) <= 250 {
		p = ag
		q = f + 1
		goto g
	}
	switch ag - 251 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	if uint32(K) < 9 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+1))
	p = bt
	q = f + 9
g:
	if uint32(A-q) < uint32(p) {
		goto c
	}
	if p == 0 {
		goto L
	}
	aD = p + q
	aE = q
	g = aD
	aF = aD
	ah = p + af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	L = c - aF + d
	if L == 0 {
		goto m
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(ai) <= 250 {
		r = ai
		s = g + 1
		goto h
	}
	switch ai - 251 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	if uint32(L) < 9 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+1))
	r = bx
	s = g + 9
h:
	if uint32(A-s) < uint32(r) {
		goto c
	}
	if r == 0 {
		goto Q
	}
	aG = s + r
	h = aG
	aH = s
	aI = aG
	aj = r + ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	N = c - aI + d
	if N == 0 {
		goto n
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(ak) <= 250 {
		t = ak
		u = h + 1
		goto i
	}
	switch ak - 251 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	if uint32(N) < 9 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+1))
	t = bB
	u = h + 9
i:
	if uint32(A-u) < uint32(t) {
		goto c
	}
	if t == 0 {
		goto V
	}
	aJ = u + t
	aK = u
	i = aJ
	aL = aJ
	al = t + aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	O = c - aL + d
	if O == 0 {
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(am) <= 250 {
		j = am
		x = i + 1
		goto j
	}
	switch am - 251 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	if uint32(O) < 9 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+1))
	j = bF
	x = i + 9
j:
	if uint32(A-x) < uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if j != 0 {
		goto aa
	}
	aM = 9357320
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	v = x + j
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bG != 12 {
		goto ac
	}
	an = d
ad:
	if uint32(an) < uint32(v-c+12) {
		goto ae
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	aO = *(*int32)(unsafe.Add(a, uint32(v)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	aQ = v + 13
	if uint32(P) <= 9 {
		goto af
	}
	if P != 13 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP | 32768
t:
	Q = an + (c - aQ)
	if Q == 0 {
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if uint32(aR) < 251 {
		goto q
	}
	switch aR - 251 {
	case 0:
		goto d
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	if uint32(Q) < 9 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)+14))
	if 4294967293 < uint32(bL) {
		goto d
	}
q:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1370
	Fn8929(m, 0, 2, 9230026, y+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	w = 1
b:
	m.G0 = y + 32
	return w
a:
	return 0
v:
	w = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	Fn8929(m, 0, 2, 9230117, y)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a2 = 0
	Fn8929(m, a2, 2, 8907595, a2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	w = H
	goto b
w:
	ap = 1296
	goto r
s:
	b = ac
	k = -2
	l = c
	goto e
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+1))
	b = av
	k = bl
	l = c + 9
	goto e
x:
	if 8 <= uint32(d) {
		goto aj
	}
	aw = 0
	Fn8929(m, aw, 2, 8996437, aw)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	w = H
	goto b
y:
	if d == 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = 2000
	Y = 0
	bb = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l1)+537)) = bb
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+541)) = uint8(bc)
	aq = l1 + 24
	Z = d - 1
	if uint32(Z) < 3 {
		C = Y
		goto p
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+544)) = bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if be != 35 {
		goto al
	}
	if uint32(Z) < 8 {
		C = Y
		goto p
	}
	ar = l1 + 537
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(ar)+4)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bg
	aa = c + 9
am:
	as = 0
	ab = c + 1 - aa + Z
	if ab == as {
		C = as
		goto p
	}
	at = 512
	if at <= ab {
		goto an
	}
	B = ab
ao:
	if B == 0 {
		C = B
		goto p
	}
	base.MemoryCopy(m, aq, aa, B)
	C = B
p:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+542)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(C+aq))) = uint8(au)
	w = Y
	goto b
ak:
	ap = 1300
	goto r
al:
	aa = c + 3
	goto am
an:
	B = at
	goto ao
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d != 8 {
		goto ai
	}
	ac = av
	goto s
A:
	if uint32(d) < 4 {
		ac = z
		goto s
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	b = z
	k = bj | bk<<16
	l = c + 4
	goto e
z:
	if uint32(d) < 3 {
		ac = z
		goto s
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	b = z
	k = bi
	l = c + 3
	goto e
c:
	a1 = 0
	Fn8929(m, a1, 2, 8392143, a1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	w = H
	goto b
B:
	e = l
	ay = 9357320
	az = l
	ad = 0
	goto C
k:
	n = -2
	o = e
	goto f
F:
	if uint32(J) < 4 {
		goto k
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	n = bn | bo<<16
	o = e + 4
	goto f
E:
	if uint32(J) < 3 {
		goto k
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	n = bm
	o = e + 3
	goto f
D:
	n = -1
	o = e + 1
	goto f
G:
	f = o
	aB = 9357320
	aC = o
	af = ad
	goto H
l:
	p = -2
	q = f
	goto g
K:
	if uint32(K) < 4 {
		goto l
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	p = br | bs<<16
	q = f + 4
	goto g
J:
	if uint32(K) < 3 {
		goto l
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	p = bq
	q = f + 3
	goto g
I:
	p = -1
	q = f + 1
	goto g
L:
	aE = 9357320
	g = q
	aF = q
	ah = af
	goto M
m:
	r = -2
	s = g
	goto h
P:
	if uint32(L) < 4 {
		goto m
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	r = bv | bw<<16
	s = g + 4
	goto h
O:
	if uint32(L) < 3 {
		goto m
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	r = bu
	s = g + 3
	goto h
N:
	r = -1
	s = g + 1
	goto h
Q:
	h = s
	aH = 9357320
	aI = s
	aj = ah
	goto R
n:
	t = -2
	u = h
	goto i
U:
	if uint32(N) < 4 {
		goto n
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(h)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	t = bz | bA<<16
	u = h + 4
	goto i
T:
	if uint32(N) < 3 {
		goto n
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(h)+1)))
	t = by
	u = h + 3
	goto i
S:
	t = -1
	u = h + 1
	goto i
V:
	aK = 9357320
	i = u
	aL = u
	al = aj
	goto W
o:
	j = -2
	x = i
	goto j
Z:
	if uint32(O) < 4 {
		goto o
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	j = bD | bE<<16
	x = i + 4
	goto j
Y:
	if uint32(O) < 3 {
		goto o
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	j = bC
	x = i + 3
	goto j
X:
	j = -1
	x = i + 1
	goto j
aa:
	aM = x
	goto ab
ac:
	aN = 0
	Fn8929(m, aN, 2, 9196103, aN)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = bI
	goto ad
ae:
	ap = 1330
	goto r
af:
	if P != 7 {
		goto u
	}
	switch aO - 8 {
	case 0, 6:
		goto u
	default:
		goto t
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto ap
	}
	ao = al
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	D = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, aS, ao)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aT != 0 {
		goto ar
	}
	bR = *(*int32)(unsafe.Add(a, _consts[73]))
	aV = bR
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 0 {
		goto at
	}
	E = D
au:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S != 0 {
		goto av
	}
	F = E
aw:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		goto ax
	}
	G = F
ay:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U != 0 {
		goto az
	}
	V = G
aA:
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if W == 0 {
		goto aB
	}
	if W != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+W))) = uint8(a0)
	w = a0
	goto b
ag:
	if 2 < uint32(Q) {
		goto q
	}
	goto d
ah:
	if 3 < uint32(Q) {
		goto q
	}
	goto d
ap:
	ao = j + al + 1
	goto aq
ar:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bP = *(*int32)(unsafe.Add(a, _consts[74]))
	aU = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, bO, aT, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 16
	aV = aU
	goto as
at:
	if R != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	aW = D + R
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bT)
	E = aW + 1
	goto au
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, D, bS, R)
	goto aF
av:
	if S != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aX = E + S
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bV)
	F = aX + 1
	goto aw
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, E, bU, S)
	goto aH
ax:
	if T != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	aY = F + T
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(bX)
	G = aY + 1
	goto ay
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, F, bW, T)
	goto aJ
az:
	if U != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	aZ = G + U
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bZ)
	V = aZ + 1
	goto aA
aK:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, G, bY, U)
	goto aL
aB:
	w = 0
	goto b
aC:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, V, b0, W)
	goto aD
}
func Fn9380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	l := m.M
	var v, i, w, x, y, p, z, A, B, C, s, t, u, D, n, E int32
	var F, G, H, I, J, d, e, K, f, a, L, N, O, P, Q, R int32
	var S, T, j, U, q, V, W, X, b, Y, Z, aa, ab, k, ac, r int32
	var ad, ae, af, g, h, c, ag, ah, o int32
	switch int32(uint32(l2)>>30)&2 | (int32(uint32(l1)>>29)&4 | int32(uint32(l0)>>28)&8) | int32(uint32(l3)>>31) {
	case 0, 3, 12, 15:
		goto n
	default:
	case 2:
		goto o
	case 8:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 14:
		goto s
	}
t:
	return
e:
	*(*int32)(unsafe.Add(l, uint32(l4)+4)) = o
	goto t
f:
	*(*int32)(unsafe.Add(l, uint32(l4))) = ag & l2
	if l3 < l1 {
		goto u
	}
	ah = l3
v:
	o = ah
	goto e
a:
	ag = (0 - c) & (l0 | c)
	goto f
d:
	o = g & h
	goto e
g:
	*(*int32)(unsafe.Add(l, uint32(l4))) = Y & l2
	Z = -1
	aa = l3 & (l1 ^ Z)
	ab = l1 & (l3 ^ Z)
	k = -2147483648
w:
	if k&ab != 0 {
		goto x
	}
	if k&aa == 0 {
		goto h
	}
	ac = l3 | (k ^ -1)
	if uint32(ac) < uint32(l2) {
		goto h
	}
	g = l1
	h = ac
	goto d
b:
	Y = (0 - b) & (l0 | b)
	goto g
s:
	K = 0
	f = l0 | l2
	if K <= f {
		a = -2147483648
		goto c
	}
	if uint32(f) < 3221225472 {
		a = 1073741824
		goto c
	}
	if uint32(f) < 3758096384 {
		a = 536870912
		goto c
	}
	if uint32(f) < 4026531840 {
		a = 268435456
		goto c
	}
	if uint32(f) < 4160749568 {
		a = 134217728
		goto c
	}
	if uint32(f) < 4227858432 {
		a = 67108864
		goto c
	}
	if uint32(f) < 4261412864 {
		a = 33554432
		goto c
	}
	if uint32(f) < 4278190080 {
		a = 16777216
		goto c
	}
	if uint32(f) < 4286578688 {
		a = 8388608
		goto c
	}
	if uint32(f) < 4290772992 {
		a = 4194304
		goto c
	}
	if uint32(f) < 4292870144 {
		a = 2097152
		goto c
	}
	if uint32(f) < 4293918720 {
		a = 1048576
		goto c
	}
	if uint32(f) < 4294443008 {
		a = 524288
		goto c
	}
	if uint32(f) < 4294705152 {
		a = 262144
		goto c
	}
	if uint32(f) < 4294836224 {
		a = 131072
		goto c
	}
	if uint32(f) < 4294901760 {
		a = 65536
		goto c
	}
	if uint32(f) < 4294934528 {
		a = 32768
		goto c
	}
	if uint32(f) < 4294950912 {
		a = 16384
		goto c
	}
	if uint32(f) < 4294959104 {
		a = 8192
		goto c
	}
	if uint32(f) < 4294963200 {
		a = 4096
		goto c
	}
	if uint32(f) < 4294965248 {
		a = 2048
		goto c
	}
	if uint32(f) < 4294966272 {
		a = 1024
		goto c
	}
	if uint32(f) < 4294966784 {
		a = 512
		goto c
	}
	if uint32(f) < 4294967040 {
		a = 256
		goto c
	}
	if uint32(f) < 4294967168 {
		a = 128
		goto c
	}
	if uint32(f) < 4294967232 {
		a = 64
		goto c
	}
	if uint32(f) < 4294967264 {
		a = 32
		goto c
	}
	if uint32(f) < 4294967280 {
		a = 16
		goto c
	}
	if uint32(f) < 4294967288 {
		a = 8
		goto c
	}
	if uint32(f) < 4294967292 {
		a = 4
		goto c
	}
	if uint32(f) < 4294967294 {
		a = 2
		goto c
	}
	if f == -1 {
		O = l2
		goto y
	}
	a = 1
c:
	L = K - a
	N = L & (l0 | a)
	if uint32(N) <= uint32(l1) {
		P = l2
		Q = N
		goto z
	}
	O = (l2 | a) & L
y:
	P = O
	Q = l0
z:
	*(*int32)(unsafe.Add(l, uint32(l4))) = P & Q
	R = -1
	S = l3 & (l1 ^ R)
	T = l1 & (l3 ^ R)
	j = -2147483648
A:
	if j&T != 0 {
		goto B
	}
	if j&S == 0 {
		goto i
	}
	X = j
C:
	g = l1
	h = l3 | (X ^ -1)
	goto d
r:
	e = l0 | l2
	if 0 <= e {
		goto D
	}
	if uint32(e) < 3221225472 {
		goto E
	}
	if uint32(e) < 3758096384 {
		goto F
	}
	if uint32(e) < 4026531840 {
		goto G
	}
	if uint32(e) < 4160749568 {
		goto H
	}
	if uint32(e) < 4227858432 {
		goto I
	}
	if uint32(e) < 4261412864 {
		goto J
	}
	if uint32(e) < 4278190080 {
		goto K
	}
	if uint32(e) < 4286578688 {
		goto L
	}
	if uint32(e) < 4290772992 {
		goto M
	}
	if uint32(e) < 4292870144 {
		goto N
	}
	if uint32(e) < 4293918720 {
		goto O
	}
	if uint32(e) < 4294443008 {
		goto P
	}
	if uint32(e) < 4294705152 {
		goto Q
	}
	if uint32(e) < 4294836224 {
		goto R
	}
	if uint32(e) < 4294901760 {
		goto S
	}
	if uint32(e) < 4294934528 {
		goto T
	}
	if uint32(e) < 4294950912 {
		goto U
	}
	if uint32(e) < 4294959104 {
		goto V
	}
	if uint32(e) < 4294963200 {
		goto W
	}
	if uint32(e) < 4294965248 {
		goto X
	}
	if uint32(e) < 4294966272 {
		goto Y
	}
	if uint32(e) < 4294966784 {
		goto Z
	}
	if uint32(e) < 4294967040 {
		goto aa
	}
	if uint32(e) < 4294967168 {
		goto ab
	}
	if uint32(e) < 4294967232 {
		goto ac
	}
	if uint32(e) < 4294967264 {
		goto ad
	}
	if uint32(e) < 4294967280 {
		goto ae
	}
	if uint32(e) < 4294967288 {
		goto af
	}
	if uint32(e) < 4294967292 {
		goto ag
	}
	if uint32(e) < 4294967294 {
		goto ah
	}
	if e == -1 {
		Y = l0
		goto g
	}
	b = 1
	goto b
q:
	d = l0 | l2
	if 0 <= d {
		goto ai
	}
	if uint32(d) < 3221225472 {
		goto aj
	}
	if uint32(d) < 3758096384 {
		goto ak
	}
	if uint32(d) < 4026531840 {
		goto al
	}
	if uint32(d) < 4160749568 {
		goto am
	}
	if uint32(d) < 4227858432 {
		goto an
	}
	if uint32(d) < 4261412864 {
		goto ao
	}
	if uint32(d) < 4278190080 {
		goto ap
	}
	if uint32(d) < 4286578688 {
		goto aq
	}
	if uint32(d) < 4290772992 {
		goto ar
	}
	if uint32(d) < 4292870144 {
		goto as
	}
	if uint32(d) < 4293918720 {
		goto at
	}
	if uint32(d) < 4294443008 {
		goto au
	}
	if uint32(d) < 4294705152 {
		goto av
	}
	if uint32(d) < 4294836224 {
		goto aw
	}
	if uint32(d) < 4294901760 {
		goto ax
	}
	if uint32(d) < 4294934528 {
		goto ay
	}
	if uint32(d) < 4294950912 {
		goto az
	}
	if uint32(d) < 4294959104 {
		goto aA
	}
	if uint32(d) < 4294963200 {
		goto aB
	}
	if uint32(d) < 4294965248 {
		goto aC
	}
	if uint32(d) < 4294966272 {
		goto aD
	}
	if uint32(d) < 4294966784 {
		goto aE
	}
	if uint32(d) < 4294967040 {
		goto aF
	}
	if uint32(d) < 4294967168 {
		goto aG
	}
	if uint32(d) < 4294967232 {
		goto aH
	}
	if uint32(d) < 4294967264 {
		goto aI
	}
	if uint32(d) < 4294967280 {
		goto aJ
	}
	if uint32(d) < 4294967288 {
		goto aK
	}
	if uint32(d) < 4294967292 {
		goto aL
	}
	if uint32(d) < 4294967294 {
		goto aM
	}
	if d == -1 {
		ag = l0
		goto f
	}
	c = 1
	goto a
p:
	*(*int32)(unsafe.Add(l, uint32(l4))) = 0
	o = l3
	goto e
o:
	*(*int32)(unsafe.Add(l, uint32(l4))) = 0
	o = l1
	goto e
n:
	v = l0 | l2 ^ -1
	i = -2147483648
aN:
	if i&v != 0 {
		goto aO
	}
aP:
	p = int32(uint32(i) >> 1)
	if p&v != 0 {
		goto aQ
	}
aR:
	C = int32(uint32(i) >> 2)
	if C != 0 {
		i = C
		goto aN
	}
	s = l2
j:
	t = s
	u = l0
k:
	*(*int32)(unsafe.Add(l, uint32(l4))) = t & u
	D = -1
	n = -2147483648
aS:
	if n&(l1&(l3^D)) != 0 {
		goto aT
	}
	if n&(l3&(l1^D)) == 0 {
		goto l
	}
	F = l3 | (n ^ -1)
	if uint32(l2) <= uint32(F) {
		I = l1
		J = F
		goto aU
	}
l:
	G = int32(uint32(n) >> 1)
	if G != 0 {
		n = G
		goto aS
	}
	H = l1
aV:
	I = H
	J = l3
aU:
	o = I & J
	goto e
aO:
	w = 0 - i
	x = w & (l0 | i)
	if uint32(x) <= uint32(l1) {
		goto aW
	}
	y = (l2 | i) & w
	if uint32(y) <= uint32(l3) {
		s = y
		goto j
	}
	goto aP
aW:
	t = l2
	u = x
	goto k
aQ:
	z = 0 - p
	A = z & (l0 | p)
	if uint32(A) <= uint32(l1) {
		goto aX
	}
	B = (l2 | p) & z
	if uint32(B) <= uint32(l3) {
		s = B
		goto j
	}
	goto aR
aX:
	t = l2
	u = A
	goto k
aT:
	E = l1 | (n ^ -1)
	if uint32(E) < uint32(l0) {
		goto l
	}
	H = E
	goto aV
ai:
	c = -2147483648
	goto a
aj:
	c = 1073741824
	goto a
ak:
	c = 536870912
	goto a
al:
	c = 268435456
	goto a
am:
	c = 134217728
	goto a
an:
	c = 67108864
	goto a
ao:
	c = 33554432
	goto a
ap:
	c = 16777216
	goto a
aq:
	c = 8388608
	goto a
ar:
	c = 4194304
	goto a
as:
	c = 2097152
	goto a
at:
	c = 1048576
	goto a
au:
	c = 524288
	goto a
av:
	c = 262144
	goto a
aw:
	c = 131072
	goto a
ax:
	c = 65536
	goto a
ay:
	c = 32768
	goto a
az:
	c = 16384
	goto a
aA:
	c = 8192
	goto a
aB:
	c = 4096
	goto a
aC:
	c = 2048
	goto a
aD:
	c = 1024
	goto a
aE:
	c = 512
	goto a
aF:
	c = 256
	goto a
aG:
	c = 128
	goto a
aH:
	c = 64
	goto a
aI:
	c = 32
	goto a
aJ:
	c = 16
	goto a
aK:
	c = 8
	goto a
aL:
	c = 4
	goto a
aM:
	c = 2
	goto a
D:
	b = -2147483648
	goto b
E:
	b = 1073741824
	goto b
F:
	b = 536870912
	goto b
G:
	b = 268435456
	goto b
H:
	b = 134217728
	goto b
I:
	b = 67108864
	goto b
J:
	b = 33554432
	goto b
K:
	b = 16777216
	goto b
L:
	b = 8388608
	goto b
M:
	b = 4194304
	goto b
N:
	b = 2097152
	goto b
O:
	b = 1048576
	goto b
P:
	b = 524288
	goto b
Q:
	b = 262144
	goto b
R:
	b = 131072
	goto b
S:
	b = 65536
	goto b
T:
	b = 32768
	goto b
U:
	b = 16384
	goto b
V:
	b = 8192
	goto b
W:
	b = 4096
	goto b
X:
	b = 2048
	goto b
Y:
	b = 1024
	goto b
Z:
	b = 512
	goto b
aa:
	b = 256
	goto b
ab:
	b = 128
	goto b
ac:
	b = 64
	goto b
ad:
	b = 32
	goto b
ae:
	b = 16
	goto b
af:
	b = 8
	goto b
ag:
	b = 4
	goto b
ah:
	b = 2
	goto b
i:
	q = int32(uint32(j) >> 1)
	if T&q != 0 {
		goto aY
	}
	if q&S != 0 {
		X = q
		goto C
	}
aZ:
	W = int32(uint32(j) >> 2)
	if W != 0 {
		j = W
		goto A
	}
	g = l1
	h = l3
	goto d
B:
	U = l1 | (j ^ -1)
	if uint32(U) < uint32(l0) {
		goto i
	}
	g = U
	h = l3
	goto d
aY:
	V = l1 | (q ^ -1)
	if uint32(V) < uint32(l0) {
		goto aZ
	}
	g = V
	h = l3
	goto d
a0:
	g = l1
	h = l3
	goto d
a1:
	if r&aa == 0 {
		goto m
	}
	ae = l3 | (r ^ -1)
	if uint32(ae) < uint32(l2) {
		goto m
	}
	g = l1
	h = ae
	goto d
x:
	ad = k
a2:
	g = l1 | (ad ^ -1)
	h = l3
	goto d
h:
	r = int32(uint32(k) >> 1)
	if ab&r == 0 {
		goto a1
	}
	ad = r
	goto a2
m:
	af = int32(uint32(k) >> 2)
	if af != 0 {
		k = af
		goto w
	}
	goto a0
u:
	ah = l1
	goto v
}
func Fn11500(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, h, c, bY, b, S, bZ, x, as, b0, b1, b2, at, b3, au, b4 int32
	var av, aw, y, b5, b6, ax, T, U, b7, V, ay, b8, n, b9, z, az int32
	var ca, cb, cc, aA, cd, aB, ce, aC, aD, A, cf, cg, aE, W, t, ch int32
	var d, ci, i, cj, ck, cl, aF, X, cm, aG, cn, B, aH, C, Y, co int32
	var D, aI, cp, cq, aJ, cr, o, aK, cs, E, ct, cu, Z, cv, cw, aa int32
	var ab, cx, cy, cz, cA, cB, cC, cD, ac, aL, aM, cE, aN, aO, cF, cG int32
	var cH, aP, e, cI, ad, p, F, cJ, aQ, cK, ae, af, aR, aS, aT, G int32
	var aU, H, aV, ag, cL, ah, cM, cN, cO, cP, cQ, cR, ai, cS, aW, cT int32
	var q, cU, aX, cV, cW, cX, cY, r, cZ, aY, c0, c1, c2, aZ, c3, c4 int32
	var c5, c6, c7, u, a0, c8, a1, a2, c9, a3, a4, a5, da, a6, aj, a7 int32
	var a8, db, a9, dc, ba, dd, de, ak, bb, bc, df, dg, dh, I, bd, di int32
	var j, dj, be, dk, bf, dl, bg, dm, bh, bi, dn, bj, do, dp, dq, dr int32
	var ds, bk, dt, du, al, bl, bm, dv, bn, bo, dw, dx, dy, bp, f, dz int32
	var dA, dB, dC, dD, dE, J, dF, g, dG, dH, bq, dI, br, dJ, dK, bs int32
	var dL, am, dM, dN, v, bt, K, bu, an, bv, dO, L, bw, bx, dP, by int32
	var bz, N, bA, ao, dQ, dR, dS, bB, dT, k, bC, dU, O, dV, dW, ap int32
	var dX, dY, aq, P, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, Q int32
	var bD, ea, l, eb, bE, ec, bF, ed, bG, ee, bH, bI, ef, bJ, eg, eh int32
	var ei, ej, ek, bK, el, em, en, eo, ar, ep, bL, bM, eq, bN, er, bO int32
	var es, bP, bQ, et, R, eu, bR, bS, ev, ew, bT, ex, bU, ey, bV, bW int32
	var ez, s int32
	var bX int64
	_, _, _ = bZ, b9, en
	w = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = l0
	S = bY
F:
	if 0 <= S {
		goto G
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8 + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b9 = 25638692
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = 0
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ca&4 != 0 {
		goto H
	}
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	ce = *(*int32)(unsafe.Add(a, _consts[77]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+(ce|z)<<2)))
	if aC == -1 {
		W = az
		goto i
	}
	aD = aC
I:
	A = aD + aB
	cf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cf != z {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cg != 0 {
		goto p
	}
	t = A
q:
	if S&1073741824 != 0 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dF & 2147483647
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto r
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dG&64 != 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dH + 1
r:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bq == 0 {
		k = w
		goto s
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if dI&2 == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+176))
	if br == 0 {
		goto t
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[78]))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+br)))
	bs = dK
K:
	dL = *(*int32)(unsafe.Add(a, uint32(bs)))
	am = Fn9490(m, bq<<4)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if dN <= 0 {
		k = am
		goto s
	}
	v = 0
	bt = w
L:
	K = b + v
	bu = K + 32
	an = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = K + 36
	dO = *(*int32)(unsafe.Add(a, uint32(bv)))
	L = v + am
	bw = K + 40
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bx
	*(*int32)(unsafe.Add(a, uint32(L+4))) = dO
	*(*int32)(unsafe.Add(a, uint32(L))) = an
	if bx&65280 != 0 {
		goto M
	}
N:
	by = K + 44
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(L+12))) = bz
	if bz&4 != 0 {
		goto O
	}
P:
	bB = bt + 1
	dT = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bB < dT {
		v = v + 16
		bt = bB
		goto L
	}
	k = am
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+6)))
	if dU&4 == 0 {
		aq = bC
		goto u
	}
	O = Fn9474(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, O, dW, int32(156))
	ap = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if dX&64 != 0 {
		aq = O
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dY + 1
	aq = O
u:
	P = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	Fn10039(m, aq, dZ, d0, h+-16, 1, h+-32, P, P)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[79]))
	if d2 != 0 {
		goto Q
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if d4 != 1 {
		goto R
	}
	if k != 0 {
		goto S
	}
T:
	if g == 0 {
		goto j
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ej&64 != 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = ek - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto j
	}
	Fn11322(m, g)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
j:
	em = *(*int32)(unsafe.Add(a, uint32(b)+8))
	en = Fn11319(m, 25638692, em)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ar = b
v:
	ep = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = ep - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if bL == 0 {
		goto U
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bN == 26 {
		goto V
	}
	bP = b
	bQ = bN
W:
	if bQ&-1008 != 0 {
		goto w
	}
	Fn11215(m, bP)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
w:
	s = ar
d:
	m.G0 = c - -64
	return s
G:
	bZ = 25638692
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if b0&4 != 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	b4 = *(*int32)(unsafe.Add(a, _consts[77]))
	av = *(*int32)(unsafe.Add(a, uint32(au+(b4|x)<<2)))
	if av == -1 {
		T = as
		goto k
	}
	aw = av
Y:
	y = aw + au
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if b5 != x {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if b6 != 0 {
		goto x
	}
	U = y
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	ay = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if 1073741823 < uint32(ay) {
		b = V
		S = ay
		goto F
	}
	s = V
	goto d
k:
	U = T
	goto y
X:
	b1 = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(x) < uint32(b1) {
		goto Z
	}
aa:
	U = 0
	goto y
Z:
	b2 = *(*int32)(unsafe.Add(a, _consts[76]))
	at = b2 + x<<4
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if b3 != 0 {
		T = at
		goto k
	}
	goto aa
ab:
	T = as
	goto k
x:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ax != -1 {
		aw = ax
		goto Y
	}
	goto ab
i:
	t = W
	goto q
H:
	cb = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(z) < uint32(cb) {
		goto ac
	}
ad:
	t = 0
	goto q
ac:
	cc = *(*int32)(unsafe.Add(a, _consts[76]))
	aA = cc + z<<4
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if cd != 0 {
		W = aA
		goto i
	}
	goto ad
ae:
	W = az
	goto i
p:
	aE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aE != -1 {
		aD = aE
		goto I
	}
	goto ae
af:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bT == 26 {
		goto ag
	}
	bV = b
	bW = bT
ah:
	if bW&-1008 != 0 {
		goto ai
	}
	Fn11215(m, bV)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	s = R
	goto d
z:
	Fn11600(m, b)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	s = 0
	goto d
A:
	eu = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = eu - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	if bR != 0 {
		goto af
	}
	bS = 0
	Fn11878(m, bS, 8656784, bS)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto z
J:
	if t != 0 {
		goto aj
	}
	d = 0
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci & 1073741823
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto B
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cj&64 != 0 {
		goto B
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ck + 1
B:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	if aF == 0 {
		o = w
		goto C
	}
	X = Fn9490(m, aF<<4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if cn <= 0 {
		o = X
		goto C
	}
	B = 0
	aH = w
al:
	C = b + B
	Y = *(*int32)(unsafe.Add(a, uint32(C+32)))
	co = *(*int32)(unsafe.Add(a, uint32(C+36)))
	D = B + X
	aI = *(*int32)(unsafe.Add(a, uint32(C+40)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(D+4))) = co
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	if aI&65280 != 0 {
		goto am
	}
an:
	cq = *(*int32)(unsafe.Add(a, uint32(C+44)))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = cq
	aJ = aH + 1
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if aJ < cr {
		B = B + 16
		aH = aJ
		goto al
	}
	o = X
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	if cs&4 == 0 {
		aa = aK
		goto D
	}
	E = Fn9474(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, E, cu, int32(156))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if cv&64 != 0 {
		aa = E
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
	aa = E
D:
	ab = 0
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn10039(m, aa, cx, cy, h+-16, 1, h+-32, ab, ab)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, _consts[79]))
	if cA == 0 {
		goto ao
	}
ap:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD | -1073741824
	Fn11501(m, b, o, i)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	R = ab
	goto A
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	d = ch
	goto ak
a:
	return 0
am:
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp + 1
	goto an
ao:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if cB != 8 {
		goto aq
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p != F {
		goto ar
	}
	ai = ad
as:
	if b != ai {
		goto at
	}
au:
	aW = 0
	Fn11878(m, aW, 8490266, aW)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
E:
	Fn11805(m, h+-16)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto ap
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ac = h + -16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if aL == 10 {
		goto av
	}
	aN = ac
	aO = aL
aw:
	switch aO&255 - 2 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8, 9, 13, 15:
		goto aF
	case 10:
		goto aG
	case 11:
		goto aH
	case 12:
		goto aI
	case 14:
		goto aJ
	case 16:
		goto aK
	case 17:
		goto aL
	default:
		aP = 8710982
	}
aM:
	e = aP
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	Fn11880(m, 8921639, h+-48)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto E
aK:
	aP = 8705109
	goto aM
ay:
	e = 8780740
	goto b
ax:
	e = 8800673
	goto b
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	e = 8493992
	goto b
aJ:
	e = 8896023
	goto b
aI:
	e = 8891287
	goto b
aC:
	e = 8414685
	goto b
aH:
	e = 8839066
	goto b
aG:
	e = 8839331
	goto b
aE:
	e = 8869551
	goto b
aB:
	e = 8758555
	goto b
aA:
	e = 8494133
	goto b
az:
	e = 8459864
	goto b
aD:
	cF = *(*int32)(unsafe.Add(a, uint32(aN)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	e = cH + 16
	goto b
av:
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	aN = aM + 8
	aO = cE
	goto aw
e:
	al = h + -16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if bl == 10 {
		goto aN
	}
	bn = al
	bo = bl
aO:
	switch bo&255 - 2 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	case 6:
		goto aV
	case 7:
		goto aW
	case 8, 9, 13, 15:
		goto aX
	case 10:
		goto aY
	case 11:
		goto aZ
	case 12:
		goto a0
	case 14:
		goto a1
	case 16:
		goto a2
	case 17:
		goto a3
	default:
		bp = 8710982
	}
a4:
	f = bp
c:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn11880(m, 9218177, c)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto E
ar:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cJ&1 != 0 {
		goto a5
	}
	aT = F
a6:
	G = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(G == p)
	if G == p {
		H = aU
		goto l
	}
	if G != 0 {
		aT = G
		goto a6
	}
	H = aU
l:
	aV = H
a7:
	if aV == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if cL != cM {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+192))
	if cN != cO {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+196))
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+196))
	if cP != cQ {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ai = cR
	goto as
a5:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if aQ == 0 {
		goto a8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)+288))
	ae = cK
	af = aQ - 1
a9:
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	aS = base.B2i32(aR == p)
	if aR == p {
		H = aS
		goto l
	}
	if af != 0 {
		ae = ae + 4
		af = af - 1
		goto a9
	}
	H = aS
	goto l
a8:
	aV = 0
	goto a7
ba:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = cU - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX == 0 {
		goto bb
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cW&-1008 != 0 {
		goto m
	}
	Fn11215(m, q)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
m:
	Fn9628(m, d)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY == 0 {
		goto bc
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if c1&-1008 != 0 {
		goto n
	}
	Fn11215(m, r)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
n:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(d))) = bX
	Fn11805(m, d+24)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	c6 = c5 | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7 | 1073741824
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a0&64 != 0 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = 1
	a2 = c8 - a1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a0&15 == a1 {
		goto f
	}
	if a2 != 0 {
		goto f
	}
	Fn11322(m, u)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
f:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	da = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if a3 < da {
		goto bd
	}
be:
	if o != 0 {
		goto bf
	}
bg:
	if i == 0 {
		goto o
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dr&64 != 0 {
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = ds - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto o
	}
	Fn11322(m, i)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
o:
	du = *(*int32)(unsafe.Add(a, uint32(c)+48))
	R = du
	goto A
at:
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if uint32(cS) < 1073741824 {
		goto ba
	}
	goto au
bb:
	Fn11600(m, q)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto m
bc:
	Fn11600(m, r)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto n
bd:
	a6 = a5
	aj = aZ
	a7 = a4
	a8 = 0
bh:
	db = *(*int32)(unsafe.Add(a, uint32(a6)+184))
	a9 = *(*int32)(unsafe.Add(a, uint32(db+aj)))
	if a9 != 0 {
		goto bi
	}
	ak = a7
bj:
	bb = a8 + 1
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	df = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	if bb < df {
		a6 = bc
		aj = aj + 4
		a7 = ak
		a8 = bb
		goto bh
	}
	goto be
bi:
	dc = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = b + 32 + (dc-32)&-16
	Fn11603(m, b, ba)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 21474836480
	de = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ak = de
	goto bj
bf:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+24))
	if 0 < dh {
		goto bk
	}
bl:
	Fn9443(m, o)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bg
bk:
	I = o
	bd = 0
bm:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(I+9))))
	if di == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	be = dj - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be == 0 {
		goto bn
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf == 26 {
		goto bo
	}
	bh = j
	bi = bf
bp:
	if bi&-1008 != 0 {
		goto g
	}
	Fn11215(m, bh)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
g:
	bj = bd + 1
	do = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+24))
	if bj < dp {
		I = I + 16
		bd = bj
		goto bm
	}
	goto bl
bn:
	Fn11804(m, j)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto g
bo:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if dl&2 == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = bg
	bi = dm
	goto bp
a2:
	bp = 8705109
	goto a4
aQ:
	f = 8780740
	goto c
aP:
	f = 8800673
	goto c
aX:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	f = 8493992
	goto c
a1:
	f = 8896023
	goto c
a0:
	f = 8891287
	goto c
aU:
	f = 8414685
	goto c
aZ:
	f = 8839066
	goto c
aY:
	f = 8839331
	goto c
aW:
	f = 8869551
	goto c
aT:
	f = 8758555
	goto c
aS:
	f = 8494133
	goto c
aR:
	f = 8459864
	goto c
aV:
	dw = *(*int32)(unsafe.Add(a, uint32(bn)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	f = dy + 16
	goto c
aN:
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	bn = bm + 8
	bo = dv
	goto aO
t:
	bs = n + 32
	goto K
M:
	dP = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = dP + 1
	goto N
O:
	N = v + dL
	bA = *(*int32)(unsafe.Add(a, uint32(N+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	dQ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = dQ
	*(*int32)(unsafe.Add(a, uint32(bu))) = ao
	*(*int32)(unsafe.Add(a, uint32(bw))) = bA
	if bA&65280 != 0 {
		goto bq
	}
br:
	dS = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dS
	goto P
bq:
	dR = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dR + 1
	goto br
Q:
	Fn11501(m, b, k, g)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ar = P
	goto v
R:
	Fn11501(m, b, k, g)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn11805(m, h+-16)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	Fn11880(m, 8782382, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ar = P
	goto v
S:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+24))
	if 0 < d9 {
		goto bs
	}
bt:
	Fn9443(m, k)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto T
bs:
	Q = k
	bD = 0
bu:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(Q+9))))
	if ea == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = eb - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE == 0 {
		goto bv
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bF == 26 {
		goto bw
	}
	bH = l
	bI = bF
bx:
	if bI&-1008 != 0 {
		goto h
	}
	Fn11215(m, bH)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
h:
	bJ = bD + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+24))
	if bJ < eh {
		Q = Q + 16
		bD = bJ
		goto bu
	}
	goto bt
bv:
	Fn11804(m, l)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto h
bw:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ed&2 == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = bG
	bI = ee
	goto bx
U:
	bM = 0
	Fn11878(m, bM, 8656784, bM)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto z
V:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if er&2 == 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = bO
	bQ = es
	goto W
ag:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ex&2 != 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
		ey = *(*int32)(unsafe.Add(a, uint32(bU)+4))
		bV = bU
		bW = ey
		goto ah
	}
	s = R
	goto d
ai:
	s = R
	goto d
}
func Fn12117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b2, b, b3, b4, c, b5, b6, x, h, aC, b7, y, b8, b9, ca, i int32
	var z, cb, aD, O, cc, aE, cd, ce, aF, cf, aG, cg, aH, aI, ch, aJ int32
	var aK, aL, ci, cj, aM, j, aN, aO, ck, A, aP, cl, aQ, P, aR, cm int32
	var cn, co, cp, cq, cr, cs, B, ct, cu, aS, cv, cw, cx, Q, cy, aT int32
	var aU, aV, cz, aW, aX, aY, cA, R, aZ, a0, C, S, cB, T, cC, U int32
	var cD, cE, cF, V, a1, cG, cH, cI, cJ, cK, cL, W, cM, X, cN, Y int32
	var cO, cP, cQ, Z, a2, cR, cS, cT, cU, cV, a3, a4, cW, a5, cX, aa int32
	var a6, D, cY, e, f, cZ, c0, a7, a8, a9, ab, c1, ac, c2, ad, c3 int32
	var c4, c5, ae, ba, c6, c7, bb, bc, c8, af, bd, c9, da, E, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, be, dq, bf int32
	var bg, dr, ds, k, dt, du, bh, dv, ag, dw, bi, dx, ah, l, dy, dz int32
	var ai, dA, dB, g, bj, bk, aj, dC, F, ak, n, dD, dE, al, dF, dG int32
	var bl, dH, dI, bm, am, an, bn, dJ, dK, dL, dM, o, ao, bo, dN, dO int32
	var dP, bp, dQ, bq, dR, br, bs, G, dS, dT, bt, ap, aq, p, q, dU int32
	var dV, dW, bu, dX, bv, dY, bw, bx, H, dZ, d0, by, ar, as, at, bz int32
	var d1, d2, d3, bA, d4, d5, d6, bB, d7, bC, I, d, d8, bD, d9, au int32
	var av, bE, bF, bG, J, bH, K, bI, bJ, ea, eb, bK, bL, ec, ed, ee int32
	var ef, eg, eh, aw, L, r, bM, ei, bN, ej, bO, bP, ek, el, em, s int32
	var bQ, en, ax, eo, bR, bS, ep, ay, eq, er, es, bT, et, eu, ev, ew int32
	var bU, ex, ey, bV, ez, eA, eB, eC, bW, t, eD, eE, az, eF, eG, N int32
	var eH, bX, u, eI, eJ, aA, eK, v, eL, eM, aB, eN, eO, bY, eP, bZ int32
	var eQ, eR, eS, eT, eU, eV, eW, w, eX, eY, b0, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, b1 int64
	_, _, _, _, _, _, _ = cD, cK, cO, c3, dc, eg, eq
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b4 = *(*int32)(unsafe.Add(a, _consts[81]))
	c = *(*int32)(unsafe.Add(a, uint32(b3+b4<<2+68)))
	Fn12116(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[79]))
	if b6 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(x) < uint32(aC) {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(x) <= uint32(y) {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b8&16384 != 0 {
		goto n
	}
	Fn9529(m, aC, y)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
A:
	Fn10077(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
n:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ca&8 == 0 {
		goto B
	}
	Fn9536(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, _consts[82]))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aV&16 != 0 {
		goto C
	}
	if aV&64 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = b + 80
	a4 = *(*int32)(unsafe.Add(a, _consts[83]))
	if a4 == 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	a5 = Fn11333(m, a4, cW)
	a = m.M
	if a3 == 0 {
		goto i
	}
	if a5 == 0 {
		goto i
	}
	e3 = int64(*(*int32)(unsafe.Add(a, uint32(a5))))
	*(*int64)(unsafe.Add(a, uint32(a3))) = e3
i:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Fn12123(m, b+72, e4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if uint32(a6) < uint32(aa) {
		goto D
	}
	D = a6
E:
	Fn12122(m, b+72, D)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if D != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[82])) = aT
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ds = m.Gophper.Fn_call(m, dq, bf, bg+16, dr)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ag = Fn12114(m, ds, bf, b+60, b+59, b+58)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if bi != 114 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = b + 60
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if dy == 0 {
		goto K
	}
L:
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(dA)
	g = 0
M:
	if g == 0 {
		goto N
	}
	bk = 0
	aj = Fn9493(m, g, 24, bk)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	F = aj
	ak = bk
O:
	n = b + 60
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dD == 0 {
		goto P
	}
Q:
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(dF)
	bl = 0
R:
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	dH = Fn12128(m, b+60, F+8)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		am = ak
		an = aj
		goto o
	}
	bm = ak + 1
	if g != bm {
		F = F + 24
		ak = bm
		goto O
	}
	bn = aj
S:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dJ&32 != 0 {
		goto T
	}
	eg = Fn12128(m, b+60, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
p:
	aw = g
	L = bn
U:
	if aw != 0 {
		goto V
	}
	if L == 0 {
		goto W
	}
X:
	Fn9443(m, L)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
W:
	eu = *(*int32)(unsafe.Add(a, _consts[79]))
	if eu != 0 {
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ev&32 != 0 {
		goto c
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if ew&32 == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bU-11))))
	if ex&64 != 0 {
		goto Y
	}
	bV = 1
	ez = Fn10075(m, bU-16, l1, bV, bV)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez != 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, _consts[79]))
	if eB != 0 {
		goto c
	}
Z:
	Fn10078(m, ah, l1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
c:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 1
	t = b + 80
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if eD == bW {
		goto aa
	}
ab:
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(eF)
	N = 0
ac:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH + N*12
	if N != 0 {
		goto ad
	}
ae:
	Fn9443(m, ag)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if eR == 1 {
		goto af
	}
ag:
	eV = *(*int32)(unsafe.Add(a, _consts[79]))
	if eV == 0 {
		goto b
	}
	Fn11805(m, l1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cx + Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw + Q
	Fn11878(m, 0, 8412019, b+Q)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
B:
	if x != 0 {
		goto ai
	}
aj:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cg&32 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[83]))
	if aL == aK {
		aM = aK
		goto ak
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	cj = Fn11333(m, aL, ci)
	a = m.M
	aM = base.B2i32(cj != 0)
ak:
	if aM != 0 {
		goto ah
	}
	if aI == 0 {
		goto e
	}
	j = aI
al:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[85]))
	if aO == aN {
		P = aN
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, _consts[86]))
	A = ck
	aP = aO
am:
	cl = *(*int32)(unsafe.Add(a, uint32(A+68)))
	if cl == j {
		P = A
		goto q
	}
	aQ = aP - 1
	if aQ != 0 {
		A = A + 176
		aP = aQ
		goto am
	}
	P = 0
q:
	if P == 0 {
		goto an
	}
	if j == aJ {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs + B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr + B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co + B
	Fn11878(m, 0, 8640856, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
ai:
	i = 0
	z = l0 + 48
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(i) < uint32(y) {
		goto ap
	}
	aD = y
aq:
	O = cb + aD*20
	cc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if cc&33554431 != 0 {
		goto ar
	}
as:
	aG = i + 1
	if x != aG {
		i = aG
		z = z + 16
		goto ao
	}
	goto aj
ap:
	aD = i
	goto aq
ar:
	aE = 0
	cd = Fn10075(m, O+4, z, aE, aE)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	if aF != 0 {
		goto r
	}
	if cd != 0 {
		goto r
	}
	Fn10062(m, h, O, i+1, z)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
r:
	if aF != 0 {
		goto b
	}
	goto as
an:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aR != 0 {
		j = aR
		goto al
	}
	goto e
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn12136(m, aT)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto b
C:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = b + 80
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[83]))
	if aY == aX {
		C = aX
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	R = Fn11333(m, aY, cA)
	a = m.M
	aZ = 0
	a0 = base.B2i32(R != aZ)
	if aW == aZ {
		C = a0
		goto j
	}
	if R == 0 {
		C = a0
		goto j
	}
	e1 = int64(*(*int32)(unsafe.Add(a, uint32(R))))
	*(*int64)(unsafe.Add(a, uint32(aW))) = e1
	C = 1
j:
	if C != 0 {
		goto av
	}
	cT = Fn12126(m, b+72, l0+16)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		goto h
	}
	goto d
av:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto aw
	}
	cB = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = cB + 1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(T) < uint32(cC) {
		V = T
		a1 = S
		goto ax
	}
	U = T
ay:
	cD = Fn11745(m, b+72, U, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = U
	a1 = cF
ax:
	cG = 103
	*(*uint8)(unsafe.Add(a, uint32(V+a1+15))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = V
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Fn12123(m, b+72, e2)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn12123(m, b+72, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn12125(m, b+72, 9357320, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto az
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = cM + 1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(X) < uint32(cN) {
		Z = X
		a2 = W
		goto aA
	}
	Y = X
aB:
	cO = Fn11745(m, b+72, Y, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = Y
	a2 = cQ
aA:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+a2+15))) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = Z
	goto h
aw:
	U = 1
	goto ay
az:
	Y = 1
	goto aB
D:
	D = aa
	goto E
F:
	e = 0
	f = l0 + 48
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = c0 - 1
	if uint32(e) < uint32(a7) {
		goto aD
	}
	a8 = a7
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ+a8<<4)+12))
	if a9&2 != 0 {
		goto aF
	}
	if uint32(e) < uint32(aa) {
		goto aG
	}
	di = Fn12112(m, b+80, aU, e)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == -1 {
		goto d
	}
	dk = Fn12126(m, b+72, b+80)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dk == 0 {
		goto d
	}
f:
	be = e + 1
	if D != be {
		e = be
		f = f + 16
		goto aC
	}
	goto G
aD:
	a8 = e
	goto aE
aF:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto aH
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = c1 + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(ac) < uint32(c2) {
		ae = ac
		ba = ab
		goto aI
	}
	ad = ac
aJ:
	c3 = Fn11745(m, b+72, ad, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = ad
	ba = c5
aI:
	c6 = 78
	*(*uint8)(unsafe.Add(a, uint32(ae+ba+15))) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = ae
	goto f
aH:
	ad = 1
	goto aJ
aK:
	dn = Fn12126(m, b+72, b+80)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if dn == 0 {
		goto d
	}
	goto f
aG:
	if a9&32 != 0 {
		goto aL
	}
	dg = Fn12126(m, b+72, f)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto f
	}
	goto d
aL:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if bb == 10 {
		goto aM
	}
	af = f
	bd = bb
aN:
	if bd&254 != 6 {
		goto aO
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	db = *(*int32)(unsafe.Add(a, _consts[87]))
	dc = Fn11440(m, E, db, E, 8839208, 12, b+80, 1, af, E)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[79]))
	if de == 0 {
		goto aK
	}
	Fn11805(m, b+80)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto d
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	af = bc + 8
	bd = c8
	goto aN
aO:
	c9 = Fn12126(m, b+72, af)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto f
	}
	goto d
H:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dt&64 != 0 {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = du - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto s
	}
	Fn9443(m, k)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto I
J:
	Fn12115(m, bi, b+60)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto c
o:
	if am != g {
		aw = am
		L = an
		goto U
	}
	bn = an
	goto S
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 4
	g = dB
	goto M
K:
	dz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 3 < uint32(dz-ai) {
		goto aP
	}
	goto L
N:
	bj = 0
	am = bj
	an = bj
	goto o
aQ:
	dG = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 4
	bl = dG
	goto R
P:
	dE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 3 < uint32(dE-al) {
		goto aQ
	}
	goto Q
T:
	dK = Fn12128(m, b+60, b+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		goto p
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if dM != 7 {
		goto aR
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = 1
	bo = 0
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if dN&4 != 0 {
		goto aS
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq+(dR|ao)<<2)))
	if br == -1 {
		ap = bo
		goto k
	}
	bs = br
aT:
	G = bs + bq
	dS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if dS != ao {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if dT != 0 {
		goto t
	}
	aq = G
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dU&4 != 0 {
		goto aU
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+(dY|q)<<2)))
	if bw == -1 {
		ar = q
		goto l
	}
	bx = bw
aV:
	H = bx + bv
	dZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if dZ != q {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if d0 != 0 {
		goto v
	}
	as = H
w:
	at = aq
	bz = as
aW:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e5 = int64(*(*int32)(unsafe.Add(a, uint32(bz))))
	d2 = Fn12130(m, d1, e5)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto aX
	}
	if at == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if I != d {
		goto aY
	}
	bK = d
	bL = bC
aZ:
	ec = *(*int32)(unsafe.Add(a, _consts[89]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	Fn9650(m, bK, bL, ed, at)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
x:
	Fn11805(m, b+80)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto p
aR:
	at = 0
	bz = b + 80
	goto aW
k:
	aq = ap
	goto u
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(ao) < uint32(dO) {
		goto a0
	}
a1:
	aq = 0
	goto u
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = dP + 16
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if dQ != 0 {
		ap = bp
		goto k
	}
	goto a1
a2:
	ap = bo
	goto k
t:
	bt = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bt != -1 {
		bs = bt
		goto aT
	}
	goto a2
l:
	as = ar
	goto w
aU:
	dV = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(q) < uint32(dV) {
		goto a3
	}
a4:
	as = 0
	goto w
a3:
	dW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bu = dW + 0
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if dX != 0 {
		ar = bu
		goto l
	}
	goto a4
a5:
	ar = q
	goto l
v:
	by = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if by != -1 {
		bx = by
		goto aV
	}
	goto a5
aX:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	bB = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6 + bB
	*(*int32)(unsafe.Add(a, uint32(b))) = d5 + bB
	Fn11878(m, 0, 8412019, b)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto x
aY:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if d8&1 != 0 {
		goto a6
	}
	bG = I
a7:
	J = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bH = base.B2i32(J == d)
	if J == d {
		K = bH
		goto m
	}
	if J != 0 {
		bG = J
		goto a7
	}
	K = bH
m:
	bI = K
a8:
	if bI&1 != 0 {
		goto a9
	}
	bJ = 25640016
ba:
	ea = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = ea
	bL = eb
	goto aZ
a6:
	bD = *(*int32)(unsafe.Add(a, uint32(I)+272))
	if bD == 0 {
		goto bb
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+288))
	au = d9
	av = bD - 1
bc:
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	bF = base.B2i32(bE == d)
	if bE == d {
		K = bF
		goto m
	}
	if av != 0 {
		au = au + 4
		av = av - 1
		goto bc
	}
	K = bF
	goto m
bb:
	bI = 0
	goto a8
a9:
	bJ = 25639892
	goto ba
V:
	r = L
	bM = aw
bd:
	ei = *(*int32)(unsafe.Add(a, _consts[79]))
	if ei != 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ej) <= uint32(bN) {
		goto g
	}
	bO = l0 + bN<<4
	bP = bO + 48
	if bP == 0 {
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bO+56))))
	if ek != 10 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	em = m.G0
	s = em - 16
	m.G0 = s
	bQ = r + 8
	en = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = en
	e6 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(s))) = e6
	ax = 0
	eo = *(*int32)(unsafe.Add(a, _consts[90]))
	bR = *(*int32)(unsafe.Add(a, uint32(eo)+32))
	if bR == ax {
		ay = ax
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if bS == 0 {
		ay = ax
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ay = int32(uint32(ep) >> 31)
y:
	eq = Fn9636(m, el, s, ay)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.G0 = s + 16
be:
	bT = bM - 1
	if bT != 0 {
		r = r + 24
		bM = bT
		goto bd
	}
	goto X
g:
	Fn11805(m, r+8)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto be
Y:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ey != 1 {
		goto Z
	}
	goto c
bf:
	eG = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 4
	N = eG
	goto ac
aa:
	eE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 3 < uint32(eE-az) {
		goto bf
	}
	goto ab
ad:
	bX = N
bg:
	u = b + 80
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if eI == 0 {
		goto bh
	}
bi:
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(eK)
	b1 = 0
bj:
	v = b + 80
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if eL == 0 {
		goto bk
	}
bl:
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(eN)
	bY = 0
bm:
	Fn12137(m, b1, bY)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bZ = bX - 1
	if bZ != 0 {
		bX = bZ
		goto bg
	}
	goto ae
bn:
	e7 = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 8
	b1 = e7
	goto bj
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 7 < uint32(eJ-aA) {
		goto bn
	}
	goto bi
bo:
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 4
	bY = eO
	goto bm
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 3 < uint32(eM-aB) {
		goto bo
	}
	goto bl
af:
	eS = *(*int32)(unsafe.Add(a, _consts[79]))
	if eS != 0 {
		goto bp
	}
bq:
	Fn10012(m)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto ag
bp:
	Fn9985(m)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto bq
at:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if eX&64 != 0 {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	b0 = eY - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto z
	}
	Fn9443(m, w)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto au
}
func Fn15426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, i, t, j, k, u, h int32
	var aC, aD, v, d, aE, aF, w, c, aG, aH, x, y, aI, aJ, z, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, l, aU, aV, n, aW, aX, o int64
	var aY, aZ, p, a0, a1, A, a2, a3, q, a4, a5, r, a6, a7, B, C int64
	var D, E, F, G, H, a8, a9, e, I, ba, bb, J, bc, bd, K, L int64
	var be, bf, s, N, bg, bh, O, bi, bj, bk, bl, bm, bn, P, Q, R int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, S, bC int64
	var bD, T, U, V, W, X, Y, Z, aa, bE, f, ab, g, bF, ac, ad int64
	var bG, ae, af, bH, ag, bI, ah, ai, bJ, aj, ak, bK, al, am, an, ao int64
	var bL, ap, aq, ar, bM, bN, bO, bP, bQ, bR, bS, as, bT, at, au, av int64
	var aw, ax, ay, az, aA int64
	aB = m.G0
	b = aB - 256
	m.G0 = b
	i = -64
	Fn15411(m, b-i, l1)
	a = m.M
	t = 192
	j = b + t
	Fn15411(m, j, l1-i)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	v = aC + aD
	d = 72057594037927935
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	w = aE + aF
	c = 56
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v&d + int64(uint64(w)>>(uint(c)%64))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	x = aG + aH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w&d + int64(uint64(x)>>(uint(c)%64))
	y = int64(uint64(v) >> (uint(c) % 64))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	z = y + (aI + aJ)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x&d + int64(uint64(z)>>(uint(c)%64))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	l = aS + aT
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = l
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	n = aU + aV
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = n
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	o = aW + aX
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = o
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	p = aY + aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = p
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	A = a0 + a1
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = A
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	q = a2 + a3
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	r = a4 + a5
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = r
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = r&d + int64(uint64(q)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = p&d + int64(uint64(o)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = o&d + int64(uint64(n)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = n&d + int64(uint64(l)>>(uint(c)%64))
	B = a6 + a7
	C = int64(uint64(B) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = l&d + C
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = B&d + int64(uint64(r)>>(uint(c)%64))
	D = C + A
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = q&d + int64(uint64(D)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = D&d + int64(uint64(p)>>(uint(c)%64))
	E = aQ + aR
	F = aO + aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E&d + int64(uint64(F)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z&d + int64(uint64(E)>>(uint(c)%64))
	G = aM + aN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F&d + int64(uint64(G)>>(uint(c)%64))
	H = aK + aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G&d + int64(uint64(H)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H&d + y
	k = 128
	u = b + k
	h = l0 + t
	Fn15411(m, u, h)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 144115188075855870
	I = a8 - a9 + e
	ba = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = ba - bb + e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I&d + int64(uint64(J)>>(uint(c)%64))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	K = bc - bd + e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J&d + int64(uint64(K)>>(uint(c)%64))
	L = int64(uint64(I) >> (uint(c) % 64))
	be = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	s = 144115188075855868
	N = L + (be - bf) + s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K&d + int64(uint64(N)>>(uint(c)%64))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	O = bg - bh + e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N&d + int64(uint64(O)>>(uint(c)%64))
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = bm - bn + e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O&d + int64(uint64(P)>>(uint(c)%64))
	Q = bl - bk + e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P&d + int64(uint64(Q)>>(uint(c)%64))
	R = bj - bi + e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q&d + int64(uint64(R)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L + R&d
	bo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	br = *(*int64)(unsafe.Add(a, uint32(b)+200))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	by = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	S = bA - bB + e
	bC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	T = bC - bD + e
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = S&d + int64(uint64(T)>>(uint(c)%64))
	U = bz - by + e
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = T&d + int64(uint64(U)>>(uint(c)%64))
	V = int64(uint64(S) >> (uint(c) % 64))
	W = bx - bw + V + s
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = U&d + int64(uint64(W)>>(uint(c)%64))
	X = bv - bu + e
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = W&d + int64(uint64(X)>>(uint(c)%64))
	Y = bt - bs + e
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = X&d + int64(uint64(Y)>>(uint(c)%64))
	Z = br - bq + e
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = Y&d + int64(uint64(Z)>>(uint(c)%64))
	aa = bp - bo + e
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = Z&d + int64(uint64(aa)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = V + aa&d
	Fn15411(m, l0, l1+k)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	f = 1
	ab = bE << (uint(f) % 64)
	g = 72057594037927934
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ac = bF << (uint(f) % 64)
	ad = ab&g + int64(uint64(ac)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = ad
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ae = bG << (uint(f) % 64)
	af = ac&g + int64(uint64(ae)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = af
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ag = bH << (uint(f) % 64)
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ah = bI << (uint(f) % 64)
	ai = ag&g + int64(uint64(ah)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = ai
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = bJ << (uint(f) % 64)
	ak = ah&g + int64(uint64(aj)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = ak
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	al = bK << (uint(f) % 64)
	am = aj&g + int64(uint64(al)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = am
	an = int64(uint64(ab) >> (uint(c) % 64))
	ao = an + al&g
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = ao
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ap = bL<<(uint(f)%64) + an
	aq = ae&g + int64(uint64(ap)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = aq
	ar = ap&d + int64(uint64(ag)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = ar
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+224))
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+232))
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+200))
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+216))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+208))
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+248))
	as = ad - bS + e
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+240))
	at = af - bT + e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as&d + int64(uint64(at)>>(uint(c)%64))
	au = ai - bQ + e
	av = ak - bR + e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au&d + int64(uint64(av)>>(uint(c)%64))
	aw = am - bP + e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av&d + int64(uint64(aw)>>(uint(c)%64))
	ax = ao - bO + e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw&d + int64(uint64(ax)>>(uint(c)%64))
	ay = int64(uint64(as) >> (uint(c) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay + ax&d
	az = aq - bN + e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at&d + int64(uint64(az)>>(uint(c)%64))
	aA = ar - bM + ay + s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az&d + int64(uint64(aA)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA&d + int64(uint64(au)>>(uint(c)%64))
	Fn15409(m, l0, j, u)
	a = m.M
	Fn15409(m, l0+k, h, j)
	a = m.M
	Fn15409(m, l0-i, h, b)
	a = m.M
	if l2 == 0 {
		Fn15409(m, h, b+128, b)
		a = m.M
	} else {
	}
	m.G0 = b + 256
	return
}
func Fn19457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a2, k2, bd, eb, be, ec, k3, k4, k5, k6, ed, k7, k8, bw, k9, la int32
	var lb, bx, lc, by, bz, bA, ld, ee, le, lf, lg, k, a3, bB, ef, eg int32
	var eh, ei, ej, ek, el, em, lh, en, li, aI, lj, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, f, ly, eo, ep, a7, bC, lz int32
	var eq, lA, er, es, lB, c, et, lC, b, bf, eu, bD, ev, bg, a4, lD int32
	var bh, ew, ex, bE, ey, ez, eA, eB, a8, eC, eD, bF, eE, eF, eG, aP int32
	var eH, bi, eI, eJ, eK, eL, bG, eM, eN, bj, eO, eP, bk, eQ, bH, eR int32
	var bl, a5, lE, bm, eS, eT, bI, eU, eV, eW, eX, a9, eY, eZ, bJ, e0 int32
	var e1, e2, aQ, e3, bn, e4, e5, e6, e7, bK, e8, e9, bo, fa, fb, s int32
	var as, g, lF, t, aJ, aF, at, d, au, aK, h, bL, lG, u, e, aG int32
	var av, aw, aL, i, lH, ax, bM, aH, bp, ay, az, aM, j, lI, aA, fc int32
	var lJ, lK, a6, bN, aB, lL, l, v, n, fd, bO, fe, aC, lM, o, w int32
	var p, ff, fg, bP, bQ, lN, lO, fh, fi, x, lP, lQ, r, y, bq, bR int32
	var bS, q, aN, br, bs, fj, fk, lR, bt, fl, bT, fm, lS, fn, bU, fo int32
	var fp, fq, fr, bV, fs, bW, lT, lU, lV, lW, ba, bb, ft, fu, fv, lX int32
	var aE, aO, bc int32
	var lY, lZ, fw, l5, aD, l6, fx, l7, l8, fy, l9, ma, fz, mb, mc, fA int64
	var md, me, fB, mf, mg, fC, mh, mi, fD, mj, mk, fE, ml, mm, fF, mn int64
	var mo, fG, mp, mq, fH, mr, ms, fI, mt, mu, fJ, fK, mv, fL, mw, fM int64
	var fN, mx, bX, bu, bY, bZ, fO, my, mz, mA, mB, mC, mD, b0, bv, b1 int64
	var b2, fP, mE, mF, mG, mH, mI, mJ, mK, aR, b3, mL, mM, b4, mN, mO int64
	var b5, mP, mQ, b6, mR, mS, fQ, mT, mU, b7, mV, mW, b8, mX, mY, z int64
	var A, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, mZ, m0, b9 int64
	var m1, m2, ca, m3, m4, cb, m5, m6, cc, m7, m8, f3, m9, na, cd, nb int64
	var nc, ce, nd, ne, B, C, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, nf, ng, aS, cf, nh, ni, cg, nj, nk, ch, nl, nm, ci, nn int64
	var no, gg, np, nq, cj, nr, ns, ck, nt, nu, D, E, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, cl, gv, cm, gw, cn, gx, co int64
	var gy, gz, gA, cp, gB, cq, gC, F, G, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, nv, nw, aT, cr, nx, ny, cs, nz, nA, ct, nB int64
	var nC, cu, nD, nE, gP, nF, nG, cv, nH, nI, cw, nJ, nK, H, I, gQ int64
	var gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, nL, nM, cx, nN, nO int64
	var cy, nP, nQ, cz, nR, nS, cA, nT, nU, g2, nV, nW, cB, nX, nY, cC int64
	var nZ, n0, J, K, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var n1, n2, aU, cD, n3, n4, cE, n5, n6, cF, n7, n8, cG, n9, oa, hf int64
	var ob, oc, cH, od, oe, cI, of, og, L, N, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, cJ, ht, cK, hu, cL, hv, cM, hw, hx int64
	var hy, cN, hz, cO, hA, O, P, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, oh, oi, oj, ok, ol, om, on, oo, op, oq, aV, cP, or int64
	var os, cQ, ot, ou, cR, ov, ow, cS, ox, oy, hN, oz, oA, cT, oB, oC int64
	var cU, oD, oE, Q, R, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, oF, oG, cV, oH, oI, cW, oJ, oK, cX, oL, oM, cY, oN, oO, h0 int64
	var oP, oQ, cZ, oR, oS, c0, oT, oU, S, T, h1, h2, h3, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, oV, oW, aW, c1, oX, oY, c2, oZ, o0, c3 int64
	var o1, o2, c4, o3, o4, id, o5, o6, c5, o7, o8, c6, o9, pa, U, V int64
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, c7, is, c8 int64
	var it, c9, iu, da, iv, iw, ix, db, iy, dc, iz, W, X, iA, iB, iC int64
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, pb, pc, pd, pe, pf, pg, ph int64
	var pi, pj, pk, aX, dd, pl, pm, de, pn, po, df, pp, pq, dg, pr, ps int64
	var iM, pt, pu, dh, pv, pw, di, px, py, Y, Z, iN, iO, iP, iQ, iR int64
	var iS, iT, iU, iV, iW, iX, iY, pz, pA, dj, pB, pC, dk, pD, pE, dl int64
	var pF, pG, dm, pH, pI, iZ, pJ, pK, dn, pL, pM, do, pN, pO, aa, ab int64
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, pP, pQ, aY, dp int64
	var pR, pS, dq, pT, pU, dr, pV, pW, ds, pX, pY, jc, pZ, p0, dt, p1 int64
	var p2, du, p3, p4, ac, ad, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, dv, jq, dw, jr, dx, js, dy, jt, ju, jv, dz, jw, dA int64
	var jx, ae, af, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, p5 int64
	var p6, dB, p7, p8, dC, p9, qa, dD, qb, qc, dE, qd, qe, jK, qf, qg int64
	var dF, qh, qi, dG, qj, qk, ag, ah, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, jU, jV, jW, ql, qm, aZ, dH, qn, qo, dI, qp, qq, dJ, qr, qs int64
	var dK, qt, qu, jX, qv, qw, dL, qx, qy, dM, qz, qA, ai, aj, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, qB, qC, dN, qD, qE, dO int64
	var qF, qG, dP, qH, qI, dQ, qJ, qK, ka, qL, qM, dR, qN, qO, dS, qP int64
	var qQ, ak, al, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, qR int64
	var qS, a0, dT, qT, qU, dU, qV, qW, dV, qX, qY, dW, qZ, q0, kn, q1 int64
	var q2, dX, q3, q4, dY, q5, q6, am, an, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, kx, ky, kz, q7, q8, dZ, q9, ra, d0, rb, rc, d1, rd, re int64
	var d2, rf, rg, kA, rh, ri, d3, rj, rk, d4, rl, rm, ao, ap, kB, kC int64
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, rn, ro, a1, d5, rp, rq int64
	var d6, rr, rs, d7, rt, ru, d8, rv, rw, kN, rx, ry, d9, rz, rA, ea int64
	var rB, rC, aq, ar, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int64
	var rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, r0, k0, r1, r2, r3, r4, r5, r6, r7 int64
	var r8, k1 int64
	_, _, _, _, _ = ly, lF, lG, lH, lI
	a2 = 0
	k2 = m.G0
	bd = k2 + -64
	m.G0 = bd
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != 114 {
		bc = a2
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	ec = be & 2
	if be&8 != 0 {
		goto j
	}
	if ec == 0 {
		by = be
		bz = l3
		bA = l4
		goto e
	}
	Fn15026(m)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	Fn15027(m, 8984867, 698, 8404852)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	bx = 0
	Fn15028(m, 57, 243, bx, bx)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	bc = bx
d:
	m.G0 = bd - -64
	return bc
e:
	ld = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = eb + 9
	le = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	lf = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	lg = m.G0
	k = lg - 704
	m.G0 = k
	a3 = 0
k:
	bB = a3 + l1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bB+113))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[91]))))
	if uint32(eg) < uint32(ef) {
		aO = a2
		goto b
	}
	if uint32(ef) < uint32(eg) {
		goto f
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bB+112))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[92]))))
	if uint32(ei) < uint32(eh) {
		aO = a2
		goto b
	}
	if uint32(eh) < uint32(ei) {
		goto f
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bB+111))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[93]))))
	if uint32(ek) < uint32(ej) {
		aO = a2
		goto b
	}
	if uint32(ej) < uint32(ek) {
		goto f
	}
	el = a3 - 3
	if el == -57 {
		aO = a2
		goto b
	}
	a3 = el
	goto k
j:
	if ec == 0 {
		goto l
	}
	ed = 64
	if l4 == ed {
		by = be
		bz = l3
		bA = ed
		goto e
	}
	Fn15026(m)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	Fn15027(m, 8984867, 692, 8404852)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	bw = 0
	Fn15028(m, 57, 166, bw, bw)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	bc = bw
	goto d
l:
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k4 = Fn19456(m, k3, l3, l4, bd)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if k4 == 0 {
		bc = a2
		goto d
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	by = k6
	bz = bd
	bA = 64
	goto e
a:
	return 0
b:
	m.G0 = k + 704
	bc = base.B2i32(aO == -1)
	goto d
m:
	em = Fn15431(m, k+448, ee)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if em != -1 {
		aO = em
		goto b
	}
	en = Fn15431(m, k+192, l1)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if en != -1 {
		aO = en
		goto b
	}
	aI = Fn15082(m)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if aI == 0 {
		goto c
	}
	lk = Fn15436(m, ld, aI, int32(uint32(by)>>3)&1, l0+273, le&255, lf)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if lk == 0 {
		goto c
	}
	lm = Fn15090(m, aI, l1, 57)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm == 0 {
		goto c
	}
	lo = Fn15090(m, aI, ee, 57)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if lo == 0 {
		goto c
	}
	lq = Fn15090(m, aI, bz, bA)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	if lq == 0 {
		goto c
	}
	ls = Fn15093(m, aI, k, 114)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls != 0 {
		goto n
	}
c:
	Fn15083(m, aI)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	aO = 0
	goto b
f:
	goto m
n:
	Fn15083(m, aI)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	Fn15424(m, k+128, k, 114)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	Fn15911(m, k, 114)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	f = k + 128
	ly = 23417296
	eo = 0
	lY = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	lZ = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	fw = lY - lZ
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(fw)
	l5 = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aD = 32
	l6 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	fx = l5 + fw>>(uint(aD)%64) - l6
	*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(fx)
	l7 = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	l8 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	fy = l7 + fx>>(uint(aD)%64) - l8
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(fy)
	l9 = int64(*(*uint32)(unsafe.Add(a, _consts[97])))
	ma = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fz = l9 + fy>>(uint(aD)%64) - ma
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(fz)
	mb = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	mc = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	fA = mb + fz>>(uint(aD)%64) - mc
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(fA)
	md = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	me = int64(*(*uint32)(unsafe.Add(a, uint32(f)+20)))
	fB = md + fA>>(uint(aD)%64) - me
	*(*uint32)(unsafe.Add(a, uint32(f)+20)) = uint32(fB)
	mf = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	mg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+24)))
	fC = mf + fB>>(uint(aD)%64) - mg
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(fC)
	mh = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	mi = int64(*(*uint32)(unsafe.Add(a, uint32(f)+28)))
	fD = mh + fC>>(uint(aD)%64) - mi
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(fD)
	mj = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	mk = int64(*(*uint32)(unsafe.Add(a, uint32(f)+32)))
	fE = mj + fD>>(uint(aD)%64) - mk
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(fE)
	ml = int64(*(*uint32)(unsafe.Add(a, _consts[103])))
	mm = int64(*(*uint32)(unsafe.Add(a, uint32(f)+36)))
	fF = ml + fE>>(uint(aD)%64) - mm
	*(*uint32)(unsafe.Add(a, uint32(f)+36)) = uint32(fF)
	mn = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	mo = int64(*(*uint32)(unsafe.Add(a, uint32(f)+40)))
	fG = mn + fF>>(uint(aD)%64) - mo
	*(*uint32)(unsafe.Add(a, uint32(f)+40)) = uint32(fG)
	mp = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	mq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+44)))
	fH = mp + fG>>(uint(aD)%64) - mq
	*(*uint32)(unsafe.Add(a, uint32(f)+44)) = uint32(fH)
	mr = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	ms = int64(*(*uint32)(unsafe.Add(a, uint32(f)+48)))
	fI = mr + fH>>(uint(aD)%64) - ms
	*(*uint32)(unsafe.Add(a, uint32(f)+48)) = uint32(fI)
	mt = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	mu = int64(*(*uint32)(unsafe.Add(a, uint32(f)+52)))
	fJ = mt + fI>>(uint(aD)%64) - mu
	*(*uint32)(unsafe.Add(a, uint32(f)+52)) = uint32(fJ)
	ep = eo + base.I32_wrap_i64(int64(uint64(fJ)>>(uint(aD)%64)))
	a7 = eo
	fK = 0
o:
	bC = f + a7
	lz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[108])))
	mv = int64(*(*uint32)(unsafe.Add(a, uint32(bC))))
	fL = base.I64_extend_i32_u(lz&ep) + (fK + mv)
	*(*uint32)(unsafe.Add(a, uint32(bC))) = uint32(fL)
	eq = bC + 4
	lA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[109])))
	mw = int64(*(*uint32)(unsafe.Add(a, uint32(eq))))
	fM = 32
	fN = base.I64_extend_i32_u(lA&ep) + (mw + int64(uint64(fL)>>(uint(fM)%64)))
	*(*uint32)(unsafe.Add(a, uint32(eq))) = uint32(fN)
	er = a7 + 8
	if er != 56 {
		a7 = er
		fK = int64(uint64(fN) >> (uint(fM) % 64))
		goto o
	}
	es = 57
	Fn15424(m, k, l1+es, es)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	c = k + 448
	et = k + 128
	lC = m.G0
	b = lC - 4160
	m.G0 = b
	bf = b + 2048
	mx = int64(*(*uint16)(unsafe.Add(a, uint32(k))))
	eu = 1
	bD = base.I32_div_u_s(int32(446), int32(6))
	*(*int64)(unsafe.Add(a, uint32(bf+bD<<3)+16)) = 4294967295
	ev = 64
	bX = mx
	bg = bD + eu
	a4 = eu
p:
	if uint32(a4) <= 27 {
		goto q
	}
	bu = bX
r:
	if bu&65535 != 0 {
		goto s
	}
	fO = bu
	a8 = bg
t:
	eC = a4 + 1
	if eC != 30 {
		bX = int64(uint64(fO) >> 16)
		bg = a8
		a4 = eC
		goto p
	}
	eD = bD - a8
	bF = eD + 2
	if bF == 0 {
		goto g
	}
	eE = 3
	eF = bF & eE
	eG = 0
	if uint32(eE) <= uint32(eD+1) {
		goto u
	}
	eM = eG
v:
	eN = 3
	bj = bf + eM<<(uint(eN)%32)
	eO = eF
w:
	mC = *(*int64)(unsafe.Add(a, uint32(bj+(a8<<(uint(eN)%32)+8))))
	*(*int64)(unsafe.Add(a, uint32(bj))) = mC
	eP = eO - 1
	if eP != 0 {
		bj = bj + 8
		eO = eP
		goto w
	}
g:
	bk = b + 2672
	mD = int64(*(*uint16)(unsafe.Add(a, uint32(et))))
	eQ = 1
	bH = base.I32_div_u_s(int32(446), int32(4))
	*(*int64)(unsafe.Add(a, uint32(bk+bH<<3)+16)) = 4294967295
	eR = 16
	b0 = mD
	bl = bH + eQ
	a5 = eQ
x:
	if uint32(a5) <= 27 {
		goto y
	}
	bv = b0
z:
	if bv&65535 != 0 {
		goto A
	}
	fP = bv
	a9 = bl
B:
	eY = a5 + 1
	if eY != 30 {
		b0 = int64(uint64(fP) >> 16)
		bl = a9
		a5 = eY
		goto x
	}
	eZ = bH - a9
	bJ = eZ + 2
	if bJ == 0 {
		goto h
	}
	e0 = 3
	e1 = bJ & e0
	e2 = 0
	if uint32(e0) <= uint32(eZ+1) {
		goto C
	}
	e8 = e2
D:
	e9 = 3
	bo = bk + e8<<(uint(e9)%32)
	fa = e1
E:
	mI = *(*int64)(unsafe.Add(a, uint32(bo+(a9<<(uint(e9)%32)+8))))
	*(*int64)(unsafe.Add(a, uint32(bo))) = mI
	fb = fa - 1
	if fb != 0 {
		bo = bo + 8
		fa = fb
		goto E
	}
h:
	s = c - -64
	mJ = *(*int64)(unsafe.Add(a, uint32(s)))
	mK = *(*int64)(unsafe.Add(a, uint32(c)))
	aR = 144115188075855870
	b3 = mJ - mK + aR
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	mL = *(*int64)(unsafe.Add(a, uint32(s)+8))
	mM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	b4 = mL - mM + aR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	mN = *(*int64)(unsafe.Add(a, uint32(s)+16))
	mO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	b5 = mN - mO + aR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	mP = *(*int64)(unsafe.Add(a, uint32(s)+24))
	mQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b6 = mP - mQ + aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	mR = *(*int64)(unsafe.Add(a, uint32(s)+32))
	mS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	fQ = mR - mS + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fQ
	mT = *(*int64)(unsafe.Add(a, uint32(s)+40))
	mU = *(*int64)(unsafe.Add(a, uint32(c)+40))
	b7 = mT - mU + aR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	mV = *(*int64)(unsafe.Add(a, uint32(s)+48))
	mW = *(*int64)(unsafe.Add(a, uint32(c)+48))
	b8 = mV - mW + aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	mX = *(*int64)(unsafe.Add(a, uint32(c)+56))
	mY = *(*int64)(unsafe.Add(a, uint32(s)+56))
	z = 72057594037927935
	A = 56
	fR = b5&z + int64(uint64(b4)>>(uint(A)%64))
	fS = b6&z + int64(uint64(b5)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(fR)>>(uint(A)%64)) + fS&z
	fT = b4&z + int64(uint64(b3)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fR&z + int64(uint64(fT)>>(uint(A)%64))
	fU = b8&z + int64(uint64(b7)>>(uint(A)%64))
	fV = mY - mX + aR
	fW = int64(uint64(b8)>>(uint(A)%64)) + fV&z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(fU)>>(uint(A)%64)) + fW&z
	fX = int64(uint64(fV) >> (uint(A) % 64))
	fY = b3&z + fX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fT&z + int64(uint64(fY)>>(uint(A)%64))
	fZ = int64(uint64(fW) >> (uint(A) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ + fY&z
	f0 = fX + fQ
	f1 = b7&z + int64(uint64(f0)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fU&z + int64(uint64(f1)>>(uint(A)%64))
	f2 = f0&z + int64(uint64(b6)>>(uint(A)%64)) + fZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f1&z + int64(uint64(f2)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2&z + int64(uint64(fS)>>(uint(A)%64))
	as = b - -64
	mZ = *(*int64)(unsafe.Add(a, uint32(s)))
	m0 = *(*int64)(unsafe.Add(a, uint32(c)))
	b9 = mZ + m0
	*(*int64)(unsafe.Add(a, uint32(as))) = b9
	m1 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ca = m1 + m2
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = ca
	m3 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	m4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cb = m3 + m4
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = cb
	m5 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	m6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cc = m5 + m6
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = cc
	m7 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	f3 = m7 + m8
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = f3
	m9 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	na = *(*int64)(unsafe.Add(a, uint32(c)+40))
	cd = m9 + na
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = cd
	nb = *(*int64)(unsafe.Add(a, uint32(s)+48))
	nc = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ce = nb + nc
	*(*int64)(unsafe.Add(a, uint32(as)+48)) = ce
	nd = *(*int64)(unsafe.Add(a, uint32(s)+56))
	ne = *(*int64)(unsafe.Add(a, uint32(c)+56))
	B = 72057594037927935
	C = 56
	f4 = cb&B + int64(uint64(ca)>>(uint(C)%64))
	f5 = cc&B + int64(uint64(cb)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = int64(uint64(f4)>>(uint(C)%64)) + f5&B
	f6 = ca&B + int64(uint64(b9)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = f4&B + int64(uint64(f6)>>(uint(C)%64))
	f7 = ce&B + int64(uint64(cd)>>(uint(C)%64))
	f8 = nd + ne
	f9 = int64(uint64(ce)>>(uint(C)%64)) + f8&B
	*(*int64)(unsafe.Add(a, uint32(as)+56)) = int64(uint64(f7)>>(uint(C)%64)) + f9&B
	ga = int64(uint64(f8) >> (uint(C) % 64))
	gb = b9&B + ga
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = f6&B + int64(uint64(gb)>>(uint(C)%64))
	gc = int64(uint64(f9) >> (uint(C) % 64))
	*(*int64)(unsafe.Add(a, uint32(as))) = gc + gb&B
	gd = ga + f3
	ge = cd&B + int64(uint64(gd)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(as)+48)) = f7&B + int64(uint64(ge)>>(uint(C)%64))
	gf = gd&B + int64(uint64(cc)>>(uint(C)%64)) + gc
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = ge&B + int64(uint64(gf)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = gf&B + int64(uint64(f5)>>(uint(C)%64))
	g = b + 128
	Fn15410(m, g, k+640, 78164)
	a = m.M
	lF = 23439248
	nf = *(*int64)(unsafe.Add(a, _consts[110]))
	ng = *(*int64)(unsafe.Add(a, uint32(g)))
	aS = 144115188075855870
	cf = nf - ng + aS
	*(*int64)(unsafe.Add(a, uint32(g))) = cf
	nh = *(*int64)(unsafe.Add(a, _consts[111]))
	ni = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cg = nh - ni + aS
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cg
	nj = *(*int64)(unsafe.Add(a, _consts[112]))
	nk = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ch = nj - nk + aS
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ch
	nl = *(*int64)(unsafe.Add(a, _consts[113]))
	nm = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ci = nl - nm + aS
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ci
	nn = *(*int64)(unsafe.Add(a, _consts[114]))
	no = *(*int64)(unsafe.Add(a, uint32(g)+32))
	gg = nn - no + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = gg
	np = *(*int64)(unsafe.Add(a, _consts[115]))
	nq = *(*int64)(unsafe.Add(a, uint32(g)+40))
	cj = np - nq + aS
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cj
	nr = *(*int64)(unsafe.Add(a, _consts[116]))
	ns = *(*int64)(unsafe.Add(a, uint32(g)+48))
	ck = nr - ns + aS
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ck
	nt = *(*int64)(unsafe.Add(a, uint32(g)+56))
	nu = *(*int64)(unsafe.Add(a, _consts[117]))
	D = 72057594037927935
	E = 56
	gh = ch&D + int64(uint64(cg)>>(uint(E)%64))
	gi = ci&D + int64(uint64(ch)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = int64(uint64(gh)>>(uint(E)%64)) + gi&D
	gj = cg&D + int64(uint64(cf)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gh&D + int64(uint64(gj)>>(uint(E)%64))
	gk = ck&D + int64(uint64(cj)>>(uint(E)%64))
	gl = nu - nt + aS
	gm = int64(uint64(ck)>>(uint(E)%64)) + gl&D
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = int64(uint64(gk)>>(uint(E)%64)) + gm&D
	gn = int64(uint64(gl) >> (uint(E) % 64))
	gp = cf&D + gn
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gj&D + int64(uint64(gp)>>(uint(E)%64))
	gq = int64(uint64(gm) >> (uint(E) % 64))
	*(*int64)(unsafe.Add(a, uint32(g))) = gq + gp&D
	gr = gn + gg
	gs = cj&D + int64(uint64(gr)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = gk&D + int64(uint64(gs)>>(uint(E)%64))
	gt = gr&D + int64(uint64(ci)>>(uint(E)%64)) + gq
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = gs&D + int64(uint64(gt)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = gt&D + int64(uint64(gi)>>(uint(E)%64))
	t = b + 192
	aJ = k + 576
	gu = *(*int64)(unsafe.Add(a, uint32(aJ)))
	cl = gu + gu
	*(*int64)(unsafe.Add(a, uint32(t))) = cl
	gv = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	cm = gv + gv
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cm
	gw = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	cn = gw + gw
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cn
	gx = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	co = gx + gx
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = co
	gy = *(*int64)(unsafe.Add(a, uint32(aJ)+32))
	gz = gy + gy
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(aJ)+40))
	cp = gA + gA
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = cp
	gB = *(*int64)(unsafe.Add(a, uint32(aJ)+48))
	cq = gB + gB
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = cq
	gC = *(*int64)(unsafe.Add(a, uint32(aJ)+56))
	F = 72057594037927935
	G = 56
	gD = cn&F + int64(uint64(cm)>>(uint(G)%64))
	gE = co&F + int64(uint64(cn)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = int64(uint64(gD)>>(uint(G)%64)) + gE&F
	gF = cm&F + int64(uint64(cl)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gD&F + int64(uint64(gF)>>(uint(G)%64))
	gG = cq&F + int64(uint64(cp)>>(uint(G)%64))
	gH = gC + gC
	gI = int64(uint64(cq)>>(uint(G)%64)) + gH&F
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = int64(uint64(gG)>>(uint(G)%64)) + gI&F
	gJ = int64(uint64(gH) >> (uint(G) % 64))
	gK = cl&F + gJ
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gF&F + int64(uint64(gK)>>(uint(G)%64))
	gL = int64(uint64(gI) >> (uint(G) % 64))
	*(*int64)(unsafe.Add(a, uint32(t))) = gL + gK&F
	gM = gJ + gz
	gN = cp&F + int64(uint64(gM)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = gG&F + int64(uint64(gN)>>(uint(G)%64))
	gO = gM&F + int64(uint64(co)>>(uint(G)%64)) + gL
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = gN&F + int64(uint64(gO)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = gO&F + int64(uint64(gE)>>(uint(G)%64))
	aF = b + 3840
	Fn15426(m, aF, c, 0)
	a = m.M
	at = b + 3584
	d = b + 3904
	nv = *(*int64)(unsafe.Add(a, uint32(d)))
	nw = *(*int64)(unsafe.Add(a, uint32(aF)))
	aT = 144115188075855870
	cr = nv - nw + aT
	*(*int64)(unsafe.Add(a, uint32(at))) = cr
	nx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ny = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	cs = nx - ny + aT
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = cs
	nz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nA = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	ct = nz - nA + aT
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = ct
	nB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	nC = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	cu = nB - nC + aT
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = cu
	nD = *(*int64)(unsafe.Add(a, uint32(d)+32))
	nE = *(*int64)(unsafe.Add(a, uint32(aF)+32))
	gP = nD - nE + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = gP
	nF = *(*int64)(unsafe.Add(a, uint32(d)+40))
	nG = *(*int64)(unsafe.Add(a, uint32(aF)+40))
	cv = nF - nG + aT
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = cv
	nH = *(*int64)(unsafe.Add(a, uint32(d)+48))
	nI = *(*int64)(unsafe.Add(a, uint32(aF)+48))
	cw = nH - nI + aT
	*(*int64)(unsafe.Add(a, uint32(at)+48)) = cw
	nJ = *(*int64)(unsafe.Add(a, uint32(aF)+56))
	nK = *(*int64)(unsafe.Add(a, uint32(d)+56))
	H = 72057594037927935
	I = 56
	gQ = ct&H + int64(uint64(cs)>>(uint(I)%64))
	gR = cu&H + int64(uint64(ct)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = int64(uint64(gQ)>>(uint(I)%64)) + gR&H
	gS = cs&H + int64(uint64(cr)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = gQ&H + int64(uint64(gS)>>(uint(I)%64))
	gT = cw&H + int64(uint64(cv)>>(uint(I)%64))
	gU = nK - nJ + aT
	gV = int64(uint64(cw)>>(uint(I)%64)) + gU&H
	*(*int64)(unsafe.Add(a, uint32(at)+56)) = int64(uint64(gT)>>(uint(I)%64)) + gV&H
	gW = int64(uint64(gU) >> (uint(I) % 64))
	gX = cr&H + gW
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = gS&H + int64(uint64(gX)>>(uint(I)%64))
	gY = int64(uint64(gV) >> (uint(I) % 64))
	*(*int64)(unsafe.Add(a, uint32(at))) = gY + gX&H
	gZ = gW + gP
	g0 = cv&H + int64(uint64(gZ)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(at)+48)) = gT&H + int64(uint64(g0)>>(uint(I)%64))
	g1 = gZ&H + int64(uint64(cu)>>(uint(I)%64)) + gY
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = g0&H + int64(uint64(g1)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = g1&H + int64(uint64(gR)>>(uint(I)%64))
	au = b + 3648
	aK = b + 3840
	nL = *(*int64)(unsafe.Add(a, uint32(d)))
	nM = *(*int64)(unsafe.Add(a, uint32(aK)))
	cx = nL + nM
	*(*int64)(unsafe.Add(a, uint32(au))) = cx
	nN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	nO = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	cy = nN + nO
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cy
	nP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nQ = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	cz = nP + nQ
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = cz
	nR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	nS = *(*int64)(unsafe.Add(a, uint32(aK)+24))
	cA = nR + nS
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = cA
	nT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	nU = *(*int64)(unsafe.Add(a, uint32(aK)+32))
	g2 = nT + nU
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = g2
	nV = *(*int64)(unsafe.Add(a, uint32(d)+40))
	nW = *(*int64)(unsafe.Add(a, uint32(aK)+40))
	cB = nV + nW
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = cB
	nX = *(*int64)(unsafe.Add(a, uint32(d)+48))
	nY = *(*int64)(unsafe.Add(a, uint32(aK)+48))
	cC = nX + nY
	*(*int64)(unsafe.Add(a, uint32(au)+48)) = cC
	nZ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	n0 = *(*int64)(unsafe.Add(a, uint32(aK)+56))
	J = 72057594037927935
	K = 56
	g3 = cz&J + int64(uint64(cy)>>(uint(K)%64))
	g4 = cA&J + int64(uint64(cz)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = int64(uint64(g3)>>(uint(K)%64)) + g4&J
	g5 = cy&J + int64(uint64(cx)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = g3&J + int64(uint64(g5)>>(uint(K)%64))
	g6 = cC&J + int64(uint64(cB)>>(uint(K)%64))
	g7 = nZ + n0
	g8 = int64(uint64(cC)>>(uint(K)%64)) + g7&J
	*(*int64)(unsafe.Add(a, uint32(au)+56)) = int64(uint64(g6)>>(uint(K)%64)) + g8&J
	g9 = int64(uint64(g7) >> (uint(K) % 64))
	ha = cx&J + g9
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = g5&J + int64(uint64(ha)>>(uint(K)%64))
	hb = int64(uint64(g8) >> (uint(K) % 64))
	*(*int64)(unsafe.Add(a, uint32(au))) = hb + ha&J
	hc = g9 + g2
	hd = cB&J + int64(uint64(hc)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(au)+48)) = g6&J + int64(uint64(hd)>>(uint(K)%64))
	he = hc&J + int64(uint64(cA)>>(uint(K)%64)) + hb
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = hd&J + int64(uint64(he)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = he&J + int64(uint64(g4)>>(uint(K)%64))
	h = b + 3712
	bL = b + 4032
	Fn15410(m, h, bL, 78164)
	a = m.M
	lG = 23439248
	n1 = *(*int64)(unsafe.Add(a, _consts[110]))
	n2 = *(*int64)(unsafe.Add(a, uint32(h)))
	aU = 144115188075855870
	cD = n1 - n2 + aU
	*(*int64)(unsafe.Add(a, uint32(h))) = cD
	n3 = *(*int64)(unsafe.Add(a, _consts[111]))
	n4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cE = n3 - n4 + aU
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cE
	n5 = *(*int64)(unsafe.Add(a, _consts[112]))
	n6 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	cF = n5 - n6 + aU
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cF
	n7 = *(*int64)(unsafe.Add(a, _consts[113]))
	n8 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	cG = n7 - n8 + aU
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cG
	n9 = *(*int64)(unsafe.Add(a, _consts[114]))
	oa = *(*int64)(unsafe.Add(a, uint32(h)+32))
	hf = n9 - oa + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hf
	ob = *(*int64)(unsafe.Add(a, _consts[115]))
	oc = *(*int64)(unsafe.Add(a, uint32(h)+40))
	cH = ob - oc + aU
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cH
	od = *(*int64)(unsafe.Add(a, _consts[116]))
	oe = *(*int64)(unsafe.Add(a, uint32(h)+48))
	cI = od - oe + aU
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cI
	of = *(*int64)(unsafe.Add(a, uint32(h)+56))
	og = *(*int64)(unsafe.Add(a, _consts[117]))
	L = 72057594037927935
	N = 56
	hg = cF&L + int64(uint64(cE)>>(uint(N)%64))
	hh = cG&L + int64(uint64(cF)>>(uint(N)%64))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = int64(uint64(hg)>>(uint(N)%64)) + hh&L
	hi = cE&L + int64(uint64(cD)>>(uint(N)%64))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hg&L + int64(uint64(hi)>>(uint(N)%64))
	hj = cI&L + int64(uint64(cH)>>(uint(N)%64))
	hk = og - of + aU
	hl = int64(uint64(cI)>>(uint(N)%64)) + hk&L
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = int64(uint64(hj)>>(uint(N)%64)) + hl&L
	hm = int64(uint64(hk) >> (uint(N) % 64))
	hn = cD&L + hm
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hi&L + int64(uint64(hn)>>(uint(N)%64))
	ho = int64(uint64(hl) >> (uint(N) % 64))
	*(*int64)(unsafe.Add(a, uint32(h))) = ho + hn&L
	hp = hm + hf
	hq = cH&L + int64(uint64(hp)>>(uint(N)%64))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = hj&L + int64(uint64(hq)>>(uint(N)%64))
	hr = hp&L + int64(uint64(cG)>>(uint(N)%64)) + ho
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = hq&L + int64(uint64(hr)>>(uint(N)%64))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hr&L + int64(uint64(hh)>>(uint(N)%64))
	u = b + 3776
	e = b + 3968
	hs = *(*int64)(unsafe.Add(a, uint32(e)))
	cJ = hs + hs
	*(*int64)(unsafe.Add(a, uint32(u))) = cJ
	ht = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cK = ht + ht
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cK
	hu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cL = hu + hu
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cL
	hv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	cM = hv + hv
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cM
	hw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	hx = hw + hw
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(e)+40))
	cN = hy + hy
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = cN
	hz = *(*int64)(unsafe.Add(a, uint32(e)+48))
	cO = hz + hz
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = cO
	hA = *(*int64)(unsafe.Add(a, uint32(e)+56))
	O = 72057594037927935
	P = 56
	hB = cL&O + int64(uint64(cK)>>(uint(P)%64))
	hC = cM&O + int64(uint64(cL)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = int64(uint64(hB)>>(uint(P)%64)) + hC&O
	hD = cK&O + int64(uint64(cJ)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hB&O + int64(uint64(hD)>>(uint(P)%64))
	hE = cO&O + int64(uint64(cN)>>(uint(P)%64))
	hF = hA + hA
	hG = int64(uint64(cO)>>(uint(P)%64)) + hF&O
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = int64(uint64(hE)>>(uint(P)%64)) + hG&O
	hH = int64(uint64(hF) >> (uint(P) % 64))
	hI = cJ&O + hH
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hD&O + int64(uint64(hI)>>(uint(P)%64))
	hJ = int64(uint64(hG) >> (uint(P) % 64))
	*(*int64)(unsafe.Add(a, uint32(u))) = hJ + hI&O
	hK = hH + hx
	hL = cN&O + int64(uint64(hK)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = hE&O + int64(uint64(hL)>>(uint(P)%64))
	hM = hK&O + int64(uint64(cM)>>(uint(P)%64)) + hJ
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = hL&O + int64(uint64(hM)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = hM&O + int64(uint64(hC)>>(uint(P)%64))
	Fn15409(m, b+4096, e, t)
	a = m.M
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = oo
	aG = b + 3840
	Fn15428(m, aG, b, 0)
	a = m.M
	av = b + 256
	op = *(*int64)(unsafe.Add(a, uint32(d)))
	oq = *(*int64)(unsafe.Add(a, uint32(aG)))
	aV = 144115188075855870
	cP = op - oq + aV
	*(*int64)(unsafe.Add(a, uint32(av))) = cP
	or = *(*int64)(unsafe.Add(a, uint32(d)+8))
	os = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	cQ = or - os + aV
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = cQ
	ot = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ou = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	cR = ot - ou + aV
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = cR
	ov = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ow = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	cS = ov - ow + aV
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = cS
	ox = *(*int64)(unsafe.Add(a, uint32(d)+32))
	oy = *(*int64)(unsafe.Add(a, uint32(aG)+32))
	hN = ox - oy + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = hN
	oz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	oA = *(*int64)(unsafe.Add(a, uint32(aG)+40))
	cT = oz - oA + aV
	*(*int64)(unsafe.Add(a, uint32(av)+40)) = cT
	oB = *(*int64)(unsafe.Add(a, uint32(d)+48))
	oC = *(*int64)(unsafe.Add(a, uint32(aG)+48))
	cU = oB - oC + aV
	*(*int64)(unsafe.Add(a, uint32(av)+48)) = cU
	oD = *(*int64)(unsafe.Add(a, uint32(aG)+56))
	oE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	Q = 72057594037927935
	R = 56
	hO = cR&Q + int64(uint64(cQ)>>(uint(R)%64))
	hP = cS&Q + int64(uint64(cR)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = int64(uint64(hO)>>(uint(R)%64)) + hP&Q
	hQ = cQ&Q + int64(uint64(cP)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = hO&Q + int64(uint64(hQ)>>(uint(R)%64))
	hR = cU&Q + int64(uint64(cT)>>(uint(R)%64))
	hS = oE - oD + aV
	hT = int64(uint64(cU)>>(uint(R)%64)) + hS&Q
	*(*int64)(unsafe.Add(a, uint32(av)+56)) = int64(uint64(hR)>>(uint(R)%64)) + hT&Q
	hU = int64(uint64(hS) >> (uint(R) % 64))
	hV = cP&Q + hU
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = hQ&Q + int64(uint64(hV)>>(uint(R)%64))
	hW = int64(uint64(hT) >> (uint(R) % 64))
	*(*int64)(unsafe.Add(a, uint32(av))) = hW + hV&Q
	hX = hU + hN
	hY = cT&Q + int64(uint64(hX)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(av)+48)) = hR&Q + int64(uint64(hY)>>(uint(R)%64))
	hZ = hX&Q + int64(uint64(cS)>>(uint(R)%64)) + hW
	*(*int64)(unsafe.Add(a, uint32(av)+40)) = hY&Q + int64(uint64(hZ)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = hZ&Q + int64(uint64(hP)>>(uint(R)%64))
	aw = b + 320
	aL = b + 3840
	oF = *(*int64)(unsafe.Add(a, uint32(d)))
	oG = *(*int64)(unsafe.Add(a, uint32(aL)))
	cV = oF + oG
	*(*int64)(unsafe.Add(a, uint32(aw))) = cV
	oH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	oI = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	cW = oH + oI
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = cW
	oJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	oK = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	cX = oJ + oK
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = cX
	oL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	oM = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	cY = oL + oM
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = cY
	oN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	oO = *(*int64)(unsafe.Add(a, uint32(aL)+32))
	h0 = oN + oO
	*(*int64)(unsafe.Add(a, uint32(aw)+32)) = h0
	oP = *(*int64)(unsafe.Add(a, uint32(d)+40))
	oQ = *(*int64)(unsafe.Add(a, uint32(aL)+40))
	cZ = oP + oQ
	*(*int64)(unsafe.Add(a, uint32(aw)+40)) = cZ
	oR = *(*int64)(unsafe.Add(a, uint32(d)+48))
	oS = *(*int64)(unsafe.Add(a, uint32(aL)+48))
	c0 = oR + oS
	*(*int64)(unsafe.Add(a, uint32(aw)+48)) = c0
	oT = *(*int64)(unsafe.Add(a, uint32(d)+56))
	oU = *(*int64)(unsafe.Add(a, uint32(aL)+56))
	S = 72057594037927935
	T = 56
	h1 = cX&S + int64(uint64(cW)>>(uint(T)%64))
	h2 = cY&S + int64(uint64(cX)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = int64(uint64(h1)>>(uint(T)%64)) + h2&S
	h3 = cW&S + int64(uint64(cV)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = h1&S + int64(uint64(h3)>>(uint(T)%64))
	h4 = c0&S + int64(uint64(cZ)>>(uint(T)%64))
	h5 = oT + oU
	h6 = int64(uint64(c0)>>(uint(T)%64)) + h5&S
	*(*int64)(unsafe.Add(a, uint32(aw)+56)) = int64(uint64(h4)>>(uint(T)%64)) + h6&S
	h7 = int64(uint64(h5) >> (uint(T) % 64))
	h8 = cV&S + h7
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = h3&S + int64(uint64(h8)>>(uint(T)%64))
	h9 = int64(uint64(h6) >> (uint(T) % 64))
	*(*int64)(unsafe.Add(a, uint32(aw))) = h9 + h8&S
	ia = h7 + h0
	ib = cZ&S + int64(uint64(ia)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(aw)+48)) = h4&S + int64(uint64(ib)>>(uint(T)%64))
	ic = ia&S + int64(uint64(cY)>>(uint(T)%64)) + h9
	*(*int64)(unsafe.Add(a, uint32(aw)+40)) = ib&S + int64(uint64(ic)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(aw)+32)) = ic&S + int64(uint64(h2)>>(uint(T)%64))
	i = b + 384
	Fn15410(m, i, bL, 78164)
	a = m.M
	lH = 23439248
	oV = *(*int64)(unsafe.Add(a, _consts[110]))
	oW = *(*int64)(unsafe.Add(a, uint32(i)))
	aW = 144115188075855870
	c1 = oV - oW + aW
	*(*int64)(unsafe.Add(a, uint32(i))) = c1
	oX = *(*int64)(unsafe.Add(a, _consts[111]))
	oY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	c2 = oX - oY + aW
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c2
	oZ = *(*int64)(unsafe.Add(a, _consts[112]))
	o0 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	c3 = oZ - o0 + aW
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = c3
	o1 = *(*int64)(unsafe.Add(a, _consts[113]))
	o2 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	c4 = o1 - o2 + aW
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = c4
	o3 = *(*int64)(unsafe.Add(a, _consts[114]))
	o4 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	id = o3 - o4 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = id
	o5 = *(*int64)(unsafe.Add(a, _consts[115]))
	o6 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	c5 = o5 - o6 + aW
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = c5
	o7 = *(*int64)(unsafe.Add(a, _consts[116]))
	o8 = *(*int64)(unsafe.Add(a, uint32(i)+48))
	c6 = o7 - o8 + aW
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = c6
	o9 = *(*int64)(unsafe.Add(a, uint32(i)+56))
	pa = *(*int64)(unsafe.Add(a, _consts[117]))
	U = 72057594037927935
	V = 56
	ie = c3&U + int64(uint64(c2)>>(uint(V)%64))
	ig = c4&U + int64(uint64(c3)>>(uint(V)%64))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = int64(uint64(ie)>>(uint(V)%64)) + ig&U
	ih = c2&U + int64(uint64(c1)>>(uint(V)%64))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ie&U + int64(uint64(ih)>>(uint(V)%64))
	ii = c6&U + int64(uint64(c5)>>(uint(V)%64))
	ij = pa - o9 + aW
	ik = int64(uint64(c6)>>(uint(V)%64)) + ij&U
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = int64(uint64(ii)>>(uint(V)%64)) + ik&U
	il = int64(uint64(ij) >> (uint(V) % 64))
	im = c1&U + il
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ih&U + int64(uint64(im)>>(uint(V)%64))
	in = int64(uint64(ik) >> (uint(V) % 64))
	*(*int64)(unsafe.Add(a, uint32(i))) = in + im&U
	io = il + id
	ip = c5&U + int64(uint64(io)>>(uint(V)%64))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ii&U + int64(uint64(ip)>>(uint(V)%64))
	iq = io&U + int64(uint64(c4)>>(uint(V)%64)) + in
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ip&U + int64(uint64(iq)>>(uint(V)%64))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = iq&U + int64(uint64(ig)>>(uint(V)%64))
	ax = b + 448
	ir = *(*int64)(unsafe.Add(a, uint32(e)))
	c7 = ir + ir
	*(*int64)(unsafe.Add(a, uint32(ax))) = c7
	is = *(*int64)(unsafe.Add(a, uint32(e)+8))
	c8 = is + is
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = c8
	it = *(*int64)(unsafe.Add(a, uint32(e)+16))
	c9 = it + it
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = c9
	iu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	da = iu + iu
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = da
	iv = *(*int64)(unsafe.Add(a, uint32(e)+32))
	iw = iv + iv
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(e)+40))
	db = ix + ix
	*(*int64)(unsafe.Add(a, uint32(ax)+40)) = db
	iy = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dc = iy + iy
	*(*int64)(unsafe.Add(a, uint32(ax)+48)) = dc
	iz = *(*int64)(unsafe.Add(a, uint32(e)+56))
	W = 72057594037927935
	X = 56
	iA = c9&W + int64(uint64(c8)>>(uint(X)%64))
	iB = da&W + int64(uint64(c9)>>(uint(X)%64))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = int64(uint64(iA)>>(uint(X)%64)) + iB&W
	iC = c8&W + int64(uint64(c7)>>(uint(X)%64))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = iA&W + int64(uint64(iC)>>(uint(X)%64))
	iD = dc&W + int64(uint64(db)>>(uint(X)%64))
	iE = iz + iz
	iF = int64(uint64(dc)>>(uint(X)%64)) + iE&W
	*(*int64)(unsafe.Add(a, uint32(ax)+56)) = int64(uint64(iD)>>(uint(X)%64)) + iF&W
	iG = int64(uint64(iE) >> (uint(X) % 64))
	iH = c7&W + iG
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = iC&W + int64(uint64(iH)>>(uint(X)%64))
	iI = int64(uint64(iF) >> (uint(X) % 64))
	*(*int64)(unsafe.Add(a, uint32(ax))) = iI + iH&W
	iJ = iG + iw
	iK = db&W + int64(uint64(iJ)>>(uint(X)%64))
	*(*int64)(unsafe.Add(a, uint32(ax)+48)) = iD&W + int64(uint64(iK)>>(uint(X)%64))
	iL = iJ&W + int64(uint64(da)>>(uint(X)%64)) + iI
	*(*int64)(unsafe.Add(a, uint32(ax)+40)) = iK&W + int64(uint64(iL)>>(uint(X)%64))
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = iL&W + int64(uint64(iB)>>(uint(X)%64))
	bM = -1536
F:
	Fn15409(m, b+4096, e, u)
	a = m.M
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(e))) = pi
	aH = b + 3840
	Fn15428(m, aH, b+3584, 0)
	a = m.M
	bp = b + bM
	ay = bp + 2048
	pj = *(*int64)(unsafe.Add(a, uint32(d)))
	pk = *(*int64)(unsafe.Add(a, uint32(aH)))
	aX = 144115188075855870
	dd = pj - pk + aX
	*(*int64)(unsafe.Add(a, uint32(ay))) = dd
	pl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	pm = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	de = pl - pm + aX
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = de
	pn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	po = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	df = pn - po + aX
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = df
	pp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	pq = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	dg = pp - pq + aX
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = dg
	pr = *(*int64)(unsafe.Add(a, uint32(d)+32))
	ps = *(*int64)(unsafe.Add(a, uint32(aH)+32))
	iM = pr - ps + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = iM
	pt = *(*int64)(unsafe.Add(a, uint32(d)+40))
	pu = *(*int64)(unsafe.Add(a, uint32(aH)+40))
	dh = pt - pu + aX
	*(*int64)(unsafe.Add(a, uint32(ay)+40)) = dh
	pv = *(*int64)(unsafe.Add(a, uint32(d)+48))
	pw = *(*int64)(unsafe.Add(a, uint32(aH)+48))
	di = pv - pw + aX
	*(*int64)(unsafe.Add(a, uint32(ay)+48)) = di
	px = *(*int64)(unsafe.Add(a, uint32(aH)+56))
	py = *(*int64)(unsafe.Add(a, uint32(d)+56))
	Y = 72057594037927935
	Z = 56
	iN = df&Y + int64(uint64(de)>>(uint(Z)%64))
	iO = dg&Y + int64(uint64(df)>>(uint(Z)%64))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = int64(uint64(iN)>>(uint(Z)%64)) + iO&Y
	iP = de&Y + int64(uint64(dd)>>(uint(Z)%64))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = iN&Y + int64(uint64(iP)>>(uint(Z)%64))
	iQ = di&Y + int64(uint64(dh)>>(uint(Z)%64))
	iR = py - px + aX
	iS = int64(uint64(di)>>(uint(Z)%64)) + iR&Y
	*(*int64)(unsafe.Add(a, uint32(ay)+56)) = int64(uint64(iQ)>>(uint(Z)%64)) + iS&Y
	iT = int64(uint64(iR) >> (uint(Z) % 64))
	iU = dd&Y + iT
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = iP&Y + int64(uint64(iU)>>(uint(Z)%64))
	iV = int64(uint64(iS) >> (uint(Z) % 64))
	*(*int64)(unsafe.Add(a, uint32(ay))) = iV + iU&Y
	iW = iT + iM
	iX = dh&Y + int64(uint64(iW)>>(uint(Z)%64))
	*(*int64)(unsafe.Add(a, uint32(ay)+48)) = iQ&Y + int64(uint64(iX)>>(uint(Z)%64))
	iY = iW&Y + int64(uint64(dg)>>(uint(Z)%64)) + iV
	*(*int64)(unsafe.Add(a, uint32(ay)+40)) = iX&Y + int64(uint64(iY)>>(uint(Z)%64))
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = iY&Y + int64(uint64(iO)>>(uint(Z)%64))
	az = bp + 2112
	aM = b + 3840
	pz = *(*int64)(unsafe.Add(a, uint32(d)))
	pA = *(*int64)(unsafe.Add(a, uint32(aM)))
	dj = pz + pA
	*(*int64)(unsafe.Add(a, uint32(az))) = dj
	pB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	pC = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	dk = pB + pC
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = dk
	pD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	pE = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	dl = pD + pE
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = dl
	pF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	pG = *(*int64)(unsafe.Add(a, uint32(aM)+24))
	dm = pF + pG
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = dm
	pH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	pI = *(*int64)(unsafe.Add(a, uint32(aM)+32))
	iZ = pH + pI
	*(*int64)(unsafe.Add(a, uint32(az)+32)) = iZ
	pJ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	pK = *(*int64)(unsafe.Add(a, uint32(aM)+40))
	dn = pJ + pK
	*(*int64)(unsafe.Add(a, uint32(az)+40)) = dn
	pL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	pM = *(*int64)(unsafe.Add(a, uint32(aM)+48))
	do = pL + pM
	*(*int64)(unsafe.Add(a, uint32(az)+48)) = do
	pN = *(*int64)(unsafe.Add(a, uint32(d)+56))
	pO = *(*int64)(unsafe.Add(a, uint32(aM)+56))
	aa = 72057594037927935
	ab = 56
	i0 = dl&aa + int64(uint64(dk)>>(uint(ab)%64))
	i1 = dm&aa + int64(uint64(dl)>>(uint(ab)%64))
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = int64(uint64(i0)>>(uint(ab)%64)) + i1&aa
	i2 = dk&aa + int64(uint64(dj)>>(uint(ab)%64))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = i0&aa + int64(uint64(i2)>>(uint(ab)%64))
	i3 = do&aa + int64(uint64(dn)>>(uint(ab)%64))
	i4 = pN + pO
	i5 = int64(uint64(do)>>(uint(ab)%64)) + i4&aa
	*(*int64)(unsafe.Add(a, uint32(az)+56)) = int64(uint64(i3)>>(uint(ab)%64)) + i5&aa
	i6 = int64(uint64(i4) >> (uint(ab) % 64))
	i7 = dj&aa + i6
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = i2&aa + int64(uint64(i7)>>(uint(ab)%64))
	i8 = int64(uint64(i5) >> (uint(ab) % 64))
	*(*int64)(unsafe.Add(a, uint32(az))) = i8 + i7&aa
	i9 = i6 + iZ
	ja = dn&aa + int64(uint64(i9)>>(uint(ab)%64))
	*(*int64)(unsafe.Add(a, uint32(az)+48)) = i3&aa + int64(uint64(ja)>>(uint(ab)%64))
	jb = i9&aa + int64(uint64(dm)>>(uint(ab)%64)) + i8
	*(*int64)(unsafe.Add(a, uint32(az)+40)) = ja&aa + int64(uint64(jb)>>(uint(ab)%64))
	*(*int64)(unsafe.Add(a, uint32(az)+32)) = jb&aa + int64(uint64(i1)>>(uint(ab)%64))
	j = bp + 2176
	Fn15410(m, j, bL, 78164)
	a = m.M
	lI = 23439248
	pP = *(*int64)(unsafe.Add(a, _consts[110]))
	pQ = *(*int64)(unsafe.Add(a, uint32(j)))
	aY = 144115188075855870
	dp = pP - pQ + aY
	*(*int64)(unsafe.Add(a, uint32(j))) = dp
	pR = *(*int64)(unsafe.Add(a, _consts[111]))
	pS = *(*int64)(unsafe.Add(a, uint32(j)+8))
	dq = pR - pS + aY
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dq
	pT = *(*int64)(unsafe.Add(a, _consts[112]))
	pU = *(*int64)(unsafe.Add(a, uint32(j)+16))
	dr = pT - pU + aY
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dr
	pV = *(*int64)(unsafe.Add(a, _consts[113]))
	pW = *(*int64)(unsafe.Add(a, uint32(j)+24))
	ds = pV - pW + aY
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ds
	pX = *(*int64)(unsafe.Add(a, _consts[114]))
	pY = *(*int64)(unsafe.Add(a, uint32(j)+32))
	jc = pX - pY + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = jc
	pZ = *(*int64)(unsafe.Add(a, _consts[115]))
	p0 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	dt = pZ - p0 + aY
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = dt
	p1 = *(*int64)(unsafe.Add(a, _consts[116]))
	p2 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	du = p1 - p2 + aY
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = du
	p3 = *(*int64)(unsafe.Add(a, uint32(j)+56))
	p4 = *(*int64)(unsafe.Add(a, _consts[117]))
	ac = 72057594037927935
	ad = 56
	jd = dr&ac + int64(uint64(dq)>>(uint(ad)%64))
	je = ds&ac + int64(uint64(dr)>>(uint(ad)%64))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = int64(uint64(jd)>>(uint(ad)%64)) + je&ac
	jf = dq&ac + int64(uint64(dp)>>(uint(ad)%64))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = jd&ac + int64(uint64(jf)>>(uint(ad)%64))
	jg = du&ac + int64(uint64(dt)>>(uint(ad)%64))
	jh = p4 - p3 + aY
	ji = int64(uint64(du)>>(uint(ad)%64)) + jh&ac
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = int64(uint64(jg)>>(uint(ad)%64)) + ji&ac
	jj = int64(uint64(jh) >> (uint(ad) % 64))
	jk = dp&ac + jj
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = jf&ac + int64(uint64(jk)>>(uint(ad)%64))
	jl = int64(uint64(ji) >> (uint(ad) % 64))
	*(*int64)(unsafe.Add(a, uint32(j))) = jl + jk&ac
	jm = jj + jc
	jn = dt&ac + int64(uint64(jm)>>(uint(ad)%64))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = jg&ac + int64(uint64(jn)>>(uint(ad)%64))
	jo = jm&ac + int64(uint64(ds)>>(uint(ad)%64)) + jl
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = jn&ac + int64(uint64(jo)>>(uint(ad)%64))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = jo&ac + int64(uint64(je)>>(uint(ad)%64))
	aA = bp + 2240
	jp = *(*int64)(unsafe.Add(a, uint32(e)))
	dv = jp + jp
	*(*int64)(unsafe.Add(a, uint32(aA))) = dv
	jq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dw = jq + jq
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = dw
	jr = *(*int64)(unsafe.Add(a, uint32(e)+16))
	dx = jr + jr
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = dx
	js = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dy = js + js
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = dy
	jt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	ju = jt + jt
	*(*int64)(unsafe.Add(a, uint32(aA)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(e)+40))
	dz = jv + jv
	*(*int64)(unsafe.Add(a, uint32(aA)+40)) = dz
	jw = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dA = jw + jw
	*(*int64)(unsafe.Add(a, uint32(aA)+48)) = dA
	jx = *(*int64)(unsafe.Add(a, uint32(e)+56))
	ae = 72057594037927935
	af = 56
	jy = dx&ae + int64(uint64(dw)>>(uint(af)%64))
	jz = dy&ae + int64(uint64(dx)>>(uint(af)%64))
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = int64(uint64(jy)>>(uint(af)%64)) + jz&ae
	jA = dw&ae + int64(uint64(dv)>>(uint(af)%64))
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = jy&ae + int64(uint64(jA)>>(uint(af)%64))
	jB = dA&ae + int64(uint64(dz)>>(uint(af)%64))
	jC = jx + jx
	jD = int64(uint64(dA)>>(uint(af)%64)) + jC&ae
	*(*int64)(unsafe.Add(a, uint32(aA)+56)) = int64(uint64(jB)>>(uint(af)%64)) + jD&ae
	jE = int64(uint64(jC) >> (uint(af) % 64))
	jF = dv&ae + jE
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = jA&ae + int64(uint64(jF)>>(uint(af)%64))
	jG = int64(uint64(jD) >> (uint(af) % 64))
	*(*int64)(unsafe.Add(a, uint32(aA))) = jG + jF&ae
	jH = jE + ju
	jI = dz&ae + int64(uint64(jH)>>(uint(af)%64))
	*(*int64)(unsafe.Add(a, uint32(aA)+48)) = jB&ae + int64(uint64(jI)>>(uint(af)%64))
	jJ = jH&ae + int64(uint64(dy)>>(uint(af)%64)) + jG
	*(*int64)(unsafe.Add(a, uint32(aA)+40)) = jI&ae + int64(uint64(jJ)>>(uint(af)%64))
	*(*int64)(unsafe.Add(a, uint32(aA)+32)) = jJ&ae + int64(uint64(jz)>>(uint(af)%64))
	fc = bM + 256
	if fc != 0 {
		bM = fc
		goto F
	}
	Fn15911(m, b+3840, 256)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	Fn15911(m, b+3584, 256)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+2672))
	if a6 < 0 {
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+2048))
	if bN < a6 {
		goto H
	}
	fe = k + 640
	if a6 == bN {
		goto I
	}
	fh = 1
	fi = -64
	x = c - fi
	lP = *(*int32)(unsafe.Add(a, _consts[126]))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+2052))
	r = lP + int32(uint32(lQ)>>(uint(fh)%32))*192
	y = r - fi
	q7 = *(*int64)(unsafe.Add(a, uint32(r)))
	q8 = *(*int64)(unsafe.Add(a, uint32(y)))
	dZ = q7 + q8
	*(*int64)(unsafe.Add(a, uint32(x))) = dZ
	q9 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ra = *(*int64)(unsafe.Add(a, uint32(y)+8))
	d0 = q9 + ra
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = d0
	rb = *(*int64)(unsafe.Add(a, uint32(r)+16))
	rc = *(*int64)(unsafe.Add(a, uint32(y)+16))
	d1 = rb + rc
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = d1
	rd = *(*int64)(unsafe.Add(a, uint32(r)+24))
	re = *(*int64)(unsafe.Add(a, uint32(y)+24))
	d2 = rd + re
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = d2
	rf = *(*int64)(unsafe.Add(a, uint32(r)+32))
	rg = *(*int64)(unsafe.Add(a, uint32(y)+32))
	kA = rf + rg
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = kA
	rh = *(*int64)(unsafe.Add(a, uint32(r)+40))
	ri = *(*int64)(unsafe.Add(a, uint32(y)+40))
	d3 = rh + ri
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = d3
	rj = *(*int64)(unsafe.Add(a, uint32(r)+48))
	rk = *(*int64)(unsafe.Add(a, uint32(y)+48))
	d4 = rj + rk
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = d4
	rl = *(*int64)(unsafe.Add(a, uint32(r)+56))
	rm = *(*int64)(unsafe.Add(a, uint32(y)+56))
	ao = 72057594037927935
	ap = 56
	kB = d1&ao + int64(uint64(d0)>>(uint(ap)%64))
	kC = d2&ao + int64(uint64(d1)>>(uint(ap)%64))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = int64(uint64(kB)>>(uint(ap)%64)) + kC&ao
	kD = d0&ao + int64(uint64(dZ)>>(uint(ap)%64))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = kB&ao + int64(uint64(kD)>>(uint(ap)%64))
	kE = d4&ao + int64(uint64(d3)>>(uint(ap)%64))
	kF = rl + rm
	kG = int64(uint64(d4)>>(uint(ap)%64)) + kF&ao
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = int64(uint64(kE)>>(uint(ap)%64)) + kG&ao
	kH = int64(uint64(kF) >> (uint(ap) % 64))
	kI = dZ&ao + kH
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = kD&ao + int64(uint64(kI)>>(uint(ap)%64))
	kJ = int64(uint64(kG) >> (uint(ap) % 64))
	*(*int64)(unsafe.Add(a, uint32(x))) = kJ + kI&ao
	kK = kH + kA
	kL = d3&ao + int64(uint64(kK)>>(uint(ap)%64))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = kE&ao + int64(uint64(kL)>>(uint(ap)%64))
	kM = kK&ao + int64(uint64(d2)>>(uint(ap)%64)) + kJ
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = kL&ao + int64(uint64(kM)>>(uint(ap)%64))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = kM&ao + int64(uint64(kC)>>(uint(ap)%64))
	rn = *(*int64)(unsafe.Add(a, uint32(y)))
	ro = *(*int64)(unsafe.Add(a, uint32(r)))
	a1 = 144115188075855870
	d5 = rn - ro + a1
	*(*int64)(unsafe.Add(a, uint32(c))) = d5
	rp = *(*int64)(unsafe.Add(a, uint32(y)+8))
	rq = *(*int64)(unsafe.Add(a, uint32(r)+8))
	d6 = rp - rq + a1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d6
	rr = *(*int64)(unsafe.Add(a, uint32(y)+16))
	rs = *(*int64)(unsafe.Add(a, uint32(r)+16))
	d7 = rr - rs + a1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d7
	rt = *(*int64)(unsafe.Add(a, uint32(y)+24))
	ru = *(*int64)(unsafe.Add(a, uint32(r)+24))
	d8 = rt - ru + a1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d8
	rv = *(*int64)(unsafe.Add(a, uint32(y)+32))
	rw = *(*int64)(unsafe.Add(a, uint32(r)+32))
	kN = rv - rw + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kN
	rx = *(*int64)(unsafe.Add(a, uint32(y)+40))
	ry = *(*int64)(unsafe.Add(a, uint32(r)+40))
	d9 = rx - ry + a1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d9
	rz = *(*int64)(unsafe.Add(a, uint32(y)+48))
	rA = *(*int64)(unsafe.Add(a, uint32(r)+48))
	ea = rz - rA + a1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ea
	rB = *(*int64)(unsafe.Add(a, uint32(r)+56))
	rC = *(*int64)(unsafe.Add(a, uint32(y)+56))
	aq = 72057594037927935
	ar = 56
	kO = d7&aq + int64(uint64(d6)>>(uint(ar)%64))
	kP = d8&aq + int64(uint64(d7)>>(uint(ar)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = int64(uint64(kO)>>(uint(ar)%64)) + kP&aq
	kQ = d6&aq + int64(uint64(d5)>>(uint(ar)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = kO&aq + int64(uint64(kQ)>>(uint(ar)%64))
	kR = ea&aq + int64(uint64(d9)>>(uint(ar)%64))
	kS = rC - rB + a1
	kT = int64(uint64(ea)>>(uint(ar)%64)) + kS&aq
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = int64(uint64(kR)>>(uint(ar)%64)) + kT&aq
	kU = int64(uint64(kS) >> (uint(ar) % 64))
	kV = d5&aq + kU
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kQ&aq + int64(uint64(kV)>>(uint(ar)%64))
	kW = int64(uint64(kT) >> (uint(ar) % 64))
	*(*int64)(unsafe.Add(a, uint32(c))) = kW + kV&aq
	kX = kU + kN
	kY = d9&aq + int64(uint64(kX)>>(uint(ar)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = kR&aq + int64(uint64(kY)>>(uint(ar)%64))
	kZ = kX&aq + int64(uint64(d8)>>(uint(ar)%64)) + kW
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = kY&aq + int64(uint64(kZ)>>(uint(ar)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kZ&aq + int64(uint64(kP)>>(uint(ar)%64))
	Fn15409(m, fe, x, c)
	a = m.M
	rD = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = rD
	rE = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = rE
	rF = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = rF
	rG = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = rG
	rH = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = rH
	rI = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = rI
	rJ = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = rJ
	rK = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = rK
	bq = bN
	bR = fh
	bS = 0
i:
	if bq != 0 {
		goto J
	}
K:
	Fn15911(m, b+2672, 912)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	Fn15911(m, b+2048, 616)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	Fn15911(m, b, 2048)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
L:
	m.G0 = b + 4160
	lW = m.G0
	ba = lW - 128
	m.G0 = ba
	bb = -64
	ft = ba - bb
	fu = k + 448
	fv = k + 192
	Fn15409(m, ft, fu-bb, fv)
	a = m.M
	Fn15409(m, ba, fv-bb, fu)
	a = m.M
	k0 = 0
	lX = m.G0
	aE = lX + bb
	m.G0 = aE
	Fn15417(m, aE, ft, ba)
	a = m.M
	Fn15413(m, aE)
	a = m.M
	r1 = *(*int64)(unsafe.Add(a, uint32(aE)))
	r2 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	r3 = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	r4 = *(*int64)(unsafe.Add(a, uint32(aE)+24))
	r5 = *(*int64)(unsafe.Add(a, uint32(aE)+32))
	r6 = *(*int64)(unsafe.Add(a, uint32(aE)+40))
	r7 = *(*int64)(unsafe.Add(a, uint32(aE)+48))
	r8 = *(*int64)(unsafe.Add(a, uint32(aE)+56))
	m.G0 = aE - bb
	if r8|(r7|(r6|(r5|(r4|(r3|(r1|r2)))))) == k0 {
		goto M
	}
	k1 = k0
N:
	m.G0 = ba + 128
	aO = base.I32_wrap_i64(k1)
	goto b
q:
	lD = *(*int32)(unsafe.Add(a, uint32(k+a4<<1&-4)))
	bu = bX + base.I64_extend_i32_u(int32(uint32(lD)>>(uint(a4<<4)%32))<<16)
	goto r
s:
	bh = bf + bg<<3
	bY = bu
	ew = bg
O:
	ex = base.I32_wrap_i64(bY)
	bE = base.I32_ctz(ex)
	*(*int32)(unsafe.Add(a, uint32(bh))) = a4<<4 - 16 + bE
	ey = int32(uint32(ex) >> (uint(bE) % 32))
	if ey&ev != 0 {
		goto P
	}
	ez = 0
Q:
	eA = ey&63 - ez
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = eA
	eB = ew - 1
	bZ = bY - base.I64_extend_i32_s(eA<<(uint(bE)%32))
	if bZ&65535 != 0 {
		bh = bh - 8
		bY = bZ
		ew = eB
		goto O
	}
	fO = bZ
	a8 = eB
	goto t
P:
	ez = ev
	goto Q
u:
	aP = bf
	eH = eG
R:
	bi = aP + a8<<3
	eI = 8
	my = *(*int64)(unsafe.Add(a, uint32(bi+eI)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = my
	eJ = 16
	mz = *(*int64)(unsafe.Add(a, uint32(bi+eJ)))
	*(*int64)(unsafe.Add(a, uint32(aP+eI))) = mz
	eK = 24
	mA = *(*int64)(unsafe.Add(a, uint32(bi+eK)))
	*(*int64)(unsafe.Add(a, uint32(aP+eJ))) = mA
	eL = 32
	mB = *(*int64)(unsafe.Add(a, uint32(bi+eL)))
	*(*int64)(unsafe.Add(a, uint32(aP+eK))) = mB
	bG = eH + 4
	if bF&-4 != bG {
		aP = aP + eL
		eH = bG
		goto R
	}
	if eF == 0 {
		goto g
	}
	eM = bG
	goto v
y:
	lE = *(*int32)(unsafe.Add(a, uint32(et+a5<<1&-4)))
	bv = b0 + base.I64_extend_i32_u(int32(uint32(lE)>>(uint(a5<<4)%32))<<16)
	goto z
A:
	bm = bk + bl<<3
	b1 = bv
	eS = bl
S:
	eT = base.I32_wrap_i64(b1)
	bI = base.I32_ctz(eT)
	*(*int32)(unsafe.Add(a, uint32(bm))) = a5<<4 - 16 + bI
	eU = int32(uint32(eT) >> (uint(bI) % 32))
	if eU&eR != 0 {
		goto T
	}
	eV = 0
U:
	eW = eU&15 - eV
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = eW
	eX = eS - 1
	b2 = b1 - base.I64_extend_i32_s(eW<<(uint(bI)%32))
	if b2&65535 != 0 {
		bm = bm - 8
		b1 = b2
		eS = eX
		goto S
	}
	fP = b2
	a9 = eX
	goto B
T:
	eV = eR
	goto U
C:
	aQ = bk
	e3 = e2
V:
	bn = aQ + a9<<3
	e4 = 8
	mE = *(*int64)(unsafe.Add(a, uint32(bn+e4)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = mE
	e5 = 16
	mF = *(*int64)(unsafe.Add(a, uint32(bn+e5)))
	*(*int64)(unsafe.Add(a, uint32(aQ+e4))) = mF
	e6 = 24
	mG = *(*int64)(unsafe.Add(a, uint32(bn+e6)))
	*(*int64)(unsafe.Add(a, uint32(aQ+e5))) = mG
	e7 = 32
	mH = *(*int64)(unsafe.Add(a, uint32(bn+e7)))
	*(*int64)(unsafe.Add(a, uint32(aQ+e6))) = mH
	bK = e3 + 4
	if bJ&-4 != bK {
		aQ = aQ + e7
		e3 = bK
		goto V
	}
	if e1 == 0 {
		goto h
	}
	e8 = bK
	goto D
G:
	base.MemoryCopy(m, c, int32(23438992), int32(256))
	goto L
H:
	aB = b + 3840
	lL = *(*int32)(unsafe.Add(a, uint32(b)+2676))
	l = b + lL<<7&-256
	v = l - -64
	p5 = *(*int64)(unsafe.Add(a, uint32(l)))
	p6 = *(*int64)(unsafe.Add(a, uint32(v)))
	dB = p5 + p6
	*(*int64)(unsafe.Add(a, uint32(aB))) = dB
	p7 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	p8 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	dC = p7 + p8
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = dC
	p9 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	qa = *(*int64)(unsafe.Add(a, uint32(v)+16))
	dD = p9 + qa
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = dD
	qb = *(*int64)(unsafe.Add(a, uint32(l)+24))
	qc = *(*int64)(unsafe.Add(a, uint32(v)+24))
	dE = qb + qc
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = dE
	qd = *(*int64)(unsafe.Add(a, uint32(l)+32))
	qe = *(*int64)(unsafe.Add(a, uint32(v)+32))
	jK = qd + qe
	*(*int64)(unsafe.Add(a, uint32(aB)+32)) = jK
	qf = *(*int64)(unsafe.Add(a, uint32(l)+40))
	qg = *(*int64)(unsafe.Add(a, uint32(v)+40))
	dF = qf + qg
	*(*int64)(unsafe.Add(a, uint32(aB)+40)) = dF
	qh = *(*int64)(unsafe.Add(a, uint32(l)+48))
	qi = *(*int64)(unsafe.Add(a, uint32(v)+48))
	dG = qh + qi
	*(*int64)(unsafe.Add(a, uint32(aB)+48)) = dG
	qj = *(*int64)(unsafe.Add(a, uint32(l)+56))
	qk = *(*int64)(unsafe.Add(a, uint32(v)+56))
	ag = 72057594037927935
	ah = 56
	jL = dD&ag + int64(uint64(dC)>>(uint(ah)%64))
	jM = dE&ag + int64(uint64(dD)>>(uint(ah)%64))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = int64(uint64(jL)>>(uint(ah)%64)) + jM&ag
	jN = dC&ag + int64(uint64(dB)>>(uint(ah)%64))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = jL&ag + int64(uint64(jN)>>(uint(ah)%64))
	jO = dG&ag + int64(uint64(dF)>>(uint(ah)%64))
	jP = qj + qk
	jQ = int64(uint64(dG)>>(uint(ah)%64)) + jP&ag
	*(*int64)(unsafe.Add(a, uint32(aB)+56)) = int64(uint64(jO)>>(uint(ah)%64)) + jQ&ag
	jR = int64(uint64(jP) >> (uint(ah) % 64))
	jS = dB&ag + jR
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = jN&ag + int64(uint64(jS)>>(uint(ah)%64))
	jT = int64(uint64(jQ) >> (uint(ah) % 64))
	*(*int64)(unsafe.Add(a, uint32(aB))) = jT + jS&ag
	jU = jR + jK
	jV = dF&ag + int64(uint64(jU)>>(uint(ah)%64))
	*(*int64)(unsafe.Add(a, uint32(aB)+48)) = jO&ag + int64(uint64(jV)>>(uint(ah)%64))
	jW = jU&ag + int64(uint64(dE)>>(uint(ah)%64)) + jT
	*(*int64)(unsafe.Add(a, uint32(aB)+40)) = jV&ag + int64(uint64(jW)>>(uint(ah)%64))
	*(*int64)(unsafe.Add(a, uint32(aB)+32)) = jW&ag + int64(uint64(jM)>>(uint(ah)%64))
	n = c - -64
	ql = *(*int64)(unsafe.Add(a, uint32(v)))
	qm = *(*int64)(unsafe.Add(a, uint32(l)))
	aZ = 144115188075855870
	dH = ql - qm + aZ
	*(*int64)(unsafe.Add(a, uint32(n))) = dH
	qn = *(*int64)(unsafe.Add(a, uint32(v)+8))
	qo = *(*int64)(unsafe.Add(a, uint32(l)+8))
	dI = qn - qo + aZ
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dI
	qp = *(*int64)(unsafe.Add(a, uint32(v)+16))
	qq = *(*int64)(unsafe.Add(a, uint32(l)+16))
	dJ = qp - qq + aZ
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dJ
	qr = *(*int64)(unsafe.Add(a, uint32(v)+24))
	qs = *(*int64)(unsafe.Add(a, uint32(l)+24))
	dK = qr - qs + aZ
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dK
	qt = *(*int64)(unsafe.Add(a, uint32(v)+32))
	qu = *(*int64)(unsafe.Add(a, uint32(l)+32))
	jX = qt - qu + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = jX
	qv = *(*int64)(unsafe.Add(a, uint32(v)+40))
	qw = *(*int64)(unsafe.Add(a, uint32(l)+40))
	dL = qv - qw + aZ
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = dL
	qx = *(*int64)(unsafe.Add(a, uint32(v)+48))
	qy = *(*int64)(unsafe.Add(a, uint32(l)+48))
	dM = qx - qy + aZ
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = dM
	qz = *(*int64)(unsafe.Add(a, uint32(l)+56))
	qA = *(*int64)(unsafe.Add(a, uint32(v)+56))
	ai = 72057594037927935
	aj = 56
	jY = dJ&ai + int64(uint64(dI)>>(uint(aj)%64))
	jZ = dK&ai + int64(uint64(dJ)>>(uint(aj)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = int64(uint64(jY)>>(uint(aj)%64)) + jZ&ai
	j0 = dI&ai + int64(uint64(dH)>>(uint(aj)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = jY&ai + int64(uint64(j0)>>(uint(aj)%64))
	j1 = dM&ai + int64(uint64(dL)>>(uint(aj)%64))
	j2 = qA - qz + aZ
	j3 = int64(uint64(dM)>>(uint(aj)%64)) + j2&ai
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = int64(uint64(j1)>>(uint(aj)%64)) + j3&ai
	j4 = int64(uint64(j2) >> (uint(aj) % 64))
	j5 = dH&ai + j4
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = j0&ai + int64(uint64(j5)>>(uint(aj)%64))
	j6 = int64(uint64(j3) >> (uint(aj) % 64))
	*(*int64)(unsafe.Add(a, uint32(n))) = j6 + j5&ai
	j7 = j4 + jX
	j8 = dL&ai + int64(uint64(j7)>>(uint(aj)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = j1&ai + int64(uint64(j8)>>(uint(aj)%64))
	j9 = j7&ai + int64(uint64(dK)>>(uint(aj)%64)) + j6
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = j8&ai + int64(uint64(j9)>>(uint(aj)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = j9&ai + int64(uint64(jZ)>>(uint(aj)%64))
	fd = b + 3840
	Fn15409(m, k+640, n, fd)
	a = m.M
	bO = l + 192
	Fn15409(m, c, bO, n)
	a = m.M
	Fn15409(m, n, bO, fd)
	a = m.M
	Fn15411(m, k+576, bO)
	a = m.M
	bq = a6
	bR = 0
	bS = 1
	goto i
I:
	aC = b + 3840
	lM = *(*int32)(unsafe.Add(a, uint32(b)+2676))
	o = b + lM<<7&-256
	w = o - -64
	qB = *(*int64)(unsafe.Add(a, uint32(o)))
	qC = *(*int64)(unsafe.Add(a, uint32(w)))
	dN = qB + qC
	*(*int64)(unsafe.Add(a, uint32(aC))) = dN
	qD = *(*int64)(unsafe.Add(a, uint32(o)+8))
	qE = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dO = qD + qE
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = dO
	qF = *(*int64)(unsafe.Add(a, uint32(o)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(w)+16))
	dP = qF + qG
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = dP
	qH = *(*int64)(unsafe.Add(a, uint32(o)+24))
	qI = *(*int64)(unsafe.Add(a, uint32(w)+24))
	dQ = qH + qI
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = dQ
	qJ = *(*int64)(unsafe.Add(a, uint32(o)+32))
	qK = *(*int64)(unsafe.Add(a, uint32(w)+32))
	ka = qJ + qK
	*(*int64)(unsafe.Add(a, uint32(aC)+32)) = ka
	qL = *(*int64)(unsafe.Add(a, uint32(o)+40))
	qM = *(*int64)(unsafe.Add(a, uint32(w)+40))
	dR = qL + qM
	*(*int64)(unsafe.Add(a, uint32(aC)+40)) = dR
	qN = *(*int64)(unsafe.Add(a, uint32(o)+48))
	qO = *(*int64)(unsafe.Add(a, uint32(w)+48))
	dS = qN + qO
	*(*int64)(unsafe.Add(a, uint32(aC)+48)) = dS
	qP = *(*int64)(unsafe.Add(a, uint32(o)+56))
	qQ = *(*int64)(unsafe.Add(a, uint32(w)+56))
	ak = 72057594037927935
	al = 56
	kb = dP&ak + int64(uint64(dO)>>(uint(al)%64))
	kc = dQ&ak + int64(uint64(dP)>>(uint(al)%64))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = int64(uint64(kb)>>(uint(al)%64)) + kc&ak
	kd = dO&ak + int64(uint64(dN)>>(uint(al)%64))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = kb&ak + int64(uint64(kd)>>(uint(al)%64))
	ke = dS&ak + int64(uint64(dR)>>(uint(al)%64))
	kf = qP + qQ
	kg = int64(uint64(dS)>>(uint(al)%64)) + kf&ak
	*(*int64)(unsafe.Add(a, uint32(aC)+56)) = int64(uint64(ke)>>(uint(al)%64)) + kg&ak
	kh = int64(uint64(kf) >> (uint(al) % 64))
	ki = dN&ak + kh
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = kd&ak + int64(uint64(ki)>>(uint(al)%64))
	kj = int64(uint64(kg) >> (uint(al) % 64))
	*(*int64)(unsafe.Add(a, uint32(aC))) = kj + ki&ak
	kk = kh + ka
	kl = dR&ak + int64(uint64(kk)>>(uint(al)%64))
	*(*int64)(unsafe.Add(a, uint32(aC)+48)) = ke&ak + int64(uint64(kl)>>(uint(al)%64))
	km = kk&ak + int64(uint64(dQ)>>(uint(al)%64)) + kj
	*(*int64)(unsafe.Add(a, uint32(aC)+40)) = kl&ak + int64(uint64(km)>>(uint(al)%64))
	*(*int64)(unsafe.Add(a, uint32(aC)+32)) = km&ak + int64(uint64(kc)>>(uint(al)%64))
	p = c - -64
	qR = *(*int64)(unsafe.Add(a, uint32(w)))
	qS = *(*int64)(unsafe.Add(a, uint32(o)))
	a0 = 144115188075855870
	dT = qR - qS + a0
	*(*int64)(unsafe.Add(a, uint32(p))) = dT
	qT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	qU = *(*int64)(unsafe.Add(a, uint32(o)+8))
	dU = qT - qU + a0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dU
	qV = *(*int64)(unsafe.Add(a, uint32(w)+16))
	qW = *(*int64)(unsafe.Add(a, uint32(o)+16))
	dV = qV - qW + a0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dV
	qX = *(*int64)(unsafe.Add(a, uint32(w)+24))
	qY = *(*int64)(unsafe.Add(a, uint32(o)+24))
	dW = qX - qY + a0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dW
	qZ = *(*int64)(unsafe.Add(a, uint32(w)+32))
	q0 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	kn = qZ - q0 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = kn
	q1 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	q2 = *(*int64)(unsafe.Add(a, uint32(o)+40))
	dX = q1 - q2 + a0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = dX
	q3 = *(*int64)(unsafe.Add(a, uint32(w)+48))
	q4 = *(*int64)(unsafe.Add(a, uint32(o)+48))
	dY = q3 - q4 + a0
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = dY
	q5 = *(*int64)(unsafe.Add(a, uint32(o)+56))
	q6 = *(*int64)(unsafe.Add(a, uint32(w)+56))
	am = 72057594037927935
	an = 56
	ko = dV&am + int64(uint64(dU)>>(uint(an)%64))
	kp = dW&am + int64(uint64(dV)>>(uint(an)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = int64(uint64(ko)>>(uint(an)%64)) + kp&am
	kq = dU&am + int64(uint64(dT)>>(uint(an)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ko&am + int64(uint64(kq)>>(uint(an)%64))
	kr = dY&am + int64(uint64(dX)>>(uint(an)%64))
	ks = q6 - q5 + a0
	kt = int64(uint64(dY)>>(uint(an)%64)) + ks&am
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = int64(uint64(kr)>>(uint(an)%64)) + kt&am
	ku = int64(uint64(ks) >> (uint(an) % 64))
	kv = dT&am + ku
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = kq&am + int64(uint64(kv)>>(uint(an)%64))
	kw = int64(uint64(kt) >> (uint(an) % 64))
	*(*int64)(unsafe.Add(a, uint32(p))) = kw + kv&am
	kx = ku + kn
	ky = dX&am + int64(uint64(kx)>>(uint(an)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = kr&am + int64(uint64(ky)>>(uint(an)%64))
	kz = kx&am + int64(uint64(dW)>>(uint(an)%64)) + kw
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = ky&am + int64(uint64(kz)>>(uint(an)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = kz&am + int64(uint64(kp)>>(uint(an)%64))
	ff = b + 3840
	Fn15409(m, fe, p, ff)
	a = m.M
	fg = 192
	bP = o + fg
	Fn15409(m, c, bP, p)
	a = m.M
	Fn15409(m, p, bP, ff)
	a = m.M
	Fn15411(m, k+576, bP)
	a = m.M
	bQ = 1
	lN = *(*int32)(unsafe.Add(a, _consts[126]))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+2052))
	Fn15428(m, c, lN+int32(uint32(lO)>>(uint(bQ)%32))*fg, a6)
	a = m.M
	bq = a6
	bR = bQ
	bS = bQ
	goto i
J:
	q = k + 576
	aN = bq - 1
	br = bR
	bs = bS
W:
	fj = 3
	fk = b + 2048 + br<<(uint(fj)%32)
	lR = *(*int32)(unsafe.Add(a, uint32(fk)))
	bt = base.B2i32(aN != lR)
	fl = 0
	bT = base.B2i32(aN != fl)
	fm = b + 2672 + bs<<(uint(fj)%32)
	lS = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = base.B2i32(aN != lS)
	Fn15426(m, c, c, bt&(bT&fn))
	a = m.M
	if fn == fl {
		goto X
	}
	fq = bs
Y:
	if bt == 0 {
		goto Z
	}
	fs = br
aa:
	bW = 1
	if uint32(bW) < uint32(aN+bW) {
		aN = aN - bW
		br = fs
		bs = fq
		goto W
	}
	goto K
X:
	bU = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if 0 < bU {
		goto ab
	}
	fp = b + (0-bU)<<7&-256
	Fn15409(m, b+3840, q, fp+192)
	a = m.M
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(q))) = r0
	Fn15433(m, c, fp, bt&bT)
	a = m.M
ac:
	fq = bs + 1
	goto Y
ab:
	fo = b + bU<<7&-256
	Fn15409(m, b+3840, q, fo+192)
	a = m.M
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(q))) = rS
	Fn15428(m, c, fo, bt&bT)
	a = m.M
	goto ac
Z:
	fr = *(*int32)(unsafe.Add(a, _consts[126]))
	bV = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if 0 < bV {
		goto ad
	}
	Fn15433(m, c, fr+int32(uint32(0-bV)>>1)*192, aN)
	a = m.M
ae:
	fs = br + 1
	goto aa
ad:
	Fn15428(m, c, fr+int32(uint32(bV)>>1)*192, aN)
	a = m.M
	goto ae
M:
	k1 = -1
	goto N
}
func Fn19912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, aA, p, cc, c, b, z, Q, aB, F, R, S, T, U, cd, ce int32
	var cf, G, V, W, X, H, q, A, B, i, Y, aC, aD, aE, Z, r int32
	var aa, ab, aF, I, cg, ac, ch, k, aG, ci, aH, cj, g, aI, ck, aJ int32
	var cl, aK, cm, aL, cn, aM, co, aN, cp, aO, cq, aP, cr, aQ, cs, aR int32
	var ct, cu, ad, aS, aT, ae, s, aU, af, ag, cv, J, aV, cw, aW, cx int32
	var h, aX, cy, aY, cz, aZ, cA, a0, cB, a1, cC, a2, cD, a3, cE, a4 int32
	var cF, a5, cG, a6, cH, cI, cJ, cK, cL, a7, t, a8, C, a9, ba, cM int32
	var bb, cN, cO, ah, cP, cQ, cR, ai, aj, ak, bc, K, al, am, an, ao int32
	var cS, cT, cU, L, ap, aq, ar, N, j, l, u, n, bd, as, O, at int32
	var cV, cW, be, cX, e, bf, cY, bg, cZ, bh, c0, bi, c1, bj, c2, bk int32
	var c3, bl, c4, bm, c5, bn, c6, bo, c7, bp, c8, bq, c9, br, da, bs int32
	var db, dc, dd, de, df, P, bt, bu, bv, v, w, dg, dh, bw, di, d int32
	var bx, dj, by, dk, bz, dl, bA, dm, bB, dn, bC, do, bD, dp, bE, dq int32
	var bF, dr, bG, ds, bH, dt, bI, du, bJ, dv, bK, dw, dx, dy, dz, bL int32
	var dA, dB, dC, dD, bM, dE, dF, au, bN, bO, av, x, aw, o, ax, dG int32
	var dH, bP, bQ, dI, f, bR, dJ, bS, dK, bT, dL, bU, dM, bV, dN, bW int32
	var dO, bX, dP, bY, dQ, bZ, dR, b0, dS, b1, dT, b2, dU, b3, dV, b4 int32
	var dW, dX, dY, dZ, d0, b5, y, b6, D, b7, b8, d1, b9, d2, d3, ay int32
	var d4, d5, d6, az, E, d7 int32
	var ca int64
	_ = cg
	cb = m.G0
	aA = 16
	p = cb - aA
	m.G0 = p
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cc
	c = l0 + aA
	b = l0 + 32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if Q != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bc = p + 12
	K = *(*int32)(unsafe.Add(a, uint32(bc)))
	if K == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	al = l2
	am = l3
	an = K
	ao = l1
i:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(an+c))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cU = cS ^ cT
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cU)
	L = 1
	ap = am - L
	aq = ao + L
	ar = al + L
	N = (an + L) & 15
	if N == 0 {
		j = ap
		l = ar
		u = N
		n = aq
		goto c
	}
	if am != 1 {
		al = ar
		am = ap
		an = N
		ao = aq
		goto i
	}
	j = ap
	l = ar
	u = N
	n = aq
c:
	if (n|c|l)&3 != 0 {
		goto j
	}
	if 16 <= uint32(j) {
		goto k
	}
	x = j
	aw = l
	o = u
	ax = n
l:
	if x == 0 {
		E = o
		goto b
	}
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, b, c, z)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	bP = 1
	bQ = dH + bP
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bQ)
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	f = 8
	bR = dI + int32(uint32(bQ)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bR)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	bS = dJ + int32(uint32(bR)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bS)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bT = dK + int32(uint32(bS)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bT)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bU = dL + int32(uint32(bT)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bU)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bV = dM + int32(uint32(bU)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bV)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bW = dN + int32(uint32(bV)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bW)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	bX = dO + int32(uint32(bW)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bX)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bY = dP + int32(uint32(bX)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bY)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	bZ = dQ + int32(uint32(bY)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bZ)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b0 = dR + int32(uint32(bZ)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(b0)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	b1 = dS + int32(uint32(b0)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(b1)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	b2 = dT + int32(uint32(b1)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(b2)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b3 = dU + int32(uint32(b2)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(b3)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b4 = dV + int32(uint32(b3)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(b4)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dX = dW + int32(uint32(b4)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dX)
	if x&bP != 0 {
		goto m
	}
	y = o
	b6 = x
n:
	if x == 1 {
		E = y
		goto b
	}
	D = 0
o:
	b7 = D + (y + ax)
	b8 = D + (y + c)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	b9 = D + (aw + y)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	d3 = d1 ^ d2
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(d3)
	ay = 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+ay))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+ay))))
	d6 = d4 ^ d5
	*(*uint8)(unsafe.Add(a, uint32(b7+ay))) = uint8(d6)
	az = D + 2
	if b6 != az {
		D = az
		goto o
	}
	E = az + y
b:
	*(*int32)(unsafe.Add(a, uint32(bc))) = E
p:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d7
	m.G0 = p + 16
	return 1
f:
	aB = p + 12
	F = *(*int32)(unsafe.Add(a, uint32(aB)))
	if F == 0 {
		goto q
	}
	if l3 == 0 {
		goto r
	}
	R = l3
	S = l1
	T = l2
	U = F
s:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+U))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cf = cd ^ ce
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cf)
	G = 1
	V = R - G
	W = S + G
	X = T + G
	H = (U + G) & 15
	if H == 0 {
		q = V
		A = W
		B = X
		i = H
		goto d
	}
	if R != 1 {
		R = V
		S = W
		T = X
		U = H
		goto s
	}
	q = V
	A = W
	B = X
	i = H
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = 16
	aD = 8
	aE = int32(uint32((Y^base.I32_rotr(Y, aC))&-16711936)>>(uint(aD)%32)) ^ base.I32_rotr(Y, aD)
	if uint32(aC) <= uint32(q) {
		goto t
	}
	s = q
	aU = aE
	af = A
	ag = B
u:
	if s == 0 {
		aj = i
		goto e
	}
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(c))) = ca
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, c, 1, z, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	J = aU + 1
	aV = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((J^base.I32_rotr(J, int32(16)))&-16711936)>>(uint(aV)%32)) ^ base.I32_rotr(J, aV)
	if J == 0 {
		goto v
	}
w:
	if s&1 != 0 {
		goto x
	}
	t = i
	a8 = s
y:
	if s == 1 {
		aj = t
		goto e
	}
	C = 0
z:
	a9 = af + t + C
	ba = C + (c + t)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = C + (ag + t)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cO = cM ^ cN
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cO)
	ah = 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ba+ah))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bb+ah))))
	cR = cP ^ cQ
	*(*uint8)(unsafe.Add(a, uint32(a9+ah))) = uint8(cR)
	ai = C + 2
	if a8 != ai {
		C = ai
		goto z
	}
	aj = ai + t
e:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aj
	goto p
q:
	q = l3
	A = l1
	B = l2
	i = F
	goto d
r:
	q = l3
	A = l1
	B = l2
	i = F
	goto d
t:
	Z = q
	r = aE
	aa = A
	ab = B
A:
	aF = int32(uint32(Z) >> 4)
	I = aF + r
	cg = base.B2i32(uint32(I) < uint32(r))
	if uint32(I) < uint32(r) {
		goto B
	}
	ac = aF
C:
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32))(m, ab, aa, ac, z, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if uint32(I) < uint32(r) {
		goto D
	}
	k = I
E:
	aG = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(aG)%32)) ^ base.I32_rotr(k, aG)
	if k == 0 {
		goto F
	}
G:
	ad = ac << 4
	aS = ab + ad
	aT = ad + aa
	ae = Z - ad
	if 15 < uint32(ae) {
		Z = ae
		r = k
		aa = aT
		ab = aS
		goto A
	}
	s = ae
	aU = k
	af = aT
	ag = aS
	goto u
B:
	ac = 0 - r
	goto C
a:
	return 0
D:
	k = 0
	goto E
F:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aH = ci + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aH)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	g = 8
	aI = cj + int32(uint32(aH)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aI)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aJ = ck + int32(uint32(aI)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aJ)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aK = cl + int32(uint32(aJ)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aK)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aL = cm + int32(uint32(aK)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aL)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aM = cn + int32(uint32(aL)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aM)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aN = co + int32(uint32(aM)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aN)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aO = cp + int32(uint32(aN)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aO)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aP = cq + int32(uint32(aO)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aP)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aQ = cr + int32(uint32(aP)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aQ)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aR = cs + int32(uint32(aQ)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aR)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cu = ct + int32(uint32(aR)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cu)
	goto G
v:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aW = cw + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aW)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	h = 8
	aX = cx + int32(uint32(aW)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aX)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aY = cy + int32(uint32(aX)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aY)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aZ = cz + int32(uint32(aY)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aZ)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	a0 = cA + int32(uint32(aZ)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(a0)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	a1 = cB + int32(uint32(a0)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a1)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	a2 = cC + int32(uint32(a1)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a2)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a3 = cD + int32(uint32(a2)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(a3)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	a4 = cE + int32(uint32(a3)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(a4)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a5 = cF + int32(uint32(a4)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a5)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a6 = cG + int32(uint32(a5)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a6)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cI = cH + int32(uint32(a6)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cI)
	goto w
x:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ag+i))))
	cL = cJ ^ cK
	*(*uint8)(unsafe.Add(a, uint32(af+i))) = uint8(cL)
	a7 = 1
	t = i + a7
	a8 = s - a7
	goto y
g:
	j = l3
	l = l2
	u = K
	n = l1
	goto c
h:
	j = l3
	l = l2
	u = K
	n = l1
	goto c
j:
	if j == 0 {
		E = u
		goto b
	}
	bd = j
	as = l
	O = u
	at = n
H:
	if O == 0 {
		goto I
	}
J:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(O+c))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	df = dd ^ de
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(df)
	P = 1
	bt = (O + P) & 15
	bu = bd - P
	if bu != 0 {
		bd = bu
		as = as + P
		O = bt
		at = at + P
		goto H
	}
	E = bt
	goto b
I:
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, b, c, z)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	be = cW + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(be)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	e = 8
	bf = cX + int32(uint32(be)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bf)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	bg = cY + int32(uint32(bf)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bg)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bh = cZ + int32(uint32(bg)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bh)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bi = c0 + int32(uint32(bh)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bi)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bj = c1 + int32(uint32(bi)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bj)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bk = c2 + int32(uint32(bj)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bk)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	bl = c3 + int32(uint32(bk)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bl)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bm = c4 + int32(uint32(bl)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bm)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	bn = c5 + int32(uint32(bm)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bn)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bo = c6 + int32(uint32(bn)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bo)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bp = c7 + int32(uint32(bo)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bp)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bq = c8 + int32(uint32(bp)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bq)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	br = c9 + int32(uint32(bq)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(br)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bs = da + int32(uint32(br)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bs)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dc = db + int32(uint32(bs)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dc)
	goto J
k:
	bv = j
	v = l
	w = n
K:
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, b, c, z)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	bw = dh + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bw)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	d = 8
	bx = di + int32(uint32(bw)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bx)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	by = dj + int32(uint32(bx)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(by)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bz = dk + int32(uint32(by)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bz)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bA = dl + int32(uint32(bz)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bA)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bB = dm + int32(uint32(bA)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bB)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bC = dn + int32(uint32(bB)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bC)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	bD = do + int32(uint32(bC)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bD)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bE = dp + int32(uint32(bD)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bE)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	bF = dq + int32(uint32(bE)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bF)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bG = dr + int32(uint32(bF)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bG)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bH = ds + int32(uint32(bG)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bH)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bI = dt + int32(uint32(bH)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bI)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bJ = du + int32(uint32(bI)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bJ)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bK = dv + int32(uint32(bJ)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bK)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dx = dw + int32(uint32(bK)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(w))) = dy ^ dz
	bL = 4
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(v+bL)))
	*(*int32)(unsafe.Add(a, uint32(w+bL))) = dA ^ dB
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(v+d)))
	*(*int32)(unsafe.Add(a, uint32(w+d))) = dC ^ dD
	bM = 12
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(v+bM)))
	*(*int32)(unsafe.Add(a, uint32(w+bM))) = dE ^ dF
	au = 16
	bN = v + au
	bO = w + au
	av = bv - au
	if 15 < uint32(av) {
		bv = av
		v = bN
		w = bO
		goto K
	}
	x = av
	aw = bN
	o = 0
	ax = bO
	goto l
m:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(o+c))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+o))))
	d0 = dY ^ dZ
	*(*uint8)(unsafe.Add(a, uint32(o+ax))) = uint8(d0)
	b5 = 1
	y = o + b5
	b6 = x - b5
	goto n
}
func Fn20619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, br, b, bs, bt, O, bu, c, r, aa, ab, n, bv, bw, bx, by int32
	var bz, bA, bB, aE, D, ac, bC, bD, bE, bF, E, aF, F, bG, ad, bH int32
	var j, s, bI, bJ, bK, ae, bL, bM, aG, o, bN, aH, bO, aI, af, z int32
	var aJ, bP, aK, aL, bQ, aM, aN, aO, e, bR, ag, bS, aP, aQ, ah, bT int32
	var bU, bV, bW, G, aR, P, bX, aS, bY, aT, H, bZ, b0, aU, Q, aV int32
	var aW, ai, b1, b2, b3, b4, I, aX, aY, A, aZ, b5, a0, a1, b6, a2 int32
	var a3, a4, B, a5, b7, d, l, t, R, a6, b8, a7, aj, b9, ca, h int32
	var cb, J, S, ak, cc, cd, ce, cf, K, a8, al, cg, ch, ci, cj, L int32
	var am, ck, cl, T, cm, cn, an, ao, co, ap, cp, a9, U, cq, cr, aq int32
	var ar, as, at, cs, ct, ba, bb, bc, bd, be, cu, cv, bf, V, bg, cw int32
	var cx, u, C, v, w, au, cy, cz, bh, av, cA, cB, cC, cD, W, f int32
	var k, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, bi, cZ, bj, c0, aw, c1, c2, g, i, bk int32
	var X, c3, c4, c5, c6, c7, c8, bl, c9, ax, da, ay, az, p, aA, Y int32
	var db, bm, dc, dd, de, Z, N, q, x, y, df, dg, aB, aC, dh, di int32
	var dj, dk, bn, dl, bo, bp, dm, dn, do, bq int32
	_, _, _, _, _, _, _, _, _ = bD, bU, b2, cd, ch, cw, cB, cR, cT
	aD = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if br != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if 0 < bt {
		goto o
	}
p:
	ax = 0
	if l1 == ax {
		N = l0
		q = l2
		x = b
		y = ax
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if da == 0 {
		N = l0
		q = l2
		x = b
		y = ax
		goto f
	}
	ay = l0
	az = l2
	p = b
	aA = l1
q:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+108))
	db = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if db <= Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = Y + 1
	de = *(*int32)(unsafe.Add(a, uint32(p)+104))
	Z = de + Y*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Z))) = 16
	N = ay
	q = az
	x = p
	y = Y
f:
	df = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if 0 < df {
		goto s
	}
t:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bo)
	if y == bo {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)+108))
	if bp-1 == y {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn != 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)+104))
	bq = do + y*20
w:
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bp
d:
	return
o:
	O = l0 + 136
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	c = bu
	r = aD
	aa = aD
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+7)))
	if bv&1 == 0 {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	by = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if by == 0 {
		F = r
		goto e
	}
	if l1 == 0 {
		F = r
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA&32 == 0 {
		F = r
		goto e
	}
	if r == 0 {
		goto z
	}
	D = r
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bC <= ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = bF + ac*20
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = 82
	F = D
e:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = bG - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ad
	Fn20621(m, l0, bx, ad, 16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	j = F
	s = ad
C:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 <= bI {
		goto D
	}
	if n == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A == 1 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A <= a2 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a4 + A
	B = a4 + 1
g:
	a5 = 0
	Fn20616(m, l0, n, B, a5, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = B
	l = A
	t = a5
	R = B
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 < 0 {
		h = s
		goto j
	}
	if n == 0 {
		h = s
		goto j
	}
	if s == 0 {
		goto H
	}
	aj = s
I:
	b9 = Fn20791(m, l0, l3, a6, aj, n, R)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9
	h = aj
j:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 <= cb {
		goto J
	}
	T = c + 4
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+4)))
	if cn&32 == 0 {
		u = d
		C = l
		v = j
		w = h
		au = T
		goto k
	}
	if l <= 0 {
		aq = d
		ar = l
		as = h
		at = T
		goto l
	}
	an = n + 8
	ao = 1
K:
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = Fn20153(m, l0, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if ap == 0 {
		goto L
	}
M:
	if ap != 0 {
		ba = d
		bb = l
		bc = ap
		bd = h
		be = T
		goto N
	}
	aq = d
	ar = l
	as = h
	at = T
l:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ba = aq
	bb = ar
	bc = ct
	bd = as
	be = at
N:
	if j != 0 {
		V = j
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if cu == 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bf = cv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bf
	V = bf
m:
	bg = 0
	cw = Fn20544(m, b, 87, V, bg, bg, bc, -2)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	u = ba
	C = bb
	v = V
	w = bd
	au = be
k:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bh = cy + (cz + aa)
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cA <= av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av + 1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = cD + av*20
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(W))) = 164
Q:
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cE != 0 {
		goto R
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bi = cX + cY*20
	*(*int32)(unsafe.Add(a, uint32(bi-4))) = f
	cZ = 248
	*(*uint8)(unsafe.Add(a, uint32(bi-19))) = uint8(cZ)
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bj {
		goto S
	}
T:
	if C == 1 {
		goto U
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C <= c2 {
		g = v
		i = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	g = v
	i = w
b:
	if i == 0 {
		goto n
	}
	bk = i ^ -1
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+64))
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+68))
	if c3+c4 < 0 {
		goto V
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(X)+72))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c6+bk<<2))) = c7
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c8 != 0 {
		goto d
	}
	bl = aa + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if bl < c9 {
		c = c + 24
		r = g
		aa = bl
		goto x
	}
	if g != 0 {
		ay = l0
		az = l2
		p = b
		aA = g
		goto q
	}
	goto p
y:
	j = r
	s = 0
	goto C
z:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aE = bB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aE
	D = aE
	goto A
B:
	bD = Fn20127(m, b, 82, l1, D, 0)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		F = D
		goto e
	}
a:
	return
E:
	a9 = c + 4
	U = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if cr&32 != 0 {
		aq = U
		ar = U
		as = s
		at = a9
		goto l
	}
	u = U
	C = U
	v = j
	w = s
	au = a9
	goto k
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	aG = 0
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bN != 0 {
		goto W
	}
	aH = aG
X:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if bO != 0 {
		goto Y
	}
	aI = 0
Z:
	af = bL + base.B2i32(bM == aG) + aH + aI
	z = af + 1
	if af == 0 {
		goto aa
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if af < aM {
		goto ab
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aO + z
	e = aO + 1
i:
	Fn20616(m, l0, ae, e, 0, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if bS == 0 {
		goto ac
	}
	P = ag
ad:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bX == 0 {
		goto ae
	}
	aS = P + e
	Fn20616(m, l0, n, aS, 0, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aT = P + o
	H = aS
af:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if bZ == 0 {
		d = e
		l = o
		t = z
		R = H
		goto h
	}
	if o <= 0 {
		d = e
		l = o
		t = z
		R = H
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if b0 != 0 {
		goto ag
	}
	aU = e
ah:
	Q = 0
ai:
	aV = Q + (aT + e)
	aW = Q + aU
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b1 <= ai {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = b4 + ai*20
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(I))) = 183
ak:
	aY = Q + 1
	if o != aY {
		Q = aY
		goto ai
	}
	d = e
	l = o
	t = z
	R = H
	goto h
W:
	aH = o
	goto X
Y:
	aI = o
	goto Z
aa:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aJ != 0 {
		aL = aJ - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aL)
		bQ = *(*int32)(unsafe.Add(a, uint32(O+aL&255<<2)))
		e = bQ
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = bP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aK
	e = aK
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aM - z
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN + z
	e = aN
	goto i
ac:
	aP = ag + e
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bT <= ah {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = bW + ah*20
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G))) = 128
am:
	P = ag + 1
	goto ad
al:
	bU = Fn20127(m, b, 128, aQ, aP, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto am
ae:
	aT = P
	H = e
	goto af
ag:
	aU = H
	goto ah
aj:
	b2 = Fn20127(m, b, 183, aW, aV, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto ak
F:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aZ != 0 {
		a1 = aZ - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(a1)
		b6 = *(*int32)(unsafe.Add(a, uint32(O+a1&255<<2)))
		B = b6
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a0 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a0
	B = a0
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2 - A
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3 + A
	B = a3
	goto g
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a7 = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a7
	aj = a7
	goto I
J:
	J = t - 1
	S = J + d
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cc <= ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak + 1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = cf + ak*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K))) = 99
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg <= al {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cj + al*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(L))) = 64908
aq:
	if t == 1 {
		goto ar
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t <= cl {
		g = j
		i = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	g = j
	i = h
	goto b
an:
	cd = Fn20127(m, b, 99, d, J, S)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ao
ap:
	ch = Fn20116(m, b, 140, a8, S, d, J)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aq
ar:
	if d == 0 {
		g = j
		i = h
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(am) {
		g = j
		i = h
		goto b
	}
	ck = am + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(O+am<<2))) = d
	g = j
	i = h
	goto b
L:
	if ao < l {
		an = an + 16
		ao = ao + 1
		goto K
	}
	goto M
O:
	V = 0
	goto m
P:
	cB = Fn20127(m, b, 164, 0, u, bh)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto Q
R:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cF&16 == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+356))
	if uint32(cG) <= uint32(f) {
		goto as
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)+348))
	if uint32(cH) <= uint32(f) {
		goto at
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+352))
	if !(uint32(f) < uint32(cJ)) {
		cK = *(*int32)(unsafe.Add(a, uint32(k)+336))
		*(*int32)(unsafe.Add(a, uint32(f))) = cK
		*(*int32)(unsafe.Add(a, uint32(k)+336)) = f
		goto c
	}
as:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+528))
	if cL != 0 {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, _consts[135]))
	if cN != 0 {
		goto av
	}
aw:
	cV = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[cV].(func(*base.Module, int32))(m, f)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto c
at:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	*(*int32)(unsafe.Add(a, uint32(k)+344)) = f
	goto c
au:
	Fn19923(m, k, f)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto c
av:
	cO = *(*int32)(unsafe.Add(a, _consts[137]))
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 25704416
	cS = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = cS - cP
	cT = 25704452
	cU = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = cU - 1
	goto aw
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(c0+bj*20-18))) = uint16(C)
	goto T
U:
	if u == 0 {
		g = v
		i = w
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aw) {
		g = v
		i = w
		goto b
	}
	c1 = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(O+aw<<2))) = u
	g = v
	i = w
	goto b
V:
	Fn20684(m, X, b, bk)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto n
r:
	bm = 0
	dc = Fn20127(m, p, 16, aA, bm, bm)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	N = ay
	q = az
	x = p
	y = dc
	goto f
s:
	dg = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aB = dg + 4
	aC = 0
ax:
	dh = *(*int32)(unsafe.Add(a, uint32(aB)))
	di = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Fn20546(m, N, dh, aC+di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if dk != 0 {
		goto d
	}
	bn = aC + 1
	dl = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if bn < dl {
		aB = aB + 20
		aC = bn
		goto ax
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(x)+108)) = y
	return
v:
	bq = 25704920
	goto w
}
func Fn20777(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var z, ch, c, D, ci, d, cj, aN, t, W, E, u, k, F, X, aO int32
	var aP, ck, o, aQ, h, Y, Z, cl, cm, cn, aR, aS, aT, co, cp, i int32
	var aU, aa, aV, G, aW, ab, H, e, aX, p, aY, cq, cr, cs, ct, cu int32
	var aZ, cv, cw, ac, cx, cy, cz, ad, cA, a0, a1, ae, a2, a3, a4, cB int32
	var a5, af, a6, a7, ag, ah, ai, a8, cC, cD, a9, ba, l, I, bb, cE int32
	var aj, ak, v, al, bc, cF, cG, cH, cI, b, cJ, am, an, cK, bd, J int32
	var cL, K, be, bf, L, bg, bh, bi, bj, bk, bl, bm, ao, bn, bo, bp int32
	var bq, N, br, ap, O, aq, P, ar, bs, cM, q, as, n, f, bt, cN int32
	var bu, j, bv, w, cO, bw, cP, cQ, cR, cS, cT, Q, bx, cU, by, bz int32
	var cV, bA, cW, cX, bB, at, cY, cZ, g, au, av, aw, bC, ax, ay, bD int32
	var bE, x, R, A, bF, az, bG, c0, c1, c2, c3, bH, c4, c5, bI, c6 int32
	var S, bJ, bK, c7, c8, bL, c9, aA, da, db, dc, dd, bM, de, df, dg int32
	var bN, dh, di, aB, bO, bP, bQ, dj, aC, r, B, bR, dk, aD, aE, bS int32
	var bT, bU, aF, aG, bV, bW, bX, dl, bY, bZ, b0, b1, dm, b2, dn, b3 int32
	var C, T, U, b4, b5, do, dp, dq, b6, aH, b7, dr, ds, y, dt, du int32
	var aI int32
	var dv, b8, aJ, b9, aK, ca, cb, aL, dw, cc, dx, cd, ce, cf, V, dy int64
	var aM, cg, s, dz int64
	_, _ = cr, c1
	z = 0
	ch = m.G0
	c = ch - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aN = ci + cj*48
	t = aN + 8
	W = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto q
	}
	G = z
r:
	aW = 0
	if E == aW {
		ak = z
		v = aW
		goto g
	}
	ab = 0
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	if H <= ab {
		l = ab
		goto c
	}
	e = ab
s:
	aX = E + 8 + e<<4
	p = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14068
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cq)
	if p == aY {
		goto e
	}
	cr = Fn20528(m, c+4, p)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if ct != 0 {
		goto e
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if cu&2 != 0 {
		l = e
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aZ != 114 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cx != 168 {
		l = e
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cy != cz {
		l = e
		goto c
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(ac)+32)))
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(ad)
	if ad < 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a0 = cA + ad&65535*12
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+10)))
	if a1&512 != 0 {
		goto u
	}
	af = 0
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a6 == 0 {
		l = e
		goto c
	}
	if af != 0 {
		goto w
	}
	a7 = 23767616
x:
	ag = a6
	ah = a7
y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai == a8 {
		goto z
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[140]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[140]))))
	if cC != cD {
		l = e
		goto c
	}
A:
	a9 = 1
	ag = ag + a9
	ah = ah + a9
	goto y
q:
	F = k
	X = z
B:
	aO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 0 < aO {
		goto C
	}
	aa = X
D:
	aV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aV != 0 {
		F = aV
		X = aa
		goto B
	}
	G = aa
	goto r
C:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+24))
	o = ck
	aQ = aO
	h = X
E:
	Y = o + 10
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	cl = Z & 65471
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if cm != aP {
		i = h
		goto d
	}
	dv = *(*int64)(unsafe.Add(a, uint32(o+32)))
	if dv&l2 != 0 {
		i = h
		goto d
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(o+12))))
	if cn&63487 == 0 {
		i = h
		goto d
	}
	if Z&128 != 0 {
		i = h
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if aR&88 == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT&3 == 0 {
		i = h
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	if co != aP {
		i = h
		goto d
	}
	if aR&24 == 0 {
		goto i
	}
	if aT&2 != 0 {
		i = h
		goto d
	}
i:
	cp = Z | 64
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(cp)
	i = h + 1
d:
	aU = aQ - 1
	if aU != 0 {
		o = o + 48
		aQ = aU
		h = i
		goto E
	}
	aa = i
	goto D
g:
	al = G*24 + v<<3 + 92
	b8 = base.I64_extend_i32_u(al)
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if bc != 0 {
		goto F
	}
	cH = Fn19930(m, b8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	b = cH
G:
	if b == 0 {
		goto H
	}
	if al != 0 {
		goto I
	}
J:
	aJ = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	am = b + G<<2 + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = am + G*12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + v<<3
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+28)))
	if cK&128 == 0 {
		goto j
	}
	bd = W + 8
K:
	J = *(*int32)(unsafe.Add(a, uint32(bd)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(J)+55)))
	if cL&3 != 2 {
		bd = J + 20
		goto K
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J)+50)))
	if K == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bf = 0
	if K != 1 {
		goto L
	}
	ca = aJ
	bn = bf
M:
	bo = 63
	bp = int32(*(*int16)(unsafe.Add(a, uint32(be+bn<<1))))
	if bo <= bp {
		goto N
	}
	bq = bp
O:
	cb = int64(1)<<(uint(base.I64_extend_i32_u(bq))%64) | ca
P:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
j:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == N {
		goto Q
	}
	ap = 0
	O = ap
	aq = ap
	P = k
	ar = ap
R:
	bs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 0 < bs {
		goto S
	}
	bC = O
	ax = aq
	ay = ar
T:
	bD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bD != 0 {
		O = bC
		aq = ax
		P = bD
		ar = ay
		goto R
	}
	bE = ax
	x = ay
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	if 0 < v {
		goto V
	}
	bK = N
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	c8 = c7 & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(c8)
	bL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1024
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(bL)
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	da = Fn20807(m, c9, d, aA)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		goto X
	}
	bM = x & 65535
	de = Fn20822(m, l0, l1, -1, 0, b, bM, c+4, c)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if dg != 0 {
		goto Y
	}
	aB = de
Z:
	if aB != 0 {
		y = aB
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = l1 ^ -1
	dw = *(*int64)(unsafe.Add(a, uint32(d)))
	cc = aL & dw
	if cc == 0 {
		goto aa
	}
ab:
	if bO != 0 {
		goto ac
	}
	aC = 0
	ce = 0
ad:
	cf = 0
	r = aC
	B = aC
ae:
	if aA <= 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = -1
	aD = 0
af:
	aE = *(*int32)(unsafe.Add(a, uint32(dk+aD*12)+8))
	if bR <= aE {
		goto ag
	}
	bW = k
	bX = aE
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	dy = *(*int64)(unsafe.Add(a, uint32(dl+bX*48)+32))
	aM = dy & aL
	if uint64(aM) < uint64(V) {
		goto ai
	}
	cg = V
aj:
	if uint64(cf) < uint64(aM) {
		goto ak
	}
	s = V
al:
	bY = aD + 1
	if bY != aA {
		V = s
		aD = bY
		goto af
	}
	if s == -1 {
		goto k
	}
	bZ = 0
	if s == cc {
		C = bZ
		T = r
		U = B
		goto h
	}
	if s == ce {
		C = bZ
		T = r
		U = B
		goto h
	}
	b0 = 0
	b1 = Fn20822(m, l0, l1, l1|s, b0, b, x&65535, c+4, b0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(d)))
	if dz != l1 {
		C = b1
		T = r
		U = B
		goto h
	}
	b2 = 1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dn != 0 {
		goto am
	}
	b3 = b2
an:
	C = b1
	T = b3
	U = b2
h:
	if C == 0 {
		cf = s
		r = T
		B = U
		goto ae
	}
	y = C
f:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn20821(m, dt, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aI = y
l:
	m.G0 = c + 32
	return aI
m:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(D)+40)))
	bb = int32(uint32(I)>>9) & 1
	if I&128 == 0 {
		goto n
	}
	cE = int32(*(*int16)(unsafe.Add(a, uint32(t)+13)))
	if cE < 0 {
		goto n
	}
	aj = bb | 2
o:
	ak = aj
	v = H
	goto g
c:
	if l != H {
		ak = z
		v = 0
		goto g
	}
	goto m
e:
	ba = e + 1
	if ba != H {
		e = ba
		goto s
	}
	goto m
a:
	return 0
t:
	if aZ != 168 {
		l = e
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cv == cw {
		goto e
	}
	l = e
	goto c
u:
	ae = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn28022(m, ae)
	a = m.M
	a3 = a2 + ae
	if a1&4 != 0 {
		goto ao
	}
	a5 = a3
ap:
	af = a5 + 1
	goto v
ao:
	a4 = 1
	cB = Fn28022(m, a3+a4)
	a = m.M
	a5 = cB + ae + a2 + a4
	goto ap
w:
	a7 = af
	goto x
z:
	if ai != 0 {
		goto A
	}
	goto e
n:
	if I&64 != 0 {
		aj = bb ^ 1
		goto o
	}
	aj = I << 23 >> 31 & 3
	goto o
F:
	cF = Fn19943(m, bc, b8)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	b = cF
	goto G
H:
	Fn19984(m, u, 8397351, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aI = 7
	goto l
I:
	base.MemoryFill(m, b, int32(0), al)
	goto J
L:
	b9 = aJ
	L = be
	bg = bf
aq:
	bh = 63
	bi = int32(*(*int16)(unsafe.Add(a, uint32(L+2))))
	if bh <= bi {
		goto ar
	}
	bj = bi
as:
	bk = 63
	bl = int32(*(*int16)(unsafe.Add(a, uint32(L))))
	if bk <= bl {
		goto at
	}
	bm = bl
au:
	aK = int64(1)<<(uint(base.I64_extend_i32_u(bj))%64) | (int64(1)<<(uint(base.I64_extend_i32_u(bm))%64) | b9)
	ao = bg + 2
	if K&65534 != ao {
		b9 = aK
		L = L + 4
		bg = ao
		goto aq
	}
	if K&1 == 0 {
		cb = aK
		goto P
	}
	ca = aK
	bn = ao
	goto M
ar:
	bj = bh
	goto as
at:
	bm = bk
	goto au
N:
	bq = bo
	goto O
Q:
	br = 0
	bE = br
	x = br
	goto U
S:
	cM = *(*int32)(unsafe.Add(a, uint32(P)+24))
	q = cM
	as = O
	n = aq
	f = ar
av:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(q+10))))
	if bt&64 != 0 {
		goto aw
	}
	au = n
	av = f
ax:
	aw = as + 1
	if aw < bs+O {
		q = q + 48
		as = aw
		n = au
		f = av
		goto av
	}
	bC = aw
	ax = au
	ay = av
	goto T
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(q+24)))
	bu = 12
	j = am + n*bu
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(q+bu))))
	w = bv & 16383
	if w == 1 {
		goto ay
	}
	if w == 64 {
		goto az
	}
	if w&384 != 0 {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(bv)
	if w&60 == 0 {
		g = f
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bx == 176 {
		goto aB
	}
	by = bx
aC:
	bz = by & 255
	if bz != 177 {
		goto aD
	}
	bA = Q
aE:
	cW = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX < 2 {
		g = f
		goto b
	}
	if n < 16 {
		goto aF
	}
	bB = 0
aG:
	at = bB | f
	switch w - 4 {
	case 0:
		goto aH
	default:
		g = at
	case 12:
		goto aI
	}
b:
	au = n + 1
	av = g
	goto ax
ay:
	if 0 <= base.I32_extend16_s(bt) {
		goto aJ
	}
aK:
	cP = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(cP)
	g = f
	goto b
aJ:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n < 32 {
		goto aL
	}
	bw = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO | bw
	goto aK
aL:
	bw = int32(1) << (uint(n) % 32)
	goto aM
az:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+15))))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(cQ)
	g = f
	goto b
aA:
	if w != 256 {
		cS = 72
		*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(cS)
		g = f
		goto b
	}
	cR = 71
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(cR)
	g = f
	goto b
aB:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	by = cU
	goto aC
aD:
	if bz != 139 {
		g = f
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bA = cV
	goto aE
aF:
	bB = int32(1) << (uint(n) % 32)
	goto aG
aH:
	cZ = 32
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(cZ)
	g = at
	goto b
aI:
	cY = 8
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(cY)
	g = at
	goto b
V:
	R = E + 16
	A = N
	bF = v
aN:
	az = *(*int32)(unsafe.Add(a, uint32(R-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14068
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bG
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(c0)
	if az == bG {
		S = A
		goto p
	}
	c1 = Fn20528(m, c+4, az)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if c3 != 0 {
		S = A
		goto p
	}
	bH = an + A<<3
	c4 = int32(*(*int16)(unsafe.Add(a, uint32(az)+32)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bI = 1
	c6 = c5 & bI
	*(*uint8)(unsafe.Add(a, uint32(bH)+4)) = uint8(c6)
	S = A + bI
p:
	bJ = bF - 1
	if bJ != 0 {
		R = R + 16
		A = S
		bF = bJ
		goto aN
	}
	bK = S
	goto W
X:
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn20821(m, dc, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aI = 7
	goto l
Y:
	bN = 0
	dh = Fn20822(m, l0, l1, -1, bN, b, bM, c+4, bN)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aB = dh
	goto Z
aa:
	bP = 0
	if bO == bP {
		y = bP
		goto f
	}
	goto ab
ac:
	bQ = Fn20822(m, l0, l1, -1, 1, b, x&65535, c+4, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bQ != 0 {
		y = bQ
		goto f
	}
	dx = *(*int64)(unsafe.Add(a, uint32(d)))
	cd = dx & aL
	aC = base.B2i32(cd == 0)
	ce = cd
	goto ad
aO:
	b4 = 0
	if B == b4 {
		goto aP
	}
	aH = b4
	b7 = r
aQ:
	if aH|b7 != 0 {
		y = aH
		goto f
	}
	dr = Fn20822(m, l0, l1, l1, 1, b, x&65535, c+4, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	y = dr
	goto f
k:
	goto aO
ag:
	bS = k
	bT = aE
	bU = bR
aR:
	aF = bT - bU
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bV <= aF {
		bS = aG
		bT = aF
		bU = bV
		goto aR
	}
	bW = aG
	bX = aF
	goto ah
ai:
	cg = aM
	goto aj
ak:
	s = cg
	goto al
am:
	b3 = r
	goto an
aP:
	b5 = 0
	do = Fn20822(m, l0, l1, l1, b5, b, x&65535, c+4, b5)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq != 0 {
		goto aS
	}
	b6 = 1
aT:
	aH = do
	b7 = b6
	goto aQ
aS:
	b6 = r
	goto aT
}
func Fn22265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, d, C, g, f, aI, aJ, P, Q, aK, aL, aM, aN, R, aO, cp int32
	var v, S, T, w, cq, aP, aQ, aR, aS, U, V, aT, aU, x, aV, D int32
	var cr, E, F, W, G, aW, aX, cs, ct, aY, aZ, t, e, u, a0, a1 int32
	var c, q, r, a2, b, cu, cv, cw, H, a3, X, Y, a4, cx, a5, cy int32
	var cz, a6, cA, I, a7, cB, a8, Z, J, a9, ba, bb, cC, cD, aa, bc int32
	var cE, s, bd, ab, ac, ad, ae, af, ag, ah, be, ai, aj, cF, bf, bg int32
	var bh, bi, ak, bj, al, h, i, bk, cG, bl, cH, bm, cI, bn, cJ, bo int32
	var cK, bp, cL, bq, cM, br, cN, am, bs, bt, bu, an, ao, bv, bw, y int32
	var bx, by, K, cO, z, bz, bA, bB, j, k, bC, cP, bD, cQ, bE, cR int32
	var bF, cS, bG, cT, bH, cU, bI, cV, bJ, cW, ap, bK, L, aq, ar, bL int32
	var N, bM, bN, bO, as, bP, cX, cY, cZ, c0, c1, bQ, bR, at, au, av int32
	var aw, ax, ay, bS, az, aA, c2, bT, bU, bV, bW, aB, bX, aC, l, n int32
	var bY, c3, bZ, c4, b0, c5, b1, c6, b2, c7, b3, c8, b4, c9, b5, da int32
	var aD, b6, b7, b8, aE, aF, b9, ca, A, cb, cc, O, db, B, cd, ce int32
	var cf, o, p, cg, dc, ch, dd, ci, de, cj, df, ck, dg, cl, dh, cm int32
	var di, cn, dj, aG, co int32
	aH = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+447)))
	if d != 0 {
		goto i
	}
	Fn22232(m, l0, 8592692)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	bQ = c - 4
	bR = 2
	at = (int32(uint32(bQ)>>(uint(bR)%32)) + 1) & 7
	au = q
	av = r
	aw = (f-U)*t - b
	ax = e
	ay = 0
k:
	if at == 0 {
		goto l
	}
	bS = at
	az = au
	aA = av
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2
	bT = 4
	bU = aA + bT
	bV = az + bT
	bW = bS - 1
	if bW != 0 {
		bS = bW
		az = bV
		aA = bU
		goto m
	}
	aB = bU
	bX = c - at<<(uint(bR)%32)
	aC = bV
n:
	if base.B2i32(uint32(bQ) < 28) == 0 {
		goto o
	}
	aE = aC
	aF = aB
p:
	if uint32(ax) <= uint32(b) {
		goto a
	}
	b9 = aF + s
	ca = aE + s
	A = ax - b
	if uint32(c) <= uint32(A) {
		au = ca
		av = b9
		aw = aw - b
		ax = A
		ay = ay + 1
		goto k
	}
	if A&7 != 0 {
		goto q
	}
	cd = ca
	ce = b9
	cf = A
r:
	if 4294967288 < uint32(b-e+b*ay) {
		goto a
	}
	o = cd
	p = ce
	cg = cf
s:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dc)
	ch = 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o+ch))))
	*(*uint8)(unsafe.Add(a, uint32(p+ch))) = uint8(dd)
	ci = 2
	de = int32(*(*uint8)(unsafe.Add(a, uint32(o+ci))))
	*(*uint8)(unsafe.Add(a, uint32(p+ci))) = uint8(de)
	cj = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(o+cj))))
	*(*uint8)(unsafe.Add(a, uint32(p+cj))) = uint8(df)
	ck = 4
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o+ck))))
	*(*uint8)(unsafe.Add(a, uint32(p+ck))) = uint8(dg)
	cl = 5
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(o+cl))))
	*(*uint8)(unsafe.Add(a, uint32(p+cl))) = uint8(dh)
	cm = 6
	di = int32(*(*uint8)(unsafe.Add(a, uint32(o+cm))))
	*(*uint8)(unsafe.Add(a, uint32(p+cm))) = uint8(di)
	cn = 7
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(o+cn))))
	*(*uint8)(unsafe.Add(a, uint32(p+cn))) = uint8(dj)
	aG = 8
	co = cg - aG
	if co != 0 {
		o = o + aG
		p = p + aG
		cg = co
		goto s
	}
	goto a
t:
	Fn22232(m, l0, 8735042)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn22232(m, l0, 8591358)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn22232(m, l0, 8590436)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aI != 0 {
		goto w
	}
x:
	if f == 0 {
		goto u
	}
	P = f * d
	Q = P & 7
	if Q == 0 {
		goto y
	}
	aK = 3
	aL = 7
	if uint32(aL) < uint32(d) {
		goto z
	}
	aM = int32(uint32(P+aL) >> (uint(aK) % 32))
A:
	aN = 1
	R = l1 + aM - aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+226)))
	if cp&aN != 0 {
		v = R
		S = aO
		T = int32(255) << (uint(Q) % 32)
		goto f
	}
	v = R
	S = aO
	T = int32(base.Ui32(int32(255)) >> (uint(Q) % 32))
f:
	w = C + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if cq == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if aP&2 == 0 {
		goto c
	}
	if 5 < uint32(g) {
		goto c
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
c:
	bN = 3
	bO = 7
	if uint32(bO) < uint32(d) {
		goto D
	}
	as = int32(uint32(P+bO) >> (uint(bN) % 32))
E:
	if as == 0 {
		goto g
	}
	base.MemoryCopy(m, l1, w, as)
g:
	if v == 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	cX = (S^bP)&T ^ bP
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cX)
	goto a
w:
	if 8 <= uint32(d) {
		goto F
	}
	aJ = int32(uint32(f*d+7) >> 3)
G:
	if aJ != aI {
		goto v
	}
	goto x
F:
	aJ = f * int32(uint32(d)>>3)
	goto G
y:
	v = aH
	S = aH
	T = 0
	goto f
z:
	aM = f * int32(uint32(d)>>(uint(aK)%32))
	goto A
h:
	aS = 1
	U = aR << (uint(int32(uint32(g+aS)>>(uint(aS)%32))^3) % 32)
	V = U & 7
	if uint32(f) <= uint32(V) {
		goto a
	}
	if uint32(d) <= 7 {
		goto H
	}
	if d&7 != 0 {
		goto t
	}
	t = int32(uint32(d) >> 3)
	e = t * (f - V)
	u = V * t
	if l2 != 0 {
		goto I
	}
	c = t
J:
	q = w + u
	r = l1 + u
	a2 = 1
	b = t << (uint(int32(uint32(g^6)>>(uint(a2)%32))) % 32)
	switch c - a2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	if 15 < uint32(c) {
		goto d
	}
	if r&1 != 0 {
		goto d
	}
	if int32(int64(q|c)|int64(b))&1 != 0 {
		goto d
	}
	s = b - c
	if int32(int64(q|r|c)|int64(b))&2 == 0 {
		goto j
	}
	bd = c - 2
	ab = 1
	ac = (int32(uint32(bd)>>(uint(ab)%32)) + ab) & 7
	ad = q
	ae = r
	af = (f-U)*t - b
	ag = e
	ah = 0
N:
	if ac == 0 {
		goto O
	}
	be = ac
	ai = ad
	aj = ae
P:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(cF)
	bf = 2
	bg = aj + bf
	bh = ai + bf
	bi = be - 1
	if bi != 0 {
		be = bi
		ai = bh
		aj = bg
		goto P
	}
	ak = bg
	bj = c - ac<<(uint(ab)%32)
	al = bh
Q:
	if base.B2i32(uint32(bd) < 14) == 0 {
		goto R
	}
	an = al
	ao = ak
S:
	if uint32(ag) <= uint32(b) {
		goto a
	}
	bv = ao + s
	bw = an + s
	y = ag - b
	if uint32(c) <= uint32(y) {
		ad = bw
		ae = bv
		af = af - b
		ag = y
		ah = ah + 1
		goto N
	}
	if y&7 != 0 {
		goto T
	}
	bz = bw
	bA = bv
	bB = y
U:
	if 4294967288 < uint32(b-e+b*ah) {
		goto a
	}
	j = bz
	k = bA
	bC = bB
V:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cP)
	bD = 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+bD))))
	*(*uint8)(unsafe.Add(a, uint32(k+bD))) = uint8(cQ)
	bE = 2
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j+bE))))
	*(*uint8)(unsafe.Add(a, uint32(k+bE))) = uint8(cR)
	bF = 3
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j+bF))))
	*(*uint8)(unsafe.Add(a, uint32(k+bF))) = uint8(cS)
	bG = 4
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j+bG))))
	*(*uint8)(unsafe.Add(a, uint32(k+bG))) = uint8(cT)
	bH = 5
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(j+bH))))
	*(*uint8)(unsafe.Add(a, uint32(k+bH))) = uint8(cU)
	bI = 6
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j+bI))))
	*(*uint8)(unsafe.Add(a, uint32(k+bI))) = uint8(cV)
	bJ = 7
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(k+bJ))) = uint8(cW)
	ap = 8
	bK = bC - ap
	if bK != 0 {
		j = j + ap
		k = k + ap
		bC = bK
		goto V
	}
	goto a
C:
	aQ = 1
	if g&aQ == 0 {
		goto c
	}
	aR = aQ
	goto h
B:
	aR = g & 1
	goto h
H:
	aT = 2
	if d == aT {
		goto W
	}
	aU = aT
X:
	if d != 1 {
		goto Y
	}
	x = 0
Z:
	aV = base.I32_div_u_s(int32(8), d)
	if aP&65536 != 0 {
		goto aa
	}
	if l2 != 0 {
		D = x*12 + g<<1&508 + 23811604
		goto e
	}
	D = x*24 + g<<2 + 23811496
e:
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	E = cr
	F = l1
	W = f
	G = w
ab:
	aW = E & 255
	if aW != 0 {
		goto ac
	}
ad:
	if uint32(W) <= uint32(aV) {
		goto g
	}
	aZ = 1
	E = base.I32_rotl(E, int32(24))
	F = F + aZ
	W = W - aV
	G = G + aZ
	goto ab
W:
	aU = 1
	goto X
Y:
	x = aU
	goto Z
aa:
	if l2 != 0 {
		D = x*12 + g<<1&508 + 23811568
		goto e
	}
	D = x*24 + g<<2 + 23811424
	goto e
ac:
	if aW != 255 {
		goto ae
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aY = ct
af:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aY)
	goto ad
ae:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aY = E&(aX^cs) ^ aX
	goto af
I:
	a0 = t << (uint(int32(uint32(6-g)>>1)) % 32)
	if uint32(a0) < uint32(e) {
		goto ag
	}
	a1 = e
ah:
	c = a1
	goto J
ag:
	a1 = a0
	goto ah
L:
	Z = e
	J = u
ai:
	a9 = l1 + J
	ba = J + C
	bb = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ba+bb))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ba+2))))
	*(*uint8)(unsafe.Add(a, uint32(a9+bb))) = uint8(cD)
	if uint32(Z) <= uint32(b) {
		goto a
	}
	aa = int32(int64(b) + int64(J))
	bc = Z - b
	if 1 < uint32(bc) {
		Z = bc
		J = aa
		goto ai
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aa+C+1))))
	*(*uint8)(unsafe.Add(a, uint32(l1+aa))) = uint8(cE)
	return
K:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cA)
	if uint32(e) <= uint32(b) {
		goto a
	}
	I = int32(int64(b) + int64(u))
	a7 = e
aj:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(I+w))))
	*(*uint8)(unsafe.Add(a, uint32(l1+I))) = uint8(cB)
	a8 = a7 - b
	if uint32(b) < uint32(a8) {
		I = int32(int64(b) + int64(I))
		a7 = a8
		goto aj
	}
	goto a
M:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(cw)
	if uint32(e) <= uint32(b) {
		goto a
	}
	H = int32(int64(b) + int64(u))
	a3 = e
ak:
	X = l1 + H
	Y = H + C
	a4 = 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(Y+a4))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cx)
	a5 = 2
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y+a5))))
	*(*uint8)(unsafe.Add(a, uint32(X+a4))) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y+3))))
	*(*uint8)(unsafe.Add(a, uint32(X+a5))) = uint8(cz)
	a6 = a3 - b
	if uint32(b) < uint32(a6) {
		H = int32(int64(b) + int64(H))
		a3 = a6
		goto ak
	}
	goto a
d:
	if c != 0 {
		goto al
	}
am:
	if uint32(e) <= uint32(b) {
		goto a
	}
	L = int32(int64(b) + int64(u))
	aq = e
	ar = c
an:
	bL = 0 - b + aq
	if uint32(ar) < uint32(bL) {
		goto ao
	}
	N = bL
ap:
	if N != 0 {
		goto aq
	}
ar:
	bM = aq - b
	if uint32(b) < uint32(bM) {
		L = int32(int64(b) + int64(L))
		aq = bM
		ar = N
		goto an
	}
	goto a
O:
	ak = ae
	bj = c
	al = ad
	goto Q
R:
	h = al
	i = ak
	bk = bj
as:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cG)
	bl = 2
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(h+bl))))
	*(*uint16)(unsafe.Add(a, uint32(i+bl))) = uint16(cH)
	bm = 4
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(h+bm))))
	*(*uint16)(unsafe.Add(a, uint32(i+bm))) = uint16(cI)
	bn = 6
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(h+bn))))
	*(*uint16)(unsafe.Add(a, uint32(i+bn))) = uint16(cJ)
	bo = 8
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(h+bo))))
	*(*uint16)(unsafe.Add(a, uint32(i+bo))) = uint16(cK)
	bp = 10
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(h+bp))))
	*(*uint16)(unsafe.Add(a, uint32(i+bp))) = uint16(cL)
	bq = 12
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(h+bq))))
	*(*uint16)(unsafe.Add(a, uint32(i+bq))) = uint16(cM)
	br = 14
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(h+br))))
	*(*uint16)(unsafe.Add(a, uint32(i+br))) = uint16(cN)
	am = 16
	bs = i + am
	bt = h + am
	bu = bk - am
	if bu != 0 {
		h = bt
		i = bs
		bk = bu
		goto as
	}
	an = bt
	ao = bs
	goto S
T:
	bx = ao + s
	by = an + s
	K = 0
at:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(by+K))))
	*(*uint8)(unsafe.Add(a, uint32(K+bx))) = uint8(cO)
	z = K + 1
	if af&7 != z {
		K = z
		goto at
	}
	bz = by + z
	bA = z + bx
	bB = y - z
	goto U
al:
	base.MemoryCopy(m, r, q, c)
	goto am
ao:
	N = ar
	goto ap
aq:
	base.MemoryCopy(m, l1+L, L+w, N)
	goto ar
D:
	as = f * int32(uint32(d)>>(uint(bN)%32))
	goto E
b:
	return
l:
	aB = av
	bX = c
	aC = au
	goto n
o:
	l = aC
	n = aB
	bY = bX
au:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	bZ = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(l+bZ)))
	*(*int32)(unsafe.Add(a, uint32(n+bZ))) = c4
	b0 = 8
	c5 = *(*int32)(unsafe.Add(a, uint32(l+b0)))
	*(*int32)(unsafe.Add(a, uint32(n+b0))) = c5
	b1 = 12
	c6 = *(*int32)(unsafe.Add(a, uint32(l+b1)))
	*(*int32)(unsafe.Add(a, uint32(n+b1))) = c6
	b2 = 16
	c7 = *(*int32)(unsafe.Add(a, uint32(l+b2)))
	*(*int32)(unsafe.Add(a, uint32(n+b2))) = c7
	b3 = 20
	c8 = *(*int32)(unsafe.Add(a, uint32(l+b3)))
	*(*int32)(unsafe.Add(a, uint32(n+b3))) = c8
	b4 = 24
	c9 = *(*int32)(unsafe.Add(a, uint32(l+b4)))
	*(*int32)(unsafe.Add(a, uint32(n+b4))) = c9
	b5 = 28
	da = *(*int32)(unsafe.Add(a, uint32(l+b5)))
	*(*int32)(unsafe.Add(a, uint32(n+b5))) = da
	aD = 32
	b6 = n + aD
	b7 = l + aD
	b8 = bY - aD
	if b8 != 0 {
		l = b7
		n = b6
		bY = b8
		goto au
	}
	aE = b7
	aF = b6
	goto p
q:
	cb = aF + s
	cc = aE + s
	O = 0
av:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(cc+O))))
	*(*uint8)(unsafe.Add(a, uint32(O+cb))) = uint8(db)
	B = O + 1
	if aw&7 != B {
		O = B
		goto av
	}
	cd = cc + B
	ce = B + cb
	cf = A - B
	goto r
}
func Fn22308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aP, b, ac, aQ, f, ad, k, t, ae, u, af, v, F, ag, ah int32
	var ai, G, aj, l, n, g, H, w, ak, I, J, o, K, x, L, N int32
	var al, aR, aS, am, p, O, an, q, ao, P, ap, y, aT, aq, aU, h int32
	var ar, z, Q, R, as, at, au, av, A, S, r, T, aw, ax, U, B int32
	var V, ay, s, az, W, aA, X, aV, aW, c, d, i, C, Y, Z, D int32
	var aB, aC, aD, aX, j, aE, aF, aG, aH, aI, aJ, aK, E, aL, aM, aN int32
	var aO, aY, aZ, aa int32
	var ab int64
	e = 0
	aP = m.G0
	b = aP - 256
	m.G0 = b
	if l1 != 0 {
		goto m
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aQ)
	aa = e
c:
	m.G0 = b + 256
	return aa
a:
	L = 0
	N = base.B2i32(x != L) & K
	*(*uint8)(unsafe.Add(a, uint32(I-N))) = uint8(L)
	al = x - N
	if al == L {
		aa = e
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aR != 0 {
		goto n
	}
	if o != 0 {
		goto o
	}
	am = 32
p:
	if N != 0 {
		goto q
	}
	p = o
r:
	if p == 0 {
		goto d
	}
	if b != 0 {
		goto s
	}
t:
	aq = 0
	aU = m.G0
	h = aU - 32
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(h))) = ab
	ar = p >> 31
	z = p ^ ar - ar
	Q = aq
	R = h + 23
	as = 1
	at = aq
u:
	au = 0
	if base.B2i32(z == au)&base.B2i32(as <= Q) == au {
		goto v
	}
	r = R
	T = at
w:
	if 0 <= p {
		U = r
		B = T
		goto e
	}
	if uint32(r) <= uint32(h) {
		U = r
		B = T
		goto e
	}
	aw = 45
	ax = r - 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(aw)
	U = ax
	B = aw
e:
	V = b + 32
	if V != 0 {
		goto x
	}
y:
	aW = m.G0
	c = aW - 192
	m.G0 = c
	d = 0
	i = 9270273
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C != 0 {
		goto A
	}
	aM = d
B:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+c))) = uint8(aN)
	if l0 == aN {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if aO == 0 {
		goto f
	}
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
h:
	m.G0 = c + 192
d:
	aa = al
	goto c
C:
	f = l2
	ad = l1
	k = e
	t = ac
	ae = 1
	u = e
D:
	af = 255
	v = t & af
	F = base.B2i32(uint32(v) < 161) & base.B2i32(uint32((t-127)&af) < 162)
	if F == 0 {
		goto E
	}
	if ae == 0 {
		goto F
	}
	if k != 0 {
		goto G
	}
	aj = v
H:
	l = f
	n = aj
	g = u
	H = 1
i:
	w = ad + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ak == 0 {
		I = l
		J = w
		o = n
		K = F
		x = g
		goto a
	}
	if uint32(g) < 79 {
		f = l
		ad = w
		k = n
		t = ak
		ae = H
		u = g
		goto D
	}
	I = l
	J = w
	o = n
	K = F
	x = g
	goto a
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac != 0 {
		goto C
	}
	I = l2
	J = l1
	o = e
	K = 1
	x = e
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(t)
	ag = 1
	l = f + ag
	n = k
	g = u + ag
	H = 0
	goto i
F:
	ah = 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ah)
	if v == ah {
		goto I
	}
	ai = v
J:
	G = 1
	l = f + G
	n = ai
	g = u + G
	H = G
	goto i
I:
	ai = k
	goto J
G:
	aj = k
	goto H
n:
	Fn22234(m, l0, 8910008)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto d
	}
g:
	return 0
o:
	am = o
	goto p
q:
	p = am
	goto r
s:
	O = 0
	if l1 == O {
		y = O
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an == 0 {
		y = O
		goto b
	}
	q = 0
	ao = an
K:
	*(*uint8)(unsafe.Add(a, uint32(q+b))) = uint8(ao)
	P = q + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q+(l1+1)))))
	if ap == 0 {
		y = P
		goto b
	}
	if uint32(q) < 30 {
		q = P
		ao = ap
		goto K
	}
	y = P
b:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(y+b))) = uint8(aT)
	goto t
v:
	av = 1
	A = R - av
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[141]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(S)
	if uint32(h) < uint32(A) {
		z = int32(uint32(z) >> 4)
		Q = Q + av
		R = A
		as = 2
		at = S
		goto u
	}
	r = A
	T = S
	goto w
x:
	ay = 0
	if B == ay {
		X = ay
		goto j
	}
	s = 0
	az = B
L:
	*(*uint8)(unsafe.Add(a, uint32(s+V))) = uint8(az)
	W = s + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s+(U+1)))))
	if aA == 0 {
		X = W
		goto j
	}
	if uint32(s) < 30 {
		s = W
		az = aA
		goto L
	}
	X = W
j:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(X+V))) = uint8(aV)
	goto y
A:
	if b == 0 {
		Z = C
		goto k
	}
	if C != 64 {
		Z = C
		goto k
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if Y != 0 {
		goto M
	}
	Z = 64
k:
	aI = i
	aJ = Z
N:
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(aJ)
	aK = 1
	E = d + aK
	aL = aI + aK
O:
	if uint32(E) < 191 {
		d = E
		i = aL
		goto z
	}
	aM = E
	goto B
M:
	D = -1
	aB = b - 32
P:
	aC = D + 1
	aD = aB + 32
	if D == 8 {
		goto Q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[142]))))
	if aX != Y {
		D = aC
		aB = aD
		goto P
	}
Q:
	if 7 < uint32(aC) {
		aI = i + 1
		aJ = Y
		goto N
	}
	j = 0
R:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j+aD))))
	if aE == 0 {
		goto l
	}
	if 31 < uint32(j) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(j+(d+c)))) = uint8(aE)
	aF = 191
	aG = j + 1
	if d+aG != aF {
		j = aG
		goto R
	}
	aH = aF
S:
	E = aH
	aL = i + 2
	goto O
T:
	aH = j + d
	goto S
l:
	goto T
f:
	Fn22235(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	goto h
	goto h
}
func Fn23542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, ef, U, eg, b, V, eh, ei, ej, ek, bM, bN, W, bO, ax, el int32
	var ay, az, em, en, bP, f, e, aA, eo, ep, eq, A, B, aB, h, i int32
	var o, bQ, p, bR, j, bS, bT, er, es, aC, aD, et, X, bU, bV, aE int32
	var bW, bX, bY, aF, bZ, eu, aG, Y, b0, b1, aH, b2, b3, b4, q, ev int32
	var b5, aI, ew, C, ex, aJ, aK, b6, b7, aL, b8, aM, b9, ca, cb, cc int32
	var cd, D, ce, cf, c, ey, ez, eA, cg, Z, ch, eB, eC, E, eD, aN int32
	var ci, aa, eE, eF, eG, eH, eI, eJ, cj, ab, ck, eK, eL, eM, cl, cm int32
	var cn, aO, eN, co, cp, eO, eP, cq, eQ, eR, eS, cr, aP, aQ, cs, ct int32
	var eT, eU, eV, cu, eW, eX, eY, cv, cw, ac, aR, cx, eZ, cy, aS, cz int32
	var cA, F, e0, cB, k, ad, cC, G, e1, ae, cD, aT, H, af, e2, e3 int32
	var aU, e4, ag, cE, cF, aV, cG, cH, cI, cJ, cK, cL, cM, r, e5, cN int32
	var cO, I, aW, e6, s, e7, cP, aX, ah, cQ, cR, aY, cS, cT, cU, aZ int32
	var cV, a0, a1, e8, e9, fa, fb, fc, fd, t, cW, ai, cX, a2, a3, cY int32
	var cZ, c0, fe, d, c1, c2, c3, c4, a4, ff, a5, a6, aj, c5, c6, c7 int32
	var u, fg, a7, ak, a8, c8, c9, J, al, a9, fh, fi, da, fj, db, dc int32
	var fk, dd, ba, bb, de, df, fl, dg, fm, fn, fo, dh, fp, fq, fr, bc int32
	var am, bd, be, fs, an, ft, bf, fu, K, di, bg, dj, fv, bh, ao, bi int32
	var dk, dl, dm, v, fw, dn, bj, fx, L, fy, bk, bl, do, dp, bm, dq int32
	var bn, dr, ds, dt, du, dv, N, dw, dx, fz, fA, fB, fC, fD, fE, fF int32
	var fG, bo, l, w, ap, fH, aq, fI, fJ, fK, fL, fM, x, fN, dy, O int32
	var dz, dA, fO, fP, dB, bp, dC, y, P, bq, ar, fQ, fR, dD, dE, n int32
	var dF, fS, fT, br, bs, fU, as, dG, dH, bt, dI, dJ, dK, bu, dL, fV int32
	var bv, at, dM, dN, bw, dO, dP, dQ, z, fW, dR, bx, fX, Q, fY, by int32
	var bz, dS, dT, bA, dU, bB, dV, dW, dX, dY, dZ, R, d0, d1, d2, fZ int32
	var f0, f1, bC, au, d3, f2, d4, d5, bD, d6, bE, d7, d8, av, f3, f4 int32
	var f5, aw, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bF, gh, d9 int32
	var gi, gj, gk, gl, gm, bG, ea, eb, bH, gn, gp, gq, S int32
	var ec, ed int64
	var T, gr, ee, bI, bJ, bK, bL float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eR, eX, e8, fc, fn, fq, fA, fC, fE, fQ, f7, f9, gb, gd, gf, gk
	g = 0
	ef = m.G0
	U = ef - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = g
	eg = m.G0
	b = eg - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	V = U + 12
	eh = *(*int32)(unsafe.Add(a, uint32(V)))
	if g < eh {
		goto u
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if ej != 0 {
		goto v
	}
	bM = 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if uint32(bN) <= uint32(bM) {
		goto w
	}
	W = bN
x:
	ec = base.I64_extend_i32_u(W) * 96
	if base.I32_wrap_i64(int64(uint64(ec)>>32)) != 0 {
		goto y
	}
	bO = base.I32_wrap_i64(ec) | 8
z:
	ax = Fn25472(m, bO)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ax != 0 {
		goto A
	}
	f = g
B:
	e = l0 + 112
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+8)))
	ep = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23990908
	A = l0 + 120
	B = g
	aB = aA
	h = eq
	i = ep + eo
l:
	o = B + 1
	bQ = o << 4
	p = aB + bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bR - i
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if i != bR {
		goto C
	}
D:
	c = h + j
	if bS == 1 {
		goto E
	}
	if bS&-2 == 2 {
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(cg+B<<4+42))))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+bQ)+12))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(p)+10)))
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 24309316
	if o < ch {
		goto G
	}
	E = o
H:
	eD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(eD)
	aN = f + Z*96
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ci == 0 {
		goto i
	}
	aa = Fn26443(m, ci, o)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if aa == 0 {
		goto i
	}
	eF = Fn12170(m, aa, 23897672, 23907780, 0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	eH = *(*int32)(unsafe.Add(a, uint32(aa)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+28))
	m.T0[eI].(func(*base.Module, int32, int32, int32, int32))(m, aa, l1, aN, b+260)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cj != c {
		aw = cj
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
c:
	f9 = Fn26714(m, b+196)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
I:
	bG = 0
	if f == bG {
		S = bG
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if ea != 0 {
		goto J
	}
m:
	Fn24939(m, f-8)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	S = bG
d:
	m.G0 = b + 304
	m.G0 = U + 16
	return S
u:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ei
	S = g
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(V))) = 65804
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ek
	S = g
	goto d
w:
	W = bM
	goto x
y:
	bO = -1
	goto z
a:
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = W
	ay = ax + 8
	az = ay
K:
	em = Fn23241(m, az)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bP = 96
	if em+bP != ay+W*96 {
		az = az + bP
		goto K
	}
	f = ay
	goto B
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	goto I
C:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bT&1 != 0 {
		goto M
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = base.I32_extend16_s(bT)
	if aC&2 != 0 {
		goto N
	}
	aD = es
O:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC < 0 {
		goto P
	}
	X = aC >> 5
Q:
	if h < X {
		goto R
	}
	bU = X
S:
	bV = 0
	if bV <= h {
		goto T
	}
	aE = bV
U:
	bW = X - aE
	if j < bW {
		goto V
	}
	bX = bW
W:
	bY = 0
	if bY <= j {
		goto X
	}
	aF = bY
Y:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if bZ&1 != 0 {
		D = 255
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aG = base.I32_extend16_s(bZ)
	if aG < 0 {
		goto Z
	}
	Y = aG >> 5
aa:
	if i < Y {
		goto ab
	}
	b0 = Y
ac:
	b1 = 0
	if b1 <= i {
		goto ad
	}
	aH = b1
ae:
	b2 = Y - aH
	if j < b2 {
		goto af
	}
	b3 = b2
ag:
	b4 = 0
	if b4 <= j {
		goto ah
	}
	q = b4
ai:
	if aD == 0 {
		goto aj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b5 = aE << 1
	aI = aD + b5
	if aF < 0 {
		goto ak
	}
	C = aF
al:
	ex = base.B2i32(q < C)
	aJ = base.B2i32(C < q) - ex
	if q < C {
		goto am
	}
	aK = C
an:
	if aK <= 0 {
		D = aJ
		goto e
	}
	if aG&2 != 0 {
		goto ao
	}
	b6 = ev
ap:
	b7 = aH<<1 + b6
	if b7 == aI {
		D = aJ
		goto e
	}
	aL = b7
	b8 = aK + 1
	aM = aI
aq:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if b9 == ca {
		goto ar
	}
	D = int32(uint32(b9-ca)>>15) | 1
e:
	ce = base.I32_extend8_s(D)
as:
	cf = ce
at:
	if cf != 0 {
		goto L
	}
	goto D
M:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	cf = (er ^ -1) & 1
	goto at
N:
	aD = l1 + 6
	goto O
P:
	X = et
	goto Q
R:
	bU = h
	goto S
T:
	aE = bU
	goto U
V:
	bX = j
	goto W
X:
	aF = bX
	goto Y
Z:
	Y = eu
	goto aa
ab:
	b0 = i
	goto ac
ad:
	aH = b0
	goto ae
af:
	b3 = j
	goto ag
ah:
	q = b3
	goto ai
aj:
	ce = base.I32_extend8_s(base.B2i32(q != 0))
	goto as
ak:
	ew = Fn26959(m, aI+b5)
	a = m.M
	C = ew
	goto al
am:
	aK = q
	goto an
ao:
	b6 = l0 + 126
	goto ap
ar:
	cb = 2
	cc = 1
	cd = b8 - cc
	if cc < cd {
		aL = aL + cb
		b8 = cd
		aM = aM + cb
		goto aq
	}
	D = aJ
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	S = f
	goto d
F:
	ey = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	B = o
	aB = eA
	h = c
	i = ey + ez
	goto l
G:
	E = ch
	goto H
k:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d9 = gh + E<<4
	gi = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(d9)+8)))
	gk = Fn26714(m, b+196)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	B = E
	aB = gm
	h = bF
	i = gi + gj
	goto l
au:
	gb = Fn26714(m, b+4)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = Fn26714(m, b+68)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = Fn26714(m, b+132)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	bF = I
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	f7 = Fn26714(m, b+132)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto c
j:
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z < f6 {
		bF = aw
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z + 1
	bF = aw
	goto k
i:
	if uint32(eC-5) < 2 {
		goto av
	}
	ab = 0
aw:
	if ab != 0 {
		goto ax
	}
ay:
	eM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 24309316
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	cm = E + 1
	cn = 4
	aO = cl + cm<<(uint(cn)%32)
	eN = *(*int32)(unsafe.Add(a, uint32(aO)))
	co = E << (uint(cn) % 32)
	cp = cl + co
	eO = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+8)))
	cq = eO + eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eR = Fn26753(m, b+132, A, cq, eQ-cq)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eN&-5 != 1 {
		goto az
	}
aA:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	if 32 <= uint32(ac) {
		goto aB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cN < 0 {
		goto aC
	}
	cO = cN >> 5
aD:
	I = cO
aE:
	if I < 0 {
		goto f
	}
	aW = I - c
	e6 = m.G0
	s = e6 - 16
	m.G0 = s
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aX = base.I32_extend16_s(cP)
	if aX < 0 {
		goto aF
	}
	ah = aX >> 5
aG:
	if c < ah {
		goto aH
	}
	cQ = ah
aI:
	cR = 0
	if cR <= c {
		goto aJ
	}
	aY = cR
aK:
	if cP&17 == 0 {
		goto aL
	}
aM:
	a0 = -2
	a1 = l1 + 6
n:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a1 + aY<<1
	e8 = Fn26703(m, b+68, 0, s+12, a0)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e9
	m.G0 = s + 16
	fa = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(fa)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	fb = 123
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(fb)
	fc = Fn26695(m, b+4, b+272, 0, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	t = b + 272
	cW = 16
	ai = Z
	cX = 0
	a2 = t
aN:
	a3 = 10
	cY = base.I32_div_u_s(ai, a3)
	cZ = ai - cY*a3
	if cZ < a3 {
		goto aO
	}
	c0 = 55
aP:
	fe = c0 + cZ
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(fe)
	d = cX + 1
	c1 = a2 + 2
	if uint32(ai) < 10 {
		goto aQ
	}
	if d < cW {
		ai = cY
		cX = d
		a2 = c1
		goto aN
	}
aQ:
	if 0 <= d {
		u = d
		goto o
	}
	c2 = 0 - d
	if c2&7 != 0 {
		goto aR
	}
	a6 = d
aS:
	if uint32(c2-1) < 7 {
		u = 0
		goto o
	}
	aj = t + a6<<1
	c5 = a6
aT:
	ed = 13511005043687472
	*(*int64)(unsafe.Add(a, uint32(aj))) = ed
	c6 = 8
	*(*int64)(unsafe.Add(a, uint32(aj+c6))) = ed
	c7 = c5 + c6
	if c7 != 0 {
		aj = aj + 16
		c5 = c7
		goto aT
	}
	u = 0
o:
	if u < cW {
		goto aU
	}
aV:
	if uint32(u) < 2 {
		goto p
	}
	a7 = t + u<<1
	ak = 0
	if ak <= d {
		goto aW
	}
	a8 = ak
aX:
	c8 = 1
	c9 = int32(uint32(a8) >> (uint(c8) % 32))
	if c9 != c8 {
		goto aY
	}
	bb = ak
aZ:
	de = 1
	df = a7 + (bb^-1)<<(uint(de)%32)
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	dg = t + bb<<(uint(de)%32)
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	*(*uint16)(unsafe.Add(a, uint32(df))) = uint16(fm)
	*(*uint16)(unsafe.Add(a, uint32(dg))) = uint16(fl)
p:
	fn = Fn26695(m, b+4, b+272, 0, -1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	dh = b + 272
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	fp = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(fp)
	fq = Fn26695(m, b+4, dh, 0, 1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bc = int32(*(*int16)(unsafe.Add(a, uint32(b)+72)))
	am = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if am&1 != 0 {
		goto a0
	}
	bd = b + 68
	be = 0
	fs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bc < be {
		goto a1
	}
	an = bc >> 5
a2:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am&2 != 0 {
		goto a3
	}
	bf = ft
a4:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am < 0 {
		goto a5
	}
	K = am >> 5
a6:
	di = 0
	if di < K {
		goto a7
	}
	bg = di
a8:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	if dj&1 != 0 {
		N = 255
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bh = base.I32_extend16_s(dj)
	if bh < 0 {
		goto a9
	}
	ao = bh >> 5
ba:
	if be < ao {
		goto bb
	}
	bi = ao
bc:
	dk = ao - bi
	if an < dk {
		goto bd
	}
	dl = dk
be:
	dm = 0
	if dm <= an {
		goto bf
	}
	v = dm
bg:
	if bf == 0 {
		goto bh
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	dn = K & (K >> 31) << 1
	bj = bf + dn
	if bg < 0 {
		goto bi
	}
	L = bg
bj:
	fy = base.B2i32(v < L)
	bk = base.B2i32(L < v) - fy
	if v < L {
		goto bk
	}
	bl = L
bl:
	if bl <= 0 {
		N = bk
		goto g
	}
	if bh&2 != 0 {
		goto bm
	}
	do = fw
bn:
	dp = bi<<1 + do
	if dp == bj {
		N = bk
		goto g
	}
	bm = dp
	dq = bl + 1
	bn = bj
bo:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if dr == ds {
		goto bp
	}
	N = int32(uint32(dr-ds)>>15) | 1
g:
	dw = base.I32_extend8_s(N)
bq:
	dx = dw
br:
	if dx == 0 {
		goto au
	}
	Fn23258(m, aN, b+68)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = Fn26714(m, b+4)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = Fn26714(m, b+68)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = Fn26714(m, b+132)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	aw = I
	goto j
q:
	if ab == 2 {
		goto bs
	}
	if uint32(ab-3) <= 2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 5
	goto c
av:
	ab = eB
	goto aw
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ck == 0 {
		goto q
	}
	eK = Fn26443(m, ck, o)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		goto q
	}
	goto ay
az:
	cr = cm
	aP = aO
	aQ = co + 36
bu:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ct = cs + aQ
	eT = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+8)))
	cu = eU + eV
	eW = *(*int32)(unsafe.Add(a, uint32(ct)))
	eX = Fn26753(m, b+132, A, cu, eW-cu)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cv = 1
	cw = cr + cv
	if eT&-5 != cv {
		cr = cw
		aP = cs + cw<<4
		aQ = aQ + 16
		goto bu
	}
	goto aA
aB:
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	cx = aR >> 5
	if c < 0 {
		goto bv
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR < 0 {
		goto bw
	}
	aS = cx
bx:
	if c < aS {
		goto by
	}
	cz = aS
bz:
	cA = cy
	F = cz
bA:
	if ac&1 != 0 {
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cB = base.I32_extend16_s(ac)
	if cB < 0 {
		goto bB
	}
	k = cB >> 5
bC:
	if k < 0 {
		goto f
	}
	ad = k & (k >> 31)
	cC = k - ad
	if uint32(k) < uint32(cC) {
		goto bD
	}
	G = cC
bE:
	if G == 0 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ac&2 != 0 {
		goto bF
	}
	ae = e1
bG:
	if aR < 0 {
		goto bH
	}
	cD = cx
bI:
	aT = cD - F
	H = -1
	if G == 0 {
		r = H
		goto b
	}
	if ad < 0 {
		r = H
		goto b
	}
	if ae == 0 {
		r = H
		goto b
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if af&1 != 0 {
		r = H
		goto b
	}
	if G < 0 {
		goto bJ
	}
bK:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af&2 != 0 {
		goto bL
	}
	aU = e3
bM:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af < 0 {
		goto bN
	}
	ag = af >> 5
bO:
	if F < ag {
		goto bP
	}
	cE = ag
bQ:
	cF = 0
	if cF <= F {
		goto bR
	}
	aV = cF
bS:
	cG = ag - aV
	if aT < cG {
		goto bT
	}
	cH = cG
bU:
	cI = 0
	if cI <= aT {
		goto bV
	}
	cJ = cI
bW:
	cK = 1
	cL = Fn26957(m, aU+aV<<1, cJ, ae+ad<<(uint(cK)%32), G)
	a = m.M
	if cL != 0 {
		goto bX
	}
	cM = -1
bY:
	r = cM
b:
	I = r
	goto aE
bv:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = eZ
	F = 0
	goto bA
bw:
	aS = cy
	goto bx
by:
	cz = c
	goto bz
bB:
	k = e0
	goto bC
bD:
	G = k
	goto bE
bF:
	ae = b + 138
	goto bG
bH:
	cD = cA
	goto bI
bJ:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(ae+ad<<1))))
	if e2 == 0 {
		r = H
		goto b
	}
	goto bK
bL:
	aU = l1 + 6
	goto bM
bN:
	ag = e4
	goto bO
bP:
	cE = F
	goto bQ
bR:
	aV = cE
	goto bS
bT:
	cH = aT
	goto bU
bV:
	cJ = cH
	goto bW
bX:
	cM = (cL - aU) >> (uint(cK) % 32)
	goto bY
aC:
	cO = e5
	goto aD
aF:
	ah = e7
	goto aG
aH:
	cQ = c
	goto aI
aJ:
	aY = cQ
	goto aK
aL:
	cS = ah - aY
	if aW < cS {
		goto bZ
	}
	cT = cS
b0:
	cU = 0
	if cU <= aW {
		goto b1
	}
	aZ = cU
b2:
	if aX&2 != 0 {
		goto b3
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cV != 0 {
		a0 = aZ
		a1 = cV
		goto n
	}
	goto aM
bZ:
	cT = aW
	goto b0
b1:
	aZ = cT
	goto b2
b3:
	a0 = aZ
	a1 = l1 + 6
	goto n
aO:
	c0 = 48
	goto aP
aR:
	c3 = 0
	c4 = c3
	a4 = c1
b4:
	ff = 48
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(ff)
	a5 = c4 - 1
	if c3-(d-1^-1)&7 != a5 {
		c4 = a5
		a4 = a4 + 2
		goto b4
	}
	a6 = d - a5
	goto aS
aU:
	fg = 0
	*(*uint16)(unsafe.Add(a, uint32(t+u<<1))) = uint16(fg)
	goto aV
aW:
	a8 = d
	goto aX
aY:
	J = t
	al = a7 - 2
	a9 = ak
b5:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(fi)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fh)
	da = a7 + (a9^2147483646)<<1
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	db = 2
	dc = J + db
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	*(*uint16)(unsafe.Add(a, uint32(da))) = uint16(fk)
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(fj)
	dd = 4
	ba = a9 + db
	if c9&2147483646 != ba {
		J = J + dd
		al = al - dd
		a9 = ba
		goto b5
	}
	if a8&2 == 0 {
		goto p
	}
	bb = ba
	goto aZ
a0:
	dx = (bc ^ -1) & 1
	goto br
a1:
	an = fs
	goto a2
a3:
	bf = b + 10
	goto a4
a5:
	K = fu
	goto a6
a7:
	bg = K
	goto a8
a9:
	ao = fv
	goto ba
bb:
	bi = be
	goto bc
bd:
	dl = an
	goto be
bf:
	v = dl
	goto bg
bh:
	dw = base.I32_extend8_s(base.B2i32(v != 0))
	goto bq
bi:
	fx = Fn26959(m, bj+dn)
	a = m.M
	L = fx
	goto bj
bk:
	bl = v
	goto bl
bm:
	do = b + 74
	goto bn
bp:
	dt = 2
	du = 1
	dv = dq - du
	if du < dv {
		bm = bm + dt
		dq = dv
		bn = bn + dt
		goto bo
	}
	N = bk
	goto g
b6:
	Fn23254(m, aN, bL)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aw = f5
	goto j
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	bo = b + 260
	l = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	w = l
	ap = B + 3
	T = math.Float64frombits(uint64(0x7ff8000000000000))
b7:
	if fG <= ap {
		av = w
		bL = T
		goto r
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)+76))
	aq = fH + ap<<4
	fI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fI == 6 {
		av = w
		bL = T
		goto r
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	switch fJ - 12 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
		ee = float64(-1.23456789e+08)
	}
ca:
	bI = ee
cb:
	x = ap + 2
	fN = *(*int32)(unsafe.Add(a, uint32(e)+76))
	dy = *(*int32)(unsafe.Add(a, uint32(fN+x<<4)+12))
	if x < dy {
		goto cc
	}
	O = x
cd:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	dA = dz + x<<4
	fO = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+8)))
	dB = 0
	bp = x
	dC = dz
	y = fO + fP
ce:
	P = dC + bp<<4 + 24
	bq = bp
cf:
	ar = bq + 1
	fQ = base.B2i32(O == ar)
	if O == ar {
		goto cg
	}
	fR = *(*int32)(unsafe.Add(a, uint32(P-8)))
	if fR != 2 {
		P = P + 16
		bq = ar
		goto cf
	}
cg:
	dD = P - 4
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	n = dE - y
	if dE == y {
		goto s
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if dF&1 != 0 {
		goto ch
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	br = base.I32_extend16_s(dF)
	if br&2 != 0 {
		goto ci
	}
	bs = fT
cj:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if br < 0 {
		goto ck
	}
	as = br >> 5
cl:
	if y < as {
		goto cm
	}
	dG = as
cn:
	dH = 0
	if dH <= y {
		goto co
	}
	bt = dH
cp:
	dI = as - bt
	if n < dI {
		goto cq
	}
	dJ = dI
cr:
	dK = 0
	if dK <= n {
		goto cs
	}
	bu = dK
ct:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if dL&1 != 0 {
		R = 255
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = base.I32_extend16_s(dL)
	if bv < 0 {
		goto cu
	}
	at = bv >> 5
cv:
	if l < at {
		goto cw
	}
	dM = at
cx:
	dN = 0
	if dN <= l {
		goto cy
	}
	bw = dN
cz:
	dO = at - bw
	if n < dO {
		goto cA
	}
	dP = dO
cB:
	dQ = 0
	if dQ <= n {
		goto cC
	}
	z = dQ
cD:
	if bs == 0 {
		goto cE
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dR = bt << 1
	bx = bs + dR
	if bu < 0 {
		goto cF
	}
	Q = bu
cG:
	fY = base.B2i32(z < Q)
	by = base.B2i32(Q < z) - fY
	if z < Q {
		goto cH
	}
	bz = Q
cI:
	if bz <= 0 {
		R = by
		goto h
	}
	if bv&2 != 0 {
		goto cJ
	}
	dS = fW
cK:
	dT = bw<<1 + dS
	if dT == bx {
		R = by
		goto h
	}
	bA = dT
	dU = bz + 1
	bB = bx
cL:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if dV == dW {
		goto cM
	}
	R = int32(uint32(dV-dW)>>15) | 1
h:
	d0 = base.I32_extend8_s(R)
cN:
	d1 = d0
cO:
	if d1 == 0 {
		goto s
	}
	bC = -1
cP:
	if bC < 0 {
		bD = w
		bJ = T
		goto t
	}
	au = bC + l
	if au <= w {
		bD = w
		bJ = T
		goto t
	}
	d3 = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d4 < d3 {
		goto cQ
	}
	d5 = d4 >> 5
cR:
	if d5 == au {
		bE = au
		d7 = x
		bK = bI
		d8 = d3
		goto cS
	}
	bD = au
	bJ = bI
t:
	d6 = 1
	bE = bD
	d7 = O + d6
	bK = bJ
	d8 = d6
cS:
	if d8 != 0 {
		w = bE
		ap = d7
		T = bK
		goto b7
	}
	av = bE
	bL = bK
r:
	if av == l {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = av
cU:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if f3 != c {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto c
b9:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fM = int32(*(*int16)(unsafe.Add(a, uint32(aq)+10)))
	gr = *(*float64)(unsafe.Add(a, uint32(fL+fM<<3)))
	ee = gr
	goto ca
b8:
	fK = int32(*(*int16)(unsafe.Add(a, uint32(aq)+10)))
	bI = base.F64_convert_i32_s(fK)
	goto cb
cc:
	O = dy
	goto cd
s:
	d2 = dB + n
	if O == ar {
		bC = d2
		goto cP
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(dD)))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	dB = d2
	bp = bq + 1
	dC = f1
	y = fZ + f0
	goto ce
ch:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	d1 = (fS ^ -1) & 1
	goto cO
ci:
	bs = l0 + 126
	goto cj
ck:
	as = fU
	goto cl
cm:
	dG = y
	goto cn
co:
	bt = dG
	goto cp
cq:
	dJ = n
	goto cr
cs:
	bu = dJ
	goto ct
cu:
	at = fV
	goto cv
cw:
	dM = l
	goto cx
cy:
	bw = dM
	goto cz
cA:
	dP = n
	goto cB
cC:
	z = dP
	goto cD
cE:
	d0 = base.I32_extend8_s(base.B2i32(z != 0))
	goto cN
cF:
	fX = Fn26959(m, bx+dR)
	a = m.M
	Q = fX
	goto cG
cH:
	bz = z
	goto cI
cJ:
	dS = l1 + 6
	goto cK
cM:
	dX = 2
	dY = 1
	dZ = dU - dY
	if dY < dZ {
		bA = bA + dX
		dU = dZ
		bB = bB + dX
		goto cL
	}
	R = by
	goto h
cQ:
	d5 = f2
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = l
	goto cU
bt:
	*(*int32)(unsafe.Add(a, uint32(V))) = 16
	goto c
J:
	eb = 96
	bH = ea*eb + f - eb
cV:
	gn = Fn23248(m, bH)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn != f {
		bH = bH - 96
		goto cV
	}
	goto m
	goto m
}
func Fn23869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cp, cq, aW, gf, cr, cs, gg, aK, gh, gi, aX, aY, gj, ct, cu, gk int32
	var cv, gl, gm, cw, cx, cy, cz, gn, gp, gq, gr, cA, gs, cB, aZ, gt int32
	var cC, cD, cE, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var cF, a0, gH, cG, cH, gI, aL, gJ, gK, a1, a2, gL, cI, cJ, gM, cK int32
	var gN, gO, cL, cM, cN, cO, gP, gQ, gR, b, cP, a3, gS, cQ, cR, cS int32
	var ay, az, gT, a4, a5, gU, a6, cT, e, cU, cV, cW, E, a7, gV, gW int32
	var gX, gY, gZ, g0, g1, cX, g2, g3, g4, a8, g5, g6, g7, g8, a9, g9 int32
	var ha, hb, z, F, hc, cY, cZ, hd, ba, bb, he, bc, c0, f, c1, c2 int32
	var c3, G, c4, hf, hg, A, H, hh, c5, c6, hi, bd, be, hj, bf, c7 int32
	var g, c8, c9, da, I, db, dc, hk, ak, J, hl, dd, de, hm, bg, bh int32
	var hn, bi, df, h, dg, dh, di, K, dj, dk, ho, hp, aM, dl, dm, bj int32
	var hq, dn, do, dp, dq, al, hr, am, L, dr, bk, ds, dt, hs, bl, bm int32
	var ht, bn, du, i, dv, dw, dx, N, dy, O, B, aN, hu, aA, an, dz int32
	var dA, dB, dC, hv, bo, bp, hw, bq, dD, j, dE, dF, dG, P, dH, aB int32
	var ao, hx, dI, dJ, hy, br, bs, hz, bt, dK, k, dL, dM, dN, Q, dO int32
	var dP, hA, aC, ap, hB, dQ, dR, hC, bu, bv, hD, bw, dS, l, dT, dU int32
	var dV, R, bx, aO, hE, dW, hF, aq, ar, hG, dX, dY, hH, by, bz, hI int32
	var bA, dZ, n, d0, d1, d2, S, d3, d4, hJ, d5, d6, hK, d7, hL, bB int32
	var bC, hM, bD, d8, o, d9, ea, eb, T, ec, ed, hN, ee, ef, bE, eg int32
	var hO, eh, ei, bF, hP, ej, ek, c, aD, aE, aP, hQ, bG, bH, hR, bI int32
	var el, p, em, en, eo, U, bJ, hS, aQ, hT, hU, hV, hW, bK, hX, hY int32
	var as, V, ep, bL, eq, er, hZ, bM, bN, h0, bO, es, q, et, eu, ev int32
	var W, ew, bP, ex, h1, h2, aF, ey, at, ez, eA, eB, h3, bQ, bR, h4 int32
	var bS, eC, r, eD, eE, eF, X, eG, eH, h5, bT, au, Y, h6, eI, eJ int32
	var h7, bU, bV, h8, bW, eK, s, eL, eM, eN, Z, eO, eP, h9, ia, aR int32
	var eQ, eR, bX, ib, eS, eT, ic, aG, av, id, eU, eV, d, ie, bY, bZ int32
	var ig, b0, eW, t, eX, eY, eZ, aa, e0, aw, ab, ih, e1, e2, ii, b1 int32
	var b2, ij, b3, e3, u, e4, e5, e6, ac, e7, e8, ik, il, e9, C, fa int32
	var ad, im, in, fb, fc, io, b4, b5, ip, b6, fd, v, fe, ff, fg, ae int32
	var fh, D, af, iq, fi, fj, ir, b7, b8, is, b9, fk, w, fl, fm, fn int32
	var ag, fo, fp, it, iu, fq, fr, fs, ft, fu, iv, aH, aS, iw, fv, fw int32
	var aI, aJ, ix, ca, cb, iy, cc, fx, x, fy, fz, fA, ah, fB, ax, ai int32
	var iz, fC, fD, iA, cd, ce, iB, cf, fE, y, fF, fG, fH, aj, fI, fJ int32
	var iC, iD, fK, aT, fL, cg, iE, fM, iF, iG, fN, fO, iH, fP, ch, iI int32
	var fQ, fR, iJ, aU, iK, iL, ci, cj, iM, fS, fT, iN, fU, iO, iP, fV int32
	var fW, fX, fY, iQ, iR, iS, iT, fZ, iU, f0, ck, iV, f1, f2, f3, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, f4, cl, i9, f5 int32
	var f6, ja, aV, jb, jc, cm, cn, jd, f7, f8, je, f9, jf, jg, ga, gb int32
	var gc, gd, jh, ji int32
	var jj, jk, jl, jm, co, ge, jn int64
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gf = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(aW)+4)))
	if cr < cp {
		goto N
	}
	cs = cr >> 5
O:
	if cq == cs {
		goto B
	}
	gg = Fn26731(m, aW, cq)
	a = m.M
	if gg != 42 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+48)))
	if gh == 1 {
		goto P
	}
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+48)) = uint8(gi)
	*(*int32)(unsafe.Add(a, uint32(aK)+52)) = cp
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gj = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ct = int32(*(*int16)(unsafe.Add(a, uint32(aY)+4)))
	if ct < 0 {
		goto Q
	}
	cu = ct >> 5
R:
	if aX != cu {
		goto S
	}
	cw = aX
	cx = 2
	cy = aK
T:
	cz = cw + cx
	*(*int32)(unsafe.Add(a, uint32(cy)+152)) = cz
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cz
	Fn23883(m, l0, l1)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(gn)+156)) = gp
B:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gq {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cA = gr + 136
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(cA))) = gs
U:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gt = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(aZ)+4)))
	if cC < 0 {
		goto V
	}
	cD = cC >> 5
W:
	if cB == cD {
		goto E
	}
	cE = Fn26731(m, aZ, cB)
	a = m.M
	switch cE + 1 {
	case 0, 36, 43, 45, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 65:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 39, 40, 41, 42, 48, 59, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164:
		goto c
	case 38:
		goto X
	case 44:
		goto Y
	case 46:
		goto Z
	case 165:
		goto aa
	default:
	}
	if cE != 8240 {
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(gw)+129)) = uint8(gx)
c:
	Fn23883(m, l0, l1)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gE <= 0 {
		goto U
	}
ab:
	gG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gG {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gH = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(a0)+4)))
	if cG < 0 {
		goto ac
	}
	cH = cG >> 5
ad:
	if cF == cH {
		goto C
	}
	gI = Fn26731(m, a0, cF)
	a = m.M
	if gI != 42 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+48)))
	if gJ == 1 {
		goto ae
	}
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+48)) = uint8(gK)
	*(*int32)(unsafe.Add(a, uint32(aL)+52)) = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gL = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(a2)+4)))
	if cI < 0 {
		goto af
	}
	cJ = cI >> 5
ag:
	if a1 != cJ {
		goto ah
	}
	cL = a1
	cM = 2
	cN = aL
ai:
	cO = cL + cM
	*(*int32)(unsafe.Add(a, uint32(cN)+152)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cO
	Fn23883(m, l0, l1)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(gP)+156)) = gQ
C:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gR {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gS = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(a3)+4)))
	if cQ < 0 {
		goto aj
	}
	cR = cQ >> 5
ak:
	if cP == cR {
		goto F
	}
	cS = b + 56
	ay = a3
	az = cP
al:
	gT = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(ay)+4)))
	if a4 < 0 {
		goto am
	}
	a5 = a4 >> 5
an:
	if uint32(a5) <= uint32(az) {
		E = 65535
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if a4&2 != 0 {
		goto ao
	}
	a6 = gU
ap:
	cT = a6 + az<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	if e&63488 != 55296 {
		E = e
		goto d
	}
	if e&1024 == 0 {
		goto aq
	}
	if az <= 0 {
		E = e
		goto d
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cT-2))))
	if cW&64512 != 55296 {
		E = e
		goto d
	}
	E = e + cW<<10 - 56613888
d:
	a7 = E
ar:
	if 10 <= uint32(a7-48) {
		goto as
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < g7 {
		goto at
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8 + a9
	jm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jm + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g9 + a9
	ha = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ha + a9
	hb = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if base.B2i32(hb == 0) == 0 {
		A = z
		H = F
		goto G
	}
	hc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cY = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if cY < 0 {
		goto au
	}
	cZ = cY >> 5
av:
	if F == cZ {
		A = z
		H = F
		goto G
	}
	hd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if ba < 0 {
		goto aw
	}
	bb = ba >> 5
ax:
	if uint32(bb) <= uint32(F) {
		G = 65535
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ba&2 != 0 {
		goto ay
	}
	bc = he
az:
	c0 = bc + F<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	if f&63488 != 55296 {
		G = f
		goto e
	}
	if f&1024 == 0 {
		goto aA
	}
	if F <= 0 {
		G = f
		goto e
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c0-2))))
	if c3&64512 != 55296 {
		G = f
		goto e
	}
	G = f + c3<<10 - 56613888
e:
	c4 = G
aB:
	if c4 == 48 {
		goto A
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	A = hf
	H = hg
G:
	hh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if c5 < 0 {
		goto aC
	}
	c6 = c5 >> 5
aD:
	if c6 != H {
		goto aE
	}
	dc = 207
aF:
	Fn23639(m, cS, base.I32_extend8_s(dc), 0, 1)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto H
	}
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hl = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if dd < 0 {
		goto aG
	}
	de = dd >> 5
aH:
	if ak != de {
		goto aI
	}
	aM = J
	dl = ak
	dm = 2
aJ:
	bj = dl + dm
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = bj
	hq = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(aM)+4)))
	if dn < 0 {
		goto aK
	}
	do = dn >> 5
aL:
	if bj != do {
		ay = aM
		az = bj
		goto al
	}
F:
	co = *(*int64)(unsafe.Add(a, uint32(b)))
	dp = base.I32_wrap_i64(int64(uint64(co) >> 16))
	if co&65535 != 0 {
		goto I
	}
	dq = 65535
	if dp&dq == dq {
		goto I
	}
	al = 65792
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
J:
	hr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hr {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	dr = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(L)+4)))
	ds = bk >> 5
	if bk < 0 {
		goto aM
	}
	dt = ds
aN:
	if am != dt {
		goto aO
	}
	aA = L
	an = am
	dz = bk
	dA = ds
	dB = dr
aP:
	if dz < 0 {
		goto aQ
	}
	dC = dA
aR:
	if dC == an {
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	bo = int32(*(*int16)(unsafe.Add(a, uint32(aA)+4)))
	if bo < 0 {
		goto aS
	}
	bp = bo >> 5
aT:
	if uint32(bp) <= uint32(an) {
		P = 65535
		goto f
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if bo&2 != 0 {
		goto aU
	}
	bq = hw
aV:
	dD = bq + an<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	if j&63488 != 55296 {
		P = j
		goto f
	}
	if j&1024 == 0 {
		goto aW
	}
	if an <= 0 {
		P = j
		goto f
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dD-2))))
	if dG&64512 != 55296 {
		P = j
		goto f
	}
	P = j + dG<<10 - 56613888
f:
	dH = P
aX:
	if dH != 164 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hx = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dI = int32(*(*int16)(unsafe.Add(a, uint32(ao)+4)))
	if dI < 0 {
		goto aY
	}
	dJ = dI >> 5
aZ:
	if aB == dJ {
		goto b
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	br = int32(*(*int16)(unsafe.Add(a, uint32(ao)+4)))
	if br < 0 {
		goto a0
	}
	bs = br >> 5
a1:
	if uint32(bs) <= uint32(aB) {
		Q = 65535
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if br&2 != 0 {
		goto a2
	}
	bt = hz
a3:
	dK = bt + aB<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if k&63488 != 55296 {
		Q = k
		goto g
	}
	if k&1024 == 0 {
		goto a4
	}
	if aB <= 0 {
		Q = k
		goto g
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(dK-2))))
	if dN&64512 != 55296 {
		Q = k
		goto g
	}
	Q = k + dN<<10 - 56613888
g:
	dO = Q
a5:
	if uint32(dO) < 65536 {
		goto a6
	}
	dP = 2
a7:
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aC = dP + hA
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hB = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(ap)+4)))
	if dQ < 0 {
		goto a8
	}
	dR = dQ >> 5
a9:
	if aC == dR {
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(ap)+4)))
	if bu < 0 {
		goto ba
	}
	bv = bu >> 5
bb:
	if uint32(bv) <= uint32(aC) {
		R = 65535
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if bu&2 != 0 {
		goto bc
	}
	bw = hD
bd:
	dS = bw + aC<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if l&63488 != 55296 {
		R = l
		goto h
	}
	if l&1024 == 0 {
		goto be
	}
	if aC <= 0 {
		R = l
		goto h
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dS-2))))
	if dV&64512 != 55296 {
		R = l
		goto h
	}
	R = l + dV<<10 - 56613888
h:
	bx = R
bf:
	if base.B2i32(10 <= uint32(bx-48))&base.B2i32(bx != 35) != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	hE = 257
	*(*uint16)(unsafe.Add(a, uint32(aO)+130)) = uint16(hE)
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+40)) = uint8(dW)
	hF = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	*(*int32)(unsafe.Add(a, uint32(aO)+44)) = hF + dW
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hG = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(ar)+4)))
	if dX < 0 {
		goto bg
	}
	dY = dX >> 5
bh:
	if aq != dY {
		goto bi
	}
	d5 = 2
	d6 = aq
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = d6 + d5
bk:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hP = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ej = int32(*(*int16)(unsafe.Add(a, uint32(bF)+4)))
	if ej < eh {
		goto bl
	}
	ek = ej >> 5
bm:
	if ei == ek {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	aD = bF
	aE = ei
	aP = eh
bn:
	hQ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(aD)+4)))
	if bG < 0 {
		goto bo
	}
	bH = bG >> 5
bp:
	if uint32(bH) <= uint32(aE) {
		U = 65535
		goto i
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if bG&2 != 0 {
		goto bq
	}
	bI = hR
br:
	el = bI + aE<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	if p&63488 != 55296 {
		U = p
		goto i
	}
	if p&1024 == 0 {
		goto bs
	}
	if aE <= 0 {
		U = p
		goto i
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(el-2))))
	if eo&64512 != 55296 {
		U = p
		goto i
	}
	U = p + eo<<10 - 56613888
i:
	bJ = U
bt:
	if 10 <= uint32(bJ-48) {
		goto bu
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < hV {
		goto bv
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hW + bK
	hX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hX + bK
	hY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hY + bK
	as = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ep = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	eq = bL >> 5
	if bL < 0 {
		goto bw
	}
	er = eq
bx:
	if as != er {
		goto by
	}
	aF = V
	ey = bL
	at = as
	ez = ep
	eA = eq
bz:
	if ey < 0 {
		goto bA
	}
	eB = eA
bB:
	if eB != at {
		goto bC
	}
	eH = 207
bD:
	Fn23639(m, c+56, base.I32_extend8_s(eH), aP, 0)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto H
	}
	bT = 0
K:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	h6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eI = int32(*(*int16)(unsafe.Add(a, uint32(Y)+4)))
	if eI < 0 {
		goto bE
	}
	eJ = eI >> 5
bF:
	if au != eJ {
		goto bG
	}
	aR = Y
	eQ = au
	eR = 2
bH:
	bX = eQ + eR
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = bX
	ib = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	eS = int32(*(*int16)(unsafe.Add(a, uint32(aR)+4)))
	if eS < 0 {
		goto bI
	}
	eT = eS >> 5
bJ:
	if bX != eT {
		aD = aR
		aE = bX
		aP = bT
		goto bn
	}
b:
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ic {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	id = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(av)+4)))
	if eU < 0 {
		goto bK
	}
	eV = eU >> 5
bL:
	if aG == eV {
		goto z
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ie = *(*int32)(unsafe.Add(a, uint32(av)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(av)+4)))
	if bY < 0 {
		goto bM
	}
	bZ = bY >> 5
bN:
	if uint32(bZ) <= uint32(aG) {
		aa = 65535
		goto j
	}
	ig = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if bY&2 != 0 {
		goto bO
	}
	b0 = ig
bP:
	eW = b0 + aG<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	if t&63488 != 55296 {
		aa = t
		goto j
	}
	if t&1024 == 0 {
		goto bQ
	}
	if aG <= 0 {
		aa = t
		goto j
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(eW-2))))
	if eZ&64512 != 55296 {
		aa = t
		goto j
	}
	aa = t + eZ<<10 - 56613888
j:
	e0 = aa
bR:
	if e0 != 69 {
		goto z
	}
	jn = int64(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if jn<<16 != 4294901760 {
		goto bS
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ih = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if e1 < 0 {
		goto bT
	}
	e2 = e1 >> 5
bU:
	if aw != e2 {
		goto bV
	}
	e9 = 2
	C = ab
	fa = aw
bW:
	ad = e9 + fa
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ad
	im = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = im + 1
	in = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fb = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if fb < 0 {
		goto bX
	}
	fc = fb >> 5
bY:
	if ad == fc {
		aH = C
		aS = ad
		goto L
	}
	io = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if b4 < 0 {
		goto bZ
	}
	b5 = b4 >> 5
b0:
	if uint32(b5) <= uint32(ad) {
		ae = 65535
		goto k
	}
	ip = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b4&2 != 0 {
		goto b1
	}
	b6 = ip
b2:
	fd = b6 + ad<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	if v&63488 != 55296 {
		ae = v
		goto k
	}
	if v&1024 == 0 {
		goto b3
	}
	if ad <= 0 {
		ae = v
		goto k
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(fd-2))))
	if fg&64512 != 55296 {
		ae = v
		goto k
	}
	ae = v + fg<<10 - 56613888
k:
	fh = ae
b4:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if fh != 43 {
		aH = D
		aS = af
		goto L
	}
	iq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if fi < 0 {
		goto b5
	}
	fj = fi >> 5
b6:
	if fj != af {
		goto b7
	}
	fq = 2
	fr = D
	fs = af
b8:
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+120)) = uint8(ft)
	fu = fq + fs
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = fu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iv + ft
	aH = fr
	aS = fu
L:
	iw = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fv = int32(*(*int16)(unsafe.Add(a, uint32(aH)+4)))
	if fv < 0 {
		goto b9
	}
	fw = fv >> 5
ca:
	if aS == fw {
		goto z
	}
	aI = aH
	aJ = aS
cb:
	ix = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(aI)+4)))
	if ca < 0 {
		goto cc
	}
	cb = ca >> 5
cd:
	if uint32(cb) <= uint32(aJ) {
		ah = 65535
		goto l
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if ca&2 != 0 {
		goto ce
	}
	cc = iy
cf:
	fx = cc + aJ<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(fx))))
	if x&63488 != 55296 {
		ah = x
		goto l
	}
	if x&1024 == 0 {
		goto cg
	}
	if aJ <= 0 {
		ah = x
		goto l
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(fx-2))))
	if fA&64512 != 55296 {
		ah = x
		goto l
	}
	ah = x + fA<<10 - 56613888
l:
	fB = ah
ch:
	if fB != 48 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fC = int32(*(*int16)(unsafe.Add(a, uint32(ai)+4)))
	if fC < 0 {
		goto ci
	}
	fD = fC >> 5
cj:
	if ax != fD {
		goto ck
	}
	fK = 2
	aT = ai
	fL = ax
cl:
	cg = fK + fL
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cg
	iE = *(*int32)(unsafe.Add(a, uint32(d)+124))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = iE + fM
	iF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iF + fM
	iG = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	fN = int32(*(*int16)(unsafe.Add(a, uint32(aT)+4)))
	if fN < 0 {
		goto cm
	}
	fO = fN >> 5
cn:
	if cg != fO {
		aI = aT
		aJ = cg
		goto cb
	}
z:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < iH {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iI = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	fQ = int32(*(*int16)(unsafe.Add(a, uint32(ch)+4)))
	if fQ < 0 {
		goto co
	}
	fR = fQ >> 5
cp:
	if fP == fR {
		goto D
	}
	iJ = Fn26731(m, ch, fP)
	a = m.M
	if iJ != 42 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+48)))
	if iK == 1 {
		goto cq
	}
	iL = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+48)) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(aU)+52)) = 2
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iM = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	fS = int32(*(*int16)(unsafe.Add(a, uint32(cj)+4)))
	if fS < 0 {
		goto cr
	}
	fT = fS >> 5
cs:
	if ci != fT {
		goto ct
	}
	fV = ci
	fW = 2
	fX = aU
cu:
	fY = fV + fW
	*(*int32)(unsafe.Add(a, uint32(fX)+152)) = fY
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = fY
	Fn23883(m, l0, l1)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(iQ)+156)) = iR
D:
	iS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < iS {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	fZ = iT + 144
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = iU
cv:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	iV = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	f1 = int32(*(*int16)(unsafe.Add(a, uint32(ck)+4)))
	if f1 < 0 {
		goto cw
	}
	f2 = f1 >> 5
cx:
	if f0 == f2 {
		goto M
	}
	f3 = Fn26731(m, ck, f0)
	a = m.M
	switch f3 + 1 {
	case 0, 36, 43, 45, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 65:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 39, 40, 41, 42, 48, 59, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164:
		goto m
	case 38:
		goto cy
	case 44:
		goto cz
	case 46:
		goto cA
	case 165:
		goto cB
	default:
	}
	if f3 != 8240 {
		goto m
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(iY)+129)) = uint8(iZ)
m:
	Fn23883(m, l0, l1)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i6 <= 0 {
		goto cv
	}
cC:
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < i8 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	i9 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	f5 = int32(*(*int16)(unsafe.Add(a, uint32(cl)+4)))
	if f5 < 0 {
		goto cD
	}
	f6 = f5 >> 5
cE:
	if f4 == f6 {
		goto a
	}
	ja = Fn26731(m, cl, f4)
	a = m.M
	if ja != 42 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+48)))
	if jb == 1 {
		goto cF
	}
	jc = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+48)) = uint8(jc)
	*(*int32)(unsafe.Add(a, uint32(aV)+52)) = 3
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	jd = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	f7 = int32(*(*int16)(unsafe.Add(a, uint32(cn)+4)))
	if f7 < 0 {
		goto cG
	}
	f8 = f7 >> 5
cH:
	if cm != f8 {
		goto cI
	}
	ga = cm
	gb = 2
	gc = aV
cJ:
	gd = ga + gb
	*(*int32)(unsafe.Add(a, uint32(gc)+152)) = gd
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = gd
	Fn23883(m, l0, l1)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(jh)+156)) = ji
a:
	return
N:
	cs = gf
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto B
Q:
	cu = gj
	goto R
S:
	gk = Fn26731(m, aY, aX)
	a = m.M
	if uint32(gk) < 65536 {
		goto cK
	}
	cv = 2
cL:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cw = gl
	cx = cv
	cy = gm
	goto T
cK:
	cv = 1
	goto cL
cM:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = gF
	goto ab
E:
	goto cM
V:
	cD = gt
	goto W
Y:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(gC)+133)) = uint8(gD)
	goto c
Z:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(gA)+132)) = uint8(gB)
	goto c
aa:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(gy)+130)) = uint8(gz)
	goto c
X:
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(gu)+128)) = uint8(gv)
	goto c
ac:
	cH = gH
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto C
af:
	cJ = gL
	goto ag
ah:
	gM = Fn26731(m, a2, a1)
	a = m.M
	if uint32(gM) < 65536 {
		goto cN
	}
	cK = 2
cO:
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cL = gN
	cM = cK
	cN = gO
	goto ai
cN:
	cK = 1
	goto cO
aj:
	cR = gS
	goto ak
am:
	a5 = gT
	goto an
ao:
	a6 = ay + 6
	goto ap
aq:
	cU = az + 1
	if cU == a5 {
		E = e
		goto d
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a6+cU<<1))))
	if cV&64512 != 56320 {
		E = e
		goto d
	}
	a7 = e<<10 + cV - 56613888
	goto ar
as:
	switch a7 - 35 {
	case 0:
		goto cP
	default:
		goto F
	case 9:
		goto cQ
	case 29:
	}
	cX = 65792
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < g2 {
		al = cX
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < g3 {
		al = cX
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g4 + a8
	jl = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jl + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5 + a8
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g6 + a8
	goto A
cP:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < gW {
		goto cR
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gX + 1
	jk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jk + 1
	gY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < gY {
		goto cS
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g0 + 1
cT:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1 + 1
	goto A
cQ:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gV + 1
	jj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jj << 16
	goto A
cR:
	al = 65792
	goto y
cS:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gZ + 1
	goto cT
at:
	al = 65792
	goto y
au:
	cZ = hc
	goto av
aw:
	bb = hd
	goto ax
ay:
	bc = z + 6
	goto az
aA:
	c1 = F + 1
	if c1 == bb {
		G = f
		goto e
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+c1<<1))))
	if c2&64512 != 56320 {
		G = f
		goto e
	}
	c4 = f<<10 + c2 - 56613888
	goto aB
aC:
	c6 = hh
	goto aD
aE:
	hi = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if bd < 0 {
		goto cU
	}
	be = bd >> 5
cV:
	if uint32(be) <= uint32(H) {
		I = 65535
		goto n
	}
	hj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bd&2 != 0 {
		goto cW
	}
	bf = hj
cX:
	c7 = bf + H<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if g&63488 != 55296 {
		I = g
		goto n
	}
	if g&1024 == 0 {
		goto cY
	}
	if H <= 0 {
		I = g
		goto n
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c7-2))))
	if da&64512 != 55296 {
		I = g
		goto n
	}
	I = g + da<<10 - 56613888
n:
	db = I
cZ:
	dc = db - 48
	goto aF
cU:
	be = hi
	goto cV
cW:
	bf = A + 6
	goto cX
cY:
	c8 = H + 1
	if c8 == be {
		I = g
		goto n
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bf+c8<<1))))
	if c9&64512 != 56320 {
		I = g
		goto n
	}
	db = g<<10 + c9 - 56613888
	goto cZ
H:
	return
aG:
	de = hl
	goto aH
aI:
	hm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if bg < 0 {
		goto c0
	}
	bh = bg >> 5
c1:
	if uint32(bh) <= uint32(ak) {
		K = 65535
		goto o
	}
	hn = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bg&2 != 0 {
		goto c2
	}
	bi = hn
c3:
	df = bi + ak<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	if h&63488 != 55296 {
		K = h
		goto o
	}
	if h&1024 == 0 {
		goto c4
	}
	if ak <= 0 {
		K = h
		goto o
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(df-2))))
	if di&64512 != 55296 {
		K = h
		goto o
	}
	K = h + di<<10 - 56613888
o:
	dj = K
c5:
	if uint32(dj) < 65536 {
		goto c6
	}
	dk = 2
c7:
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aM = hp
	dl = ho
	dm = dk
	goto aJ
c0:
	bh = hm
	goto c1
c2:
	bi = J + 6
	goto c3
c4:
	dg = ak + 1
	if dg == bh {
		K = h
		goto o
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bi+dg<<1))))
	if dh&64512 != 56320 {
		K = h
		goto o
	}
	dj = h<<10 + dh - 56613888
	goto c5
c6:
	dk = 1
	goto c7
aK:
	do = hq
	goto aL
I:
	ge = 281470681743360
	if co&ge == ge {
		goto J
	}
	if dp&65535 != 0 {
		goto J
	}
	al = 65799
	goto y
c8:
	hK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aN < 0 {
		goto c9
	}
	d7 = aN >> 5
da:
	if d7 != O {
		goto db
	}
	ee = 2
	ef = O
dc:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ef + ee
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+40)) = uint8(eg)
	hO = *(*int32)(unsafe.Add(a, uint32(bE)+44))
	*(*int32)(unsafe.Add(a, uint32(bE)+44)) = hO + eg
	goto bk
aM:
	dt = dr
	goto aN
aO:
	hs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(L)+4)))
	if bl < 0 {
		goto dd
	}
	bm = bl >> 5
de:
	if uint32(bm) <= uint32(am) {
		N = 65535
		goto p
	}
	ht = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bl&2 != 0 {
		goto df
	}
	bn = ht
dg:
	du = bn + am<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if i&63488 != 55296 {
		N = i
		goto p
	}
	if i&1024 == 0 {
		goto dh
	}
	if am <= 0 {
		N = i
		goto p
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(du-2))))
	if dx&64512 != 55296 {
		N = i
		goto p
	}
	N = i + dx<<10 - 56613888
p:
	dy = N
di:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if dy == 46 {
		goto c8
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aA = B
	an = O
	dz = aN
	dA = aN >> 5
	dB = hu
	goto aP
dd:
	bm = hs
	goto de
df:
	bn = L + 6
	goto dg
dh:
	dv = am + 1
	if dv == bm {
		N = i
		goto p
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bn+dv<<1))))
	if dw&64512 != 56320 {
		N = i
		goto p
	}
	dy = i<<10 + dw - 56613888
	goto di
aQ:
	dC = dB
	goto aR
aS:
	bp = hv
	goto aT
aU:
	bq = aA + 6
	goto aV
aW:
	dE = an + 1
	if dE == bp {
		P = j
		goto f
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bq+dE<<1))))
	if dF&64512 != 56320 {
		P = j
		goto f
	}
	dH = j<<10 + dF - 56613888
	goto aX
aY:
	dJ = hx
	goto aZ
a0:
	bs = hy
	goto a1
a2:
	bt = ao + 6
	goto a3
a4:
	dL = aB + 1
	if dL == bs {
		Q = k
		goto g
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bt+dL<<1))))
	if dM&64512 != 56320 {
		Q = k
		goto g
	}
	dO = k<<10 + dM - 56613888
	goto a5
a6:
	dP = 1
	goto a7
a8:
	dR = hB
	goto a9
ba:
	bv = hC
	goto bb
bc:
	bw = ap + 6
	goto bd
be:
	dT = aC + 1
	if dT == bv {
		R = l
		goto h
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bw+dT<<1))))
	if dU&64512 != 56320 {
		R = l
		goto h
	}
	bx = l<<10 + dU - 56613888
	goto bf
bg:
	dY = hG
	goto bh
bi:
	hH = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	by = int32(*(*int16)(unsafe.Add(a, uint32(ar)+4)))
	if by < 0 {
		goto dj
	}
	bz = by >> 5
dk:
	if uint32(bz) <= uint32(aq) {
		S = 65535
		goto q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if by&2 != 0 {
		goto dl
	}
	bA = hI
dm:
	dZ = bA + aq<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if n&63488 != 55296 {
		S = n
		goto q
	}
	if n&1024 == 0 {
		goto dn
	}
	if aq <= 0 {
		S = n
		goto q
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ-2))))
	if d2&64512 != 55296 {
		S = n
		goto q
	}
	S = n + d2<<10 - 56613888
q:
	d3 = S
do:
	if uint32(d3) < 65536 {
		goto dp
	}
	d4 = 2
dq:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	d5 = d4
	d6 = hJ
	goto bj
dj:
	bz = hH
	goto dk
dl:
	bA = ar + 6
	goto dm
dn:
	d0 = aq + 1
	if d0 == bz {
		S = n
		goto q
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(bA+d0<<1))))
	if d1&64512 != 56320 {
		S = n
		goto q
	}
	d3 = n<<10 + d1 - 56613888
	goto do
dp:
	d4 = 1
	goto dq
c9:
	d7 = hK
	goto da
db:
	hL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if bB < 0 {
		goto dr
	}
	bC = bB >> 5
ds:
	if uint32(bC) <= uint32(O) {
		T = 65535
		goto r
	}
	hM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bB&2 != 0 {
		goto dt
	}
	bD = hM
du:
	d8 = bD + O<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	if o&63488 != 55296 {
		T = o
		goto r
	}
	if o&1024 == 0 {
		goto dv
	}
	if O <= 0 {
		T = o
		goto r
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(d8-2))))
	if eb&64512 != 55296 {
		T = o
		goto r
	}
	T = o + eb<<10 - 56613888
r:
	ec = T
dw:
	if uint32(ec) < 65536 {
		goto dx
	}
	ed = 2
dy:
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ee = ed
	ef = hN
	goto dc
dr:
	bC = hL
	goto ds
dt:
	bD = B + 6
	goto du
dv:
	d9 = O + 1
	if d9 == bC {
		T = o
		goto r
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(bD+d9<<1))))
	if ea&64512 != 56320 {
		T = o
		goto r
	}
	ec = o<<10 + ea - 56613888
	goto dw
dx:
	ed = 1
	goto dy
bl:
	ek = hP
	goto bm
bo:
	bH = hQ
	goto bp
bq:
	bI = aD + 6
	goto br
bs:
	em = aE + 1
	if em == bH {
		U = p
		goto i
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bI+em<<1))))
	if en&64512 != 56320 {
		U = p
		goto i
	}
	bJ = p<<10 + en - 56613888
	goto bt
bu:
	if bJ != 35 {
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hS + aQ
	hT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hT + aQ
	hU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hU + aQ
	bT = aP + aQ
	goto K
bv:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65792
	goto b
dz:
	bT = aP + 1
	goto K
bw:
	er = ep
	goto bx
by:
	hZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bM = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if bM < 0 {
		goto dA
	}
	bN = bM >> 5
dB:
	if uint32(bN) <= uint32(as) {
		W = 65535
		goto s
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if bM&2 != 0 {
		goto dC
	}
	bO = h0
dD:
	es = bO + as<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if q&63488 != 55296 {
		W = q
		goto s
	}
	if q&1024 == 0 {
		goto dE
	}
	if as <= 0 {
		W = q
		goto s
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(es-2))))
	if ev&64512 != 55296 {
		W = q
		goto s
	}
	W = q + ev<<10 - 56613888
s:
	ew = W
dF:
	if ew == 48 {
		goto dz
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ex = int32(*(*int16)(unsafe.Add(a, uint32(bP)+4)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aF = bP
	ey = ex
	at = h2
	ez = h1
	eA = ex >> 5
	goto bz
dA:
	bN = hZ
	goto dB
dC:
	bO = V + 6
	goto dD
dE:
	et = as + 1
	if et == bN {
		W = q
		goto s
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bO+et<<1))))
	if eu&64512 != 56320 {
		W = q
		goto s
	}
	ew = q<<10 + eu - 56613888
	goto dF
bA:
	eB = ez
	goto bB
bC:
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(aF)+4)))
	if bQ < 0 {
		goto dG
	}
	bR = bQ >> 5
dH:
	if uint32(bR) <= uint32(at) {
		X = 65535
		goto t
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if bQ&2 != 0 {
		goto dI
	}
	bS = h4
dJ:
	eC = bS + at<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if r&63488 != 55296 {
		X = r
		goto t
	}
	if r&1024 == 0 {
		goto dK
	}
	if at <= 0 {
		X = r
		goto t
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(eC-2))))
	if eF&64512 != 55296 {
		X = r
		goto t
	}
	X = r + eF<<10 - 56613888
t:
	eG = X
dL:
	eH = eG - 48
	goto bD
dG:
	bR = h3
	goto dH
dI:
	bS = aF + 6
	goto dJ
dK:
	eD = at + 1
	if eD == bR {
		X = r
		goto t
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bS+eD<<1))))
	if eE&64512 != 56320 {
		X = r
		goto t
	}
	eG = r<<10 + eE - 56613888
	goto dL
bE:
	eJ = h6
	goto bF
bG:
	h7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(Y)+4)))
	if bU < 0 {
		goto dM
	}
	bV = bU >> 5
dN:
	if uint32(bV) <= uint32(au) {
		Z = 65535
		goto u
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bU&2 != 0 {
		goto dO
	}
	bW = h8
dP:
	eK = bW + au<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(eK))))
	if s&63488 != 55296 {
		Z = s
		goto u
	}
	if s&1024 == 0 {
		goto dQ
	}
	if au <= 0 {
		Z = s
		goto u
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(eK-2))))
	if eN&64512 != 55296 {
		Z = s
		goto u
	}
	Z = s + eN<<10 - 56613888
u:
	eO = Z
dR:
	if uint32(eO) < 65536 {
		goto dS
	}
	eP = 2
dT:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aR = ia
	eQ = h9
	eR = eP
	goto bH
dM:
	bV = h7
	goto dN
dO:
	bW = Y + 6
	goto dP
dQ:
	eL = au + 1
	if eL == bV {
		Z = s
		goto u
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(bW+eL<<1))))
	if eM&64512 != 56320 {
		Z = s
		goto u
	}
	eO = s<<10 + eM - 56613888
	goto dR
dS:
	eP = 1
	goto dT
bI:
	eT = ib
	goto bJ
bK:
	eV = id
	goto bL
bM:
	bZ = ie
	goto bN
bO:
	b0 = av + 6
	goto bP
bQ:
	eX = aG + 1
	if eX == bZ {
		aa = t
		goto j
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(b0+eX<<1))))
	if eY&64512 != 56320 {
		aa = t
		goto j
	}
	e0 = t<<10 + eY - 56613888
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65795
	goto z
bT:
	e2 = ih
	goto bU
bV:
	ii = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if b1 < 0 {
		goto dU
	}
	b2 = b1 >> 5
dV:
	if uint32(b2) <= uint32(aw) {
		ac = 65535
		goto v
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if b1&2 != 0 {
		goto dW
	}
	b3 = ij
dX:
	e3 = b3 + aw<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if u&63488 != 55296 {
		ac = u
		goto v
	}
	if u&1024 == 0 {
		goto dY
	}
	if aw <= 0 {
		ac = u
		goto v
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e3-2))))
	if e6&64512 != 55296 {
		ac = u
		goto v
	}
	ac = u + e6<<10 - 56613888
v:
	e7 = ac
dZ:
	if uint32(e7) < 65536 {
		goto d0
	}
	e8 = 2
d1:
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	il = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	e9 = e8
	C = il
	fa = ik
	goto bW
dU:
	b2 = ii
	goto dV
dW:
	b3 = ab + 6
	goto dX
dY:
	e4 = aw + 1
	if e4 == b2 {
		ac = u
		goto v
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b3+e4<<1))))
	if e5&64512 != 56320 {
		ac = u
		goto v
	}
	e7 = u<<10 + e5 - 56613888
	goto dZ
d0:
	e8 = 1
	goto d1
bX:
	fc = in
	goto bY
bZ:
	b5 = io
	goto b0
b1:
	b6 = C + 6
	goto b2
b3:
	fe = ad + 1
	if fe == b5 {
		ae = v
		goto k
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(b6+fe<<1))))
	if ff&64512 != 56320 {
		ae = v
		goto k
	}
	fh = v<<10 + ff - 56613888
	goto b4
b5:
	fj = iq
	goto b6
b7:
	ir = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if b7 < 0 {
		goto d2
	}
	b8 = b7 >> 5
d3:
	if uint32(b8) <= uint32(af) {
		ag = 65535
		goto w
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if b7&2 != 0 {
		goto d4
	}
	b9 = is
d5:
	fk = b9 + af<<1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if w&63488 != 55296 {
		ag = w
		goto w
	}
	if w&1024 == 0 {
		goto d6
	}
	if af <= 0 {
		ag = w
		goto w
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(fk-2))))
	if fn&64512 != 55296 {
		ag = w
		goto w
	}
	ag = w + fn<<10 - 56613888
w:
	fo = ag
d7:
	if uint32(fo) < 65536 {
		goto d8
	}
	fp = 2
d9:
	it = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	fq = fp
	fr = iu
	fs = it
	goto b8
d2:
	b8 = ir
	goto d3
d4:
	b9 = D + 6
	goto d5
d6:
	fl = af + 1
	if fl == b8 {
		ag = w
		goto w
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(b9+fl<<1))))
	if fm&64512 != 56320 {
		ag = w
		goto w
	}
	fo = w<<10 + fm - 56613888
	goto d7
d8:
	fp = 1
	goto d9
b9:
	fw = iw
	goto ca
cc:
	cb = ix
	goto cd
ce:
	cc = aI + 6
	goto cf
cg:
	fy = aJ + 1
	if fy == cb {
		ah = x
		goto l
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(cc+fy<<1))))
	if fz&64512 != 56320 {
		ah = x
		goto l
	}
	fB = x<<10 + fz - 56613888
	goto ch
ci:
	fD = iz
	goto cj
ck:
	iA = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cd = int32(*(*int16)(unsafe.Add(a, uint32(ai)+4)))
	if cd < 0 {
		goto ea
	}
	ce = cd >> 5
eb:
	if uint32(ce) <= uint32(ax) {
		aj = 65535
		goto x
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if cd&2 != 0 {
		goto ec
	}
	cf = iB
ed:
	fE = cf + ax<<1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	if y&63488 != 55296 {
		aj = y
		goto x
	}
	if y&1024 == 0 {
		goto ee
	}
	if ax <= 0 {
		aj = y
		goto x
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(fE-2))))
	if fH&64512 != 55296 {
		aj = y
		goto x
	}
	aj = y + fH<<10 - 56613888
x:
	fI = aj
ef:
	if uint32(fI) < 65536 {
		goto eg
	}
	fJ = 2
eh:
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	fK = fJ
	aT = iD
	fL = iC
	goto cl
ea:
	ce = iA
	goto eb
ec:
	cf = ai + 6
	goto ed
ee:
	fF = ax + 1
	if fF == ce {
		aj = y
		goto x
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(cf+fF<<1))))
	if fG&64512 != 56320 {
		aj = y
		goto x
	}
	fI = y<<10 + fG - 56613888
	goto ef
eg:
	fJ = 1
	goto eh
cm:
	fO = iG
	goto cn
co:
	fR = iI
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto D
cr:
	fT = iM
	goto cs
ct:
	iN = Fn26731(m, cj, ci)
	a = m.M
	if uint32(iN) < 65536 {
		goto ei
	}
	fU = 2
ej:
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	fV = iO
	fW = fU
	fX = iP
	goto cu
ei:
	fU = 1
	goto ej
ek:
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = i7
	goto cC
M:
	goto ek
cw:
	f2 = iV
	goto cx
cz:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i5 = 1
	*(*uint8)(unsafe.Add(a, uint32(i4)+133)) = uint8(i5)
	goto m
cA:
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i3 = 1
	*(*uint8)(unsafe.Add(a, uint32(i2)+132)) = uint8(i3)
	goto m
cB:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	i1 = 1
	*(*uint8)(unsafe.Add(a, uint32(i0)+130)) = uint8(i1)
	goto m
cy:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(iW)+128)) = uint8(iX)
	goto m
cD:
	f6 = i9
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto a
cG:
	f8 = jd
	goto cH
cI:
	je = Fn26731(m, cn, cm)
	a = m.M
	if uint32(je) < 65536 {
		goto el
	}
	f9 = 2
em:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ga = jf
	gb = f9
	gc = jg
	goto cJ
el:
	f9 = 1
	goto em
}
func Fn25557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c1, b, c2, aG, c3, ae, c4, c5, c6, g, c7, c8, c9, da, aH int32
	var bo, O, bp, aI, db, bq, dc, aJ, aK, aL, br, bs, dd, aM, bt, bu int32
	var af, bv, bw, bx, by, bz, bA, P, Q, bB, aN, aO, aP, bC, bD, bE int32
	var aQ, bF, bG, bH, D, aR, aS, aT, aU, aV, aW, aX, bI, bJ, e, bK int32
	var bL, bM, bN, bO, bP, E, F, bQ, de, bR, df, aY, dg, bS, dh, bT int32
	var aZ, a0, bU, bV, a1, a2, bW, di, bX, bY, bZ, R, S, y, b0, f int32
	var ag, G, j, k, h, ah, p, H, ai, I, aj, n, z, T, dj, d int32
	var b1, c, b2, a3, dk, b3, a4, dl, dm, dn, a5, do, dp, dq, dr, ak int32
	var b4, a6, b5, b6, b7, ds, dt, al, du, dv, dw, am, dx, dy, dz, dA int32
	var dB, dC, dD, an, ao, dE, b8, dF, U, dG, dH, a7, ap, aq, dI, b9 int32
	var ca, V, ar, dJ, cb, dK, a8, cc, cd, ce, cf, cg, ch, o, W, A int32
	var J, X, B, Y, ci, as, cj, ck, K, cl, cm, at, cn, au, av, co int32
	var dL, cp, dM, cq, dN, dO, cr, a9, cs, ct, cu, ba, bb, cv, dP, cw int32
	var cx, cy, aw, dQ, cz, cA, cB, bc, bd, be, bf, i, q, ax, L, N int32
	var r, Z, ay, aa, ab, ac, dR, dS, az, aA, aB, bg, aC, cC, cD, aD int32
	var cE, cF, aE, aF, cG, dT, cH, dU, bh, dV, dW, cI, cJ, cK, cL, cM int32
	var cN, bi, bj, cO, dX, cP, cQ, cR, bk, cS, s, cT, cU, t, u, v int32
	var w, x, cV, C, bl, bm, cW, bn, dY, cX, cY, cZ, c0, ad int32
	var dZ int64
	_, _ = dj, dI
	l = 0
	c1 = m.G0
	b = c1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l4 == l {
		ad = l
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < c2 {
		ad = l
		goto c
	}
	if 0 <= l3 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ad = l
c:
	m.G0 = b + 96
	return ad
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aG = Fn26851(m, 8765516, l1, b+36)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ae = Fn26853(m, aG, 23951984, 0, b+36)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn26852(m, ae, 23952005, b+24, b+36)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	g = Fn26852(m, ae, 23952015, b+20, b+36)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if ae != 0 {
		goto A
	}
B:
	if aG != 0 {
		goto C
	}
D:
	da = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if da != 0 {
		goto E
	}
	aH = 23951904
F:
	bo = -1
	O = Fn26957(m, aH, bo, 23951922, bo)
	a = m.M
	bp = -1
	aI = Fn26957(m, aH, bp, 23951930, bp)
	a = m.M
	if O == 0 {
		goto n
	}
	if aI == 0 {
		goto n
	}
	if uint32(O) <= uint32(aI) {
		goto G
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
H:
	ad = 0
	goto c
y:
	if l2 != 0 {
		goto m
	}
	if l3 == 0 {
		goto m
	}
	goto z
a:
	return 0
A:
	Fn26834(m, ae)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto B
C:
	Fn26834(m, aG)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto D
E:
	aH = c5
	goto F
h:
	bI = 1
	bJ = bI
	e = aR
	bK = bI
	bL = l
I:
	bM = 0
	if e == bM {
		R = l2
		S = bM
		goto d
	}
	if l3 < e {
		R = l2
		S = e
		goto d
	}
	bN = 0
	if e <= bN {
		R = l2
		S = bN
		goto d
	}
	bO = e & 3
	bP = 0
	if 4 <= uint32(e) {
		goto J
	}
	bU = l2
	bV = bP
K:
	a1 = D + bV<<1
	a2 = bU
	bW = bO
L:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(di)
	bX = 2
	bY = a2 + bX
	bZ = bW - 1
	if bZ != 0 {
		a1 = a1 + bX
		a2 = bY
		bW = bZ
		goto L
	}
	R = bY
	S = e
d:
	y = 0
	b0 = R
	f = e
	ag = bJ
	G = y
	j = e
	k = y
	h = S
	ah = bK
	p = y
	H = y
	ai = y
	I = y
	aj = y
	n = bL
M:
	z = l3 - f
	T = 0
	dj = base.B2i32(T < z)
	if T < z {
		goto N
	}
	d = T
O:
	b1 = l2 + f<<1
	if T < z {
		goto P
	}
	c = b0
Q:
	if G == aW {
		goto R
	}
	if ag&255 == 0 {
		goto S
	}
	switch H {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
		an = k
	}
X:
	ao = Fn26431(m, an, b+36, l4)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if ao == 0 {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dF <= 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	V = c
	ar = d
o:
	dJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dJ == 15 {
		goto ab
	}
ac:
	cb = Fn25558(m, l0, ao, l1, V, ar, l4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a8 == 0 {
		goto ad
	}
	if cb == 0 {
		goto ae
	}
	cd = a8
af:
	if T < z {
		goto ag
	}
	ce = V
ah:
	cf = cd
	cg = ce
	ch = d
ai:
	o = cg
	W = ch
	A = cf + cb
	J = 1
	X = an
	B = p
e:
	if 0 < A {
		goto aj
	}
	if J != 0 {
		bc = o
		bd = f
		be = I
		bf = 1
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != B {
		goto ak
	}
	cz = 0
al:
	cA = f - cz
	cB = cA - B
	bc = o
	bd = cA
	be = cB
	bf = base.B2i32(0 < cB)
p:
	i = bc
	q = bd
	ax = J
	L = bf
	N = X
	r = ah
	Z = B
	ay = H + 1
	aa = ai
	ab = be
	ac = aj
i:
	dR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dR == 15 {
		goto am
	}
an:
	if ax == 0 {
		goto ao
	}
	cV = i
	C = q
	bl = G
	bm = j
	cW = h
	bn = n
ap:
	if bl < 2 {
		b0 = cV
		f = C
		ag = L
		G = bl
		j = bm
		k = N
		h = cW
		ah = r
		p = Z
		H = ay
		ai = aa
		I = ab
		aj = ac
		n = bn
		goto M
	}
	if N != 0 {
		goto aq
	}
ar:
	if bn != 0 {
		bJ = L
		e = bm
		bK = r
		bL = 1
		goto I
	}
	if l4 == 0 {
		goto f
	}
	if C < 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cX {
		goto f
	}
	if C < l3 {
		goto as
	}
	if l3 == C {
		goto at
	}
	cZ = 15
au:
	c0 = cZ
av:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c0
f:
	ad = C
	goto c
aw:
	D = g
	aR = aN
	aS = aP
	aT = 65289
	aU = 65341
	aV = aO
	aW = bB
	aX = 65339
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (aI - O - 6) >> 1
	db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch db {
	case 0:
		goto q
	default:
	case 9:
		goto ax
	}
ay:
	bw = -1
	bx = Fn26957(m, g, bw, 23951922, bw)
	a = m.M
	by = -1
	bz = Fn26957(m, g, by, 23951930, by)
	a = m.M
	if bx == 0 {
		goto r
	}
	if bz == 0 {
		goto r
	}
	bA = 1
	P = (bz - g) >> (uint(bA) % 32)
	Q = (bx - g) >> (uint(bA) % 32)
	bB = base.B2i32(P < Q)
	if P < Q {
		goto az
	}
	aN = Q
aA:
	if Q < P {
		goto aB
	}
	aO = Q
aC:
	aP = 65288
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bC == aP {
		bG = g
		goto aD
	}
	bD = g
	bE = bC
aE:
	if bE == 0 {
		goto aF
	}
	aQ = bD + 2
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if bF != aP {
		bD = aQ
		bE = bF
		goto aE
	}
	bG = aQ
aD:
	bH = bG
aG:
	if bH != 0 {
		goto aw
	}
	D = g
	aR = aN
	aS = 40
	aT = 41
	aU = 93
	aV = aO
	aW = bB
	aX = 91
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9
	D = 23951952
	aR = l
	aS = 40
	aT = 41
	aU = 93
	aV = 5
	aW = l
	aX = 91
	goto h
ax:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	dc = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	aJ = bq - dc
	if bq == 0 {
		af = aJ
		goto g
	}
	if aJ != 0 {
		af = aJ
		goto g
	}
	aK = g + 2
	aL = 23951954
	br = 8
aH:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	aM = bs - dd
	if bs == 0 {
		af = aM
		goto g
	}
	if aM != 0 {
		af = aM
		goto g
	}
	bt = 2
	bu = br - 1
	if bu != 0 {
		aK = aK + bt
		aL = aL + bt
		br = bu
		goto aH
	}
	bv = 0
aI:
	if bv != 0 {
		goto ay
	}
	goto q
g:
	bv = af
	goto aI
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto H
az:
	aN = P
	goto aA
aB:
	aO = P
	goto aC
aF:
	bH = 0
	goto aG
J:
	E = D
	F = l2
	bQ = bP
aJ:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(de)
	bR = 2
	df = int32(*(*uint16)(unsafe.Add(a, uint32(E+bR))))
	*(*uint16)(unsafe.Add(a, uint32(F+bR))) = uint16(df)
	aY = 4
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(E+aY))))
	*(*uint16)(unsafe.Add(a, uint32(F+aY))) = uint16(dg)
	bS = 6
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(E+bS))))
	*(*uint16)(unsafe.Add(a, uint32(F+bS))) = uint16(dh)
	bT = 8
	aZ = F + bT
	a0 = bQ + aY
	if e&2147483644 != a0 {
		E = E + bT
		F = aZ
		bQ = a0
		goto aJ
	}
	if bO == 0 {
		R = aZ
		S = e
		goto d
	}
	bU = aZ
	bV = a0
	goto K
N:
	d = z
	goto O
P:
	c = b1
	goto Q
R:
	if ah == 0 {
		goto aK
	}
	a3 = Fn25553(m, l0, l1, c, d, l4)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	i = c
	q = f + a3
	ax = 0
	L = ag
	N = k
	r = base.B2i32(0 < a3)
	Z = p
	ay = H
	aa = a3
	ab = I
	ac = f
	goto i
aK:
	b2 = 0
	i = c
	q = f
	ax = b2
	L = ag
	N = k
	r = b2
	Z = p
	ay = H
	aa = ai
	ab = I
	ac = aj
	goto i
S:
	b3 = 0
	i = c
	q = f
	ax = b3
	L = b3
	N = k
	r = ah
	Z = p
	ay = H
	aa = ai
	ab = I
	ac = aj
	goto i
W:
	dB = Fn26504(m, l0, l4)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if k != 0 {
		goto aL
	}
aM:
	an = dB
	goto X
V:
	dz = Fn25556(m, l0, l1, c, d, l4)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	o = c
	W = d
	A = dz
	J = 1
	X = k
	B = p
	goto e
U:
	dx = Fn25555(m, l0, l1, c, d, l4)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	o = c
	W = d
	A = dx
	J = 1
	X = k
	B = p
	goto e
T:
	a4 = 0
	dl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a4 < dl {
		am = a4
		goto j
	}
	if z <= 0 {
		goto s
	}
	if c != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	am = a4
j:
	o = c
	W = d
	A = am
	J = 1
	X = k
	B = f
	goto e
s:
	if l0 == 0 {
		goto aN
	}
	a5 = l0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	do = Fn28022(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dZ
	Fn26498(m, b+36, b+8, b+92)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < dq {
		goto aP
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dr == 0 {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ds = Fn25554(m, 8765516, l1, 23951876, 0, b7, b7, c, d, l4)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	al = ds
t:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if du == 0 {
		am = al
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25474(m, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	am = al
	goto j
aN:
	dm = Fn25585(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a5 = dm
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	al = 0
	goto t
aQ:
	ak = 0
	if l4 == ak {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b4 {
		goto k
	}
	if ak < d {
		goto aR
	}
	if d == ak {
		goto aS
	}
	b5 = 15
aT:
	b6 = b5
aU:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b6
k:
	al = ak
	goto t
aR:
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c+a6))) = uint16(a6)
	if b4 == -124 {
		b6 = a6
		goto aU
	}
	goto k
aS:
	b5 = -124
	goto aT
aL:
	Fn26426(m, k)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aM
Y:
	b8 = 0
	o = c
	W = d
	A = b8
	J = b8
	X = an
	B = p
	goto e
u:
	U = Fn25554(m, 8765516, l1, 23952023, 0, ao, ao, c, d, l4)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	if U == 0 {
		goto aV
	}
	if U < d {
		goto aW
	}
aX:
	a7 = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	ap = 0
	aq = d - a7
	dI = base.B2i32(aq <= ap)
	if aq <= ap {
		goto aY
	}
	b9 = aq
aZ:
	if aq <= ap {
		goto a0
	}
	ca = a7
a1:
	V = c + ca<<1
	ar = b9
	goto o
Z:
	if z <= 0 {
		goto u
	}
	if c != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto aa
aV:
	V = c
	ar = d
	goto o
aW:
	dH = 61
	*(*uint16)(unsafe.Add(a, uint32(c+U<<1))) = uint16(dH)
	goto aX
aY:
	b9 = ap
	goto aZ
a0:
	ca = 0
	goto a1
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto ac
ad:
	cf = 0
	cg = V
	ch = ar
	goto ai
ae:
	cc = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = cc
	goto af
ag:
	ce = b1
	goto ah
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = Y + A
	if W < ci {
		aw = o
		goto l
	}
	as = o
a2:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if aS != cj {
		goto a3
	}
	ck = aX
a4:
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(ck)
a5:
	K = as + 2
	if uint32(K) < uint32(o+A<<1) {
		as = K
		goto a2
	}
	if Y <= 0 {
		aw = K
		goto l
	}
	cl = Y & 3
	cm = 0
	if 4 <= uint32(Y) {
		goto a6
	}
	ct = K
	cu = cm
a7:
	ba = O + 6 + cu<<1
	bb = ct
	cv = cl
a8:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(dP)
	cw = 2
	cx = bb + cw
	cy = cv - 1
	if cy != 0 {
		ba = ba + cw
		bb = cx
		cv = cy
		goto a8
	}
	aw = cx
l:
	bc = aw
	bd = f + ci
	be = I
	bf = 1
	goto p
a3:
	if cj != aT {
		goto a5
	}
	ck = aU
	goto a4
a6:
	at = 0
	cn = cm
a9:
	au = at + K
	av = at + O
	co = 6
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(av+co))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(dL)
	cp = 8
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(av+cp))))
	*(*uint16)(unsafe.Add(a, uint32(au+2))) = uint16(dM)
	cq = 4
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(av+10))))
	*(*uint16)(unsafe.Add(a, uint32(au+cq))) = uint16(dN)
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(av+12))))
	*(*uint16)(unsafe.Add(a, uint32(au+co))) = uint16(dO)
	cr = at + cp
	a9 = cn + cq
	if Y&2147483644 != a9 {
		at = cr
		cn = a9
		goto a9
	}
	cs = cr + K
	if cl == 0 {
		aw = cs
		goto l
	}
	ct = cs
	cu = a9
	goto a7
ak:
	cz = dQ
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto an
ao:
	if r == 0 {
		goto v
	}
	if L&255 == 0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G != 0 {
		goto ba
	}
	az = aV
bb:
	aA = h + 3
	aB = az - aA
	bg = aB + q
	if l3 < bg {
		bk = i
		goto w
	}
	aC = l2 + q<<1
	if aB <= 0 {
		goto bc
	}
	cC = 3
	cD = aB & cC
	if uint32(cC) <= uint32(az-h-4) {
		goto bd
	}
	cM = aC
	cN = aA
be:
	bi = D + cN<<1
	bj = cM
	cO = cD
bf:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(dX)
	cP = 2
	cQ = bj + cP
	cR = cO - 1
	if cR != 0 {
		bi = bi + cP
		bj = cQ
		cO = cR
		goto bf
	}
	bk = cQ
w:
	t = bk
	u = bg
	v = j
	w = az
	x = n
b:
	cV = t
	C = u
	bl = G + 1
	bm = v
	cW = w
	bn = x
	goto ap
v:
	if G == 0 {
		goto bg
	}
	if q <= 0 {
		t = i
		u = q
		v = j
		w = h
		x = n
		goto b
	}
	if r != 0 {
		goto bh
	}
	s = ab
bi:
	if l2 == 0 {
		t = i
		u = s
		v = j
		w = h
		x = n
		goto b
	}
	if j == 0 {
		t = i
		u = s
		v = j
		w = h
		x = n
		goto b
	}
	if l3 < s+j {
		goto bj
	}
	if r != 0 {
		goto bk
	}
	cT = Z
bl:
	if s <= 0 {
		goto x
	}
	cU = s << 1
	if cU == 0 {
		goto x
	}
	base.MemoryCopy(m, l2, l2+cT<<1, cU)
x:
	t = i
	u = s
	v = j
	w = h
	x = n
	goto b
ba:
	az = dS
	goto bb
bc:
	t = aC
	u = bg
	v = j
	w = aA
	x = n
	goto b
bd:
	aD = 0
	cE = aB & 2147483644
	cF = aA
bm:
	aE = aD + aC
	aF = aD + (D + h<<1)
	cG = 6
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aF+cG))))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(dT)
	cH = 8
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(aF+cH))))
	*(*uint16)(unsafe.Add(a, uint32(aE+2))) = uint16(dU)
	bh = 4
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(aF+10))))
	*(*uint16)(unsafe.Add(a, uint32(aE+bh))) = uint16(dV)
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aF+12))))
	*(*uint16)(unsafe.Add(a, uint32(aE+cG))) = uint16(dW)
	cI = aD + cH
	cJ = cF + bh
	cK = cE - bh
	if cK != 0 {
		aD = cI
		cE = cK
		cF = cJ
		goto bm
	}
	cL = cI + aC
	if cD == 0 {
		bk = cL
		goto w
	}
	cM = cL
	cN = cJ
	goto be
bg:
	cS = 0
	t = i
	u = cS
	v = cS
	w = h
	x = n
	goto b
bh:
	s = aa
	goto bi
bj:
	t = i
	u = s
	v = 0
	w = h
	x = 1
	goto b
bk:
	cT = ac
	goto bl
aq:
	Fn26426(m, N)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto ar
as:
	cY = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+C<<1))) = uint16(cY)
	if cX == -124 {
		c0 = cY
		goto av
	}
	goto f
at:
	cZ = -124
	goto au
}
func Fn26359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bH, b, bI, bJ, q, r, ao, ap, aq, ar, s, t, u, j, as, P int32
	var g, bK, at, bL, au, bM, bN, bO, bP, c, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, av, aw, bY, bZ, b0, b1, ax, ay, Q, b2, b3, b4, az, v int32
	var aA, k, b5, b6, aB, b7, w, R, l, b8, aC, b9, aD, ca, aE, cb int32
	var aF, S, aG, x, aH, aI, cc, cd, ce, aJ, aK, cf, cg, ch, ci, cj int32
	var ck, aL, y, z, aM, aN, T, U, cl, aO, V, W, aP, aQ, aR, aS int32
	var cm, aT, aU, cn, co, aV, cp, cq, cr, aW, d, cs, aX, ct, cu, X int32
	var aY, A, B, Y, aZ, C, a0, cv, cw, a1, cx, cy, a2, cz, cA, cB int32
	var cC, a3, cD, cE, a4, h, cF, n, D, a5, a6, cG, a7, cH, a8, a9 int32
	var ba, cI, cJ, cK, E, Z, aa, ab, e, cL, bb, bc, bd, be, bf, bg int32
	var bh, bi, cM, bj, bk, F, ac, bl, cN, ad, ae, bm, G, H, bn, bo int32
	var i, o, cO, cP, f, bp, p, I, af, bq, br, cQ, cR, cS, cT, J int32
	var bs, bt, ag, K, ah, bu, bv, cU, cV, ai, aj, cW, bw, L, cX, bx int32
	var ak, al, by, am, cY, cZ, c0, c1, c2, bz, c3, bA, N, bB, c4, bC int32
	var c5, c6, an, bD, c7, c8, c9, bE, bF, bG int32
	var da, db, dc, dd, O int64
	_ = c5
	bH = m.G0
	b = bH - 160
	m.G0 = b
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch bI - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
a:
	m.G0 = b + 160
	return
e:
	as = int32(uint32(s) >> 8)
	if as != 0 {
		goto s
	}
t:
	P = s & 255
	if 14 < uint32(P) {
		goto h
	}
	g = l0 + 28
	if int32(1)<<(uint(P)%32)&4879 != 0 {
		goto u
	}
	if P != 14 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	da = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = db
	dc = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dc
	at = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if at == 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bL != 1 {
		goto w
	}
	au = l2 + t
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = Fn28015(m, au, bM+4)
	a = m.M
	if bN == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8589934620
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bO)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(bP)
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dd
	c = Fn26220(m, b+32, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bR {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+69)))
	if bT == 2 {
		goto y
	}
z:
	Fn26223(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(ar)
	s = ar
	t = 32
	u = 1
	j = l0 + 200
	goto e
A:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(r)
	ao = l0 + 200
	ap = q << 2 & 252
	aq = base.B2i32(q&64 == 0)
	if q&64 == 0 {
		s = r
		t = ap
		u = aq
		j = ao
		goto e
	}
	if r&255 != 0 {
		s = r
		t = ap
		u = aq
		j = ao
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
r:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if uint32(bJ) < 3 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if q&65408 == 0 {
		goto A
	}
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l2 + as
	goto t
b:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+202)))
	if c7 != 0 {
		goto B
	}
C:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bF = c9
D:
	bG = bF & 255
	if base.B2i32(bG != 219)&base.B2i32(bG != 12) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	goto a
u:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ce != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aJ)
	aK = l2 + t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2 + ch
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + ci
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = l2 + cj
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aK + aJ<<10
	ck = 20
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ck)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = b + 12
	if y == 0 {
		goto f
	}
	if aL == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if z == 0 {
		goto i
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aN = 0
	T = z + 4
	if T == aN {
		V = aN
		goto j
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if cl == 0 {
		V = U
		goto j
	}
	aO = 8
	V = U<<(uint(aO)%32) | int32(uint32(U&65280)>>(uint(aO)%32))
j:
	W = V & 65535
	if uint32(W) < uint32(aM) {
		goto E
	}
	aP = aM
F:
	aQ = z + 6
	aR = b + 14
	aS = aP - 2
	if aS != 0 {
		goto G
	}
H:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if cm == 0 {
		goto f
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	aU = 8
	cn = aT<<(uint(aU)%32) | int32(uint32(aT)>>(uint(aU)%32))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(cn)
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if uint32(aV) <= 6 {
		goto I
	}
J:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+79)))
	aW = 3
	d = cr & aW
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(d)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if uint32(cs) < uint32(aW) {
		h = d
		goto d
	}
	if 2 <= uint32(d) {
		h = d
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ct == 1 {
		goto K
	}
	if uint32(aX&255) <= 214 {
		h = d
		goto d
	}
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+202)) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if u != 0 {
		goto L
	}
	a3 = 0
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = a3 + cB
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	cE = cD<<8 | 255
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(cE)
	h = d
d:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = 0
	D = cF
	a5 = -1
N:
	a6 = base.I32_rotl(int32(-2), int32(uint32(n)>>2))
	cG = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cG == n-2147483647 {
		goto O
	}
	a7 = a6
P:
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if cH == n - -2147483648 {
		goto Q
	}
	a8 = a6
R:
	a9 = a7 & (a8 & a5)
	ba = n + 2
	if ba != 128 {
		n = ba
		D = D + 8
		a5 = a9
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = a9
	if u != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if h&1 != 0 {
		goto S
	}
	E = 64
T:
	Z = E << 1
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ab = cK + (Z + aa<<2)
	e = Fn25472(m, ab)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	if e == 0 {
		goto U
	}
	if ab != 0 {
		goto V
	}
W:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if Z != 0 {
		goto X
	}
Y:
	bc = 1
	bd = int32(uint32(E) >> (uint(bc) % 32))
	be = E << (uint(bc) % 32)
	bf = e + be
	bg = 2
	bh = int32(uint32(cJ-cI)>>(uint(bg)%32)) - bd
	bi = bh << (uint(bg) % 32)
	if bi != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bf + aa<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+204)))
	bj = int32(uint32(cM+1) >> 6)
	if bj != 0 {
		goto ab
	}
ac:
	bo = 32
	i = b + bo
	base.MemoryFill(m, i, int32(255), int32(128))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cO = m.G0
	m.G0 = cO - bo
	cP = m.G0
	if cP < 0 {
		goto ad
	}
	f = b + 32
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bp)
	p = -1
	I = o + bp
ae:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	bq = int32(uint32(af)>>24) & 127
	br = i + bq
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cQ == 255 {
		goto af
	}
ag:
	if 0 <= af {
		goto ah
	}
	if uint32(af&14680064) < 6291456 {
		goto k
	}
ai:
	if p == 254 {
		goto aj
	}
	p = p + 1
	I = I + 4
	goto ae
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 13
	goto a
c:
	return
ak:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bW != 0 {
		goto al
	}
	base.MemoryCopy(m, g, c+28, int32(184))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = c
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+69)))
	switch bY - 1 {
	case 0:
		goto l
	case 1:
		goto am
	default:
		goto b
	}
y:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if bU == 0 {
		goto ak
	}
	goto z
al:
	Fn26223(m, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	goto a
l:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if b0 == 12 {
		goto an
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+69)))
	if b2 != 2 {
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+70)))
	if b3 != 1 {
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+71)))
	if b4 != 2 {
		goto b
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if az < 0 {
		goto b
	}
	v = az & 255
	aA = v + 1
	k = Fn25472(m, aA<<10)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	if k == 0 {
		goto ao
	}
	aB = v << 10
	if aB != 0 {
		goto ap
	}
aq:
	w = v << 24
	R = 0
ar:
	l = R + k
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b8 < 0 {
		goto as
	}
at:
	aC = l + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b9 < 0 {
		goto au
	}
av:
	aD = l + 8
	ca = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ca < 0 {
		goto aw
	}
ax:
	aE = l + 12
	cb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cb < 0 {
		goto ay
	}
az:
	aF = R + 16
	if aF != 1024 {
		R = aF
		goto ar
	}
	S = v << 10
	aG = 256
aA:
	x = S + k
	O = -9191846837308358656
	*(*int64)(unsafe.Add(a, uint32(x))) = O
	*(*int64)(unsafe.Add(a, uint32(x+24))) = O
	*(*int64)(unsafe.Add(a, uint32(x+16))) = O
	aH = 8
	*(*int64)(unsafe.Add(a, uint32(x+aH))) = O
	aI = aG - aH
	if aI != 0 {
		S = S + 32
		aG = aI
		goto aA
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
aB:
	cd = 219
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cd)
	goto b
am:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aw)+70)))
	if bZ < 2 {
		goto b
	}
	goto l
an:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if ax&-2131755008 != -2139095040 {
		goto b
	}
	ay = int32(uint32(ax)>>24) & 127
	if ay == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(ay)
	goto aB
ao:
	Fn26223(m, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryCopy(m, k, b7, aB)
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(aC))) = w
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(aD))) = w
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(aE))) = w
	goto az
i:
	co = 0
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(co)
	goto f
E:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(W)
	aP = W
	goto F
G:
	base.MemoryCopy(m, aR, aQ, aS)
	goto H
m:
	a4 = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(a4)
	h = a4
	goto d
I:
	if aV != 6 {
		goto m
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cp == 0 {
		goto m
	}
	goto J
K:
	if uint32(aX&255) <= 14 {
		h = d
		goto d
	}
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+202)) = uint8(cu)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = 0
	A = l0 + 62
	B = aY
	Y = aY
aC:
	aZ = 2
	C = 1
	a0 = X + int32(uint32(Y)>>3)&536870910
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(X+B&56<<(uint(C)%32)+cv<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(A-aZ))) = uint16(cw)
	a1 = 4
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(X+(B+a1)&60<<(uint(C)%32)+cx<<(uint(C)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cy)
	a2 = B + 8
	if a2 != 256 {
		A = A + a1
		B = a2
		Y = Y + aZ
		goto aC
	}
	cz = 4095
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(cz)
	h = d
	goto d
L:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	a3 = cC
	goto M
O:
	a7 = -1
	goto P
Q:
	a8 = -1
	goto R
S:
	E = 1088
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
V:
	base.MemoryFill(m, e, int32(0), ab)
	goto W
X:
	base.MemoryCopy(m, e, bb, Z)
	goto Y
Z:
	base.MemoryCopy(m, bf+(aa-bh)<<2, be+bb, bi)
	goto aa
ab:
	bk = 0
	F = bk
	ac = bk
aD:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(e+F<<1))))
	if bl != bd {
		goto aE
	}
aF:
	if F != int32(uint32(bj-1)>>4) {
		F = F + 1
		ac = ac + 32
		goto aD
	}
	goto ac
aE:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ad = cN + ac
	ae = -256
aG:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bm != 0 {
		goto aH
	}
aI:
	bn = ae + 16
	if bn != 0 {
		ad = ad + 2
		ae = bn
		goto aG
	}
	goto aF
aH:
	G = e + bl<<2 + ae
	H = int32(uint32(bm) >> 4)
	*(*int32)(unsafe.Add(a, uint32(G+268))) = H + 3
	*(*int32)(unsafe.Add(a, uint32(G+264))) = H + 2
	*(*int32)(unsafe.Add(a, uint32(G+260))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(G+256))) = H
	goto aI
aJ:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bA == 0 {
		goto b
	}
	N = 0
	bB = bA
aK:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(b+32+N))))
	if 64 <= c4 {
		goto aL
	}
	an = bB
aM:
	bD = N + 1
	if uint32(bD) < uint32(an&255) {
		N = bD
		bB = an
		goto aK
	}
	goto b
ad:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c3 = m.G0
	m.G0 = c3 + 32
	goto aJ
aN:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	J = p + 1
	bs = cT | int32(uint32(J)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bs)
	bt = 255
	if uint32(J) <= 254 {
		goto aO
	}
	bw = bs
	L = bt
aP:
	cX = bw | int32(uint32(L)>>5)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cX)
	if J <= L {
		goto aQ
	}
aR:
	goto n
af:
	Fn26360(m, o, i, bq)
	a = m.M
	goto ag
k:
	goto aN
ah:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if cR < 0 {
		goto ai
	}
	goto k
aj:
	cS = 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cS)
	goto n
aO:
	ag = o + 1020
	K = bt
aS:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	bu = int32(uint32(ah)>>24) & 127
	bv = i + bu
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if cU == 255 {
		goto aT
	}
aU:
	if 0 <= ah {
		goto aV
	}
	if uint32(ah&14680064) < 6291456 {
		aj = K
		goto o
	}
aW:
	ai = K - 1
	if uint32(J) < uint32(ai) {
		ag = ag - 4
		K = ai
		goto aS
	}
	aj = ai
o:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bw = cW
	L = aj
	goto aP
aT:
	Fn26360(m, o, i, bu)
	a = m.M
	goto aU
aV:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if cV < 0 {
		goto aW
	}
	aj = K
	goto o
aQ:
	bx = L - p
	ak = I
aX:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	by = int32(uint32(al)>>24) & 127
	am = i + by
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cY == 255 {
		goto aY
	}
aZ:
	if 0 <= al {
		goto p
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	c0 = cZ | 64
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(c0)
	if al&12582912 != 0 {
		goto p
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c2 = c1 | 64
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c2)
p:
	bz = bx - 1
	if bz != 0 {
		bx = bz
		ak = ak + 4
		goto aX
	}
	goto aR
aY:
	Fn26360(m, o, i, by)
	a = m.M
	goto aZ
aL:
	bC = 0
	c5 = Fn26361(m, g, b+32, N, bC, bC, g)
	a = m.M
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	an = c6
	goto aM
a0:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bE != 1 {
		bF = bE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 24298544
	goto a
B:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c8 != 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 24298472
	goto C
}
func Fn27002(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var cj, p, c, q, C, ab, ac, ck, aD, L, cl, cm, b, u, a2, cn int32
	var co, V, ad, a3, W, v, a4, cp, aE, cq, cr, cs, a5, ct, X, ae int32
	var a6, Y, w, a7, aF, cu, a8, a9, af, ag, n, cv, cw, cx, aG, ba int32
	var cy, cz, cA, x, aH, bb, cB, cC, aI, ah, y, bc, bd, cD, aJ, N int32
	var be, bf, cE, bg, bh, cF, ai, i, cG, cH, e, r, Z, cI, bi, z int32
	var bj, bk, aK, aj, s, f, aL, bl, aM, aN, bm, cJ, ak, al, g, t int32
	var am, bn, cK, bo, bp, cL, bq, an, cM, br, bs, bt, bu, bv, ao, bw int32
	var cN, bx, O, ap, by, o, j, bz, bA, cO, bB, cP, aq, bC, aO, bD int32
	var bE, bF, ar, as, aP, bG, cQ, aQ, at, A, bH, bI, cR, aR, P, bJ int32
	var bK, cS, bL, bM, cT, au, k, cU, d, D, cV, aS, bN, Q, aT, av int32
	var E, aa, aw, bO, aU, F, R, bP, cW, cX, cY, S, ax, ay, l, bQ int32
	var bR, bS, cZ, bT, az, G, bU, c0, c1, bV, bW, c2, bX, aV, H, c3 int32
	var c4, c5, T, bY, c6, c7, aW, bZ, b0, aX, aA, aY, aB, U, aZ, b1 int32
	var b2, b3, b4, b5, I, J, b6, b7, b8, b9, c8, ca, cb, aC, c9, da int32
	var a0, B, db, dc, dd, cc, cd, ce, cf, h int32
	var cg, ch, K, a1, de, ci, df int64
	cj = m.G0
	p = cj - 16
	m.G0 = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cg = 2147483647
	if uint64(cg) <= uint64(l1) {
		goto y
	}
	ch = l1
z:
	if 0 <= l1 {
		goto A
	}
	q = 0
B:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if q <= C {
		b = q
		u = C
		goto f
	}
	if 0 <= C {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q < ab {
		b = q
		u = C
		goto f
	}
	if q <= ab {
		L = ab
		goto l
	}
	ac = ab
D:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ac+c))))
	if ck == 0 {
		L = ac
		goto l
	}
	aD = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aD
	if aD != q {
		ac = aD
		goto D
	}
	L = q
l:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(L+c))))
	if cl != 0 {
		b = q
		u = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = L
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cm & -3
	b = L
	u = L
f:
	K = base.I64_extend_i32_s(b)
	if l2 != 0 {
		goto E
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if K != ci {
		goto F
	}
	if b == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(X)))
	if b <= ae {
		Y = ae
		w = X
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if b <= a6 {
		af = a6
		ag = ae
		n = X
		goto g
	}
	Y = ae
	w = X
n:
	if Y < b {
		goto G
	}
H:
	if b == 0 {
		goto I
	}
	if K <= ci {
		goto o
	}
	df = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if df < K {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cu = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+(b-cu)+132))))
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a8 - a9
	h = base.B2i32(a8 != a9)
a:
	m.G0 = p + 16
	return h
y:
	ch = cg
	goto z
A:
	q = base.I32_wrap_i64(ch)
	goto B
C:
	b = C
	u = C
	goto f
m:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cf
	h = cf
	goto a
j:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = db
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(a0)
	dc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = dd - cc
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B + cc<<1 + 24
	if ce != b {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cd
	h = 0
	goto a
p:
	b8 = I - r
	*(*uint8)(unsafe.Add(a, uint32(J+aK))) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(b8+bk))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if b7 == b9 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	ca = J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(I)
	aC = 1
	if cb <= Z {
		h = aC
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I <= c9 {
		h = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = I
	if b6 == 0 {
		h = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = I
	da = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da & -3
	h = aC
	goto a
L:
	b5 = 1
	I = ap - b5
	J = f
	b6 = b5
	b7 = 0
	goto p
o:
	if b == u {
		d = w
		D = b
		goto q
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(b+c))))
	if -65 < cQ {
		d = w
		D = b
		goto q
	}
	if b <= 0 {
		k = b
		goto c
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if -65 < aQ {
		k = b
		goto c
	}
	at = b - 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+at))))
	if uint32((A+62)&255) <= 50 {
		goto M
	}
	if at <= 0 {
		k = b
		goto c
	}
	if -65 < base.I32_extend8_s(A) {
		k = b
		goto c
	}
	aR = b - 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+aR))))
	if uint32((P+32)&255) <= 20 {
		goto N
	}
	if aR <= 0 {
		k = b
		goto c
	}
	if -65 < base.I32_extend8_s(P) {
		k = b
		goto c
	}
	bJ = b - 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+bJ))))
	if 4 < uint32((bK+16)&255) {
		k = b
		goto c
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>4))+uint32(_consts[148]))))
	if int32(uint32(cS)>>(uint(bK&7)%32))&1 != 0 {
		au = bJ
		goto h
	}
	k = b
c:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d = cU
	D = k
q:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	aS = 34
	*(*uint8)(unsafe.Add(a, uint32(d)+233)) = uint8(aS)
	bN = 101
	*(*uint8)(unsafe.Add(a, uint32(d)+130)) = uint8(bN)
	Q = D - bN
	aT = d + 96
	av = d + 24
	E = D
	aa = aS
	aw = aS
O:
	if E <= 0 {
		aB = E
		U = aa
		aZ = aw
		goto r
	}
	if E-Q < 6 {
		aB = E
		U = aa
		aZ = aw
		goto r
	}
	bO = 1
	aU = E - bO
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aU
	F = aa - bO
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aU+c))))
	bP = base.I32_extend8_s(R)
	if 0 <= bP {
		goto P
	}
	S = p + 12
	if R&192 != 128 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if ax <= 0 {
		goto b
	}
	ay = ax - 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+ay))))
	if uint32((l+62)&255) <= 50 {
		goto Q
	}
	if ay <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(l) {
		goto b
	}
	bT = R & 63
	az = ax - 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	if uint32((G+32)&255) <= 20 {
		goto R
	}
	if az <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(G) {
		goto b
	}
	bV = ax - 3
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+bV))))
	if 4 < uint32((bW+16)&255) {
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>4))+uint32(_consts[148]))))
	bX = bW & 7
	if int32(uint32(c2)>>(uint(bX)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	aV = G<<12&258048 | bX<<18 | (l<<6&4032 | bT)
s:
	H = aV
k:
	if 65536 <= H {
		goto S
	}
	T = F
	bY = H
T:
	*(*uint16)(unsafe.Add(a, uint32(av+T<<1))) = uint16(bY)
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c7 = c6 - Q
	*(*uint8)(unsafe.Add(a, uint32(T+aT))) = uint8(c7)
	aW = E
U:
	*(*uint8)(unsafe.Add(a, uint32(aW+(d-D+232)))) = uint8(T)
	bZ = aW - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if b0 < bZ {
		aW = bZ
		goto U
	}
	aX = b0
	aA = T
	aY = T
V:
	if 2 < aA {
		E = aX
		aa = aA
		aw = aY
		goto O
	}
	aB = aX
	U = aA
	aZ = aY
r:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	b1 = 34
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	b2 = aZ - U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
	b3 = b1 - U
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b2
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(D)
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = av + U<<(uint(b4)%32)
	h = b4
	goto a
t:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(b+c))))
	if cC <= -65 {
		goto W
	}
	e = v
	r = b
	Z = u
X:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	bi = 2147483647
	if uint32(bi) <= uint32(Z) {
		goto Y
	}
	z = Z
Z:
	bj = 132
	bk = e + bj
	aK = e + 96
	aj = e + 24
	s = r
	f = 0
	aL = 0
aa:
	bl = s + c
	aM = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	if 0 < aM {
		goto ab
	}
	if aL&255 == 0 {
		goto ac
	}
	ak = aM
ad:
	al = ak & 255
	g = s + 1
	if 0 <= base.I32_extend8_s(ak) {
		goto ae
	}
	t = 65533
	if g == z {
		goto af
	}
	am = ak & 255
	if 224 <= uint32(am) {
		goto ag
	}
	if uint32(am) < 194 {
		goto ah
	}
	ao = g
	bw = al & 31
ai:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ao+c))))
	bx = (cN ^ -128) & 255
	if 63 < uint32(bx) {
		o = ao
		j = t
		goto e
	}
	O = bw<<6 | bx
	ap = ao + 1
aj:
	by = 0
	if base.B2i32(O == by)&base.B2i32(Z < by) != 0 {
		goto L
	}
	if 65535 < uint32(O) {
		goto ak
	}
	o = ap
	j = O
e:
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(aj+f<<(uint(bz)%32)))) = uint16(j)
	aq = o
	bC = base.B2i32(j == 0)
	aO = f + bz
al:
	bD = aO - f
	if bD != 0 {
		goto am
	}
an:
	if g < aq {
		goto ao
	}
	bE = g
ap:
	bF = bE - s
	if bF != 0 {
		goto aq
	}
ar:
	ar = aq
	as = aO
	aP = 1
	bG = bC
as:
	if ar < z {
		goto at
	}
au:
	I = ar
	J = as
	b6 = bG
	b7 = base.B2i32(aP&255 == 0)
	goto p
u:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+132)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(x)+96)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cB = *(*int32)(unsafe.Add(a, uint32(bb)))
	a0 = cB
	B = bb
	goto j
av:
	cA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b == cA {
		a0 = W
		B = v
		goto j
	}
	x = v
	goto u
g:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(ag)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(af)
	cw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cx - aG
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n + aG<<(uint(ba)%32) + 24
	cy = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b-cy)+132))))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cz - aG
	h = ba
	goto a
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if K != a1 {
		goto aw
	}
	if b == u {
		goto ax
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	if b < ad {
		W = ad
		v = V
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if b < a3 {
		af = a3
		ag = ad
		n = V
		goto g
	}
	W = ad
	v = V
v:
	if W <= b {
		goto ay
	}
az:
	if b == u {
		goto aA
	}
	if a1 <= K {
		goto t
	}
	de = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if K < de {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cq = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aE+(b-cq)+132))))
	cs = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cr - cs
	h = 1
	goto a
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cn = *(*int32)(unsafe.Add(a, uint32(a2)))
	W = cn
	v = a2
	goto v
ax:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = co
	h = 0
	goto a
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b < a4 {
		af = a4
		ag = W
		n = v
		goto g
	}
	goto az
aA:
	if K != a1 {
		goto av
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cp
	h = 0
	goto a
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	Y = ct
	w = a5
	goto n
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b <= a7 {
		af = a7
		ag = Y
		n = w
		goto g
	}
	goto H
I:
	if Y != 0 {
		x = w
		goto u
	}
	a0 = 0
	B = w
	goto j
W:
	if b <= 0 {
		i = b
		goto d
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if -65 < aI {
		i = b
		goto d
	}
	ah = b - 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+ah))))
	if uint32((y+62)&255) <= 50 {
		goto aB
	}
	if ah <= 0 {
		i = b
		goto d
	}
	if -65 < base.I32_extend8_s(y) {
		i = b
		goto d
	}
	aJ = b - 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+aJ))))
	if uint32((N+32)&255) <= 20 {
		goto aC
	}
	if aJ <= 0 {
		i = b
		goto d
	}
	if -65 < base.I32_extend8_s(N) {
		i = b
		goto d
	}
	be = b - 3
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+be))))
	if 4 < uint32((bf+16)&255) {
		i = b
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>4))+uint32(_consts[148]))))
	if int32(uint32(cE)>>(uint(bf&7)%32))&1 != 0 {
		ai = be
		goto i
	}
	i = b
d:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = cG
	r = i
	Z = cH
	goto X
i:
	i = ai
	goto d
aB:
	if uint32(y) < 224 {
		ai = ah
		goto i
	}
	if uint32(y) <= 239 {
		goto aD
	}
	bc = int32(uint32(aI&240)>>4) + 24330649
	bd = y & 7
aE:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if int32(uint32(cD)>>(uint(bd)%32))&1 != 0 {
		ai = ah
		goto i
	}
	i = b
	goto d
aD:
	bc = y&15 + 9211293
	bd = int32(uint32(aI&224) >> 5)
	goto aE
w:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if int32(uint32(cF)>>(uint(bh)%32))&1 == 0 {
		i = b
		goto d
	}
	ai = aJ
	goto i
aF:
	bg = int32(uint32(y)>>4) + 24330649
	bh = N & 7
	goto w
aC:
	if 239 < uint32(N) {
		goto aF
	}
	bg = N&15 + 9211293
	bh = int32(uint32(y) >> 5)
	goto w
Y:
	z = bi
	goto Z
ab:
	aN = 1
	*(*uint16)(unsafe.Add(a, uint32(aj+f<<(uint(aN)%32)))) = uint16(aM)
	bm = s - r
	*(*uint8)(unsafe.Add(a, uint32(f+aK))) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(bm+bk))) = uint8(f)
	ar = s + aN
	as = f + aN
	aP = aL
	bG = 0
	goto as
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ak = cJ
	goto ad
ak:
	bA = aj + f<<1
	cO = int32(uint32(O)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(cO)
	bB = 2
	cP = O&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(bA+bB))) = uint16(cP)
	aq = ap
	bC = 0
	aO = f + bB
	goto al
ae:
	O = al
	ap = g
	goto aj
af:
	o = z
	j = t
	goto e
ag:
	if uint32(am) <= 239 {
		goto aG
	}
	if 244 < uint32(am) {
		goto aH
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bp)>>4))+uint32(_consts[149]))))
	bq = al - 240
	if int32(uint32(cL)>>(uint(bq)%32))&1 == 0 {
		goto aI
	}
	an = s + 2
	if z == an {
		goto aJ
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(an+c))))
	br = cM ^ -128
	if 63 < uint32(br&255) {
		o = an
		j = t
		goto e
	}
	bs = an
	bt = bp&63 | bq<<6
	bu = br
aK:
	bv = bs + 1
	if z == bv {
		goto aL
	}
	ao = bv
	bw = bu&255 | bt<<6
	goto ai
aG:
	bn = al & 15
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[150]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	if int32(uint32(cK)>>(uint(int32(uint32(bo)>>5))%32))&1 != 0 {
		bs = g
		bt = bn
		bu = bo & 63
		goto aK
	}
	o = g
	j = t
	goto e
aH:
	o = g
	j = t
	goto e
aI:
	o = g
	j = t
	goto e
aJ:
	o = z
	j = t
	goto e
aL:
	o = z
	j = t
	goto e
ah:
	o = g
	j = t
	goto e
am:
	base.MemoryFill(m, f+aK, s-r, bD)
	goto an
ao:
	bE = aq
	goto ap
aq:
	base.MemoryFill(m, s+(e-r+bj), f, bF)
	goto ar
at:
	if as < 32 {
		s = ar
		f = as
		aL = aP
		goto aa
	}
	goto au
h:
	k = au
	goto c
M:
	if uint32(A) < 224 {
		au = at
		goto h
	}
	if uint32(A) <= 239 {
		goto aM
	}
	bH = int32(uint32(aQ&240)>>4) + 24330649
	bI = A & 7
aN:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if int32(uint32(cR)>>(uint(bI)%32))&1 != 0 {
		au = at
		goto h
	}
	k = b
	goto c
aM:
	bH = A&15 + 9211293
	bI = int32(uint32(aQ&224) >> 5)
	goto aN
x:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if int32(uint32(cT)>>(uint(bM)%32))&1 == 0 {
		k = b
		goto c
	}
	au = aR
	goto h
aO:
	bL = int32(uint32(A)>>4) + 24330649
	bM = P & 7
	goto x
N:
	if 239 < uint32(P) {
		goto aO
	}
	bL = P&15 + 9211293
	bM = int32(uint32(A) >> 5)
	goto x
P:
	*(*uint16)(unsafe.Add(a, uint32(av+F<<1))) = uint16(bP)
	*(*uint8)(unsafe.Add(a, uint32(d+132+(aU-Q)))) = uint8(F)
	cW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = cW - Q
	*(*uint8)(unsafe.Add(a, uint32(F+aT))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = cY
	aA = F
	aY = aw
	goto V
aP:
	aV = 65533
	goto s
b:
	goto aP
Q:
	if uint32(l) <= 223 {
		goto aQ
	}
	if uint32(l) <= 239 {
		goto aR
	}
	bR = l & 7
	bS = int32(uint32(R)>>4)&11 + 24330649
aS:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if int32(uint32(cZ)>>(uint(bR)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	H = 65533
	goto k
aQ:
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	H = R&63 | l<<6 - 12288
	goto k
aR:
	bQ = 5
	bR = int32(uint32(R)>>(uint(bQ)%32)) & bQ
	bS = l&15 + 9211293
	goto aS
R:
	if uint32(G) <= 239 {
		goto aT
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[148]))))
	if int32(uint32(c1)>>(uint(G&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az
	H = 65533
	goto k
aT:
	bU = G & 15
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[150]))))
	if int32(uint32(c0)>>(uint(int32(uint32(l)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az
	aV = l<<6&4032 | bU<<12 | bT
	goto s
S:
	c3 = H&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(av+F<<1))) = uint16(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c5 = c4 - Q
	*(*uint8)(unsafe.Add(a, uint32(F+aT))) = uint8(c5)
	T = aa - 2
	bY = int32(uint32(H)>>10) - 10304
	goto T
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = c8
	goto K
}
