//go:build !arm64 && !amd64

package p59

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p58"
	"unsafe"
)

func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5593(m *base.Module, l0 int32, l1 int32) {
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
	cM = Fn9565(m, cL, 8994910, c+16)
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
		aV = 8710982
	}
ad:
	h = aV
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn9537(m, 1, 8678127, c)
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
	aI = Fn11258(m, g, 8498621, 8)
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
	Fn5568(m, g, 8734635, 4, c+32, c+28)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	v = c + 88
	w = Fn11258(m, g, 8653374, 8)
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
	y = Fn11258(m, g, 8583131, 11)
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
	Fn5564(m, g, 8698005, 9, c+36)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn5565(m, g, 8418710, 5, c+67)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	Fn5565(m, g, 8740622, 10, c+66)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn5565(m, g, 8489205, 8, c+65)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	Fn5566(m, g, 8716035, 14, c+60)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	Fn5565(m, g, 8489262, 12, c+59)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	Fn5565(m, g, 8460211, 10, c - -64)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	Fn5562(m, g, 8437321, 15, c+48)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	Fn5562(m, g, 8437456, 12, c+40)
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
	aQ = Fn5629(m, hu, c+88, c+72, cj, cm&L, cn&L, cr, co&L, cH, cG, cp&L, cq, cl, cs)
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
	Fn9443(m, z)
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
	Fn9443(m, A)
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
	Fn9443(m, B)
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
	Fn11804(m, hE)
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
	Fn11804(m, hI)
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
	f = Fn28022(m, e)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = Fn11258(m, cW, 8546937, 18)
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
	aY = Fn28014(m, C, aX)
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
	c2 = Fn28015(m, ba, e)
	a = m.M
	if c2 != 0 {
		F = d
		goto i
	}
az:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	c3 = Fn11261(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = Fn11258(m, c5, 8499664, 18)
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
	c9 = Fn9499(m, W)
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
	be = Fn11258(m, dc, e, f)
	a = m.M
	if be == bd {
		X = bd
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(be)))
	X = dd
