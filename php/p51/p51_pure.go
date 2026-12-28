//go:build !arm64 && !amd64

package p51

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p50"
	"math"
	"unsafe"
)

func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aa, dq, bG, bH, c, q, l, r, s, j, o, t, n, p, b, bI int32
	var J, ae, aU, az, ap, ab, bJ, u, af, aA, bK, aV, aW, dr, bL, aX int32
	var ds, bM, aB, K, dt, bN, aY, aZ, du, bO, a0, dv, bP, aC, ac, dw int32
	var bQ, dx, dy, bR, bS, d, f, g, h, i, a1, aq, bT, H, dz, dA int32
	var dB, a2, bU, a3, dC, a4, dD, dE, bV, dF, bW, bX, bY, dG, dH, v int32
	var bZ, ag, a5, b0, a6, dI, a7, dJ, dK, b1, dL, b2, a8, b3, b4, ar int32
	var dM, dN, dO, dP, b5, dQ, b6, dR, b7, a9, ba, bb, dS, bc, b8, dT int32
	var dU, b9, dV, ca, cb, aD, cc, dW, cd, O, dX, dY, dZ, ce, d0, cf int32
	var cg, ch, aE, d1, d2, d3, d4, ci, d5, bd, as, aF, d6, d7, d8, d9 int32
	var cj, ea, ck, aG, eb, ec, ed, ee, cl, ef, eg, cm, cn, be, eh, co int32
	var aH, ei, cp, ej, ek, cq, el, cr, em, aI, en, cs, eo, I, ep, at int32
	var bf, ct, bg, eq, bh, er, es, cu, et, aJ, cv, cw, cx, cy, eu, bi int32
	var ev, ew, ex, cz, ey, cA, cB, bj, ez, eA, eB, eC, cC, eD, aK, eE int32
	var eF, eG, eH, cD, eI, cE, aL, eJ, eK, eL, eM, cF, eN, eO, bk, eP int32
	var cG, bl, eQ, cH, eR, cI, eS, eT, ah, cJ, cK, cL, ai, cM, cN, eU int32
	var au, eV, eW, eX, eY, eZ, e0, e1, bm, cO, cP, cQ, cR, cS, bn, cT int32
	var cU, e2, e3, cV, cW, cX, bo, e4, cY, e5, aM, bp, av, cZ, aj, aN int32
	var e6, c0, e7, bq, e8, e9, br, fa, bs, fb, fc, fd, c1, aw, fe, c2 int32
	var ff, fg, aO, fh, fi, fj, fk, c3, c4, c5, fl, c6, c7, bt, fm, aP int32
	var bu, bv, fn, fo, fp, bw, aQ, bx, by, c8, c9, da, fq, db, bz, bA int32
	var dc, bB, fr, bC, dd, fs, ft, de, fu, df, dg, dh, di, fv, fw, aR int32
	var fx, ak, aS, fy, fz, dj, bD, fA, dk, aT, al, am, an, P, Q, R int32
	var S, T, U, V, W, X, Y, e, ao, L, ad, N, Z, fB, fC, dl int32
	var fD, fE, fF, w, x, y, z, A, B, C, D, E, F, k, G, fG int32
	var dm, dn, bE, do, dp, fH, bF, fI, fJ, fK, fL, fM, fN, fO, ax, ay int32
	var fP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dx, dA, dD, dJ, dN, dT, dY, d2, d7, ec, er, ew, eF, eK, fb, fi
	_, _ = fn, fs
	aa = 0
	dq = m.G0
	bG = dq - 224
	m.G0 = bG
	if l7 != 0 {
		goto t
	}
	bH = 12
u:
	c = l0
	q = l1
	l = l2
	r = l3
	s = l4
	j = l5
	o = l6
	t = l7
	n = l8
	p = l9
	b = bG
	bI = -1
	J = aa
	ae = aa
	aU = aa
	az = aa
	ap = aa
	ab = aa
	bJ = aa
	u = bH
v:
	if bI != 1 {
		goto w
	}
	d = ae
	f = aU
	g = az
	h = ap
	i = ab
	a1 = bJ
x:
	aq = 0
	if a1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	H = Fn9499(m, 1, j, 5)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	if H == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dA = Fn2343(m, c, q, l, h)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2 == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = bU + 2
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a3) < uint32(dC) {
		bW = a2
		bX = a3
		bY = bU
		goto B
	}
	a4 = a3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dD = Fn11736(m, c, a4, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = bV
	bX = a4
	bY = dF
B:
	dG = 8250
	*(*uint16)(unsafe.Add(a, uint32(bW+bY)+16)) = uint16(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = s
	v = J
	bZ = j - l
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = bZ - 2
	if uint32(a5) < uint32(f+u+g) {
		goto E
	}
	if ag == 0 {
		goto F
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	b7 = ag
	a9 = dR
	ba = a5
G:
	bb = a9 + 2
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bb) < uint32(dS) {
		ca = b7
		cb = a9
		aD = bb
		cc = ba
		goto H
	}
	bc = bb
	b8 = ba
I:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dT = Fn11736(m, c, bc, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = b9
	cb = dV
	aD = bc
	cc = b8
H:
	dW = 16189
	*(*uint16)(unsafe.Add(a, uint32(ca+cb)+16)) = uint16(dW)
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aD
	O = aD + f
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dX) <= uint32(O) {
		goto J
	}
	cf = cd
	cg = aD
K:
	if f != 0 {
		goto L
	}
M:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = O
	aE = O + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d1) <= uint32(aE) {
		goto N
	}
	ci = ch
O:
	d5 = 63
	*(*uint8)(unsafe.Add(a, uint32(aE+ci+15))) = uint8(d5)
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = aE
	as = cc - f
	if t&1 == 0 {
		goto P
	}
	aK = O + 2
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eE) <= uint32(aK) {
		goto Q
	}
	cD = bd
R:
	eI = 81
	*(*uint8)(unsafe.Add(a, uint32(aK+cD+15))) = uint8(eI)
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = aK
	aL = O + 3
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eJ) <= uint32(aL) {
		goto S
	}
	cF = cE
T:
	eN = 63
	*(*uint8)(unsafe.Add(a, uint32(aL+cF+15))) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = aL
	bk = as - 7
	if bk == 0 {
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bl = bk
V:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eQ = Fn27811(m, d, b+196, b+192, b+188, b+184)
	a = m.M
	if eQ == -1 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	cI = 0
	eS = Fn27811(m, d, cI, cI, b+188, b+184)
	a = m.M
	if eS == -1 {
		goto Y
	}
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(ah) <= uint32(H) {
		aM = ah
		goto i
	}
	cJ = ah - H
	cK = cJ & 3
	cL = 0
	if uint32(H-ah) <= 4294967292 {
		goto aa
	}
	cR = H
	cS = cL
ab:
	bn = cR
	cT = cS
	cU = cK
ac:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2<<2)+uint32(_consts[0])))
	cV = e3 + cT
	cW = 1
	cX = cU - cW
	if cX != 0 {
		bn = bn + cW
		cT = cV
		cU = cX
		goto ac
	}
	bo = cV
ad:
	if uint32(bo) <= uint32(bk) {
		aM = ah
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	e4 = base.I32_div_u_s(bo+(9-as), int32(3))
	cY = bl - e4
	if cY != 0 {
		bl = cY
		goto V
	}
	aM = ah
i:
	bp = as - 5
	if uint32(H) < uint32(aM) {
		goto ae
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if db != 0 {
		bz = db
		bA = bp
		goto l
	}
	bC = 2
	dd = bp
af:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fs = Fn11736(m, c, bC, 0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	fu = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = de
	dg = bC
	dh = fu
	di = dd
ag:
	fv = 15679
	*(*uint16)(unsafe.Add(a, uint32(df+dh)+16)) = uint16(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	aR = 0
	fx = Fn27811(m, d, aR, aR, aR, aR)
	a = m.M
	if fx != -1 {
		ak = v
		aS = di
		goto e
	}
j:
	al = v
	am = H
	an = 6
b:
	P = c
	Q = q
	R = l
	S = r
	T = s
	U = j
	V = o
	W = t
	X = n
	Y = p
	e = b
	ao = an
	L = al
	ad = am
	N = aq
	Z = u
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	if d&1 == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	if h&1 == 0 {
		goto aj
	}
ak:
	if N == 0 {
		goto k
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if fB&64 != 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	dl = fC - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	Fn9438(m, N)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		k = e
		G = Z
		goto a
	}
k:
	if ad != 0 {
		goto al
	}
am:
	if a1 == 0 {
		ax = e
		ay = ao
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	Fn11853(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		k = e
		G = Z
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bH = 11
	goto u
d:
	m.G0 = ax + 224
	return ay
a:
	fG = int32(m.ExcTag)
	fP = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fG == 0 {
		goto an
	}
	m.ExcPending = 1
ao:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aU
	af = Fn27955(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	aA = Fn27955(m, o)
	a = m.M
	bK = 3
	if uint32(j) <= uint32(l+2) {
		ax = b
		ay = bK
		goto d
	}
	if uint32(j) <= uint32(af+12) {
		ax = b
		ay = bK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	aV = Fn27810(m, 9088660)
	a = m.M
	if aV == -1 {
		goto m
	}
	aW = Fn27810(m, p)
	a = m.M
	if aW == -1 {
		goto m
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[2]))))
	if uint32(dr) < 216 {
		goto ap
	}
m:
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	K = -1
f:
	if K == -1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	aY = Fn27810(m, n)
	a = m.M
	if aY == -1 {
		goto n
	}
	aZ = Fn27810(m, p)
	a = m.M
	if aZ == -1 {
		goto n
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[2]))))
	if uint32(du) < 216 {
		goto ar
	}
n:
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	ac = -1
g:
	if ac == -1 {
		goto as
	}
	dx = 25636280
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
	bR = b + 16
	bS = b + 12
	if bS == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	d = ac
	f = af
	g = aA
	h = K
	i = dy
	a1 = 0
	goto x
ap:
	bL = 1
	aX = aV<<(uint(bL)%32) | aW<<16 | bL
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[2]))))
	bM = ds - 202
	if 8 < uint32(bM) {
		goto au
	}
	if int32(1)<<(uint(bM)%32)&263 == 0 {
		goto av
	}
	aB = Fn27977(m, 8)
	a = m.M
	if aB == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = aX
	K = aB
	goto f
au:
	K = aX
	goto f
av:
	K = aX
	goto f
aw:
	K = -1
	goto f
aq:
	dt = *(*int32)(unsafe.Add(a, _consts[3]))
	if dt == 28 {
		goto ax
	}
	bN = 1
ay:
	ax = b
	ay = bN
	goto d
ax:
	bN = 2
	goto ay
ar:
	bO = 1
	a0 = aY<<(uint(bO)%32) | aZ<<16 | bO
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2]))))
	bP = dv - 202
	if 8 < uint32(bP) {
		goto az
	}
	if int32(1)<<(uint(bP)%32)&263 == 0 {
		goto aA
	}
	aC = Fn27977(m, 8)
	a = m.M
	if aC == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = a0
	ac = aC
	goto g
az:
	ac = a0
	goto g
aA:
	ac = a0
	goto g
aB:
	ac = -1
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	dw = *(*int32)(unsafe.Add(a, _consts[3]))
	if K&1 == 0 {
		goto aC
	}
aD:
	if dw == 28 {
		goto aE
	}
	bQ = 1
aF:
	ax = b
	ay = bQ
	goto d
aC:
	Fn27978(m, K)
	a = m.M
	goto aD
aE:
	bQ = 2
	goto aF
at:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bT = 0
	P = c
	Q = q
	R = l
	S = r
	T = s
	U = j
	V = o
	W = t
	X = n
	Y = p
	e = b
	ao = bT
	L = J
	ad = bT
	N = aq
	Z = u
	goto c
z:
	al = J
	am = 0
	an = 8
	goto b
A:
	a4 = 2
	goto C
h:
	al = v
	am = H
	an = aT
	goto b
o:
	aT = 3
	goto h
aG:
	dj = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD == dj {
		al = ak
		am = H
		an = dj
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(bD+fA)+16)) = uint8(dk)
	al = ak
	am = H
	an = dk
	goto b
E:
	if ag != 0 {
		goto aH
	}
	a7 = g
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dJ = Fn11736(m, c, a7, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = b1
	a8 = a7
	b3 = dL
aJ:
	if g != 0 {
		goto aK
	}
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = a8
	ar = a8 + 1
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dM) <= uint32(ar) {
		goto aM
	}
	b5 = b4
aN:
	dQ = 32
	*(*uint8)(unsafe.Add(a, uint32(b5+ar+15))) = uint8(dQ)
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = ar
	b7 = b6
	a9 = ar
	ba = j - 1
	goto G
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a6 = b0 + g
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a6) < uint32(dI) {
		b2 = ag
		a8 = a6
		b3 = b0
		goto aJ
	}
	a7 = a6
	goto aI
aK:
	base.MemoryCopy(m, b2+b3+16, o, g)
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dN = Fn11736(m, c, ar, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = dP
	goto aN
F:
	bc = 2
	b8 = a5
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dY = Fn11736(m, c, O, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = ce
	cg = d0
	goto K
L:
	base.MemoryCopy(m, cf+cg+16, n, f)
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	d2 = Fn11736(m, c, aE, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = d4
	goto O
e:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fy != 0 {
		goto aO
	}
aP:
	goto aG
U:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aM = e5
	goto i
p:
	al = v
	am = H
	an = 4
	goto b
P:
	aF = O + 2
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d6) <= uint32(aF) {
		goto aQ
	}
	cj = bd
aR:
	ea = 66
	*(*uint8)(unsafe.Add(a, uint32(aF+cj+15))) = uint8(ea)
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aF
	aG = O + 3
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eb) <= uint32(aG) {
		goto aS
	}
	cl = ck
aT:
	ef = 63
	*(*uint8)(unsafe.Add(a, uint32(aG+cl+15))) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	cm = as - 7
	if uint32(cm) < 8 {
		P = c
		Q = q
		R = l
		S = r
		T = s
		U = j
		V = o
		W = t
		X = n
		Y = p
		e = b
		ao = 3
		L = v
		ad = H
		N = aq
		Z = u
		goto c
	}
	cn = as - 5
	be = int32(uint32(cm)>>2) * 3
	eh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	co = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aH = 4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be - aH
	ei = Fn27811(m, d, b+196, b+192, b+188, b+184)
	a = m.M
	if ei == -1 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	ek = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ek + aH
	cq = 0
	el = Fn27811(m, d, cq, cq, b+188, b+184)
	a = m.M
	if el == -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	I = Fn7280(m, H, be-eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(cn) < uint32(at) {
		goto aY
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf != 0 {
		goto aZ
	}
	bh = at
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	er = Fn11736(m, c, bh, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	et = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aJ = bh
	cv = cu
	cw = et
a1:
	if at != 0 {
		goto a2
	}
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = aJ
	eu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bi = aJ + 2
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ev) <= uint32(bi) {
		goto a4
	}
	cA = aJ
	cB = cy
a5:
	bj = cn - eu
	ez = 15679
	*(*uint16)(unsafe.Add(a, uint32(cA+cB)+16)) = uint16(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = bi
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if eB&64 != 0 {
		ak = I
		aS = bj
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = eC - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		ak = I
		aS = bj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn9438(m, I)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	ak = I
	aS = bj
	goto e
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	d7 = Fn11736(m, c, aF, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = d9
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	ec = Fn11736(m, c, aG, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = ee
	goto aT
aV:
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	if cp != 1 {
		goto a6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if co == ej {
		goto o
	}
	goto aW
a6:
	switch cp - 25 {
	case 0:
		goto p
	default:
		aT = 6
		goto h
	case 3:
		P = c
		Q = q
		R = l
		S = r
		T = s
		U = j
		V = o
		W = t
		X = n
		Y = p
		e = b
		ao = 5
		L = v
		ad = H
		N = aq
		Z = u
		goto c
	}
aX:
	cr = 6
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	if em != 1 {
		aT = cr
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	aI = 0
	en = Fn27811(m, d, aI, aI, aI, aI)
	a = m.M
	if en == -1 {
		aT = cr
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	cs = aH + 4
	if uint32(cs) < uint32(be) {
		aH = cs
		goto aU
	}
	goto o
aY:
	P = c
	Q = q
	R = l
	S = r
	T = s
	U = j
	V = o
	W = t
	X = n
	Y = p
	e = b
	ao = 6
	L = I
	ad = H
	N = I
	Z = u
	goto c
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = ct + at
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bg) < uint32(eq) {
		aJ = bg
		cv = bf
		cw = ct
		goto a1
	}
	bh = bg
	goto a0
a2:
	cx = 16
	base.MemoryCopy(m, cv+cw+cx, I+cx, at)
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	ew = Fn11736(m, c, bi, 0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	ey = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = ey
	cB = cz
	goto a5
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eF = Fn11736(m, c, aK, 0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = eH
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eK = Fn11736(m, c, aL, 0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = eM
	goto T
W:
	cH = *(*int32)(unsafe.Add(a, _consts[3]))
	if cH != 1 {
		goto a7
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cG == eR {
		goto j
	}
	goto X
a7:
	switch cH - 25 {
	case 0:
		goto p
	default:
		goto j
	case 3:
		P = c
		Q = q
		R = l
		S = r
		T = s
		U = j
		V = o
		W = t
		X = n
		Y = p
		e = b
		ao = 5
		L = v
		ad = H
		N = aq
		Z = u
		goto c
	}
Y:
	eT = *(*int32)(unsafe.Add(a, _consts[3]))
	if eT != 1 {
		goto j
	}
	goto Z
aa:
	ai = H
	cM = cL
	cN = cJ & -4
a8:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ai+3))))
	au = 2
	eV = *(*int32)(unsafe.Add(a, uint32(eU<<(uint(au)%32))+uint32(_consts[0])))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(ai+au))))
	eX = *(*int32)(unsafe.Add(a, uint32(eW<<(uint(au)%32))+uint32(_consts[0])))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY<<(uint(au)%32))+uint32(_consts[0])))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<(uint(au)%32))+uint32(_consts[0])))
	bm = eV + (eX + (eZ + (e1 + cM)))
	cO = 4
	cP = ai + cO
	cQ = cN - cO
	if cQ != 0 {
		ai = cP
		cM = bm
		cN = cQ
		goto a8
	}
	if cK == 0 {
		bo = bm
		goto ad
	}
	cR = cP
	cS = bm
	goto ab
l:
	dc = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = dc + 2
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bB) < uint32(fr) {
		df = bz
		dg = bB
		dh = dc
		di = bA
		goto ag
	}
	bC = bB
	dd = bA
	goto af
ae:
	av = H
	cZ = bp
a9:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	e6 = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[0])))
	if e6 == 1 {
		goto ba
	}
	if aj == 0 {
		goto bb
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	br = e9 + 1
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(br) < uint32(fa) {
		c1 = aj
		aw = br
		goto bc
	}
	bs = br
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fb = Fn11736(m, c, bs, 0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = fd
	aw = bs
bc:
	fe = 61
	*(*uint8)(unsafe.Add(a, uint32(c1+aw+15))) = uint8(fe)
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aw
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ff)>>4))+uint32(_consts[4]))))
	aO = aw + 1
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(fh) <= uint32(aO) {
		goto be
	}
	c3 = c2
bf:
	c4 = 15
	*(*uint8)(unsafe.Add(a, uint32(c3+aO+c4))) = uint8(fg)
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = aO
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(fl&c4)+uint32(_consts[4]))))
	c7 = -3
	bt = aw + 2
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bt) < uint32(fm) {
		bw = c5
		aQ = bt
		bx = c6
		by = c7
		goto q
	}
	aP = bt
	bu = c6
	bv = c7
r:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fn = Fn11736(m, c, aP, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = fp
	aQ = aP
	bx = bu
	by = bv
q:
	*(*uint8)(unsafe.Add(a, uint32(bw+aQ+15))) = uint8(bx)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = aQ
	c9 = cZ + by
	da = av + 1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(da) < uint32(fq) {
		av = da
		cZ = c9
		goto a9
	}
	bz = c8
	bA = c9
	goto l
ba:
	if aj == 0 {
		goto bg
	}
	c0 = -1
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bq = e7 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(e8) <= uint32(bq) {
		aP = bq
		bu = aN
		bv = c0
		goto r
	}
	bw = aj
	aQ = bq
	bx = aN
	by = c0
	goto q
bg:
	aP = 1
	bu = aN
	bv = -1
	goto r
bb:
	bs = 1
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fi = Fn11736(m, c, aO, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = fk
	goto bf
aO:
	fz = *(*int32)(unsafe.Add(a, _consts[5]))
	if fz == 0 {
		v = ak
		bZ = aS
		goto D
	}
	goto aP
ah:
	Fn27978(m, d)
	a = m.M
	goto ai
aj:
	Fn27978(m, h)
	a = m.M
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	Fn9438(m, ad)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		k = e
		G = Z
		goto a
	}
	goto am
an:
	dm = int32(fP)
	m.G0 = k
	dn = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = k + 12
	dp = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if dp == 0 {
		goto s
	}
	if do == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if fH == do {
		goto bh
	}
	bF = 0
bi:
	if bF != 0 {
		goto bj
	}
	Fn12098(m, bE, dn)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bF = dp
	goto bi
bj:
	fI = *(*int32)(unsafe.Add(a, uint32(k)+220))
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+216))
	fK = *(*int32)(unsafe.Add(a, uint32(k)+212))
	fL = *(*int32)(unsafe.Add(a, uint32(k)+208))
	fM = *(*int32)(unsafe.Add(a, uint32(k)+204))
	fN = *(*int32)(unsafe.Add(a, uint32(k)+200))
	c = w
	q = x
	l = y
	r = z
	s = A
	j = B
	o = C
	t = D
	n = E
	p = F
	b = k
	bI = bF
	J = fN
	ae = fL
	aU = fI
	az = fJ
	ap = fK
	ab = fM
	bJ = dn
	u = G
	goto v
}
func Fn4372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, bP, b, z, aA, bQ, P, bR, bS, aB, bT, bU, bV, A, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, bW, bX, d, h, i, aN, bY int32
	var bZ, b0, b1, aO, b2, b3, aP, b4, b5, B, x, n, b6, Q, b7, R int32
	var b8, b9, ca, aQ, cb, cc, cd, S, ce, cf, cg, ch, o, ci, cj, ck int32
	var aR, cl, aS, cm, cn, C, co, cp, aT, cq, cr, cs, ct, cu, p, cv int32
	var cw, cx, aU, cy, aV, cz, cA, cB, aW, cC, aX, cD, q, cE, cF, aY int32
	var cG, aZ, cH, a0, cI, a1, a2, a3, r, f, s, D, cJ, cK, cL, cM int32
	var a4, cN, cO, cP, cQ, a5, a6, cR, cS, c, t, g, T, E, cT, U int32
	var u, a7, V, a8, W, a9, X, ba, bb, bc, Y, cU, bd, Z, be, bf int32
	var F, cV, j, cW, cX, cY, cZ, c0, aa, G, c1, ab, v, bg, ac, bh int32
	var ad, bi, ae, bj, bk, bl, af, c2, bm, ag, bn, bo, H, c3, k, I int32
	var bp, c4, c5, c6, bq, c7, br, c8, bs, bt, J, c9, da, bu, ah, ai int32
	var bv, db, dc, aj, ak, dd, bw, al, bx, K, L, de, by, df, dg, bz int32
	var am, bA, an, ao, ap, dh, di, bB, y, aq, N, dj, ar, as, w, bC int32
	var at, bD, au, bE, av, bF, bG, bH, aw, dk, bI, ax, bJ, bK, O, dl int32
	var l, dm, dn, do, dp, dq, bL, dr, ds, dt, du, bM, dv, bN, dw, dx int32
	var dy, bO, dz, dA, ay, dB, dC, dD, dE, dF, dG, az, dH, dI, dJ, dK int32
	var dL, dM int32
	_, _, _, _, _, _, _ = cX, cZ, db, dn, dp, ds, dE
	e = 0
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(z) {
		goto w
	}
	if z == 0 {
		d = e
		h = e
		goto f
	}
	P = l0 + 48
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bR == 4 {
		goto x
	}
	aB = 1
	bT = Fn9548(m, P, b+120, aB)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto n
	}
	aG = 0
	aH = P
	aI = aB
y:
	aJ = aG
	aK = aH
	aL = aI
	aM = 9
z:
	Fn9525(m, aM, aL, 0, aJ, aK)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = i - 24
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bY == 0 {
		goto A
	}
	aO = i - 52
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = 1
	b4 = Fn4364(m, b2, b3, aP, aP)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = B & -16
	n = i - 48
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = i - 44
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = B & 15
	switch R - 7 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	case 3:
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(cD) {
		goto E
	}
	if R != 0 {
		r = R
		f = x
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	a2 = a1&-16 | B
	a3 = a1 & 15
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2 | a3
	r = a3
	f = a2
g:
	s = i - 88
	D = i - 80
	cJ = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(cJ)
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(D))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cL = Fn11253(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cL
	if r == 12 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f&96 != 0 {
		goto F
	}
	ay = 0
	dB = Fn4366(m, s, b+104, a5, ay, ay, ay)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		goto k
	}
G:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = Fn11301(m, dD, b+104)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	az = 0
	dH = Fn4366(m, s, b+104, dG, az, az, az)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 0 {
		goto G
	}
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	*(*int32)(unsafe.Add(a, uint32(Q))) = b7
	dJ = Fn27948(m, D, 9209722)
	a = m.M
	if dJ == 0 {
		goto b
	}
	Fn11796(m, l1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
H:
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	Fn4327(m, dL, s)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
I:
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	d = A
	h = bX
	goto f
w:
	aA = 0
	Fn9524(m, aA, 3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		aJ = aA
		aK = e
		aL = e
		aM = 1
		goto z
	}
a:
	return
n:
	if z == 1 {
		d = e
		h = e
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bV != 1 {
		goto J
	}
	A = 0
K:
	aC = 3
	if z != aC {
		d = A
		h = e
		goto f
	}
	aD = l0 + 80
	aE = 7
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF == aE {
		goto I
	}
	if aF == 1 {
		d = A
		h = e
		goto f
	}
	aG = aE
	aH = aD
	aI = aC
	goto y
x:
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	goto n
J:
	A = l0 - -64
	goto K
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
B:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(cu) {
		goto L
	}
	if d != 0 {
		goto M
	}
	if B&96 != 0 {
		goto N
	}
	aX = 0
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	r = 7
	f = x
	goto g
D:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ch != 2 {
		goto P
	}
	if d == 0 {
		goto Q
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	co = Fn9626(m, d, C, C, C, n, b+104)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto R
	}
	r = 10
	f = x
	goto g
C:
	if d != 0 {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	S = cd
T:
	if h == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ce == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)+188))
	if cf == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h
p:
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	r = 8
	f = x
	goto g
S:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b8 != 6 {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = Fn10037(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aQ != 0 {
		S = aQ
		goto T
	}
	Fn9532(m, 2, 8513718, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
V:
	Fn9530(m, 2, 4, d)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
U:
	Fn9533(m, 3, 8583872, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
P:
	o = Fn10019(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 16
	Fn11872(m, 8682674, b+48)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aR&64 != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = cl - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto b
	}
	if aR&128 != 0 {
		goto W
	}
	Fn9438(m, o)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
W:
	Fn27978(m, o)
	a = m.M
	goto b
Q:
	Fn9532(m, 2, 8681477, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
R:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT != 0 {
		goto X
	}
	Fn11871(m, 8724953, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn11871(m, 8580213, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9438(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
L:
	p = Fn10019(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p + 16
	Fn11872(m, 8682277, b - -64)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aU&64 != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = cy - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto b
	}
	if aU&128 != 0 {
		goto Y
	}
	Fn9438(m, p)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
Y:
	Fn27978(m, p)
	a = m.M
	goto b
M:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cA != 4 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW < 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	r = 7
	f = x
	goto g
Z:
	Fn9530(m, 2, 0, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
aa:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
N:
	aX = -1
	goto O
E:
	q = Fn10019(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + aY
	Fn11872(m, 8682347, b+aY)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aZ&64 != 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto b
	}
	if aZ&128 != 0 {
		goto ab
	}
	Fn9438(m, q)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
ab:
	Fn27978(m, q)
	a = m.M
	goto b
o:
	a4 = 0
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = Fn4365(m, s, a4, a4, cN)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto o
	}
	cQ = Fn27948(m, D, 9209722)
	a = m.M
	if cQ != 0 {
		goto H
	}
	goto b
F:
	a6 = 0
	cR = Fn4366(m, s, b+104, a5|f, a6, a6, b+88)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto k
	}
ac:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f&64 != 0 {
		goto ad
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < aa {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa <= 47 {
		goto ae
	}
af:
	ab = b + 72
	v = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ac = base.B2i32(bg == 45)
	bh = t + ac
	ad = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	if base.B2i32(ad == 48)&base.B2i32(2 <= uint32(G)) != 0 {
		k = v
		goto c
	}
	bi = G - ac
	if 10 < bi {
		k = v
		goto c
	}
	if base.B2i32(bi == 10)&base.B2i32(51 <= ad) != 0 {
		k = v
		goto c
	}
	ae = ad - 48
	*(*int32)(unsafe.Add(a, uint32(ab))) = ae
	if bg == 45 {
		goto ag
	}
	bj = 1
ah:
	if G != bj {
		goto ai
	}
	H = ae
aj:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if c3 == 45 {
		goto ak
	}
	if H < 0 {
		k = v
		goto c
	}
al:
	k = 1
c:
	if k == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c4&4 != 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br+(c8|I)<<2)))
	if bs == -1 {
		ah = bp
		goto l
	}
	bt = bs
an:
	J = bt + br
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if c9 != I {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if da != 0 {
		goto q
	}
	ai = J
r:
	ap = ai
ao:
	if ap != 0 {
		goto ap
	}
	dh = Fn11253(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < aq {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aq <= 47 {
		goto aq
	}
ar:
	ar = y + 16
	as = b + 124
	w = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = base.B2i32(bC == 45)
	bD = ar + at
	au = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	if base.B2i32(au == 48)&base.B2i32(2 <= uint32(N)) != 0 {
		l = w
		goto d
	}
	bE = N - at
	if 10 < bE {
		l = w
		goto d
	}
	if base.B2i32(bE == 10)&base.B2i32(51 <= au) != 0 {
		l = w
		goto d
	}
	av = au - 48
	*(*int32)(unsafe.Add(a, uint32(as))) = av
	if bC == 45 {
		goto as
	}
	bF = 1
at:
	if N != bF {
		goto au
	}
	O = av
av:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dl == 45 {
		goto aw
	}
	if O < 0 {
		l = w
		goto d
	}
ax:
	l = 1
d:
	if l == 0 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dn = Fn11302(m, bB, dm, b+72)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
ay:
	bL = b + 72
az:
	dr = *(*int32)(unsafe.Add(a, uint32(bL)))
	ds = Fn11300(m, dr, b+104)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
s:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if du == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dv = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dv - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9438(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
t:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bO = 0
	dz = Fn4366(m, s, b+104, dy|f, bO, bO, b+88)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto ac
	}
	goto k
ad:
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < T {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T <= 47 {
		goto aA
	}
aB:
	U = b + 72
	u = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = base.B2i32(a7 == 45)
	a8 = t + V
	W = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if base.B2i32(W == 48)&base.B2i32(2 <= uint32(E)) != 0 {
		j = u
		goto e
	}
	a9 = E - V
	if 10 < a9 {
		j = u
		goto e
	}
	if base.B2i32(a9 == 10)&base.B2i32(51 <= W) != 0 {
		j = u
		goto e
	}
	X = W - 48
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	if a7 == 45 {
		goto aC
	}
	ba = 1
aD:
	if E != ba {
		goto aE
	}
	F = X
aF:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cV == 45 {
		goto aG
	}
	if F < 0 {
		j = u
		goto e
	}
aH:
	j = 1
e:
	if j == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cX = Fn11302(m, g, cW, b+104)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto s
j:
	cZ = Fn11285(m, g, c, b+104)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto s
aA:
	if T != 45 {
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((cT-58)&255) < 246 {
		goto j
	}
	goto aB
aC:
	ba = 2
	goto aD
aE:
	bb = V ^ -1 + E
	bc = X
	Y = a8 + 1
aI:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bd = (cU - 48) & 255
	if 9 < uint32(bd) {
		j = u
		goto e
	}
	Z = bc*10 + bd
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	be = 1
	bf = bb - be
	if bf != 0 {
		bb = bf
		bc = Z
		Y = Y + be
		goto aI
	}
	F = Z
	goto aF
aG:
	if F-1 < 0 {
		j = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - F
	goto aH
h:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv == 0 {
		goto aJ
	}
	aj = bv
aK:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ak+(dd|aj)<<2)))
	if bw == -1 {
		goto aL
	}
	al = bw + ak
	bx = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bx == c {
		an = al
		goto u
	}
	K = al
	L = bx
aM:
	de = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if de != aj {
		goto m
	}
	if L == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(L)+12))
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by != df {
		goto m
	}
	dg = Fn27942(m, L+16, c+16, by)
	a = m.M
	if dg == 0 {
		an = K
		goto u
	}
m:
	bz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bz == -1 {
		goto aN
	}
	am = bz + ak
	bA = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bA != c {
		K = am
		L = bA
		goto aM
	}
	an = am
u:
	ao = an
v:
	ap = ao
	goto ao
ae:
	if aa != 45 {
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((c1-58)&255) < 246 {
		goto h
	}
	goto af
ag:
	bj = 2
	goto ah
ai:
	bk = ac ^ -1 + G
	bl = ae
	af = bh + 1
aO:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bm = (c2 - 48) & 255
	if 9 < uint32(bm) {
		k = v
		goto c
	}
	ag = bl*10 + bm
	*(*int32)(unsafe.Add(a, uint32(ab))) = ag
	bn = 1
	bo = bk - bn
	if bo != 0 {
		bk = bo
		bl = ag
		af = af + bn
		goto aO
	}
	H = ag
	goto aj
ak:
	if H-1 < 0 {
		k = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0 - H
	goto al
l:
	ai = ah
	goto r
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(I) < uint32(c5) {
		goto aP
	}
aQ:
	ai = 0
	goto r
aP:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = c6 + I<<4
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if c7 != 0 {
		ah = bq
		goto l
	}
	goto aQ
aR:
	ah = bp
	goto l
q:
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bu != -1 {
		bt = bu
		goto an
	}
	goto aR
aJ:
	db = Fn11765(m, c)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = dc
	goto aK
aL:
	ao = 0
	goto v
aN:
	ao = 0
	goto v
ap:
	bL = ap
	goto az
i:
	dp = Fn11285(m, bB, y, b+72)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ay
aq:
	if aq != 45 {
		goto i
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((dj-58)&255) < 246 {
		goto i
	}
	goto ar
as:
	bF = 2
	goto at
au:
	bG = at ^ -1 + N
	bH = av
	aw = bD + 1
aS:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bI = (dk - 48) & 255
	if 9 < uint32(bI) {
		l = w
		goto d
	}
	ax = bH*10 + bI
	*(*int32)(unsafe.Add(a, uint32(as))) = ax
	bJ = 1
	bK = bG - bJ
	if bK != 0 {
		bG = bK
		bH = ax
		aw = aw + bJ
		goto aS
	}
	O = ax
	goto av
aw:
	if O-1 < 0 {
		l = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0 - O
	goto ax
}
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, bq, b, am, d, g, e, f, c, an, ao, ap, B, br, aq, bs int32
	var bt, s, O, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ar, bT, bU, bV int32
	var as, bW, bX, bY, bZ, b0, at, b1, C, au, b2, b3, P, av, b4, aw int32
	var ax, Q, b5, b6, b7, ay, b8, k, b9, h, D, E, ca, az, R, S int32
	var T, aA, aB, aC, U, aD, V, cb, aE, t, cc, aF, cd, ce, cf, F int32
	var cg, ch, aG, ci, aH, cj, ck, aI, G, H, aJ, aK, W, X, Y, aL int32
	var aM, aN, Z, aO, aa, cl, aP, u, v, cm, aQ, cn, co, cp, cq, I int32
	var J, aR, aS, ab, ac, ad, aT, aU, aV, ae, aW, af, cr, aX, w, x int32
	var cs, aY, ct, cu, cv, cw, K, aZ, cx, a0, y, cy, a1, cz, cA, cB int32
	var cC, L, cD, cE, a2, cF, a3, cG, cH, cI, a4, a5, cJ, cK, cL, cM int32
	var cN, cO, ag, N, cP, a6, p, cQ, a7, cR, a8, a9, ba, cS, bb, bc int32
	var cT, ah, ai, aj, q, r, cU, z, cV, cW, cX, cY, cZ, c0, bd, be int32
	var bf, c1, c2, bg, c3, c4, bh, bi, j, i, l, n, bj, c5, bk, c6 int32
	var c7, c8, c9, da, db, dc, bl, dd, de, df, dg, dh, bm, bn, ak, bo int32
	var bp, di, al, dj, dk, dl, dm, dn, do, A int32
	var dp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bA, bG, bN, bX, b2, b6, ce, cj, co, cu, cA, cG, cX, c3
	o = 0
	bq = m.G0
	b = bq - 8624
	m.G0 = b
	am = 25636236
	d = o
	g = o
	e = o
	f = o
	c = o
	an = o
	ao = -1
p:
	if ao != 1 {
		goto q
	}
	j = d
	i = g
	l = e
	n = f
	bj = an
r:
	if bj == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	if bl != 0 {
		goto t
	}
u:
	de = 0
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	df = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Fn9438(m, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
f:
	A = 0
c:
	m.G0 = b + 8624
	return A
a:
	dh = int32(m.ExcTag)
	dp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dh == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return 0
q:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
	B = 1
	switch l3 {
	case 0:
	case 1:
		goto y
	case 2:
		goto z
	default:
		A = B
		goto c
	}
	if l7 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	k = Fn27955(m, l7)
	a = m.M
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if b9 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	D = Fn11250(m, h, 9067148, 9)
	a = m.M
	if D == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(ca) <= uint32(l5) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	az = E + 16
	R = 0
	if l5 == R {
		V = R
		goto h
	}
	S = az
	T = l4
	aA = l5
A:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aB == aC {
		goto B
	}
	V = aB - aC
h:
	if V != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	cb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cb&64 != 0 {
		goto C
	}
	aE = 262
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aE
	t = Fn9485(m, l8&-8+24)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aF = t + 16
	if l8 != 0 {
		goto E
	}
F:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(l8+aF))) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(D))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	ce = Fn11292(m, h, 9067128, 14, b+8584)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	F = Fn11250(m, h, 9122258, 15)
	a = m.M
	if F != 0 {
		goto G
	}
H:
	aI = *(*int32)(unsafe.Add(a, _consts[21]))
	if aI == 0 {
		goto b
	}
	if aI&2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	G = Fn11250(m, h, 9087497, 11)
	a = m.M
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if uint32(aJ) <= uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	aK = H + 16
	W = 0
	if k == W {
		aa = W
		goto i
	}
	X = aK
	Y = l7
	aL = k
I:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aM == aN {
		goto J
	}
	aa = aM - aN
i:
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = H
	cl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cl&64 != 0 {
		goto K
	}
	aP = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aP
	u = aJ - k
	v = Fn9485(m, u&-8+24)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aQ = v + 16
	if u != 0 {
		goto M
	}
N:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aQ))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(G))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	co = Fn11292(m, h, 9087492, 16, b+8584)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
d:
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cq&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	I = Fn11250(m, h, 9099408, 8)
	a = m.M
	if I == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if uint32(aR) <= uint32(k) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	aS = J + 16
	ab = 0
	if k == ab {
		af = ab
		goto j
	}
	ac = aS
	ad = l7
	aT = k
O:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aU == aV {
		goto P
	}
	af = aU - aV
j:
	if af != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = J
	cr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if cr&64 != 0 {
		goto Q
	}
	aX = 262
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aX
	w = aR - k
	x = Fn9485(m, w&-8+24)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aY = x + 16
	if w != 0 {
		goto S
	}
T:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aY))) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(I))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cu = Fn11292(m, h, 9099403, 13, b+8584)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
e:
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cw&4 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	K = Fn11250(m, h, 9110428, 11)
	a = m.M
	if K == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aZ
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cx&64 != 0 {
		goto U
	}
	a0 = 262
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a0
	y = Fn9485(m, l5&-8+24)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	a1 = y + 16
	if l5 != 0 {
		goto W
	}
X:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+a1))) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cA = Fn11292(m, h, 9109845, 16, b+8584)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
k:
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cC&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	L = Fn11250(m, h, 9111356, 15)
	a = m.M
	if L == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	cD = Fn11845(m, 4096, 8558951, b+80)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if cF&64 != 0 {
		goto Y
	}
	a3 = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(L))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cG = Fn11292(m, h, 9111330, 20, b+8584)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l6
	if cI == 47 {
		goto aa
	}
	a4 = 8561864
ab:
	a5 = Fn11843(m, b+8580, 4096, a4, b - -64)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Fn11754(m, b+296, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cN = Fn11290(m, am, cM, a5, b+336)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Fn9438(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bd = g
	be = e
	bf = f
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn11761(m, b+296)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	A = B
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bE = Fn11843(m, b+352, 0, 8573976, b+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bG = Fn9096(m, 0, b+352)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bI = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn9438(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = Fn11843(m, b+352, 0, 8433078, b+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bN = Fn9096(m, 0, b+352)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bP = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn9438(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bR = Fn9097(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	ar = Fn4871(m, l1, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if ar == 0 {
		goto ae
	}
	C = c
	au = ar
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = C
	b2 = Fn4873(m, l1, 0, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	P = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = C
	av = 8192
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = b4 - P
	if uint32(av) <= uint32(aw) {
		goto ag
	}
	ax = aw
ah:
	Q = Fn9235(m, au, b+384, ax)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = C
	b6 = Fn8985(m, b+384, Q)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ay = P + Q
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay != b8 {
		P = ay
		goto l
	}
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	if br == 47 {
		goto ai
	}
	aq = 8561864
aj:
	bs = Fn11843(m, b+8580, 4096, aq, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	s = b + 364
	O = 17
	bu = Fn11413(m, 8465696, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bu
	bv = Fn11413(m, 8472285, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bv
	bw = Fn11413(m, 8708651, 14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	bx = Fn11413(m, 8876303, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bx
	by = Fn11413(m, 8754928, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	bA = Fn11480(m, bz, b+364)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Fn9438(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto f
ai:
	aq = 8558951
	goto aj
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bU = Fn4889(m, l0, l1, b+276)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	at = Fn4871(m, l1, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	C = at
	au = at
	goto af
ak:
	as = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if as == 0 {
		A = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bW = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	bX = Fn10001(m, bW, 0, 8580213, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn9438(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	A = B
	goto c
ag:
	ax = av
	goto ah
B:
	U = 1
	aD = aA - U
	if aD != 0 {
		S = S + U
		T = T + U
		aA = aD
		goto A
	}
	V = R
	goto h
C:
	aE = 6
	goto D
E:
	base.MemoryCopy(m, aF, l5+az, l8)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l6
	cg = Fn11845(m, 4096, 8558951, b+96)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	ci = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if ci&64 != 0 {
		goto al
	}
	aH = 262
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aG
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cj = Fn11292(m, h, 9122232, 20, b+8584)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto H
al:
	aH = 6
	goto am
J:
	Z = 1
	aO = aL - Z
	if aO != 0 {
		X = X + Z
		Y = Y + Z
		aL = aO
		goto I
	}
	aa = W
	goto i
K:
	aP = 6
	goto L
M:
	base.MemoryCopy(m, aQ, k+aK, u)
	goto N
P:
	ae = 1
	aW = aT - ae
	if aW != 0 {
		ac = ac + ae
		ad = ad + ae
		aT = aW
		goto O
	}
	af = ab
	goto j
Q:
	aX = 6
	goto R
S:
	base.MemoryCopy(m, aY, k+aS, w)
	goto T
U:
	a0 = 6
	goto V
W:
	base.MemoryCopy(m, a1, l4, l5)
	goto X
Y:
	a3 = 6
	goto Z
aa:
	a4 = 8558951
	goto ab
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn11761(m, b+296)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bg
	c3 = 25636280
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 112
	bh = b + 112
	bi = b + 108
	if bi == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	j = c4
	i = z
	l = q
	n = r
	bj = bg
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	ag = 0
	if l5 == ag {
		p = ag
		goto m
	}
	N = l5
ap:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(N+(l4-1)))))
	if 47 != cP {
		goto aq
	}
	p = l4 + N - 1
m:
	if p != 0 {
		goto ar
	}
	q = e
	r = f
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cU = *(*int32)(unsafe.Add(a, _consts[23]))
	z = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, b+296, 8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if z != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	cW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	cX = Fn11310(m, am, cW, a5)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bd = z
	be = q
	bf = r
	goto ad
aq:
	a6 = N - 1
	if a6 != 0 {
		N = a6
		goto ap
	}
	p = ag
	goto m
ar:
	cQ = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(cQ)
	if l4 == p {
		goto at
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if cR == 47 {
		goto au
	}
	bb = p - l4
	*(*int32)(unsafe.Add(a, _consts[24])) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	bc = Fn9495(m, l4, bb)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ah = bc
	ai = f
	aj = bc
n:
	*(*int32)(unsafe.Add(a, _consts[9])) = aj
	q = ah
	r = ai
	goto as
at:
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = a7
	ah = e
	ai = f
	aj = a7
	goto n
au:
	a8 = l4 + 1
	a9 = p - a8
	*(*int32)(unsafe.Add(a, _consts[24])) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	ba = Fn9495(m, a8, a9)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ah = e
	ai = ba
	aj = ba
	goto n
ao:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn10120(m, i, b+280)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	if bk != 0 {
		goto av
	}
aw:
	c7 = 0
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Fn9438(m, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn11612(m, i)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn9438(m, i)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn11796(m, b+280)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto v
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn9438(m, bk)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 0
	goto aw
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	Fn9438(m, bl)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 0
	goto u
w:
	bm = int32(dp)
	m.G0 = b
	bn = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = b + 108
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bp == 0 {
		goto o
	}
	if bo == 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if di == bo {
		goto ax
	}
	al = 0
ay:
	if al != 0 {
		goto az
	}
	Fn12098(m, ak, bn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	al = bp
	goto ay
az:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	d = dn
	g = dm
	e = dl
	f = dk
	c = dj
	an = bn
	ao = al
	goto p
}
func Fn5632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b6, b, b7, d, q, b8, T, W, e, b9, r, ca, cb, cc, cd, ce int32
	var X, cf, Y, cg, ch, ci, Z, cj, aa, ck, cl, h, cm, cn, co, cp int32
	var cq, cr, cs, ab, ct, ac, cu, cv, cw, ad, cx, ae, cy, cz, U, cA int32
	var cB, V, af, cC, cD, J, K, ag, cE, cF, ah, ai, aj, L, cG, ak int32
	var cH, al, cI, cJ, cK, am, cL, an, cM, cN, i, cO, cP, j, cQ, cR int32
	var cS, cT, s, cU, ao, ap, cV, cW, cX, cY, aq, cZ, ar, c0, c1, c2 int32
	var c3, as, c4, at, c5, c6, c7, au, c8, av, c9, da, c, db, aw, N int32
	var dc, dd, de, ax, t, u, df, ay, az, dg, aA, dh, aB, di, dj, dk int32
	var dl, dm, aC, dn, aD, do, dp, dq, dr, aE, v, w, ds, aF, aG, dt int32
	var aH, du, aI, dv, dw, dx, dy, dz, aJ, dA, aK, dB, aL, dC, dD, aM int32
	var dE, aN, dF, dG, dH, aO, dI, aP, dJ, dK, dL, aQ, dM, aR, dN, dO int32
	var dP, dQ, k, dR, dS, dT, dU, x, dV, aS, aT, dW, O, dX, dY, y int32
	var dZ, d0, d1, d2, d3, d4, aU, d5, aV, d6, d7, d8, aW, d9, aX, ea int32
	var eb, ec, aY, ed, aZ, ee, ef, eg, a0, eh, a1, ei, ej, ek, el, a2 int32
	var em, a3, en, eo, P, a4, a5, a6, a7, l, ep, z, eq, a8, a9, er int32
	var ba, es, bb, Q, f, R, bc, bd, et, eu, ev, be, A, bf, bg, ew int32
	var S, B, C, ex, bh, ey, bi, bj, bk, bl, D, ez, eA, eB, eC, eD int32
	var eE, bm, eF, bn, eG, eH, eI, bo, eJ, bp, eK, eL, eM, bq, eN, br int32
	var eO, eP, E, bs, eQ, bt, eR, bu, eS, eT, bv, eU, F, eV, bw, bx int32
	var eW, n, eX, eY, eZ, e0, e1, e2, e3, by, e4, bz, e5, e6, e7, e8 int32
	var bA, e9, bB, fa, fb, fc, bC, fd, bD, fe, ff, o, fg, fh, fi, fj int32
	var fk, fl, fm, bE, fn, bF, fo, fp, fq, bG, fr, bH, fs, ft, fu, fv int32
	var bI, fw, bJ, fx, fy, fz, bK, fA, bL, fB, fC, fD, fE, fF, p, fG int32
	var fH, fI, fJ, G, fK, bM, bN, fL, fM, fN, fO, bO, fP, bP, fQ, fR int32
	var fS, bQ, fT, bR, fU, fV, fW, bS, fX, bT, fY, fZ, H, f0, f1, g int32
	var f2, f3, I, f4, bU, bV, f5, f6, f7, f8, bW, f9, bX, ga, gb, gc int32
	var bY, gd, bZ, ge, gf, gg, b0, gh, b1, gi, gj, gk, b2, gl, b3, gm int32
	var gn, b4, gp, gq, b5, gr int32
	var gs float64
	var gt, gu, gv int64
	_, _, _, _, _, _, _, _, _, _, _ = cc, cq, cW, dk, dx, d2, eB, e1, fk, fM, f6
	b6 = m.G0
	b = b6 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn5628(m, l2, 2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = l1&-8 + 24
	q = Fn9485(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l1
	T = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	W = q + 16
	e = base.B2i32(l1 == T)
	if e == T {
		goto M
	}
N:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+W))) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	r = Fn9459(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1162893652
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	cc = Fn10029(m, l2, b+16, b+144, 1, b+128)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ce == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = cf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
f:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if ci == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = cj - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11795(m, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	h = Fn9459(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cn)
	co = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(co)
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	cq = Fn10029(m, l2, b+16, b+144, 1, b+128)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cs == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ct - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
h:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if cw == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = cx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11795(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
i:
	U = 1
	Fn5631(m, l2, b+144, U)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if cB != 7 {
		L = U
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+144))
	af = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if af == 0 {
		L = U
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	J = cD
	K = 0
	ag = af
O:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	switch cE {
	case 0:
		ah = K
		goto j
	default:
		L = 0
	case 4:
		goto P
	}
e:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if cG == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = cH - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11795(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
k:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if cK == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	an = cL - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11795(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
l:
	if L == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5628(m, l3, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	switch cO - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	default:
	}
b:
	b5 = 0
	Fn5631(m, l3, b5, b5)
	a = m.M
	gr = m.ExcPending
	if gr == 0 {
		m.G0 = b + 160
		return
	}
a:
	return
M:
	base.MemoryCopy(m, W, l0, l1)
	goto N
V:
	L = ai
	goto e
j:
	ai = 1
	aj = ag - ai
	if aj != 0 {
		J = J + (cC<<1&8 ^ 24)
		K = ah
		ag = aj
		goto O
	}
	goto V
P:
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b+8+K<<2))) = cF
	ah = K + 1
	goto j
c:
	Fn5628(m, l2, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	p = Fn9459(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+19)) = uint8(fH)
	fI = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(fI)
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(fJ)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	G = Fn9485(m, d)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l1
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	bN = G + 16
	if e == bM {
		goto W
	}
X:
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+bN))) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	fM = Fn10029(m, l2, b+112, b+96, 1, b+80)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fO == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = fP - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, fQ)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
m:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if fS == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = fT - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11795(m, fU)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
n:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if fW == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = fX - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11795(m, fY)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
o:
	H = Fn9459(m)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+20)) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1296388691
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	g = Fn9462(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(f3)
	gt = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gu
	gv = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	I = Fn9485(m, d)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l1
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	bV = I + 16
	if e == bU {
		goto Y
	}
Z:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+bV))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	f6 = Fn10029(m, l2, b+144, b+128, 2, b+16)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if f8 == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX != 0 {
		goto p
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11795(m, ga)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
p:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if gc == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = gd - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		goto q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, ge)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
q:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if gg == 0 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = gh - 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	if b1 != 0 {
		goto r
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, gi)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
r:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if gk == 0 {
		goto s
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gl = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = gl - 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if b3 != 0 {
		goto s
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11795(m, gm)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
s:
	b4 = 0
	Fn5631(m, l2, b4, b4)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	Fn5630(m, l0, l1, l3)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9040646
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 9124709
	fD = Fn5633(m, l0, l1, l2, l3, 1, b+16, b+144, i)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 0 {
		goto b
	}
	goto c
U:
	F = Fn9485(m, d)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l1
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	bx = F + 16
	if e == bw {
		goto aa
	}
ab:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+bx))) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	n = Fn9459(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+23)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = eZ
	e0 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(n)+19)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	e1 = Fn10029(m, l2, b+144, b+32, 1, b+16)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if e3 == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e4 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto t
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11795(m, e5)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
t:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if e7 != 7 {
		goto ac
	}
	o = Fn9459(m)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+21)) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fi
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	fk = Fn10029(m, l3, b+128, b+112, 2, b+16)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if fm == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fn = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = fn - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11795(m, fo)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
u:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fq == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fr = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = fr - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH != 0 {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
v:
	Fn5634(m, l0, l1, l3, i)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fv == 0 {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = fw - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, fx)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
w:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fz == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = fA - 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bL != 0 {
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, fB)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto c
T:
	k = Fn9459(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+22)) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dT
	dU = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	x = Fn9485(m, d)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l1
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aT = x + 16
	if e == aS {
		goto ad
	}
ae:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+aT))) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	O = Fn9459(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 48
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(dY)
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	y = Fn9459(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(d0)
	d1 = 12589
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(d1)
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	d2 = Fn10029(m, l2, b+144, b+112, 4, b+16)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if d4 == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11795(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
x:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if d8 == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, ea)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
y:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ec == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = ed - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto z
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
z:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if eg == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = eh - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
A:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ek != 7 {
		goto af
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	a5 = 1
	a6 = a4 << (uint(a5) % 32)
	a7 = a6 | a5
	l = Fn9493(m, a7, 16)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	z = Fn9485(m, d)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l1
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	a9 = z + 16
	if e == a8 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+a9))) = uint8(er)
	ba = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ba != 0 {
		goto ai
	}
aj:
	D = Fn9459(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(eA)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1145323866
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	eB = Fn10029(m, l3, b+128, b+96, a7, l)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn5634(m, l0, l1, l3, i)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if eE == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = eF - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11795(m, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
B:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if eI == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11795(m, eK)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
C:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if eM == 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eN = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = eN - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, eO)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
D:
	if 0 <= a4 {
		goto ak
	}
al:
	Fn9438(m, l)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9090635
	dP = Fn5633(m, l0, l1, l2, l3, 3, 22815728, b+16, i)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto c
	}
	goto b
Q:
	j = Fn9459(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(cR)
	cS = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	s = Fn9485(m, d)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l1
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	ap = s + 16
	if e == ao {
		goto am
	}
an:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+ap))) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	cW = Fn10029(m, l2, b+144, b+112, 1, b+16)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if cY == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11795(m, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
E:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if c2 != 6 {
		goto ao
	}
	c = Fn9459(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	N = c + 16
	if aw < i {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	w = Fn9485(m, v&-8+24)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aF = w + 16
	if v != 0 {
		goto aq
	}
ar:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(v+aF))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dt == aG {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	du = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = du - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
F:
	dx = Fn10029(m, l3, b+128, b+112, 2, b+16)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if dz == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dA - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = dB
as:
	Fn11795(m, aL)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
d:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if dD == 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dE = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dE - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11795(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
G:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if dH == 0 {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = dI - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
H:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dL == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = dM - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, dN)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto c
am:
	base.MemoryCopy(m, ap, l0, l1)
	goto an
ao:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if c3 == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto I
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
I:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if c7 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c8 = *(*int32)(unsafe.Add(a, uint32(au)))
	av = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(N))) = dd
	de = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	t = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	u = Fn9485(m, t&-8+24)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ay = u + 16
	if t != 0 {
		goto at
	}
au:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ay))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dg == az {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = dh - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto J
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
J:
	dk = Fn10029(m, l3, b+128, b+112, 3, b+16)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if dm == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = dn - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = do
	goto as
at:
	base.MemoryCopy(m, ay, ax+16, t)
	goto au
aq:
	base.MemoryCopy(m, aF, aE+16, v)
	goto ar
ad:
	base.MemoryCopy(m, aT, l0, l1)
	goto ae
af:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if el == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	em = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = em - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto b
ag:
	base.MemoryCopy(m, a9, l0, l1)
	goto ah
ai:
	es = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bb = 0
	Q = bb
	f = es
	R = 1
	bc = bb
	bd = ba
av:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if et&4 != 0 {
		goto aw
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = ev
	A = eu
	bf = Q
	bg = f + 24
ax:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ew != 0 {
		goto ay
	}
	bk = R
az:
	bl = bd - 1
	if bl != 0 {
		Q = bf
		f = bg
		R = bk
		bc = A
		bd = bl
		goto av
	}
	goto aj
aw:
	be = Q
	A = bc
	bf = Q + 1
	bg = f + 16
	goto ax
ay:
	gs = *(*float64)(unsafe.Add(a, uint32(f)))
	S = l + R<<4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(S))) = gs
	if A != 0 {
		goto aA
	}
	bi = be
	bj = 4
aB:
	*(*int32)(unsafe.Add(a, uint32(S+24))) = bj
	*(*int32)(unsafe.Add(a, uint32(S+16))) = bi
	bk = R + 2
	goto az
aA:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = Fn9485(m, B&-8+24)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	bh = C + 16
	if B != 0 {
		goto aC
	}
aD:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(B+bh))) = uint8(ey)
	bi = C
	bj = 262
	goto aB
aC:
	base.MemoryCopy(m, bh, A+16, B)
	goto aD
ak:
	E = l
	bs = a6 + 1
aE:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if eQ == 0 {
		goto K
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	eR = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = eR - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn11795(m, eS)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
K:
	bv = bs - 1
	if bv != 0 {
		E = E + 16
		bs = bv
		goto aE
	}
	goto al
aa:
	base.MemoryCopy(m, bx, l0, l1)
	goto ab
ac:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if e8 == 0 {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = e9 - 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		goto L
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, fa)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
L:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fc == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = fd - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, fe)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto b
W:
	base.MemoryCopy(m, bN, l0, l1)
	goto X
Y:
	base.MemoryCopy(m, bV, l0, l1)
	goto Z
}
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, fd, ay, b, R, w, E, c, az, aA, u, g, aB, cp, aC, al int32
	var fe, cq, ff, fg, fh, cr, aZ, cs, fi, a0, fj, a1, fk, fl, fm, ct int32
	var a2, fn, a3, cu, cv, a4, a5, S, a6, x, y, z, T, A, cw, aD int32
	var aE, aF, aG, cx, cy, cz, cA, cB, fo, cC, aH, a7, a8, cD, a9, ba int32
	var cE, cF, fp, bb, cG, cH, cI, aI, bc, bd, be, bf, fq, U, L, cJ int32
	var V, W, X, cK, cL, aJ, bg, cM, cN, bh, bi, cO, cP, fr, cQ, cR int32
	var am, h, d, D, F, G, N, e, t, s, i, O, cS, bj, fs, cT int32
	var cU, cV, bk, cW, ft, fu, cX, P, Y, fv, f, an, Q, cY, bl, fw int32
	var fx, cZ, fy, c0, bm, bn, c1, c2, c3, c4, c5, c6, bo, H, ao, c7 int32
	var c8, bp, bq, fz, fA, c9, da, br, fB, fC, db, ap, fD, fE, dc, dd int32
	var de, aq, df, bs, bt, fF, fG, dg, dh, bu, fH, fI, di, aK, bv, fJ int32
	var dj, dk, fK, fL, dl, dm, ar, dn, do, bw, bx, fM, fN, dp, dq, by int32
	var fO, fP, dr, aL, ds, fQ, dt, du, fR, fS, bz, bA, Z, fT, dv, dw int32
	var dx, bB, dy, aa, dz, dA, fU, bC, as, dB, dC, fV, fW, dD, bD, fX int32
	var fY, dE, bE, dF, aM, dG, dH, dI, dJ, dK, bF, dL, fZ, bG, bH, dM int32
	var f0, f1, bI, dN, dO, f2, dP, bJ, f3, aN, bK, dQ, dR, dS, dT, dU int32
	var f4, dV, f5, f6, f7, dW, dX, f8, f9, dY, ga, gb, aO, aP, dZ, d0 int32
	var d1, d2, bL, d3, d4, bM, bN, d5, d6, d7, bO, bP, gc, d8, d9, ea int32
	var gd, ge, gf, gg, gh, eb, gi, aQ, aR, aS, aT, aU, ec, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, ed, gj, j, k, l, n, o, p int32
	var q, r, ee, ef, eg, eh, ei, ej, ek, el, em, ab, ac, v, ad, B int32
	var ae, C, af, ag, at, en, gk, eo, gl, gm, gn, ep, b1, gp, b2, gq int32
	var b3, gr, gs, gt, eq, b4, gu, gv, b5, er, es, b6, I, ah, au, gw int32
	var et, gx, gy, gz, gA, b7, eu, ev, gB, ew, gC, ex, ey, gD, ez, gE int32
	var gF, gG, eA, gH, b8, eB, eC, b9, gI, eD, ca, ai, eE, cb, eF, gJ int32
	var eG, gK, gL, gM, eH, cc, aV, cd, ce, cf, eI, cg, gN, eJ, eK, ch int32
	var eL, gO, gP, eM, gQ, ci, eN, eO, eP, eQ, eR, gR, J, eS, eT, aj int32
	var av, gS, eU, gT, gU, gV, gW, eV, cj, eW, gX, gY, eX, eY, gZ, eZ int32
	var g0, g1, g2, e0, g3, e1, ck, e2, e3, g4, g5, g6, g7, e4, g8 int32
	var g9, ha, hb, hc, hd, he, hf, cl, K, e5, e6, e7, aW, e8, hg, hh int64
	var hi, hj, aX, cm, e9, hk, hl, hm, hn, aw, cn, fa, ho, hp, hq, hr int64
	var fb, co, fc int64
	var hs, ht, ax, hu, hv, ak float64
	_, _, _, _, _, _ = fk, fs, gr, gE, gO, g0
	aY = 0
	fd = m.G0
	ay = fd - 1120
	m.G0 = ay
	b = l0
	R = l1
	w = l2
	E = l3
	c = ay
	az = aY
	aA = aY
	u = l0 + 4
	g = aY
	aB = ay + 1109
	cp = ay + 32 | 1
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aC != 37 {
		goto F
	}
	a3 = 1
	cu = 0
	cv = 32
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if a4 < cu {
		goto r
	}
	if uint32((a4-97)&255) < 26 {
		goto r
	}
	a5 = 0
	S = w + 2
	a6 = a4
	x = a5
	y = a5
	z = a5
	T = a3
	A = cv
G:
	cw = a6 & 255
	switch cw - 32 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	case 11:
		goto J
	case 13:
		cx = 0
		cy = x
		cz = y
		cA = z
		cB = A
		goto s
	case 16:
		goto K
	}
	cC = (a6 - 48) & 255
	if uint32(cC) <= 9 {
		goto L
	}
	if cw != 42 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	cG = bb >> 31
	cH = 0
	if cH <= bb {
		goto N
	}
	cI = cH
O:
	aI = S
	bc = E + 4
	bd = bb ^ cG - cG
	be = cI
	bf = 1
t:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	U = aI
	L = bc
	cJ = fq
	V = bd
	W = be
	X = bf
P:
	if cJ&255 != 46 {
		goto Q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	cL = cK - 48
	if uint32(cL&255) <= 9 {
		goto R
	}
	cQ = 1
	if cK != 42 {
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	h = U + 2
	d = L + 4
	D = x
	F = y
	G = z
	N = W
	e = cR | cR>>31
	t = V
	s = cQ
	i = A
	O = X
e:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch cS - 76 {
	case 0:
		goto T
	default:
		f = h
		an = cS
		Q = cu
	case 28:
		goto U
	case 30:
		goto V
	case 32:
		goto W
	case 36:
		goto X
	case 40:
		goto Y
	case 46:
		goto Z
	}
aa:
	cY = an & 255
	switch cY {
	case 0:
		goto u
	default:
	case 37:
		goto ab
	case 69, 70, 101, 102:
		goto ac
	case 71, 72, 103, 107:
		goto ad
	case 83:
		d1 = f
		goto v
	case 88, 120:
		goto ae
	case 90:
		goto af
	case 99:
		goto ag
	case 100, 105:
		goto ah
	case 110:
		goto ai
	case 111:
		goto aj
	case 112:
		goto ak
	case 115:
		goto al
	case 117:
		goto am
	}
an:
	gg = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(gg)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(gh)
	j = f
	k = d
	l = 2
	n = c + 30
	o = 0
	p = e
	q = 32
	r = g
b:
	ee = j
	ef = k
	eg = l
	eh = n
	ei = o
	ej = 0
	ek = p
	el = q
	em = r
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = eg
	ab = ee
	ac = ef
	v = eh
	ad = ei
	B = ej
	ae = ek
	C = el
	af = em
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if O&base.B2i32(N == 1) == 0 {
		goto w
	}
	if uint32(t) <= uint32(ag) {
		goto w
	}
	if ad^1|base.B2i32(C != 48) == 0 {
		goto ap
	}
	es = ag
	b6 = v
	I = t
aq:
	ah = I - es
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 0 {
		goto ar
	}
	if au == 0 {
		goto as
	}
	ex = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ey = ex + ah
	gD = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ey) < uint32(gD) {
		b8 = ah
		eB = au
		eC = ex
		goto at
	}
	ez = ey
au:
	gE = Fn11736(m, b, ez, 0)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	eA = *(*int32)(unsafe.Add(a, uint32(b)))
	gH = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	b8 = I - gG
	eB = eA
	eC = gH
at:
	if b8 != 0 {
		goto av
	}
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	gI = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = gI + (I - eD)
	aV = eD
	cd = b6
	ce = b9
	cf = I
ax:
	eI = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cg = eI + aV
	gN = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(cg) < uint32(gN) {
		ci = aV
		eN = cd
		eO = ce
		eP = cg
		eQ = eI
		eR = cf
		goto ay
	}
	eJ = aV
	eK = cd
	ch = cg
	eL = cf
az:
	gO = Fn11736(m, b, ch, 0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	gQ = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	ci = eJ
	eN = eK
	eO = eM
	eP = ch
	eQ = gQ
	eR = eL
ay:
	if ci != 0 {
		goto aA
	}
aB:
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = eP
	J = eR
aC:
	eS = 0
	if O&base.B2i32(N == eS) == eS {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if uint32(J) <= uint32(eT) {
		goto j
	}
	aj = J - eT
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 0 {
		goto aD
	}
	if av == 0 {
		goto aE
	}
	eX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	eY = eX + aj
	gZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(eY) < uint32(gZ) {
		e1 = av
		ck = aj
		e2 = eX
		goto aF
	}
	eZ = eY
aG:
	g0 = Fn11736(m, b, eZ, 0)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	g3 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	e1 = e0
	ck = J - g2
	e2 = g3
aF:
	if ck != 0 {
		goto aH
	}
aI:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)))
	g4 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = g4 + (J - g5)
j:
	if B == 0 {
		goto k
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if g6&64 != 0 {
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(B)))
	e4 = g7 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = e4
	if e4 != 0 {
		goto k
	}
	Fn9438(m, B)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
k:
	w = ab + 1
	E = ac
	az = ae
	aA = J
	g = af
	goto h
l:
	b0 = 1
	ed = bX - b0
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(bW)
	gj = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = f
	k = bV
	l = gj + b0
	n = ed
	o = b0
	p = bY
	q = i
	r = bZ
	goto b
m:
	bV = bS
	bW = bQ
	bX = bR
	bY = bT
	bZ = bU
	goto l
n:
	if aQ != 0 {
		bQ = aQ
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		goto m
	}
	ec = 0
	ab = f
	ac = aS
	v = aR
	ad = ec
	B = ec
	ae = aT
	C = i
	af = aU
	goto f
x:
	ab = f
	ac = aq
	v = aK
	ad = bv
	B = 0
	ae = e
	C = i
	af = g
	goto f
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bM
	eb = 16
	Fn11865(m, eb, 9282551, c+eb)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = c + 1120
	return
F:
	if aC == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 0 {
		goto aK
	}
	if al == 0 {
		goto aL
	}
	fi = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a0 = fi + 1
	fj = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a0) < uint32(fj) {
		ct = al
		a2 = a0
		goto aM
	}
	a1 = a0
aN:
	fk = Fn11736(m, b, a1, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = fm
	a2 = a1
aM:
	*(*uint8)(unsafe.Add(a, uint32(ct+a2+15))) = uint8(aC)
	fn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = a2
	w = w + 1
	goto h
aK:
	if al != 0 {
		goto aO
	}
aP:
	Fn11741(m, b, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = fg
	aZ = fh
aQ:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + cs
	*(*uint8)(unsafe.Add(a, uint32(cr+aZ))) = uint8(aC)
	w = w + cs
	goto h
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1 < uint32(fe-cq) {
		cr = al
		aZ = cq
		goto aQ
	}
	goto aP
a:
	return
aL:
	a1 = 1
	goto aN
r:
	am = 0
	h = w + a3
	d = E
	D = am
	F = am
	G = am
	N = a3
	e = az
	t = aA
	s = am
	i = cv
	O = am
	goto e
s:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	S = S + 1
	a6 = fo
	x = cy
	y = cz
	z = cA
	T = cx
	A = cB
	goto G
i:
	cx = T
	cy = aD
	cz = aE
	cA = aF
	cB = aG
	goto s
K:
	aD = x
	aE = y
	aF = z
	aG = 48
	goto i
H:
	aD = x
	aE = y
	aF = 1
	aG = A
	goto i
I:
	aD = 1
	aE = y
	aF = z
	aG = A
	goto i
J:
	aD = x
	aE = 1
	aF = z
	aG = A
	goto i
L:
	aH = S
	a7 = cC
aR:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if 9 < uint32((a8-48)&255) {
		goto aS
	}
	cD = aH + 1
	a9 = a7*10 + a8 - 48
	if a9 < 214748364 {
		aH = cD
		a7 = a9
		goto aR
	}
	ba = cD
aT:
	cE = 1
	cF = ba + cE
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((fp-48)&255) < 10 {
		ba = cF
		goto aT
	}
	aI = cF
	bc = E
	bd = a9
	be = T
	bf = cE
	goto t
aS:
	U = aH
	L = E
	cJ = a8
	V = a7
	W = T
	X = 1
	goto P
M:
	aI = S - 1
	bc = E
	bd = aA
	be = T
	bf = 0
	goto t
N:
	cI = T
	goto O
Q:
	h = U
	d = L
	D = x
	F = y
	G = z
	N = W
	e = az
	t = V
	s = 0
	i = A
	O = X
	goto e
R:
	aJ = U + 2
	bg = cL
aU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if 9 < uint32((cM-48)&255) {
		goto aV
	}
	cN = aJ + 1
	bh = bg*10 + cM - 48
	if bh < 214748364 {
		aJ = cN
		bg = bh
		goto aU
	}
	bi = cN
aW:
	cO = 1
	cP = bi + cO
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if uint32((fr-48)&255) < 10 {
		bi = cP
		goto aW
	}
	h = cP
	d = L
	D = x
	F = y
	G = z
	N = W
	e = bh
	t = V
	s = cO
	i = A
	O = X
	goto e
aV:
	h = aJ
	d = L
	D = x
	F = y
	G = z
	N = W
	e = bg
	t = V
	s = 1
	i = A
	O = X
	goto e
S:
	h = U + 1
	d = L
	D = x
	F = y
	G = z
	N = W
	e = 0
	t = V
	s = cQ
	i = A
	O = X
	goto e
aX:
	bQ = 43
	bR = ap
	bS = H
	bT = e
	bU = g
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	Fn11863(m, 1, 8711937, c)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto an
aY:
	if d0 != 112 {
		goto aZ
	}
	bN = dZ
a0:
	d5 = 4
	d6 = d + d5
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	co = fb
	d7 = 0
a1:
	bO = d7 - 1
	bP = bO + aB
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(co)&15)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(gc)
	fc = int64(uint64(co) >> (uint(base.I64_extend_i32_u(d5)) % 64))
	if fc != 0 {
		co = fc
		d7 = bO
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bO
	if fb == 0 {
		goto a2
	}
	d9 = 2
	ea = bP - d9
	gd = 30768
	*(*uint16)(unsafe.Add(a, uint32(ea))) = uint16(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = bN
	k = d6
	l = ge + d9
	n = ea
	o = 0
	p = e
	q = 32
	r = g
	goto b
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if uint32(e) < uint32(bL) {
		goto a3
	}
	d3 = bL
a4:
	if s != 0 {
		goto a5
	}
	d4 = bL
a6:
	j = d1
	k = d + 4
	l = d4
	n = d2 + 16
	o = 0
	p = e
	q = i
	r = g
	goto b
o:
	dZ = aO + 1
	d0 = aP & 255
	if d0 != 83 {
		goto aY
	}
	d1 = dZ
	goto v
d:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	f = P
	an = fv
	Q = Y
	goto aa
U:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fu == 104 {
		goto a7
	}
	cX = h + 1
a8:
	P = cX
	Y = 0
	goto d
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cW = bk - 100
	if 20 < uint32(cW) {
		aO = h
		aP = bk
		goto o
	}
	if int32(1)<<(uint(cW)%32)&1181697 == 0 {
		aO = h
		aP = bk
		goto o
	}
	Fn11865(m, 16, 9025042, 0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	P = h + 1
	Y = 2
	goto d
V:
	cV = 1
	P = h + cV
	Y = cV
	goto d
Z:
	P = h + 1
	Y = 4
	goto d
W:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	fs = base.B2i32(bj == 108)
	if bj == 108 {
		goto a9
	}
	cT = h + 1
ba:
	if bj == 108 {
		goto bb
	}
	cU = 5
bc:
	P = cT
	Y = cU
	goto d
T:
	P = h + 1
	Y = 6
	goto d
a9:
	cT = h + 2
	goto ba
bb:
	cU = 3
	goto bc
a7:
	cX = h + 2
	goto a8
ak:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aO = f
	aP = gb
	goto o
ai:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto bd
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)))
	dY = f9 + 12
be:
	ga = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga
	w = f + 1
	E = d + 4
	az = e
	aA = t
	goto h
y:
	j = f
	k = dW
	l = 1
	n = dX
	o = 0
	p = e
	q = 32
	r = g
	goto b
ab:
	f7 = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(f7)
	dW = d
	dX = c + 30
	goto y
ag:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(f6)
	dW = d + 4
	dX = c + 30
	goto y
ad:
	switch Q {
	case 0:
		goto bf
	default:
		goto c
	case 6:
		goto bg
	}
ac:
	switch Q {
	case 0:
		goto bh
	default:
		goto c
	case 6:
		goto bi
	}
al:
	bz = d + 4
	bA = 32
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z == 0 {
		goto bj
	}
	if s == 0 {
		goto bk
	}
	dv = 0
	dw = Fn27941(m, Z, dv, e)
	a = m.M
	if dw != 0 {
		goto bl
	}
	dx = e
bm:
	j = f
	k = bz
	l = dx
	n = Z
	o = dv
	p = e
	q = bA
	r = g
	goto b
ae:
	switch Q - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	default:
	case 5:
		goto c
	}
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ar = d + 4
	aw = hk
p:
	if base.I32_extend8_s(an) == 88 {
		goto bq
	}
	dn = 23125552
br:
	cn = aw
	do = 0
bs:
	bw = do - 1
	bx = bw + aB
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(dn+base.I32_wrap_i64(cn)&15))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(fM)
	fa = int64(uint64(cn) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if fa != 0 {
		cn = fa
		do = bw
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bw
	fN = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(uint32(fN) < uint32(e))&s != 0 {
		goto bt
	}
	aL = bx
bu:
	ds = 0
	if (base.B2i32(aw == 0)|(D^-1))&1 != 0 {
		goto bv
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dt = 2
	du = aL - dt
	fR = 48
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(fR)
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(fQ)
	fS = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = f
	k = ar
	l = fS + dt
	n = du
	o = ds
	p = e
	q = i
	r = g
	goto b
aj:
	switch Q - 1 {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2:
		goto by
	default:
	case 5:
		goto c
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aq = d + 4
	aX = hg
q:
	cm = aX
	df = 0
bz:
	bs = df - 1
	bt = bs + aB
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cm)&7)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(fF)
	e9 = int64(uint64(cm) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if e9 != 0 {
		cm = e9
		df = bs
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bs
	fG = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(uint32(fG) < uint32(e))&s != 0 {
		goto bA
	}
	aK = bt
bB:
	bv = 0
	if D&1 == bv {
		goto x
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fJ == 48 {
		goto x
	}
	dj = 1
	dk = aK - dj
	fK = 48
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(fK)
	fL = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = f
	k = aq
	l = fL + dj
	n = dk
	o = bv
	p = e
	q = i
	r = g
	goto b
g:
	if ao != 0 {
		goto bC
	}
	e5 = 63
	e6 = K >> (uint(e5) % 64)
	e7 = K ^ e6 - e6
	c7 = base.I32_wrap_i64(int64(uint64(K) >> (uint(e5) % 64)))
bD:
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(c7)
	c8 = 0
	aW = e7
bE:
	bp = c8 - 1
	bq = bp + aB
	e8 = base.I64_div_u_s(aW, int64(10))
	fz = base.I32_wrap_i64(e8*246+aW) + 48
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(fz)
	if 9 < uint64(aW) {
		c8 = bp
		aW = e8
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bp
	fA = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(uint32(fA) < uint32(e))&s != 0 {
		goto bF
	}
	ap = bq
bG:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fD == 117 {
		goto bH
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if fE != 0 {
		goto bI
	}
	if F&1 != 0 {
		goto aX
	}
	if G&1 != 0 {
		goto bJ
	}
	dc = 0
bK:
	aQ = dc
	aR = ap
	aS = H
	aT = e
	aU = g
	goto n
ah:
	switch Q - 1 {
	case 0:
		goto bL
	default:
	case 2:
		goto bM
	case 5:
		goto c
	}
	hf = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	bo = d + 4
	cl = hf
z:
	H = bo
	K = cl
	ao = 0
	goto g
am:
	switch Q - 1 {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
	case 5:
		goto c
	}
	g9 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	H = d + 4
	K = g9
	ao = 1
	goto g
af:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if fw == 6 {
		goto bQ
	}
	cZ = Fn11646(m, bl)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c0 = cZ
	bm = cZ
bR:
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if uint32(e) < uint32(bn) {
		goto bS
	}
	c1 = bn
bT:
	if s != 0 {
		goto bU
	}
	c2 = bn
bV:
	ee = f
	ef = d + 4
	eg = c2
	eh = bm + 16
	ei = 0
	ej = c0
	ek = e
	el = i
	em = g
	goto ao
bQ:
	fx = *(*int32)(unsafe.Add(a, uint32(bl)))
	c0 = 0
	bm = fx
	goto bR
bS:
	c1 = e
	goto bT
bU:
	c2 = c1
	goto bV
bO:
	hc = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	H = d + 4
	K = hc
	ao = 1
	goto g
bN:
	c4 = (d + 7) & -8
	hb = *(*int64)(unsafe.Add(a, uint32(c4)))
	H = c4 + 8
	K = hb
	ao = 1
	goto g
bP:
	c3 = (d + 7) & -8
	ha = *(*int64)(unsafe.Add(a, uint32(c3)))
	H = c3 + 8
	K = ha
	ao = 1
	goto g
bL:
	c6 = (d + 7) & -8
	he = *(*int64)(unsafe.Add(a, uint32(c6)))
	bo = c6 + 8
	cl = he
	goto z
bM:
	c5 = (d + 7) & -8
	hd = *(*int64)(unsafe.Add(a, uint32(c5)))
	bo = c5 + 8
	cl = hd
	goto z
bC:
	e7 = K
	c7 = 0
	goto bD
bF:
	c9 = bq
bW:
	da = 1
	br = c9 - da
	fB = 48
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	db = fC + da
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = db
	if uint32(db) < uint32(e) {
		c9 = br
		goto bW
	}
	ap = br
	goto bG
bH:
	ab = f
	ac = H
	v = ap
	ad = 0
	B = 0
	ae = e
	C = i
	af = g
	goto f
bI:
	bQ = 45
	bR = ap
	bS = H
	bT = e
	bU = g
	goto m
bJ:
	dc = 32
	goto bK
bx:
	hj = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aq = d + 4
	aX = hj
	goto q
bw:
	de = (d + 7) & -8
	hi = *(*int64)(unsafe.Add(a, uint32(de)))
	aq = de + 8
	aX = hi
	goto q
by:
	dd = (d + 7) & -8
	hh = *(*int64)(unsafe.Add(a, uint32(dd)))
	aq = dd + 8
	aX = hh
	goto q
bA:
	dg = bt
bX:
	dh = 1
	bu = dg - dh
	fH = 48
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	di = fI + dh
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = di
	if uint32(di) < uint32(e) {
		dg = bu
		goto bX
	}
	aK = bu
	goto bB
bo:
	hn = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	ar = d + 4
	aw = hn
	goto p
bn:
	dm = (d + 7) & -8
	hm = *(*int64)(unsafe.Add(a, uint32(dm)))
	ar = dm + 8
	aw = hm
	goto p
bp:
	dl = (d + 7) & -8
	hl = *(*int64)(unsafe.Add(a, uint32(dl)))
	ar = dl + 8
	aw = hl
	goto p
bq:
	dn = 23125584
	goto br
bt:
	dp = bx
bY:
	dq = 1
	by = dp - dq
	fO = 48
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dr = fP + dq
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = dr
	if uint32(dr) < uint32(e) {
		dp = by
		goto bY
	}
	aL = by
	goto bu
bv:
	ab = f
	ac = ar
	v = aL
	ad = ds
	B = 0
	ae = e
	C = i
	af = g
	goto f
bj:
	j = f
	k = bz
	l = 6
	n = 9235638
	o = 0
	p = e
	q = bA
	r = g
	goto b
bk:
	fT = Fn27955(m, Z)
	a = m.M
	j = f
	k = bz
	l = fT
	n = Z
	o = 0
	p = e
	q = bA
	r = g
	goto b
bl:
	dx = dw - Z
	goto bm
A:
	dz = 3
	if base.F64_ne(ax, ax) != 0 {
		goto bZ
	}
	if base.F64_eq(base.F64_abs(ax), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b0
	}
	if s != 0 {
		goto b1
	}
	dA = 6
b2:
	if g == 0 {
		goto b3
	}
	bC = an
	as = g
b4:
	dB = bC & 255
	if dB == 102 {
		goto b5
	}
	dC = bC
b6:
	if dB == 102 {
		goto b7
	}
	dD = 46
b8:
	bD = Fn9106(m, base.I32_extend8_s(dC), ax, D&1, dA, base.I32_extend8_s(dD), c+29, cp, c+1116)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if fY != 0 {
		goto b9
	}
	if F&1 == 0 {
		goto ca
	}
	bV = aa
	bW = 43
	bX = bD
	bY = e
	bZ = as
	goto l
bh:
	dy = (d + 7) & -8
	ht = *(*float64)(unsafe.Add(a, uint32(dy)))
	aa = dy + 8
	ax = ht
	goto A
bi:
	bB = (d + 15) & -16
	ho = *(*int64)(unsafe.Add(a, uint32(bB)))
	hp = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	hs = Fn27985(m, ho, hp)
	a = m.M
	aa = bB + 16
	ax = hs
	goto A
bZ:
	j = f
	k = aa
	l = dz
	n = 8687936
	o = 0
	p = e
	q = i
	r = g
	goto b
b0:
	j = f
	k = aa
	l = dz
	n = 8769104
	o = 0
	p = e
	q = i
	r = g
	goto b
b1:
	dA = e
	goto b2
b3:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bC = fU
	as = 24599524
	goto b4
b5:
	dC = 70
	goto b6
b7:
	fV = *(*int32)(unsafe.Add(a, uint32(as)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	dD = fW
	goto b8
b9:
	bV = aa
	bW = 45
	bX = bD
	bY = e
	bZ = as
	goto l
ca:
	if G&1 != 0 {
		goto cb
	}
	dE = 0
cc:
	aQ = dE
	aR = bD
	aS = aa
	aT = e
	aU = as
	goto n
cb:
	dE = 32
	goto cc
B:
	if base.F64_ne(ak, ak) != 0 {
		goto cd
	}
	if base.F64_eq(base.F64_abs(ak), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ce
	}
	dJ = 1
	if uint32(e) <= uint32(dJ) {
		goto cf
	}
	dK = e
cg:
	if s != 0 {
		goto ch
	}
	bF = 6
ci:
	dL = 46
	if g == 0 {
		goto cj
	}
	bG = an
	bH = g
ck:
	dM = bG & 255
	if dM == 72 {
		bI = dL
		goto C
	}
	if dM == 107 {
		bI = dL
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	bI = f1
C:
	if uint32((bG-71)&255) < 2 {
		goto cl
	}
	dN = 101
cm:
	dO = Fn11793(m, ak, bF, base.I32_extend8_s(bI), dN, cp)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	bJ = 45
	f3 = base.B2i32(dP == bJ)
	aN = dO + f3
	bK = Fn27955(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = bK
	if G&1 != 0 {
		goto cn
	}
	dQ = 0
co:
	if F&1 != 0 {
		goto cp
	}
	dR = dQ
cq:
	if dP == bJ {
		goto cr
	}
	dS = dR
cs:
	if D&1 == 0 {
		goto D
	}
	dT = 46
	dU = Fn27947(m, aN, dT)
	a = m.M
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if f4 == dT {
		goto ct
	}
	dV = 0
cu:
	if dV != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = bK + 1
	f5 = 46
	*(*uint8)(unsafe.Add(a, uint32(aN+bK))) = uint8(f5)
D:
	aQ = dS
	aR = aN
	aS = aM
	aT = bF
	aU = bH
	goto n
bf:
	dF = (d + 7) & -8
	hv = *(*float64)(unsafe.Add(a, uint32(dF)))
	aM = dF + 8
	ak = hv
	goto B
bg:
	bE = (d + 15) & -16
	hq = *(*int64)(unsafe.Add(a, uint32(bE)))
	hr = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	hu = Fn27985(m, hq, hr)
	a = m.M
	aM = bE + 16
	ak = hu
	goto B
cd:
	j = f
	k = aM
	l = 3
	n = 9074716
	o = 0
	p = e
	q = i
	r = g
	goto b
ce:
	dG = base.F64_gt(ak, float64(0))
	if dG != 0 {
		goto cv
	}
	dH = 9099270
cw:
	if dG != 0 {
		goto cx
	}
	dI = 4
cy:
	j = f
	k = aM
	l = dI
	n = dH
	o = 0
	p = e
	q = i
	r = g
	goto b
cv:
	dH = 9099271
	goto cw
cx:
	dI = 3
	goto cy
cf:
	dK = dJ
	goto cg
ch:
	bF = dK
	goto ci
cj:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bG = fZ
	bH = 24599524
	goto ck
cl:
	dN = 69
	goto cm
cn:
	dQ = 32
	goto co
cp:
	dR = 43
	goto cq
cr:
	dS = bJ
	goto cs
ct:
	dV = dU
	goto cu
bd:
	dY = u
	goto be
a3:
	d3 = e
	goto a4
a5:
	d4 = d3
	goto a6
aZ:
	bM = base.I32_extend8_s(aP)
	if base.B2i32(uint32(bM-48) < 10)|base.B2i32(uint32(bM|32-97) < 26) != 0 {
		goto aJ
	}
	bN = aO
	goto a0
a2:
	d8 = 0
	ab = bN
	ac = d6
	v = bP
	ad = d8
	B = d8
	ae = e
	C = 32
	af = g
	goto f
cz:
	if ca == 0 {
		eJ = ag
		eK = v
		ch = ag
		eL = t
		goto az
	}
	aV = ag
	cd = v
	ce = ca
	cf = t
	goto ax
E:
	if cb != 0 {
		goto cA
	}
cB:
	Fn11741(m, b, ai)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = gL
	cc = gM
cC:
	if ai != 0 {
		goto cD
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + cc
	J = eF
	goto aC
w:
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 0 {
		goto cz
	}
	ai = ag
	eE = v
	cb = ca
	eF = t
	goto E
ap:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if R != 0 {
		goto cF
	}
	if at == 0 {
		goto cG
	}
	gp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	b2 = gp + 1
	gq = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(b2) < uint32(gq) {
		eq = at
		b4 = b2
		goto cH
	}
	b3 = b2
cI:
	gr = Fn11736(m, b, b3, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)))
	eq = gt
	b4 = b3
cH:
	*(*uint8)(unsafe.Add(a, uint32(eq+b4+15))) = uint8(en)
	gu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = b4
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	b5 = 1
	er = gv - b5
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = er
	es = er
	b6 = v + b5
	I = t - b5
	goto aq
cF:
	if at != 0 {
		goto cK
	}
cL:
	Fn11741(m, b, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ep = gm
	b1 = gn
cM:
	*(*int32)(unsafe.Add(a, uint32(u))) = b1 + 1
	*(*uint8)(unsafe.Add(a, uint32(ep+b1))) = uint8(en)
	goto cJ
cK:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1 < uint32(gk-eo) {
		ep = at
		b1 = eo
		goto cM
	}
	goto cL
cG:
	b3 = 1
	goto cI
ar:
	if au != 0 {
		goto cN
	}
cO:
	Fn11741(m, b, ah)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	gz = *(*int32)(unsafe.Add(a, uint32(b)))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = I - gy
	eu = gz
	ev = gA
cP:
	if b7 != 0 {
		goto cQ
	}
cR:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB + (I - ew)
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = ew
	eE = b6
	cb = gC
	eF = I
	goto E
cN:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ah) < uint32(gw-et) {
		b7 = ah
		eu = au
		ev = et
		goto cP
	}
	goto cO
cQ:
	base.MemoryFill(m, eu+ev, C, b7)
	goto cR
as:
	ez = ah
	goto au
av:
	base.MemoryFill(m, eB+eC+16, C, b8)
	goto aw
cA:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ai) < uint32(gJ-eG) {
		eH = cb
		cc = eG
		goto cC
	}
	goto cB
cD:
	base.MemoryCopy(m, eH+cc, eE, ai)
	goto cE
aA:
	base.MemoryCopy(m, eO+eQ+16, eN, ci)
	goto aB
aD:
	if av != 0 {
		goto cS
	}
cT:
	Fn11741(m, b, aj)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eV = gV
	cj = J - gU
	eW = gW
cU:
	if cj != 0 {
		goto cV
	}
cW:
	gX = *(*int32)(unsafe.Add(a, uint32(u)))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(u))) = gX + (J - gY)
	goto j
cS:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aj) < uint32(gS-eU) {
		eV = av
		cj = aj
		eW = eU
		goto cU
	}
	goto cT
cV:
	base.MemoryFill(m, eV+eW, C, cj)
	goto cW
aE:
	eZ = aj
	goto aG
aH:
	base.MemoryFill(m, e1+e2+16, C, ck)
	goto aI
}
func Fn17502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, a2, a3, bd, n, be, p, b, bf, d, bg, e, bh, f, bi, bj int32
	var j, q, bk, bl, bm, bn, az, bo, r, bp, bq, br, bs, bt, s, bu int32
	var bv, bw, bx, aA, by, t, bz, bA, bB, bC, bD, u, bE, bF, bG, bH int32
	var aB, bI, v, bJ, bK, bL, bM, bN, w, bO, bP, bQ, bR, aC, bS, x int32
	var bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, aD, b2, z, b3, b4, b5 int32
	var b6, b7, A, b8, b9, ca, cb, aE, cc, B, cd, ce, cf, cg, ch, C int32
	var ci, cj, ck, cl, aF, cm, D, cn, co, cp, cq, cr, E, cs, ct, cu int32
	var cv, aG, cw, F, cx, cy, cz, cA, cB, G, cC, cD, cE, cF, aH, cG int32
	var H, cH, cI, cJ, cK, cL, I, cM, cN, cO, cP, aI, cQ, J, cR, cS int32
	var cT, cU, cV, K, cW, cX, cY, cZ, aJ, c0, L, c1, c2, c3, c4, c5 int32
	var N, c6, c7, c8, c9, aK, da, O, db, dc, dd, de, df, P, dg, dh int32
	var di, dj, aL, dk, Q, dl, dm, dn, do, dp, R, dq, dr, ds, dt, aM int32
	var du, S, dv, dw, dx, dy, dz, T, dA, dB, dC, dD, a4, dE, dF, U int32
	var c, dG, g, dH, h, dI, i, dJ, dK, k, V, dL, dM, dN, dO, aN int32
	var dP, W, dQ, dR, dS, dT, dU, X, dV, dW, dX, dY, aO, dZ, Y, d0 int32
	var d1, d2, d3, d4, Z, d5, d6, d7, d8, aP, d9, aa, ea, eb, ec, ed int32
	var ee, ab, ef, eg, eh, ei, aQ, ej, ac, ek, el, em, en, eo, ad, ep int32
	var eq, er, es, aR, et, ae, eu, ev, ew, ex, ey, af, ez, eA, eB, eC int32
	var aS, eD, ag, eE, eF, eG, eH, eI, ah, eJ, eK, eL, eM, aT, eN, ai int32
	var eO, eP, eQ, eR, eS, aj, eT, eU, eV, eW, aU, eX, ak, eY, eZ, e0 int32
	var e1, e2, al, e3, e4, e5, e6, aV, e7, am, e8, e9, fa, fb, fc, an int32
	var fd, fe, ff, fg, aW, fh, ao, fi, fj, fk, fl, fm, ap, fn, fo, fp int32
	var fq, aX, fr, aq, fs, ft, fu, fv, fw, ar, fx, fy, fz, fA, aY, fB int32
	var as, fC, fD, fE, fF, fG, at, fH, fI, fJ, fK, aZ, fL, au, fM, fN int32
	var fO, fP, fQ, av, fR, fS, fT, fU, a0, fV, aw, fW, fX, fY, fZ, f0 int32
	var ax, f1, f2, f3, f4, a5, f5, a6, a1, a7, o, f6, a8, ay, l, f7 int32
	var a9, f8, ba, f9, ga, bb, gb, gc, gd, ge int32
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = 3
	a3 = base.I32_rotl(bc, a2)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = base.I32_rotl(bd, a2)
	if l2 != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = be ^ n
		b = 252
		bf = *(*int32)(unsafe.Add(a, uint32(p&b)+uint32(_consts[45])))
		d = 8
		bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[46])))
		e = 16
		bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(e)%32))&b)+uint32(_consts[47])))
		f = 24
		bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[48])))
		bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = 28
		q = base.I32_rotl(bj^n, j)
		bk = *(*int32)(unsafe.Add(a, uint32(q&b)+uint32(_consts[49])))
		bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[50])))
		bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(e)%32))&b)+uint32(_consts[51])))
		bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[52])))
		az = bf ^ bg ^ bh ^ bi ^ bk ^ bl ^ bm ^ bn ^ a3
		bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		r = az ^ bo
		bp = *(*int32)(unsafe.Add(a, uint32(r&b)+uint32(_consts[45])))
		bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[46])))
		br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(e)%32))&b)+uint32(_consts[47])))
		bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[48])))
		bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		s = base.I32_rotl(az^bt, j)
		bu = *(*int32)(unsafe.Add(a, uint32(s&b)+uint32(_consts[49])))
		bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[50])))
		bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(e)%32))&b)+uint32(_consts[51])))
		bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aA = bp ^ bq ^ br ^ bs ^ bu ^ bv ^ bw ^ bx ^ n
		by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		t = aA ^ by
		bz = *(*int32)(unsafe.Add(a, uint32(t&b)+uint32(_consts[45])))
		bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[46])))
		bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[47])))
		bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[48])))
		bD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		u = base.I32_rotl(aA^bD, j)
		bE = *(*int32)(unsafe.Add(a, uint32(u&b)+uint32(_consts[49])))
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[50])))
		bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[51])))
		bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aB = bz ^ bA ^ bB ^ bC ^ bE ^ bF ^ bG ^ bH ^ az
		bI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		v = aB ^ bI
		bJ = *(*int32)(unsafe.Add(a, uint32(v&b)+uint32(_consts[45])))
		bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[46])))
		bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[47])))
		bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[48])))
		bN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		w = base.I32_rotl(aB^bN, j)
		bO = *(*int32)(unsafe.Add(a, uint32(w&b)+uint32(_consts[49])))
		bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[50])))
		bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[51])))
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aC = bJ ^ bK ^ bL ^ bM ^ bO ^ bP ^ bQ ^ bR ^ aA
		bS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		x = aC ^ bS
		bT = *(*int32)(unsafe.Add(a, uint32(x&b)+uint32(_consts[45])))
		bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[46])))
		bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[47])))
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[48])))
		bX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		y = base.I32_rotl(aC^bX, j)
		bY = *(*int32)(unsafe.Add(a, uint32(y&b)+uint32(_consts[49])))
		bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[50])))
		b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[51])))
		b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aD = bT ^ bU ^ bV ^ bW ^ bY ^ bZ ^ b0 ^ b1 ^ aB
		b2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		z = aD ^ b2
		b3 = *(*int32)(unsafe.Add(a, uint32(z&b)+uint32(_consts[45])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[46])))
		b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[47])))
		b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[48])))
		b7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		A = base.I32_rotl(aD^b7, j)
		b8 = *(*int32)(unsafe.Add(a, uint32(A&b)+uint32(_consts[49])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[50])))
		ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[51])))
		cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aE = b3 ^ b4 ^ b5 ^ b6 ^ b8 ^ b9 ^ ca ^ cb ^ aC
		cc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		B = aE ^ cc
		cd = *(*int32)(unsafe.Add(a, uint32(B&b)+uint32(_consts[45])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[46])))
		cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[47])))
		cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[48])))
		ch = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		C = base.I32_rotl(aE^ch, j)
		ci = *(*int32)(unsafe.Add(a, uint32(C&b)+uint32(_consts[49])))
		cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[50])))
		ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[51])))
		cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aF = cd ^ ce ^ cf ^ cg ^ ci ^ cj ^ ck ^ cl ^ aD
		cm = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		D = aF ^ cm
		cn = *(*int32)(unsafe.Add(a, uint32(D&b)+uint32(_consts[45])))
		co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[46])))
		cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[47])))
		cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[48])))
		cr = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		E = base.I32_rotl(aF^cr, j)
		cs = *(*int32)(unsafe.Add(a, uint32(E&b)+uint32(_consts[49])))
		ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(d)%32))&b)+uint32(_consts[50])))
		cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[51])))
		cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aG = cn ^ co ^ cp ^ cq ^ cs ^ ct ^ cu ^ cv ^ aE
		cw = *(*int32)(unsafe.Add(a, uint32(l1)+64))
		F = aG ^ cw
		cx = *(*int32)(unsafe.Add(a, uint32(F&b)+uint32(_consts[45])))
		cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(d)%32))&b)+uint32(_consts[46])))
		cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(e)%32))&b)+uint32(_consts[47])))
		cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[48])))
		cB = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		G = base.I32_rotl(aG^cB, j)
		cC = *(*int32)(unsafe.Add(a, uint32(G&b)+uint32(_consts[49])))
		cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(d)%32))&b)+uint32(_consts[50])))
		cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(e)%32))&b)+uint32(_consts[51])))
		cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aH = cx ^ cy ^ cz ^ cA ^ cC ^ cD ^ cE ^ cF ^ aF
		cG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
		H = aH ^ cG
		cH = *(*int32)(unsafe.Add(a, uint32(H&b)+uint32(_consts[45])))
		cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(d)%32))&b)+uint32(_consts[46])))
		cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(e)%32))&b)+uint32(_consts[47])))
		cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[48])))
		cL = *(*int32)(unsafe.Add(a, uint32(l1)+76))
		I = base.I32_rotl(aH^cL, j)
		cM = *(*int32)(unsafe.Add(a, uint32(I&b)+uint32(_consts[49])))
		cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(d)%32))&b)+uint32(_consts[50])))
		cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(e)%32))&b)+uint32(_consts[51])))
		cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aI = cH ^ cI ^ cJ ^ cK ^ cM ^ cN ^ cO ^ cP ^ aG
		cQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		J = aI ^ cQ
		cR = *(*int32)(unsafe.Add(a, uint32(J&b)+uint32(_consts[45])))
		cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(d)%32))&b)+uint32(_consts[46])))
		cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(e)%32))&b)+uint32(_consts[47])))
		cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[48])))
		cV = *(*int32)(unsafe.Add(a, uint32(l1)+84))
		K = base.I32_rotl(aI^cV, j)
		cW = *(*int32)(unsafe.Add(a, uint32(K&b)+uint32(_consts[49])))
		cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(d)%32))&b)+uint32(_consts[50])))
		cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(e)%32))&b)+uint32(_consts[51])))
		cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aJ = cR ^ cS ^ cT ^ cU ^ cW ^ cX ^ cY ^ cZ ^ aH
		c0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		L = aJ ^ c0
		c1 = *(*int32)(unsafe.Add(a, uint32(L&b)+uint32(_consts[45])))
		c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(d)%32))&b)+uint32(_consts[46])))
		c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(e)%32))&b)+uint32(_consts[47])))
		c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[48])))
		c5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		N = base.I32_rotl(aJ^c5, j)
		c6 = *(*int32)(unsafe.Add(a, uint32(N&b)+uint32(_consts[49])))
		c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(d)%32))&b)+uint32(_consts[50])))
		c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(e)%32))&b)+uint32(_consts[51])))
		c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aK = c1 ^ c2 ^ c3 ^ c4 ^ c6 ^ c7 ^ c8 ^ c9 ^ aI
		da = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		O = aK ^ da
		db = *(*int32)(unsafe.Add(a, uint32(O&b)+uint32(_consts[45])))
		dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(d)%32))&b)+uint32(_consts[46])))
		dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(e)%32))&b)+uint32(_consts[47])))
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[48])))
		df = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		P = base.I32_rotl(aK^df, j)
		dg = *(*int32)(unsafe.Add(a, uint32(P&b)+uint32(_consts[49])))
		dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(d)%32))&b)+uint32(_consts[50])))
		di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(e)%32))&b)+uint32(_consts[51])))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aL = db ^ dc ^ dd ^ de ^ dg ^ dh ^ di ^ dj ^ aJ
		dk = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		Q = aL ^ dk
		dl = *(*int32)(unsafe.Add(a, uint32(Q&b)+uint32(_consts[45])))
		dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(d)%32))&b)+uint32(_consts[46])))
		dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(e)%32))&b)+uint32(_consts[47])))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[48])))
		dp = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		R = base.I32_rotl(aL^dp, j)
		dq = *(*int32)(unsafe.Add(a, uint32(R&b)+uint32(_consts[49])))
		dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(d)%32))&b)+uint32(_consts[50])))
		ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(e)%32))&b)+uint32(_consts[51])))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[52])))
		aM = dl ^ dm ^ dn ^ do ^ dq ^ dr ^ ds ^ dt ^ aK
		du = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		S = aM ^ du
		dv = *(*int32)(unsafe.Add(a, uint32(S&b)+uint32(_consts[45])))
		dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(d)%32))&b)+uint32(_consts[46])))
		dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(e)%32))&b)+uint32(_consts[47])))
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[48])))
		dz = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		T = base.I32_rotl(aM^dz, j)
		dA = *(*int32)(unsafe.Add(a, uint32(T&b)+uint32(_consts[49])))
		dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(d)%32))&b)+uint32(_consts[50])))
		dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(e)%32))&b)+uint32(_consts[51])))
		dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[52])))
		a4 = dv ^ dw ^ dx ^ dy ^ dA ^ dB ^ dC ^ dD ^ aL
		dE = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		a6 = aM
		a1 = a4
		a7 = 124
		o = a4 ^ dE
	} else {
		dF = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		U = dF ^ n
		c = 252
		dG = *(*int32)(unsafe.Add(a, uint32(U&c)+uint32(_consts[45])))
		g = 8
		dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&c)+uint32(_consts[46])))
		h = 16
		dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&c)+uint32(_consts[47])))
		i = 24
		dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(i)%32))&c)+uint32(_consts[48])))
		dK = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		k = 28
		V = base.I32_rotl(dK^n, k)
		dL = *(*int32)(unsafe.Add(a, uint32(V&c)+uint32(_consts[49])))
		dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&c)+uint32(_consts[50])))
		dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&c)+uint32(_consts[51])))
		dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aN = dG ^ dH ^ dI ^ dJ ^ dL ^ dM ^ dN ^ dO ^ a3
		dP = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		W = aN ^ dP
		dQ = *(*int32)(unsafe.Add(a, uint32(W&c)+uint32(_consts[45])))
		dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&c)+uint32(_consts[46])))
		dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&c)+uint32(_consts[47])))
		dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(i)%32))&c)+uint32(_consts[48])))
		dU = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		X = base.I32_rotl(aN^dU, k)
		dV = *(*int32)(unsafe.Add(a, uint32(X&c)+uint32(_consts[49])))
		dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&c)+uint32(_consts[50])))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&c)+uint32(_consts[51])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aO = dQ ^ dR ^ dS ^ dT ^ dV ^ dW ^ dX ^ dY ^ n
		dZ = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		Y = aO ^ dZ
		d0 = *(*int32)(unsafe.Add(a, uint32(Y&c)+uint32(_consts[45])))
		d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(g)%32))&c)+uint32(_consts[46])))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(h)%32))&c)+uint32(_consts[47])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(i)%32))&c)+uint32(_consts[48])))
		d4 = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		Z = base.I32_rotl(aO^d4, k)
		d5 = *(*int32)(unsafe.Add(a, uint32(Z&c)+uint32(_consts[49])))
		d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(g)%32))&c)+uint32(_consts[50])))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(h)%32))&c)+uint32(_consts[51])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aP = d0 ^ d1 ^ d2 ^ d3 ^ d5 ^ d6 ^ d7 ^ d8 ^ aN
		d9 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		aa = aP ^ d9
		ea = *(*int32)(unsafe.Add(a, uint32(aa&c)+uint32(_consts[45])))
		eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(g)%32))&c)+uint32(_consts[46])))
		ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(h)%32))&c)+uint32(_consts[47])))
		ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(i)%32))&c)+uint32(_consts[48])))
		ee = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		ab = base.I32_rotl(aP^ee, k)
		ef = *(*int32)(unsafe.Add(a, uint32(ab&c)+uint32(_consts[49])))
		eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(g)%32))&c)+uint32(_consts[50])))
		eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(h)%32))&c)+uint32(_consts[51])))
		ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aQ = ea ^ eb ^ ec ^ ed ^ ef ^ eg ^ eh ^ ei ^ aO
		ej = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		ac = aQ ^ ej
		ek = *(*int32)(unsafe.Add(a, uint32(ac&c)+uint32(_consts[45])))
		el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(g)%32))&c)+uint32(_consts[46])))
		em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(h)%32))&c)+uint32(_consts[47])))
		en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(i)%32))&c)+uint32(_consts[48])))
		eo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		ad = base.I32_rotl(aQ^eo, k)
		ep = *(*int32)(unsafe.Add(a, uint32(ad&c)+uint32(_consts[49])))
		eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(g)%32))&c)+uint32(_consts[50])))
		er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(h)%32))&c)+uint32(_consts[51])))
		es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aR = ek ^ el ^ em ^ en ^ ep ^ eq ^ er ^ es ^ aP
		et = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		ae = aR ^ et
		eu = *(*int32)(unsafe.Add(a, uint32(ae&c)+uint32(_consts[45])))
		ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&c)+uint32(_consts[46])))
		ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(h)%32))&c)+uint32(_consts[47])))
		ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(i)%32))&c)+uint32(_consts[48])))
		ey = *(*int32)(unsafe.Add(a, uint32(l1)+84))
		af = base.I32_rotl(aR^ey, k)
		ez = *(*int32)(unsafe.Add(a, uint32(af&c)+uint32(_consts[49])))
		eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&c)+uint32(_consts[50])))
		eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&c)+uint32(_consts[51])))
		eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aS = eu ^ ev ^ ew ^ ex ^ ez ^ eA ^ eB ^ eC ^ aQ
		eD = *(*int32)(unsafe.Add(a, uint32(l1)+72))
		ag = aS ^ eD
		eE = *(*int32)(unsafe.Add(a, uint32(ag&c)+uint32(_consts[45])))
		eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&c)+uint32(_consts[46])))
		eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&c)+uint32(_consts[47])))
		eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&c)+uint32(_consts[48])))
		eI = *(*int32)(unsafe.Add(a, uint32(l1)+76))
		ah = base.I32_rotl(aS^eI, k)
		eJ = *(*int32)(unsafe.Add(a, uint32(ah&c)+uint32(_consts[49])))
		eK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(g)%32))&c)+uint32(_consts[50])))
		eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&c)+uint32(_consts[51])))
		eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aT = eE ^ eF ^ eG ^ eH ^ eJ ^ eK ^ eL ^ eM ^ aR
		eN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
		ai = aT ^ eN
		eO = *(*int32)(unsafe.Add(a, uint32(ai&c)+uint32(_consts[45])))
		eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&c)+uint32(_consts[46])))
		eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(h)%32))&c)+uint32(_consts[47])))
		eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(i)%32))&c)+uint32(_consts[48])))
		eS = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		aj = base.I32_rotl(aT^eS, k)
		eT = *(*int32)(unsafe.Add(a, uint32(aj&c)+uint32(_consts[49])))
		eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&c)+uint32(_consts[50])))
		eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&c)+uint32(_consts[51])))
		eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aU = eO ^ eP ^ eQ ^ eR ^ eT ^ eU ^ eV ^ eW ^ aS
		eX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		ak = aU ^ eX
		eY = *(*int32)(unsafe.Add(a, uint32(ak&c)+uint32(_consts[45])))
		eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&c)+uint32(_consts[46])))
		e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(h)%32))&c)+uint32(_consts[47])))
		e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(i)%32))&c)+uint32(_consts[48])))
		e2 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		al = base.I32_rotl(aU^e2, k)
		e3 = *(*int32)(unsafe.Add(a, uint32(al&c)+uint32(_consts[49])))
		e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(g)%32))&c)+uint32(_consts[50])))
		e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&c)+uint32(_consts[51])))
		e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aV = eY ^ eZ ^ e0 ^ e1 ^ e3 ^ e4 ^ e5 ^ e6 ^ aT
		e7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		am = aV ^ e7
		e8 = *(*int32)(unsafe.Add(a, uint32(am&c)+uint32(_consts[45])))
		e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(g)%32))&c)+uint32(_consts[46])))
		fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&c)+uint32(_consts[47])))
		fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&c)+uint32(_consts[48])))
		fc = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		an = base.I32_rotl(aV^fc, k)
		fd = *(*int32)(unsafe.Add(a, uint32(an&c)+uint32(_consts[49])))
		fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(g)%32))&c)+uint32(_consts[50])))
		ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&c)+uint32(_consts[51])))
		fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aW = e8 ^ e9 ^ fa ^ fb ^ fd ^ fe ^ ff ^ fg ^ aU
		fh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		ao = aW ^ fh
		fi = *(*int32)(unsafe.Add(a, uint32(ao&c)+uint32(_consts[45])))
		fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(g)%32))&c)+uint32(_consts[46])))
		fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(h)%32))&c)+uint32(_consts[47])))
		fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(i)%32))&c)+uint32(_consts[48])))
		fm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		ap = base.I32_rotl(aW^fm, k)
		fn = *(*int32)(unsafe.Add(a, uint32(ap&c)+uint32(_consts[49])))
		fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(g)%32))&c)+uint32(_consts[50])))
		fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&c)+uint32(_consts[51])))
		fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aX = fi ^ fj ^ fk ^ fl ^ fn ^ fo ^ fp ^ fq ^ aV
		fr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		aq = aX ^ fr
		fs = *(*int32)(unsafe.Add(a, uint32(aq&c)+uint32(_consts[45])))
		ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(g)%32))&c)+uint32(_consts[46])))
		fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(h)%32))&c)+uint32(_consts[47])))
		fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(i)%32))&c)+uint32(_consts[48])))
		fw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		ar = base.I32_rotl(aX^fw, k)
		fx = *(*int32)(unsafe.Add(a, uint32(ar&c)+uint32(_consts[49])))
		fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[50])))
		fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(h)%32))&c)+uint32(_consts[51])))
		fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aY = fs ^ ft ^ fu ^ fv ^ fx ^ fy ^ fz ^ fA ^ aW
		fB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		as = aY ^ fB
		fC = *(*int32)(unsafe.Add(a, uint32(as&c)+uint32(_consts[45])))
		fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[46])))
		fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(h)%32))&c)+uint32(_consts[47])))
		fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(i)%32))&c)+uint32(_consts[48])))
		fG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		at = base.I32_rotl(aY^fG, k)
		fH = *(*int32)(unsafe.Add(a, uint32(at&c)+uint32(_consts[49])))
		fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[50])))
		fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(h)%32))&c)+uint32(_consts[51])))
		fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(i)%32))&c)+uint32(_consts[52])))
		aZ = fC ^ fD ^ fE ^ fF ^ fH ^ fI ^ fJ ^ fK ^ aX
		fL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		au = aZ ^ fL
		fM = *(*int32)(unsafe.Add(a, uint32(au&c)+uint32(_consts[45])))
		fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[46])))
		fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(h)%32))&c)+uint32(_consts[47])))
		fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(i)%32))&c)+uint32(_consts[48])))
		fQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		av = base.I32_rotl(aZ^fQ, k)
		fR = *(*int32)(unsafe.Add(a, uint32(av&c)+uint32(_consts[49])))
		fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(g)%32))&c)+uint32(_consts[50])))
		fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(h)%32))&c)+uint32(_consts[51])))
		fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(i)%32))&c)+uint32(_consts[52])))
		a0 = fM ^ fN ^ fO ^ fP ^ fR ^ fS ^ fT ^ fU ^ aY
		fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		aw = a0 ^ fV
		fW = *(*int32)(unsafe.Add(a, uint32(aw&c)+uint32(_consts[45])))
		fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(g)%32))&c)+uint32(_consts[46])))
		fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(h)%32))&c)+uint32(_consts[47])))
		fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(i)%32))&c)+uint32(_consts[48])))
		f0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ax = base.I32_rotl(a0^f0, k)
		f1 = *(*int32)(unsafe.Add(a, uint32(ax&c)+uint32(_consts[49])))
		f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(g)%32))&c)+uint32(_consts[50])))
		f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(h)%32))&c)+uint32(_consts[51])))
		f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(i)%32))&c)+uint32(_consts[52])))
		a5 = fW ^ fX ^ fY ^ fZ ^ f1 ^ f2 ^ f3 ^ f4 ^ aZ
		f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
		a6 = a0
		a1 = a5
		a7 = 4
		o = a5 ^ f5
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l1+a7)))
	a8 = 29
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotl(a1, a8)
	ay = base.I32_rotl(f6^a1, int32(28))
	l = 252
	f7 = *(*int32)(unsafe.Add(a, uint32(ay&l)+uint32(_consts[49])))
	a9 = 24
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(a9)%32))&l)+uint32(_consts[48])))
	ba = 16
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(ba)%32))&l)+uint32(_consts[47])))
	ga = *(*int32)(unsafe.Add(a, uint32(o&l)+uint32(_consts[45])))
	bb = 8
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(bb)%32))&l)+uint32(_consts[46])))
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(bb)%32))&l)+uint32(_consts[50])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ba)%32))&l)+uint32(_consts[51])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(a9)%32))&l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(f7^(f8^(f9^(ga^gb)))^gc^gd^ge^a6, a8)
	return
}
func Fn19905(m *base.Module, l0 int32) int32 {
	a := m.M
	var cT, r, ae, a0, a1, cU, cV, c, b, e, x, n, af, s, a2, ag int32
	var a3, cW, cX, cY, cZ, c0, c1, c2, c3, F, c4, a4, c5, c6, c7, c8 int32
	var c9, da, a5, db, dc, a6, dd, de, ah, df, a7, dg, ai, a8, dh, di int32
	var dj, dk, dl, dm, a9, d, G, g, dn, do, dp, dq, dr, ds, H, dt int32
	var du, dv, dw, ba, dx, bb, dy, bc, bd, I, dz, be, T, aj, U, ak int32
	var dA, bf, bg, bh, bi, bj, V, bk, W, bl, bm, bn, y, bo, bp, dB int32
	var dC, dD, dE, bq, dF, dG, dH, dI, al, am, br, bs, an, bt, bu, dJ int32
	var dK, bv, bw, bx, X, ao, ap, aq, t, ar, as, at, z, au, J, av int32
	var K, aw, k, ax, u, ay, by, az, bz, bA, aA, bB, bC, bD, aB, bE int32
	var aC, A, aD, Y, dL, dM, aE, aF, dN, bF, bG, bH, bI, bJ, dO, dP int32
	var bK, dQ, dR, dS, dT, L, Z, aa, bL, bM, bN, bO, bP, bQ, dU, dV int32
	var bR, h, dW, N, dX, dY, dZ, aG, aH, d0, bS, bT, d1, aI, d2, bU int32
	var bV, bW, d3, bX, d4, bY, bZ, d5, d6, d7, d8, b0, d9, ea, eb, ec int32
	var b1, ed, ee, ef, eg, b2, eh, ei, ej, ek, el, em, en, eo, ep, ab int32
	var ac, eq, er, b3, es, et, eu, b4, b5, aJ, aK, ev, b6, ew, b7, b8 int32
	var b9, ex, ey, ez, eA, eB, ca, eC, eD, eE, aL, cb, ad, eF, eG, eH int32
	var eI, eJ, eK, eL, cc, eM, cd, eN, ce, cf, O, eO, cg, ch, eP, ci int32
	var eQ, eR, eS, eT, eU, cj, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, aM, ck, fr, fs, cl, cm, ft, cn, fu, fv int32
	var co, l, fw, cp, fx, cq, aN, aO, cr, B, v, fy, cs, aP, ct, fz int32
	var fA, aQ, cu, cv, cw, fB, fC, fD, fE, fF, w, q, cx, fG, fH, fI int32
	var o, cy, cz, fJ, fK, fL, cA, fM, cB, f, P, p, i, Q, R, fN int32
	var cC, fO, cD, fP, aR, S, cE, cF, fQ, fR, fS, fT, C, j, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var aS, gc, aT, aU, gd, aV, cG, ge, aW, gf, cH, gg, aX, gh, gi, gj int32
	var gk, gl, gm, gn, cI, D, E int32
	var gp, aY, gq, gr float64
	var aZ, gs, cJ, gt, gu, gv, cK, cL, cM, cN, cO, cP, cQ, cR, gw, gx int64
	var cS int64
	_, _, _, _, _, _, _, _ = c5, c8, dj, fa, fr, f5, f7, gk
	cT = m.G0
	r = cT - 240
	m.G0 = r
	if l0 != 0 {
		goto E
	}
	a0 = 8467821
F:
	a1 = 21
	Fn19851(m, a1, a0, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 94608
	*(*int32)(unsafe.Add(a, uint32(r))) = 8796037
	Fn19851(m, 21, 9005116, r)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	D = a1
	E = r
d:
	m.G0 = E + 240
	return D
G:
	c = l0
	b = r
	e = ae
	x = ae
	n = l0 + 136
	af = 0
	s = l0 + 104
H:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+151)))
	if a2 == 2 {
		goto k
	}
	ag = a2
p:
	a3 = ag & 255
	if a3 != 3 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	gs = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < gs {
		goto J
	}
K:
	a7 = Fn19915(m, c)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(a8)
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cJ
	dh = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(dh)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	if a7 == ai {
		goto L
	}
M:
	dj = Fn19916(m, ah, a7)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+151)))
	ag = dl
	goto p
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto G
	}
	a0 = 8467776
	goto F
a:
	return 0
N:
	cI = 7
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cI
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	D = cI
	E = p
	goto d
e:
	fN = *(*int32)(unsafe.Add(a, uint32(e)+72))
	cC = fN & P
	if cC != 17 {
		D = cC
		E = p
		goto d
	}
	if af == 50 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cD = Fn19924(m, f)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if cD != 0 {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	gx = *(*int64)(unsafe.Add(a, uint32(f)+136))
	if 0 < gx {
		goto Q
	}
R:
	cH = Fn19915(m, f)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aX
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(gh)
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cS
	gi = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(gi)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = cS
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aX
	if cH == aX {
		goto S
	}
T:
	gk = Fn19916(m, aW, cH)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
U:
	if 0 <= fO {
		goto V
	}
W:
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	c = f
	b = p
	e = gn
	x = i
	n = Q
	af = af + 1
	s = R
	goto H
k:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	a9 = dm & 12
	if a9 != 0 {
		goto X
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ft + 1
	cn = Fn19923(m, c)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = fv - 1
	if cn != 100 {
		l = cn
		goto c
	}
Y:
	co = 100
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = co
	D = co
	E = b
	goto d
I:
	if a3 != 1 {
		goto k
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if cW&3 != 0 {
		goto Z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if c0 == 0 {
		goto aa
	}
ab:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+94)))
	if c1&130 == 0 {
		goto i
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+181)))
	if c2 != 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if c3 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c4 < 2 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if a4 == 0 {
		goto q
	}
	c5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, F, n)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
i:
	da = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = da + 1
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	if a5&64 != 0 {
		goto ac
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+196))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = db + 1
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	a6 = dc
ad:
	if a6&128 != 0 {
		goto ae
	}
af:
	de = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 17
	cX = int32(*(*int8)(unsafe.Add(a, uint32(c)+150)))
	if 0 <= cX {
		f = c
		P = 1
		p = b
		i = x
		Q = n
		R = s
		goto e
	}
	cY = Fn19913(m, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f = c
	P = cY
	p = b
	i = x
	Q = n
	R = s
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = 0
	goto ab
q:
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+64))
	c8 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, F, b+216)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+216))
	aY = base.F64_mul(gp, float64(8.64e+07))
	if base.F64_lt(aY, float64(-9.223372036854775e+18)) != 0 {
		aZ = int64(-9223372036854775807 - 1)
		goto r
	}
	if base.F64_gt(aY, float64(9.223372036854775e+18)) != 0 {
		aZ = 9223372036854775807
		goto r
	}
	aZ = base.I64_trunc_sat_f64_s(aY)
r:
	*(*int64)(unsafe.Add(a, uint32(n))) = aZ
	goto i
ac:
	a6 = a5
	goto ad
ae:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = dd + 1
	goto af
J:
	Fn19914(m, ah, c)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto K
L:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if di == 0 {
		ag = a8
		goto p
	}
	goto M
c:
	gw = *(*int64)(unsafe.Add(a, uint32(n)))
	if 0 < gw {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	if l == 101 {
		goto ai
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(c)+150)))
	if 0 <= fG {
		o = l
		goto f
	}
	fH = Fn19913(m, c)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	o = fH
f:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = o
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cz == 0 {
		goto aj
	}
ak:
	fK = Fn19916(m, cy, cz)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK != 7 {
		f = c
		P = o
		p = b
		i = x
		Q = n
		R = s
		goto e
	}
	cA = 7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cA
	fM = int32(*(*int8)(unsafe.Add(a, uint32(c)+150)))
	if fM < 0 {
		goto al
	}
	cB = o
am:
	f = c
	P = cB
	p = b
	i = x
	Q = n
	R = s
	goto e
X:
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	G = d + 40
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9 != 4 {
		goto an
	}
	Fn19859(m, G, 8)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ds != 7 {
		goto s
	}
ao:
	H = 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if dt != 0 {
		l = H
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g)+88)))
	if du != 0 {
		l = H
		goto c
	}
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+87)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if 0 < dw {
		goto ap
	}
aq:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+308)) = uint16(ba)
	dx = *(*int32)(unsafe.Add(a, uint32(g)+304))
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = dx + 1
	bb = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if bb == ba {
		l = H
		goto c
	}
	Fn19917(m, bb, 8397341, 0)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+268))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+168))
	if bd == 0 {
		l = H
		goto c
	}
	I = bd
ar:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 7
	dz = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = dz + 1
	be = *(*int32)(unsafe.Add(a, uint32(I)+168))
	if be != 0 {
		I = be
		goto ar
	}
	l = H
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = as + 1
	if X <= as {
		goto as
	}
	au = at
	av = X
	aw = as
	ax = ao
	ay = aq
	z = au
	J = av
	K = aw
	k = ax
	u = ay
at:
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if K < by {
		aC = s
		A = K
		goto t
	}
	az = K - by
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if az < bA {
		aC = bz
		A = az
		goto t
	}
	aA = u + 4
	bB = az
	bC = bA
au:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bB - bC
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE <= aB {
		aA = aA + 4
		bB = aB
		bC = bE
		goto au
	}
	aC = bD
	A = aB
t:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ar != 0 {
		L = J
		Z = k
		aa = u
		goto m
	}
	Y = aD + A*20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if dL != 252 {
		L = J
		Z = k
		aa = u
		goto m
	}
	if k <= 0 {
		goto av
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aE = u
	aF = 0
aw:
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dN == dM {
		bG = aF
		goto u
	}
	bF = aF + 1
	if k != bF {
		aE = aE + 4
		aF = bF
		goto aw
	}
ax:
	bH = k + 1
	bI = bH << 2
	bJ = Fn19918(m, t, bI, base.B2i32(k != 0))
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bJ
	if bJ != 0 {
		goto ay
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(bK+k<<2))) = dP
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	dR = dQ&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	L = dT + J
	Z = bH
	aa = bK
m:
	if ap&12 != 8 {
		bQ = at
		goto v
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aD+A*20))))
	if bL == 190 {
		goto w
	}
	if base.B2i32(bL == 8)&base.B2i32(0 < K) != 0 {
		goto w
	}
	bM = z + 1
	if z < L {
		au = bM
		av = L
		aw = z
		ax = Z
		ay = aa
		z = au
		J = av
		K = aw
		k = ax
		u = ay
		goto at
	}
	bN = bM
az:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	bO = bN
	bP = 101
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	l = bP
	goto c
aB:
	V = *(*int32)(unsafe.Add(a, uint32(T)+368))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+372))
	W = int32(uint32(bk) >> 2)
	if W == 0 {
		goto aC
	}
	bm = W & 3
	bn = 0
	if 16 <= uint32(bk) {
		goto aD
	}
	br = bn
	bs = U
aE:
	an = V + br<<2
	bt = bm
	bu = bs
aF:
	dJ = *(*int32)(unsafe.Add(a, uint32(an)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	bv = dK + bu
	bw = bt - 1
	if bw != 0 {
		an = an + 4
		bt = bw
		bu = bv
		goto aF
	}
	bx = bv
aG:
	X = bx
	ao = W
	ap = ak
	aq = V
	t = aj
	ar = 0
	goto l
x:
	bj = 0
	X = bf
	ao = bj
	ap = bg
	aq = bj
	t = bh
	ar = bi
	goto l
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aj = T + 360
	U = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+376)))
	if dA&16 != 0 {
		goto aB
	}
	bf = U
	bg = ak
	bh = aj
	bi = 0
	goto x
an:
	gt = *(*int64)(unsafe.Add(a, uint32(g)+32))
	Fn19859(m, G, 8)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if do == 7 {
		goto ao
	}
	if gt&16777216 != 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	bf = dp
	bg = dq
	bh = 0
	bi = 1
	goto x
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = 1
	goto aq
aC:
	bl = 0
	X = U
	ao = bl
	ap = ak
	aq = V
	t = aj
	ar = bl
	goto l
aD:
	y = V
	bo = bn
	bp = U
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(y+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	bq = 4
	dF = *(*int32)(unsafe.Add(a, uint32(y+bq)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	al = dC + (dE + (dG + (dI + bp)))
	am = bo + bq
	if W&1073741820 != am {
		y = y + 16
		bo = am
		bp = al
		goto aH
	}
	if bm == 0 {
		bx = al
		goto aG
	}
	br = am
	bs = al
	goto aE
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	dU = *(*int32)(unsafe.Add(a, uint32(g)+296))
	if dU != 0 {
		goto aI
	}
	bR = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+236)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4294967296000000000
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	h = aD + A*20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch dW - 238 {
	case 0:
		goto aJ
	default:
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 9:
		goto aQ
	case 10:
		goto aR
	case 12, 13:
		goto aS
	case 14:
		ad = 8699414
		goto y
	case 15:
		goto aT
	case 16:
		goto aU
	}
	aL = h + 16
z:
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cb == 0 {
		goto b
	}
	ad = cb
y:
	eF = Fn27955(m, ad)
	a = m.M
	Fn19867(m, b+216, ad, eF&1073741823)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
b:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if eH&7 == 0 {
		goto g
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eI != 0 {
		goto g
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+88)))
	if eJ != 0 {
		goto g
	}
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+87)) = uint8(eK)
	eL = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if 0 < eL {
		goto aV
	}
aW:
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+308)) = uint16(cc)
	eM = *(*int32)(unsafe.Add(a, uint32(g)+304))
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = eM + 1
	cd = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if cd == cc {
		goto g
	}
	Fn19917(m, cd, 8397341, 0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+268))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = 7
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+168))
	if cf == 0 {
		goto g
	}
	O = cf
aX:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 7
	eO = *(*int32)(unsafe.Add(a, uint32(O)+40))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = eO + 1
	cg = *(*int32)(unsafe.Add(a, uint32(O)+168))
	if cg != 0 {
		O = cg
		goto aX
	}
g:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ch == 0 {
		goto n
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(ch+eP))) = uint8(ci)
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if eQ == ci {
		goto n
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	if eR&4 != 0 {
		goto n
	}
	eS = Fn19879(m, b+216)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cj = eS
aY:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	if eV&12 == 8 {
		goto aZ
	}
	cN = base.I64_extend_i32_s(A)
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if e5&144 != 0 {
		goto a0
	}
	e7 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(e7)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cN
a1:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8<<2)+uint32(_consts[53])))
	fa = Fn19921(m, d+80, e9, -1, 1, 0)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cO = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+137)))
	if fc&144 != 0 {
		goto a2
	}
	fe = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(fe)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = cO
a3:
	cP = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d)+177)))
	if ff&144 != 0 {
		goto a4
	}
	fh = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(fh)
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = cP
a5:
	cQ = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if fi&144 != 0 {
		goto a6
	}
	fk = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+216)) = uint16(fk)
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = cQ
a7:
	cR = int64(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+297)))
	if fl&144 != 0 {
		goto a8
	}
	fn = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+296)) = uint16(fn)
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = cR
a9:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+337)))
	if fo&144 != 0 {
		goto ba
	}
	fq = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+336)) = uint16(fq)
bb:
	aM = 240
A:
	ck = 1
	fr = Fn19921(m, aM+d, cj, -1, ck, 14029)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = G
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cl != 0 {
		goto bc
	}
	cm = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cm
	if cl != 0 {
		l = ck
		goto c
	}
	goto Y
w:
	bQ = z
	goto v
as:
	bN = at
	goto az
u:
	if bG != k {
		L = J
		Z = k
		aa = u
		goto m
	}
	goto ax
av:
	bG = 0
	goto u
ay:
	bO = z
	bP = 1
	goto aA
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9
	Fn19919(m, c, 8903321, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	l = 1
	goto c
aJ:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	eD = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eC
	Fn19872(m, b+216, 8562452, b+208)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto b
aS:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = eB
	goto z
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 != 0 {
		goto be
	}
bf:
	Fn19867(m, b+216, 9006167, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
aO:
	es = *(*int32)(unsafe.Add(a, uint32(h)+16))
	et = *(*int32)(unsafe.Add(a, uint32(es)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = et
	Fn19872(m, b+216, 8631442, b+176)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
aP:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+16)))
	if ac&2 != 0 {
		goto bg
	}
	if ac&36 != 0 {
		goto bh
	}
	if ac&8 != 0 {
		goto bi
	}
	if ac&1 != 0 {
		goto bj
	}
	b3 = 9243207
bk:
	ad = b3
	goto y
aN:
	eo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gq = *(*float64)(unsafe.Add(a, uint32(eo)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = gq
	Fn19872(m, b+216, 8767500, b+128)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto b
aT:
	em = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	Fn19872(m, b+216, 8961680, b+112)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto b
aM:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gu = *(*int64)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gu
	Fn19872(m, b+216, 8886096, b+96)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto b
aK:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	ei = int32(*(*int16)(unsafe.Add(a, uint32(b2))))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eh
	Fn19872(m, b+216, 9240647, b+80)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto b
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(b1))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	Fn19872(m, b+216, 9240647, b - -64)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto b
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d9<<2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	Fn19872(m, b+216, 8562363, b+48)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
aQ:
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dX
	Fn19872(m, b+216, 8952637, b+32)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if dZ != 0 {
		goto bl
	}
bm:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bZ = bY + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(d5) <= uint32(bZ) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bZ
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	d8 = 41
	*(*uint8)(unsafe.Add(a, uint32(d7+bY))) = uint8(d8)
	goto b
bl:
	aG = N + 20
	aH = 0
bo:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d0+aH))))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bT != 0 {
		goto bp
	}
	aI = 9355702
bq:
	d2 = Fn27948(m, aI, 23765584)
	a = m.M
	if d2 != 0 {
		goto br
	}
	bU = 9131329
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bU
	if bS&2 != 0 {
		goto bt
	}
	bV = 9355702
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	if bS&1 != 0 {
		goto bv
	}
	bW = 9355702
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bW
	Fn19872(m, b+216, 8558660, b+16)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bX = aH + 1
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if uint32(bX) < uint32(d4) {
		aG = aG + 4
		aH = bX
		goto bo
	}
	goto bm
bp:
	d1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = d1
	goto bq
br:
	bU = aI
	goto bs
bt:
	bV = 9224142
	goto bu
bv:
	bW = 9225772
	goto bw
bn:
	Fn19867(m, b+216, 9258561, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
bg:
	aL = ab + 8
	goto z
bh:
	gv = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gv
	Fn19872(m, b+216, 8886096, b+160)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto b
bi:
	gr = *(*float64)(unsafe.Add(a, uint32(ab)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = gr
	Fn19872(m, b+216, 8767500, b+144)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto b
bj:
	b3 = 9081039
	goto bk
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b9
	ez = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eA = 93
	*(*uint8)(unsafe.Add(a, uint32(ez+b8))) = uint8(eA)
	goto b
be:
	aJ = b4 + 4
	aK = 1
by:
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ev
	if aK == 1 {
		goto bz
	}
	b6 = 44
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b6
	Fn19872(m, b+216, 8430294, b+192)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b7 = aK + 1
	if uint32(b7) <= uint32(b5) {
		aJ = aJ + 4
		aK = b7
		goto by
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	b9 = b8 + 1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(b9) < uint32(ex) {
		goto bx
	}
	goto bf
bz:
	b6 = 91
	goto bA
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = 1
	goto aW
n:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cj = eU
	goto aY
aZ:
	cK = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if eW&144 != 0 {
		goto bB
	}
	eY = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(eY)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cK
bC:
	cL = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+97)))
	if eZ&144 != 0 {
		goto bD
	}
	e1 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(e1)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cL
bE:
	cM = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+137)))
	if e2&144 != 0 {
		goto bF
	}
	e4 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(e4)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = cM
	aM = 160
	goto A
bB:
	Fn19920(m, G, cK)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto bC
bD:
	Fn19920(m, d+80, cL)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto bE
bF:
	Fn19920(m, d+120, cM)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aM = 160
	goto A
a0:
	Fn19920(m, G, cN)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto a1
a2:
	Fn19920(m, d+120, cO)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto a3
a4:
	Fn19920(m, d+160, cP)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto a5
a6:
	Fn19920(m, d+200, cQ)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto a7
a8:
	Fn19920(m, d+280, cR)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto a9
ba:
	Fn19922(m, d+320)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto bb
bc:
	cm = 7
	goto bd
ag:
	Fn19914(m, e, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto ah
ai:
	cp = 101
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if fx == 0 {
		o = cp
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cq <= 0 {
		goto bG
	}
	aN = 0
	aO = aN
	cr = aN
	B = cq
	v = aN
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = fy + aO
	aP = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	if aP == 0 {
		w = B
		q = v
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ct)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fA)+232))
	if aQ == 0 {
		w = B
		q = v
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cv
	if cu <= cv {
		w = B
		q = v
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if cw == 0 {
		w = B
		q = v
		goto h
	}
	if v != 0 {
		w = B
		q = v
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(e)+276))
	fC = *(*int32)(unsafe.Add(a, uint32(cs)))
	fD = m.T0[cw].(func(*base.Module, int32, int32, int32, int32) int32)(m, fB, e, fC, cu)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = fF
	q = fD
h:
	cx = cr + 1
	if cx < w {
		aO = aO + 16
		cr = cx
		B = w
		v = q
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	if q != 0 {
		o = 1
		goto f
	}
	o = 101
	goto f
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	o = cp
	goto f
aj:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+87)))
	if fJ == 0 {
		f = c
		P = o
		p = b
		i = x
		Q = n
		R = s
		goto e
	}
	goto ak
al:
	cB = cA
	goto am
O:
	D = 17
	E = p
	goto d
P:
	aR = 0
	S = *(*int32)(unsafe.Add(a, uint32(i)+292))
	if S == aR {
		C = aR
		goto o
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(S)+16)))
	cF = 514
	if cE&cF != cF {
		goto B
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+18)))
	if fQ != 1 {
		goto B
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	C = fR
o:
	j = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if j == 0 {
		goto j
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(fU) <= uint32(j) {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(fV) <= uint32(j) {
		goto bI
	}
	fX = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(j) < uint32(fX) {
		goto C
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)+336))
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	*(*int32)(unsafe.Add(a, uint32(i)+336)) = j
j:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if gb != 0 {
		goto N
	}
	aS = 0
	if C == aS {
		aV = aS
		goto D
	}
	gc = Fn27955(m, C)
	a = m.M
	aT = gc + 1
	aU = Fn19876(m, i, base.I64_extend_i32_u(aT))
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if aU == 0 {
		aV = aS
		goto D
	}
	if aT != 0 {
		goto bJ
	}
bK:
	aV = aU
D:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = aV
	cG = Fn19916(m, i, cD)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cG
	D = cG
	E = p
	goto d
B:
	if cE&1 != 0 {
		C = aR
		goto o
	}
	fS = Fn19870(m, S, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	C = fS
	goto o
C:
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+528))
	if fZ != 0 {
		goto bL
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[55]))
	if f1 != 0 {
		goto bM
	}
bN:
	f9 = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[f9].(func(*base.Module, int32))(m, j)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto j
bI:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+344))
	*(*int32)(unsafe.Add(a, uint32(j))) = fW
	*(*int32)(unsafe.Add(a, uint32(i)+344)) = j
	goto j
bL:
	Fn19856(m, i, j)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto j
bM:
	f2 = *(*int32)(unsafe.Add(a, _consts[57]))
	f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = 25702016
	f6 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = f6 - f3
	f7 = 25702052
	f8 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = f8 - 1
	goto bN
bJ:
	base.MemoryCopy(m, aU, C, aT)
	goto bK
Q:
	Fn19914(m, aW, f)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto R
S:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if gj == 0 {
		goto U
	}
	goto T
V:
	gm = 254
	*(*uint8)(unsafe.Add(a, uint32(f)+149)) = uint8(gm)
	goto W
}
func Fn20989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, dY, as, at, ad, bA, bB, aP, dZ, d0, aQ, au, d1, ae, d2, V int32
	var c, f, bC, aR, W, F, X, bD, aS, bE, G, H, Y, Z, I, af int32
	var d3, bF, r, bG, d4, av, d5, aw, d6, d7, bH, d8, d9, ea, N, eb int32
	var ax, ec, bI, ay, bJ, bK, bL, ed, ee, ef, eg, aT, ag, bM, bN, eh int32
	var ei, ej, ek, u, el, bO, aU, bP, bQ, bR, bS, bT, aV, bU, bV, bW int32
	var em, en, s, eo, ep, bX, bY, bZ, aW, b0, z, J, K, aX, az, b1 int32
	var b2, b3, aA, b4, b5, aY, aB, eq, aC, er, es, et, aZ, a0, b6, b7 int32
	var b8, a1, b9, eu, ca, cb, cc, cd, ev, ce, cf, cg, ch, ew, ci, a2 int32
	var a3, aD, aE, cj, ck, cl, ex, aF, cm, cn, co, ey, a4, cp, cq, a5 int32
	var ez, a6, cr, eA, eB, cs, a7, aG, eC, aH, ct, a8, cu, aI, cv, eD int32
	var cw, cx, cy, eE, eF, eG, eH, cz, a9, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, cA, eT, cB, eU, eV, eW, cC, ba, cD, cE, cF, cG int32
	var cH, eX, eY, cI, aJ, cJ, aa, cK, eZ, e0, e1, cL, cM, bb, cN, cO int32
	var cP, cQ, cR, cS, cT, O, ab, cU, cV, ah, cW, e2, cX, cY, cZ, c0 int32
	var c1, c2, ai, aj, e3, e4, c3, c4, c5, c6, e5, e6, e7, c7, e8, e9 int32
	var fa, fb, P, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, ac, Q, R int32
	var S, T, c8, b, bc, g, q, w, A, U, c9, da, x, y, db, dc int32
	var dd, aK, e, k, fm, fn, bd, fo, fp, de, ak, fq, fr, fs, ft, B int32
	var fu, fv, be, fw, fx, fy, bf, fz, fA, df, al, fB, fC, fD, fE, C int32
	var fF, fG, bg, fH, dg, fI, dh, am, fJ, fK, fL, fM, h, fN, di, fO int32
	var an, dj, dk, fP, dl, fQ, fR, fS, bh, dm, fT, fU, fV, fW, aL, fX int32
	var dn, bi, do, fY, dp, fZ, f0, f1, dq, dr, f2, f3, v, bj, f4, ao int32
	var ds, f5, bk, dt, f6, du, f7, f8, bl, L, f9, ga, dv, dw, dx, dy int32
	var dz, gb, d, gc, gd, bm, ge, dA, gf, dB, gg, gh, gi, gj, gk, ap int32
	var gl, dC, dD, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, aM, bn, dE, gD, dF, dG, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, aN, gR, gS, gT, gU, gV, dH, gW, bo, dI int32
	var dJ, dK, gX, dL, gY, gZ, g0, g1, g2, g3, g4, dM, g5, g6, g7, l int32
	var i, n, o, p, aq, g8, g9, bp, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, bq, br, aO, bs int32
	var bt int32
	var ar, dN, dO, dP, dQ, dR, hu, hv, dS, hw, dT, hx, D, bu, hy, dU int64
	var dV, hz, dW, hA, E, bv, hB, dX, hC, j, hD, hE, hF, hG int64
	var bw, bx, by, bz float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ep, eM, eO, fg, fi, ft, fE, fM, gw, gy, gF, gL, gN, gY, he, hg
	_, _ = ho, hq
	t = 0
	dY = m.G0
	as = dY - 80
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	bB = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = t
	aP = l0 + 24
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dZ != 0 {
		goto G
	}
H:
	aQ = at + 8
	*(*int32)(unsafe.Add(a, uint32(ad)+160)) = aQ
	if 0 < l3 {
		goto I
	}
	b = l0
	bc = l1
	g = as
	q = ad
	w = at
	A = t
	U = t
	c9 = aP
	da = aQ
	x = bA
	y = bB
	db = t
	dc = t
J:
	dd = bc & 128
	aK = int32(uint32(dd) >> 7)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	if A != 0 {
		goto K
	}
	e = db
L:
	if A != 0 {
		goto M
	}
	k = dc
N:
	if dd != 0 {
		goto O
	}
	dV = 9223372036854775807
	if e == 0 {
		E = dV
		goto d
	}
	fx = Fn20040(m, e)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx != 1 {
		E = dV
		goto d
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if bf&36 != 0 {
		goto P
	}
	if bf&8 != 0 {
		goto Q
	}
	dW = 0
	if bf&18 == 0 {
		E = dW
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fz == 0 {
		E = dW
		goto d
	}
	fA = m.G0
	df = 16
	al = fA - df
	m.G0 = al
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	fE = Fn20042(m, fB, al+8, fC, fD)
	a = m.M
	hA = *(*int64)(unsafe.Add(a, uint32(al)+8))
	m.G0 = al + df
	E = hA
d:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	bv = int64(-9223372036854775807 - 1)
	C = 32
	if k == 0 {
		h = C
		j = bv
		goto b
	}
	fF = Fn20040(m, k)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 1 {
		h = C
		j = bv
		goto b
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if bg&36 != 0 {
		goto R
	}
	if bg&8 != 0 {
		goto S
	}
	dX = 0
	if bg&18 == 0 {
		h = C
		j = dX
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fH == 0 {
		h = C
		j = dX
		goto b
	}
	dg = C
T:
	fI = m.G0
	dh = 16
	am = fI - dh
	m.G0 = am
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	fM = Fn20042(m, fJ, am+8, fK, fL)
	a = m.M
	hC = *(*int64)(unsafe.Add(a, uint32(am)+8))
	m.G0 = am + dh
	h = dg
	j = hC
b:
	*(*int64)(unsafe.Add(a, uint32(b+h))) = j
	fN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	di = Fn20994(m, fN)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if di != 0 {
		l = di
		i = g
		n = q
		o = x
		p = y
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if an != 0 {
		goto U
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fS != 0 {
		goto V
	}
	gT = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if gT == 0 {
		goto W
	}
	if A != 0 {
		goto X
	}
	dH = 5
Y:
	*(*int32)(unsafe.Add(a, uint32(c9))) = dH
	if A == 0 {
		goto Z
	}
	bo = 2
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dJ = b + 48
	dK = Fn20998(m, dI, bo, dJ, da)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if dK != 0 {
		l = dK
		i = g
		n = q
		o = x
		p = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dI+bo<<2)+32)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if A != 0 {
		goto ab
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn20028(m, dL, 1, hF)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn20028(m, g1, 2, hG)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
ac:
	g3 = Fn20999(m, b)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	l = g3
	i = g
	n = q
	o = x
	p = y
c:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aq == 0 {
		bq = l
		br = i
		aO = n
		bs = o
		bt = p
		goto p
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	Fn21000(m, g8)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bp != 0 {
		goto ad
	}
ae:
	hk = *(*int32)(unsafe.Add(a, _consts[55]))
	if hk != 0 {
		goto af
	}
ag:
	hs = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[hs].(func(*base.Module, int32))(m, aq)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bq = l
	br = i
	aO = n
	bs = o
	bt = p
p:
	*(*int32)(unsafe.Add(a, uint32(aO)+156)) = bs
	*(*int32)(unsafe.Add(a, uint32(aO)+160)) = bt
	m.G0 = br + 80
	return bq
G:
	Fn20988(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 == 0 {
		base.MemoryFill(m, aP, int32(0), int32(96))
		goto H
	}
a:
	return 0
I:
	au = l0
	d1 = l1
	ae = l2
	d2 = l3
	V = l4
	c = as
	f = ad
	bC = at
	aR = t
	W = t
	F = t
	X = t
	bD = aP
	aS = aQ
	bE = l0 + 52
	G = bA
	H = bB
	Y = t
	Z = t
ah:
	I = aR + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aR))))
	switch af - 60 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	case 11, 16:
		goto ak
	case 17:
		goto al
	case 54:
		goto am
	}
	eW = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = W
	R = X
	S = Y
	T = eW
f:
	c8 = F + 1
	if c8 != d2 {
		aR = ac
		W = Q
		F = c8
		X = R
		Y = S
		Z = T
		goto ah
	}
	b = au
	bc = d1
	g = c
	q = f
	w = bC
	A = Q
	U = R
	c9 = bD
	da = aS
	x = G
	y = H
	db = S
	dc = T
	goto J
q:
	cK = *(*int32)(unsafe.Add(a, uint32(bF)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+17)))
	if eZ&8 == 0 {
		goto r
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+19)))
	if e0 != 73 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 1
r:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+I))))
	cL = 0
	cM = e1
	bb = I
an:
	cN = 1
	cO = bb + cN
	cP = 10
	cQ = 48
	cR = base.I32_extend8_s(cM) + cL*cP - cQ
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ae+bb+cN))))
	if uint32((cS-cQ)&255) < uint32(cP) {
		cL = cR
		cM = cS
		bb = cO
		goto an
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cT == 42 {
		goto ao
	}
	c7 = Fn20991(m, f, 0, cR, aa, c+68, aS)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if c7 != 0 {
		P = c7
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fa = Fn20992(m, bE, e9)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	P = fa
g:
	if bG != 0 {
		goto ap
	}
aq:
	if cT == 42 {
		l = P
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	if P != 0 {
		l = P
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	ac = cO
	Q = W
	R = X
	S = Y
	T = Z
	goto f
k:
	if aJ != 0 {
		goto ar
	}
	cJ = 9355702
as:
	aa = cJ
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	eX = Fn20993(m, c+76, 8558088, c+48)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cI != 0 {
		l = cI
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = cG
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = cH
	aJ = eX
	goto k
t:
	ba = 0
	cD = cC
	cE = ba
	cF = 20
	cG = ba
	cH = ba
	goto s
u:
	aa = 9355702
	goto q
ai:
	eV = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = W
	R = X
	S = eV
	T = Z
	goto f
aj:
	eU = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = eU
	R = X
	S = Y
	T = Z
	goto f
ak:
	aT = 0
	ag = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	if ag == aT {
		u = aT
		goto l
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+16)))
	bN = 514
	if bM&bN != bN {
		goto v
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+18)))
	if eh != 1 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	u = ei
l:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ae+I))))
	bO = el
	aU = I
	bP = aT
at:
	bQ = 1
	bR = aU + bQ
	bS = 10
	bT = 48
	aV = base.I32_extend8_s(bO) + bP*bS - bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aU+bQ))))
	if uint32((bU-bT)&255) < uint32(bS) {
		bO = bU
		aU = bR
		bP = aV
		goto at
	}
	if u != 0 {
		goto au
	}
av:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cA = Fn20992(m, bE, eS)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cB
	if cA == cB {
		ac = bR
		Q = W
		R = X
		S = Y
		T = Z
		goto f
	}
	bq = cA
	br = c
	aO = f
	bs = G
	bt = H
	goto p
al:
	bF = V + F<<2
	r = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = Fn20990(m, f, r)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if bG != 0 {
		goto aw
	}
	if r == 0 {
		goto u
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	bL = 514
	if bK&bL != bL {
		goto w
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	if ed != 1 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = ee
	goto k
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = W
	R = d3
	S = Y
	T = Z
	goto f
aw:
	av = Fn19983(m, r)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if aw&2 == 0 {
		goto x
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	if d6 != 1 {
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	N = d7
h:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if eb == 0 {
		ay = 16
		goto y
	}
	if N == 17 {
		cC = 0
		goto t
	}
	ax = 17
ax:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ax+av))))
	if ec == 0 {
		ay = ax
		goto y
	}
	bI = ax + 1
	if N != bI {
		ax = bI
		goto ax
	}
	cC = 0
	goto t
x:
	if aw&16 != 0 {
		goto ay
	}
	if aw&1 != 0 {
		N = 0
		goto h
	}
	d9 = Fn19987(m, r, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	N = d9
	goto h
ay:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aw&1024 == 0 {
		N = bH
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	N = d8 + bH
	goto h
y:
	bJ = 16
	cD = ay + av + 1
	cE = N + (ay ^ -1)
	cF = 0
	cG = ay - bJ
	cH = av + bJ
	goto s
w:
	if bK&1 != 0 {
		goto u
	}
	ef = Fn19870(m, r, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aJ = ef
	goto k
v:
	if bM&1 != 0 {
		u = 0
		goto l
	}
	ej = Fn19870(m, ag, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	u = ej
	goto l
au:
	bV = Fn27955(m, u)
	a = m.M
	bW = 7
	em = Fn19861(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		l = bW
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	ar = base.I64_extend_i32_u(bV)
	s = Fn19863(m, ar<<2|1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if s == 0 {
		l = bW
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	ep = base.B2i32(af == 71)
	if af == 71 {
		goto az
	}
	bX = 95
aA:
	if af == 71 {
		goto aB
	}
	bY = 37
aC:
	bZ = 0
	if af == 71 {
		goto aD
	}
	aW = bZ
aE:
	b0 = 0
	dN = 0
	z = b0
	J = bZ
	K = b0
aF:
	if dN == ar {
		goto i
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(z+u))))
	if aW == aX {
		goto i
	}
	if aX == bX {
		goto i
	}
	if aX == bY {
		goto i
	}
	a8 = z + 1
	cu = J
	aI = K
aG:
	dR = base.I64_extend_i32_s(a8)
	if dR <= ar {
		dN = dR
		z = a8
		J = cu
		K = aI
		goto aF
	}
	if 0 < aI {
		goto aH
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cz
	a9 = cz
aI:
	eI = *(*int32)(unsafe.Add(a, _consts[55]))
	if eI != 0 {
		goto aJ
	}
aK:
	eQ = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[eQ].(func(*base.Module, int32))(m, s)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if a9 != 0 {
		l = a9
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	goto av
az:
	bX = 42
	goto aA
aB:
	bY = 63
	goto aC
aD:
	aW = 91
	goto aE
i:
	az = z - J
	if az <= 0 {
		a6 = K
		goto z
	}
	b1 = J + u
	b2 = 3
	b3 = az & b2
	aA = 0
	b4 = z + (J ^ -1)
	if uint32(b2) <= uint32(b4) {
		goto aL
	}
	b6 = aA
	b7 = aA
aM:
	b8 = b6
	a1 = u + (b7 + J)
	b9 = b3
aN:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	ca = b8 + base.B2i32(-65 < eu)
	cb = 1
	cc = b9 - cb
	if cc != 0 {
		b8 = ca
		a1 = a1 + cb
		b9 = cc
		goto aN
	}
	cd = ca
aO:
	if uint32(cd) < 3 {
		a6 = K
		goto z
	}
	ev = 34
	*(*uint8)(unsafe.Add(a, uint32(s+K))) = uint8(ev)
	ce = 1
	cf = K + ce
	if az&ce != 0 {
		goto aP
	}
	a2 = cf
	a3 = J
aQ:
	if b4 != 0 {
		goto aR
	}
	a5 = a2
aS:
	ez = 8226
	*(*uint16)(unsafe.Add(a, uint32(a5+s))) = uint16(ez)
	a6 = a5 + 2
z:
	cr = z + u
	eA = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	if aW != eA {
		aH = z
		goto m
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cr+1))))
	if eB == 94 {
		goto aT
	}
	cs = 2
aU:
	a7 = cs + z
	dO = base.I64_extend_i32_s(a7)
	if ar <= dO {
		aH = a7
		goto m
	}
	dP = dO
	aG = a7
aV:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aG+u))))
	if eC == 93 {
		aH = aG
		goto m
	}
	dQ = dP + 1
	if dQ < ar {
		dP = dQ
		aG = aG + 1
		goto aV
	}
	aH = bV
m:
	ct = aH + 1
	a8 = ct
	cu = ct
	aI = a6
	goto aG
aL:
	b5 = aA
	aY = aA
aW:
	aB = aY + b1
	eq = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	aC = -65
	er = int32(*(*int8)(unsafe.Add(a, uint32(aB+1))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(aB+2))))
	et = int32(*(*int8)(unsafe.Add(a, uint32(aB+3))))
	aZ = b5 + base.B2i32(aC < eq) + base.B2i32(aC < er) + base.B2i32(aC < es) + base.B2i32(aC < et)
	a0 = aY + 4
	if az&2147483644 != a0 {
		b5 = aZ
		aY = a0
		goto aW
	}
	if b3 == 0 {
		cd = aZ
		goto aO
	}
	b6 = aZ
	b7 = a0
	goto aM
aP:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(cf+s))) = uint8(cg)
	ch = K + 2
	if cg == 34 {
		goto aX
	}
	ci = ch
aY:
	a2 = ci
	a3 = J + 1
	goto aQ
aX:
	ew = 34
	*(*uint8)(unsafe.Add(a, uint32(ch+s))) = uint8(ew)
	ci = K + 3
	goto aY
aR:
	aD = a2
	aE = a3 + u
	cj = z - a3
aZ:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD+s))) = uint8(ck)
	cl = aD + 1
	if ck == 34 {
		goto a0
	}
	aF = cl
a1:
	cm = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cm))))
	*(*uint8)(unsafe.Add(a, uint32(aF+s))) = uint8(cn)
	co = aF + cm
	if cn == 34 {
		goto a2
	}
	a4 = co
a3:
	cp = 2
	cq = cj - cp
	if cq != 0 {
		aD = a4
		aE = aE + cp
		cj = cq
		goto aZ
	}
	a5 = a4
	goto aS
a0:
	ex = 34
	*(*uint8)(unsafe.Add(a, uint32(cl+s))) = uint8(ex)
	aF = aD + 2
	goto a1
a2:
	ey = 34
	*(*uint8)(unsafe.Add(a, uint32(co+s))) = uint8(ey)
	a4 = aF + 2
	goto a3
aT:
	cs = 3
	goto aU
aH:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+68))
	switch cv {
	case 0:
		cx = cv
		cy = aV
		goto a4
	case 1:
		goto a5
	default:
		cw = aV
	}
a6:
	cx = 1
	cy = cw
a4:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aI))) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(f)+160))
	eG = Fn20991(m, f, cx, cy, s, c+68, eF)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	a9 = eG
	goto aI
a5:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cw = eD
	goto a6
aJ:
	eJ = *(*int32)(unsafe.Add(a, _consts[57]))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = 25702016
	eN = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = eN - eK
	eO = 25702052
	eP = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = eP - 1
	goto aK
ar:
	cJ = aJ
	goto as
ao:
	O = aa
a7:
	ab = O + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cU == 32 {
		O = ab
		goto a7
	}
	cV = cU
	ah = 1
a8:
	cW = 32
	if (cV|cW)&255 != cW {
		goto a9
	}
	cX = 3
	*(*int32)(unsafe.Add(a, uint32(bD))) = cX
	switch ah - cX {
	case 0:
		goto ba
	default:
	case 3:
		goto bb
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah - 1
	e6 = Fn19881(m, 8557855, c+32)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6
	P = 1
	goto g
a9:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+ah))))
	cV = e2
	ah = ah + 1
	goto a8
ba:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c3&223 != 73 {
		goto bc
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if c4&223 == 68 {
		goto bd
	}
	c5 = c4
	c6 = 100
be:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[60]))))
	if c6 != e5 {
		goto A
	}
bd:
	hv = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+64)) = hv
	P = 0
	goto g
bb:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cY&223 != 82 {
		ai = cY
		aj = 114
		goto j
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if cZ&223 != 69 {
		ai = cZ
		aj = 101
		goto j
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	if c0&223 != 65 {
		ai = c0
		aj = 97
		goto j
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(O+4))))
	if c1&223 != 68 {
		ai = c1
		aj = 100
		goto j
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+5))))
	if c2&223 == 83 {
		goto bf
	}
	ai = c2
	aj = 115
j:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[60]))))
	if aj != e3 {
		goto A
	}
bf:
	e4 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	hu = int64(*(*int32)(unsafe.Add(a, uint32(e4)+80)))
	*(*int64)(unsafe.Add(a, uint32(au)+64)) = hu
	P = 0
	goto g
bc:
	c5 = c3
	c6 = 105
	goto be
ap:
	fc = *(*int32)(unsafe.Add(a, _consts[55]))
	if fc != 0 {
		goto bg
	}
bh:
	fk = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[fk].(func(*base.Module, int32))(m, aa)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = 0
	goto aq
bg:
	fd = *(*int32)(unsafe.Add(a, _consts[57]))
	fe = m.T0[fd].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = 25702016
	fh = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = fh - fe
	fi = 25702052
	fj = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = fj - 1
	goto bh
K:
	e = A
	goto L
M:
	k = A
	goto N
O:
	dS = 9223372036854775807
	if e == 0 {
		D = dS
		goto e
	}
	fm = Fn20040(m, e)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 1 {
		D = dS
		goto e
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if bd&36 != 0 {
		goto bi
	}
	if bd&8 != 0 {
		goto bj
	}
	dT = 0
	if bd&18 == 0 {
		D = dT
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fo == 0 {
		D = dT
		goto e
	}
	fp = m.G0
	de = 16
	ak = fp - de
	m.G0 = ak
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	ft = Fn20042(m, fq, ak+8, fr, fs)
	a = m.M
	hx = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	m.G0 = ak + de
	D = hx
e:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	bu = int64(-9223372036854775807 - 1)
	B = 40
	if k == 0 {
		h = B
		j = bu
		goto b
	}
	fu = Fn20040(m, k)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu != 1 {
		h = B
		j = bu
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if be&36 != 0 {
		goto bk
	}
	if be&8 != 0 {
		goto bl
	}
	dU = 0
	if be&18 == 0 {
		h = B
		j = dU
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 0 {
		dg = B
		goto T
	}
	h = B
	j = dU
	goto b
bi:
	hw = *(*int64)(unsafe.Add(a, uint32(e)))
	D = hw
	goto e
bj:
	bw = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bw, float64(-9.223372036854775e+18)) != 0 {
		D = int64(-9223372036854775807 - 1)
		goto e
	}
	if base.F64_gt(bw, float64(9.223372036854775e+18)) != 0 {
		D = 9223372036854775807
		goto e
	}
	D = base.I64_trunc_sat_f64_s(bw)
	goto e
bk:
	hy = *(*int64)(unsafe.Add(a, uint32(k)))
	h = B
	j = hy
	goto b
bl:
	bx = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(bx, float64(-9.223372036854775e+18)) != 0 {
		h = B
		j = bu
		goto b
	}
	if base.F64_gt(bx, float64(9.223372036854775e+18)) == 0 {
		h = B
		j = base.I64_trunc_sat_f64_s(bx)
		goto b
	}
	h = B
	j = 9223372036854775807
	goto b
P:
	hz = *(*int64)(unsafe.Add(a, uint32(e)))
	E = hz
	goto d
Q:
	by = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(by, float64(-9.223372036854775e+18)) != 0 {
		E = int64(-9223372036854775807 - 1)
		goto d
	}
	if base.F64_gt(by, float64(9.223372036854775e+18)) != 0 {
		E = 9223372036854775807
		goto d
	}
	E = base.I64_trunc_sat_f64_s(by)
	goto d
R:
	hB = *(*int64)(unsafe.Add(a, uint32(k)))
	h = C
	j = hB
	goto b
S:
	bz = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(bz, float64(-9.223372036854775e+18)) != 0 {
		h = C
		j = bv
		goto b
	}
	if base.F64_gt(bz, float64(9.223372036854775e+18)) == 0 {
		h = C
		j = base.I64_trunc_sat_f64_s(bz)
		goto b
	}
	h = C
	j = 9223372036854775807
	goto b
U:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if dj != 0 {
		goto bm
	}
	dk = 40
bn:
	hD = *(*int64)(unsafe.Add(a, uint32(an+dk)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	fP = *(*int32)(unsafe.Add(a, uint32(an)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	if dj != 0 {
		goto bo
	}
	dl = 32
bp:
	hE = *(*int64)(unsafe.Add(a, uint32(an+dl)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hE
	fQ = Fn20995(m, w, b, aK)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	l = fQ
	i = g
	n = q
	o = x
	p = y
	goto c
bm:
	dk = 32
	goto bn
bo:
	dl = 40
	goto bp
B:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dM
	g5 = Fn19881(m, 8572199, g+16)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g7)+8)) = g5
	l = 1
	i = g
	n = q
	o = x
	p = y
	goto c
V:
	if U != 0 {
		goto bq
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if dp != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9175746
C:
	if bc&32 != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	gR = Fn20995(m, w, b, aK)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	l = gR
	i = g
	n = q
	o = x
	p = y
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f2 | 16
	goto C
bt:
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	dq = f0
	dr = f1
	goto D
bq:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(U)+16)))
	dm = 514
	if bh&dm != dm {
		goto E
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+18)))
	if fT != 1 {
		goto E
	}
	fU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aL = fU
bu:
	if aL != 0 {
		goto bv
	}
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(U)+16)))
	dn = fX
bw:
	bi = 0
	if int64(1)<<(uint(base.I64_extend_i32_u(dn))%64)&-6148914691236517206 == 0 {
		dq = bi
		dr = bi
		goto D
	}
	dM = bi
	goto B
bv:
	do = Fn20996(m, aL, g+76, g+72)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	switch do {
	case 0:
		goto bt
	case 1:
		dM = aL
		goto B
	default:
		l = do
		i = g
		n = q
		o = x
		p = y
		goto c
	}
E:
	if bh&1 != 0 {
		dn = bh
		goto bw
	}
	fV = Fn19870(m, U, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	aL = fV
	goto bu
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fZ
	goto C
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	f3 = m.G0
	v = f3 - 32
	m.G0 = v
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ds != 0 {
		goto bx
	}
	bk = 0
by:
	dt = 2
	f6 = base.I32_div_s(bk+dt, dt)
	du = 7
	f7 = Fn19861(m)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 != 0 {
		aN = du
		goto n
	}
	bl = f6<<3 + 20
	L = Fn19863(m, base.I64_extend_i32_u(bl))
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if L == 0 {
		aN = du
		goto n
	}
	if bl != 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bk
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if aK != 0 {
		goto bB
	}
	dw = 9125961
bC:
	*(*int32)(unsafe.Add(a, uint32(v+24))) = dw
	if bj != 0 {
		goto bD
	}
	dx = 9355702
bE:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = dx
	if bj != 0 {
		goto bF
	}
	dy = 9355702
bG:
	*(*int32)(unsafe.Add(a, uint32(v+16))) = dy
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(v))) = ga
	dz = 0
	gb = m.G0
	d = gb - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	gc = Fn19861(m)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		goto bH
	}
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 48
	Fn19866(m, d+24, 8579697, v)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dA == 0 {
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(dA+gf))) = uint8(dB)
	gg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if gg == dB {
		goto o
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	if gh&4 != 0 {
		goto o
	}
	gi = Fn19879(m, d+24)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ap = gi
bI:
	if ap == 0 {
		goto bJ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ao)))
	dC = 0
	dD = Fn19904(m, gl, ap, -1, 129, dC, d+20, dC)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if dD != 0 {
		goto bK
	}
bL:
	gs = *(*int32)(unsafe.Add(a, _consts[55]))
	if gs != 0 {
		goto bM
	}
bN:
	gA = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[gA].(func(*base.Module, int32))(m, ap)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = dD
	bn = gC
F:
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	m.G0 = d + 128
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if aM == 0 {
		goto bO
	}
	dG = aM
bP:
	gE = *(*int32)(unsafe.Add(a, uint32(L)))
	gF = Fn19911(m, gE)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, _consts[55]))
	if gH != 0 {
		goto bQ
	}
bR:
	gP = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[gP].(func(*base.Module, int32))(m, L)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = dG
n:
	m.G0 = v + 32
	l = aN
	i = g
	n = q
	o = x
	p = y
	goto c
bx:
	f5 = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	bk = f5
	goto by
bz:
	base.MemoryFill(m, L, int32(0), bl)
	goto bA
bB:
	dw = 9125883
	goto bC
bD:
	dx = bj
	goto bE
bF:
	dy = 9298037
	goto bG
bH:
	aM = 7
	bn = dz
	goto F
o:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = gk
	goto bI
bJ:
	aM = 7
	bn = 0
	goto F
bK:
	gn = *(*int32)(unsafe.Add(a, uint32(ao)))
	gp = Fn19928(m, gn)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gp
	Fn21031(m, ao, 8580213, d)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto bL
bM:
	gt = *(*int32)(unsafe.Add(a, _consts[57]))
	gu = m.T0[gt].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = 25702016
	gx = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = gx - gu
	gy = 25702052
	gz = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = gz - 1
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = b
	dE = Fn21002(m, b)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = dF
	if dE == dF {
		aN = 0
		goto n
	}
	dG = dE
	goto bP
bQ:
	gI = *(*int32)(unsafe.Add(a, _consts[57]))
	gJ = m.T0[gI].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = 25702016
	gM = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = gM - gJ
	gN = 25702052
	gO = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = gO - 1
	goto bR
W:
	gU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = gU
	Fn20997(m, w, 8759241, g)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	l = 1
	i = g
	n = q
	o = x
	p = y
	goto c
X:
	dH = 6
	goto Y
Z:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = base.B2i32(gW != 0)
	goto aa
ab:
	gY = Fn20031(m, dL, 1, A)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto ac
ad:
	ha = *(*int32)(unsafe.Add(a, _consts[55]))
	if ha != 0 {
		goto bS
	}
bT:
	hi = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[hi].(func(*base.Module, int32))(m, bp)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto ae
bS:
	hb = *(*int32)(unsafe.Add(a, _consts[57]))
	hc = m.T0[hb].(func(*base.Module, int32) int32)(m, bp)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = 25702016
	hf = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = hf - hc
	hg = 25702052
	hh = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = hh - 1
	goto bT
af:
	hl = *(*int32)(unsafe.Add(a, _consts[57]))
	hm = m.T0[hl].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = 25702016
	hp = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = hp - hm
	hq = 25702052
	hr = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = hr - 1
	goto ag
}
func Fn22552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c0, c, bu, c1, c2, c3, bv, b, bw, c4, c5, c6, bx, c7, c8, by int32
	var c9, d, r, s, ac, aF, bz, da, db, t, ad, aG, bA, dc, dd, u int32
	var ae, aH, bB, de, df, v, af, aI, bC, dg, dh, w, ag, aJ, bD, di int32
	var dj, x, ah, aK, bE, dk, dl, y, ai, aL, bF, dm, dn, z, aj, aM int32
	var bG, do, dp, A, ak, aN, bH, dq, dr, B, al, aO, bI, ds, dt, C int32
	var am, aP, bJ, du, dv, D, an, aQ, bK, dw, dx, E, ao, aR, bL, dy int32
	var dz, F, ap, aS, bM, dA, dB, G, aq, aT, bN, dC, dD, aU, dE, aV int32
	var aW, ar, aX, H, aY, aZ, a0, bO, bP, bQ, bR, a1, bS, a2, bT, dF int32
	var dG, bU, k, dH, dI, bV, dJ, I, bW, dK, bX, dL, dM, bY, dN, J int32
	var bZ, dO, b0, dP, dQ, b1, dR, K, b2, dS, b3, dT, dU, b4, dV, L int32
	var b5, dW, b6, dX, dY, b7, dZ, N, b8, d0, b9, d1, d2, ca, d3, O int32
	var cb, d4, cc, d5, d6, cd, d7, P, ce, d8, cf, d9, ea, cg, eb, Q int32
	var ch, ec, ci, ed, ee, cj, ef, R, ck, eg, cl, eh, ei, cm, ej, S int32
	var cn, ek, co, el, em, cp, en, T, cq, eo, cr, ep, eq, cs, er, U int32
	var ct, es, cu, et, eu, cv, ev, V, cw, ew, cx, ex, ey, cy, ez, W int32
	var cz, eA, cA, eB, eC, cB, eD, a3, cC, eE, cD, cE, eF, eG, eH, cF int32
	var q, a4, as, cG, l, eI, at, a5, au, eJ, a6, av, eK, aw, eL, eM int32
	var eN, cH, cI, cJ, eO, a7, eP, ax, a8, ay, eQ, a9, az, eR, aA, eS int32
	var eT, eU, cK, cL, cM, eV, X, eW, ba, bb, eX, e, f, eY, g, cN int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, bc int32
	var fu, Y, fv, bd, be, fw, h, i, fx, j, cO, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, bf, fN, Z, fO, bg, bh int32
	var fP, n, o, fQ, p, cP, fR, fS, fT, fU, fV, fW, fX, bi, fY, aa int32
	var fZ, bj, bk, f0, bl, aB, aC, f1, aD, f2, f3, f4, bm, f5, ab, f6 int32
	var bn, bo, f7, cQ, cR, f8, cS, cT, f9, bp, ga, bq, gb, br, bs, gc int32
	var gd, cU, ge, bt, cV, gf, gg, gh, cW, cX, gi, gj, cY, cZ int32
	var aE int64
	c0 = m.G0
	c = c0 - 1312
	m.G0 = c
	if 4 <= uint32(l2) {
		goto s
	}
t:
	if l1 != 0 {
		goto u
	}
	bv = 196
v:
	b = *(*int32)(unsafe.Add(a, uint32(l0+bv+l2<<2)))
	if b == 0 {
		goto w
	}
x:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx == 0 {
		goto y
	}
	d = bx
z:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if r == 0 {
		goto A
	}
	if r == 0 {
		s = r
		goto b
	}
	base.MemoryFill(m, c+1040, int32(1), r)
	s = r
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aF = s + ac
	if 257 <= uint32(aF) {
		goto B
	}
C:
	if ac == 0 {
		goto D
	}
	if ac == 0 {
		t = aF
		goto c
	}
	base.MemoryFill(m, c+1040+s, int32(2), ac)
	t = aF
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aG = t + ad
	if 257 <= aG {
		goto E
	}
F:
	if ad == 0 {
		goto G
	}
	if ad == 0 {
		u = aG
		goto d
	}
	base.MemoryFill(m, c+1040+t, int32(3), ad)
	u = aG
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aH = u + ae
	if 257 <= aH {
		goto H
	}
I:
	if ae == 0 {
		goto J
	}
	if ae == 0 {
		v = aH
		goto e
	}
	base.MemoryFill(m, c+1040+u, int32(4), ae)
	v = aH
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aI = v + af
	if 257 <= aI {
		goto K
	}
L:
	if af == 0 {
		goto M
	}
	if af == 0 {
		w = aI
		goto f
	}
	base.MemoryFill(m, c+1040+v, int32(5), af)
	w = aI
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aJ = w + ag
	if 257 <= aJ {
		goto N
	}
O:
	if ag == 0 {
		goto P
	}
	if ag == 0 {
		x = aJ
		goto g
	}
	base.MemoryFill(m, c+1040+w, int32(6), ag)
	x = aJ
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aK = x + ah
	if 257 <= aK {
		goto Q
	}
R:
	if ah == 0 {
		goto S
	}
	if ah == 0 {
		y = aK
		goto h
	}
	base.MemoryFill(m, c+1040+x, int32(7), ah)
	y = aK
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aL = y + ai
	if 257 <= aL {
		goto T
	}
U:
	if ai == 0 {
		goto V
	}
	if ai == 0 {
		z = aL
		goto i
	}
	base.MemoryFill(m, c+1040+y, int32(8), ai)
	z = aL
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aM = z + aj
	if 257 <= aM {
		goto W
	}
X:
	if aj == 0 {
		goto Y
	}
	if aj == 0 {
		A = aM
		goto j
	}
	base.MemoryFill(m, c+1040+z, int32(9), aj)
	A = aM
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aN = A + ak
	if 257 <= aN {
		goto Z
	}
aa:
	if ak == 0 {
		goto ab
	}
	if ak == 0 {
		B = aN
		goto k
	}
	base.MemoryFill(m, c+1040+A, int32(10), ak)
	B = aN
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aO = B + al
	if 257 <= aO {
		goto ac
	}
ad:
	if al == 0 {
		goto ae
	}
	if al == 0 {
		C = aO
		goto l
	}
	base.MemoryFill(m, c+1040+B, int32(11), al)
	C = aO
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aP = C + am
	if 257 <= aP {
		goto af
	}
ag:
	if am == 0 {
		goto ah
	}
	if am == 0 {
		D = aP
		goto m
	}
	base.MemoryFill(m, c+1040+C, int32(12), am)
	D = aP
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aQ = D + an
	if 257 <= aQ {
		goto ai
	}
aj:
	if an == 0 {
		goto ak
	}
	if an == 0 {
		E = aQ
		goto n
	}
	base.MemoryFill(m, c+1040+D, int32(13), an)
	E = aQ
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	aR = E + ao
	if 257 <= aR {
		goto al
	}
am:
	if ao == 0 {
		goto an
	}
	if ao == 0 {
		F = aR
		goto o
	}
	base.MemoryFill(m, c+1040+E, int32(14), ao)
	F = aR
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aS = F + ap
	if 257 <= aS {
		goto ao
	}
ap:
	if ap == 0 {
		goto aq
	}
	if ap == 0 {
		G = aS
		goto p
	}
	base.MemoryFill(m, c+1040+F, int32(15), ap)
	G = aS
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aT = G + aq
	if 257 <= aT {
		goto ar
	}
as:
	if aq != 0 {
		goto at
	}
	aU = G
au:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1040+aU))) = uint8(dE)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1040)))
	if aV != 0 {
		goto av
	}
aw:
	k = -1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dH == 0 {
		goto ax
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0 - dI
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(c+bV<<2-4)))
	I = bV
	bW = dJ
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bW
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if dK != 0 {
		goto az
	}
	J = I
	bZ = k
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bZ
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if dO != 0 {
		goto aB
	}
	K = J
	b2 = -1
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dS != 0 {
		goto aD
	}
	L = K
	b5 = k
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b5
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if dW != 0 {
		goto aF
	}
	N = L
	b8 = -1
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b8
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if d0 != 0 {
		goto aH
	}
	O = N
	cb = k
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cb
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if d4 != 0 {
		goto aJ
	}
	P = O
	ce = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ce
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d8 != 0 {
		goto aL
	}
	Q = P
	ch = k
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ch
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ec != 0 {
		goto aN
	}
	R = Q
	ck = -1
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ck
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if eg != 0 {
		goto aP
	}
	S = R
	cn = k
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cn
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if ek != 0 {
		goto aR
	}
	T = S
	cq = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cq
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if eo != 0 {
		goto aT
	}
	U = T
	ct = k
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ct
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if es != 0 {
		goto aV
	}
	V = U
	cw = -1
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cw
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if ew != 0 {
		goto aX
	}
	W = V
	cz = k
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cz
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if eA != 0 {
		goto aZ
	}
	a3 = W
	cC = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cC
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eE != 0 {
		goto a1
	}
	cF = k
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cF
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1048575
	q = d + 148
	a4 = -1024
a3:
	as = a4 + d
	aE = 9895604652288
	*(*int64)(unsafe.Add(a, uint32(as+1196))) = aE
	*(*int64)(unsafe.Add(a, uint32(as+1188))) = aE
	*(*int64)(unsafe.Add(a, uint32(as+1180))) = aE
	*(*int64)(unsafe.Add(a, uint32(as+1172))) = aE
	cG = a4 + 32
	if cG != 0 {
		a4 = cG
		goto a3
	}
	l = b + 17
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if eI == 0 {
		goto a4
	}
	at = 0
	a5 = 1
a5:
	au = at + l
	eJ = *(*int32)(unsafe.Add(a, uint32(c+at<<2)))
	a6 = 0
a6:
	av = a6 + (d + eJ<<9)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	aw = 256
	*(*int32)(unsafe.Add(a, uint32(av+148))) = eK | aw
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(av+152))) = eL | aw
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(av+156))) = eM | aw
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(av+160))) = eN | aw
	cH = a6 + 16
	if cH != 512 {
		a6 = cH
		goto a6
	}
	cI = 1
	cJ = at + cI
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(a5) < uint32(eO) {
		at = cJ
		a5 = a5 + cI
		goto a5
	}
	a7 = cJ
a7:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if eP != 0 {
		goto a8
	}
	X = a7
a9:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if eW != 0 {
		goto ba
	}
	Y = X
bb:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if fv != 0 {
		goto bc
	}
	Z = Y
bd:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if fO != 0 {
		goto be
	}
	aa = Z
bf:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if fZ != 0 {
		goto bg
	}
	ab = aa
bh:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if f6 != 0 {
		goto bi
	}
	bq = ab
bj:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if gb != 0 {
		goto bk
	}
bl:
	if l1 == 0 {
		goto q
	}
	if aU <= 0 {
		goto q
	}
	bt = l
	cV = aT
bm:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if gh != 0 {
		goto bn
	}
	cW = 15
bo:
	if uint32(cW) < uint32(gf) {
		goto bp
	}
r:
	cY = 1
	cZ = cV - cY
	if cZ != 0 {
		bt = bt + cY
		cV = cZ
		goto bm
	}
q:
	m.G0 = c + 1312
	return
s:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = 50
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.T0[c2].(func(*base.Module, int32))(m, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		goto t
	}
a:
	return
u:
	bv = 180
	goto v
w:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(bw)+20)) = 50
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.T0[c5].(func(*base.Module, int32))(m, l0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto x
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	by = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1172)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = by
	d = by
	goto z
A:
	s = 0
	goto b
B:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = 8
	da = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.T0[da].(func(*base.Module, int32))(m, l0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto C
D:
	t = s
	goto c
E:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = 8
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.T0[dc].(func(*base.Module, int32))(m, l0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto F
G:
	u = t
	goto d
H:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = 8
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.T0[de].(func(*base.Module, int32))(m, l0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto I
J:
	v = u
	goto e
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = 8
	dg = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.T0[dg].(func(*base.Module, int32))(m, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto L
M:
	w = v
	goto f
N:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = 8
	di = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.T0[di].(func(*base.Module, int32))(m, l0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto O
P:
	x = w
	goto g
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = 8
	dk = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.T0[dk].(func(*base.Module, int32))(m, l0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto R
S:
	y = x
	goto h
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = 8
	dm = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.T0[dm].(func(*base.Module, int32))(m, l0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto U
V:
	z = y
	goto i
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = 8
	do = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.T0[do].(func(*base.Module, int32))(m, l0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto X
Y:
	A = z
	goto j
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = 8
	dq = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.T0[dq].(func(*base.Module, int32))(m, l0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aa
ab:
	B = A
	goto k
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = 8
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.T0[ds].(func(*base.Module, int32))(m, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ad
ae:
	C = B
	goto l
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = 8
	du = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.T0[du].(func(*base.Module, int32))(m, l0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto ag
ah:
	D = C
	goto m
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = 8
	dw = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.T0[dw].(func(*base.Module, int32))(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aj
ak:
	E = D
	goto n
al:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = 8
	dy = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.T0[dy].(func(*base.Module, int32))(m, l0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto am
an:
	F = E
	goto o
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = 8
	dA = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.T0[dA].(func(*base.Module, int32))(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ap
aq:
	G = F
	goto p
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = 8
	dC = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.T0[dC].(func(*base.Module, int32))(m, l0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto as
at:
	if aq != 0 {
		goto bq
	}
br:
	aU = aT
	goto au
bq:
	base.MemoryFill(m, c+1040+G, int32(16), aq)
	goto br
av:
	aW = 0
	ar = 0
	aX = aV
	H = base.I32_extend8_s(aV)
bs:
	if base.I32_extend8_s(aX) == H {
		goto bt
	}
	a1 = aW
	bS = ar
	a2 = aX
bu:
	if int32(1)<<(uint(H)%32) <= a1 {
		goto bv
	}
bw:
	bU = 1
	if a2&255 != 0 {
		aW = a1 << (uint(bU) % 32)
		ar = bS
		aX = a2
		H = H + bU
		goto bs
	}
	goto aw
bt:
	aY = aW
	aZ = c + ar<<2
	a0 = ar
bx:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	bO = 1
	bP = aY + bO
	bQ = a0 + bO
	bR = int32(*(*int8)(unsafe.Add(a, uint32(a0+(c+1040|1)))))
	if H == bR {
		aY = bP
		aZ = aZ + 4
		a0 = bQ
		goto bx
	}
	a1 = bP
	bS = bQ
	a2 = bR
	goto bu
bv:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = 8
	dF = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.T0[dF].(func(*base.Module, int32))(m, l0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bw
ax:
	I = 0
	bW = -1
	goto ay
az:
	bX = 2
	dL = *(*int32)(unsafe.Add(a, uint32(c+I<<(uint(bX)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = I - dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bY = I + dM
	dN = *(*int32)(unsafe.Add(a, uint32(c+bY<<(uint(bX)%32)-4)))
	J = bY
	bZ = dN
	goto aA
aB:
	b0 = 2
	dP = *(*int32)(unsafe.Add(a, uint32(c+J<<(uint(b0)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = J - dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	b1 = J + dQ
	dR = *(*int32)(unsafe.Add(a, uint32(c+b1<<(uint(b0)%32)-4)))
	K = b1
	b2 = dR
	goto aC
aD:
	b3 = 2
	dT = *(*int32)(unsafe.Add(a, uint32(c+K<<(uint(b3)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = K - dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	b4 = K + dU
	dV = *(*int32)(unsafe.Add(a, uint32(c+b4<<(uint(b3)%32)-4)))
	L = b4
	b5 = dV
	goto aE
aF:
	b6 = 2
	dX = *(*int32)(unsafe.Add(a, uint32(c+L<<(uint(b6)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = L - dX
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b7 = L + dY
	dZ = *(*int32)(unsafe.Add(a, uint32(c+b7<<(uint(b6)%32)-4)))
	N = b7
	b8 = dZ
	goto aG
aH:
	b9 = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(c+N<<(uint(b9)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = N - d1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ca = N + d2
	d3 = *(*int32)(unsafe.Add(a, uint32(c+ca<<(uint(b9)%32)-4)))
	O = ca
	cb = d3
	goto aI
aJ:
	cc = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(c+O<<(uint(cc)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = O - d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	cd = O + d6
	d7 = *(*int32)(unsafe.Add(a, uint32(c+cd<<(uint(cc)%32)-4)))
	P = cd
	ce = d7
	goto aK
aL:
	cf = 2
	d9 = *(*int32)(unsafe.Add(a, uint32(c+P<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = P - d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cg = P + ea
	eb = *(*int32)(unsafe.Add(a, uint32(c+cg<<(uint(cf)%32)-4)))
	Q = cg
	ch = eb
	goto aM
aN:
	ci = 2
	ed = *(*int32)(unsafe.Add(a, uint32(c+Q<<(uint(ci)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = Q - ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	cj = Q + ee
	ef = *(*int32)(unsafe.Add(a, uint32(c+cj<<(uint(ci)%32)-4)))
	R = cj
	ck = ef
	goto aO
aP:
	cl = 2
	eh = *(*int32)(unsafe.Add(a, uint32(c+R<<(uint(cl)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = R - eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	cm = R + ei
	ej = *(*int32)(unsafe.Add(a, uint32(c+cm<<(uint(cl)%32)-4)))
	S = cm
	cn = ej
	goto aQ
aR:
	co = 2
	el = *(*int32)(unsafe.Add(a, uint32(c+S<<(uint(co)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = S - el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	cp = S + em
	en = *(*int32)(unsafe.Add(a, uint32(c+cp<<(uint(co)%32)-4)))
	T = cp
	cq = en
	goto aS
aT:
	cr = 2
	ep = *(*int32)(unsafe.Add(a, uint32(c+T<<(uint(cr)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = T - ep
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	cs = T + eq
	er = *(*int32)(unsafe.Add(a, uint32(c+cs<<(uint(cr)%32)-4)))
	U = cs
	ct = er
	goto aU
aV:
	cu = 2
	et = *(*int32)(unsafe.Add(a, uint32(c+U<<(uint(cu)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = U - et
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	cv = U + eu
	ev = *(*int32)(unsafe.Add(a, uint32(c+cv<<(uint(cu)%32)-4)))
	V = cv
	cw = ev
	goto aW
aX:
	cx = 2
	ex = *(*int32)(unsafe.Add(a, uint32(c+V<<(uint(cx)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = V - ex
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	cy = V + ey
	ez = *(*int32)(unsafe.Add(a, uint32(c+cy<<(uint(cx)%32)-4)))
	W = cy
	cz = ez
	goto aY
aZ:
	cA = 2
	eB = *(*int32)(unsafe.Add(a, uint32(c+W<<(uint(cA)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = W - eB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cB = W + eC
	eD = *(*int32)(unsafe.Add(a, uint32(c+cB<<(uint(cA)%32)-4)))
	a3 = cB
	cC = eD
	goto a0
a1:
	cD = 2
	cE = c + a3<<(uint(cD)%32)
	eF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = a3 - eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	eH = *(*int32)(unsafe.Add(a, uint32(cE+eG<<(uint(cD)%32)-4)))
	cF = eH
	goto a2
a4:
	a7 = 0
	goto a7
a8:
	ax = a7
	a8 = 1
by:
	ay = ax + l
	eQ = *(*int32)(unsafe.Add(a, uint32(c+ax<<2)))
	a9 = 0
bz:
	az = a9 + (d + eQ<<8)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = 512
	*(*int32)(unsafe.Add(a, uint32(az+148))) = eR | aA
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(az+152))) = eS | aA
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(az+156))) = eT | aA
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(az+160))) = eU | aA
	cK = a9 + 16
	if cK != 256 {
		a9 = cK
		goto bz
	}
	cL = 1
	cM = ax + cL
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(a8) < uint32(eV) {
		ax = cM
		a8 = a8 + cL
		goto by
	}
	X = cM
	goto a9
ba:
	ba = 0
	bb = c + X<<2
bA:
	eX = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = q + eX<<7
	f = ba + (X + l)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = 768
	*(*int32)(unsafe.Add(a, uint32(e))) = eY | g
	cN = 4
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+cN))) = eZ | g
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = e0 | g
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = e1 | g
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = e2 | g
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = e3 | g
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = e4 | g
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = e5 | g
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+32))) = e6 | g
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+36))) = e7 | g
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = e8 | g
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+44))) = e9 | g
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = fa | g
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+52))) = fb | g
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+56))) = fc | g
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+60))) = fd | g
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = fe | g
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+68))) = ff | g
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+72))) = fg | g
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+76))) = fh | g
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+80))) = fi | g
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+84))) = fj | g
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+88))) = fk | g
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+92))) = fl | g
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+96))) = fm | g
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+100))) = fn | g
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+104))) = fo | g
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+108))) = fp | g
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+112))) = fq | g
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+116))) = fr | g
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+120))) = fs | g
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+124))) = ft | g
	bc = ba + 1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(bc) < uint32(fu) {
		ba = bc
		bb = bb + cN
		goto bA
	}
	Y = bc + X
	goto bb
bc:
	bd = 0
	be = c + Y<<2
bB:
	fw = *(*int32)(unsafe.Add(a, uint32(be)))
	h = q + fw<<6
	i = bd + (Y + l)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = 1024
	*(*int32)(unsafe.Add(a, uint32(h))) = fx | j
	cO = 4
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+cO))) = fy | j
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = fz | j
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = fA | j
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = fB | j
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = fC | j
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = fD | j
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = fE | j
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+32))) = fF | j
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+36))) = fG | j
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = fH | j
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+44))) = fI | j
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+48))) = fJ | j
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+52))) = fK | j
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+56))) = fL | j
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+60))) = fM | j
	bf = bd + 1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32(bf) < uint32(fN) {
		bd = bf
		be = be + cO
		goto bB
	}
	Z = bf + Y
	goto bd
be:
	bg = 0
	bh = c + Z<<2
bC:
	fP = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = q + fP<<5
	o = bg + (Z + l)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = 1280
	*(*int32)(unsafe.Add(a, uint32(n))) = fQ | p
	cP = 4
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+cP))) = fR | p
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = fS | p
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = fT | p
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = fU | p
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = fV | p
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+24))) = fW | p
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+28))) = fX | p
	bi = bg + 1
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(bi) < uint32(fY) {
		bg = bi
		bh = bh + cP
		goto bC
	}
	aa = bi + Z
	goto bf
bg:
	bj = 0
	bk = c + aa<<2
bD:
	f0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 4
	aB = q + f0<<(uint(bl)%32)
	aC = bj + (aa + l)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = 1536
	*(*int32)(unsafe.Add(a, uint32(aB))) = f1 | aD
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB+bl))) = f2 | aD
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = f3 | aD
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = f4 | aD
	bm = bj + 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32(bm) < uint32(f5) {
		bj = bm
		bk = bk + bl
		goto bD
	}
	ab = bm + aa
	goto bh
bi:
	bn = 0
	bo = c + ab<<2
bE:
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	cQ = q + f7<<3
	cR = bn + (ab + l)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cS = 1792
	*(*int32)(unsafe.Add(a, uint32(cQ))) = f8 | cS
	cT = 4
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*int32)(unsafe.Add(a, uint32(cQ+cT))) = f9 | cS
	bp = bn + 1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if uint32(bp) < uint32(ga) {
		bn = bp
		bo = bo + cT
		goto bE
	}
	bq = bp + ab
	goto bj
bk:
	br = c + bq<<2
	bs = 0
bF:
	gc = *(*int32)(unsafe.Add(a, uint32(br)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(b+bq+17)))))
	*(*int32)(unsafe.Add(a, uint32(q+gc<<2))) = gd | 2048
	cU = bs + 1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if uint32(cU) < uint32(ge) {
		br = br + 4
		bs = cU
		goto bF
	}
	goto bl
bn:
	cW = 16
	goto bo
bp:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = 8
	gi = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.T0[gi].(func(*base.Module, int32))(m, l0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn23819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, dQ, b, u, ah, f, v, ba, bb, N, dR, dS, bc, dT, bd, be int32
	var bf, dU, bg, dV, dW, O, bh, P, dX, dY, bi, dZ, bj, bk, bl, d0 int32
	var bm, d1, d2, bn, bo, Q, d3, d4, bp, d5, bq, br, bs, d6, bt, d7 int32
	var d8, bu, bv, R, d9, ea, bw, eb, bx, by, bz, ec, bA, ed, ee, bB int32
	var bC, S, ef, eg, bD, eh, bE, bF, bG, ei, bH, ej, ek, bI, bJ, T int32
	var el, em, bK, en, bL, bM, bN, eo, bO, ep, eq, bP, bQ, U, er, es int32
	var bR, et, bS, bT, bU, eu, bV, ev, ew, bW, bX, V, ex, ey, bY, ez int32
	var bZ, b0, b1, eA, b2, eB, eC, b3, b4, W, eD, eE, b5, eF, b6, b7 int32
	var b8, eG, b9, eH, eI, ca, cb, X, eJ, eK, cc, eL, cd, ce, cf, eM int32
	var cg, eN, eO, ch, ci, Y, eP, eQ, cj, eR, ck, cl, cm, eS, cn, eT int32
	var eU, co, cp, cq, ai, eV, aj, cr, cs, eW, ct, eX, eY, ak, E, al int32
	var cu, cv, cw, cx, cy, eZ, cz, cA, e0, cB, e1, e2, cC, cD, cE, cF int32
	var F, G, e3, e4, H, e5, e6, e7, cG, cH, e8, cI, cJ, e9, cK, cL int32
	var fa, fb, fc, fd, fe, cM, ff, fg, am, an, j, cN, cO, cP, x, ao int32
	var w, cQ, fh, cR, k, l, n, o, i, d, e, c, g, cS, fi, fj int32
	var Z, fk, ap, aq, fl, cT, cU, cV, cW, I, ar, fm, fn, fo, as, at int32
	var fp, cX, cY, cZ, au, h, av, fq, aa, c0, ab, fr, y, fs, c1, aw int32
	var ac, c2, c3, ax, c4, c5, c6, ay, c7, az, aA, ft, fu, c8, c9, da int32
	var fv, db, aB, fw, aC, dc, dd, fx, de, fy, fz, df, fA, fB, dg, fC int32
	var dh, di, dj, dk, fD, dl, dm, fE, fF, fG, fH, fI, fJ, fK, dn, fL int32
	var do, dp, fM, fN, fO, fP, fQ, fR, dq, aD, ad, dr, fS, aE, ds, ae int32
	var fT, z, fU, dt, aF, af, du, dv, aG, dw, dx, dy, aH, dz, aI, aJ int32
	var fV, fW, dA, fX, dB, fY, dC, aK, fZ, aL, dD, dE, f0, dF, f1, f2 int32
	var dG, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, dH int32
	var gh, gi, dI, dJ, gj, aM, aN, gk, gl, gm, gn, gp, p, gq, aO, aP int32
	var aQ, gr, dK, aR, dL, gs, gt, gu, gv, gw, gx, ag, q, gy, aS, aT int32
	var aU, gz, dM, aV, gA, gB, gC, gD, gE, gF, r, gG, aW, aX, aY, gH int32
	var dN, aZ, gI, gJ, gK, gL, gM, gN, a0, s, gO, a1, a2, a3, gP, dO int32
	var a4, gQ, gR, gS, t, gT, a5, a6, a7, gU, dP, a8, A, B, C, D int32
	var J, K, L, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dV, d1, d7, ed, ej, ep, ev, eB, eH, eN, eT, eX, e1, fb, fd, fi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fm, ft, fE, fG, fJ, fM, fO, fQ, fV, f4, f6, f9, gb, gd, gf, gh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gl, gn, gt, gw, gB, gE, gJ, gM, gR, gV, gX, gZ, g1, g3, g5, g7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g9, hb, hd, hf, hh, hj, hl, hn, hp, hr, ht, hv, hx, hz, hB, hD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hF, hH, hJ, hL, hN, hP, hR, hT, hV, hX, hZ, h1, h3, h5, h7, h9
	_, _, _ = ib, id, ig
	a9 = 0
	dQ = m.G0
	b = dQ - 2912
	m.G0 = b
	u = 24307284
	ah = -2688
s:
	f = b + 224 + ah
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(f+3076))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+3072))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+3012))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+3008))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2948))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2944))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2884))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2880))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2820))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2816))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2756))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2752))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2692))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2688))) = u
	ba = ah + 448
	if ba != 0 {
		ah = ba
		goto s
	}
	bb = b + 288
	if l3 != 0 {
		goto t
	}
	N = bb
u:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if dR&1 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912228
	ii = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ii
	if l3 != 0 {
		goto x
	}
	bc = 72
y:
	dT = *(*int32)(unsafe.Add(a, uint32(b+224+bc)))
	if l3 != 0 {
		goto z
	}
	bd = 68
A:
	be = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bd))))
	if be < 0 {
		goto B
	}
	bf = be >> 5
C:
	Fn26685(m, N, bf, b+88)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if l3 != 0 {
		goto D
	}
	bg = b + 224
E:
	dV = Fn26653(m, bg, l2+196)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	O = b + 352
	bh = b + 416
	if l3 != 0 {
		goto F
	}
	P = bh
G:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if dX&1 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912232
	ij = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	if l3 != 0 {
		goto J
	}
	bi = 200
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(b+224+bi)))
	if l3 != 0 {
		goto L
	}
	bj = 196
M:
	bk = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bj))))
	if bk < 0 {
		goto N
	}
	bl = bk >> 5
O:
	Fn26685(m, P, bl, b+80)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if l3 != 0 {
		goto P
	}
	bm = O
Q:
	d1 = Fn26653(m, bm, l2+772)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bn = b + 480
	bo = b + 544
	if l3 != 0 {
		goto R
	}
	Q = bo
S:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if d3&1 != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912236
	ik = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ik
	if l3 != 0 {
		goto V
	}
	bp = 328
W:
	d5 = *(*int32)(unsafe.Add(a, uint32(b+224+bp)))
	if l3 != 0 {
		goto X
	}
	bq = 324
Y:
	br = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bq))))
	if br < 0 {
		goto Z
	}
	bs = br >> 5
aa:
	Fn26685(m, Q, bs, b+72)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if l3 != 0 {
		goto ab
	}
	bt = bn
ac:
	d7 = Fn26653(m, bt, l2+4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bu = b + 608
	bv = b + 672
	if l3 != 0 {
		goto ad
	}
	R = bv
ae:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if d9&1 != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912240
	il = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = il
	if l3 != 0 {
		goto ah
	}
	bw = 456
ai:
	eb = *(*int32)(unsafe.Add(a, uint32(b+224+bw)))
	if l3 != 0 {
		goto aj
	}
	bx = 452
ak:
	by = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bx))))
	if by < 0 {
		goto al
	}
	bz = by >> 5
am:
	Fn26685(m, R, bz, b - -64)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if l3 != 0 {
		goto an
	}
	bA = bu
ao:
	ed = Fn26653(m, bA, l2+68)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bB = b + 736
	bC = b + 800
	if l3 != 0 {
		goto ap
	}
	S = bC
aq:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if ef&1 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912244
	im = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = im
	if l3 != 0 {
		goto at
	}
	bD = 584
au:
	eh = *(*int32)(unsafe.Add(a, uint32(b+224+bD)))
	if l3 != 0 {
		goto av
	}
	bE = 580
aw:
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bE))))
	if bF < 0 {
		goto ax
	}
	bG = bF >> 5
ay:
	Fn26685(m, S, bG, b+56)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if l3 != 0 {
		goto az
	}
	bH = bB
aA:
	ej = Fn26653(m, bH, l2+388)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bI = b + 864
	bJ = b + 928
	if l3 != 0 {
		goto aB
	}
	T = bJ
aC:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if el&1 != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912248
	in = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = in
	if l3 != 0 {
		goto aF
	}
	bK = 712
aG:
	en = *(*int32)(unsafe.Add(a, uint32(b+224+bK)))
	if l3 != 0 {
		goto aH
	}
	bL = 708
aI:
	bM = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bL))))
	if bM < 0 {
		goto aJ
	}
	bN = bM >> 5
aK:
	Fn26685(m, T, bN, b+48)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if l3 != 0 {
		goto aL
	}
	bO = bI
aM:
	ep = Fn26653(m, bO, l2+452)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bP = b + 992
	bQ = b + 1056
	if l3 != 0 {
		goto aN
	}
	U = bQ
aO:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if er&1 != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912252
	io = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = io
	if l3 != 0 {
		goto aR
	}
	bR = 840
aS:
	et = *(*int32)(unsafe.Add(a, uint32(b+224+bR)))
	if l3 != 0 {
		goto aT
	}
	bS = 836
aU:
	bT = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bS))))
	if bT < 0 {
		goto aV
	}
	bU = bT >> 5
aW:
	Fn26685(m, U, bU, b+40)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if l3 != 0 {
		goto aX
	}
	bV = bP
aY:
	ev = Fn26653(m, bV, l2+132)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bW = b + 1120
	bX = b + 1184
	if l3 != 0 {
		goto aZ
	}
	V = bX
a0:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if ex&1 != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912256
	ip = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ip
	if l3 != 0 {
		goto a3
	}
	bY = 968
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(b+224+bY)))
	if l3 != 0 {
		goto a5
	}
	bZ = 964
a6:
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bZ))))
	if b0 < 0 {
		goto a7
	}
	b1 = b0 >> 5
a8:
	Fn26685(m, V, b1, b+32)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if l3 != 0 {
		goto a9
	}
	b2 = bW
ba:
	eB = Fn26653(m, b2, l2+1028)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b3 = b + 1248
	b4 = b + 1312
	if l3 != 0 {
		goto bb
	}
	W = b4
bc:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if eD&1 != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912260
	iq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iq
	if l3 != 0 {
		goto bf
	}
	b5 = 1096
bg:
	eF = *(*int32)(unsafe.Add(a, uint32(b+224+b5)))
	if l3 != 0 {
		goto bh
	}
	b6 = 1092
bi:
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b+224+b6))))
	if b7 < 0 {
		goto bj
	}
	b8 = b7 >> 5
bk:
	Fn26685(m, W, b8, b+24)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if l3 != 0 {
		goto bl
	}
	b9 = b3
bm:
	eH = Fn26653(m, b9, l2+708)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ca = b + 1376
	cb = b + 1440
	if l3 != 0 {
		goto bn
	}
	X = cb
bo:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if eJ&1 != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912264
	ir = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ir
	if l3 != 0 {
		goto br
	}
	cc = 1224
bs:
	eL = *(*int32)(unsafe.Add(a, uint32(b+224+cc)))
	if l3 != 0 {
		goto bt
	}
	cd = 1220
bu:
	ce = int32(*(*int16)(unsafe.Add(a, uint32(b+224+cd))))
	if ce < 0 {
		goto bv
	}
	cf = ce >> 5
bw:
	Fn26685(m, X, cf, b+16)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if l3 != 0 {
		goto bx
	}
	cg = ca
by:
	eN = Fn26653(m, cg, l2+836)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ch = b + 1504
	ci = b + 1568
	if l3 != 0 {
		goto bz
	}
	Y = ci
bA:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if eP&1 != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23912268
	is = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = is
	if l3 != 0 {
		goto bD
	}
	cj = 1352
bE:
	eR = *(*int32)(unsafe.Add(a, uint32(b+224+cj)))
	if l3 != 0 {
		goto bF
	}
	ck = 1348
bG:
	cl = int32(*(*int16)(unsafe.Add(a, uint32(b+224+ck))))
	if cl < 0 {
		goto bH
	}
	cm = cl >> 5
bI:
	Fn26685(m, Y, cm, b+8)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if l3 != 0 {
		goto bJ
	}
	cn = ch
bK:
	eT = Fn26653(m, cn, l2+324)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	co = b + 1632
	cp = b + 1696
	if l3 != 0 {
		goto bL
	}
	cq = cp
bM:
	if l3 != 0 {
		goto bN
	}
	ai = 1480
bO:
	eV = *(*int32)(unsafe.Add(a, uint32(ai+(b+224))))
	if l3 != 0 {
		goto bP
	}
	aj = 1476
bQ:
	cr = int32(*(*int16)(unsafe.Add(a, uint32(aj+(b+224)))))
	if cr < 0 {
		goto bR
	}
	cs = cr >> 5
bS:
	Fn26683(m, cq, 0, cs, 48)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if l3 != 0 {
		goto bT
	}
	ct = co
bU:
	eX = Fn26653(m, ct, l2+260)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ak = l2 + 1156
	E = 0
	al = 49
bV:
	cu = b + 224 + E
	cv = cu + 1536
	cw = cu + 1600
	if l3 != 0 {
		goto bW
	}
	cx = cw
bX:
	cy = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(E+(O+ai))))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(E+(O+aj)))))
	if cz < cy {
		goto bY
	}
	cA = cz >> 5
bZ:
	Fn26683(m, cx, cy, cA, al)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if l3 != 0 {
		goto b0
	}
	cB = cv
b1:
	e1 = Fn26653(m, cB, ak)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cC = E + 128
	if cC != 1152 {
		ak = ak - -64
		E = cC
		al = al + 1
		goto bV
	}
	if l3 != 0 {
		goto b2
	}
	cD = 0
b3:
	if l3 != 0 {
		goto b4
	}
	cE = 4
b5:
	if l3 != 0 {
		goto b6
	}
	cF = 8
b7:
	F = 0
b8:
	G = b + 160
	e3 = 39
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(e3)
	e4 = 34
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(e4)
	*(*int32)(unsafe.Add(a, uint32(G))) = 24307284
	H = b + 96
	e5 = 8217
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(e5)
	e6 = 34
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(e6)
	*(*int32)(unsafe.Add(a, uint32(H))) = 24307284
	e7 = *(*int32)(unsafe.Add(a, uint32(F+(b+224+cF))))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(F+(b+224+cE)))))
	if cG < 0 {
		goto b9
	}
	cH = cG >> 5
ca:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(b)+164)))
	if cI < 0 {
		goto cb
	}
	cJ = cI >> 5
cc:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if cK < 0 {
		goto cd
	}
	cL = cK >> 5
ce:
	Fn26678(m, b+224+cD+F, cH, G, cJ, H, cL)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = Fn26647(m, H)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = Fn26647(m, G)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cM = F + 128
	if cM != 2688 {
		F = cM
		goto b8
	}
	ff = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ff)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if am < 0 {
		goto cf
	}
	an = am >> 5
cg:
	if an <= 0 {
		goto e
	}
	j = l1 + 6
	cN = 0
	cO = an
	cP = am
	x = cN
	ao = cN
	w = a9
	cQ = a9
ch:
	if uint32(cO) <= uint32(x) {
		goto ci
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cP&2 != 0 {
		goto cj
	}
	cR = fh
ck:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1+cR))))
	if k != 39 {
		goto cl
	}
	switch ao {
	case 0:
		goto cm
	case 1:
		goto cn
	case 2:
		goto co
	case 3:
		goto cp
	case 4:
		goto cq
	default:
	}
	l = w
	n = k
	o = 3
c:
	i = o
	d = x
	e = ao
	c = l
	g = n
b:
	switch i {
	case 0:
		goto cr
	case 1:
		goto cs
	case 2:
		goto ct
	case 3:
		goto cu
	case 4:
		goto cv
	case 5:
		goto cw
	case 6:
		goto cx
	default:
	}
	p = d + 1
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aO < 0 {
		goto cy
	}
	aP = aO >> 5
cz:
	if aP <= p {
		goto j
	}
	aQ = 3
	if uint32(aP) <= uint32(p) {
		J = d
		K = aQ
		L = p
		goto f
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aO&2 != 0 {
		goto cA
	}
	dK = gr
cB:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1+dK))))
	if aR != 39 {
		A = p
		B = aQ
		C = p
		D = aR
		goto d
	}
	i = 4
	d = p
	e = aQ
	c = p
	g = aR
	goto b
t:
	N = b + 224
	goto u
v:
	dS = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(dS)
	goto w
x:
	bc = 8
	goto y
z:
	bd = 4
	goto A
B:
	bf = dT
	goto C
a:
	return
D:
	bg = bb
	goto E
F:
	P = O
	goto G
H:
	dY = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(dY)
	goto I
J:
	bi = 136
	goto K
L:
	bj = 132
	goto M
N:
	bl = dZ
	goto O
P:
	bm = bh
	goto Q
R:
	Q = bn
	goto S
T:
	d4 = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(d4)
	goto U
V:
	bp = 264
	goto W
X:
	bq = 260
	goto Y
Z:
	bs = d5
	goto aa
ab:
	bt = bo
	goto ac
ad:
	R = bu
	goto ae
af:
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(ea)
	goto ag
ah:
	bw = 392
	goto ai
aj:
	bx = 388
	goto ak
al:
	bz = eb
	goto am
an:
	bA = bv
	goto ao
ap:
	S = bB
	goto aq
ar:
	eg = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(eg)
	goto as
at:
	bD = 520
	goto au
av:
	bE = 516
	goto aw
ax:
	bG = eh
	goto ay
az:
	bH = bC
	goto aA
aB:
	T = bI
	goto aC
aD:
	em = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(em)
	goto aE
aF:
	bK = 648
	goto aG
aH:
	bL = 644
	goto aI
aJ:
	bN = en
	goto aK
aL:
	bO = bJ
	goto aM
aN:
	U = bP
	goto aO
aP:
	es = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(es)
	goto aQ
aR:
	bR = 776
	goto aS
aT:
	bS = 772
	goto aU
aV:
	bU = et
	goto aW
aX:
	bV = bQ
	goto aY
aZ:
	V = bW
	goto a0
a1:
	ey = 2
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(ey)
	goto a2
a3:
	bY = 904
	goto a4
a5:
	bZ = 900
	goto a6
a7:
	b1 = ez
	goto a8
a9:
	b2 = bX
	goto ba
bb:
	W = b3
	goto bc
bd:
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(eE)
	goto be
bf:
	b5 = 1032
	goto bg
bh:
	b6 = 1028
	goto bi
bj:
	b8 = eF
	goto bk
bl:
	b9 = b4
	goto bm
bn:
	X = ca
	goto bo
bp:
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(eK)
	goto bq
br:
	cc = 1160
	goto bs
bt:
	cd = 1156
	goto bu
bv:
	cf = eL
	goto bw
bx:
	cg = cb
	goto by
bz:
	Y = ch
	goto bA
bB:
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(eQ)
	goto bC
bD:
	cj = 1288
	goto bE
bF:
	ck = 1284
	goto bG
bH:
	cm = eR
	goto bI
bJ:
	cn = ci
	goto bK
bL:
	cq = co
	goto bM
bN:
	ai = 1416
	goto bO
bP:
	aj = 1412
	goto bQ
bR:
	cs = eV
	goto bS
bT:
	ct = cp
	goto bU
bW:
	cx = cv
	goto bX
bY:
	cA = eZ
	goto bZ
b0:
	cB = cw
	goto b1
b2:
	cD = 64
	goto b3
b4:
	cE = 68
	goto b5
b6:
	cF = 72
	goto b7
b9:
	cH = e7
	goto ca
cb:
	cJ = e8
	goto cc
cd:
	cL = e9
	goto ce
e:
	gV = Fn26647(m, b+2848)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = Fn26647(m, b+2784)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = Fn26647(m, b+2720)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = Fn26647(m, b+2656)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = Fn26647(m, b+2592)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = Fn26647(m, b+2528)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = Fn26647(m, b+2464)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = Fn26647(m, b+2400)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = Fn26647(m, b+2336)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn26647(m, b+2272)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = Fn26647(m, b+2208)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = Fn26647(m, b+2144)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = Fn26647(m, b+2080)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = Fn26647(m, b+2016)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = Fn26647(m, b+1952)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = Fn26647(m, b+1888)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = Fn26647(m, b+1824)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = Fn26647(m, b+1760)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = Fn26647(m, b+1696)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = Fn26647(m, b+1632)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = Fn26647(m, b+1568)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = Fn26647(m, b+1504)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = Fn26647(m, b+1440)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	hF = Fn26647(m, b+1376)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = Fn26647(m, b+1312)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = Fn26647(m, b+1248)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = Fn26647(m, b+1184)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = Fn26647(m, b+1120)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = Fn26647(m, b+1056)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = Fn26647(m, b+992)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = Fn26647(m, b+928)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = Fn26647(m, b+864)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = Fn26647(m, b+800)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = Fn26647(m, b+736)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	h1 = Fn26647(m, b+672)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = Fn26647(m, b+608)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = Fn26647(m, b+544)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = Fn26647(m, b+480)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = Fn26647(m, b+416)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = Fn26647(m, b+352)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = Fn26647(m, b+288)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = Fn26647(m, b+224)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	m.G0 = b + 2912
	return
cf:
	an = fg
	goto cg
ci:
	l = x
	n = cQ
	o = 0
	goto c
cq:
	l = w
	n = k
	o = 2
	goto c
cp:
	l = w
	n = k
	o = 4
	goto c
co:
	l = w
	n = k
	o = 7
	goto c
cn:
	l = w
	n = k
	o = 5
	goto c
cm:
	l = w
	n = k
	o = 6
	goto c
cl:
	l = x
	n = k
	o = 1
	goto c
cj:
	cR = j
	goto ck
f:
	i = 0
	d = J
	e = K
	c = L
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65799
	goto e
cC:
	i = 3
	d = t
	e = a7
	c = t
	g = a8
	goto b
d:
	i = 1
	d = A
	e = B
	c = C
	g = D
	goto b
ct:
	t = d + 1
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a5 < 0 {
		goto cD
	}
	a6 = a5 >> 5
cE:
	if a6 <= t {
		goto g
	}
	a7 = 5
	if uint32(a6) <= uint32(t) {
		J = d
		K = a7
		L = t
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a5&2 != 0 {
		goto cF
	}
	dP = gU
cG:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+dP))))
	if a8 == 39 {
		goto cC
	}
	A = t
	B = a7
	C = t
	D = a8
	goto d
j:
	gQ = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gQ)
	gR = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto e
l:
	s = a0 + 1
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a1 < 0 {
		goto cH
	}
	a2 = a1 >> 5
cI:
	if a2 <= s {
		goto j
	}
	a3 = 4
	if uint32(a2) <= uint32(s) {
		J = a0
		K = a3
		L = s
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a1&2 != 0 {
		goto cJ
	}
	dO = gP
cK:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1+dO))))
	if a4 != 39 {
		A = s
		B = a3
		C = s
		D = a4
		goto d
	}
	i = 2
	d = s
	e = a3
	c = s
	g = a4
	goto b
cu:
	gI = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gI)
	gJ = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gL)
	gM = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	a0 = d
	goto l
m:
	r = d + 1
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aW < 0 {
		goto cL
	}
	aX = aW >> 5
cM:
	if aX <= r {
		goto g
	}
	aY = 1
	if uint32(aX) <= uint32(r) {
		J = d
		K = aY
		L = r
		goto f
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aW&2 != 0 {
		goto cN
	}
	dN = gH
cO:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+dN))))
	if aZ != 39 {
		A = r
		B = aY
		C = r
		D = aZ
		goto d
	}
	i = 5
	d = r
	e = aY
	c = r
	g = aZ
	goto b
cv:
	gA = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gA)
	gB = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gD)
	gE = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto m
k:
	q = ag + 1
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aS < 0 {
		goto cP
	}
	aT = aS >> 5
cQ:
	if aT <= q {
		goto e
	}
	aU = 0
	if uint32(aT) <= uint32(q) {
		J = ag
		K = aU
		L = q
		goto f
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aS&2 != 0 {
		goto cR
	}
	dM = gz
cS:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+dM))))
	if aV != 39 {
		A = q
		B = aU
		C = q
		D = aV
		goto d
	}
	i = 6
	d = q
	e = aU
	c = q
	g = aV
	goto b
cw:
	gv = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gv)
	gw = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	ag = d
	goto k
cx:
	gs = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gs)
	gt = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto m
n:
	i = 7
	d = dL
	goto b
cs:
	if int32(1)<<(uint(e)%32)&25 != 0 {
		goto cT
	}
	cS = 0
cU:
	if cS == 0 {
		goto cV
	}
	au = -2688
cW:
	h = b + 224 + au
	av = h + 2696
	fq = *(*int32)(unsafe.Add(a, uint32(av)))
	aa = h + 2692
	c0 = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	if c0 < 0 {
		goto cX
	}
	ab = c0 >> 5
cY:
	fr = m.G0
	y = fr - 16
	m.G0 = y
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aw = base.I32_extend16_s(c1)
	if aw < 0 {
		goto cZ
	}
	ac = aw >> 5
c0:
	if c < ac {
		goto c1
	}
	c2 = ac
c2:
	c3 = 0
	if c3 <= c {
		goto c3
	}
	ax = c3
c4:
	if c1&17 == 0 {
		goto c5
	}
c6:
	az = -2
	aA = l1 + 6
o:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA + ax<<1
	ft = Fn26636(m, b+160, 0, y+12, az)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fu
	m.G0 = y + 16
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+164)))
	if c8&1 != 0 {
		goto c7
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if da&1 != 0 {
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	db = base.I32_extend16_s(c8)
	if db < 0 {
		goto c8
	}
	aB = db >> 5
c9:
	fw = *(*int32)(unsafe.Add(a, uint32(av)))
	aC = base.I32_extend16_s(da)
	if aC < 0 {
		goto da
	}
	dc = aC >> 5
db:
	if aB != dc {
		goto h
	}
	dd = b + 160
	fx = *(*int32)(unsafe.Add(a, uint32(h+2704)))
	if aC&2 != 0 {
		goto dc
	}
	de = fx
dd:
	fy = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(dd)+4)))
	if fz&2 != 0 {
		goto de
	}
	df = fy
df:
	fA = Fn27942(m, df, de, aB<<1)
	a = m.M
	if base.B2i32(fA == 0) == 0 {
		goto h
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	dg = fB
dg:
	fC = *(*int32)(unsafe.Add(a, uint32(av)))
	dh = base.I32_extend16_s(dg)
	if dh < 0 {
		goto dh
	}
	di = dh >> 5
di:
	dj = c + di - 1
	if 2 <= uint32(e-3) {
		goto dj
	}
	fI = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(fI)
	fJ = Fn26628(m, l0, b+96, 0, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	dn = 0
	fL = *(*int32)(unsafe.Add(a, uint32(h+2760)))
	do = int32(*(*int16)(unsafe.Add(a, uint32(h+2756))))
	if do < dn {
		goto dk
	}
	dp = do >> 5
dl:
	fM = Fn26686(m, l0, h+2752, dn, dp)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = Fn26647(m, b+160)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ag = dj
	goto k
cr:
	A = d
	B = e
	C = c
	D = 65535
	goto d
cT:
	cS = base.B2i32(uint32(e) <= 4)
	goto cU
cV:
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(g)
	fi = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Z = c + 1
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ap < 0 {
		goto dm
	}
	aq = ap >> 5
dn:
	if aq <= Z {
		goto g
	}
	if uint32(Z) < uint32(aq) {
		goto do
	}
	cV = 65535
dp:
	cW = cV
	I = c + 2
	ar = c<<1 + 4
dq:
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(cW)
	fm = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if as < 0 {
		goto dr
	}
	at = as >> 5
ds:
	if at <= I {
		goto g
	}
	if uint32(I) < uint32(at) {
		goto dt
	}
	cZ = 65535
du:
	cW = cZ
	I = I + 1
	ar = ar + 2
	goto dq
dm:
	aq = fk
	goto dn
do:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap&2 != 0 {
		goto dv
	}
	cT = fl
dw:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1+cT))))
	if cU == 39 {
		dL = Z
		goto n
	}
	cV = cU
	goto dp
dv:
	cT = j
	goto dw
dr:
	at = fo
	goto ds
dt:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if as&2 != 0 {
		goto dx
	}
	cX = fp
dy:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+ar))))
	if cY == 39 {
		dL = I
		goto n
	}
	cZ = cY
	goto du
dx:
	cX = j
	goto dy
dz:
	gk = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gk)
	gl = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(g)
	gn = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ag = c
	goto k
p:
	dJ = dI + 1
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aM < 0 {
		goto dA
	}
	aN = aM >> 5
dB:
	if dJ < aN {
		cO = aN
		cP = aM
		x = dJ
		ao = e
		w = c
		cQ = g
		goto ch
	}
	if uint32(e-3) < 2 {
		goto j
	}
	if e == 0 {
		goto e
	}
	goto g
dC:
	aD = 0
dD:
	ad = b + 224 + aD
	dr = ad + 72
	fS = *(*int32)(unsafe.Add(a, uint32(dr)))
	aE = ad + 68
	ds = int32(*(*int16)(unsafe.Add(a, uint32(aE))))
	if ds < 0 {
		goto dE
	}
	ae = ds >> 5
dF:
	fT = m.G0
	z = fT - 16
	m.G0 = z
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aF = base.I32_extend16_s(dt)
	if aF < 0 {
		goto dG
	}
	af = aF >> 5
dH:
	if c < af {
		goto dI
	}
	du = af
dJ:
	dv = 0
	if dv <= c {
		goto dK
	}
	aG = dv
dL:
	if dt&17 == 0 {
		goto dM
	}
dN:
	aI = -2
	aJ = l1 + 6
q:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aJ + aG<<1
	fV = Fn26636(m, b+160, 0, z+12, aI)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fW
	m.G0 = z + 16
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+164)))
	if dA&1 != 0 {
		goto dO
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if dB&1 != 0 {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dC = base.I32_extend16_s(dA)
	if dC < 0 {
		goto dP
	}
	aK = dC >> 5
dQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	aL = base.I32_extend16_s(dB)
	if aL < 0 {
		goto dR
	}
	dD = aL >> 5
dS:
	if aK != dD {
		goto i
	}
	dE = b + 160
	f0 = *(*int32)(unsafe.Add(a, uint32(ad+80)))
	if aL&2 != 0 {
		goto dT
	}
	dF = f0
dU:
	f1 = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+4)))
	if f2&2 != 0 {
		goto dV
	}
	dG = f1
dW:
	f3 = Fn27942(m, dG, dF, aK<<1)
	a = m.M
	if base.B2i32(f3 == 0) == 0 {
		goto i
	}
dX:
	if e != 0 {
		goto dY
	}
	f8 = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(f8)
	f9 = Fn26628(m, l0, b+96, 0, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(g)
	gb = Fn26628(m, l0, b+96, 0, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = Fn26647(m, b+160)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	a0 = c
	goto l
cX:
	ab = fq
	goto cY
cZ:
	ac = fs
	goto c0
c1:
	c2 = c
	goto c2
c3:
	ax = c2
	goto c4
c5:
	c4 = ac - ax
	if ab < c4 {
		goto dZ
	}
	c5 = c4
d0:
	c6 = 0
	if c6 <= ab {
		goto d1
	}
	ay = c6
d2:
	if aw&2 != 0 {
		goto d3
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c7 != 0 {
		az = ay
		aA = c7
		goto o
	}
	goto c6
dZ:
	c5 = ab
	goto d0
d1:
	ay = c5
	goto d2
d3:
	az = ay
	aA = l1 + 6
	goto o
h:
	fQ = Fn26647(m, b+160)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dq = au + 128
	if dq != 0 {
		au = dq
		goto cW
	}
	goto dC
c7:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if c9&1 != 0 {
		dg = c9
		goto dg
	}
	goto h
c8:
	aB = fv
	goto c9
da:
	dc = fw
	goto db
dc:
	de = h + 2694
	goto dd
de:
	df = b + 166
	goto df
dh:
	di = fC
	goto di
dj:
	dk = 0
	fD = *(*int32)(unsafe.Add(a, uint32(h+2760)))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(h+2756))))
	if dl < dk {
		goto d4
	}
	dm = dl >> 5
d5:
	fE = Fn26686(m, l0, h+2752, dk, dm)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = Fn26647(m, b+160)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	dI = dj
	goto p
d4:
	dm = fD
	goto d5
dk:
	dp = fL
	goto dl
r:
	dI = c
	goto p
d6:
	if uint32(e-3) < 2 {
		goto dz
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(g)
	gh = Fn26628(m, l0, b+160, 0, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto r
dE:
	ae = fS
	goto dF
dG:
	af = fU
	goto dH
dI:
	du = c
	goto dJ
dK:
	aG = du
	goto dL
dM:
	dw = af - aG
	if ae < dw {
		goto d7
	}
	dx = dw
d8:
	dy = 0
	if dy <= ae {
		goto d9
	}
	aH = dy
ea:
	if aF&2 != 0 {
		goto eb
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dz != 0 {
		aI = aH
		aJ = dz
		goto q
	}
	goto dN
d7:
	dx = ae
	goto d8
d9:
	aH = dx
	goto ea
eb:
	aI = aH
	aJ = l1 + 6
	goto q
i:
	gf = Fn26647(m, b+160)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	dH = aD + 128
	if dH != 2688 {
		aD = dH
		goto dD
	}
	goto d6
dO:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if fX&1 != 0 {
		goto dX
	}
	goto i
dP:
	aK = fY
	goto dQ
dR:
	dD = fZ
	goto dS
dT:
	dF = ad + 70
	goto dU
dV:
	dG = b + 166
	goto dW
dY:
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(g)
	f4 = Fn26628(m, l0, b+96, 0, 1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = Fn26647(m, b+160)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto r
dA:
	aN = gj
	goto dB
cy:
	aP = gq
	goto cz
cA:
	dK = j
	goto cB
cP:
	aT = gy
	goto cQ
cR:
	dM = j
	goto cS
cL:
	aX = gG
	goto cM
cN:
	dN = j
	goto cO
cH:
	a2 = gO
	goto cI
cJ:
	dO = j
	goto cK
cD:
	a6 = gT
	goto cE
cF:
	dP = j
	goto cG
}
func Fn23850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ag, bW, ah, ai int32
	var aj, k, bX, bY, bZ, b0, b1, b2, b3, b4, ak, b5, z, b6, d, b7 int32
	var b8, i, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, al, co, cp, cq, am, cr, cs, an, ct, cu, cv, ao, cw, cx, cy int32
	var cz, o, cA, cB, cC, cD, cE, e, ap, g, cF, E, r, cG, aq, cH int32
	var cI, cJ, cK, cL, cM, ar, cN, as, cO, at, cP, au, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, av, cY, aw, cZ, c0, c1, ax, c2, ay, az, c3, c4 int32
	var c5, c6, s, c7, aA, c8, c9, da, db, dc, dd, F, aB, aC, aD, aE int32
	var aF, de, G, df, H, dg, dh, di, I, aG, aH, aI, aJ, aK, dj, J int32
	var dk, K, dl, dm, dn, do, dp, aL, aM, aN, aO, aP, aQ, dq, L, dr int32
	var aR, A, ds, aS, dt, aT, aU, du, dv, dw, dx, B, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, C, dI, aV, dJ, aW, aX, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, c, dT, dU, dV, dW, dX, dY, aY, N, aZ, dZ int32
	var d0, a0, d1, d2, d3, a1, a2, d4, d5, a3, d6, d7, d8, d9, ea, eb int32
	var p, ec, ed, a4, ee, ef, a5, eg, eh, ei, ej, ek, el, em, en, a6 int32
	var eo, ep, a7, O, a8, eq, er, a9, es, et, eu, ba, bb, ev, ew, bc int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, bd, f, P, eH, eI, Q int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, be, eS, bf, bg, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, R, e4, e5, e6, S, e7, e8, e9 int32
	var fa, bh, fb, h, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, bi, fC int32
	var bj, fD, q, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, T, bk, fO int32
	var fP, fQ, fR, U, fS, l, fT, fU, fV, V, fW, bl, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, W, bm, f6, f7, f8, bn, bo, f9, ga, bp, bq int32
	var br, gb, gc, bs, t, gd, ge, gf, gg, gh, u, X, Y, gi, bt, gj int32
	var gk, gl, gm, gn, D, gp, bu, gq, bv, bw, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, bx, gA, j, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, by, gP, gQ, gR, gS, bz, gT, bA, gU, gV, gW, gX int32
	var gY, Z, gZ, g0, g1, bB, g2, g3, g4, g5, g6, aa, g7, g8, bC, g9 int32
	var ha, bD, bE, hb, n, b, ab, hc, hd, he, hf, ac, hg, hh, hi, hj int32
	var ad, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, bF, hu, bG, bH, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, bI, ae int32
	var v, w, hK, bJ, hL, hM int32
	var hN, x, y, af int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cb, cd, cg, ci, cm, cp, cr, cw, cB, cL, cU, cW, c0, c3, c5, dc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dh, dm, do, du, dw, dy, dB, dF, dK, dM, dP, dU, dZ, d2, d4, ea
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ee, eh, ej, em, eo, eq, et, ev, ez, eC, eE, eQ, eT, eV, eX, e0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e2, e5, e8, fc, fe, fg, fi, fk, fm, fo, fq, fs, fu, fw, fz, fE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fG, fI, fK, fM, fP, fV, f2, f4, f7, f9, gb, ge, gi, gk, gm, gr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gt, gx, gB, gD, gF, gH, gJ, gL, gN, gQ, gV, g0, g3, g9, hr, hv
	_, _, _ = hx, hz, hC
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bK {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bN == 3 {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bP == 9 {
		goto G
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == -3 {
		goto H
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if bT == 1 {
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ag = 1
	if uint32(bV-ag) <= uint32(ag) {
		goto J
	}
K:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if 0 < ah {
		k = ah
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if 0 < ai {
		k = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if aj <= 0 {
		goto L
	}
	k = aj
e:
	bX = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	Fn26629(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	return
E:
	bL = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	Fn26629(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		return
	}
a:
	return
L:
	bZ = *(*int32)(unsafe.Add(a, _consts[61]))
	if bZ == 2 {
		goto m
	}
	b0 = Fn26496(m, 25704080)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto m
	}
	Fn23845(m, l2)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[62])) = b3
	Fn26497(m, 25704080)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
n:
	b5 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	z = 0
	b6 = m.G0
	d = b6 - 80
	m.G0 = d
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z < b7 {
		goto b
	}
	b8 = m.G0
	i = b8 - 32
	m.G0 = i
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch b9 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		o = z
	}
g:
	m.G0 = i + 32
	if o != 0 {
		goto O
	}
P:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cD {
		goto b
	}
	cE = m.G0
	e = cE - 112
	m.G0 = e
	ap = l1 + 16
	g = Fn23426(m, e+100, ap)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	E = l1 + 28
	r = e + 24
	cG = 17
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(cG)
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = 23903124
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, E, r)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn23435(m, r)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cJ == 0 {
		goto Q
	}
R:
	av = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if av == -1 {
		goto S
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[63])))
	aw = cY
T:
	cZ = Fn27948(m, 8412147, aw)
	a = m.M
	if cZ == 0 {
		goto U
	}
	s = e + 24
	c7 = 17
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(c7)
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(s))) = 23903124
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	da = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, g, s)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn23435(m, s)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if da != 0 {
		B = 0
		goto j
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if F == -1 {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aB != 0 {
		goto W
	}
	aE = -1
	if F < 0 {
		G = aE
		goto o
	}
	aF = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if aF < 0 {
		G = aE
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[64])))
	G = de + aF
o:
	df = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[65])))
	H = df
p:
	dg = Fn27948(m, 8469782, H)
	a = m.M
	if dg == 0 {
		goto X
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if I == -1 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG != 0 {
		goto Z
	}
	aJ = -1
	if I < 0 {
		J = aJ
		goto q
	}
	aK = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if aK < 0 {
		J = aJ
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[64])))
	J = dj + aK
q:
	dk = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[65])))
	K = dk
r:
	dl = Fn27948(m, 8829301, K)
	a = m.M
	if dl == 0 {
		goto aa
	}
	do = Fn26628(m, l0, 23914186, 0, -1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 23914186
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aL != 0 {
		goto ab
	}
	aO = -1
	aP = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if aP < 0 {
		L = aO
		goto s
	}
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if aQ < 0 {
		L = aO
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[64])))
	L = dq + aQ
s:
	dr = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[65])))
	aR = dr
ac:
	A = Fn26706(m, e+24, aR)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aS = 0
	dt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if aT < aS {
		goto ad
	}
	aU = aT >> 5
ae:
	du = Fn26686(m, l0, A, aS, aU)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn26647(m, A)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
t:
	B = 1
j:
	dy = Fn23435(m, g)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.G0 = e + 112
	if B != 0 {
		goto af
	}
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dD {
		goto b
	}
	dE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+152)))
	if 0 < dE {
		goto ah
	}
ai:
	dS = m.G0
	c = dS - 160
	m.G0 = c
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch dT - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4, 5, 6:
		goto an
	case 7:
		goto ao
	default:
		S = 0
	}
u:
	m.G0 = c + 160
	if S != 0 {
		goto ap
	}
aq:
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fa {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if bh != 4 {
		goto ar
	}
as:
	bi = 0
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+76)))
	if fC == 65533 {
		T = bi
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	switch bj - 2 {
	case 0:
		T = bi
		goto k
	default:
	case 3:
		goto at
	}
	fD = m.G0
	q = fD - 32
	m.G0 = q
	switch bj {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = bO
	goto e
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	k = bQ
	goto e
H:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	k = bS
	goto e
I:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	k = bU
	goto e
J:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if bW == 0 {
		k = 7
		goto e
	}
	goto K
m:
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	if ak <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	goto n
b:
	m.G0 = d + 80
	return
M:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cf == 3 {
		goto az
	}
	ci = Fn26628(m, l0, 23914110, 0, -1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 23914110
aA:
	ck = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	if 2 <= ck {
		goto aB
	}
aC:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cu == 0 {
		goto aD
	}
	cv = 47
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(cv)
	ao = 1
	cw = Fn26628(m, l0, i+30, 0, ao)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn23843(m, cy, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	o = ao
	goto g
N:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ca {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	o = z
	goto g
aE:
	cd = Fn26628(m, l0, 23914058, 0, -1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 23914058
	o = 1
	goto g
aF:
	cb = Fn26628(m, l0, 23914032, 0, -1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 23914032
	o = 1
	goto g
az:
	cg = Fn26628(m, l0, 23914086, 0, -1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 23914086
	goto aA
aB:
	cl = 47
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(cl)
	cm = Fn26628(m, l0, i+30, 0, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	al = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	co = 42
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(co)
	cp = Fn26628(m, l0, i+30, 0, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if 0 < al {
		goto aG
	}
aH:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ct {
		o = z
		goto g
	}
	goto aC
aG:
	am = al
aI:
	cr = Fn26658(m, l0, 101)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	an = am - 1
	if an != 0 {
		am = an
		goto aI
	}
	goto aH
aD:
	o = 1
	goto g
O:
	cA = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cA)
	cB = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto P
Q:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(ap)+10)))
	if ar == -1 {
		goto aJ
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[63])))
	as = cN
aK:
	cO = Fn27948(m, 8412147, as)
	a = m.M
	if cO != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	B = 0
	goto j
aN:
	Fn23617(m, e+88, E, l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn23618(m, e+24, g, e+88, l2)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn23429(m, g, e+24)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn23435(m, e+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn23435(m, e+88)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto R
aJ:
	as = 9355702
	goto aK
aL:
	at = int32(*(*int8)(unsafe.Add(a, uint32(E)+10)))
	if at == -1 {
		goto aO
	}
	cP = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[63])))
	au = cP
aP:
	cQ = Fn27948(m, 8412147, au)
	a = m.M
	if cQ != 0 {
		goto aN
	}
	goto aM
aO:
	au = 9355702
	goto aP
S:
	aw = 9355702
	goto T
U:
	c0 = Fn26628(m, l0, 23914132, 0, -1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 23914132
	ax = Fn22967(m, e+24, g, l2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay <= 0 {
		goto aQ
	}
aR:
	c5 = Fn23435(m, ax)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	B = base.B2i32(ay <= 0)
	goto j
aQ:
	az = ax + 12
	c3 = Fn26628(m, l0, az, 0, -1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	goto aR
V:
	H = 9355702
	goto p
W:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if aC != 0 {
		goto aS
	}
	aD = 9355702
aT:
	H = aD
	goto p
aS:
	aD = aC
	goto aT
X:
	dh = Fn26628(m, l0, 23914152, 0, -1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 23914152
	goto t
Y:
	K = 9355702
	goto r
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if aH != 0 {
		goto aU
	}
	aI = 9355702
aV:
	K = aI
	goto r
aU:
	aI = aH
	goto aV
aa:
	dm = Fn26628(m, l0, 23914168, 0, -1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23914168
	goto t
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	if aM != 0 {
		goto aW
	}
	aN = 9355702
aX:
	aR = aN
	goto ac
aW:
	aN = aM
	goto aX
ad:
	aU = dt
	goto ae
af:
	dA = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dA)
	dB = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto ag
ah:
	dF = Fn26628(m, l0, 23914198, 0, -1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23914198
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	C = Fn26638(m, d+16, dH, -1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aV = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if aW < aV {
		goto aY
	}
	aX = aW >> 5
aZ:
	dK = Fn26686(m, l0, C, aV, aX)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = Fn26647(m, C)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dO)
	dP = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dR {
		goto b
	}
	goto ai
aY:
	aX = dJ
	goto aZ
c:
	R = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if e4 != R {
		S = R
		goto u
	}
	e5 = Fn26628(m, l0, 23914398, 0, -1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23914398
	S = R
	goto u
ao:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if eZ == 0 {
		goto a0
	}
	e2 = Fn26628(m, l0, 23914350, 0, -1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 23914350
	goto c
an:
	eE = Fn26628(m, l0, 23914252, 0, -1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 23914252
	eG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+58)))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l1)+56)))
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+48)))
	f = c + 96
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(P)
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = x
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23908372
	Fn23546(m, f, hN)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = m.G0
	Q = eI - 16
	m.G0 = Q
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eJ == 0 {
		goto v
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eL = Fn25721(m, eK, bd, c+104)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eN = Fn25721(m, eM, bd, c+128)
	a = m.M
	if (eL|eN)&255 != 0 {
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eQ = Fn25721(m, eO, eP, Q+12)
	a = m.M
v:
	m.G0 = Q + 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0 - eG
	Fn23574(m, c+32, f)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	be = 0
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if bf < be {
		goto a1
	}
	bg = bf >> 5
a2:
	eT = Fn26686(m, l0, c+32, be, bg)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn26647(m, c+32)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn23530(m, f)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto c
am:
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	Fn23849(m, d6, d7, l0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(d9)
	ea = Fn26628(m, l0, c+96, 0, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if ec == 1 {
		goto a3
	}
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < O {
		goto a4
	}
a5:
	if p == -1 {
		goto a6
	}
	ba = p - O
	if ba <= 0 {
		goto w
	}
	bb = ba
a7:
	ev = Fn26658(m, l0, 35)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bc = bb - 1
	if bc != 0 {
		bb = bc
		goto a7
	}
w:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ex == 0 {
		goto a8
	}
	eB = 115
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(eB)
	eC = Fn26628(m, l0, c+96, 0, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto c
al:
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < N {
		goto a9
	}
ba:
	if aY == -1 {
		goto bb
	}
	a1 = aY - N
	if a1 <= 0 {
		goto c
	}
	a2 = a1
bc:
	d4 = Fn26658(m, l0, 35)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a3 = a2 - 1
	if a3 != 0 {
		a2 = a3
		goto bc
	}
	goto c
ak:
	dW = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	Fn23849(m, dW, dX, l0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto c
aj:
	dU = Fn26628(m, l0, 23914212, 0, -1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23914212
	goto c
a9:
	aZ = N
bd:
	dZ = Fn26658(m, l0, 64)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a0 = aZ - 1
	if a0 != 0 {
		aZ = a0
		goto bd
	}
	goto ba
bb:
	d1 = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(d1)
	d2 = Fn26628(m, l0, c+96, 0, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto c
a3:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ed == 0 {
		goto be
	}
	ej = Fn26658(m, l0, 64)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if p == -1 {
		goto bf
	}
	if p < 2 {
		goto c
	}
	a6 = (p-2)&65535 + 1
bg:
	eo = Fn26658(m, l0, 35)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	a7 = a6 - 1
	if a7 != 0 {
		a6 = a7
		goto bg
	}
	goto c
be:
	if 0 < p {
		goto bh
	}
bi:
	eg = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(eg)
	eh = Fn26628(m, l0, c+96, 0, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto c
bh:
	a4 = p
bj:
	ee = Fn26658(m, l0, 64)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	a5 = a4 - 1
	if a5 != 0 {
		a4 = a5
		goto bj
	}
	goto bi
bf:
	el = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(el)
	em = Fn26628(m, l0, c+96, 0, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto c
a4:
	a8 = O
bk:
	eq = Fn26658(m, l0, 64)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	a9 = a8 - 1
	if a9 != 0 {
		a8 = a9
		goto bk
	}
	goto a5
a6:
	es = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(es)
	et = Fn26628(m, l0, c+96, 0, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto w
a8:
	ey = 114
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(ey)
	ez = Fn26628(m, l0, c+96, 0, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto c
a1:
	bg = eS
	goto a2
a0:
	e0 = Fn26628(m, l0, 23914294, 0, -1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23914294
	goto c
ap:
	e7 = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(e7)
	e8 = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aq
ar:
	fb = m.G0
	h = fb - 48
	m.G0 = h
	switch bh {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	case 4:
		goto bp
	case 5:
		goto bq
	case 6:
		goto br
	case 7:
		goto bs
	case 8:
		goto bt
	case 9:
		goto bu
	case 10:
		goto bv
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 48
	fy = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fy)
	fz = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fB {
		goto b
	}
	goto as
bl:
	fw = Fn26628(m, l0, 23912734, 0, -1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 23912734
	goto d
bs:
	fu = Fn26628(m, l0, 23913180, 0, -1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 23913180
	goto d
br:
	fs = Fn26628(m, l0, 23913136, 0, -1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 23913136
	goto d
bq:
	fq = Fn26628(m, l0, 23913088, 0, -1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 23913088
	goto d
bv:
	fo = Fn26628(m, l0, 23913038, 0, -1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 23913038
	goto d
bu:
	fm = Fn26628(m, l0, 23912984, 0, -1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 23912984
	goto d
bt:
	fk = Fn26628(m, l0, 23912938, 0, -1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 23912938
	goto d
bp:
	fi = Fn26628(m, l0, 23912890, 0, -1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 23912890
	goto d
bo:
	fg = Fn26628(m, l0, 23912856, 0, -1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 23912856
	goto d
bn:
	fe = Fn26628(m, l0, 23912818, 0, -1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 23912818
	goto d
bm:
	fc = Fn26628(m, l0, 23912778, 0, -1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 23912778
	goto d
x:
	if bk != 0 {
		goto bw
	}
bx:
	fR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fR {
		goto b
	}
	U = 0
	fS = m.G0
	l = fS - 32
	m.G0 = l
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if fT != 0 {
		t = U
		goto h
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	if fU == 65535 {
		t = U
		goto h
	}
	fV = Fn23639(m, l+20, 1, -1, 0)
	a = m.M
	V = l1 + 100
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bl = l + 20
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+2)))
	if base.B2i32(fW == fX)&base.B2i32(fY == fZ) != 0 {
		t = U
		goto h
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if f0 != 0 {
		goto y
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
	if f1 != 0 {
		goto y
	}
	f2 = Fn26628(m, l0, 23914404, 0, -1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 23914404
	t = 1
h:
	m.G0 = l + 32
	if t != 0 {
		goto by
	}
bz:
	gg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gg {
		goto b
	}
	gh = m.G0
	u = gh - 80
	m.G0 = u
	X = l1 + 112
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	gi = base.B2i32(Y == 2)
	if Y == 2 {
		goto bA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(gv == 1) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
l:
	m.G0 = u + 80
	if Y == 2 {
		goto bB
	}
bC:
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gz {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	switch bx - 1 {
	case 0, 6:
		by = 0
		goto z
	default:
	}
	gA = m.G0
	j = gA - 32
	m.G0 = j
	switch bx {
	case 0:
		goto bD
	case 1:
		goto bE
	case 2:
		goto bF
	case 3:
		goto bG
	case 4:
		goto bH
	case 5:
		goto bI
	case 6:
		goto bJ
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bk = T
	goto x
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	bk = 0
	goto x
i:
	m.G0 = q + 32
	T = 1
	goto k
au:
	fM = Fn26628(m, l0, 23913232, 0, -1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 23913232
	goto i
ay:
	fK = Fn26628(m, l0, 23913330, 0, -1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 23913330
	goto i
ax:
	fI = Fn26628(m, l0, 23913296, 0, -1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 23913296
	goto i
aw:
	fG = Fn26628(m, l0, 23913274, 0, -1)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 23913274
	goto i
av:
	fE = Fn26628(m, l0, 23913252, 0, -1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 23913252
	goto i
bw:
	fO = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fO)
	fP = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto bx
y:
	f4 = Fn26628(m, l0, 23914444, 0, -1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 23914444
	W = int32(*(*int16)(unsafe.Add(a, uint32(l1)+100)))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(l1)+102)))
	if bm == -1 {
		goto bK
	}
	bn = bm - W
	if bn <= 0 {
		goto A
	}
	bo = bn
bL:
	f9 = Fn26658(m, l0, 35)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	bp = bo - 1
	if bp != 0 {
		bo = bp
		goto bL
	}
A:
	bq = 1
	if W <= 0 {
		t = bq
		goto h
	}
	br = W
bM:
	gb = Fn26658(m, l0, 48)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bs = br - 1
	if bs != 0 {
		br = bs
		goto bM
	}
	t = bq
	goto h
bK:
	f6 = 42
	*(*uint16)(unsafe.Add(a, uint32(l)+20)) = uint16(f6)
	f7 = Fn26628(m, l0, l+20, 0, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto A
by:
	gd = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gd)
	ge = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto bz
bA:
	bt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gj = Fn27948(m, bt+73, 8641395)
	a = m.M
	if gj == 0 {
		goto bN
	}
	gm = Fn26628(m, l0, 23914486, 0, -1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 23914486
	D = Fn26638(m, u+16, bt+73, -1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	bu = 0
	gq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if bv < bu {
		goto bO
	}
	bw = bv >> 5
bP:
	gr = Fn26686(m, l0, D, bu, bw)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = Fn26647(m, D)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto l
bN:
	gk = Fn26628(m, l0, 23914474, 0, -1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 23914474
	goto l
bO:
	bw = gq
	goto bP
bB:
	gw = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gw)
	gx = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto bC
z:
	if by != 0 {
		goto bQ
	}
bR:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gS {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	switch bz {
	case 0, 9:
		bA = 0
		goto bS
	default:
	}
	Fn23843(m, bz, l0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	bA = 1
bS:
	if bA != 0 {
		goto bT
	}
bU:
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gX {
		goto b
	}
	gY = m.G0
	Z = gY - 16
	m.G0 = Z
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch gZ {
	case 0, 2:
		bB = 0
		goto B
	case 1:
		goto bV
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = j + 32
	by = 1
	goto z
bD:
	gN = Fn26628(m, l0, 23913362, 0, -1)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 23913362
	goto f
bJ:
	gL = Fn26628(m, l0, 23913588, 0, -1)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 23913588
	goto f
bI:
	gJ = Fn26628(m, l0, 23913550, 0, -1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 23913550
	goto f
bH:
	gH = Fn26628(m, l0, 23913514, 0, -1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 23913514
	goto f
bG:
	gF = Fn26628(m, l0, 23913474, 0, -1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 23913474
	goto f
bF:
	gD = Fn26628(m, l0, 23913432, 0, -1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23913432
	goto f
bE:
	gB = Fn26628(m, l0, 23913398, 0, -1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 23913398
	goto f
bQ:
	gP = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gP)
	gQ = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto bR
bT:
	gU = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gU)
	gV = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto bU
B:
	m.G0 = Z + 16
	if bB != 0 {
		goto bW
	}
bX:
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g5 {
		goto b
	}
	g6 = m.G0
	aa = g6 - 16
	m.G0 = aa
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	bC = g7 | g8
	if bC != 0 {
		goto bY
	}
bZ:
	m.G0 = aa + 16
	if bC != 0 {
		goto b0
	}
b1:
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hE {
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hF != -2 {
		goto b2
	}
	hG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+164)))
	if 0 < hG {
		goto b3
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if hH != 0 {
		goto b4
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if hI != 0 {
		goto b5
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bI < 0 {
		goto b6
	}
	ae = bI >> 5
b7:
	if ae <= 0 {
		goto b
	}
	v = ae - 1
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if v != 0 {
		goto C
	}
	if w&1 == 0 {
		goto C
	}
	Fn26679(m, l0)
	a = m.M
b8:
	goto b
bV:
	g0 = Fn26628(m, l0, 23913962, 0, -1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 23913962
	bB = 1
	goto B
bW:
	g2 = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(g2)
	g3 = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bX
bY:
	g9 = Fn26628(m, l0, 23914522, 0, -1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 23914522
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	hb = m.G0
	n = hb - 128
	m.G0 = n
	b = n - -64
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ab)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23908372
	if bE != 0 {
		goto b9
	}
	Fn23564(m, b, 1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
ca:
	hj = m.G0
	ad = hj - 16
	m.G0 = ad
	hk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if hk == 0 {
		goto D
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hm = Fn25721(m, hl, bD, b+8)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ho = Fn25721(m, hn, bD, b+32)
	a = m.M
	if (hm|ho)&255 != 0 {
		goto D
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hr = Fn25721(m, hp, hq, ad+12)
	a = m.M
D:
	m.G0 = ad + 16
	Fn23571(m, b)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	Fn23574(m, n, b)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bF = 0
	hu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bG < bF {
		goto cb
	}
	bH = bG >> 5
cc:
	hv = Fn26686(m, l0, n, bF, bH)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = Fn26647(m, n)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
cd:
	hz = Fn23530(m, b)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	m.G0 = n + 128
	goto bZ
b9:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if hc == 1 {
		goto ce
	}
cf:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ac)
	Fn23548(m, b, bE, l2)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hh <= 0 {
		goto ca
	}
	goto cd
ce:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25407(m, hd)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(hf)
	goto cf
cb:
	bH = hu
	goto cc
b0:
	hB = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(hB)
	hC = Fn26628(m, l0, d+16, 0, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b3:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b4:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b6:
	ae = hJ
	goto b7
C:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w < 0 {
		goto cg
	}
	bJ = w >> 5
ch:
	if uint32(v) < uint32(bJ) {
		goto ci
	}
cj:
	goto b8
cg:
	bJ = hK
	goto ch
ci:
	if v <= 1023 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	hM = w | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(hM)
cl:
	goto cj
ck:
	hL = w&31 | v<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(hL)
	goto cl
}
func Fn24300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b1, h7, eD, b, h8, eE, eF, d, c, b2, b3, c3, h9, eG, J, eH int32
	var eI, ia, eJ, ib, ic, eK, aN, Q, c4, c5, id, aO, ie, b4, f, aP int32
	var bu, b5, eL, eM, aQ, ig, eN, ih, ii, eO, b6, R, aj, ij, eP, eQ int32
	var c6, eR, eS, c7, c8, c9, ik, eT, eU, eV, il, s, ak, da, eW, b7 int32
	var D, db, im, eX, K, eY, eZ, in, e0, io, ip, e1, aR, S, dc, iq int32
	var aS, ir, b8, g, aT, bv, b9, e2, e3, aU, is, e4, it, iu, e5, ca int32
	var T, al, iv, e6, e7, dd, e8, e9, de, df, dg, iw, fa, fb, fc, ix int32
	var t, am, dh, fd, cb, U, di, fe, ff, fg, fh, fi, bw, cc, cd, ce int32
	var dj, iy, fj, V, iz, fk, iA, iB, fl, aV, dk, fm, an, fn, dl, dm int32
	var iC, aW, iD, cf, h, aX, bx, cg, fo, fp, aY, iE, fq, iF, iG, fr int32
	var ch, W, ao, iH, fs, ft, dn, fu, fv, do, dp, dq, iI, fw, fx, fy int32
	var iJ, u, E, dr, fz, ds, fA, dt, i, du, iK, fB, X, iL, fC, iM int32
	var iN, fD, aZ, dv, fE, ap, fF, dw, iO, a0, iP, ci, j, a1, by, cj int32
	var fG, fH, a2, iQ, fI, iR, iS, fJ, ck, Y, aq, iT, fK, fL, dx, fM int32
	var fN, dy, dz, dA, iU, fO, fP, fQ, iV, v, F, dB, fR, dC, fS, dD int32
	var w, dE, fT, fU, fV, fW, fX, cl, cm, cn, co, cp, iW, bz, dF, fY int32
	var fZ, ar, iX, iY, f0, bA, a3, dG, dH, iZ, a4, i0, cq, k, a5, bB int32
	var cr, f1, f2, a6, i1, f3, i2, i3, f4, cs, Z, as, i4, f5, f6, dI int32
	var f7, f8, dJ, dK, dL, i5, f9, ga, gb, i6, x, aa, ct, bC, at, cu int32
	var gc, dM, gd, ge, dN, bD, bE, cv, G, au, i7, bF, dO, gf, gg, av int32
	var i8, i9, gh, bG, a7, dP, ja, a8, jb, cw, l, a9, bH, cx, gi, gj int32
	var ba, jc, gk, jd, je, gl, cy, ab, aw, jf, gm, gn, dQ, gp, gq, dR int32
	var dS, dT, jg, gr, gs, gt, jh, y, ac, cz, bI, ax, cA, gu, dU, gv int32
	var gw, dV, bJ, bK, cB, ay, ad, dW, gx, dX, dY, gy, gz, gA, bb, ji int32
	var dZ, d0, d1, cC, cD, cE, cF, cG, jj, bL, d2, gB, gC, az, jk, jl int32
	var gD, bM, bc, d3, d4, jm, bd, jn, cH, n, be, bN, cI, gE, gF, bf int32
	var jo, gG, jp, jq, gH, cJ, ae, aA, jr, gI, gJ, d5, gK, gL, d6, d7 int32
	var d8, js, gM, gN, gO, jt, z, aB, gP, cK, L, bO, gQ, gR, gS, gT int32
	var gU, gV, d9, gW, ea, r, N, ju, bP, eb, gX, gY, aC, jv, jw, gZ int32
	var bQ, bg, ec, jx, bh, jy, cL, o, bi, bR, cM, g0, g1, bj, jz, g2 int32
	var jA, jB, g3, cN, af, aD, jC, g4, g5, ed, g6, g7, ee, ef, eg, jD int32
	var g8, g9, ha, jE, A, aE, hb, cO, O, bS, hc, hd, he, hf, hg, hh int32
	var eh, hi, ei, P, H, ej, hj, bT, bU, hk, hl, hm, hn, ho, hp, cP int32
	var cQ, cR, cS, cT, jF, bV, ek, hq, hr, aF, jG, jH, hs, bW, bk, el int32
	var em, jI, bl, jJ, cU, p, bm, bX, cV, ht, hu, bn, jK, hv, jL, jM int32
	var hw, cW, ag, aG, jN, hx, hy, en, hz, hA, eo, ep, eq, jO, hB, hC int32
	var hD, jP, B, bo, hE, er, aH, cX, hF, hG, hH, es, hI, et, aI, I int32
	var jQ, bY, eu, hJ, hK, aJ, jR, jS, hL, bZ, bp, ev, jT, bq, jU, cY int32
	var q, br, b0, cZ, hM, hN, bs, jV, hO, jW, jX, hP, c0, ah, aK, jY int32
	var hQ, hR, ew, hS, hT, ex, ey, ez, jZ, hU, hV, hW, j0, C, bt, hX int32
	var eA, aL, c1, hY, hZ, h0, eB, h1, eC, ai, aM, c2, h2, h3, h4, h5 int32
	var h6, e int32
	_ = ji
	b1 = 0
	h7 = m.G0
	eD = 16
	b = h7 - eD
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	eE = l2 & 2
	eF = l2 & 65535
	d = int32(uint32(l2) >> (uint(eD) % 32))
	c = l0 + h8<<1
	b2 = b1
	b3 = b1
Z:
	if b2 != 0 {
		D = b2
		goto z
	}
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c3 == h9 {
		goto bo
	}
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3 + eG
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l3+c3<<(uint(eG)%32)))))
	if uint32(J) <= 383 {
		goto bp
	}
	eJ = base.B2i32(J&65472 != 8192)
	if eJ == 0 {
		goto bq
	}
	if eJ == 0 {
		goto br
	}
	if J == 65534 {
		Q = 3
		goto aa
	}
	if J == 65535 {
		goto bs
	}
	eK = 1
bt:
	aN = eK
H:
	if uint32(aN) < 4096 {
		Q = aN
		goto aa
	}
	D = aN & 64512
z:
	if b3 != 0 {
		U = b3
		goto A
	}
bu:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	im = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if db == im {
		goto bv
	}
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = db + eX
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l5+db<<(uint(eX)%32)))))
	if uint32(K) <= 383 {
		goto bw
	}
	e0 = base.B2i32(K&65472 != 8192)
	if e0 == 0 {
		goto bx
	}
	if e0 == 0 {
		goto by
	}
	if K == 65534 {
		S = 3
		goto ab
	}
	if K == 65535 {
		goto bz
	}
	e1 = 1
bA:
	aR = e1
I:
	if uint32(aR) < 4096 {
		S = aR
		goto ab
	}
	U = aR & 64512
A:
	if D == U {
		goto bB
	}
	fe = 65535
	ff = D & fe
	fg = U & fe
	if ff != fg {
		goto bC
	}
	if D == 2 {
		goto ac
	}
	fi = 16
	b2 = int32(uint32(D) >> (uint(fi) % 32))
	b3 = int32(uint32(U) >> (uint(fi) % 32))
	goto Z
a:
	m.G0 = b + 16
	return e
bD:
	bw = l2 & 61440
	if bw == 0 {
		goto J
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = cc
	ce = cc
ad:
	if cd != 0 {
		i = cd
		goto l
	}
ae:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dj == iy {
		goto bE
	}
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj + fj
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l3+dj<<(uint(fj)%32)))))
	if uint32(V) <= 383 {
		goto bF
	}
	fk = base.B2i32(V&65472 != 8192)
	if fk == 0 {
		goto bG
	}
	if fk == 0 {
		goto bH
	}
	if V == 65534 {
		an = 3
		goto af
	}
	if V == 65535 {
		goto bI
	}
	fl = 1
bJ:
	aV = fl
K:
	if uint32(aV) < 4096 {
		an = aV
		goto af
	}
	dk = aV & 992
	if uint32(dk) < 384 {
		goto bK
	}
	fm = dk<<16 + 2097344
bL:
	i = fm
l:
	if ce != 0 {
		w = ce
		goto m
	}
ag:
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if du == iK {
		goto bM
	}
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = du + fB
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l5+du<<(uint(fB)%32)))))
	if uint32(X) <= 383 {
		goto bN
	}
	fC = base.B2i32(X&65472 != 8192)
	if fC == 0 {
		goto bO
	}
	if fC == 0 {
		goto bP
	}
	if X == 65534 {
		ap = 3
		goto ah
	}
	if X == 65535 {
		goto bQ
	}
	fD = 1
bR:
	aZ = fD
L:
	if uint32(aZ) < 4096 {
		ap = aZ
		goto ah
	}
	dv = aZ & 992
	if uint32(dv) < 384 {
		goto bS
	}
	fE = dv<<16 + 2097344
bT:
	w = fE
m:
	if i == w {
		goto bU
	}
	fT = 65535
	fU = i & fT
	fV = w & fT
	if fU != fV {
		goto bV
	}
	if i == 2 {
		goto J
	}
	fW = 16
	cd = int32(uint32(i) >> (uint(fW) % 32))
	ce = int32(uint32(w) >> (uint(fW) % 32))
	goto ad
bW:
	D = b7
	goto z
bo:
	D = 2
	goto z
aa:
	if uint32(d) < uint32(Q) {
		goto bX
	}
	c4 = b + 4
	c5 = b + 12
	if uint32(Q-3072) < 4294965248 {
		s = Q
		goto b
	}
	if 2048 <= uint32(Q) {
		goto bY
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c5)))
	if J != 0 {
		goto ai
	}
	if 0 <= aO {
		goto ai
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ie - 1
	ak = 2
aj:
	if ak == 1 {
		goto bZ
	}
	da = ak & 65535
	if 4096 <= uint32(da) {
		b7 = ak & -67044352
		goto ak
	}
	if uint32(d) < uint32(da) {
		b7 = ak & -458760
		goto ak
	}
	if uint32(da) <= 3071 {
		goto b0
	}
	eW = 0
b1:
	b7 = eW
ak:
	if b7 == 0 {
		goto bn
	}
	goto bW
bp:
	eH = J << 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eH))))
	if eI != 0 {
		D = eI
		goto z
	}
	if eE == 0 {
		goto b2
	}
	if !(uint32((J-58)&65535) <= 65525) {
		e = -2
		goto a
	}
b2:
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(c+eH))))
	aN = ia
	goto H
bq:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1-15616))))
	aN = ib
	goto H
br:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1-15616))))
	aN = ic
	goto H
bs:
	eK = 64680
	goto bt
bX:
	D = Q & 4088
	goto z
b:
	ak = s
	goto aj
bY:
	id = *(*int32)(unsafe.Add(a, uint32(c+Q&1023<<1+896)))
	ak = id
	goto aj
ai:
	b4 = Q&1023 + 448
	f = *(*int32)(unsafe.Add(a, uint32(c4)))
	if f == aO {
		c7 = b4
		goto al
	}
	aP = f + 1
	if l3 != 0 {
		goto b3
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(0+f))))
	eL = base.I32_extend8_s(b5)
	if 0 <= eL {
		b6 = b5
		goto am
	}
	if uint32((eL+58)&255) < 252 {
		goto M
	}
	if aP == aO {
		goto M
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < eM {
		goto M
	}
	R = eM&255 + b5<<6 - 12416
	aj = f + 2
p:
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(c+b4<<1))))
	eP = b4
	eQ = ij
b4:
	c6 = int32(uint32(eQ)>>9) + eP
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+c6<<1))))
	eS = eR & 511
	if eS < R {
		eP = c6
		eQ = eR
		goto b4
	}
	if R != eS {
		c7 = b4
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = aj
	c7 = c6
al:
	c8 = 1
	c9 = c + c7<<(uint(c8)%32)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	eT = int32(uint32(ik) >> 9)
	if eT == c8 {
		s = c8
		goto b
	}
	eU = 2
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c9+eU))))
	if eT == eU {
		s = eV
		goto b
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(c9+4))))
	s = il<<16 | eV
	goto b
am:
	if b6 != 0 {
		goto b5
	}
	if 0 <= aO {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f
	R = -1
	aj = aP
	goto p
b3:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l3+f<<1))))
	if uint32(bu) < 384 {
		b6 = bu
		goto am
	}
	if bu&65472 == 8192 {
		goto b7
	}
	if 65533 < uint32(bu) {
		R = -1
		aj = aP
		goto p
	}
	s = 1
	goto b
b7:
	R = bu - 7808
	aj = aP
	goto p
M:
	aQ = 1
	if base.B2i32(aO <= f+2)&base.B2i32(0 <= aO) != 0 {
		s = aQ
		goto b
	}
	switch b5 - 226 {
	case 0:
		goto b8
	default:
		s = aQ
		goto b
	case 13:
		goto b9
	}
an:
	R = eO
	aj = f + 3
	goto p
b9:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if ih != 191 {
		s = aQ
		goto b
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if ii&254 != 190 {
		s = aQ
		goto b
	}
	eO = -1
	goto an
b8:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if ig != 128 {
		s = aQ
		goto b
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < eN {
		s = aQ
		goto b
	}
	eO = eN&255 | 256
	goto an
b5:
	R = b6
	aj = aP
	goto p
b6:
	R = b6
	aj = aP
	goto p
bZ:
	e = -2
	goto a
b0:
	eW = ak
	goto b1
ca:
	U = cb
	goto A
bv:
	U = 2
	goto A
ab:
	if uint32(d) < uint32(S) {
		goto cb
	}
	dc = b + 8
	if uint32(S-3072) < 4294965248 {
		t = S
		goto c
	}
	if 2048 <= uint32(S) {
		goto cc
	}
	aS = *(*int32)(unsafe.Add(a, uint32(dc)))
	if K != 0 {
		goto ao
	}
	if 0 <= aS {
		goto ao
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ir - 1
	am = 2
ap:
	if am == 1 {
		goto cd
	}
	dh = am & 65535
	if 4096 <= uint32(dh) {
		cb = am & -67044352
		goto aq
	}
	if uint32(d) < uint32(dh) {
		cb = am & -458760
		goto aq
	}
	if uint32(dh) <= 3071 {
		goto ce
	}
	fd = 0
cf:
	cb = fd
aq:
	if cb == 0 {
		goto bu
	}
	goto ca
bw:
	eY = K << 1
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eY))))
	if eZ != 0 {
		U = eZ
		goto A
	}
	if eE == 0 {
		goto cg
	}
	if !(uint32((K-58)&65535) <= 65525) {
		e = -2
		goto a
	}
cg:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(c+eY))))
	aR = in
	goto I
bx:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1-15616))))
	aR = io
	goto I
by:
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1-15616))))
	aR = ip
	goto I
bz:
	e1 = 64680
	goto bA
cb:
	U = S & 4088
	goto A
c:
	am = t
	goto ap
cc:
	iq = *(*int32)(unsafe.Add(a, uint32(c+S&1023<<1+896)))
	am = iq
	goto ap
ao:
	b8 = S&1023 + 448
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == aS {
		de = b8
		goto ar
	}
	aT = g + 1
	if l5 != 0 {
		goto ch
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(0+g))))
	e2 = base.I32_extend8_s(b9)
	if 0 <= e2 {
		ca = b9
		goto as
	}
	if uint32((e2+58)&255) < 252 {
		goto N
	}
	if aT == aS {
		goto N
	}
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	if -65 < e3 {
		goto N
	}
	T = e3&255 + b9<<6 - 12416
	al = g + 2
q:
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(c+b8<<1))))
	e6 = b8
	e7 = iv
ci:
	dd = int32(uint32(e7)>>9) + e6
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+dd<<1))))
	e9 = e8 & 511
	if e9 < T {
		e6 = dd
		e7 = e8
		goto ci
	}
	if T != e9 {
		de = b8
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	de = dd
ar:
	df = 1
	dg = c + de<<(uint(df)%32)
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	fa = int32(uint32(iw) >> 9)
	if fa == df {
		t = df
		goto c
	}
	fb = 2
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(dg+fb))))
	if fa == fb {
		t = fc
		goto c
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(dg+4))))
	t = ix<<16 | fc
	goto c
as:
	if ca != 0 {
		goto cj
	}
	if 0 <= aS {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = g
	T = -1
	al = aT
	goto q
ch:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(l5+g<<1))))
	if uint32(bv) < 384 {
		ca = bv
		goto as
	}
	if bv&65472 == 8192 {
		goto cl
	}
	if 65533 < uint32(bv) {
		T = -1
		al = aT
		goto q
	}
	t = 1
	goto c
cl:
	T = bv - 7808
	al = aT
	goto q
N:
	aU = 1
	if base.B2i32(aS <= g+2)&base.B2i32(0 <= aS) != 0 {
		t = aU
		goto c
	}
	switch b9 - 226 {
	case 0:
		goto cm
	default:
		t = aU
		goto c
	case 13:
		goto cn
	}
at:
	T = e5
	al = g + 3
	goto q
cn:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if it != 191 {
		t = aU
		goto c
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if iu&254 != 190 {
		t = aU
		goto c
	}
	e5 = -1
	goto at
cm:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if is != 128 {
		t = aU
		goto c
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -65 < e4 {
		t = aU
		goto c
	}
	e5 = e4&255 | 256
	goto at
cj:
	T = ca
	al = aT
	goto q
ck:
	T = ca
	al = aT
	goto q
cd:
	e = -2
	goto a
ce:
	fd = am
	goto cf
ac:
	goto bD
bB:
	di = 0
	if base.B2i32(D == 2) == di {
		b2 = di
		b3 = di
		goto Z
	}
	goto ac
bC:
	if uint32(ff) < uint32(fg) {
		goto co
	}
	fh = 1
cp:
	e = fh
	goto a
co:
	fh = -1
	goto cp
J:
	if l2&1024 == 0 {
		goto O
	}
	cl = 0
	cm = cl
	cn = cl
	co = cl
	cp = cl
au:
	if cm != 0 {
		G = cm
		au = co
		goto B
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bz = co
	dF = iW
cq:
	if bz == dF {
		goto cr
	}
	fY = 1
	fZ = bz + fY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l3+bz<<(uint(fY)%32)))))
	if uint32(ar) <= 383 {
		goto cs
	}
	if ar&65472 == 8192 {
		goto ct
	}
	if ar == 65534 {
		a3 = 3
		goto cu
	}
	if ar == 65535 {
		goto cv
	}
	f0 = 1
cw:
	bA = f0
av:
	if 3071 < uint32(bA) {
		at = bA
		cu = fZ
		gc = dF
		goto cx
	}
	a3 = bA
cu:
	dG = b + 4
	dH = b + 12
	if uint32(a3-3072) < 4294965248 {
		x = a3
		goto d
	}
	if 2048 <= uint32(a3) {
		goto cy
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ar != 0 {
		goto aw
	}
	if 0 <= a4 {
		goto aw
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = i0 - 1
	aa = 2
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(aa) {
		goto cz
	}
	at = aa
	cu = bC
	gc = ct
cx:
	if 4096 <= uint32(at) {
		goto cA
	}
	if uint32(at) <= uint32(d) {
		goto cB
	}
	G = 8
	au = cu
B:
	if cp != 0 {
		ay = cn
		ad = cp
		goto C
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = cn
	dO = i7
cC:
	if bF == dO {
		goto cD
	}
	gf = 1
	gg = bF + gf
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l5+bF<<(uint(gf)%32)))))
	if uint32(av) <= 383 {
		goto cE
	}
	if av&65472 == 8192 {
		goto cF
	}
	if av == 65534 {
		a7 = 3
		goto cG
	}
	if av == 65535 {
		goto cH
	}
	gh = 1
cI:
	bG = gh
ay:
	if 3071 < uint32(bG) {
		ax = bG
		cA = gg
		gu = dO
		goto cJ
	}
	a7 = bG
cG:
	dP = b + 8
	if uint32(a7-3072) < 4294965248 {
		y = a7
		goto e
	}
	if 2048 <= uint32(a7) {
		goto cK
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if av != 0 {
		goto az
	}
	if 0 <= a8 {
		goto az
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = jb - 1
	ac = 2
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(ac) {
		goto cL
	}
	ax = ac
	cA = bI
	gu = cz
cJ:
	if 4096 <= uint32(ax) {
		goto cM
	}
	if uint32(ax) <= uint32(d) {
		goto cN
	}
	ay = cA
	ad = 8
C:
	if G == ad {
		goto cO
	}
	gx = 65535
	dX = G & gx
	dY = ad & gx
	if dX != dY {
		goto cP
	}
	if G == 2 {
		goto O
	}
	gA = 16
	cm = int32(uint32(G) >> (uint(gA) % 32))
	cn = ay
	co = au
	cp = int32(uint32(ad) >> (uint(gA) % 32))
	goto au
cQ:
	if uint32(fU) < uint32(fV) {
		goto cR
	}
	fX = 1
cS:
	e = fX
	goto a
cT:
	i = E&65012704 + 2097184
	goto l
bE:
	i = 2
	goto l
af:
	fn = 192
	if uint32(d) < uint32(an) {
		i = fn
		goto l
	}
	dl = b + 4
	dm = b + 12
	if uint32(an-3072) < 4294965248 {
		u = an
		goto f
	}
	if 2048 <= uint32(an) {
		goto cU
	}
	aW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if V != 0 {
		goto aB
	}
	if 0 <= aW {
		goto aB
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = iD - 1
	E = 2
aC:
	if uint32(E) <= 65535 {
		goto cV
	}
	fA = E & 65535
	if uint32(fA) <= 4095 {
		goto cW
	}
	goto cT
bF:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(c+V<<1))))
	aV = iz
	goto K
bG:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(c+V<<1-15616))))
	aV = iA
	goto K
bH:
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(c+V<<1-15616))))
	aV = iB
	goto K
bI:
	fl = 64680
	goto bJ
bK:
	fm = dk + 32
	goto bL
f:
	E = u
	goto aC
cU:
	iC = *(*int32)(unsafe.Add(a, uint32(c+an&1023<<1+896)))
	E = iC
	goto aC
aB:
	cf = an&1023 + 448
	h = *(*int32)(unsafe.Add(a, uint32(dl)))
	if h == aW {
		do = cf
		goto aD
	}
	aX = h + 1
	if l3 != 0 {
		goto cX
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(0+h))))
	fo = base.I32_extend8_s(cg)
	if 0 <= fo {
		ch = cg
		goto aE
	}
	if uint32((fo+58)&255) < 252 {
		goto P
	}
	if aX == aW {
		goto P
	}
	fp = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	if -65 < fp {
		goto P
	}
	W = fp&255 + cg<<6 - 12416
	ao = h + 2
r:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(c+cf<<1))))
	fs = cf
	ft = iH
cY:
	dn = int32(uint32(ft)>>9) + fs
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+dn<<1))))
	fv = fu & 511
	if fv < W {
		fs = dn
		ft = fu
		goto cY
	}
	if W != fv {
		do = cf
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ao
	do = dn
aD:
	dp = 1
	dq = c + do<<(uint(dp)%32)
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fw = int32(uint32(iI) >> 9)
	if fw == dp {
		u = dp
		goto f
	}
	fx = 2
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(dq+fx))))
	if fw == fx {
		u = fy
		goto f
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(dq+4))))
	u = iJ<<16 | fy
	goto f
aE:
	if ch != 0 {
		goto cZ
	}
	if 0 <= aW {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = h
	W = -1
	ao = aX
	goto r
cX:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l3+h<<1))))
	if uint32(bx) < 384 {
		ch = bx
		goto aE
	}
	if bx&65472 == 8192 {
		goto c1
	}
	if 65533 < uint32(bx) {
		W = -1
		ao = aX
		goto r
	}
	u = 1
	goto f
c1:
	W = bx - 7808
	ao = aX
	goto r
P:
	aY = 1
	if base.B2i32(aW <= h+2)&base.B2i32(0 <= aW) != 0 {
		u = aY
		goto f
	}
	switch cg - 226 {
	case 0:
		goto c2
	default:
		u = aY
		goto f
	case 13:
		goto c3
	}
aF:
	W = fr
	ao = h + 3
	goto r
c3:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if iF != 191 {
		u = aY
		goto f
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if iG&254 != 190 {
		u = aY
		goto f
	}
	fr = -1
	goto aF
c2:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if iE != 128 {
		u = aY
		goto f
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	if -65 < fq {
		u = aY
		goto f
	}
	fr = fq&255 | 256
	goto aF
cZ:
	W = ch
	ao = aX
	goto r
c0:
	W = ch
	ao = aX
	goto r
cV:
	if 4096 <= uint32(E) {
		goto c4
	}
	if uint32(d) < uint32(E) {
		i = fn
		goto l
	}
	if uint32(E) <= 3071 {
		goto c5
	}
	ds = 0
c6:
	if ds == 0 {
		goto ae
	}
	i = ds
	goto l
c4:
	dr = E & 992
	if uint32(dr) < 384 {
		goto c7
	}
	fz = dr<<16 + 2097344
c8:
	i = fz
	goto l
c7:
	fz = dr + 32
	goto c8
c5:
	ds = E
	goto c6
cW:
	if uint32(d) < uint32(fA) {
		goto c9
	}
	dt = 0
da:
	if dt == 0 {
		goto ae
	}
	i = dt
	goto l
c9:
	dt = 12583104
	goto da
db:
	w = F&65012704 + 2097184
	goto m
bM:
	w = 2
	goto m
ah:
	fF = 192
	if uint32(d) < uint32(ap) {
		w = fF
		goto m
	}
	dw = b + 8
	if uint32(ap-3072) < 4294965248 {
		v = ap
		goto g
	}
	if 2048 <= uint32(ap) {
		goto dc
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if X != 0 {
		goto aG
	}
	if 0 <= a0 {
		goto aG
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = iP - 1
	F = 2
aH:
	if uint32(F) <= 65535 {
		goto dd
	}
	fS = F & 65535
	if uint32(fS) <= 4095 {
		goto de
	}
	goto db
bN:
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(c+X<<1))))
	aZ = iL
	goto L
bO:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(c+X<<1-15616))))
	aZ = iM
	goto L
bP:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(c+X<<1-15616))))
	aZ = iN
	goto L
bQ:
	fD = 64680
	goto bR
bS:
	fE = dv + 32
	goto bT
g:
	F = v
	goto aH
dc:
	iO = *(*int32)(unsafe.Add(a, uint32(c+ap&1023<<1+896)))
	F = iO
	goto aH
aG:
	ci = ap&1023 + 448
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == a0 {
		dy = ci
		goto aI
	}
	a1 = j + 1
	if l5 != 0 {
		goto df
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(0+j))))
	fG = base.I32_extend8_s(cj)
	if 0 <= fG {
		ck = cj
		goto aJ
	}
	if uint32((fG+58)&255) < 252 {
		goto Q
	}
	if a1 == a0 {
		goto Q
	}
	fH = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	if -65 < fH {
		goto Q
	}
	Y = fH&255 + cj<<6 - 12416
	aq = j + 2
s:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(c+ci<<1))))
	fK = ci
	fL = iT
dg:
	dx = int32(uint32(fL)>>9) + fK
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(c+dx<<1))))
	fN = fM & 511
	if fN < Y {
		fK = dx
		fL = fM
		goto dg
	}
	if Y != fN {
		dy = ci
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	dy = dx
aI:
	dz = 1
	dA = c + dy<<(uint(dz)%32)
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	fO = int32(uint32(iU) >> 9)
	if fO == dz {
		v = dz
		goto g
	}
	fP = 2
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(dA+fP))))
	if fO == fP {
		v = fQ
		goto g
	}
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(dA+4))))
	v = iV<<16 | fQ
	goto g
aJ:
	if ck != 0 {
		goto dh
	}
	if 0 <= a0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = j
	Y = -1
	aq = a1
	goto s
df:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l5+j<<1))))
	if uint32(by) < 384 {
		ck = by
		goto aJ
	}
	if by&65472 == 8192 {
		goto dj
	}
	if 65533 < uint32(by) {
		Y = -1
		aq = a1
		goto s
	}
	v = 1
	goto g
dj:
	Y = by - 7808
	aq = a1
	goto s
Q:
	a2 = 1
	if base.B2i32(a0 <= j+2)&base.B2i32(0 <= a0) != 0 {
		v = a2
		goto g
	}
	switch cj - 226 {
	case 0:
		goto dk
	default:
		v = a2
		goto g
	case 13:
		goto dl
	}
aK:
	Y = fJ
	aq = j + 3
	goto s
dl:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if iR != 191 {
		v = a2
		goto g
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if iS&254 != 190 {
		v = a2
		goto g
	}
	fJ = -1
	goto aK
dk:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if iQ != 128 {
		v = a2
		goto g
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(j+2))))
	if -65 < fI {
		v = a2
		goto g
	}
	fJ = fI&255 | 256
	goto aK
dh:
	Y = ck
	aq = a1
	goto s
di:
	Y = ck
	aq = a1
	goto s
dd:
	if 4096 <= uint32(F) {
		goto dm
	}
	if uint32(d) < uint32(F) {
		w = fF
		goto m
	}
	if uint32(F) <= 3071 {
		goto dn
	}
	dC = 0
do:
	if dC == 0 {
		goto ag
	}
	w = dC
	goto m
dm:
	dB = F & 992
	if uint32(dB) < 384 {
		goto dp
	}
	fR = dB<<16 + 2097344
dq:
	w = fR
	goto m
dp:
	fR = dB + 32
	goto dq
dn:
	dC = F
	goto do
de:
	if uint32(d) < uint32(fS) {
		goto dr
	}
	dD = 0
ds:
	if dD == 0 {
		goto ag
	}
	w = dD
	goto m
dr:
	dD = 12583104
	goto ds
bU:
	dE = 0
	if base.B2i32(i == 2) == dE {
		cd = dE
		ce = dE
		goto ad
	}
	goto J
bV:
	if l2&2048 == 0 {
		goto cQ
	}
	e = -2
	goto a
cR:
	fX = -1
	goto cS
O:
	if uint32(eF) < 8192 {
		goto dt
	}
	bb = l2 & 1536
	ji = base.B2i32(bb == 512)
	if bb == 512 {
		goto du
	}
	dZ = 32
dv:
	if bb == 512 {
		goto dw
	}
	d0 = 458759
dx:
	if bb == 512 {
		goto dy
	}
	d1 = 2097184
dz:
	cC = 0
	cD = cC
	cE = cC
	cF = cC
	cG = cC
aL:
	if cD != 0 {
		r = cD
		N = cF
		goto n
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = cF
	d2 = jj
dA:
	if bL == d2 {
		goto dB
	}
	gB = 1
	gC = bL + gB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gC
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l3+bL<<(uint(gB)%32)))))
	if uint32(az) <= 383 {
		goto dC
	}
	if az&65472 == 8192 {
		goto dD
	}
	if az == 65534 {
		bc = 3
		goto dE
	}
	if az == 65535 {
		goto dF
	}
	gD = 1
dG:
	bM = gD
aM:
	if 3071 < uint32(bM) {
		L = bM
		bO = gC
		gQ = d2
		goto dH
	}
	bc = bM
dE:
	d3 = b + 4
	d4 = b + 12
	if uint32(bc-3072) < 4294965248 {
		z = bc
		goto h
	}
	if 2048 <= uint32(bc) {
		goto dI
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d4)))
	if az != 0 {
		goto aN
	}
	if 0 <= bd {
		goto aN
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = jn - 1
	aB = 2
aO:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(aB) {
		goto dJ
	}
	L = aB
	bO = cK
	gQ = gP
dH:
	if 4096 <= uint32(L) {
		goto dK
	}
	if uint32(L) <= uint32(d) {
		goto dL
	}
	r = L&7 | dZ
	N = bO
n:
	if cG != 0 {
		P = cE
		H = cG
		goto o
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = cE
	eb = ju
dM:
	if bP == eb {
		goto dN
	}
	gX = 1
	gY = bP + gX
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l5+bP<<(uint(gX)%32)))))
	if uint32(aC) <= 383 {
		goto dO
	}
	if aC&65472 == 8192 {
		goto dP
	}
	if aC == 65534 {
		bg = 3
		goto dQ
	}
	if aC == 65535 {
		goto dR
	}
	gZ = 1
dS:
	bQ = gZ
aP:
	if 3071 < uint32(bQ) {
		O = bQ
		bS = gY
		hc = eb
		goto dT
	}
	bg = bQ
dQ:
	ec = b + 8
	if uint32(bg-3072) < 4294965248 {
		A = bg
		goto i
	}
	if 2048 <= uint32(bg) {
		goto dU
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if aC != 0 {
		goto aQ
	}
	if 0 <= bh {
		goto aQ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = jy - 1
	aE = 2
aR:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(aE) {
		goto dV
	}
	O = aE
	bS = cO
	hc = hb
dT:
	if 4096 <= uint32(O) {
		goto dW
	}
	if uint32(O) <= uint32(d) {
		goto dX
	}
	P = bS
	H = O&7 | dZ
o:
	if r == H {
		goto dY
	}
	hj = 65535
	bT = r & hj
	bU = H & hj
	if bT != bU {
		goto dZ
	}
	if r == 2 {
		goto aS
	}
	hp = 16
	cD = int32(uint32(r) >> (uint(hp) % 32))
	cE = P
	cF = N
	cG = int32(uint32(H) >> (uint(hp) % 32))
	goto aL
d0:
	G = bD
	au = bE
	goto B
cr:
	G = 2
	au = bz
	goto B
F:
	if bD == 0 {
		bz = bE
		dF = cv
		goto cq
	}
	goto d0
R:
	bD = dN
	bE = cu
	cv = gc
	goto F
cB:
	if uint32(at) <= 3071 {
		goto d1
	}
	ge = 0
d2:
	dN = ge
	goto R
cz:
	gd = aa & 65535
	if 4096 <= uint32(gd) {
		goto d3
	}
	if uint32(gd) <= uint32(d) {
		bD = 0
		bE = bC
		cv = ct
		goto F
	}
	G = 524296
	au = bC
	goto B
cs:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(c+ar<<1))))
	bA = iX
	goto av
ct:
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(c+ar<<1-15616))))
	bA = iY
	goto av
cv:
	f0 = 64680
	goto cw
d:
	aa = x
	goto ax
cy:
	iZ = *(*int32)(unsafe.Add(a, uint32(c+a3&1023<<1+896)))
	aa = iZ
	goto ax
aw:
	cq = a3&1023 + 448
	k = *(*int32)(unsafe.Add(a, uint32(dG)))
	if k == a4 {
		dJ = cq
		goto aT
	}
	a5 = k + 1
	if l3 != 0 {
		goto d4
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(0+k))))
	f1 = base.I32_extend8_s(cr)
	if 0 <= f1 {
		cs = cr
		goto aU
	}
	if uint32((f1+58)&255) < 252 {
		goto S
	}
	if a5 == a4 {
		goto S
	}
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	if -65 < f2 {
		goto S
	}
	Z = f2&255 + cr<<6 - 12416
	as = k + 2
t:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+cq<<1))))
	f5 = cq
	f6 = i4
d5:
	dI = int32(uint32(f6)>>9) + f5
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+dI<<1))))
	f8 = f7 & 511
	if f8 < Z {
		f5 = dI
		f6 = f7
		goto d5
	}
	if Z != f8 {
		dJ = cq
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = as
	dJ = dI
aT:
	dK = 1
	dL = c + dJ<<(uint(dK)%32)
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	f9 = int32(uint32(i5) >> 9)
	if f9 == dK {
		x = dK
		goto d
	}
	ga = 2
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(dL+ga))))
	if f9 == ga {
		x = gb
		goto d
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(dL+4))))
	x = i6<<16 | gb
	goto d
aU:
	if cs != 0 {
		goto d6
	}
	if 0 <= a4 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = k
	Z = -1
	as = a5
	goto t
d4:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l3+k<<1))))
	if uint32(bB) < 384 {
		cs = bB
		goto aU
	}
	if bB&65472 == 8192 {
		goto d8
	}
	if 65533 < uint32(bB) {
		Z = -1
		as = a5
		goto t
	}
	x = 1
	goto d
d8:
	Z = bB - 7808
	as = a5
	goto t
S:
	a6 = 1
	if base.B2i32(a4 <= k+2)&base.B2i32(0 <= a4) != 0 {
		x = a6
		goto d
	}
	switch cr - 226 {
	case 0:
		goto d9
	default:
		x = a6
		goto d
	case 13:
		goto ea
	}
aV:
	Z = f4
	as = k + 3
	goto t
ea:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if i2 != 191 {
		x = a6
		goto d
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if i3&254 != 190 {
		x = a6
		goto d
	}
	f4 = -1
	goto aV
d9:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if i1 != 128 {
		x = a6
		goto d
	}
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	if -65 < f3 {
		x = a6
		goto d
	}
	f4 = f3&255 | 256
	goto aV
d6:
	Z = cs
	as = a5
	goto t
d7:
	Z = cs
	as = a5
	goto t
cA:
	dM = at & 24
	if bw == 0 {
		dN = dM
		goto R
	}
	if uint32(at&896) < 384 {
		dN = dM
		goto R
	}
	G = dM | 524288
	au = cu
	goto B
d3:
	if bw != 0 {
		goto eb
	}
	if !(67108863 < uint32(aa)) {
		bD = aa & 24
		bE = bC
		cv = ct
		goto F
	}
eb:
	bD = aa & 1572888
	bE = bC
	cv = ct
	goto F
d1:
	ge = at
	goto d2
ec:
	ay = bJ
	ad = bK
	goto C
cD:
	ay = bF
	ad = 2
	goto C
G:
	if bK == 0 {
		bF = bJ
		dO = cB
		goto cC
	}
	goto ec
T:
	bJ = cA
	bK = dV
	cB = gu
	goto G
cN:
	if uint32(ax) <= 3071 {
		goto ed
	}
	gw = 0
ee:
	dV = gw
	goto T
cL:
	gv = ac & 65535
	if 4096 <= uint32(gv) {
		goto ef
	}
	if uint32(gv) <= uint32(d) {
		bJ = bI
		bK = 0
		cB = cz
		goto G
	}
	ay = bI
	ad = 524296
	goto C
cE:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+av<<1))))
	bG = i8
	goto ay
cF:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+av<<1-15616))))
	bG = i9
	goto ay
cH:
	gh = 64680
	goto cI
e:
	ac = y
	goto aA
cK:
	ja = *(*int32)(unsafe.Add(a, uint32(c+a7&1023<<1+896)))
	ac = ja
	goto aA
az:
	cw = a7&1023 + 448
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == a8 {
		dR = cw
		goto aW
	}
	a9 = l + 1
	if l5 != 0 {
		goto eg
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(0+l))))
	gi = base.I32_extend8_s(cx)
	if 0 <= gi {
		cy = cx
		goto aX
	}
	if uint32((gi+58)&255) < 252 {
		goto U
	}
	if a9 == a8 {
		goto U
	}
	gj = int32(*(*int8)(unsafe.Add(a, uint32(l+1))))
	if -65 < gj {
		goto U
	}
	ab = gj&255 + cx<<6 - 12416
	aw = l + 2
u:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(c+cw<<1))))
	gm = cw
	gn = jf
eh:
	dQ = int32(uint32(gn)>>9) + gm
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+dQ<<1))))
	gq = gp & 511
	if gq < ab {
		gm = dQ
		gn = gp
		goto eh
	}
	if ab != gq {
		dR = cw
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	dR = dQ
aW:
	dS = 1
	dT = c + dR<<(uint(dS)%32)
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	gr = int32(uint32(jg) >> 9)
	if gr == dS {
		y = dS
		goto e
	}
	gs = 2
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(dT+gs))))
	if gr == gs {
		y = gt
		goto e
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(dT+4))))
	y = jh<<16 | gt
	goto e
aX:
	if cy != 0 {
		goto ei
	}
	if 0 <= a8 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = l
	ab = -1
	aw = a9
	goto u
eg:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l5+l<<1))))
	if uint32(bH) < 384 {
		cy = bH
		goto aX
	}
	if bH&65472 == 8192 {
		goto ek
	}
	if 65533 < uint32(bH) {
		ab = -1
		aw = a9
		goto u
	}
	y = 1
	goto e
ek:
	ab = bH - 7808
	aw = a9
	goto u
U:
	ba = 1
	if base.B2i32(a8 <= l+2)&base.B2i32(0 <= a8) != 0 {
		y = ba
		goto e
	}
	switch cx - 226 {
	case 0:
		goto el
	default:
		y = ba
		goto e
	case 13:
		goto em
	}
aY:
	ab = gl
	aw = l + 3
	goto u
em:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if jd != 191 {
		y = ba
		goto e
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if je&254 != 190 {
		y = ba
		goto e
	}
	gl = -1
	goto aY
el:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if jc != 128 {
		y = ba
		goto e
	}
	gk = int32(*(*int8)(unsafe.Add(a, uint32(l+2))))
	if -65 < gk {
		y = ba
		goto e
	}
	gl = gk&255 | 256
	goto aY
ei:
	ab = cy
	aw = a9
	goto u
ej:
	ab = cy
	aw = a9
	goto u
cM:
	dU = ax & 24
	if bw == 0 {
		dV = dU
		goto T
	}
	if uint32(ax&896) < 384 {
		dV = dU
		goto T
	}
	ay = cA
	ad = dU | 524288
	goto C
ef:
	if bw != 0 {
		goto en
	}
	if !(67108863 < uint32(ac)) {
		bJ = bI
		bK = ac & 24
		cB = cz
		goto G
	}
en:
	bJ = bI
	bK = ac & 1572888
	cB = cz
	goto G
ed:
	gw = ax
	goto ee
cO:
	dW = 0
	if base.B2i32(G == 2) == dW {
		cm = dW
		cn = ay
		co = au
		cp = dW
		goto au
	}
	goto O
cP:
	if l2&256 == 0 {
		goto eo
	}
	if uint32(dX) < uint32(dY) {
		goto ep
	}
	gz = -1
eq:
	e = gz
	goto a
eo:
	if uint32(dX) < uint32(dY) {
		goto er
	}
	gy = 1
es:
	e = gy
	goto a
er:
	gy = -1
	goto es
ep:
	gz = 1
	goto eq
dt:
	e = 0
	goto a
du:
	dZ = 40
	goto dv
dw:
	d0 = 2031647
	goto dx
dy:
	d1 = 2621480
	goto dz
et:
	if uint32(eF) < 12288 {
		goto eu
	}
	cP = 0
	cQ = cP
	cR = cP
	cS = cP
	cT = cP
aZ:
	if cT != 0 {
		aI = cQ
		I = cT
		goto D
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bV = cQ
	ek = jF
ev:
	if bV == ek {
		goto ew
	}
	hq = 1
	hr = bV + hq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hr
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l3+bV<<(uint(hq)%32)))))
	if uint32(aF) <= 383 {
		goto ex
	}
	if aF&65472 == 8192 {
		goto ey
	}
	if aF == 65534 {
		bk = 3
		goto ez
	}
	if aF == 65535 {
		goto eA
	}
	hs = 1
eB:
	bW = hs
a0:
	if 3071 < uint32(bW) {
		aH = bW
		cX = hr
		hF = ek
		goto eC
	}
	bk = bW
ez:
	el = b + 4
	em = b + 12
	if uint32(bk-3072) < 4294965248 {
		B = bk
		goto j
	}
	if 2048 <= uint32(bk) {
		goto eD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(em)))
	if aF != 0 {
		goto a1
	}
	if 0 <= bl {
		goto a1
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = jJ - 1
	bo = 2
a2:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(bo) {
		goto eE
	}
	aH = bo
	cX = er
	hF = hE
eC:
	if 4096 <= uint32(aH) {
		goto eF
	}
	if uint32(aH) <= uint32(d) {
		goto eG
	}
	aI = cX
	I = 64512
D:
	if cR != 0 {
		ai = cR
		aM = cS
		goto E
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = cS
	eu = jQ
eH:
	if bY == eu {
		goto eI
	}
	hJ = 1
	hK = bY + hJ
	*(*int32)(unsafe.Add(a, uint32(b))) = hK
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l5+bY<<(uint(hJ)%32)))))
	if uint32(aJ) <= 383 {
		goto eJ
	}
	if aJ&65472 == 8192 {
		goto eK
	}
	if aJ == 65534 {
		bp = 3
		goto eL
	}
	if aJ == 65535 {
		goto eM
	}
	hL = 1
eN:
	bZ = hL
a3:
	if 3071 < uint32(bZ) {
		aL = bZ
		c1 = hK
		hY = eu
		goto eO
	}
	bp = bZ
eL:
	ev = b + 8
	if uint32(bp-3072) < 4294965248 {
		C = bp
		goto k
	}
	if 2048 <= uint32(bp) {
		goto eP
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ev)))
	if aJ != 0 {
		goto a4
	}
	if 0 <= bq {
		goto a4
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = jU - 1
	bt = 2
a5:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(bt) {
		goto eQ
	}
	aL = bt
	c1 = eA
	hY = hX
eO:
	if 4096 <= uint32(aL) {
		goto eR
	}
	if uint32(aL) <= uint32(d) {
		goto eS
	}
	ai = 64512
	aM = c1
E:
	if ai == I {
		goto eT
	}
	h2 = 65535
	h3 = I & h2
	h4 = ai & h2
	if h3 != h4 {
		goto eU
	}
	if I == 2 {
		goto a6
	}
	h6 = 16
	cQ = aI
	cR = int32(uint32(ai) >> (uint(h6) % 32))
	cS = aM
	cT = int32(uint32(I) >> (uint(h6) % 32))
	goto aZ
eV:
	r = ea
	N = d9
	goto n
dB:
	r = 2
	N = bL
	goto n
a7:
	if ea == 0 {
		bL = d9
		d2 = gW
		goto dA
	}
	goto eV
dL:
	if uint32(L) <= 3071 {
		goto eW
	}
	gV = 0
eX:
	d9 = bO
	gW = gQ
	ea = gV
	goto a7
dJ:
	gU = aB & 65535
	if 4096 <= uint32(gU) {
		goto eY
	}
	if uint32(gU) <= uint32(d) {
		d9 = cK
		gW = gP
		ea = 0
		goto a7
	}
	r = aB&458759 | d1
	N = cK
	goto n
dC:
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(c+az<<1))))
	bM = jk
	goto aM
dD:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(c+az<<1-15616))))
	bM = jl
	goto aM
dF:
	gD = 64680
	goto dG
h:
	aB = z
	goto aO
dI:
	jm = *(*int32)(unsafe.Add(a, uint32(c+bc&1023<<1+896)))
	aB = jm
	goto aO
aN:
	cH = bc&1023 + 448
	n = *(*int32)(unsafe.Add(a, uint32(d3)))
	if n == bd {
		d6 = cH
		goto a8
	}
	be = n + 1
	if l3 != 0 {
		goto eZ
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(0+n))))
	gE = base.I32_extend8_s(cI)
	if 0 <= gE {
		cJ = cI
		goto a9
	}
	if uint32((gE+58)&255) < 252 {
		goto V
	}
	if be == bd {
		goto V
	}
	gF = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	if -65 < gF {
		goto V
	}
	ae = gF&255 + cI<<6 - 12416
	aA = n + 2
v:
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(c+cH<<1))))
	gI = cH
	gJ = jr
e0:
	d5 = int32(uint32(gJ)>>9) + gI
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d5<<1))))
	gL = gK & 511
	if gL < ae {
		gI = d5
		gJ = gK
		goto e0
	}
	if ae != gL {
		d6 = cH
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = aA
	d6 = d5
a8:
	d7 = 1
	d8 = c + d6<<(uint(d7)%32)
	js = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	gM = int32(uint32(js) >> 9)
	if gM == d7 {
		z = d7
		goto h
	}
	gN = 2
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(d8+gN))))
	if gM == gN {
		z = gO
		goto h
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(d8+4))))
	z = jt<<16 | gO
	goto h
a9:
	if cJ != 0 {
		goto e1
	}
	if 0 <= bd {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = n
	ae = -1
	aA = be
	goto v
eZ:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l3+n<<1))))
	if uint32(bN) < 384 {
		cJ = bN
		goto a9
	}
	if bN&65472 == 8192 {
		goto e3
	}
	if 65533 < uint32(bN) {
		ae = -1
		aA = be
		goto v
	}
	z = 1
	goto h
e3:
	ae = bN - 7808
	aA = be
	goto v
V:
	bf = 1
	if base.B2i32(bd <= n+2)&base.B2i32(0 <= bd) != 0 {
		z = bf
		goto h
	}
	switch cI - 226 {
	case 0:
		goto e4
	default:
		z = bf
		goto h
	case 13:
		goto e5
	}
ba:
	ae = gH
	aA = n + 3
	goto v
e5:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if jp != 191 {
		z = bf
		goto h
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if jq&254 != 190 {
		z = bf
		goto h
	}
	gH = -1
	goto ba
e4:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if jo != 128 {
		z = bf
		goto h
	}
	gG = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	if -65 < gG {
		z = bf
		goto h
	}
	gH = gG&255 | 256
	goto ba
e1:
	ae = cJ
	aA = be
	goto v
e2:
	ae = cJ
	aA = be
	goto v
dK:
	gR = L & 896
	if bb == 512 {
		goto e6
	}
	if 383 < uint32(gR) {
		goto e7
	}
	gT = 32
e8:
	r = L&7 | gT
	N = bO
	goto n
e6:
	if 383 < uint32(gR) {
		goto e9
	}
	gS = 32
fa:
	r = L&31 | gS
	N = bO
	goto n
e9:
	gS = 2621472
	goto fa
e7:
	gT = 2097184
	goto e8
eY:
	r = aB&d0 | 2097184
	N = cK
	goto n
eW:
	gV = L
	goto eX
fb:
	P = eh
	H = ei
	goto o
dN:
	P = bP
	H = 2
	goto o
bb:
	if ei == 0 {
		bP = eh
		eb = hi
		goto dM
	}
	goto fb
dX:
	if uint32(O) <= 3071 {
		goto fc
	}
	hh = 0
fd:
	eh = bS
	hi = hc
	ei = hh
	goto bb
dV:
	hg = aE & 65535
	if 4096 <= uint32(hg) {
		goto fe
	}
	if uint32(hg) <= uint32(d) {
		eh = cO
		hi = hb
		ei = 0
		goto bb
	}
	P = cO
	H = aE&458759 | d1
	goto o
dO:
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(c+aC<<1))))
	bQ = jv
	goto aP
dP:
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(c+aC<<1-15616))))
	bQ = jw
	goto aP
dR:
	gZ = 64680
	goto dS
i:
	aE = A
	goto aR
dU:
	jx = *(*int32)(unsafe.Add(a, uint32(c+bg&1023<<1+896)))
	aE = jx
	goto aR
aQ:
	cL = bg&1023 + 448
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == bh {
		ee = cL
		goto bc
	}
	bi = o + 1
	if l5 != 0 {
		goto ff
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(0+o))))
	g0 = base.I32_extend8_s(cM)
	if 0 <= g0 {
		cN = cM
		goto bd
	}
	if uint32((g0+58)&255) < 252 {
		goto W
	}
	if bi == bh {
		goto W
	}
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	if -65 < g1 {
		goto W
	}
	af = g1&255 + cM<<6 - 12416
	aD = o + 2
w:
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(c+cL<<1))))
	g4 = cL
	g5 = jC
fg:
	ed = int32(uint32(g5)>>9) + g4
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ed<<1))))
	g7 = g6 & 511
	if g7 < af {
		g4 = ed
		g5 = g6
		goto fg
	}
	if af != g7 {
		ee = cL
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	ee = ed
bc:
	ef = 1
	eg = c + ee<<(uint(ef)%32)
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	g8 = int32(uint32(jD) >> 9)
	if g8 == ef {
		A = ef
		goto i
	}
	g9 = 2
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(eg+g9))))
	if g8 == g9 {
		A = ha
		goto i
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(eg+4))))
	A = jE<<16 | ha
	goto i
bd:
	if cN != 0 {
		goto fh
	}
	if 0 <= bh {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = o
	af = -1
	aD = bi
	goto w
ff:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l5+o<<1))))
	if uint32(bR) < 384 {
		cN = bR
		goto bd
	}
	if bR&65472 == 8192 {
		goto fj
	}
	if 65533 < uint32(bR) {
		af = -1
		aD = bi
		goto w
	}
	A = 1
	goto i
fj:
	af = bR - 7808
	aD = bi
	goto w
W:
	bj = 1
	if base.B2i32(bh <= o+2)&base.B2i32(0 <= bh) != 0 {
		A = bj
		goto i
	}
	switch cM - 226 {
	case 0:
		goto fk
	default:
		A = bj
		goto i
	case 13:
		goto fl
	}
be:
	af = g3
	aD = o + 3
	goto w
fl:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if jA != 191 {
		A = bj
		goto i
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if jB&254 != 190 {
		A = bj
		goto i
	}
	g3 = -1
	goto be
fk:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if jz != 128 {
		A = bj
		goto i
	}
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	if -65 < g2 {
		A = bj
		goto i
	}
	g3 = g2&255 | 256
	goto be
fh:
	af = cN
	aD = bi
	goto w
fi:
	af = cN
	aD = bi
	goto w
dW:
	hd = O & 896
	if bb == 512 {
		goto fm
	}
	if 383 < uint32(hd) {
		goto fn
	}
	hf = 32
fo:
	P = bS
	H = O&7 | hf
	goto o
fm:
	if 383 < uint32(hd) {
		goto fp
	}
	he = 32
fq:
	P = bS
	H = O&31 | he
	goto o
fp:
	he = 2621472
	goto fq
fn:
	hf = 2097184
	goto fo
fe:
	P = cO
	H = aE&d0 | 2097184
	goto o
fc:
	hh = O
	goto fd
aS:
	goto et
dY:
	ej = 0
	if base.B2i32(r == 2) == ej {
		cD = ej
		cE = P
		cF = N
		cG = ej
		goto aL
	}
	goto aS
dZ:
	if l2&1792 == 768 {
		goto fr
	}
	hm = bU
	hn = bT
fs:
	if uint32(hn) < uint32(hm) {
		goto ft
	}
	ho = 1
fu:
	e = ho
	goto a
fr:
	if 3 < uint32(bU) {
		goto fv
	}
	hk = bU
fw:
	if 3 < uint32(bT) {
		goto fx
	}
	hl = bT
fy:
	hm = hk
	hn = hl
	goto fs
fv:
	hk = bU ^ 24
	goto fw
fx:
	hl = bT ^ 24
	goto fy
ft:
	ho = -1
	goto fu
eu:
	e = 0
	goto a
a6:
	e = 0
	goto a
fz:
	aI = es
	I = et
	goto D
ew:
	aI = bV
	I = 2
	goto D
bf:
	if et == 0 {
		bV = es
		ek = hI
		goto ev
	}
	goto fz
eG:
	if 3071 < uint32(aH) {
		goto fA
	}
	hH = aH
fB:
	es = cX
	hI = hF
	et = hH
	goto bf
eE:
	if uint32(bo&65535) <= uint32(d) {
		es = er
		hI = hE
		et = bo & -458760
		goto bf
	}
	aI = er
	I = -67044352
	goto D
ex:
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(c+aF<<1))))
	bW = jG
	goto a0
ey:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(c+aF<<1-15616))))
	bW = jH
	goto a0
eA:
	hs = 64680
	goto eB
j:
	bo = B
	goto a2
eD:
	jI = *(*int32)(unsafe.Add(a, uint32(c+bk&1023<<1+896)))
	bo = jI
	goto a2
a1:
	cU = bk&1023 + 448
	p = *(*int32)(unsafe.Add(a, uint32(el)))
	if p == bl {
		eo = cU
		goto bg
	}
	bm = p + 1
	if l3 != 0 {
		goto fC
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(0+p))))
	ht = base.I32_extend8_s(cV)
	if 0 <= ht {
		cW = cV
		goto bh
	}
	if uint32((ht+58)&255) < 252 {
		goto X
	}
	if bm == bl {
		goto X
	}
	hu = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if -65 < hu {
		goto X
	}
	ag = hu&255 + cV<<6 - 12416
	aG = p + 2
x:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(c+cU<<1))))
	hx = cU
	hy = jN
fD:
	en = int32(uint32(hy)>>9) + hx
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(c+en<<1))))
	hA = hz & 511
	if hA < ag {
		hx = en
		hy = hz
		goto fD
	}
	if ag != hA {
		eo = cU
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = aG
	eo = en
bg:
	ep = 1
	eq = c + eo<<(uint(ep)%32)
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	hB = int32(uint32(jO) >> 9)
	if hB == ep {
		B = ep
		goto j
	}
	hC = 2
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(eq+hC))))
	if hB == hC {
		B = hD
		goto j
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(eq+4))))
	B = jP<<16 | hD
	goto j
bh:
	if cW != 0 {
		goto fE
	}
	if 0 <= bl {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = p
	ag = -1
	aG = bm
	goto x
fC:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l3+p<<1))))
	if uint32(bX) < 384 {
		cW = bX
		goto bh
	}
	if bX&65472 == 8192 {
		goto fG
	}
	if 65533 < uint32(bX) {
		ag = -1
		aG = bm
		goto x
	}
	B = 1
	goto j
fG:
	ag = bX - 7808
	aG = bm
	goto x
X:
	bn = 1
	if base.B2i32(bl <= p+2)&base.B2i32(0 <= bl) != 0 {
		B = bn
		goto j
	}
	switch cV - 226 {
	case 0:
		goto fH
	default:
		B = bn
		goto j
	case 13:
		goto fI
	}
bi:
	ag = hw
	aG = p + 3
	goto x
fI:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if jL != 191 {
		B = bn
		goto j
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if jM&254 != 190 {
		B = bn
		goto j
	}
	hw = -1
	goto bi
fH:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if jK != 128 {
		B = bn
		goto j
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	if -65 < hv {
		B = bn
		goto j
	}
	hw = hv&255 | 256
	goto bi
fE:
	ag = cW
	aG = bm
	goto x
fF:
	ag = cW
	aG = bm
	goto x
eF:
	if 383 < uint32(aH&896) {
		goto fJ
	}
	hG = 64512
fK:
	aI = cX
	I = hG
	goto D
fJ:
	hG = -67044352
	goto fK
fA:
	hH = aH & 4088
	goto fB
fL:
	ai = eC
	aM = eB
	goto E
eI:
	ai = 2
	aM = bY
	goto E
bj:
	if eC == 0 {
		bY = eB
		eu = h1
		goto eH
	}
	goto fL
eS:
	if 3071 < uint32(aL) {
		goto fM
	}
	h0 = aL
fN:
	eB = c1
	h1 = hY
	eC = h0
	goto bj
eQ:
	if uint32(bt&65535) <= uint32(d) {
		eB = eA
		h1 = hX
		eC = bt & -458760
		goto bj
	}
	ai = -67044352
	aM = eA
	goto E
eJ:
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(c+aJ<<1))))
	bZ = jR
	goto a3
eK:
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(c+aJ<<1-15616))))
	bZ = jS
	goto a3
eM:
	hL = 64680
	goto eN
k:
	bt = C
	goto a5
eP:
	jT = *(*int32)(unsafe.Add(a, uint32(c+bp&1023<<1+896)))
	bt = jT
	goto a5
a4:
	cY = bp&1023 + 448
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == bq {
		ex = cY
		goto bk
	}
	br = q + 1
	if l5 != 0 {
		goto fO
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(0+q))))
	hM = base.I32_extend8_s(cZ)
	if 0 <= hM {
		c0 = cZ
		goto bl
	}
	if uint32((hM+58)&255) < 252 {
		goto Y
	}
	if br == bq {
		goto Y
	}
	hN = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	if -65 < hN {
		goto Y
	}
	ah = hN&255 + cZ<<6 - 12416
	aK = q + 2
y:
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(c+cY<<1))))
	hQ = cY
	hR = jY
fP:
	ew = int32(uint32(hR)>>9) + hQ
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(c+ew<<1))))
	hT = hS & 511
	if hT < ah {
		hQ = ew
		hR = hS
		goto fP
	}
	if ah != hT {
		ex = cY
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	ex = ew
bk:
	ey = 1
	ez = c + ex<<(uint(ey)%32)
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	hU = int32(uint32(jZ) >> 9)
	if hU == ey {
		C = ey
		goto k
	}
	hV = 2
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(ez+hV))))
	if hU == hV {
		C = hW
		goto k
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(ez+4))))
	C = j0<<16 | hW
	goto k
bl:
	if c0 != 0 {
		goto fQ
	}
	if 0 <= bq {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = q
	ah = -1
	aK = br
	goto y
fO:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l5+q<<1))))
	if uint32(b0) < 384 {
		c0 = b0
		goto bl
	}
	if b0&65472 == 8192 {
		goto fS
	}
	if 65533 < uint32(b0) {
		ah = -1
		aK = br
		goto y
	}
	C = 1
	goto k
fS:
	ah = b0 - 7808
	aK = br
	goto y
Y:
	bs = 1
	if base.B2i32(bq <= q+2)&base.B2i32(0 <= bq) != 0 {
		C = bs
		goto k
	}
	switch cZ - 226 {
	case 0:
		goto fT
	default:
		C = bs
		goto k
	case 13:
		goto fU
	}
bm:
	ah = hP
	aK = q + 3
	goto y
fU:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if jW != 191 {
		C = bs
		goto k
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if jX&254 != 190 {
		C = bs
		goto k
	}
	hP = -1
	goto bm
fT:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if jV != 128 {
		C = bs
		goto k
	}
	hO = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	if -65 < hO {
		C = bs
		goto k
	}
	hP = hO&255 | 256
	goto bm
fQ:
	ah = c0
	aK = br
	goto y
fR:
	ah = c0
	aK = br
	goto y
eR:
	if 383 < uint32(aL&896) {
		goto fV
	}
	hZ = 64512
fW:
	ai = hZ
	aM = c1
	goto E
fV:
	hZ = -67044352
	goto fW
fM:
	h0 = aL & 4088
	goto fN
eT:
	c2 = 0
	if base.B2i32(I == 2) == c2 {
		cQ = aI
		cR = c2
		cS = aM
		cT = c2
		goto aZ
	}
	e = c2
	goto a
eU:
	if uint32(h3) < uint32(h4) {
		goto fX
	}
	h5 = 1
fY:
	e = h5
	goto a
fX:
	h5 = -1
	goto fY
	goto a6
}
func Fn24391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, jg, d, jh, ji, bU, ee, jj, ef, jk, jl, bV, eg, bW, jm, eh int32
	var ei, jn, jo, jp, jq, jr, bX, js, jt, ej, ek, ju, a0, bY, el, jv int32
	var jw, jx, jy, bZ, jz, jA, b0, jB, a1, em, en, a2, eo, jC, ar, ep int32
	var jD, eq, jE, er, jF, es, et, jG, as, jH, eu, ev, ab, b1, ew, I int32
	var at, ex, a3, b2, ey, ez, b3, b4, eA, eB, eC, b5, b6, eD, eE, a4 int32
	var au, jI, a5, b7, av, b8, jJ, eF, eG, b9, eH, ca, cb, eI, cc, cd int32
	var eJ, jK, ac, jL, eK, eL, aw, ce, eM, J, ax, eN, a6, cf, eO, eP int32
	var cg, ch, eQ, eR, eS, ci, cj, eT, eU, a7, ay, jM, a8, ck, a9, eV int32
	var jN, cl, eW, eX, cm, eY, cn, jO, jP, eZ, jQ, jR, v, jS, e0, e1 int32
	var az, co, e2, K, aA, e3, ba, cp, e4, e5, cq, cr, e6, e7, e8, cs int32
	var ct, e9, fa, bb, aB, jT, bc, cu, bd, fb, jU, cv, fc, fd, cw, jV int32
	var fe, jW, jX, jY, ff, fg, fh, jZ, j0, j1, j2, be, ad, fi, l, j3 int32
	var j4, j5, j6, cx, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var cy, fv, fw, j7, j8, j9, ka, cz, cA, fx, bf, fy, fz, fA, kb, fB int32
	var fC, fD, cB, L, n, N, O, kc, fE, kd, fF, fG, ke, kf, kg, w int32
	var kh, aC, ki, fH, bg, bh, kj, cC, q, kk, fI, fJ, bi, cD, fK, P int32
	var aD, fL, bj, cE, fM, fN, cF, cG, fO, fP, fQ, cH, cI, fR, fS, bk int32
	var aE, kl, bl, cJ, bm, km, kn, fT, ko, fU, cK, cL, fV, bn, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cM, f8, f9, ga, gb, gc int32
	var gd, ge, gf, cN, cO, kp, bo, kq, kr, gg, ks, cP, aF, gh, kt, ku int32
	var aG, kv, gi, gj, kw, kx, ae, gk, cQ, aH, cR, ky, gl, gm, aI, r int32
	var x, Q, y, s, kz, kA, gn, kB, kC, kD, kE, kF, kG, gp, kH, gq int32
	var kI, kJ, kK, kL, b, f, R, j, z, bp, kM, kN, af, kO, gr, cS int32
	var kP, gs, S, gt, gu, kQ, kR, e, kS, kT, gv, cT, gw, kU, gx, gy int32
	var ag, cU, gz, T, aJ, gA, bq, cV, gB, gC, cW, cX, gD, gE, gF, cY int32
	var cZ, gG, gH, br, aK, kV, bs, c0, aL, gI, gJ, gK, c1, gL, kW, c2 int32
	var ah, bt, bu, c3, bv, bw, kX, gM, gN, gO, gP, c4, kY, kZ, k0, U int32
	var bx, k1, k2, gQ, c5, gR, c6, t, c7, k3, gS, gT, k4, k5, c8, c9 int32
	var ai, k6, gU, gV, gW, k7, k8, gX, gY, gZ, g0, g1, da, k9, g2, la int32
	var A, aM, B, g3, C, g4, lb, lc, g5, g6, db, g7, V, aN, g8, by int32
	var dc, g9, ha, dd, de, hb, hc, hd, df, dg, he, hf, bz, aO, ld, bA int32
	var dh, bB, hg, hh, di, hi, hj, hk, hl, hm, hn, ho, dj, le, hp, hq int32
	var hr, dk, hs, ht, lf, hu, lg, hv, hw, aj, dl, hx, W, aP, hy, bC int32
	var dm, hz, hA, dn, do, hB, hC, hD, dp, dq, hE, hF, bD, aQ, lh, bE int32
	var dr, bF, hG, hH, hI, hJ, hK, hL, hM, ds, hN, dt, hO, du, dv, hP int32
	var dw, li, hQ, hR, dx, dy, lj, dz, dA, lk, hS, hT, ll, lm, hU, ln int32
	var lo, hV, hW, hX, hY, hZ, dB, lp, h0, lq, D, aR, E, h1, F, h2 int32
	var lr, ls, h3, h4, dC, h5, X, aS, h6, bG, dD, h7, h8, dE, dF, h9 int32
	var ia, ib, dG, dH, ic, id, bH, aT, lt, bI, dI, bJ, ie, ig, dJ, ih int32
	var ii, ij, ik, il, im, in, dK, lu, io, ip, iq, dL, ir, is, lv, it int32
	var lw, iu, iv, ak, dM, iw, Y, aU, ix, bK, dN, iy, iz, dO, dP, iA int32
	var iB, iC, dQ, dR, iD, iE, bL, aV, lx, bM, dS, bN, iF, iG, iH, iI int32
	var iJ, iK, iL, dT, iM, dU, iN, dV, dW, iO, dX, ly, iP, iQ, dY, iR int32
	var lz, lA, al, lB, iS, iT, G, o, lC, lD, h int32
	var k, lE, lF, iU, lG, dZ, iV, iW, lH, lI, lJ, iX, iY, iZ, lK, bO int64
	var i0, p, lL, i1, i2, i, lM, H, lN, i3, d0, lO, d1, am, lP, d2 int64
	var i4, d3, lQ, bP, d4, g, Z, i5, lR, aW, i6, lS, bQ, bR, d5, i7 int64
	var lT, i8, aX, an, i9, lU, bS, lV, ja, aY, ao, jb, u, jc, d6, ap int64
	var jd, d7, d8, d9, lW, aZ, aa, je, ea, aq, jf, eb, ec, ed, bT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jI, jM, jT, kl, kD, kI, kK, kV, kX, ld, lh, lt, lx
	c = 0
	k = 0
	jg = m.G0
	d = jg + -64
	m.G0 = d
	jh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < jh {
		h = d
		goto c
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bU < 0 {
		goto ap
	}
	ee = bU >> 5
aq:
	if ee == 0 {
		goto A
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bU&2 != 0 {
		goto ar
	}
	ef = jj
as:
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	if jk != 65534 {
		goto A
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bV < 0 {
		goto at
	}
	eg = bV >> 5
au:
	if uint32(eg) < 2 {
		goto av
	}
	bW = 1
	jm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bV&2 != 0 {
		goto aw
	}
	eh = jm
ax:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+2)))
	switch ei - 10240 {
	case 0, 1:
		g = k
		goto b
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11:
		goto aH
	case 12:
		L = c
		i = -71492444977363712
		n = c
		N = bW
		O = c
		goto e
	case 13:
		goto aI
	default:
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = h - -64
	return
B:
	bp = Fn24392(m, b, f, R, j)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < kN {
		h = z
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+476))
	i5 = 0
	if bp < 0 {
		aW = i5
		goto C
	}
	if af <= bp {
		aW = i5
		goto C
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lR = *(*int64)(unsafe.Add(a, uint32(kO+bp<<3)))
	aW = lR
C:
	gr = base.I32_wrap_i64(aW) & 3
	if f < gr {
		goto aJ
	}
	S = bp
	gt = gr
	bR = aW
aK:
	if bR&8 == 0 {
		goto D
	}
	if f != gt {
		goto D
	}
	G = f
	o = base.I32_wrap_i64(int64(uint64(bR) >> 28))
f:
	lC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < lC {
		goto aL
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b+lD<<3+192))) = base.I64_extend_i32_u(G<<8) + (base.I64_extend_i32_u(o<<24&1056964608) | (base.I64_extend_i32_u(o&1040384)<<43 | base.I64_extend_i32_u(o&8128)<<42)) + 4629700417037541376
	h = z
	goto c
A:
	kA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(kA)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(gn)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	kD = m.T0[kC].(func(*base.Module, int32, int32, int32, int32) int32)(m, gn, l2, d, l4)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if kF <= 0 {
		goto aM
	}
	gq = 8648587
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = gq
	kI = Fn26647(m, d)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	h = d
	goto c
ap:
	ee = ji
	goto aq
ar:
	ef = l2 + 6
	goto as
g:
	*(*int32)(unsafe.Add(a, uint32(r)+448)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+200)) = Z
	if x == 15 {
		h = s
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(y)))
	if kz <= 0 {
		b = r
		f = x
		R = Q
		j = y
		z = s
		goto B
	}
	h = s
	goto c
b:
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = g
	goto g
e:
	kc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kc {
		g = k
		goto b
	}
	fE = Fn24393(m, l0, base.I32_wrap_i64(int64(uint64(i)>>32)), l4)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if L == 0 {
		w = fE
		goto E
	}
	fF = base.I32_wrap_i64(i)
	fG = Fn24396(m, l0, fE, int32(uint32(fF)>>16), 1, l4)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if O != 0 {
		w = fG
		goto E
	}
	kf = Fn24396(m, l0, fG, fF&16191, 2, l4)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	w = kf
E:
	kh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kh {
		g = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if w < 0 {
		H = k
		goto F
	}
	if aC <= w {
		H = k
		goto F
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lM = *(*int64)(unsafe.Add(a, uint32(ki+w<<3)))
	H = lM
F:
	if ei&1 != 0 {
		goto aO
	}
	if base.B2i32(N == 0)|base.B2i32(H&96 != 0) != 0 {
		goto aP
	}
	bg = int32(uint32(base.I32_wrap_i64(H)) >> 8)
	bh = bg & 1048575
	if bh != 0 {
		goto aQ
	}
	cC = l0 + 24
	q = base.I32_wrap_i64(int64(uint64(i) >> 32))
	kk = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	fI = 1
	fJ = kk - fI
	bi = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if fJ <= cD+fI {
		bm = cD
		goto l
	}
	fK = 4
	P = cD
	aD = fJ
aR:
	fL = 2
	bj = base.I32_div_s(P+aD, fL)
	cE = bj << (uint(fL) % 32)
	fM = *(*int32)(unsafe.Add(a, uint32(bi+cE)))
	if fM&128 == 0 {
		bk = bj
		aE = fM
		goto G
	}
	fN = bj + 1
	if fN == aD {
		goto H
	}
	cF = cE + (bi + fK)
	cG = fN
aS:
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fO&128 != 0 {
		goto aT
	}
	bk = cG
	aE = fO
G:
	kl = base.B2i32(uint32(q) < uint32(aE&-256))
	if uint32(q) < uint32(aE&-256) {
		goto aU
	}
	bl = bk
aV:
	if uint32(q) < uint32(aE&-256) {
		goto aW
	}
	cJ = aD
aX:
	if bl+1 < cJ {
		P = bl
		aD = cJ
		goto aR
	}
	bm = bl
l:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+44))
	fT = int32(*(*int8)(unsafe.Add(a, uint32(kn+base.I32_wrap_i64(int64(uint64(i)>>56))))))
	ko = *(*int32)(unsafe.Add(a, uint32(cC)))
	fU = ko + bm<<2
	cK = *(*int32)(unsafe.Add(a, uint32(fU+4)))
	if cK&128 != 0 {
		goto aY
	}
	bn = cK & 127
	if bn == 0 {
		cN = cK
		goto I
	}
	if q&65535 == 0 {
		goto aZ
	}
	f5 = 255
	f6 = int32(uint32(q)>>16) & f5
	f7 = int32(uint32(q)>>8)&f5 + bn - 2
	cM = base.I32_div_s(f7, int32(254))
	if fT != 0 {
		goto a0
	}
	gb = f6 + cM - 2
	gc = 254
	gd = base.I32_div_s(gb, gc)
	ge = gd
	gf = (gb-gd*gc)<<16 + 131072
a1:
	cN = q&-16777216 + ge<<24 | (gf | ((f7-cM*254)<<8 + 512))
I:
	cO = cN
a2:
	kp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kp {
		g = k
		goto b
	}
	bo = Fn24393(m, l0, cO, l4)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kr {
		g = k
		goto b
	}
	d0 = base.I64_extend_i32_u(cO)<<32 | 83887360
	if bo < 0 {
		g = d0
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if gg <= bo {
		g = d0
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lO = *(*int64)(unsafe.Add(a, uint32(ks+bo<<3)))
	cP = bo
	d1 = d0
	aF = gg
	am = lO
J:
	if am&96 == 0 {
		g = d1
		goto b
	}
	if am&64 != 0 {
		goto a3
	}
	gi = cP
	d2 = am
a4:
	if d2&32 == 0 {
		ae = gi
		goto m
	}
	gj = int32(uint32(base.I32_wrap_i64(d2))>>8) & 1048575
	if aF <= gj {
		ae = 0
		goto m
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+gj<<3)))
	ae = int32(uint32(kx) >> 8)
m:
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = base.I64_extend_i32_u(ae<<24&1056964608) | (base.I64_extend_i32_u(n<<8) | base.I64_extend_i32_u(ae&1040384)<<43 | base.I64_extend_i32_u(ae&8128)<<42) + 4629700417037541376
	goto g
K:
	cB = 1
	L = cB
	i = i2
	n = cB
	N = 0
	O = cB
	goto e
L:
	L = fD
	i = i1
	n = fB
	N = fC
	O = c
	goto e
az:
	fz = 2
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kb = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	lL = int64(*(*uint32)(unsafe.Add(a, uint32(fA+kb<<(uint(fz)%32)-4))))
	i1 = lL & 4294967167
	fB = fz
	fC = 0
	fD = 1
	goto L
at:
	eg = jl
	goto au
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9099678
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = 0
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8901672
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = 0
	goto g
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if jV <= 0 {
		goto a5
	}
	i0 = 0
a6:
	p = i0
d:
	fy = 0
	i1 = p
	fB = c
	fC = fy
	fD = fy
	goto L
aF:
	cm = 0
	eY = l0 + 24
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jO = *(*int32)(unsafe.Add(a, uint32(cn)+60))
	if 17 < jO {
		goto a7
	}
	v = cm
M:
	if v == 0 {
		goto a8
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	e0 = 1
	e1 = jS - e0
	az = *(*int32)(unsafe.Add(a, uint32(eY)))
	co = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if e1 <= co+e0 {
		bd = co
		goto n
	}
	e2 = 4
	K = co
	aA = e1
a9:
	e3 = 2
	ba = base.I32_div_s(K+aA, e3)
	cp = ba << (uint(e3) % 32)
	e4 = *(*int32)(unsafe.Add(a, uint32(az+cp)))
	if e4&128 == 0 {
		bb = ba
		aB = e4
		goto N
	}
	e5 = ba + 1
	if e5 == aA {
		goto O
	}
	cq = cp + (az + e2)
	cr = e5
ba:
	e6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if e6&128 != 0 {
		goto bb
	}
	bb = cr
	aB = e6
N:
	jT = base.B2i32(uint32(v) < uint32(aB&-256))
	if uint32(v) < uint32(aB&-256) {
		goto bc
	}
	bc = bb
bd:
	if uint32(v) < uint32(aB&-256) {
		goto be
	}
	cu = aA
bf:
	if bc+1 < cu {
		K = bc
		aA = cu
		goto a9
	}
	bd = bc
n:
	fb = az + bd<<2
	jU = *(*int32)(unsafe.Add(a, uint32(fb)))
	if jU&-256 != v {
		goto bg
	}
	fd = v
bh:
	iZ = base.I64_extend_i32_u(fd)<<32 | 83887360
bi:
	L = c
	i = iZ
	n = c
	N = cm
	O = c
	goto e
aE:
	eJ = l0 + 24
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = jK + 1
	if ac == 0 {
		goto bj
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = 1
	eL = jL - eK
	aw = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if eL <= ce+eK {
		a9 = ce
		goto o
	}
	eM = 4
	J = ce
	ax = eL
bk:
	eN = 2
	a6 = base.I32_div_s(J+ax, eN)
	cf = a6 << (uint(eN) % 32)
	eO = *(*int32)(unsafe.Add(a, uint32(aw+cf)))
	if eO&128 == 0 {
		a7 = a6
		ay = eO
		goto P
	}
	eP = a6 + 1
	if eP == ax {
		goto Q
	}
	cg = cf + (aw + eM)
	ch = eP
bl:
	eQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eQ&128 != 0 {
		goto bm
	}
	a7 = ch
	ay = eQ
P:
	jM = base.B2i32(uint32(ac) < uint32(ay&-256))
	if uint32(ac) < uint32(ay&-256) {
		goto bn
	}
	a8 = a7
bo:
	if uint32(ac) < uint32(ay&-256) {
		goto bp
	}
	ck = ax
bq:
	if a8+1 < ck {
		J = a8
		ax = ck
		goto bk
	}
	a9 = a8
o:
	eV = aw + a9<<2
	jN = *(*int32)(unsafe.Add(a, uint32(eV)))
	if jN&-256 != ac {
		goto br
	}
	eX = ac
bs:
	iY = base.I64_extend_i32_u(eX)<<32 | 83887360
bt:
	L = c
	i = iY
	n = c
	N = bW
	O = c
	goto e
aD:
	es = 0
	et = l0 + 24
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = jG + 1
	if as == es {
		iX = 0
		goto bu
	}
	jH = *(*int32)(unsafe.Add(a, uint32(et)+4))
	eu = 1
	ev = jH - eu
	ab = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ev <= b1+eu {
		av = b1
		goto p
	}
	ew = 4
	I = b1
	at = ev
bv:
	ex = 2
	a3 = base.I32_div_s(I+at, ex)
	b2 = a3 << (uint(ex) % 32)
	ey = *(*int32)(unsafe.Add(a, uint32(ab+b2)))
	if ey&128 == 0 {
		a4 = a3
		au = ey
		goto R
	}
	ez = a3 + 1
	if ez == at {
		goto S
	}
	b3 = b2 + (ab + ew)
	b4 = ez
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if eA&128 != 0 {
		goto bx
	}
	a4 = b4
	au = eA
R:
	jI = base.B2i32(uint32(as) < uint32(au&-256))
	if uint32(as) < uint32(au&-256) {
		goto by
	}
	a5 = a4
bz:
	if uint32(as) < uint32(au&-256) {
		goto bA
	}
	b7 = at
bB:
	if a5+1 < b7 {
		I = a5
		at = b7
		goto bv
	}
	av = a5
p:
	b8 = ab + av<<2
	jJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	eF = jJ & -256
	if eF != as {
		goto bC
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b8-4)))
	if ca&128 == 0 {
		goto bD
	}
	cb = av<<2 + ab - 8
bE:
	eI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eI&128 != 0 {
		cb = cb - 4
		goto bE
	}
	cc = ca
	cd = eI & -256
T:
	iX = base.I64_extend_i32_u(cc&-129) | base.I64_extend_i32_u(cd)<<32
bu:
	L = c
	i = iX
	n = c
	N = es
	O = c
	goto e
aC:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jF = *(*int32)(unsafe.Add(a, uint32(er)+8))
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(er+jF<<2))))
	L = c
	i = lJ<<32 | 83887360
	n = c
	N = bW
	O = c
	goto e
aB:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	lI = int64(*(*uint32)(unsafe.Add(a, uint32(eq+jE<<2-4))))
	i2 = lI & 4294967167
	goto K
aA:
	jw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jw {
		g = k
		goto b
	}
	jx = Fn24393(m, l0, 0, l4)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	bZ = Fn24396(m, l0, jx, 0, 1, l4)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jA {
		g = k
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	iU = 0
	if bZ < 0 {
		dZ = iU
		goto U
	}
	if b0 <= bZ {
		dZ = iU
		goto U
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lG = *(*int64)(unsafe.Add(a, uint32(jB+bZ<<3)))
	dZ = lG
U:
	iV = dZ
bF:
	a1 = int32(uint32(base.I32_wrap_i64(iV))>>8) & 1048575
	if a1 == 0 {
		goto i
	}
	if b0 <= a1 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	en = 3
	iW = *(*int64)(unsafe.Add(a, uint32(em+a1<<(uint(en)%32))))
	a2 = base.I32_wrap_i64(iW)
	switch a2 & en {
	case 0:
		goto i
	case 1:
		goto bG
	default:
		iV = iW
		goto bF
	}
ay:
	jn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jn {
		g = k
		goto b
	}
	jo = Fn24393(m, l0, 0, l4)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = Fn24396(m, l0, jo, 0, 1, l4)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	bX = Fn24396(m, l0, jq, 0, 2, l4)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jt {
		g = k
		goto b
	}
	if bX < 0 {
		goto h
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if ej <= bX {
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	ju = *(*int32)(unsafe.Add(a, uint32(ek+bX<<3)))
	a0 = int32(uint32(ju) >> 8)
	bY = a0 & 1048575
	if bY == 0 {
		goto h
	}
	if ej <= bY {
		goto h
	}
	lE = *(*int64)(unsafe.Add(a, uint32(ek+bY<<3)))
	if lE&11 != 10 {
		goto h
	}
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = base.I64_extend_i32_u(a0<<24&1056964608) | (base.I64_extend_i32_u(a0&1040384)<<43 | base.I64_extend_i32_u(a0&8128)<<42) + 4629700417037541888
	goto g
aw:
	eh = l2 + 6
	goto ax
a:
	return
h:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jv = *(*int32)(unsafe.Add(a, uint32(el)))
	lF = int64(*(*uint32)(unsafe.Add(a, uint32(el+jv<<2))))
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = lF & 4294967167
	goto g
i:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jD = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	lH = int64(*(*uint32)(unsafe.Add(a, uint32(ep+jD<<2))))
	i2 = lH & 4294967167
	goto K
bG:
	if a2&8 == 0 {
		goto i
	}
	if a2&32 == 0 {
		ar = a1
		goto V
	}
	eo = int32(uint32(a2)>>8) & 1048575
	if uint32(b0) <= uint32(eo) {
		ar = 0
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(em+eo<<3)))
	ar = int32(uint32(jC) >> 8)
V:
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = base.I64_extend_i32_u(ar<<24&1056964608) | (base.I64_extend_i32_u(ar&1040384)<<43 | base.I64_extend_i32_u(ar&8128)<<42) + 4629700417037541632
	goto g
S:
	eC = a3 - 1
	if eC == I {
		av = I
		goto p
	}
	b5 = eC
	b6 = b2 + (ab - ew)
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if eD&128 == 0 {
		a4 = b5
		au = eD
		goto R
	}
	eE = b5 - 1
	if eE != I {
		b5 = eE
		b6 = b6 - 4
		goto bH
	}
	av = I
	goto p
bx:
	eB = b4 + 1
	if eB != at {
		b3 = b3 + 4
		b4 = eB
		goto bw
	}
	goto S
by:
	a5 = I
	goto bz
bA:
	b7 = a4
	goto bB
bC:
	eG = 83887360
	b9 = b8 + 4
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if eH&128 != 0 {
		eG = eH
		b9 = b9 + 4
		goto bI
	}
	cc = eG
	cd = eF
	goto T
bD:
	cc = 83887360
	cd = ca & -256
	goto T
bj:
	iY = 0
	goto bt
Q:
	eS = a6 - 1
	if eS == J {
		a9 = J
		goto o
	}
	ci = cf + (aw - eM)
	cj = eS
bJ:
	eT = *(*int32)(unsafe.Add(a, uint32(ci)))
	if eT&128 == 0 {
		a7 = cj
		ay = eT
		goto P
	}
	eU = cj - 1
	if eU != J {
		ci = ci - 4
		cj = eU
		goto bJ
	}
	a9 = J
	goto o
bm:
	eR = ch + 1
	if eR != ax {
		cg = cg + 4
		ch = eR
		goto bl
	}
	goto Q
bn:
	a8 = J
	goto bo
bp:
	ck = a7
	goto bq
br:
	cl = eV + 4
bK:
	eW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eW&128 != 0 {
		cl = cl + 4
		goto bK
	}
	eX = eW
	goto bs
bL:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(jP+34))))
	if eZ == 0 {
		v = cm
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(jQ+eZ<<1))))
	v = jR << 16
	goto M
a7:
	jP = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	goto bL
a8:
	iZ = 0
	goto bi
O:
	e8 = ba - 1
	if e8 == K {
		bd = K
		goto n
	}
	cs = cp + (az - e2)
	ct = e8
bM:
	e9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if e9&128 == 0 {
		bb = ct
		aB = e9
		goto N
	}
	fa = ct - 1
	if fa != K {
		cs = cs - 4
		ct = fa
		goto bM
	}
	bd = K
	goto n
bb:
	e7 = cr + 1
	if e7 != aA {
		cq = cq + 4
		cr = e7
		goto ba
	}
	goto O
bc:
	bc = K
	goto bd
be:
	cu = bb
	goto bf
bg:
	cv = fb + 4
bN:
	fc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fc&128 != 0 {
		cv = cv + 4
		goto bN
	}
	fd = fc
	goto bh
a5:
	fe = *(*int32)(unsafe.Add(a, uint32(cw)))
	jW = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(fe)))
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(jX+1248))))
	ff = *(*int32)(unsafe.Add(a, uint32(jW+jY<<4)))
	if ff == 192 {
		goto bO
	}
	be = ff
	ad = cw
bP:
	fi = 192
	if be&fi == fi {
		goto bQ
	}
	bf = be
bR:
	i0 = base.I64_extend_i32_u(bf<<8&65280) | (base.I64_extend_i32_u(bf<<16&-16777216) | base.I64_extend_i32_u(bf&-65536)<<32)
	goto a6
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	jZ = *(*int32)(unsafe.Add(a, uint32(fh)))
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(jZ+1248))))
	j1 = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(j0<<4+j1)))
	be = j2
	ad = fg
	goto bP
bQ:
	l = be
bS:
	switch l&15 - 1 {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
	case 3, 6, 7, 8, 11, 12:
		goto bV
	case 4:
		goto bW
	case 5:
		goto bX
	case 9:
		goto bY
	case 10:
		goto bZ
	case 13:
		goto b0
	case 14:
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	p = 0
	goto d
b2:
	bf = cA
	goto bR
q:
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	fx = 192
	if cA&fx == fx {
		l = cA
		goto bS
	}
	goto b2
bY:
	ka = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = ka + int32(uint32(l)>>11)&2097148
	goto q
b1:
	cy = 19969
	fv = 18
	fw = base.I32_div_s(cy, fv)
	j7 = base.I32_rem_s(fw, int32(254))
	j8 = base.I32_div_s(cy, int32(4572))
	j9 = base.I32_rem_s(j8, int32(251))
	p = base.I64_extend_i32_u((cy-fw*fv)*14+2|(j7<<8+512)|(j9<<16+262144)|-33554432)<<32 | 83887360
	goto d
b0:
	j6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(j6+int32(uint32(l)>>10)&4194296)))
	cx = base.I32_wrap_i64(bO)
	fj = 255
	fk = (19968-cx>>8)*(cx&127) + base.I32_wrap_i64(int64(uint64(bO)>>40))&fj - 2
	fl = base.I32_div_s(fk, int32(254))
	fm = fl + base.I32_wrap_i64(int64(uint64(bO)>>48))&fj
	if cx&128 != 0 {
		goto b3
	}
	fq = fm - 2
	fr = 254
	fs = base.I32_div_s(fq, fr)
	ft = fs
	fu = (fq-fs*fr)<<16 + 131072
b4:
	p = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(bO)>>32))&-16777216+ft<<24|(fu|((fk-fl*254)<<8+512)))<<32 | 83887360
	goto d
bZ:
	j5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = j5
	goto q
bX:
	if l&7936 == 256 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	p = 0
	goto d
bW:
	if l&7936 == 256 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	p = 0
	goto d
bU:
	p = base.I64_extend_i32_u(l & -256)
	goto d
bT:
	p = base.I64_extend_i32_u(l&-256)<<32 | 83887360
	goto d
bV:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	p = 0
	goto d
b6:
	j3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = j3 + int32(uint32(l)>>11)&2097148
	goto q
b5:
	j4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	lK = *(*int64)(unsafe.Add(a, uint32(j4+int32(uint32(l)>>10)&4194296)))
	p = lK
	goto d
b3:
	fn = fm - 4
	fo = 251
	fp = base.I32_div_s(fn, fo)
	ft = fp
	fu = (fn-fp*fo)<<16 + 262144
	goto b4
r:
	if d4&8 == 0 {
		g = i
		goto b
	}
	g = base.I64_extend_i32_u(aI<<24&1056964608) | (base.I64_extend_i32_u(n<<8) | base.I64_extend_i32_u(aI&1040384)<<43 | base.I64_extend_i32_u(aI&8128)<<42) + 4629700417037541376
	goto b
b7:
	cQ = w
	cR = fH
	d3 = H
	gk = cQ
	aH = cR
	i4 = d3
b8:
	if aH < aC {
		goto b9
	}
	bP = 0
ca:
	gl = base.I32_wrap_i64(bP)
	if uint32(gl&3) < uint32(n) {
		aI = gk
		d4 = i4
		goto r
	}
	gm = int32(uint32(gl)>>8) & 1048575
	if gm != 0 {
		cQ = aH
		cR = gm
		d3 = bP
		gk = cQ
		aH = cR
		i4 = d3
		goto b8
	}
	aI = aH
	d4 = bP
	goto r
aO:
	fH = int32(uint32(base.I32_wrap_i64(H))>>8) & 1048575
	if fH == 0 {
		aI = w
		d4 = H
		goto r
	}
	goto b7
aP:
	cP = w
	d1 = i
	aF = aC
	am = H
	goto J
aQ:
	if bh < aC {
		goto cb
	}
	i3 = 0
cc:
	cP = bh
	d1 = base.I64_extend_i32_u(bg<<24&1056964608) | (base.I64_extend_i32_u(n<<8) | base.I64_extend_i32_u(bg&1040384)<<43 | base.I64_extend_i32_u(bg&8128)<<42) + 4629700417037541376
	aF = aC
	am = i3
	goto J
cb:
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lN = *(*int64)(unsafe.Add(a, uint32(kj+bh<<3)))
	i3 = lN
	goto cc
H:
	fQ = bj - 1
	if fQ == P {
		bm = P
		goto l
	}
	cH = cE + (bi - fK)
	cI = fQ
cd:
	fR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fR&128 == 0 {
		bk = cI
		aE = fR
		goto G
	}
	fS = cI - 1
	if fS != P {
		cH = cH - 4
		cI = fS
		goto cd
	}
	bm = P
	goto l
aT:
	fP = cG + 1
	if fP != aD {
		cF = cF + 4
		cG = fP
		goto aS
	}
	goto H
aU:
	bl = P
	goto aV
aW:
	cJ = bk
	goto aX
aY:
	cL = fU + 8
ce:
	fV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fV&128 != 0 {
		cL = cL + 4
		goto ce
	}
	cN = fV
	goto I
aZ:
	fW = int32(uint32(q)>>16) & 255
	if fT != 0 {
		goto cf
	}
	f0 = fW + bn - 2
	f1 = 254
	f2 = base.I32_div_s(f0, f1)
	f3 = f2
	f4 = (f0-f2*f1)<<16 + 131072
cg:
	cO = f4 | (q&-16777216 + f3<<24)
	goto a2
cf:
	fX = fW + bn - 4
	fY = 251
	fZ = base.I32_div_s(fX, fY)
	f3 = fZ
	f4 = (fX-fZ*fY)<<16 + 262144
	goto cg
a0:
	f8 = f6 + cM - 4
	f9 = 251
	ga = base.I32_div_s(f8, f9)
	ge = ga
	gf = (f8-ga*f9)<<16 + 262144
	goto a1
a3:
	gh = int32(uint32(base.I32_wrap_i64(am))>>8) & 1048575
	if gh < aF {
		goto ch
	}
	aG = 0
ci:
	if aF <= aG {
		ae = aG
		goto m
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lP = *(*int64)(unsafe.Add(a, uint32(kv+aG<<3)))
	gi = aG
	d2 = lP
	goto a4
ch:
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	ku = *(*int32)(unsafe.Add(a, uint32(kt+gh<<3)))
	aG = int32(uint32(ku)>>8) & 1048575
	goto ci
b9:
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lQ = *(*int64)(unsafe.Add(a, uint32(ky+aH<<3)))
	bP = lQ
	goto ca
cj:
	kK = Fn26647(m, d)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if l1 == 15 {
		h = d
		goto c
	}
	b = l0
	f = l1
	R = l3
	j = l4
	z = d
	goto B
aM:
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gp = Fn24379(m, kG, d, l0+200, 0)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = gp
	if gp < 32 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	gq = 9248067
	goto aN
aJ:
	i6 = aW
ck:
	cS = base.I32_wrap_i64(int64(uint64(i6)>>28)) & 1048575
	if cS < af {
		goto cl
	}
	bQ = 0
cm:
	gs = base.I32_wrap_i64(bQ) & 3
	if f < gs {
		i6 = bQ
		goto ck
	}
	S = cS
	gt = gs
	bR = bQ
	goto aK
cl:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lS = *(*int64)(unsafe.Add(a, uint32(kP+cS<<3)))
	bQ = lS
	goto cm
D:
	if f == 0 {
		goto cn
	}
	if S < 0 {
		t = S
		goto s
	}
	if af <= S {
		t = S
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	i7 = *(*int64)(unsafe.Add(a, uint32(c5+S<<3)))
	if i7&67 != 64 {
		t = S
		goto s
	}
	gR = int32(uint32(base.I32_wrap_i64(i7))>>8) & 1048575
	if gR < af {
		goto co
	}
	i8 = 0
cp:
	aX = i8
j:
	c6 = int32(uint32(base.I32_wrap_i64(aX))>>8) & 1048575
	if af <= c6 {
		aX = 0
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(c5+c6<<3)))
	if an&8 != 0 {
		aX = an
		goto j
	}
	if uint64(an) < 360287970189639680 {
		aX = an
		goto j
	}
	if an&2 != 0 {
		aX = an
		goto j
	}
	t = c6
s:
	if 2 <= f {
		goto cq
	}
	ai = t
cr:
	jb = 0
	if ai < 0 {
		aa = jb
		goto t
	}
	if af <= ai {
		aa = jb
		goto t
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	gU = 3
	u = *(*int64)(unsafe.Add(a, uint32(k6+ai<<(uint(gU)%32))))
	if base.I32_wrap_i64(u)&gU != f {
		aa = u
		goto t
	}
	if uint64(u) <= 281474976710655 {
		goto cs
	}
	gW = base.I32_wrap_i64(u) & 3
	if 2 <= uint32(gW) {
		goto ct
	}
	g0 = gW
	ap = u
cu:
	g1 = 256
	if ap&8 != 0 {
		dx = g1
		goto W
	}
	if g0 != 0 {
		goto cv
	}
	da = 1280
cw:
	if ap&3 != 0 {
		goto cx
	}
	d8 = ap
cy:
	if d8&8 != 0 {
		dx = g1
		goto W
	}
	d9 = d8
	A = da
X:
	aM = b + 24
	B = base.I32_wrap_i64(int64(uint64(d9) >> 32))
	if f == 1 {
		goto cz
	}
	if u&3 != 2 {
		goto cA
	}
	hr = base.I32_wrap_i64(int64(uint64(u) >> 48))
cB:
	if B == 0 {
		goto cC
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hv = 1
	hw = lg - hv
	aj = *(*int32)(unsafe.Add(a, uint32(aM)))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if hw <= dl+hv {
		bF = dl
		goto u
	}
	hx = 4
	W = dl
	aP = hw
cD:
	hy = 2
	bC = base.I32_div_s(W+aP, hy)
	dm = bC << (uint(hy) % 32)
	hz = *(*int32)(unsafe.Add(a, uint32(aj+dm)))
	if hz&128 == 0 {
		bD = bC
		aQ = hz
		goto Y
	}
	hA = bC + 1
	if hA == aP {
		goto Z
	}
	dn = hA
	do = dm + (aj + hx)
cE:
	hB = *(*int32)(unsafe.Add(a, uint32(do)))
	if hB&128 != 0 {
		goto cF
	}
	bD = dn
	aQ = hB
Y:
	lh = base.B2i32(uint32(B) < uint32(aQ&-256))
	if uint32(B) < uint32(aQ&-256) {
		goto cG
	}
	bE = bD
cH:
	if uint32(B) < uint32(aQ&-256) {
		goto cI
	}
	dr = aP
cJ:
	if bE+1 < dr {
		W = bE
		aP = dr
		goto cD
	}
	bF = bE
u:
	hG = 83887360
	hH = bF + 1
	hI = *(*int32)(unsafe.Add(a, uint32(aj+hH<<2)))
	hJ = hI & -129
	if uint32(hG) <= uint32(hJ) {
		goto cK
	}
	hK = hJ
cL:
	if hI&128 != 0 {
		goto cM
	}
	hL = 83887360
cN:
	hM = hH
	ds = hL
	hN = aj
	dt = 256
cO:
	hO = A<<16 | hr
	if uint32(ds) < uint32(hO) {
		goto cP
	}
	hR = dt
cQ:
	dx = hR & 65535
W:
	dy = dx
cR:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+476))
	dz = base.I32_wrap_i64(int64(uint64(u)>>28)) & 1048575
	dA = dz
cS:
	if dA < lj {
		goto cT
	}
	aZ = 0
cU:
	hS = base.I32_wrap_i64(aZ) & 3
	if hS < f {
		goto cV
	}
	if aZ&8 != 0 {
		goto aa
	}
	if f != hS {
		goto aa
	}
	hT = base.I32_wrap_i64(int64(uint64(aZ) >> 48))
cW:
	if hT == dy {
		al = dz
		goto ab
	}
	ll = Fn24395(m, b, dz, ai, base.I64_extend_i32_u(f)|base.I64_extend_i32_u(dy)<<48, j)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	al = ll
ab:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bT = *(*int64)(unsafe.Add(a, uint32(b+lB<<3+192)))
	iS = base.I32_wrap_i64(bT)
	if 3221225472 <= uint32(iS-1174405120) {
		goto cX
	}
	if 72057594037927935 < uint64(bT) {
		goto cY
	}
	if bT&4278190080 != 0 {
		goto cZ
	}
	if bT == 0 {
		goto c0
	}
	iT = 2
c1:
	G = iT
	o = al
	goto f
cn:
	d5 = int64(uint64(bR) >> 32)
	if d5 == 0 {
		goto c2
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kQ = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(gu+kQ<<2)))
	e = base.I32_wrap_i64(d5)
	if uint32(e) <= uint32(kR) {
		goto c3
	}
	if d5 == 4278321664 {
		goto c4
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+44))
	gv = 24
	cT = int32(*(*int8)(unsafe.Add(a, uint32(kT+int32(uint32(e)>>(uint(gv)%32))))))
	gw = b + gv
	kU = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = 1
	gy = kU - gx
	ag = *(*int32)(unsafe.Add(a, uint32(gw)))
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if gy <= cU+gx {
		aL = cU
		goto v
	}
	gz = 4
	T = cU
	aJ = gy
c5:
	gA = 2
	bq = base.I32_div_s(T+aJ, gA)
	cV = bq << (uint(gA) % 32)
	gB = *(*int32)(unsafe.Add(a, uint32(ag+cV)))
	if gB&128 == 0 {
		br = bq
		aK = gB
		goto ac
	}
	gC = bq + 1
	if gC == aJ {
		goto ad
	}
	cW = cV + (ag + gz)
	cX = gC
c6:
	gD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gD&128 != 0 {
		goto c7
	}
	br = cX
	aK = gD
ac:
	kV = base.B2i32(uint32(e) < uint32(aK&-256))
	if uint32(e) < uint32(aK&-256) {
		goto c8
	}
	bs = br
c9:
	if uint32(e) < uint32(aK&-256) {
		goto da
	}
	c0 = aJ
db:
	if bs+1 < c0 {
		T = bs
		aJ = c0
		goto c5
	}
	aL = bs
v:
	gI = ag + aL<<2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ&-256 == e {
		goto dc
	}
	kW = *(*int32)(unsafe.Add(a, uint32(gI+4)))
	c2 = kW & 127
dd:
	if e&65535 == 0 {
		goto de
	}
	c3 = int32(uint32(e)>>8)&255 - c2
	if 2 <= c3 {
		goto df
	}
	bv = int32(uint32(e)>>16) & 255
	if cT != 0 {
		goto dg
	}
	bw = 3
dh:
	kX = base.B2i32(uint32(bv) < uint32(bw))
	if uint32(bv) < uint32(bw) {
		goto di
	}
	gM = e
dj:
	if cT != 0 {
		goto dk
	}
	gN = 255
dl:
	if uint32(bv) < uint32(bw) {
		goto dm
	}
	gO = bv - 1
dn:
	gP = c3<<8 + 65024 | gM&-16777216 | gO<<16
do:
	c4 = gP
ae:
	kY = Fn24393(m, b, c4, j)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	U = kY
dp:
	bx = 0
	if U < bx {
		G = bx
		o = U
		goto f
	}
	if k0 <= U {
		G = bx
		o = U
		goto f
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+U<<3)))
	gQ = int32(uint32(k2)>>8) & 1048575
	if gQ != 0 {
		U = gQ
		goto dp
	}
	G = bx
	o = U
	goto f
c2:
	*(*int32)(unsafe.Add(a, uint32(R))) = 8835837
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	h = z
	goto c
c3:
	*(*int32)(unsafe.Add(a, uint32(R))) = 8901352
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	h = z
	goto c
c4:
	*(*int32)(unsafe.Add(a, uint32(R))) = 8901711
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	h = z
	goto c
ad:
	gF = bq - 1
	if gF == T {
		aL = T
		goto v
	}
	cY = gF
	cZ = cV + (ag - gz)
dq:
	gG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gG&128 == 0 {
		br = cY
		aK = gG
		goto ac
	}
	gH = cY - 1
	if gH != T {
		cY = gH
		cZ = cZ - 4
		goto dq
	}
	aL = T
	goto v
c7:
	gE = cX + 1
	if gE != aJ {
		cW = cW + 4
		cX = gE
		goto c6
	}
	goto ad
c8:
	bs = T
	goto c9
da:
	c0 = br
	goto db
dc:
	gK = gJ & 127
	if gK != 0 {
		c2 = gK
		goto dd
	}
	c1 = aL<<2 + ag - 4
dr:
	gL = *(*int32)(unsafe.Add(a, uint32(c1)))
	if gL&128 != 0 {
		c1 = c1 - 4
		goto dr
	}
	c4 = gL & -256
	goto ae
de:
	ah = int32(uint32(e)>>16)&255 - c2
	if cT != 0 {
		goto ds
	}
	if 1 < ah {
		bt = e
		bu = ah
		goto w
	}
	bt = e - 16777216
	bu = ah + 254
w:
	c4 = bt&-16777216 | bu<<16
	goto ae
ds:
	if 3 < ah {
		bt = e
		bu = ah
		goto w
	}
	bt = e - 16777216
	bu = ah + 251
	goto w
df:
	gP = e&-65536 | c3<<8
	goto do
dg:
	bw = 5
	goto dh
di:
	gM = e - 16777216
	goto dj
dk:
	gN = 254
	goto dl
dm:
	gO = gN
	goto dn
co:
	lT = *(*int64)(unsafe.Add(a, uint32(c5+gR<<3)))
	i8 = lT
	goto cp
cq:
	i9 = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if t < 0 {
		bS = i9
		goto af
	}
	if c7 <= t {
		bS = i9
		goto af
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lU = *(*int64)(unsafe.Add(a, uint32(k3+t<<3)))
	bS = lU
af:
	gS = base.I32_wrap_i64(bS)
	if 2 <= uint32(gS&3) {
		c9 = t
		goto ag
	}
	if bS&32 == 0 {
		c9 = t
		goto ag
	}
	gT = int32(uint32(gS)>>8) & 1048575
	if gT < c7 {
		goto dt
	}
	ja = 0
du:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	aY = ja
k:
	c8 = int32(uint32(base.I32_wrap_i64(aY))>>8) & 1048575
	if c7 <= c8 {
		aY = 0
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(k5+c8<<3)))
	if ao&8 != 0 {
		aY = ao
		goto k
	}
	if 2 < uint32(base.I32_wrap_i64(ao)&3) {
		aY = ao
		goto k
	}
	if uint64(ao) < 360287970189639680 {
		aY = ao
		goto k
	}
	c9 = c8
ag:
	ai = c9
	goto cr
dt:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lV = *(*int64)(unsafe.Add(a, uint32(k4+gT<<3)))
	ja = lV
	goto du
t:
	hU = base.I32_wrap_i64(aa) & 3
	if 2 <= uint32(hU) {
		goto dv
	}
	hY = hU
	aq = aa
dw:
	hZ = 256
	if aq&8 != 0 {
		dY = hZ
		goto ah
	}
	if hY != 0 {
		goto dx
	}
	dB = 1280
dy:
	if aq&3 != 0 {
		goto dz
	}
	ec = aq
dA:
	if ec&8 != 0 {
		dY = hZ
		goto ah
	}
	ed = ec
	D = dB
ai:
	aR = b + 24
	E = base.I32_wrap_i64(int64(uint64(ed) >> 32))
	if f == 1 {
		goto dB
	}
	if aa&3 != 2 {
		goto dC
	}
	iq = base.I32_wrap_i64(int64(uint64(aa) >> 48))
dD:
	if E == 0 {
		goto dE
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iu = 1
	iv = lw - iu
	ak = *(*int32)(unsafe.Add(a, uint32(aR)))
	dM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if iv <= dM+iu {
		bN = dM
		goto x
	}
	iw = 4
	Y = dM
	aU = iv
dF:
	ix = 2
	bK = base.I32_div_s(Y+aU, ix)
	dN = bK << (uint(ix) % 32)
	iy = *(*int32)(unsafe.Add(a, uint32(ak+dN)))
	if iy&128 == 0 {
		bL = bK
		aV = iy
		goto aj
	}
	iz = bK + 1
	if iz == aU {
		goto ak
	}
	dO = iz
	dP = dN + (ak + iw)
dG:
	iA = *(*int32)(unsafe.Add(a, uint32(dP)))
	if iA&128 != 0 {
		goto dH
	}
	bL = dO
	aV = iA
aj:
	lx = base.B2i32(uint32(E) < uint32(aV&-256))
	if uint32(E) < uint32(aV&-256) {
		goto dI
	}
	bM = bL
dJ:
	if uint32(E) < uint32(aV&-256) {
		goto dK
	}
	dS = aU
dL:
	if bM+1 < dS {
		Y = bM
		aU = dS
		goto dF
	}
	bN = bM
x:
	iF = 83887360
	iG = bN + 1
	iH = *(*int32)(unsafe.Add(a, uint32(ak+iG<<2)))
	iI = iH & -129
	if uint32(iF) <= uint32(iI) {
		goto dM
	}
	iJ = iI
dN:
	if iH&128 != 0 {
		goto dO
	}
	iK = 83887360
dP:
	iL = iG
	dT = iK
	iM = ak
	dU = 256
dQ:
	iN = D<<16 | iq
	if uint32(dT) < uint32(iN) {
		goto dR
	}
	iQ = dU
dS:
	dY = iQ & 65535
ah:
	iR = dY
dT:
	lz = Fn24396(m, b, ai, iR, f, j)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	al = lz
	goto ab
cs:
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	if f == 1 {
		goto dU
	}
	gV = 8835781
dV:
	*(*int32)(unsafe.Add(a, uint32(R))) = gV
	h = z
	goto c
dU:
	gV = 8835725
	goto dV
ct:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	jc = u
dW:
	gX = base.I32_wrap_i64(int64(uint64(jc)>>28)) & 1048575
	if k8 <= gX {
		goto dX
	}
	gY = 3
	d6 = *(*int64)(unsafe.Add(a, uint32(k7+gX<<(uint(gY)%32))))
	gZ = base.I32_wrap_i64(d6) & gY
	if 1 < uint32(gZ) {
		jc = d6
		goto dW
	}
	g0 = gZ
	ap = d6
	goto cu
dX:
	d9 = 0
	A = 1280
	goto X
cv:
	da = base.I32_wrap_i64(int64(uint64(ap) >> 48))
	goto cw
cx:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	jd = ap
dY:
	g2 = base.I32_wrap_i64(int64(uint64(jd)>>28)) & 1048575
	if k9 <= g2 {
		goto dZ
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+488))
	d7 = *(*int64)(unsafe.Add(a, uint32(la+g2<<3)))
	if d7&3 != 0 {
		jd = d7
		goto dY
	}
	d8 = d7
	goto cy
dZ:
	d9 = 0
	A = da
	goto X
cz:
	g3 = 0
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if B == g3 {
		goto d0
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g5 = 1
	g6 = lc - g5
	db = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if g6 <= db+g5 {
		bB = db
		goto y
	}
	g7 = 4
	V = db
	aN = g6
d1:
	g8 = 2
	by = base.I32_div_s(V+aN, g8)
	dc = by << (uint(g8) % 32)
	g9 = *(*int32)(unsafe.Add(a, uint32(C+dc)))
	if g9&128 == 0 {
		bz = by
		aO = g9
		goto al
	}
	ha = by + 1
	if ha == aN {
		goto am
	}
	dd = ha
	de = dc + (C + g7)
d2:
	hb = *(*int32)(unsafe.Add(a, uint32(de)))
	if hb&128 != 0 {
		goto d3
	}
	bz = dd
	aO = hb
al:
	ld = base.B2i32(uint32(B) < uint32(aO&-256))
	if uint32(B) < uint32(aO&-256) {
		goto d4
	}
	bA = bz
d5:
	if uint32(B) < uint32(aO&-256) {
		goto d6
	}
	dh = aN
d7:
	if bA+1 < dh {
		V = bA
		aN = dh
		goto d1
	}
	bB = bA
y:
	hg = 83887360
	hh = bB + 1
	di = *(*int32)(unsafe.Add(a, uint32(C+hh<<2)))
	if uint32(hg) <= uint32(di) {
		goto d8
	}
	hi = di
d9:
	if di&128 != 0 {
		goto ea
	}
	hj = 83887360
eb:
	hk = hh
	hl = 256
	hm = hj
ec:
	hn = int32(uint32(hm) >> 16)
	if uint32(hn) < uint32(A) {
		goto ed
	}
	hq = hl
ee:
	dy = hq
	goto cR
d0:
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(C+g4<<2)))
	hk = g4
	hl = g3
	hm = lb
	goto ec
am:
	hd = by - 1
	if hd == V {
		bB = V
		goto y
	}
	df = hd
	dg = dc + (C - g7)
ef:
	he = *(*int32)(unsafe.Add(a, uint32(dg)))
	if he&128 == 0 {
		bz = df
		aO = he
		goto al
	}
	hf = df - 1
	if hf != V {
		df = hf
		dg = dg - 4
		goto ef
	}
	bB = V
	goto y
d3:
	hc = dd + 1
	if hc != aN {
		dd = hc
		de = de + 4
		goto d2
	}
	goto am
d4:
	bA = V
	goto d5
d6:
	dh = bz
	goto d7
d8:
	hi = hg
	goto d9
ea:
	hj = hi
	goto eb
ed:
	ho = hn
	dj = C + hk<<2
eg:
	le = *(*int32)(unsafe.Add(a, uint32(dj)))
	hp = int32(uint32(le) >> 16)
	if uint32(hp) < uint32(A) {
		ho = hp
		dj = dj + 4
		goto eg
	}
	hq = ho
	goto ee
cA:
	hr = 1280
	goto cB
cC:
	dk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if A != 0 {
		goto eh
	}
	hs = 0
ei:
	ht = *(*int32)(unsafe.Add(a, uint32(dk+hs)))
	lf = *(*int32)(unsafe.Add(a, uint32(dk+ht<<2)))
	if A != 0 {
		goto ej
	}
	hu = 0
ek:
	hM = ht
	ds = lf & -129
	hN = dk
	dt = hu
	goto cO
eh:
	hs = 4
	goto ei
ej:
	hu = 256
	goto ek
Z:
	hD = bC - 1
	if hD == W {
		bF = W
		goto u
	}
	dp = hD
	dq = dm + (aj - hx)
el:
	hE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if hE&128 == 0 {
		bD = dp
		aQ = hE
		goto Y
	}
	hF = dp - 1
	if hF != W {
		dp = hF
		dq = dq - 4
		goto el
	}
	bF = W
	goto u
cF:
	hC = dn + 1
	if hC != aP {
		dn = hC
		do = do + 4
		goto cE
	}
	goto Z
cG:
	bE = W
	goto cH
cI:
	dr = bD
	goto cJ
cK:
	hK = hG
	goto cL
cM:
	hL = hK
	goto cN
cP:
	du = hN + hM<<2
	dv = ds
	hP = dt
em:
	if int32(uint32(dv)>>16) == A {
		goto en
	}
	dw = hP
eo:
	li = *(*int32)(unsafe.Add(a, uint32(du)))
	hQ = li & -129
	if uint32(hQ) < uint32(hO) {
		du = du + 4
		dv = hQ
		hP = dw
		goto em
	}
	hR = dw
	goto cQ
en:
	dw = dv
	goto eo
cT:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lW = *(*int64)(unsafe.Add(a, uint32(lk+dA<<3)))
	aZ = lW
	goto cU
aa:
	dA = base.I32_wrap_i64(int64(uint64(aZ)>>28)) & 1048575
	goto cS
cV:
	hT = 1280
	goto cW
dv:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+476))
	je = aa
ep:
	hV = base.I32_wrap_i64(int64(uint64(je)>>28)) & 1048575
	if lo <= hV {
		goto eq
	}
	hW = 3
	ea = *(*int64)(unsafe.Add(a, uint32(ln+hV<<(uint(hW)%32))))
	hX = base.I32_wrap_i64(ea) & hW
	if 1 < uint32(hX) {
		je = ea
		goto ep
	}
	hY = hX
	aq = ea
	goto dw
eq:
	ed = 0
	D = 1280
	goto ai
dx:
	dB = base.I32_wrap_i64(int64(uint64(aq) >> 48))
	goto dy
dz:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+476))
	jf = aq
er:
	h0 = base.I32_wrap_i64(int64(uint64(jf)>>28)) & 1048575
	if lp <= h0 {
		goto es
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+488))
	eb = *(*int64)(unsafe.Add(a, uint32(lq+h0<<3)))
	if eb&3 != 0 {
		jf = eb
		goto er
	}
	ec = eb
	goto dA
es:
	ed = 0
	D = dB
	goto ai
dB:
	h1 = 0
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	if E == h1 {
		goto et
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	h3 = 1
	h4 = ls - h3
	dC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if h4 <= dC+h3 {
		bJ = dC
		goto z
	}
	h5 = 4
	X = dC
	aS = h4
eu:
	h6 = 2
	bG = base.I32_div_s(X+aS, h6)
	dD = bG << (uint(h6) % 32)
	h7 = *(*int32)(unsafe.Add(a, uint32(F+dD)))
	if h7&128 == 0 {
		bH = bG
		aT = h7
		goto an
	}
	h8 = bG + 1
	if h8 == aS {
		goto ao
	}
	dE = h8
	dF = dD + (F + h5)
ev:
	h9 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if h9&128 != 0 {
		goto ew
	}
	bH = dE
	aT = h9
an:
	lt = base.B2i32(uint32(E) < uint32(aT&-256))
	if uint32(E) < uint32(aT&-256) {
		goto ex
	}
	bI = bH
ey:
	if uint32(E) < uint32(aT&-256) {
		goto ez
	}
	dI = aS
eA:
	if bI+1 < dI {
		X = bI
		aS = dI
		goto eu
	}
	bJ = bI
z:
	ie = 83887360
	ig = bJ + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(F+ig<<2)))
	if uint32(ie) <= uint32(dJ) {
		goto eB
	}
	ih = dJ
eC:
	if dJ&128 != 0 {
		goto eD
	}
	ii = 83887360
eE:
	ij = ig
	ik = 256
	il = ii
eF:
	im = int32(uint32(il) >> 16)
	if uint32(im) < uint32(D) {
		goto eG
	}
	ip = ik
eH:
	iR = ip
	goto dT
et:
	h2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(F+h2<<2)))
	ij = h2
	ik = h1
	il = lr
	goto eF
ao:
	ib = bG - 1
	if ib == X {
		bJ = X
		goto z
	}
	dG = ib
	dH = dD + (F - h5)
eI:
	ic = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ic&128 == 0 {
		bH = dG
		aT = ic
		goto an
	}
	id = dG - 1
	if id != X {
		dG = id
		dH = dH - 4
		goto eI
	}
	bJ = X
	goto z
ew:
	ia = dE + 1
	if ia != aS {
		dE = ia
		dF = dF + 4
		goto ev
	}
	goto ao
ex:
	bI = X
	goto ey
ez:
	dI = bH
	goto eA
eB:
	ih = ie
	goto eC
eD:
	ii = ih
	goto eE
eG:
	in = im
	dK = F + ij<<2
eJ:
	lu = *(*int32)(unsafe.Add(a, uint32(dK)))
	io = int32(uint32(lu) >> 16)
	if uint32(io) < uint32(D) {
		in = io
		dK = dK + 4
		goto eJ
	}
	ip = in
	goto eH
dC:
	iq = 1280
	goto dD
dE:
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if D != 0 {
		goto eK
	}
	ir = 0
eL:
	is = *(*int32)(unsafe.Add(a, uint32(dL+ir)))
	lv = *(*int32)(unsafe.Add(a, uint32(dL+is<<2)))
	if D != 0 {
		goto eM
	}
	it = 0
eN:
	iL = is
	dT = lv & -129
	iM = dL
	dU = it
	goto dQ
eK:
	ir = 4
	goto eL
eM:
	it = 256
	goto eN
ak:
	iC = bK - 1
	if iC == Y {
		bN = Y
		goto x
	}
	dQ = iC
	dR = dN + (ak - iw)
eO:
	iD = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iD&128 == 0 {
		bL = dQ
		aV = iD
		goto aj
	}
	iE = dQ - 1
	if iE != Y {
		dQ = iE
		dR = dR - 4
		goto eO
	}
	bN = Y
	goto x
dH:
	iB = dO + 1
	if iB != aU {
		dO = iB
		dP = dP + 4
		goto dG
	}
	goto ak
dI:
	bM = Y
	goto dJ
dK:
	dS = bL
	goto dL
dM:
	iJ = iF
	goto dN
dO:
	iK = iJ
	goto dP
dR:
	dV = iM + iL<<2
	dW = dT
	iO = dU
eP:
	if int32(uint32(dW)>>16) == D {
		goto eQ
	}
	dX = iO
eR:
	ly = *(*int32)(unsafe.Add(a, uint32(dV)))
	iP = ly & -129
	if uint32(iP) < uint32(iN) {
		dV = dV + 4
		dW = iP
		iO = dX
		goto eP
	}
	iQ = dX
	goto dS
eQ:
	dX = dW
	goto eR
cX:
	G = int32(uint32(iS)>>8) & 3
	o = al
	goto f
cY:
	G = 0
	o = al
	goto f
cZ:
	G = 1
	o = al
	goto f
c0:
	iT = 15
	goto c1
aL:
	*(*int32)(unsafe.Add(a, uint32(R))) = 9005541
	h = z
	goto c
}
func Fn24407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cD, gF, g, gG, gH, cE, gI, gJ, aT, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, b, gT, gU, cF, cG, cH, gV, p, gW, cI, aU, cJ, B, P int32
	var cK, cL, aV, Q, cM, cN, aW, gX, cO, gY, cP, v, aX, gZ, aY, cQ int32
	var C, aZ, g0, a0, l, a1, a2, cR, cS, g1, cT, a3, cU, cV, D, cW int32
	var a4, g2, cX, a5, g3, cY, R, cZ, c0, a6, c1, g4, a7, c2, c3, c4 int32
	var a8, c5, S, g5, c6, c7, T, U, c8, a9, c9, ba, g6, g7, da, g8 int32
	var g9, db, ha, bb, bc, dc, bd, dd, hb, hc, hd, he, hf, de, V, W int32
	var be, df, X, hg, hh, bf, hi, Y, dg, dh, bg, di, dj, dk, dl, dm int32
	var dn, i, do, hj, dp, dq, Z, dr, bh, hk, ds, hl, dt, du, dv, dw int32
	var aa, dx, dy, E, bi, ab, hm, bj, hn, ac, dz, dA, bk, dB, dC, dD int32
	var dE, dF, dG, bl, ho, dH, dI, bm, bn, dJ, hp, dK, dL, bo, dM, ad int32
	var hq, bp, dN, hr, dO, hs, w, bq, ht, br, dP, n, hu, hv, hw, hx int32
	var dQ, hy, dR, dS, hz, hA, dT, dU, dV, bs, hB, hC, dW, hD, dX, ae int32
	var af, bt, ag, hE, bu, hF, ah, dY, dZ, bv, d0, d1, d2, d3, d4, d5 int32
	var bw, bx, hG, ai, hH, d6, d7, d8, by, d9, ea, eb, F, ec, bz, aj int32
	var hI, bA, hJ, ak, ed, ee, bB, ef, eg, eh, ei, ej, ek, bC, el, bD int32
	var hK, q, em, en, eo, bE, hL, al, ep, am, eq, hM, er, es, et, f int32
	var r, s, eu, an, ev, bF, ew, bG, ex, G, ey, bH, ao, hN, bI, hO int32
	var ap, ez, eA, bJ, eB, eC, eD, eE, eF, eG, bK, bL, bM, bN, bO, aq int32
	var bP, hP, H, hQ, hR, eH, hS, eI, eJ, I, hT, hU, eK, hV, hW, hX int32
	var hY, hZ, h0, h1, bQ, eL, eM, h2, eN, bR, eO, eP, J, eQ, bS, ar int32
	var h3, bT, h4, as, eR, eS, bU, eT, eU, eV, eW, eX, eY, bV, K, bW int32
	var h5, h6, eZ, e0, h7, e1, h8, h9, ia, ib, ic, id, ie, ig, ih, bX int32
	var bY, bZ, e2, ii, j, ij, o, e3, at, c, ik, h, au, il, e4, im int32
	var in, io, ip, L, iq, b0, e5, e6, ir, is, it, e7, iu, iv, x, iw int32
	var e8, b1, e9, fa, N, b2, ix, fb, b3, iy, fc, av, fd, fe, b4, ff int32
	var iz, b5, fg, fh, fi, b6, fj, aw, iA, fk, fl, ax, b7, iB, fm, fn int32
	var b8, iC, iD, ay, iE, fo, fp, iF, iG, fq, fr, iH, O, fs, iI, e int32
	var iJ, d, iK, iL, iM, iN, iO, iP, iQ, iR, ft, b9, iS, fu, az, iT int32
	var fv, ca, iU, fw, aA, cb, fx, iV, cc, fy, fz, fA, cd, fB, aB, iW int32
	var fC, fD, aC, u, fE, ce, iX, fF, aD, iY, fG, cf, iZ, fH, aE, cg int32
	var fI, i0, ch, fJ, fK, fL, ci, fM, aF, i1, fN, fO, aG, t, fP, fQ int32
	var i2, i3, i4, aH, i5, fR, i6, fS, aI, i7, fT, cj, i8, fU, aJ, ck int32
	var fV, i9, cl, fW, fX, fY, cm, fZ, aK, ja, f0, f1, aL, y, f2, f3 int32
	var f4, cn, f5, f6, f7, jb, jc, jd, je, jf, jg, jh, ji, jj, z, f8 int32
	var jk, jl, jm, jn, jo, jp, jq, f9, jr, ga, co, js, jt, ju, jv, jw int32
	var jx, gb, jy, jz, gc, jA, gd, cp, jB, jC, jD, jE, aM, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, cq, aN, jP, jQ, jR, jS, ge, aO, jT int32
	var jU, jV, cr, jW, jX, jY, jZ, j0, j1, j2, gf, gg, cs, j3, gh, j4 int32
	var j5, j6, gi, j7, j8, j9, gj, ka, kb, kc, kd, ke, aP, kf, kg, kh int32
	var ki, k, kj, ct, kk, aQ, gk, gl, kl, km, cu, gm, A, cv, gn, kn int32
	var gp, ko, gq, cw, kp, cx, gr, gs, kq, gt, kr, ks, gu, kt, gv, ku int32
	var kv, kw, kx, ky, gw, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int32
	var gx, gy, cy, cz, gz, gA, gB, gC, gD, cA, cB, kJ, aR, kK, kL, kM int64
	var aS, cC, gE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g6, g8, hb, hd, hz, hB, hT, iF, iQ, jh, jn, jp, js, jy, jB, jH
	_, _, _, _, _, _, _, _ = jM, jZ, j7, ku, kx, kD, kF, kH
	cD = 0
	gF = m.G0
	g = gF - 144
	m.G0 = g
	base.MemoryFill(m, l3, cD, int32(72))
	gG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cD < gG {
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if gH != 0 {
		goto e
	}
	cE = Fn25405(m, 2436)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if cE == 0 {
		goto J
	}
	aT = Fn23027(m, cE, l0+128, l4)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gL <= 0 {
		goto K
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aT)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	m.T0[gN].(func(*base.Module, int32))(m, aT)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
e:
	Fn24408(m, l0, l4)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	Fn24409(m, l0, l4)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gR {
		goto m
	}
	if l2 != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l2
	b = Fn26640(m, g+80, l1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cF < 0 {
		goto N
	}
	cG = cF >> 5
O:
	if cG == 0 {
		goto P
	}
	cH = 0
	gV = m.G0
	p = gV + -64
	m.G0 = p
	gW = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(p))) = 24307284
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aU < cH {
		goto Q
	}
	cJ = aU >> 5
R:
	if cJ <= 0 {
		goto n
	}
	B = cH
	P = aU
	cK = cI
S:
	cL = base.I32_extend16_s(P)
	if cL < 0 {
		goto T
	}
	aV = cL >> 5
U:
	if aV <= B {
		l = B
		a1 = P
		goto o
	}
	Q = B
	cM = P
	cN = aV
	aW = B << 1
V:
	if uint32(Q) < uint32(cN) {
		goto W
	}
	cP = 65535
X:
	v = cP & 65535
	aX = 0
	if v < aX {
		aY = aX
		goto p
	}
	if uint32(v) <= 255 {
		goto Y
	}
	if 27 < uint32(v-8206) {
		aY = aX
		goto p
	}
	aY = base.B2i32(uint32(v-8232) < 4294967272)
p:
	cQ = aY
Z:
	C = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if base.B2i32(cQ == 0)&base.B2i32(v != 59) != 0 {
		l = Q
		a1 = C
		goto o
	}
	aZ = Q + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C < 0 {
		goto aa
	}
	a0 = C >> 5
ab:
	if aZ < a0 {
		Q = aZ
		cM = C
		cN = a0
		aW = aW + 2
		goto V
	}
	l = aZ
	a1 = C
o:
	a2 = base.I32_extend16_s(a1)
	cR = a2 >> 5
	cS = 59
	if l < 0 {
		goto ac
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 < 0 {
		goto ad
	}
	a3 = cR
ae:
	if l < a3 {
		goto af
	}
	cU = a3
ag:
	cV = cT
	D = cU
ah:
	if a2 < 0 {
		goto ai
	}
	cW = cR
aj:
	a4 = cW - D
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cX&2 != 0 {
		goto ak
	}
	a5 = g2
al:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cY = base.I32_extend16_s(cX)
	if cY < 0 {
		goto am
	}
	R = cY >> 5
an:
	if D < R {
		goto ao
	}
	cZ = R
ap:
	c0 = 0
	if c0 <= D {
		goto aq
	}
	a6 = c0
ar:
	c1 = 0
	g4 = m.G0
	a7 = g4 - 16
	m.G0 = a7
	*(*uint16)(unsafe.Add(a, uint32(a7)+14)) = uint16(cS)
	c2 = R - a6
	if a4 < c2 {
		goto as
	}
	c3 = c2
at:
	c4 = 0
	if c4 <= a4 {
		goto au
	}
	a8 = c4
av:
	if a8 <= 0 {
		T = c1
		goto q
	}
	c5 = a8 << 1
	S = a5 + a6<<1
aw:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if cS == g5 {
		goto ax
	}
	c6 = 2
	c7 = c5 - c6
	if c7 != 0 {
		c5 = c7
		S = S + c6
		goto aw
	}
	T = c1
q:
	m.G0 = a7 + 16
	if T != 0 {
		goto ay
	}
	U = -1
az:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	c9 = a9 >> 5
	if a9 < 0 {
		goto aA
	}
	ba = c9
aB:
	if U == -1 {
		goto aC
	}
	if U < ba {
		goto aD
	}
	bb = l
	bc = a9
	dc = c9
	bd = c8
aE:
	if bc < 0 {
		goto aF
	}
	dd = dc
aG:
	if bb < dd {
		B = bb
		P = bc
		cK = bd
		goto S
	}
n:
	hb = Fn26641(m, b, p, 0)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn26647(m, p)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	m.G0 = p - -64
	hf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if de < 0 {
		goto aH
	}
	V = de >> 5
aI:
	W = V & (V >> 31)
	be = V - W
	df = -1
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if X&1 != 0 {
		i = df
		goto r
	}
	hg = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	if hg == 0 {
		i = df
		goto r
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X&2 != 0 {
		goto aJ
	}
	bf = hh
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X < 0 {
		goto aL
	}
	Y = X >> 5
aM:
	if W < Y {
		goto aN
	}
	dg = Y
aO:
	dh = 0
	if dh <= W {
		goto aP
	}
	bg = dh
aQ:
	di = Y - bg
	if be < di {
		goto aR
	}
	dj = di
aS:
	dk = 0
	if dk <= be {
		goto aT
	}
	dl = dk
aU:
	dm = Fn26890(m, bf+bg<<1, dl, 23933296, -1)
	a = m.M
	if dm != 0 {
		goto aV
	}
	dn = -1
aW:
	i = dn
r:
	switch i + 1 {
	case 0:
		goto c
	case 1:
		goto aX
	default:
	}
	dp = i - 1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	dr = Z >> 5
	if Z < 0 {
		goto aY
	}
	bh = dr
aZ:
	if uint32(bh) <= uint32(dp) {
		goto c
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z&2 != 0 {
		goto a0
	}
	ds = hk
a1:
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(dp<<1+ds))))
	if hl != 59 {
		goto c
	}
	dt = 0
	if i < dt {
		dy = bh
		E = dt
		goto a2
	}
	du = dr
	dv = Z
	dw = dq
a3:
	if dv < 0 {
		goto a4
	}
	aa = du
a5:
	if i < aa {
		goto a6
	}
	dx = aa
a7:
	dy = aa
	E = dx
a2:
	bi = dy - E
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ab&1 != 0 {
		bl = -1
		goto a8
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab&2 != 0 {
		goto a9
	}
	bj = hm
ba:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab < 0 {
		goto bb
	}
	ac = ab >> 5
bc:
	if E < ac {
		goto bd
	}
	dz = ac
be:
	dA = 0
	if dA <= E {
		goto bf
	}
	bk = dA
bg:
	dB = ac - bk
	if bi < dB {
		goto bh
	}
	dC = dB
bi:
	dD = 0
	if dD <= bi {
		goto bj
	}
	dE = dD
bk:
	dF = Fn26890(m, bj+bk<<1, dE, 23933330, 2)
	a = m.M
	if dF != 0 {
		goto bl
	}
	dG = -1
bm:
	bl = dG
a8:
	if bl == -1 {
		goto bn
	}
	bm = bl
bo:
	bn = 0
bp:
	dJ = bn + 2
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[66]))))
	if hp != 0 {
		bn = dJ
		goto bp
	}
	dK = (dJ-2)>>1 + i
	dL = 1
	bo = dK << (uint(dL) % 32)
	dM = dK - dL
bq:
	ad = dM + 1
	hq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bp < 0 {
		goto br
	}
	dN = bp >> 5
bs:
	if uint32(ad) < uint32(dN) {
		goto bt
	}
	w = 65535
bu:
	bq = 0
	if w < bq {
		br = bq
		goto s
	}
	if uint32(w) <= 255 {
		goto bv
	}
	if 27 < uint32(w-8206) {
		br = bq
		goto s
	}
	br = base.B2i32(uint32(w-8232) < 4294967272)
s:
	dP = br
bw:
	if dP != 0 {
		bo = bo + 2
		dM = ad
		goto bq
	}
	n = Fn25405(m, 64)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if n != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
b:
	kH = Fn26647(m, b)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
m:
	m.G0 = g + 144
	return
a:
	return
J:
	gJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gJ {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aT
	goto e
L:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = gS + 1
	goto M
N:
	cG = gU
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
Q:
	cJ = cI
	goto R
T:
	aV = cK
	goto U
W:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cM&2 != 0 {
		goto by
	}
	cO = gX
bz:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(cO+aW))))
	cP = gY
	goto X
by:
	cO = b + 6
	goto bz
Y:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[67]))))
	cQ = int32(uint32(gZ)>>2) & 1
	goto Z
aa:
	a0 = g0
	goto ab
ac:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cV = g1
	D = 0
	goto ah
ad:
	a3 = cT
	goto ae
af:
	cU = l
	goto ag
ai:
	cW = cV
	goto aj
ak:
	a5 = b + 6
	goto al
am:
	R = g3
	goto an
ao:
	cZ = D
	goto ap
aq:
	a6 = cZ
	goto ar
as:
	c3 = a4
	goto at
au:
	a8 = c3
	goto av
ax:
	T = S
	goto q
ay:
	U = (T - a5) >> 1
	goto az
aA:
	ba = c8
	goto aB
aC:
	g6 = Fn26686(m, p, b, l, ba-l)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto n
aD:
	da = U + 1
	g8 = Fn26686(m, p, b, l, da-l)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	db = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = da
	bc = db
	dc = db >> 5
	bd = ha
	goto aE
aF:
	dd = bd
	goto aG
c:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = dW
	hD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dX < dW {
		goto bA
	}
	ae = dX >> 5
bB:
	af = ae & (ae >> 31)
	bt = ae - af
	ag = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ag&1 != 0 {
		bw = -1
		goto bC
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag&2 != 0 {
		goto bD
	}
	bu = hE
bE:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag < 0 {
		goto bF
	}
	ah = ag >> 5
bG:
	if af < ah {
		goto bH
	}
	dY = ah
bI:
	dZ = 0
	if dZ <= af {
		goto bJ
	}
	bv = dZ
bK:
	d0 = ah - bv
	if bt < d0 {
		goto bL
	}
	d1 = d0
bM:
	d2 = 0
	if d2 <= bt {
		goto bN
	}
	d3 = d2
bO:
	d4 = Fn26890(m, bu+bv<<1, d3, 23933330, 2)
	a = m.M
	if d4 != 0 {
		goto bP
	}
	d5 = -1
bQ:
	bw = d5
bC:
	if bw != -1 {
		goto bR
	}
bS:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = el + 1
	bD = Fn25405(m, el<<2+8)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bD
	if bD != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
aX:
	do = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	du = do >> 5
	dv = do
	dw = hj
	goto a3
aH:
	V = hf
	goto aI
aJ:
	bf = b + 6
	goto aK
aL:
	Y = hi
	goto aM
aN:
	dg = W
	goto aO
aP:
	bg = dg
	goto aQ
aR:
	dj = be
	goto aS
aT:
	dl = dj
	goto aU
aV:
	dn = (dm - bf) >> 1
	goto aW
aY:
	bh = dq
	goto aZ
a0:
	ds = b + 6
	goto a1
a4:
	aa = dw
	goto a5
a6:
	dx = i
	goto a7
a9:
	bj = b + 6
	goto ba
bb:
	ac = hn
	goto bc
bd:
	dz = E
	goto be
bf:
	bk = dz
	goto bg
bh:
	dC = bi
	goto bi
bj:
	dE = dC
	goto bk
bl:
	dG = (dF - bj) >> 1
	goto bm
bn:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dH = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dH < 0 {
		goto bU
	}
	dI = dH >> 5
bV:
	bm = dI - 1
	goto bo
bU:
	dI = ho
	goto bV
br:
	dN = hq
	goto bs
bt:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp&2 != 0 {
		goto bW
	}
	dO = hr
bX:
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(dO+bo))))
	w = hs
	goto bu
bW:
	dO = b + 6
	goto bX
bv:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[67]))))
	dP = int32(uint32(ht)>>2) & 1
	goto bw
t:
	bs = 0
	hB = Fn26644(m, b, i, dT, bs, bs, bs)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto c
bx:
	hv = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = n
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if hw&1 != 0 {
		goto bY
	}
bZ:
	dQ = 0
	hy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if dR < dQ {
		goto b0
	}
	dS = dR >> 5
b1:
	hz = Fn26684(m, n, dQ, dS, b, ad, bm-ad)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	dT = bm - i + 1
	if 0 < i {
		goto t
	}
	if dT != 2147483647 {
		goto t
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if dU&1 != 0 {
		goto b2
	}
	dV = dU & 30
b3:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dV)
	goto c
bY:
	hx = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hx)
	goto bZ
b0:
	dS = hy
	goto b1
b2:
	dV = 2
	goto b3
bA:
	ae = hD
	goto bB
bD:
	bu = b + 6
	goto bE
bF:
	ah = hF
	goto bG
bH:
	dY = af
	goto bI
bJ:
	bv = dY
	goto bK
bL:
	d1 = bt
	goto bM
bN:
	d3 = d1
	goto bO
bP:
	d5 = (d4 - bu) >> 1
	goto bQ
bR:
	bx = bw
b4:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = hG + 1
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bx <= -2 {
		goto b5
	}
	d6 = bx + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d8 = ai >> 5
	if ai < 0 {
		goto b6
	}
	by = d8
b7:
	if d6 < by {
		goto b8
	}
	d9 = by
b9:
	ea = d7
	eb = d8
	F = d9
ca:
	if ai < 0 {
		goto cb
	}
	ec = eb
cc:
	bz = ec - F
	aj = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aj&1 != 0 {
		bC = -1
		goto cd
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aj&2 != 0 {
		goto ce
	}
	bA = hI
cf:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj < 0 {
		goto cg
	}
	ak = aj >> 5
ch:
	if F < ak {
		goto ci
	}
	ed = ak
cj:
	ee = 0
	if ee <= F {
		goto ck
	}
	bB = ee
cl:
	ef = ak - bB
	if bz < ef {
		goto cm
	}
	eg = ef
cn:
	eh = 0
	if eh <= bz {
		goto co
	}
	ei = eh
cp:
	ej = Fn26890(m, bA+bB<<1, ei, 23933330, 2)
	a = m.M
	if ej != 0 {
		goto cq
	}
	ek = -1
cr:
	bC = ek
cd:
	if bC != -1 {
		bx = bC
		goto b4
	}
	goto bS
b5:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ea = hH
	eb = ai >> 5
	F = 0
	goto ca
b6:
	by = d7
	goto b7
b8:
	d9 = d6
	goto b9
cb:
	ec = ea
	goto cc
ce:
	bA = b + 6
	goto cf
cg:
	ak = hJ
	goto ch
ci:
	ed = F
	goto cj
ck:
	bB = ed
	goto cl
cm:
	eg = bz
	goto cn
co:
	ei = eg
	goto cp
cq:
	ek = (ej - bA) >> 1
	goto cr
u:
	en = q << 6
	if 67108863 < uint32(q) {
		goto cs
	}
	eo = en | 4
ct:
	bE = Fn25405(m, eo)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if bE != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto b
bT:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if q < 0 {
		goto u
	}
	em = q<<2 + 4
	if em != 0 {
		goto cv
	}
cw:
	if q != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
cv:
	base.MemoryFill(m, bD, int32(0), em)
	goto cw
cs:
	eo = -1
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(bE))) = q
	al = bE + 4
	ep = q & 7
	if ep != 0 {
		goto cx
	}
	et = al
cy:
	if 7 <= uint32((q-1)&67108863) {
		goto cz
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = al
	an = 0
	ev = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	ew = bF >> 5
	if bF < an {
		goto cB
	}
	bG = ew
cC:
	ex = 0
	if bG <= ex {
		goto cD
	}
	G = ex
cE:
	if bF < 0 {
		goto cF
	}
	ey = ew
cG:
	bH = ey - G
	ao = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ao&1 != 0 {
		bK = -1
		goto cH
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao&2 != 0 {
		goto cI
	}
	bI = hN
cJ:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao < 0 {
		goto cK
	}
	ap = ao >> 5
cL:
	if G < ap {
		goto cM
	}
	ez = ap
cN:
	eA = 0
	if eA <= G {
		goto cO
	}
	bJ = eA
cP:
	eB = ap - bJ
	if bH < eB {
		goto cQ
	}
	eC = eB
cR:
	eD = 0
	if eD <= bH {
		goto cS
	}
	eE = eD
cT:
	eF = Fn26890(m, bI+bJ<<1, eE, 23933330, 2)
	a = m.M
	if eF != 0 {
		goto cU
	}
	eG = -1
cV:
	bK = eG
cH:
	if bK != -1 {
		goto cW
	}
	K = an
	bW = an
cX:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if eZ < 0 {
		goto cY
	}
	e0 = eZ >> 5
cZ:
	Fn23933(m, h5+K<<6, b, bW, e0-bW)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	e1 = Fn25405(m, 124)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if e1 == 0 {
		goto c0
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ib = Fn24100(m, e1, l0, ia, K, l4)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(id+K<<2))) = ib
	ie = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ie {
		goto b
	}
	Fn24410(m, l0)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < ih {
		goto c1
	}
c2:
	if l2 == 0 {
		goto i
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l2)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	kd = m.T0[kc].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd <= 0 {
		goto i
	}
	aP = 0
c3:
	kf = *(*int32)(unsafe.Add(a, uint32(l2)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+16))
	kh = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, l2, aP)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = kh
	k = g + 16
	kj = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(kj)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24307284
	ct = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ct == 0 {
		goto c4
	}
	aQ = Fn26892(m, ct)
	a = m.M
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if aQ <= 1023 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aQ
	gl = gk | -32
c6:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ct
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(gl)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aQ + 1
c7:
	kl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < km {
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cu == 0 {
		goto v
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cu)))
	if gm != 0 {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
v:
	ku = Fn26647(m, k)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
i:
	kD = Fn26653(m, l0+196, l1)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto b
cx:
	am = al
	eq = ep
da:
	hM = 2
	*(*uint16)(unsafe.Add(a, uint32(am+4))) = uint16(hM)
	*(*int32)(unsafe.Add(a, uint32(am))) = 24307284
	er = am - -64
	es = eq - 1
	if es != 0 {
		am = er
		eq = es
		goto da
	}
	et = er
	goto cy
cz:
	f = et
db:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(f+452))) = uint16(r)
	s = 24307284
	*(*int32)(unsafe.Add(a, uint32(f+448))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+388))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+384))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+324))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+320))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+260))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+256))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+196))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+192))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+132))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+128))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+68))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+4))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	eu = f + 512
	if eu != al+en {
		f = eu
		goto db
	}
	goto cA
cB:
	bG = ev
	goto cC
cD:
	G = bG
	goto cE
cF:
	ey = ev
	goto cG
cI:
	bI = b + 6
	goto cJ
cK:
	ap = hO
	goto cL
cM:
	ez = G
	goto cN
cO:
	bJ = ez
	goto cP
cQ:
	eC = bH
	goto cR
cS:
	eE = eC
	goto cT
cU:
	eG = (eF - bI) >> 1
	goto cV
cW:
	bL = 0
	bM = bL
	bN = an
	bO = bL
	aq = bL
	bP = bK
dc:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	H = hP + bO
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if hQ&1 != 0 {
		goto dd
	}
de:
	eH = 0
	hS = *(*int32)(unsafe.Add(a, uint32(H+8)))
	eI = int32(*(*int16)(unsafe.Add(a, uint32(H+4))))
	if eI < eH {
		goto df
	}
	eJ = eI >> 5
dg:
	I = bP + 1
	hT = Fn26684(m, H, eH, eJ, b, bM, I-bM)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	eK = Fn25405(m, 124)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if eK == 0 {
		goto dh
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	hY = Fn24100(m, eK, l0, hX, bN, l4)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(h0+aq))) = hY
	h1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h1 {
		goto b
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	eL = bQ >> 5
	eM = bN + 1
	if bP <= -2 {
		goto di
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bQ < 0 {
		goto dj
	}
	bR = eL
dk:
	if I < bR {
		goto dl
	}
	eO = bR
dm:
	eP = eN
	J = eO
dn:
	if bQ < 0 {
		goto do
	}
	eQ = eL
dp:
	bS = eQ - J
	ar = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ar&1 != 0 {
		bV = -1
		goto dq
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar&2 != 0 {
		goto dr
	}
	bT = h3
ds:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar < 0 {
		goto dt
	}
	as = ar >> 5
du:
	if J < as {
		goto dv
	}
	eR = as
dw:
	eS = 0
	if eS <= J {
		goto dx
	}
	bU = eS
dy:
	eT = as - bU
	if bS < eT {
		goto dz
	}
	eU = eT
dA:
	eV = 0
	if eV <= bS {
		goto dB
	}
	eW = eV
dC:
	eX = Fn26890(m, bT+bU<<1, eW, 23933330, 2)
	a = m.M
	if eX != 0 {
		goto dD
	}
	eY = -1
dE:
	bV = eY
dq:
	if bV != -1 {
		bM = I
		bN = eM
		bO = bO - -64
		aq = aq + 4
		bP = bV
		goto dc
	}
	K = eM
	bW = I
	goto cX
dd:
	hR = 2
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(hR)
	goto de
df:
	eJ = hS
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(hW+aq))) = 0
	goto b
di:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eP = h2
	J = 0
	goto dn
dj:
	bR = eN
	goto dk
dl:
	eO = I
	goto dm
do:
	eQ = eP
	goto dp
dr:
	bT = b + 6
	goto ds
dt:
	as = h4
	goto du
dv:
	eR = J
	goto dw
dx:
	bU = eR
	goto dy
dz:
	eU = bS
	goto dA
dB:
	eW = eU
	goto dC
dD:
	eY = (eX - bT) >> 1
	goto dE
cY:
	e0 = h6
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(h9+K<<2))) = 0
	goto b
c1:
	bX = 0
	bY = bX
	bZ = bX
	e2 = bX
dF:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(ii+bY)))
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = ij + bZ
	e3 = 0
	at = m.G0
	c = at + -64
	m.G0 = c
	ik = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ik <= e3 {
		goto dG
	}
dH:
	m.G0 = c - -64
	j9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j9 {
		goto b
	}
	gj = e2 + 1
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if gj < ka {
		bY = bY + 4
		bZ = bZ - -64
		e2 = gj
		goto dF
	}
	goto c2
dG:
	h = j + 68
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < au {
		goto dI
	}
dJ:
	iv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	x = e3
dK:
	iw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e8 = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if e8 < 0 {
		goto dL
	}
	b1 = e8 >> 5
dM:
	if x < b1 {
		goto dN
	}
	gf = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if gf <= 0 {
		goto f
	}
	gg = gf
	cs = 0
	aS = 0
dO:
	j3 = *(*int32)(unsafe.Add(a, uint32(h)))
	gh = *(*int32)(unsafe.Add(a, uint32(j3+cs)))
	cC = *(*int64)(unsafe.Add(a, uint32(gh)))
	if cC == 0 {
		goto dP
	}
	if aS <= cC {
		gE = cC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
f:
	j7 = Fn26647(m, c)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto dH
dI:
	il = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if il == au {
		goto dQ
	}
	ip = *(*int32)(unsafe.Add(a, uint32(h)))
	L = ip
dR:
	if L != 0 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	b0 = L
	e5 = au
dU:
	e6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if e6 != 0 {
		goto dV
	}
dW:
	e7 = e5 - 1
	if e7 != 0 {
		b0 = b0 + 4
		e5 = e7
		goto dU
	}
	Fn25407(m, L)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto dJ
dQ:
	e4 = au + 10
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e4
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	in = Fn25406(m, im, e4<<2)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	L = in
	goto dR
dS:
	iq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(L+iq<<2))) = 0
	goto dT
dV:
	ir = Fn24207(m, e6)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	Fn24872(m, ir)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto dW
dL:
	b1 = iw
	goto dM
dN:
	e9 = 59
	fa = 0
	if fa < x {
		goto dX
	}
	N = fa
dY:
	b2 = b1 - N
	ix = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if fb&2 != 0 {
		goto dZ
	}
	b3 = ix
d0:
	iy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fc = base.I32_extend16_s(fb)
	if fc < 0 {
		goto d1
	}
	av = fc >> 5
d2:
	if N < av {
		goto d3
	}
	fd = av
d4:
	fe = 0
	if fe <= N {
		goto d5
	}
	b4 = fe
d6:
	ff = 0
	iz = m.G0
	b5 = iz - 16
	m.G0 = b5
	*(*uint16)(unsafe.Add(a, uint32(b5)+14)) = uint16(e9)
	fg = av - b4
	if b2 < fg {
		goto d7
	}
	fh = fg
d8:
	fi = 0
	if fi <= b2 {
		goto d9
	}
	b6 = fi
ea:
	if b6 <= 0 {
		ax = ff
		goto x
	}
	fj = b6 << 1
	aw = b3 + b4<<1
eb:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if e9 == iA {
		goto ec
	}
	fk = 2
	fl = fj - fk
	if fl != 0 {
		fj = fl
		aw = aw + fk
		goto eb
	}
	ax = ff
x:
	m.G0 = b5 + 16
	if ax != 0 {
		goto ed
	}
	b7 = -1
ee:
	if b7 == -1 {
		goto ef
	}
	b8 = b7
eg:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if iC&1 != 0 {
		goto eh
	}
ei:
	ay = 0
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fo = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fo < ay {
		goto ej
	}
	fp = fo >> 5
ek:
	iF = Fn26684(m, c, ay, fp, o, x, b8-x)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if fq == 0 {
		O = ay
		goto y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(h)))
	if fr == 0 {
		O = ay
		goto y
	}
	iH = *(*int32)(unsafe.Add(a, uint32(fr+fq<<2-4)))
	O = iH
y:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+104))
	iI = m.G0
	e = iI - 144
	m.G0 = e
	iJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iJ {
		goto d
	}
	d = Fn25405(m, 96)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if d != 0 {
		goto el
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
d:
	m.G0 = e + 144
	j2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j2 <= 0 {
		x = b8 + 1
		goto dK
	}
	goto f
dX:
	N = x
	goto dY
dZ:
	b3 = o + 6
	goto d0
d1:
	av = iy
	goto d2
d3:
	fd = N
	goto d4
d5:
	b4 = fd
	goto d6
d7:
	fh = b2
	goto d8
d9:
	b6 = fh
	goto ea
ec:
	ax = aw
	goto x
ed:
	b7 = (ax - b3) >> 1
	goto ee
ef:
	iB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fm = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if fm < 0 {
		goto em
	}
	fn = fm >> 5
en:
	b8 = fn
	goto eg
em:
	fn = iB
	goto en
eh:
	iD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(iD)
	goto ei
ej:
	fp = iE
	goto ek
j:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if cq != aN {
		goto eo
	}
	aO = cq
ep:
	if aO != 0 {
		goto eq
	}
er:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if cr != 0 {
		goto es
	}
et:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	jZ = Fn26647(m, d+16)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	Fn24872(m, d)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto d
g:
	jM = Fn26647(m, e+76)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	Fn24211(m, e+140)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto j
z:
	kM = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 <= kM {
		goto eu
	}
	Fn24101(m, j, d)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto d
A:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aH
	i5 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+80)) = uint16(i5)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 24307284
	fR = 124
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fS < aH {
		goto ev
	}
	aI = fS >> 5
ew:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fT&2 != 0 {
		goto ex
	}
	cj = i7
ey:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fU = base.I32_extend16_s(fT)
	if fU < 0 {
		goto ez
	}
	aJ = fU >> 5
eA:
	if aH < aJ {
		goto eB
	}
	ck = aJ
eC:
	fV = 0
	i9 = m.G0
	cl = i9 - 16
	m.G0 = cl
	*(*uint16)(unsafe.Add(a, uint32(cl)+14)) = uint16(fR)
	fW = aJ - ck
	if aI < fW {
		goto eD
	}
	fX = fW
eE:
	fY = 0
	if fY <= aI {
		goto eF
	}
	cm = fY
eG:
	if cm <= 0 {
		aL = fV
		goto B
	}
	fZ = cm << 1
	aK = cj + ck<<1
eH:
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if fR == ja {
		goto eI
	}
	f0 = 2
	f1 = fZ - f0
	if f1 != 0 {
		fZ = f1
		aK = aK + f0
		goto eH
	}
	aL = fV
B:
	m.G0 = cl + 16
	if aL != 0 {
		goto eJ
	}
	y = -1
eK:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if f2 == 0 {
		goto eL
	}
	gy = base.I64_extend_i32_u(f2)
	if f3&1 != 0 {
		goto eM
	}
	cy = 1
eN:
	f4 = int32(uint32(f3) >> 1)
	if f4 != 0 {
		goto eO
	}
	gD = cy
eP:
	cA = gD
eQ:
	cB = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < cB {
		goto eR
	}
	switch base.I32_wrap_i64(cB) + 4 {
	case 0, 2:
		goto C
	default:
	}
k:
	Fn23933(m, e+76, c, 0, u)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if y < 0 {
		goto eS
	}
	gb = y
eT:
	jy = Fn26686(m, e+76, c, u+1, u^-1+gb)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	gc = t + 1
	jA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gd = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if gd < 0 {
		goto eU
	}
	cp = gd >> 5
eV:
	if gc < cp {
		goto eW
	}
eX:
	Fn24208(m, d, j, e+76, O, l4)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jE {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aM == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 0
	kL = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 0 <= kL {
		goto eY
	}
	Fn24101(m, j, aM)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
D:
	jH = Fn26647(m, e+76)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	Fn24211(m, e+140)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto z
el:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	iL = Fn26640(m, d+16, c)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = fs
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if 32 <= uint32(iN) {
		goto eZ
	}
e0:
	iP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iP {
		goto j
	}
	iQ = Fn26653(m, c, d+16)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ft = 91
	b9 = 0
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fu < b9 {
		goto e1
	}
	az = fu >> 5
e2:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fv&2 != 0 {
		goto e3
	}
	ca = iT
e4:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fw = base.I32_extend16_s(fv)
	if fw < 0 {
		goto e5
	}
	aA = fw >> 5
e6:
	if b9 < aA {
		goto e7
	}
	cb = aA
e8:
	fx = 0
	iV = m.G0
	cc = iV - 16
	m.G0 = cc
	*(*uint16)(unsafe.Add(a, uint32(cc)+14)) = uint16(ft)
	fy = aA - cb
	if az < fy {
		goto e9
	}
	fz = fy
fa:
	fA = 0
	if fA <= az {
		goto fb
	}
	cd = fA
fc:
	if cd <= 0 {
		aC = fx
		goto E
	}
	fB = cd << 1
	aB = ca + cb<<1
fd:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if ft == iW {
		goto fe
	}
	fC = 2
	fD = fB - fC
	if fD != 0 {
		fB = fD
		aB = aB + fC
		goto fd
	}
	aC = fx
E:
	m.G0 = cc + 16
	if aC != 0 {
		goto ff
	}
	u = -1
fg:
	if u < 0 {
		goto F
	}
	fE = 93
	ce = 0
	iX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fF = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fF < ce {
		goto fh
	}
	aD = fF >> 5
fi:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fG&2 != 0 {
		goto fj
	}
	cf = iY
fk:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fH = base.I32_extend16_s(fG)
	if fH < 0 {
		goto fl
	}
	aE = fH >> 5
fm:
	if ce < aE {
		goto fn
	}
	cg = aE
fo:
	fI = 0
	i0 = m.G0
	ch = i0 - 16
	m.G0 = ch
	*(*uint16)(unsafe.Add(a, uint32(ch)+14)) = uint16(fE)
	fJ = aE - cg
	if aD < fJ {
		goto fp
	}
	fK = fJ
fq:
	fL = 0
	if fL <= aD {
		goto fr
	}
	ci = fL
fs:
	if ci <= 0 {
		aG = fI
		goto G
	}
	fM = ci << 1
	aF = cf + cg<<1
ft:
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if fE == i1 {
		goto fu
	}
	fN = 2
	fO = fM - fN
	if fO != 0 {
		fM = fO
		aF = aF + fN
		goto ft
	}
	aG = fI
G:
	m.G0 = ch + 16
	if aG != 0 {
		goto fv
	}
	t = -1
fw:
	if t < u {
		goto F
	}
	gx = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < gx {
		goto fx
	}
	fP = base.I32_wrap_i64(gx)
fy:
	fQ = fP + 6
	if 5 < uint32(fQ) {
		goto A
	}
	if int32(1)<<(uint(fQ)%32)&43 == 0 {
		goto A
	}
F:
	Fn24208(m, d, j, c, O, l4)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i3 {
		goto j
	}
	goto z
eZ:
	Fn24204(m, d, iL, l4)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto e0
e1:
	az = iS
	goto e2
e3:
	ca = at + -58
	goto e4
e5:
	aA = iU
	goto e6
e7:
	cb = b9
	goto e8
e9:
	fz = az
	goto fa
fb:
	cd = fz
	goto fc
fe:
	aC = aB
	goto E
ff:
	u = (aC - ca) >> 1
	goto fg
fh:
	aD = iX
	goto fi
fj:
	cf = at + -58
	goto fk
fl:
	aE = iZ
	goto fm
fn:
	cg = ce
	goto fo
fp:
	fK = aD
	goto fq
fr:
	ci = fK
	goto fs
fu:
	aG = aF
	goto G
fv:
	t = (aG - cf) >> 1
	goto fw
fx:
	fP = -7
	goto fy
ev:
	aI = i6
	goto ew
ex:
	cj = at + -58
	goto ey
ez:
	aJ = i8
	goto eA
eB:
	ck = aH
	goto eC
eD:
	fX = aI
	goto eE
eF:
	cm = fX
	goto eG
eI:
	aL = aK
	goto B
eJ:
	y = (aL - cj) >> 1
	goto eK
eL:
	cA = 0
	goto eQ
eM:
	cy = gy
	goto eN
eO:
	cn = f4
	cz = gy
	gz = cy
fz:
	gA = cz * cz
	if cn&1 != 0 {
		goto fA
	}
	gB = 1
fB:
	gC = gB * gz
	f5 = int32(uint32(cn)>>1) & 32767
	if f5 != 0 {
		cn = f5
		cz = gA
		gz = gC
		goto fz
	}
	gD = gC
	goto eP
fA:
	gB = gA
	goto fB
fC:
	aR = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 <= aR {
		goto fD
	}
	switch base.I32_wrap_i64(aR) + 4 {
	case 0:
		goto fE
	default:
	case 2:
		goto fF
	}
h:
	jl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = jl
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(z)+12)) = uint16(jm)
	jn = Fn26686(m, e+76, c, 0, u)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if 0 <= y {
		goto fG
	}
fH:
	f9 = t + 1
	jr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ga = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ga < 0 {
		goto fI
	}
	co = ga >> 5
fJ:
	if f9 < co {
		goto fK
	}
fL:
	ju = *(*int32)(unsafe.Add(a, uint32(e)+140))
	Fn24208(m, ju, j, e+76, O, l4)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jw {
		goto g
	}
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f8
	goto g
C:
	f7 = Fn25405(m, 96)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if f7 == 0 {
		goto fM
	}
	jd = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(jd)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 24307284
	je = Fn24203(m, f7, fs, e+12, l4)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	Fn24209(m, e+140, je)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = Fn26647(m, e+12)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
fN:
	jj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jj {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if z != 0 {
		goto fC
	}
	f8 = 7
	goto H
eR:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cA != 0 {
		goto fO
	}
	if f6 != 0 {
		f8 = 65810
		goto H
	}
fO:
	if f6 == 0 {
		goto k
	}
	kJ = base.I64_rem_u_s(cB, cA)
	if kJ != 0 {
		goto k
	}
	goto C
fM:
	Fn24209(m, e+140, 0)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto fN
fD:
	*(*int64)(unsafe.Add(a, uint32(z))) = aR
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+120)))
	if jk != 0 {
		goto h
	}
	kK = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = kK + 1
	goto h
fE:
	*(*int64)(unsafe.Add(a, uint32(z))) = aR
	*(*int64)(unsafe.Add(a, uint32(d))) = -2
	goto h
fF:
	*(*int64)(unsafe.Add(a, uint32(z))) = -3
	goto h
fG:
	jp = Fn26686(m, e+76, c, y+1, t+(y^-1))
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto fH
fI:
	co = jr
	goto fJ
fK:
	js = Fn26686(m, e+76, c, f9, co+(t^-1))
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto fL
eS:
	gb = t
	goto eT
eU:
	cp = jA
	goto eV
eW:
	jB = Fn26686(m, e+76, c, gc, cp+(t^-1))
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	goto eX
eY:
	Fn24210(m, h, aM)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto D
eu:
	Fn24210(m, h, d)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto d
eo:
	if aN != 0 {
		goto fP
	}
	ge = cq
fQ:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
	aO = ge
	goto ep
fP:
	jP = *(*int32)(unsafe.Add(a, uint32(aN)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	m.T0[jQ].(func(*base.Module, int32))(m, aN)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ge = jS
	goto fQ
eq:
	jT = *(*int32)(unsafe.Add(a, uint32(aO)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	m.T0[jU].(func(*base.Module, int32))(m, aO)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	goto er
es:
	jW = *(*int32)(unsafe.Add(a, uint32(cr)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	m.T0[jX].(func(*base.Module, int32))(m, cr)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto et
w:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+120)))
	gi = gg - 1
	if gi != 0 {
		gg = gi
		cs = cs + 4
		aS = gE + base.I64_extend_i32_u(base.B2i32(j6 == 0))
		goto dO
	}
	goto f
dP:
	Fn24205(m, gh, aS, l4)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j5 {
		goto f
	}
	gE = aS
	goto w
fR:
	kF = Fn26647(m, k)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b
c4:
	kk = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(kk)
	goto c7
c5:
	gl = gk&31 | aQ<<5
	goto c6
I:
	kw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kw {
		goto fR
	}
	if aP == 0 {
		goto fS
	}
fT:
	kx = Fn26647(m, k)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	gw = aP + 1
	kz = *(*int32)(unsafe.Add(a, uint32(l2)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	kB = m.T0[kA].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if gw < kB {
		aP = gw
		goto c3
	}
	goto i
c8:
	A = gm
	cv = cu + 4
fU:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	if gn&1 != 0 {
		goto fV
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+20)))
	if gp&1 != 0 {
		goto l
	}
	ko = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gq = base.I32_extend16_s(gn)
	if gq < 0 {
		goto fW
	}
	cw = gq >> 5
fX:
	kp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cx = base.I32_extend16_s(gp)
	if cx < 0 {
		goto fY
	}
	gr = cx >> 5
fZ:
	if cw != gr {
		goto l
	}
	gs = A + 4
	kq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cx&2 != 0 {
		goto f0
	}
	gt = kq
f1:
	kr = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+4)))
	if ks&2 != 0 {
		goto f2
	}
	gu = kr
f3:
	kt = Fn27942(m, gu, gt, cw<<1)
	a = m.M
	if kt == 0 {
		goto I
	}
l:
	gv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if gv != 0 {
		A = gv
		cv = cv + 4
		goto fU
	}
	goto c9
fV:
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+20)))
	if kn&1 == 0 {
		goto l
	}
	goto I
fW:
	cw = ko
	goto fX
fY:
	gr = kp
	goto fZ
f0:
	gt = g + 22
	goto f1
f2:
	gu = A + 10
	goto f3
fS:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = A
	goto fT
}
func Fn27226(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, ds, e, dt, du, aI, ab, dv, dw, dx, A, bi, bj, bk, aJ, dy int32
	var bl, dz, dA, dB, dC, n, dD, bm, dE, dF, g, ac, bn, dG, an, aK int32
	var aL, dH, bo, bp, aM, dI, ao, aN, dJ, aO, dK, dL, dM, dN, bq, dO int32
	var dP, br, bs, dQ, ad, bt, aP, bu, bv, bw, bx, by, bz, aQ, bA, bB int32
	var aR, aS, bC, bD, bE, bF, aT, aU, dR, dS, bG, v, ae, af, dT, B int32
	var bH, bI, ap, aq, ar, dU, dV, dW, dX, dY, bJ, dZ, d0, aV, bK, d1 int32
	var I, d2, as, at, au, bL, d3, bM, av, d4, d5, d6, d7, bN, d8, d9 int32
	var aW, aX, bO, bP, aY, aw, aZ, ag, bQ, ea, eb, bR, ec, ed, bS, ee int32
	var ah, ax, ef, eg, eh, ei, ej, ek, a0, el, bT, em, en, eo, bU, bV int32
	var ep, eq, er, l, ay, a1, J, bW, w, o, bX, bY, bZ, es, b0, b1 int32
	var b2, et, eu, ev, ew, az, aA, b3, ai, ex, a2, ey, ez, eA, x, b4 int32
	var b5, b6, a3, eB, b7, b8, a4, b, b9, r, s, u, ca, d, a5, c int32
	var K, cb, a6, cc, cd, aj, eC, L, aB, eD, eE, eF, eG, ce, eH, eI int32
	var eJ, cf, cg, eK, eL, eM, ch, ci, eN, cj, j, eO, ck, eP, N, cl int32
	var aC, eQ, eR, eS, eT, cm, eU, eV, aD, aE, cn, ak, co, a7, cp, a8 int32
	var cq, a9, cr, cs, ct, al, cu, ba, cv, cw, cx, am, cy, bb, cz, cA int32
	var cB, C, h, eW, cC, eX, cD, cE, eY, cF, eZ, cG, cH, e0, cI, e1 int32
	var cJ, cK, e2, cL, e3, cM, cN, e4, cO, k, cP, q, e5, e6, cQ, cR int32
	var e7, e8, e9, bc, bd, fa, fb, fc, fd, cS, be, cT, D, O, fe, ff int32
	var fg, fh, cU, fi, fj, P, fk, fl, fm, fn, cV, fo, fp, cW, cX, fq int32
	var cY, cZ, fr, fs, c0, c1, ft, c2, Q, fu, fv, fw, fx, c3, fy, fz int32
	var R, fA, fB, fC, fD, fE, c4, fF, fG, S, fH, fI, fJ, fK, fL, c5 int32
	var fM, fN, T, fO, fP, fQ, fR, fS, c6, fT, fU, U, fV, fW, fX, fY int32
	var fZ, c7, f0, f1, V, f2, f3, f4, f5, f6, c8, f7, f8, f9, c9, da int32
	var ga, db, gb, gc, dc, dd, gd, de, W, ge, df, dg, gf, dh, y, E int32
	var bf, gg, di, gh, X, dj, aF, gi, gj, gk, gl, dk, gm, gn, dl, gp int32
	var dm, gq, Y, dn, aG, gr, gs, gt, gu, do, gv, gw, f, dp, dq, gx int32
	var gy, gz, Z, aH, gA, gB, gC, gD, dr, gE, gF, bg, gG, gH, gI, gJ int32
	var aa, F, i int32
	var G, p, z, bh, H int64
	t = 0
	ds = m.G0
	e = ds - 80
	m.G0 = e
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = 16
	if l0 == 25708988 {
		i = aI
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ab == 25709056 {
		i = aI
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dv == 0 {
		goto L
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if dx == 1 {
		goto M
	}
	n = ab
N:
	dD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dD == 0 {
		i = aI
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dE != 1 {
		l = bm
		ay = n
		a1 = t
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dF == 0 {
		goto O
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = G
	g = n + 4
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch bn - 34 {
	case 0:
		goto P
	default:
	case 11:
		goto Q
	}
	if 9 < uint32((bn-48)&255) {
		I = 0
		goto g
	}
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ad == 0 {
		aT = t
		aU = t
		goto w
	}
	bt = 0
	if ad != 1 {
		goto R
	}
	bC = bt
	bD = t
	bE = t
S:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bC+ac))))
	aT = base.B2i32(bF&223 == 69) | bD
	aU = base.B2i32(bF == 46) | bE
w:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dR == 0 {
		goto T
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ad-1))))
	bG = dS
	v = 0
	ae = aT
	af = aU
U:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(dT+v))))
	if uint32(B-48) < 10 {
		goto V
	}
	switch B - 43 {
	case 0, 2:
		goto W
	case 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		I = v
		goto g
	case 3:
		goto X
	case 26:
		goto Y
	default:
	}
	if B != 101 {
		I = v
		goto g
	}
Y:
	bH = 1
	if ae&bH != 0 {
		I = v
		goto g
	}
	ap = B
	aq = bH
	ar = af
p:
	dU = base.I32_extend8_s(ap)
	dV = Fn27190(m, g, 1)
	a = m.M
	if dV != 0 {
		goto Z
	}
aa:
	aV = v + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(bK) {
		bG = B
		v = aV
		ae = aq
		af = ar
		goto U
	}
	as = aV
	at = bK
ab:
	if uint32(as) < uint32(at) {
		goto ac
	}
	bO = as
	bP = at
ad:
	aY = bO
	aw = bP
	aZ = 0
ae:
	if aY != aw {
		goto af
	}
	ag = aw
	bQ = aZ
ag:
	if bQ != 0 {
		goto ah
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+1)))
	if eb&1 != 0 {
		ah = ag
		ax = ag
		goto j
	}
	i = 1
c:
	m.G0 = e + 80
	return i
k:
	i = 0
	goto c
o:
	J = dt + du
	if uint32(l) < uint32(J) {
		goto ai
	}
	b1 = l
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if et != b2 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+1)))
	if ev == 1 {
		goto k
	}
	i = b2
	goto c
L:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = dw
	ay = ab
	a1 = t
	goto o
M:
	A = ab + 4
	if A != 0 {
		goto ak
	}
x:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(dA)+2)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = dC
	goto N
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if bi != 24330144 {
		goto al
	}
	bk = 256
	aJ = Fn27977(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ == 0 {
		goto am
	}
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dy)
	bl = bk
an:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bl
	goto x
al:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bj
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bj)
	goto x
am:
	*(*int32)(unsafe.Add(a, uint32(A))) = 24330144
	bl = 0
	goto an
O:
	l = bm
	ay = n
	a1 = 1
	goto o
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax - ah
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef + ah
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ei
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ek
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a0
	el = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = el
	bT = Fn27226(m, e+12)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = eo
	bU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bV
	if bT != 0 {
		i = bT
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ep != bV-bU {
		goto ao
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(eq)+2)) = uint8(er)
	goto k
q:
	bR = 1
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+1)))
	if ed != bR {
		i = bR
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS
	ee = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bS + ee
	i = 15
	goto c
af:
	if aZ != 0 {
		ah = aY
		ax = aw
		goto j
	}
	goto q
g:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = I
	at = d2
	goto ab
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = ao + 1
	ax = d1
	goto j
P:
	dG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = dG - 1
	if an <= 0 {
		goto aq
	}
	aK = an + ac
	aL = 0
ar:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dH != 92 {
		aM = aL
		goto y
	}
	bo = 1
	bp = aL + bo
	if an != bp {
		aK = aK - bo
		aL = bp
		goto ar
	}
	aM = an
y:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dI == 0 {
		goto q
	}
	ao = 0
	aN = aM
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(dJ+ao))))
	dK = Fn27190(m, g, 1)
	a = m.M
	if dK != 0 {
		goto at
	}
au:
	if base.B2i32(aN&1 == 0)&base.B2i32(aO == 34) != 0 {
		goto ap
	}
	if aO == 92 {
		goto av
	}
	br = 0
aw:
	bs = ao + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bs) < uint32(dQ) {
		ao = bs
		aN = br
		goto as
	}
	goto q
aq:
	aM = 0
	goto y
at:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(dL+dM))) = uint8(aO)
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = dN + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bq
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(dO+bq))) = uint8(dP)
	goto au
av:
	br = aN + 1
	goto aw
R:
	aP = bt
	bu = t
	bv = t
ax:
	bw = aP + ac
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+1))))
	by = 46
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	aQ = base.B2i32(bx == by) | base.B2i32(bz == by) | bv
	bA = 223
	bB = 69
	aR = base.B2i32(bx&bA == bB) | base.B2i32(bz&bA == bB) | bu
	aS = aP + 2
	if ad&-2 != aS {
		aP = aS
		bu = aR
		bv = aQ
		goto ax
	}
	if ad&1 == 0 {
		aT = aR
		aU = aQ
		goto w
	}
	bC = aS
	bD = aR
	bE = aQ
	goto S
T:
	ag = 0
	bQ = t
	goto ag
V:
	ap = B
	aq = ae
	ar = af
	goto p
X:
	bI = 1
	if (ae|af)&bI != 0 {
		I = v
		goto g
	}
	ap = 46
	aq = 0
	ar = bI
	goto p
W:
	if bG&223 == 69 {
		ap = B
		aq = ae
		ar = af
		goto p
	}
	I = v
	goto g
Z:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(dW+dX))) = uint8(dU)
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bJ
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+bJ))) = uint8(d0)
	goto aa
ac:
	au = as
	bL = at
ay:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d3+au))))
	av = base.I32_extend8_s(bM)
	if uint32((bM&223-65)&255) < 26 {
		goto l
	}
	if av < 0 {
		goto l
	}
	if av == 95 {
		goto l
	}
	if 246 <= uint32((av-58)&255) {
		goto l
	}
	aY = au
	aw = bL
	aZ = 1
	goto ae
az:
	bO = aW
	bP = aX
	goto ad
l:
	d4 = Fn27190(m, g, 1)
	a = m.M
	if d4 != 0 {
		goto aA
	}
aB:
	aW = au + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(aX) {
		au = aW
		bL = aX
		goto ay
	}
	goto az
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(d5+d6))) = uint8(av)
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bN
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+bN))) = uint8(d9)
	goto aB
ah:
	ah = ag
	ax = ag
	goto j
d:
	return 0
ao:
	i = 15
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ew - 34 {
	case 0:
		goto aC
	default:
	case 10:
		goto aD
	case 11:
		goto aE
	case 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto aF
	case 24:
		goto aG
	case 57:
		goto aH
	case 59:
		goto aI
	case 89:
		aa = 3
		goto h
	case 91:
		goto aJ
	}
	if uint32(o) < uint32(J) {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + l + 1
	i = 15
	goto c
ai:
	bW = J - l
	w = 0
aM:
	o = w + l
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bY = bX - 9
	if 23 < uint32(bY) {
		goto z
	}
	if int32(1)<<(uint(bY)%32)&8388627 == 0 {
		goto z
	}
	if bX == 10 {
		goto aN
	}
aO:
	b0 = w + 1
	if bW != b0 {
		w = b0
		goto aM
	}
	b1 = J
	goto aj
aN:
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + bZ
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = es + bZ
	goto aO
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + l + 1
	F = aa
	goto e
aJ:
	aa = 4
	goto h
aP:
	if a1 == 0 {
		goto r
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if gx != 0 {
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai != gy+gz {
		goto r
	}
	Z = ay + 4
	aH = bW - w
	gA = Fn27190(m, Z, aH)
	a = m.M
	if gA != 0 {
		goto aQ
	}
aR:
	i = 1
	goto c
aF:
	dq = Fn27224(m, l0, o)
	a = m.M
	if dq != 0 {
		i = dq
		goto c
	}
	F = 2
	goto e
aE:
	dp = Fn27224(m, l0, w+l+1)
	a = m.M
	if dp != 0 {
		i = dp
		goto c
	}
	F = 2
	goto e
aC:
	ex = m.G0
	a2 = ex - 16
	m.G0 = a2
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eA == 1 {
		goto aS
	}
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = b8 + 1
	b = ey + ez
	if uint32(b) <= uint32(a4) {
		dl = a4
		goto A
	}
	b9 = b - 8
	r = b8
	s = -1
	u = a4
aU:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ca != 92 {
		goto aV
	}
	j = r + 2
	if uint32(b) <= uint32(j) {
		goto aW
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aD == 117 {
		goto aX
	}
	cZ = base.I32_extend8_s(aD)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fr == 1 {
		goto aY
	}
	gb = Fn27941(m, 8448752, cZ, 9)
	a = m.M
	if gb != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = b - j
	dd = Fn27288(m, gc, j, dc)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto d
	}
	if dc < dd {
		goto a0
	}
	de = j + dd
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = de
	f = 4
b:
	m.G0 = a2 + 16
	if f != 0 {
		i = f
		goto c
	}
	F = 1
	goto e
aG:
	aa = 8
	goto h
aD:
	aa = 7
	goto h
aI:
	aa = 6
	goto h
aH:
	aa = 5
	goto h
aK:
	az = o
a2:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if uint32((aA-48)&255) < 10 {
		goto s
	}
	if uint32((aA&-33-65)&255) < 26 {
		goto s
	}
	if aA == 95 {
		goto s
	}
	if 0 <= aA {
		ai = az
		goto a3
	}
s:
	b3 = az + 1
	if uint32(b3) < uint32(J) {
		az = b3
		goto a2
	}
	ai = J
a3:
	if o != ai {
		goto aP
	}
	goto aL
aS:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x == 0 {
		goto a4
	}
	if x != 0 {
		goto a5
	}
B:
	goto aT
a4:
	f = 16
	goto b
a5:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b4 != 24330144 {
		goto a6
	}
	b6 = 256
	a3 = Fn27977(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 == 0 {
		goto a7
	}
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(eB)
	b7 = b6
a8:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b7
	goto B
a6:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b5
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(b5)
	goto B
a7:
	*(*int32)(unsafe.Add(a, uint32(x))) = 24330144
	b7 = 0
	goto a8
A:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gp != 1 {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if gq != 0 {
		goto C
	}
	Y = dm + 4
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = b - dn
	gr = Fn27190(m, Y, aG)
	a = m.M
	if gr != 0 {
		goto a9
	}
ba:
	f = 1
	goto b
bb:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gg != 1 {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	if gh != 0 {
		goto D
	}
	X = di + 4
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = b - dj
	gi = Fn27190(m, X, aF)
	a = m.M
	if gi != 0 {
		goto bc
	}
bd:
	f = 1
	goto b
m:
	goto bb
f:
	bf = y + 1
	if uint32(bf) < uint32(b) {
		r = y
		s = E
		u = bf
		goto aU
	}
	dl = bf
	goto A
aV:
	if ca != 34 {
		goto be
	}
	if s != -1 {
		goto bf
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eJ == 1 {
		goto bg
	}
bh:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 2
	f = 0
	goto b
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ch = b - u
	ci = Fn27288(m, eM, u, ch)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto d
	}
	if ch < ci {
		goto bj
	}
	cj = u + ci
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cj
	f = 22
	goto b
be:
	if s != -1 {
		goto bi
	}
	if uint32(b9) <= uint32(u) {
		c = u
		goto a
	}
	d = u
bl:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	z = p ^ 6655295901103053916
	if 0 <= p {
		goto bm
	}
	if z&71776119061217280 == 0 {
		c = d
		goto a
	}
	if z&280375465082880 == 0 {
		c = d
		goto a
	}
	if z&1095216660480 == 0 {
		c = d
		goto a
	}
	if z&4278190080 == 0 {
		c = d
		goto a
	}
	if z&16711680 == 0 {
		c = d
		goto a
	}
	if z&255 == 0 {
		c = d
		goto a
	}
	if z&65280 == 0 {
		c = d
		goto a
	}
	H = p ^ 2459565876494606882
	if H&71776119061217280 == 0 {
		c = d
		goto a
	}
	if H&280375465082880 == 0 {
		c = d
		goto a
	}
	if H&1095216660480 == 0 {
		c = d
		goto a
	}
	if H&4278190080 == 0 {
		c = d
		goto a
	}
	if H&16711680 == 0 {
		c = d
		goto a
	}
	if H&255 == 0 {
		c = d
		goto a
	}
	if H&65280 == 0 {
		c = d
		goto a
	}
	if p&63050394783186944 == 0 {
		c = d
		goto a
	}
	if p&246290604621824 == 0 {
		c = d
		goto a
	}
	if p&962072674304 == 0 {
		c = d
		goto a
	}
	if p&3758096384 == 0 {
		c = d
		goto a
	}
	if p&14680064 == 0 {
		c = d
		goto a
	}
	if p&224 == 0 {
		c = d
		goto a
	}
	if p&57344 == 0 {
		c = d
		goto a
	}
bn:
	a5 = d + 8
	if uint32(a5) < uint32(b9) {
		d = a5
		goto bl
	}
	c = a5
a:
	if uint32(b) <= uint32(c) {
		aj = c
		goto t
	}
	K = c
	cb = b - c
bo:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a6 == 34 {
		aj = K
		goto t
	}
	if a6 == 92 {
		aj = K
		goto t
	}
	if uint32(a6) <= 31 {
		goto bp
	}
	cc = 1
	cd = cb - cc
	if cd != 0 {
		K = K + cc
		cb = cd
		goto bo
	}
	aj = b
t:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eC == 1 {
		goto bq
	}
br:
	y = aj - 1
	E = -1
	goto f
bm:
	bh = p&36170086419038336 ^ -9187201950435737472
	if bh&(z-72340172838076673) != 0 {
		c = d
		goto a
	}
	if bh&(p^2459565876494606882-72340172838076673) != 0 {
		c = d
		goto a
	}
	if bh&(p-2314885530818453536) == 0 {
		goto bn
	}
	c = d
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	f = 5
	goto b
bq:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aB = aj - u
	eD = Fn27190(m, L, aB)
	a = m.M
	if eD != 0 {
		goto bs
	}
bt:
	goto br
bs:
	if aB != 0 {
		goto bu
	}
bv:
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ce = eG + aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ce
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(eH+ce))) = uint8(eI)
	goto bt
bu:
	eE = *(*int32)(unsafe.Add(a, uint32(L)))
	eF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	base.MemoryCopy(m, eE+eF, u, aB)
	goto bv
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 2
	f = 22
	goto b
bg:
	cf = 16
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if cg == 0 {
		f = cf
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if eK == 0 {
		f = cf
		goto b
	}
	goto bh
bj:
	cj = b
	goto bk
aW:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eO != 1 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+1)))
	if eP != 0 {
		goto E
	}
	N = ck + 4
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = b - cl
	eQ = Fn27190(m, N, aC)
	a = m.M
	if eQ != 0 {
		goto bw
	}
bx:
	f = 1
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	f = 15
	goto b
bw:
	if aC != 0 {
		goto by
	}
bz:
	eT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cm = eT + aC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cm
	eU = *(*int32)(unsafe.Add(a, uint32(N)))
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(eU+cm))) = uint8(eV)
	goto bx
by:
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	base.MemoryCopy(m, eR+eS, cl, aC)
	goto bz
i:
	y = j
	E = -1
	goto f
n:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	df = b - W
	dg = Fn27288(m, ge, W, df)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto d
	}
	if df < dg {
		goto bA
	}
	dh = W + dg
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dh
	f = 18
	goto b
aX:
	aE = b - 2 - r
	if aE == 1 {
		goto m
	}
	cn = r + 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	co = ak - 48
	if uint32(co&255) < 10 {
		a7 = co
		goto F
	}
	if uint32((ak-97)&255) <= 5 {
		goto bC
	}
	if 5 < uint32((ak-65)&255) {
		W = cn
		goto n
	}
	a7 = ak - 55
F:
	if aE == 2 {
		goto m
	}
	cp = 255
	a8 = a7 & cp
	cq = r + 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cr = (a9 - 48) & cp
	if 10 <= uint32(cr) {
		goto bD
	}
	al = a8<<4 | cr
G:
	if aE == 3 {
		goto m
	}
	cu = r + 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = (ba - 48) & 255
	if 10 <= uint32(cv) {
		goto bE
	}
	am = al<<4 | cv
H:
	if aE == 4 {
		goto m
	}
	cy = r + 6
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	cz = (bb - 48) & 255
	if 10 <= uint32(cz) {
		goto bF
	}
	C = am<<4 | cz
I:
	h = r + 6
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eW != 1 {
		y = h
		E = s
		goto f
	}
	cC = C & 67107840
	if cC != 56320 {
		goto bG
	}
	if s != -1 {
		goto bH
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = b - h
	cH = Fn27288(m, eZ, h, cG)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto d
	}
	if cG < cH {
		goto bI
	}
	cI = h + cH
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cI
	f = 22
	goto b
bC:
	a7 = ak - 87
	goto F
bD:
	cs = (a9 - 97) & 255
	if !(6 <= uint32(cs)) {
		al = cs + a8<<4 + 10
		goto G
	}
	ct = (a9 - 65) & 255
	if 5 < uint32(ct) {
		W = cq
		goto n
	}
	al = ct + a8<<4 + 10
	goto G
bE:
	cw = (ba - 97) & 255
	if !(6 <= uint32(cw)) {
		am = cw + al<<4 + 10
		goto H
	}
	cx = (ba - 65) & 255
	if 5 < uint32(cx) {
		W = cu
		goto n
	}
	am = cx + al<<4 + 10
	goto H
bF:
	cA = (bb - 97) & 255
	if !(6 <= uint32(cA)) {
		C = cA + am<<4 + 10
		goto I
	}
	cB = (bb - 65) & 255
	if 5 < uint32(cB) {
		W = cy
		goto n
	}
	C = cB + am<<4 + 10
	goto I
J:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cP == 6 {
		goto bK
	}
	if uint32(k) <= 127 {
		goto bL
	}
	cW = b - h
	cX = Fn27288(m, cP, h, cW)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto d
	}
	if cW < cX {
		goto bM
	}
	cY = h + cX
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	f = 19
	goto b
bH:
	k = s<<10&1047552 | C&1023 + 65536
	goto J
bO:
	if s != -1 {
		goto bP
	}
	if C != 0 {
		k = C
		goto J
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cM = b - h
	cN = Fn27288(m, e3, h, cM)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto d
	}
	if cM < cN {
		goto bQ
	}
	cO = h + cN
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cO
	f = 17
	goto b
bG:
	if cC != 55296 {
		goto bO
	}
	if s == -1 {
		goto bS
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = b - h
	cE = Fn27288(m, eX, h, cD)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto d
	}
	if cD < cE {
		goto bT
	}
	cF = h + cE
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cF
	f = 21
	goto b
bS:
	y = h
	E = C
	goto f
bT:
	cF = b
	goto bU
bI:
	cI = b
	goto bJ
bP:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = b - h
	cK = Fn27288(m, e1, h, cJ)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto d
	}
	if cJ < cK {
		goto bV
	}
	cL = h + cK
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cL
	f = 22
	goto b
bV:
	cL = b
	goto bW
bQ:
	cO = b
	goto bR
bK:
	q = a2 + 11
	if uint32(k) <= 127 {
		goto bX
	}
	if uint32(k) <= 2047 {
		goto bY
	}
	if uint32(k) <= 65535 {
		goto bZ
	}
	bc = 63
	bd = 128
	fa = k&bc | bd
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(fa)
	fb = int32(uint32(k)>>6)&bc | bd
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(fb)
	fc = int32(uint32(k)>>12)&bc | bd
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(fc)
	fd = int32(uint32(k)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(fd)
u:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 0 <= cS {
		goto b0
	}
	be = cS & 255
	if be&224 == 192 {
		goto b1
	}
	if be&240 == 224 {
		goto b2
	}
	if be&248 == 240 {
		goto b3
	}
	cT = 1
b4:
	D = cT
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fe = Fn27190(m, O, D)
	a = m.M
	if fe != 0 {
		goto b5
	}
b6:
	y = h
	E = -1
	goto f
bX:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(k)
	goto u
bY:
	e5 = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(e5)
	e6 = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(e6)
	goto u
bZ:
	cQ = 63
	cR = 128
	e7 = k&cQ | cR
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(e7)
	e8 = int32(uint32(k)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(e8)
	e9 = int32(uint32(k)>>6)&cQ | cR
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(e9)
	goto u
b0:
	D = 1
	goto v
b1:
	D = 2
	goto v
b2:
	D = 3
	goto v
b3:
	cT = 4
	goto b4
b5:
	if D != 0 {
		goto b7
	}
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cU = fh + D
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cU
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(fi+cU))) = uint8(fj)
	goto b6
b7:
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	fg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	base.MemoryCopy(m, ff+fg, q, D)
	goto b8
bL:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fk = Fn27190(m, P, 1)
	a = m.M
	if fk != 0 {
		goto b9
	}
ca:
	y = h
	E = -1
	goto f
b9:
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*uint8)(unsafe.Add(a, uint32(fl+fm))) = uint8(k)
	fn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cV = fn + 1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cV
	fo = *(*int32)(unsafe.Add(a, uint32(P)))
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(fo+cV))) = uint8(fp)
	goto ca
bM:
	cY = b
	goto bN
aY:
	if s != -1 {
		goto cb
	}
	switch aD - 47 {
	case 0, 45:
		goto cc
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 52, 53, 54, 56, 57, 58, 59, 60, 61, 62, 64, 65, 66, 68:
		goto K
	case 51:
		goto cd
	case 55:
		goto ce
	case 63:
		goto cf
	case 67:
		goto cg
	case 69:
		goto ch
	default:
	}
	if aD != 34 {
		goto K
	}
cc:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fu = Fn27190(m, Q, 1)
	a = m.M
	if fu != 0 {
		goto ci
	}
cj:
	goto i
cb:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = b - j
	c1 = Fn27288(m, fs, j, c0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto d
	}
	if c0 < c1 {
		goto ck
	}
	c2 = j + c1
cl:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c2
	f = 22
	goto b
ck:
	c2 = b
	goto cl
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c9 = b - j
	da = Fn27288(m, f9, j, c9)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto d
	}
	if c9 < da {
		goto cm
	}
	db = j + da
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = db
	f = 4
	goto b
ch:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f2 = 9
	f3 = Fn27190(m, V, 1)
	a = m.M
	if f3 != 0 {
		goto co
	}
cp:
	goto i
cg:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fV = 13
	fW = Fn27190(m, U, 1)
	a = m.M
	if fW != 0 {
		goto cq
	}
cr:
	goto i
cf:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fO = 10
	fP = Fn27190(m, T, 1)
	a = m.M
	if fP != 0 {
		goto cs
	}
ct:
	goto i
ce:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fH = 12
	fI = Fn27190(m, S, 1)
	a = m.M
	if fI != 0 {
		goto cu
	}
cv:
	goto i
cd:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fA = 8
	fB = Fn27190(m, R, 1)
	a = m.M
	if fB != 0 {
		goto cw
	}
cx:
	goto i
ci:
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*uint8)(unsafe.Add(a, uint32(fv+fw))) = uint8(cZ)
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c3 = fx + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c3
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(fy+c3))) = uint8(fz)
	goto cj
cw:
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	fD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*uint8)(unsafe.Add(a, uint32(fC+fD))) = uint8(fA)
	fE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c4 = fE + 1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c4
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(fF+c4))) = uint8(fG)
	goto cx
cu:
	fJ = *(*int32)(unsafe.Add(a, uint32(S)))
	fK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*uint8)(unsafe.Add(a, uint32(fJ+fK))) = uint8(fH)
	fL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c5 = fL + 1
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c5
	fM = *(*int32)(unsafe.Add(a, uint32(S)))
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(fM+c5))) = uint8(fN)
	goto cv
cs:
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	fR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*uint8)(unsafe.Add(a, uint32(fQ+fR))) = uint8(fO)
	fS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c6 = fS + 1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c6
	fT = *(*int32)(unsafe.Add(a, uint32(T)))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(fT+c6))) = uint8(fU)
	goto ct
cq:
	fX = *(*int32)(unsafe.Add(a, uint32(U)))
	fY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*uint8)(unsafe.Add(a, uint32(fX+fY))) = uint8(fV)
	fZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c7 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c7
	f0 = *(*int32)(unsafe.Add(a, uint32(U)))
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f0+c7))) = uint8(f1)
	goto cr
co:
	f4 = *(*int32)(unsafe.Add(a, uint32(V)))
	f5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*uint8)(unsafe.Add(a, uint32(f4+f5))) = uint8(f2)
	f6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c8 = f6 + 1
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c8
	f7 = *(*int32)(unsafe.Add(a, uint32(V)))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f7+c8))) = uint8(f8)
	goto cp
cm:
	db = b
	goto cn
aZ:
	y = j
	E = s
	goto f
a0:
	de = b
	goto a1
bA:
	dh = b
	goto bB
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	f = 15
	goto b
bc:
	if aF != 0 {
		goto cy
	}
cz:
	gl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dk = gl + aF
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dk
	gm = *(*int32)(unsafe.Add(a, uint32(X)))
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(gm+dk))) = uint8(gn)
	goto bd
cy:
	gj = *(*int32)(unsafe.Add(a, uint32(X)))
	gk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	base.MemoryCopy(m, gj+gk, dj, aF)
	goto cz
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dl
	f = 15
	goto b
a9:
	if aG != 0 {
		goto cA
	}
cB:
	gu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	do = gu + aG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = do
	gv = *(*int32)(unsafe.Add(a, uint32(Y)))
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(gv+do))) = uint8(gw)
	goto ba
cA:
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	gt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryCopy(m, gs+gt, dn, aG)
	goto cB
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	bg = 15
	switch ai - l - w - 4 {
	case 0:
		goto cC
	case 1:
		goto cD
	default:
		i = bg
		goto c
	}
aQ:
	if aH != 0 {
		goto cE
	}
cF:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dr = gD + aH
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dr
	gE = *(*int32)(unsafe.Add(a, uint32(Z)))
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(gE+dr))) = uint8(gF)
	goto aR
cE:
	gB = *(*int32)(unsafe.Add(a, uint32(Z)))
	gC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	base.MemoryCopy(m, gB+gC, o, aH)
	goto cF
cD:
	gI = *(*int32)(unsafe.Add(a, uint32(o)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if gI^1936482662|(gJ^101) != 0 {
		i = bg
		goto c
	}
	F = 10
	goto e
cC:
	gG = *(*int32)(unsafe.Add(a, uint32(o)))
	if gG == 1702195828 {
		goto cG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)))
	if gH != 1819047278 {
		i = bg
		goto c
	}
	F = 11
	goto e
cG:
	F = 9
	goto e
}
