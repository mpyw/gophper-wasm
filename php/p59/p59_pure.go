//go:build !arm64 && !amd64

package p59

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p58"
	"unsafe"
)

func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ch, fr, z, aa, bb, bc, bd, be, bf, bg, bh, bi, ab, R, S, w int32
	var A, B, C, T, G, ac, ci, ad, fs, ft, fu, fv, fw, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, ae, cs, ct, cu, af, ag, ah, ai, cv, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, cw, c, d, b, g, h, r int32
	var e, t, f, x, u, v, bj, bk, I, bl, bm, cx, cy, cz, cA, at int32
	var bn, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, bo int32
	var bp, bq, J, br, cP, cQ, cR, cS, cT, cU, cV, cW, cX, au, bs, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, bt, U, av, bu, bv, K, c8 int32
	var bw, c9, da, db, dc, dd, de, aw, bx, by, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, bz, du, ax, ay, bA, bB, L int32
	var bC, dv, bD, dw, dx, dy, dz, dA, dB, dC, az, dD, dE, bE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, bF, dP, bG, aA, aB, V, aC, aD int32
	var bH, aE, bI, aF, bJ, bK, N, bL, bM, bN, dQ, dR, dS, dT, aG, bO int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, bP, d7, aH int32
	var aI, bQ, bR, O, bS, bT, d8, bU, d9, ea, eb, ec, ed, ee, aJ, ef int32
	var eg, eh, ei, bV, ej, ek, el, em, bW, en, eo, ep, eq, er, bX, aK int32
	var aL, W, aM, aN, aO, aP, bY, aQ, bZ, b0, P, b1, b2, b3, b4, es int32
	var et, eu, ev, aR, b5, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, b6, eI, aS, aT, b7, b8, Q, b9, ca, cb, cc, eJ, eK, eL, eM int32
	var eN, aU, cd, eO, eP, eQ, eR, ce, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, cf, i, j, s, k, l, n, o, p, q, e2, X, Y, y int32
	var D, E, F, Z, H, aV, e3, aW, fx, fy, fz, fA, fB, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, aX, fd, fe, ff, aY, aZ, a0, a1, fg, a2 int32
	var a3, cg, a4, a5, a6, a7, a8, a9, ba, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq int32
	ch = 0
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fr + l2
	z = l0 + 16
	aa = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bb = aa & 15
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = (ch - l1) & 3
	if ab == ch {
		c = bf
		d = bg
		b = l1
		g = be
		h = bd
		r = bc
		e = bh
		t = aa
		f = bi
		x = bb
		u = l2
		goto f
	}
	if l2 < ab {
		c = bf
		d = bg
		b = l1
		g = be
		h = bd
		r = bc
		e = bh
		t = aa
		f = bi
		x = bb
		u = l2
		goto f
	}
	R = bf
	S = bg
	w = l1
	A = be
	B = bd
	C = bc
	T = bh
	G = aa
	ac = bi
	ci = ab
	ad = bb
i:
	switch ad {
	case 0, 1, 2, 3:
		goto j
	case 4, 5, 6, 7:
		goto k
	case 8, 9, 10, 11:
		goto l
	case 12, 13, 14:
		goto m
	case 15:
		goto n
	default:
		aj = R
		ak = S
		al = w
		am = A
		an = B
		ao = C
		ap = T
		aq = G
		ar = ac
		as = ad
	}
g:
	cw = ci - 1
	if cw != 0 {
		R = aj
		S = ak
		w = al
		A = am
		B = an
		C = ao
		T = ap
		G = aq
		ac = ar
		ci = cw
		ad = as
		goto i
	}
	c = aj
	d = ak
	b = al
	g = am
	h = an
	r = ao
	e = ap
	t = aq
	f = ar
	x = as
	u = l2 - ab
f:
	v = b + u&-16
	switch x {
	case 0:
		goto o
	case 1, 2, 3:
		goto p
	case 4:
		goto q
	case 5, 6, 7:
		goto r
	case 8:
		aA = c
		aB = d
		V = b
		aC = g
		aD = h
		bH = r
		aE = e
		bI = t
		aF = f
		goto d
	case 9, 10, 11:
		goto s
	case 12:
		aK = c
		aL = d
		W = b
		aM = g
		aN = h
		aO = r
		aP = e
		bY = t
		aQ = f
		goto e
	default:
	}
	if u < 16 {
		i = c
		j = d
		s = b
		k = g
		l = h
		n = r
		o = e
		p = t
		q = f
		goto a
	}
	eI = x << 3
	aS = 128 - eI
	aT = eI - 96
	b7 = c
	b8 = d
	Q = b
	b9 = g
	ca = h
	cb = r
	cc = e
	eJ = t
	eK = f
t:
	eL = 597399067
	eM = 17
	eN = -1425107063
	aU = 5
	cd = (base.I32_rotl(eK^(b9*-888307712|int32(uint32(b9*eL)>>(uint(eM)%32)))*eN, int32(19))+cc)*aU + 1444728091
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	eP = int32(int64(eO<<(uint(aT)%32)) | int64(int32(uint32(eJ)>>(uint(aS)%32))))
	eQ = -1578923117
	eR = (cd+base.I32_rotl(b7^(int32(uint32(eP*eQ)>>14)|eP*776732672)*eL, int32(13)))*aU + 850148119
	ce = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	eS = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	eT = int32(int64(ce<<(uint(aT)%32)) | int64(int32(uint32(eS)>>(uint(aS)%32))))
	eU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	eV = int32(int64(eS<<(uint(aT)%32)) | int64(int32(uint32(eU)>>(uint(aS)%32))))
	eW = int32(int64(eU<<(uint(aT)%32)) | int64(int32(uint32(eO)>>(uint(aS)%32))))
	eX = 951274213
	eY = 15
	eZ = (b7+base.I32_rotl(b8^(cb*-1781923840|int32(uint32(cb*eX)>>(uint(eY)%32)))*eQ, eY))*aU - 1764942795
	e0 = 16
	e1 = (b8+base.I32_rotl(cc^(ca*-1752629248|int32(uint32(ca*eN)>>(uint(e0)%32)))*eX, eM))*aU + 197830471
	cf = Q + e0
	if uint32(cf) < uint32(v) {
		b7 = eR
		b8 = eZ
		Q = cf
		b9 = eW
		ca = eV
		cb = eT
		cc = e1
		eJ = ce
		eK = cd
		goto t
	}
	i = eR
	j = eZ
	s = cf
	k = eW
	l = eV
	n = eT
	o = e1
	p = ce
	q = cd
a:
	e2 = u & 15
	if e2 != 0 {
		goto u
	}
	fi = i
	fj = j
	fk = k
	fl = l
	fm = n
	fn = o
	fo = p
	fp = q
	fq = x
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(z))) = fk
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fo&-256 | fq
	return
b:
	cv = 1
	aj = R
	ak = S
	al = w + cv
	am = af
	an = ag
	ao = ah
	ap = T
	aq = ai
	ar = ac
	as = ad + cv
	goto g
n:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cj = 597399067
	ck = 17
	cl = -1425107063
	cm = (A*-888307712 | int32(uint32(A*cj)>>(uint(ck)%32))) * cl
	cn = 951274213
	co = 15
	cp = -1578923117
	cq = (C*-1781923840 | int32(uint32(C*cn)>>(uint(co)%32))) * cp
	cr = (B*-1752629248 | int32(uint32(B*cl)>>16)) * cn
	ae = 5
	cs = (base.I32_rotl(ac^cm, int32(19))+T)*ae + 1444728091
	ct = fw<<24 | int32(uint32(G)>>8)
	cu = (int32(uint32(ct*cp)>>14) | ct*776732672) * cj
	aj = (cs+base.I32_rotl(cu^R, int32(13)))*ae + 850148119
	ak = (base.I32_rotl(S^cq, co)+R)*ae - 1764942795
	al = w + 1
	am = cm
	an = cr
	ao = cq
	ap = (base.I32_rotl(T^cr, ck)+S)*ae + 197830471
	aq = cu
	ar = cs
	as = 0
	goto g
m:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = A
	ag = B
	ah = C
	ai = fv<<24 | int32(uint32(G)>>8)
	goto b
l:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = A
	ag = B
	ah = fu<<24 | int32(uint32(C)>>8)
	ai = G
	goto b
k:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = A
	ag = ft<<24 | int32(uint32(B)>>8)
	ah = C
	ai = G
	goto b
j:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = fs<<24 | int32(uint32(A)>>8)
	ag = B
	ah = C
	ai = G
	goto b
e:
	if uint32(v) <= uint32(W) {
		i = aK
		j = aL
		s = W
		k = aM
		l = aN
		n = aO
		o = aP
		p = bY
		q = aQ
		goto a
	}
	bZ = aK
	b0 = aL
	P = W
	b1 = aM
	b2 = aN
	b3 = aO
	b4 = aP
	es = aQ
w:
	et = 597399067
	eu = 17
	ev = -1425107063
	aR = 5
	b5 = (base.I32_rotl(es^(b1*-888307712|int32(uint32(b1*et)>>(uint(eu)%32)))*ev, int32(19))+b4)*aR + 1444728091
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	ex = -1578923117
	ey = (int32(uint32(ew*ex)>>14) | ew*776732672) * et
	ez = (b5+base.I32_rotl(ey^bZ, int32(13)))*aR + 850148119
	eA = 951274213
	eB = 15
	eC = (bZ+base.I32_rotl(b0^(b3*-1781923840|int32(uint32(b3*eA)>>(uint(eB)%32)))*ex, eB))*aR - 1764942795
	eD = 16
	eE = (b0+base.I32_rotl(b4^(b2*-1752629248|int32(uint32(b2*ev)>>(uint(eD)%32)))*eA, eu))*aR + 197830471
	eF = *(*int32)(unsafe.Add(a, uint32(P+12)))
	eG = *(*int32)(unsafe.Add(a, uint32(P+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(P+4)))
	b6 = P + eD
	if uint32(b6) < uint32(v) {
		bZ = ez
		b0 = eC
		P = b6
		b1 = eH
		b2 = eG
		b3 = eF
		b4 = eE
		es = b5
		goto w
	}
	i = ez
	j = eC
	s = b6
	k = eH
	l = eG
	n = eF
	o = eE
	p = ey
	q = b5
	goto a
s:
	if u < 16 {
		aK = c
		aL = d
		W = b
		aM = g
		aN = h
		aO = r
		aP = e
		bY = t
		aQ = f
		goto e
	}
	d7 = x << 3
	aH = 96 - d7
	aI = d7 + -64
	bQ = c
	bR = d
	O = b
	bS = g
	bT = h
	d8 = r
	bU = e
	d9 = f
x:
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	eb = int32(int64(ea<<(uint(aI)%32)) | int64(int32(uint32(d8)>>(uint(aH)%32))))
	ec = 951274213
	ed = 15
	ee = -1578923117
	aJ = 5
	ef = (base.I32_rotl(bR^(int32(uint32(eb*ec)>>(uint(ed)%32))|eb*-1781923840)*ee, ed)+bQ)*aJ - 1764942795
	eg = 597399067
	eh = 17
	ei = -1425107063
	bV = (base.I32_rotl(d9^(bS*-888307712|int32(uint32(bS*eg)>>(uint(eh)%32)))*ei, int32(19))+bU)*aJ + 1444728091
	ej = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ek = int32(int64(ej<<(uint(aI)%32)) | int64(int32(uint32(ea)>>(uint(aH)%32))))
	el = (int32(uint32(ek*ee)>>14) | ek*776732672) * eg
	em = (bV+base.I32_rotl(el^bQ, int32(13)))*aJ + 850148119
	bW = *(*int32)(unsafe.Add(a, uint32(O+12)))
	en = *(*int32)(unsafe.Add(a, uint32(O+8)))
	eo = int32(int64(bW<<(uint(aI)%32)) | int64(int32(uint32(en)>>(uint(aH)%32))))
	ep = int32(int64(en<<(uint(aI)%32)) | int64(int32(uint32(ej)>>(uint(aH)%32))))
	eq = 16
	er = (bR+base.I32_rotl(bU^(bT*-1752629248|int32(uint32(bT*ei)>>(uint(eq)%32)))*ec, eh))*aJ + 197830471
	bX = O + eq
	if uint32(bX) < uint32(v) {
		bQ = em
		bR = ef
		O = bX
		bS = ep
		bT = eo
		d8 = bW
		bU = er
		d9 = bV
		goto x
	}
	aK = em
	aL = ef
	W = bX
	aM = ep
	aN = eo
	aO = bW
	aP = er
	bY = el
	aQ = bV
	goto e
d:
	if uint32(v) <= uint32(V) {
		i = aA
		j = aB
		s = V
		k = aC
		l = aD
		n = bH
		o = aE
		p = bI
		q = aF
		goto a
	}
	bJ = aA
	bK = aB
	N = V
	bL = aC
	bM = aD
	bN = aE
	dQ = aF
y:
	dR = 597399067
	dS = 17
	dT = -1425107063
	aG = 5
	bO = (base.I32_rotl(dQ^(bL*-888307712|int32(uint32(bL*dR)>>(uint(dS)%32)))*dT, int32(19))+bN)*aG + 1444728091
	dU = *(*int32)(unsafe.Add(a, uint32(N+4)))
	dV = -1578923117
	dW = (int32(uint32(dU*dV)>>14) | dU*776732672) * dR
	dX = (bO+base.I32_rotl(dW^bJ, int32(13)))*aG + 850148119
	dY = 16
	dZ = 951274213
	d0 = (base.I32_rotl(bN^(bM*-1752629248|int32(uint32(bM*dT)>>(uint(dY)%32)))*dZ, dS)+bK)*aG + 197830471
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	d2 = 15
	d3 = (int32(uint32(d1*dZ)>>(uint(d2)%32)) | d1*-1781923840) * dV
	d4 = (bJ+base.I32_rotl(d3^bK, d2))*aG - 1764942795
	d5 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	d6 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	bP = N + dY
	if uint32(bP) < uint32(v) {
		bJ = dX
		bK = d4
		N = bP
		bL = d6
		bM = d5
		bN = d0
		dQ = bO
		goto y
	}
	i = dX
	j = d4
	s = bP
	k = d6
	l = d5
	n = d3
	o = d0
	p = dW
	q = bO
	goto a
r:
	if u < 16 {
		aA = c
		aB = d
		V = b
		aC = g
		aD = h
		bH = r
		aE = e
		bI = t
		aF = f
		goto d
	}
	du = x << 3
	ax = 64 - du
	ay = du - 32
	bA = c
	bB = d
	L = b
	bC = g
	dv = h
	bD = e
	dw = f
z:
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	dy = int32(int64(dx<<(uint(ay)%32)) | int64(int32(uint32(dv)>>(uint(ax)%32))))
	dz = -1425107063
	dA = 16
	dB = 951274213
	dC = 17
	az = 5
	dD = (base.I32_rotl((int32(uint32(dy*dz)>>(uint(dA)%32))|dy*-1752629248)*dB^bD, dC)+bB)*az + 197830471
	dE = 597399067
	bE = (bD+base.I32_rotl(dw^(bC*-888307712|int32(uint32(bC*dE)>>(uint(dC)%32)))*dz, int32(19)))*az + 1444728091
	dF = *(*int32)(unsafe.Add(a, uint32(L+8)))
	dG = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dH = int32(int64(dF<<(uint(ay)%32)) | int64(int32(uint32(dG)>>(uint(ax)%32))))
	dI = -1578923117
	dJ = (int32(uint32(dH*dI)>>14) | dH*776732672) * dE
	dK = (bE+base.I32_rotl(dJ^bA, int32(13)))*az + 850148119
	dL = int32(int64(dG<<(uint(ay)%32)) | int64(int32(uint32(dx)>>(uint(ax)%32))))
	dM = 15
	dN = (int32(uint32(dL*dB)>>(uint(dM)%32)) | dL*-1781923840) * dI
	dO = (bA+base.I32_rotl(dN^bB, dM))*az - 1764942795
	bF = *(*int32)(unsafe.Add(a, uint32(L+12)))
	dP = int32(int64(bF<<(uint(ay)%32)) | int64(int32(uint32(dF)>>(uint(ax)%32))))
	bG = L + dA
	if uint32(bG) < uint32(v) {
		bA = dK
		bB = dO
		L = bG
		bC = dP
		dv = bF
		bD = dD
		dw = bE
		goto z
	}
	aA = dK
	aB = dO
	V = bG
	aC = dP
	aD = bF
	bH = dN
	aE = dD
	bI = dJ
	aF = bE
	goto d
p:
	if u < 16 {
		i = c
		j = d
		s = b
		k = g
		l = h
		n = r
		o = e
		p = t
		q = f
		goto a
	}
	U = x << 3
	av = 32 - U
	bu = c
	bv = d
	K = b
	c8 = g
	bw = e
	c9 = f
A:
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	db = int32(int64(da<<(uint(U)%32)) | int64(int32(uint32(c8)>>(uint(av)%32))))
	dc = 597399067
	dd = 17
	de = -1425107063
	aw = 5
	bx = (base.I32_rotl((int32(uint32(db*dc)>>(uint(dd)%32))|db*-888307712)*de^c9, int32(19))+bw)*aw + 1444728091
	by = *(*int32)(unsafe.Add(a, uint32(K+12)))
	df = *(*int32)(unsafe.Add(a, uint32(K+8)))
	dg = int32(int64(by<<(uint(U)%32)) | int64(int32(uint32(df)>>(uint(av)%32))))
	dh = -1578923117
	di = (int32(uint32(dg*dh)>>14) | dg*776732672) * dc
	dj = (bx+base.I32_rotl(di^bu, int32(13)))*aw + 850148119
	dk = *(*int32)(unsafe.Add(a, uint32(K+4)))
	dl = int32(int64(df<<(uint(U)%32)) | int64(int32(uint32(dk)>>(uint(av)%32))))
	dm = 951274213
	dn = 15
	do = (int32(uint32(dl*dm)>>(uint(dn)%32)) | dl*-1781923840) * dh
	dp = (bu+base.I32_rotl(do^bv, dn))*aw - 1764942795
	dq = int32(int64(dk<<(uint(U)%32)) | int64(int32(uint32(da)>>(uint(av)%32))))
	dr = 16
	ds = (int32(uint32(dq*de)>>(uint(dr)%32)) | dq*-1752629248) * dm
	dt = (bv+base.I32_rotl(ds^bw, dd))*aw + 197830471
	bz = K + dr
	if uint32(bz) < uint32(v) {
		bu = dj
		bv = dp
		K = bz
		c8 = by
		bw = dt
		c9 = bx
		goto A
	}
	i = dj
	j = dp
	s = bz
	k = by
	l = ds
	n = do
	o = dt
	p = di
	q = bx
	goto a
o:
	if u < 16 {
		i = c
		j = d
		s = b
		k = g
		l = h
		n = r
		o = e
		p = t
		q = f
		goto a
	}
	bp = c
	bq = d
	J = b
	br = e
	cP = f
B:
	cQ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	cR = -1578923117
	cS = 597399067
	cT = (int32(uint32(cQ*cR)>>14) | cQ*776732672) * cS
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	cV = 17
	cW = -1425107063
	cX = (int32(uint32(cU*cS)>>(uint(cV)%32)) | cU*-888307712) * cW
	au = 5
	bs = (base.I32_rotl(cX^cP, int32(19))+br)*au + 1444728091
	cY = (base.I32_rotl(cT^bp, int32(13))+bs)*au + 850148119
	cZ = *(*int32)(unsafe.Add(a, uint32(J+8)))
	c0 = 951274213
	c1 = 15
	c2 = (int32(uint32(cZ*c0)>>(uint(c1)%32)) | cZ*-1781923840) * cR
	c3 = (bp+base.I32_rotl(c2^bq, c1))*au - 1764942795
	c4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	c5 = 16
	c6 = (int32(uint32(c4*cW)>>(uint(c5)%32)) | c4*-1752629248) * c0
	c7 = (bq+base.I32_rotl(c6^br, cV))*au + 197830471
	bt = J + c5
	if uint32(bt) < uint32(v) {
		bp = cY
		bq = c3
		J = bt
		br = c7
		cP = bs
		goto B
	}
	i = cY
	j = c3
	s = bt
	k = cX
	l = c6
	n = c2
	o = c7
	p = cT
	q = bs
	goto a
q:
	if u < 16 {
		i = c
		j = d
		s = b
		k = g
		l = h
		n = r
		o = e
		p = t
		q = f
		goto a
	}
	bj = c
	bk = d
	I = b
	bl = g
	bm = e
	cx = f
C:
	cy = 597399067
	cz = 17
	cA = -1425107063
	at = 5
	bn = (base.I32_rotl(cx^(bl*-888307712|int32(uint32(bl*cy)>>(uint(cz)%32)))*cA, int32(19))+bm)*at + 1444728091
	cB = *(*int32)(unsafe.Add(a, uint32(I+8)))
	cC = -1578923117
	cD = (int32(uint32(cB*cC)>>14) | cB*776732672) * cy
	cE = (bn+base.I32_rotl(cD^bj, int32(13)))*at + 850148119
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	cG = 16
	cH = 951274213
	cI = (int32(uint32(cF*cA)>>(uint(cG)%32)) | cF*-1752629248) * cH
	cJ = (base.I32_rotl(cI^bm, cz)+bk)*at + 197830471
	cK = *(*int32)(unsafe.Add(a, uint32(I+4)))
	cL = 15
	cM = (int32(uint32(cK*cH)>>(uint(cL)%32)) | cK*-1781923840) * cC
	cN = (bj+base.I32_rotl(cM^bk, cL))*at - 1764942795
	cO = *(*int32)(unsafe.Add(a, uint32(I+12)))
	bo = I + cG
	if uint32(bo) < uint32(v) {
		bj = cE
		bk = cN
		I = bo
		bl = cO
		bm = cJ
		cx = bn
		goto C
	}
	i = cE
	j = cN
	s = bo
	k = cO
	l = cI
	n = cM
	o = cJ
	p = cD
	q = bn
	goto a
u:
	X = i
	Y = j
	y = s
	D = k
	E = l
	F = n
	Z = o
	H = p
	aV = q
	e3 = e2
	aW = x
D:
	switch aW {
	case 0, 1, 2, 3:
		goto E
	case 4, 5, 6, 7:
		goto F
	case 8, 9, 10, 11:
		goto G
	case 12, 13, 14:
		goto H
	case 15:
		goto I
	default:
		a2 = X
		a3 = Y
		cg = y
		a4 = D
		a5 = E
		a6 = F
		a7 = Z
		a8 = H
		a9 = aV
		ba = aW
	}
h:
	fh = e3 - 1
	if fh != 0 {
		X = a2
		Y = a3
		y = cg
		D = a4
		E = a5
		F = a6
		Z = a7
		H = a8
		aV = a9
		e3 = fh
		aW = ba
		goto D
	}
	fi = a2
	fj = a3
	fk = a4
	fl = a5
	fm = a6
	fn = a7
	fo = a8
	fp = a9
	fq = ba
	goto v
c:
	fg = 1
	a2 = X
	a3 = Y
	cg = y + fg
	a4 = aY
	a5 = aZ
	a6 = a0
	a7 = Z
	a8 = a1
	a9 = aV
	ba = aW + fg
	goto h
I:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	e4 = 597399067
	e5 = 17
	e6 = -1425107063
	e7 = (D*-888307712 | int32(uint32(D*e4)>>(uint(e5)%32))) * e6
	e8 = 951274213
	e9 = 15
	fa = -1578923117
	fb = (F*-1781923840 | int32(uint32(F*e8)>>(uint(e9)%32))) * fa
	fc = (E*-1752629248 | int32(uint32(E*e6)>>16)) * e8
	aX = 5
	fd = (base.I32_rotl(aV^e7, int32(19))+Z)*aX + 1444728091
	fe = fB<<24 | int32(uint32(H)>>8)
	ff = (int32(uint32(fe*fa)>>14) | fe*776732672) * e4
	a2 = (fd+base.I32_rotl(ff^X, int32(13)))*aX + 850148119
	a3 = (base.I32_rotl(Y^fb, e9)+X)*aX - 1764942795
	cg = y + 1
	a4 = e7
	a5 = fc
	a6 = fb
	a7 = (base.I32_rotl(Z^fc, e5)+Y)*aX + 197830471
	a8 = ff
	a9 = fd
	ba = 0
	goto h
H:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aY = D
	aZ = E
	a0 = F
	a1 = fA<<24 | int32(uint32(H)>>8)
	goto c
G:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aY = D
	aZ = E
	a0 = fz<<24 | int32(uint32(F)>>8)
	a1 = H
	goto c
F:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aY = D
	aZ = fy<<24 | int32(uint32(E)>>8)
	a0 = F
	a1 = H
	goto c
E:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aY = fx<<24 | int32(uint32(D)>>8)
	aZ = E
	a0 = F
	a1 = H
	goto c
}
func Fn5588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, cK, c, cL, cM, cN, k, cO, aR, aS, cP, aT, aU, cQ, cR, cS int32
	var aV, h, cT, cU, e, cV, b, i, f, cW, aW, cX, cY, N, C, aX int32
	var aY, cZ, O, P, G, aZ, a0, a1, Q, l, R, D, a2, S, a3, a4 int32
	var H, I, a5, a6, c0, a7, T, a8, a9, c1, U, ba, c2, bb, c3, c4 int32
	var c5, bc, c6, c7, V, W, c8, c9, da, db, bd, dc, be, dd, X, de int32
	var df, dg, bf, dh, di, Y, Z, dj, dk, dl, dm, dn, aa, do, dp, J int32
	var dq, bg, dr, ds, ab, ac, dt, du, dv, dw, dx, dy, dz, n, o, dA int32
	var ad, dB, bh, dC, ae, af, dD, bi, dE, dF, bj, dG, bk, dH, dI, dJ int32
	var bl, dK, dL, ag, ah, dM, dN, dO, dP, dQ, dR, dS, p, q, dT, ai int32
	var dU, bm, dV, aj, ak, dW, bn, dX, dY, bo, dZ, bp, d0, d1, d2, bq int32
	var d3, d4, al, am, d5, d6, d7, d8, d9, ea, eb, ec, ed, br, ee, bs int32
	var ef, eg, eh, bt, ei, ej, an, ao, ek, el, em, en, eo, ep, eq, er int32
	var es, bu, et, bv, eu, ev, ew, bw, ex, ey, ap, aq, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, bx, eI, by, eJ, eK, eL, bz, eM, eN, ar, as int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, bA, eX, bB, eY, eZ, e0, bC int32
	var e1, e2, at, au, e3, e4, e5, e6, e7, e8, e9, fa, fb, bD, fc, bE int32
	var fd, fe, ff, bF, fg, fh, av, aw, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, bG, fr, bH, fs, ft, fu, bI, fv, fw, ax, ay, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, bJ, fG, bK, fH, fI, fJ, bL, fK, fL, az, aA int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, bM, fV, bN, fW, fX, fY, bO int32
	var fZ, f0, aB, aC, f1, f2, f3, f4, f5, f6, aD, f7, aE, f8, f9, ga int32
	var E, gb, bP, gc, bQ, gd, ge, K, gf, bR, gg, gh, aF, aG, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, bS, gs, bT, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, r, gC, bU, bV, s, bW, gD, bX, gE, t, bY, gF, bZ int32
	var gG, u, b0, gH, b1, gI, gJ, b2, gK, b3, gL, gM, gN, b4, gO, b5 int32
	var gP, gQ, gR, b6, gS, b7, gT, gU, gV, b8, gW, b9, gX, gY, F, ca int32
	var cb, cc, aH, g, aI, gZ, cd, g0, ce, aJ, g1, v, w, g2, aK, g3 int32
	var cf, g4, aL, aM, g5, cg, g6, x, y, g7, aN, g8, ch, g9, aO, aP int32
	var ha, ci, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, hu int32
	var L, aQ, hv, z, ct, hw, cu, hx, A, cv, hy, cw, hz, B, cx, hA int32
	var cy, hB, hC, cz, hD, cA, hE, hF, hG, cB, hH, cC, hI, hJ, j, cD int32
	var cE, hK int32
	var cF, hL, hM, hN, hO, cG, cH, hP float64
	var cI, cJ int64
	d = 0
	cF = float64(0)
	cK = m.G0
	c = cK - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(d)
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cI
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 108
	cM = Fn9560(m, cL, 8993358, c+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == -1 {
		goto L
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch cO - 6 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aR == 10 {
		goto O
	}
	aT = k
	aU = aR
P:
	switch aU&255 - 2 {
	case 0, 1, 16:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	case 8, 9, 13, 15:
		goto X
	case 10:
		goto Y
	case 11:
		goto Z
	case 12:
		goto aa
	case 14:
		goto ab
	case 17:
		goto ac
	default:
		aV = 8710061
	}
ad:
	h = aV
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn9532(m, 1, 8677346, c)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
o:
	m.G0 = c + 112
	return
a:
	return
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
c:
	if j == 0 {
		goto o
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+66)))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(cD)
	hP = *(*float64)(unsafe.Add(a, uint32(c)+48))
	*(*float64)(unsafe.Add(a, uint32(j)+64)) = hP
	cE = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if cE != 0 {
		goto ae
	}
af:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(hK-8))) = j
	goto o
N:
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if cb == 0 {
		goto ag
	}
	aH = 0
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	aI = Fn11250(m, g, 8498463, 8)
	a = m.M
	if aI == aH {
		aJ = aH
		goto D
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if gZ != 7 {
		aJ = aH
		goto D
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aI)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cd)+24))
	if g0 != 0 {
		goto ah
	}
	ce = 0
ai:
	aJ = ce
D:
	Fn5563(m, g, 8733714, 4, c+32, c+28)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	v = c + 88
	w = Fn11250(m, g, 8652636, 8)
	a = m.M
	if w == 0 {
		goto d
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if g2 != 10 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if cg&65280 != 0 {
		goto ak
	}
d:
	x = c + 72
	y = Fn11250(m, g, 8582671, 11)
	a = m.M
	if y == 0 {
		goto e
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if g7 != 10 {
		goto al
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if ci&65280 != 0 {
		goto am
	}
e:
	Fn5559(m, g, 8697147, 9, c+36)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn5560(m, g, 8418649, 5, c+67)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	Fn5560(m, g, 8739701, 10, c+66)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn5560(m, g, 8489047, 8, c+65)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	Fn5561(m, g, 8715114, 14, c+60)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	Fn5560(m, g, 8489104, 12, c+59)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	Fn5560(m, g, 8460053, 10, c - -64)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	Fn5557(m, g, 8437213, 15, c+48)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	Fn5557(m, g, 8437348, 12, c+40)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+67)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hN = *(*float64)(unsafe.Add(a, uint32(c)+40))
	hO = *(*float64)(unsafe.Add(a, uint32(c)+48))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cj = aJ
	ck = hs
	cl = hp
	cm = hl
	cn = hm
	co = hn
	cp = ho
	cq = hq
	cG = hN
	cH = hO
	cr = hr
	cs = ht
an:
	hu = *(*int32)(unsafe.Add(a, uint32(ck)))
	L = 1
	aQ = Fn5624(m, hu, c+88, c+72, cj, cm&L, cn&L, cr, co&L, cH, cG, cp&L, cq, cl, cs)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if z == 0 {
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ct&64 != 0 {
		goto f
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)))
	cu = hw - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto f
	}
	if ct&128 != 0 {
		goto ao
	}
	Fn9438(m, z)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A == 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cv&64 != 0 {
		goto g
	}
	hy = *(*int32)(unsafe.Add(a, uint32(A)))
	cw = hy - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto g
	}
	if cv&128 != 0 {
		goto ap
	}
	Fn9438(m, A)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B == 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cx&64 != 0 {
		goto h
	}
	hA = *(*int32)(unsafe.Add(a, uint32(B)))
	cy = hA - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cy
	if cy != 0 {
		goto h
	}
	if cx&128 != 0 {
		goto aq
	}
	Fn9438(m, B)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
h:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if hC == 0 {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hD = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = hD - 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA != 0 {
		goto E
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Fn11795(m, hE)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
E:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	if hG == 0 {
		j = aQ
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hH = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = hH - 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	if cC != 0 {
		j = aQ
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Fn11795(m, hI)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	j = aQ
	goto c
M:
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	e = cU + 16
	cV = m.G0
	b = cV - 128
	m.G0 = b
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(i)
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	f = Fn27955(m, e)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = Fn11250(m, cW, 8546741, 18)
	a = m.M
	if aW != 0 {
		goto ar
	}
	N = 0
as:
	if N != 0 {
		goto at
	}
	C = 0
au:
	if C == 0 {
		F = d
		goto i
	}
	aX = 44
	aY = Fn27947(m, C, aX)
	a = m.M
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cZ == aX {
		goto av
	}
	O = 0
aw:
	if O != 0 {
		goto ax
	}
	ba = C
ay:
	c2 = Fn27948(m, ba, e)
	a = m.M
	if c2 != 0 {
		F = d
		goto i
	}
az:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	c3 = Fn11253(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = Fn11250(m, c5, 8499506, 18)
	a = m.M
	if bc != 0 {
		goto aA
	}
	V = 0
aB:
	if V != 0 {
		goto aC
	}
	W = 0
aD:
	if W == 0 {
		X = 0
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = Fn9494(m, W)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.T0[c8].(func(*base.Module, int32, int32, int32))(m, 3, c9, b - -64)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bd = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	be = Fn11250(m, dc, e, f)
	a = m.M
	if be == bd {
		X = bd
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(be)))
	X = dd
F:
	de = Fn11253(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = Fn11250(m, dg, 8498415, 21)
	a = m.M
	if bf != 0 {
		goto aE
	}
	Y = 0
aF:
	if Y != 0 {
		goto aG
	}
	Z = 0
aH:
	if Z == 0 {
		J = d
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	dk = Fn9494(m, Z)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.T0[dj].(func(*base.Module, int32, int32, int32))(m, 3, dk, b+48)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aa = Fn11250(m, dn, e, f)
	a = m.M
	if aa == 0 {
		J = d
		goto p
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if do != 7 {
		J = d
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	J = dp
p:
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = Fn11250(m, dq, 8524557, 22)
	a = m.M
	if bg != 0 {
		goto aI
	}
	ab = 0
aJ:
	if ab != 0 {
		goto aK
	}
	ac = 0
aL:
	if ac == 0 {
		goto q
	}
	dt = Fn11253(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dt
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = Fn9494(m, ac)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.T0[dv].(func(*base.Module, int32, int32, int32))(m, 3, dw, b+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n = b + 96
	o = Fn11250(m, dz, e, f)
	a = m.M
	if o == 0 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if dA != 10 {
		goto aM
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if bi&65280 != 0 {
		goto aN
	}
j:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dF == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dG = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dG - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
q:
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = Fn11250(m, dJ, 8582658, 24)
	a = m.M
	if bl != 0 {
		goto aO
	}
	ag = 0
aP:
	if ag != 0 {
		goto aQ
	}
	ah = 0
aR:
	if ah == 0 {
		goto r
	}
	dM = Fn11253(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dM
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = Fn9494(m, ah)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.T0[dO].(func(*base.Module, int32, int32, int32))(m, 3, dP, b+112)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	p = b + 80
	q = Fn11250(m, dS, e, f)
	a = m.M
	if q == 0 {
		goto k
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if dT != 10 {
		goto aS
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if bn&65280 != 0 {
		goto aT
	}
k:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dY == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
r:
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn11250(m, d2, 8695789, 22)
	a = m.M
	if bq != 0 {
		goto aU
	}
	al = 0
aV:
	if al != 0 {
		goto aW
	}
	am = 0
aX:
	if am == 0 {
		goto s
	}
	d5 = Fn11253(m)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d5
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = Fn9494(m, am)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	m.T0[d7].(func(*base.Module, int32, int32, int32))(m, 3, d8, b+112)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5559(m, eb, e, f, b+44)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if ed == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ee = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = ee - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs != 0 {
		goto s
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
s:
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = Fn11250(m, eh, 8418462, 18)
	a = m.M
	if bt != 0 {
		goto aY
	}
	an = 0
aZ:
	if an != 0 {
		goto a0
	}
	ao = 0
a1:
	if ao == 0 {
		goto t
	}
	ek = Fn11253(m)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ek
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	en = Fn9494(m, ao)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.T0[em].(func(*base.Module, int32, int32, int32))(m, 3, en, b+112)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5560(m, eq, e, f, b+35)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if es == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = et - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
t:
	ew = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = Fn11250(m, ew, 8739688, 23)
	a = m.M
	if bw != 0 {
		goto a2
	}
	ap = 0
a3:
	if ap != 0 {
		goto a4
	}
	aq = 0
a5:
	if aq == 0 {
		goto u
	}
	ez = Fn11253(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ez
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	eC = Fn9494(m, aq)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.T0[eB].(func(*base.Module, int32, int32, int32))(m, 3, eC, b+112)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5560(m, eF, e, f, b+34)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if eH == 0 {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eI = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = eI - 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
u:
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = Fn11250(m, eL, 8715087, 26)
	a = m.M
	if bz != 0 {
		goto a6
	}
	ar = 0
a7:
	if ar != 0 {
		goto a8
	}
	as = 0
a9:
	if as == 0 {
		goto v
	}
	eO = Fn11253(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eO
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = Fn9494(m, as)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	m.T0[eQ].(func(*base.Module, int32, int32, int32))(m, 3, eR, b+112)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5561(m, eU, e, f, b+28)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if eW == 0 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eX = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = eX - 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
v:
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = Fn11250(m, e0, 8489034, 21)
	a = m.M
	if bC != 0 {
		goto ba
	}
	at = 0
bb:
	if at != 0 {
		goto bc
	}
	au = 0
bd:
	if au == 0 {
		goto w
	}
	e3 = Fn11253(m)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e3
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	e6 = Fn9494(m, au)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	m.T0[e5].(func(*base.Module, int32, int32, int32))(m, 3, e6, b+112)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5560(m, e9, e, f, b+33)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fb == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fc = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = fc - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, fd)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
w:
	ff = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = Fn11250(m, ff, 8488997, 24)
	a = m.M
	if bF != 0 {
		goto be
	}
	av = 0
bf:
	if av != 0 {
		goto bg
	}
	aw = 0
bh:
	if aw == 0 {
		goto x
	}
	fi = Fn11253(m)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fi
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	fl = Fn9494(m, aw)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	m.T0[fk].(func(*base.Module, int32, int32, int32))(m, 3, fl, b+112)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5560(m, fo, e, f, b+27)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fq == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fr = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = fr - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH != 0 {
		goto x
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
x:
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = Fn11250(m, fu, 8437056, 27)
	a = m.M
	if bI != 0 {
		goto bi
	}
	ax = 0
bj:
	if ax != 0 {
		goto bk
	}
	ay = 0
bl:
	if ay == 0 {
		goto y
	}
	fx = Fn11253(m)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fx
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	fA = Fn9494(m, ay)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.T0[fz].(func(*base.Module, int32, int32, int32))(m, 3, fA, b+112)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5557(m, fD, e, f, b+16)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fF == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = fG - 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if bK != 0 {
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, fH)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
y:
	fJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn11250(m, fJ, 8437084, 24)
	a = m.M
	if bL != 0 {
		goto bm
	}
	az = 0
bn:
	if az != 0 {
		goto bo
	}
	aA = 0
bp:
	if aA == 0 {
		goto z
	}
	fM = Fn11253(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fM
	fO = *(*int32)(unsafe.Add(a, _consts[1]))
	fP = Fn9494(m, aA)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.T0[fO].(func(*base.Module, int32, int32, int32))(m, 3, fP, b+112)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5557(m, fS, e, f, b+8)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fU == 0 {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fV = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = fV - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto z
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, fW)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
z:
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn11250(m, fY, 8460040, 23)
	a = m.M
	if bO != 0 {
		goto bq
	}
	aB = 0
br:
	if aB != 0 {
		goto bs
	}
	aC = 0
bt:
	if aC == 0 {
		K = 0
		goto A
	}
	f1 = Fn11253(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f1
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	f4 = Fn9494(m, aC)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	m.T0[f3].(func(*base.Module, int32, int32, int32))(m, 3, f4, b+112)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	aD = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aE = Fn11250(m, f7, e, f)
	a = m.M
	if aE == aD {
		E = aD
		goto G
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if f8 != 6 {
		E = aD
		goto G
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+16)))
	E = base.B2i32(ga == 49)
G:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if gb == 0 {
		K = E
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = gc - 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		K = E
		goto A
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, gd)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	K = E
A:
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = Fn11250(m, gf, 8733575, 17)
	a = m.M
	if bR != 0 {
		goto bu
	}
	aF = 0
bv:
	if aF != 0 {
		goto bw
	}
	aG = 0
bx:
	if aG == 0 {
		goto B
	}
	gi = Fn11253(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	gl = Fn9494(m, aG)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	m.T0[gk].(func(*base.Module, int32, int32, int32))(m, 3, gl, b+112)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5563(m, gp, e, f, b+40, b+36)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if gr == 0 {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gs = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = gs - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto B
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11795(m, gt)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
B:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	hL = *(*float64)(unsafe.Add(a, uint32(b)+16))
	hM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = Fn5624(m, X, b+96, b+80, J, gv, gw, gx, gy, hL, hM, K, gz, gA, gB)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if r == 0 {
		goto H
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if bV == 0 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(bV)+17)) = uint8(bU)
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bW&64 != 0 {
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	bX = gD - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto l
	}
	if bW&128 != 0 {
		goto by
	}
	Fn9438(m, s)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bY&64 != 0 {
		goto m
	}
	gF = *(*int32)(unsafe.Add(a, uint32(t)))
	bZ = gF - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto m
	}
	if bY&128 != 0 {
		goto bz
	}
	Fn9438(m, t)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b0&64 != 0 {
		goto n
	}
	gH = *(*int32)(unsafe.Add(a, uint32(u)))
	b1 = gH - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto n
	}
	if b0&128 != 0 {
		goto bA
	}
	Fn9438(m, u)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
n:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if gJ == 0 {
		goto I
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gK = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = gK - 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if b3 != 0 {
		goto I
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11795(m, gL)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
I:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if gN == 0 {
		goto J
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gO = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = gO - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto J
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, gP)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
J:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if gR == 0 {
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gS = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = gS - 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if b7 != 0 {
		goto K
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11795(m, gT)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
K:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if gV == 0 {
		F = r
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gW = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = gW - 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b9 != 0 {
		F = r
		goto i
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11795(m, gX)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	F = r
i:
	m.G0 = b + 128
	j = F
	goto c
Q:
	aV = 8704188
	goto ad
X:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	h = 8493834
	goto b
ab:
	h = 8894789
	goto b
aa:
	h = 8890053
	goto b
U:
	h = 8414624
	goto b
Z:
	h = 8837936
	goto b
Y:
	h = 8838188
	goto b
W:
	h = 8868385
	goto b
T:
	h = 8757634
	goto b
S:
	h = 8493975
	goto b
R:
	h = 8459706
	goto b
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	h = cS + 16
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	aT = aS + 8
	aU = cP
	goto P
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(aW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	N = cY
	goto as
at:
	C = N + 16
	goto au
av:
	O = aY
	goto aw
ax:
	P = O
	G = C
bB:
	aZ = P - G
	if aZ == 0 {
		goto bC
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a0 == 0 {
		goto bD
	}
	a1 = 1
	Q = G + a1
	l = e
	R = aZ - a1
	D = a0
bE:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if D != a2 {
		H = l
		I = D
		goto C
	}
	if a2 == 0 {
		H = l
		I = D
		goto C
	}
	if R == 0 {
		H = l
		I = D
		goto C
	}
	S = 1
	a3 = l + S
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a4 != 0 {
		Q = Q + S
		l = a3
		R = R - S
		D = a4
		goto bE
	}
	H = a3
	I = 0
C:
	a5 = H
	a6 = I
bF:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a7 = a6 - c0
bG:
	if a7 == 0 {
		goto az
	}
	T = P + 1
	a8 = 44
	a9 = Fn27947(m, T, a8)
	a = m.M
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if c1 == a8 {
		goto bH
	}
	U = 0
bI:
	if U != 0 {
		P = U
		G = T
		goto bB
	}
	ba = T
	goto ay
bC:
	a7 = 0
	goto bG
bD:
	a5 = e
	a6 = 0
	goto bF
bH:
	U = a9
	goto bI
aA:
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	V = c7
	goto aB
aC:
	W = V + 16
	goto aD
aE:
	dh = *(*int32)(unsafe.Add(a, uint32(bf)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+20))
	Y = di
	goto aF
aG:
	Z = Y + 16
	goto aH
aI:
	dr = *(*int32)(unsafe.Add(a, uint32(bg)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+20))
	ab = ds
	goto aJ
aK:
	ac = ab + 16
	goto aL
aM:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	dB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if bh&65280 == 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dC + 1
	goto j
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = dE + 1
	goto j
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(bl)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	ag = dL
	goto aP
aQ:
	ah = ag + 16
	goto aR
aS:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if bm&65280 == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV + 1
	goto k
aT:
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dX + 1
	goto k
aU:
	d3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	al = d4
	goto aV
aW:
	am = al + 16
	goto aX
aY:
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+20))
	an = ej
	goto aZ
a0:
	ao = an + 16
	goto a1
a2:
	ex = *(*int32)(unsafe.Add(a, uint32(bw)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+20))
	ap = ey
	goto a3
a4:
	aq = ap + 16
	goto a5
a6:
	eM = *(*int32)(unsafe.Add(a, uint32(bz)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	ar = eN
	goto a7
a8:
	as = ar + 16
	goto a9
ba:
	e1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	at = e2
	goto bb
bc:
	au = at + 16
	goto bd
be:
	fg = *(*int32)(unsafe.Add(a, uint32(bF)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	av = fh
	goto bf
bg:
	aw = av + 16
	goto bh
bi:
	fv = *(*int32)(unsafe.Add(a, uint32(bI)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+20))
	ax = fw
	goto bj
bk:
	ay = ax + 16
	goto bl
bm:
	fK = *(*int32)(unsafe.Add(a, uint32(bL)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+20))
	az = fL
	goto bn
bo:
	aA = az + 16
	goto bp
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+20))
	aB = f0
	goto br
bs:
	aC = aB + 16
	goto bt
bu:
	gg = *(*int32)(unsafe.Add(a, uint32(bR)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	aF = gh
	goto bv
bw:
	aG = aF + 16
	goto bx
by:
	Fn27978(m, s)
	a = m.M
	goto l
bz:
	Fn27978(m, t)
	a = m.M
	goto m
bA:
	Fn27978(m, u)
	a = m.M
	goto n
ag:
	cc = 0
	cj = cc
	ck = k
	cl = d
	cm = d
	cn = d
	co = d
	cp = d
	cq = d
	cG = cF
	cH = cF
	cr = d
	cs = cc
	goto an
ah:
	ce = cd
	goto ai
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	g3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g3
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if cf&65280 == 0 {
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = g4 + 1
	goto d
ak:
	g6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g6 + 1
	goto d
al:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	g8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if ch&65280 == 0 {
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = g9 + 1
	goto e
am:
	hb = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = hb + 1
	goto e
ao:
	Fn27978(m, z)
	a = m.M
	goto f
ap:
	Fn27978(m, A)
	a = m.M
	goto g
aq:
	Fn27978(m, B)
	a = m.M
	goto h
ae:
	*(*uint8)(unsafe.Add(a, uint32(cE)+17)) = uint8(cD)
	goto af
}
func Fn8059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, g, eC, eD, eE, eF, eG, eH, h, f, eI, eJ, d int32
	var eK, i, eL, eM, eN, eO, eP, j, e, eQ, k, eR, eS, eT, eU, l int32
	var n, eV, eW, eX, eY, c, eZ, o, e0, e1, e2, e3, e4, e5, p int32
	var q, r, s, t int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, x, z, B, D, F, H, J, L, O, Q, S, U, W, Y, aa
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ac, ae, ag, ai, ak, am, ao, aq, as, au, aw, ay, aA, aC, aE, aG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aK, aM, aO, aQ, aS, aU, aW, aY, a0, a2, a4, a6, a8, ba, bc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bg, bi, bk, bm, bo, bq, bs, bu, bw, by, bA, bC, bE, bG, bI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bM, bO, bQ, bS, bU, bW, bY, b0, b2, b4, b6, b8, ca, cc, ce
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cg, ci, ck, cm, co, cq, cs, cu, cw, cy, cA, cC, cE, cG, cI, cK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cM, cO, cQ, cS, cU, cW, cY, c0, c2, c4, c6, c8, da, dc, de, dg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = di, dk, dm, do, dq, ds, du, dw, dy, dA, dC, dE, dG, dI, dK, dM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dO, dQ, dS, dU, dW, dY, d0, d2, d4, d6, d8, ea, ec, ee, eg, ei
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ek, em, eo, eq, es, eu, ew, ey, eA, eC, eM, eR, eX, e2
	u = m.G0
	b = u - 480
	m.G0 = b
	v = Fn9949(m, 9061148, 9, 260, 1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9949(m, 9061158, 9, 261, 1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9949(m, 9094650, 8, 262, 1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9949(m, 9123959, 22, 263, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9949(m, 9102449, 15, 264, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9949(m, 9123982, 16, 265, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9949(m, 9113022, 10, 266, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9949(m, 9080311, 13, 267, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9116730, 25, 268, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9949(m, 9095602, 26, 269, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9949(m, 9111215, 16, 270, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9949(m, 9094816, 12, 271, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9949(m, 9114845, 9, 272, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9949(m, 9116144, 14, 273, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9949(m, 9082804, 6, 274, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9949(m, 9106989, 9, 275, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9949(m, 9116129, 14, 276, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9949(m, 9053512, 12, 277, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9949(m, 9053559, 13, 278, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9949(m, 9119488, 13, 279, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9949(m, 9022788, 7, 280, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9949(m, 9119801, 7, 281, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9949(m, 9076346, 12, 282, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9949(m, 9099062, 12, 283, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9949(m, 9015621, 5, 284, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9949(m, 9108756, 7, 285, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9949(m, 9025872, 6, 286, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9949(m, 9099429, 4, 287, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9949(m, 9099485, 8, 288, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9949(m, 9105888, 6, 289, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9949(m, 9099509, 7, 290, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9949(m, 9066814, 6, 291, 1, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9949(m, 9067530, 4, 292, 1, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9949(m, 9111647, 7, 293, 1, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9949(m, 9111655, 10, 294, 1, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9949(m, 9056844, 5, 295, 1, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9949(m, 9056850, 8, 296, 1, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9949(m, 9092956, 9, 297, 1, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9949(m, 9092966, 12, 298, 1, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9949(m, 9107074, 9, 299, 1, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9949(m, 9107084, 12, 300, 1, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9949(m, 9051524, 4, 301, 1, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn9949(m, 9092396, 8, 302, 1, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9949(m, 9092405, 11, 303, 1, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9949(m, 9106183, 6, 304, 1, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9949(m, 9025342, 9, 305, 1, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9949(m, 9092475, 7, 306, 1, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn9949(m, 9086739, 7, 307, 1, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn9949(m, 9102933, 10, 308, 1, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn9949(m, 9066199, 6, 309, 1, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9949(m, 9069436, 10, 310, 1, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9949(m, 9073544, 4, 311, 1, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9949(m, 9019304, 7, 312, 1, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn9949(m, 9068270, 8, 313, 1, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9949(m, 9007333, 5, 314, 1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9949(m, 9092851, 7, 315, 1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn9949(m, 9009180, 9, 316, 1, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn9949(m, 9015343, 7, 317, 1, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn9949(m, 9105231, 5, 318, 1, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn9949(m, 9099166, 11, 319, 1, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn9949(m, 9084576, 8, 320, 1, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9949(m, 9126723, 8, 321, 1, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn9949(m, 9029212, 10, 322, 1, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn9949(m, 9083706, 7, 323, 1, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9949(m, 9104201, 9, 324, 1, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9949(m, 9122043, 11, 325, 1, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn9949(m, 9127107, 8, 326, 1, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn9949(m, 9027250, 13, 327, 1, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn9949(m, 9027295, 15, 328, 1, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn9949(m, 9027363, 12, 329, 1, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn9949(m, 9009031, 10, 330, 1, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn9949(m, 9061858, 5, 331, 1, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn9949(m, 9027418, 7, 332, 1, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn9949(m, 9027394, 7, 333, 1, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn9949(m, 9007036, 7, 334, 1, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn9949(m, 9059520, 15, 335, 1, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn9949(m, 9039180, 7, 336, 1, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn9949(m, 9026870, 7, 337, 1, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn9949(m, 9116977, 11, 338, 1, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn9949(m, 9075612, 6, 339, 1, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn9949(m, 9050730, 9, 340, 1, l1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn9949(m, 9037845, 12, 341, 1, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn9949(m, 9116770, 11, 342, 1, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn9949(m, 9019405, 6, 343, 1, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn9949(m, 9011869, 7, 344, 1, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn9949(m, 9112990, 10, 345, 1, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn9949(m, 9108883, 6, 346, 1, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn9949(m, 9111711, 6, 347, 1, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn9949(m, 9057006, 5, 348, 1, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn9949(m, 9125511, 9, 349, 1, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn9949(m, 9125468, 9, 350, 1, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn9949(m, 9125593, 10, 351, 1, l1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn9949(m, 9125632, 8, 352, 1, l1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn9949(m, 9125455, 12, 353, 1, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn9949(m, 9125521, 6, 354, 1, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn9949(m, 9103590, 11, 355, 1, l1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn9949(m, 9082929, 12, 356, 1, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn9949(m, 9082915, 13, 357, 1, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn9949(m, 9083070, 11, 358, 1, l1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = Fn9949(m, 9082855, 11, 359, 1, l1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9949(m, 9082900, 14, 360, 1, l1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn9949(m, 9083110, 11, 361, 1, l1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn9949(m, 9083122, 11, 362, 1, l1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn9949(m, 9082978, 10, 363, 1, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn9949(m, 9083058, 11, 364, 1, l1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn9949(m, 9083082, 10, 365, 1, l1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn9949(m, 9082967, 10, 366, 1, l1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = Fn9949(m, 9083093, 16, 367, 1, l1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn9949(m, 9053499, 12, 368, 1, l1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn9949(m, 9119474, 13, 369, 1, l1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9949(m, 9082942, 10, 370, 1, l1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = Fn9949(m, 9082867, 14, 371, 1, l1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn9949(m, 9084463, 14, 372, 1, l1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn9949(m, 9084422, 18, 373, 1, l1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn9949(m, 9083011, 21, 374, 1, l1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn9949(m, 9082989, 21, 375, 1, l1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = Fn9949(m, 9064948, 11, 376, 1, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = Fn9949(m, 9078274, 4, 377, 1, l1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn9949(m, 9052653, 4, 378, 1, l1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn9949(m, 9126419, 5, 379, 1, l1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = Fn9949(m, 9127628, 5, 380, 1, l1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = Fn9949(m, 9020064, 10, 381, 1, l1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = Fn9949(m, 9020128, 13, 382, 1, l1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = Fn9949(m, 9020114, 13, 383, 1, l1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = Fn9949(m, 9020051, 12, 384, 1, l1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = Fn9949(m, 9020088, 13, 385, 1, l1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = Fn9949(m, 9020102, 11, 386, 1, l1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = Fn9949(m, 9020075, 12, 387, 1, l1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn9949(m, 9020152, 11, 388, 1, l1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = Fn9949(m, 9053818, 17, 389, 1, l1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = Fn9949(m, 9053836, 26, 390, 1, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = Fn9949(m, 9015195, 14, 391, 1, l1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = Fn9949(m, 9023255, 9, 392, 1, l1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = Fn9949(m, 9023286, 13, 393, 1, l1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = Fn9949(m, 9098181, 10, 394, 1, l1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = Fn9949(m, 9066821, 20, 395, 1, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = Fn9949(m, 9098239, 11, 396, 1, l1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = Fn9949(m, 9116717, 12, 397, 1, l1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = Fn9949(m, 9126278, 15, 398, 1, l1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = Fn9949(m, 9126294, 13, 399, 1, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = Fn9949(m, 9050561, 26, 400, 1, l1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = Fn9949(m, 9073718, 12, 401, 1, l1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn9949(m, 9076517, 22, 402, 1, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = Fn9949(m, 9054013, 14, 403, 1, l1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn9949(m, 9044432, 10, 404, 1, l1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn9949(m, 9116076, 10, 405, 1, l1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn9949(m, 9015380, 5, 406, 1, l1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = Fn9949(m, 9082843, 11, 407, 1, l1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = Fn9949(m, 9108052, 6, 408, 1, l1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = Fn9949(m, 9093521, 37, 409, 1, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn9949(m, 9093479, 41, 410, 1, l1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = Fn9949(m, 9058778, 15, 411, 1, l1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn9949(m, 9068856, 14, 402, 1, l1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	g = 1
	eC = Fn9949(m, 9105648, 11, g, g, l1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, b+148, int32(0), int32(332))
	eF = *(*int32)(unsafe.Add(a, _consts[3]))
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, 8686593, 8, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 23089824
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eG
	h = 0
	f = Fn9617(m, b+148, h, h)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eE
	Fn9618(m, f, 1, b+32)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = Fn9436(m, 24)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(i)
	eL = 25705
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eL)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	q = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	eM = Fn9629(m, f, d, b+128, 1, i, b+24)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eO&64 != 0 {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	j = eP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	Fn27978(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e = Fn9436(m, 24)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1954047348
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	r = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	eR = Fn9629(m, f, e, b+104, 1, k, b+16)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if eT&64 != 0 {
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	l = eU - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	Fn27978(m, e)
	a = m.M
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	s = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	eV = *(*int32)(unsafe.Add(a, _consts[4]))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	eX = Fn9629(m, f, eW, b+80, 1, n, b+8)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c = Fn9436(m, 24)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(o)
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(e0)
	e1 = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(e1)
	t = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	e2 = Fn9629(m, f, c, b+56, 1, o, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if e4&64 != 0 {
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	p = e5 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto d
	}
	Fn27978(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = f
	m.G0 = b + 480
	return 0
a:
	return 0
}
func Fn9276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, aZ, b, W, X, Y, Z, q, aa, i, c, j, z, A, N, r int32
	var o, a0, a1, a2, ab, a3, a4, ac, a5, a6, E, C, J, ad, ae, af int32
	var ag, a7, a8, ah, O, a9, w, D, F, x, ai, aj, K, ba, bb, bc int32
	var ak, bd, be, al, bf, bg, bh, am, an, ao, e, P, f, d, g, h int32
	var bi, bj, ap, bk, aq, bl, l, n, ar, G, as, bm, at, bn, au, bo int32
	var bp, bq, t, av, br, aw, ax, bs, bt, bu, ay, bv, az, aA, bw, bx int32
	var by, aB, bz, u, aC, aD, bA, bB, bC, aE, bD, Q, bE, aF, aG, aH int32
	var aI, bF, bG, aJ, bH, bI, bJ, H, bK, bL, aK, bM, I, p, bN, bO int32
	var v, aL, R, aM, aN, bP, bQ, bR, aO, y, aP, aQ, bS, bT, bU, aR int32
	var bV, k, bW, aS, bX, bY, aT, S, bZ, aU, b0, b1, b2, b3, aV, aW int32
	var T, aX, aY, b4, U, b5, b6, b7, b8, b9, ca, cb, cc, cd, V, ce int32
	var L, B int32
	var cf, cg int64
	_, _, _, _ = a5, bg, bX, b0
	s = 0
	aZ = m.G0
	b = aZ - 496
	m.G0 = b
	if l3&16 != 0 {
		goto m
	}
	W = 1
n:
	X = s
	Y = -1
	Z = s
	q = s
	aa = s
	i = s
	c = s
	j = s
	z = s
	A = s
o:
	if Y == 1 {
		goto p
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	cf = int64(*(*int32)(unsafe.Add(a, _consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	r = base.B2i32(l4 == N)
	if l5 != 0 {
		goto q
	}
	o = b + 296
r:
	if l4 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	a0 = Fn9226(m, l4, b+316)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ab = 0
	a3 = Fn9238(m, a2, 12, ab, ab)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if a3 == 0 {
		B = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	a5 = Fn9230(m, ac, 19)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
h:
	E = 0
	C = l0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	J = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(uint32(J-48) < 10)|base.B2i32(uint32(J|32-97) < 26) == 0 {
		goto t
	}
u:
	ae = 1
	E = E + ae
	C = C + ae
	goto s
m:
	W = 4
	goto n
v:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 496
	return B
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = d
	B = L
	goto c
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+84))
	*(*int32)(unsafe.Add(a, uint32(V)+84)) = ce | 1024
	L = V
	goto d
i:
	goto w
a:
	b3 = int32(m.ExcTag)
	cg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b3 == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return 0
j:
	if ao == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	S = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(S)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if S != 0 {
		goto A
	}
	aU = 19
B:
	b0 = Fn9230(m, bZ, aU)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(S)
	Fn11853(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto v
p:
	ao = X
	e = z
	P = Z
	f = A
	d = q
	g = aa
	goto j
q:
	o = l5
	goto r
C:
	af = 8629937
	ag = 3
	if J != 58 {
		goto f
	}
	if uint32(E) < 2 {
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if a7 != 47 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if a8 != 47 {
		w = l0
		D = ag
		F = af
		x = l1
		goto g
	}
	if l0 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	O = 0
	Fn9215(m, O, l6, 8, 2, 1, 42, 9138182, O)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = O
	goto c
k:
	goto C
t:
	ad = J - 43
	if 3 < uint32(ad) {
		goto k
	}
	if ad == 1 {
		goto k
	}
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	ai = Fn11250(m, 25634988, F, D)
	a = m.M
	if ai == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	al = m.T0[be].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, F, D, w, x, l4, l2, l3, o, l6)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = al
	if al == 0 {
		goto F
	}
	bg = 25636280
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = b + 80
	am = b + 80
	an = b + 76
	if an == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	ao = 0
	e = x
	P = r
	f = w
	d = bh
	g = o
	goto j
f:
	w = l0
	D = ag
	F = af
	x = l1
	goto g
D:
	ah = 3
	w = C + ah
	D = E
	F = l0
	x = l1 - E - ah
	goto g
E:
	aj = 31
	if uint32(aj) <= uint32(D) {
		goto H
	}
	K = D
I:
	if K != 0 {
		goto J
	}
K:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b+256+K))) = uint8(ba)
	if l7 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 256
	ak = 0
	Fn9215(m, ak, ak, 8, 2, 1, 42, 9137422, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = 0
	goto c
H:
	K = aj
	goto I
J:
	base.MemoryCopy(m, b+256, F, K)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 256
	bb = Fn11845(m, 0, 9137422, b - -64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = bb
	B = 0
	goto c
F:
	B = 0
	goto c
G:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	h = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn9265(m, bi, l6)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if h == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	aq = Fn9494(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	l = aq
	n = j
	ar = aq
N:
	G = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(G)+96)) = ar
	if l3&1 == 0 {
		goto O
	}
	if l3&4 == 0 {
		L = G
		goto d
	}
	az = b + 392
	aA = 0
	base.MemoryFill(m, az, aA, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = f
	bw = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	bx = Fn9238(m, G, 7, aA, az)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aB
	bz = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if bz == 0 {
		goto Q
	}
	u = aB
R:
	if l7 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	if u != 0 {
		goto T
	}
	aC = 8591973
U:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = 0
	Fn9215(m, aD, aD, 8, 2, 1, 10, 8576225, b+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if u == 0 {
		k = c
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bB&64 != 0 {
		k = c
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = bC - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		k = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	Fn9438(m, u)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	k = c
b:
	*(*int32)(unsafe.Add(a, _consts[9])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if h != 0 {
		goto V
	}
	aS = 19
W:
	bX = Fn9230(m, bW, aS)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aT
	B = aT
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	ap = Fn9515(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	l = i
	n = ap
	ar = ap
	goto N
O:
	if l3&18 == 0 {
		L = G
		goto d
	}
	as = 0
	base.MemoryFill(m, b+324, as, int32(68))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = W
	bm = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	at = Fn9238(m, G, 7, as, b+320)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	au = 0
	if at == au {
		goto X
	}
	t = au
	av = at
Y:
	if av != -1 {
		goto Z
	}
	if l7 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	if t != 0 {
		goto ab
	}
	aw = 8591973
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = 0
	Fn9215(m, ax, ax, 8, 2, 1, 9, 8576071, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if t == 0 {
		k = c
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bt&64 != 0 {
		k = c
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = bu - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	Fn9438(m, t)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	k = c
	goto b
X:
	if l8 != 0 {
		goto ad
	}
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+384))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+380))
	t = bq
	av = bp
	goto Y
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(l8))) = bo
	goto ae
Z:
	br = *(*int32)(unsafe.Add(a, uint32(b)+316))
	L = br
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(l7))) = t
	k = c
	goto b
ab:
	aw = t + 16
	goto ac
Q:
	if l3&8 == 0 {
		goto i
	}
	Q = 32
	bE = *(*int32)(unsafe.Add(a, uint32(b)+316))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+100))
	if aF == 0 {
		I = Q
		p = c
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if aG == 0 {
		I = Q
		p = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	aH = 8484530
	aI = 8745522
	bF = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bG = Fn27955(m, aH)
	a = m.M
	aJ = Fn11250(m, bF, aH, bG)
	a = m.M
	if aJ == 0 {
		goto af
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bI = Fn27955(m, aI)
	a = m.M
	bJ = Fn11250(m, bH, aI, bI)
	a = m.M
	H = bJ
ag:
	if H == 0 {
		I = Q
		p = c
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if bK == 4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	aK = Fn11633(m, H, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	I = aK
	p = aK
e:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bO = m.G0
	v = bO - 80
	m.G0 = v
	aL = 0
	base.MemoryFill(m, v+12, aL, int32(68))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 2
	R = b + 312
	if R != 0 {
		goto ai
	}
	aM = aL
aj:
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(aM)
	aN = Fn9238(m, bN, 7, 0, v+8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aN == 0 {
		goto ak
	}
	aO = aN
al:
	m.G0 = v + 80
	if aO == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if l7 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	if y != 0 {
		goto an
	}
	aP = 8591973
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = 0
	Fn9215(m, aQ, aQ, 8, 2, 1, 11, 8576180, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if y == 0 {
		k = p
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bT&64 != 0 {
		k = p
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = bU - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		k = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+491)) = uint8(h)
	Fn9438(m, y)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	k = p
	goto b
P:
	u = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
	k = c
	goto b
T:
	aC = u + 16
	goto U
af:
	H = 0
	goto ag
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	I = bL
	p = c
	goto e
ai:
	aM = 4
	goto aj
ak:
	if R != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(v)+72))
	aO = bR
	goto al
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+68))
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	goto aq
am:
	*(*int32)(unsafe.Add(a, uint32(l7))) = y
	k = p
	goto b
an:
	aP = y + 16
	goto ao
V:
	aS = 3
	goto W
A:
	aU = 3
	goto B
x:
	aV = int32(cg)
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = b + 76
	aY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aY == 0 {
		goto l
	}
	if aX == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b4 == aX {
		goto ar
	}
	U = 0
as:
	if U != 0 {
		goto at
	}
	Fn12098(m, T, aW)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	U = aY
	goto as
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+491)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+472))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+464))
	X = aW
	Y = U
	Z = b6
	q = b9
	aa = b5
	i = cb
	c = cc
	j = ca
	z = b8
	A = b7
	goto o
}
func Fn9883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, c, R, S, r, s, aZ, t, i, T, a0, u, a1, a2, a3, b int32
	var a4, h, a5, j, U, a6, v, V, a7, W, a8, X, Y, a9, Z, ba int32
	var bb, aa, bc, bd, ab, be, ac, bf, ad, bg, bh, ae, af, ag, f, ah int32
	var w, x, bi, e, bj, bk, ai, y, aj, l, z, bl, A, B, C, ak int32
	var al, am, D, an, E, ao, F, bm, ap, bn, bo, bp, bq, aq, br, ar int32
	var bs, as, bt, bu, G, at, g, au, av, bv, n, aw, bw, H, bx, ax int32
	var by, bz, ay, az, aA, aB, aC, bA, o, aD, bB, I, bC, aE, bD, bE int32
	var aF, aG, aH, J, aI, aJ, bF, p, aK, bG, d, bH, bI, aL, bJ, k int32
	var aM, aN, aO, aP, bK, q, aQ, bL, K, bM, bN, aR, L, N, aS, bO int32
	var aT, bP, aU, aV, O, aW, bQ, P, bR, aX, aY, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	_ = bp
	Q = m.G0
	c = Q + -64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != 0 {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto j
	}
	if l3 == 32 {
		goto v
	}
	aB = 23
	if g == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aC == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = bA
	aD = aC << 4
w:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if bB == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if bC != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bD != aB {
		goto e
	}
	bE = Fn27942(m, aE+16, 8662841, aB)
	a = m.M
	if bE == 0 {
		aH = I
		goto x
	}
e:
	aF = 16
	aG = aD - aF
	if aG != 0 {
		o = o + aF
		aD = aG
		goto w
	}
k:
	aH = 0
x:
	J = aH
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if aJ == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	p = bF
	aK = aJ << 4
z:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bG == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bH != l2 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = Fn11323(m, 25635300, bI)
	a = m.M
	if aL == 0 {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = bJ
B:
	if k == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = l3 & aM
	if aN|J == 0 {
		goto C
	}
	if aM&128 == 0 {
		goto D
	}
E:
	if aN == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aW == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	P = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, d, l3, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	if J == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
c:
	aX = 16
	aY = aK - aX
	if aY != 0 {
		p = p + aX
		aK = aY
		goto z
	}
j:
	m.G0 = c - -64
	return
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	Fn11865(m, 64, 9036597, c+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b4
	Fn11865(m, 1, 8908341, c+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bX = Fn9720(m, l3)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = Fn9720(m, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	Fn11865(m, 1, 9244221, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11865(m, 64, 8464208, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	Fn11865(m, 64, 9032221, Q+-16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11865(m, 64, 8442494, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11865(m, 64, 8463943, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	S = R
	r = 0
L:
	s = *(*int32)(unsafe.Add(a, uint32(l1+12+r<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aZ != 0 {
		goto M
	}
	G = S
N:
	at = r + 1
	if uint32(at) < uint32(G) {
		S = G
		r = at
		goto L
	}
	goto u
M:
	t = 0
O:
	i = *(*int32)(unsafe.Add(a, uint32(s+12+t<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if T != 0 {
		goto P
	}
Q:
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if a1 != 6 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	b = Fn9878(m, a2, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = Fn11703(m, b, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = Fn11323(m, 25635300, h)
	a = m.M
	if U == 0 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	v = a6
S:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V&64 != 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	W = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto f
	}
	if V&128 != 0 {
		goto T
	}
	Fn9438(m, h)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	if v == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if X&l3 != 0 {
		goto g
	}
	if l4&X == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y&64 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto b
	}
	if Y&128 == 0 {
		goto m
	}
	Fn27978(m, b)
	a = m.M
b:
	as = t + 1
	bt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(as) < uint32(bt) {
		t = as
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = bu
	goto N
P:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if a0 == 3 {
		goto K
	}
	goto Q
a:
	return
R:
	v = 0
	goto S
T:
	Fn27978(m, h)
	a = m.M
	goto f
m:
	Fn9438(m, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
g:
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aa = int32(uint32(bb)>>30) & 2
	if j != 0 {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = Fn9722(m, l0, b, 0, aa, l2, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq&64 != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = br - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		goto b
	}
	if aq&128 == 0 {
		goto m
	}
	Fn27978(m, b)
	a = m.M
	goto b
U:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = Fn9722(m, l0, b, bc, aa, l2, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac&64 != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto h
	}
	if ac&128 != 0 {
		goto V
	}
	Fn9438(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bh == 0 {
		goto b
	}
	ae = ab + 32
	af = 0
	ag = af
	f = af
W:
	ah = j + 12 + f<<2
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if x == 258 {
		goto I
	}
	if x == 549 {
		goto X
	}
	if ag&1 != 0 {
		goto H
	}
	F = ah
n:
	Fn9865(m, ab+f*24+40, F, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ap = f + 1
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ap) < uint32(bn) {
		ag = base.B2i32(x == 549)
		f = ap
		goto W
	}
	goto b
V:
	Fn27978(m, b)
	a = m.M
	goto h
X:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bj&64 == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(ae+f*24))) = e
	ai = w + 12
	if f == 0 {
		F = ai
		goto n
	}
	y = ae
	aj = f
aa:
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	if l == 0 {
		goto o
	}
	if l == e {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != bl {
		goto o
	}
	A = 0
	if z == A {
		E = A
		goto p
	}
	B = l + 16
	C = e + 16
	ak = z
ab:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if al == am {
		goto ac
	}
	E = al - am
p:
	if E == 0 {
		goto l
	}
o:
	ao = aj - 1
	if ao != 0 {
		y = y + 24
		aj = ao
		goto aa
	}
	F = ai
	goto n
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
	goto Z
ac:
	D = 1
	an = ak - D
	if an != 0 {
		B = B + D
		C = C + D
		ak = an
		goto ab
	}
	E = A
	goto p
v:
	au = 23
	if g == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if av == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = bv
	aw = av << 4
ad:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if bw == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if bx != l2-1+1 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if by != au {
		goto i
	}
	bz = Fn27942(m, ax+16, 8662841, au)
	a = m.M
	if bz == 0 {
		aA = H
		goto ae
	}
i:
	ay = 16
	az = aw - ay
	if az != 0 {
		n = n + ay
		aw = az
		goto ad
	}
q:
	aA = 0
ae:
	J = aA
	goto y
A:
	k = 0
	goto B
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if aP != 0 {
		goto af
	}
r:
	O = 0
s:
	if O != 0 {
		goto G
	}
	goto E
af:
	bK = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	q = bK
	aQ = aP << 4
ag:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if bL == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if K == d {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bM != bN {
		goto d
	}
	aR = 1
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L == N {
		O = aR
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aS != bO {
		goto d
	}
	aT = 16
	bP = Fn27942(m, L+aT, N+aT, aS)
	a = m.M
	if bP == 0 {
		O = aR
		goto s
	}
d:
	aU = 16
	aV = aQ - aU
	if aV != 0 {
		q = q + aU
		aQ = aV
		goto ag
	}
	goto r
	goto r
}
func Fn10009(m *base.Module, l0 int32) {
	a := m.M
	var d, da, db, dc, dd, c, aX, aY, aj, ak, al, aZ, am, an, de, df int32
	var ao, dg, a0, i, ap, aq, a1, a2, a3, a4, a5, a6, ar, w, O, x int32
	var P, as, Q, at, au, y, a7, av, aw, ax, ay, az, a8, a9, ba, bb int32
	var bc, aA, aB, s, bd, dh, be, z, di, bf, dj, t, dk, dl, dm, R int32
	var bg, dn, do, dp, bh, dq, bi, dr, bj, bk, S, ds, dt, bl, aC, aD int32
	var du, bm, dv, dw, bn, bo, aE, bp, bq, dx, aF, dy, aG, T, A, br int32
	var dz, e, dA, dB, aH, dC, B, j, bs, dD, dE, U, k, dF, bt, dG int32
	var bu, dH, dI, C, dJ, dK, bv, dL, D, dM, dN, bw, dO, f, dP, dQ int32
	var bx, dR, dS, dT, dU, dV, dW, by, dX, dY, bz, bA, bB, dZ, d0, bC int32
	var bD, bE, bF, bG, d1, d2, bH, aI, d3, bI, bJ, aJ, d4, bK, V, bL int32
	var d5, W, d6, X, d7, bM, bN, d8, bO, d9, bP, bQ, aK, ea, aL, bR int32
	var bS, eb, b, ec, E, ed, bT, aM, ee, ef, F, aN, l, eg, aO, aP int32
	var bU, bV, bW, bX, bY, bZ, aQ, aR, eh, ei, ej, b0, ek, n, el, b1 int32
	var em, b2, en, b3, eo, b4, b5, ep, b6, eq, b7, er, es, et, eu, o int32
	var G, b8, ev, Y, b9, ew, H, ex, ey, ez, ca, eA, cb, eB, eC, cc int32
	var cd, eD, Z, eE, ce, I, eF, cf, eG, cg, eH, eI, ch, g, eJ, eK int32
	var ci, eL, eM, eN, eO, eP, eQ, eR, cj, eS, aa, ck, eT, J, eU, eV int32
	var cl, eW, cm, eX, eY, cn, co, cp, cq, K, cr, eZ, p, e0, cs, e1 int32
	var ct, e2, cu, e3, cv, cw, e4, cx, cy, e5, h, e6, e7, cz, e8, e9 int32
	var fa, fb, cA, fc, ab, cB, fd, ac, fe, ad, ff, cC, cD, fg, cE, fh int32
	var cF, cG, fi, cH, fj, ae, cI, fk, aS, fl, cJ, af, ag, fm, cK, cL int32
	var fn, cM, fo, fp, ah, ai, fq, cN, cO, fr, cP, fs, cQ, cR, cS, cT int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, cU, u, aT, cV, cW, cX int32
	var cY, L, cZ, fD, fE, fF, fG, fH, c0, c1, c2, c3, c4, c5, aU, q int32
	var c6, fI, fJ, fK, fL, c7, aV, r, aW, fM, c8, fN, fO, c9, N int32
	var fP, fQ, fR, v int64
	_, _, _ = da, de, dm
	d = 0
	da = 25636801
	db = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	dc = db | 4
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(dc)
	dd = m.G0
	c = dd - 208
	m.G0 = c
	aX = -1
	aY = d
	aj = d
	ak = d
	al = d
	aZ = d
	am = d
	an = d
N:
	switch aX - 1 {
	case 0:
		i = al
		ap = am
		aq = an
		goto O
	case 1:
		goto P
	default:
	}
	de = 25636280
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = c + 16
	*(*int32)(unsafe.Add(a, _consts[9])) = ao
	dg = *(*int32)(unsafe.Add(a, _consts[13]))
	a0 = c + 12
	if a0 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0
	i = dg
	ap = 0
	aq = df
O:
	if ap == 0 {
		a9 = i
		ba = aj
		bb = ak
		bc = i
		aA = i
		aB = aq
		goto v
	}
	a1 = i
	a2 = i
	a3 = i
	a4 = ap
	a5 = aq
	a6 = 0
R:
	w = a6
	x = a1
	as = aj
	at = ak
	y = a3
	av = a4
	ar = w
	O = x
	P = as
	Q = at
	au = y
	a7 = av
w:
	if ar == 0 {
		goto S
	}
	if a7 == 0 {
		a9 = Q
		ba = P
		bb = Q
		bc = a2
		aA = P
		aB = a5
		goto v
	}
	w = 0
	x = Q
	y = P
	ar = w
	O = x
	au = y
	goto w
T:
	*(*int32)(unsafe.Add(a, _consts[9])) = aB
	m.G0 = c + 208
	br = 0
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(br)
	if l0 == br {
		goto U
	}
	v = 0
	*(*int64)(unsafe.Add(a, _consts[15])) = v
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cU
	*(*int32)(unsafe.Add(a, _consts[17])) = cU
	*(*int64)(unsafe.Add(a, _consts[18])) = v
	*(*int64)(unsafe.Add(a, _consts[19])) = v
	*(*int64)(unsafe.Add(a, _consts[20])) = v
	*(*int64)(unsafe.Add(a, _consts[21])) = v
	*(*int64)(unsafe.Add(a, _consts[22])) = v
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	aT = *(*int32)(unsafe.Add(a, _consts[24]))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aT
	if aT != cV {
		goto V
	}
W:
	c2 = l0
X:
	c3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(c3) < 2 {
		goto m
	}
	c4 = c3 << 2
	c5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if c2 == 0 {
		goto Y
	}
	aV = c4 - 4
Z:
	r = *(*int32)(unsafe.Add(a, uint32(c5+aV)))
	if r&1 != 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aW&512 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aW | 512
	fM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	if base.B2i32(aW&128 == 0)&base.B2i32(c8 == 8549) != 0 {
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = fN + 1
	m.T0[c8].(func(*base.Module, int32))(m, r)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
n:
	c9 = aV - 4
	if c9 != 0 {
		aV = c9
		goto Z
	}
m:
	*(*int64)(unsafe.Add(a, _consts[27])) = 0
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(N)
	*(*int32)(unsafe.Add(a, _consts[29])) = N
	*(*int32)(unsafe.Add(a, _consts[30])) = N
	*(*int32)(unsafe.Add(a, _consts[31])) = N
	*(*int32)(unsafe.Add(a, _consts[32])) = N
	return
v:
	if aA != 0 {
		goto aa
	}
ab:
	goto T
P:
	a1 = aY
	a2 = al
	a3 = aZ
	a4 = am
	a5 = an
	a6 = 1
	goto R
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	if O != aw {
		goto ac
	}
	ax = O
	ay = au
ad:
	az = c + 16
	*(*int32)(unsafe.Add(a, _consts[9])) = az
	a8 = c + 12
	if a8 == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(az))) = a8
	w = 1
	x = ax
	as = ay
	at = ax
	y = ay
	av = 0
	ar = w
	O = x
	P = as
	Q = at
	au = y
	a7 = av
	goto w
ac:
	ax = aw
	ay = aw
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	s = a9
	bd = aA
af:
	dh = *(*int32)(unsafe.Add(a, _consts[33]))
	be = 1
	z = bd - be
	di = *(*int32)(unsafe.Add(a, _consts[34]))
	bf = dh + z*(di<<(uint(be)%32)&8^24)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if dj == 0 {
		T = s
		A = z
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(bf)))
	dk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dk < 0 {
		T = s
		A = z
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = dl
	fP = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = fP
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	fQ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = fQ
	dm = 25640828
	R = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bg = 0
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dn&4 != 0 {
		goto ag
	}
	bi = *(*int32)(unsafe.Add(a, _consts[36]))
	dr = *(*int32)(unsafe.Add(a, _consts[37]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+(dr|R)<<2)))
	if bj == -1 {
		aC = bg
		goto p
	}
	bk = bj
ah:
	S = bk + bi
	ds = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if ds != R {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if dt != 0 {
		goto x
	}
	aD = S
y:
	du = *(*int32)(unsafe.Add(a, uint32(aD)))
	bm = *(*int32)(unsafe.Add(a, uint32(du)))
	if bm == 0 {
		goto ai
	}
	m.T0[bm].(func(*base.Module, int32))(m, c+184)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto aj
	}
ai:
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	if aG == s {
		T = s
		A = z
		goto o
	}
	T = aG
	A = aG
o:
	if A != 0 {
		s = T
		bd = A
		goto af
	}
	goto ab
aj:
	dw = int32(m.ExcTag)
	fR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dw == 0 {
		goto ak
	}
	m.ExcPending = 1
a:
	return
p:
	aD = aC
	goto y
ag:
	do = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(R) < uint32(do) {
		goto al
	}
am:
	aD = 0
	goto y
al:
	dp = *(*int32)(unsafe.Add(a, _consts[36]))
	bh = dp + R<<4
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if dq != 0 {
		aC = bh
		goto p
	}
	goto am
an:
	aC = bg
	goto p
x:
	bl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bl != -1 {
		bk = bl
		goto ah
	}
	goto an
ak:
	bn = int32(fR)
	m.G0 = c
	bo = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = c + 12
	bq = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bq == 0 {
		goto z
	}
	if bp == 0 {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dx == bp {
		goto ao
	}
	aF = 0
ap:
	if aF == 0 {
		goto aq
	}
	aX = aF
	aY = s
	aj = ba
	ak = bb
	al = bc
	aZ = z
	am = bo
	an = aB
	goto N
z:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aF = bq
	goto ap
aq:
	Fn12098(m, aE, bo)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11316(m, 25636192)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if dA == 1 {
		goto ar
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aH == 0 {
		aI = d
		goto A
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = aH
	j = dC + aH*24
as:
	bs = j - 24
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j-16))))
	if dD == 0 {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, _consts[24]))
	if dE == B {
		goto at
	}
	U = *(*int32)(unsafe.Add(a, uint32(j-4)))
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if dF == 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	dG = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dG - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if C == 0 {
		goto q
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if dJ&64 != 0 {
		goto q
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	bv = dK - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto q
	}
	Fn9438(m, C)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if D == 0 {
		goto r
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if dM&64 != 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D)))
	bw = dN - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto r
	}
	Fn9438(m, D)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if f == 0 {
		goto e
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dP&64 != 0 {
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = dQ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto e
	}
	Fn11312(m, f)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dS&128 != 0 {
		goto au
	}
	Fn9438(m, f)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
e:
	Fn9438(m, k)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if dV&64 != 0 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(U)))
	by = dW - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto D
	}
	Fn9438(m, U)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
D:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dY - 1
	bz = 24
	bA = B*bz - bz
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(j-8)))
	bC = bB + (dZ|d0)<<2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bA != bD {
		goto av
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j-12)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = d2
B:
	bH = B - 1
	if bH != 0 {
		B = bH
		j = bs
		goto as
	}
	aI = d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aI
aw:
	Fn11796(m, 25636296)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[40]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if aJ == bI {
		goto E
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bK = 24
	V = d4 + aJ*bK - bK
	bL = aJ
ax:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(V+8))))
	if d5 == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if d6 == 1 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if X == 0 {
		goto f
	}
	if X&1 != 0 {
		goto ay
	}
	bN = X
az:
	Fn11314(m, bN)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if bO&1 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = 0
f:
	bP = bL - 1
	if bP != 0 {
		V = V - 24
		bL = bP
		goto ax
	}
E:
	bQ = *(*int32)(unsafe.Add(a, _consts[41]))
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if aK != 0 {
		goto aB
	}
	cT = l0
aC:
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if ft != 0 {
		goto aD
	}
aE:
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if fv != 0 {
		goto aF
	}
aG:
	Fn11752(m, 25636568, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	Fn11752(m, 25636584, 1104)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn11752(m, 25636600, 1104)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn11315(m, 25637356)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	Fn11315(m, 25637400)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	Fn11752(m, 25637444, 7440)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	c2 = cT
	goto X
ar:
	Fn11319(m, e, 7439)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aw
at:
	aI = B
	goto A
au:
	Fn27978(m, f)
	a = m.M
	goto e
av:
	bE = bD
aH:
	bF = bE + bB
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if bG != bA {
		bE = bG
		goto aH
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j-12)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = d1
	goto B
ay:
	d7 = *(*int32)(unsafe.Add(a, _consts[42]))
	bM = *(*int32)(unsafe.Add(a, uint32(d7+X)))
	if bM == 0 {
		goto f
	}
	bN = bM
	goto az
aA:
	d9 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(d9+bO))) = 0
	goto f
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	aL = ea + aK*24
	bR = aK
aI:
	bS = aL - 24
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aL-16))))
	if eb == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(bS)))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ec != 0 {
		goto aJ
	}
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b7 != 0 {
		goto aL
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eQ != 2 {
		goto s
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eR&128 != 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cj != 0 {
		goto aM
	}
aN:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cp == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cq == 0 {
		goto c
	}
	K = cp
	cr = cq << 4
aO:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+9))))
	if eZ == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	cs = e0 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs == 0 {
		goto aP
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ct == 26 {
		goto aQ
	}
	cv = p
	cw = ct
aR:
	if cw&-1008 != 0 {
		goto h
	}
	Fn11207(m, cv)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = 0
	cx = 16
	cy = cr - cx
	if cy != 0 {
		K = K + cx
		cr = cy
		goto aO
	}
c:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e5 != 2 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if h == 0 {
		goto s
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if e6&64 != 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(h)))
	cz = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto t
	}
	Fn11312(m, h)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if e9&128 != 0 {
		goto aS
	}
	Fn9438(m, h)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
s:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if fb&64 == 0 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cA != 0 {
		goto aT
	}
aU:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if fi == 0 {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cH == 0 {
		goto g
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = fj
	cI = cH * 24
aV:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ae+8))))
	if fk == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	fl = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if fl != b {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	if cJ == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if af == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if ag == 0 {
		goto i
	}
	if ag&1 != 0 {
		goto aW
	}
	cL = ag
aX:
	Fn11314(m, cL)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if cM&1 != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = 0
i:
	fp = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if ai == 0 {
		goto b
	}
	if ai&1 != 0 {
		goto aZ
	}
	cO = ai
a0:
	Fn11314(m, cO)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if cP&1 != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+72)) = 0
b:
	cQ = 24
	cR = cI - cQ
	if cR != 0 {
		ae = ae + cQ
		cI = cR
		goto aV
	}
g:
	cS = bR - 1
	if cS != 0 {
		aL = bS
		bR = cS
		goto aI
	}
	cT = l0
	goto aC
aJ:
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E == 0 {
		goto F
	}
	if E&1 != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = E
	aN = E + ef<<4
a3:
	if F != aN {
		goto a4
	}
a5:
	Fn9438(m, F)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
F:
	goto aK
a2:
	ed = *(*int32)(unsafe.Add(a, _consts[42]))
	bT = ed + E
	aM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aM == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = aM
	aN = aM + ee<<4
	goto a3
a4:
	l = F
a6:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if eg != 10 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if aP == 0 {
		goto j
	}
	bU = aO + 24
	if aP&1 == 0 {
		goto a7
	}
	bV = aP & -2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW == 0 {
		goto j
	}
	bX = bV + 8
	bY = bX
	bZ = bX + bW<<2
a8:
	aQ = bY
a9:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eh = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if eh != b {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aR)))
	if (l-F)>>4 != ei {
		goto G
	}
	Fn10104(m, bU, aR)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
j:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ek == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	b1 = el - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 == 0 {
		goto ba
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b2 == 26 {
		goto bb
	}
	b4 = n
	b5 = b2
bc:
	if b5&-1008 != 0 {
		goto k
	}
	Fn11207(m, b4)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
k:
	b6 = l + 16
	if b6 != aN {
		l = b6
		goto a6
	}
	goto a5
a7:
	bY = bU
	bZ = aO + 28
	goto a8
G:
	b0 = aQ + 4
	if uint32(b0) < uint32(bZ) {
		aQ = b0
		goto a9
	}
	goto j
ba:
	Fn11795(m, n)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto k
bb:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if en&2 == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = b3
	b5 = eo
	goto bc
aL:
	er = *(*int32)(unsafe.Add(a, _consts[42]))
	es = *(*int32)(unsafe.Add(a, uint32(er+b7)))
	if es == 0 {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, _consts[42]))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	o = *(*int32)(unsafe.Add(a, uint32(et+eu)))
	if o != 0 {
		goto bd
	}
be:
	goto c
bd:
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G == 0 {
		goto H
	}
	if G == b+132 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if b8 != 0 {
		goto bf
	}
bg:
	Fn11312(m, G)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
H:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z == 0 {
		goto I
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Z == eE {
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < ce {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g != 0 {
		goto bj
	}
bk:
	eO = *(*int32)(unsafe.Add(a, _consts[42]))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(eO+eP))) = 0
	goto be
bf:
	ev = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Y = ev
	b9 = b8 * 24
bl:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	if ew == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(Y)))
	ex = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if b != ex {
		goto bm
	}
bn:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if ez == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)))
	eA = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = eA - 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if cb != 0 {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn11795(m, eB)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
l:
	cc = 24
	cd = b9 - cc
	if cd != 0 {
		Y = Y + cc
		b9 = cd
		goto bl
	}
	goto bg
bm:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	if ey&8 == 0 {
		goto l
	}
	goto bn
bh:
	I = Z
bo:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(I+9))))
	if eF == 0 {
		goto J
	}
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = eG - 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn11795(m, eH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
J:
	ch = I + 16
	if uint32(ch) < uint32(Z+ce<<4) {
		I = ch
		goto bo
	}
	goto bi
bj:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eJ&64 != 0 {
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)))
	ci = eK - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto u
	}
	Fn11312(m, g)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eM&128 != 0 {
		goto bp
	}
	Fn9438(m, g)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	goto bk
bp:
	Fn27978(m, g)
	a = m.M
	goto u
aM:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aa = eS
	ck = cj * 24
bq:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if eT == 0 {
		goto K
	}
	J = *(*int32)(unsafe.Add(a, uint32(aa)))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if eU != b {
		goto K
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if eV == 0 {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	eW = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = eW - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if cm != 0 {
		goto L
	}
	eX = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11795(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
L:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
K:
	cn = 24
	co = ck - cn
	if co != 0 {
		aa = aa + cn
		ck = co
		goto bq
	}
	goto aN
aP:
	Fn11795(m, p)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto h
aQ:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if e2&2 == 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = cu
	cw = e3
	goto aR
aS:
	Fn27978(m, h)
	a = m.M
	goto t
aT:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ab = fc
	cB = cA * 24
br:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	if fd == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fe != 2 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if ad == 0 {
		goto d
	}
	if ad&1 != 0 {
		goto bs
	}
	cD = ad
bt:
	Fn11314(m, cD)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if cE&1 != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = 0
d:
	cF = 24
	cG = cB - cF
	if cG != 0 {
		ab = ab + cF
		cB = cG
		goto br
	}
	goto aU
bs:
	ff = *(*int32)(unsafe.Add(a, _consts[42]))
	cC = *(*int32)(unsafe.Add(a, uint32(ff+ad)))
	if cC == 0 {
		goto d
	}
	cD = cC
	goto bt
bu:
	fh = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(fh+cE))) = 0
	goto d
aW:
	fm = *(*int32)(unsafe.Add(a, _consts[42]))
	cK = *(*int32)(unsafe.Add(a, uint32(fm+ag)))
	if cK == 0 {
		goto i
	}
	cL = cK
	goto aX
aY:
	fo = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(fo+cM))) = 0
	goto i
aZ:
	fq = *(*int32)(unsafe.Add(a, _consts[42]))
	cN = *(*int32)(unsafe.Add(a, uint32(fq+ai)))
	if cN == 0 {
		goto b
	}
	cO = cN
	goto a0
a1:
	fs = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(fs+cP))) = 0
	goto b
aD:
	Fn11796(m, 25636536)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	goto aE
aF:
	Fn11796(m, 25636552)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	goto aG
V:
	cW = 24
	cX = cV * cW
	cY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	L = cX + cY - 16
	cZ = aT*cW - cX
bv:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fD != 0 {
		goto bw
	}
bx:
	c0 = 24
	c1 = cZ + c0
	if c1 != 0 {
		L = L - c0
		cZ = c1
		goto bv
	}
	goto W
bw:
	fE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = fE - 1
	fF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(L+8)))
	fH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	*(*int32)(unsafe.Add(a, uint32(cY+(fF|fG)<<2))) = fH
	goto bx
Y:
	aU = c4 - 4
by:
	q = *(*int32)(unsafe.Add(a, uint32(c5+aU)))
	if q&1 != 0 {
		goto M
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if c6&512 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c6 | 512
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = fI + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	m.T0[fK].(func(*base.Module, int32))(m, q)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
M:
	c7 = aU - 4
	if c7 != 0 {
		aU = c7
		goto by
	}
	goto m
	goto m
}
func Fn11226(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, f, j, K, k, t, L, l, N, c, b, O, d, P, Q, u int32
	var v, R, S, g, w, T, U, x, V, W, X, n, Y, Z, h, o int32
	var aa, ab, ac, p, ad, ae, af, ag, y, ah, z, ai, aj, ak, al, A int32
	var B, e, C, D, i, am, an, q, ao, E, ap, aq, r, ar, as, at int32
	var s, F, au, G, av, H, aw, ax, ay, I int32
	_, _, _ = P, ac, ae
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = J
g:
	j = f
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if K != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+136))
	N = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if N == 0 {
		j = l
		goto h
	}
	c = l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+128))
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 1 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+136))
	P = Fn11311(m, d, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u != 2 {
		n = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if v == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = S
	w = v
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if T != 0 {
		goto m
	}
	x = w - 1
	if x != 0 {
		g = g + (R<<1&8 ^ 24)
		w = x
		goto l
	}
e:
	Fn11312(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	n = X
d:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n - 1
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	if Y != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if Z&1 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aa != 166 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if ab == 0 {
		goto n
	}
	Fn11796(m, c+56)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	if E&65280 != 0 {
		goto o
	}
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if aq == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = as + at
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if F&65280 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
b:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = G
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H == G {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax&-1008 != 0 {
		goto c
	}
	Fn11207(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	I = c
r:
	return I
i:
	k = l0
s:
	t = *(*int32)(unsafe.Add(a, uint32(k)+128))
	L = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if L != 0 {
		k = t
		goto s
	}
	c = k
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	n = 1
	goto d
a:
	return 0
m:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto e
n:
	ac = 25636344
	p = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = h
	if l0 == c {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = p
u:
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	ae = Fn9980(m, ad, 8838927, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if ag&1 != 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == y {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj&-1008 != 0 {
		goto f
	}
	Fn11207(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	Fn11227(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if A == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if B == 0 {
		goto x
	}
	i = B
y:
	am = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if am == 0 {
		f = i
		goto g
	}
	I = i
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = p
	goto u
v:
	Fn11591(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
w:
	return l0
x:
	e = A
z:
	C = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if C != 0 {
		e = C
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if D != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
	i = e
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(D)+140)) = 0
	goto B
o:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	goto p
q:
	Fn11591(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11227(m *base.Module, l0 int32) {
	a := m.M
	var a8, a9, Z, aa, j, ab, ac, ad, F, ba, bb, bc, k, bd, be, b int32
	var d, G, ae, bf, bg, bh, bi, af, bj, bk, bl, bm, v, H, bn, ag int32
	var ah, bo, bp, bq, br, bs, bt, c, bu, f, w, I, bv, bw, bx, x int32
	var l, by, ai, bz, aj, bA, J, ak, bB, bC, K, g, bD, al, bE, bF int32
	var L, am, bG, N, O, bH, s, bI, bJ, bK, y, z, an, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, A, bV, bW, bX, P, bY, ao, bZ, ap int32
	var b0, b1, aq, b2, ar, b3, b4, as, b5, Q, b6, b7, b8, b9, ca, cb int32
	var t, cc, cd, ce, cf, at, R, cg, B, ch, ci, au, cj, ck, av, aw int32
	var cl, cm, cn, co, cp, C, cq, cr, cs, ct, cu, cv, ax, cw, cx, ay int32
	var u, cy, az, cz, S, aA, cA, T, aB, cB, cC, cD, aC, n, U, aD int32
	var aE, aF, V, aG, aH, aI, cE, cF, e, aJ, cG, aK, aL, cH, cI, cJ int32
	var aM, cK, cL, cM, cN, aN, cO, cP, D, cQ, aO, cR, aP, cS, aQ, cT int32
	var cU, aR, aS, aT, o, aU, aV, W, cV, cW, cX, h, cY, cZ, aW, c0 int32
	var c1, aX, E, aY, c2, c3, c4, aZ, p, a0, a1, X, c5, c6, c7, c8 int32
	var a2, a3, q, a4, a5, Y, c9, da, db, dc, dd, a6, i, r, de, a7 int32
	var df, dg int32
	var dh int64
	_, _, _, _, _, _ = bm, bn, cF, cH, cL, c1
	a8 = m.G0
	m.G0 = a8 - 32
	a9 = m.G0
	if a9 < 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if Z == 0 {
		k = l0
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aa == 0 {
		goto s
	}
	F = aa
t:
	ba = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if ba != 0 {
		k = F
		goto i
	}
	bb = Fn11226(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = bb
i:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if bd == 0 {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+196)))
	if be&1 == 0 {
		goto u
	}
v:
	a7 = 0
	Fn11869(m, a7, 8586715, a7)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
e:
	dg = m.G0
	m.G0 = dg + 32
	return
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = Z
w:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if ab != 0 {
		j = ab
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if ac != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	F = j
	goto t
x:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+140)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = ad
	goto y
a:
	return
u:
	b = k
	d = k + 196
	G = l0
z:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+196)))
	if ae&8 != 0 {
		goto A
	}
B:
	bh = *(*int32)(unsafe.Add(a, _consts[45]))
	if bh != 0 {
		goto C
	}
D:
	bm = 25636344
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[43])) = H
	bn = 25636352
	ag = *(*int32)(unsafe.Add(a, _consts[46]))
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ah
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	bp = bo & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bp)
	bq = base.B2i32(l0 != b)
	if bq == ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = v
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bs = br | 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bt == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bu == 7 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = an + 1
	if an != 0 {
		goto H
	}
I:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == -1 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	A = m.T0[bU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	if bW != 0 {
		goto b
	}
	if A == 0 {
		goto b
	}
	Fn11796(m, b+56)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if ao&65280 != 0 {
		goto J
	}
K:
	ap = b + 72
	Fn11796(m, ap)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if aq == 0 {
		goto L
	}
	m.T0[aq].(func(*base.Module, int32, int32))(m, c, ap)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ar = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b3 == ar {
		as = ar
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
b:
	Fn11796(m, b+112)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	as = -1
M:
	Q = as
k:
	if Q != 0 {
		goto j
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	b7 = b6 & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(b7)
	*(*int32)(unsafe.Add(a, _consts[46])) = ag
	*(*int32)(unsafe.Add(a, _consts[43])) = v
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b9 = b8 & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b9)
	goto e
A:
	bf = ae & 247
	*(*uint8)(unsafe.Add(a, uint32(G)+196)) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bg != 0 {
		goto e
	}
	goto B
C:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	af = 16
	bj = bi | af
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bl = bk | af
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bl)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = v
	goto F
j:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca != 0 {
		goto N
	}
O:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 28
	cd = *(*int32)(unsafe.Add(a, _consts[47]))
	if cd == -1 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, _consts[47]))
	if at == -1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	if cg&4 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if B == 0 {
		goto f
	}
	if B&1 != 0 {
		goto Q
	}
	au = B
R:
	cj = *(*int32)(unsafe.Add(a, _consts[48]))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ck == 1 {
		goto S
	}
	av = at
T:
	aw = au + av<<2
	cl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cl == 3 {
		goto f
	}
	Fn11602(m, t, aw)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
f:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	co = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[co].(func(*base.Module, int32))(m, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, _consts[50]))
	if cs != C {
		goto V
	}
	Fn11604(m, C, b+56)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
W:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cx = cw & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cx)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ay == ax {
		goto l
	}
	u = ay
X:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cy == 0 {
		goto l
	}
	az = 0
	cz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = cz
	aA = az
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	T = aA + cA + 3
	aB = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if aB != 0 {
		S = aB
		aA = T
		goto Y
	}
	cB = Fn9485(m, T<<4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aC = az
	n = cD
	U = T
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aE = 4
	aF = cB + (U-aD)<<(uint(aE)%32)
	V = aF - 48
	aG = aD + 3
	aH = aG << (uint(aE) % 32)
	if aH != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(aF-16))) = aC
	aI = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+26)))
	if cE&4 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = n
g:
	if aI != 0 {
		aC = V
		n = aI
		U = U - aG
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	aN = V
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
l:
	*(*int32)(unsafe.Add(a, _consts[46])) = ag
	*(*int32)(unsafe.Add(a, _consts[43])) = v
	cO = *(*int32)(unsafe.Add(a, _consts[31]))
	if cO == 0 {
		goto c
	}
	if l0 != b {
		goto ae
	}
	Fn11220(m, b, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	if D == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aO == 0 {
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cR == 1 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+24)))
	if cS == 149 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = aP
	*(*int32)(unsafe.Add(a, uint32(D))) = 25636712
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+24)))
	if cU != 166 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aR != 0 {
		goto ag
	}
	i = l0
	r = b
d:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i)+196)))
	if de&1 == 0 {
		b = i
		d = i + 196
		G = r
		goto z
	}
	goto v
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	Q = 0
	goto k
G:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) < uint32(f) {
		goto ah
	}
	I = w
ai:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv&4 != 0 {
		goto aj
	}
	if uint32(w) <= uint32(f) {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = f
	g = bx + f*24
ak:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if bD == 0 {
		goto al
	}
	Fn11796(m, b+56)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if am&65280 != 0 {
		goto am
	}
an:
	N = K + 1
	O = b + 72
	Fn11796(m, O)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if s != 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	y = 4
	z = N
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	Q = 0
	goto k
ah:
	I = f
	goto ai
ap:
	x = f
	l = bw + f<<4
aq:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if by == 0 {
		goto ar
	}
	Fn11796(m, b+56)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aj = 4
	bA = *(*int32)(unsafe.Add(a, uint32(l+aj)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if ak&65280 != 0 {
		goto as
	}
at:
	Fn11796(m, b+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = aj
	z = x + 1
	goto h
aj:
	if uint32(w) <= uint32(f) {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto ap
ar:
	ai = x + 1
	if ai != I {
		x = ai
		l = l + 16
		goto aq
	}
	goto b
as:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bB + 1
	goto at
al:
	al = K + 1
	if al != I {
		K = al
		g = g + 24
		goto ak
	}
	goto b
am:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bG + 1
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bI&64 != 0 {
		y = 6
		z = N
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ + 1
	y = 262
	z = N
	goto h
H:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	m.T0[bM].(func(*base.Module, int32))(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[31]))
	if bO != 0 {
		goto b
	}
	goto I
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ + 1
	goto K
N:
	Fn11219(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto O
P:
	ce = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[ce].(func(*base.Module, int32))(m, t)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto W
Q:
	ch = *(*int32)(unsafe.Add(a, _consts[42]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+B)))
	au = ci
	goto R
S:
	av = cj
	goto T
U:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cr = cq & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cr)
	aN = 0
	goto ad
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cu = ct & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cu)
	u = C
	goto X
aa:
	base.MemoryCopy(m, V, n, aH)
	goto ab
ac:
	cF = 25636336
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[53])) = aJ
	dh = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, _consts[51])) = dh
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = cG - e
	if aK == 16384 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, _consts[54]))
	if 31 < uint32(aM) {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, _consts[55]))
	if aK != cK {
		goto n
	}
	cL = 25637460
	cM = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cM
	*(*int32)(unsafe.Add(a, _consts[54])) = aM + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = e
	goto g
au:
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(aL) <= 31 {
		goto av
	}
	Fn9438(m, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto g
av:
	cH = 25637468
	cI = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cI
	*(*int32)(unsafe.Add(a, _consts[57])) = aL + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = e
	goto g
n:
	Fn9438(m, e)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto g
o:
	i = a6
	r = l0
	goto d
m:
	if l0 == b {
		goto p
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if c8 == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if a2 == 0 {
		i = l0
		r = l0
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if a3 == 0 {
		goto aw
	}
	Y = a3
ax:
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if c9 != 0 {
		i = Y
		r = l0
		goto d
	}
	da = Fn11226(m, l0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a6 = da
	goto o
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aZ == 0 {
		goto ay
	}
	X = aZ
az:
	c5 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if c5 != 0 {
		goto aA
	}
	c6 = Fn11226(m, l0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	i = c6
	r = b
	goto d
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aS == 0 {
		h = l0
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aT == 0 {
		goto aB
	}
	W = aT
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if cV != 0 {
		h = W
		goto q
	}
	cW = Fn11226(m, l0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	h = cW
q:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+196)))
	if cY&1 != 0 {
		goto aD
	}
	c1 = 25636344
	aX = *(*int32)(unsafe.Add(a, _consts[43]))
	E = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, _consts[43])) = E
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+24)))
	if c2 != 149 {
		goto aE
	}
aF:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+120)))
	if c3 != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[43])) = aX
aI:
	a6 = h
	goto o
af:
	Fn9975(m, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aB:
	o = aS
aJ:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aU != 0 {
		o = aU
		goto aJ
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if aV != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(o)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = o
	W = o
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(aV)+140)) = 0
	goto aL
aD:
	Fn11796(m, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aW = 0
	Fn11869(m, aW, 8586715, aW)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aI
aE:
	*(*int32)(unsafe.Add(a, _consts[52])) = aY
	*(*int32)(unsafe.Add(a, uint32(E))) = 25636712
	goto aF
aG:
	Fn11796(m, h+112)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = 0
	goto aH
ay:
	p = aR
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if a0 != 0 {
		p = a0
		goto aM
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+140))
	if a1 != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(p)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = p
	X = p
	goto az
aN:
	*(*int32)(unsafe.Add(a, uint32(a1)+140)) = 0
	goto aO
aA:
	i = X
	r = b
	goto d
p:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	dd = dc & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(dd)
	goto e
aw:
	q = a2
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if a4 != 0 {
		q = a4
		goto aP
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if a5 != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(q)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	Y = q
	goto ax
aQ:
	*(*int32)(unsafe.Add(a, uint32(a5)+140)) = 0
	goto aR
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cg, b, i, l, ch, ci, cj, aw, ax, ay, n, ck, cl, az, cm, cn int32
	var y, co, R, aA, aB, aC, cp, cq, cr, cs, S, T, ct, aD, aE, U int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, z, A, aN, V, aO, o, e, aP int32
	var aQ, aR, aS, aT, aU, aV, p, aW, cu, cv, cw, cx, aX, cy, cz, cA int32
	var cB, B, aY, C, W, X, cC, aZ, cD, cE, a0, q, D, cF, a1, E int32
	var F, a2, Y, a3, cG, G, a4, a5, Z, cH, cI, a6, a7, cJ, cK, a8 int32
	var cL, aa, a9, ba, bb, cM, cN, cO, cP, ab, ac, cQ, bc, bd, ad, be int32
	var ae, af, bf, bg, bh, cR, bi, H, bj, I, J, bk, K, bl, cS, ag int32
	var bm, cT, bn, bo, bp, cU, cV, cW, cX, bq, cY, cZ, c0, c1, L, br int32
	var ah, bs, ai, c2, N, bt, bu, c3, c4, aj, bv, c5, c6, bw, c7, c8 int32
	var c9, da, db, dc, dd, bx, de, O, by, df, r, dg, dh, di, dj, bz int32
	var dk, bA, bB, bC, bD, dl, dm, bE, dn, s, bF, do, dp, dq, dr, bG int32
	var bH, ds, bI, dt, t, bJ, du, ak, dv, dw, dx, dy, bK, bL, bM, al int32
	var dz, dA, bN, dB, u, bO, dC, f, d, am, bP, dD, bQ, an, bR, P int32
	var Q, dE, bS, dF, dG, bT, ao, bU, ap, aq, dH, dI, dJ, dK, dL, dM int32
	var dN, v, bV, ar, bW, bX, as, j, dO, g, dP, h, dQ, k, dR, bY int32
	var bZ, b0, dS, w, dT, dU, dV, dW, dX, dY, dZ, b1, d0, b2, d1, d2 int32
	var d3, d4, b3, b4, b5, d5, d6, b6, b7, d7, x, b8, d8, d9, ea, eb int32
	var b9, ca, c, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, at, eH, eI, eJ, eK, eL, eM, eN, eO, eP, au, cb, av, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, cc, eZ, e0, e1, cd, ce, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, cf, fd, fe, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	_ = dH
	cg = m.G0
	b = cg - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l&1 != 0 {
		goto r
	}
	if i&268435491 == 0 {
		goto h
	}
	if i&268435456 != 0 {
		goto s
	}
	if i&32 != 0 {
		goto t
	}
	if i&3 != 0 {
		goto u
	}
h:
	aw = 65536
	ax = l & aw
	ay = i & aw
	if ax != ay {
		goto v
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		y = l
		goto c
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ck&64 != 0 {
		y = l
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	az = cl - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		y = l
		goto c
	}
	Fn9438(m, n)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = cn
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y | 131072
	co = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = co
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if R != 0 {
		goto w
	}
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aa == 0 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ba != 0 {
		goto y
	}
	bq = aa << 4
	if a9&255 == 1 {
		goto z
	}
	c0 = Fn9485(m, bq)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	L = c0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	br = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ah = L + br<<4
	bs = L
	ai = br
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = 0
C:
	bt = N + (c2 + ai<<4)
	bu = bt - 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bt-8))))
	if c3 == 12 {
		goto D
	}
	aj = bu
E:
	bv = N + ah
	*(*int32)(unsafe.Add(a, uint32(bv-16))) = aj
	*(*int32)(unsafe.Add(a, uint32(bv-8))) = 12
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if c5 == 11 {
		goto F
	}
G:
	bw = N - 16
	if ah+bw != bs {
		N = bw
		goto C
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c7 + ai
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c8 != 0 {
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c9 != 1 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+76)))
	if db != 1 {
		goto b
	}
	dc = Fn11877(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dc
b:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bx != 0 {
		goto H
	}
I:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if bD == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn11269(m, l0+88, dl+bD, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if bE == 0 {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	s = dn
	bF = bE * 24
J:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if do != 0 {
		goto K
	}
L:
	bG = 24
	bH = bF - bG
	if bH != 0 {
		s = s + bG
		bF = bH
		goto J
	}
i:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ds == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bI == 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = dt
	bJ = bI * 24
M:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if du == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if dv != l0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if dw == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t+20)))
	Fn11349(m, l0, ak, dx)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
d:
	bK = 24
	bL = bJ - bK
	if bL != 0 {
		t = t + bK
		bJ = bL
		goto M
	}
j:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if bM == 0 {
		goto k
	}
	al = l0 + 132
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn11269(m, al, dz+bM, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if bN == 0 {
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	u = dB
	bO = bN * 24
N:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if dC == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	d = *(*int32)(unsafe.Add(a, uint32(u+20)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(am+(bP|dD)<<2)))
	if bQ == -1 {
		goto O
	}
	an = bQ + am
	bR = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bR == d {
		ap = an
		goto l
	}
	P = an
	Q = bR
P:
	dE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if dE != bP {
		goto f
	}
	if Q == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bS != dF {
		goto f
	}
	dG = Fn27942(m, Q+16, d+16, bS)
	a = m.M
	if dG == 0 {
		ap = P
		goto l
	}
f:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bT == -1 {
		goto Q
	}
	ao = bT + am
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bU != d {
		P = ao
		Q = bU
		goto P
	}
	ap = ao
l:
	aq = ap
m:
	if aq != 0 {
		goto R
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if dJ&4 != 0 {
		goto e
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dK != 11 {
		goto S
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dL&-16781313 | 16777216
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+16)))
	if dN&128 == 0 {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 40 <= uint32(bV-ar) {
		goto U
	}
	bW = 56
	bX = bV - v
	if uint32(bX) <= uint32(bW) {
		goto V
	}
	as = bX
W:
	j = Fn9485(m, as)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[59])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + as
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 56
	g = j + 16
X:
	fh = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = fl
	dP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dP | 8
	h = g
n:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dQ != 1 {
		goto Y
	}
	k = Fn9436(m, 40)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(k))) = fq
	bY = k
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bZ + 1
	b0 = bZ * 24
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	w = b0 + dS
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dT&64 != 0 {
		goto aa
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = dU & -17
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dV&64 == 0 {
		goto ab
	}
ac:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dX == 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
		dZ = Fn11766(m, d+16, dY)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = dZ
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = d
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	b2 = (b1 | d0) << 2
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	d2 = *(*int32)(unsafe.Add(a, uint32(b2+d1)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(d3+b2))) = b0
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = d4 + 1
e:
	b3 = 24
	b4 = bO - b3
	if b4 != 0 {
		u = u + b3
		bO = b4
		goto N
	}
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if b5 == 0 {
		goto o
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn11269(m, l0+44, d5+b5, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b6 == 0 {
		goto o
	}
	if l2 != 0 {
		goto ad
	}
	b7 = 125
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	x = d7
	b8 = b6 * 24
af:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if d8 != 0 {
		goto ag
	}
ah:
	b9 = 24
	ca = b8 - b9
	if ca != 0 {
		x = x + b9
		b8 = ca
		goto af
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ed == 0 {
		goto ai
	}
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if ef == 0 {
		goto ak
	}
al:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if eh == 0 {
		goto am
	}
an:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if ej == 0 {
		goto ao
	}
ap:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if el == 0 {
		goto aq
	}
ar:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if en == 0 {
		goto as
	}
at:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ep == 0 {
		goto au
	}
av:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if er == 0 {
		goto aw
	}
ax:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if et == 0 {
		goto ay
	}
az:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if ev == 0 {
		goto aA
	}
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if ex == 0 {
		goto aC
	}
aD:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if ez == 0 {
		goto aE
	}
aF:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if eB == 0 {
		goto aG
	}
aH:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if eD == 0 {
		goto aI
	}
aJ:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if eF == 0 {
		goto aK
	}
aL:
	at = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eH != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = at
p:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eM != 1 {
		goto aN
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if eO != 0 {
		goto aO
	}
aP:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au&16 == 0 {
		av = au
		goto q
	}
	cb = au | 64
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cb
	av = cb
q:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av | eQ&1612759296
	m.G0 = b + 96
	return
v:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e1
	if ay != 0 {
		goto aQ
	}
	cd = 8401747
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	if ax != 0 {
		goto aS
	}
	ce = 8401760
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
	Fn11865(m, 64, 9032791, b+16)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX
	if i&1 != 0 {
		goto aU
	}
	cc = 8476942
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	Fn11865(m, 64, 9033364, b+32)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eU
	Fn11865(m, 64, 9033024, b+48)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eR
	Fn11865(m, 64, 9034385, b - -64)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if i&1 != 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	Fn11865(m, 64, 9033204, b+80)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aB != 0 {
		goto aW
	}
	aX = R << 4
	if aA&255 == 1 {
		goto aX
	}
	cA = Fn9485(m, aX)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	B = cA
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = B + aY<<4
	W = B
	X = aY
aZ:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aZ = cC + X<<4
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cD != cE {
		goto a0
	}
	E = 0
a1:
	F = E + aZ
	a2 = 16
	Y = *(*int32)(unsafe.Add(a, uint32(F-a2)))
	a3 = 12
	cG = *(*int32)(unsafe.Add(a, uint32(F-a3)))
	G = C + E
	a4 = 8
	a5 = G - a4
	Z = *(*int32)(unsafe.Add(a, uint32(F-a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	*(*int32)(unsafe.Add(a, uint32(G-a3))) = cG
	*(*int32)(unsafe.Add(a, uint32(G-a2))) = Y
	if Z&65280 != 0 {
		goto a2
	}
	a6 = Z
a3:
	a7 = 4
	cJ = *(*int32)(unsafe.Add(a, uint32(F-a7)))
	*(*int32)(unsafe.Add(a, uint32(G-a7))) = cJ
	if a6&255 == 11 {
		goto a4
	}
a5:
	a8 = E - 16
	if C+a8 != W {
		E = a8
		goto a1
	}
a6:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cL + X
	goto x
aW:
	aC = (R + aB) << 4
	if aA&255 == 1 {
		goto a7
	}
	cr = Fn9485(m, aC)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	S = cr
a8:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = 4
	aE = S + ct<<(uint(aD)%32)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aF = U << (uint(aD) % 32)
	aG = aE + aF
	aH = aF + T
	aI = U & 3
	if aI != 0 {
		goto a9
	}
	V = aG
	aO = aH
ba:
	if 3 <= uint32((U-1)&268435455) {
		goto bb
	}
	aW = V
bc:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cu == 1 {
		goto bd
	}
	Fn9438(m, T)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
be:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = aW
	W = cx
	X = cw
	goto aZ
a7:
	cp = Fn9436(m, aC)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	S = cp
	goto a8
a9:
	aJ = aG
	aK = aH
	aL = aI
bf:
	aM = 16
	z = aJ - aM
	A = aK - aM
	e3 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(z))) = e4
	aN = aL - 1
	if aN != 0 {
		aJ = z
		aK = A
		aL = aN
		goto bf
	}
	V = z
	aO = A
	goto ba
bb:
	o = V
	e = aO + -64
bg:
	aP = 16
	aQ = o - aP
	e5 = *(*int64)(unsafe.Add(a, uint32(e+56)))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = e5
	aR = 48
	e6 = *(*int64)(unsafe.Add(a, uint32(e+aR)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = e6
	aS = 32
	aT = o - aS
	e7 = *(*int64)(unsafe.Add(a, uint32(e+40)))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(e+aS)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = e8
	aU = o - aR
	e9 = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(e+aP)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = fa
	aV = -64
	p = o + aV
	fb = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fc
	if p != aE {
		o = p
		e = e + aV
		goto bg
	}
	aW = p
	goto bc
bd:
	Fn27978(m, T)
	a = m.M
	goto be
aX:
	cy = Fn9436(m, aX)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	B = cy
	goto aY
a0:
	a0 = 16
	q = C - a0
	D = aZ - a0
bh:
	cf = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(q+8))) = cf
	fd = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fd
	if base.I32_wrap_i64(cf)&255 == 11 {
		goto bi
	}
bj:
	a1 = 16
	if base.B2i32(q == W) == 0 {
		q = q - a1
		D = D - a1
		goto bh
	}
	goto a6
bi:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cF&-33558529 | 33554432
	goto bj
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH + 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = cI
	goto a3
a4:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cK&-33558529 | 33554432
	goto a5
y:
	bb = (aa + ba) << 4
	if a9&255 == 1 {
		goto bk
	}
	cO = Fn9485(m, bb)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ab = cO
bl:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bc = 4
	bd = ab + cQ<<(uint(bc)%32)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	be = ad << (uint(bc) % 32)
	ae = bd + be
	af = be + ac
	if ad&1 == 0 {
		goto bm
	}
	bf = 16
	bg = af - bf
	fe = *(*int64)(unsafe.Add(a, uint32(bg)))
	bh = 8
	cR = *(*int32)(unsafe.Add(a, uint32(af-bh)))
	*(*int32)(unsafe.Add(a, uint32(ae-bh))) = cR
	bi = ae - bf
	*(*int64)(unsafe.Add(a, uint32(bi))) = fe
	H = bi
	bj = bg
bn:
	if ad&268435455 != 1 {
		goto bo
	}
	bp = H
bp:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cU == 1 {
		goto bq
	}
	Fn9438(m, ac)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
br:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = bp
	bs = cX
	ai = cW
	goto B
bk:
	cM = Fn9436(m, bb)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ab = cM
	goto bl
bm:
	H = ae
	bj = af
	goto bn
bo:
	I = 0
bs:
	J = I + bj
	bk = 16
	ff = *(*int64)(unsafe.Add(a, uint32(J-bk)))
	K = I + H
	bl = 8
	cS = *(*int32)(unsafe.Add(a, uint32(J-bl)))
	*(*int32)(unsafe.Add(a, uint32(K-bl))) = cS
	*(*int64)(unsafe.Add(a, uint32(K-bk))) = ff
	ag = 32
	fg = *(*int64)(unsafe.Add(a, uint32(J-ag)))
	bm = 24
	cT = *(*int32)(unsafe.Add(a, uint32(J-bm)))
	*(*int32)(unsafe.Add(a, uint32(K-bm))) = cT
	*(*int64)(unsafe.Add(a, uint32(K-ag))) = fg
	bn = I - ag
	bo = H + bn
	if bo != bd {
		I = bn
		goto bs
	}
	bp = bo
	goto bp
bq:
	Fn27978(m, ac)
	a = m.M
	goto br
z:
	cY = Fn9436(m, bq)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	L = cY
	goto A
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aj = c4
	goto E
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c6&-67112961 | 67108864
	goto G
H:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	O = de
	by = bx * 24
bt:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if df == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	dg = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if dg != l0 {
		goto g
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if dh&16 != 0 {
		goto bu
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if bz == -1 {
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bA = dk<<4 + bz
bv:
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
g:
	bB = 24
	bC = by - bB
	if bC != 0 {
		O = O + bB
		by = bC
		goto bt
	}
	goto I
bu:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bA = di + dj
	goto bv
K:
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	dq = *(*int32)(unsafe.Add(a, uint32(s+20)))
	Fn11359(m, dp, dq, l0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto L
O:
	aq = 0
	goto m
Q:
	aq = 0
	goto m
R:
	dH = Fn11360(m, l0, f, d)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto e
S:
	h = f
	goto n
T:
	h = f
	goto n
U:
	*(*int32)(unsafe.Add(a, uint32(v))) = ar + 40
	g = ar
	goto X
V:
	as = bW
	goto W
Y:
	bY = h
	goto Z
ab:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dW + 1
	goto ac
ad:
	b7 = 113
	goto ae
ag:
	d9 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11361(m, d9, ea, l0, 0, b7)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto ah
ai:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = ee
	goto aj
ak:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = eg
	goto al
am:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = ei
	goto an
ao:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ek
	goto ap
aq:
	em = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = em
	goto ar
as:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = eo
	goto at
au:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = eq
	goto av
aw:
	es = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = es
	goto ax
ay:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = eu
	goto az
aA:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = ew
	goto aB
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ey
	goto aD
aE:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = eA
	goto aF
aG:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = eC
	goto aH
aI:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = eE
	goto aJ
aK:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = eG
	goto aL
aM:
	if at == 0 {
		goto p
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if eI&32 == 0 {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	Fn11865(m, 1, 9251608, b)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = eN
	goto q
aO:
	Fn11362(m, l0, l1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aP
aU:
	cc = 8874930
	goto aV
aQ:
	cd = 8401870
	goto aR
aS:
	ce = 8401879
	goto aT
}
func Fn11384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dx, a0, b, dy, dz, dA, dB, dC, g, G, a1, o, dD, a2, H, I int32
	var dE, J, a3, a4, a5, K, dF, a6, a7, a8, L, N, dG, O, a9, ba int32
	var dH, dI, bb, dJ, P, bc, bd, be, Q, dK, R, bf, bg, dL, dM, bh int32
	var dN, S, bi, bj, bk, T, h, bl, v, dO, dP, dQ, bm, dR, bn, bo int32
	var dS, bp, bq, U, br, bs, V, W, dT, X, bt, bu, dU, dV, bv, dW int32
	var Y, bw, bx, by, Z, bz, w, dX, dY, dZ, d0, bA, d1, aa, bB, d2 int32
	var d3, ab, d4, f, x, d5, bC, ac, d6, ad, d7, ae, d8, d9, ea, af int32
	var bD, eb, ec, ed, bE, i, bF, ag, ee, ah, ef, eg, bG, eh, bH, ai int32
	var bI, bJ, ei, ej, bK, ek, bL, bM, aj, el, ak, em, en, eo, bN, p int32
	var ep, bO, bP, al, e, eq, er, es, bQ, et, bR, bS, bT, bU, eu, d int32
	var ev, ew, ex, bV, ey, bW, bX, bY, ez, eA, c, eB, am, an, ao, eC int32
	var eD, eE, bZ, eF, b0, b1, b2, eG, ap, eH, eI, eJ, b3, eK, aq, b4 int32
	var b5, eL, b6, b7, q, ar, eM, eN, b8, j, b9, eO, eP, k, eQ, as int32
	var eR, at, eS, eT, ca, eU, cb, cc, cd, ce, eV, eW, eX, au, eY, av int32
	var eZ, e0, cf, e1, cg, ch, ci, e2, aw, e3, ax, e4, e5, cj, e6, ck int32
	var cl, cm, e7, ay, e8, az, e9, fa, fb, r, cn, fc, co, cp, cq, cr int32
	var y, l, fd, fe, ff, cs, fg, ct, cu, cv, aA, fh, fi, z, fj, fk int32
	var fl, cw, fm, cx, cy, cz, fn, fo, cA, cB, cC, A, fp, fq, fr, fs int32
	var cD, ft, fu, fv, fw, aB, fx, aC, fy, fz, cE, fA, cF, cG, cH, fB int32
	var fC, aD, fD, aE, fE, fF, cI, fG, cJ, cK, cL, cM, fH, fI, fJ, s int32
	var cN, cO, B, aF, fK, aG, fL, fM, cP, fN, cQ, cR, cS, cT, fO, cU int32
	var fP, fQ, fR, cV, C, aH, fS, aI, fT, fU, cW, fV, D, cX, cY, cZ int32
	var c0, t, fW, fX, fY, c1, fZ, c2, c3, f0, c4, f1, c5, aJ, aK, f2 int32
	var f3, f4, c6, f5, c7, c8, c9, f6, aL, f7, aM, f8, f9, da, ga, db int32
	var aN, dc, dd, gb, n, gc, E, aO, de, aP, gd, aQ, ge, gf, df, gg int32
	var dg, dh, di, dj, gh, gi, gj, dk, gk, aR, aS, dl, aT, gl, aU, gm int32
	var gn, dm, gp, dn, do, dp, gq, gr, dq, F, gs, aV, gt, aW, gu, gv int32
	var gw, dr, u, gx, aX, gy, aY, gz, gA, gB, ds, gC, dt, du, gD, gE int32
	var gF, gG, dv, aZ, gH, gI, gJ, dw int32
	var gK, gL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dz, dH, dL, dP, dU, dY, d8, ef, em, er, ew, eD, eI, eS, eZ, e4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e9, fe, fk, fq, fy, fE, fL, fT, fX, f3, f8, ge, gm, gu, gA
	dx = m.G0
	a0 = 16
	b = dx - a0
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dy&a0 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = a5 + 16
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if dF&4 != 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = a7
	a9 = K
	ba = a7
l:
	dH = Fn11736(m, b+8, O, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	P = O
	bc = bb
	bd = dJ
	be = a9
	Q = ba
m:
	if Q == 0 {
		h = P
		goto c
	}
	base.MemoryCopy(m, bc+bd+16, be, Q)
	h = P
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = h
	v = h + 2
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dO) <= uint32(v) {
		goto n
	}
	bn = h
	bo = bl
o:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(bn+bo)+16)) = uint16(dS)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = v
	bq = bp
	U = v
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = br + 16
	V = *(*int32)(unsafe.Add(a, uint32(br)+12))
	W = U + V
	dT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(W) < uint32(dT) {
		Y = W
		bw = bq
		bx = bs
		by = U
		Z = V
		goto q
	}
	X = W
	bt = bs
	bu = V
r:
	dU = Fn11736(m, b+8, X, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Y = X
	bw = bv
	bx = bt
	by = dW
	Z = bu
q:
	if Z != 0 {
		goto s
	}
t:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = Y
	w = Y + 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dX) <= uint32(w) {
		goto u
	}
	bA = bz
v:
	d1 = 40
	*(*uint8)(unsafe.Add(a, uint32(bA+w+15))) = uint8(d1)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = w
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bB == 0 {
		F = aa
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = d2 + int32(uint32(d3)>>14)&1
	if ab == 0 {
		F = aa
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = bB
	x = 0
w:
	Fn11386(m, b+8, l1, f, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bC&100663296 != 0 {
		goto x
	}
	bE = bC
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bE&134217728 != 0 {
		goto z
	}
	if i == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = i
	bM = ek
B:
	aj = bM + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aj) < uint32(el) {
		bN = bL
		p = aj
		goto C
	}
	ak = aj
D:
	em = Fn11736(m, b+8, ak, 0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = eo
	p = ak
C:
	ep = 36
	*(*uint8)(unsafe.Add(a, uint32(bN+p+15))) = uint8(ep)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = p
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	e = al + p
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eq) <= uint32(e) {
		goto E
	}
	bR = p
	bS = bO
F:
	if al != 0 {
		goto G
	}
H:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = e
	if uint32(x) < uint32(d4) {
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if eu&8 != 0 {
		goto b
	}
	d = e + 3
	ev = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ev) <= uint32(d) {
		goto I
	}
	bW = bU
	bX = e
J:
	bY = bX + bW
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(bY)+18)) = uint8(ez)
	eA = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(bY)+16)) = uint16(eA)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eB == 1 {
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b6 == 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = b7
	ar = 0
L:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(q+24))))
	if uint32((eM-63)&255) <= 1 {
		goto M
	}
	j = ar
N:
	b9 = q + 28
	if uint32(b9) < uint32(b7+b6*28) {
		q = b9
		ar = j
		goto L
	}
	if j == 0 {
		goto b
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if eO != 64 {
		goto b
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	if eP == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch eQ - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	case 5:
		goto R
	case 6:
		goto S
	case 10:
		goto T
	}
	n = Fn11646(m, k)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO != 0 {
		goto U
	}
	aQ = E
V:
	ge = Fn11736(m, b+8, aQ, 0)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = aQ
	dh = df
	di = gg
W:
	if E != 0 {
		goto X
	}
Y:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = dg
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if gi&64 != 0 {
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	dk = gj - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto b
	}
	Fn9438(m, n)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
b:
	aR = x + 1
	if uint32(aR) < uint32(ab) {
		goto Z
	}
aa:
	if aR != ab {
		f = f + 20
		x = aR
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dq != 0 {
		F = dq
		goto d
	}
	aW = 1
ab:
	gu = Fn11736(m, b+8, aW, 0)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dr = gw
	u = aW
ac:
	gx = 41
	*(*uint8)(unsafe.Add(a, uint32(dr+u+15))) = uint8(gx)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = u
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if gy&32 == 0 {
		aZ = aX
		goto f
	}
	aY = u + 2
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(gz) <= uint32(aY) {
		goto ad
	}
	dt = aX
	du = u
ae:
	gD = 8250
	*(*uint16)(unsafe.Add(a, uint32(dt+du)+16)) = uint16(gD)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = aY
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn11386(m, b+8, l1, gF-20, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dv != 0 {
		aZ = dv
		goto f
	}
	dw = 0
af:
	m.G0 = b + 16
	return dw
g:
	if T == 0 {
		h = S
		goto c
	}
	base.MemoryCopy(m, bi+bj+16, bk, T)
	h = S
	goto c
h:
	dL = Fn11736(m, b+8, R, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	S = R
	bi = bh
	bj = dN
	bk = bf
	T = bg
	goto g
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = g
	U = dK
	goto p
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	N = a8 + L
	dG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(N) < uint32(dG) {
		P = N
		bc = g
		bd = a8
		be = o
		Q = L
		goto m
	}
	O = N
	a9 = o
	ba = L
	goto l
i:
	dz = Fn11736(m, b+8, 1, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dC = 38
	*(*uint8)(unsafe.Add(a, uint32(dB+16))) = uint8(dC)
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = a1 + 16
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if dD&4 == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = Fn27955(m, o)
	a = m.M
	I = a2 + H
	dE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(I) < uint32(dE) {
		S = I
		bi = g
		bj = a2
		bk = o
		T = H
		goto g
	}
	R = I
	bf = o
	bg = H
	goto h
a:
	return 0
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = a4
	bt = a3 + 16
	bu = a4
	goto r
k:
	a6 = Fn27955(m, K)
	a = m.M
	R = a6
	bf = K
	bg = a6
	goto h
n:
	dP = Fn11736(m, b+8, v, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = dR
	bo = bm
	goto o
s:
	base.MemoryCopy(m, bw+by+16, bx, Z)
	goto t
u:
	dY = Fn11736(m, b+8, w, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bA = d0
	goto v
d:
	gs = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aV = gs + 1
	gt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aV) < uint32(gt) {
		dr = F
		u = aV
		goto ac
	}
	aW = aV
	goto ab
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == 0 {
		goto ai
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = d6 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ad) < uint32(d7) {
		af = ad
		bD = ac
		goto aj
	}
	ae = ad
ak:
	d8 = Fn11736(m, b+8, ae, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = ae
	bD = ea
aj:
	eb = 38
	*(*uint8)(unsafe.Add(a, uint32(af+bD+15))) = uint8(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = af
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bE = ed
	goto y
ai:
	ae = 1
	goto ak
z:
	if i == 0 {
		goto al
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = bF + 3
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ag) < uint32(ee) {
		bH = i
		ai = ag
		bI = bF
		goto am
	}
	ah = ag
an:
	ef = Fn11736(m, b+8, ah, 0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	ai = ah
	bI = eh
am:
	bJ = bH + bI
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+18)) = uint8(ei)
	ej = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(bJ)+16)) = uint16(ej)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ai
	bL = bK
	bM = ai
	goto B
al:
	ah = 3
	goto an
A:
	ak = 1
	goto D
E:
	er = Fn11736(m, b+8, e, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	et = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = et
	bS = bQ
	goto F
G:
	bT = 16
	base.MemoryCopy(m, bR+bS+bT, bP+bT, al)
	goto H
I:
	ew = Fn11736(m, b+8, d, 0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = bV
	bX = ey
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am != 0 {
		goto ao
	}
	ap = e + 12
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eH) <= uint32(ap) {
		goto ap
	}
	aq = c
	b4 = d
aq:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ap
	b5 = aq + b4
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(b5)+24)) = uint8(eL)
	gK = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b5)+16)) = gK
	goto b
ao:
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = an + d
	eC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eC) <= uint32(ao) {
		goto ar
	}
	b0 = c
	b1 = d
as:
	if an != 0 {
		goto at
	}
au:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = ao
	goto b
ar:
	eD = Fn11736(m, b+8, ao, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = bZ
	b1 = eF
	goto as
at:
	b2 = 16
	base.MemoryCopy(m, b0+b1+b2, am+b2, an)
	goto au
ap:
	eI = Fn11736(m, b+8, ap, 0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aq = b3
	b4 = eK
	goto aq
M:
	eN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if eN == x+1 {
		goto av
	}
	b8 = ar
aw:
	j = b8
	goto N
av:
	b8 = q
	goto aw
T:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	if cN != 517 {
		goto ax
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	if fP != 64 {
		goto e
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+16)))
	if fQ != 6 {
		goto e
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	C = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if c != 0 {
		goto ay
	}
	aI = C
az:
	fT = Fn11736(m, b+8, aI, 0)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	D = aI
	cX = cW
	cY = fV
aA:
	if C != 0 {
		goto aB
	}
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = D
	t = D + 2
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fW) <= uint32(t) {
		goto aD
	}
	c2 = c0
	c3 = D
aE:
	f0 = 14906
	*(*uint16)(unsafe.Add(a, uint32(c3+c2)+16)) = uint16(f0)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = t
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	aK = aJ + t
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f2) <= uint32(aK) {
		goto aF
	}
	c7 = t
	c8 = c4
aG:
	if aJ != 0 {
		goto aH
	}
aI:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = aK
	goto b
S:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+24))
	if fw == 0 {
		goto aJ
	}
	if c == 0 {
		goto aK
	}
	aD = e + 8
	fD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aD) < uint32(fD) {
		cJ = aD
		cK = c
		cL = d
		goto aL
	}
	aE = aD
aM:
	fE = Fn11736(m, b+8, aE, 0)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = aE
	cK = cI
	cL = fG
aL:
	cM = cK + cL
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(cM)+20)) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = cJ
	goto b
R:
	if c == 0 {
		goto aN
	}
	ay = e + 4
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ay) < uint32(e8) {
		r = ay
		cn = c
		goto aO
	}
	az = ay
aP:
	e9 = Fn11736(m, b+8, az, 0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = az
	cn = fb
aO:
	fc = 39
	*(*uint8)(unsafe.Add(a, uint32(r+cn+15))) = uint8(fc)
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = r
	cp = 10
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if uint32(cp) <= uint32(cr) {
		goto aQ
	}
	y = cr
aR:
	l = y + r
	fd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fd) <= uint32(l) {
		goto aS
	}
	ct = r
	cu = co
aT:
	if y != 0 {
		goto aU
	}
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = l
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	if uint32(fi) < 11 {
		goto aW
	}
	z = l + 3
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fj) <= uint32(z) {
		goto aX
	}
	cx = aA
	cy = l
aY:
	cz = cx + cy
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(cz)+18)) = uint8(fn)
	fo = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(cz)+16)) = uint16(fo)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = z
	cB = z
	cC = cA
aZ:
	A = cB + 1
	fp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fp) <= uint32(A) {
		goto a0
	}
	cD = cC
a1:
	ft = 39
	*(*uint8)(unsafe.Add(a, uint32(cD+A+15))) = uint8(ft)
	fu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = A
	goto b
O:
	if c == 0 {
		goto a2
	}
	aw = e + 7
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aw) < uint32(e3) {
		ck = aw
		cl = c
		cm = d
		goto a3
	}
	ax = aw
a4:
	e4 = Fn11736(m, b+8, ax, 0)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = ax
	cl = cj
	cm = e6
a3:
	*(*int32)(unsafe.Add(a, uint32(cl+cm)+16)) = 1819047278
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = ck
	goto b
Q:
	if c == 0 {
		goto a5
	}
	au = e + 7
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(au) < uint32(eY) {
		cg = au
		ch = c
		ci = d
		goto a6
	}
	av = au
a7:
	eZ = Fn11736(m, b+8, av, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = av
	ch = cf
	ci = e1
a6:
	*(*int32)(unsafe.Add(a, uint32(ch+ci)+16)) = 1702195828
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = cg
	goto b
P:
	if c == 0 {
		goto a8
	}
	as = e + 8
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(as) < uint32(eR) {
		cb = as
		cc = c
		cd = d
		goto a9
	}
	at = as
ba:
	eS = Fn11736(m, b+8, at, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = at
	cc = ca
	cd = eU
a9:
	ce = cc + cd
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(ce)+20)) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = cb
	goto b
a8:
	at = 5
	goto ba
a5:
	av = 4
	goto a7
a2:
	ax = 4
	goto a4
aN:
	az = 1
	goto aP
aQ:
	y = cp
	goto aR
aS:
	fe = Fn11736(m, b+8, l, 0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = fg
	cu = cs
	goto aT
aU:
	cv = 16
	base.MemoryCopy(m, ct+cu+cv, cq+cv, y)
	goto aV
aW:
	cB = l
	cC = aA
	goto aZ
aX:
	fk = Fn11736(m, b+8, z, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = cw
	cy = fm
	goto aY
a0:
	fq = Fn11736(m, b+8, A, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cD = fs
	goto a1
aJ:
	if c == 0 {
		goto bb
	}
	aB = e + 5
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aB) < uint32(fx) {
		cF = aB
		cG = c
		cH = d
		goto bc
	}
	aC = aB
bd:
	fy = Fn11736(m, b+8, aC, 0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = aC
	cG = cE
	cH = fA
bc:
	fB = 23899
	*(*uint16)(unsafe.Add(a, uint32(cG+cH)+16)) = uint16(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = cF
	goto b
bb:
	aC = 2
	goto bd
aK:
	aE = 5
	goto aM
e:
	if c == 0 {
		goto be
	}
	aL = e + 15
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aL) < uint32(f7) {
		db = aL
		aN = c
		dc = d
		goto bf
	}
	aM = aL
bg:
	f8 = Fn11736(m, b+8, aM, 0)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = aM
	aN = da
	dc = ga
bf:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = db
	dd = aN + dc
	gb = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(dd)+24)) = gb
	gL = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(dd)+16)) = gL
	goto b
ax:
	if cN != 65 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	B = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if c != 0 {
		goto bh
	}
	aG = B
bi:
	fL = Fn11736(m, b+8, aG, 0)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = aG
	cR = cP
	cS = fN
bj:
	if B != 0 {
		goto bk
	}
bl:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = cQ
	goto b
bh:
	aF = B + d
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aF) < uint32(fK) {
		cQ = aF
		cR = c
		cS = d
		goto bj
	}
	aG = aF
	goto bi
bk:
	cT = 16
	base.MemoryCopy(m, cR+cS+cT, cO+cT, B)
	goto bl
ay:
	aH = C + d
	fS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aH) < uint32(fS) {
		D = aH
		cX = c
		cY = d
		goto aA
	}
	aI = aH
	goto az
aB:
	cZ = 16
	base.MemoryCopy(m, cX+cY+cZ, cV+cZ, C)
	goto aC
aD:
	fX = Fn11736(m, b+8, t, 0)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = c1
	c3 = fZ
	goto aE
aF:
	f3 = Fn11736(m, b+8, aK, 0)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = f5
	c8 = c6
	goto aG
aH:
	c9 = 16
	base.MemoryCopy(m, c7+c8+c9, c5+c9, aJ)
	goto aI
be:
	aM = 12
	goto bg
U:
	de = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = de + E
	gd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aP) < uint32(gd) {
		dg = aP
		dh = aO
		di = de
		goto W
	}
	aQ = aP
	goto V
X:
	dj = 16
	base.MemoryCopy(m, dh+di+dj, n+dj, E)
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS == 0 {
		goto bm
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = dl + 2
	gl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aT) < uint32(gl) {
		dn = aS
		do = aT
		dp = dl
		goto bn
	}
	aU = aT
bo:
	gm = Fn11736(m, b+8, aU, 0)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	dn = dm
	do = aU
	dp = gp
bn:
	gq = 8236
	*(*uint16)(unsafe.Add(a, uint32(dn+dp)+16)) = uint16(gq)
	gr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gr)+12)) = do
	goto aa
bm:
	aU = 2
	goto bo
f:
	gH = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+gH)+16)) = uint8(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dw = gJ
	goto af
ad:
	gA = Fn11736(m, b+8, aY, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	dt = ds
	du = gC
	goto ae
}
func Fn12375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ci, e9, f, fa, cj, a5, a6, ck, fb, cl, al, Q, fc, l, fd, fe int32
	var cm, ff, am, cn, fg, fh, fi, fj, fk, co, e, fl, g, R, cp, fm int32
	var j, an, cq, fn, fo, fp, fq, fr, ao, cr, fs, ft, fu, fv, fw, ap int32
	var cs, fx, fy, fz, fA, fB, aq, fC, x, fD, fE, C, D, a7, a8, ct int32
	var cu, ar, fF, a9, as, fG, cv, fH, E, S, fI, cw, cx, ba, bb, cy int32
	var at, cz, cA, bc, cB, fJ, au, fK, cC, fL, h, T, fM, fN, F, bd int32
	var fO, cD, U, V, fP, av, fQ, fR, cE, fS, fT, fU, fV, W, aw, cF int32
	var fW, fX, fY, fZ, f0, cG, cH, be, f1, cI, f2, b, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, bf, gd, ge, gf, gg, gh, bg, cJ, gi, cK int32
	var cL, cM, cN, gj, cO, bh, gk, G, cP, y, gl, ax, ay, gm, az, gn int32
	var cQ, cR, cS, cT, bi, cU, cV, cW, bj, cX, cY, cZ, c0, aA, bk, c1 int32
	var bl, c2, c3, c4, bm, c5, c6, bn, bo, bp, c7, c8, bq, br, bs, c9 int32
	var gp, gq, gr, H, gs, k, gt, gu, da, gv, db, dc, gw, gx, X, dd int32
	var gy, gz, bt, gA, gB, gC, de, gD, gE, bu, gF, gG, bv, df, bw, bx int32
	var dg, gH, dh, aB, aC, di, by, bz, dj, gI, dk, aD, gJ, gK, I, bA int32
	var dl, bB, bC, dm, gL, dn, aE, aF, do, bD, bE, dp, gM, dq, aG, dr int32
	var gN, gO, bF, n, gP, gQ, gR, ds, gS, gT, gU, aH, gV, dt, gW, gX int32
	var gY, gZ, g0, g1, g2, du, g3, g4, dv, g5, g6, dw, g7, g8, g9, q int32
	var r, ha, hb, hc, dx, hd, he, hf, aI, hg, aJ, dy, hh, hi, hj, hk int32
	var hl, Y, hm, c, hn, ho, hp, u, hq, J, hr, d, hs, ht, dz, o int32
	var hu, hv, K, L, bG, bH, dA, dB, aK, hw, bI, aL, hx, dC, hy, N int32
	var Z, hz, dD, dE, bJ, bK, dF, aM, dG, dH, bL, dI, hA, aN, hB, dJ int32
	var hC, i, aa, dK, dL, aO, hD, hE, aP, hF, hG, dM, dN, ab, hH, hI int32
	var hJ, bM, hK, v, hL, hM, hN, hO, dO, hP, hQ, hR, aQ, hS, dP, aR int32
	var aS, aT, hT, aU, hU, dQ, dR, dS, dT, bN, dU, dV, dW, bO, dX, dY int32
	var dZ, d0, aV, bP, d1, bQ, d2, d3, d4, bR, d5, d6, bS, bT, bU, d7 int32
	var d8, bV, bW, bX, d9, hV, hW, hX, O, ea, eb, bY, ec, hY, bZ, ed int32
	var ee, ef, ac, eg, eh, hZ, ad, ei, ae, ej, h0, ek, el, aW, h1, em int32
	var p, en, h2, eo, aX, aY, h3, ep, eq, h4, h5, aZ, h6, h7, h8, er int32
	var h9, es, et, ia, ib, af, eu, ev, ew, ic, id, ex, z, a0, a1, ie int32
	var a2, ig, ey, ez, eA, eB, b0, eC, eD, eE, b1, eF, eG, eH, eI, a3 int32
	var b2, eJ, b3, eK, eL, eM, b4, eN, eO, b5, b6, b7, eP, eQ, b8, b9 int32
	var ca, eR, ih, ii, ij, P, eS, eT, cb, ik, ag, eU, eV, eW, eX, il int32
	var im, cc, in, eY, eZ, a4, io, ip, ah, iq, ir, is, ai, it, e0, cd int32
	var ce, cf, cg, ch, e1, iu, e2, aj, e3, e4, e5, e6, e7, iv, iw, s int32
	var t, ix, A, e8, iy, iz, ak int32
	var w, B int64
	_, _, _, _, _, _, _, _ = fM, gF, hD, hH, ic, il, io, iv
	ci = 0
	e9 = m.G0
	f = e9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ci
	if l0 == ci {
		ak = f
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fa == 0 {
		ak = f
		goto k
	}
	cj = 8892968
	if l2 == cj {
		goto U
	}
	if l2 == 0 {
		goto V
	}
	a5 = l2
	a6 = cj
W:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if ck != fb {
		goto X
	}
	cl = 1
	if ck != 0 {
		a5 = a5 + cl
		a6 = a6 + cl
		goto W
	}
	al = 1
w:
	if l3 == 2 {
		goto E
	}
	if al == 0 {
		goto E
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	Fn12326(m, l0, 1, 540, 2, Q, Q, Q, Q, 9328047, f+16)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
E:
	l = Fn12400(m, l2, f+28)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if l == 0 {
		goto Y
	}
Z:
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cm
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch ff - cm {
	case 0:
		co = 44
		goto F
	case 1:
		goto aa
	default:
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	cn = 1
	Fn12326(m, l0, cn, cn, 3, l, am, am, am, 9304648, f)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fi = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fi].(func(*base.Module, int32))(m, fh)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn12541(m, l6)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ak = f
k:
	m.G0 = ak + 32
	return
U:
	al = 1
	goto w
V:
	al = 0
	goto w
X:
	al = 0
	goto w
a:
	return
Y:
	Fn12324(m, l0)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto Z
F:
	e = l0 + 108
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(fl+co)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = 0
	fm = m.G0
	j = fm - 32
	m.G0 = j
	if g == cp {
		goto ab
	}
	if l == 0 {
		goto ac
	}
	if l1 == 0 {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if aq != 0 {
		goto ae
	}
	x = 0
af:
	if e == 0 {
		goto ag
	}
	if l5 == 0 {
		goto ah
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if fD&4 == 0 {
		goto ai
	}
	if aq != 0 {
		goto aj
	}
	C = 0
ak:
	switch l3 - 2 {
	case 0, 1, 3, 8:
		goto al
	case 2, 4:
		goto am
	case 5:
		goto an
	case 6, 7:
		goto ao
	default:
		h = 1
	}
b:
	T = h
l:
	if T != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1
	fM = Fn12533(m, e, g, 500, 2, l1, l, l5, 0, 9318558, j+16)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	F = cp
m:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bd == 0 {
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	if fO != g {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if cD == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	if U == 0 {
		goto h
	}
	V = 0
	fP = m.G0
	av = fP - 16
	m.G0 = av
	if U == V {
		W = V
		goto n
	}
	if l == 0 {
		W = V
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if fQ == 0 {
		W = V
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cE = 0
	fS = Fn12224(m, fR, l, R, l1, cE)
	a = m.M
	fT = Fn12225(m, U, l, R, l1, fS, av+12)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if fU == cE {
		W = V
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	W = fV
n:
	m.G0 = av + 16
	if W == 0 {
		goto h
	}
	if l6 == 0 {
		goto i
	}
	aw = l6
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	fW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fX = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fX].(func(*base.Module, int32))(m, fW)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fZ].(func(*base.Module, int32))(m, aw)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if cF != 0 {
		aw = cF
		goto aq
	}
	c = 0
f:
	m.G0 = j + 32
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if hn == 0 {
		goto ar
	}
as:
	if c == 0 {
		A = f
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ho == 0 {
		A = f
		goto o
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hp == 0 {
		A = f
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if hq == 0 {
		A = f
		goto o
	}
	J = 0
	hr = m.G0
	d = hr - 112
	m.G0 = d
	if u == J {
		s = J
		t = f
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if hs == 0 {
		goto at
	}
au:
	if c == 0 {
		goto av
	}
	dz = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o == 0 {
		aP = dz
		goto G
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u != 0 {
		goto aw
	}
	K = 0
ax:
	switch hu - 2 {
	case 0, 1, 3, 8:
		goto ay
	case 2, 4:
		goto az
	case 5:
		goto aA
	case 6, 7:
		goto aB
	default:
		i = 1
	}
c:
	aa = i
p:
	if aa != 0 {
		aP = dz
		goto G
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dL
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dK
	hD = Fn12533(m, e, c, 500, 2, dK, dL, aO, aO, 9322486, d+80)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aP = aO
G:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hF != 2 {
		ai = aP
		goto H
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if hG&-2 != 2 {
		goto aC
	}
	bM = aP
aD:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = Fn12400(m, hK, d+108)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if v == 0 {
		goto aE
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if dP == 0 {
		goto aF
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dP)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aT = 0
	hT = m.G0
	aU = hT - 16
	m.G0 = aU
	if aR == aT {
		O = aT
		goto q
	}
	if v == 0 {
		O = aT
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if hU == 0 {
		O = aT
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	dR = base.I32_rotl(dQ, int32(15))
	dS = dQ ^ 15104
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dT != 0 {
		goto aG
	}
	dZ = dR
	d0 = dS
aH:
	aV = d0 * 9
	bP = base.I32_rotl(dZ+aV, int32(7)) * 5
	if aS == 0 {
		bS = bP
		bT = aV
		goto I
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if d1 == 0 {
		bS = bP
		bT = aV
		goto I
	}
	bQ = aS + 1
	d2 = d1
	d3 = bP
	d4 = aV
aI:
	bR = (d4 + d2&255) * 9
	d5 = base.I32_rotl(bR+d3, int32(7)) * 5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if d6 != 0 {
		bQ = bQ + 1
		d2 = d6
		d3 = d5
		d4 = bR
		goto aI
	}
	bS = d5
	bT = bR
I:
	bU = 0
	d7 = bT * 9
	d8 = 5
	bV = base.I32_rotl(bS+d7, int32(7)) * d8
	bW = bV ^ d7 + base.I32_rotl(bV, int32(14))
	bX = bW ^ bV + base.I32_rotl(bW, int32(26))
	d9 = bX ^ bW + base.I32_rotl(bX, d8)
	hV = Fn12225(m, aR, v, aS, bU, d9^bX+base.I32_rotl(d9, int32(24)), aU+12)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if hW == bU {
		O = bU
		goto q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hV)+16))
	O = hX
q:
	m.G0 = aU + 16
	if O != 0 {
		goto aJ
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if ef == ee {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eh = 0
	hZ = m.G0
	ad = hZ - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 8827
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = d + 104
	if ac == eh {
		goto J
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ei == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	ej = ae + ei*20
	h0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if h0 == 0 {
		goto aK
	}
	ek = ae
aL:
	el = ek + 20
	if uint32(el) < uint32(ej) {
		goto aM
	}
	aW = ae
aN:
	h1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if h1 != 0 {
		ek = aW
		goto aL
	}
	em = aW
aO:
	p = em
	en = eh
aP:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h2 == 0 {
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if eo == 0 {
		goto g
	}
	aX = eo
y:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if eg != 0 {
		goto aQ
	}
aR:
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn12235(m, aX, ad+8, ep, eq, aY)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h5 == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aZ == 0 {
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if h6 != ep {
		aX = aZ
		goto y
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if h7 != eq {
		aX = aZ
		goto y
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if h8 != aY {
		aX = aZ
		goto y
	}
g:
	er = p + 20
	if uint32(ej) <= uint32(er) {
		goto aS
	}
	es = er
aT:
	et = en + 1
	ia = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(et) < uint32(ia) {
		p = es
		en = et
		goto aP
	}
J:
	m.G0 = ad + 16
	ib = *(*int32)(unsafe.Add(a, uint32(d)+104))
	af = ib
K:
	if af < 2 {
		goto x
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ev
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eu
	ew = 0
	ic = Fn12533(m, e, c, 514, 2, eu, ev, ew, af, 9313194, d+48)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ah = ew
r:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ir = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ir].(func(*base.Module, int32))(m, iq)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	ai = ah
H:
	it = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if it == 0 {
		goto aU
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e0 == 0 {
		goto aV
	}
	cd = e0
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ce == cf {
		goto aX
	}
	if ce == 0 {
		goto aY
	}
	if cf == 0 {
		goto aZ
	}
	cg = ce
	ch = cf
a0:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if e1 != iu {
		goto a1
	}
	e2 = 1
	if e1 != 0 {
		cg = cg + e2
		ch = ch + e2
		goto a0
	}
	aj = 1
s:
	if aj != 0 {
		goto a2
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if e3 != 0 {
		cd = e3
		goto aW
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	e7 = 0
	iv = Fn12533(m, e, c, 502, 2, e4, e5, e6, e7, 9305134, d)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	s = e7
	t = f
d:
	m.G0 = d + 112
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ix & s
	A = t
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if e8 == 0 {
		ak = A
		goto k
	}
	iy = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[iy].(func(*base.Module, int32))(m, e8)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ak = A
	goto k
aa:
	co = 48
	goto F
i:
	c = 0
	goto f
ab:
	if l6 == 0 {
		goto i
	}
	an = l6
a3:
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	fn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fo = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fo].(func(*base.Module, int32))(m, fn)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fq].(func(*base.Module, int32))(m, an)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if cq != 0 {
		an = cq
		goto a3
	}
	c = 0
	goto f
ac:
	if l6 == 0 {
		goto i
	}
	ao = l6
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(ao)))
	fs = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ft = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ft].(func(*base.Module, int32))(m, fs)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fv].(func(*base.Module, int32))(m, ao)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if cr != 0 {
		ao = cr
		goto a4
	}
	c = 0
	goto f
ad:
	if l6 == 0 {
		goto i
	}
	ap = l6
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	fx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fy = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fy].(func(*base.Module, int32))(m, fx)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fA].(func(*base.Module, int32))(m, ap)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if cs != 0 {
		ap = cs
		goto a5
	}
	c = 0
	goto f
ae:
	fC = *(*int32)(unsafe.Add(a, uint32(aq)+80))
	x = fC
	goto af
ag:
	F = l5
	goto m
ah:
	F = l5
	goto m
ai:
	F = l5
	goto m
aj:
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	C = fE & 4
	goto ak
a6:
	T = base.B2i32(cy == 0)
	goto l
an:
	au = 0
	if l5 == au {
		h = au
		goto b
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if fK == 0 {
		h = au
		goto b
	}
	cC = Fn12257(m, l5, -1, C|2)
	a = m.M
	if cC == 0 {
		h = au
		goto b
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	T = base.B2i32(fL == 0)
	goto l
ao:
	E = 0
	if l5 == E {
		h = E
		goto b
	}
	S = l5
a7:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cw = fI - 9
	if 23 < uint32(cw) {
		goto L
	}
	if int32(1)<<(uint(cw)%32)&8388627 == 0 {
		goto L
	}
	S = S + 1
	goto a7
al:
	as = 0
	if l5 == as {
		h = as
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if fG == 0 {
		h = as
		goto b
	}
	cv = Fn12257(m, l5, -1, C)
	a = m.M
	if cv == 0 {
		h = as
		goto b
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	T = base.B2i32(fH == 0)
	goto l
am:
	D = 0
	if l5 == D {
		h = D
		goto b
	}
	a7 = Fn12257(m, l5, -1, C)
	a = m.M
	if a7 == 0 {
		h = D
		goto b
	}
	if a7 == l5 {
		h = D
		goto b
	}
	a8 = a7
a8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ct != 32 {
		T = base.B2i32(ct == 0)
		goto l
	}
	cu = a8
a9:
	ar = cu + 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fF == 32 {
		cu = ar
		goto a9
	}
	a9 = Fn12257(m, ar, -1, C)
	a = m.M
	if a9 == 0 {
		h = D
		goto b
	}
	if a9 != ar {
		a8 = a9
		goto a8
	}
	h = D
	goto b
ba:
	cx = C | 2
	ba = Fn12257(m, S, -1, cx)
	a = m.M
	if ba == 0 {
		h = E
		goto b
	}
	if S == ba {
		h = E
		goto b
	}
	bb = ba
bb:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cy != 32 {
		goto a6
	}
	at = bb
	cz = 32
bc:
	cA = cz & 255
	if cA != 32 {
		goto bd
	}
	cB = at + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	at = cB
	cz = fJ
	goto bc
L:
	goto ba
bd:
	if cA == 0 {
		h = 1
		goto b
	}
	bc = Fn12257(m, at, -1, cx)
	a = m.M
	if bc == 0 {
		h = E
		goto b
	}
	if at != bc {
		bb = bc
		goto bb
	}
	h = E
	goto b
ap:
	F = l5
	goto m
h:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if cG == 0 {
		goto be
	}
	cI = cG
bf:
	f2 = *(*int32)(unsafe.Add(a, _consts[73]))
	b = m.T0[f2].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if b == 0 {
		goto bg
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4
	if x != 0 {
		goto bh
	}
	f9 = Fn12622(m, l)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f9
	gb = Fn12622(m, l1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bf = gb
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gd == 0 {
		q = b
		r = l6
		goto e
	}
	if bf == 0 {
		q = b
		r = l6
		goto e
	}
	if R != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	if F == 0 {
		goto M
	}
	cJ = Fn12622(m, F)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	if cJ != 0 {
		goto M
	}
	q = b
	r = 0
e:
	if e != 0 {
		goto bl
	}
	aI = 0
	Fn12202(m, aI, aI, aI, 23, aI)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
N:
	if r == 0 {
		Y = q
		goto t
	}
	aJ = r
bm:
	dy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hi = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[hi].(func(*base.Module, int32))(m, hh)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[hk].(func(*base.Module, int32))(m, aJ)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if dy != 0 {
		aJ = dy
		goto bm
	}
	Y = q
t:
	Fn12543(m, Y)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto i
be:
	cH = 0
	be = Fn12219(m, cH, x)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = be
	if be == 0 {
		q = cH
		r = l6
		goto e
	}
	cI = be
	goto bf
bg:
	q = 0
	r = l6
	goto e
bh:
	f5 = Fn12158(m, x, l, -1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f5
	f7 = Fn12158(m, x, l1, -1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	bf = f7
	goto bi
bj:
	if x != 0 {
		goto bn
	}
	gg = Fn12622(m, R)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bg = gg
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	if bg == 0 {
		q = b
		r = l6
		goto e
	}
	goto bk
bn:
	ge = Fn12158(m, x, R, -1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bg = ge
	goto bo
M:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if cL == cK {
		goto bp
	}
	G = cL
bq:
	cP = 0
	y = Fn12400(m, l1, j+28)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if y == 0 {
		n = cP
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ay = 0
	gm = m.G0
	az = gm - 16
	m.G0 = az
	if G == ay {
		H = ay
		goto u
	}
	if y == 0 {
		H = ay
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if gn == 0 {
		H = ay
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cR = base.I32_rotl(cQ, int32(15))
	cS = cQ ^ 15104
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cT != 0 {
		goto br
	}
	cZ = cR
	c0 = cS
bs:
	aA = c0 * 9
	bk = base.I32_rotl(cZ+aA, int32(7)) * 5
	if ax == 0 {
		bn = bk
		bo = aA
		goto O
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c1 == 0 {
		bn = bk
		bo = aA
		goto O
	}
	bl = ax + 1
	c2 = c1
	c3 = bk
	c4 = aA
bt:
	bm = (c4 + c2&255) * 9
	c5 = base.I32_rotl(bm+c3, int32(7)) * 5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if c6 != 0 {
		bl = bl + 1
		c2 = c6
		c3 = c5
		c4 = bm
		goto bt
	}
	bn = c5
	bo = bm
O:
	bp = 0
	c7 = bo * 9
	c8 = 5
	bq = base.I32_rotl(bn+c7, int32(7)) * c8
	br = bq ^ c7 + base.I32_rotl(bq, int32(14))
	bs = br ^ bq + base.I32_rotl(br, int32(26))
	c9 = bs ^ br + base.I32_rotl(bs, c8)
	gp = Fn12225(m, G, y, ax, bp, c9^bs+base.I32_rotl(c9, int32(24)), az+12)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if gq == bp {
		H = bp
		goto u
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gp)+16))
	H = gr
u:
	m.G0 = az + 16
	if H == 0 {
		goto bu
	}
	X = H
bv:
	dd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if dd != 0 {
		goto bw
	}
bx:
	bt = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	de = Fn12223(m, cI, gA, gB, gC, b, bt, bt)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if de <= 0 {
		goto by
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = 8527451
	if bv == df {
		goto bz
	}
	if bv == 0 {
		goto bA
	}
	bw = bv
	bx = df
bB:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dg != gH {
		goto bC
	}
	dh = 1
	if dg != 0 {
		bw = bw + dh
		bx = bx + dh
		goto bB
	}
	aB = 1
z:
	if aB == 0 {
		goto bD
	}
bE:
	gJ = *(*int32)(unsafe.Add(a, uint32(X)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gJ
bF:
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = b
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	bF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bF == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	c = b
	goto f
j:
	if e != 0 {
		goto bI
	}
	aH = 0
	Fn12202(m, aH, aH, aH, 23, aH)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
P:
	dt = 0
	gW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gX = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[gX].(func(*base.Module, int32))(m, gW)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if n == 0 {
		q = b
		r = dt
		goto e
	}
	Fn12449(m, n)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	Fn12535(m, g0, g1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if du != 0 {
		goto bJ
	}
bK:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if dv != 0 {
		goto bL
	}
bM:
	dw = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if dw != 0 {
		goto bN
	}
bO:
	g8 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[g8].(func(*base.Module, int32))(m, n)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	q = b
	r = dt
	goto e
bp:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cN != 0 {
		goto bP
	}
	cO = 0
bQ:
	bh = Fn12219(m, cM, cO)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bh
	if bh == 0 {
		n = cM
		goto j
	}
	G = bh
	goto bq
bP:
	gj = *(*int32)(unsafe.Add(a, uint32(cN)+80))
	cO = gj
	goto bQ
br:
	bi = y + 1
	cU = cT
	cV = cR
	cW = cS
bR:
	bj = (cW + cU&255) * 9
	cX = base.I32_rotl(bj+cV, int32(7)) * 5
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cY != 0 {
		bi = bi + 1
		cU = cY
		cV = cX
		cW = bj
		goto bR
	}
	cZ = cX
	c0 = bj
	goto bs
bu:
	gs = *(*int32)(unsafe.Add(a, _consts[73]))
	k = m.T0[gs].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if k == 0 {
		n = cP
		goto j
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = B
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 15
	gu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = gu
	da = Fn12622(m, y)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = da
	if da == 0 {
		goto bS
	}
	db = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = db
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dc
	gw = Fn12226(m, G, y, db, k)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw <= 0 {
		n = k
		goto j
	}
	X = k
	goto bv
bS:
	n = k
	goto j
bw:
	gy = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[gy].(func(*base.Module, int32))(m, dd)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto bx
by:
	if de < 0 {
		q = b
		r = bt
		goto e
	}
	if e == 0 {
		Y = b
		goto t
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if gE&4 == 0 {
		Y = b
		goto t
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	gF = Fn12533(m, e, g, 501, 1, l, l1, bu, bu, 9323816, j)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	Y = b
	goto t
Q:
	gK = *(*int32)(unsafe.Add(a, uint32(X)+44))
	I = gK
bT:
	if I == 0 {
		goto bU
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dl = 8527451
	if bA == dl {
		goto bV
	}
	if bA == 0 {
		goto bW
	}
	bB = bA
	bC = dl
bX:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dm != gL {
		goto bY
	}
	dn = 1
	if dm != 0 {
		bB = bB + dn
		bC = bC + dn
		goto bX
	}
	aE = 1
A:
	if aE == 0 {
		goto bZ
	}
b0:
	dr = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if dr != 0 {
		I = dr
		goto bT
	}
R:
	gN = *(*int32)(unsafe.Add(a, uint32(I)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = b
	goto bG
bz:
	aB = 1
	goto z
bA:
	aB = 0
	goto z
bC:
	aB = 0
	goto z
bD:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto Q
	}
	di = 8527451
	if aC == di {
		goto b1
	}
	if aC == 0 {
		goto b2
	}
	by = aC
	bz = di
b3:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dj != gI {
		goto b4
	}
	dk = 1
	if dj != 0 {
		by = by + dk
		bz = bz + dk
		goto b3
	}
	aD = 1
B:
	if aD == 0 {
		goto Q
	}
	goto bE
b1:
	aD = 1
	goto B
b2:
	aD = 0
	goto B
b4:
	aD = 0
	goto B
bU:
	gO = *(*int32)(unsafe.Add(a, uint32(X)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gO
	goto bF
bV:
	aE = 1
	goto A
bW:
	aE = 0
	goto A
bY:
	aE = 0
	goto A
bZ:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto R
	}
	do = 8527451
	if aF == do {
		goto b5
	}
	if aF == 0 {
		goto b6
	}
	bD = aF
	bE = do
b7:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dp != gM {
		goto b8
	}
	dq = 1
	if dp != 0 {
		bD = bD + dq
		bE = bE + dq
		goto b7
	}
	aG = 1
C:
	if aG == 0 {
		goto R
	}
	goto b0
b5:
	aG = 1
	goto C
b6:
	aG = 0
	goto C
b8:
	aG = 0
	goto C
bH:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	c = b
	goto f
bI:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if gP&2 != 0 {
		goto b9
	}
	ds = 0
	gS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12202(m, ds, gS, gT, 23, ds)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto P
b9:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12324(m, gQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto P
bJ:
	g3 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[g3].(func(*base.Module, int32))(m, du)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bK
bL:
	g5 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[g5].(func(*base.Module, int32))(m, dv)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto bM
bN:
	Fn12801(m, dw)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto bO
bl:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ha&2 != 0 {
		goto ca
	}
	dx = 0
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	he = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12202(m, dx, hd, he, 23, dx)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto N
ca:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12324(m, hb)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto N
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto as
at:
	ht = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if ht == 0 {
		s = J
		t = f
		goto d
	}
	goto au
av:
	s = 1
	t = f
	goto d
aw:
	hv = *(*int32)(unsafe.Add(a, uint32(u)+92))
	K = hv & 4
	goto ax
cb:
	aa = base.B2i32(dF == 0)
	goto p
aA:
	aN = 0
	if o == aN {
		i = aN
		goto c
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hB == 0 {
		i = aN
		goto c
	}
	dJ = Fn12257(m, o, -1, K|2)
	a = m.M
	if dJ == 0 {
		i = aN
		goto c
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	aa = base.B2i32(hC == 0)
	goto p
aB:
	N = 0
	if o == N {
		i = N
		goto c
	}
	Z = o
cc:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	dD = hz - 9
	if 23 < uint32(dD) {
		goto S
	}
	if int32(1)<<(uint(dD)%32)&8388627 == 0 {
		goto S
	}
	Z = Z + 1
	goto cc
ay:
	aL = 0
	if o == aL {
		i = aL
		goto c
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hx == 0 {
		i = aL
		goto c
	}
	dC = Fn12257(m, o, -1, K)
	a = m.M
	if dC == 0 {
		i = aL
		goto c
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	aa = base.B2i32(hy == 0)
	goto p
az:
	L = 0
	if o == L {
		i = L
		goto c
	}
	bG = Fn12257(m, o, -1, K)
	a = m.M
	if bG == 0 {
		i = L
		goto c
	}
	if bG == o {
		i = L
		goto c
	}
	bH = bG
cd:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dA != 32 {
		aa = base.B2i32(dA == 0)
		goto p
	}
	dB = bH
ce:
	aK = dB + 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if hw == 32 {
		dB = aK
		goto ce
	}
	bI = Fn12257(m, aK, -1, K)
	a = m.M
	if bI == 0 {
		i = L
		goto c
	}
	if bI != aK {
		bH = bI
		goto cd
	}
	i = L
	goto c
cf:
	dE = K | 2
	bJ = Fn12257(m, Z, -1, dE)
	a = m.M
	if bJ == 0 {
		i = N
		goto c
	}
	if Z == bJ {
		i = N
		goto c
	}
	bK = bJ
cg:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dF != 32 {
		goto cb
	}
	aM = bK
	dG = 32
ch:
	dH = dG & 255
	if dH != 32 {
		goto ci
	}
	dI = aM + 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	aM = dI
	dG = hA
	goto ch
S:
	goto cf
ci:
	if dH == 0 {
		i = 1
		goto c
	}
	bL = Fn12257(m, aM, -1, dE)
	a = m.M
	if bL == 0 {
		i = N
		goto c
	}
	if aM != bL {
		bK = bL
		goto cg
	}
	i = N
	goto c
aC:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dM
	hH = Fn12533(m, e, c, 512, 2, dM, dN, ab, ab, 9328085, d - -64)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hJ != 2 {
		ai = ab
		goto H
	}
	bM = ab
	goto aD
aE:
	if e != 0 {
		goto cj
	}
	aQ = 0
	Fn12202(m, aQ, aQ, aQ, 23, aQ)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	s = J
	t = f
	goto d
cj:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if hM&2 != 0 {
		goto ck
	}
	dO = 0
	hP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12202(m, dO, hP, hQ, 23, dO)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	s = J
	t = f
	goto d
ck:
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12324(m, hN)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	s = J
	t = f
	goto d
x:
	ex = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if ex == 0 {
		ah = bM
		goto r
	}
	z = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(ex)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ie = m.G0
	a2 = ie - 16
	m.G0 = a2
	if a0 == z {
		P = z
		goto v
	}
	if v == 0 {
		P = z
		goto v
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ig == 0 {
		P = z
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	ez = base.I32_rotl(ey, int32(15))
	eA = ey ^ 15104
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eB != 0 {
		goto cl
	}
	eH = ez
	eI = eA
cm:
	a3 = eI * 9
	b2 = base.I32_rotl(eH+a3, int32(7)) * 5
	if a1 == 0 {
		b5 = b2
		b6 = a3
		goto T
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eJ == 0 {
		b5 = b2
		b6 = a3
		goto T
	}
	b3 = a1 + 1
	eK = eJ
	eL = b2
	eM = a3
cn:
	b4 = (eM + eK&255) * 9
	eN = base.I32_rotl(b4+eL, int32(7)) * 5
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if eO != 0 {
		b3 = b3 + 1
		eK = eO
		eL = eN
		eM = b4
		goto cn
	}
	b5 = eN
	b6 = b4
T:
	b7 = 0
	eP = b6 * 9
	eQ = 5
	b8 = base.I32_rotl(b5+eP, int32(7)) * eQ
	b9 = b8 ^ eP + base.I32_rotl(b8, int32(14))
	ca = b9 ^ b8 + base.I32_rotl(b9, int32(26))
	eR = ca ^ b9 + base.I32_rotl(ca, eQ)
	ih = Fn12225(m, a0, v, a1, b7, eR^ca+base.I32_rotl(eR, int32(24)), a2+12)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if ii == b7 {
		P = b7
		goto v
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	P = ij
v:
	m.G0 = a2 + 16
	if P == 0 {
		cc = z
		goto D
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if eS == 0 {
		cc = z
		goto D
	}
	eT = z
	cb = eS
co:
	ik = *(*int32)(unsafe.Add(a, uint32(cb)+40))
	ag = eT + base.B2i32(ik == 2)
	eU = *(*int32)(unsafe.Add(a, uint32(cb)+36))
	if eU != 0 {
		eT = ag
		cb = eU
		goto co
	}
	if uint32(ag) < 2 {
		cc = ag
		goto D
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = eV
	eX = 0
	il = Fn12533(m, e, c, 514, 2, eV, eW, eX, ag, 9313047, d+32)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	ah = eX
	goto r
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	goto x
aG:
	bN = v + 1
	dU = dT
	dV = dR
	dW = dS
cp:
	bO = (dW + dU&255) * 9
	dX = base.I32_rotl(bO+dV, int32(7)) * 5
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dY != 0 {
		bN = bN + 1
		dU = dY
		dV = dX
		dW = bO
		goto cp
	}
	dZ = dX
	d0 = bO
	goto aH
aJ:
	ea = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if ea == 0 {
		goto cq
	}
	bY = ea
	ec = 0
cr:
	hY = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	bZ = ec + base.B2i32(hY == 2)
	ed = *(*int32)(unsafe.Add(a, uint32(bY)+36))
	if ed != 0 {
		bY = ed
		ec = bZ
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bZ
	af = bZ
	goto K
cq:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = eb
	af = eb
	goto K
aK:
	em = ae
	goto aO
aM:
	aW = el
	goto aN
aQ:
	if aY == 0 {
		goto g
	}
	h3 = Fn27948(m, eg, aY)
	a = m.M
	if h3 != 0 {
		goto g
	}
	goto aR
aS:
	h9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	es = h9
	goto aT
D:
	in = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if in+cc < 2 {
		ah = bM
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eZ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eY
	io = Fn12533(m, e, c, 514, 2, eY, eZ, a4, a4, 9313115, d+16)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	ah = a4
	goto r
cl:
	b0 = v + 1
	eC = eB
	eD = ez
	eE = eA
cs:
	b1 = (eE + eC&255) * 9
	eF = base.I32_rotl(b1+eD, int32(7)) * 5
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if eG != 0 {
		b0 = b0 + 1
		eC = eG
		eD = eF
		eE = b1
		goto cs
	}
	eH = eF
	eI = b1
	goto cm
aU:
	s = ai
	t = f
	goto d
aV:
	s = ai
	t = f
	goto d
aX:
	aj = 1
	goto s
aY:
	aj = 0
	goto s
aZ:
	aj = 0
	goto s
a1:
	aj = 0
	goto s
a2:
	s = ai
	t = f
	goto d
}
func Fn14823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, ad, fp, lv, lw, lx, fq, ly, lz, fr, fs, lA, lB, ft, lC, lD int32
	var lE, lF, bC, lG, d, o, lH, q, lI, x, lJ, Q, lK, s, lL, lM int32
	var lN, lO, fu, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6 int32
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, fv, fw, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, fx, mv, fy, mw, mx, my int32
	var mz, mA, mB, mC, mD, mE, mF, f, mG, mH, mI, fz, bD, mJ, mK, mL int32
	var fA, fB, mM, mN, mO, fC, fD, mP, ae, fE, mQ, mR, mS, fF, mT, mU int32
	var mV, mW, mX, fG, mY, mZ, fH, m0, m1, m2, m3, bE, fI, m4, af, fJ int32
	var m5, m6, m7, m8, bF, m9, na, nb, nc, B, nd, D, ne, A, nf, j int32
	var ng, r, nh, k, ni, fK, nj, e, nk, nl, fL, R, bG, fM, nm, nn int32
	var no, bH, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC int32
	var nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, ag, nP, nQ, bI int32
	var bJ, bK, nR, fN, nS, bL, ar, fO, fP, fQ, bM, fR, fS, bN, bO, fT int32
	var fU, bP, bQ, fV, bR, bS, fW, bT, bU, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, nT, bV, f5, f6, bW, f7, bX, bY, f8, bZ, b0, f9, b1, b2, ga int32
	var gb, b3, gc, nU, nV, b4, nW, t, gd, ge, as, at, nX, nY, X, Y int32
	var H, b5, gf, b6, gg, ah, ai, gh, gi, b7, gj, gk, b8, gl, gm, gn int32
	var gp, gq, au, nZ, gr, b9, gs, ca, gt, cb, gu, gv, gw, gx, gy, av int32
	var gz, n0, aw, gA, gB, cc, cd, ax, gC, gD, n1, ay, gE, gF, n2, az int32
	var gG, gH, gI, gJ, aj, gK, n3, aA, gL, ce, cf, aB, gM, gN, n4, aC int32
	var gO, gP, n5, aD, gQ, gR, gS, S, gT, n6, n7, n8, n9, oa, gU, ob int32
	var oc, od, cg, oe, gV, gW, gX, of, og, oh, oi, gY, oj, ok, ol, om int32
	var ch, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB int32
	var oC, oD, Z, gZ, oE, oF, oG, oH, ci, cj, ck, oI, oJ, g0, g1, oK int32
	var oL, oM, oN, cl, cm, oO, oP, g2, oQ, oR, oS, oT, cn, g3, oU, oV int32
	var aE, oW, oX, g4, oY, oZ, g5, o0, o1, o2, o3, o4, o5, g6, o6, o7 int32
	var g7, g8, co, aF, o8, ak, g9, ha, hb, o9, pa, cp, cq, hc, hd, he int32
	var hf, hg, aG, aH, N, O, pb, pc, hh, pd, g, h, pe, hi, aI, hj int32
	var pf, hk, cr, pg, aJ, hl, aK, cs, ct, hm, hn, ph, pi, cu, cv, cw int32
	var ho, pj, pk, cx, pl, pm, hp, hq, aL, y, C, E, aa, pn, po, pp int32
	var pq, pr, ps, hr, pt, pu, pv, pw, px, hs, py, pz, pA, pB, pC, pD int32
	var ht, hu, pE, hv, pF, pG, pH, pI, hw, pJ, pK, pL, hx, pM, pN, pO int32
	var pP, pQ, pR, hy, pS, pT, hz, pU, pV, pW, i, l, n, hA, pX, hB int32
	var cy, pY, aM, hC, aN, cz, cA, hD, hE, pZ, p0, cB, cC, cD, hF, p1 int32
	var p2, cE, p3, p4, hG, hH, p5, hI, cF, p6, b, hJ, p7, P, p8, T int32
	var p9, K, qa, L, qb, p, qc, qd, qe, cG, cH, qf, hK, qg, F, qh int32
	var qi, qj, qk, ql, qm, qn, cI, qo, qp, qq, hL, qr, qs, qt, U, qu int32
	var qv, qw, cJ, cK, cL, qx, hM, qy, cM, aO, hN, hO, hP, cN, hQ, hR int32
	var cO, cP, hS, hT, cQ, cR, hU, cS, cT, hV, cU, cV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, qz, cW, h4, h5, cX, h6, cY, cZ, h7, c0, c1, h8 int32
	var c2, c3, h9, ia, aP, ib, qA, qB, al, c4, ic, qC, qD, qE, c5, qF int32
	var qG, qH, qI, am, id, qJ, ie, c6, qK, aQ, ig, aR, c7, c8, ih, ii int32
	var qL, qM, c9, da, db, ij, qN, qO, dc, qP, qQ, ik, il, dd, de, im int32
	var qR, in, df, qS, aS, io, aT, dg, dh, ip, iq, qT, qU, di, dj, dk int32
	var ir, qV, qW, dl, qX, qY, is, it, iu, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, iv, rg, I, rh, u, ri int32
	var z, rj, rk, rl, rm, iw, ix, rn, iy, dm, ro, aU, iz, aV, dn, do int32
	var iA, iB, rp, rq, dp, dq, dr, iC, rr, rs, ds, rt, ru, iD, iE, rv int32
	var rw, rx, ry, iF, rz, rA, iG, rB, iH, dt, rC, aW, iI, aX, du, dv int32
	var iJ, iK, rD, rE, dw, dx, dy, iL, rF, rG, dz, rH, rI, iM, iN, rJ int32
	var rK, iO, rL, iP, dA, rM, aY, iQ, aZ, dB, dC, iR, iS, rN, rO, dD int32
	var dE, dF, iT, rP, rQ, dG, rR, rS, iU, iV, rT, rU, iW, iX, rV, rW int32
	var iY, rX, iZ, dH, rY, a0, i0, a1, dI, dJ, i1, i2, rZ, r0, dK, dL int32
	var dM, i3, r1, r2, dN, r3, r4, i4, i5, an, r5, dO, r6, dP, r7, dQ int32
	var r8, i6, r9, sa, i7, sb, i8, dR, sc, a2, i9, a3, dS, dT, ja, jb int32
	var sd, se, dU, dV, dW, jc, sf, sg, dX, sh, si, jd, je, sj, sk, jf int32
	var sl, jg, dY, sm, a4, jh, a5, dZ, d0, ji, jj, sn, so, d1, d2, d3 int32
	var jk, sp, sq, d4, sr, ss, jl, jm, jn, st, su, jo, sv, jp, d5, sw int32
	var a6, jq, a7, d6, d7, jr, js, sx, sy, d8, d9, ea, jt, sz, sA, eb int32
	var sB, sC, ju, jv, sD, jw, sE, sF, jx, sG, jy, ec, sH, a8, jz, a9 int32
	var ed, ee, jA, jB, sI, sJ, ef, eg, eh, jC, sK, sL, ei, sM, sN, jD int32
	var jE, sO, sP, jF, sQ, jG, ej, sR, ba, jH, bb, ek, el, jI, jJ, sS int32
	var sT, em, en, eo, jK, sU, sV, ep, sW, sX, jL, jM, sY, sZ, jN, s0 int32
	var jO, eq, s1, bc, jP, bd, er, es, jQ, jR, s2, s3, et, eu, ev, jS int32
	var s4, s5, ew, s6, s7, jT, jU, s8, s9, jV, ta, jW, ex, tb, be, jX int32
	var bf, ey, ez, jY, jZ, tc, td, eA, eB, eC, j0, te, tf, eD, tg, th int32
	var j1, j2, ti, tj, j3, tk, j4, tl, j5, eE, tm, bg, j6, bh, eF, eG int32
	var j7, j8, tn, to, eH, eI, eJ, j9, tp, tq, eK, tr, ts, ka, kb, tt int32
	var tu, tv, tw, kc, tx, kd, ty, ke, eL, tz, bi, kf, bj, eM, eN, kg int32
	var kh, tA, tB, eO, eP, eQ, ki, tC, tD, eR, tE, tF, kj, kk, tG, tH int32
	var tI, tJ, eS, tK, v, kl, km, bk, bl, tL, tM, ab, ac, J, eT, kn int32
	var eU, ko, ao, ap, kp, kq, eV, kr, ks, eW, kt, ku, kv, kw, kx, bm int32
	var tN, ky, eX, kz, eY, kA, eZ, kB, kC, kD, kE, kF, bn, kG, tO, bo int32
	var kH, kI, e0, e1, bp, kJ, kK, tP, bq, kL, kM, tQ, br, kN, kO, kP int32
	var kQ, aq, kR, tR, bs, kS, e2, e3, bt, kT, kU, tS, bu, kV, kW, tT int32
	var bv, kX, kY, kZ, V, k0, tU, tV, k1, tW, k2, tX, k3, e4, tY, bw int32
	var k4, bx, e5, e6, k5, k6, tZ, t0, e7, e8, e9, k7, t1, t2, fa, t3 int32
	var t4, k8, k9, t5, t6, W, la, t7, lb, fb, t8, by, lc, bz, fc, fd int32
	var ld, le, t9, ua, fe, ff, fg, lf, ub, uc, fh, ud, ue, lg, lh, w int32
	var uf, ug, uh, ui, uj, uk, li, ul, um, un, uo, up, lj, uq, ur, us int32
	var ut, uu, uv, lk, uw, ux, uy, uz, ll, uA, uB, uC, uD, G, lm, uE int32
	var ln, fi, uF, bA, lo, bB, fj, fk, lp, lq, uG, uH, fl, fm, fn, lr int32
	var uI, uJ, fo, uK, uL, ls, lt, uM, lu, uN, uO int32
	_, _, _, _, _, _, _, _ = mE, pp, pu, pz, rd, uh, um, ur
	c = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if fp != 0 {
		goto s
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if lv&1 != 0 {
		goto s
	}
	Fn14959(m)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	Fn14960(m, 8976546, 29, 8543171)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	fq = 0
	Fn14961(m, 16, 786689, fq, fq)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	return 0
s:
	lz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if lz == ad {
		goto aZ
	}
a0:
	Fn14959(m)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	Fn14960(m, 8976546, 33, 8543171)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	ft = 0
	Fn14961(m, 16, 101, ft, ft)
	a = m.M
	lC = m.ExcPending
	if lC == 0 {
		return 0
	}
a:
	return 0
o:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if lD&1 != 0 {
		goto a1
	}
	uN = m.T0[fp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	return uN
aZ:
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fr == 0 {
		goto o
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fs == 0 {
		goto o
	}
	if fs == fr {
		goto o
	}
	goto a0
a1:
	lE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if lE == 406 {
		goto a2
	}
	if l4 != 0 {
		b = l4
		hJ = c
		goto t
	}
	cF = Fn14313(m)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if cF != 0 {
		b = cF
		hJ = cF
		goto t
	}
	lu = 0
a3:
	return lu
a2:
	if l4 != 0 {
		d = l4
		o = c
		goto u
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bC = Fn14312(m, lF)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if bC != 0 {
		d = bC
		o = bC
		goto u
	}
	hI = 0
a4:
	return hI
u:
	Fn14317(m, d)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	q = Fn14319(m, d)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	x = Fn14319(m, d)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	Q = Fn14319(m, d)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	s = Fn14319(m, d)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if s == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	lN = Fn14384(m, Q, l2, lM, d)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if lN == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	lP = *(*int32)(unsafe.Add(a, uint32(fu)+148))
	if lP == 0 {
		goto a5
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	lY = Fn14392(m, x, l2, lX, d)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if lY == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l6 = Fn14391(m, q, x, l2, l5, d)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	if l6 == 0 {
		i = d
		l = o
		n = c
		goto c
	}
a6:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l8 != 0 {
		goto a7
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+148))
	if fw != 0 {
		goto a8
	}
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	mp = *(*int32)(unsafe.Add(a, uint32(fv)+128))
	mq = m.T0[mp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, x, mo, Q, d)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq == 0 {
		i = d
		l = o
		n = c
		goto c
	}
a9:
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mt = Fn14387(m, q, q, x, ms)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if mt == 0 {
		i = d
		l = o
		n = c
		goto c
	}
ba:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	mv = *(*int32)(unsafe.Add(a, uint32(l0)))
	fy = *(*int32)(unsafe.Add(a, uint32(mv)+148))
	if fy != 0 {
		goto bb
	}
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mC = Fn14387(m, q, q, fx, mB)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if mC == 0 {
		i = d
		l = o
		n = c
		goto c
	}
bc:
	mE = Fn14963(m)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mG <= 0 {
		goto bd
	}
	mH = *(*int32)(unsafe.Add(a, uint32(f)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	fz = mI & 1
be:
	if fz != 0 {
		goto bf
	}
bg:
	fB = 1
	mM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mM == fB {
		goto bh
	}
bi:
	fC = 0
bj:
	if fC != 0 {
		goto bk
	}
	Fn14959(m)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	Fn14960(m, 8975130, 43, 8446239)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	fG = 0
	Fn14961(m, 3, 112, fG, fG)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	y = d
	C = o
	E = c
	aa = 0
j:
	if aa == 0 {
		goto bl
	}
	pz = Fn14966(m)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pB <= 0 {
		goto bm
	}
	pC = *(*int32)(unsafe.Add(a, uint32(s)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	ht = pD & 1
bn:
	hu = base.B2i32(l3 != 0)
	if ht != hu {
		goto bo
	}
bp:
	pP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pP <= 0 {
		goto bq
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(s)))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	hy = pR & 1
br:
	if hy != hu {
		goto bs
	}
	pV = Fn14805(m, l0, l1, Q, s, y)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	i = y
	l = C
	n = base.B2i32(pV != 0)
c:
	if i != 0 {
		goto bt
	}
v:
	Fn14316(m, l)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	hI = n
	goto a4
a5:
	lQ = *(*int32)(unsafe.Add(a, uint32(fu)+132))
	lR = m.T0[lQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, l2, d)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l0)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+128))
	lV = m.T0[lU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, x, l2, d)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 0 {
		goto a6
	}
	i = d
	l = o
	n = c
	goto c
a7:
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ma = Fn14393(m, x, Q, l9)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	md = Fn14387(m, x, x, Q, mc)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if md == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mg = Fn14390(m, q, q, x, mf)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if mg != 0 {
		goto ba
	}
	i = d
	l = o
	n = c
	goto c
a8:
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	mj = m.T0[fw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, mi, d)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mm = Fn14391(m, x, x, Q, ml, d)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	if mm != 0 {
		goto a9
	}
	i = d
	l = o
	n = c
	goto c
bb:
	mw = m.T0[fy].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, fx, d)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if mw == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	my = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mz = Fn14387(m, q, q, x, my)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	if mz != 0 {
		goto bc
	}
	i = d
	l = o
	n = c
	goto c
k:
	y = d
	C = o
	E = c
	aa = aL
	goto j
l:
	if d != 0 {
		goto bu
	}
w:
	aL = aI
	goto k
b:
	if s != g {
		goto bv
	}
bw:
	hi = 0
	if h != 0 {
		aL = hi
		goto k
	}
	aI = hi
	goto l
x:
	g = c
	h = 1
	goto b
bx:
	mZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(mZ == 0) == 0 {
		goto by
	}
bz:
	if s == 0 {
		goto bA
	}
	af = s
bB:
	fJ = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if m5 != 1 {
		bF = fJ
		goto y
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(q)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	if m7 != 1 {
		bF = fJ
		goto y
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bF = base.B2i32(m8 == 0)
y:
	m9 = Fn14348(m, af, bF)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	if m9 != 0 {
		y = d
		C = o
		E = c
		aa = af
		goto j
	}
	if s == af {
		aL = c
		goto k
	}
	Fn14339(m, af)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	y = d
	C = o
	E = c
	aa = 0
	goto j
bd:
	fz = 0
	goto be
bf:
	bD = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mJ == bD {
		goto bC
	}
bD:
	fA = 0
bE:
	if fA == 0 {
		goto bx
	}
	goto bg
bC:
	mK = *(*int32)(unsafe.Add(a, uint32(f)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	if mL == bD {
		fA = bD
		goto bE
	}
	goto bD
bh:
	mN = *(*int32)(unsafe.Add(a, uint32(f)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	if mO == 2 {
		fC = fB
		goto bj
	}
	goto bi
bk:
	if s == 0 {
		goto bF
	}
	ae = s
bG:
	fE = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if mQ <= 0 {
		fF = fE
		goto bH
	}
	mR = *(*int32)(unsafe.Add(a, uint32(q)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR+0)))
	fF = int32(uint32(mS)>>(uint(fE)%32)) & 1
bH:
	mT = Fn14348(m, ae, fF)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT != 0 {
		y = d
		C = o
		E = c
		aa = ae
		goto j
	}
	if s == ae {
		aL = c
		goto k
	}
	Fn14339(m, ae)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	y = d
	C = o
	E = c
	aa = 0
	goto j
bF:
	fD = Fn14340(m)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if fD == 0 {
		goto x
	}
	ae = fD
	goto bG
bI:
	Fn14317(m, d)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	B = Fn14319(m, d)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	D = Fn14319(m, d)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	A = Fn14319(m, d)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	j = Fn14319(m, d)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	r = Fn14319(m, d)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	k = Fn14319(m, d)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if k == 0 {
		aI = c
		goto l
	}
	if s != 0 {
		e = s
		goto z
	}
	fK = Fn14340(m)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if fK != 0 {
		e = fK
		goto z
	}
	g = 0
	h = c
	goto b
by:
	fH = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if m0 != 1 {
		bE = fH
		goto A
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(q)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	if m2 != 1 {
		bE = fH
		goto A
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bE = base.B2i32(m3 == 0)
A:
	if bE == 0 {
		goto bI
	}
	goto bz
bA:
	fI = Fn14340(m)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if fI == 0 {
		goto x
	}
	af = fI
	goto bB
z:
	nk = Fn14384(m, B, q, f, d)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if nk == 0 {
		g = e
		h = c
		goto b
	}
	fL = 0
bJ:
	R = fL + 1
	bG = 0
	if R < bG {
		bH = bG
		goto B
	}
	fM = int32(uint32(R) >> 5)
	nm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if nm <= fM {
		bH = bG
		goto B
	}
	nn = *(*int32)(unsafe.Add(a, uint32(f)))
	no = *(*int32)(unsafe.Add(a, uint32(nn+fM<<2)))
	bH = int32(uint32(no)>>(uint(R)%32)) & 1
B:
	if bH == 0 {
		fL = R
		goto bJ
	}
	switch R - 1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	nN = Fn14344(m, A, f)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if nN == 0 {
		g = e
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	ag = 2
bM:
	if uint32(ag) <= 21 {
		goto bN
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bK = bJ - 1
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if nR&4 != 0 {
		goto bO
	}
	if bJ == 0 {
		goto bP
	}
	nT = *(*int32)(unsafe.Add(a, uint32(f)))
	bV = *(*int32)(unsafe.Add(a, uint32(nT+bK<<2)))
	f5 = 0
	f6 = 16
	bW = int32(uint32(bV) >> (uint(f6) % 32))
	if bW != 0 {
		goto bQ
	}
	f7 = f5
bR:
	if bW != 0 {
		goto bS
	}
	bX = bV
bT:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto bU
	}
	f8 = 0
bV:
	if bY != 0 {
		goto bW
	}
	bZ = bX
bX:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto bY
	}
	f9 = 0
bZ:
	if b0 != 0 {
		goto b0
	}
	b1 = bZ
b1:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto b2
	}
	ga = 0
b3:
	if b2 != 0 {
		goto b4
	}
	gb = b1
b5:
	b3 = bK<<5 | base.B2i32(bV != f5) | f7 | f8 | f9 | ga + base.B2i32(1 < uint32(gb))
C:
	gc = 0
	nU = Fn14680(m, k, b3, gc, gc, d)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if nU == 0 {
		g = e
		h = c
		goto b
	}
	b4 = 0
	nW = m.G0
	t = nW - 16
	if f != 0 {
		goto b6
	}
	gd = b4
b7:
	if gd == 0 {
		goto b8
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if nX&4 == 0 {
		goto b9
	}
ca:
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X < Y {
		goto cb
	}
	H = Y
cc:
	if H <= 0 {
		av = b4
		goto cd
	}
	b5 = at
	gf = b4
	b6 = as
	gg = H
ce:
	ah = *(*int32)(unsafe.Add(a, uint32(b5)))
	ai = *(*int32)(unsafe.Add(a, uint32(b6)))
	gh = ah ^ ai
	gi = 31
	b7 = (ah - ai ^ ai | gh ^ ah) >> (uint(gi) % 32)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b7
	gj = -1
	gk = b7 ^ gj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gk
	b8 = (ai ^ (ah ^ (ai - ah) | gh)) >> (uint(gi) % 32)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b8
	gl = b8 ^ gj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gl
	gm = 1
	gn = gl&(b7|gf&gk) | b8&gm
	gp = 4
	gq = gg - gm
	if gq != 0 {
		b5 = b5 + gp
		gf = gn
		b6 = b6 + gp
		gg = gq
		goto ce
	}
	av = gn
cd:
	if X <= Y {
		aj = av
		goto D
	}
	gz = X - H
	if gz&1 != 0 {
		goto cf
	}
	cc = av
	cd = H
cg:
	if gz == 1 {
		aj = cc
		goto D
	}
	ax = at + cd<<2
	gC = X - cd
	gD = cc
ch:
	n1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if n1 != 0 {
		goto ci
	}
	ay = -1
cj:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ay
	gE = -1
	gF = ay ^ gE
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gF
	n2 = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if n2 != 0 {
		goto ck
	}
	az = gE
cl:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = az
	gG = az ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gG
	gH = 1
	gI = gG&gH | az&(gF&gH|gD&ay)
	gJ = gC - 2
	if gJ != 0 {
		ax = ax + 8
		gC = gJ
		gD = gI
		goto ch
	}
	aj = gI
D:
	if Y <= X {
		S = aj
		goto h
	}
	gK = Y - H
	if gK&1 != 0 {
		goto cm
	}
	ce = aj
	cf = H
cn:
	if gK == 1 {
		S = ce
		goto h
	}
	aB = as + cf<<2
	gM = Y - cf
	gN = ce
co:
	n4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if n4 != 0 {
		goto cp
	}
	aC = -1
cq:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aC
	gO = -1
	gP = aC ^ gO
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gP
	n5 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if n5 != 0 {
		goto cr
	}
	aD = gO
cs:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aD
	gQ = aD ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gQ
	gR = gQ | aD&(gP|gN&aC)
	gS = gM - 2
	if gS != 0 {
		aB = aB + 8
		gM = gS
		gN = gR
		goto co
	}
	S = gR
h:
	gT = S
ct:
	if 0 <= gT {
		goto cu
	}
cv:
	ob = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(ob == 0) == 0 {
		goto E
	}
	oc = Fn14348(m, k, ag)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if oc == 0 {
		g = e
		h = c
		goto b
	}
E:
	cg = Fn14855(m, k, A, d)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	if cg < -1 {
		g = e
		h = c
		goto b
	}
	gV = 113
	gW = 214
	if cg != 1 {
		goto cw
	}
	gX = ag + 1
	if gX != 82 {
		ag = gX
		goto bM
	}
	N = gV
	O = gW
f:
	Fn14959(m)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	Fn14960(m, 8975130, O, 8446239)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	hh = 0
	Fn14961(m, 3, N, hh, hh)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	g = e
	h = c
	goto b
p:
	o6 = Fn14392(m, r, e, f, d)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if o6 == 0 {
		g = e
		h = c
		goto b
	}
	if B != 0 {
		goto cx
	}
	g7 = 0
cy:
	if g7 == 0 {
		goto cz
	}
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if co != 0 {
		goto cA
	}
	aF = 1
cB:
	o8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if co != o8 {
		aG = aF
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if g9 < ak {
		aG = aF
		goto m
	}
	if co != 0 {
		goto cC
	}
	ha = -1
cD:
	if ak < g9 {
		goto F
	}
	if ak <= 0 {
		goto cE
	}
	hb = ak<<2 - 4
	o9 = *(*int32)(unsafe.Add(a, uint32(r)))
	pa = *(*int32)(unsafe.Add(a, uint32(B)))
	cp = hb + o9
	cq = pa + hb
	hc = ak + 1
cF:
	hd = *(*int32)(unsafe.Add(a, uint32(cp)))
	he = *(*int32)(unsafe.Add(a, uint32(cq)))
	if uint32(he) < uint32(hd) {
		aG = aF
		goto m
	}
	if uint32(hd) < uint32(he) {
		goto F
	}
	hf = 4
	hg = hc - 1
	if 2 <= hg {
		cp = cp - hf
		cq = cq - hf
		hc = hg
		goto cF
	}
	aH = 0
q:
	if aH == 0 {
		aI = e
		goto l
	}
	N = 111
	O = 352
	goto f
bL:
	nv = Fn14393(m, j, B, f)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	if nv == 0 {
		g = e
		h = c
		goto b
	}
	nx = Fn14421(m, A, f, 3)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if nx == 0 {
		g = e
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	nz = Fn14330(m, D, j, A, f, d)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	if nz == 0 {
		g = e
		h = c
		goto b
	}
	nB = Fn14392(m, k, D, f, d)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if nB == 0 {
		g = e
		h = c
		goto b
	}
	nD = Fn14391(m, j, j, k, f, d)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if nD == 0 {
		g = e
		h = c
		goto b
	}
	nF = Fn14430(m, j, 1)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if nF == 0 {
		g = e
		h = c
		goto b
	}
	nH = Fn14391(m, r, B, D, f, d)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if nH == 0 {
		g = e
		h = c
		goto b
	}
	nJ = Fn14391(m, r, r, j, f, d)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	if nJ == 0 {
		g = e
		h = c
		goto b
	}
	nL = Fn14344(m, e, r)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if nL == 0 {
		g = e
		h = c
		goto b
	}
	goto p
bK:
	np = Fn14421(m, A, f, 2)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if np == 0 {
		g = e
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	nr = Fn14429(m, A, 1)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if nr == 0 {
		g = e
		h = c
		goto b
	}
	nt = Fn14330(m, e, B, A, f, d)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if nt != 0 {
		goto p
	}
	g = e
	h = c
	goto b
G:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g6
	aI = e
	goto l
cG:
	N = 112
	O = 203
	goto f
cH:
	of = Fn14421(m, A, A, R)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	if of == 0 {
		g = e
		h = c
		goto b
	}
	oh = Fn14330(m, k, k, A, f, d)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if oh == 0 {
		g = e
		h = c
		goto b
	}
	gY = 0
	oj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if oj != 1 {
		ch = gY
		goto H
	}
	ok = *(*int32)(unsafe.Add(a, uint32(k)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	if ol != 1 {
		ch = gY
		goto H
	}
	om = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = base.B2i32(om == 0)
H:
	if ch != 0 {
		goto cI
	}
	on = Fn14418(m, j, A)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if on == 0 {
		g = e
		h = c
		goto b
	}
	op = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if op == 0 {
		goto cJ
	}
	ov = Fn14330(m, r, B, j, f, d)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	if ov == 0 {
		g = e
		h = c
		goto b
	}
	ox = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ox == 0 {
		goto G
	}
cK:
	oy = Fn14392(m, D, r, f, d)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if oy == 0 {
		g = e
		h = c
		goto b
	}
	oA = Fn14391(m, D, D, B, f, d)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if oA == 0 {
		g = e
		h = c
		goto b
	}
	oC = Fn14391(m, r, r, B, f, d)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	if oC == 0 {
		g = e
		h = c
		goto b
	}
	Z = R
cL:
	gZ = 0
	oE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if oE != 1 {
		ci = gZ
		goto I
	}
	oF = *(*int32)(unsafe.Add(a, uint32(D)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	if oG != 1 {
		ci = gZ
		goto I
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ci = base.B2i32(oH == 0)
I:
	if ci == 0 {
		goto cM
	}
	oU = Fn14344(m, e, r)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if oU != 0 {
		goto p
	}
	g = e
	h = c
	goto b
bN:
	nP = Fn14348(m, k, ag)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	if nP != 0 {
		goto E
	}
	g = e
	h = c
	goto b
bO:
	fN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < fN {
		goto cN
	}
	f3 = bI
cO:
	if bJ != 0 {
		goto cP
	}
	f4 = 0
cQ:
	b3 = f4
	goto C
cN:
	nS = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = nS
	ar = bK
	fO = bI
	fP = fN
	fQ = bI
cR:
	if ar != 0 {
		goto cS
	}
	bM = -1
cT:
	fR = 0
	fS = 16
	bN = *(*int32)(unsafe.Add(a, uint32(bL)))
	bO = int32(uint32(bN) >> (uint(fS) % 32))
	if bO != 0 {
		goto cU
	}
	fT = fR
cV:
	fU = 0
	if bO != 0 {
		goto cW
	}
	bP = bN
cX:
	bQ = int32(uint32(bP) >> 8)
	if bQ != 0 {
		goto cY
	}
	fV = fU
cZ:
	if bQ != 0 {
		goto c0
	}
	bR = bP
c1:
	bS = int32(uint32(bR) >> 4)
	if bS != 0 {
		goto c2
	}
	fW = 0
c3:
	if bS != 0 {
		goto c4
	}
	bT = bR
c5:
	bU = int32(uint32(bT) >> 2)
	if bU != 0 {
		goto c6
	}
	fX = 0
c7:
	if bU != 0 {
		goto c8
	}
	fY = bT
c9:
	if ar != 0 {
		goto da
	}
	fZ = fT | base.B2i32(bN != fU) | fV | fW | fX + base.B2i32(1 < uint32(fY))
db:
	f0 = (bM^-1)&32 + fO + fZ
	f1 = 1
	f2 = fP - f1
	if f2 != 0 {
		bL = bL + 4
		ar = ar - f1
		fO = f0
		fP = f2
		fQ = bM
		goto cR
	}
	f3 = f0
	goto cO
cS:
	bM = fQ
	goto cT
cU:
	fT = fS
	goto cV
cW:
	bP = bO
	goto cX
cY:
	fV = 8
	goto cZ
c0:
	bR = bQ
	goto c1
c2:
	fW = 4
	goto c3
c4:
	bT = bS
	goto c5
c6:
	fX = 2
	goto c7
c8:
	fY = bU
	goto c9
da:
	fZ = fR
	goto db
cP:
	f4 = f3
	goto cQ
bP:
	b3 = 0
	goto C
bQ:
	f7 = f6
	goto bR
bS:
	bX = bW
	goto bT
bU:
	f8 = 8
	goto bV
bW:
	bZ = bY
	goto bX
bY:
	f9 = 4
	goto bZ
b0:
	b1 = b0
	goto b1
b2:
	ga = 2
	goto b3
b4:
	gb = b2
	goto b5
b6:
	gd = k
	goto b7
b8:
	ge = 0
	gT = base.B2i32(f == ge) - base.B2i32(k == ge)
	goto ct
dc:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = au - nZ
	if gr != 0 {
		S = gr
		goto h
	}
	b9 = 0
	if au <= b9 {
		S = b9
		goto h
	}
	gs = au<<2 - 4
	ca = gs + as
	gt = au + 1
	cb = at + gs
dd:
	gu = *(*int32)(unsafe.Add(a, uint32(cb)))
	gv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if gu == gv {
		goto de
	}
	if uint32(gv) < uint32(gu) {
		goto df
	}
	gy = -1
dg:
	S = gy
	goto h
b9:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if nY&4 == 0 {
		goto dc
	}
	goto ca
cb:
	H = X
	goto cc
de:
	gw = 4
	gx = gt - 1
	if 2 <= gx {
		ca = ca - gw
		gt = gx
		cb = cb - gw
		goto dd
	}
	S = b9
	goto h
df:
	gy = 1
	goto dg
cf:
	n0 = *(*int32)(unsafe.Add(a, uint32(at+H<<2)))
	if n0 != 0 {
		goto dh
	}
	aw = -1
di:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aw
	gA = aw ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gA
	gB = 1
	cc = gA&gB | aw&av
	cd = H + gB
	goto cg
dh:
	aw = 0
	goto di
ci:
	ay = 0
	goto cj
ck:
	az = 0
	goto cl
cm:
	n3 = *(*int32)(unsafe.Add(a, uint32(as+H<<2)))
	if n3 != 0 {
		goto dj
	}
	aA = -1
dk:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aA
	gL = aA ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gL
	ce = gL | aA&aj
	cf = H + 1
	goto cn
dj:
	aA = 0
	goto dk
cp:
	aC = 0
	goto cq
cr:
	aD = 0
	goto cs
cu:
	n6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n6 != 0 {
		goto dl
	}
	n9 = Fn14383(m, k, k, f)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	gU = n9
dm:
	if gU == 0 {
		g = e
		h = c
		goto b
	}
	goto cv
dl:
	n7 = Fn14380(m, k, k, f)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	gU = n7
	goto dm
cw:
	switch cg + 1 {
	case 0:
		goto cH
	case 1:
		goto cG
	default:
		N = gV
		O = gW
		goto f
	}
cI:
	N = 112
	O = 229
	goto f
cJ:
	oq = Fn14384(m, j, B, f, d)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if oq == 0 {
		g = e
		h = c
		goto b
	}
	os = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if os == 0 {
		goto G
	}
	ot = Fn14348(m, r, 1)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot != 0 {
		goto cK
	}
	g = e
	h = c
	goto b
dn:
	g = e
	h = c
	goto b
J:
	oW = Fn14344(m, j, k)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	if oW == 0 {
		g = e
		h = c
		goto b
	}
	if 0 < Z+(aE^-1) {
		goto do
	}
dp:
	o0 = Fn14391(m, k, j, j, f, d)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if o0 == 0 {
		g = e
		h = c
		goto b
	}
	o2 = Fn14391(m, r, r, j, f, d)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	if o2 == 0 {
		g = e
		h = c
		goto b
	}
	o4 = Fn14391(m, D, D, k, f, d)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	if o4 != 0 {
		Z = aE
		goto cL
	}
	goto dn
cM:
	cj = 111
	ck = 321
	if uint32(Z) < 2 {
		N = cj
		O = ck
		goto f
	}
	oI = Fn14392(m, j, D, f, d)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	if oI == 0 {
		g = e
		h = c
		goto b
	}
	g0 = 1
	g1 = 0
	oK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if oK != g0 {
		cl = g1
		goto K
	}
	oL = *(*int32)(unsafe.Add(a, uint32(j)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	if oM != 1 {
		cl = g1
		goto K
	}
	oN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cl = base.B2i32(oN == 0)
K:
	if cl != 0 {
		aE = g0
		goto J
	}
	if Z == 2 {
		N = cj
		O = ck
		goto f
	}
	cm = 2
dq:
	oO = Fn14391(m, j, j, j, f, d)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	if oO == 0 {
		g = e
		h = c
		goto b
	}
	g2 = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if oQ != 1 {
		cn = g2
		goto L
	}
	oR = *(*int32)(unsafe.Add(a, uint32(j)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	if oS != 1 {
		cn = g2
		goto L
	}
	oT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = base.B2i32(oT == 0)
L:
	if cn != 0 {
		aE = cm
		goto J
	}
	g3 = cm + 1
	if Z != g3 {
		cm = g3
		goto dq
	}
	N = cj
	O = ck
	goto f
do:
	g4 = Z - aE
dr:
	oY = Fn14392(m, j, j, f, d)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if oY == 0 {
		g = e
		h = c
		goto b
	}
	g5 = g4 - 1
	if 2 <= g5 {
		g4 = g5
		goto dr
	}
	goto dp
cx:
	g7 = r
	goto cy
cz:
	if r != 0 {
		goto ds
	}
	g8 = base.B2i32(B != 0)
dt:
	aH = g8
	goto q
ds:
	g8 = -1
	goto dt
cA:
	aF = -1
	goto cB
m:
	aH = aG
	goto q
cC:
	ha = 1
	goto cD
F:
	aG = ha
	goto m
cE:
	aH = 0
	goto q
bv:
	Fn14337(m, g)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto bw
bu:
	hj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if hj != 0 {
		goto du
	}
	pf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hk = pf - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hk
	cr = *(*int32)(unsafe.Add(a, uint32(d)+32))
	pg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(pg+hk<<2)))
	if uint32(cr) <= uint32(aJ) {
		goto M
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = cr - aJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hl - aK
	cs = 1
	ct = (hl - cs) & 15
	if aK&cs == 0 {
		cu = aK
		cv = ct
		goto N
	}
	hm = 1
	hn = aK - hm
	if ct != 0 {
		cu = hn
		cv = ct - hm
		goto N
	}
	ph = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pi
	cu = hn
	cv = 15
N:
	if cr == aJ+cs {
		goto M
	}
	cw = cv
	ho = cu
dv:
	if cw == 0 {
		goto dw
	}
	cx = cw - 1
dx:
	if cx != 0 {
		goto dy
	}
	pl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pm
	hp = 15
dz:
	hq = ho - 2
	if hq != 0 {
		cw = hp
		ho = hq
		goto dv
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aJ
	goto w
du:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hj - 1
	goto w
dw:
	pj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pk
	cx = 15
	goto dx
dy:
	hp = cx - 1
	goto dz
bl:
	pn = Fn14952(m)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	if pn == 25165935 {
		goto dA
	}
	pu = Fn14966(m)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	Fn14960(m, 8976526, 117, 8543078)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	hs = 0
	Fn14961(m, 16, 524291, hs, hs)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
dA:
	pp = Fn14964(m)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	Fn14960(m, 8976526, 112, 8543078)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	hr = 0
	Fn14961(m, 16, 110, hr, hr)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
bm:
	ht = 0
	goto bn
bo:
	pE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if pE == 0 {
		goto dB
	}
	pN = Fn14381(m, s, hv, s)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if pN == 0 {
		i = y
		l = C
		n = E
		goto c
	}
	goto bp
dB:
	pF = Fn14855(m, Q, hv, y)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	switch pF + 2 {
	case 0:
		i = y
		l = C
		n = E
		goto c
	default:
	case 3:
		goto dC
	}
	Fn14959(m)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	Fn14960(m, 8976526, 137, 8543078)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	hx = 0
	Fn14961(m, 16, 110, hx, hx)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
dC:
	Fn14959(m)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	Fn14960(m, 8976526, 132, 8543078)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	hw = 0
	Fn14961(m, 16, 109, hw, hw)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
bq:
	hy = 0
	goto br
bs:
	Fn14959(m)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	Fn14960(m, 8976526, 144, 8543078)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	hz = 0
	Fn14961(m, 16, 786691, hz, hz)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
bt:
	hA = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if hA != 0 {
		goto dD
	}
	pX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hB = pX - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = hB
	cy = *(*int32)(unsafe.Add(a, uint32(i)+32))
	pY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(pY+hB<<2)))
	if uint32(cy) <= uint32(aM) {
		goto O
	}
	hC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = cy - aM
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hC - aN
	cz = 1
	cA = (hC - cz) & 15
	if aN&cz == 0 {
		cB = aN
		cC = cA
		goto P
	}
	hD = 1
	hE = aN - hD
	if cA != 0 {
		cB = hE
		cC = cA - hD
		goto P
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p0
	cB = hE
	cC = 15
P:
	if cy == aM+cz {
		goto O
	}
	cD = cC
	hF = cB
dE:
	if cD == 0 {
		goto dF
	}
	cE = cD - 1
dG:
	if cE != 0 {
		goto dH
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p4
	hG = 15
dI:
	hH = hF - 2
	if hH != 0 {
		cD = hG
		hF = hH
		goto dE
	}
O:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aM
	goto v
dD:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = hA - 1
	goto v
dF:
	p1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p2
	cE = 15
	goto dG
dH:
	hG = cE - 1
	goto dI
t:
	Fn14317(m, b)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	P = Fn14319(m, b)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	T = Fn14319(m, b)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	K = Fn14319(m, b)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	L = Fn14319(m, b)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	if L == 0 {
		G = c
		goto e
	}
	p = l0 + 44
	qc = Fn14685(m, T, l2, p)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if qc == 0 {
		G = c
		goto e
	}
	qe = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if qe == 0 {
		goto dJ
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+132))
	q1 = m.T0[q0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, P, T, b)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	if q1 == 0 {
		G = c
		goto e
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+136))
	q6 = m.T0[q5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, P, q3, P, b)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if q6 == 0 {
		G = c
		goto e
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q9 = Fn14684(m, P, q8, P)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	if q9 == 0 {
		G = c
		goto e
	}
	rb = Fn14684(m, P, T, P)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if rb == 0 {
		G = c
		goto e
	}
	rd = Fn14963(m)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	rf = *(*int32)(unsafe.Add(a, uint32(p)))
	if rf == 0 {
		goto dK
	}
	Fn14317(m, b)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	I = Fn14319(m, b)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	u = Fn14319(m, b)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	z = Fn14319(m, b)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	if z == 0 {
		W = c
		goto g
	}
	rk = Fn14685(m, I, P, p)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if rk == 0 {
		W = c
		goto g
	}
	rm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if rm == 0 {
		goto dL
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if rv&1 != 0 {
		goto dM
	}
	an = Fn14319(m, b)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	dO = Fn14319(m, b)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	dP = Fn14319(m, b)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if dP == 0 {
		W = c
		goto g
	}
	dQ = c
dN:
	r8 = *(*int32)(unsafe.Add(a, uint32(p)))
	i6 = 0
	r9 = Fn14680(m, an, r8, i6, i6, b)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if r9 == 0 {
		goto dO
	}
	sj = Fn14685(m, an, an, p)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	if sj == 0 {
		goto dP
	}
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = jn
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = jn
	st = Fn14344(m, z, an)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	if st == 0 {
		goto dQ
	}
	sD = *(*int32)(unsafe.Add(a, uint32(p)))
	if sD < 2 {
		goto Q
	}
	jw = 1
dR:
	sE = Fn14687(m, u, u, p, b)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	if sE == 0 {
		goto dS
	}
	sO = Fn14687(m, dO, z, p, b)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	if sO == 0 {
		goto dT
	}
	sY = Fn14686(m, dP, dO, I, p, b)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	if sY == 0 {
		goto dU
	}
	s8 = Fn14684(m, u, u, dP)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	if s8 == 0 {
		goto dV
	}
	ti = Fn14684(m, z, dO, an)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	if ti != 0 {
		goto dW
	}
	if b != 0 {
		goto dX
	}
R:
	w = 0
d:
	if w == 0 {
		goto dY
	}
	ur = Fn14966(m)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	ut = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ut <= 0 {
		goto dZ
	}
	uu = *(*int32)(unsafe.Add(a, uint32(L)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	lk = uv & 1
d0:
	uw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+128))
	uy = m.T0[ux].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, K, T, L, b)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	if uy == 0 {
		G = c
		goto e
	}
	ll = 0
	if base.B2i32(l3 == ll)^base.B2i32(lk != ll) != 0 {
		goto S
	}
	uA = Fn14684(m, K, K, T)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	if uA == 0 {
		G = c
		goto e
	}
S:
	uC = Fn14805(m, l0, l1, T, K, b)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	G = base.B2i32(uC != 0)
e:
	if b != 0 {
		goto d1
	}
T:
	Fn14316(m, hJ)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	lu = G
	goto a3
dJ:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cH = 0
	qf = *(*int32)(unsafe.Add(a, uint32(p)))
	if qf == cH {
		goto d2
	}
	Fn14317(m, b)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	F = Fn14319(m, b)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if F == 0 {
		de = cH
		goto U
	}
	qi = *(*int32)(unsafe.Add(a, uint32(p)))
	qj = Fn14359(m, F, qi-1)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if qj == 0 {
		de = cH
		goto U
	}
	ql = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ql == 0 {
		goto d3
	}
	cI = 1
	qo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if qo == cI {
		goto d4
	}
d5:
	hL = 0
d6:
	if hL != 0 {
		goto d7
	}
	Fn14317(m, b)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	U = Fn14319(m, b)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if U == 0 {
		am = c
		goto n
	}
	qv = Fn14685(m, U, cG, p)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	if qv == 0 {
		am = c
		goto n
	}
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cL = cK - 1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if qx&4 != 0 {
		goto d8
	}
	if cK == 0 {
		goto d9
	}
	qz = *(*int32)(unsafe.Add(a, uint32(F)))
	cW = *(*int32)(unsafe.Add(a, uint32(qz+cL<<2)))
	h4 = 0
	h5 = 16
	cX = int32(uint32(cW) >> (uint(h5) % 32))
	if cX != 0 {
		goto ea
	}
	h6 = h4
eb:
	if cX != 0 {
		goto ec
	}
	cY = cW
ed:
	cZ = int32(uint32(cY) >> 8)
	if cZ != 0 {
		goto ee
	}
	h7 = 0
ef:
	if cZ != 0 {
		goto eg
	}
	c0 = cY
eh:
	c1 = int32(uint32(c0) >> 4)
	if c1 != 0 {
		goto ei
	}
	h8 = 0
ej:
	if c1 != 0 {
		goto ek
	}
	c2 = c0
el:
	c3 = int32(uint32(c2) >> 2)
	if c3 != 0 {
		goto em
	}
	h9 = 0
en:
	if c3 != 0 {
		goto eo
	}
	ia = c2
ep:
	aP = cL<<5 | base.B2i32(cW != h4) | h6 | h7 | h8 | h9 + base.B2i32(1 < uint32(ia))
V:
	if 2 <= aP {
		goto eq
	}
er:
	qH = Fn14344(m, K, U)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	am = base.B2i32(qH != 0)
n:
	if b != 0 {
		goto es
	}
W:
	dd = am
X:
	de = dd
U:
	if b != 0 {
		goto et
	}
Y:
	iu = de
eu:
	if iu != 0 {
		goto S
	}
	G = c
	goto e
d2:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = hK
	iu = 1
	goto eu
d3:
	qm = Fn14348(m, K, 1)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	dd = qm
	goto X
d4:
	qp = *(*int32)(unsafe.Add(a, uint32(F)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	if qq == cI {
		hL = cI
		goto d6
	}
	goto d5
d7:
	qr = Fn14344(m, K, cG)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	dd = base.B2i32(qr != 0)
	goto X
d8:
	hM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < hM {
		goto ev
	}
	h2 = cJ
ew:
	if cK != 0 {
		goto ex
	}
	h3 = 0
ey:
	aP = h3
	goto V
ev:
	qy = *(*int32)(unsafe.Add(a, uint32(F)))
	cM = qy
	aO = cL
	hN = cJ
	hO = hM
	hP = cJ
ez:
	if aO != 0 {
		goto eA
	}
	cN = -1
eB:
	hQ = 0
	hR = 16
	cO = *(*int32)(unsafe.Add(a, uint32(cM)))
	cP = int32(uint32(cO) >> (uint(hR) % 32))
	if cP != 0 {
		goto eC
	}
	hS = hQ
eD:
	hT = 0
	if cP != 0 {
		goto eE
	}
	cQ = cO
eF:
	cR = int32(uint32(cQ) >> 8)
	if cR != 0 {
		goto eG
	}
	hU = hT
eH:
	if cR != 0 {
		goto eI
	}
	cS = cQ
eJ:
	cT = int32(uint32(cS) >> 4)
	if cT != 0 {
		goto eK
	}
	hV = 0
eL:
	if cT != 0 {
		goto eM
	}
	cU = cS
eN:
	cV = int32(uint32(cU) >> 2)
	if cV != 0 {
		goto eO
	}
	hW = 0
eP:
	if cV != 0 {
		goto eQ
	}
	hX = cU
eR:
	if aO != 0 {
		goto eS
	}
	hY = hS | base.B2i32(cO != hT) | hU | hV | hW + base.B2i32(1 < uint32(hX))
eT:
	hZ = (cN^-1)&32 + hN + hY
	h0 = 1
	h1 = hO - h0
	if h1 != 0 {
		cM = cM + 4
		aO = aO - h0
		hN = hZ
		hO = h1
		hP = cN
		goto ez
	}
	h2 = hZ
	goto ew
eA:
	cN = hP
	goto eB
eC:
	hS = hR
	goto eD
eE:
	cQ = cP
	goto eF
eG:
	hU = 8
	goto eH
eI:
	cS = cR
	goto eJ
eK:
	hV = 4
	goto eL
eM:
	cU = cT
	goto eN
eO:
	hW = 2
	goto eP
eQ:
	hX = cV
	goto eR
eS:
	hY = hQ
	goto eT
ex:
	h3 = h2
	goto ey
d9:
	aP = 0
	goto V
ea:
	h6 = h5
	goto eb
ec:
	cY = cX
	goto ed
ee:
	h7 = 8
	goto ef
eg:
	c0 = cZ
	goto eh
ei:
	h8 = 4
	goto ej
ek:
	c2 = c1
	goto el
em:
	h9 = 2
	goto en
eo:
	ia = c3
	goto ep
eq:
	ib = aP - 1
eU:
	qA = Fn14687(m, U, U, p, b)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	if qA == 0 {
		am = c
		goto n
	}
	al = ib - 1
	c4 = 0
	if al < c4 {
		c5 = c4
		goto Z
	}
	ic = int32(uint32(al) >> 5)
	qC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if qC <= ic {
		c5 = c4
		goto Z
	}
	qD = *(*int32)(unsafe.Add(a, uint32(F)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD+ic<<2)))
	c5 = int32(uint32(qE)>>(uint(al)%32)) & 1
Z:
	if c5 != 0 {
		goto eV
	}
eW:
	if 0 < al {
		ib = al
		goto eU
	}
	goto er
eV:
	qF = Fn14686(m, U, U, cG, p, b)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	if qF == 0 {
		am = c
		goto n
	}
	goto eW
es:
	id = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if id != 0 {
		goto eX
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ie = qJ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ie
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(qK+ie<<2)))
	if uint32(c6) <= uint32(aQ) {
		goto aa
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = c6 - aQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ig - aR
	c7 = 1
	c8 = (ig - c7) & 15
	if aR&c7 == 0 {
		c9 = aR
		da = c8
		goto ab
	}
	ih = 1
	ii = aR - ih
	if c8 != 0 {
		c9 = ii
		da = c8 - ih
		goto ab
	}
	qL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qM
	c9 = ii
	da = 15
ab:
	if c6 == aQ+c7 {
		goto aa
	}
	db = da
	ij = c9
eY:
	if db == 0 {
		goto eZ
	}
	dc = db - 1
e0:
	if dc != 0 {
		goto e1
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qQ
	ik = 15
e2:
	il = ij - 2
	if il != 0 {
		db = ik
		ij = il
		goto eY
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	goto W
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = id - 1
	goto W
eZ:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qO
	dc = 15
	goto e0
e1:
	ik = dc - 1
	goto e2
et:
	im = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if im != 0 {
		goto e3
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	in = qR - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = in
	df = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(qS+in<<2)))
	if uint32(df) <= uint32(aS) {
		goto ac
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = df - aS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = io - aT
	dg = 1
	dh = (io - dg) & 15
	if aT&dg == 0 {
		di = aT
		dj = dh
		goto ad
	}
	ip = 1
	iq = aT - ip
	if dh != 0 {
		di = iq
		dj = dh - ip
		goto ad
	}
	qT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qU
	di = iq
	dj = 15
ad:
	if df == aS+dg {
		goto ac
	}
	dk = dj
	ir = di
e4:
	if dk == 0 {
		goto e5
	}
	dl = dk - 1
e6:
	if dl != 0 {
		goto e7
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qY
	is = 15
e8:
	it = ir - 2
	if it != 0 {
		dk = is
		ir = it
		goto e4
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	goto Y
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = im - 1
	goto Y
e5:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qW
	dl = 15
	goto e6
e7:
	is = dl - 1
	goto e8
dK:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = iv
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = iv
	w = 1
	goto d
g:
	if b != 0 {
		goto e9
	}
ae:
	w = W
	goto d
dL:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = iw
	if b != 0 {
		goto fa
	}
af:
	w = 1
	goto d
fa:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ix != 0 {
		goto fb
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iy = rn - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iy
	dm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ro = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(ro+iy<<2)))
	if uint32(dm) <= uint32(aU) {
		goto ag
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = dm - aU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iz - aV
	dn = 1
	do = (iz - dn) & 15
	if aV&dn == 0 {
		dp = aV
		dq = do
		goto ah
	}
	iA = 1
	iB = aV - iA
	if do != 0 {
		dp = iB
		dq = do - iA
		goto ah
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rq
	dp = iB
	dq = 15
ah:
	if dm == aU+dn {
		goto ag
	}
	dr = dq
	iC = dp
fc:
	if dr == 0 {
		goto fd
	}
	ds = dr - 1
fe:
	if ds != 0 {
		goto ff
	}
	rt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ru
	iD = 15
fg:
	iE = iC - 2
	if iE != 0 {
		dr = iD
		iC = iE
		goto fc
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	goto af
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ix - 1
	goto af
fd:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rs
	ds = 15
	goto fe
ff:
	iD = ds - 1
	goto fg
r:
	tG = Fn14687(m, z, u, p, b)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	if tG == 0 {
		W = c
		goto g
	}
	tI = Fn14684(m, z, u, z)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if tI == 0 {
		W = c
		goto g
	}
	eS = 0
	tK = m.G0
	v = tK - 16
	if I != 0 {
		goto fh
	}
	kl = eS
fi:
	if kl == 0 {
		goto fj
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if tL&4 == 0 {
		goto fk
	}
fl:
	ab = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ab < ac {
		goto fm
	}
	J = ac
fn:
	if J <= 0 {
		bn = eS
		goto fo
	}
	eT = bl
	kn = eS
	eU = bk
	ko = J
fp:
	ao = *(*int32)(unsafe.Add(a, uint32(eT)))
	ap = *(*int32)(unsafe.Add(a, uint32(eU)))
	kp = ao ^ ap
	kq = 31
	eV = (ao - ap ^ ap | kp ^ ao) >> (uint(kq) % 32)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eV
	kr = -1
	ks = eV ^ kr
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ks
	eW = (ap ^ (ao ^ (ap - ao) | kp)) >> (uint(kq) % 32)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eW
	kt = eW ^ kr
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kt
	ku = 1
	kv = kt&(eV|kn&ks) | eW&ku
	kw = 4
	kx = ko - ku
	if kx != 0 {
		eT = eT + kw
		kn = kv
		eU = eU + kw
		ko = kx
		goto fp
	}
	bn = kv
fo:
	if ab <= ac {
		aq = bn
		goto ai
	}
	kG = ab - J
	if kG&1 != 0 {
		goto fq
	}
	e0 = bn
	e1 = J
fr:
	if kG == 1 {
		aq = e0
		goto ai
	}
	bp = bl + e1<<2
	kJ = ab - e1
	kK = e0
fs:
	tP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if tP != 0 {
		goto ft
	}
	bq = -1
fu:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bq
	kL = -1
	kM = bq ^ kL
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kM
	tQ = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if tQ != 0 {
		goto fv
	}
	br = kL
fw:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = br
	kN = br ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kN
	kO = 1
	kP = kN&kO | br&(kM&kO|kK&bq)
	kQ = kJ - 2
	if kQ != 0 {
		bp = bp + 8
		kJ = kQ
		kK = kP
		goto fs
	}
	aq = kP
ai:
	if ac <= ab {
		V = aq
		goto i
	}
	kR = ac - J
	if kR&1 != 0 {
		goto fx
	}
	e2 = aq
	e3 = J
fy:
	if kR == 1 {
		V = e2
		goto i
	}
	bt = bk + e3<<2
	kT = ac - e3
	kU = e2
fz:
	tS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if tS != 0 {
		goto fA
	}
	bu = -1
fB:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bu
	kV = -1
	kW = bu ^ kV
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kW
	tT = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if tT != 0 {
		goto fC
	}
	bv = kV
fD:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bv
	kX = bv ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kX
	kY = kX | bv&(kW|kU&bu)
	kZ = kT - 2
	if kZ != 0 {
		bt = bt + 8
		kT = kZ
		kU = kY
		goto fz
	}
	V = kY
i:
	k0 = V
fE:
	if k0 != 0 {
		goto fF
	}
	t5 = Fn14344(m, L, u)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	W = base.B2i32(t5 != 0)
	goto g
dM:
	rw = Fn14344(m, u, I)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	if rw == 0 {
		W = c
		goto g
	}
	ry = *(*int32)(unsafe.Add(a, uint32(p)))
	if ry < 3 {
		goto r
	}
	iF = 0
fG:
	rz = Fn14687(m, u, u, p, b)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if rz == 0 {
		goto fH
	}
	rJ = Fn14687(m, u, u, p, b)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	if rJ == 0 {
		goto fI
	}
	rT = Fn14684(m, u, u, I)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT != 0 {
		goto fJ
	}
	if b != 0 {
		goto fK
	}
aj:
	w = 0
	goto d
fH:
	if b != 0 {
		goto fL
	}
ak:
	w = 0
	goto d
fL:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if iG != 0 {
		goto fM
	}
	rB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iH = rB - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iH
	dt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(rC+iH<<2)))
	if uint32(dt) <= uint32(aW) {
		goto al
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = dt - aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iI - aX
	du = 1
	dv = (iI - du) & 15
	if aX&du == 0 {
		dw = aX
		dx = dv
		goto am
	}
	iJ = 1
	iK = aX - iJ
	if dv != 0 {
		dw = iK
		dx = dv - iJ
		goto am
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rE
	dw = iK
	dx = 15
am:
	if dt == aW+du {
		goto al
	}
	dy = dx
	iL = dw
fN:
	if dy == 0 {
		goto fO
	}
	dz = dy - 1
fP:
	if dz != 0 {
		goto fQ
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rI
	iM = 15
fR:
	iN = iL - 2
	if iN != 0 {
		dy = iM
		iL = iN
		goto fN
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	goto ak
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG - 1
	goto ak
fO:
	rF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rG
	dz = 15
	goto fP
fQ:
	iM = dz - 1
	goto fR
fI:
	if b != 0 {
		goto fS
	}
an:
	w = 0
	goto d
fS:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if iO != 0 {
		goto fT
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iP = rL - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iP
	dA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(rM+iP<<2)))
	if uint32(dA) <= uint32(aY) {
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = dA - aY
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ - aZ
	dB = 1
	dC = (iQ - dB) & 15
	if aZ&dB == 0 {
		dD = aZ
		dE = dC
		goto ap
	}
	iR = 1
	iS = aZ - iR
	if dC != 0 {
		dD = iS
		dE = dC - iR
		goto ap
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rO
	dD = iS
	dE = 15
ap:
	if dA == aY+dB {
		goto ao
	}
	dF = dE
	iT = dD
fU:
	if dF == 0 {
		goto fV
	}
	dG = dF - 1
fW:
	if dG != 0 {
		goto fX
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rS
	iU = 15
fY:
	iV = iT - 2
	if iV != 0 {
		dF = iU
		iT = iV
		goto fU
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	goto an
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iO - 1
	goto an
fV:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rQ
	dG = 15
	goto fW
fX:
	iU = dG - 1
	goto fY
fJ:
	iW = 1
	iX = iF + iW
	rV = *(*int32)(unsafe.Add(a, uint32(p)))
	rW = base.I32_div_s(rV-iW, int32(2))
	if rW <= iX {
		goto r
	}
	iF = iX
	goto fG
fK:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if iY != 0 {
		goto fZ
	}
	rX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iZ = rX - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iZ
	dH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(rY+iZ<<2)))
	if uint32(dH) <= uint32(a0) {
		goto aq
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = dH - a0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i0 - a1
	dI = 1
	dJ = (i0 - dI) & 15
	if a1&dI == 0 {
		dK = a1
		dL = dJ
		goto ar
	}
	i1 = 1
	i2 = a1 - i1
	if dJ != 0 {
		dK = i2
		dL = dJ - i1
		goto ar
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r0
	dK = i2
	dL = 15
ar:
	if dH == a0+dI {
		goto aq
	}
	dM = dL
	i3 = dK
f0:
	if dM == 0 {
		goto f1
	}
	dN = dM - 1
f2:
	if dN != 0 {
		goto f3
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r4
	i4 = 15
f4:
	i5 = i3 - 2
	if i5 != 0 {
		dM = i4
		i3 = i5
		goto f0
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	goto aj
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iY - 1
	goto aj
f1:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r2
	dN = 15
	goto f2
f3:
	i4 = dN - 1
	goto f4
f5:
	tu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(tu == 0) == 0 {
		goto r
	}
	Fn14959(m)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	Fn14960(m, 8980684, 1065, 8582131)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	kc = 0
	Fn14961(m, 3, 113, kc, kc)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if b != 0 {
		goto f6
	}
as:
	w = 0
	goto d
dO:
	if b != 0 {
		goto f7
	}
at:
	w = 0
	goto d
f7:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i7 != 0 {
		goto f8
	}
	sb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i8 = sb - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i8
	dR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(sc+i8<<2)))
	if uint32(dR) <= uint32(a2) {
		goto au
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = dR - a2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i9 - a3
	dS = 1
	dT = (i9 - dS) & 15
	if a3&dS == 0 {
		dU = a3
		dV = dT
		goto av
	}
	ja = 1
	jb = a3 - ja
	if dT != 0 {
		dU = jb
		dV = dT - ja
		goto av
	}
	sd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	se = *(*int32)(unsafe.Add(a, uint32(sd)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = se
	dU = jb
	dV = 15
av:
	if dR == a2+dS {
		goto au
	}
	dW = dV
	jc = dU
f9:
	if dW == 0 {
		goto ga
	}
	dX = dW - 1
gb:
	if dX != 0 {
		goto gc
	}
	sh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	si = *(*int32)(unsafe.Add(a, uint32(sh)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = si
	jd = 15
gd:
	je = jc - 2
	if je != 0 {
		dW = jd
		jc = je
		goto f9
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	goto at
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i7 - 1
	goto at
ga:
	sf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sg
	dX = 15
	goto gb
gc:
	jd = dX - 1
	goto gd
dP:
	if b != 0 {
		goto ge
	}
aw:
	w = 0
	goto d
ge:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jf != 0 {
		goto gf
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jg = sl - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jg
	dY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(sm+jg<<2)))
	if uint32(dY) <= uint32(a4) {
		goto ax
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = dY - a4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jh - a5
	dZ = 1
	d0 = (jh - dZ) & 15
	if a5&dZ == 0 {
		d1 = a5
		d2 = d0
		goto ay
	}
	ji = 1
	jj = a5 - ji
	if d0 != 0 {
		d1 = jj
		d2 = d0 - ji
		goto ay
	}
	sn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	so = *(*int32)(unsafe.Add(a, uint32(sn)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = so
	d1 = jj
	d2 = 15
ay:
	if dY == a4+dZ {
		goto ax
	}
	d3 = d2
	jk = d1
gg:
	if d3 == 0 {
		goto gh
	}
	d4 = d3 - 1
gi:
	if d4 != 0 {
		goto gj
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ss
	jl = 15
gk:
	jm = jk - 2
	if jm != 0 {
		d3 = jl
		jk = jm
		goto gg
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	goto aw
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jf - 1
	goto aw
gh:
	sp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sq
	d4 = 15
	goto gi
gj:
	jl = d4 - 1
	goto gk
dQ:
	if b != 0 {
		goto gl
	}
az:
	w = 0
	goto d
gl:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jo != 0 {
		goto gm
	}
	sv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jp = sv - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jp
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(sw+jp<<2)))
	if uint32(d5) <= uint32(a6) {
		goto aA
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = d5 - a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jq - a7
	d6 = 1
	d7 = (jq - d6) & 15
	if a7&d6 == 0 {
		d8 = a7
		d9 = d7
		goto aB
	}
	jr = 1
	js = a7 - jr
	if d7 != 0 {
		d8 = js
		d9 = d7 - jr
		goto aB
	}
	sx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sy
	d8 = js
	d9 = 15
aB:
	if d5 == a6+d6 {
		goto aA
	}
	ea = d9
	jt = d8
gn:
	if ea == 0 {
		goto gp
	}
	eb = ea - 1
gq:
	if eb != 0 {
		goto gr
	}
	sB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sC
	ju = 15
gs:
	jv = jt - 2
	if jv != 0 {
		ea = ju
		jt = jv
		goto gn
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	goto az
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jo - 1
	goto az
gp:
	sz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sA
	eb = 15
	goto gq
gr:
	ju = eb - 1
	goto gs
Q:
	tt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if tt == 0 {
		goto gt
	}
gu:
	goto f5
dS:
	if b != 0 {
		goto gv
	}
aC:
	w = 0
	goto d
gv:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jx != 0 {
		goto gw
	}
	sG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jy = sG - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jy
	ec = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(sH+jy<<2)))
	if uint32(ec) <= uint32(a8) {
		goto aD
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = ec - a8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jz - a9
	ed = 1
	ee = (jz - ed) & 15
	if a9&ed == 0 {
		ef = a9
		eg = ee
		goto aE
	}
	jA = 1
	jB = a9 - jA
	if ee != 0 {
		ef = jB
		eg = ee - jA
		goto aE
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sJ
	ef = jB
	eg = 15
aE:
	if ec == a8+ed {
		goto aD
	}
	eh = eg
	jC = ef
gx:
	if eh == 0 {
		goto gy
	}
	ei = eh - 1
gz:
	if ei != 0 {
		goto gA
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sN
	jD = 15
gB:
	jE = jC - 2
	if jE != 0 {
		eh = jD
		jC = jE
		goto gx
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	goto aC
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jx - 1
	goto aC
gy:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sL
	ei = 15
	goto gz
gA:
	jD = ei - 1
	goto gB
dT:
	if b != 0 {
		goto gC
	}
aF:
	w = 0
	goto d
gC:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jF != 0 {
		goto gD
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jG = sQ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jG
	ej = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(sR+jG<<2)))
	if uint32(ej) <= uint32(ba) {
		goto aG
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bb = ej - ba
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jH - bb
	ek = 1
	el = (jH - ek) & 15
	if bb&ek == 0 {
		em = bb
		en = el
		goto aH
	}
	jI = 1
	jJ = bb - jI
	if el != 0 {
		em = jJ
		en = el - jI
		goto aH
	}
	sS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sT
	em = jJ
	en = 15
aH:
	if ej == ba+ek {
		goto aG
	}
	eo = en
	jK = em
gE:
	if eo == 0 {
		goto gF
	}
	ep = eo - 1
gG:
	if ep != 0 {
		goto gH
	}
	sW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sX
	jL = 15
gI:
	jM = jK - 2
	if jM != 0 {
		eo = jL
		jK = jM
		goto gE
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba
	goto aF
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jF - 1
	goto aF
gF:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sV
	ep = 15
	goto gG
gH:
	jL = ep - 1
	goto gI
dU:
	if b != 0 {
		goto gJ
	}
aI:
	w = 0
	goto d
gJ:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jN != 0 {
		goto gK
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jO = s0 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jO
	eq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(s1+jO<<2)))
	if uint32(eq) <= uint32(bc) {
		goto aJ
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = eq - bc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jP - bd
	er = 1
	es = (jP - er) & 15
	if bd&er == 0 {
		et = bd
		eu = es
		goto aK
	}
	jQ = 1
	jR = bd - jQ
	if es != 0 {
		et = jR
		eu = es - jQ
		goto aK
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s3
	et = jR
	eu = 15
aK:
	if eq == bc+er {
		goto aJ
	}
	ev = eu
	jS = et
gL:
	if ev == 0 {
		goto gM
	}
	ew = ev - 1
gN:
	if ew != 0 {
		goto gO
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s7
	jT = 15
gP:
	jU = jS - 2
	if jU != 0 {
		ev = jT
		jS = jU
		goto gL
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	goto aI
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jN - 1
	goto aI
gM:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s5
	ew = 15
	goto gN
gO:
	jT = ew - 1
	goto gP
dV:
	if b != 0 {
		goto gQ
	}
aL:
	w = 0
	goto d
gQ:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jV != 0 {
		goto gR
	}
	ta = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jW = ta - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jW
	ex = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(tb+jW<<2)))
	if uint32(ex) <= uint32(be) {
		goto aM
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = ex - be
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jX - bf
	ey = 1
	ez = (jX - ey) & 15
	if bf&ey == 0 {
		eA = bf
		eB = ez
		goto aN
	}
	jY = 1
	jZ = bf - jY
	if ez != 0 {
		eA = jZ
		eB = ez - jY
		goto aN
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	td = *(*int32)(unsafe.Add(a, uint32(tc)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = td
	eA = jZ
	eB = 15
aN:
	if ex == be+ey {
		goto aM
	}
	eC = eB
	j0 = eA
gS:
	if eC == 0 {
		goto gT
	}
	eD = eC - 1
gU:
	if eD != 0 {
		goto gV
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	th = *(*int32)(unsafe.Add(a, uint32(tg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = th
	j1 = 15
gW:
	j2 = j0 - 2
	if j2 != 0 {
		eC = j1
		j0 = j2
		goto gS
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	goto aL
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jV - 1
	goto aL
gT:
	te = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(te)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tf
	eD = 15
	goto gU
gV:
	j1 = eD - 1
	goto gW
dW:
	j3 = jw + 1
	tk = *(*int32)(unsafe.Add(a, uint32(p)))
	if tk <= j3 {
		goto Q
	}
	jw = j3
	goto dR
dX:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j4 != 0 {
		goto gX
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j5 = tl - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j5
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(tm+j5<<2)))
	if uint32(eE) <= uint32(bg) {
		goto aO
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = eE - bg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j6 - bh
	eF = 1
	eG = (j6 - eF) & 15
	if bh&eF == 0 {
		eH = bh
		eI = eG
		goto aP
	}
	j7 = 1
	j8 = bh - j7
	if eG != 0 {
		eH = j8
		eI = eG - j7
		goto aP
	}
	tn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	to = *(*int32)(unsafe.Add(a, uint32(tn)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = to
	eH = j8
	eI = 15
aP:
	if eE == bg+eF {
		goto aO
	}
	eJ = eI
	j9 = eH
gY:
	if eJ == 0 {
		goto gZ
	}
	eK = eJ - 1
g0:
	if eK != 0 {
		goto g1
	}
	tr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ts
	ka = 15
g2:
	kb = j9 - 2
	if kb != 0 {
		eJ = ka
		j9 = kb
		goto gY
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	goto R
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j4 - 1
	goto R
gZ:
	tp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tq
	eK = 15
	goto g0
g1:
	ka = eK - 1
	goto g2
gt:
	if uint32(dQ) < 49 {
		dQ = dQ + 1
		goto dN
	}
	goto gu
f6:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if kd != 0 {
		goto g3
	}
	ty = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ke = ty - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ke
	eL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(tz+ke<<2)))
	if uint32(eL) <= uint32(bi) {
		goto aQ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = eL - bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kf - bj
	eM = 1
	eN = (kf - eM) & 15
	if bj&eM == 0 {
		eO = bj
		eP = eN
		goto aR
	}
	kg = 1
	kh = bj - kg
	if eN != 0 {
		eO = kh
		eP = eN - kg
		goto aR
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tB
	eO = kh
	eP = 15
aR:
	if eL == bi+eM {
		goto aQ
	}
	eQ = eP
	ki = eO
g4:
	if eQ == 0 {
		goto g5
	}
	eR = eQ - 1
g6:
	if eR != 0 {
		goto g7
	}
	tE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tF
	kj = 15
g8:
	kk = ki - 2
	if kk != 0 {
		eQ = kj
		ki = kk
		goto g4
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	goto as
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kd - 1
	goto as
g5:
	tC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tD
	eR = 15
	goto g6
g7:
	kj = eR - 1
	goto g8
fh:
	kl = z
	goto fi
fj:
	km = 0
	k0 = base.B2i32(I == km) - base.B2i32(z == km)
	goto fE
g9:
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ky = bm - tN
	if ky != 0 {
		V = ky
		goto i
	}
	eX = 0
	if bm <= eX {
		V = eX
		goto i
	}
	kz = bm<<2 - 4
	eY = kz + bk
	kA = bm + 1
	eZ = bl + kz
ha:
	kB = *(*int32)(unsafe.Add(a, uint32(eZ)))
	kC = *(*int32)(unsafe.Add(a, uint32(eY)))
	if kB == kC {
		goto hb
	}
	if uint32(kC) < uint32(kB) {
		goto hc
	}
	kF = -1
hd:
	V = kF
	goto i
fk:
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if tM&4 == 0 {
		goto g9
	}
	goto fl
fm:
	J = ab
	goto fn
hb:
	kD = 4
	kE = kA - 1
	if 2 <= kE {
		eY = eY - kD
		kA = kE
		eZ = eZ - kD
		goto ha
	}
	V = eX
	goto i
hc:
	kF = 1
	goto hd
fq:
	tO = *(*int32)(unsafe.Add(a, uint32(bl+J<<2)))
	if tO != 0 {
		goto he
	}
	bo = -1
hf:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bo
	kH = bo ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kH
	kI = 1
	e0 = kH&kI | bo&bn
	e1 = J + kI
	goto fr
he:
	bo = 0
	goto hf
ft:
	bq = 0
	goto fu
fv:
	br = 0
	goto fw
fx:
	tR = *(*int32)(unsafe.Add(a, uint32(bk+J<<2)))
	if tR != 0 {
		goto hg
	}
	bs = -1
hh:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bs
	kS = bs ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kS
	e2 = kS | bs&aq
	e3 = J + 1
	goto fy
hg:
	bs = 0
	goto hh
fA:
	bu = 0
	goto fB
fC:
	bv = 0
	goto fD
fF:
	Fn14959(m)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	Fn14960(m, 8980684, 1075, 8582131)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	k1 = 0
	Fn14961(m, 3, 116, k1, k1)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	if b != 0 {
		goto hi
	}
aS:
	w = 0
	goto d
hi:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k2 != 0 {
		goto hj
	}
	tX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k3 = tX - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k3
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(tY+k3<<2)))
	if uint32(e4) <= uint32(bw) {
		goto aT
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = e4 - bw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k4 - bx
	e5 = 1
	e6 = (k4 - e5) & 15
	if bx&e5 == 0 {
		e7 = bx
		e8 = e6
		goto aU
	}
	k5 = 1
	k6 = bx - k5
	if e6 != 0 {
		e7 = k6
		e8 = e6 - k5
		goto aU
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t0
	e7 = k6
	e8 = 15
aU:
	if e4 == bw+e5 {
		goto aT
	}
	e9 = e8
	k7 = e7
hk:
	if e9 == 0 {
		goto hl
	}
	fa = e9 - 1
hm:
	if fa != 0 {
		goto hn
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t4
	k8 = 15
ho:
	k9 = k7 - 2
	if k9 != 0 {
		e9 = k8
		k7 = k9
		goto hk
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	goto aS
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k2 - 1
	goto aS
hl:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t2
	fa = 15
	goto hm
hn:
	k8 = fa - 1
	goto ho
e9:
	la = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if la != 0 {
		goto hp
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lb = t7 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lb
	fb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(t8+lb<<2)))
	if uint32(fb) <= uint32(by) {
		goto aV
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bz = fb - by
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lc - bz
	fc = 1
	fd = (lc - fc) & 15
	if bz&fc == 0 {
		fe = bz
		ff = fd
		goto aW
	}
	ld = 1
	le = bz - ld
	if fd != 0 {
		fe = le
		ff = fd - ld
		goto aW
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ua
	fe = le
	ff = 15
aW:
	if fb == by+fc {
		goto aV
	}
	fg = ff
	lf = fe
hq:
	if fg == 0 {
		goto hr
	}
	fh = fg - 1
hs:
	if fh != 0 {
		goto ht
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ue
	lg = 15
hu:
	lh = lf - 2
	if lh != 0 {
		fg = lg
		lf = lh
		goto hq
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by
	goto ae
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = la - 1
	goto ae
hr:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uc
	fh = 15
	goto hs
ht:
	lg = fh - 1
	goto hu
dY:
	uf = Fn14952(m)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	if uf == 25165940 {
		goto hv
	}
	um = Fn14966(m)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	Fn14960(m, 8976565, 93, 8543124)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	lj = 0
	Fn14961(m, 16, 524291, lj, lj)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	G = c
	goto e
hv:
	uh = Fn14964(m)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	Fn14960(m, 8976565, 88, 8543124)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	li = 0
	Fn14961(m, 16, 110, li, li)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	G = c
	goto e
dZ:
	lk = 0
	goto d0
d1:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if lm != 0 {
		goto hw
	}
	uE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ln = uE - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ln
	fi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	uF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(uF+ln<<2)))
	if uint32(fi) <= uint32(bA) {
		goto aX
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = fi - bA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lo - bB
	fj = 1
	fk = (lo - fj) & 15
	if bB&fj == 0 {
		fl = bB
		fm = fk
		goto aY
	}
	lp = 1
	lq = bB - lp
	if fk != 0 {
		fl = lq
		fm = fk - lp
		goto aY
	}
	uG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uH
	fl = lq
	fm = 15
aY:
	if fi == bA+fj {
		goto aX
	}
	fn = fm
	lr = fl
hx:
	if fn == 0 {
		goto hy
	}
	fo = fn - 1
hz:
	if fo != 0 {
		goto hA
	}
	uK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uL
	ls = 15
hB:
	lt = lr - 2
	if lt != 0 {
		fn = ls
		lr = lt
		goto hx
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	goto T
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lm - 1
	goto T
hy:
	uI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uJ
	fo = 15
	goto hz
hA:
	ls = fo - 1
	goto hB
}
func Fn18534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c8, j, bD, r, A, s, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var u, v, bN, bO, w, bP, bQ, bR, bS, bT, bU, bV, B, bW, h, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, C int32
	var i, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, x, y, D, cu, z, cv, cw, cx, cy, cz, cA, cB int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var E, cC, b, d, e, F, dp, k, G, cD, H, l, I, J, n, K int64
	var L, cE, N, dq, O, cF, P, Q, R, S, T, U, V, cG, W, dr int64
	var X, cH, Y, Z, aa, ab, ac, ad, cI, ae, ds, af, cJ, ag, ah, ai int64
	var aj, ak, al, am, cK, an, cL, ao, ap, aq, ar, as, at, au, cM, av int64
	var cN, aw, ax, ay, az, aA, aB, cO, aC, cP, aD, aE, aF, aG, aH, cQ int64
	var aI, cR, aJ, cS, c, f, g, aK, dt, o, aL, cT, aM, p, aN, aO int64
	var q, aP, aQ, cU, aR, du, aS, cV, aT, aU, aV, aW, aX, aY, aZ, cW int64
	var a0, dv, a1, cX, a2, a3, a4, a5, a6, a7, cY, a8, dw, a9, cZ, ba int64
	var bb, bc, bd, be, bf, bg, c0, bh, c1, bi, bj, bk, bl, bm, bn, bo int64
	var c2, bp, c3, bq, br, bs, bt, bu, bv, c4, bw, c5, bx, by, bz, bA int64
	var bB, c6, bC, c7, dx, dy, dz, dA, dB, dC, dD, dE int64
	c8 = m.G0
	j = c8 - 2048
	m.G0 = j
	bD = 1024
	base.MemoryCopy(m, j+bD, l1, bD)
	r = -1024
	for {
		A = 1024
		s = j + A + r
		bE = s + A
		c9 = *(*int64)(unsafe.Add(a, uint32(bE)))
		t = l0 + r
		da = *(*int64)(unsafe.Add(a, uint32(t+A)))
		*(*int64)(unsafe.Add(a, uint32(bE))) = c9 ^ da
		bF = 1032
		bG = s + bF
		db = *(*int64)(unsafe.Add(a, uint32(bG)))
		dc = *(*int64)(unsafe.Add(a, uint32(t+bF)))
		*(*int64)(unsafe.Add(a, uint32(bG))) = db ^ dc
		bH = 1040
		bI = s + bH
		dd = *(*int64)(unsafe.Add(a, uint32(bI)))
		de = *(*int64)(unsafe.Add(a, uint32(t+bH)))
		*(*int64)(unsafe.Add(a, uint32(bI))) = dd ^ de
		bJ = 1048
		bK = s + bJ
		df = *(*int64)(unsafe.Add(a, uint32(bK)))
		dg = *(*int64)(unsafe.Add(a, uint32(t+bJ)))
		*(*int64)(unsafe.Add(a, uint32(bK))) = df ^ dg
		bL = r + 32
		if bL != 0 {
			r = bL
			continue
		}
		break
		break
	}
	bM = 1024
	base.MemoryCopy(m, j, j+bM, bM)
	if l3 != 0 {
		u = -1024
		for {
			v = u + j
			bN = 1024
			bO = v + bN
			dh = *(*int64)(unsafe.Add(a, uint32(bO)))
			w = u + l2
			di = *(*int64)(unsafe.Add(a, uint32(w+bN)))
			*(*int64)(unsafe.Add(a, uint32(bO))) = dh ^ di
			bP = 1032
			bQ = v + bP
			dj = *(*int64)(unsafe.Add(a, uint32(bQ)))
			dk = *(*int64)(unsafe.Add(a, uint32(w+bP)))
			*(*int64)(unsafe.Add(a, uint32(bQ))) = dj ^ dk
			bR = 1040
			bS = v + bR
			dl = *(*int64)(unsafe.Add(a, uint32(bS)))
			dm = *(*int64)(unsafe.Add(a, uint32(w+bR)))
			*(*int64)(unsafe.Add(a, uint32(bS))) = dl ^ dm
			bT = 1048
			bU = v + bT
			dn = *(*int64)(unsafe.Add(a, uint32(bU)))
			do = *(*int64)(unsafe.Add(a, uint32(w+bT)))
			*(*int64)(unsafe.Add(a, uint32(bU))) = dn ^ do
			bV = u + 32
			if bV != 0 {
				u = bV
				continue
			}
			break
			break
		}
	} else {
	}
	B = 0
	for {
		bW = 1024
		h = j + bW + B
		bX = h + 56
		E = *(*int64)(unsafe.Add(a, uint32(bX)))
		bY = h + 24
		cC = *(*int64)(unsafe.Add(a, uint32(bY)))
		b = 1
		d = 8589934590
		e = 4294967295
		F = E + cC + cC<<(uint(b)%64)&d*(E&e)
		bZ = h + 120
		dp = *(*int64)(unsafe.Add(a, uint32(bZ)))
		k = 32
		G = base.I64_rotl(F^dp, k)
		b0 = h + 88
		cD = *(*int64)(unsafe.Add(a, uint32(b0)))
		H = G + cD + cD<<(uint(b)%64)&d*(G&e)
		l = 40
		I = base.I64_rotl(H^E, l)
		J = I + F + F<<(uint(b)%64)&d*(I&e)
		n = 48
		K = base.I64_rotl(J^G, n)
		b1 = h + 40
		L = *(*int64)(unsafe.Add(a, uint32(b1)))
		b2 = h + 8
		cE = *(*int64)(unsafe.Add(a, uint32(b2)))
		N = L + cE + cE<<(uint(b)%64)&d*(L&e)
		b3 = h + 104
		dq = *(*int64)(unsafe.Add(a, uint32(b3)))
		O = base.I64_rotl(N^dq, k)
		b4 = h + 72
		cF = *(*int64)(unsafe.Add(a, uint32(b4)))
		P = O + cF + cF<<(uint(b)%64)&d*(O&e)
		Q = base.I64_rotl(P^L, l)
		R = Q + N + N<<(uint(b)%64)&d*(Q&e)
		S = base.I64_rotl(R^O, n)
		T = S + P + P<<(uint(b)%64)&d*(S&e)
		U = base.I64_rotl(T^Q, b)
		b5 = h + 32
		V = *(*int64)(unsafe.Add(a, uint32(b5)))
		cG = *(*int64)(unsafe.Add(a, uint32(h)))
		W = V + cG + cG<<(uint(b)%64)&d*(V&e)
		b6 = h + 96
		dr = *(*int64)(unsafe.Add(a, uint32(b6)))
		X = base.I64_rotl(W^dr, k)
		b7 = h - -64
		cH = *(*int64)(unsafe.Add(a, uint32(b7)))
		Y = X + cH + cH<<(uint(b)%64)&d*(X&e)
		Z = base.I64_rotl(Y^V, l)
		aa = Z + W + W<<(uint(b)%64)&d*(Z&e)
		ab = U + aa + aa<<(uint(b)%64)&d*(U&e)
		ac = base.I64_rotl(K^ab, k)
		b8 = h + 48
		ad = *(*int64)(unsafe.Add(a, uint32(b8)))
		b9 = h + 16
		cI = *(*int64)(unsafe.Add(a, uint32(b9)))
		ae = ad + cI + cI<<(uint(b)%64)&d*(ad&e)
		ca = h + 112
		ds = *(*int64)(unsafe.Add(a, uint32(ca)))
		af = base.I64_rotl(ae^ds, k)
		cb = h + 80
		cJ = *(*int64)(unsafe.Add(a, uint32(cb)))
		ag = af + cJ + cJ<<(uint(b)%64)&d*(af&e)
		ah = base.I64_rotl(ag^ad, l)
		ai = ah + ae + ae<<(uint(b)%64)&d*(ah&e)
		aj = base.I64_rotl(ai^af, n)
		ak = aj + ag + ag<<(uint(b)%64)&d*(aj&e)
		al = ac + ak + ak<<(uint(b)%64)&d*(ac&e)
		am = base.I64_rotl(al^U, l)
		cK = am + ab + ab<<(uint(b)%64)&d*(am&e)
		*(*int64)(unsafe.Add(a, uint32(h))) = cK
		an = base.I64_rotl(cK^ac, n)
		*(*int64)(unsafe.Add(a, uint32(bZ))) = an
		cL = an + al + al<<(uint(b)%64)&d*(an&e)
		*(*int64)(unsafe.Add(a, uint32(cb))) = cL
		*(*int64)(unsafe.Add(a, uint32(b1))) = base.I64_rotl(am^cL, b)
		ao = K + H + H<<(uint(b)%64)&d*(K&e)
		ap = base.I64_rotl(ak^ah, b)
		aq = ap + R + R<<(uint(b)%64)&d*(ap&e)
		ar = base.I64_rotl(aa^X, n)
		as = base.I64_rotl(aq^ar, k)
		at = ao + as + as<<(uint(b)%64)&d*(ao&e)
		au = base.I64_rotl(at^ap, l)
		cM = au + aq + aq<<(uint(b)%64)&d*(au&e)
		av = base.I64_rotl(cM^as, n)
		*(*int64)(unsafe.Add(a, uint32(b6))) = av
		*(*int64)(unsafe.Add(a, uint32(b2))) = cM
		cN = av + at + at<<(uint(b)%64)&d*(av&e)
		*(*int64)(unsafe.Add(a, uint32(b0))) = cN
		*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_rotl(cN^au, b)
		aw = base.I64_rotl(ao^I, b)
		ax = aw + ai + ai<<(uint(b)%64)&d*(aw&e)
		ay = base.I64_rotl(ax^S, k)
		az = ar + Y + Y<<(uint(b)%64)&d*(ar&e)
		aA = ay + az + az<<(uint(b)%64)&d*(ay&e)
		aB = base.I64_rotl(aA^aw, l)
		cO = aB + ax + ax<<(uint(b)%64)&d*(aB&e)
		aC = base.I64_rotl(cO^ay, n)
		*(*int64)(unsafe.Add(a, uint32(b3))) = aC
		*(*int64)(unsafe.Add(a, uint32(b9))) = cO
		cP = aC + aA + aA<<(uint(b)%64)&d*(aC&e)
		*(*int64)(unsafe.Add(a, uint32(b7))) = cP
		*(*int64)(unsafe.Add(a, uint32(bX))) = base.I64_rotl(cP^aB, b)
		aD = base.I64_rotl(az^Z, b)
		aE = J + aD + aD<<(uint(b)%64)&d*(J&e)
		aF = base.I64_rotl(aE^aj, k)
		aG = aF + T + T<<(uint(b)%64)&d*(aF&e)
		aH = base.I64_rotl(aG^aD, l)
		cQ = aH + aE + aE<<(uint(b)%64)&d*(aH&e)
		aI = base.I64_rotl(cQ^aF, n)
		*(*int64)(unsafe.Add(a, uint32(ca))) = aI
		*(*int64)(unsafe.Add(a, uint32(bY))) = cQ
		cR = aG + aI + aG<<(uint(b)%64)&d*(aI&e)
		*(*int64)(unsafe.Add(a, uint32(b4))) = cR
		*(*int64)(unsafe.Add(a, uint32(b5))) = base.I64_rotl(aH^cR, b)
		cc = B + 128
		if cc != bW {
			B = cc
			continue
		}
		break
		break
	}
	C = 0
	for {
		i = j + 1024 + C
		cd = i + 392
		aJ = *(*int64)(unsafe.Add(a, uint32(cd)))
		ce = i + 136
		cS = *(*int64)(unsafe.Add(a, uint32(ce)))
		c = 1
		f = 8589934590
		g = 4294967295
		aK = aJ + cS + cS<<(uint(c)%64)&f*(aJ&g)
		cf = i + 904
		dt = *(*int64)(unsafe.Add(a, uint32(cf)))
		o = 32
		aL = base.I64_rotl(aK^dt, o)
		cg = i + 648
		cT = *(*int64)(unsafe.Add(a, uint32(cg)))
		aM = aL + cT + cT<<(uint(c)%64)&f*(aL&g)
		p = 40
		aN = base.I64_rotl(aM^aJ, p)
		aO = aN + aK + aK<<(uint(c)%64)&f*(aN&g)
		q = 48
		aP = base.I64_rotl(aO^aL, q)
		ch = i + 264
		aQ = *(*int64)(unsafe.Add(a, uint32(ch)))
		ci = i + 8
		cU = *(*int64)(unsafe.Add(a, uint32(ci)))
		aR = aQ + cU + cU<<(uint(c)%64)&f*(aQ&g)
		cj = i + 776
		du = *(*int64)(unsafe.Add(a, uint32(cj)))
		aS = base.I64_rotl(aR^du, o)
		ck = i + 520
		cV = *(*int64)(unsafe.Add(a, uint32(ck)))
		aT = aS + cV + cV<<(uint(c)%64)&f*(aS&g)
		aU = base.I64_rotl(aT^aQ, p)
		aV = aU + aR + aR<<(uint(c)%64)&f*(aU&g)
		aW = base.I64_rotl(aV^aS, q)
		aX = aW + aT + aT<<(uint(c)%64)&f*(aW&g)
		aY = base.I64_rotl(aX^aU, c)
		cl = i + 256
		aZ = *(*int64)(unsafe.Add(a, uint32(cl)))
		cW = *(*int64)(unsafe.Add(a, uint32(i)))
		a0 = aZ + cW + cW<<(uint(c)%64)&f*(aZ&g)
		cm = i + 768
		dv = *(*int64)(unsafe.Add(a, uint32(cm)))
		a1 = base.I64_rotl(a0^dv, o)
		cn = i + 512
		cX = *(*int64)(unsafe.Add(a, uint32(cn)))
		a2 = a1 + cX + cX<<(uint(c)%64)&f*(a1&g)
		a3 = base.I64_rotl(a2^aZ, p)
		a4 = a3 + a0 + a0<<(uint(c)%64)&f*(a3&g)
		a5 = aY + a4 + a4<<(uint(c)%64)&f*(aY&g)
		a6 = base.I64_rotl(aP^a5, o)
		co = i + 384
		a7 = *(*int64)(unsafe.Add(a, uint32(co)))
		cp = 128
		cq = i + cp
		cY = *(*int64)(unsafe.Add(a, uint32(cq)))
		a8 = a7 + cY + cY<<(uint(c)%64)&f*(a7&g)
		cr = i + 896
		dw = *(*int64)(unsafe.Add(a, uint32(cr)))
		a9 = base.I64_rotl(a8^dw, o)
		cs = i + 640
		cZ = *(*int64)(unsafe.Add(a, uint32(cs)))
		ba = a9 + cZ + cZ<<(uint(c)%64)&f*(a9&g)
		bb = base.I64_rotl(ba^a7, p)
		bc = bb + a8 + a8<<(uint(c)%64)&f*(bb&g)
		bd = base.I64_rotl(bc^a9, q)
		be = bd + ba + ba<<(uint(c)%64)&f*(bd&g)
		bf = a6 + be + be<<(uint(c)%64)&f*(a6&g)
		bg = base.I64_rotl(bf^aY, p)
		c0 = bg + a5 + a5<<(uint(c)%64)&f*(bg&g)
		*(*int64)(unsafe.Add(a, uint32(i))) = c0
		bh = base.I64_rotl(c0^a6, q)
		*(*int64)(unsafe.Add(a, uint32(cf))) = bh
		c1 = bh + bf + bf<<(uint(c)%64)&f*(bh&g)
		*(*int64)(unsafe.Add(a, uint32(cs))) = c1
		*(*int64)(unsafe.Add(a, uint32(ch))) = base.I64_rotl(bg^c1, c)
		bi = aP + aM + aM<<(uint(c)%64)&f*(aP&g)
		bj = base.I64_rotl(be^bb, c)
		bk = bj + aV + aV<<(uint(c)%64)&f*(bj&g)
		bl = base.I64_rotl(a4^a1, q)
		bm = base.I64_rotl(bk^bl, o)
		bn = bi + bm + bm<<(uint(c)%64)&f*(bi&g)
		bo = base.I64_rotl(bn^bj, p)
		c2 = bo + bk + bk<<(uint(c)%64)&f*(bo&g)
		bp = base.I64_rotl(c2^bm, q)
		*(*int64)(unsafe.Add(a, uint32(cm))) = bp
		*(*int64)(unsafe.Add(a, uint32(ci))) = c2
		c3 = bp + bn + bn<<(uint(c)%64)&f*(bp&g)
		*(*int64)(unsafe.Add(a, uint32(cg))) = c3
		*(*int64)(unsafe.Add(a, uint32(co))) = base.I64_rotl(c3^bo, c)
		bq = base.I64_rotl(bi^aN, c)
		br = bq + bc + bc<<(uint(c)%64)&f*(bq&g)
		bs = base.I64_rotl(br^aW, o)
		bt = bl + a2 + a2<<(uint(c)%64)&f*(bl&g)
		bu = bs + bt + bt<<(uint(c)%64)&f*(bs&g)
		bv = base.I64_rotl(bu^bq, p)
		c4 = bv + br + br<<(uint(c)%64)&f*(bv&g)
		bw = base.I64_rotl(c4^bs, q)
		*(*int64)(unsafe.Add(a, uint32(cj))) = bw
		*(*int64)(unsafe.Add(a, uint32(cq))) = c4
		c5 = bw + bu + bu<<(uint(c)%64)&f*(bw&g)
		*(*int64)(unsafe.Add(a, uint32(cn))) = c5
		*(*int64)(unsafe.Add(a, uint32(cd))) = base.I64_rotl(c5^bv, c)
		bx = base.I64_rotl(bt^a3, c)
		by = aO + bx + bx<<(uint(c)%64)&f*(aO&g)
		bz = base.I64_rotl(by^bd, o)
		bA = bz + aX + aX<<(uint(c)%64)&f*(bz&g)
		bB = base.I64_rotl(bA^bx, p)
		c6 = bB + by + by<<(uint(c)%64)&f*(bB&g)
		bC = base.I64_rotl(c6^bz, q)
		*(*int64)(unsafe.Add(a, uint32(cr))) = bC
		*(*int64)(unsafe.Add(a, uint32(ce))) = c6
		c7 = bA + bC + bA<<(uint(c)%64)&f*(bC&g)
		*(*int64)(unsafe.Add(a, uint32(ck))) = c7
		*(*int64)(unsafe.Add(a, uint32(cl))) = base.I64_rotl(bB^c7, c)
		ct = C + 16
		if ct != cp {
			C = ct
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, l2, j, int32(1024))
	x = -1024
	for {
		y = x + l2
		D = 1024
		cu = y + D
		dx = *(*int64)(unsafe.Add(a, uint32(cu)))
		z = j + D + x
		dy = *(*int64)(unsafe.Add(a, uint32(z+D)))
		*(*int64)(unsafe.Add(a, uint32(cu))) = dx ^ dy
		cv = 1032
		cw = y + cv
		dz = *(*int64)(unsafe.Add(a, uint32(cw)))
		dA = *(*int64)(unsafe.Add(a, uint32(z+cv)))
		*(*int64)(unsafe.Add(a, uint32(cw))) = dz ^ dA
		cx = 1040
		cy = y + cx
		dB = *(*int64)(unsafe.Add(a, uint32(cy)))
		dC = *(*int64)(unsafe.Add(a, uint32(z+cx)))
		*(*int64)(unsafe.Add(a, uint32(cy))) = dB ^ dC
		cz = 1048
		cA = y + cz
		dD = *(*int64)(unsafe.Add(a, uint32(cA)))
		dE = *(*int64)(unsafe.Add(a, uint32(z+cz)))
		*(*int64)(unsafe.Add(a, uint32(cA))) = dD ^ dE
		cB = x + 32
		if cB != 0 {
			x = cB
			continue
		}
		break
		break
	}
	m.G0 = j + 2048
	return
}
func Fn19788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aR, b, K, f, L, H, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, g, d int32
	var h, z, c, e, A, i, B, j, C, k, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, D, E, F, G, N, y, O, I, P, bU, Q, bV, R, bW int32
	var bX, J, S, bY, bZ, b0, b1, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, b2, ad, ae, af, ag, ah, ai, aj int64
	var ak, b3, al, b4, am, b5, an, b6, ao, b7, ap, b8, aq, b9, ar, ca int64
	var as, at, au, av, aw, ax, ay, az, aA, q, r, s, t, u, v, w int64
	var x, l, cb, n, cc, o, cd, p, ce, cf, cg, ch, ci, aB, cj, ck int64
	var cl, cm, cn, co, cp, cq, aC, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, aD, aE, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, aF, aG, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aH, aI, dd, de, df int64
	var dg, dh, di, dj, dk, aJ, dl, dm, dn, do, dp, dq, dr, ds, aK, dt int64
	var du, dv, dw, dx, dy, dz, dA, aL, dB, dC, dD, dE, dF, dG, dH, dI int64
	var aM, dJ, dK, dL, dM, dN, dO, dP, dQ, aN, dR, dS, dT, dU, dV, dW int64
	var dX, dY, aO, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aP, d8, d9, ea int64
	var eb, ec, ed, ee, ef, aQ, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev int64
	aR = m.G0
	b = aR + -64
	K = l1 & 7
	f = l1
	L = l2
	for {
		if K != 0 {
			V = *(*int64)(unsafe.Add(a, uint32(f)+56))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
			W = *(*int64)(unsafe.Add(a, uint32(f)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
			X = *(*int64)(unsafe.Add(a, uint32(f)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
			Y = *(*int64)(unsafe.Add(a, uint32(f)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
			Z = *(*int64)(unsafe.Add(a, uint32(f)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
			aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
			ab = *(*int64)(unsafe.Add(a, uint32(f)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
			ac = *(*int64)(unsafe.Add(a, uint32(l0)))
			b2 = *(*int64)(unsafe.Add(a, uint32(f)))
			*(*int64)(unsafe.Add(a, uint32(b))) = ac ^ b2
			ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad ^ ab
			ae = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ aa
			af = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = af ^ Z
			ag = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag ^ Y
			ah = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah ^ X
			ai = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai ^ W
			aj = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			as = ac
			at = ad
			au = ae
			av = af
			aw = ag
			ax = ah
			ay = ai
			az = aj
			aA = aj ^ V
		} else {
			ak = *(*int64)(unsafe.Add(a, uint32(l0)))
			b3 = *(*int64)(unsafe.Add(a, uint32(f)))
			*(*int64)(unsafe.Add(a, uint32(b))) = ak ^ b3
			al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			b4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = al ^ b4
			am = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			b5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = am ^ b5
			an = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			b6 = *(*int64)(unsafe.Add(a, uint32(f)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = an ^ b6
			ao = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			b7 = *(*int64)(unsafe.Add(a, uint32(f)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao ^ b7
			ap = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			b8 = *(*int64)(unsafe.Add(a, uint32(f)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap ^ b8
			aq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			b9 = *(*int64)(unsafe.Add(a, uint32(f)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq ^ b9
			ar = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			ca = *(*int64)(unsafe.Add(a, uint32(f)+56))
			as = ak
			at = al
			au = am
			av = an
			aw = ao
			ax = ap
			ay = aq
			az = ar
			aA = ar ^ ca
		}
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
		q = as
		r = at
		s = au
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		H = 16384
		for {
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
			aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
			a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
			a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
			a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
			a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
			a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
			ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
			bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
			bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
			bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
			be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
			bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
			bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
			bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
			bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
			bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
			bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
			bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
			bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
			bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
			bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
			br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
			bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
			bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
			bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
			bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
			bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
			by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
			bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
			bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
			bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
			bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
			bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
			bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
			bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
			bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
			bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
			bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
			bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
			bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
			bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
			l = 29
			g = 2040
			d = 3
			cb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			n = 37
			cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			o = 45
			cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			p = 53
			h = 56
			ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			z = base.I32_wrap_i64(t)
			c = 6
			e = 16320
			cf = *(*int64)(unsafe.Add(a, uint32(z<<(uint(c)%32)&e)+uint32(_consts[77])))
			A = base.I32_wrap_i64(s)
			i = 2
			cg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(i)%32))&e)+uint32(_consts[78])))
			B = base.I32_wrap_i64(r)
			j = 10
			ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(j)%32))&e)+uint32(_consts[79])))
			C = base.I32_wrap_i64(q)
			k = 18
			ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(k)%32))&e)+uint32(_consts[80])))
			aB = cb ^ (cc ^ (cd ^ (ce ^ (cf ^ (cg ^ (ch ^ ci))))))
			bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
			cj = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(c)%32))+uint32(_consts[74])))
			bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
			ck = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(c)%32))+uint32(_consts[75])))
			bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
			cl = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(c)%32))+uint32(_consts[76])))
			bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
			cm = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(c)%32))+uint32(_consts[81])))
			bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
			cn = *(*int64)(unsafe.Add(a, uint32(bQ<<(uint(c)%32))+uint32(_consts[77])))
			bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
			co = *(*int64)(unsafe.Add(a, uint32(bR<<(uint(c)%32))+uint32(_consts[78])))
			bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
			cp = *(*int64)(unsafe.Add(a, uint32(bS<<(uint(c)%32))+uint32(_consts[80])))
			bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
			cq = *(*int64)(unsafe.Add(a, uint32(bT<<(uint(c)%32))+uint32(_consts[79])))
			aC = aB ^ (cj ^ (ck ^ (cl ^ (cm ^ (cn ^ (co ^ (cp ^ cq)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
			cr = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(c)%32))+uint32(_consts[80])))
			cs = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(c)%32))+uint32(_consts[74])))
			ct = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(c)%32))+uint32(_consts[75])))
			cu = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(c)%32))+uint32(_consts[76])))
			cv = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(c)%32))+uint32(_consts[81])))
			cw = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(c)%32))+uint32(_consts[77])))
			cx = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(c)%32))+uint32(_consts[79])))
			cy = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(c)%32))+uint32(_consts[78])))
			D = base.I32_wrap_i64(x)
			cz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(k)%32))&e)+uint32(_consts[80])))
			cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			cD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			cE = *(*int64)(unsafe.Add(a, uint32(A<<(uint(c)%32)&e)+uint32(_consts[77])))
			cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(i)%32))&e)+uint32(_consts[78])))
			cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(j)%32))&e)+uint32(_consts[79])))
			aD = cz ^ (cA ^ (cB ^ (cC ^ (cD ^ (cE ^ (cF ^ cG))))))
			aE = cr ^ (cs ^ (ct ^ (cu ^ (cv ^ (cw ^ (cx ^ cy)))))) ^ aD
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
			cH = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(c)%32))+uint32(_consts[79])))
			cI = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(c)%32))+uint32(_consts[80])))
			cJ = *(*int64)(unsafe.Add(a, uint32(by<<(uint(c)%32))+uint32(_consts[74])))
			cK = *(*int64)(unsafe.Add(a, uint32(bz<<(uint(c)%32))+uint32(_consts[75])))
			cL = *(*int64)(unsafe.Add(a, uint32(bA<<(uint(c)%32))+uint32(_consts[76])))
			cM = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(c)%32))+uint32(_consts[81])))
			cN = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(c)%32))+uint32(_consts[78])))
			cO = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(c)%32))+uint32(_consts[77])))
			cP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(j)%32))&e)+uint32(_consts[79])))
			E = base.I32_wrap_i64(w)
			cQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(k)%32))&e)+uint32(_consts[80])))
			cR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			cS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			cT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			cU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			cV = *(*int64)(unsafe.Add(a, uint32(B<<(uint(c)%32)&e)+uint32(_consts[77])))
			cW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32))&e)+uint32(_consts[78])))
			aF = cP ^ (cQ ^ (cR ^ (cS ^ (cT ^ (cU ^ (cV ^ cW))))))
			aG = cH ^ (cI ^ (cJ ^ (cK ^ (cL ^ (cM ^ (cN ^ cO)))))) ^ aF
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
			cX = *(*int64)(unsafe.Add(a, uint32(bo<<(uint(c)%32))+uint32(_consts[77])))
			cY = *(*int64)(unsafe.Add(a, uint32(bp<<(uint(c)%32))+uint32(_consts[78])))
			cZ = *(*int64)(unsafe.Add(a, uint32(bq<<(uint(c)%32))+uint32(_consts[79])))
			c0 = *(*int64)(unsafe.Add(a, uint32(br<<(uint(c)%32))+uint32(_consts[80])))
			c1 = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(c)%32))+uint32(_consts[74])))
			c2 = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(c)%32))+uint32(_consts[75])))
			c3 = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(c)%32))+uint32(_consts[81])))
			c4 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(c)%32))+uint32(_consts[76])))
			c5 = *(*int64)(unsafe.Add(a, uint32(D<<(uint(c)%32)&e)+uint32(_consts[77])))
			c6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32))&e)+uint32(_consts[78])))
			F = base.I32_wrap_i64(v)
			c7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(j)%32))&e)+uint32(_consts[79])))
			G = base.I32_wrap_i64(u)
			c8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(k)%32))&e)+uint32(_consts[80])))
			c9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			da = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			db = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			dc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			aH = c5 ^ (c6 ^ (c7 ^ (c8 ^ (c9 ^ (da ^ (db ^ dc))))))
			aI = cX ^ (cY ^ (cZ ^ (c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))))) ^ aH
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
			dd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			de = *(*int64)(unsafe.Add(a, uint32(E<<(uint(c)%32)&e)+uint32(_consts[77])))
			df = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32))&e)+uint32(_consts[78])))
			dg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&e)+uint32(_consts[79])))
			dh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(k)%32))&e)+uint32(_consts[80])))
			di = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			dj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			dk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			aJ = dd ^ (de ^ (df ^ (dg ^ (dh ^ (di ^ (dj ^ dk))))))
			dl = *(*int64)(unsafe.Add(a, uint32(bg<<(uint(c)%32))+uint32(_consts[81])))
			dm = *(*int64)(unsafe.Add(a, uint32(bh<<(uint(c)%32))+uint32(_consts[77])))
			dn = *(*int64)(unsafe.Add(a, uint32(bi<<(uint(c)%32))+uint32(_consts[78])))
			do = *(*int64)(unsafe.Add(a, uint32(bj<<(uint(c)%32))+uint32(_consts[79])))
			dp = *(*int64)(unsafe.Add(a, uint32(bk<<(uint(c)%32))+uint32(_consts[80])))
			dq = *(*int64)(unsafe.Add(a, uint32(bl<<(uint(c)%32))+uint32(_consts[74])))
			dr = *(*int64)(unsafe.Add(a, uint32(bm<<(uint(c)%32))+uint32(_consts[76])))
			ds = *(*int64)(unsafe.Add(a, uint32(bn<<(uint(c)%32))+uint32(_consts[75])))
			aK = aJ ^ (dl ^ (dm ^ (dn ^ (do ^ (dp ^ (dq ^ (dr ^ ds)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
			dt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			du = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			dv = *(*int64)(unsafe.Add(a, uint32(F<<(uint(c)%32)&e)+uint32(_consts[77])))
			dw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&e)+uint32(_consts[78])))
			dx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(j)%32))&e)+uint32(_consts[79])))
			dy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(k)%32))&e)+uint32(_consts[80])))
			dz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			dA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			aL = dt ^ (du ^ (dv ^ (dw ^ (dx ^ (dy ^ (dz ^ dA))))))
			dB = *(*int64)(unsafe.Add(a, uint32(a8<<(uint(c)%32))+uint32(_consts[76])))
			dC = *(*int64)(unsafe.Add(a, uint32(a9<<(uint(c)%32))+uint32(_consts[81])))
			dD = *(*int64)(unsafe.Add(a, uint32(ba<<(uint(c)%32))+uint32(_consts[77])))
			dE = *(*int64)(unsafe.Add(a, uint32(bb<<(uint(c)%32))+uint32(_consts[78])))
			dF = *(*int64)(unsafe.Add(a, uint32(bc<<(uint(c)%32))+uint32(_consts[79])))
			dG = *(*int64)(unsafe.Add(a, uint32(bd<<(uint(c)%32))+uint32(_consts[80])))
			dH = *(*int64)(unsafe.Add(a, uint32(be<<(uint(c)%32))+uint32(_consts[75])))
			dI = *(*int64)(unsafe.Add(a, uint32(bf<<(uint(c)%32))+uint32(_consts[74])))
			aM = aL ^ (dB ^ (dC ^ (dD ^ (dE ^ (dF ^ (dG ^ (dH ^ dI)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
			dJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			dK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			dL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			dM = *(*int64)(unsafe.Add(a, uint32(G<<(uint(c)%32)&e)+uint32(_consts[77])))
			dN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&e)+uint32(_consts[78])))
			dO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(j)%32))&e)+uint32(_consts[79])))
			dP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(k)%32))&e)+uint32(_consts[80])))
			dQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			aN = dJ ^ (dK ^ (dL ^ (dM ^ (dN ^ (dO ^ (dP ^ dQ))))))
			dR = *(*int64)(unsafe.Add(a, uint32(a0<<(uint(c)%32))+uint32(_consts[75])))
			dS = *(*int64)(unsafe.Add(a, uint32(a1<<(uint(c)%32))+uint32(_consts[76])))
			dT = *(*int64)(unsafe.Add(a, uint32(a2<<(uint(c)%32))+uint32(_consts[81])))
			dU = *(*int64)(unsafe.Add(a, uint32(a3<<(uint(c)%32))+uint32(_consts[77])))
			dV = *(*int64)(unsafe.Add(a, uint32(a4<<(uint(c)%32))+uint32(_consts[78])))
			dW = *(*int64)(unsafe.Add(a, uint32(a5<<(uint(c)%32))+uint32(_consts[79])))
			dX = *(*int64)(unsafe.Add(a, uint32(a6<<(uint(c)%32))+uint32(_consts[74])))
			dY = *(*int64)(unsafe.Add(a, uint32(a7<<(uint(c)%32))+uint32(_consts[80])))
			aO = aN ^ (dR ^ (dS ^ (dT ^ (dU ^ (dV ^ (dW ^ (dX ^ dY)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
			dZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32))&e)+uint32(_consts[78])))
			d0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(j)%32))&e)+uint32(_consts[79])))
			d1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(k)%32))&e)+uint32(_consts[80])))
			d2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[74])))
			d3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[75])))
			d4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[76])))
			d5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[77])))
			d6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
			d7 = *(*int64)(unsafe.Add(a, uint32(C<<(uint(c)%32)&e)+uint32(_consts[77])))
			aP = dZ ^ (d0 ^ (d1 ^ (d2 ^ (d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))))))
			d8 = *(*int64)(unsafe.Add(a, uint32(aS<<(uint(c)%32))+uint32(_consts[78])))
			d9 = *(*int64)(unsafe.Add(a, uint32(aT<<(uint(c)%32))+uint32(_consts[79])))
			ea = *(*int64)(unsafe.Add(a, uint32(aU<<(uint(c)%32))+uint32(_consts[80])))
			eb = *(*int64)(unsafe.Add(a, uint32(aV<<(uint(c)%32))+uint32(_consts[74])))
			ec = *(*int64)(unsafe.Add(a, uint32(aW<<(uint(c)%32))+uint32(_consts[75])))
			ed = *(*int64)(unsafe.Add(a, uint32(aX<<(uint(c)%32))+uint32(_consts[76])))
			ee = *(*int64)(unsafe.Add(a, uint32(aY<<(uint(c)%32))+uint32(_consts[77])))
			ef = *(*int64)(unsafe.Add(a, uint32(aZ<<(uint(c)%32))+uint32(_consts[81])))
			aQ = aP ^ (d8 ^ (d9 ^ (ea ^ (eb ^ (ec ^ (ed ^ (ee ^ ef)))))))
			*(*int64)(unsafe.Add(a, uint32(b))) = aQ
			N = H + 8
			if N != 16464 {
				q = aP
				r = aF
				s = aD
				t = aB
				u = aN
				v = aL
				w = aJ
				x = aH
				H = N
				continue
			}
			break
			break
		}
		if K != 0 {
			y = -64
			for {
				O = l0 + y
				I = -64
				P = O - I
				bU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
				Q = f + y
				bV = int32(*(*uint8)(unsafe.Add(a, uint32(Q-I))))
				R = b + y
				bW = int32(*(*uint8)(unsafe.Add(a, uint32(R-I))))
				bX = bU ^ (bV ^ bW)
				*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bX)
				J = 65
				S = O + J
				bY = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
				bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+J))))
				b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+J))))
				b1 = bY ^ (bZ ^ b0)
				*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b1)
				T = y + 2
				if T != 0 {
					y = T
					continue
				}
				break
				break
			}
		} else {
			eg = *(*int64)(unsafe.Add(a, uint32(f)))
			eh = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = eg ^ eh ^ aQ
			ei = *(*int64)(unsafe.Add(a, uint32(f)+8))
			ej = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei ^ ej ^ aG
			ek = *(*int64)(unsafe.Add(a, uint32(f)+16))
			el = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ek ^ el ^ aE
			em = *(*int64)(unsafe.Add(a, uint32(f)+24))
			en = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = em ^ en ^ aC
			eo = *(*int64)(unsafe.Add(a, uint32(f)+32))
			ep = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eo ^ ep ^ aO
			eq = *(*int64)(unsafe.Add(a, uint32(f)+40))
			er = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eq ^ er ^ aM
			es = *(*int64)(unsafe.Add(a, uint32(f)+48))
			et = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = es ^ et ^ aK
			eu = *(*int64)(unsafe.Add(a, uint32(f)+56))
			ev = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+56)) = eu ^ ev ^ aI
		}
		U = L - 1
		if U != 0 {
			f = f - -64
			L = U
			continue
		}
		break
		break
	}
	return
}
func Fn21368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b1, c, b2, Z, v, b3, b4, b5, aa, b6, ay, b7, b8, L, b9, az int32
	var n, aA, aB, aC, ca, ab, aD, aE, aF, aG, aH, cb, h, aI, ac, ad int32
	var cc, cd, ce, ae, af, cf, aJ, aK, aL, cg, N, ch, ci, cj, O, j int32
	var P, ck, cl, k, cm, d, cn, aM, aN, aO, aP, aQ, co, cp, cq, cr int32
	var aR, cs, ag, aS, aT, ct, cu, cv, cw, cx, cy, cz, cA, A, aU, cB int32
	var cC, l, cD, aV, cE, cF, cG, cH, B, cI, aW, cJ, cK, cL, cM, cN int32
	var cO, C, cP, aX, cQ, cR, cS, cT, cU, aY, cV, i, aZ, cW, a0, cX int32
	var w, cY, a1, cZ, a2, a3, a4, c0, Q, c1, R, D, a5, ah, c2, c3 int32
	var x, a6, S, c4, a7, a8, a9, c5, f, c6, ai, c7, c8, c9, ba, da int32
	var r, bb, bc, db, bd, dc, dd, de, E, be, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, e, dq, bf, dr, ds, dt, du, dv, bg, dw, dx int32
	var dy, dz, dA, dB, bh, dC, aj, dD, F, ak, dE, dF, bi, bj, bk, dG int32
	var T, al, bl, bm, U, bn, am, dH, an, ao, bo, y, dI, dJ, s, dK int32
	var dL, bp, dM, dN, dO, dP, dQ, bq, dR, dS, dT, dU, dV, dW, dX, dY int32
	var V, br, dZ, o, d0, d1, bs, d2, bt, d3, bu, d4, d5, d6, G, bv int32
	var d7, d8, d9, ea, g, eb, bw, ec, ed, ee, ef, eg, bx, eh, ei, ej int32
	var ek, by, el, ap, em, en, eo, ep, eq, H, er, I, es, bz, W, bA int32
	var et, eu, ev, ew, bB, ex, ey, ez, J, bC, p, eA, bD, bE, eB, eC int32
	var eD, eE, bF, eF, eG, eH, eI, bG, eJ, aq, eK, eL, eM, bH, eN, eO int32
	var ar, bI, X, bJ, as, eP, at, au, bK, z, av, eQ, eR, eS, eT, eU int32
	var bL, bM, eV, bN, eW, t, eX, aw, eY, Y, eZ, bO, e0, e1, e2, e3 int32
	var bP, e4, e5, e6, e7, K, bQ, bR, e8, ax, q, e9, bS, fa, fb, fc int32
	var fd, fe, bT, ff, fg, fh, fi, bU, fj, fk, bV, fl, b, fm, bW, bX int32
	var fn, bY, fo, fp, fq, fr, fs, bZ, ft, fu, u int32
	var fv, b0 int64
	_ = e2
	b1 = m.G0
	c = b1 - 160
	m.G0 = c
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if b2&1 == 0 {
		goto H
	}
I:
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(fu)
s:
	u = 0
g:
	m.G0 = c + 160
	return u
H:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = l0 + 4
J:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
c:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	Fn21293(m, l1, b4, 8489142)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		goto t
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if b6&1 != 0 {
		goto t
	}
	ay = Fn21305(m, aa, l1, l2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if ay != 0 {
		b = ay
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b8 != 1 {
		goto s
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b9 == 0 {
		goto K
	}
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aZ == 0 {
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+17)))
	if cW&1 == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1 < uint32(cX) {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if cY == 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if a1 == 0 {
		goto M
	}
	R = w
	D = a1
N:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+455)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(R)+176)))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+172))
	c3 = m.G0
	x = c3 - 16
	m.G0 = x
	a6 = 2
	if a5 == a6 {
		goto O
	}
	S = 1
P:
	if D == 0 {
		goto Q
	}
	switch ah - 4 {
	case 0:
		goto R
	case 1:
		a7 = S
		goto v
	case 2, 3:
		a8 = S
		a9 = 0
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	Fn21447(m, l1, 8681335, x)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	e = 7
h:
	m.G0 = x + 16
	if e != 0 {
		goto S
	}
	if l1 == 0 {
		goto k
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dv&8 == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bg != 0 {
		goto T
	}
U:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if dy <= 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(D)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dz
	Fn21452(m, l1, l0, 8430864, c+80)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 2
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if bh == 0 {
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+17)))
	if dC&1 == 0 {
		goto c
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 2 < uint32(dD) {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+180))
	if ak == 0 {
		goto r
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+440)))
	if dE&2 != 0 {
		goto r
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if dF == 1 {
		goto V
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bj != 0 {
		T = bj
		goto x
	}
	bk = 12
W:
	dG = *(*int32)(unsafe.Add(a, uint32(bk+F)))
	T = dG
x:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+188)))
	if 8 < uint32(bl) {
		goto e
	}
	if int32(1)<<(uint(bl)%32)&268 == 0 {
		goto e
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	U = 0
	if al == U {
		y = U
		goto i
	}
	if 1 < uint32(bm) {
		y = U
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(al+bm<<2)+192))
	if bn == 0 {
		y = U
		goto i
	}
	am = bn
X:
	dH = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ao = base.B2i32(an&10 == 2)
	if an&10 == 2 {
		y = ao
		goto i
	}
	if an&1 != 0 {
		y = ao
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bo != 0 {
		am = bo
		goto X
	}
	y = ao
i:
	if y != 0 {
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+180))
	s = Fn22064(m, l0, l1, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if s != 0 {
		goto Y
	}
	if l1 == 0 {
		goto e
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dQ&8 == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bq != 0 {
		goto Z
	}
aa:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if dT <= 0 {
		goto e
	}
	Fn21452(m, l1, l0, 8390147, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
e:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+188)))
	dY = m.G0
	V = dY - 16
	m.G0 = V
	br = 2
	if ak == 0 {
		g = br
		goto l
	}
	if T == 0 {
		g = br
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[82]))
	o = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, 1, 12)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if o == 0 {
		goto ab
	}
	Fn21688(m, o, ak)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bs = o + 4
	Fn21688(m, bs, T)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+9)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(dX)
	bt = Fn21302(m, V+12, 25518860, o)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if bt == 0 {
		goto ac
	}
	Fn21687(m, o)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn21687(m, bs)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[d9].(func(*base.Module, int32))(m, o)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	g = bt
l:
	m.G0 = V + 16
	if g != 0 {
		goto ad
	}
	if l1 == 0 {
		goto m
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if eg&8 == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bx != 0 {
		goto ae
	}
af:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if ej <= 0 {
		goto m
	}
	Fn21452(m, l1, l0, 8599350, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 3
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if by == 0 {
		goto c
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(by)+17)))
	if el&1 == 0 {
		goto c
	}
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(em) <= 3 {
		goto ag
	}
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(eK) <= 4 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 6
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	bV = 1
	fl = fk | bV
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bV)
	goto s
b:
	if b != 81 {
		u = b
		goto g
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	bW = fm + 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+9)) = uint8(bW)
	bX = bW & 255
	if 5 < uint32(bX) {
		goto ak
	}
	if l1 == 0 {
		goto n
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fn&8 == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bY != 0 {
		goto al
	}
y:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	if fq <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	Fn21452(m, l1, l0, 8820464, c)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
n:
	Fn21294(m, v, l1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ft&1 == bZ {
		goto J
	}
	goto I
a:
	return 0
K:
	az = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if aA != 0 {
		ab = aA
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if aB != 0 {
		ab = aB
		goto z
	}
	if az == 1 {
		goto am
	}
	aC = 12
an:
	ca = *(*int32)(unsafe.Add(a, uint32(n+aC)))
	ab = ca
z:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if aD != 0 {
		h = aD
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if aE != 0 {
		h = aE
		goto o
	}
	if az == 1 {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aG != 0 {
		h = aG
		goto o
	}
	aH = 12
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(aH+n)))
	h = cb
o:
	if h == 0 {
		goto aq
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+180))
	if cc == ac {
		O = aI
		j = ac
		goto p
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+440)))
	if cd&2 != 0 {
		O = aI
		j = ac
		goto p
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+188)))
	if ce == 8 {
		goto ar
	}
	ae = 3
as:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if cf == 1 {
		goto at
	}
	aK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if aK != 0 {
		N = aK
		goto A
	}
	aL = 12
au:
	cg = *(*int32)(unsafe.Add(a, uint32(aL+af)))
	N = cg
A:
	if ae != 5 {
		O = ae
		j = N
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+168))
	if ci == 0 {
		O = 5
		j = N
		goto p
	}
	Fn21447(m, l1, 9044207, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	u = 1
	goto g
am:
	aC = 20
	goto an
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aF != 0 {
		h = aF
		goto o
	}
	aH = 20
	goto ap
aq:
	u = 2
	goto g
p:
	P = O & 255
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	cl = m.G0
	k = cl - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	cm = *(*int32)(unsafe.Add(a, _consts[82]))
	d = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, 1, 96)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if d != 0 {
		goto av
	}
	cB = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[cB].(func(*base.Module, int32))(m, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	l = 27
B:
	m.G0 = k + 16
	if l != 0 {
		goto aw
	}
	if j == 0 {
		goto C
	}
	if P != 5 {
		goto C
	}
	B = 3
	if l1 == 0 {
		i = B
		goto d
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cI&8 == 0 {
		i = B
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aW != 0 {
		goto ax
	}
ay:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if cL <= 0 {
		i = B
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cM
	Fn21452(m, l1, l0, 8430640, c+112)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	i = B
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	goto L
ar:
	ae = 5
	goto as
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if aJ != 0 {
		N = aJ
		goto A
	}
	aL = 20
	goto au
av:
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+936))
	base.MemoryFill(m, d+8, int32(0), int32(80))
	switch P - 3 {
	case 0:
		goto az
	default:
	case 3:
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if j != 0 {
		goto aC
	}
	aQ = 9355702
aD:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aQ
	Fn21447(m, l1, 8558193, k)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aS = 0
	aT = 1
aE:
	ct = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[ct].(func(*base.Module, int32))(m, aS)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	Fn21353(m, d, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[cw].(func(*base.Module, int32))(m, d)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	l = aT
	goto B
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = ag
aG:
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cA
	aU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aU != 0 {
		A = aU
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cy
	l = 0
	goto B
aH:
	Fn21688(m, d+32, ab)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn21688(m, d+36, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(P)
	Fn21688(m, d+40, j)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fv
	*(*uint8)(unsafe.Add(a, uint32(d)+81)) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 25769803777
	aR = Fn21302(m, k+12, 25518424, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aR == 0 {
		goto aF
	}
	aS = ag
	aT = aR
	goto aE
D:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aP
	if aP != 0 {
		goto aH
	}
	goto aB
aA:
	if j != 0 {
		goto aI
	}
	aN = 23796832
aJ:
	aO = aN
	goto D
az:
	if j != 0 {
		goto aK
	}
	aM = 23796816
aL:
	aO = aM
	goto D
aK:
	aM = 23796824
	goto aL
aI:
	aN = 23796840
	goto aJ
aC:
	aQ = 8390092
	goto aD
aw:
	if l1 == 0 {
		b = l
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cD&8 == 0 {
		b = l
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aV != 0 {
		goto aM
	}
aN:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if cG <= 0 {
		b = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l
	Fn21452(m, l1, l0, 8959350, c+144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	b = l
	goto b
aM:
	cE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if cE <= 0 {
		b = l
		goto b
	}
	goto aN
C:
	C = 1
	if l1 == 0 {
		i = C
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cP&8 == 0 {
		i = C
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aX != 0 {
		goto aO
	}
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if cS <= 0 {
		i = C
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cT
	if j != 0 {
		goto aQ
	}
	aY = 8674112
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aY
	Fn21452(m, l1, l0, 8430706, c+128)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	i = C
	goto d
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cJ <= 0 {
		i = B
		goto d
	}
	goto ay
aO:
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if cQ <= 0 {
		i = C
		goto d
	}
	goto aP
aQ:
	aY = 8390214
	goto aR
M:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if cZ == 1 {
		goto aS
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a3 != 0 {
		Q = a3
		goto E
	}
	a4 = 12
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(a4+w)))
	Q = c0
E:
	if Q == 0 {
		goto aU
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = c1
	D = Q
	goto N
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if a2 != 0 {
		Q = a2
		goto E
	}
	a4 = 20
	goto aT
aU:
	u = 2
	goto g
O:
	S = a6
	goto P
Q:
	e = 2
	goto h
w:
	c5 = *(*int32)(unsafe.Add(a, _consts[82]))
	f = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, 1, 56)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if f == 0 {
		goto aV
	}
	ai = f + 36
	Fn21688(m, ai, D)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+53)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(f)+52)) = uint8(a5)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	c9 = c8&254 | a9
	*(*uint8)(unsafe.Add(a, uint32(f)+55)) = uint8(c9)
	ba = f + 40
	Fn21560(m, ba, c2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	r = f + 4
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(r))) = b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1024
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bb
	bc = Fn21302(m, x+12, 25518916, f)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bc == 0 {
		goto aW
	}
	Fn21687(m, ai)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn21558(m, ba)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn21272(m, r)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[do].(func(*base.Module, int32))(m, f)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	e = bc
	goto h
v:
	a8 = a7
	a9 = 1
	goto w
R:
	a7 = S & 253
	goto v
aV:
	e = 27
	goto h
aW:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = bd
aX:
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = de
	be = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if be != 0 {
		E = be
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dc
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	if df&1 == 0 {
		goto aY
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	dj = Fn21981(m, l1, dg, dh, di, a8, 3)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	e = dj
	goto h
aY:
	e = 0
	goto h
S:
	if l1 == 0 {
		b = e
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dq&8 == 0 {
		b = e
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bf != 0 {
		goto aZ
	}
a0:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if dt <= 0 {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = e
	Fn21452(m, l1, l0, 8959465, c+96)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	b = e
	goto b
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if dr <= 0 {
		b = e
		goto b
	}
	goto a0
T:
	dw = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if dw <= 0 {
		goto k
	}
	goto U
V:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bi != 0 {
		T = bi
		goto x
	}
	bk = 20
	goto W
Y:
	if l1 == 0 {
		b = s
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dL&8 == 0 {
		b = s
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bp != 0 {
		goto a1
	}
a2:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	if dO <= 0 {
		b = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s
	Fn21452(m, l1, l0, 8959283, c - -64)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	b = s
	goto b
a1:
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if dM <= 0 {
		b = s
		goto b
	}
	goto a2
Z:
	dR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if dR <= 0 {
		goto e
	}
	goto aa
ab:
	g = 27
	goto l
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = bu
a3:
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(d5)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = d6
	bv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bv != 0 {
		G = bv
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d4
	g = 0
	goto l
ad:
	if l1 == 0 {
		b = g
		goto b
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if eb&8 == 0 {
		b = g
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bw != 0 {
		goto a4
	}
a5:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	if ee <= 0 {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	Fn21452(m, l1, l0, 8959385, c+48)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	b = g
	goto b
a4:
	ec = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ec <= 0 {
		b = g
		goto b
	}
	goto a5
ae:
	eh = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if eh <= 0 {
		goto m
	}
	goto af
ag:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1034)))
	if en&16 == 0 {
		goto q
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if eo == 5 {
		goto a6
	}
	eq = m.G0
	H = eq - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	er = *(*int32)(unsafe.Add(a, _consts[82]))
	I = m.T0[er].(func(*base.Module, int32, int32) int32)(m, 1, 20)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if I == 0 {
		goto a7
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	W = I + 4
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 2048
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	bA = Fn21302(m, H+12, 25518480, I)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if bA != 0 {
		goto a8
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = bB
a9:
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ez
	bC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bC != 0 {
		J = bC
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ex
	p = 0
F:
	m.G0 = H + 16
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	bD = eA & 134217728
	if p != 0 {
		goto ba
	}
	if bD == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bF != 0 {
		goto bb
	}
bc:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if eH <= 0 {
		goto q
	}
	Fn21452(m, l1, l0, 8599400, 0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 4
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+17)))
	if eJ&1 == 0 {
		goto c
	}
	goto ah
a6:
	Fn21447(m, l1, 9126496, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	u = 1
	goto g
a7:
	p = 27
	goto F
a8:
	Fn21905(m, W)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[ev].(func(*base.Module, int32))(m, I)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	p = bA
	goto F
ba:
	if bD == 0 {
		b = p
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bE != 0 {
		goto bd
	}
be:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	if eD <= 0 {
		b = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	Fn21452(m, l1, l0, 8959430, c+32)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b = p
	goto b
bd:
	eB = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if eB <= 0 {
		b = p
		goto b
	}
	goto be
bb:
	eF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if eF <= 0 {
		goto q
	}
	goto bc
ai:
	eL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	switch eL {
	case 0:
		goto f
	case 1:
		goto bf
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bH)+36))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+24)))
	if eO&1 == 0 {
		goto f
	}
	ar = bH
bg:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	X = 0
	if ar == X {
		z = X
		goto j
	}
	if 1 < uint32(bI) {
		z = X
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar+bI<<2)+192))
	if bJ == 0 {
		z = X
		goto j
	}
	as = bJ
bh:
	eP = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	au = base.B2i32(at&10 == 2)
	if at&10 == 2 {
		z = au
		goto j
	}
	if at&1 != 0 {
		z = au
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bK != 0 {
		as = bK
		goto bh
	}
	z = au
j:
	if z != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+440)))
	if eQ&2 != 0 {
		goto bi
	}
	eU = *(*int32)(unsafe.Add(a, uint32(av+12)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if bM != 0 {
		bN = bM
		goto bj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(12+bL)))
	bN = eV
bj:
	eW = m.G0
	t = eW - 96
	m.G0 = t
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = Fn22063(m, t+12, l1, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aw == 0 {
		goto bk
	}
	if Y == 0 {
		ax = aw
		goto G
	}
	bR = aw
bl:
	Fn21294(m, t+12, l1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ax = bR
G:
	m.G0 = t + 96
	q = ax
bm:
	if q != 0 {
		goto bn
	}
	if l1 == 0 {
		goto f
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fe&8 == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bT != 0 {
		goto bo
	}
bp:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	if fh <= 0 {
		goto f
	}
	Fn21452(m, l1, l0, 8674091, 0)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 5
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if bU == 0 {
		goto c
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+17)))
	if fj&1 == 0 {
		goto c
	}
	goto aj
bf:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = eM
	goto bg
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(av)+12))
	eS = Fn22064(m, l0, l1, eR)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	q = eS
	goto bm
bk:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+24))
	e2 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, t+16, 79)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	bP = Fn22051(m, bO+4, eU, bN, eZ+272, t+16)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if bP != 0 {
		bR = bP
		goto bl
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = Y
bq:
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(e6)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e7
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bQ != 0 {
		K = bQ
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e5
	ax = 0
	goto G
bn:
	if l1 == 0 {
		b = q
		goto b
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if e9&8 == 0 {
		b = q
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bS != 0 {
		goto br
	}
bs:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if fc <= 0 {
		b = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	Fn21452(m, l1, l0, 8959498, c+16)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	b = q
	goto b
br:
	fa = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if fa <= 0 {
		b = q
		goto b
	}
	goto bs
bo:
	ff = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if ff <= 0 {
		goto f
	}
	goto bp
ak:
	u = 7
	goto g
al:
	fo = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if fo <= 0 {
		goto n
	}
	goto y
	goto y
}
func Fn22574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, dR, dS, dT, bW, ax, b, bX, bY, bZ, dU, dV, dW, dX, b0, dY int32
	var dZ, d0, d1, ay, d2, e, t, az, aA, aB, aC, d3, K, aD, aE, d4 int32
	var aF, b1, aG, L, N, C, b2, d5, d6, d7, d8, d9, ea, eb, b3, ec int32
	var ed, ee, ef, eg, eh, b4, ei, ej, ek, el, aH, em, u, en, b5, eo int32
	var ep, b6, c, eq, er, es, et, eu, ev, ew, ex, ey, d, n, b7, b8 int32
	var b9, ca, cb, h, ez, eA, eB, eC, O, P, Q, R, cc, S, eD, eE int32
	var o, cd, ce, s, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, eF, cw, eG, aI, ao, aJ, cx, aK, T, U, eH int32
	var V, eI, ap, eJ, aL, eK, W, X, eL, Y, eM, aq, eN, eO, eP, cy int32
	var cz, ar, as, at, au, av, l, aM, p, aN, q, aO, x, aP, y, aQ int32
	var aR, aS, aT, aU, i, aV, j, aW, aX, aY, aw, aZ, a0, a1, D, a2 int32
	var a3, a4, z, a5, E, a6, r, a7, F, a8, Z, a9, aa, ba, ab, bb int32
	var ac, bc, bd, be, bf, eQ, eR, ad, eS, eT, eU, eV, eW, f, k, v int32
	var w, g, bg, ae, eX, eY, eZ, e0, e1, A, G, H, I, J, af, e2 int32
	var cA, bh, bi, cB, cC, cD, bj, cE, cF, cG, cH, bk, ag, e3, cI, bl int32
	var bm, cJ, cK, cL, bn, cM, cN, cO, cP, bo, ah, e4, cQ, bp, bq, cR int32
	var cS, cT, br, cU, cV, cW, cX, bs, ai, e5, cY, cZ, bt, bu, c0, c1 int32
	var c2, bv, c3, c4, c5, c6, bw, aj, e6, c7, bx, by, c8, c9, da, bz int32
	var db, dc, dd, de, bA, ak, e7, bB, bC, df, dg, dh, bD, di, dj, dk int32
	var dl, bE, al, e8, bF, bG, dm, dn, do, bH, dp, dq, dr, ds, bI, am int32
	var e9, bJ, bK, dt, du, dv, bL, dw, dx, dy, dz, bM, an, fa, bN, bO int32
	var dA, dB, dC, bP, dD, dE, dF, dG, bQ, bR, fb, fc, dH, fd, dI, dJ int32
	var fe, dK, dL, dM, bS, bT, bU, bV, dN, ff, fg, dO, fh, dP, dQ, fi int32
	B = 0
	dR = m.G0
	m.G0 = dR - 32
	dS = m.G0
	if dS < B {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bW = dT - 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	b = *(*int32)(unsafe.Add(a, uint32(ax)+92))
B:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bY < bX {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if dU != 0 {
		goto c
	}
	if bX == bY {
		goto C
	}
D:
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	if dZ != 0 {
		goto B
	}
	dQ = 0
E:
	fi = m.G0
	m.G0 = fi + 32
	return dQ
A:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < d1 {
		goto F
	}
G:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dO = fg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dO
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(dO) < uint32(fh) {
		goto H
	}
	dP = 4
I:
	dQ = dP
	goto E
C:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if dX != 0 {
		goto J
	}
	b0 = 2
K:
	if uint32(dW+b0) < uint32(dV) {
		goto c
	}
	goto D
J:
	b0 = 0
	goto K
b:
	return 0
F:
	ay = ax + 96
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	e = d2
	t = B
	az = B
	aA = B
	aB = B
	aC = B
L:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d3 == 0 {
		bS = az
		bT = aA
		bU = aB
		bV = aC
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(K+1) < uint32(bW) {
		goto M
	}
	if uint32(K) < uint32(bW) {
		goto N
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = base.I32_rem_u_s(d4, aF)
	if b1 != 0 {
		goto O
	}
	aG = aF
P:
	L = aG
	N = aF
	C = aG
e:
	if 2 <= uint32(K) {
		goto Q
	}
	if K == 1 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b4 = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eh, b4, L, b4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	aH = ek
f:
	em = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	u = 0
	en = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eo = *(*int32)(unsafe.Add(a, uint32(b5)+108))
	if uint32(eo) < uint32(en) {
		goto S
	}
	b6 = t
T:
	c = em + b6*40
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eq != -1 {
		d = u
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er != -1 {
		d = u
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if es != -1 {
		d = u
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if et != -1 {
		d = u
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eu != -1 {
		d = u
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ev != -1 {
		d = u
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ew != -1 {
		d = u
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ex != -1 {
		d = u
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d = base.B2i32(ey == -1)
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)+76))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+18)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+32)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if d != 0 {
		goto U
	}
	O = az
	P = aA
	Q = aB
	R = aC
V:
	if C <= 0 {
		bS = O
		bT = P
		bU = Q
		bV = R
		goto d
	}
	cc = 2
	S = t << (uint(cc) % 32)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	eE = *(*int32)(unsafe.Add(a, uint32(S+eD)+44))
	o = 8
	cd = h << (uint(o) % 32)
	ce = O << (uint(o) % 32)
	s = 7
	cf = O << (uint(s) % 32)
	cg = P << (uint(o) % 32)
	ch = P << (uint(s) % 32)
	ci = Q << (uint(o) % 32)
	cj = Q << (uint(s) % 32)
	ck = R << (uint(o) % 32)
	cl = R << (uint(s) % 32)
	cm = b7 << (uint(o) % 32)
	cn = b7 << (uint(s) % 32)
	co = b8 << (uint(o) % 32)
	cp = b8 << (uint(s) % 32)
	cq = b9 << (uint(o) % 32)
	cr = b9 << (uint(s) % 32)
	cs = ca << (uint(o) % 32)
	ct = ca << (uint(s) % 32)
	cu = cb << (uint(o) % 32)
	cv = cb << (uint(s) % 32)
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cw = eF * C
	eG = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	aI = b5
	ao = 0
	aJ = eG
W:
	cx = aI + S
	aK = *(*int32)(unsafe.Add(a, uint32(cx)+24))
	T = aK << 7
	U = aH + ao<<2
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	V = T + eH
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ap = eI*C + ao
	if ap <= 0 {
		W = V
		X = V
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U-4)))
	aL = eJ + T
	if ap == 1 {
		W = aL
		X = aL
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(U-8)))
	W = aL
	X = eK + T
g:
	if ap < cw-1 {
		goto X
	}
	Y = V
Y:
	if ap < cw-cc {
		goto Z
	}
	aq = Y
aa:
	eN = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if uint32(eN) < uint32(aK) {
		goto ab
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = eP - 1
	cz = 0
	ar = int32(*(*int16)(unsafe.Add(a, uint32(aq))))
	as = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
	at = int32(*(*int16)(unsafe.Add(a, uint32(V))))
	au = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	av = int32(*(*int16)(unsafe.Add(a, uint32(X))))
	aM = cz
	aN = as
	aO = au
	aP = at
	aQ = ar
	aS = at
	aU = ar
	aV = as
	aW = au
	aY = av
	aZ = aK
	a1 = as
	a2 = at
	a4 = au
	a5 = av
	a6 = ar
	a7 = at
	a8 = av
	a9 = ar
	ba = as
	bb = au
	bc = av
	be = cz
	l = aM
	p = aN
	q = aO
	x = aP
	y = aQ
	aR = aS
	aT = aU
	i = aV
	j = aW
	aX = aY
	aw = aZ
	a0 = a1
	D = a2
	a3 = a4
	z = a5
	E = a6
	r = a7
	F = a8
	Z = a9
	aa = ba
	ab = bb
	ac = bc
	bd = be
ac:
	bf = l + V
	base.MemoryCopy(m, b, bf, int32(128))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+S)+24))
	if eR != aw {
		goto ad
	}
	if uint32(cy) <= uint32(aw) {
		f = a3
		k = aR
		v = aT
		w = aX
		g = a0
		goto h
	}
	ad = 128
	eS = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ad))))
	eT = int32(*(*int16)(unsafe.Add(a, uint32(bf+ad))))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ad))))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ad))))
	eW = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ad))))
	f = eU
	k = eT
	v = eS
	w = eV
	g = eW
h:
	bg = aw + 1
	if uint32(bg) < uint32(cy) {
		goto ae
	}
	A = k
	G = v
	H = w
	I = g
	J = f
af:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto i
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if e2 != 0 {
		goto i
	}
	if d != 0 {
		goto ag
	}
	cA = (A-D)*7 + (r-k)*50
ah:
	bh = cA * h
	if 0 <= bh {
		goto ai
	}
	bj = base.I32_div_u_s(cv-bh, cu)
	cE = -1
	cF = int32(int64(cE<<(uint(af)%32)) ^ int64(cE))
	if bj < cF {
		goto aj
	}
	cG = cF
ak:
	if 0 < af {
		goto al
	}
	cH = bj
am:
	bk = 0 - cH
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bk)
i:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		goto k
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e3 != 0 {
		goto k
	}
	if d != 0 {
		goto an
	}
	cI = (y-z)*7 + (q-p)*50
ao:
	bl = cI * h
	if 0 <= bl {
		goto ap
	}
	bn = base.I32_div_u_s(ct-bl, cs)
	cM = -1
	cN = int32(int64(cM<<(uint(ag)%32)) ^ int64(cM))
	if bn < cN {
		goto aq
	}
	cO = cN
ar:
	if 0 < ag {
		goto as
	}
	cP = bn
at:
	bo = 0 - cP
l:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bo)
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto m
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if e4 != 0 {
		goto m
	}
	if d != 0 {
		goto au
	}
	cQ = x*-24 + (p+q)*13 - (y + z)
av:
	bp = cQ * h
	if 0 <= bp {
		goto aw
	}
	br = base.I32_div_u_s(cr-bp, cq)
	cU = -1
	cV = int32(int64(cU<<(uint(ah)%32)) ^ int64(cU))
	if br < cV {
		goto ax
	}
	cW = cV
ay:
	if 0 < ah {
		goto az
	}
	cX = br
aA:
	bs = 0 - cX
n:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bs)
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai == 0 {
		goto o
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if e5 != 0 {
		goto o
	}
	cY = j - (f + i) + g
	if d != 0 {
		goto aB
	}
	cZ = aa - (ab + F) + E + w - v + cY*10 + J - I
aC:
	bt = cZ * h
	if 0 <= bt {
		goto aD
	}
	bv = base.I32_div_u_s(cp-bt, co)
	c3 = -1
	c4 = int32(int64(c3<<(uint(ai)%32)) ^ int64(c3))
	if bv < c4 {
		goto aE
	}
	c5 = c4
aF:
	if 0 < ai {
		goto aG
	}
	c6 = bv
aH:
	bw = 0 - c6
p:
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(bw)
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj == 0 {
		goto q
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if e6 != 0 {
		goto q
	}
	if d != 0 {
		goto aI
	}
	c7 = x*-24 + (k+r)*13 - (A + D)
aJ:
	bx = c7 * h
	if 0 <= bx {
		goto aK
	}
	bz = base.I32_div_u_s(cn-bx, cm)
	db = -1
	dc = int32(int64(db<<(uint(aj)%32)) ^ int64(db))
	if bz < dc {
		goto aL
	}
	dd = dc
aM:
	if 0 < aj {
		goto aN
	}
	de = bz
aO:
	bA = 0 - de
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bA)
q:
	if d != 0 {
		goto aP
	}
aQ:
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, b, aJ, bd)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	fe = *(*int32)(unsafe.Add(a, uint32(dJ+S)+64))
	if uint32(bg) <= uint32(fe) {
		aM = l + 128
		aN = g
		aO = f
		aP = k
		aQ = v
		aS = A
		aU = G
		aV = p
		aW = q
		aY = H
		aZ = bg
		a1 = I
		a2 = r
		a4 = J
		a5 = w
		a6 = y
		a7 = x
		a8 = z
		a9 = E
		ba = i
		bb = j
		bc = F
		be = dI + bd
		l = aM
		p = aN
		q = aO
		x = aP
		y = aQ
		aR = aS
		aT = aU
		i = aV
		j = aW
		aX = aY
		aw = aZ
		a0 = a1
		D = a2
		a3 = a4
		z = a5
		E = a6
		r = a7
		F = a8
		Z = a9
		aa = ba
		ab = bb
		ac = bc
		bd = be
		goto ac
	}
	dK = dI
	dL = dJ
aR:
	dM = ao + 1
	if dM != C {
		aI = dL
		ao = dM
		aJ = aJ + dK<<2
		goto W
	}
	bS = O
	bT = P
	bU = Q
	bV = R
d:
	dN = t + 1
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dN < ff {
		e = e + 84
		t = dN
		az = bS
		aA = bT
		aB = bU
		aC = bV
		goto L
	}
	goto G
M:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aD * 3
	N = aD
	C = aD
	goto e
N:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aE << 1
	N = aE
	C = aE
	goto e
O:
	aG = b1
	goto P
Q:
	b2 = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(ay+t<<(uint(b2)%32))))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+32))
	d8 = m.T0[d7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d5, N*(K-b2), N<<1+L, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = d8 + ea<<3
	goto f
R:
	eb = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b3 = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+32))
	ee = m.T0[ed].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eb, b3, L+N, b3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = ee + eg<<2
	goto f
S:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b6 = ep + t
	goto T
U:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+20)))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+48)))
	O = eC
	P = ez
	Q = eA
	R = eB
	goto V
X:
	eL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Y = eL + T
	goto Y
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aq = eM + T
	goto aa
ab:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dK = eO
	dL = aI
	goto aR
ad:
	f = a3
	k = aR
	v = aT
	w = aX
	g = a0
	goto h
ae:
	ae = 256
	eX = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ae))))
	eY = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ae))))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ae))))
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ae))))
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(bf+ae))))
	A = e1
	G = eX
	H = e0
	I = eY
	J = eZ
	goto af
ag:
	cA = w - (ac + F + Z + E) + v + (r-k)*38 + (j+i-(g+f))*13 + H + G + (J-(D+ab+aa)+A+I)*3
	goto ah
ai:
	bi = base.I32_div_u_s(bh+cv, cu)
	if af <= 0 {
		bk = bi
		goto j
	}
	cB = -1
	cC = int32(int64(cB<<(uint(af)%32)) ^ int64(cB))
	if bi < cC {
		goto aS
	}
	cD = cC
aT:
	bk = cD
	goto j
aS:
	cD = bi
	goto aT
aj:
	cG = bj
	goto ak
al:
	cH = cG
	goto am
an:
	cI = aa - (ab + ac) + Z + (q-p)*38 + (f+j-(g+i))*13 + (y+E-(z+F+w)+v)*3 - (H + J) + I + G
	goto ao
ap:
	bm = base.I32_div_u_s(bl+ct, cs)
	if ag <= 0 {
		bo = bm
		goto l
	}
	cJ = -1
	cK = int32(int64(cJ<<(uint(ag)%32)) ^ int64(cJ))
	if bm < cK {
		goto aU
	}
	cL = cK
aV:
	bo = cL
	goto l
aU:
	cL = bm
	goto aV
aq:
	cO = bn
	goto ar
as:
	cP = cO
	goto at
au:
	cQ = x*-14 + z + (p+q)*7 + y + (k+r)*-5 + (j+i+f+g)<<1
	goto av
aw:
	bq = base.I32_div_u_s(bp+cr, cq)
	if ah <= 0 {
		bs = bq
		goto n
	}
	cR = -1
	cS = int32(int64(cR<<(uint(ah)%32)) ^ int64(cR))
	if bq < cS {
		goto aW
	}
	cT = cS
aX:
	bs = cT
	goto n
aW:
	cT = bq
	goto aX
ax:
	cW = br
	goto ay
az:
	cX = cW
	goto aA
aB:
	cZ = Z - ac + cY*9 + H - G
	goto aC
aD:
	bu = base.I32_div_u_s(bt+cp, co)
	if ai <= 0 {
		bw = bu
		goto p
	}
	c0 = -1
	c1 = int32(int64(c0<<(uint(ai)%32)) ^ int64(c0))
	if bu < c1 {
		goto aY
	}
	c2 = c1
aZ:
	bw = c2
	goto p
aY:
	c2 = bu
	goto aZ
aE:
	c5 = bv
	goto aF
aG:
	c6 = c5
	goto aH
aI:
	c7 = x*-14 + D + (p+q)*-5 + (k+r)*7 + (j+i+f+g)<<1 + A
	goto aJ
aK:
	by = base.I32_div_u_s(bx+cn, cm)
	if aj <= 0 {
		bA = by
		goto r
	}
	c8 = -1
	c9 = int32(int64(c8<<(uint(aj)%32)) ^ int64(c8))
	if by < c9 {
		goto a0
	}
	da = c9
a1:
	bA = da
	goto r
a0:
	da = by
	goto a1
aL:
	dd = bz
	goto aM
aN:
	de = dd
	goto aO
aP:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak == 0 {
		goto s
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if e7 != 0 {
		goto s
	}
	bB = (j + i - (g + f) + (r-k)<<1) * h
	if 0 <= bB {
		goto a2
	}
	bD = base.I32_div_u_s(cl-bB, ck)
	di = -1
	dj = int32(int64(di<<(uint(ak)%32)) ^ int64(di))
	if bD < dj {
		goto a3
	}
	dk = dj
a4:
	if 0 < ak {
		goto a5
	}
	dl = bD
a6:
	bE = 0 - dl
t:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bE)
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if al == 0 {
		goto u
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if e8 != 0 {
		goto u
	}
	bF = (j - i + (p-q)*3 + f - g) * h
	if 0 <= bF {
		goto a7
	}
	bH = base.I32_div_u_s(cj-bF, ci)
	dp = -1
	dq = int32(int64(dp<<(uint(al)%32)) ^ int64(dp))
	if bH < dq {
		goto a8
	}
	dr = dq
a9:
	if 0 < al {
		goto ba
	}
	ds = bH
bb:
	bI = 0 - ds
v:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bI)
u:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if am == 0 {
		goto w
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if e9 != 0 {
		goto w
	}
	bJ = (j + i - (g + f) + (k-r)*3) * h
	if 0 <= bJ {
		goto bc
	}
	bL = base.I32_div_u_s(ch-bJ, cg)
	dw = -1
	dx = int32(int64(dw<<(uint(am)%32)) ^ int64(dw))
	if bL < dx {
		goto bd
	}
	dy = dx
be:
	if 0 < am {
		goto bf
	}
	dz = bL
bg:
	bM = 0 - dz
x:
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bM)
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if an == 0 {
		goto y
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if fa != 0 {
		goto y
	}
	bN = (j - i + (q-p)<<1 + f - g) * h
	if 0 <= bN {
		goto bh
	}
	bP = base.I32_div_u_s(cf-bN, ce)
	dD = -1
	dE = int32(int64(dD<<(uint(an)%32)) ^ int64(dD))
	if bP < dE {
		goto bi
	}
	dF = dE
bj:
	if 0 < an {
		goto bk
	}
	dG = bP
bl:
	bQ = 0 - dG
z:
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bQ)
y:
	bR = x*152 + (q+r+p+k)*42 - ((D+(y+z)+A)<<3 + (Z+ac+H+G)<<1) + (j+i+f+g-(aa+ab+E+(w+F)+v+J+I))*6
	if 0 <= bR*h {
		goto bm
	}
	fc = base.I32_div_u_s((128-bR)*h, cd)
	dH = 0 - fc
bn:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dH)
	goto aQ
a2:
	bC = base.I32_div_u_s(bB+cl, ck)
	if ak <= 0 {
		bE = bC
		goto t
	}
	df = -1
	dg = int32(int64(df<<(uint(ak)%32)) ^ int64(df))
	if bC < dg {
		goto bo
	}
	dh = dg
bp:
	bE = dh
	goto t
bo:
	dh = bC
	goto bp
a3:
	dk = bD
	goto a4
a5:
	dl = dk
	goto a6
a7:
	bG = base.I32_div_u_s(bF+cj, ci)
	if al <= 0 {
		bI = bG
		goto v
	}
	dm = -1
	dn = int32(int64(dm<<(uint(al)%32)) ^ int64(dm))
	if bG < dn {
		goto bq
	}
	do = dn
br:
	bI = do
	goto v
bq:
	do = bG
	goto br
a8:
	dr = bH
	goto a9
ba:
	ds = dr
	goto bb
bc:
	bK = base.I32_div_u_s(bJ+ch, cg)
	if am <= 0 {
		bM = bK
		goto x
	}
	dt = -1
	du = int32(int64(dt<<(uint(am)%32)) ^ int64(dt))
	if bK < du {
		goto bs
	}
	dv = du
bt:
	bM = dv
	goto x
bs:
	dv = bK
	goto bt
bd:
	dy = bL
	goto be
bf:
	dz = dy
	goto bg
bh:
	bO = base.I32_div_u_s(bN+cf, ce)
	if an <= 0 {
		bQ = bO
		goto z
	}
	dA = -1
	dB = int32(int64(dA<<(uint(an)%32)) ^ int64(dA))
	if bO < dB {
		goto bu
	}
	dC = dB
bv:
	bQ = dC
	goto z
bu:
	dC = bO
	goto bv
bi:
	dF = bP
	goto bj
bk:
	dG = dF
	goto bl
bm:
	fb = base.I32_div_u_s((bR+128)*h, cd)
	dH = fb
	goto bn
H:
	dP = 3
	goto I
}
func Fn22578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, dR, dS, dT, bW, ax, b, bX, bY, bZ, dU, dV, dW, dX, b0, dY int32
	var dZ, d0, d1, ay, d2, e, t, az, aA, aB, aC, d3, K, aD, aE, d4 int32
	var aF, b1, aG, L, N, C, b2, d5, d6, d7, d8, d9, ea, eb, b3, ec int32
	var ed, ee, ef, eg, eh, b4, ei, ej, ek, el, aH, em, u, en, b5, eo int32
	var ep, b6, c, eq, er, es, et, eu, ev, ew, ex, ey, d, n, b7, b8 int32
	var b9, ca, cb, h, ez, eA, eB, eC, O, P, Q, R, cc, S, eD, eE int32
	var o, cd, ce, s, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, eF, cw, eG, aI, ao, aJ, cx, aK, T, U, eH int32
	var V, eI, ap, eJ, aL, eK, W, X, eL, Y, eM, aq, eN, eO, eP, cy int32
	var cz, ar, as, at, au, av, l, aM, p, aN, q, aO, x, aP, y, aQ int32
	var aR, aS, aT, aU, i, aV, j, aW, aX, aY, aw, aZ, a0, a1, D, a2 int32
	var a3, a4, z, a5, E, a6, r, a7, F, a8, Z, a9, aa, ba, ab, bb int32
	var ac, bc, bd, be, bf, eQ, eR, ad, eS, eT, eU, eV, eW, f, k, v int32
	var w, g, bg, ae, eX, eY, eZ, e0, e1, A, G, H, I, J, af, e2 int32
	var cA, bh, bi, cB, cC, cD, bj, cE, cF, cG, cH, bk, ag, e3, cI, bl int32
	var bm, cJ, cK, cL, bn, cM, cN, cO, cP, bo, ah, e4, cQ, bp, bq, cR int32
	var cS, cT, br, cU, cV, cW, cX, bs, ai, e5, cY, cZ, bt, bu, c0, c1 int32
	var c2, bv, c3, c4, c5, c6, bw, aj, e6, c7, bx, by, c8, c9, da, bz int32
	var db, dc, dd, de, bA, ak, e7, bB, bC, df, dg, dh, bD, di, dj, dk int32
	var dl, bE, al, e8, bF, bG, dm, dn, do, bH, dp, dq, dr, ds, bI, am int32
	var e9, bJ, bK, dt, du, dv, bL, dw, dx, dy, dz, bM, an, fa, bN, bO int32
	var dA, dB, dC, bP, dD, dE, dF, dG, bQ, bR, fb, fc, dH, fd, dI, dJ int32
	var fe, dK, dL, dM, bS, bT, bU, bV, dN, ff, fg, dO, fh, dP, dQ, fi int32
	B = 0
	dR = m.G0
	m.G0 = dR - 32
	dS = m.G0
	if dS < B {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bW = dT - 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	b = *(*int32)(unsafe.Add(a, uint32(ax)+92))
B:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bY < bX {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if dU != 0 {
		goto c
	}
	if bX == bY {
		goto C
	}
D:
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	if dZ != 0 {
		goto B
	}
	dQ = 0
E:
	fi = m.G0
	m.G0 = fi + 32
	return dQ
A:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < d1 {
		goto F
	}
G:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dO = fg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dO
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(dO) < uint32(fh) {
		goto H
	}
	dP = 4
I:
	dQ = dP
	goto E
C:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if dX != 0 {
		goto J
	}
	b0 = 2
K:
	if uint32(dW+b0) < uint32(dV) {
		goto c
	}
	goto D
J:
	b0 = 0
	goto K
b:
	return 0
F:
	ay = ax + 96
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	e = d2
	t = B
	az = B
	aA = B
	aB = B
	aC = B
L:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d3 == 0 {
		bS = az
		bT = aA
		bU = aB
		bV = aC
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(K+1) < uint32(bW) {
		goto M
	}
	if uint32(K) < uint32(bW) {
		goto N
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = base.I32_rem_u_s(d4, aF)
	if b1 != 0 {
		goto O
	}
	aG = aF
P:
	L = aG
	N = aF
	C = aG
e:
	if 2 <= uint32(K) {
		goto Q
	}
	if K == 1 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b4 = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eh, b4, L, b4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	aH = ek
f:
	em = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	u = 0
	en = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eo = *(*int32)(unsafe.Add(a, uint32(b5)+108))
	if uint32(eo) < uint32(en) {
		goto S
	}
	b6 = t
T:
	c = em + b6*40
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eq != -1 {
		d = u
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er != -1 {
		d = u
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if es != -1 {
		d = u
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if et != -1 {
		d = u
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eu != -1 {
		d = u
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ev != -1 {
		d = u
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ew != -1 {
		d = u
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ex != -1 {
		d = u
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d = base.B2i32(ey == -1)
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)+76))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+18)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+32)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if d != 0 {
		goto U
	}
	O = az
	P = aA
	Q = aB
	R = aC
V:
	if C <= 0 {
		bS = O
		bT = P
		bU = Q
		bV = R
		goto d
	}
	cc = 2
	S = t << (uint(cc) % 32)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	eE = *(*int32)(unsafe.Add(a, uint32(S+eD)+4))
	o = 8
	cd = h << (uint(o) % 32)
	ce = O << (uint(o) % 32)
	s = 7
	cf = O << (uint(s) % 32)
	cg = P << (uint(o) % 32)
	ch = P << (uint(s) % 32)
	ci = Q << (uint(o) % 32)
	cj = Q << (uint(s) % 32)
	ck = R << (uint(o) % 32)
	cl = R << (uint(s) % 32)
	cm = b7 << (uint(o) % 32)
	cn = b7 << (uint(s) % 32)
	co = b8 << (uint(o) % 32)
	cp = b8 << (uint(s) % 32)
	cq = b9 << (uint(o) % 32)
	cr = b9 << (uint(s) % 32)
	cs = ca << (uint(o) % 32)
	ct = ca << (uint(s) % 32)
	cu = cb << (uint(o) % 32)
	cv = cb << (uint(s) % 32)
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cw = eF * C
	eG = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	aI = b5
	ao = 0
	aJ = eG
W:
	cx = aI + S
	aK = *(*int32)(unsafe.Add(a, uint32(cx)+24))
	T = aK << 7
	U = aH + ao<<2
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	V = T + eH
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ap = eI*C + ao
	if ap <= 0 {
		W = V
		X = V
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U-4)))
	aL = eJ + T
	if ap == 1 {
		W = aL
		X = aL
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(U-8)))
	W = aL
	X = eK + T
g:
	if ap < cw-1 {
		goto X
	}
	Y = V
Y:
	if ap < cw-cc {
		goto Z
	}
	aq = Y
aa:
	eN = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if uint32(eN) < uint32(aK) {
		goto ab
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = eP - 1
	cz = 0
	ar = int32(*(*int16)(unsafe.Add(a, uint32(aq))))
	as = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
	at = int32(*(*int16)(unsafe.Add(a, uint32(V))))
	au = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	av = int32(*(*int16)(unsafe.Add(a, uint32(X))))
	aM = cz
	aN = as
	aO = au
	aP = at
	aQ = ar
	aS = at
	aU = ar
	aV = as
	aW = au
	aY = av
	aZ = aK
	a1 = as
	a2 = at
	a4 = au
	a5 = av
	a6 = ar
	a7 = at
	a8 = av
	a9 = ar
	ba = as
	bb = au
	bc = av
	be = cz
	l = aM
	p = aN
	q = aO
	x = aP
	y = aQ
	aR = aS
	aT = aU
	i = aV
	j = aW
	aX = aY
	aw = aZ
	a0 = a1
	D = a2
	a3 = a4
	z = a5
	E = a6
	r = a7
	F = a8
	Z = a9
	aa = ba
	ab = bb
	ac = bc
	bd = be
ac:
	bf = l + V
	base.MemoryCopy(m, b, bf, int32(128))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+S)+24))
	if eR != aw {
		goto ad
	}
	if uint32(cy) <= uint32(aw) {
		f = a3
		k = aR
		v = aT
		w = aX
		g = a0
		goto h
	}
	ad = 128
	eS = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ad))))
	eT = int32(*(*int16)(unsafe.Add(a, uint32(bf+ad))))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ad))))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ad))))
	eW = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ad))))
	f = eU
	k = eT
	v = eS
	w = eV
	g = eW
h:
	bg = aw + 1
	if uint32(bg) < uint32(cy) {
		goto ae
	}
	A = k
	G = v
	H = w
	I = g
	J = f
af:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto i
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if e2 != 0 {
		goto i
	}
	if d != 0 {
		goto ag
	}
	cA = (A-D)*7 + (r-k)*50
ah:
	bh = cA * h
	if 0 <= bh {
		goto ai
	}
	bj = base.I32_div_u_s(cv-bh, cu)
	cE = -1
	cF = int32(int64(cE<<(uint(af)%32)) ^ int64(cE))
	if bj < cF {
		goto aj
	}
	cG = cF
ak:
	if 0 < af {
		goto al
	}
	cH = bj
am:
	bk = 0 - cH
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bk)
i:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		goto k
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e3 != 0 {
		goto k
	}
	if d != 0 {
		goto an
	}
	cI = (y-z)*7 + (q-p)*50
ao:
	bl = cI * h
	if 0 <= bl {
		goto ap
	}
	bn = base.I32_div_u_s(ct-bl, cs)
	cM = -1
	cN = int32(int64(cM<<(uint(ag)%32)) ^ int64(cM))
	if bn < cN {
		goto aq
	}
	cO = cN
ar:
	if 0 < ag {
		goto as
	}
	cP = bn
at:
	bo = 0 - cP
l:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bo)
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto m
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if e4 != 0 {
		goto m
	}
	if d != 0 {
		goto au
	}
	cQ = x*-24 + (p+q)*13 - (y + z)
av:
	bp = cQ * h
	if 0 <= bp {
		goto aw
	}
	br = base.I32_div_u_s(cr-bp, cq)
	cU = -1
	cV = int32(int64(cU<<(uint(ah)%32)) ^ int64(cU))
	if br < cV {
		goto ax
	}
	cW = cV
ay:
	if 0 < ah {
		goto az
	}
	cX = br
aA:
	bs = 0 - cX
n:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bs)
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai == 0 {
		goto o
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if e5 != 0 {
		goto o
	}
	cY = j - (f + i) + g
	if d != 0 {
		goto aB
	}
	cZ = aa - (ab + F) + E + w - v + cY*10 + J - I
aC:
	bt = cZ * h
	if 0 <= bt {
		goto aD
	}
	bv = base.I32_div_u_s(cp-bt, co)
	c3 = -1
	c4 = int32(int64(c3<<(uint(ai)%32)) ^ int64(c3))
	if bv < c4 {
		goto aE
	}
	c5 = c4
aF:
	if 0 < ai {
		goto aG
	}
	c6 = bv
aH:
	bw = 0 - c6
p:
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(bw)
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj == 0 {
		goto q
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if e6 != 0 {
		goto q
	}
	if d != 0 {
		goto aI
	}
	c7 = x*-24 + (k+r)*13 - (A + D)
aJ:
	bx = c7 * h
	if 0 <= bx {
		goto aK
	}
	bz = base.I32_div_u_s(cn-bx, cm)
	db = -1
	dc = int32(int64(db<<(uint(aj)%32)) ^ int64(db))
	if bz < dc {
		goto aL
	}
	dd = dc
aM:
	if 0 < aj {
		goto aN
	}
	de = bz
aO:
	bA = 0 - de
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bA)
q:
	if d != 0 {
		goto aP
	}
aQ:
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, b, aJ, bd)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	fe = *(*int32)(unsafe.Add(a, uint32(dJ+S)+64))
	if uint32(bg) <= uint32(fe) {
		aM = l + 128
		aN = g
		aO = f
		aP = k
		aQ = v
		aS = A
		aU = G
		aV = p
		aW = q
		aY = H
		aZ = bg
		a1 = I
		a2 = r
		a4 = J
		a5 = w
		a6 = y
		a7 = x
		a8 = z
		a9 = E
		ba = i
		bb = j
		bc = F
		be = dI + bd
		l = aM
		p = aN
		q = aO
		x = aP
		y = aQ
		aR = aS
		aT = aU
		i = aV
		j = aW
		aX = aY
		aw = aZ
		a0 = a1
		D = a2
		a3 = a4
		z = a5
		E = a6
		r = a7
		F = a8
		Z = a9
		aa = ba
		ab = bb
		ac = bc
		bd = be
		goto ac
	}
	dK = dI
	dL = dJ
aR:
	dM = ao + 1
	if dM != C {
		aI = dL
		ao = dM
		aJ = aJ + dK<<2
		goto W
	}
	bS = O
	bT = P
	bU = Q
	bV = R
d:
	dN = t + 1
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dN < ff {
		e = e + 84
		t = dN
		az = bS
		aA = bT
		aB = bU
		aC = bV
		goto L
	}
	goto G
M:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aD * 3
	N = aD
	C = aD
	goto e
N:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aE << 1
	N = aE
	C = aE
	goto e
O:
	aG = b1
	goto P
Q:
	b2 = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(ay+t<<(uint(b2)%32))))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+32))
	d8 = m.T0[d7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d5, N*(K-b2), N<<1+L, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = d8 + ea<<3
	goto f
R:
	eb = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b3 = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+32))
	ee = m.T0[ed].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eb, b3, L+N, b3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = ee + eg<<2
	goto f
S:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b6 = ep + t
	goto T
U:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+20)))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+48)))
	O = eC
	P = ez
	Q = eA
	R = eB
	goto V
X:
	eL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Y = eL + T
	goto Y
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aq = eM + T
	goto aa
ab:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dK = eO
	dL = aI
	goto aR
ad:
	f = a3
	k = aR
	v = aT
	w = aX
	g = a0
	goto h
ae:
	ae = 256
	eX = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ae))))
	eY = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ae))))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ae))))
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ae))))
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(bf+ae))))
	A = e1
	G = eX
	H = e0
	I = eY
	J = eZ
	goto af
ag:
	cA = w - (ac + F + Z + E) + v + (r-k)*38 + (j+i-(g+f))*13 + H + G + (J-(D+ab+aa)+A+I)*3
	goto ah
ai:
	bi = base.I32_div_u_s(bh+cv, cu)
	if af <= 0 {
		bk = bi
		goto j
	}
	cB = -1
	cC = int32(int64(cB<<(uint(af)%32)) ^ int64(cB))
	if bi < cC {
		goto aS
	}
	cD = cC
aT:
	bk = cD
	goto j
aS:
	cD = bi
	goto aT
aj:
	cG = bj
	goto ak
al:
	cH = cG
	goto am
an:
	cI = aa - (ab + ac) + Z + (q-p)*38 + (f+j-(g+i))*13 + (y+E-(z+F+w)+v)*3 - (H + J) + I + G
	goto ao
ap:
	bm = base.I32_div_u_s(bl+ct, cs)
	if ag <= 0 {
		bo = bm
		goto l
	}
	cJ = -1
	cK = int32(int64(cJ<<(uint(ag)%32)) ^ int64(cJ))
	if bm < cK {
		goto aU
	}
	cL = cK
aV:
	bo = cL
	goto l
aU:
	cL = bm
	goto aV
aq:
	cO = bn
	goto ar
as:
	cP = cO
	goto at
au:
	cQ = x*-14 + z + (p+q)*7 + y + (k+r)*-5 + (j+i+f+g)<<1
	goto av
aw:
	bq = base.I32_div_u_s(bp+cr, cq)
	if ah <= 0 {
		bs = bq
		goto n
	}
	cR = -1
	cS = int32(int64(cR<<(uint(ah)%32)) ^ int64(cR))
	if bq < cS {
		goto aW
	}
	cT = cS
aX:
	bs = cT
	goto n
aW:
	cT = bq
	goto aX
ax:
	cW = br
	goto ay
az:
	cX = cW
	goto aA
aB:
	cZ = Z - ac + cY*9 + H - G
	goto aC
aD:
	bu = base.I32_div_u_s(bt+cp, co)
	if ai <= 0 {
		bw = bu
		goto p
	}
	c0 = -1
	c1 = int32(int64(c0<<(uint(ai)%32)) ^ int64(c0))
	if bu < c1 {
		goto aY
	}
	c2 = c1
aZ:
	bw = c2
	goto p
aY:
	c2 = bu
	goto aZ
aE:
	c5 = bv
	goto aF
aG:
	c6 = c5
	goto aH
aI:
	c7 = x*-14 + D + (p+q)*-5 + (k+r)*7 + (j+i+f+g)<<1 + A
	goto aJ
aK:
	by = base.I32_div_u_s(bx+cn, cm)
	if aj <= 0 {
		bA = by
		goto r
	}
	c8 = -1
	c9 = int32(int64(c8<<(uint(aj)%32)) ^ int64(c8))
	if by < c9 {
		goto a0
	}
	da = c9
a1:
	bA = da
	goto r
a0:
	da = by
	goto a1
aL:
	dd = bz
	goto aM
aN:
	de = dd
	goto aO
aP:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak == 0 {
		goto s
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if e7 != 0 {
		goto s
	}
	bB = (j + i - (g + f) + (r-k)<<1) * h
	if 0 <= bB {
		goto a2
	}
	bD = base.I32_div_u_s(cl-bB, ck)
	di = -1
	dj = int32(int64(di<<(uint(ak)%32)) ^ int64(di))
	if bD < dj {
		goto a3
	}
	dk = dj
a4:
	if 0 < ak {
		goto a5
	}
	dl = bD
a6:
	bE = 0 - dl
t:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bE)
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if al == 0 {
		goto u
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if e8 != 0 {
		goto u
	}
	bF = (j - i + (p-q)*3 + f - g) * h
	if 0 <= bF {
		goto a7
	}
	bH = base.I32_div_u_s(cj-bF, ci)
	dp = -1
	dq = int32(int64(dp<<(uint(al)%32)) ^ int64(dp))
	if bH < dq {
		goto a8
	}
	dr = dq
a9:
	if 0 < al {
		goto ba
	}
	ds = bH
bb:
	bI = 0 - ds
v:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bI)
u:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if am == 0 {
		goto w
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if e9 != 0 {
		goto w
	}
	bJ = (j + i - (g + f) + (k-r)*3) * h
	if 0 <= bJ {
		goto bc
	}
	bL = base.I32_div_u_s(ch-bJ, cg)
	dw = -1
	dx = int32(int64(dw<<(uint(am)%32)) ^ int64(dw))
	if bL < dx {
		goto bd
	}
	dy = dx
be:
	if 0 < am {
		goto bf
	}
	dz = bL
bg:
	bM = 0 - dz
x:
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bM)
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if an == 0 {
		goto y
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if fa != 0 {
		goto y
	}
	bN = (j - i + (q-p)<<1 + f - g) * h
	if 0 <= bN {
		goto bh
	}
	bP = base.I32_div_u_s(cf-bN, ce)
	dD = -1
	dE = int32(int64(dD<<(uint(an)%32)) ^ int64(dD))
	if bP < dE {
		goto bi
	}
	dF = dE
bj:
	if 0 < an {
		goto bk
	}
	dG = bP
bl:
	bQ = 0 - dG
z:
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bQ)
y:
	bR = x*152 + (q+r+p+k)*42 - ((D+(y+z)+A)<<3 + (Z+ac+H+G)<<1) + (j+i+f+g-(aa+ab+E+(w+F)+v+J+I))*6
	if 0 <= bR*h {
		goto bm
	}
	fc = base.I32_div_u_s((128-bR)*h, cd)
	dH = 0 - fc
bn:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dH)
	goto aQ
a2:
	bC = base.I32_div_u_s(bB+cl, ck)
	if ak <= 0 {
		bE = bC
		goto t
	}
	df = -1
	dg = int32(int64(df<<(uint(ak)%32)) ^ int64(df))
	if bC < dg {
		goto bo
	}
	dh = dg
bp:
	bE = dh
	goto t
bo:
	dh = bC
	goto bp
a3:
	dk = bD
	goto a4
a5:
	dl = dk
	goto a6
a7:
	bG = base.I32_div_u_s(bF+cj, ci)
	if al <= 0 {
		bI = bG
		goto v
	}
	dm = -1
	dn = int32(int64(dm<<(uint(al)%32)) ^ int64(dm))
	if bG < dn {
		goto bq
	}
	do = dn
br:
	bI = do
	goto v
bq:
	do = bG
	goto br
a8:
	dr = bH
	goto a9
ba:
	ds = dr
	goto bb
bc:
	bK = base.I32_div_u_s(bJ+ch, cg)
	if am <= 0 {
		bM = bK
		goto x
	}
	dt = -1
	du = int32(int64(dt<<(uint(am)%32)) ^ int64(dt))
	if bK < du {
		goto bs
	}
	dv = du
bt:
	bM = dv
	goto x
bs:
	dv = bK
	goto bt
bd:
	dy = bL
	goto be
bf:
	dz = dy
	goto bg
bh:
	bO = base.I32_div_u_s(bN+cf, ce)
	if an <= 0 {
		bQ = bO
		goto z
	}
	dA = -1
	dB = int32(int64(dA<<(uint(an)%32)) ^ int64(dA))
	if bO < dB {
		goto bu
	}
	dC = dB
bv:
	bQ = dC
	goto z
bu:
	dC = bO
	goto bv
bi:
	dF = bP
	goto bj
bk:
	dG = dF
	goto bl
bm:
	fb = base.I32_div_u_s((bR+128)*h, cd)
	dH = fb
	goto bn
H:
	dP = 3
	goto I
}
func Fn23528(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var kf, xq, j, xr, kg, xs, u, kh, ki, eI, xt, eJ, kj, kk, eK, kl int32
	var km, kn, ko, kp, xu, eL, xv, kq, xw, kr, xx, ks, bW, kt, ku, kv int32
	var xy, ak, xz, eM, eN, z, kw, xA, kx, xB, ky, kz, kA, kB, xC, xD int32
	var bX, kC, xE, bY, al, kD, kE, kF, kG, xF, xG, kH, xH, kI, kJ, xI int32
	var xJ, kK, aT, kL, aU, kM, kN, kO, kP, xK, xL, xM, xN, xO, kQ, xP int32
	var b, xQ, k, kR, i, aV, kS, kT, kU, eO, kV, bZ, eP, A, kW, xR int32
	var xS, kX, b0, eQ, kY, kZ, aW, k0, k1, k2, k3, k4, k5, eR, eS, k6 int32
	var k7, k8, k9, eT, xT, c, b1, la, xU, lb, lc, eU, ld, le, aX, eV int32
	var b2, lf, lg, eW, eX, xV, b3, b4, eY, b5, eZ, lh, e0, o, li, e1 int32
	var lj, aY, lk, ll, lm, e2, ln, lo, lp, ac, lq, e3, f, am, e4, lr int32
	var b6, b7, ls, b8, xW, lt, xX, lu, xY, e5, xZ, lv, lw, lx, b9, ly int32
	var x0, lz, lA, lB, lC, lD, an, e6, ca, cb, cc, lE, lF, lG, cd, lH int32
	var lI, lJ, lK, lL, lM, e7, lN, lO, ce, lP, lQ, cf, cg, ch, e8, lR int32
	var lS, ci, cj, lT, lU, lV, lW, lX, lY, x1, x2, ck, x3, lZ, l6, x4 int32
	var ao, e9, aZ, l7, l8, l9, fa, ma, mb, x5, mc, x6, ap, md, x7, x8 int32
	var cl, me, cm, fb, mf, cn, mg, mh, a0, mi, mj, mk, ml, fc, fd, mm int32
	var mn, mo, mp, fe, mq, co, mr, ff, B, ms, x9, ya, mt, cp, fg, mu int32
	var mv, a1, mw, mx, my, mz, mA, mB, fh, fi, mC, mD, mE, mF, fj, yb int32
	var cq, mG, fk, C, mH, yc, yd, mI, cr, fl, mJ, mK, a2, mL, mM, mN int32
	var mO, mP, mQ, fm, fn, mR, mS, mT, mU, fo, ye, fp, mV, cs, fq, D int32
	var mW, yf, yg, fr, ct, fs, mX, mY, a3, mZ, m0, m1, m2, m3, m4, ft int32
	var fu, m5, m6, m7, m8, fv, yh, fw, m9, cu, fx, E, na, yi, yj, nb int32
	var cv, fy, nc, nd, a4, ne, nf, ng, nh, ni, nj, fz, fA, nk, nl, nm int32
	var nn, fB, yk, no, np, nq, fC, nr, d, cw, ns, yl, nt, nu, fD, nv int32
	var nw, a5, fE, cx, nx, ny, fF, fG, ym, cy, cz, fH, cA, fI, nz, fJ int32
	var p, nA, fK, nB, a6, nC, nD, nE, fL, nF, nG, nH, ad, nI, fM, g int32
	var aq, fN, nJ, cB, cC, nK, cD, yn, nL, yo, nM, yp, fO, yq, nN, nO int32
	var nP, cE, nQ, yr, nR, nS, nT, nU, nV, ar, fP, cF, cG, cH, nW, nX int32
	var nY, cI, nZ, n0, n1, n2, n3, n4, fQ, n5, n6, cJ, n7, n8, cK, cL int32
	var cM, fR, n9, oa, cN, cO, ob, oc, od, oe, of, og, ys, yt, cP, yu int32
	var oh, oi, yv, as, fS, a7, oj, ok, ol, fT, om, on, yw, oo, yx, at int32
	var op, yy, yz, cQ, oq, cR, fU, or, cS, os, ot, a8, ou, ov, ow, ox int32
	var fV, fW, oy, oz, oA, oB, fX, oC, cT, cU, oD, F, oE, yA, yB, oF int32
	var cV, fY, oG, oH, a9, oI, oJ, oK, oL, oM, oN, fZ, f0, oO, oP, oQ int32
	var oR, f1, yC, cW, oS, f2, G, oT, yD, yE, oU, cX, f3, oV, oW, ba int32
	var oX, oY, oZ, o0, o1, o2, f4, f5, o3, o4, o5, o6, f6, yF, cY, o7 int32
	var f7, H, o8, yG, yH, o9, cZ, f8, pa, pb, bb, pc, pd, pe, pf, pg int32
	var ph, f9, ga, pi, pj, pk, pl, gb, yI, gc, pm, gd, pn, e, bc, au int32
	var po, yJ, pp, pq, ge, pr, ps, bd, gf, c0, pt, pu, gg, gh, yK, c1 int32
	var c2, gi, c3, gj, pv, gk, q, pw, gl, px, be, py, pz, pA, gm, pB int32
	var pC, pD, ae, pE, gn, h, av, gp, pF, c4, c5, pG, c6, yL, pH, yM int32
	var pI, yN, gq, yO, pJ, pK, pL, c7, pM, yP, pN, pO, pP, pQ, pR, aw int32
	var gr, c8, c9, da, pS, pT, pU, db, pV, pW, pX, pY, pZ, p0, gs, p1 int32
	var p2, dc, p3, p4, dd, de, df, gt, p5, p6, dg, dh, p7, p8, p9, qa int32
	var qb, qc, yQ, yR, di, yS, qd, qe, yT, ax, gu, bf, qf, qg, qh, gv int32
	var qi, qj, yU, qk, yV, ay, ql, yW, yX, dj, qm, dk, gw, qn, dl, qo int32
	var qp, bg, qq, qr, qs, qt, gx, gy, qu, qv, qw, qx, gz, qy, dm, dn int32
	var qz, yY, az, qA, qB, do, dp, qC, dq, yZ, qD, y0, qE, y1, gA, y2 int32
	var qF, qG, qH, gB, gC, qI, y3, qJ, qK, dr, ds, qL, y4, aA, qM, qN int32
	var dt, du, qO, dv, y5, qP, y6, qQ, y7, gD, y8, qR, qS, qT, gE, gF int32
	var qU, y9, qV, qW, bh, qX, I, gG, bi, qY, qZ, q0, gH, q1, q2, q3 int32
	var q4, gI, q5, dw, gJ, q6, dx, dy, q7, J, q8, za, zb, q9, dz, gK int32
	var ra, rb, bj, rc, rd, re, rf, rg, rh, gL, gM, ri, rj, rk, rl, gN int32
	var zc, dA, rm, gO, K, rn, zd, ze, ro, dB, gP, rp, rq, bk, rr, rs int32
	var rt, ru, rv, rw, gQ, gR, rx, ry, rz, rA, gS, zf, dC, rB, gT, L int32
	var rC, zg, zh, rD, dD, gU, rE, rF, bl, rG, rH, rI, rJ, rK, rL, gV int32
	var gW, rM, rN, rO, rP, gX, zi, dE, rQ, gY, N, rR, zj, zk, rS, dF int32
	var gZ, rT, rU, bm, rV, rW, rX, rY, rZ, r0, g0, g1, r1, r2, r3, r4 int32
	var g2, zl, dG, r5, g3, O, r6, zm, zn, r7, dH, g4, r8, r9, bn, sa int32
	var sb, sc, sd, se, sf, g5, g6, sg, sh, si, sj, g7, zo, dI, sk, g8 int32
	var P, sl, zp, zq, g9, dJ, ha, sm, sn, bo, so, sp, sq, sr, ss, st int32
	var hb, hc, su, sv, sw, sx, hd, zr, he, hf, zs, zt, dK, hg, bp, hh int32
	var sy, hi, sz, hj, bq, aB, sA, br, hk, sB, dL, sC, af, zu, sD, sE int32
	var hl, dM, sF, Q, hm, hn, ho, sG, zv, hp, hq, zw, hr, zx, hs, ht int32
	var hu, sH, hv, sI, sJ, hw, aC, sK, dN, hx, R, hy, bs, sL, sM, sN int32
	var hz, sO, sP, sQ, sR, hA, sS, dO, hB, hC, dP, sT, aD, bt, zy, hD int32
	var hE, hF, aE, hG, hH, sU, hI, zz, bu, zA, bv, sV, hJ, sW, sX, bw int32
	var dQ, hK, S, hL, bx, sY, sZ, s0, hM, s1, s2, s3, s4, hN, s5, dR int32
	var dS, dT, s6, zB, aF, s7, s8, dU, dV, s9, dW, zC, ta, zD, tb, zE int32
	var hO, zF, tc, td, te, hP, hQ, tf, zG, tg, th, dX, hR, T, hS, by int32
	var ti, tj, tk, hT, tl, tm, tn, to, hU, tp, dY, dZ, hV, hW, d0, tq int32
	var aG, bz, zH, hX, hY, hZ, aH, h0, h1, tr, h2, zI, bA, zJ, bB, ts int32
	var h3, tt, tu, aI, tv, h4, d1, tw, d2, zK, tx, zL, h5, d3, ty, aJ int32
	var bC, zM, h6, h7, h8, aK, h9, ia, tz, ib, zN, bD, zO, bE, tA, ic int32
	var tB, tC, U, id, ie, zP, zQ, d4, ig, bF, ih, tD, ii, tE, ij, bG int32
	var aL, tF, bH, ik, tG, d5, tH, ag, zR, tI, tJ, il, d6, tK, V, im int32
	var in, io, tL, zS, ip, iq, zT, ir, zU, is, it, iu, tM, iv, tN, tO int32
	var iw, aM, zV, d7, ix, W, iy, bI, tP, tQ, tR, iz, tS, tT, tU, tV int32
	var iA, tW, d8, d9, iB, X, iC, bJ, tX, tY, tZ, iD, t0, t1, t2, t3 int32
	var iE, t4, ea, eb, iF, Y, iG, bK, t5, t6, t7, iH, t8, t9, ua, ub int32
	var iI, uc, ec, ed, iJ, zW, zX, ee, iK, bL, iL, ud, iM, ue, iN, bM int32
	var aN, uf, bN, iO, ug, ef, uh, ah, zY, ui, uj, iP, eg, uk, Z, iQ int32
	var iR, iS, ul, zZ, iT, iU, z0, iV, z1, iW, iX, iY, um, iZ, un, uo int32
	var i0, aO, z2, i1, i2, z3, z4, z5, up, uq, z6, z7, z8, ur, z9 int32
	var Aa, Ab, eh, bO, us, Ac, ei, ut, uu, uv, i3, uw, ux, i4, ej, uy int64
	var i5, i6, uz, uA, Ad, uB, ek, aP, aQ, i7, uC, i8, ai, uD, uE, uF int64
	var i9, ja, uG, uH, s, uI, uJ, uK, uL, el, uM, uN, uO, uP, uQ, uR int64
	var em, en, jb, jc, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, jd, bP int64
	var t, u2, bQ, u3, u4, eo, je, u5, aR, aj, u6, r, u7, ep, jf, jg int64
	var jh, u8, u9, va, aa, vb, vc, vd, eq, ji, ve, er, ab, l, vf, es int64
	var bR, et, eu, bS, vg, v, vh, Ae, aS, jj, n, vi, vj, jk, vk, w int64
	var jl, ev, vl, bT, ew, jm, vm, vn, Af, vo, Ag, vp, vq, jn, vr, Ah int64
	var vs, jo, vt, jp, vu, Ai, Aj, Ak, Al, jq, vv, Am, An, jr, vw, vx int64
	var ex, Ao, Ap, js, vy, Aq, Ar, As, At, vz, ey, vA, Au, vB, Av, vC int64
	var vD, jt, vE, Aw, vF, ju, jv, vG, x, jw, ez, vH, bU, eA, jx, vI int64
	var vJ, Ax, vK, Ay, vL, vM, jy, vN, Az, vO, jz, vP, jA, vQ, AA, AB int64
	var AC, AD, jB, vR, AE, AF, jC, vS, vT, eB, AG, AH, jD, vU, AI, AJ int64
	var AK, AL, vV, eC, vW, AM, vX, AN, vY, vZ, jE, v0, AO, v1, jF, y int64
	var jG, eD, v2, bV, eE, jH, v3, v4, AP, v5, AQ, v6, v7, jI, v8, AR int64
	var v9, jJ, wa, jK, wb, AS, AT, AU, AV, jL, wc, AW, AX, jM, wd, we int64
	var eF, AY, AZ, jN, wf, A0, A1, A2, A3, wg, eG, wh, A4, wi, A5, wj int64
	var wk, jO, wl, A6, wm, jP, jQ, jR, jS, wn, wo, wp, wq, eH, wr, ws int64
	var jT, jU, wt, wu, wv, jV, jW, ww, wx, wy, A7, wz, wA, A8, wB, wC int64
	var jX, wD, A9, wE, jY, jZ, wF, wG, wH, Ba, wI, wJ, Bb, wK, wL, j0 int64
	var wM, Bc, wN, j1, j2, wO, wP, wQ, Bd, wR, wS, Be, wT, wU, j3, wV int64
	var Bf, wW, j4, j5, wX, wY, wZ, Bg, w0, w1, Bh, w2, w3, j6, w4, Bi int64
	var w5, j7, j8, w6, w7, w8, Bj, w9, xa, Bk, xb, xc, j9, xd, Bl, xe int64
	var ka, kb, xf, xg, xh, Bm, xi, xj, Bn, xk, xl, kc, xm, Bo, xn, kd int64
	var ke, xo int64
	var xp float64
	_, _, _, _ = xt, xH, xQ, zV
	kf = 0
	xq = m.G0
	j = xq - 32
	m.G0 = j
	Aa = int64(uint64(base.I64_reinterpret_f64(l0)) >> 63)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Aa)
	if base.F64_eq(l0, float64(0)) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l1
	Ab = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Ab
	xs = m.G0
	u = xs - 32
	m.G0 = u
	xp = base.F64_abs(l0)
	eh = base.I64_reinterpret_f64(xp)
	bO = eh & 4503599627370495
	us = bO | 4503599627370496
	kh = base.I32_wrap_i64(int64(uint64(eh)>>52))&2047 - 1075
	ki = j + 8
	Ac = *(*int64)(unsafe.Add(a, uint32(ki)))
	ei = eh & 9218868437227405312
	if ei == 0 {
		goto aQ
	}
	eI = kh
	uu = us
aR:
	uv = uu << 11
	xt = base.B2i32(ei == 0)
	if ei == 0 {
		goto aS
	}
	i3 = us
aT:
	uw = 1
	ux = i3 << (uint(uw) % 64)
	if ei == 0 {
		goto aU
	}
	eJ = kh
aV:
	kj = eJ - 1
	kk = kj
	i4 = ux | uw
aW:
	eK = kk - 10
	ej = i4 << 10
	if uint64(i4) < 17592186044416 {
		kk = eK
		i4 = ej
		goto aW
	}
	if 0 <= ej {
		goto aX
	}
	kn = eK
	i6 = ej
aY:
	uz = 0
	ko = base.B2i32(bO == uz) & base.B2i32(eh&9214364837600034816 != uz)
	if ko != 0 {
		goto aZ
	}
	uA = ux
a0:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = kp
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	xu = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-eI), float64(0.30102999566398114))))+347, int32(8))
	eL = xu << 4
	xv = int32(*(*int16)(unsafe.Add(a, uint32(eL)+uint32(_consts[84]))))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = xv
	kq = u + 16
	Ad = *(*int64)(unsafe.Add(a, uint32(eL)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(kq))) = Ad
	xw = int32(*(*int16)(unsafe.Add(a, uint32(eL)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(kq)+8)) = xw
	*(*int32)(unsafe.Add(a, uint32(l4))) = kp
	uB = *(*int64)(unsafe.Add(a, uint32(u)+16))
	ek = 4294967295
	aP = uB & ek
	aQ = 32
	i7 = int64(uint64(i6) >> (uint(aQ) % 64))
	uC = aP * i7
	i8 = int64(uint64(uC) >> (uint(aQ) % 64))
	ai = int64(uint64(uB) >> (uint(aQ) % 64))
	uD = ai * i7
	uE = i6 & ek
	uF = ai * uE
	i9 = int64(uint64(uF) >> (uint(aQ) % 64))
	ja = int64(uint64(uC&ek+int64(uint64(aP*uE)>>(uint(aQ)%64))+uF&ek+2147483648) >> (uint(aQ) % 64))
	uG = i8 + uD + i9 + ja
	if ko != 0 {
		goto a1
	}
	kr = kj
a2:
	uH = (uA - 1) << (uint(base.I64_extend_i32_u(kr-kn)) % 64)
	s = 32
	uI = int64(uint64(uH) >> (uint(s) % 64))
	uJ = aP * uI
	uK = int64(uint64(uJ) >> (uint(s) % 64))
	uL = ai * uI
	el = 4294967295
	uM = uH & el
	uN = ai * uM
	uO = int64(uint64(uN) >> (uint(s) % 64))
	uP = 2147483648
	uQ = int64(uint64(uJ&el+int64(uint64(aP*uM)>>(uint(s)%64))+uN&el+uP) >> (uint(s) % 64))
	uR = uG - (uK + uL + uO + uQ)
	em = uR + 2
	en = 1
	jb = uG + en
	jc = int64(uint64(uv) >> (uint(s) % 64))
	uS = aP * jc
	uT = int64(uint64(uS) >> (uint(s) % 64))
	uU = ai * jc
	uV = 4294965248
	uW = uv & uV
	uX = ai * uW
	uY = int64(uint64(uX) >> (uint(s) % 64))
	uZ = uS & el
	u0 = int64(uint64(aP*uW) >> (uint(s) % 64))
	u1 = uX & uV
	jd = jb - (uT + uU + uY + int64(uint64(uZ+u0+u1+uP)>>(uint(s)%64)))
	xx = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ks = xx + eI
	bP = base.I64_extend_i32_u(-53 - ks)
	t = en << (uint(bP) % 64)
	u2 = t - en
	bQ = jb & u2
	bW = base.I32_wrap_i64(Ac)
	kt = (ks*1233 + 145494) >> 12
	ku = kt + 1
	kv = base.I32_wrap_i64(int64(uint64(jb) >> (uint(bP) % 64)))
	xy = *(*int32)(unsafe.Add(a, uint32(ku<<2)+uint32(_consts[87])))
	if uint32(kv) < uint32(xy) {
		goto a3
	}
	ak = ku
a4:
	if 0 < ak {
		goto a5
	}
	kE = kf
a6:
	kF = ak & (ak >> 31)
	vc = bQ
	kG = kE
	vd = em
	eq = en
a7:
	xF = *(*int32)(unsafe.Add(a, uint32(l4)))
	ji = 10
	ve = vc * ji
	xG = base.I32_wrap_i64(int64(uint64(ve)>>(uint(bP)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(bW+xF))) = uint8(xG)
	kH = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = kH + 1
	er = eq * ji
	ab = vd * ji
	l = ve & u2
	xH = base.B2i32(uint64(ab) <= uint64(l))
	if uint64(ab) <= uint64(l) {
		aU = kG
		goto s
	}
	vf = er * jd
	es = vf + er
	kI = base.B2i32(uint64(ab-l) < uint64(t))
	if uint64(ab-l) < uint64(t) {
		goto a8
	}
	bR = vf - er
	if uint64(bR) <= uint64(l) {
		v = l
		aT = kI
		goto i
	}
	kJ = kH + bW
	et = 0
	eu = l
a9:
	bS = t + eu
	if uint64(bS) < uint64(bR) {
		goto V
	}
	if uint64(eu+(t-bR)) <= uint64(et+(bR-l)) {
		goto V
	}
	v = eu
	aT = 0
i:
	if uint64(es) <= uint64(v) {
		goto W
	}
	if aT != 0 {
		goto W
	}
	kL = 0
	vh = v + t
	if uint64(vh) < uint64(es) {
		aU = kL
		goto s
	}
	if uint64(vh-es) < uint64(es-v) {
		aU = kL
		goto s
	}
W:
	aU = base.B2i32(uint64(eq*20) <= uint64(v)) & base.B2i32(uint64(v) <= uint64(eq*-40+ab))
s:
	kM = kF - 1
	if uint64(ab) <= uint64(l) {
		kF = kM
		vc = l
		kG = aU
		vd = ab
		eq = er
		goto a7
	}
	kN = kM
	kO = aU
ba:
	kP = 0
	if kO == kP {
		kQ = kP
		goto bb
	}
	xK = *(*int32)(unsafe.Add(a, uint32(ki)))
	xL = *(*int32)(unsafe.Add(a, uint32(l4)))
	xM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = xL + (kN - xM)
	xN = *(*int32)(unsafe.Add(a, uint32(l4)))
	xO = 0
	*(*uint8)(unsafe.Add(a, uint32(xK+xN))) = uint8(xO)
	kQ = 1
bb:
	m.G0 = u + 32
	if kQ != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1
	Ae = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = Ae
	xP = m.G0
	b = xP - 2096
	m.G0 = b
	aS = base.I64_reinterpret_f64(xp)
	jj = aS & 4503599627370495
	xQ = base.B2i32(aS&9218868437227405312 == 0)
	if aS&9218868437227405312 == 0 {
		goto bc
	}
	n = jj | 4503599627370496
bd:
	vi = 0
	if aS&9218868437227405312 == 0 {
		goto be
	}
	k = base.I32_wrap_i64(int64(uint64(aS)>>52))&2047 - 1075
bf:
	if n&4503599627370496 == 0 {
		goto bg
	}
	kR = k
bh:
	i = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_add(base.F64_mul(base.F64_convert_i32_s(kR+52), float64(0.30102999566398114)), float64(-1e-10))))
	vj = n & 1
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1572)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	if aV <= k {
		goto bi
	}
	if 0 <= i {
		goto bj
	}
	e = b + 1572
	bc = 0
	au = bc - i
	if au == bc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	pp = 10
	pq = bc
bl:
	ge = au + pq
	pr = 1
	ps = int32(uint32(pp) >> (uint(pr) % 32))
	bd = ps & 32767
	if ps&pr == 0 {
		pp = bd
		pq = ge
		goto bl
	}
	gf = base.I32_clz(bd)
	if 3555 < (32-gf)*au {
		goto j
	}
	c0 = 1
bm:
	if c0 <= au {
		c0 = c0 << 1
		goto bm
	}
	y = base.I64_extend_i32_u(bd)
	pt = c0 >> 2
	if pt == 0 {
		goto bn
	}
	jG = y
	gg = 0
	gh = pt
bo:
	eD = jG * jG
	if au&gh != 0 {
		goto bp
	}
	bV = eD
	c1 = gg
bq:
	c2 = gh >> 1
	if c2 == 0 {
		eE = bV
		gi = c1
		c3 = c2
		goto X
	}
	if uint64(bV) < 4294967296 {
		jG = bV
		gg = c1
		gh = c2
		goto bo
	}
	eE = bV
	gi = c1
	c3 = c2
X:
	if eE != 0 {
		goto br
	}
	q = bc
bs:
	if gi&1 == 0 {
		ae = q
		goto a
	}
	switch bd {
	case 0:
		goto bt
	case 1:
		ae = q
		goto a
	default:
	}
	if q&65535 == 0 {
		goto bu
	}
	gl = base.I32_extend16_s(q)
	if gl <= 0 {
		ae = q
		goto a
	}
	px = b + 1576
	if q&65535 == 1 {
		goto bv
	}
	be = b + 1580
	v4 = 0
	py = 0
bw:
	pz = be - 4
	AP = int64(*(*uint32)(unsafe.Add(a, uint32(pz))))
	v5 = AP*y + v4
	pA = 268435455
	*(*int32)(unsafe.Add(a, uint32(pz))) = base.I32_wrap_i64(v5) & pA
	AQ = int64(*(*uint32)(unsafe.Add(a, uint32(be))))
	v6 = 28
	v7 = AQ*y + int64(uint64(v5)>>(uint(v6)%64))
	*(*int32)(unsafe.Add(a, uint32(be))) = base.I32_wrap_i64(v7) & pA
	jI = int64(uint64(v7) >> (uint(v6) % 64))
	gm = py + 2
	if gl&32766 != gm {
		be = be + 8
		v4 = jI
		py = gm
		goto bw
	}
	if q&1 == 0 {
		jJ = jI
		goto bx
	}
	v8 = jI
	pB = gm
by:
	pC = px + pB<<2
	AR = int64(*(*uint32)(unsafe.Add(a, uint32(pC))))
	v9 = AR*y + v8
	*(*int32)(unsafe.Add(a, uint32(pC))) = base.I32_wrap_i64(v9) & 268435455
	jJ = int64(uint64(v9) >> 28)
bx:
	if jJ == 0 {
		ae = q
		goto a
	}
	if 128 <= uint32(q&65535) {
		goto j
	}
	pD = q + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(pD)
	*(*uint32)(unsafe.Add(a, uint32(px+gl<<2))) = uint32(jJ)
	ae = pD
a:
	if c3 != 0 {
		goto bz
	}
	ay = ae
bA:
	if ay&65535 == 0 {
		goto u
	}
	ql = base.I32_div_s(ge, int32(28))
	yW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	yX = ql + yW
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(yX)
	dj = base.I32_extend16_s(ay)
	if 128 <= dj {
		goto j
	}
	if dj <= 0 {
		goto u
	}
	qm = 28
	dk = ge - ql*qm
	gw = qm - dk
	qn = b + 1576
	dl = 0
	if ay&65535 != 1 {
		goto bB
	}
	qu = dl
	qv = dl
bC:
	qw = qn + qu<<2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = int32(int64(qx<<(uint(dk)%32))+int64(qv)) & 268435455
	gz = int32(uint32(qx) >> (uint(gw) % 32))
bD:
	if gz == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(qn+dj<<2))) = gz
	qy = ay + 1
bE:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(qy)
u:
	dm = b + 24
	dn = b + 1572
	qz = 0
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(dn)+2)))
	*(*uint16)(unsafe.Add(a, uint32(dm)+2)) = uint16(yY)
	az = int32(*(*int16)(unsafe.Add(a, uint32(dn))))
	if az <= qz {
		goto Y
	}
	if 4 <= uint32(az) {
		goto bF
	}
	qG = qz
bG:
	qH = qG<<2 + 4
	gB = dn + qH
	gC = dm + qH
	qI = az & 3
bH:
	y3 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = y3
	qJ = 4
	qK = qI - 1
	if qK != 0 {
		gB = gB + qJ
		gC = gC + qJ
		qI = qK
		goto bH
	}
Y:
	*(*uint16)(unsafe.Add(a, uint32(dm))) = uint16(az)
	dr = b + 540
	ds = b + 1572
	qL = 0
	y4 = int32(*(*uint16)(unsafe.Add(a, uint32(ds)+2)))
	*(*uint16)(unsafe.Add(a, uint32(dr)+2)) = uint16(y4)
	aA = int32(*(*int16)(unsafe.Add(a, uint32(ds))))
	if aA <= qL {
		goto Z
	}
	if 4 <= uint32(aA) {
		goto bI
	}
	qS = qL
bJ:
	qT = qS<<2 + 4
	gE = ds + qT
	gF = dr + qT
	qU = aA & 3
bK:
	y9 = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = y9
	qV = 4
	qW = qU - 1
	if qW != 0 {
		gE = gE + qV
		gF = gF + qV
		qU = qW
		goto bK
	}
Z:
	*(*uint16)(unsafe.Add(a, uint32(dr))) = uint16(aA)
	bh = b + 1572
	qX = 0
	if uint64(n) <= 1 {
		goto bL
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if I == 0 {
		goto b
	}
	if base.I32_extend16_s(I) <= 0 {
		goto b
	}
	gG = base.I32_extend16_s(I)
	jQ = n & 4294967295
	jR = int64(uint64(n)>>28) & 68719476720
	if I == 1 {
		goto bM
	}
	jS = 0
	bi = b + 1580
	qY = qX
bN:
	qZ = bi - 4
	wn = int64(*(*uint32)(unsafe.Add(a, uint32(qZ))))
	wo = 268435455
	wp = jQ*wn + jS&wo
	q0 = 268435455
	*(*int32)(unsafe.Add(a, uint32(qZ))) = base.I32_wrap_i64(wp) & q0
	wq = int64(*(*uint32)(unsafe.Add(a, uint32(bi))))
	eH = 28
	wr = wn*jR + int64(uint64(jS)>>(uint(eH)%64)) + int64(uint64(wp)>>(uint(eH)%64))
	ws = jQ*wq + wr&wo
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.I32_wrap_i64(ws) & q0
	jT = jR*wq + int64(uint64(wr)>>(uint(eH)%64)) + int64(uint64(ws)>>(uint(eH)%64))
	gH = qY + 2
	if gG&32766 != gH {
		jS = jT
		bi = bi + 8
		qY = gH
		goto bN
	}
	if I&1 == 0 {
		jV = jT
		goto bO
	}
	jU = jT
	q1 = gH
bP:
	q2 = b + 1576 + q1<<2
	wt = int64(*(*uint32)(unsafe.Add(a, uint32(q2))))
	wu = jQ*wt + jU&268435455
	*(*int32)(unsafe.Add(a, uint32(q2))) = base.I32_wrap_i64(wu) & 268435455
	wv = 28
	jV = wt*jR + int64(uint64(jU)>>(uint(wv)%64)) + int64(uint64(wu)>>(uint(wv)%64))
bO:
	if jV == 0 {
		goto b
	}
	if uint32(I) <= 127 {
		goto bQ
	}
bR:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = j + 32
	return
aP:
	xr = 48
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(xr)
	kg = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = kg
	*(*int32)(unsafe.Add(a, uint32(l5))) = kg
	goto t
aQ:
	ut = base.I64_clz(bO)
	eI = -1063 - base.I32_wrap_i64(ut)
	uu = bO << (uint(52-(ut^63)) % 64)
	goto aR
aS:
	i3 = bO
	goto aT
aU:
	eJ = -1074
	goto aV
aX:
	kl = eK
	uy = ej
bS:
	km = kl - 1
	i5 = uy << 1
	if 0 <= i5 {
		kl = km
		uy = i5
		goto bS
	}
	kn = km
	i6 = i5
	goto aY
aZ:
	uA = i3 << 2
	goto a0
a1:
	kr = eJ - 2
	goto a2
a3:
	ak = kt
	goto a4
a5:
	u3 = 2
	u4 = 1
	eo = jd + u4
	je = jd - u4
	xz = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[87])))
	u5 = uT + uY + int64(uint64(u0+u1+uZ+2147483648)>>32)
	eM = ak
	eN = kv
	z = xz
	kw = kf
bT:
	xA = *(*int32)(unsafe.Add(a, uint32(l4)))
	kx = base.I32_div_u_s(eN, z)
	xB = kx + 48
	*(*uint8)(unsafe.Add(a, uint32(bW+xA))) = uint8(xB)
	ky = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ky + 1
	kz = eN - kx*z
	aR = base.I64_extend_i32_u(kz) << (uint(bP) % 64)
	aj = aR + bQ
	if uint64(aj) < uint64(em) {
		goto bU
	}
	xE = base.I32_div_u_s(z, int32(10))
	bY = xE
	al = kw
v:
	kD = eM - 1
	if uint64(aj) < uint64(em) {
		kN = kD
		kO = al
		goto ba
	}
	if base.B2i32(eM < 2) == 0 {
		eM = kD
		eN = kz
		z = bY
		kw = al
		goto bT
	}
	kE = al
	goto a6
bU:
	u6 = em - aj
	r = base.I64_extend_i32_u(z) << (uint(bP) % 64)
	kA = base.B2i32(uint64(u6) < uint64(r))
	if uint64(je) <= uint64(aj) {
		bX = kA
		aa = aj
		goto w
	}
	if uint64(u6) < uint64(r) {
		bX = kA
		aa = aj
		goto w
	}
	kB = ky + bW
	u7 = r + bQ
	ep = i9 + i8 + ja + uD
	jf = u7
	jg = r + (u5 + bQ + ai*(jc-i7) - i8 - i9 - ja)
	jh = bQ
bV:
	u8 = jf + aR
	if base.B2i32(uint64(ep+(0-(u5+uU)-aj)) < uint64(jg+aR))&base.B2i32(uint64(je) <= uint64(u8)) != 0 {
		goto bW
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	xD = xC - 1
	*(*uint8)(unsafe.Add(a, uint32(kB))) = uint8(xD)
	u9 = r + jh
	va = ep + (u3 - (uK + uO + uQ + uL) - (u7 + aR))
	if uint64(u8) < uint64(je) {
		goto bX
	}
bY:
	bX = base.B2i32(uint64(va) < uint64(r))
	aa = u9 + aR
w:
	if uint64(eo) <= uint64(aa) {
		goto aa
	}
	if bX != 0 {
		goto aa
	}
	kC = 0
	vb = aa + r
	if uint64(vb) < uint64(eo) {
		bY = z
		al = kC
		goto v
	}
	if uint64(vb-eo) < uint64(eo-aa) {
		bY = z
		al = kC
		goto v
	}
aa:
	bY = z
	al = base.B2i32(uint64(aa) <= uint64(uR-u3)) & base.B2i32(1 < uint64(aa))
	goto v
bW:
	bX = 0
	aa = jh + aR
	goto w
bX:
	if uint64(r) <= uint64(va) {
		ep = ep - r
		jf = r + jf
		jg = r + jg
		jh = u9
		goto bV
	}
	goto bY
a8:
	v = l
	aT = kI
	goto i
bZ:
	v = bS
	aT = kK
	goto i
V:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	xJ = xI - 1
	*(*uint8)(unsafe.Add(a, uint32(kJ))) = uint8(xJ)
	vg = et + (ab - (l + t))
	kK = base.B2i32(uint64(vg) < uint64(t))
	if uint64(bR) <= uint64(bS) {
		v = bS
		aT = kK
		goto i
	}
	if uint64(t) <= uint64(vg) {
		et = et - t
		eu = bS
		goto a9
	}
	goto bZ
bc:
	n = jj
	goto bd
be:
	k = -1074
	goto bf
bg:
	kR = k - base.I32_wrap_i64(base.I64_clz(n&4503599627370495)) + 11
	goto bh
x:
	if base.B2i32(jj == vi)&base.B2i32(aS&9214364837600034816 != vi)^1 == 0 {
		goto b0
	}
b1:
	he = b + 1572
	hf = b + 1056
	zs = int32(*(*uint16)(unsafe.Add(a, uint32(he)+2)))
	zt = int32(*(*uint16)(unsafe.Add(a, uint32(he))))
	hg = he
	hh = b + 24
	hi = zs
	hj = zt
	dK = hg
	bp = hh
	sy = hi
	sz = hj
b2:
	bq = base.I32_extend16_s(sy)
	aB = int32(*(*int16)(unsafe.Add(a, uint32(bp)+2)))
	sA = int32(*(*int16)(unsafe.Add(a, uint32(bp))))
	br = base.I32_extend16_s(sz) + bq
	hk = aB + sA
	if br < hk {
		hg = bp
		hh = dK
		hi = aB
		hj = sA
		dK = hg
		bp = hh
		sy = hi
		sz = hj
		goto b2
	}
	sB = 1
	dL = int32(*(*int16)(unsafe.Add(a, uint32(hf)+2)))
	sC = int32(*(*int16)(unsafe.Add(a, uint32(hf))))
	af = dL + sC
	if br+sB < af {
		goto b3
	}
	if af < br {
		hw = sB
		goto ab
	}
	if hk <= bq {
		goto b4
	}
b5:
	zu = int32(*(*uint16)(unsafe.Add(a, uint32(dK)+2)))
	if aB < bq {
		goto b6
	}
	sD = zu
b7:
	sE = base.I32_extend16_s(sD)
	if dL < sE {
		goto b8
	}
	hl = sE
b9:
	if af <= hl {
		goto ca
	}
	dM = 2
	sF = af << (uint(dM) % 32)
	Q = af
	hm = hf + sC<<(uint(dM)%32)
	hn = dK + sF - bq<<(uint(dM)%32)
	ho = sF + bp - aB<<(uint(dM)%32)
	sG = 0
cb:
	if Q <= bq {
		hp = 0
		goto ac
	}
	if br < Q {
		hp = 0
		goto ac
	}
	zv = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = zv
ac:
	hq = 0
	if Q <= aB {
		hr = hq
		goto ad
	}
	if hk < Q {
		hr = 0
		goto ad
	}
	zw = *(*int32)(unsafe.Add(a, uint32(ho)))
	hr = zw
ad:
	if Q <= dL {
		hs = hq
		goto ae
	}
	if af < Q {
		hs = hq
		goto ae
	}
	zx = *(*int32)(unsafe.Add(a, uint32(hm)))
	hs = zx
ae:
	ht = hs + sG
	hu = hp + hr
	if uint32(ht) < uint32(hu) {
		goto cc
	}
	sH = ht - hu
	if 1 < uint32(sH) {
		goto cd
	}
	hv = 4
	sI = Q - 1
	if hl < sI {
		Q = sI
		hm = hm - hv
		hn = hn - hv
		ho = ho - hv
		sG = sH << 28
		goto cb
	}
	if hu != ht {
		goto ce
	}
	sJ = 0
cf:
	hw = sJ
ab:
	aC = hw
k:
	sK = base.I32_wrap_i64(vj)
	if sK == 0 {
		goto cg
	}
	if aC <= 0 {
		goto af
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(l5))) = i + 1
ag:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)))
	hV = b + 540
	hW = b + 24
	d0 = int32(*(*int16)(unsafe.Add(a, uint32(hV)+2)))
	tq = int32(*(*int16)(unsafe.Add(a, uint32(hV))))
	aG = d0 + tq
	bz = int32(*(*int16)(unsafe.Add(a, uint32(hW)+2)))
	zH = int32(*(*int16)(unsafe.Add(a, uint32(hW))))
	hX = bz + zH
	if aG < hX {
		goto ci
	}
	if hX < aG {
		goto cj
	}
	if bz < d0 {
		goto ck
	}
	hY = d0
cl:
	if aG <= hY {
		goto cm
	}
	hZ = 2
	aH = aG
	h0 = hW + (aG<<(uint(hZ)%32) - bz<<(uint(hZ)%32))
	h1 = hV + tq<<(uint(hZ)%32)
	tr = 0
cn:
	h2 = 0
	if aH <= d0 {
		bA = h2
		goto ah
	}
	if aG < aH {
		bA = 0
		goto ah
	}
	zI = *(*int32)(unsafe.Add(a, uint32(h1)))
	bA = zI
ah:
	if aH <= bz {
		bB = h2
		goto ai
	}
	if hX < aH {
		bB = h2
		goto ai
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(h0)))
	bB = zJ
ai:
	if uint32(bB) < uint32(bA) {
		goto co
	}
	ts = tr
cp:
	if uint32(bA) < uint32(bB) {
		goto cq
	}
	h3 = ts
cr:
	if bA != bB {
		goto cs
	}
	tt = 4
	tu = aH - 1
	if hY < tu {
		aH = tu
		h0 = h0 - tt
		h1 = h1 - tt
		tr = h3
		goto cn
	}
	aI = 0
l:
	tv = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = tv
	if vj == 0 {
		goto ct
	}
	h4 = tv
cu:
	d1 = sK ^ 1
	if aI != 0 {
		goto cv
	}
	tw = b + 540
y:
	d2 = b + 1572
	zK = Fn23516(m, d2, b+1056)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = tx + 1
	zL = zK + 48
	*(*uint8)(unsafe.Add(a, uint32(tx+dZ))) = uint8(zL)
	h5 = b + 540
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(d2)+2)))
	ty = int32(*(*int16)(unsafe.Add(a, uint32(d2))))
	aJ = d3 + ty
	bC = int32(*(*int16)(unsafe.Add(a, uint32(h5)+2)))
	zM = int32(*(*int16)(unsafe.Add(a, uint32(h5))))
	h6 = bC + zM
	if aJ < h6 {
		goto cw
	}
	if h6 < aJ {
		goto cx
	}
	if bC < d3 {
		goto cy
	}
	h7 = d3
cz:
	if aJ <= h7 {
		goto cA
	}
	h8 = 2
	aK = aJ
	h9 = h5 + (aJ<<(uint(h8)%32) - bC<<(uint(h8)%32))
	ia = d2 + ty<<(uint(h8)%32)
	tz = 0
cB:
	ib = 0
	if aK <= d3 {
		bD = ib
		goto aj
	}
	if aJ < aK {
		bD = 0
		goto aj
	}
	zN = *(*int32)(unsafe.Add(a, uint32(ia)))
	bD = zN
aj:
	if aK <= bC {
		bE = ib
		goto ak
	}
	if h6 < aK {
		bE = ib
		goto ak
	}
	zO = *(*int32)(unsafe.Add(a, uint32(h9)))
	bE = zO
ak:
	if uint32(bE) < uint32(bD) {
		goto cC
	}
	tA = tz
cD:
	if uint32(bD) < uint32(bE) {
		goto cE
	}
	ic = tA
cF:
	if bD != bE {
		goto cG
	}
	tB = 4
	tC = aK - 1
	if h7 < tC {
		aK = tC
		h9 = h9 - tB
		ia = ia - tB
		tz = ic
		goto cB
	}
	U = 0
m:
	id = b + 1572
	ie = b + 1056
	zP = int32(*(*uint16)(unsafe.Add(a, uint32(id)+2)))
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(id))))
	ig = id
	ih = tw
	ii = zP
	ij = zQ
	d4 = ig
	bF = ih
	tD = ii
	tE = ij
cH:
	bG = base.I32_extend16_s(tD)
	aL = int32(*(*int16)(unsafe.Add(a, uint32(bF)+2)))
	tF = int32(*(*int16)(unsafe.Add(a, uint32(bF))))
	bH = base.I32_extend16_s(tE) + bG
	ik = aL + tF
	if bH < ik {
		ig = bF
		ih = d4
		ii = aL
		ij = tF
		d4 = ig
		bF = ih
		tD = ii
		tE = ij
		goto cH
	}
	tG = 1
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(ie)+2)))
	tH = int32(*(*int16)(unsafe.Add(a, uint32(ie))))
	ag = d5 + tH
	if bH+tG < ag {
		goto cI
	}
	if ag < bH {
		iw = tG
		goto al
	}
	if ik <= bG {
		goto cJ
	}
cK:
	zR = int32(*(*uint16)(unsafe.Add(a, uint32(d4)+2)))
	if aL < bG {
		goto cL
	}
	tI = zR
cM:
	tJ = base.I32_extend16_s(tI)
	if d5 < tJ {
		goto cN
	}
	il = tJ
cO:
	if ag <= il {
		goto cP
	}
	d6 = 2
	tK = ag << (uint(d6) % 32)
	V = ag
	im = ie + tH<<(uint(d6)%32)
	in = d4 + tK - bG<<(uint(d6)%32)
	io = tK + bF - aL<<(uint(d6)%32)
	tL = 0
cQ:
	if V <= bG {
		ip = 0
		goto am
	}
	if bH < V {
		ip = 0
		goto am
	}
	zS = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = zS
am:
	iq = 0
	if V <= aL {
		ir = iq
		goto an
	}
	if ik < V {
		ir = 0
		goto an
	}
	zT = *(*int32)(unsafe.Add(a, uint32(io)))
	ir = zT
an:
	if V <= d5 {
		is = iq
		goto ao
	}
	if ag < V {
		is = iq
		goto ao
	}
	zU = *(*int32)(unsafe.Add(a, uint32(im)))
	is = zU
ao:
	it = is + tL
	iu = ip + ir
	if uint32(it) < uint32(iu) {
		goto cR
	}
	tM = it - iu
	if 1 < uint32(tM) {
		goto cS
	}
	iv = 4
	tN = V - 1
	if il < tN {
		V = tN
		im = im - iv
		in = in - iv
		io = io - iv
		tL = tM << 28
		goto cQ
	}
	if iu != it {
		goto cT
	}
	tO = 0
cU:
	iw = tO
al:
	aM = iw
n:
	zV = base.B2i32(U < d1)
	if U < d1 {
		goto ap
	}
	if h4 < aM {
		goto ap
	}
	d7 = b + 1572
	wY = 0
	ix = 0
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	if W == ix {
		goto z
	}
	if base.I32_extend16_s(W) <= 0 {
		goto z
	}
	iy = base.I32_extend16_s(W)
	if W != 1 {
		goto cV
	}
	w4 = wY
	tS = ix
cW:
	tT = b + 1576 + tS<<2
	Bi = int64(*(*uint32)(unsafe.Add(a, uint32(tT))))
	w5 = Bi*10 + w4
	*(*int32)(unsafe.Add(a, uint32(tT))) = base.I32_wrap_i64(w5) & 268435455
	j7 = int64(uint64(w5) >> 28)
cX:
	if j7 == 0 {
		goto z
	}
	if uint32(W) <= 127 {
		goto cY
	}
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	kS = b + 1572
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT
	if n != 0 {
		goto c0
	}
c1:
	bZ = b + 1572
	eP = 0
	A = int32(*(*int16)(unsafe.Add(a, uint32(bZ))))
	if A == eP {
		goto A
	}
	kW = base.I32_div_s(k, int32(28))
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+2)))
	xS = kW + xR
	*(*uint16)(unsafe.Add(a, uint32(bZ)+2)) = uint16(xS)
	if 128 <= A {
		goto c2
	}
	if A <= 0 {
		goto A
	}
	kX = 28
	b0 = k - kW*kX
	eQ = kX - b0
	kY = b + 1576
	kZ = 0
	if A != 1 {
		goto c3
	}
	k6 = kZ
	k7 = eP
c4:
	k8 = kY + k7<<2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = int32(int64(k9<<(uint(b0)%32))+int64(k6)) & 268435455
	eT = int32(uint32(k9) >> (uint(eQ) % 32))
c5:
	if eT == 0 {
		goto A
	}
	xT = A + 1
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(xT)
	*(*int32)(unsafe.Add(a, uint32(kY+A<<2))) = eT
A:
	c = b + 1056
	b1 = 0
	if i == b1 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	lb = 10
	lc = b1
c7:
	eU = i + lc
	ld = 1
	le = int32(uint32(lb) >> (uint(ld) % 32))
	aX = le & 32767
	if le&ld == 0 {
		lb = aX
		lc = eU
		goto c7
	}
	eV = base.I32_clz(aX)
	if 3555 < (32-eV)*i {
		goto o
	}
	b2 = 1
c8:
	if b2 <= i {
		b2 = b2 << 1
		goto c8
	}
	w = base.I64_extend_i32_u(aX)
	lf = b2 >> 2
	if lf == 0 {
		goto c9
	}
	jl = w
	eW = 0
	eX = lf
da:
	ev = jl * jl
	if i&eX != 0 {
		goto db
	}
	bT = ev
	b3 = eW
dc:
	b4 = eX >> 1
	if b4 == 0 {
		ew = bT
		eY = b3
		b5 = b4
		goto aq
	}
	if uint64(bT) < 4294967296 {
		jl = bT
		eW = b3
		eX = b4
		goto da
	}
	ew = bT
	eY = b3
	b5 = b4
aq:
	if ew != 0 {
		goto dd
	}
	o = b1
de:
	if eY&1 == 0 {
		ac = o
		goto c
	}
	switch aX {
	case 0:
		goto df
	case 1:
		ac = o
		goto c
	default:
	}
	if o&65535 == 0 {
		goto dg
	}
	e1 = base.I32_extend16_s(o)
	if e1 <= 0 {
		ac = o
		goto c
	}
	lj = b + 1060
	if o&65535 == 1 {
		goto dh
	}
	aY = b + 1064
	vn = 0
	lk = 0
di:
	ll = aY - 4
	Af = int64(*(*uint32)(unsafe.Add(a, uint32(ll))))
	vo = Af*w + vn
	lm = 268435455
	*(*int32)(unsafe.Add(a, uint32(ll))) = base.I32_wrap_i64(vo) & lm
	Ag = int64(*(*uint32)(unsafe.Add(a, uint32(aY))))
	vp = 28
	vq = Ag*w + int64(uint64(vo)>>(uint(vp)%64))
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.I32_wrap_i64(vq) & lm
	jn = int64(uint64(vq) >> (uint(vp) % 64))
	e2 = lk + 2
	if e1&32766 != e2 {
		aY = aY + 8
		vn = jn
		lk = e2
		goto di
	}
	if o&1 == 0 {
		jo = jn
		goto dj
	}
	vr = jn
	ln = e2
dk:
	lo = lj + ln<<2
	Ah = int64(*(*uint32)(unsafe.Add(a, uint32(lo))))
	vs = Ah*w + vr
	*(*int32)(unsafe.Add(a, uint32(lo))) = base.I32_wrap_i64(vs) & 268435455
	jo = int64(uint64(vs) >> 28)
dj:
	if jo == 0 {
		ac = o
		goto c
	}
	if 128 <= uint32(o&65535) {
		goto o
	}
	lp = o + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(lp)
	*(*uint32)(unsafe.Add(a, uint32(lj+e1<<2))) = uint32(jo)
	ac = lp
c:
	if b5 != 0 {
		goto dl
	}
	ap = ac
dm:
	if ap&65535 == 0 {
		goto B
	}
	md = base.I32_div_s(eU, int32(28))
	x7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	x8 = md + x7
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(x8)
	cl = base.I32_extend16_s(ap)
	if 128 <= cl {
		goto o
	}
	if cl <= 0 {
		goto B
	}
	me = 28
	cm = eU - md*me
	fb = me - cm
	mf = b + 1060
	cn = 0
	if ap&65535 != 1 {
		goto dn
	}
	mm = cn
	mn = cn
do:
	mo = mf + mm<<2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = int32(int64(mp<<(uint(cm)%32))+int64(mn)) & 268435455
	fe = int32(uint32(mp) >> (uint(fb) % 32))
dp:
	if fe == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(mf+cl<<2))) = fe
	mq = ap + 1
dq:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(mq)
B:
	co = b + 1056
	mr = 1
	ff = 0
	B = int32(*(*int16)(unsafe.Add(a, uint32(co))))
	if B == ff {
		goto C
	}
	ms = base.I32_div_s(mr, int32(28))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(co)+2)))
	ya = ms + x9
	*(*uint16)(unsafe.Add(a, uint32(co)+2)) = uint16(ya)
	if 128 <= B {
		goto dr
	}
	if B <= 0 {
		goto C
	}
	mt = 28
	cp = mr - ms*mt
	fg = mt - cp
	mu = b + 1060
	mv = 0
	if B != 1 {
		goto ds
	}
	mC = mv
	mD = ff
dt:
	mE = mu + mD<<2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = int32(int64(mF<<(uint(cp)%32))+int64(mC)) & 268435455
	fj = int32(uint32(mF) >> (uint(fg) % 32))
du:
	if fj == 0 {
		goto C
	}
	yb = B + 1
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(yb)
	*(*int32)(unsafe.Add(a, uint32(mu+B<<2))) = fj
C:
	cq = b + 1572
	mG = 1
	fk = 0
	C = int32(*(*int16)(unsafe.Add(a, uint32(cq))))
	if C == fk {
		goto D
	}
	mH = base.I32_div_s(mG, int32(28))
	yc = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+2)))
	yd = mH + yc
	*(*uint16)(unsafe.Add(a, uint32(cq)+2)) = uint16(yd)
	if 128 <= C {
		goto dv
	}
	if C <= 0 {
		goto D
	}
	mI = 28
	cr = mG - mH*mI
	fl = mI - cr
	mJ = b + 1576
	mK = 0
	if C != 1 {
		goto dw
	}
	mR = mK
	mS = fk
dx:
	mT = mJ + mS<<2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = int32(int64(mU<<(uint(cr)%32))+int64(mR)) & 268435455
	fo = int32(uint32(mU) >> (uint(fl) % 32))
dy:
	if fo == 0 {
		goto D
	}
	ye = C + 1
	*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(ye)
	*(*int32)(unsafe.Add(a, uint32(mJ+C<<2))) = fo
D:
	fp = b + 24
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	mV = 1
	*(*uint16)(unsafe.Add(a, uint32(fp))) = uint16(mV)
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = mV
	cs = b + 24
	fq = 0
	D = int32(*(*int16)(unsafe.Add(a, uint32(cs))))
	if D == fq {
		goto E
	}
	mW = base.I32_div_s(k, int32(28))
	yf = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+2)))
	yg = mW + yf
	*(*uint16)(unsafe.Add(a, uint32(cs)+2)) = uint16(yg)
	if 128 <= D {
		goto dz
	}
	if D <= 0 {
		goto E
	}
	fr = 28
	ct = k - mW*fr
	fs = fr - ct
	mX = b + fr
	mY = 0
	if D != 1 {
		goto dA
	}
	m5 = mY
	m6 = fq
dB:
	m7 = mX + m6<<2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = int32(int64(m8<<(uint(ct)%32))+int64(m5)) & 268435455
	fv = int32(uint32(m8) >> (uint(fs) % 32))
dC:
	if fv == 0 {
		goto E
	}
	yh = D + 1
	*(*uint16)(unsafe.Add(a, uint32(cs))) = uint16(yh)
	*(*int32)(unsafe.Add(a, uint32(mX+D<<2))) = fv
E:
	fw = b + 540
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	m9 = 1
	*(*uint16)(unsafe.Add(a, uint32(fw))) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = m9
	cu = b + 540
	fx = 0
	E = int32(*(*int16)(unsafe.Add(a, uint32(cu))))
	if E == fx {
		goto F
	}
	na = base.I32_div_s(k, int32(28))
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+2)))
	yj = na + yi
	*(*uint16)(unsafe.Add(a, uint32(cu)+2)) = uint16(yj)
	if 128 <= E {
		goto dD
	}
	if E <= 0 {
		goto F
	}
	nb = 28
	cv = k - na*nb
	fy = nb - cv
	nc = b + 544
	nd = 0
	if E != 1 {
		goto dE
	}
	nk = nd
	nl = fx
dF:
	nm = nc + nl<<2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = int32(int64(nn<<(uint(cv)%32))+int64(nk)) & 268435455
	fB = int32(uint32(nn) >> (uint(fy) % 32))
dG:
	if fB == 0 {
		goto F
	}
	yk = E + 1
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(yk)
	*(*int32)(unsafe.Add(a, uint32(nc+E<<2))) = fB
F:
	goto x
c0:
	jk = n
	kU = kT
	eO = b + 1576
dH:
	*(*int32)(unsafe.Add(a, uint32(eO))) = base.I32_wrap_i64(jk) & 268435455
	kV = kU + 1
	vk = int64(uint64(jk) >> 28)
	if vk != 0 {
		jk = vk
		kU = kV
		eO = eO + 4
		goto dH
	}
	*(*uint16)(unsafe.Add(a, uint32(kS))) = uint16(kV)
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	aW = b + 1580
	k0 = kZ
	k1 = eP
dI:
	k2 = aW - 4
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = 268435455
	*(*int32)(unsafe.Add(a, uint32(k2))) = int32(int64(k3<<(uint(b0)%32))+int64(k0)) & k4
	k5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = int32(int64(k5<<(uint(b0)%32))+int64(int32(uint32(k3)>>(uint(eQ)%32)))) & k4
	eR = int32(uint32(k5) >> (uint(eQ) % 32))
	eS = k1 + 2
	if A&32766 != eS {
		aW = aW + 8
		k0 = eR
		k1 = eS
		goto dI
	}
	if A&1 == 0 {
		eT = eR
		goto c5
	}
	k6 = eR
	k7 = eS
	goto c4
o:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	la = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = la
	xU = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(xU)
	mq = la
	goto dq
c9:
	lg = 0
	ew = w
	eY = lg
	b5 = lg
	goto aq
db:
	xV = base.B2i32(int64(uint64(ev)>>(uint(base.I64_extend_i32_u(eV|32))%64)) != 0)
	if int64(uint64(ev)>>(uint(base.I64_extend_i32_u(eV|32))%64)) != 0 {
		goto dJ
	}
	vl = w
dK:
	bT = vl * ev
	b3 = xV | eW
	goto dc
dJ:
	vl = 1
	goto dK
dd:
	eZ = b + 1060
	jm = ew
	lh = b1
dL:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = base.I32_wrap_i64(jm) & 268435455
	e0 = lh + 1
	vm = int64(uint64(jm) >> 28)
	if vm != 0 {
		eZ = eZ + 4
		jm = vm
		lh = e0
		goto dL
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e0)
	o = e0
	goto de
df:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = li
	ac = li
	goto c
dg:
	ac = 0
	goto c
dh:
	vr = 0
	ln = 0
	goto dk
dl:
	lq = b + 1060
	e3 = b5
dM:
	vt = 0
	f = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if f <= 64 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	x6 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ap = x6
	goto dm
ar:
	if f < am {
		goto dP
	}
dQ:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(am)
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	x2 = x1 << 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(x2)
	if 0 < base.I32_extend16_s(am) {
		goto dR
	}
	if am&65535 != 0 {
		goto as
	}
dS:
	x4 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(x4)
as:
	if i&e3 == 0 {
		goto d
	}
	switch aX {
	case 0:
		goto dT
	case 1:
		goto d
	default:
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ao == 0 {
		goto d
	}
	e9 = base.I32_extend16_s(ao)
	if e9 <= 0 {
		goto d
	}
	if ao == 1 {
		goto dU
	}
	aZ = b + 1064
	vA = 0
	l7 = 0
dV:
	l8 = aZ - 4
	Au = int64(*(*uint32)(unsafe.Add(a, uint32(l8))))
	vB = Au*w + vA
	l9 = 268435455
	*(*int32)(unsafe.Add(a, uint32(l8))) = base.I32_wrap_i64(vB) & l9
	Av = int64(*(*uint32)(unsafe.Add(a, uint32(aZ))))
	vC = 28
	vD = Av*w + int64(uint64(vB)>>(uint(vC)%64))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.I32_wrap_i64(vD) & l9
	jt = int64(uint64(vD) >> (uint(vC) % 64))
	fa = l7 + 2
	if e9&32766 != fa {
		aZ = aZ + 8
		vA = jt
		l7 = fa
		goto dV
	}
	if ao&1 == 0 {
		ju = jt
		goto dW
	}
	vE = jt
	ma = fa
dX:
	mb = lq + ma<<2
	Aw = int64(*(*uint32)(unsafe.Add(a, uint32(mb))))
	vF = Aw*w + vE
	*(*int32)(unsafe.Add(a, uint32(mb))) = base.I32_wrap_i64(vF) & 268435455
	ju = int64(uint64(vF) >> 28)
dW:
	if ju == 0 {
		goto d
	}
	if 128 <= uint32(ao) {
		goto o
	}
	x5 = ao + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x5)
	*(*uint32)(unsafe.Add(a, uint32(lq+e9<<2))) = uint32(ju)
d:
	mc = e3 >> 1
	if mc != 0 {
		e3 = mc
		goto dM
	}
	goto dO
dN:
	am = f << 1
	if f <= 0 {
		vx = vt
		goto ar
	}
	if 4 <= uint32(f) {
		goto dY
	}
	lw = 0
dZ:
	lx = 2
	b9 = lw<<(uint(lx)%32) + c + 4
	ly = f & 3
d0:
	x0 = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9+f<<(uint(lx)%32)))) = x0
	lz = ly - 1
	if lz != 0 {
		b9 = b9 + 4
		ly = lz
		goto d0
	}
d1:
	lA = b + 1060
	lB = f << 2
	lC = lA + lB
	lD = c + lB
	jp = vt
	an = 0
	e6 = lD
	ca = 1
d2:
	if an == 0 {
		goto d3
	}
	cb = lD + 8
	vu = jp
	cc = e6
	lE = 0
d4:
	lF = 4
	Ai = int64(*(*uint32)(unsafe.Add(a, uint32(cb-lF))))
	Aj = int64(*(*uint32)(unsafe.Add(a, uint32(cc+lF))))
	Ak = int64(*(*uint32)(unsafe.Add(a, uint32(cb))))
	Al = int64(*(*uint32)(unsafe.Add(a, uint32(cc))))
	jq = Ai*Aj + vu + Ak*Al
	lG = 8
	cd = lE + 2
	if ca&-2 != cd {
		cb = cb + lG
		vu = jq
		cc = cc - lG
		lE = cd
		goto d4
	}
	if ca&1 == 0 {
		jr = jq
		goto d5
	}
	vv = jq
	lH = cd
	lI = an - cd
d6:
	lJ = 2
	Am = int64(*(*uint32)(unsafe.Add(a, uint32(lC+lH<<(uint(lJ)%32)))))
	An = int64(*(*uint32)(unsafe.Add(a, uint32(lC+lI<<(uint(lJ)%32)))))
	jr = Am*An + vv
d5:
	*(*int32)(unsafe.Add(a, uint32(lA+an<<2))) = base.I32_wrap_i64(jr) & 268435455
	lK = 1
	vw = int64(uint64(jr) >> 28)
	lL = an + lK
	if f != lL {
		jp = vw
		an = lL
		e6 = e6 + 4
		ca = ca + lK
		goto d2
	}
	vx = vw
	goto ar
dY:
	e4 = 2
	lr = int32(uint32(f)>>(uint(e4)%32)) & 8191
	b6 = 0
d7:
	b7 = b6 + (c + f<<(uint(e4)%32))
	ls = 4
	b8 = c + b6
	xW = *(*int32)(unsafe.Add(a, uint32(b8+ls)))
	*(*int32)(unsafe.Add(a, uint32(b7+ls))) = xW
	lt = 8
	xX = *(*int32)(unsafe.Add(a, uint32(b8+lt)))
	*(*int32)(unsafe.Add(a, uint32(b7+lt))) = xX
	lu = 12
	xY = *(*int32)(unsafe.Add(a, uint32(b8+lu)))
	*(*int32)(unsafe.Add(a, uint32(b7+lu))) = xY
	e5 = 16
	xZ = *(*int32)(unsafe.Add(a, uint32(b8+e5)))
	*(*int32)(unsafe.Add(a, uint32(b7+e5))) = xZ
	lv = b6 + e5
	if lr<<4 != lv {
		b6 = lv
		goto d7
	}
	if f&3 == 0 {
		goto d1
	}
	lw = lr << (uint(e4) % 32)
	goto dZ
d3:
	vv = jp
	lH = 0
	lI = an
	goto d6
dP:
	lM = b + 1060
	e7 = 2
	lN = f << (uint(e7) % 32)
	lO = lM + lN
	ce = f - 1
	lP = f - e7
	lQ = c + lN
	ex = vx
	cf = f
	cg = 0
d8:
	ch = cf - ce
	if f <= ch {
		ey = ex
		goto at
	}
	if (ce-cg)&1 == 0 {
		goto d9
	}
	Ao = int64(*(*uint32)(unsafe.Add(a, uint32(lO+ch<<2))))
	Ap = int64(*(*uint32)(unsafe.Add(a, uint32(lO+ce<<(uint(e7)%32)))))
	js = Ao*Ap + ex
	e8 = ch + 1
	lR = lP
ea:
	if cg == lP {
		ey = js
		goto at
	}
	lS = 2
	ci = lQ + lR<<(uint(lS)%32)
	vy = js
	cj = lQ + 8 + e8<<(uint(lS)%32)
	lT = f - e8
eb:
	lU = 4
	Aq = int64(*(*uint32)(unsafe.Add(a, uint32(cj-lU))))
	Ar = int64(*(*uint32)(unsafe.Add(a, uint32(ci+lU))))
	As = int64(*(*uint32)(unsafe.Add(a, uint32(cj))))
	At = int64(*(*uint32)(unsafe.Add(a, uint32(ci))))
	vz = Aq*Ar + vy + As*At
	lV = 8
	lW = lT - 2
	if lW != 0 {
		ci = ci - lV
		vy = vz
		cj = cj + lV
		lT = lW
		goto eb
	}
	ey = vz
at:
	*(*int32)(unsafe.Add(a, uint32(lM+cf<<2))) = base.I32_wrap_i64(ey) & 268435455
	lX = 1
	lY = cf + lX
	if lY != am {
		ex = int64(uint64(ey) >> 28)
		cf = lY
		cg = cg + lX
		goto d8
	}
	goto dQ
d9:
	js = ex
	e8 = ch
	lR = ce
	goto ea
dR:
	ck = am
ec:
	x3 = *(*int32)(unsafe.Add(a, uint32(c+ck&65535<<2)))
	if x3 != 0 {
		goto as
	}
	lZ = 1
	l6 = ck - lZ
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l6)
	if lZ < base.I32_extend16_s(ck) {
		ck = l6
		goto ec
	}
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto d
dU:
	vE = 0
	ma = 0
	goto dX
dn:
	mg = cn
	mh = cn
	a0 = b + 1064
ed:
	mi = a0 - 4
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = 268435455
	*(*int32)(unsafe.Add(a, uint32(mi))) = int32(int64(mj<<(uint(cm)%32))+int64(mh)) & mk
	ml = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(ml<<(uint(cm)%32))+int64(int32(uint32(mj)>>(uint(fb)%32)))) & mk
	fc = int32(uint32(ml) >> (uint(fb) % 32))
	fd = mg + 2
	if cl&32766 != fd {
		mg = fd
		mh = fc
		a0 = a0 + 8
		goto ed
	}
	if ap&1 == 0 {
		fe = fc
		goto dp
	}
	mm = fd
	mn = fc
	goto do
dr:
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	a1 = b + 1064
	mw = mv
	mx = ff
ee:
	my = a1 - 4
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = 268435455
	*(*int32)(unsafe.Add(a, uint32(my))) = int32(int64(mz<<(uint(cp)%32))+int64(mw)) & mA
	mB = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(mB<<(uint(cp)%32))+int64(int32(uint32(mz)>>(uint(fg)%32)))) & mA
	fh = int32(uint32(mB) >> (uint(fg) % 32))
	fi = mx + 2
	if B&32766 != fi {
		a1 = a1 + 8
		mw = fh
		mx = fi
		goto ee
	}
	if B&1 == 0 {
		fj = fh
		goto du
	}
	mC = fh
	mD = fi
	goto dt
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	a2 = b + 1580
	mL = mK
	mM = fk
ef:
	mN = a2 - 4
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = 268435455
	*(*int32)(unsafe.Add(a, uint32(mN))) = int32(int64(mO<<(uint(cr)%32))+int64(mL)) & mP
	mQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = int32(int64(mQ<<(uint(cr)%32))+int64(int32(uint32(mO)>>(uint(fl)%32)))) & mP
	fm = int32(uint32(mQ) >> (uint(fl) % 32))
	fn = mM + 2
	if C&32766 != fn {
		a2 = a2 + 8
		mL = fm
		mM = fn
		goto ef
	}
	if C&1 == 0 {
		fo = fm
		goto dy
	}
	mR = fm
	mS = fn
	goto dx
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	a3 = b + 32
	mZ = mY
	m0 = fq
eg:
	m1 = a3 - 4
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = 268435455
	*(*int32)(unsafe.Add(a, uint32(m1))) = int32(int64(m2<<(uint(ct)%32))+int64(mZ)) & m3
	m4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = int32(int64(m4<<(uint(ct)%32))+int64(int32(uint32(m2)>>(uint(fs)%32)))) & m3
	ft = int32(uint32(m4) >> (uint(fs) % 32))
	fu = m0 + 2
	if D&32766 != fu {
		a3 = a3 + 8
		mZ = ft
		m0 = fu
		goto eg
	}
	if D&1 == 0 {
		fv = ft
		goto dC
	}
	m5 = ft
	m6 = fu
	goto dB
dD:
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	a4 = b + 548
	ne = nd
	nf = fx
eh:
	ng = a4 - 4
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = 268435455
	*(*int32)(unsafe.Add(a, uint32(ng))) = int32(int64(nh<<(uint(cv)%32))+int64(ne)) & ni
	nj = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = int32(int64(nj<<(uint(cv)%32))+int64(int32(uint32(nh)>>(uint(fy)%32)))) & ni
	fz = int32(uint32(nj) >> (uint(fy) % 32))
	fA = nf + 2
	if E&32766 != fA {
		a4 = a4 + 8
		ne = fz
		nf = fA
		goto eh
	}
	if E&1 == 0 {
		fB = fz
		goto dG
	}
	nk = fz
	nl = fA
	goto dF
bj:
	no = b + 1572
	np = 0
	*(*int32)(unsafe.Add(a, uint32(no))) = np
	if n != 0 {
		goto ei
	}
ej:
	d = b + 1056
	cw = 0
	if i == cw {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	nt = 10
	nu = cw
el:
	fD = i + nu
	nv = 1
	nw = int32(uint32(nt) >> (uint(nv) % 32))
	a5 = nw & 32767
	if nw&nv == 0 {
		nt = a5
		nu = fD
		goto el
	}
	fE = base.I32_clz(a5)
	if 3555 < (32-fE)*i {
		goto p
	}
	cx = 1
em:
	if cx <= i {
		cx = cx << 1
		goto em
	}
	x = base.I64_extend_i32_u(a5)
	nx = cx >> 2
	if nx == 0 {
		goto en
	}
	jw = x
	fF = 0
	fG = nx
eo:
	ez = jw * jw
	if i&fG != 0 {
		goto ep
	}
	bU = ez
	cy = fF
eq:
	cz = fG >> 1
	if cz == 0 {
		eA = bU
		fH = cy
		cA = cz
		goto au
	}
	if uint64(bU) < 4294967296 {
		jw = bU
		fF = cy
		fG = cz
		goto eo
	}
	eA = bU
	fH = cy
	cA = cz
au:
	if eA != 0 {
		goto er
	}
	p = cw
es:
	if fH&1 == 0 {
		ad = p
		goto e
	}
	switch a5 {
	case 0:
		goto et
	case 1:
		ad = p
		goto e
	default:
	}
	if p&65535 == 0 {
		goto eu
	}
	fK = base.I32_extend16_s(p)
	if fK <= 0 {
		ad = p
		goto e
	}
	nB = b + 1060
	if p&65535 == 1 {
		goto ev
	}
	a6 = b + 1064
	vJ = 0
	nC = 0
ew:
	nD = a6 - 4
	Ax = int64(*(*uint32)(unsafe.Add(a, uint32(nD))))
	vK = Ax*x + vJ
	nE = 268435455
	*(*int32)(unsafe.Add(a, uint32(nD))) = base.I32_wrap_i64(vK) & nE
	Ay = int64(*(*uint32)(unsafe.Add(a, uint32(a6))))
	vL = 28
	vM = Ay*x + int64(uint64(vK)>>(uint(vL)%64))
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.I32_wrap_i64(vM) & nE
	jy = int64(uint64(vM) >> (uint(vL) % 64))
	fL = nC + 2
	if fK&32766 != fL {
		a6 = a6 + 8
		vJ = jy
		nC = fL
		goto ew
	}
	if p&1 == 0 {
		jz = jy
		goto ex
	}
	vN = jy
	nF = fL
ey:
	nG = nB + nF<<2
	Az = int64(*(*uint32)(unsafe.Add(a, uint32(nG))))
	vO = Az*x + vN
	*(*int32)(unsafe.Add(a, uint32(nG))) = base.I32_wrap_i64(vO) & 268435455
	jz = int64(uint64(vO) >> 28)
ex:
	if jz == 0 {
		ad = p
		goto e
	}
	if 128 <= uint32(p&65535) {
		goto p
	}
	nH = p + 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(nH)
	*(*uint32)(unsafe.Add(a, uint32(nB+fK<<2))) = uint32(jz)
	ad = nH
e:
	if cA != 0 {
		goto ez
	}
	at = ad
eA:
	if at&65535 == 0 {
		goto G
	}
	op = base.I32_div_s(fD, int32(28))
	yy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	yz = op + yy
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(yz)
	cQ = base.I32_extend16_s(at)
	if 128 <= cQ {
		goto p
	}
	if cQ <= 0 {
		goto G
	}
	oq = 28
	cR = fD - op*oq
	fU = oq - cR
	or = b + 1060
	cS = 0
	if at&65535 != 1 {
		goto eB
	}
	oy = cS
	oz = cS
eC:
	oA = or + oy<<2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = int32(int64(oB<<(uint(cR)%32))+int64(oz)) & 268435455
	fX = int32(uint32(oB) >> (uint(fU) % 32))
eD:
	if fX == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(or+cQ<<2))) = fX
	oC = at + 1
eE:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(oC)
G:
	cT = b + 1056
	cU = 0
	oD = cU - k
	F = int32(*(*int16)(unsafe.Add(a, uint32(cT))))
	if F == cU {
		goto H
	}
	oE = base.I32_div_s(oD, int32(28))
	yA = int32(*(*uint16)(unsafe.Add(a, uint32(cT)+2)))
	yB = oE + yA
	*(*uint16)(unsafe.Add(a, uint32(cT)+2)) = uint16(yB)
	if 128 <= F {
		goto eF
	}
	if F <= 0 {
		goto H
	}
	oF = 28
	cV = oD - oE*oF
	fY = oF - cV
	oG = b + 1060
	oH = 0
	if F != 1 {
		goto eG
	}
	oO = oH
	oP = cU
eH:
	oQ = oG + oP<<2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = int32(int64(oR<<(uint(cV)%32))+int64(oO)) & 268435455
	f1 = int32(uint32(oR) >> (uint(fY) % 32))
eI:
	if f1 == 0 {
		goto H
	}
	yC = F + 1
	*(*uint16)(unsafe.Add(a, uint32(cT))) = uint16(yC)
	*(*int32)(unsafe.Add(a, uint32(oG+F<<2))) = f1
H:
	cW = b + 1056
	oS = 1
	f2 = 0
	G = int32(*(*int16)(unsafe.Add(a, uint32(cW))))
	if G == f2 {
		goto I
	}
	oT = base.I32_div_s(oS, int32(28))
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(cW)+2)))
	yE = oT + yD
	*(*uint16)(unsafe.Add(a, uint32(cW)+2)) = uint16(yE)
	if 128 <= G {
		goto eJ
	}
	if G <= 0 {
		goto I
	}
	oU = 28
	cX = oS - oT*oU
	f3 = oU - cX
	oV = b + 1060
	oW = 0
	if G != 1 {
		goto eK
	}
	o3 = oW
	o4 = f2
eL:
	o5 = oV + o4<<2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = int32(int64(o6<<(uint(cX)%32))+int64(o3)) & 268435455
	f6 = int32(uint32(o6) >> (uint(f3) % 32))
eM:
	if f6 == 0 {
		goto I
	}
	yF = G + 1
	*(*uint16)(unsafe.Add(a, uint32(cW))) = uint16(yF)
	*(*int32)(unsafe.Add(a, uint32(oV+G<<2))) = f6
I:
	cY = b + 1572
	o7 = 1
	f7 = 0
	H = int32(*(*int16)(unsafe.Add(a, uint32(cY))))
	if H == f7 {
		goto J
	}
	o8 = base.I32_div_s(o7, int32(28))
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(cY)+2)))
	yH = o8 + yG
	*(*uint16)(unsafe.Add(a, uint32(cY)+2)) = uint16(yH)
	if 128 <= H {
		goto eN
	}
	if H <= 0 {
		goto J
	}
	o9 = 28
	cZ = o7 - o8*o9
	f8 = o9 - cZ
	pa = b + 1576
	pb = 0
	if H != 1 {
		goto eO
	}
	pi = pb
	pj = f7
eP:
	pk = pa + pj<<2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = int32(int64(pl<<(uint(cZ)%32))+int64(pi)) & 268435455
	gb = int32(uint32(pl) >> (uint(f8) % 32))
eQ:
	if gb == 0 {
		goto J
	}
	yI = H + 1
	*(*uint16)(unsafe.Add(a, uint32(cY))) = uint16(yI)
	*(*int32)(unsafe.Add(a, uint32(pa+H<<2))) = gb
J:
	gc = b + 24
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	pm = 1
	*(*uint16)(unsafe.Add(a, uint32(gc))) = uint16(pm)
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = pm
	gd = b + 540
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	pn = 1
	*(*uint16)(unsafe.Add(a, uint32(gd))) = uint16(pn)
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = pn
	goto x
ei:
	jv = n
	nq = np
	fC = b + 1576
eR:
	*(*int32)(unsafe.Add(a, uint32(fC))) = base.I32_wrap_i64(jv) & 268435455
	nr = nq + 1
	vG = int64(uint64(jv) >> 28)
	if vG != 0 {
		jv = vG
		nq = nr
		fC = fC + 4
		goto eR
	}
	*(*uint16)(unsafe.Add(a, uint32(no))) = uint16(nr)
	goto ej
p:
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	ns = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ns
	yl = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(yl)
	oC = ns
	goto eE
en:
	ny = 0
	eA = x
	fH = ny
	cA = ny
	goto au
ep:
	ym = base.B2i32(int64(uint64(ez)>>(uint(base.I64_extend_i32_u(fE|32))%64)) != 0)
	if int64(uint64(ez)>>(uint(base.I64_extend_i32_u(fE|32))%64)) != 0 {
		goto eS
	}
	vH = x
eT:
	bU = vH * ez
	cy = ym | fF
	goto eq
eS:
	vH = 1
	goto eT
er:
	fI = b + 1060
	jx = eA
	nz = cw
eU:
	*(*int32)(unsafe.Add(a, uint32(fI))) = base.I32_wrap_i64(jx) & 268435455
	fJ = nz + 1
	vI = int64(uint64(jx) >> 28)
	if vI != 0 {
		fI = fI + 4
		jx = vI
		nz = fJ
		goto eU
	}
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(fJ)
	p = fJ
	goto es
et:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = nA
	ad = nA
	goto e
eu:
	ad = 0
	goto e
ev:
	vN = 0
	nF = 0
	goto ey
ez:
	nI = b + 1060
	fM = cA
eV:
	vP = 0
	g = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if g <= 64 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	yx = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	at = yx
	goto eA
av:
	if g < aq {
		goto eY
	}
eZ:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aq)
	ys = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	yt = ys << 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(yt)
	if 0 < base.I32_extend16_s(aq) {
		goto e0
	}
	if aq&65535 != 0 {
		goto aw
	}
e1:
	yv = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(yv)
aw:
	if i&fM == 0 {
		goto f
	}
	switch a5 {
	case 0:
		goto e2
	case 1:
		goto f
	default:
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if as == 0 {
		goto f
	}
	fS = base.I32_extend16_s(as)
	if fS <= 0 {
		goto f
	}
	if as == 1 {
		goto e3
	}
	a7 = b + 1064
	vW = 0
	oj = 0
e4:
	ok = a7 - 4
	AM = int64(*(*uint32)(unsafe.Add(a, uint32(ok))))
	vX = AM*x + vW
	ol = 268435455
	*(*int32)(unsafe.Add(a, uint32(ok))) = base.I32_wrap_i64(vX) & ol
	AN = int64(*(*uint32)(unsafe.Add(a, uint32(a7))))
	vY = 28
	vZ = AN*x + int64(uint64(vX)>>(uint(vY)%64))
	*(*int32)(unsafe.Add(a, uint32(a7))) = base.I32_wrap_i64(vZ) & ol
	jE = int64(uint64(vZ) >> (uint(vY) % 64))
	fT = oj + 2
	if fS&32766 != fT {
		a7 = a7 + 8
		vW = jE
		oj = fT
		goto e4
	}
	if as&1 == 0 {
		jF = jE
		goto e5
	}
	v0 = jE
	om = fT
e6:
	on = nI + om<<2
	AO = int64(*(*uint32)(unsafe.Add(a, uint32(on))))
	v1 = AO*x + v0
	*(*int32)(unsafe.Add(a, uint32(on))) = base.I32_wrap_i64(v1) & 268435455
	jF = int64(uint64(v1) >> 28)
e5:
	if jF == 0 {
		goto f
	}
	if 128 <= uint32(as) {
		goto p
	}
	yw = as + 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(yw)
	*(*uint32)(unsafe.Add(a, uint32(nI+fS<<2))) = uint32(jF)
f:
	oo = fM >> 1
	if oo != 0 {
		fM = oo
		goto eV
	}
	goto eX
eW:
	aq = g << 1
	if g <= 0 {
		vT = vP
		goto av
	}
	if 4 <= uint32(g) {
		goto e7
	}
	nO = 0
e8:
	nP = 2
	cE = nO<<(uint(nP)%32) + d + 4
	nQ = g & 3
e9:
	yr = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE+g<<(uint(nP)%32)))) = yr
	nR = nQ - 1
	if nR != 0 {
		cE = cE + 4
		nQ = nR
		goto e9
	}
fa:
	nS = b + 1060
	nT = g << 2
	nU = nS + nT
	nV = d + nT
	jA = vP
	ar = 0
	fP = nV
	cF = 1
fb:
	if ar == 0 {
		goto fc
	}
	cG = nV + 8
	vQ = jA
	cH = fP
	nW = 0
fd:
	nX = 4
	AA = int64(*(*uint32)(unsafe.Add(a, uint32(cG-nX))))
	AB = int64(*(*uint32)(unsafe.Add(a, uint32(cH+nX))))
	AC = int64(*(*uint32)(unsafe.Add(a, uint32(cG))))
	AD = int64(*(*uint32)(unsafe.Add(a, uint32(cH))))
	jB = AA*AB + vQ + AC*AD
	nY = 8
	cI = nW + 2
	if cF&-2 != cI {
		cG = cG + nY
		vQ = jB
		cH = cH - nY
		nW = cI
		goto fd
	}
	if cF&1 == 0 {
		jC = jB
		goto fe
	}
	vR = jB
	nZ = cI
	n0 = ar - cI
ff:
	n1 = 2
	AE = int64(*(*uint32)(unsafe.Add(a, uint32(nU+nZ<<(uint(n1)%32)))))
	AF = int64(*(*uint32)(unsafe.Add(a, uint32(nU+n0<<(uint(n1)%32)))))
	jC = AE*AF + vR
fe:
	*(*int32)(unsafe.Add(a, uint32(nS+ar<<2))) = base.I32_wrap_i64(jC) & 268435455
	n2 = 1
	vS = int64(uint64(jC) >> 28)
	n3 = ar + n2
	if g != n3 {
		jA = vS
		ar = n3
		fP = fP + 4
		cF = cF + n2
		goto fb
	}
	vT = vS
	goto av
e7:
	fN = 2
	nJ = int32(uint32(g)>>(uint(fN)%32)) & 8191
	cB = 0
fg:
	cC = cB + (d + g<<(uint(fN)%32))
	nK = 4
	cD = d + cB
	yn = *(*int32)(unsafe.Add(a, uint32(cD+nK)))
	*(*int32)(unsafe.Add(a, uint32(cC+nK))) = yn
	nL = 8
	yo = *(*int32)(unsafe.Add(a, uint32(cD+nL)))
	*(*int32)(unsafe.Add(a, uint32(cC+nL))) = yo
	nM = 12
	yp = *(*int32)(unsafe.Add(a, uint32(cD+nM)))
	*(*int32)(unsafe.Add(a, uint32(cC+nM))) = yp
	fO = 16
	yq = *(*int32)(unsafe.Add(a, uint32(cD+fO)))
	*(*int32)(unsafe.Add(a, uint32(cC+fO))) = yq
	nN = cB + fO
	if nJ<<4 != nN {
		cB = nN
		goto fg
	}
	if g&3 == 0 {
		goto fa
	}
	nO = nJ << (uint(fN) % 32)
	goto e8
fc:
	vR = jA
	nZ = 0
	n0 = ar
	goto ff
eY:
	n4 = b + 1060
	fQ = 2
	n5 = g << (uint(fQ) % 32)
	n6 = n4 + n5
	cJ = g - 1
	n7 = g - fQ
	n8 = d + n5
	eB = vT
	cK = g
	cL = 0
fh:
	cM = cK - cJ
	if g <= cM {
		eC = eB
		goto ax
	}
	if (cJ-cL)&1 == 0 {
		goto fi
	}
	AG = int64(*(*uint32)(unsafe.Add(a, uint32(n6+cM<<2))))
	AH = int64(*(*uint32)(unsafe.Add(a, uint32(n6+cJ<<(uint(fQ)%32)))))
	jD = AG*AH + eB
	fR = cM + 1
	n9 = n7
fj:
	if cL == n7 {
		eC = jD
		goto ax
	}
	oa = 2
	cN = n8 + n9<<(uint(oa)%32)
	vU = jD
	cO = n8 + 8 + fR<<(uint(oa)%32)
	ob = g - fR
fk:
	oc = 4
	AI = int64(*(*uint32)(unsafe.Add(a, uint32(cO-oc))))
	AJ = int64(*(*uint32)(unsafe.Add(a, uint32(cN+oc))))
	AK = int64(*(*uint32)(unsafe.Add(a, uint32(cO))))
	AL = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	vV = AI*AJ + vU + AK*AL
	od = 8
	oe = ob - 2
	if oe != 0 {
		cN = cN - od
		vU = vV
		cO = cO + od
		ob = oe
		goto fk
	}
	eC = vV
ax:
	*(*int32)(unsafe.Add(a, uint32(n4+cK<<2))) = base.I32_wrap_i64(eC) & 268435455
	of = 1
	og = cK + of
	if og != aq {
		eB = int64(uint64(eC) >> 28)
		cK = og
		cL = cL + of
		goto fh
	}
	goto eZ
fi:
	jD = eB
	fR = cM
	n9 = cJ
	goto fj
e0:
	cP = aq
fl:
	yu = *(*int32)(unsafe.Add(a, uint32(d+cP&65535<<2)))
	if yu != 0 {
		goto aw
	}
	oh = 1
	oi = cP - oh
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(oi)
	if oh < base.I32_extend16_s(cP) {
		cP = oi
		goto fl
	}
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto f
e3:
	v0 = 0
	om = 0
	goto e6
eB:
	os = cS
	ot = cS
	a8 = b + 1064
fm:
	ou = a8 - 4
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = 268435455
	*(*int32)(unsafe.Add(a, uint32(ou))) = int32(int64(ov<<(uint(cR)%32))+int64(ot)) & ow
	ox = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = int32(int64(ox<<(uint(cR)%32))+int64(int32(uint32(ov)>>(uint(fU)%32)))) & ow
	fV = int32(uint32(ox) >> (uint(fU) % 32))
	fW = os + 2
	if cQ&32766 != fW {
		os = fW
		ot = fV
		a8 = a8 + 8
		goto fm
	}
	if at&1 == 0 {
		fX = fV
		goto eD
	}
	oy = fW
	oz = fV
	goto eC
eF:
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	a9 = b + 1064
	oI = oH
	oJ = cU
fn:
	oK = a9 - 4
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = 268435455
	*(*int32)(unsafe.Add(a, uint32(oK))) = int32(int64(oL<<(uint(cV)%32))+int64(oI)) & oM
	oN = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = int32(int64(oN<<(uint(cV)%32))+int64(int32(uint32(oL)>>(uint(fY)%32)))) & oM
	fZ = int32(uint32(oN) >> (uint(fY) % 32))
	f0 = oJ + 2
	if F&32766 != f0 {
		a9 = a9 + 8
		oI = fZ
		oJ = f0
		goto fn
	}
	if F&1 == 0 {
		f1 = fZ
		goto eI
	}
	oO = fZ
	oP = f0
	goto eH
eJ:
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	ba = b + 1064
	oX = oW
	oY = f2
fo:
	oZ = ba - 4
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = 268435455
	*(*int32)(unsafe.Add(a, uint32(oZ))) = int32(int64(o0<<(uint(cX)%32))+int64(oX)) & o1
	o2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = int32(int64(o2<<(uint(cX)%32))+int64(int32(uint32(o0)>>(uint(f3)%32)))) & o1
	f4 = int32(uint32(o2) >> (uint(f3) % 32))
	f5 = oY + 2
	if G&32766 != f5 {
		ba = ba + 8
		oX = f4
		oY = f5
		goto fo
	}
	if G&1 == 0 {
		f6 = f4
		goto eM
	}
	o3 = f4
	o4 = f5
	goto eL
eN:
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	bb = b + 1580
	pc = pb
	pd = f7
fp:
	pe = bb - 4
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = 268435455
	*(*int32)(unsafe.Add(a, uint32(pe))) = int32(int64(pf<<(uint(cZ)%32))+int64(pc)) & pg
	ph = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = int32(int64(ph<<(uint(cZ)%32))+int64(int32(uint32(pf)>>(uint(f8)%32)))) & pg
	f9 = int32(uint32(ph) >> (uint(f8) % 32))
	ga = pd + 2
	if H&32766 != ga {
		bb = bb + 8
		pc = f9
		pd = ga
		goto fp
	}
	if H&1 == 0 {
		gb = f9
		goto eQ
	}
	pi = f9
	pj = ga
	goto eP
j:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	po = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = po
	yJ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(yJ)
	qy = po
	goto bE
bn:
	pu = 0
	eE = y
	gi = pu
	c3 = pu
	goto X
bp:
	yK = base.B2i32(int64(uint64(eD)>>(uint(base.I64_extend_i32_u(gf|32))%64)) != 0)
	if int64(uint64(eD)>>(uint(base.I64_extend_i32_u(gf|32))%64)) != 0 {
		goto fq
	}
	v2 = y
fr:
	bV = v2 * eD
	c1 = yK | gg
	goto bq
fq:
	v2 = 1
	goto fr
br:
	gj = b + 1576
	jH = eE
	pv = bc
fs:
	*(*int32)(unsafe.Add(a, uint32(gj))) = base.I32_wrap_i64(jH) & 268435455
	gk = pv + 1
	v3 = int64(uint64(jH) >> 28)
	if v3 != 0 {
		gj = gj + 4
		jH = v3
		pv = gk
		goto fs
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(gk)
	q = gk
	goto bs
bt:
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = pw
	ae = pw
	goto a
bu:
	ae = 0
	goto a
bv:
	v8 = 0
	pB = 0
	goto by
bz:
	pE = b + 1576
	gn = c3
ft:
	wa = 0
	h = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	if h <= 64 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	yV = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	ay = yV
	goto bA
ay:
	if h < av {
		goto fw
	}
fx:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(av)
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	yR = yQ << 1
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(yR)
	if 0 < base.I32_extend16_s(av) {
		goto fy
	}
	if av&65535 != 0 {
		goto az
	}
fz:
	yT = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(yT)
az:
	if au&gn == 0 {
		goto g
	}
	switch bd {
	case 0:
		goto fA
	case 1:
		goto g
	default:
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ax == 0 {
		goto g
	}
	gu = base.I32_extend16_s(ax)
	if gu <= 0 {
		goto g
	}
	if ax == 1 {
		goto fB
	}
	bf = b + 1580
	wh = 0
	qf = 0
fC:
	qg = bf - 4
	A4 = int64(*(*uint32)(unsafe.Add(a, uint32(qg))))
	wi = A4*y + wh
	qh = 268435455
	*(*int32)(unsafe.Add(a, uint32(qg))) = base.I32_wrap_i64(wi) & qh
	A5 = int64(*(*uint32)(unsafe.Add(a, uint32(bf))))
	wj = 28
	wk = A5*y + int64(uint64(wi)>>(uint(wj)%64))
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.I32_wrap_i64(wk) & qh
	jO = int64(uint64(wk) >> (uint(wj) % 64))
	gv = qf + 2
	if gu&32766 != gv {
		bf = bf + 8
		wh = jO
		qf = gv
		goto fC
	}
	if ax&1 == 0 {
		jP = jO
		goto fD
	}
	wl = jO
	qi = gv
fE:
	qj = pE + qi<<2
	A6 = int64(*(*uint32)(unsafe.Add(a, uint32(qj))))
	wm = A6*y + wl
	*(*int32)(unsafe.Add(a, uint32(qj))) = base.I32_wrap_i64(wm) & 268435455
	jP = int64(uint64(wm) >> 28)
fD:
	if jP == 0 {
		goto g
	}
	if 128 <= uint32(ax) {
		goto j
	}
	yU = ax + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(yU)
	*(*uint32)(unsafe.Add(a, uint32(pE+gu<<2))) = uint32(jP)
g:
	qk = gn >> 1
	if qk != 0 {
		gn = qk
		goto ft
	}
	goto fv
fu:
	av = h << 1
	if h <= 0 {
		we = wa
		goto ay
	}
	if 4 <= uint32(h) {
		goto fF
	}
	pK = 0
fG:
	pL = 2
	c7 = pK<<(uint(pL)%32) + e + 4
	pM = h & 3
fH:
	yP = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7+h<<(uint(pL)%32)))) = yP
	pN = pM - 1
	if pN != 0 {
		c7 = c7 + 4
		pM = pN
		goto fH
	}
fI:
	pO = b + 1576
	pP = h << 2
	pQ = pO + pP
	pR = e + pP
	jK = wa
	aw = 0
	gr = pR
	c8 = 1
fJ:
	if aw == 0 {
		goto fK
	}
	c9 = pR + 8
	wb = jK
	da = gr
	pS = 0
fL:
	pT = 4
	AS = int64(*(*uint32)(unsafe.Add(a, uint32(c9-pT))))
	AT = int64(*(*uint32)(unsafe.Add(a, uint32(da+pT))))
	AU = int64(*(*uint32)(unsafe.Add(a, uint32(c9))))
	AV = int64(*(*uint32)(unsafe.Add(a, uint32(da))))
	jL = AS*AT + wb + AU*AV
	pU = 8
	db = pS + 2
	if c8&-2 != db {
		c9 = c9 + pU
		wb = jL
		da = da - pU
		pS = db
		goto fL
	}
	if c8&1 == 0 {
		jM = jL
		goto fM
	}
	wc = jL
	pV = db
	pW = aw - db
fN:
	pX = 2
	AW = int64(*(*uint32)(unsafe.Add(a, uint32(pQ+pV<<(uint(pX)%32)))))
	AX = int64(*(*uint32)(unsafe.Add(a, uint32(pQ+pW<<(uint(pX)%32)))))
	jM = AW*AX + wc
fM:
	*(*int32)(unsafe.Add(a, uint32(pO+aw<<2))) = base.I32_wrap_i64(jM) & 268435455
	pY = 1
	wd = int64(uint64(jM) >> 28)
	pZ = aw + pY
	if h != pZ {
		jK = wd
		aw = pZ
		gr = gr + 4
		c8 = c8 + pY
		goto fJ
	}
	we = wd
	goto ay
fF:
	gp = 2
	pF = int32(uint32(h)>>(uint(gp)%32)) & 8191
	c4 = 0
fO:
	c5 = c4 + (e + h<<(uint(gp)%32))
	pG = 4
	c6 = e + c4
	yL = *(*int32)(unsafe.Add(a, uint32(c6+pG)))
	*(*int32)(unsafe.Add(a, uint32(c5+pG))) = yL
	pH = 8
	yM = *(*int32)(unsafe.Add(a, uint32(c6+pH)))
	*(*int32)(unsafe.Add(a, uint32(c5+pH))) = yM
	pI = 12
	yN = *(*int32)(unsafe.Add(a, uint32(c6+pI)))
	*(*int32)(unsafe.Add(a, uint32(c5+pI))) = yN
	gq = 16
	yO = *(*int32)(unsafe.Add(a, uint32(c6+gq)))
	*(*int32)(unsafe.Add(a, uint32(c5+gq))) = yO
	pJ = c4 + gq
	if pF<<4 != pJ {
		c4 = pJ
		goto fO
	}
	if h&3 == 0 {
		goto fI
	}
	pK = pF << (uint(gp) % 32)
	goto fG
fK:
	wc = jK
	pV = 0
	pW = aw
	goto fN
fw:
	p0 = b + 1576
	gs = 2
	p1 = h << (uint(gs) % 32)
	p2 = p0 + p1
	dc = h - 1
	p3 = h - gs
	p4 = e + p1
	eF = we
	dd = h
	de = 0
fP:
	df = dd - dc
	if h <= df {
		eG = eF
		goto aA
	}
	if (dc-de)&1 == 0 {
		goto fQ
	}
	AY = int64(*(*uint32)(unsafe.Add(a, uint32(p2+df<<2))))
	AZ = int64(*(*uint32)(unsafe.Add(a, uint32(p2+dc<<(uint(gs)%32)))))
	jN = AY*AZ + eF
	gt = df + 1
	p5 = p3
fR:
	if de == p3 {
		eG = jN
		goto aA
	}
	p6 = 2
	dg = p4 + p5<<(uint(p6)%32)
	wf = jN
	dh = p4 + 8 + gt<<(uint(p6)%32)
	p7 = h - gt
fS:
	p8 = 4
	A0 = int64(*(*uint32)(unsafe.Add(a, uint32(dh-p8))))
	A1 = int64(*(*uint32)(unsafe.Add(a, uint32(dg+p8))))
	A2 = int64(*(*uint32)(unsafe.Add(a, uint32(dh))))
	A3 = int64(*(*uint32)(unsafe.Add(a, uint32(dg))))
	wg = A0*A1 + wf + A2*A3
	p9 = 8
	qa = p7 - 2
	if qa != 0 {
		dg = dg - p9
		wf = wg
		dh = dh + p9
		p7 = qa
		goto fS
	}
	eG = wg
aA:
	*(*int32)(unsafe.Add(a, uint32(p0+dd<<2))) = base.I32_wrap_i64(eG) & 268435455
	qb = 1
	qc = dd + qb
	if qc != av {
		eF = int64(uint64(eG) >> 28)
		dd = qc
		de = de + qb
		goto fP
	}
	goto fx
fQ:
	jN = eF
	gt = df
	p5 = dc
	goto fR
fy:
	di = av
fT:
	yS = *(*int32)(unsafe.Add(a, uint32(e+di&65535<<2)))
	if yS != 0 {
		goto az
	}
	qd = 1
	qe = di - qd
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(qe)
	if qd < base.I32_extend16_s(di) {
		di = qe
		goto fT
	}
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto g
fB:
	wl = 0
	qi = 0
	goto fE
bB:
	qo = dl
	qp = dl
	bg = b + 1580
fU:
	qq = bg - 4
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = 268435455
	*(*int32)(unsafe.Add(a, uint32(qq))) = int32(int64(qr<<(uint(dk)%32))+int64(qp)) & qs
	qt = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = int32(int64(qt<<(uint(dk)%32))+int64(int32(uint32(qr)>>(uint(gw)%32)))) & qs
	gx = int32(uint32(qt) >> (uint(gw) % 32))
	gy = qo + 2
	if dj&32766 != gy {
		qo = gy
		qp = gx
		bg = bg + 8
		goto fU
	}
	if ay&1 == 0 {
		gz = gx
		goto bD
	}
	qu = gy
	qv = gx
	goto bC
bF:
	qA = 2
	qB = int32(uint32(az)>>(uint(qA)%32)) & 8191
	do = 0
fV:
	dp = dm + do
	qC = 4
	dq = dn + do
	yZ = *(*int32)(unsafe.Add(a, uint32(dq+qC)))
	*(*int32)(unsafe.Add(a, uint32(dp+qC))) = yZ
	qD = 8
	y0 = *(*int32)(unsafe.Add(a, uint32(dq+qD)))
	*(*int32)(unsafe.Add(a, uint32(dp+qD))) = y0
	qE = 12
	y1 = *(*int32)(unsafe.Add(a, uint32(dq+qE)))
	*(*int32)(unsafe.Add(a, uint32(dp+qE))) = y1
	gA = 16
	y2 = *(*int32)(unsafe.Add(a, uint32(dq+gA)))
	*(*int32)(unsafe.Add(a, uint32(dp+gA))) = y2
	qF = do + gA
	if qB<<4 != qF {
		do = qF
		goto fV
	}
	if az&3 == 0 {
		goto Y
	}
	qG = qB << (uint(qA) % 32)
	goto bG
bI:
	qM = 2
	qN = int32(uint32(aA)>>(uint(qM)%32)) & 8191
	dt = 0
fW:
	du = dr + dt
	qO = 4
	dv = ds + dt
	y5 = *(*int32)(unsafe.Add(a, uint32(dv+qO)))
	*(*int32)(unsafe.Add(a, uint32(du+qO))) = y5
	qP = 8
	y6 = *(*int32)(unsafe.Add(a, uint32(dv+qP)))
	*(*int32)(unsafe.Add(a, uint32(du+qP))) = y6
	qQ = 12
	y7 = *(*int32)(unsafe.Add(a, uint32(dv+qQ)))
	*(*int32)(unsafe.Add(a, uint32(du+qQ))) = y7
	gD = 16
	y8 = *(*int32)(unsafe.Add(a, uint32(dv+gD)))
	*(*int32)(unsafe.Add(a, uint32(du+gD))) = y8
	qR = dt + gD
	if qN<<4 != qR {
		dt = qR
		goto fW
	}
	if aA&3 == 0 {
		goto Z
	}
	qS = qN << (uint(qM) % 32)
	goto bJ
b:
	gJ = b + 1056
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	q6 = 1
	*(*uint16)(unsafe.Add(a, uint32(gJ))) = uint16(q6)
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = q6
	dx = b + 1056
	dy = 0
	q7 = dy - k
	J = int32(*(*int16)(unsafe.Add(a, uint32(dx))))
	if J == dy {
		goto K
	}
	q8 = base.I32_div_s(q7, int32(28))
	za = int32(*(*uint16)(unsafe.Add(a, uint32(dx)+2)))
	zb = q8 + za
	*(*uint16)(unsafe.Add(a, uint32(dx)+2)) = uint16(zb)
	if 128 <= J {
		goto fX
	}
	if J <= 0 {
		goto K
	}
	q9 = 28
	dz = q7 - q8*q9
	gK = q9 - dz
	ra = b + 1060
	rb = 0
	if J != 1 {
		goto fY
	}
	ri = rb
	rj = dy
fZ:
	rk = ra + rj<<2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = int32(int64(rl<<(uint(dz)%32))+int64(ri)) & 268435455
	gN = int32(uint32(rl) >> (uint(gK) % 32))
f0:
	if gN == 0 {
		goto K
	}
	zc = J + 1
	*(*uint16)(unsafe.Add(a, uint32(dx))) = uint16(zc)
	*(*int32)(unsafe.Add(a, uint32(ra+J<<2))) = gN
K:
	dA = b + 1572
	rm = 1
	gO = 0
	K = int32(*(*int16)(unsafe.Add(a, uint32(dA))))
	if K == gO {
		goto L
	}
	rn = base.I32_div_s(rm, int32(28))
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+2)))
	ze = rn + zd
	*(*uint16)(unsafe.Add(a, uint32(dA)+2)) = uint16(ze)
	if 128 <= K {
		goto f1
	}
	if K <= 0 {
		goto L
	}
	ro = 28
	dB = rm - rn*ro
	gP = ro - dB
	rp = b + 1576
	rq = 0
	if K != 1 {
		goto f2
	}
	rx = rq
	ry = gO
f3:
	rz = rp + ry<<2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = int32(int64(rA<<(uint(dB)%32))+int64(rx)) & 268435455
	gS = int32(uint32(rA) >> (uint(gP) % 32))
f4:
	if gS == 0 {
		goto L
	}
	zf = K + 1
	*(*uint16)(unsafe.Add(a, uint32(dA))) = uint16(zf)
	*(*int32)(unsafe.Add(a, uint32(rp+K<<2))) = gS
L:
	dC = b + 1056
	rB = 1
	gT = 0
	L = int32(*(*int16)(unsafe.Add(a, uint32(dC))))
	if L == gT {
		goto M
	}
	rC = base.I32_div_s(rB, int32(28))
	zg = int32(*(*uint16)(unsafe.Add(a, uint32(dC)+2)))
	zh = rC + zg
	*(*uint16)(unsafe.Add(a, uint32(dC)+2)) = uint16(zh)
	if 128 <= L {
		goto f5
	}
	if L <= 0 {
		goto M
	}
	rD = 28
	dD = rB - rC*rD
	gU = rD - dD
	rE = b + 1060
	rF = 0
	if L != 1 {
		goto f6
	}
	rM = rF
	rN = gT
f7:
	rO = rE + rN<<2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = int32(int64(rP<<(uint(dD)%32))+int64(rM)) & 268435455
	gX = int32(uint32(rP) >> (uint(gU) % 32))
f8:
	if gX == 0 {
		goto M
	}
	zi = L + 1
	*(*uint16)(unsafe.Add(a, uint32(dC))) = uint16(zi)
	*(*int32)(unsafe.Add(a, uint32(rE+L<<2))) = gX
M:
	goto x
bL:
	if base.I32_wrap_i64(n) == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	goto b
bM:
	jU = 0
	q1 = qX
	goto bP
bQ:
	q3 = 128
	if uint32(I) <= uint32(q3) {
		goto f9
	}
	q4 = I
ga:
	jW = jV
	gI = gG<<2 + bh + 4
	q5 = gG
gb:
	*(*int32)(unsafe.Add(a, uint32(gI))) = base.I32_wrap_i64(jW) & 268435455
	dw = q5 + 1
	ww = int64(uint64(jW) >> 28)
	if ww == 0 {
		goto gc
	}
	if dw != q4 {
		jW = ww
		gI = gI + 4
		q5 = dw
		goto gb
	}
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(dw)
	goto bR
f9:
	q4 = q3
	goto ga
gc:
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(dw)
	goto b
fX:
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	bj = b + 1064
	rc = rb
	rd = dy
gd:
	re = bj - 4
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = 268435455
	*(*int32)(unsafe.Add(a, uint32(re))) = int32(int64(rf<<(uint(dz)%32))+int64(rc)) & rg
	rh = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = int32(int64(rh<<(uint(dz)%32))+int64(int32(uint32(rf)>>(uint(gK)%32)))) & rg
	gL = int32(uint32(rh) >> (uint(gK) % 32))
	gM = rd + 2
	if J&32766 != gM {
		bj = bj + 8
		rc = gL
		rd = gM
		goto gd
	}
	if J&1 == 0 {
		gN = gL
		goto f0
	}
	ri = gL
	rj = gM
	goto fZ
f1:
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	bk = b + 1580
	rr = rq
	rs = gO
ge:
	rt = bk - 4
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = 268435455
	*(*int32)(unsafe.Add(a, uint32(rt))) = int32(int64(ru<<(uint(dB)%32))+int64(rr)) & rv
	rw = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = int32(int64(rw<<(uint(dB)%32))+int64(int32(uint32(ru)>>(uint(gP)%32)))) & rv
	gQ = int32(uint32(rw) >> (uint(gP) % 32))
	gR = rs + 2
	if K&32766 != gR {
		bk = bk + 8
		rr = gQ
		rs = gR
		goto ge
	}
	if K&1 == 0 {
		gS = gQ
		goto f4
	}
	rx = gQ
	ry = gR
	goto f3
f5:
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	bl = b + 1064
	rG = rF
	rH = gT
gf:
	rI = bl - 4
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = 268435455
	*(*int32)(unsafe.Add(a, uint32(rI))) = int32(int64(rJ<<(uint(dD)%32))+int64(rG)) & rK
	rL = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = int32(int64(rL<<(uint(dD)%32))+int64(int32(uint32(rJ)>>(uint(gU)%32)))) & rK
	gV = int32(uint32(rL) >> (uint(gU) % 32))
	gW = rH + 2
	if L&32766 != gW {
		bl = bl + 8
		rG = gV
		rH = gW
		goto gf
	}
	if L&1 == 0 {
		gX = gV
		goto f8
	}
	rM = gV
	rN = gW
	goto f7
b0:
	dE = b + 1056
	rQ = 1
	gY = 0
	N = int32(*(*int16)(unsafe.Add(a, uint32(dE))))
	if N == gY {
		goto N
	}
	rR = base.I32_div_s(rQ, int32(28))
	zj = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+2)))
	zk = rR + zj
	*(*uint16)(unsafe.Add(a, uint32(dE)+2)) = uint16(zk)
	if 128 <= N {
		goto gg
	}
	if N <= 0 {
		goto N
	}
	rS = 28
	dF = rQ - rR*rS
	gZ = rS - dF
	rT = b + 1060
	rU = 0
	if N != 1 {
		goto gh
	}
	r1 = rU
	r2 = gY
gi:
	r3 = rT + r2<<2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = int32(int64(r4<<(uint(dF)%32))+int64(r1)) & 268435455
	g2 = int32(uint32(r4) >> (uint(gZ) % 32))
gj:
	if g2 == 0 {
		goto N
	}
	zl = N + 1
	*(*uint16)(unsafe.Add(a, uint32(dE))) = uint16(zl)
	*(*int32)(unsafe.Add(a, uint32(rT+N<<2))) = g2
N:
	dG = b + 1572
	r5 = 1
	g3 = 0
	O = int32(*(*int16)(unsafe.Add(a, uint32(dG))))
	if O == g3 {
		goto O
	}
	r6 = base.I32_div_s(r5, int32(28))
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(dG)+2)))
	zn = r6 + zm
	*(*uint16)(unsafe.Add(a, uint32(dG)+2)) = uint16(zn)
	if 128 <= O {
		goto gk
	}
	if O <= 0 {
		goto O
	}
	r7 = 28
	dH = r5 - r6*r7
	g4 = r7 - dH
	r8 = b + 1576
	r9 = 0
	if O != 1 {
		goto gl
	}
	sg = r9
	sh = g3
gm:
	si = r8 + sh<<2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(si))) = int32(int64(sj<<(uint(dH)%32))+int64(sg)) & 268435455
	g7 = int32(uint32(sj) >> (uint(g4) % 32))
gn:
	if g7 == 0 {
		goto O
	}
	zo = O + 1
	*(*uint16)(unsafe.Add(a, uint32(dG))) = uint16(zo)
	*(*int32)(unsafe.Add(a, uint32(r8+O<<2))) = g7
O:
	dI = b + 24
	sk = 1
	g8 = 0
	P = int32(*(*int16)(unsafe.Add(a, uint32(dI))))
	if P == g8 {
		goto P
	}
	sl = base.I32_div_s(sk, int32(28))
	zp = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+2)))
	zq = sl + zp
	*(*uint16)(unsafe.Add(a, uint32(dI)+2)) = uint16(zq)
	if 128 <= P {
		goto gp
	}
	if P <= 0 {
		goto P
	}
	g9 = 28
	dJ = sk - sl*g9
	ha = g9 - dJ
	sm = b + g9
	sn = 0
	if P != 1 {
		goto gq
	}
	su = sn
	sv = g8
gr:
	sw = sm + sv<<2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = int32(int64(sx<<(uint(dJ)%32))+int64(su)) & 268435455
	hd = int32(uint32(sx) >> (uint(ha) % 32))
gs:
	if hd == 0 {
		goto P
	}
	zr = P + 1
	*(*uint16)(unsafe.Add(a, uint32(dI))) = uint16(zr)
	*(*int32)(unsafe.Add(a, uint32(sm+P<<2))) = hd
P:
	goto b1
gg:
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	bm = b + 1064
	rV = rU
	rW = gY
gt:
	rX = bm - 4
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = 268435455
	*(*int32)(unsafe.Add(a, uint32(rX))) = int32(int64(rY<<(uint(dF)%32))+int64(rV)) & rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = int32(int64(r0<<(uint(dF)%32))+int64(int32(uint32(rY)>>(uint(gZ)%32)))) & rZ
	g0 = int32(uint32(r0) >> (uint(gZ) % 32))
	g1 = rW + 2
	if N&32766 != g1 {
		bm = bm + 8
		rV = g0
		rW = g1
		goto gt
	}
	if N&1 == 0 {
		g2 = g0
		goto gj
	}
	r1 = g0
	r2 = g1
	goto gi
gk:
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	bn = b + 1580
	sa = r9
	sb = g3
gu:
	sc = bn - 4
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = 268435455
	*(*int32)(unsafe.Add(a, uint32(sc))) = int32(int64(sd<<(uint(dH)%32))+int64(sa)) & se
	sf = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = int32(int64(sf<<(uint(dH)%32))+int64(int32(uint32(sd)>>(uint(g4)%32)))) & se
	g5 = int32(uint32(sf) >> (uint(g4) % 32))
	g6 = sb + 2
	if O&32766 != g6 {
		bn = bn + 8
		sa = g5
		sb = g6
		goto gu
	}
	if O&1 == 0 {
		g7 = g5
		goto gn
	}
	sg = g5
	sh = g6
	goto gm
gp:
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	bo = b + 32
	so = sn
	sp = g8
gv:
	sq = bo - 4
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = 268435455
	*(*int32)(unsafe.Add(a, uint32(sq))) = int32(int64(sr<<(uint(dJ)%32))+int64(so)) & ss
	st = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = int32(int64(st<<(uint(dJ)%32))+int64(int32(uint32(sr)>>(uint(ha)%32)))) & ss
	hb = int32(uint32(st) >> (uint(ha) % 32))
	hc = sp + 2
	if P&32766 != hc {
		bo = bo + 8
		so = hb
		sp = hc
		goto gv
	}
	if P&1 == 0 {
		hd = hb
		goto gs
	}
	su = hb
	sv = hc
	goto gr
b3:
	aC = -1
	goto k
b4:
	if br < af {
		hw = -1
		goto ab
	}
	goto b5
b6:
	sD = aB
	goto b7
b8:
	hl = dL
	goto b9
ca:
	aC = 0
	goto k
cc:
	aC = 1
	goto k
cd:
	aC = -1
	goto k
ce:
	sJ = -1
	goto cf
af:
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	dN = b + 1572
	wx = 0
	hx = 0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	if R == hx {
		goto Q
	}
	if base.I32_extend16_s(R) <= 0 {
		goto Q
	}
	hy = base.I32_extend16_s(R)
	if R != 1 {
		goto gw
	}
	wD = wx
	sO = hx
gx:
	sP = b + 1576 + sO<<2
	A9 = int64(*(*uint32)(unsafe.Add(a, uint32(sP))))
	wE = A9*10 + wD
	*(*int32)(unsafe.Add(a, uint32(sP))) = base.I32_wrap_i64(wE) & 268435455
	jY = int64(uint64(wE) >> 28)
gy:
	if jY == 0 {
		goto Q
	}
	if uint32(R) <= 127 {
		goto gz
	}
gA:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	if 0 <= aC {
		goto ch
	}
	goto af
aB:
	hB = b + 540
	hC = b + 24
	dP = int32(*(*int16)(unsafe.Add(a, uint32(hB)+2)))
	sT = int32(*(*int16)(unsafe.Add(a, uint32(hB))))
	aD = dP + sT
	bt = int32(*(*int16)(unsafe.Add(a, uint32(hC)+2)))
	zy = int32(*(*int16)(unsafe.Add(a, uint32(hC))))
	hD = bt + zy
	if aD < hD {
		goto gB
	}
	if hD < aD {
		goto gC
	}
	if bt < dP {
		goto gD
	}
	hE = dP
gE:
	if aD <= hE {
		goto gF
	}
	hF = 2
	aE = aD
	hG = hC + (aD<<(uint(hF)%32) - bt<<(uint(hF)%32))
	hH = hB + sT<<(uint(hF)%32)
	sU = 0
gG:
	hI = 0
	if aE <= dP {
		bu = hI
		goto aC
	}
	if aD < aE {
		bu = 0
		goto aC
	}
	zz = *(*int32)(unsafe.Add(a, uint32(hH)))
	bu = zz
aC:
	if aE <= bt {
		bv = hI
		goto aD
	}
	if hD < aE {
		bv = hI
		goto aD
	}
	zA = *(*int32)(unsafe.Add(a, uint32(hG)))
	bv = zA
aD:
	if uint32(bv) < uint32(bu) {
		goto gH
	}
	sV = sU
gI:
	if uint32(bu) < uint32(bv) {
		goto gJ
	}
	hJ = sV
gK:
	if bu != bv {
		goto gL
	}
	sW = 4
	sX = aE - 1
	if hE < sX {
		aE = sX
		hG = hG - sW
		hH = hH - sW
		sU = hJ
		goto gG
	}
	bw = 0
q:
	dQ = b + 540
	wG = 0
	hK = 0
	S = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	if S == hK {
		goto R
	}
	if base.I32_extend16_s(S) <= 0 {
		goto R
	}
	hL = base.I32_extend16_s(S)
	if S != 1 {
		goto gM
	}
	wM = wG
	s1 = hK
gN:
	s2 = b + 544 + s1<<2
	Bc = int64(*(*uint32)(unsafe.Add(a, uint32(s2))))
	wN = Bc*10 + wM
	*(*int32)(unsafe.Add(a, uint32(s2))) = base.I32_wrap_i64(wN) & 268435455
	j1 = int64(uint64(wN) >> 28)
gO:
	if j1 == 0 {
		goto R
	}
	if uint32(S) <= 127 {
		goto gP
	}
gQ:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	goto aB
gw:
	wy = wx
	bs = b + 1580
	sL = hx
gR:
	sM = bs - 4
	A7 = int64(*(*uint32)(unsafe.Add(a, uint32(sM))))
	wz = 10
	wA = A7*wz + wy
	sN = 268435455
	*(*int32)(unsafe.Add(a, uint32(sM))) = base.I32_wrap_i64(wA) & sN
	A8 = int64(*(*uint32)(unsafe.Add(a, uint32(bs))))
	wB = 28
	wC = A8*wz + int64(uint64(wA)>>(uint(wB)%64))
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.I32_wrap_i64(wC) & sN
	jX = int64(uint64(wC) >> (uint(wB) % 64))
	hz = sL + 2
	if hy&32766 != hz {
		wy = jX
		bs = bs + 8
		sL = hz
		goto gR
	}
	if R&1 == 0 {
		jY = jX
		goto gy
	}
	wD = jX
	sO = hz
	goto gx
gz:
	sQ = 128
	if uint32(R) <= uint32(sQ) {
		goto gS
	}
	sR = R
gT:
	jZ = jY
	hA = hy<<2 + dN + 4
	sS = hy
gU:
	*(*int32)(unsafe.Add(a, uint32(hA))) = base.I32_wrap_i64(jZ) & 268435455
	dO = sS + 1
	wF = int64(uint64(jZ) >> 28)
	if wF == 0 {
		goto gV
	}
	if dO != sR {
		jZ = wF
		hA = hA + 4
		sS = dO
		goto gU
	}
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(dO)
	goto gA
gS:
	sR = sQ
	goto gT
gV:
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(dO)
	goto aB
gB:
	bw = -1
	goto q
gC:
	bw = 1
	goto q
gD:
	hE = bt
	goto gE
gF:
	bw = 0
	goto q
gL:
	bw = hJ
	goto q
gH:
	sV = 1
	goto gI
gJ:
	hJ = -1
	goto gK
aE:
	if bw == 0 {
		goto gW
	}
	dX = b + 24
	wP = 0
	hR = 0
	T = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	if T == hR {
		goto S
	}
	if base.I32_extend16_s(T) <= 0 {
		goto S
	}
	hS = base.I32_extend16_s(T)
	if T != 1 {
		goto gX
	}
	wV = wP
	tl = hR
gY:
	tm = b + 28 + tl<<2
	Bf = int64(*(*uint32)(unsafe.Add(a, uint32(tm))))
	wW = Bf*10 + wV
	*(*int32)(unsafe.Add(a, uint32(tm))) = base.I32_wrap_i64(wW) & 268435455
	j4 = int64(uint64(wW) >> 28)
gZ:
	if j4 == 0 {
		goto S
	}
	if uint32(T) <= 127 {
		goto g0
	}
g1:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	goto aE
gM:
	wH = wG
	bx = b + 548
	sY = hK
g2:
	sZ = bx - 4
	Ba = int64(*(*uint32)(unsafe.Add(a, uint32(sZ))))
	wI = 10
	wJ = Ba*wI + wH
	s0 = 268435455
	*(*int32)(unsafe.Add(a, uint32(sZ))) = base.I32_wrap_i64(wJ) & s0
	Bb = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	wK = 28
	wL = Bb*wI + int64(uint64(wJ)>>(uint(wK)%64))
	*(*int32)(unsafe.Add(a, uint32(bx))) = base.I32_wrap_i64(wL) & s0
	j0 = int64(uint64(wL) >> (uint(wK) % 64))
	hM = sY + 2
	if hL&32766 != hM {
		wH = j0
		bx = bx + 8
		sY = hM
		goto g2
	}
	if S&1 == 0 {
		j1 = j0
		goto gO
	}
	wM = j0
	s1 = hM
	goto gN
gP:
	s3 = 128
	if uint32(S) <= uint32(s3) {
		goto g3
	}
	s4 = S
g4:
	j2 = j1
	hN = hL<<2 + dQ + 4
	s5 = hL
g5:
	*(*int32)(unsafe.Add(a, uint32(hN))) = base.I32_wrap_i64(j2) & 268435455
	dR = s5 + 1
	wO = int64(uint64(j2) >> 28)
	if wO == 0 {
		goto g6
	}
	if dR != s4 {
		j2 = wO
		hN = hN + 4
		s5 = dR
		goto g5
	}
	*(*uint16)(unsafe.Add(a, uint32(dQ))) = uint16(dR)
	goto gQ
g3:
	s4 = s3
	goto g4
g6:
	*(*uint16)(unsafe.Add(a, uint32(dQ))) = uint16(dR)
	goto aE
gW:
	dS = b + 24
	dT = b + 540
	s6 = 0
	zB = int32(*(*uint16)(unsafe.Add(a, uint32(dT)+2)))
	*(*uint16)(unsafe.Add(a, uint32(dS)+2)) = uint16(zB)
	aF = int32(*(*int16)(unsafe.Add(a, uint32(dT))))
	if aF <= s6 {
		goto aF
	}
	if 4 <= uint32(aF) {
		goto g7
	}
	td = s6
g8:
	te = td<<2 + 4
	hP = dT + te
	hQ = dS + te
	tf = aF & 3
g9:
	zG = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = zG
	tg = 4
	th = tf - 1
	if th != 0 {
		hP = hP + tg
		hQ = hQ + tg
		tf = th
		goto g9
	}
aF:
	*(*uint16)(unsafe.Add(a, uint32(dS))) = uint16(aF)
	goto ag
g7:
	s7 = 2
	s8 = int32(uint32(aF)>>(uint(s7)%32)) & 8191
	dU = 0
ha:
	dV = dS + dU
	s9 = 4
	dW = dT + dU
	zC = *(*int32)(unsafe.Add(a, uint32(dW+s9)))
	*(*int32)(unsafe.Add(a, uint32(dV+s9))) = zC
	ta = 8
	zD = *(*int32)(unsafe.Add(a, uint32(dW+ta)))
	*(*int32)(unsafe.Add(a, uint32(dV+ta))) = zD
	tb = 12
	zE = *(*int32)(unsafe.Add(a, uint32(dW+tb)))
	*(*int32)(unsafe.Add(a, uint32(dV+tb))) = zE
	hO = 16
	zF = *(*int32)(unsafe.Add(a, uint32(dW+hO)))
	*(*int32)(unsafe.Add(a, uint32(dV+hO))) = zF
	tc = dU + hO
	if s8<<4 != tc {
		dU = tc
		goto ha
	}
	if aF&3 == 0 {
		goto aF
	}
	td = s8 << (uint(s7) % 32)
	goto g8
aG:
	goto ag
S:
	goto aG
gX:
	wQ = wP
	by = b + 32
	ti = hR
hb:
	tj = by - 4
	Bd = int64(*(*uint32)(unsafe.Add(a, uint32(tj))))
	wR = 10
	wS = Bd*wR + wQ
	tk = 268435455
	*(*int32)(unsafe.Add(a, uint32(tj))) = base.I32_wrap_i64(wS) & tk
	Be = int64(*(*uint32)(unsafe.Add(a, uint32(by))))
	wT = 28
	wU = Be*wR + int64(uint64(wS)>>(uint(wT)%64))
	*(*int32)(unsafe.Add(a, uint32(by))) = base.I32_wrap_i64(wU) & tk
	j3 = int64(uint64(wU) >> (uint(wT) % 64))
	hT = ti + 2
	if hS&32766 != hT {
		wQ = j3
		by = by + 8
		ti = hT
		goto hb
	}
	if T&1 == 0 {
		j4 = j3
		goto gZ
	}
	wV = j3
	tl = hT
	goto gY
g0:
	tn = 128
	if uint32(T) <= uint32(tn) {
		goto hc
	}
	to = T
hd:
	j5 = j4
	hU = hS<<2 + dX + 4
	tp = hS
he:
	*(*int32)(unsafe.Add(a, uint32(hU))) = base.I32_wrap_i64(j5) & 268435455
	dY = tp + 1
	wX = int64(uint64(j5) >> 28)
	if wX == 0 {
		goto hf
	}
	if dY != to {
		j5 = wX
		hU = hU + 4
		tp = dY
		goto he
	}
	*(*uint16)(unsafe.Add(a, uint32(dX))) = uint16(dY)
	goto g1
hc:
	to = tn
	goto hd
hf:
	*(*uint16)(unsafe.Add(a, uint32(dX))) = uint16(dY)
	goto aG
ci:
	aI = -1
	goto l
cj:
	aI = 1
	goto l
ck:
	hY = bz
	goto cl
cm:
	aI = 0
	goto l
cs:
	aI = h3
	goto l
co:
	ts = 1
	goto cp
cq:
	h3 = -1
	goto cr
ct:
	h4 = -1
	goto cu
cv:
	tw = b + 24
	goto y
hg:
	if d1 <= U {
		goto aH
	}
	if aM <= h4 {
		goto aH
	}
	ed = b + 1572
	iJ = b + 1056
	zW = int32(*(*uint16)(unsafe.Add(a, uint32(ed)+2)))
	zX = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	iK = ed
	iL = ed
	iM = zW
	iN = zX
	ee = iK
	bL = iL
	ud = iM
	ue = iN
hh:
	bM = base.I32_extend16_s(ud)
	aN = int32(*(*int16)(unsafe.Add(a, uint32(bL)+2)))
	uf = int32(*(*int16)(unsafe.Add(a, uint32(bL))))
	bN = base.I32_extend16_s(ue) + bM
	iO = aN + uf
	if bN < iO {
		iK = bL
		iL = ee
		iM = aN
		iN = uf
		ee = iK
		bL = iL
		ud = iM
		ue = iN
		goto hh
	}
	ug = 1
	ef = int32(*(*int16)(unsafe.Add(a, uint32(iJ)+2)))
	uh = int32(*(*int16)(unsafe.Add(a, uint32(iJ))))
	ah = ef + uh
	if bN+ug < ah {
		goto hi
	}
	if ah < bN {
		i0 = ug
		goto aI
	}
	if iO <= bM {
		goto hj
	}
hk:
	zY = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+2)))
	if aN < bM {
		goto hl
	}
	ui = zY
hm:
	uj = base.I32_extend16_s(ui)
	if ef < uj {
		goto hn
	}
	iP = uj
ho:
	if ah <= iP {
		goto hp
	}
	eg = 2
	uk = ah << (uint(eg) % 32)
	Z = ah
	iQ = iJ + uh<<(uint(eg)%32)
	iR = ee + uk - bM<<(uint(eg)%32)
	iS = uk + bL - aN<<(uint(eg)%32)
	ul = 0
hq:
	if Z <= bM {
		iT = 0
		goto aJ
	}
	if bN < Z {
		iT = 0
		goto aJ
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = zZ
aJ:
	iU = 0
	if Z <= aN {
		iV = iU
		goto aK
	}
	if iO < Z {
		iV = 0
		goto aK
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iV = z0
aK:
	if Z <= ef {
		iW = iU
		goto aL
	}
	if ah < Z {
		iW = iU
		goto aL
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iW = z1
aL:
	iX = iW + ul
	iY = iT + iV
	if uint32(iX) < uint32(iY) {
		goto hr
	}
	um = iX - iY
	if 1 < uint32(um) {
		goto hs
	}
	iZ = 4
	un = Z - 1
	if iP < un {
		Z = un
		iQ = iQ - iZ
		iR = iR - iZ
		iS = iS - iZ
		ul = um << 28
		goto hq
	}
	if iY != iX {
		goto ht
	}
	uo = 0
hu:
	i0 = uo
aI:
	aO = i0
r:
	if aO < 0 {
		goto h
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	i1 = dZ + z2 - 1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	if aO != 0 {
		goto hv
	}
	if i2&1 == 0 {
		goto h
	}
	z4 = i2 + 1
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(z4)
h:
	z8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ur = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+z8))) = uint8(ur)
	m.G0 = b + 2096
	z9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*uint8)(unsafe.Add(a, uint32(l1+z9))) = uint8(ur)
	goto t
ap:
	goto hg
cw:
	U = -1
	goto m
cx:
	U = 1
	goto m
cy:
	h7 = bC
	goto cz
cA:
	U = 0
	goto m
cG:
	U = ic
	goto m
cC:
	tA = 1
	goto cD
cE:
	ic = -1
	goto cF
cI:
	aM = -1
	goto n
cJ:
	if bH < ag {
		iw = -1
		goto al
	}
	goto cK
cL:
	tI = aL
	goto cM
cN:
	il = d5
	goto cO
cP:
	aM = 0
	goto n
cR:
	aM = 1
	goto n
cS:
	aM = -1
	goto n
cT:
	tO = -1
	goto cU
aM:
	d9 = b + 540
	w7 = 0
	iB = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	if X == iB {
		goto T
	}
	if base.I32_extend16_s(X) <= 0 {
		goto T
	}
	iC = base.I32_extend16_s(X)
	if X != 1 {
		goto hw
	}
	xd = w7
	t0 = iB
hx:
	t1 = b + 544 + t0<<2
	Bl = int64(*(*uint32)(unsafe.Add(a, uint32(t1))))
	xe = Bl*10 + xd
	*(*int32)(unsafe.Add(a, uint32(t1))) = base.I32_wrap_i64(xe) & 268435455
	ka = int64(uint64(xe) >> 28)
hy:
	if ka == 0 {
		goto T
	}
	if uint32(X) <= 127 {
		goto hz
	}
hA:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto aM
cV:
	wZ = wY
	bI = b + 1580
	tP = ix
hB:
	tQ = bI - 4
	Bg = int64(*(*uint32)(unsafe.Add(a, uint32(tQ))))
	w0 = 10
	w1 = Bg*w0 + wZ
	tR = 268435455
	*(*int32)(unsafe.Add(a, uint32(tQ))) = base.I32_wrap_i64(w1) & tR
	Bh = int64(*(*uint32)(unsafe.Add(a, uint32(bI))))
	w2 = 28
	w3 = Bh*w0 + int64(uint64(w1)>>(uint(w2)%64))
	*(*int32)(unsafe.Add(a, uint32(bI))) = base.I32_wrap_i64(w3) & tR
	j6 = int64(uint64(w3) >> (uint(w2) % 64))
	iz = tP + 2
	if iy&32766 != iz {
		wZ = j6
		bI = bI + 8
		tP = iz
		goto hB
	}
	if W&1 == 0 {
		j7 = j6
		goto cX
	}
	w4 = j6
	tS = iz
	goto cW
cY:
	tU = 128
	if uint32(W) <= uint32(tU) {
		goto hC
	}
	tV = W
hD:
	j8 = j7
	iA = iy<<2 + d7 + 4
	tW = iy
hE:
	*(*int32)(unsafe.Add(a, uint32(iA))) = base.I32_wrap_i64(j8) & 268435455
	d8 = tW + 1
	w6 = int64(uint64(j8) >> 28)
	if w6 == 0 {
		goto hF
	}
	if d8 != tV {
		j8 = w6
		iA = iA + 4
		tW = d8
		goto hE
	}
	*(*uint16)(unsafe.Add(a, uint32(d7))) = uint16(d8)
	goto cZ
hC:
	tV = tU
	goto hD
hF:
	*(*uint16)(unsafe.Add(a, uint32(d7))) = uint16(d8)
	goto aM
aN:
	if aI == 0 {
		goto y
	}
	eb = b + 24
	xg = 0
	iF = 0
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if Y == iF {
		goto U
	}
	if base.I32_extend16_s(Y) <= 0 {
		goto U
	}
	iG = base.I32_extend16_s(Y)
	if Y != 1 {
		goto hG
	}
	xm = xg
	t8 = iF
hH:
	t9 = b + 28 + t8<<2
	Bo = int64(*(*uint32)(unsafe.Add(a, uint32(t9))))
	xn = Bo*10 + xm
	*(*int32)(unsafe.Add(a, uint32(t9))) = base.I32_wrap_i64(xn) & 268435455
	kd = int64(uint64(xn) >> 28)
hI:
	if kd == 0 {
		goto U
	}
	if uint32(Y) <= 127 {
		goto hJ
	}
hK:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	goto aN
hw:
	w8 = w7
	bJ = b + 548
	tX = iB
hL:
	tY = bJ - 4
	Bj = int64(*(*uint32)(unsafe.Add(a, uint32(tY))))
	w9 = 10
	xa = Bj*w9 + w8
	tZ = 268435455
	*(*int32)(unsafe.Add(a, uint32(tY))) = base.I32_wrap_i64(xa) & tZ
	Bk = int64(*(*uint32)(unsafe.Add(a, uint32(bJ))))
	xb = 28
	xc = Bk*w9 + int64(uint64(xa)>>(uint(xb)%64))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = base.I32_wrap_i64(xc) & tZ
	j9 = int64(uint64(xc) >> (uint(xb) % 64))
	iD = tX + 2
	if iC&32766 != iD {
		w8 = j9
		bJ = bJ + 8
		tX = iD
		goto hL
	}
	if X&1 == 0 {
		ka = j9
		goto hy
	}
	xd = j9
	t0 = iD
	goto hx
hz:
	t2 = 128
	if uint32(X) <= uint32(t2) {
		goto hM
	}
	t3 = X
hN:
	kb = ka
	iE = iC<<2 + d9 + 4
	t4 = iC
hO:
	*(*int32)(unsafe.Add(a, uint32(iE))) = base.I32_wrap_i64(kb) & 268435455
	ea = t4 + 1
	xf = int64(uint64(kb) >> 28)
	if xf == 0 {
		goto hP
	}
	if ea != t3 {
		kb = xf
		iE = iE + 4
		t4 = ea
		goto hO
	}
	*(*uint16)(unsafe.Add(a, uint32(d9))) = uint16(ea)
	goto hA
hM:
	t3 = t2
	goto hN
hP:
	*(*uint16)(unsafe.Add(a, uint32(d9))) = uint16(ea)
	goto aN
aO:
	goto y
U:
	goto aO
hG:
	xh = xg
	bK = b + 32
	t5 = iF
hQ:
	t6 = bK - 4
	Bm = int64(*(*uint32)(unsafe.Add(a, uint32(t6))))
	xi = 10
	xj = Bm*xi + xh
	t7 = 268435455
	*(*int32)(unsafe.Add(a, uint32(t6))) = base.I32_wrap_i64(xj) & t7
	Bn = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	xk = 28
	xl = Bn*xi + int64(uint64(xj)>>(uint(xk)%64))
	*(*int32)(unsafe.Add(a, uint32(bK))) = base.I32_wrap_i64(xl) & t7
	kc = int64(uint64(xl) >> (uint(xk) % 64))
	iH = t5 + 2
	if iG&32766 != iH {
		xh = kc
		bK = bK + 8
		t5 = iH
		goto hQ
	}
	if Y&1 == 0 {
		kd = kc
		goto hI
	}
	xm = kc
	t8 = iH
	goto hH
hJ:
	ua = 128
	if uint32(Y) <= uint32(ua) {
		goto hR
	}
	ub = Y
hS:
	ke = kd
	iI = iG<<2 + eb + 4
	uc = iG
hT:
	*(*int32)(unsafe.Add(a, uint32(iI))) = base.I32_wrap_i64(ke) & 268435455
	ec = uc + 1
	xo = int64(uint64(ke) >> 28)
	if xo == 0 {
		goto hU
	}
	if ec != ub {
		ke = xo
		iI = iI + 4
		uc = ec
		goto hT
	}
	*(*uint16)(unsafe.Add(a, uint32(eb))) = uint16(ec)
	goto hK
hR:
	ub = ua
	goto hS
hU:
	*(*uint16)(unsafe.Add(a, uint32(eb))) = uint16(ec)
	goto aO
aH:
	if U < d1 {
		goto h
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	up = 1
	uq = dZ + z5 - up
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(uq))))
	z7 = z6 + up
	*(*uint8)(unsafe.Add(a, uint32(uq))) = uint8(z7)
	goto h
hi:
	aO = -1
	goto r
hj:
	if bN < ah {
		i0 = -1
		goto aI
	}
	goto hk
hl:
	ui = aN
	goto hm
hn:
	iP = ef
	goto ho
hp:
	aO = 0
	goto r
hr:
	aO = 1
	goto r
hs:
	aO = -1
	goto r
ht:
	uo = -1
	goto hu
hv:
	z3 = i2 + 1
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(z3)
	goto h
}
func Fn25500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, bC, b, bD, bE, bF, bG, aa, D, bH, c, bI, ab, d, bJ, ac int32
	var e, ad, bK, E, ae, af, ag, ah, F, bL, ai, aj, ak, al, G, x int32
	var l, am, y, H, I, bM, bN, z, n, bO, bP, bQ, bR, bS, bT, bU int32
	var o, bV, bW, bX, bY, bZ, b0, b1, p, b2, b3, b4, b5, b6, an, b7 int32
	var b8, b9, ca, q, cb, cc, cd, ce, cf, cg, ch, r, ci, cj, ck, cl int32
	var cm, cn, co, cp, J, s, cq, cr, cs, ct, cu, cv, cw, t, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, ao, i, j, cG, cH, cI, ap, K, L int32
	var cJ, cK, cL, cM, aq, ar, as, at, cN, cO, cP, au, cQ, cR, cS, u int32
	var cT, av, aw, cU, ax, ay, cV, cW, cX, cY, cZ, c0, c1, az, c2, c3 int32
	var c4, v, c5, c6, c7, c8, c9, aA, da, db, dc, aB, dd, de, df, w int32
	var dg, dh, di, k, A, dj, dk, dl, dm, dn, do, dp, aC, aD, N, dq int32
	var aE, aF, O, dr, aG, aH, ds, dt, aI, aJ, P, du, aK, aL, Q, dv int32
	var aM, aN, dw, g, dx, dy, dz, dA, dB, aO, dC, R, aP, aQ, h, B int32
	var dD, S, dE, C, dF, dG, dH, dI, dJ, dK, aR, aS, dL, aT, aU, dM int32
	var aV, aW, dN, dO, aX, aY, dP, aZ, a0, dQ, a1, a2, dR, dS, f, dT int32
	var dU, a3, a4, dV, a5, a6, dW, a7, a8, dX, dY, a9, ba, dZ, bb, bc int32
	var d0, bd, be, d1, d2, T, d3, bf, d4, d5, d6, bg, d7, bh, U, d8 int32
	var V, bi, d9, ea, eb, bj, ec, ed, bk, ee, ef, eg, eh, ei, ej, bl int32
	var ek, el, em, en, eo, ep, W, eq, bm, er, es, et, bn, eu, bo, X int32
	var ev, Y, bp, ew, ex, bq, ey, br, ez, eA, bs, eB, eC, eD, eE, eF int32
	var eG, eH, eI, bt, eJ, eK, eL, eM, eN, eO, bu, eP, eQ, eR, eS, bv int32
	var eT, bw, bx, eU, eV, eW, eX, eY, eZ, e0, by, e1, e2, e3, e4, bz int32
	var bA, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr int32
	var bB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b5, cl, cA, cV, cX, c8, db, dk, dn, d5, d9, ef, ei, eo, es, ew
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = eC, eH, eK, eN, eU, e2, e6, e8, fe, fh, fk, fm, fo, fq
	Z = 0
	bC = m.G0
	b = bC - 464
	m.G0 = b
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bD == Z {
		goto C
	}
	bF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 24307284
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bG {
	case 0:
		aa = 9355702
		goto g
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 464
	return l2
C:
	Fn26629(m, l2)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		goto h
	}
a:
	return 0
i:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bH != 0 {
		goto F
	}
	c = 8454269
G:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bI {
	case 0:
		ab = 9355702
		goto j
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = aa
	goto i
D:
	aa = l1 + 5
	goto g
E:
	D = l1 + 5
	goto i
F:
	c = D
	goto G
k:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bJ {
	case 0:
		ac = 9355702
		goto l
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = ab
	goto k
H:
	ab = l1 + 9
	goto j
I:
	d = l1 + 17
	goto k
m:
	ad = 9355702
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bK {
	case 0:
		G = ad
		goto e
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = ac
	goto m
J:
	ac = l1 + 14
	goto l
K:
	e = l1 + 23
	goto m
n:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = 0
	y = base.B2i32(l != am)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	I = base.B2i32(H != am)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bN != 1 {
		goto N
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 277
	*(*uint16)(unsafe.Add(a, uint32(b)+276)) = uint16(z)
	if H == z {
		goto o
	}
	if l == 0 {
		goto o
	}
	n = b + 380
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	if c == 0 {
		goto O
	}
	bO = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bO
P:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bR = Fn25397(m, b+268, bP, bQ, b+204)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn25400(m, bR, 95, b+204)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	o = b + 372
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if d == 0 {
		goto Q
	}
	bV = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bV
R:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = Fn25397(m, bT, bW, bX, b+204)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn25400(m, bY, 95, b+204)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	p = b + 364
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	if e == 0 {
		goto S
	}
	b2 = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b2
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = Fn25397(m, b0, b3, b4, b+204)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	an = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if an < b7 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn25501(m, l0, b8, b+388, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if ca&1 != 0 {
		goto f
	}
	i = an
	j = Z
b:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	if cG != 0 {
		goto U
	}
V:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	if uint32(ap) < 32 {
		K = i
		L = j
		goto p
	}
	if ap&1 == 0 {
		aq = i
		ar = j
		goto q
	}
	K = i
	L = j
p:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	Fn25501(m, l0, c, b+388, base.B2i32(cJ == 768))
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if cL&1 == 0 {
		aq = K
		ar = L
		goto q
	}
	Fn26629(m, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
W:
	fq = Fn26647(m, b+388)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto h
e:
	x = G
	goto n
L:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if ak != 0 {
		goto X
	}
	al = 9355702
Y:
	G = al
	goto e
M:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ae == 0 {
		G = ad
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if af != 0 {
		goto Z
	}
	ag = 9355702
	ah = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ah != 0 {
		goto aa
	}
	F = ag
ab:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bL == 64 {
		goto ac
	}
	ai = F
ad:
	aj = ai
ae:
	x = aj + ae
	goto n
Z:
	aj = af
	goto ae
aa:
	F = ah
	goto ab
ac:
	ai = ag
	goto ad
X:
	al = l1 + ak + 19
	goto Y
q:
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(as)
	at = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = at
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if aq&1 != 0 {
		goto af
	}
ag:
	if ar != 0 {
		goto ah
	}
ai:
	if bM&255 != 0 {
		goto aj
	}
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(b)+272)))
	if aC < 0 {
		goto al
	}
	aD = aC >> 5
am:
	N = l0 + 336
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	if aE < 0 {
		goto an
	}
	aF = aE >> 5
ao:
	O = l0 + 400
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if aG < 0 {
		goto ap
	}
	aH = aG >> 5
aq:
	Fn26678(m, b+268, aD, N, aF, O, aH)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(b)+272)))
	if aI < 0 {
		goto ar
	}
	aJ = aI >> 5
as:
	P = l0 + 464
	du = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	if aK < 0 {
		goto at
	}
	aL = aK >> 5
au:
	Q = l0 + 528
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	if aM < 0 {
		goto av
	}
	aN = aM >> 5
aw:
	Fn26678(m, b+268, aJ, P, aL, Q, aN)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g = Fn25545(m, l1, b+200)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < dy {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 24307284
	dz = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	aO = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, g, 0, b+200)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if aO != 0 {
		goto ax
	}
ay:
	e2 = Fn26647(m, b+136)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
r:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	if 32 <= uint32(e4) {
		goto az
	}
	e6 = Fn26653(m, l2, b+388)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
aA:
	e8 = Fn25499(m, l0, 0, l2)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
aB:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	m.T0[fb].(func(*base.Module, int32))(m, g)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
c:
	fm = Fn26647(m, b+204)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = Fn26647(m, b+268)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto W
N:
	K = I
	L = y
	goto p
s:
	i = I
	j = ao
	goto b
t:
	s = b + 340
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	if c == 0 {
		goto aC
	}
	cq = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cq
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = Fn25397(m, b+268, cr, cs, b+204)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn25400(m, ct, 95, b+204)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	t = b + 332
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	if e == 0 {
		goto aE
	}
	cx = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cx
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = Fn25397(m, cv, cy, cz, b+204)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if 0 < cC {
		goto aG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn25501(m, l0, cD, b+388, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	ao = cF & base.B2i32(l&255 != 0)
	goto s
u:
	if l != 0 {
		goto t
	}
	ao = 0
	goto s
f:
	q = b + 356
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if c == 0 {
		goto aH
	}
	cb = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cb
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = Fn25397(m, b+268, cc, cd, b+204)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn25400(m, ce, 95, b+204)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	r = b + 348
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if d == 0 {
		goto aJ
	}
	ci = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ci
aK:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cl = Fn25397(m, cg, cj, ck, b+204)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if 0 < cn {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn25501(m, l0, co, b+388, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	if J&1 == 0 {
		goto aL
	}
	if l != 0 {
		goto t
	}
	i = J
	j = y
	goto b
o:
	if H == 0 {
		goto u
	}
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto T
aH:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto aK
aL:
	i = J
	j = y
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	goto aF
aG:
	i = I
	j = y
	goto b
U:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn25407(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto V
aM:
	Fn26629(m, l2)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = Fn26647(m, u)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto c
af:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if cN == 513 {
		goto aN
	}
aO:
	au = l0 + 44
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if cQ == 768 {
		goto aP
	}
	Fn25495(m, au, 8501914, 0, d, b+204)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
v:
	u = Fn26640(m, b+136, b+204)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if av&1 != 0 {
		goto aM
	}
	aw = 0
	cU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ax = base.I32_extend16_s(av)
	if ax < aw {
		goto aQ
	}
	ay = ax >> 5
aR:
	cV = Fn26686(m, b+268, u, aw, ay)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = Fn26647(m, u)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ag
aN:
	Fn25495(m, l0+44, 8448288, 0, d, b+204)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if cP&1 == 0 {
		goto v
	}
	goto aO
aP:
	Fn25494(m, au, 8501914, 0, d, b+204)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto v
aQ:
	ay = cU
	goto aR
aS:
	Fn26629(m, l2)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = Fn26647(m, v)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto c
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if cZ == 513 {
		goto aT
	}
aU:
	az = l0 + 84
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if c2 == 768 {
		goto aV
	}
	Fn25495(m, az, 8550043, 0, e, b+204)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
w:
	v = Fn26640(m, b+136, b+204)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if c6&1 != 0 {
		goto aS
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	if uint32(c7) <= 31 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	aA = b + 268
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn25958(m, l0+124, b+8, 2, aA, b+80)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
aX:
	db = Fn26647(m, v)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ai
aT:
	Fn25495(m, l0+84, 8448314, 0, e, b+204)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if c1&1 == 0 {
		goto w
	}
	goto aU
aV:
	Fn25494(m, az, 8550043, 0, e, b+204)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto w
aW:
	c8 = Fn26641(m, b+268, v, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aX
aY:
	Fn26629(m, l2)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = Fn26647(m, w)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
aj:
	aB = l0 + 44
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if dd == 768 {
		goto aZ
	}
	Fn25495(m, aB, 8506766, 0, x, b+204)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
a0:
	w = Fn26640(m, b+136, b+204)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if dh&1 != 0 {
		goto aY
	}
	di = m.G0
	k = di - 16
	m.G0 = k
	A = b + 268
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if uint32(dj) <= 31 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	Fn25958(m, l0+124, k+8, 2, A, k+4)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
a2:
	m.G0 = k + 16
	dn = Fn26647(m, w)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ak
aZ:
	Fn25494(m, aB, 8506766, 0, x, b+204)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto a0
a1:
	dk = Fn26641(m, A, w, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a2
al:
	aD = dp
	goto am
an:
	aF = dq
	goto ao
ap:
	aH = dr
	goto aq
ar:
	aJ = dt
	goto as
at:
	aL = du
	goto au
av:
	aN = dv
	goto aw
ax:
	R = l0 + 124
	aP = l0 + 44
	aQ = b + 14
	h = aO
a3:
	B = b + 72
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	if h == 0 {
		goto a4
	}
	dD = Fn27955(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dD
a5:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 89
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(S)
	dE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if S < dE {
		goto x
	}
	bB = *(*int64)(unsafe.Add(a, uint32(B)))
	C = b + 8
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(C))) = 23948564
	*(*int32)(unsafe.Add(a, uint32(C))) = 23941996
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn25547(m, l1, b, C, b+200)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dG <= 0 {
		goto a6
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if el == 0 {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn25407(m, em)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
x:
	eo = Fn26647(m, b+136)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto aB
a4:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 0
	goto a5
d:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if eW != 0 {
		goto a7
	}
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	by = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, g, 0, b+200)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if by != 0 {
		h = by
		goto a3
	}
	goto ay
y:
	W = Fn26638(m, b+8, h, -1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+208)))
	if bm&1 != 0 {
		goto a9
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if bn&1 == 0 {
		goto ba
	}
bb:
	ew = Fn26647(m, W)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
z:
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	Fn25957(m, l0+260, b+204, f, b+8, b+200)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	if uint32(eG) <= 31 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = b + 8
	bt = b + 268
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 0
	Fn25958(m, R, b+456, 2, bt, b+452)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
bd:
	eK = Fn26647(m, b+8)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto d
a6:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if dH == 768 {
		goto be
	}
	Fn25495(m, aP, 8497038, 0, h, b+204)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
bf:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(b)+208)))
	if aR < 0 {
		goto bg
	}
	aS = aR >> 5
bh:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	if aT < 0 {
		goto bi
	}
	aU = aT >> 5
bj:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if aV < 0 {
		goto bk
	}
	aW = aV >> 5
bl:
	Fn26678(m, b+204, aS, N, aU, O, aW)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(b)+208)))
	if aX < 0 {
		goto bm
	}
	aY = aX >> 5
bn:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	if aZ < 0 {
		goto bo
	}
	a0 = aZ >> 5
bp:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	if a1 < 0 {
		goto bq
	}
	a2 = a1 >> 5
br:
	Fn26678(m, b+204, aY, P, a0, Q, a2)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = Fn25502(m, l0, h, dS, b+136, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+140)))
	if a3 < 0 {
		goto bs
	}
	a4 = a3 >> 5
bt:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	if a5 < 0 {
		goto bu
	}
	a6 = a5 >> 5
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if a7 < 0 {
		goto bw
	}
	a8 = a7 >> 5
bx:
	Fn26678(m, f, a4, N, a6, O, a8)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+140)))
	if a9 < 0 {
		goto by
	}
	ba = a9 >> 5
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	if bb < 0 {
		goto bA
	}
	bc = bb >> 5
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	if bd < 0 {
		goto bC
	}
	be = bd >> 5
bD:
	Fn26678(m, f, ba, P, bc, Q, be)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = Fn26638(m, b+8, d2, -1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+140)))
	if bf&1 != 0 {
		goto bE
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if bg&1 == 0 {
		goto bF
	}
bG:
	d9 = Fn26647(m, T)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
A:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	if uint32(eh) <= 31 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bl = b + 268
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 0
	Fn25958(m, R, b+8, 2, bl, b+456)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto d
be:
	Fn25494(m, aP, 8497038, 0, h, b+204)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bf
bg:
	aS = dK
	goto bh
bi:
	aU = dL
	goto bj
bk:
	aW = dM
	goto bl
bm:
	aY = dO
	goto bn
bo:
	a0 = dP
	goto bp
bq:
	a2 = dQ
	goto br
bs:
	a4 = dU
	goto bt
bu:
	a6 = dV
	goto bv
bw:
	a8 = dW
	goto bx
by:
	ba = dY
	goto bz
bA:
	bc = dZ
	goto bB
bC:
	be = d0
	goto bD
bE:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	d5 = Fn26647(m, T)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d4&1 == 0 {
		goto A
	}
	goto y
bI:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V&2 != 0 {
		goto bJ
	}
	bj = eb
bK:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ed&2 != 0 {
		goto bL
	}
	bk = ec
bM:
	ee = Fn27942(m, bk, bj, U<<1)
	a = m.M
	ef = Fn26647(m, T)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ee == 0 {
		goto y
	}
	goto A
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bh = base.I32_extend16_s(bf)
	if bh < 0 {
		goto bN
	}
	U = bh >> 5
bO:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = base.I32_extend16_s(bg)
	if V < 0 {
		goto bP
	}
	bi = V >> 5
bQ:
	if U == bi {
		goto bI
	}
	goto bG
bN:
	U = d7
	goto bO
bP:
	bi = d8
	goto bQ
bJ:
	bj = aQ
	goto bK
bL:
	bk = f + 6
	goto bM
bH:
	ei = Fn26641(m, b+268, f, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto d
B:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	if uint32(eM) <= 31 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 204
	bu = b + 268
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 0
	Fn25958(m, R, b+8, 2, bu, b+456)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
bS:
	eQ = 61
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(eQ)
	eR = Fn26628(m, b+268, b+8, 0, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bv = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bw = int32(*(*int16)(unsafe.Add(a, uint32(b)+140)))
	if bw < bv {
		goto bT
	}
	bx = bw >> 5
bU:
	eU = Fn26686(m, eR, f, bv, bx)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto d
a9:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	es = Fn26647(m, W)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if er&1 == 0 {
		goto z
	}
	goto B
bV:
	bq = b + 204
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y&2 != 0 {
		goto bW
	}
	br = ey
bX:
	ez = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+4)))
	if eA&2 != 0 {
		goto bY
	}
	bs = ez
bZ:
	eB = Fn27942(m, bs, br, X<<1)
	a = m.M
	eC = Fn26647(m, W)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eB == 0 {
		goto B
	}
	goto z
ba:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bo = base.I32_extend16_s(bm)
	if bo < 0 {
		goto b0
	}
	X = bo >> 5
b1:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = base.I32_extend16_s(bn)
	if Y < 0 {
		goto b2
	}
	bp = Y >> 5
b3:
	if X == bp {
		goto bV
	}
	goto bb
b0:
	X = eu
	goto b1
b2:
	bp = ev
	goto b3
bW:
	br = aQ
	goto bX
bY:
	bs = b + 210
	goto bZ
bc:
	eH = Fn26641(m, b+268, b+8, 0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto bd
bR:
	eN = Fn26641(m, b+268, b+204, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bS
bT:
	bx = eT
	goto bU
a7:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn25407(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto a8
az:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if bz&1 != 0 {
		goto b4
	}
	bA = bz & 30
b5:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bA)
	Fn25957(m, l0+192, b+388, b+268, l2, b+200)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto aA
b4:
	bA = 2
	goto b5
}
func Fn27400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c8, j, bD, r, A, s, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var u, v, bN, bO, w, bP, bQ, bR, bS, bT, bU, bV, B, bW, h, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, C int32
	var i, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, x, y, D, cu, z, cv, cw, cx, cy, cz, cA, cB int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var E, cC, b, d, e, F, dp, k, G, cD, H, l, I, J, n, K int64
	var L, cE, N, dq, O, cF, P, Q, R, S, T, U, V, cG, W, dr int64
	var X, cH, Y, Z, aa, ab, ac, ad, cI, ae, ds, af, cJ, ag, ah, ai int64
	var aj, ak, al, am, cK, an, cL, ao, ap, aq, ar, as, at, au, cM, av int64
	var cN, aw, ax, ay, az, aA, aB, cO, aC, cP, aD, aE, aF, aG, aH, cQ int64
	var aI, cR, aJ, cS, c, f, g, aK, dt, o, aL, cT, aM, p, aN, aO int64
	var q, aP, aQ, cU, aR, du, aS, cV, aT, aU, aV, aW, aX, aY, aZ, cW int64
	var a0, dv, a1, cX, a2, a3, a4, a5, a6, a7, cY, a8, dw, a9, cZ, ba int64
	var bb, bc, bd, be, bf, bg, c0, bh, c1, bi, bj, bk, bl, bm, bn, bo int64
	var c2, bp, c3, bq, br, bs, bt, bu, bv, c4, bw, c5, bx, by, bz, bA int64
	var bB, c6, bC, c7, dx, dy, dz, dA, dB, dC, dD, dE int64
	c8 = m.G0
	j = c8 - 2048
	m.G0 = j
	bD = 1024
	base.MemoryCopy(m, j+bD, l1, bD)
	r = -1024
	for {
		A = 1024
		s = j + A + r
		bE = s + A
		c9 = *(*int64)(unsafe.Add(a, uint32(bE)))
		t = l0 + r
		da = *(*int64)(unsafe.Add(a, uint32(t+A)))
		*(*int64)(unsafe.Add(a, uint32(bE))) = c9 ^ da
		bF = 1032
		bG = s + bF
		db = *(*int64)(unsafe.Add(a, uint32(bG)))
		dc = *(*int64)(unsafe.Add(a, uint32(t+bF)))
		*(*int64)(unsafe.Add(a, uint32(bG))) = db ^ dc
		bH = 1040
		bI = s + bH
		dd = *(*int64)(unsafe.Add(a, uint32(bI)))
		de = *(*int64)(unsafe.Add(a, uint32(t+bH)))
		*(*int64)(unsafe.Add(a, uint32(bI))) = dd ^ de
		bJ = 1048
		bK = s + bJ
		df = *(*int64)(unsafe.Add(a, uint32(bK)))
		dg = *(*int64)(unsafe.Add(a, uint32(t+bJ)))
		*(*int64)(unsafe.Add(a, uint32(bK))) = df ^ dg
		bL = r + 32
		if bL != 0 {
			r = bL
			continue
		}
		break
		break
	}
	bM = 1024
	base.MemoryCopy(m, j, j+bM, bM)
	u = -1024
	for {
		v = u + j
		bN = 1024
		bO = v + bN
		dh = *(*int64)(unsafe.Add(a, uint32(bO)))
		w = u + l2
		di = *(*int64)(unsafe.Add(a, uint32(w+bN)))
		*(*int64)(unsafe.Add(a, uint32(bO))) = dh ^ di
		bP = 1032
		bQ = v + bP
		dj = *(*int64)(unsafe.Add(a, uint32(bQ)))
		dk = *(*int64)(unsafe.Add(a, uint32(w+bP)))
		*(*int64)(unsafe.Add(a, uint32(bQ))) = dj ^ dk
		bR = 1040
		bS = v + bR
		dl = *(*int64)(unsafe.Add(a, uint32(bS)))
		dm = *(*int64)(unsafe.Add(a, uint32(w+bR)))
		*(*int64)(unsafe.Add(a, uint32(bS))) = dl ^ dm
		bT = 1048
		bU = v + bT
		dn = *(*int64)(unsafe.Add(a, uint32(bU)))
		do = *(*int64)(unsafe.Add(a, uint32(w+bT)))
		*(*int64)(unsafe.Add(a, uint32(bU))) = dn ^ do
		bV = u + 32
		if bV != 0 {
			u = bV
			continue
		}
		break
		break
	}
	B = 0
	for {
		bW = 1024
		h = j + bW + B
		bX = h + 56
		E = *(*int64)(unsafe.Add(a, uint32(bX)))
		bY = h + 24
		cC = *(*int64)(unsafe.Add(a, uint32(bY)))
		b = 1
		d = 8589934590
		e = 4294967295
		F = E + cC + cC<<(uint(b)%64)&d*(E&e)
		bZ = h + 120
		dp = *(*int64)(unsafe.Add(a, uint32(bZ)))
		k = 32
		G = base.I64_rotl(F^dp, k)
		b0 = h + 88
		cD = *(*int64)(unsafe.Add(a, uint32(b0)))
		H = G + cD + cD<<(uint(b)%64)&d*(G&e)
		l = 40
		I = base.I64_rotl(H^E, l)
		J = I + F + I&e*(F<<(uint(b)%64)&d)
		n = 48
		K = base.I64_rotl(J^G, n)
		b1 = h + 40
		L = *(*int64)(unsafe.Add(a, uint32(b1)))
		b2 = h + 8
		cE = *(*int64)(unsafe.Add(a, uint32(b2)))
		N = L + cE + cE<<(uint(b)%64)&d*(L&e)
		b3 = h + 104
		dq = *(*int64)(unsafe.Add(a, uint32(b3)))
		O = base.I64_rotl(N^dq, k)
		b4 = h + 72
		cF = *(*int64)(unsafe.Add(a, uint32(b4)))
		P = O + cF + cF<<(uint(b)%64)&d*(O&e)
		Q = base.I64_rotl(P^L, l)
		R = Q + N + Q&e*(N<<(uint(b)%64)&d)
		S = base.I64_rotl(R^O, n)
		T = S + P + S&e*(P<<(uint(b)%64)&d)
		U = base.I64_rotl(T^Q, b)
		b5 = h + 32
		V = *(*int64)(unsafe.Add(a, uint32(b5)))
		cG = *(*int64)(unsafe.Add(a, uint32(h)))
		W = V + cG + cG<<(uint(b)%64)&d*(V&e)
		b6 = h + 96
		dr = *(*int64)(unsafe.Add(a, uint32(b6)))
		X = base.I64_rotl(W^dr, k)
		b7 = h - -64
		cH = *(*int64)(unsafe.Add(a, uint32(b7)))
		Y = X + cH + cH<<(uint(b)%64)&d*(X&e)
		Z = base.I64_rotl(Y^V, l)
		aa = Z + W + Z&e*(W<<(uint(b)%64)&d)
		ab = U + aa + U&e*(aa<<(uint(b)%64)&d)
		ac = base.I64_rotl(K^ab, k)
		b8 = h + 48
		ad = *(*int64)(unsafe.Add(a, uint32(b8)))
		b9 = h + 16
		cI = *(*int64)(unsafe.Add(a, uint32(b9)))
		ae = ad + cI + cI<<(uint(b)%64)&d*(ad&e)
		ca = h + 112
		ds = *(*int64)(unsafe.Add(a, uint32(ca)))
		af = base.I64_rotl(ae^ds, k)
		cb = h + 80
		cJ = *(*int64)(unsafe.Add(a, uint32(cb)))
		ag = af + cJ + cJ<<(uint(b)%64)&d*(af&e)
		ah = base.I64_rotl(ag^ad, l)
		ai = ah + ae + ah&e*(ae<<(uint(b)%64)&d)
		aj = base.I64_rotl(ai^af, n)
		ak = aj + ag + aj&e*(ag<<(uint(b)%64)&d)
		al = ac + ak + ac&e*(ak<<(uint(b)%64)&d)
		am = base.I64_rotl(al^U, l)
		cK = am + ab + am&e*(ab<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(h))) = cK
		an = base.I64_rotl(cK^ac, n)
		*(*int64)(unsafe.Add(a, uint32(bZ))) = an
		cL = an + al + an&e*(al<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(cb))) = cL
		*(*int64)(unsafe.Add(a, uint32(b1))) = base.I64_rotl(am^cL, b)
		ao = K + H + K&e*(H<<(uint(b)%64)&d)
		ap = base.I64_rotl(ak^ah, b)
		aq = ap + R + ap&e*(R<<(uint(b)%64)&d)
		ar = base.I64_rotl(aa^X, n)
		as = base.I64_rotl(aq^ar, k)
		at = ao + as + ao<<(uint(b)%64)&d*(as&e)
		au = base.I64_rotl(at^ap, l)
		cM = au + aq + au&e*(aq<<(uint(b)%64)&d)
		av = base.I64_rotl(cM^as, n)
		*(*int64)(unsafe.Add(a, uint32(b6))) = av
		*(*int64)(unsafe.Add(a, uint32(b2))) = cM
		cN = av + at + av&e*(at<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b0))) = cN
		*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_rotl(cN^au, b)
		aw = base.I64_rotl(ao^I, b)
		ax = aw + ai + aw&e*(ai<<(uint(b)%64)&d)
		ay = base.I64_rotl(ax^S, k)
		az = ar + Y + ar&e*(Y<<(uint(b)%64)&d)
		aA = ay + az + ay&e*(az<<(uint(b)%64)&d)
		aB = base.I64_rotl(aA^aw, l)
		cO = aB + ax + aB&e*(ax<<(uint(b)%64)&d)
		aC = base.I64_rotl(cO^ay, n)
		*(*int64)(unsafe.Add(a, uint32(b3))) = aC
		*(*int64)(unsafe.Add(a, uint32(b9))) = cO
		cP = aC + aA + aC&e*(aA<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b7))) = cP
		*(*int64)(unsafe.Add(a, uint32(bX))) = base.I64_rotl(cP^aB, b)
		aD = base.I64_rotl(az^Z, b)
		aE = J + aD + J<<(uint(b)%64)&d*(aD&e)
		aF = base.I64_rotl(aE^aj, k)
		aG = aF + T + aF&e*(T<<(uint(b)%64)&d)
		aH = base.I64_rotl(aG^aD, l)
		cQ = aH + aE + aH&e*(aE<<(uint(b)%64)&d)
		aI = base.I64_rotl(cQ^aF, n)
		*(*int64)(unsafe.Add(a, uint32(ca))) = aI
		*(*int64)(unsafe.Add(a, uint32(bY))) = cQ
		cR = aG + aI + aI&e*(aG<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b4))) = cR
		*(*int64)(unsafe.Add(a, uint32(b5))) = base.I64_rotl(aH^cR, b)
		cc = B + 128
		if cc != bW {
			B = cc
			continue
		}
		break
		break
	}
	C = 0
	for {
		i = j + 1024 + C
		cd = i + 392
		aJ = *(*int64)(unsafe.Add(a, uint32(cd)))
		ce = i + 136
		cS = *(*int64)(unsafe.Add(a, uint32(ce)))
		c = 1
		f = 8589934590
		g = 4294967295
		aK = aJ + cS + cS<<(uint(c)%64)&f*(aJ&g)
		cf = i + 904
		dt = *(*int64)(unsafe.Add(a, uint32(cf)))
		o = 32
		aL = base.I64_rotl(aK^dt, o)
		cg = i + 648
		cT = *(*int64)(unsafe.Add(a, uint32(cg)))
		aM = aL + cT + cT<<(uint(c)%64)&f*(aL&g)
		p = 40
		aN = base.I64_rotl(aM^aJ, p)
		aO = aN + aK + aN&g*(aK<<(uint(c)%64)&f)
		q = 48
		aP = base.I64_rotl(aO^aL, q)
		ch = i + 264
		aQ = *(*int64)(unsafe.Add(a, uint32(ch)))
		ci = i + 8
		cU = *(*int64)(unsafe.Add(a, uint32(ci)))
		aR = aQ + cU + cU<<(uint(c)%64)&f*(aQ&g)
		cj = i + 776
		du = *(*int64)(unsafe.Add(a, uint32(cj)))
		aS = base.I64_rotl(aR^du, o)
		ck = i + 520
		cV = *(*int64)(unsafe.Add(a, uint32(ck)))
		aT = aS + cV + cV<<(uint(c)%64)&f*(aS&g)
		aU = base.I64_rotl(aT^aQ, p)
		aV = aU + aR + aU&g*(aR<<(uint(c)%64)&f)
		aW = base.I64_rotl(aV^aS, q)
		aX = aW + aT + aW&g*(aT<<(uint(c)%64)&f)
		aY = base.I64_rotl(aX^aU, c)
		cl = i + 256
		aZ = *(*int64)(unsafe.Add(a, uint32(cl)))
		cW = *(*int64)(unsafe.Add(a, uint32(i)))
		a0 = aZ + cW + cW<<(uint(c)%64)&f*(aZ&g)
		cm = i + 768
		dv = *(*int64)(unsafe.Add(a, uint32(cm)))
		a1 = base.I64_rotl(a0^dv, o)
		cn = i + 512
		cX = *(*int64)(unsafe.Add(a, uint32(cn)))
		a2 = a1 + cX + cX<<(uint(c)%64)&f*(a1&g)
		a3 = base.I64_rotl(a2^aZ, p)
		a4 = a3 + a0 + a3&g*(a0<<(uint(c)%64)&f)
		a5 = aY + a4 + aY&g*(a4<<(uint(c)%64)&f)
		a6 = base.I64_rotl(aP^a5, o)
		co = i + 384
		a7 = *(*int64)(unsafe.Add(a, uint32(co)))
		cp = 128
		cq = i + cp
		cY = *(*int64)(unsafe.Add(a, uint32(cq)))
		a8 = a7 + cY + cY<<(uint(c)%64)&f*(a7&g)
		cr = i + 896
		dw = *(*int64)(unsafe.Add(a, uint32(cr)))
		a9 = base.I64_rotl(a8^dw, o)
		cs = i + 640
		cZ = *(*int64)(unsafe.Add(a, uint32(cs)))
		ba = a9 + cZ + cZ<<(uint(c)%64)&f*(a9&g)
		bb = base.I64_rotl(ba^a7, p)
		bc = bb + a8 + bb&g*(a8<<(uint(c)%64)&f)
		bd = base.I64_rotl(bc^a9, q)
		be = bd + ba + bd&g*(ba<<(uint(c)%64)&f)
		bf = a6 + be + a6&g*(be<<(uint(c)%64)&f)
		bg = base.I64_rotl(bf^aY, p)
		c0 = bg + a5 + bg&g*(a5<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(i))) = c0
		bh = base.I64_rotl(c0^a6, q)
		*(*int64)(unsafe.Add(a, uint32(cf))) = bh
		c1 = bh + bf + bh&g*(bf<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(cs))) = c1
		*(*int64)(unsafe.Add(a, uint32(ch))) = base.I64_rotl(bg^c1, c)
		bi = aP + aM + aP&g*(aM<<(uint(c)%64)&f)
		bj = base.I64_rotl(be^bb, c)
		bk = bj + aV + bj&g*(aV<<(uint(c)%64)&f)
		bl = base.I64_rotl(a4^a1, q)
		bm = base.I64_rotl(bk^bl, o)
		bn = bi + bm + bi<<(uint(c)%64)&f*(bm&g)
		bo = base.I64_rotl(bn^bj, p)
		c2 = bo + bk + bo&g*(bk<<(uint(c)%64)&f)
		bp = base.I64_rotl(c2^bm, q)
		*(*int64)(unsafe.Add(a, uint32(cm))) = bp
		*(*int64)(unsafe.Add(a, uint32(ci))) = c2
		c3 = bp + bn + bp&g*(bn<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(cg))) = c3
		*(*int64)(unsafe.Add(a, uint32(co))) = base.I64_rotl(c3^bo, c)
		bq = base.I64_rotl(bi^aN, c)
		br = bq + bc + bq&g*(bc<<(uint(c)%64)&f)
		bs = base.I64_rotl(br^aW, o)
		bt = bl + a2 + bl&g*(a2<<(uint(c)%64)&f)
		bu = bs + bt + bs&g*(bt<<(uint(c)%64)&f)
		bv = base.I64_rotl(bu^bq, p)
		c4 = bv + br + bv&g*(br<<(uint(c)%64)&f)
		bw = base.I64_rotl(c4^bs, q)
		*(*int64)(unsafe.Add(a, uint32(cj))) = bw
		*(*int64)(unsafe.Add(a, uint32(cq))) = c4
		c5 = bw + bu + bw&g*(bu<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(cn))) = c5
		*(*int64)(unsafe.Add(a, uint32(cd))) = base.I64_rotl(c5^bv, c)
		bx = base.I64_rotl(bt^a3, c)
		by = aO + bx + aO<<(uint(c)%64)&f*(bx&g)
		bz = base.I64_rotl(by^bd, o)
		bA = bz + aX + bz&g*(aX<<(uint(c)%64)&f)
		bB = base.I64_rotl(bA^bx, p)
		c6 = bB + by + bB&g*(by<<(uint(c)%64)&f)
		bC = base.I64_rotl(c6^bz, q)
		*(*int64)(unsafe.Add(a, uint32(cr))) = bC
		*(*int64)(unsafe.Add(a, uint32(ce))) = c6
		c7 = bA + bC + bC&g*(bA<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(ck))) = c7
		*(*int64)(unsafe.Add(a, uint32(cl))) = base.I64_rotl(bB^c7, c)
		ct = C + 16
		if ct != cp {
			C = ct
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, l2, j, int32(1024))
	x = -1024
	for {
		y = x + l2
		D = 1024
		cu = y + D
		dx = *(*int64)(unsafe.Add(a, uint32(cu)))
		z = j + D + x
		dy = *(*int64)(unsafe.Add(a, uint32(z+D)))
		*(*int64)(unsafe.Add(a, uint32(cu))) = dx ^ dy
		cv = 1032
		cw = y + cv
		dz = *(*int64)(unsafe.Add(a, uint32(cw)))
		dA = *(*int64)(unsafe.Add(a, uint32(z+cv)))
		*(*int64)(unsafe.Add(a, uint32(cw))) = dz ^ dA
		cx = 1040
		cy = y + cx
		dB = *(*int64)(unsafe.Add(a, uint32(cy)))
		dC = *(*int64)(unsafe.Add(a, uint32(z+cx)))
		*(*int64)(unsafe.Add(a, uint32(cy))) = dB ^ dC
		cz = 1048
		cA = y + cz
		dD = *(*int64)(unsafe.Add(a, uint32(cA)))
		dE = *(*int64)(unsafe.Add(a, uint32(z+cz)))
		*(*int64)(unsafe.Add(a, uint32(cA))) = dD ^ dE
		cB = x + 32
		if cB != 0 {
			x = cB
			continue
		}
		break
		break
	}
	m.G0 = j + 2048
	return
}
func Fn27405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var c, g, hP, l, br, hQ, d, E, hR, hS, hT, hU, cV, hV, cW, hW int32
	var hX, hY, hZ, bs, cX, bt, h0, cY, cZ, bu, h, bv, h1, h2, c0, c1 int32
	var c2, c3, c4, bw, bx, b, c5, j, h3, c6, by, bz, h4, bA, bB, h5 int32
	var h6, c7, h7, h8, c8, h9, c9, ia, da, bC, db, ib, ic, id, ie, dc int32
	var ig, ih, ii, dd, bD, F, ij, de, df, as, bE, dg, G, bF, dh, ik int32
	var il, di, im, dj, in, dk, bG, H, io, dl, dm, at, bH, dn, I, bI int32
	var do, ip, iq, dp, ir, dq, is, dr, bJ, J, it, ds, dt, au, bK, du int32
	var K, bL, dv, iu, iv, dw, iw, dx, ix, dy, bM, L, iy, dz, dA, av int32
	var bN, dB, N, bO, dC, iz, iA, dD, iB, dE, dF, bP, O, iC, dG, dH int32
	var aw, bQ, dI, P, bR, dJ, iD, iE, dK, iF, dL, dM, bS, Q, iG, dN int32
	var dO, ax, bT, dP, R, bU, dQ, iH, iI, dR, iJ, dS, dT, iK, dU, bV int32
	var S, iL, dV, dW, ay, bW, dX, T, bX, dY, iM, iN, dZ, iO, d0, d1 int32
	var d2, bY, U, iP, d3, d4, az, bZ, d5, V, b0, d6, iQ, iR, d7, iS int32
	var d8, iT, iU, d9, aA, iV, n, ea, eb, o, iW, aB, iX, iY, iZ, b1 int32
	var ec, b2, ed, i0, i1, ee, ef, eg, i2, eh, b3, W, i3, ei, ej, aC int32
	var b4, ek, X, b5, el, i4, i5, em, i6, en, eo, ep, b6, Y, i7, eq int32
	var er, aD, b7, es, Z, b8, et, i8, i9, eu, ja, ev, ew, jb, ex, b9 int32
	var aa, jc, ey, ez, aE, ca, eA, ab, cb, eB, jd, je, eC, jf, eD, eE int32
	var eF, cc, ac, jg, eG, eH, aF, cd, eI, ad, ce, eJ, jh, ji, eK, jj int32
	var eL, jk, jl, eM, aG, jm, p, eN, eO, q, jn, aH, jo, jp, jq, cf int32
	var eP, cg, eQ, jr, js, eR, eS, eT, jt, eU, ch, ae, ju, eV, eW, aI int32
	var ci, eX, af, cj, eY, jv, jw, eZ, jx, e0, e1, e2, ck, ag, jy, e3 int32
	var e4, aJ, cl, e5, ah, cm, e6, jz, jA, e7, jB, e8, jC, jD, jE, ai int32
	var r, jF, aK, jG, jH, jI, e9, fa, jJ, fb, aL, cn, jK, jL, jM, jN int32
	var aM, aN, fc, aO, fd, fe, ff, fg, jO, jP, jQ, jR, aP, aQ, aR, fh int32
	var fi, jS, jT, aj, s, jU, aS, jV, jW, jX, fj, jY, ak, t, jZ, aT int32
	var j0, j1, j2, fk, aU, co, j3, cp, fl, j4, e, al, fm, j5, fn, cq int32
	var fo, fp, j6, fq, cr, fr, fs, j7, ft, cs, fu, fv, j8, fw, ct, fx int32
	var j9, fy, ka, am, kb, k, cu, kc, fz, fA, fB, fC, cv, fD, aV, fE int32
	var an, aW, fF, fG, fH, fI, fJ, fK, fL, fM, cw, kd, ke, kf, kg, ao int32
	var u, kh, aX, ki, kj, kk, fN, kl, ap, v, km, aY, kn, ko, kp, fO int32
	var kq, fP, kr, ks, fQ, kt, fR, ku, fS, cx, fT, aq, kv, w, fU, fV int32
	var x, kw, aZ, kx, ky, kz, cy, fW, cz, fX, kA, kB, fY, fZ, cA, kC int32
	var f, kD, f0, f1, kE, kF, kG, kH, f2, kI, f3, kJ, kK, kL, kM, cB int32
	var f4, cC, kN, f5, f6, cD, i, kO, kP, f7, a0, f8, f9, ga, gb, kQ int32
	var a1, gc, cE, gd, cF, cG, ge, kR, a2, gf, kS, gg, a3, gh, gi, gj int32
	var gk, kT, a4, gl, cH, gm, cI, cJ, gn, kU, a5, gp, kV, gq, a6, gr int32
	var gs, gt, gu, kW, a7, gv, cK, gw, cL, cM, gx, kX, a8, gy, kY, gz int32
	var a9, gA, gB, gC, gD, kZ, gE, cN, gF, k0, k1, k2, k3, gG, gH, gI int32
	var k4, gJ, k5, k6, k7, k8, gK, ar, k9, y, gL, gM, z, la, ba, lb int32
	var lc, ld, cO, gN, cP, gO, le, lf, gP, gQ, lg, A, gR, gS, B, lh int32
	var bb, li, lj, lk, cQ, gT, cR, gU, ll, lm, gV, gW, ln, C, gX, gY int32
	var D, lo, bc, lp, lq, lr, cS, gZ, cT, g0, ls, lt, g1, g2, cU, g3 int32
	var g4, bd, g5, g6, lu, g7, be, g8, g9, lv, ha, bf, hb, hc, lw, hd int64
	var bg, he, hf, lx, hg, bh, hh, hi, ly, hj, bi, hk, hl, lz, hm, bj int64
	var hn, ho, lA, hp, hq, bk, hr, hs, lB, ht, bl, hu, hv, lC, hw, hx int64
	var bm, hy, hz, lD, hA, bn, hB, hC, lE, hD, hE, bo, hF, hG, lF, hH int64
	var bp, hI, hJ, lG, hK, hL, bq, hM, hN, lH, hO, lI, lJ, lK, lL, lM int64
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, ma, mb, mc int64
	var md, me, mf, mg, mh, mi int64
	_, _ = ig, jC
	c = m.G0
	g = c + -64
	m.G0 = g
	if l7 != 0 {
		goto K
	}
L:
	l = Fn27977(m, l8)
	a = m.M
	if l == 0 {
		goto M
	}
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = g4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = g4
	br = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = br
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l0
	hQ = m.G0
	d = hQ - 48
	m.G0 = d
	E = c + -60
	if E == br {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(E)))
	if hR == 0 {
		goto O
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	if uint32(hS) < 16 {
		goto P
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	if hT != 0 {
		goto k
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if hU == 0 {
		goto k
	}
	h = -18
a:
	if h != 0 {
		aq = h
		goto h
	}
	if uint32(l11-3) < 4294967294 {
		aq = -26
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l11
	bv = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bv
	h1 = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h2
	c0 = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	c1 = bv << 3
	if uint32(c1) < uint32(c0) {
		goto Q
	}
	c2 = c1
R:
	c3 = 2
	c4 = bv << (uint(c3) % 32)
	bw = base.I32_div_u_s(c2, c4)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bw << (uint(c3) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c4 * bw
	bx = m.G0
	b = (bx - 1152) & -64
	m.G0 = b
	c5 = -25
	j = d + 4
	if j == 0 {
		aU = c5
		goto f
	}
	if E == 0 {
		aU = c5
		goto f
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c6 = Fn27977(m, h3<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c6
	if c6 == 0 {
		aU = -22
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if by == 0 {
		goto i
	}
	bz = by << 10
	h4 = base.I32_div_u_s(bz, by)
	if h4 != 1024 {
		goto i
	}
	bA = Fn27977(m, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(bA))) = 0
	bB = Fn27977(m, bz|63)
	a = m.M
	if bB != 0 {
		goto S
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn27978(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
i:
	h6 = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if h6&4 == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c7 != 0 {
		goto T
	}
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if c8 == 0 {
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn27483(m, c8, h9<<3)
	a = m.M
l:
	c9 = d + 8
	ia = *(*int32)(unsafe.Add(a, uint32(c9)))
	Fn27978(m, ia)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC == da {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(bC)))
	if db == 0 {
		goto m
	}
	Fn27978(m, db)
	a = m.M
m:
	Fn27978(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.G0 = bx
	co = -22
V:
	if co != 0 {
		aq = co
		goto h
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j3 != 0 {
		goto W
	}
X:
	am = d + 4
	kb = m.G0
	k = kb - 2048
	m.G0 = k
	if E == 0 {
		goto n
	}
	if am == 0 {
		goto n
	}
	cu = 1024
	kc = *(*int32)(unsafe.Add(a, uint32(am)))
	fz = *(*int32)(unsafe.Add(a, uint32(kc+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	fB = fA << 10
	base.MemoryCopy(m, k+cu, fz+fB-cu, cu)
	fC = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if 2 <= uint32(fC) {
		goto Y
	}
Z:
	cw = 1024
	base.MemoryCopy(m, k, k+cw, cw)
	kd = *(*int32)(unsafe.Add(a, uint32(E)))
	ke = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	Fn27398(m, kd, ke, k, cw)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto d
	}
	kg = m.G0
	ao = kg - 16
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = k + 1024
	u = 0
aa:
	kh = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(kh+u))) = uint8(aX)
	ki = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*uint8)(unsafe.Add(a, uint32(ki+u+1))) = uint8(aX)
	kj = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*uint8)(unsafe.Add(a, uint32(kj+u+2))) = uint8(aX)
	kk = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*uint8)(unsafe.Add(a, uint32(kk+u+3))) = uint8(aX)
	fN = u + 4
	if 1024 != fN {
		u = fN
		goto aa
	}
	kl = m.G0
	ap = kl - 16
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = k
	v = 0
ab:
	km = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(km+v))) = uint8(aY)
	kn = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*uint8)(unsafe.Add(a, uint32(kn+v+1))) = uint8(aY)
	ko = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*uint8)(unsafe.Add(a, uint32(ko+v+2))) = uint8(aY)
	kp = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*uint8)(unsafe.Add(a, uint32(kp+v+3))) = uint8(aY)
	fO = v + 4
	if 1024 != fO {
		v = fO
		goto ab
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if kq&4 == 0 {
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(am)))
	if fP != 0 {
		goto ac
	}
ad:
	fQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if fQ == 0 {
		goto o
	}
	kt = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn27483(m, fQ, kt<<3)
	a = m.M
o:
	fR = d + 8
	ku = *(*int32)(unsafe.Add(a, uint32(fR)))
	Fn27978(m, ku)
	a = m.M
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if cx == fS {
		goto p
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fT == 0 {
		goto p
	}
	Fn27978(m, fT)
	a = m.M
p:
	Fn27978(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
n:
	m.G0 = k + 2048
	aq = 0
h:
	m.G0 = d + 48
	if aq != 0 {
		goto ae
	}
	if l9 == 0 {
		goto j
	}
	if l10 == 0 {
		goto j
	}
	cA = c + -60
	kC = m.G0
	f = kC - 32
	m.G0 = f
	switch l11 - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		ar = -31
	}
g:
	m.G0 = f + 32
	if ar == 0 {
		goto j
	}
	k9 = m.G0
	y = k9 - 16
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	if l8 == 0 {
		goto q
	}
	gL = l8 & 3
	gM = 0
	if 4 <= uint32(l8) {
		goto ah
	}
	gN = gM
ai:
	cP = gN
	gO = gL
aj:
	le = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lf = 0
	*(*uint8)(unsafe.Add(a, uint32(le+cP))) = uint8(lf)
	gP = 1
	gQ = gO - gP
	if gQ != 0 {
		cP = cP + gP
		gO = gQ
		goto aj
	}
q:
	lg = m.G0
	A = lg - 16
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l9
	if l10 == 0 {
		goto r
	}
	gR = l10 & 3
	gS = 0
	if 4 <= uint32(l10) {
		goto ak
	}
	gT = gS
al:
	cR = gT
	gU = gR
am:
	ll = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(ll+cR))) = uint8(lm)
	gV = 1
	gW = gU - gV
	if gW != 0 {
		cR = cR + gV
		gU = gW
		goto am
	}
r:
	cU = -31
s:
	Fn27978(m, l)
	a = m.M
	g3 = cU
an:
	m.G0 = g - -64
	return g3
K:
	Fn27474(m, l7, l8)
	a = m.M
	hP = m.ExcPending
	if hP == 0 {
		goto L
	}
d:
	return 0
M:
	g3 = -22
	goto an
N:
	h = -25
	goto a
O:
	h = -1
	goto a
P:
	h = -2
	goto a
k:
	cV = *(*int32)(unsafe.Add(a, uint32(c+-40)))
	hV = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	if hV == 0 {
		goto ao
	}
	if uint32(cV) < 8 {
		goto ap
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	if hW != 0 {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c+-32)))
	if hX == 0 {
		goto t
	}
	h = -20
	goto a
ao:
	if cV != 0 {
		goto aq
	}
	cW = -6
ar:
	h = cW
	goto a
aq:
	cW = -19
	goto ar
ap:
	h = -6
	goto a
t:
	hY = *(*int32)(unsafe.Add(a, uint32(c+-28)))
	if hY != 0 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c+-24)))
	if hZ != 0 {
		h = -21
		goto a
	}
as:
	bs = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	if bs == 0 {
		goto at
	}
	if 16777215 < uint32(bs) {
		goto au
	}
	cX = -14
	bt = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	if uint32(bt) < 8 {
		bu = cX
		goto u
	}
	if 2097152 < uint32(bt) {
		goto av
	}
	if uint32(bt) < uint32(bs<<3) {
		bu = cX
		goto u
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	if h0 == 0 {
		goto aw
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	if cY == 0 {
		goto ax
	}
	if 16777215 < uint32(cY) {
		goto ay
	}
	cZ = 0
az:
	bu = cZ
u:
	h = bu
	goto a
at:
	h = -16
	goto a
au:
	h = -17
	goto a
av:
	h = -15
	goto a
aw:
	h = -12
	goto a
ax:
	h = -28
	goto a
ay:
	cZ = -29
	goto az
Q:
	c2 = c0
	goto R
f:
	m.G0 = bx
	co = aU
	goto V
S:
	ib = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = bB
	ic = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ic+4))) = (bB + 63) & -64
	id = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(id+8))) = bz
	ie = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dc = 0
	ig = Fn27351(m, b+128, dc, dc, 64)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ii
	dd = b + 128
	bD = b + 224
	F = b + 480
	ij = *(*int32)(unsafe.Add(a, uint32(F)))
	de = dd - -64
	df = b + 200
	as = b + 124
	bd = 4
	bE = ij
aA:
	dg = bD + bE
	G = 256 - bE
	g5 = base.I64_extend_i32_u(G)
	if uint64(bd) <= uint64(g5) {
		goto aB
	}
	if G != 0 {
		goto aC
	}
aD:
	il = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = il + G
	g6 = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(de))) = g6 + 128
	lu = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(df))) = lu + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(g6)))
	Fn27348(m, dd, bD)
	a = m.M
	di = 128
	base.MemoryCopy(m, bD, b+352, di)
	im = *(*int32)(unsafe.Add(a, uint32(F)))
	dj = im - di
	*(*int32)(unsafe.Add(a, uint32(F))) = dj
	g7 = bd - g5
	if g7 != 0 {
		as = as + G
		bd = g7
		bE = dj
		goto aA
	}
aE:
	in = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = in
	dk = b + 128
	bG = b + 224
	H = b + 480
	io = *(*int32)(unsafe.Add(a, uint32(H)))
	dl = dk - -64
	dm = b + 200
	at = b + 124
	be = 4
	bH = io
aF:
	dn = bG + bH
	I = 256 - bH
	g8 = base.I64_extend_i32_u(I)
	if uint64(be) <= uint64(g8) {
		goto aG
	}
	if I != 0 {
		goto aH
	}
aI:
	iq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = iq + I
	g9 = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(dl))) = g9 + 128
	lv = *(*int64)(unsafe.Add(a, uint32(dm)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = lv + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(g9)))
	Fn27348(m, dk, bG)
	a = m.M
	dp = 128
	base.MemoryCopy(m, bG, b+352, dp)
	ir = *(*int32)(unsafe.Add(a, uint32(H)))
	dq = ir - dp
	*(*int32)(unsafe.Add(a, uint32(H))) = dq
	ha = be - g8
	if ha != 0 {
		at = at + I
		be = ha
		bH = dq
		goto aF
	}
aJ:
	is = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = is
	dr = b + 128
	bJ = b + 224
	J = b + 480
	it = *(*int32)(unsafe.Add(a, uint32(J)))
	ds = dr - -64
	dt = b + 200
	au = b + 124
	bf = 4
	bK = it
aK:
	du = bJ + bK
	K = 256 - bK
	hb = base.I64_extend_i32_u(K)
	if uint64(bf) <= uint64(hb) {
		goto aL
	}
	if K != 0 {
		goto aM
	}
aN:
	iv = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = iv + K
	hc = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ds))) = hc + 128
	lw = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = lw + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hc)))
	Fn27348(m, dr, bJ)
	a = m.M
	dw = 128
	base.MemoryCopy(m, bJ, b+352, dw)
	iw = *(*int32)(unsafe.Add(a, uint32(J)))
	dx = iw - dw
	*(*int32)(unsafe.Add(a, uint32(J))) = dx
	hd = bf - hb
	if hd != 0 {
		au = au + K
		bf = hd
		bK = dx
		goto aK
	}
aO:
	ix = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ix
	dy = b + 128
	bM = b + 224
	L = b + 480
	iy = *(*int32)(unsafe.Add(a, uint32(L)))
	dz = dy - -64
	dA = b + 200
	av = b + 124
	bg = 4
	bN = iy
aP:
	dB = bM + bN
	N = 256 - bN
	he = base.I64_extend_i32_u(N)
	if uint64(bg) <= uint64(he) {
		goto aQ
	}
	if N != 0 {
		goto aR
	}
aS:
	iA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = iA + N
	hf = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = hf + 128
	lx = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = lx + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hf)))
	Fn27348(m, dy, bM)
	a = m.M
	dD = 128
	base.MemoryCopy(m, bM, b+352, dD)
	iB = *(*int32)(unsafe.Add(a, uint32(L)))
	dE = iB - dD
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	hg = bg - he
	if hg != 0 {
		av = av + N
		bg = hg
		bN = dE
		goto aP
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 19
	dF = b + 128
	bP = b + 224
	O = b + 480
	iC = *(*int32)(unsafe.Add(a, uint32(O)))
	dG = dF - -64
	dH = b + 200
	aw = b + 124
	bh = 4
	bQ = iC
aU:
	dI = bP + bQ
	P = 256 - bQ
	hh = base.I64_extend_i32_u(P)
	if uint64(bh) <= uint64(hh) {
		goto aV
	}
	if P != 0 {
		goto aW
	}
aX:
	iE = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = iE + P
	hi = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(dG))) = hi + 128
	ly = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(dH))) = ly + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hi)))
	Fn27348(m, dF, bP)
	a = m.M
	dK = 128
	base.MemoryCopy(m, bP, b+352, dK)
	iF = *(*int32)(unsafe.Add(a, uint32(O)))
	dL = iF - dK
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	hj = bh - hh
	if hj != 0 {
		aw = aw + P
		bh = hj
		bQ = dL
		goto aU
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ie
	dM = b + 128
	bS = b + 224
	Q = b + 480
	iG = *(*int32)(unsafe.Add(a, uint32(Q)))
	dN = dM - -64
	dO = b + 200
	ax = b + 124
	bi = 4
	bT = iG
aZ:
	dP = bS + bT
	R = 256 - bT
	hk = base.I64_extend_i32_u(R)
	if uint64(bi) <= uint64(hk) {
		goto a0
	}
	if R != 0 {
		goto a1
	}
a2:
	iI = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = iI + R
	hl = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(dN))) = hl + 128
	lz = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(dO))) = lz + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hl)))
	Fn27348(m, dM, bS)
	a = m.M
	dR = 128
	base.MemoryCopy(m, bS, b+352, dR)
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	dS = iJ - dR
	*(*int32)(unsafe.Add(a, uint32(Q))) = dS
	hm = bi - hk
	if hm != 0 {
		ax = ax + R
		bi = hm
		bT = dS
		goto aZ
	}
a3:
	dT = c + -48
	iK = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iK
	dU = b + 128
	bV = b + 224
	S = b + 480
	iL = *(*int32)(unsafe.Add(a, uint32(S)))
	dV = dU - -64
	dW = b + 200
	ay = b + 124
	bj = 4
	bW = iL
a4:
	dX = bV + bW
	T = 256 - bW
	hn = base.I64_extend_i32_u(T)
	if uint64(bj) <= uint64(hn) {
		goto a5
	}
	if T != 0 {
		goto a6
	}
a7:
	iN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = iN + T
	ho = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(dV))) = ho + 128
	lA = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(dW))) = lA + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(ho)))
	Fn27348(m, dU, bV)
	a = m.M
	dZ = 128
	base.MemoryCopy(m, bV, b+352, dZ)
	iO = *(*int32)(unsafe.Add(a, uint32(S)))
	d0 = iO - dZ
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	hp = bj - hn
	if hp != 0 {
		ay = ay + T
		bj = hp
		bW = d0
		goto a4
	}
a8:
	d1 = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	if d1 == 0 {
		goto v
	}
	d2 = b + 128
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(dT))))
	if hq != 0 {
		goto a9
	}
w:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if iT&1 == 0 {
		goto v
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	d9 = c + -48
	aA = *(*int32)(unsafe.Add(a, uint32(d9)))
	iV = m.G0
	n = iV - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iU
	if aA == 0 {
		goto x
	}
	ea = aA & 3
	eb = 0
	if 4 <= uint32(aA) {
		goto ba
	}
	ec = eb
bb:
	b2 = ec
	ed = ea
bc:
	i0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(i0+b2))) = uint8(i1)
	ee = 1
	ef = ed - ee
	if ef != 0 {
		b2 = b2 + ee
		ed = ef
		goto bc
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
v:
	eg = c + -40
	i2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i2
	eh = b + 128
	b3 = b + 224
	W = b + 480
	i3 = *(*int32)(unsafe.Add(a, uint32(W)))
	ei = eh - -64
	ej = b + 200
	aC = b + 124
	bl = 4
	b4 = i3
bd:
	ek = b3 + b4
	X = 256 - b4
	hu = base.I64_extend_i32_u(X)
	if uint64(bl) <= uint64(hu) {
		goto be
	}
	if X != 0 {
		goto bf
	}
bg:
	i5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i5 + X
	hv = *(*int64)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(ei))) = hv + 128
	lC = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = lC + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hv)))
	Fn27348(m, eh, b3)
	a = m.M
	em = 128
	base.MemoryCopy(m, b3, b+352, em)
	i6 = *(*int32)(unsafe.Add(a, uint32(W)))
	en = i6 - em
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	hw = bl - hu
	if hw != 0 {
		aC = aC + X
		bl = hw
		b4 = en
		goto bd
	}
bh:
	eo = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	if eo != 0 {
		goto bi
	}
bj:
	ew = c + -32
	jb = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jb
	ex = b + 128
	b9 = b + 224
	aa = b + 480
	jc = *(*int32)(unsafe.Add(a, uint32(aa)))
	ey = ex - -64
	ez = b + 200
	aE = b + 124
	bn = 4
	ca = jc
bk:
	eA = b9 + ca
	ab = 256 - ca
	hB = base.I64_extend_i32_u(ab)
	if uint64(bn) <= uint64(hB) {
		goto bl
	}
	if ab != 0 {
		goto bm
	}
bn:
	je = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = je + ab
	hC = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(ey))) = hC + 128
	lE = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(ez))) = lE + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hC)))
	Fn27348(m, ex, b9)
	a = m.M
	eC = 128
	base.MemoryCopy(m, b9, b+352, eC)
	jf = *(*int32)(unsafe.Add(a, uint32(aa)))
	eD = jf - eC
	*(*int32)(unsafe.Add(a, uint32(aa))) = eD
	hD = bn - hB
	if hD != 0 {
		aE = aE + ab
		bn = hD
		ca = eD
		goto bk
	}
bo:
	eE = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	if eE == 0 {
		goto y
	}
	eF = b + 128
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(ew))))
	if hE != 0 {
		goto bp
	}
z:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if jk&2 == 0 {
		goto y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	eM = c + -32
	aG = *(*int32)(unsafe.Add(a, uint32(eM)))
	jm = m.G0
	p = jm - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = jl
	if aG == 0 {
		goto A
	}
	eN = aG & 3
	eO = 0
	if 4 <= uint32(aG) {
		goto bq
	}
	eP = eO
br:
	cg = eP
	eQ = eN
bs:
	jr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(jr+cg))) = uint8(js)
	eR = 1
	eS = eQ - eR
	if eS != 0 {
		cg = cg + eR
		eQ = eS
		goto bs
	}
A:
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
y:
	eT = c + -24
	jt = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jt
	eU = b + 128
	ch = b + 224
	ae = b + 480
	ju = *(*int32)(unsafe.Add(a, uint32(ae)))
	eV = eU - -64
	eW = b + 200
	aI = b + 124
	bp = 4
	ci = ju
bt:
	eX = ch + ci
	af = 256 - ci
	hI = base.I64_extend_i32_u(af)
	if uint64(bp) <= uint64(hI) {
		goto bu
	}
	if af != 0 {
		goto bv
	}
bw:
	jw = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = jw + af
	hJ = *(*int64)(unsafe.Add(a, uint32(eV)))
	*(*int64)(unsafe.Add(a, uint32(eV))) = hJ + 128
	lG = *(*int64)(unsafe.Add(a, uint32(eW)))
	*(*int64)(unsafe.Add(a, uint32(eW))) = lG + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hJ)))
	Fn27348(m, eU, ch)
	a = m.M
	eZ = 128
	base.MemoryCopy(m, ch, b+352, eZ)
	jx = *(*int32)(unsafe.Add(a, uint32(ae)))
	e0 = jx - eZ
	*(*int32)(unsafe.Add(a, uint32(ae))) = e0
	hK = bp - hI
	if hK != 0 {
		aI = aI + af
		bp = hK
		ci = e0
		goto bt
	}
bx:
	e1 = *(*int32)(unsafe.Add(a, uint32(c+-28)))
	if e1 != 0 {
		goto by
	}
bz:
	jC = Fn27353(m, b+128, b+48, 64)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto d
	}
	jE = m.G0
	ai = jE - 16
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b + 112
	r = 0
bA:
	jF = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(jF+r))) = uint8(aK)
	jG = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*uint8)(unsafe.Add(a, uint32(jG+r+1))) = uint8(aK)
	jH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*uint8)(unsafe.Add(a, uint32(jH+r+2))) = uint8(aK)
	jI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*uint8)(unsafe.Add(a, uint32(jI+r+3))) = uint8(aK)
	e9 = r + 4
	if 8 != e9 {
		r = e9
		goto bA
	}
	fa = d + 32
	jJ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if jJ != 0 {
		goto bB
	}
bC:
	jT = m.G0
	aj = jT - 16
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b + 128
	s = 0
bD:
	jU = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(jU+s))) = uint8(aS)
	jV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*uint8)(unsafe.Add(a, uint32(jV+s+1))) = uint8(aS)
	jW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*uint8)(unsafe.Add(a, uint32(jW+s+2))) = uint8(aS)
	jX = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*uint8)(unsafe.Add(a, uint32(jX+s+3))) = uint8(aS)
	fj = s + 4
	if 1024 != fj {
		s = fj
		goto bD
	}
	jY = m.G0
	ak = jY - 16
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b + 48
	t = 0
bE:
	jZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(jZ+t))) = uint8(aT)
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(j0+t+1))) = uint8(aT)
	j1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(j1+t+2))) = uint8(aT)
	j2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(j2+t+3))) = uint8(aT)
	fk = t + 4
	if 72 != fk {
		t = fk
		goto bE
	}
	aU = 0
	goto f
T:
	h7 = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	h8 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Fn27483(m, h7, h8<<10)
	a = m.M
	goto U
aB:
	bF = base.I32_wrap_i64(bd)
	if bF != 0 {
		goto bF
	}
bG:
	dh = b + 480
	ik = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik + bF
	goto aE
bF:
	base.MemoryCopy(m, dg, as, bF)
	goto bG
aC:
	base.MemoryCopy(m, dg, as, G)
	goto aD
aG:
	bI = base.I32_wrap_i64(be)
	if bI != 0 {
		goto bH
	}
bI:
	do = b + 480
	ip = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = ip + bI
	goto aJ
bH:
	base.MemoryCopy(m, dn, at, bI)
	goto bI
aH:
	base.MemoryCopy(m, dn, at, I)
	goto aI
aL:
	bL = base.I32_wrap_i64(bf)
	if bL != 0 {
		goto bJ
	}
bK:
	dv = b + 480
	iu = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = iu + bL
	goto aO
bJ:
	base.MemoryCopy(m, du, au, bL)
	goto bK
aM:
	base.MemoryCopy(m, du, au, K)
	goto aN
aQ:
	bO = base.I32_wrap_i64(bg)
	if bO != 0 {
		goto bL
	}
bM:
	dC = b + 480
	iz = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = iz + bO
	goto aT
bL:
	base.MemoryCopy(m, dB, av, bO)
	goto bM
aR:
	base.MemoryCopy(m, dB, av, N)
	goto aS
aV:
	bR = base.I32_wrap_i64(bh)
	if bR != 0 {
		goto bN
	}
bO:
	dJ = b + 480
	iD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iD + bR
	goto aY
bN:
	base.MemoryCopy(m, dI, aw, bR)
	goto bO
aW:
	base.MemoryCopy(m, dI, aw, P)
	goto aX
a0:
	bU = base.I32_wrap_i64(bi)
	if bU != 0 {
		goto bP
	}
bQ:
	dQ = b + 480
	iH = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iH + bU
	goto a3
bP:
	base.MemoryCopy(m, dP, ax, bU)
	goto bQ
a1:
	base.MemoryCopy(m, dP, ax, R)
	goto a2
a5:
	bX = base.I32_wrap_i64(bj)
	if bX != 0 {
		goto bR
	}
bS:
	dY = b + 480
	iM = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = iM + bX
	goto a8
bR:
	base.MemoryCopy(m, dX, ay, bX)
	goto bS
a6:
	base.MemoryCopy(m, dX, ay, T)
	goto a7
a9:
	bY = b + 224
	U = b + 480
	iP = *(*int32)(unsafe.Add(a, uint32(U)))
	d3 = d2 - -64
	d4 = b + 200
	az = d1
	bk = hq
	bZ = iP
bT:
	d5 = bY + bZ
	V = 256 - bZ
	hr = base.I64_extend_i32_u(V)
	if uint64(bk) <= uint64(hr) {
		goto bU
	}
	if V != 0 {
		goto bV
	}
bW:
	iR = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = iR + V
	hs = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(d3))) = hs + 128
	lB = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d4))) = lB + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hs)))
	Fn27348(m, d2, bY)
	a = m.M
	d7 = 128
	base.MemoryCopy(m, bY, b+352, d7)
	iS = *(*int32)(unsafe.Add(a, uint32(U)))
	d8 = iS - d7
	*(*int32)(unsafe.Add(a, uint32(U))) = d8
	ht = bk - hr
	if ht != 0 {
		az = az + V
		bk = ht
		bZ = d8
		goto bT
	}
	goto w
bU:
	b0 = base.I32_wrap_i64(bk)
	if b0 != 0 {
		goto bX
	}
bY:
	d6 = b + 480
	iQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = iQ + b0
	goto w
bX:
	base.MemoryCopy(m, d5, az, b0)
	goto bY
bV:
	base.MemoryCopy(m, d5, az, V)
	goto bW
ba:
	o = eb
bZ:
	iW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(iW+o))) = uint8(aB)
	iX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(iX+o+1))) = uint8(aB)
	iY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(iY+o+2))) = uint8(aB)
	iZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(iZ+o+3))) = uint8(aB)
	b1 = o + 4
	if aA&-4 != b1 {
		o = b1
		goto bZ
	}
	if ea == 0 {
		goto x
	}
	ec = b1
	goto bb
be:
	b5 = base.I32_wrap_i64(bl)
	if b5 != 0 {
		goto b0
	}
b1:
	el = b + 480
	i4 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = i4 + b5
	goto bh
b0:
	base.MemoryCopy(m, ek, aC, b5)
	goto b1
bf:
	base.MemoryCopy(m, ek, aC, X)
	goto bg
bi:
	ep = b + 128
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(eg))))
	if hx != 0 {
		goto b2
	}
B:
	goto bj
b2:
	b6 = b + 224
	Y = b + 480
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	eq = ep - -64
	er = b + 200
	aD = eo
	bm = hx
	b7 = i7
b3:
	es = b6 + b7
	Z = 256 - b7
	hy = base.I64_extend_i32_u(Z)
	if uint64(bm) <= uint64(hy) {
		goto b4
	}
	if Z != 0 {
		goto b5
	}
b6:
	i9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = i9 + Z
	hz = *(*int64)(unsafe.Add(a, uint32(eq)))
	*(*int64)(unsafe.Add(a, uint32(eq))) = hz + 128
	lD = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(er))) = lD + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hz)))
	Fn27348(m, ep, b6)
	a = m.M
	eu = 128
	base.MemoryCopy(m, b6, b+352, eu)
	ja = *(*int32)(unsafe.Add(a, uint32(Y)))
	ev = ja - eu
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	hA = bm - hy
	if hA != 0 {
		aD = aD + Z
		bm = hA
		b7 = ev
		goto b3
	}
	goto B
b4:
	b8 = base.I32_wrap_i64(bm)
	if b8 != 0 {
		goto b7
	}
b8:
	et = b + 480
	i8 = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = i8 + b8
	goto B
b7:
	base.MemoryCopy(m, es, aD, b8)
	goto b8
b5:
	base.MemoryCopy(m, es, aD, Z)
	goto b6
bl:
	cb = base.I32_wrap_i64(bn)
	if cb != 0 {
		goto b9
	}
ca:
	eB = b + 480
	jd = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = jd + cb
	goto bo
b9:
	base.MemoryCopy(m, eA, aE, cb)
	goto ca
bm:
	base.MemoryCopy(m, eA, aE, ab)
	goto bn
bp:
	cc = b + 224
	ac = b + 480
	jg = *(*int32)(unsafe.Add(a, uint32(ac)))
	eG = eF - -64
	eH = b + 200
	aF = eE
	bo = hE
	cd = jg
cb:
	eI = cc + cd
	ad = 256 - cd
	hF = base.I64_extend_i32_u(ad)
	if uint64(bo) <= uint64(hF) {
		goto cc
	}
	if ad != 0 {
		goto cd
	}
ce:
	ji = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ji + ad
	hG = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(eG))) = hG + 128
	lF = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(eH))) = lF + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hG)))
	Fn27348(m, eF, cc)
	a = m.M
	eK = 128
	base.MemoryCopy(m, cc, b+352, eK)
	jj = *(*int32)(unsafe.Add(a, uint32(ac)))
	eL = jj - eK
	*(*int32)(unsafe.Add(a, uint32(ac))) = eL
	hH = bo - hF
	if hH != 0 {
		aF = aF + ad
		bo = hH
		cd = eL
		goto cb
	}
	goto z
cc:
	ce = base.I32_wrap_i64(bo)
	if ce != 0 {
		goto cf
	}
cg:
	eJ = b + 480
	jh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jh + ce
	goto z
cf:
	base.MemoryCopy(m, eI, aF, ce)
	goto cg
cd:
	base.MemoryCopy(m, eI, aF, ad)
	goto ce
bq:
	q = eO
ch:
	jn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(jn+q))) = uint8(aH)
	jo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(jo+q+1))) = uint8(aH)
	jp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(jp+q+2))) = uint8(aH)
	jq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(jq+q+3))) = uint8(aH)
	cf = q + 4
	if aG&-4 != cf {
		q = cf
		goto ch
	}
	if eN == 0 {
		goto A
	}
	eP = cf
	goto br
bu:
	cj = base.I32_wrap_i64(bp)
	if cj != 0 {
		goto ci
	}
cj:
	eY = b + 480
	jv = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = jv + cj
	goto bx
ci:
	base.MemoryCopy(m, eX, aI, cj)
	goto cj
bv:
	base.MemoryCopy(m, eX, aI, af)
	goto bw
by:
	e2 = b + 128
	hL = int64(*(*uint32)(unsafe.Add(a, uint32(eT))))
	if hL != 0 {
		goto ck
	}
C:
	goto bz
ck:
	ck = b + 224
	ag = b + 480
	jy = *(*int32)(unsafe.Add(a, uint32(ag)))
	e3 = e2 - -64
	e4 = b + 200
	aJ = e1
	bq = hL
	cl = jy
cl:
	e5 = ck + cl
	ah = 256 - cl
	hM = base.I64_extend_i32_u(ah)
	if uint64(bq) <= uint64(hM) {
		goto cm
	}
	if ah != 0 {
		goto cn
	}
co:
	jA = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = jA + ah
	hN = *(*int64)(unsafe.Add(a, uint32(e3)))
	*(*int64)(unsafe.Add(a, uint32(e3))) = hN + 128
	lH = *(*int64)(unsafe.Add(a, uint32(e4)))
	*(*int64)(unsafe.Add(a, uint32(e4))) = lH + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hN)))
	Fn27348(m, e2, ck)
	a = m.M
	e7 = 128
	base.MemoryCopy(m, ck, b+352, e7)
	jB = *(*int32)(unsafe.Add(a, uint32(ag)))
	e8 = jB - e7
	*(*int32)(unsafe.Add(a, uint32(ag))) = e8
	hO = bq - hM
	if hO != 0 {
		aJ = aJ + ah
		bq = hO
		cl = e8
		goto cl
	}
	goto C
cm:
	cm = base.I32_wrap_i64(bq)
	if cm != 0 {
		goto cp
	}
cq:
	e6 = b + 480
	jz = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = jz + cm
	goto C
cp:
	base.MemoryCopy(m, e5, aJ, cm)
	goto cq
cn:
	base.MemoryCopy(m, e5, aJ, ah)
	goto co
bB:
	fb = d + 28
	aL = br
	cn = 0
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	Fn27398(m, b+128, 1024, b+48, 72)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(j)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL+4)))
	jN = *(*int32)(unsafe.Add(a, uint32(fb)))
	aM = -1024
cs:
	aN = aM + (jM + jN*aL)
	fc = 1024
	aO = b + 128 + aM
	lI = *(*int64)(unsafe.Add(a, uint32(aO+fc)))
	*(*int64)(unsafe.Add(a, uint32(aN+fc))) = lI
	fd = 1032
	lJ = *(*int64)(unsafe.Add(a, uint32(aO+fd)))
	*(*int64)(unsafe.Add(a, uint32(aN+fd))) = lJ
	fe = 1040
	lK = *(*int64)(unsafe.Add(a, uint32(aO+fe)))
	*(*int64)(unsafe.Add(a, uint32(aN+fe))) = lK
	ff = 1048
	lL = *(*int64)(unsafe.Add(a, uint32(aO+ff)))
	*(*int64)(unsafe.Add(a, uint32(aN+ff))) = lL
	fg = aM + 32
	if fg != 0 {
		aM = fg
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	Fn27398(m, b+128, 1024, b+48, 72)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(j)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP+4)))
	jR = *(*int32)(unsafe.Add(a, uint32(fb)))
	aP = -1024
ct:
	aQ = aP + (jQ + jR*aL)
	aR = b + 128 + aP
	lM = *(*int64)(unsafe.Add(a, uint32(aR+1024)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2048))) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(aR+1032)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2056))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aR+1040)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2064))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aR+1048)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2072))) = lP
	fh = aP + 32
	if fh != 0 {
		aP = fh
		goto ct
	}
	fi = cn + 1
	jS = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uint32(fi) < uint32(jS) {
		aL = aL + 1024
		cn = fi
		goto cr
	}
	goto bC
W:
	cp = 0
cu:
	fl = 0
	j4 = m.G0
	e = j4 - 80
	m.G0 = e
	al = d + 4
	if al == fl {
		goto e
	}
	fm = d + 32
	j5 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if j5 == 0 {
		goto e
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fn
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cp
	cq = fl
cv:
	lQ = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = lQ
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cq
	lR = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = lR
	Fn27399(m, al, e+48)
	a = m.M
	fo = cq + 1
	fp = *(*int32)(unsafe.Add(a, uint32(fm)))
	if uint32(fo) < uint32(fp) {
		cq = fo
		goto cv
	}
	j6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(j6)
	if fp == 0 {
		goto e
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fq
	cr = fq
cw:
	lS = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = lS
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cr
	lT = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = lT
	Fn27399(m, al, e+32)
	a = m.M
	fr = cr + 1
	fs = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(fr) < uint32(fs) {
		cr = fr
		goto cw
	}
	j7 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(j7)
	if fs == 0 {
		goto e
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ft
	cs = ft
cx:
	lU = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lU
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cs
	lV = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lV
	Fn27399(m, al, e+16)
	a = m.M
	fu = cs + 1
	fv = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(fu) < uint32(fv) {
		cs = fu
		goto cx
	}
	j8 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(j8)
	if fv == 0 {
		goto e
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fw
	ct = fw
cy:
	lW = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = lW
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ct
	lX = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = lX
	Fn27399(m, al, e)
	a = m.M
	fx = ct + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(fx) < uint32(j9) {
		ct = fx
		goto cy
	}
e:
	m.G0 = e + 80
	fy = cp + 1
	ka = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fy) < uint32(ka) {
		cp = fy
		goto cu
	}
	goto X
Y:
	cv = fA<<11 + fz - 1024
	fD = 1
cz:
	aV = 0
cA:
	fE = 1024
	an = k + fE + aV
	lY = *(*int64)(unsafe.Add(a, uint32(an)))
	aW = aV + cv
	lZ = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(an))) = lY ^ lZ
	fF = 8
	fG = an + fF
	ma = *(*int64)(unsafe.Add(a, uint32(fG)))
	mb = *(*int64)(unsafe.Add(a, uint32(aW+fF)))
	*(*int64)(unsafe.Add(a, uint32(fG))) = ma ^ mb
	fH = 16
	fI = an + fH
	mc = *(*int64)(unsafe.Add(a, uint32(fI)))
	md = *(*int64)(unsafe.Add(a, uint32(aW+fH)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = mc ^ md
	fJ = 24
	fK = an + fJ
	me = *(*int64)(unsafe.Add(a, uint32(fK)))
	mf = *(*int64)(unsafe.Add(a, uint32(aW+fJ)))
	*(*int64)(unsafe.Add(a, uint32(fK))) = me ^ mf
	fL = aV + 32
	if fL != fE {
		aV = fL
		goto cA
	}
	fM = fD + 1
	if fM != fC {
		cv = cv + fB
		fD = fM
		goto cz
	}
	goto Z
ac:
	kr = *(*int32)(unsafe.Add(a, uint32(fP+4)))
	ks = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Fn27483(m, kr, ks<<10)
	a = m.M
	goto ad
ae:
	kv = m.G0
	w = kv - 16
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	if l8 == 0 {
		goto D
	}
	fU = l8 & 3
	fV = 0
	if 4 <= uint32(l8) {
		goto cB
	}
	fW = fV
cC:
	cz = fW
	fX = fU
cD:
	kA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	kB = 0
	*(*uint8)(unsafe.Add(a, uint32(kA+cz))) = uint8(kB)
	fY = 1
	fZ = fX - fY
	if fZ != 0 {
		cz = cz + fY
		fX = fZ
		goto cD
	}
D:
	cU = aq
	goto s
cB:
	x = fV
cE:
	kw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(kw+x))) = uint8(aZ)
	kx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(kx+x+1))) = uint8(aZ)
	ky = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(ky+x+2))) = uint8(aZ)
	kz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(kz+x+3))) = uint8(aZ)
	cy = x + 4
	if l8&-4 != cy {
		x = cy
		goto cE
	}
	if fU == 0 {
		goto D
	}
	fW = cy
	goto cC
j:
	if l7 == 0 {
		goto E
	}
	if l8 == 0 {
		goto E
	}
	base.MemoryCopy(m, l7, l, l8)
E:
	ln = m.G0
	C = ln - 16
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	if l8 == 0 {
		goto F
	}
	gX = l8 & 3
	gY = 0
	if 4 <= uint32(l8) {
		goto cF
	}
	gZ = gY
cG:
	cT = gZ
	g0 = gX
cH:
	ls = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(ls+cT))) = uint8(lt)
	g1 = 1
	g2 = g0 - g1
	if g2 != 0 {
		cT = cT + g1
		g0 = g2
		goto cH
	}
F:
	cU = 0
	goto s
c:
	ar = -31
	goto g
G:
	if cA == 0 {
		goto cI
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if kE == 0 {
		goto cJ
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	if uint32(kF) < 16 {
		goto cK
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	if kG != 0 {
		goto H
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if kH == 0 {
		goto H
	}
	i = -18
b:
	if i != 0 {
		ar = i
		goto g
	}
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(kO)
	kP = 14641
	*(*uint16)(unsafe.Add(a, uint32(f)+11)) = uint16(kP)
	f7 = l10 + f1
	a0 = Fn27955(m, f+11)
	a = m.M
	if uint32(f7) <= uint32(a0) {
		goto c
	}
	f8 = f0 + l9
	f9 = a0 + 1
	if f9 != 0 {
		goto cL
	}
cM:
	ga = f7 - a0
	if uint32(ga) < 4 {
		goto c
	}
	gb = f8 + a0
	*(*int32)(unsafe.Add(a, uint32(gb))) = 4025636
	kQ = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	a1 = kQ
	gc = f + 32
	cE = 0
cN:
	gd = 1
	cF = gc - gd
	cG = 10
	ge = base.I32_div_u_s(a1, cG)
	kR = a1 - ge*cG | 48
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(kR)
	a2 = cE + gd
	if uint32(a1) < uint32(cG) {
		goto cO
	}
	if cE != 9 {
		a1 = ge
		gc = cF
		cE = a2
		goto cN
	}
cO:
	if a2 != 0 {
		goto cP
	}
cQ:
	gf = f + 11
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(gf+a2))) = uint8(kS)
	gg = ga - 3
	a3 = Fn27955(m, gf)
	a = m.M
	if uint32(gg) <= uint32(a3) {
		goto c
	}
	gh = gb + 3
	gi = a3 + 1
	if gi != 0 {
		goto cR
	}
cS:
	gj = gg - a3
	if uint32(gj) < 4 {
		goto c
	}
	gk = gh + a3
	*(*int32)(unsafe.Add(a, uint32(gk))) = 4027436
	kT = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	a4 = kT
	gl = f + 32
	cH = 0
cT:
	gm = 1
	cI = gl - gm
	cJ = 10
	gn = base.I32_div_u_s(a4, cJ)
	kU = a4 - gn*cJ | 48
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(kU)
	a5 = cH + gm
	if uint32(a4) < uint32(cJ) {
		goto cU
	}
	if cH != 9 {
		a4 = gn
		gl = cI
		cH = a5
		goto cT
	}
cU:
	if a5 != 0 {
		goto cV
	}
cW:
	gp = f + 11
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(gp+a5))) = uint8(kV)
	gq = gj - 3
	a6 = Fn27955(m, gp)
	a = m.M
	if uint32(gq) <= uint32(a6) {
		goto c
	}
	gr = gk + 3
	gs = a6 + 1
	if gs != 0 {
		goto cX
	}
cY:
	gt = gq - a6
	if uint32(gt) < 4 {
		goto c
	}
	gu = gr + a6
	*(*int32)(unsafe.Add(a, uint32(gu))) = 4026412
	kW = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	a7 = kW
	gv = f + 32
	cK = 0
cZ:
	gw = 1
	cL = gv - gw
	cM = 10
	gx = base.I32_div_u_s(a7, cM)
	kX = a7 - gx*cM | 48
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(kX)
	a8 = cK + gw
	if uint32(a7) < uint32(cM) {
		goto c0
	}
	if cK != 9 {
		a7 = gx
		gv = cL
		cK = a8
		goto cZ
	}
c0:
	if a8 != 0 {
		goto c1
	}
c2:
	gy = f + 11
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(gy+a8))) = uint8(kY)
	gz = gt - 3
	a9 = Fn27955(m, gy)
	a = m.M
	if uint32(gz) <= uint32(a9) {
		goto c
	}
	gA = gu + 3
	gB = a9 + 1
	if gB != 0 {
		goto c3
	}
c4:
	gC = gz - a9
	if uint32(gC) < 2 {
		goto c
	}
	gD = gA + a9
	kZ = 36
	*(*uint16)(unsafe.Add(a, uint32(gD))) = uint16(kZ)
	gE = 1
	cN = gD + gE
	gF = gC - gE
	k0 = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	k1 = *(*int32)(unsafe.Add(a, uint32(c+-40)))
	k2 = Fn27477(m, cN, gF, k0, k1, 3)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto d
	}
	if k2 == 0 {
		goto c
	}
	gG = Fn27955(m, cN)
	a = m.M
	gH = gF - gG
	if uint32(gH) < 2 {
		ar = -31
		goto g
	}
	gI = cN + gG
	k4 = 36
	*(*uint16)(unsafe.Add(a, uint32(gI))) = uint16(k4)
	gJ = 1
	k5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	k6 = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	k7 = Fn27477(m, gI+gJ, gH-gJ, k5, k6, 3)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto d
	}
	if k7 != 0 {
		goto c5
	}
	gK = -31
c6:
	ar = gK
	goto g
af:
	if uint32(l10) < 12 {
		goto c
	}
	kD = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = kD
	mi = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l9))) = mi
	f0 = 11
	f1 = -11
	goto G
ag:
	if uint32(l10) < 13 {
		goto c
	}
	mg = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(l9)+5)) = mg
	mh = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l9))) = mh
	f0 = 12
	f1 = -12
	goto G
cI:
	i = -25
	goto b
cJ:
	i = -1
	goto b
cK:
	i = -2
	goto b
H:
	f2 = *(*int32)(unsafe.Add(a, uint32(c+-40)))
	kI = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	if kI == 0 {
		goto c7
	}
	if uint32(f2) < 8 {
		goto c8
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	if kJ != 0 {
		goto I
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c+-32)))
	if kK == 0 {
		goto I
	}
	i = -20
	goto b
c7:
	if f2 != 0 {
		goto c9
	}
	f3 = -6
da:
	i = f3
	goto b
c9:
	f3 = -19
	goto da
c8:
	i = -6
	goto b
I:
	kL = *(*int32)(unsafe.Add(a, uint32(c+-28)))
	if kL != 0 {
		goto db
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c+-24)))
	if kM != 0 {
		i = -21
		goto b
	}
db:
	cB = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	if cB == 0 {
		goto dc
	}
	if 16777215 < uint32(cB) {
		goto dd
	}
	f4 = -14
	cC = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	if uint32(cC) < 8 {
		cD = f4
		goto J
	}
	if 2097152 < uint32(cC) {
		goto de
	}
	if uint32(cC) < uint32(cB<<3) {
		cD = f4
		goto J
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	if kN == 0 {
		goto df
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	if f5 == 0 {
		goto dg
	}
	if 16777215 < uint32(f5) {
		goto dh
	}
	f6 = 0
di:
	cD = f6
J:
	i = cD
	goto b
dc:
	i = -16
	goto b
dd:
	i = -17
	goto b
de:
	i = -15
	goto b
df:
	i = -12
	goto b
dg:
	i = -28
	goto b
dh:
	f6 = -29
	goto di
cL:
	base.MemoryCopy(m, f8, f+11, f9)
	goto cM
cP:
	base.MemoryCopy(m, f+11, cF, a2)
	goto cQ
cR:
	base.MemoryCopy(m, gh, f+11, gi)
	goto cS
cV:
	base.MemoryCopy(m, f+11, cI, a5)
	goto cW
cX:
	base.MemoryCopy(m, gr, f+11, gs)
	goto cY
c1:
	base.MemoryCopy(m, f+11, cL, a8)
	goto c2
c3:
	base.MemoryCopy(m, gA, f+11, gB)
	goto c4
c5:
	gK = 0
	goto c6
ah:
	z = gM
dj:
	la = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(la+z))) = uint8(ba)
	lb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(lb+z+1))) = uint8(ba)
	lc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(lc+z+2))) = uint8(ba)
	ld = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(ld+z+3))) = uint8(ba)
	cO = z + 4
	if l8&-4 != cO {
		z = cO
		goto dj
	}
	if gL == 0 {
		goto q
	}
	gN = cO
	goto ai
ak:
	B = gS
dk:
	lh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(lh+B))) = uint8(bb)
	li = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(li+B+1))) = uint8(bb)
	lj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(lj+B+2))) = uint8(bb)
	lk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(lk+B+3))) = uint8(bb)
	cQ = B + 4
	if l10&-4 != cQ {
		B = cQ
		goto dk
	}
	if gR == 0 {
		goto r
	}
	gT = cQ
	goto al
cF:
	D = gY
dl:
	lo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(lo+D))) = uint8(bc)
	lp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(lp+D+1))) = uint8(bc)
	lq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(lq+D+2))) = uint8(bc)
	lr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(lr+D+3))) = uint8(bc)
	cS = D + 4
	if l8&-4 != cS {
		D = cS
		goto dl
	}
	if gX == 0 {
		goto F
	}
	gZ = cS
	goto cG
}
