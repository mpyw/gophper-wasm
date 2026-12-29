//go:build !arm64 && !amd64

package p54

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p53"
	"unsafe"
)

func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, er, aL, k, l, aM, aN, K, es, aO, L, aP, aQ, et, aR, aS int64
	var aT, N, eu, aU, O, aV, aW, ev, aX, aY, aZ, P, ew, a0, Q, a1 int64
	var a2, ex, a3, a4, a5, R, ey, a6, S, T, U, V, W, X, Y, Z int64
	var aa, ez, n, o, a7, eA, a8, eB, a9, eC, ba, eD, bb, eE, bc, eF int64
	var eG, bd, be, bf, bg, bh, bi, eH, eI, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, eJ, bt, p, q, bu, bv, bw, eK, bx, by, bz, bA, eL int64
	var bB, bC, bD, bE, eM, bF, bG, bH, bI, eN, bJ, bK, bL, bM, eO, bN int64
	var bO, bP, bQ, eP, bR, bS, bT, bU, eQ, bV, bW, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, e7, b7, r, s, b8, b9, ab, e8, ca, ac, cb int64
	var cc, e9, cd, ce, cf, ad, fa, cg, ae, ch, ci, fb, cj, ck, cl, af int64
	var fc, cm, ag, cn, co, fd, cp, cq, cr, ah, fe, cs, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ff, t, u, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, fv, cD, v, w, cE, cF, cG, fw, cH, cI, cJ, cK, fx, cL, cM int64
	var cN, cO, fy, cP, cQ, cR, cS, fz, cT, cU, cV, cW, fA, cX, cY, cZ int64
	var c0, fB, c1, c2, c3, c4, fC, c5, c6, fD, fE, fF, fG, fH, fI, fJ int64
	var fK int64
	var F, G, fL, ar, c7, f, as, c8, c9, at, da, fM, x, db, au, B int32
	var dc, g, dd, b, de, df, dg, dh, di, dj, dk, dl, dm, dn, H, do int32
	var dp, dq, av, h, dr, c, ds, dt, du, dv, dw, dx, dy, dz, dA, fN int32
	var A, dB, dC, dD, aw, ax, dE, fO, y, dF, ay, C, dG, i, dH, d int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, az, I, dS, D, dT, e int32
	var j, dU, dV, dW, dX, dY, dZ, d0, d1, d2, fP, J, z, E, d3, aA int32
	if l1 != 0 {
		goto b
	}
c:
	return
b:
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = d4 + base.I64_extend_i32_u(l2)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	G = 256 - F
	if uint32(l2) <= uint32(G) {
		goto d
	}
	ar = l2 + l1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if c7 != 0 {
		goto e
	}
	f = l0 - -64
f:
	if F != 0 {
		goto g
	}
	A = l1
h:
	dB = ar - A
	if 257 <= dB {
		goto i
	}
	E = dB
	d3 = A
j:
	if E == 0 {
		aA = E
		goto a
	}
	base.MemoryCopy(m, l0+256, d3, E)
	aA = E
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = aA
	goto c
d:
	if l2 != 0 {
		goto k
	}
l:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	aA = fL + l2
	goto a
k:
	base.MemoryCopy(m, F+l0+256, l1, l2)
	goto l
e:
	f = c7
	goto f
g:
	as = l0 + 256
	if G != 0 {
		goto m
	}
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	c9 = f + c8<<3
	at = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	da = at - c8
	if 5 <= uint32(da) {
		goto o
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	x = f + fM
	db = c9
	au = as
	B = da
	dc = 4
p:
	if B == 0 {
		goto q
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ek = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	el = *(*int64)(unsafe.Add(a, uint32(l0)))
	em = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	en = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	eo = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ep = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	g = db
	dd = B
	b = au
	aB = el
	aC = em
	aD = en
	aE = eo
	aF = ep
	aG = eq
	aH = ek
	aI = ej
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	aK = aC + aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	er = *(*int64)(unsafe.Add(a, uint32(g)))
	aL = aJ ^ er
	k = 4294967295
	l = 32
	aM = aL&k*int64(uint64(aL)>>(uint(l)%64)) + aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	de = 8
	aN = *(*int64)(unsafe.Add(a, uint32(b+de)))
	K = aM + aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	df = g + de
	es = *(*int64)(unsafe.Add(a, uint32(df)))
	aO = aN ^ es
	L = aO&k*int64(uint64(aO)>>(uint(l)%64)) + aK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	dg = 16
	aP = *(*int64)(unsafe.Add(a, uint32(b+dg)))
	aQ = aG + aP
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	et = *(*int64)(unsafe.Add(a, uint32(g+dg)))
	aR = aP ^ et
	aS = aR&k*int64(uint64(aR)>>(uint(l)%64)) + aF
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	dh = 24
	aT = *(*int64)(unsafe.Add(a, uint32(b+dh)))
	N = aS + aT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	eu = *(*int64)(unsafe.Add(a, uint32(g+dh)))
	aU = aT ^ eu
	O = aU&k*int64(uint64(aU)>>(uint(l)%64)) + aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	di = 32
	aV = *(*int64)(unsafe.Add(a, uint32(b+di)))
	aW = aE + aV
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aW
	ev = *(*int64)(unsafe.Add(a, uint32(g+di)))
	aX = aV ^ ev
	aY = aX&k*int64(uint64(aX)>>(uint(l)%64)) + aD
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	dj = 40
	aZ = *(*int64)(unsafe.Add(a, uint32(b+dj)))
	P = aY + aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	ew = *(*int64)(unsafe.Add(a, uint32(g+dj)))
	a0 = aZ ^ ew
	Q = a0&k*int64(uint64(a0)>>(uint(l)%64)) + aW
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Q
	dk = 48
	a1 = *(*int64)(unsafe.Add(a, uint32(b+dk)))
	a2 = aH + a1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a2
	ex = *(*int64)(unsafe.Add(a, uint32(g+dk)))
	a3 = a1 ^ ex
	a4 = a3&k*int64(uint64(a3)>>(uint(l)%64)) + aI
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = a4
	dl = 56
	a5 = *(*int64)(unsafe.Add(a, uint32(b+dl)))
	R = a4 + a5
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = R
	ey = *(*int64)(unsafe.Add(a, uint32(g+dl)))
	a6 = a5 ^ ey
	S = a6&k*int64(uint64(a6)>>(uint(l)%64)) + a2
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = S
	dm = dd - 1
	if dm != 0 {
		g = df
		dd = dm
		b = b - -64
		aB = K
		aC = L
		aD = P
		aE = Q
		aF = N
		aG = O
		aH = S
		aI = R
		goto r
	}
	T = K
	U = L
	V = P
	W = Q
	X = N
	Y = O
	Z = S
	aa = R
s:
	ez = *(*int64)(unsafe.Add(a, uint32(x)))
	n = 47
	o = 2654435761
	a7 = (ez ^ int64(uint64(T)>>(uint(n)%64)) ^ T) * o
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	eA = *(*int64)(unsafe.Add(a, uint32(x)+8))
	a8 = (eA ^ int64(uint64(U)>>(uint(n)%64)) ^ U) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	eB = *(*int64)(unsafe.Add(a, uint32(x)+16))
	a9 = (eB ^ int64(uint64(X)>>(uint(n)%64)) ^ X) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	eC = *(*int64)(unsafe.Add(a, uint32(x)+24))
	ba = (eC ^ int64(uint64(Y)>>(uint(n)%64)) ^ Y) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	eD = *(*int64)(unsafe.Add(a, uint32(x)+32))
	bb = (eD ^ int64(uint64(V)>>(uint(n)%64)) ^ V) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	eE = *(*int64)(unsafe.Add(a, uint32(x)+40))
	bc = (eE ^ int64(uint64(W)>>(uint(n)%64)) ^ W) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bc
	eF = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = (eF ^ int64(uint64(aa)>>(uint(n)%64)) ^ aa) * o
	eG = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = (eG ^ int64(uint64(Z)>>(uint(n)%64)) ^ Z) * o
	dn = au + B<<6
	H = dc - B
	if uint32(at) <= uint32(H) {
		db = f
		au = dn
		B = at
		dc = H
		goto p
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = do
	if H == do {
		goto t
	}
	dp = f
	bd = a7
	be = a8
	bf = bb
	bg = bc
	bh = a9
	bi = ba
	dq = dn
	av = H
u:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	h = dp
	dr = av
	bj = bd
	bk = be
	bl = bf
	bm = bg
	bn = bh
	bo = bi
	bp = eH
	bq = eI
	c = dq
v:
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	bs = bk + br
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	eJ = *(*int64)(unsafe.Add(a, uint32(h)))
	bt = br ^ eJ
	p = 4294967295
	q = 32
	bu = bt&p*int64(uint64(bt)>>(uint(q)%64)) + bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	ds = 8
	bv = *(*int64)(unsafe.Add(a, uint32(c+ds)))
	bw = bu + bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	dt = h + ds
	eK = *(*int64)(unsafe.Add(a, uint32(dt)))
	bx = bv ^ eK
	by = bx&p*int64(uint64(bx)>>(uint(q)%64)) + bs
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	du = 16
	bz = *(*int64)(unsafe.Add(a, uint32(c+du)))
	bA = bo + bz
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	eL = *(*int64)(unsafe.Add(a, uint32(h+du)))
	bB = bz ^ eL
	bC = bB&p*int64(uint64(bB)>>(uint(q)%64)) + bn
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bC
	dv = 24
	bD = *(*int64)(unsafe.Add(a, uint32(c+dv)))
	bE = bC + bD
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	eM = *(*int64)(unsafe.Add(a, uint32(h+dv)))
	bF = bD ^ eM
	bG = bF&p*int64(uint64(bF)>>(uint(q)%64)) + bA
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bG
	dw = 32
	bH = *(*int64)(unsafe.Add(a, uint32(c+dw)))
	bI = bm + bH
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bI
	eN = *(*int64)(unsafe.Add(a, uint32(h+dw)))
	bJ = bH ^ eN
	bK = bJ&p*int64(uint64(bJ)>>(uint(q)%64)) + bl
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	dx = 40
	bL = *(*int64)(unsafe.Add(a, uint32(c+dx)))
	bM = bK + bL
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	eO = *(*int64)(unsafe.Add(a, uint32(h+dx)))
	bN = bL ^ eO
	bO = bN&p*int64(uint64(bN)>>(uint(q)%64)) + bI
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bO
	dy = 48
	bP = *(*int64)(unsafe.Add(a, uint32(c+dy)))
	bQ = bq + bP
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bQ
	eP = *(*int64)(unsafe.Add(a, uint32(h+dy)))
	bR = bP ^ eP
	bS = bR&p*int64(uint64(bR)>>(uint(q)%64)) + bp
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bS
	dz = 56
	bT = *(*int64)(unsafe.Add(a, uint32(c+dz)))
	bU = bS + bT
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bU
	eQ = *(*int64)(unsafe.Add(a, uint32(h+dz)))
	bV = bT ^ eQ
	bW = bV&p*int64(uint64(bV)>>(uint(q)%64)) + bQ
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bW
	dA = dr - 1
	if dA != 0 {
		h = dt
		dr = dA
		bj = bw
		bk = by
		bl = bM
		bm = bO
		bn = bE
		bo = bG
		bp = bU
		bq = bW
		c = c - -64
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = fN + av
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = 0
	A = l1 + G
	goto h
m:
	base.MemoryCopy(m, F+as, l1, G)
	goto n
o:
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	dp = c9
	bd = d5
	be = d6
	bf = d7
	bg = d8
	bh = d9
	bi = ea
	dq = as
	av = 4
	goto u
q:
	eb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ec = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ei = *(*int64)(unsafe.Add(a, uint32(l0)))
	T = ei
	U = eh
	V = ee
	W = ed
	X = eg
	Y = ef
	Z = eb
	aa = ec
	goto s
i:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	dD = f + dC<<3
	aw = int32(uint32(A^-1+ar) >> 6)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	dE = ax - dC
	if uint32(aw) < uint32(dE) {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	y = f + fO
	dF = dD
	ay = A
	C = dE
	dG = aw
x:
	if C == 0 {
		goto y
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	e5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	e6 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	i = dF
	dH = C
	d = ay
	bX = e2
	bY = e5
	bZ = e4
	b0 = eZ
	b1 = e6
	b2 = e3
	b3 = e1
	b4 = e0
z:
	b5 = *(*int64)(unsafe.Add(a, uint32(d)))
	b6 = bX + b5
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	e7 = *(*int64)(unsafe.Add(a, uint32(i)))
	b7 = b5 ^ e7
	r = 4294967295
	s = 32
	b8 = b7&r*int64(uint64(b7)>>(uint(s)%64)) + b3
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	dI = 8
	b9 = *(*int64)(unsafe.Add(a, uint32(d+dI)))
	ab = b8 + b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	dJ = i + dI
	e8 = *(*int64)(unsafe.Add(a, uint32(dJ)))
	ca = b9 ^ e8
	ac = ca&r*int64(uint64(ca)>>(uint(s)%64)) + b6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	dK = 16
	cb = *(*int64)(unsafe.Add(a, uint32(d+dK)))
	cc = b1 + cb
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cc
	e9 = *(*int64)(unsafe.Add(a, uint32(i+dK)))
	cd = cb ^ e9
	ce = cd&r*int64(uint64(cd)>>(uint(s)%64)) + bY
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ce
	dL = 24
	cf = *(*int64)(unsafe.Add(a, uint32(d+dL)))
	ad = ce + cf
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	fa = *(*int64)(unsafe.Add(a, uint32(i+dL)))
	cg = cf ^ fa
	ae = cg&r*int64(uint64(cg)>>(uint(s)%64)) + cc
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	dM = 32
	ch = *(*int64)(unsafe.Add(a, uint32(d+dM)))
	ci = bZ + ch
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ci
	fb = *(*int64)(unsafe.Add(a, uint32(i+dM)))
	cj = ch ^ fb
	ck = cj&r*int64(uint64(cj)>>(uint(s)%64)) + b2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
	dN = 40
	cl = *(*int64)(unsafe.Add(a, uint32(d+dN)))
	af = ck + cl
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	fc = *(*int64)(unsafe.Add(a, uint32(i+dN)))
	cm = cl ^ fc
	ag = cm&r*int64(uint64(cm)>>(uint(s)%64)) + ci
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ag
	dO = 48
	cn = *(*int64)(unsafe.Add(a, uint32(d+dO)))
	co = b4 + cn
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = co
	fd = *(*int64)(unsafe.Add(a, uint32(i+dO)))
	cp = cn ^ fd
	cq = cp&r*int64(uint64(cp)>>(uint(s)%64)) + b0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cq
	dP = 56
	cr = *(*int64)(unsafe.Add(a, uint32(d+dP)))
	ah = cq + cr
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ah
	fe = *(*int64)(unsafe.Add(a, uint32(i+dP)))
	cs = cr ^ fe
	ai = cs&r*int64(uint64(cs)>>(uint(s)%64)) + co
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ai
	dQ = dH - 1
	if dQ != 0 {
		i = dJ
		dH = dQ
		d = d - -64
		bX = ac
		bY = ad
		bZ = ag
		b0 = ah
		b1 = ae
		b2 = af
		b3 = ab
		b4 = ai
		goto z
	}
	aj = ac
	ak = ad
	al = ag
	am = ah
	an = ae
	ao = af
	ap = ab
	aq = ai
A:
	ff = *(*int64)(unsafe.Add(a, uint32(y)))
	t = 47
	u = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0))) = (ff ^ int64(uint64(ap)>>(uint(t)%64)) ^ ap) * u
	fg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = (fg ^ int64(uint64(aj)>>(uint(t)%64)) ^ aj) * u
	fh = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = (fh ^ int64(uint64(ak)>>(uint(t)%64)) ^ ak) * u
	fi = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = (fi ^ int64(uint64(an)>>(uint(t)%64)) ^ an) * u
	fj = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = (fj ^ int64(uint64(ao)>>(uint(t)%64)) ^ ao) * u
	fk = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = (fk ^ int64(uint64(al)>>(uint(t)%64)) ^ al) * u
	fl = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = (fl ^ int64(uint64(am)>>(uint(t)%64)) ^ am) * u
	fm = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = (fm ^ int64(uint64(aq)>>(uint(t)%64)) ^ aq) * u
	dR = ay + C<<6
	az = dG - C
	if uint32(ax) <= uint32(az) {
		dF = f
		ay = dR
		C = ax
		dG = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = 0
	I = dR
	dS = f
	D = az
B:
	if D != 0 {
		goto C
	}
	J = I
D:
	z = J + -64
	fD = *(*int64)(unsafe.Add(a, uint32(z)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+504)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+496)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+488)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+480)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+472)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+464)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = fK
	E = ar - J
	d3 = J
	goto j
w:
	I = A
	dS = dD
	D = aw
	goto B
y:
	eR = *(*int64)(unsafe.Add(a, uint32(l0)))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	eX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = eY
	ak = eX
	al = eU
	am = eT
	an = eW
	ao = eV
	ap = eR
	aq = eS
	goto A
C:
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)))
	fq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ft = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	dT = D
	e = I
	ct = fu
	cu = ft
	cv = fq
	cw = fp
	cx = fs
	cy = fr
	cz = fn
	cA = fo
	j = dS
E:
	cB = *(*int64)(unsafe.Add(a, uint32(e)))
	cC = cv + cB
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	fv = *(*int64)(unsafe.Add(a, uint32(j)))
	cD = cB ^ fv
	v = 4294967295
	w = 32
	cE = cD&v*int64(uint64(cD)>>(uint(w)%64)) + cw
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	dU = 8
	cF = *(*int64)(unsafe.Add(a, uint32(e+dU)))
	cG = cE + cF
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	dV = j + dU
	fw = *(*int64)(unsafe.Add(a, uint32(dV)))
	cH = cF ^ fw
	cI = cH&v*int64(uint64(cH)>>(uint(w)%64)) + cC
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	dW = 16
	cJ = *(*int64)(unsafe.Add(a, uint32(e+dW)))
	cK = ct + cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	fx = *(*int64)(unsafe.Add(a, uint32(j+dW)))
	cL = cJ ^ fx
	cM = cL&v*int64(uint64(cL)>>(uint(w)%64)) + cu
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cM
	dX = 24
	cN = *(*int64)(unsafe.Add(a, uint32(e+dX)))
	cO = cM + cN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cO
	fy = *(*int64)(unsafe.Add(a, uint32(j+dX)))
	cP = cN ^ fy
	cQ = cP&v*int64(uint64(cP)>>(uint(w)%64)) + cK
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cQ
	dY = 32
	cR = *(*int64)(unsafe.Add(a, uint32(e+dY)))
	cS = cx + cR
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cS
	fz = *(*int64)(unsafe.Add(a, uint32(j+dY)))
	cT = cR ^ fz
	cU = cT&v*int64(uint64(cT)>>(uint(w)%64)) + cy
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	dZ = 40
	cV = *(*int64)(unsafe.Add(a, uint32(e+dZ)))
	cW = cU + cV
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cW
	fA = *(*int64)(unsafe.Add(a, uint32(j+dZ)))
	cX = cV ^ fA
	cY = cX&v*int64(uint64(cX)>>(uint(w)%64)) + cS
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cY
	d0 = 48
	cZ = *(*int64)(unsafe.Add(a, uint32(e+d0)))
	c0 = cA + cZ
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c0
	fB = *(*int64)(unsafe.Add(a, uint32(j+d0)))
	c1 = cZ ^ fB
	c2 = c1&v*int64(uint64(c1)>>(uint(w)%64)) + cz
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c2
	d1 = 56
	c3 = *(*int64)(unsafe.Add(a, uint32(e+d1)))
	c4 = c2 + c3
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c4
	fC = *(*int64)(unsafe.Add(a, uint32(j+d1)))
	c5 = c3 ^ fC
	c6 = c5&v*int64(uint64(c5)>>(uint(w)%64)) + c0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c6
	d2 = dT - 1
	if d2 != 0 {
		dT = d2
		e = e - -64
		ct = cQ
		cu = cO
		cv = cI
		cw = cG
		cx = cY
		cy = cW
		cz = c4
		cA = c6
		j = dV
		goto E
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = fP + D
	J = I + D<<6
	goto D
}
func Fn4506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, b, E, bo, F, bp, bq, br, bs, bt, bu, bv, G, bw, H, d int32
	var bx, by, bz, bA, I, bB, J, bC, bD, bE, bF, K, L, bG, N, bH int32
	var bI, bJ, bK, bL, bM, bN, O, bO, P, e, bP, bQ, bR, bS, Q, bT int32
	var R, bU, bV, bW, bX, S, T, bY, U, V, bZ, b0, b1, b2, b3, b4 int32
	var b5, W, b6, X, f, b7, b8, b9, ca, Y, cb, Z, cc, cd, ce, cf int32
	var aa, ab, cg, ac, ch, ci, cj, ck, cl, cm, cn, ad, co, ae, g, cp int32
	var cq, cr, cs, af, ct, ag, cu, cv, cw, cx, ah, ai, cy, aj, ak, cz int32
	var cA, cB, cC, cD, cE, cF, al, cG, am, h, cH, cI, cJ, cK, an, cL int32
	var ao, cM, cN, cO, cP, ap, aq, cQ, ar, cR, cS, cT, cU, cV, cW, cX int32
	var as, cY, at, i, cZ, c0, c1, c2, au, c3, av, c4, c5, c6, c7, aw int32
	var ax, c8, ay, c9, da, db, dc, dd, de, df, az, dg, aA, j, dh, di int32
	var dj, dk, aB, dl, aC, dm, dn, do, dp, aD, dq, dr, ds, dt, c, du int32
	var dv, k, dw, dx, dy, dz, dA, aE, aF, dB, l, dC, dD, dE, dF, dG int32
	var aG, dH, n, dI, dJ, dK, dL, dM, aH, aI, dN, o, dO, dP, dQ, dR int32
	var dS, aJ, dT, p, dU, dV, dW, dX, dY, aK, dZ, q, d0, d1, d2, d3 int32
	var d4, aL, d5, r, d6, d7, d8, d9, ea, aM, eb, s, ec, ed, ee, ef int32
	var eg, aN, eh, t, ei, ej, ek, el, em, aO, en, u, eo, ep, eq, er int32
	var es, aP, et, v, eu, ev, ew, ex, ey, aQ, aR, ez, w, eA, eB, eC int32
	var eD, eE, aS, eF, x, eG, eH, eI, eJ, eK, aT, eL, y, eM, eN, eO int32
	var eP, eQ, aU, aV, eR, z, eS, eT, eU, eV, eW, aW, eX, A, eY, eZ int32
	var e0, e1, e2, aX, e3, B, e4, e5, e6, e7, e8, aY, aZ, a0, e9, C int32
	var fa, fb, fc, fd, fe, a1, ff, D, fg, fh, fi, fj, fk, a2, fl, fm int32
	var fn, fo, fp, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dx, dD, dJ, dP, dV, d1, d7, ed, ej, ep, ev, eB, eH, eN, eT, eZ
	_, _, _ = e5, fb, fh
	bn = m.G0
	b = bn - 944
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(bo)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 2048
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, 9128087, 20, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9649(m, E, bq, b+608, 2049, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+336))
	G = 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	H = 0
	d = Fn9728(m, bs+20, bv, G, base.B2i32(bw != G), H, H)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bA&64 != 0 {
		goto u
	}
	I = 262
v:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = I
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	J = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, 8943959, 37, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bF&64 != 0 {
		goto w
	}
	K = 262
x:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = K
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(bG)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1000
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, 9046668, 22, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9649(m, L, bI, b+608, 2049, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+336))
	O = 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	P = 0
	e = Fn9728(m, bK+20, bN, O, base.B2i32(bO != O), P, P)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bS&64 != 0 {
		goto y
	}
	Q = 262
z:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	R = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, 8943547, 39, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if bX&64 != 0 {
		goto A
	}
	S = 262
B:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = S
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(bY)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = V
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, 9010606, 20, V)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn9649(m, T, b0, b+608, 2049, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+336))
	W = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	X = 0
	f = Fn9728(m, b2+20, b5, W, base.B2i32(b6 != W), X, X)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+340))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ca&64 != 0 {
		goto C
	}
	Y = 262
D:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Y
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, 8943128, 37, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if cf&64 != 0 {
		goto E
	}
	aa = 262
F:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(cg)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 2
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	ci = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, 9105612, 21, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn9649(m, ab, ci, b+608, 2049, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+336))
	ad = 2
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ae = 0
	g = Fn9728(m, ck+20, cn, ad, base.B2i32(co != ad), ae, ae)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cs&64 != 0 {
		goto G
	}
	af = 262
H:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = af
	ct = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, 8943761, 38, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if cx&64 != 0 {
		goto I
	}
	ah = 262
J:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(cy)+376))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ak
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, 9106496, 18, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn9649(m, ai, cA, b+608, 2049, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+336))
	al = 2
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	am = 0
	h = Fn9728(m, cC+20, cF, al, base.B2i32(cG != al), am, am)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+340))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cK&64 != 0 {
		goto K
	}
	an = 262
L:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = an
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, 8943800, 35, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if cP&64 != 0 {
		goto M
	}
	ap = 262
N:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1001
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, 9024947, 30, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9649(m, aq, cS, b+608, 2049, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+336))
	as = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	at = 0
	i = Fn9728(m, cU+20, cX, as, base.B2i32(cY != as), at, at)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+340))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if c2&64 != 0 {
		goto O
	}
	au = 262
P:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = au
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	av = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, 8943336, 47, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if c7&64 != 0 {
		goto Q
	}
	aw = 262
R:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(c8)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1002
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	da = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, 9051789, 33, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn9649(m, ax, da, b+608, 2049, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*int32)(unsafe.Add(a, uint32(de)+336))
	az = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	aA = 0
	j = Fn9728(m, dc+20, df, az, base.B2i32(dg != az), aA, aA)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+340))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dk&64 != 0 {
		goto S
	}
	aB = 262
T:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aB
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, 8943632, 50, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if dp&64 != 0 {
		goto U
	}
	aD = 262
V:
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aD
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b+608, int32(0), int32(332))
	dr = *(*int32)(unsafe.Add(a, _consts[2]))
	ds = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, 8788128, 10, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = 22763424
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ds
	c = Fn9623(m, b+608, dq, 536879104)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 2048
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	k = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, 9128116, 13, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	dx = Fn9648(m, c, k, b+592, 1, 0, b+144)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dz&64 != 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = dA - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto b
	}
	Fn28045(m, k)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 4
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aF
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	l = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, 9010661, 13, aF)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	dD = Fn9648(m, c, l, b+568, 1, 0, b+136)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if dF&64 != 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = dG - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto c
	}
	Fn28045(m, l)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 2
	dH = *(*int32)(unsafe.Add(a, _consts[2]))
	n = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, 9105642, 14, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	dJ = Fn9648(m, c, n, b+544, 1, 0, b+128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dL&64 != 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = dM - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto d
	}
	Fn28045(m, n)
	a = m.M
d:
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = aI
	dN = *(*int32)(unsafe.Add(a, _consts[2]))
	o = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, 9106548, 11, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	dP = Fn9648(m, c, o, b+520, 1, 0, b+120)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dR&64 != 0 {
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = dS - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto e
	}
	Fn28045(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 1000
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	p = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, 9046675, 15, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	dV = Fn9648(m, c, p, b+496, 1, 0, b+112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dX&64 != 0 {
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = dY - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto f
	}
	Fn28045(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 1001
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	q = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, 9024954, 23, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	d1 = Fn9648(m, c, q, b+472, 1, 0, b+104)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if d3&64 != 0 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = d4 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto g
	}
	Fn28045(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 1002
	d5 = *(*int32)(unsafe.Add(a, _consts[2]))
	r = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, 9051796, 26, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ba = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	d7 = Fn9648(m, c, r, b+448, 1, 0, b+96)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if d9&64 != 0 {
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = ea - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto h
	}
	Fn28045(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1003
	eb = *(*int32)(unsafe.Add(a, _consts[2]))
	s = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, 9024927, 19, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	ed = Fn9648(m, c, s, b+424, 1, 0, b+88)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ef&64 != 0 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = eg - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto i
	}
	Fn28045(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 1004
	eh = *(*int32)(unsafe.Add(a, _consts[2]))
	t = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, 9024978, 22, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	ej = Fn9648(m, c, t, b+400, 1, 0, b+80)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if el&64 != 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = em - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto j
	}
	Fn28045(m, t)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 1005
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	u = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, 9116952, 21, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	ep = Fn9648(m, c, u, b+376, 1, 0, b+72)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if er&64 != 0 {
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = es - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto k
	}
	Fn28045(m, u)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	v = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, 9124440, 25, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	be = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	ev = Fn9648(m, c, v, b+352, 1, 0, b - -64)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ex&64 != 0 {
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = ey - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto l
	}
	Fn28045(m, v)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 4
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR
	ez = *(*int32)(unsafe.Add(a, _consts[2]))
	w = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 9106382, 26, aR)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	eB = Fn9648(m, c, w, b+328, 1, 0, b+56)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if eD&64 != 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = eE - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto m
	}
	Fn28045(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	x = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, 9104017, 26, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	eH = Fn9648(m, c, x, b+304, 1, 0, b+48)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if eJ&64 != 0 {
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = eK - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto n
	}
	Fn28045(m, x)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	eL = *(*int32)(unsafe.Add(a, _consts[2]))
	y = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, 9124781, 21, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	eN = Fn9648(m, c, y, b+280, 1, 0, b+40)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if eP&64 != 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto o
	}
	Fn28045(m, y)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aV
	eR = *(*int32)(unsafe.Add(a, _consts[2]))
	z = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, 9074779, 20, aV)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	eT = Fn9648(m, c, z, b+256, 1, 0, b+32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if eV&64 != 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = eW - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto p
	}
	Fn28045(m, z)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 2
	eX = *(*int32)(unsafe.Add(a, _consts[2]))
	A = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, 9076302, 31, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	eZ = Fn9648(m, c, A, b+232, 1, 0, b+24)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if e1&64 != 0 {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto q
	}
	Fn28045(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, 9087067, 2, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	e5 = Fn9648(m, c, B, b+208, 1, 0, b+16)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if e7&64 != 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(B)))
	aY = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto r
	}
	Fn28045(m, B)
	a = m.M
r:
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a0
	e9 = *(*int32)(unsafe.Add(a, _consts[2]))
	C = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, 9009961, aZ, a0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	fb = Fn9648(m, c, C, b+184, 1, 0, b+8)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if fd&64 != 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	a1 = fe - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto s
	}
	Fn28045(m, C)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	D = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, 9108426, 6, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	fh = Fn9648(m, c, D, b+160, 1, 0, b)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if fj&64 != 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = fk - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto t
	}
	Fn28045(m, D)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3242
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	fl = Fn4326(m, 22763952)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != -1 {
		goto W
	}
	a3 = -1
X:
	m.G0 = b + 944
	return a3
a:
	return 0
u:
	I = 6
	goto v
w:
	K = 6
	goto x
y:
	Q = 6
	goto z
A:
	S = 6
	goto B
C:
	Y = 6
	goto D
E:
	aa = 6
	goto F
G:
	af = 6
	goto H
I:
	ah = 6
	goto J
K:
	an = 6
	goto L
M:
	ap = 6
	goto N
O:
	au = 6
	goto P
Q:
	aw = 6
	goto R
S:
	aB = 6
	goto T
U:
	aD = 6
	goto V
W:
	fn = *(*int32)(unsafe.Add(a, _consts[3]))
	fo = Fn4328(m, 22763952, fn)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	a3 = fo
	goto X
}
func Fn5447(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, p, q, i, r, f, s, t, j, u, v, k, c, g int32
	var l, w, x, y, h, z, A, B, C, D, E, F, G, H, n, I int32
	var J, d int32
	e = 0
	o = m.G0
	b = o - 4112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == e {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto e
	}
	i = 1
f:
	Fn5445(m, b, i, 9090847, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn5446(m, b, j+16, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == k {
		d = k
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 0
	w = Fn5448(m, l0, l, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn9245(m, y, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < h {
		goto i
	}
j:
	if g < 0 {
		goto d
	}
	if g == h {
		goto k
	}
d:
	Fn9443(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = -1
b:
	m.G0 = b + 4112
	return d
e:
	i = 2
	goto f
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn5446(m, b, f+16, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
l:
	d = 0
	goto b
k:
	Fn9443(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn5449(m, l0, b, 4095, b+4108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if F^20267|(G^75) == 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if H != 45 {
		goto c
	}
	n = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Fn5450(m, l0, b|n, I-n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = A + h
	goto j
}
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, q, X, Y, Z, aa, ab, ac, r, ad, ae, b, j, af, c, ag int32
	var ah, ai, aj, s, ak, al, k, t, u, am, l, n, an, ao, ap, aq int32
	var g, v, w, x, ar, y, z, A, B, as, at, C, au, D, E, F int32
	var o, av, aw, G, ax, H, I, J, K, ay, L, az, N, O, P, Q int32
	var R, d, aA, f, S, T, U, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, V, aL, e, W, aM, aN, p, aO, aP, aQ, h int32
	_, _, _, _ = Z, ah, aM, aP
	i = 0
	if l0 == i {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if X != -1 {
		goto h
	}
e:
	if l2 != 0 {
		h = -1
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = Fn9987(m, Y, 8916751, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return -1
d:
	return h
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	ab = Fn9242(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		h = i
		goto d
	}
	r = 8854475
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+120)))
	if ad == 1 {
		e = r
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ae != 0 {
		e = r
		goto b
	}
	b = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = 8438649
	if l1 != 0 {
		e = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af == 0 {
		e = j
		goto b
	}
	c = i
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto j
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aj - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto r
	}
	k = s
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(t) < uint32(k) {
		goto t
	}
	u = k
u:
	d = u
c:
	if d != 0 {
		goto v
	}
w:
	aB = Fn5453(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = Fn9242(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto f
	}
	aG = Fn5447(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aI == 0 {
		goto g
	}
	aJ = Fn5454(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto g
	}
	e = 8753326
b:
	W = 1
	aM = Fn5452(m, l0, W, W)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if l2 != 0 {
		h = p
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = Fn9987(m, aO, e, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		h = p
		goto d
	}
a:
	return 0
y:
	e = j
	goto b
j:
	ah = Fn5452(m, l0, 1, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto k
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(P) < uint32(Q) {
		goto z
	}
	R = Q
A:
	d = R
	goto c
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = Fn4981(m, 0, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(N) < uint32(L) {
		goto B
	}
	O = L
C:
	d = O
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 10
	if uint32(H) <= uint32(c) {
		goto D
	}
	I = c
E:
	J = ax << (uint(I) % 32)
	if uint32(G) < uint32(J) {
		goto F
	}
	K = J
G:
	d = K
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = 10
	if uint32(D) <= uint32(c) {
		goto H
	}
	E = c
I:
	F = au << (uint(E) % 32)
	if uint32(C) < uint32(F) {
		goto J
	}
	o = F
K:
	av = Fn4981(m, 0, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = int32(uint32(o)>>1) + int32(uint32(av)>>1)
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 10
	if uint32(y) <= uint32(c) {
		goto L
	}
	z = c
M:
	A = ar << (uint(z) % 32)
	if uint32(x) < uint32(A) {
		goto N
	}
	B = A
O:
	as = Fn4981(m, 0, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	goto c
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = am * 3
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) < uint32(n) {
		goto P
	}
	ap = Fn4981(m, n, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = ap
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(v) < uint32(g) {
		goto R
	}
	w = g
S:
	d = w
	goto c
r:
	ak = Fn4981(m, 0, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = ak
	goto s
t:
	u = t
	goto u
P:
	an = Fn4981(m, l, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = an
	goto Q
R:
	w = v
	goto S
L:
	z = y
	goto M
N:
	B = x
	goto O
H:
	E = D
	goto I
J:
	o = C
	goto K
D:
	I = H
	goto E
F:
	K = G
	goto G
B:
	O = N
	goto C
z:
	R = P
	goto A
v:
	aA = m.G0
	f = aA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = 1000000
	T = base.I32_div_u_s(d, S)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(T)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = (d - T*S) * 1000
	U = Fn27774(m, f)
	a = m.M
	if U != 0 {
		goto T
	}
U:
	m.G0 = f + 16
	goto w
T:
	*(*int32)(unsafe.Add(a, _consts[6])) = U
	goto U
f:
	V = c + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(V) < uint32(aL) {
		c = V
		goto i
	}
	goto y
x:
	e = 8753359
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	return 0
}
func Fn5449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, d, e, q, r, s, t, f, u int32
	var v, w, x, y, z, A, B, g, h, c int32
	_, _, _, _ = q, s, u, x
	i = m.G0
	b = i - 32
	m.G0 = b
	j = Fn5448(m, l0, 1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		c = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn9249(m, l, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = z + A
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = B - 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(h)
	c = h
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = p + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	s = Fn9116(m, l1, l2, 8953641, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	f = 1
	u = Fn5452(m, l0, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn9987(m, w, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	q = Fn9116(m, l1, l2, 8565787, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5453(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, ca, b, cb, cc, cd, ce, C, V, cf, az, cg, ch, h, D, ci int32
	var cj, ck, aA, W, aB, aC, cl, aD, aE, aF, cm, aG, aH, aI, cn, co int32
	var aJ, aK, E, cp, cq, cr, c, cs, ct, X, aL, cu, q, Y, aM, cv int32
	var aN, cw, cx, cy, F, cz, cA, cB, G, aO, cC, aP, aQ, cD, cE, cF int32
	var cG, aR, Z, r, aS, cH, aT, aa, H, I, aU, aV, aW, s, J, aX int32
	var aY, aZ, cI, a0, cJ, ab, ac, a1, cK, a2, a3, cL, ad, K, cM, cN int32
	var a4, cO, a5, cP, ae, cQ, cR, a6, cS, cT, af, cU, t, cV, cW, cX int32
	var a7, L, cY, cZ, c0, ag, c1, a8, c2, c3, c4, ah, c5, c6, a9, N int32
	var ba, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, ai, aj, u, dn, f, do, bb, bc, ak, i, al, v, bd, am, be int32
	var bf, O, P, bg, bh, dp, dq, dr, Q, w, an, bi, bj, bk, ds, bl int32
	var bm, bn, bo, bp, ao, bq, br, bs, bt, dt, bu, ap, bv, du, dv, bw int32
	var aq, j, ar, x, bx, as, by, bz, R, S, bA, bB, dw, bC, k, bD int32
	var dx, dy, dz, bE, dA, dB, l, bF, dC, bG, dD, g, dE, dF, at, dG int32
	var y, dH, dI, dJ, dK, bH, bI, dL, dM, dN, dO, n, d, bJ, bK, bL int32
	var bM, bN, bO, dP, bP, dQ, bQ, dR, bR, dS, dT, T, z, au, o, p int32
	var bS, dU, bT, dV, A, dW, bU, dX, B, bV, dY, bW, dZ, d0, bX, d1 int32
	var bY, d2, d3, d4, d5, av, d6, d7, bZ, b0, d8, d9, ea, aw, eb, ec int32
	var ed, e int32
	var b1, b2, b3, b4, ee, ef, eg, eh, ei, ej, ek, el, b5, b6, b7, em int64
	var en, ax, ay int64
	var eo, b8, b9 float64
	_, _, _, _, _, _, _, _ = cc, cg, cV, cX, dx, dH, d9, ec
	U = 0
	ca = m.G0
	b = ca - 1536
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
		goto u
	}
v:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = ce + 16
	V = Fn28030(m, C, 9215678)
	a = m.M
	if V == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V - C
	cg = Fn9116(m, b+120, 8, 8558284, b+96)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	h = V + 3
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ci == 47 {
		goto y
	}
	if D != 0 {
		W = D
		goto k
	}
	aA = 6379
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	W = aA
k:
	aB = 58
	aC = Fn28014(m, h, aB)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cl == aB {
		goto z
	}
	aD = 0
A:
	if aD != 0 {
		goto B
	}
	aI = 8953558
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 120
	cn = Fn9116(m, b+128, 1024, aI, b+80)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aJ = 1
	aK = cn
D:
	E = 0
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if cp != 1 {
		n = E
		d = E
		goto e
	}
	cq = Fn11418(m, 8929623, 30)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto E
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bH != 0 {
		goto F
	}
	eo = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	dN = Fn11854(m, 0, 8773017, b)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	n = E
	d = dN
e:
	b8 = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	ax = base.I64_trunc_sat_f64_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ax
	bJ = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(b8, base.F64_convert_i64_s(ax)), float64(1e+06)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = base.I64_extend_i32_s(bJ)
	bK = 0
	if d != 0 {
		goto G
	}
	bL = bK
H:
	bM = b + 1184
	if bJ != 0 {
		goto I
	}
	bN = 0
J:
	if ax != 0 {
		goto K
	}
	bO = bN
L:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = Fn9281(m, b+128, aK, bK, 2, bL, bO, dP, b+1160, b+116)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
	if d != 0 {
		goto M
	}
	T = bP
N:
	if T == 0 {
		goto O
	}
	if n != 0 {
		goto P
	}
Q:
	if aJ != 0 {
		goto R
	}
	av = T
S:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(av)+64)))
	d7 = d6 | 16
	*(*uint16)(unsafe.Add(a, uint32(av)+64)) = uint16(d7)
	b9 = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	ay = base.I64_trunc_sat_f64_s(b9)
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ay
	bZ = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(b9, base.F64_convert_i64_s(ay)), float64(1e+06)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = base.I64_extend_i32_s(bZ)
	b0 = 0
	if base.B2i32(bZ == b0)&base.B2i32(ay == 0) == b0 {
		goto T
	}
l:
	aw = 0
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = Fn9243(m, eb, 3, aw, aw)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	e = aw
c:
	m.G0 = b + 1536
	return e
u:
	cc = Fn5452(m, l0, 0, 1)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		goto v
	}
a:
	return 0
w:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cf != 0 {
		goto U
	}
	az = 7365492
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	h = C
	goto x
U:
	az = 7107443
	goto V
y:
	if 0 < D {
		W = D
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cj = Fn9116(m, b+128, 1024, 8562137, b - -64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aJ = U
	aK = cj
	goto D
z:
	aD = aC
	goto A
B:
	aE = 91
	aF = Fn28014(m, h, aE)
	a = m.M
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cm == aE {
		goto W
	}
	aG = 0
X:
	if aG != 0 {
		goto Y
	}
	aH = 8953750
Z:
	aI = aH
	goto C
W:
	aG = aF
	goto X
Y:
	aH = 8953558
	goto Z
E:
	c = Fn5455(m, l0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct != 0 {
		goto aa
	}
ab:
	bE = Fn11418(m, 8475635, 31)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bE <= 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dB < bE {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l != 0 {
		goto ac
	}
ad:
	g = Fn9467(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g
	ej = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ek
	el = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = el
	e = -1
	goto c
aa:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = X
	if X != 0 {
		goto ae
	}
	aL = 0
af:
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q != 0 {
		goto ag
	}
ah:
	F = 0
	base.MemoryFill(m, b+1184, F, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = Fn9243(m, cz, 12, F, F)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = Fn11418(m, 8390376, 32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if 0 < aO {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	K = 0
	cM = Fn11418(m, 8511509, 34)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		e = K
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a4 != 0 {
		goto ak
	}
al:
	af = b + 1520
	cU = m.G0
	t = cU - 16
	m.G0 = t
	if af != 0 {
		goto am
	}
an:
	m.G0 = t + 16
	cX = 25551028
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = a7 + 1
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(ee)
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(ef)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	L = Fn9116(m, b+1440, 64, 8416870, b+48)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn5445(m, b+1168, 1, 9068399, 4)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn5446(m, b+1168, b+1440, L)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+1172))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+1168))
	a8 = 0
	c2 = Fn5448(m, l0, a8, a8)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto ao
	}
ap:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1168))
	if a9 != 0 {
		ba = a9
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1172)) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bD != 0 {
		goto aq
	}
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dz - 1
	goto ab
ae:
	aL = X + 8
	goto af
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Y != 0 {
		goto as
	}
	aM = c
at:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aN != 0 {
		goto au
	}
av:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cx != 0 {
		goto aw
	}
	Fn9443(m, q)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
ax:
	goto ah
as:
	aM = Y
	goto at
au:
	m.T0[aN].(func(*base.Module, int32))(m, q+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto av
aw:
	Fn28045(m, q)
	a = m.M
	goto ax
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(G)+120))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+116))
	if aQ < aP {
		goto ay
	}
az:
	cF = Fn9143(m, G, 536870915, b+1516, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == -1 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1516))
	if aR == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = 12289
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = aR
	Z = b + 1520
	r = 1
	aS = Fn11418(m, 8437370, 32)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aT = 0
	if aT < aS {
		goto aA
	}
	aa = aT
aB:
	H = Z
	I = 1
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 <= aU {
		goto aD
	}
	if uint32(I) < uint32(r) {
		goto p
	}
aE:
	cL = Fn12033(m, Z, r, aa)
	a = m.M
	ad = cL
q:
	if ad != 0 {
		goto b
	}
	goto aj
ay:
	if aO == 1 {
		goto b
	}
	cD = Fn9253(m, G, aP-aQ, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == -1 {
		goto b
	}
	goto az
aA:
	aa = aS
	goto aB
p:
	H = H + 8
	I = I + 1
	goto aC
r:
	if aV == aW {
		goto aE
	}
	s = Fn28044(m, 8)
	a = m.M
	if s != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
	ad = -1
	goto q
aD:
	aV = Fn12040(m, aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(r) <= uint32(I) {
		goto r
	}
	if aV != aW {
		goto r
	}
	goto p
aF:
	J = 0
	aX = r
aG:
	aY = J + s
	b1 = *(*int64)(unsafe.Add(a, uint32(Z+J)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = b1
	aZ = base.I32_wrap_i64(b1)
	if 0 <= aZ {
		goto aH
	}
aI:
	a0 = aX - 1
	if a0 != 0 {
		J = J + 8
		aX = a0
		goto aG
	}
	cJ = Fn12033(m, s, r, aa)
	a = m.M
	ab = s + 6
	ac = b + 1526
	a1 = 1
aJ:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(cK)
	a2 = 8
	a3 = a1 - 1
	if a3 != 0 {
		ab = ab + a2
		ac = ac + a2
		a1 = a3
		goto aJ
	}
	Fn28045(m, s)
	a = m.M
	ad = cJ
	goto q
aH:
	cI = Fn12040(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY))) = cI
	goto aI
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cO != 0 {
		goto aK
	}
	a5 = 1
aL:
	Fn5445(m, b+1168, a5, 9090847, 4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae != 0 {
		goto aM
	}
aN:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn5446(m, b+1168, a6+16, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto al
aK:
	a5 = 2
	goto aL
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn5446(m, b+1168, ae+16, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aN
am:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	cV = Fn27780(m, 0, 1000, t+8)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	b3 = 1000000000
	b4 = base.I64_div_u_s(b2, b3)
	*(*int64)(unsafe.Add(a, uint32(af))) = b4
	cW = base.I32_div_u_s(base.I32_wrap_i64(b2-b4*b3), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(cW)
	goto an
aO:
	if N != 0 {
		goto aP
	}
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+1172)) = 0
	c9 = Fn5449(m, l0, b+1184, 255, b+1164)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 < 0 {
		goto b
	}
	if a4 != 0 {
		goto aR
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+1187))
	if dl^1095716397|(dm^1213486401) == 0 {
		e = K
		goto c
	}
aS:
	ai = b + 1184
	aj = b + 1440
	u = 0
	dn = m.G0
	f = dn - 272
	m.G0 = f
	base.MemoryFill(m, f+16, u, int32(256))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if do == 1 {
		goto aT
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dr != 36 {
		k = u
		goto d
	}
	Q = b + 1185
s:
	w = Q + 1
	an = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	bi = an & 255
	if bi == 32 {
		Q = w
		goto s
	}
	if 4294967290 < uint32(an-14) {
		Q = w
		goto s
	}
	bj = 1
	switch bi - 43 {
	case 0:
		bk = bj
		goto t
	default:
	case 2:
		goto aU
	}
	bl = w - 1
	bm = an
	bn = bj
aV:
	bo = 0
	bp = bm - 48
	if uint32(bp) <= 9 {
		goto aW
	}
	ap = bo
aX:
	if bn != 0 {
		goto aY
	}
	bv = ap
aZ:
	if bv != L {
		k = u
		goto d
	}
	du = Fn5449(m, l0, f+16, 255, f+12)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		k = u
		goto d
	}
	if L == 0 {
		goto a0
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bw == 0 {
		goto a1
	}
	aq = f + 17
	j = aj
	ar = L - 1
	x = bw
a2:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != bx {
		R = j
		S = x
		goto f
	}
	if bx == 0 {
		R = j
		S = x
		goto f
	}
	if ar == 0 {
		R = j
		S = x
		goto f
	}
	as = 1
	by = j + as
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bz != 0 {
		aq = aq + as
		j = by
		ar = ar - as
		x = bz
		goto a2
	}
	R = by
	S = 0
f:
	bA = R
	bB = S
a3:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bC = bB - dw
a4:
	k = base.B2i32(bC == 0)
d:
	m.G0 = f + 272
	if k != 0 {
		e = K
		goto c
	}
	goto b
n:
	Fn9443(m, ba)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 0
	goto o
a5:
	N = *(*int32)(unsafe.Add(a, uint32(b)+1168))
	if 0 <= ag {
		goto aO
	}
	if N == 0 {
		goto o
	}
	ba = N
	goto n
ao:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = Fn9245(m, c4, c1, ag)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if 0 < ah {
		goto a6
	}
a7:
	if ah == ag {
		goto a5
	}
	goto ap
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c6 + ah
	goto a7
aP:
	Fn9443(m, N)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 0
	goto aQ
aR:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1184)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1186)))
	if db^20267|(dc^75) != 0 {
		goto a8
	}
a9:
	dd = Fn5449(m, l0, b+1184, 255, b+1164)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	goto aS
ba:
	df = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1187))
	if df^1095716397|(dg^1213486401) != 0 {
		goto b
	}
	dh = Fn5449(m, l0, b+1184, 255, b+1164)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh < 0 {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+1187))
	if dj^1095716397|(dk^1213486401) != 0 {
		goto b
	}
	e = K
	goto c
a8:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1197))
	if eg^7596520477566321965|(eh^8389754700977958501)|(ei^5211884406980243045) != 0 {
		goto ba
	}
	goto a9
aT:
	bb = 8885610
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bc == 0 {
		goto bb
	}
	ak = b + 1185
	i = bb
	al = 19
	v = bc
bc:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v != bd {
		O = i
		P = v
		goto g
	}
	if bd == 0 {
		O = i
		P = v
		goto g
	}
	if al == 0 {
		O = i
		P = v
		goto g
	}
	am = 1
	be = i + am
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bf != 0 {
		ak = ak + am
		i = be
		al = al - am
		v = bf
		goto bc
	}
	O = be
	P = 0
g:
	bg = O
	bh = P
bd:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bh-dp != 0 {
		k = u
		goto d
	}
	dq = Fn28030(m, ai, aj)
	a = m.M
	k = base.B2i32(dq != 0)
	goto d
bb:
	bg = bb
	bh = 0
	goto bd
t:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	bl = w
	bm = ds
	bn = bk
	goto aV
aU:
	bk = 0
	goto t
aW:
	ao = bl + 1
	bq = bp
	br = bo
be:
	bs = 10
	bt = br*bs - bq
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bu = dt - 48
	if uint32(bu) < uint32(bs) {
		ao = ao + 1
		bq = bu
		br = bt
		goto be
	}
	ap = bt
	goto aX
aY:
	bv = 0 - ap
	goto aZ
a0:
	bC = 0
	goto a4
a1:
	bA = aj
	bB = 0
	goto a3
aq:
	dx = Fn9235(m, bD, 19)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto ar
m:
	at = b + 1184
	dG = m.G0
	y = dG - 16
	m.G0 = y
	if at != 0 {
		goto bf
	}
bg:
	m.G0 = y + 16
	em = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(en)
	dJ = Fn11854(m, 0, 8890256, b+32)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	n = c
	d = dJ
	goto e
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bF&64 != 0 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = dC - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto h
	}
	if bF&128 != 0 {
		goto bh
	}
	Fn9443(m, l)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto ad
bh:
	Fn28045(m, l)
	a = m.M
	goto h
bf:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	dH = Fn27780(m, 0, 1000, y+8)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	b6 = 1000000000
	b7 = base.I64_div_u_s(b5, b6)
	*(*int64)(unsafe.Add(a, uint32(at))) = b7
	dI = base.I32_div_u_s(base.I32_wrap_i64(b5-b7*b6), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(dI)
	goto bg
F:
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	dL = Fn11854(m, 0, 8561042, b+bI)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	n = E
	d = dL
	goto e
G:
	bL = d + 16
	goto H
I:
	bN = bM
	goto J
K:
	bO = bM
	goto L
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bQ&64 != 0 {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = dR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto i
	}
	if bQ&128 != 0 {
		goto bi
	}
	Fn9443(m, d)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
i:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = dT
	goto N
bi:
	Fn28045(m, d)
	a = m.M
	goto i
O:
	z = -1
	au = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if au == 0 {
		e = z
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(au)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if p != 0 {
		goto bj
	}
bk:
	if 0 < o {
		goto bl
	}
bm:
	B = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bV&64 != 0 {
		e = z
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	bW = dY - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		e = z
		goto c
	}
	if bV&128 != 0 {
		goto bn
	}
	Fn9443(m, B)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	e = z
	goto c
bj:
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bS&64 != 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = dU - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto j
	}
	if bS&128 != 0 {
		goto bo
	}
	Fn9443(m, p)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto bk
bo:
	Fn28045(m, p)
	a = m.M
	goto j
bl:
	A = Fn9490(m, o&2147483640+24)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	bU = A + 16
	if o != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = A
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(o+bU))) = uint8(dX)
	goto bm
bp:
	base.MemoryCopy(m, bU, au+16, o)
	goto bq
bn:
	Fn28045(m, B)
	a = m.M
	e = z
	goto c
P:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = d0 + 1
	goto Q
R:
	bX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = 1
	d2 = Fn12023(m, d1, 6, bY, b+112, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	d4 = Fn12023(m, d3, 2147483647, 9, l0+159, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = d5
	goto S
T:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d9 = Fn9243(m, d8, 4, 0, b+1440)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5454(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, l, e, n, c, f, o, p, y, g, z, A, d, q int32
	var h, r, s, B, i, C, j, D, t, E, F, G, k, H, I, J int32
	var K, L, N, O, P, Q, R, S, u, T, U, v int32
	w = m.G0
	b = w - 4128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Fn5445(m, b, 1, 9030557, 6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = b + 47
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e < 0 {
		goto d
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
	d = e
	q = l
e:
	h = q - 1
	r = 10
	s = base.I32_div_u_s(d, r)
	B = d - s*r | 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(B)
	if 9 < uint32(d) {
		d = s
		q = h
		goto e
	}
	i = h
f:
	Fn5446(m, b, i, l-i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	t = 0
	E = Fn5448(m, l0, t, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn9245(m, G, D, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < k {
		goto g
	}
h:
	if j < 0 {
		goto c
	}
	if j == k {
		goto i
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	v = -1
j:
	m.G0 = b + 4128
	return v
a:
	return 0
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(n)
	c = n - e
	f = b + 46
k:
	o = 10
	p = base.I32_div_u_s(c, o)
	y = c - p*o | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(y)
	g = f - 1
	if 9 < uint32(c) {
		c = p
		f = g
		goto k
	}
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	i = g
	goto f
l:
	v = 0
	goto j
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn5449(m, l0, b+16, 4095, b+4124)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if Q^20267|(R^75) == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S != 45 {
		goto b
	}
	u = 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	Fn5450(m, l0, b+16|u, T-u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = I + k
	goto h
}
func Fn7776(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var du, e, dk, an, j, bx, ao, ap, by, dl, dm, k, aq, bz, l, bA int32
	var dn, c, n, ar, bB, bC, o, p, as, do, q, at, bD, r, s, t int32
	var au, u, v, bE, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, av, al, am, aw int32
	var ax, ay, az, aA, bF, bG, bH, bI, bJ, dp, dq, dr, a, f, bK, b int32
	var aB, aC, bL, aD, bM, bN, aE, aF, bO, bP, aG, aH, bQ, aI, bR, bS int32
	var aJ, aK, bT, bU, aL, aM, bV, aN, bW, bX, aO, aP, bY, bZ, aQ, aR int32
	var aS, b0, b1, b2, b3, b4, b5, g, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aT, aU, cG, aV int32
	var h, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, cH, bw, cI, cJ, i, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ds, di, dj, dt int32
	du = m.G0
	e = du + -64
	m.G0 = e
	dk = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(d, uint32(l0)))
	ap = 0
	for {
		by = *(*int32)(unsafe.Add(d, uint32(l1+ap)))
		dl = 8
		*(*int32)(unsafe.Add(d, uint32(ap+e))) = int32(uint32((by^base.I32_rotr(by, int32(16)))&-16711936)>>(uint(dl)%32)) ^ base.I32_rotr(by, dl)
		dm = ap + 4
		if dm != 64 {
			ap = dm
			continue
		}
		break
		break
	}
	k = *(*int32)(unsafe.Add(d, uint32(e)+56))
	aq = *(*int32)(unsafe.Add(d, uint32(e)+32))
	bz = *(*int32)(unsafe.Add(d, uint32(e)+24))
	l = *(*int32)(unsafe.Add(d, uint32(e)+52))
	bA = *(*int32)(unsafe.Add(d, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(d, uint32(e)))
	c = 1
	n = base.I32_rotl(l^(bA^dn^aq), c)
	ar = *(*int32)(unsafe.Add(d, uint32(e)+44))
	bB = *(*int32)(unsafe.Add(d, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(d, uint32(e)+12))
	o = base.I32_rotl(n^(ar^(bB^bC)), c)
	p = base.I32_rotl(k^(aq^bz)^o, c)
	as = *(*int32)(unsafe.Add(d, uint32(e)+36))
	do = *(*int32)(unsafe.Add(d, uint32(e)+4))
	q = base.I32_rotl(as^(bC^do)^k, c)
	at = *(*int32)(unsafe.Add(d, uint32(e)+48))
	bD = *(*int32)(unsafe.Add(d, uint32(e)+16))
	r = base.I32_rotl(q^(at^(bz^bD)), c)
	s = base.I32_rotl(ar^as^q^p, c)
	t = base.I32_rotl(s^(k^at^r), c)
	au = *(*int32)(unsafe.Add(d, uint32(e)+40))
	u = *(*int32)(unsafe.Add(d, uint32(e)+60))
	v = base.I32_rotl(u^(bA^bD^au), c)
	bE = *(*int32)(unsafe.Add(d, uint32(e)+28))
	w = base.I32_rotl(v^(bE^bB^l), c)
	x = base.I32_rotl(au^aq^n^w, c)
	y = base.I32_rotl(x^(l^ar^o), c)
	z = base.I32_rotl(y^(n^k^p), c)
	A = base.I32_rotl(z^(q^o^s), c)
	B = base.I32_rotl(p^r^t^A, c)
	C = base.I32_rotl(as^bE^u^r, c)
	D = base.I32_rotl(C^(au^at^v), c)
	E = base.I32_rotl(q^u^C^t, c)
	F = base.I32_rotl(D^(r^v)^E, c)
	G = base.I32_rotl(s^C^E^B, c)
	H = base.I32_rotl(G^(t^D^F), c)
	I = base.I32_rotl(l^u^w^D, c)
	J = base.I32_rotl(I^(n^v^x), c)
	K = base.I32_rotl(J^(o^w^y), c)
	L = base.I32_rotl(K^(p^x^z), c)
	N = base.I32_rotl(L^(s^y^A), c)
	O = base.I32_rotl(N^(t^z^B), c)
	P = base.I32_rotl(O^(A^E^G), c)
	Q = base.I32_rotl(B^F^H^P, c)
	R = base.I32_rotl(w^C^I^F, c)
	S = base.I32_rotl(R^(x^D^J), c)
	T = base.I32_rotl(E^I^R^H, c)
	U = base.I32_rotl(S^(F^J)^T, c)
	V = base.I32_rotl(G^R^T^Q, c)
	W = base.I32_rotl(V^(H^S^U), c)
	X = base.I32_rotl(y^I^K^S, c)
	Y = base.I32_rotl(X^(z^J^L), c)
	Z = base.I32_rotl(Y^(A^K^N), c)
	aa = base.I32_rotl(Z^(B^L^O), c)
	ab = base.I32_rotl(aa^(G^N^P), c)
	ac = base.I32_rotl(ab^(H^O^Q), c)
	ad = base.I32_rotl(ac^(P^T^V), c)
	ae = base.I32_rotl(Q^U^W^ad, c)
	*(*int32)(unsafe.Add(d, uint32(e))) = ae
	af = base.I32_rotl(K^R^X^U, c)
	ag = base.I32_rotl(L^S^Y^af, c)
	ah = base.I32_rotl(ag^(N^X^Z), c)
	ai = base.I32_rotl(T^X^af^W, c)
	aj = base.I32_rotl(ai^(U^Y^ag), c)
	ak = base.I32_rotl(af^Z^ah^aj, c)
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = ak
	av = base.I32_rotl(V^af^ai^ae, c)
	*(*int32)(unsafe.Add(d, uint32(e)+12)) = av
	al = base.I32_rotl(O^Y^aa^ah, c)
	am = base.I32_rotl(al^(P^Z^ab), c)
	aw = base.I32_rotl(am^(Q^aa^ac), c)
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = aw
	ax = base.I32_rotl(aa^ag^al^ak, c)
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = ax
	ay = base.I32_rotl(V^ab^ad^aw, c)
	*(*int32)(unsafe.Add(d, uint32(e)+20)) = ay
	az = base.I32_rotl(ab^ah^am^ax, c)
	*(*int32)(unsafe.Add(d, uint32(e)+28)) = az
	aA = base.I32_rotl(W^ag^aj^av, c)
	*(*int32)(unsafe.Add(d, uint32(e)+24)) = aA
	bF = base.I32_rotl(W^ac^ae^ay, c)
	*(*int32)(unsafe.Add(d, uint32(e)+32)) = bF
	bG = base.I32_rotl(ah^ai^ak^aA, c)
	*(*int32)(unsafe.Add(d, uint32(e)+36)) = bG
	bH = base.I32_rotl(ad^ai^av^bF, c)
	*(*int32)(unsafe.Add(d, uint32(e)+44)) = bH
	bI = base.I32_rotl(ac^al^aw^az, c)
	*(*int32)(unsafe.Add(d, uint32(e)+40)) = bI
	bJ = base.I32_rotl(aj^al^ax^bG, c)
	*(*int32)(unsafe.Add(d, uint32(e)+48)) = bJ
	dp = base.I32_rotl(ak^am^az^bJ, c)
	*(*int32)(unsafe.Add(d, uint32(e)+60)) = dp
	dq = base.I32_rotl(ae^aj^aA^bH, c)
	*(*int32)(unsafe.Add(d, uint32(e)+56)) = dq
	dr = base.I32_rotl(ad^am^ay^bI, c)
	*(*int32)(unsafe.Add(d, uint32(e)+52)) = dr
	a = 5
	f = 1518500249
	bK = dn + (base.I32_rotl(ao, a) + dk + ((j^an)&bx ^ an)) + f
	b = 30
	aB = base.I32_rotl(bK, b)
	aC = base.I32_rotl(bx, b)
	bL = do + (an + ((aC^j)&ao ^ j)) + base.I32_rotl(bK, a) + f
	aD = base.I32_rotl(ao, b)
	bM = bA + j + (bK&(aC^aD) ^ aC) + base.I32_rotl(bL, a) + f
	bN = bC + aC + (bL&(aB^aD) ^ aD) + base.I32_rotl(bM, a) + f
	aE = base.I32_rotl(bM, b)
	aF = base.I32_rotl(bL, b)
	bO = aD + bD + (bM&(aB^aF) ^ aB) + base.I32_rotl(bN, a) + f
	bP = bB + aB + (bN&(aE^aF) ^ aF) + base.I32_rotl(bO, a) + f
	aG = base.I32_rotl(bP, b)
	aH = base.I32_rotl(bN, b)
	bQ = aF + bz + (bO&(aE^aH) ^ aE) + base.I32_rotl(bP, a) + f
	aI = base.I32_rotl(bO, b)
	bR = aE + bE + (bP&(aI^aH) ^ aH) + base.I32_rotl(bQ, a) + f
	bS = aq + aH + (bQ&(aG^aI) ^ aI) + base.I32_rotl(bR, a) + f
	aJ = base.I32_rotl(bR, b)
	aK = base.I32_rotl(bQ, b)
	bT = aI + as + (bR&(aK^aG) ^ aG) + base.I32_rotl(bS, a) + f
	bU = au + aG + (bS&(aJ^aK) ^ aK) + base.I32_rotl(bT, a) + f
	aL = base.I32_rotl(bU, b)
	aM = base.I32_rotl(bS, b)
	bV = aK + ar + (bT&(aM^aJ) ^ aJ) + base.I32_rotl(bU, a) + f
	aN = base.I32_rotl(bT, b)
	bW = aJ + at + (bU&(aN^aM) ^ aM) + base.I32_rotl(bV, a) + f
	bX = l + aM + (bV&(aL^aN) ^ aN) + base.I32_rotl(bW, a) + f
	aO = base.I32_rotl(bW, b)
	aP = base.I32_rotl(bV, b)
	bY = k + aN + (bW&(aL^aP) ^ aL) + base.I32_rotl(bX, a) + f
	bZ = u + aL + (bX&(aO^aP) ^ aP) + base.I32_rotl(bY, a) + f
	aQ = base.I32_rotl(bZ, b)
	aR = base.I32_rotl(bY, b)
	aS = base.I32_rotl(bX, b)
	b0 = n + aP + (bY&(aS^aO) ^ aO) + base.I32_rotl(bZ, a) + f
	b1 = q + aO + (bZ&(aR^aS) ^ aS) + base.I32_rotl(b0, a) + f
	b2 = base.I32_rotl(b1, b)
	b3 = base.I32_rotl(b0, b)
	b4 = aS + v + (b0&(aQ^aR) ^ aR) + base.I32_rotl(b1, a) + f
	b5 = aR + o + (b1&(aQ^b3) ^ aQ) + base.I32_rotl(b4, a) + f
	g = 1859775393
	b6 = r + aQ + (b2 ^ b3 ^ b4) + base.I32_rotl(b5, a) + g
	b7 = base.I32_rotl(b6, b)
	b8 = base.I32_rotl(b5, b)
	b9 = base.I32_rotl(b4, b)
	ca = b3 + w + (b9 ^ b2 ^ b5) + base.I32_rotl(b6, a) + g
	cb = p + b2 + (b8 ^ b9 ^ b6) + base.I32_rotl(ca, a) + g
	cc = base.I32_rotl(cb, b)
	cd = base.I32_rotl(ca, b)
	ce = b9 + C + (b7 ^ b8 ^ ca) + base.I32_rotl(cb, a) + g
	cf = b8 + x + (b7 ^ cd ^ cb) + base.I32_rotl(ce, a) + g
	cg = s + b7 + (cc ^ cd ^ ce) + base.I32_rotl(cf, a) + g
	ch = base.I32_rotl(cg, b)
	ci = base.I32_rotl(cf, b)
	cj = base.I32_rotl(ce, b)
	ck = cd + D + (cj ^ cc ^ cf) + base.I32_rotl(cg, a) + g
	cl = cc + y + (ci ^ cj ^ cg) + base.I32_rotl(ck, a) + g
	cm = base.I32_rotl(cl, b)
	cn = base.I32_rotl(ck, b)
	co = cj + t + (ch ^ ci ^ ck) + base.I32_rotl(cl, a) + g
	cp = ci + I + (ch ^ cn ^ cl) + base.I32_rotl(co, a) + g
	cq = z + ch + (cm ^ cn ^ co) + base.I32_rotl(cp, a) + g
	cr = base.I32_rotl(cq, b)
	cs = base.I32_rotl(cp, b)
	ct = base.I32_rotl(co, b)
	cu = cn + E + (ct ^ cm ^ cp) + base.I32_rotl(cq, a) + g
	cv = cm + J + (cs ^ ct ^ cq) + base.I32_rotl(cu, a) + g
	cw = base.I32_rotl(cv, b)
	cx = base.I32_rotl(cu, b)
	cy = ct + A + (cr ^ cs ^ cu) + base.I32_rotl(cv, a) + g
	cz = cs + F + (cr ^ cx ^ cv) + base.I32_rotl(cy, a) + g
	cA = K + cr + (cw ^ cx ^ cy) + base.I32_rotl(cz, a) + g
	cB = base.I32_rotl(cA, b)
	cC = base.I32_rotl(cy, b)
	cD = cx + B + (cC ^ cw ^ cz) + base.I32_rotl(cA, a) + g
	cE = base.I32_rotl(cz, b)
	cF = cw + R + (cC ^ cE ^ cA) + base.I32_rotl(cD, a) + g
	aT = L + cC + (cD ^ (cB ^ cE)) + base.I32_rotl(cF, a) + g
	aU = base.I32_rotl(cF, b)
	cG = base.I32_rotl(cD, b)
	aV = cE + G + (cG ^ cB ^ cF) + base.I32_rotl(aT, a) + g
	h = 1894007588
	aW = S + cB + ((aT|aU)&cG | aT&aU) + base.I32_rotl(aV, a) - h
	aX = base.I32_rotl(aW, b)
	aY = base.I32_rotl(aT, b)
	aZ = cG + N + ((aV|aY)&aU | aV&aY) + base.I32_rotl(aW, a) - h
	a0 = base.I32_rotl(aV, b)
	a1 = aU + H + ((a0|aW)&aY | a0&aW) + base.I32_rotl(aZ, a) - h
	a2 = X + aY + ((aZ|aX)&a0 | aZ&aX) + base.I32_rotl(a1, a) - h
	a3 = base.I32_rotl(a1, b)
	a4 = base.I32_rotl(aZ, b)
	a5 = a0 + O + ((a1|a4)&aX | a1&a4) + base.I32_rotl(a2, a) - h
	a6 = T + aX + ((a2|a3)&a4 | a2&a3) + base.I32_rotl(a5, a) - h
	a7 = base.I32_rotl(a6, b)
	a8 = base.I32_rotl(a2, b)
	a9 = a4 + Y + ((a5|a8)&a3 | a5&a8) + base.I32_rotl(a6, a) - h
	ba = base.I32_rotl(a5, b)
	bb = a3 + P + ((a6|ba)&a8 | a6&ba) + base.I32_rotl(a9, a) - h
	bc = U + a8 + ((a9|a7)&ba | a9&a7) + base.I32_rotl(bb, a) - h
	bd = base.I32_rotl(bb, b)
	be = base.I32_rotl(a9, b)
	bf = ba + Z + ((bb|be)&a7 | bb&be) + base.I32_rotl(bc, a) - h
	bg = Q + a7 + ((bc|bd)&be | bc&bd) + base.I32_rotl(bf, a) - h
	bh = base.I32_rotl(bg, b)
	bi = base.I32_rotl(bc, b)
	bj = be + af + ((bi|bf)&bd | bi&bf) + base.I32_rotl(bg, a) - h
	bk = base.I32_rotl(bf, b)
	bl = bd + aa + ((bk|bg)&bi | bk&bg) + base.I32_rotl(bj, a) - h
	bm = V + bi + ((bj|bh)&bk | bj&bh) + base.I32_rotl(bl, a) - h
	bn = base.I32_rotl(bl, b)
	bo = base.I32_rotl(bj, b)
	bp = bk + ag + ((bl|bo)&bh | bl&bo) + base.I32_rotl(bm, a) - h
	bq = ab + bh + ((bm|bn)&bo | bm&bn) + base.I32_rotl(bp, a) - h
	br = base.I32_rotl(bq, b)
	bs = base.I32_rotl(bm, b)
	bt = base.I32_rotl(bp, b)
	bu = bo + W + ((bs|bp)&bn | bs&bp) + base.I32_rotl(bq, a) - h
	bv = bn + ah + (bs&(bq|bt) | bq&bt) + base.I32_rotl(bu, a) - h
	cH = base.I32_rotl(bv, b)
	bw = base.I32_rotl(bu, b)
	cI = bs + ac + ((bu|br)&bt | bu&br) + base.I32_rotl(bv, a) - h
	cJ = bt + ai + ((bv|bw)&br | bv&bw) + base.I32_rotl(cI, a) - h
	i = 899497514
	cK = al + br + (cH ^ bw ^ cI) + base.I32_rotl(cJ, a) - i
	cL = base.I32_rotl(cK, b)
	cM = base.I32_rotl(cJ, b)
	cN = base.I32_rotl(cI, b)
	cO = bw + ad + (cN ^ cH ^ cJ) + base.I32_rotl(cK, a) - i
	cP = cH + aj + (cM ^ cN ^ cK) + base.I32_rotl(cO, a) - i
	cQ = base.I32_rotl(cP, b)
	cR = base.I32_rotl(cO, b)
	cS = cN + am + (cL ^ cM ^ cO) + base.I32_rotl(cP, a) - i
	cT = cM + ae + (cR ^ cL ^ cP) + base.I32_rotl(cS, a) - i
	cU = ak + cL + (cQ ^ cR ^ cS) + base.I32_rotl(cT, a) - i
	cV = base.I32_rotl(cU, b)
	cW = base.I32_rotl(cT, b)
	cX = base.I32_rotl(cS, b)
	cY = cR + aw + (cX ^ cQ ^ cT) + base.I32_rotl(cU, a) - i
	cZ = cQ + av + (cW ^ cX ^ cU) + base.I32_rotl(cY, a) - i
	c0 = base.I32_rotl(cZ, b)
	c1 = base.I32_rotl(cY, b)
	c2 = cX + ax + (cV ^ cW ^ cY) + base.I32_rotl(cZ, a) - i
	c3 = cW + ay + (c1 ^ cV ^ cZ) + base.I32_rotl(c2, a) - i
	c4 = aA + cV + (c0 ^ c1 ^ c2) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	c7 = base.I32_rotl(c2, b)
	c8 = c1 + az + (c7 ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	c9 = c0 + bF + (c6 ^ c7 ^ c4) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	db = base.I32_rotl(c8, b)
	dc = c7 + bG + (c5 ^ c6 ^ c8) + base.I32_rotl(c9, a) - i
	dd = c6 + bI + (db ^ c5 ^ c9) + base.I32_rotl(dc, a) - i
	de = bH + c5 + (da ^ db ^ dc) + base.I32_rotl(dd, a) - i
	df = base.I32_rotl(de, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+16)) = dk + df
	dg = base.I32_rotl(dc, b)
	dh = db + bJ + (dg ^ da ^ dd) + base.I32_rotl(de, a) - i
	ds = base.I32_rotl(dh, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+12)) = ds + an
	di = base.I32_rotl(dd, b)
	dj = da + dr + (di ^ dg ^ de) + base.I32_rotl(dh, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+8)) = base.I32_rotl(dj, b) + j
	dt = dg + dq + (di ^ df ^ dh) + base.I32_rotl(dj, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = dt + bx
	*(*int32)(unsafe.Add(d, uint32(l0))) = ao + dp + di + (df ^ ds ^ dj) + base.I32_rotl(dt, a) - i
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e - -64
	return
}
func Fn8159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, b, aA, aB, aC, i, aD, aE, aF, aG, aH, j, aI, x, aJ, aK int32
	var aL, aM, y, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, z, a9, ba, A, bb, bc, bd int32
	var be, bf, bg, s, bh, bi, B, bj, bk, C, bl, bm, bn, D, E, n int32
	var bo, bp, bq, br, bs, F, o, bt, bu, bv, bw, bx, by, bz, bA, e int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, G, cb, cc, H, cd, ce, cf, cg, ch, ci, t, cj int32
	var ck, I, cl, cm, J, cn, co, cp, K, L, d, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, N, v, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, O, cU, cV, cW, cX int32
	var P, cY, f, cZ, Q, c0, c1, c2, c3, c4, c5, R, S, l, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, u, df, g, dg, T, dh, di, dj, dk int32
	var dl, dm, U, k, dn, V, do, dp, dq, dr, ds, h, dt, W, du, dv int32
	var dw, dx, dy, dz, X, Y, c, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, Z, d5, d6, p, d7, d8, d9, ea, eb, aa int32
	var ab, ac, ec, ed, q, ee, ef, eg, eh, ei, ad, ae, ej, ek, r, el int32
	var em, en, eo, ep, af, ag, w int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, eq, er, es, et, eu, ay int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aP, aT, aY, a2, a6, bc, bm, bF, bJ, bN, bR, bV, b0, b4
	_, _, _, _, _, _, _ = b8, ce, co, c2, dj, dr, dw
	az = m.G0
	b = az - 688
	m.G0 = b
	base.MemoryFill(m, b+352, int32(0), int32(332))
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, 8615724, 22, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23092640
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aB
	i = Fn9623(m, b+352, 0, 8224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ah = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aG = Fn9635(m, i, aF, b+336, 4, 0, b+152)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	j = Fn9441(m, 32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 8027224785004360565
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	ai = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aJ = Fn9635(m, i, j, b+320, 4, x, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aL&64 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	y = aM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto b
	}
	Fn28045(m, j)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 1
	aj = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	aP = Fn9635(m, i, aO, b+304, 4, 0, b+136)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ak = 77309411328
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 1
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	aT = Fn9635(m, i, aS, b+264, 4, 0, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	al = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 6
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	aY = Fn9635(m, i, aX, b+240, 4, 0, b+120)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	am = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	a2 = Fn9635(m, i, a1, b+216, 4, 0, b+112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	an = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	a6 = Fn9635(m, i, a5, b+192, 4, 0, b+104)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn11258(m, i+44, 8635940, 11)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+328))
	A = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bc = Fn9728(m, z+32, ba, A, base.B2i32(bb != 2), 1, A)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = i
	base.MemoryFill(m, b+352, int32(0), int32(332))
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, 8727801, 15, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23093232
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bf
	s = Fn9623(m, b+352, 0, 73760)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn11258(m, s+44, 8635952, 12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+328))
	C = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bm = Fn9728(m, B+32, bk, C, base.B2i32(bl != 2), 1, C)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+252)) = 6366
	D = 25634024
	*(*int32)(unsafe.Add(a, uint32(s)+240)) = D
	base.MemoryCopy(m, D, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[15])) = 6367
	*(*int32)(unsafe.Add(a, _consts[16])) = 6368
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	E = 0
	n = Fn9974(m, 8815759, E, E)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn9976(m, n, 8872372, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn9976(m, n, 8872350, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn9976(m, n, 8872329, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn9976(m, n, 8727813, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = n
	F = 0
	o = Fn9974(m, 8815175, F, F)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn9976(m, o, 9179055, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn9976(m, o, 9167998, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9976(m, o, 8802793, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn9976(m, o, 8829083, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = o
	base.MemoryFill(m, b+352, int32(0), int32(332))
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, 8615702, 21, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23094720
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bz
	e = Fn9623(m, b+352, 0, 32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ao = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 6
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	bF = Fn9635(m, e, bE, b+336, 4, 0, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ap = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	bJ = Fn9635(m, e, bI, b+320, 4, 0, b+88)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aq = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 1
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	bN = Fn9635(m, e, bM, b+304, 4, 0, b+80)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ar = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bR = Fn9635(m, e, bQ, b+264, 4, 0, b+72)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = 77309411328
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	bV = Fn9635(m, e, bU, b+240, 4, 0, b - -64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 6
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	b0 = Fn9635(m, e, bZ, b+216, 4, 0, b+56)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	au = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	b4 = Fn9635(m, e, b3, b+192, 4, 0, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	av = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	b8 = Fn9635(m, e, b7, b+168, 4, 0, b+40)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn11258(m, e+44, 8877827, 11)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+328))
	H = 0
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ce = Fn9728(m, G+32, cc, H, base.B2i32(cd != 2), 1, H)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = e
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, 8704175, 14, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23095216
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ch
	t = Fn9623(m, b+352, 0, 73760)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn11258(m, t+44, 8877851, 12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+328))
	J = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	co = Fn9728(m, I+32, cm, J, base.B2i32(cn != 2), 1, J)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = t
	*(*int32)(unsafe.Add(a, uint32(t)+252)) = 6369
	K = 25634128
	*(*int32)(unsafe.Add(a, uint32(t)+240)) = K
	base.MemoryCopy(m, K, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[22])) = 6367
	*(*int32)(unsafe.Add(a, _consts[23])) = 6368
	*(*int32)(unsafe.Add(a, _consts[24])) = 8
	L = 0
	d = Fn9974(m, 8868011, L, L)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn9976(m, d, 8823770, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn9976(m, d, 8878479, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn9976(m, d, 8439440, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn9976(m, d, 8739660, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn9976(m, d, 8739499, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn9976(m, d, 8466433, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn9976(m, d, 8399512, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn9976(m, d, 8399483, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn9976(m, d, 8399473, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn9976(m, d, 8466805, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = d
	N = 0
	v = Fn9974(m, 8867812, N, N)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn9976(m, v, 8466798, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn9976(m, v, 8466782, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = v
	cE = *(*int32)(unsafe.Add(a, _consts[27]))
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, 8648373, 16, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cG
	cI = Fn9623(m, b+352, cE, 8192)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = cI
	cK = *(*int32)(unsafe.Add(a, _consts[29]))
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, 8593163, 12, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cM
	cO = Fn9623(m, b+352, cK, 8192)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = cO
	cQ = *(*int32)(unsafe.Add(a, _consts[28]))
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, 8648349, 23, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cS
	O = Fn9623(m, b+352, cQ, 8192)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = O
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cV = *(*int32)(unsafe.Add(a, _consts[2]))
	cW = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, 8648248, 30, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23096400
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cW
	P = Fn9623(m, b+352, O, 8192)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	f = Fn9441(m, 24)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(Q)
	c0 = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(c0)
	c1 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c1
	aw = 549755813888
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	c2 = Fn9635(m, P, f, b+336, 129, Q, b+32)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c4&64 != 0 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto c
	}
	Fn28045(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, _consts[34])) = P
	S = 0
	l = Fn9974(m, 8815152, S, S)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn9976(m, l, 9179055, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn9976(m, l, 9167998, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn9976(m, l, 8676034, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9976(m, l, 8780835, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn9976(m, l, 8392137, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = l
	base.MemoryFill(m, b+352, int32(0), int32(332))
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, 8593088, 29, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23096544
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dd
	u = Fn9623(m, b+352, 0, 73760)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	g = Fn9441(m, 24)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(T)
	dh = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = dh
	di = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = di
	ax = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	dj = Fn9635(m, u, g, b+336, 129, T, b+24)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dl&64 != 0 {
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	U = dm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	Fn28045(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	k = Fn9441(m, 56)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+49)) = uint8(V)
	eq = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eq
	er = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = er
	es = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = es
	et = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = et
	do = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 141733920768
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eu
	dr = Fn9635(m, u, dq, b+320, 129, V, b+16)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	h = Fn9441(m, 24)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(W)
	du = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(h)+19)) = du
	dv = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dv
	ay = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	dw = Fn9635(m, u, h, b+304, 129, W, b+8)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dy&64 != 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	X = dz - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto e
	}
	Fn28045(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, _consts[45])) = u
	Y = 0
	c = Fn9974(m, 8815415, Y, Y)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn9976(m, c, 8730389, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn9976(m, c, 8865803, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn9976(m, c, 8457957, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn9976(m, c, 8457936, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn9976(m, c, 8451042, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn9976(m, c, 8501895, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn9976(m, c, 8451149, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn9976(m, c, 8451070, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn9976(m, c, 8451130, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn9976(m, c, 8916234, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn9976(m, c, 8668357, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn9976(m, c, 8552733, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn9976(m, c, 8668333, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn9976(m, c, 8457986, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn9976(m, c, 8552751, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn9976(m, c, 8552727, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn9976(m, c, 8457980, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn9976(m, c, 8451105, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn9976(m, c, 8501912, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn9976(m, c, 8475264, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn9976(m, c, 8499262, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn9976(m, c, 8704118, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn9976(m, c, 8499065, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn9976(m, c, 8533218, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn9976(m, c, 8754347, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn9976(m, c, 8847624, 0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Fn9976(m, c, 8892590, 0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn9976(m, c, 8597990, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn9976(m, c, 8439384, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	Fn11260(m, 25633920, 4, 0, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	d5 = Fn28022(m, Z)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, _consts[2]))
	p = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, Z, d5, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 23096704
	d8 = Fn11291(m, 25633920, p, b+352)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ea&64 != 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = eb - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	Fn28045(m, p)
	a = m.M
f:
	ab = -1
	if d8 == 0 {
		w = ab
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	ec = Fn28022(m, ac)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, _consts[2]))
	q = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, ac, ec, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 23096788
	ef = Fn11291(m, 25633920, q, b+352)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if eh&64 != 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = ei - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto h
	}
	Fn28045(m, q)
	a = m.M
h:
	if ef == 0 {
		w = ab
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[49]))
	ej = Fn28022(m, ae)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[2]))
	r = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, ae, ej, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 23096872
	em = Fn11291(m, 25633920, r, b+352)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eo&64 != 0 {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	af = ep - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto i
	}
	Fn28045(m, r)
	a = m.M
i:
	if em != 0 {
		goto j
	}
	ag = -1
k:
	w = ag
g:
	m.G0 = b + 688
	return w
a:
	return 0
j:
	ag = 0
	goto k
}
func Fn8936(m *base.Module) {
	a := m.M
	var s, bU, aG, b, aH, q, d, e, f, h, i, j, k, r, aI, bV int32
	var bW, bX, ae, bY, bZ, b0, b1, b2, b3, b4, b5, aJ, aK, aL, af, ag int32
	var b6, b7, aM, aN, aO, F, P, b8, b9, ca, cb, cc, cd, aP, aQ, aR int32
	var v, Q, R, ce, cf, cg, ch, ci, aS, aT, aU, aV, w, G, H, I int32
	var cj, ck, cl, cm, cn, co, aW, cp, cq, cr, cs, ct, aX, aY, aZ, l int32
	var n, o, p, S, x, cu, cv, cw, cx, cy, cz, ah, cA, cB, a0, cC int32
	var cD, cE, a1, a2, a3, ai, aj, ak, al, am, an, a4, cF, cG, T, J int32
	var cH, cI, a5, cJ, cK, a6, y, cL, cM, a7, cN, cO, cP, cQ, a8, cR int32
	var cS, a9, ao, cT, t, U, ba, cU, ap, cV, V, cW, cX, W, bb, aq int32
	var cY, ar, bc, as, at, cZ, c0, bd, c1, c2, be, c3, c4, c5, bf, bg int32
	var bh, c6, c7, bi, bj, bk, bl, bm, c8, c9, bn, bo, bp, bq, au, da int32
	var db, dc, br, bs, bt, bu, z, K, L, N, O, X, dd, de, bv, df int32
	var dg, bw, dh, bx, di, by, dj, dk, dl, bz, bA, bB, u, A, B, C int32
	var D, E, Y, dm, bC, dn, do, dp, bD, dq, dr, ds, bE, dt, du, dv int32
	var bF, Z, dw, bG, aa, dx, dy, av, dz, dA, bH, bI, ab, bJ, dB, dC int32
	var dD, bK, dE, dF, aw, ax, bL, dG, dH, dI, dJ, dK, bM, bN, g, bO int32
	var ac, ay, az, aA, aB, aC, aD, ad, bP, dL, dM, dN, dO, dP, dQ, dR int32
	var c, dS, bQ, bR, aE, bS, bT, dT, aF, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3 int32
	var d4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bV, b4, cc, cs, cD, cJ, cN, cR, c4, db, dk, dw, dJ, dQ
	s = 0
	bU = m.G0
	aG = bU - 1632
	m.G0 = aG
	b = aG
	aH = -1
	q = s
	d = s
	e = s
	f = s
	h = s
	i = s
	j = s
	k = s
	r = s
l:
	switch aH - 1 {
	case 0:
		g = b
		bO = q
		ac = d
		ay = e
		az = f
		aA = h
		aB = i
		aC = j
		aD = k
		ad = r
		goto m
	case 1:
		bB = q
		u = e
		A = f
		B = h
		C = i
		D = j
		E = k
		Y = r
		goto n
	case 2:
		bu = q
		z = f
		K = h
		L = i
		N = j
		O = k
		X = r
		goto o
	case 3:
		a3 = q
		ai = f
		aj = h
		ak = i
		al = j
		am = k
		an = r
		goto p
	case 4:
		aZ = q
		l = h
		n = i
		o = j
		p = k
		S = r
		goto q
	case 5:
		aV = q
		w = i
		G = j
		H = k
		I = r
		goto r
	case 6:
		aR = q
		v = j
		Q = k
		R = r
		goto s
	case 7:
		aO = q
		F = k
		P = r
		goto t
	case 8:
		aL = q
		af = k
		ag = r
		goto u
	default:
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = aI
	*(*int32)(unsafe.Add(a, _consts[51])) = aI
	bV = 25638833
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bX = bW | 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(bX)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	bY = *(*int32)(unsafe.Add(a, _consts[54]))
	if bY != -1 {
		goto v
	}
w:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if b1 == 1 {
		goto x
	}
y:
	b4 = 25638312
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 1424
	aJ = b + 1424
	aK = b + 12
	if aK == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = 0
	af = b5
	ag = ae
u:
	if aL == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 1248
	aM = b + 1248
	aN = b + 12
	if aN == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = 0
	F = af
	P = ag
t:
	if aO == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[56])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = F
	ca = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ca)
	Fn11524(m, 25635644)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		c = b
		goto a
	}
	cc = 25638312
	cd = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 1072
	aP = b + 1072
	aQ = b + 12
	if aQ == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = 0
	v = cd
	Q = F
	R = P
s:
	if aR == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[56])) = v
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if cf == 1 {
		goto I
	}
	aS = v
J:
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 896
	aT = b + 896
	aU = b + 12
	if aU == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aV = 0
	w = aS
	G = v
	H = Q
	I = R
r:
	if aV == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[56])) = w
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if cl == 1 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = H
	co = I & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(co)
	aW = *(*int32)(unsafe.Add(a, _consts[57]))
	if aW != 0 {
		goto P
	}
Q:
	cs = 25638312
	ct = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 720
	aX = b + 720
	aY = b + 12
	if aY == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = 0
	l = ct
	n = w
	o = G
	p = H
	S = I
q:
	if aZ == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[56])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	ah = S & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ah)
	Fn11864(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ah)
	Fn8937(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		c = b
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a0 != 0 {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, _consts[59])) = -4294967296
	cD = 25638312
	cE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 544
	a1 = b + 544
	a2 = b + 12
	if a2 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = 0
	ai = cE
	aj = l
	ak = n
	al = o
	am = p
	an = S
p:
	if a3 == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 368
	bs = b + 368
	bt = b + 12
	if bt == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = 0
	z = ai
	K = aj
	L = ak
	N = al
	O = am
	X = an
o:
	if bu == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[56])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = O
	bv = X & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bv)
	df = *(*int32)(unsafe.Add(a, _consts[60]))
	if df != 0 {
		goto ac
	}
ad:
	bw = *(*int32)(unsafe.Add(a, _consts[61]))
	if bw != 0 {
		goto ae
	}
af:
	bx = *(*int32)(unsafe.Add(a, _consts[62]))
	if bx != 0 {
		goto ag
	}
ah:
	by = 0
	*(*uint16)(unsafe.Add(a, _consts[63])) = uint16(by)
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bv)
	Fn11812(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		c = b
		goto a
	}
	dk = 25638312
	dl = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 192
	bz = b + 192
	bA = b + 12
	if bA == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bB = 0
	u = dl
	A = z
	B = K
	C = L
	D = N
	E = O
	Y = X
n:
	if bB == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[56])) = u
	dF = *(*int32)(unsafe.Add(a, _consts[66]))
	aw = dF
al:
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	ax = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ax)
	bL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	Fn9443(m, aw)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		c = b
		goto a
	}
	if bL != 0 {
		aw = bL
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ax)
	Fn11320(m, 25637844)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ax)
	Fn8937(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		c = b
		goto a
	}
	dJ = 25638312
	dK = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 16
	bM = b + 16
	bN = b + 12
	if bN == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	g = b
	bO = 0
	ac = dK
	ay = u
	az = A
	aA = B
	aB = C
	aC = D
	aD = E
	ad = Y
m:
	if bO == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[56])) = ac
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = aD
	dO = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, _consts[67]))
	dQ = Fn9508(m, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		c = g
		goto a
	}
	d3 = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(d3)
	m.G0 = g + 1632
	return
a:
	dS = int32(m.ExcTag)
	d4 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dS == 0 {
		goto ap
	}
	m.ExcPending = 1
aq:
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = k
	bZ = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bZ)
	Fn11614(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		c = b
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = k
	b2 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(b2)
	Fn7318(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		c = b
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = af
	b6 = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(b6)
	Fn11863(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		c = b
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = F
	b8 = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(b8)
	Fn8996(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		c = b
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = Q
	ce = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ce)
	Fn10050(m)
	a = m.M
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = Q
	cg = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cg)
	Fn9620(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		c = b
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[56]))
	aS = ci
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = H
	cj = I & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cj)
	Fn8984(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		c = b
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = H
	cm = I & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cm)
	Fn7320(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		c = b
		goto a
	}
	goto O
P:
	Fn11320(m, aW)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		c = b
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9487(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	x = S & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11805(m, 25635672)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11805(m, 25635688)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11805(m, 25635704)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11805(m, 25635720)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11805(m, 25635736)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11805(m, 25635752)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ah)
	Fn9443(m, a0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = am
	a4 = 1
	cF = an & a4
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if cG == a4 {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, _consts[75]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto as
	}
c:
	goto Y
ar:
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	if T == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	if T&1 != 0 {
		goto at
	}
	a6 = J
au:
	if T&536870911 != 1 {
		goto av
	}
aw:
	ao = *(*int32)(unsafe.Add(a, _consts[76]))
	if ao == 0 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, _consts[77]))
	t = cT + ao*24
	U = ao
ax:
	ba = t - 24
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(t-16))))
	if cU == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ba)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+76)))
	if cV != 2 {
		goto ay
	}
	V = *(*int32)(unsafe.Add(a, uint32(t-4)))
	Fn9618(m, ap)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		c = b
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	if cX == 0 {
		goto b
	}
	W = 9051290
	Fn27800(m)
	a = m.M
	bb = Fn28014(m, W, 61)
	a = m.M
	if W == bb {
		goto b
	}
	aq = bb - W
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[78]))))
	if cY != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	if ar == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bc == 0 {
		goto b
	}
	as = bc
	at = ar + 4
az:
	cZ = Fn28025(m, W, as, aq)
	a = m.M
	if cZ == 0 {
		goto aA
	}
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if bd != 0 {
		as = bd
		at = at + 4
		goto az
	}
b:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if c1&64 != 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	be = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = be
	if be != 0 {
		goto f
	}
	Fn9443(m, V)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		c = b
		goto a
	}
f:
	c4 = 25637276
	c5 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = c5 - 1
	bf = 24
	bg = U*bf - bf
	bh = *(*int32)(unsafe.Add(a, _consts[77]))
	c6 = *(*int32)(unsafe.Add(a, _consts[81]))
	c7 = *(*int32)(unsafe.Add(a, uint32(t-8)))
	bi = bh + (c6|c7)<<2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bg != bj {
		goto aC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t-12)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = c9
e:
	bn = U - 1
	if bn != 0 {
		t = ba
		U = bn
		goto ax
	}
d:
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	goto c
at:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if cH == 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+68))
	if a5 == 0 {
		goto g
	}
	cJ = m.T0[a5].(func(*base.Module) int32)(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		c = b
		goto a
	}
g:
	a6 = J + 24
	goto au
av:
	y = a6
aD:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if cL == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	if a7 == 0 {
		goto h
	}
	cN = m.T0[a7].(func(*base.Module) int32)(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		c = b
		goto a
	}
h:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(y+32))))
	if cP == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y+24)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+68))
	if a8 == 0 {
		goto i
	}
	cR = m.T0[a8].(func(*base.Module) int32)(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		c = b
		goto a
	}
i:
	a9 = y + 48
	if a9 != J+T*24 {
		y = a9
		goto aD
	}
	goto aw
ay:
	*(*int32)(unsafe.Add(a, _consts[76])) = U
	goto c
aA:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(as+aq))))
	if c0 == 61 {
		goto b
	}
	goto aB
aC:
	bk = bj
aE:
	bl = bk + bh
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bm != bg {
		bk = bm
		goto aE
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t-12)))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = c8
	goto e
as:
	bq = bp
	au = bo + 4
aF:
	da = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	db = m.T0[da].(func(*base.Module) int32)(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		c = b
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	if br != 0 {
		bq = br
		au = au + 4
		goto aF
	}
	goto c
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = O
	dd = X & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(dd)
	Fn9098(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		c = b
		goto a
	}
	goto ab
ac:
	Fn9080(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		c = b
		goto a
	}
	goto ad
ae:
	Fn9443(m, bw)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto af
ag:
	Fn9443(m, bx)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	dm = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(dm)
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	bC = *(*int32)(unsafe.Add(a, _consts[83]))
	if bC != 0 {
		goto aG
	}
aH:
	bD = *(*int32)(unsafe.Add(a, _consts[84]))
	if bD != 0 {
		goto aI
	}
aJ:
	bE = *(*int32)(unsafe.Add(a, _consts[85]))
	if bE != 0 {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	bF = *(*int32)(unsafe.Add(a, _consts[87]))
	if bF != 0 {
		goto aM
	}
aN:
	bI = *(*int32)(unsafe.Add(a, _consts[88]))
	if bI != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[90]))
	if bK != 0 {
		goto aQ
	}
aR:
	goto ak
aG:
	Fn11320(m, bC)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		c = b
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9443(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	goto aH
aI:
	Fn11320(m, bD)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		c = b
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn9443(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	goto aJ
aK:
	Fn11320(m, bE)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		c = b
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn9443(m, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	goto aL
aM:
	Z = bF
aS:
	dw = 25563384
	bG = *(*int32)(unsafe.Add(a, _consts[89]))
	aa = bG - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = aa
	dx = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(aa) <= uint32(dx) {
		av = 0
		goto j
	}
	if uint32(aa) <= 8 {
		av = aa*12 + 25563392
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, _consts[90]))
	av = dy + bG*12 - 120
j:
	*(*int32)(unsafe.Add(a, _consts[87])) = av
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn9211(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	bH = *(*int32)(unsafe.Add(a, _consts[87]))
	if bH != 0 {
		Z = bH
		goto aS
	}
	goto aN
aO:
	ab = bI
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn9211(m, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		c = b
		goto a
	}
	Fn9443(m, ab)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		c = b
		goto a
	}
	if bJ != 0 {
		ab = bJ
		goto aT
	}
	goto aP
aQ:
	Fn9443(m, bK)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	goto aR
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = aD
	bP = 1
	dL = ad & bP
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	Fn9511(m, (dM|(ad^-1))&bP, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		c = g
		goto a
	}
	goto ao
ap:
	bQ = int32(d4)
	m.G0 = c
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = c + 12
	bT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bT == 0 {
		goto k
	}
	if bS == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dT == bS {
		goto aU
	}
	aF = 0
aV:
	if aF != 0 {
		goto aW
	}
	Fn12165(m, aE, bR)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aF = bT
	goto aV
aW:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1631)))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+1624))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+1620))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+1616))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+1612))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+1608))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+1604))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+1600))
	b = c
	aH = aF
	q = bR
	d = d1
	e = d0
	f = dZ
	h = dY
	i = dX
	j = dW
	k = dV
	r = dU
	goto l
}
func Fn20336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, dH, b, o, bP, dI, bQ, aU, S, dJ, bR, dK, aV, dL, dM, bS int32
	var dN, dO, aW, dP, bT, dQ, bU, dR, bV, dS, D, dT, dU, dV, dW, bW int32
	var dX, dY, dZ, d0, d1, d2, E, an, d3, aX, bX, d4, d5, bY, d6, d7 int32
	var d8, bZ, d9, ea, eb, ec, aY, aZ, ed, b0, b1, ee, ef, eg, eh, ei int32
	var ej, ao, ek, b2, el, a0, em, ap, en, a1, b3, eo, ep, b4, eq, er int32
	var es, et, eu, c, ev, ew, b5, ex, a2, ey, a3, f, b6, ez, eA, z int32
	var b7, eB, eC, eD, eE, eF, eG, eH, a4, b8, eI, eJ, b9, F, eK, a5 int32
	var aq, eL, p, i, eM, eN, eO, T, U, a6, ar, eP, a7, a8, eQ, eR int32
	var ca, cb, G, a9, as, cc, eS, cd, ce, eT, eU, eV, cf, at, cg, ch int32
	var ba, bb, ci, eW, bc, cj, bd, u, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var ck, be, au, g, cl, e5, e6, e7, V, W, bf, av, e8, bg, bh, e9 int32
	var fa, cm, cn, H, bi, aw, co, fb, cp, cq, fc, fd, fe, cr, ax, cs int32
	var ct, bj, bk, cu, ff, bl, cv, bm, v, fg, fh, fi, fj, fk, fl, fm int32
	var fn, cw, fo, bn, h, cx, fp, fq, fr, X, Y, bo, ay, fs, bp, bq int32
	var ft, fu, cy, cz, I, br, az, cA, fv, cB, cC, fw, fx, fy, cD, aA int32
	var cE, cF, bs, bt, cG, fz, bu, cH, bv, w, fA, fB, fC, fD, fE, fF int32
	var fG, fH, cI, aB, q, J, x, Z, aC, cJ, cK, fI, bw, cL, bx, r int32
	var fJ, fK, cM, by, cN, bz, aa, ab, s, K, ac, A, cO, l, n, bA int32
	var cP, cQ, cR, aD, fL, cS, L, aE, bB, cT, fM, fN, fO, cU, fP, fQ int32
	var cV, cW, fR, fS, cX, cY, aF, fT, fU, cZ, c0, fV, aG, c1, ad, fW int32
	var aH, fX, fY, fZ, aI, c2, ae, f0, aJ, f1, f2, f3, N, af, f4, aK int32
	var f5, f6, f7, bC, c3, f8, c4, f9, ag, ga, aL, gb, gc, gd, ge, e int32
	var c5, B, c6, gf, c7, gg, O, ah, gh, gi, gj, gk, gl, gm, c8, gn int32
	var gp, gq, gr, gs, gt, aM, gu, gv, gw, c9, gx, gy, P, gz, gA, gB int32
	var gC, gD, gE, gF, gG, da, gH, gI, db, gJ, gK, gL, gM, gN, gO, gP int32
	var dc, gQ, gR, dd, gS, gT, de, gU, df, gV, gW, Q, aN, gX, bD, dg int32
	var gY, R, ai, gZ, g0, g1, g2, g3, g4, dh, g5, g6, g7, g8, g9, ha int32
	var aO, hb, aj, hc, hd, ak, C, he, hf, aP, di, dj, hg, hh, hi, hj int32
	var al, hk, hl, dk, hm, bE, dl, dm, hn, dn, do, dp, ho, hp, hq, dq int32
	var dr, aQ, bF, hr, bG, ds, hs, ht, dt, aR, hu, du, hv, dv, hw, hx int32
	var dw, hy, bH, hz, dx, hA, hB, hC, hD, hE, dy, dz, hF, bI, dA, hG int32
	var y, hH, hI, hJ, bJ, hK, hL, hM, dB, hN, aS, hO, bK, hP, dC, hQ int32
	var aT, hR, d int32
	var hS, hT, hU, hV, hW, hX, dD, hY, t, bL, dE, j, bM, dF, am, k int64
	var bN, dG, hZ, h0 int64
	bO = 0
	dH = m.G0
	b = dH - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bP&32 == bO {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if bQ != 0 {
		goto F
	}
G:
	dK = bP & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dK)
H:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
I:
	if l3 == 0 {
		goto g
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 0 <= dM {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 82672
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8646157
	bS = 11
	Fn19918(m, bS, 9006668, b+112)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	d = bS
b:
	m.G0 = b + 192
	return d
g:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 3 <= uint32(dO) {
		goto J
	}
K:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bT == 0 {
		goto L
	}
	if l3|l2&2 != 0 {
		goto M
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if b0 != 0 {
		goto N
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	hX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ei = Fn20363(m, l0, eh, hX, int32(uint32(l2)>>3)&1, b+176)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ao = ei
O:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	if ao != 0 {
		d = ao
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+176))
	b2 = ek
P:
	if b2 != 0 {
		goto e
	}
	Fn20079(m, l0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dD != hY {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	a0 = base.I32_wrap_i64(dD)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = em
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	en = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(a1+b3) <= uint32(en) {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 82591
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8646157
	b4 = 11
	Fn19918(m, b4, 9006668, b+96)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	d = b4
	goto b
r:
	aV = Fn20035(m, S, aU, l0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aV
	if aV != 0 {
		d = aV
		goto b
	}
	goto I
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = bQ
S:
	if l0 != S {
		goto T
	}
U:
	bR = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if bR != 0 {
		S = bR
		goto S
	}
	if l0 == 0 {
		goto H
	}
	goto G
T:
	if aU == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if dJ == aU {
		goto r
	}
	goto U
a:
	return 0
J:
	aW = Fn20339(m, l0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	if aW&-17 != 0 {
		d = aW
		goto b
	}
	goto K
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ev < 0 {
		goto V
	}
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if 128 <= uint32(l2) {
		goto X
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eK != 0 {
		goto Y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bn = base.I32_wrap_i64(am)
	if uint32(bn) <= 127 {
		goto Z
	}
	h = F + f
	k = base.I64_extend32_s(am)
	if uint64(k) <= 127 {
		goto aa
	}
	if uint64(k) <= 16383 {
		goto ab
	}
	if uint64(k) <= 72057594037927935 {
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(k)
	bv = base.I32_wrap_i64(k)
	w = 128
	fA = int32(uint32(bv)>>8) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(fA)
	fB = int32(uint32(bv)>>15) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(fB)
	fC = int32(uint32(bv)>>22) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(fC)
	fD = base.I32_wrap_i64(int64(uint64(k)>>29)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(fD)
	fE = base.I32_wrap_i64(int64(uint64(k)>>36)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(fE)
	fF = base.I32_wrap_i64(int64(uint64(k)>>43)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(fF)
	fG = base.I32_wrap_i64(int64(uint64(k)>>50)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(fG)
	fH = base.I32_wrap_i64(int64(uint64(k)>>57)) | w
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fH)
	cI = 9
ad:
	aB = cI & 255
h:
	q = bn
	J = aB + F
	x = bn
	Z = fo
i:
	aC = J + f
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if q <= cJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fJ = *(*int32)(unsafe.Add(a, uint32(r)+40))
	fK = base.I32_rem_u_s(q-bx, fJ-4)
	cM = bx + fK
	if cJ < cM {
		goto af
	}
	by = cM
ag:
	cN = by + J
	bz = cN + 4
	aa = q
	ab = by
	s = x
	K = aC
	ac = Z
	A = bO
	cO = f + cN
s:
	if aa < ab {
		goto ah
	}
	l = ab
ai:
	if l <= s {
		goto aj
	}
	if 0 < s {
		goto ak
	}
	if l == 0 {
		n = l
		goto f
	}
	base.MemoryFill(m, K, int32(0), l)
	n = l
f:
	bA = aa - n
	if 0 < bA {
		goto al
	}
	if A == 0 {
		e = bz
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)+72))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+28)))
	if ga&32 == 0 {
		goto am
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(aL)+144))
	*(*int32)(unsafe.Add(a, uint32(aL)+144)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	*(*int32)(unsafe.Add(a, uint32(aL)+128)) = gc - 1
	e = bz
c:
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(c5)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c6 == c5 {
		goto an
	}
	if 0 <= c6 {
		Q = B
		goto j
	}
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if gU == 0 {
		Q = B
		goto j
	}
	df = B + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(df)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	gW = gV & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(gW)
	Q = df & 65535
j:
	aN = e + 2
	gX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gX < aN {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(R)+20))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+28)))
	if gZ&4 == 0 {
		goto t
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	g1 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if uint32(g0) < uint32(g1) {
		goto t
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if g2 == 0 {
		goto ap
	}
	g3 = Fn20013(m, R)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	aO = g3
u:
	if aO != 0 {
		y = aO
		goto d
	}
ap:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	ak = hc + hd<<1
	C = hb + aj
	he = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	aP = he<<8 | hf
	if uint32(aP) < uint32(ak) {
		goto aq
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+40))
	if hj < aP {
		bI = 75077
		goto k
	}
	al = aP
ar:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if hk == 0 {
		goto as
	}
	if uint32(al) < uint32(ak+2) {
		goto l
	}
at:
	dk = Fn20369(m, c, e, b+136)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if dk != 0 {
		goto au
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dl != 0 {
		y = dl
		goto d
	}
l:
	if al < aN+ak {
		goto av
	}
	dr = al
aw:
	aQ = dr - e
	bF = 8
	hr = aQ<<(uint(bF)%32) | int32(uint32(aQ&65280)>>(uint(bF)%32))
	*(*uint16)(unsafe.Add(a, uint32(C)+5)) = uint16(hr)
	bG = aQ
	ds = int32(uint32(aQ) >> (uint(bF) % 32))
ax:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hs - aN&65535
	if e != 0 {
		goto ay
	}
az:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dt = 1
	aR = ht + Q<<(uint(dt)%32)
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	du = (hu - Q) << (uint(dt) % 32)
	if du != 0 {
		goto aA
	}
aB:
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ds)
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dv = 1
	hw = hv + dv
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(hw)
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	dw = aj + hx
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+4)))
	bH = hy + dv
	*(*uint8)(unsafe.Add(a, uint32(dw)+4)) = uint8(bH)
	if bH != bH&255 {
		goto aC
	}
aD:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+17)))
	if hD == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	Fn20287(m, c, c, f, b+136)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dy != 0 {
		y = dy
		goto d
	}
v:
	y = 0
d:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hH == 0 {
		d = y
		goto b
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	hJ = hI & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(hJ)
	bJ = Fn20371(m, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hL)
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(hM)+12)) = uint8(dB)
	if l2&2 == dB {
		d = bJ
		goto b
	}
	if bJ != 0 {
		d = bJ
		goto b
	}
	Fn20280(m, l0)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	aS = 0
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hO == aS {
		aT = aS
		goto m
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bK = Fn19930(m, hZ)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bK
	if bK == 0 {
		goto aE
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dC == 0 {
		aT = aS
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bK, hQ, dC)
	aT = aS
m:
	hR = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hR)
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = h0
	d = aT
	goto b
L:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+11)))
	if dQ == 0 {
		goto w
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(bU)
	dR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if bV == bU {
		goto w
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = bV
aF:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if dT&16 == 0 {
		goto n
	}
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if dV != dS {
		goto n
	}
	hT = *(*int64)(unsafe.Add(a, uint32(D)+32))
	if hT != hS {
		goto n
	}
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(dW)
n:
	bW = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if bW != 0 {
		D = bW
		goto aF
	}
w:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dX&2 == 0 {
		goto x
	}
	hU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if hU != hV {
		goto x
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	if dY == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dZ != d0+d1 {
		goto e
	}
	d2 = m.G0
	E = d2 - 16
	m.G0 = E
	an = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d3 = *(*int32)(unsafe.Add(a, uint32(an)+60))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(aX+bX) <= uint32(d3) {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 82591
	*(*int32)(unsafe.Add(a, uint32(E))) = 8646157
	bY = 11
	Fn19918(m, bY, 9006668, E)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aY = bY
y:
	m.G0 = E + 16
	d = aY
	goto b
x:
	if l3 != 0 {
		goto e
	}
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = Fn20349(m, l0, hW, int32(uint32(l2)>>3)&1, b+176)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	if aZ != 0 {
		d = aZ
		goto b
	}
	goto e
aI:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bZ = d7 + d8
	if bX == bZ {
		goto aJ
	}
	eb = Fn20365(m, l0, l1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aY = eb
	goto y
aG:
	d4 = *(*int32)(unsafe.Add(a, uint32(an)+56))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+18)))
	if uint32(d4+d5) <= uint32(aX) {
		goto aI
	}
	goto aH
aJ:
	d9 = Fn20364(m, an, aX, l1, 0, bZ)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	aY = d9
	goto y
M:
	b2 = l3
	goto P
N:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(b)+158)) = uint8(b1)
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(b0)
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ee
	ef = Fn20333(m, l0, b+136, b+176)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ao = ef
	goto O
aK:
	if a0 == b3 {
		goto aL
	}
	et = Fn20365(m, l0, b+136)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	d = et
	goto b
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+18)))
	if uint32(eo+ep) <= uint32(a1) {
		goto aK
	}
	goto R
aL:
	er = Fn20364(m, ap, a1, b+136, 0, a0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	d = er
	goto b
V:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 <= uint32(ew) {
		goto aM
	}
	a2 = Fn20366(m, c)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	if a2 != 0 {
		d = a2
		goto b
	}
	goto W
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 82795
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	b5 = 11
	Fn19918(m, b5, 9006668, b)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	d = b5
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	if b6 <= 3 {
		goto aN
	}
	z = b6
	b7 = a3
aO:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+17)))
	if eB == 0 {
		e = z
		goto c
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if uint32(z) <= uint32(eC) {
		e = z
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[eD].(func(*base.Module, int32, int32, int32))(m, c, f, b+136)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if eF == eG {
		e = z
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(z+f-4)))
	b8 = 8
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn20285(m, eH, int32(uint32((a4^base.I32_rotr(a4, int32(16)))&-16711936)>>(uint(b8)%32))^base.I32_rotr(a4, b8), 3, eI, b+180)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b9 == 0 {
		e = z
		goto c
	}
	d = b9
	goto b
aN:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	z = 4
	b7 = eA
	goto aO
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = aq + eL
	if uint32(p) <= 127 {
		goto aP
	}
	i = F + f
	if uint32(p) <= 16383 {
		goto aQ
	}
	t = base.I64_extend_i32_s(p)
	if uint64(t) <= 72057594037927935 {
		goto aR
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(t)
	bd = base.I32_wrap_i64(t)
	u = 128
	eX = int32(uint32(bd)>>8) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(eX)
	eY = int32(uint32(bd)>>15) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(eY)
	eZ = int32(uint32(bd)>>22) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(eZ)
	e0 = base.I32_wrap_i64(int64(uint64(t)>>29)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(e0)
	e1 = base.I32_wrap_i64(int64(uint64(t)>>36)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(e1)
	e2 = base.I32_wrap_i64(int64(uint64(t)>>43)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(e2)
	e3 = base.I32_wrap_i64(int64(uint64(t)>>50)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(e3)
	e4 = base.I32_wrap_i64(int64(uint64(t)>>57)) | u
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e4)
	ck = 9
aS:
	be = ck & 255
z:
	au = be + F
	g = f + au
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(j) <= 127 {
		goto aT
	}
	if uint64(j) <= 16383 {
		goto aU
	}
	if uint64(j) <= 72057594037927935 {
		goto aV
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(j)
	bm = base.I32_wrap_i64(j)
	v = 128
	fg = int32(uint32(bm)>>8) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(fg)
	fh = int32(uint32(bm)>>15) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(fh)
	fi = int32(uint32(bm)>>22) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(fi)
	fj = base.I32_wrap_i64(int64(uint64(j)>>29)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fj)
	fk = base.I32_wrap_i64(int64(uint64(j)>>36)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(fk)
	fl = base.I32_wrap_i64(int64(uint64(j)>>43)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(fl)
	fm = base.I32_wrap_i64(int64(uint64(j)>>50)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fm)
	fn = base.I32_wrap_i64(int64(uint64(j)>>57)) | v
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fn)
	cw = 9
aW:
	q = p
	J = cw + au
	x = aq
	Z = a5
	goto i
aP:
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(p)
	be = 1
	goto z
aQ:
	eM = p & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(eM)
	eN = int32(uint32(p)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(eN)
	be = 2
	goto z
aR:
	eO = m.G0
	T = eO - 16
	bL = t
	U = 1
	a6 = T + 3
	ar = 0
aX:
	eP = base.I32_wrap_i64(bL) | 128
	*(*uint8)(unsafe.Add(a, uint32(ar+(T+6)))) = uint8(eP)
	a7 = 1
	a8 = ar + a7
	dE = int64(uint64(bL) >> 7)
	if dE != 0 {
		bL = dE
		U = U + a7
		a6 = a6 + a7
		ar = a8
		goto aX
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	eR = eQ & 127
	*(*uint8)(unsafe.Add(a, uint32(T)+6)) = uint8(eR)
	ca = U & 3
	cb = 0
	if 4 <= uint32(U) {
		goto aY
	}
	cg = ar
	ch = cb
aZ:
	ba = i + ch
	bb = T + 6 + cg
	ci = ca
a0:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(eW)
	bc = 1
	cj = ci - bc
	if cj != 0 {
		ba = ba + bc
		bb = bb - bc
		ci = cj
		goto a0
	}
a1:
	ck = a8
	goto aS
aY:
	G = a6
	a9 = cb
a2:
	as = i + a9
	cc = 3
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(G+cc))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(eS)
	cd = 1
	ce = 2
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(G+ce))))
	*(*uint8)(unsafe.Add(a, uint32(as+cd))) = uint8(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(G+cd))))
	*(*uint8)(unsafe.Add(a, uint32(as+ce))) = uint8(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(as+cc))) = uint8(eV)
	cf = 4
	at = a9 + cf
	if U&-4 != at {
		G = G - cf
		a9 = at
		goto a2
	}
	if ca == 0 {
		goto a1
	}
	cg = at ^ -1 + a8
	ch = at
	goto aZ
aT:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	q = p
	J = au + 1
	x = aq
	Z = a5
	goto i
aU:
	cl = base.I32_wrap_i64(j)
	e5 = cl & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(e5)
	e6 = int32(uint32(cl)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e6)
	q = p
	J = au + 2
	x = aq
	Z = a5
	goto i
aV:
	e7 = m.G0
	V = e7 - 16
	bM = j
	W = 1
	bf = V + 3
	av = 0
a3:
	e8 = base.I32_wrap_i64(bM) | 128
	*(*uint8)(unsafe.Add(a, uint32(av+(V+6)))) = uint8(e8)
	bg = 1
	bh = av + bg
	dF = int64(uint64(bM) >> 7)
	if dF != 0 {
		bM = dF
		W = W + bg
		bf = bf + bg
		av = bh
		goto a3
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	fa = e9 & 127
	*(*uint8)(unsafe.Add(a, uint32(V)+6)) = uint8(fa)
	cm = W & 3
	cn = 0
	if 4 <= uint32(W) {
		goto a4
	}
	cs = av
	ct = cn
a5:
	bj = g + ct
	bk = V + 6 + cs
	cu = cm
a6:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(ff)
	bl = 1
	cv = cu - bl
	if cv != 0 {
		bj = bj + bl
		bk = bk - bl
		cu = cv
		goto a6
	}
a7:
	cw = bh
	goto aW
a4:
	H = bf
	bi = cn
a8:
	aw = g + bi
	co = 3
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(H+co))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(fb)
	cp = 1
	cq = 2
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(H+cq))))
	*(*uint8)(unsafe.Add(a, uint32(aw+cp))) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(H+cp))))
	*(*uint8)(unsafe.Add(a, uint32(aw+cq))) = uint8(fd)
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aw+co))) = uint8(fe)
	cr = 4
	ax = bi + cr
	if W&-4 != ax {
		H = H - cr
		bi = ax
		goto a8
	}
	if cm == 0 {
		goto a7
	}
	cs = ax ^ -1 + bh
	ct = ax
	goto a5
Z:
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(am)
	aB = 1
	goto h
aa:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(am)
	aB = 1
	goto h
ab:
	cx = base.I32_wrap_i64(am)
	fp = cx & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(fp)
	fq = int32(uint32(cx)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fq)
	aB = 2
	goto h
ac:
	fr = m.G0
	X = fr - 16
	bN = k
	Y = 1
	bo = X + 3
	ay = 0
a9:
	fs = base.I32_wrap_i64(bN) | 128
	*(*uint8)(unsafe.Add(a, uint32(ay+(X+6)))) = uint8(fs)
	bp = 1
	bq = ay + bp
	dG = int64(uint64(bN) >> 7)
	if dG != 0 {
		bN = dG
		Y = Y + bp
		bo = bo + bp
		ay = bq
		goto a9
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(X)+6)))
	fu = ft & 127
	*(*uint8)(unsafe.Add(a, uint32(X)+6)) = uint8(fu)
	cy = Y & 3
	cz = 0
	if 4 <= uint32(Y) {
		goto ba
	}
	cE = ay
	cF = cz
bb:
	bs = h + cF
	bt = X + 6 + cE
	cG = cy
bc:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(fz)
	bu = 1
	cH = cG - bu
	if cH != 0 {
		bs = bs + bu
		bt = bt - bu
		cG = cH
		goto bc
	}
bd:
	cI = bq
	goto ad
ba:
	I = bo
	br = cz
be:
	az = h + br
	cA = 3
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(I+cA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(fv)
	cB = 1
	cC = 2
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(I+cC))))
	*(*uint8)(unsafe.Add(a, uint32(az+cB))) = uint8(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(I+cB))))
	*(*uint8)(unsafe.Add(a, uint32(az+cC))) = uint8(fx)
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(az+cA))) = uint8(fy)
	cD = 4
	aA = br + cD
	if Y&-4 != aA {
		I = I - cD
		br = aA
		goto be
	}
	if cy == 0 {
		goto bd
	}
	cE = aA ^ -1 + bq
	cF = aA
	goto bb
ae:
	cK = q + J
	if cK <= 3 {
		goto bf
	}
	bw = cK
bg:
	if x != 0 {
		goto bh
	}
bi:
	cL = q - x
	if cL == 0 {
		e = bw
		goto c
	}
	base.MemoryFill(m, x+aC, int32(0), cL)
	e = bw
	goto c
bf:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aC))) = uint8(fI)
	bw = 4
	goto bg
bh:
	base.MemoryCopy(m, aC, Z, x)
	goto bi
af:
	by = bx
	goto ag
am:
	Fn19977(m, ag)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	e = bz
	goto c
bj:
	Fn19977(m, af)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	d = N
	goto b
ah:
	l = aa
	goto ai
aj:
	if l == 0 {
		n = l
		goto f
	}
	base.MemoryCopy(m, K, ac, l)
	n = l
	goto f
ak:
	if s == 0 {
		n = s
		goto f
	}
	base.MemoryCopy(m, K, ac, s)
	n = s
	goto f
al:
	cP = s - n
	cQ = n + ac
	cR = ab - n
	if cR != 0 {
		aa = bA
		ab = cR
		s = cP
		K = n + K
		ac = cQ
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if fL != 0 {
		goto bk
	}
	cY = aD
bl:
	aF = Fn20276(m, r, b+184, b+188, cY, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if fU == 0 {
		goto A
	}
	if aF != 0 {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aD != 0 {
		goto bm
	}
	c0 = 3
bn:
	Fn20285(m, r, cZ, c0, aD, b+136)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == 0 {
		aI = cZ
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c1 == 0 {
		N = aG
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+28)))
	if fW&32 == 0 {
		goto bo
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(aH)+144))
	*(*int32)(unsafe.Add(a, uint32(aH)+144)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	*(*int32)(unsafe.Add(a, uint32(aH)+128)) = fY - 1
	N = aG
o:
	if A == 0 {
		d = N
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+72))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+28)))
	if f4&32 == 0 {
		goto bj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(af)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(aK)+144))
	*(*int32)(unsafe.Add(a, uint32(aK)+144)) = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	*(*int32)(unsafe.Add(a, uint32(aK)+128)) = f6 - 1
	d = N
	goto b
bk:
	cS = *(*int32)(unsafe.Add(a, _consts[92]))
	L = aD
C:
	aE = L + 1
	if 2 <= uint32(aE) {
		goto bp
	}
	cW = 0
bq:
	if cW == aE {
		L = aE
		goto C
	}
	fR = *(*int32)(unsafe.Add(a, uint32(r)+36))
	fS = base.I32_div_u_s(cS, fR)
	if L == fS {
		L = aE
		goto C
	}
	cX = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cX
	cY = cX
	goto bl
bp:
	bB = 1
	cT = L - bB
	fM = *(*int32)(unsafe.Add(a, uint32(r)+40))
	fN = base.I32_div_u_s(fM, int32(5))
	fO = base.I32_rem_u_s(cT, fN+bB)
	cU = cT - fO
	fP = *(*int32)(unsafe.Add(a, uint32(r)+36))
	fQ = base.I32_div_u_s(cS, fP)
	if cU+bB == fQ {
		goto br
	}
	cV = 2
bs:
	cW = cV + cU
	goto bq
br:
	cV = 3
	goto bs
p:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c3 = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	c4 = 4
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	aa = bA
	ab = f8 - c4
	s = cP
	K = f9 + c4
	ac = cQ
	A = bC
	cO = c3
	goto s
bt:
	Fn19977(m, ae)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto p
bo:
	Fn19977(m, ad)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	N = aG
	goto o
B:
	c2 = 8
	*(*int32)(unsafe.Add(a, uint32(cO))) = int32(uint32((aI^base.I32_rotr(aI, int32(16)))&-16711936)>>(uint(c2)%32)) ^ base.I32_rotr(aI, c2)
	if A == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+72))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+28)))
	if f0&32 == 0 {
		goto bt
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)+144))
	*(*int32)(unsafe.Add(a, uint32(aJ)+144)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	*(*int32)(unsafe.Add(a, uint32(aJ)+128)) = f2 - 1
	goto p
A:
	if aF != 0 {
		N = aF
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aI = fZ
	goto B
bm:
	c0 = 4
	goto bn
an:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(gf) <= uint32(B) {
		goto bu
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+28)))
	if gh&4 == 0 {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if uint32(gi) < uint32(gj) {
		goto D
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ah)+104))
	if gk == 0 {
		goto bv
	}
	gl = Fn20013(m, O)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	aM = gl
E:
	if aM != 0 {
		d = aM
		goto b
	}
bv:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c9 = gw + B<<1
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+1)))
	P = gu + gv&(gx<<8|gy)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gz == 0 {
		goto bw
	}
bx:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[gB].(func(*base.Module, int32, int32, int32))(m, c, P, b+136)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if gD != gE {
		goto by
	}
	da = 0
bz:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	gI = gH & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	db = int32(*(*uint16)(unsafe.Add(a, uint32(b)+154)))
	if e != db {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if gJ != gK {
		goto q
	}
	gL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+17)))
	if gM != 0 {
		goto bA
	}
bB:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uint32(P) < uint32(gO+gP+10) {
		goto bC
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(gR) < uint32(P+e) {
		goto bD
	}
	if e != 0 {
		goto bE
	}
bF:
	d = 0
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 82837
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8646157
	c7 = 11
	Fn19918(m, c7, 9006668, b+80)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	d = c7
	goto b
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	if c8 != 0 {
		d = c8
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	gp = *(*int32)(unsafe.Add(a, uint32(ah)+168))
	if uint32(gp) < uint32(gn) {
		goto bG
	}
	gs = Fn20015(m, O)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	aM = gs
	goto E
bG:
	gq = Fn20014(m, O)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aM = gq
	goto E
bw:
	gA = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(f))) = gA
	goto bx
by:
	gF = Fn20367(m, c, P, b+136)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	da = gF
	goto bz
q:
	Fn20368(m, c, B, db, b+180)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if de == 0 {
		Q = B
		goto j
	}
	d = de
	goto b
bA:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if uint32(gN) <= uint32(e) {
		goto q
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82864
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	dc = 11
	Fn19918(m, dc, 9006668, b+16)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	d = dc
	goto b
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 82867
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	dd = 11
	Fn19918(m, dd, 9006668, b+32)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	d = dd
	goto b
bE:
	base.MemoryCopy(m, P, f, e)
	goto bF
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	dA = 11
	Fn19918(m, dA, 9006668, b - -64)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	y = dA
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 75094
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	dz = 11
	Fn19918(m, dz, 9006668, b+48)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	y = dz
	goto d
ao:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	dg = 1
	gY = bD + dg
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(c+bD<<2)+36)) = f
	*(*uint16)(unsafe.Add(a, uint32(c+bD<<(uint(dg)%32))+28)) = uint16(Q)
	goto v
t:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if dh != 0 {
		y = dh
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)+168))
	if uint32(g6) < uint32(g5) {
		goto bI
	}
	g9 = Fn20015(m, R)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	aO = g9
	goto u
bI:
	g7 = Fn20014(m, R)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aO = g7
	goto u
aq:
	di = 75074
	if aP != 0 {
		bI = di
		goto k
	}
	dj = 65536
	hg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+40))
	if hh == dj {
		al = dj
		goto ar
	}
	bI = di
	goto k
as:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if hl == 0 {
		goto l
	}
	if uint32(ak+2) <= uint32(al) {
		goto at
	}
	goto l
au:
	bE = dk - aj
	if bE <= ak {
		goto bH
	}
	bG = bE
	ds = int32(uint32(bE) >> 8)
	goto ax
av:
	dm = 4
	hn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dn = hn - aN
	if dm <= dn {
		goto bJ
	}
	do = dn
bK:
	dp = Fn20370(m, c, do)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if dp != 0 {
		y = dp
		goto d
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	dq = 1
	dr = (hp|hq<<8-dq)&65535 + dq
	goto aw
bJ:
	do = dm
	goto bK
ay:
	base.MemoryCopy(m, bG+aj, f, e)
	goto az
aA:
	base.MemoryCopy(m, aR+2, aR, du)
	goto aB
aC:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	dx = aj + hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+3)))
	hB = hA + 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+3)) = uint8(hB)
	goto aD
aE:
	aT = 7
	goto m
}
func Fn20565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ag, c, ah, v, ai, aj, d, w, x, ak, al, y, i, z, am int32
	var r, A, B, an, C, D, E, ao, F, ap, G, aq, H, k, l, ar int32
	var as, s, I, b, J, at, au, av, K, j, L, aw, N, ax, e, n int32
	var o, O, P, g, Q, f, ay, R, S, az, aA, T, U, V, W, aB int32
	var aC, aD, X, aE, aF, Y, aG, aH, aI, aJ, h, Z, aK, aL, t, aa int32
	var ab, aM, aN, ac, aO, aP, u, ad, ae, af, aQ, aR, p, aS int32
	q = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	if l3 != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	F = 56
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ap&8 != 0 {
		k = q
		l = F
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		k = q
		l = F
		goto c
	}
	aq = Fn28022(m, G)
	a = m.M
	H = aq & 1073741823
	k = H + 1
	l = (H + 60) & 2147483640
c:
	ar = Fn19943(m, l0, base.I64_extend_i32_u(l))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = k
	I = q
	b = ar
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if b == 0 {
		goto g
	}
	J = 52
	if l2 == 0 {
		j = J
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if at&2 != 0 {
		j = J
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if au != 0 {
		j = 16412
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if av != 0 {
		goto o
	}
	K = 65548
p:
	j = K
d:
	if 0 <= s {
		e = s
		goto e
	}
	L = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aw&8 != 0 {
		e = L
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		e = L
		goto e
	}
	ax = Fn28022(m, N)
	a = m.M
	e = ax&1073741823 + 1
e:
	if l2 != 0 {
		goto q
	}
	o = 52
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O&16384 != 0 {
		goto r
	}
	P = o
s:
	if O&65536 != 0 {
		goto t
	}
	g = P
u:
	if g != 0 {
		goto v
	}
w:
	if 51 < uint32(g) {
		f = o
		goto b
	}
	Q = 52 - g
	if Q == 0 {
		f = o
		goto b
	}
	base.MemoryFill(m, b+g, int32(0), Q)
	f = o
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = ay&-134299649 | (j&81920 | I)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if e != 0 {
		goto x
	}
	T = R
	U = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + (U+7)&-8
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (T|V)&8454144 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if V&4096 != 0 {
		goto z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aD != 146 {
		goto A
	}
	X = 0
B:
	aE = Fn20580(m, l0, W, X)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = aE
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if aG&1 != 0 {
		goto D
	}
E:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 != 0 {
		goto F
	}
	if Z&255 == 178 {
		u = h
		goto h
	}
	if h == 0 {
		goto G
	}
	ac = 0
	aO = Fn20565(m, l0, h, ac, ac)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = aO
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ae == ad {
		p = ad
		goto f
	}
	af = 0
	aQ = Fn20565(m, l0, ae, af, af)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	p = aQ
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
g:
	if l3 != 0 {
		goto H
	}
I:
	m.G0 = c + 16
	return b
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = -1
	I = 134217728
	b = ah
	goto n
m:
	v = 0
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < v {
		goto J
	}
	d = l1
	w = v
K:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&131072 != 0 {
		i = 52
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ak != 0 {
		i = 28
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if al != 0 {
		goto L
	}
	y = 12
M:
	i = y
i:
	if x&2048 != 0 {
		r = i
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		r = i
		goto j
	}
	am = Fn28022(m, z)
	a = m.M
	r = am&1073741823 + i + 1
j:
	A = (r + 7) & -8
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto N
	}
	C = A
O:
	D = C + w
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E != 0 {
		d = E
		w = D
		goto K
	}
	ao = m.G0
	m.G0 = ao + 32
	k = -1
	l = D
	goto c
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	y = 28
	goto M
N:
	an = Fn20741(m, B)
	a = m.M
	C = an + A
	goto O
a:
	return 0
o:
	K = 16412
	goto p
q:
	n = j & 60
	if n == 0 {
		f = n
		goto b
	}
	base.MemoryCopy(m, b, l1, n)
	f = n
	goto b
r:
	P = 28
	goto s
t:
	g = 12
	goto u
v:
	base.MemoryCopy(m, b, l1, g)
	goto w
x:
	S = b + f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if e != 0 {
		goto P
	}
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = aA
	U = e + f
	goto y
P:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, S, az, e)
	goto Q
z:
	aB = Fn20579(m, l0, W, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Y = aB
	goto C
A:
	X = l2
	goto B
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aI = Fn20736(m, l0, b, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	goto E
F:
	if Z&255 == 178 {
		t = h
		goto k
	}
	if h == 0 {
		goto R
	}
	aK = Fn20565(m, l0, h, 1, c+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = aK
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab == aa {
		p = aa
		goto f
	}
	aM = Fn20565(m, l0, ab, 1, c+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = aM
	goto f
R:
	t = 0
	goto k
G:
	u = 0
	goto h
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aS
	goto I
}
func Fn20579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, B, d, c, i, j, b, C, D, E, F, G, H, I, f, k int32
	var J, K, l, L, N, O, n, P, Q, o, R, S, T, p, U, q int32
	var V, W, r, X, Y, Z, aa, ab, s, t, g, u, h, ac, v, ad int32
	var w, x, ae, af, y, ag, ah, ai, z, aj, ak, A, al int32
	_ = ag
	e = 0
	B = m.G0
	d = B - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if l1 == e {
		goto b
	}
	c = l1
	i = e
	j = d
c:
	b = Fn19943(m, l0, 68)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = Fn20580(m, l0, D, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = Fn20689(m, l0, G, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k != 0 {
		goto d
	}
	l = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = Fn20580(m, l0, L, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n != 0 {
		goto f
	}
	o = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = Fn20580(m, l0, R, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if q != 0 {
		goto h
	}
	r = f
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aa = Fn20735(m, l0, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	if t != 0 {
		goto j
	}
	w = p
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ae != 0 {
		goto l
	}
	z = x
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	if z&255 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Fn20387(m, l0, b, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = d + 32
	return al
a:
	return 0
d:
	J = Fn20565(m, l0, k, l2, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
	goto e
f:
	P = Fn20565(m, l0, n, l2, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
	goto g
h:
	V = Fn20565(m, l0, q, l2, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = V
	goto i
j:
	g = t
	u = d + 4
p:
	h = Fn20736(m, l0, 0, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	if h == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if v != 0 {
		g = v
		u = h + 36
		goto p
	}
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ad
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if A != 0 {
		c = A
		i = b
		j = b + 44
		goto c
	}
	goto b
l:
	if x&255 != 0 {
		goto r
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 14133
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14134
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	ag = Fn20571(m, d+4, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	z = ai
	goto m
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	goto o
}
func Fn20580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, E, F, G, H, I, J, K, p, e, L, N, O, P, k, c int32
	var f, y, g, l, h, d, Q, R, q, S, n, T, U, r, z, s int32
	var i, j, t, u, V, v, W, X, Y, Z, o, w, A, B, aa, ab int32
	var C, ac, x int32
	var D int64
	b = 0
	if l1 == b {
		x = b
		goto d
	}
	if l0 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(E) <= uint32(l1) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(F) <= uint32(l1) {
		p = 128
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(G) {
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	p = H
e:
	e = Fn19943(m, l0, base.I64_extend_i32_s(p))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		x = b
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		goto g
	}
h:
	x = e
d:
	return x
c:
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		p = J
		goto e
	}
a:
	return 0
g:
	k = b
	c = b
	f = b
	y = b
i:
	g = e + k
	l = k + (l1 + 8)
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == 0 {
		goto j
	}
	d = Fn20565(m, l0, h, l2, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if R != 178 {
		i = c
		j = f
		goto b
	}
	if d == 0 {
		i = c
		j = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c != n {
		goto l
	}
	z = c
	s = f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	i = z
	j = s
b:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if u == t {
		w = t
		goto f
	}
	V = Fn28022(m, u)
	a = m.M
	v = V + 1
	D = base.I64_extend_i32_u(v)
	if l0 != 0 {
		goto n
	}
	Y = Fn19930(m, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = Y
o:
	if o == 0 {
		w = t
		goto f
	}
	if v != 0 {
		goto p
	}
q:
	w = o
f:
	A = 12
	*(*int32)(unsafe.Add(a, uint32(g+A))) = w
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(g+B))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l+A)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ab
	C = y + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < ac {
		k = k + B
		c = i
		f = j
		y = C
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	i = c
	j = f
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = S
	j = q
	goto b
l:
	if n != 0 {
		goto r
	}
	r = 0
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	z = n
	s = r
	goto m
r:
	T = Fn20565(m, l0, n, l2, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = T
	goto s
n:
	W = Fn19943(m, l0, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto o
p:
	base.MemoryCopy(m, o, u, v)
	goto q
}
func Fn20689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, an, g, ao, K, ap, h, L, d, N, b, aq, ar, as, at, au int32
	var av, O, aw, ax, ay, i, az, aA, aB, aC, aD, r, aE, aF, aG, s int32
	var aH, aI, aJ, aK, t, c, P, Q, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, R, a3, a4, j, a5, u int32
	var a6, v, a7, a8, a9, ba, k, e, l, S, w, bb, x, bc, bd, be int32
	var bf, n, T, y, z, bg, A, bh, bi, bj, bk, o, B, U, bl, V int32
	var C, D, bm, E, bn, bo, bp, bq, p, F, W, br, bs, bt, X, bu int32
	var Y, G, bv, bw, Z, q, bx, aa, H, by, bz, bA, ab, bB, bC, I int32
	var ac, ad, bD, J int32
	var ae, af, ag, ah, bE, ai, aj, ak, al, am, bF int64
	_, _, _ = aF, aX, aZ
	f = 0
	if l1 == f {
		J = f
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = Fn19943(m, l0, base.I64_extend_i32_u(an*48|8))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g == 0 {
		J = f
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ap {
		goto n
	}
o:
	J = g
e:
	return J
a:
	return 0
n:
	h = f
	L = f
p:
	d = g + h
	N = 20
	b = l1 + h
	aq = *(*int32)(unsafe.Add(a, uint32(b+N)))
	*(*int32)(unsafe.Add(a, uint32(d+N))) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	if ar&4 != 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+52)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+23))))
	if a5&1 != 0 {
		goto r
	}
	u = 0
	if j == u {
		e = u
		goto c
	}
	a6 = Fn28022(m, j)
	a = m.M
	v = a6 + 1
	aj = base.I64_extend_i32_u(v)
	if l0 != 0 {
		goto s
	}
	a9 = Fn19930(m, aj)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	k = a9
t:
	if k == 0 {
		e = u
		goto c
	}
	if v != 0 {
		goto u
	}
v:
	e = k
c:
	*(*int32)(unsafe.Add(a, uint32(d+52))) = e
	l = 0
	S = 8
	w = *(*int32)(unsafe.Add(a, uint32(b+S)))
	if w == l {
		y = l
		goto f
	}
	bb = Fn28022(m, w)
	a = m.M
	x = bb + 1
	ak = base.I64_extend_i32_u(x)
	if l0 != 0 {
		goto w
	}
	be = Fn19930(m, ak)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = be
x:
	T = 0
	if n == T {
		y = T
		goto f
	}
	if x != 0 {
		goto y
	}
z:
	y = n
f:
	*(*int32)(unsafe.Add(a, uint32(d+S))) = y
	z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if z == 0 {
		B = l
		goto g
	}
	bg = Fn28022(m, z)
	a = m.M
	A = bg + 1
	al = base.I64_extend_i32_u(A)
	if l0 != 0 {
		goto A
	}
	bj = Fn19930(m, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = bj
B:
	if o == 0 {
		B = l
		goto g
	}
	if A != 0 {
		goto C
	}
D:
	B = o
g:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = B
	U = 24
	bl = *(*int32)(unsafe.Add(a, uint32(b+U)))
	*(*int32)(unsafe.Add(a, uint32(d+U))) = bl
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+21))))
	if V&2 != 0 {
		goto E
	}
	if V&8 != 0 {
		goto F
	}
	X = 40
	bu = *(*int32)(unsafe.Add(a, uint32(b+X)))
	*(*int32)(unsafe.Add(a, uint32(d+X))) = bu
h:
	Y = 44
	G = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	*(*int32)(unsafe.Add(a, uint32(d+Y))) = G
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+22))))
	if bv&2 != 0 {
		goto G
	}
H:
	Z = 16
	q = *(*int32)(unsafe.Add(a, uint32(b+Z)))
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = q
	if q != 0 {
		goto I
	}
J:
	aa = 48
	H = *(*int32)(unsafe.Add(a, uint32(b+aa)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	if by&8 != 0 {
		goto K
	}
	ab = 0
	if H == ab {
		I = ab
		goto i
	}
	bB = Fn20565(m, l0, H, l2, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	I = bB
i:
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = I
	ac = 32
	bF = *(*int64)(unsafe.Add(a, uint32(b+ac)))
	*(*int64)(unsafe.Add(a, uint32(d+ac))) = bF
	ad = L + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad < bD {
		h = h + 48
		L = ad
		goto p
	}
	goto o
q:
	if l0 != 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, _consts[94]))
	if au != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, _consts[95]))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = aJ
N:
	if t == 0 {
		goto b
	}
	c = t
j:
	P = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bE = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bE
	ai = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	Q = Fn20579(m, l0, base.I32_wrap_i64(ai), l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		e = c
		goto c
	}
	if l0 == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aM) <= uint32(c) {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aN) <= uint32(c) {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(aP) {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
b:
	R = d + 21
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	a4 = a3 & 65531
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(a4)
	e = 0
	goto c
L:
	as = Fn19943(m, l0, 16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
	goto N
M:
	av = *(*int32)(unsafe.Add(a, _consts[96]))
	O = m.T0[av].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(ax) <= 15 {
		goto P
	}
Q:
	ae = *(*int64)(unsafe.Add(a, _consts[98]))
	if ae <= 0 {
		goto d
	}
	af = base.I64_extend_i32_s(O)
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	if ae-af <= ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
d:
	ay = *(*int32)(unsafe.Add(a, _consts[95]))
	i = m.T0[ay].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[93]))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[99]))
	r = aB + aD
	*(*int32)(unsafe.Add(a, _consts[99])) = r
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(aE) < uint32(r) {
		goto S
	}
T:
	aF = 25704452
	aG = *(*int32)(unsafe.Add(a, _consts[102]))
	s = aG + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = s
	aH = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(s) <= uint32(aH) {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = s
	c = i
	goto j
P:
	*(*int32)(unsafe.Add(a, _consts[97])) = 16
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
	ah = *(*int64)(unsafe.Add(a, _consts[104]))
	if ah == 0 {
		goto d
	}
	if ag < ah-af {
		goto d
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[101])) = r
	goto T
k:
	aT = *(*int32)(unsafe.Add(a, _consts[94]))
	if aT != 0 {
		goto U
	}
V:
	a1 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[a1].(func(*base.Module, int32))(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
l:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aR == 0 {
		goto k
	}
	Fn19923(m, l0, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
U:
	aU = *(*int32)(unsafe.Add(a, _consts[93]))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 25704416
	aY = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aY - aV
	aZ = 25704452
	a0 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = a0 - 1
	goto V
r:
	e = j
	goto c
s:
	a7 = Fn19943(m, l0, aj)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = a7
	goto t
u:
	base.MemoryCopy(m, k, j, v)
	goto v
w:
	bc = Fn19943(m, l0, ak)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = bc
	goto x
y:
	base.MemoryCopy(m, n, w, x)
	goto z
A:
	bh = Fn19943(m, l0, al)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto B
C:
	base.MemoryCopy(m, o, z, A)
	goto D
E:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if D == C {
		F = C
		goto m
	}
	bm = Fn28022(m, D)
	a = m.M
	E = bm + 1
	am = base.I64_extend_i32_u(E)
	if l0 != 0 {
		goto W
	}
	bp = Fn19930(m, am)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	p = bp
X:
	if p == 0 {
		F = C
		goto m
	}
	if E != 0 {
		goto Y
	}
Z:
	F = p
m:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = F
	goto h
W:
	bn = Fn19943(m, l0, am)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = bn
	goto X
Y:
	base.MemoryCopy(m, p, D, E)
	goto Z
F:
	W = 40
	br = *(*int32)(unsafe.Add(a, uint32(b+W)))
	bs = Fn20580(m, l0, br, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+W))) = bs
	goto h
G:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
	goto H
I:
	bx = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bx + 1
	goto J
K:
	bz = Fn20739(m, l0, H)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	I = bz
	goto i
}
func Fn20734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, x, e, b, aL, b0, b1, b2, b3, L, b4, b5, b6, b7, b8, d int32
	var aj, b9, aM, ak, ca, cb, al, am, cc, aN, y, cd, w, ce, cf, cg int32
	var ch, ci, cj, N, an, ck, aO, cl, cm, cn, co, cp, O, cq, ao, cr int32
	var cs, ct, P, cu, aP, cv, cw, cx, cy, aQ, aR, ap, cz, cA, cB, cC int32
	var z, aS, aT, aq, cD, cE, cF, cG, A, aU, cH, cI, cJ, cK, aV, i int32
	var j, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, k, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, aW, dk, Q, aX, aY, dl, dm, dn, do, dp, aZ int32
	var dq, dr, ds, dt, ar, a0, du, dv, dw, R, dx, as, dy, dz, dA, S int32
	var dB, h, B, g, a1, dC, a2, a3, dD, a4, dE, dF, t, T, dG, dH int32
	var dI, dJ, C, a5, at, dK, c, dL, u, dM, a6, dN, a7, dO, dP, dQ int32
	var dR, dS, a8, U, dT, dU, V, W, dV, dW, dX, dY, X, a9, ba, dZ int32
	var D, Y, au, d0, bb, d1, d2, d3, d4, av, bc, d5, d6, l, n, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var Z, eo, ep, bd, be, aa, aw, bf, ax, eq, bg, bh, er, bi, es, et int32
	var eu, ev, bj, ew, ex, E, ey, ab, ez, bk, eA, ay, eB, eC, bl, bm int32
	var f, eD, ac, eE, bn, az, bo, aA, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, bp, eV, aB, eW, eX, F, bq, br int32
	var eY, eZ, e0, aC, e1, bs, bt, bu, bv, bw, e2, bx, by, bz, bA, bB int32
	var e3, v, r, bC, aD, G, bD, aE, bE, e4, e5, e6, e7, bF, e8, bG int32
	var e9, aF, fa, bH, fb, fc, fd, bI, fe, ff, ad, fg, fh, fi, fj, fk int32
	var H, fl, ae, fm, fn, fo, bJ, fp, I, aG, fq, fr, fs, ft, bK, fu int32
	var aH, fv, fw, fx, bL, fy, J, bM, bN, af, aI, fz, aJ, fA, s, fB int32
	var bO, fC, fD, fE, bP, o, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, bQ, ag, fY, fZ, f0, aK, f1 int32
	var bR, f2, f3, f4, ah, ai, f5, f6, f7, bS, bT, bU, f8, f9, ga, bV int32
	var gb, K, bW, gc, bX, p, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu int32
	var bY, bZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cA, cE, cW, cY, de, dg, ei, ek, e5, fw, fQ, fS, f2, f9, gp, gr
	q = 0
	x = m.G0
	e = x + -64
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aL&64 != 0 {
		h = q
		B = q
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b0 != 0 {
		h = q
		B = q
		goto e
	}
	if aL&4096 == 0 {
		d = q
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+4)))
	if b2&2 != 0 {
		d = q
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = Fn19943(m, b3, 24)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if L == 0 {
		d = q
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	b7 = Fn20723(m, l0, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b7
	d = L
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj&33554432 == 0 {
		goto G
	}
H:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cq <= O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + 1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = ct + O*20
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(P)+1)) = bY
	cu = 15
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(P)+9)) = bY
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	aP = O
J:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if cv&16 != 0 {
		goto K
	}
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cz <= ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = cC + ap*20
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(z))) = 10
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cD <= aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = cG + aq*20
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(A))) = 117
P:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+87)))
	if cJ != 0 {
		goto Q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aV = cK + aP*20
R:
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = cH
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto S
	}
	k = i
T:
	if k == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+356))
	if uint32(c3) <= uint32(d) {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+348))
	if uint32(c4) <= uint32(d) {
		goto U
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+352))
	if uint32(d) < uint32(c6) {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	*(*int32)(unsafe.Add(a, uint32(k)+336)) = d
b:
	m.G0 = e - -64
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a1 == 176 {
		goto V
	}
	a2 = a1
W:
	a3 = a2 & 255
	if a3 != 177 {
		goto X
	}
	a4 = g
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	t = dF
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l2
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dG <= T {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = dJ + T*20
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(C))) = 120
	at = T
ab:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn20634(m, dK, t, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if dM&16 != 0 {
		goto ac
	}
	if u == 0 {
		s = h
		goto d
	}
	f = g
f:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ac = eD
ad:
	switch ac - 139 {
	case 0:
		goto ae
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto j
	case 29:
		goto af
	case 31:
		goto ag
	case 33:
		goto ah
	case 38:
		goto s
	case 39:
		goto ai
	default:
	}
	if ac == 36 {
		goto aj
	}
j:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+5)))
	if eT&1056 != 0 {
		goto ak
	}
	if ac == 176 {
		goto al
	}
am:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aB = eV
t:
	F = base.I32_extend8_s(aB)
u:
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(F)
	bq = 65
	if bq <= F {
		goto an
	}
	br = bq
ao:
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(br)
ap:
	if c != 0 {
		goto aq
	}
ar:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aC == 0 {
		goto as
	}
	bt = aC - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bt)
	bu = l0 + 136
	bv = bt & 255
	bw = *(*int32)(unsafe.Add(a, uint32(bu+bv<<2)))
	if bv != 0 {
		goto at
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bx = e2
	by = bw
au:
	bz = bx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bz
	v = bz
	r = by
av:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < bC {
		goto aw
	}
	af = h
ax:
	if r == 0 {
		goto v
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aI) {
		goto v
	}
	fz = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l0+aI<<2)+136)) = r
v:
	if v == 0 {
		s = af
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aJ) {
		s = af
		goto d
	}
	fA = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(l0+aJ<<2)+136)) = v
	s = af
d:
	if B != 0 {
		goto ay
	}
az:
	if c == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if fC != 0 {
		goto aA
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at < 0 {
		goto aB
	}
	bQ = at
aC:
	ag = fW + bQ*20
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if fY != 0 {
		goto aD
	}
	f0 = 247
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(f0)
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = c
c:
	if s == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f1 <= aK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = f4 + aK*20
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ah))) = 138
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6 != 0 {
		goto aG
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bS = f7 + s*20
aH:
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = ai
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f8 <= ai {
		goto aI
	}
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai + bV
	gb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = gb + ai*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(K))) = 69
aJ:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bW
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bW)
	goto b
a:
	return
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aY
	if d == 0 {
		goto k
	}
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = int32(1) << (uint(do&7) % 32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dp)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if dq != 0 {
		goto aK
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = ds + dt*20
	a0 = ar - 19
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if du != 0 {
		goto aL
	}
	dw = 238
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(ar-4))) = d
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dx <= R {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = dA + R*20
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(S)+1)) = bZ
	dB = 15
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dB)
	*(*int64)(unsafe.Add(a, uint32(S)+9)) = bZ
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	h = R
	B = d
	goto e
aN:
	aW = an + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = dk + an*20
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(Q))) = 76
	aY = aW
	goto w
G:
	if d == 0 {
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(uint32(b9)>>(uint(aM&7)%32))&1 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+87)))
	if cb != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+104))
	am = 20
	cc = *(*int32)(unsafe.Add(a, uint32(ak)+108))
	aN = al + cc*am - am
	if uint32(aN) <= uint32(al+am) {
		goto g
	}
	y = al + 36
aO:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(y-15))))
	if cd != 238 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ce == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM != cf {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = Fn28015(m, cg, ch)
	a = m.M
	if ci == 0 {
		goto aP
	}
l:
	if uint32(y+4) < uint32(aN) {
		y = y + 20
		goto aO
	}
g:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = cj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj | 33554432
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an < ck {
		goto aN
	}
	aO = 0
	cl = Fn20127(m, b, 76, aO, N, aO)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aY = cl + 1
	goto w
aP:
	cn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj | 33554432
	cp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = cp
	goto H
I:
	ao = 0
	cr = Fn20127(m, b, 15, ao, ao, ao)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aP = cr
	goto J
K:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cx
	Fn20603(m, l0, 0, 8960130, x+-48)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto L
M:
	cA = Fn20127(m, b, 10, aR, aQ, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto N
O:
	cE = Fn20127(m, b, 117, l2, aT, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto P
Q:
	aV = 25704920
	goto R
S:
	if i == 0 {
		goto x
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(cL) <= uint32(j) {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(cM) <= uint32(j) {
		goto aQ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(j) < uint32(cO) {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+336))
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	*(*int32)(unsafe.Add(a, uint32(i)+336)) = j
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = c2
	goto T
x:
	cS = *(*int32)(unsafe.Add(a, _consts[94]))
	if cS != 0 {
		goto aR
	}
aS:
	c0 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[c0].(func(*base.Module, int32))(m, j)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto m
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+528))
	if cQ == 0 {
		goto x
	}
	Fn19923(m, i, j)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto m
aQ:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+344))
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	*(*int32)(unsafe.Add(a, uint32(i)+344)) = j
	goto m
aR:
	cT = *(*int32)(unsafe.Add(a, _consts[93]))
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 25704416
	cX = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = cX - cU
	cY = 25704452
	cZ = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = cZ - 1
	goto aS
q:
	da = *(*int32)(unsafe.Add(a, _consts[94]))
	if da != 0 {
		goto aT
	}
aU:
	di = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[di].(func(*base.Module, int32))(m, d)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
r:
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+528))
	if c8 == 0 {
		goto q
	}
	Fn19923(m, k, d)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
U:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	*(*int32)(unsafe.Add(a, uint32(k)+344)) = d
	goto b
aT:
	db = *(*int32)(unsafe.Add(a, _consts[93]))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = 25704416
	df = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = df - dc
	dg = 25704452
	dh = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = dh - 1
	goto aU
aK:
	Fn20131(m, aZ, -18, d)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto k
aL:
	Fn20118(m, b, ar-20, d, -18)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto k
aM:
	as = 0
	dy = Fn20127(m, b, 15, as, as, as)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	h = dy
	B = d
	goto e
V:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	a2 = dC
	goto W
X:
	if a3 != 139 {
		t = 1
		goto Z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a4 = dD
	goto Y
aa:
	dH = Fn20127(m, b, 120, l2, t, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	at = dH
	goto ab
aV:
	if c == 0 {
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = gc - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(gd) <= uint32(c) {
		goto z
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)+348))
	if uint32(ge) <= uint32(c) {
		goto aW
	}
	gg = *(*int32)(unsafe.Add(a, uint32(p)+352))
	if uint32(c) < uint32(gg) {
		goto z
	}
	gh = *(*int32)(unsafe.Add(a, uint32(p)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = gh
	*(*int32)(unsafe.Add(a, uint32(p)+336)) = c
	goto b
ac:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dN
	if h != 0 {
		goto aX
	}
	a7 = 9296559
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	Fn20603(m, l0, 1, 8960111, e)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if dP != t {
		s = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = l2
	dQ = 9
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	dR = Fn20723(m, l0, l1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = dR
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == a8 {
		goto aZ
	}
	if h == 0 {
		goto a0
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+82)))
	if dT&8 != 0 {
		D = 0
		Y = U
		goto n
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = dU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV <= W {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W + 1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	X = dY + W*20
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(X))) = 42949672960079
	ba = W
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = V
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = ba
	Y = dZ
n:
	au = Fn20579(m, Y, u, 0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if d1 == 0 {
		goto a3
	}
	av = bb
	bc = q
a4:
	if au != 0 {
		goto a5
	}
	l = av
a6:
	n = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if n == 0 {
		goto h
	}
	if l == 0 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(d7) <= uint32(n) {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+348))
	if uint32(d8) <= uint32(n) {
		goto a7
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)+352))
	if uint32(n) < uint32(ea) {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)+336))
	*(*int32)(unsafe.Add(a, uint32(n))) = eb
	*(*int32)(unsafe.Add(a, uint32(l)+336)) = n
h:
	if D == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if ep == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = Z
	if Z != 0 {
		goto o
	}
	be = 25704920
a9:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 10
o:
	if bc == 0 {
		goto aV
	}
	if t <= 0 {
		s = h
		goto d
	}
	aa = 8
	aw = c + 20
	bf = t
ba:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ax == 176 {
		goto bb
	}
	bg = ax
bc:
	bh = bg & 255
	if bh != 177 {
		goto bd
	}
	bi = g
be:
	es = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if et < 2 {
		E = g
		goto C
	}
	if ax != 139 {
		goto bf
	}
bg:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = ev
bh:
	ew = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+aa)))
	E = ex
C:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if ey&2 != 0 {
		goto bi
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa+a6)))
	if ab != 0 {
		goto bj
	}
bk:
	bk = Fn20153(m, l0, E)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if bk != 0 {
		bl = bk
		goto bl
	}
	ay = ab
D:
	eB = Fn20153(m, l0, ay)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bl = eB
bl:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl
	bm = bf - 1
	if bm != 0 {
		aa = aa + 16
		aw = aw + 4
		bf = bm
		goto ba
	}
	s = h
	goto d
aX:
	a7 = 9357320
	goto aY
aZ:
	D = 0
	Y = U
	goto n
a0:
	D = 0
	Y = U
	goto n
a1:
	dW = Fn20127(m, b, 79, 10000, V, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ba = dW
	goto a2
a3:
	d2 = Fn20496(m, l0, au, x+-28)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = d4
	bc = base.B2i32(d2 == 0)
	goto a4
a5:
	Fn20387(m, av, au, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = d6
	goto a6
A:
	ee = *(*int32)(unsafe.Add(a, _consts[94]))
	if ee != 0 {
		goto bm
	}
bn:
	em = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[em].(func(*base.Module, int32))(m, n)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto h
B:
	ec = *(*int32)(unsafe.Add(a, uint32(l)+528))
	if ec == 0 {
		goto A
	}
	Fn19923(m, l, n)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto h
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+344))
	*(*int32)(unsafe.Add(a, uint32(n))) = d9
	*(*int32)(unsafe.Add(a, uint32(l)+344)) = n
	goto h
bm:
	ef = *(*int32)(unsafe.Add(a, _consts[93]))
	eg = m.T0[ef].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = 25704416
	ej = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = ej - eg
	ek = 25704452
	el = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = el - 1
	goto bn
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bd+h*20)+12)) = Z
	if Z != 0 {
		goto o
	}
	be = bd + D*20
	goto a9
bb:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bg = eq
	goto bc
bd:
	if bh != 139 {
		E = g
		goto C
	}
	er = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = er
	goto be
bf:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if eu != 139 {
		bj = g
		goto bh
	}
	goto bg
bi:
	ay = E
	goto D
bj:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if ez&2 != 0 {
		ay = ab
		goto D
	}
	goto bk
aj:
	eW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eX = Fn20481(m, eW, 0)
	a = m.M
	F = base.I32_extend8_s(eX)
	goto u
s:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+8)))
	f = eS
	goto f
ah:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eQ != 88 {
		goto j
	}
	goto s
ai:
	eL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	eO = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	eP = *(*int32)(unsafe.Add(a, uint32(eN+eO<<4+8)))
	f = eP
	goto f
ae:
	eI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	f = eK
	goto f
E:
	bo = 68
	aA = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if aA < 0 {
		aB = bo
		goto t
	}
	eF = int32(*(*int16)(unsafe.Add(a, uint32(az)+34)))
	if eF <= aA {
		aB = bo
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG+aA*12)+5)))
	F = base.I32_extend8_s(eH)
	goto u
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bn == 0 {
		goto j
	}
	az = bn
	goto E
af:
	eE = *(*int32)(unsafe.Add(a, uint32(f)+44))
	az = eE
	goto E
ak:
	eU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	f = eU
	goto f
al:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bp != 176 {
		ac = bp
		goto ad
	}
	goto am
an:
	if F != 69 {
		goto ap
	}
	br = 67
	goto ao
aq:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eZ = Fn20153(m, l0, eY)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eZ
	goto ar
at:
	bA = 2
	bB = aC - bA
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bB)
	e3 = *(*int32)(unsafe.Add(a, uint32(bu+bB&255<<(uint(bA)%32))))
	v = e3
	r = bw
	goto av
as:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bs = e1 + 1
	bx = bs
	by = bs
	goto au
aw:
	aD = u + 8
	G = h
	bD = bC + 1
bo:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	bE = 0
	if G == bE {
		H = bE
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 14067
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 14068
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0
	e4 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(e4)
	if aE == 0 {
		H = G
		goto p
	}
	e5 = Fn20528(m, x+-28, aE)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	if e7 != 0 {
		H = G
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if e8 != 0 {
		goto F
	}
	bG = G * 20
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aF = bG + e9
	fa = int32(*(*int8)(unsafe.Add(a, uint32(aF-19))))
	bH = aF - 4
	fb = *(*int32)(unsafe.Add(a, uint32(bH)))
	Fn20131(m, bF, fa, fb)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	fd = 189
	*(*uint16)(unsafe.Add(a, uint32(aF-20))) = uint16(fd)
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+87)))
	if fe != 0 {
		goto F
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = ff + bG
	fg = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	fh = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	Fn20131(m, bI, fg, fh)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 0
	fj = 189
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(fj)
F:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fk & -33554433
	H = 0
p:
	Fn20546(m, l0, aE, r)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fm <= ae {
		goto bp
	}
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + bJ
	fp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = fp + ae*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(I))) = 99
	aG = ae
bq:
	fq = *(*int32)(unsafe.Add(a, uint32(b)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+87)))
	if fr == 0 {
		goto br
	}
bs:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fv <= aH {
		goto bt
	}
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + bL
	fy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = fy + aH*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(J))) = 64908
bu:
	bM = 1
	bN = bD - bM
	if bM < bN {
		aD = aD + 16
		G = H
		bD = bN
		goto bo
	}
	af = H
	goto ax
bp:
	fn = Fn20127(m, b, 99, r, 1, v)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aG = fn
	goto bq
br:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG < 0 {
		goto bv
	}
	bK = aG
bw:
	Fn20118(m, b, fs+bK*20, x+-29, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto bs
bv:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bK = ft - 1
	goto bw
bt:
	fw = Fn20116(m, b, 140, l2, v, r, 1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto bu
ay:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(fB)
	goto az
aA:
	fD = *(*int32)(unsafe.Add(a, uint32(bO)+528))
	if fD != 0 {
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = fE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(fF) <= uint32(c) {
		goto bx
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)+348))
	if uint32(fG) <= uint32(c) {
		goto by
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)+352))
	if !(uint32(c) < uint32(fI)) {
		fJ = *(*int32)(unsafe.Add(a, uint32(o)+336))
		*(*int32)(unsafe.Add(a, uint32(c))) = fJ
		*(*int32)(unsafe.Add(a, uint32(o)+336)) = c
		goto c
	}
bx:
	fK = *(*int32)(unsafe.Add(a, uint32(o)+528))
	if fK != 0 {
		goto bz
	}
	fM = *(*int32)(unsafe.Add(a, _consts[94]))
	if fM != 0 {
		goto bA
	}
bB:
	fU = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[fU].(func(*base.Module, int32))(m, c)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto c
by:
	fH = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = c
	goto c
bz:
	Fn19923(m, o, c)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto c
bA:
	fN = *(*int32)(unsafe.Add(a, _consts[93]))
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = 25704416
	fR = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = fR - fO
	fS = 25704452
	fT = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = fT - 1
	goto bB
aB:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bQ = fX - 1
	goto aC
aD:
	Fn20118(m, b, ag, c, -9)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto c
aE:
	bR = 0
	f2 = Fn20127(m, b, 138, l2, bR, bR)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto aF
aG:
	bS = 25704920
	goto aH
aI:
	f9 = Fn20127(m, b, 69, bU, bT, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto aJ
z:
	gi = *(*int32)(unsafe.Add(a, uint32(p)+528))
	if gi != 0 {
		goto bC
	}
	gk = *(*int32)(unsafe.Add(a, _consts[94]))
	if gk != 0 {
		goto bD
	}
bE:
	gt = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[gt].(func(*base.Module, int32))(m, c)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto b
aW:
	gf = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = c
	goto b
bC:
	Fn19923(m, p, c)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto b
bD:
	gl = *(*int32)(unsafe.Add(a, _consts[93]))
	gm = m.T0[gl].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = 25704416
	gq = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = gq - gm
	gr = 25704452
	gs = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = gs - 1
	goto bE
}
func Fn20735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, h, y, z, A, B, b, n, d, o, e, p, f, C, D int32
	var E, q, F, G, H, r, s, i, I, j, J, K, L, N, g, k int32
	var t, O, u, P, l int32
	var v, w int64
	c = 0
	if l1 == c {
		l = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = x*24 + 12
	v = base.I64_extend_i32_u(h)
	if l0 != 0 {
		goto d
	}
	A = Fn19930(m, v)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
e:
	if b == 0 {
		l = c
		goto b
	}
	if h != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if 0 < n {
		goto h
	}
i:
	l = b
b:
	return l
d:
	y = Fn19943(m, l0, v)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		goto e
	}
a:
	return 0
f:
	base.MemoryFill(m, b, int32(0), h)
	goto g
h:
	d = 0
	o = c
j:
	e = d + b
	p = 20
	f = l1 + d
	C = *(*int32)(unsafe.Add(a, uint32(f+p)))
	D = Fn20579(m, l0, C, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+p))) = D
	q = 16
	F = *(*int32)(unsafe.Add(a, uint32(f+q)))
	G = Fn20580(m, l0, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+q))) = G
	r = 12
	s = 0
	i = *(*int32)(unsafe.Add(a, uint32(f+r)))
	if i == s {
		k = s
		goto c
	}
	I = Fn28022(m, i)
	a = m.M
	j = I + 1
	w = base.I64_extend_i32_u(j)
	if l0 != 0 {
		goto k
	}
	L = Fn19930(m, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
l:
	if g == 0 {
		k = 0
		goto c
	}
	if j != 0 {
		goto m
	}
n:
	k = g
c:
	*(*int32)(unsafe.Add(a, uint32(e+r))) = k
	t = 32
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(O)
	u = o + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < P {
		d = d + 24
		o = u
		goto j
	}
	goto i
k:
	J = Fn19943(m, l0, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = J
	goto l
m:
	base.MemoryCopy(m, g, i, j)
	goto n
}
func Fn20736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, K, L, N, O, s, P, Q, R, e, S, T, U, V, W, h int32
	var X, Y, Z, i, aa, ab, ac, ad, j, b, k, l, ae, n, af, ag int32
	var ah, ai, f, t, o, p, aj, q, ak, al, am, an, g, r, u, v int32
	var w, ao, ap, x, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, y, z, aD, aE, A, B, C, aF, aG, D, aH, d int32
	var E, F, G, H, I, J, aI int64
	_ = Y
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	if l0 != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[94]))
	if N != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[95]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = ac
i:
	if j == 0 {
		d = c
		goto b
	}
	b = j
d:
	k = 0
	base.MemoryFill(m, b, k, int32(100))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == k {
		o = k
		goto e
	}
	ae = Fn28022(m, l)
	a = m.M
	n = ae + 1
	I = base.I64_extend_i32_u(n)
	if l0 != 0 {
		goto j
	}
	ah = Fn19930(m, I)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = ah
k:
	t = 0
	if f == t {
		o = t
		goto e
	}
	if n != 0 {
		goto l
	}
m:
	o = f
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p == 0 {
		r = c
		goto f
	}
	aj = Fn28022(m, p)
	a = m.M
	q = aj + 1
	J = base.I64_extend_i32_u(q)
	if l0 != 0 {
		goto n
	}
	am = Fn19930(m, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = am
o:
	if g == 0 {
		r = c
		goto f
	}
	if q != 0 {
		goto p
	}
q:
	r = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if v != 0 {
		goto r
	}
	x = u
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = Fn20580(m, l0, ar, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	au = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	av = Fn20580(m, l0, au, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+17)))
	*(*uint16)(unsafe.Add(a, uint32(b)+17)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+96)))
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aC)
	y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if y != 0 {
		goto t
	}
	A = u
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if B != 0 {
		goto v
	}
	D = 0
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+19)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aH)
	d = b
b:
	return d
g:
	K = Fn19943(m, l0, 100)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		j = K
		goto i
	}
a:
	return 0
h:
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	s = m.T0[O].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(Q) <= 99 {
		goto x
	}
y:
	E = *(*int64)(unsafe.Add(a, _consts[98]))
	if E <= 0 {
		goto c
	}
	F = base.I64_extend_i32_s(s)
	G = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	if E-F <= G {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
c:
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	e = m.T0[R].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[99]))
	h = U + W
	*(*int32)(unsafe.Add(a, _consts[99])) = h
	X = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(X) < uint32(h) {
		goto A
	}
B:
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[102]))
	i = Z + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	aa = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(i) <= uint32(aa) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = i
	b = e
	goto d
x:
	*(*int32)(unsafe.Add(a, _consts[97])) = 100
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
	H = *(*int64)(unsafe.Add(a, _consts[104]))
	if H == 0 {
		goto c
	}
	if G < H-F {
		goto c
	}
	d = c
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[101])) = h
	goto B
j:
	af = Fn19943(m, l0, I)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
	goto k
l:
	base.MemoryCopy(m, f, l, n)
	goto m
n:
	ak = Fn19943(m, l0, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = ak
	goto o
p:
	base.MemoryCopy(m, g, p, q)
	goto q
r:
	w = 0
	ao = Fn20565(m, l0, v, w, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = ao
	goto s
t:
	z = 0
	aD = Fn20565(m, l0, y, z, z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = aD
	goto u
v:
	C = 0
	aF = Fn20565(m, l0, B, C, C)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	D = aF
	goto w
}
func Fn21284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var hy, b, dA, hz, hA, hB, dB, hC, hD, hE, hF, hG, ay, hH, J, dC int32
	var hI, hJ, bi, g, hK, bj, bk, bl, hL, dD, dE, hM, dF, hN, hO, hP int32
	var dG, hQ, hR, p, hS, h, d, Y, hT, dH, bm, hU, dI, hV, hW, bn int32
	var hX, hY, hZ, dJ, az, dK, h0, dL, h1, h2, h3, h4, h5, dM, h6, dN int32
	var h7, dO, dP, h8, h9, ia, bo, bp, ib, bq, dQ, br, ic, dR, dS, bs int32
	var id, bt, aA, dT, ie, ig, dU, ih, ii, bu, dV, ij, ik, il, dW, dX int32
	var dY, aB, bv, im, in, io, bw, bx, ip, iq, dZ, d0, ir, is, d1, by int32
	var d2, it, bz, bA, iu, iv, bB, iw, ix, aC, aD, Z, d3, d4, d5, iy int32
	var d6, bC, aa, bD, bE, d7, bF, bG, d8, bH, d9, ab, ea, eb, ec, iz int32
	var bI, bJ, ac, iA, bK, iB, iC, iD, ed, bL, ee, c, iE, ef, iF, i int32
	var e, ad, iG, eg, bM, iH, eh, iI, iJ, bN, iK, iL, iM, ei, aE, ej int32
	var iN, ek, iO, iP, iQ, iR, iS, el, iT, em, iU, en, eo, iV, iW, iX int32
	var bO, bP, iY, bQ, ep, bR, iZ, eq, er, bS, i0, bT, aF, es, i1, i2 int32
	var et, i3, i4, bU, eu, i5, i6, i7, ev, ew, ex, aG, bV, i8, i9, ja int32
	var bW, bX, jb, jc, ey, ez, jd, je, eA, bY, eB, jf, bZ, b0, jg, jh int32
	var b1, ji, jj, aH, aI, ae, eC, eD, eE, jk, eF, b2, af, b3, b4, eG int32
	var b5, b6, eH, b7, eI, ag, eJ, eK, eL, jl, b8, b9, ah, jm, ca, jn int32
	var jo, jp, jq, jr, f, ai, js, eM, cb, jt, eN, ju, jv, cc, jw, jx int32
	var jy, eO, aJ, eP, jz, eQ, jA, jB, jC, jD, jE, eR, jF, eS, jG, eT int32
	var eU, jH, jI, jJ, cd, ce, jK, cf, eV, cg, jL, eW, eX, ch, jM, ci int32
	var aK, eY, jN, jO, eZ, jP, jQ, cj, e0, jR, jS, jT, e1, e2, e3, aL int32
	var ck, jU, jV, jW, cl, cm, jX, jY, e4, e5, jZ, j0, e6, cn, e7, j1 int32
	var co, cp, j2, j3, cq, j4, j5, aM, aN, aj, e8, e9, fa, j6, fb, cr int32
	var ak, cs, ct, fc, cu, cv, fd, cw, fe, al, ff, fg, fh, j7, cx, cy int32
	var am, j8, cz, j9, ka, kb, kc, fi, fj, kd, cA, fk, ke, fl, kf, kg int32
	var kh, ki, kj, an, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, fm, ku int32
	var kv, kw, fn, fo, kx, ky, cB, kz, kA, kB, kC, kD, kE, kF, kG, kH int32
	var kI, aO, fp, fq, cC, kJ, kK, fr, ao, kL, fs, ft, kM, cD, kN, kO int32
	var kP, kQ, cE, fu, kR, kS, fv, fw, kT, K, kU, fx, fy, kV, cF, kW int32
	var kX, kY, kZ, fz, k0, k1, k2, k3, k4, L, N, k5, k6, k7, k8, ap int32
	var aq, k9, la, lb, lc, ld, le, lf, lg, lh, li, y, z, o, lj, lk int32
	var ll, cG, lm, fA, ln, lo, lp, lq, lr, cH, fB, ls, fC, lt, lu, lv int32
	var lw, lx, ar, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, cI, fD, lI int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, aP, lU, q, cJ, as int32
	var aQ, fE, cK, lV, lW, cL, lX, lY, cM, fF, cN, lZ, l7, fG, l8, l9 int32
	var ma, fH, fI, mb, mc, aR, fJ, cO, cP, md, me, mf, fK, mg, fL, mh int32
	var fM, mi, fN, fO, fP, fQ, fR, fS, r, mj, mk, ml, mm, mn, mo, mp int32
	var mq, mr, ms, mt, mu, mv, mw, mx, my, mz, fT, mA, cQ, aS, fU, fV int32
	var mB, s, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, aT, aU, mW, fW, fX, mX, cR, mY, mZ, m0 int32
	var m1, m2, cS, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, fY, aV, aW int32
	var nd, ne, fZ, aX, nf, f0, ng, cT, nh, ni, nj, nk, nl, nm, nn, no int32
	var np, nq, nr, O, ns, f1, nt, n, nu, nv, nw, nx, ny, aY, f2, f3 int32
	var nz, nA, nB, nC, nD, f4, nE, nF, f5, nG, f6, nH, nI, nJ, nK, nL int32
	var at, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, f7, nW, nX, nY, nZ int32
	var n0, n1, n2, n3, n4, n5, n6, n7, aZ, t, n8, n9, f8, f9, oa, ob int32
	var u, oc, ga, gb, au int32
	var a0, av, gc, gd, cU, ge, a1, gf, gg, cV, a2, gh, cW, gi, cX, cY int64
	var gj, gk, gl, A, P, cZ, gm, gn, gp, c0, c1, a3, c2, gq, gr, v int64
	var od, oe, of, og, gs, gt, gu, a4, gv, c3, gw, gx, B, gy, gz, a5 int64
	var c4, c5, gA, c6, Q, c7, C, gB, gC, R, j, a6, aw, gD, gE, c8 int64
	var gF, a7, gG, gH, c9, a8, gI, da, gJ, db, dc, gK, gL, gM, D, S int64
	var dd, gN, gO, gP, de, df, a9, dg, gQ, gR, w, oh, oi, oj, ok, gS int64
	var gT, gU, ba, gV, dh, gW, gX, E, gY, gZ, bb, di, dj, g0, dk, T int64
	var dl, F, g1, g2, U, k, bc, ax, g3, g4, dm, g5, bd, g6, g7, dn int64
	var be, g8, do, g9, dp, dq, ha, hb, hc, G, V, dr, hd, he, hf, ds int64
	var dt, bf, du, hg, hh, x, ol, om, on, oo, hi, hj, hk, bg, hl, dv int64
	var hm, hn, H, ho, hp, bh, dw, dx, hq, dy, W, dz, I, hr, hs, X int64
	var l, op, ht, hu, hv, hw, hx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hC, hE, ko, kq, kD, kF, ld, lf, lC, lE, lN, lP, mu, mw, mN, mP
	_, _, _, _, _, _, _, _ = m7, m9, nm, no, nQ, nS, n2, n4
	hy = m.G0
	b = hy - 400
	m.G0 = b
	if uint32(l2-104) <= 4294967197 {
		goto aM
	}
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dB
	hC = Fn20151(m, l0, dB, b+336)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = Fn20151(m, l0, 2, 0)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ay = Fn28022(m, hG)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = Fn28022(m, hH)
	a = m.M
	dC = 7
	hI = Fn19928(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI != 0 {
		au = dC
		goto t
	}
	bi = ay + J<<1 + 512
	g = Fn19930(m, base.I64_extend_i32_u(bi))
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if g == 0 {
		au = dC
		goto t
	}
	if bi != 0 {
		goto aN
	}
aO:
	bj = g + 504
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bj
	bk = 1
	bl = bj + ay + bk
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J + bl + bk
	*(*int32)(unsafe.Add(a, uint32(g))) = 25520032
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bk
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(base.B2i32(l1 != 0))
	if ay != 0 {
		goto aP
	}
aQ:
	dD = 0
	dE = base.B2i32(J == dD)
	if dE == dD {
		goto aR
	}
aS:
	dF = 0
	if dE == dF {
		goto aT
	}
aU:
	hP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dG = hP + J
	hQ = int32(*(*uint16)(unsafe.Add(a, _consts[107])))
	*(*uint16)(unsafe.Add(a, uint32(dG)+4)) = uint16(hQ)
	hR = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(dG))) = hR
	p = Fn19947(m, l0)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = b + 352
	a0 = 0
	av = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[109]))))
	switch hT {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2, 27:
		B = av
		goto i
	case 3:
		goto L
	case 4, 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8:
		goto a0
	case 9:
		goto a1
	case 10:
		goto a2
	case 11:
		goto a3
	case 12:
		goto a4
	case 13:
		goto a5
	case 14:
		goto a6
	case 15:
		goto a7
	case 16:
		goto a8
	case 17:
		goto a9
	case 18:
		goto ba
	case 19:
		goto bb
	case 20:
		goto bc
	case 21:
		goto bd
	case 22:
		goto be
	case 23:
		goto bf
	case 24:
		goto bg
	case 25:
		goto bh
	case 26:
		goto bi
	default:
	case 29:
		goto bj
	case 30:
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
e:
	R = 1
m:
	j = R
b:
	*(*uint32)(unsafe.Add(a, uint32(b)+320)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	Fn19939(m, p, 9024508, b+320)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	ed = l2 - 4
	bL = l3 + 16
bl:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iE == 43 {
		goto bm
	}
	if ee&65535 != 0 {
		fj = 1
		goto bn
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	jr = jq + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(jr)
	f = b + 352
	bc = 0
	ax = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[109]))))
	switch js {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2, 27:
		H = ax
		goto j
	case 3:
		goto M
	case 4, 5:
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
	case 11:
		goto bw
	case 12:
		goto bx
	case 13:
		goto by
	case 14:
		goto bz
	case 15:
		goto bA
	case 16:
		goto bB
	case 17:
		goto bC
	case 18:
		goto bD
	case 19:
		goto bE
	case 20:
		goto bF
	case 21:
		goto bG
	case 22:
		goto bH
	case 23:
		goto bI
	case 24:
		goto bJ
	case 25:
		goto bK
	case 26:
		goto bL
	default:
	case 29:
		goto bM
	case 30:
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
f:
	X = 1
n:
	l = X
c:
	*(*uint32)(unsafe.Add(a, uint32(b)+304)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	kb = *(*int32)(unsafe.Add(a, uint32(base.B2i32(l1 != dF)<<2)+uint32(_consts[110])))
	Fn19939(m, p, kb, b+304)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
bO:
	fi = ed - 1
	if fi != 0 {
		ed = fi
		bL = bL + 4
		goto bl
	}
	fj = 0
bn:
	Fn19939(m, p, 9157655, 0)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	cA = 7
	if p == 0 {
		u = cA
		goto k
	}
	if p == 25512496 {
		u = cA
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fk == 0 {
		goto z
	}
	ke = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(fk+ke))) = uint8(fl)
	kf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if kf == fl {
		goto z
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+21)))
	if kg&4 != 0 {
		goto z
	}
	kh = Fn19946(m, p)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	an = kh
bP:
	kk = *(*int32)(unsafe.Add(a, _consts[94]))
	if kk != 0 {
		goto bQ
	}
bR:
	ks = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[ks].(func(*base.Module, int32))(m, p)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if an == 0 {
		u = cA
		goto k
	}
	if fj != 0 {
		goto bS
	}
	fm = Fn20147(m, l0, an)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if fm == 0 {
		goto bT
	}
	kv = Fn19995(m, l0)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fn = fm
	fo = kv
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fo
	kx = Fn19948(m, 8580673, b+272)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = kx
	cB = fn
bV:
	kz = *(*int32)(unsafe.Add(a, _consts[94]))
	if kz != 0 {
		goto bW
	}
bX:
	kH = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[kH].(func(*base.Module, int32))(m, an)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if cB != 0 {
		u = cB
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	fp = int32(uint32(aO) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(fp)
	if fp == 0 {
		cC = 2
		goto N
	}
	if 10 < uint32(aO) {
		cC = 3
		goto N
	}
	fq = 1
	if aO&fq == 0 {
		goto bY
	}
	cC = fq
N:
	kJ = *(*int32)(unsafe.Add(a, uint32(cC<<2)+uint32(_consts[111])))
	f8 = kJ
	f9 = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f8
	oa = Fn19948(m, 8580673, b+16)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = oa
	u = f9
k:
	Fn21288(m, g)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	ga = 1
	if uint32(u) <= uint32(ga) {
		goto b0
	}
	gb = u
b1:
	au = gb
t:
	m.G0 = b + 400
	return au
aM:
	if 5 < l2 {
		goto b2
	}
	dA = 8
b3:
	hz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = Fn19948(m, 8580673, b)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hA
	au = 1
	goto t
b2:
	dA = 12
	goto b3
a:
	return 0
aN:
	base.MemoryFill(m, g, int32(0), bi)
	goto aO
aP:
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bj, hL, ay)
	goto aQ
aR:
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, bl, hM, J)
	goto aS
aT:
	hN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, hN, hO, J)
	goto aU
o:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(ac&255)+uint32(_consts[112]))))
	if iA&70 == 0 {
		R = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	bK = base.I32_wrap_i64(C) + h + 1
	gB = C
b4:
	gC = gB + 1
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+uint32(_consts[112]))))
	if iC&70 != 0 {
		bK = bK + 1
		gB = gC
		goto b4
	}
	R = gC
	goto m
A:
	aC = 0
	a5 = a0
	aD = dP
	Z = dO
b5:
	if uint32((aD-58)&255) <= 245 {
		goto b6
	}
	d5 = Z
b7:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aC+(h+1)))))
	aC = aC + 1
	a5 = a5 + 1
	aD = iy
	Z = d5
	goto b5
i:
	bB = h + base.I32_wrap_i64(B)
	gy = B - 1
b8:
	gz = gy + 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+uint32(_consts[112]))))
	if ix&70 != 0 {
		bB = bB + 1
		gy = gz
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = gz
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto e
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = 0
	goto b
bk:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if iu != 187 {
		B = av
		goto i
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if iv != 191 {
		B = av
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	j = 3
	goto b
aV:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if is != 39 {
		B = av
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	d1 = h + 1
	gu = 1
b9:
	a4 = gu + 1
	by = d1 + 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[112]))))
	if it&8 != 0 {
		d1 = by
		gu = a4
		goto b9
	}
	if d2 == 39 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	bz = by
	c3 = a4
cc:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bA == 0 {
		goto P
	}
	if bA == 39 {
		goto P
	}
	bz = bz + 1
	c3 = c3 + 1
	goto cc
aW:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[109]))))
	if 2 < uint32(ii) {
		B = av
		goto i
	}
	bu = h + 2
	gr = 1
cd:
	v = gr + 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[109]))))
	if uint32(ij) < 3 {
		bu = bu + 1
		gr = v
		goto cd
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[112]))))
	if ik&70 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	il = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(v)-1))))
	od = int64(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[113]))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	oe = int64(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[113]))))
	of = base.I64_rem_s(v^(od*3^oe<<2), int64(127))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(of))+uint32(_consts[114]))))
	if dX != 0 {
		goto cf
	}
Q:
	j = v
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dR == 0 {
		goto cg
	}
	dS = dR
	A = 1
	P = a0
ch:
	bs = dS & 255
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[112]))))
	if id&70 != 0 {
		goto ci
	}
	if bs != 40 {
		goto R
	}
	if P <= 0 {
		goto R
	}
	bt = h + base.I32_wrap_i64(A) + 1
	cZ = A + 1
cj:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if aA == 0 {
		goto ck
	}
	gm = cZ + 1
	if aA != 41 {
		goto cl
	}
cm:
	if aA == 41 {
		R = gm
		goto m
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = cZ
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	br = h + 1
	gk = a0
cn:
	gl = gk + 1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if 246 <= uint32((ic-58)&255) {
		br = br + 1
		gk = gl
		goto cn
	}
	R = gl
	goto m
co:
	bq = h + 1
	cY = 1
cp:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dQ == 0 {
		goto cq
	}
	gj = cY + 1
	if dQ != 93 {
		bq = bq + 1
		cY = gj
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = gj
	goto b
L:
	dO = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dP != 48 {
		goto A
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h8|32 != 120 {
		goto A
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[112]))))
	if ia&8 == 0 {
		goto A
	}
	bo = h + 3
	cX = 3
cr:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[112]))))
	if ib&8 == 0 {
		goto cs
	}
ct:
	bo = bo + 1
	cX = cX + 1
	goto cr
bi:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 245 < uint32((h7-58)&255) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto e
cu:
	if Y == 39 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = a2
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = gi
	goto b
cw:
	cV = 1
	dM = dH
cx:
	if Y == dM&255 {
		goto cy
	}
	gh = cV
cz:
	cW = gh + 1
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(cW)))))
	if dN != 0 {
		cV = cW
		dM = dN
		goto cx
	}
	gi = cW
	goto S
bh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto e
a2:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h5 != 124 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	j = 2
	goto b
a7:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h4 != 61 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	j = 2
	goto b
a5:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch h3 - 61 {
	case 0:
		goto cC
	case 1:
		goto cD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto e
a4:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch h2 - 60 {
	case 0:
		goto cE
	case 1:
		goto cF
	case 2:
		goto cG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto e
a6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h1 == 61 {
		goto cH
	}
	gg = 1
cI:
	j = gg
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto e
a8:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if hZ != 42 {
		goto O
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if dJ == 0 {
		goto O
	}
	az = h + 3
	a1 = 3
	dK = dJ
cJ:
	if dK&255 == 42 {
		goto cK
	}
cL:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dL == 0 {
		gf = a1
		goto T
	}
	az = az + 1
	a1 = a1 + 1
	dK = dL
	goto cJ
bd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto e
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto e
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
ba:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto e
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto e
a3:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch hW - 45 {
	case 0:
		goto cM
	default:
	case 17:
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto e
aZ:
	bm = h + 1
	gc = a0
cO:
	gd = gc + 1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dI = 1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[112]))))
	if hV&dI != 0 {
		bm = bm + dI
		gc = gd
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	j = gd
	goto b
a0:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dH != 0 {
		goto cw
	}
	gi = 1
	goto S
a1:
	if Y != 93 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = 1
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if hY == 62 {
		goto cP
	}
	ge = 2
cQ:
	j = ge
	goto b
cM:
	bn = h + 2
	cU = 2
cR:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	switch hX {
	case 0, 10:
		goto cS
	default:
	}
	bn = bn + 1
	cU = cU + 1
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	j = cU
	goto b
cP:
	ge = 3
	goto cQ
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	j = gf
	goto b
cT:
	gf = a1 + 1
	goto T
cK:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if h0 == 47 {
		goto cT
	}
	goto cL
cH:
	gg = 2
	goto cI
cE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	j = 2
	goto b
cG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	j = 2
	goto b
cF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	j = 2
	goto b
cD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	j = 2
	goto b
cC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	j = 2
	goto b
cB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto e
cy:
	a2 = cV + 1
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(a2)))))
	if h6 != Y {
		goto cu
	}
	gh = a2
	goto cz
cv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	j = a2
	goto b
cs:
	if bp != 95 {
		C = cX
		ac = bp
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto ct
cq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = cY
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = gq
	goto b
cg:
	gq = 1
	goto U
cU:
	if c2 != 0 {
		R = a3
		goto m
	}
	gq = a3
	goto U
B:
	goto cU
V:
	c1 = gp + 1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(c1)))))
	if dU != 0 {
		dS = dU
		A = c1
		P = c0
		goto ch
	}
	a3 = c1
	c2 = c0
	goto B
ci:
	gp = A
	c0 = P + 1
	goto V
R:
	if bs != 58 {
		a3 = A
		c2 = P
		goto B
	}
	gn = A + 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(gn)))))
	if ig != 58 {
		a3 = A
		c2 = P
		goto B
	}
	gp = gn
	c0 = P
	goto V
cl:
	dT = 1
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[112]))))
	if ie&dT == 0 {
		bt = bt + dT
		cZ = gm
		goto cj
	}
	goto cm
ce:
	B = v + 1
	goto i
W:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[115]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = ir
	goto Q
cf:
	dY = dX
cV:
	aB = dY & 255
	og = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[116]))))
	if v != og {
		goto u
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[117]))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[118]))))
	if dW&223 != im {
		goto u
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[119]))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if in != io&223 {
		goto u
	}
	if v < 3 {
		goto W
	}
	gs = v - 2
	bw = h + 2
	bx = bv + 23764818
cW:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if ip != iq&223 {
		goto u
	}
	dZ = 1
	gt = gs - 1
	if gt != 0 {
		gs = gt
		bw = bw + dZ
		bx = bx + dZ
		goto cW
	}
	goto W
u:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[120]))))
	if d0 != 0 {
		dY = d0
		goto cV
	}
	goto Q
X:
	j = gx + gw
	goto b
ca:
	gv = 1
	if a4&gv == 0 {
		gw = a4
		gx = gv
		goto X
	}
	goto cb
cX:
	gw = c3
	gx = base.I64_extend_i32_u(base.B2i32(bA != 0))
	goto X
P:
	goto cX
Y:
	if (ab|32)&255 != 101 {
		C = Q
		ac = ab
		goto o
	}
	eb = h + d9
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+1))))
	if uint32((ec-58)&255) <= 245 {
		goto cY
	}
cZ:
	if ea == 156 {
		goto c0
	}
c1:
	bI = base.I32_wrap_i64(Q) + h + 2
	c7 = Q + 2
c2:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if uint32((bJ-58)&255) <= 245 {
		goto c3
	}
c4:
	bI = bI + 1
	c7 = c7 + 1
	goto c2
Z:
	aa = d6
	c5 = a5
	bE = 154
	bF = Z
	bC = aa
	c4 = c5
	bD = bE
	d7 = bF
aa:
	if bC == 0 {
		goto c5
	}
	bG = base.I32_wrap_i64(c4)
	gA = c4
c6:
	d8 = bG + 1
	c6 = gA + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+(h+1)))))
	if 245 < uint32((bH-58)&255) {
		bG = d8
		gA = c6
		goto c6
	}
	if bH&255 != 95 {
		d9 = d8
		Q = c6
		ab = bH
		ea = d7
		goto Y
	}
	aa = 0
	c5 = c6
	bE = 183
	bC = aa
	c4 = c5
	bD = bE
	goto aa
c7:
	d6 = 1
	goto Z
b6:
	d3 = aD & 255
	if d3 == 95 {
		d4 = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = d4
		d5 = d4
		goto b7
	}
	if d3 != 46 {
		d9 = aC
		Q = a5
		ab = aD
		ea = Z
		goto Y
	}
	if Z != 156 {
		goto c7
	}
	d6 = 0
	goto Z
c5:
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	aa = 1
	bF = bD
	bC = aa
	d7 = bF
	goto aa
cY:
	switch ec - 43 {
	case 0, 2:
	default:
		C = Q
		ac = ab
		goto o
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(eb+2))))
	if uint32((iz-58)&255) < 246 {
		C = Q
		ac = ab
		goto o
	}
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto c1
c3:
	if bJ&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto c4
	}
	C = c7
	ac = bJ
	goto o
bm:
	ef = 1
	iF = ee + ef
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(iF)
	i = c + ef
	e = b + 352
	a6 = 0
	aw = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[109]))))
	switch iG {
	case 0:
		goto c8
	case 1:
		goto c9
	case 2, 27:
		E = aw
		goto l
	case 3:
		goto ab
	case 4, 5:
		goto da
	case 6:
		goto db
	case 7:
		goto dc
	case 8:
		goto dd
	case 9:
		goto de
	case 10:
		goto df
	case 11:
		goto dg
	case 12:
		goto dh
	case 13:
		goto di
	case 14:
		goto dj
	case 15:
		goto dk
	case 16:
		goto dl
	case 17:
		goto dm
	case 18:
		goto dn
	case 19:
		goto do
	case 20:
		goto dp
	case 21:
		goto dq
	case 22:
		goto dr
	case 23:
		goto ds
	case 24:
		goto dt
	case 25:
		goto du
	case 26:
		goto dv
	default:
	case 29:
		goto dw
	case 30:
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
g:
	U = 1
p:
	k = U
d:
	*(*uint32)(unsafe.Add(a, uint32(b)+288)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	Fn19939(m, p, 8557937, b+288)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto bO
q:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ah&255)+uint32(_consts[112]))))
	if jm&70 == 0 {
		U = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	ca = base.I32_wrap_i64(F) + i + 1
	g1 = F
dy:
	g2 = g1 + 1
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+uint32(_consts[112]))))
	if jo&70 != 0 {
		ca = ca + 1
		g1 = g2
		goto dy
	}
	U = g2
	goto p
C:
	aH = 0
	bb = a6
	aI = eo
	ae = en
dz:
	if uint32((aI-58)&255) <= 245 {
		goto dA
	}
	eE = ae
dB:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(aH+(c+2)))))
	aH = aH + 1
	bb = bb + 1
	aI = jk
	ae = eE
	goto dz
l:
	b1 = i + base.I32_wrap_i64(E)
	gY = E - 1
dC:
	gZ = gY + 1
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+uint32(_consts[112]))))
	if jj&70 != 0 {
		b1 = b1 + 1
		gY = gZ
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = gZ
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto g
dw:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = 0
	goto d
dx:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if jg != 187 {
		E = aw
		goto l
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if jh != 191 {
		E = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	k = 3
	goto d
c8:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if je != 39 {
		E = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	eA = c + 2
	gU = 1
dD:
	ba = gU + 1
	bY = eA + 1
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[112]))))
	if jf&8 != 0 {
		eA = bY
		gU = ba
		goto dD
	}
	if eB == 39 {
		goto dE
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	bZ = bY
	dh = ba
dG:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if b0 == 0 {
		goto ad
	}
	if b0 == 39 {
		goto ad
	}
	bZ = bZ + 1
	dh = dh + 1
	goto dG
c9:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[109]))))
	if 2 < uint32(i4) {
		E = aw
		goto l
	}
	bU = c + 3
	gR = 1
dH:
	w = gR + 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[109]))))
	if uint32(i5) < 3 {
		bU = bU + 1
		gR = w
		goto dH
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[112]))))
	if i6&70 != 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(w)-1))))
	oh = int64(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[113]))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	oi = int64(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[113]))))
	oj = base.I64_rem_s(w^(oh*3^oi<<2), int64(127))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(oj))+uint32(_consts[114]))))
	if ew != 0 {
		goto dJ
	}
ae:
	k = w
	goto d
da:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eq == 0 {
		goto dK
	}
	er = eq
	D = 1
	S = a6
dL:
	bS = er & 255
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[112]))))
	if i0&70 != 0 {
		goto dM
	}
	if bS != 40 {
		goto af
	}
	if S <= 0 {
		goto af
	}
	bT = i + base.I32_wrap_i64(D) + 1
	dd = D + 1
dN:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if aF == 0 {
		goto dO
	}
	gN = dd + 1
	if aF != 41 {
		goto dP
	}
dQ:
	if aF == 41 {
		U = gN
		goto p
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = dd
	goto d
db:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	bR = c + 2
	gL = a6
dR:
	gM = gL + 1
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if 246 <= uint32((iZ-58)&255) {
		bR = bR + 1
		gL = gM
		goto dR
	}
	U = gM
	goto p
dS:
	bQ = c + 2
	dc = 1
dT:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if ep == 0 {
		goto dU
	}
	gK = dc + 1
	if ep != 93 {
		bQ = bQ + 1
		dc = gK
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = gK
	goto d
ab:
	en = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eo != 48 {
		goto C
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iV|32 != 120 {
		goto C
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[112]))))
	if iX&8 == 0 {
		goto C
	}
	bO = c + 4
	db = 3
dV:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[112]))))
	if iY&8 == 0 {
		goto dW
	}
dX:
	bO = bO + 1
	db = db + 1
	goto dV
dv:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((iU-58)&255) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto g
dY:
	if ad == 39 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = a8
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = gJ
	goto d
d0:
	c9 = 1
	el = eg
d1:
	if ad == el&255 {
		goto d2
	}
	gI = c9
d3:
	da = gI + 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(da)))))
	if em != 0 {
		c9 = da
		el = em
		goto d1
	}
	gJ = da
	goto ag
du:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto g
dt:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto g
ds:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto g
df:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iS != 124 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	k = 2
	goto d
dk:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iR != 61 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	k = 2
	goto d
di:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch iQ - 61 {
	case 0:
		goto d6
	case 1:
		goto d7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto g
dh:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch iP - 60 {
	case 0:
		goto d8
	case 1:
		goto d9
	case 2:
		goto ea
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto g
dj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iO == 61 {
		goto eb
	}
	gH = 1
ec:
	k = gH
	goto d
dr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto g
dl:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iM != 42 {
		goto ac
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if ei == 0 {
		goto ac
	}
	aE = c + 4
	a7 = 3
	ej = ei
ed:
	if ej&255 == 42 {
		goto ee
	}
ef:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if ek == 0 {
		gG = a7
		goto ah
	}
	aE = aE + 1
	a7 = a7 + 1
	ej = ek
	goto ed
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto g
dp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto g
do:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto g
dn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto g
dm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto g
dg:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch iJ - 45 {
	case 0:
		goto eg
	default:
	case 17:
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto g
dc:
	bM = c + 2
	gD = a6
ei:
	gE = gD + 1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	eh = 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[112]))))
	if iI&eh != 0 {
		bM = bM + eh
		gD = gE
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	k = gE
	goto d
dd:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eg != 0 {
		goto d0
	}
	gJ = 1
	goto ag
de:
	if ad != 93 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = 1
	goto d
eh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if iL == 62 {
		goto ej
	}
	gF = 2
ek:
	k = gF
	goto d
eg:
	bN = c + 3
	c8 = 2
el:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	switch iK {
	case 0, 10:
		goto em
	default:
	}
	bN = bN + 1
	c8 = c8 + 1
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	k = c8
	goto d
ej:
	gF = 3
	goto ek
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	k = gG
	goto d
en:
	gG = a7 + 1
	goto ah
ee:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if iN == 47 {
		goto en
	}
	goto ef
eb:
	gH = 2
	goto ec
d8:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	k = 2
	goto d
ea:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	k = 2
	goto d
d9:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	k = 2
	goto d
d7:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	k = 2
	goto d
d6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	k = 2
	goto d
d5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto g
d4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto g
d2:
	a8 = c9 + 1
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(a8)))))
	if iT != ad {
		goto dY
	}
	gI = a8
	goto d3
dZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	k = a8
	goto d
dW:
	if bP != 95 {
		F = db
		ah = bP
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto dX
dU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = dc
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = gQ
	goto d
dK:
	gQ = 1
	goto ai
eo:
	if dg != 0 {
		U = a9
		goto p
	}
	gQ = a9
	goto ai
D:
	goto eo
aj:
	df = gP + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(df)))))
	if et != 0 {
		er = et
		D = df
		S = de
		goto dL
	}
	a9 = df
	dg = de
	goto D
dM:
	gP = D
	de = S + 1
	goto aj
af:
	if bS != 58 {
		a9 = D
		dg = S
		goto D
	}
	gO = D + 1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(gO)))))
	if i2 != 58 {
		a9 = D
		dg = S
		goto D
	}
	gP = gO
	de = S
	goto aj
dP:
	es = 1
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[112]))))
	if i1&es == 0 {
		bT = bT + es
		dd = gN
		goto dN
	}
	goto dQ
dI:
	E = w + 1
	goto l
ak:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[115]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = jd
	goto ae
dJ:
	ex = ew
ep:
	aG = ex & 255
	ok = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[116]))))
	if w != ok {
		goto v
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[117]))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[118]))))
	if ev&223 != i8 {
		goto v
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[119]))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if i9 != ja&223 {
		goto v
	}
	if w < 3 {
		goto ak
	}
	gS = w - 2
	bW = c + 3
	bX = bV + 23764818
eq:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if jb != jc&223 {
		goto v
	}
	ey = 1
	gT = gS - 1
	if gT != 0 {
		gS = gT
		bW = bW + ey
		bX = bX + ey
		goto eq
	}
	goto ak
v:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[120]))))
	if ez != 0 {
		ex = ez
		goto ep
	}
	goto ae
al:
	k = gX + gW
	goto d
dE:
	gV = 1
	if ba&gV == 0 {
		gW = ba
		gX = gV
		goto al
	}
	goto dF
er:
	gW = dh
	gX = base.I64_extend_i32_u(base.B2i32(b0 != 0))
	goto al
ad:
	goto er
am:
	if (ag|32)&255 != 101 {
		F = T
		ah = ag
		goto q
	}
	eK = i + eI
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+1))))
	if uint32((eL-58)&255) <= 245 {
		goto es
	}
et:
	if eJ == 156 {
		goto eu
	}
ev:
	b8 = base.I32_wrap_i64(T) + i + 2
	dl = T + 2
ew:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((b9-58)&255) <= 245 {
		goto ex
	}
ey:
	b8 = b8 + 1
	dl = dl + 1
	goto ew
an:
	af = eF
	dj = bb
	b4 = 154
	b5 = ae
	b2 = af
	di = dj
	b3 = b4
	eG = b5
ao:
	if b2 == 0 {
		goto ez
	}
	b6 = base.I32_wrap_i64(di)
	g0 = di
eA:
	eH = b6 + 1
	dk = g0 + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+(c+2)))))
	if 245 < uint32((b7-58)&255) {
		b6 = eH
		g0 = dk
		goto eA
	}
	if b7&255 != 95 {
		eI = eH
		T = dk
		ag = b7
		eJ = eG
		goto am
	}
	af = 0
	dj = dk
	b4 = 183
	b2 = af
	di = dj
	b3 = b4
	goto ao
eB:
	eF = 1
	goto an
dA:
	eC = aI & 255
	if eC == 95 {
		eD = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = eD
		eE = eD
		goto dB
	}
	if eC != 46 {
		eI = aH
		T = bb
		ag = aI
		eJ = ae
		goto am
	}
	if ae != 156 {
		goto eB
	}
	eF = 0
	goto an
ez:
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	af = 1
	b5 = b3
	b2 = af
	eG = b5
	goto ao
es:
	switch eL - 43 {
	case 0, 2:
	default:
		F = T
		ah = ag
		goto q
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eK+2))))
	if uint32((jl-58)&255) < 246 {
		F = T
		ah = ag
		goto q
	}
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto ev
ex:
	if b9&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto ey
	}
	F = dl
	ah = b9
	goto q
r:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(am&255)+uint32(_consts[112]))))
	if j8&70 == 0 {
		X = I
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	cz = base.I32_wrap_i64(I) + c + 1
	hr = I
eC:
	hs = hr + 1
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(j9)+uint32(_consts[112]))))
	if ka&70 != 0 {
		cz = cz + 1
		hr = hs
		goto eC
	}
	X = hs
	goto n
E:
	aM = 0
	bh = bc
	aN = eU
	aj = eT
eD:
	if uint32((aN-58)&255) <= 245 {
		goto eE
	}
	fa = aj
eF:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+(c+1)))))
	aM = aM + 1
	bh = bh + 1
	aN = j6
	aj = fa
	goto eD
j:
	cq = c + base.I32_wrap_i64(H)
	ho = H - 1
eG:
	hp = ho + 1
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+uint32(_consts[112]))))
	if j5&70 != 0 {
		cq = cq + 1
		ho = hp
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = hp
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto f
bM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = 0
	goto c
bN:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j2 != 187 {
		H = ax
		goto j
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if j3 != 191 {
		H = ax
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	l = 3
	goto c
bo:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j0 != 39 {
		H = ax
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	e6 = c + 1
	hk = 1
eH:
	bg = hk + 1
	cn = e6 + 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[112]))))
	if j1&8 != 0 {
		e6 = cn
		hk = bg
		goto eH
	}
	if e7 == 39 {
		goto eI
	}
eJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	co = cn
	dv = bg
eK:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if cp == 0 {
		goto aq
	}
	if cp == 39 {
		goto aq
	}
	co = co + 1
	dv = dv + 1
	goto eK
bp:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[109]))))
	if 2 < uint32(jQ) {
		H = ax
		goto j
	}
	cj = c + 2
	hh = 1
eL:
	x = hh + 1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[109]))))
	if uint32(jR) < 3 {
		cj = cj + 1
		hh = x
		goto eL
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[112]))))
	if jS&70 != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(x)-1))))
	ol = int64(*(*uint8)(unsafe.Add(a, uint32(jT)+uint32(_consts[113]))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	om = int64(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[113]))))
	on = base.I64_rem_s(x^(ol*3^om<<2), int64(127))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(on))+uint32(_consts[114]))))
	if e2 != 0 {
		goto eN
	}
ar:
	l = x
	goto c
bq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eW == 0 {
		goto eO
	}
	eX = eW
	G = 1
	V = bc
eP:
	ch = eX & 255
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[112]))))
	if jM&70 != 0 {
		goto eQ
	}
	if ch != 40 {
		goto as
	}
	if V <= 0 {
		goto as
	}
	ci = c + base.I32_wrap_i64(G) + 1
	dr = G + 1
eR:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if aK == 0 {
		goto eS
	}
	hd = dr + 1
	if aK != 41 {
		goto eT
	}
eU:
	if aK == 41 {
		X = hd
		goto n
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = dr
	goto c
br:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	cg = c + 1
	hb = bc
eV:
	hc = hb + 1
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if 246 <= uint32((jL-58)&255) {
		cg = cg + 1
		hb = hc
		goto eV
	}
	X = hc
	goto n
eW:
	cf = c + 1
	dq = 1
eX:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if eV == 0 {
		goto eY
	}
	ha = dq + 1
	if eV != 93 {
		cf = cf + 1
		dq = ha
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = ha
	goto c
M:
	eT = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = eT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eU != 48 {
		goto E
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jH|32 != 120 {
		goto E
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[112]))))
	if jJ&8 == 0 {
		goto E
	}
	cd = c + 3
	dp = 3
eZ:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[112]))))
	if jK&8 == 0 {
		goto e0
	}
e1:
	cd = cd + 1
	dp = dp + 1
	goto eZ
bL:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 245 < uint32((jG-58)&255) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto f
e2:
	if ai == 39 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = be
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = g9
	goto c
e4:
	dn = 1
	eR = eM
e5:
	if ai == eR&255 {
		goto e6
	}
	g8 = dn
e7:
	do = g8 + 1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(do)))))
	if eS != 0 {
		dn = do
		eR = eS
		goto e5
	}
	g9 = do
	goto at
bK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto f
bI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto f
bv:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jE != 124 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	l = 2
	goto c
bA:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jD != 61 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	l = 2
	goto c
by:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch jC - 61 {
	case 0:
		goto fa
	case 1:
		goto fb
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto f
bx:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch jB - 60 {
	case 0:
		goto fc
	case 1:
		goto fd
	case 2:
		goto fe
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto f
bz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jA == 61 {
		goto ff
	}
	g7 = 1
fg:
	l = g7
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto f
bB:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jy != 42 {
		goto ap
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eO == 0 {
		goto ap
	}
	aJ = c + 3
	bd = 3
	eP = eO
fh:
	if eP&255 == 42 {
		goto fi
	}
fj:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eQ == 0 {
		g6 = bd
		goto au
	}
	aJ = aJ + 1
	bd = bd + 1
	eP = eQ
	goto fh
bG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto f
bF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto f
bE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto f
bD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto f
bC:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto f
bw:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch jv - 45 {
	case 0:
		goto fk
	default:
	case 17:
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto f
bs:
	cb = c + 1
	g3 = bc
fm:
	g4 = g3 + 1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	eN = 1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+uint32(_consts[112]))))
	if ju&eN != 0 {
		cb = cb + eN
		g3 = g4
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	l = g4
	goto c
bt:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eM != 0 {
		goto e4
	}
	g9 = 1
	goto at
bu:
	if ai != 93 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = 1
	goto c
fl:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if jx == 62 {
		goto fn
	}
	g5 = 2
fo:
	l = g5
	goto c
fk:
	cc = c + 2
	dm = 2
fp:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	switch jw {
	case 0, 10:
		goto fq
	default:
	}
	cc = cc + 1
	dm = dm + 1
	goto fp
fq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	l = dm
	goto c
fn:
	g5 = 3
	goto fo
au:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	l = g6
	goto c
fr:
	g6 = bd + 1
	goto au
fi:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if jz == 47 {
		goto fr
	}
	goto fj
ff:
	g7 = 2
	goto fg
fc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	l = 2
	goto c
fe:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	l = 2
	goto c
fd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	l = 2
	goto c
fb:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	l = 2
	goto c
fa:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	l = 2
	goto c
e9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto f
e8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto f
e6:
	be = dn + 1
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(be)))))
	if jF != ai {
		goto e2
	}
	g8 = be
	goto e7
e3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	l = be
	goto c
e0:
	if ce != 95 {
		I = dp
		am = ce
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto e1
eY:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = dq
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = hg
	goto c
eO:
	hg = 1
	goto av
fs:
	if du != 0 {
		X = bf
		goto n
	}
	hg = bf
	goto av
F:
	goto fs
aw:
	dt = hf + 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(dt)))))
	if eZ != 0 {
		eX = eZ
		G = dt
		V = ds
		goto eP
	}
	bf = dt
	du = ds
	goto F
eQ:
	hf = G
	ds = V + 1
	goto aw
as:
	if ch != 58 {
		bf = G
		du = V
		goto F
	}
	he = G + 1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(he)))))
	if jO != 58 {
		bf = G
		du = V
		goto F
	}
	hf = he
	ds = V
	goto aw
eT:
	eY = 1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[112]))))
	if jN&eY == 0 {
		ci = ci + eY
		dr = hd
		goto eR
	}
	goto eU
eM:
	H = x + 1
	goto j
ax:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[115]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = jZ
	goto ar
eN:
	e3 = e2
ft:
	aL = e3 & 255
	oo = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[116]))))
	if x != oo {
		goto w
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[117]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[118]))))
	if e1&223 != jU {
		goto w
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[119]))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jV != jW&223 {
		goto w
	}
	if x < 3 {
		goto ax
	}
	hi = x - 2
	cl = c + 2
	cm = ck + 23764818
fu:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if jX != jY&223 {
		goto w
	}
	e4 = 1
	hj = hi - 1
	if hj != 0 {
		hi = hj
		cl = cl + e4
		cm = cm + e4
		goto fu
	}
	goto ax
w:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[120]))))
	if e5 != 0 {
		e3 = e5
		goto ft
	}
	goto ar
ay:
	l = hn + hm
	goto c
eI:
	hl = 1
	if bg&hl == 0 {
		hm = bg
		hn = hl
		goto ay
	}
	goto eJ
fv:
	hm = dv
	hn = base.I64_extend_i32_u(base.B2i32(cp != 0))
	goto ay
aq:
	goto fv
az:
	if (al|32)&255 != 101 {
		I = W
		am = al
		goto r
	}
	fg = c + fe
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg+1))))
	if uint32((fh-58)&255) <= 245 {
		goto fw
	}
fx:
	if ff == 156 {
		goto fy
	}
fz:
	cx = base.I32_wrap_i64(W) + c + 2
	dz = W + 2
fA:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if uint32((cy-58)&255) <= 245 {
		goto fB
	}
fC:
	cx = cx + 1
	dz = dz + 1
	goto fA
aA:
	ak = fb
	dx = bh
	ct = 154
	cu = aj
	cr = ak
	dw = dx
	cs = ct
	fc = cu
aB:
	if cr == 0 {
		goto fD
	}
	cv = base.I32_wrap_i64(dw)
	hq = dw
fE:
	fd = cv + 1
	dy = hq + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+(c+1)))))
	if 245 < uint32((cw-58)&255) {
		cv = fd
		hq = dy
		goto fE
	}
	if cw&255 != 95 {
		fe = fd
		W = dy
		al = cw
		ff = fc
		goto az
	}
	ak = 0
	dx = dy
	ct = 183
	cr = ak
	dw = dx
	cs = ct
	goto aB
fF:
	fb = 1
	goto aA
eE:
	e8 = aN & 255
	if e8 == 95 {
		e9 = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = e9
		fa = e9
		goto eF
	}
	if e8 != 46 {
		fe = aM
		W = bh
		al = aN
		ff = aj
		goto az
	}
	if aj != 156 {
		goto fF
	}
	fb = 0
	goto aA
fD:
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	ak = 1
	cu = cs
	cr = ak
	fc = cu
	goto aB
fw:
	switch fh - 43 {
	case 0, 2:
	default:
		I = W
		am = al
		goto r
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(fg+2))))
	if uint32((j7-58)&255) < 246 {
		I = W
		am = al
		goto r
	}
	goto fx
fy:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto fz
fB:
	if cy&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto fC
	}
	I = dz
	am = cy
	goto r
fG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	au = 0
	goto t
z:
	kj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = kj
	goto bP
bQ:
	kl = *(*int32)(unsafe.Add(a, _consts[93]))
	km = m.T0[kl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = 25704416
	kp = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = kp - km
	kq = 25704452
	kr = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = kr - 1
	goto bR
bS:
	fn = 1
	fo = 8446220
	goto bU
bT:
	cB = 0
	goto bV
bW:
	kA = *(*int32)(unsafe.Add(a, _consts[93]))
	kB = m.T0[kA].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	kD = 25704416
	kE = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = kE - kB
	kF = 25704452
	kG = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = kG - 1
	goto bX
bY:
	kK = aO<<2 + 8
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(kK)
	fr = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if l6 != 0 {
		goto fH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fr
	K = Fn19948(m, 9207662, b+240)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if K == 0 {
		goto aC
	}
	fx = 0
	fy = Fn19971(m, l0, K, -1, 128, fx, b+352, fx)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if fy != 0 {
		L = K
		N = fy
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	kW = Fn19972(m, cF)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW == 100 {
		goto fI
	}
fJ:
	fz = Fn19978(m, cF)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if fz != 0 {
		L = K
		N = fz
		goto s
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 447 < k1 {
		ap = K
		aq = 0
		goto G
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k2
	k3 = Fn19948(m, 9284016, b+224)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k3
	ap = K
	aq = 267
G:
	k9 = *(*int32)(unsafe.Add(a, _consts[94]))
	if k9 != 0 {
		goto fK
	}
fL:
	lh = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[lh].(func(*base.Module, int32))(m, ap)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if aq != 0 {
		u = aq
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	if l6 != 0 {
		goto fM
	}
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = g + 104
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g + 100
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g + 96
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g + 92
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g + 88
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g + 84
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g + 80
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g + 76
	lT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aP = 0
	lU = m.G0
	q = lU - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aP
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if as <= aP {
		goto H
	}
	if as != 1 {
		goto fO
	}
	fF = aP
fP:
	cN = *(*int32)(unsafe.Add(a, uint32(cJ+fF<<4)+4))
	if cN == 0 {
		goto H
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(lZ)+4)) = l7
H:
	fG = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+77)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(l8)
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+78)))
	if ma&1 == 0 {
		goto fQ
	}
	aR = as
fR:
	if 2 <= aR {
		goto fS
	}
fT:
	if l9&1 == 0 {
		goto fU
	}
fV:
	fM = Fn20122(m, l0, 9197637, lT)
	a = m.M
	if fM == 0 {
		goto aD
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+43)))
	if mi == 2 {
		goto aD
	}
	fR = 1
	fS = 0
fW:
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if fR == 0 {
		goto fX
	}
	cQ = r
	aS = fS
fY:
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	fU = 0
	if cQ != 0 {
		goto fZ
	}
	fV = fU
f0:
	Fn19997(m, l0, aS, fV, q)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if s == 0 {
		goto x
	}
	if l0 == 0 {
		goto aE
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(mC) <= uint32(s) {
		goto aF
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(mD) <= uint32(s) {
		goto f1
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(s) < uint32(mF) {
		goto aF
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(s))) = mG
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = s
x:
	if aS == 0 {
		goto f2
	}
f3:
	mU = Fn19983(m, l0, aS)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	aT = mU
f4:
	m.G0 = q + 32
	if aT != 0 {
		goto f5
	}
	op = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	aU = Fn19948(m, 9268355, b+112)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	if aU == 0 {
		goto f6
	}
	ht = 100
	fW = 0
	fX = Fn19971(m, l0, aU, -1, 128, fW, b+396, fW)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if fX == 0 {
		goto f7
	}
	cS = fX
	hx = ht
f8:
	m3 = *(*int32)(unsafe.Add(a, _consts[94]))
	if m3 != 0 {
		goto f9
	}
ga:
	nb = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[nb].(func(*base.Module, int32))(m, aU)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = hx
	if cS != 0 {
		O = cS
		goto I
	}
gb:
	fY = 0
	aV = fY
	aW = fY
gc:
	if aW == 3 {
		goto gd
	}
ge:
	ne = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[121])))
	fZ = ne
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aX = Fn19948(m, fZ, b+96)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if aX == 0 {
		goto gg
	}
	f0 = 0
	ng = *(*int32)(unsafe.Add(a, uint32(b+352+aV)))
	cT = Fn19971(m, l0, aX, -1, 133, f0, ng, f0)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, _consts[94]))
	if ni != 0 {
		goto gh
	}
gi:
	nq = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[nq].(func(*base.Module, int32))(m, aX)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if 6 < uint32(aW) {
		O = cT
		goto I
	}
	if cT == 0 {
		aV = aV + 4
		aW = aW + 1
		goto gc
	}
	O = cT
I:
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if ns == 0 {
		aZ = O
		goto aG
	}
	if O == 7 {
		aZ = O
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	f1 = Fn19948(m, 9203549, b+80)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = f1
	if f1 == 0 {
		goto gj
	}
	n = Fn19947(m, l0)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Fn19939(m, n, 9295343, b - -64)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if nw == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 8589934592
	Fn19939(m, n, 8951302, b+48)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(ny) < 2 {
		goto aH
	}
	aY = 1
gk:
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f3 = f2 + 1
	nz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(nz) <= uint32(f3) {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f3
	nB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nC = 44
	*(*uint8)(unsafe.Add(a, uint32(nB+f2))) = uint8(nC)
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 2
	Fn19939(m, n, 8951302, b+32)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	f4 = aY + 1
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(f4) < uint32(nE) {
		aY = f4
		goto gk
	}
aH:
	Fn19939(m, n, 9203578, 0)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if n == 0 {
		goto gn
	}
	if n == 25512496 {
		goto gp
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if f5 == 0 {
		goto J
	}
	nG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f5+nG))) = uint8(f6)
	nH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if nH == f6 {
		goto J
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	if nI&4 != 0 {
		goto J
	}
	nJ = Fn19946(m, n)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	at = nJ
gq:
	nM = *(*int32)(unsafe.Add(a, _consts[94]))
	if nM != 0 {
		goto gr
	}
gs:
	nU = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[nU].(func(*base.Module, int32))(m, n)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if at == 0 {
		t = 7
		goto h
	}
	f7 = 0
	nW = Fn19971(m, l0, at, -1, 133, f7, g+108, f7)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, _consts[94]))
	if nY != 0 {
		goto gt
	}
gu:
	n6 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[n6].(func(*base.Module, int32))(m, at)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	aZ = nW
aG:
	if aZ == 0 {
		goto fG
	}
	t = aZ
h:
	n8 = Fn19995(m, l0)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	f8 = n8
	f9 = t
	goto bZ
s:
	k5 = Fn19995(m, l0)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = k5
	k7 = Fn19948(m, 8580673, b+208)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k7
	if L == 0 {
		u = N
		goto k
	}
	ap = L
	aq = N
	goto G
aC:
	L = 0
	N = 7
	goto s
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fr
	ao = Fn19948(m, 8773866, b+256)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if ao == 0 {
		goto aC
	}
	fs = 0
	ft = Fn19971(m, l0, ao, -1, 128, fs, b+352, fs)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if ft != 0 {
		L = ao
		N = ft
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+352))
	kN = Fn19972(m, cD)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == 100 {
		goto gv
	}
	cE = -64
gw:
	fu = Fn19978(m, cD)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if fu != 0 {
		L = ao
		N = fu
		goto s
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	fv = kS*51 + 4
	if fv < cE {
		goto gx
	}
	fw = cE
gy:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fw
	ap = ao
	aq = 0
	goto G
gv:
	kP = Fn19976(m, cD, 0)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	cE = kP + -64
	goto gw
gx:
	fw = fv
	goto gy
fI:
	kY = Fn19976(m, cF, 0)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kY
	goto fJ
fK:
	la = *(*int32)(unsafe.Add(a, _consts[93]))
	lb = m.T0[la].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = 25704416
	le = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = le - lb
	lf = 25704452
	lg = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = lg - 1
	goto fL
fM:
	o = Fn19947(m, l0)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = z
	Fn19939(m, o, 8634294, b+192)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if ll != 0 {
		goto gz
	}
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	Fn19939(m, o, 9157230, b+160)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	Fn19939(m, o, 9157160, b+144)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	Fn19939(m, o, 9251041, b+128)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	cH = 7
	if o == 0 {
		t = cH
		goto h
	}
	if o == 25512496 {
		t = cH
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fB == 0 {
		goto K
	}
	ls = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(fB+ls))) = uint8(fC)
	lt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lt == fC {
		goto K
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+21)))
	if lu&4 != 0 {
		goto K
	}
	lv = Fn19946(m, o)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	ar = lv
gB:
	ly = *(*int32)(unsafe.Add(a, _consts[94]))
	if ly != 0 {
		goto gC
	}
gD:
	lG = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[lG].(func(*base.Module, int32))(m, o)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if ar == 0 {
		t = cH
		goto h
	}
	cI = 0
	fD = Fn19975(m, l0, ar, cI, cI, cI)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[94]))
	if lJ != 0 {
		goto gE
	}
gF:
	lR = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[lR].(func(*base.Module, int32))(m, ar)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if fD != 0 {
		t = fD
		goto h
	}
	goto fN
gz:
	cG = 0
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	Fn19939(m, o, 8951112, b+176)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	fA = cG + 1
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(fA) < uint32(ln) {
		cG = fA
		goto gG
	}
	goto gA
K:
	lx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ar = lx
	goto gB
gC:
	lz = *(*int32)(unsafe.Add(a, _consts[93]))
	lA = m.T0[lz].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = 25704416
	lD = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = lD - lA
	lE = 25704452
	lF = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = lF - 1
	goto gD
gE:
	lK = *(*int32)(unsafe.Add(a, _consts[93]))
	lL = m.T0[lK].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = 25704416
	lO = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = lO - lL
	lP = 25704452
	lQ = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = lQ - 1
	goto gF
fO:
	aQ = cJ + 20
	fE = aP
gH:
	cK = *(*int32)(unsafe.Add(a, uint32(aQ-16)))
	if cK != 0 {
		goto gI
	}
gJ:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cL != 0 {
		goto gK
	}
gL:
	cM = fE + 2
	if as&2147483646 != cM {
		aQ = aQ + 32
		fE = cM
		goto gH
	}
	if as&1 == 0 {
		goto H
	}
	fF = cM
	goto fP
gI:
	lV = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(lV)+4)) = lW
	goto gJ
gK:
	lX = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(lX)+4)) = lY
	goto gL
aI:
	fR = fQ
	fS = fP
	goto fW
aJ:
	fP = fO
	fQ = 1
	goto aI
fQ:
	fH = 0
	fI = Fn20121(m, l0, fH, q+28, fH)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if fI != 0 {
		fO = fI
		goto aJ
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = mc
	goto fR
fS:
	fJ = 4
	cO = aR<<(uint(fJ)%32) - fJ
	cP = aR + 1
gM:
	md = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	me = *(*int32)(unsafe.Add(a, uint32(md+cO)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+78)))
	if mf&1 == 0 {
		goto gN
	}
gO:
	fL = cP - 1
	if 2 < uint32(fL) {
		cO = cO - 16
		cP = fL
		goto gM
	}
	goto fT
gN:
	fK = Fn20121(m, l0, cP-2, q+28, 0)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if fK != 0 {
		fO = fK
		goto aJ
	}
	goto gO
fU:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = mh & -2
	goto fV
aD:
	fN = 0
	fP = fN
	fQ = fN
	goto aI
fX:
	if r == 0 {
		goto y
	}
	if l0 == 0 {
		goto aK
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(mj) <= uint32(r) {
		goto aL
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(mk) <= uint32(r) {
		goto gP
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(r) < uint32(mm) {
		goto aL
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(r))) = mn
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = r
y:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 9197637
	fT = Fn20114(m, l0, 8562446, q+16)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = fT
	cQ = fT
	aS = 1
	goto fY
aK:
	mq = *(*int32)(unsafe.Add(a, _consts[94]))
	if mq != 0 {
		goto gQ
	}
gR:
	my = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[my].(func(*base.Module, int32))(m, r)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto y
aL:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if mo == 0 {
		goto aK
	}
	Fn19923(m, l0, r)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto y
gP:
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(r))) = ml
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = r
	goto y
gQ:
	mr = *(*int32)(unsafe.Add(a, _consts[93]))
	ms = m.T0[mr].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = 25704416
	mv = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = mv - ms
	mw = 25704452
	mx = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = mx - 1
	goto gR
fZ:
	fV = 8580673
	goto f0
aE:
	mJ = *(*int32)(unsafe.Add(a, _consts[94]))
	if mJ != 0 {
		goto gS
	}
gT:
	mR = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[mR].(func(*base.Module, int32))(m, s)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto x
aF:
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if mH == 0 {
		goto aE
	}
	Fn19923(m, l0, s)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto x
f1:
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(s))) = mE
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = s
	goto x
gS:
	mK = *(*int32)(unsafe.Add(a, _consts[93]))
	mL = m.T0[mK].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = 25704416
	mO = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = mO - mL
	mP = 25704452
	mQ = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = mQ - 1
	goto gT
f2:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if mT == 0 {
		aT = fU
		goto f4
	}
	goto f3
f5:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1048576
	if aT == 1 {
		goto gb
	}
	O = aT
	goto I
f6:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 100
	t = 7
	goto h
f7:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+396))
	mY = Fn19972(m, cR)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY == 100 {
		goto gU
	}
	hw = ht
gV:
	m1 = Fn19978(m, cR)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	cS = m1
	hx = hw
	goto f8
gU:
	hu = Fn19973(m, cR, 0)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if hu <= 100 {
		goto gW
	}
	hv = hu
gX:
	hw = hv
	goto gV
gW:
	hv = 100
	goto gX
f9:
	m4 = *(*int32)(unsafe.Add(a, _consts[93]))
	m5 = m.T0[m4].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m7 = 25704416
	m8 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = m8 - m5
	m9 = 25704452
	na = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = na - 1
	goto ga
gd:
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if nd != 0 {
		fZ = 8634186
		goto gf
	}
	goto ge
gg:
	t = 7
	goto h
gh:
	nj = *(*int32)(unsafe.Add(a, _consts[93]))
	nk = m.T0[nj].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = 25704416
	nn = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = nn - nk
	no = 25704452
	np = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = np - 1
	goto gi
gj:
	t = 7
	goto h
gl:
	Fn19934(m, n, 9227519, 1)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto gm
gn:
	t = 7
	goto h
gp:
	t = 7
	goto h
J:
	nL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = nL
	goto gq
gr:
	nN = *(*int32)(unsafe.Add(a, _consts[93]))
	nO = m.T0[nN].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = 25704416
	nR = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = nR - nO
	nS = 25704452
	nT = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = nT - 1
	goto gs
gt:
	nZ = *(*int32)(unsafe.Add(a, _consts[93]))
	n0 = m.T0[nZ].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	n2 = 25704416
	n3 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = n3 - n0
	n4 = 25704452
	n5 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = n5 - 1
	goto gu
b0:
	gb = ga
	goto b1
}
func Fn21421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cI, b, cJ, cK, k, cL, cM, cN, cO, cP, ai, aT, N, cQ, O, cR int32
	var cS, cT, aj, cU, aU, aV, ak, P, cV, cW, cX, y, cY, cZ, aW, aX int32
	var c0, aY, c1, c2, c3, c4, c, c5, j, n, aZ, l, a0, al, f, am int32
	var an, ao, ap, c6, a1, aq, c7, ar, c8, c9, da, db, dc, dd, a2, de int32
	var df, dg, F, dh, di, a3, dj, dk, dl, dm, dn, a4, a5, p, do, dp int32
	var dq, dr, ds, dt, du, dv, a6, dw, Q, q, a7, a8, dx, dy, a9, dz int32
	var dA, dB, dC, r, ba, dD, dE, dF, dG, dH, dI, dJ, dK, dL, G, dM int32
	var bb, dN, dO, dP, dQ, bc, z, A, i, dR, bd, dS, dT, dU, dV, as int32
	var be, dW, dX, dY, dZ, bf, d0, d1, u, at, d2, bg, d3, d4, d5, bh int32
	var d6, bi, d7, d8, bj, au, bk, R, av, d9, ea, S, bl, B, h, T int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, U, el, bm, em, en, eo int32
	var ep, v, w, bn, V, W, eq, aw, bo, bp, bq, br, bs, X, er, ax int32
	var bt, bu, es, et, eu, ev, ew, d, ex, bv, ey, bw, ez, bx, eA, by int32
	var eB, eC, eD, eE, eF, bz, eG, ay, az, eH, eI, Y, bA, eJ, eK, eL int32
	var eM, eN, eO, C, Z, eP, bB, eQ, eR, eS, eT, bC, bD, eU, aA, bE int32
	var eV, eW, eX, eY, bF, bG, eZ, e0, e1, e2, bH, bI, e, bJ, bK, H int32
	var e3, e4, e5, bL, e6, bM, e7, e8, e9, fa, fb, fc, fd, aa, fe, aB int32
	var ff, fg, ab, bN, fh, bO, aC, aD, fi, bP, fj, fk, fl, fm, fn, fo int32
	var fp, fq, D, fr, bQ, fs, ft, fu, fv, bR, fw, fx, fy, fz, bS, fA int32
	var fB, fC, fD, bT, ac, bU, fE, bV, fF, fG, fH, fI, fJ, bW, ad, bX int32
	var E, I, fK, fL, fM, fN, bY, bZ, fO, s, fP, b0, b1, b2, b3, b4 int32
	var fQ, g, b5, J, b6, fR, t, ae, fS, fT, fU, af, b7, aE, fV, fW int32
	var fX, ag, b8, b9, fY, fZ, f0, ca, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, cb, cc, gb, gc, gd, ge, cd, gf, gg, gh, gi, gj, gk, gl int32
	var gm, ce, cf, cg, gn, gp, gq, ch, ci, cj, ck, gr, cl, gs, gt, cm int32
	var gu, gv, gw, gx, gy, cn, gz, gA, gB, gC, gD, gE, co, gF, gG, gH int32
	var gI, gJ, gK, gL, cp, gM, gN, gO, gP, gQ, gR, gS, gT, gU, cq, gV int32
	var gW, o int32
	var gX, gY, gZ, aF, aG, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int64
	var hb, hc, aH, aI, hd, aJ, he, hf, aK, cr, aL, cs, ct, cu, cv, cw int64
	var aM, cx, aN, cy, cz, aO, cA, cB, K, L, cC, cD, aP, x, hg, hh int64
	var hi, cE, hj, hk, aQ, aR, hl, aS, cF, cG, ah, hm, hn, ho, cH, hp int64
	_, _ = fZ, gl
	cI = m.G0
	b = cI - 416
	m.G0 = b
	if l1 == 0 {
		goto S
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if cJ&1 != 0 {
		goto T
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+88)))
	if cM&1 != 0 {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ai = 2
	aT = *(*int32)(unsafe.Add(a, uint32(cN+cO<<(uint(ai)%32)+192)))
	if aT == 0 {
		ak = ai
		goto o
	}
	N = aT
U:
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if cQ != 25521112 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cS = Fn21757(m, cR, cP)
	a = m.M
	if cS == 0 {
		goto p
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(O)+28)))
	if cT&3 == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if cU != 0 {
		ak = aj
		goto o
	}
	if aj != 0 {
		goto V
	}
	aU = 81
W:
	P = aU
X:
	if P == 81 {
		goto H
	}
	if P != 0 {
		o = P
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+88)))
	cW = cV | 1
	*(*uint8)(unsafe.Add(a, uint32(k)+88)) = uint8(cW)
H:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch cX {
	case 0:
		goto Y
	case 1:
		goto I
	case 2:
		goto Z
	default:
		o = 0
	}
b:
	m.G0 = b + 416
	return o
S:
	o = 2
	goto b
q:
	o = 0
	goto b
T:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cK)
	goto q
o:
	P = ak
	goto X
aa:
	ak = ai
	goto o
p:
	aV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aV != 0 {
		N = aV
		goto U
	}
	goto aa
V:
	aU = aj
	goto W
d:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if gw != 1 {
		o = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 2
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	gy = gx | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(gy)
	cn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(cn)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(cn)+80)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+36))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+8)))
	if gC&48 != 0 {
		goto ab
	}
ac:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gE&8 == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if co != 0 {
		goto ad
	}
ae:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	if gH <= 0 {
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gJ = Fn21383(m, gI, l1, b+255, b+256)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ != 0 {
		goto c
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gL&8 == 0 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cp != 0 {
		goto af
	}
ag:
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if gO <= 0 {
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+36))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gQ
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+348)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 256
	Fn21519(m, l1, l0, 8431452, b+96)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
c:
	Fn21420(m, k, l1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	Fn21725(m, l1, 3)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if cq != 0 {
		goto ah
	}
ai:
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = gW & -17
	hp = *(*int64)(unsafe.Add(a, uint32(l1)+2216))
	*(*int64)(unsafe.Add(a, uint32(l1)+2216)) = hp + 1
	goto q
Z:
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(gv)
	goto q
aj:
	Fn21514(m, l1, 8437958, 0)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	o = 28
	goto b
I:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c5 != 0 {
		goto d
	}
	j = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	l = c + 48
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0 != 0 {
		goto ak
	}
	bc = l1 + 1056
	Fn22200(m, bc)
	a = m.M
	z = aZ
	A = 0
	i = bc
g:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dR&8 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bd != 0 {
		goto al
	}
am:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if dU <= 0 {
		goto r
	}
	Fn21519(m, l1, l0, 8806875, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
r:
	as = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if be == as {
		u = as
		goto J
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dX = int32(*(*int8)(unsafe.Add(a, uint32(be)+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bf = Fn22051(m, l1, dW, dX, dY, dZ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if bf == 0 {
		u = as
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d1 + 1
	u = bf
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if d2&8 == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bg != 0 {
		goto an
	}
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if d5 <= 0 {
		goto s
	}
	if u != 0 {
		goto ap
	}
	bh = 8818017
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	Fn21519(m, l1, l0, 8570950, b+192)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
s:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if bi != 0 {
		goto ar
	}
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = d8 & -17
	if u != 0 {
		goto at
	}
	if A != 0 {
		goto au
	}
	if z&1 == 0 {
		goto f
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fz&8 == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bS != 0 {
		goto av
	}
aw:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if fC <= 0 {
		goto t
	}
	Fn21519(m, l1, l0, 8395397, 0)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
t:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT == 0 {
		goto ax
	}
	ac = bT
	bU = 7
ay:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fE&8 == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bV != 0 {
		goto az
	}
aA:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	if fH <= 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn21519(m, l1, l0, 8951515, b+128)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
u:
	bW = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if bW != 0 {
		goto aB
	}
	ad = bU
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bX != 0 {
		ac = bX
		bU = ad
		goto ay
	}
	if ad != 0 {
		s = ad
		goto h
	}
f:
	E = l1 + 1056
	Fn22200(m, E)
	a = m.M
	aK = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I == 0 {
		goto K
	}
	cr = *(*int64)(unsafe.Add(a, uint32(I)+224))
	if 0 < cr {
		goto L
	}
	fK = *(*int32)(unsafe.Add(a, uint32(I)+232))
	if fK <= 0 {
		goto K
	}
	if cr != 0 {
		goto L
	}
	x = 0
k:
	if 0 <= x {
		goto aD
	}
	bY = l1 + 1056
	Fn22200(m, bY)
	a = m.M
	switch int32(1) {
	case 0:
		bZ = 1320
		goto M
	case 1:
		goto aE
	default:
		cE = 0
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	Fn21514(m, l1, 8532037, b+80)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	s = 28
h:
	fP = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if b0 != 0 {
		g = b0
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if b1 != 0 {
		g = b1
		goto l
	}
	if fP == 1 {
		goto aG
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if b3 != 0 {
		g = b3
		goto l
	}
	b4 = 12
aH:
	fQ = *(*int32)(unsafe.Add(a, uint32(b4+n)))
	g = fQ
l:
	b5 = 2
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if J == 0 {
		o = b5
		goto b
	}
	if g == 0 {
		o = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if b6 == 0 {
		goto aI
	}
	t = b6
aJ:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(ae)
	if g == J {
		goto aK
	}
	if g == 0 {
		af = ae
		goto v
	}
	if J == 0 {
		af = ae
		goto v
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if fS != fT {
		af = ae
		goto v
	}
	fU = Fn21757(m, g, J)
	a = m.M
	af = fU
v:
	b7 = af
aL:
	if b7 != 0 {
		goto w
	}
	aE = 0
	if g == t {
		goto aM
	}
	if g == 0 {
		ag = aE
		goto x
	}
	if t == 0 {
		ag = aE
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	fW = *(*int32)(unsafe.Add(a, uint32(t)))
	if fV != fW {
		ag = aE
		goto x
	}
	fX = Fn21757(m, g, t)
	a = m.M
	ag = fX
x:
	b8 = ag
aN:
	if b8 != 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	if fY&1 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	fZ = Fn21683(m, b+256, 160, 8562112, b - -64)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
w:
	ce = 9357320
	if t != 0 {
		goto aP
	}
	cf = ce
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+20)))
	gp = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if t != 0 {
		goto aR
	}
	ch = 9357320
	ci = ce
aS:
	cj = l1 + 1056
	Fn22200(m, cj)
	a = m.M
	switch int32(1) {
	case 0:
		ck = 1320
		goto N
	case 1:
		goto aT
	default:
		cH = 0
	}
aU:
	if uint32(s) <= 101 {
		goto aV
	}
	cl = 8590163
aW:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = cl
	*(*int64)(unsafe.Add(a, uint32(b+24))) = cH
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ci
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 256
	Fn21514(m, l1, 8571101, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+1580))
	if gt == 73 {
		goto aX
	}
	cm = s
aY:
	o = cm
	goto b
Y:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cY = Fn21760(m, l1)
	a = m.M
	gX = Fn21448(m, l1, cY)
	a = m.M
	if gX < 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l0
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+36))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = cZ
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+80)))
	if aW == 6 {
		goto aZ
	}
	aX = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aX
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if c0&8 == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aY != 0 {
		goto a1
	}
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if c3 <= 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	Fn21519(m, l1, l0, 8431419, b+240)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	goto I
aZ:
	aX = 3
	goto a0
a1:
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if c1 <= 0 {
		goto y
	}
	goto a2
a:
	return 0
aO:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(g)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	gl = Fn21683(m, b+256, 160, 8431210, b+48)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto w
a3:
	if cb == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cd != 0 {
		goto a4
	}
a5:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	if gh <= 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn21519(m, l1, l0, 8528935, b+112)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
z:
	Fn21722(m, l1, 3, ah, E)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto d
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ca == 0 {
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(ca)+16)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f5 = Fn22051(m, l1, f1, f2, f3, f4)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		goto d
	}
	hj = *(*int64)(unsafe.Add(a, uint32(E)))
	hk = *(*int64)(unsafe.Add(a, uint32(l)))
	aQ = hj - hk
	if 9223372036854774 < aQ {
		goto a6
	}
	if aQ < -9223372036854774 {
		goto a7
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f9 = base.I32_div_s(f7-f8, int32(1000))
	aR = base.I64_extend_i32_s(f9) + aQ*1000
O:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	cb = ga & 134217728
	hl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aS = hl - aR
	if x < aS {
		goto a8
	}
	cF = aS
a9:
	cG = 0
	if cG < aS {
		goto ba
	}
	ah = cG
bb:
	if ah <= 0 {
		goto bc
	}
	goto a3
ak:
	al = 0
	f = a0
	am = j
	an = al
	ao = al
	ap = al
bd:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	a1 = c6 & 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a1)
	aq = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if aq != 0 {
		F = aq
		goto A
	}
	if a1 != 0 {
		F = aq
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ar = Fn21372(m, c7, l1, l2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = ar
	switch ar {
	case 0:
		goto be
	default:
	case 8:
		goto bf
	}
bg:
	a2 = f + 80
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	if de == 0 {
		F = ar
		goto A
	}
	Fn21361(m, a2, l1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	F = dg
A:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = F
	if F != 0 {
		goto bh
	}
bi:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dh == 1 {
		goto bj
	}
	Q = ao + 1
	q = ap
bk:
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		f = a8
		am = a7
		an = an + 1
		ao = Q
		ap = q
		goto bd
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if dx == 0 {
		goto m
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dy&8 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a9 != 0 {
		goto bl
	}
bm:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if dB <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn21519(m, l1, l0, 8778462, b+224)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
m:
	r = l1 + 1056
	Fn22200(m, r)
	a = m.M
	if Q == 0 {
		goto bn
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ba == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(ba)+16)))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = Fn22051(m, l1, dD, dE, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		goto f
	}
	gY = *(*int64)(unsafe.Add(a, uint32(r)))
	gZ = *(*int64)(unsafe.Add(a, uint32(l)))
	aF = gY - gZ
	if 9223372036854774 < aF {
		goto bo
	}
	if aF < -9223372036854774 {
		goto bp
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dL = base.I32_div_s(dJ-dK, int32(1000))
	aG = base.I64_extend_i32_s(dL) + aF*1000
P:
	g0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if aG < g0 {
		goto f
	}
	G = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dM&8 == G {
		z = G
		A = q
		i = r
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bb != 0 {
		goto bq
	}
br:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if dP <= 0 {
		z = G
		A = q
		i = r
		goto g
	}
	Fn21519(m, l1, l0, 8453228, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	z = G
	A = q
	i = r
	goto g
bh:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	Q = ao
	q = ap + int32(uint32(dw)>>2)&1
	goto bk
bf:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	dd = dc | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+104)) = uint8(dd)
	goto bg
be:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if c9 == 1 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	goto bi
bs:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	db = da | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+104)) = uint8(db)
	goto bt
bj:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if di&8 == 0 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a3 != 0 {
		goto bu
	}
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if dl <= 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	Fn21519(m, l1, l0, 8702932, b+208)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 == a4 {
		goto d
	}
	p = a5
bw:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if dp != 0 {
		goto bx
	}
by:
	Fn21754(m, p+4)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn21754(m, p+8)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn21754(m, p+12)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[du].(func(*base.Module, int32))(m, p)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 != 0 {
		p = a6
		goto bw
	}
	goto d
bu:
	dj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if dj <= 0 {
		goto B
	}
	goto bv
bx:
	Fn21361(m, p+80, l1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto by
bl:
	dz = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if dz <= 0 {
		goto m
	}
	goto bm
bn:
	z = aZ
	A = q
	i = r
	goto g
bo:
	aG = 9223372036854775807
	goto P
bp:
	aG = int64(-9223372036854775807 - 1)
	goto P
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if dN <= 0 {
		z = G
		A = q
		i = r
		goto g
	}
	goto br
al:
	dS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if dS <= 0 {
		goto r
	}
	goto am
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if d3 <= 0 {
		goto s
	}
	goto ao
ap:
	bh = 8883888
	goto aq
ar:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(d7)
	goto as
at:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bj == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if au == 0 {
		goto n
	}
	bk = bj - 1
	R = au
	av = 0
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if d9 == 0 {
		goto bA
	}
	S = av
bB:
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if bl != 0 {
		R = bl
		av = S
		goto bz
	}
	if uint32(S) <= uint32(bk) {
		goto n
	}
	B = j
	h = au
	T = S
bC:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if eb != 0 {
		goto bD
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+104)))
	if ec&1 != 0 {
		goto bE
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if ee != 0 {
		goto bF
	}
bG:
	Fn21754(m, h+4)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn21754(m, h+8)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn21754(m, h+12)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[ej].(func(*base.Module, int32))(m, h)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	U = T - 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if el&8 == 0 {
		v = B
		w = U
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bm != 0 {
		goto bH
	}
bI:
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if eo <= 0 {
		v = B
		w = U
		goto i
	}
	Fn21519(m, l1, l0, 8475766, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	v = B
	w = U
i:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn == 0 {
		goto n
	}
	if uint32(bk) < uint32(w) {
		B = v
		h = bn
		T = w
		goto bC
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	W = b + 256
	eq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(W))) = eq
	aw = 6
	if V == aw {
		goto bJ
	}
	bo = 5
bK:
	if V == 3 {
		goto bL
	}
	bp = bo
bM:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bp
	bq = 6
	if V != bq {
		goto bN
	}
	br = 0
bO:
	if V == 3 {
		goto bP
	}
	bs = br
bQ:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bs
	X = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if uint32(X) <= 48 {
		goto bR
	}
	ax = 100
bS:
	if ax != 0 {
		s = ax
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	es = *(*int32)(unsafe.Add(a, uint32(c)+40))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ew = *(*int32)(unsafe.Add(a, _consts[123]))
	d = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, 1, 112)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if d == 0 {
		goto bT
	}
	bv = d + 4
	Fn21755(m, bv, ev)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bw = d + 8
	Fn21755(m, bw, eu)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(et)
	bx = d + 12
	Fn21755(m, bx, es)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+97)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g8
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bt
	by = d + 80
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = m.T0[bt].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, by, l1, eB, eC, eD, eE, d+16, eF, bu&255)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if bz == 0 {
		goto bU
	}
	if ay != 0 {
		goto bV
	}
bW:
	Fn21754(m, bv)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn21754(m, bw)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn21754(m, bx)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[eN].(func(*base.Module, int32))(m, d)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	C = bz
	Z = 0
C:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if eP&8 == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bB != 0 {
		goto bX
	}
bY:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	if eS <= 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
	if at == 1 {
		goto bZ
	}
	bC = 9176115
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	if eT != 0 {
		goto b1
	}
	bD = 8438533
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD
	Fn21519(m, l1, l0, 8960566, b+176)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
D:
	if C != 0 {
		s = C
		goto h
	}
	aA = j
b3:
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bE != 0 {
		aA = bE
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = Z
	g9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ha
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = at
	goto e
bA:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(R)+104)))
	S = av + (ea^-1)&1
	goto bB
bD:
	v = h
	w = T
	goto i
bE:
	v = h
	w = T
	goto i
bF:
	Fn21361(m, h+80, l1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto bG
bH:
	em = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if em <= 0 {
		v = B
		w = U
		goto i
	}
	goto bI
bJ:
	bo = aw
	goto bK
bL:
	bp = aw
	goto bM
bN:
	br = 17
	goto bO
bP:
	bs = bq
	goto bQ
bR:
	if X != 0 {
		goto b4
	}
b5:
	ax = 0
	goto bS
b4:
	er = *(*int32)(unsafe.Add(a, uint32(u)+24))
	base.MemoryCopy(m, b+272, er, X)
	goto b5
bT:
	C = 27
	Z = 0
	goto C
bU:
	az = 0
	if ay == az {
		goto b6
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = ay
b7:
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = eI
	bA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if bA != 0 {
		Y = bA
		goto b7
	}
	C = az
	Z = d
	goto C
b6:
	C = az
	Z = d
	goto C
bV:
	Fn21361(m, by, l1)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto bW
bX:
	eQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if eQ <= 0 {
		goto D
	}
	goto bY
bZ:
	bC = 9184895
	goto b0
b1:
	bD = 8436253
	goto b2
au:
	hb = *(*int64)(unsafe.Add(a, uint32(i)))
	hc = *(*int64)(unsafe.Add(a, uint32(l)))
	aH = hb - hc
	if 9223372036854774 < aH {
		goto b8
	}
	if aH < -9223372036854774 {
		goto b9
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = base.I32_div_s(eV-eW, int32(1000))
	aI = base.I64_extend_i32_s(eX) + aH*1000
Q:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	bF = eY & 134217728
	hd = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aJ = hd - aI
	if aJ <= 0 {
		goto ca
	}
	if bF == 0 {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bR != 0 {
		goto cb
	}
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn21517(m, l1, 8528973, b+160)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
R:
	Fn21722(m, l1, 3, aJ, i)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto f
b8:
	aI = 9223372036854775807
	goto Q
b9:
	aI = int64(-9223372036854775807 - 1)
	goto Q
ca:
	if bF == 0 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bG != 0 {
		goto cd
	}
ce:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	if e1 <= 0 {
		goto E
	}
	Fn21519(m, l1, l0, 8818673, 0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
E:
	bH = j
	bI = -1
cf:
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	if e == 0 {
		goto f
	}
	bJ = bI + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	if bK&4 == 0 {
		bH = e
		bI = bJ
		goto cf
	}
	H = e + 80
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if e3 != 0 {
		goto cg
	}
	bL = bK
ch:
	e6 = bL & 250
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(e6)
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = bM
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bM
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+97)))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+84))
	aa = m.T0[fd].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, H, l1, e7, e8, e9, fa, e+16, fb, fc)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if aa == 0 {
		goto ci
	}
cj:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fr&8 == 0 {
		goto F
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bQ != 0 {
		goto ck
	}
cl:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if fu <= 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bJ
	Fn21519(m, l1, l0, 8961190, b+144)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
F:
	if aa != 0 {
		s = aa
		goto h
	}
	he = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l))) = hf
	goto e
cd:
	eZ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if eZ <= 0 {
		goto E
	}
	goto ce
cg:
	Fn21361(m, H, l1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	bL = e5
	goto ch
ci:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB != 0 {
		goto cm
	}
cn:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	bO = fh & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(bO)
	aC = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if aC != 0 {
		D = aC
		goto j
	}
	if bO != 0 {
		D = aC
		goto j
	}
	aD = Fn21372(m, aB, l1, b+256)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aD
	switch aD {
	case 0:
		goto co
	default:
	case 8:
		goto cp
	}
cq:
	fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if fo == 0 {
		D = aD
		goto j
	}
	Fn21361(m, H, l1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(e)+88))
	D = fq
j:
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = D
	goto cj
cm:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = aB
cr:
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = fg
	bN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bN != 0 {
		ab = bN
		goto cr
	}
	goto cn
cp:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	fn = fm | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(fn)
	goto cq
co:
	bP = 0
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if fj != 1 {
		D = bP
		goto j
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	fl = fk | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(fl)
	D = bP
	goto j
ck:
	fs = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if fs <= 0 {
		goto F
	}
	goto cl
cb:
	fw = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if fw <= 0 {
		goto R
	}
	goto cc
av:
	fA = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if fA <= 0 {
		goto t
	}
	goto aw
ax:
	s = 7
	goto h
az:
	fF = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if fF <= 0 {
		goto u
	}
	goto aA
aB:
	ad = bW
	goto aC
G:
	x = aP
	goto k
K:
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 7 <= uint32(fM) {
		goto cs
	}
	cv = 0
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+928))
	if cw <= cv {
		goto ct
	}
	aM = cw
cu:
	cx = Fn21776(m, l1, E, 2)
	a = m.M
	if aM == cx {
		goto cv
	}
	aN = aM - cx
cw:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	if cy == 0 {
		K = cv
		L = aN
		goto cx
	}
	cz = aN
	aO = cy
cy:
	cA = Fn21776(m, l1, E, 1)
	a = m.M
	if cA == aO {
		goto cz
	}
	cB = aO - cA
cA:
	K = cB
	L = cz
cx:
	if L == 0 {
		goto cB
	}
	if L < K {
		goto cC
	}
	cC = K
cD:
	if K == 0 {
		goto cE
	}
	cD = cC
cF:
	aP = cD
	goto G
L:
	aL = *(*int64)(unsafe.Add(a, uint32(I)+256))
	if aL <= 0 {
		aP = aK
		goto G
	}
	fL = Fn21760(m, l1)
	a = m.M
	cs = Fn22201(m, fL, I+224)
	a = m.M
	if aL == cs {
		goto cG
	}
	ct = aL - cs
cH:
	x = ct
	goto k
cG:
	ct = -1
	goto cH
cs:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	if cu == 0 {
		goto cI
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1029)))
	if fN&1 == 0 {
		cz = aK
		aO = cu
		goto cy
	}
	aP = aK
	goto G
cI:
	x = 0
	goto k
ct:
	aM = 300000
	goto cu
cv:
	aN = -1
	goto cw
cz:
	cB = -1
	goto cA
cB:
	x = K
	goto k
cC:
	cC = L
	goto cD
cE:
	cD = L
	goto cF
M:
	hg = Fn22202(m, bY, l1+1072)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(l1+bZ)))
	hi = base.I64_div_s(hg-hh, int64(1000))
	cE = hi
	goto aF
aE:
	bZ = 1328
	goto M
aG:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if b2 != 0 {
		g = b2
		goto l
	}
	b4 = 20
	goto aH
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(n)+180))
	t = fR
	goto aJ
aK:
	b7 = 1
	goto aL
aM:
	b8 = 1
	goto aN
a6:
	aR = 9223372036854775807
	goto O
a7:
	aR = int64(-9223372036854775807 - 1)
	goto O
a8:
	cF = x
	goto a9
ba:
	ah = cF
	goto bb
bc:
	if cb == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cc != 0 {
		goto cJ
	}
cK:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if gd <= 0 {
		goto e
	}
	Fn21519(m, l1, l0, 8789154, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto e
cJ:
	gb = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if gb <= 0 {
		goto e
	}
	goto cK
a4:
	gf = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if gf <= 0 {
		goto z
	}
	goto a5
aP:
	cf = 9291747
	goto aQ
aR:
	gq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = gq
	ci = 9300121
	goto aS
N:
	hm = Fn22202(m, cj, l1+1072)
	a = m.M
	hn = *(*int64)(unsafe.Add(a, uint32(l1+ck)))
	ho = base.I64_div_s(hm-hn, int64(1000))
	cH = ho
	goto aU
aT:
	ck = 1328
	goto N
aV:
	gr = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[124])))
	cl = gr
	goto aW
aX:
	cm = 28
	goto aY
ab:
	Fn21769(m, l1, 6)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto ac
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if gF <= 0 {
		goto c
	}
	goto ae
af:
	gM = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if gM <= 0 {
		goto c
	}
	goto ag
ah:
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(gV)
	goto ai
}
func Fn21695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, e, i, b7, b8, b, b9, ca, cb, ay, N, cc, az, cd, O, ce int32
	var P, cf, g, d, cg, ch, ci, c, f, cj, aA, C, ck, aB, cl, Q int32
	var R, cm, cn, co, cp, aC, S, r, T, u, aD, U, aE, aF, D, E int32
	var aG, aH, cq, aI, cr, V, aJ, aK, aL, aM, F, aN, aO, cs, ct, cu int32
	var cv, k, aP, cw, W, cx, aQ, aR, j, aS, aT, G, aU, l, X, n int32
	var aV, v, aW, o, Y, p, aX, w, aY, s, Z, x, aa, cy, aZ, cz int32
	var cA, ab, a0, cB, a1, cC, a2, a3, a4, a5, a6, a7, a8, H, a9, ba int32
	var ac, bb, ad, cD, bc, cE, cF, ae, bd, cG, cH, cI, be, cJ, cK, af int32
	var bf, cL, cM, cN, bg, cO, cP, ag, bh, cQ, bi, cR, ah, bj, cS, y int32
	var bk, bl, bm, bn, bo, bp, I, bq, br, ai, bs, cT, cU, aj, cV, bt int32
	var cW, cX, ak, cY, cZ, bu, c0, c1, bv, bw, c2, c3, c4, c5, z, bx int32
	var by, c6, al, bz, c7, c8, c9, da, db, dc, bA, dd, de, df, J, am int32
	var dg, an, dh, di, dj, dk, bB, dl, dm, dn, bC, bD, do, dp, dq, dr int32
	var ds, dt, du, q, A, h, ao, dv, dw, ap, bE, dx, bF, bG, dy, dz int32
	var aq, bH, dA, bI, dB, bJ, dC, dD, ar, bK, dE, B, bL, bM, bN, bO int32
	var bP, bQ, K, bR, bS, as, bT, bU, at, dF, dG, au, dH, dI, dJ, dK int32
	var dL, dM, dN, bV, t, bW, dO, L int32
	var bX, bY, av, bZ, dP, b0, dQ, aw, b1, dR, b2, b3, ax, b4, dS, b5 int64
	b6 = m.G0
	e = b6 - 32
	m.G0 = e
	i = l1 * l2
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+2080))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	b = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b9 != 0 {
		t = i
		goto g
	}
	if i == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca != 0 {
		goto n
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32((cb-48)&255) < 10 {
		goto E
	}
	ay = 1
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
G:
	N = 0
H:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cc)
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if az == 0 {
		goto I
	}
	g = az
J:
	d = g + 96
	cg = Fn22169(m, d, e+15, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto d
	}
	if cg != 0 {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ci - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	t = i + 1
g:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bW == 0 {
		L = t
		goto j
	}
	Fn21690(m, bW)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	L = t
j:
	m.G0 = e + 32
	return L
n:
	if i != 0 {
		goto G
	}
	L = 0
	goto j
E:
	ay = 2
	goto F
N:
	L = i
	goto j
I:
	cd = *(*int32)(unsafe.Add(a, _consts[123]))
	O = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, 1, 112)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	if O == 0 {
		goto O
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bX
	P = O + 96
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 10000
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = bX
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cf
	goto J
d:
	return 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27
	t = i
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27
	t = i
	goto g
a:
	bV = N + 1
	if bV != i {
		N = bV
		goto H
	}
	goto N
o:
	Fn21696(m, l3, g)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 87
	t = i
	goto g
P:
	if 10 <= uint32((c-48)&255) {
		goto b
	}
	goto a
Q:
	if uint32((c-48)&255) < 10 {
		goto a
	}
	goto b
R:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dG {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 3
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	ao = h & 255
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch dv {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto R
	default:
		goto a
	}
L:
	c = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	f = c & 255
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cj {
	case 0:
		goto Y
	case 1:
		goto k
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
	default:
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dg {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	default:
		goto a
	}
af:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch c6 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
		goto a
	}
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cX {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	case 4:
		goto av
	case 5:
		goto aw
	default:
		goto a
	}
ad:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cP {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
		goto a
	}
ac:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cK {
	case 0:
		goto az
	case 1:
		goto aA
	default:
		goto a
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cF {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		goto a
	}
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cA {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		goto a
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = cw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if uint32(W) <= 9 {
		goto aF
	}
	if W != 10 {
		goto a
	}
	if c != 32 {
		goto b
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+10)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = aP + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aS != 45 {
		goto aG
	}
	aT = aQ
aH:
	if aS == 114 {
		goto aI
	}
	G = aT
aJ:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aU == 45 {
		l = G
		goto q
	}
	if aU == 119 {
		goto aK
	}
	l = G | 16777216
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	switch X - 115 {
	case 0:
		goto aL
	case 1, 2, 3, 4:
		goto r
	case 5:
		goto aM
	default:
	}
	if X == 45 {
		n = l
		goto h
	}
	if X != 83 {
		goto r
	}
	n = l | 2048
h:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if aV == 45 {
		v = n
		goto s
	}
	if aV == 114 {
		goto aN
	}
	v = n | 16777216
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aW == 45 {
		o = v
		goto t
	}
	if aW == 119 {
		goto aO
	}
	o = v | 16777216
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	switch Y - 115 {
	case 0:
		goto aP
	case 1, 2, 3, 4:
		goto u
	case 5:
		goto aQ
	default:
	}
	if Y == 45 {
		p = o
		goto i
	}
	if Y != 83 {
		goto u
	}
	p = o | 1024
i:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if aX == 45 {
		w = p
		goto v
	}
	if aX == 114 {
		goto aR
	}
	w = p | 16777216
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if aY == 45 {
		s = w
		goto w
	}
	if aY == 119 {
		goto aS
	}
	s = w | 16777216
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch Z - 116 {
	case 0:
		goto aT
	case 1, 2, 3:
		goto b
	case 4:
		goto aU
	default:
	}
	if Z == 45 {
		x = s
		goto l
	}
	if Z != 84 {
		goto b
	}
	x = s | 512
l:
	if 16777215 < uint32(x) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = x
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = cy | 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	goto p
k:
	switch f - 45 {
	case 0:
		k = 0
		goto c
	default:
		goto b
	case 23:
		goto aV
	case 53:
		goto aW
	case 54:
		goto aX
	case 55:
		goto aY
	case 63:
		goto aZ
	case 67:
		goto a0
	case 70:
		goto a1
	}
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch ck {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
e:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cv != 1 {
		goto a
	}
	goto k
a3:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 1
	switch f - 10 {
	case 0:
		goto a4
	default:
		goto e
	case 3:
		goto a5
	}
a2:
	if c != 116 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
		goto k
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl + aB
	goto e
a4:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+C))) = uint8(cp)
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if aC == 0 {
		goto a6
	}
	S = 9293697
	r = C
	T = 5
	u = aC
a7:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if u != aD {
		D = r
		E = u
		goto m
	}
	if aD == 0 {
		D = r
		E = u
		goto m
	}
	if T == 0 {
		D = r
		E = u
		goto m
	}
	U = 1
	aE = r + U
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aF != 0 {
		S = S + U
		r = aE
		T = T - U
		u = aF
		goto a7
	}
	D = aE
	E = 0
m:
	aG = D
	aH = E
a8:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH-cq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C + 6
	aI = e + 16
	cr = *(*int32)(unsafe.Add(a, uint32(aI)))
	V = cr
a9:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(aJ != 32)&base.B2i32(aJ != 9) == 0 {
		goto ba
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32((aM-48)&255) <= 9 {
		goto bb
	}
	aO = aM
bc:
	if aO&255 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cs != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	if aA == 0 {
		goto e
	}
	R = aA - 1
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(R) <= uint32(cm) {
		goto bf
	}
bg:
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(cn+R))) = uint8(co)
	goto bg
a6:
	aG = C
	aH = 0
	goto a8
ba:
	aK = V + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK
	V = aK
	goto a9
bb:
	F = aL + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((aN-48)&255) < 10 {
		F = F + 1
		goto bh
	}
	aO = aN
	goto bc
bd:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cu)
	goto be
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	goto a
aV:
	k = 7
	goto c
aW:
	k = 3
	goto c
aX:
	k = 4
	goto c
a1:
	k = 6
	goto c
a0:
	k = 5
	goto c
aZ:
	k = 2
	goto c
aY:
	k = 1
	goto c
aF:
	cx = Fn28008(m, 9031689, c, 9)
	a = m.M
	if cx == 0 {
		goto b
	}
	goto a
aG:
	aT = 16777216
	goto aH
aI:
	G = 256
	goto aJ
aK:
	l = G | 128
	goto q
r:
	n = l | 16777216
	goto h
aL:
	n = l | 2112
	goto h
aM:
	n = l | 64
	goto h
aN:
	v = n | 32
	goto s
aO:
	o = v | 16
	goto t
u:
	p = o | 16777216
	goto i
aP:
	p = o | 1032
	goto i
aQ:
	p = o | 8
	goto i
aR:
	w = p | 4
	goto v
aS:
	s = w | 2
	goto w
aT:
	x = s | 513
	goto l
aU:
	x = s | 1
	goto l
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + 1
	if c != 32 {
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = cz + cB
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a1
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+a0))) = uint8(cC)
	a2 = e + 28
	a3 = e + 16
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = bY
	a4 = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((a6-58)&255) < 246 {
		ac = a4
		goto x
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[126]))))
	if a7 == 0 {
		ac = a4
		goto x
	}
	a8 = a7
	H = a5 + 1
	av = bY
bi:
	bZ = base.I64_extend_i32_u(a8) & 15
	dP = base.I64_div_s(2147483647-bZ, int64(10))
	if dP < av {
		goto bj
	}
	b0 = av*10 + bZ
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((a9-58)&255) < 246 {
		goto bk
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[126]))))
	if ba != 0 {
		a8 = ba
		H = H + 1
		av = b0
		goto bi
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	*(*int64)(unsafe.Add(a, uint32(a3))) = b0
	ac = 0
x:
	bb = ac
bl:
	if bb == 0 {
		goto bm
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
aD:
	if c == 32 {
		goto a
	}
	if 9 < uint32((c-48)&255) {
		goto b
	}
	if aZ == 0 {
		goto b
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ - ab
	goto a
bj:
	bb = 7
	goto bl
bm:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*uint32)(unsafe.Add(a, uint32(ad)+40)) = uint32(dQ)
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cD | 128
	goto bn
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + 1
	if c != 32 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(cE+cG+bd))) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 5
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
aB:
	if c == 32 {
		goto a
	}
	if bc == 0 {
		goto a
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc - ae
	goto a
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + 1
	if c != 32 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ+cL+bf))) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 6
	cN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
az:
	if c == 32 {
		goto a
	}
	if be == 0 {
		goto a
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be - af
	goto a
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 1
	if c != 32 {
		goto Q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = cO + cQ
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bi
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+bh))) = uint8(cR)
	ah = e + 28
	bj = e + 16
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = cS
bo:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(bk != 32)&base.B2i32(bk != 9) == 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	bm = 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((bn-58)&255) < 246 {
		ai = bm
		goto y
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[126]))))
	if bo == 0 {
		ai = bm
		goto y
	}
	bp = bo
	I = y + 1
	aw = 0
bq:
	b1 = base.I64_extend_i32_u(bp) & 15
	dR = base.I64_div_u_s(b1^9223372036854775806, int64(10))
	if dR < aw {
		goto br
	}
	b2 = aw*10 + b1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 246 <= uint32((bq-58)&255) {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	*(*int64)(unsafe.Add(a, uint32(bj))) = b2
	ai = 0
y:
	bs = ai
bu:
	if bs != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if cU != 0 {
		goto z
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if b3 == 9223372036854775807 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = b3
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = cV | 64
z:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
ax:
	if c == 32 {
		goto a
	}
	if 9 < uint32((c-48)&255) {
		goto b
	}
	if bg == 0 {
		goto b
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg - ag
	goto a
bp:
	bl = y + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl
	y = bl
	goto bo
br:
	bs = 7
	goto bu
bs:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[126]))))
	if br != 0 {
		bp = br
		I = I + 1
		aw = b2
		goto bq
	}
	goto bt
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	goto a
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw + 1
	if c == 32 {
		goto bv
	}
	if 245 < uint32((c-58)&255) {
		goto a
	}
	if 229 < uint32((c&-33-91)&255) {
		goto a
	}
	switch f - 46 {
	case 0, 12:
		goto a
	default:
		goto b
	}
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1 + 1
	if c == 32 {
		goto a
	}
	bv = 5
	if uint32((c-48)&255) < 10 {
		z = bv
		goto f
	}
	if uint32((c&-33-65)&255) < 26 {
		z = bv
		goto f
	}
	goto b
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c0 + 1
	if c == 32 {
		goto bw
	}
	if uint32((c-48)&255) < 10 {
		goto a
	}
	if uint32((c-97)&255) < 26 {
		goto a
	}
	if c == 46 {
		goto a
	}
	if uint32((c-91)&255) < 230 {
		goto b
	}
	goto a
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ + 1
	if c == 32 {
		goto a
	}
	bu = 3
	if uint32((c-48)&255) < 10 {
		z = bu
		goto f
	}
	if uint32((c&-33-65)&255) < 26 {
		z = bu
		goto f
	}
	goto b
as:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY + 1
	if c == 32 {
		goto bx
	}
	if uint32((c-48)&255) < 10 {
		goto a
	}
	if uint32((c-97)&255) < 26 {
		goto a
	}
	if c == 46 {
		goto a
	}
	if uint32((c-91)&255) < 230 {
		goto b
	}
	goto a
ar:
	if c == 32 {
		goto a
	}
	if uint32((c-48)&255) < 10 {
		goto A
	}
	if uint32((c-97)&255) < 26 {
		goto A
	}
	if 25 < uint32((c-65)&255) {
		goto b
	}
A:
	if bt == 0 {
		goto b
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt - ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	goto a
B:
	z = 0
	goto f
by:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	goto B
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cW+c2+bw))) = uint8(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c5 != 2 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	goto B
aq:
	if c != 10 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = 1
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(db+(by+dc)-bA))) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = de
	Fn21696(m, l3, g)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto d
	}
	goto a
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz + 1
	switch f - 10 {
	case 0:
		goto bz
	default:
		goto a
	case 3:
		goto bA
	}
ao:
	if c == 32 {
		goto a
	}
	if bx == 0 {
		goto a
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx - al
	goto a
bz:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(by+c7+bz))) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c9
	Fn21696(m, l3, g)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto a
an:
	if c != 10 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(dr+(am+ds)-1))) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	goto o
am:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + 1
	switch f - 10 {
	case 0:
		goto bB
	default:
		goto a
	case 3:
		goto bC
	}
al:
	if J == 0 {
		goto b
	}
	switch f - 10 {
	case 0, 3:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J - bC
	goto a
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = dk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	switch f - 10 {
	case 0, 3:
		goto b
	default:
	case 22:
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
aj:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj + 1
	if f != 62 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	goto a
ai:
	di = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di + 1
	if f != 45 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	goto a
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh + 1
	switch f - 10 {
	case 0, 3:
		goto b
	default:
		goto a
	case 22:
		goto bG
	}
ag:
	if c == 32 {
		goto a
	}
	if J == 0 {
		goto a
	}
	an = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J - an
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
bF:
	switch f - 10 {
	case 0, 3:
		goto b
	default:
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
bE:
	switch f - 10 {
	case 0, 3:
		goto b
	default:
		goto bI
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	dl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(am+dl+bB-4))) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
bB:
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(am+do+bD))) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dq
	goto o
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	goto a
X:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dz {
	case 0:
		goto bJ
	case 1:
		goto bK
	default:
		goto a
	}
W:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dx {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
		goto a
	}
V:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = dw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	if uint32(ap) <= 8 {
		goto bN
	}
	if h != 32 {
		goto b
	}
	if ap != 9 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	goto a
bN:
	if 63 < uint32(h) {
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(h))%64)&287984085547089921 == 0 {
		goto b
	}
	goto a
bM:
	if h == 32 {
		goto bO
	}
	dy = Fn28008(m, 9159639, h, 15)
	a = m.M
	if dy == 0 {
		goto b
	}
	goto a
bL:
	if ao == 9 {
		goto a
	}
	if ao == 32 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
bO:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+A+bE))) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 2
	goto a
bK:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + 1
	if h != 32 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(A+dA+bH))) = uint8(bI)
	dB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = A + dB
	dC = Fn28015(m, 9155996, bJ)
	a = m.M
	if dC == bI {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bJ
	ar = e + 16
	bK = g + 32
	dE = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = dE
bQ:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(bL != 32)&base.B2i32(bL != 9) == 0 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(bK))) = 0
	bN = 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32((bO-58)&255) < 246 {
		as = bN
		goto C
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[126]))))
	if bP == 0 {
		as = bN
		goto C
	}
	bQ = bP
	K = B + 1
	ax = 0
bS:
	b4 = base.I64_extend_i32_u(bQ) & 15
	dS = base.I64_div_u_s(b4^9223372036854775806, int64(10))
	if dS < ax {
		goto bT
	}
	b5 = ax*10 + b4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 246 <= uint32((bR-58)&255) {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(ar))) = K
	*(*int64)(unsafe.Add(a, uint32(bK))) = b5
	as = 0
C:
	bT = as
bW:
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = 0
	at = bU
bX:
	dF = *(*int32)(unsafe.Add(a, uint32(at)+64))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dF | 64
	goto p
bJ:
	if h == 32 {
		goto a
	}
	if q == 0 {
		goto a
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q - aq
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = dD
	goto bX
bR:
	bM = B + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bM
	B = bM
	goto bQ
bT:
	bT = 7
	goto bW
bU:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[126]))))
	if bS != 0 {
		bQ = bS
		K = K + 1
		ax = b5
		goto bS
	}
	goto bV
D:
	Fn21696(m, l3, g)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	goto a
U:
	if h != 10 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dL
	goto D
T:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + 1
	if q == 0 {
		goto b
	}
	switch ao - 10 {
	case 0:
		goto bY
	default:
		goto a
	case 3:
		goto bZ
	}
S:
	if h == 32 {
		goto a
	}
	if q == 0 {
		goto a
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q - au
	goto a
bY:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dJ
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(q+A-1))) = uint8(dK)
	goto D
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(q+A-1))) = uint8(dI)
	goto a
}
func Fn23537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var eZ, b, e0, e1, bR, e2, e3, O, as, bS, bT, at, k, d, P, x int32
	var y, z, f, bU, e4, l, bV, e5, au, e6, n, e7, bW, av, Q, bX int32
	var bY, aw, bZ, b0, b1, ax, b2, ay, az, e8, e9, b3, fa, R, b4, b5 int32
	var fb, b6, fc, fd, fe, ff, fg, fh, b7, b8, fi, fj, fk, fl, aA, fm int32
	var fn, fo, b9, S, fp, fq, ca, fr, fs, ft, fu, cb, fv, T, cc, cd int32
	var fw, ce, fx, fy, fz, fA, fB, fC, cf, cg, fD, fE, ch, ci, fF, fG int32
	var aB, aC, aD, fH, o, fI, cj, aE, U, ck, cl, aF, cm, cn, co, aG int32
	var cp, aH, aI, fJ, fK, aJ, cq, fL, fM, fN, fO, fP, g, aK, aL, cr int32
	var aM, fQ, V, fR, aN, aO, fS, A, cs, aP, ct, fT, aQ, W, aR, cu int32
	var cv, cw, p, fU, cx, aS, fV, B, fW, aT, aU, cy, cz, aV, cA, aW int32
	var cB, cC, cD, cE, cF, C, cG, cH, cI, fX, fY, cJ, fZ, cK, cL, f0 int32
	var f1, f2, q, f3, cM, aX, f4, aY, cN, f5, cO, f6, f7, f8, f9, ga int32
	var gb, cP, cQ, gc, gd, cR, c, ge, cS, gf, gg, gh, gi, gj, cT, gk int32
	var X, cU, cV, gl, cW, gm, gn, gp, gq, gr, gs, cX, cY, gt, gu, cZ int32
	var i, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, aZ, c0, a0 int32
	var gH, c1, Y, gI, c2, a1, gJ, c3, Z, a2, c4, gK, a3, c5, c6, c7 int32
	var a4, c8, aa, gL, c9, da, ab, db, a5, dc, a6, gM, dd, ac, gN, de int32
	var a7, gO, df, ad, a8, dg, gP, a9, dh, di, dj, ba, dk, ae, gQ, dl int32
	var dm, af, dn, gR, gS, gT, do, gU, gV, gW, dp, gX, ag, dq, dr, gY int32
	var ds, gZ, g0, g1, g2, g3, g4, dt, du, g5, g6, D, dv, g7, g8, dw int32
	var dx, ah, g9, ha, dy, hb, hc, hd, he, dz, hf, ai, dA, dB, hg, dC int32
	var hh, hi, hj, hk, hl, hm, dD, dE, hn, ho, hp, dF, dG, bb, hq, bc int32
	var hr, hs, ht, dH, hu, dI, j, dJ, bd, dK, hv, be, hw, dL, hx, hy int32
	var hz, hA, hB, hC, dM, dN, aj, dO, hD, dP, r, dQ, bf, dR, dS, dT int32
	var hE, ak, bg, bh, hF, hG, hH, hI, bi, dU, hJ, bj, dV, hK, dW, hL int32
	var s, dX, bk, dY, dZ, hM, t, hN, d0, d1, hO, bl, d2, hP, hQ, hR int32
	var hS, bm, d3, hT, hU, hV, hW, hX, hY, d4, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, d5, ie, d6, E, bn, ig, h int32
	var ih, e, ii, d7, ij, ik, il, u, im, in, d8, al, bo, F, io, d9 int32
	var ip, bp, bq, iq, br, bs, ir, G, ea, bt, eb, is, bu, am, ec, ed int32
	var bv, ee, ef, eg, v, it, eh, bw, iu, H, iv, bx, by, ei, ej, bz int32
	var ek, bA, el, em, en, eo, ep, I, eq, er, J, es, iw, bB, bC, ix int32
	var bD, bE, iy, K, et, bF, eu, iz, bG, an, ev, ew, bH, ex, ey, ez int32
	var w, iA, eA, bI, iB, L, iC, bJ, bK, eB, eC, bL, eD, bM, eE, eF int32
	var eG, eH, eI, N, eJ, eK, eL, bN, eM, eN, eO, eP, bO, iD, iE, eQ int32
	var iF, iG, iH, bP, eR, iI, iJ, iK, iL, ao, ap, aq, iM, iN, iO, iP int32
	var iQ, iR, iS, eS, iT, iU int32
	var iV, eT, iW, eU, bQ, iX, eV, ar, iY, iZ float64
	var eW, eX, eY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fe, fi, fs, fz, fD, fJ, fN, f8, gc, gh, gp, gt, gF, gS, gV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = g1, g5, hc, hj, hn, hz, hW, h0, h2, h8, ia, iD, iK, iT
	eZ = m.G0
	b = eZ - 416
	m.G0 = b
	e0 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < e0 {
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bR = e1 + l1<<4
	e2 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+8)))
	O = l0 + 76
	as = 120
	bS = l2 + as
	bT = 8
	at = l2 + bT
	k = l0 + as
	d = l0 + 112
	P = b + 6
	x = l1
	y = l7
	z = e2 + e3
B:
	f = x + 1
	bU = f << 4
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	l = bU + e4
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = e5 - z
	e6 = m.G0
	n = e6 - 16
	m.G0 = n
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	av = base.I32_extend16_s(bW)
	if av < 0 {
		goto C
	}
	Q = av >> 5
D:
	if z < Q {
		goto E
	}
	bX = Q
F:
	bY = 0
	if bY <= z {
		goto G
	}
	aw = bY
H:
	if bW&17 == 0 {
		goto I
	}
J:
	ay = -2
	az = l0 + 126
k:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az + aw<<1
	e8 = Fn26703(m, b, 0, n+12, ay)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e9
	m.G0 = n + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if R&2 != 0 {
		goto K
	}
	b4 = fa
L:
	if R&17 != 0 {
		goto M
	}
	b5 = b4
N:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R < 0 {
		goto O
	}
	b6 = R >> 5
P:
	fc = *(*int32)(unsafe.Add(a, uint32(b3)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	fe = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, b3, b5, b6)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if b7 < 0 {
		goto Q
	}
	b8 = b7 >> 5
R:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = fg + b8
	fi = Fn26714(m, b)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if bV == 1 {
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	aA = fk + fl
	switch bV - 4 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		ao = f
		ap = y
		aq = aA
	}
i:
	iM = *(*int32)(unsafe.Add(a, uint32(l8)))
	if iM <= 0 {
		x = ao
		y = ap
		z = aq
		goto B
	}
h:
	m.G0 = b + 416
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l8))) = eS
	iT = Fn26714(m, b+352)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto h
m:
	eS = 1
	goto l
U:
	iQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	m.T0[iR].(func(*base.Module, int32))(m, ah)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iN = *(*int32)(unsafe.Add(a, uint32(S)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	m.T0[iO].(func(*base.Module, int32))(m, S)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Q = e7
	goto D
E:
	bX = z
	goto F
G:
	aw = bX
	goto H
I:
	bZ = Q - aw
	if au < bZ {
		goto W
	}
	b0 = bZ
X:
	b1 = 0
	if b1 <= au {
		goto Y
	}
	ax = b1
Z:
	if av&2 != 0 {
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b2 != 0 {
		ay = ax
		az = b2
		goto k
	}
	goto J
W:
	b0 = au
	goto X
Y:
	ax = b0
	goto Z
aa:
	ay = ax
	az = l0 + 126
	goto k
K:
	b4 = P
	goto L
M:
	b5 = 0
	goto N
O:
	b6 = fb
	goto P
a:
	return
Q:
	b8 = fh
	goto R
T:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+bU)+12))
	fF = int32(*(*int16)(unsafe.Add(a, uint32(l)+10)))
	fG = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = ch + x<<4
	aC = *(*int32)(unsafe.Add(a, uint32(aB+36)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aB+40))))
	fH = m.G0
	o = fH - 16
	m.G0 = o
	fI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aE = base.I32_extend16_s(cj)
	if aE < 0 {
		goto ab
	}
	U = aE >> 5
ac:
	if aC < U {
		goto ad
	}
	ck = U
ae:
	cl = 0
	if cl <= aC {
		goto af
	}
	aF = cl
ag:
	if cj&17 == 0 {
		goto ah
	}
ai:
	aH = -2
	aI = l0 + 126
n:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI + aF<<1
	fJ = Fn26703(m, b+352, 0, o+12, aH)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fK
	m.G0 = o + 16
	if l4 == 0 {
		goto aj
	}
	if l5 <= 0 {
		goto d
	}
	g = l4
	aK = 0
ak:
	aL = int32(*(*int16)(unsafe.Add(a, uint32(g+4))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+356)))
	if cr&1 != 0 {
		goto al
	}
	aM = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL < aM {
		goto am
	}
	V = aL >> 5
an:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aN = base.I32_extend16_s(cr)
	if aN&2 != 0 {
		goto ao
	}
	aO = fR
ap:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aN < 0 {
		goto aq
	}
	A = aN >> 5
ar:
	cs = 0
	if cs < A {
		goto as
	}
	aP = cs
at:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ct&1 != 0 {
		C = 255
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = base.I32_extend16_s(ct)
	if aQ < 0 {
		goto au
	}
	W = aQ >> 5
av:
	if aM < W {
		goto aw
	}
	aR = W
ax:
	cu = W - aR
	if V < cu {
		goto ay
	}
	cv = cu
az:
	cw = 0
	if cw <= V {
		goto aA
	}
	p = cw
aB:
	if aO == 0 {
		goto aC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cx = A & (A >> 31) << 1
	aS = aO + cx
	if aP < 0 {
		goto aD
	}
	B = aP
aE:
	fW = base.B2i32(p < B)
	aT = base.B2i32(B < p) - fW
	if p < B {
		goto aF
	}
	aU = B
aG:
	if aU <= 0 {
		C = aT
		goto e
	}
	if aQ&2 != 0 {
		goto aH
	}
	cy = fU
aI:
	cz = aR<<1 + cy
	if cz == aS {
		C = aT
		goto e
	}
	aV = cz
	cA = aU + 1
	aW = aS
aJ:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if cB == cC {
		goto aK
	}
	C = int32(uint32(cB-cC)>>15) | 1
e:
	cG = base.I32_extend8_s(C)
aL:
	cH = cG
aM:
	if cH != 0 {
		goto aN
	}
	if l3 != 0 {
		cR = aK
		goto o
	}
d:
	fX = 123
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(fX)
	fY = 34
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	cJ = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(b)+356)))
	if cK < cJ {
		goto aO
	}
	cL = cK >> 5
aP:
	f0 = Fn26753(m, b, b+352, cJ, cL)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(f2)
	q = Fn26695(m, f0, b+288, 0, 1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	aX = base.I32_extend16_s(cM)
	if cM&17 != 0 {
		aY = 0
		goto p
	}
	if aX&2 != 0 {
		goto aQ
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = f4
p:
	cN = *(*int32)(unsafe.Add(a, uint32(l6)))
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aX < 0 {
		goto aR
	}
	cO = aX >> 5
aS:
	f6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+20))
	f8 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, cN, aY, cO)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if cP < 0 {
		goto aT
	}
	cQ = cP >> 5
aU:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ga + cQ
	gc = Fn26714(m, b)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
b:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if f < ci {
		goto aV
	}
	bP = f
aW:
	eR = iH + bP<<4
	iI = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(eR)+8)))
	iK = Fn26714(m, b+352)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ao = bP
	ap = 0
	aq = iI + iJ
	goto i
S:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+184)))
	if fm != 0 {
		goto aX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b9 == 0 {
		goto aY
	}
	ca = b9
aZ:
	fr = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	fs = Fn23268(m, ca, at, b, l8)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l8)))
	if fu <= 0 {
		goto a0
	}
a1:
	fD = Fn26714(m, b)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ao = f
	ap = y
	aq = aA
	goto i
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	Fn23539(m, l6, fn, at, bS, l8)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ao = f
	ap = y
	aq = aA
	goto i
aY:
	S = Fn23985(m, O, l8)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = S
	fq = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < fq {
		goto V
	}
	ca = S
	goto aZ
a0:
	cb = *(*int32)(unsafe.Add(a, uint32(l6)))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if T&2 != 0 {
		goto a2
	}
	cc = fv
a3:
	if T&17 != 0 {
		goto a4
	}
	cd = cc
a5:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T < 0 {
		goto a6
	}
	ce = T >> 5
a7:
	fx = *(*int32)(unsafe.Add(a, uint32(cb)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	fz = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, cb, cd, ce)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cf < 0 {
		goto a8
	}
	cg = cf >> 5
a9:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = fB + cg
	goto a1
a2:
	cc = P
	goto a3
a4:
	cd = 0
	goto a5
a6:
	ce = fw
	goto a7
a8:
	cg = fC
	goto a9
ab:
	U = fI
	goto ac
ad:
	ck = aC
	goto ae
af:
	aF = ck
	goto ag
ah:
	cm = U - aF
	if aD < cm {
		goto ba
	}
	cn = cm
bb:
	co = 0
	if co <= aD {
		goto bc
	}
	aG = co
bd:
	if aE&2 != 0 {
		goto be
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cp != 0 {
		aH = aG
		aI = cp
		goto n
	}
	goto ai
ba:
	cn = aD
	goto bb
bc:
	aG = cn
	goto bd
be:
	aH = aG
	aI = l0 + 126
	goto n
o:
	c = l3 + cR*96
	if l2 == 0 {
		goto q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if ge != f {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	iV = *(*float64)(unsafe.Add(a, uint32(l2)+104))
	if base.F64_eq(iV, float64(0)) != 0 {
		goto bf
	}
	gg = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gg)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	gh = Fn23268(m, cS, c, b, l8)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l8)))
	if gj <= 0 {
		goto bg
	}
bh:
	gt = Fn26714(m, b)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto b
aj:
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(aB+42))))
	if aJ < 0 {
		goto d
	}
	if l5 <= aJ {
		goto d
	}
	if l3 != 0 {
		cR = aJ
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l6)))
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+20))
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, cq, 23907830, 4)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = fP + 4
	goto b
al:
	cH = (aL ^ -1) & 1
	goto aM
am:
	V = fQ
	goto an
ao:
	aO = b + 358
	goto ap
aq:
	A = fS
	goto ar
as:
	aP = A
	goto at
au:
	W = fT
	goto av
aw:
	aR = aM
	goto ax
ay:
	cv = V
	goto az
aA:
	p = cv
	goto aB
aC:
	cG = base.I32_extend8_s(base.B2i32(p != 0))
	goto aL
aD:
	fV = Fn26959(m, aS+cx)
	a = m.M
	B = fV
	goto aE
aF:
	aU = p
	goto aG
aH:
	cy = g + 6
	goto aI
aK:
	cD = 2
	cE = 1
	cF = cA - cE
	if cE < cF {
		aV = aV + cD
		cA = cF
		aW = aW + cD
		goto aJ
	}
	C = aT
	goto e
aN:
	cI = aK + 1
	if l5 != cI {
		g = g - -64
		aK = cI
		goto ak
	}
	goto d
aO:
	cL = fZ
	goto aP
aQ:
	aY = q + 6
	goto p
aR:
	cO = f5
	goto aS
aT:
	cQ = gb
	goto aU
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if cZ == 0 {
		goto j
	}
	i = Fn26443(m, cZ, f)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	gw = Fn12170(m, i, 23897672, 23907780, 0)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw != 0 {
		goto j
	}
	gy = Fn12170(m, i, 23897672, 23907636, 0)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		goto r
	}
	gA = Fn12170(m, i, 23897672, 23929584, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA != 0 {
		goto r
	}
	gC = Fn12170(m, i, 23897672, 23937272, 0)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC == 0 {
		goto bi
	}
r:
	gE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(gE)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 24309316
	gF = Fn23268(m, i, c, b+288, l8)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	aZ = b + 288
	c0 = 123
	a0 = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if c1 < a0 {
		goto bj
	}
	Y = c1 >> 5
bk:
	gI = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+4)))
	if c2&2 != 0 {
		goto bl
	}
	a1 = gI
bm:
	gJ = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	c3 = base.I32_extend16_s(c2)
	if c3 < 0 {
		goto bn
	}
	Z = c3 >> 5
bo:
	if a0 < Z {
		goto bp
	}
	a2 = Z
bq:
	c4 = 0
	gK = m.G0
	a3 = gK - 16
	m.G0 = a3
	*(*uint16)(unsafe.Add(a, uint32(a3)+14)) = uint16(c0)
	c5 = Z - a2
	if Y < c5 {
		goto br
	}
	c6 = c5
bs:
	c7 = 0
	if c7 <= Y {
		goto bt
	}
	a4 = c7
bu:
	if a4 <= 0 {
		ab = c4
		goto s
	}
	c8 = a4 << 1
	aa = a1 + a2<<1
bv:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if c0 == gL {
		goto bw
	}
	c9 = 2
	da = c8 - c9
	if da != 0 {
		c8 = da
		aa = aa + c9
		goto bv
	}
	ab = c4
s:
	m.G0 = a3 + 16
	if ab != 0 {
		goto bx
	}
	db = -1
by:
	if db < 0 {
		goto bz
	}
bA:
	gS = Fn23515(m, b, b+288, O, l8)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	do = 0
	Fn23537(m, b, do, do, l3, l4, l5, l6, y, l8)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = Fn23517(m, b)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
bB:
	g5 = Fn26714(m, b+288)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto b
bf:
	Fn23539(m, l6, cS, at, bS, l8)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto b
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(l6)))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if X&2 != 0 {
		goto bC
	}
	cU = gk
bD:
	if X&17 != 0 {
		goto bE
	}
	cV = cU
bF:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X < 0 {
		goto bG
	}
	cW = X >> 5
bH:
	gm = *(*int32)(unsafe.Add(a, uint32(cT)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+20))
	gp = m.T0[gn].(func(*base.Module, int32, int32, int32) int32)(m, cT, cV, cW)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cX < 0 {
		goto bI
	}
	cY = cX >> 5
bJ:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = gr + cY
	goto bh
bC:
	cU = P
	goto bD
bE:
	cV = 0
	goto bF
bG:
	cW = gl
	goto bH
bI:
	cY = gs
	goto bJ
bi:
	Fn23540(m, l6, i, c, l8)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto b
j:
	if uint32(fG-5) < 2 {
		goto bK
	}
	D = 0
bL:
	if D != 0 {
		goto bM
	}
bN:
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(eW) < 6 {
		goto bO
	}
	dw = 0
bP:
	if dw&1 != 0 {
		goto bQ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hp == 0 {
		goto bR
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hs != 3 {
		goto bS
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dH != 0 {
		goto bT
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l8)))
	if hu <= 0 {
		goto bU
	}
bV:
	dI = c + 28
bW:
	j = dI
bX:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bd = base.I32_extend16_s(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if dJ&17 != 0 {
		be = 0
		goto t
	}
	if bd&2 != 0 {
		be = j + 6
		goto t
	}
	hv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	be = hv
t:
	hw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bd < 0 {
		goto bY
	}
	dL = bd >> 5
bZ:
	hx = *(*int32)(unsafe.Add(a, uint32(dK)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+20))
	hz = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, dK, be, dL)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dM = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if dM < 0 {
		goto b0
	}
	dN = dM >> 5
b1:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hB + dN
	goto b
u:
	dp = *(*int32)(unsafe.Add(a, uint32(l6)))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if ag&2 != 0 {
		goto b2
	}
	dq = gX
b3:
	if ag&17 != 0 {
		goto b4
	}
	dr = dq
b5:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ag < 0 {
		goto b6
	}
	ds = ag >> 5
b7:
	gZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+20))
	g1 = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, dp, dr, ds)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if dt < 0 {
		goto b8
	}
	du = dt >> 5
b9:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = g3 + du
	goto bB
bj:
	Y = gH
	goto bk
bl:
	a1 = b + 294
	goto bm
bn:
	Z = gJ
	goto bo
bp:
	a2 = a0
	goto bq
br:
	c6 = Y
	goto bs
bt:
	a4 = c6
	goto bu
bw:
	ab = aa
	goto s
bx:
	db = (ab - a1) >> 1
	goto by
bz:
	a5 = b + 288
	dc = 39
	a6 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if dd < a6 {
		goto ca
	}
	ac = dd >> 5
cb:
	gN = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+4)))
	if de&2 != 0 {
		goto cc
	}
	a7 = gN
cd:
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	df = base.I32_extend16_s(de)
	if df < 0 {
		goto ce
	}
	ad = df >> 5
cf:
	if a6 < ad {
		goto cg
	}
	a8 = ad
ch:
	dg = 0
	gP = m.G0
	a9 = gP - 16
	m.G0 = a9
	*(*uint16)(unsafe.Add(a, uint32(a9)+14)) = uint16(dc)
	dh = ad - a8
	if ac < dh {
		goto ci
	}
	di = dh
cj:
	dj = 0
	if dj <= ac {
		goto ck
	}
	ba = dj
cl:
	if ba <= 0 {
		af = dg
		goto v
	}
	dk = ba << 1
	ae = a7 + a8<<1
cm:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if dc == gQ {
		goto cn
	}
	dl = 2
	dm = dk - dl
	if dm != 0 {
		dk = dm
		ae = ae + dl
		goto cm
	}
	af = dg
v:
	m.G0 = a9 + 16
	if af != 0 {
		goto co
	}
	dn = -1
cp:
	if dn < 0 {
		goto u
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if gR == 1 {
		goto u
	}
	goto bA
ca:
	ac = gM
	goto cb
cc:
	a7 = b + 294
	goto cd
ce:
	ad = gO
	goto cf
cg:
	a8 = a6
	goto ch
ci:
	di = ac
	goto cj
ck:
	ba = di
	goto cl
cn:
	af = ae
	goto v
co:
	dn = (af - a7) >> 1
	goto cp
b2:
	dq = b + 294
	goto b3
b4:
	dr = 0
	goto b5
b6:
	ds = gY
	goto b7
b8:
	du = g4
	goto b9
w:
	aj = x + 3
	if D == 2 {
		goto cq
	}
	switch D - 3 {
	case 0, 2:
		goto cr
	case 1:
		goto cs
	default:
		eS = 5
		goto l
	}
bK:
	D = fF
	goto bL
bM:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if dv == 0 {
		goto w
	}
	g7 = Fn26443(m, dv, f)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 == 0 {
		goto w
	}
	goto bN
bO:
	dw = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(eW<<3) % 64)))
	goto bP
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if dx == 0 {
		goto ct
	}
	dy = dx
cu:
	hb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hb)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	hc = Fn23268(m, dy, c, b, l8)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(l8)))
	if he <= 0 {
		goto cv
	}
cw:
	hn = Fn26714(m, b)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
ct:
	ah = Fn23985(m, O, l8)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ah
	ha = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < ha {
		goto U
	}
	dy = ah
	goto cu
cv:
	dz = *(*int32)(unsafe.Add(a, uint32(l6)))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ai&2 != 0 {
		goto cx
	}
	dA = hf
cy:
	if ai&17 != 0 {
		goto cz
	}
	dB = dA
cA:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai < 0 {
		goto cB
	}
	dC = ai >> 5
cC:
	hh = *(*int32)(unsafe.Add(a, uint32(dz)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+20))
	hj = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, dz, dB, dC)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dD < 0 {
		goto cD
	}
	dE = dD >> 5
cE:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hl + dE
	goto cw
cx:
	dA = P
	goto cy
cz:
	dB = 0
	goto cA
cB:
	dC = hg
	goto cC
cD:
	dE = hm
	goto cE
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if dF != 0 {
		bc = dF
		goto x
	}
	dG = 3
	bb = Fn23063(m, dG, dG, O)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bb
	if bb != 0 {
		bc = bb
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	bc = 0
x:
	Fn23540(m, l6, bc, c, l8)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto b
bS:
	ht = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ht <= 0 {
		goto cF
	}
cG:
	j = c + 28
	goto bX
cF:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto cG
bT:
	dI = dH
	goto bW
bU:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto bV
bY:
	dL = hw
	goto bZ
b0:
	dN = hC
	goto b1
cq:
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(eX) < 6 {
		goto cH
	}
	dO = 0
cI:
	if dO&1 == 0 {
		goto m
	}
	eT = Fn23252(m, c, l8)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+76))
	r = x + 5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+r<<4)+12))
	if r < dQ {
		goto cJ
	}
	bf = r
cK:
	dR = bf + 1
	dS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if dS <= dR {
		t = r
		goto c
	}
	dT = dP + dR<<4
	hE = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hE == 6 {
		t = r
		goto c
	}
	ak = dT
	bg = bf
	bh = r
cL:
	hF = *(*int32)(unsafe.Add(a, uint32(ak)))
	switch hF - 12 {
	case 0:
		goto cM
	case 1:
		goto cN
	default:
		eU = float64(-1.23456789e+08)
	}
cO:
	bQ = eU
cP:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dU = *(*int32)(unsafe.Add(a, uint32(bi+bg<<4+36)))
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	if bj < 0 {
		goto cQ
	}
	dV = bj >> 5
cR:
	if uint32(dV) <= uint32(dU) {
		goto y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bj&2 != 0 {
		goto cS
	}
	dW = hK
cT:
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1+dW))))
	if hL != 60 {
		goto y
	}
	if base.F64_lt(bQ, eT) != 0 {
		goto z
	}
	t = bh
c:
	Fn23541(m, l0, t, 0, l3, l4, l5, l6, l8)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto b
cH:
	dO = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(eX<<3) % 64)))
	goto cI
cJ:
	bf = dQ
	goto cK
cU:
	t = s
	goto c
cN:
	hH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	hI = int32(*(*int16)(unsafe.Add(a, uint32(ak)+10)))
	iW = *(*float64)(unsafe.Add(a, uint32(hH+hI<<3)))
	eU = iW
	goto cO
cM:
	hG = int32(*(*int16)(unsafe.Add(a, uint32(ak)+10)))
	bQ = base.F64_convert_i32_s(hG)
	goto cP
z:
	s = bg + 3
	dX = *(*int32)(unsafe.Add(a, uint32(bi+s<<4)+12))
	if s < dX {
		goto cV
	}
	bk = s
cW:
	dY = bk + 1
	if dS <= dY {
		t = s
		goto c
	}
	dZ = bi + dY<<4
	hM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if hM != 6 {
		ak = dZ
		bg = bk
		bh = s
		goto cL
	}
	goto cU
y:
	if base.F64_le(bQ, eT) == 0 {
		t = bh
		goto c
	}
	goto z
cQ:
	dV = hJ
	goto cR
cS:
	dW = l0 + 126
	goto cT
cV:
	bk = dX
	goto cW
cs:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ic != 3 {
		goto cX
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d5 != 0 {
		goto cY
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ie <= 0 {
		goto cZ
	}
c0:
	d6 = c + 28
c1:
	E = d6
c2:
	bn = 0
	ig = m.G0
	h = ig - 80
	m.G0 = h
	ih = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ih <= bn {
		goto c3
	}
	eQ = bn
c4:
	m.G0 = h + 80
	Fn23541(m, l0, eQ, 0, l3, l4, l5, l6, l8)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto b
cr:
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(eY) < 6 {
		goto c5
	}
	d0 = 0
c6:
	if d0&1 == 0 {
		goto m
	}
	if D == 3 {
		goto c7
	}
	d1 = 268
c8:
	hO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	bl = hO + aj<<4
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if d2&-2 == 12 {
		goto c9
	}
	eV = float64(0)
da:
	ar = eV
db:
	hS = m.G0
	bm = hS - 96
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	d3 = Fn23241(m, b+8)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(hU)
	hV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(hV)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 24309316
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967295
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = ar
	if base.F64_eq(ar, float64(0)) != 0 {
		goto dc
	}
	iY = Fn23252(m, c, l8)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	d4 = Fn23242(m, bm, base.F64_sub(iY, ar))
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = Fn23245(m, d3, d4)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = Fn23248(m, d4)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
dd:
	m.G0 = bm + 96
	iZ = Fn23252(m, c, l8)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = Fn24296(m, d, aj, l0+d1, b, iZ, l8)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	Fn23541(m, l0, h5, b, l3, l4, l5, l6, l8)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = Fn26714(m, b+as)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = Fn23248(m, b+bT)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto b
c5:
	d0 = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(eY<<3) % 64)))
	goto c6
c7:
	d1 = 252
	goto c8
c9:
	if d2 != 12 {
		hQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
		hR = int32(*(*int16)(unsafe.Add(a, uint32(bl)+10)))
		iX = *(*float64)(unsafe.Add(a, uint32(hQ+hR<<3)))
		eV = iX
		goto da
	}
	hP = int32(*(*int16)(unsafe.Add(a, uint32(bl)+10)))
	ar = base.F64_convert_i32_s(hP)
	goto db
dc:
	hW = Fn23245(m, d3, c)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto dd
cX:
	id = *(*int32)(unsafe.Add(a, uint32(l8)))
	if id <= 0 {
		goto de
	}
df:
	E = c + 28
	goto c2
de:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto df
cY:
	d6 = d5
	goto c1
cZ:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto c0
c3:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 23937260
	e = h + 16
	ii = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ii)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	d7 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if d7 == 0 {
		goto dg
	}
	ik = 168
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d7
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ik)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 5
dh:
	il = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = il
	u = l0 + 120
	im = *(*int32)(unsafe.Add(a, uint32(d)+76))
	in = *(*int32)(unsafe.Add(a, uint32(d)+80))
	d8 = im
	al = bn
	bo = aj
di:
	F = d8 + bo<<4
	io = *(*int32)(unsafe.Add(a, uint32(F)))
	if io == 6 {
		bO = al
		goto A
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if d9&1 != 0 {
		goto dj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	iq = *(*int32)(unsafe.Add(a, uint32(E)+16))
	br = base.I32_extend16_s(d9)
	if br&2 != 0 {
		goto dk
	}
	bs = iq
dl:
	ir = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if br < 0 {
		goto dm
	}
	G = br >> 5
dn:
	ea = 0
	if ea < G {
		goto do
	}
	bt = ea
dp:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if eb&1 != 0 {
		I = 255
		goto f
	}
	is = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = base.I32_extend16_s(eb)
	if bu < 0 {
		goto dq
	}
	am = bu >> 5
dr:
	if bp < am {
		goto ds
	}
	ec = am
dt:
	ed = 0
	if ed <= bp {
		goto du
	}
	bv = ed
dv:
	ee = am - bv
	if bq < ee {
		goto dw
	}
	ef = ee
dx:
	eg = 0
	if eg <= bq {
		goto dy
	}
	v = eg
dz:
	if bs == 0 {
		goto dA
	}
	it = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eh = G & (G >> 31) << 1
	bw = bs + eh
	if bt < 0 {
		goto dB
	}
	H = bt
dC:
	iv = base.B2i32(v < H)
	bx = base.B2i32(H < v) - iv
	if v < H {
		goto dD
	}
	by = H
dE:
	if by <= 0 {
		I = bx
		goto f
	}
	if bu&2 != 0 {
		goto dF
	}
	ei = it
dG:
	ej = bv<<1 + ei
	if ej == bw {
		I = bx
		goto f
	}
	bz = ej
	ek = by + 1
	bA = bw
dH:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if el == em {
		goto dI
	}
	I = int32(uint32(el-em)>>15) | 1
f:
	eq = base.I32_extend8_s(I)
dJ:
	er = eq
dK:
	J = bo + 1
	if er == 0 {
		goto dL
	}
	if al == 0 {
		goto dM
	}
	bN = al
dN:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+76))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+J<<4)+12))
	if J < eN {
		goto dO
	}
	eO = J
dP:
	eP = eO + 1
	if eP < in {
		d8 = eM
		al = bN
		bo = eP
		goto di
	}
	bO = bN
A:
	iD = Fn26714(m, e)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	eQ = bO
	goto c4
dg:
	ij = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ij)
	goto dh
dj:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	er = (ip ^ -1) & 1
	goto dK
dk:
	bs = E + 6
	goto dl
dm:
	G = ir
	goto dn
do:
	bt = G
	goto dp
dq:
	am = is
	goto dr
ds:
	ec = bp
	goto dt
du:
	bv = ec
	goto dv
dw:
	ef = bq
	goto dx
dy:
	v = ef
	goto dz
dA:
	eq = base.I32_extend8_s(base.B2i32(v != 0))
	goto dJ
dB:
	iu = Fn26959(m, bw+eh)
	a = m.M
	H = iu
	goto dC
dD:
	by = v
	goto dE
dF:
	ei = l0 + 126
	goto dG
dI:
	en = 2
	eo = 1
	ep = ek - eo
	if eo < ep {
		bz = bz + en
		ek = ep
		bA = bA + en
		goto dH
	}
	I = bx
	goto f
dL:
	bO = J
	goto A
dM:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if es&1 != 0 {
		goto dQ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	ix = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = base.I32_extend16_s(es)
	if bD&2 != 0 {
		goto dR
	}
	bE = ix
dS:
	iy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD < 0 {
		goto dT
	}
	K = bD >> 5
dU:
	et = 0
	if et < K {
		goto dV
	}
	bF = et
dW:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if eu&1 != 0 {
		N = 255
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bG = base.I32_extend16_s(eu)
	if bG < 0 {
		goto dX
	}
	an = bG >> 5
dY:
	if bB < an {
		goto dZ
	}
	ev = an
d0:
	ew = 0
	if ew <= bB {
		goto d1
	}
	bH = ew
d2:
	ex = an - bH
	if bC < ex {
		goto d3
	}
	ey = ex
d4:
	ez = 0
	if ez <= bC {
		goto d5
	}
	w = ez
d6:
	if bE == 0 {
		goto d7
	}
	iA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eA = K & (K >> 31) << 1
	bI = bE + eA
	if bF < 0 {
		goto d8
	}
	L = bF
d9:
	iC = base.B2i32(w < L)
	bJ = base.B2i32(L < w) - iC
	if w < L {
		goto ea
	}
	bK = L
eb:
	if bK <= 0 {
		N = bJ
		goto g
	}
	if bG&2 != 0 {
		goto ec
	}
	eB = iA
ed:
	eC = bH<<1 + eB
	if eC == bI {
		N = bJ
		goto g
	}
	bL = eC
	eD = bK + 1
	bM = bI
ee:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if eE == eF {
		goto ef
	}
	N = int32(uint32(eE-eF)>>15) | 1
g:
	eJ = base.I32_extend8_s(N)
eg:
	eK = eJ
eh:
	if eK != 0 {
		goto ei
	}
	eL = J
ej:
	bN = eL
	goto dN
dQ:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	eK = (iw ^ -1) & 1
	goto eh
dR:
	bE = h + 22
	goto dS
dT:
	K = iy
	goto dU
dV:
	bF = K
	goto dW
dX:
	an = iz
	goto dY
dZ:
	ev = bB
	goto d0
d1:
	bH = ev
	goto d2
d3:
	ey = bC
	goto d4
d5:
	w = ey
	goto d6
d7:
	eJ = base.I32_extend8_s(base.B2i32(w != 0))
	goto eg
d8:
	iB = Fn26959(m, bI+eA)
	a = m.M
	L = iB
	goto d9
ea:
	bK = w
	goto eb
ec:
	eB = l0 + 126
	goto ed
ef:
	eG = 2
	eH = 1
	eI = eD - eH
	if eH < eI {
		bL = bL + eG
		eD = eI
		bM = bM + eG
		goto ee
	}
	N = bJ
	goto g
ei:
	eL = 0
	goto ej
dO:
	eO = eN
	goto dP
aV:
	bP = ci
	goto aW
}
func Fn23541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var as, b, at, au, av, aw, C, D, ax, ay, E, F, f, p, c, q int32
	var G, d, H, g, h, I, az, aA, aB, J, aC, K, L, aD, aE, N int32
	var i, aF, aG, O, P, r, aH, Q, aI, R, S, aJ, aK, aL, aM, aN int32
	var aO, aP, T, U, s, V, aQ, aR, W, aS, X, Y, aT, aU, aV, j int32
	var t, Z, aW, aa, k, aX, ab, u, aY, ac, l, v, ad, aZ, w, ae int32
	var af, ag, x, ah, n, a0, ai, aj, o, ak, a1, a2, a3, a4, e, y int32
	var al, am, a5, a6, a7, z, a8, a9, ba, bb, bc, an, A, ao, bd, B int32
	var be, ap, bf, bg, bh, bi, bj, bk, aq, ar, bl, bm, bn, bo, bp int32
	_, _, _, _, _, _, _, _, _, _ = az, aD, aJ, aO, aU, a2, a9, bb, bh, bl
	as = m.G0
	b = as - 496
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < at {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if au != 1 {
		goto g
	}
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+364)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 24309316
	C = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	D = C + l1<<4
	ax = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	E = l0 + 76
	F = 120
	f = l0 + F
	p = l1
	c = ax + ay
	q = C
c:
	G = 1
	d = p + G
	H = d << 4
	g = q + H
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	switch I - G {
	case 0:
		goto h
	case 1, 3:
		goto i
	default:
		X = d
		Y = c
	case 4:
		goto j
	}
k:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	p = X
	c = Y
	q = aT
	goto c
l:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.T0[bo].(func(*base.Module, int32))(m, i)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 496
	return
g:
	Fn23537(m, l0, l1, l2, l3, l4, l5, l6, 0, l7)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto b
	}
a:
	return
h:
	aU = Fn26753(m, b+360, f, c, h-c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = 0
	t = b + 360
	Z = 123
	aW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+364)))
	if aa < j {
		goto m
	}
	k = aa >> 5
n:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if ab&2 != 0 {
		goto o
	}
	u = aX
p:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ac = base.I32_extend16_s(ab)
	if ac < 0 {
		goto q
	}
	l = ac >> 5
r:
	if j < l {
		goto s
	}
	v = l
t:
	ad = 0
	aZ = m.G0
	w = aZ - 16
	m.G0 = w
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(Z)
	ae = l - v
	if k < ae {
		goto u
	}
	af = ae
v:
	ag = 0
	if ag <= k {
		goto w
	}
	x = ag
x:
	if x <= 0 {
		o = ad
		goto d
	}
	ah = x << 1
	n = u + v<<1
y:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if Z == a0 {
		goto z
	}
	ai = 2
	aj = ah - ai
	if aj != 0 {
		ah = aj
		n = n + ai
		goto y
	}
	o = ad
d:
	m.G0 = w + 16
	if o != 0 {
		goto A
	}
	ak = -1
B:
	if 0 <= ak {
		goto C
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+364)))
	A = base.I32_extend16_s(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l6)))
	if an&17 != 0 {
		B = j
		goto e
	}
	if A&2 != 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	B = bd
e:
	be = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if A < 0 {
		goto E
	}
	ap = A >> 5
F:
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, ao, B, ap)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(b)+364)))
	if aq < 0 {
		goto G
	}
	ar = aq >> 5
H:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bj + ar
I:
	bl = Fn26714(m, b+360)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
j:
	aO = Fn26753(m, b+360, f, c, h-c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	U = *(*int32)(unsafe.Add(a, uint32(T+H)+12))
	if d < U {
		goto J
	}
	s = d
K:
	V = T + s<<4
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(V)+8)))
	W = aQ + aR
	Fn25682(m, f, h, W, b+360)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = s
	Y = W
	goto k
i:
	az = Fn26753(m, b+360, f, c, h-c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if I != 4 {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+184)))
	if aB != 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if N == 0 {
		goto M
	}
	O = N
N:
	P = b + 360
	r = Fn23268(m, O, l2+8, P, l7)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if R < Q {
		goto O
	}
	S = R >> 5
P:
	aJ = Fn26753(m, P, r, Q, S)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	p = d
	c = aL + aM
	q = aN
	goto c
L:
	J = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l2)+124)))
	if K < J {
		goto Q
	}
	L = K >> 5
R:
	aD = Fn26753(m, b+360, l2+F, J, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
Q:
	L = aC
	goto R
M:
	i = Fn23985(m, E, l7)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = i
	aG = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < aG {
		goto l
	}
	O = i
	goto N
O:
	S = aI
	goto P
J:
	s = U
	goto K
m:
	k = aW
	goto n
o:
	u = b + 366
	goto p
q:
	l = aY
	goto r
s:
	v = j
	goto t
u:
	af = k
	goto v
w:
	x = af
	goto x
z:
	o = n
	goto d
A:
	ak = (o - u) >> 1
	goto B
C:
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+300)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 24309316
	a2 = Fn23515(m, b+12, b+296, E, l7)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a4 != 1 {
		goto S
	}
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, b+12, b+360, b+424, l7)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	z = 0
	Fn23537(m, b+12, z, z, l3, l4, l5, l6, z, l7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn23517(m, b+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn26714(m, b+296)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto I
S:
	e = b + 124
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+95)) = y
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if al&1 != 0 {
		goto U
	}
	am = al & 30
V:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	goto T
U:
	am = 2
	goto V
D:
	B = b + 366
	goto e
E:
	ap = be
	goto F
G:
	ar = bk
	goto H
}
func Fn24370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, dn, b, do, br, dp, dq, bs, q, t, dr, ds, dt, du, dv, dw int32
	var dx, dy, bt, dz, l, dA, dB, dC, dD, bu, bv, bw, N, c, ar, as int32
	var f, dE, dF, at, dG, g, bx, by, dH, z, au, av, O, aw, P, ax int32
	var ay, Q, dI, bz, bA, az, bB, n, r, A, w, bC, dJ, aA, dK, bD int32
	var R, dL, dM, bE, bF, dN, aB, S, T, dO, dP, U, dQ, o, bG, dR int32
	var aC, dS, dT, aD, bH, bI, dU, bJ, dV, j, dW, bK, bL, bM, aE, dX int32
	var dY, bN, u, dZ, e, bO, bP, d0, V, aF, bQ, bR, bS, d1, W, aG int32
	var aH, bT, bU, bV, d2, bW, d3, aI, d4, bX, aJ, bY, aK, d5, d6, bZ int32
	var b0, b1, d7, X, aL, aM, b2, d8, aN, d9, b3, b4, h, ea, eb, b5 int32
	var ec, Y, ed, b6, Z, aO, ee, ef, B, s, b7, eg, b8, eh, ei, aP int32
	var b9, C, ca, y, aQ, aa, ej, cb, ek, cc, el, em, cd, aR, ce, aS int32
	var aT, cf, en, cg, ab, ch, aU, eo, ep, ci, aV, ac, eq, aW, cj, er int32
	var D, aX, ck, cl, ad, cm, es, cn, co, aY, aZ, cp, et, cq, eu, ev int32
	var a0, ae, a1, cr, cs, af, ag, E, ct, cu, ew, ah, cv, ex, ey, cw int32
	var ez, a2, cx, cy, cz, a3, eA, eB, cA, eC, cB, eD, F, eE, eF, eG int32
	var eH, eI, cC, v, a4, cD, ai, cE, a5, G, eJ, cF, aj, cG, cH, a6 int32
	var eK, ak, al, cI, H, eL, cJ, cK, eM, eN, eO, cL, eP, eQ, eR, eS int32
	var eT, cM, eU, cN, cO, eV, am, a7, cP, cQ, eW, I, k, cR, cS, cT int32
	var eX, an, a8, a9, cU, cV, ba, cW, cX, cY, bb, cZ, eY, eZ, e0, e1 int32
	var bc, e2, c0, e3, c1, c2, e4, x, c3, c4, e5, e6, e7, e8, c5, bd int32
	var be, bf, c6, c7, c8, bg, c9, bh, e9, bi, bj, da, db, dc, bk, dd int32
	var de, i, fa, ao, J, ap, df, fb, fc, dg, dh, di, fd, dj, fe, K int32
	var dk, ff, bl, L, fg, fh, fi, fj, fk, dl, fl, fm, fn, fo, fp, bm int32
	var bn, bo, fq, dm, aq, bp, fr, fs, ft, fu, d int32
	var bq, fv, fw, fx int64
	_, _, _, _ = eH, eK, eN, eQ
	p = 0
	dn = m.G0
	b = dn - 784
	m.G0 = b
	do = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < do {
		d = b
		goto a
	}
	if l0 != 0 {
		goto O
	}
	if l1 == 0 {
		goto n
	}
	bw = l1
	N = l2
P:
	if uint32(N) <= 7 {
		goto n
	}
	c = bw
	ar = N
	as = base.B2i32(0 <= N)
Q:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= f {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
a:
	m.G0 = d + 784
	return
T:
	c = bv
	ar = l2
	as = 0
	goto Q
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
	goto a
O:
	if 23 < uint32(l2) {
		goto U
	}
	br = 0
V:
	if br == 0 {
		goto W
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if dp != 218 {
		goto o
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if dq != 39 {
		goto o
	}
	bs = l3 + 124
	q = l1 + 4
	t = 0
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(dr) < 20 {
		l = t
		goto c
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ds != 0 {
		l = t
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if dt != 0 {
		l = t
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if du != 85 {
		l = t
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if dv != 67 {
		l = t
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if dw != 111 {
		l = t
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if dx != 108 {
		l = t
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if dy != 5 {
		l = t
		goto c
	}
	bt = 1
	if bs == 0 {
		l = bt
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dz
	l = bt
c:
	if l != 0 {
		goto X
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
U:
	br = l1
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
	goto a
X:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+125)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+126)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+125)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+126)))
	if dA<<4|int32(uint32(dB)>>6) != dC<<4|int32(uint32(dD)>>6) {
		goto Y
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	bv = l1 + bu
	if l2 < 0 {
		goto T
	}
	bw = bv
	N = l2 - bu
	goto P
Y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 28
	d = b
	goto a
Z:
	if 20 <= uint32(f) {
		goto aa
	}
	if uint32(f) < 6 {
		at = 0
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+f<<2-4)))
	at = dF
p:
	if base.B2i32(ar < at)&as != 0 {
		goto ab
	}
	if l0 != 0 {
		goto ac
	}
	g = p
ad:
	bx = -1
	if uint32(f) < 6 {
		goto ae
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == 6 {
		z = by
		au = bx
		av = p
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = by
	au = dH
	av = 1
q:
	O = 0
	aw = au - z
	if aw < 4 {
		n = O
		r = O
		A = p
		w = O
		goto r
	}
	if g == 0 {
		goto af
	}
	P = int32(uint32(aw) >> 2)
	ax = z + c
	ay = z + aw&-4 + c - 4
	Q = O
ag:
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(dI) < 65536 {
		goto ah
	}
	bz = Q + 1
	if P != bz {
		ay = ay - 4
		Q = bz
		goto ag
	}
	az = P
ai:
	bB = P - az
	n = az
	r = bB
	A = ax
	w = ax + bB<<2
r:
	bC = -1
	if av != 0 {
		goto aj
	}
	aA = bC
ak:
	if 8 <= f {
		goto al
	}
	bD = -1
am:
	if 256 <= bD-aA {
		goto an
	}
	R = 0
ao:
	if g == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if dL == dM<<24 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
R:
	if as&base.B2i32(ar < f<<2) == 0 {
		goto Z
	}
	goto S
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	at = dE
	goto p
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = dG
	goto ad
ae:
	z = -1
	au = bx
	av = p
	goto q
af:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ah:
	if Q != 0 {
		az = Q
		goto ai
	}
	bA = 0
	n = bA
	r = P
	A = ax
	w = bA
	goto r
aj:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = dJ
	goto ak
al:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = dK
	goto am
an:
	if r != 0 {
		R = aA + c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
s:
	bE = -1
	if f < 8 {
		aB = bE
		S = bC
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f == 8 {
		aB = bE
		S = bF
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = dN
	S = bF
t:
	T = aB - S
	if 8 <= T {
		goto ap
	}
	if g == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = g
	e = 0
ar:
	bO = -1
	if f < 10 {
		goto as
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if f == 10 {
		V = bP
		aF = bO
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = bP
	aF = d0
u:
	bQ = aF - V
	if 8 <= bQ {
		goto at
	}
au:
	bR = -1
	if f < 12 {
		goto av
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == 12 {
		W = bS
		aG = bR
		aH = p
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = bS
	aG = d1
	aH = 1
v:
	bT = aG - W
	if 4 <= bT {
		goto aw
	}
ax:
	if f < 5 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bU < 0 {
		goto w
	}
	if e != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ap:
	dO = Fn24362(m, l3, l4)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	if dO == 0 {
		d = b
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = g
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = dQ << 24
	o = c + S
	bG = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dR <= bG {
		goto aB
	}
	bN = bG
aC:
	u = bN
e:
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	*(*int32)(unsafe.Add(a, uint32(l3)+144)) = u
	dZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dZ <= 0 {
		e = U
		goto ar
	}
	d = b
	goto a
b:
	return
aB:
	aC = 0
	if base.B2i32(o&3 == aC)&base.B2i32(aC < T) == aC {
		goto aD
	}
	if uint32(T) <= 15 {
		goto aE
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if dS != 1416784178 {
		goto aF
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dT&15 != 1 {
		goto aG
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	bI = aD<<1 + bH<<4 + 16
	if uint32(T) < uint32(bI) {
		goto aH
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+14)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+10)))
	j = Fn25472(m, 56)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	if j == 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 0
	bK = 2
	bL = bH << (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bL - 4
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = dU << 11
	*(*uint16)(unsafe.Add(a, uint32(j)+22)) = uint16(bJ)
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bI
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = o
	bM = o + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	aE = bM + aD<<1
	dX = *(*int32)(unsafe.Add(a, uint32(aE+bJ<<(uint(bK)%32))))
	dY = *(*int32)(unsafe.Add(a, uint32(aE)+512))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dY
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = dX
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	bN = j
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	u = 0
	goto e
aE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aI:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	u = 0
	goto e
as:
	V = -1
	aF = bO
	goto u
at:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = int32(uint32(bQ) >> 3)
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + V
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
av:
	W = -1
	aG = bR
	aH = p
	goto v
aw:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(bT) >> 2)
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + W
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
x:
	if aH != 0 {
		goto aJ
	}
	aI = -1
aK:
	if 14 <= f {
		goto aL
	}
	bX = -1
aM:
	aJ = bX - aI
	if aJ < 4 {
		goto y
	}
	if 19 < uint32(aJ) {
		goto aN
	}
	bY = 0
aO:
	if bY == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = int32(uint32(aJ) >> 2)
	aK = c + aI
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aK
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if d5 != 83887360 {
		goto aQ
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if 1157627903 < uint32(d6) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bW
	goto x
aR:
	bW = bV + bU<<2
	goto z
w:
	if e == 0 {
		goto x
	}
	if g != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bV != 0 {
		goto aR
	}
	goto az
aS:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bW = d2
	goto z
aJ:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aI = d3
	goto aK
y:
	bZ = -1
	b0 = 0
	if f < 14 {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if f == 14 {
		X = b1
		aL = bZ
		aM = b0
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	X = b1
	aL = d7
	aM = 1
A:
	b2 = aL - X
	if 2 <= b2 {
		goto aU
	}
aV:
	if aM != 0 {
		goto aW
	}
	aN = -1
aX:
	if 16 <= f {
		goto aY
	}
	b3 = -1
aZ:
	b4 = b3 - aN
	if 2 <= b4 {
		goto a0
	}
	if e == 0 {
		I = p
		k = b
		goto h
	}
	if g == 0 {
		goto aA
	}
	eT = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eT
a1:
	cM = base.B2i32(g != 0)
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 0
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if eU<<16 != 131072 {
		I = cM
		k = b
		goto h
	}
	cN = -1
	if f < 16 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if f == 16 {
		am = cO
		a7 = cN
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	am = cO
	a7 = eV
B:
	cP = a7 - am
	if 2 <= cP {
		goto a3
	}
	if g == 0 {
		goto a4
	}
	fv = *(*int64)(unsafe.Add(a, uint32(g)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = fv
	I = 1
	k = b
h:
	cR = -1
	cS = 0
	if f < 17 {
		goto a5
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if f == 17 {
		an = cT
		a8 = cR
		a9 = cS
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	an = cT
	a8 = eX
	a9 = 1
C:
	cU = a8 - an
	if 2 <= cU {
		goto a6
	}
	if I == 0 {
		goto D
	}
	fw = *(*int64)(unsafe.Add(a, uint32(g)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(g)+68))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = fx
D:
	if a9 != 0 {
		goto a7
	}
	bc = -1
a8:
	if 19 <= f {
		goto a9
	}
	c0 = -1
ba:
	if 256 <= c0-bc {
		goto bb
	}
	if e == 0 {
		goto E
	}
	if g != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
aL:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bX = d4
	goto aM
aN:
	bY = e
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aT:
	X = -1
	aL = bZ
	aM = b0
	goto A
aU:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+40)) = int32(uint32(b2) >> 1)
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + X
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aN = d8
	goto aX
aY:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b3 = d9
	goto aZ
a0:
	if e == 0 {
		goto bd
	}
	if g == 0 {
		goto be
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+48))
	b5 = Fn26612(m, eb)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+148)) = b5
	if b5 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	d = b
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
F:
	D = c + aN
	aX = int32(uint32(b4) >> 1)
	ck = 0
	if b == ck {
		aZ = ck
		goto G
	}
	if D == 0 {
		goto i
	}
	if aX == 0 {
		goto i
	}
	cl = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	ad = cl & 65535
	if cl < 0 {
		goto bf
	}
	if uint32(aX) <= uint32(ad) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	cn = ad
	co = D + 2
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	aZ = 1
G:
	if aZ == 0 {
		goto bh
	}
	if b != 0 {
		goto bi
	}
	a0 = 0
bj:
	if 0 < a0 {
		goto bk
	}
bl:
	v = 65536
	a4 = 55296
bm:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ai = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cE <= v {
		goto bn
	}
	cJ = cE
bo:
	cK = base.B2i32(v+1023 < cJ)
bp:
	if cK == 0 {
		goto bq
	}
br:
	cL = a4 + 1
	if cL != 56320 {
		v = v + 1024
		a4 = cL
		goto bm
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eQ = Fn26648(m, eP)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eS
	goto a1
bs:
	Y = 0
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = Y
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 52
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(h))) = 24309032
	ed = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < ed {
		goto bt
	}
	Z = int32(*(*int16)(unsafe.Add(a, _consts[127])))
	aO = 0
	ee = base.B2i32(aO <= Z)
	if ee == aO {
		goto bu
	}
	B = Z
bv:
	s = B & 65535
	b7 = Z&32767 - s
	eg = base.I32_div_s(b7, int32(2))
	b8 = eg + s
	eh = Fn26598(m, h, b8+1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	if eh != 0 {
		goto bw
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+148)) = h
	er = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < er {
		d = b
		goto a
	}
	goto F
be:
	h = Fn25472(m, 152)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	if h != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l3)+148)) = 0
	d = b
	goto a
bt:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 1114112
	goto H
bu:
	ef = int32(*(*uint16)(unsafe.Add(a, _consts[128])))
	B = ef
	goto bv
bw:
	if aO <= Z {
		goto bx
	}
	aP = 2
by:
	b9 = aP<<1 + 23930688
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&65535 == 0 {
		goto I
	}
	ca = s & 3
	if 4 <= uint32(B&65535) {
		goto bz
	}
	aR = Y
bA:
	ce = 1
	aS = aP<<(uint(ce)%32) + aR<<(uint(ce)%32) + 23930688
	aT = C + aR<<2
	cf = ca
bB:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	*(*int32)(unsafe.Add(a, uint32(aT))) = en
	cg = cf - 1
	if cg != 0 {
		aS = aS + 2
		aT = aT + 4
		cf = cg
		goto bB
	}
I:
	if 2 <= b7 {
		goto bC
	}
	if B&65535 != 0 {
		ac = s
		goto J
	}
	aW = 0
bD:
	*(*int32)(unsafe.Add(a, uint32(C+aW<<2))) = 1114112
	cj = aW + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cj
	goto H
bx:
	aP = 1
	goto by
bz:
	y = C
	aQ = p
bF:
	aa = b9 + aQ
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(y))) = ej
	cb = 4
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aa+2))))
	*(*int32)(unsafe.Add(a, uint32(y+cb))) = ek
	cc = 8
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cb))))
	*(*int32)(unsafe.Add(a, uint32(y+cc))) = el
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aa+6))))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = em
	cd = aQ + cc
	if s<<1&131064 != cd {
		y = y + 16
		aQ = cd
		goto bF
	}
	if ca == 0 {
		goto I
	}
	aR = s & 65532
	goto bA
J:
	eq = *(*int32)(unsafe.Add(a, uint32(C+ac<<2-4)))
	if eq == 1114112 {
		cj = ac
		goto bE
	}
	aW = ac
	goto bD
bC:
	ab = b9 + s<<1
	ch = s
	aU = C + s<<2
bG:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(ab+2))))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(aU))) = eo | ep<<16
	ci = 4
	aV = ch + 1
	if aV < b8 {
		ab = ab + ci
		ch = aV
		aU = aU + ci
		goto bG
	}
	ac = aV
	goto J
i:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = aY
	goto G
bf:
	cm = ad & 32767
	if uint32(aX) < uint32(cm+2) {
		goto i
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	cn = cm
	co = D + 4
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cq = 2
	eu = base.I32_div_s(et-cp, cq)
	ev = base.I32_div_s(cp+eu+1, cq)
	a0 = ev
	goto bj
bk:
	ae = 0
bH:
	a1 = b + 780
	cr = b + 776
	if b == 0 {
		goto f
	}
	if ae < 0 {
		goto f
	}
	if a1 == 0 {
		goto f
	}
	if cr == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = ae << 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag < E {
		goto bI
	}
	a2 = (ag - E) << 1
	cx = cs - E
	if cx <= a2 {
		goto f
	}
	cy = 1
	cz = af + E<<(uint(cy)%32)
	a3 = cz + a2<<(uint(cy)%32)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eA<<16 | eB
	cA = a2 + 2
	if cx <= cA {
		F = 1114111
		goto j
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+6)))
	cB = 1
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cz+cA<<(uint(cB)%32)))))
	F = eC | eD<<16 - cB
j:
	*(*int32)(unsafe.Add(a, uint32(cr))) = F
f:
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+780))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+776))
	eH = Fn26597(m, eE, eF, eG)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	cC = ae + 1
	if a0 != cC {
		ae = cC
		goto bH
	}
	goto bl
bI:
	ct = 1
	cu = af + ag<<(uint(ct)%32)
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ew
	ah = ag | ct
	if uint32(ah) < uint32(E) {
		goto bJ
	}
	if cs <= ah {
		F = 1114111
		goto j
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+4)))
	cw = 1
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(af+ah<<(uint(cw)%32)))))
	F = ey | ez<<16 - cw
	goto j
bJ:
	cv = 1
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(af+ah<<(uint(cv)%32)))))
	F = ex - cv
	goto j
bn:
	a5 = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	G = a5 - 1
	if a5 < 2 {
		H = G
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ai+a5<<2-8)))
	if eJ <= v {
		H = G
		goto k
	}
	cF = int32(uint32(G) >> 1)
	if cF == 0 {
		H = G
		goto k
	}
	aj = cF
	cG = 0
	cH = G
bK:
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+aj<<2)))
	eK = base.B2i32(v < a6)
	if v < a6 {
		goto bL
	}
	ak = aj
bM:
	if v < a6 {
		goto bN
	}
	al = cH
bO:
	cI = int32(uint32(ak+al) >> 1)
	if ak != cI {
		aj = cI
		cG = ak
		cH = al
		goto bK
	}
	H = al
k:
	if H&1 != 0 {
		cK = 0
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ai+H<<2)))
	cJ = eL
	goto bo
bL:
	ak = cG
	goto bM
bN:
	al = aj
	goto bO
bq:
	eM = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eN = Fn26600(m, eM, a4)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	goto br
a2:
	am = -1
	a7 = cN
	goto B
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = int32(uint32(cP) >> 1)
	cQ = c + am
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cQ
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+1)))
	if eW<<8 == 512 {
		I = cM
		k = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
a4:
	I = 0
	k = b
	goto h
a5:
	an = -1
	a8 = cR
	a9 = cS
	goto C
a6:
	if e == 0 {
		goto bP
	}
	cV = c + an
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ba
	cW = int32(uint32(cU)>>1) - ba
	cX = cW - 17
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cX
	if uint32(cW-274) <= 4294967041 {
		goto bQ
	}
	cY = cV + 2
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cY
	bb = cY + ba<<1
	cZ = bb + 32
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cZ
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+32)))
	if eY != 0 {
		goto K
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+34)))
	if eZ != 768 {
		goto K
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+cX<<1-2))))
	if e0 == 65280 {
		goto D
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
a7:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bc = e1
	goto a8
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c3 = Fn24366(m, e4, x, k)
	a = m.M
	c4 = c2 & 65535
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if c4 != e5 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if e6 == 0 {
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if r != e7 {
		goto g
	}
	if r != 0 {
		goto bR
	}
bS:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if c3 != e9 {
		goto g
	}
	if c3 < 0 {
		d = k
		goto a
	}
	bi = k
	bj = x + 56
	da = 768
bT:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if db == dc {
		goto bU
	}
	de = db - dc
bV:
	if de == 0 {
		d = k
		goto a
	}
g:
	i = Fn24372(m, l3+20)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto b
	}
	if i == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c4
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	J = int32(uint32(c2)>>4)&7 | 4096
	ap = 0
	if J < ap {
		K = ap
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if J < df {
		goto bX
	}
	if J&2147483640 != 4096 {
		K = ap
		goto l
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	dg = 1
	dh = fc + df<<(uint(dg)%32) + J<<(uint(dg)%32) + -8192
bY:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	if di == 0 {
		K = ap
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	dj = 1
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(fd+di<<(uint(dj)%32))+2)))
	K = fe<<16 - dj
l:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	if K == 0 {
		goto bZ
	}
	if r != 0 {
		goto b0
	}
b1:
	ft = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fu = Fn24366(m, ft, i, i+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = fu
	d = k
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = c1
	goto E
b2:
	c1 = c + bc
	goto L
a9:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c0 = e2
	goto ba
bb:
	if e != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
bc:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c1 = e3
	goto L
bR:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+40))
	c5 = r << 2
	bd = 0
	if c5 == bd {
		bh = bd
		goto M
	}
	be = A
	bf = e8
	c6 = c5
b3:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if c7 == c8 {
		goto b4
	}
	bh = c7 - c8
M:
	if bh != 0 {
		goto g
	}
	goto bS
b4:
	bg = 1
	c9 = c6 - bg
	if c9 != 0 {
		be = be + bg
		bf = bf + bg
		c6 = c9
		goto b3
	}
	bh = bd
	goto M
bU:
	bk = 1
	dd = da - bk
	if dd != 0 {
		bi = bi + bk
		bj = bj + bk
		da = dd
		goto bT
	}
	de = 0
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	d = k
	goto a
bX:
	fb = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	dh = fb + J<<1
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
b0:
	dk = 0
	ff = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ff <= dk {
		goto b5
	}
m:
	goto b1
d:
	Fn24352(m, i, g, A, r, l4)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	goto m
b5:
	if R == 0 {
		goto d
	}
	if n == 0 {
		goto b6
	}
	if n < 2 {
		goto d
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if fl != 0 {
		goto d
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<2-4))))
	if fm == 0 {
		goto d
	}
b7:
	fn = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if fn != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = R
	bm = 0
	if n <= bm {
		aq = bm
		goto N
	}
	bn = w
	bo = bm
ca:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+2)))
	if fq != 0 {
		aq = bo
		goto N
	}
	dm = bo + 1
	if n != dm {
		bn = bn + 4
		bo = dm
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 0
	goto m
b6:
	bl = dk
cc:
	L = bl + R
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if fg == 0 {
		goto d
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if fh == 0 {
		goto d
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	if fi == 0 {
		goto d
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(L+4))))
	if fj == 0 {
		goto d
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(L+5))))
	if fk == 0 {
		goto d
	}
	dl = bl + 5
	if dl != 255 {
		bl = dl
		goto cc
	}
	goto b7
b8:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+40))
	Fn25474(m, fo)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 0
	goto b9
N:
	if aq == n {
		goto cb
	}
	bp = 2
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w + aq<<(uint(bp)%32)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<(uint(bp)%32)-bp))))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = n - aq
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = fr << 16
	goto m
}
func Fn27466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, pc, A, iV, pd, pe, pf, iW, bd, iX, aw, ax, ay, be, iY, pg int32
	var bf, bg, iZ, i0, ap, i1, ph, J, az, bh, aA, i2, aB, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, aC, aD, jb, jc, aE, jd, je, jf, jg, jh, ji int32
	var jj, bi, jk, B, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, jA, bj, C, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, aF, aG, bk, jS, aH, jT, jU, jV, jW int32
	var jX, jY, jZ, bl, bm, pi, K, aI, bn, aJ, j0, aK, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, aL, aM, j9, ka, aN, kb, kc, kd, ke, kf, kg, kh int32
	var bo, ki, D, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, bp, E, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, aO, aP, bq, kQ, aQ, kR, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, pj, aq, br, ar, bs, bt, am, k0, aR, k1, bu, k2 int32
	var aS, pk, k3, as, k4, N, at, bv, k5, aT, pl, aU, pm, pn, k6, po int32
	var pp, k7, k8, k9, la, an, pq, aV, aW, lb, lc, aX, pr, L, ld, aY int32
	var bw, aZ, le, a0, lf, lg, lh, li, lj, lk, ll, lm, a1, a2, ln, lo int32
	var a3, lp, lq, lr, ls, lt, lu, lv, bx, lw, F, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, by, G, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, a4, a5 int32
	var bz, l6, a6, l7, l8, l9, ma, mb, mc, md, a7, a8, me, mf, a9, mg int32
	var mh, mi, mj, mk, ml, mm, bA, H, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, mw, mx, my, mz, mA, mB, mC, bB, I, mD, mE, mF, mG, mH, mI int32
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, ba, au, bb, mU, mV int32
	var mW, mX, mY, mZ, m0, bC, m1, m2 int32
	var ps, pt, pu, bD, m3, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF int64
	var pG, pH, pI, pJ, pK, bE, m4, b, j, k, bF, pL, O, bG, m5, bH int64
	var P, bI, bJ, Q, bK, bL, m6, bM, pM, bN, m7, bO, bP, bQ, bR, bS int64
	var bT, bU, m8, bV, pN, bW, m9, bX, bY, bZ, b0, b1, b2, na, b3, pO int64
	var b4, nb, b5, b6, b7, b8, b9, ca, cb, nc, cc, nd, cd, ce, cf, cg int64
	var ch, ci, cj, ne, ck, nf, cl, cm, cn, co, cp, cq, ng, cr, nh, cs int64
	var ct, cu, cv, cw, ni, cx, nj, cy, nk, c, l, n, cz, pP, R, cA int64
	var nl, cB, S, cC, cD, T, cE, cF, nm, cG, pQ, cH, nn, cI, cJ, cK int64
	var cL, cM, cN, cO, no, cP, pR, cQ, np, cR, cS, cT, cU, cV, cW, nq int64
	var cX, pS, cY, nr, cZ, c0, c1, c2, c3, c4, c5, ns, c6, nt, c7, c8 int64
	var c9, da, db, dc, dd, nu, de, nv, df, dg, dh, di, dj, dk, nw, dl int64
	var nx, dm, dn, do, dp, dq, ny, dr, nz, pT, pU, pV, pW, pX, pY, pZ int64
	var p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf int64
	var qg, ds, nA, d, o, p, dt, qh, U, du, nB, dv, V, dw, dx, W int64
	var dy, dz, nC, dA, qi, dB, nD, dC, dD, dE, dF, dG, dH, dI, nE, dJ int64
	var qj, dK, nF, dL, dM, dN, dO, dP, dQ, nG, dR, qk, dS, nH, dT, dU int64
	var dV, dW, dX, dY, dZ, nI, d0, nJ, d1, d2, d3, d4, d5, d6, d7, nK int64
	var d8, nL, d9, ea, eb, ec, ed, ee, nM, ef, nN, eg, eh, ei, ej, ek int64
	var nO, el, nP, em, nQ, e, q, r, en, ql, X, eo, nR, ep, Y, eq int64
	var er, Z, es, et, nS, eu, qm, ev, nT, ew, ex, ey, ez, eA, eB, eC int64
	var nU, eD, qn, eE, nV, eF, eG, eH, eI, eJ, eK, nW, eL, qo, eM, nX int64
	var eN, eO, eP, eQ, eR, eS, eT, nY, eU, nZ, eV, eW, eX, eY, eZ, e0 int64
	var e1, n0, e2, n1, e3, e4, e5, e6, e7, e8, n2, e9, n3, fa, fb, fc int64
	var fd, fe, n4, ff, n5, qp, qq, qr, qs, qt, qu, qv, qw, n6, qx, fg int64
	var n7, bc, av, n8, n9, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI int64
	var qJ, qK, qL, qM, qN, qO, fh, oa, f, s, t, fi, qP, aa, fj, ob int64
	var fk, ab, fl, fm, ac, fn, fo, oc, fp, qQ, fq, od, fr, fs, ft, fu int64
	var fv, fw, fx, oe, fy, qR, fz, of, fA, fB, fC, fD, fE, fF, og, fG int64
	var qS, fH, oh, fI, fJ, fK, fL, fM, fN, fO, oi, fP, oj, fQ, fR, fS int64
	var fT, fU, fV, fW, ok, fX, ol, fY, fZ, f0, f1, f2, f3, om, f4, on int64
	var f5, f6, f7, f8, f9, oo, ga, op, gb, oq, g, u, v, gc, qT, ad int64
	var gd, or, ge, ae, gf, gg, af, gh, gi, os, gj, qU, gk, ot, gl, gm int64
	var gn, gp, gq, gr, gs, ou, gt, qV, gu, ov, gv, gw, gx, gy, gz, gA int64
	var ow, gB, qW, gC, ox, gD, gE, gF, gG, gH, gI, gJ, oy, gK, oz, gL int64
	var gM, gN, gO, gP, gQ, gR, oA, gS, oB, gT, gU, gV, gW, gX, gY, oC int64
	var gZ, oD, g0, g1, g2, g3, g4, oE, g5, oF, qX, qY, qZ, q0, q1, q2 int64
	var q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, g6, oG, h, w, x, g7 int64
	var rd, ag, g8, oH, g9, ah, ha, hb, ai, hc, hd, oI, he, re, hf, oJ int64
	var hg, hh, hi, hj, hk, hl, hm, oK, hn, rf, ho, oL, hp, hq, hr, hs int64
	var ht, hu, oM, hv, rg, hw, oN, hx, hy, hz, hA, hB, hC, hD, oO, hE int64
	var oP, hF, hG, hH, hI, hJ, hK, hL, oQ, hM, oR, hN, hO, hP, hQ, hR int64
	var hS, oS, hT, oT, hU, hV, hW, hX, hY, oU, hZ, oV, h0, oW, i, y int64
	var z, h1, rh, aj, h2, oX, h3, ak, h4, h5, al, h6, h7, oY, h8, ri int64
	var h9, oZ, ia, ib, ic, id, ie, ig, ih, o0, ii, rj, ij, o1, ik, il int64
	var im, in, io, ip, o2, iq, rk, ir, o3, is, it, iu, iv, iw, ix, iy int64
	var o4, iz, o5, iA, iB, iC, iD, iE, iF, iG, o6, iH, o7, iI, iJ, iK int64
	var iL, iM, iN, o8, iO, o9, iP, iQ, iR, iS, iT, pa, iU, pb, rl, rm int64
	var rn, ro, rp, rq, rr, rs int64
	ao = 0
	pc = m.G0
	A = pc - 4096
	m.G0 = A
	if l0 == ao {
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if iV != 2 {
		goto f
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	iX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iX != 0 {
		goto c
	}
	if 2 <= uint32(bd&255) {
		goto c
	}
	aw = bd
	ax = iW
	ay = 0
g:
	be = 0
	base.MemoryFill(m, A+3072, be, int32(1024))
	base.MemoryFill(m, A+2104, be, int32(968))
	*(*int64)(unsafe.Add(a, uint32(A)+2048)) = base.I64_extend_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(A)+2064)) = base.I64_extend_i32_u(aw) & 255
	*(*int64)(unsafe.Add(a, uint32(A)+2088)) = base.I64_extend_i32_u(iV)
	ps = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(A)+2056)) = ps
	pt = int64(*(*uint32)(unsafe.Add(a, uint32(l0+16))))
	*(*int64)(unsafe.Add(a, uint32(A)+2072)) = pt
	pu = int64(*(*uint32)(unsafe.Add(a, uint32(l0+8))))
	*(*int64)(unsafe.Add(a, uint32(A)+2080)) = pu
	iY = l0 + 20
	pg = *(*int32)(unsafe.Add(a, uint32(iY)))
	if pg == be {
		aq = ao
		br = aw
		ar = ay
		bs = ax
		bt = ao
		goto d
	}
	bf = ax
	bD = 0
	bg = ao
h:
	iZ = bg & 127
	if iZ == 0 {
		goto i
	}
	n6 = bD
j:
	qx = *(*int64)(unsafe.Add(a, uint32(A+1024+iZ<<3)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = qx
	kY = bg + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	if uint32(kY) < uint32(kZ) {
		bf = bf + 8
		bD = n6
		bg = kY
		goto h
	}
	aq = kZ
	br = aw
	ar = ay
	bs = ax
	bt = ao
d:
	am = br & 255
	k0 = ar | am
	if k0 != 0 {
		goto k
	}
	aR = 2
l:
	if uint32(aq) <= uint32(aR) {
		goto b
	}
	k1 = l0 + 24
	bu = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = aR + bu*k2 + aq*am
	pk = base.I32_rem_u_s(aS, bu)
	if pk != 0 {
		goto m
	}
	k3 = bu - 1
n:
	fg = base.I64_extend_i32_u(k2)
	as = aq
	k4 = k3 + aS
	N = aR
	at = aS
	bv = aS << 10
o:
	k5 = 1
	aT = *(*int32)(unsafe.Add(a, uint32(k1)))
	pl = base.I32_rem_u_s(at, aT)
	if pl == k5 {
		goto p
	}
	aU = k4
q:
	if bt != 0 {
		goto r
	}
	k6 = bs + N<<3
s:
	n7 = *(*int64)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N
	po = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	pp = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(n7)>>32)), po)
	if k0 == 0 {
		goto t
	}
	bc = base.I64_extend_i32_u(pp)
u:
	if ar == 0 {
		goto v
	}
	if bc == fg {
		goto w
	}
	if N != 0 {
		goto x
	}
	k8 = -1
y:
	k9 = k8 - as
z:
	la = k9 + aT
	if am == 3 {
		an = la
		av = 0
		goto a
	}
	an = la
	av = base.I64_extend_i32_u(as * (am + 1))
a:
	pq = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(pq+4)))
	aW = 10
	n8 = n7 & 4294967295
	n9 = 32
	qy = base.I64_rem_u_s(av+base.I64_extend_i32_u(an-1)-int64(uint64(base.I64_extend_i32_u(an)*int64(uint64(n8*n8)>>(uint(n9)%64)))>>(uint(n9)%64)), base.I64_extend_i32_u(aT))
	lb = aV + aT*base.I32_wrap_i64(bc)<<(uint(aW)%32) + base.I32_wrap_i64(qy)<<(uint(aW)%32)
	lc = aV + aU<<(uint(aW)%32)
	aX = aV + at<<(uint(aW)%32)
	if ar != 0 {
		goto A
	}
	base.MemoryCopy(m, A+3072, lb, int32(1024))
	a7 = -1024
B:
	a8 = A + 3072 + a7
	me = 1024
	mf = a8 + me
	q5 = *(*int64)(unsafe.Add(a, uint32(mf)))
	a9 = a7 + lc
	q6 = *(*int64)(unsafe.Add(a, uint32(a9+me)))
	*(*int64)(unsafe.Add(a, uint32(mf))) = q5 ^ q6
	mg = 1032
	mh = a8 + mg
	q7 = *(*int64)(unsafe.Add(a, uint32(mh)))
	q8 = *(*int64)(unsafe.Add(a, uint32(a9+mg)))
	*(*int64)(unsafe.Add(a, uint32(mh))) = q7 ^ q8
	mi = 1040
	mj = a8 + mi
	q9 = *(*int64)(unsafe.Add(a, uint32(mj)))
	ra = *(*int64)(unsafe.Add(a, uint32(a9+mi)))
	*(*int64)(unsafe.Add(a, uint32(mj))) = q9 ^ ra
	mk = 1048
	ml = a8 + mk
	rb = *(*int64)(unsafe.Add(a, uint32(ml)))
	rc = *(*int64)(unsafe.Add(a, uint32(a9+mk)))
	*(*int64)(unsafe.Add(a, uint32(ml))) = rb ^ rc
	mm = a7 + 32
	if mm != 0 {
		a7 = mm
		goto B
	}
	base.MemoryCopy(m, A+2048, A+3072, int32(1024))
	bA = 0
C:
	H = A + 3072 + bA
	mn = H + 56
	g6 = *(*int64)(unsafe.Add(a, uint32(mn)))
	mo = H + 24
	oG = *(*int64)(unsafe.Add(a, uint32(mo)))
	h = 1
	w = 8589934590
	x = 4294967295
	g7 = g6 + oG + oG<<(uint(h)%64)&w*(g6&x)
	mp = H + 120
	rd = *(*int64)(unsafe.Add(a, uint32(mp)))
	ag = 32
	g8 = base.I64_rotl(g7^rd, ag)
	mq = H + 88
	oH = *(*int64)(unsafe.Add(a, uint32(mq)))
	g9 = g8 + oH + g8&x*(oH<<(uint(h)%64)&w)
	ah = 40
	ha = base.I64_rotl(g9^g6, ah)
	hb = ha + g7 + ha&x*(g7<<(uint(h)%64)&w)
	ai = 48
	hc = base.I64_rotl(hb^g8, ai)
	mr = H + 40
	hd = *(*int64)(unsafe.Add(a, uint32(mr)))
	ms = H + 8
	oI = *(*int64)(unsafe.Add(a, uint32(ms)))
	he = hd + oI + oI<<(uint(h)%64)&w*(hd&x)
	mt = H + 104
	re = *(*int64)(unsafe.Add(a, uint32(mt)))
	hf = base.I64_rotl(he^re, ag)
	mu = H + 72
	oJ = *(*int64)(unsafe.Add(a, uint32(mu)))
	hg = hf + oJ + hf&x*(oJ<<(uint(h)%64)&w)
	hh = base.I64_rotl(hg^hd, ah)
	hi = hh + he + hh&x*(he<<(uint(h)%64)&w)
	hj = base.I64_rotl(hi^hf, ai)
	hk = hj + hg + hj&x*(hg<<(uint(h)%64)&w)
	hl = base.I64_rotl(hk^hh, h)
	mv = H + 32
	hm = *(*int64)(unsafe.Add(a, uint32(mv)))
	oK = *(*int64)(unsafe.Add(a, uint32(H)))
	hn = hm + oK + oK<<(uint(h)%64)&w*(hm&x)
	mw = H + 96
	rf = *(*int64)(unsafe.Add(a, uint32(mw)))
	ho = base.I64_rotl(hn^rf, ag)
	mx = H - -64
	oL = *(*int64)(unsafe.Add(a, uint32(mx)))
	hp = ho + oL + ho&x*(oL<<(uint(h)%64)&w)
	hq = base.I64_rotl(hp^hm, ah)
	hr = hq + hn + hq&x*(hn<<(uint(h)%64)&w)
	hs = hl + hr + hl&x*(hr<<(uint(h)%64)&w)
	ht = base.I64_rotl(hc^hs, ag)
	my = H + 48
	hu = *(*int64)(unsafe.Add(a, uint32(my)))
	mz = H + 16
	oM = *(*int64)(unsafe.Add(a, uint32(mz)))
	hv = hu + oM + oM<<(uint(h)%64)&w*(hu&x)
	mA = H + 112
	rg = *(*int64)(unsafe.Add(a, uint32(mA)))
	hw = base.I64_rotl(hv^rg, ag)
	mB = H + 80
	oN = *(*int64)(unsafe.Add(a, uint32(mB)))
	hx = hw + oN + hw&x*(oN<<(uint(h)%64)&w)
	hy = base.I64_rotl(hx^hu, ah)
	hz = hy + hv + hy&x*(hv<<(uint(h)%64)&w)
	hA = base.I64_rotl(hz^hw, ai)
	hB = hA + hx + hA&x*(hx<<(uint(h)%64)&w)
	hC = ht + hB + ht&x*(hB<<(uint(h)%64)&w)
	hD = base.I64_rotl(hC^hl, ah)
	oO = hD + hs + hD&x*(hs<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(H))) = oO
	hE = base.I64_rotl(oO^ht, ai)
	*(*int64)(unsafe.Add(a, uint32(mp))) = hE
	oP = hE + hC + hE&x*(hC<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mB))) = oP
	*(*int64)(unsafe.Add(a, uint32(mr))) = base.I64_rotl(hD^oP, h)
	hF = base.I64_rotl(hB^hy, h)
	hG = hF + hi + hF&x*(hi<<(uint(h)%64)&w)
	hH = base.I64_rotl(hr^ho, ai)
	hI = base.I64_rotl(hG^hH, ag)
	hJ = hc + g9 + hc&x*(g9<<(uint(h)%64)&w)
	hK = hI + hJ + hI&x*(hJ<<(uint(h)%64)&w)
	hL = base.I64_rotl(hK^hF, ah)
	oQ = hL + hG + hL&x*(hG<<(uint(h)%64)&w)
	hM = base.I64_rotl(oQ^hI, ai)
	*(*int64)(unsafe.Add(a, uint32(mw))) = hM
	*(*int64)(unsafe.Add(a, uint32(ms))) = oQ
	oR = hM + hK + hM&x*(hK<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mq))) = oR
	*(*int64)(unsafe.Add(a, uint32(my))) = base.I64_rotl(hL^oR, h)
	hN = base.I64_rotl(ha^hJ, h)
	hO = hN + hz + hN&x*(hz<<(uint(h)%64)&w)
	hP = base.I64_rotl(hO^hj, ag)
	hQ = hH + hp + hH&x*(hp<<(uint(h)%64)&w)
	hR = hP + hQ + hP&x*(hQ<<(uint(h)%64)&w)
	hS = base.I64_rotl(hR^hN, ah)
	oS = hS + hO + hS&x*(hO<<(uint(h)%64)&w)
	hT = base.I64_rotl(oS^hP, ai)
	*(*int64)(unsafe.Add(a, uint32(mt))) = hT
	*(*int64)(unsafe.Add(a, uint32(mz))) = oS
	oT = hT + hR + hT&x*(hR<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mx))) = oT
	*(*int64)(unsafe.Add(a, uint32(mn))) = base.I64_rotl(hS^oT, h)
	hU = base.I64_rotl(hQ^hq, h)
	hV = hb + hU + hb<<(uint(h)%64)&w*(hU&x)
	hW = base.I64_rotl(hV^hA, ag)
	hX = hW + hk + hW&x*(hk<<(uint(h)%64)&w)
	hY = base.I64_rotl(hX^hU, ah)
	oU = hY + hV + hY&x*(hV<<(uint(h)%64)&w)
	hZ = base.I64_rotl(oU^hW, ai)
	*(*int64)(unsafe.Add(a, uint32(mA))) = hZ
	*(*int64)(unsafe.Add(a, uint32(mo))) = oU
	oV = hZ + hX + hZ&x*(hX<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mu))) = oV
	*(*int64)(unsafe.Add(a, uint32(mv))) = base.I64_rotl(hY^oV, h)
	mC = bA + 128
	if mC != 1024 {
		bA = mC
		goto C
	}
	bB = 0
D:
	I = A + 3072 + bB
	mD = I + 392
	h0 = *(*int64)(unsafe.Add(a, uint32(mD)))
	mE = I + 136
	oW = *(*int64)(unsafe.Add(a, uint32(mE)))
	i = 1
	y = 8589934590
	z = 4294967295
	h1 = h0 + oW + oW<<(uint(i)%64)&y*(h0&z)
	mF = I + 904
	rh = *(*int64)(unsafe.Add(a, uint32(mF)))
	aj = 32
	h2 = base.I64_rotl(h1^rh, aj)
	mG = I + 648
	oX = *(*int64)(unsafe.Add(a, uint32(mG)))
	h3 = h2 + oX + h2&z*(oX<<(uint(i)%64)&y)
	ak = 40
	h4 = base.I64_rotl(h3^h0, ak)
	h5 = h4 + h1 + h4&z*(h1<<(uint(i)%64)&y)
	al = 48
	h6 = base.I64_rotl(h5^h2, al)
	mH = I + 264
	h7 = *(*int64)(unsafe.Add(a, uint32(mH)))
	mI = I + 8
	oY = *(*int64)(unsafe.Add(a, uint32(mI)))
	h8 = h7 + oY + oY<<(uint(i)%64)&y*(h7&z)
	mJ = I + 776
	ri = *(*int64)(unsafe.Add(a, uint32(mJ)))
	h9 = base.I64_rotl(h8^ri, aj)
	mK = I + 520
	oZ = *(*int64)(unsafe.Add(a, uint32(mK)))
	ia = h9 + oZ + h9&z*(oZ<<(uint(i)%64)&y)
	ib = base.I64_rotl(ia^h7, ak)
	ic = ib + h8 + ib&z*(h8<<(uint(i)%64)&y)
	id = base.I64_rotl(ic^h9, al)
	ie = id + ia + id&z*(ia<<(uint(i)%64)&y)
	ig = base.I64_rotl(ie^ib, i)
	mL = I + 256
	ih = *(*int64)(unsafe.Add(a, uint32(mL)))
	o0 = *(*int64)(unsafe.Add(a, uint32(I)))
	ii = ih + o0 + o0<<(uint(i)%64)&y*(ih&z)
	mM = I + 768
	rj = *(*int64)(unsafe.Add(a, uint32(mM)))
	ij = base.I64_rotl(ii^rj, aj)
	mN = I + 512
	o1 = *(*int64)(unsafe.Add(a, uint32(mN)))
	ik = ij + o1 + ij&z*(o1<<(uint(i)%64)&y)
	il = base.I64_rotl(ik^ih, ak)
	im = il + ii + il&z*(ii<<(uint(i)%64)&y)
	in = ig + im + ig&z*(im<<(uint(i)%64)&y)
	io = base.I64_rotl(h6^in, aj)
	mO = I + 384
	ip = *(*int64)(unsafe.Add(a, uint32(mO)))
	mP = 128
	mQ = I + mP
	o2 = *(*int64)(unsafe.Add(a, uint32(mQ)))
	iq = ip + o2 + o2<<(uint(i)%64)&y*(ip&z)
	mR = I + 896
	rk = *(*int64)(unsafe.Add(a, uint32(mR)))
	ir = base.I64_rotl(iq^rk, aj)
	mS = I + 640
	o3 = *(*int64)(unsafe.Add(a, uint32(mS)))
	is = ir + o3 + ir&z*(o3<<(uint(i)%64)&y)
	it = base.I64_rotl(is^ip, ak)
	iu = it + iq + it&z*(iq<<(uint(i)%64)&y)
	iv = base.I64_rotl(iu^ir, al)
	iw = iv + is + iv&z*(is<<(uint(i)%64)&y)
	ix = io + iw + io&z*(iw<<(uint(i)%64)&y)
	iy = base.I64_rotl(ix^ig, ak)
	o4 = iy + in + iy&z*(in<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(I))) = o4
	iz = base.I64_rotl(o4^io, al)
	*(*int64)(unsafe.Add(a, uint32(mF))) = iz
	o5 = iz + ix + iz&z*(ix<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mS))) = o5
	*(*int64)(unsafe.Add(a, uint32(mH))) = base.I64_rotl(iy^o5, i)
	iA = base.I64_rotl(iw^it, i)
	iB = iA + ic + iA&z*(ic<<(uint(i)%64)&y)
	iC = base.I64_rotl(im^ij, al)
	iD = base.I64_rotl(iB^iC, aj)
	iE = h6 + h3 + h6&z*(h3<<(uint(i)%64)&y)
	iF = iD + iE + iD&z*(iE<<(uint(i)%64)&y)
	iG = base.I64_rotl(iF^iA, ak)
	o6 = iG + iB + iG&z*(iB<<(uint(i)%64)&y)
	iH = base.I64_rotl(o6^iD, al)
	*(*int64)(unsafe.Add(a, uint32(mM))) = iH
	*(*int64)(unsafe.Add(a, uint32(mI))) = o6
	o7 = iH + iF + iH&z*(iF<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mG))) = o7
	*(*int64)(unsafe.Add(a, uint32(mO))) = base.I64_rotl(iG^o7, i)
	iI = base.I64_rotl(h4^iE, i)
	iJ = iI + iu + iI&z*(iu<<(uint(i)%64)&y)
	iK = base.I64_rotl(iJ^id, aj)
	iL = iC + ik + iC&z*(ik<<(uint(i)%64)&y)
	iM = iK + iL + iK&z*(iL<<(uint(i)%64)&y)
	iN = base.I64_rotl(iM^iI, ak)
	o8 = iN + iJ + iN&z*(iJ<<(uint(i)%64)&y)
	iO = base.I64_rotl(o8^iK, al)
	*(*int64)(unsafe.Add(a, uint32(mJ))) = iO
	*(*int64)(unsafe.Add(a, uint32(mQ))) = o8
	o9 = iO + iM + iO&z*(iM<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mN))) = o9
	*(*int64)(unsafe.Add(a, uint32(mD))) = base.I64_rotl(iN^o9, i)
	iP = base.I64_rotl(iL^il, i)
	iQ = h5 + iP + h5<<(uint(i)%64)&y*(iP&z)
	iR = base.I64_rotl(iQ^iv, aj)
	iS = iR + ie + iR&z*(ie<<(uint(i)%64)&y)
	iT = base.I64_rotl(iS^iP, ak)
	pa = iT + iQ + iT&z*(iQ<<(uint(i)%64)&y)
	iU = base.I64_rotl(pa^iR, al)
	*(*int64)(unsafe.Add(a, uint32(mR))) = iU
	*(*int64)(unsafe.Add(a, uint32(mE))) = pa
	pb = iU + iS + iU&z*(iS<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mK))) = pb
	*(*int64)(unsafe.Add(a, uint32(mL))) = base.I64_rotl(iT^pb, i)
	mT = bB + 16
	if mT != mP {
		bB = mT
		goto D
	}
	base.MemoryCopy(m, aX, A+2048, int32(1024))
	ba = 0
E:
	au = ba + (bv + aV)
	rl = *(*int64)(unsafe.Add(a, uint32(au)))
	bb = A + 3072 + ba
	rm = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(au))) = rl ^ rm
	mU = 8
	mV = au + mU
	rn = *(*int64)(unsafe.Add(a, uint32(mV)))
	ro = *(*int64)(unsafe.Add(a, uint32(bb+mU)))
	*(*int64)(unsafe.Add(a, uint32(mV))) = rn ^ ro
	mW = 16
	mX = au + mW
	rp = *(*int64)(unsafe.Add(a, uint32(mX)))
	rq = *(*int64)(unsafe.Add(a, uint32(bb+mW)))
	*(*int64)(unsafe.Add(a, uint32(mX))) = rp ^ rq
	mY = 24
	mZ = au + mY
	rr = *(*int64)(unsafe.Add(a, uint32(mZ)))
	rs = *(*int64)(unsafe.Add(a, uint32(bb+mY)))
	*(*int64)(unsafe.Add(a, uint32(mZ))) = rr ^ rs
	m0 = ba + 32
	if m0 != 1024 {
		ba = m0
		goto E
	}
e:
	bC = 1
	m1 = N + bC
	m2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(m1) < uint32(m2) {
		as = m2
		k4 = aU + bC
		N = m1
		at = at + bC
		bv = bv + 1024
		goto o
	}
b:
	m.G0 = A + 4096
	return
c:
	pj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aq = pj
	br = bd
	ar = iX
	bs = iW
	bt = 1
	goto d
f:
	pd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	pf = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = pe
	ax = pd
	ay = pf
	goto g
i:
	m3 = bD + 1
	*(*int64)(unsafe.Add(a, uint32(A)+2096)) = m3
	i0 = 0
	ap = 1024
	base.MemoryFill(m, A, i0, ap)
	base.MemoryFill(m, A+ap, i0, ap)
	i1 = 2048
	ph = m.G0
	J = ph - i1
	m.G0 = J
	base.MemoryCopy(m, J+ap, A+i1, ap)
	az = -1024
F:
	bh = 1024
	aA = J + bh + az
	i2 = aA + bh
	pv = *(*int64)(unsafe.Add(a, uint32(i2)))
	aB = A + 3072 + az
	pw = *(*int64)(unsafe.Add(a, uint32(aB+bh)))
	*(*int64)(unsafe.Add(a, uint32(i2))) = pv ^ pw
	i3 = 1032
	i4 = aA + i3
	px = *(*int64)(unsafe.Add(a, uint32(i4)))
	py = *(*int64)(unsafe.Add(a, uint32(aB+i3)))
	*(*int64)(unsafe.Add(a, uint32(i4))) = px ^ py
	i5 = 1040
	i6 = aA + i5
	pz = *(*int64)(unsafe.Add(a, uint32(i6)))
	pA = *(*int64)(unsafe.Add(a, uint32(aB+i5)))
	*(*int64)(unsafe.Add(a, uint32(i6))) = pz ^ pA
	i7 = 1048
	i8 = aA + i7
	pB = *(*int64)(unsafe.Add(a, uint32(i8)))
	pC = *(*int64)(unsafe.Add(a, uint32(aB+i7)))
	*(*int64)(unsafe.Add(a, uint32(i8))) = pB ^ pC
	i9 = az + 32
	if i9 != 0 {
		az = i9
		goto F
	}
	ja = 1024
	base.MemoryCopy(m, J, J+ja, ja)
	aC = -1024
G:
	aD = aC + J
	jb = 1024
	jc = aD + jb
	pD = *(*int64)(unsafe.Add(a, uint32(jc)))
	aE = aC + A
	pE = *(*int64)(unsafe.Add(a, uint32(aE+jb)))
	*(*int64)(unsafe.Add(a, uint32(jc))) = pD ^ pE
	jd = 1032
	je = aD + jd
	pF = *(*int64)(unsafe.Add(a, uint32(je)))
	pG = *(*int64)(unsafe.Add(a, uint32(aE+jd)))
	*(*int64)(unsafe.Add(a, uint32(je))) = pF ^ pG
	jf = 1040
	jg = aD + jf
	pH = *(*int64)(unsafe.Add(a, uint32(jg)))
	pI = *(*int64)(unsafe.Add(a, uint32(aE+jf)))
	*(*int64)(unsafe.Add(a, uint32(jg))) = pH ^ pI
	jh = 1048
	ji = aD + jh
	pJ = *(*int64)(unsafe.Add(a, uint32(ji)))
	pK = *(*int64)(unsafe.Add(a, uint32(aE+jh)))
	*(*int64)(unsafe.Add(a, uint32(ji))) = pJ ^ pK
	jj = aC + 32
	if jj != 0 {
		aC = jj
		goto G
	}
	bi = 0
H:
	jk = 1024
	B = J + jk + bi
	jl = B + 56
	bE = *(*int64)(unsafe.Add(a, uint32(jl)))
	jm = B + 24
	m4 = *(*int64)(unsafe.Add(a, uint32(jm)))
	b = 1
	j = 8589934590
	k = 4294967295
	bF = bE + m4 + m4<<(uint(b)%64)&j*(bE&k)
	jn = B + 120
	pL = *(*int64)(unsafe.Add(a, uint32(jn)))
	O = 32
	bG = base.I64_rotl(bF^pL, O)
	jo = B + 88
	m5 = *(*int64)(unsafe.Add(a, uint32(jo)))
	bH = bG + m5 + m5<<(uint(b)%64)&j*(bG&k)
	P = 40
	bI = base.I64_rotl(bH^bE, P)
	bJ = bI + bF + bI&k*(bF<<(uint(b)%64)&j)
	Q = 48
	bK = base.I64_rotl(bJ^bG, Q)
	jp = B + 40
	bL = *(*int64)(unsafe.Add(a, uint32(jp)))
	jq = B + 8
	m6 = *(*int64)(unsafe.Add(a, uint32(jq)))
	bM = bL + m6 + m6<<(uint(b)%64)&j*(bL&k)
	jr = B + 104
	pM = *(*int64)(unsafe.Add(a, uint32(jr)))
	bN = base.I64_rotl(bM^pM, O)
	js = B + 72
	m7 = *(*int64)(unsafe.Add(a, uint32(js)))
	bO = bN + m7 + m7<<(uint(b)%64)&j*(bN&k)
	bP = base.I64_rotl(bO^bL, P)
	bQ = bP + bM + bP&k*(bM<<(uint(b)%64)&j)
	bR = base.I64_rotl(bQ^bN, Q)
	bS = bR + bO + bR&k*(bO<<(uint(b)%64)&j)
	bT = base.I64_rotl(bS^bP, b)
	jt = B + 32
	bU = *(*int64)(unsafe.Add(a, uint32(jt)))
	m8 = *(*int64)(unsafe.Add(a, uint32(B)))
	bV = bU + m8 + m8<<(uint(b)%64)&j*(bU&k)
	ju = B + 96
	pN = *(*int64)(unsafe.Add(a, uint32(ju)))
	bW = base.I64_rotl(bV^pN, O)
	jv = B - -64
	m9 = *(*int64)(unsafe.Add(a, uint32(jv)))
	bX = bW + m9 + m9<<(uint(b)%64)&j*(bW&k)
	bY = base.I64_rotl(bX^bU, P)
	bZ = bY + bV + bY&k*(bV<<(uint(b)%64)&j)
	b0 = bT + bZ + bT&k*(bZ<<(uint(b)%64)&j)
	b1 = base.I64_rotl(bK^b0, O)
	jw = B + 48
	b2 = *(*int64)(unsafe.Add(a, uint32(jw)))
	jx = B + 16
	na = *(*int64)(unsafe.Add(a, uint32(jx)))
	b3 = b2 + na + na<<(uint(b)%64)&j*(b2&k)
	jy = B + 112
	pO = *(*int64)(unsafe.Add(a, uint32(jy)))
	b4 = base.I64_rotl(b3^pO, O)
	jz = B + 80
	nb = *(*int64)(unsafe.Add(a, uint32(jz)))
	b5 = b4 + nb + nb<<(uint(b)%64)&j*(b4&k)
	b6 = base.I64_rotl(b5^b2, P)
	b7 = b6 + b3 + b6&k*(b3<<(uint(b)%64)&j)
	b8 = base.I64_rotl(b7^b4, Q)
	b9 = b8 + b5 + b8&k*(b5<<(uint(b)%64)&j)
	ca = b1 + b9 + b1&k*(b9<<(uint(b)%64)&j)
	cb = base.I64_rotl(ca^bT, P)
	nc = cb + b0 + cb&k*(b0<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(B))) = nc
	cc = base.I64_rotl(nc^b1, Q)
	*(*int64)(unsafe.Add(a, uint32(jn))) = cc
	nd = cc + ca + cc&k*(ca<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(jz))) = nd
	*(*int64)(unsafe.Add(a, uint32(jp))) = base.I64_rotl(cb^nd, b)
	cd = bK + bH + bK&k*(bH<<(uint(b)%64)&j)
	ce = base.I64_rotl(b9^b6, b)
	cf = ce + bQ + ce&k*(bQ<<(uint(b)%64)&j)
	cg = base.I64_rotl(bZ^bW, Q)
	ch = base.I64_rotl(cf^cg, O)
	ci = cd + ch + cd<<(uint(b)%64)&j*(ch&k)
	cj = base.I64_rotl(ci^ce, P)
	ne = cj + cf + cj&k*(cf<<(uint(b)%64)&j)
	ck = base.I64_rotl(ne^ch, Q)
	*(*int64)(unsafe.Add(a, uint32(ju))) = ck
	*(*int64)(unsafe.Add(a, uint32(jq))) = ne
	nf = ck + ci + ck&k*(ci<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(jo))) = nf
	*(*int64)(unsafe.Add(a, uint32(jw))) = base.I64_rotl(nf^cj, b)
	cl = base.I64_rotl(cd^bI, b)
	cm = cl + b7 + cl&k*(b7<<(uint(b)%64)&j)
	cn = base.I64_rotl(cm^bR, O)
	co = cg + bX + cg&k*(bX<<(uint(b)%64)&j)
	cp = cn + co + cn&k*(co<<(uint(b)%64)&j)
	cq = base.I64_rotl(cp^cl, P)
	ng = cq + cm + cq&k*(cm<<(uint(b)%64)&j)
	cr = base.I64_rotl(ng^cn, Q)
	*(*int64)(unsafe.Add(a, uint32(jr))) = cr
	*(*int64)(unsafe.Add(a, uint32(jx))) = ng
	nh = cr + cp + cr&k*(cp<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(jv))) = nh
	*(*int64)(unsafe.Add(a, uint32(jl))) = base.I64_rotl(nh^cq, b)
	cs = base.I64_rotl(co^bY, b)
	ct = bJ + cs + bJ<<(uint(b)%64)&j*(cs&k)
	cu = base.I64_rotl(ct^b8, O)
	cv = cu + bS + cu&k*(bS<<(uint(b)%64)&j)
	cw = base.I64_rotl(cv^cs, P)
	ni = cw + ct + cw&k*(ct<<(uint(b)%64)&j)
	cx = base.I64_rotl(ni^cu, Q)
	*(*int64)(unsafe.Add(a, uint32(jy))) = cx
	*(*int64)(unsafe.Add(a, uint32(jm))) = ni
	nj = cv + cx + cx&k*(cv<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(js))) = nj
	*(*int64)(unsafe.Add(a, uint32(jt))) = base.I64_rotl(cw^nj, b)
	jA = bi + 128
	if jA != jk {
		bi = jA
		goto H
	}
	bj = 0
I:
	C = J + 1024 + bj
	jB = C + 392
	cy = *(*int64)(unsafe.Add(a, uint32(jB)))
	jC = C + 136
	nk = *(*int64)(unsafe.Add(a, uint32(jC)))
	c = 1
	l = 8589934590
	n = 4294967295
	cz = cy + nk + nk<<(uint(c)%64)&l*(cy&n)
	jD = C + 904
	pP = *(*int64)(unsafe.Add(a, uint32(jD)))
	R = 32
	cA = base.I64_rotl(cz^pP, R)
	jE = C + 648
	nl = *(*int64)(unsafe.Add(a, uint32(jE)))
	cB = cA + nl + nl<<(uint(c)%64)&l*(cA&n)
	S = 40
	cC = base.I64_rotl(cB^cy, S)
	cD = cC + cz + cC&n*(cz<<(uint(c)%64)&l)
	T = 48
	cE = base.I64_rotl(cD^cA, T)
	jF = C + 264
	cF = *(*int64)(unsafe.Add(a, uint32(jF)))
	jG = C + 8
	nm = *(*int64)(unsafe.Add(a, uint32(jG)))
	cG = cF + nm + nm<<(uint(c)%64)&l*(cF&n)
	jH = C + 776
	pQ = *(*int64)(unsafe.Add(a, uint32(jH)))
	cH = base.I64_rotl(cG^pQ, R)
	jI = C + 520
	nn = *(*int64)(unsafe.Add(a, uint32(jI)))
	cI = cH + nn + nn<<(uint(c)%64)&l*(cH&n)
	cJ = base.I64_rotl(cI^cF, S)
	cK = cJ + cG + cJ&n*(cG<<(uint(c)%64)&l)
	cL = base.I64_rotl(cK^cH, T)
	cM = cL + cI + cL&n*(cI<<(uint(c)%64)&l)
	cN = base.I64_rotl(cM^cJ, c)
	jJ = C + 256
	cO = *(*int64)(unsafe.Add(a, uint32(jJ)))
	no = *(*int64)(unsafe.Add(a, uint32(C)))
	cP = cO + no + no<<(uint(c)%64)&l*(cO&n)
	jK = C + 768
	pR = *(*int64)(unsafe.Add(a, uint32(jK)))
	cQ = base.I64_rotl(cP^pR, R)
	jL = C + 512
	np = *(*int64)(unsafe.Add(a, uint32(jL)))
	cR = cQ + np + np<<(uint(c)%64)&l*(cQ&n)
	cS = base.I64_rotl(cR^cO, S)
	cT = cS + cP + cS&n*(cP<<(uint(c)%64)&l)
	cU = cN + cT + cN&n*(cT<<(uint(c)%64)&l)
	cV = base.I64_rotl(cE^cU, R)
	jM = C + 384
	cW = *(*int64)(unsafe.Add(a, uint32(jM)))
	jN = 128
	jO = C + jN
	nq = *(*int64)(unsafe.Add(a, uint32(jO)))
	cX = cW + nq + nq<<(uint(c)%64)&l*(cW&n)
	jP = C + 896
	pS = *(*int64)(unsafe.Add(a, uint32(jP)))
	cY = base.I64_rotl(cX^pS, R)
	jQ = C + 640
	nr = *(*int64)(unsafe.Add(a, uint32(jQ)))
	cZ = cY + nr + nr<<(uint(c)%64)&l*(cY&n)
	c0 = base.I64_rotl(cZ^cW, S)
	c1 = c0 + cX + c0&n*(cX<<(uint(c)%64)&l)
	c2 = base.I64_rotl(c1^cY, T)
	c3 = c2 + cZ + c2&n*(cZ<<(uint(c)%64)&l)
	c4 = cV + c3 + cV&n*(c3<<(uint(c)%64)&l)
	c5 = base.I64_rotl(c4^cN, S)
	ns = c5 + cU + c5&n*(cU<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(C))) = ns
	c6 = base.I64_rotl(ns^cV, T)
	*(*int64)(unsafe.Add(a, uint32(jD))) = c6
	nt = c6 + c4 + c6&n*(c4<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jQ))) = nt
	*(*int64)(unsafe.Add(a, uint32(jF))) = base.I64_rotl(c5^nt, c)
	c7 = cE + cB + cE&n*(cB<<(uint(c)%64)&l)
	c8 = base.I64_rotl(c3^c0, c)
	c9 = c8 + cK + c8&n*(cK<<(uint(c)%64)&l)
	da = base.I64_rotl(cT^cQ, T)
	db = base.I64_rotl(c9^da, R)
	dc = c7 + db + c7<<(uint(c)%64)&l*(db&n)
	dd = base.I64_rotl(dc^c8, S)
	nu = dd + c9 + dd&n*(c9<<(uint(c)%64)&l)
	de = base.I64_rotl(nu^db, T)
	*(*int64)(unsafe.Add(a, uint32(jK))) = de
	*(*int64)(unsafe.Add(a, uint32(jG))) = nu
	nv = de + dc + de&n*(dc<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jE))) = nv
	*(*int64)(unsafe.Add(a, uint32(jM))) = base.I64_rotl(nv^dd, c)
	df = base.I64_rotl(c7^cC, c)
	dg = df + c1 + df&n*(c1<<(uint(c)%64)&l)
	dh = base.I64_rotl(dg^cL, R)
	di = da + cR + da&n*(cR<<(uint(c)%64)&l)
	dj = dh + di + dh&n*(di<<(uint(c)%64)&l)
	dk = base.I64_rotl(dj^df, S)
	nw = dk + dg + dk&n*(dg<<(uint(c)%64)&l)
	dl = base.I64_rotl(nw^dh, T)
	*(*int64)(unsafe.Add(a, uint32(jH))) = dl
	*(*int64)(unsafe.Add(a, uint32(jO))) = nw
	nx = dl + dj + dl&n*(dj<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jL))) = nx
	*(*int64)(unsafe.Add(a, uint32(jB))) = base.I64_rotl(nx^dk, c)
	dm = base.I64_rotl(di^cS, c)
	dn = cD + dm + cD<<(uint(c)%64)&l*(dm&n)
	do = base.I64_rotl(dn^c2, R)
	dp = do + cM + do&n*(cM<<(uint(c)%64)&l)
	dq = base.I64_rotl(dp^dm, S)
	ny = dq + dn + dq&n*(dn<<(uint(c)%64)&l)
	dr = base.I64_rotl(ny^do, T)
	*(*int64)(unsafe.Add(a, uint32(jP))) = dr
	*(*int64)(unsafe.Add(a, uint32(jC))) = ny
	nz = dp + dr + dr&n*(dp<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jI))) = nz
	*(*int64)(unsafe.Add(a, uint32(jJ))) = base.I64_rotl(dq^nz, c)
	jR = bj + 16
	if jR != jN {
		bj = jR
		goto I
	}
	base.MemoryCopy(m, A, J, int32(1024))
	aF = -1024
J:
	aG = aF + A
	bk = 1024
	jS = aG + bk
	pT = *(*int64)(unsafe.Add(a, uint32(jS)))
	aH = J + bk + aF
	pU = *(*int64)(unsafe.Add(a, uint32(aH+bk)))
	*(*int64)(unsafe.Add(a, uint32(jS))) = pT ^ pU
	jT = 1032
	jU = aG + jT
	pV = *(*int64)(unsafe.Add(a, uint32(jU)))
	pW = *(*int64)(unsafe.Add(a, uint32(aH+jT)))
	*(*int64)(unsafe.Add(a, uint32(jU))) = pV ^ pW
	jV = 1040
	jW = aG + jV
	pX = *(*int64)(unsafe.Add(a, uint32(jW)))
	pY = *(*int64)(unsafe.Add(a, uint32(aH+jV)))
	*(*int64)(unsafe.Add(a, uint32(jW))) = pX ^ pY
	jX = 1048
	jY = aG + jX
	pZ = *(*int64)(unsafe.Add(a, uint32(jY)))
	p0 = *(*int64)(unsafe.Add(a, uint32(aH+jX)))
	*(*int64)(unsafe.Add(a, uint32(jY))) = pZ ^ p0
	jZ = aF + 32
	if jZ != 0 {
		aF = jZ
		goto J
	}
	m.G0 = J + 2048
	bl = 1024
	bm = A + bl
	pi = m.G0
	K = pi - 2048
	m.G0 = K
	base.MemoryCopy(m, K+bl, A, bl)
	aI = -1024
K:
	bn = 1024
	aJ = K + bn + aI
	j0 = aJ + bn
	p1 = *(*int64)(unsafe.Add(a, uint32(j0)))
	aK = A + 3072 + aI
	p2 = *(*int64)(unsafe.Add(a, uint32(aK+bn)))
	*(*int64)(unsafe.Add(a, uint32(j0))) = p1 ^ p2
	j1 = 1032
	j2 = aJ + j1
	p3 = *(*int64)(unsafe.Add(a, uint32(j2)))
	p4 = *(*int64)(unsafe.Add(a, uint32(aK+j1)))
	*(*int64)(unsafe.Add(a, uint32(j2))) = p3 ^ p4
	j3 = 1040
	j4 = aJ + j3
	p5 = *(*int64)(unsafe.Add(a, uint32(j4)))
	p6 = *(*int64)(unsafe.Add(a, uint32(aK+j3)))
	*(*int64)(unsafe.Add(a, uint32(j4))) = p5 ^ p6
	j5 = 1048
	j6 = aJ + j5
	p7 = *(*int64)(unsafe.Add(a, uint32(j6)))
	p8 = *(*int64)(unsafe.Add(a, uint32(aK+j5)))
	*(*int64)(unsafe.Add(a, uint32(j6))) = p7 ^ p8
	j7 = aI + 32
	if j7 != 0 {
		aI = j7
		goto K
	}
	j8 = 1024
	base.MemoryCopy(m, K, K+j8, j8)
	aL = -1024
L:
	aM = aL + K
	j9 = 1024
	ka = aM + j9
	p9 = *(*int64)(unsafe.Add(a, uint32(ka)))
	aN = aL + bm
	qa = *(*int64)(unsafe.Add(a, uint32(aN+j9)))
	*(*int64)(unsafe.Add(a, uint32(ka))) = p9 ^ qa
	kb = 1032
	kc = aM + kb
	qb = *(*int64)(unsafe.Add(a, uint32(kc)))
	qc = *(*int64)(unsafe.Add(a, uint32(aN+kb)))
	*(*int64)(unsafe.Add(a, uint32(kc))) = qb ^ qc
	kd = 1040
	ke = aM + kd
	qd = *(*int64)(unsafe.Add(a, uint32(ke)))
	qe = *(*int64)(unsafe.Add(a, uint32(aN+kd)))
	*(*int64)(unsafe.Add(a, uint32(ke))) = qd ^ qe
	kf = 1048
	kg = aM + kf
	qf = *(*int64)(unsafe.Add(a, uint32(kg)))
	qg = *(*int64)(unsafe.Add(a, uint32(aN+kf)))
	*(*int64)(unsafe.Add(a, uint32(kg))) = qf ^ qg
	kh = aL + 32
	if kh != 0 {
		aL = kh
		goto L
	}
	bo = 0
M:
	ki = 1024
	D = K + ki + bo
	kj = D + 56
	ds = *(*int64)(unsafe.Add(a, uint32(kj)))
	kk = D + 24
	nA = *(*int64)(unsafe.Add(a, uint32(kk)))
	d = 1
	o = 8589934590
	p = 4294967295
	dt = ds + nA + nA<<(uint(d)%64)&o*(ds&p)
	kl = D + 120
	qh = *(*int64)(unsafe.Add(a, uint32(kl)))
	U = 32
	du = base.I64_rotl(dt^qh, U)
	km = D + 88
	nB = *(*int64)(unsafe.Add(a, uint32(km)))
	dv = du + nB + nB<<(uint(d)%64)&o*(du&p)
	V = 40
	dw = base.I64_rotl(dv^ds, V)
	dx = dw + dt + dw&p*(dt<<(uint(d)%64)&o)
	W = 48
	dy = base.I64_rotl(dx^du, W)
	kn = D + 40
	dz = *(*int64)(unsafe.Add(a, uint32(kn)))
	ko = D + 8
	nC = *(*int64)(unsafe.Add(a, uint32(ko)))
	dA = dz + nC + nC<<(uint(d)%64)&o*(dz&p)
	kp = D + 104
	qi = *(*int64)(unsafe.Add(a, uint32(kp)))
	dB = base.I64_rotl(dA^qi, U)
	kq = D + 72
	nD = *(*int64)(unsafe.Add(a, uint32(kq)))
	dC = dB + nD + nD<<(uint(d)%64)&o*(dB&p)
	dD = base.I64_rotl(dC^dz, V)
	dE = dD + dA + dD&p*(dA<<(uint(d)%64)&o)
	dF = base.I64_rotl(dE^dB, W)
	dG = dF + dC + dF&p*(dC<<(uint(d)%64)&o)
	dH = base.I64_rotl(dG^dD, d)
	kr = D + 32
	dI = *(*int64)(unsafe.Add(a, uint32(kr)))
	nE = *(*int64)(unsafe.Add(a, uint32(D)))
	dJ = dI + nE + nE<<(uint(d)%64)&o*(dI&p)
	ks = D + 96
	qj = *(*int64)(unsafe.Add(a, uint32(ks)))
	dK = base.I64_rotl(dJ^qj, U)
	kt = D - -64
	nF = *(*int64)(unsafe.Add(a, uint32(kt)))
	dL = dK + nF + nF<<(uint(d)%64)&o*(dK&p)
	dM = base.I64_rotl(dL^dI, V)
	dN = dM + dJ + dM&p*(dJ<<(uint(d)%64)&o)
	dO = dH + dN + dH&p*(dN<<(uint(d)%64)&o)
	dP = base.I64_rotl(dy^dO, U)
	ku = D + 48
	dQ = *(*int64)(unsafe.Add(a, uint32(ku)))
	kv = D + 16
	nG = *(*int64)(unsafe.Add(a, uint32(kv)))
	dR = dQ + nG + nG<<(uint(d)%64)&o*(dQ&p)
	kw = D + 112
	qk = *(*int64)(unsafe.Add(a, uint32(kw)))
	dS = base.I64_rotl(dR^qk, U)
	kx = D + 80
	nH = *(*int64)(unsafe.Add(a, uint32(kx)))
	dT = dS + nH + nH<<(uint(d)%64)&o*(dS&p)
	dU = base.I64_rotl(dT^dQ, V)
	dV = dU + dR + dU&p*(dR<<(uint(d)%64)&o)
	dW = base.I64_rotl(dV^dS, W)
	dX = dW + dT + dW&p*(dT<<(uint(d)%64)&o)
	dY = dP + dX + dP&p*(dX<<(uint(d)%64)&o)
	dZ = base.I64_rotl(dY^dH, V)
	nI = dZ + dO + dZ&p*(dO<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(D))) = nI
	d0 = base.I64_rotl(nI^dP, W)
	*(*int64)(unsafe.Add(a, uint32(kl))) = d0
	nJ = d0 + dY + d0&p*(dY<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(kx))) = nJ
	*(*int64)(unsafe.Add(a, uint32(kn))) = base.I64_rotl(dZ^nJ, d)
	d1 = dy + dv + dy&p*(dv<<(uint(d)%64)&o)
	d2 = base.I64_rotl(dX^dU, d)
	d3 = d2 + dE + d2&p*(dE<<(uint(d)%64)&o)
	d4 = base.I64_rotl(dN^dK, W)
	d5 = base.I64_rotl(d3^d4, U)
	d6 = d1 + d5 + d1<<(uint(d)%64)&o*(d5&p)
	d7 = base.I64_rotl(d6^d2, V)
	nK = d7 + d3 + d7&p*(d3<<(uint(d)%64)&o)
	d8 = base.I64_rotl(nK^d5, W)
	*(*int64)(unsafe.Add(a, uint32(ks))) = d8
	*(*int64)(unsafe.Add(a, uint32(ko))) = nK
	nL = d8 + d6 + d8&p*(d6<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(km))) = nL
	*(*int64)(unsafe.Add(a, uint32(ku))) = base.I64_rotl(nL^d7, d)
	d9 = base.I64_rotl(d1^dw, d)
	ea = d9 + dV + d9&p*(dV<<(uint(d)%64)&o)
	eb = base.I64_rotl(ea^dF, U)
	ec = d4 + dL + d4&p*(dL<<(uint(d)%64)&o)
	ed = eb + ec + eb&p*(ec<<(uint(d)%64)&o)
	ee = base.I64_rotl(ed^d9, V)
	nM = ee + ea + ee&p*(ea<<(uint(d)%64)&o)
	ef = base.I64_rotl(nM^eb, W)
	*(*int64)(unsafe.Add(a, uint32(kp))) = ef
	*(*int64)(unsafe.Add(a, uint32(kv))) = nM
	nN = ef + ed + ef&p*(ed<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(kt))) = nN
	*(*int64)(unsafe.Add(a, uint32(kj))) = base.I64_rotl(nN^ee, d)
	eg = base.I64_rotl(ec^dM, d)
	eh = dx + eg + dx<<(uint(d)%64)&o*(eg&p)
	ei = base.I64_rotl(eh^dW, U)
	ej = ei + dG + ei&p*(dG<<(uint(d)%64)&o)
	ek = base.I64_rotl(ej^eg, V)
	nO = ek + eh + ek&p*(eh<<(uint(d)%64)&o)
	el = base.I64_rotl(nO^ei, W)
	*(*int64)(unsafe.Add(a, uint32(kw))) = el
	*(*int64)(unsafe.Add(a, uint32(kk))) = nO
	nP = ej + el + el&p*(ej<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(kq))) = nP
	*(*int64)(unsafe.Add(a, uint32(kr))) = base.I64_rotl(ek^nP, d)
	ky = bo + 128
	if ky != ki {
		bo = ky
		goto M
	}
	bp = 0
N:
	E = K + 1024 + bp
	kz = E + 392
	em = *(*int64)(unsafe.Add(a, uint32(kz)))
	kA = E + 136
	nQ = *(*int64)(unsafe.Add(a, uint32(kA)))
	e = 1
	q = 8589934590
	r = 4294967295
	en = em + nQ + nQ<<(uint(e)%64)&q*(em&r)
	kB = E + 904
	ql = *(*int64)(unsafe.Add(a, uint32(kB)))
	X = 32
	eo = base.I64_rotl(en^ql, X)
	kC = E + 648
	nR = *(*int64)(unsafe.Add(a, uint32(kC)))
	ep = eo + nR + nR<<(uint(e)%64)&q*(eo&r)
	Y = 40
	eq = base.I64_rotl(ep^em, Y)
	er = eq + en + eq&r*(en<<(uint(e)%64)&q)
	Z = 48
	es = base.I64_rotl(er^eo, Z)
	kD = E + 264
	et = *(*int64)(unsafe.Add(a, uint32(kD)))
	kE = E + 8
	nS = *(*int64)(unsafe.Add(a, uint32(kE)))
	eu = et + nS + nS<<(uint(e)%64)&q*(et&r)
	kF = E + 776
	qm = *(*int64)(unsafe.Add(a, uint32(kF)))
	ev = base.I64_rotl(eu^qm, X)
	kG = E + 520
	nT = *(*int64)(unsafe.Add(a, uint32(kG)))
	ew = ev + nT + nT<<(uint(e)%64)&q*(ev&r)
	ex = base.I64_rotl(ew^et, Y)
	ey = ex + eu + ex&r*(eu<<(uint(e)%64)&q)
	ez = base.I64_rotl(ey^ev, Z)
	eA = ez + ew + ez&r*(ew<<(uint(e)%64)&q)
	eB = base.I64_rotl(eA^ex, e)
	kH = E + 256
	eC = *(*int64)(unsafe.Add(a, uint32(kH)))
	nU = *(*int64)(unsafe.Add(a, uint32(E)))
	eD = eC + nU + nU<<(uint(e)%64)&q*(eC&r)
	kI = E + 768
	qn = *(*int64)(unsafe.Add(a, uint32(kI)))
	eE = base.I64_rotl(eD^qn, X)
	kJ = E + 512
	nV = *(*int64)(unsafe.Add(a, uint32(kJ)))
	eF = eE + nV + nV<<(uint(e)%64)&q*(eE&r)
	eG = base.I64_rotl(eF^eC, Y)
	eH = eG + eD + eG&r*(eD<<(uint(e)%64)&q)
	eI = eB + eH + eB&r*(eH<<(uint(e)%64)&q)
	eJ = base.I64_rotl(es^eI, X)
	kK = E + 384
	eK = *(*int64)(unsafe.Add(a, uint32(kK)))
	kL = 128
	kM = E + kL
	nW = *(*int64)(unsafe.Add(a, uint32(kM)))
	eL = eK + nW + nW<<(uint(e)%64)&q*(eK&r)
	kN = E + 896
	qo = *(*int64)(unsafe.Add(a, uint32(kN)))
	eM = base.I64_rotl(eL^qo, X)
	kO = E + 640
	nX = *(*int64)(unsafe.Add(a, uint32(kO)))
	eN = eM + nX + nX<<(uint(e)%64)&q*(eM&r)
	eO = base.I64_rotl(eN^eK, Y)
	eP = eO + eL + eO&r*(eL<<(uint(e)%64)&q)
	eQ = base.I64_rotl(eP^eM, Z)
	eR = eQ + eN + eQ&r*(eN<<(uint(e)%64)&q)
	eS = eJ + eR + eJ&r*(eR<<(uint(e)%64)&q)
	eT = base.I64_rotl(eS^eB, Y)
	nY = eT + eI + eT&r*(eI<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(E))) = nY
	eU = base.I64_rotl(nY^eJ, Z)
	*(*int64)(unsafe.Add(a, uint32(kB))) = eU
	nZ = eU + eS + eU&r*(eS<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kO))) = nZ
	*(*int64)(unsafe.Add(a, uint32(kD))) = base.I64_rotl(eT^nZ, e)
	eV = es + ep + es&r*(ep<<(uint(e)%64)&q)
	eW = base.I64_rotl(eR^eO, e)
	eX = eW + ey + eW&r*(ey<<(uint(e)%64)&q)
	eY = base.I64_rotl(eH^eE, Z)
	eZ = base.I64_rotl(eX^eY, X)
	e0 = eV + eZ + eV<<(uint(e)%64)&q*(eZ&r)
	e1 = base.I64_rotl(e0^eW, Y)
	n0 = e1 + eX + e1&r*(eX<<(uint(e)%64)&q)
	e2 = base.I64_rotl(n0^eZ, Z)
	*(*int64)(unsafe.Add(a, uint32(kI))) = e2
	*(*int64)(unsafe.Add(a, uint32(kE))) = n0
	n1 = e2 + e0 + e2&r*(e0<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kC))) = n1
	*(*int64)(unsafe.Add(a, uint32(kK))) = base.I64_rotl(n1^e1, e)
	e3 = base.I64_rotl(eV^eq, e)
	e4 = e3 + eP + e3&r*(eP<<(uint(e)%64)&q)
	e5 = base.I64_rotl(e4^ez, X)
	e6 = eY + eF + eY&r*(eF<<(uint(e)%64)&q)
	e7 = e5 + e6 + e5&r*(e6<<(uint(e)%64)&q)
	e8 = base.I64_rotl(e7^e3, Y)
	n2 = e8 + e4 + e8&r*(e4<<(uint(e)%64)&q)
	e9 = base.I64_rotl(n2^e5, Z)
	*(*int64)(unsafe.Add(a, uint32(kF))) = e9
	*(*int64)(unsafe.Add(a, uint32(kM))) = n2
	n3 = e9 + e7 + e9&r*(e7<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kJ))) = n3
	*(*int64)(unsafe.Add(a, uint32(kz))) = base.I64_rotl(n3^e8, e)
	fa = base.I64_rotl(e6^eG, e)
	fb = er + fa + er<<(uint(e)%64)&q*(fa&r)
	fc = base.I64_rotl(fb^eQ, X)
	fd = fc + eA + fc&r*(eA<<(uint(e)%64)&q)
	fe = base.I64_rotl(fd^fa, Y)
	n4 = fe + fb + fe&r*(fb<<(uint(e)%64)&q)
	ff = base.I64_rotl(n4^fc, Z)
	*(*int64)(unsafe.Add(a, uint32(kN))) = ff
	*(*int64)(unsafe.Add(a, uint32(kA))) = n4
	n5 = fd + ff + ff&r*(fd<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kG))) = n5
	*(*int64)(unsafe.Add(a, uint32(kH))) = base.I64_rotl(fe^n5, e)
	kP = bp + 16
	if kP != kL {
		bp = kP
		goto N
	}
	base.MemoryCopy(m, bm, K, int32(1024))
	aO = -1024
O:
	aP = aO + bm
	bq = 1024
	kQ = aP + bq
	qp = *(*int64)(unsafe.Add(a, uint32(kQ)))
	aQ = K + bq + aO
	qq = *(*int64)(unsafe.Add(a, uint32(aQ+bq)))
	*(*int64)(unsafe.Add(a, uint32(kQ))) = qp ^ qq
	kR = 1032
	kS = aP + kR
	qr = *(*int64)(unsafe.Add(a, uint32(kS)))
	qs = *(*int64)(unsafe.Add(a, uint32(aQ+kR)))
	*(*int64)(unsafe.Add(a, uint32(kS))) = qr ^ qs
	kT = 1040
	kU = aP + kT
	qt = *(*int64)(unsafe.Add(a, uint32(kU)))
	qu = *(*int64)(unsafe.Add(a, uint32(aQ+kT)))
	*(*int64)(unsafe.Add(a, uint32(kU))) = qt ^ qu
	kV = 1048
	kW = aP + kV
	qv = *(*int64)(unsafe.Add(a, uint32(kW)))
	qw = *(*int64)(unsafe.Add(a, uint32(aQ+kV)))
	*(*int64)(unsafe.Add(a, uint32(kW))) = qv ^ qw
	kX = aO + 32
	if kX != 0 {
		aO = kX
		goto O
	}
	m.G0 = K + 2048
	n6 = m3
	goto j
k:
	aR = 0
	goto l
m:
	k3 = -1
	goto n
p:
	aU = at - k5
	goto q
r:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+4)))
	k6 = pn + aU<<10
	goto s
t:
	bc = fg
	goto u
v:
	if am == 0 {
		goto P
	}
	k7 = as * am
	if bc == fg {
		goto Q
	}
	an = k7 - base.B2i32(N == 0)
	av = 0
	goto a
P:
	an = N - 1
	av = 0
	goto a
Q:
	an = k7 + N - 1
	av = 0
	goto a
w:
	k9 = N + (as ^ -1)
	goto z
x:
	k8 = 0
	goto y
A:
	pr = m.G0
	L = pr - 2048
	m.G0 = L
	ld = 1024
	base.MemoryCopy(m, L+ld, lb, ld)
	aY = -1024
R:
	bw = 1024
	aZ = L + bw + aY
	le = aZ + bw
	qz = *(*int64)(unsafe.Add(a, uint32(le)))
	a0 = lc + aY
	qA = *(*int64)(unsafe.Add(a, uint32(a0+bw)))
	*(*int64)(unsafe.Add(a, uint32(le))) = qz ^ qA
	lf = 1032
	lg = aZ + lf
	qB = *(*int64)(unsafe.Add(a, uint32(lg)))
	qC = *(*int64)(unsafe.Add(a, uint32(a0+lf)))
	*(*int64)(unsafe.Add(a, uint32(lg))) = qB ^ qC
	lh = 1040
	li = aZ + lh
	qD = *(*int64)(unsafe.Add(a, uint32(li)))
	qE = *(*int64)(unsafe.Add(a, uint32(a0+lh)))
	*(*int64)(unsafe.Add(a, uint32(li))) = qD ^ qE
	lj = 1048
	lk = aZ + lj
	qF = *(*int64)(unsafe.Add(a, uint32(lk)))
	qG = *(*int64)(unsafe.Add(a, uint32(a0+lj)))
	*(*int64)(unsafe.Add(a, uint32(lk))) = qF ^ qG
	ll = aY + 32
	if ll != 0 {
		aY = ll
		goto R
	}
	lm = 1024
	base.MemoryCopy(m, L, L+lm, lm)
	a1 = -1024
S:
	a2 = a1 + L
	ln = 1024
	lo = a2 + ln
	qH = *(*int64)(unsafe.Add(a, uint32(lo)))
	a3 = a1 + aX
	qI = *(*int64)(unsafe.Add(a, uint32(a3+ln)))
	*(*int64)(unsafe.Add(a, uint32(lo))) = qH ^ qI
	lp = 1032
	lq = a2 + lp
	qJ = *(*int64)(unsafe.Add(a, uint32(lq)))
	qK = *(*int64)(unsafe.Add(a, uint32(a3+lp)))
	*(*int64)(unsafe.Add(a, uint32(lq))) = qJ ^ qK
	lr = 1040
	ls = a2 + lr
	qL = *(*int64)(unsafe.Add(a, uint32(ls)))
	qM = *(*int64)(unsafe.Add(a, uint32(a3+lr)))
	*(*int64)(unsafe.Add(a, uint32(ls))) = qL ^ qM
	lt = 1048
	lu = a2 + lt
	qN = *(*int64)(unsafe.Add(a, uint32(lu)))
	qO = *(*int64)(unsafe.Add(a, uint32(a3+lt)))
	*(*int64)(unsafe.Add(a, uint32(lu))) = qN ^ qO
	lv = a1 + 32
	if lv != 0 {
		a1 = lv
		goto S
	}
	bx = 0
T:
	lw = 1024
	F = L + lw + bx
	lx = F + 56
	fh = *(*int64)(unsafe.Add(a, uint32(lx)))
	ly = F + 24
	oa = *(*int64)(unsafe.Add(a, uint32(ly)))
	f = 1
	s = 8589934590
	t = 4294967295
	fi = fh + oa + oa<<(uint(f)%64)&s*(fh&t)
	lz = F + 120
	qP = *(*int64)(unsafe.Add(a, uint32(lz)))
	aa = 32
	fj = base.I64_rotl(fi^qP, aa)
	lA = F + 88
	ob = *(*int64)(unsafe.Add(a, uint32(lA)))
	fk = fj + ob + ob<<(uint(f)%64)&s*(fj&t)
	ab = 40
	fl = base.I64_rotl(fk^fh, ab)
	fm = fl + fi + fl&t*(fi<<(uint(f)%64)&s)
	ac = 48
	fn = base.I64_rotl(fm^fj, ac)
	lB = F + 40
	fo = *(*int64)(unsafe.Add(a, uint32(lB)))
	lC = F + 8
	oc = *(*int64)(unsafe.Add(a, uint32(lC)))
	fp = fo + oc + oc<<(uint(f)%64)&s*(fo&t)
	lD = F + 104
	qQ = *(*int64)(unsafe.Add(a, uint32(lD)))
	fq = base.I64_rotl(fp^qQ, aa)
	lE = F + 72
	od = *(*int64)(unsafe.Add(a, uint32(lE)))
	fr = fq + od + od<<(uint(f)%64)&s*(fq&t)
	fs = base.I64_rotl(fr^fo, ab)
	ft = fs + fp + fs&t*(fp<<(uint(f)%64)&s)
	fu = base.I64_rotl(ft^fq, ac)
	fv = fu + fr + fu&t*(fr<<(uint(f)%64)&s)
	fw = base.I64_rotl(fv^fs, f)
	lF = F + 32
	fx = *(*int64)(unsafe.Add(a, uint32(lF)))
	oe = *(*int64)(unsafe.Add(a, uint32(F)))
	fy = fx + oe + oe<<(uint(f)%64)&s*(fx&t)
	lG = F + 96
	qR = *(*int64)(unsafe.Add(a, uint32(lG)))
	fz = base.I64_rotl(fy^qR, aa)
	lH = F - -64
	of = *(*int64)(unsafe.Add(a, uint32(lH)))
	fA = fz + of + of<<(uint(f)%64)&s*(fz&t)
	fB = base.I64_rotl(fA^fx, ab)
	fC = fB + fy + fB&t*(fy<<(uint(f)%64)&s)
	fD = fw + fC + fw&t*(fC<<(uint(f)%64)&s)
	fE = base.I64_rotl(fn^fD, aa)
	lI = F + 48
	fF = *(*int64)(unsafe.Add(a, uint32(lI)))
	lJ = F + 16
	og = *(*int64)(unsafe.Add(a, uint32(lJ)))
	fG = fF + og + og<<(uint(f)%64)&s*(fF&t)
	lK = F + 112
	qS = *(*int64)(unsafe.Add(a, uint32(lK)))
	fH = base.I64_rotl(fG^qS, aa)
	lL = F + 80
	oh = *(*int64)(unsafe.Add(a, uint32(lL)))
	fI = fH + oh + oh<<(uint(f)%64)&s*(fH&t)
	fJ = base.I64_rotl(fI^fF, ab)
	fK = fJ + fG + fJ&t*(fG<<(uint(f)%64)&s)
	fL = base.I64_rotl(fK^fH, ac)
	fM = fL + fI + fL&t*(fI<<(uint(f)%64)&s)
	fN = fE + fM + fE&t*(fM<<(uint(f)%64)&s)
	fO = base.I64_rotl(fN^fw, ab)
	oi = fO + fD + fO&t*(fD<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(F))) = oi
	fP = base.I64_rotl(oi^fE, ac)
	*(*int64)(unsafe.Add(a, uint32(lz))) = fP
	oj = fP + fN + fP&t*(fN<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lL))) = oj
	*(*int64)(unsafe.Add(a, uint32(lB))) = base.I64_rotl(fO^oj, f)
	fQ = fn + fk + fn&t*(fk<<(uint(f)%64)&s)
	fR = base.I64_rotl(fM^fJ, f)
	fS = fR + ft + fR&t*(ft<<(uint(f)%64)&s)
	fT = base.I64_rotl(fC^fz, ac)
	fU = base.I64_rotl(fS^fT, aa)
	fV = fQ + fU + fQ<<(uint(f)%64)&s*(fU&t)
	fW = base.I64_rotl(fV^fR, ab)
	ok = fW + fS + fW&t*(fS<<(uint(f)%64)&s)
	fX = base.I64_rotl(ok^fU, ac)
	*(*int64)(unsafe.Add(a, uint32(lG))) = fX
	*(*int64)(unsafe.Add(a, uint32(lC))) = ok
	ol = fX + fV + fX&t*(fV<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lA))) = ol
	*(*int64)(unsafe.Add(a, uint32(lI))) = base.I64_rotl(ol^fW, f)
	fY = base.I64_rotl(fQ^fl, f)
	fZ = fY + fK + fY&t*(fK<<(uint(f)%64)&s)
	f0 = base.I64_rotl(fZ^fu, aa)
	f1 = fT + fA + fT&t*(fA<<(uint(f)%64)&s)
	f2 = f0 + f1 + f0&t*(f1<<(uint(f)%64)&s)
	f3 = base.I64_rotl(f2^fY, ab)
	om = f3 + fZ + f3&t*(fZ<<(uint(f)%64)&s)
	f4 = base.I64_rotl(om^f0, ac)
	*(*int64)(unsafe.Add(a, uint32(lD))) = f4
	*(*int64)(unsafe.Add(a, uint32(lJ))) = om
	on = f4 + f2 + f4&t*(f2<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lH))) = on
	*(*int64)(unsafe.Add(a, uint32(lx))) = base.I64_rotl(on^f3, f)
	f5 = base.I64_rotl(f1^fB, f)
	f6 = fm + f5 + fm<<(uint(f)%64)&s*(f5&t)
	f7 = base.I64_rotl(f6^fL, aa)
	f8 = f7 + fv + f7&t*(fv<<(uint(f)%64)&s)
	f9 = base.I64_rotl(f8^f5, ab)
	oo = f9 + f6 + f9&t*(f6<<(uint(f)%64)&s)
	ga = base.I64_rotl(oo^f7, ac)
	*(*int64)(unsafe.Add(a, uint32(lK))) = ga
	*(*int64)(unsafe.Add(a, uint32(ly))) = oo
	op = f8 + ga + ga&t*(f8<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lE))) = op
	*(*int64)(unsafe.Add(a, uint32(lF))) = base.I64_rotl(f9^op, f)
	lM = bx + 128
	if lM != lw {
		bx = lM
		goto T
	}
	by = 0
U:
	G = L + 1024 + by
	lN = G + 392
	gb = *(*int64)(unsafe.Add(a, uint32(lN)))
	lO = G + 136
	oq = *(*int64)(unsafe.Add(a, uint32(lO)))
	g = 1
	u = 8589934590
	v = 4294967295
	gc = gb + oq + oq<<(uint(g)%64)&u*(gb&v)
	lP = G + 904
	qT = *(*int64)(unsafe.Add(a, uint32(lP)))
	ad = 32
	gd = base.I64_rotl(gc^qT, ad)
	lQ = G + 648
	or = *(*int64)(unsafe.Add(a, uint32(lQ)))
	ge = gd + or + or<<(uint(g)%64)&u*(gd&v)
	ae = 40
	gf = base.I64_rotl(ge^gb, ae)
	gg = gf + gc + gf&v*(gc<<(uint(g)%64)&u)
	af = 48
	gh = base.I64_rotl(gg^gd, af)
	lR = G + 264
	gi = *(*int64)(unsafe.Add(a, uint32(lR)))
	lS = G + 8
	os = *(*int64)(unsafe.Add(a, uint32(lS)))
	gj = gi + os + os<<(uint(g)%64)&u*(gi&v)
	lT = G + 776
	qU = *(*int64)(unsafe.Add(a, uint32(lT)))
	gk = base.I64_rotl(gj^qU, ad)
	lU = G + 520
	ot = *(*int64)(unsafe.Add(a, uint32(lU)))
	gl = gk + ot + ot<<(uint(g)%64)&u*(gk&v)
	gm = base.I64_rotl(gl^gi, ae)
	gn = gm + gj + gm&v*(gj<<(uint(g)%64)&u)
	gp = base.I64_rotl(gn^gk, af)
	gq = gp + gl + gp&v*(gl<<(uint(g)%64)&u)
	gr = base.I64_rotl(gq^gm, g)
	lV = G + 256
	gs = *(*int64)(unsafe.Add(a, uint32(lV)))
	ou = *(*int64)(unsafe.Add(a, uint32(G)))
	gt = gs + ou + ou<<(uint(g)%64)&u*(gs&v)
	lW = G + 768
	qV = *(*int64)(unsafe.Add(a, uint32(lW)))
	gu = base.I64_rotl(gt^qV, ad)
	lX = G + 512
	ov = *(*int64)(unsafe.Add(a, uint32(lX)))
	gv = gu + ov + ov<<(uint(g)%64)&u*(gu&v)
	gw = base.I64_rotl(gv^gs, ae)
	gx = gw + gt + gw&v*(gt<<(uint(g)%64)&u)
	gy = gr + gx + gr&v*(gx<<(uint(g)%64)&u)
	gz = base.I64_rotl(gh^gy, ad)
	lY = G + 384
	gA = *(*int64)(unsafe.Add(a, uint32(lY)))
	lZ = 128
	l2 = G + lZ
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	gB = gA + ow + ow<<(uint(g)%64)&u*(gA&v)
	l3 = G + 896
	qW = *(*int64)(unsafe.Add(a, uint32(l3)))
	gC = base.I64_rotl(gB^qW, ad)
	l4 = G + 640
	ox = *(*int64)(unsafe.Add(a, uint32(l4)))
	gD = gC + ox + ox<<(uint(g)%64)&u*(gC&v)
	gE = base.I64_rotl(gD^gA, ae)
	gF = gE + gB + gE&v*(gB<<(uint(g)%64)&u)
	gG = base.I64_rotl(gF^gC, af)
	gH = gG + gD + gG&v*(gD<<(uint(g)%64)&u)
	gI = gz + gH + gz&v*(gH<<(uint(g)%64)&u)
	gJ = base.I64_rotl(gI^gr, ae)
	oy = gJ + gy + gJ&v*(gy<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(G))) = oy
	gK = base.I64_rotl(oy^gz, af)
	*(*int64)(unsafe.Add(a, uint32(lP))) = gK
	oz = gK + gI + gK&v*(gI<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(l4))) = oz
	*(*int64)(unsafe.Add(a, uint32(lR))) = base.I64_rotl(gJ^oz, g)
	gL = gh + ge + gh&v*(ge<<(uint(g)%64)&u)
	gM = base.I64_rotl(gH^gE, g)
	gN = gM + gn + gM&v*(gn<<(uint(g)%64)&u)
	gO = base.I64_rotl(gx^gu, af)
	gP = base.I64_rotl(gN^gO, ad)
	gQ = gL + gP + gL<<(uint(g)%64)&u*(gP&v)
	gR = base.I64_rotl(gQ^gM, ae)
	oA = gR + gN + gR&v*(gN<<(uint(g)%64)&u)
	gS = base.I64_rotl(oA^gP, af)
	*(*int64)(unsafe.Add(a, uint32(lW))) = gS
	*(*int64)(unsafe.Add(a, uint32(lS))) = oA
	oB = gS + gQ + gS&v*(gQ<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(lQ))) = oB
	*(*int64)(unsafe.Add(a, uint32(lY))) = base.I64_rotl(oB^gR, g)
	gT = base.I64_rotl(gL^gf, g)
	gU = gT + gF + gT&v*(gF<<(uint(g)%64)&u)
	gV = base.I64_rotl(gU^gp, ad)
	gW = gO + gv + gO&v*(gv<<(uint(g)%64)&u)
	gX = gV + gW + gV&v*(gW<<(uint(g)%64)&u)
	gY = base.I64_rotl(gX^gT, ae)
	oC = gY + gU + gY&v*(gU<<(uint(g)%64)&u)
	gZ = base.I64_rotl(oC^gV, af)
	*(*int64)(unsafe.Add(a, uint32(lT))) = gZ
	*(*int64)(unsafe.Add(a, uint32(l2))) = oC
	oD = gZ + gX + gZ&v*(gX<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(lX))) = oD
	*(*int64)(unsafe.Add(a, uint32(lN))) = base.I64_rotl(oD^gY, g)
	g0 = base.I64_rotl(gW^gw, g)
	g1 = gg + g0 + gg<<(uint(g)%64)&u*(g0&v)
	g2 = base.I64_rotl(g1^gG, ad)
	g3 = g2 + gq + g2&v*(gq<<(uint(g)%64)&u)
	g4 = base.I64_rotl(g3^g0, ae)
	oE = g4 + g1 + g4&v*(g1<<(uint(g)%64)&u)
	g5 = base.I64_rotl(oE^g2, af)
	*(*int64)(unsafe.Add(a, uint32(l3))) = g5
	*(*int64)(unsafe.Add(a, uint32(lO))) = oE
	oF = g3 + g5 + g5&v*(g3<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(lU))) = oF
	*(*int64)(unsafe.Add(a, uint32(lV))) = base.I64_rotl(g4^oF, g)
	l5 = by + 16
	if l5 != lZ {
		by = l5
		goto U
	}
	base.MemoryCopy(m, aX, L, int32(1024))
	a4 = -1024
V:
	a5 = a4 + aX
	bz = 1024
	l6 = a5 + bz
	qX = *(*int64)(unsafe.Add(a, uint32(l6)))
	a6 = L + bz + a4
	qY = *(*int64)(unsafe.Add(a, uint32(a6+bz)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = qX ^ qY
	l7 = 1032
	l8 = a5 + l7
	qZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	q0 = *(*int64)(unsafe.Add(a, uint32(a6+l7)))
	*(*int64)(unsafe.Add(a, uint32(l8))) = qZ ^ q0
	l9 = 1040
	ma = a5 + l9
	q1 = *(*int64)(unsafe.Add(a, uint32(ma)))
	q2 = *(*int64)(unsafe.Add(a, uint32(a6+l9)))
	*(*int64)(unsafe.Add(a, uint32(ma))) = q1 ^ q2
	mb = 1048
	mc = a5 + mb
	q3 = *(*int64)(unsafe.Add(a, uint32(mc)))
	q4 = *(*int64)(unsafe.Add(a, uint32(a6+mb)))
	*(*int64)(unsafe.Add(a, uint32(mc))) = q3 ^ q4
	md = a4 + 32
	if md != 0 {
		a4 = md
		goto V
	}
	m.G0 = L + 2048
	goto e
	goto e
}
func Fn27499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cV, cW, f, ao, n, o, cX, cY, p, q, cZ, ae, e, r, s, c0 int64
	var L, c1, ap, t, u, c2, c3, P, v, c4, c5, af, w, x, c6, y int64
	var c7, c8, z, A, c9, da, B, db, dc, C, dd, de, D, E, df, dg int64
	var F, G, aL, c, aM, a, aN, aO, d, dh, di, H, I, dj, dk, J int64
	var K, aP, aQ, aR, aS, aT, Q, g, aU, aV, aW, aX, R, h, S, i int64
	var aY, aZ, a0, a1, T, j, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var U, bc, bd, k, be, V, l, bf, bg, bh, bi, bj, bk, W, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, X, bw, bx, by, bz, bA, bB int64
	var bC, bD, Y, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, Z, aa, bO int64
	var bP, bQ, bR, bS, bT, ab, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var ac, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, aw, ad, aq, dl, ag, cs, dm int64
	var dn, ct, ax, do, ar, ay, dp, cu, cv, dq, ah, cw, dr, ds, cx, cy int64
	var dt, ai, du, cz, dv, cA, dw, as, dx, dy, aj, dz, dA, dB, at, dC int64
	var dD, au, dE, dF, ak, dG, dH, dI, av, dJ, dK, cB, az, dL, dM, dN int64
	var dO int64
	var aA, cC, aB, cD, cE, al, O, aC, cF, am, cG, aD, cH, cI, an, aE int32
	var cJ, N, aF, cK, aG, aH, aI, cL, cM, cN, cO, cP, cQ, cR, aJ, aK int32
	var cS, cT, dP, dQ, cU int32
	cV = int64(*(*uint16)(unsafe.Add(b, uint32(l2))))
	aA = 2
	cC = l2 + aA
	cW = int64(*(*uint8)(unsafe.Add(b, uint32(cC))))
	f = 16
	ao = 2031616
	n = cV | cW<<(uint(f)%64)&ao
	aB = 23
	cD = l1 + aB
	cE = *(*int32)(unsafe.Add(b, uint32(cD)))
	al = 5
	O = 2097151
	o = base.I64_extend_i32_u(int32(uint32(cE)>>(uint(al)%32)) & O)
	aC = 21
	cX = int64(*(*uint16)(unsafe.Add(b, uint32(l1+aC))))
	cY = int64(*(*uint8)(unsafe.Add(b, uint32(cD))))
	p = cX | cY<<(uint(f)%64)&ao
	cF = *(*int32)(unsafe.Add(b, uint32(cC)))
	q = base.I64_extend_i32_u(int32(uint32(cF)>>(uint(al)%32)) & O)
	am = 7
	cG = l2 + am
	cZ = int64(*(*uint32)(unsafe.Add(b, uint32(cG))))
	ae = 7
	e = 2097151
	r = int64(uint64(cZ)>>(uint(ae)%64)) & e
	aD = 15
	cH = l1 + aD
	cI = *(*int32)(unsafe.Add(b, uint32(cH)))
	an = 6
	s = base.I64_extend_i32_u(int32(uint32(cI)>>(uint(an)%32)) & O)
	aE = 10
	cJ = *(*int32)(unsafe.Add(b, uint32(l1+aE)))
	N = 24
	aF = 14
	c0 = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aF))))
	L = 8
	c1 = int64(*(*uint8)(unsafe.Add(b, uint32(cH))))
	ap = 1
	t = int64(uint64(base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(N)%32)))|c0<<(uint(L)%64)|c1<<(uint(f)%64))>>(uint(ap)%64)) & e
	cK = *(*int32)(unsafe.Add(b, uint32(l2+aE)))
	aG = 4
	u = base.I64_extend_i32_u(int32(uint32(cK)>>(uint(aG)%32)) & O)
	c2 = int64(*(*uint8)(unsafe.Add(b, uint32(l2+an))))
	c3 = int64(*(*uint8)(unsafe.Add(b, uint32(cG))))
	P = 2
	v = int64(uint64(base.I64_extend_i32_u(int32(uint32(cF)>>(uint(N)%32)))|c2<<(uint(L)%64)|c3<<(uint(f)%64))>>(uint(P)%64)) & e
	aH = 19
	c4 = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aH))))
	aI = 20
	c5 = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aI))))
	af = 3
	w = int64(uint64(base.I64_extend_i32_u(int32(uint32(cI)>>(uint(N)%32)))|c4<<(uint(L)%64)|c5<<(uint(f)%64)) >> (uint(af) % 64))
	cL = l2 + aD
	cM = *(*int32)(unsafe.Add(b, uint32(cL)))
	x = base.I64_extend_i32_u(int32(uint32(cM)>>(uint(an)%32)) & O)
	cN = l1 + am
	c6 = int64(*(*uint32)(unsafe.Add(b, uint32(cN))))
	y = int64(uint64(c6)>>(uint(ae)%64)) & e
	c7 = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aF))))
	c8 = int64(*(*uint8)(unsafe.Add(b, uint32(cL))))
	z = int64(uint64(base.I64_extend_i32_u(int32(uint32(cK)>>(uint(N)%32)))|c7<<(uint(L)%64)|c8<<(uint(f)%64))>>(uint(ap)%64)) & e
	A = base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(aG)%32)) & O)
	c9 = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aH))))
	da = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aI))))
	B = int64(uint64(base.I64_extend_i32_u(int32(uint32(cM)>>(uint(N)%32)))|c9<<(uint(L)%64)|da<<(uint(f)%64)) >> (uint(af) % 64))
	cO = l1 + aA
	cP = *(*int32)(unsafe.Add(b, uint32(cO)))
	db = int64(*(*uint8)(unsafe.Add(b, uint32(l1+an))))
	dc = int64(*(*uint8)(unsafe.Add(b, uint32(cN))))
	C = int64(uint64(base.I64_extend_i32_u(int32(uint32(cP)>>(uint(N)%32)))|db<<(uint(L)%64)|dc<<(uint(f)%64))>>(uint(P)%64)) & e
	dd = int64(*(*uint16)(unsafe.Add(b, uint32(l2+aC))))
	cQ = l2 + aB
	de = int64(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	D = dd | de<<(uint(f)%64)&ao
	E = base.I64_extend_i32_u(int32(uint32(cP)>>(uint(al)%32)) & O)
	df = int64(*(*uint16)(unsafe.Add(b, uint32(l1))))
	dg = int64(*(*uint8)(unsafe.Add(b, uint32(cO))))
	F = df | dg<<(uint(f)%64)&ao
	cR = *(*int32)(unsafe.Add(b, uint32(cQ)))
	G = base.I64_extend_i32_u(int32(uint32(cR)>>(uint(al)%32)) & O)
	aL = p*n + w*q + r*t + u*A + s*v + x*C + z*y + B*E + D*F
	c = -1048576
	aM = aL - c
	a = 21
	aN = n*o + p*q + r*s + t*u + v*w + x*y + z*A + B*C + D*E + F*G + int64(uint64(aM)>>(uint(a)%64))
	aO = aN - c
	d = -2097152
	aJ = 27
	dh = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aJ))))
	aK = 28
	cS = l2 + aK
	di = int64(*(*uint8)(unsafe.Add(b, uint32(cS))))
	H = int64(uint64(base.I64_extend_i32_u(int32(uint32(cR)>>(uint(N)%32)))|dh<<(uint(L)%64)|di<<(uint(f)%64))>>(uint(P)%64)) & e
	cT = l1 + aK
	dP = *(*int32)(unsafe.Add(b, uint32(cT)))
	I = base.I64_extend_i32_u(int32(uint32(dP) >> (uint(am) % 32)))
	dj = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aJ))))
	dk = int64(*(*uint8)(unsafe.Add(b, uint32(cT))))
	J = int64(uint64(base.I64_extend_i32_u(int32(uint32(cE)>>(uint(N)%32)))|dj<<(uint(L)%64)|dk<<(uint(f)%64))>>(uint(P)%64)) & e
	dQ = *(*int32)(unsafe.Add(b, uint32(cS)))
	K = base.I64_extend_i32_u(int32(uint32(dQ) >> (uint(am) % 32)))
	aP = o*K + G*I + H*J
	aQ = aP - c
	aR = H*I + J*K + int64(uint64(aQ)>>(uint(a)%64))
	aS = aR - c
	aT = 562949951324160
	Q = aR - aS&aT
	g = 666643
	aU = o*G + B*I + D*J + w*K + p*H
	aV = aU - c
	aW = D*I + G*J + p*K + o*H + int64(uint64(aV)>>(uint(a)%64))
	aX = aW - c
	R = aP - aQ&aT + int64(uint64(aX)>>(uint(a)%64))
	h = 470296
	S = aW - aX&d
	i = 654183
	aY = z*I + x*J + o*B + w*G + p*D + t*K + s*H
	aZ = aY - c
	a0 = B*J + x*I + p*G + o*D + s*K + w*H + int64(uint64(aZ)>>(uint(a)%64))
	a1 = a0 - c
	T = aU - aV&d + int64(uint64(a1)>>(uint(a)%64))
	j = -997805
	a2 = n*s + q*t + r*y + u*C + v*A + x*F + z*E
	a3 = a2 - c
	a4 = n*w + s*q + r*A + u*y + t*v + x*E + z*C + B*F + int64(uint64(a3)>>(uint(a)%64))
	a5 = a4 - c
	a6 = aL + int64(uint64(a5)>>(uint(a)%64)) - aM&d + R*g + S*h + T*i
	a7 = a6 - c
	a8 = aN - aO&d + Q*g + R*h + S*i + T*j + a7>>(uint(a)%64)
	a9 = a8 - c
	ba = I * K
	bb = ba - c
	U = ba - bb&2251799811588096 + int64(uint64(aS)>>(uint(a)%64))
	bc = n*J + o*q + r*w + s*u + p*v + x*A + z*t + y*B + G*E + C*D + H*F
	bd = bc - c
	k = 136657
	be = U*g + int64(uint64(aO)>>(uint(a)%64)) + Q*h + bc + R*i + S*j - bd&d + T*k
	V = int64(uint64(bb) >> (uint(a) % 64))
	l = -683901
	bf = u*J + r*I + p*x + o*z + w*B + t*G + s*D + y*K + A*H
	bg = bf - c
	bh = o*x + u*I + z*J + p*B + s*G + w*D + A*K + t*H + int64(uint64(bg)>>(uint(a)%64))
	bi = bh - c
	bj = aY + V*l - aZ&d + int64(uint64(bi)>>(uint(a)%64))
	bk = bj - c
	W = a0 - a1&d + bk>>(uint(a)%64)
	bl = be - c
	bm = a9>>(uint(a)%64) + be + W*l - bl&d
	bn = bm - c
	bo = o*r + q*I + p*u + v*J + s*x + w*z + t*B + y*G + A*D + E*K + C*H
	bp = bo - c
	bq = o*u + r*J + v*I + w*x + p*z + s*B + A*G + t*D + C*K + y*H + int64(uint64(bp)>>(uint(a)%64))
	br = bq - c
	bs = bf + V*j + U*k + Q*l - bg&d + int64(uint64(br)>>(uint(a)%64))
	bt = bs - c
	bu = U*l + V*k + bh - bi&d + bt>>(uint(a)%64)
	bv = bu - c
	X = bj - bk&d + bv>>(uint(a)%64)
	bw = n*A + q*y + r*E + u*F + v*C
	bx = bw - c
	by = n*t + q*A + r*C + u*E + v*y + z*F + int64(uint64(bx)>>(uint(a)%64))
	bz = by - c
	bA = a2 - a3&d + int64(uint64(bz)>>(uint(a)%64)) + T*g
	bB = bA - c
	bC = a4 - a5&d + S*g + T*h + bB>>(uint(a)%64)
	bD = bC - c
	Y = bu - bv&d
	bE = a6 - a7&d + bD>>(uint(a)%64) + W*j + X*k + Y*l
	bF = bE - c
	bG = a8 - a9&d + W*k + X*l + bF>>(uint(a)%64)
	bH = bG - c
	bI = n*I + q*J + p*r + u*w + o*v + x*t + s*z + A*B + C*G + y*D + F*K + H*E + int64(uint64(bd)>>(uint(a)%64))
	bJ = bI - c
	bK = U*i + V*h + Q*j + bo + R*k + S*l - bp&d + int64(uint64(bJ)>>(uint(a)%64))
	bL = bK - c
	bM = U*j + V*i + Q*k + R*l + bq - br&d + bL>>(uint(a)%64)
	bN = bM - c
	Z = bs - bt&d + bN>>(uint(a)%64)
	aa = bM - bN&d
	bO = bA - bB&d + W*h + X*i + Y*j + Z*k + aa*l
	bP = bO - c
	bQ = bC - bD&d + W*i + X*j + Y*k + Z*l + bP>>(uint(a)%64)
	bR = bQ - c
	bS = U*h + V*g + Q*i + R*j + S*k + bI + T*l - bJ&d + bl>>(uint(a)%64)
	bT = bS - c
	ab = bK - bL&d + bT>>(uint(a)%64)
	bU = n*C + q*E + v*F
	bV = bU - c
	bW = n*y + q*C + r*F + v*E + int64(uint64(bV)>>(uint(a)%64))
	bX = bW - c
	bY = bw - bx&d + int64(uint64(bX)>>(uint(a)%64)) + X*g + Y*h + ab*k + Z*i + aa*j
	bZ = bY - c
	b0 = by - bz&d + W*g + X*h + Y*i + ab*l + Z*j + aa*k + bZ>>(uint(a)%64)
	b1 = b0 - c
	b2 = bS - bT&d + bn>>(uint(a)%64)
	b3 = b2 - c
	ac = b3 >> (uint(a) % 64)
	b4 = n * F
	b5 = b4 - c
	b6 = q*F + n*E + int64(uint64(b5)>>(uint(a)%64))
	b7 = b6 - c
	b8 = 35184369991680
	b9 = bU + int64(uint64(b7)>>(uint(a)%64)) - bV&b8 + ab*i + Z*g + aa*h
	ca = b9 - c
	cb = bW - bX&d + Y*g + ab*j + Z*h + aa*i + ca>>(uint(a)%64)
	cc = cb - c
	cd = b4 - b5&8796090925056 + ab*g
	ce = cd - c
	cf = b6 - b7&b8 + ab*h + aa*g + ce>>(uint(a)%64)
	cg = cf - c
	ch = cd - ce&d + ac*g
	ci = cf + ac*h - cg&d + ch>>(uint(a)%64)
	cj = b9 + ac*i - ca&d + cg>>(uint(a)%64) + ci>>(uint(a)%64)
	ck = cb + ac*j - cc&d + cj>>(uint(a)%64)
	cl = bY + ac*k - bZ&d + cc>>(uint(a)%64) + ck>>(uint(a)%64)
	cm = b0 + ac*l - b1&d + cl>>(uint(a)%64)
	cn = bO - bP&d + b1>>(uint(a)%64) + cm>>(uint(a)%64)
	co = bQ - bR&d + cn>>(uint(a)%64)
	cp = bE - bF&d + bR>>(uint(a)%64) + co>>(uint(a)%64)
	cq = bG - bH&d + cp>>(uint(a)%64)
	cr = bm - bn&d + bH>>(uint(a)%64) + cq>>(uint(a)%64)
	aw = cr>>(uint(a)%64) + (b2 - b3&d)
	ad = aw >> (uint(a) % 64)
	aq = ad*g + ch&e
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aq)
	cU = 1
	dl = int64(uint64(aq) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+cU))) = uint8(dl)
	ag = ad*h + ci&e + aq>>(uint(a)%64)
	cs = 11
	dm = int64(uint64(ag) >> (uint(cs) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aG))) = uint8(dm)
	dn = int64(uint64(ag) >> (uint(af) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+3))) = uint8(dn)
	ct = 31
	ax = 5
	do = int64(uint64(aq)>>(uint(f)%64))&ct | ag<<(uint(ax)%64)
	*(*uint8)(unsafe.Add(b, uint32(l0+aA))) = uint8(do)
	ar = ad*i + cj&e + ag>>(uint(a)%64)
	ay = 6
	dp = int64(uint64(ar) >> (uint(ay) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+an))) = uint8(dp)
	cu = 1572864
	cv = 19
	dq = ar<<(uint(P)%64) | int64(uint64(ag&cu)>>(uint(cv)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+al))) = uint8(dq)
	ah = ad*j + ck&e + ar>>(uint(a)%64)
	cw = 9
	dr = int64(uint64(ah) >> (uint(cw) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+9))) = uint8(dr)
	ds = int64(uint64(ah) >> (uint(ap) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(ds)
	cx = 2080768
	cy = 14
	dt = ah<<(uint(ae)%64) | int64(uint64(ar&cx)>>(uint(cy)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+am))) = uint8(dt)
	ai = ad*k + cl&e + ah>>(uint(a)%64)
	du = int64(uint64(ai) >> 12)
	*(*uint8)(unsafe.Add(b, uint32(l0+12))) = uint8(du)
	cz = 4
	dv = int64(uint64(ai) >> (uint(cz) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+11))) = uint8(dv)
	cA = 17
	dw = ai<<(uint(cz)%64) | int64(uint64(ah&1966080)>>(uint(cA)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aE))) = uint8(dw)
	as = ad*l + cm&e + ai>>(uint(a)%64)
	dx = int64(uint64(as) >> (uint(ae) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aF))) = uint8(dx)
	dy = as<<(uint(ap)%64) | int64(uint64(ai&1048576)>>20)
	*(*uint8)(unsafe.Add(b, uint32(l0+13))) = uint8(dy)
	aj = cn&e + as>>(uint(a)%64)
	dz = int64(uint64(aj) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(l0+17))) = uint8(dz)
	dA = int64(uint64(aj) >> (uint(P) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+16))) = uint8(dA)
	dB = aj<<(uint(ay)%64) | int64(uint64(as&2064384)>>15)
	*(*uint8)(unsafe.Add(b, uint32(l0+aD))) = uint8(dB)
	at = co&e + aj>>(uint(a)%64)
	dC = int64(uint64(at) >> 13)
	*(*uint8)(unsafe.Add(b, uint32(l0+aI))) = uint8(dC)
	dD = int64(uint64(at) >> (uint(ax) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aH))) = uint8(dD)
	au = cp&e + at>>(uint(a)%64)
	*(*uint8)(unsafe.Add(b, uint32(l0+aC))) = uint8(au)
	dE = at<<(uint(af)%64) | int64(uint64(aj&1835008)>>18)
	*(*uint8)(unsafe.Add(b, uint32(l0+18))) = uint8(dE)
	dF = int64(uint64(au) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+22))) = uint8(dF)
	ak = cq&e + au>>(uint(a)%64)
	dG = int64(uint64(ak) >> (uint(cs) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+25))) = uint8(dG)
	dH = int64(uint64(ak) >> (uint(af) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+N))) = uint8(dH)
	dI = int64(uint64(au)>>(uint(f)%64))&ct | ak<<(uint(ax)%64)
	*(*uint8)(unsafe.Add(b, uint32(l0+aB))) = uint8(dI)
	av = cr&e + ak>>(uint(a)%64)
	dJ = int64(uint64(av) >> (uint(ay) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aJ))) = uint8(dJ)
	dK = av<<(uint(P)%64) | int64(uint64(ak&cu)>>(uint(cv)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+26))) = uint8(dK)
	cB = av >> (uint(a) % 64)
	az = cB + aw&e
	dL = int64(uint64(az) >> (uint(cA) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+31))) = uint8(dL)
	dM = int64(uint64(az) >> (uint(cw) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+30))) = uint8(dM)
	dN = az<<(uint(ae)%64) | int64(uint64(av&cx)>>(uint(cy)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aK))) = uint8(dN)
	dO = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(cB)+base.I32_wrap_i64(aw)) >> (uint(cU) % 32)))
	*(*uint8)(unsafe.Add(b, uint32(l0+29))) = uint8(dO)
	return
}
