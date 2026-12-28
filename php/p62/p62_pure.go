//go:build !arm64 && !amd64

package p62

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p61"
	"unsafe"
)

func Fn482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, cp, x, a3, cq, aa, cr, a4, a5, cs, a6, ct, ab, a7, a8, cu int32
	var a9, ba, ac, cv, bb, bc, cw, bd, cx, ad, be, cy, bf, bg, bh, ae int32
	var af, ag, ah, cz, bi, bj, bk, cA, bl, aD, bm, q, cB, aE, cC, bn int32
	var bo, i, cD, cE, aF, cF, r, cG, aG, y, cH, bp, c, cI, bq, cJ int32
	var br, bs, cK, K, bt, cL, ai, cM, cN, bu, cO, cP, cQ, bv, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, bw, c0, c1, c2, c3, c4, bx, c5, S int32
	var L, b, c6, c7, by, c8, z, c9, aj, da, ak, db, dc, dd, bz, de int32
	var df, dg, dh, di, al, dj, dk, dl, dm, dn, do, dp, aH, dq, dr, N int32
	var ds, dt, du, dv, dw, dx, dy, bA, dz, aI, dA, dB, bB, dC, bC, dD int32
	var dE, dF, bD, dG, dH, dI, aJ, dJ, bE, dK, bF, bG, bH, dL, dM, dN int32
	var aK, dO, dP, dQ, bI, dR, dS, dT, bJ, dU, am, bK, dV, dW, bL, p int32
	var an, A, bM, ao, dX, bN, B, T, ap, dY, dZ, d0, aq, O, d1, d2 int32
	var d3, aL, d4, d5, d6, d7, aM, d8, d9, ea, aN, eb, ec, ed, ee, ef int32
	var eg, aO, eh, ei, ej, aP, bO, ek, bP, ar, g, f, aQ, e, bQ, h int32
	var el, em, en, aR, eo, ep, aS, U, as, eq, er, es, C, et, eu, ev int32
	var ew, ex, bR, ey, bS, ez, bT, aT, eA, bU, bV, bW, bX, bY, eB, bZ int32
	var eC, eD, aU, eE, b0, V, at, eF, eG, eH, W, eI, eJ, eK, eL, b1 int32
	var eM, b2, b3, eN, eO, eP, D, eQ, eR, eS, aV, eT, eU, eV, eW, eX int32
	var eY, eZ, j, e0, P, e1, e2, e3, e4, b4, e5, X, au, av, e6, e7 int32
	var e8, e9, fa, fb, fc, aw, ax, fd, ay, fe, ff, fg, fh, fi, fj, fk int32
	var fl, Q, az, Y, aA, aW, b5, aX, fm, b6, b7, fn, fo, b8, fp, b9 int32
	var fq, ca, fr, fs, ft, k, l, n, o, cb, cc, fu, fv, aY, fw, cd int32
	var ce, cf, cg, E, F, G, H, I, J, fx, fy, fz, fA, fB, fC, fD int32
	var fE, ch, fF, s, fG, fH, ci, fI, aB, fJ, aZ, fK, fL, fM, cj, fN int32
	var fO, fP, fQ, a0, fR, fS, Z, ck, fT, cl, cm, fU, R, cn, fV, aC int32
	var fW, fX, co, fY, a1, a2, t, u, v, w, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9 int32
	_, _, _, _, _, _, _, _, _, _, _ = dE, dM, d6, ei, eQ, fk, fn, fr, f1, f3, f5
	d = 0
	cp = m.G0
	x = cp - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(a3-5) <= 4294967293 {
		goto D
	}
	aa = l0 + 48
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cr != 6 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a6 != 0 {
		ab = a6
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, 12))
	a9 = 0
	ba = ct
F:
	ac = l0 - -64
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cv != 6 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bd != 0 {
		ad = bd
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, 12))
	bi = cx
	bj = 0
H:
	bk = l0 + 80
	if a3 != 3 {
		goto I
	}
	aD = 0
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	bm = 0
	q = Fn517(m, bk, x+15, 3, bm, bm)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if q == 0 {
		goto K
	}
	if aD != 0 {
		goto L
	}
	bn = bk
M:
	bo = 0
	i = Fn526(m, bn, bo, 9355702, bo, 4)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if i == 0 {
		goto N
	}
	r = Fn531(m, a9+16, ba, 1, 8622652)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if r == 0 {
		goto O
	}
	y = Fn531(m, bj+16, bi, 2, 8425703)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if y == 0 {
		goto P
	}
	c = Fn16217(m, r, x+8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if c == 0 {
		goto Q
	}
	if c == 0 {
		goto R
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = Fn16077(m, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 23 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = Fn16077(m, cV)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 24 {
		goto q
	}
	Fn14959(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn14960(m, 8984985, 485, 8452488)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bw = 0
	Fn14961(m, 33, 113, bw, bw)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Z = 0
e:
	if Z != 0 {
		goto S
	}
	ck = Fn14949(m)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if ck == 0 {
		t = c
		u = y
		v = i
		w = r
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	if cl == 0 {
		goto T
	}
	R = cl
U:
	cn = ck
V:
	fV = *(*int32)(unsafe.Add(a, uint32(R)+64))
	aC = base.I32_rem_s(fV+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = aC
	fW = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if fW == aC {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(R+aC<<2))) = cn
	co = Fn14949(m)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if co != 0 {
		cn = co
		goto V
	}
	t = c
	u = y
	v = i
	w = r
c:
	Fn16186(m, t)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f1 = Fn14230(m, f0)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = Fn14230(m, w)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = Fn14230(m, u)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if q == 0 {
		goto r
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+15)))
	if f7&1 == 0 {
		goto r
	}
	Fn17028(m, q)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
r:
	Fn15598(m, v)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
Y:
	m.G0 = x + 16
	return
f:
	Fn9525(m, ae, ag, 0, ah, af)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto Y
D:
	Fn9524(m, 3, 4)
	a = m.M
	cq = m.ExcPending
	if cq == 0 {
		ae = 1
		af = d
		ag = d
		ah = d
		goto f
	}
a:
	return
s:
	ae = bh
	af = bf
	ag = bg
	ah = 16
	goto f
o:
	a7 = 16
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cu = Fn27955(m, ab+a7)
	a = m.M
	if a8 == cu {
		a9 = ab
		ba = a8
		goto F
	}
	ae = 9
	af = aa
	ag = 1
	ah = a7
	goto f
E:
	a4 = 1
	a5 = Fn9542(m, aa, a4)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if a5 != 0 {
		ab = a5
		goto o
	}
	bf = aa
	bg = a4
	bh = 9
	goto s
p:
	be = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cy = Fn27955(m, ad+16)
	a = m.M
	if be == cy {
		bi = be
		bj = ad
		goto H
	}
	bf = ac
	bg = 2
	bh = 9
	goto s
G:
	bb = 2
	bc = Fn9542(m, ac, bb)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if bc != 0 {
		ad = bc
		goto p
	}
	ae = 9
	af = ac
	ag = bb
	ah = 16
	goto f
I:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cA != 1 {
		goto Z
	}
	bl = 0
aa:
	aD = bl
	goto J
Z:
	bl = l0 + 96
	goto aa
h:
	a2 = 0
	t = a1
	u = a2
	v = a2
	w = a2
	goto c
K:
	aE = 0
	Fn8924(m, aE, 2, 8897616, aE)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a1 = aE
	goto h
L:
	bn = aD
	goto M
N:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	if cE != 0 {
		goto ab
	}
	aF = 0
	Fn8924(m, aF, 2, 8408324, aF)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a1 = aF
	goto h
ab:
	a1 = 0
	goto h
O:
	aG = 0
	t = aG
	u = aG
	v = i
	w = aG
	goto c
P:
	bp = 0
	t = bp
	u = bp
	v = i
	w = r
	goto c
Q:
	bq = Fn14949(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if bq == 0 {
		goto ac
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	if br == 0 {
		goto ad
	}
	K = br
ae:
	bt = bq
af:
	cL = *(*int32)(unsafe.Add(a, uint32(K)+64))
	ai = base.I32_rem_s(cL+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = ai
	cM = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if cM == ai {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(K+ai<<2))) = bt
	bu = Fn14949(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if bu != 0 {
		bt = bu
		goto af
	}
	t = 0
	u = y
	v = i
	w = r
	goto c
ac:
	t = 0
	u = y
	v = i
	w = r
	goto c
ad:
	bs = Fn9514(m, 1, 72)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = bs
	K = bs
	goto ae
ag:
	cN = base.I32_rem_s(base.I32_extend8_s(ai+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = cN
	goto ah
R:
	Fn14959(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn14960(m, 8984985, 479, 8452488)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bv = 0
	Fn14961(m, 33, 143, bv, bv)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Z = 0
	goto e
q:
	if q == 0 {
		goto t
	}
	c1 = Fn16836(m, q, i)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 0 {
		goto t
	}
	Fn14959(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn14960(m, 8984985, 491, 8452488)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bx = 0
	Fn14961(m, 33, 127, bx, bx)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Z = 0
	goto e
t:
	S = 0
	L = m.G0
	b = L + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	if c == S {
		goto ai
	}
	if c != 0 {
		goto aj
	}
	z = 0
ak:
	if z == 0 {
		goto al
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = c9
am:
	if z == 0 {
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ak = da
ao:
	db = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if db == 0 {
		goto ap
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = Fn16077(m, df)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	switch dg - 22 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
	}
	Fn14959(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn14960(m, 8976244, 507, 8865263)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bJ = 0
	Fn14961(m, 33, 112, bJ, bJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	am = d
i:
	bK = 0
	cd = am
	ce = bK
	cf = bK
at:
	cg = 0
	E = cf
	F = cg
	G = cg
	H = cd
	I = ce
	J = d
d:
	Fn15057(m, I)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn15843(m, fy, fz, 8976244, 675)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	Fn15843(m, F, J, 8976244, 676)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	Fn14256(m, G)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn14256(m, E)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Fn14256(m, H)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ch = 0
	Fn14256(m, ch)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	s = ch
j:
	m.G0 = b - -64
	if s == 0 {
		goto au
	}
	aB = Fn15838(m, 4096, 8984985, 522)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if aB != 0 {
		goto u
	}
av:
	a0 = 0
v:
	Fn15841(m, aB, 8984985, 540)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	Fn14256(m, s)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Z = a0
	goto e
ai:
	Fn14959(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 445, 8865263)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	by = 0
	Fn14961(m, 33, 143, by, by)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	s = d
	goto j
aj:
	z = c + 24
	goto ak
al:
	aj = 0
	goto am
an:
	ak = 0
	goto ao
ap:
	Fn14959(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn14960(m, 8976244, 454, 8865263)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bz = 0
	Fn14961(m, 33, 122, bz, bz)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	s = d
	goto j
w:
	Fn14959(m)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	Fn14960(m, 8976244, 513, 8865263)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	aY = 0
	Fn14961(m, 33, 122, aY, aY)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cd = aY
	ce = cc
	cf = 0
	goto at
b:
	cb = 0
	E = k
	F = cb
	G = l
	H = n
	I = o
	J = cb
	goto d
k:
	aW = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if b5 <= aW {
		goto aw
	}
	b8 = 0
	fp = *(*int32)(unsafe.Add(a, uint32(az)+8))
	b9 = Fn14289(m, fp, b5)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if b9 == 0 {
		E = b8
		F = b8
		G = Q
		H = aW
		I = Y
		J = aA
		goto d
	}
	ca = b9
ax:
	fr = Fn14252(m, Q, ca)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn15057(m, Y)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	s = Q
	goto j
x:
	h = Fn14229(m, 23371924)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if h == 0 {
		goto ay
	}
	if g == 0 {
		goto az
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = ep
aA:
	if q != 0 {
		goto aB
	}
	if aS <= 0 {
		goto y
	}
	b0 = 0
	V = b0
aC:
	at = 0
	if g == at {
		W = at
		goto l
	}
	if V < 0 {
		W = at
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if eF <= V {
		W = at
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+V<<2)))
	W = eH
l:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = z
	eI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eJ = Fn16204(m, L+-8, L+-12, W, i, eI)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ < 0 {
		k = b0
		l = f
		n = h
		o = e
		goto b
	}
	Fn14946(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	b1 = V + 1
	if g == 0 {
		goto aD
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = eM
aE:
	if b1 < b2 {
		V = b1
		goto aC
	}
y:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	eQ = Fn14237(m, h, 129, D, L+-4)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aV = 0
	eT = Fn15060(m, eS, e, aV, aV, aV)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT <= 0 {
		k = D
		l = f
		n = h
		o = e
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	eX = Fn15097(m, eV, eW)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX <= 0 {
		k = D
		l = f
		n = h
		o = e
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = Fn15107(m, eZ)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if j <= 0 {
		k = D
		l = f
		n = h
		o = e
		goto b
	}
	P = Fn15838(m, j, 8976244, 613)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if P == 0 {
		goto aF
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e3 = Fn15076(m, e2, P)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 <= 0 {
		E = D
		F = P
		G = f
		H = h
		I = e
		J = j
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b4 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	X = 0
	au = P
	av = j
aH:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e7 = Fn15107(m, e6)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == av {
		goto aI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fa = Fn15072(m, e9, av)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if 0 < fa {
		goto aJ
	}
	Fn15843(m, au, av, 8976244, 632)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	aw = 0
	ax = X
z:
	Fn14946(m)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ay = 0
	fe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ff = Fn15060(m, fe, ay, ax, ay, ay)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff <= 0 {
		goto aK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn15843(m, ax, fh, 8976244, 643)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fn15843(m, aw, j, 8976244, 645)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if f == 0 {
		goto aL
	}
	fk = Fn14252(m, f, h)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	Q = f
	az = aQ
	Y = e
	aA = j
	goto k
aM:
	ao = 0
	if p == ao {
		ar = ao
		goto A
	}
	if p == 0 {
		goto aN
	}
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = dX
aO:
	if bN <= 0 {
		ar = ao
		goto A
	}
	B = ao
	T = d
aP:
	ap = 0
	if p == ap {
		aq = ap
		goto m
	}
	if T < 0 {
		aq = ap
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if dY <= T {
		aq = ap
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+T<<2)))
	aq = d0
m:
	O = Fn14229(m, 23371980)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if O == 0 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d6 = Fn16076(m, b, 50, d5, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aM = Fn15034(m, aj, b, ak)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if aM == 0 {
		goto aR
	}
	ec = Fn14237(m, O, 111, 0, aM)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn15012(m, aM)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ec <= 0 {
		goto aS
	}
	if B == 0 {
		goto aT
	}
	ei = Fn14252(m, B, O)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aP = B
aU:
	bO = T + 1
	if p == 0 {
		goto aV
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	bP = ek
aW:
	if bO < bP {
		B = aP
		T = bO
		goto aP
	}
	ar = aP
A:
	if A != 0 {
		g = bL
		f = ar
		aQ = an
		e = A
		bQ = bM
		goto x
	}
	Q = ar
	az = an
	Y = 0
	aA = d
	goto k
aX:
	if bG == 0 {
		cc = aK
		goto w
	}
	g = dK
	f = 0
	aQ = bG
	e = aK
	bQ = bH
	goto x
B:
	if an != 0 {
		goto aM
	}
	cc = A
	goto w
C:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	bL = S
	p = dW
	an = N
	A = d
	bM = d
	goto B
ar:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bH)))
	dM = Fn16076(m, b, 50, dL, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aK = Fn15078(m, aj, b, ak)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if aK != 0 {
		goto aX
	}
	Fn14959(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn14960(m, 8976244, 502, 8865263)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bI = 0
	Fn14961(m, 33, 111, bI, bI)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	am = d
	goto i
as:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	dE = Fn16076(m, b, 50, dD, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bD = Fn15078(m, aj, b, ak)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if bD != 0 {
		bL = dB
		p = dA
		an = dC
		A = bD
		bM = bC
		goto B
	}
	Fn14959(m)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn14960(m, 8976244, 488, 8865263)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aJ = 0
	Fn14961(m, 33, 111, aJ, aJ)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	am = aJ
	goto i
aq:
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = *(*int32)(unsafe.Add(a, uint32(di)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+16))
	dk = Fn16077(m, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 21 {
		goto aY
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)+16))
	do = Fn16077(m, dn)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if uint32(do-21) < 6 {
		N = d
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if aH == 0 {
		N = d
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dq != 4 {
		N = d
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	N = dr
g:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dt = Fn16077(m, ds)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 22 {
		goto aZ
	}
a0:
	if N != 0 {
		goto C
	}
	Fn14959(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn14960(m, 8976244, 471, 8865263)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bA = 0
	Fn14961(m, 33, 155, bA, bA)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	am = d
	goto i
aY:
	dm = *(*int32)(unsafe.Add(a, uint32(al)+20))
	N = dm
	goto g
aZ:
	dv = Fn16209(m, c, 2, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto C
	}
	goto a0
aN:
	bN = -1
	goto aO
aQ:
	Fn14959(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 522, 8865263)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 33, 524320, aL, aL)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	k = 0
	l = B
	n = aL
	o = A
	goto b
aR:
	Fn14959(m)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 531, 8865263)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	aN = 0
	Fn14961(m, 33, 109, aN, aN)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	k = O
	l = B
	n = aN
	o = A
	goto b
aS:
	Fn14959(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn14960(m, 8976244, 537, 8865263)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aO = 0
	Fn14961(m, 33, 524320, aO, aO)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	k = O
	l = B
	n = aO
	o = A
	goto b
aT:
	aP = O
	goto aU
aV:
	bP = -1
	goto aW
ay:
	Fn14959(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn14960(m, 8976244, 551, 8865263)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aR = 0
	Fn14961(m, 33, 524320, aR, aR)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	k = 0
	l = f
	n = aR
	o = e
	goto b
az:
	aS = -1
	goto aA
a1:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = z
	b3 = 0
	eN = Fn16204(m, L+-8, L+-12, C, i, b3)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN < 0 {
		k = b3
		l = f
		n = h
		o = e
		goto b
	}
	Fn14946(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto y
aB:
	if 0 < aS {
		goto a2
	}
a3:
	Fn14959(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn14960(m, 8976244, 574, 8865263)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	aU = 0
	Fn14961(m, 33, 115, aU, aU)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	k = aU
	l = f
	n = h
	o = e
	goto b
a2:
	U = 0
a4:
	as = 0
	if g == as {
		C = as
		goto n
	}
	if U < 0 {
		C = as
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if eq <= U {
		C = as
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er+U<<2)))
	C = es
n:
	et = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ew = Fn16823(m, eu, ev)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		goto a5
	}
a6:
	bY = U + 1
	if g == 0 {
		goto a7
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	bZ = eB
a8:
	if bY < bZ {
		U = bY
		goto a4
	}
	goto a3
a5:
	bR = q + 4
	ey = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bT = 256
	aT = ez & bT
	eA = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if aT != eA&bT {
		goto a9
	}
	bV = Fn14088(m, bR, bS)
	a = m.M
	if aT != 0 {
		goto ba
	}
	bW = bV
bb:
	bX = bW
bc:
	if bX == 0 {
		goto a1
	}
	goto a6
a9:
	if aT != 0 {
		goto bd
	}
	bU = 1
be:
	bX = bU
	goto bc
bd:
	bU = -1
	goto be
ba:
	bW = 0 - bV
	goto bb
a7:
	bZ = -1
	goto a8
aD:
	b2 = -1
	goto aE
aF:
	E = D
	F = 0
	G = f
	H = h
	I = e
	J = j
	goto d
aG:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = P
	au = b4
	av = e5
	goto aH
aI:
	aw = X
	ax = au
	goto z
aJ:
	aw = X
	ax = au
	goto z
aK:
	E = ay
	F = aw
	G = f
	H = h
	I = e
	J = j
	goto d
aL:
	Q = h
	az = aQ
	Y = e
	aA = j
	goto k
aw:
	aX = Fn14229(m, 23329356)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if aX == 0 {
		goto bf
	}
	b7 = 0
	fn = Fn14237(m, aX, 130, b7, b7)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ca = aX
	goto ax
bf:
	b6 = 0
	E = b6
	F = b6
	G = Q
	H = aW
	I = Y
	J = aA
	goto d
au:
	Fn14959(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	Fn14960(m, 8984985, 496, 8452488)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	ci = 0
	Fn14961(m, 33, 119, ci, ci)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Z = 0
	goto e
u:
	aZ = Fn14239(m, s, aB, 4096)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if aZ <= 0 {
		goto bg
	}
	fP = Fn14242(m, y, aB, aZ)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == aZ {
		goto u
	}
	goto av
bg:
	fL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM != 522 {
		a0 = 1
		goto v
	}
	cj = 0
	fN = Fn14237(m, s, 113, cj, cj)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	a0 = base.B2i32(0 < fN)
	goto v
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	t = c
	u = y
	v = i
	w = r
	goto c
T:
	cm = Fn9514(m, 1, 72)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = cm
	R = cm
	goto U
W:
	fX = base.I32_rem_s(base.I32_extend8_s(aC+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = fX
	goto X
}
func Fn640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cp, d, ac, aL, cq, cr, cs, ct, b, cu, aM, cv, cw, ad, ae, cx int32
	var aN, af, aO, S, T, cy, aP, cz, cA, aQ, ag, aR, ah, U, cB, cC int32
	var aS, cD, cE, aT, V, ai, C, D, s, cF, cG, aU, cH, aj, cI, cJ int32
	var cK, aV, cL, ak, cM, y, aW, al, W, am, X, an, J, aX, aY, aZ int32
	var ao, K, L, ap, a0, a1, a2, a3, aq, t, E, F, cN, cO, a4, cP int32
	var a5, cQ, a6, N, cR, Y, a7, ar, a8, i, j, a9, cS, ba, cT, cU int32
	var Z, cV, cW, bb, k, l, bc, bd, as, be, cX, bf, cY, G, cZ, c0 int32
	var at, c1, c2, c3, c4, c5, z, aa, bg, au, bh, av, q, n, bi, bj int32
	var aw, bk, H, bl, ax, bm, g, ay, az, bn, c6, c7, I, bo, c8, c9 int32
	var bp, bq, da, db, dc, dd, br, de, df, bs, dg, bt, dh, bu, bv, bw int32
	var di, dj, dk, bx, by, dl, dm, bz, dn, do, bA, u, aA, aB, bB, aC int32
	var aD, aE, bC, bD, bE, aF, bF, bG, dp, dq, dr, bH, ds, dt, du, bI int32
	var dv, dw, dx, aG, dy, dz, dA, dB, c, dC, dD, dE, bJ, dF, O, bK int32
	var aH, ab, bL, bM, aI, bN, dG, aJ, bO, bP, bQ, bR, bS, P, bT, bU int32
	var bV, aK, dH, bW, dI, bX, dJ, dK, dL, dM, dN, e, dO, o, dP, dQ int32
	var dR, dS, dT, bY, dU, bZ, dV, b0, dW, b1, dX, b2, b3, dY, dZ, d0 int32
	var d1, d2, d3, b4, v, f, d4, p, d5, d6, d7, d8, d9, b5, ea, b6 int32
	var eb, b7, ec, b8, ed, b9, ca, ee, ef, eg, eh, ei, ej, cb, w, cc int32
	var ek, el, cd, em, en, eo, ce, ep, eq, Q, r, er, cf, cg, ch, ci int32
	var es, et, eu, ev, ew, ex, A, ey, R, cj, ez, ck, eA, cl, cm, eB int32
	var eC, eD, eE, eF, eG, B, eH, x, eI, eJ, cn, co, eK, h int32
	var eL, eM, eN, eO, eP, eQ int64
	_, _, _, _, _ = cu, cv, cX, dq, dy
	cp = m.G0
	d = cp - 208
	m.G0 = d
	if l1 == 0 {
		b = l0
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac == 0 {
		b = l0
		goto r
	}
	aL = 16
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cs = Fn11778(m, ac+aL, cq, l0+aL, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	b = cs
r:
	cu = 25531024
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == 0 {
		goto E
	}
	ad = aM
F:
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = *(*int32)(unsafe.Add(a, uint32(ae+(cx|ad)<<2)))
	if aN == -1 {
		goto G
	}
	af = aN + ae
	aO = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if aO == b {
		ah = af
		goto s
	}
	S = af
	T = aO
H:
	cy = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if cy != ad {
		goto j
	}
	if T == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aP != cz {
		goto j
	}
	cA = Fn27942(m, T+16, b+16, aP)
	a = m.M
	if cA == 0 {
		ah = S
		goto s
	}
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aQ == -1 {
		goto I
	}
	ag = aQ + ae
	aR = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if aR != b {
		S = ag
		T = aR
		goto H
	}
	ah = ag
s:
	U = ah
t:
	if U != 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = 0
K:
	ai = l0 + V
	C = int32(*(*int8)(unsafe.Add(a, uint32(ai+16))))
	D = C & 255
	if base.B2i32(5 <= uint32(D-9))&base.B2i32(D != 32) == 0 {
		goto L
	}
	s = l0 + 16 + aT
	if uint32(s) <= uint32(ai+16) {
		goto M
	}
	if base.B2i32(uint32(D-48) < 10)|base.B2i32(uint32(D|32-97) < 26) != 0 {
		goto u
	}
	if D == 92 {
		goto u
	}
	if D != 0 {
		goto N
	}
u:
	if l0 == b {
		goto k
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cJ&64 != 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = cK - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
k:
	ak = 0
	Fn8924(m, ak, 2, 8784558, ak)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	h = ak
d:
	m.G0 = d + 208
	return h
a:
	return 0
E:
	cv = Fn11765(m, b)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = cw
	goto F
G:
	U = 0
	goto t
I:
	U = 0
	goto t
J:
	if l0 == b {
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cB&64 != 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = cC - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
l:
	cE = *(*int32)(unsafe.Add(a, uint32(U)))
	h = cE
	goto d
L:
	V = V + 1
	goto K
M:
	if l0 == b {
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cF&64 != 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = cG - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto m
	}
	Fn9438(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
m:
	aj = 0
	Fn8924(m, aj, 2, 8666220, aj)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	h = aj
	goto d
N:
	y = ai + 17
	aW = Fn27941(m, 9138221, C, 15)
	a = m.M
	if aW == 0 {
		X = C
		goto v
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+5)))
	W = base.I32_extend8_s(al)
	if C&255 == al {
		X = W
		goto v
	}
	am = 8882552
	if uint32(y) < uint32(s) {
		goto O
	}
	t = y
	E = W
	F = am
h:
	if uint32(s) <= uint32(t) {
		goto P
	}
	a6 = t - l0 - V - 17
	N = Fn9495(m, y, a6)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Y = 0
	a7 = t + 1
	if uint32(a7) < uint32(s) {
		goto Q
	}
	as = Y
	be = Y
R:
	cX = base.B2i32(l0 == b)
	if l0 == b {
		aG = 0
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	cY = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	G = Fn11294(m, 25531120, bf+16, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if c0 == 1 {
		goto S
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = dx
w:
	dy = 25531168
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(dz)+20)) = aG
	dA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(dA)+40)) = be
	dB = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn594(m, N, a6, as, d+56, d+60, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if c == 0 {
		goto T
	}
	Fn9438(m, N)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, _consts[7]))
	if dM == 4096 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	e = d + 80
	if e != 0 {
		goto W
	}
	v = 4
f:
	if 0 <= v {
		goto X
	}
	cc = v
Y:
	if l0 == b {
		goto n
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ek&64 != 0 {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = el - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		goto n
	}
	Fn9438(m, b)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
n:
	en = *(*int32)(unsafe.Add(a, uint32(d)+64))
	Fn590(m, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cc
	ce = 0
	Fn8924(m, ce, 2, 8954782, d+32)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	h = ce
	goto d
O:
	K = y
	L = 1
Z:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ap != 92 {
		goto x
	}
	a0 = K + 1
	if uint32(s) <= uint32(a0) {
		goto x
	}
	a2 = a0
	a3 = L
aa:
	aq = a2 + 1
	if uint32(aq) < uint32(s) {
		K = aq
		L = a3
		goto Z
	}
	t = aq
	E = W
	F = am
	goto h
v:
	an = 8882592
	if uint32(s) <= uint32(y) {
		goto ab
	}
	J = y
ac:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aX == 92 {
		goto ad
	}
ae:
	if aX == C&255 {
		t = J
		E = X
		F = an
		goto h
	}
	aZ = J
af:
	ao = aZ + 1
	if uint32(ao) < uint32(s) {
		J = ao
		goto ac
	}
	t = ao
	E = X
	F = an
	goto h
ab:
	t = y
	E = X
	F = an
	goto h
ad:
	aY = J + 1
	if uint32(aY) < uint32(s) {
		aZ = aY
		goto af
	}
	goto ae
x:
	if ap == al {
		goto ag
	}
	a1 = L
ah:
	a2 = K
	a3 = a1 + base.B2i32(ap == C&255)
	goto aa
ag:
	if L < 2 {
		t = K
		E = W
		F = am
		goto h
	}
	a1 = L - 1
	goto ah
P:
	if l0 == b {
		goto o
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cN&64 != 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = cO - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	if a4 != 0 {
		goto o
	}
	Fn9438(m, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = E
	a5 = 0
	Fn8924(m, a5, 2, F, d+48)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	h = a5
	goto d
y:
	Fn9438(m, b)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	h = co
	goto d
Q:
	ar = a7
	a8 = l0 + aT - t + 15
	i = Y
	j = Y
ai:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch a9 {
	case 0:
		goto aj
	default:
	case 10, 13, 32, 83, 88:
		k = i
		l = j
		goto e
	case 65:
		goto ak
	case 68:
		goto al
	case 74:
		goto am
	case 85:
		goto an
	case 105:
		goto ao
	case 109:
		goto ap
	case 110:
		goto aq
	case 114:
		goto ar
	case 115:
		goto as
	case 117:
		goto at
	case 120:
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_extend8_s(a9)
	Fn8924(m, 0, 2, 9267415, d)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
av:
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	Fn9438(m, N)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Z = 0
	if l0 == b {
		h = Z
		goto d
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cV&64 != 0 {
		h = Z
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = cW - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb == 0 {
		co = Z
		goto y
	}
	h = Z
	goto d
aw:
	as = k
	be = l
	goto R
e:
	bc = 1
	bd = a8 - bc
	if bd != 0 {
		ar = ar + bc
		a8 = bd
		i = k
		j = l
		goto ai
	}
	goto aw
ao:
	k = i | 8
	l = j
	goto e
aj:
	ba = 0
	Fn8924(m, ba, 2, 8606667, ba)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto av
am:
	k = i | 64
	l = j
	goto e
at:
	k = i | 1703936
	l = j
	goto e
an:
	k = i | 262144
	l = j
	goto e
ar:
	k = i
	l = j | 128
	goto e
al:
	k = i | 16
	l = j
	goto e
ak:
	k = i | -2147483648
	l = j
	goto e
au:
	k = i | 128
	l = j
	goto e
as:
	k = i | 32
	l = j
	goto e
aq:
	k = i | 8192
	l = j
	goto e
ap:
	k = i | 1024
	l = j
	goto e
S:
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	if at != 0 {
		goto ax
	}
	c5 = Fn27977(m, 1088)
	a = m.M
	z = c5
ay:
	if z != 0 {
		goto az
	}
aA:
	if z == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(G))) = z
	aG = z
	goto w
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(at)))
	c3 = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, 1088, c1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	z = c3
	goto ay
az:
	aa = -256
aC:
	bg = 256
	au = aa + bg
	if uint32(au-65) < 26 {
		goto aD
	}
	bh = au
aE:
	*(*uint8)(unsafe.Add(a, uint32(aa+z+bg))) = uint8(bh)
	av = aa + 1
	if av != 0 {
		aa = av
		goto aC
	}
	q = av + z
	n = 0
aF:
	if uint32(n-97) <= 25 {
		goto aG
	}
	if uint32(n-65) < 26 {
		goto aH
	}
	bj = n
aI:
	aw = bj
aJ:
	if aw < 256 {
		goto aK
	}
	bk = n
aL:
	*(*uint8)(unsafe.Add(a, uint32(q+n+256))) = uint8(bk)
	H = n + 1
	if H != 256 {
		n = H
		goto aF
	}
	bl = 0
	ax = q + H
	base.MemoryFill(m, ax+256, bl, int32(320))
	bm = ax + 427
	g = bl
aM:
	ay = int32(uint32(g) >> 3)
	if uint32(g-48) < 10 {
		az = 64
		goto z
	}
	if uint32(g-65) < 26 {
		az = 96
		goto z
	}
	if 25 < uint32(g-97) {
		goto aN
	}
	az = 128
z:
	bn = q + (ay + (az + H)) + 256
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	c7 = int32(int64(c6) | int64(int32(1)<<(uint(g&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(c7)
aN:
	I = H + ay
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 26) != 0 {
		goto aO
	}
aP:
	bp = g - 9
	if 23 < uint32(bp) {
		goto A
	}
	if int32(1)<<(uint(bp)%32)&8388639 == 0 {
		goto A
	}
	bq = q + I + 256
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	db = int32(int64(da) | int64(int32(1)<<(uint(g&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(db)
B:
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 6) != 0 {
		goto aQ
	}
aR:
	if uint32(g-33) <= 93 {
		goto aS
	}
	if 94 < uint32(g-32) {
		goto aT
	}
	bu = 1
	bv = 4
aU:
	bw = q + (H + bv) + 480
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	dj = di | bu
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dj)
aT:
	if uint32(g-33) <= 93 {
		goto aV
	}
	bx = 0
aW:
	if bx != 0 {
		goto aX
	}
aY:
	if base.B2i32(g == 127)|base.B2i32(uint32(g) < 32) != 0 {
		goto aZ
	}
a0:
	bA = g + 1
	if bA != 256 {
		g = bA
		goto aM
	}
	u = 0
	aA = 32
	aB = ax + 576
a1:
	bB = base.B2i32(aA == 0) | base.B2i32(uint32(u-9) < 5)
	if uint32(u|32-97) < 26 {
		goto a2
	}
	aC = bB
a3:
	if uint32(u-97) < 26 {
		goto a4
	}
	aD = aC
a5:
	if uint32(u-48) < 10 {
		goto a6
	}
	aE = aD
a7:
	bC = aE + 16
	if base.B2i32(uint32(u-48) < 10)|base.B2i32(uint32(u|32-97) < 26) != 0 {
		goto a8
	}
	bD = aE
a9:
	if u == 95 {
		goto ba
	}
	bE = bD
bb:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bE)
	aF = 1
	bF = u + aF
	if bF != 256 {
		u = bF
		aA = aA - aF
		aB = aB + aF
		goto a1
	}
	goto aA
aD:
	bh = au | 32
	goto aE
aG:
	if uint32(n-97) < 26 {
		goto bc
	}
	bi = n
bd:
	aw = bi
	goto aJ
bc:
	bi = n & 95
	goto bd
aH:
	bj = n | 32
	goto aI
aK:
	bk = aw
	goto aL
aO:
	bo = q + I + 416
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	c9 = int32(int64(c8) | int64(int32(1)<<(uint(g&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(c9)
	goto aP
A:
	if g != 95 {
		goto B
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dd = dc | 128
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dd)
	goto B
aQ:
	br = q + I + 288
	de = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	df = int32(int64(de) | int64(int32(1)<<(uint(g&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(df)
	goto aR
aS:
	bs = q + I + 448
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bt = int32(1) << (uint(g&7) % 32)
	dh = int32(int64(dg) | int64(bt))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(dh)
	bu = bt
	bv = ay
	goto aU
aV:
	dk = Fn27796(m, g)
	a = m.M
	bx = base.B2i32(dk == 0)
	goto aW
aX:
	by = q + I + 512
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dm = int32(int64(dl) | int64(int32(1)<<(uint(g&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(dm)
	goto aY
aZ:
	bz = q + I + 544
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	do = int32(int64(dn) | int64(int32(1)<<(uint(g&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(do)
	goto a0
a2:
	aC = bB | 2
	goto a3
a4:
	aD = aC | 4
	goto a5
a6:
	aE = aD | 8
	goto a7
a8:
	bD = bC
	goto a9
ba:
	bE = bC
	goto bb
aB:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	dp = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	dq = Fn11310(m, 25531120, bG+16, dp)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bH = 0
	Fn8924(m, bH, 2, 8548097, bH)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dt&64 != 0 {
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	bI = du - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	if bI != 0 {
		goto C
	}
	Fn9438(m, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
C:
	Fn9438(m, N)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = 0
	goto d
T:
	if l0 == b {
		goto p
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dD&64 != 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = dE - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		goto p
	}
	Fn9438(m, b)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if O != 183 {
		goto be
	}
	bW = 8606700
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bW
	dI = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dI
	bX = 0
	Fn8924(m, bX, 2, 8427664, d+16)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	Fn9438(m, N)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	h = bX
	goto d
be:
	bK = d - -64
	if 100 <= O {
		goto bg
	}
	if 0 <= O {
		goto bh
	}
	aH = 0 - O
	ab = 9764976
bi:
	if aH <= 0 {
		goto bj
	}
	bL = ab
	bM = aH
bk:
	aI = bL
	bN = bM + 1
bl:
	dG = Fn27955(m, aI)
	a = m.M
	aJ = dG + aI + 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bO != 0 {
		goto bm
	}
bn:
	bW = d - -64
	goto bf
q:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(bK+aK))) = uint8(dH)
	goto bn
D:
	P = 1
	bT = bS
bo:
	*(*uint8)(unsafe.Add(a, uint32(bK+P-1))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bR+P))))
	if bU == 0 {
		goto bp
	}
	bV = P + 1
	if bV != 128 {
		P = bV
		bT = bU
		goto bo
	}
	aK = 127
	goto q
bj:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bQ != 0 {
		bR = ab
		bS = bQ
		goto D
	}
	aK = 0
	goto q
bg:
	aH = O - 100
	ab = 9760432
	goto bi
bh:
	bL = 9767493
	bM = 1
	goto bk
bm:
	bP = bN - 1
	if 2 <= bP {
		aI = aJ
		bN = bP
		goto bl
	}
	bR = aJ
	bS = bO
	goto D
bp:
	aK = P
	goto q
U:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 512
	Fn11318(m, 25531024, 334, d - -64)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto V
bq:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if eq&1 == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 13
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = cl
	cm = Fn11284(m, 25531024, b, d+192)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if cm == 0 {
		x = cl
		goto i
	}
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if eC&128 != 0 {
		goto bs
	}
	eF = Fn9460(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	B = eF
bt:
	*(*int32)(unsafe.Add(a, uint32(cm))) = B
	eH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = eH
	eO = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(B))) = eQ
	x = B
i:
	if l0 == b {
		h = x
		goto d
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if eI&64 != 0 {
		h = x
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	if cn != 0 {
		h = x
		goto d
	}
	co = x
	goto y
W:
	if c == 0 {
		goto bu
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dO != 1346589253 {
		goto bv
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if o&1 == 0 {
		goto bw
	}
	switch int32(4) {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	case 3:
		goto bA
	case 4:
		goto bB
	case 5:
		goto bC
	case 6:
		goto bD
	case 7:
		goto bE
	case 8:
		goto bF
	case 9:
		goto bG
	case 10:
		goto bH
	case 11:
		goto bI
	case 12:
		goto bJ
	case 13:
		goto bK
	case 14:
		goto bL
	case 15:
		goto bM
	case 16:
		goto bN
	case 17:
		goto bO
	case 18:
		goto bP
	case 19:
		goto bQ
	case 20:
		goto bR
	case 21:
		goto bS
	case 22:
		goto bT
	case 23:
		goto bU
	case 24:
		goto bV
	case 25:
		goto bW
	case 26:
		goto bX
	default:
		b4 = -34
	}
bY:
	v = b4
	goto f
bu:
	v = -51
	goto f
bv:
	v = -31
	goto f
bw:
	v = -32
	goto f
b:
	b4 = 0
	goto bY
bT:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(e))) = d3
	goto b
bR:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	goto b
bQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 112
	goto b
bO:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d1
	goto b
bP:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	goto b
bN:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	goto b
bM:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dY
	goto b
bL:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != -1 {
		goto b
	}
	v = -55
	goto f
bK:
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32(o)>>13) & 1
	goto b
bI:
	if o&128 != 0 {
		goto bZ
	}
	b2 = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	goto b
bJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32(o)>>7) & 1
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto b
bG:
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32(o)>>10) & 1
	goto b
bW:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != -1 {
		goto b
	}
	v = -55
	goto f
bF:
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32(o)>>11) & 1
	goto b
bU:
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32(o)>>22) & 1
	goto b
bV:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dW<<3 + 88
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(e))) = (c + 20) & (o << 25 >> 31)
	goto b
bC:
	if o&16 != 0 {
		goto b1
	}
	b0 = 0
b2:
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	goto b
bD:
	if o&16 != 0 {
		goto b3
	}
	bZ = int32(uint32(o)>>8) & 2
b4:
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	goto b
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	goto b
bS:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != -1 {
		goto b
	}
	v = -55
	goto f
bB:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	goto b
bA:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	goto b
bz:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	goto b
by:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ
	goto b
bx:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	goto b
b3:
	bZ = 1
	goto b4
b1:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b0 = dV
	goto b2
bZ:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b2 = dX
	goto b0
X:
	f = d + 76
	if f != 0 {
		goto b5
	}
	w = 4
g:
	if 0 <= w {
		goto bq
	}
	cc = w
	goto Y
b5:
	if c == 0 {
		goto b6
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d4 != 1346589253 {
		goto b7
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if p&1 == 0 {
		goto b8
	}
	switch int32(17) {
	case 0:
		goto b9
	case 1:
		goto ca
	case 2:
		goto cb
	case 3:
		goto cc
	case 4:
		goto cd
	case 5:
		goto ce
	case 6:
		goto cf
	case 7:
		goto cg
	case 8:
		goto ch
	case 9:
		goto ci
	case 10:
		goto cj
	case 11:
		goto ck
	case 12:
		goto cl
	case 13:
		goto cm
	case 14:
		goto cn
	case 15:
		goto co
	case 16:
		goto cp
	case 17:
		goto cq
	case 18:
		goto cr
	case 19:
		goto cs
	case 20:
		goto ct
	case 21:
		goto cu
	case 22:
		goto cv
	case 23:
		goto cw
	case 24:
		goto cx
	case 25:
		goto cy
	case 26:
		goto cz
	default:
		cb = -34
	}
cA:
	w = cb
	goto g
b6:
	w = -51
	goto g
b7:
	w = -31
	goto g
b8:
	w = -32
	goto g
c:
	cb = 0
	goto cA
cv:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	goto c
ct:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ei
	goto c
cs:
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 112
	goto c
cq:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	goto c
cr:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	goto c
cp:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	goto c
co:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	goto c
cn:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != -1 {
		goto c
	}
	w = -55
	goto g
cm:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(p)>>13) & 1
	goto c
ck:
	if p&128 != 0 {
		goto cB
	}
	b9 = 0
cC:
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	goto c
cl:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(p)>>7) & 1
	goto c
cj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto c
ci:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(p)>>10) & 1
	goto c
cy:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != -1 {
		goto c
	}
	w = -55
	goto g
ch:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(p)>>11) & 1
	goto c
cw:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(p)>>22) & 1
	goto c
cx:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ec<<3 + 88
	goto c
cg:
	*(*int32)(unsafe.Add(a, uint32(f))) = (c + 20) & (p << 25 >> 31)
	goto c
ce:
	if p&16 != 0 {
		goto cD
	}
	b7 = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	goto c
cf:
	if p&16 != 0 {
		goto cF
	}
	b6 = int32(uint32(p)>>8) & 2
cG:
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	goto c
cz:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	goto c
cu:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != -1 {
		goto c
	}
	w = -55
	goto g
cd:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d9
	goto c
cc:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	goto c
cb:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	goto c
ca:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	goto c
b9:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	goto c
cF:
	b6 = 1
	goto cG
cD:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b7 = eb
	goto cE
cB:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b9 = ed
	goto cC
br:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = Fn9436(m, Q&-8+24)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	cg = r + 16
	if Q != 0 {
		goto cH
	}
cI:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+cg))) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ch
	ci = Fn11284(m, 25531024, r, d+192)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if ci != 0 {
		goto cJ
	}
	R = cf
cK:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cj&64 != 0 {
		x = R
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	ck = ez - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		x = R
		goto i
	}
	if cj&128 != 0 {
		goto cL
	}
	Fn9438(m, r)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	x = R
	goto i
cH:
	base.MemoryCopy(m, cg, b+16, Q)
	goto cI
cJ:
	et = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if et&128 != 0 {
		goto cM
	}
	ew = Fn9460(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	A = ew
cN:
	*(*int32)(unsafe.Add(a, uint32(ci))) = A
	ey = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ey
	eL = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(A))) = eN
	R = A
	goto cK
cM:
	eu = Fn9436(m, 28)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	A = eu
	goto cN
cL:
	Fn27978(m, r)
	a = m.M
	x = R
	goto i
bs:
	eD = Fn9436(m, 28)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	B = eD
	goto bt
}
func Fn2275(m *base.Module, l0 int32) {
	a := m.M
	var aF, e, E, n, am, W, F, G, H, I, J, K, L, N, O, c int32
	var b, P, f, d, Q, g, R, h, S, T, U, V, an int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, X, ao, Y, ap, Z, aq, aa, ar int64
	var ab, as, ac, at, ad, au, av, aO, aw, o, p, q, r, s, t, u int64
	var v, w, x, y, z, A, B, C, D, i, j, k, aP, aQ, aR, aS int64
	var aT, aU, aV, l, aW, ax, aX, aY, aZ, a0, a1, a2, a3, a4, ae, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, ay, bd, be, bf, bg, bh, bi, bj, bk int64
	var af, bl, bm, bn, bo, bp, bq, br, bs, az, bt, bu, bv, bw, bx, by int64
	var bz, bA, ag, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aA, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, ah, bS, bT, bU, bV, bW, bX, bY, bZ, aB, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, aC, b8, b9, ca, cb, cc, cd, ce, cf int64
	var aD, cg, ch, ci, cj, ck, cl, cm, cn, aE, co, cp, cq, cr, cs, ct int64
	var cu, cv, ai, cw, cx, cy, cz, cA, cB, cC, cD, aj, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, ak, cM, cN, cO, cP, cQ, cR, cS, cT, al int64
	aF = m.G0
	e = aF - 128
	m.G0 = e
	E = 0
	for {
		n = l0 + E
		aG = int64(*(*uint8)(unsafe.Add(a, uint32(n+105))))
		aH = int64(*(*uint8)(unsafe.Add(a, uint32(n+104))))
		aI = int64(*(*uint8)(unsafe.Add(a, uint32(n+106))))
		aJ = int64(*(*uint8)(unsafe.Add(a, uint32(n+107))))
		aK = int64(*(*uint8)(unsafe.Add(a, uint32(n+108))))
		aL = int64(*(*uint8)(unsafe.Add(a, uint32(n+109))))
		aM = int64(*(*uint8)(unsafe.Add(a, uint32(n+110))))
		aN = int64(*(*uint8)(unsafe.Add(a, uint32(n+111))))
		*(*int64)(unsafe.Add(a, uint32(e - -64 + E))) = aG<<48 | aH<<56 | aI<<40 | aJ<<32 | aK<<24 | aL<<16 | aM<<8 ^ aN
		am = E + 8
		if am != 64 {
			E = am
			continue
		}
		break
		break
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ao = *(*int64)(unsafe.Add(a, uint32(e)+120))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ap = *(*int64)(unsafe.Add(a, uint32(e)+112))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int64)(unsafe.Add(a, uint32(e)+104))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int64)(unsafe.Add(a, uint32(e)+96))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int64)(unsafe.Add(a, uint32(e)+88))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int64)(unsafe.Add(a, uint32(e)+80))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	au = *(*int64)(unsafe.Add(a, uint32(e)+64))
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(e)+72))
	aw = av ^ aO
	o = ab ^ as
	p = ac ^ at
	q = ad ^ au
	r = aw
	s = X
	t = X ^ ao
	u = Y ^ ap
	v = Z ^ aq
	w = aa ^ ar
	x = Y
	y = Z
	z = aa
	A = ab
	B = ac
	C = ad
	D = av
	W = 8
	for {
		F = base.I32_wrap_i64(A)
		G = base.I32_wrap_i64(B)
		H = base.I32_wrap_i64(D)
		I = base.I32_wrap_i64(C)
		J = base.I32_wrap_i64(o)
		K = base.I32_wrap_i64(p)
		L = base.I32_wrap_i64(r)
		N = base.I32_wrap_i64(q)
		i = 32
		j = 40
		k = 48
		O = base.I32_wrap_i64(z)
		c = 255
		b = 3
		aP = *(*int64)(unsafe.Add(a, uint32(O&c<<(uint(b)%32))+uint32(_consts[10])))
		P = base.I32_wrap_i64(y)
		f = 5
		d = 2040
		aQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[11])))
		Q = base.I32_wrap_i64(x)
		g = 13
		aR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[12])))
		R = base.I32_wrap_i64(s)
		h = 21
		aS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[13])))
		aT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		aU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		aV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		l = 56
		aW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		ax = aP ^ (aQ ^ (aR ^ (aS ^ (aT ^ (aU ^ (aV ^ aW))))))
		S = base.I32_wrap_i64(w)
		aX = *(*int64)(unsafe.Add(a, uint32(S&c<<(uint(b)%32))+uint32(_consts[10])))
		T = base.I32_wrap_i64(v)
		aY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[11])))
		U = base.I32_wrap_i64(u)
		aZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[12])))
		V = base.I32_wrap_i64(t)
		a0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[13])))
		a1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		a2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		a3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		a4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		ae = ax ^ (aX ^ (aY ^ (aZ ^ (a0 ^ (a1 ^ (a2 ^ (a3 ^ a4)))))))
		a5 = *(*int64)(unsafe.Add(a, uint32(F&c<<(uint(b)%32))+uint32(_consts[10])))
		a6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[11])))
		a7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[12])))
		a8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[13])))
		a9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		ba = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		bb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		ay = a5 ^ (a6 ^ (a7 ^ (a8 ^ (a9 ^ (ba ^ (bb ^ bc))))))
		bd = *(*int64)(unsafe.Add(a, uint32(J&c<<(uint(b)%32))+uint32(_consts[10])))
		be = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[11])))
		bf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[12])))
		bg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[13])))
		bh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		bi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		bj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		bk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		af = ay ^ (bd ^ (be ^ (bf ^ (bg ^ (bh ^ (bi ^ (bj ^ bk)))))))
		bl = *(*int64)(unsafe.Add(a, uint32(G&c<<(uint(b)%32))+uint32(_consts[10])))
		bm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&d)+uint32(_consts[11])))
		bn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[12])))
		bo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[13])))
		bp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		bq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		br = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		az = bl ^ (bm ^ (bn ^ (bo ^ (bp ^ (bq ^ (br ^ bs))))))
		bt = *(*int64)(unsafe.Add(a, uint32(K&c<<(uint(b)%32))+uint32(_consts[10])))
		bu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[11])))
		bv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[12])))
		bw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[13])))
		bx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		by = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		bz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		bA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		ag = az ^ (bt ^ (bu ^ (bv ^ (bw ^ (bx ^ (by ^ (bz ^ bA)))))))
		bB = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
		bC = *(*int64)(unsafe.Add(a, uint32(H&c<<(uint(b)%32))+uint32(_consts[10])))
		bD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&d)+uint32(_consts[11])))
		bE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&d)+uint32(_consts[12])))
		bF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[13])))
		bG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		bH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		bI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		aA = bB ^ (bC ^ (bD ^ (bE ^ (bF ^ (bG ^ (bH ^ (bI ^ bJ)))))))
		bK = *(*int64)(unsafe.Add(a, uint32(L&c<<(uint(b)%32))+uint32(_consts[10])))
		bL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[11])))
		bM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[12])))
		bN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[13])))
		bO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		bP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		bQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		bR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		ah = aA ^ (bK ^ (bL ^ (bM ^ (bN ^ (bO ^ (bP ^ (bQ ^ bR)))))))
		bS = *(*int64)(unsafe.Add(a, uint32(I&c<<(uint(b)%32))+uint32(_consts[10])))
		bT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[11])))
		bU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&d)+uint32(_consts[12])))
		bV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&d)+uint32(_consts[13])))
		bW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		bX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		bY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		aB = bS ^ (bT ^ (bU ^ (bV ^ (bW ^ (bX ^ (bY ^ bZ))))))
		b0 = *(*int64)(unsafe.Add(a, uint32(R&c<<(uint(b)%32))+uint32(_consts[10])))
		b1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[11])))
		b2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[12])))
		b3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&d)+uint32(_consts[13])))
		b4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		b5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		b6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		b7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		aC = b0 ^ (b1 ^ (b2 ^ (b3 ^ (b4 ^ (b5 ^ (b6 ^ b7))))))
		b8 = *(*int64)(unsafe.Add(a, uint32(Q&c<<(uint(b)%32))+uint32(_consts[10])))
		b9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[11])))
		ca = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[12])))
		cb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[13])))
		cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		cf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		aD = b8 ^ (b9 ^ (ca ^ (cb ^ (cc ^ (cd ^ (ce ^ cf))))))
		cg = *(*int64)(unsafe.Add(a, uint32(P&c<<(uint(b)%32))+uint32(_consts[10])))
		ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[11])))
		ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[12])))
		cj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[13])))
		ck = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		cl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		cm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		cn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		aE = cg ^ (ch ^ (ci ^ (cj ^ (ck ^ (cl ^ (cm ^ cn))))))
		co = *(*int64)(unsafe.Add(a, uint32(N&c<<(uint(b)%32))+uint32(_consts[10])))
		cp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[11])))
		cq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[12])))
		cr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[13])))
		cs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		ct = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		cv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		ai = co ^ (cp ^ (cq ^ (cr ^ (cs ^ (ct ^ (cu ^ cv)))))) ^ aB
		cw = *(*int64)(unsafe.Add(a, uint32(V&c<<(uint(b)%32))+uint32(_consts[10])))
		cx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[11])))
		cy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[12])))
		cz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[13])))
		cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		cD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		aj = cw ^ (cx ^ (cy ^ (cz ^ (cA ^ (cB ^ (cC ^ cD)))))) ^ aC
		cE = *(*int64)(unsafe.Add(a, uint32(U&c<<(uint(b)%32))+uint32(_consts[10])))
		cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[11])))
		cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[12])))
		cH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[13])))
		cI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		cJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		cK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		cL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		ak = cE ^ (cF ^ (cG ^ (cH ^ (cI ^ (cJ ^ (cK ^ cL)))))) ^ aD
		cM = *(*int64)(unsafe.Add(a, uint32(T&c<<(uint(b)%32))+uint32(_consts[10])))
		cN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[11])))
		cO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[12])))
		cP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[13])))
		cQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14])))
		cR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15])))
		cS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17])))
		cT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		al = cM ^ (cN ^ (cO ^ (cP ^ (cQ ^ (cR ^ (cS ^ cT)))))) ^ aE
		an = W + 8
		if an != 88 {
			o = ae
			p = af
			q = ah
			r = ag
			s = aB
			t = ai
			u = aj
			v = ak
			w = al
			x = aC
			y = aD
			z = aE
			A = ax
			B = ay
			C = aA
			D = az
			W = an
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag ^ aw
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ai ^ ao ^ X
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aj ^ ap ^ Y
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ak ^ aq ^ Z
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al ^ ar ^ aa
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae ^ as ^ ab
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af ^ at ^ ac
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah ^ au ^ ad
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e + 128
	return
}
func Fn3635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, cD, b, S, cE, cF, T, cG, cH, bd, be, cI, c, U, cJ, cK int32
	var bf, cL, cM, V, cN, cO, bg, cP, cQ, W, cR, cS, bh, bi, cT, r int32
	var X, bj, bk, bl, cU, cV, e, s, d, cW, t, cX, bm, cY, cZ, c0 int32
	var c1, Y, bn, bo, Z, c2, bp, bq, br, B, bs, c3, c4, c5, bt, c6 int32
	var c7, p, l, bu, C, c8, bv, bw, bx, c9, D, by, aa, da, bz, db int32
	var bA, bB, ab, ac, ad, ae, af, ag, bC, dc, dd, ah, ai, aj, bD, ak int32
	var de, bE, df, bF, al, u, dg, dh, bG, di, am, n, v, dj, bH, dk int32
	var dl, dm, dn, do, dp, g, bI, an, ao, dq, bJ, dr, bK, bL, ap, aq int32
	var ar, as, at, au, bM, ds, dt, av, aw, ax, bN, ay, du, bO, dv, bP int32
	var dw, dx, az, dy, i, E, w, bQ, bR, F, aA, aB, bS, dz, G, dA int32
	var aC, bT, aD, bU, H, aE, aF, aG, bV, dB, dC, aH, aI, I, bW, bX int32
	var aJ, aK, dD, bY, dE, bZ, b0, aL, aM, aN, aO, aP, aQ, b1, dF, dG int32
	var aR, aS, aT, b2, aU, dH, aV, dI, dJ, aW, b3, dK, b4, b5, dL, b6 int32
	var aX, j, aY, x, dM, dN, dO, J, aZ, a0, a1, a2, a3, b7, dP, dQ int32
	var a4, a5, K, b8, b9, ca, dR, dS, dT, dU, a6, y, cb, cc, cd, ce int32
	var cf, cg, ch, a7, dV, dW, ci, cj, dX, dY, a8, L, a9, z, ck, h int32
	var cl, cm, dZ, d0, cn, co, cp, cq, cr, ba, cs, ct, d1, d2, d3, N int32
	var d4, d5, bb, bc, d6, cu, cv, cw, o, A, d7, cx, d8, d9, ea, eb int32
	var ec, ed, ee, ef, q, f, eg, cy, eh, cz, cA, cB, cC, O, P, Q int32
	var R, ei int32
	var ej int64
	k = 0
	cD = m.G0
	b = cD - 1088
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S-6) <= 4294967292 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, _consts[19]))
	T = l0 + 48
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cG == 6 {
		goto w
	}
	bd = 1
	be = Fn9542(m, T, bd)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if be == 0 {
		cB = T
		cC = bd
		goto i
	}
	c = be
x:
	U = l0 - -64
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cJ == 4 {
		goto y
	}
	bf = 2
	cL = Fn9548(m, U, b+4, bf)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		cz = U
		cA = bf
		goto j
	}
z:
	V = l0 + 80
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cN == 4 {
		goto A
	}
	bg = 3
	cP = Fn9548(m, V, b, bg)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		cz = V
		cA = bg
		goto j
	}
B:
	if S == 3 {
		e = cF
		s = k
		goto e
	}
	W = l0 + 96
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cR == 6 {
		goto C
	}
	bh = 4
	bi = Fn9542(m, W, bh)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bi == 0 {
		cB = W
		cC = bh
		goto i
	}
	r = bi
D:
	if S != 5 {
		e = r
		s = k
		goto e
	}
	X = l0 + 112
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bj != 6 {
		goto E
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	e = r
	s = cV
e:
	d = Fn3616(m, s, 5)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		goto F
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bm = cX & 7
	if bm != 0 {
		goto G
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4 < uint32(c0-21) {
		goto k
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if c1&2 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto H
	}
	bn = c + 16
	bo = Y
	Z = bn
I:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	bp = bo - base.B2i32(c2 < -64)
	bq = Z + 1
	if uint32(bq) < uint32(bn+Y) {
		bo = bp
		Z = bq
		goto I
	}
	p = bp
	l = t
f:
	if l < 0 {
		goto J
	}
	C = l
K:
	if base.B2i32(0 <= C)&base.B2i32(uint32(C) <= uint32(p)) != 0 {
		bv = C
		goto l
	}
	Fn9533(m, 2, 8844894, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
c:
	m.G0 = b + 1088
	return
g:
	Fn9525(m, R, Q, 0, P, O)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto c
v:
	Fn9524(m, 3, 5)
	a = m.M
	cE = m.ExcPending
	if cE == 0 {
		O = k
		P = 0
		Q = k
		R = 1
		goto g
	}
a:
	return
i:
	O = cB
	P = 4
	Q = cC
	R = 9
	goto g
w:
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	c = cH
	goto x
j:
	O = cz
	P = 0
	Q = cA
	R = 9
	goto g
y:
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	goto z
A:
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cO
	goto B
C:
	cS = *(*int32)(unsafe.Add(a, uint32(W)))
	r = cS
	goto D
E:
	if bj == 1 {
		e = r
		s = k
		goto e
	}
	bk = 5
	bl = Fn9542(m, X, bk)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if bl != 0 {
		e = r
		s = bl
		goto e
	}
	O = X
	P = 5
	Q = bk
	R = 9
	goto g
l:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if bw < 0 {
		goto L
	}
	i = bv
	E = bw
M:
	w = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	if bQ != 0 {
		goto N
	}
O:
	if i == 0 {
		goto P
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 22404112 {
		goto m
	}
	if uint32(i) < uint32(N) {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[19]))
	q = d4
h:
	if q == 0 {
		goto c
	}
	f = q
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eg&64 != 0 {
		goto Q
	}
	cy = 262
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cy
	goto c
F:
	bv = 0
	goto l
G:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = base.I32_div_u_s(cY, bm)
	p = cZ
	l = t
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 16
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = B
	if br == B {
		p = B
		l = t
		goto f
	}
	bs = B
S:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+48, b+8, b+576, 128, b+572)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = c4 + bs
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c6 != 0 {
		bs = bt
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = bt
	l = c7
	goto f
H:
	p = 0
	l = t
	goto f
J:
	bu = p + l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	C = bu
	goto K
T:
	Fn9533(m, 3, 8844894, 0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto c
L:
	bx = 0
	Fn8924(m, bx, 8192, 8912643, bx)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	D = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 0
	if by != 0 {
		goto U
	}
	bE = k
V:
	df = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = df + bE
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < al {
		goto W
	}
	az = bF
X:
	if az < 0 {
		goto T
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = dy
	E = az
	goto M
U:
	aa = k
Y:
	da = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bz = m.T0[da].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+48, b+8, b+576, 128, b+572)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bz != 0 {
		goto Z
	}
	ak = aa
aa:
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if de != 0 {
		aa = ak
		goto Y
	}
	bE = ak
	goto V
Z:
	bA = bz
	bB = aa
ab:
	ab = 1
	ac = bA - ab
	ad = *(*int32)(unsafe.Add(a, uint32(b+576+ac<<2)))
	if uint32(ad) < 4352 {
		aj = ab
		goto n
	}
	ae = 126
	af = 0
ac:
	ag = int32(uint32(ae+af) >> 1)
	bC = ag << 3
	dc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	if uint32(ad) < uint32(dc) {
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	if uint32(ad) <= uint32(dd) {
		goto ae
	}
	ah = ae
	ai = ag + 1
af:
	if uint32(ai) < uint32(ah) {
		ae = ah
		af = ai
		goto ac
	}
	aj = ab
n:
	bD = aj + bB
	if ac != 0 {
		bA = ac
		bB = bD
		goto ab
	}
	ak = bD
	goto aa
ad:
	ah = ag
	ai = af
	goto af
ae:
	aj = 2
	goto n
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 22404112 {
		goto o
	}
	if u != 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, _consts[19]))
	g = dg
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 16
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = an
	if bI != 0 {
		goto ag
	}
	bO = an
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dv - bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bP&64 != 0 {
		goto p
	}
	if bP&128 != 0 {
		goto ai
	}
	Fn9438(m, g)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
p:
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	az = dx
	goto X
o:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bG = dh & 7
	if bG != 0 {
		goto aj
	}
	do = Fn3626(m, D, u, 0, al, d)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	g = do
	goto d
aj:
	if u == 0 {
		goto ak
	}
	am = al * bG
	if uint32(am) < uint32(u) {
		goto al
	}
	n = u
am:
	if 2 <= uint32(n) {
		goto an
	}
	if am == 0 {
		goto ao
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	dn = *(*int32)(unsafe.Add(a, uint32(dm<<2)+uint32(_consts[22])))
	g = dn
	goto d
ak:
	di = *(*int32)(unsafe.Add(a, _consts[19]))
	g = di
	goto d
al:
	n = am
	goto am
an:
	v = Fn9488(m, n, 1, 24)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bH = v + 16
	if n != 0 {
		goto ap
	}
aq:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(n+bH))) = uint8(dk)
	g = v
	goto d
ap:
	base.MemoryCopy(m, bH, D, n)
	goto aq
ao:
	dl = *(*int32)(unsafe.Add(a, _consts[19]))
	g = dl
	goto d
ag:
	ao = an
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bJ = m.T0[dq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+48, b+8, b+576, 128, b+572)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if bJ != 0 {
		goto as
	}
	ay = ao
at:
	du = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if du != 0 {
		ao = ay
		goto ar
	}
	bO = ay
	goto ah
as:
	bK = bJ
	bL = ao
au:
	ap = 1
	aq = bK - ap
	ar = *(*int32)(unsafe.Add(a, uint32(b+576+aq<<2)))
	if uint32(ar) < 4352 {
		ax = ap
		goto q
	}
	as = 126
	at = 0
av:
	au = int32(uint32(as+at) >> 1)
	bM = au << 3
	ds = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[20])))
	if uint32(ar) < uint32(ds) {
		goto aw
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[21])))
	if uint32(ar) <= uint32(dt) {
		goto ax
	}
	av = as
	aw = au + 1
ay:
	if uint32(aw) < uint32(av) {
		as = av
		at = aw
		goto av
	}
	ax = ap
q:
	bN = ax + bL
	if aq != 0 {
		bK = aq
		bL = bN
		goto au
	}
	ay = bN
	goto at
aw:
	av = au
	aw = at
	goto ay
ax:
	ax = 2
	goto q
ai:
	Fn27978(m, g)
	a = m.M
	goto p
az:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	ef = *(*int32)(unsafe.Add(a, uint32(ee<<2)+uint32(_consts[22])))
	q = ef
	goto h
aA:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ec = Fn3626(m, w, eb, i, -1, d)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	q = ec
	goto h
N:
	F = i
	aA = bR
	aB = E
	bS = 1
aB:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = m.T0[dz].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+44, b+40, b+48, 128, b+36)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if uint32(G) <= uint32(F) {
		goto aC
	}
	aC = F
	bT = aA
	aD = aB
aD:
	bU = 1
	H = *(*int32)(unsafe.Add(a, uint32(b+48+aC<<2)))
	if uint32(H) < 4352 {
		I = bU
		goto r
	}
	aE = 126
	aF = 0
aE:
	aG = int32(uint32(aE+aF) >> 1)
	bV = aG << 3
	dB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[20])))
	if uint32(H) < uint32(dB) {
		goto aF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[21])))
	if uint32(H) <= uint32(dC) {
		goto aG
	}
	aH = aE
	aI = aG + 1
aH:
	if uint32(aI) < uint32(aH) {
		aE = aH
		aF = aI
		goto aE
	}
	I = bU
r:
	if uint32(aD) < uint32(I) {
		goto aI
	}
	cp = aD - I
	cq = bT | base.B2i32(H == -1)
	cr = aC + 1
	if cr != G {
		aC = cr
		bT = cq
		aD = cp
		goto aD
	}
	ba = cq
	cs = cp
	ct = 0
aJ:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d1 != 0 {
		F = ct
		aA = ba
		aB = cs
		bS = 0
		goto aB
	}
	if ba&1 != 0 {
		goto aA
	}
	goto O
aC:
	ba = aA
	cs = aB
	ct = F - G
	goto aJ
aF:
	aH = aG
	aI = aF
	goto aH
aG:
	I = 2
	goto r
aI:
	bW = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bX
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aJ
	if bX != 0 {
		goto aK
	}
	aV = aJ
aL:
	if uint32(E) <= uint32(aV) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ej = *(*int64)(unsafe.Add(a, _consts[23]))
	aW = E - aV
	b3 = Fn9485(m, aW+17)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ej, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = b3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b4 + aW
	if bS == 0 {
		goto aN
	}
	b6 = 1
aO:
	aX = b6
	j = i
	aY = aW
	x = G
s:
	if aX == 0 {
		goto aP
	}
	if uint32(j) < uint32(x) {
		goto aQ
	}
	cn = j - x
	co = aY
aR:
	aX = 0
	j = cn
	aY = co
	goto s
aK:
	aK = aJ
aS:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bY = m.T0[dD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+572, b+568, b+576, 128, b+564)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if bY != 0 {
		goto aT
	}
	aU = aK
aU:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if dH != 0 {
		aK = aU
		goto aS
	}
	aV = aU
	goto aL
aT:
	bZ = bY
	b0 = aK
aV:
	aL = 1
	aM = bZ - aL
	aN = *(*int32)(unsafe.Add(a, uint32(b+576+aM<<2)))
	if uint32(aN) < 4352 {
		aT = aL
		goto t
	}
	aO = 126
	aP = 0
aW:
	aQ = int32(uint32(aO+aP) >> 1)
	b1 = aQ << 3
	dF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[20])))
	if uint32(aN) < uint32(dF) {
		goto aX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[21])))
	if uint32(aN) <= uint32(dG) {
		goto aY
	}
	aR = aO
	aS = aQ + 1
aZ:
	if uint32(aS) < uint32(aR) {
		aO = aR
		aP = aS
		goto aW
	}
	aT = aL
t:
	b2 = aT + b0
	if aM != 0 {
		bZ = aM
		b0 = b2
		goto aV
	}
	aU = b2
	goto aU
aX:
	aR = aQ
	aS = aP
	goto aZ
aY:
	aT = 2
	goto t
aM:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dI&64 != 0 {
		f = e
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ + 1
	f = e
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dL
	b6 = b5
	goto aO
aP:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dN = m.T0[dM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+44, b+40, b+48, 128, b+36)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aX = 1
	x = dN
	goto s
aQ:
	J = j
	aZ = aY
a0:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+48+J<<2)))
	if uint32(a0) < 4352 {
		K = 1
		goto u
	}
	a1 = 126
	a2 = 0
a1:
	a3 = int32(uint32(a1+a2) >> 1)
	b7 = a3 << 3
	dP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[20])))
	if uint32(a0) < uint32(dP) {
		goto a2
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[21])))
	if uint32(a0) <= uint32(dQ) {
		K = 2
		goto u
	}
	a4 = a1
	a5 = a3 + 1
a3:
	if uint32(a5) < uint32(a4) {
		a1 = a4
		a2 = a5
		goto a1
	}
	K = 1
u:
	if uint32(aZ) < uint32(K) {
		goto a4
	}
	b8 = aZ - K
	b9 = J + 1
	if b9 != x {
		J = b9
		aZ = b8
		goto a0
	}
	ca = 0
	dR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.T0[dR].(func(*base.Module, int32, int32, int32, int32))(m, j<<2+(b+48), x-j, b+8, ca)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cn = ca
	co = b8
	goto aR
a4:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.T0[dT].(func(*base.Module, int32, int32, int32, int32))(m, b+48+j<<2, J-j, b+8, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != 0 {
		goto a5
	}
	a9 = a6
a6:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a9 - z - 16
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ck)
	f = z
	goto b
a2:
	a4 = a3
	a5 = a2
	goto a3
a7:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cm - h - 16
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(cl)
	if d != 22730240 {
		f = h
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dZ == 4 {
		f = h
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d0 | 512
	f = h
	goto b
a5:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cb-a6) < uint32(y) {
		goto a8
	}
	a8 = a6
	L = y
a9:
	if L != 0 {
		goto ba
	}
bb:
	a9 = a8 + L
	goto a6
a8:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = 1
	ce = cb - cc - 16
	cf = int32(uint32(ce) >> (uint(cd) % 32))
	if uint32(y) < uint32(cf) {
		goto bc
	}
	cg = y
bd:
	ch = cg + ce
	a7 = Fn9502(m, cc, cd, ch, 17)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if a7 == 0 {
		goto a7
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	ci = 16
	cj = a7 + ci
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj + ch
	dX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = dY - dW + cj - ci
	L = dX
	goto a9
bc:
	cg = cf
	goto bd
ba:
	base.MemoryCopy(m, a8, bW, L)
	goto bb
P:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if d2&64 == 0 {
		d3 = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = d3 + 1
		f = c
		goto b
	}
	f = c
	goto b
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = d5 & 7
	if bb != 0 {
		goto be
	}
	d9 = Fn3626(m, w, N, i, -1, d)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	q = d9
	goto h
be:
	bc = bb * i
	if uint32(N) <= uint32(bc) {
		goto bf
	}
	cu = bc + w
	cv = 0 - bb
	cw = N - bc
	if uint32(cv) < uint32(cw) {
		goto bg
	}
	o = cw
bh:
	if uint32(o) < 2 {
		goto az
	}
	A = Fn9488(m, o, 1, 24)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cx = A + 16
	if o != 0 {
		goto bi
	}
bj:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+cx))) = uint8(d8)
	f = A
	goto b
bf:
	d6 = *(*int32)(unsafe.Add(a, _consts[19]))
	q = d6
	goto h
bg:
	o = cv
	goto bh
bi:
	base.MemoryCopy(m, cx, cu, o)
	goto bj
Q:
	cy = 6
	goto R
}
func Fn4253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, cC, b, cD, cE, cF, cG, O, P, cH, cI, cJ, cK, cL, c, cM int32
	var cN, cO, cP, cQ, ar, cR, cS, cT, cU, as, cV, cW, at, au, av, aw int32
	var ax, cX, cY, cZ, c0, c1, c2, ay, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, w, de, df, dg, x, dh, di, dj, dk, dl, dm, Q, dn int32
	var do, dp, dq, az, dr, l, aA, aB, aC, ds, dt, du, aD, dv, n, aE int32
	var aF, aG, aH, dw, dx, dy, dz, dA, aI, dB, o, aJ, aK, aL, dC, dD int32
	var dE, aM, dF, p, aN, aO, aP, aQ, R, S, aR, dG, dH, dI, dJ, dK int32
	var T, aS, dL, aT, aU, aV, aW, dM, dN, dO, dP, dQ, y, dR, dS, dT int32
	var dU, dV, aX, dW, e, dX, dY, dZ, d0, d1, d2, d3, d4, aY, aZ, a0 int32
	var a1, a2, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, a3, q, f, ef int32
	var eg, G, eh, a4, ei, ej, ek, a5, el, a6, a7, z, U, V, a8, a9 int32
	var d, ba, A, bb, em, en, eo, ep, bc, eq, er, bd, es, be, bf, bg int32
	var W, g, H, bh, bi, bj, I, bk, J, et, K, eu, X, ev, ew, bl int32
	var ex, ey, bm, ez, eA, Y, bn, bo, Z, aa, bp, eB, eC, bq, br, bs int32
	var eD, bt, eE, bu, h, L, r, bv, eF, bw, eG, eH, ab, bx, eI, by int32
	var ac, i, eJ, ad, bz, eK, eL, eM, eN, bA, ae, eO, s, eP, eQ, eR int32
	var af, bB, B, ag, eS, j, t, bC, eT, bD, eU, eV, ah, bE, eW, bF int32
	var ai, k, eX, aj, bG, eY, eZ, e0, e1, bH, ak, e2, u, e3, e4, bI int32
	var e5, v, e6, e7, e8, e9, fa, bJ, bK, bL, bM, bN, fb, fc, fd, fe int32
	var ff, bO, bP, bQ, bR, bS, bT, fg, fh, fi, fj, fk, fl, fm, bU, bV int32
	var fn, fo, fp, al, bW, bX, am, bY, bZ, b0, fq, C, b1, fr, b2, b3 int32
	var an, b4, fs, ao, b5, b6, b7, ft, b8, b9, fu, ca, cb, fv, cc, cd int32
	var fw, D, ce, fx, cf, cg, ap, ch, fy, aq, ci, cj, ck, fz, cl, cm int32
	var fA, cn, co, N, fB, cp, fC, fD, E, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR int32
	var fS float64
	var cq, fT, fU, cr, cs, fV, ct, fW, fX, fY, cu, fZ, f0, cv, cw, f1 int64
	var f2, cx, cy, f3, cz, cA, cB, f4 int64
	_, _, _, _, _, _, _, _, _ = de, dh, dR, ea, ed, fG, fK, fO, fQ
	F = 0
	cC = m.G0
	b = cC - 400
	m.G0 = b
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if cD == 1 {
		goto E
	}
F:
	cF = 0
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(cF)
c:
	m.G0 = b + 400
	return 0
G:
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	fS = Fn9104(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[27])) = 0
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(O)
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(O)
	*(*int64)(unsafe.Add(a, _consts[30])) = base.I64_trunc_sat_f64_s(fS)
	P = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = P
	*(*int32)(unsafe.Add(a, _consts[32])) = P
	*(*int32)(unsafe.Add(a, _consts[33])) = P
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if cH == O {
		goto H
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if cJ == 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
m:
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if cT == 1 {
		goto J
	}
K:
	ay = *(*int32)(unsafe.Add(a, _consts[38]))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+81)))
	if c3 == 1 {
		goto L
	}
	bU = ay
M:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+80)))
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(bV)
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if fn == 1 {
		goto N
	}
	if bV&1 == 0 {
		goto n
	}
O:
	fp = *(*int32)(unsafe.Add(a, _consts[38]))
	cB = *(*int64)(unsafe.Add(a, uint32(fp)+64))
	f4 = *(*int64)(unsafe.Add(a, _consts[40]))
	if cB == f4 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = cB
	al = 0
P:
	bW = al << 2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[41])))
	if bX != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[41]))) = 0
	bZ = al + 1
	if bZ != 1024 {
		al = bZ
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[43]))
	if b0 == 0 {
		N = F
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, _consts[3]))
	C = fq
	b1 = b0 * 24
S:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if fr == 0 {
		goto p
	}
	b2 = C + 20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	if an == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if b4 <= 0 {
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = fs
	b5 = b4
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if uint32(b3) < uint32(b7) {
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if uint32(b7+ft) <= uint32(b3) {
		goto q
	}
	b9 = 1
U:
	if b9 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	Fn11307(m, 25531024, C)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
p:
	ca = 24
	cb = b1 - ca
	if cb != 0 {
		C = C + ca
		b1 = cb
		goto S
	}
	N = F
d:
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(N)
o:
	fB = *(*int32)(unsafe.Add(a, _consts[38]))
	cp = *(*int32)(unsafe.Add(a, uint32(fB)+92))
	if cp == 0 {
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cp)+252))
	fD = *(*int32)(unsafe.Add(a, _consts[26]))
	E = fC & (fD ^ -1)
	if E == 0 {
		goto c
	}
	if E&1 != 0 {
		goto V
	}
W:
	if E&2 != 0 {
		goto X
	}
Y:
	if E&4 != 0 {
		goto Z
	}
r:
	fQ = 25543920
	fR = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = fR | E
	goto c
E:
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if cE&1 != 0 {
		goto G
	}
	goto F
a:
	return 0
H:
	cI = 0
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(cI)
	goto c
I:
	cK = Fn12064(m, 9215187, b+256)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto aa
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint32)(unsafe.Add(a, _consts[36])) = uint32(cq)
	if uint64(cq) < 4294967296 {
		goto m
	}
	c = Fn9460(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(cN)
	fT = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fT
	fU = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = fU
	Fn11409(m, c, 9212211, 4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cP&64 != 0 {
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
s:
	Fn4139(m, 2, 8850669, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
aa:
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
	goto m
J:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 42
	Fn4139(m, 2, 8958337, b+240)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	if as == -1 {
		goto t
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 256
	cV = Fn12022(m, as, 8, b+224)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != -1 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	au = *(*int32)(unsafe.Add(a, _consts[51]))
	if au == 0 {
		goto ab
	}
	aw = au
ac:
	if uint32(at) <= 76 {
		goto ad
	}
	ax = 0
ae:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[52]))))
	cY = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	cZ = Fn27816(m, cX+24457136, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cZ
	c0 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c0
	Fn4139(m, 4, 9241777, b+208)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
t:
	c2 = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(c2)
	goto K
ab:
	av = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = av
	aw = av
	goto ac
ad:
	ax = at
	goto ae
L:
	Fn4229(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[38]))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+81)))
	if c6 != 1 {
		goto b
	}
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -1
	c7 = *(*int32)(unsafe.Add(a, _consts[49]))
	c8 = Fn12022(m, c7, 7, b+192)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == -1 {
		goto af
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	if da != 2 {
		goto ag
	}
	Fn4139(m, 4, 9287742, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	switch dY {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 256
	d2 = *(*int32)(unsafe.Add(a, _consts[49]))
	d3 = Fn12022(m, d2, 8, b - -64)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == -1 {
		goto ak
	}
al:
	ea = 25543708
	eb = *(*int32)(unsafe.Add(a, _consts[38]))
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(eb)+89)) = uint8(ec)
	ed = 25635912
	ee = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = ee
	a3 = *(*int32)(unsafe.Add(a, _consts[44]))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(a3)+16)) = uint8(q)
	f = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = cx
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = q
	*(*uint8)(unsafe.Add(a, uint32(f)+81)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = cx
	ef = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ef
	eg = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = eg
	G = f + 24
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	eh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	a4 = eh << 2
	if a4 != 0 {
		goto am
	}
an:
	ej = *(*int32)(unsafe.Add(a, _consts[38]))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+140))
	if ek != 0 {
		goto ao
	}
ap:
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if H <= W {
		goto u
	}
	bh = H & 3
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if 4 <= uint32(H) {
		goto aq
	}
	bn = W
ar:
	bo = bn << 2
	Z = bj + bo
	aa = bo + bi
	bp = bh
as:
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	eC = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = eC
	bq = 4
	br = bp - 1
	if br != 0 {
		Z = Z + bq
		aa = aa + bq
		bp = br
		goto as
	}
u:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bs
	eD = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eD
	bt = *(*int32)(unsafe.Add(a, _consts[38]))
	eE = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	if eE != 0 {
		goto at
	}
	v = bt
au:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+88)))
	*(*uint8)(unsafe.Add(a, uint32(v)+80)) = uint8(e6)
	cy = *(*int64)(unsafe.Add(a, _consts[30]))
	f3 = *(*int64)(unsafe.Add(a, uint32(v)+64))
	cz = f3 + 1
	if cz < cy {
		goto av
	}
	cA = cz
aw:
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = cA
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+89)) = uint8(e7)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 256
	e8 = *(*int32)(unsafe.Add(a, _consts[49]))
	e9 = Fn12022(m, e8, 8, b+32)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != -1 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[50]))
	bK = *(*int32)(unsafe.Add(a, _consts[51]))
	if bK == 0 {
		goto ax
	}
	bM = bK
ay:
	if uint32(bJ) <= 76 {
		goto az
	}
	bN = 0
aA:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[52]))))
	fc = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	fd = Fn27816(m, fb+24457136, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fd
	fe = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fe
	Fn4139(m, 4, 9241834, b+16)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
b:
	Fn4228(m)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, _consts[38]))
	bU = fm
	goto M
v:
	bP = *(*int32)(unsafe.Add(a, _consts[50]))
	bQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if bQ == 0 {
		goto aB
	}
	bS = bQ
aC:
	if uint32(bP) <= 76 {
		goto aD
	}
	bT = 0
aE:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[52]))))
	fh = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	fi = Fn27816(m, fg+24457136, fh)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	Fn4139(m, 4, bO, b)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto b
af:
	bO = 9241816
	goto v
ag:
	db = *(*int32)(unsafe.Add(a, _consts[56]))
	if db == 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, _consts[38]))
	fV = *(*int64)(unsafe.Add(a, uint32(dc)+72))
	if fV == 0 {
		goto b
	}
	dd = m.G0
	w = dd - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	ct = 1000000000
	de = Fn27713(m, 0, ct, w+8)
	a = m.M
	fW = *(*int64)(unsafe.Add(a, uint32(w)+8))
	fX = base.I64_div_u_s(fW, ct)
	m.G0 = w + 16
	df = *(*int32)(unsafe.Add(a, _consts[38]))
	fY = *(*int64)(unsafe.Add(a, uint32(df)+72))
	if fX < fY {
		goto b
	}
	dg = m.G0
	x = dg - 16
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	cu = 1000000000
	dh = Fn27713(m, 0, cu, x+8)
	a = m.M
	fZ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	f0 = base.I64_div_u_s(fZ, cu)
	m.G0 = x + 16
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(f0)
	di = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dj
	Fn4139(m, 2, 8953204, b+176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(dl)+72)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Q = dm
aF:
	if Q <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	Fn4139(m, 2, 8954938, b+160)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dp = Fn12047(m, do, 15)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		goto w
	}
	az = 20000
	dr = m.G0
	l = dr - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aA = 1000000
	aB = base.I32_div_u_s(az, aA)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aB)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = (az - aB*aA) * 1000
	aC = Fn27707(m, l)
	a = m.M
	if aC != 0 {
		goto aG
	}
aH:
	m.G0 = l + 16
	ds = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dt = Fn12047(m, ds, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		goto x
	}
	aD = 10000
	dv = m.G0
	n = dv - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	aE = 1000000
	aF = base.I32_div_u_s(aD, aE)
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aF)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = (aD - aF*aE) * 1000
	aG = Fn27707(m, n)
	a = m.M
	if aG != 0 {
		goto aI
	}
aJ:
	m.G0 = n + 16
	aH = -9
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	Fn4139(m, 2, 8954938, b+144)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dz = Fn12047(m, dy, 9)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto w
	}
	aI = 20000
	dB = m.G0
	o = dB - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	aJ = 1000000
	aK = base.I32_div_u_s(aI, aJ)
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aK)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = (aI - aK*aJ) * 1000
	aL = Fn27707(m, o)
	a = m.M
	if aL != 0 {
		goto aL
	}
aM:
	m.G0 = o + 16
	dC = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dD = Fn12047(m, dC, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		goto x
	}
	aM = 10000
	dF = m.G0
	p = dF - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aN = 1000000
	aO = base.I32_div_u_s(aM, aN)
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aO)
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = (aM - aO*aN) * 1000
	aP = Fn27707(m, p)
	a = m.M
	if aP != 0 {
		goto aN
	}
aO:
	m.G0 = p + 16
	aQ = aH + 1
	if aQ != 0 {
		aH = aQ
		goto aK
	}
g:
	dQ = m.G0
	y = dQ - 16
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	cw = 1000000000
	dR = Fn27713(m, 0, cw, y+8)
	a = m.M
	f1 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	f2 = base.I64_div_u_s(f1, cw)
	m.G0 = y + 16
	dS = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(dS)+72)) = f2
	dT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dT
	Fn4141(m, 1, 9289409, b+80)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	goto b
aQ:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	if dV == 2 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if 0 < aX {
		Q = aX
		goto aF
	}
	goto aP
y:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aT = *(*int32)(unsafe.Add(a, _consts[51]))
	if aT == 0 {
		goto aR
	}
	aV = aT
aS:
	if uint32(T) <= 76 {
		goto aT
	}
	aW = 0
aU:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[52]))))
	dN = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	dO = Fn27816(m, dM+24457136, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dL
	Fn4139(m, 2, aS, b+96)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto g
aV:
	if S == 0 {
		goto g
	}
	T = S
	aS = 8576994
	goto y
z:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG
	Fn4139(m, 2, aR, b+128)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -1
	dI = *(*int32)(unsafe.Add(a, _consts[49]))
	dJ = Fn12022(m, dI, 7, b+112)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != -1 {
		goto aQ
	}
	bO = 9241758
	goto v
w:
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	if S != 71 {
		goto aV
	}
	aR = 8461618
	goto z
aG:
	*(*int32)(unsafe.Add(a, _consts[50])) = aC
	goto aH
x:
	R = *(*int32)(unsafe.Add(a, _consts[50]))
	if R == 71 {
		aR = 8954967
		goto z
	}
	if R != 0 {
		T = R
		aS = 8577034
		goto y
	}
	goto g
aI:
	*(*int32)(unsafe.Add(a, _consts[50])) = aG
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, _consts[50])) = aL
	goto aM
aN:
	*(*int32)(unsafe.Add(a, _consts[50])) = aP
	goto aO
aR:
	aU = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = aU
	aV = aU
	goto aS
aT:
	aW = T
	goto aU
aj:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d1 + 1
	goto f
ai:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d0 + 1
	goto f
ah:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dZ + 1
	goto f
ak:
	aY = *(*int32)(unsafe.Add(a, _consts[50]))
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aZ == 0 {
		goto aW
	}
	a1 = aZ
aX:
	if uint32(aY) <= 76 {
		goto aY
	}
	a2 = 0
aZ:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[52]))))
	d6 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	d7 = Fn27816(m, d5+24457136, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	d8 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	Fn4139(m, 4, 9241879, b+48)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto al
aW:
	a0 = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = a0
	a1 = a0
	goto aX
aY:
	a2 = aY
	goto aZ
am:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryFill(m, ei, int32(0), a4)
	goto an
ao:
	a5 = *(*int32)(unsafe.Add(a, _consts[38]))
	el = *(*int32)(unsafe.Add(a, uint32(a5)+132))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+140))
	a7 = el - a6
	if a7 != 0 {
		goto a0
	}
a1:
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	U = *(*int32)(unsafe.Add(a, uint32(z)+140))
	*(*int32)(unsafe.Add(a, uint32(z)+132)) = U
	V = *(*int32)(unsafe.Add(a, uint32(z)+128))
	a8 = z + 144
	a9 = V - a8
	if a9 != 0 {
		goto a2
	}
a3:
	if uint32(V) < uint32(U) {
		goto a4
	}
	bf = z
	bg = F
a5:
	*(*int32)(unsafe.Add(a, uint32(bf)+124)) = bg
	goto ap
a0:
	base.MemoryFill(m, a6, int32(0), a7)
	goto a1
a2:
	base.MemoryFill(m, a8, int32(0), a9)
	goto a3
a4:
	d = V
	ba = F
a6:
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb&32 == 0 {
		goto A
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)+44))
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(int32(uint32(en-1)>>2)) < uint32(em) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bb & -33
A:
	eo = *(*int32)(unsafe.Add(a, uint32(A)+120))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = A + eo&ep
	eq = *(*int32)(unsafe.Add(a, uint32(bc)+144))
	*(*int32)(unsafe.Add(a, uint32(d-4))) = eq
	er = base.I32_div_s(d-(A+120), int32(8))
	*(*int32)(unsafe.Add(a, uint32(bc)+144)) = er
	bd = ba + 1
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = d + (es+28)&-8
	if uint32(be) < uint32(U) {
		d = be
		ba = bd
		goto a6
	}
	bf = A
	bg = bd
	goto a5
aq:
	I = 0
	bk = W
a7:
	J = I + bi
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	K = I + bj
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(et)+8)) = eu
	X = 4
	ev = *(*int32)(unsafe.Add(a, uint32(J+X)))
	ew = *(*int32)(unsafe.Add(a, uint32(K+X)))
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = ew
	bl = 8
	ex = *(*int32)(unsafe.Add(a, uint32(J+bl)))
	ey = *(*int32)(unsafe.Add(a, uint32(K+bl)))
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = ey
	bm = 12
	ez = *(*int32)(unsafe.Add(a, uint32(J+bm)))
	eA = *(*int32)(unsafe.Add(a, uint32(K+bm)))
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = eA
	Y = bk + X
	if H&2147483644 != Y {
		I = I + 16
		bk = Y
		goto a7
	}
	if bh == 0 {
		goto u
	}
	bn = Y
	goto ar
at:
	bu = *(*int32)(unsafe.Add(a, _consts[38]))
	h = bu + 24
	L = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bv == 0 {
		goto a8
	}
	bw = bv
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	eH = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = eH ^ bw
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eI = base.I32_rem_u_s(ab, bx)
	by = eG + eI<<2
	ac = *(*int32)(unsafe.Add(a, uint32(by)))
	if ac != 0 {
		goto ba
	}
bb:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bx != ae {
		goto bc
	}
h:
	eR = *(*int32)(unsafe.Add(a, _consts[38]))
	af = *(*int32)(unsafe.Add(a, uint32(eR)+96))
	if af == 0 {
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if bB == 0 {
		goto B
	}
	B = bB
	ag = af + 4
bd:
	eS = *(*int32)(unsafe.Add(a, _consts[38]))
	j = eS + 24
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bC == 0 {
		goto be
	}
	bD = bC
bf:
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	eV = *(*int32)(unsafe.Add(a, _consts[36]))
	ah = eV ^ bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eW = base.I32_rem_u_s(ah, bE)
	bF = eU + eW<<2
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ai != 0 {
		goto bg
	}
bh:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bE != ak {
		goto bi
	}
i:
	bI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bI != 0 {
		B = bI
		ag = ag + 4
		goto bd
	}
B:
	e5 = *(*int32)(unsafe.Add(a, _consts[38]))
	v = e5
	goto au
a8:
	eF = Fn11765(m, r)
	a = m.M
	bw = eF
	goto a9
ba:
	i = ac
bj:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if eJ != ab {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r != ad {
		goto bk
	}
bl:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if eM == 1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	goto h
j:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bA != 0 {
		i = bA
		goto bj
	}
	goto bb
bk:
	bz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bz != eK {
		goto j
	}
	eL = Fn27942(m, ad+16, r+16, bz)
	a = m.M
	if eL != 0 {
		goto j
	}
	goto bl
bm:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = L
	goto h
bc:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae + 1
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = eO + ae*20
	eP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eP + 1
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	*(*int32)(unsafe.Add(a, uint32(by))) = s
	goto h
be:
	eT = Fn11765(m, t)
	a = m.M
	bD = eT
	goto bf
bg:
	k = ai
bn:
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	if eX != ah {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t != aj {
		goto bo
	}
bp:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if e0 == 1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	goto i
k:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bH != 0 {
		k = bH
		goto bn
	}
	goto bh
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bG != eY {
		goto k
	}
	eZ = Fn27942(m, aj+16, t+16, bG)
	a = m.M
	if eZ != 0 {
		goto k
	}
	goto bp
bq:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = B
	goto i
bi:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = e2 + ak*20
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e3 + 1
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ai
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	*(*int32)(unsafe.Add(a, uint32(bF))) = u
	goto i
av:
	cA = cy
	goto aw
ax:
	bL = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = bL
	bM = bL
	goto ay
az:
	bN = bJ
	goto aA
aB:
	bR = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = bR
	bS = bR
	goto aC
aD:
	bT = bP
	goto aE
n:
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if fv != 0 {
		goto o
	}
	cc = 1
	cd = *(*int32)(unsafe.Add(a, _consts[43]))
	if cd == 0 {
		N = cc
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, _consts[3]))
	D = fw
	ce = cd * 24
br:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if fx == 0 {
		goto C
	}
	cf = D + 20
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	if ap == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ch <= 0 {
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = fy
	ci = ch
bs:
	cj = *(*int32)(unsafe.Add(a, uint32(aq)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if uint32(cg) < uint32(ck) {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if uint32(ck+fz) <= uint32(cg) {
		goto D
	}
	cm = 1
bt:
	if cm == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	Fn11307(m, 25531024, D)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
C:
	cn = 24
	co = ce - cn
	if co != 0 {
		D = D + cn
		ce = co
		goto br
	}
	N = cc
	goto d
N:
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if fo != 0 {
		goto O
	}
	goto n
Q:
	am = bX
bu:
	bY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Fn27978(m, am)
	a = m.M
	if bY != 0 {
		am = bY
		goto bu
	}
	goto R
e:
	b9 = 0
	goto U
q:
	b8 = b5 - 1
	if b8 != 0 {
		ao = ao + 4
		b5 = b8
		goto T
	}
	goto e
l:
	cm = 0
	goto bt
D:
	cl = ci - 1
	if cl != 0 {
		aq = aq + 4
		ci = cl
		goto bs
	}
	goto l
V:
	fE = *(*int32)(unsafe.Add(a, _consts[57]))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+292))
	fG = Fn9854(m, fF)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto W
X:
	fI = *(*int32)(unsafe.Add(a, _consts[57]))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+296))
	fK = Fn9854(m, fJ)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto Y
Z:
	fM = *(*int32)(unsafe.Add(a, _consts[57]))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+300))
	fO = Fn9854(m, fN)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bU, b, L, bV, Y, Z, bW, bX, f, bY, bZ, j, b0, d, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, aA, b9, ca, cb, cc, cd, ce, aB, cf, cg int32
	var ch, ci, cj, ck, cl, cm, aC, aD, aE, cn, co, aF, cp, aG, cq, cr int32
	var B, cs, ct, aH, N, t, cu, aI, cv, aa, ab, aJ, aK, aL, O, aM int32
	var P, aN, cw, C, cx, cy, cz, cA, aO, cB, Q, cC, cD, aP, D, aQ int32
	var cE, cF, ac, ad, aR, cG, cH, cI, aS, cJ, cK, aT, cL, cM, cN, cO int32
	var u, cP, cQ, E, cR, ae, cS, af, ag, ah, ai, cT, R, aU, aV, aW int32
	var aX, v, F, cU, aY, cV, w, cW, cX, g, aZ, cY, cZ, a0, c0, aj int32
	var c1, c2, c3, a1, c4, e, a2, a3, c5, c6, c7, ak, c8, c9, a4, da int32
	var al, db, dc, dd, a5, de, df, dg, dh, di, a6, a7, dj, dk, a8, dl int32
	var dm, dn, do, dp, dq, dr, ds, a9, ba, bb, dt, du, bc, dv, bd, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, l, dJ, be, dK int32
	var dL, dM, k, n, am, bf, h, dN, dO, bg, dP, dQ, dR, x, bh, bi int32
	var an, y, ao, G, bj, ap, bk, bl, S, T, bm, bn, dS, bo, U, dT int32
	var bp, bq, br, aq, ar, bs, bt, dU, dV, dW, dX, o, p, z, as, at int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, bu, d6, d7, d8, d9, ea, eb, ec int32
	var bv, ed, ee, q, r, s, V, A, W, ef, bw, bx, au, eg, eh, by int32
	var ei, ej, H, ek, el, bz, em, av, en, eo, ep, eq, er, bA, bB, es int32
	var X, et, eu, bC, I, bD, ev, ew, aw, ax, bE, ex, ey, ez, bF, bG int32
	var bH, bI, eA, eB, J, eC, bJ, i, eD, eE, bK, eF, eG, eH, eI, eJ int32
	var eK, K, eL, eM, bL, eN, eO, eP, eQ, ay, eR, eS, eT, eU, eV, az int32
	var bM, eW, bN, bO, eX, eY, eZ, e0, e1, e2, e3, e4, bP, bQ, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, bR, bS, fe, c int32
	var ff, fg, bT, fh, fi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b4, cc, cl, cz, cC, cL, dh, dr, dA, dH, dK, dP, dW, d2, d9, en
	_, _, _, _, _, _, _, _ = et, eC, eG, eP, eT, eY, e4, e6
	bU = m.G0
	b = bU - 352
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L != 0 {
		goto B
	}
	Y = 0
C:
	Z = 0
	bW = base.B2i32(Y == Z)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Z
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	j = m.T0[bZ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = 2
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b1 != 0 {
		c = d
		goto b
	}
	if j == 0 {
		goto D
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch b6 - 6 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	case 3:
		goto G
	}
H:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	dh = Fn10001(m, dg, 0, 9230093, b+16)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 352
	return c
B:
	bV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Y = bV
	goto C
a:
	return 0
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int32)(unsafe.Add(a, _consts[58]))
	b4 = Fn10001(m, b3, 0, 8781514, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = d
	goto b
o:
	if V == 0 {
		goto c
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bw = base.B2i32(ef == 47)
	bx = V - bw
	if uint32(bx) < 5 {
		goto c
	}
	au = bw + s
	eg = *(*int32)(unsafe.Add(a, uint32(au)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(au+4))))
	if eg^1634234414|(eh^114) != 0 {
		goto c
	}
	if bx == 5 {
		goto p
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(au)+5)))
	if by == 92 {
		goto p
	}
	if by != 47 {
		goto c
	}
p:
	if r != 0 {
		goto I
	}
J:
	if q != 0 {
		goto K
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if H == 0 {
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if ek&64 != 0 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	bz = el - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto g
	}
	Fn9438(m, H)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
g:
	av = 0
	if W == av {
		c = av
		goto b
	}
	en = Fn9230(m, A, 3)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	c = av
	goto b
q:
	Fn9438(m, k)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	c = bv
	goto b
h:
	dY = Fn8907(m, z)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != 0 {
		goto M
	}
	bu = Fn9264(m, z, 8990680, 16, b+328, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if bu != 0 {
		q = o
		r = p
		s = as
		V = at
		A = bu
		W = 1
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	d8 = *(*int32)(unsafe.Add(a, _consts[58]))
	d9 = Fn10001(m, d8, 0, 9281072, b+48)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if p != 0 {
		goto N
	}
O:
	if o == 0 {
		c = d
		goto b
	}
	Fn9438(m, o)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	c = d
	goto b
r:
	if L != 0 {
		goto P
	}
	bf = 0
Q:
	h = Fn8905(m, bf, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if h == 0 {
		goto R
	}
	x = Fn27955(m, h)
	a = m.M
	if uint32(am) < uint32(x) {
		goto i
	}
	if x == 0 {
		goto S
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bh == 0 {
		goto T
	}
	bi = 1
	an = n + bi
	y = h
	ao = x - bi
	G = bh
U:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if G != bj {
		S = y
		T = G
		goto j
	}
	if bj == 0 {
		S = y
		T = G
		goto j
	}
	if ao == 0 {
		S = y
		T = G
		goto j
	}
	ap = 1
	bk = y + ap
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bl != 0 {
		an = an + ap
		y = bk
		ao = ao - ap
		G = bl
		goto U
	}
	S = bk
	T = 0
j:
	bm = S
	bn = T
V:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bo = bn - dS
W:
	if bo != 0 {
		goto i
	}
	U = n + x
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(h+x-1))))
	bp = 47
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U-base.B2i32(dT == bp)))))
	if bq != 0 {
		goto X
	}
	br = 0
Y:
	if br != 0 {
		goto i
	}
	aq = am - x
	if aq == 0 {
		goto Z
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(bs != 92)&base.B2i32(bs != 47) != 0 {
		o = h
		p = k
		z = n
		as = U
		at = aq
		goto h
	}
	bt = 1
	o = h
	p = k
	z = n
	as = U + bt
	at = aq - bt
	goto h
aa:
	dM = Fn27955(m, l)
	a = m.M
	k = l
	n = l
	am = dM
	goto r
k:
	dJ = *(*int32)(unsafe.Add(a, _consts[58]))
	be = 0
	dK = Fn10001(m, dJ, be, 8738143, be)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	c = d
	goto b
d:
	if l != 0 {
		goto aa
	}
	goto k
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int32)(unsafe.Add(a, _consts[58]))
	dH = Fn10001(m, dG, 0, 9236426, b+32)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = d
	goto b
ac:
	dC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dD = Fn8905(m, dC+16, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	l = dD
	goto d
ad:
	dy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[58]))
	dA = Fn10001(m, dz, 0, 9236426, b+144)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	c = d
	goto b
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = a6 + 16
	if bW == 0 {
		goto ae
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if a8 == 0 {
		goto ab
	}
	m.T0[a8].(func(*base.Module, int32, int32))(m, l0, b+184)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	if dm != 0 {
		c = d
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if dn != 6 {
		goto af
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = Fn9495(m, a9+16, ba)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if du == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dv = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dv - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9438(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
s:
	o = 0
	p = bb
	z = a7
	as = bb
	at = ba
	goto h
F:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if N != t {
		goto ag
	}
	C = aH
ah:
	if Y == Z {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cB == 2 {
		goto aj
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	u = C - cO
	cP = *(*int32)(unsafe.Add(a, uint32(u)+20))
	switch cP {
	case 0, 2:
		goto ac
	case 1:
		goto ak
	default:
		goto k
	}
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[60]))
	b8 = *(*int32)(unsafe.Add(a, _consts[61]))
	aA = Fn11504(m, j, 8701267, b7, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aA == 0 {
		goto al
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if aB == 0 {
		goto ad
	}
	m.T0[aB].(func(*base.Module, int32, int32))(m, l0, b+184)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	if cg != 0 {
		c = d
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if ch != 6 {
		goto am
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = Fn9495(m, aC+16, aD)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if co == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cp = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cp - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9438(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
t:
	B = Fn9460(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+24)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 6732144106328585051
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = B
	q = 0
	r = aE
	s = aE
	V = aD
	A = aA
	W = 0
	goto o
al:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int32)(unsafe.Add(a, _consts[62]))
	cc = Fn10001(m, cb, 0, 8834334, b+128)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c = d
	goto b
am:
	Fn11796(m, b+184)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, _consts[58]))
	cl = Fn10001(m, ck, 0, 9236426, b+160)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = d
	goto b
ag:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if cu&1 != 0 {
		goto an
	}
	aL = N
ao:
	O = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = base.B2i32(O == t)
	if O == t {
		P = aM
		goto l
	}
	if O != 0 {
		aL = O
		goto ao
	}
	P = aM
l:
	aN = P
ap:
	if aN == 0 {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	C = cw
	goto ah
an:
	aI = *(*int32)(unsafe.Add(a, uint32(N)+272))
	if aI == 0 {
		goto aq
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)+288))
	aa = cv
	ab = aI - 1
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	aK = base.B2i32(aJ == t)
	if aJ == t {
		P = aK
		goto l
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab - 1
		goto ar
	}
	P = aK
	goto l
aq:
	aN = 0
	goto ap
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int32)(unsafe.Add(a, _consts[62]))
	cz = Fn10001(m, cy, 0, 8931155, b+176)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	c = d
	goto b
e:
	if e == 0 {
		goto k
	}
	a2 = e + 16
	a3 = 0
	c5 = Fn9261(m, a2, a3, b+184, a3)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7&61440 != 16384 {
		goto u
	}
	ak = 0
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if c8&64 != 0 {
		c = ak
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		c = ak
		goto b
	}
	Fn9438(m, e)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	c = ak
	goto b
aj:
	Q = 0
	cC = Fn11432(m, C, aO, Q, 8822934, 11, b+184, Q, Q, Q)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if aP == 10 {
		goto as
	}
	aS = aP
at:
	if aS&255 == 6 {
		goto au
	}
	cK = *(*int32)(unsafe.Add(a, _consts[58]))
	aT = 0
	cL = Fn10001(m, cK, aT, 8757116, aT)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	c = d
	goto b
as:
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ - 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aR
	cG = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	if aR&65280 == 0 {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH + 1
v:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	aS = cI
	goto at
av:
	ff = *(*int64)(unsafe.Add(a, uint32(D)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	Fn9481(m, D)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto v
au:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	e = cJ
	goto e
ak:
	cQ = m.G0
	E = cQ - 16
	m.G0 = E
	cR = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if cR != 1 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if ae == 0 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cS != 23125776 {
		goto m
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = af
	ag = E + 12
	ah = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ah == af {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if ai == 0 {
		goto w
	}
	if ag == 0 {
		aW = ai
		goto aw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	aU = cT
	aV = ai
ax:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU
	aW = aV
aw:
	aX = aW
ay:
	v = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if v == 0 {
		g = af
		goto f
	}
	F = Fn9485(m, v&-8+24)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	aY = F + 16
	if v != 0 {
		goto az
	}
aA:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(v+aY))) = uint8(cV)
	g = F
f:
	aZ = 16
	m.G0 = E + aZ
	cY = 47
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = u - -64
	c0 = Fn27955(m, a0)
	a = m.M
	aj = Fn11779(m, g+aZ, cZ, b+184, 1, a0, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if c2&64 != 0 {
		e = aj
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		e = aj
		goto e
	}
	Fn9438(m, g)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	e = aj
	goto e
m:
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if w == 0 {
		goto aB
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cW&64 != 0 {
		g = w
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cX + 1
	g = w
	goto f
w:
	R = 0
	if ag == R {
		aX = R
		goto ay
	}
	aU = R
	aV = R
	goto ax
az:
	base.MemoryCopy(m, aY, aX, v)
	goto aA
aB:
	g = 0
	goto f
u:
	al = Fn8905(m, a2, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dc&64 != 0 {
		l = al
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = dd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		l = al
		goto d
	}
	Fn9438(m, e)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	l = al
	goto d
ae:
	dj = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	k = 0
	n = a7
	am = dj
	goto r
af:
	Fn11796(m, b+184)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int32)(unsafe.Add(a, _consts[58]))
	dr = Fn10001(m, dq, 0, 9236426, b+96)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	c = d
	goto b
P:
	bf = L + 16
	goto Q
R:
	dO = *(*int32)(unsafe.Add(a, _consts[58]))
	bg = 0
	dP = Fn10001(m, dO, bg, 8738143, bg)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	Fn9438(m, k)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	c = d
	goto b
i:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	dV = *(*int32)(unsafe.Add(a, _consts[58]))
	dW = Fn10001(m, dV, 0, 9273807, b+112)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if k != 0 {
		bv = d
		goto q
	}
	c = d
	goto b
S:
	bo = 0
	goto W
T:
	bm = h
	bn = 0
	goto V
X:
	br = base.B2i32(bq != bp)
	goto Y
Z:
	ar = 0
	if k == ar {
		c = ar
		goto b
	}
	bv = ar
	goto q
M:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	d1 = *(*int32)(unsafe.Add(a, _consts[58]))
	d2 = Fn10001(m, d1, 0, 8759764, b+80)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if p != 0 {
		goto aC
	}
aD:
	if o == 0 {
		c = d
		goto b
	}
	Fn9438(m, o)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	c = d
	goto b
aC:
	Fn9438(m, p)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aD
N:
	Fn9438(m, p)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto O
c:
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if er != 8 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if es != 2 {
		goto x
	}
	X = 0
	et = Fn11432(m, bA, bB, X, 8821221, 8, b+336, X, X, X)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if bC == 10 {
		goto aE
	}
	bF = bC
aF:
	if bF&255 != 4 {
		goto aG
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if 0 <= bG {
		bJ = bG
		goto y
	}
	bH = 8476487
aH:
	bI = Fn9494(m, bH)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bI
	bK = bI
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	eF = *(*int32)(unsafe.Add(a, _consts[62]))
	eG = Fn10001(m, eF, 0, 8575304, b - -64)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn9438(m, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if r != 0 {
		goto aJ
	}
aK:
	K = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if K == 0 {
		goto n
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if eL&64 != 0 {
		goto n
	}
	eM = *(*int32)(unsafe.Add(a, uint32(K)))
	bL = eM - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto n
	}
	Fn9438(m, K)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
n:
	if q != 0 {
		goto aL
	}
aM:
	if W == 0 {
		c = d
		goto b
	}
	eP = Fn9230(m, A, 3)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	c = d
	goto b
I:
	Fn9438(m, r)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto J
K:
	Fn9438(m, q)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto L
aN:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if eR == 2 {
		goto aO
	}
	az = ay
aP:
	*(*int32)(unsafe.Add(a, uint32(az)+72)) = 1
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = bM
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(eW)+104))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bM
	bO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(bO)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+52)) = bN
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eY = Fn9253(m, A, eX, -1, b+336)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = Fn9242(m, A, b+184)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 != -1 {
		goto aQ
	}
	e4 = 25492672
	bP = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = bP & 511
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = e5 & (bP ^ -1)
aR:
	if W != 0 {
		goto aS
	}
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e9 = Fn27955(m, s)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn9576(m, e8, s, e9, fa)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if r != 0 {
		goto aU
	}
aV:
	if q != 0 {
		goto aW
	}
z:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	Fn4816(m, i)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	c = 0
	goto b
y:
	i = Fn4886(m, eq, s, V, 8993324, 0, b+332, bJ)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if i != 0 {
		goto aN
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bK = eE
	goto aI
x:
	eB = m.G0
	J = eB - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	bT = 1000000000
	eC = Fn27713(m, 0, bT, J+8)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(J)+8))
	fi = base.I64_div_u_s(fh, bT)
	m.G0 = J + 16
	bJ = base.I32_wrap_i64(fi)
	goto y
aE:
	I = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if bD == 1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bD - 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bE
	ex = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ax
	if bE&65280 == 0 {
		goto A
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey + 1
A:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	bF = ez
	goto aF
aX:
	fg = *(*int64)(unsafe.Add(a, uint32(I)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fg
	Fn9481(m, I)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto A
aG:
	bH = 8459415
	goto aH
aJ:
	Fn9438(m, r)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aK
aL:
	Fn9438(m, q)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aM
aO:
	eS = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	eT = Fn9230(m, eS, 3)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = eV
	goto aP
aQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(e2)+16)) = e3 & 511
	goto aR
aS:
	e6 = Fn9230(m, A, 3)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto aT
aU:
	Fn9438(m, r)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto aV
aW:
	Fn9438(m, q)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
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
	*(*int32)(unsafe.Add(a, _consts[50])) = a0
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
	a6 = Fn27732(m, s, an+12, 25709156, 25709160, 1)
	a = m.M
	if a6 == -1 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[64]))
	ao = Fn27725(m, a6, b5, 67117060)
	a = m.M
	if ao == -1 {
		ap = 0
		goto m
	}
	a7 = Fn12040(m, ao)
	a = m.M
	if a7 != 0 {
		ap = a7
		goto m
	}
	b6 = Fn12021(m, ao)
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
	Fn27978(m, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Fn27978(m, cB)
	a = m.M
	Fn27978(m, i)
	a = m.M
	cC = Fn12021(m, cz)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = 44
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
	b7 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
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
	bB = Fn9042(m, F, X-2, j, e, f, k)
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
	cl = *(*int32)(unsafe.Add(a, uint32(bo<<3)+uint32(_consts[65])))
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
	cG = Fn12065(m, b+144, b)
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
	cU = Fn9043(m, l0, l4, l5, b)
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
	cQ = Fn12064(m, S, b)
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
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, aw, c, ax, v, j, g, ay, k, az, i, h, b, aA, aB, w int32
	var C, D, E, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, p, br, bs, bt, bu, bv, F, bw, bx, l int32
	var by, q, bz, bA, f, bB, G, H, e, x, d, bC, bD, bE, bF, bG int32
	var I, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, y, J, bR, bS, bT int32
	var bU, bV, bW, K, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, L, N, ck, O, cl int32
	var r, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, P int32
	var Q, cA, R, cB, s, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var S, cN, cO, cP, cQ, cR, cS, cT, cU, T, U, cV, cW, V, W, z int32
	var cX, X, Y, cY, cZ, c0, c1, c2, Z, t, aa, c3, ab, c4, ac, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, ad, dj, dk int32
	var dl, dm, dn, n, ae, do, dp, dq, dr, ds, dt, du, af, dv, dw, dx int32
	var dy, dz, dA, dB, ag, dC, dD, dE, dF, dG, dH, dI, ah, dJ, dK, dL int32
	var dM, dN, dO, ai, dP, aj, ak, A, dQ, al, dR, dS, dT, dU, am, u int32
	var an, dV, ao, dW, ap, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, aq, eb, ec, ed, ee, ef, o, ar, eg, eh, ei, ej, ek int32
	var as, el, em, en, eo, ep, at, eq, er, es, et, eu, au, ev, ew, ex int32
	var ey, av, ez int32
	var eA, eB, eC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aC, aE, aG, aK, aO, aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bb, be, bg, bn, br, bu, bC, bH, bR, bZ, b5, ca, cd, cf, ci, cm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = co, cq, cs, cv, cy, cC, cE, cG, cI, cL, cO, cT, c0, c5, c9, db
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dd, df, dh, dl, ds, dx, dz, dE, dG, dL, dN, dS, dX, d1, d3, d5
	_, _, _, _, _, _, _, _, _, _ = d7, d9, ed, ei, el, en, eq, es, ev, ex
	B = 0
	aw = m.G0
	c = aw - 256
	m.G0 = c
	if l1&12 != 0 {
		goto p
	}
	j = l3
	g = B
q:
	ay = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int32)(unsafe.Add(a, uint32(l0+ay<<2+132)))
	if k != 0 {
		goto r
	}
	i = B
s:
	h = j & (l1 << 28 >> 31)
	b = *(*int32)(unsafe.Add(a, _consts[67]))
	aA = Fn27903(m, 10, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto t
	}
	aG = Fn27911(m, 8675450, 6, 1, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aI
	aK = Fn27900(m, b, 8950416, c+224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aM
	aO = Fn27900(m, b, 8950103, c+208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if h != 0 {
		goto u
	}
v:
	if i&1 != 0 {
		goto w
	}
x:
	if i&128 == 0 {
		goto l
	}
	aV = Fn27911(m, 8777688, 11, 1, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if i&256 != 0 {
		goto y
	}
z:
	if i&512 == 0 {
		goto l
	}
	aZ = Fn27911(m, 8401062, 11, 1, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
l:
	if i&16 != 0 {
		goto A
	}
B:
	if i&8 != 0 {
		goto C
	}
D:
	if i&2048 != 0 {
		goto E
	}
F:
	if i&1024 != 0 {
		goto G
	}
H:
	a9 = Fn27911(m, 9344909, 2, 1, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l2 != 0 {
		goto I
	}
J:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = eA
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bd + 16
	be = Fn27900(m, b, 9302657, c+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if k != 0 {
		goto K
	}
L:
	if h == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if bp == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bq == 0 {
		goto f
	}
	p = 0
M:
	br = Fn27911(m, 9295311, 7, 1, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn9365(m, l0, j, p, 8, p, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn27903(m, 10, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	F = p + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(F) < uint32(bw) {
		p = F
		goto M
	}
f:
	if g != 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aj != 0 {
		goto O
	}
P:
	if l1&16 == 0 {
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if dR == 0 {
		goto g
	}
	dS = Fn27911(m, 9337482, 13, 1, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if dU == 0 {
		goto g
	}
	am = 0
	u = am
	an = am
Q:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ao = dV + u
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = 4
	eC = *(*int64)(unsafe.Add(a, uint32(ao+ap)))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = int32(uint32(dW)>>(uint(ap)%32)) - 3
	dX = Fn27900(m, b, 9290491, c - -64)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+u)))
	switch d0 & 7 {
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
	default:
	}
c:
	aq = an + 1
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(aq) < uint32(eb) {
		u = u + 12
		an = aq
		goto Q
	}
g:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ec == 0 {
		goto d
	}
	ed = Fn27911(m, 9337496, 17, 1, b)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ef == 0 {
		goto d
	}
	o = 12
	ar = 0
W:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+o-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eh
	ei = Fn27900(m, b, 8430047, c+48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	as = *(*int32)(unsafe.Add(a, uint32(ek+o-8)))
	if as != 0 {
		goto X
	}
	en = Fn27911(m, 9225770, 3, 1, b)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
Y:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	at = *(*int32)(unsafe.Add(a, uint32(ep+o-4)))
	if at != 0 {
		goto Z
	}
	es = Fn27911(m, 9225770, 3, 1, b)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
aa:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	au = *(*int32)(unsafe.Add(a, uint32(eu+o)))
	if au != 0 {
		goto ab
	}
	ex = Fn27911(m, 9343162, 4, 1, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
m:
	av = ar + 1
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(av) < uint32(ez) {
		o = o + 16
		ar = av
		goto W
	}
d:
	m.G0 = c + 256
	return
p:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 0 {
		goto ac
	}
	v = 0
ad:
	j = v
	g = v
	goto q
ac:
	v = l3
	goto ad
r:
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = az
	goto s
a:
	return
t:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto n
	}
	E = 16
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = w + E
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = D + E
	aC = Fn27900(m, b, 8561776, c+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
n:
	aE = Fn27904(m, w+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aQ
	aR = Fn27900(m, b, 8950089, c+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto v
w:
	aT = Fn27911(m, 8968668, 9, 1, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto x
y:
	aX = Fn27911(m, 8401149, 9, 1, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto z
A:
	a1 = Fn27911(m, 8835923, 13, 1, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto B
C:
	a3 = Fn27911(m, 8522734, 10, 1, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto D
E:
	a5 = Fn27911(m, 8471159, 15, 1, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto F
G:
	a7 = Fn27911(m, 8711658, 16, 1, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l2
	bb = Fn27900(m, b, 9343703, c+176)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto J
K:
	bg = Fn27911(m, 9291633, 14, 1, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	Fn9366(m, bi, bj, int32(uint32(bk&2)>>1), l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn9367(m, k+76)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn27903(m, 10, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto L
N:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if bx != 0 {
		goto ae
	}
af:
	if l1&16 == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cZ == 0 {
		goto h
	}
	c0 = Fn27911(m, 9337482, 13, 1, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if c2 == 0 {
		goto h
	}
	Z = 0
	t = Z
	aa = Z
ag:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ab = c3 + t
	c4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 4
	eB = *(*int64)(unsafe.Add(a, uint32(ab+ac)))
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = int32(uint32(c4)>>(uint(ac)%32)) - 3
	c5 = Fn27900(m, b, 9290491, c+144)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+t)))
	switch c8 & 7 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	default:
	}
e:
	ad = aa + 1
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(ad) < uint32(dj) {
		t = t + 12
		aa = ad
		goto ag
	}
h:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dk == 0 {
		goto d
	}
	dl = Fn27911(m, 9337496, 17, 1, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dn == 0 {
		goto d
	}
	n = 12
	ae = 0
am:
	do = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+n-12)))
	dr = *(*int32)(unsafe.Add(a, uint32(do+dq<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dr
	ds = Fn27900(m, b, 8430312, c+128)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = *(*int32)(unsafe.Add(a, uint32(du+n-8)))
	if af != 0 {
		goto an
	}
	dz = Fn27911(m, 9225770, 3, 1, b)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
ao:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(dB+n-4)))
	if ag != 0 {
		goto ap
	}
	dG = Fn27911(m, 9225770, 3, 1, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
aq:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(dI+n)))
	if ah != 0 {
		goto ar
	}
	dN = Fn27911(m, 9343162, 4, 1, b)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
as:
	ai = ae + 1
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(ai) < uint32(dP) {
		n = n + 16
		ae = ai
		goto am
	}
	goto d
ae:
	l = 0
at:
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = by + l*56
	if l1&1 != 0 {
		goto au
	}
av:
	bA = m.G0
	f = bA - 112
	m.G0 = f
	Fn9371(m, g, l, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if G == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+l<<2)))
	if H == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	x = l * 56
	d = H
aw:
	bC = Fn27911(m, 9298431, 5, 1, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn9365(m, l0, h, bE, 0, bF, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I < 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = I
	bZ = Fn27900(m, e, 9258630, f+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn9365(m, l0, h, b2, 0, b3, l1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn27911(m, 9272113, 2, 1, e)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if b7 == 1 {
		goto ay
	}
	S = d + 8
	cN = *(*int32)(unsafe.Add(a, _consts[67]))
	cO = Fn27911(m, 9107954, 5, 1, cN)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn9366(m, cQ, cR, 1, l1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
b:
	cT = Fn27911(m, 9344909, 2, 1, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 0 {
		d = T
		goto aw
	}
i:
	m.G0 = f + 112
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if U == 0 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = 28
	W = cV + cW*V
	z = W
az:
	Fn9369(m, l0, q, z, l1, j)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	X = z + 28
	if uint32(X) < uint32(W+U*V) {
		z = X
		goto az
	}
o:
	Y = l + 1
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Y) < uint32(cY) {
		l = Y
		goto at
	}
	goto af
au:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 <= bz {
		goto o
	}
	goto av
ax:
	bH = Fn27911(m, 9258616, 7, 1, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+x)+20))
	if bK == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn9365(m, l0, h, bM, 0, bN, l1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+x)+20))
	if uint32(bQ) < 2 {
		goto b
	}
	y = 4
	J = 1
aA:
	bR = Fn27911(m, 9298037, 2, 1, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+y)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn9365(m, l0, h, bU, 0, bV, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	K = J + 1
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+x)+20))
	if uint32(K) < uint32(bY) {
		y = y + 4
		J = K
		goto aA
	}
	goto b
ay:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if b8 == 1 {
		goto aB
	}
aC:
	ca = Fn27911(m, 9114456, 6, 1, e)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cc != 0 {
		goto aD
	}
aE:
	cf = Fn27903(m, 91, e)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ch == 1 {
		goto aF
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 <= L {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = cu
	cv = Fn27900(m, e, 9297718, f+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
j:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if cx == 1 {
		goto aH
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 0 <= P {
		goto aI
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cK
	cL = Fn27900(m, e, 9006004, f+32)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
aB:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if b9 != 0 {
		goto b
	}
	goto aC
aD:
	cd = Fn27903(m, 126, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto aE
aF:
	ci = Fn27911(m, 9297725, 6, 1, e)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto j
aG:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if N < ck {
		goto aJ
	}
	O = 0
aK:
	Fn9365(m, l0, h, L, O, N, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < r {
		goto aL
	}
	if r < 0 {
		goto aM
	}
aN:
	cs = Fn27911(m, 9297727, 4, 1, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto j
aJ:
	O = 8
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = r
	cm = Fn27900(m, e, 8961624, f+48)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn27911(m, 9297727, 4, 1, e)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0 - r
	cq = Fn27900(m, e, 8961558, f - -64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aN
aH:
	cy = Fn27911(m, 9006106, 3, 1, e)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
aI:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q < cA {
		goto aO
	}
	R = 0
aP:
	Fn9365(m, l0, h, P, R, Q, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < s {
		goto aQ
	}
	if s < 0 {
		goto aR
	}
aS:
	cI = Fn27903(m, 93, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
aO:
	R = 8
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	cC = Fn27900(m, e, 8961624, f)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn27903(m, 93, e)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0 - s
	cG = Fn27900(m, e, 8961558, f+16)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aS
al:
	dh = Fn27911(m, 9343425, 6, 1, b)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto e
ak:
	df = Fn27911(m, 9344120, 7, 1, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto e
aj:
	dd = Fn27911(m, 9344334, 10, 1, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto e
ai:
	db = Fn27911(m, 9343811, 7, 1, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto e
ah:
	c9 = Fn27911(m, 9343800, 10, 1, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto e
an:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+af<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dw
	dx = Fn27900(m, b, 8430305, c+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ao
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+ag<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dD
	dE = Fn27900(m, b, 8430305, c+96)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aq
ar:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+ah<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dK
	dL = Fn27900(m, b, 9302617, c+80)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto as
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	A = ak
aT:
	Fn9369(m, l0, 0, A, l1, j)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	al = A + 28
	if uint32(al) < uint32(ak+aj*28) {
		A = al
		goto aT
	}
	goto P
V:
	d9 = Fn27911(m, 9343425, 6, 1, b)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto c
U:
	d7 = Fn27911(m, 9344120, 7, 1, b)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto c
T:
	d5 = Fn27911(m, 9344334, 10, 1, b)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto c
S:
	d3 = Fn27911(m, 9343811, 7, 1, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto c
R:
	d1 = Fn27911(m, 9343800, 10, 1, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as
	el = Fn27900(m, b, 8430040, c+32)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	eq = Fn27900(m, b, 8430040, c+16)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	ev = Fn27900(m, b, 9302609, c)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn12982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cy, g, cz, aa, r, b, k, aT, aU, J, cA, cB, cC, cD, ab, K int32
	var ac, aV, cE, aW, aX, cF, aY, aZ, a0, L, s, a1, cG, a2, ad, cH int32
	var cI, a3, a4, cJ, cK, a5, a6, cL, cM, a7, a8, cN, a9, cO, h, ba int32
	var bb, cP, cQ, ae, bc, cR, bd, be, n, cS, af, A, cT, cU, cV, cW int32
	var cX, cY, cZ, e, f, N, ag, c0, ah, bf, c1, ai, bg, bh, c2, c3 int32
	var bi, aj, bj, ak, c4, c5, bk, B, c6, bl, al, am, C, O, an, c7 int32
	var ao, c8, bm, c9, da, bn, bo, db, P, dc, o, D, ap, aq, bp, ar int32
	var dd, de, bq, Q, df, dg, dh, di, dj, dk, dl, as, E, br, at, t int32
	var dm, bs, dn, do, dp, au, bt, av, u, dq, bu, dr, ds, dt, c, F int32
	var du, bv, bw, aw, v, dv, dw, ax, R, ay, bx, dx, by, bz, dy, bA int32
	var bB, bC, S, w, bD, dz, bE, az, dA, dB, bF, bG, dC, dD, bH, bI int32
	var dE, dF, bJ, bK, dG, bL, bM, dH, dI, dJ, dK, aA, p, bN, aB, dL int32
	var bO, bP, T, dM, dN, bQ, dO, dP, bR, q, G, aC, bS, dQ, bT, bU int32
	var dR, bV, bW, dS, U, dT, bX, dU, bY, bZ, dV, b0, H, b1, dW, b2 int32
	var aD, dX, dY, aE, dZ, d0, aF, b3, V, d1, i, j, b4, aG, b5, W int32
	var x, b6, aH, y, X, aI, Y, b7, d2, aJ, I, d3, aK, b8, d4, b9 int32
	var d5, aL, d6, ca, cb, d7, d8, d9, ea, cc, eb, ec, ed, cd, ce, ee int32
	var ef, aM, aN, cf, eg, eh, cg, ei, ch, ej, Z, ek, ci, el, em, en int32
	var eo, cj, ck, l, ep, eq, cl, aO, cm, er, cn, co, es, aP, aQ, z int32
	var cp, et, cq, aR, eu, ev, cr, cs, ew, ex, ct, cu, ey, ez, cv, cw int32
	var eA, cx, aS, d int32
	_ = c0
	cy = m.G0
	g = cy - 16
	m.G0 = g
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 != 0 {
		goto w
	}
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < aa {
		goto y
	}
	b5 = aa
z:
	W = 0
	if l4 == W {
		d = W
		goto c
	}
	if b5 == 0 {
		d = W
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if x <= 0 {
		d = W
		goto c
	}
	b6 = 0
	aH = b6 - x
	y = x
	X = b6
	aI = x << 2
A:
	Y = y - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b7 <= 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d2+Y<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aK = d3
	b8 = b7
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if I != d5 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	if aL != d6 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aL == 0 {
		goto C
	}
	d7 = Fn12622(m, 8389264)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = Fn12636(m, d7, aL)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cc = Fn12636(m, d9, 8389010)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if I == 0 {
		ce = cc
		goto k
	}
	ec = Fn12636(m, cc, I)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	aM = ec
D:
	aN = aM
	cf = aM
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Fn12939(m, g+12, l0, ca)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cg = Fn12636(m, eh, 8649993)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cg
	ch = Fn12636(m, cg, 9343065)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ch
	Z = 0
	Fn12930(m, l0, 1, 3086, ca, Z, ch, cf, Z, Z, Z)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ci != 0 {
		goto F
	}
G:
	if aN != 0 {
		goto H
	}
I:
	cj = -1
	ck = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ck == 0 {
		d = cj
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if l < y {
		d = cj
		goto c
	}
	if l == 1 {
		goto J
	}
	if l != y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Y
g:
	aS = 1
	if aS < y {
		aH = aH + aS
		y = Y
		X = X + aS
		aI = aI - 4
		goto A
	}
	d = 0
c:
	m.G0 = g + 16
	return d
w:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	goto x
y:
	r = aa
	b = 0
	k = base.B2i32(cz != 0)
L:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	aU = b << 2
	J = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	switch cA - 2000 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		i = b
		j = k
	}
d:
	b4 = i + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b4 < aG {
		r = aG
		b = b4
		k = j
		goto L
	}
	b5 = aG
	goto z
h:
	b0 = b - 1
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if b1 < H {
		goto O
	}
	if H <= 0 {
		goto P
	}
	if 536870911 < uint32(H) {
		goto l
	}
	b2 = 1
	aD = int32(uint32(H+b2)>>(uint(b2)%32)) + H
Q:
	dX = *(*int32)(unsafe.Add(a, uint32(l4)))
	dY = *(*int32)(unsafe.Add(a, _consts[68]))
	aE = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, dX, aD<<2)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if aE == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
	d0 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aF = d0
	b3 = aE
R:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b3+aF<<2))) = J
	i = b0
	j = k
	goto d
b:
	F = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if F == 0 {
		goto S
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bw != 0 {
		goto T
	}
	aw = bv
U:
	if aw == 0 {
		goto V
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if v <= b {
		d = -1
		goto c
	}
	if v == 1 {
		goto W
	}
	ax = v - 1
	if ax == b {
		goto X
	}
	if ax <= b {
		goto m
	}
	R = (v + (b ^ -1)) & 3
	if R != 0 {
		goto Y
	}
	bB = b
Z:
	if uint32(v-b-2) < 3 {
		goto m
	}
	bC = 2
	S = R << (uint(bC) % 32)
	w = b << (uint(bC) % 32)
	bD = bB ^ -1 + v
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(l3)))
	bE = dz + S + w
	az = 4
	dA = *(*int32)(unsafe.Add(a, uint32(bE+az)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bF = dB + S + w
	bG = 8
	dC = *(*int32)(unsafe.Add(a, uint32(bF+bG)))
	*(*int32)(unsafe.Add(a, uint32(bF+az))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l3)))
	bH = dD + S + w
	bI = 12
	dE = *(*int32)(unsafe.Add(a, uint32(bH+bI)))
	*(*int32)(unsafe.Add(a, uint32(bH+bG))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = dF + S + w
	bK = 16
	dG = *(*int32)(unsafe.Add(a, uint32(bJ+bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ+bI))) = dG
	bL = bD - az
	if bL != 0 {
		w = w + bK
		bD = bL
		goto aa
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ax
	i = b - 1
	j = c
	goto d
n:
	br = E
	at = 0
ab:
	t = *(*int32)(unsafe.Add(a, uint32(br)))
	if t == 0 {
		goto ac
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dm != 0 {
		br = t
		at = t
		goto ab
	}
	if at != 0 {
		goto ad
	}
	bs = E
ae:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dn
	do = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[do].(func(*base.Module, int32))(m, t)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
ac:
	au = 1
	if as == 0 {
		c = au
		goto b
	}
	bt = E
	av = 0
af:
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	if u == 0 {
		c = au
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dq != as {
		bt = u
		av = u
		goto af
	}
	if av != 0 {
		goto ag
	}
	bu = E
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dr
	ds = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[ds].(func(*base.Module, int32))(m, u)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	c = au
	goto b
ai:
	dj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dk = Fn13065(m, l0, e, f)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == -1 {
		d = -1
		goto c
	}
	as = dj
	E = bm
	goto n
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b
	goto h
M:
	cO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cO != 16 {
		i = b
		j = k
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if h == 0 {
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ba&1 != 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if bb == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ba | 1
	cP = Fn12982(m, l0, h, h+40, bb, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == -1 {
		d = -1
		goto c
	}
o:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ae == 0 {
		c = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc == 0 {
		goto al
	}
	if k == 0 {
		goto am
	}
	e = bc
	f = ae
an:
	N = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c0 = base.B2i32(N != ag)
	if N != ag {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bf = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if base.B2i32(ah == bf) == base.B2i32(c1 != bf) {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if base.B2i32(ai == bg) == base.B2i32(bh != bg) {
		goto f
	}
	if ai != 0 {
		goto ao
	}
ap:
	bi = 1
	if ah == 0 {
		c = bi
		goto b
	}
	aj = ah
aq:
	bj = f + 32
ar:
	ak = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ak == 0 {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if c4 != c5 {
		bj = ak
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bk != 0 {
		aj = bk
		goto aq
	}
	c = bi
	goto b
N:
	if l4 == 0 {
		goto as
	}
	if r == 1 {
		goto at
	}
	ab = r - 1
	if ab == b {
		goto aj
	}
	if ab <= b {
		goto q
	}
	K = (r + (b ^ -1)) & 3
	if K != 0 {
		goto au
	}
	aZ = b
av:
	if uint32(r-b-2) < 3 {
		goto q
	}
	a0 = 2
	L = K << (uint(a0) % 32)
	s = b << (uint(a0) % 32)
	a1 = aZ ^ -1 + r
aw:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	a2 = cG + L + s
	ad = 4
	cH = *(*int32)(unsafe.Add(a, uint32(a2+ad)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = cI + L + s
	a4 = 8
	cJ = *(*int32)(unsafe.Add(a, uint32(a3+a4)))
	*(*int32)(unsafe.Add(a, uint32(a3+ad))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	a5 = cK + L + s
	a6 = 12
	cL = *(*int32)(unsafe.Add(a, uint32(a5+a6)))
	*(*int32)(unsafe.Add(a, uint32(a5+a4))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	a7 = cM + L + s
	a8 = 16
	cN = *(*int32)(unsafe.Add(a, uint32(a7+a8)))
	*(*int32)(unsafe.Add(a, uint32(a7+a6))) = cN
	a9 = a1 - ad
	if a9 != 0 {
		s = s + a8
		a1 = a9
		goto aw
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ab
	goto h
as:
	Fn12927(m, l0, 8537572, 8880880)
	a = m.M
	cB = m.ExcPending
	if cB == 0 {
		d = -1
		goto c
	}
a:
	return 0
at:
	cC = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[cC].(func(*base.Module, int32))(m, aT)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto h
au:
	ac = aU
	aV = K
ax:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)))
	aW = cE + ac
	aX = 4
	cF = *(*int32)(unsafe.Add(a, uint32(aW+aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cF
	aY = aV - 1
	if aY != 0 {
		ac = ac + aX
		aV = aY
		goto ax
	}
	aZ = b + K
	goto av
ak:
	d = -1
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	c = k
	goto b
am:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch be - 2 {
	case 0, 19, 20, 21, 22:
		goto ay
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		af = bd
		goto r
	case 2, 3, 12:
		n = 36
		goto e
	case 4, 5, 6:
		goto az
	case 13:
		goto aA
	case 14:
		goto aB
	case 15, 23:
		goto aC
	case 24:
		goto aD
	default:
	}
	if be != 2000 {
		af = bd
		goto r
	}
aD:
	n = 20
e:
	cS = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	af = cS
r:
	A = Fn13050(m, l0, cR, 21, af)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if A == 0 {
		goto aE
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = Fn13065(m, l0, A, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == -1 {
		d = -1
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	e = A
	f = cZ
	goto an
aB:
	n = 32
	goto e
az:
	n = 16
	goto e
aC:
	n = 24
	goto e
ay:
	n = 12
	goto e
aA:
	n = 52
	goto e
aE:
	d = -1
	goto c
aF:
	dh = Fn13065(m, l0, e, f)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == -1 {
		d = -1
		goto c
	}
	c = 1
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if B != 0 {
		goto aG
	}
aH:
	bl = e + 32
	al = *(*int32)(unsafe.Add(a, uint32(e)+32))
	am = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if am == 0 {
		goto aI
	}
	if al != 0 {
		bn = am
		bo = bl
		goto s
	}
	C = 1
	if B == 0 {
		c = C
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if an == 0 {
		goto i
	}
	if O == an {
		goto i
	}
	if O == 0 {
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ao = 0
	Fn12946(m, l0, c7, 1793, 2, ao, ao, ao, 9341106, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c = C
	goto b
p:
	if N == 0 {
		goto f
	}
	if N != ag {
		goto aF
	}
	goto f
ao:
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if c2 != c3 {
		goto f
	}
	goto ap
i:
	if an != 0 {
		c = C
		goto b
	}
	if O == 0 {
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = O
	c = C
	goto b
aI:
	P = 1
	if al == 0 {
		c = P
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if dc == 0 {
		c = P
		goto b
	}
	D = al
	aq = 0
	o = D
	ap = aq
t:
	bp = f + 32
aJ:
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ar == 0 {
		goto aK
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if dd != de {
		bp = ar
		goto aJ
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if bq != 0 {
		D = bq
		aq = o
		o = D
		ap = aq
		goto t
	}
	c = P
	goto b
s:
	db = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	as = db
	E = bo
	goto n
aL:
	bm = e + 32
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if c9 == 0 {
		goto ai
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bn = da
	bo = bm
	goto s
aG:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if c6 != 0 {
		goto aL
	}
	goto aH
aM:
	c = P
	goto b
aK:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if ap == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = Q
aO:
	df = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[df].(func(*base.Module, int32))(m, o)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if Q != 0 {
		D = Q
		o = D
		goto t
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(bl))) = Q
	goto aO
ad:
	bs = at
	goto ae
ag:
	bu = av
	goto ah
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b
	i = b - 1
	j = c
	goto d
T:
	bM = 2
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(bv+b<<(uint(bM)%32)))) = dI
	if bw < bM {
		i = b
		j = c
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aA = dJ
	p = dK
	bN = b
	aB = 1
aP:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	bO = *(*int32)(unsafe.Add(a, uint32(dL+aB<<2)))
	if aA < p {
		goto aQ
	}
	if p <= 0 {
		goto aR
	}
	if 536870911 < uint32(p) {
		goto u
	}
	bP = 1
	T = int32(uint32(p+bP)>>(uint(bP)%32)) + p
aS:
	dM = *(*int32)(unsafe.Add(a, uint32(l3)))
	dN = *(*int32)(unsafe.Add(a, _consts[68]))
	bQ = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, dM, T<<2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if bQ == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l3))) = bQ
	dP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bR = T
	q = dP
aT:
	G = bN + 1
	if q <= G {
		goto aU
	}
	aC = q << 2
	bS = q
aV:
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	bT = dQ + aC
	bU = 4
	dR = *(*int32)(unsafe.Add(a, uint32(bT-bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dR
	bV = bS - 1
	if G < bV {
		aC = aC - bU
		bS = bV
		goto aV
	}
	bW = q + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bW
	dS = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dS+G<<2))) = bO
	bY = bW
aW:
	bZ = aB + 1
	dV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bZ < dV {
		aA = bY
		p = bR
		bN = G
		aB = bZ
		goto aP
	}
	i = G
	j = c
	goto d
S:
	du = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = du
	goto U
V:
	d = -1
	goto c
W:
	dv = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[dv].(func(*base.Module, int32))(m, aw)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	i = b - 1
	j = c
	goto d
Y:
	ay = b << 2
	bx = R
aX:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = dx + ay
	bz = 4
	dy = *(*int32)(unsafe.Add(a, uint32(by+bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dy
	bA = bx - 1
	if bA != 0 {
		ay = ay + bz
		bx = bA
		goto aX
	}
	bB = b + R
	goto Z
aU:
	bX = q + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bX
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dU+q<<2))) = bO
	bY = bX
	goto aW
u:
	U = 0
	Fn12202(m, U, U, U, 16, U)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	d = -1
	goto c
aQ:
	bR = p
	q = aA
	goto aT
aR:
	T = 20
	goto aS
l:
	V = 0
	Fn12202(m, V, V, V, 16, V)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	i = b0
	j = k
	goto d
O:
	dW = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = b1
	b3 = dW
	goto R
P:
	aD = 2
	goto Q
aY:
	ee = Fn12636(m, ce, 9245950)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aM = ee
	goto D
k:
	goto aY
j:
	cd = b8 - 1
	if cd != 0 {
		aK = aK + 4
		b8 = cd
		goto B
	}
	goto g
C:
	cb = 0
	if I != 0 {
		aN = cb
		cf = I
		goto E
	}
	ce = cb
	goto k
F:
	el = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[el].(func(*base.Module, int32))(m, ci)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto G
H:
	en = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[en].(func(*base.Module, int32))(m, aN)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto I
J:
	ep = *(*int32)(unsafe.Add(a, _consts[69]))
	m.T0[ep].(func(*base.Module, int32))(m, ck)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto g
K:
	if (l+(X-x))&3 != 0 {
		goto aZ
	}
	aQ = Y
a0:
	if uint32(x-(l+X)) <= 4294967292 {
		goto a1
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l - 1
	goto g
aZ:
	cl = 0
	aO = aI
	cm = cl
a2:
	er = *(*int32)(unsafe.Add(a, uint32(l4)))
	cn = er + aO
	co = 4
	es = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn-co))) = es
	aP = cm - 1
	if cl-(aH+l)&3 != aP {
		aO = aO + co
		cm = aP
		goto a2
	}
	aQ = aP ^ -1 + y
	goto a0
a1:
	z = aQ << 2
	cp = aQ ^ -1 + l
a3:
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	cq = et + z
	aR = 4
	eu = *(*int32)(unsafe.Add(a, uint32(cq+aR)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l4)))
	cr = ev + z
	cs = 8
	ew = *(*int32)(unsafe.Add(a, uint32(cr+cs)))
	*(*int32)(unsafe.Add(a, uint32(cr+aR))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	ct = ex + z
	cu = 12
	ey = *(*int32)(unsafe.Add(a, uint32(ct+cu)))
	*(*int32)(unsafe.Add(a, uint32(ct+cs))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	cv = ez + z
	cw = 16
	eA = *(*int32)(unsafe.Add(a, uint32(cv+cw)))
	*(*int32)(unsafe.Add(a, uint32(cv+cu))) = eA
	cx = cp - aR
	if cx != 0 {
		z = z + cw
		cp = cx
		goto a3
	}
	goto v
	goto v
}
func Fn16544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, cU, K, C, cV, cW, W, cX, cY, a3, cZ, D, c0, s, c, b int32
	var X, y, d, Y, Z, c1, c2, c3, w, c4, L, c5, c6, a4, c7, c8 int32
	var c9, da, db, dc, t, dd, de, df, dg, dh, u, di, dj, a5, a6, N int32
	var aa, dk, dl, dm, e, ar, dn, do, a7, dp, dq, dr, a8, ds, dt, du int32
	var dv, dw, a9, ba, bb, bc, bd, dx, as, dy, O, dz, dA, dB, be, dC int32
	var dD, dE, dF, dG, dH, dI, bf, dJ, bg, dK, dL, dM, bh, dN, at, dO int32
	var dP, dQ, bi, dR, bj, dS, dT, dU, dV, dW, bk, dX, bl, bm, bn, bo int32
	var bp, bq, br, dY, dZ, d0, bs, d1, d2, d3, d4, d5, v, d6, d7, d8 int32
	var bt, d9, ea, eb, ec, ed, E, ee, ef, eg, bu, eh, bv, ei, ej, ek int32
	var bw, el, x, em, en, eo, bx, ep, eq, by, P, ab, er, es, et, q int32
	var f, au, eu, j, p, r, bz, bA, ev, av, bB, bC, bD, aw, F, ax int32
	var Q, bE, ay, bF, bG, ac, ad, bH, bI, ew, bJ, bK, az, G, aA, R int32
	var bL, aB, bM, bN, ae, af, bO, bP, ex, ey, ez, eA, bQ, bR, aC, H int32
	var aD, S, bS, aE, bT, bU, ag, ah, bV, bW, eB, bX, bY, aF, I, aG int32
	var T, bZ, aH, b0, b1, ai, aj, b2, b3, eC, b4, b5, aI, J, aJ, U int32
	var b6, aK, b7, b8, ak, al, b9, ca, eD, g, h, i, aL, eE, eF, eG int32
	var cb, eH, aM, eI, eJ, eK, eL, eM, cc, eN, eO, cd, aN, eP, eQ, eR int32
	var ce, eS, eT, aO, cf, cg, eU, eV, eW, eX, eY, ch, eZ, e0, ci, aP int32
	var e1, e2, e3, cj, e4, e5, ck, cl, k, e6, e7, cm, e8, e9, cn, fa int32
	var fb, fc, fd, fe, ff, fg, co, V, am, fh, fi, fj, an, fk, aQ, fl int32
	var fm, fn, cp, fo, cq, fp, cr, cs, fq, fr, ct, fs, ft, fu, fv, cu int32
	var fw, fx, fy, fz, fA, cv, fB, cw, aR, fC, fD, fE, fF, cx, fG, fH int32
	var fI, fJ, cy, ao, fK, cz, fL, fM, fN, fO, fP, cA, fQ, fR, fS, cB int32
	var fT, fU, fV, fW, fX, cC, fY, cD, fZ, f0, f1, cE, f2, f3, aS, f4 int32
	var f5, f6, f7, f8, aT, f9, ga, gb, gc, cF, gd, cG, aU, aV, cH, aW int32
	var cI, ap, cJ, ge, gf, gg, gh, gi, cK, gj, gk, gl, cL, gm, l, n int32
	var o, gn, gp, cM, aX, aY, aZ, cN, a0, cO, cP, cQ, cR, cS, gq, gr int32
	var gs, cT, gt, z, A, B, gu, gv, a1, a2 int32
	aq = 0
	cU = m.G0
	K = cU - 208
	m.G0 = K
	C = Fn16796(m, l2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if C == 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	W = cW
v:
	if C == 0 {
		goto w
	}
	D = Fn16445(m, W)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if D != 0 {
		goto x
	}
y:
	if D != 0 {
		goto z
	}
	Fn14959(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn14960(m, 8977312, 109, 8703885)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	cT = 0
	Fn14961(m, 34, 524303, cT, cT)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	z = C
	A = K
	B = D
e:
	Fn16460(m, z, 9587)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	Fn16460(m, B, 10440)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	a1 = A
	a2 = 0
q:
	m.G0 = a1 + 208
	return a2
a:
	return 0
u:
	W = -1
	goto v
w:
	Fn14959(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn14960(m, 8977312, 103, 8703885)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a3 = 0
	Fn14961(m, 34, 524322, a3, a3)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a1 = K
	a2 = aq
	goto q
x:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 10438
	goto y
z:
	if 0 < W {
		goto A
	}
	cQ = C
	cR = K
	cS = D
B:
	Fn16460(m, cQ, 9587)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	a1 = cR
	a2 = cS
	goto q
A:
	s = l1
	c = C
	b = K
	X = W
	y = aq
	d = D
	Y = aq
C:
	Z = 0
	if c == Z {
		w = Z
		goto f
	}
	if y < 0 {
		w = Z
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c1 <= y {
		w = Z
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+y<<2)))
	w = c3
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if c4 == 0 {
		goto D
	}
E:
	Fn14959(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn14960(m, 8977312, 117, 8703885)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a4 = 0
	Fn14961(m, 34, 134, a4, a4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(b))) = 9155195
	Fn14957(m, 4, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	z = c
	A = b
	B = d
	goto e
F:
	cQ = aX
	cR = aY
	cS = a0
	goto B
G:
	db = Fn27948(m, L, 8745386)
	a = m.M
	if db == 0 {
		goto H
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dc == 64 {
		goto I
	}
	aS = Fn16071(m, L, 0)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if aS == 0 {
		goto J
	}
	aT = Fn14131(m, 23550420)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if aT == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	cG = s
	aU = c
	aV = b
	cH = X
	aW = aT
	cI = y
	ap = d
	cJ = Y
L:
	ge = Fn16457(m, ap, aW)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge != 0 {
		cM = cG
		aX = aU
		aY = aV
		aZ = cH
		cN = cI
		a0 = ap
		cO = cJ
		goto r
	}
	Fn14126(m, aW, 23550420)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	Fn14960(m, 8977312, 155, 8703885)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cK = 0
	Fn14961(m, 34, 524303, cK, cK)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	z = aU
	A = aV
	B = ap
	goto e
D:
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L != 0 {
		goto G
	}
	goto E
r:
	cP = cN + 1
	if cP != aZ {
		s = cM
		c = aX
		b = aY
		X = aZ
		y = cP
		d = a0
		Y = cO
		goto C
	}
	goto F
H:
	cM = s
	aX = c
	aY = b
	aZ = X
	cN = y
	a0 = d
	cO = 1
	goto r
c:
	Fn14126(m, u, 23550420)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	Fn16538(m, s, t)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	z = l
	A = n
	B = o
	goto e
M:
	Fn14959(m)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	Fn14960(m, 8977312, 176, 8653123)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cL = 0
	Fn14961(m, 34, 524301, cL, cL)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
I:
	t = Fn16537(m, s, L+1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if t == 0 {
		goto N
	}
	u = Fn14131(m, 23550420)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if u == 0 {
		goto M
	}
	if t == 0 {
		goto O
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = dj
P:
	if 0 < a5 {
		goto Q
	}
R:
	fZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if fZ == 0 {
		goto S
	}
	Fn16538(m, s, t)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cG = s
	aU = c
	aV = b
	cH = X
	aW = u
	cI = y
	ap = d
	cJ = Y
	goto L
N:
	Fn14959(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn14960(m, 8977312, 130, 8703885)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	Fn14961(m, 34, 135, 8580213, b+16)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	z = c
	A = b
	B = d
	goto e
O:
	a5 = -1
	goto P
Q:
	if Y != 0 {
		goto T
	}
	a6 = 26
U:
	N = 0
V:
	aa = 0
	if t == aa {
		e = aa
		goto g
	}
	if N < 0 {
		e = aa
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if dk <= N {
		e = aa
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+N<<2)))
	e = dm
g:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = Fn27948(m, ar, 8605584)
	a = m.M
	if dn == 0 {
		goto W
	}
	a9 = 9041070
	ba = Fn27955(m, a9)
	a = m.M
	bb = Fn27958(m, ar, a9, ba)
	a = m.M
	if bb != 0 {
		goto X
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ba))))
	bd = base.B2i32(bc != 46) & base.B2i32(bc != 0)
Y:
	if bd == 0 {
		goto Z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = 8872988
	bn = Fn27955(m, bm)
	a = m.M
	bo = Fn27958(m, bl, bm, bn)
	a = m.M
	if bo != 0 {
		goto aa
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bn))))
	bq = base.B2i32(bp != 46) & base.B2i32(bp != 0)
ab:
	if bq == 0 {
		goto ac
	}
	Fn14959(m)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	Fn14960(m, 8977312, 242, 8653123)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cB = 0
	Fn14961(m, 34, 138, cB, cB)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+180))) = fW
	*(*int32)(unsafe.Add(a, uint32(b+176))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 9157243
	Fn14957(m, 6, b+160)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
T:
	a6 = 22
	goto U
h:
	cC = N + 1
	if t == 0 {
		goto ad
	}
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	cD = fY
ae:
	if cC < cD {
		N = cC
		goto V
	}
	goto R
W:
	do = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = Fn16071(m, do, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if a7 != 0 {
		goto af
	}
	Fn14959(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn14960(m, 8977312, 185, 8653123)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	a8 = 0
	Fn14961(m, 34, 110, a8, a8)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	du = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = dv
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9157243
	Fn14957(m, 6, b+32)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	goto h
X:
	bd = bb
	goto Y
Z:
	dx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dx == 0 {
		goto ag
	}
ah:
	O = Fn14131(m, 23550488)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if O == 0 {
		goto ai
	}
	dD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dE = Fn16457(m, dD, O)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		goto aj
	}
	bg = Fn16067(m, 164)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg == 0 {
		goto ak
	}
	at = Fn14086(m, 22)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = at
	if at == 0 {
		goto al
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dS = Fn27955(m, bj)
	a = m.M
	dT = Fn14081(m, at, bj, dS)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn14960(m, 8977312, 213, 8653123)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bk = 0
	Fn14961(m, 34, 524301, bk, bk)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
ag:
	as = Fn16444(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if as != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	goto ah
am:
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 10439
	goto an
ai:
	Fn14959(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn14960(m, 8977312, 195, 8653123)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	be = 0
	Fn14961(m, 34, 524301, be, be)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
aj:
	Fn14126(m, O, 23550488)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn14960(m, 8977312, 200, 8653123)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bf = 0
	Fn14961(m, 34, 524303, bf, bf)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
ak:
	Fn14959(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn14960(m, 8977312, 204, 8653123)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bh = 0
	Fn14961(m, 34, 786691, bh, bh)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
al:
	Fn14959(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn14960(m, 8977312, 208, 8653123)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bi = 0
	Fn14961(m, 34, 524301, bi, bi)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
aa:
	bq = bo
	goto ab
ac:
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dY != 64 {
		goto ao
	}
	v = Fn16537(m, s, br+1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if v == 0 {
		goto ap
	}
	E = Fn14131(m, 23550488)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if E == 0 {
		goto aq
	}
	bv = Fn16067(m, 165)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv == 0 {
		goto ar
	}
	x = Fn14131(m, 23550568)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if x == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = x
	if v == 0 {
		goto at
	}
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	by = eq
au:
	if 0 < by {
		goto av
	}
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if aR == 0 {
		goto s
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if fC != 0 {
		goto ax
	}
ay:
	Fn14959(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn14960(m, 8977312, 383, 8653251)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cx = 0
	Fn14961(m, 34, 142, cx, cx)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
d:
	Fn14126(m, E, 23550488)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn16538(m, s, v)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
ao:
	Fn14959(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn14960(m, 8977312, 219, 8653123)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bs = 0
	Fn14961(m, 34, 137, bs, bs)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+148))) = d4
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9157243
	Fn14957(m, 6, b+128)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
ap:
	Fn14959(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn14960(m, 8977312, 225, 8653123)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bt = 0
	Fn14961(m, 34, 135, bt, bt)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ec
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9157243
	Fn14957(m, 6, b - -64)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
s:
	Fn16538(m, s, v)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cy == 0 {
		goto az
	}
	cz = cy
aA:
	fL = Fn16457(m, cz, E)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL != 0 {
		goto h
	}
	Fn14126(m, E, 23550488)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn14960(m, 8977312, 238, 8653123)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cA = 0
	Fn14961(m, 34, 524303, cA, cA)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
aq:
	Fn14959(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn14960(m, 8977312, 303, 8653251)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bu = 0
	Fn14961(m, 34, 524301, bu, bu)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto d
ar:
	Fn14959(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn14960(m, 8977312, 307, 8653251)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bw = 0
	Fn14961(m, 34, 786691, bw, bw)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto d
as:
	Fn14959(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn14960(m, 8977312, 311, 8653251)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bx = 0
	Fn14961(m, 34, 524301, bx, bx)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto d
at:
	by = -1
	goto au
av:
	P = 0
aB:
	ab = 0
	if v == ab {
		q = ab
		goto i
	}
	if P < 0 {
		q = ab
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if er <= P {
		q = ab
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(v)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es+P<<2)))
	q = et
i:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eu = Fn27948(m, au, 8436249)
	a = m.M
	if eu == 0 {
		goto aC
	}
	eO = Fn27948(m, au, 8655848)
	a = m.M
	if eO == 0 {
		goto aD
	}
	e0 = Fn27948(m, au, 8521008)
	a = m.M
	if e0 == 0 {
		goto aE
	}
	Fn14959(m)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	Fn14960(m, 8977312, 376, 8653251)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cu = 0
	Fn14961(m, 34, 138, cu, cu)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9155195
	Fn14957(m, 4, b+112)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto d
j:
	cv = P + 1
	if v == 0 {
		goto aF
	}
	fB = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = fB
aG:
	if cv < cw {
		P = cv
		goto aB
	}
	goto aw
aC:
	j = 26
	p = 0
	r = 1
	bz = 58
	bA = Fn27947(m, f, bz)
	a = m.M
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ev == bz {
		goto aH
	}
	av = p
aI:
	if av == 0 {
		g = j
		h = p
		i = r
		goto b
	}
	bB = av - f
	if bB == -1 {
		g = j
		h = p
		i = r
		goto b
	}
	switch bB - 3 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
		g = j
		h = p
		i = r
	case 4:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	case 10:
		goto aO
	}
b:
	aL = Fn14086(m, g)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aL
	if aL == 0 {
		goto aP
	}
	if i != 0 {
		goto aQ
	}
	aM = f + h + 1
aR:
	eI = Fn27955(m, aM)
	a = m.M
	eJ = Fn14081(m, aL, aM, eI)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14960(m, 8977312, 329, 8653251)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cc = 0
	Fn14961(m, 34, 524301, cc, cc)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto d
aH:
	av = bA
	goto aI
aO:
	b4 = 9095786
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b5 == 0 {
		goto aS
	}
	aI = f + 1
	J = b4
	aJ = 12
	U = b5
aT:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if U != b6 {
		ak = J
		al = U
		goto k
	}
	if b6 == 0 {
		ak = J
		al = U
		goto k
	}
	if aJ == 0 {
		ak = J
		al = U
		goto k
	}
	aK = 1
	b7 = J + aK
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if b8 != 0 {
		aI = aI + aK
		J = b7
		aJ = aJ - aK
		U = b8
		goto aT
	}
	ak = b7
	al = 0
k:
	b9 = ak
	ca = al
aU:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ca-eD != 0 {
		g = j
		h = p
		i = r
		goto b
	}
	g = j
	h = 13
	i = 0
	goto b
aL:
	bX = 9112609
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bY == 0 {
		goto aV
	}
	aF = f + 1
	I = bX
	aG = 6
	T = bY
aW:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if T != bZ {
		ai = I
		aj = T
		goto l
	}
	if bZ == 0 {
		ai = I
		aj = T
		goto l
	}
	if aG == 0 {
		ai = I
		aj = T
		goto l
	}
	aH = 1
	b0 = I + aH
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if b1 != 0 {
		aF = aF + aH
		I = b0
		aG = aG - aH
		T = b1
		goto aW
	}
	ai = b0
	aj = 0
l:
	b2 = ai
	b3 = aj
aX:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if b3-eC != 0 {
		g = j
		h = p
		i = r
		goto b
	}
	g = j
	h = 7
	i = 0
	goto b
aM:
	bQ = 9095706
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bR == 0 {
		goto aY
	}
	aC = f + 1
	H = bQ
	aD = 8
	S = bR
aZ:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if S != bS {
		ag = H
		ah = S
		goto m
	}
	if bS == 0 {
		ag = H
		ah = S
		goto m
	}
	if aD == 0 {
		ag = H
		ah = S
		goto m
	}
	aE = 1
	bT = H + aE
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bU != 0 {
		aC = aC + aE
		H = bT
		aD = aD - aE
		S = bU
		goto aZ
	}
	ag = bT
	ah = 0
m:
	bV = ag
	bW = ah
a0:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if bW-eB != 0 {
		g = j
		h = p
		i = r
		goto b
	}
	g = 30
	h = 9
	i = 0
	goto b
aJ:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ey != 66 {
		g = j
		h = p
		i = r
		goto b
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ez != 77 {
		g = j
		h = p
		i = r
		goto b
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if eA != 80 {
		g = j
		h = p
		i = r
		goto b
	}
	g = 30
	h = 3
	i = 0
	goto b
aN:
	bJ = 8758153
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK == 0 {
		goto a1
	}
	az = f + 1
	G = bJ
	aA = 9
	R = bK
a2:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if R != bL {
		ae = G
		af = R
		goto n
	}
	if bL == 0 {
		ae = G
		af = R
		goto n
	}
	if aA == 0 {
		ae = G
		af = R
		goto n
	}
	aB = 1
	bM = G + aB
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bN != 0 {
		az = az + aB
		G = bM
		aA = aA - aB
		R = bN
		goto a2
	}
	ae = bM
	af = 0
n:
	bO = ae
	bP = af
a3:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bP-ex != 0 {
		g = j
		h = p
		i = r
		goto b
	}
	g = 12
	h = 10
	i = 0
	goto b
aK:
	bC = 9161529
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bD == 0 {
		goto a4
	}
	aw = f + 1
	F = bC
	ax = 3
	Q = bD
a5:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Q != bE {
		ac = F
		ad = Q
		goto o
	}
	if bE == 0 {
		ac = F
		ad = Q
		goto o
	}
	if ax == 0 {
		ac = F
		ad = Q
		goto o
	}
	ay = 1
	bF = F + ay
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bG != 0 {
		aw = aw + ay
		F = bF
		ax = ax - ay
		Q = bG
		goto a5
	}
	ac = bF
	ad = 0
o:
	bH = ac
	bI = ad
a6:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if bI-ew != 0 {
		g = j
		h = p
		i = r
		goto b
	}
	g = 12
	h = 4
	i = 0
	goto b
a4:
	bH = bC
	bI = 0
	goto a6
a1:
	bO = bJ
	bP = 0
	goto a3
aY:
	bV = bQ
	bW = 0
	goto a0
aV:
	b2 = bX
	b3 = 0
	goto aX
aS:
	b9 = b4
	ca = 0
	goto aU
aP:
	Fn14959(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn14960(m, 8977312, 322, 8653251)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cb = 0
	Fn14961(m, 34, 524301, cb, cb)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto d
aQ:
	aM = f
	goto aR
aD:
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	if cd == 0 {
		goto a7
	}
	aO = f
	cf = cd
a8:
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = a6
	eU = Fn27955(m, aO)
	a = m.M
	eV = Fn14081(m, cg, aO, eU)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	Fn14960(m, 8977312, 349, 8653251)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ch = 0
	Fn14961(m, 34, 524301, ch, ch)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto d
a7:
	aN = Fn14131(m, 23550648)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if aN != 0 {
		*(*int32)(unsafe.Add(a, uint32(x))) = aN
		eT = *(*int32)(unsafe.Add(a, uint32(q)+8))
		aO = eT
		cf = aN
		goto a8
	}
	Fn14959(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn14960(m, 8977312, 337, 8653251)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ce = 0
	Fn14961(m, 34, 524301, ce, ce)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto d
t:
	Fn16460(m, k, 9587)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto j
aE:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if ci != 0 {
		goto a9
	}
	aP = Fn14131(m, 23550648)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if aP == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = aP
	cl = e5
bb:
	k = Fn16796(m, cl)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if k != 0 {
		goto bc
	}
bd:
	Fn14959(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Fn14960(m, 8977312, 366, 8653251)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cn = 0
	Fn14961(m, 34, 141, cn, cn)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 9155195
	Fn14957(m, 4, b+96)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	Fn16460(m, k, 9587)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto d
be:
	ff = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if k == 0 {
		goto bf
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)))
	co = fg
bg:
	if co <= 0 {
		goto t
	}
	V = 0
bh:
	am = 0
	if k == am {
		an = am
		goto p
	}
	if V < 0 {
		an = am
		goto p
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	if fh <= V {
		an = am
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+V<<2)))
	an = fj
p:
	fk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aQ = Fn16792(m, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if aQ == 0 {
		goto bi
	}
	fm = Fn16457(m, ff, aQ)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		goto bj
	}
	Fn14084(m, aQ)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cr = 524303
	cs = 409
bk:
	Fn14959(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn14960(m, 8977312, cs, 8523198)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ct = 0
	Fn14961(m, 34, cr, ct, ct)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn16460(m, k, 9587)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto d
a9:
	ck = ci
	cl = f
	goto bb
ba:
	Fn14959(m)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	Fn14960(m, 8977312, 358, 8653251)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cj = 0
	Fn14961(m, 34, 524301, cj, cj)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto d
bc:
	if k == 0 {
		goto bl
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(k)))
	cm = e7
bm:
	if cm != 0 {
		goto be
	}
	goto bd
bl:
	cm = -1
	goto bm
bf:
	co = -1
	goto bg
bi:
	cr = 140
	cs = 404
	goto bk
bj:
	cp = V + 1
	if k == 0 {
		goto bn
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	cq = fo
bo:
	if cq <= cp {
		goto t
	}
	V = cp
	goto bh
bn:
	cq = -1
	goto bo
aF:
	cw = -1
	goto aG
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fD != 0 {
		goto s
	}
	goto ay
az:
	ao = Fn16444(m)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if ao != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	cz = ao
	goto aA
bp:
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 10439
	goto bq
ad:
	cD = -1
	goto ae
S:
	Fn14959(m)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn14960(m, 8977312, 248, 8653123)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	cE = 0
	Fn14961(m, 34, 139, cE, cE)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	l = c
	n = b
	o = d
	goto c
J:
	Fn14959(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn14960(m, 8977312, 140, 8703885)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f7
	Fn14961(m, 34, 110, 8580213, b+192)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	z = c
	A = b
	B = d
	goto e
K:
	Fn14046(m, aS)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	Fn14960(m, 8977312, 148, 8703885)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cF = 0
	Fn14961(m, 34, 524301, cF, cF)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	z = c
	A = b
	B = d
	goto e
}
func Fn16776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, bM, b, ax, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ay, j, bW int32
	var bX, bY, h, az, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, aA, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, aB, cu, aC, g, i, cv, cw, U, u, cx, cy, cz int32
	var c, cA, cB, cC, cD, cE, aD, cF, aE, k, V, v, cG, cH, cI, l int32
	var cJ, cK, aF, cL, cM, cN, cO, cP, cQ, aG, cR, cS, cT, cU, cV, cW int32
	var aH, aI, cX, aJ, aK, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, w, da, aL, db, aM, dc, W, x, dd, de, df, X, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, aN, dp, aO, n, dq, Y, y, dr, ds, dt int32
	var z, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, aP, dE, aQ, dF, aR int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, Z, dX, dY, dZ, d0, d1, d2, d3, aS, d4, d5, d6, d7, d8, aT int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, aa, ei, aU, ej, aV, ek, ab int32
	var A, el, em, en, ac, eo, ep, eq, er, es, aW, et, aX, eu, ev, o int32
	var ew, ad, B, ex, ey, ez, C, eA, eB, eC, eD, eE, eF, aY, eG, aZ int32
	var eH, a0, d, ae, a1, eI, a2, eJ, D, eK, eL, af, a3, eM, a4, eN int32
	var E, eO, eP, ag, a5, eQ, a6, eR, F, ah, a7, eS, a8, eT, G, ai int32
	var a9, eU, ba, eV, H, aj, bb, eW, bc, eX, I, eY, eZ, ak, bd, e0 int32
	var be, e1, J, e2, e3, e4, e5, al, bf, e6, bg, e7, K, e8, e9, fa int32
	var fb, am, bh, fc, bi, fd, L, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var an, fn, bj, fo, bk, fp, ao, N, fq, fr, fs, ap, ft, fu, fv, fw int32
	var fx, fy, bl, fz, bm, fA, fB, p, fC, aq, O, fD, fE, fF, P, fG int32
	var fH, fI, fJ, fK, fL, fM, bn, fN, bo, fO, bp, ar, bq, Q, q, as int32
	var r, br, fP, bs, fQ, s, fR, fS, fT, fU, fV, bt, bu, at, fW, fX int32
	var fY, fZ, f0, bv, f1, bw, au, R, f2, f3, f4, av, f5, f6, f7, f8 int32
	var bx, f9, by, t, aw, S, ga, gb, gc, T, gd, ge, gf, gg, gh, gi int32
	var bz, bA, gj, bB, bC, bD, gk, bE, gl, gm, e int32
	var gn, bF, bG, bH, bI, gp, bJ, gq, gr, gs, bK, gt, bL, gu, gv int64
	f = 0
	bM = m.G0
	b = bM - 400
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax != 0 {
		goto O
	}
P:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < bR {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l3
	bU = Fn14268(m, l2, 9337250, b+352)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if 0 < bU {
		goto B
	}
	e = f
c:
	m.G0 = b + 400
	return e
O:
	bN = Fn14029(m, b+384, ax)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 1 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 9355702
	gn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gn
	bP = Fn14268(m, l2, 9337963, b+368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP <= 0 {
		e = f
		goto c
	}
	goto P
a:
	return 0
B:
	ay = l3 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bW {
	case 0:
		goto R
	case 1:
		goto S
	default:
		e = f
		goto c
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l3
	bS = Fn14268(m, l2, 9337231, b+336)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if 0 < bS {
		goto B
	}
	e = f
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ay
	cs = Fn14268(m, l2, 9337448, b+320)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs <= 0 {
		e = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aB == 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cu
U:
	if 0 < aC {
		goto V
	}
W:
	gl = Fn14245(m, l2, 9355080)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	e = gl
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	bX = Fn14268(m, l2, 9296643, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX <= 0 {
		e = f
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bZ != 0 {
		goto X
	}
	if az != 0 {
		goto Y
	}
	co = Fn14245(m, l2, 9243368)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co <= 0 {
		e = f
		goto c
	}
j:
	cq = Fn14245(m, l2, 9355080)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = cq
	goto c
X:
	if az != 0 {
		goto Z
	}
	ca = Fn14245(m, l2, 9291362)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		e = f
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	cd = Fn14527(m, l2, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		e = f
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	ch = Fn14268(m, l2, 8558088, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if 0 < ch {
		goto j
	}
	e = f
	goto c
Z:
	b0 = Fn14245(m, l2, 9291896)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		e = f
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	b3 = Fn14527(m, l2, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		e = f
		goto c
	}
	b5 = Fn14245(m, l2, 9293111)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		e = f
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b8 = Fn14527(m, l2, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto j
	}
	e = f
	goto c
Y:
	cj = Fn14245(m, l2, 9292062)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		e = f
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cm = Fn14527(m, l2, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto j
	}
	e = f
	goto c
T:
	aC = -1
	goto U
V:
	g = l3 + 12
	i = 0
aa:
	if i == 0 {
		goto ab
	}
	cv = Fn14245(m, l2, 9355080)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		e = 0
		goto c
	}
ab:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = 0
	if U == u {
		c = u
		goto k
	}
	if i < 0 {
		c = u
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if cx <= i {
		c = u
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+i<<2)))
	c = cz
k:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 9355702
	cA = Fn14268(m, l2, 9337328, b+304)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA <= 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g
	cD = Fn14268(m, l2, 9337026, b+288)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD <= 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == 0 {
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cF
ad:
	if aE <= 0 {
		goto C
	}
	k = 0
ae:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	if V == v {
		l = v
		goto l
	}
	if k < 0 {
		l = v
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	if cG <= k {
		l = v
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+k<<2)))
	l = cI
l:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l3 + 16
	cJ = Fn14268(m, l2, 8558177, b+272)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ <= 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF != 0 {
		goto af
	}
	cN = Fn14245(m, l2, 9208900)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto b
	}
ag:
	cP = Fn14245(m, l2, 9297747)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aG != 0 {
		goto ah
	}
	cT = Fn14245(m, l2, 9158592)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
ai:
	cV = Fn14245(m, l2, 9355080)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto b
	}
	aH = k + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		goto aj
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cX
ak:
	if aH < aJ {
		k = aH
		goto ae
	}
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK != 0 {
		goto al
	}
am:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT != 0 {
		goto an
	}
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fk != 0 {
		goto ap
	}
aq:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fY == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	fZ = Fn14268(m, l2, 9295522, b - -64)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ <= 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bv == 0 {
		goto ar
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = f1
as:
	if bw <= 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = 0
	if au == R {
		av = R
		goto D
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f2 <= R {
		av = R
		goto D
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+0)))
	av = f4
D:
	f5 = Fn14029(m, b+392, av)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		goto b
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	f7 = Fn14268(m, l2, 8885406, b+48)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 <= 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx == 0 {
		goto at
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = f9
au:
	if by < 2 {
		goto m
	}
	t = 1
av:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = 0
	if aw == S {
		T = S
		goto n
	}
	if t < 0 {
		T = S
		goto n
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ga <= t {
		T = S
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb+t<<2)))
	T = gc
n:
	gd = Fn14029(m, b+392, T)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd == 0 {
		goto b
	}
	gf = Fn14245(m, l2, 9298037)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf == 0 {
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gh = Fn14268(m, l2, 8885406, b+32)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh <= 0 {
		goto b
	}
	bz = t + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bA == 0 {
		goto aw
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = gj
ax:
	if bz < bB {
		t = bz
		goto av
	}
m:
	bC = i + 1
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bD == 0 {
		goto ay
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = gk
az:
	if bC < bE {
		i = bC
		goto aa
	}
	goto W
b:
	e = 0
	goto c
ac:
	aE = -1
	goto ad
af:
	cL = Fn16777(m, aF, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto ag
	}
	goto b
ah:
	cR = Fn16777(m, aG, l2)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		goto ai
	}
	goto b
aj:
	aJ = -1
	goto ak
al:
	cY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cY == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	c8 = Fn14268(m, l2, 9295512, b+256)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 <= 0 {
		goto b
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	switch da {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		goto b
	}
aA:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cZ != 0 {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c2 != 0 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c5 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	c6 = Fn14268(m, l2, 9296002, b+208)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if 0 < c6 {
		goto h
	}
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	c0 = Fn14268(m, l2, 9296443, b+240)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if 0 < c0 {
		goto h
	}
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g
	c3 = Fn14268(m, l2, 9296477, b+224)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if 0 < c3 {
		goto h
	}
	goto b
e:
	d7 = Fn14245(m, l2, 9355080)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto b
	}
	goto am
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	switch dK {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	default:
		goto b
	}
aC:
	dG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dH = Fn16778(m, l2, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 0 {
		goto e
	}
	goto b
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aL == 0 {
		goto aL
	}
	db = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = db
aM:
	if aM <= 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	x = 0
	if W == x {
		X = x
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if dd <= x {
		X = x
		goto E
	}
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de+0)))
	X = df
E:
	dg = Fn14029(m, b+392, X)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if di != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	dm = Fn14268(m, l2, 8886096, b+192)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm <= 0 {
		goto b
	}
aO:
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if aN == 0 {
		goto aP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = dp
aQ:
	if aO < 2 {
		goto e
	}
	n = 1
aR:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	y = 0
	if Y == y {
		z = y
		goto o
	}
	if n < 0 {
		z = y
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dr <= n {
		z = y
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+n<<2)))
	z = dt
o:
	du = Fn14029(m, b+392, z)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		goto b
	}
	dw = Fn14245(m, l2, 9298037)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dy != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	dC = Fn14268(m, l2, 8886096, b+176)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC <= 0 {
		goto b
	}
aT:
	aP = n + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if aQ == 0 {
		goto aU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = dF
aV:
	if aP < aR {
		n = aP
		goto aR
	}
	goto e
aL:
	aM = -1
	goto aM
aN:
	bG = bF - 1
	if 6 < uint64(bG) {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bG)<<2)+uint32(_consts[70])))
	dk = Fn14245(m, l2, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 0 {
		goto aO
	}
	goto b
aP:
	aO = -1
	goto aQ
aS:
	bI = bH - 1
	if 6 < uint64(bI) {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bI)<<2)+uint32(_consts[70])))
	dA = Fn14245(m, l2, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto aT
	}
	goto b
aU:
	aR = -1
	goto aV
f:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch dX {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
		goto b
	}
aK:
	dT = Fn14245(m, l2, 9294492)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		goto b
	}
	goto f
aJ:
	dR = Fn14245(m, l2, 9294484)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		goto f
	}
	goto b
aI:
	dP = Fn14245(m, l2, 9294910)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto f
	}
	goto b
aH:
	dN = Fn14245(m, l2, 9294917)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto f
	}
	goto b
aG:
	dL = Fn14245(m, l2, 9293676)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		goto f
	}
	goto b
aX:
	d4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d5 = Fn16778(m, l2, d4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto b
	}
	goto e
aW:
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = Fn14029(m, b+392, dY)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto b
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bJ = gp - 1
	if uint64(bJ) <= 6 {
		goto aY
	}
	aS = 0
aZ:
	if aS != 0 {
		goto e
	}
	goto b
aY:
	d1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bJ)<<2)+uint32(_consts[70])))
	d2 = Fn14245(m, l2, d1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aS = d2
	goto aZ
an:
	d9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if d9 == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	eg = Fn14268(m, l2, 9295557, b+160)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg <= 0 {
		goto b
	}
p:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch ei {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
		goto b
	}
a0:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ea != 0 {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ed == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	ee = Fn14268(m, l2, 9296024, b+128)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if 0 < ee {
		goto p
	}
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	eb = Fn14268(m, l2, 9296500, b+144)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if 0 < eb {
		goto p
	}
	goto b
d:
	fi = Fn14245(m, l2, 9355080)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		goto b
	}
	goto ao
a3:
	d = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ae = 0
	if d == 0 {
		D = ae
		goto q
	}
	a1 = 0
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if eI <= a1 {
		D = ae
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 == 0 {
		D = ae
		goto q
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a1))))
	D = base.B2i32(eJ&128 != 0)
q:
	if D != 0 {
		goto a5
	}
	ag = 0
	if d == 0 {
		F = ag
		goto r
	}
	a5 = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if eQ <= a5 {
		F = ag
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a6 == 0 {
		F = ag
		goto r
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a5))))
	F = base.B2i32(eR&64 != 0)
r:
	if F != 0 {
		goto F
	}
	ah = 0
	if d == 0 {
		G = ah
		goto s
	}
	a7 = 0
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if eS <= a7 {
		G = ah
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 == 0 {
		G = ah
		goto s
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a8+a7))))
	G = base.B2i32(eT&32 != 0)
s:
	if G != 0 {
		goto G
	}
	ai = 0
	if d == 0 {
		H = ai
		goto t
	}
	a9 = 0
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	if eU <= a9 {
		H = ai
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba == 0 {
		H = ai
		goto t
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ba+a9))))
	H = base.B2i32(eV&16 != 0)
t:
	if H != 0 {
		goto H
	}
	aj = 0
	if d == 0 {
		I = aj
		goto u
	}
	bb = 0
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	if eW <= bb {
		I = aj
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc == 0 {
		I = aj
		goto u
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bb))))
	I = base.B2i32(eX&8 != 0)
u:
	if I == 0 {
		goto d
	}
a6:
	fg = Fn14245(m, l2, 8717623)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg == 0 {
		goto b
	}
	goto d
a7:
	o = 1
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	B = 0
	if ad == B {
		C = B
		goto v
	}
	if o < 0 {
		C = B
		goto v
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ex <= o {
		C = B
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+o<<2)))
	C = ez
v:
	eA = Fn14029(m, b+392, C)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto b
	}
	eC = Fn14245(m, l2, 9298037)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto b
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gr
	eE = Fn14268(m, l2, 8886096, b+96)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		goto b
	}
	aY = o + 1
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if aZ == 0 {
		goto a9
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = eH
ba:
	if aY < a0 {
		o = aY
		goto a8
	}
	goto d
a1:
	eu = Fn14245(m, l2, 9082063)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 0 {
		goto d
	}
	goto b
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aU == 0 {
		goto bb
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ej
bc:
	if aV <= 0 {
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	A = 0
	if ab == A {
		ac = A
		goto I
	}
	el = *(*int32)(unsafe.Add(a, uint32(ab)))
	if el <= A {
		ac = A
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em+0)))
	ac = en
I:
	eo = Fn14029(m, b+392, ac)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto b
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gq
	eq = Fn14268(m, l2, 8886096, b+112)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if aW == 0 {
		goto bd
	}
	et = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = et
be:
	if aX < 2 {
		goto d
	}
	goto a7
bb:
	aV = -1
	goto bc
bd:
	aX = -1
	goto be
a9:
	a0 = -1
	goto ba
J:
	am = 0
	if d == 0 {
		L = am
		goto w
	}
	bh = 0
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if fc <= bh {
		L = am
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi == 0 {
		L = am
		goto w
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bh))))
	L = base.B2i32(fd&8 != 0)
w:
	if L == 0 {
		goto d
	}
	fe = Fn14245(m, l2, 9298037)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto b
	}
	goto a6
H:
	fa = Fn14245(m, l2, 8733819)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		goto b
	}
	goto J
K:
	al = 0
	if d == 0 {
		K = al
		goto x
	}
	bf = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e6 <= bf {
		K = al
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg == 0 {
		K = al
		goto x
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bf))))
	K = base.B2i32(e7&16 != 0)
x:
	if K == 0 {
		goto J
	}
	e8 = Fn14245(m, l2, 9298037)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		goto b
	}
	goto H
G:
	e4 = Fn14245(m, l2, 8877764)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 == 0 {
		goto b
	}
	goto K
L:
	ak = 0
	if d == 0 {
		J = ak
		goto y
	}
	bd = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e0 <= bd {
		J = ak
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be == 0 {
		J = ak
		goto y
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(be+bd))))
	J = base.B2i32(e1&32 != 0)
y:
	if J == 0 {
		goto K
	}
	e2 = Fn14245(m, l2, 9298037)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		goto b
	}
	goto G
F:
	eY = Fn14245(m, l2, 8883066)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto b
	}
	goto L
a5:
	eK = Fn14245(m, l2, 8438425)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		goto b
	}
	af = 0
	if d == 0 {
		E = af
		goto z
	}
	a3 = 0
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if eM <= a3 {
		E = af
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 0 {
		E = af
		goto z
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a4+a3))))
	E = base.B2i32(eN&64 != 0)
z:
	if E == 0 {
		goto L
	}
	eO = Fn14245(m, l2, 9298037)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 0 {
		goto b
	}
	goto F
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	fl = Fn14268(m, l2, 9295568, b+80)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl <= 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(an)))
	switch fn {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2:
		goto bh
	default:
		goto b
	}
g:
	fW = Fn14245(m, l2, 9355080)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		goto b
	}
	goto aq
bh:
	ar = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bq = 0
	Q = bq
	q = bq
	as = 23561536
bi:
	r = 0
	if q < r {
		s = r
		goto i
	}
	if ar == 0 {
		s = r
		goto i
	}
	br = int32(uint32(q) >> 3)
	fP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fP <= br {
		s = r
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bs == 0 {
		s = r
		goto i
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs+br))))
	s = base.B2i32(fQ&int32(base.Ui32(int32(128))>>(uint(q&7)%32)) != 0)
i:
	if s != 0 {
		goto bj
	}
	bt = Q
bk:
	bu = q + 1
	if bu != 12 {
		Q = bt
		q = bu
		as = as + 4
		goto bi
	}
	at = 1
M:
	if at == 0 {
		goto b
	}
	goto g
bl:
	p = 1
bm:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	O = 0
	if aq == O {
		P = O
		goto A
	}
	if p < 0 {
		P = O
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fD <= p {
		P = O
		goto A
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+p<<2)))
	P = fF
A:
	fG = Fn14029(m, b+392, P)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		goto b
	}
	fI = Fn14245(m, l2, 9298037)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto b
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bL = gt - 1
	if 11 < uint64(bL) {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)<<2)+uint32(_consts[71])))
	fL = Fn14245(m, l2, fK)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL == 0 {
		goto b
	}
	bn = p + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if bo == 0 {
		goto bn
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = fO
bo:
	if bn < bp {
		p = bn
		goto bm
	}
	goto g
bf:
	fA = Fn14245(m, l2, 9082063)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA != 0 {
		goto g
	}
	goto b
bg:
	bj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bj == 0 {
		goto bp
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = fo
bq:
	if bk <= 0 {
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	N = 0
	if ao == N {
		ap = N
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if fq <= N {
		ap = N
		goto N
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+0)))
	ap = fs
N:
	ft = Fn14029(m, b+392, ap)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		goto b
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bK = gs - 1
	if 11 < uint64(bK) {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK)<<2)+uint32(_consts[71])))
	fw = Fn14245(m, l2, fv)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw == 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if bl == 0 {
		goto br
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = fz
bs:
	if bm < 2 {
		goto g
	}
	goto bl
bp:
	bk = -1
	goto bq
br:
	bm = -1
	goto bs
bn:
	bp = -1
	goto bo
bt:
	at = 0
	goto M
bj:
	if Q <= 0 {
		goto bu
	}
	fR = Fn14245(m, l2, 9298037)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if fR == 0 {
		at = 0
		goto M
	}
bu:
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	fU = Fn14245(m, l2, fT)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU == 0 {
		goto bt
	}
	bt = Q + 1
	goto bk
ar:
	bw = -1
	goto as
at:
	by = -1
	goto au
aw:
	bB = -1
	goto ax
ay:
	bE = -1
	goto az
}
func Fn17346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, bx, aH, by, K, aI, O, aJ, ao, bz, B, x, N, r, bA, P int32
	var Q, s, bB, R, bC, S, bD, T, bE, aK, bF, aL, aM, ap, bG, y int32
	var bH, U, bI, bJ, bK, bL, aN, aO, bM, aP, aQ, aq, bN, z, bO, V int32
	var bP, bQ, bR, bS, aR, aS, aT, bT, aU, aV, ar, bU, A, bV, W, bW int32
	var bX, bY, bZ, aW, as, aX, aY, aZ, at, a0, a1, au, av, aw, b0, ax int32
	var a2, a3, X, a4, ay, a5, az, a6, a7, Y, aA, d, aB, e, aC, f int32
	var c, g, h, i, j, k, l, b1, Z, C, b, b2, D, b3, E, b4 int32
	var F, G, b5, a8, b6, aa, b7, b8, b9, ca, a9, ba, cb, ab, cc, cd int32
	var ce, cf, bb, aD, ac, ad, H, cg, ae, ch, ci, cj, ck, bc, bd, be int32
	var bf, bg, bh, n, bi, bj, bk, bl, o, p, q, cl, af, cm, cn, co int32
	var cp, bm, cq, ag, cr, cs, ct, cu, bn, bo, cv, ah, cw, cx, cy, cz int32
	var bp, bq, cA, ai, cB, cC, cD, cE, br, aE, bs, bt, bu, t, aj, aF int32
	var bv, u, bw, v, w, I, J, ak, al, am, an, L int32
	_ = b0
	aG = 0
	bx = base.I32_div_s(l1+256, int32(32))
	aH = -1
	if l0 == aG {
		L = aH
		goto a
	}
	if l2 == 0 {
		L = aH
		goto a
	}
	if l1 == 128 {
		goto b
	}
	if l1 == 256 {
		goto b
	}
	if l1 != 192 {
		L = -2
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+272)) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	K = 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	O = 24
	aJ = by<<(uint(K)%32) | aI<<(uint(O)%32)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	B = 8
	x = aJ | (ao | bz<<(uint(B)%32))
	N = 2
	r = int32(uint32(l1-128) >> (uint(N) % 32))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	P = x ^ bA
	Q = 14
	s = 1020
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&s)+uint32(_consts[73])))
	R = 22
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(R)%32))&s)+uint32(_consts[74])))
	S = 6
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&s)+uint32(_consts[75])))
	T = 255
	bE = *(*int32)(unsafe.Add(a, uint32(P&T<<(uint(N)%32))+uint32(_consts[76])))
	aK = bB ^ bC ^ bD ^ bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aM = bF<<(uint(K)%32) | aL<<(uint(O)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	y = aM | (ap | bG<<(uint(B)%32))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	U = y ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(Q)%32))&s)+uint32(_consts[73])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(R)%32))&s)+uint32(_consts[74])))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(S)%32))&s)+uint32(_consts[75])))
	bL = *(*int32)(unsafe.Add(a, uint32(U&T<<(uint(N)%32))+uint32(_consts[76])))
	aN = bI ^ bJ ^ bK ^ bL
	aO = aK ^ aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aQ = bM<<(uint(K)%32) | aP<<(uint(O)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	z = aQ | (aq | bN<<(uint(B)%32))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	V = z ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&s)+uint32(_consts[73])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(R)%32))&s)+uint32(_consts[74])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&s)+uint32(_consts[75])))
	bS = *(*int32)(unsafe.Add(a, uint32(V&T<<(uint(N)%32))+uint32(_consts[76])))
	aR = bP ^ bQ ^ bR ^ bS
	aS = aO ^ aR
	aT = -16711936
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aV = bT<<(uint(K)%32) | aU<<(uint(O)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	A = aV | (ar | bU<<(uint(B)%32))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	W = A ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Q)%32))&s)+uint32(_consts[73])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&s)+uint32(_consts[74])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&s)+uint32(_consts[75])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W&T<<(uint(N)%32))+uint32(_consts[76])))
	aW = bW ^ bX ^ bY ^ bZ ^ aN
	as = aW ^ aR
	aX = base.I32_rotl(aO^as, K)
	aY = aS<<(uint(B)%32)&aT | int32(uint32(aS)>>(uint(B)%32))&16711935 ^ aX
	aZ = aY ^ as
	at = aW ^ aK
	a0 = int32(uint32((at^base.I32_rotr(at, K))&aT)>>(uint(B)%32)) ^ base.I32_rotr(at, B)
	a1 = aX ^ a0
	au = aZ ^ a1
	av = aY ^ a0
	aw = 0
	b0 = base.B2i32(uint32(l1) < 129)
	if uint32(l1) < 129 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = 16
	a3 = -16711936
	X = 8
	a4 = int32(uint32((ax^base.I32_rotr(ax, a2))&a3)>>(uint(X)%32)) ^ base.I32_rotr(ax, X)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = int32(uint32((ay^base.I32_rotr(ay, a2))&a3)>>(uint(X)%32)) ^ base.I32_rotr(ay, X)
	if uint32(l1) < 193 {
		d = au
		aB = a5
		e = av
		aC = a4
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = 16
	a7 = -16711936
	Y = 8
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = int32(uint32((aA^base.I32_rotr(aA, a6))&a7)>>(uint(Y)%32)) ^ base.I32_rotr(aA, Y) ^ au
	aB = a5
	e = int32(uint32((az^base.I32_rotr(az, a6))&a7)>>(uint(Y)%32)) ^ base.I32_rotr(az, Y) ^ av
	aC = a4
c:
	f = 31
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = d<<(uint(f)%32) | int32(uint32(e)>>(uint(c)%32)) ^ y
	g = 29
	h = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = d<<(uint(g)%32) | int32(uint32(e)>>(uint(h)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = d<<(uint(c)%32) | int32(uint32(e)>>(uint(f)%32)) ^ x
	i = 13
	j = 19
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d<<(uint(i)%32) | int32(uint32(e)>>(uint(j)%32)) ^ x
	k = aB ^ aZ
	*(*int32)(unsafe.Add(a, uint32(l2)+204)) = e<<(uint(f)%32) | int32(uint32(k)>>(uint(c)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+136)) = e<<(uint(g)%32) | int32(uint32(k)>>(uint(h)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = e<<(uint(c)%32) | int32(uint32(k)>>(uint(f)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2))) = e<<(uint(i)%32) | int32(uint32(k)>>(uint(j)%32)) ^ z
	l = aC ^ as ^ a1
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = l<<(uint(f)%32) | int32(uint32(d)>>(uint(c)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+192)) = k<<(uint(f)%32) | int32(uint32(l)>>(uint(c)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = k<<(uint(g)%32) | int32(uint32(l)>>(uint(h)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l<<(uint(g)%32) | int32(uint32(d)>>(uint(h)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2)+72)) = l<<(uint(c)%32) | int32(uint32(d)>>(uint(f)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = k<<(uint(c)%32) | int32(uint32(l)>>(uint(f)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l<<(uint(i)%32) | int32(uint32(d)>>(uint(j)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k<<(uint(i)%32) | int32(uint32(l)>>(uint(j)%32)) ^ A
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	Z = b1 ^ e
	C = 14
	b = 1020
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(C)%32))&b)+uint32(_consts[76])))
	D = 22
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(D)%32))&b)+uint32(_consts[75])))
	E = 6
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&b)+uint32(_consts[74])))
	F = 255
	G = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(Z&F<<(uint(G)%32))+uint32(_consts[73])))
	a8 = b2 ^ b3 ^ b4 ^ b5
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	aa = b6 ^ d
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(C)%32))&b)+uint32(_consts[76])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(D)%32))&b)+uint32(_consts[75])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&b)+uint32(_consts[74])))
	ca = *(*int32)(unsafe.Add(a, uint32(aa&F<<(uint(G)%32))+uint32(_consts[73])))
	a9 = b7 ^ b8 ^ b9 ^ ca
	ba = a8 ^ a9
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	ab = cb ^ k
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(C)%32))&b)+uint32(_consts[76])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(D)%32))&b)+uint32(_consts[75])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&b)+uint32(_consts[74])))
	cf = *(*int32)(unsafe.Add(a, uint32(ab&F<<(uint(G)%32))+uint32(_consts[73])))
	bb = cc ^ cd ^ ce ^ cf
	aD = ba ^ bb
	ac = 16
	ad = -16711936
	H = 8
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	ae = cg ^ l
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(C)%32))&b)+uint32(_consts[76])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(D)%32))&b)+uint32(_consts[75])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&b)+uint32(_consts[74])))
	ck = *(*int32)(unsafe.Add(a, uint32(ae&F<<(uint(G)%32))+uint32(_consts[73])))
	bc = ch ^ ci ^ cj ^ ck ^ a9
	bd = bc ^ bb
	be = ba ^ bd
	bf = int32(uint32((aD^base.I32_rotr(aD, ac))&ad)>>(uint(H)%32)) ^ base.I32_rotr(aD, H) ^ be
	bg = base.I32_rotl(bd, ac)
	bh = bf ^ bg
	n = bh ^ z
	bi = a8 ^ bc
	bj = 16711935
	bk = bi<<(uint(H)%32)&ad | int32(uint32(bi)>>(uint(H)%32))&bj
	bl = bk ^ be
	o = bl ^ (bg ^ A)
	*(*int32)(unsafe.Add(a, uint32(l2)+156)) = n<<(uint(g)%32) | int32(uint32(o)>>(uint(h)%32)) ^ e
	p = bf ^ x ^ bk
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = p<<(uint(g)%32) | int32(uint32(n)>>(uint(h)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = n<<(uint(c)%32) | int32(uint32(o)>>(uint(f)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = p<<(uint(c)%32) | int32(uint32(n)>>(uint(f)%32)) ^ k
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = n<<(uint(i)%32) | int32(uint32(o)>>(uint(j)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p<<(uint(i)%32) | int32(uint32(n)>>(uint(j)%32)) ^ k
	q = y ^ bh ^ bl
	*(*int32)(unsafe.Add(a, uint32(l2)+148)) = q<<(uint(g)%32) | int32(uint32(p)>>(uint(h)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+144)) = o<<(uint(g)%32) | int32(uint32(q)>>(uint(h)%32)) ^ k
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = q<<(uint(c)%32) | int32(uint32(p)>>(uint(f)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = o<<(uint(c)%32) | int32(uint32(q)>>(uint(f)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = q<<(uint(i)%32) | int32(uint32(p)>>(uint(j)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o<<(uint(i)%32) | int32(uint32(q)>>(uint(j)%32)) ^ d
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	af = p ^ cl
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(C)%32))&b)+uint32(_consts[73])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(D)%32))&b)+uint32(_consts[74])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&b)+uint32(_consts[75])))
	cp = *(*int32)(unsafe.Add(a, uint32(af&F<<(uint(G)%32))+uint32(_consts[76])))
	bm = cm ^ cn ^ co ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	ag = q ^ cq
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(C)%32))&b)+uint32(_consts[73])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(D)%32))&b)+uint32(_consts[74])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&b)+uint32(_consts[75])))
	cu = *(*int32)(unsafe.Add(a, uint32(ag&F<<(uint(G)%32))+uint32(_consts[76])))
	bn = cr ^ cs ^ ct ^ cu
	bo = bm ^ bn
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	ah = n ^ cv
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(C)%32))&b)+uint32(_consts[73])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(D)%32))&b)+uint32(_consts[74])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&b)+uint32(_consts[75])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah&F<<(uint(G)%32))+uint32(_consts[76])))
	bp = cw ^ cx ^ cy ^ cz
	bq = bo ^ bp
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	ai = o ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(C)%32))&b)+uint32(_consts[73])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(D)%32))&b)+uint32(_consts[74])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&b)+uint32(_consts[75])))
	cE = *(*int32)(unsafe.Add(a, uint32(ai&F<<(uint(G)%32))+uint32(_consts[76])))
	br = cB ^ cC ^ cD ^ cE ^ bn
	aE = br ^ bp
	bs = base.I32_rotl(bo^aE, ac)
	bt = bq<<(uint(H)%32)&ad | int32(uint32(bq)>>(uint(H)%32))&bj ^ bs
	bu = bt ^ aE
	t = bu ^ k
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = t ^ (ar<<(uint(g)%32) | int32(uint32(y)>>(uint(h)%32)))
	aj = 7
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = t ^ (x<<(uint(c)%32) | int32(uint32(aP)>>(uint(aj)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = t ^ (x<<(uint(i)%32) | int32(uint32(aQ)>>(uint(j)%32)))
	aF = bm ^ br
	bv = int32(uint32((aF^base.I32_rotr(aF, ac))&ad)>>(uint(H)%32)) ^ base.I32_rotr(aF, H)
	u = bt ^ (bv ^ e)
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = u ^ (aq<<(uint(g)%32) | int32(uint32(A)>>(uint(h)%32)))
	bw = bv ^ bs
	v = bw ^ (l ^ aE)
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = v ^ (ap<<(uint(g)%32) | int32(uint32(x)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = u ^ (y<<(uint(c)%32) | int32(uint32(aI)>>(uint(aj)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = v ^ (z<<(uint(c)%32) | int32(uint32(aU)>>(uint(aj)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = u ^ (y<<(uint(i)%32) | int32(uint32(aJ)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = v ^ (z<<(uint(i)%32) | int32(uint32(aV)>>(uint(j)%32)))
	w = d ^ bw ^ bu
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = w ^ (ao<<(uint(g)%32) | int32(uint32(z)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = w ^ (A<<(uint(c)%32) | int32(uint32(aL)>>(uint(aj)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = w ^ (A<<(uint(i)%32) | int32(uint32(aM)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+172)) = t<<(uint(g)%32) | int32(uint32(v)>>(uint(h)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+168)) = u<<(uint(g)%32) | int32(uint32(t)>>(uint(h)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = t<<(uint(c)%32) | int32(uint32(v)>>(uint(f)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = u<<(uint(c)%32) | int32(uint32(t)>>(uint(f)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = t<<(uint(i)%32) | int32(uint32(v)>>(uint(j)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = u<<(uint(i)%32) | int32(uint32(t)>>(uint(j)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = w<<(uint(g)%32) | int32(uint32(u)>>(uint(h)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = v<<(uint(g)%32) | int32(uint32(w)>>(uint(h)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = w<<(uint(c)%32) | int32(uint32(u)>>(uint(f)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = v<<(uint(c)%32) | int32(uint32(w)>>(uint(f)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = w<<(uint(i)%32) | int32(uint32(u)>>(uint(j)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = v<<(uint(i)%32) | int32(uint32(w)>>(uint(j)%32)) ^ q
	if uint32(l1) < 129 {
		L = aw
		goto a
	}
	I = 31
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+236)) = u<<(uint(I)%32) | int32(uint32(t)>>(uint(J)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+232)) = w<<(uint(I)%32) | int32(uint32(u)>>(uint(J)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+228)) = v<<(uint(I)%32) | int32(uint32(w)>>(uint(J)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+224)) = t<<(uint(I)%32) | int32(uint32(v)>>(uint(J)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+220)) = p<<(uint(I)%32) | int32(uint32(n)>>(uint(J)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = q<<(uint(I)%32) | int32(uint32(p)>>(uint(J)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = o<<(uint(I)%32) | int32(uint32(q)>>(uint(J)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+208)) = n<<(uint(I)%32) | int32(uint32(o)>>(uint(J)%32)) ^ k
	if uint32(l1) < 193 {
		L = aw
		goto a
	}
	ak = 19
	al = 13
	*(*int32)(unsafe.Add(a, uint32(l2)+268)) = e<<(uint(ak)%32) | int32(uint32(k)>>(uint(al)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+264)) = d<<(uint(ak)%32) | int32(uint32(e)>>(uint(al)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+260)) = l<<(uint(ak)%32) | int32(uint32(d)>>(uint(al)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+256)) = k<<(uint(ak)%32) | int32(uint32(l)>>(uint(al)%32)) ^ z
	am = 31
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+252)) = u ^ (ao<<(uint(am)%32) | int32(uint32(z)>>(uint(an)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+248)) = w ^ (ap<<(uint(am)%32) | int32(uint32(x)>>(uint(an)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+244)) = v ^ (ar<<(uint(am)%32) | int32(uint32(y)>>(uint(an)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = t ^ (aq<<(uint(am)%32) | int32(uint32(A)>>(uint(an)%32)))
	L = aw
a:
	return L
d:
	d = au
	aB = 0
	e = av
	aC = aG
	goto c
}
func Fn17449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, aZ, a0, aw, g, y, e, z, a1, ax, ay, a2, az, aA, aP, a3 int32
	var A, c, a4, f, a5, a6, a7, o, d, k, l, aB, B, a8, a9, ba int32
	var bb, p, aC, aQ, C, bc, bd, be, bf, q, D, bg, bh, E, bi, bj int32
	var bk, bl, r, F, bm, G, h, b, bn, i, bo, j, bp, bq, aD, H int32
	var br, bs, bt, bu, aE, aR, bv, bw, I, bx, by, bz, bA, J, K, bB int32
	var bC, bD, bE, L, bF, bG, N, bH, bI, bJ, bK, aF, bL, O, bM, bN int32
	var bO, bP, aG, aS, P, bQ, bR, bS, bT, Q, bU, bV, R, bW, bX, bY int32
	var bZ, S, b0, T, b1, b2, b3, b4, aH, U, b5, b6, b7, b8, aI, aT int32
	var b9, ca, V, cb, cc, cd, ce, W, X, cf, cg, ch, ci, Y, cj, ck int32
	var Z, cl, cm, cn, co, aJ, cp, aa, cq, cr, cs, ct, aK, aU, ab, cu int32
	var cv, cw, cx, ac, cy, cz, ad, cA, cB, cC, cD, ae, cE, af, cF, cG int32
	var cH, cI, aL, ag, cJ, cK, cL, cM, aM, aV, cN, cO, ah, cP, cQ, cR int32
	var cS, ai, aj, cT, cU, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2, aN int32
	var c3, am, c4, c5, c6, c7, aO, aW, an, c8, c9, da, db, ao, dc, dd int32
	var ap, de, df, dg, dh, aq, ar, di, dj, dk, dl, s, n, dm, dn, do int32
	var as, dp, dq, dr, ds, t, u, dt, du, dv, aX, at, dw, dx, dy, dz int32
	var v, w, dA, dB, dC, au, dD, dE, dF, dG, x, av, dH, dI, dJ int32
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 16
	y = -16711936
	e = 8
	z = int32(uint32((aw^base.I32_rotr(aw, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(aw, e)
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = int32(uint32((ax^base.I32_rotr(ax, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(ax, e)
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(uint32((aA^base.I32_rotr(aA, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(aA, e)
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = aP ^ (ay ^ a3 ^ z)
	c = 255
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	f = 24
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32)))+uint32(_consts[88]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A&c)+uint32(_consts[88]))))
	o = a4<<(uint(g)%32) | a5<<(uint(f)%32) | a6<<(uint(e)%32) | a7
	d = 2
	k = 10
	l = 18
	aB = int32(uint32((az^base.I32_rotr(az, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(az, e) ^ base.I32_rotl(o, d) ^ base.I32_rotl(o, k) ^ base.I32_rotl(o, l) ^ base.I32_rotl(o, f) ^ o
	B = ay ^ a2 ^ z ^ aB
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32)))+uint32(_consts[88]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B&c)+uint32(_consts[88]))))
	p = a8<<(uint(g)%32) | a9<<(uint(f)%32) | ba<<(uint(e)%32) | bb
	aC = base.I32_rotl(p, d) ^ base.I32_rotl(p, k) ^ base.I32_rotl(p, l) ^ base.I32_rotl(p, f) ^ aP ^ p
	aQ = aC ^ aB
	C = z ^ a1 ^ aQ
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32)))+uint32(_consts[88]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C&c)+uint32(_consts[88]))))
	q = bc<<(uint(g)%32) | bd<<(uint(f)%32) | be<<(uint(e)%32) | bf
	D = base.I32_rotl(q, d) ^ base.I32_rotl(q, k) ^ base.I32_rotl(q, l) ^ base.I32_rotl(q, f) ^ ay ^ q
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E = aQ ^ bh ^ D
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32)))+uint32(_consts[88]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E&c)+uint32(_consts[88]))))
	r = bi<<(uint(g)%32) | bj<<(uint(f)%32) | bk<<(uint(e)%32) | bl
	F = base.I32_rotl(r, d) ^ base.I32_rotl(r, k) ^ base.I32_rotl(r, l) ^ base.I32_rotl(r, f) ^ z ^ r
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = D ^ bm ^ F ^ aC
	h = 22
	b = 1020
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&b)+uint32(_consts[89])))
	i = 14
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[90])))
	j = 6
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bq = *(*int32)(unsafe.Add(a, uint32(G&c<<(uint(d)%32))+uint32(_consts[92])))
	aD = bn ^ bo ^ bp ^ bq ^ aB
	H = D ^ bg ^ F ^ aD
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bu = *(*int32)(unsafe.Add(a, uint32(H&c<<(uint(d)%32))+uint32(_consts[92])))
	aE = br ^ bs ^ bt ^ bu ^ aC
	aR = aE ^ aD
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = bw ^ F ^ aR
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&b)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bA = *(*int32)(unsafe.Add(a, uint32(I&c<<(uint(d)%32))+uint32(_consts[92])))
	J = bx ^ by ^ bz ^ bA ^ D
	K = aR ^ bv ^ J
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bE = *(*int32)(unsafe.Add(a, uint32(K&c<<(uint(d)%32))+uint32(_consts[92])))
	L = bB ^ bC ^ bD ^ bE ^ F
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	N = J ^ bG ^ L ^ aE
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bK = *(*int32)(unsafe.Add(a, uint32(N&c<<(uint(d)%32))+uint32(_consts[92])))
	aF = bH ^ bI ^ bJ ^ bK ^ aD
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	O = aF ^ (J ^ bL ^ L)
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bP = *(*int32)(unsafe.Add(a, uint32(O&c<<(uint(d)%32))+uint32(_consts[92])))
	aG = bM ^ bN ^ bO ^ bP ^ aE
	aS = aG ^ aF
	P = L ^ bF ^ aS
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bT = *(*int32)(unsafe.Add(a, uint32(P&c<<(uint(d)%32))+uint32(_consts[92])))
	Q = bQ ^ bR ^ bS ^ bT ^ J
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	R = bV ^ aS ^ Q
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bZ = *(*int32)(unsafe.Add(a, uint32(R&c<<(uint(d)%32))+uint32(_consts[92])))
	S = bW ^ bX ^ bY ^ bZ ^ L
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	T = Q ^ b0 ^ S ^ aG
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&b)+uint32(_consts[89])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(i)%32))&b)+uint32(_consts[90])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(j)%32))&b)+uint32(_consts[91])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T&c<<(uint(d)%32))+uint32(_consts[92])))
	aH = b1 ^ b2 ^ b3 ^ b4 ^ aF
	U = Q ^ bU ^ S ^ aH
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&b)+uint32(_consts[89])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(i)%32))&b)+uint32(_consts[90])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(j)%32))&b)+uint32(_consts[91])))
	b8 = *(*int32)(unsafe.Add(a, uint32(U&c<<(uint(d)%32))+uint32(_consts[92])))
	aI = b5 ^ b6 ^ b7 ^ b8 ^ aG
	aT = aI ^ aH
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	V = ca ^ S ^ aT
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(j)%32))&b)+uint32(_consts[91])))
	ce = *(*int32)(unsafe.Add(a, uint32(V&c<<(uint(d)%32))+uint32(_consts[92])))
	W = cb ^ cc ^ cd ^ ce ^ Q
	X = aT ^ b9 ^ W
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(i)%32))&b)+uint32(_consts[90])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(j)%32))&b)+uint32(_consts[91])))
	ci = *(*int32)(unsafe.Add(a, uint32(X&c<<(uint(d)%32))+uint32(_consts[92])))
	Y = cf ^ cg ^ ch ^ ci ^ S
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	Z = W ^ ck ^ Y ^ aI
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(j)%32))&b)+uint32(_consts[91])))
	co = *(*int32)(unsafe.Add(a, uint32(Z&c<<(uint(d)%32))+uint32(_consts[92])))
	aJ = cl ^ cm ^ cn ^ co ^ aH
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	aa = aJ ^ (W ^ cp ^ Y)
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(j)%32))&b)+uint32(_consts[91])))
	ct = *(*int32)(unsafe.Add(a, uint32(aa&c<<(uint(d)%32))+uint32(_consts[92])))
	aK = cq ^ cr ^ cs ^ ct ^ aI
	aU = aK ^ aJ
	ab = Y ^ cj ^ aU
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cx = *(*int32)(unsafe.Add(a, uint32(ab&c<<(uint(d)%32))+uint32(_consts[92])))
	ac = cu ^ cv ^ cw ^ cx ^ W
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	ad = cz ^ aU ^ ac
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cD = *(*int32)(unsafe.Add(a, uint32(ad&c<<(uint(d)%32))+uint32(_consts[92])))
	ae = cA ^ cB ^ cC ^ cD ^ Y
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	af = ac ^ cE ^ ae ^ aK
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cI = *(*int32)(unsafe.Add(a, uint32(af&c<<(uint(d)%32))+uint32(_consts[92])))
	aL = cF ^ cG ^ cH ^ cI ^ aJ
	ag = ac ^ cy ^ ae ^ aL
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag&c<<(uint(d)%32))+uint32(_consts[92])))
	aM = cJ ^ cK ^ cL ^ cM ^ aK
	aV = aM ^ aL
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	ah = cO ^ ae ^ aV
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cS = *(*int32)(unsafe.Add(a, uint32(ah&c<<(uint(d)%32))+uint32(_consts[92])))
	ai = cP ^ cQ ^ cR ^ cS ^ ac
	aj = aV ^ cN ^ ai
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj&c<<(uint(d)%32))+uint32(_consts[92])))
	ak = cT ^ cU ^ cV ^ cW ^ ae
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	al = ai ^ cY ^ ak ^ aM
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[89])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[90])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[91])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al&c<<(uint(d)%32))+uint32(_consts[92])))
	aN = cZ ^ c0 ^ c1 ^ c2 ^ aL
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	am = aN ^ (ai ^ c3 ^ ak)
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[89])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[90])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[91])))
	c7 = *(*int32)(unsafe.Add(a, uint32(am&c<<(uint(d)%32))+uint32(_consts[92])))
	aO = c4 ^ c5 ^ c6 ^ c7 ^ aM
	aW = aO ^ aN
	an = ak ^ cX ^ aW
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[89])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[90])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[91])))
	db = *(*int32)(unsafe.Add(a, uint32(an&c<<(uint(d)%32))+uint32(_consts[92])))
	ao = c8 ^ c9 ^ da ^ db ^ ai
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	ap = dd ^ aW ^ ao
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[89])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[90])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[91])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap&c<<(uint(d)%32))+uint32(_consts[92])))
	aq = de ^ df ^ dg ^ dh ^ ak
	ar = ao ^ dc ^ aq ^ aO
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(f)%32)))+uint32(_consts[88]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ar&c)+uint32(_consts[88]))))
	s = di<<(uint(g)%32) | dj<<(uint(f)%32) | dk<<(uint(e)%32) | dl
	n = base.I32_rotl(s, d) ^ base.I32_rotl(s, k) ^ base.I32_rotl(s, l) ^ base.I32_rotl(s, f) ^ aN ^ s
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(n)
	dm = int32(uint32(n) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(dm)
	dn = int32(uint32(n) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(dn)
	do = int32(uint32(n) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(do)
	as = ao ^ a0 ^ aq ^ n
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(f)%32)))+uint32(_consts[88]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(as&c)+uint32(_consts[88]))))
	t = dp<<(uint(g)%32) | dq<<(uint(f)%32) | dr<<(uint(e)%32) | ds
	u = base.I32_rotl(t, d) ^ base.I32_rotl(t, k) ^ base.I32_rotl(t, l) ^ base.I32_rotl(t, f) ^ aO ^ t
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(u)
	dt = int32(uint32(u) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(dt)
	du = int32(uint32(u) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(du)
	dv = int32(uint32(u) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(dv)
	aX = u ^ n
	at = aX ^ (aq ^ aZ)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(f)%32)))+uint32(_consts[88]))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(at&c)+uint32(_consts[88]))))
	v = dw<<(uint(g)%32) | dx<<(uint(f)%32) | dy<<(uint(e)%32) | dz
	w = base.I32_rotl(v, d) ^ base.I32_rotl(v, k) ^ base.I32_rotl(v, l) ^ base.I32_rotl(v, f) ^ ao ^ v
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(w)
	dA = int32(uint32(w) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(dA)
	dB = int32(uint32(w) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(dB)
	dC = int32(uint32(w) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(dC)
	au = aX ^ aY ^ w
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(f)%32)))+uint32(_consts[88]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(au&c)+uint32(_consts[88]))))
	x = dD<<(uint(g)%32) | dE<<(uint(f)%32) | dF<<(uint(e)%32) | dG
	av = base.I32_rotl(x, d) ^ base.I32_rotl(x, k) ^ base.I32_rotl(x, l) ^ base.I32_rotl(x, f) ^ aq ^ x
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(av)
	dH = int32(uint32(av) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(dH)
	dI = int32(uint32(av) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(dI)
	dJ = int32(uint32(av) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dJ)
	return
}
func Fn17450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, aZ, a0, aw, g, y, e, z, a1, ax, ay, a2, az, aA, aP, a3 int32
	var A, c, a4, f, a5, a6, a7, o, d, k, l, aB, B, a8, a9, ba int32
	var bb, p, aC, aQ, C, bc, bd, be, bf, q, D, bg, bh, E, bi, bj int32
	var bk, bl, r, F, bm, G, h, b, bn, i, bo, j, bp, bq, aD, H int32
	var br, bs, bt, bu, aE, aR, bv, bw, I, bx, by, bz, bA, J, K, bB int32
	var bC, bD, bE, L, bF, bG, N, bH, bI, bJ, bK, aF, bL, O, bM, bN int32
	var bO, bP, aG, aS, P, bQ, bR, bS, bT, Q, bU, bV, R, bW, bX, bY int32
	var bZ, S, b0, T, b1, b2, b3, b4, aH, U, b5, b6, b7, b8, aI, aT int32
	var b9, ca, V, cb, cc, cd, ce, W, X, cf, cg, ch, ci, Y, cj, ck int32
	var Z, cl, cm, cn, co, aJ, cp, aa, cq, cr, cs, ct, aK, aU, ab, cu int32
	var cv, cw, cx, ac, cy, cz, ad, cA, cB, cC, cD, ae, cE, af, cF, cG int32
	var cH, cI, aL, ag, cJ, cK, cL, cM, aM, aV, cN, cO, ah, cP, cQ, cR int32
	var cS, ai, aj, cT, cU, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2, aN int32
	var c3, am, c4, c5, c6, c7, aO, aW, an, c8, c9, da, db, ao, dc, dd int32
	var ap, de, df, dg, dh, aq, ar, di, dj, dk, dl, s, n, dm, dn, do int32
	var as, dp, dq, dr, ds, t, u, dt, du, dv, aX, at, dw, dx, dy, dz int32
	var v, w, dA, dB, dC, au, dD, dE, dF, dG, x, av, dH, dI, dJ int32
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 16
	y = -16711936
	e = 8
	z = int32(uint32((aw^base.I32_rotr(aw, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(aw, e)
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = int32(uint32((ax^base.I32_rotr(ax, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(ax, e)
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(uint32((aA^base.I32_rotr(aA, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(aA, e)
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	A = aP ^ (ay ^ a3 ^ z)
	c = 255
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	f = 24
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32)))+uint32(_consts[88]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A&c)+uint32(_consts[88]))))
	o = a4<<(uint(g)%32) | a5<<(uint(f)%32) | a6<<(uint(e)%32) | a7
	d = 2
	k = 10
	l = 18
	aB = int32(uint32((az^base.I32_rotr(az, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(az, e) ^ base.I32_rotl(o, d) ^ base.I32_rotl(o, k) ^ base.I32_rotl(o, l) ^ base.I32_rotl(o, f) ^ o
	B = ay ^ a2 ^ z ^ aB
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32)))+uint32(_consts[88]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B&c)+uint32(_consts[88]))))
	p = a8<<(uint(g)%32) | a9<<(uint(f)%32) | ba<<(uint(e)%32) | bb
	aC = base.I32_rotl(p, d) ^ base.I32_rotl(p, k) ^ base.I32_rotl(p, l) ^ base.I32_rotl(p, f) ^ aP ^ p
	aQ = aC ^ aB
	C = z ^ a1 ^ aQ
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32)))+uint32(_consts[88]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C&c)+uint32(_consts[88]))))
	q = bc<<(uint(g)%32) | bd<<(uint(f)%32) | be<<(uint(e)%32) | bf
	D = base.I32_rotl(q, d) ^ base.I32_rotl(q, k) ^ base.I32_rotl(q, l) ^ base.I32_rotl(q, f) ^ ay ^ q
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	E = aQ ^ bh ^ D
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32)))+uint32(_consts[88]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E&c)+uint32(_consts[88]))))
	r = bi<<(uint(g)%32) | bj<<(uint(f)%32) | bk<<(uint(e)%32) | bl
	F = base.I32_rotl(r, d) ^ base.I32_rotl(r, k) ^ base.I32_rotl(r, l) ^ base.I32_rotl(r, f) ^ z ^ r
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	G = D ^ bm ^ F ^ aC
	h = 22
	b = 1020
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&b)+uint32(_consts[89])))
	i = 14
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[90])))
	j = 6
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bq = *(*int32)(unsafe.Add(a, uint32(G&c<<(uint(d)%32))+uint32(_consts[92])))
	aD = bn ^ bo ^ bp ^ bq ^ aB
	H = D ^ bg ^ F ^ aD
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bu = *(*int32)(unsafe.Add(a, uint32(H&c<<(uint(d)%32))+uint32(_consts[92])))
	aE = br ^ bs ^ bt ^ bu ^ aC
	aR = aE ^ aD
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	I = bw ^ F ^ aR
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&b)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bA = *(*int32)(unsafe.Add(a, uint32(I&c<<(uint(d)%32))+uint32(_consts[92])))
	J = bx ^ by ^ bz ^ bA ^ D
	K = aR ^ bv ^ J
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bE = *(*int32)(unsafe.Add(a, uint32(K&c<<(uint(d)%32))+uint32(_consts[92])))
	L = bB ^ bC ^ bD ^ bE ^ F
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	N = J ^ bG ^ L ^ aE
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bK = *(*int32)(unsafe.Add(a, uint32(N&c<<(uint(d)%32))+uint32(_consts[92])))
	aF = bH ^ bI ^ bJ ^ bK ^ aD
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	O = aF ^ (J ^ bL ^ L)
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bP = *(*int32)(unsafe.Add(a, uint32(O&c<<(uint(d)%32))+uint32(_consts[92])))
	aG = bM ^ bN ^ bO ^ bP ^ aE
	aS = aG ^ aF
	P = L ^ bF ^ aS
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bT = *(*int32)(unsafe.Add(a, uint32(P&c<<(uint(d)%32))+uint32(_consts[92])))
	Q = bQ ^ bR ^ bS ^ bT ^ J
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	R = bV ^ aS ^ Q
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&b)+uint32(_consts[89])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[90])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[91])))
	bZ = *(*int32)(unsafe.Add(a, uint32(R&c<<(uint(d)%32))+uint32(_consts[92])))
	S = bW ^ bX ^ bY ^ bZ ^ L
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	T = Q ^ b0 ^ S ^ aG
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&b)+uint32(_consts[89])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(i)%32))&b)+uint32(_consts[90])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(j)%32))&b)+uint32(_consts[91])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T&c<<(uint(d)%32))+uint32(_consts[92])))
	aH = b1 ^ b2 ^ b3 ^ b4 ^ aF
	U = Q ^ bU ^ S ^ aH
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&b)+uint32(_consts[89])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(i)%32))&b)+uint32(_consts[90])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(j)%32))&b)+uint32(_consts[91])))
	b8 = *(*int32)(unsafe.Add(a, uint32(U&c<<(uint(d)%32))+uint32(_consts[92])))
	aI = b5 ^ b6 ^ b7 ^ b8 ^ aG
	aT = aI ^ aH
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	V = ca ^ S ^ aT
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(j)%32))&b)+uint32(_consts[91])))
	ce = *(*int32)(unsafe.Add(a, uint32(V&c<<(uint(d)%32))+uint32(_consts[92])))
	W = cb ^ cc ^ cd ^ ce ^ Q
	X = aT ^ b9 ^ W
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(i)%32))&b)+uint32(_consts[90])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(j)%32))&b)+uint32(_consts[91])))
	ci = *(*int32)(unsafe.Add(a, uint32(X&c<<(uint(d)%32))+uint32(_consts[92])))
	Y = cf ^ cg ^ ch ^ ci ^ S
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	Z = W ^ ck ^ Y ^ aI
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(j)%32))&b)+uint32(_consts[91])))
	co = *(*int32)(unsafe.Add(a, uint32(Z&c<<(uint(d)%32))+uint32(_consts[92])))
	aJ = cl ^ cm ^ cn ^ co ^ aH
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	aa = aJ ^ (W ^ cp ^ Y)
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(j)%32))&b)+uint32(_consts[91])))
	ct = *(*int32)(unsafe.Add(a, uint32(aa&c<<(uint(d)%32))+uint32(_consts[92])))
	aK = cq ^ cr ^ cs ^ ct ^ aI
	aU = aK ^ aJ
	ab = Y ^ cj ^ aU
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cx = *(*int32)(unsafe.Add(a, uint32(ab&c<<(uint(d)%32))+uint32(_consts[92])))
	ac = cu ^ cv ^ cw ^ cx ^ W
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	ad = cz ^ aU ^ ac
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cD = *(*int32)(unsafe.Add(a, uint32(ad&c<<(uint(d)%32))+uint32(_consts[92])))
	ae = cA ^ cB ^ cC ^ cD ^ Y
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	af = ac ^ cE ^ ae ^ aK
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cI = *(*int32)(unsafe.Add(a, uint32(af&c<<(uint(d)%32))+uint32(_consts[92])))
	aL = cF ^ cG ^ cH ^ cI ^ aJ
	ag = ac ^ cy ^ ae ^ aL
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag&c<<(uint(d)%32))+uint32(_consts[92])))
	aM = cJ ^ cK ^ cL ^ cM ^ aK
	aV = aM ^ aL
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ah = cO ^ ae ^ aV
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cS = *(*int32)(unsafe.Add(a, uint32(ah&c<<(uint(d)%32))+uint32(_consts[92])))
	ai = cP ^ cQ ^ cR ^ cS ^ ac
	aj = aV ^ cN ^ ai
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[89])))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[90])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[91])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj&c<<(uint(d)%32))+uint32(_consts[92])))
	ak = cT ^ cU ^ cV ^ cW ^ ae
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	al = ai ^ cY ^ ak ^ aM
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[89])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[90])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[91])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al&c<<(uint(d)%32))+uint32(_consts[92])))
	aN = cZ ^ c0 ^ c1 ^ c2 ^ aL
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	am = aN ^ (ai ^ c3 ^ ak)
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[89])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[90])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[91])))
	c7 = *(*int32)(unsafe.Add(a, uint32(am&c<<(uint(d)%32))+uint32(_consts[92])))
	aO = c4 ^ c5 ^ c6 ^ c7 ^ aM
	aW = aO ^ aN
	an = ak ^ cX ^ aW
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[89])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[90])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[91])))
	db = *(*int32)(unsafe.Add(a, uint32(an&c<<(uint(d)%32))+uint32(_consts[92])))
	ao = c8 ^ c9 ^ da ^ db ^ ai
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ap = dd ^ aW ^ ao
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[89])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[90])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[91])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap&c<<(uint(d)%32))+uint32(_consts[92])))
	aq = de ^ df ^ dg ^ dh ^ ak
	ar = ao ^ dc ^ aq ^ aO
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(f)%32)))+uint32(_consts[88]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ar&c)+uint32(_consts[88]))))
	s = di<<(uint(g)%32) | dj<<(uint(f)%32) | dk<<(uint(e)%32) | dl
	n = base.I32_rotl(s, d) ^ base.I32_rotl(s, k) ^ base.I32_rotl(s, l) ^ base.I32_rotl(s, f) ^ aN ^ s
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(n)
	dm = int32(uint32(n) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(dm)
	dn = int32(uint32(n) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(dn)
	do = int32(uint32(n) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(do)
	as = ao ^ a0 ^ aq ^ n
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(f)%32)))+uint32(_consts[88]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(as&c)+uint32(_consts[88]))))
	t = dp<<(uint(g)%32) | dq<<(uint(f)%32) | dr<<(uint(e)%32) | ds
	u = base.I32_rotl(t, d) ^ base.I32_rotl(t, k) ^ base.I32_rotl(t, l) ^ base.I32_rotl(t, f) ^ aO ^ t
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(u)
	dt = int32(uint32(u) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(dt)
	du = int32(uint32(u) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(du)
	dv = int32(uint32(u) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(dv)
	aX = u ^ n
	at = aX ^ (aq ^ aZ)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(f)%32)))+uint32(_consts[88]))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(at&c)+uint32(_consts[88]))))
	v = dw<<(uint(g)%32) | dx<<(uint(f)%32) | dy<<(uint(e)%32) | dz
	w = base.I32_rotl(v, d) ^ base.I32_rotl(v, k) ^ base.I32_rotl(v, l) ^ base.I32_rotl(v, f) ^ ao ^ v
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(w)
	dA = int32(uint32(w) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(dA)
	dB = int32(uint32(w) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(dB)
	dC = int32(uint32(w) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(dC)
	au = aX ^ aY ^ w
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[88]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(f)%32)))+uint32(_consts[88]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(e)%32))&c)+uint32(_consts[88]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(au&c)+uint32(_consts[88]))))
	x = dD<<(uint(g)%32) | dE<<(uint(f)%32) | dF<<(uint(e)%32) | dG
	av = base.I32_rotl(x, d) ^ base.I32_rotl(x, k) ^ base.I32_rotl(x, l) ^ base.I32_rotl(x, f) ^ aq ^ x
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(av)
	dH = int32(uint32(av) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(dH)
	dI = int32(uint32(av) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(dI)
	dJ = int32(uint32(av) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dJ)
	return
}
func Fn18525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, tM, aK, tN, tO, tP, tQ, tR, lt, tS, tT, tU, tV, tW, tX, tY int32
	var lu, tZ, t0, t1, t2, t3, t4, t5, t6, lv, t7, t8, t9, ua, ub, lw int32
	var uc, ud, aR, ue, uf, ug, lx, uh, ui, uj, uk, ul, um, un, uo, up int32
	var ly, lz, uq, ur, us, aS, ut, lA, lB, bG, uu, b, bH, uv, uw, ux int32
	var uy, uz, bI, uA, uB, lC, uC, uD, uE, uF, uG, uH, uI, uJ, I, uK int32
	var uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, lD, uW, uX, uY, uZ int32
	var u0, u1, lE, u2, u3, u4, u5, u6, u7, u8, u9, va, vb, lF, vc, vd int32
	var ve, vf, vg, vh, lG, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, lH int32
	var vs, vt, vu, vv, vw, vx, vy, vz, lI, aT, bJ, vA, vB, vC, vD, aU int32
	var aV, lJ, aW, lK, lL, lM, lN, vE, vF, vG, vH, aX, aY, aZ, lO, lP int32
	var vI, vJ, vK, a0, vL, H, lQ, vM, vN, vO, bK, lR, lS, bL, bM, lT int32
	var lU, bN, lV, lW, lX, lY, lZ, bO, l4, l5, vP, X, a1, bP, a2, l6 int32
	var a3, l7, l8, l9, ma, mb, mc, md, me, bQ, mf, J, mg, mh, mi, mj int32
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, bR, K, mw, mx int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, a4 int32
	var a5, bS, mN, a6, mO, mP, mQ, mR, mS, mT, mU, mV, bT, vQ, Y, mW int32
	var a7, bU, a8, mX, a9, mY, mZ, m0, m1, m2, m3, m4, m5, bV, m6, L int32
	var m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var bW, N, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var nB, nC, nD, ba, bb, bX, nE, bc, nF, nG, nH, nI, nJ, nK, nL, aL int32
	var bd, be, nM, vR, nN, nO, ac, nP, bf, bY, nQ, nR, aN, vS, bg, vT int32
	var nS, bZ, nT, nU, vU, Z, bh, b0, bi, nV, bj, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, b1, n4, O, n5, n6, n7, n8, n9, oa, ob, oc, od, oe int32
	var of, og, oh, oi, oj, ok, b2, P, ol, om, on, oo, op, oq, or, os int32
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, bk, bl, b3, oC, bm, oD, oE int32
	var oF, oG, oH, oI, oJ, oK, b4, vV, aa, oL, bn, b5, bo, oM, bp, oN int32
	var oO, oP, oQ, oR, oS, oT, oU, b6, oV, Q, oW, oX, oY, oZ, o0, o1 int32
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, b7, R, pc, pd, pe, pf int32
	var pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, bq, br, b8 int32
	var pt, bs, pu, pv, pw, px, py, pz, pA, vW, pB, vX, vY, pC, pD, pE int32
	var aM, b9, ca, cb, vZ, v0, W, pF, bt, cc, bu, pG, bv, pH, pI, pJ int32
	var pK, pL, pM, pN, pO, bw, bx, pP, pQ, by, pR, pS, pT, pU, pV, pW int32
	var pX, cd, pY, S, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa int32
	var qb, qc, qd, qe, ce, T, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo int32
	var qp, qq, qr, qs, qt, qu, qv, bz, bA, cf, qw, bB, qx, qy, qz, qA int32
	var qB, qC, qD, qE, qF, qG, v1, aO, cg, qH, ch, v2, ad, ci, qI, qJ int32
	var qK, qL, cj, qM, bC, qN, aP, bD, qO, qP, qQ, qR, qS, qT, qU, qV int32
	var ck, v3, v4, v5, qW, v6, v7, v8, qX, qY, v9, wa, wb, U int32
	var wc, wd, we, wf, wg, wh, wi, wj, aI, qZ, ab, cl, q0, q1, q2, aJ int64
	var wk, wl, cm, q3, wm, wn, wo, wp, wq, wr, ws, wt, cn, q4, c, n int64
	var o, co, wu, ae, cp, q5, cq, af, cr, cs, ag, ct, cu, q6, cv, wv int64
	var cw, q7, cx, cy, cz, cA, cB, cC, cD, q8, cE, ww, cF, q9, cG, cH int64
	var cI, cJ, cK, cL, ra, cM, wx, cN, rb, cO, cP, cQ, cR, cS, cT, cU int64
	var rc, cV, rd, cW, cX, cY, cZ, c0, c1, c2, re, c3, rf, c4, c5, c6 int64
	var c7, c8, c9, rg, da, rh, db, dc, dd, de, df, ri, dg, rj, dh, rk int64
	var d, p, q, di, wy, ah, dj, rl, dk, ai, dl, dm, aj, dn, do, rm int64
	var dp, wz, dq, rn, dr, ds, dt, du, dv, dw, dx, ro, dy, wA, dz, rp int64
	var dA, dB, dC, dD, dE, dF, rq, dG, wB, dH, rr, dI, dJ, dK, dL, dM int64
	var dN, dO, rs, dP, rt, dQ, dR, dS, dT, dU, dV, dW, ru, dX, rv, dY int64
	var dZ, d0, d1, d2, d3, rw, d4, rx, d5, d6, d7, d8, d9, ry, ea, rz int64
	var wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR int64
	var eb, rA, e, r, s, ec, wS, ak, ed, rB, ee, al, ef, eg, am, eh int64
	var ei, rC, ej, wT, ek, rD, el, em, en, eo, ep, eq, er, rE, es, wU int64
	var et, rF, eu, ev, ew, ex, ey, ez, rG, eA, wV, eB, rH, eC, eD, eE int64
	var eF, eG, eH, eI, rI, eJ, rJ, eK, eL, eM, eN, eO, eP, eQ, rK, eR int64
	var rL, eS, eT, eU, eV, eW, eX, rM, eY, rN, eZ, e0, e1, e2, e3, rO int64
	var e4, rP, e5, rQ, f, t, u, e6, wW, an, e7, rR, e8, ao, e9, fa int64
	var ap, fb, fc, rS, fd, wX, fe, rT, ff, fg, fh, fi, fj, fk, fl, rU int64
	var fm, wY, fn, rV, fo, fp, fq, fr, fs, ft, rW, fu, wZ, fv, rX, fw int64
	var fx, fy, fz, fA, fB, fC, rY, fD, rZ, fE, fF, fG, fH, fI, fJ, fK int64
	var r0, fL, r1, fM, fN, fO, fP, fQ, fR, r2, fS, r3, fT, fU, fV, fW int64
	var fX, r4, fY, r5, w0, w1, w2, w3, w4, w5, w6, w7, fZ, bE, r6, w8 int64
	var w9, xa, xb, xc, xd, xe, xf, f0, r7, g, v, w, f1, xg, aq, f2 int64
	var r8, f3, ar, f4, f5, as, f6, f7, r9, f8, xh, f9, sa, ga, gb, gc int64
	var gd, ge, gf, gg, sb, gh, xi, gi, sc, gj, gk, gl, gm, gn, gp, sd int64
	var gq, xj, gr, se, gs, gt, gu, gv, gw, gx, gy, sf, gz, sg, gA, gB int64
	var gC, gD, gE, gF, gG, sh, gH, si, gI, gJ, gK, gL, gM, gN, sj, gO int64
	var sk, gP, gQ, gR, gS, gT, sl, gU, sm, gV, sn, h, x, y, gW, xk int64
	var at, gX, so, gY, au, gZ, g0, av, g1, g2, sp, g3, xl, g4, sq, g5 int64
	var g6, g7, g8, g9, ha, hb, sr, hc, xm, hd, ss, he, hf, hg, hh, hi int64
	var hj, st, hk, xn, hl, su, hm, hn, ho, hp, hq, hr, hs, sv, ht, sw int64
	var hu, hv, hw, hx, hy, hz, hA, sx, hB, sy, hC, hD, hE, hF, hG, hH int64
	var sz, hI, sA, hJ, hK, hL, hM, hN, sB, hO, sC, xo, xp, xq, xr, xs int64
	var xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, hP, sD, i, z, A int64
	var hQ, xE, aw, hR, sE, hS, ax, hT, hU, ay, hV, hW, sF, hX, xF, hY int64
	var sG, hZ, h0, h1, h2, h3, h4, h5, sH, h6, xG, h7, sI, h8, h9, ia int64
	var ib, ic, id, sJ, ie, xH, ig, sK, ih, ii, ij, ik, il, im, in, sL int64
	var io, sM, ip, iq, ir, is, it, iu, iv, sN, iw, sO, ix, iy, iz, iA int64
	var iB, iC, sP, iD, sQ, iE, iF, iG, iH, iI, sR, iJ, sS, iK, sT, j int64
	var B, C, iL, xI, az, iM, sU, iN, aA, iO, iP, aB, iQ, iR, sV, iS int64
	var xJ, iT, sW, iU, iV, iW, iX, iY, iZ, i0, sX, i1, xK, i2, sY, i3 int64
	var i4, i5, i6, i7, i8, sZ, i9, xL, ja, s0, jb, jc, jd, je, jf, jg int64
	var jh, s1, ji, s2, jj, jk, jl, jm, jn, jo, jp, s3, jq, s4, jr, js int64
	var jt, ju, jv, jw, s5, jx, s6, jy, jz, jA, jB, jC, s7, jD, s8, xM int64
	var xN, xO, xP, xQ, xR, xS, xT, s9, ta, tb, bF, aQ, tc, td, xU, xV int64
	var xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, jE int64
	var te, k, D, E, jF, yb, aC, jG, tf, jH, aD, jI, jJ, aE, jK, jL int64
	var tg, jM, yc, jN, th, jO, jP, jQ, jR, jS, jT, jU, ti, jV, yd, jW int64
	var tj, jX, jY, jZ, j0, j1, j2, tk, j3, ye, j4, tl, j5, j6, j7, j8 int64
	var j9, ka, kb, tm, kc, tn, kd, ke, kf, kg, kh, ki, kj, to, kk, tp int64
	var kl, km, kn, ko, kp, kq, tq, kr, tr, ks, kt, ku, kv, kw, ts, kx int64
	var tt, ky, tu, l, F, G, kz, yf, aF, kA, tv, kB, aG, kC, kD, aH int64
	var kE, kF, tw, kG, yg, kH, tx, kI, kJ, kK, kL, kM, kN, kO, ty, kP int64
	var yh, kQ, tz, kR, kS, kT, kU, kV, kW, tA, kX, yi, kY, tB, kZ, k0 int64
	var k1, k2, k3, k4, k5, tC, k6, tD, k7, k8, k9, la, lb, lc, ld, tE int64
	var le, tF, lf, lg, lh, li, lj, lk, tG, ll, tH, lm, ln, lo, lp, lq int64
	var tI, lr, tJ, yj, yk, yl, ym, yn, yo, yp, yq, tK, ls, tL, yr, ys int64
	var yt, yu, yv, yw, yx, yy, yz int64
	_ = vv
	V = 0
	tM = m.G0
	aK = tM - 16
	m.G0 = aK
	tN = Fn18526(m, l0, l3, aK+12)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	if tN == 0 {
		U = V
		goto c
	}
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if tP != 0 {
		goto g
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	lt = Fn15496(m, tQ, 8971914, tR)
	a = m.M
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = lt
	if lt != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1030, 8778077)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	Fn14961(m, 57, 150, 8971901, 0)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	U = V
c:
	m.G0 = aK + 16
	return U
a:
	return 0
g:
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if tW != 0 {
		goto h
	}
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	lu = Fn15034(m, tX, 9192297, tY)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = lu
	if lu != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1038, 8778077)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	Fn14961(m, 57, 129, 9192284, 0)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	U = V
	goto c
h:
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t3 != 0 {
		goto p
	}
q:
	Fn14959(m)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1044, 8778077)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	lv = 0
	Fn14961(m, 57, 131, lv, lv)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	U = V
	goto c
r:
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t8 != l2 {
		goto s
	}
t:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 3 <= uint32(uh) {
		goto u
	}
	ul = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 <= uint32(ul) {
		goto v
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ly) < uint32(lz<<3) {
		goto w
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ut
	lA = 2
	lB = lz << (uint(lA) % 32)
	bG = base.I32_div_u_s(ly, lB)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = lB * bG
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bG << (uint(lA) % 32)
	uu = m.G0
	b = uu - 1104
	m.G0 = b
	if l0 == aS {
		a0 = aS
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 4194303 < uint32(bH) {
		a0 = aS
		goto e
	}
	uv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uv != 0 {
		goto x
	}
	uy = Fn15744(m, bH, 1024, 8988498, 737)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	bI = uy
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bI
	if bI == 0 {
		goto z
	}
	uD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	uH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	uI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = Fn15015(m)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	uM = Fn15022(m, I, uL)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	if uM != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	uO = Fn15023(m, I, b+80, 4)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	if uO != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	uQ = Fn15023(m, I, b+80, 4)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	if uQ != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2
	uS = Fn15023(m, I, b+80, 4)
	a = m.M
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	if uS != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 3
	uU = Fn15023(m, I, b+80, 4)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	if uU != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uF
	lD = 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lD
	uW = Fn15023(m, I, b+80, lD)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	if uW != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 5
	uY = Fn15023(m, I, b+80, 4)
	a = m.M
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	if uY != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 6
	u0 = Fn15023(m, I, b+80, 4)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	if u0 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 7
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lE == 0 {
		goto i
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u3 = Fn15023(m, I, lE, u2)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if u3 != 1 {
		goto b
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u5 == 0 {
		goto i
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15844(m, u6, u7)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
i:
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u9
	va = Fn15023(m, I, b+80, 4)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	if va != 1 {
		goto b
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lF != 0 {
		goto A
	}
B:
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vf
	vg = Fn15023(m, I, b+80, 4)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	if vg != 1 {
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lG == 0 {
		goto j
	}
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	vj = Fn15023(m, I, lG, vi)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	if vj != 1 {
		goto b
	}
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vl == 0 {
		goto j
	}
	vm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	vn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15844(m, vm, vn)
	a = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
j:
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vp
	vq = Fn15023(m, I, b+80, 4)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	if vq != 1 {
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if lH != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 64
	vv = Fn15025(m, I, b, b+76)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
b:
	Fn15016(m, I)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	Fn15844(m, b - -64, 8)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if vz != 0 {
		goto E
	}
F:
	Fn15844(m, b+80, 1024)
	a = m.M
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	Fn15844(m, b, 72)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	a0 = 1
e:
	m.G0 = b + 1104
	if a0 == 0 {
		U = V
		goto c
	}
	vL = m.G0
	H = vL - 3072
	m.G0 = H
	lQ = 1
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if vM != lQ {
		goto G
	}
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if vN == 0 {
		ch = lQ
		goto k
	}
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = vO
	aI = 0
H:
	qZ = 0
	lR = base.B2i32(aI != qZ)
	lS = bK
	bL = bK
	bM = 0
	ab = qZ
I:
	if lS == 0 {
		goto J
	}
	cl = 0
	q0 = 1
	q1 = (ab | aI) & 4294967295
	q2 = ab + q0
	lT = base.I32_wrap_i64(ab)
	lU = bL
	bN = 0
	aJ = cl
K:
	lV = 1024
	base.MemoryFill(m, H+lV, int32(0), lV)
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	lX = lW - 1
	switch lX {
	case 0:
		goto l
	case 1:
		goto L
	default:
	}
m:
	cm = 0
	if q1 != cm {
		aL = 0
		fZ = cm
		goto n
	}
	lZ = 2
	if 1 < uint32(lX) {
		aL = lZ
		fZ = cm
		goto n
	}
	q3 = 1
	*(*int64)(unsafe.Add(a, uint32(H)+1072)) = q3
	bO = 1024
	l4 = 2048
	l5 = H + l4
	vP = m.G0
	X = vP - l4
	m.G0 = X
	base.MemoryCopy(m, X+bO, H+bO, bO)
	a1 = -1024
M:
	bP = 1024
	a2 = X + bP + a1
	l6 = a2 + bP
	wm = *(*int64)(unsafe.Add(a, uint32(l6)))
	a3 = H + a1
	wn = *(*int64)(unsafe.Add(a, uint32(a3+bP)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = wm ^ wn
	l7 = 1032
	l8 = a2 + l7
	wo = *(*int64)(unsafe.Add(a, uint32(l8)))
	wp = *(*int64)(unsafe.Add(a, uint32(a3+l7)))
	*(*int64)(unsafe.Add(a, uint32(l8))) = wo ^ wp
	l9 = 1040
	ma = a2 + l9
	wq = *(*int64)(unsafe.Add(a, uint32(ma)))
	wr = *(*int64)(unsafe.Add(a, uint32(a3+l9)))
	*(*int64)(unsafe.Add(a, uint32(ma))) = wq ^ wr
	mb = 1048
	mc = a2 + mb
	ws = *(*int64)(unsafe.Add(a, uint32(mc)))
	wt = *(*int64)(unsafe.Add(a, uint32(a3+mb)))
	*(*int64)(unsafe.Add(a, uint32(mc))) = ws ^ wt
	md = a1 + 32
	if md != 0 {
		a1 = md
		goto M
	}
	me = 1024
	base.MemoryCopy(m, X, X+me, me)
	bQ = 0
N:
	mf = 1024
	J = X + mf + bQ
	mg = J + 56
	cn = *(*int64)(unsafe.Add(a, uint32(mg)))
	mh = J + 24
	q4 = *(*int64)(unsafe.Add(a, uint32(mh)))
	c = 1
	n = 8589934590
	o = 4294967295
	co = cn + q4 + q4<<(uint(c)%64)&n*(cn&o)
	mi = J + 120
	wu = *(*int64)(unsafe.Add(a, uint32(mi)))
	ae = 32
	cp = base.I64_rotl(co^wu, ae)
	mj = J + 88
	q5 = *(*int64)(unsafe.Add(a, uint32(mj)))
	cq = cp + q5 + q5<<(uint(c)%64)&n*(cp&o)
	af = 40
	cr = base.I64_rotl(cq^cn, af)
	cs = cr + co + co<<(uint(c)%64)&n*(cr&o)
	ag = 48
	ct = base.I64_rotl(cs^cp, ag)
	mk = J + 40
	cu = *(*int64)(unsafe.Add(a, uint32(mk)))
	ml = J + 8
	q6 = *(*int64)(unsafe.Add(a, uint32(ml)))
	cv = cu + q6 + q6<<(uint(c)%64)&n*(cu&o)
	mm = J + 104
	wv = *(*int64)(unsafe.Add(a, uint32(mm)))
	cw = base.I64_rotl(cv^wv, ae)
	mn = J + 72
	q7 = *(*int64)(unsafe.Add(a, uint32(mn)))
	cx = cw + q7 + q7<<(uint(c)%64)&n*(cw&o)
	cy = base.I64_rotl(cx^cu, af)
	cz = cy + cv + cv<<(uint(c)%64)&n*(cy&o)
	cA = base.I64_rotl(cz^cw, ag)
	cB = cA + cx + cx<<(uint(c)%64)&n*(cA&o)
	cC = base.I64_rotl(cB^cy, c)
	mo = J + 32
	cD = *(*int64)(unsafe.Add(a, uint32(mo)))
	q8 = *(*int64)(unsafe.Add(a, uint32(J)))
	cE = cD + q8 + q8<<(uint(c)%64)&n*(cD&o)
	mp = J + 96
	ww = *(*int64)(unsafe.Add(a, uint32(mp)))
	cF = base.I64_rotl(cE^ww, ae)
	mq = J - -64
	q9 = *(*int64)(unsafe.Add(a, uint32(mq)))
	cG = cF + q9 + q9<<(uint(c)%64)&n*(cF&o)
	cH = base.I64_rotl(cG^cD, af)
	cI = cH + cE + cE<<(uint(c)%64)&n*(cH&o)
	cJ = cC + cI + cI<<(uint(c)%64)&n*(cC&o)
	cK = base.I64_rotl(ct^cJ, ae)
	mr = J + 48
	cL = *(*int64)(unsafe.Add(a, uint32(mr)))
	ms = J + 16
	ra = *(*int64)(unsafe.Add(a, uint32(ms)))
	cM = cL + ra + ra<<(uint(c)%64)&n*(cL&o)
	mt = J + 112
	wx = *(*int64)(unsafe.Add(a, uint32(mt)))
	cN = base.I64_rotl(cM^wx, ae)
	mu = J + 80
	rb = *(*int64)(unsafe.Add(a, uint32(mu)))
	cO = cN + rb + rb<<(uint(c)%64)&n*(cN&o)
	cP = base.I64_rotl(cO^cL, af)
	cQ = cP + cM + cM<<(uint(c)%64)&n*(cP&o)
	cR = base.I64_rotl(cQ^cN, ag)
	cS = cR + cO + cO<<(uint(c)%64)&n*(cR&o)
	cT = cK + cS + cS<<(uint(c)%64)&n*(cK&o)
	cU = base.I64_rotl(cT^cC, af)
	rc = cU + cJ + cJ<<(uint(c)%64)&n*(cU&o)
	*(*int64)(unsafe.Add(a, uint32(J))) = rc
	cV = base.I64_rotl(rc^cK, ag)
	*(*int64)(unsafe.Add(a, uint32(mi))) = cV
	rd = cV + cT + cT<<(uint(c)%64)&n*(cV&o)
	*(*int64)(unsafe.Add(a, uint32(mu))) = rd
	*(*int64)(unsafe.Add(a, uint32(mk))) = base.I64_rotl(cU^rd, c)
	cW = ct + cq + cq<<(uint(c)%64)&n*(ct&o)
	cX = base.I64_rotl(cS^cP, c)
	cY = cX + cz + cz<<(uint(c)%64)&n*(cX&o)
	cZ = base.I64_rotl(cI^cF, ag)
	c0 = base.I64_rotl(cY^cZ, ae)
	c1 = cW + c0 + c0<<(uint(c)%64)&n*(cW&o)
	c2 = base.I64_rotl(c1^cX, af)
	re = c2 + cY + cY<<(uint(c)%64)&n*(c2&o)
	c3 = base.I64_rotl(re^c0, ag)
	*(*int64)(unsafe.Add(a, uint32(mp))) = c3
	*(*int64)(unsafe.Add(a, uint32(ml))) = re
	rf = c3 + c1 + c1<<(uint(c)%64)&n*(c3&o)
	*(*int64)(unsafe.Add(a, uint32(mj))) = rf
	*(*int64)(unsafe.Add(a, uint32(mr))) = base.I64_rotl(rf^c2, c)
	c4 = base.I64_rotl(cW^cr, c)
	c5 = c4 + cQ + cQ<<(uint(c)%64)&n*(c4&o)
	c6 = base.I64_rotl(c5^cA, ae)
	c7 = cZ + cG + cG<<(uint(c)%64)&n*(cZ&o)
	c8 = c6 + c7 + c7<<(uint(c)%64)&n*(c6&o)
	c9 = base.I64_rotl(c8^c4, af)
	rg = c9 + c5 + c5<<(uint(c)%64)&n*(c9&o)
	da = base.I64_rotl(rg^c6, ag)
	*(*int64)(unsafe.Add(a, uint32(mm))) = da
	*(*int64)(unsafe.Add(a, uint32(ms))) = rg
	rh = da + c8 + c8<<(uint(c)%64)&n*(da&o)
	*(*int64)(unsafe.Add(a, uint32(mq))) = rh
	*(*int64)(unsafe.Add(a, uint32(mg))) = base.I64_rotl(rh^c9, c)
	db = base.I64_rotl(c7^cH, c)
	dc = cs + db + db<<(uint(c)%64)&n*(cs&o)
	dd = base.I64_rotl(dc^cR, ae)
	de = dd + cB + cB<<(uint(c)%64)&n*(dd&o)
	df = base.I64_rotl(de^db, af)
	ri = df + dc + dc<<(uint(c)%64)&n*(df&o)
	dg = base.I64_rotl(ri^dd, ag)
	*(*int64)(unsafe.Add(a, uint32(mt))) = dg
	*(*int64)(unsafe.Add(a, uint32(mh))) = ri
	rj = de + dg + de<<(uint(c)%64)&n*(dg&o)
	*(*int64)(unsafe.Add(a, uint32(mn))) = rj
	*(*int64)(unsafe.Add(a, uint32(mo))) = base.I64_rotl(df^rj, c)
	mv = bQ + 128
	if mv != mf {
		bQ = mv
		goto N
	}
	bR = 0
O:
	K = X + 1024 + bR
	mw = K + 392
	dh = *(*int64)(unsafe.Add(a, uint32(mw)))
	mx = K + 136
	rk = *(*int64)(unsafe.Add(a, uint32(mx)))
	d = 1
	p = 8589934590
	q = 4294967295
	di = dh + rk + rk<<(uint(d)%64)&p*(dh&q)
	my = K + 904
	wy = *(*int64)(unsafe.Add(a, uint32(my)))
	ah = 32
	dj = base.I64_rotl(di^wy, ah)
	mz = K + 648
	rl = *(*int64)(unsafe.Add(a, uint32(mz)))
	dk = dj + rl + rl<<(uint(d)%64)&p*(dj&q)
	ai = 40
	dl = base.I64_rotl(dk^dh, ai)
	dm = dl + di + di<<(uint(d)%64)&p*(dl&q)
	aj = 48
	dn = base.I64_rotl(dm^dj, aj)
	mA = K + 264
	do = *(*int64)(unsafe.Add(a, uint32(mA)))
	mB = K + 8
	rm = *(*int64)(unsafe.Add(a, uint32(mB)))
	dp = do + rm + rm<<(uint(d)%64)&p*(do&q)
	mC = K + 776
	wz = *(*int64)(unsafe.Add(a, uint32(mC)))
	dq = base.I64_rotl(dp^wz, ah)
	mD = K + 520
	rn = *(*int64)(unsafe.Add(a, uint32(mD)))
	dr = dq + rn + rn<<(uint(d)%64)&p*(dq&q)
	ds = base.I64_rotl(dr^do, ai)
	dt = ds + dp + dp<<(uint(d)%64)&p*(ds&q)
	du = base.I64_rotl(dt^dq, aj)
	dv = du + dr + dr<<(uint(d)%64)&p*(du&q)
	dw = base.I64_rotl(dv^ds, d)
	mE = K + 256
	dx = *(*int64)(unsafe.Add(a, uint32(mE)))
	ro = *(*int64)(unsafe.Add(a, uint32(K)))
	dy = dx + ro + ro<<(uint(d)%64)&p*(dx&q)
	mF = K + 768
	wA = *(*int64)(unsafe.Add(a, uint32(mF)))
	dz = base.I64_rotl(dy^wA, ah)
	mG = K + 512
	rp = *(*int64)(unsafe.Add(a, uint32(mG)))
	dA = dz + rp + rp<<(uint(d)%64)&p*(dz&q)
	dB = base.I64_rotl(dA^dx, ai)
	dC = dB + dy + dy<<(uint(d)%64)&p*(dB&q)
	dD = dw + dC + dC<<(uint(d)%64)&p*(dw&q)
	dE = base.I64_rotl(dn^dD, ah)
	mH = K + 384
	dF = *(*int64)(unsafe.Add(a, uint32(mH)))
	mI = 128
	mJ = K + mI
	rq = *(*int64)(unsafe.Add(a, uint32(mJ)))
	dG = dF + rq + rq<<(uint(d)%64)&p*(dF&q)
	mK = K + 896
	wB = *(*int64)(unsafe.Add(a, uint32(mK)))
	dH = base.I64_rotl(dG^wB, ah)
	mL = K + 640
	rr = *(*int64)(unsafe.Add(a, uint32(mL)))
	dI = dH + rr + rr<<(uint(d)%64)&p*(dH&q)
	dJ = base.I64_rotl(dI^dF, ai)
	dK = dJ + dG + dG<<(uint(d)%64)&p*(dJ&q)
	dL = base.I64_rotl(dK^dH, aj)
	dM = dL + dI + dI<<(uint(d)%64)&p*(dL&q)
	dN = dE + dM + dM<<(uint(d)%64)&p*(dE&q)
	dO = base.I64_rotl(dN^dw, ai)
	rs = dO + dD + dD<<(uint(d)%64)&p*(dO&q)
	*(*int64)(unsafe.Add(a, uint32(K))) = rs
	dP = base.I64_rotl(rs^dE, aj)
	*(*int64)(unsafe.Add(a, uint32(my))) = dP
	rt = dP + dN + dN<<(uint(d)%64)&p*(dP&q)
	*(*int64)(unsafe.Add(a, uint32(mL))) = rt
	*(*int64)(unsafe.Add(a, uint32(mA))) = base.I64_rotl(dO^rt, d)
	dQ = dn + dk + dk<<(uint(d)%64)&p*(dn&q)
	dR = base.I64_rotl(dM^dJ, d)
	dS = dR + dt + dt<<(uint(d)%64)&p*(dR&q)
	dT = base.I64_rotl(dC^dz, aj)
	dU = base.I64_rotl(dS^dT, ah)
	dV = dQ + dU + dU<<(uint(d)%64)&p*(dQ&q)
	dW = base.I64_rotl(dV^dR, ai)
	ru = dW + dS + dS<<(uint(d)%64)&p*(dW&q)
	dX = base.I64_rotl(ru^dU, aj)
	*(*int64)(unsafe.Add(a, uint32(mF))) = dX
	*(*int64)(unsafe.Add(a, uint32(mB))) = ru
	rv = dX + dV + dV<<(uint(d)%64)&p*(dX&q)
	*(*int64)(unsafe.Add(a, uint32(mz))) = rv
	*(*int64)(unsafe.Add(a, uint32(mH))) = base.I64_rotl(rv^dW, d)
	dY = base.I64_rotl(dQ^dl, d)
	dZ = dY + dK + dK<<(uint(d)%64)&p*(dY&q)
	d0 = base.I64_rotl(dZ^du, ah)
	d1 = dT + dA + dA<<(uint(d)%64)&p*(dT&q)
	d2 = d0 + d1 + d1<<(uint(d)%64)&p*(d0&q)
	d3 = base.I64_rotl(d2^dY, ai)
	rw = d3 + dZ + dZ<<(uint(d)%64)&p*(d3&q)
	d4 = base.I64_rotl(rw^d0, aj)
	*(*int64)(unsafe.Add(a, uint32(mC))) = d4
	*(*int64)(unsafe.Add(a, uint32(mJ))) = rw
	rx = d4 + d2 + d2<<(uint(d)%64)&p*(d4&q)
	*(*int64)(unsafe.Add(a, uint32(mG))) = rx
	*(*int64)(unsafe.Add(a, uint32(mw))) = base.I64_rotl(rx^d3, d)
	d5 = base.I64_rotl(d1^dB, d)
	d6 = dm + d5 + d5<<(uint(d)%64)&p*(dm&q)
	d7 = base.I64_rotl(d6^dL, ah)
	d8 = d7 + dv + dv<<(uint(d)%64)&p*(d7&q)
	d9 = base.I64_rotl(d8^d5, ai)
	ry = d9 + d6 + d6<<(uint(d)%64)&p*(d9&q)
	ea = base.I64_rotl(ry^d7, aj)
	*(*int64)(unsafe.Add(a, uint32(mK))) = ea
	*(*int64)(unsafe.Add(a, uint32(mx))) = ry
	rz = d8 + ea + d8<<(uint(d)%64)&p*(ea&q)
	*(*int64)(unsafe.Add(a, uint32(mD))) = rz
	*(*int64)(unsafe.Add(a, uint32(mE))) = base.I64_rotl(d9^rz, d)
	mM = bR + 16
	if mM != mI {
		bR = mM
		goto O
	}
	base.MemoryCopy(m, l5, X, int32(1024))
	a4 = -1024
P:
	a5 = a4 + l5
	bS = 1024
	mN = a5 + bS
	wC = *(*int64)(unsafe.Add(a, uint32(mN)))
	a6 = X + bS + a4
	wD = *(*int64)(unsafe.Add(a, uint32(a6+bS)))
	*(*int64)(unsafe.Add(a, uint32(mN))) = wC ^ wD
	mO = 1032
	mP = a5 + mO
	wE = *(*int64)(unsafe.Add(a, uint32(mP)))
	wF = *(*int64)(unsafe.Add(a, uint32(a6+mO)))
	*(*int64)(unsafe.Add(a, uint32(mP))) = wE ^ wF
	mQ = 1040
	mR = a5 + mQ
	wG = *(*int64)(unsafe.Add(a, uint32(mR)))
	wH = *(*int64)(unsafe.Add(a, uint32(a6+mQ)))
	*(*int64)(unsafe.Add(a, uint32(mR))) = wG ^ wH
	mS = 1048
	mT = a5 + mS
	wI = *(*int64)(unsafe.Add(a, uint32(mT)))
	wJ = *(*int64)(unsafe.Add(a, uint32(a6+mS)))
	*(*int64)(unsafe.Add(a, uint32(mT))) = wI ^ wJ
	mU = a4 + 32
	if mU != 0 {
		a4 = mU
		goto P
	}
	m.G0 = X + 2048
	mV = 2048
	bT = H + mV
	vQ = m.G0
	Y = vQ - mV
	m.G0 = Y
	mW = 1024
	base.MemoryCopy(m, Y+mW, bT, mW)
	a7 = -1024
Q:
	bU = 1024
	a8 = Y + bU + a7
	mX = a8 + bU
	wK = *(*int64)(unsafe.Add(a, uint32(mX)))
	a9 = H + a7
	wL = *(*int64)(unsafe.Add(a, uint32(a9+bU)))
	*(*int64)(unsafe.Add(a, uint32(mX))) = wK ^ wL
	mY = 1032
	mZ = a8 + mY
	wM = *(*int64)(unsafe.Add(a, uint32(mZ)))
	wN = *(*int64)(unsafe.Add(a, uint32(a9+mY)))
	*(*int64)(unsafe.Add(a, uint32(mZ))) = wM ^ wN
	m0 = 1040
	m1 = a8 + m0
	wO = *(*int64)(unsafe.Add(a, uint32(m1)))
	wP = *(*int64)(unsafe.Add(a, uint32(a9+m0)))
	*(*int64)(unsafe.Add(a, uint32(m1))) = wO ^ wP
	m2 = 1048
	m3 = a8 + m2
	wQ = *(*int64)(unsafe.Add(a, uint32(m3)))
	wR = *(*int64)(unsafe.Add(a, uint32(a9+m2)))
	*(*int64)(unsafe.Add(a, uint32(m3))) = wQ ^ wR
	m4 = a7 + 32
	if m4 != 0 {
		a7 = m4
		goto Q
	}
	m5 = 1024
	base.MemoryCopy(m, Y, Y+m5, m5)
	bV = 0
R:
	m6 = 1024
	L = Y + m6 + bV
	m7 = L + 56
	eb = *(*int64)(unsafe.Add(a, uint32(m7)))
	m8 = L + 24
	rA = *(*int64)(unsafe.Add(a, uint32(m8)))
	e = 1
	r = 8589934590
	s = 4294967295
	ec = eb + rA + rA<<(uint(e)%64)&r*(eb&s)
	m9 = L + 120
	wS = *(*int64)(unsafe.Add(a, uint32(m9)))
	ak = 32
	ed = base.I64_rotl(ec^wS, ak)
	na = L + 88
	rB = *(*int64)(unsafe.Add(a, uint32(na)))
	ee = ed + rB + rB<<(uint(e)%64)&r*(ed&s)
	al = 40
	ef = base.I64_rotl(ee^eb, al)
	eg = ef + ec + ec<<(uint(e)%64)&r*(ef&s)
	am = 48
	eh = base.I64_rotl(eg^ed, am)
	nb = L + 40
	ei = *(*int64)(unsafe.Add(a, uint32(nb)))
	nc = L + 8
	rC = *(*int64)(unsafe.Add(a, uint32(nc)))
	ej = ei + rC + rC<<(uint(e)%64)&r*(ei&s)
	nd = L + 104
	wT = *(*int64)(unsafe.Add(a, uint32(nd)))
	ek = base.I64_rotl(ej^wT, ak)
	ne = L + 72
	rD = *(*int64)(unsafe.Add(a, uint32(ne)))
	el = ek + rD + rD<<(uint(e)%64)&r*(ek&s)
	em = base.I64_rotl(el^ei, al)
	en = em + ej + ej<<(uint(e)%64)&r*(em&s)
	eo = base.I64_rotl(en^ek, am)
	ep = eo + el + el<<(uint(e)%64)&r*(eo&s)
	eq = base.I64_rotl(ep^em, e)
	nf = L + 32
	er = *(*int64)(unsafe.Add(a, uint32(nf)))
	rE = *(*int64)(unsafe.Add(a, uint32(L)))
	es = er + rE + rE<<(uint(e)%64)&r*(er&s)
	ng = L + 96
	wU = *(*int64)(unsafe.Add(a, uint32(ng)))
	et = base.I64_rotl(es^wU, ak)
	nh = L - -64
	rF = *(*int64)(unsafe.Add(a, uint32(nh)))
	eu = et + rF + rF<<(uint(e)%64)&r*(et&s)
	ev = base.I64_rotl(eu^er, al)
	ew = ev + es + es<<(uint(e)%64)&r*(ev&s)
	ex = eq + ew + ew<<(uint(e)%64)&r*(eq&s)
	ey = base.I64_rotl(eh^ex, ak)
	ni = L + 48
	ez = *(*int64)(unsafe.Add(a, uint32(ni)))
	nj = L + 16
	rG = *(*int64)(unsafe.Add(a, uint32(nj)))
	eA = ez + rG + rG<<(uint(e)%64)&r*(ez&s)
	nk = L + 112
	wV = *(*int64)(unsafe.Add(a, uint32(nk)))
	eB = base.I64_rotl(eA^wV, ak)
	nl = L + 80
	rH = *(*int64)(unsafe.Add(a, uint32(nl)))
	eC = eB + rH + rH<<(uint(e)%64)&r*(eB&s)
	eD = base.I64_rotl(eC^ez, al)
	eE = eD + eA + eA<<(uint(e)%64)&r*(eD&s)
	eF = base.I64_rotl(eE^eB, am)
	eG = eF + eC + eC<<(uint(e)%64)&r*(eF&s)
	eH = ey + eG + eG<<(uint(e)%64)&r*(ey&s)
	eI = base.I64_rotl(eH^eq, al)
	rI = eI + ex + ex<<(uint(e)%64)&r*(eI&s)
	*(*int64)(unsafe.Add(a, uint32(L))) = rI
	eJ = base.I64_rotl(rI^ey, am)
	*(*int64)(unsafe.Add(a, uint32(m9))) = eJ
	rJ = eJ + eH + eH<<(uint(e)%64)&r*(eJ&s)
	*(*int64)(unsafe.Add(a, uint32(nl))) = rJ
	*(*int64)(unsafe.Add(a, uint32(nb))) = base.I64_rotl(eI^rJ, e)
	eK = eh + ee + ee<<(uint(e)%64)&r*(eh&s)
	eL = base.I64_rotl(eG^eD, e)
	eM = eL + en + en<<(uint(e)%64)&r*(eL&s)
	eN = base.I64_rotl(ew^et, am)
	eO = base.I64_rotl(eM^eN, ak)
	eP = eK + eO + eO<<(uint(e)%64)&r*(eK&s)
	eQ = base.I64_rotl(eP^eL, al)
	rK = eQ + eM + eM<<(uint(e)%64)&r*(eQ&s)
	eR = base.I64_rotl(rK^eO, am)
	*(*int64)(unsafe.Add(a, uint32(ng))) = eR
	*(*int64)(unsafe.Add(a, uint32(nc))) = rK
	rL = eR + eP + eP<<(uint(e)%64)&r*(eR&s)
	*(*int64)(unsafe.Add(a, uint32(na))) = rL
	*(*int64)(unsafe.Add(a, uint32(ni))) = base.I64_rotl(rL^eQ, e)
	eS = base.I64_rotl(eK^ef, e)
	eT = eS + eE + eE<<(uint(e)%64)&r*(eS&s)
	eU = base.I64_rotl(eT^eo, ak)
	eV = eN + eu + eu<<(uint(e)%64)&r*(eN&s)
	eW = eU + eV + eV<<(uint(e)%64)&r*(eU&s)
	eX = base.I64_rotl(eW^eS, al)
	rM = eX + eT + eT<<(uint(e)%64)&r*(eX&s)
	eY = base.I64_rotl(rM^eU, am)
	*(*int64)(unsafe.Add(a, uint32(nd))) = eY
	*(*int64)(unsafe.Add(a, uint32(nj))) = rM
	rN = eY + eW + eW<<(uint(e)%64)&r*(eY&s)
	*(*int64)(unsafe.Add(a, uint32(nh))) = rN
	*(*int64)(unsafe.Add(a, uint32(m7))) = base.I64_rotl(rN^eX, e)
	eZ = base.I64_rotl(eV^ev, e)
	e0 = eg + eZ + eZ<<(uint(e)%64)&r*(eg&s)
	e1 = base.I64_rotl(e0^eF, ak)
	e2 = e1 + ep + ep<<(uint(e)%64)&r*(e1&s)
	e3 = base.I64_rotl(e2^eZ, al)
	rO = e3 + e0 + e0<<(uint(e)%64)&r*(e3&s)
	e4 = base.I64_rotl(rO^e1, am)
	*(*int64)(unsafe.Add(a, uint32(nk))) = e4
	*(*int64)(unsafe.Add(a, uint32(m8))) = rO
	rP = e2 + e4 + e2<<(uint(e)%64)&r*(e4&s)
	*(*int64)(unsafe.Add(a, uint32(ne))) = rP
	*(*int64)(unsafe.Add(a, uint32(nf))) = base.I64_rotl(e3^rP, e)
	nm = bV + 128
	if nm != m6 {
		bV = nm
		goto R
	}
	bW = 0
S:
	N = Y + 1024 + bW
	nn = N + 392
	e5 = *(*int64)(unsafe.Add(a, uint32(nn)))
	no = N + 136
	rQ = *(*int64)(unsafe.Add(a, uint32(no)))
	f = 1
	t = 8589934590
	u = 4294967295
	e6 = e5 + rQ + rQ<<(uint(f)%64)&t*(e5&u)
	np = N + 904
	wW = *(*int64)(unsafe.Add(a, uint32(np)))
	an = 32
	e7 = base.I64_rotl(e6^wW, an)
	nq = N + 648
	rR = *(*int64)(unsafe.Add(a, uint32(nq)))
	e8 = e7 + rR + rR<<(uint(f)%64)&t*(e7&u)
	ao = 40
	e9 = base.I64_rotl(e8^e5, ao)
	fa = e9 + e6 + e6<<(uint(f)%64)&t*(e9&u)
	ap = 48
	fb = base.I64_rotl(fa^e7, ap)
	nr = N + 264
	fc = *(*int64)(unsafe.Add(a, uint32(nr)))
	ns = N + 8
	rS = *(*int64)(unsafe.Add(a, uint32(ns)))
	fd = fc + rS + rS<<(uint(f)%64)&t*(fc&u)
	nt = N + 776
	wX = *(*int64)(unsafe.Add(a, uint32(nt)))
	fe = base.I64_rotl(fd^wX, an)
	nu = N + 520
	rT = *(*int64)(unsafe.Add(a, uint32(nu)))
	ff = fe + rT + rT<<(uint(f)%64)&t*(fe&u)
	fg = base.I64_rotl(ff^fc, ao)
	fh = fg + fd + fd<<(uint(f)%64)&t*(fg&u)
	fi = base.I64_rotl(fh^fe, ap)
	fj = fi + ff + ff<<(uint(f)%64)&t*(fi&u)
	fk = base.I64_rotl(fj^fg, f)
	nv = N + 256
	fl = *(*int64)(unsafe.Add(a, uint32(nv)))
	rU = *(*int64)(unsafe.Add(a, uint32(N)))
	fm = fl + rU + rU<<(uint(f)%64)&t*(fl&u)
	nw = N + 768
	wY = *(*int64)(unsafe.Add(a, uint32(nw)))
	fn = base.I64_rotl(fm^wY, an)
	nx = N + 512
	rV = *(*int64)(unsafe.Add(a, uint32(nx)))
	fo = fn + rV + rV<<(uint(f)%64)&t*(fn&u)
	fp = base.I64_rotl(fo^fl, ao)
	fq = fp + fm + fm<<(uint(f)%64)&t*(fp&u)
	fr = fk + fq + fq<<(uint(f)%64)&t*(fk&u)
	fs = base.I64_rotl(fb^fr, an)
	ny = N + 384
	ft = *(*int64)(unsafe.Add(a, uint32(ny)))
	nz = 128
	nA = N + nz
	rW = *(*int64)(unsafe.Add(a, uint32(nA)))
	fu = ft + rW + rW<<(uint(f)%64)&t*(ft&u)
	nB = N + 896
	wZ = *(*int64)(unsafe.Add(a, uint32(nB)))
	fv = base.I64_rotl(fu^wZ, an)
	nC = N + 640
	rX = *(*int64)(unsafe.Add(a, uint32(nC)))
	fw = fv + rX + rX<<(uint(f)%64)&t*(fv&u)
	fx = base.I64_rotl(fw^ft, ao)
	fy = fx + fu + fu<<(uint(f)%64)&t*(fx&u)
	fz = base.I64_rotl(fy^fv, ap)
	fA = fz + fw + fw<<(uint(f)%64)&t*(fz&u)
	fB = fs + fA + fA<<(uint(f)%64)&t*(fs&u)
	fC = base.I64_rotl(fB^fk, ao)
	rY = fC + fr + fr<<(uint(f)%64)&t*(fC&u)
	*(*int64)(unsafe.Add(a, uint32(N))) = rY
	fD = base.I64_rotl(rY^fs, ap)
	*(*int64)(unsafe.Add(a, uint32(np))) = fD
	rZ = fD + fB + fB<<(uint(f)%64)&t*(fD&u)
	*(*int64)(unsafe.Add(a, uint32(nC))) = rZ
	*(*int64)(unsafe.Add(a, uint32(nr))) = base.I64_rotl(fC^rZ, f)
	fE = fb + e8 + e8<<(uint(f)%64)&t*(fb&u)
	fF = base.I64_rotl(fA^fx, f)
	fG = fF + fh + fh<<(uint(f)%64)&t*(fF&u)
	fH = base.I64_rotl(fq^fn, ap)
	fI = base.I64_rotl(fG^fH, an)
	fJ = fE + fI + fI<<(uint(f)%64)&t*(fE&u)
	fK = base.I64_rotl(fJ^fF, ao)
	r0 = fK + fG + fG<<(uint(f)%64)&t*(fK&u)
	fL = base.I64_rotl(r0^fI, ap)
	*(*int64)(unsafe.Add(a, uint32(nw))) = fL
	*(*int64)(unsafe.Add(a, uint32(ns))) = r0
	r1 = fL + fJ + fJ<<(uint(f)%64)&t*(fL&u)
	*(*int64)(unsafe.Add(a, uint32(nq))) = r1
	*(*int64)(unsafe.Add(a, uint32(ny))) = base.I64_rotl(r1^fK, f)
	fM = base.I64_rotl(fE^e9, f)
	fN = fM + fy + fy<<(uint(f)%64)&t*(fM&u)
	fO = base.I64_rotl(fN^fi, an)
	fP = fH + fo + fo<<(uint(f)%64)&t*(fH&u)
	fQ = fO + fP + fP<<(uint(f)%64)&t*(fO&u)
	fR = base.I64_rotl(fQ^fM, ao)
	r2 = fR + fN + fN<<(uint(f)%64)&t*(fR&u)
	fS = base.I64_rotl(r2^fO, ap)
	*(*int64)(unsafe.Add(a, uint32(nt))) = fS
	*(*int64)(unsafe.Add(a, uint32(nA))) = r2
	r3 = fS + fQ + fQ<<(uint(f)%64)&t*(fS&u)
	*(*int64)(unsafe.Add(a, uint32(nx))) = r3
	*(*int64)(unsafe.Add(a, uint32(nn))) = base.I64_rotl(r3^fR, f)
	fT = base.I64_rotl(fP^fp, f)
	fU = fa + fT + fT<<(uint(f)%64)&t*(fa&u)
	fV = base.I64_rotl(fU^fz, an)
	fW = fV + fj + fj<<(uint(f)%64)&t*(fV&u)
	fX = base.I64_rotl(fW^fT, ao)
	r4 = fX + fU + fU<<(uint(f)%64)&t*(fX&u)
	fY = base.I64_rotl(r4^fV, ap)
	*(*int64)(unsafe.Add(a, uint32(nB))) = fY
	*(*int64)(unsafe.Add(a, uint32(no))) = r4
	r5 = fW + fY + fW<<(uint(f)%64)&t*(fY&u)
	*(*int64)(unsafe.Add(a, uint32(nu))) = r5
	*(*int64)(unsafe.Add(a, uint32(nv))) = base.I64_rotl(fX^r5, f)
	nD = bW + 16
	if nD != nz {
		bW = nD
		goto S
	}
	base.MemoryCopy(m, bT, Y, int32(1024))
	ba = -1024
T:
	bb = ba + bT
	bX = 1024
	nE = bb + bX
	w0 = *(*int64)(unsafe.Add(a, uint32(nE)))
	bc = Y + bX + ba
	w1 = *(*int64)(unsafe.Add(a, uint32(bc+bX)))
	*(*int64)(unsafe.Add(a, uint32(nE))) = w0 ^ w1
	nF = 1032
	nG = bb + nF
	w2 = *(*int64)(unsafe.Add(a, uint32(nG)))
	w3 = *(*int64)(unsafe.Add(a, uint32(bc+nF)))
	*(*int64)(unsafe.Add(a, uint32(nG))) = w2 ^ w3
	nH = 1040
	nI = bb + nH
	w4 = *(*int64)(unsafe.Add(a, uint32(nI)))
	w5 = *(*int64)(unsafe.Add(a, uint32(bc+nH)))
	*(*int64)(unsafe.Add(a, uint32(nI))) = w4 ^ w5
	nJ = 1048
	nK = bb + nJ
	w6 = *(*int64)(unsafe.Add(a, uint32(nK)))
	w7 = *(*int64)(unsafe.Add(a, uint32(bc+nJ)))
	*(*int64)(unsafe.Add(a, uint32(nK))) = w6 ^ w7
	nL = ba + 32
	if nL != 0 {
		ba = nL
		goto T
	}
	m.G0 = Y + 2048
	aL = lZ
	fZ = q3
n:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(aL) < uint32(bd) {
		goto U
	}
	aO = lU
V:
	tK = aJ + 1
	if uint64(tK) < uint64(base.I64_extend_i32_u(aO)) {
		lU = aO
		bN = bN + 1
		aJ = tK
		goto K
	}
	cg = aO
	ls = q2
	qH = aO
W:
	if ls != 4 {
		lS = qH
		bL = cg
		bM = bM + 1
		ab = ls
		goto I
	}
	tL = aI + 1
	yr = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	if uint64(tL) < uint64(yr) {
		bK = cg
		aI = tL
		goto H
	}
	ch = 1
k:
	m.G0 = H + 3072
	if ch == 0 {
		U = V
		goto c
	}
	v2 = m.G0
	ad = v2 - 2048
	m.G0 = ad
	if l0 == 0 {
		goto f
	}
	ci = 1024
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	qK = qJ << 10
	base.MemoryCopy(m, ad+ci, qI+qK-ci, ci)
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 2 <= uint32(qL) {
		goto X
	}
Y:
	ck = 1024
	base.MemoryCopy(m, ad, ad+ck, ck)
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn18533(m, v3, l1, v4, ad, ck)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	qW = 1024
	Fn15844(m, ad+qW, qW)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	Fn15844(m, ad, 1024)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	qX = v8 << 10
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if v9 != 0 {
		goto Z
	}
	Fn15843(m, qY, qX, 8988498, 784)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
f:
	m.G0 = ad + 2048
	U = 1
	goto c
p:
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t4 != 0 {
		goto r
	}
	goto q
s:
	t9 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if t9 != 0 {
		goto aa
	}
	ud = m.G0
	aR = ud - 16
	m.G0 = aR
	if uint32(l2) <= 3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	lx = 1
ac:
	m.G0 = aR + 16
	if lx == 0 {
		U = V
		goto c
	}
	goto t
aa:
	Fn14959(m)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1051, 8778077)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	lw = 0
	Fn14961(m, 57, 106, lw, lw)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	U = V
	goto c
ab:
	Fn14959(m)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1226, 8735052)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 4
	Fn14961(m, 57, 217, 8433070, aR)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	lx = 0
	goto ac
u:
	Fn14959(m)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1064, 8778077)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	Fn14961(m, 57, 125, 8814139, 0)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	U = V
	goto c
v:
	Fn14959(m)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1070, 8778077)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aK))) = uo
	Fn14961(m, 57, 234, 8402606, aK)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	U = V
	goto c
w:
	Fn14959(m)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	Fn14960(m, 8988498, 1091, 8778077)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	Fn14961(m, 57, 235, 8546048, 0)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	U = V
	goto c
x:
	uw = Fn15744(m, bH, 1024, 8988498, 735)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	bI = uw
	goto y
z:
	Fn14959(m)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	Fn14960(m, 8988498, 740, 8773960)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	lC = 0
	Fn14961(m, 57, 235, 8397514, lC)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	a0 = lC
	goto e
A:
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vd = Fn15023(m, I, lF, vc)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	if vd != 1 {
		goto b
	}
	goto B
C:
	vs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	vt = Fn15023(m, I, lH, vs)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	if vt != 1 {
		goto b
	}
	goto D
E:
	lI = 0
	aT = lI
	bJ = lI
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn18533(m, vA, b+80, 1024, b, 72)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	vC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aU = -1024
ae:
	aV = aU + (vC + vD*aT)
	lJ = 1024
	aW = b + 80 + aU
	wc = *(*int64)(unsafe.Add(a, uint32(aW+lJ)))
	*(*int64)(unsafe.Add(a, uint32(aV+lJ))) = wc
	lK = 1032
	wd = *(*int64)(unsafe.Add(a, uint32(aW+lK)))
	*(*int64)(unsafe.Add(a, uint32(aV+lK))) = wd
	lL = 1040
	we = *(*int64)(unsafe.Add(a, uint32(aW+lL)))
	*(*int64)(unsafe.Add(a, uint32(aV+lL))) = we
	lM = 1048
	wf = *(*int64)(unsafe.Add(a, uint32(aW+lM)))
	*(*int64)(unsafe.Add(a, uint32(aV+lM))) = wf
	lN = aU + 32
	if lN != 0 {
		aU = lN
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn18533(m, vE, b+80, 1024, b, 72)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	vG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aX = -1024
af:
	aY = aX + (vG + vH*aT)
	aZ = b + 80 + aX
	wg = *(*int64)(unsafe.Add(a, uint32(aZ+1024)))
	*(*int64)(unsafe.Add(a, uint32(aY+2048))) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(aZ+1032)))
	*(*int64)(unsafe.Add(a, uint32(aY+2056))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(aZ+1040)))
	*(*int64)(unsafe.Add(a, uint32(aY+2064))) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(aZ+1048)))
	*(*int64)(unsafe.Add(a, uint32(aY+2072))) = wj
	lO = aX + 32
	if lO != 0 {
		aX = lO
		goto af
	}
	lP = bJ + 1
	vI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(lP) < uint32(vI) {
		aT = aT + 1024
		bJ = lP
		goto ad
	}
	goto F
G:
	ch = 0
	goto k
J:
	cg = bL
	ls = ab + 1
	qH = 0
	goto W
l:
	lY = 0
	base.MemoryFill(m, H, lY, int32(1024))
	base.MemoryFill(m, H+1072, lY, int32(976))
	*(*int64)(unsafe.Add(a, uint32(H)+1040)) = ab
	*(*int64)(unsafe.Add(a, uint32(H)+1032)) = aJ
	*(*int64)(unsafe.Add(a, uint32(H)+1024)) = aI
	*(*int64)(unsafe.Add(a, uint32(H)+1064)) = base.I64_extend_i32_u(lW)
	wk = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+76)))
	*(*int64)(unsafe.Add(a, uint32(H)+1048)) = wk
	wl = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	*(*int64)(unsafe.Add(a, uint32(H)+1056)) = wl
	goto m
L:
	if base.B2i32(aI != cl)|base.B2i32(uint64(q0) < uint64(ab)) != 0 {
		goto m
	}
	goto l
U:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nM = bd*lT + aL + be*base.I32_wrap_i64(aJ)
	vR = base.I32_rem_u_s(nM, be)
	if vR != 0 {
		goto ag
	}
	nN = be - 1
ah:
	nO = bd*bM + be*bN
	ac = aL
	nP = nN + nM
	bf = bd
	bY = (nO + aL) << 10
	bE = fZ
ai:
	nQ = ac + nO
	nR = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	vS = base.I32_rem_u_s(nQ, aN)
	if vS == nR {
		goto aj
	}
	bg = nP
ak:
	vT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch vT - 1 {
	case 0:
		goto o
	case 1:
		goto al
	default:
	}
am:
	vW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ta = bE
	pB = vW + bg<<10
an:
	tb = *(*int64)(unsafe.Add(a, uint32(pB)))
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	vY = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(tb)>>32)), vX)
	if q1 == 0 {
		goto ao
	}
	bF = base.I64_extend_i32_u(vY)
ap:
	if lR == 0 {
		goto aq
	}
	if aJ == bF {
		goto ar
	}
	pD = aN - base.B2i32(ac == 0)
as:
	pE = pD - bf
	if ab == 3 {
		aM = pE
		aQ = 0
		goto d
	}
	aM = pE
	aQ = base.I64_extend_i32_u(bf * base.I32_wrap_i64(q2))
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ca = 10
	tc = tb & 4294967295
	td = 32
	xU = base.I64_rem_u_s(aQ+base.I64_extend_i32_u(aM-1)-int64(uint64(base.I64_extend_i32_u(aM)*int64(uint64(tc*tc)>>(uint(td)%64)))>>(uint(td)%64)), base.I64_extend_i32_u(aN))
	cb = b9 + bY
	vZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v0 = m.G0
	W = v0 - 2048
	m.G0 = W
	pF = 1024
	base.MemoryCopy(m, W+pF, b9+aN*base.I32_wrap_i64(bF)<<(uint(ca)%32)+base.I32_wrap_i64(xU)<<(uint(ca)%32), pF)
	bt = -1024
at:
	cc = 1024
	bu = W + cc + bt
	pG = bu + cc
	xV = *(*int64)(unsafe.Add(a, uint32(pG)))
	bv = b9 + bg<<(uint(ca)%32) + bt
	xW = *(*int64)(unsafe.Add(a, uint32(bv+cc)))
	*(*int64)(unsafe.Add(a, uint32(pG))) = xV ^ xW
	pH = 1032
	pI = bu + pH
	xX = *(*int64)(unsafe.Add(a, uint32(pI)))
	xY = *(*int64)(unsafe.Add(a, uint32(bv+pH)))
	*(*int64)(unsafe.Add(a, uint32(pI))) = xX ^ xY
	pJ = 1040
	pK = bu + pJ
	xZ = *(*int64)(unsafe.Add(a, uint32(pK)))
	x0 = *(*int64)(unsafe.Add(a, uint32(bv+pJ)))
	*(*int64)(unsafe.Add(a, uint32(pK))) = xZ ^ x0
	pL = 1048
	pM = bu + pL
	x1 = *(*int64)(unsafe.Add(a, uint32(pM)))
	x2 = *(*int64)(unsafe.Add(a, uint32(bv+pL)))
	*(*int64)(unsafe.Add(a, uint32(pM))) = x1 ^ x2
	pN = bt + 32
	if pN != 0 {
		bt = pN
		goto at
	}
	pO = 1024
	base.MemoryCopy(m, W, W+pO, pO)
	if base.B2i32(vZ != 16)&lR != 0 {
		goto au
	}
av:
	cd = 0
aw:
	pY = 1024
	S = W + pY + cd
	pZ = S + 56
	jE = *(*int64)(unsafe.Add(a, uint32(pZ)))
	p0 = S + 24
	te = *(*int64)(unsafe.Add(a, uint32(p0)))
	k = 1
	D = 8589934590
	E = 4294967295
	jF = jE + te + te<<(uint(k)%64)&D*(jE&E)
	p1 = S + 120
	yb = *(*int64)(unsafe.Add(a, uint32(p1)))
	aC = 32
	jG = base.I64_rotl(jF^yb, aC)
	p2 = S + 88
	tf = *(*int64)(unsafe.Add(a, uint32(p2)))
	jH = jG + tf + tf<<(uint(k)%64)&D*(jG&E)
	aD = 40
	jI = base.I64_rotl(jH^jE, aD)
	jJ = jI + jF + jF<<(uint(k)%64)&D*(jI&E)
	aE = 48
	jK = base.I64_rotl(jJ^jG, aE)
	p3 = S + 40
	jL = *(*int64)(unsafe.Add(a, uint32(p3)))
	p4 = S + 8
	tg = *(*int64)(unsafe.Add(a, uint32(p4)))
	jM = jL + tg + tg<<(uint(k)%64)&D*(jL&E)
	p5 = S + 104
	yc = *(*int64)(unsafe.Add(a, uint32(p5)))
	jN = base.I64_rotl(jM^yc, aC)
	p6 = S + 72
	th = *(*int64)(unsafe.Add(a, uint32(p6)))
	jO = jN + th + th<<(uint(k)%64)&D*(jN&E)
	jP = base.I64_rotl(jO^jL, aD)
	jQ = jP + jM + jM<<(uint(k)%64)&D*(jP&E)
	jR = base.I64_rotl(jQ^jN, aE)
	jS = jR + jO + jO<<(uint(k)%64)&D*(jR&E)
	jT = base.I64_rotl(jS^jP, k)
	p7 = S + 32
	jU = *(*int64)(unsafe.Add(a, uint32(p7)))
	ti = *(*int64)(unsafe.Add(a, uint32(S)))
	jV = jU + ti + ti<<(uint(k)%64)&D*(jU&E)
	p8 = S + 96
	yd = *(*int64)(unsafe.Add(a, uint32(p8)))
	jW = base.I64_rotl(jV^yd, aC)
	p9 = S - -64
	tj = *(*int64)(unsafe.Add(a, uint32(p9)))
	jX = jW + tj + tj<<(uint(k)%64)&D*(jW&E)
	jY = base.I64_rotl(jX^jU, aD)
	jZ = jY + jV + jV<<(uint(k)%64)&D*(jY&E)
	j0 = jT + jZ + jZ<<(uint(k)%64)&D*(jT&E)
	j1 = base.I64_rotl(jK^j0, aC)
	qa = S + 48
	j2 = *(*int64)(unsafe.Add(a, uint32(qa)))
	qb = S + 16
	tk = *(*int64)(unsafe.Add(a, uint32(qb)))
	j3 = j2 + tk + tk<<(uint(k)%64)&D*(j2&E)
	qc = S + 112
	ye = *(*int64)(unsafe.Add(a, uint32(qc)))
	j4 = base.I64_rotl(j3^ye, aC)
	qd = S + 80
	tl = *(*int64)(unsafe.Add(a, uint32(qd)))
	j5 = j4 + tl + tl<<(uint(k)%64)&D*(j4&E)
	j6 = base.I64_rotl(j5^j2, aD)
	j7 = j6 + j3 + j3<<(uint(k)%64)&D*(j6&E)
	j8 = base.I64_rotl(j7^j4, aE)
	j9 = j8 + j5 + j5<<(uint(k)%64)&D*(j8&E)
	ka = j1 + j9 + j9<<(uint(k)%64)&D*(j1&E)
	kb = base.I64_rotl(ka^jT, aD)
	tm = kb + j0 + j0<<(uint(k)%64)&D*(kb&E)
	*(*int64)(unsafe.Add(a, uint32(S))) = tm
	kc = base.I64_rotl(tm^j1, aE)
	*(*int64)(unsafe.Add(a, uint32(p1))) = kc
	tn = kc + ka + ka<<(uint(k)%64)&D*(kc&E)
	*(*int64)(unsafe.Add(a, uint32(qd))) = tn
	*(*int64)(unsafe.Add(a, uint32(p3))) = base.I64_rotl(kb^tn, k)
	kd = jK + jH + jH<<(uint(k)%64)&D*(jK&E)
	ke = base.I64_rotl(j9^j6, k)
	kf = ke + jQ + jQ<<(uint(k)%64)&D*(ke&E)
	kg = base.I64_rotl(jZ^jW, aE)
	kh = base.I64_rotl(kf^kg, aC)
	ki = kd + kh + kh<<(uint(k)%64)&D*(kd&E)
	kj = base.I64_rotl(ki^ke, aD)
	to = kj + kf + kf<<(uint(k)%64)&D*(kj&E)
	kk = base.I64_rotl(to^kh, aE)
	*(*int64)(unsafe.Add(a, uint32(p8))) = kk
	*(*int64)(unsafe.Add(a, uint32(p4))) = to
	tp = kk + ki + ki<<(uint(k)%64)&D*(kk&E)
	*(*int64)(unsafe.Add(a, uint32(p2))) = tp
	*(*int64)(unsafe.Add(a, uint32(qa))) = base.I64_rotl(tp^kj, k)
	kl = base.I64_rotl(kd^jI, k)
	km = kl + j7 + j7<<(uint(k)%64)&D*(kl&E)
	kn = base.I64_rotl(km^jR, aC)
	ko = kg + jX + jX<<(uint(k)%64)&D*(kg&E)
	kp = kn + ko + ko<<(uint(k)%64)&D*(kn&E)
	kq = base.I64_rotl(kp^kl, aD)
	tq = kq + km + km<<(uint(k)%64)&D*(kq&E)
	kr = base.I64_rotl(tq^kn, aE)
	*(*int64)(unsafe.Add(a, uint32(p5))) = kr
	*(*int64)(unsafe.Add(a, uint32(qb))) = tq
	tr = kr + kp + kp<<(uint(k)%64)&D*(kr&E)
	*(*int64)(unsafe.Add(a, uint32(p9))) = tr
	*(*int64)(unsafe.Add(a, uint32(pZ))) = base.I64_rotl(tr^kq, k)
	ks = base.I64_rotl(ko^jY, k)
	kt = jJ + ks + ks<<(uint(k)%64)&D*(jJ&E)
	ku = base.I64_rotl(kt^j8, aC)
	kv = ku + jS + jS<<(uint(k)%64)&D*(ku&E)
	kw = base.I64_rotl(kv^ks, aD)
	ts = kw + kt + kt<<(uint(k)%64)&D*(kw&E)
	kx = base.I64_rotl(ts^ku, aE)
	*(*int64)(unsafe.Add(a, uint32(qc))) = kx
	*(*int64)(unsafe.Add(a, uint32(p0))) = ts
	tt = kv + kx + kv<<(uint(k)%64)&D*(kx&E)
	*(*int64)(unsafe.Add(a, uint32(p6))) = tt
	*(*int64)(unsafe.Add(a, uint32(p7))) = base.I64_rotl(kw^tt, k)
	qe = cd + 128
	if qe != pY {
		cd = qe
		goto aw
	}
	ce = 0
ax:
	T = W + 1024 + ce
	qf = T + 392
	ky = *(*int64)(unsafe.Add(a, uint32(qf)))
	qg = T + 136
	tu = *(*int64)(unsafe.Add(a, uint32(qg)))
	l = 1
	F = 8589934590
	G = 4294967295
	kz = ky + tu + tu<<(uint(l)%64)&F*(ky&G)
	qh = T + 904
	yf = *(*int64)(unsafe.Add(a, uint32(qh)))
	aF = 32
	kA = base.I64_rotl(kz^yf, aF)
	qi = T + 648
	tv = *(*int64)(unsafe.Add(a, uint32(qi)))
	kB = kA + tv + tv<<(uint(l)%64)&F*(kA&G)
	aG = 40
	kC = base.I64_rotl(kB^ky, aG)
	kD = kC + kz + kz<<(uint(l)%64)&F*(kC&G)
	aH = 48
	kE = base.I64_rotl(kD^kA, aH)
	qj = T + 264
	kF = *(*int64)(unsafe.Add(a, uint32(qj)))
	qk = T + 8
	tw = *(*int64)(unsafe.Add(a, uint32(qk)))
	kG = kF + tw + tw<<(uint(l)%64)&F*(kF&G)
	ql = T + 776
	yg = *(*int64)(unsafe.Add(a, uint32(ql)))
	kH = base.I64_rotl(kG^yg, aF)
	qm = T + 520
	tx = *(*int64)(unsafe.Add(a, uint32(qm)))
	kI = kH + tx + tx<<(uint(l)%64)&F*(kH&G)
	kJ = base.I64_rotl(kI^kF, aG)
	kK = kJ + kG + kG<<(uint(l)%64)&F*(kJ&G)
	kL = base.I64_rotl(kK^kH, aH)
	kM = kL + kI + kI<<(uint(l)%64)&F*(kL&G)
	kN = base.I64_rotl(kM^kJ, l)
	qn = T + 256
	kO = *(*int64)(unsafe.Add(a, uint32(qn)))
	ty = *(*int64)(unsafe.Add(a, uint32(T)))
	kP = kO + ty + ty<<(uint(l)%64)&F*(kO&G)
	qo = T + 768
	yh = *(*int64)(unsafe.Add(a, uint32(qo)))
	kQ = base.I64_rotl(kP^yh, aF)
	qp = T + 512
	tz = *(*int64)(unsafe.Add(a, uint32(qp)))
	kR = kQ + tz + tz<<(uint(l)%64)&F*(kQ&G)
	kS = base.I64_rotl(kR^kO, aG)
	kT = kS + kP + kP<<(uint(l)%64)&F*(kS&G)
	kU = kN + kT + kT<<(uint(l)%64)&F*(kN&G)
	kV = base.I64_rotl(kE^kU, aF)
	qq = T + 384
	kW = *(*int64)(unsafe.Add(a, uint32(qq)))
	qr = 128
	qs = T + qr
	tA = *(*int64)(unsafe.Add(a, uint32(qs)))
	kX = kW + tA + tA<<(uint(l)%64)&F*(kW&G)
	qt = T + 896
	yi = *(*int64)(unsafe.Add(a, uint32(qt)))
	kY = base.I64_rotl(kX^yi, aF)
	qu = T + 640
	tB = *(*int64)(unsafe.Add(a, uint32(qu)))
	kZ = kY + tB + tB<<(uint(l)%64)&F*(kY&G)
	k0 = base.I64_rotl(kZ^kW, aG)
	k1 = k0 + kX + kX<<(uint(l)%64)&F*(k0&G)
	k2 = base.I64_rotl(k1^kY, aH)
	k3 = k2 + kZ + kZ<<(uint(l)%64)&F*(k2&G)
	k4 = kV + k3 + k3<<(uint(l)%64)&F*(kV&G)
	k5 = base.I64_rotl(k4^kN, aG)
	tC = k5 + kU + kU<<(uint(l)%64)&F*(k5&G)
	*(*int64)(unsafe.Add(a, uint32(T))) = tC
	k6 = base.I64_rotl(tC^kV, aH)
	*(*int64)(unsafe.Add(a, uint32(qh))) = k6
	tD = k6 + k4 + k4<<(uint(l)%64)&F*(k6&G)
	*(*int64)(unsafe.Add(a, uint32(qu))) = tD
	*(*int64)(unsafe.Add(a, uint32(qj))) = base.I64_rotl(k5^tD, l)
	k7 = kE + kB + kB<<(uint(l)%64)&F*(kE&G)
	k8 = base.I64_rotl(k3^k0, l)
	k9 = k8 + kK + kK<<(uint(l)%64)&F*(k8&G)
	la = base.I64_rotl(kT^kQ, aH)
	lb = base.I64_rotl(k9^la, aF)
	lc = k7 + lb + lb<<(uint(l)%64)&F*(k7&G)
	ld = base.I64_rotl(lc^k8, aG)
	tE = ld + k9 + k9<<(uint(l)%64)&F*(ld&G)
	le = base.I64_rotl(tE^lb, aH)
	*(*int64)(unsafe.Add(a, uint32(qo))) = le
	*(*int64)(unsafe.Add(a, uint32(qk))) = tE
	tF = le + lc + lc<<(uint(l)%64)&F*(le&G)
	*(*int64)(unsafe.Add(a, uint32(qi))) = tF
	*(*int64)(unsafe.Add(a, uint32(qq))) = base.I64_rotl(tF^ld, l)
	lf = base.I64_rotl(k7^kC, l)
	lg = lf + k1 + k1<<(uint(l)%64)&F*(lf&G)
	lh = base.I64_rotl(lg^kL, aF)
	li = la + kR + kR<<(uint(l)%64)&F*(la&G)
	lj = lh + li + li<<(uint(l)%64)&F*(lh&G)
	lk = base.I64_rotl(lj^lf, aG)
	tG = lk + lg + lg<<(uint(l)%64)&F*(lk&G)
	ll = base.I64_rotl(tG^lh, aH)
	*(*int64)(unsafe.Add(a, uint32(ql))) = ll
	*(*int64)(unsafe.Add(a, uint32(qs))) = tG
	tH = ll + lj + lj<<(uint(l)%64)&F*(ll&G)
	*(*int64)(unsafe.Add(a, uint32(qp))) = tH
	*(*int64)(unsafe.Add(a, uint32(qf))) = base.I64_rotl(tH^lk, l)
	lm = base.I64_rotl(li^kS, l)
	ln = kD + lm + lm<<(uint(l)%64)&F*(kD&G)
	lo = base.I64_rotl(ln^k2, aF)
	lp = lo + kM + kM<<(uint(l)%64)&F*(lo&G)
	lq = base.I64_rotl(lp^lm, aG)
	tI = lq + ln + ln<<(uint(l)%64)&F*(lq&G)
	lr = base.I64_rotl(tI^lo, aH)
	*(*int64)(unsafe.Add(a, uint32(qt))) = lr
	*(*int64)(unsafe.Add(a, uint32(qg))) = tI
	tJ = lp + lr + lp<<(uint(l)%64)&F*(lr&G)
	*(*int64)(unsafe.Add(a, uint32(qm))) = tJ
	*(*int64)(unsafe.Add(a, uint32(qn))) = base.I64_rotl(lq^tJ, l)
	qv = ce + 16
	if qv != qr {
		ce = qv
		goto ax
	}
	base.MemoryCopy(m, cb, W, int32(1024))
	bz = -1024
ay:
	bA = bz + cb
	cf = 1024
	qw = bA + cf
	yj = *(*int64)(unsafe.Add(a, uint32(qw)))
	bB = W + cf + bz
	yk = *(*int64)(unsafe.Add(a, uint32(bB+cf)))
	*(*int64)(unsafe.Add(a, uint32(qw))) = yj ^ yk
	qx = 1032
	qy = bA + qx
	yl = *(*int64)(unsafe.Add(a, uint32(qy)))
	ym = *(*int64)(unsafe.Add(a, uint32(bB+qx)))
	*(*int64)(unsafe.Add(a, uint32(qy))) = yl ^ ym
	qz = 1040
	qA = bA + qz
	yn = *(*int64)(unsafe.Add(a, uint32(qA)))
	yo = *(*int64)(unsafe.Add(a, uint32(bB+qz)))
	*(*int64)(unsafe.Add(a, uint32(qA))) = yn ^ yo
	qB = 1048
	qC = bA + qB
	yp = *(*int64)(unsafe.Add(a, uint32(qC)))
	yq = *(*int64)(unsafe.Add(a, uint32(bB+qB)))
	*(*int64)(unsafe.Add(a, uint32(qC))) = yp ^ yq
	qD = bz + 32
	if qD != 0 {
		bz = qD
		goto ay
	}
	m.G0 = W + 2048
	qE = 1
	qF = ac + qE
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(qF) < uint32(qG) {
		ac = qF
		nP = bg + qE
		bf = qG
		bY = bY + 1024
		bE = ta
		goto ai
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aO = v1
	goto V
ag:
	nN = -1
	goto ah
aj:
	bg = nQ - nR
	goto ak
o:
	nS = ac & 127
	if nS == 0 {
		goto az
	}
	s9 = bE
aA:
	ta = s9
	pB = H + 2048 + nS<<3
	goto an
al:
	if base.B2i32(aI == cl)&base.B2i32(uint64(ab) < 2) == 0 {
		goto am
	}
	goto o
az:
	r6 = bE + 1
	*(*int64)(unsafe.Add(a, uint32(H)+1072)) = r6
	bZ = 1024
	nT = 2048
	nU = H + nT
	vU = m.G0
	Z = vU - nT
	m.G0 = Z
	base.MemoryCopy(m, Z+bZ, H+bZ, bZ)
	bh = -1024
aB:
	b0 = 1024
	bi = Z + b0 + bh
	nV = bi + b0
	w8 = *(*int64)(unsafe.Add(a, uint32(nV)))
	bj = H + bh
	w9 = *(*int64)(unsafe.Add(a, uint32(bj+b0)))
	*(*int64)(unsafe.Add(a, uint32(nV))) = w8 ^ w9
	nW = 1032
	nX = bi + nW
	xa = *(*int64)(unsafe.Add(a, uint32(nX)))
	xb = *(*int64)(unsafe.Add(a, uint32(bj+nW)))
	*(*int64)(unsafe.Add(a, uint32(nX))) = xa ^ xb
	nY = 1040
	nZ = bi + nY
	xc = *(*int64)(unsafe.Add(a, uint32(nZ)))
	xd = *(*int64)(unsafe.Add(a, uint32(bj+nY)))
	*(*int64)(unsafe.Add(a, uint32(nZ))) = xc ^ xd
	n0 = 1048
	n1 = bi + n0
	xe = *(*int64)(unsafe.Add(a, uint32(n1)))
	xf = *(*int64)(unsafe.Add(a, uint32(bj+n0)))
	*(*int64)(unsafe.Add(a, uint32(n1))) = xe ^ xf
	n2 = bh + 32
	if n2 != 0 {
		bh = n2
		goto aB
	}
	n3 = 1024
	base.MemoryCopy(m, Z, Z+n3, n3)
	b1 = 0
aC:
	n4 = 1024
	O = Z + n4 + b1
	n5 = O + 56
	f0 = *(*int64)(unsafe.Add(a, uint32(n5)))
	n6 = O + 24
	r7 = *(*int64)(unsafe.Add(a, uint32(n6)))
	g = 1
	v = 8589934590
	w = 4294967295
	f1 = f0 + r7 + r7<<(uint(g)%64)&v*(f0&w)
	n7 = O + 120
	xg = *(*int64)(unsafe.Add(a, uint32(n7)))
	aq = 32
	f2 = base.I64_rotl(f1^xg, aq)
	n8 = O + 88
	r8 = *(*int64)(unsafe.Add(a, uint32(n8)))
	f3 = f2 + r8 + r8<<(uint(g)%64)&v*(f2&w)
	ar = 40
	f4 = base.I64_rotl(f3^f0, ar)
	f5 = f4 + f1 + f1<<(uint(g)%64)&v*(f4&w)
	as = 48
	f6 = base.I64_rotl(f5^f2, as)
	n9 = O + 40
	f7 = *(*int64)(unsafe.Add(a, uint32(n9)))
	oa = O + 8
	r9 = *(*int64)(unsafe.Add(a, uint32(oa)))
	f8 = f7 + r9 + r9<<(uint(g)%64)&v*(f7&w)
	ob = O + 104
	xh = *(*int64)(unsafe.Add(a, uint32(ob)))
	f9 = base.I64_rotl(f8^xh, aq)
	oc = O + 72
	sa = *(*int64)(unsafe.Add(a, uint32(oc)))
	ga = f9 + sa + sa<<(uint(g)%64)&v*(f9&w)
	gb = base.I64_rotl(ga^f7, ar)
	gc = gb + f8 + f8<<(uint(g)%64)&v*(gb&w)
	gd = base.I64_rotl(gc^f9, as)
	ge = gd + ga + ga<<(uint(g)%64)&v*(gd&w)
	gf = base.I64_rotl(ge^gb, g)
	od = O + 32
	gg = *(*int64)(unsafe.Add(a, uint32(od)))
	sb = *(*int64)(unsafe.Add(a, uint32(O)))
	gh = gg + sb + sb<<(uint(g)%64)&v*(gg&w)
	oe = O + 96
	xi = *(*int64)(unsafe.Add(a, uint32(oe)))
	gi = base.I64_rotl(gh^xi, aq)
	of = O - -64
	sc = *(*int64)(unsafe.Add(a, uint32(of)))
	gj = gi + sc + sc<<(uint(g)%64)&v*(gi&w)
	gk = base.I64_rotl(gj^gg, ar)
	gl = gk + gh + gh<<(uint(g)%64)&v*(gk&w)
	gm = gf + gl + gl<<(uint(g)%64)&v*(gf&w)
	gn = base.I64_rotl(f6^gm, aq)
	og = O + 48
	gp = *(*int64)(unsafe.Add(a, uint32(og)))
	oh = O + 16
	sd = *(*int64)(unsafe.Add(a, uint32(oh)))
	gq = gp + sd + sd<<(uint(g)%64)&v*(gp&w)
	oi = O + 112
	xj = *(*int64)(unsafe.Add(a, uint32(oi)))
	gr = base.I64_rotl(gq^xj, aq)
	oj = O + 80
	se = *(*int64)(unsafe.Add(a, uint32(oj)))
	gs = gr + se + se<<(uint(g)%64)&v*(gr&w)
	gt = base.I64_rotl(gs^gp, ar)
	gu = gt + gq + gq<<(uint(g)%64)&v*(gt&w)
	gv = base.I64_rotl(gu^gr, as)
	gw = gv + gs + gs<<(uint(g)%64)&v*(gv&w)
	gx = gn + gw + gw<<(uint(g)%64)&v*(gn&w)
	gy = base.I64_rotl(gx^gf, ar)
	sf = gy + gm + gm<<(uint(g)%64)&v*(gy&w)
	*(*int64)(unsafe.Add(a, uint32(O))) = sf
	gz = base.I64_rotl(sf^gn, as)
	*(*int64)(unsafe.Add(a, uint32(n7))) = gz
	sg = gz + gx + gx<<(uint(g)%64)&v*(gz&w)
	*(*int64)(unsafe.Add(a, uint32(oj))) = sg
	*(*int64)(unsafe.Add(a, uint32(n9))) = base.I64_rotl(gy^sg, g)
	gA = f6 + f3 + f3<<(uint(g)%64)&v*(f6&w)
	gB = base.I64_rotl(gw^gt, g)
	gC = gB + gc + gc<<(uint(g)%64)&v*(gB&w)
	gD = base.I64_rotl(gl^gi, as)
	gE = base.I64_rotl(gC^gD, aq)
	gF = gA + gE + gE<<(uint(g)%64)&v*(gA&w)
	gG = base.I64_rotl(gF^gB, ar)
	sh = gG + gC + gC<<(uint(g)%64)&v*(gG&w)
	gH = base.I64_rotl(sh^gE, as)
	*(*int64)(unsafe.Add(a, uint32(oe))) = gH
	*(*int64)(unsafe.Add(a, uint32(oa))) = sh
	si = gH + gF + gF<<(uint(g)%64)&v*(gH&w)
	*(*int64)(unsafe.Add(a, uint32(n8))) = si
	*(*int64)(unsafe.Add(a, uint32(og))) = base.I64_rotl(si^gG, g)
	gI = base.I64_rotl(gA^f4, g)
	gJ = gI + gu + gu<<(uint(g)%64)&v*(gI&w)
	gK = base.I64_rotl(gJ^gd, aq)
	gL = gD + gj + gj<<(uint(g)%64)&v*(gD&w)
	gM = gK + gL + gL<<(uint(g)%64)&v*(gK&w)
	gN = base.I64_rotl(gM^gI, ar)
	sj = gN + gJ + gJ<<(uint(g)%64)&v*(gN&w)
	gO = base.I64_rotl(sj^gK, as)
	*(*int64)(unsafe.Add(a, uint32(ob))) = gO
	*(*int64)(unsafe.Add(a, uint32(oh))) = sj
	sk = gO + gM + gM<<(uint(g)%64)&v*(gO&w)
	*(*int64)(unsafe.Add(a, uint32(of))) = sk
	*(*int64)(unsafe.Add(a, uint32(n5))) = base.I64_rotl(sk^gN, g)
	gP = base.I64_rotl(gL^gk, g)
	gQ = f5 + gP + gP<<(uint(g)%64)&v*(f5&w)
	gR = base.I64_rotl(gQ^gv, aq)
	gS = gR + ge + ge<<(uint(g)%64)&v*(gR&w)
	gT = base.I64_rotl(gS^gP, ar)
	sl = gT + gQ + gQ<<(uint(g)%64)&v*(gT&w)
	gU = base.I64_rotl(sl^gR, as)
	*(*int64)(unsafe.Add(a, uint32(oi))) = gU
	*(*int64)(unsafe.Add(a, uint32(n6))) = sl
	sm = gS + gU + gS<<(uint(g)%64)&v*(gU&w)
	*(*int64)(unsafe.Add(a, uint32(oc))) = sm
	*(*int64)(unsafe.Add(a, uint32(od))) = base.I64_rotl(gT^sm, g)
	ok = b1 + 128
	if ok != n4 {
		b1 = ok
		goto aC
	}
	b2 = 0
aD:
	P = Z + 1024 + b2
	ol = P + 392
	gV = *(*int64)(unsafe.Add(a, uint32(ol)))
	om = P + 136
	sn = *(*int64)(unsafe.Add(a, uint32(om)))
	h = 1
	x = 8589934590
	y = 4294967295
	gW = gV + sn + sn<<(uint(h)%64)&x*(gV&y)
	on = P + 904
	xk = *(*int64)(unsafe.Add(a, uint32(on)))
	at = 32
	gX = base.I64_rotl(gW^xk, at)
	oo = P + 648
	so = *(*int64)(unsafe.Add(a, uint32(oo)))
	gY = gX + so + so<<(uint(h)%64)&x*(gX&y)
	au = 40
	gZ = base.I64_rotl(gY^gV, au)
	g0 = gZ + gW + gW<<(uint(h)%64)&x*(gZ&y)
	av = 48
	g1 = base.I64_rotl(g0^gX, av)
	op = P + 264
	g2 = *(*int64)(unsafe.Add(a, uint32(op)))
	oq = P + 8
	sp = *(*int64)(unsafe.Add(a, uint32(oq)))
	g3 = g2 + sp + sp<<(uint(h)%64)&x*(g2&y)
	or = P + 776
	xl = *(*int64)(unsafe.Add(a, uint32(or)))
	g4 = base.I64_rotl(g3^xl, at)
	os = P + 520
	sq = *(*int64)(unsafe.Add(a, uint32(os)))
	g5 = g4 + sq + sq<<(uint(h)%64)&x*(g4&y)
	g6 = base.I64_rotl(g5^g2, au)
	g7 = g6 + g3 + g3<<(uint(h)%64)&x*(g6&y)
	g8 = base.I64_rotl(g7^g4, av)
	g9 = g8 + g5 + g5<<(uint(h)%64)&x*(g8&y)
	ha = base.I64_rotl(g9^g6, h)
	ot = P + 256
	hb = *(*int64)(unsafe.Add(a, uint32(ot)))
	sr = *(*int64)(unsafe.Add(a, uint32(P)))
	hc = hb + sr + sr<<(uint(h)%64)&x*(hb&y)
	ou = P + 768
	xm = *(*int64)(unsafe.Add(a, uint32(ou)))
	hd = base.I64_rotl(hc^xm, at)
	ov = P + 512
	ss = *(*int64)(unsafe.Add(a, uint32(ov)))
	he = hd + ss + ss<<(uint(h)%64)&x*(hd&y)
	hf = base.I64_rotl(he^hb, au)
	hg = hf + hc + hc<<(uint(h)%64)&x*(hf&y)
	hh = ha + hg + hg<<(uint(h)%64)&x*(ha&y)
	hi = base.I64_rotl(g1^hh, at)
	ow = P + 384
	hj = *(*int64)(unsafe.Add(a, uint32(ow)))
	ox = 128
	oy = P + ox
	st = *(*int64)(unsafe.Add(a, uint32(oy)))
	hk = hj + st + st<<(uint(h)%64)&x*(hj&y)
	oz = P + 896
	xn = *(*int64)(unsafe.Add(a, uint32(oz)))
	hl = base.I64_rotl(hk^xn, at)
	oA = P + 640
	su = *(*int64)(unsafe.Add(a, uint32(oA)))
	hm = hl + su + su<<(uint(h)%64)&x*(hl&y)
	hn = base.I64_rotl(hm^hj, au)
	ho = hn + hk + hk<<(uint(h)%64)&x*(hn&y)
	hp = base.I64_rotl(ho^hl, av)
	hq = hp + hm + hm<<(uint(h)%64)&x*(hp&y)
	hr = hi + hq + hq<<(uint(h)%64)&x*(hi&y)
	hs = base.I64_rotl(hr^ha, au)
	sv = hs + hh + hh<<(uint(h)%64)&x*(hs&y)
	*(*int64)(unsafe.Add(a, uint32(P))) = sv
	ht = base.I64_rotl(sv^hi, av)
	*(*int64)(unsafe.Add(a, uint32(on))) = ht
	sw = ht + hr + hr<<(uint(h)%64)&x*(ht&y)
	*(*int64)(unsafe.Add(a, uint32(oA))) = sw
	*(*int64)(unsafe.Add(a, uint32(op))) = base.I64_rotl(hs^sw, h)
	hu = g1 + gY + gY<<(uint(h)%64)&x*(g1&y)
	hv = base.I64_rotl(hq^hn, h)
	hw = hv + g7 + g7<<(uint(h)%64)&x*(hv&y)
	hx = base.I64_rotl(hg^hd, av)
	hy = base.I64_rotl(hw^hx, at)
	hz = hu + hy + hy<<(uint(h)%64)&x*(hu&y)
	hA = base.I64_rotl(hz^hv, au)
	sx = hA + hw + hw<<(uint(h)%64)&x*(hA&y)
	hB = base.I64_rotl(sx^hy, av)
	*(*int64)(unsafe.Add(a, uint32(ou))) = hB
	*(*int64)(unsafe.Add(a, uint32(oq))) = sx
	sy = hB + hz + hz<<(uint(h)%64)&x*(hB&y)
	*(*int64)(unsafe.Add(a, uint32(oo))) = sy
	*(*int64)(unsafe.Add(a, uint32(ow))) = base.I64_rotl(sy^hA, h)
	hC = base.I64_rotl(hu^gZ, h)
	hD = hC + ho + ho<<(uint(h)%64)&x*(hC&y)
	hE = base.I64_rotl(hD^g8, at)
	hF = hx + he + he<<(uint(h)%64)&x*(hx&y)
	hG = hE + hF + hF<<(uint(h)%64)&x*(hE&y)
	hH = base.I64_rotl(hG^hC, au)
	sz = hH + hD + hD<<(uint(h)%64)&x*(hH&y)
	hI = base.I64_rotl(sz^hE, av)
	*(*int64)(unsafe.Add(a, uint32(or))) = hI
	*(*int64)(unsafe.Add(a, uint32(oy))) = sz
	sA = hI + hG + hG<<(uint(h)%64)&x*(hI&y)
	*(*int64)(unsafe.Add(a, uint32(ov))) = sA
	*(*int64)(unsafe.Add(a, uint32(ol))) = base.I64_rotl(sA^hH, h)
	hJ = base.I64_rotl(hF^hf, h)
	hK = g0 + hJ + hJ<<(uint(h)%64)&x*(g0&y)
	hL = base.I64_rotl(hK^hp, at)
	hM = hL + g9 + g9<<(uint(h)%64)&x*(hL&y)
	hN = base.I64_rotl(hM^hJ, au)
	sB = hN + hK + hK<<(uint(h)%64)&x*(hN&y)
	hO = base.I64_rotl(sB^hL, av)
	*(*int64)(unsafe.Add(a, uint32(oz))) = hO
	*(*int64)(unsafe.Add(a, uint32(om))) = sB
	sC = hM + hO + hM<<(uint(h)%64)&x*(hO&y)
	*(*int64)(unsafe.Add(a, uint32(os))) = sC
	*(*int64)(unsafe.Add(a, uint32(ot))) = base.I64_rotl(hN^sC, h)
	oB = b2 + 16
	if oB != ox {
		b2 = oB
		goto aD
	}
	base.MemoryCopy(m, nU, Z, int32(1024))
	bk = -1024
aE:
	bl = bk + nU
	b3 = 1024
	oC = bl + b3
	xo = *(*int64)(unsafe.Add(a, uint32(oC)))
	bm = Z + b3 + bk
	xp = *(*int64)(unsafe.Add(a, uint32(bm+b3)))
	*(*int64)(unsafe.Add(a, uint32(oC))) = xo ^ xp
	oD = 1032
	oE = bl + oD
	xq = *(*int64)(unsafe.Add(a, uint32(oE)))
	xr = *(*int64)(unsafe.Add(a, uint32(bm+oD)))
	*(*int64)(unsafe.Add(a, uint32(oE))) = xq ^ xr
	oF = 1040
	oG = bl + oF
	xs = *(*int64)(unsafe.Add(a, uint32(oG)))
	xt = *(*int64)(unsafe.Add(a, uint32(bm+oF)))
	*(*int64)(unsafe.Add(a, uint32(oG))) = xs ^ xt
	oH = 1048
	oI = bl + oH
	xu = *(*int64)(unsafe.Add(a, uint32(oI)))
	xv = *(*int64)(unsafe.Add(a, uint32(bm+oH)))
	*(*int64)(unsafe.Add(a, uint32(oI))) = xu ^ xv
	oJ = bk + 32
	if oJ != 0 {
		bk = oJ
		goto aE
	}
	m.G0 = Z + 2048
	oK = 2048
	b4 = H + oK
	vV = m.G0
	aa = vV - oK
	m.G0 = aa
	oL = 1024
	base.MemoryCopy(m, aa+oL, b4, oL)
	bn = -1024
aF:
	b5 = 1024
	bo = aa + b5 + bn
	oM = bo + b5
	xw = *(*int64)(unsafe.Add(a, uint32(oM)))
	bp = H + bn
	xx = *(*int64)(unsafe.Add(a, uint32(bp+b5)))
	*(*int64)(unsafe.Add(a, uint32(oM))) = xw ^ xx
	oN = 1032
	oO = bo + oN
	xy = *(*int64)(unsafe.Add(a, uint32(oO)))
	xz = *(*int64)(unsafe.Add(a, uint32(bp+oN)))
	*(*int64)(unsafe.Add(a, uint32(oO))) = xy ^ xz
	oP = 1040
	oQ = bo + oP
	xA = *(*int64)(unsafe.Add(a, uint32(oQ)))
	xB = *(*int64)(unsafe.Add(a, uint32(bp+oP)))
	*(*int64)(unsafe.Add(a, uint32(oQ))) = xA ^ xB
	oR = 1048
	oS = bo + oR
	xC = *(*int64)(unsafe.Add(a, uint32(oS)))
	xD = *(*int64)(unsafe.Add(a, uint32(bp+oR)))
	*(*int64)(unsafe.Add(a, uint32(oS))) = xC ^ xD
	oT = bn + 32
	if oT != 0 {
		bn = oT
		goto aF
	}
	oU = 1024
	base.MemoryCopy(m, aa, aa+oU, oU)
	b6 = 0
aG:
	oV = 1024
	Q = aa + oV + b6
	oW = Q + 56
	hP = *(*int64)(unsafe.Add(a, uint32(oW)))
	oX = Q + 24
	sD = *(*int64)(unsafe.Add(a, uint32(oX)))
	i = 1
	z = 8589934590
	A = 4294967295
	hQ = hP + sD + sD<<(uint(i)%64)&z*(hP&A)
	oY = Q + 120
	xE = *(*int64)(unsafe.Add(a, uint32(oY)))
	aw = 32
	hR = base.I64_rotl(hQ^xE, aw)
	oZ = Q + 88
	sE = *(*int64)(unsafe.Add(a, uint32(oZ)))
	hS = hR + sE + sE<<(uint(i)%64)&z*(hR&A)
	ax = 40
	hT = base.I64_rotl(hS^hP, ax)
	hU = hT + hQ + hQ<<(uint(i)%64)&z*(hT&A)
	ay = 48
	hV = base.I64_rotl(hU^hR, ay)
	o0 = Q + 40
	hW = *(*int64)(unsafe.Add(a, uint32(o0)))
	o1 = Q + 8
	sF = *(*int64)(unsafe.Add(a, uint32(o1)))
	hX = hW + sF + sF<<(uint(i)%64)&z*(hW&A)
	o2 = Q + 104
	xF = *(*int64)(unsafe.Add(a, uint32(o2)))
	hY = base.I64_rotl(hX^xF, aw)
	o3 = Q + 72
	sG = *(*int64)(unsafe.Add(a, uint32(o3)))
	hZ = hY + sG + sG<<(uint(i)%64)&z*(hY&A)
	h0 = base.I64_rotl(hZ^hW, ax)
	h1 = h0 + hX + hX<<(uint(i)%64)&z*(h0&A)
	h2 = base.I64_rotl(h1^hY, ay)
	h3 = h2 + hZ + hZ<<(uint(i)%64)&z*(h2&A)
	h4 = base.I64_rotl(h3^h0, i)
	o4 = Q + 32
	h5 = *(*int64)(unsafe.Add(a, uint32(o4)))
	sH = *(*int64)(unsafe.Add(a, uint32(Q)))
	h6 = h5 + sH + sH<<(uint(i)%64)&z*(h5&A)
	o5 = Q + 96
	xG = *(*int64)(unsafe.Add(a, uint32(o5)))
	h7 = base.I64_rotl(h6^xG, aw)
	o6 = Q - -64
	sI = *(*int64)(unsafe.Add(a, uint32(o6)))
	h8 = h7 + sI + sI<<(uint(i)%64)&z*(h7&A)
	h9 = base.I64_rotl(h8^h5, ax)
	ia = h9 + h6 + h6<<(uint(i)%64)&z*(h9&A)
	ib = h4 + ia + ia<<(uint(i)%64)&z*(h4&A)
	ic = base.I64_rotl(hV^ib, aw)
	o7 = Q + 48
	id = *(*int64)(unsafe.Add(a, uint32(o7)))
	o8 = Q + 16
	sJ = *(*int64)(unsafe.Add(a, uint32(o8)))
	ie = id + sJ + sJ<<(uint(i)%64)&z*(id&A)
	o9 = Q + 112
	xH = *(*int64)(unsafe.Add(a, uint32(o9)))
	ig = base.I64_rotl(ie^xH, aw)
	pa = Q + 80
	sK = *(*int64)(unsafe.Add(a, uint32(pa)))
	ih = ig + sK + sK<<(uint(i)%64)&z*(ig&A)
	ii = base.I64_rotl(ih^id, ax)
	ij = ii + ie + ie<<(uint(i)%64)&z*(ii&A)
	ik = base.I64_rotl(ij^ig, ay)
	il = ik + ih + ih<<(uint(i)%64)&z*(ik&A)
	im = ic + il + il<<(uint(i)%64)&z*(ic&A)
	in = base.I64_rotl(im^h4, ax)
	sL = in + ib + ib<<(uint(i)%64)&z*(in&A)
	*(*int64)(unsafe.Add(a, uint32(Q))) = sL
	io = base.I64_rotl(sL^ic, ay)
	*(*int64)(unsafe.Add(a, uint32(oY))) = io
	sM = io + im + im<<(uint(i)%64)&z*(io&A)
	*(*int64)(unsafe.Add(a, uint32(pa))) = sM
	*(*int64)(unsafe.Add(a, uint32(o0))) = base.I64_rotl(in^sM, i)
	ip = hV + hS + hS<<(uint(i)%64)&z*(hV&A)
	iq = base.I64_rotl(il^ii, i)
	ir = iq + h1 + h1<<(uint(i)%64)&z*(iq&A)
	is = base.I64_rotl(ia^h7, ay)
	it = base.I64_rotl(ir^is, aw)
	iu = ip + it + it<<(uint(i)%64)&z*(ip&A)
	iv = base.I64_rotl(iu^iq, ax)
	sN = iv + ir + ir<<(uint(i)%64)&z*(iv&A)
	iw = base.I64_rotl(sN^it, ay)
	*(*int64)(unsafe.Add(a, uint32(o5))) = iw
	*(*int64)(unsafe.Add(a, uint32(o1))) = sN
	sO = iw + iu + iu<<(uint(i)%64)&z*(iw&A)
	*(*int64)(unsafe.Add(a, uint32(oZ))) = sO
	*(*int64)(unsafe.Add(a, uint32(o7))) = base.I64_rotl(sO^iv, i)
	ix = base.I64_rotl(ip^hT, i)
	iy = ix + ij + ij<<(uint(i)%64)&z*(ix&A)
	iz = base.I64_rotl(iy^h2, aw)
	iA = is + h8 + h8<<(uint(i)%64)&z*(is&A)
	iB = iz + iA + iA<<(uint(i)%64)&z*(iz&A)
	iC = base.I64_rotl(iB^ix, ax)
	sP = iC + iy + iy<<(uint(i)%64)&z*(iC&A)
	iD = base.I64_rotl(sP^iz, ay)
	*(*int64)(unsafe.Add(a, uint32(o2))) = iD
	*(*int64)(unsafe.Add(a, uint32(o8))) = sP
	sQ = iD + iB + iB<<(uint(i)%64)&z*(iD&A)
	*(*int64)(unsafe.Add(a, uint32(o6))) = sQ
	*(*int64)(unsafe.Add(a, uint32(oW))) = base.I64_rotl(sQ^iC, i)
	iE = base.I64_rotl(iA^h9, i)
	iF = hU + iE + iE<<(uint(i)%64)&z*(hU&A)
	iG = base.I64_rotl(iF^ik, aw)
	iH = iG + h3 + h3<<(uint(i)%64)&z*(iG&A)
	iI = base.I64_rotl(iH^iE, ax)
	sR = iI + iF + iF<<(uint(i)%64)&z*(iI&A)
	iJ = base.I64_rotl(sR^iG, ay)
	*(*int64)(unsafe.Add(a, uint32(o9))) = iJ
	*(*int64)(unsafe.Add(a, uint32(oX))) = sR
	sS = iH + iJ + iH<<(uint(i)%64)&z*(iJ&A)
	*(*int64)(unsafe.Add(a, uint32(o3))) = sS
	*(*int64)(unsafe.Add(a, uint32(o4))) = base.I64_rotl(iI^sS, i)
	pb = b6 + 128
	if pb != oV {
		b6 = pb
		goto aG
	}
	b7 = 0
aH:
	R = aa + 1024 + b7
	pc = R + 392
	iK = *(*int64)(unsafe.Add(a, uint32(pc)))
	pd = R + 136
	sT = *(*int64)(unsafe.Add(a, uint32(pd)))
	j = 1
	B = 8589934590
	C = 4294967295
	iL = iK + sT + sT<<(uint(j)%64)&B*(iK&C)
	pe = R + 904
	xI = *(*int64)(unsafe.Add(a, uint32(pe)))
	az = 32
	iM = base.I64_rotl(iL^xI, az)
	pf = R + 648
	sU = *(*int64)(unsafe.Add(a, uint32(pf)))
	iN = iM + sU + sU<<(uint(j)%64)&B*(iM&C)
	aA = 40
	iO = base.I64_rotl(iN^iK, aA)
	iP = iO + iL + iL<<(uint(j)%64)&B*(iO&C)
	aB = 48
	iQ = base.I64_rotl(iP^iM, aB)
	pg = R + 264
	iR = *(*int64)(unsafe.Add(a, uint32(pg)))
	ph = R + 8
	sV = *(*int64)(unsafe.Add(a, uint32(ph)))
	iS = iR + sV + sV<<(uint(j)%64)&B*(iR&C)
	pi = R + 776
	xJ = *(*int64)(unsafe.Add(a, uint32(pi)))
	iT = base.I64_rotl(iS^xJ, az)
	pj = R + 520
	sW = *(*int64)(unsafe.Add(a, uint32(pj)))
	iU = iT + sW + sW<<(uint(j)%64)&B*(iT&C)
	iV = base.I64_rotl(iU^iR, aA)
	iW = iV + iS + iS<<(uint(j)%64)&B*(iV&C)
	iX = base.I64_rotl(iW^iT, aB)
	iY = iX + iU + iU<<(uint(j)%64)&B*(iX&C)
	iZ = base.I64_rotl(iY^iV, j)
	pk = R + 256
	i0 = *(*int64)(unsafe.Add(a, uint32(pk)))
	sX = *(*int64)(unsafe.Add(a, uint32(R)))
	i1 = i0 + sX + sX<<(uint(j)%64)&B*(i0&C)
	pl = R + 768
	xK = *(*int64)(unsafe.Add(a, uint32(pl)))
	i2 = base.I64_rotl(i1^xK, az)
	pm = R + 512
	sY = *(*int64)(unsafe.Add(a, uint32(pm)))
	i3 = i2 + sY + sY<<(uint(j)%64)&B*(i2&C)
	i4 = base.I64_rotl(i3^i0, aA)
	i5 = i4 + i1 + i1<<(uint(j)%64)&B*(i4&C)
	i6 = iZ + i5 + i5<<(uint(j)%64)&B*(iZ&C)
	i7 = base.I64_rotl(iQ^i6, az)
	pn = R + 384
	i8 = *(*int64)(unsafe.Add(a, uint32(pn)))
	po = 128
	pp = R + po
	sZ = *(*int64)(unsafe.Add(a, uint32(pp)))
	i9 = i8 + sZ + sZ<<(uint(j)%64)&B*(i8&C)
	pq = R + 896
	xL = *(*int64)(unsafe.Add(a, uint32(pq)))
	ja = base.I64_rotl(i9^xL, az)
	pr = R + 640
	s0 = *(*int64)(unsafe.Add(a, uint32(pr)))
	jb = ja + s0 + s0<<(uint(j)%64)&B*(ja&C)
	jc = base.I64_rotl(jb^i8, aA)
	jd = jc + i9 + i9<<(uint(j)%64)&B*(jc&C)
	je = base.I64_rotl(jd^ja, aB)
	jf = je + jb + jb<<(uint(j)%64)&B*(je&C)
	jg = i7 + jf + jf<<(uint(j)%64)&B*(i7&C)
	jh = base.I64_rotl(jg^iZ, aA)
	s1 = jh + i6 + i6<<(uint(j)%64)&B*(jh&C)
	*(*int64)(unsafe.Add(a, uint32(R))) = s1
	ji = base.I64_rotl(s1^i7, aB)
	*(*int64)(unsafe.Add(a, uint32(pe))) = ji
	s2 = ji + jg + jg<<(uint(j)%64)&B*(ji&C)
	*(*int64)(unsafe.Add(a, uint32(pr))) = s2
	*(*int64)(unsafe.Add(a, uint32(pg))) = base.I64_rotl(jh^s2, j)
	jj = iQ + iN + iN<<(uint(j)%64)&B*(iQ&C)
	jk = base.I64_rotl(jf^jc, j)
	jl = jk + iW + iW<<(uint(j)%64)&B*(jk&C)
	jm = base.I64_rotl(i5^i2, aB)
	jn = base.I64_rotl(jl^jm, az)
	jo = jj + jn + jn<<(uint(j)%64)&B*(jj&C)
	jp = base.I64_rotl(jo^jk, aA)
	s3 = jp + jl + jl<<(uint(j)%64)&B*(jp&C)
	jq = base.I64_rotl(s3^jn, aB)
	*(*int64)(unsafe.Add(a, uint32(pl))) = jq
	*(*int64)(unsafe.Add(a, uint32(ph))) = s3
	s4 = jq + jo + jo<<(uint(j)%64)&B*(jq&C)
	*(*int64)(unsafe.Add(a, uint32(pf))) = s4
	*(*int64)(unsafe.Add(a, uint32(pn))) = base.I64_rotl(s4^jp, j)
	jr = base.I64_rotl(jj^iO, j)
	js = jr + jd + jd<<(uint(j)%64)&B*(jr&C)
	jt = base.I64_rotl(js^iX, az)
	ju = jm + i3 + i3<<(uint(j)%64)&B*(jm&C)
	jv = jt + ju + ju<<(uint(j)%64)&B*(jt&C)
	jw = base.I64_rotl(jv^jr, aA)
	s5 = jw + js + js<<(uint(j)%64)&B*(jw&C)
	jx = base.I64_rotl(s5^jt, aB)
	*(*int64)(unsafe.Add(a, uint32(pi))) = jx
	*(*int64)(unsafe.Add(a, uint32(pp))) = s5
	s6 = jx + jv + jv<<(uint(j)%64)&B*(jx&C)
	*(*int64)(unsafe.Add(a, uint32(pm))) = s6
	*(*int64)(unsafe.Add(a, uint32(pc))) = base.I64_rotl(s6^jw, j)
	jy = base.I64_rotl(ju^i4, j)
	jz = iP + jy + jy<<(uint(j)%64)&B*(iP&C)
	jA = base.I64_rotl(jz^je, az)
	jB = jA + iY + iY<<(uint(j)%64)&B*(jA&C)
	jC = base.I64_rotl(jB^jy, aA)
	s7 = jC + jz + jz<<(uint(j)%64)&B*(jC&C)
	jD = base.I64_rotl(s7^jA, aB)
	*(*int64)(unsafe.Add(a, uint32(pq))) = jD
	*(*int64)(unsafe.Add(a, uint32(pd))) = s7
	s8 = jB + jD + jB<<(uint(j)%64)&B*(jD&C)
	*(*int64)(unsafe.Add(a, uint32(pj))) = s8
	*(*int64)(unsafe.Add(a, uint32(pk))) = base.I64_rotl(jC^s8, j)
	ps = b7 + 16
	if ps != po {
		b7 = ps
		goto aH
	}
	base.MemoryCopy(m, b4, aa, int32(1024))
	bq = -1024
aI:
	br = bq + b4
	b8 = 1024
	pt = br + b8
	xM = *(*int64)(unsafe.Add(a, uint32(pt)))
	bs = aa + b8 + bq
	xN = *(*int64)(unsafe.Add(a, uint32(bs+b8)))
	*(*int64)(unsafe.Add(a, uint32(pt))) = xM ^ xN
	pu = 1032
	pv = br + pu
	xO = *(*int64)(unsafe.Add(a, uint32(pv)))
	xP = *(*int64)(unsafe.Add(a, uint32(bs+pu)))
	*(*int64)(unsafe.Add(a, uint32(pv))) = xO ^ xP
	pw = 1040
	px = br + pw
	xQ = *(*int64)(unsafe.Add(a, uint32(px)))
	xR = *(*int64)(unsafe.Add(a, uint32(bs+pw)))
	*(*int64)(unsafe.Add(a, uint32(px))) = xQ ^ xR
	py = 1048
	pz = br + py
	xS = *(*int64)(unsafe.Add(a, uint32(pz)))
	xT = *(*int64)(unsafe.Add(a, uint32(bs+py)))
	*(*int64)(unsafe.Add(a, uint32(pz))) = xS ^ xT
	pA = bq + 32
	if pA != 0 {
		bq = pA
		goto aI
	}
	m.G0 = aa + 2048
	s9 = r6
	goto aA
ao:
	bF = aJ
	goto ap
aq:
	if ab == 0 {
		goto aJ
	}
	pC = bf * lT
	if aJ == bF {
		goto aK
	}
	aM = pC - base.B2i32(ac == 0)
	aQ = 0
	goto d
aJ:
	aM = ac - 1
	aQ = 0
	goto d
aK:
	aM = ac + pC - 1
	aQ = 0
	goto d
ar:
	pD = ac + aN - 1
	goto as
au:
	bw = -1024
aL:
	bx = bw + W
	pP = 1024
	pQ = bx + pP
	x3 = *(*int64)(unsafe.Add(a, uint32(pQ)))
	by = bw + cb
	x4 = *(*int64)(unsafe.Add(a, uint32(by+pP)))
	*(*int64)(unsafe.Add(a, uint32(pQ))) = x3 ^ x4
	pR = 1032
	pS = bx + pR
	x5 = *(*int64)(unsafe.Add(a, uint32(pS)))
	x6 = *(*int64)(unsafe.Add(a, uint32(by+pR)))
	*(*int64)(unsafe.Add(a, uint32(pS))) = x5 ^ x6
	pT = 1040
	pU = bx + pT
	x7 = *(*int64)(unsafe.Add(a, uint32(pU)))
	x8 = *(*int64)(unsafe.Add(a, uint32(by+pT)))
	*(*int64)(unsafe.Add(a, uint32(pU))) = x7 ^ x8
	pV = 1048
	pW = bx + pV
	x9 = *(*int64)(unsafe.Add(a, uint32(pW)))
	ya = *(*int64)(unsafe.Add(a, uint32(by+pV)))
	*(*int64)(unsafe.Add(a, uint32(pW))) = x9 ^ ya
	pX = bw + 32
	if pX != 0 {
		bw = pX
		goto aL
	}
	goto av
X:
	cj = qJ<<11 + qI - 1024
	qM = 1
aM:
	bC = 0
aN:
	qN = 1024
	aP = ad + qN + bC
	ys = *(*int64)(unsafe.Add(a, uint32(aP)))
	bD = bC + cj
	yt = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = ys ^ yt
	qO = 8
	qP = aP + qO
	yu = *(*int64)(unsafe.Add(a, uint32(qP)))
	yv = *(*int64)(unsafe.Add(a, uint32(bD+qO)))
	*(*int64)(unsafe.Add(a, uint32(qP))) = yu ^ yv
	qQ = 16
	qR = aP + qQ
	yw = *(*int64)(unsafe.Add(a, uint32(qR)))
	yx = *(*int64)(unsafe.Add(a, uint32(bD+qQ)))
	*(*int64)(unsafe.Add(a, uint32(qR))) = yw ^ yx
	qS = 24
	qT = aP + qS
	yy = *(*int64)(unsafe.Add(a, uint32(qT)))
	yz = *(*int64)(unsafe.Add(a, uint32(bD+qS)))
	*(*int64)(unsafe.Add(a, uint32(qT))) = yy ^ yz
	qU = bC + 32
	if qU != qN {
		bC = qU
		goto aN
	}
	qV = qM + 1
	if qV != qL {
		cj = cj + qK
		qM = qV
		goto aM
	}
	goto Y
Z:
	Fn15848(m, qY, qX, 8988498, 781)
	a = m.M
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn19958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, cT, c, E, aW, aX, aY, cU, af, ag, aZ, cV, j, a0, cW, cX int32
	var cY, cZ, ah, a1, a2, F, ai, a3, c0, c1, b, c2, k, c3, aj, ak int32
	var c4, c5, c6, c7, a4, a5, c8, c9, a6, da, db, dc, dd, a7, a8, de int32
	var df, dg, dh, di, a9, dj, dk, dl, dm, dn, ba, do, al, n, am, G int32
	var bb, dp, dq, dr, bc, ds, bd, be, dt, bf, o, w, bg, du, an, dv int32
	var bh, dw, dx, dy, dz, dA, bi, dB, dC, bj, dD, dE, bk, bl, dF, dG int32
	var bm, dH, dI, bn, dJ, g, ao, h, ap, bo, dK, dL, dM, dN, H, bp int32
	var dO, bq, dP, dQ, dR, br, dS, dT, dU, bs, dV, bt, aq, bu, dW, dX int32
	var dY, x, I, bv, bw, dZ, bx, d0, d1, by, e, d2, bz, bA, d3, d4 int32
	var ar, d5, as, bB, bC, J, bD, at, y, K, bE, L, bF, d6, d7, bG int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, bH, ei, bI, N, bJ, bK int32
	var O, au, ej, bL, bM, bN, bO, bP, ek, el, P, Q, av, R, bQ, aw int32
	var ax, bR, bS, z, ay, az, bT, bU, S, bV, aA, em, aB, en, bW, bX int32
	var d, bY, aC, eo, ep, bZ, b0, eq, er, b1, b2, es, et, b3, b4, eu int32
	var ev, b5, b6, ew, ex, b7, b8, ey, ez, b9, ca, eA, eB, cb, cc, eC int32
	var eD, aD, cd, ce, aE, aF, aG, cf, cg, T, aH, ch, eE, eF, aI, eG int32
	var p, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ci, cj, eR, ck, eS int32
	var cl, aJ, eT, cm, cn, aK, co, cp, eU, cq, aL, cr, eV, eW, eX, eY int32
	var q, A, eZ, e0, e1, B, r, aM, U, aN, e2, cs, e3, e4, e5, V int32
	var W, ct, l, s, cu, aO, cv, X, e6, Y, e7, cw, cx, C, t, Z int32
	var e8, cy, cz, cA, cB, cC, e9, cD, cE, fa, cF, cG, fb, fc, cH, cI int32
	var fd, fe, i, ff, cJ, fg, fh, fi, aa, cK, ab, aP, fj, fk, fl, cL int32
	var fm, f int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, u, fz, fA, fB int64
	var aQ, aR, D, ac, v, aS, cM, cN, fC, cO, aT, cP, fD, ad, aU, cQ int64
	var aV, cR, cS, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	_, _, _, _, _ = dg, dl, dM, eL, eN
	ae = 0
	cT = m.G0
	c = cT - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	if l3 == ae {
		goto q
	}
	E = l1
	aW = ae
	aX = c + 12
r:
	aY = *(*int32)(unsafe.Add(a, uint32(E)+24))
	cU = base.B2i32(uint32(aY) <= uint32(l2))
	if uint32(aY) <= uint32(l2) {
		goto s
	}
	af = aX
t:
	ag = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	aZ = aW + cU
	if ag != 0 {
		E = ag
		aW = aZ
		aX = af
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = cV
	a0 = aZ
u:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = cW + a0
	cX = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if cX == 1 {
		goto v
	}
w:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = *(*int32)(unsafe.Add(a, uint32(c2)))
	fo = *(*int64)(unsafe.Add(a, uint32(k)))
	fp = *(*int64)(unsafe.Add(a, uint32(b+60)))
	fq = *(*int64)(unsafe.Add(a, uint32(k+8)))
	fr = *(*int64)(unsafe.Add(a, uint32(b+68)))
	fs = *(*int64)(unsafe.Add(a, uint32(k+16)))
	ft = *(*int64)(unsafe.Add(a, uint32(b+76)))
	fu = *(*int64)(unsafe.Add(a, uint32(k+24)))
	fv = *(*int64)(unsafe.Add(a, uint32(b+84)))
	fw = *(*int64)(unsafe.Add(a, uint32(k+32)))
	fx = *(*int64)(unsafe.Add(a, uint32(b+92)))
	fy = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if fn^fo|(fp^fq)|(fr^fs|(ft^fu))|(fv^fw|(fx^fy)) == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = c3 + 1
y:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if c4 == 0 {
		goto z
	}
A:
	n = base.I32_wrap_i64(u)
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1793045081851592503
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(u)
	fz = int64(uint64(u) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(fz)
	fA = int64(uint64(u) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(fA)
	fB = int64(uint64(u) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(fB)
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bb = 8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(uint32((G^base.I32_rotr(G, int32(16)))&-16711936)>>(uint(bb)%32)) ^ base.I32_rotr(G, bb)
	if G == 0 {
		goto B
	}
C:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	dr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = bc + ds
	be = dr + (bd + bc)
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+84))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bf = dt + bd + be
	o = be + base.I32_wrap_i64(aQ) + bf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	w = bf + base.I32_wrap_i64(int64(uint64(aQ)>>32)) + o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(w)
	bg = 8
	du = int32(uint32(o) >> (uint(bg) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(du)
	an = 16
	dv = int32(uint32(o) >> (uint(an) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(dv)
	bh = 24
	dw = int32(uint32(o) >> (uint(bh) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(dw)
	dx = int32(uint32(w) >> (uint(bg) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(dx)
	dy = int32(uint32(w) >> (uint(an) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(dy)
	dz = int32(uint32(w) >> (uint(bh) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(dz)
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(dA)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(bi)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bj = m.T0[dC].(func(*base.Module, int32, int32, int32, int64) int32)(m, bi, c+an, 32, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bj != 0 {
		f = bj
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if dE == 0 {
		goto e
	}
	bk = int32(uint32(ak)>>2) & 3
	if bk == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bl)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	bm = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, bl, bk)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if bm != 0 {
		f = bm
		goto b
	}
e:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != dI {
		goto D
	}
	g = b + 52
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	aR = 32
	D = (u<<(uint(aR)%64) + 103079215104) >> (uint(aR) % 64)
	h = j
	ac = D*base.I64_extend_i32_u(am) + aR
	ap = am
	bo = ae
E:
	if aj == 0 {
		goto k
	}
	if l3 != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dM = Fn20187(m, b, dL, c+16)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(H) < uint32(aj) {
		goto k
	}
	bp = 1
	dO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(H) <= uint32(dO-bp) {
		goto H
	}
I:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	br = m.T0[dR].(func(*base.Module, int32, int32, int32, int64) int32)(m, bq, dP, n, D*base.I64_extend_i32_u(H-bp)+56)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if br != 0 {
		f = br
		goto b
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+28)))
	dU = dT & 65471
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(dU)
	v = ac
	x = ap
	I = bo
J:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bv != 0 {
		h = bv
		ac = v
		ap = x
		bo = I
		goto E
	}
	if l3 == 0 {
		goto K
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dZ != 0 {
		goto L
	}
M:
	ci = ak & 3
	if ci == 0 {
		goto N
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if eR == 0 {
		goto O
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(eS)+44))
	if cl != 0 {
		goto P
	}
	aT = 4096
Q:
	cP = aT + v - 1
	fD = base.I64_rem_s(cP, aT)
	ad = cP - fD
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ad
	aK = 0
	if v < ad {
		goto R
	}
	aL = aK
S:
	if v != ad {
		q = aL
		A = aK
		goto l
	}
	cr = aL
T:
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+20))
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, ao, ci)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	q = cr
	A = eX
l:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if eZ == 0 {
		B = q
		r = A
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aV < 0 {
		B = q
		r = A
		goto f
	}
	cR = D*base.I64_extend_i32_u(q+x) + 32
	if aV < cR {
		goto U
	}
	cS = aV
V:
	Fn20207(m, b, cS)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(e1)
	B = q
	r = A
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == 0 {
		l = r
		s = aM
		goto g
	}
	if r != 0 {
		l = r
		s = aM
		goto g
	}
	U = j
	aN = aM
W:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+28)))
	if e2&64 != 0 {
		goto X
	}
	V = 0
	W = aN
Y:
	ct = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if ct == 0 {
		l = V
		s = W
		goto g
	}
	if V == 0 {
		U = ct
		aN = W
		goto W
	}
	l = V
	s = W
g:
	cu = base.B2i32(l == 0)
	if l != 0 {
		goto Z
	}
	if B <= 0 {
		goto aa
	}
	aO = B
	cv = s
ab:
	X = cv + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	Y = Fn20195(m, b, X, e6)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cw = base.B2i32(Y == 0)
	if Y != 0 {
		C = Y
		t = X
		Z = cw
		goto h
	}
	cx = 1
	if uint32(cx) < uint32(aO) {
		aO = aO - cx
		cv = X
		goto ab
	}
	C = Y
	t = X
	Z = cw
h:
	if Z != 0 {
		goto ac
	}
	if C != 0 {
		f = C
		goto b
	}
m:
	aa = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if cK == aa {
		f = aa
		goto b
	}
	if j == 0 {
		f = aa
		goto b
	}
	ab = j
	aP = cK
ad:
	if aP != 0 {
		goto ae
	}
n:
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if cL == 0 {
		f = aa
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ab = cL
	aP = fm
	goto ad
q:
	j = l1
	a0 = 1
	goto u
s:
	af = E + 16
	goto t
v:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(cZ)+112))
	a1 = 16
	a2 = -16711936
	F = 8
	ai = int32(uint32((ah^base.I32_rotr(ah, a1))&a2)>>(uint(F)%32)) ^ base.I32_rotr(ah, F) + 1
	a3 = int32(uint32((ai^base.I32_rotr(ai, a1))&a2)>>(uint(F)%32)) ^ base.I32_rotr(ai, F)
	*(*int32)(unsafe.Add(a, uint32(cY)+24)) = a3
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c0)+92)) = a3
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c1)+96)) = -862638592
	goto w
x:
	aj = 0
	goto y
b:
	m.G0 = c + 80
	return f
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if c5 == 0 {
		goto c
	}
	Fn19883(m, 4, c+76)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if c7 != 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+56))
	a6 = m.T0[c9].(func(*base.Module, int32, int32, int32, int32) int32)(m, a4, a5, a5, 10)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	switch a6 {
	case 0:
		goto o
	default:
		al = a6
	case 5:
		goto c
	}
af:
	if al != 0 {
		f = al
		goto b
	}
	goto A
c:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if di == 0 {
		goto ag
	}
ah:
	dn = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
ai:
	ba = Fn20171(m, b, c+76, 1, c+16)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if ba == -1 {
		goto ai
	}
	al = ba
	goto af
a:
	return 0
o:
	db = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Fn20205(m, b, db)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if dd != 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = 4
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+56))
	dg = m.T0[df].(func(*base.Module, int32, int32, int32, int32) int32)(m, a7, a8, a8, 9)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto c
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(a9)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+56))
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, 3, 1, 5)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ah
B:
	Fn19883(m, 8, b+84)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 71645
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	bn = 11
	Fn19851(m, bn, 9005116, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	f = bn
	goto b
i:
	bu = Fn20206(m, c+48, h, aq, ac)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bu != 0 {
		f = bu
		goto b
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(h)+28)))
	dY = dX | 64
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(dY)
	v = ac + D
	x = ap + 1
	I = h
	goto J
k:
	bs = 0
	if l3 == bs {
		aq = bs
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dV != 0 {
		goto aj
	}
	bt = l2
ak:
	aq = bt
	goto i
F:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dK == 0 {
		aq = l2
		goto i
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto I
aj:
	bt = 0
	goto ak
j:
	f = 7
	goto b
K:
	bw = 0
	B = bw
	r = bw
	goto f
L:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d0 = Fn19861(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if bx < -23 {
		goto j
	}
	if d0 != 0 {
		goto j
	}
	by = bx + 24
	aS = base.I64_extend_i32_u(by)
	e = Fn19863(m, aS)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bA == 1 {
		goto al
	}
	cM = base.I64_extend_i32_u(bA-2)*aS + 48
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	ar = m.T0[d4].(func(*base.Module, int32, int32, int32, int64) int32)(m, bz, e, 8, cM)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = 16
	bC = -16711936
	J = 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = int32(uint32((as^base.I32_rotr(as, bB))&bC)>>(uint(J)%32)) ^ base.I32_rotr(as, J)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = int32(uint32((at^base.I32_rotr(at, bB))&bC)>>(uint(J)%32)) ^ base.I32_rotr(at, J)
	if ar != 0 {
		p = ar
		goto d
	}
	if uint32(x) < uint32(bD) {
		p = ar
		goto d
	}
	y = b + 76
	K = e + 24
	bE = c + 16 | 8
	L = bD + 1
an:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cN = base.I64_extend_i32_u(L-2)*aS + 32
	d6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	bG = m.T0[d7].(func(*base.Module, int32, int32, int32, int64) int32)(m, bF, e, by, cN)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if bG != 0 {
		p = bG
		goto d
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(eg)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ef)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ee)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ed)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ec)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(eb)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d9)
	eh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eh == 0 {
		goto ao
	}
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(bE))) = cO
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ch)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	aI = m.T0[eF].(func(*base.Module, int32, int32, int32, int64) int32)(m, ch, c+16, 24, cN)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if uint32(x) < uint32(L) {
		p = aI
		goto d
	}
	if aI == 0 {
		L = L + 1
		goto an
	}
	p = aI
d:
	eH = *(*int32)(unsafe.Add(a, _consts[93]))
	if eH != 0 {
		goto aq
	}
ar:
	eP = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[eP].(func(*base.Module, int32))(m, e)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto b
	}
	goto M
al:
	cM = 24
	goto am
ao:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fC
	bH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bI != 0 {
		goto as
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = N
	bM = ej
at:
	bN = bL + (bH + ei)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM + bH + bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bP = 0
	if y == bP {
		goto au
	}
	ek = *(*int32)(unsafe.Add(a, uint32(y)+4))
	el = *(*int32)(unsafe.Add(a, uint32(y)))
	P = ek
	Q = el
av:
	av = K + bO
	if base.B2i32(bI == 0) == 0 {
		goto aw
	}
	if bO&63 != 0 {
		goto ax
	}
	d = K
	bY = Q
	aC = P
ay:
	eo = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = ep + (bY + aC)
	b0 = eo + aC + bZ
	eq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	er = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b1 = bZ + er + b0
	b2 = b0 + eq + b1
	es = *(*int32)(unsafe.Add(a, uint32(d+20)))
	et = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b3 = b1 + et + b2
	b4 = b2 + es + b3
	eu = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ev = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b5 = b3 + ev + b4
	b6 = b4 + eu + b5
	ew = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ex = *(*int32)(unsafe.Add(a, uint32(d+32)))
	b7 = b5 + ex + b6
	b8 = b6 + ew + b7
	ey = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ez = *(*int32)(unsafe.Add(a, uint32(d+40)))
	b9 = b7 + ez + b8
	ca = b8 + ey + b9
	eA = *(*int32)(unsafe.Add(a, uint32(d+52)))
	eB = *(*int32)(unsafe.Add(a, uint32(d+48)))
	cb = b9 + eB + ca
	cc = ca + eA + cb
	eC = *(*int32)(unsafe.Add(a, uint32(d+60)))
	eD = *(*int32)(unsafe.Add(a, uint32(d+56)))
	aD = cb + eD + cc
	cd = cc + eC + aD
	ce = d - -64
	if uint32(ce) < uint32(av) {
		d = ce
		bY = aD
		aC = cd
		goto ay
	}
	aE = aD
	aF = cd
p:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cf = 16
	cg = -16711936
	T = 8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32((aG^base.I32_rotr(aG, cf))&cg)>>(uint(T)%32)) ^ base.I32_rotr(aG, T)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = int32(uint32((aH^base.I32_rotr(aH, cf))&cg)>>(uint(T)%32)) ^ base.I32_rotr(aH, T)
	goto ap
as:
	bJ = 16
	bK = -16711936
	O = 8
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = int32(uint32((N^base.I32_rotr(N, bJ))&bK)>>(uint(O)%32)) ^ base.I32_rotr(N, O)
	bM = int32(uint32((au^base.I32_rotr(au, bJ))&bK)>>(uint(O)%32)) ^ base.I32_rotr(au, O)
	goto at
au:
	P = bP
	Q = 0
	goto av
aw:
	R = K
	bQ = Q
	aw = P
az:
	ax = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bR = 16
	bS = -16711936
	z = 8
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	az = bQ + aw + (int32(uint32((ay^base.I32_rotr(ay, bR))&bS)>>(uint(z)%32)) ^ base.I32_rotr(ay, z))
	bT = int32(uint32((ax^base.I32_rotr(ax, bR))&bS)>>(uint(z)%32)) ^ base.I32_rotr(ax, z) + aw + az
	bU = R + z
	if uint32(bU) < uint32(av) {
		R = bU
		bQ = az
		aw = bT
		goto az
	}
	aE = az
	aF = bT
	goto p
ax:
	S = K
	bV = Q
	aA = P
aA:
	em = *(*int32)(unsafe.Add(a, uint32(S)))
	aB = em + (bV + aA)
	en = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bW = aB + (en + aA)
	bX = S + 8
	if uint32(bX) < uint32(av) {
		S = bX
		bV = aB
		aA = bW
		goto aA
	}
	aE = aB
	aF = bW
	goto p
aq:
	eI = *(*int32)(unsafe.Add(a, _consts[95]))
	eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = 25702016
	eM = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = eM - eJ
	eN = 25702052
	eO = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = eO - 1
	goto ar
N:
	cj = 0
	q = cj
	A = cj
	goto l
O:
	cr = 0
	goto T
P:
	aJ = m.T0[cl].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if 65536 <= uint32(aJ) {
		goto aB
	}
	cm = aJ
aC:
	if aJ < 32 {
		goto aD
	}
	cn = cm
aE:
	aT = base.I64_extend_i32_u(cn)
	goto Q
aB:
	cm = 65536
	goto aC
aD:
	cn = 512
	goto aE
R:
	co = aK
	aU = v
aF:
	cp = Fn20206(m, c+48, I, l2, aU)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if cp != 0 {
		f = cp
		goto b
	}
	cq = co + 1
	cQ = D + aU
	if cQ < ad {
		co = cq
		aU = cQ
		goto aF
	}
	aL = cq
	goto S
U:
	cS = cR
	goto V
X:
	cs = aN + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(U)+24))
	e4 = Fn20195(m, b, cs, e3)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	V = e4
	W = cs
	goto Y
Z:
	C = l
	t = s
	Z = cu
	goto h
aa:
	C = l
	t = s
	Z = cu
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	e8 = n&65280 | int32(uint32(n)>>16)
	*(*uint16)(unsafe.Add(a, uint32(b)+66)) = uint16(e8)
	if l3 == 0 {
		goto m
	}
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cy)
	cz = 3007000
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cA + cy
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cC = cA + cB + 6014001
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cD = cB + e9 + cC + cz
	cE = cC + t + cD
	fa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cF = l2 + cD + cE
	cG = cE + fa + cF
	fb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = cF + fc + cG
	cI = cG + fb + cH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	fd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH + fd + cI
	fe = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(fe)))
	fE = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = fJ
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if ff != 2 {
		goto aG
	}
aH:
	fK = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i))) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto m
aG:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+60))
	m.T0[fh].(func(*base.Module, int32))(m, cJ)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto aH
ae:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Fn20179(m, aP, fj, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn20044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32 {
	a := m.M
	var q, b0, b, b1, b2, b3, b4, aC, b5, b6, aD, b7, V, b8, b9, ca int32
	var cb, cc, W, cd, ce, cf, X, cg, ch, ci, cj, Y, aE, r, e, y int32
	var Z, aa, ab, aF, ck, cl, cm, i, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, aG, z, aH, aI, A, aJ, ac int32
	var cE, cF, ad, cG, cH, ae, aK, af, cI, cJ, f, cK, aL, aM, ag, ah int32
	var aN, ai, aO, aj, cL, cM, cN, cO, aP, ak, n, al, aQ, cP, B, aR int32
	var aS, aT, am, cQ, aU, aV, C, cR, aW, aX, aY, aZ, cS, cT, an, ao int32
	var ap, a0, cU, cV, a1, a2, a3, a4, D, a5, cW, cX, aq, ar, as, a6 int32
	var cY, cZ, a7, a8, g, c0, c1, E, c2, a9, F, u, G, ba, bb, bc int32
	var s, bd, H, c3, be, c4, bf, c5, bg, c6, I, at, bh, bi, bj, au int32
	var bk, c7, av, bl, J, bm, K, bn, L, N, O, bo, bp, bq, br, t int32
	var bs, v, bt, bu, bv, bw, bx, by, bz, bA, P, aw, bB, bC, bD, ax int32
	var bE, bF, bG, bH, ay, bI, Q, bJ, az, c8, c9, d, da, bK, bL, bM int32
	var aA, db, dc, dd, de, w, R, df, dg, dh, di, dj, dk, bN, dl, c int32
	var j, dm, dn, bO, do, dp, dq, dr, ds, k, bP, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, aB, dP, dQ, x, bQ, dR, S, dS, bR, bS, l, T, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, o, h, bT, bU, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, bV int32
	var bW, bX, bY, bZ, U, p int64
	_, _, _, _, _, _, _, _, _ = ce, cy, cA, dc, dU, d8, ea, eq, es
	q = 0
	b0 = m.G0
	b = b0 - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = q
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	if l0 != 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b3 != 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, _consts[98]))
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Y = ci
H:
	if Y != 0 {
		r = Y
		goto l
	}
	aE = 0
I:
	e = aE
	y = 1
m:
	Z = base.B2i32(l5 != 0)
	aa = q
	ab = q
J:
	aF = 0
	base.MemoryFill(m, b+68, aF, int32(132))
	base.MemoryFill(m, b+272, aF, int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = b - -64
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if cl != 0 {
		goto K
	}
L:
	if y != 0 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if i == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(cn) <= uint32(i) {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(co) <= uint32(i) {
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(i) < uint32(cq) {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = i
d:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aG
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z <= aG {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = 0
	if z != 1 {
		goto N
	}
	aK = aI
O:
	af = *(*int32)(unsafe.Add(a, uint32(aH+aK<<4)+4))
	if af == 0 {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cJ
h:
	f = Fn20045(m, b - -64, 0, l2, l1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if aL == 1 {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aM&128 != 0 {
		goto Q
	}
	if aM&96 != 0 {
		goto R
	}
	if aL == 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = 0
	aN = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if aN == ah {
		goto T
	}
	ai = ag + 12
	aO = -1
U:
	aj = aO + 1
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cL != aN {
		ai = ai + 16
		aO = aj
		goto U
	}
	if aj != 1 {
		ak = ag
		n = aj
		al = ah
		goto p
	}
	cM = Fn19935(m, b - -64)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = 1
	ak = cO
	n = aP
	al = aP
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	aQ = n << 4
	cP = *(*int32)(unsafe.Add(a, uint32(ak+aQ)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cP
	B = 0
	if l3 == B {
		C = B
		goto q
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aR == 0 {
		C = B
		goto q
	}
	aS = aR
	aT = B
	am = l3 + 1
V:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS&255)+uint32(_consts[99]))))
	aU = cQ + aT
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aV != 0 {
		aS = aV
		aT = aU
		am = am + 1
		goto V
	}
	C = aU
q:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(f)+34)))
	aW = C & 255
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+C&15)+64)))
	aZ = aX + aY*12
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+7)))
	if aW != cS {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	an = cT
	ao = l3
W:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap == a0 {
		goto X
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[99]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[99]))))
	if cU != cV {
		goto r
	}
Y:
	a1 = 1
	an = an + a1
	ao = ao + a1
	goto W
l:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(r))) = U
	e = r
	y = 0
	goto m
F:
	b1 = Fn19876(m, l0, 32)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		Y = b1
		goto H
	}
a:
	return 0
G:
	b4 = *(*int32)(unsafe.Add(a, _consts[100]))
	aC = m.T0[b4].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(b6) <= 31 {
		goto Z
	}
aa:
	bW = *(*int64)(unsafe.Add(a, _consts[102]))
	if bW <= 0 {
		goto j
	}
	bX = base.I64_extend_i32_s(aC)
	bY = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	if bW-bX <= bY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
j:
	b7 = *(*int32)(unsafe.Add(a, _consts[98]))
	V = m.T0[b7].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if V == 0 {
		aE = q
		goto I
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[95]))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[96]))
	W = ca + cc
	*(*int32)(unsafe.Add(a, _consts[96])) = W
	cd = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(cd) < uint32(W) {
		goto ac
	}
ad:
	ce = 25702052
	cf = *(*int32)(unsafe.Add(a, _consts[97]))
	X = cf + 1
	*(*int32)(unsafe.Add(a, _consts[97])) = X
	cg = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(cg) < uint32(X) {
		goto ae
	}
af:
	r = V
	goto l
Z:
	*(*int32)(unsafe.Add(a, _consts[101])) = 32
	goto aa
ab:
	aD = 1
	*(*int32)(unsafe.Add(a, _consts[103])) = aD
	bZ = *(*int64)(unsafe.Add(a, _consts[106]))
	if bZ == 0 {
		goto j
	}
	if bY < bZ-bX {
		goto j
	}
	e = q
	y = aD
	goto m
ac:
	*(*int32)(unsafe.Add(a, _consts[104])) = W
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[105])) = X
	goto af
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	bT = 0
	if h != 0 {
		goto ag
	}
	bU = bT
ah:
	Fn19930(m, l0, o, bU, b)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	if l0 == 0 {
		goto s
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ef) <= uint32(h) {
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(eg) <= uint32(h) {
		goto ai
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(h) < uint32(ei) {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(h))) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = h
e:
	Fn19936(m, b - -64)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if o == 0 {
		goto aj
	}
u:
	ey = Fn19916(m, l0, o)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bV = ey
ak:
	m.G0 = b + 352
	return bV
c:
	if y != 0 {
		o = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T != 0 {
		goto al
	}
am:
	if l0 == 0 {
		goto v
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(dX) <= uint32(e) {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(dY) <= uint32(e) {
		goto an
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(e) < uint32(d0) {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = d1
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = e
	o = l
	goto b
i:
	bR = 1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bS == 0 {
		l = bR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bS
	l = bR
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn19917(m, b - -64, S, b+16)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto i
n:
	bQ = 0
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if dR != 0 {
		l = bQ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = e
	o = bQ
	goto b
g:
	if x != 0 {
		l = x
		goto c
	}
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(g)
	x = aa
	goto g
K:
	Fn19917(m, b - -64, 8397341, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto L
o:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if cs != 0 {
		goto ap
	}
	cu = *(*int32)(unsafe.Add(a, _consts[93]))
	if cu != 0 {
		goto aq
	}
ar:
	cC = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[cC].(func(*base.Module, int32))(m, i)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto d
M:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = i
	goto d
ap:
	Fn19856(m, l0, i)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
aq:
	cv = *(*int32)(unsafe.Add(a, _consts[95]))
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = 25702016
	cz = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = cz - cw
	cA = 25702052
	cB = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = cB - 1
	goto ar
N:
	A = aH + 20
	aJ = aI
as:
	ac = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if ac != 0 {
		goto at
	}
au:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad != 0 {
		goto av
	}
aw:
	ae = aJ + 2
	if z&2147483646 != ae {
		A = A + 32
		aJ = ae
		goto as
	}
	if z&1 == 0 {
		goto h
	}
	aK = ae
	goto O
at:
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cF
	goto au
av:
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cH
	goto aw
P:
	S = 8574538
	goto f
Q:
	S = 8575155
	goto f
R:
	S = 8570666
	goto f
S:
	S = 8569656
	goto f
T:
	ak = ag
	n = -32768
	al = ah
	goto p
x:
	d = Fn20048(m, b - -64)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	if d != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(g)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if dO != 0 {
		x = aa
		goto g
	}
	aB = Fn20053(m, e, l4, b+348)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if 48 < uint32(ab) {
		x = aB
		goto g
	}
	if aB != 17 {
		x = aB
		goto g
	}
	Fn19936(m, b - -64)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aa = 17
	ab = ab + 1
	goto J
y:
	l = 1
	goto c
az:
	if g < 0 {
		goto aA
	}
	if l5 == 0 {
		goto x
	}
	E = 0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if c2&64 == E {
		K = E
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if a9 == 0 {
		K = E
		goto z
	}
	F = E
	u = a9
aB:
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if G <= 0 {
		J = F
		goto A
	}
	ba = G & 3
	bb = 0
	if 4 <= uint32(G) {
		goto aC
	}
	bh = F
	bi = bb
aD:
	bj = bh
	au = u + bi<<3 + 36
	bk = ba
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c7 == g {
		goto aF
	}
	av = bj
aG:
	bl = bk - 1
	if bl != 0 {
		bj = av
		au = au + 8
		bk = bl
		goto aE
	}
	J = av
A:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bm != 0 {
		F = J
		u = bm
		goto aB
	}
	K = J
z:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bn != 0 {
		goto aH
	}
	az = K
aI:
	if az == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	c8 = Fn20047(m, l0, 8752063, b+48)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = c8
	goto y
k:
	goto az
r:
	a2 = 1
	a3 = base.I32_extend16_s(cR)
	if a3 <= a2 {
		goto aJ
	}
	a4 = a3
aK:
	D = 0
aL:
	a5 = aX + D*12
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+7)))
	if cW != aW {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a5)))
	aq = cX
	ar = l3
aM:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as == a6 {
		goto aN
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[99]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[99]))))
	if cY != cZ {
		goto B
	}
aO:
	a7 = 1
	aq = aq + a7
	ar = ar + a7
	goto aM
X:
	if ap != 0 {
		goto Y
	}
	g = aY
	goto k
aJ:
	a4 = a2
	goto aK
aP:
	g = -1
	goto k
B:
	a8 = D + 1
	if a8 != a4 {
		D = a8
		goto aL
	}
	goto aP
aN:
	if as != 0 {
		goto aO
	}
	g = D
	goto k
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	c0 = Fn20047(m, l0, 9281445, b+32)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = c0
	goto y
aC:
	bc = F
	s = u + 60
	bd = bb
aQ:
	H = 8408086
	c3 = *(*int32)(unsafe.Add(a, uint32(s-24)))
	if c3 == g {
		goto aR
	}
	be = bc
aS:
	c4 = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if c4 == g {
		goto aT
	}
	bf = be
aU:
	c5 = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if c5 == g {
		goto aV
	}
	bg = bf
aW:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c6 == g {
		goto aX
	}
	I = bg
aY:
	at = bd + 4
	if G&2147483644 != at {
		bc = I
		s = s + 32
		bd = at
		goto aQ
	}
	if ba == 0 {
		J = I
		goto A
	}
	bh = I
	bi = at
	goto aD
aR:
	be = H
	goto aS
aT:
	bf = H
	goto aU
aV:
	bg = H
	goto aW
aX:
	I = H
	goto aY
aF:
	av = 8408086
	goto aG
aH:
	L = K
	N = bn
aZ:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N)+50)))
	if O == 0 {
		Q = L
		goto C
	}
	bo = O & 3
	bp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bq = 0
	if 4 <= uint32(O) {
		goto a0
	}
	bB = L
	bC = bq
a1:
	bD = bB
	ax = bp + bC<<1
	bE = bo
a2:
	bF = 8894970
	bG = int32(*(*int16)(unsafe.Add(a, uint32(ax))))
	if g == bG {
		goto a3
	}
	bH = bD
a4:
	if bG == -2 {
		goto a5
	}
	ay = bH
a6:
	bI = bE - 1
	if bI != 0 {
		bD = ay
		ax = ax + 2
		bE = bI
		goto a2
	}
	Q = ay
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bJ != 0 {
		L = Q
		N = bJ
		goto aZ
	}
	az = Q
	goto aI
a0:
	br = L
	t = bp
	bs = bq
a7:
	v = 8894970
	bt = int32(*(*int16)(unsafe.Add(a, uint32(t))))
	if base.B2i32(bt == -2)|base.B2i32(g == bt) != 0 {
		goto a8
	}
	bu = br
a9:
	bv = int32(*(*int16)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(bv == -2)|base.B2i32(bv == g) != 0 {
		goto ba
	}
	bw = bu
bb:
	bx = int32(*(*int16)(unsafe.Add(a, uint32(t+4))))
	if base.B2i32(bx == -2)|base.B2i32(bx == g) != 0 {
		goto bc
	}
	by = bw
bd:
	bz = int32(*(*int16)(unsafe.Add(a, uint32(t+6))))
	if g == bz {
		goto be
	}
	bA = by
bf:
	if bz == -2 {
		goto bg
	}
	P = bA
bh:
	aw = bs + 4
	if O&65532 != aw {
		br = P
		t = t + 8
		bs = aw
		goto a7
	}
	if bo == 0 {
		Q = P
		goto C
	}
	bB = P
	bC = aw
	goto a1
a8:
	bu = v
	goto a9
ba:
	bw = v
	goto bb
bc:
	by = v
	goto bd
be:
	bA = v
	goto bf
bg:
	P = v
	goto bh
a3:
	bH = bF
	goto a4
a5:
	ay = bF
	goto a6
D:
	goto ao
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+108))
	db = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if db <= aA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aA + 1
	de = *(*int32)(unsafe.Add(a, uint32(d)+104))
	w = de + aA*20
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w))) = 64770
bj:
	R = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < R {
		goto bk
	}
bl:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if dh < R+6 {
		goto bm
	}
	bN = R
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+104))
	c = dl + bN*20
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+9)) = p
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+29)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	dm = 171
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dm)
	dn = 114
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(dn)
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = p
	do = 96
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 31
	dp = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp + 5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+61)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = j
	dq = 86
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(dq)
	*(*uint16)(unsafe.Add(a, uint32(c)+62)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(j)
	dr = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(dr)
	*(*uint16)(unsafe.Add(a, uint32(c)+82)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+109)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+101)) = p
	ds = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ds + 6
	k = c
bo:
	bP = int32(1) << (uint(n) % 32)
	dt = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = int32(int64(bP) | int64(dt))
	if al != 0 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+aQ)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+9)))
	if dx == 0 {
		goto E
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = int32(int64(dy) | int64(bP))
E:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if dz != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	dA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+87)))
	if dC == 0 {
		goto bp
	}
bq:
	if l5 != 0 {
		goto br
	}
bs:
	dI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = n
	dK = 253
	*(*uint8)(unsafe.Add(a, uint32(k)+21)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = dI
	dL = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = dL
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+280)) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 4294967297
	Fn20052(m, d, b - -64)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ay
bi:
	dc = Fn20049(m, d, 2, n, Z, bM, bL)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto bj
bk:
	df = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(df+R*20-18))) = uint16(dg)
	goto bl
bm:
	di = Fn20050(m, d)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		k = 0
		goto bo
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bN = dk
	goto bn
bp:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn20051(m, d, dD+40, dE, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if dG != 0 {
		goto D
	}
	goto bq
br:
	dH = 116
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(dH)
	goto bs
al:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+151)))
	if dT != 0 {
		goto bt
	}
bu:
	Fn19854(m, T)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto am
bt:
	dU = Fn19915(m, T)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto bu
v:
	d4 = *(*int32)(unsafe.Add(a, _consts[93]))
	if d4 != 0 {
		goto bv
	}
bw:
	ec = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[ec].(func(*base.Module, int32))(m, e)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	o = l
	goto b
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if d2 == 0 {
		goto v
	}
	Fn19856(m, l0, e)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	o = l
	goto b
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	o = l
	goto b
bv:
	d5 = *(*int32)(unsafe.Add(a, _consts[95]))
	d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = 25702016
	d9 = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = d9 - d6
	ea = 25702052
	eb = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = eb - 1
	goto bw
ag:
	bU = 8580213
	goto ah
s:
	em = *(*int32)(unsafe.Add(a, _consts[93]))
	if em != 0 {
		goto bx
	}
by:
	eu = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[eu].(func(*base.Module, int32))(m, h)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto e
t:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ek == 0 {
		goto s
	}
	Fn19856(m, l0, h)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto e
ai:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = h
	goto e
bx:
	en = *(*int32)(unsafe.Add(a, _consts[95]))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = 25702016
	er = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = er - eo
	es = 25702052
	et = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = et - 1
	goto by
aj:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if ex == 0 {
		bV = bT
		goto ak
	}
	goto u
	goto u
}
func Fn20736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bG, ef, W, eg, bH, eh, E, bI, i, g, X, Y, v, b, bJ, j int32
	var k, F, Z, G, H, ar, aa, ab, ac, ad, as, ei, bK, c, bL, bM int32
	var ej, ek, el, em, I, bN, bO, l, bP, en, bQ, bR, bS, eo, bT, ep int32
	var bU, bV, eq, bW, er, ae, at, bX, bY, J, bZ, es, b0, b1, et, a0 int32
	var b2, eu, b3, b4, b5, ev, a1, ew, b6, ex, ey, ez, b7, eA, b8, eB int32
	var eC, eD, a2, a3, a4, b9, eE, eF, ca, eG, au, eH, eI, x, cb, av int32
	var aw, ax, cc, a5, cd, a6, eJ, eK, eL, eM, ce, eN, eO, cf, cg, eP int32
	var a7, ay, ch, az, ci, cj, a8, eQ, eR, eS, ck, cl, cm, cn, co, n int32
	var a9, cp, ba, K, eT, aA, eU, cq, cr, eV, cs, ct, y, cu, cv, cw int32
	var aB, d, aC, aD, bb, bc, aE, af, ag, aF, eW, cx, cy, bd, cz, eX int32
	var be, cA, eY, eZ, cB, L, N, e0, cC, cD, e1, cE, z, e2, e3, aG int32
	var cF, e4, e5, o, A, O, ah, aH, cG, cH, p, cI, e6, e7, cJ, cK int32
	var P, e8, e9, fa, fb, cL, aI, fc, cM, cN, bf, aJ, fd, cO, bg, fe int32
	var ff, fg, cP, fh, cQ, fi, fj, fk, cR, fl, fm, fn, bh, bi, bj, cS int32
	var fo, fp, cT, fq, fr, cU, cV, bk, bl, cW, cX, aK, aL, aM, fs, ft int32
	var cY, w, cZ, c0, bm, bn, c1, c2, c3, c4, aN, aO, aP, c5, c6, c7 int32
	var c8, q, bo, bp, c9, bq, da, db, dc, br, dd, de, df, dg, bs, Q int32
	var dh, fu, di, fv, dj, bt, dk, fw, dl, fx, fy, fz, fA, dm, dn, do int32
	var dp, dq, aQ, dr, aR, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, R, h, B, dE, dF, dG, r, s int32
	var ai, dH, bu, dI, S, t, u, bv, C, aj, bw, fB, ak, aS, e, dJ int64
	var dK, f, dL, T, bx, dM, dN, aT, dO, dP, fC, fD, by, dQ, aU, dR int64
	var dS, dT, dU, dV, dW, al, aV, dX, fE, dY, dZ, bz, am, bA, d0, bB int64
	var d1, d2, d3, fF, d4, aW, an, d5, d6, bC, d7, ao, d8, d9, aX, ea int64
	var bD, ap, bE, aY, eb, aq, bF, ec, D, U, V, aZ, ed, ee int64
	_, _ = fg, fy
	bG = 0
	ai = 0
	ef = m.G0
	W = ef - 112
	m.G0 = W
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(eg)))
	if l4 == bG {
		goto p
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+80)))
	if eh&64 == 0 {
		goto p
	}
	r = 0
	s = W
b:
	m.G0 = s + 112
	return base.I32_extend8_s(r)
p:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 63 < uint32(E) {
		goto E
	}
	dH = -1
	bu = base.I64_extend_i32_u(E)
	dI = dH<<(uint(bu)%64) ^ dH
	if E == 0 {
		goto F
	}
	if l3&2051 != 0 {
		goto G
	}
	bI = 386
H:
	i = l0
	g = l1
	X = l2
	Y = l5
	v = l6
	b = W
	S = ai
	bJ = bG
	j = E
	t = ai
	k = base.B2i32(E == 0)
	u = bu
	F = l1 + 8
	bv = ai
	Z = bH
	C = dI
	G = bI
	H = l0 + 80
	aj = base.I64_extend_i32_u(l4)
	bw = ai
	ar = l0 + 496
	aa = l3 & 64
	ab = l3 & 128
	ac = l3 & 192
	ad = l3 & 2048
	as = l0 + 508
I:
	if t != 0 {
		goto J
	}
	ak = bv
K:
	if uint64(t) < uint64(aj) {
		goto L
	}
	c = Y
M:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bL&1024 != 0 {
		goto N
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)+4))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	I = *(*int32)(unsafe.Add(a, uint32(el+em*48)+24))
	if j != 0 {
		goto O
	}
	au = bL
	T = S
P:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	if au&4096 != 0 {
		aP = i
		c5 = g
		c6 = X
		c7 = Y
		c8 = v
		q = b
		bA = T
		bo = c
		bp = j
		d0 = t
		c9 = k
		bB = u
		bq = F
		d1 = ak
		da = Z
		d2 = C
		db = G
		dc = H
		d3 = aj
		br = ar
		dd = aa
		de = ab
		df = ac
		dg = ad
		bs = as
		goto q
	}
	if au&256 != 0 {
		goto Q
	}
	ba = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K == ba {
		r = ba
		s = b
		goto b
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+55)))
	if eT&4 != 0 {
		r = ba
		s = b
		goto b
	}
	aA = 0
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(K)+54)))
	cq = base.B2i32(au&32768 == aA) & base.B2i32(eU != aA)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(K)+52)))
	if cr == aA {
		am = T
		aN = cq
		aO = aA
		goto m
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(K)+50)))
	dW = T
	y = K
	cu = cq
	cv = eV
	cw = cr
R:
	aB = 0
	d = aB
	al = dW
	aC = cu
	aD = aB
	bb = -1
	bc = 4
	aE = aB
	af = aB
S:
	ag = 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(aF) <= uint32(d) {
		L = ag
		N = k
		goto g
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if uint32(d) < uint32(eW) {
		L = ag
		N = k
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+d<<2)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+12)))
	if G&bd != 0 {
		goto T
	}
	if bd&1 == 0 {
		L = ag
		N = k
		goto g
	}
	if d == aF-1 {
		L = ag
		N = k
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cy)))
	be = cx + bc
	cA = aF + bb
U:
	eY = *(*int32)(unsafe.Add(a, uint32(be)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if eZ == eX {
		goto V
	}
	cB = cA - 1
	if cB != 0 {
		be = be + 4
		cA = cB
		goto U
	}
	L = ag
	N = k
g:
	if y != 0 {
		goto W
	}
	cF = 0
	o = -1
	A = cF
	O = base.B2i32(aC&255 != cF)
i:
	if N != 0 {
		goto j
	}
	aV = 0
	ah = L
X:
	dX = int64(1) << (uint(aV) % 64)
	if al&dX != 0 {
		w = ah
		goto d
	}
	aH = base.I32_wrap_i64(aV) << 4
	cG = F + aH
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH == 0 {
		w = ah
		goto d
	}
	p = cH
Y:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cI&532480 == 0 {
		goto r
	}
	if cI&524288 != 0 {
		goto Z
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if e7 != 114 {
		goto r
	}
	cJ = p + 12
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK != 0 {
		p = cK
		goto Y
	}
	w = ah
d:
	if w&255 == 0 {
		goto j
	}
	dZ = aV + 1
	if uint64(dZ) < uint64(u) {
		aV = dZ
		ah = 1
		goto X
	}
j:
	if uint32(cv) <= uint32(d) {
		goto ab
	}
	cZ = 0
ac:
	if d != 0 {
		goto ad
	}
	c0 = 0
ae:
	am = al
	aN = c0
	aO = aD
m:
	if (aN|aO)&255 != 0 {
		aP = i
		c5 = g
		c6 = X
		c7 = Y
		c8 = v
		q = b
		bA = am
		bo = c
		bp = j
		d0 = t
		c9 = k
		bB = u
		bq = F
		d1 = ak
		da = Z
		d2 = C
		db = G
		dc = H
		d3 = aj
		br = ar
		dd = aa
		de = ab
		df = ac
		dg = ad
		bs = as
		goto q
	}
	R = 1
	h = b
	D = am
	B = j
	U = u
	V = C
h:
	if D != V {
		goto af
	}
	dE = h
	dF = B
ag:
	r = dF
	s = dE
	goto b
E:
	r = 0
	s = W
	goto b
af:
	if R == 0 {
		goto ah
	}
	dG = 0
	if uint32(B) < 2 {
		r = dG
		s = h
		goto b
	}
	aZ = U + 1
ai:
	ed = -1
	if ed<<(uint(aZ-2)%64)|D != ed {
		goto aj
	}
	r = base.I32_wrap_i64(aZ) - 2
	s = h
	goto b
F:
	R = 0
	h = W
	D = ai
	B = E
	U = bu
	V = dI
	goto h
G:
	bI = 387
	goto H
ak:
	R = dD
	h = aQ
	D = ap
	B = aR
	U = aY
	V = aq
	goto h
J:
	fB = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	ak = fB | bv
	goto K
s:
	dD = 0
	if uint64(aq) <= uint64(ap) {
		R = dD
		h = aQ
		D = ap
		B = aR
		U = aY
		V = aq
		goto h
	}
	if uint64(bE) < uint64(bF) {
		i = dm
		g = dn
		X = do
		Y = dp
		v = dq
		b = aQ
		S = ap
		bJ = dr
		j = aR
		t = bE + 1
		k = ds
		u = aY
		F = dt
		bv = eb
		Z = du
		C = aq
		G = dv
		H = dw
		aj = bF
		bw = ec
		ar = dx
		aa = dy
		ab = dz
		ac = dA
		ad = dB
		as = dC
		goto I
	}
	goto ak
L:
	ei = *(*int32)(unsafe.Add(a, uint32(X)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(ei+base.I32_wrap_i64(t)<<2)))
	if ad != 0 {
		dm = i
		dn = g
		do = X
		dp = Y
		dq = v
		aQ = b
		ap = S
		dr = bK
		aR = j
		bE = t
		ds = k
		aY = u
		dt = F
		eb = ak
		du = Z
		aq = C
		dv = G
		dw = H
		bF = aj
		ec = bw
		dx = ar
		dy = aa
		dz = ab
		dA = ac
		dB = ad
		dC = as
		goto s
	}
	c = bK
	goto M
N:
	bM = 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if ej == 0 {
		R = bM
		h = b
		D = S
		B = j
		U = u
		V = C
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ek != g {
		R = bM
		h = b
		D = S
		B = j
		U = u
		V = C
		goto h
	}
	dE = b
	dF = j
	goto ag
O:
	aS = 0
	e = S
al:
	dJ = int64(1) << (uint(aS) % 64)
	if e&dJ != 0 {
		f = e
		goto a
	}
	bN = F + base.I32_wrap_i64(aS)<<4
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO == 0 {
		f = e
		goto a
	}
	l = bO
am:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bP&532480 != 0 {
		goto an
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bT = eo
ao:
	switch bT&255 - 168 {
	case 0, 2:
		goto ap
	default:
		f = e
	}
a:
	dL = aS + 1
	if dL != u {
		aS = dL
		e = f
		goto al
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = eG
	T = f
	goto P
an:
	if bP&524288 != 0 {
		goto aq
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bQ != 114 {
		bT = bQ
		goto ao
	}
	bR = l + 12
ar:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS != 0 {
		l = bS
		goto am
	}
	f = e
	goto a
aq:
	en = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bR = en + 8
	goto ar
ap:
	ep = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if ep != I {
		f = e
		goto a
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l)+32)))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	eq = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(eq)
	if bU == 65534 {
		f = e
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(bU)
	bW = Fn20708(m, b+16)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto e
	}
	if bW == 0 {
		f = e
		goto a
	}
	ae = bW
	at = 0
as:
	dK = *(*int64)(unsafe.Add(a, uint32(ae)+32))
	if dK&(ak^-1) == 0 {
		goto at
	}
	J = at
au:
	bZ = Fn20708(m, b+16)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto e
	}
	if bZ != 0 {
		ae = bZ
		at = J
		goto as
	}
	if J == 0 {
		f = e
		goto a
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+12)))
	if b0 != 1 {
		goto t
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if b1 == 0 {
		f = e
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = et
	b2 = b1
av:
	eu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if J == eu {
		goto t
	}
	b3 = b2 - 1
	if b3 != 0 {
		a0 = a0 + 4
		b2 = b3
		goto av
	}
	f = e
	goto a
e:
	return 0
u:
	if b5&130 == 0 {
		goto n
	}
	ev = int32(*(*int16)(unsafe.Add(a, uint32(l)+32)))
	if ev < 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	ew = *(*int32)(unsafe.Add(a, uint32(bN)))
	b6 = Fn20086(m, a1, ew)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto e
	}
	if b6 == 0 {
		goto aw
	}
	b7 = b6
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(b4)))
	b8 = Fn20085(m, a1, eA)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto e
	}
	if b8 == 0 {
		f = e
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b8)))
	eD = *(*int32)(unsafe.Add(a, uint32(b7)))
	a2 = eD
	a3 = eC
ay:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 == b9 {
		goto az
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[99]))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[99]))))
	if eE != eF {
		f = e
		goto a
	}
aA:
	ca = 1
	a2 = a2 + ca
	a3 = a3 + ca
	goto ay
at:
	if dK == 0 {
		goto aB
	}
aC:
	if at != 0 {
		goto aD
	}
	bY = ae
aE:
	J = bY
	goto au
aB:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+12)))
	if bX&130 != 0 {
		b4 = ae
		b5 = bX
		goto u
	}
	goto aC
aD:
	bY = at
	goto aE
t:
	b4 = J
	b5 = b0
	goto u
n:
	f = e | dJ
	goto a
aw:
	ey = *(*int32)(unsafe.Add(a, uint32(a1)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	b7 = ez
	goto ax
az:
	if a4 != 0 {
		goto aA
	}
	goto n
q:
	fF = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	d4 = fF | bw
	if bp != 0 {
		goto aF
	}
	bD = bA
aG:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bD
	dm = aP
	dn = c5
	do = c6
	dp = c7
	dq = c8
	aQ = q
	ap = bD
	dr = bo
	aR = bp
	bE = d0
	ds = c9
	aY = bB
	dt = bq
	eb = d1
	du = da
	aq = d2
	dv = db
	dw = dc
	bF = d3
	ec = d4
	dx = br
	dy = dd
	dz = de
	dA = df
	dB = dg
	dC = bs
	goto s
v:
	ct = 1
	dW = dV
	y = 0
	cu = ct
	cv = cs
	cw = ct
	goto R
w:
	dV = T
	cs = 0
	goto v
Q:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eH == 0 {
		goto w
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+83)))
	if eI&16 != 0 {
		goto w
	}
	x = 0
	cb = 8
	av = b + cb
	bx = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dM = -1
	ax = g - cb
aH:
	cc = ax + 16
	dN = 1
	aT = dM + dN
	dO = dN << (uint(aT) % 64)
	if dO&bx != 0 {
		dM = aT
		ax = cc
		goto aH
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a5 <= 0 {
		n = x
		goto c
	}
	dP = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	if dP <= aT {
		n = x
		goto c
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+20)))
	if cd == 0 {
		n = x
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	switch eJ - 168 {
	case 0, 2:
		goto aI
	default:
		n = x
	}
c:
	a9 = n
x:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if a9 == 0 {
		dV = dU
		cs = x
		goto v
	}
	cp = 0
	am = dU
	aN = cp
	aO = cp
	goto m
aI:
	eK = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	if eK != I {
		n = x
		goto c
	}
	eL = int32(*(*int16)(unsafe.Add(a, uint32(a6)+32)))
	if eL != cd-1 {
		n = x
		goto c
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+40)))
	ce = eM & 64
	if ce != 0 {
		by = bx
		a7 = 0
		goto y
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ax+24))))
	cf = eN ^ eO
	if cf&2 != 0 {
		a9 = 0
		goto x
	}
	cg = 0
	if cf&1 == cg {
		by = bx
		a7 = cg
		goto y
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if eP&2 != 0 {
		a9 = 0
		goto x
	}
	fC = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = fC | int64(1)<<(uint(base.I64_extend_i32_u(base.I32_wrap_i64(t)))%64)
	fD = *(*int64)(unsafe.Add(a, uint32(av)))
	by = fD
	a7 = 1
y:
	dQ = by | dO
	*(*int64)(unsafe.Add(a, uint32(av))) = dQ
	if a5 == 1 {
		goto f
	}
	ay = ax + 40
	ch = a5 - 1
	aU = aT + 1
	az = aw + 32
	dR = dQ
aJ:
	if dP <= aU {
		goto f
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(az+4))))
	if ci == 0 {
		goto f
	}
	cj = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	switch eQ - 168 {
	case 0, 2:
		goto aK
	default:
		n = cj
		goto c
	}
f:
	n = 1
	goto c
aK:
	eR = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if eR != I {
		goto f
	}
	eS = int32(*(*int16)(unsafe.Add(a, uint32(a8)+32)))
	if eS != ci-1 {
		goto f
	}
	if ce == 0 {
		goto aL
	}
aM:
	dS = 1
	dT = dR | dS<<(uint(aU)%64)
	*(*int64)(unsafe.Add(a, uint32(av))) = dT
	cn = 16
	co = ch - 1
	if co != 0 {
		ay = ay + cn
		ch = co
		aU = aU + dS
		az = az + cn
		dR = dT
		goto aJ
	}
	goto f
aL:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if (ck^cl)&2 != 0 {
		goto f
	}
	cm = 1
	if cl&cm != ck&cm^a7 {
		n = cj
		goto c
	}
	goto aM
aN:
	am = bz
	aN = bm
	aO = bn
	goto m
z:
	c3 = 1
	c4 = d + c3
	if c4 != cw {
		d = c4
		al = bz
		aC = bm
		aD = bn
		bb = bb - c3
		bc = bc + 4
		aE = c1
		af = c2
		goto S
	}
	goto aN
T:
	if bd&384 != 0 {
		goto aO
	}
	cz = aC
aP:
	bz = al
	bm = cz
	bn = aD
	c1 = aE
	c2 = af
	goto z
aO:
	cz = 0
	goto aP
V:
	L = 0
	N = 1
	goto g
aQ:
	if 0 <= z {
		goto aR
	}
	o = z
	A = aG
	O = base.B2i32(z != -2)
	goto i
W:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(e0+d<<1))))
	cD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(cD)+32)))
	if cC == e1 {
		goto aS
	}
	cE = cC
aT:
	z = base.I32_extend16_s(cE)
	e2 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+d))))
	aG = e3 & 1
	if aC&255 != 0 {
		goto aQ
	}
	o = z
	A = aG
	O = 0
	goto i
aS:
	cE = -1
	goto aT
aR:
	if uint32(d) < uint32(aF) {
		o = z
		A = aG
		O = 1
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+z*12)+4)))
	o = z
	A = aG
	O = base.B2i32(e5&15 != 0)
	goto i
aU:
	if ac != 0 {
		goto aV
	}
	P = 0
aW:
	if -1 <= o {
		goto aX
	}
	fb = *(*int32)(unsafe.Add(a, uint32(y)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(fb+d<<4)+8))
	aI = p
aY:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+5)))
	if fc&32 == 0 {
		cN = aI
		goto aZ
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if cM != 0 {
		aI = cM
		goto aY
	}
	cN = 0
aZ:
	bf = 0
	if cL == bf {
		bg = bf
		goto A
	}
	aJ = cL
a0:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+5)))
	if fd&32 == 0 {
		goto a1
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if cO != 0 {
		aJ = cO
		goto a0
	}
	bg = bf
A:
	fe = Fn20651(m, 0, cN, bg, I)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto e
	}
	if fe != 0 {
		w = P
		goto d
	}
a2:
	fg = base.B2i32(o == -1)
	if o == -1 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	fh = *(*int32)(unsafe.Add(a, uint32(cG)))
	cQ = Fn20086(m, cP, fh)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto e
	}
	if cQ == 0 {
		goto a3
	}
	cR = cQ
a4:
	fl = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+d<<2)))
	fn = *(*int32)(unsafe.Add(a, uint32(cR)))
	bh = fn
	bi = fm
a5:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == cS {
		goto a6
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[99]))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[99]))))
	if fo != fp {
		w = P
		goto d
	}
a7:
	cT = 1
	bh = bh + cT
	bi = bi + cT
	goto a5
r:
	goto aU
Z:
	e6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cJ = e6 + 8
	goto aa
aV:
	P = ah
	goto aW
aX:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch e8 - 168 {
	case 0, 2:
	default:
		w = P
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if e9 != I {
		w = P
		goto d
	}
	fa = int32(*(*int16)(unsafe.Add(a, uint32(p)+32)))
	if o != fa {
		w = P
		goto d
	}
	goto a2
a1:
	bg = aJ
	goto A
B:
	if ab != 0 {
		goto a8
	}
a9:
	if aa != 0 {
		goto ba
	}
	if aE != 0 {
		goto bb
	}
	bk = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g+aH)+16)))
	cW = bl & bk
	cX = cW ^ A
	if cW == A {
		aK = bl
		aL = bk
		aM = cX
		goto o
	}
	fE = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = fE | int64(1)<<(uint(t)%64)
	aK = bl
	aL = bk
	aM = cX
o:
	if aK&2 != 0 {
		goto bc
	}
bd:
	dY = al | dX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	if o == -1 {
		goto be
	}
	cY = aD
bf:
	bz = dY
	bm = O
	bn = cY
	c1 = aL
	c2 = aM
	goto z
a3:
	fj = *(*int32)(unsafe.Add(a, uint32(cP)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	cR = fk
	goto a4
a6:
	if bj != 0 {
		goto a7
	}
	goto B
a8:
	fq = d + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(fq)
	goto a9
ba:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(g+aH)+16)))
	aK = fr
	aL = aE
	aM = af
	goto o
bb:
	cU = 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(g+aH)+16)))
	if (A^af)&255 == cV&cU {
		aK = cV
		aL = cU
		aM = af
		goto o
	}
	goto j
bc:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if d != fs {
		goto j
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ft | 524288
	goto bd
be:
	cY = 1
	goto bf
ab:
	cZ = O
	goto ac
ad:
	c0 = cZ
	goto ae
aF:
	aW = 0
	an = bA
bg:
	d5 = int64(1) << (uint(aW) % 64)
	if an&d5 != 0 {
		aX = an
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bq+base.I32_wrap_i64(aW)<<4)))
	if Q == 0 {
		ao = 0
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if fu != 168 {
		goto D
	}
	if dh&32 != 0 {
		goto D
	}
	d6 = 1
	di = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+504))
	if di == fv {
		ao = d6
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aP)+500))
	if dj < 2 {
		goto l
	}
	bt = bs
	dk = dj - 1
	bC = d6
bh:
	fw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if di != fw {
		goto bi
	}
	ao = int64(1) << (uint(bC) % 64)
k:
	d8 = 0
	if ao&(d4^-1) == d8 {
		goto bj
	}
	d9 = d8
bk:
	aX = an | d9
C:
	ea = aW + 1
	if ea != bB {
		aW = ea
		an = aX
		goto bg
	}
	bD = aX
	goto aG
l:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 14044
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 14045
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+36)) = uint16(fx)
	fy = Fn20461(m, q+16, Q)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto e
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(q)+36)))
	if fA == 0 {
		aX = an
		goto C
	}
	ao = 0
	goto k
D:
	if dh&8454144 != 0 {
		goto l
	}
	d7 = Fn20737(m, br, Q)
	a = m.M
	if d7 != 0 {
		ao = d7
		goto k
	}
	goto l
bi:
	dl = dk - 1
	if dl != 0 {
		bt = bt + 4
		dk = dl
		bC = bC + 1
		goto bh
	}
	goto l
bj:
	d9 = d5
	goto bk
ah:
	r = 255
	s = h
	goto b
aj:
	ee = aZ - 1
	if 3 <= ee {
		aZ = ee
		goto ai
	}
	r = dG
	s = h
	goto b
}
func Fn20742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, br, cV, cW, cX, cY, O, cZ, aH, bs, c0, c1, c2, ae, bt, c3 int32
	var p, f, c4, bu, c5, c6, B, c, af, c7, aI, bv, bw, c8, bx, by int32
	var c9, da, db, bz, dc, dd, P, de, bA, bB, aJ, Q, bC, df, dg, bD int32
	var dh, bE, di, dj, R, dk, bF, bG, bH, aK, bI, bJ, bK, C, bL, bM int32
	var bN, dl, dm, aL, dn, do, dp, dq, dr, ds, aM, bO, bP, bQ, bR, aN int32
	var bS, bT, dt, du, bU, bV, y, dv, dw, dx, dy, bW, dz, dA, t, bX int32
	var q, dB, bY, dC, bZ, u, dD, dE, dF, S, aO, ag, dG, b0, aP, b1 int32
	var i, j, dH, b2, dI, b3, b4, aQ, ah, dJ, dK, dL, aR, dM, dN, dO int32
	var dP, aS, aT, aU, b5, ai, dQ, b6, aV, b7, aW, dR, dS, dT, aX, dU int32
	var dV, dW, dX, aY, aZ, T, U, b8, dY, D, g, dZ, d0, d1, d2, b9 int32
	var d3, d4, ca, d5, a0, cb, a1, a2, cc, cd, a3, aj, d6, ce, d7, d8 int32
	var d9, cf, a4, cg, a5, a6, ch, ci, a7, ak, ea, cj, eb, ec, ed, ck int32
	var al, cl, cm, k, cn, v, a8, co, a9, cp, ee, cq, cr, ef, ba, am int32
	var eg, eh, ei, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var ej, w, d, h, r, e, b, bb, s, V, bc, x, E, W, ek, bd int32
	var z, be, el, cs, em, en, eo, F, bf, bg, ep, eq, ct, cu, cv, bh int32
	var er, bi, es, et, X, eu, ev, bj, cw, cx, cy, cz, bk, aA, l, cA int32
	var A, ew, ex, ey, G, aB, ez, eA, eB, eC, Y, cB, eD, bl, bm, aC int32
	var eE, eF, eG, eH, Z, aD, aE, bn, eI, cC, eJ, eK, eL, aF, eM, eN int32
	var cD, bo, cE, cF, eO, cG, bp, eP, eQ, eR, eS, aa, cH, n, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, H int32
	var I, J, K, o, L, aG, fa, fb, fc, cI, cJ, fd, fe, ff, cK, fg int32
	var fh, ab, fi, cL, cM, bq, ac, cN, fj, fk, cO, fl, cP, fm, fn, ad int32
	var fo, cQ, cR int32
	var cS, fp, fq, cT, cU, fr, fs int64
	_, _, _, _, _, _, _ = c0, ek, em, eJ, eQ, e4, e6
	N = 0
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	switch cV - 45 {
	case 0, 9:
		goto C
	default:
	case 6:
		goto D
	}
	c3 = m.G0
	p = c3 - 16
	m.G0 = p
	f = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if c4&4 != 0 {
		B = l4
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bu == 0 {
		B = l4
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+l3))))
	B = l4 ^ base.B2i32(c6 != 0)
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < l3 {
		goto E
	}
F:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+44)))
	if aK <= l3 {
		y = N
		goto k
	}
	bI = aK - l3
	bJ = bI & 3
	bK = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if uint32(l3-aK) <= 4294967292 {
		goto G
	}
	bQ = l3
	bR = N
H:
	aN = bK + bQ<<2
	bS = bJ
	bT = bR
I:
	dt = *(*int32)(unsafe.Add(a, uint32(aN)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bU = bT + base.B2i32(du == c)
	bV = bS - 1
	if bV != 0 {
		aN = aN + 4
		bS = bV
		bT = bU
		goto I
	}
	y = bU
k:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dv&16 != 0 {
		goto J
	}
K:
	bW = 0
	dz = Fn20657(m, l0, c, 4, bW, bW, p+12)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	w = l1
	d = l2
	h = l3
	r = l5
	e = N
	b = af
	bb = y
	s = f
	V = l0
	bc = c
	x = p
	E = dz
	W = B
l:
	ek = base.B2i32(W == base.B2i32(E == 4))
	if W == base.B2i32(E == 4) {
		goto L
	}
	bd = 32
M:
	z = *(*int32)(unsafe.Add(a, uint32(x)+12))
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	el = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if el <= be {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 1
	eo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = eo + be*20
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = z
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(bf)
O:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bg | 2048
	ep = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if ep == 0 {
		goto P
	}
Q:
	if h <= 0 {
		goto m
	}
	if bg&1048576 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bg | 264192
m:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cv = cu + bb
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = cv
	bh = *(*int32)(unsafe.Add(a, uint32(d)+80))
	er = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bi)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cT = base.I64_extend_i32_u(cv * 20)
	X = Fn19876(m, et, cT+16)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if X != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 0
e:
	if e == 0 {
		H = w
		I = d
		J = r
		K = x
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	if n == 0 {
		goto n
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)+356))
	if uint32(eT) <= uint32(e) {
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if uint32(eU) <= uint32(e) {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(n)+352))
	if uint32(e) < uint32(eW) {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(n)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	*(*int32)(unsafe.Add(a, uint32(n)+336)) = e
	H = w
	I = d
	J = r
	K = x
d:
	m.G0 = K + 16
	o = H
	L = I
	aG = J
f:
	fa = *(*int32)(unsafe.Add(a, uint32(L)+84))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+42)))
	if fb&32 != 0 {
		goto T
	}
U:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(o)+10)))
	if cI&4 != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if cJ != 0 {
		goto V
	}
W:
	cU = *(*int64)(unsafe.Add(a, uint32(L)+88))
	fr = *(*int64)(unsafe.Add(a, uint32(o)+40))
	if cU&fr != 0 {
		goto b
	}
	ff = cI | 4
	*(*uint16)(unsafe.Add(a, uint32(o)+10)) = uint16(ff)
	cK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cK < 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+24))
	ab = fh + cK*48
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+14)))
	cL = fi - 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+14)) = uint8(cL)
	if cL&255 != 0 {
		goto b
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+10)))
	if cM&4 != 0 {
		goto b
	}
	bq = cM
	ac = ab
	cN = ab + 10
X:
	if cJ != 0 {
		goto Y
	}
Z:
	fs = *(*int64)(unsafe.Add(a, uint32(ac)+40))
	if fs&cU != 0 {
		goto b
	}
	if bq&1024 != 0 {
		goto aa
	}
	cO = 4
ab:
	fl = cO | bq
	*(*uint16)(unsafe.Add(a, uint32(cN))) = uint16(fl)
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if cP < 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+24))
	ad = fn + cP*48
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+14)))
	cQ = fo - 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+14)) = uint8(cQ)
	if cQ&255 != 0 {
		goto b
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+10)))
	if cR&4 == 0 {
		bq = cR
		ac = ad
		cN = ad + 10
		goto X
	}
b:
	return aG
D:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(O)+108))
	if cZ <= aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O)+108)) = aH + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+104))
	ae = c2 + aH*20
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = l5
	*(*int64)(unsafe.Add(a, uint32(ae))) = 77
	o = l1
	L = l2
	aG = l5
	goto f
C:
	cW = *(*int32)(unsafe.Add(a, uint32(br)+16))
	cX = Fn20600(m, l0, cW, l5)
	a = m.M
	cY = m.ExcPending
	if cY == 0 {
		o = l1
		L = l2
		aG = cX
		goto f
	}
a:
	return 0
ac:
	bs = 0
	c0 = Fn20060(m, O, 77, bs, l5, bs)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	o = l1
	L = l2
	aG = l5
	goto f
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aI = c7
	bv = l3
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bw == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if c8 != c {
		goto p
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if bx&4 != 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if by != 0 {
		goto ae
	}
af:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+88))
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if cS&fp != 0 {
		goto c
	}
	db = bx | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(db)
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bz < 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	P = dd + bz*48
	de = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	bA = de - 1
	*(*uint8)(unsafe.Add(a, uint32(P)+14)) = uint8(bA)
	if bA&255 != 0 {
		goto c
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(P)+10)))
	if bB&4 != 0 {
		goto c
	}
	aJ = bB
	Q = P
	bC = P + 10
ag:
	if by != 0 {
		goto ah
	}
ai:
	fq = *(*int64)(unsafe.Add(a, uint32(Q)+40))
	if fq&cS != 0 {
		goto c
	}
	if aJ&1024 != 0 {
		goto aj
	}
	bD = 4
ak:
	dh = bD | aJ
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(dh)
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if bE < 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+24))
	R = dj + bE*48
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(R)+14)))
	bF = dk - 1
	*(*uint8)(unsafe.Add(a, uint32(R)+14)) = uint8(bF)
	if bF&255 != 0 {
		goto c
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(R)+10)))
	if bG&4 == 0 {
		aJ = bG
		Q = R
		bC = R + 10
		goto ag
	}
c:
	H = l1
	I = l2
	J = l5
	K = p
	goto d
p:
	bH = bv - 1
	if bH != 0 {
		aI = aI + 4
		bv = bH
		goto ad
	}
	goto F
ae:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+4)))
	if da&1 == 0 {
		goto c
	}
	goto af
ah:
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df)+4)))
	if dg&1 == 0 {
		goto c
	}
	goto ai
aj:
	bD = 512
	goto ak
G:
	C = bK + l3<<2
	bL = l3
	bM = bI & -4
	bN = N
al:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aL = 4
	dn = *(*int32)(unsafe.Add(a, uint32(C+aL)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aM = bN + base.B2i32(dm == c) + base.B2i32(do == c) + base.B2i32(dq == c) + base.B2i32(ds == c)
	bO = bL + aL
	bP = bM - aL
	if bP != 0 {
		C = C + 16
		bL = bO
		bM = bP
		bN = aM
		goto al
	}
	if bJ == 0 {
		y = aM
		goto k
	}
	bQ = bO
	bR = aM
	goto H
am:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = 0
	q = Fn20498(m, t, c, bX, bX)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bY = 5
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if dC != 0 {
		an = l1
		ao = l2
		ap = l3
		aq = l5
		ar = N
		as = af
		at = y
		au = f
		av = l0
		aw = c
		ax = p
		ay = bY
		az = B
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bZ != 0 {
		goto an
	}
ao:
	ba = y << 2
	am = Fn19876(m, t, base.I64_extend_i32_u(ba))
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	if ba == 0 {
		goto r
	}
	base.MemoryFill(m, am, int32(0), ba)
r:
	eh = Fn20657(m, l0, q, 4, 0, am, p+12)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	an = l1
	ao = l2
	ap = l3
	aq = l5
	ar = am
	as = af
	at = y
	au = f
	av = l0
	aw = c
	ax = p
	ay = eh
	az = B
q:
	if q == 0 {
		w = an
		d = ao
		h = ap
		r = aq
		e = ar
		b = as
		bb = at
		s = au
		V = av
		bc = aw
		x = ax
		E = ay
		W = az
		goto l
	}
	Fn19857(m, t, q)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	w = an
	d = ao
	h = ap
	r = aq
	e = ar
	b = as
	bb = at
	s = au
	V = av
	bc = aw
	x = ax
	E = ay
	W = az
	goto l
J:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy != 1 {
		goto am
	}
	goto K
an:
	u = bZ
ap:
	dD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dD == u {
		goto aq
	}
	S = 0
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ag = 0
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+44)))
	if l3 < dG {
		goto as
	}
	D = ag
	g = ag
at:
	if aO != 0 {
		goto au
	}
av:
	if S != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = g
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b9 = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b9
	if D == 0 {
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d3 != 1 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ca != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d4
s:
	if g == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if a0 == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cb <= 0 {
		goto t
	}
	a1 = 0
aA:
	a2 = a0 + a1<<4
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+20)))
	if cc == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if cd <= 0 {
		goto v
	}
	a3 = g + 20
	aj = 0
aB:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if cc != d6 {
		goto aC
	}
	d7 = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(a2)+20)) = uint16(d7)
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj < d8 {
		goto u
	}
v:
	d9 = 0
	*(*uint16)(unsafe.Add(a, uint32(a2)+20)) = uint16(d9)
u:
	cf = a1 + 1
	if cf != cb {
		a1 = cf
		goto aA
	}
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if a4 == 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cg <= 0 {
		goto w
	}
	a5 = 0
aD:
	a6 = a4 + a5<<4
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+20)))
	if ch == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if ci <= 0 {
		goto y
	}
	a7 = g + 20
	ak = 0
aE:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if ch != ea {
		goto aF
	}
	eb = ak + 1
	*(*uint16)(unsafe.Add(a, uint32(a6)+20)) = uint16(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak < ec {
		goto x
	}
y:
	ed = 0
	*(*uint16)(unsafe.Add(a, uint32(a6)+20)) = uint16(ed)
x:
	ck = a5 + 1
	if ck != cg {
		a5 = ck
		goto aD
	}
w:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al <= 0 {
		goto g
	}
	cl = al & 7
	cm = 0
	if 8 <= uint32(al) {
		goto aG
	}
	co = cm
aH:
	a9 = g + co<<4 + 20
	cp = cl
aI:
	ee = 0
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(ee)
	cq = cp - 1
	if cq != 0 {
		a9 = a9 + 16
		cp = cq
		goto aI
	}
g:
	cr = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if cr != 0 {
		u = cr
		goto ap
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ef != 0 {
		an = l1
		ao = l2
		ap = l3
		aq = l5
		ar = 0
		as = af
		at = y
		au = f
		av = l0
		aw = c
		ax = p
		ay = bY
		az = B
		goto q
	}
	goto ao
aq:
	dE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	S = dF
	goto ar
as:
	b0 = 8
	aP = l3 << 2
	b1 = l3
	i = ag
	j = ag
aJ:
	dH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(dH+aP)))
	dI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dI != c {
		T = i
		U = j
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	b4 = (b3 - 1) << 4
	aQ = aO + b0 + b4
	ah = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ah == 0 {
		T = i
		U = j
		goto h
	}
	if j == 0 {
		goto aK
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	dM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aR < dM {
		goto aL
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = Fn20508(m, dN, j, ah)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aS = dO
aM:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aT
	if aS == aT {
		aV = aT
		goto aN
	}
	ai = aS
aO:
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	b6 = 4
	*(*uint16)(unsafe.Add(a, uint32(ai+dQ<<(uint(b6)%32)+b6))) = uint16(b3)
	aV = ai
aN:
	if S == 0 {
		T = i
		U = aV
		goto h
	}
	b7 = b4 + (S + b0)
	aW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if i == 0 {
		goto aP
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dU <= aX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aX + 1
	aY = i + aX<<4
	*(*int32)(unsafe.Add(a, uint32(aY+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aY+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = aW
	aZ = i
z:
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	T = aZ
	U = aV
h:
	b8 = b1 + 1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+44)))
	if b8 < dY {
		aP = aP + 4
		b1 = b8
		i = T
		j = U
		goto aJ
	}
	D = T
	g = U
	goto at
aL:
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
	aU = j + aR<<4
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(aU+20))) = b5
	*(*int64)(unsafe.Add(a, uint32(aU+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5
	ai = j
	goto aO
aK:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = Fn20442(m, dJ, ah)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aS = dK
	goto aM
aP:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dS = Fn20442(m, dR, aW)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aZ = dS
	goto z
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = Fn20508(m, dV, i, aW)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aZ = dW
	goto z
au:
	Fn20066(m, t, aO)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto av
aw:
	Fn20066(m, t, S)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(d1)+20)) = D
	goto ax
ay:
	Fn19857(m, t, ca)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto az
aC:
	ce = aj + 1
	if cd != ce {
		a3 = a3 + 16
		aj = ce
		goto aB
	}
	goto v
aF:
	cj = ak + 1
	if ci != cj {
		a7 = a7 + 16
		ak = cj
		goto aE
	}
	goto y
aG:
	k = g
	cn = cm
aR:
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(k+132))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(k+116))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(k+100))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(k+84))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(k+68))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(k+52))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(k+36))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(k+20))) = uint16(v)
	a8 = cn + 8
	if al&2147483640 != a8 {
		k = k + 128
		cn = a8
		goto aR
	}
	if cl == 0 {
		goto g
	}
	co = a8
	goto aH
L:
	bd = 36
	goto M
N:
	cs = 0
	em = Fn20060(m, b, bd, z, cs, cs)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto O
P:
	eq = *(*int32)(unsafe.Add(a, uint32(V)+64))
	ct = eq - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = ct
	goto Q
R:
	ev = *(*int32)(unsafe.Add(a, uint32(bi)+64))
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = X
	bj = X + 16
	if bh == 0 {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	if cw == 0 {
		goto A
	}
	base.MemoryCopy(m, bj, bh, cw)
A:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bj
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(s)+44)))
	if h < cx {
		goto aS
	}
aT:
	if h <= 0 {
		goto e
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(s)+41)))
	if eO&4100 != 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eP <= bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	eS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aa = eS + bp*20
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aa))) = 127
	goto e
aS:
	if W == base.B2i32(E == 4) {
		goto aV
	}
	cy = 39
aW:
	cz = 0
	bk = h << 2
	aA = cz
	l = bj + cu*20
	cA = cx
	A = cz
aX:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+52))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+bk)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if bc == ey {
		goto aY
	}
	cD = l
	bo = cA
	cE = A
aZ:
	cF = aA + 1
	if h+cF < bo&65535 {
		bk = bk + 4
		aA = cF
		l = cD
		cA = bo
		A = cE
		goto aX
	}
	goto aT
aV:
	cy = 40
	goto aW
aY:
	G = r + aA
	if base.B2i32(E != 1) == 0 {
		goto a0
	}
	if e == 0 {
		goto a1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e+A<<2)))
	bl = A + 1
	bm = eD
a2:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE <= aC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC + 1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = eH + aC*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(Z))) = 96
	aD = aC
	aE = bl
i:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aD
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI <= bn {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 1
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aF = eL + bn*20
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(aF))) = 51
a5:
	if aA == 0 {
		goto a6
	}
	eM = 189
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(eM)
B:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(s)+44)))
	cD = l + 20
	bo = eN
	cE = aE
	goto aZ
a0:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(ez <= aB) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB + 1
		eC = *(*int32)(unsafe.Add(a, uint32(b)+104))
		Y = eC + aB*20
		cB = 0
		*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cB
		*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cB
		*(*int32)(unsafe.Add(a, uint32(Y)+8)) = G
		*(*int32)(unsafe.Add(a, uint32(Y)+4)) = z
		*(*int32)(unsafe.Add(a, uint32(Y))) = 137
		aD = aB
		aE = A
		goto i
	}
	eA = Fn20060(m, b, 137, z, G, 0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aD = eA
	aE = A
	goto i
a1:
	bl = A
	bm = 0
	goto a2
a3:
	eF = Fn20060(m, b, 96, z, bm, G)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	aD = eF
	aE = bl
	goto i
a4:
	cC = 0
	eJ = Fn20060(m, b, 51, G, cC, cC)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto a5
a6:
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if !(0 < h) {
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r - h
	goto B
aU:
	eQ = Fn20060(m, b, 127, cG, 0, h)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto e
n:
	e0 = *(*int32)(unsafe.Add(a, _consts[93]))
	if e0 != 0 {
		goto a7
	}
a8:
	e8 = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[e8].(func(*base.Module, int32))(m, e)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	H = w
	I = d
	J = r
	K = x
	goto d
o:
	eY = *(*int32)(unsafe.Add(a, uint32(n)+528))
	if eY == 0 {
		goto n
	}
	Fn19856(m, n, e)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	H = w
	I = d
	J = r
	K = x
	goto d
S:
	eV = *(*int32)(unsafe.Add(a, uint32(n)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	*(*int32)(unsafe.Add(a, uint32(n)+344)) = e
	H = w
	I = d
	J = r
	K = x
	goto d
a7:
	e1 = *(*int32)(unsafe.Add(a, _consts[95]))
	e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = 25702016
	e5 = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = e5 - e2
	e6 = 25702052
	e7 = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = e7 - 1
	goto a8
T:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	if fc&8 != 0 {
		goto b
	}
	goto U
V:
	fd = *(*int32)(unsafe.Add(a, uint32(o)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+4)))
	if fe&1 == 0 {
		goto b
	}
	goto W
Y:
	fj = *(*int32)(unsafe.Add(a, uint32(ac)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+4)))
	if fk&1 == 0 {
		goto b
	}
	goto Z
aa:
	cO = 512
	goto ab
}
func Fn21977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, c, ba, bb, f, bc, S, T, bd, be, bf, B, bg, bh, bi, d int32
	var U, b, bj, bk, bl, bm, bn, bo, bp, V, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, t, W, s, bA, bB, X, bC, bD, bE, bF, bG, bH int32
	var bI, Y, bJ, bK, Z, bL, aa, bM, bN, bO, ab, bP, i, ac, ad, bQ int32
	var bR, bS, bT, bU, j, bV, u, bW, bX, C, D, bY, ae, af, ag, bZ int32
	var ah, b0, b1, ai, aj, v, b2, b3, b4, b5, b6, g, l, b7, ak, b8 int32
	var b9, ca, al, am, cb, an, ao, cc, ap, cd, aq, ce, cf, cg, ch, ci int32
	var cj, ar, ck, cl, cm, as, cn, at, au, co, cp, cq, n, cr, av, cs int32
	var ct, cu, aw, cv, ax, ay, cw, cx, cy, e, az, aA, cz, cA, cB, cC int32
	var cD, cE, cF, aB, cG, cH, cI, aC, cJ, cK, cL, h, o, aD, cM, aE int32
	var cN, cO, cP, aF, cQ, aG, cR, cS, cT, E, aH, cU, cV, aI, cW, cX int32
	var cY, q, cZ, aJ, aK, c0, c1, aL, c2, aM, F, c3, aN, c4, c5, aO int32
	var c6, c7, c8, c9, da, G, db, dc, aP, dd, de, df, aQ, H, dg, dh int32
	var di, w, I, dj, dk, dl, dm, dn, aR, do, dp, aS, aT, dq, aU, dr int32
	var ds, dt, aV, du, dv, p, dw, dx, dy, dz, aW, aX, r, dA, dB, dC int32
	var aY, dD, J, x, dE, aZ, y, dF, a0, dG, dH, dI, dJ, a1, dK, dL int32
	var dM, a2, dN, a3, dO, dP, K, dQ, L, dR, dS, dT, a4, dU, dV, dW int32
	var dX, a5, dY, dZ, a6, z, d0, N, A, d1, a7, O, d2, d3, k int32
	var d4, d5, d6, d7, d8, P, Q, a8, R int64
	a9 = m.G0
	c = a9 - 160
	m.G0 = c
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ba&1 != 0 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	if T&1 == S {
		goto A
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg != 0 {
		o = B
		goto o
	}
	if B != 0 {
		o = B
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bi = m.G0
	d = bi - 112
	m.G0 = d
	U = l1 + 1704
C:
	b = *(*int32)(unsafe.Add(a, uint32(U)))
	if b == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj != bh {
		U = b
		goto C
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = Fn21986(m, l1, bk, bl, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo != 0 {
		goto E
	}
	if bm != 0 {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if by != 0 {
		goto G
	}
H:
	ch = Fn22002(m, l1, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e = ch
b:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az != 0 {
		goto I
	}
	if uint32(e-5) <= 1 {
		goto J
	}
	if e == 0 {
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cK
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	Fn21447(m, l1, 8431077, d+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	h = e
d:
	m.G0 = d + 112
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	o = h
o:
	aD = bc & 3
	if o == 0 {
		goto p
	}
	if aD == 0 {
		goto p
	}
	if l1 == 0 {
		k = o
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cM&8 == 0 {
		k = o
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aE != 0 {
		goto L
	}
M:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if cP <= 0 {
		k = o
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if uint32(aF) <= 7 {
		goto N
	}
	aG = 9137611
O:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	Fn21452(m, l1, l0, 8960764, c)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = cT
e:
	m.G0 = c + 160
	return k
k:
	k = 0
	goto e
z:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bb)
	goto k
A:
	bd = T | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+30)) = uint8(bd)
	be = Fn21978(m, l0, l1, f)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = be
		goto B
	}
a:
	return 0
D:
	h = 2
	goto d
E:
	if l1 == 0 {
		goto l
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bp&8 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if V != 0 {
		goto P
	}
Q:
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bs
	Fn21450(m, l1, 8842986, d+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
l:
	Fn22000(m, l1, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	h = 0
	goto d
P:
	bq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bq <= 0 {
		goto l
	}
	goto Q
F:
	Fn22000(m, l1, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn22002(m, l1, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	h = bw
	goto d
R:
	if g != 0 {
		goto S
	}
	n = 0
	if l1 == n {
		e = n
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cr&8 == 0 {
		e = n
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if av != 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, _consts[107]))
	if cu <= 0 {
		e = n
		goto b
	}
U:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if uint32(aw) <= 7 {
		goto V
	}
	ax = 9137611
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ax
	Fn21458(m, l1, 8430800, d - -64)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = n
	goto b
G:
	bz = m.G0
	t = bz - 16
	m.G0 = t
	W = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == W {
		goto X
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	bB = bA & 223
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bB)
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X != 0 {
		v = X
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if bC&3 == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if bD != -1 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bE != -1 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	Fn21447(m, l1, 8573364, t)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bI&4 != 0 {
		goto Y
	}
	Y = 6
Z:
	g = Y
h:
	m.G0 = t + 16
	if g == 81 {
		goto aa
	}
	if 1 < uint32(g-5) {
		goto R
	}
	goto H
X:
	g = 27
	goto h
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b2 == 0 {
		g = v
		goto h
	}
	Fn21994(m, l1, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[b5].(func(*base.Module, int32))(m, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = v
	goto h
n:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	if bJ != 0 {
		goto ab
	}
	Fn21994(m, l1, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	switch bL {
	case 0, 14:
		aa = base.B2i32(Z == 0) | base.B2i32(Z == 14)
		goto ac
	default:
	}
	aa = 0
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM == 0 {
		goto ad
	}
ae:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = m.G0
	i = bP - 16
	m.G0 = i
	ac = i + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bQ = Fn27955(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	bR = 65
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bR)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+20)))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bU = *(*int32)(unsafe.Add(a, _consts[109]))
	j = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, 1, bT+40)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if j != 0 {
		goto af
	}
ag:
	D = Fn21988(m, l1, j, bO, b+8, b+12)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.G0 = i + 16
	if D != 0 {
		goto ah
	}
	v = 27
	goto m
Y:
	Y = 5
	goto Z
ab:
	g = 81
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	v = aj
	goto m
ah:
	b0 = Fn21989(m, l1, D)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = D
	aj = b0
	goto q
ai:
	ae = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aa != 0 {
		goto aj
	}
	ag = ae
ak:
	bZ = af&223 | ag
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bZ)
	if af&4 != 0 {
		goto al
	}
	ah = 6
am:
	ai = ae
	aj = ah
	goto q
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bN == 0 {
		goto ai
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	*(*uint16)(unsafe.Add(a, uint32(j)+32)) = uint16(bW)
	if u == 0 {
		goto r
	}
	if u == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, j+37, bX, u)
r:
	C = l1 + 1056
	Fn22133(m, C)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d5
	goto ag
aj:
	ag = 32
	goto ak
al:
	ah = 5
	goto am
aa:
	l = 0
	if l1 == l {
		e = l
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if b7&8 == 0 {
		e = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ak != 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, _consts[107]))
	if ca <= 0 {
		e = l
		goto b
	}
ao:
	al = 9137611
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if uint32(am) <= 7 {
		goto ap
	}
	an = al
aq:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if uint32(ao) <= 7 {
		goto ar
	}
	ap = al
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+20)))
	*(*int32)(unsafe.Add(a, uint32(d+48))) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cd
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	Fn21458(m, l1, 8952055, d+32)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	e = l
	goto b
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if b8 <= 0 {
		e = l
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < b9 {
		goto ao
	}
	e = l
	goto b
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[110])))
	an = cb
	goto aq
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[110])))
	ap = cc
	goto as
S:
	if l1 == 0 {
		e = g
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cj&8 == 0 {
		e = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ar != 0 {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, _consts[107]))
	if cm <= 0 {
		e = g
		goto b
	}
au:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if uint32(as) <= 7 {
		goto av
	}
	at = 9137611
aw:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(au)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = at
	Fn21458(m, l1, 8430832, d+80)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e = g
	goto b
at:
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if ck <= 0 {
		e = g
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < cl {
		goto au
	}
	e = g
	goto b
av:
	cn = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[110])))
	at = cn
	goto aw
T:
	cs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if cs <= 0 {
		e = n
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < ct {
		goto U
	}
	e = n
	goto b
V:
	cv = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[110])))
	ax = cv
	goto W
I:
	aA = Fn21989(m, l1, az)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if aA == 0 {
		goto ax
	}
	Fn21991(m, l1, f)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	h = aA
	goto d
ax:
	h = 0
	goto d
J:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cB&32 != 0 {
		goto ay
	}
az:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if cF&3 == 0 {
		h = e
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	Fn21447(m, l1, 8431113, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	h = e
	goto d
ay:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn21990(m, l1, cC, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto az
K:
	h = 0
	goto d
p:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	if aH&2 != 0 {
		goto c
	}
	cU = aH | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+30)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if cV != 0 {
		q = E
		goto s
	}
	if aD == 0 {
		q = E
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(aI)+440))
	*(*int32)(unsafe.Add(a, uint32(aI)+440)) = cW | 16777216
	Fn21702(m, l1, 4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	q = cY
s:
	if l1 == 0 {
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cZ&8 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aK != 0 {
		goto aA
	}
aB:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+37)))
	if c1 == 0 {
		goto c
	}
	aL = q + 37
	c2 = m.G0
	aM = 16
	F = c2 - aM
	m.G0 = F
	c3 = Fn22109(m, 1, aL, F+12)
	a = m.M
	m.G0 = F + aM
	if 0 < c3 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+22)))
	if c4&1 != 0 {
		goto aC
	}
	G = c + 96
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 1024
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+28)))
	if db&3 == 0 {
		goto f
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dc&8 == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aP != 0 {
		goto aD
	}
aE:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(q)+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	Fn21450(m, l1, 9222619, c - -64)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	H = c + 96
	dg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if dg != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	if aQ != 0 {
		goto aH
	}
aI:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dq&8 == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aU != 0 {
		goto aJ
	}
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(c+96)+4))
	if ds != 0 {
		goto aL
	}
	aV = 9237388
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9297458
	Fn21450(m, l1, 8559507, c+32)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
f:
	Fn21905(m, c+96)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dw != 0 {
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx != 0 {
		goto g
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if dy&3 == 0 {
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)+24))
	aW = l1 + 1704
aN:
	aX = 1
	r = *(*int32)(unsafe.Add(a, uint32(aW)))
	if r == 0 {
		J = aX
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if dA != dz {
		aW = r
		goto aN
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+72)))
	if dB&8 != 0 {
		J = aX
		goto u
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+68)))
	aY = dC & 2
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+69)))
	J = base.B2i32(aY&dD == aY)
u:
	if J != 0 {
		goto g
	}
	x = l1 + 1056
	Fn22133(m, x)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+24))
	aZ = l1 + 1704
aO:
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if y == 0 {
		a8 = 300000
		goto aP
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if dF != dE {
		aZ = y
		goto aO
	}
	a0 = y + 24
	d7 = *(*int64)(unsafe.Add(a, uint32(x)))
	d8 = *(*int64)(unsafe.Add(a, uint32(a0)))
	P = d7 - d8
	if 9223372036854774 < P {
		goto aQ
	}
	if P < -9223372036854774 {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dI = base.I32_div_s(dG-dH, int32(1000))
	Q = base.I64_extend_i32_s(dI) + P*1000
v:
	a8 = Q
aP:
	R = d6 - a8
	if R <= 0 {
		goto g
	}
	if l1 == 0 {
		goto i
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dJ&8 == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a1 != 0 {
		goto aS
	}
aT:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if dM <= 0 {
		goto i
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if uint32(a2) <= 7 {
		goto aU
	}
	a3 = 9137611
aV:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	Fn21452(m, l1, l0, 8471782, c+16)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
i:
	Fn21655(m, l1, 3, R, x)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto k
L:
	cN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if cN <= 0 {
		k = o
		goto e
	}
	goto M
N:
	cQ = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[110])))
	aG = cQ
	goto O
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if c0 <= 0 {
		goto c
	}
	goto aB
aC:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if c5&8 == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aO != 0 {
		goto aW
	}
aX:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if c8 <= 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c9
	Fn21452(m, l1, l0, 8561931, c+80)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
aW:
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if c6 <= 0 {
		goto c
	}
	goto aX
aD:
	dd = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if dd <= 0 {
		goto t
	}
	goto aE
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(di)
	goto aG
aH:
	w = aQ
	I = 9355702
aY:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dj != 1 {
		aS = I
		goto w
	}
	Fn22005(m, w, c+112, 46)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 112
	dl = Fn22104(m, c+96, 8559507, c+48)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		aS = 9298037
		goto w
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dn&8 == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aR != 0 {
		goto aZ
	}
a0:
	Fn21450(m, l1, 8424591, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto f
w:
	aT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if aT != 0 {
		w = aT
		I = aS
		goto aY
	}
	goto aI
aZ:
	do = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if do <= 0 {
		goto f
	}
	goto a0
aJ:
	dr = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if dr <= 0 {
		goto f
	}
	goto aK
aL:
	dt = *(*int32)(unsafe.Add(a, uint32(c+96)))
	aV = dt
	goto aM
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto x
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if dQ&1 != 0 {
		goto x
	}
	L = Fn21305(m, K, l1, c+112)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if L != 0 {
		k = L
		goto e
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if dS&1 == 0 {
		k = L
		goto e
	}
x:
	if l1 == 0 {
		goto j
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dT&8 == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a4 != 0 {
		goto a1
	}
a2:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if dW <= 0 {
		goto j
	}
	Fn21452(m, l1, l0, 8424464, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
j:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a5)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	dZ = dY | a5
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(dZ)
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+1704))
	if z == 0 {
		goto y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+64))
	if a6 == d0 {
		goto a3
	}
	N = z
a4:
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if A == 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+64))
	if d1 != a6 {
		N = A
		goto a4
	}
	a7 = N
	O = A
a5:
	d2 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d2
	Fn22001(m, l1, O)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
y:
	goto k
aQ:
	Q = 9223372036854775807
	goto v
aR:
	Q = int64(-9223372036854775807 - 1)
	goto v
aS:
	dK = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if dK <= 0 {
		goto i
	}
	goto aT
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[110])))
	a3 = dN
	goto aV
a1:
	dU = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if dU <= 0 {
		goto j
	}
	goto a2
a3:
	a7 = l1 + 1704
	O = z
	goto a5
}
func Fn25004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var bU, d, bV, ai, bW, bX, bY, f, aj, bZ, ak, al, am, b0, an, ao int32
	var b1, b2, b3, b4, ap, aq, b5, ar, b6, as, y, b7, b8, b9, ca, cb int32
	var cc, cd, b, c, at, au, av, ce, cf, cg, ch, ci, cj, ck, e, cl int32
	var cm, cn, co, cp, K, cq, cr, aw, cs, ax, ct, cu, cv, cw, L, cx int32
	var cy, ay, cz, az, aA, aB, cA, cB, z, cC, cD, cE, cF, aC, cG, cH int32
	var cI, cJ, N, cK, O, cL, r, cM, cN, cO, aD, aE, cP, cQ, aF, A int32
	var cR, aG, aH, cS, s, aI, cT, cU, cV, cW, aJ, cX, cY, cZ, c0, c1 int32
	var aK, c2, c3, aL, c4, l, o, P, c5, c6, aM, c7, c8, Q, aN, B int32
	var C, R, c9, da, aO, S, db, dc, aP, aQ, aR, aS, dd, de, df, aT int32
	var dg, dh, aU, aV, aW, aX, di, dj, dk, aY, dl, dm, t, u, v, dn int32
	var g, D, aZ, a0, a1, do, dp, a2, dq, dr, ds, dt, du, a3, a4, w int32
	var dv, dw, dx, a5, a6, dy, dz, a7, T, a8, U, a9, dA, V, ba, bb int32
	var bc, bd, be, bf, j, dB, bg, dC, dD, dE, dF, E, dG, dH, dI, dJ int32
	var bh, dK, dL, n, F, dM, dN, dO, dP, bi, dQ, dR, bj, h, dS, dT int32
	var dU, dV, bk, bl, bm, bn, dW, G, dX, W, bo, bp, dY, dZ, bq, d0 int32
	var d1, X, br, Y, Z, bs, bt, bu, bv, p, bw, aa, bx, d2, ab, H int32
	var ac, d3, d4, d5, d6, d7, d8, d9, by, bz, ea, I, eb, ad, bA, bB int32
	var ec, ed, bC, ee, ef, ae, bD, bE, af, q, bF, k, bG, eg, bH, bI int32
	var bJ, eh, ag, ei, ej int32
	var J, ek, el, em, bK, bL, en, bM, i, ah, bN, bO, bP, bQ, bR, bS int64
	var bT, eo, x int64
	_ = el
	bU = m.G0
	d = bU - 208
	m.G0 = d
	J = 9223372036854775807
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bV {
		x = J
		goto e
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 0 < ai {
		bI = ai
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = d + 4
j:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	bX = Fn24197(m, bW)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	aj = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj < bZ {
		h = -1
		goto d
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if ak < 0 {
		goto s
	}
	switch ak & 255 {
	case 0:
		goto t
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 27
	h = -1
d:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	dT = Fn24197(m, dS)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if h == -1 {
		goto u
	}
	bk = 1
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bl {
		k = bk
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+200))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if bm < bn {
		goto v
	}
	G = Fn25405(m, bn*12+96)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if G == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+204))
	bp = bo * 12
	if bp != 0 {
		goto x
	}
y:
	if d+4 != W {
		goto z
	}
	bq = bo
A:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = bq + 8
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	X = d1
	br = G
	Y = d0
B:
	Z = br + X*12
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(Z))) = h
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = X + bs
	if 0 < Y {
		k = bs
		goto b
	}
	if uint32(h) < 65536 {
		goto j
	}
	bt = 192
	if h&bt == bt {
		goto j
	}
	bv = Y
C:
	p = bv
D:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if 0 < bw {
		goto E
	}
	bF = p
F:
	k = base.B2i32(0 < bF)
b:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if bG != d+4 {
		goto G
	}
H:
	if k == 0 {
		goto r
	}
	if k != 6 {
		x = J
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 0 < bH {
		bI = bH
		goto i
	}
	if l1 != 0 {
		goto I
	}
J:
	if l2 == 0 {
		x = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	x = J
e:
	m.G0 = d + 208
	return x
i:
	bJ = bI - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = bJ
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ag = eh + bJ<<4
	if l1 != 0 {
		goto K
	}
L:
	if l2 != 0 {
		goto M
	}
N:
	eo = *(*int64)(unsafe.Add(a, uint32(ag)))
	x = eo
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	k = bk
	goto b
O:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bu <= 0 {
		bv = bu
		goto C
	}
	k = 1
	goto b
a:
	return 0
l:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ap == 0 {
		goto P
	}
	as = ap
Q:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if b7 == 0 {
		goto R
	}
	b = y
	c = as
	at = aj
S:
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+28))
	e = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, b, l3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if e < 0 {
		i = 4311744768
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(b)+372)))
	co = Fn24180(m, cm, e, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto U
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 55296 <= uint32(e) {
		goto V
	}
	aT = int32(uint32(e)>>5) << 1
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(aT+dg))))
	aU = e & 31
	aV = *(*int32)(unsafe.Add(a, uint32(P+dh<<4+aU<<2)))
	if aV != 192 {
		g = aV
		D = l
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	di = *(*int32)(unsafe.Add(a, uint32(aX)))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(di+aT))))
	dk = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	t = dj<<2 + aU
	u = dk
	v = aW
f:
	dn = *(*int32)(unsafe.Add(a, uint32(u+t<<2)))
	g = dn
	D = v
g:
	aZ = 192
	a0 = g & 15
	if base.B2i32(g&aZ == aZ)&base.B2i32(uint32(a0-3) < 4294967294) == 0 {
		goto W
	}
	Fn24175(m, b, D, e, g, 0, l3)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dp {
		i = 1
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a2 < 2 {
		U = a2
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	ds = m.T0[dr].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn24181(m, c, ds, l3)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a4 < a3 {
		U = a4
		goto m
	}
	w = a3
X:
	if -1 <= w {
		goto Y
	}
Z:
	dw = Fn27028(m, c, w+1, l3)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dw == 0 {
		T = a5
		goto aa
	}
	a6 = a5
ab:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dy+a6<<2))) = ch
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = dz + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	T = a7
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T <= a8 {
		w = T
		goto X
	}
	U = a8
m:
	a9 = U - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	en = *(*int64)(unsafe.Add(a, uint32(dA+a9<<3)))
	bM = en
ac:
	i = bM
c:
	if i == 4311744768 {
		h = -1
		goto d
	}
	V = base.I32_wrap_i64(i)
	ba = 16
	bb = 65280
	bc = base.I32_wrap_i64(int64(uint64(i) >> 32))
	bd = int32(uint32(V) >> 8)
	be = int32(uint32(V)>>(uint(ba)%32))&bb | bc&-65536 | bd&255
	bf = V&63 | (bd&bb | bc<<(uint(ba)%32))
	if bf != 0 {
		goto ad
	}
	bj = be
ae:
	h = bj
	goto d
s:
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if al == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	h = al
	goto d
k:
	b4 = 255
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(b4)
	goto l
t:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	an = int32(*(*int16)(unsafe.Add(a, uint32(f)+28)))
	if an < 0 {
		goto af
	}
	ao = an >> 5
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	m.T0[b2].(func(*base.Module, int32, int32))(m, am, ao)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto k
af:
	ao = b0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	h = -1
	goto d
P:
	aq = Fn25405(m, 20)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aq == 0 {
		goto ah
	}
	ar = Fn27020(m, aq, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ar
	as = ar
	goto Q
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = cd
	c = cc
	at = ca
	goto S
T:
	av = au - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ek = *(*int64)(unsafe.Add(a, uint32(ce+av<<3)))
	i = ek
	goto c
U:
	K = 1
ai:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	aw = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, b, l3)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if 0 <= aw {
		goto aj
	}
	L = K
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = L
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	ay = m.T0[cy].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if 0 < az {
		goto al
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = cS
	aI = ay
am:
	if -1 <= s {
		goto an
	}
ao:
	cU = Fn27028(m, c, s+1, l3)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == 0 {
		goto ap
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = cW
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cX+aJ<<2))) = aI
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+52))
	m.T0[c0].(func(*base.Module, int32, int32, int32))(m, b, L, l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aK
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c2 <= aK {
		goto ar
	}
	bK = 1
as:
	i = bK
	goto c
aj:
	ax = K + 1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(b)+372)))
	cv = Fn24180(m, ct, aw, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		K = ax
		goto ai
	}
	L = ax
	goto ak
al:
	aA = ay
	aB = az
at:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aB - 1
	el = Fn24199(m, b, l3)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cB
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= z {
		goto au
	}
av:
	cD = Fn27028(m, c, z+1, l3)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto aw
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = cF
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cG+aC<<2))) = aA
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cH + 1
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	N = m.T0[cJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if O < cL {
		goto ay
	}
	aG = O
az:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if 0 < aH {
		aA = N
		aB = aH
		goto at
	}
	s = aG
	aI = N
	goto am
au:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z < cC {
		aC = z
		goto ax
	}
	goto av
ay:
	r = O
aA:
	if -1 <= r {
		goto aB
	}
aC:
	cN = Fn27028(m, c, r+1, l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cN == 0 {
		A = aD
		goto aD
	}
	aE = aD
aE:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cP+aE<<2))) = N
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	A = aF
aD:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A < cR {
		r = A
		goto aA
	}
	aG = A
	goto az
aB:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r < cM {
		aE = r
		goto aE
	}
	goto aC
an:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s < cT {
		aJ = s
		goto aq
	}
	goto ao
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	em = *(*int64)(unsafe.Add(a, uint32(c4+aL<<3)))
	bK = em
	goto as
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aY+int32(uint32(e)>>10)&4194302)+uint32(_consts[111]))))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(aY+int32(uint32(e)>>4)&126+dl<<1))))
	t = e&31 + dm<<2
	u = R
	v = B
	goto f
V:
	if 65536 <= uint32(e) {
		goto aG
	}
	aO = int32(uint32(e)>>4) & 268435454
	if uint32(e) < 56320 {
		goto aH
	}
	S = 0
aI:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(aO+(S+db)))))
	aP = e & 31
	aQ = *(*int32)(unsafe.Add(a, uint32(P+dc<<4+aP<<2)))
	if aQ != 192 {
		g = aQ
		D = l
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(dd+S+aO))))
	df = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	t = aP + de<<2
	u = df
	v = aR
	goto f
aG:
	if 1114111 < uint32(e) {
		Q = 128
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if c5 <= e {
		goto aJ
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aM+int32(uint32(e)>>10)&4194302)+uint32(_consts[111]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(aM+int32(uint32(e)>>4)&126+c7<<1))))
	Q = e&31 + c8<<2
n:
	aN = *(*int32)(unsafe.Add(a, uint32(P+Q<<2)))
	if aN != 192 {
		g = aN
		D = l
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	R = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 1114111 < uint32(e) {
		t = 128
		u = R
		v = B
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if e < c9 {
		goto aF
	}
	da = *(*int32)(unsafe.Add(a, uint32(C)+36))
	t = da
	u = R
	v = B
	goto f
aJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	Q = c6
	goto n
aH:
	S = 640
	goto aI
W:
	a1 = g & 255
	if uint32(a1) <= 191 {
		goto aK
	}
	bL = base.I64_extend_i32_u(g & -256)
	if a0 != 1 {
		bM = bL
		goto ac
	}
	i = bL<<32 | 83887360
	goto c
aK:
	i = base.I64_extend_i32_u(a1<<8) | (base.I64_extend_i32_u(g<<16&-16777216) | base.I64_extend_i32_u(g&-65536)<<32)
	goto c
Y:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w < dv {
		a6 = w
		goto ab
	}
	goto Z
ad:
	j = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dB != 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bg)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	dE = m.T0[dD].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if -1 <= E {
		goto aL
	}
aM:
	dH = Fn27028(m, j, E+1, l3)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		goto aN
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = dJ
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(dK+bh<<2))) = dE
	dL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dL + 1
aN:
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if -1 <= F {
		goto aP
	}
aQ:
	dN = Fn27028(m, n, F+1, l3)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bi = dP
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(dQ+bi<<2))) = at
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dR + 1
o:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	bj = bf | 192
	goto ae
aL:
	dG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if E < dG {
		bh = E
		goto aO
	}
	goto aM
aP:
	dM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if F < dM {
		bi = F
		goto aR
	}
	goto aQ
u:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if 0 < dV {
		goto O
	}
	k = 6
	goto b
v:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+196))
	X = bm
	br = dW
	Y = bl
	goto B
x:
	base.MemoryCopy(m, G, W, bp)
	goto y
z:
	Fn25407(m, W)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+204))
	bq = dZ
	goto A
aS:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	k = 1
	goto b
E:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	bx = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = bx
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ab = d2 + bx*12
	H = *(*int32)(unsafe.Add(a, uint32(ab)))
	ah = 0
	switch aa {
	case 0:
		bO = ah
		bP = ah
		goto aT
	case 1:
		bN = ah
		goto aU
	default:
	}
	bN = base.I64_extend_i32_u(H << 16 & 16711680)
aU:
	bO = base.I64_extend_i32_u(int32(uint32(H)>>8)&255) << 32
	bP = bN
aT:
	ac = int32(uint32(H) >> 16)
	bQ = base.I64_extend_i32_u(ac)
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if d3 == 0 {
		goto p
	}
	if ac == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if uint32(H) < uint32(d4) {
		goto aV
	}
p:
	if ac == 0 {
		goto aW
	}
aX:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(d6)
	if 2 < aa {
		goto aY
	}
	bR = 0
aZ:
	bS = bO | (bQ<<48 | bR) | bP
	if bS != 0 {
		bT = bS
		goto q
	}
	q = p
h:
	if q <= 0 {
		p = q
		goto D
	}
	bF = q
	goto F
q:
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if by < bz {
		goto a0
	}
	I = Fn25405(m, bz<<4+128)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if I == 0 {
		goto aS
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bB = bA << 4
	if bB != 0 {
		goto a1
	}
a2:
	if l0 != ad {
		goto a3
	}
	bC = bA
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = bC + 8
	ee = *(*int32)(unsafe.Add(a, uint32(l3)))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ae = ef
	bD = I
	bE = ee
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = ae + 1
	af = bD + ae<<4
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(af))) = bT
	q = bE
	goto h
aV:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(d7)
	if aa <= 2 {
		q = p
		goto h
	}
	bT = bQ
	goto q
aW:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+281)))
	if d5 != 0 {
		q = p
		goto h
	}
	goto aX
aY:
	bR = 65535
	goto aZ
a0:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ae = by
	bD = ea
	bE = p
	goto a5
a1:
	base.MemoryCopy(m, I, ad, bB)
	goto a2
a3:
	Fn25407(m, ad)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bC = ed
	goto a4
G:
	Fn25407(m, bG)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto J
K:
	ei = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ei
	goto L
M:
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ej
	goto N
}
func Fn27919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, cY, t, cZ, bs, b, c0, c, c1, c2, c3, c4, aH, i, aI, bt int32
	var bu, al, bv, bw, G, bx, aJ, by, w, c5, H, bz, c6, c7, c8, c9 int32
	var bA, da, db, dc, am, bB, an, bC, bD, y, dd, de, df, dg, bE, bF int32
	var h, I, J, n, q, dh, ao, aK, bG, di, dj, dk, aL, dl, dm, dn int32
	var do, aM, bH, bI, bJ, dp, aN, dq, dr, ds, dt, aO, du, dv, dw, dx int32
	var ap, aP, dy, dz, dA, dB, aq, ar, dC, dD, dE, dF, bK, dG, aQ, dH int32
	var dI, e, z, W, aR, bL, bM, bN, bO, bP, bQ, bR, aS, aT, X, as int32
	var aU, aV, dJ, bS, f, g, p, A, Y, aW, dK, bT, bU, aX, dL, bV int32
	var bW, d, K, Z, dM, L, u, bX, bY, dN, dO, dP, aY, dQ, dR, dS int32
	var dT, aZ, bZ, b0, b1, dU, at, dV, a0, a1, a2, b2, dW, dX, dY, dZ int32
	var d0, a3, a4, au, d1, b3, b4, b5, b6, b7, b8, av, d2, d3, d4, d5 int32
	var d6, d7, d8, a5, b9, r, a6, ca, aw, cb, ax, cc, cd, ce, a7, cf int32
	var cg, ch, ay, az, aa, d9, ab, ci, cj, ck, x, a8, N, a9, ea, eb int32
	var ec, ed, ba, ee, O, bb, cl, ac, aA, bc, bd, cm, cn, co, ef, cp int32
	var eg, cq, cr, aB, cs, be, ct, aC, cu, cv, cw, cx, B, eh, ad, cy int32
	var cz, cA, cB, cC, ei, cD, cE, cF, P, bf, aD, bg, ej, ek, el, em int32
	var bh, en, bi, cG, cH, cI, aE, bj, eo, ep, eq, er, bk, es, bl, et int32
	var eu, ev, ew, cJ, ex, aF, aG, ae, v, s, cK, cL, cM, ey, ez, j int32
	var k, l, eA, eB, bm, bn, bo, bp, cN, cO, C, D, E, cP, af, ag int32
	var ah, Q, cQ, cR, cS, cT, F, R, S, T, U, cU, ai, cV int32
	var o, eC, eD, eE, eF, eG, eH, bq, aj, eI, ak, eJ, eK, eL, eM, cW int64
	var eN, br int64
	var cX float64
	_, _, _, _, _ = db, de, dK, dL, dM
	V = 0
	cY = m.G0
	t = cY - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l2
	cZ = m.G0
	bs = 128
	b = cZ - bs
	m.G0 = b
	base.MemoryFill(m, b, V, bs)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 18437
	c0 = m.G0
	c = c0 - 304
	m.G0 = c
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c1 < V {
		goto H
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c3 = 25709512
	c4 = *(*int32)(unsafe.Add(a, _consts[112]))
	if c4 != c3 {
		goto I
	}
J:
	aH = *(*int32)(unsafe.Add(a, _consts[113]))
	if c2&-1073741825 == aH {
		an = 0
		goto l
	}
	i = b + 68
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI != 0 {
		goto K
	}
	bt = aH
L:
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bu = 1
	if aI == 0 {
		an = bu
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = aH | 1073741824
	if al != 0 {
		goto M
	}
	bw = bv
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if al == 0 {
		an = bu
		goto l
	}
	G = al
O:
	if G&1073741824 == 0 {
		goto P
	}
	w = G
Q:
	c5 = m.G0
	H = c5 - 16
	m.G0 = H
	bz = -100
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c6 != w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c7 != w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c8 != w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c9 != w {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	bA = bz + 4
	if bA != 0 {
		bz = bA
		goto R
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if da != w {
		goto g
	}
S:
	db = Fn27966(m, i, w, 0)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if dc == w {
		goto S
	}
g:
	m.G0 = H + 16
T:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am != 0 {
		goto U
	}
	bB = bv
V:
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if am != 0 {
		G = am
		goto O
	}
	an = 1
l:
	bC = an
W:
	bD = 0
	y = base.B2i32(bC == bD)
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dd == bD {
		goto X
	}
Y:
	bE = c + 16
	bF = bE | 10
	h = l1
	I = V
	o = 0
	J = V
	n = V
	q = l2
c:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch dh {
	case 0:
		F = b
		R = c
		S = n
		T = t
		U = y
		goto e
	default:
	case 9, 10, 11, 12, 13, 32:
		goto Z
	case 37:
		goto aa
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(dq - dr)
	ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dt == 37 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aP != dy {
		goto ac
	}
	dA = Fn27935(m, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	aq = h
	ar = dA
s:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dC != ar {
		goto ad
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	h = aq + 1
	o = base.I64_extend_i32_s(dE-dF) + (eF + o)
	goto c
H:
	bC = 0
	goto W
I:
	Fn27768(m)
	a = m.M
	goto J
K:
	bt = aI
	goto L
M:
	bw = al
	goto N
P:
	bx = G | 1073741824
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if G == aJ {
		goto ae
	}
	by = aJ
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if G != aJ {
		goto T
	}
	w = bx
	goto Q
ae:
	by = bx
	goto af
U:
	bB = am
	goto V
e:
	if U == 0 {
		goto ag
	}
ah:
	m.G0 = R + 304
	m.G0 = F + 128
	m.G0 = T + 16
	return S
t:
	F = cQ
	R = cR
	S = -1
	T = cS
	U = cT
	goto e
X:
	de = Fn27890(m, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dg == 0 {
		cQ = b
		cR = c
		cS = t
		cT = y
		goto t
	}
	goto Y
b:
	return 0
h:
	if ah == 0 {
		F = b
		R = c
		S = Q
		T = t
		U = y
		goto e
	}
	Fn27978(m, af)
	a = m.M
	Fn27978(m, ag)
	a = m.M
	F = b
	R = c
	S = Q
	T = t
	U = y
	goto e
d:
	if n != 0 {
		goto ai
	}
	cP = -1
aj:
	af = C
	ag = D
	ah = E
	Q = cP
	goto h
u:
	cO = 0
	C = cO
	D = cO
	E = 1
	goto d
v:
	C = cN
	D = x
	E = p
	goto d
ak:
	cN = 0
	goto v
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 9 < uint32((aR-48)&255) {
		goto al
	}
	bL = 0
	bM = W
	bN = aR
am:
	bO = 10
	bP = 255
	bQ = 48
	bR = bL*bO + bN&bP - bQ
	aS = bM + 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if uint32((aT-bQ)&bP) < uint32(bO) {
		bL = bR
		bM = aS
		bN = aT
		goto am
	}
	X = bR
	as = aS
	aU = aT
an:
	if aU&255 != 109 {
		goto ao
	}
	aV = 0
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	bS = dJ
	f = aV
	g = aV
	p = base.B2i32(e != aV)
	A = as + 1
ap:
	Y = A + 1
	switch bS&255 - 65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto aq
	default:
		C = f
		D = g
		E = p
		goto d
	case 11:
		goto ar
	case 39:
		goto as
	case 41:
		d = Y
		K = 3
		goto f
	case 43:
		goto at
	case 51, 57:
		goto au
	}
av:
	bK = aN - 48
	if 9 < uint32(bK) {
		goto w
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if dG != 36 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = q
	if 49 < uint32(aN) {
		goto aw
	}
	aQ = q
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = aQ + 4
	dH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e = dH
	z = q
	W = h + 3
	goto n
ay:
	e = 0
	z = q
	W = h + 2
	goto n
aa:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch aN - 37 {
	case 0:
		goto ab
	default:
		goto av
	case 5:
		goto ay
	}
Z:
	ao = h
x:
	aK = ao + 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if uint32(bG-9) < 5 {
		ao = aK
		goto x
	}
	if bG == 32 {
		ao = aK
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(di - dj)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL != dl {
		goto az
	}
	dn = Fn27935(m, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	aM = dn
aA:
	if uint32(aM-9) < 5 {
		goto y
	}
	if aM == 32 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= eC {
		goto aB
	}
	bJ = bH
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	h = ao + 1
	o = base.I64_extend_i32_s(bJ-dp) + (eD + o)
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = dm
	goto aA
aB:
	bI = bH - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = bI
	goto aC
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	du = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO != du {
		goto aD
	}
	dw = Fn27935(m, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	ap = dw
aE:
	if uint32(ap-9) < 5 {
		goto m
	}
	if ap == 32 {
		goto m
	}
	aq = h + 1
	ar = ap
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	ap = dv
	goto aE
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aq = h
	ar = dz
	goto s
ad:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= eE {
		goto aF
	}
aG:
	if 0 <= ar {
		F = b
		R = c
		S = n
		T = t
		U = y
		goto e
	}
	if n != 0 {
		F = b
		R = c
		S = n
		T = t
		U = y
		goto e
	}
	cQ = b
	cR = c
	cS = t
	cT = y
	goto t
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dD - 1
	goto aG
w:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	e = dI
	z = q + 4
	W = h + 1
	goto n
aw:
	aQ = q + bK<<2 - 4
	goto ax
al:
	X = 0
	as = W
	aU = aR
	goto an
ao:
	bS = aU
	f = I
	g = J
	p = 0
	A = as
	goto ap
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dM = base.B2i32(Z&47 == 3)
	if Z&47 == 3 {
		goto aH
	}
	L = K
aI:
	if Z&47 == 3 {
		goto aJ
	}
	u = Z
aK:
	switch u - 91 {
	case 0:
		at = X
		bq = o
		goto z
	default:
	case 8:
		goto aL
	case 19:
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(dN - dO)
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dP
A:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aY != dQ {
		goto aN
	}
	dS = Fn27935(m, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	aZ = dS
aO:
	if uint32(aZ-9) < 5 {
		goto A
	}
	if aZ == 32 {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= eG {
		goto aP
	}
	b1 = bZ
aQ:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	at = X
	bq = base.I64_extend_i32_s(b1-dU) + (eH + o)
z:
	aj = base.I64_extend_i32_s(at)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	dV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(dV - a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		a2 = a1
		goto B
	}
	if base.I64_extend_i32_s(a1-a0) <= aj {
		a2 = a1
		goto B
	}
	a2 = a0 + base.I32_wrap_i64(aj)
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b2 != dW {
		goto aR
	}
	dX = Fn27935(m, b)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	if dX < 0 {
		C = f
		D = g
		E = p
		goto d
	}
aS:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= eI {
		goto aT
	}
aU:
	switch u - 65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto aV
	default:
		j = d
		k = f
		l = g
	case 23, 47, 55:
		av = 16
		goto j
	case 26, 34, 50:
		goto aW
	case 35, 52:
		goto aX
	case 40:
		goto aY
	case 46:
		goto aZ
	}
a:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bm = j
	bn = k
	br = base.I64_extend_i32_s(eA-eB) + (eN + bq)
	bo = l
	bp = n + base.B2i32(e != 0)
C:
	h = bm + 1
	I = bn
	o = br
	J = bo
	n = bp
	q = z
	goto c
aq:
	d = A
	K = 0
	goto f
ar:
	d = Y
	K = 2
	goto f
au:
	d = Y
	K = 1
	goto f
at:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	dL = base.B2i32(aX == 108)
	if aX == 108 {
		goto a0
	}
	bV = Y
a1:
	if aX == 108 {
		goto a2
	}
	bW = 1
a3:
	d = bV
	K = bW
	goto f
as:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	dK = base.B2i32(aW == 104)
	if aW == 104 {
		goto a4
	}
	bT = Y
a5:
	if aW == 104 {
		goto a6
	}
	bU = -1
a7:
	d = bT
	K = bU
	goto f
a4:
	bT = A + 2
	goto a5
a6:
	bU = -2
	goto a7
a0:
	bV = A + 2
	goto a1
a2:
	bW = 3
	goto a3
aH:
	L = 1
	goto aI
aM:
	if e == 0 {
		bm = d
		bn = f
		br = o
		bo = g
		bp = n
		goto C
	}
	switch L + 2 {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2, 3:
		goto ba
	default:
		bm = d
		bn = f
		br = o
		bo = g
		bp = n
		goto C
	case 5:
		goto bb
	}
aL:
	bX = 1
	if X <= bX {
		goto bc
	}
	bY = X
bd:
	at = bY
	bq = o
	goto z
aJ:
	u = Z | 32
	goto aK
bc:
	bY = bX
	goto bd
bb:
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	h = d + 1
	I = f
	J = g
	q = z
	goto c
ba:
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(o)
	h = d + 1
	I = f
	J = g
	q = z
	goto c
a9:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	h = d + 1
	I = f
	J = g
	q = z
	goto c
a8:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	h = d + 1
	I = f
	J = g
	q = z
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = dR
	goto aO
aP:
	b0 = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	b1 = b0
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2 + 1
	goto aS
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ - 1
	goto aU
o:
	d9 = base.B2i32(u != 99)
	if u != 99 {
		goto be
	}
	ab = at + 1
bf:
	if L == 1 {
		goto bg
	}
	if p != 0 {
		goto bh
	}
	if e != 0 {
		goto bi
	}
bj:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	et = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl != et {
		goto bk
	}
	ev = Fn27935(m, b)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto b
	}
	cJ = ev
bl:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+c+17))))
	if ex != 0 {
		goto bj
	}
	aF = 0
	aG = aF
	ae = aF
	v = aF
	s = aF
p:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= eL {
		goto bm
	}
	cM = cK
bn:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = eM + base.I64_extend_i32_s(cM-ey)
	if cW == 0 {
		af = v
		ag = s
		ah = p
		Q = n
		goto h
	}
	if d9|base.B2i32(aj == cW) == 0 {
		af = v
		ag = s
		ah = p
		Q = n
		goto h
	}
	if p != 0 {
		goto bo
	}
bp:
	if u == 99 {
		j = aa
		k = v
		l = s
		goto a
	}
	if s != 0 {
		goto bq
	}
br:
	if v == 0 {
		goto bs
	}
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+v))) = uint8(ez)
	j = aa
	k = v
	l = s
	goto a
D:
	r = b3
	a6 = b9
E:
	if a6 == 0 {
		goto bt
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw != 45 {
		goto bu
	}
	cb = 45
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ax == 0 {
		ay = r
		az = cb
		goto q
	}
	if ax == 93 {
		ay = r
		az = cb
		goto q
	}
	cc = 1
	cd = r + cc
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(r-cc))))
	if uint32(ax) <= uint32(ce) {
		goto bv
	}
	a7 = ce
bw:
	*(*uint8)(unsafe.Add(a, uint32(a7+(bE|1)))) = uint8(a5)
	cf = a7 + 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if uint32(cf) < uint32(cg) {
		a7 = cf
		goto bw
	}
	ch = cg
bx:
	ay = cd
	az = ch
q:
	*(*uint8)(unsafe.Add(a, uint32(c+16+az)+1)) = uint8(a5)
	r = ay
	a6 = 0
	goto E
by:
	a5 = au ^ 1
	b9 = 1
	goto D
aV:
	cX = Fn27972(m, b, L, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eK == 0-base.I64_extend_i32_s(d6-d7) {
		af = f
		ag = g
		ah = p
		Q = n
		goto h
	}
	if e == 0 {
		j = d
		k = f
		l = g
		goto a
	}
	switch L {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	default:
		j = d
		k = f
		l = g
		goto a
	}
j:
	ak = Fn27936(m, b, av, 0, -1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eJ == 0-base.I64_extend_i32_s(d3-d4) {
		af = f
		ag = g
		ah = p
		Q = n
		goto h
	}
	if u != 112 {
		goto F
	}
	if e == 0 {
		goto F
	}
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ak)
	j = d
	k = f
	l = g
	goto a
aY:
	av = 0
	goto j
aX:
	av = 10
	goto j
aZ:
	av = 8
	goto j
aW:
	switch u - 99 {
	case 0, 16:
		goto bC
	default:
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	au = base.B2i32(a4 == 94)
	base.MemoryFill(m, c+16, au, int32(257))
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d1)
	if a4 == 94 {
		goto bD
	}
	b3 = d + 1
bE:
	if a4 == 94 {
		goto bF
	}
	b4 = 1
bG:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+b4))))
	if b5 != 45 {
		goto bH
	}
	b6 = au ^ 1
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(b6)
	b8 = b6
bI:
	a5 = b8
	b9 = 0
	goto D
bC:
	base.MemoryFill(m, c+16, int32(255), int32(257))
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d0)
	if u != 115 {
		aa = d
		goto o
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(bF))) = a3
	*(*uint8)(unsafe.Add(a, uint32(bF)+4)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(a3)
	aa = d
	goto o
bD:
	b3 = d + 2
	goto bE
bJ:
	b7 = au ^ 1
	*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(b7)
	b8 = b7
	goto bI
bF:
	b4 = 2
	goto bG
bH:
	if b5 == 93 {
		goto bJ
	}
	goto by
F:
	if e == 0 {
		j = d
		k = f
		l = g
		goto a
	}
	switch L + 2 {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2, 3:
		goto bM
	default:
		j = d
		k = f
		l = g
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	j = d
	k = f
	l = g
	goto a
bM:
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ak)
	j = d
	k = f
	l = g
	goto a
bL:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ak)
	j = d
	k = f
	l = g
	goto a
bK:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ak)
	j = d
	k = f
	l = g
	goto a
bB:
	Fn27971(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*float64)(unsafe.Add(a, uint32(e))) = cX
	j = d
	k = f
	l = g
	goto a
bz:
	*(*float32)(unsafe.Add(a, uint32(e))) = base.F32_demote_f64(cX)
	j = d
	k = f
	l = g
	goto a
bt:
	ca = 1
	r = r + ca
	a6 = ca
	goto E
bu:
	if aw == 0 {
		C = f
		D = g
		E = p
		goto d
	}
	if aw != 93 {
		ay = r
		az = aw
		goto q
	}
	aa = r
	goto o
bv:
	ch = ax
	goto bx
be:
	ab = 31
	goto bf
bg:
	if p != 0 {
		goto bN
	}
	cj = e
bO:
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 0
	ck = 0
	x = cj
	a8 = ab
bP:
	N = ck
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 != ea {
		goto bQ
	}
	ec = Fn27935(m, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	ba = ec
bR:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c+ba+17))))
	if ee == 0 {
		goto bS
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ba)
	O = c + 12
	bb = c + 11
	cl = c + 288
	if cl != 0 {
		goto bT
	}
	ac = 25709952
bU:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bb == 0 {
		goto bV
	}
	if aA != 0 {
		goto bW
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bd = base.I32_extend8_s(bc)
	if 0 <= bd {
		goto bX
	}
	cm = *(*int32)(unsafe.Add(a, _consts[51]))
	if cm != 0 {
		goto bY
	}
	cn = 25709480
	*(*int32)(unsafe.Add(a, _consts[51])) = cn
	co = cn
bZ:
	ef = *(*int32)(unsafe.Add(a, uint32(co)))
	if ef == 0 {
		goto b0
	}
	cp = bc - 194
	if 50 < uint32(cp) {
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[114])))
	cx = eg
b1:
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	B = -2
i:
	if B == -2 {
		goto r
	}
	if B == -1 {
		goto ak
	}
	if x != 0 {
		goto b2
	}
	ad = N
b3:
	if p == 0 {
		N = ad
		goto r
	}
	if ad != a8 {
		N = ad
		goto r
	}
	cy = 1
	cz = a8<<(uint(cy)%32) | cy
	cA = Fn27980(m, x, cz<<2)
	a = m.M
	if cA != 0 {
		ck = ad
		x = cA
		a8 = cz
		goto bP
	}
	C = 0
	D = x
	E = 1
	goto d
bN:
	ci = Fn27977(m, ab<<2)
	a = m.M
	if ci == 0 {
		goto u
	}
	cj = ci
	goto bO
bS:
	cB = 0
	cC = c + 288
	if cC != 0 {
		goto b4
	}
	cD = 0
b5:
	if cD == 0 {
		aG = x
		ae = N
		v = cB
		s = x
		goto p
	}
	cN = cB
	goto v
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9 + 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = eb
	goto bR
bT:
	ac = cl
	goto bU
G:
	B = cw
	goto i
k:
	*(*int32)(unsafe.Add(a, _consts[50])) = 25
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	cw = -1
	goto G
bV:
	if aA != 0 {
		goto k
	}
	B = 0
	goto i
bW:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cr = int32(uint32(cq) >> 3)
	if 7 < uint32(cr-16|(aA>>26+cr)) {
		goto k
	}
	aB = 0
	cs = aA
	be = c + 12
	ct = cq
b6:
	aC = ct&255 - 128 | cs<<6
	if 0 <= aC {
		goto b7
	}
	if aB == 0 {
		cx = aC
		goto b1
	}
	cu = 1
	cv = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	if cv < -64 {
		aB = aB - cu
		cs = aC
		be = be + cu
		ct = cv
		goto b6
	}
	goto k
bX:
	if O != 0 {
		goto b8
	}
b9:
	B = base.B2i32(bd != 0)
	goto i
b8:
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	goto b9
bY:
	co = cm
	goto bZ
b0:
	if O == 0 {
		cw = 1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bd & 57343
	B = 1
	goto i
b7:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	if O != 0 {
		goto ca
	}
cb:
	B = 1 - aB
	goto i
ca:
	*(*int32)(unsafe.Add(a, uint32(O))) = aC
	goto cb
b2:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x+N<<2))) = eh
	ad = N + 1
	goto b3
b4:
	ei = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = ei
	goto b5
bh:
	cE = Fn27977(m, ab)
	a = m.M
	if cE == 0 {
		goto u
	}
	cF = 0
	P = cE
	bf = ab
cc:
	aD = cF
cd:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bg != ej {
		goto ce
	}
	el = Fn27935(m, b)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	bh = el
cf:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh+17))))
	if en == 0 {
		goto cg
	}
	*(*uint8)(unsafe.Add(a, uint32(P+aD))) = uint8(bh)
	bi = aD + 1
	if bf != bi {
		aD = bi
		goto cd
	}
	cG = 1
	cH = bf<<(uint(cG)%32) | cG
	cI = Fn27980(m, P, cH)
	a = m.M
	if cI != 0 {
		cF = bi
		P = cI
		bf = cH
		goto cc
	}
	C = P
	D = 0
	E = 1
	goto d
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = ek
	goto cf
cg:
	aG = P
	ae = aD
	v = P
	s = 0
	goto p
bi:
	aE = 0
ch:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj != eo {
		goto ci
	}
	eq = Fn27935(m, b)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto b
	}
	bk = eq
cj:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c+bk+17))))
	if es != 0 {
		goto ck
	}
	aG = e
	ae = aE
	v = e
	s = 0
	goto p
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = ep
	goto cj
ck:
	*(*uint8)(unsafe.Add(a, uint32(aE+e))) = uint8(bk)
	aE = aE + 1
	goto ch
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl + 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cJ = eu
	goto bl
bm:
	cL = cK - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	cM = cL
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(s+ae<<2))) = 0
	goto br
bs:
	j = aa
	k = 0
	l = s
	goto a
ai:
	cP = n
	goto aj
ag:
	cU = F + 68
cl:
	ai = *(*int32)(unsafe.Add(a, uint32(cU)))
	if ai != ai {
		goto cm
	}
	cV = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	if ai != ai {
		goto cl
	}
	goto ah
cm:
	cV = ai
	goto cn
}