F:
	de = Fn11261(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = Fn11258(m, dg, 8498573, 21)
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
	dk = Fn9499(m, Z)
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
	aa = Fn11258(m, dn, e, f)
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
	bg = Fn11258(m, dq, 8524753, 22)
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
	dt = Fn11261(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dt
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = Fn9499(m, ac)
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
	o = Fn11258(m, dz, e, f)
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
	Fn11804(m, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
q:
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = Fn11258(m, dJ, 8583118, 24)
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
	dM = Fn11261(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dM
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = Fn9499(m, ah)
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
	q = Fn11258(m, dS, e, f)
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
	Fn11804(m, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
r:
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn11258(m, d2, 8696647, 22)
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
	d5 = Fn11261(m)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d5
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = Fn9499(m, am)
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
	Fn5564(m, eb, e, f, b+44)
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
	Fn11804(m, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
s:
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = Fn11258(m, eh, 8418523, 18)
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
	ek = Fn11261(m)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ek
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	en = Fn9499(m, ao)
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
	Fn5565(m, eq, e, f, b+35)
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
	Fn11804(m, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
t:
	ew = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = Fn11258(m, ew, 8740609, 23)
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
	ez = Fn11261(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ez
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	eC = Fn9499(m, aq)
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
	Fn5565(m, eF, e, f, b+34)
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
	Fn11804(m, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
u:
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = Fn11258(m, eL, 8716008, 26)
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
	eO = Fn11261(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eO
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = Fn9499(m, as)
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
	Fn5566(m, eU, e, f, b+28)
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
	Fn11804(m, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
v:
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = Fn11258(m, e0, 8489192, 21)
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
	e3 = Fn11261(m)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e3
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	e6 = Fn9499(m, au)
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
	Fn5565(m, e9, e, f, b+33)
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
	Fn11804(m, fd)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
w:
	ff = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = Fn11258(m, ff, 8489155, 24)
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
	fi = Fn11261(m)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fi
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	fl = Fn9499(m, aw)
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
	Fn5565(m, fo, e, f, b+27)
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
	Fn11804(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
x:
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = Fn11258(m, fu, 8437164, 27)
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
	fx = Fn11261(m)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fx
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	fA = Fn9499(m, ay)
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
	Fn5562(m, fD, e, f, b+16)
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
	Fn11804(m, fH)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
y:
	fJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn11258(m, fJ, 8437192, 24)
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
	fM = Fn11261(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fM
	fO = *(*int32)(unsafe.Add(a, _consts[1]))
	fP = Fn9499(m, aA)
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
	Fn5562(m, fS, e, f, b+8)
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
	Fn11804(m, fW)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
z:
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn11258(m, fY, 8460198, 23)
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
	f1 = Fn11261(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f1
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	f4 = Fn9499(m, aC)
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
	aE = Fn11258(m, f7, e, f)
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
	Fn11804(m, gd)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	K = E
A:
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = Fn11258(m, gf, 8734496, 17)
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
	gi = Fn11261(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	gl = Fn9499(m, aG)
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
	Fn5568(m, gp, e, f, b+40, b+36)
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
	Fn11804(m, gt)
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
	r = Fn5629(m, X, b+96, b+80, J, gv, gw, gx, gy, hL, hM, K, gz, gA, gB)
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
	Fn9443(m, s)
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
	Fn9443(m, t)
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
	Fn9443(m, u)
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
	Fn11804(m, gL)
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
	Fn11804(m, gP)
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
	Fn11804(m, gT)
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
	Fn11804(m, gX)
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
	aV = 8705109
	goto ad
X:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	h = 8493992
	goto b
ab:
	h = 8896023
	goto b
aa:
	h = 8891287
	goto b
U:
	h = 8414685
	goto b
Z:
	h = 8839066
	goto b
Y:
	h = 8839331
	goto b
W:
	h = 8869551
	goto b
T:
	h = 8758555
	goto b
S:
	h = 8494133
	goto b
R:
	h = 8459864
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
	a9 = Fn28014(m, T, a8)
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
	Fn28045(m, s)
	a = m.M
	goto l
bz:
	Fn28045(m, t)
	a = m.M
	goto m
bA:
	Fn28045(m, u)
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
	Fn28045(m, z)
	a = m.M
	goto f
ap:
	Fn28045(m, A)
	a = m.M
	goto g
aq:
	Fn28045(m, B)
	a = m.M
	goto h
ae:
	*(*uint8)(unsafe.Add(a, uint32(cE)+17)) = uint8(cD)
	goto af
}
func Fn7366(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, e, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, f, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by int32
	_, _, _ = j, l, bx
	g = m.G0
	b = g - 1536
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	e = l0 & 32
	if e == 0 {
		d = c
		goto b
	}
	if c != 0 {
		d = c
		goto b
	}
	Fn7606(m, 9253277)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	d = i
b:
	if d == 0 {
		goto e
	}
	l = Fn8990(m, 9307540, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	if l0&1 != 0 {
		goto g
	}
h:
	if l0&2 != 0 {
		goto i
	}
j:
	if l0&4 != 0 {
		goto k
	}
l:
	if l0&8 != 0 {
		goto m
	}
n:
	if l0&16 != 0 {
		goto o
	}
p:
	if l0&64 != 0 {
		goto q
	}
r:
	if l0&128 != 0 {
		goto s
	}
c:
	if e == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	if bw != 0 {
		goto d
	}
	bx = Fn8990(m, 9331046, 21)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
d:
	m.G0 = b + 1536
	return
a:
	return
e:
	j = Fn8990(m, 9337752, 21)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	Fn7601(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn7615(m, 1, 8625051)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 8729827
	Fn7603(m, 1, b+1520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	Fn7601(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t != 0 {
		goto t
	}
	f = 8453965
u:
	Fn7615(m, 1, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = 8608354
	Fn7603(m, 1, b+1504)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn7601(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn7615(m, 2, 8515955)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1492)) = 8515959
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 8645505
	Fn7602(m, 2, b+1488)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1476)) = 8426132
	*(*int32)(unsafe.Add(a, uint32(b)+1472)) = 8819453
	Fn7603(m, 2, b+1472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 8729783
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = 9089749
	Fn7603(m, 2, b+1456)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = 8454980
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = 8656457
	Fn7603(m, 2, b+1440)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = 8685012
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 8447363
	Fn7603(m, 2, b+1424)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = 8730117
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = 8596291
	Fn7603(m, 2, b+1408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = 8644920
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 8596265
	Fn7603(m, 2, b+1392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = 8403933
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = 8596242
	Fn7603(m, 2, b+1376)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = 8603503
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = 8604963
	Fn7603(m, 2, b+1360)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = 8730057
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = 8446741
	Fn7603(m, 2, b+1344)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
t:
	f = 8453995
	goto u
k:
	Fn7601(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn7615(m, 2, 8547443)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = 8515959
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 8645505
	Fn7602(m, 2, b+1328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = 9239665
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = 8604978
	Fn7603(m, 2, b+1312)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1300)) = 8426296
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 9090316
	Fn7603(m, 2, b+1296)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1284)) = 8727057
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = 9089950
	Fn7603(m, 2, b+1280)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = 8969830
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = 8937391
	Fn7603(m, 2, b+1264)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = 8479344
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = 8609212
	Fn7603(m, 2, b+1248)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = 8765558
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = 8934636
	Fn7603(m, 2, b+1232)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = 8885481
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = 8767405
	Fn7603(m, 2, b+1216)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
m:
	Fn7601(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn7615(m, 2, 8515940)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1204)) = 8515959
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 8829873
	Fn7602(m, 2, b+1200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1188)) = 8527935
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = 8739665
	Fn7603(m, 2, b+1184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = 8551221
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 9190681
	Fn7603(m, 2, b+1168)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = 8746899
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = 8622602
	Fn7603(m, 2, b+1152)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 8746950
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 8487740
	Fn7603(m, 2, b+1136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = 8850908
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = 8808482
	Fn7603(m, 2, b+1120)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = 8551221
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 9080191
	Fn7603(m, 2, b+1104)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = 8527956
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = 8447517
	Fn7603(m, 2, b+1088)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 8389556
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 9238695
	Fn7603(m, 2, b+1072)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = 8608322
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = 9137567
	Fn7603(m, 2, b+1056)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 8843586
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 9077942
	Fn7603(m, 2, b+1040)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = 8403897
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 8470793
	Fn7603(m, 2, b+1024)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 8608413
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 9100986
	Fn7603(m, 2, b+1008)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = 8426340
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 9090336
	Fn7603(m, 2, b+992)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = 8729974
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = 8636109
	Fn7603(m, 2, b+976)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = 8714166
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 9069136
	Fn7603(m, 2, b+960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = 8730088
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = 9065097
	Fn7603(m, 2, b+944)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 8712445
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = 8762250
	Fn7603(m, 2, b+928)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = 8724094
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = 8436386
	Fn7603(m, 2, b+912)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = 8427104
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 8447083
	Fn7603(m, 2, b+896)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = 8729505
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = 8426404
	Fn7603(m, 2, b+880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 8403865
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = 8600101
	Fn7603(m, 2, b+864)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = 8620909
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 8656680
	Fn7603(m, 2, b+848)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 8622692
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 9070356
	Fn7603(m, 2, b+832)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 8556705
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 9067604
	Fn7603(m, 2, b+816)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 8640246
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = 9081757
	Fn7603(m, 2, b+800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 8995133
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = 8525315
	Fn7603(m, 2, b+784)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = 8600481
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 9069160
	Fn7603(m, 2, b+768)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = 8715398
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 8734010
	Fn7603(m, 2, b+752)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 8597720
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 8885979
	Fn7603(m, 2, b+736)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 8746950
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 9069207
	Fn7603(m, 2, b+720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = 8403728
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 9129249
	Fn7603(m, 2, b+704)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 8726982
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = 8843694
	Fn7603(m, 2, b+688)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = 8622039
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 9079843
	Fn7603(m, 2, b+672)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 8969205
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 8703118
	Fn7603(m, 2, b+656)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 8729958
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 8521856
	Fn7603(m, 2, b+640)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = 8608291
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8780314
	Fn7603(m, 2, b+624)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = 8403933
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8509064
	Fn7603(m, 2, b+608)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = 8622616
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 8741080
	Fn7603(m, 2, b+592)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 8626368
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 8416984
	Fn7603(m, 2, b+576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 8404017
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 9069181
	Fn7603(m, 2, b+560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 8818786
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 9080892
	Fn7603(m, 2, b+544)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 8514856
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8695354
	Fn7603(m, 2, b+528)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 8677759
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 8819059
	Fn7603(m, 2, b+512)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 8600552
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8655296
	Fn7603(m, 2, b+496)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 8729750
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 8526539
	Fn7603(m, 2, b+480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 8403798
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8526115
	Fn7603(m, 2, b+464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 8553260
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 9081729
	Fn7603(m, 2, b+448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 8674607
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 9065775
	Fn7603(m, 2, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 8426250
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 9067539
	Fn7603(m, 2, b+416)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 8819796
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 8508478
	Fn7603(m, 2, b+400)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 8534656
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 8693758
	Fn7603(m, 2, b+384)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8509665
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 9080909
	Fn7603(m, 2, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8746950
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 9069110
	Fn7603(m, 2, b+352)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 8620301
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 9187228
	Fn7603(m, 2, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8746950
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 9127635
	Fn7603(m, 2, b+320)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8415329
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8544681
	Fn7603(m, 2, b+304)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 8497814
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8397613
	Fn7603(m, 2, b+288)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 8403831
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8412010
	Fn7603(m, 2, b+272)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8600602
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 8595781
	Fn7603(m, 2, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8556090
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8727582
	Fn7603(m, 2, b+240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 8551190
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 9081802
	Fn7603(m, 2, b+224)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8553293
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8617457
	Fn7603(m, 2, b+208)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8775439
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8600262
	Fn7603(m, 2, b+192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8553228
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 9079839
	Fn7603(m, 2, b+176)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 8483881
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8629818
	Fn7603(m, 2, b+160)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8603567
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8993165
	Fn7603(m, 2, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
o:
	Fn7601(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn7615(m, 2, 8658063)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8405059
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8515959
	Fn7603(m, 2, b+128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8642368
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8583543
	Fn7603(m, 2, b+112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9005347
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8518890
	Fn7603(m, 2, b+96)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9220166
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8514762
	Fn7603(m, 2, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto p
q:
	Fn7601(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn7615(m, 1, 8702243)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8554947
	Fn7603(m, 1, b - -64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto r
s:
	Fn7601(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn7615(m, 2, 8700779)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8644161
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8702225
	Fn7603(m, 2, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8641062
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8518872
	Fn7603(m, 2, b+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8641076
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8802941
	Fn7603(m, 2, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8605429
	*(*int32)(unsafe.Add(a, uint32(b))) = 8802918
	Fn7603(m, 2, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8064(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn9955(m, 9062700, 9, 260, 1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9955(m, 9062710, 9, 261, 1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9955(m, 9096202, 8, 262, 1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9955(m, 9125511, 22, 263, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9955(m, 9104001, 15, 264, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9955(m, 9125534, 16, 265, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9955(m, 9114574, 10, 266, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9955(m, 9081863, 13, 267, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9118282, 25, 268, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9955(m, 9097154, 26, 269, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9955(m, 9112767, 16, 270, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9955(m, 9096368, 12, 271, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9955(m, 9116397, 9, 272, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9955(m, 9117696, 14, 273, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9955(m, 9084356, 6, 274, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9955(m, 9108541, 9, 275, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9955(m, 9117681, 14, 276, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9955(m, 9055064, 12, 277, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9955(m, 9055111, 13, 278, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9955(m, 9121040, 13, 279, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9955(m, 9024340, 7, 280, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9955(m, 9121353, 7, 281, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9955(m, 9077898, 12, 282, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9955(m, 9100614, 12, 283, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9955(m, 9017173, 5, 284, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9955(m, 9110308, 7, 285, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9955(m, 9027424, 6, 286, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9955(m, 9100981, 4, 287, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9955(m, 9101037, 8, 288, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9955(m, 9107440, 6, 289, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9955(m, 9101061, 7, 290, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9955(m, 9068366, 6, 291, 1, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9955(m, 9069082, 4, 292, 1, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9955(m, 9113199, 7, 293, 1, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9955(m, 9113207, 10, 294, 1, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9955(m, 9058396, 5, 295, 1, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9955(m, 9058402, 8, 296, 1, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9955(m, 9094508, 9, 297, 1, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9955(m, 9094518, 12, 298, 1, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9955(m, 9108626, 9, 299, 1, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9955(m, 9108636, 12, 300, 1, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9955(m, 9053076, 4, 301, 1, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn9955(m, 9093948, 8, 302, 1, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9955(m, 9093957, 11, 303, 1, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9955(m, 9107735, 6, 304, 1, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9955(m, 9026894, 9, 305, 1, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9955(m, 9094027, 7, 306, 1, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn9955(m, 9088291, 7, 307, 1, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn9955(m, 9104485, 10, 308, 1, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn9955(m, 9067751, 6, 309, 1, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9955(m, 9070988, 10, 310, 1, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9955(m, 9075096, 4, 311, 1, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9955(m, 9020856, 7, 312, 1, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn9955(m, 9069822, 8, 313, 1, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9955(m, 9008885, 5, 314, 1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9955(m, 9094403, 7, 315, 1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn9955(m, 9010732, 9, 316, 1, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn9955(m, 9016895, 7, 317, 1, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn9955(m, 9106783, 5, 318, 1, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn9955(m, 9100718, 11, 319, 1, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn9955(m, 9086128, 8, 320, 1, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9955(m, 9128275, 8, 321, 1, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn9955(m, 9030764, 10, 322, 1, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn9955(m, 9085258, 7, 323, 1, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9955(m, 9105753, 9, 324, 1, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9955(m, 9123595, 11, 325, 1, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn9955(m, 9128659, 8, 326, 1, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn9955(m, 9028802, 13, 327, 1, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn9955(m, 9028847, 15, 328, 1, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn9955(m, 9028915, 12, 329, 1, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn9955(m, 9010583, 10, 330, 1, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn9955(m, 9063410, 5, 331, 1, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn9955(m, 9028970, 7, 332, 1, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn9955(m, 9028946, 7, 333, 1, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn9955(m, 9008588, 7, 334, 1, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn9955(m, 9061072, 15, 335, 1, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn9955(m, 9040732, 7, 336, 1, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn9955(m, 9028422, 7, 337, 1, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn9955(m, 9118529, 11, 338, 1, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn9955(m, 9077164, 6, 339, 1, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn9955(m, 9052282, 9, 340, 1, l1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn9955(m, 9039397, 12, 341, 1, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn9955(m, 9118322, 11, 342, 1, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn9955(m, 9020957, 6, 343, 1, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn9955(m, 9013421, 7, 344, 1, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn9955(m, 9114542, 10, 345, 1, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn9955(m, 9110435, 6, 346, 1, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn9955(m, 9113263, 6, 347, 1, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn9955(m, 9058558, 5, 348, 1, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn9955(m, 9127063, 9, 349, 1, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn9955(m, 9127020, 9, 350, 1, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn9955(m, 9127145, 10, 351, 1, l1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn9955(m, 9127184, 8, 352, 1, l1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn9955(m, 9127007, 12, 353, 1, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn9955(m, 9127073, 6, 354, 1, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn9955(m, 9105142, 11, 355, 1, l1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn9955(m, 9084481, 12, 356, 1, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn9955(m, 9084467, 13, 357, 1, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn9955(m, 9084622, 11, 358, 1, l1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = Fn9955(m, 9084407, 11, 359, 1, l1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9955(m, 9084452, 14, 360, 1, l1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn9955(m, 9084662, 11, 361, 1, l1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn9955(m, 9084674, 11, 362, 1, l1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn9955(m, 9084530, 10, 363, 1, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn9955(m, 9084610, 11, 364, 1, l1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn9955(m, 9084634, 10, 365, 1, l1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn9955(m, 9084519, 10, 366, 1, l1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = Fn9955(m, 9084645, 16, 367, 1, l1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn9955(m, 9055051, 12, 368, 1, l1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn9955(m, 9121026, 13, 369, 1, l1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9955(m, 9084494, 10, 370, 1, l1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = Fn9955(m, 9084419, 14, 371, 1, l1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn9955(m, 9086015, 14, 372, 1, l1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn9955(m, 9085974, 18, 373, 1, l1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn9955(m, 9084563, 21, 374, 1, l1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn9955(m, 9084541, 21, 375, 1, l1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = Fn9955(m, 9066500, 11, 376, 1, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = Fn9955(m, 9079826, 4, 377, 1, l1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn9955(m, 9054205, 4, 378, 1, l1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn9955(m, 9127971, 5, 379, 1, l1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = Fn9955(m, 9129180, 5, 380, 1, l1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = Fn9955(m, 9021616, 10, 381, 1, l1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = Fn9955(m, 9021680, 13, 382, 1, l1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = Fn9955(m, 9021666, 13, 383, 1, l1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = Fn9955(m, 9021603, 12, 384, 1, l1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = Fn9955(m, 9021640, 13, 385, 1, l1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = Fn9955(m, 9021654, 11, 386, 1, l1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = Fn9955(m, 9021627, 12, 387, 1, l1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn9955(m, 9021704, 11, 388, 1, l1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = Fn9955(m, 9055370, 17, 389, 1, l1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = Fn9955(m, 9055388, 26, 390, 1, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = Fn9955(m, 9016747, 14, 391, 1, l1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = Fn9955(m, 9024807, 9, 392, 1, l1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = Fn9955(m, 9024838, 13, 393, 1, l1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = Fn9955(m, 9099733, 10, 394, 1, l1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = Fn9955(m, 9068373, 20, 395, 1, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = Fn9955(m, 9099791, 11, 396, 1, l1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = Fn9955(m, 9118269, 12, 397, 1, l1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = Fn9955(m, 9127830, 15, 398, 1, l1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = Fn9955(m, 9127846, 13, 399, 1, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = Fn9955(m, 9052113, 26, 400, 1, l1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = Fn9955(m, 9075270, 12, 401, 1, l1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn9955(m, 9078069, 22, 402, 1, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = Fn9955(m, 9055565, 14, 403, 1, l1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn9955(m, 9045984, 10, 404, 1, l1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn9955(m, 9117628, 10, 405, 1, l1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn9955(m, 9016932, 5, 406, 1, l1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = Fn9955(m, 9084395, 11, 407, 1, l1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = Fn9955(m, 9109604, 6, 408, 1, l1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = Fn9955(m, 9095073, 37, 409, 1, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn9955(m, 9095031, 41, 410, 1, l1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = Fn9955(m, 9060330, 15, 411, 1, l1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn9955(m, 9070408, 14, 402, 1, l1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	g = 1
	eC = Fn9955(m, 9107200, 11, g, g, l1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, b+148, int32(0), int32(332))
	eF = *(*int32)(unsafe.Add(a, _consts[4]))
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, 8687374, 8, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 23091488
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eG
	h = 0
	f = Fn9623(m, b+148, h, h)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eE
	Fn9624(m, f, 1, b+32)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = Fn9441(m, 24)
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
	eM = Fn9635(m, f, d, b+128, 1, i, b+24)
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
	Fn28045(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e = Fn9441(m, 24)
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
	eR = Fn9635(m, f, e, b+104, 1, k, b+16)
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
	Fn28045(m, e)
	a = m.M
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	s = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	eV = *(*int32)(unsafe.Add(a, _consts[5]))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	eX = Fn9635(m, f, eW, b+80, 1, n, b+8)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c = Fn9441(m, 24)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(o)
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(e0)
	e1 = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(e1)
	t = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	e2 = Fn9635(m, f, c, b+56, 1, o, b)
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
	Fn28045(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	m.G0 = b + 480
	return 0
a:
	return 0
}
func Fn9281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	cf = int64(*(*int32)(unsafe.Add(a, _consts[9])))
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
	a0 = Fn9231(m, l4, b+316)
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
	a3 = Fn9243(m, a2, 12, ab, ab)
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
	a5 = Fn9235(m, ac, 19)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = d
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
	*(*int32)(unsafe.Add(a, _consts[10])) = d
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
	b0 = Fn9235(m, bZ, aU)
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
	Fn11862(m)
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
	af = 8630524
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
	Fn9220(m, O, l6, 8, 2, 1, 42, 9139734, O)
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
	ai = Fn11258(m, 25637020, F, D)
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
	bg = 25638312
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = b + 80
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
	Fn9220(m, ak, ak, 8, 2, 1, 42, 9138974, b+48)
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
	bb = Fn11854(m, 0, 9138974, b - -64)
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
	Fn9270(m, bi, l6)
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
	aq = Fn9499(m, l0)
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
	bx = Fn9243(m, G, 7, aA, az)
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
	aC = 8592560
U:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = 0
	Fn9220(m, aD, aD, 8, 2, 1, 10, 8576685, b+32)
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
	Fn9443(m, u)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	k = c
b:
	*(*int32)(unsafe.Add(a, _consts[10])) = d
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
	bX = Fn9235(m, bW, aS)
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
	ap = Fn9520(m, l0)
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
	at = Fn9243(m, G, 7, as, b+320)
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
	aw = 8592560
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = 0
	Fn9220(m, ax, ax, 8, 2, 1, 9, 8576531, b)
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
	Fn9443(m, t)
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
	aH = 8484688
	aI = 8746443
	bF = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bG = Fn28022(m, aH)
	a = m.M
	aJ = Fn11258(m, bF, aH, bG)
	a = m.M
	if aJ == 0 {
		goto af
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bI = Fn28022(m, aI)
	a = m.M
	bJ = Fn11258(m, bH, aI, bI)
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
	aK = Fn11642(m, H, 0)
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
	aN = Fn9243(m, bN, 7, 0, v+8)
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
	aP = 8592560
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = 0
	Fn9220(m, aQ, aQ, 8, 2, 1, 11, 8576640, b+16)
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
	Fn9443(m, y)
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
	Fn12165(m, T, aW)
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
func Fn9328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, V, H, W, d9, y, ea, X, eb, ec, bb, Y, Z, ed, bc, ee int32
	var z, bd, A, aa, ef, ab, ac, eg, be, ad, I, i, e, bf, eh, c int32
	var ae, J, af, ag, ah, bg, bh, bi, B, d, bj, ei, ej, bk, f, bl int32
	var ek, b, o, el, em, ai, en, eo, ep, eq, bm, er, es, et, eu, ev int32
	var ew, ex, bn, ey, bo, bp, ez, eA, eB, aj, eC, eD, eE, eF, bq, eG int32
	var eH, eI, eJ, eK, eL, eM, br, eN, bs, bt, eO, eP, eQ, ak, eR, eS int32
	var eT, eU, bu, eV, eW, eX, eY, eZ, e0, bv, e1, bw, bx, e2, e3, by int32
	var e4, e5, e6, e7, K, e8, e9, fa, fb, fc, al, am, fd, bz, fe, bA int32
	var bB, ff, bC, fg, fh, fi, fj, fk, bD, bE, fl, fm, fn, fo, L, fp int32
	var fq, fr, fs, ft, bF, fu, fv, fw, fx, fy, bG, bH, fz, an, ao, fA int32
	var bI, fB, bJ, bK, fC, fD, N, fE, ap, aq, fF, fG, fH, fI, ar, bL int32
	var as, bM, bN, at, bO, bP, fJ, bQ, fK, au, bR, fL, bS, fM, bT, bU int32
	var p, O, bV, fN, fO, fP, bW, fQ, bX, fR, bY, bZ, P, fS, fT, b0 int32
	var av, aw, fU, ax, k, b1, fV, fW, ay, az, fX, b2, aA, b3, Q, R int32
	var fY, b4, fZ, f0, b5, aB, b6, aC, aD, aE, f1, f2, f3, f4, S, f5 int32
	var b7, f6, b8, f7, f8, b9, ca, cb, aF, cc, cd, f9, ce, ga, aG, cf int32
	var gb, cg, gc, gd, ge, gf, gg, gh, gi, gj, ch, ci, gk, aH, gl, cj int32
	var gm, ck, cl, gn, gp, cm, gq, cn, gr, co, cp, cq, cr, gs, gt, gu int32
	var gv, gw, C, aI, gx, l, q, gy, gz, aJ, cs, aK, ct, cu, cv, cw int32
	var aL, cx, cy, cz, cA, cB, cC, cD, cE, cF, aM, r, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, D, aN, cS, cT, gA, cU, gB, cV int32
	var cW, aO, cX, s, aP, cY, gC, cZ, aQ, c0, gD, c1, aR, c2, t, c3 int32
	var c4, gE, c5, c6, c7, gF, T, aS, gG, gH, gI, gJ, aT, gK, c8, gL int32
	var c9, da, gM, gN, gO, gP, gQ, db, dc, gR, dd, gS, gT, de, gU, df int32
	var dg, dh, di, gV, gW, gX, gY, gZ, g0, E, aU, g1, n, u, g2, g3 int32
	var aV, dj, aW, dk, dl, dm, dn, aX, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, aY, v, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, F int32
	var aZ, dJ, dK, g4, dL, g5, dM, dN, a0, dO, w, a1, dP, g6, dQ, a2 int32
	var dR, g7, dS, a3, dT, x, dU, dV, g8, dW, dX, dY, g9, U, dZ, ha int32
	var hb, d0, a4, hc, hd, he, hf, d1, d2, hg, hh, d3, hi, G, hj, hk int32
	var j, a5, hl, hm, d4, a6, a7, hn, d5, ho, a8, a9, hp, d6, g, h int32
	var d7, d8 int32
	_ = fV
	ba = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(V) {
		goto C
	}
	A = V
D:
	aa = 0
	if A == aa {
		ad = aa
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = ef + 4
	ac = aa
E:
	eg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eg < 0 {
		ad = ac
		goto p
	}
	be = ac + 1
	if A != be {
		ab = ab + 56
		ac = be
		goto E
	}
	return 0
C:
	H = 1
	W = V
F:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = d9 + H*56
	ea = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 <= ea {
		z = W
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if X != 0 {
		goto G
	}
H:
	Fn9333(m, l0, l1, y, H)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = ee
q:
	bd = H + 1
	if uint32(bd) < uint32(z) {
		H = bd
		W = z
		goto F
	}
	A = z
	goto D
G:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = 28
	Y = eb + (ec*bb + X*bb) - 4
	Z = X - 1
I:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ed != 0 {
		z = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	bc = Z - 1
	if bc != -1 {
		Y = Y - 28
		Z = bc
		goto I
	}
	goto H
p:
	if uint32(ad) < uint32(A) {
		goto J
	}
	d8 = ba
K:
	return d8
J:
	I = A
	i = ad
	e = ba
L:
	bf = i * 56
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = bf + eh
	ae = 1
	J = i + ae
	if uint32(I) <= uint32(J) {
		B = ae
		d = J
		goto r
	}
	af = c + 60
	ag = ae
	ah = J
M:
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	if bg < 0 {
		B = ag
		d = ah
		goto r
	}
	bh = base.B2i32(bg&2048 == 0) & ag
	bi = ah + 1
	if I != bi {
		af = af + 56
		ag = bh
		ah = bi
		goto M
	}
	B = bh
	d = I
r:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bj == 0 {
		g = d
		h = e
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = bj + ej - 1
	f = ei + bk*36
	bl = bk * 28
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = bl + ek
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch o {
	case 0:
		j = e
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 45:
		g = d
		h = e
		goto a
	case 42:
		goto c
	case 43:
		goto s
	case 44:
		goto l
	case 46:
		goto N
	case 47:
		goto O
	default:
	}
	switch o - 152 {
	case 0:
		goto P
	default:
		g = d
		h = e
	case 17:
		goto Q
	case 35, 36, 43:
		goto R
	case 46:
		goto S
	}
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(d7) {
		I = d7
		i = g
		e = h
		goto L
	}
	d8 = h
	goto K
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 != 0 {
		goto T
	}
U:
	if i == 0 {
		g = d
		h = j
		goto a
	}
	Fn9333(m, l0, l1, c, i)
	a = m.M
	if i <= 0 {
		g = d
		h = j
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = ho + bf - 52
	a9 = J
V:
	hp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 0 <= hp {
		goto W
	}
	g = a9 - 2
	h = j
	goto a
c:
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	if base.B2i32(hk == d)&B == 0 {
		g = d
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	j = e + 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = G
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	hi = 70
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(hi)
	g = d
	h = e
	goto a
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 <= dZ {
		goto X
	}
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= a4 {
		goto Z
	}
aa:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 <= d2 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	j = e + 1
	goto b
k:
	if U&1984 != 0 {
		goto d
	}
	goto j
ad:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dX == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if dY < 0 {
		goto d
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dX+dY*24)))
	U = g9
	goto k
ae:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if gX&2 != 0 {
		goto af
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = gZ + g0<<4
ag:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	switch aU - 7 {
	case 0:
		goto ah
	default:
	case 4:
		goto d
	}
	dV = int32(1) << (uint(aU) % 32)
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if g8 != 0 {
		U = dV
		goto k
	}
	if aU == 6 {
		goto ai
	}
	dW = dV
aj:
	U = dW
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gW = 49
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(gW)
	g = d
	h = e
	goto a
s:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aS == 1 {
		goto ak
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	gS = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(gS == d)&B == 0 {
		g = d
		h = e
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gT == 2 {
		goto al
	}
	dg = aS
am:
	switch dg&255 - 1 {
	case 0:
		goto ae
	default:
		goto ad
	case 7:
		goto an
	}
l:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cg == 1 {
		goto ao
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gp != 2 {
		g = d
		h = e
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	gq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if base.B2i32(gq == d)&B == 0 {
		g = d
		h = e
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if d != cn {
		goto ap
	}
	co = cg
aq:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cp
	switch co&255 - cp {
	case 0:
		goto ar
	default:
	case 7:
		goto as
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c6 == 0 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c7 < 0 {
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c6+c7*24)))
	T = gF
m:
	if T&1984 == 0 {
		goto j
	}
	goto d
R:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fD != 1 {
		g = d
		h = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = N + fE<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if o != 187 {
		goto t
	}
	if aq&255 != 4 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(N+fF<<4)))
	p = fG
at:
	O = *(*int32)(unsafe.Add(a, uint32(ap)))
	bV = 0
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if fN&4 != 0 {
		goto au
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+(fR|O)<<2)))
	if bY == -1 {
		av = bV
		goto n
	}
	bZ = bY
av:
	P = bZ + bX
	fS = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if fS != O {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if fT != 0 {
		goto u
	}
	aw = P
v:
	aE = aw
aw:
	if aE != 0 {
		goto ax
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = b + f3 - f4
w:
	f5 = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(f5)
	b7 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + f6
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(b8)
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f8 = base.I32_div_s(S, int32(7))
	b9 = *(*int32)(unsafe.Add(a, uint32(f7+f8)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ca != 0 {
		goto ay
	}
az:
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
S:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fm != 1 {
		g = d
		h = e
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	L = fn + fo<<5
	fp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 <= fp {
		g = d
		h = e
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if fq != 0 {
		g = d
		h = e
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fr+fs<<4)+8)))
	if ft == 1 {
		goto aA
	}
	an = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	ao = e + 1
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fA != 2 {
		j = ao
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	fB = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fB == bJ {
		G = ao
		goto f
	}
	Fn9433(m, l1, i, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	fC = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK))) = fC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = ao
	goto b
Q:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if e5 != 1 {
		g = d
		h = e
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	K = e6 + e7<<5
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if 0 <= e8 {
		g = d
		h = e
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if e9 != 0 {
		g = d
		h = e
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fa+fb<<4)+8)))
	if fc == 1 {
		goto aB
	}
	bC = -1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bC
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fg
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(fh)
	fi = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fi)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fk != 2 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != fl {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
P:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ak = eP + eQ<<5
	eR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if 0 <= eR {
		goto x
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if eS != 0 {
		goto x
	}
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(eT)
	eU = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eU)
	bu = -1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bu
	goto l
O:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = eA + eB<<5
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 0 <= eC {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if eD != 0 {
		goto y
	}
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(eE)
	eF = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eF)
	bq = -1
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bq
	goto l
N:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	em = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = el + em<<5
	en = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if 0 <= en {
		goto aE
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if eo == 0 {
		ep = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(ep)
		eq = 43
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eq)
		bm = -1
		*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bm
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = bm
		goto s
	}
aE:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if er != 1 {
		g = d
		h = e
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eu = Fn11668(m, es+et<<4)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto g
	}
	if eu == 0 {
		g = d
		h = e
		goto a
	}
	ew = 52
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ex != 2 {
		g = d
		h = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	ey = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ey != bo {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = d
	h = e
	goto a
g:
	return 0
aF:
	Fn9433(m, l1, i, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ez
	goto aG
y:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if eG != 1 {
		g = d
		h = e
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eJ = Fn11668(m, eH+eI<<4)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto g
	}
	if eJ != 0 {
		g = d
		h = e
		goto a
	}
	eL = 52
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eM != 2 {
		g = d
		h = e
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	eN = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if eN != bs {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = d
	h = e
	goto a
aH:
	Fn9433(m, l1, i, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	eO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(bt))) = eO
	goto aI
x:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if eV != 1 {
		g = d
		h = e
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eY = Fn11668(m, eW+eX<<4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto g
	}
	if eY != 0 {
		g = d
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e0 == 2 {
		goto aJ
	}
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = by
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(e4+e3<<5)+8)) = by
	j = e + 1
	goto b
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if e1 != bw {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto aK
aL:
	Fn9433(m, l1, i, bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(bx))) = e2
	goto aM
aB:
	al = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	am = e + 1
	fd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fd != 2 {
		j = am
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	fe = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if fe == bA {
		G = am
		goto f
	}
	Fn9433(m, l1, i, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	ff = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ff
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = am
	goto b
aC:
	Fn9433(m, l1, i, bE)
	a = m.M
	goto aD
aA:
	bF = -1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bF
	fu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(fv)
	fw = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(fx)
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fy != 2 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != fz {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
aN:
	Fn9433(m, l1, i, bH)
	a = m.M
	goto aO
z:
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b1 == 0 {
		goto aP
	}
	ay = b1
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(az+(fX|ay)<<2)))
	if b2 == -1 {
		goto aR
	}
	aA = b2 + az
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if b3 == k {
		aC = aA
		goto A
	}
	Q = aA
	R = b3
aS:
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fY != ay {
		goto o
	}
	if R == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b4 != fZ {
		goto o
	}
	f0 = Fn28009(m, R+16, k+16, b4)
	a = m.M
	if f0 == 0 {
		aC = Q
		goto A
	}
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if b5 == -1 {
		goto aT
	}
	aB = b5 + az
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if b6 != k {
		Q = aB
		R = b6
		goto aS
	}
	aC = aB
A:
	aD = aC
B:
	aE = aD
	goto aw
aU:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = fU + bl
	goto w
t:
	if o != 188 {
		goto aV
	}
	if aq&255 == 6 {
		fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
		fI = *(*int32)(unsafe.Add(a, uint32(N+fH<<4)))
		ax = fI
		goto z
	}
aV:
	if o == 195 {
		goto aW
	}
aX:
	if o == 195 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+as<<2-4)))
	if as != 0 {
		goto aY
	}
	bS = bL
aZ:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bM
	G = e + 1
	goto f
a0:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bT = 4
	bU = *(*int32)(unsafe.Add(a, uint32(N+fM<<(uint(bT)%32))))
	if ar != bT {
		ax = bU
		goto z
	}
	p = bU
	goto at
aW:
	ar = aq & 255
	if base.B2i32(ar == 4)|base.B2i32(ar == 6) != 0 {
		goto a0
	}
	goto aX
aY:
	bN = 0
	at = bN
	bO = as
	bP = bN
a1:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(fJ+at)))
	if bM != bQ {
		goto a2
	}
	au = bO
a3:
	bR = bP + 1
	if uint32(bR) < uint32(au) {
		at = at + 4
		bO = au
		bP = bR
		goto a1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = fL
	goto aZ
a2:
	Fn9433(m, l1, i, bQ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = fK
	goto a3
n:
	aw = av
	goto v
au:
	fO = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(O) < uint32(fO) {
		goto a4
	}
a5:
	aw = 0
	goto v
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bW = fP + O<<4
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	if fQ != 0 {
		av = bW
		goto n
	}
	goto a5
a6:
	av = bV
	goto n
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if b0 != -1 {
		bZ = b0
		goto av
	}
	goto a6
aP:
	fV = Fn11774(m, k)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = fW
	goto aQ
aR:
	aD = 0
	goto B
aT:
	aD = 0
	goto B
ax:
	f1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = b + f1 - f2
	goto w
ay:
	cb = 0
	aF = cb
	cc = cb
	cd = ca
a7:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(f9+aF)))
	if b9 != ce {
		goto a8
	}
	aG = cd
a9:
	cf = cc + 1
	if uint32(cf) < uint32(aG) {
		aF = aF + 4
		cc = cf
		cd = aG
		goto a7
	}
	goto az
a8:
	Fn9433(m, l1, i, ce)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = ga
	goto a9
ao:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = Fn11668(m, gc+gd<<4)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto g
	}
	if ge != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	aH = e + 1
	gl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gl != 2 {
		j = aH
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gm == ck {
		G = aH
		goto f
	}
	Fn9433(m, l1, i, ck)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(cl))) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = aH
	goto b
ba:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gg
	gh = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(gh)
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gj != 2 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci != gk {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
bb:
	Fn9433(m, l1, i, ci)
	a = m.M
	goto bc
ap:
	Fn9433(m, l1, i, cn)
	a = m.M
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	co = gr
	goto aq
ar:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if gt&2 != 0 {
		goto bd
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = gv + gw<<4
be:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	switch aI - 7 {
	case 0:
		goto bf
	default:
	case 4:
		goto d
	}
	c4 = int32(1) << (uint(aI) % 32)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if gE != 0 {
		T = c4
		goto m
	}
	if aI == 6 {
		goto bg
	}
	c5 = c4
bh:
	T = c5
	goto m
as:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cq == 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if cr < 0 {
		goto e
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cq+cr*24))))
	if gs&1 != 0 {
		goto e
	}
	goto j
bf:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if gx != 0 {
		goto bi
	}
	l = -2147483520
bj:
	q = *(*int32)(unsafe.Add(a, uint32(C)))
	gy = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if gy == 0 {
		goto bk
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if gz&4 != 0 {
		goto bl
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if cR == 0 {
		t = l
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aN = 24
	cS = cR * aN
	cT = cS - aN
	gA = base.I32_div_u_s(cT, aN)
	if gA&1 != 0 {
		goto bm
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cU != 0 {
		goto bn
	}
	cW = l
bo:
	aO = cW
	cX = D + 24
bp:
	if uint32(cT) < 24 {
		t = aO
		goto h
	}
	s = cX
	aP = aO
bq:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if cY != 0 {
		goto br
	}
	aQ = aP
bs:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+32))))
	if c0 != 0 {
		goto bt
	}
	aR = aQ
bu:
	c2 = s + 48
	if c2 != D+cS {
		s = c2
		aP = aR
		goto bq
	}
	t = aR
h:
	c3 = t
bv:
	T = c3
	goto m
bd:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = gu
	goto be
bi:
	l = -1073741696
	goto bj
bk:
	c3 = l | 536870912
	goto bv
bl:
	aJ = l | 2097152
	cs = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if cs == 0 {
		t = aJ
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ct = 4
	cu = cs << (uint(ct) % 32)
	cv = cu - 16
	cw = (int32(uint32(cv)>>(uint(ct)%32)) + 1) & 3
	if cw == 0 {
		goto bw
	}
	aL = aK
	cx = cw << 4
	cy = aJ
bx:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aL+8))))
	if cz != 0 {
		goto by
	}
	cA = 0
bz:
	cB = cA | cy
	cC = 16
	cD = aL + cC
	cE = cx - cC
	if cE != 0 {
		aL = cD
		cx = cE
		cy = cB
		goto bx
	}
	cF = cD
	aM = cB
bA:
	if uint32(cv) < 48 {
		t = aM
		goto h
	}
	r = cF
	cG = aM
bB:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(r+56))))
	if cH != 0 {
		goto bC
	}
	cI = 0
bD:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+40))))
	if cJ != 0 {
		goto bE
	}
	cK = 0
bF:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r+24))))
	if cL != 0 {
		goto bG
	}
	cM = 0
bH:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if cN != 0 {
		goto bI
	}
	cO = 0
bJ:
	cP = cI | (cK | (cM | (cO | cG)))
	cQ = r - -64
	if cQ != aK+cu {
		r = cQ
		cG = cP
		goto bB
	}
	t = cP
	goto h
bw:
	cF = aK
	aM = aJ
	goto bA
by:
	cA = int32(1024) << (uint(cz) % 32)
	goto bz
bC:
	cI = int32(1024) << (uint(cH) % 32)
	goto bD
bE:
	cK = int32(1024) << (uint(cJ) % 32)
	goto bF
bG:
	cM = int32(1024) << (uint(cL) % 32)
	goto bH
bI:
	cO = int32(1024) << (uint(cN) % 32)
	goto bJ
bm:
	aO = l
	cX = D
	goto bp
bn:
	gB = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if gB != 0 {
		goto bK
	}
	cV = 4194304
bL:
	cW = int32(int64(int32(1024)<<(uint(cU)%32))|int64(cV)) | l
	goto bo
bK:
	cV = 8388608
	goto bL
br:
	gC = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if gC != 0 {
		goto bM
	}
	cZ = 4194304
bN:
	aQ = int32(int64(int32(1024)<<(uint(cY)%32))|int64(cZ)) | aP
	goto bs
bM:
	cZ = 8388608
	goto bN
bt:
	gD = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if gD != 0 {
		goto bO
	}
	c1 = 4194304
bP:
	aR = int32(int64(int32(1024)<<(uint(c0)%32))|int64(c1)) | aQ
	goto bu
bO:
	c1 = 8388608
	goto bP
bg:
	c5 = -2147483584
	goto bh
ak:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = Fn11668(m, gG+gH<<4)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto g
	}
	if gI != 0 {
		goto bQ
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	gO = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(gO)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(gP)
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gQ != 2 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc != gR {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	aT = e + 1
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gK != 2 {
		j = aT
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	gL = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if gL == c9 {
		G = aT
		goto f
	}
	Fn9433(m, l1, i, c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	gM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	*(*int32)(unsafe.Add(a, uint32(da))) = gM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = aT
	goto b
bR:
	Fn9433(m, l1, i, dc)
	a = m.M
	goto bS
al:
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if d != de {
		goto bT
	}
	df = aS
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	dg = df
	goto am
bT:
	Fn9433(m, l1, i, de)
	a = m.M
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	df = gU
	goto bU
an:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dh == 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di < 0 {
		goto e
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(dh+di*24))))
	if gV&1 == 0 {
		goto j
	}
	goto e
ah:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if g1 != 0 {
		goto bV
	}
	n = -2147483520
bW:
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if g2 == 0 {
		goto bX
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if g3&4 != 0 {
		goto bY
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if dI == 0 {
		x = n
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aZ = 24
	dJ = dI * aZ
	dK = dJ - aZ
	g4 = base.I32_div_u_s(dK, aZ)
	if g4&1 != 0 {
		goto bZ
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if dL != 0 {
		goto b0
	}
	dN = n
b1:
	a0 = dN
	dO = F + 24
b2:
	if uint32(dK) < 24 {
		x = a0
		goto i
	}
	w = dO
	a1 = a0
b3:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if dP != 0 {
		goto b4
	}
	a2 = a1
b5:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(w+32))))
	if dR != 0 {
		goto b6
	}
	a3 = a2
b7:
	dT = w + 48
	if dT != F+dJ {
		w = dT
		a1 = a3
		goto b3
	}
	x = a3
i:
	dU = x
b8:
	U = dU
	goto k
af:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = gY
	goto ag
bV:
	n = -1073741696
	goto bW
bX:
	dU = n | 536870912
	goto b8
bY:
	aV = n | 2097152
	dj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if dj == 0 {
		x = aV
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dk = 4
	dl = dj << (uint(dk) % 32)
	dm = dl - 16
	dn = (int32(uint32(dm)>>(uint(dk)%32)) + 1) & 3
	if dn == 0 {
		goto b9
	}
	aX = aW
	do = dn << 4
	dp = aV
ca:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aX+8))))
	if dq != 0 {
		goto cb
	}
	dr = 0
cc:
	ds = dr | dp
	dt = 16
	du = aX + dt
	dv = do - dt
	if dv != 0 {
		aX = du
		do = dv
		dp = ds
		goto ca
	}
	dw = du
	aY = ds
cd:
	if uint32(dm) < 48 {
		x = aY
		goto i
	}
	v = dw
	dx = aY
ce:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v+56))))
	if dy != 0 {
		goto cf
	}
	dz = 0
cg:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(v+40))))
	if dA != 0 {
		goto ch
	}
	dB = 0
ci:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v+24))))
	if dC != 0 {
		goto cj
	}
	dD = 0
ck:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if dE != 0 {
		goto cl
	}
	dF = 0
cm:
	dG = dz | (dB | (dD | (dF | dx)))
	dH = v - -64
	if dH != aW+dl {
		v = dH
		dx = dG
		goto ce
	}
	x = dG
	goto i
b9:
	dw = aW
	aY = aV
	goto cd
cb:
	dr = int32(1024) << (uint(dq) % 32)
	goto cc
cf:
	dz = int32(1024) << (uint(dy) % 32)
	goto cg
ch:
	dB = int32(1024) << (uint(dA) % 32)
	goto ci
cj:
	dD = int32(1024) << (uint(dC) % 32)
	goto ck
cl:
	dF = int32(1024) << (uint(dE) % 32)
	goto cm
bZ:
	a0 = n
	dO = F
	goto b2
b0:
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if g5 != 0 {
		goto cn
	}
	dM = 4194304
co:
	dN = int32(int64(int32(1024)<<(uint(dL)%32))|int64(dM)) | n
	goto b1
cn:
	dM = 8388608
	goto co
b4:
	g6 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if g6 != 0 {
		goto cp
	}
	dQ = 4194304
cq:
	a2 = int32(int64(int32(1024)<<(uint(dP)%32))|int64(dQ)) | a1
	goto b5
cp:
	dQ = 8388608
	goto cq
b6:
	g7 = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if g7 != 0 {
		goto cr
	}
	dS = 4194304
cs:
	a3 = int32(int64(int32(1024)<<(uint(dR)%32))|int64(dS)) | a2
	goto b7
cr:
	dS = 8388608
	goto cs
ai:
	dW = -2147483584
	goto aj
X:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hb = base.I32_div_s(f-ha, int32(36))
	Fn9429(m, l1, hb, dZ)
	a = m.M
	d0 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d0
	goto Y
Z:
	hc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hc != a4 {
		goto ct
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = hf
cu:
	d1 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	goto aa
ct:
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	he = base.I32_div_s(f-hd, int32(36))
	Fn9429(m, l1, he, a4)
	a = m.M
	goto cu
ab:
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hh = base.I32_div_s(f-hg, int32(36))
	Fn9429(m, l1, hh, d2)
	a = m.M
	d3 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d3
	goto ac
T:
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d4 = 28
	a6 = hl + (hm*d4 + a5*d4) - 4
	a7 = a5 - 1
cv:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if hn != 0 {
		g = d
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	d5 = a7 - 1
	if d5 != -1 {
		a6 = a6 - 28
		a7 = d5
		goto cv
	}
	goto U
W:
	d6 = a9 - 1
	if 2 <= d6 {
		a8 = a8 - 56
		a9 = d6
		goto V
	}
	g = d
	h = j
	goto a
}
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, w, i, j, d, b, x, k, e, y, z, l, n, A, B, o int32
	var f, C, D, p, q, E, r, g, F, G, s, t, H, h, I, J int32
	var u, v, K int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = w + l2<<5
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l1 != j {
		goto b
	}
	h = c + l1*36
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 != I {
		goto c
	}
	v = 24
d:
	K = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	return
b:
	d = j
a:
	b = c + d*36
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == x {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if l2 == B {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != l1 {
		d = r
		goto a
	}
	g = c + l1*36
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if l2 != F {
		goto g
	}
	t = 24
h:
	H = *(*int32)(unsafe.Add(a, uint32(g+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != l1 {
		d = k
		goto a
	}
	e = c + l1*36
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != y {
		goto i
	}
	n = 24
j:
	A = *(*int32)(unsafe.Add(a, uint32(e+n)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z == l2 {
		goto k
	}
	l = 32
l:
	n = l
	goto j
k:
	l = 28
	goto l
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != l1 {
		d = o
		goto a
	}
	f = c + l1*36
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if l2 != C {
		goto m
	}
	q = 24
n:
	E = *(*int32)(unsafe.Add(a, uint32(f+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	return
m:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D == l2 {
		goto o
	}
	p = 32
p:
	q = p
	goto n
o:
	p = 28
	goto p
g:
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == l2 {
		goto q
	}
	s = 32
r:
	t = s
	goto h
q:
	s = 28
	goto r
c:
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J == l2 {
		goto s
	}
	u = 32
t:
	v = u
	goto d
s:
	u = 28
	goto t
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, ay, c, d, A, B, az, aA, aB, aC, e, aD, aE, aF int32
	var C, aG, aH, aI, aJ, D, aK, aL, aM, aN, f, aO, aP, aQ, aR, E int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, F, a3, a4, G, a5 int32
	var a6, a7, a8, H, a9, ba, bb, bc, bd, be, bf, I, bg, bh, bi, bj int32
	var J, bk, bl, bm, bn, bo, bp, bq, br, K, bs, bt, bu, bv, L, bw int32
	var bx, by, bz, bA, bB, bC, bD, N, bE, bF, bG, bH, O, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, P, bQ, bR, bS, bT, Q, bU, bV, bW, bX, bY int32
	var bZ, R, b0, b1, b2, b3, S, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var T, cd, ce, cf, cg, U, ch, ci, cj, ck, cl, cm, cn, co, V, cp int32
	var cq, cr, cs, W, ct, cu, cv, cw, cx, cy, cz, cA, cB, X, cC, cD int32
	var cE, cF, Y, cG, cH, cI, cJ, Z, cK, cL, cM, cN, cO, aa, cP, cQ int32
	var cR, cS, ab, cT, cU, cV, cW, cX, cY, ac, cZ, c0, c1, c2, ad, c3 int32
	var c4, c5, c6, c7, g, h, c8, i, j, k, ae, af, ag, l, ah, n int32
	var ai, c9, da, db, dc, aj, dd, de, df, o, dg, p, q, r, ak, al int32
	var am, s, an, t, dh, di, dj, dk, ao, dl, dm, dn, do, ap, dp, dq int32
	var dr, ds, u, dt, v, w, x, aq, ar, as, y, at, z, du, dv, dw int32
	var dx, au, dy, dz, dA, dB, av, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	aw = m.G0
	b = aw - 688
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ax != 95 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if ay != 95 {
		goto b
	}
	c = l2 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch d - 5 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if h != l2 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai&16 != 0 {
		goto s
	}
	aj = ai
t:
	if aj&1 != 0 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	Fn11872(m, 2, 8394219, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
b:
	m.G0 = b + 688
	return
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dJ
	Fn11874(m, l3, 8811999, b+336)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dG
	Fn11874(m, l3, 8811999, b+144)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d0 = *(*int64)(unsafe.Add(a, uint32(c)))
	d1 = *(*int64)(unsafe.Add(a, uint32(X)))
	if d0^8391155484244270943|(d1^7310575247908893797) != 0 {
		goto c
	}
	Fn9616(m, 1, l0, l1, l3)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac&16 != 0 {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cZ
	Fn11872(m, l3, 8969742, b+304)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = c2
y:
	if ad&1 == 0 {
		goto z
	}
A:
	Fn9617(m, 0, l0, l1, l3, 128)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn9615(m, l0, l1, l3, 256)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
p:
	dY = *(*int64)(unsafe.Add(a, uint32(c)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2+21)))
	if dY^7598247067776278367|(dZ^7312272859201106533) != 0 {
		goto c
	}
	Fn9616(m, 1, l0, l1, l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa&16 != 0 {
		goto B
	}
	ab = aa
C:
	if ab&1 == 0 {
		goto D
	}
E:
	Fn9617(m, 0, l0, l1, l3, 128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn9615(m, l0, l1, l3, 16384)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
F:
	dU = *(*int64)(unsafe.Add(a, uint32(c)))
	dV = *(*int64)(unsafe.Add(a, uint32(A)))
	if dU^7595168362051952479|(dV^8027224784820855397) == 0 {
		goto G
	}
	dW = *(*int64)(unsafe.Add(a, uint32(c)))
	X = l2 + 19
	dX = *(*int64)(unsafe.Add(a, uint32(X)))
	if dW^7809639168886398815|(dX^7312272859201106533) != 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cC != 0 {
		goto H
	}
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y&16 != 0 {
		goto J
	}
	Z = Y
K:
	if Z&1 == 0 {
		goto L
	}
M:
	Fn9615(m, l0, l1, l3, 128)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
N:
	dS = *(*int64)(unsafe.Add(a, uint32(c)))
	dT = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dS^7598263560467406687|(dT^26478) != 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b9 != 0 {
		goto O
	}
P:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T&16 != 0 {
		goto Q
	}
	U = T
R:
	if U&1 == 0 {
		goto S
	}
T:
	Fn9615(m, l0, l1, l3, 64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
o:
	dQ = *(*int64)(unsafe.Add(a, uint32(c)))
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(l2+24))))
	if dQ^8391169743467536223|(dR^1667855457) != 0 {
		goto c
	}
	Fn9616(m, 2, l0, l1, l3)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R&16 != 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = b0
	Fn11872(m, l3, 8969742, b+640)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = b3
V:
	if S&1 == 0 {
		goto W
	}
X:
	Fn9617(m, 0, l0, l1, l3, 64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn9617(m, 1, l0, l1, l3, 128)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
k:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l2+20))))
	if bN^1633902431|(bO^27756) != 0 {
		goto c
	}
	Fn9616(m, 2, l0, l1, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P&16 != 0 {
		goto Y
	}
	Q = P
Z:
	if Q&1 == 0 {
		goto aa
	}
ab:
	Fn9617(m, 0, l0, l1, l3, 64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn9617(m, 1, l0, l1, l3, 128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if bp^1853185887|(bq^1952805742) == 0 {
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2+19)))
	if bB^1936285535|(bC^1952805747) != 0 {
		goto c
	}
	Fn9616(m, 1, l0, l1, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if N&16 != 0 {
		goto ae
	}
	O = N
af:
	if O&1 == 0 {
		goto ag
	}
ah:
	Fn9617(m, 0, l0, l1, l3, 64)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn9615(m, l0, l1, l3, 12)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = l2 + 20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a2^1701273439|(a3^116) == 0 {
		goto ai
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bd^1702059871|(be^116) != 0 {
		goto c
	}
	Fn9616(m, 2, l0, l1, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&16 != 0 {
		goto aj
	}
	J = I
ak:
	if J&1 == 0 {
		goto al
	}
am:
	Fn9617(m, 0, l0, l1, l3, 64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn9615(m, l0, l1, l3, 16384)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
l:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	E = l2 + 19
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR^1818451807|(aS^1701736300) != 0 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aT != 0 {
		goto an
	}
ao:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aX&16 != 0 {
		goto ap
	}
aq:
	Fn9615(m, l0, l1, l3, 16384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
m:
	dO = *(*int64)(unsafe.Add(a, uint32(c)))
	C = l2 + 24
	dP = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dO^8462954688753721183|(dP^29795) != 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aG != 0 {
		goto ar
	}
as:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D&16 != 0 {
		goto at
	}
	f = D
au:
	if f&8192 != 0 {
		goto u
	}
	if f&536870912 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aO
	Fn11874(m, l3, 9007282, b+320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dM = *(*int64)(unsafe.Add(a, uint32(c)))
	A = l2 + 19
	dN = *(*int64)(unsafe.Add(a, uint32(A)))
	if dM^8247343735774601055|(dN^8386676065534439023) != 0 {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B&16 != 0 {
		goto av
	}
	e = B
aw:
	if e&8192 != 0 {
		goto v
	}
	if e&536870912 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn11874(m, l3, 9007282, b+128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	Fn11872(m, l3, 8969775, b+160)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = aC
		goto aw
	}
a:
	return
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aH
	Fn11872(m, l3, 8503977, b+368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto as
at:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aK
	Fn11872(m, l3, 8969775, b+352)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = aN
	goto au
an:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aU
	Fn11872(m, l3, 8503977, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto ao
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aY
	Fn11872(m, l3, 8969775, b+432)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto aq
ai:
	Fn9616(m, 1, l0, l1, l3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G&16 != 0 {
		goto ax
	}
	H = G
ay:
	if H&1 == 0 {
		goto az
	}
aA:
	Fn9617(m, 0, l0, l1, l3, 64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = a5
	Fn11872(m, l3, 8969775, b+544)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = a8
	goto ay
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = a9
	Fn11872(m, 2, 8394219, b+528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto aA
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = bg
	Fn11872(m, l3, 8969775, b+576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = bj
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bk
	Fn11872(m, 2, 8394219, b+560)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto am
ad:
	Fn9616(m, 1, l0, l1, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K&16 != 0 {
		goto aB
	}
	L = K
aC:
	if L&1 == 0 {
		goto aD
	}
aE:
	Fn9617(m, 0, l0, l1, l3, 64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn9615(m, l0, l1, l3, 16384)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bs
	Fn11872(m, l3, 8969775, b+480)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = bv
	goto aC
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bw
	Fn11872(m, 2, 8394219, b+464)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto aE
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bE
	Fn11872(m, l3, 8969775, b+512)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = bH
	goto af
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bI
	Fn11872(m, 2, 8394219, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ah
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = bQ
	Fn11872(m, l3, 8969775, b+608)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = bT
	goto Z
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = bU
	Fn11872(m, 2, 8394219, b+592)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ab
U:
	S = R
	goto V
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = b4
	Fn11872(m, 2, 8394219, b+624)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto X
O:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ca
	Fn11872(m, l3, 8503977, b+416)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto P
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cd
	Fn11872(m, l3, 8969775, b+400)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = cg
	goto R
S:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ch
	Fn11872(m, 2, 8394219, b+384)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto T
G:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cl != 0 {
		goto aF
	}
aG:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V&16 != 0 {
		goto aH
	}
	W = V
aI:
	if W&1 == 0 {
		goto aJ
	}
aK:
	Fn9615(m, l0, l1, l3, 130)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if cx&32 == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy-12))))
	if cz&2 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	Fn11872(m, 8192, 8938967, b+176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cm
	Fn11872(m, l3, 8503977, b+224)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto aG
aH:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cp
	Fn11872(m, l3, 8969775, b+208)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = cs
	goto aI
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ct
	Fn11872(m, 2, 8394219, b+192)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aK
H:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn11872(m, l3, 8503977, b+272)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto I
J:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
	Fn11872(m, l3, 8969775, b+256)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = cJ
	goto K
L:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	Fn11872(m, 2, 8394219, b+240)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cP
	Fn11872(m, l3, 8969775, b+672)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = cS
	goto C
D:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cT
	Fn11872(m, 2, 8394219, b+656)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto E
x:
	ad = ac
	goto y
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c3
	Fn11872(m, 2, 8394219, b+288)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto A
d:
	o = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if o != l2 {
		goto aL
	}
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if dh != 0 {
		goto aN
	}
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ao&16 != 0 {
		goto aP
	}
	ap = ao
aQ:
	if ap&1 == 0 {
		goto aR
	}
aS:
	Fn9615(m, l0, l1, l3, 128)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d != c8 {
		goto d
	}
	i = 0
	if d == i {
		n = i
		goto e
	}
	j = c
	k = h + 16
	ae = d
aT:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af == ag {
		goto aU
	}
	n = af - ag
e:
	if n != 0 {
		goto d
	}
	goto r
aU:
	l = 1
	ah = ae - l
	if ah != 0 {
		j = j + l
		k = k + l
		ae = ah
		goto aT
	}
	n = i
	goto e
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	Fn11872(m, l3, 8969775, b+16)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = dc
	goto t
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u != l2 {
		goto aV
	}
aW:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if du != 0 {
		goto aX
	}
aY:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if au&16 != 0 {
		goto aZ
	}
	av = au
a0:
	if av&1 == 0 {
		goto a1
	}
g:
	Fn9615(m, l0, l1, l3, 16384)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
aL:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != dg {
		goto f
	}
	p = 0
	if d == p {
		t = p
		goto h
	}
	q = c
	r = o + 16
	ak = d
a2:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if al == am {
		goto a3
	}
	t = al - am
h:
	if t != 0 {
		goto f
	}
	goto aM
a3:
	s = 1
	an = ak - s
	if an != 0 {
		q = q + s
		r = r + s
		ak = an
		goto a2
	}
	t = p
	goto h
aN:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	Fn11872(m, l3, 8503977, b - -64)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aO
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dl
	Fn11872(m, l3, 8969775, b+48)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = do
	goto aQ
aR:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	Fn11872(m, 2, 8394219, b+32)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aS
aV:
	dt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d != dt {
		goto b
	}
	v = 0
	if d == v {
		z = v
		goto i
	}
	w = c
	x = u + 16
	aq = d
a4:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ar == as {
		goto a5
	}
	z = ar - as
i:
	if z != 0 {
		goto b
	}
	goto aW
a5:
	y = 1
	at = aq - y
	if at != 0 {
		w = w + y
		x = x + y
		aq = at
		goto a4
	}
	z = v
	goto i
aX:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dv
	Fn11872(m, l3, 8503977, b+112)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aY
aZ:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dy
	Fn11872(m, l3, 8969775, b+96)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = dB
	goto a0
a1:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	Fn11872(m, 2, 8394219, b+80)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn10016(m *base.Module, l0 int32) {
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
	da = 25638833
	db = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	dc = db | 4
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(dc)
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
	de = 25638312
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = c + 16
	*(*int32)(unsafe.Add(a, _consts[10])) = ao
	dg = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, _consts[10])) = aB
	m.G0 = c + 208
	br = 0
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(br)
	if l0 == br {
		goto U
	}
	v = 0
	*(*int64)(unsafe.Add(a, _consts[14])) = v
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cU
	*(*int32)(unsafe.Add(a, _consts[16])) = cU
	*(*int64)(unsafe.Add(a, _consts[17])) = v
	*(*int64)(unsafe.Add(a, _consts[18])) = v
	*(*int64)(unsafe.Add(a, _consts[19])) = v
	*(*int64)(unsafe.Add(a, _consts[20])) = v
	*(*int64)(unsafe.Add(a, _consts[21])) = v
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	aT = *(*int32)(unsafe.Add(a, _consts[23]))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aT
	if aT != cV {
		goto V
	}
W:
	c2 = l0
X:
	c3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(c3) < 2 {
		goto m
	}
	c4 = c3 << 2
	c5 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	*(*int64)(unsafe.Add(a, _consts[26])) = 0
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(N)
	*(*int32)(unsafe.Add(a, _consts[28])) = N
	*(*int32)(unsafe.Add(a, _consts[29])) = N
	*(*int32)(unsafe.Add(a, _consts[30])) = N
	*(*int32)(unsafe.Add(a, _consts[31])) = N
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
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	if O != aw {
		goto ac
	}
	ax = O
	ay = au
ad:
	az = c + 16
	*(*int32)(unsafe.Add(a, _consts[10])) = az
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
	dh = *(*int32)(unsafe.Add(a, _consts[32]))
	be = 1
	z = bd - be
	di = *(*int32)(unsafe.Add(a, _consts[33]))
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
	dm = 25642860
	R = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bg = 0
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if dn&4 != 0 {
		goto ag
	}
	bi = *(*int32)(unsafe.Add(a, _consts[35]))
	dr = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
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
	do = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(R) < uint32(do) {
		goto al
	}
am:
	aD = 0
	goto y
al:
	dp = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn12165(m, aE, bo)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11324(m, 25638224)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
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
	dE = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn11804(m, dH)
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
	Fn9443(m, C)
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
	Fn9443(m, D)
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
	Fn11320(m, f)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dS&128 != 0 {
		goto au
	}
	Fn9443(m, f)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
e:
	Fn9443(m, k)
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
	Fn9443(m, U)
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
	Fn11805(m, 25638328)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn11322(m, bN)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[40]))
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if aK != 0 {
		goto aB
	}
	cT = l0
aC:
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ft != 0 {
		goto aD
	}
aE:
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if fv != 0 {
		goto aF
	}
aG:
	Fn11761(m, 25638600, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	Fn11761(m, 25638616, 1104)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn11761(m, 25638632, 1104)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn11323(m, 25639388)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	Fn11323(m, 25639432)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	Fn11761(m, 25639476, 7440)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	c2 = cT
	goto X
ar:
	Fn11327(m, e, 7439)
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
	Fn28045(m, f)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[41]))
	bM = *(*int32)(unsafe.Add(a, uint32(d7+X)))
	if bM == 0 {
		goto f
	}
	bN = bM
	goto az
aA:
	d9 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn11215(m, cv)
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
	Fn11320(m, h)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if e9&128 != 0 {
		goto aS
	}
	Fn9443(m, h)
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
	Fn11322(m, cL)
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
	Fn11322(m, cO)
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
	Fn9443(m, F)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
F:
	goto aK
a2:
	ed = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn10112(m, bU, aR)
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
	Fn11215(m, b4)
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
	Fn11804(m, n)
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
	er = *(*int32)(unsafe.Add(a, _consts[41]))
	es = *(*int32)(unsafe.Add(a, uint32(er+b7)))
	if es == 0 {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn11320(m, G)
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
	eO = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn11804(m, eB)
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
	Fn11804(m, eH)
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
	Fn11320(m, g)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eM&128 != 0 {
		goto bp
	}
	Fn9443(m, g)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	goto bk
bp:
	Fn28045(m, g)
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
	Fn11804(m, eX)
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
	Fn11804(m, p)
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
	Fn28045(m, h)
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
	Fn11322(m, cD)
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
	ff = *(*int32)(unsafe.Add(a, _consts[41]))
	cC = *(*int32)(unsafe.Add(a, uint32(ff+ad)))
	if cC == 0 {
		goto d
	}
	cD = cC
	goto bt
bu:
	fh = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(fh+cE))) = 0
	goto d
aW:
	fm = *(*int32)(unsafe.Add(a, _consts[41]))
	cK = *(*int32)(unsafe.Add(a, uint32(fm+ag)))
	if cK == 0 {
		goto i
	}
	cL = cK
	goto aX
aY:
	fo = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(fo+cM))) = 0
	goto i
aZ:
	fq = *(*int32)(unsafe.Add(a, _consts[41]))
	cN = *(*int32)(unsafe.Add(a, uint32(fq+ai)))
	if cN == 0 {
		goto b
	}
	cO = cN
	goto a0
a1:
	fs = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(fs+cP))) = 0
	goto b
aD:
	Fn11805(m, 25638568)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	goto aE
aF:
	Fn11805(m, 25638584)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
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
func Fn11366(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9443(m, n)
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
	c0 = Fn9490(m, bq)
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
	dc = Fn11886(m)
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
	Fn11277(m, l0+88, dl+bD, 0)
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
	Fn11357(m, l0, ak, dx)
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
	Fn11277(m, al, dz+bM, 0)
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
	dG = Fn28009(m, Q+16, d+16, bS)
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
	v = *(*int32)(unsafe.Add(a, _consts[42]))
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
	j = Fn9490(m, as)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[42])) = j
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
	k = Fn9441(m, 40)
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
		dZ = Fn11775(m, d+16, dY)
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
	Fn11277(m, l0+44, d5+b5, 0)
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
	cd = 8401757
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	if ax != 0 {
		goto aS
	}
	ce = 8401770
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
	Fn11874(m, 64, 9034343, b+16)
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
	cc = 8477100
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	Fn11874(m, 64, 9034916, b+32)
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
	Fn11874(m, 64, 9034576, b+48)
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
	Fn11874(m, 64, 9035937, b - -64)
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
	Fn11874(m, 64, 9034756, b+80)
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
	cA = Fn9490(m, aX)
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
	cr = Fn9490(m, aC)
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
	Fn9443(m, T)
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
	cp = Fn9441(m, aC)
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
	Fn28045(m, T)
	a = m.M
	goto be
aX:
	cy = Fn9441(m, aX)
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
	cO = Fn9490(m, bb)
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
	Fn9443(m, ac)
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
	cM = Fn9441(m, bb)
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
	Fn28045(m, ac)
	a = m.M
	goto br
z:
	cY = Fn9441(m, bq)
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
	Fn11367(m, dp, dq, l0)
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
	dH = Fn11368(m, l0, f, d)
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
	Fn11369(m, d9, ea, l0, 0, b7)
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
	Fn11874(m, 1, 9253160, b)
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
	Fn11370(m, l0, l1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aP
aU:
	cc = 8876096
	goto aV
aQ:
	cd = 8401880
	goto aR
aS:
	ce = 8401889
	goto aT
}
func Fn11856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, e, b, ag, w, ah, x, bt, y, bu, bv, ai, bw, aj, j, ak int32
	var al, bx, by, am, z, A, B, bz, bA, bB, an, bC, ao, ap, aq, bD int32
	var bE, bF, ar, bG, as, at, c, au, bH, bI, d, bJ, bK, bL, h, bM int32
	var av, k, C, aw, D, bN, E, bO, bP, ax, bQ, ay, az, aA, bR, bS int32
	var bT, aB, bU, f, bV, bW, aC, F, bX, G, bY, bZ, aD, b0, aE, aF int32
	var aG, aH, H, b1, I, b2, b3, aI, b4, aJ, l, aK, aL, b5, b6, J int32
	var b7, b8, n, b9, ca, cb, cc, aM, cd, ce, cf, cg, aN, o, K, aO int32
	var L, ch, N, ci, cj, aP, ck, O, aQ, aR, aS, aT, aU, p, cl, cm int32
	var cn, co, aV, cp, q, aW, cq, P, cr, cs, Q, ct, cu, cv, aX, cw int32
	var aY, aZ, a0, cx, cy, cz, cA, cB, R, cC, cD, cE, cF, i, cG, cH int32
	var a1, cI, a2, S, a3, r, T, a4, a5, cJ, U, cK, cL, s, a6, V int32
	var a7, a8, cM, W, t, X, a9, Y, cN, Z, cO, cP, ba, cQ, bb, bc int32
	var bd, cR, cS, cT, cU, be, u, aa, bf, ab, cV, ac, cW, cX, bg, cY int32
	var bh, bi, bj, bk, cZ, g, c0, v, ad, bl, ae, c1, af, c2, c3, bm int32
	var c4, bn, bo, bp, bq, c5, c6, c7, br, c8, c9 int32
	var da, db int64
	var dc float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bu, bA, bO, bY, b2, ca, ci, cm, cu, cO, cW, c2
	bs = m.G0
	e = bs - 32
	m.G0 = e
	b = l1
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ag != 10 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	b = cU + 8
	goto f
b:
	m.G0 = e + 32
	return
c:
	Fn11857(m, l0, 23161624, l2, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
h:
	g = Fn11655(m, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto i
	}
	af = v
j:
	c2 = Fn11745(m, l0, af, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = af
	bo = bm
	bp = c4
k:
	if v != 0 {
		goto l
	}
m:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = bn
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if c6&64 != 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	br = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto b
	}
	Fn9443(m, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
n:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto o
	}
	ac = u
p:
	cW = Fn11745(m, l0, ac, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = bg
	bi = ac
	bj = cY
q:
	if u != 0 {
		goto r
	}
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bi
	goto b
g:
	switch ag - 4 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
	case 3:
		goto v
	case 4:
		goto w
	default:
		goto h
	}
	goto n
u:
	dc = *(*float64)(unsafe.Add(a, uint32(b)))
	cS = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn11748(m, l0, dc, cS, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
t:
	a2 = e + 31
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S < 0 {
		goto x
	}
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(cL)
	s = S
	a6 = a2
y:
	V = a6 - 1
	a7 = 10
	a8 = base.I32_div_u_s(s, a7)
	cM = s - a8*a7 | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cM)
	if 9 < uint32(s) {
		s = a8
		a6 = V
		goto y
	}
	W = V
z:
	t = a2 - W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		goto A
	}
	Z = t
B:
	cO = Fn11745(m, l0, Z, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = Z
	bc = ba
	bd = cQ
C:
	if t != 0 {
		goto D
	}
E:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = bb
	goto b
w:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(au)+19)))
	if bH&64 != 0 {
		goto F
	}
	d = 0
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	h = m.T0[bL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	av = h + 16
	k = Fn28022(m, av)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto H
	}
	E = k
I:
	bO = Fn11745(m, l0, E, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = E
	az = ax
	aA = bQ
J:
	if k != 0 {
		goto K
	}
L:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ay
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bS&64 != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = bT - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+19)))
	if bW&16 == 0 {
		goto M
	}
	if f == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = aH + 5
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(b1) {
		aJ = f
		l = H
		aK = aH
		goto O
	}
	I = H
P:
	b2 = Fn11745(m, l0, I, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = aI
	l = I
	aK = b4
O:
	aL = aJ + aK
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(aL)+20)) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = b6
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+308))
	if b8 != 0 {
		goto Q
	}
	aT = J
	aU = l
R:
	p = aU + 1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cl) <= uint32(p) {
		goto S
	}
	aV = aT
T:
	cp = 10
	*(*uint8)(unsafe.Add(a, uint32(aV+p+15))) = uint8(cp)
	q = p
U:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = q
	if d != 0 {
		goto V
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cs&32 == 0 {
		goto W
	}
X:
	Q = q + 12
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ct) <= uint32(Q) {
		goto Y
	}
	aY = aW
	aZ = q
Z:
	a0 = aY + aZ
	cx = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = cx
	db = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = db
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = Q
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto aa
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = ah + 6
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bt) {
		aj = w
		j = x
		ak = ah
		goto ab
	}
	y = x
ac:
	bu = Fn11745(m, l0, y, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	j = y
	ak = bw
ab:
	al = aj + ak
	bx = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(al)+20)) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = by
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A&64 != 0 {
		goto ad
	}
	if A&32 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A | 32
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = bF
af:
	Fn11857(m, l0, ar, l2, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at&64 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = at & -97
	goto b
aa:
	y = 6
	goto ac
a:
	return
ad:
	ar = z
	goto af
ae:
	B = j + 12
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bz) <= uint32(B) {
		goto ag
	}
	ao = am
	ap = j
ah:
	aq = ap + ao
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = bD
	da = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = da
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = B
	goto b
ag:
	bA = Fn11745(m, l0, B, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = an
	ap = bC
	goto ah
F:
	bI = *(*int32)(unsafe.Add(a, uint32(au)+24))
	d = c + bI<<4 + 44
	goto G
H:
	aw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aw + k
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bN) {
		ay = D
		az = C
		aA = aw
		goto J
	}
	E = D
	goto I
K:
	base.MemoryCopy(m, az+aA+16, av, k)
	goto L
M:
	if f == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = aC + 8
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bX) {
		aE = f
		aF = F
		aG = aC
		goto aj
	}
	G = F
ak:
	bY = Fn11745(m, l0, G, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = aD
	aF = G
	aG = b0
aj:
	*(*int64)(unsafe.Add(a, uint32(aE+aG)+16)) = 753336324905389856
	q = aF
	goto U
ai:
	G = 8
	goto ak
N:
	I = 5
	goto P
Q:
	n = l + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b9) <= uint32(n) {
		goto al
	}
	aM = J
am:
	cd = 58
	*(*uint8)(unsafe.Add(a, uint32(aM+n+15))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = n
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+308))
	aN = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[50])))
	o = Fn28022(m, aN)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != 0 {
		goto an
	}
	N = o
ao:
	ci = Fn11745(m, l0, N, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	O = N
	aQ = aP
	aR = ck
ap:
	if o != 0 {
		goto aq
	}
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = O
	aT = aS
	aU = O
	goto R
al:
	ca = Fn11745(m, l0, n, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = cc
	goto am
an:
	aO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aO + o
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(ch) {
		O = L
		aQ = K
		aR = aO
		goto ap
	}
	N = L
	goto ao
aq:
	base.MemoryCopy(m, aQ+aR+16, aN, o)
	goto ar
S:
	cm = Fn11745(m, l0, p, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = co
	goto T
e:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cG&64 != 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto b
	}
	Fn11322(m, i)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
W:
	R = Fn11596(m, b, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cD | 32
	Fn11857(m, l0, R, l2, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cF & -33
	i = R
	goto e
as:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cz | 32
	Fn11857(m, l0, P, l2, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cB & -33
	i = P
	goto e
V:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cq&32 != 0 {
		goto X
	}
	P = Fn11596(m, b, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if P != 0 {
		goto as
	}
	goto c
Y:
	cu = Fn11745(m, l0, Q, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = aX
	aZ = cw
	goto Z
x:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(a3)
	r = a3 - S
	T = e + 30
at:
	a4 = 10
	a5 = base.I32_div_u_s(r, a4)
	cJ = r - a5*a4 | 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cJ)
	U = T - 1
	if 9 < uint32(r) {
		r = a5
		T = U
		goto at
	}
	cK = 45
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cK)
	W = U
	goto z
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = a9 + t
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(cN) {
		bb = Y
		bc = X
		bd = a9
		goto C
	}
	Z = Y
	goto B
D:
	base.MemoryCopy(m, bc+bd+16, W, t)
	goto E
o:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bf + u
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(cV) {
		bh = aa
		bi = ab
		bj = bf
		goto q
	}
	ac = ab
	goto p
r:
	bk = 16
	base.MemoryCopy(m, bh+bj+bk, be+bk, u)
	goto s
i:
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bl + v
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(c1) {
		bn = ae
		bo = ad
		bp = bl
		goto k
	}
	af = ae
	goto j
l:
	bq = 16
	base.MemoryCopy(m, bo+bp+bq, g+bq, v)
	goto m
}
func Fn11857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, bJ, b, w, l, ap, bK, x, bL, y, bM, bN, bO, z, aq, bP int32
	var A, ar, B, as, C, bQ, D, bR, bS, at, bT, au, av, aw, bU, E int32
	var ax, ay, az, aA, aB, bV, g, n, c, aC, aD, bW, bX, bY, bZ, b0 int32
	var aE, o, F, d, aF, aG, b1, p, aH, b2, G, b3, H, b4, b5, b6 int32
	var I, aI, b7, J, aJ, K, b8, L, b9, N, ca, cb, cc, h, aK, cd int32
	var q, ce, cf, cg, r, O, aL, P, ch, Q, ci, cj, aM, ck, e, aN int32
	var aO, i, aP, aQ, cl, R, cm, cn, aR, co, aS, aT, aU, cp, j, cq int32
	var cr, aV, cs, aW, aX, ct, aY, aZ, S, k, cu, cv, cw, a0, cx, a1 int32
	var a2, a3, T, cy, cz, cA, a4, cB, a5, a6, a7, a8, U, V, cC, cD int32
	var cE, a9, cF, ba, bb, bc, bd, be, s, W, bf, bg, cG, X, cH, cI int32
	var bh, t, Y, bi, bj, cJ, Z, aa, bk, ab, cK, cL, cM, bl, cN, bm int32
	var bn, bo, f, bp, ac, cO, cP, cQ, bq, cR, br, bs, bt, cS, cT, cU int32
	var cV, ad, bu, ae, cW, af, cX, cY, bv, cZ, bw, bx, by, c0, bz, ag int32
	var bA, u, bB, v, c1, ah, c2, ai, c3, c4, c5, aj, bC, c6, ak, bD int32
	var al, bE, am, c7, an, c8, c9, bF, da, bG, bH, bI, db, dc int32
	var dd int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bM, bR, b4, ca, ci, cm, cq, cv, cz, cD, cL, cP, cX, c3, c8
	ao = 0
	bJ = m.G0
	b = bJ - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao < l2 {
		goto f
	}
	if w != 0 {
		B = w
		goto c
	}
	D = 2
g:
	bR = Fn11745(m, l0, D, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = D
	av = at
	aw = bT
h:
	bU = 2600
	*(*uint16)(unsafe.Add(a, uint32(av+aw)+16)) = uint16(bU)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = au
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ax != 0 {
		goto i
	}
	u = E
j:
	if 0 < l2 {
		goto k
	}
	if u != 0 {
		al = u
		goto d
	}
	an = 2
l:
	c8 = Fn11745(m, l0, an, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = an
	bH = bF
	bI = da
m:
	db = 2601
	*(*uint16)(unsafe.Add(a, uint32(bH+bI)+16)) = uint16(db)
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = bG
	m.G0 = b + 48
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = as + 2
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bQ) {
		au = C
		av = B
		aw = as
		goto h
	}
	D = C
	goto g
f:
	l = w
	ap = l2
n:
	if l == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = bK + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bL) {
		z = x
		aq = l
		goto p
	}
	y = x
q:
	bM = Fn11745(m, l0, y, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	aq = bO
p:
	bP = 32
	*(*uint8)(unsafe.Add(a, uint32(z+aq+15))) = uint8(bP)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	ar = ap - 1
	if ar != 0 {
		l = A
		ap = ar
		goto n
	}
	B = A
	goto c
o:
	y = 1
	goto q
a:
	return
i:
	ay = l2 + 3
	az = 0
	if az < ay {
		goto r
	}
	aA = az
s:
	aB = b + 47
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = E
	n = 0
	c = bV
	aC = ao
	aD = ax
t:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bW&4 != 0 {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bZ == 12 {
		goto v
	}
	aE = c
w:
	o = bY
	F = aE
	d = bX
	aF = n
	aG = c + 24
x:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if b1 != 0 {
		goto y
	}
	ag = g
z:
	bA = aD - 1
	if bA != 0 {
		g = ag
		n = aF
		c = aG
		aC = d
		aD = bA
		goto t
	}
	u = ag
	goto j
r:
	aA = ay
	goto s
u:
	o = n
	F = c
	d = aC
	aF = n + 1
	aG = c + 16
	goto x
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = b0
	goto w
y:
	if base.B2i32(l2 < -3) == 0 {
		goto A
	}
	if g != 0 {
		K = g
		goto e
	}
	N = 1
B:
	ca = Fn11745(m, l0, N, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = N
	aK = cc
C:
	cd = 91
	*(*uint8)(unsafe.Add(a, uint32(h+aK+15))) = uint8(cd)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	if d != 0 {
		goto D
	}
	if o < 0 {
		goto E
	}
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(cI)
	bh = aB
	t = o
F:
	Y = bh - 1
	bi = 10
	bj = base.I32_div_u_s(t, bi)
	cJ = t - bj*bi | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cJ)
	if 9 < uint32(t) {
		bh = Y
		t = bj
		goto F
	}
	Z = Y
G:
	aa = aB - Z
	bk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ab = aa + bk
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cK) <= uint32(ab) {
		goto H
	}
	bm = bk
	bn = q
I:
	if aa != 0 {
		goto J
	}
K:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ab
	f = bo
b:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = bp + 5
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cO) <= uint32(ac) {
		goto L
	}
	br = bp
	bs = f
M:
	bt = br + bs
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*uint8)(unsafe.Add(a, uint32(bt)+20)) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = ac
	Fn11856(m, l0, F, l2+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bu + 1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(cW) {
		bw = ae
		bx = ad
		by = bu
		goto O
	}
	af = ae
P:
	cX = Fn11745(m, l0, af, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = af
	bx = bv
	by = cZ
O:
	c0 = 10
	*(*uint8)(unsafe.Add(a, uint32(bx+by)+16)) = uint8(c0)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bw
	ag = bz
	goto z
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(b9) {
		h = L
		aK = K
		goto C
	}
	N = L
	goto B
A:
	p = g
	aH = aA + 1
Q:
	if p == 0 {
		goto R
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	G = b2 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(b3) {
		I = G
		aI = p
		goto S
	}
	H = G
T:
	b4 = Fn11745(m, l0, H, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = H
	aI = b6
S:
	b7 = 32
	*(*uint8)(unsafe.Add(a, uint32(I+aI+15))) = uint8(b7)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	aJ = aH - 1
	if aJ != 0 {
		p = J
		aH = aJ
		goto Q
	}
	K = J
	goto e
R:
	H = 1
	goto T
D:
	if l3 != 0 {
		goto U
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = U + h
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cC) <= uint32(V) {
		goto V
	}
	ba = h
	bb = q
W:
	if U != 0 {
		goto X
	}
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = V
	f = bd
	goto b
U:
	ce = Fn9858(m, d, b+12, b+16, b+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto Z
	}
	Q = r
aa:
	ci = Fn11745(m, l0, Q, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	e = Q
	aN = aM
	aO = ck
ab:
	if r != 0 {
		goto ac
	}
ad:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aP == 0 {
		f = i
		goto b
	}
	if ce != 0 {
		f = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cl == 42 {
		goto ae
	}
	j = e + 1
	if uint32(aQ) <= uint32(j) {
		goto af
	}
	aW = e
	aX = i
ag:
	ct = 58
	*(*uint8)(unsafe.Add(a, uint32(aW+aX)+16)) = uint8(ct)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn28022(m, aZ)
	a = m.M
	k = S + j
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cu) <= uint32(k) {
		goto ah
	}
	a1 = j
	a2 = aY
ai:
	if S != 0 {
		goto aj
	}
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = k
	T = k + 8
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cy) <= uint32(T) {
		goto al
	}
	a5 = a3
	a6 = k
am:
	*(*int64)(unsafe.Add(a, uint32(a6+a5)+16)) = 7310575256332300346
	a7 = T
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a7
	f = a8
	goto b
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aL + r
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(ch) {
		e = P
		aN = O
		aO = aL
		goto ab
	}
	Q = P
	goto aa
ac:
	base.MemoryCopy(m, aN+aO+16, cg, r)
	goto ad
ae:
	R = e + 10
	if uint32(aQ) <= uint32(R) {
		goto ao
	}
	aS = e
	aT = i
ap:
	aU = aS + aT
	cp = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(aU)+24)) = uint16(cp)
	dd = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = dd
	a7 = R
	goto an
ao:
	cm = Fn11745(m, l0, R, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = co
	aT = aR
	goto ap
af:
	cq = Fn11745(m, l0, j, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = cs
	aX = aV
	goto ag
ah:
	cv = Fn11745(m, l0, k, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = cx
	a2 = a0
	goto ai
aj:
	base.MemoryCopy(m, a1+a2+16, aZ, S)
	goto ak
al:
	cz = Fn11745(m, l0, T, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = a4
	a6 = cB
	goto am
V:
	cD = Fn11745(m, l0, V, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = cF
	bb = a9
	goto W
X:
	bc = 16
	base.MemoryCopy(m, ba+bb+bc, d+bc, U)
	goto Y
E:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(be)
	s = be - o
	W = b + 46
aq:
	bf = 10
	bg = base.I32_div_u_s(s, bf)
	cG = s - bg*bf | 48
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cG)
	X = W - 1
	if 9 < uint32(s) {
		s = bg
		W = X
		goto aq
	}
	cH = 45
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cH)
	Z = X
	goto G
H:
	cL = Fn11745(m, l0, ab, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = cN
	bn = bl
	goto I
J:
	base.MemoryCopy(m, bm+bn+16, Z, aa)
	goto K
L:
	cP = Fn11745(m, l0, ac, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = cR
	bs = bq
	goto M
N:
	af = 1
	goto P
d:
	bE = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bE + 2
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(c7) {
		bG = am
		bH = al
		bI = bE
		goto m
	}
	an = am
	goto l
k:
	bB = l2
	v = u
ar:
	if v == 0 {
		goto as
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ah = c1 + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(c2) {
		aj = ah
		bC = v
		goto at
	}
	ai = ah
au:
	c3 = Fn11745(m, l0, ai, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = ai
	bC = c5
at:
	c6 = 32
	*(*uint8)(unsafe.Add(a, uint32(aj+bC+15))) = uint8(c6)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aj
	bD = bB - 1
	if bD != 0 {
		bB = bD
		v = ak
		goto ar
	}
	al = ak
	goto d
as:
	ai = 1
	goto au
}
func Fn14890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, lw, lx, ad, fq, ly, lz, lA, fr, lB, lC, fs, ft, lD, lE, fu int32
	var lF, lG, lH, lI, bD, lJ, d, o, lK, q, lL, x, lM, Q, lN, s int32
	var lO, lP, lQ, lR, fv, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7 int32
	var l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, fw, fx, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, fy, my, fz, mz int32
	var mA, mB, mC, mD, mE, mF, mG, mH, mI, f, mJ, mK, mL, fA, bE, mM int32
	var mN, mO, fB, fC, mP, mQ, mR, fD, fE, mS, ae, fF, mT, mU, mV, fG int32
	var mW, mX, mY, mZ, m0, fH, m1, m2, fI, m3, m4, m5, m6, bF, fJ, m7 int32
	var af, fK, m8, m9, na, nb, bG, nc, nd, ne, nf, B, ng, D, nh, A int32
	var ni, j, nj, r, nk, k, nl, fL, nm, e, nn, no, fM, R, bH, fN int32
	var np, nq, nr, bI, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD int32
	var nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, ag, nS int32
	var nT, bJ, bK, bL, nU, fO, nV, bM, as, fP, fQ, fR, bN, fS, fT, bO int32
	var bP, fU, fV, bQ, bR, fW, bS, bT, fX, bU, bV, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, nW, bW, f6, f7, bX, f8, bY, bZ, f9, b0, b1, ga, b2 int32
	var b3, gb, gc, b4, gd, nX, nY, b5, nZ, t, ge, gf, at, au, n0, n1 int32
	var X, Y, H, b6, gg, b7, gh, ah, ai, gi, gj, b8, gk, gl, b9, gm int32
	var gn, gp, gq, gr, av, n2, gs, ca, gt, cb, gu, cc, gv, gw, gx, gy int32
	var gz, aw, gA, n3, ax, gB, gC, cd, ce, ay, gD, gE, n4, az, gF, gG int32
	var n5, aA, gH, gI, gJ, gK, aj, gL, n6, aB, gM, cf, cg, aC, gN, gO int32
	var n7, aD, gP, gQ, n8, aE, gR, gS, gT, S, gU, n9, oa, ob, oc, od int32
	var gV, oe, of, og, ch, oh, gW, gX, gY, oi, oj, ok, ol, gZ, om, on int32
	var oo, op, ci, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, oG, Z, g0, oH, oI, oJ, oK, cj, ck, cl, oL, oM, g1 int32
	var g2, oN, oO, oP, oQ, cm, cn, oR, oS, g3, oT, oU, oV, oW, co, g4 int32
	var oX, oY, aF, oZ, o0, g5, o1, o2, g6, o3, o4, o5, o6, o7, o8, g7 int32
	var o9, pa, g8, g9, cp, aG, pb, ak, ha, hb, hc, pc, pd, cq, cr, hd int32
	var he, hf, hg, hh, aH, aI, N, O, pe, pf, hi, pg, g, h, ph, hj int32
	var aJ, hk, pi, hl, cs, pj, aK, hm, aL, ct, cu, hn, ho, pk, pl, cv int32
	var cw, cx, hp, pm, pn, cy, po, pp, hq, hr, aM, y, C, E, aa, pq int32
	var pr, ps, pt, pu, pv, hs, pw, px, py, pz, pA, ht, pB, pC, pD, pE int32
	var pF, pG, hu, hv, pH, hw, pI, pJ, pK, pL, hx, pM, pN, pO, hy, pP int32
	var pQ, pR, pS, pT, pU, hz, pV, pW, hA, pX, pY, pZ, i, l, n, hB int32
	var p0, hC, cz, p1, aN, hD, aO, cA, cB, hE, hF, p2, p3, cC, cD, cE int32
	var hG, p4, p5, cF, p6, p7, hH, hI, p8, hJ, cG, p9, b, hK, qa, P int32
	var qb, T, qc, K, qd, L, qe, p, qf, qg, qh, cH, cI, qi, hL, qj int32
	var F, qk, ql, qm, qn, qo, qp, qq, cJ, qr, qs, qt, hM, qu, qv, qw int32
	var U, qx, qy, qz, cK, cL, cM, qA, hN, qB, cN, aP, hO, hP, hQ, cO int32
	var hR, hS, cP, cQ, hT, hU, cR, cS, hV, cT, cU, hW, cV, cW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, qC, cX, h5, h6, cY, h7, cZ, c0, h8, c1 int32
	var c2, h9, c3, c4, ia, ib, aQ, ic, qD, qE, al, c5, id, qF, qG, qH int32
	var c6, qI, qJ, qK, qL, am, ie, qM, ig, c7, qN, aR, ih, aS, c8, c9 int32
	var ii, ij, qO, qP, da, db, dc, ik, qQ, qR, dd, qS, qT, il, im, de int32
	var df, in, qU, io, dg, qV, aT, ip, aU, dh, di, iq, ir, qW, qX, dj int32
	var dk, dl, is, qY, qZ, dm, q0, q1, it, iu, iv, q2, q3, q4, q5, q6 int32
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, iw, rj, I, rk int32
	var u, rl, z, rm, rn, ro, rp, ix, iy, rq, iz, dn, rr, aV, iA, aW int32
	var do, dp, iB, iC, rs, rt, dq, dr, ds, iD, ru, rv, dt, rw, rx, iE int32
	var iF, ry, rz, rA, rB, iG, rC, rD, iH, rE, iI, du, rF, aX, iJ, aY int32
	var dv, dw, iK, iL, rG, rH, dx, dy, dz, iM, rI, rJ, dA, rK, rL, iN int32
	var iO, rM, rN, iP, rO, iQ, dB, rP, aZ, iR, a0, dC, dD, iS, iT, rQ int32
	var rR, dE, dF, dG, iU, rS, rT, dH, rU, rV, iV, iW, rW, rX, iX, iY int32
	var rY, rZ, iZ, r0, i0, dI, r1, a1, i1, a2, dJ, dK, i2, i3, r2, r3 int32
	var dL, dM, dN, i4, r4, r5, dO, r6, r7, i5, i6, an, r8, dP, r9, dQ int32
	var sa, dR, sb, i7, sc, sd, i8, se, i9, dS, sf, a3, ja, a4, dT, dU int32
	var jb, jc, sg, sh, dV, dW, dX, jd, si, sj, dY, sk, sl, je, jf, sm int32
	var sn, jg, so, jh, dZ, sp, a5, ji, a6, d0, d1, jj, jk, sq, sr, d2 int32
	var d3, d4, jl, ss, st, d5, su, sv, jm, jn, jo, sw, sx, jp, sy, jq int32
	var d6, sz, a7, jr, a8, d7, d8, js, jt, sA, sB, d9, ea, eb, ju, sC int32
	var sD, ec, sE, sF, jv, jw, sG, jx, sH, sI, jy, sJ, jz, ed, sK, a9 int32
	var jA, ba, ee, ef, jB, jC, sL, sM, eg, eh, ei, jD, sN, sO, ej, sP int32
	var sQ, jE, jF, sR, sS, jG, sT, jH, ek, sU, bb, jI, bc, el, em, jJ int32
	var jK, sV, sW, en, eo, ep, jL, sX, sY, eq, sZ, s0, jM, jN, s1, s2 int32
	var jO, s3, jP, er, s4, bd, jQ, be, es, et, jR, jS, s5, s6, eu, ev int32
	var ew, jT, s7, s8, ex, s9, ta, jU, jV, tb, tc, jW, td, jX, ey, te int32
	var bf, jY, bg, ez, eA, jZ, j0, tf, tg, eB, eC, eD, j1, th, ti, eE int32
	var tj, tk, j2, j3, tl, tm, j4, tn, j5, to, j6, eF, tp, bh, j7, bi int32
	var eG, eH, j8, j9, tq, tr, eI, eJ, eK, ka, ts, tt, eL, tu, tv, kb int32
	var kc, tw, tx, ty, tz, kd, tA, ke, tB, kf, eM, tC, bj, kg, bk, eN int32
	var eO, kh, ki, tD, tE, eP, eQ, eR, kj, tF, tG, eS, tH, tI, kk, kl int32
	var tJ, tK, tL, tM, eT, tN, v, km, kn, bl, bm, tO, tP, ab, ac, J int32
	var eU, ko, eV, kp, ao, ap, kq, kr, eW, ks, kt, eX, ku, kv, kw, kx int32
	var ky, bn, tQ, kz, eY, kA, eZ, kB, e0, kC, kD, kE, kF, kG, bo, kH int32
	var tR, bp, kI, kJ, e1, e2, bq, kK, kL, tS, br, kM, kN, tT, bs, kO int32
	var kP, kQ, kR, aq, kS, tU, bt, kT, e3, e4, bu, kU, kV, tV, bv, kW int32
	var kX, tW, bw, kY, kZ, k0, V, k1, tX, tY, k2, tZ, k3, t0, k4, e5 int32
	var t1, bx, k5, by, e6, e7, k6, k7, t2, t3, e8, e9, fa, k8, t4, t5 int32
	var fb, t6, t7, k9, la, t8, t9, W, lb, ua, lc, fc, ub, bz, ld, bA int32
	var fd, fe, le, lf, uc, ud, ff, fg, fh, lg, ue, uf, fi, ug, uh, lh int32
	var li, w, ui, uj, uk, ul, um, un, lj, uo, up, uq, ur, us, lk, ut int32
	var uu, uv, uw, ux, uy, ll, uz, uA, uB, uC, lm, uD, uE, uF, uG, G int32
	var ln, uH, lo, fj, uI, bB, lp, bC, fk, fl, lq, lr, uJ, uK, fm, fn int32
	var fo, ls, uL, uM, fp, uN, uO, lt, lu, uP, lv, uQ, uR, ar, uS int32
	_, _, _, _, _, _, _, _ = mH, ps, px, pC, rg, uk, up, uu
	c = 0
	lw = m.G0
	m.G0 = lw - 32
	lx = m.G0
	if lx < c {
		goto a0
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if fq != 0 {
		goto t
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ly&1 != 0 {
		goto t
	}
	Fn15026(m)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	Fn15027(m, 8978072, 29, 8543367)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	fr = 0
	Fn15028(m, 16, 786689, fr, fr)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	ar = 0
k:
	uS = m.G0
	m.G0 = uS + 32
	return ar
a0:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if lC == ad {
		goto a1
	}
a2:
	Fn15026(m)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	Fn15027(m, 8978072, 33, 8543367)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	fu = 0
	Fn15028(m, 16, 101, fu, fu)
	a = m.M
	lF = m.ExcPending
	if lF == 0 {
		ar = 0
		goto k
	}
a:
	return 0
p:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if lG&1 != 0 {
		goto a3
	}
	uQ = m.T0[fq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	ar = uQ
	goto k
a1:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fs == 0 {
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ft == 0 {
		goto p
	}
	if ft == fs {
		goto p
	}
	goto a2
a3:
	lH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if lH == 406 {
		goto a4
	}
	if l4 != 0 {
		b = l4
		hK = c
		goto u
	}
	cG = Fn14380(m)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if cG != 0 {
		b = cG
		hK = cG
		goto u
	}
	lv = 0
a5:
	ar = lv
	goto k
a4:
	if l4 != 0 {
		d = l4
		o = c
		goto v
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bD = Fn14379(m, lI)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if bD != 0 {
		d = bD
		o = bD
		goto v
	}
	hJ = 0
a6:
	ar = hJ
	goto k
v:
	Fn14384(m, d)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	q = Fn14386(m, d)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	x = Fn14386(m, d)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	Q = Fn14386(m, d)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	s = Fn14386(m, d)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if s == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	lQ = Fn14451(m, Q, l2, lP, d)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	lS = *(*int32)(unsafe.Add(a, uint32(fv)+148))
	if lS == 0 {
		goto a7
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l6 = Fn14459(m, x, l2, l5, d)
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l9 = Fn14458(m, q, x, l2, l8, d)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if l9 == 0 {
		i = d
		l = o
		n = c
		goto c
	}
a8:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if mb != 0 {
		goto a9
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+148))
	if fx != 0 {
		goto ba
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ms = *(*int32)(unsafe.Add(a, uint32(fw)+128))
	mt = m.T0[ms].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, x, mr, Q, d)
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
bb:
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mw = Fn14454(m, q, q, x, mv)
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
bc:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	my = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = *(*int32)(unsafe.Add(a, uint32(my)+148))
	if fz != 0 {
		goto bd
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mF = Fn14454(m, q, q, fy, mE)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if mF == 0 {
		i = d
		l = o
		n = c
		goto c
	}
be:
	mH = Fn15030(m)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mJ <= 0 {
		goto bf
	}
	mK = *(*int32)(unsafe.Add(a, uint32(f)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	fA = mL & 1
bg:
	if fA != 0 {
		goto bh
	}
bi:
	fC = 1
	mP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mP == fC {
		goto bj
	}
bk:
	fD = 0
bl:
	if fD != 0 {
		goto bm
	}
	Fn15026(m)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	Fn15027(m, 8976656, 43, 8446397)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fH = 0
	Fn15028(m, 3, 112, fH, fH)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	y = d
	C = o
	E = c
	aa = 0
j:
	if aa == 0 {
		goto bn
	}
	pC = Fn15033(m)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pE <= 0 {
		goto bo
	}
	pF = *(*int32)(unsafe.Add(a, uint32(s)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	hu = pG & 1
bp:
	hv = base.B2i32(l3 != 0)
	if hu != hv {
		goto bq
	}
br:
	pS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pS <= 0 {
		goto bs
	}
	pT = *(*int32)(unsafe.Add(a, uint32(s)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	hz = pU & 1
bt:
	if hz != hv {
		goto bu
	}
	pY = Fn14872(m, l0, l1, Q, s, y)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	i = y
	l = C
	n = base.B2i32(pY != 0)
c:
	if i != 0 {
		goto bv
	}
w:
	Fn14383(m, l)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	hJ = n
	goto a6
a7:
	lT = *(*int32)(unsafe.Add(a, uint32(fv)+132))
	lU = m.T0[lT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, l2, d)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	if lU == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+128))
	lY = m.T0[lX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, x, l2, d)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if lY != 0 {
		goto a8
	}
	i = d
	l = o
	n = c
	goto c
a9:
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	md = Fn14460(m, x, Q, mc)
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
	mg = Fn14454(m, x, x, Q, mf)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if mg == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mj = Fn14457(m, q, q, x, mi)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj != 0 {
		goto bc
	}
	i = d
	l = o
	n = c
	goto c
ba:
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	mm = m.T0[fx].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, ml, d)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	if mm == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mp = Fn14458(m, x, x, Q, mo, d)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp != 0 {
		goto bb
	}
	i = d
	l = o
	n = c
	goto c
bd:
	mz = m.T0[fz].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, fy, d)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	if mz == 0 {
		i = d
		l = o
		n = c
		goto c
	}
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	mC = Fn14454(m, q, q, x, mB)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if mC != 0 {
		goto be
	}
	i = d
	l = o
	n = c
	goto c
l:
	y = d
	C = o
	E = c
	aa = aM
	goto j
m:
	if d != 0 {
		goto bw
	}
x:
	aM = aJ
	goto l
b:
	if s != g {
		goto bx
	}
by:
	hj = 0
	if h != 0 {
		aM = hj
		goto l
	}
	aJ = hj
	goto m
y:
	g = c
	h = 1
	goto b
bz:
	m2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(m2 == 0) == 0 {
		goto bA
	}
bB:
	if s == 0 {
		goto bC
	}
	af = s
bD:
	fK = 0
	m8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if m8 != 1 {
		bG = fK
		goto z
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(q)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	if na != 1 {
		bG = fK
		goto z
	}
	nb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = base.B2i32(nb == 0)
z:
	nc = Fn14415(m, af, bG)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if nc != 0 {
		y = d
		C = o
		E = c
		aa = af
		goto j
	}
	if s == af {
		aM = c
		goto l
	}
	Fn14406(m, af)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	y = d
	C = o
	E = c
	aa = 0
	goto j
bf:
	fA = 0
	goto bg
bh:
	bE = 1
	mM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mM == bE {
		goto bE
	}
bF:
	fB = 0
bG:
	if fB == 0 {
		goto bz
	}
	goto bi
bE:
	mN = *(*int32)(unsafe.Add(a, uint32(f)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	if mO == bE {
		fB = bE
		goto bG
	}
	goto bF
bj:
	mQ = *(*int32)(unsafe.Add(a, uint32(f)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if mR == 2 {
		fD = fC
		goto bl
	}
	goto bk
bm:
	if s == 0 {
		goto bH
	}
	ae = s
bI:
	fF = 0
	mT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if mT <= 0 {
		fG = fF
		goto bJ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(q)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU+0)))
	fG = int32(uint32(mV)>>(uint(fF)%32)) & 1
bJ:
	mW = Fn14415(m, ae, fG)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if mW != 0 {
		y = d
		C = o
		E = c
		aa = ae
		goto j
	}
	if s == ae {
		aM = c
		goto l
	}
	Fn14406(m, ae)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	y = d
	C = o
	E = c
	aa = 0
	goto j
bH:
	fE = Fn14407(m)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if fE == 0 {
		goto y
	}
	ae = fE
	goto bI
bK:
	Fn14384(m, d)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	B = Fn14386(m, d)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	D = Fn14386(m, d)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	A = Fn14386(m, d)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	j = Fn14386(m, d)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	r = Fn14386(m, d)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	k = Fn14386(m, d)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if k == 0 {
		aJ = c
		goto m
	}
	if s != 0 {
		e = s
		goto A
	}
	fL = Fn14407(m)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if fL != 0 {
		e = fL
		goto A
	}
	g = 0
	h = c
	goto b
bA:
	fI = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if m3 != 1 {
		bF = fI
		goto B
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(q)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	if m5 != 1 {
		bF = fI
		goto B
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bF = base.B2i32(m6 == 0)
B:
	if bF == 0 {
		goto bK
	}
	goto bB
bC:
	fJ = Fn14407(m)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if fJ == 0 {
		goto y
	}
	af = fJ
	goto bD
A:
	nn = Fn14451(m, B, q, f, d)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if nn == 0 {
		g = e
		h = c
		goto b
	}
	fM = 0
bL:
	R = fM + 1
	bH = 0
	if R < bH {
		bI = bH
		goto C
	}
	fN = int32(uint32(R) >> 5)
	np = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if np <= fN {
		bI = bH
		goto C
	}
	nq = *(*int32)(unsafe.Add(a, uint32(f)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq+fN<<2)))
	bI = int32(uint32(nr)>>(uint(R)%32)) & 1
C:
	if bI == 0 {
		fM = R
		goto bL
	}
	switch R - 1 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
	}
	nQ = Fn14411(m, A, f)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if nQ == 0 {
		g = e
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	ag = 2
bO:
	if uint32(ag) <= 21 {
		goto bP
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = bK - 1
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if nU&4 != 0 {
		goto bQ
	}
	if bK == 0 {
		goto bR
	}
	nW = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = *(*int32)(unsafe.Add(a, uint32(nW+bL<<2)))
	f6 = 0
	f7 = 16
	bX = int32(uint32(bW) >> (uint(f7) % 32))
	if bX != 0 {
		goto bS
	}
	f8 = f6
bT:
	if bX != 0 {
		goto bU
	}
	bY = bW
bV:
	bZ = int32(uint32(bY) >> 8)
	if bZ != 0 {
		goto bW
	}
	f9 = 0
bX:
	if bZ != 0 {
		goto bY
	}
	b0 = bY
bZ:
	b1 = int32(uint32(b0) >> 4)
	if b1 != 0 {
		goto b0
	}
	ga = 0
b1:
	if b1 != 0 {
		goto b2
	}
	b2 = b0
b3:
	b3 = int32(uint32(b2) >> 2)
	if b3 != 0 {
		goto b4
	}
	gb = 0
b5:
	if b3 != 0 {
		goto b6
	}
	gc = b2
b7:
	b4 = bL<<5 | base.B2i32(bW != f6) | f8 | f9 | ga | gb + base.B2i32(1 < uint32(gc))
D:
	gd = 0
	nX = Fn14747(m, k, b4, gd, gd, d)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == 0 {
		g = e
		h = c
		goto b
	}
	b5 = 0
	nZ = m.G0
	t = nZ - 16
	if f != 0 {
		goto b8
	}
	ge = b5
b9:
	if ge == 0 {
		goto ca
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if n0&4 == 0 {
		goto cb
	}
cc:
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X < Y {
		goto cd
	}
	H = Y
ce:
	if H <= 0 {
		aw = b5
		goto cf
	}
	b6 = au
	gg = b5
	b7 = at
	gh = H
cg:
	ah = *(*int32)(unsafe.Add(a, uint32(b6)))
	ai = *(*int32)(unsafe.Add(a, uint32(b7)))
	gi = ah ^ ai
	gj = 31
	b8 = (ah - ai ^ ai | gi ^ ah) >> (uint(gj) % 32)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b8
	gk = -1
	gl = b8 ^ gk
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gl
	b9 = (ai ^ (ah ^ (ai - ah) | gi)) >> (uint(gj) % 32)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b9
	gm = b9 ^ gk
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gm
	gn = 1
	gp = gm&(b8|gg&gl) | b9&gn
	gq = 4
	gr = gh - gn
	if gr != 0 {
		b6 = b6 + gq
		gg = gp
		b7 = b7 + gq
		gh = gr
		goto cg
	}
	aw = gp
cf:
	if X <= Y {
		aj = aw
		goto E
	}
	gA = X - H
	if gA&1 != 0 {
		goto ch
	}
	cd = aw
	ce = H
ci:
	if gA == 1 {
		aj = cd
		goto E
	}
	ay = au + ce<<2
	gD = X - ce
	gE = cd
cj:
	n4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if n4 != 0 {
		goto ck
	}
	az = -1
cl:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = az
	gF = -1
	gG = az ^ gF
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gG
	n5 = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if n5 != 0 {
		goto cm
	}
	aA = gF
cn:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aA
	gH = aA ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gH
	gI = 1
	gJ = gH&gI | aA&(gG&gI|gE&az)
	gK = gD - 2
	if gK != 0 {
		ay = ay + 8
		gD = gK
		gE = gJ
		goto cj
	}
	aj = gJ
E:
	if Y <= X {
		S = aj
		goto h
	}
	gL = Y - H
	if gL&1 != 0 {
		goto co
	}
	cf = aj
	cg = H
cp:
	if gL == 1 {
		S = cf
		goto h
	}
	aC = at + cg<<2
	gN = Y - cg
	gO = cf
cq:
	n7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if n7 != 0 {
		goto cr
	}
	aD = -1
cs:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aD
	gP = -1
	gQ = aD ^ gP
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gQ
	n8 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if n8 != 0 {
		goto ct
	}
	aE = gP
cu:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aE
	gR = aE ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gR
	gS = gR | aE&(gQ|gO&aD)
	gT = gN - 2
	if gT != 0 {
		aC = aC + 8
		gN = gT
		gO = gS
		goto cq
	}
	S = gS
h:
	gU = S
cv:
	if 0 <= gU {
		goto cw
	}
cx:
	oe = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(oe == 0) == 0 {
		goto F
	}
	of = Fn14415(m, k, ag)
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
F:
	ch = Fn14922(m, k, A, d)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	if ch < -1 {
		g = e
		h = c
		goto b
	}
	gW = 113
	gX = 214
	if ch != 1 {
		goto cy
	}
	gY = ag + 1
	if gY != 82 {
		ag = gY
		goto bO
	}
	N = gW
	O = gX
f:
	Fn15026(m)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	Fn15027(m, 8976656, O, 8446397)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	hi = 0
	Fn15028(m, 3, N, hi, hi)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	g = e
	h = c
	goto b
q:
	o9 = Fn14459(m, r, e, f, d)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 == 0 {
		g = e
		h = c
		goto b
	}
	if B != 0 {
		goto cz
	}
	g8 = 0
cA:
	if g8 == 0 {
		goto cB
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cp != 0 {
		goto cC
	}
	aG = 1
cD:
	pb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cp != pb {
		aH = aG
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ha < ak {
		aH = aG
		goto n
	}
	if cp != 0 {
		goto cE
	}
	hb = -1
cF:
	if ak < ha {
		goto G
	}
	if ak <= 0 {
		goto cG
	}
	hc = ak<<2 - 4
	pc = *(*int32)(unsafe.Add(a, uint32(r)))
	pd = *(*int32)(unsafe.Add(a, uint32(B)))
	cq = hc + pc
	cr = pd + hc
	hd = ak + 1
cH:
	he = *(*int32)(unsafe.Add(a, uint32(cq)))
	hf = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(hf) < uint32(he) {
		aH = aG
		goto n
	}
	if uint32(he) < uint32(hf) {
		goto G
	}
	hg = 4
	hh = hd - 1
	if 2 <= hh {
		cq = cq - hg
		cr = cr - hg
		hd = hh
		goto cH
	}
	aI = 0
r:
	if aI == 0 {
		aJ = e
		goto m
	}
	N = 111
	O = 352
	goto f
bN:
	ny = Fn14460(m, j, B, f)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny == 0 {
		g = e
		h = c
		goto b
	}
	nA = Fn14488(m, A, f, 3)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if nA == 0 {
		g = e
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	nC = Fn14397(m, D, j, A, f, d)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	if nC == 0 {
		g = e
		h = c
		goto b
	}
	nE = Fn14459(m, k, D, f, d)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if nE == 0 {
		g = e
		h = c
		goto b
	}
	nG = Fn14458(m, j, j, k, f, d)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if nG == 0 {
		g = e
		h = c
		goto b
	}
	nI = Fn14497(m, j, 1)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if nI == 0 {
		g = e
		h = c
		goto b
	}
	nK = Fn14458(m, r, B, D, f, d)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK == 0 {
		g = e
		h = c
		goto b
	}
	nM = Fn14458(m, r, r, j, f, d)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	if nM == 0 {
		g = e
		h = c
		goto b
	}
	nO = Fn14411(m, e, r)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if nO == 0 {
		g = e
		h = c
		goto b
	}
	goto q
bM:
	ns = Fn14488(m, A, f, 2)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	if ns == 0 {
		g = e
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	nu = Fn14496(m, A, 1)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu == 0 {
		g = e
		h = c
		goto b
	}
	nw = Fn14397(m, e, B, A, f, d)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if nw != 0 {
		goto q
	}
	g = e
	h = c
	goto b
H:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g7
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g7
	aJ = e
	goto m
cI:
	N = 112
	O = 203
	goto f
cJ:
	oi = Fn14488(m, A, A, R)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi == 0 {
		g = e
		h = c
		goto b
	}
	ok = Fn14397(m, k, k, A, f, d)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if ok == 0 {
		g = e
		h = c
		goto b
	}
	gZ = 0
	om = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if om != 1 {
		ci = gZ
		goto I
	}
	on = *(*int32)(unsafe.Add(a, uint32(k)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	if oo != 1 {
		ci = gZ
		goto I
	}
	op = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = base.B2i32(op == 0)
I:
	if ci != 0 {
		goto cK
	}
	oq = Fn14485(m, j, A)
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
		goto cL
	}
	oy = Fn14397(m, r, B, j, f, d)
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
	oA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if oA == 0 {
		goto H
	}
cM:
	oB = Fn14459(m, D, r, f, d)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if oB == 0 {
		g = e
		h = c
		goto b
	}
	oD = Fn14458(m, D, D, B, f, d)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	if oD == 0 {
		g = e
		h = c
		goto b
	}
	oF = Fn14458(m, r, r, B, f, d)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if oF == 0 {
		g = e
		h = c
		goto b
	}
	Z = R
cN:
	g0 = 0
	oH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if oH != 1 {
		cj = g0
		goto J
	}
	oI = *(*int32)(unsafe.Add(a, uint32(D)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	if oJ != 1 {
		cj = g0
		goto J
	}
	oK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cj = base.B2i32(oK == 0)
J:
	if cj == 0 {
		goto cO
	}
	oX = Fn14411(m, e, r)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if oX != 0 {
		goto q
	}
	g = e
	h = c
	goto b
bP:
	nS = Fn14415(m, k, ag)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if nS != 0 {
		goto F
	}
	g = e
	h = c
	goto b
bQ:
	fO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < fO {
		goto cP
	}
	f4 = bJ
cQ:
	if bK != 0 {
		goto cR
	}
	f5 = 0
cS:
	b4 = f5
	goto D
cP:
	nV = *(*int32)(unsafe.Add(a, uint32(f)))
	bM = nV
	as = bL
	fP = bJ
	fQ = fO
	fR = bJ
cT:
	if as != 0 {
		goto cU
	}
	bN = -1
cV:
	fS = 0
	fT = 16
	bO = *(*int32)(unsafe.Add(a, uint32(bM)))
	bP = int32(uint32(bO) >> (uint(fT) % 32))
	if bP != 0 {
		goto cW
	}
	fU = fS
cX:
	fV = 0
	if bP != 0 {
		goto cY
	}
	bQ = bO
cZ:
	bR = int32(uint32(bQ) >> 8)
	if bR != 0 {
		goto c0
	}
	fW = fV
c1:
	if bR != 0 {
		goto c2
	}
	bS = bQ
c3:
	bT = int32(uint32(bS) >> 4)
	if bT != 0 {
		goto c4
	}
	fX = 0
c5:
	if bT != 0 {
		goto c6
	}
	bU = bS
c7:
	bV = int32(uint32(bU) >> 2)
	if bV != 0 {
		goto c8
	}
	fY = 0
c9:
	if bV != 0 {
		goto da
	}
	fZ = bU
db:
	if as != 0 {
		goto dc
	}
	f0 = fU | base.B2i32(bO != fV) | fW | fX | fY + base.B2i32(1 < uint32(fZ))
dd:
	f1 = (bN^-1)&32 + fP + f0
	f2 = 1
	f3 = fQ - f2
	if f3 != 0 {
		bM = bM + 4
		as = as - f2
		fP = f1
		fQ = f3
		fR = bN
		goto cT
	}
	f4 = f1
	goto cQ
cU:
	bN = fR
	goto cV
cW:
	fU = fT
	goto cX
cY:
	bQ = bP
	goto cZ
c0:
	fW = 8
	goto c1
c2:
	bS = bR
	goto c3
c4:
	fX = 4
	goto c5
c6:
	bU = bT
	goto c7
c8:
	fY = 2
	goto c9
da:
	fZ = bV
	goto db
dc:
	f0 = fS
	goto dd
cR:
	f5 = f4
	goto cS
bR:
	b4 = 0
	goto D
bS:
	f8 = f7
	goto bT
bU:
	bY = bX
	goto bV
bW:
	f9 = 8
	goto bX
bY:
	b0 = bZ
	goto bZ
b0:
	ga = 4
	goto b1
b2:
	b2 = b1
	goto b3
b4:
	gb = 2
	goto b5
b6:
	gc = b3
	goto b7
b8:
	ge = k
	goto b9
ca:
	gf = 0
	gU = base.B2i32(f == gf) - base.B2i32(k == gf)
	goto cv
de:
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gs = av - n2
	if gs != 0 {
		S = gs
		goto h
	}
	ca = 0
	if av <= ca {
		S = ca
		goto h
	}
	gt = av<<2 - 4
	cb = gt + at
	gu = av + 1
	cc = au + gt
df:
	gv = *(*int32)(unsafe.Add(a, uint32(cc)))
	gw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gv == gw {
		goto dg
	}
	if uint32(gw) < uint32(gv) {
		goto dh
	}
	gz = -1
di:
	S = gz
	goto h
cb:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if n1&4 == 0 {
		goto de
	}
	goto cc
cd:
	H = X
	goto ce
dg:
	gx = 4
	gy = gu - 1
	if 2 <= gy {
		cb = cb - gx
		gu = gy
		cc = cc - gx
		goto df
	}
	S = ca
	goto h
dh:
	gz = 1
	goto di
ch:
	n3 = *(*int32)(unsafe.Add(a, uint32(au+H<<2)))
	if n3 != 0 {
		goto dj
	}
	ax = -1
dk:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ax
	gB = ax ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gB
	gC = 1
	cd = gB&gC | ax&aw
	ce = H + gC
	goto ci
dj:
	ax = 0
	goto dk
ck:
	az = 0
	goto cl
cm:
	aA = 0
	goto cn
co:
	n6 = *(*int32)(unsafe.Add(a, uint32(at+H<<2)))
	if n6 != 0 {
		goto dl
	}
	aB = -1
dm:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aB
	gM = aB ^ -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gM
	cf = gM | aB&aj
	cg = H + 1
	goto cp
dl:
	aB = 0
	goto dm
cr:
	aD = 0
	goto cs
ct:
	aE = 0
	goto cu
cw:
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n9 != 0 {
		goto dn
	}
	oc = Fn14450(m, k, k, f)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	gV = oc
do:
	if gV == 0 {
		g = e
		h = c
		goto b
	}
	goto cx
dn:
	oa = Fn14447(m, k, k, f)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	gV = oa
	goto do
cy:
	switch ch + 1 {
	case 0:
		goto cJ
	case 1:
		goto cI
	default:
		N = gW
		O = gX
		goto f
	}
cK:
	N = 112
	O = 229
	goto f
cL:
	ot = Fn14451(m, j, B, f, d)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot == 0 {
		g = e
		h = c
		goto b
	}
	ov = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ov == 0 {
		goto H
	}
	ow = Fn14415(m, r, 1)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow != 0 {
		goto cM
	}
	g = e
	h = c
	goto b
dp:
	g = e
	h = c
	goto b
K:
	oZ = Fn14411(m, j, k)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if oZ == 0 {
		g = e
		h = c
		goto b
	}
	if 0 < Z+(aF^-1) {
		goto dq
	}
dr:
	o3 = Fn14458(m, k, j, j, f, d)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if o3 == 0 {
		g = e
		h = c
		goto b
	}
	o5 = Fn14458(m, r, r, j, f, d)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	if o5 == 0 {
		g = e
		h = c
		goto b
	}
	o7 = Fn14458(m, D, D, k, f, d)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if o7 != 0 {
		Z = aF
		goto cN
	}
	goto dp
cO:
	ck = 111
	cl = 321
	if uint32(Z) < 2 {
		N = ck
		O = cl
		goto f
	}
	oL = Fn14459(m, j, D, f, d)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if oL == 0 {
		g = e
		h = c
		goto b
	}
	g1 = 1
	g2 = 0
	oN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if oN != g1 {
		cm = g2
		goto L
	}
	oO = *(*int32)(unsafe.Add(a, uint32(j)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	if oP != 1 {
		cm = g2
		goto L
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cm = base.B2i32(oQ == 0)
L:
	if cm != 0 {
		aF = g1
		goto K
	}
	if Z == 2 {
		N = ck
		O = cl
		goto f
	}
	cn = 2
ds:
	oR = Fn14458(m, j, j, j, f, d)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	if oR == 0 {
		g = e
		h = c
		goto b
	}
	g3 = 0
	oT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if oT != 1 {
		co = g3
		goto M
	}
	oU = *(*int32)(unsafe.Add(a, uint32(j)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	if oV != 1 {
		co = g3
		goto M
	}
	oW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = base.B2i32(oW == 0)
M:
	if co != 0 {
		aF = cn
		goto K
	}
	g4 = cn + 1
	if Z != g4 {
		cn = g4
		goto ds
	}
	N = ck
	O = cl
	goto f
dq:
	g5 = Z - aF
dt:
	o1 = Fn14459(m, j, j, f, d)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if o1 == 0 {
		g = e
		h = c
		goto b
	}
	g6 = g5 - 1
	if 2 <= g6 {
		g5 = g6
		goto dt
	}
	goto dr
cz:
	g8 = r
	goto cA
cB:
	if r != 0 {
		goto du
	}
	g9 = base.B2i32(B != 0)
dv:
	aI = g9
	goto r
du:
	g9 = -1
	goto dv
cC:
	aG = -1
	goto cD
n:
	aI = aH
	goto r
cE:
	hb = 1
	goto cF
G:
	aH = hb
	goto n
cG:
	aI = 0
	goto r
bx:
	Fn14404(m, g)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto by
bw:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if hk != 0 {
		goto dw
	}
	pi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hl = pi - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hl
	cs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	pj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(pj+hl<<2)))
	if uint32(cs) <= uint32(aK) {
		goto N
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = cs - aK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hm - aL
	ct = 1
	cu = (hm - ct) & 15
	if aL&ct == 0 {
		cv = aL
		cw = cu
		goto O
	}
	hn = 1
	ho = aL - hn
	if cu != 0 {
		cv = ho
		cw = cu - hn
		goto O
	}
	pk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pl
	cv = ho
	cw = 15
O:
	if cs == aK+ct {
		goto N
	}
	cx = cw
	hp = cv
dx:
	if cx == 0 {
		goto dy
	}
	cy = cx - 1
dz:
	if cy != 0 {
		goto dA
	}
	po = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pp
	hq = 15
dB:
	hr = hp - 2
	if hr != 0 {
		cx = hq
		hp = hr
		goto dx
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK
	goto x
dw:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hk - 1
	goto x
dy:
	pm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = pn
	cy = 15
	goto dz
dA:
	hq = cy - 1
	goto dB
bn:
	pq = Fn15019(m)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	if pq == 25165935 {
		goto dC
	}
	px = Fn15033(m)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	Fn15027(m, 8978052, 117, 8543274)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	ht = 0
	Fn15028(m, 16, 524291, ht, ht)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
dC:
	ps = Fn15031(m)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	Fn15027(m, 8978052, 112, 8543274)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	hs = 0
	Fn15028(m, 16, 110, hs, hs)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
bo:
	hu = 0
	goto bp
bq:
	pH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if pH == 0 {
		goto dD
	}
	pQ = Fn14448(m, s, hw, s)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if pQ == 0 {
		i = y
		l = C
		n = E
		goto c
	}
	goto br
dD:
	pI = Fn14922(m, Q, hw, y)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	switch pI + 2 {
	case 0:
		i = y
		l = C
		n = E
		goto c
	default:
	case 3:
		goto dE
	}
	Fn15026(m)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	Fn15027(m, 8978052, 137, 8543274)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	hy = 0
	Fn15028(m, 16, 110, hy, hy)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
dE:
	Fn15026(m)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	Fn15027(m, 8978052, 132, 8543274)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	hx = 0
	Fn15028(m, 16, 109, hx, hx)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
bs:
	hz = 0
	goto bt
bu:
	Fn15026(m)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	Fn15027(m, 8978052, 144, 8543274)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	hA = 0
	Fn15028(m, 16, 786691, hA, hA)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	i = y
	l = C
	n = E
	goto c
bv:
	hB = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if hB != 0 {
		goto dF
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hC = p0 - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = hC
	cz = *(*int32)(unsafe.Add(a, uint32(i)+32))
	p1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(p1+hC<<2)))
	if uint32(cz) <= uint32(aN) {
		goto P
	}
	hD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = cz - aN
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hD - aO
	cA = 1
	cB = (hD - cA) & 15
	if aO&cA == 0 {
		cC = aO
		cD = cB
		goto Q
	}
	hE = 1
	hF = aO - hE
	if cB != 0 {
		cC = hF
		cD = cB - hE
		goto Q
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p3
	cC = hF
	cD = 15
Q:
	if cz == aN+cA {
		goto P
	}
	cE = cD
	hG = cC
dG:
	if cE == 0 {
		goto dH
	}
	cF = cE - 1
dI:
	if cF != 0 {
		goto dJ
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p7
	hH = 15
dK:
	hI = hG - 2
	if hI != 0 {
		cE = hH
		hG = hI
		goto dG
	}
P:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aN
	goto w
dF:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = hB - 1
	goto w
dH:
	p4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p5
	cF = 15
	goto dI
dJ:
	hH = cF - 1
	goto dK
u:
	Fn14384(m, b)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	P = Fn14386(m, b)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	T = Fn14386(m, b)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	K = Fn14386(m, b)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	L = Fn14386(m, b)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	if L == 0 {
		G = c
		goto e
	}
	p = l0 + 44
	qf = Fn14752(m, T, l2, p)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if qf == 0 {
		G = c
		goto e
	}
	qh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if qh == 0 {
		goto dL
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+132))
	q4 = m.T0[q3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, P, T, b)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if q4 == 0 {
		G = c
		goto e
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+136))
	q9 = m.T0[q8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, P, q6, P, b)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	if q9 == 0 {
		G = c
		goto e
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	rc = Fn14751(m, P, rb, P)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	if rc == 0 {
		G = c
		goto e
	}
	re = Fn14751(m, P, T, P)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	if re == 0 {
		G = c
		goto e
	}
	rg = Fn15030(m)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	ri = *(*int32)(unsafe.Add(a, uint32(p)))
	if ri == 0 {
		goto dM
	}
	Fn14384(m, b)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	I = Fn14386(m, b)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	u = Fn14386(m, b)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	z = Fn14386(m, b)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	if z == 0 {
		W = c
		goto g
	}
	rn = Fn14752(m, I, P, p)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if rn == 0 {
		W = c
		goto g
	}
	rp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if rp == 0 {
		goto dN
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ry&1 != 0 {
		goto dO
	}
	an = Fn14386(m, b)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	dP = Fn14386(m, b)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	dQ = Fn14386(m, b)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if dQ == 0 {
		W = c
		goto g
	}
	dR = c
dP:
	sb = *(*int32)(unsafe.Add(a, uint32(p)))
	i7 = 0
	sc = Fn14747(m, an, sb, i7, i7, b)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	if sc == 0 {
		goto dQ
	}
	sm = Fn14752(m, an, an, p)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	if sm == 0 {
		goto dR
	}
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = jo
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = jo
	sw = Fn14411(m, z, an)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	if sw == 0 {
		goto dS
	}
	sG = *(*int32)(unsafe.Add(a, uint32(p)))
	if sG < 2 {
		goto R
	}
	jx = 1
dT:
	sH = Fn14754(m, u, u, p, b)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	if sH == 0 {
		goto dU
	}
	sR = Fn14754(m, dP, z, p, b)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if sR == 0 {
		goto dV
	}
	s1 = Fn14753(m, dQ, dP, I, p, b)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	if s1 == 0 {
		goto dW
	}
	tb = Fn14751(m, u, u, dQ)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	if tb == 0 {
		goto dX
	}
	tl = Fn14751(m, z, dP, an)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	if tl != 0 {
		goto dY
	}
	if b != 0 {
		goto dZ
	}
S:
	w = 0
d:
	if w == 0 {
		goto d0
	}
	uu = Fn15033(m)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	uw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uw <= 0 {
		goto d1
	}
	ux = *(*int32)(unsafe.Add(a, uint32(L)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	ll = uy & 1
d2:
	uz = *(*int32)(unsafe.Add(a, uint32(l0)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+128))
	uB = m.T0[uA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, K, T, L, b)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	if uB == 0 {
		G = c
		goto e
	}
	lm = 0
	if base.B2i32(l3 == lm)^base.B2i32(ll != lm) != 0 {
		goto T
	}
	uD = Fn14751(m, K, K, T)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if uD == 0 {
		G = c
		goto e
	}
T:
	uF = Fn14872(m, l0, l1, T, K, b)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	G = base.B2i32(uF != 0)
e:
	if b != 0 {
		goto d3
	}
U:
	Fn14383(m, hK)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	lv = G
	goto a5
dL:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cI = 0
	qi = *(*int32)(unsafe.Add(a, uint32(p)))
	if qi == cI {
		goto d4
	}
	Fn14384(m, b)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	F = Fn14386(m, b)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if F == 0 {
		df = cI
		goto V
	}
	ql = *(*int32)(unsafe.Add(a, uint32(p)))
	qm = Fn14426(m, F, ql-1)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	if qm == 0 {
		df = cI
		goto V
	}
	qo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if qo == 0 {
		goto d5
	}
	cJ = 1
	qr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if qr == cJ {
		goto d6
	}
d7:
	hM = 0
d8:
	if hM != 0 {
		goto d9
	}
	Fn14384(m, b)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	U = Fn14386(m, b)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	if U == 0 {
		am = c
		goto o
	}
	qy = Fn14752(m, U, cH, p)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if qy == 0 {
		am = c
		goto o
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cM = cL - 1
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if qA&4 != 0 {
		goto ea
	}
	if cL == 0 {
		goto eb
	}
	qC = *(*int32)(unsafe.Add(a, uint32(F)))
	cX = *(*int32)(unsafe.Add(a, uint32(qC+cM<<2)))
	h5 = 0
	h6 = 16
	cY = int32(uint32(cX) >> (uint(h6) % 32))
	if cY != 0 {
		goto ec
	}
	h7 = h5
ed:
	if cY != 0 {
		goto ee
	}
	cZ = cX
ef:
	c0 = int32(uint32(cZ) >> 8)
	if c0 != 0 {
		goto eg
	}
	h8 = 0
eh:
	if c0 != 0 {
		goto ei
	}
	c1 = cZ
ej:
	c2 = int32(uint32(c1) >> 4)
	if c2 != 0 {
		goto ek
	}
	h9 = 0
el:
	if c2 != 0 {
		goto em
	}
	c3 = c1
en:
	c4 = int32(uint32(c3) >> 2)
	if c4 != 0 {
		goto eo
	}
	ia = 0
ep:
	if c4 != 0 {
		goto eq
	}
	ib = c3
er:
	aQ = cM<<5 | base.B2i32(cX != h5) | h7 | h8 | h9 | ia + base.B2i32(1 < uint32(ib))
W:
	if 2 <= aQ {
		goto es
	}
et:
	qK = Fn14411(m, K, U)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	am = base.B2i32(qK != 0)
o:
	if b != 0 {
		goto eu
	}
X:
	de = am
Y:
	df = de
V:
	if b != 0 {
		goto ev
	}
Z:
	iv = df
ew:
	if iv != 0 {
		goto T
	}
	G = c
	goto e
d4:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = hL
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = hL
	iv = 1
	goto ew
d5:
	qp = Fn14415(m, K, 1)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	de = qp
	goto Y
d6:
	qs = *(*int32)(unsafe.Add(a, uint32(F)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	if qt == cJ {
		hM = cJ
		goto d8
	}
	goto d7
d9:
	qu = Fn14411(m, K, cH)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	de = base.B2i32(qu != 0)
	goto Y
ea:
	hN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < hN {
		goto ex
	}
	h3 = cK
ey:
	if cL != 0 {
		goto ez
	}
	h4 = 0
eA:
	aQ = h4
	goto W
ex:
	qB = *(*int32)(unsafe.Add(a, uint32(F)))
	cN = qB
	aP = cM
	hO = cK
	hP = hN
	hQ = cK
eB:
	if aP != 0 {
		goto eC
	}
	cO = -1
eD:
	hR = 0
	hS = 16
	cP = *(*int32)(unsafe.Add(a, uint32(cN)))
	cQ = int32(uint32(cP) >> (uint(hS) % 32))
	if cQ != 0 {
		goto eE
	}
	hT = hR
eF:
	hU = 0
	if cQ != 0 {
		goto eG
	}
	cR = cP
eH:
	cS = int32(uint32(cR) >> 8)
	if cS != 0 {
		goto eI
	}
	hV = hU
eJ:
	if cS != 0 {
		goto eK
	}
	cT = cR
eL:
	cU = int32(uint32(cT) >> 4)
	if cU != 0 {
		goto eM
	}
	hW = 0
eN:
	if cU != 0 {
		goto eO
	}
	cV = cT
eP:
	cW = int32(uint32(cV) >> 2)
	if cW != 0 {
		goto eQ
	}
	hX = 0
eR:
	if cW != 0 {
		goto eS
	}
	hY = cV
eT:
	if aP != 0 {
		goto eU
	}
	hZ = hT | base.B2i32(cP != hU) | hV | hW | hX + base.B2i32(1 < uint32(hY))
eV:
	h0 = (cO^-1)&32 + hO + hZ
	h1 = 1
	h2 = hP - h1
	if h2 != 0 {
		cN = cN + 4
		aP = aP - h1
		hO = h0
		hP = h2
		hQ = cO
		goto eB
	}
	h3 = h0
	goto ey
eC:
	cO = hQ
	goto eD
eE:
	hT = hS
	goto eF
eG:
	cR = cQ
	goto eH
eI:
	hV = 8
	goto eJ
eK:
	cT = cS
	goto eL
eM:
	hW = 4
	goto eN
eO:
	cV = cU
	goto eP
eQ:
	hX = 2
	goto eR
eS:
	hY = cW
	goto eT
eU:
	hZ = hR
	goto eV
ez:
	h4 = h3
	goto eA
eb:
	aQ = 0
	goto W
ec:
	h7 = h6
	goto ed
ee:
	cZ = cY
	goto ef
eg:
	h8 = 8
	goto eh
ei:
	c1 = c0
	goto ej
ek:
	h9 = 4
	goto el
em:
	c3 = c2
	goto en
eo:
	ia = 2
	goto ep
eq:
	ib = c4
	goto er
es:
	ic = aQ - 1
eW:
	qD = Fn14754(m, U, U, p, b)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	if qD == 0 {
		am = c
		goto o
	}
	al = ic - 1
	c5 = 0
	if al < c5 {
		c6 = c5
		goto aa
	}
	id = int32(uint32(al) >> 5)
	qF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if qF <= id {
		c6 = c5
		goto aa
	}
	qG = *(*int32)(unsafe.Add(a, uint32(F)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG+id<<2)))
	c6 = int32(uint32(qH)>>(uint(al)%32)) & 1
aa:
	if c6 != 0 {
		goto eX
	}
eY:
	if 0 < al {
		ic = al
		goto eW
	}
	goto et
eX:
	qI = Fn14753(m, U, U, cH, p, b)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	if qI == 0 {
		am = c
		goto o
	}
	goto eY
eu:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ie != 0 {
		goto eZ
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ig = qM - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(qN+ig<<2)))
	if uint32(c7) <= uint32(aR) {
		goto ab
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = c7 - aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ih - aS
	c8 = 1
	c9 = (ih - c8) & 15
	if aS&c8 == 0 {
		da = aS
		db = c9
		goto ac
	}
	ii = 1
	ij = aS - ii
	if c9 != 0 {
		da = ij
		db = c9 - ii
		goto ac
	}
	qO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qP
	da = ij
	db = 15
ac:
	if c7 == aR+c8 {
		goto ab
	}
	dc = db
	ik = da
e0:
	if dc == 0 {
		goto e1
	}
	dd = dc - 1
e2:
	if dd != 0 {
		goto e3
	}
	qS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qT
	il = 15
e4:
	im = ik - 2
	if im != 0 {
		dc = il
		ik = im
		goto e0
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	goto X
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ie - 1
	goto X
e1:
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qR
	dd = 15
	goto e2
e3:
	il = dd - 1
	goto e4
ev:
	in = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if in != 0 {
		goto e5
	}
	qU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	io = qU - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = io
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(qV+io<<2)))
	if uint32(dg) <= uint32(aT) {
		goto ad
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = dg - aT
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ip - aU
	dh = 1
	di = (ip - dh) & 15
	if aU&dh == 0 {
		dj = aU
		dk = di
		goto ae
	}
	iq = 1
	ir = aU - iq
	if di != 0 {
		dj = ir
		dk = di - iq
		goto ae
	}
	qW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qX
	dj = ir
	dk = 15
ae:
	if dg == aT+dh {
		goto ad
	}
	dl = dk
	is = dj
e6:
	if dl == 0 {
		goto e7
	}
	dm = dl - 1
e8:
	if dm != 0 {
		goto e9
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q1
	it = 15
fa:
	iu = is - 2
	if iu != 0 {
		dl = it
		is = iu
		goto e6
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	goto Z
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = in - 1
	goto Z
e7:
	qY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qZ
	dm = 15
	goto e8
e9:
	it = dm - 1
	goto fa
dM:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = iw
	w = 1
	goto d
g:
	if b != 0 {
		goto fb
	}
af:
	w = W
	goto d
dN:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ix
	if b != 0 {
		goto fc
	}
ag:
	w = 1
	goto d
fc:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if iy != 0 {
		goto fd
	}
	rq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iz = rq - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iz
	dn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(rr+iz<<2)))
	if uint32(dn) <= uint32(aV) {
		goto ah
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = dn - aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iA - aW
	do = 1
	dp = (iA - do) & 15
	if aW&do == 0 {
		dq = aW
		dr = dp
		goto ai
	}
	iB = 1
	iC = aW - iB
	if dp != 0 {
		dq = iC
		dr = dp - iB
		goto ai
	}
	rs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rt
	dq = iC
	dr = 15
ai:
	if dn == aV+do {
		goto ah
	}
	ds = dr
	iD = dq
fe:
	if ds == 0 {
		goto ff
	}
	dt = ds - 1
fg:
	if dt != 0 {
		goto fh
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rx
	iE = 15
fi:
	iF = iD - 2
	if iF != 0 {
		ds = iE
		iD = iF
		goto fe
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	goto ag
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iy - 1
	goto ag
ff:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rv
	dt = 15
	goto fg
fh:
	iE = dt - 1
	goto fi
s:
	tJ = Fn14754(m, z, u, p, b)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	if tJ == 0 {
		W = c
		goto g
	}
	tL = Fn14751(m, z, u, z)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if tL == 0 {
		W = c
		goto g
	}
	eT = 0
	tN = m.G0
	v = tN - 16
	if I != 0 {
		goto fj
	}
	km = eT
fk:
	if km == 0 {
		goto fl
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if tO&4 == 0 {
		goto fm
	}
fn:
	ab = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ab < ac {
		goto fo
	}
	J = ac
fp:
	if J <= 0 {
		bo = eT
		goto fq
	}
	eU = bm
	ko = eT
	eV = bl
	kp = J
fr:
	ao = *(*int32)(unsafe.Add(a, uint32(eU)))
	ap = *(*int32)(unsafe.Add(a, uint32(eV)))
	kq = ao ^ ap
	kr = 31
	eW = (ao - ap ^ ap | kq ^ ao) >> (uint(kr) % 32)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eW
	ks = -1
	kt = eW ^ ks
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kt
	eX = (ap ^ (ao ^ (ap - ao) | kq)) >> (uint(kr) % 32)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eX
	ku = eX ^ ks
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ku
	kv = 1
	kw = ku&(eW|ko&kt) | eX&kv
	kx = 4
	ky = kp - kv
	if ky != 0 {
		eU = eU + kx
		ko = kw
		eV = eV + kx
		kp = ky
		goto fr
	}
	bo = kw
fq:
	if ab <= ac {
		aq = bo
		goto aj
	}
	kH = ab - J
	if kH&1 != 0 {
		goto fs
	}
	e1 = bo
	e2 = J
ft:
	if kH == 1 {
		aq = e1
		goto aj
	}
	bq = bm + e2<<2
	kK = ab - e2
	kL = e1
fu:
	tS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if tS != 0 {
		goto fv
	}
	br = -1
fw:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = br
	kM = -1
	kN = br ^ kM
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kN
	tT = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if tT != 0 {
		goto fx
	}
	bs = kM
fy:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bs
	kO = bs ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kO
	kP = 1
	kQ = kO&kP | bs&(kN&kP|kL&br)
	kR = kK - 2
	if kR != 0 {
		bq = bq + 8
		kK = kR
		kL = kQ
		goto fu
	}
	aq = kQ
aj:
	if ac <= ab {
		V = aq
		goto i
	}
	kS = ac - J
	if kS&1 != 0 {
		goto fz
	}
	e3 = aq
	e4 = J
fA:
	if kS == 1 {
		V = e3
		goto i
	}
	bu = bl + e4<<2
	kU = ac - e4
	kV = e3
fB:
	tV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if tV != 0 {
		goto fC
	}
	bv = -1
fD:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bv
	kW = -1
	kX = bv ^ kW
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kX
	tW = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if tW != 0 {
		goto fE
	}
	bw = kW
fF:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bw
	kY = bw ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kY
	kZ = kY | bw&(kX|kV&bv)
	k0 = kU - 2
	if k0 != 0 {
		bu = bu + 8
		kU = k0
		kV = kZ
		goto fB
	}
	V = kZ
i:
	k1 = V
fG:
	if k1 != 0 {
		goto fH
	}
	t8 = Fn14411(m, L, u)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	W = base.B2i32(t8 != 0)
	goto g
dO:
	rz = Fn14411(m, u, I)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if rz == 0 {
		W = c
		goto g
	}
	rB = *(*int32)(unsafe.Add(a, uint32(p)))
	if rB < 3 {
		goto s
	}
	iG = 0
fI:
	rC = Fn14754(m, u, u, p, b)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if rC == 0 {
		goto fJ
	}
	rM = Fn14754(m, u, u, p, b)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if rM == 0 {
		goto fK
	}
	rW = Fn14751(m, u, u, I)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	if rW != 0 {
		goto fL
	}
	if b != 0 {
		goto fM
	}
ak:
	w = 0
	goto d
fJ:
	if b != 0 {
		goto fN
	}
al:
	w = 0
	goto d
fN:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if iH != 0 {
		goto fO
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iI = rE - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iI
	du = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(rF+iI<<2)))
	if uint32(du) <= uint32(aX) {
		goto am
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = du - aX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iJ - aY
	dv = 1
	dw = (iJ - dv) & 15
	if aY&dv == 0 {
		dx = aY
		dy = dw
		goto an
	}
	iK = 1
	iL = aY - iK
	if dw != 0 {
		dx = iL
		dy = dw - iK
		goto an
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rH
	dx = iL
	dy = 15
an:
	if du == aX+dv {
		goto am
	}
	dz = dy
	iM = dx
fP:
	if dz == 0 {
		goto fQ
	}
	dA = dz - 1
fR:
	if dA != 0 {
		goto fS
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rL
	iN = 15
fT:
	iO = iM - 2
	if iO != 0 {
		dz = iN
		iM = iO
		goto fP
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	goto al
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iH - 1
	goto al
fQ:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rJ
	dA = 15
	goto fR
fS:
	iN = dA - 1
	goto fT
fK:
	if b != 0 {
		goto fU
	}
ao:
	w = 0
	goto d
fU:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if iP != 0 {
		goto fV
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iQ = rO - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iQ
	dB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(rP+iQ<<2)))
	if uint32(dB) <= uint32(aZ) {
		goto ap
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = dB - aZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iR - a0
	dC = 1
	dD = (iR - dC) & 15
	if a0&dC == 0 {
		dE = a0
		dF = dD
		goto aq
	}
	iS = 1
	iT = a0 - iS
	if dD != 0 {
		dE = iT
		dF = dD - iS
		goto aq
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rR
	dE = iT
	dF = 15
aq:
	if dB == aZ+dC {
		goto ap
	}
	dG = dF
	iU = dE
fW:
	if dG == 0 {
		goto fX
	}
	dH = dG - 1
fY:
	if dH != 0 {
		goto fZ
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rV
	iV = 15
f0:
	iW = iU - 2
	if iW != 0 {
		dG = iV
		iU = iW
		goto fW
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	goto ao
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iP - 1
	goto ao
fX:
	rS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rT
	dH = 15
	goto fY
fZ:
	iV = dH - 1
	goto f0
fL:
	iX = 1
	iY = iG + iX
	rY = *(*int32)(unsafe.Add(a, uint32(p)))
	rZ = base.I32_div_s(rY-iX, int32(2))
	if rZ <= iY {
		goto s
	}
	iG = iY
	goto fI
fM:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if iZ != 0 {
		goto f1
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i0 = r0 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(r1+i0<<2)))
	if uint32(dI) <= uint32(a1) {
		goto ar
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = dI - a1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i1 - a2
	dJ = 1
	dK = (i1 - dJ) & 15
	if a2&dJ == 0 {
		dL = a2
		dM = dK
		goto as
	}
	i2 = 1
	i3 = a2 - i2
	if dK != 0 {
		dL = i3
		dM = dK - i2
		goto as
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r3
	dL = i3
	dM = 15
as:
	if dI == a1+dJ {
		goto ar
	}
	dN = dM
	i4 = dL
f2:
	if dN == 0 {
		goto f3
	}
	dO = dN - 1
f4:
	if dO != 0 {
		goto f5
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r7
	i5 = 15
f6:
	i6 = i4 - 2
	if i6 != 0 {
		dN = i5
		i4 = i6
		goto f2
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1
	goto ak
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iZ - 1
	goto ak
f3:
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r5
	dO = 15
	goto f4
f5:
	i5 = dO - 1
	goto f6
f7:
	tx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(tx == 0) == 0 {
		goto s
	}
	Fn15026(m)
	a = m.M
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	Fn15027(m, 8982210, 1065, 8582591)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	kd = 0
	Fn15028(m, 3, 113, kd, kd)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	if b != 0 {
		goto f8
	}
at:
	w = 0
	goto d
dQ:
	if b != 0 {
		goto f9
	}
au:
	w = 0
	goto d
f9:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i8 != 0 {
		goto ga
	}
	se = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i9 = se - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i9
	dS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(sf+i9<<2)))
	if uint32(dS) <= uint32(a3) {
		goto av
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = dS - a3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ja - a4
	dT = 1
	dU = (ja - dT) & 15
	if a4&dT == 0 {
		dV = a4
		dW = dU
		goto aw
	}
	jb = 1
	jc = a4 - jb
	if dU != 0 {
		dV = jc
		dW = dU - jb
		goto aw
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sh
	dV = jc
	dW = 15
aw:
	if dS == a3+dT {
		goto av
	}
	dX = dW
	jd = dV
gb:
	if dX == 0 {
		goto gc
	}
	dY = dX - 1
gd:
	if dY != 0 {
		goto ge
	}
	sk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sl
	je = 15
gf:
	jf = jd - 2
	if jf != 0 {
		dX = je
		jd = jf
		goto gb
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	goto au
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i8 - 1
	goto au
gc:
	si = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sj
	dY = 15
	goto gd
ge:
	je = dY - 1
	goto gf
dR:
	if b != 0 {
		goto gg
	}
ax:
	w = 0
	goto d
gg:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jg != 0 {
		goto gh
	}
	so = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jh = so - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jh
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(sp+jh<<2)))
	if uint32(dZ) <= uint32(a5) {
		goto ay
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = dZ - a5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ji - a6
	d0 = 1
	d1 = (ji - d0) & 15
	if a6&d0 == 0 {
		d2 = a6
		d3 = d1
		goto az
	}
	jj = 1
	jk = a6 - jj
	if d1 != 0 {
		d2 = jk
		d3 = d1 - jj
		goto az
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sr
	d2 = jk
	d3 = 15
az:
	if dZ == a5+d0 {
		goto ay
	}
	d4 = d3
	jl = d2
gi:
	if d4 == 0 {
		goto gj
	}
	d5 = d4 - 1
gk:
	if d5 != 0 {
		goto gl
	}
	su = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(su)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sv
	jm = 15
gm:
	jn = jl - 2
	if jn != 0 {
		d4 = jm
		jl = jn
		goto gi
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	goto ax
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jg - 1
	goto ax
gj:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+4))
	st = *(*int32)(unsafe.Add(a, uint32(ss)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = st
	d5 = 15
	goto gk
gl:
	jm = d5 - 1
	goto gm
dS:
	if b != 0 {
		goto gn
	}
aA:
	w = 0
	goto d
gn:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jp != 0 {
		goto gp
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jq = sy - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jq
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(sz+jq<<2)))
	if uint32(d6) <= uint32(a7) {
		goto aB
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = d6 - a7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jr - a8
	d7 = 1
	d8 = (jr - d7) & 15
	if a8&d7 == 0 {
		d9 = a8
		ea = d8
		goto aC
	}
	js = 1
	jt = a8 - js
	if d8 != 0 {
		d9 = jt
		ea = d8 - js
		goto aC
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sB
	d9 = jt
	ea = 15
aC:
	if d6 == a7+d7 {
		goto aB
	}
	eb = ea
	ju = d9
gq:
	if eb == 0 {
		goto gr
	}
	ec = eb - 1
gs:
	if ec != 0 {
		goto gt
	}
	sE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sF
	jv = 15
gu:
	jw = ju - 2
	if jw != 0 {
		eb = jv
		ju = jw
		goto gq
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	goto aA
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jp - 1
	goto aA
gr:
	sC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sD
	ec = 15
	goto gs
gt:
	jv = ec - 1
	goto gu
R:
	tw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if tw == 0 {
		goto gv
	}
gw:
	goto f7
dU:
	if b != 0 {
		goto gx
	}
aD:
	w = 0
	goto d
gx:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jy != 0 {
		goto gy
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jz = sJ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jz
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(sK+jz<<2)))
	if uint32(ed) <= uint32(a9) {
		goto aE
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = ed - a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jA - ba
	ee = 1
	ef = (jA - ee) & 15
	if ba&ee == 0 {
		eg = ba
		eh = ef
		goto aF
	}
	jB = 1
	jC = ba - jB
	if ef != 0 {
		eg = jC
		eh = ef - jB
		goto aF
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sM
	eg = jC
	eh = 15
aF:
	if ed == a9+ee {
		goto aE
	}
	ei = eh
	jD = eg
gz:
	if ei == 0 {
		goto gA
	}
	ej = ei - 1
gB:
	if ej != 0 {
		goto gC
	}
	sP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sQ
	jE = 15
gD:
	jF = jD - 2
	if jF != 0 {
		ei = jE
		jD = jF
		goto gz
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	goto aD
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jy - 1
	goto aD
gA:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sO
	ej = 15
	goto gB
gC:
	jE = ej - 1
	goto gD
dV:
	if b != 0 {
		goto gE
	}
aG:
	w = 0
	goto d
gE:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jG != 0 {
		goto gF
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jH = sT - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jH
	ek = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(sU+jH<<2)))
	if uint32(ek) <= uint32(bb) {
		goto aH
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = ek - bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jI - bc
	el = 1
	em = (jI - el) & 15
	if bc&el == 0 {
		en = bc
		eo = em
		goto aI
	}
	jJ = 1
	jK = bc - jJ
	if em != 0 {
		en = jK
		eo = em - jJ
		goto aI
	}
	sV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sW
	en = jK
	eo = 15
aI:
	if ek == bb+el {
		goto aH
	}
	ep = eo
	jL = en
gG:
	if ep == 0 {
		goto gH
	}
	eq = ep - 1
gI:
	if eq != 0 {
		goto gJ
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s0
	jM = 15
gK:
	jN = jL - 2
	if jN != 0 {
		ep = jM
		jL = jN
		goto gG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	goto aG
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jG - 1
	goto aG
gH:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sY
	eq = 15
	goto gI
gJ:
	jM = eq - 1
	goto gK
dW:
	if b != 0 {
		goto gL
	}
aJ:
	w = 0
	goto d
gL:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jO != 0 {
		goto gM
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jP = s3 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jP
	er = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(s4+jP<<2)))
	if uint32(er) <= uint32(bd) {
		goto aK
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = er - bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jQ - be
	es = 1
	et = (jQ - es) & 15
	if be&es == 0 {
		eu = be
		ev = et
		goto aL
	}
	jR = 1
	jS = be - jR
	if et != 0 {
		eu = jS
		ev = et - jR
		goto aL
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s6
	eu = jS
	ev = 15
aL:
	if er == bd+es {
		goto aK
	}
	ew = ev
	jT = eu
gN:
	if ew == 0 {
		goto gO
	}
	ex = ew - 1
gP:
	if ex != 0 {
		goto gQ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ta
	jU = 15
gR:
	jV = jT - 2
	if jV != 0 {
		ew = jU
		jT = jV
		goto gN
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd
	goto aJ
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jO - 1
	goto aJ
gO:
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s8
	ex = 15
	goto gP
gQ:
	jU = ex - 1
	goto gR
dX:
	if b != 0 {
		goto gS
	}
aM:
	w = 0
	goto d
gS:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jW != 0 {
		goto gT
	}
	td = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jX = td - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jX
	ey = *(*int32)(unsafe.Add(a, uint32(b)+32))
	te = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(te+jX<<2)))
	if uint32(ey) <= uint32(bf) {
		goto aN
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bg = ey - bf
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jY - bg
	ez = 1
	eA = (jY - ez) & 15
	if bg&ez == 0 {
		eB = bg
		eC = eA
		goto aO
	}
	jZ = 1
	j0 = bg - jZ
	if eA != 0 {
		eB = j0
		eC = eA - jZ
		goto aO
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tg
	eB = j0
	eC = 15
aO:
	if ey == bf+ez {
		goto aN
	}
	eD = eC
	j1 = eB
gU:
	if eD == 0 {
		goto gV
	}
	eE = eD - 1
gW:
	if eE != 0 {
		goto gX
	}
	tj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tk
	j2 = 15
gY:
	j3 = j1 - 2
	if j3 != 0 {
		eD = j2
		j1 = j3
		goto gU
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	goto aM
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jW - 1
	goto aM
gV:
	th = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(th)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ti
	eE = 15
	goto gW
gX:
	j2 = eE - 1
	goto gY
dY:
	j4 = jx + 1
	tn = *(*int32)(unsafe.Add(a, uint32(p)))
	if tn <= j4 {
		goto R
	}
	jx = j4
	goto dT
dZ:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j5 != 0 {
		goto gZ
	}
	to = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j6 = to - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j6
	eF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(tp+j6<<2)))
	if uint32(eF) <= uint32(bh) {
		goto aP
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = eF - bh
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j7 - bi
	eG = 1
	eH = (j7 - eG) & 15
	if bi&eG == 0 {
		eI = bi
		eJ = eH
		goto aQ
	}
	j8 = 1
	j9 = bi - j8
	if eH != 0 {
		eI = j9
		eJ = eH - j8
		goto aQ
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tr
	eI = j9
	eJ = 15
aQ:
	if eF == bh+eG {
		goto aP
	}
	eK = eJ
	ka = eI
g0:
	if eK == 0 {
		goto g1
	}
	eL = eK - 1
g2:
	if eL != 0 {
		goto g3
	}
	tu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tv
	kb = 15
g4:
	kc = ka - 2
	if kc != 0 {
		eK = kb
		ka = kc
		goto g0
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	goto S
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j5 - 1
	goto S
g1:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tt
	eL = 15
	goto g2
g3:
	kb = eL - 1
	goto g4
gv:
	if uint32(dR) < 49 {
		dR = dR + 1
		goto dP
	}
	goto gw
f8:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ke != 0 {
		goto g5
	}
	tB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kf = tB - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kf
	eM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(tC+kf<<2)))
	if uint32(eM) <= uint32(bj) {
		goto aR
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = eM - bj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kg - bk
	eN = 1
	eO = (kg - eN) & 15
	if bk&eN == 0 {
		eP = bk
		eQ = eO
		goto aS
	}
	kh = 1
	ki = bk - kh
	if eO != 0 {
		eP = ki
		eQ = eO - kh
		goto aS
	}
	tD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tE
	eP = ki
	eQ = 15
aS:
	if eM == bj+eN {
		goto aR
	}
	eR = eQ
	kj = eP
g6:
	if eR == 0 {
		goto g7
	}
	eS = eR - 1
g8:
	if eS != 0 {
		goto g9
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tI
	kk = 15
ha:
	kl = kj - 2
	if kl != 0 {
		eR = kk
		kj = kl
		goto g6
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	goto at
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke - 1
	goto at
g7:
	tF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tG
	eS = 15
	goto g8
g9:
	kk = eS - 1
	goto ha
fj:
	km = z
	goto fk
fl:
	kn = 0
	k1 = base.B2i32(I == kn) - base.B2i32(z == kn)
	goto fG
hb:
	bn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kz = bn - tQ
	if kz != 0 {
		V = kz
		goto i
	}
	eY = 0
	if bn <= eY {
		V = eY
		goto i
	}
	kA = bn<<2 - 4
	eZ = kA + bl
	kB = bn + 1
	e0 = bm + kA
hc:
	kC = *(*int32)(unsafe.Add(a, uint32(e0)))
	kD = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if kC == kD {
		goto hd
	}
	if uint32(kD) < uint32(kC) {
		goto he
	}
	kG = -1
hf:
	V = kG
	goto i
fm:
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if tP&4 == 0 {
		goto hb
	}
	goto fn
fo:
	J = ab
	goto fp
hd:
	kE = 4
	kF = kB - 1
	if 2 <= kF {
		eZ = eZ - kE
		kB = kF
		e0 = e0 - kE
		goto hc
	}
	V = eY
	goto i
he:
	kG = 1
	goto hf
fs:
	tR = *(*int32)(unsafe.Add(a, uint32(bm+J<<2)))
	if tR != 0 {
		goto hg
	}
	bp = -1
hh:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bp
	kI = bp ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kI
	kJ = 1
	e1 = kI&kJ | bp&bo
	e2 = J + kJ
	goto ft
hg:
	bp = 0
	goto hh
fv:
	br = 0
	goto fw
fx:
	bs = 0
	goto fy
fz:
	tU = *(*int32)(unsafe.Add(a, uint32(bl+J<<2)))
	if tU != 0 {
		goto hi
	}
	bt = -1
hj:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bt
	kT = bt ^ -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = kT
	e3 = kT | bt&aq
	e4 = J + 1
	goto fA
hi:
	bt = 0
	goto hj
fC:
	bv = 0
	goto fD
fE:
	bw = 0
	goto fF
fH:
	Fn15026(m)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	Fn15027(m, 8982210, 1075, 8582591)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	k2 = 0
	Fn15028(m, 3, 116, k2, k2)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	if b != 0 {
		goto hk
	}
aT:
	w = 0
	goto d
hk:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k3 != 0 {
		goto hl
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k4 = t0 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k4
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(t1+k4<<2)))
	if uint32(e5) <= uint32(bx) {
		goto aU
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	by = e5 - bx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k5 - by
	e6 = 1
	e7 = (k5 - e6) & 15
	if by&e6 == 0 {
		e8 = by
		e9 = e7
		goto aV
	}
	k6 = 1
	k7 = by - k6
	if e7 != 0 {
		e8 = k7
		e9 = e7 - k6
		goto aV
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t3
	e8 = k7
	e9 = 15
aV:
	if e5 == bx+e6 {
		goto aU
	}
	fa = e9
	k8 = e8
hm:
	if fa == 0 {
		goto hn
	}
	fb = fa - 1
ho:
	if fb != 0 {
		goto hp
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t7
	k9 = 15
hq:
	la = k8 - 2
	if la != 0 {
		fa = k9
		k8 = la
		goto hm
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bx
	goto aT
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k3 - 1
	goto aT
hn:
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t5
	fb = 15
	goto ho
hp:
	k9 = fb - 1
	goto hq
fb:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if lb != 0 {
		goto hr
	}
	ua = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lc = ua - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lc
	fc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ub = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(ub+lc<<2)))
	if uint32(fc) <= uint32(bz) {
		goto aW
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = fc - bz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ld - bA
	fd = 1
	fe = (ld - fd) & 15
	if bA&fd == 0 {
		ff = bA
		fg = fe
		goto aX
	}
	le = 1
	lf = bA - le
	if fe != 0 {
		ff = lf
		fg = fe - le
		goto aX
	}
	uc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ud
	ff = lf
	fg = 15
aX:
	if fc == bz+fd {
		goto aW
	}
	fh = fg
	lg = ff
hs:
	if fh == 0 {
		goto ht
	}
	fi = fh - 1
hu:
	if fi != 0 {
		goto hv
	}
	ug = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uh
	lh = 15
hw:
	li = lg - 2
	if li != 0 {
		fh = lh
		lg = li
		goto hs
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz
	goto af
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lb - 1
	goto af
ht:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uf
	fi = 15
	goto hu
hv:
	lh = fi - 1
	goto hw
d0:
	ui = Fn15019(m)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if ui == 25165940 {
		goto hx
	}
	up = Fn15033(m)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	Fn15027(m, 8978091, 93, 8543320)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	lk = 0
	Fn15028(m, 16, 524291, lk, lk)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	G = c
	goto e
hx:
	uk = Fn15031(m)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	Fn15027(m, 8978091, 88, 8543320)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	lj = 0
	Fn15028(m, 16, 110, lj, lj)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	G = c
	goto e
d1:
	ll = 0
	goto d2
d3:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ln != 0 {
		goto hy
	}
	uH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lo = uH - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lo
	fj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	uI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(uI+lo<<2)))
	if uint32(fj) <= uint32(bB) {
		goto aY
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = fj - bB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lp - bC
	fk = 1
	fl = (lp - fk) & 15
	if bC&fk == 0 {
		fm = bC
		fn = fl
		goto aZ
	}
	lq = 1
	lr = bC - lq
	if fl != 0 {
		fm = lr
		fn = fl - lq
		goto aZ
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uK
	fm = lr
	fn = 15
aZ:
	if fj == bB+fk {
		goto aY
	}
	fo = fn
	ls = fm
hz:
	if fo == 0 {
		goto hA
	}
	fp = fo - 1
hB:
	if fp != 0 {
		goto hC
	}
	uN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uO
	lt = 15
hD:
	lu = ls - 2
	if lu != 0 {
		fo = lt
		ls = lu
		goto hz
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB
	goto U
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ln - 1
	goto U
hA:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uM
	fp = 15
	goto hB
hC:
	lt = fp - 1
	goto hD
}
func Fn16482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ep, t, eq, h, er, d, es, et, p, eu, K, ev, ew, ex, bO int32
	var ey, L, aG, aH, aI, ez, bP, eA, aJ, V, bQ, bR, bS, aK, bT, bU int32
	var aL, aM, bV, bW, aN, aO, bX, aP, aQ, bY, aR, aS, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, eB, aT, b7, b8, aU, b9, aV, aW, ca, aX, aY, cb int32
	var aZ, a0, cc, cd, a1, b, c, eC, eD, eE, ce, eF, eG, eH, cf, eI int32
	var eJ, eK, D, a2, eL, j, cg, ch, W, X, eM, eN, E, F, n, a3 int32
	var ci, a4, cj, N, O, ck, cl, a5, cm, cn, a6, co, cp, cq, cr, cs int32
	var Y, eO, ct, a7, cu, a8, cv, a9, cw, cx, cy, cz, cA, Z, cB, eP int32
	var aa, cC, cD, ba, bb, ab, cE, cF, eQ, ac, cG, cH, eR, ad, cI, cJ int32
	var cK, cL, P, cM, eS, ae, cN, bc, bd, af, cO, cP, eT, ag, cQ, cR int32
	var eU, ah, cS, cT, cU, A, cV, eV, eW, cW, eX, cX, eY, eZ, e0, e1 int32
	var e2, be, bf, e3, e4, e5, cY, e6, e7, e8, e9, bg, cZ, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, u, fk, fl, fm, c0, fn, ai, fo, fp int32
	var c1, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, c2, bh int32
	var fD, o, v, fE, fF, fG, c3, fH, aj, fI, fJ, bi, fK, fL, fM, fN int32
	var c4, fO, fP, bj, fQ, c5, fR, fS, bk, fT, q, fU, fV, fW, c6, fX int32
	var fY, fZ, f0, f1, c7, f2, r, f3, f4, f5, bl, f6, f7, f8, f9, ga int32
	var c8, gb, bm, gc, gd, ge, gf, bn, gg, gh, gi, gj, gk, c9, gl, gm int32
	var gn, gp, gq, bo, gr, bp, da, w, x, y, gs, gt, gu, k, db, gv int32
	var l, gw, gx, dc, gy, ak, gz, gA, gB, dd, gC, gD, gE, gF, gG, bq int32
	var de, df, dg, dh, al, di, dj, gH, gI, dk, am, dl, dm, dn, an, gJ int32
	var gK, ao, br, do, dp, ap, dq, dr, ds, dt, du, aq, dv, dw, dx, bs int32
	var Q, dy, ar, bt, dz, G, gL, gM, gN, as, gO, gP, dA, gQ, at, gR int32
	var bu, au, gS, gT, gU, gV, dB, gW, gX, i, av, gY, gZ, dC, g0, s int32
	var g1, dD, dE, aw, dF, bv, dG, dH, dI, g2, dJ, bw, dK, bx, dL, dM int32
	var by, g3, dN, bz, dO, g4, dP, dQ, g5, dR, g6, ax, bA, dS, dT, ay int32
	var dU, dV, dW, R, dX, dY, az, dZ, bB, d0, S, g7, d1, B, z, H int32
	var bC, T, d2, d3, d4, g8, d5, g9, ha, d6, d7, hb, hc, hd, d8, d9 int32
	var bD, he, hf, hg, ea, I, bE, aA, bF, eb, hh, hi, bG, ec, hj, aB int32
	var ed, hk, hl, hm, ee, hn, ho, ef, U, J, hp, hq, eg, hr, hs, e int32
	var f, g, eh, ht, ei, bH, hu, aC, ej, aD, bI, bJ, ek, el, hv, hw int32
	var bK, bL, bM, em, hx, hy, bN, hz, hA, en, eo, hB, hC int32
	var aE, hD, hE, aF, hF, hG int64
	C = 0
	ep = m.G0
	t = ep - 32
	m.G0 = t
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(t))) = aE
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	h = -1
	er = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d = Fn14379(m, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if d == 0 {
		e = C
		f = h
		g = C
		goto b
	}
	Fn14384(m, d)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	p = Fn14386(m, d)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	K = Fn14386(m, d)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if K == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aI = aH - 1
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if ez&4 != 0 {
		goto w
	}
	if aH == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	aT = *(*int32)(unsafe.Add(a, uint32(eB+aI<<2)))
	b7 = 0
	b8 = 16
	aU = int32(uint32(aT) >> (uint(b8) % 32))
	if aU != 0 {
		goto y
	}
	b9 = b7
z:
	if aU != 0 {
		goto A
	}
	aV = aT
B:
	aW = int32(uint32(aV) >> 8)
	if aW != 0 {
		goto C
	}
	ca = 0
D:
	if aW != 0 {
		goto E
	}
	aX = aV
F:
	aY = int32(uint32(aX) >> 4)
	if aY != 0 {
		goto G
	}
	cb = 0
H:
	if aY != 0 {
		goto I
	}
	aZ = aX
J:
	a0 = int32(uint32(aZ) >> 2)
	if a0 != 0 {
		goto K
	}
	cc = 0
L:
	if a0 != 0 {
		goto M
	}
	cd = aZ
N:
	a1 = aI<<5 | base.B2i32(aT != b7) | b9 | ca | cb | cc + base.B2i32(1 < uint32(cd))
i:
	b = base.I32_div_s(a1+7, int32(8))
	c = Fn15905(m, b, 8982345, 553)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if c == 0 {
		goto O
	}
	if b < l0 {
		goto P
	}
	if l0 <= 0 {
		goto Q
	}
	eJ = Fn14416(m, l1, l0, p)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a2 = 0
	eL = m.G0
	j = eL - 16
	if D != 0 {
		goto R
	}
	cg = a2
S:
	if cg == 0 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if eM&4 == 0 {
		goto U
	}
V:
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E < F {
		goto W
	}
	n = F
X:
	if n <= 0 {
		Z = a2
		goto Y
	}
	a3 = X
	ci = a2
	a4 = W
	cj = n
Z:
	N = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = *(*int32)(unsafe.Add(a, uint32(a4)))
	ck = N ^ O
	cl = 31
	a5 = (N - O ^ O | ck ^ N) >> (uint(cl) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	cm = -1
	cn = a5 ^ cm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cn
	a6 = (O ^ (N ^ (O - N) | ck)) >> (uint(cl) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a6
	co = a6 ^ cm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = co
	cp = 1
	cq = co&(a5|ci&cn) | a6&cp
	cr = 4
	cs = cj - cp
	if cs != 0 {
		a3 = a3 + cr
		ci = cq
		a4 = a4 + cr
		cj = cs
		goto Z
	}
	Z = cq
Y:
	if E <= F {
		P = Z
		goto j
	}
	cB = E - n
	if cB&1 != 0 {
		goto aa
	}
	ba = Z
	bb = n
ab:
	if cB == 1 {
		P = ba
		goto j
	}
	ab = X + bb<<2
	cE = E - bb
	cF = ba
ac:
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eQ != 0 {
		goto ad
	}
	ac = -1
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	cG = -1
	cH = ac ^ cG
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cH
	eR = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if eR != 0 {
		goto af
	}
	ad = cG
ag:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	cI = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cI
	cJ = 1
	cK = cI&cJ | ad&(cH&cJ|cF&ac)
	cL = cE - 2
	if cL != 0 {
		ab = ab + 8
		cE = cL
		cF = cK
		goto ac
	}
	P = cK
j:
	if F <= E {
		A = P
		goto d
	}
	cM = F - n
	if cM&1 != 0 {
		goto ah
	}
	bc = P
	bd = n
ai:
	if cM == 1 {
		A = bc
		goto d
	}
	af = W + bd<<2
	cO = F - bd
	cP = bc
aj:
	eT = *(*int32)(unsafe.Add(a, uint32(af)))
	if eT != 0 {
		goto ak
	}
	ag = -1
al:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	cQ = -1
	cR = ag ^ cQ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cR
	eU = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if eU != 0 {
		goto am
	}
	ah = cQ
an:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ah
	cS = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cS
	cT = cS | ah&(cR|cP&ag)
	cU = cO - 2
	if cU != 0 {
		af = af + 8
		cO = cU
		cP = cT
		goto aj
	}
	A = cT
d:
	cV = A
ao:
	if 0 <= cV {
		goto ap
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cX&2 != 0 {
		goto aq
	}
	be = cX
ar:
	if be&128 != 0 {
		goto as
	}
	bf = Fn16480(m, l3, d)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if bf == 0 {
		goto at
	}
	e7 = Fn16435(m, p, bf, d)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	bg = bf
	cZ = e9
au:
	if cZ&32 != 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fa == 1 {
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if fb == 0 {
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if fc == 0 {
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if fd == 0 {
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if fe == 0 {
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if ff == 0 {
		goto e
	}
k:
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	fi = m.T0[fh].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, p, l3, d)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 0 {
		goto l
	}
	e = b
	f = h
	g = c
b:
	if d != 0 {
		goto av
	}
m:
	Fn14383(m, d)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	Fn15910(m, g, e, 8982345, 698)
	a = m.M
	hC = m.ExcPending
	if hC == 0 {
		m.G0 = t + 32
		return f
	}
a:
	return 0
v:
	Fn15026(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	Fn15027(m, 8982345, 549, 8452454)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bO = 0
	Fn15028(m, 4, 524291, bO, bO)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	e = C
	f = h
	g = C
	goto b
w:
	bP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if 0 < bP {
		goto aw
	}
	b5 = aG
ax:
	if aH != 0 {
		goto ay
	}
	b6 = 0
az:
	a1 = b6
	goto i
aw:
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = eA
	V = aI
	bQ = aG
	bR = bP
	bS = aG
aA:
	if V != 0 {
		goto aB
	}
	aK = -1
aC:
	bT = 0
	bU = 16
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = int32(uint32(aL) >> (uint(bU) % 32))
	if aM != 0 {
		goto aD
	}
	bV = bT
aE:
	bW = 0
	if aM != 0 {
		goto aF
	}
	aN = aL
aG:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto aH
	}
	bX = bW
aI:
	if aO != 0 {
		goto aJ
	}
	aP = aN
aK:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto aL
	}
	bY = 0
aM:
	if aQ != 0 {
		goto aN
	}
	aR = aP
aO:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto aP
	}
	bZ = 0
aQ:
	if aS != 0 {
		goto aR
	}
	b0 = aR
aS:
	if V != 0 {
		goto aT
	}
	b1 = bV | base.B2i32(aL != bW) | bX | bY | bZ + base.B2i32(1 < uint32(b0))
aU:
	b2 = (aK^-1)&32 + bQ + b1
	b3 = 1
	b4 = bR - b3
	if b4 != 0 {
		aJ = aJ + 4
		V = V - b3
		bQ = b2
		bR = b4
		bS = aK
		goto aA
	}
	b5 = b2
	goto ax
aB:
	aK = bS
	goto aC
aD:
	bV = bU
	goto aE
aF:
	aN = aM
	goto aG
aH:
	bX = 8
	goto aI
aJ:
	aP = aO
	goto aK
aL:
	bY = 4
	goto aM
aN:
	aR = aQ
	goto aO
aP:
	bZ = 2
	goto aQ
aR:
	b0 = aS
	goto aS
aT:
	b1 = bT
	goto aU
ay:
	b6 = b5
	goto az
x:
	a1 = 0
	goto i
y:
	b9 = b8
	goto z
A:
	aV = aU
	goto B
C:
	ca = 8
	goto D
E:
	aX = aW
	goto F
G:
	cb = 4
	goto H
I:
	aZ = aY
	goto J
K:
	cc = 2
	goto L
M:
	cd = a0
	goto N
O:
	e = b
	f = h
	g = 0
	goto b
P:
	Fn15026(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn15027(m, 8982345, 562, 8452454)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ce = 0
	Fn15028(m, 4, 108, ce, ce)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
Q:
	Fn15026(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn15027(m, 8982345, 567, 8452454)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cf = 0
	Fn15028(m, 4, 111, cf, cf)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
R:
	cg = p
	goto S
T:
	ch = 0
	cV = base.B2i32(D == ch) - base.B2i32(p == ch)
	goto ao
aV:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ct = Y - eO
	if ct != 0 {
		A = ct
		goto d
	}
	a7 = 0
	if Y <= a7 {
		A = a7
		goto d
	}
	cu = Y<<2 - 4
	a8 = cu + W
	cv = Y + 1
	a9 = X + cu
aW:
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cw == cx {
		goto aX
	}
	if uint32(cx) < uint32(cw) {
		goto aY
	}
	cA = -1
aZ:
	A = cA
	goto d
U:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if eN&4 == 0 {
		goto aV
	}
	goto V
W:
	n = E
	goto X
aX:
	cy = 4
	cz = cv - 1
	if 2 <= cz {
		a8 = a8 - cy
		cv = cz
		a9 = a9 - cy
		goto aW
	}
	A = a7
	goto d
aY:
	cA = 1
	goto aZ
aa:
	eP = *(*int32)(unsafe.Add(a, uint32(X+n<<2)))
	if eP != 0 {
		goto a0
	}
	aa = -1
a1:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	cC = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cC
	cD = 1
	ba = cC&cD | aa&Z
	bb = n + cD
	goto ab
a0:
	aa = 0
	goto a1
ad:
	ac = 0
	goto ae
af:
	ad = 0
	goto ag
ah:
	eS = *(*int32)(unsafe.Add(a, uint32(W+n<<2)))
	if eS != 0 {
		goto a2
	}
	ae = -1
a3:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	cN = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cN
	bc = cN | ae&P
	bd = n + 1
	goto ai
a2:
	ae = 0
	goto a3
ak:
	ag = 0
	goto al
am:
	ah = 0
	goto an
ap:
	Fn15026(m)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	Fn15027(m, 8982345, 606, 8452454)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cW = 0
	Fn15028(m, 4, 132, cW, cW)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
aq:
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e0 = Fn14475(m, l3+92, eY, eZ, d)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	be = e2
	goto ar
l:
	if bg != 0 {
		goto a4
	}
a5:
	if int32(uint32(eq&32)>>5) != 0 {
		goto a6
	}
	c2 = l4
a7:
	if l4 == 1 {
		goto a8
	}
	bh = l4
a9:
	if bh == 1 {
		goto ba
	}
bb:
	if b < 0 {
		goto bc
	}
	gu = Fn14419(m, K, c, b, 0, 1)
	a = m.M
	k = gu
bd:
	if k < 0 {
		e = b
		f = h
		g = c
		goto b
	}
	switch bh - 1 {
	case 0:
		goto be
	default:
	case 2:
		goto bf
	case 3:
		goto bg
	case 7:
		goto bh
	}
	Fn15026(m)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	Fn15027(m, 8982345, 682, 8452454)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dB = 0
	Fn15028(m, 4, 118, dB, dB)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
e:
	u = Fn14407(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if u == 0 {
		goto bi
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if ai == 0 {
		goto bj
	}
	hD = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hE
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = fs&-4 | (ft&1 | 4) | 2
	fu = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+24))
	fy = m.T0[fx].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, K, p, u, fu, d, fv)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn14406(m, u)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fy == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	goto l
as:
	bg = C
	cZ = be
	goto au
at:
	Fn15026(m)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	Fn15027(m, 8982345, 618, 8452454)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cY = 0
	Fn15028(m, 4, 786691, cY, cY)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
bi:
	Fn15026(m)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	Fn15027(m, 8982345, 633, 8452454)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	c0 = 0
	Fn15028(m, 4, 524291, c0, c0)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
bj:
	Fn15026(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	Fn15027(m, 8982345, 637, 8452454)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	c1 = 0
	Fn15028(m, 4, 179, c1, c1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn14406(m, u)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
a4:
	fB = Fn16481(m, bg, K, d)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	goto a5
a6:
	c2 = 8
	goto a7
a8:
	bh = c2
	goto a9
ba:
	fD = m.G0
	o = fD - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 32
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(o))) = aF
	v = Fn14407(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if v == 0 {
		goto bk
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if aj == 0 {
		goto bl
	}
	hF = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(v))) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = hG
	fL = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fL&-4 | (fM&1 | 4) | 2
	if b < 0 {
		goto bm
	}
	fN = Fn14419(m, v, c, b, 0, 1)
	a = m.M
	c4 = fN
bn:
	if 0 <= c4 {
		goto bo
	}
	Fn15026(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn15027(m, 8982345, 467, 8723532)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bj = 0
	Fn15028(m, 4, 786691, bj, bj)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	c5 = bj
bp:
	Fn14406(m, v)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bp = c5
n:
	da = 0
	w = bp
	x = da
	y = da
c:
	Fn15783(m, w)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	Fn15079(m, x)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m.G0 = o + 48
	if y == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	goto bb
bk:
	Fn15026(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Fn15027(m, 8982345, 457, 8723532)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	c3 = 0
	Fn15028(m, 4, 524303, c3, c3)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bp = 0
	goto n
bo:
	Fn14406(m, v)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	bk = 0
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q = Fn15101(m, fT, 9169137, bk)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if q == 0 {
		goto bq
	}
	fY = Fn15099(m, c, b, o, 0, q)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY <= 0 {
		goto br
	}
	r = Fn15782(m)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if r == 0 {
		goto bs
	}
	f7 = Fn15778(m, r, o, 32, q)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 <= 0 {
		goto bt
	}
	if b <= l0 {
		goto o
	}
	bm = b - l0
	if bm != 0 {
		goto bu
	}
bv:
	gc = Fn15779(m, r, c, bm)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if 0 < gc {
		goto o
	}
	Fn15026(m)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	Fn15027(m, 8982345, 505, 8723532)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bn = 0
	Fn15028(m, 4, 786691, bn, bn)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	w = r
	x = q
	y = bn
	goto c
bl:
	Fn15026(m)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Fn15027(m, 8982345, 461, 8723532)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bi = 0
	Fn15028(m, 4, 179, bi, bi)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c5 = bi
	goto bp
bm:
	c4 = -1
	goto bn
bq:
	Fn15026(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn15027(m, 8982345, 482, 8723532)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	c6 = 0
	Fn15028(m, 4, 524557, c6, c6)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bp = bk
	goto n
br:
	Fn15026(m)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn15027(m, 8982345, 487, 8723532)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c7 = 0
	Fn15028(m, 4, 786691, c7, c7)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	w = bk
	x = q
	y = 0
	goto c
bs:
	Fn15026(m)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn15027(m, 8982345, 493, 8723532)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bl = 0
	Fn15028(m, 4, 524303, bl, bl)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	w = bl
	x = q
	y = 0
	goto c
bt:
	Fn15026(m)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Fn15027(m, 8982345, 498, 8723532)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	c8 = 0
	Fn15028(m, 4, 786691, c8, c8)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	w = r
	x = q
	y = 0
	goto c
o:
	gh = Fn15779(m, r, l1, l0)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh <= 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 32
	gm = Fn15780(m, r, t, o+44)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if 0 < gm {
		w = r
		x = q
		y = 1
		goto c
	}
	Fn15026(m)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	Fn15027(m, 8982345, 516, 8723532)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	bo = 0
	Fn15028(m, 4, 786691, bo, bo)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	w = r
	x = q
	y = bo
	goto c
bu:
	base.MemoryFill(m, c, int32(0), bm)
	goto bv
bw:
	Fn15026(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	Fn15027(m, 8982345, 510, 8723532)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	c9 = 0
	Fn15028(m, 4, 786691, c9, c9)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	w = r
	x = q
	y = 0
	goto c
bc:
	k = -1
	goto bd
f:
	Fn15026(m)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn15027(m, 8982345, 691, 8452454)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eg = 0
	Fn15028(m, 4, 114, eg, eg)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	Fn15025(m, int32(uint32(J^-1)>>31))
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	e = b
	f = J
	g = c
	goto b
bh:
	gX = m.G0
	i = gX - 16
	m.G0 = i
	av = -1
	if b <= 0 {
		U = av
		goto g
	}
	if k <= 0 {
		U = av
		goto g
	}
	if base.B2i32(k <= b)&base.B2i32(10 < b) == 0 {
		goto bx
	}
	s = Fn15905(m, b, 8990324, 193)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if s == 0 {
		U = av
		goto g
	}
	dD = b + s
	dE = 0
	aw = k
	dF = k + c
	bv = dE
by:
	dG = 0
	dH = base.B2i32(aw != dG)
	dI = dF - dH
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if aw != 0 {
		goto bz
	}
	dJ = dG
bA:
	*(*uint8)(unsafe.Add(a, uint32(bv+dD-1))) = uint8(dJ)
	bw = bv - 2
	dK = bw + dD
	bx = aw - dH
	dL = 0
	dM = base.B2i32(bx != dL)
	by = dI - dM
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bx != 0 {
		goto bB
	}
	dN = dL
bC:
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dN)
	bz = bx - dM
	if bw != dE-b&2147483646 {
		aw = bz
		dF = by
		bv = bw
		goto by
	}
	if b&1 != 0 {
		goto bD
	}
bE:
	dQ = 2
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dR = 0
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ax = dQ
	bA = dR
	dS = C
bF:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ax+s))))
	if dT != 0 {
		goto bG
	}
	ay = bA ^ -1
bH:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay
	dU = -1
	dV = ay ^ dU
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dV
	dW = dV & dS
	R = dW | ax&ay
	if dT != 0 {
		goto bI
	}
	dX = dU
bJ:
	dY = ax + 1
	if b != dY {
		ax = dY
		bA = dX
		dS = R
		goto bF
	}
	az = b - 11
	dZ = 31
	bB = (az - b) & (10 - b) >> (uint(dZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bB ^ -1
	if (base.B2i32(g5 != dR)|base.B2i32(g6 != dQ))&1 != 0 {
		goto bK
	}
	d0 = (9 - R | dW) >> (uint(dZ) % 32)
bL:
	S = b + (R ^ -1)
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d1 = g7&b | az&bB
	if 13 <= uint32(b) {
		goto bM
	}
bN:
	if b-S^S|(S^b)^b < 0 {
		goto bO
	}
	I = d0
bP:
	if 0 < d1 {
		goto bQ
	}
bR:
	Fn15910(m, s, b, 8990324, 263)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn15027(m, 8990324, 270, 9191153)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ee = 0
	Fn15028(m, 4, 159, ee, ee)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	Fn15025(m, I&1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	ef = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ef
	U = ef | I&S
g:
	m.G0 = i + 16
	J = U
	goto f
bf:
	if k == 0 {
		J = k
		goto f
	}
	base.MemoryCopy(m, l2, c, k)
	J = k
	goto f
bg:
	au = 0
	gS = Fn16474(m, l2, b, c, k, b, au, au, au, au)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	J = gS
	goto f
be:
	db = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gv = m.G0
	l = gv - 272
	m.G0 = l
	if k <= 0 {
		goto p
	}
	if b <= 0 {
		goto p
	}
	if k == b {
		goto bS
	}
p:
	Fn15026(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn15027(m, 8990324, 419, 9191117)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dc = 0
	Fn15028(m, 4, 786691, dc, dc)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bu = -1
q:
	m.G0 = l + 272
	J = bu
	goto f
bS:
	ak = Fn15905(m, b, 8990324, 424)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if ak == 0 {
		goto bT
	}
	gD = Fn16486(m, db, ak, b, 8849590, 7, t, b<<3&65528)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD < 0 {
		goto r
	}
	gF = Fn16486(m, db, l, 256, 8738019, 6, t, 2048)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF < 0 {
		goto r
	}
	bq = (b + 65526) & 65535
	de = int32(uint32(bq)>>1) | bq
	df = int32(uint32(de)>>2) | de
	dg = int32(uint32(df)>>4) | df
	dh = 0
	al = dh
	di = dh
bU:
	dj = al + l
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(dj+1))))
	dk = (gH<<8 | gI) & (int32(uint32(dg)>>8) | dg)
	if uint32(dk) < uint32(bq) {
		goto bV
	}
	am = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = am
	dl = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dl
	dm = dl&di | dk&am
	if uint32(al) < 254 {
		al = al + 2
		di = dm
		goto bU
	}
	dn = 2
	an = 0
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 3 <= b {
		goto bX
	}
	aq = an
bY:
	if (base.B2i32(gJ != an)|base.B2i32(gK != dn))&1 != 0 {
		goto bZ
	}
	dv = (9 - aq | aq) >> 31
b0:
	dw = 0
	dx = aq + 1
	bs = b - dx
	if dw <= b-bs^bs|(bs^b)^b {
		goto b1
	}
	Q = dw
b2:
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = Q
	dy = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dy
	ar = dy&(b-dm) | dx&Q
	if b <= ar {
		at = an
		goto h
	}
	bt = Q & 255
	dz = bt ^ -1
	G = 0
b3:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(G+(ar+ak)))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(G+(c+ar)))))
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dz
	gN = gL&dz | gM&bt
	*(*uint8)(unsafe.Add(a, uint32(G+l2))) = uint8(gN)
	as = G + 1
	if b <= G+(ar+1) {
		at = as
		goto h
	}
	if as < b {
		G = as
		goto b3
	}
	at = as
h:
	Fn15908(m, ak, 8990324, 521)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	bu = at
	goto q
bT:
	Fn15026(m)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	Fn15027(m, 8990324, 426, 9191117)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dd = 0
	Fn15028(m, 4, 786688, dd, dd)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	bu = -1
	goto q
r:
	Fn15026(m)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	Fn15027(m, 8990324, 520, 9191117)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dA = 0
	Fn15028(m, 4, 786691, dA, dA)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	at = -1
	goto h
bV:
	am = -1
	goto bW
bX:
	ao = dn
	br = 0
	do = an
b4:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ao+c))))
	if dp != 0 {
		goto b5
	}
	ap = br ^ -1
b6:
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = ap
	dq = -1
	dr = ap ^ dq
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dr
	ds = dr&do | ao&ap
	if dp != 0 {
		goto b7
	}
	dt = dq
b8:
	du = ao + 1
	if b != du {
		ao = du
		br = dt
		do = ds
		goto b4
	}
	aq = ds
	goto bY
b5:
	ap = 0
	goto b6
b7:
	dt = br
	goto b8
bZ:
	dv = 0
	goto b0
b1:
	Q = dv
	goto b2
bx:
	Fn15026(m)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	Fn15027(m, 8990324, 189, 9191153)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dC = 0
	Fn15028(m, 4, 159, dC, dC)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	U = av
	goto g
bz:
	dJ = g2
	goto bA
bB:
	dN = g3
	goto bC
bD:
	dO = 0
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(by-base.B2i32(bz != dO)))))
	if bz != 0 {
		goto b9
	}
	dP = dO
ca:
	*(*uint8)(unsafe.Add(a, uint32(dK-1))) = uint8(dP)
	goto bE
b9:
	dP = g4
	goto ca
bG:
	ay = 0
	goto bH
bI:
	dX = bA
	goto bJ
bK:
	d0 = 0
	goto bL
bM:
	B = 1
cb:
	if b-B < 12 {
		goto s
	}
	if (R-10)&B != 0 {
		goto cc
	}
	z = 0
cd:
	H = z ^ -1
	bC = az - B
	if bC != 1 {
		goto ce
	}
	d9 = 11
cf:
	bD = d9 + s
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bD+B))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	hg = he&H | z&hf
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(hg)
s:
	ea = B << 1
	if ea < az {
		B = ea
		goto cb
	}
	goto bN
cc:
	z = 255
	goto cd
ce:
	T = 0
cg:
	d2 = T + s
	d3 = 11
	d4 = d2 + d3
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	d5 = T + (s + B)
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+d3))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	ha = g8&H | z&g9
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(ha)
	d6 = 12
	d7 = d2 + d6
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d5+d6))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	hd = hb&H | hc&z
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(hd)
	d8 = T + 2
	if bC&-2 != d8 {
		T = d8
		goto cg
	}
	if bC&1 == 0 {
		goto s
	}
	d9 = T + 13
	goto cf
bO:
	I = 0
	goto bP
bQ:
	bE = s + 11
	aA = l2
	bF = R - b + 1
	eb = d1
ch:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	bG = (S | bF) >> 31 & (I & 255)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bG
	ec = bG ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ec
	hj = hh&ec | hi&bG
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(hj)
	aB = 1
	ed = eb - aB
	if ed != 0 {
		bE = bE + aB
		aA = aA + aB
		bF = bF + aB
		eb = ed
		goto ch
	}
	goto bR
av:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if eh != 0 {
		goto ci
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ei = ht - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ei
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(hu+ei<<2)))
	if uint32(bH) <= uint32(aC) {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = bH - aC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ej - aD
	bI = 1
	bJ = (ej - bI) & 15
	if aD&bI == 0 {
		bK = aD
		bL = bJ
		goto u
	}
	ek = 1
	el = aD - ek
	if bJ != 0 {
		bK = el
		bL = bJ - ek
		goto u
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hw
	bK = el
	bL = 15
u:
	if bH == aC+bI {
		goto t
	}
	bM = bL
	em = bK
cj:
	if bM == 0 {
		goto ck
	}
	bN = bM - 1
cl:
	if bN != 0 {
		goto cm
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hA
	en = 15
cn:
	eo = em - 2
	if eo != 0 {
		bM = en
		em = eo
		goto cj
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aC
	goto m
ci:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eh - 1
	goto m
ck:
	hx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hy
	bN = 15
	goto cl
cm:
	en = bN - 1
	goto cn
}
func Fn18601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn19049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, iv, iw, dK, dL, ix, iy, dM, dN, iz, c, iA, q, iB, p, o int32
	var r, iC, dO, N, iD, ai, dP, dQ, iE, iF, dR, iG, iH, bJ, bK, bL int32
	var iI, dS, iJ, bM, aB, dT, dU, dV, bN, dW, dX, bO, bP, dY, dZ, bQ int32
	var bR, d0, bS, bT, d1, bU, bV, d2, d3, d4, d5, d6, d7, d8, d9, iK int32
	var bW, ea, eb, bX, ec, bY, bZ, ed, b0, b1, ee, b2, b3, ef, eg, b4 int32
	var eh, ei, ej, iL, ek, iM, el, iN, em, iO, en, iP, eo, iQ, ep, iR int32
	var eq, iS, er, iT, es, iU, et, iV, eu, iW, ev, iX, ew, iY, ex, iZ int32
	var ey, i0, ez, i1, eA, i2, i3, eB, eC, i4, i5, i6, eD, i7, b, i8 int32
	var aC, i9, ja, jb, G, x, jc, jd, eE, je, jf, jg, eF, jh, ji, eG int32
	var jj, jk, aD, jl, R, jm, O, jn, jo, jp, eH, eI, jq, b5, jr, eJ int32
	var js, eK, b6, jt, eL, ju, jv, jw, jx, jy, jz, jA, eM, jB, jC, jD int32
	var eN, jE, eO, jF, jG, jH, jI, v, jJ, jK, jL, jM, jN, jO, jP, eP int32
	var jQ, eQ, b7, jR, aE, eR, aF, b8, b9, eS, eT, jS, jT, ca, cb, cc int32
	var eU, jU, jV, cd, jW, jX, eV, eW, ce, aj, ak, eX, eY, cf, aG, jY int32
	var al, eZ, e0, e1, jZ, j0, cg, ch, e2, e3, e4, e5, e6, aH, aI, e7 int32
	var j1, j2, H, j3, z, j4, e8, j5, e9, ci, j6, aJ, fa, aK, cj, ck int32
	var fb, fc, j7, j8, cl, cm, cn, fd, j9, ka, co, kb, kc, fe, ff, kd int32
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, fg, fh, cp, aL, ko, am int32
	var fi, fj, fk, kp, kq, cq, cr, fl, fm, fn, fo, fp, aM, aN, fq, kr int32
	var fr, cs, ks, aO, fs, aP, ct, cu, ft, fu, kt, ku, cv, cw, cx, fv int32
	var kv, kw, cy, kx, ky, fw, fx, kz, kA, fy, kB, fz, kC, fA, cz, kD int32
	var aQ, fB, aR, cA, cB, fC, fD, kE, kF, cC, cD, cE, fE, kG, kH, cF int32
	var kI, kJ, fF, fG, cG, aS, cH, cI, kK, fH, kL, cJ, kM, kN, cK, kO int32
	var kP, kQ, cL, kR, kS, kT, fI, kU, kV, fJ, fK, cM, kW, kX, cN, kY int32
	var t, kZ, y, cO, l, k0, d, k1, k2, g, k3, k4, S, k5, P, k6 int32
	var A, k7, fL, T, an, fM, U, V, fN, cP, cQ, cR, cS, fO, fP, fQ int32
	var n, k8, k9, fR, la, fS, cT, lb, cU, lc, ld, fT, le, I, fU, cV int32
	var lf, cW, lg, J, fV, cX, lh, cY, li, fW, K, lj, aT, lk, fX, B int32
	var ll, cZ, lm, fY, ln, fZ, lo, f0, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, aU, ly, lz, f1, w, f2, lA, lB, lC, f3, C, s, c0, f4, c1 int32
	var aV, lD, lE, lF, ao, c2, aW, u, lG, c3, c4, c5, c6, c7, f5, f6 int32
	var c8, lH, lI, W, ap, aX, f7, aq, c9, aY, lJ, lK, lL, aZ, da, ar int32
	var f8, f9, db, a0, lM, as, ga, gb, gc, lN, lO, dc, dd, gd, ge, gf int32
	var gg, gh, a1, a2, gi, a3, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, gj int32
	var mh, gk, mi, gl, mj, mk, ml, mm, gm, mn, mo, a4, mp, mq, gn, mr int32
	var gp, a5, ms, a6, gq, de, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, gr, mE, mF, gs, mG, mH, df, dg, e, dh, gt, D, at, au, gu int32
	var gv, di, a7, mI, av, gw, gx, gy, mJ, mK, dj, dk, gz, gA, gB, gC int32
	var gD, a8, a9, mL, mM, X, ba, gE, gF, mN, gG, gH, gI, gJ, mO, dl int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, gK, gL, aw, bb, mZ, m0 int32
	var m1, Y, m2, m3, m4, m5, m6, m7, m8, gM, m9, na, nb, nc, nd, ne int32
	var nf, Q, bc, gN, gO, ng, gP, gQ, gR, gS, nh, dm, ni, Z, bd, gT int32
	var gU, nj, gV, gW, gX, gY, nk, dn, nl, aa, be, gZ, g0, nm, g1, g2 int32
	var g3, g4, nn, do, ab, bf, g5, g6, no, g7, g8, g9, ha, np, dp, ac int32
	var bg, hb, hc, nq, hd, he, hf, hg, nr, dq, hh, hi, ax, bh, ns, nt int32
	var nu, ad, ae, bi, hj, hk, nv, hl, hm, hn, ho, nw, bj, nx, ny, nz int32
	var nA, af, bk, hp, hq, nB, hr, hs, ht, hu, nC, bl, nD, nE, nF, nG int32
	var hv, ag, bm, hw, hx, nH, hy, hz, hA, hB, nI, bn, nJ, nK, nL, nM int32
	var hC, h, f, i, j, k, nN, nO, nP, nQ, nR, dr, nS, hD, hE, nT int32
	var hF, ds, nU, bo, hG, bp, dt, du, hH, hI, nV, nW, dv, dw, dx, hJ int32
	var nX, nY, dy, nZ, n0, hK, hL, n1, n2, n3, dz, n4, E, dA, dB, n5 int32
	var n6, n7, n8, dC, dD, dE, n9, oa, bq, ob int32
	var oc, od, oe, of, hM, ah, dF, hN, ay, hO, az, hP, hQ, br, hR, hS int64
	var bs, hT, hU, bt, hV, hW, bu, hX, hY, bv, hZ, h0, bw, h1, h2, bx int64
	var h3, h4, by, h5, h6, bz, h7, h8, bA, h9, ia, bB, ib, ic, bC, id int64
	var ie, bD, ig, ih, bE, ii, ij, dG, ik, L, dH, aA, il, im, in, bF int64
	var dI, io, ip, iq, bG, ir, bH, is, it, bI, iu, dJ, og, oh, oi, oj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0
	_, _, _, _, _, _, _, _ = i1, i2, i3, ly, lT, l4, ny, og
	F = 0
	iv = m.G0
	m.G0 = iv - 32
	iw = m.G0
	if iw < F {
		goto ay
	}
	if l0 == 0 {
		bq = F
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dK == 4096 {
		goto y
	}
	if dK != 0 {
		bq = F
		goto k
	}
	dL = l0 + 24
	if dL == 0 {
		goto az
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	iy = *(*int32)(unsafe.Add(a, _consts[55]))
	oc = *(*int64)(unsafe.Add(a, uint32(dL)))
	od = *(*int64)(unsafe.Add(a, _consts[56]))
	oe = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	of = *(*int64)(unsafe.Add(a, _consts[57]))
	dM = base.B2i32(base.I64_extend_i32_u(ix^iy)|(oc^od|(oe^of)) == 0)
aA:
	if dM != 0 {
		goto y
	}
	dN = 0
	dC = dN
	dD = F
	dE = dN
z:
	Fn14444(m, dC)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	Fn16445(m, dE)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	bq = dD
k:
	ob = m.G0
	m.G0 = ob + 32
	return bq
ay:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn16444(m, iz)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if c == 0 {
		bq = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	q = Fn14443(m)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if q != 0 {
		goto aB
	}
aC:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = 0
	iD = m.G0
	ai = iD - 32
	m.G0 = ai
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	if dQ != 0 {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dP)+52))
	if dR != 0 {
		goto aE
	}
	if p < 2048 {
		goto A
	}
	if o != 2 {
		goto A
	}
	if r != 0 {
		goto aF
	}
aG:
	eh = base.I32_rotl(p-2048, int32(23))
	if base.B2i32(uint32(eh) <= 26)&(int32(base.Ui32(int32(67115285))>>(uint(eh)%32))&1) == 0 {
		goto aH
	}
l:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = Fn15829(m, eB, 5)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if eC != 0 {
		goto aI
	}
	eD = 0
aJ:
	if eD == 0 {
		cJ = N
		goto B
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn14379(m, i7)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if b == 0 {
		cJ = N
		goto B
	}
	if r != 0 {
		G = r
		goto m
	}
	aC = Fn14407(m)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if aC == 0 {
		goto aK
	}
	ja = Fn14415(m, aC, 65537)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja != 0 {
		G = aC
		goto m
	}
	cH = N
	cI = aC
C:
	Fn14406(m, cI)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	fH = cH
aL:
	Fn14383(m, b)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	cJ = fH
B:
	E = cJ
e:
	m.G0 = ai + 32
	if E == 0 {
		dC = q
		dD = F
		dE = c
		goto z
	}
	dA = c + 48
	dB = l0 + 24
	n5 = *(*int32)(unsafe.Add(a, uint32(dB)+16))
	*(*int32)(unsafe.Add(a, uint32(dA)+16)) = n5
	oi = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(dB)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = oj
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n6 & -61441
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n8 | n7
	dC = q
	dD = c
	dE = 0
	goto z
az:
	dM = 1
	goto aA
a:
	return 0
aB:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 13275
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto aC
aD:
	iE = m.T0[dQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, p, o, r, q)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	E = iE
	goto e
aE:
	if o != 2 {
		E = 0
		goto e
	}
	iG = m.T0[dR].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, p, r, q)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	E = iG
	goto e
D:
	Fn15026(m)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	Fn15027(m, 8981306, 299, 8687835)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	dz = 0
	Fn15028(m, 4, 178, dz, dz)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	E = dz
	goto e
aM:
	t = Fn16511(m)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if t != 0 {
		goto aN
	}
aO:
	if t == 0 {
		goto aP
	}
	y = -1
	cO = 1
	l = Fn16511(m)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if l != 0 {
		goto aQ
	}
aR:
	if l == 0 {
		goto E
	}
	d = Fn16511(m)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if d != 0 {
		goto aS
	}
aT:
	if d == 0 {
		goto E
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = Fn14379(m, k2)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if g == 0 {
		goto aU
	}
	Fn14384(m, g)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	S = Fn14386(m, g)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	P = Fn14386(m, g)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	A = Fn14386(m, g)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if A == 0 {
		h = y
		f = g
		i = t
		j = cO
		k = d
		goto b
	}
	fL = o & 3
	T = base.I32_div_u_s(p, o)
	an = p - T*o
	fM = 0
	if 4 <= uint32(o) {
		goto aV
	}
	cQ = fM
aW:
	cR = cQ
	cS = ai + cQ<<2
	fO = fL
aX:
	*(*int32)(unsafe.Add(a, uint32(cS))) = T + base.B2i32(cR < an)
	fP = 1
	fQ = fO - fP
	if fQ != 0 {
		cR = cR + fP
		cS = cS + 4
		fO = fQ
		goto aX
	}
aY:
	n = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k8 + n
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k9 == 0 {
		goto aZ
	}
a0:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fS != 0 {
		cU = fS
		goto F
	}
	cT = Fn14408(m)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT
	if cT != 0 {
		cU = cT
		goto F
	}
	h = y
	f = g
	i = t
	j = n
	k = d
b:
	Fn16515(m, i)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	Fn16515(m, l)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	Fn16515(m, k)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if j != 0 {
		goto a1
	}
	hD = h
a2:
	if f != 0 {
		goto a3
	}
G:
	Fn14383(m, f)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	E = hD
	goto e
H:
	Fn15026(m)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	Fn15027(m, 8981306, 304, 8687835)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	cN = 0
	Fn15028(m, 4, 165, cN, cN)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	E = cN
	goto e
I:
	if p < 1024 {
		goto a4
	}
	if uint32(p) < 4096 {
		goto a5
	}
	if uint32(p) < 8192 {
		goto a6
	}
	fK = 5
a7:
	cM = fK
J:
	if o <= cM {
		goto aM
	}
	goto H
a8:
	kU = Fn14439(m, r)
	a = m.M
	if kU == 0 {
		goto a9
	}
	kV = Fn14425(m, r, 23346280)
	a = m.M
	fJ = base.B2i32(0 < kV)
ba:
	if fJ == 0 {
		goto D
	}
	if o < 2 {
		goto H
	}
	goto I
bb:
	kS = Fn14439(m, r)
	a = m.M
	if kS == 0 {
		goto bc
	}
	kT = Fn14425(m, r, 23346280)
	a = m.M
	fI = base.B2i32(0 < kT)
bd:
	if fI != 0 {
		goto I
	}
	goto D
A:
	if p <= 511 {
		goto be
	}
	if r != 0 {
		goto a8
	}
	Fn15026(m)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	Fn15027(m, 8981306, 294, 8687835)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	cL = 0
	Fn15028(m, 4, 101, cL, cL)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	E = cL
	goto e
aF:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bL = bK - 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if iI&4 != 0 {
		goto bf
	}
	if bK == 0 {
		goto bg
	}
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = *(*int32)(unsafe.Add(a, uint32(iK+bL<<2)))
	ea = 0
	eb = 16
	bX = int32(uint32(bW) >> (uint(eb) % 32))
	if bX != 0 {
		goto bh
	}
	ec = ea
bi:
	if bX != 0 {
		goto bj
	}
	bY = bW
bk:
	bZ = int32(uint32(bY) >> 8)
	if bZ != 0 {
		goto bl
	}
	ed = 0
bm:
	if bZ != 0 {
		goto bn
	}
	b0 = bY
bo:
	b1 = int32(uint32(b0) >> 4)
	if b1 != 0 {
		goto bp
	}
	ee = 0
bq:
	if b1 != 0 {
		goto br
	}
	b2 = b0
bs:
	b3 = int32(uint32(b2) >> 2)
	if b3 != 0 {
		goto bt
	}
	ef = 0
bu:
	if b3 != 0 {
		goto bv
	}
	eg = b2
bw:
	b4 = bL<<5 | base.B2i32(bW != ea) | ec | ed | ee | ef + base.B2i32(1 < uint32(eg))
K:
	if b4 < 17 {
		goto bb
	}
	goto aG
bf:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < dS {
		goto bx
	}
	d8 = bJ
by:
	if bK != 0 {
		goto bz
	}
	d9 = 0
bA:
	b4 = d9
	goto K
bx:
	iJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = iJ
	aB = bL
	dT = bJ
	dU = dS
	dV = bJ
bB:
	if aB != 0 {
		goto bC
	}
	bN = -1
bD:
	dW = 0
	dX = 16
	bO = *(*int32)(unsafe.Add(a, uint32(bM)))
	bP = int32(uint32(bO) >> (uint(dX) % 32))
	if bP != 0 {
		goto bE
	}
	dY = dW
bF:
	dZ = 0
	if bP != 0 {
		goto bG
	}
	bQ = bO
bH:
	bR = int32(uint32(bQ) >> 8)
	if bR != 0 {
		goto bI
	}
	d0 = dZ
bJ:
	if bR != 0 {
		goto bK
	}
	bS = bQ
bL:
	bT = int32(uint32(bS) >> 4)
	if bT != 0 {
		goto bM
	}
	d1 = 0
bN:
	if bT != 0 {
		goto bO
	}
	bU = bS
bP:
	bV = int32(uint32(bU) >> 2)
	if bV != 0 {
		goto bQ
	}
	d2 = 0
bR:
	if bV != 0 {
		goto bS
	}
	d3 = bU
bT:
	if aB != 0 {
		goto bU
	}
	d4 = dY | base.B2i32(bO != dZ) | d0 | d1 | d2 + base.B2i32(1 < uint32(d3))
bV:
	d5 = (bN^-1)&32 + dT + d4
	d6 = 1
	d7 = dU - d6
	if d7 != 0 {
		bM = bM + 4
		aB = aB - d6
		dT = d5
		dU = d7
		dV = bN
		goto bB
	}
	d8 = d5
	goto by
bC:
	bN = dV
	goto bD
bE:
	dY = dX
	goto bF
bG:
	bQ = bP
	goto bH
bI:
	d0 = 8
	goto bJ
bK:
	bS = bR
	goto bL
bM:
	d1 = 4
	goto bN
bO:
	bU = bT
	goto bP
bQ:
	d2 = 2
	goto bR
bS:
	d3 = bV
	goto bT
bU:
	d4 = dW
	goto bV
bz:
	d9 = d8
	goto bA
bg:
	b4 = 0
	goto K
bh:
	ec = eb
	goto bi
bj:
	bY = bX
	goto bk
bl:
	ed = 8
	goto bm
bn:
	b0 = bZ
	goto bo
bp:
	ee = 4
	goto bq
br:
	b2 = b1
	goto bs
bt:
	ef = 2
	goto bu
bv:
	eg = b3
	goto bw
aH:
	if 687736 < p {
		goto l
	}
	if p < 8 {
		goto l
	}
	hM = base.I64_extend_i32_u(p) * 181704
	ah = hM
	ei = 0
bW:
	ej = ei + 262144
	dF = int64(uint64(ah) >> 1)
	if 1048575 < uint64(ah) {
		ah = dF
		ei = ej
		goto bW
	}
	iL = base.B2i32(741455 < uint64(ah))
	if 741455 < uint64(ah) {
		goto bX
	}
	ek = 0
bY:
	if 741455 < uint64(ah) {
		goto bZ
	}
	hN = 18
b0:
	ay = int64(uint64(dF*dF) >> (uint(hN) % 64))
	iM = base.B2i32(370727 < uint64(ay))
	if 370727 < uint64(ay) {
		goto b1
	}
	el = 0
b2:
	if 370727 < uint64(ay) {
		goto b3
	}
	hO = 18
b4:
	az = int64(uint64(ay*ay) >> (uint(hO) % 64))
	iN = base.B2i32(370727 < uint64(az))
	if 370727 < uint64(az) {
		goto b5
	}
	em = 0
b6:
	if 370727 < uint64(az) {
		goto b7
	}
	hP = 18
b8:
	hQ = int64(uint64(az*az) >> (uint(hP) % 64))
	br = hQ * hQ
	iO = base.B2i32(137438953471 < uint64(br))
	if 137438953471 < uint64(br) {
		goto b9
	}
	en = 0
ca:
	if 137438953471 < uint64(br) {
		goto cb
	}
	hR = 18
cc:
	hS = int64(uint64(br) >> (uint(hR) % 64))
	bs = hS * hS
	iP = base.B2i32(137438953471 < uint64(bs))
	if 137438953471 < uint64(bs) {
		goto cd
	}
	eo = 0
ce:
	if 137438953471 < uint64(bs) {
		goto cf
	}
	hT = 18
cg:
	hU = int64(uint64(bs) >> (uint(hT) % 64))
	bt = hU * hU
	iQ = base.B2i32(137438953471 < uint64(bt))
	if 137438953471 < uint64(bt) {
		goto ch
	}
	ep = 0
ci:
	if 137438953471 < uint64(bt) {
		goto cj
	}
	hV = 18
ck:
	hW = int64(uint64(bt) >> (uint(hV) % 64))
	bu = hW * hW
	iR = base.B2i32(137438953471 < uint64(bu))
	if 137438953471 < uint64(bu) {
		goto cl
	}
	eq = 0
cm:
	if 137438953471 < uint64(bu) {
		goto cn
	}
	hX = 18
co:
	hY = int64(uint64(bu) >> (uint(hX) % 64))
	bv = hY * hY
	iS = base.B2i32(137438953471 < uint64(bv))
	if 137438953471 < uint64(bv) {
		goto cp
	}
	er = 0
cq:
	if 137438953471 < uint64(bv) {
		goto cr
	}
	hZ = 18
cs:
	h0 = int64(uint64(bv) >> (uint(hZ) % 64))
	bw = h0 * h0
	iT = base.B2i32(137438953471 < uint64(bw))
	if 137438953471 < uint64(bw) {
		goto ct
	}
	es = 0
cu:
	if 137438953471 < uint64(bw) {
		goto cv
	}
	h1 = 18
cw:
	h2 = int64(uint64(bw) >> (uint(h1) % 64))
	bx = h2 * h2
	iU = base.B2i32(137438953471 < uint64(bx))
	if 137438953471 < uint64(bx) {
		goto cx
	}
	et = 0
cy:
	if 137438953471 < uint64(bx) {
		goto cz
	}
	h3 = 18
cA:
	h4 = int64(uint64(bx) >> (uint(h3) % 64))
	by = h4 * h4
	iV = base.B2i32(137438953471 < uint64(by))
	if 137438953471 < uint64(by) {
		goto cB
	}
	eu = 0
cC:
	if 137438953471 < uint64(by) {
		goto cD
	}
	h5 = 18
cE:
	h6 = int64(uint64(by) >> (uint(h5) % 64))
	bz = h6 * h6
	iW = base.B2i32(137438953471 < uint64(bz))
	if 137438953471 < uint64(bz) {
		goto cF
	}
	ev = 0
cG:
	if 137438953471 < uint64(bz) {
		goto cH
	}
	h7 = 18
cI:
	h8 = int64(uint64(bz) >> (uint(h7) % 64))
	bA = h8 * h8
	iX = base.B2i32(137438953471 < uint64(bA))
	if 137438953471 < uint64(bA) {
		goto cJ
	}
	ew = 0
cK:
	if 137438953471 < uint64(bA) {
		goto cL
	}
	h9 = 18
cM:
	ia = int64(uint64(bA) >> (uint(h9) % 64))
	bB = ia * ia
	iY = base.B2i32(137438953471 < uint64(bB))
	if 137438953471 < uint64(bB) {
		goto cN
	}
	ex = 0
cO:
	if 137438953471 < uint64(bB) {
		goto cP
	}
	ib = 18
cQ:
	ic = int64(uint64(bB) >> (uint(ib) % 64))
	bC = ic * ic
	iZ = base.B2i32(137438953471 < uint64(bC))
	if 137438953471 < uint64(bC) {
		goto cR
	}
	ey = 0
cS:
	if 137438953471 < uint64(bC) {
		goto cT
	}
	id = 18
cU:
	ie = int64(uint64(bC) >> (uint(id) % 64))
	bD = ie * ie
	i0 = base.B2i32(137438953471 < uint64(bD))
	if 137438953471 < uint64(bD) {
		goto cV
	}
	ez = 0
cW:
	if 137438953471 < uint64(bD) {
		goto cX
	}
	ig = 18
cY:
	ih = int64(uint64(bD) >> (uint(ig) % 64))
	bE = ih * ih
	i1 = base.B2i32(137438953471 < uint64(bE))
	if 137438953471 < uint64(bE) {
		goto cZ
	}
	eA = 0
c0:
	if 137438953471 < uint64(bE) {
		goto c1
	}
	ii = 18
c2:
	ij = int64(uint64(bE) >> (uint(ii) % 64))
	dG = 18
	ik = base.I64_div_u_s(base.I64_extend_i32_u(ej|(ek|el|em|en|eo|ep)+eq+er+es+et+eu+ev+ew+ex+ey+ez+eA+base.B2i32(137438953471 < uint64(ij*ij)))<<(uint(dG)%64), int64(378193))
	L = 63
	dH = 0
	aA = int64(uint64(int64(uint64(ik*hM)>>(uint(dG)%64))*ik) >> (uint(dG) % 64))
c3:
	il = 1
	im = dH << (uint(il) % 64)
	in = im | il
	bF = dH * in * 6
	i2 = base.B2i32(uint64(bF) < uint64(int64(uint64(aA)>>(uint(L)%64))))
	if uint64(bF) < uint64(int64(uint64(aA)>>(uint(L)%64))) {
		goto c4
	}
	dI = im
c5:
	io = 1
	ip = dI << (uint(io) % 64)
	iq = ip | io
	bG = dI * iq * 6
	ir = -1
	bH = L - 3
	is = 0
	if uint64(bF) < uint64(int64(uint64(aA)>>(uint(L)%64))) {
		goto c6
	}
	it = is
c7:
	bI = it + aA
	i3 = base.B2i32(uint64(bG) < uint64(int64(uint64(bI)>>(uint(bH)%64))))
	if uint64(bG) < uint64(int64(uint64(bI)>>(uint(bH)%64))) {
		goto c8
	}
	iu = is
c9:
	if uint64(bG) < uint64(int64(uint64(bI)>>(uint(bH)%64))) {
		goto da
	}
	dJ = ip
db:
	if 5 < L {
		L = L - 6
		dH = dJ
		aA = iu + bI
		goto c3
	}
	og = base.I64_div_u_s(int64(uint64(dJ*2064801792)>>18)-1229455, int64(181704))
	goto l
bX:
	ek = 131072
	goto bY
bZ:
	hN = 19
	goto b0
b1:
	el = 65536
	goto b2
b3:
	hO = 19
	goto b4
b5:
	em = 32768
	goto b6
b7:
	hP = 19
	goto b8
b9:
	en = 16384
	goto ca
cb:
	hR = 19
	goto cc
cd:
	eo = 8192
	goto ce
cf:
	hT = 19
	goto cg
ch:
	ep = 4096
	goto ci
cj:
	hV = 19
	goto ck
cl:
	eq = 2048
	goto cm
cn:
	hX = 19
	goto co
cp:
	er = 1024
	goto cq
cr:
	hZ = 19
	goto cs
ct:
	es = 512
	goto cu
cv:
	h1 = 19
	goto cw
cx:
	et = 256
	goto cy
cz:
	h3 = 19
	goto cA
cB:
	eu = 128
	goto cC
cD:
	h5 = 19
	goto cE
cF:
	ev = 64
	goto cG
cH:
	h7 = 19
	goto cI
cJ:
	ew = 32
	goto cK
cL:
	h9 = 19
	goto cM
cN:
	ex = 16
	goto cO
cP:
	ib = 19
	goto cQ
cR:
	ey = 8
	goto cS
cT:
	id = 19
	goto cU
cV:
	ez = 4
	goto cW
cX:
	ig = 19
	goto cY
cZ:
	eA = 2
	goto c0
c1:
	ii = 19
	goto c2
c4:
	dI = in
	goto c5
c6:
	it = (bF ^ ir) << (uint(L) % 64)
	goto c7
c8:
	iu = (bG ^ ir) << (uint(bH) % 64)
	goto c9
da:
	dJ = iq
	goto db
aI:
	i5 = Fn16357(m, eB, eC)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eD = i5
	goto aJ
m:
	x = 0
	if p <= 2047 {
		goto dc
	}
	jf = Fn14439(m, G)
	a = m.M
	if jf == 0 {
		goto dd
	}
	jg = Fn14425(m, G, 23346280)
	a = m.M
	eF = base.B2i32(0 < jg)
de:
	if eF == 0 {
		goto df
	}
	Fn14384(m, b)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	aD = Fn14386(m, b)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	R = Fn14386(m, b)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	O = Fn14386(m, b)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if aD == 0 {
		v = x
		goto d
	}
	if R == 0 {
		v = x
		goto d
	}
	if O == 0 {
		v = x
		goto d
	}
	jo = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = jo | 4
	jp = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = jp | 4
	eH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eH == 0 {
		goto dg
	}
	b5 = eH
dh:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if jr == 0 {
		goto di
	}
	if b5 != 0 {
		b6 = b5
		goto L
	}
	v = x
d:
	Fn14413(m, R)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	Fn14413(m, O)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	Fn14413(m, aD)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if v == 0 {
		goto dj
	}
dk:
	if b != 0 {
		goto dl
	}
M:
	ce = v
N:
	if ce == 0 {
		aS = N
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ak != 0 {
		goto dm
	}
	eX = 0
dn:
	if eX == 0 {
		goto do
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cf != 0 {
		goto dp
	}
	aG = 1
dq:
	jY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cf != jY {
		aH = aG
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if eZ < al {
		aH = aG
		goto f
	}
	if cf != 0 {
		goto dr
	}
	e0 = -1
ds:
	if al < eZ {
		goto P
	}
	if al <= 0 {
		goto dt
	}
	e1 = al<<2 - 4
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cg = e1 + jZ
	ch = j0 + e1
	e2 = al + 1
du:
	e3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(e4) < uint32(e3) {
		aH = aG
		goto f
	}
	if uint32(e3) < uint32(e4) {
		goto P
	}
	e5 = 4
	e6 = e2 - 1
	if 2 <= e6 {
		cg = cg - e5
		ch = ch - e5
		e2 = e6
		goto du
	}
	aI = 0
n:
	if aI < 0 {
		goto dv
	}
dw:
	e7 = Fn16504(m, c, p, G, b)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if e7 < 0 {
		aS = N
		goto O
	}
	if e7 == 0 {
		goto m
	}
	Fn14384(m, b)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	H = Fn14386(m, b)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	z = Fn14386(m, b)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if z == 0 {
		goto dx
	}
	kd = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = kd | 4
	ke = Fn14415(m, z, 2)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke == 0 {
		goto g
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ki = Fn14397(m, H, z, kg, kh, b)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki == 0 {
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	km = Fn14397(m, H, H, kk, kl, b)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km == 0 {
		goto g
	}
	if H != 0 {
		goto dy
	}
	fg = 0
dz:
	if fg == 0 {
		goto dA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cp != 0 {
		goto dB
	}
	aL = 1
dC:
	ko = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cp != ko {
		aM = aL
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fi < am {
		aM = aL
		goto h
	}
	if cp != 0 {
		goto dD
	}
	fj = -1
dE:
	if am < fi {
		goto Q
	}
	if am <= 0 {
		goto dF
	}
	fk = am<<2 - 4
	kp = *(*int32)(unsafe.Add(a, uint32(z)))
	kq = *(*int32)(unsafe.Add(a, uint32(H)))
	cq = fk + kp
	cr = kq + fk
	fl = am + 1
dG:
	fm = *(*int32)(unsafe.Add(a, uint32(cq)))
	fn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(fn) < uint32(fm) {
		aM = aL
		goto h
	}
	if uint32(fm) < uint32(fn) {
		goto Q
	}
	fo = 4
	fp = fl - 1
	if 2 <= fp {
		cq = cq - fo
		cr = cr - fo
		fl = fp
		goto dG
	}
	aN = 0
o:
	if aN != 0 {
		goto g
	}
	if b != 0 {
		goto dH
	}
R:
	cG = 1
S:
	aS = cG
O:
	if r != 0 {
		fH = aS
		goto aL
	}
	cH = aS
	cI = G
	goto C
aK:
	cH = N
	cI = 0
	goto C
dc:
	Fn15026(m)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	Fn15027(m, 8981275, 97, 8546649)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	eE = 0
	Fn15028(m, 4, 120, eE, eE)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	ce = 0
	goto N
dd:
	eF = 0
	goto de
df:
	Fn15026(m)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	Fn15027(m, 8981275, 103, 8546649)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eG = 0
	Fn15028(m, 4, 178, eG, eG)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	ce = 0
	goto N
dg:
	eI = Fn14408(m)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eI
	b5 = eI
	goto dh
L:
	jt = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = jt | 4
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ju = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	*(*int32)(unsafe.Add(a, uint32(eL)+16)) = ju | 4
	jv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jw = Fn16500(m, jv, R, p, G, b, q, iC)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw == 0 {
		v = x
		goto d
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jz = Fn16500(m, jy, O, p, G, b, q, dO)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz == 0 {
		v = x
		goto d
	}
dI:
	eM = Fn16503(m, aD, R, O, p)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if eM < 0 {
		v = x
		goto d
	}
	if eM == 0 {
		goto T
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eN = Fn16503(m, aD, jC, jD, p)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if eN < 0 {
		v = x
		goto d
	}
	if eN == 0 {
		goto T
	}
	eO = 1
	jF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = jF + eO
	v = eO
	goto d
di:
	eJ = Fn14408(m)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eK == 0 {
		v = x
		goto d
	}
	if eJ == 0 {
		v = x
		goto d
	}
	b6 = eK
	goto L
dJ:
	v = x
	goto d
T:
	jG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jH = Fn16500(m, jG, O, p, G, b, q, dO)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if jH != 0 {
		goto dI
	}
	goto dJ
dj:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn14404(m, jM)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn14404(m, jO)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto dk
dl:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if eP != 0 {
		goto dK
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eQ = jQ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eQ
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(jR+eQ<<2)))
	if uint32(b7) <= uint32(aE) {
		goto U
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = b7 - aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eR - aF
	b8 = 1
	b9 = (eR - b8) & 15
	if aF&b8 == 0 {
		ca = aF
		cb = b9
		goto V
	}
	eS = 1
	eT = aF - eS
	if b9 != 0 {
		ca = eT
		cb = b9 - eS
		goto V
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jT
	ca = eT
	cb = 15
V:
	if b7 == aE+b8 {
		goto U
	}
	cc = cb
	eU = ca
dL:
	if cc == 0 {
		goto dM
	}
	cd = cc - 1
dN:
	if cd != 0 {
		goto dO
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jX
	eV = 15
dP:
	eW = eU - 2
	if eW != 0 {
		cc = eV
		eU = eW
		goto dL
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	goto M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eP - 1
	goto M
dM:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jV
	cd = 15
	goto dN
dO:
	eV = cd - 1
	goto dP
dm:
	eX = aj
	goto dn
do:
	if aj != 0 {
		goto dQ
	}
	eY = base.B2i32(ak != 0)
dR:
	aI = eY
	goto n
dQ:
	eY = -1
	goto dR
dp:
	aG = -1
	goto dq
f:
	aI = aH
	goto n
dr:
	e0 = 1
	goto ds
P:
	aH = e0
	goto f
dt:
	aI = 0
	goto n
dv:
	oh = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = base.I64_rotl(oh, int64(32))
	goto dw
dx:
	if b != 0 {
		goto dS
	}
W:
	cG = 0
	goto S
dS:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e8 != 0 {
		goto dT
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e9 = j5 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e9
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(j6+e9<<2)))
	if uint32(ci) <= uint32(aJ) {
		goto X
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = ci - aJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fa - aK
	cj = 1
	ck = (fa - cj) & 15
	if aK&cj == 0 {
		cl = aK
		cm = ck
		goto Y
	}
	fb = 1
	fc = aK - fb
	if ck != 0 {
		cl = fc
		cm = ck - fb
		goto Y
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j8
	cl = fc
	cm = 15
Y:
	if ci == aJ+cj {
		goto X
	}
	cn = cm
	fd = cl
dU:
	if cn == 0 {
		goto dV
	}
	co = cn - 1
dW:
	if co != 0 {
		goto dX
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kc
	fe = 15
dY:
	ff = fd - 2
	if ff != 0 {
		cn = fe
		fd = ff
		goto dU
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	goto W
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e8 - 1
	goto W
dV:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ka
	co = 15
	goto dW
dX:
	fe = co - 1
	goto dY
g:
	Fn15026(m)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	Fn15027(m, 8981275, 470, 8444992)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	fy = 0
	Fn15028(m, 4, 177, fy, fy)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if b != 0 {
		goto dZ
	}
Z:
	cG = 0
	goto S
dy:
	fg = z
	goto dz
dA:
	if z != 0 {
		goto d0
	}
	fh = base.B2i32(H != 0)
d1:
	aN = fh
	goto o
d0:
	fh = -1
	goto d1
dB:
	aL = -1
	goto dC
h:
	aN = aM
	goto o
dD:
	fj = 1
	goto dE
Q:
	aM = fj
	goto h
dF:
	aN = 0
	goto o
dH:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fq != 0 {
		goto d2
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fr = kr - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ks+fr<<2)))
	if uint32(cs) <= uint32(aO) {
		goto aa
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = cs - aO
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs - aP
	ct = 1
	cu = (fs - ct) & 15
	if aP&ct == 0 {
		cv = aP
		cw = cu
		goto ab
	}
	ft = 1
	fu = aP - ft
	if cu != 0 {
		cv = fu
		cw = cu - ft
		goto ab
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ku
	cv = fu
	cw = 15
ab:
	if cs == aO+ct {
		goto aa
	}
	cx = cw
	fv = cv
d3:
	if cx == 0 {
		goto d4
	}
	cy = cx - 1
d5:
	if cy != 0 {
		goto d6
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ky
	fw = 15
d7:
	fx = fv - 2
	if fx != 0 {
		cx = fw
		fv = fx
		goto d3
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	goto R
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fq - 1
	goto R
d4:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kw
	cy = 15
	goto d5
d6:
	fw = cy - 1
	goto d7
dZ:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fz != 0 {
		goto d8
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fA = kC - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fA
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(kD+fA<<2)))
	if uint32(cz) <= uint32(aQ) {
		goto ac
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = cz - aQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fB - aR
	cA = 1
	cB = (fB - cA) & 15
	if aR&cA == 0 {
		cC = aR
		cD = cB
		goto ad
	}
	fC = 1
	fD = aR - fC
	if cB != 0 {
		cC = fD
		cD = cB - fC
		goto ad
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kF
	cC = fD
	cD = 15
ad:
	if cz == aQ+cA {
		goto ac
	}
	cE = cD
	fE = cC
d9:
	if cE == 0 {
		goto ea
	}
	cF = cE - 1
eb:
	if cF != 0 {
		goto ec
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kJ
	fF = 15
ed:
	fG = fE - 2
	if fG != 0 {
		cE = fF
		fE = fG
		goto d9
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	goto Z
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz - 1
	goto Z
ea:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kH
	cF = 15
	goto eb
ec:
	fF = cF - 1
	goto ed
be:
	Fn15026(m)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	Fn15027(m, 8981306, 290, 8687835)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	cK = 0
	Fn15028(m, 4, 120, cK, cK)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	E = cK
	goto e
bc:
	fI = 0
	goto bd
a9:
	fJ = 0
	goto ba
a4:
	cM = 2
	goto J
a5:
	cM = 3
	goto J
a6:
	fK = 4
	goto a7
aN:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 10386
	goto aO
aP:
	E = 0
	goto e
E:
	h = y
	f = F
	i = t
	j = cO
	k = 0
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10386
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10386
	goto aT
aU:
	h = y
	f = 0
	i = t
	j = cO
	k = d
	goto b
aV:
	U = fM
	V = ai
ee:
	*(*int32)(unsafe.Add(a, uint32(V))) = T + base.B2i32(U < an)
	*(*int32)(unsafe.Add(a, uint32(V+12))) = T + base.B2i32(U+3 < an)
	*(*int32)(unsafe.Add(a, uint32(V+8))) = T + base.B2i32(U+2 < an)
	fN = 4
	*(*int32)(unsafe.Add(a, uint32(V+fN))) = T + base.B2i32(U+1 < an)
	cP = U + fN
	if cP != o&-4 {
		U = cP
		V = V + 16
		goto ee
	}
	if fL == 0 {
		goto aY
	}
	cQ = cP
	goto aW
aZ:
	fR = Fn14407(m)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fR
	if fR == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	goto a0
F:
	lc = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = lc | 4
	ld = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ld != 0 {
		goto ef
	}
	fT = Fn14407(m)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fT
	if fT == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
ef:
	I = c + 28
	fU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fU != 0 {
		cW = fU
		goto ae
	}
	cV = Fn14408(m)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		cW = cV
		goto ae
	}
	h = y
	f = g
	i = t
	j = n
	k = d
	goto b
ae:
	lg = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = lg | 4
	J = c + 32
	fV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fV != 0 {
		cY = fV
		goto af
	}
	cX = Fn14408(m)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		cY = cX
		goto af
	}
	h = y
	f = g
	i = t
	j = n
	k = d
	goto b
af:
	li = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = li | 4
	fW = 0
	if o != 2 {
		goto eg
	}
	w = fW
	f2 = fW
eh:
	lA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lB = Fn14411(m, lA, r)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	f3 = N
	C = 0
	s = t
	c0 = f2
	f4 = F
ei:
	switch C {
	case 0:
		c2 = I
		aW = c0
		goto ag
	case 1:
		goto ej
	default:
	}
	c1 = C - 2
	aV = 0
	if w == aV {
		ao = aV
		goto p
	}
	if c1 < 0 {
		ao = aV
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(w)))
	if lD <= c1 {
		ao = aV
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE+c1<<2)))
	ao = lF
p:
	c2 = ao
	aW = ao
ag:
	u = *(*int32)(unsafe.Add(a, uint32(c2)))
	lG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = lG | 4
	c3 = *(*int32)(unsafe.Add(a, uint32(ai+C<<2)))
	c4 = c3 + f4
	c5 = 0
	c6 = f3
	c7 = c5
	f5 = c5
ek:
	f6 = c7 + c3
	c8 = 0
	lH = Fn15224(m, u, f6, c8, c8, c8, q, g)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if lH == 0 {
		goto c
	}
	W = c6
	ap = c7
	aX = f5
	f7 = f6
el:
	if C <= c5 {
		goto ah
	}
	aq = 0
ai:
	switch aq {
	case 0:
		da = I
		goto aj
	case 1:
		goto em
	default:
	}
	c9 = aq - 2
	aY = 0
	if w == aY {
		aZ = aY
		goto q
	}
	if c9 < 0 {
		aZ = aY
		goto q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if lJ <= c9 {
		aZ = aY
		goto q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(lK+c9<<2)))
	aZ = lL
q:
	da = aZ
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(da)))
	if ar != 0 {
		goto en
	}
	f8 = 0
eo:
	if f8 == 0 {
		goto ep
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if db != 0 {
		goto eq
	}
	a0 = 1
er:
	lM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if db != lM {
		a1 = a0
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if ga < as {
		a1 = a0
		goto i
	}
	if db != 0 {
		goto es
	}
	gb = -1
et:
	if as < ga {
		goto ak
	}
	if as <= 0 {
		goto eu
	}
	gc = as<<2 - 4
	lN = *(*int32)(unsafe.Add(a, uint32(u)))
	lO = *(*int32)(unsafe.Add(a, uint32(ar)))
	dc = gc + lN
	dd = lO + gc
	gd = as + 1
ev:
	ge = *(*int32)(unsafe.Add(a, uint32(dc)))
	gf = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(gf) < uint32(ge) {
		a1 = a0
		goto i
	}
	if uint32(ge) < uint32(gf) {
		goto ak
	}
	gg = 4
	gh = gd - 1
	if 2 <= gh {
		dc = dc - gg
		dd = dd - gg
		gd = gh
		goto ev
	}
	a2 = 0
r:
	if a2 != 0 {
		goto ew
	}
	a3 = 0
	lP = Fn15224(m, u, f7, a3, a3, a3, q, g)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if lP != 0 {
		aq = a3
		goto ai
	}
c:
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = Fn16512(m, o-2)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if K != 0 {
		goto ex
	}
ey:
	if K != 0 {
		goto ez
	}
eA:
	if K == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aT != 0 {
		goto eB
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = K
	fX = o - 2
eD:
	B = Fn15906(m, 20, 8980201, 36)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if B != 0 {
		goto eE
	}
eF:
	aU = 0
eG:
	if aU == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	ly = Fn16524(m, K, aU)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	f1 = fX - 1
	if f1 != 0 {
		fX = f1
		goto eD
	}
	w = K
	f2 = aU
	goto eh
ex:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 10389
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 10387
	goto eA
eB:
	if aT != 0 {
		goto eH
	}
eI:
	Fn16527(m, aT, 10388)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto eC
eH:
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = 10387
	goto eI
eE:
	cZ = Fn14408(m)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ == 0 {
		goto s
	}
	fY = Fn14408(m)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = fY
	if fY == 0 {
		goto s
	}
	fZ = Fn14408(m)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fZ
	if fZ == 0 {
		goto s
	}
	f0 = Fn14408(m)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f0
	if f0 != 0 {
		aU = B
		goto eG
	}
s:
	Fn14406(m, cZ)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn14406(m, lr)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn14406(m, lt)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn14406(m, lv)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	Fn15908(m, B, 8980201, 54)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto eF
eJ:
	D = -1
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au != 0 {
		goto eK
	}
	gu = 0
eL:
	if gu == 0 {
		goto eM
	}
	di = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if di != 0 {
		goto eN
	}
	a7 = 1
eO:
	mI = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if di != mI {
		a8 = a7
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if gw < av {
		a8 = a7
		goto j
	}
	if di != 0 {
		goto eP
	}
	gx = -1
eQ:
	if av < gw {
		goto al
	}
	if av <= 0 {
		goto eR
	}
	gy = av<<2 - 4
	mJ = *(*int32)(unsafe.Add(a, uint32(at)))
	mK = *(*int32)(unsafe.Add(a, uint32(au)))
	dj = gy + mJ
	dk = mK + gy
	gz = av + 1
eS:
	gA = *(*int32)(unsafe.Add(a, uint32(dj)))
	gB = *(*int32)(unsafe.Add(a, uint32(dk)))
	if uint32(gB) < uint32(gA) {
		a8 = a7
		goto j
	}
	if uint32(gA) < uint32(gB) {
		goto al
	}
	gC = 4
	gD = gz - 1
	if 2 <= gD {
		dj = dj - gC
		dk = dk - gC
		gz = gD
		goto eS
	}
	a9 = 0
t:
	if a9 < 0 {
		goto eT
	}
eU:
	mR = *(*int32)(unsafe.Add(a, uint32(I)))
	mS = Fn14450(m, P, mR, 23346280)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(J)))
	mV = Fn14450(m, A, mU, 23346280)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	if mV == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	mX = Fn14480(m, S, P, A, g)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if mX == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	if o != 2 {
		goto eV
	}
eW:
	m9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = m9 | 4
	na = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nc = Fn14463(m, na, nb, S, g)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if nc == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	ne = Fn16443(m, c, e, l, d)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ne == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	Q = 0
	if e == Q {
		dm = Q
		goto am
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc <= Q {
		dm = Q
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = gN + 0
	ng = *(*int32)(unsafe.Add(a, uint32(gO)))
	if bc-1 != Q {
		goto eX
	}
	gR = bc
	gS = Q
eY:
	*(*int32)(unsafe.Add(a, uint32(e))) = gS
	nh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(nh != 0) | base.B2i32(gR < 3)
	dm = ng
am:
	Fn14404(m, dm)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	Z = 0
	if e == Z {
		dn = Z
		goto an
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd <= Z {
		dn = Z
		goto an
	}
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = gT + 0
	nj = *(*int32)(unsafe.Add(a, uint32(gU)))
	if bd-1 != Z {
		goto eZ
	}
	gX = bd
	gY = Z
e0:
	*(*int32)(unsafe.Add(a, uint32(e))) = gY
	nk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(nk != 0) | base.B2i32(gX < 3)
	dn = nj
an:
	Fn14404(m, dn)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	aa = 0
	if l == aa {
		do = aa
		goto ao
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be <= aa {
		do = aa
		goto ao
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g0 = gZ + 0
	nm = *(*int32)(unsafe.Add(a, uint32(g0)))
	if be-1 != aa {
		goto e1
	}
	g3 = be
	g4 = aa
e2:
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	nn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.B2i32(nn != 0) | base.B2i32(g3 < 3)
	do = nm
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = do
	ab = 0
	if l == ab {
		dp = ab
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf <= ab {
		dp = ab
		goto ap
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g6 = g5 + 0
	no = *(*int32)(unsafe.Add(a, uint32(g6)))
	if bf-1 != ab {
		goto e3
	}
	g9 = bf
	ha = ab
e4:
	*(*int32)(unsafe.Add(a, uint32(l))) = ha
	np = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.B2i32(np != 0) | base.B2i32(g9 < 3)
	dp = no
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dp
	ac = 0
	if d == ac {
		dq = ac
		goto aq
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg <= ac {
		dq = ac
		goto aq
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = hb + 0
	nq = *(*int32)(unsafe.Add(a, uint32(hc)))
	if bg-1 != ac {
		goto e5
	}
	hf = bg
	hg = ac
e6:
	*(*int32)(unsafe.Add(a, uint32(d))) = hg
	nr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(nr != 0) | base.B2i32(hf < 3)
	dq = nq
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dq
	if o == 2 {
		goto e7
	}
	hh = 3
	if o <= hh {
		goto e8
	}
	hi = o
e9:
	ax = 0
fa:
	bh = 0
	if w == bh {
		ad = bh
		goto u
	}
	if ax < 0 {
		ad = bh
		goto u
	}
	ns = *(*int32)(unsafe.Add(a, uint32(w)))
	if ns <= ax {
		ad = bh
		goto u
	}
	nt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(nt+ax<<2)))
	ad = nu
u:
	ae = 0
	if e == ae {
		bj = ae
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi <= ae {
		bj = ae
		goto ar
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hk = hj + 0
	nv = *(*int32)(unsafe.Add(a, uint32(hk)))
	if bi-1 != ae {
		goto fb
	}
	hn = bi
	ho = ae
fc:
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	nw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(nw != 0) | base.B2i32(hn < 3)
	bj = nv
ar:
	nx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ny = Fn14411(m, nx, bj)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	Fn14404(m, bj)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	af = 0
	if l == af {
		bl = af
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk <= af {
		bl = af
		goto as
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hq = hp + 0
	nB = *(*int32)(unsafe.Add(a, uint32(hq)))
	if bk-1 != af {
		goto fd
	}
	ht = bk
	hu = af
fe:
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	nC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.B2i32(nC != 0) | base.B2i32(ht < 3)
	bl = nB
as:
	nD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nE = Fn14411(m, nD, bl)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	Fn14404(m, bl)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	hv = 1
	if nE == 0 {
		h = D
		f = g
		i = e
		j = hv
		k = d
		goto b
	}
	ag = 0
	if d == ag {
		bn = ag
		goto at
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm <= ag {
		bn = ag
		goto at
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hx = hw + 0
	nH = *(*int32)(unsafe.Add(a, uint32(hx)))
	if bm-1 != ag {
		goto ff
	}
	hA = bm
	hB = ag
fg:
	*(*int32)(unsafe.Add(a, uint32(d))) = hB
	nI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(nI != 0) | base.B2i32(hA < 3)
	bn = nH
at:
	nJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	nK = Fn14411(m, nJ, bn)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	Fn14404(m, bn)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if nK == 0 {
		h = D
		f = g
		i = e
		j = hv
		k = d
		goto b
	}
	hC = ax + 1
	if hi-2 != hC {
		ax = hC
		goto fa
	}
	h = 1
	f = g
	i = e
	j = 0
	k = d
	goto b
ej:
	c2 = J
	aW = c0
	goto ag
v:
	gt = dg + 1
	if gt < o {
		f3 = df
		C = gt
		s = e
		c0 = aW
		f4 = dh
		goto ei
	}
	goto eJ
fh:
	if 2 <= C {
		goto fi
	}
fj:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mA = Fn14411(m, mz, P)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA == 0 {
		goto c
	}
	mC = Fn15223(m, q, 3, C)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if mC == 0 {
		goto c
	}
	gr = Fn14410(m, u)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if gr == 0 {
		goto c
	}
	if s == 0 {
		goto fk
	}
	mF = *(*int32)(unsafe.Add(a, uint32(s)))
	gs = mF
fl:
	mG = Fn16519(m, s, gr, gs)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG == 0 {
		goto c
	}
	df = W
	dg = C
	e = s
	dh = c4
	goto v
fm:
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
ah:
	lR = Fn14450(m, A, u, 23346280)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		goto c
	}
	lT = Fn15030(m)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = lV | 4
	lW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lX = Fn14463(m, P, A, lW, g)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		goto fn
	}
	switch C {
	case 0:
		goto fo
	case 1:
		goto fp
	default:
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = Fn14480(m, P, mc, u, g)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if md == 0 {
		goto c
	}
fq:
	ml = Fn14488(m, A, P, c4-4)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml == 0 {
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 1 < gm {
		goto fr
	}
	if gm != 1 {
		goto fs
	}
	mn = *(*int32)(unsafe.Add(a, uint32(A)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	a4 = mo
au:
	if 4294967288 < uint32(a4-16) {
		goto fh
	}
	mp = Fn15223(m, q, 2, W)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp == 0 {
		goto ft
	}
	gn = W + 1
	if base.B2i32(o < 5) == 0 {
		goto fu
	}
	if aX != 4 {
		a6 = ap
		goto w
	}
	if s != 0 {
		goto fv
	}
fw:
	Fn16527(m, s, 10382)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	gp = -1
	a5 = Fn16511(m)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if a5 != 0 {
		goto fx
	}
fy:
	if a5 != 0 {
		goto fz
	}
	h = gp
	f = g
	i = 0
	j = n
	k = d
	goto b
em:
	da = J
	goto aj
en:
	f8 = u
	goto eo
ep:
	if u != 0 {
		goto fA
	}
	f9 = base.B2i32(ar != 0)
fB:
	a2 = f9
	goto r
fA:
	f9 = -1
	goto fB
eq:
	a0 = -1
	goto er
i:
	a2 = a1
	goto r
es:
	gb = 1
	goto et
ak:
	a1 = gb
	goto i
eu:
	a2 = 0
	goto r
ew:
	gi = aq + 1
	if gi == C {
		goto ah
	}
	aq = gi
	goto ai
fn:
	lZ = Fn15019(m)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	if lZ != 25165932 {
		goto c
	}
	l4 = Fn15031(m)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	l6 = Fn15223(m, q, 2, W)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	if l6 != 0 {
		c6 = W + 1
		c7 = ap
		f5 = aX
		goto ek
	}
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
fo:
	mf = Fn15223(m, q, 3, 0)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf == 0 {
		goto c
	}
	gj = Fn14410(m, u)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if gj == 0 {
		goto c
	}
	gk = 0
	if s == gk {
		goto fC
	}
	mi = *(*int32)(unsafe.Add(a, uint32(s)))
	gl = mi
fD:
	mj = Fn16519(m, s, gj, gl)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj == 0 {
		goto c
	}
	df = c6
	dg = gk
	e = s
	dh = c4
	goto v
fp:
	l8 = *(*int32)(unsafe.Add(a, uint32(I)))
	l9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ma = Fn14480(m, P, l8, l9, g)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma == 0 {
		goto c
	}
	goto fq
fC:
	gl = -1
	goto fD
fr:
	a4 = -1
	goto au
fs:
	a4 = 0
	goto au
ft:
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
w:
	gq = a6 + c3
	de = 0
	mt = Fn15224(m, u, gq, de, de, de, q, g)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if mt != 0 {
		W = gn
		ap = a6
		aX = aX + 1
		f7 = gq
		goto el
	}
	goto fm
fE:
	a6 = ap - 1
	goto w
fu:
	if 8 < uint32(a4) {
		goto fE
	}
	a6 = ap + 1
	goto w
fv:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 10386
	goto fw
fx:
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = 10386
	goto fy
fz:
	df = gn
	dg = gp
	e = a5
	dh = 0
	goto v
fi:
	mv = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = Fn14411(m, mv, mw)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	if mx == 0 {
		goto c
	}
	goto fj
fk:
	gs = -1
	goto fl
eK:
	gu = at
	goto eL
eM:
	if at != 0 {
		goto fF
	}
	gv = base.B2i32(au != 0)
fG:
	a9 = gv
	goto t
fF:
	gv = -1
	goto fG
eN:
	a7 = -1
	goto eO
j:
	a9 = a8
	goto t
eP:
	gx = 1
	goto eQ
al:
	a8 = gx
	goto j
eR:
	a9 = 0
	goto t
eT:
	mL = *(*int32)(unsafe.Add(a, uint32(I)))
	mM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = mM
	*(*int32)(unsafe.Add(a, uint32(J))) = mL
	X = 0
	if e == X {
		dl = X
		goto av
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba <= X {
		dl = X
		goto av
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = gE + 0
	mN = *(*int32)(unsafe.Add(a, uint32(gF)))
	if ba-1 != X {
		goto fH
	}
	gI = ba
	gJ = X
fI:
	*(*int32)(unsafe.Add(a, uint32(e))) = gJ
	mO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(mO != 0) | base.B2i32(gI < 3)
	dl = mN
av:
	mP = Fn16519(m, e, dl, 1)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if mP == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	goto eU
fH:
	gG = (ba + -1) << 2
	if gG != 0 {
		goto fJ
	}
fK:
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	gI = gH
	gJ = gH - 1
	goto fI
fJ:
	base.MemoryCopy(m, gF, gE+4, gG)
	goto fK
eV:
	gK = 3
	if o <= gK {
		goto fL
	}
	gL = o
fM:
	aw = 0
fN:
	bb = 0
	if w == bb {
		Y = bb
		goto x
	}
	if aw < 0 {
		Y = bb
		goto x
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if mZ <= aw {
		Y = bb
		goto x
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0+aw<<2)))
	Y = m1
x:
	m2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m4 = Fn14450(m, m2, m3, 23346280)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if m4 == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m7 = Fn14480(m, S, S, m6, g)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m7 == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	gM = aw + 1
	if gL-2 != gM {
		aw = gM
		goto fN
	}
	goto eW
fL:
	gL = gK
	goto fM
eX:
	gP = (bc + -1) << 2
	if gP != 0 {
		goto fO
	}
fP:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	gR = gQ
	gS = gQ - 1
	goto eY
fO:
	base.MemoryCopy(m, gO, gN+4, gP)
	goto fP
eZ:
	gV = (bd + -1) << 2
	if gV != 0 {
		goto fQ
	}
fR:
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	gX = gW
	gY = gW - 1
	goto e0
fQ:
	base.MemoryCopy(m, gU, gT+4, gV)
	goto fR
e1:
	g1 = (be + -1) << 2
	if g1 != 0 {
		goto fS
	}
fT:
	g2 = *(*int32)(unsafe.Add(a, uint32(l)))
	g3 = g2
	g4 = g2 - 1
	goto e2
fS:
	base.MemoryCopy(m, g0, gZ+4, g1)
	goto fT
e3:
	g7 = (bf + -1) << 2
	if g7 != 0 {
		goto fU
	}
fV:
	g8 = *(*int32)(unsafe.Add(a, uint32(l)))
	g9 = g8
	ha = g8 - 1
	goto e4
fU:
	base.MemoryCopy(m, g6, g5+4, g7)
	goto fV
e5:
	hd = (bg + -1) << 2
	if hd != 0 {
		goto fW
	}
fX:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	hf = he
	hg = he - 1
	goto e6
fW:
	base.MemoryCopy(m, hc, hb+4, hd)
	goto fX
e7:
	h = 1
	f = g
	i = e
	j = Q
	k = d
	goto b
e8:
	hi = hh
	goto e9
fb:
	hl = (bi + -1) << 2
	if hl != 0 {
		goto fY
	}
fZ:
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	hn = hm
	ho = hm - 1
	goto fc
fY:
	base.MemoryCopy(m, hk, hj+4, hl)
	goto fZ
fd:
	hr = (bk + -1) << 2
	if hr != 0 {
		goto f0
	}
f1:
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	ht = hs
	hu = hs - 1
	goto fe
f0:
	base.MemoryCopy(m, hq, hp+4, hr)
	goto f1
ff:
	hy = (bm + -1) << 2
	if hy != 0 {
		goto f2
	}
f3:
	hz = *(*int32)(unsafe.Add(a, uint32(d)))
	hA = hz
	hB = hz - 1
	goto fg
f2:
	base.MemoryCopy(m, hx, hw+4, hy)
	goto f3
a1:
	Fn15026(m)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	Fn15027(m, 8981306, 610, 8687835)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	dr = 0
	Fn15028(m, 4, 524291, dr, dr)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	hD = dr
	goto a2
a3:
	hE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if hE != 0 {
		goto f4
	}
	nT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hF = nT - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = hF
	ds = *(*int32)(unsafe.Add(a, uint32(f)+32))
	nU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(nU+hF<<2)))
	if uint32(ds) <= uint32(bo) {
		goto aw
	}
	hG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = ds - bo
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hG - bp
	dt = 1
	du = (hG - dt) & 15
	if bp&dt == 0 {
		dv = bp
		dw = du
		goto ax
	}
	hH = 1
	hI = bp - hH
	if du != 0 {
		dv = hI
		dw = du - hH
		goto ax
	}
	nV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+320))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nW
	dv = hI
	dw = 15
ax:
	if ds == bo+dt {
		goto aw
	}
	dx = dw
	hJ = dv
f5:
	if dx == 0 {
		goto f6
	}
	dy = dx - 1
f7:
	if dy != 0 {
		goto f8
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+320))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n0
	hK = 15
f9:
	hL = hJ - 2
	if hL != 0 {
		dx = hK
		hJ = hL
		goto f5
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	goto G
f4:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = hE - 1
	goto G
f6:
	nX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+320))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nY
	dy = 15
	goto f7
f8:
	hK = dy - 1
	goto f9
}
func Fn21435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21360(m, l1, b4, 8489300)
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
	ay = Fn21372(m, aa, l1, l2)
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
	Fn21514(m, l1, 8682116, x)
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
	Fn21519(m, l1, l0, 8430972, c+80)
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
	s = Fn22131(m, l0, l1, dJ)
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
	Fn21519(m, l1, l0, 8390157, 0)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[58]))
	o = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, 1, 12)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if o == 0 {
		goto ab
	}
	Fn21755(m, o, ak)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bs = o + 4
	Fn21755(m, bs, T)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+9)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(dX)
	bt = Fn21369(m, V+12, 25520892, o)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if bt == 0 {
		goto ac
	}
	Fn21754(m, o)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn21754(m, bs)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn21519(m, l1, l0, 8599937, 0)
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
	Fn21519(m, l1, l0, 8821385, c)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
n:
	Fn21361(m, v, l1)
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
	Fn21514(m, l1, 9045759, 0)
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
	cm = *(*int32)(unsafe.Add(a, _consts[58]))
	d = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, 1, 96)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if d != 0 {
		goto av
	}
	cB = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn21519(m, l1, l0, 8430748, c+112)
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
	aQ = 9357320
aD:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aQ
	Fn21514(m, l1, 8558389, k)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aS = 0
	aT = 1
aE:
	ct = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ct].(func(*base.Module, int32))(m, aS)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	Fn21420(m, d, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn21755(m, d+32, ab)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn21755(m, d+36, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(P)
	Fn21755(m, d+40, j)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fv
	*(*uint8)(unsafe.Add(a, uint32(d)+81)) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 25769803777
	aR = Fn21369(m, k+12, 25520456, d)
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
	aN = 23798864
aJ:
	aO = aN
	goto D
az:
	if j != 0 {
		goto aK
	}
	aM = 23798848
aL:
	aO = aM
	goto D
aK:
	aM = 23798856
	goto aL
aI:
	aN = 23798872
	goto aJ
aC:
	aQ = 8390102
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
	Fn21519(m, l1, l0, 8960876, c+144)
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
	aY = 8674893
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aY
	Fn21519(m, l1, l0, 8430814, c+128)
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
	aY = 8390224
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
	c5 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn21755(m, ai, D)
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
	Fn21627(m, ba, c2)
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
	bc = Fn21369(m, x+12, 25520948, f)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bc == 0 {
		goto aW
	}
	Fn21754(m, ai)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn21625(m, ba)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn21339(m, r)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[59]))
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
	dj = Fn22048(m, l1, dg, dh, di, a8, 3)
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
	Fn21519(m, l1, l0, 8960991, c+96)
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
	Fn21519(m, l1, l0, 8960809, c - -64)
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
	Fn21519(m, l1, l0, 8960911, c+48)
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
	er = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bA = Fn21369(m, H+12, 25520512, I)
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
	Fn21519(m, l1, l0, 8599987, 0)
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
	Fn21514(m, l1, 9128048, 0)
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
	Fn21972(m, W)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn21519(m, l1, l0, 8960956, c+32)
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
	aw = Fn22130(m, t+12, l1, eX)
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
	Fn21361(m, t+12, l1)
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
	Fn21519(m, l1, l0, 8674872, 0)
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
	eS = Fn22131(m, l0, l1, eR)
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
	bP = Fn22118(m, bO+4, eU, bN, eZ+272, t+16)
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
	Fn21519(m, l1, l0, 8961024, c+16)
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
func Fn22019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b1, b, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, aP, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, ae, af, G, aQ, ag, c6, aR, c7, c8, aS int32
	var ah, aT, ai, aU, aV, aW, c9, da, h, aX, db, dc, dd, aY, de, i int32
	var aj, df, aZ, a0, a1, a2, a3, a4, H, a5, a6, ak, a7, dg, dh, di int32
	var dj, I, dk, dl, dm, dn, do, e, a8, a9, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, o, ba, y, bb, u, bc, dz, J, K, dA, dB, dC int32
	var bd, dD, dE, dF, be, bf, dG, p, q, al, bg, dH, bh, am, bi, dI int32
	var L, dJ, an, ao, N, dK, bj, O, bk, dL, ap, bl, dM, bm, aq, dN int32
	var z, P, Q, ar, bn, dO, dP, dQ, dR, dS, dT, dU, dV, as, dW, dX int32
	var bo, bp, dY, dZ, r, A, at, au, av, R, B, C, S, d0, bq, d1 int32
	var br, bs, bt, aw, s, T, f, d2, d3, bu, bv, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ax, U, bw, bx, by, bz, ec, bA, ed, t, V, bB, ay int32
	var W, bC, bD, ee, ef, D, bE, X, az, eg, eh, aA, ei, aB, ej, ek int32
	var el, Y, bF, em, en, eo, ep, eq, er, es, et, eu, ev, ew, bG, bH int32
	var ex, ey, j, g, v, ez, eA, d, E, bI, eB, eC, k, aC, eD, eE int32
	var aD, aE, bJ, eF, bK, bL, bM, aF, aG, eG, aH, bN, Z, bO, eH, eI int32
	var bP, eJ, eK, l, aI, eL, eM, aJ, aK, bQ, eN, bR, bS, bT, aL, aM int32
	var eO, aN, bU, aa, bV, bW, eP, eQ, eR, eS, eT, eU, bX, w, eV, eW int32
	var eX, ab, eY, eZ, n, e0, e1, e2, c int32
	var F, bY, aO, bZ, e3, b0, e4, ac, ad int64
	_, _ = eB, eJ
	x = 0
	b1 = m.G0
	b = b1 - 32
	m.G0 = b
	if l0 == x {
		goto O
	}
	if l2 == 0 {
		goto P
	}
	ae = Fn28022(m, l2)
	a = m.M
	if 8000000 < uint32(ae) {
		goto Q
	}
	af = int32(uint32(l3&128) >> 7)
	switch l1 {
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
	case 7:
		goto Y
	case 8:
		goto Z
	case 9:
		goto aa
	case 10:
		goto ab
	default:
		c = 9
	}
b:
	m.G0 = b + 32
	return c
O:
	c = 1
	goto b
P:
	switch l1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8:
		goto ak
	case 9:
	case 10:
		goto al
	default:
		c = 9
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c2 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[c2].(func(*base.Module, int32))(m, c1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	c5 = c4 & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(c5)
	c = 0
	goto b
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cX = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cX].(func(*base.Module, int32))(m, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	c0 = cZ & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(c0)
	c = 0
	goto b
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cU = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cU].(func(*base.Module, int32))(m, cT)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	c = 0
	goto b
ai:
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(aP)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	cS = cR & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(cS)
	c = aP
	goto b
al:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cP = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cP].(func(*base.Module, int32))(m, cO)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	c = 0
	goto b
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cM = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cM].(func(*base.Module, int32))(m, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = 0
	goto b
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cJ = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cJ].(func(*base.Module, int32))(m, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	c = 0
	goto b
af:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn22182(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cG].(func(*base.Module, int32))(m, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = 0
	goto b
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cB].(func(*base.Module, int32))(m, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = 0
	goto b
ad:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cw].(func(*base.Module, int32))(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	cz = cy & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(cz)
	c = 0
	goto b
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[b3].(func(*base.Module, int32))(m, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[b6].(func(*base.Module, int32))(m, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn22182(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cb].(func(*base.Module, int32))(m, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ce = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ce].(func(*base.Module, int32))(m, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ch = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ch].(func(*base.Module, int32))(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ck].(func(*base.Module, int32))(m, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cn = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cn].(func(*base.Module, int32))(m, cm)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cq = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cq].(func(*base.Module, int32))(m, cp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ct = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ct].(func(*base.Module, int32))(m, cs)
	a = m.M
	cu = m.ExcPending
	if cu == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
		c = 0
		goto b
	}
a:
	return 0
Q:
	c = 3
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae*3 + C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if C == 0 {
		goto o
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if d0 == 47 {
		goto o
	}
	bq = Fn22169(m, b, 9216739, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if bq == 0 {
		goto o
	}
	if bq == 100 {
		goto am
	}
	br = 7
an:
	c = br
	goto b
p:
	av = x
	R = af
	B = at
	C = au
	S = 0
	goto n
i:
	at = A
	au = 0
	goto p
Y:
	at = l0 + 24
	au = 1
	goto p
R:
	do = m.G0
	e = do - 32
	m.G0 = e
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a8
	if ae == a8 {
		goto ao
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 25 < uint32((dy&223-65)&255) {
		goto j
	}
	o = 2
ap:
	ba = l2 + o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ba-1))))
	if y == 0 {
		goto j
	}
	if uint32((y-48)&255) < 10 {
		goto x
	}
	if uint32((y&-33-65)&255) < 26 {
		goto x
	}
	bb = y&255 - 43
	if 3 < uint32(bb) {
		goto y
	}
	if bb == 1 {
		goto y
	}
x:
	if o != 40 {
		goto aq
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+40)))
	J = dz
	K = 40
q:
	if J&255 != 58 {
		goto j
	}
	if l3&516 != 0 {
		goto ar
	}
as:
	dB = Fn22020(m, l2, l0, l3)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	r = dB
c:
	m.G0 = e + 32
	c = r
	goto b
aa:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	dn = dm | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(dn)
	A = l0 + 32
	goto i
Z:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	dl = dk | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(dl)
	av = af
	R = af
	B = l0 + 28
	C = x
	S = int32(uint32(l3&256) >> 8)
	goto n
X:
	de = m.G0
	i = de - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	aj = 4
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 9 < uint32((df-48)&255) {
		I = aj
		goto r
	}
	aZ = i + 12
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = bY
	a0 = 8
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((a2-58)&255) < 246 {
		ak = a0
		goto z
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[60]))))
	if a3 == 0 {
		ak = a0
		goto z
	}
	a4 = a3
	H = a1 + 1
	aO = bY
at:
	bZ = base.I64_extend_i32_u(a4) & 15
	e3 = base.I64_div_s(65535-bZ, int64(10))
	if e3 < aO {
		goto au
	}
	b0 = aO*10 + bZ
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((a5-58)&255) < 246 {
		goto av
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[60]))))
	if a6 != 0 {
		a4 = a6
		H = H + 1
		aO = b0
		goto at
	}
av:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = H
	*(*int64)(unsafe.Add(a, uint32(i))) = b0
	ak = 0
z:
	a7 = ak
aw:
	if a7 != 0 {
		I = aj
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if dh != 0 {
		I = aj
		goto r
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(e4)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	dj = di | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(dj)
	I = 0
r:
	m.G0 = i + 16
	c = I
	goto b
ab:
	A = l0 + 20
	goto i
W:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dc = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[dc].(func(*base.Module, int32))(m, db)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aY
	at = l0 + 16
	au = aY
	goto p
V:
	A = l0 + 12
	goto i
U:
	A = l0 + 8
	goto i
T:
	A = l0 + 4
	goto i
S:
	G = 27
	aQ = Fn28022(m, l2)
	a = m.M
	if uint32(aQ-41) < 4294967256 {
		h = G
		goto d
	}
	ag = Fn21833(m, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if l3&8 == 0 {
		goto ax
	}
	if ag != 0 {
		goto s
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 25 < uint32((c8&223-65)&255) {
		h = G
		goto d
	}
	aS = aQ - 1
	if aS == 0 {
		goto s
	}
	ah = l2 + 1
	aT = aS
ay:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if uint32((ai-48)&255) < 10 {
		goto A
	}
	if uint32((ai&223-65)&255) < 26 {
		goto A
	}
	aU = ai - 43
	if 3 < uint32(aU) {
		h = G
		goto d
	}
	if aU == 1 {
		h = G
		goto d
	}
A:
	aV = 1
	aW = aT - aV
	if aW != 0 {
		ah = ah + aV
		aT = aW
		goto ay
	}
s:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	da = c9 & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(da)
	h = 0
d:
	if h != 0 {
		c = h
		goto b
	}
	aX = 0
	av = x
	R = aX
	B = l0
	C = x
	S = aX
	goto n
ax:
	aR = 5
	if ag == 0 {
		h = aR
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if c7 != 0 {
		goto s
	}
	h = aR
	goto d
au:
	a7 = 7
	goto aw
ao:
	a9 = Fn22017(m, l0, 0, e+12, l3)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	switch a9 {
	case 0:
		goto az
	default:
	case 7:
		r = a9
		goto c
	}
	r = 3
	goto c
az:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dr = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[dr].(func(*base.Module, int32))(m, dq)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	du = dt & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(du)
	dv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dw = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[dw].(func(*base.Module, int32))(m, dv)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	r = 0
	goto c
j:
	bd = Fn22017(m, l0, 0, e+12, l3&-49153|16384)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	switch bd {
	case 0:
		goto aA
	default:
	case 7:
		r = bd
		goto c
	}
	dE = Fn22020(m, l2, l0, l3)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	r = dE
	goto c
y:
	J = y
	K = o - 1
	goto q
aq:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if u == 0 {
		goto j
	}
	if uint32((u-48)&255) < 10 {
		goto B
	}
	if uint32((u&-33-65)&255) < 26 {
		goto B
	}
	bc = u&255 - 43
	if 3 < uint32(bc) {
		J = u
		K = o
		goto q
	}
	if bc == 1 {
		J = u
		K = o
		goto q
	}
B:
	o = o + 2
	goto ap
ar:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l2+K)+1)))
	if dA != 47 {
		goto j
	}
	goto as
aA:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be != 0 {
		goto aB
	}
	bf = 8522850
aC:
	dG = Fn28022(m, bf)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto aD
	}
	bo = 3
	bp = 0
aE:
	dY = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[dY].(func(*base.Module, int32))(m, bp)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	r = bo
	goto c
aB:
	bf = be
	goto aC
aD:
	q = dG + p + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch al - 35 {
	case 0:
		goto aF
	default:
	case 12:
		goto aG
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if bh&2 == 0 {
		goto aH
	}
	am = 63
aI:
	bi = Fn28014(m, q, am)
	a = m.M
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if dI == am&255 {
		goto aJ
	}
	L = 0
aK:
	if al == 63 {
		aq = L
		goto C
	}
	if L == 0 {
		goto D
	}
	an = L - q
aL:
	ao = 0
	if an == ao {
		O = ao
		goto E
	}
	N = q + an - 1
aM:
	if uint32(N) < uint32(q) {
		O = ao
		goto E
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bj = N - 1
	if dK != 47 {
		N = bj
		goto aM
	}
	O = bj + 1
E:
	if O == 0 {
		goto k
	}
	bk = 1
	z = l2
	P = bk
	Q = O + bk - p
t:
	ar = e + 16
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	bn = 7
	dO = Fn22169(m, e+16, p, Q)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 0 {
		as = bn
		goto F
	}
	dQ = Fn28022(m, z)
	a = m.M
	dR = Fn22018(m, e+16, z, dQ, P, 3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		as = bn
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	dU = Fn22020(m, dT, l0, l3&-17)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	as = dU
F:
	Fn21972(m, e+16)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = as
	bp = dX
	goto aE
k:
	dN = Fn28022(m, p)
	a = m.M
	z = l2
	P = 1
	Q = dN
	goto t
C:
	if aq == 0 {
		goto k
	}
	z = l2
	P = 1
	Q = aq - p
	goto t
G:
	bl = Fn28014(m, q, ap)
	a = m.M
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dM == ap&255 {
		goto aN
	}
	bm = 0
aO:
	aq = bm
	goto C
aF:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if dL&4 == 0 {
		goto k
	}
	ap = 35
	goto G
aG:
	bg = 47
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if dH != bg {
		ap = bg
		goto G
	}
	z = l2 + 2
	P = 0
	Q = q - p
	goto t
D:
	dJ = Fn28022(m, q)
	a = m.M
	an = dJ
	goto aL
aP:
	if al == 63 {
		goto k
	}
	goto D
aH:
	if bh&4 == 0 {
		goto aP
	}
	am = 35
	goto aI
aJ:
	L = bi
	goto aK
aN:
	bm = bl
	goto aO
o:
	if R != 0 {
		goto aQ
	}
	bz = Fn22170(m, b, l2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if bz != 0 {
		goto aR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)))
	t = ed
aS:
	V = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bB != 37 {
		goto aT
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if uint32((ay-48)&255) < 10 {
		goto H
	}
	switch ay&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto H
	default:
		D = V
	}
l:
	t = t + D
	goto aS
am:
	br = 31
	goto an
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(bE != 0)&S != 0 {
		goto aU
	}
	switch l1 - 3 {
	case 0:
		goto aV
	default:
	case 2:
		goto aW
	}
I:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	e1 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[e1].(func(*base.Module, int32))(m, e0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bE
	c = 0
	goto b
aQ:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bs == 0 {
		goto u
	}
	bt = b + 17
	aw = l2
	s = S
	T = bs
aX:
	f = T & 255
	if av^1|base.B2i32(f != 32) == 0 {
		goto aY
	}
	if uint32((T-48)&255) < 10 {
		goto e
	}
	if uint32((T&-33-65)&255) < 26 {
		goto e
	}
	if uint32(f-45) < 2 {
		goto e
	}
	if f == 95 {
		goto e
	}
	if f == 126 {
		goto e
	}
	if C == 0 {
		goto aZ
	}
	switch f - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 14, 25, 26, 28, 31, 58, 60, 90, 92:
		goto e
	default:
	}
aZ:
	if f != 61 {
		goto J
	}
	if s&1 == 0 {
		goto J
	}
e:
	if s&1 != 0 {
		goto a0
	}
	bu = s
a1:
	if f == 61 {
		goto a2
	}
	bv = s
a3:
	d4 = Fn22169(m, b, aw, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ax = bv
	U = d4
K:
	if U == 0 {
		goto a4
	}
	if U == 100 {
		goto a5
	}
	by = 7
a6:
	c = by
	goto b
aY:
	d2 = Fn22169(m, b, 9227550, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ax = s
	U = d2
	goto K
J:
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(d6)
	d7 = int32(*(*uint16)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(d7)
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(bt)+1)) = uint8(d8)
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>4))+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(d9)
	ea = Fn22169(m, b, b+16, 3)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ax = s
	U = ea
	goto K
a0:
	bu = 0
	goto a1
a2:
	bv = bu
	goto a3
a4:
	bw = aw + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if bx == 0 {
		goto u
	}
	aw = bw
	s = ax
	T = bx
	goto aX
a5:
	by = 31
	goto a6
aR:
	if bz == 100 {
		goto a7
	}
	bA = 7
a8:
	c = bA
	goto b
a7:
	bA = 31
	goto a8
aT:
	if bB != 0 {
		D = V
		goto l
	}
	goto u
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if uint32((W-48)&255) < 10 {
		goto a9
	}
	switch W&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		D = V
		goto l
	}
a9:
	bC = 255
	bD = ay & bC
	if base.B2i32(uint32(W&bC) < 97)&base.B2i32(uint32(bD) <= 96) != 0 {
		D = V
		goto l
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(W&255)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(ee)
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(ef)
	D = 3
	goto l
aW:
	ey = m.G0
	j = ey - 16
	m.G0 = j
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto ba
	}
	if R == 0 {
		goto bb
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bP != 91 {
		goto bc
	}
	eR = Fn22013(m, l0, g, v)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto f
	}
	n = 0
g:
	m.G0 = j + 16
	if n != 0 {
		c = n
		goto b
	}
	goto I
L:
	if bG == 100 {
		goto bd
	}
	bH = 7
be:
	Fn21972(m, b)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	c = bH
	goto b
aU:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == 0 {
		goto M
	}
	az = Fn28022(m, X)
	a = m.M
	if az == 0 {
		goto M
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(X+az-1))))
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = b + 16
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aB = Fn22169(m, b+16, ei, az)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if aB != 0 {
		Y = aB
		goto N
	}
	if eg&255 == 38 {
		Y = aB
		goto N
	}
	ek = Fn22169(m, b+16, 9273732, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Y = ek
N:
	if Y != 0 {
		bG = Y
		goto L
	}
	bF = Fn22170(m, b+16, eh)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if bF != 0 {
		bG = bF
		goto L
	}
	Fn21972(m, b)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ep = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ep].(func(*base.Module, int32))(m, eo)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = er
	c = 0
	goto b
M:
	es = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[es].(func(*base.Module, int32))(m, X)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eu
	c = 0
	goto b
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn22182(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto I
bd:
	bH = 31
	goto be
m:
	eY = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[eY].(func(*base.Module, int32))(m, ab)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	n = 0
	goto g
f:
	Fn21972(m, b)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	n = 21
	goto g
ba:
	if l3&1024 == 0 {
		goto f
	}
	n = 0
	goto g
h:
	eV = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[eV].(func(*base.Module, int32))(m, w)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto f
bf:
	if bI != 46 {
		ab = d
		goto m
	}
	w = d
	goto h
bg:
	eT = Fn22013(m, l0, d, E)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eT != 0 {
		w = bX
		goto h
	}
	ab = bX
	goto m
bb:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	ez = Fn21543(m, g, v, j+8, j+12, 3)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ez != 0 {
		w = d
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		w = d
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bI == 91 {
		goto bg
	}
	eB = 8389037
	eC = m.G0
	k = eC - 32
	m.G0 = k
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aC != 0 {
		goto bh
	}
bi:
	eE = Fn28014(m, d, base.I32_extend8_s(aC))
	a = m.M
	Z = eE
v:
	m.G0 = k + 32
	if Z-d != E {
		w = d
		goto h
	}
	if E == 1 {
		goto bf
	}
	bO = d + E
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bO-1))))
	if eH != 46 {
		ab = d
		goto m
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bO-2))))
	if eI != 46 {
		ab = d
		goto m
	}
	w = d
	goto h
bj:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(k))) = ac
	aD = 8389038
	aE = aC
bk:
	bJ = k + int32(uint32(aE)>>3)&28
	eF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = int32(int64(eF) | int64(bK<<(uint(aE)%32)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bL != 0 {
		aD = aD + bK
		aE = bL
		goto bk
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bM == 0 {
		Z = d
		goto v
	}
	aF = d
	aG = bM
bl:
	eG = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(aG)>>3)&28)))
	if int32(uint32(eG)>>(uint(aG)%32))&1 != 0 {
		Z = aF
		goto v
	}
	aH = aF + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bN != 0 {
		aF = aH
		aG = bN
		goto bl
	}
	Z = aH
	goto v
bh:
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if eD != 0 {
		goto bj
	}
	goto bi
bc:
	eJ = 8389037
	eK = m.G0
	l = eK - 32
	m.G0 = l
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aI != 0 {
		goto bm
	}
bn:
	eM = Fn28014(m, g, base.I32_extend8_s(aI))
	a = m.M
	aa = eM
w:
	m.G0 = l + 32
	if aa-g != v {
		goto f
	}
	if v != 1 {
		goto bo
	}
	if bP == 46 {
		goto f
	}
	n = 0
	goto g
bp:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l))) = ad
	aJ = 8389038
	aK = aI
bq:
	bQ = l + int32(uint32(aK)>>3)&28
	eN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = int32(int64(eN) | int64(bR<<(uint(aK)%32)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bS != 0 {
		aJ = aJ + bR
		aK = bS
		goto bq
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bT == 0 {
		aa = g
		goto w
	}
	aL = g
	aM = bT
br:
	eO = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(aM)>>3)&28)))
	if int32(uint32(eO)>>(uint(aM)%32))&1 != 0 {
		aa = aL
		goto w
	}
	aN = aL + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bU != 0 {
		aL = aN
		aM = bU
		goto br
	}
	aa = aN
	goto w
bm:
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if eL != 0 {
		goto bp
	}
	goto bn
bo:
	bV = 0
	bW = v + g
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bW-1))))
	if eP != 46 {
		n = bV
		goto g
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bW-2))))
	if eQ == 46 {
		goto f
	}
	n = bV
	goto g
}
func Fn23595(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	xv = int32(*(*int16)(unsafe.Add(a, uint32(eL)+uint32(_consts[67]))))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = xv
	kq = u + 16
	Ad = *(*int64)(unsafe.Add(a, uint32(eL)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(kq))) = Ad
	xw = int32(*(*int16)(unsafe.Add(a, uint32(eL)+uint32(_consts[69]))))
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
	xy = *(*int32)(unsafe.Add(a, uint32(ku<<2)+uint32(_consts[70])))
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
	xz = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[70])))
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
	zK = Fn23583(m, d2, b+1056)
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
func Fn25567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 24309316
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bG {
	case 0:
		aa = 9357320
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
	Fn26696(m, l2)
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
	c = 8454427
G:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bI {
	case 0:
		ab = 9357320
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
		ac = 9357320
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
	ad = 9357320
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
	bO = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bO
P:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bR = Fn25464(m, b+268, bP, bQ, b+204)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn25467(m, bR, 95, b+204)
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
	bV = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bV
R:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = Fn25464(m, bT, bW, bX, b+204)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn25467(m, bY, 95, b+204)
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
	b2 = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b2
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = Fn25464(m, b0, b3, b4, b+204)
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
	Fn25568(m, l0, b8, b+388, 0)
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
	Fn25568(m, l0, c, b+388, base.B2i32(cJ == 768))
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
	Fn26696(m, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
W:
	fq = Fn26714(m, b+388)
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
	al = 9357320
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
	ag = 9357320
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
	at = 24309316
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
	Fn26745(m, b+268, aD, N, aF, O, aH)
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
	Fn26745(m, b+268, aJ, P, aL, Q, aN)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g = Fn25612(m, l1, b+200)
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
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 24309316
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
	e2 = Fn26714(m, b+136)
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
	e6 = Fn26720(m, l2, b+388)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
aA:
	e8 = Fn25566(m, l0, 0, l2)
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
	fm = Fn26714(m, b+204)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = Fn26714(m, b+268)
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
	cq = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cq
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = Fn25464(m, b+268, cr, cs, b+204)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn25467(m, ct, 95, b+204)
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
	cx = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cx
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = Fn25464(m, cv, cy, cz, b+204)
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
	Fn25568(m, l0, cD, b+388, 0)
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
	cb = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cb
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = Fn25464(m, b+268, cc, cd, b+204)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn25467(m, ce, 95, b+204)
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
	ci = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ci
aK:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cl = Fn25464(m, cg, cj, ck, b+204)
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
	Fn25568(m, l0, co, b+388, 0)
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
	Fn25474(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto V
aM:
	Fn26696(m, l2)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = Fn26714(m, u)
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
	Fn25562(m, au, 8502072, 0, d, b+204)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
v:
	u = Fn26707(m, b+136, b+204)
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
	cV = Fn26753(m, b+268, u, aw, ay)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = Fn26714(m, u)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ag
aN:
	Fn25562(m, l0+44, 8448446, 0, d, b+204)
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
	Fn25561(m, au, 8502072, 0, d, b+204)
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
	Fn26696(m, l2)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = Fn26714(m, v)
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
	Fn25562(m, az, 8550239, 0, e, b+204)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
w:
	v = Fn26707(m, b+136, b+204)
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
	Fn26025(m, l0+124, b+8, 2, aA, b+80)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
aX:
	db = Fn26714(m, v)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ai
aT:
	Fn25562(m, l0+84, 8448472, 0, e, b+204)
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
	Fn25561(m, az, 8550239, 0, e, b+204)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto w
aW:
	c8 = Fn26708(m, b+268, v, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aX
aY:
	Fn26696(m, l2)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = Fn26714(m, w)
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
	Fn25562(m, aB, 8506924, 0, x, b+204)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
a0:
	w = Fn26707(m, b+136, b+204)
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
	Fn26025(m, l0+124, k+8, 2, A, k+4)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
a2:
	m.G0 = k + 16
	dn = Fn26714(m, w)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ak
aZ:
	Fn25561(m, aB, 8506924, 0, x, b+204)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto a0
a1:
	dk = Fn26708(m, A, w, 0)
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
	dD = Fn28022(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(C))) = 23950596
	*(*int32)(unsafe.Add(a, uint32(C))) = 23944028
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn25614(m, l1, b, C, b+200)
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
	Fn25474(m, em)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
x:
	eo = Fn26714(m, b+136)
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
	W = Fn26705(m, b+8, h, -1)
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
	ew = Fn26714(m, W)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
z:
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	Fn26024(m, l0+260, b+204, f, b+8, b+200)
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
	Fn26025(m, R, b+456, 2, bt, b+452)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
bd:
	eK = Fn26714(m, b+8)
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
	Fn25562(m, aP, 8497196, 0, h, b+204)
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
	Fn26745(m, b+204, aS, N, aU, O, aW)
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
	Fn26745(m, b+204, aY, P, a0, Q, a2)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = Fn25569(m, l0, h, dS, b+136, 1)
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
	Fn26745(m, f, a4, N, a6, O, a8)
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
	Fn26745(m, f, ba, P, bc, Q, be)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = Fn26705(m, b+8, d2, -1)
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
	d9 = Fn26714(m, T)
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
	Fn26025(m, R, b+8, 2, bl, b+456)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto d
be:
	Fn25561(m, aP, 8497196, 0, h, b+204)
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
	d5 = Fn26714(m, T)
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
	ee = Fn28009(m, bk, bj, U<<1)
	a = m.M
	ef = Fn26714(m, T)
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
	ei = Fn26708(m, b+268, f, 0)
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
	Fn26025(m, R, b+8, 2, bu, b+456)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
bS:
	eQ = 61
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(eQ)
	eR = Fn26695(m, b+268, b+8, 0, 1)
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
	eU = Fn26753(m, eR, f, bv, bx)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto d
a9:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	es = Fn26714(m, W)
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
	eB = Fn28009(m, bs, br, X<<1)
	a = m.M
	eC = Fn26714(m, W)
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
	eH = Fn26708(m, b+268, b+8, 0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto bd
bR:
	eN = Fn26708(m, b+268, b+204, 0)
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
	Fn25474(m, eX)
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
	Fn26024(m, l0+192, b+388, b+268, l2, b+200)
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
func Fn27467(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
