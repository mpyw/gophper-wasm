//go:build !arm64 && !amd64

package p53

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p52"
	"unsafe"
)

func Fn2171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dk, o, e, f, g, h, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, u, bc, U, bd, V, be, W, bf, X, bg int32
	var Y, bh, E, bi, F, bj, Z, bk, bl, bm, aa, bn, ab, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, ca, bz, cb, cc, ac, p, q, ad int32
	var n, r, ae, d, af, G, ag, ah, i, dl, cd, dm, j, b, dn, k int32
	var do, l, dp, ce, v, ai, aj, dq, dr, ds, dt, cf, ak, al, du, dv int32
	var dw, dx, cg, am, an, dy, dz, dA, dB, ch, ao, ap, aq, ar, as, at int32
	var dC, dD, dE, dF, ci, au, av, dG, dH, dI, dJ, cj, aw, ax, dK, dL int32
	var dM, dN, ck, ay, az, dO, dP, dQ, dR, cl, aA, dS, dT, dU, dV, cm int32
	var aB, dW, dX, dY, dZ, cn, aC, d0, d1, d2, d3, co, aD, d4, d5, d6 int32
	var d7, cp, aE, d8, d9, ea, eb, cq, aF, ec, ed, ee, ef, cr, aG, eg int32
	var eh, ei, ej, cs, aH, ek, el, em, en, ct, aI, eo, ep, eq, er, cu int32
	var aJ, es, et, eu, ev, cv, aK, ew, ex, ey, ez, cw, aL, eA, eB, eC int32
	var eD, cx, aM, eE, eF, eG, eH, cy, aN, eI, eJ, eK, eL, cz, aO, eM int32
	var eN, eO, eP, cA, aP, eQ, eR, eS, eT, cB, aQ, eU, eV, eW, eX, cC int32
	var aR, eY, eZ, e0, e1, cD, aS, e2, e3, e4, e5, cE, aT, e6, e7, e8 int32
	var e9, cF, aU, fa, fb, fc, fd, cG, aV, fe, ff, fg, fh, cH, aW, fi int32
	var fj, fk, fl, cI, aX, fm, fn, fo, fp, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, s, c, aY, w, H, cX, x, bA, bB int32
	var cY, bC, bD, bE, bF, y, bG, bH, cZ, aZ, a0, bI, t, c0, c1, a1 int32
	var bJ, a2, c2, bK, c3, a3, c4, I, z, a4, bL, a5, bM, bN, c5, c6 int32
	var bO, bP, c7, a6, c8, bQ, bR, J, c9, a7, da, db, dc, dd, K, de int32
	var df, A, a8, B, dg, dh, bS, a9, di, L, bT, N, O, ba, P, C int32
	var Q, R, bb, S, T, D, dj int32
	dk = m.G0
	o = dk - 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = e + 3072
	g = e + 2048
	h = e + 1024
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = 0
	bd = bX
	be = b3
	bf = b4
	bg = b5
	bh = b6
	bi = bY
	bj = bZ
	bk = bU
	bm = b0
	bn = bV
	bo = bW
	bq = b1
	bs = b9
	bu = b2
	bw = b7
	by = b8
	bz = -2
	u = bc
	U = bd
	V = be
	W = bf
	X = bg
	Y = bh
	E = bi
	F = bj
	Z = bk
	bl = bm
	aa = bn
	ab = bo
	bp = bq
	br = bs
	bt = bu
	bv = bw
	bx = by
	ca = bz
a:
	cb = l0 + u
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ac = U ^ X
	p = 16
	q = 16711680
	ad = V ^ F
	n = 8
	r = 65280
	ae = bp ^ br
	d = 255
	af = aa ^ bv
	G = 24
	ag = ac<<(uint(p)%32)&q | (ad<<(uint(n)%32)&r | ae&d) | af<<(uint(G)%32)
	ah = cc + ag
	i = 2
	dl = *(*int32)(unsafe.Add(a, uint32(e+ah&d<<(uint(i)%32))))
	cd = 4
	dm = *(*int32)(unsafe.Add(a, uint32(cb+cd)))
	j = 6
	b = 1020
	dn = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ah)>>(uint(j)%32))&b)))
	k = 14
	do = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ah)>>(uint(k)%32))&b)))
	l = 22
	dp = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ah)>>(uint(l)%32))&b)))
	ce = dl ^ dm ^ dn ^ do ^ dp
	v = -16777216
	ai = af<<(uint(p)%32)&v | (ac<<(uint(n)%32)&q | (ad&r | int32(uint32(ae)>>(uint(n)%32))&d))
	aj = ce + ai
	dq = *(*int32)(unsafe.Add(a, uint32(e+aj&d<<(uint(i)%32))))
	dr = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aj)>>(uint(j)%32))&b)))
	ds = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aj)>>(uint(k)%32))&b)))
	dt = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aj)>>(uint(l)%32))&b)))
	cf = dq ^ dr ^ ds ^ dt ^ cc
	ak = af<<(uint(n)%32)&v | (ac&q | (int32(uint32(ad)>>(uint(n)%32))&r | int32(uint32(ae)>>(uint(p)%32))&d))
	al = cf + ak
	du = *(*int32)(unsafe.Add(a, uint32(e+al&d<<(uint(i)%32))))
	dv = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(al)>>(uint(j)%32))&b)))
	dw = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(al)>>(uint(k)%32))&b)))
	dx = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(al)>>(uint(l)%32))&b)))
	cg = du ^ dv ^ dw ^ dx ^ ce
	am = af&v | (int32(uint32(ac)>>(uint(n)%32))&q | (int32(uint32(ad)>>(uint(p)%32))&r | int32(uint32(ae)>>(uint(G)%32))))
	an = cg + am
	dy = *(*int32)(unsafe.Add(a, uint32(e+an&d<<(uint(i)%32))))
	dz = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(an)>>(uint(j)%32))&b)))
	dA = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(an)>>(uint(k)%32))&b)))
	dB = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(an)>>(uint(l)%32))&b)))
	ch = dy ^ dz ^ dA ^ dB ^ cf
	ao = Y ^ ab
	ap = W ^ E
	aq = bl ^ bt
	ar = Z ^ bx
	as = ao<<(uint(p)%32)&q | (ap<<(uint(n)%32)&r | aq&d) | ar<<(uint(G)%32)
	at = ch + as
	dC = *(*int32)(unsafe.Add(a, uint32(e+at&d<<(uint(i)%32))))
	dD = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(at)>>(uint(j)%32))&b)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(at)>>(uint(k)%32))&b)))
	dF = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(at)>>(uint(l)%32))&b)))
	ci = dC ^ dD ^ dE ^ dF ^ cg
	au = ar<<(uint(p)%32)&v | (ao<<(uint(n)%32)&q | (ap&r | int32(uint32(aq)>>(uint(n)%32))&d))
	av = ci + au
	dG = *(*int32)(unsafe.Add(a, uint32(e+av&d<<(uint(i)%32))))
	dH = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(av)>>(uint(j)%32))&b)))
	dI = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(av)>>(uint(k)%32))&b)))
	dJ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(av)>>(uint(l)%32))&b)))
	cj = dG ^ dH ^ dI ^ dJ ^ ch
	aw = ar<<(uint(n)%32)&v | (ao&q | (int32(uint32(ap)>>(uint(n)%32))&r | int32(uint32(aq)>>(uint(p)%32))&d))
	ax = cj + aw
	dK = *(*int32)(unsafe.Add(a, uint32(e+ax&d<<(uint(i)%32))))
	dL = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ax)>>(uint(j)%32))&b)))
	dM = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ax)>>(uint(k)%32))&b)))
	dN = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ax)>>(uint(l)%32))&b)))
	ck = dK ^ dL ^ dM ^ dN ^ ci
	ay = ar&v | (int32(uint32(ao)>>(uint(n)%32))&q | (int32(uint32(ap)>>(uint(p)%32))&r | int32(uint32(aq)>>(uint(G)%32))))
	az = ck + ay
	dO = *(*int32)(unsafe.Add(a, uint32(e+az&d<<(uint(i)%32))))
	dP = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(az)>>(uint(j)%32))&b)))
	dQ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(az)>>(uint(k)%32))&b)))
	dR = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(az)>>(uint(l)%32))&b)))
	cl = dO ^ dP ^ dQ ^ dR ^ cj
	aA = cl + ag
	dS = *(*int32)(unsafe.Add(a, uint32(e+aA&d<<(uint(i)%32))))
	dT = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aA)>>(uint(j)%32))&b)))
	dU = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aA)>>(uint(k)%32))&b)))
	dV = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aA)>>(uint(l)%32))&b)))
	cm = dS ^ dT ^ dU ^ dV ^ ck
	aB = cm + ai
	dW = *(*int32)(unsafe.Add(a, uint32(e+aB&d<<(uint(i)%32))))
	dX = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aB)>>(uint(j)%32))&b)))
	dY = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aB)>>(uint(k)%32))&b)))
	dZ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aB)>>(uint(l)%32))&b)))
	cn = dW ^ dX ^ dY ^ dZ ^ cl
	aC = cn + ak
	d0 = *(*int32)(unsafe.Add(a, uint32(e+aC&d<<(uint(i)%32))))
	d1 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aC)>>(uint(j)%32))&b)))
	d2 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aC)>>(uint(k)%32))&b)))
	d3 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aC)>>(uint(l)%32))&b)))
	co = d0 ^ d1 ^ d2 ^ d3 ^ cm
	aD = co + am
	d4 = *(*int32)(unsafe.Add(a, uint32(e+aD&d<<(uint(i)%32))))
	d5 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aD)>>(uint(j)%32))&b)))
	d6 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aD)>>(uint(k)%32))&b)))
	d7 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aD)>>(uint(l)%32))&b)))
	cp = d4 ^ d5 ^ d6 ^ d7 ^ cn
	aE = cp + as
	d8 = *(*int32)(unsafe.Add(a, uint32(e+aE&d<<(uint(i)%32))))
	d9 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aE)>>(uint(j)%32))&b)))
	ea = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aE)>>(uint(k)%32))&b)))
	eb = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aE)>>(uint(l)%32))&b)))
	cq = d8 ^ d9 ^ ea ^ eb ^ co
	aF = cq + au
	ec = *(*int32)(unsafe.Add(a, uint32(e+aF&d<<(uint(i)%32))))
	ed = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aF)>>(uint(j)%32))&b)))
	ee = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aF)>>(uint(k)%32))&b)))
	ef = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aF)>>(uint(l)%32))&b)))
	cr = ec ^ ed ^ ee ^ ef ^ cp
	aG = cr + aw
	eg = *(*int32)(unsafe.Add(a, uint32(e+aG&d<<(uint(i)%32))))
	eh = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aG)>>(uint(j)%32))&b)))
	ei = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aG)>>(uint(k)%32))&b)))
	ej = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aG)>>(uint(l)%32))&b)))
	cs = eg ^ eh ^ ei ^ ej ^ cq
	aH = cs + ay
	ek = *(*int32)(unsafe.Add(a, uint32(e+aH&d<<(uint(i)%32))))
	el = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>(uint(j)%32))&b)))
	em = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aH)>>(uint(k)%32))&b)))
	en = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aH)>>(uint(l)%32))&b)))
	ct = ek ^ el ^ em ^ en ^ cr
	aI = ct + ag
	eo = *(*int32)(unsafe.Add(a, uint32(e+aI&d<<(uint(i)%32))))
	ep = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aI)>>(uint(j)%32))&b)))
	eq = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aI)>>(uint(k)%32))&b)))
	er = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aI)>>(uint(l)%32))&b)))
	cu = eo ^ ep ^ eq ^ er ^ cs
	aJ = cu + ai
	es = *(*int32)(unsafe.Add(a, uint32(e+aJ&d<<(uint(i)%32))))
	et = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b)))
	eu = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b)))
	ev = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b)))
	cv = es ^ et ^ eu ^ ev ^ ct
	aK = cv + ak
	ew = *(*int32)(unsafe.Add(a, uint32(e+aK&d<<(uint(i)%32))))
	ex = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aK)>>(uint(j)%32))&b)))
	ey = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aK)>>(uint(k)%32))&b)))
	ez = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aK)>>(uint(l)%32))&b)))
	cw = ew ^ ex ^ ey ^ ez ^ cu
	aL = cw + am
	eA = *(*int32)(unsafe.Add(a, uint32(e+aL&d<<(uint(i)%32))))
	eB = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aL)>>(uint(j)%32))&b)))
	eC = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aL)>>(uint(k)%32))&b)))
	eD = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aL)>>(uint(l)%32))&b)))
	cx = eA ^ eB ^ eC ^ eD ^ cv
	aM = cx + as
	eE = *(*int32)(unsafe.Add(a, uint32(e+aM&d<<(uint(i)%32))))
	eF = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aM)>>(uint(j)%32))&b)))
	eG = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aM)>>(uint(k)%32))&b)))
	eH = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aM)>>(uint(l)%32))&b)))
	cy = eE ^ eF ^ eG ^ eH ^ cw
	aN = cy + au
	eI = *(*int32)(unsafe.Add(a, uint32(e+aN&d<<(uint(i)%32))))
	eJ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aN)>>(uint(j)%32))&b)))
	eK = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aN)>>(uint(k)%32))&b)))
	eL = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aN)>>(uint(l)%32))&b)))
	cz = eI ^ eJ ^ eK ^ eL ^ cx
	aO = cz + aw
	eM = *(*int32)(unsafe.Add(a, uint32(e+aO&d<<(uint(i)%32))))
	eN = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aO)>>(uint(j)%32))&b)))
	eO = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aO)>>(uint(k)%32))&b)))
	eP = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aO)>>(uint(l)%32))&b)))
	cA = eM ^ eN ^ eO ^ eP ^ cy
	aP = cA + ay
	eQ = *(*int32)(unsafe.Add(a, uint32(e+aP&d<<(uint(i)%32))))
	eR = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aP)>>(uint(j)%32))&b)))
	eS = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aP)>>(uint(k)%32))&b)))
	eT = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aP)>>(uint(l)%32))&b)))
	cB = eQ ^ eR ^ eS ^ eT ^ cz
	aQ = cB + ay
	eU = *(*int32)(unsafe.Add(a, uint32(e+aQ&d<<(uint(i)%32))))
	eV = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b)))
	eW = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b)))
	eX = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b)))
	cC = eU ^ eV ^ eW ^ eX ^ cA
	aR = cC + aw
	eY = *(*int32)(unsafe.Add(a, uint32(e+aR&d<<(uint(i)%32))))
	eZ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aR)>>(uint(j)%32))&b)))
	e0 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aR)>>(uint(k)%32))&b)))
	e1 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aR)>>(uint(l)%32))&b)))
	cD = eY ^ eZ ^ e0 ^ e1 ^ cB
	aS = cD + au
	e2 = *(*int32)(unsafe.Add(a, uint32(e+aS&d<<(uint(i)%32))))
	e3 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aS)>>(uint(j)%32))&b)))
	e4 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aS)>>(uint(k)%32))&b)))
	e5 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aS)>>(uint(l)%32))&b)))
	cE = e2 ^ e3 ^ e4 ^ e5 ^ cC
	aT = cE + as
	e6 = *(*int32)(unsafe.Add(a, uint32(e+aT&d<<(uint(i)%32))))
	e7 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aT)>>(uint(j)%32))&b)))
	e8 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aT)>>(uint(k)%32))&b)))
	e9 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aT)>>(uint(l)%32))&b)))
	cF = e6 ^ e7 ^ e8 ^ e9 ^ cD
	aU = cF + am
	fa = *(*int32)(unsafe.Add(a, uint32(e+aU&d<<(uint(i)%32))))
	fb = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aU)>>(uint(j)%32))&b)))
	fc = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>(uint(k)%32))&b)))
	fd = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aU)>>(uint(l)%32))&b)))
	cG = fa ^ fb ^ fc ^ fd ^ cE
	aV = cG + ak
	fe = *(*int32)(unsafe.Add(a, uint32(e+aV&d<<(uint(i)%32))))
	ff = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aV)>>(uint(j)%32))&b)))
	fg = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aV)>>(uint(k)%32))&b)))
	fh = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aV)>>(uint(l)%32))&b)))
	cH = fe ^ ff ^ fg ^ fh ^ cF
	aW = cH + ai
	fi = *(*int32)(unsafe.Add(a, uint32(e+aW&d<<(uint(i)%32))))
	fj = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aW)>>(uint(j)%32))&b)))
	fk = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aW)>>(uint(k)%32))&b)))
	fl = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aW)>>(uint(l)%32))&b)))
	cI = fi ^ fj ^ fk ^ fl ^ cG
	aX = cI + ag
	fm = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aX)>>(uint(l)%32))&b)))
	fn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aX)>>(uint(k)%32))&b)))
	fo = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aX)>>(uint(j)%32))&b)))
	fp = *(*int32)(unsafe.Add(a, uint32(e+aX&d<<(uint(i)%32))))
	cJ = u + o
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ+cd))) = fm ^ (fn ^ (fp ^ fo)) ^ cH
	if u == G {
		goto b
	}
	cK = E ^ bl
	cL = F ^ br
	if u != 8 {
		goto c
	}
	cM = -16711936
	cN = 16711935
	cO = aa ^ 16776960
	cP = ab ^ cN
	cQ = U ^ cN
	cR = E ^ cM
	cS = cL ^ 255
	cT = Z ^ -16776961
	cU = F ^ cM
	cV = cK ^ -16711681
d:
	cW = ca + 2
	if uint32(cW) < 6 {
		bc = u + 8
		bd = cO
		be = bv
		bf = bx
		bg = V ^ bp
		bh = W ^ bt
		bi = cP
		bj = cQ
		bk = cV
		bm = cR
		bn = cS
		bo = cT
		bq = X
		bs = cU
		bu = Y
		bw = V ^ X
		by = W ^ Y
		bz = cW
		u = bc
		U = bd
		V = be
		W = bf
		X = bg
		Y = bh
		E = bi
		F = bj
		Z = bk
		bl = bm
		aa = bn
		ab = bo
		bp = bq
		br = bs
		bt = bu
		bv = bw
		bx = by
		ca = bz
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(o)+28))
	c = 16
	aY = int32(uint32(s) >> (uint(c) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(o)+24))
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cX = int32(uint32(H) >> (uint(c) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = x << (uint(c) % 32)
	bB = cX | bA
	cY = w ^ (bB ^ b3)
	bC = int32(uint32(x) >> (uint(c) % 32))
	bD = (aY^(cY^bC^x^H))<<(uint(c)%32) ^ b0
	bE = s ^ b2
	bF = bD ^ int32(uint32(bE)>>(uint(c)%32))
	y = 65535
	bG = w ^ b1
	bH = int32(uint32(bG)>>(uint(c)%32)) ^ b9
	cZ = bE << (uint(c) % 32)
	aZ = bH ^ cZ
	a0 = int32(uint32(aZ) >> (uint(c) % 32))
	bI = bH << (uint(c) % 32)
	t = -65536
	c0 = aZ & t
	c1 = a0 | bI ^ c0
	a1 = int32(uint32(w) >> (uint(c) % 32))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = bJ << (uint(c) % 32)
	c2 = H << (uint(c) % 32)
	bK = H & y
	c3 = a2 ^ (c2 ^ (bK ^ (b4 ^ x&y ^ bB ^ w)))
	a3 = int32(uint32(bJ) >> (uint(c) % 32))
	c4 = (a1^(c3^a3)^aY^s)<<(uint(c)%32) ^ bZ
	I = w << (uint(c) % 32)
	z = c4 ^ int32(uint32(I^(cY^a2)^s)>>(uint(c)%32))
	a4 = int32(uint32(c4) >> (uint(c) % 32))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = bL << (uint(c) % 32)
	bM = x & t
	bN = int32(uint32(bL) >> (uint(c) % 32))
	c5 = a5 ^ (bM ^ (s&t ^ b6 ^ bA ^ bC) ^ bK ^ bJ ^ a3) ^ bN
	c6 = aY ^ a1
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bP = int32(uint32(bO) >> (uint(c) % 32))
	c7 = (c5^(c6^bP))<<(uint(c)%32) ^ bX
	a6 = int32(uint32(c7) >> (uint(c) % 32))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bQ = c8 << (uint(c) % 32)
	bR = bO << (uint(c) % 32)
	J = s << (uint(c) % 32)
	c9 = int32(uint32(bQ^(I^(c5^bR)^J))>>(uint(c)%32)) ^ bW
	a7 = c9 << (uint(c) % 32)
	da = int32(uint32(c8) >> (uint(c) % 32))
	db = b8 ^ (bM | s&y) ^ a1 ^ bA ^ bK ^ c2 ^ a3 ^ a5 ^ bO ^ bP ^ bQ ^ da
	dc = (db^aY)<<(uint(c)%32) ^ bV
	dd = w ^ b7 ^ x ^ cX ^ a2 ^ bL ^ bN
	K = dc ^ int32(uint32(I^(dd^bR^bQ)^J)>>(uint(c)%32))
	de = bB ^ H&t ^ b5 ^ bM ^ bC ^ a2 ^ a3
	df = (de^(s^c6^bN))<<(uint(c)%32) ^ bY
	A = df ^ int32(uint32(I^(a5^c3)^J)>>(uint(c)%32))
	a8 = A << (uint(c) % 32)
	B = K << (uint(c) % 32)
	dg = (dd ^ bP ^ da ^ a1) << (uint(c) % 32)
	dh = J ^ db
	bS = bG&t ^ bG<<(uint(c)%32) | int32(uint32(dh)>>(uint(c)%32)) ^ bU
	a9 = dg ^ (cZ ^ (dh^bE)&t) ^ bS
	di = a9 & t
	L = int32(uint32(a9) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF&y ^ c1 ^ z ^ a4 ^ a6 ^ a7 ^ K ^ a8 ^ B ^ di ^ L
	bT = bS & y
	N = c7 ^ int32(uint32(I^(a5^de)^J^bR)>>(uint(c)%32))
	O = int32(uint32(bD) >> (uint(c) % 32))
	ba = bD & t
	P = z << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bT ^ (N ^ (O ^ (ba ^ c1) ^ a4 ^ z ^ a6) ^ a7 ^ P ^ a8 ^ B) ^ L
	C = bS << (uint(c) % 32)
	Q = N << (uint(c) % 32)
	R = int32(uint32(df) >> (uint(c) % 32))
	bb = bF << (uint(c) % 32)
	S = dg ^ c9
	T = int32(uint32(S) >> (uint(c) % 32))
	D = int32(uint32(dc) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C ^ (Q ^ (R ^ (bb ^ (O ^ (bH&y | bI) ^ ba) ^ P) ^ A) ^ T ^ K ^ D ^ bT) ^ L
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0 | bb ^ bF ^ a4 ^ z ^ S ^ R ^ A ^ Q ^ T ^ D ^ a8 ^ B ^ C
	dj = bI ^ c0
	*(*int32)(unsafe.Add(a, uint32(l0))) = O ^ (dj | a0) ^ ba ^ S ^ P ^ R ^ Q ^ T ^ D ^ C ^ bT ^ L
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aZ ^ a0 ^ O ^ bb ^ N ^ S ^ P ^ R ^ A ^ Q ^ T ^ D ^ B ^ C ^ a9
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z ^ aZ ^ a4 ^ N ^ a6 ^ a7 ^ S ^ A ^ T ^ D ^ K ^ a8 ^ B ^ C ^ a9
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bb ^ dj | O ^ ba ^ z ^ a6 ^ N ^ a7 ^ P ^ R ^ A ^ Q ^ D ^ K ^ B ^ C ^ L ^ di
	return
c:
	cO = aa
	cP = ab
	cQ = U
	cR = E
	cS = cL
	cT = Z
	cU = F
	cV = cK
	goto d
}
func Fn2291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ih, b, bR, c, C, bb, bS, bT, bc, bd, bU, ii, q, bV, be, bW int32
	var aa, n, k, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, bf, b8 int32
	var b9, bg, o, l, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, bh, p int32
	var ij, r, ck, cl, cm, e, h, ik, cn, bi, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, il, im, in, io, ip, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var d, bj, bk, bl, bm, bn, bo, bp, bq, iq, ir, is, it, iu, iv, iw int64
	var ix, br, bs, bt, bu, bv, bw, bx, by, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, iy, c0, s, t, c1, iz, c2, c3, c4, c5, iA, c6, c7 int64
	var iB, c8, c9, da, db, iC, dc, dd, iD, de, df, dg, dh, iE, di, dj int64
	var iF, dk, dl, bz, bA, bB, bC, bD, bE, bF, bG, u, v, dm, dn, do int64
	var dp, dq, dr, ds, dt, bH, bI, bJ, bK, bL, bM, bN, bO, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, iG, dE, w, x, dF, iH, dG, dH, dI int64
	var dJ, iI, dK, dL, iJ, dM, dN, dO, dP, iK, dQ, dR, iL, dS, dT, dU int64
	var dV, iM, dW, dX, iN, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, iO, iP, iQ, iR, iS, iT, eg, eh, ei int64
	var ej, ek, el, iU, em, en, iV, eo, D, y, ad, ep, iW, iX, eq, ae int64
	var er, es, et, eu, ev, ew, ex, iY, ey, E, z, af, ez, iZ, eA, ag int64
	var eB, eC, eD, eE, eF, eG, eH, i0, eI, F, A, ah, eJ, i1, eK, ai int64
	var eL, eM, eN, eO, eP, eQ, eR, i2, eS, G, B, aj, eT, i3, eU, ak int64
	var eV, eW, eX, eY, eZ, e0, e1, i4, i5, i6, i7, e2, e3, f, i8, ab int64
	var e4, i9, i, H, e5, e6, al, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, ja, fj, fk, jb, jc, fl, bP, fm, fn, fo, jd, je, jf int64
	var fp, fq, fr, fs, ft, fu, am, jg, an, fv, jh, ao, I, fw, fx, ap int64
	var fy, fz, fA, fB, fC, ji, aq, fD, jj, ar, J, fE, fF, as, fG, fH int64
	var fI, fJ, fK, jk, jl, fL, jm, at, fM, jn, au, K, fN, fO, av, fP int64
	var fQ, fR, fS, fT, jo, aw, fU, jp, ax, L, fV, fW, ay, fX, fY, fZ int64
	var f0, f1, jq, jr, f2, js, az, f3, jt, aA, N, f4, f5, aB, f6, f7 int64
	var f8, f9, ga, ju, aC, gb, jv, aD, O, gc, gd, aE, ge, gf, gg, gh int64
	var gi, jw, jx, gj, jy, aF, gk, jz, aG, P, gl, gm, aH, gn, gp, gq int64
	var gr, gs, jA, aI, gt, jB, aJ, Q, gu, gv, aK, gw, gx, gy, gz, gA int64
	var jC, jD, gB, gC, jE, jF, jG, jH, ac, gD, jI, jJ, jK, j, R, gE int64
	var gF, aL, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, jL, gS int64
	var gT, jM, jN, jO, jP, bQ, gU, gV, gW, gX, gY, jQ, jR, gZ, g0, g1 int64
	var aM, jS, jT, aN, g2, jU, jV, aO, S, g3, g4, aP, g5, g6, g7, g8 int64
	var g9, jW, jX, aQ, ha, jY, jZ, aR, T, hb, hc, aS, hd, he, hf, hg int64
	var hh, j0, j1, hi, j2, j3, aT, hj, j4, j5, aU, U, hk, hl, aV, hm int64
	var hn, ho, hp, hq, j6, j7, aW, hr, j8, j9, aX, V, hs, ht, aY, hu int64
	var hv, hw, hx, hy, ka, kb, hz, kc, kd, aZ, hA, ke, kf, a0, W, hB int64
	var hC, a1, hD, hE, hF, hG, hH, kg, kh, a2, hI, ki, kj, a3, X, hJ int64
	var hK, a4, hL, hM, hN, hO, hP, kk, kl, hQ, km, kn, a5, hR, ko, kp int64
	var a6, Y, hS, hT, a7, hU, hV, hW, hX, hY, kq, kr, a8, hZ, ks, kt int64
	var a9, Z, h0, h1, ba, h2, h3, h4, h5, h6, ku, kv, h7, h8, kw, g int64
	var h9, ia, ib, ic, id, ie, ig int64
	ih = m.G0
	b = ih - 416
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if bR != 0 {
		c = bR
	} else {
		c = l1 - -64
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(d) {
		bj = *(*int64)(unsafe.Add(a, uint32(l1)+56))
		bk = *(*int64)(unsafe.Add(a, uint32(l1)+48))
		bl = *(*int64)(unsafe.Add(a, uint32(l1)+40))
		bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		bn = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		bo = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		bq = *(*int64)(unsafe.Add(a, uint32(l1)))
		C = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if 64 <= uint32(C) {
			bb = l1 + 256
			bS = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			bT = c + bS<<3
			bc = int32(uint32(C-1) >> 6)
			bd = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			bU = bd - bS
			if uint32(bc) < uint32(bU) {
				b8 = bT
				bH = bj
				bI = bk
				bJ = bl
				bK = bm
				bL = bn
				bM = bo
				bN = bp
				b9 = bb
				bO = bq
				bg = bc
			} else {
				ii = *(*int32)(unsafe.Add(a, uint32(l1)+540))
				q = c + ii
				iq = *(*int64)(unsafe.Add(a, uint32(q)+56))
				ir = *(*int64)(unsafe.Add(a, uint32(q)+48))
				is = *(*int64)(unsafe.Add(a, uint32(q)+40))
				it = *(*int64)(unsafe.Add(a, uint32(q)+32))
				iu = *(*int64)(unsafe.Add(a, uint32(q)+24))
				iv = *(*int64)(unsafe.Add(a, uint32(q)+16))
				iw = *(*int64)(unsafe.Add(a, uint32(q)+8))
				ix = *(*int64)(unsafe.Add(a, uint32(q)))
				bV = bT
				br = bj
				bs = bk
				bt = bl
				bu = bm
				bv = bn
				bw = bo
				bx = bp
				be = bb
				by = bq
				bW = bc
				aa = bU
				for {
					if aa != 0 {
						n = bV
						cQ = br
						k = be
						cR = bs
						cS = bt
						cT = bu
						cU = bv
						cV = bw
						cW = bx
						bX = aa
						cX = by
						for {
							bY = 48
							cY = *(*int64)(unsafe.Add(a, uint32(k+bY)))
							bZ = 56
							cZ = *(*int64)(unsafe.Add(a, uint32(k+bZ)))
							iy = *(*int64)(unsafe.Add(a, uint32(n+bZ)))
							c0 = cZ ^ iy
							s = 4294967295
							t = 32
							c1 = cY + cQ + c0&s*int64(uint64(c0)>>(uint(t)%64))
							iz = *(*int64)(unsafe.Add(a, uint32(n+bY)))
							c2 = iz ^ cY
							c3 = cR + cZ + c2&s*int64(uint64(c2)>>(uint(t)%64))
							b0 = 32
							c4 = *(*int64)(unsafe.Add(a, uint32(k+b0)))
							b1 = 40
							c5 = *(*int64)(unsafe.Add(a, uint32(k+b1)))
							iA = *(*int64)(unsafe.Add(a, uint32(n+b1)))
							c6 = c5 ^ iA
							c7 = c4 + cS + c6&s*int64(uint64(c6)>>(uint(t)%64))
							iB = *(*int64)(unsafe.Add(a, uint32(n+b0)))
							c8 = iB ^ c4
							c9 = cT + c5 + c8&s*int64(uint64(c8)>>(uint(t)%64))
							b2 = 16
							da = *(*int64)(unsafe.Add(a, uint32(k+b2)))
							b3 = 24
							db = *(*int64)(unsafe.Add(a, uint32(k+b3)))
							iC = *(*int64)(unsafe.Add(a, uint32(n+b3)))
							dc = db ^ iC
							dd = da + cU + dc&s*int64(uint64(dc)>>(uint(t)%64))
							iD = *(*int64)(unsafe.Add(a, uint32(n+b2)))
							de = iD ^ da
							df = cV + db + de&s*int64(uint64(de)>>(uint(t)%64))
							dg = *(*int64)(unsafe.Add(a, uint32(k)))
							b4 = 8
							dh = *(*int64)(unsafe.Add(a, uint32(k+b4)))
							b5 = n + b4
							iE = *(*int64)(unsafe.Add(a, uint32(b5)))
							di = dh ^ iE
							dj = dg + cW + di&s*int64(uint64(di)>>(uint(t)%64))
							iF = *(*int64)(unsafe.Add(a, uint32(n)))
							dk = iF ^ dg
							dl = dh + cX + dk&s*int64(uint64(dk)>>(uint(t)%64))
							b6 = bX - 1
							if b6 != 0 {
								n = b5
								cQ = c1
								k = k - -64
								cR = c3
								cS = c7
								cT = c9
								cU = dd
								cV = df
								cW = dj
								bX = b6
								cX = dl
								continue
							}
							break
							break
						}
						bz = c1
						bA = c3
						bB = c7
						bC = c9
						bD = dd
						bE = df
						bF = dj
						bG = dl
					} else {
						bz = br
						bA = bs
						bB = bt
						bC = bu
						bD = bv
						bE = bw
						bF = bx
						bG = by
					}
					b7 = be + aa<<6
					u = 47
					v = 2654435761
					dm = (iq ^ int64(uint64(bz)>>(uint(u)%64)) ^ bz) * v
					dn = (ir ^ int64(uint64(bA)>>(uint(u)%64)) ^ bA) * v
					do = (is ^ int64(uint64(bB)>>(uint(u)%64)) ^ bB) * v
					dp = (it ^ int64(uint64(bC)>>(uint(u)%64)) ^ bC) * v
					dq = (iu ^ int64(uint64(bD)>>(uint(u)%64)) ^ bD) * v
					dr = (iv ^ int64(uint64(bE)>>(uint(u)%64)) ^ bE) * v
					ds = (iw ^ int64(uint64(bF)>>(uint(u)%64)) ^ bF) * v
					dt = (ix ^ int64(uint64(bG)>>(uint(u)%64)) ^ bG) * v
					bf = bW - aa
					if uint32(bd) <= uint32(bf) {
						bV = c
						br = dm
						bs = dn
						bt = do
						bu = dp
						bv = dq
						bw = dr
						bx = ds
						be = b7
						by = dt
						bW = bf
						aa = bd
						continue
					}
					break
					break
				}
				b8 = c
				bH = dm
				bI = dn
				bJ = do
				bK = dp
				bL = dq
				bM = dr
				bN = ds
				b9 = b7
				bO = dt
				bg = bf
			}
			if bg != 0 {
				o = b8
				du = bH
				dv = bI
				dw = bJ
				dx = bK
				dy = bL
				dz = bM
				dA = bN
				l = b9
				dB = bO
				ca = bg
				for {
					cb = 48
					dC = *(*int64)(unsafe.Add(a, uint32(l+cb)))
					cc = 56
					dD = *(*int64)(unsafe.Add(a, uint32(l+cc)))
					iG = *(*int64)(unsafe.Add(a, uint32(o+cc)))
					dE = dD ^ iG
					w = 4294967295
					x = 32
					dF = dC + du + dE&w*int64(uint64(dE)>>(uint(x)%64))
					iH = *(*int64)(unsafe.Add(a, uint32(o+cb)))
					dG = iH ^ dC
					dH = dv + dD + dG&w*int64(uint64(dG)>>(uint(x)%64))
					cd = 32
					dI = *(*int64)(unsafe.Add(a, uint32(l+cd)))
					ce = 40
					dJ = *(*int64)(unsafe.Add(a, uint32(l+ce)))
					iI = *(*int64)(unsafe.Add(a, uint32(o+ce)))
					dK = dJ ^ iI
					dL = dI + dw + dK&w*int64(uint64(dK)>>(uint(x)%64))
					iJ = *(*int64)(unsafe.Add(a, uint32(o+cd)))
					dM = iJ ^ dI
					dN = dx + dJ + dM&w*int64(uint64(dM)>>(uint(x)%64))
					cf = 16
					dO = *(*int64)(unsafe.Add(a, uint32(l+cf)))
					cg = 24
					dP = *(*int64)(unsafe.Add(a, uint32(l+cg)))
					iK = *(*int64)(unsafe.Add(a, uint32(o+cg)))
					dQ = dP ^ iK
					dR = dO + dy + dQ&w*int64(uint64(dQ)>>(uint(x)%64))
					iL = *(*int64)(unsafe.Add(a, uint32(o+cf)))
					dS = iL ^ dO
					dT = dz + dP + dS&w*int64(uint64(dS)>>(uint(x)%64))
					dU = *(*int64)(unsafe.Add(a, uint32(l)))
					ch = 8
					dV = *(*int64)(unsafe.Add(a, uint32(l+ch)))
					ci = o + ch
					iM = *(*int64)(unsafe.Add(a, uint32(ci)))
					dW = dV ^ iM
					dX = dU + dA + dW&w*int64(uint64(dW)>>(uint(x)%64))
					iN = *(*int64)(unsafe.Add(a, uint32(o)))
					dY = iN ^ dU
					dZ = dV + dB + dY&w*int64(uint64(dY)>>(uint(x)%64))
					cj = ca - 1
					if cj != 0 {
						o = ci
						du = dF
						dv = dH
						dw = dL
						dx = dN
						dy = dR
						dz = dT
						dA = dX
						l = l - -64
						dB = dZ
						ca = cj
						continue
					}
					break
					break
				}
				d0 = dF
				d1 = dH
				d2 = dL
				d3 = dN
				d4 = dR
				d5 = dT
				d6 = dX
				d7 = dZ
			} else {
				d0 = bH
				d1 = bI
				d2 = bJ
				d3 = bK
				d4 = bL
				d5 = bM
				d6 = bN
				d7 = bO
			}
			d8 = d0
			d9 = d1
			ea = d2
			eb = d3
			ec = d4
			ed = d5
			ee = d6
			ef = d7
			p = C + bb + -64
		} else {
			bh = 64 - C
			if bh != 0 {
				base.MemoryCopy(m, b+352, l1+C+448, bh)
			} else {
			}
			if C != 0 {
				base.MemoryCopy(m, b+352+bh, l1+256, C)
			} else {
			}
			d8 = bj
			d9 = bk
			ea = bl
			eb = bm
			ec = bn
			ed = bo
			ee = bp
			ef = bq
			p = b + 352
		}
		ij = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		r = c + ij
		iO = *(*int64)(unsafe.Add(a, uint32(r)+49))
		iP = *(*int64)(unsafe.Add(a, uint32(r)+41))
		iQ = *(*int64)(unsafe.Add(a, uint32(r)+33))
		iR = *(*int64)(unsafe.Add(a, uint32(r)+25))
		iS = *(*int64)(unsafe.Add(a, uint32(r)+17))
		iT = *(*int64)(unsafe.Add(a, uint32(r)+9))
		eg = *(*int64)(unsafe.Add(a, uint32(p)+56))
		eh = *(*int64)(unsafe.Add(a, uint32(p)+48))
		ei = *(*int64)(unsafe.Add(a, uint32(p)+40))
		ej = *(*int64)(unsafe.Add(a, uint32(p)+32))
		ek = *(*int64)(unsafe.Add(a, uint32(p)+24))
		el = *(*int64)(unsafe.Add(a, uint32(p)+16))
		ck = b + 48
		iU = *(*int64)(unsafe.Add(a, uint32(c)+19))
		em = *(*int64)(unsafe.Add(a, uint32(p)))
		en = *(*int64)(unsafe.Add(a, uint32(p)+8))
		iV = *(*int64)(unsafe.Add(a, uint32(r)+1))
		eo = en ^ iV
		D = 4294967295
		y = 32
		ad = iU ^ (em + ee + eo&D*int64(uint64(eo)>>(uint(y)%64)))
		ep = 0
		iW = *(*int64)(unsafe.Add(a, uint32(c)+11))
		iX = *(*int64)(unsafe.Add(a, uint32(r-7)))
		eq = iX ^ em
		ae = iW ^ (en + ef + eq&D*int64(uint64(eq)>>(uint(y)%64)))
		er = int64(uint64(ae) >> (uint(y) % 64))
		es = int64(uint64(ad) >> (uint(y) % 64))
		et = ae & D
		eu = ad & D
		ev = et * eu
		ew = int64(uint64(ev)>>(uint(y)%64)) + et*es
		ex = eu*er + ew&D
		*(*int64)(unsafe.Add(a, uint32(ck)+8)) = ad*ep + ep*ae + er*es + int64(uint64(ew)>>(uint(y)%64)) + int64(uint64(ex)>>(uint(y)%64))
		*(*int64)(unsafe.Add(a, uint32(ck))) = ev&D | ex<<(uint(y)%64)
		cl = b + 32
		iY = *(*int64)(unsafe.Add(a, uint32(c)+35))
		ey = ek ^ iS
		E = 4294967295
		z = 32
		af = iY ^ (ec + el + ey&E*int64(uint64(ey)>>(uint(z)%64)))
		ez = 0
		iZ = *(*int64)(unsafe.Add(a, uint32(c)+27))
		eA = el ^ iT
		ag = iZ ^ (ed + ek + eA&E*int64(uint64(eA)>>(uint(z)%64)))
		eB = int64(uint64(ag) >> (uint(z) % 64))
		eC = int64(uint64(af) >> (uint(z) % 64))
		eD = ag & E
		eE = af & E
		eF = eD * eE
		eG = int64(uint64(eF)>>(uint(z)%64)) + eD*eC
		eH = eE*eB + eG&E
		*(*int64)(unsafe.Add(a, uint32(cl)+8)) = af*ez + ez*ag + eB*eC + int64(uint64(eG)>>(uint(z)%64)) + int64(uint64(eH)>>(uint(z)%64))
		*(*int64)(unsafe.Add(a, uint32(cl))) = eF&E | eH<<(uint(z)%64)
		cm = b + 16
		i0 = *(*int64)(unsafe.Add(a, uint32(c)+51))
		eI = ei ^ iQ
		F = 4294967295
		A = 32
		ah = i0 ^ (ea + ej + eI&F*int64(uint64(eI)>>(uint(A)%64)))
		eJ = 0
		i1 = *(*int64)(unsafe.Add(a, uint32(c)+43))
		eK = ej ^ iR
		ai = i1 ^ (eb + ei + eK&F*int64(uint64(eK)>>(uint(A)%64)))
		eL = int64(uint64(ai) >> (uint(A) % 64))
		eM = int64(uint64(ah) >> (uint(A) % 64))
		eN = ai & F
		eO = ah & F
		eP = eN * eO
		eQ = int64(uint64(eP)>>(uint(A)%64)) + eN*eM
		eR = eO*eL + eQ&F
		*(*int64)(unsafe.Add(a, uint32(cm)+8)) = ah*eJ + eJ*ai + eL*eM + int64(uint64(eQ)>>(uint(A)%64)) + int64(uint64(eR)>>(uint(A)%64))
		*(*int64)(unsafe.Add(a, uint32(cm))) = eP&F | eR<<(uint(A)%64)
		i2 = *(*int64)(unsafe.Add(a, uint32(c)+67))
		eS = eg ^ iO
		G = 4294967295
		B = 32
		aj = i2 ^ (d8 + eh + eS&G*int64(uint64(eS)>>(uint(B)%64)))
		eT = 0
		i3 = *(*int64)(unsafe.Add(a, uint32(c)+59))
		eU = eh ^ iP
		ak = i3 ^ (d9 + eg + eU&G*int64(uint64(eU)>>(uint(B)%64)))
		eV = int64(uint64(ak) >> (uint(B) % 64))
		eW = int64(uint64(aj) >> (uint(B) % 64))
		eX = ak & G
		eY = aj & G
		eZ = eX * eY
		e0 = int64(uint64(eZ)>>(uint(B)%64)) + eX*eW
		e1 = eY*eV + e0&G
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj*eT + eT*ak + eV*eW + int64(uint64(e0)>>(uint(B)%64)) + int64(uint64(e1)>>(uint(B)%64))
		*(*int64)(unsafe.Add(a, uint32(b))) = eZ&G | e1<<(uint(B)%64)
		i4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		i5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
		i6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
		i7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
		e2 = d*-7046029288634856825 + (i4 ^ ae*ad) + (i5 ^ af*ag) + (i6 ^ ah*ai) + (i7 ^ aj*ak)
		e3 = (int64(uint64(e2)>>37) ^ e2) * 1609587791953885689
		g = int64(uint64(e3)>>32) ^ e3
	} else {
		e = l1 + 256
		h = base.I32_wrap_i64(d)
		ik = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if ik != 0 {
			f = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			if uint64(d) <= 16 {
				if 9 <= uint64(d) {
					cn = b + 208
					i8 = *(*int64)(unsafe.Add(a, uint32(h+e-8)))
					ab = i8 ^ (-5812251307325107654 - f)
					e4 = 0
					i9 = *(*int64)(unsafe.Add(a, uint32(e)))
					i = i9 ^ (f + 7458650908927343033)
					H = 32
					e5 = int64(uint64(i) >> (uint(H) % 64))
					e6 = int64(uint64(ab) >> (uint(H) % 64))
					al = 4294967295
					e7 = i & al
					e8 = ab & al
					e9 = e7 * e8
					fa = int64(uint64(e9)>>(uint(H)%64)) + e7*e6
					fb = e8*e5 + fa&al
					*(*int64)(unsafe.Add(a, uint32(cn)+8)) = ab*e4 + e4*i + e5*e6 + int64(uint64(fa)>>(uint(H)%64)) + int64(uint64(fb)>>(uint(H)%64))
					*(*int64)(unsafe.Add(a, uint32(cn))) = e9&al | fb<<(uint(H)%64)
					fc = 56
					fd = 65280
					fe = 40
					ff = 16711680
					fg = 24
					fh = 4278190080
					fi = 8
					ja = *(*int64)(unsafe.Add(a, uint32(b)+216))
					fj = i<<(uint(fc)%64) | i&fd<<(uint(fe)%64) | (i&ff<<(uint(fg)%64) | i&fh<<(uint(fi)%64)) | (int64(uint64(i)>>(uint(fi)%64))&fh | int64(uint64(i)>>(uint(fg)%64))&ff | (int64(uint64(i)>>(uint(fe)%64))&fd | int64(uint64(i)>>(uint(fc)%64)))) + d + ab + (ja ^ i*ab)
					fk = (int64(uint64(fj)>>37) ^ fj) * 1609587791953885689
					g = int64(uint64(fk)>>32) ^ fk
				} else {
					if 4 <= uint64(d) {
						jb = int64(*(*uint32)(unsafe.Add(a, uint32(h+e-4))))
						jc = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
						fl = 32
						bi = base.I32_wrap_i64(f)
						co = 8
						bP = jb | jc<<(uint(fl)%64) ^ (-4090762196417718878 - (base.I64_extend_i32_u(int32(uint32((bi^base.I32_rotr(bi, int32(16)))&-16711936)>>(uint(co)%32))^base.I32_rotr(bi, co))<<(uint(fl)%64) ^ f))
						fm = -6939452855193903323
						fn = (base.I64_rotl(bP, int64(49)) ^ base.I64_rotl(bP, int64(24)) ^ bP) * fm
						fo = (int64(uint64(fn)>>35) + d ^ fn) * fm
						g = int64(uint64(fo)>>28) ^ fo
					} else {
						if d != 0 {
							cp = 1
							jd = int64(*(*uint8)(unsafe.Add(a, uint32(h+e-cp))))
							je = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
							jf = int64(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(h)>>(uint(cp)%32))))))
							fp = f + 2267503259
							fq = (jd | (je<<16 | d<<8 | jf<<24) ^ int64(uint64(fp)>>33) ^ fp) * -4417276706812531889
							fr = (int64(uint64(fq)>>29) ^ fq) * 1609587929392839161
							g = int64(uint64(fr)>>32) ^ fr
						} else {
							fs = f ^ -8707998980786479652
							ft = (int64(uint64(fs)>>33) ^ fs) * -4417276706812531889
							fu = (int64(uint64(ft)>>29) ^ ft) * 1609587929392839161
							g = int64(uint64(fu)>>32) ^ fu
						}
					}
				}
			} else {
				if uint64(d) <= 128 {
					am = d * -7046029288634856825
					if 33 <= uint64(d) {
						if 65 <= uint64(d) {
							if 97 <= uint64(d) {
								cq = b + 336
								jg = *(*int64)(unsafe.Add(a, uint32(l1)+312))
								an = jg ^ (2111919702937427193 - f)
								fv = 0
								jh = *(*int64)(unsafe.Add(a, uint32(l1)+304))
								ao = jh ^ (f + 4554437623014685352)
								I = 32
								fw = int64(uint64(ao) >> (uint(I) % 64))
								fx = int64(uint64(an) >> (uint(I) % 64))
								ap = 4294967295
								fy = ao & ap
								fz = an & ap
								fA = fy * fz
								fB = int64(uint64(fA)>>(uint(I)%64)) + fy*fx
								fC = fz*fw + fB&ap
								*(*int64)(unsafe.Add(a, uint32(cq)+8)) = an*fv + fv*ao + fw*fx + int64(uint64(fB)>>(uint(I)%64)) + int64(uint64(fC)>>(uint(I)%64))
								*(*int64)(unsafe.Add(a, uint32(cq))) = fA&ap | fC<<(uint(I)%64)
								cr = b + 320
								cs = h + e
								ji = *(*int64)(unsafe.Add(a, uint32(cs-56)))
								aq = ji ^ (7238261902898274248 - f)
								fD = 0
								jj = *(*int64)(unsafe.Add(a, uint32(cs+-64)))
								ar = jj ^ (f + 3556072174620004746)
								J = 32
								fE = int64(uint64(ar) >> (uint(J) % 64))
								fF = int64(uint64(aq) >> (uint(J) % 64))
								as = 4294967295
								fG = ar & as
								fH = aq & as
								fI = fG * fH
								fJ = int64(uint64(fI)>>(uint(J)%64)) + fG*fF
								fK = fH*fE + fJ&as
								*(*int64)(unsafe.Add(a, uint32(cr)+8)) = aq*fD + fD*ar + fE*fF + int64(uint64(fJ)>>(uint(J)%64)) + int64(uint64(fK)>>(uint(J)%64))
								*(*int64)(unsafe.Add(a, uint32(cr))) = fI&as | fK<<(uint(J)%64)
								jk = *(*int64)(unsafe.Add(a, uint32(b)+344))
								jl = *(*int64)(unsafe.Add(a, uint32(b)+328))
								fL = jk ^ an*ao + am + (jl ^ aq*ar)
							} else {
								fL = am
							}
							ct = b + 304
							jm = *(*int64)(unsafe.Add(a, uint32(l1)+296))
							at = jm ^ (-6688317018830679928 - f)
							fM = 0
							jn = *(*int64)(unsafe.Add(a, uint32(l1)+288))
							au = jn ^ (f - 3818837453329782724)
							K = 32
							fN = int64(uint64(au) >> (uint(K) % 64))
							fO = int64(uint64(at) >> (uint(K) % 64))
							av = 4294967295
							fP = au & av
							fQ = at & av
							fR = fP * fQ
							fS = int64(uint64(fR)>>(uint(K)%64)) + fP*fO
							fT = fQ*fN + fS&av
							*(*int64)(unsafe.Add(a, uint32(ct)+8)) = at*fM + fM*au + fN*fO + int64(uint64(fS)>>(uint(K)%64)) + int64(uint64(fT)>>(uint(K)%64))
							*(*int64)(unsafe.Add(a, uint32(ct))) = fR&av | fT<<(uint(K)%64)
							cu = b + 288
							cv = h + e
							jo = *(*int64)(unsafe.Add(a, uint32(cv-40)))
							aw = jo ^ (-2833645246901970632 - f)
							fU = 0
							jp = *(*int64)(unsafe.Add(a, uint32(cv-48)))
							ax = jp ^ (f + 5690594596133299313)
							L = 32
							fV = int64(uint64(ax) >> (uint(L) % 64))
							fW = int64(uint64(aw) >> (uint(L) % 64))
							ay = 4294967295
							fX = ax & ay
							fY = aw & ay
							fZ = fX * fY
							f0 = int64(uint64(fZ)>>(uint(L)%64)) + fX*fW
							f1 = fY*fV + f0&ay
							*(*int64)(unsafe.Add(a, uint32(cu)+8)) = aw*fU + fU*ax + fV*fW + int64(uint64(f0)>>(uint(L)%64)) + int64(uint64(f1)>>(uint(L)%64))
							*(*int64)(unsafe.Add(a, uint32(cu))) = fZ&ay | f1<<(uint(L)%64)
							jq = *(*int64)(unsafe.Add(a, uint32(b)+312))
							jr = *(*int64)(unsafe.Add(a, uint32(b)+296))
							f2 = jq ^ at*au + fL + (jr ^ aw*ax)
						} else {
							f2 = am
						}
						cw = b + 272
						js = *(*int64)(unsafe.Add(a, uint32(l1)+280))
						az = js ^ (2410270004345854594 - f)
						f3 = 0
						jt = *(*int64)(unsafe.Add(a, uint32(l1)+272))
						aA = jt ^ (f + 8711581037947681227)
						N = 32
						f4 = int64(uint64(aA) >> (uint(N) % 64))
						f5 = int64(uint64(az) >> (uint(N) % 64))
						aB = 4294967295
						f6 = aA & aB
						f7 = az & aB
						f8 = f6 * f7
						f9 = int64(uint64(f8)>>(uint(N)%64)) + f6*f5
						ga = f7*f4 + f9&aB
						*(*int64)(unsafe.Add(a, uint32(cw)+8)) = az*f3 + f3*aA + f4*f5 + int64(uint64(f9)>>(uint(N)%64)) + int64(uint64(ga)>>(uint(N)%64))
						*(*int64)(unsafe.Add(a, uint32(cw))) = f8&aB | ga<<(uint(N)%64)
						cx = b + 256
						cy = h + e
						ju = *(*int64)(unsafe.Add(a, uint32(cy-24)))
						aC = ju ^ (5487137525590930912 - f)
						gb = 0
						jv = *(*int64)(unsafe.Add(a, uint32(cy-32)))
						aD = jv ^ (f - 8204357891075471176)
						O = 32
						gc = int64(uint64(aD) >> (uint(O) % 64))
						gd = int64(uint64(aC) >> (uint(O) % 64))
						aE = 4294967295
						ge = aD & aE
						gf = aC & aE
						gg = ge * gf
						gh = int64(uint64(gg)>>(uint(O)%64)) + ge*gd
						gi = gf*gc + gh&aE
						*(*int64)(unsafe.Add(a, uint32(cx)+8)) = aC*gb + gb*aD + gc*gd + int64(uint64(gh)>>(uint(O)%64)) + int64(uint64(gi)>>(uint(O)%64))
						*(*int64)(unsafe.Add(a, uint32(cx))) = gg&aE | gi<<(uint(O)%64)
						jw = *(*int64)(unsafe.Add(a, uint32(b)+280))
						jx = *(*int64)(unsafe.Add(a, uint32(b)+264))
						gj = jw ^ az*aA + f2 + (jx ^ aC*aD)
					} else {
						gj = am
					}
					cz = b + 240
					jy = *(*int64)(unsafe.Add(a, uint32(l1)+264))
					aF = jy ^ (2066345149520216444 - f)
					gk = 0
					jz = *(*int64)(unsafe.Add(a, uint32(l1)+256))
					aG = jz ^ (f - 4734510112055689544)
					P = 32
					gl = int64(uint64(aG) >> (uint(P) % 64))
					gm = int64(uint64(aF) >> (uint(P) % 64))
					aH = 4294967295
					gn = aG & aH
					gp = aF & aH
					gq = gn * gp
					gr = int64(uint64(gq)>>(uint(P)%64)) + gn*gm
					gs = gp*gl + gr&aH
					*(*int64)(unsafe.Add(a, uint32(cz)+8)) = aF*gk + gk*aG + gl*gm + int64(uint64(gr)>>(uint(P)%64)) + int64(uint64(gs)>>(uint(P)%64))
					*(*int64)(unsafe.Add(a, uint32(cz))) = gq&aH | gs<<(uint(P)%64)
					cA = b + 224
					cB = h + e
					jA = *(*int64)(unsafe.Add(a, uint32(cB-8)))
					aI = jA ^ (2262974939099578482 - f)
					gt = 0
					jB = *(*int64)(unsafe.Add(a, uint32(cB-16)))
					aJ = jB ^ (f - 2623469361688619810)
					Q = 32
					gu = int64(uint64(aJ) >> (uint(Q) % 64))
					gv = int64(uint64(aI) >> (uint(Q) % 64))
					aK = 4294967295
					gw = aJ & aK
					gx = aI & aK
					gy = gw * gx
					gz = int64(uint64(gy)>>(uint(Q)%64)) + gw*gv
					gA = gx*gu + gz&aK
					*(*int64)(unsafe.Add(a, uint32(cA)+8)) = aI*gt + gt*aJ + gu*gv + int64(uint64(gz)>>(uint(Q)%64)) + int64(uint64(gA)>>(uint(Q)%64))
					*(*int64)(unsafe.Add(a, uint32(cA))) = gy&aK | gA<<(uint(Q)%64)
					jC = *(*int64)(unsafe.Add(a, uint32(b)+248))
					jD = *(*int64)(unsafe.Add(a, uint32(b)+232))
					gB = jC ^ aF*aG + gj + (jD ^ aJ*aI)
					gC = (int64(uint64(gB)>>37) ^ gB) * 1609587791953885689
					g = int64(uint64(gC)>>32) ^ gC
				} else {
					jE = Fn2292(m, e, h, 20809728, f)
					a = m.M
					g = jE
				}
			}
		} else {
			if uint64(d) <= 16 {
				if 9 <= uint64(d) {
					cC = b - -64
					jF = *(*int64)(unsafe.Add(a, uint32(h+e-8)))
					jG = *(*int64)(unsafe.Add(a, uint32(c)+48))
					jH = *(*int64)(unsafe.Add(a, uint32(c)+40))
					ac = jF ^ (jG ^ jH)
					gD = 0
					jI = *(*int64)(unsafe.Add(a, uint32(e)))
					jJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
					jK = *(*int64)(unsafe.Add(a, uint32(c)+24))
					j = jI ^ (jJ ^ jK)
					R = 32
					gE = int64(uint64(j) >> (uint(R) % 64))
					gF = int64(uint64(ac) >> (uint(R) % 64))
					aL = 4294967295
					gG = j & aL
					gH = ac & aL
					gI = gG * gH
					gJ = int64(uint64(gI)>>(uint(R)%64)) + gG*gF
					gK = gH*gE + gJ&aL
					*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ac*gD + gD*j + gE*gF + int64(uint64(gJ)>>(uint(R)%64)) + int64(uint64(gK)>>(uint(R)%64))
					*(*int64)(unsafe.Add(a, uint32(cC))) = gI&aL | gK<<(uint(R)%64)
					gL = 56
					gM = 65280
					gN = 40
					gO = 16711680
					gP = 24
					gQ = 4278190080
					gR = 8
					jL = *(*int64)(unsafe.Add(a, uint32(b)+72))
					gS = j<<(uint(gL)%64) | j&gM<<(uint(gN)%64) | (j&gO<<(uint(gP)%64) | j&gQ<<(uint(gR)%64)) | (int64(uint64(j)>>(uint(gR)%64))&gQ | int64(uint64(j)>>(uint(gP)%64))&gO | (int64(uint64(j)>>(uint(gN)%64))&gM | int64(uint64(j)>>(uint(gL)%64)))) + d + ac + (jL ^ j*ac)
					gT = (int64(uint64(gS)>>37) ^ gS) * 1609587791953885689
					g = int64(uint64(gT)>>32) ^ gT
				} else {
					if 4 <= uint64(d) {
						jM = int64(*(*uint32)(unsafe.Add(a, uint32(h+e-4))))
						jN = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
						jO = *(*int64)(unsafe.Add(a, uint32(c)+16))
						jP = *(*int64)(unsafe.Add(a, uint32(c)+8))
						bQ = jM | jN<<32 ^ (jO ^ jP)
						gU = -6939452855193903323
						gV = (base.I64_rotl(bQ, int64(49)) ^ base.I64_rotl(bQ, int64(24)) ^ bQ) * gU
						gW = (int64(uint64(gV)>>35) + d ^ gV) * gU
						g = int64(uint64(gW)>>28) ^ gW
					} else {
						if d != 0 {
							cD = 1
							il = int32(*(*uint8)(unsafe.Add(a, uint32(h+e-cD))))
							im = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(h)>>(uint(cD)%32))))))
							in = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
							io = *(*int32)(unsafe.Add(a, uint32(c)+4))
							ip = *(*int32)(unsafe.Add(a, uint32(c)))
							gX = base.I64_extend_i32_u(il|(im<<24|in<<16)|h<<8^(io^ip)) * -4417276706812531889
							gY = (int64(uint64(gX)>>29) ^ gX) * 1609587929392839161
							g = int64(uint64(gY)>>32) ^ gY
						} else {
							jQ = *(*int64)(unsafe.Add(a, uint32(c)+64))
							jR = *(*int64)(unsafe.Add(a, uint32(c)+56))
							gZ = jQ ^ jR
							g0 = (int64(uint64(gZ)>>33) ^ gZ) * -4417276706812531889
							g1 = (int64(uint64(g0)>>29) ^ g0) * 1609587929392839161
							g = int64(uint64(g1)>>32) ^ g1
						}
					}
				}
			} else {
				if uint64(d) <= 128 {
					aM = d * -7046029288634856825
					if 33 <= uint64(d) {
						if 65 <= uint64(d) {
							if 97 <= uint64(d) {
								cE = b + 192
								jS = *(*int64)(unsafe.Add(a, uint32(c)+104))
								jT = *(*int64)(unsafe.Add(a, uint32(l1)+312))
								aN = jS ^ jT
								g2 = 0
								jU = *(*int64)(unsafe.Add(a, uint32(c)+96))
								jV = *(*int64)(unsafe.Add(a, uint32(l1)+304))
								aO = jU ^ jV
								S = 32
								g3 = int64(uint64(aO) >> (uint(S) % 64))
								g4 = int64(uint64(aN) >> (uint(S) % 64))
								aP = 4294967295
								g5 = aO & aP
								g6 = aN & aP
								g7 = g5 * g6
								g8 = int64(uint64(g7)>>(uint(S)%64)) + g5*g4
								g9 = g6*g3 + g8&aP
								*(*int64)(unsafe.Add(a, uint32(cE)+8)) = aN*g2 + g2*aO + g3*g4 + int64(uint64(g8)>>(uint(S)%64)) + int64(uint64(g9)>>(uint(S)%64))
								*(*int64)(unsafe.Add(a, uint32(cE))) = g7&aP | g9<<(uint(S)%64)
								cF = b + 176
								jW = *(*int64)(unsafe.Add(a, uint32(c)+120))
								cG = h + e
								jX = *(*int64)(unsafe.Add(a, uint32(cG-56)))
								aQ = jW ^ jX
								ha = 0
								jY = *(*int64)(unsafe.Add(a, uint32(c)+112))
								jZ = *(*int64)(unsafe.Add(a, uint32(cG+-64)))
								aR = jY ^ jZ
								T = 32
								hb = int64(uint64(aR) >> (uint(T) % 64))
								hc = int64(uint64(aQ) >> (uint(T) % 64))
								aS = 4294967295
								hd = aR & aS
								he = aQ & aS
								hf = hd * he
								hg = int64(uint64(hf)>>(uint(T)%64)) + hd*hc
								hh = he*hb + hg&aS
								*(*int64)(unsafe.Add(a, uint32(cF)+8)) = aQ*ha + ha*aR + hb*hc + int64(uint64(hg)>>(uint(T)%64)) + int64(uint64(hh)>>(uint(T)%64))
								*(*int64)(unsafe.Add(a, uint32(cF))) = hf&aS | hh<<(uint(T)%64)
								j0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
								j1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
								hi = j0 ^ aN*aO + aM + (j1 ^ aQ*aR)
							} else {
								hi = aM
							}
							cH = b + 160
							j2 = *(*int64)(unsafe.Add(a, uint32(c)+72))
							j3 = *(*int64)(unsafe.Add(a, uint32(l1)+296))
							aT = j2 ^ j3
							hj = 0
							j4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
							j5 = *(*int64)(unsafe.Add(a, uint32(l1)+288))
							aU = j4 ^ j5
							U = 32
							hk = int64(uint64(aU) >> (uint(U) % 64))
							hl = int64(uint64(aT) >> (uint(U) % 64))
							aV = 4294967295
							hm = aU & aV
							hn = aT & aV
							ho = hm * hn
							hp = int64(uint64(ho)>>(uint(U)%64)) + hm*hl
							hq = hn*hk + hp&aV
							*(*int64)(unsafe.Add(a, uint32(cH)+8)) = aT*hj + hj*aU + hk*hl + int64(uint64(hp)>>(uint(U)%64)) + int64(uint64(hq)>>(uint(U)%64))
							*(*int64)(unsafe.Add(a, uint32(cH))) = ho&aV | hq<<(uint(U)%64)
							cI = b + 144
							j6 = *(*int64)(unsafe.Add(a, uint32(c)+88))
							cJ = h + e
							j7 = *(*int64)(unsafe.Add(a, uint32(cJ-40)))
							aW = j6 ^ j7
							hr = 0
							j8 = *(*int64)(unsafe.Add(a, uint32(c)+80))
							j9 = *(*int64)(unsafe.Add(a, uint32(cJ-48)))
							aX = j8 ^ j9
							V = 32
							hs = int64(uint64(aX) >> (uint(V) % 64))
							ht = int64(uint64(aW) >> (uint(V) % 64))
							aY = 4294967295
							hu = aX & aY
							hv = aW & aY
							hw = hu * hv
							hx = int64(uint64(hw)>>(uint(V)%64)) + hu*ht
							hy = hv*hs + hx&aY
							*(*int64)(unsafe.Add(a, uint32(cI)+8)) = aW*hr + hr*aX + hs*ht + int64(uint64(hx)>>(uint(V)%64)) + int64(uint64(hy)>>(uint(V)%64))
							*(*int64)(unsafe.Add(a, uint32(cI))) = hw&aY | hy<<(uint(V)%64)
							ka = *(*int64)(unsafe.Add(a, uint32(b)+168))
							kb = *(*int64)(unsafe.Add(a, uint32(b)+152))
							hz = ka ^ aT*aU + hi + (kb ^ aW*aX)
						} else {
							hz = aM
						}
						cK = b + 128
						kc = *(*int64)(unsafe.Add(a, uint32(c)+40))
						kd = *(*int64)(unsafe.Add(a, uint32(l1)+280))
						aZ = kc ^ kd
						hA = 0
						ke = *(*int64)(unsafe.Add(a, uint32(c)+32))
						kf = *(*int64)(unsafe.Add(a, uint32(l1)+272))
						a0 = ke ^ kf
						W = 32
						hB = int64(uint64(a0) >> (uint(W) % 64))
						hC = int64(uint64(aZ) >> (uint(W) % 64))
						a1 = 4294967295
						hD = a0 & a1
						hE = aZ & a1
						hF = hD * hE
						hG = int64(uint64(hF)>>(uint(W)%64)) + hD*hC
						hH = hE*hB + hG&a1
						*(*int64)(unsafe.Add(a, uint32(cK)+8)) = aZ*hA + hA*a0 + hB*hC + int64(uint64(hG)>>(uint(W)%64)) + int64(uint64(hH)>>(uint(W)%64))
						*(*int64)(unsafe.Add(a, uint32(cK))) = hF&a1 | hH<<(uint(W)%64)
						cL = b + 112
						kg = *(*int64)(unsafe.Add(a, uint32(c)+56))
						cM = h + e
						kh = *(*int64)(unsafe.Add(a, uint32(cM-24)))
						a2 = kg ^ kh
						hI = 0
						ki = *(*int64)(unsafe.Add(a, uint32(c)+48))
						kj = *(*int64)(unsafe.Add(a, uint32(cM-32)))
						a3 = ki ^ kj
						X = 32
						hJ = int64(uint64(a3) >> (uint(X) % 64))
						hK = int64(uint64(a2) >> (uint(X) % 64))
						a4 = 4294967295
						hL = a3 & a4
						hM = a2 & a4
						hN = hL * hM
						hO = int64(uint64(hN)>>(uint(X)%64)) + hL*hK
						hP = hM*hJ + hO&a4
						*(*int64)(unsafe.Add(a, uint32(cL)+8)) = a2*hI + hI*a3 + hJ*hK + int64(uint64(hO)>>(uint(X)%64)) + int64(uint64(hP)>>(uint(X)%64))
						*(*int64)(unsafe.Add(a, uint32(cL))) = hN&a4 | hP<<(uint(X)%64)
						kk = *(*int64)(unsafe.Add(a, uint32(b)+136))
						kl = *(*int64)(unsafe.Add(a, uint32(b)+120))
						hQ = kk ^ aZ*a0 + hz + (kl ^ a2*a3)
					} else {
						hQ = aM
					}
					cN = b + 96
					km = *(*int64)(unsafe.Add(a, uint32(c)+8))
					kn = *(*int64)(unsafe.Add(a, uint32(l1)+264))
					a5 = km ^ kn
					hR = 0
					ko = *(*int64)(unsafe.Add(a, uint32(c)))
					kp = *(*int64)(unsafe.Add(a, uint32(l1)+256))
					a6 = ko ^ kp
					Y = 32
					hS = int64(uint64(a6) >> (uint(Y) % 64))
					hT = int64(uint64(a5) >> (uint(Y) % 64))
					a7 = 4294967295
					hU = a6 & a7
					hV = a5 & a7
					hW = hU * hV
					hX = int64(uint64(hW)>>(uint(Y)%64)) + hU*hT
					hY = hV*hS + hX&a7
					*(*int64)(unsafe.Add(a, uint32(cN)+8)) = a5*hR + hR*a6 + hS*hT + int64(uint64(hX)>>(uint(Y)%64)) + int64(uint64(hY)>>(uint(Y)%64))
					*(*int64)(unsafe.Add(a, uint32(cN))) = hW&a7 | hY<<(uint(Y)%64)
					cO = b + 80
					kq = *(*int64)(unsafe.Add(a, uint32(c)+24))
					cP = h + e
					kr = *(*int64)(unsafe.Add(a, uint32(cP-8)))
					a8 = kq ^ kr
					hZ = 0
					ks = *(*int64)(unsafe.Add(a, uint32(c)+16))
					kt = *(*int64)(unsafe.Add(a, uint32(cP-16)))
					a9 = ks ^ kt
					Z = 32
					h0 = int64(uint64(a9) >> (uint(Z) % 64))
					h1 = int64(uint64(a8) >> (uint(Z) % 64))
					ba = 4294967295
					h2 = a9 & ba
					h3 = a8 & ba
					h4 = h2 * h3
					h5 = int64(uint64(h4)>>(uint(Z)%64)) + h2*h1
					h6 = h3*h0 + h5&ba
					*(*int64)(unsafe.Add(a, uint32(cO)+8)) = a8*hZ + hZ*a9 + h0*h1 + int64(uint64(h5)>>(uint(Z)%64)) + int64(uint64(h6)>>(uint(Z)%64))
					*(*int64)(unsafe.Add(a, uint32(cO))) = h4&ba | h6<<(uint(Z)%64)
					ku = *(*int64)(unsafe.Add(a, uint32(b)+104))
					kv = *(*int64)(unsafe.Add(a, uint32(b)+88))
					h7 = ku ^ a5*a6 + hQ + (kv ^ a8*a9)
					h8 = (int64(uint64(h7)>>37) ^ h7) * 1609587791953885689
					g = int64(uint64(h8)>>32) ^ h8
				} else {
					kw = Fn2292(m, e, h, c, 0)
					a = m.M
					g = kw
				}
			}
		}
	}
	h9 = 56
	ia = 65280
	ib = 40
	ic = 16711680
	id = 24
	ie = 4278190080
	ig = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = g<<(uint(h9)%64) | g&ia<<(uint(ib)%64) | (g&ic<<(uint(id)%64) | g&ie<<(uint(ig)%64)) | (int64(uint64(g)>>(uint(ig)%64))&ie | int64(uint64(g)>>(uint(id)%64))&ic | (int64(uint64(g)>>(uint(ib)%64))&ia | int64(uint64(g)>>(uint(h9)%64))))
	m.G0 = b + 416
	return
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, ep, b, H, bD, I, eq, J, er, es, bE, et, bF, bG, bH, eu int32
	var ev, ew, K, ex, ey, bI, L, bJ, N, B, bK, bL, ez, O, eA, eB int32
	var bM, C, P, bN, bO, eC, Q, D, R, bP, S, eD, T, eE, eF, bQ int32
	var eG, bR, bS, bT, eH, eI, eJ, eK, h, bU, bV, eL, bW, bX, eM, bY int32
	var eN, d, U, bZ, V, eO, W, eP, eQ, b0, eR, b1, b2, b3, b4, eS int32
	var X, Y, b5, eT, Z, aa, b6, eU, eV, b7, ab, ac, eW, ad, eX, ae int32
	var b8, eY, eZ, e0, b9, af, u, e1, e2, ca, cb, e, i, v, cc, e3 int32
	var cd, ce, j, E, f, cf, cg, e4, ch, ag, ci, cj, e5, ck, ah, w int32
	var ai, cl, aj, e6, ak, e7, e8, cm, e9, cn, al, co, cp, x, g, fa int32
	var fb, am, cq, an, fc, ao, fd, fe, cr, ff, cs, ct, cu, fg, fh, k int32
	var cv, l, fi, c, cw, ap, fj, aq, fk, fl, cx, fm, cy, cz, cA, cB int32
	var fn, fo, fp, cC, ar, fq, as, fr, fs, cD, ft, cE, cF, cG, cH, fu int32
	var fv, fw, at, fx, fy, fz, cI, fA, cJ, cK, fB, F, au, cL, av, fC int32
	var aw, fD, fE, cM, fF, cN, cO, cP, fG, cQ, cR, cS, ax, cT, ay, fH int32
	var az, fI, fJ, cU, fK, aA, cV, cW, y, fL, aB, fM, fN, fO, fP, n int32
	var aC, cX, aD, fQ, aE, fR, fS, cY, fT, aF, cZ, c0, z, fU, aG, fV int32
	var fW, fX, fY, c1, aH, o, c2, aI, fZ, aJ, f0, f1, c3, f2, c4, c5 int32
	var c6, c7, f3, f4, f5, c8, aK, f6, aL, f7, f8, c9, f9, da, db, dc int32
	var ga, gb, aM, dd, aN, gc, aO, gd, ge, de, gf, df, dg, dh, gg, gh int32
	var p, gi, aP, gj, aQ, gk, gl, gm, di, aR, gn, gp, dj, aS, gq, aT int32
	var gr, gs, dk, gt, dl, dm, dn, gu, gv, aU, do, aV, gw, aW, gx, gy int32
	var dp, gz, dq, dr, ds, gA, gB, aX, dt, aY, gC, aZ, gD, gE, du, gF int32
	var dv, dw, dx, gG, gH, a0, dy, a1, gI, a2, gJ, gK, dz, gL, dA, dB int32
	var dC, gM, gN, a3, dD, a4, gO, a5, gP, gQ, dE, gR, dF, dG, dH, gS int32
	var gT, a6, dI, a7, gU, a8, gV, gW, dJ, gX, dK, dL, dM, gY, gZ, q int32
	var dN, a9, g0, ba, g1, g2, dO, g3, dP, dQ, dR, dS, g4, g5, g6, g7 int32
	var bb, g8, bc, g9, ha, hb, dT, bd, hc, hd, r, dU, be, he, bf, hf int32
	var hg, dV, hh, dW, dX, dY, dZ, hi, hj, hk, hl, bg, hm, bh, hn, ho int32
	var hp, d0, bi, hq, hr, s, d1, bj, hs, bk, ht, hu, d2, hv, d3, d4 int32
	var d5, d6, hw, hx, hy, hz, bl, hA, bm, hB, hC, hD, d7, bn, hE, hF int32
	var t, d8, bo, hG, bp, hH, hI, d9, hJ, ea, eb, ec, ed, hK, hL, hM int32
	var hN, bq, hO, br, hP, hQ, hR, ee, bs, hS, hT, bt, ef, bu, hU, bv int32
	var hV, hW, eg, hX, bw, eh, ei, bx, hY, hZ, ej, by, ek, h0, bz, h1 int32
	var el, em, bA, h2, bB, h3, h4, h5, en, bC, h6, h7, A int32
	var eo float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = er, eE, eJ, eP, eY, e7, fd, fk, fr, fy, fD, fI, fR, f0, f7, gd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gk, gr, gx, gD, gJ, gP, gV, g1, g9, hf, hn, ht, hB, hH, hP, hV
	_ = h3
	G = 0
	ep = m.G0
	b = ep - 1104
	m.G0 = b
	if l2 == G {
		goto k
	}
	if l3&32 == 0 {
		goto e
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < ew {
		goto e
	}
	K = 0
	ex = Fn11629(m, l1, l2, b+4, b+8, K, K, K)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	switch ex - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b5 = l2 + Y + 2
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b5) < uint32(eT) {
		ab = X
		ac = Y
		goto i
	}
	Z = b5
	aa = Y
o:
	b6 = -1
	eU = Fn11736(m, l0, Z, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if Z == -1 {
		A = b6
		goto c
	}
	if eU == 0 {
		A = b6
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 != 0 {
		ab = b7
		ac = aa
		goto i
	}
	ae = 1
	b8 = aa
p:
	eY = Fn11736(m, l0, ae, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = e0
	af = ae
	u = b8
q:
	e1 = 34
	*(*uint8)(unsafe.Add(a, uint32(b9+af+15))) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ca = l3 & 256
	cb = l3 & 1
	e = l1
	i = l2
	v = G
r:
	if i&1 != 0 {
		goto s
	}
	j = v
	E = i
t:
	if i != 1 {
		goto u
	}
	w = j
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto w
	}
	ak = w
x:
	e7 = Fn11736(m, l0, ak, 0)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = cm
	al = ak
	co = e9
y:
	if w != 0 {
		goto z
	}
A:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = al
	el = cp
	em = al
B:
	bA = em + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bA) < uint32(h2) {
		en = el
		bC = bA
		goto C
	}
	bB = bA
D:
	h3 = Fn11736(m, l0, bB, 0)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = h5
	bC = bB
C:
	h6 = 34
	*(*uint8)(unsafe.Add(a, uint32(en+bC+15))) = uint8(h6)
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h7)+12)) = bC
f:
	A = 0
c:
	m.G0 = b + 1104
	return A
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto E
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bD + 2
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(eq) {
		bF = I
		bG = H
		bH = bD
		goto F
	}
	J = I
G:
	er = Fn11736(m, l0, J, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = J
	bG = bE
	bH = et
F:
	eu = 8738
	*(*uint16)(unsafe.Add(a, uint32(bG+bH)+16)) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = bF
	goto f
E:
	J = 2
	goto G
a:
	return 0
m:
	eo = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eo)<<1) {
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = Fn11793(m, eo, eI, 46, 101, b+16)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	h = Fn27955(m, b+16)
	a = m.M
	if l3&1024 == 0 {
		d = h
		goto g
	}
	bU = 46
	bV = Fn27947(m, b+16, bU)
	a = m.M
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eL == bU {
		goto H
	}
	bW = 0
I:
	if bW != 0 {
		d = h
		goto g
	}
	if 1074 < uint32(h) {
		d = h
		goto g
	}
	bX = b + 16
	eM = 12334
	*(*uint16)(unsafe.Add(a, uint32(bX+h))) = uint16(eM)
	bY = h + 2
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(bY+bX))) = uint8(eN)
	d = bY
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto J
	}
	W = d
K:
	eP = Fn11736(m, l0, W, 0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = W
	b2 = b0
	b3 = eR
L:
	if d != 0 {
		goto M
	}
N:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = b1
	goto f
l:
	bI = b + 47
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L < 0 {
		goto O
	}
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(eB)
	bM = bI
	C = L
P:
	P = bM - 1
	bN = 10
	bO = base.I32_div_u_s(C, bN)
	eC = C - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(eC)
	if 9 < uint32(C) {
		bM = P
		C = bO
		goto P
	}
	Q = P
Q:
	D = bI - Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		goto R
	}
	T = D
S:
	eE = Fn11736(m, l0, T, 0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = T
	bS = bQ
	bT = eG
T:
	if D != 0 {
		goto U
	}
V:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = bR
	goto f
O:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(bJ)
	N = b + 46
	B = bJ - L
W:
	bK = 10
	bL = base.I32_div_u_s(B, bK)
	ez = B - bL*bK | 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ez)
	O = N - 1
	if 9 < uint32(B) {
		N = O
		B = bL
		goto W
	}
	eA = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(eA)
	Q = O
	goto Q
R:
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bP + D
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(eD) {
		bR = S
		bS = R
		bT = bP
		goto T
	}
	T = S
	goto S
U:
	base.MemoryCopy(m, bS+bT+16, Q, D)
	goto V
H:
	bW = bV
	goto I
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = bZ + d
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(eO) {
		b1 = V
		b2 = U
		b3 = bZ
		goto L
	}
	W = V
	goto K
M:
	b4 = 16
	base.MemoryCopy(m, b2+b3+b4, b+b4, d)
	goto N
i:
	eW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = eW + 1
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(eX) {
		b9 = ab
		af = ad
		u = ac
		goto q
	}
	ae = ad
	b8 = ac
	goto p
n:
	Z = l2 + 2
	aa = G
	goto o
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bz == 0 {
		bB = 1
		goto D
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	el = bz
	em = h1
	goto B
h:
	fa = *(*int32)(unsafe.Add(a, _consts[1]))
	if fa != 0 {
		goto Y
	}
	if g != 0 {
		goto Z
	}
	k = e
aa:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if cv < 0 {
		goto ab
	}
	aH = cv & 255
	switch aH - 8 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	case 4:
		goto af
	case 5:
		goto ag
	case 26:
		goto ah
	case 30:
		goto ai
	case 31:
		goto aj
	case 39:
		goto ak
	case 52:
		goto al
	case 54:
		goto am
	case 84:
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		goto ao
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = ef + 6
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bu) < uint32(hU) {
		bw = bt
		eh = bu
		ei = ef
		goto ap
	}
	bv = bu
aq:
	hV = Fn11736(m, l0, bv, 0)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	hX = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bw = eg
	eh = bv
	ei = hX
ap:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eh
	bx = bw + ei
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = 808482140
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aH&15)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(bx)+21)) = uint8(hY)
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>4))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(bx)+20)) = uint8(hZ)
b:
	ej = 1
	by = x - ej
	ek = k + ej
ar:
	if by != 0 {
		goto as
	}
	goto X
s:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e+v))))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cc)>>3)&28)+uint32(_consts[3])))
	if int32(uint32(e3)>>(uint(cc)%32))&1 == 0 {
		cd = 1
		ce = v + cd
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
		j = ce
		E = i - cd
		goto t
	}
	x = i
	g = v
	goto h
at:
	x = E - f
	g = f + j
	goto h
au:
	x = f ^ -1 + E
	g = ci
	goto h
u:
	f = 0
av:
	cf = f + (e + j)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cg)>>3)&28)+uint32(_consts[3])))
	if int32(uint32(e4)>>(uint(cg)%32))&1 != 0 {
		goto at
	}
	ch = f + j
	ag = 1
	ci = ch + ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(cf+ag))))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>3)&28)+uint32(_consts[3])))
	if int32(uint32(e5)>>(uint(cj)%32))&ag != 0 {
		goto au
	}
	ck = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch + ck
	ah = f + ck
	if E != ah {
		f = ah
		goto av
	}
	w = ah + j
	goto v
w:
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = cl + w
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(e6) {
		cn = ai
		al = aj
		co = cl
		goto y
	}
	ak = aj
	goto x
z:
	base.MemoryCopy(m, cn+co+16, e, w)
	goto A
Y:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = u
	A = -1
	goto c
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto aw
	}
	ao = g
ax:
	fd = Fn11736(m, l0, ao, 0)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = ao
	ct = cr
	cu = ff
ay:
	if g != 0 {
		goto az
	}
aA:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = cs
	fh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	k = e + fh
	goto aa
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = cq + g
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(fc) {
		cs = an
		ct = am
		cu = cq
		goto ay
	}
	ao = an
	goto ax
az:
	base.MemoryCopy(m, ct+cu+16, e, g)
	goto aA
ab:
	l = Fn7543(m, 0, k, x, b+16, b+8)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fi != 0 {
		goto aB
	}
	if ca != 0 {
		goto aC
	}
	if uint32(l) < 65536 {
		n = l
		goto j
	}
	cQ = l + 16711680
	cR = int32(uint32(cQ) >> 10)
	cS = cR&10239 | 55296
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax == 0 {
		goto aD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = cT + 6
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) < uint32(fH) {
		aA = ax
		cV = ay
		cW = cT
		goto aE
	}
	az = ay
aF:
	fI = Fn11736(m, l0, az, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aA = cU
	cV = az
	cW = fK
aE:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cV
	y = aA + cW
	fL = 30044
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(fL)
	aB = 15
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cR&aB)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+21)) = uint8(fM)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cS)>>12))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(fN)
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cQ)>>14)&aB)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(fO)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cS)>>8)&aB)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+19)) = uint8(fP)
	n = l&1023 | 56320
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == 0 {
		goto aG
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = cX + 6
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fQ) {
		aF = aC
		cZ = aD
		c0 = cX
		goto aH
	}
	aE = aD
aI:
	fR = Fn11736(m, l0, aE, 0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	fT = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aF = cY
	cZ = aE
	c0 = fT
aH:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cZ
	z = aF + c0
	fU = 30044
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(fU)
	aG = 15
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(n&aG)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+21)) = uint8(fV)
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>12))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(fW)
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&aG)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>8)&aG)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+19)) = uint8(fY)
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	by = x - c1
	ek = k + c1
	goto ar
aB:
	if l3&1048576 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2097152 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if l3&512 != 0 {
		goto aK
	}
aL:
	A = -1
	goto c
aJ:
	if ca != 0 {
		goto aM
	}
	if c == 0 {
		goto aN
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = cC + 6
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(fq) {
		cE = c
		cF = ar
		cG = cC
		goto aO
	}
	as = ar
aP:
	fr = Fn11736(m, l0, as, 0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ft = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = cD
	cF = as
	cG = ft
aO:
	cH = cE + cG
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(cH)+20)) = uint16(fu)
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = cF
	goto d
aM:
	if c == 0 {
		goto aQ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = cw + 3
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(fj) {
		cy = c
		cz = ap
		cA = cw
		goto aR
	}
	aq = ap
aS:
	fk = Fn11736(m, l0, aq, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = aq
	cA = fm
aR:
	cB = cy + cA
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(cB)+18)) = uint8(fn)
	fo = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(cB)+16)) = uint16(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = cz
	goto d
aQ:
	aq = 3
	goto aS
aN:
	as = 6
	goto aP
aK:
	at = u + 4
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(fx) <= uint32(at) {
		goto aT
	}
	cJ = c
	cK = u
aU:
	*(*int32)(unsafe.Add(a, uint32(cJ+cK)+16)) = 1819047278
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fB)+12)) = at
	goto aL
aT:
	fy = Fn11736(m, l0, at, 0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	fA = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = cI
	cK = fA
	goto aU
aC:
	if base.B2i32(l3&2048 == 0)&base.B2i32(4294967293 < uint32(l-8234)) != 0 {
		n = l
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto aV
	}
	aw = F
aW:
	fD = Fn11736(m, l0, aw, 0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	fF = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = aw
	cO = cM
	cP = fF
aX:
	if F != 0 {
		goto aY
	}
aZ:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = cN
	goto d
aV:
	cL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = cL + F
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(fC) {
		cN = av
		cO = au
		cP = cL
		goto aX
	}
	aw = av
	goto aW
aY:
	base.MemoryCopy(m, cO+cP+16, k, F)
	goto aZ
aD:
	az = 6
	goto aF
aG:
	aE = 6
	goto aI
aj:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&4 != 0 {
		goto a0
	}
	if t == 0 {
		goto a1
	}
	hN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = hN + 1
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bq) < uint32(hO) {
		ee = t
		bs = bq
		goto a2
	}
	br = bq
a3:
	hP = Fn11736(m, l0, br, 0)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = hR
	bs = br
a2:
	hS = 39
	*(*uint8)(unsafe.Add(a, uint32(ee+bs+15))) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = bs
	goto b
ai:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2 != 0 {
		goto a4
	}
	if s == 0 {
		goto a5
	}
	hz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = hz + 1
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bl) < uint32(hA) {
		d7 = s
		bn = bl
		goto a6
	}
	bm = bl
a7:
	hB = Fn11736(m, l0, bm, 0)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = hD
	bn = bm
a6:
	hE = 38
	*(*uint8)(unsafe.Add(a, uint32(d7+bn+15))) = uint8(hE)
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hF)+12)) = bn
	goto b
am:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
		goto a8
	}
	if r == 0 {
		goto a9
	}
	hl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = hl + 1
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(hm) {
		d0 = r
		bi = bg
		goto ba
	}
	bh = bg
bb:
	hn = Fn11736(m, l0, bh, 0)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	d0 = hp
	bi = bh
ba:
	hq = 62
	*(*uint8)(unsafe.Add(a, uint32(d0+bi+15))) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = bi
	goto b
al:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
		goto bc
	}
	if q == 0 {
		goto bd
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = g7 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(g8) {
		dT = q
		bd = bb
		goto be
	}
	bc = bb
bf:
	g9 = Fn11736(m, l0, bc, 0)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = hb
	bd = bc
be:
	hc = 60
	*(*uint8)(unsafe.Add(a, uint32(dT+bd+15))) = uint8(hc)
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hd)+12)) = bd
	goto b
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a6 == 0 {
		goto bg
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = dI + 2
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a7) < uint32(gU) {
		dK = a6
		dL = a7
		dM = dI
		goto bh
	}
	a8 = a7
bi:
	gV = Fn11736(m, l0, a8, 0)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	gX = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	dK = dJ
	dL = a8
	dM = gX
bh:
	gY = 29788
	*(*uint16)(unsafe.Add(a, uint32(dK+dM)+16)) = uint16(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = dL
	goto b
ag:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 == 0 {
		goto bj
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = dD + 2
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a4) < uint32(gO) {
		dF = a3
		dG = a4
		dH = dD
		goto bk
	}
	a5 = a4
bl:
	gP = Fn11736(m, l0, a5, 0)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gR = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dF = dE
	dG = a5
	dH = gR
bk:
	gS = 29276
	*(*uint16)(unsafe.Add(a, uint32(dF+dH)+16)) = uint16(gS)
	gT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gT)+12)) = dG
	goto b
ae:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 == 0 {
		goto bm
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = dy + 2
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(gI) {
		dA = a0
		dB = a1
		dC = dy
		goto bn
	}
	a2 = a1
bo:
	gJ = Fn11736(m, l0, a2, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	gL = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	dA = dz
	dB = a2
	dC = gL
bn:
	gM = 28252
	*(*uint16)(unsafe.Add(a, uint32(dA+dC)+16)) = uint16(gM)
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gN)+12)) = dB
	goto b
af:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aX == 0 {
		goto bp
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = dt + 2
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aY) < uint32(gC) {
		dv = aX
		dw = aY
		dx = dt
		goto bq
	}
	aZ = aY
br:
	gD = Fn11736(m, l0, aZ, 0)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = du
	dw = aZ
	dx = gF
bq:
	gG = 26204
	*(*uint16)(unsafe.Add(a, uint32(dv+dx)+16)) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = dw
	goto b
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		goto bs
	}
	do = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = do + 2
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(gw) {
		dq = aU
		dr = aV
		ds = do
		goto bt
	}
	aW = aV
bu:
	gx = Fn11736(m, l0, aW, 0)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = dp
	dr = aW
	ds = gz
bt:
	gA = 25180
	*(*uint16)(unsafe.Add(a, uint32(dq+ds)+16)) = uint16(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = dr
	goto b
ak:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&64 != 0 {
		goto bv
	}
	if p == 0 {
		goto bw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aS = dj + 2
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(gq) {
		dl = p
		dm = aS
		dn = dj
		goto bx
	}
	aT = aS
by:
	gr = Fn11736(m, l0, aT, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = aT
	dn = gt
bx:
	gu = 12124
	*(*uint16)(unsafe.Add(a, uint32(dl+dn)+16)) = uint16(gu)
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = dm
	goto b
an:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto bz
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = dd + 2
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) < uint32(gc) {
		df = aM
		dg = aN
		dh = dd
		goto bA
	}
	aO = aN
bB:
	gd = Fn11736(m, l0, aO, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	gf = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = de
	dg = aO
	dh = gf
bA:
	gg = 23644
	*(*uint16)(unsafe.Add(a, uint32(df+dh)+16)) = uint16(gg)
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = dg
	goto b
ah:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&8 != 0 {
		goto bC
	}
	if o == 0 {
		goto bD
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = c8 + 2
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(f6) {
		da = o
		db = aK
		dc = c8
		goto bE
	}
	aL = aK
bF:
	f7 = Fn11736(m, l0, aL, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f9 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = c9
	db = aL
	dc = f9
bE:
	ga = 8796
	*(*uint16)(unsafe.Add(a, uint32(da+dc)+16)) = uint16(ga)
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = db
	goto b
bC:
	if o == 0 {
		goto bG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aI = c2 + 6
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fZ) {
		c4 = o
		c5 = aI
		c6 = c2
		goto bH
	}
	aJ = aI
bI:
	f0 = Fn11736(m, l0, aJ, 0)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = c3
	c5 = aJ
	c6 = f2
bH:
	c7 = c4 + c6
	f3 = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(c7)+20)) = uint16(f3)
	f4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c7)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = c5
	goto b
bG:
	aJ = 6
	goto bI
bD:
	aL = 2
	goto bF
bz:
	aO = 2
	goto bB
bv:
	if p == 0 {
		goto bJ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = gi + 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(gj) {
		di = p
		aR = aP
		goto bK
	}
	aQ = aP
bL:
	gk = Fn11736(m, l0, aQ, 0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = gm
	aR = aQ
bK:
	gn = 47
	*(*uint8)(unsafe.Add(a, uint32(di+aR+15))) = uint8(gn)
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gp)+12)) = aR
	goto b
bJ:
	aQ = 1
	goto bL
bw:
	aT = 2
	goto by
bs:
	aW = 2
	goto bu
bp:
	aZ = 2
	goto br
bm:
	a2 = 2
	goto bo
bj:
	a5 = 2
	goto bl
bg:
	a8 = 2
	goto bi
bc:
	if q == 0 {
		goto bM
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a9 = dN + 6
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a9) < uint32(g0) {
		dP = q
		dQ = a9
		dR = dN
		goto bN
	}
	ba = a9
bO:
	g1 = Fn11736(m, l0, ba, 0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = dO
	dQ = ba
	dR = g3
bN:
	dS = dP + dR
	g4 = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(dS)+20)) = uint16(g4)
	g5 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(dS)+16)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = dQ
	goto b
bM:
	ba = 6
	goto bO
bd:
	bc = 1
	goto bf
a8:
	if r == 0 {
		goto bP
	}
	dU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = dU + 6
	he = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) < uint32(he) {
		dW = r
		dX = be
		dY = dU
		goto bQ
	}
	bf = be
bR:
	hf = Fn11736(m, l0, bf, 0)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	hh = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = dV
	dX = bf
	dY = hh
bQ:
	dZ = dW + dY
	hi = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(dZ)+20)) = uint16(hi)
	hj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(dZ)+16)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hk)+12)) = dX
	goto b
bP:
	bf = 6
	goto bR
a9:
	bh = 1
	goto bb
a4:
	if s == 0 {
		goto bS
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bj = d1 + 6
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bj) < uint32(hs) {
		d3 = s
		d4 = bj
		d5 = d1
		goto bT
	}
	bk = bj
bU:
	ht = Fn11736(m, l0, bk, 0)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hv = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = d2
	d4 = bk
	d5 = hv
bT:
	d6 = d3 + d5
	hw = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(d6)+20)) = uint16(hw)
	hx = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = d4
	goto b
bS:
	bk = 6
	goto bU
a5:
	bm = 1
	goto a7
a0:
	if t == 0 {
		goto bV
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = d8 + 6
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bo) < uint32(hG) {
		ea = t
		eb = bo
		ec = d8
		goto bW
	}
	bp = bo
bX:
	hH = Fn11736(m, l0, bp, 0)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hJ = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ea = d9
	eb = bp
	ec = hJ
bW:
	ed = ea + ec
	hK = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(ed)+20)) = uint16(hK)
	hL = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(ed)+16)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = eb
	goto b
bV:
	bp = 6
	goto bX
a1:
	br = 1
	goto a3
ao:
	bv = 6
	goto aq
as:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = ek
	i = by
	v = h0
	goto r
}
func Fn3732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, cx, c, K, L, aQ, aR, aS, aT, aU, aV, aW, ah, cy, cz, aX int32
	var aY, N, aZ, ai, aj, ak, al, h, g, O, b, u, k, v, a0, cA int32
	var cB, cC, a1, a2, cD, cE, P, G, am, y, z, cF, cG, cH, cI, a3 int32
	var cJ, cK, cL, a4, a5, cM, cN, an, ao, i, j, ap, H, A, aq, Q int32
	var x, ar, R, as, S, T, at, B, a6, a7, a8, au, a9, ba, cO, cP int32
	var bb, bc, bd, cQ, cR, av, aw, be, cS, I, bf, bg, bh, ax, bi, bj int32
	var bk, cT, cU, bl, bm, bn, bo, bp, cV, U, V, bq, br, bs, bt, bu int32
	var bv, ay, cW, cX, bw, bx, by, bz, bA, az, aA, bB, bC, aB, aC, bD int32
	var bE, bF, aD, aE, W, bG, bH, bI, bJ, bK, bL, aF, cY, cZ, bM, bN int32
	var X, c0, c1, c2, c3, c4, c5, c6, c7, c8, Y, e, l, n, c9, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, C, bW, bX, bY, bZ, aG, da, f, b0 int32
	var b1, b2, db, d, aH, dc, dd, de, Z, aa, b3, b4, b5, b6, b7, b8 int32
	var aI, df, dg, b9, ca, cb, cc, cd, aJ, aK, aL, aM, aN, ab, ce, cf int32
	var cg, ch, ci, cj, aO, dh, di, ck, cl, ac, ad, cm, dj, dk, cn, co int32
	var dl, dm, cp, ae, af, dn, do, cq, o, dp, dq, D, E, dr, ds, dt int32
	var du, cr, ag, dv, cs, J, aP, ct, cu, dw, dx, cv, cw, dy, p, q int32
	var r, s, t, w int32
	F = 0
	cx = m.G0
	c = cx - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aQ = l2 + 4
	if uint32(L-K) < uint32(l1) {
		goto H
	}
I:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto J
	}
	aZ = N & 65535
	if 16777215 < uint32(N) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	ai = aZ
	aj = F
	ak = F
	al = 1
x:
	h = l0
	g = l1
	O = al
	b = ai
	u = aj
	k = N
	v = ak
o:
	switch O {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	H = int32(uint32(k)>>16) & 255
	A = int32(uint32(k) >> 24)
	aq = u
	Q = k
	x = v
N:
	ar = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[18])))
	if ar < H {
		goto O
	}
	R = H + x
	as = 1
	S = as - x
	T = H
	at = A*12 + H<<(uint(as)%32) + 22483376
	B = aq
P:
	if S == 1 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if be != cS {
		goto R
	}
	by = B + 4
	bz = 1
	bA = T + bz
	if ar+as != bA {
		S = S + bz
		T = bA
		at = at + 2
		B = by
		goto P
	}
	az = R + (ar ^ -1)
	aA = by
S:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(A*12)+uint32(_consts[19]))))
	bC = 94
	aB = base.I32_div_u_s(bB, bC)
	aC = bB - aB*bC
	bD = 1
	if aB&bD != 0 {
		goto T
	}
	if uint32(aC&65535) < 63 {
		goto U
	}
	bE = 33
V:
	bF = aC + bE + 32
W:
	aD = az + 2
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aE-W) < uint32(aD) {
		goto X
	}
	X = W
Y:
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(bF)
	c0 = int32(uint32(aB)>>(uint(bD)%32)) + 129
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X + 2
	p = aA
	q = az
	r = aA
	s = Q
	t = x
e:
	h = p
	g = q
	O = 0
	u = r
	k = s
	v = t
	goto o
m:
	m.G0 = c + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = w
	goto m
K:
	ai = aZ
	aj = l0
	ak = l1
	al = 2
	goto x
J:
	ai = F
	aj = F
	ak = F
	al = 0
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	w = L
	goto f
H:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = L - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(l1) < uint32(aU) {
		goto aa
	}
	aV = l1
ab:
	aW = aV + aT
	ah = Fn9502(m, aR, aS, aW, 17)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	if ah == 0 {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	aX = 16
	aY = ah + aX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY + aW
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K - cz + aY - aX
	goto I
aa:
	aV = aU
	goto ab
c:
	return
y:
	if uint32(J) <= 255 {
		goto ac
	}
	dw = Fn3733(m, l2, c+12, c+8, aP+2)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	if dw != 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cw = 8
	dy = J<<(uint(cw)%32) | int32(uint32(J)>>(uint(cw)%32))
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cv + 2
ad:
	p = ct
	q = aP
	r = u
	s = k
	t = v
	goto e
i:
	D = 22484528
	E = 3
ae:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if dr == b {
		goto af
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	if b == ds {
		goto ag
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(D+4))))
	if dt != b {
		goto ah
	}
	ag = E - 1
p:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[20]))))
	cs = dv
ai:
	J = cs
	aP = g
	ct = h
	goto y
q:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = dq
	goto f
n:
	if g == 0 {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	switch cp - 63610 {
	case 0:
		goto ak
	case 1, 2, 3:
		goto i
	case 4:
		goto al
	case 5:
		goto am
	default:
	}
	if cp != 8413 {
		goto i
	}
	if b == 22823 {
		o = 37
		goto g
	}
	if b == 23567 {
		goto an
	}
	if b != 25511 {
		goto i
	}
	o = 39
g:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[21]))))
	J = dp
	aP = g - 1
	ct = h + 4
	goto y
ao:
	ad = z - 2
	goto n
ap:
	ad = z - 1
	goto n
r:
	aM = g + 2
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aN-ab) < uint32(aM) {
		goto aq
	}
	ac = ab
ar:
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac + 2
	p = h
	q = g
	r = u
	s = k
	t = v
	goto e
a:
	if uint32(d) <= 32895 {
		goto as
	}
at:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dd
	Fn3932(m, b, 2749, l2)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	if uint32(g) <= uint32(aa-Z) {
		p = h
		q = g
		r = u
		s = k
		t = v
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b4 = 1
	b5 = aa - b3 - 16
	b6 = int32(uint32(b5) >> (uint(b4) % 32))
	if uint32(g) < uint32(b6) {
		goto au
	}
	b7 = g
av:
	b8 = b7 + b5
	aI = Fn9502(m, b3, b4, b8, 17)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto c
	}
	if aI != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	w = aa
	goto f
ax:
	d = 92
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	w = aE
	goto f
az:
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = db
	goto q
s:
	if Y != 0 {
		d = Y
		goto a
	}
	switch b - 160 {
	case 0:
		d = b
		goto a
	case 1, 2, 3, 4:
		goto aA
	case 5:
		goto ax
	default:
	}
	if b == 65340 {
		aK = 385
		aL = 95
		goto r
	}
aA:
	if 8544 <= uint32(b) {
		goto aB
	}
	bZ = 0
	aG = b - 8457
	if 24 < uint32(aG) {
		d = bZ
		goto a
	}
	if int32(base.Ui32(int32(16786433))>>(uint(aG)%32))&1 == 0 {
		d = bZ
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[22])))
	f = da
b:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	b1 = 94
	b2 = base.I32_div_u_s(b0, b1)
	d = b2<<8 + (b0-b2*b1+33)&65535 + 8448
	goto a
aC:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[23]))))
	Y = c8
	goto s
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c2
	Fn3932(m, b, 2749, l2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c5
	c6 = Fn3733(m, l2, c+12, c+8, g)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto c
	}
	if c6 == 0 {
		p = h
		q = g
		r = ao
		s = k
		t = an
		goto e
	}
	goto m
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		H = 3
		A = j
		aq = ao
		Q = ap
		x = an
		goto N
	}
	O = 2
	u = ao
	k = ap
	v = an
	goto o
aD:
	if i <= 26376 {
		goto aE
	}
	if i == 26377 {
		goto aF
	}
	if i != 36001 {
		goto j
	}
	j = 11
	goto d
aG:
	switch i - 70 {
	case 0:
		j = 5
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto j
	case 18:
		goto aH
	default:
	}
	if i != 120 {
		goto j
	}
	j = 7
	goto d
M:
	if uint32(b) <= 1119 {
		goto aI
	}
	if uint32(b+-8192) <= 4351 {
		goto aJ
	}
	if uint32(b-19968) <= 20991 {
		goto aK
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(b) < uint32(a2) {
		P = a1
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(cD) <= uint32(b) {
		P = a1
		goto z
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32((b-a2)<<1)+uint32(_consts[26]))))
	P = cE
z:
	if 8192 <= uint32(b) {
		am = P
		goto A
	}
	Y = P
	goto s
L:
	if g == 0 {
		goto az
	}
	a0 = 1
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	h = h + 4
	g = g - a0
	O = a0
	b = cA
	goto o
aI:
	if b == 92 {
		d = 128
		goto a
	}
	if b != 169 {
		goto aC
	}
	d = 253
	goto a
A:
	y = 22484528
	z = 3
aL:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cF == b {
		goto aM
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if b == cG {
		goto ao
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(y+4))))
	if b == cH {
		goto ap
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	if b == cI {
		ad = z
		goto n
	}
	a3 = z + 4
	if a3 != 47 {
		y = y + 8
		z = a3
		goto aL
	}
	if 2 < uint32(b-63584) {
		Y = am
		goto s
	}
	if g == 0 {
		goto aN
	}
	an = g - 1
	ao = h + 4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	switch b - 63584 {
	case 0:
		goto aO
	case 1:
		goto aG
	default:
		goto aD
	}
k:
	am = G & 65535
	goto A
aP:
	G = 11293
	goto k
aJ:
	switch b - 8470 {
	case 0:
		goto aP
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto aQ
	case 12:
		G = 254
		goto k
	default:
	}
	if b == 8212 {
		G = 8509
		goto k
	}
aQ:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[27]))))
	G = cB
	goto k
aK:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[28]))))
	G = cC
	goto k
aM:
	ad = z - 3
	goto n
aN:
	if l3 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	a4 = c + 8
	a5 = c + 12
aS:
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(a4)))
	w = cN
	goto f
aR:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cK
	Fn3932(m, b, 2749, l2)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	a4 = aQ
	a5 = l2
	goto aS
aO:
	if i <= 119 {
		goto aT
	}
	if i == 120 {
		goto aU
	}
	if i != 8595 {
		goto j
	}
	j = 4
	goto d
aU:
	j = 3
	goto d
aV:
	j = 2
	goto d
aW:
	j = 1
	goto d
aT:
	switch i - 84 {
	case 0:
		goto aW
	case 1, 2, 3:
		goto j
	case 4:
		goto aV
	default:
	}
	if i == 48 {
		j = 0
		goto d
	}
	goto j
aH:
	j = 6
	goto d
aE:
	if i == 88 {
		j = 8
		goto d
	}
	if i != 120 {
		goto j
	}
	j = 9
	goto d
aF:
	j = 10
	goto d
O:
	az = x
	aA = aq
	goto S
Q:
	if l3 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A<<24 | R<<16 | b
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = cQ
	aw = cR
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	w = av
	goto f
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(R) < 2 {
		av = a6
		aw = a7
		goto B
	}
	a8 = a6
	au = A*12 + 22483378
	a9 = R - 1
	ba = a7
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	Fn3932(m, cO, 2749, l2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	bd = a9 - 1
	if bd != 0 {
		a8 = bb
		au = au + 2
		a9 = bd
		ba = bc
		goto aY
	}
	av = bb
	aw = bc
	goto B
R:
	I = 0 - S
	bf = B + 4
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 2 <= uint32(T) {
		goto aZ
	}
	bo = bg
	bp = bh
a0:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp
	Fn3932(m, be, 2749, l2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	if uint32(I) <= uint32(V-U) {
		p = bf
		q = I
		r = B
		s = Q
		t = x
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	br = 1
	bs = V - bq - 16
	bt = int32(uint32(bs) >> (uint(br) % 32))
	if uint32(I) < uint32(bt) {
		goto a1
	}
	bu = I
a2:
	bv = bu + bs
	ay = Fn9502(m, bq, br, bv, 17)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	if ay != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	w = V
	goto f
aZ:
	ax = A*12 + 22483378
	bi = bg
	bj = 1
	bk = bh
a4:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	Fn3932(m, cT, 2749, l2)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = bj + 1
	if T != bn {
		ax = ax + 2
		bi = bl
		bj = bn
		bk = bm
		goto a4
	}
	bo = bl
	bp = bm
	goto a0
a1:
	bu = bt
	goto a2
a3:
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ay
	bw = 16
	bx = ay + bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx + bv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U - cX + bx - bw
	p = bf
	q = I
	r = B
	s = Q
	t = x
	goto e
T:
	bF = aC - 97
	goto W
U:
	bE = 32
	goto V
X:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bH = 1
	bI = aE - bG - 16
	bJ = int32(uint32(bI) >> (uint(bH) % 32))
	if uint32(aD) < uint32(bJ) {
		goto a5
	}
	bK = aD
a6:
	bL = bK + bI
	aF = Fn9502(m, bG, bH, bL, 17)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	if aF == 0 {
		goto ay
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aF
	bM = 16
	bN = aF + bM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + bL
	X = W - cZ + bN - bM
	goto Y
a5:
	bK = bJ
	goto a6
t:
	f = 22484892
	goto b
a7:
	if b != 12436 {
		d = e
		goto a
	}
	goto t
u:
	f = 22484888
	goto b
v:
	f = 22484884
	goto b
C:
	f = 22484880
	goto b
w:
	f = 22484876
	goto b
D:
	f = 22484872
	goto b
E:
	f = 22484868
	goto b
F:
	f = 22484864
	goto b
a8:
	f = 22484860
	goto b
G:
	f = 22484856
	goto b
a9:
	if b != 8895 {
		d = e
		goto a
	}
	f = 22484852
	goto b
ba:
	f = 22484848
	goto b
bb:
	f = 22484844
	goto b
bc:
	f = 22484840
	goto b
bd:
	f = 22484836
	goto b
be:
	f = 22484832
	goto b
bf:
	f = 22484828
	goto b
bg:
	f = 22484824
	goto b
bh:
	f = 22484820
	goto b
bi:
	switch b - 12292 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		d = e
		goto a
	case 25:
		f = 22484880
		goto b
	case 27:
		goto v
	case 28:
		goto u
	default:
	}
	if b == 12436 {
		goto t
	}
	d = e
	goto a
bj:
	switch b - 9742 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		d = e
		goto a
	case 14:
		f = 22484860
		goto b
	case 15:
		goto F
	case 16:
		goto E
	case 17:
		goto D
	default:
	}
	switch b - 12292 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		d = e
		goto a
	case 25:
		goto C
	case 27:
		goto v
	case 28:
		goto u
	default:
	}
	if b == 12436 {
		goto t
	}
	d = e
	goto a
bk:
	if b <= 9741 {
		goto bl
	}
	switch b - 9742 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		d = e
		goto a
	case 14:
		goto a8
	case 15:
		goto F
	case 16:
		goto E
	case 17:
		goto D
	default:
	}
	switch b - 12292 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		d = e
		goto a
	case 25:
		goto C
	case 27:
		goto v
	case 28:
		goto u
	default:
		goto a7
	}
aB:
	if uint32(b) <= 8555 {
		l = -8544
		n = 22484736
		goto h
	}
	e = 0
	if uint32(b) < 8560 {
		d = e
		goto a
	}
	if uint32(b) < 8572 {
		l = -8560
		n = 22484742
		goto h
	}
	if uint32(b) < 9312 {
		goto bk
	}
	if uint32(b) < 9332 {
		l = -9312
		n = 22484748
		goto h
	}
	if uint32(b) < 9352 {
		l = -9332
		n = 22484754
		goto h
	}
	if uint32(b) < 9361 {
		l = -9352
		n = 22484760
		goto h
	}
	if uint32(b) < 9372 {
		d = e
		goto a
	}
	if uint32(b) < 9398 {
		l = -9372
		n = 22484766
		goto h
	}
	if uint32(b) < 10102 {
		goto bm
	}
	if uint32(b) < 10111 {
		l = -10102
		n = 22484772
		goto h
	}
	if uint32(b) < 12535 {
		goto bi
	}
	if uint32(b) < 12539 {
		l = -12535
		n = 22484778
		goto h
	}
	if uint32(b) < 12964 {
		goto bn
	}
	if 12969 < uint32(b) {
		goto bo
	}
	l = -12964
	n = 22484784
h:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	bO = c9 + (l + b)
	bP = 94
	bQ = base.I32_div_u_s(bO, bP)
	d = bQ<<8 | (bO - bQ*bP) + 8481
	goto a
l:
	bW = 65535
	bX = 94
	bY = base.I32_div_u_s(C&bW, bX)
	d = bY<<8 + (C-bY*bX+33)&bW + 8448
	goto a
bp:
	if uint32(b-65093) < 4294967275 {
		d = e
		goto a
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[29]))))
	if bV == 0 {
		d = e
		goto a
	}
	C = bV
	goto l
bn:
	if uint32(b) < 12842 {
		d = e
		goto a
	}
	if uint32(b) <= 12867 {
		goto bq
	}
	if uint32(b-12959) < 4294967287 {
		d = e
		goto a
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[30]))))
	if bU != 0 {
		C = bU
		goto l
	}
	d = e
	goto a
bm:
	if uint32(b) < 9824 {
		goto bj
	}
	if 9831 < uint32(b) {
		d = e
		goto a
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[31]))))
	if bS == 0 {
		d = e
		goto a
	}
	C = bS
	goto l
bo:
	if uint32(b) < 13056 {
		d = e
		goto a
	}
	if 13268 < uint32(b) {
		goto bp
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[32]))))
	if bR != 0 {
		C = bR
		goto l
	}
	d = e
	goto a
bq:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[33]))))
	if bT != 0 {
		C = bT
		goto l
	}
	d = e
	goto a
bl:
	switch b - 8644 {
	case 0:
		f = 22484816
		goto b
	case 1:
		goto bh
	case 2:
		goto bg
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		d = e
		goto a
	case 34:
		goto bf
	case 35:
		goto be
	case 36:
		goto bd
	case 37:
		goto bc
	default:
	}
	switch b - 8735 {
	case 0:
		goto bb
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		d = e
		goto a
	case 15:
		goto ba
	default:
		goto a9
	}
br:
	if uint32(d) <= 255 {
		goto bs
	}
	if uint32(d) < 24320 {
		goto bt
	}
	cc = 177
bu:
	cd = int32(uint32(int32(uint32(d)>>8)+511)>>1) + cc
	aJ = d & 255
	if d&256 != 0 {
		aK = cd
		aL = aJ - base.B2i32(uint32(aJ) < 96) + 32
		goto r
	}
	aK = cd
	aL = aJ + 126
	goto r
as:
	aH = 0
	if base.B2i32(d == aH)&base.B2i32(b != aH) == aH {
		goto br
	}
	goto at
au:
	b7 = b6
	goto av
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aI
	b9 = 16
	ca = aI + b9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca + b8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z - dg + ca - b9
	p = h
	q = g
	r = u
	s = k
	t = v
	goto e
bs:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cb + 1
	p = h
	q = g
	r = u
	s = k
	t = v
	goto e
bt:
	cc = 113
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	w = aN
	goto f
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cf = 1
	cg = aN - ce - 16
	ch = int32(uint32(cg) >> (uint(cf) % 32))
	if uint32(aM) < uint32(ch) {
		goto bw
	}
	ci = aM
bx:
	cj = ci + cg
	aO = Fn9502(m, ce, cf, cj, 17)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	if aO == 0 {
		goto bv
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aO
	ck = 16
	cl = aO + ck
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl + cj
	ac = ab - di + cl - ck
	goto ar
bw:
	ci = ch
	goto bx
aj:
	if l3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
		dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = dm
		goto q
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[20]))))
	dj = Fn3733(m, l2, c+12, c+8, 2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	if dj != 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = 8
	dl = cm<<(uint(co)%32) | int32(uint32(cm&65280)>>(uint(co)%32))
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn + 2
	goto q
al:
	ae = 22484528
	af = 0
by:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if b == dn {
		o = af
		goto g
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(ae+2))))
	if do != b {
		goto bz
	}
	o = af + 1
	goto g
bA:
	o = 36
	goto g
bB:
	o = 35
	goto g
an:
	o = 38
	goto g
ak:
	if 4 <= uint32(b-8678) {
		goto i
	}
	o = b - 8638
	goto g
am:
	switch b - 65351 {
	case 0:
		goto bB
	case 1, 2, 3, 4, 5:
		goto i
	case 6:
		goto bA
	default:
	}
	if b != 8230 {
		goto i
	}
	o = 34
	goto g
bz:
	cq = af + 2
	if cq == 34 {
		goto i
	}
	ae = ae + 4
	af = cq
	goto by
ag:
	ag = E - 2
	goto p
af:
	ag = E - 3
	goto p
ah:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(D+6))))
	if b == du {
		ag = E
		goto p
	}
	cr = E + 4
	if cr != 47 {
		D = D + 8
		E = cr
		goto ae
	}
	cs = am
	goto ai
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu + 1
	goto ad
}
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, bb, bc, bd, be, bf, bg, bh, b, bi, bj, bk, bl, v, bm, bn int32
	var bo, bp, bq, br, bs, bt, c, bu, bv, bw, d, bx, by, bz, bA, bB int32
	var w, bC, e, bD, bE, bF, bG, bH, x, y, bI, f, bJ, bK, bL, bM int32
	var bN, z, A, B, bO, g, bP, bQ, bR, bS, bT, C, bU, h, bV, bW int32
	var bX, bY, bZ, D, E, b0, i, b1, b2, b3, b4, b5, F, b6, j, b7 int32
	var b8, b9, ca, cb, G, cc, k, cd, ce, cf, cg, ch, H, I, J, ci int32
	var l, cj, ck, cl, cm, cn, K, L, co, n, cp, cq, cr, cs, ct, N int32
	var cu, o, cv, cw, cx, cy, cz, O, cA, p, cB, cC, cD, cE, cF, P int32
	var cG, q, cH, cI, cJ, cK, cL, Q, R, cM, r, cN, cO, cP, cQ, cR int32
	var S, cS, s, cT, cU, cV, cW, cX, T, U, cY, t, cZ, c0, c1, c2 int32
	var c3, V, c4, W, c5, c6, X, c7, Y, c8, c9, da, db, dc, dd, de int32
	var df, u, dg, dh, di, Z, dj, dk, aa, dl, ab, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, ac, ad, dv, dw, ae, af, dx, dy, ag, ah, dz, dA int32
	var ai, aj, dB, dC, ak, al, dD, dE, am, an, dF, dG, ao, ap, dH, dI int32
	var aq, ar, dJ, dK, as, at, dL, dM, au, av, dN, dO, aw, ax, dP, dQ int32
	var ay, az, dR, dS, aA, aB, dT, dU, aC, aD, dV, dW, aE, aF, dX, dY int32
	var aG, aH, dZ, d0, aI, aJ, d1, d2, aK, aL, d3, d4, aM, aN, d5, d6 int32
	var aO, aP, d7, d8, aQ, aR, d9, ea, aS, aT, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var eo, ep, eq, er, es, et, eu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bf, by, bE, bK, bQ, bW, b2, b8, ce, ck, cq, cw, cC, cI, cO
	_, _, _, _ = cU, c0, c8, dm
	ba = m.G0
	m.G0 = ba - 32
	bb = m.G0
	if bb < 0 {
		goto r
	}
	Fn11404(m, 22784240, l1, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 25637584
	be = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[35])) = be
	*(*int32)(unsafe.Add(a, _consts[34])) = 3685
	bf = 25646876
	bg = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = 3686
	*(*int32)(unsafe.Add(a, _consts[37])) = bg
	bh = m.G0
	b = bh - 880
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, 8647215, 13, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bk
	bm = Fn9617(m, b+548, bi, v)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = bm
	bo = *(*int32)(unsafe.Add(a, _consts[41]))
	bp = *(*int32)(unsafe.Add(a, _consts[42]))
	bq = *(*int32)(unsafe.Add(a, _consts[43]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, 8621014, 4, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 22771168
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bs
	c = Fn9617(m, b+548, bq, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn9618(m, c, 2, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8192
	bw = *(*int32)(unsafe.Add(a, _consts[39]))
	d = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, 9189907, 3, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	by = Fn9642(m, c, d, b+528, 1, 0, b+136)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	Fn27978(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 4096
	bC = *(*int32)(unsafe.Add(a, _consts[39]))
	e = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, 9006627, 2, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	bE = Fn9642(m, c, e, b+504, 1, 0, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bG&64 != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	x = bH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto c
	}
	Fn27978(m, e)
	a = m.M
c:
	y = 4
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[39]))
	f = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, 9108751, y, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	bK = Fn9642(m, c, f, b+480, 1, 0, b+120)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bM&64 != 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bN - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto d
	}
	Fn27978(m, f)
	a = m.M
d:
	A = 4
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = A
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = B
	bO = *(*int32)(unsafe.Add(a, _consts[39]))
	g = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, 9062004, A, B)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	bQ = Fn9642(m, c, g, b+456, 1, 0, b+112)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bS&64 != 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	C = bT - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto e
	}
	Fn27978(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 2
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	h = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, 9061893, 3, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	bW = Fn9642(m, c, h, b+432, 1, 0, b+104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bY&64 != 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	D = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto f
	}
	Fn27978(m, h)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 4
	E = 3
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = E
	b0 = *(*int32)(unsafe.Add(a, _consts[39]))
	i = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, 9064927, E, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	b2 = Fn9642(m, c, i, b+408, 1, 0, b+96)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b4&64 != 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	F = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto g
	}
	Fn27978(m, i)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 61440
	b6 = *(*int32)(unsafe.Add(a, _consts[39]))
	j = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, 9122689, 10, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	b8 = Fn9642(m, c, j, b+384, 1, 0, b+88)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ca&64 != 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	G = cb - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto h
	}
	Fn27978(m, j)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	cc = *(*int32)(unsafe.Add(a, _consts[39]))
	k = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, 9065659, 3, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	ce = Fn9642(m, c, k, b+360, 1, 0, b+80)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cg&64 != 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	H = ch - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto i
	}
	Fn27978(m, k)
	a = m.M
i:
	I = 4
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = I
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = J
	ci = *(*int32)(unsafe.Add(a, _consts[39]))
	l = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, 9041044, I, J)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	ck = Fn9642(m, c, l, b+336, 1, 0, b+72)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cm&64 != 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	K = cn - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto j
	}
	Fn27978(m, l)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 4
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
	co = *(*int32)(unsafe.Add(a, _consts[39]))
	n = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, 9175069, 3, L)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	cq = Fn9642(m, c, n, b+312, 1, 0, b - -64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cs&64 != 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	N = ct - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto k
	}
	Fn27978(m, n)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 16
	cu = *(*int32)(unsafe.Add(a, _consts[39]))
	o = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, 9078419, 7, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	cw = Fn9642(m, c, o, b+288, 1, 0, b+56)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if cy&64 != 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	O = cz - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto l
	}
	Fn27978(m, o)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 17
	cA = *(*int32)(unsafe.Add(a, _consts[39]))
	p = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, 9168706, 14, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	cC = Fn9642(m, c, p, b+264, 1, 0, b+48)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cE&64 != 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	P = cF - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto m
	}
	Fn27978(m, p)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 18
	cG = *(*int32)(unsafe.Add(a, _consts[39]))
	q = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, 9192884, 14, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	cI = Fn9642(m, c, q, b+240, 1, 0, b+40)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cK&64 != 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = cL - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto n
	}
	Fn27978(m, q)
	a = m.M
n:
	R = 4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 2
	cM = *(*int32)(unsafe.Add(a, _consts[39]))
	r = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, 9201853, R, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	cO = Fn9642(m, c, r, b+216, 1, 0, b+32)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cQ&64 != 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	S = cR - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		goto o
	}
	Fn27978(m, r)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	cS = *(*int32)(unsafe.Add(a, _consts[39]))
	s = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, 9171314, 6, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	cU = Fn9642(m, c, s, b+192, 1, 0, b+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cW&64 != 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	T = cX - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		goto p
	}
	Fn27978(m, s)
	a = m.M
p:
	U = 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	cY = *(*int32)(unsafe.Add(a, _consts[39]))
	t = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, 9193169, 6, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	c0 = Fn9642(m, c, t, b+168, 1, 0, b+16)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if c2&64 != 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	V = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto q
	}
	Fn27978(m, t)
	a = m.M
q:
	c4 = Fn11250(m, c+44, 8695412, 21)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, _consts[44]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+328))
	X = 0
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = 2
	c8 = Fn9722(m, W+32, c6, X, base.B2i32(c7 != Y), Y, X)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = c
	da = *(*int32)(unsafe.Add(a, _consts[41]))
	db = *(*int32)(unsafe.Add(a, _consts[42]))
	dc = *(*int32)(unsafe.Add(a, _consts[43]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	dd = *(*int32)(unsafe.Add(a, _consts[39]))
	de = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, 8998518, 8, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 22774768
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = de
	u = Fn9617(m, b+548, dc, 0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	Fn9618(m, u, 2, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn11250(m, u+44, 8695412, 21)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, _consts[44]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+328))
	aa = 0
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = 2
	dm = Fn9722(m, Z+32, dk, aa, base.B2i32(dl != ab), ab, aa)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = u
	do = *(*int32)(unsafe.Add(a, _consts[47]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	dp = *(*int32)(unsafe.Add(a, _consts[39]))
	dq = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, 8639331, 12, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 22776880
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dq
	ds = Fn9617(m, b+548, do, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = ds
	m.G0 = b + 880
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	du = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = Fn11250(m, du, 8684660, 5)
	a = m.M
	if ac != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	dw = *(*int32)(unsafe.Add(a, _consts[50]))
	ae = Fn11250(m, dw, 8502737, 17)
	a = m.M
	if ae != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	dy = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = Fn11250(m, dy, 8830176, 7)
	a = m.M
	if ag != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	dA = *(*int32)(unsafe.Add(a, _consts[50]))
	ai = Fn11250(m, dA, 8721372, 7)
	a = m.M
	if ai != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	dC = *(*int32)(unsafe.Add(a, _consts[50]))
	ak = Fn11250(m, dC, 8594091, 6)
	a = m.M
	if ak != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	dE = *(*int32)(unsafe.Add(a, _consts[50]))
	am = Fn11250(m, dE, 8593936, 7)
	a = m.M
	if am != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	dG = *(*int32)(unsafe.Add(a, _consts[50]))
	ao = Fn11250(m, dG, 8499723, 11)
	a = m.M
	if ao != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	dI = *(*int32)(unsafe.Add(a, _consts[50]))
	aq = Fn11250(m, dI, 8528225, 9)
	a = m.M
	if aq != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	dK = *(*int32)(unsafe.Add(a, _consts[50]))
	as = Fn11250(m, dK, 8850659, 9)
	a = m.M
	if as != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	dM = *(*int32)(unsafe.Add(a, _consts[50]))
	au = Fn11250(m, dM, 8772213, 8)
	a = m.M
	if au != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	dO = *(*int32)(unsafe.Add(a, _consts[50]))
	aw = Fn11250(m, dO, 8602687, 9)
	a = m.M
	if aw != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[50]))
	ay = Fn11250(m, dQ, 8624039, 9)
	a = m.M
	if ay != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	dS = *(*int32)(unsafe.Add(a, _consts[50]))
	aA = Fn11250(m, dS, 8819545, 9)
	a = m.M
	if aA != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	dU = *(*int32)(unsafe.Add(a, _consts[50]))
	aC = Fn11250(m, dU, 8819282, 9)
	a = m.M
	if aC != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	dW = *(*int32)(unsafe.Add(a, _consts[50]))
	aE = Fn11250(m, dW, 8819535, 9)
	a = m.M
	if aE != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[50]))
	aG = Fn11250(m, dY, 8807479, 8)
	a = m.M
	if aG != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[50]))
	aI = Fn11250(m, d0, 8836268, 11)
	a = m.M
	if aI != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[50]))
	aK = Fn11250(m, d2, 8840634, 11)
	a = m.M
	if aK != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[50]))
	aM = Fn11250(m, d4, 8836126, 13)
	a = m.M
	if aM != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[50]))
	aO = Fn11250(m, d6, 8493640, 5)
	a = m.M
	if aO != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[50]))
	aQ = Fn11250(m, d8, 8493691, 4)
	a = m.M
	if aQ != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	ea = *(*int32)(unsafe.Add(a, _consts[50]))
	aS = Fn11250(m, ea, 8829951, 8)
	a = m.M
	if aS != 0 {
		goto ai
	}
aj:
	ec = 0
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(ec)
	ed = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ed
	eo = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[74])) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, _consts[75])) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[76])) = eq
	er = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[77])) = er
	es = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[78])) = es
	et = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[79])) = et
	eu = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, _consts[80])) = eu
	ee = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ee
	ef = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ef
	eg = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[83])) = eg
	eh = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[84])) = eh
	ei = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ei
	ej = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[86])) = ej
	ek = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ek
	el = Fn9255(m, 8620901, 22784556)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = m.G0
	m.G0 = en + 32
	return el
r:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
s:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, _consts[49])) = dv
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = 3579
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	dx = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, _consts[51])) = dx
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = 3580
	goto v
w:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	dz = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	*(*int32)(unsafe.Add(a, _consts[52])) = dz
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = 3581
	goto x
y:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	dB = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, _consts[53])) = dB
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = 3582
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, _consts[54])) = dD
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = 3583
	goto B
C:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	dF = *(*int32)(unsafe.Add(a, uint32(an)+56))
	*(*int32)(unsafe.Add(a, _consts[55])) = dF
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = 3584
	goto D
E:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	*(*int32)(unsafe.Add(a, _consts[56])) = dH
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = 3585
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	*(*int32)(unsafe.Add(a, _consts[57])) = dJ
	*(*int32)(unsafe.Add(a, uint32(ar)+56)) = 3586
	goto H
I:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	dL = *(*int32)(unsafe.Add(a, uint32(at)+56))
	*(*int32)(unsafe.Add(a, _consts[58])) = dL
	*(*int32)(unsafe.Add(a, uint32(at)+56)) = 3587
	goto J
K:
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	dN = *(*int32)(unsafe.Add(a, uint32(av)+56))
	*(*int32)(unsafe.Add(a, _consts[59])) = dN
	*(*int32)(unsafe.Add(a, uint32(av)+56)) = 3588
	goto L
M:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	dP = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	*(*int32)(unsafe.Add(a, _consts[60])) = dP
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = 3589
	goto N
O:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+56))
	*(*int32)(unsafe.Add(a, _consts[61])) = dR
	*(*int32)(unsafe.Add(a, uint32(az)+56)) = 3590
	goto P
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	dT = *(*int32)(unsafe.Add(a, uint32(aB)+56))
	*(*int32)(unsafe.Add(a, _consts[62])) = dT
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = 3591
	goto R
S:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	*(*int32)(unsafe.Add(a, _consts[63])) = dV
	*(*int32)(unsafe.Add(a, uint32(aD)+56)) = 3592
	goto T
U:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	dX = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	*(*int32)(unsafe.Add(a, _consts[64])) = dX
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = 3593
	goto V
W:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	*(*int32)(unsafe.Add(a, _consts[65])) = dZ
	*(*int32)(unsafe.Add(a, uint32(aH)+56)) = 3594
	goto X
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	*(*int32)(unsafe.Add(a, _consts[66])) = d1
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = 3595
	goto Z
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	*(*int32)(unsafe.Add(a, _consts[67])) = d3
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = 3596
	goto ab
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	*(*int32)(unsafe.Add(a, _consts[68])) = d5
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = 3597
	goto ad
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	*(*int32)(unsafe.Add(a, _consts[69])) = d7
	*(*int32)(unsafe.Add(a, uint32(aP)+56)) = 3598
	goto af
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	*(*int32)(unsafe.Add(a, _consts[70])) = d9
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = 3599
	goto ah
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	eb = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	*(*int32)(unsafe.Add(a, _consts[71])) = eb
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = 3600
	goto aj
}
func Fn10030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cO, b, cP, aF, cQ, cR, cS, cT, ad, cU, aG, R, ae, aH, aI, cV int32
	var cW, cX, cY, aJ, cZ, B, c0, c1, c2, c3, c4, c5, c6, aK, aL, c7 int32
	var c8, o, c, aM, C, c9, da, db, aN, af, d, aO, dc, dd, de, D int32
	var df, aP, dg, dh, di, dj, dk, dl, E, dm, aQ, dn, do, dp, S, dq int32
	var aR, dr, ds, aS, aT, aU, ag, dt, ah, du, dv, s, aV, dw, aW, aX int32
	var F, p, dx, q, ai, aY, j, aZ, aj, a0, dy, ak, a1, dz, a2, a3 int32
	var dA, dB, a4, dC, dD, dE, dF, dG, dH, h, dI, dJ, a5, al, dK, dL int32
	var a6, dM, a7, dN, x, dO, dP, dQ, dR, dS, dT, T, U, dU, a8, dV int32
	var a9, am, g, ba, bb, dW, dX, G, bc, dY, bd, dZ, d0, be, d1, d2 int32
	var bf, d3, d4, d5, bg, bh, d6, bi, bj, y, an, ao, ap, bk, d7, bl int32
	var bm, d8, d9, ea, bn, eb, ec, ed, ee, bo, ef, H, eg, eh, ei, ej int32
	var ek, t, aq, el, bp, em, bq, en, br, eo, ar, bs, ep, I, eq, er int32
	var es, as, bt, J, bu, et, bv, eu, bw, ev, ew, bx, ex, at, ey, ez int32
	var k, by, eA, bz, bA, eB, eC, eD, bB, eE, eF, eG, eH, eI, K, eJ int32
	var bC, eK, eL, eM, au, bD, eN, bE, eO, eP, bF, eQ, eR, eS, eT, eU int32
	var f, eV, av, eW, eX, eY, bG, bH, u, eZ, V, W, z, e0, e1, bI int32
	var e2, e3, bJ, aw, bK, e4, bL, bM, bN, bO, v, bP, bQ, X, bR, bS int32
	var bT, bU, ax, bV, bW, bX, bY, ay, bZ, b0, b1, L, b2, b3, b4, e5 int32
	var Y, b5, b6, az, aA, b7, b8, b9, ca, cb, i, cc, r, cd, ce, aB int32
	var e6, e7, cf, e8, e9, fa, fb, fc, fd, fe, aC, ff, fg, fh, fi, fj int32
	var fk, cg, fl, ch, fm, Z, fn, fo, fp, fq, fr, A, fs, ci, N, cj int32
	var ft, ck, fu, cl, fv, fw, cm, fx, aD, fy, aa, fz, fA, cn, fB, fC int32
	var fD, fE, fF, fG, fH, co, fI, fJ, fK, fL, fM, fN, cp, fO, fP, cq int32
	var fQ, O, fR, cr, fS, fT, fU, fV, cs, fW, fX, fY, ct, fZ, f0, l int32
	var cu, f1, cv, cw, f2, f3, f4, cx, f5, f6, f7, f8, w, f9, ab, ga int32
	var cy, gb, cz, gc, gd, aE, cA, P, cB, ge, cC, gf, cD, gg, gh, cE int32
	var gi, ac, cF, gj, gk, cG, gl, cH, cI, gm, n, cJ, gn, cK, cL, gp int32
	var gq, gr, cM, gs, gt, gu, gv, gw, Q, gx, cN, gy, gz, gA, e int32
	var gB, gC, gD, gE, gF, gG, gH, gI int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ez, eB, eF, eQ, ff, fG, f0, f2, f6, gm, gp, gt
	cO = m.G0
	b = cO - 48
	m.G0 = b
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = 0
	aF = -1
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cQ != 1 {
		e = aF
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	if cR != 0 {
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, _consts[89]))
	if cT != 0 {
		goto J
	}
	if l1 == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != 0 {
		o = l1
		c = aG
		goto L
	}
	R = l1
M:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aH = 8
	aI = l0 + aH
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cW = Fn9626(m, aI, cV, ae, ae, R, b+aH)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto N
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	o = R
	c = c8
L:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM&16 == 0 {
		goto O
	}
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = aM
	af = 33685504
	d = 0
	aO = c9
Q:
	if aN&2048 == 0 {
		goto q
	}
	Fn10074(m, c)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, _consts[89]))
	if dd == 0 {
		goto q
	}
	Fn9622(m, o)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	D = 0
	if d == D {
		e = D
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = df - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dh&-1008 != 0 {
		e = D
		goto b
	}
	Fn11207(m, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	e = D
b:
	m.G0 = b + 48
	return e
I:
	Fn9513(m)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		e = aF
		goto b
	}
a:
	return 0
J:
	ad = 0
	if l1 == ad {
		e = ad
		goto b
	}
	Fn9622(m, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = ad
	goto b
K:
	R = b + 24
	goto M
N:
	cY = *(*int32)(unsafe.Add(a, _consts[89]))
	if cY != 0 {
		goto S
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = Fn9623(m, aI, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	Fn11869(m, 0, 8579372, b)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if c5&64 != 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto k
	}
	aL = B
T:
	Fn9438(m, aL)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
k:
	e = 0
	goto b
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ != 0 {
		aL = aJ
		goto T
	}
	goto k
U:
	da = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = da + 1
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = db
	af = 33686280
	d = C
	aO = C
	goto Q
O:
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C != 0 {
		goto U
	}
	goto P
q:
	dj = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(b) <= uint32(dj) {
		goto V
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = S + dq + 3
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dr != 1 {
		goto W
	}
	aU = aR
X:
	ag = aU << 4
	dt = *(*int32)(unsafe.Add(a, _consts[91]))
	ah = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(dt-ah) < uint32(ag) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = ah + ag
	s = ah
	aV = af
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dw != 0 {
		goto aa
	}
	T = s
ab:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if U == 0 {
		I = T
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dU + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a8 == 0 {
		I = T
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(U)+16))
	a9 = 0
	am = a9
	g = dV
	ba = a8
	bb = a9
ac:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if dW&4 != 0 {
		goto ad
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = dX
	bc = g + 24
ae:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dY == 0 {
		ar = am
		goto s
	}
	if G != 0 {
		goto af
	}
	if am&1 != 0 {
		goto ag
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[91]))
	bf = *(*int32)(unsafe.Add(a, _consts[92]))
	if 17 <= uint32(d2-bf) {
		goto ah
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = 1
	bh = Fn10111(m, d4, d5-bg, bg)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	bi = bh
ai:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = bi + bj<<4 + 32
	an = bj
aj:
	ao = an - 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = base.B2i32(uint32(ao) < uint32(ap))
	if bk == 0 {
		goto ak
	}
	bl = ao
al:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+bl*20)+11)))
	if d8&6 == 0 {
		goto t
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if d9 == 10 {
		t = g
		goto c
	}
	if bk == 0 {
		goto am
	}
	bn = ao
an:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bm+bn*20)+11)))
	if eb&4 != 0 {
		t = g
		goto c
	}
ao:
	Fn10085(m, c, an)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[89]))
	if ed != 0 {
		goto f
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ee != 0 {
		goto ap
	}
aq:
	H = Fn9460(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = 111669149697
	gC = *(*int64)(unsafe.Add(a, uint32(g)))
	eh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = eh
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(y))) = H
u:
	if G != 0 {
		ar = 1
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	en = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(bq)+28)) = en + br
	eo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eo + br
	ar = 0
s:
	bs = ba - 1
	if bs != 0 {
		am = ar
		g = bc
		ba = bs
		bb = G
		goto ac
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = ep
r:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+27)))
	if eq&4 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = 0
	er = Fn10117(m, I)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != -1 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(as)+28))
	if bt != 0 {
		goto ar
	}
	at = as
as:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(at)+26)))
	if ey&4 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = at
g:
	Fn9622(m, o)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	K = 0
	if d == K {
		e = K
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC == 0 {
		goto au
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if eL&-1008 != 0 {
		e = K
		goto b
	}
	Fn11207(m, d)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	e = K
	goto b
R:
	Fn11591(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e = D
	goto b
V:
	Fn10088(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn9622(m, o)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	E = 0
	if d == E {
		e = E
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = dm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ == 0 {
		goto av
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if do&-1008 != 0 {
		e = E
		goto b
	}
	Fn11207(m, d)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	e = E
	goto b
av:
	Fn11591(m, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e = E
	goto b
W:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aS) < uint32(S) {
		goto aw
	}
	aT = S
ax:
	aU = ds + aR - aT
	goto X
aw:
	aT = aS
	goto ax
Y:
	du = Fn10053(m, ag)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	s = du
	aV = af | 262144
	goto Z
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if cA != 0 {
		goto ay
	}
	ac = aE
az:
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if cF&134217728 != 0 {
		goto aA
	}
	cH = ac
	cI = cF
aB:
	if cI&262144 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = cH
h:
	Fn9622(m, o)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Q = 0
	if d == Q {
		e = Q
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = gx - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN == 0 {
		goto aD
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gz&-1008 != 0 {
		e = Q
		goto b
	}
	Fn11207(m, d)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	e = Q
	goto b
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = 0
	F = aX
	p = aX
aE:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = dx + F
	ai = p + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = aY + F
	aZ = j + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if aj == 0 {
		goto aF
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = base.B2i32(uint32(p) < uint32(ak))
	if a1 == 0 {
		goto aG
	}
	a2 = p
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a2*20)+11)))
	if dA&6 == 0 {
		goto w
	}
	if aj == 10 {
		h = j
		goto d
	}
	if a1 == 0 {
		goto aI
	}
	a4 = p
aJ:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a4*20)+11)))
	if dC&4 != 0 {
		h = j
		goto d
	}
aK:
	Fn10085(m, c, ai)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[89]))
	if dE == 0 {
		goto aL
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dF)+28)) = p
	goto f
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = dT
	goto ab
e:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(ai) < uint32(dS) {
		F = F + 16
		p = ai
		goto aE
	}
	goto aM
aF:
	*(*int32)(unsafe.Add(a, uint32(q+56))) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dy = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = dy | 67108864
	goto e
aL:
	a6 = F + aY
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(a6+9))))
	if dM != 0 {
		goto aN
	}
aO:
	x = Fn9460(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 111669149697
	dP = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(q+56))) = 778
	*(*int32)(unsafe.Add(a, uint32(q+48))) = x
	goto e
d:
	if aW == 0 {
		goto i
	}
	if 31 < uint32(p) {
		goto i
	}
	if int32(1)<<(uint(p)%32)&aW == 0 {
		goto i
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dI == 10 {
		goto i
	}
	if h == j {
		goto aP
	}
i:
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(q+48))) = al
	*(*int32)(unsafe.Add(a, uint32(q+56))) = a5
	*(*int32)(unsafe.Add(a, uint32(q+52))) = dJ
	if a5&65280 == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dK + 1
	goto e
w:
	if aj != 10 {
		h = j
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if dG&4 != 0 {
		h = j
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	h = dH + 8
	goto d
aG:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dz&64 == 0 {
		goto w
	}
	a2 = ak
	goto aH
aI:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dB&64 == 0 {
		goto aK
	}
	a4 = ak
	goto aJ
aP:
	gB = *(*int64)(unsafe.Add(a, uint32(h)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(q+48))) = dL
	*(*int64)(unsafe.Add(a, uint32(q+52))) = gB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto e
aN:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	dN = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dN + 1
	goto aO
ad:
	G = bb
	bc = g + 16
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bd = Fn10116(m, b+44, G, b+20, b+8)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bd == 0 {
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = bd
	an = d0
	goto aj
ag:
	be = 0
	Fn11869(m, be, 8464208, be)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto f
ah:
	*(*int32)(unsafe.Add(a, _consts[92])) = bf + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bi = d3
	goto ai
c:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	el = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	if bp&65280 == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = em + 1
	goto u
t:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ei != 10 {
		t = g
		goto c
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ej&4 != 0 {
		t = g
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	t = ek + 8
	goto c
ak:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if d7&64 == 0 {
		goto t
	}
	bl = ap
	goto al
am:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ea&64 == 0 {
		goto ao
	}
	bn = ap
	goto an
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	ef = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef + 1
	goto aq
v:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au&4194304 != 0 {
		goto aQ
	}
	bF = au
aR:
	if bF&262144 != 0 {
		goto aS
	}
aT:
	eQ = 25636348
	eR = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eS == 2 {
		goto aU
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ff = 25636344
	fg = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = fg
	*(*int32)(unsafe.Add(a, _consts[94])) = aC
	fh = *(*int32)(unsafe.Add(a, _consts[95]))
	if fh != -1 {
		goto aV
	}
aW:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cg = *(*int32)(unsafe.Add(a, _consts[96]))
	if cg != 0 {
		goto aX
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ch = fl
aY:
	m.T0[ch].(func(*base.Module, int32, int32))(m, fj, fk)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fn = *(*int32)(unsafe.Add(a, _consts[95]))
	if fn == -1 {
		A = Z
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, _consts[97]))
	if Z != fo {
		A = Z
		goto x
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11604(m, Z, fp)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = fr
x:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = fs
	ci = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if ci != 0 {
		goto aZ
	}
	aD = A
a0:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+27)))
	if fy&8 == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if fz&64 != 0 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aa)))
	cn = fA - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto l
	}
	Fn11314(m, aa)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
l:
	fC = *(*int32)(unsafe.Add(a, _consts[89]))
	if fC == 0 {
		goto y
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11796(m, fD)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fF)+8)) = 0
y:
	fG = 25636382
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	co = 0
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(co)
	if fH&1 == co {
		goto m
	}
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fI == 1 {
		goto a1
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if fJ != 0 {
		goto a2
	}
	cp = *(*int32)(unsafe.Add(a, _consts[100]))
	if cp == 0 {
		goto m
	}
	fO = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[cp].(func(*base.Module, int32))(m, fO)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+26)))
	if fQ&32 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	cr = fR - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr == 0 {
		goto a3
	}
	fT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fT&-1008 != 0 {
		goto n
	}
	Fn11207(m, O)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, _consts[93])) = eR
	if d == 0 {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = fV - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs == 0 {
		goto a4
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fX&-1008 != 0 {
		goto o
	}
	Fn11207(m, d)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
o:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+26)))
	if fZ&4 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = ct
j:
	w = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[89]))
	if f9 == w {
		e = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[94]))
	if ab == 0 {
		goto a6
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if cy == 0 {
		e = w
		goto b
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if gb == 1 {
		e = w
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+24)))
	if gc == 149 {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = cz
	*(*int32)(unsafe.Add(a, uint32(ab))) = 25636712
	e = w
	goto b
ar:
	J = as + 48
	bu = bt
a7:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(J+9))))
	if et == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	eu = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = eu - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11795(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
z:
	bx = bu - 1
	if bx != 0 {
		J = J + 16
		bu = bx
		goto a7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at = ex
	goto as
at:
	ez = 25636336
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, _consts[102])) = by
	gD = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, _consts[92])) = gD
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bz = eA - k
	if bz == 16384 {
		goto a8
	}
	bB = *(*int32)(unsafe.Add(a, _consts[103]))
	if 31 < uint32(bB) {
		goto A
	}
	eE = *(*int32)(unsafe.Add(a, _consts[104]))
	if bz != eE {
		goto A
	}
	eF = 25637460
	eG = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eG
	*(*int32)(unsafe.Add(a, _consts[103])) = bB + 1
	*(*int32)(unsafe.Add(a, _consts[105])) = k
	goto g
a8:
	bA = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(bA) <= 31 {
		goto a9
	}
	Fn9438(m, k)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto g
a9:
	eB = 25637468
	eC = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eC
	*(*int32)(unsafe.Add(a, _consts[106])) = bA + 1
	*(*int32)(unsafe.Add(a, _consts[107])) = k
	goto g
A:
	Fn9438(m, k)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto g
au:
	Fn11591(m, d)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	e = K
	goto b
aQ:
	bD = c - 48
	eN = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = eN + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eO = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	*(*int32)(unsafe.Add(a, uint32(bE)+24)) = eO | au&12582912
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = eP
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto aT
aU:
	eT = *(*int32)(unsafe.Add(a, _consts[108]))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eV = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = eV
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av&1 != 0 {
		goto ba
	}
	if av != 0 {
		goto B
	}
bb:
	Fn10109(m, c)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eZ) < uint32(u) {
		goto bc
	}
	if bH&256 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + u*28
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(Y) <= uint32(u) {
		goto C
	}
	b5 = f + u<<4 + 48
	b6 = Y - u
	az = b6 & 7
	if az != 0 {
		goto bd
	}
	ca = b5
	cb = b6
be:
	if 4294967288 < uint32(u-Y) {
		goto C
	}
	i = ca
	cc = cb
bf:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(i+120))) = r
	*(*int32)(unsafe.Add(a, uint32(i+104))) = r
	*(*int32)(unsafe.Add(a, uint32(i+88))) = r
	*(*int32)(unsafe.Add(a, uint32(i+72))) = r
	*(*int32)(unsafe.Add(a, uint32(i+56))) = r
	*(*int32)(unsafe.Add(a, uint32(i+40))) = r
	*(*int32)(unsafe.Add(a, uint32(i+24))) = r
	cd = 8
	*(*int32)(unsafe.Add(a, uint32(i+cd))) = r
	ce = cc - cd
	if ce != 0 {
		i = i + 128
		cc = ce
		goto bf
	}
C:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aB&1 != 0 {
		goto bg
	}
	cf = aB
bh:
	*(*int32)(unsafe.Add(a, _consts[94])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = cf
	e8 = *(*int32)(unsafe.Add(a, _consts[95]))
	if e8 != -1 {
		goto bi
	}
bj:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fc = *(*int32)(unsafe.Add(a, _consts[109]))
	m.T0[fc].(func(*base.Module, int32))(m, fb)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = eT
	goto y
ba:
	eW = *(*int32)(unsafe.Add(a, _consts[110]))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+av)))
	if eX == 0 {
		goto bb
	}
	goto B
bc:
	if bH&262144 != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+28))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if e0&1 == 0 {
		goto bk
	}
bl:
	bI = V << 4
	e2 = *(*int32)(unsafe.Add(a, uint32(W)+44))
	e3 = *(*int32)(unsafe.Add(a, uint32(W)+60))
	bJ = e2 + e3
	if z == bJ {
		goto bm
	}
	bM = f + bI
	bN = (bJ - z) << 4
	if z+1 == V {
		goto bn
	}
	bO = V - z
	v = bM
	bP = 0
	bQ = bO & -2
bo:
	X = v + bN
	bR = 40
	bS = v + bR
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(X+bR))) = bT
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU
	ax = 32
	gE = *(*int64)(unsafe.Add(a, uint32(v+ax)))
	*(*int64)(unsafe.Add(a, uint32(X+ax))) = gE
	bV = 24
	bW = v + bV
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(X+bV))) = bX
	bY = 16
	gF = *(*int64)(unsafe.Add(a, uint32(v+bY)))
	*(*int64)(unsafe.Add(a, uint32(X+bY))) = gF
	*(*int32)(unsafe.Add(a, uint32(bW))) = bU
	ay = bX | (bP | bT)
	bZ = v - ax
	b0 = bQ - 2
	if b0 != 0 {
		v = bZ
		bP = ay
		bQ = b0
		goto bo
	}
	if bO&1 == 0 {
		b4 = ay
		goto bp
	}
	b1 = ay
	L = bZ + 32
bq:
	b2 = bN + L
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b3
	gG = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b2))) = gG
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	b4 = b1 | b3
bp:
	if b4&65280 == 0 {
		goto D
	}
br:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e5 | 524288
D:
	goto p
bk:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e1 + z*28
	goto bl
bm:
	aw = f + bI + 41
	bK = z - V
bs:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if e4 != 0 {
		goto br
	}
	bL = bK + 1
	if bL != 0 {
		aw = aw - 16
		bK = bL
		goto bs
	}
	goto D
bn:
	b1 = 0
	L = bM + 32
	goto bq
bd:
	aA = b5
	b7 = az
bt:
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = 0
	b8 = aA + 16
	b9 = b7 - 1
	if b9 != 0 {
		aA = b8
		b7 = b9
		goto bt
	}
	ca = b8
	cb = Y - u - az
	goto be
bg:
	e6 = *(*int32)(unsafe.Add(a, _consts[110]))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+aB)))
	cf = e7
	goto bh
bi:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11603(m, e9)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto bj
aV:
	Fn11603(m, aC)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto aW
aX:
	ch = cg
	goto aY
aZ:
	N = A + 48
	cj = ci
bu:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(N+9))))
	if ft == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	fu = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fu - 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	if cl != 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11795(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
E:
	cm = cj - 1
	if cm != 0 {
		N = N + 16
		cj = cm
		goto bu
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = fx
	goto a0
a1:
	Fn10031(m)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn9513(m)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11796(m, fL)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fN)+8)) = 0
	goto m
a3:
	Fn11591(m, O)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto n
a4:
	Fn11591(m, d)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto o
a5:
	f0 = 25636336
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, _consts[102])) = cu
	gH = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, _consts[92])) = gH
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = f1 - l
	if cv == 16384 {
		goto bv
	}
	cx = *(*int32)(unsafe.Add(a, _consts[103]))
	if 31 < uint32(cx) {
		goto F
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[104]))
	if cv != f5 {
		goto F
	}
	f6 = 25637460
	f7 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f7
	*(*int32)(unsafe.Add(a, _consts[103])) = cx + 1
	*(*int32)(unsafe.Add(a, _consts[105])) = l
	goto j
bv:
	cw = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(cw) <= 31 {
		goto bw
	}
	Fn9438(m, l)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto j
bw:
	f2 = 25637468
	f3 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[106])) = cw + 1
	*(*int32)(unsafe.Add(a, _consts[107])) = l
	goto j
F:
	Fn9438(m, l)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto j
a6:
	Fn9975(m, 0)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	e = w
	goto b
ay:
	P = aE + 48
	cB = cA
bx:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	if ge == 0 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	gf = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = gf - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto G
	}
	gg = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11795(m, gg)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
G:
	cE = cB - 1
	if cE != 0 {
		P = P + 16
		cB = cE
		goto bx
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = gi
	goto az
aA:
	gj = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	Fn10114(m, gj)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gl = *(*int32)(unsafe.Add(a, uint32(cG)+24))
	cH = cG
	cI = gl
	goto aB
aC:
	gm = 25636336
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, _consts[102])) = cJ
	gI = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, _consts[92])) = gI
	gn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = gn - n
	if cK == 16384 {
		goto by
	}
	cM = *(*int32)(unsafe.Add(a, _consts[103]))
	if 31 < uint32(cM) {
		goto H
	}
	gs = *(*int32)(unsafe.Add(a, _consts[104]))
	if cK != gs {
		goto H
	}
	gt = 25637460
	gu = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gu
	*(*int32)(unsafe.Add(a, _consts[103])) = cM + 1
	*(*int32)(unsafe.Add(a, _consts[105])) = n
	goto h
by:
	cL = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(cL) <= 31 {
		goto bz
	}
	Fn9438(m, n)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto h
bz:
	gp = 25637468
	gq = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gq
	*(*int32)(unsafe.Add(a, _consts[106])) = cL + 1
	*(*int32)(unsafe.Add(a, _consts[107])) = n
	goto h
H:
	Fn9438(m, n)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto h
aD:
	Fn11591(m, d)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	e = Q
	goto b
}
func Fn14612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f1, b, h, f, f2, f3, f4, cU, f5, bv, f6, f7, L, f8, bw int32
	var f9, ga, cV, gb, cW, gc, gd, ge, cX, cY, bx, by, d, cZ, bz, c0 int32
	var N, c1, aL, c2, V, gf, s, c3, gg, gh, gi, aM, gj, gk, aN, gl int32
	var bA, c4, gm, c5, c6, gn, gp, bB, bC, c7, gq, gr, gs, aO, aP, gt int32
	var gu, gv, bD, gw, c8, gx, c9, da, gy, gz, bE, bF, db, gA, gB, gC int32
	var aQ, aR, gD, gE, gF, gG, gH, gI, gJ, bG, aj, bH, bI, aS, bJ, ak int32
	var gK, dc, n, al, aT, bK, dd, r, O, aU, de, df, dg, gL, dh, gM int32
	var di, aV, gN, aW, bL, dj, bM, bN, bO, bP, u, E, am, P, an, Q int32
	var dk, aX, gO, gP, dl, dm, D, bQ, ao, gQ, dn, bR, do, gR, bS, gS int32
	var dp, dq, gT, dr, gU, bT, gV, ds, gW, bU, gX, dt, gY, gZ, bV, ap int32
	var R, du, dv, dw, dx, dy, bW, bX, bY, g0, bZ, b0, aY, b1, aZ, aq int32
	var z, b2, dz, b3, dA, dB, g1, dC, g2, g3, ar, a0, dD, g4, W, b4 int32
	var as, X, Y, dE, g5, g6, dF, g7, dG, g8, g9, dH, dI, ha, dJ, hb int32
	var hc, hd, dK, he, dL, hf, hg, S, dM, dN, F, dO, dP, dQ, dR, dS int32
	var hh, dT, hi, hj, at, dU, G, dV, hk, dW, a1, dX, dY, H, dZ, d0 int32
	var d1, d2, d3, hl, d4, hm, hn, au, d5, av, ho, hp, b5, Z, a2, C int32
	var d6, hq, b6, b7, hr, b8, b9, d7, d8, t, aw, d9, ea, ca, aa, cb int32
	var ax, eb, cc, ec, ed, a3, a4, ee, ef, hs, eg, eh, ei, cd, ab, ce int32
	var ay, ej, cf, ek, el, a5, a6, em, en, ht, eo, ep, cg, ac, ch, az int32
	var eq, ci, er, es, a7, a8, et, eu, hu, ev, ew, ex, hv, ey, cj, hw int32
	var ck, ez, aA, eA, cl, eB, eC, hx, aB, eD, eE, hy, hz, A, hA, eF int32
	var hB, eG, hC, hD, hE, hF, eH, hG, eI, hH, hI, hJ, eJ, hK, a9, eK int32
	var hL, I, hM, hN, hO, aC, hP, eL, aD, hQ, aE, ba, bb, hR, eM, eN int32
	var eO, hS, eP, eQ, hT, hU, hV, hW, hX, eR, hY, hZ, eS, h0, aF, bc int32
	var eT, cm, h1, cn, eU, co, cp, h2, eV, h3, eW, aG, cq, h4, T, h5 int32
	var eX, eY, h6, eZ, cr, h7, cs, e0, ad, e1, ct, e2, e3, h8, aH, e4 int32
	var e5, h9, ia, ib, ic, B, id, ie, ig, v, w, ih, ii, bd, e6, e7 int32
	var e8, be, cu, cv, ij, e9, ik, il, im, in, bf, fa, ae, fb, io, fc int32
	var fd, af, fe, ff, cw, cx, cy, ip, cz, iq, fg, ag, fh, ir, fi, fj int32
	var bg, fk, fl, fm, bh, cA, cB, is, cC, it, iu, x, iv, iw, ix, iy int32
	var fn, iz, iA, fo, iB, J, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, fp, iN, iO, iP, K, iQ, iR, bi, iS, iT, iU, cD, iV, iW, iX int32
	var bj, iY, iZ, cE, cF, i0, i1, i2, i3, fq, i4, i5, i6, fr, i7, i8 int32
	var i9, fs, ft, ja, fu, cG, jb, cH, fv, y, fw, cI, fx, fy, jc, aI int32
	var fz, fA, jd, je, fB, fC, jf, U, jg, jh, ji, fD, jj, fE, fF, jk int32
	var fG, cJ, fH, fI, jl, aJ, fJ, fK, jm, jn, fL, jo, cK, fM, jp, cL int32
	var fN, aK, jq, jr, js, jt, ju, jv, fO, jw, jx, jy, fP, jz, ah, cM int32
	var bk, bl, jA, jB, jC, jD, fQ, jE, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, jF, jG, fR, jH, j, o, k, e, g, p, i, l, q, jI, jJ int32
	var jK, jL, fS, fT, cN, cO, fU, jM, jN, jO, cP, jP, jQ, fV, jR, jS int32
	var jT, jU, cQ, fW, jV, jW, jX, jY, jZ, j0, fX, j1, ai, fY, fZ, f0 int32
	var j2, j3, j4, j5, j6, j7, j8, cR, j9, ka, kb, kc, kd, cS, cT int32
	_, _, _, _, _, _, _, _, _ = gQ, ik, iq, it, iW, i5, jY, j3, j7
	c = 0
	f1 = m.G0
	b = f1 + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f = Fn14432(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f == 0 {
		goto as
	}
	bv = Fn15852(m, 8472682, 8983943, 237)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	if bv == 0 {
		j = l0
		o = l1
		k = l2
		e = b
		g = c
		p = f
		i = c
		l = c
		q = h
		goto b
	}
	if l0 == 0 {
		bw = c
		goto v
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f7 == 0 {
		goto at
	}
au:
	bw = 1
v:
	if bw == 0 {
		goto av
	}
	cW = Fn14607(m, l0, bv)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if cW != 0 {
		goto aw
	}
	Fn14959(m)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	Fn14960(m, 8983943, 248, 8634800)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fQ = 0
	Fn14961(m, 14, 103, fQ, fQ)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	j = l0
	o = l1
	k = l2
	e = b
	g = c
	p = f
	i = c
	l = c
	q = h
b:
	Fn14433(m, p)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn15841(m, jJ, 8983943, 571)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if g == 0 {
		goto ax
	}
	jL = *(*int32)(unsafe.Add(a, uint32(g)))
	fS = jL
ay:
	if 0 < fS {
		goto az
	}
aA:
	Fn16448(m, g)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Fn15841(m, jS, 8983943, 584)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if jU != 0 {
		goto aB
	}
aC:
	if k != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	jY = Fn14270(m, e+48, 13, 8889303, e+16)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 9292673
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 48
	Fn14957(m, 2, e)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fX != q {
		goto aF
	}
aG:
	cR = 0
	if i == cR {
		cS = cR
		cT = e
		goto w
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn15841(m, j9, 8983943, 597)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn15841(m, kb, 8983943, 598)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	Fn15841(m, i, 8983943, 599)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	cS = cR
	cT = e
w:
	m.G0 = cT - -64
	return cS
a:
	return 0
as:
	Fn14959(m)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	Fn14960(m, 8983943, 233, 8634800)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cU = 0
	Fn14961(m, 14, 524295, cU, cU)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	j = l0
	o = l1
	k = l2
	e = b
	g = c
	p = f
	i = c
	l = c
	q = h
	goto b
at:
	L = Fn15732(m, 9555, 9556)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if L != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if L == 0 {
		bw = c
		goto v
	}
	goto au
aH:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 9560
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 9559
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 9557
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 9558
	goto aI
av:
	Fn14959(m)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Fn14960(m, 8983943, 242, 8634800)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cV = 0
	Fn14961(m, 14, 524302, cV, cV)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	j = l0
	o = l1
	k = l2
	e = b
	g = c
	p = f
	i = c
	l = c
	q = h
	goto b
e:
	Fn14959(m)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	Fn14960(m, 8983943, 256, 8634800)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	fR = 0
	Fn14961(m, 14, 524295, fR, fR)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	j = bm
	o = bn
	k = bo
	e = bp
	g = bq
	p = br
	i = bs
	l = bt
	q = bu
	goto b
aw:
	gd = Fn14434(m, f, 512)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd == 0 {
		bm = l0
		bn = l1
		bo = l2
		bp = b
		bq = c
		br = f
		bs = c
		bt = c
		bu = h
		goto e
	}
	cX = l0 + 12
	cY = l0 + 16
	bx = l1
	by = 1
	d = c
	cZ = cW
	bz = c
x:
	c0 = 0
	N = bx
	c1 = by
	aL = c0
	c2 = c0
	V = bz
aJ:
	gf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = gf + aL
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(c3)
	if N == c3 {
		goto y
	}
	gg = Fn14246(m, N, s, 511)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if 0 <= gg {
		goto y
	}
	j = l0
	o = N
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = V
	q = h
	goto b
aK:
	bm = l0
	bn = n
	bo = l2
	bp = b
	bq = d
	br = f
	bs = c
	bt = bk
	bu = h
	goto e
y:
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+511)) = uint8(gi)
	aM = Fn27955(m, s)
	a = m.M
	if base.B2i32(2 < aM)&c1 != 0 {
		goto aL
	}
	bA = aM
aM:
	c4 = base.B2i32(bA != 0)
	if (c2|c4)&1 != 0 {
		bG = N
		aj = bA
		bH = c4
		goto z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gm != 0 {
		goto aN
	}
aO:
	bB = 0
	if d == bB {
		aO = bB
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC == 0 {
		aO = bB
		goto A
	}
	c7 = bC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	gq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(gq != 0) | base.B2i32(bC < 3)
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+c7<<2)))
	aO = gs
A:
	if aO == 0 {
		goto B
	}
	aP = aO
aP:
	Fn14232(m, N)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = Fn14246(m, aP, s, 511)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu < 0 {
		goto aQ
	}
	bD = aP
aR:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+511)) = uint8(gw)
	c8 = Fn27955(m, s)
	a = m.M
	if c8 != 0 {
		goto aS
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gx != 0 {
		goto aT
	}
aU:
	bE = 0
	if d == bE {
		aQ = bE
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF == 0 {
		aQ = bE
		goto C
	}
	db = bF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	gA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(gA != 0) | base.B2i32(bF < 3)
	gB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+db<<2)))
	aQ = gC
C:
	if aQ == 0 {
		goto B
	}
	aR = aQ
aV:
	Fn14232(m, bD)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = Fn14246(m, aR, s, 511)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if 0 <= gE {
		bD = aR
		goto aR
	}
	j = l0
	o = aR
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = V
	q = h
	goto b
m:
	if bK == 0 {
		goto D
	}
	if al != aT {
		goto D
	}
	cM = 1
	bk = V
	bl = aT + aL
E:
	jA = Fn14434(m, f, bl+512)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if jA != 0 {
		N = n
		c1 = 0
		aL = bl
		c2 = cM
		V = bk
		goto aJ
	}
	goto aK
F:
	ak = aS
aW:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(s-1)))))
	switch gK - 10 {
	case 0, 3:
		goto aX
	default:
		n = bI
		al = ak
		aT = aS
		bK = bJ
		goto m
	}
aL:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if gj^48111|(gk^191) != 0 {
		bI = N
		aS = aM
		bJ = 1
		goto F
	}
	aN = aM - 3
	if aN != 0 {
		goto aY
	}
aZ:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aN))) = uint8(gl)
	bA = aN
	goto aM
aY:
	base.MemoryCopy(m, s, s+3, aN)
	goto aZ
z:
	if aj <= 0 {
		n = bG
		al = aj
		aT = aj
		bK = bH
		goto m
	}
	bI = bG
	aS = aj
	bJ = bH
	goto F
B:
	Fn14433(m, f)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15841(m, gH, 8983943, 561)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	Fn16448(m, d)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cS = 1
	cT = b
	goto w
aN:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c6 = Fn14613(m, c5, b+36)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if c6 != 0 {
		aP = c6
		goto aP
	}
	Fn15841(m, c5, 8983943, 293)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aO
aQ:
	j = l0
	o = aP
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = V
	q = h
	goto b
aS:
	bG = bD
	aj = c8
	bH = 1
	goto z
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	da = Fn14613(m, c9, b+36)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if da != 0 {
		aR = da
		goto aV
	}
	Fn15841(m, c9, 8983943, 293)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aU
a0:
	n = bI
	al = 0
	aT = aS
	bK = bJ
	goto m
aX:
	dc = 1
	if dc < ak {
		ak = ak - dc
		goto aW
	}
	goto a0
D:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(al+s))) = uint8(dd)
	r = V + 1
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = al + aL
	if aU <= dd {
		goto f
	}
	de = aU + O
	df = int32(*(*int8)(unsafe.Add(a, uint32(de-1))))
	if df < 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dg+df<<1))))
	if gL&32 == 0 {
		goto f
	}
	if aU == 1 {
		goto G
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(de-2))))
	if dh < 0 {
		goto G
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dg+dh<<1))))
	if gM&32 != 0 {
		goto f
	}
G:
	di = 1
	cM = di
	bk = r
	bl = aU - di
	goto E
f:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if aV < 0 {
		bO = O
		bP = aV
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = O
	bL = aV
a1:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(gN+bL&255<<1))))
	if dj&2048 != 0 {
		dt = aW
		goto I
	}
	if dj&16 == 0 {
		bO = aW
		bP = bL
		goto H
	}
	bM = aW + 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	if 0 <= bN {
		aW = bM
		bL = bN
		goto a1
	}
	bO = bM
	bP = bN
H:
	u = bO
	E = bP
d:
	if 0 <= base.I32_extend8_s(E) {
		goto a2
	}
a3:
	ds = u + 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	u = ds
	E = gW
	goto d
J:
	if base.I32_extend8_s(bV) < 0 {
		S = O
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = O + 1
	du = bV
a4:
	dv = du & 255
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(ap+dv<<1))))
	if dw&24 != 16 {
		goto a5
	}
	dx = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	dy = R + 1
	if 0 <= dx {
		R = dy
		du = dx
		goto a4
	}
	S = dy - 1
K:
	dM = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if dM < 0 {
		G = S
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = S
	dO = dM
a6:
	dP = dN + dO&255<<1
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	if dQ&32 != 0 {
		goto a7
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	if hi&775 == 0 {
		goto a8
	}
a9:
	at = F + 1
L:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if 0 <= dU {
		F = at
		dO = dU
		goto a6
	}
	G = at
n:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dV != 58 {
		goto M
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if hk != 58 {
		goto M
	}
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(dW)
	a1 = G + 2
	dX = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	if dX < dW {
		av = a1
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = a1
	dZ = dX
ba:
	d0 = dY + dZ&255<<1
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(d0))))
	if d1&32 != 0 {
		goto bb
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(d0))))
	if hm&775 == 0 {
		goto bc
	}
bd:
	au = H + 1
N:
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if 0 <= d5 {
		H = au
		dZ = d5
		goto ba
	}
	av = au
o:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	b5 = ho
	Z = S
	a2 = av
	C = a1
be:
	d6 = 0
	if d6 <= base.I32_extend8_s(b5) {
		goto bf
	}
	t = a2
	aw = d6
bg:
	d9 = 9001281
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ea == 0 {
		goto bh
	}
	ca = C + 1
	aa = d9
	cb = 6
	ax = ea
bi:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ax != eb {
		a3 = aa
		a4 = ax
		goto p
	}
	if eb == 0 {
		a3 = aa
		a4 = ax
		goto p
	}
	if cb == 0 {
		a3 = aa
		a4 = ax
		goto p
	}
	cc = 1
	ec = aa + cc
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if ed != 0 {
		ca = ca + cc
		aa = ec
		cb = cb - cc
		ax = ed
		goto bi
	}
	a3 = ec
	a4 = 0
p:
	ee = a3
	ef = a4
bj:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if ef-hs == 0 {
		goto bk
	}
	eo = 8850523
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ep == 0 {
		goto bl
	}
	cg = C + 1
	ac = eo
	ch = 7
	az = ep
bm:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if az != eq {
		a7 = ac
		a8 = az
		goto q
	}
	if eq == 0 {
		a7 = ac
		a8 = az
		goto q
	}
	if ch == 0 {
		a7 = ac
		a8 = az
		goto q
	}
	ci = 1
	er = ac + ci
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if es != 0 {
		cg = cg + ci
		ac = er
		ch = ch - ci
		az = es
		goto bm
	}
	a7 = er
	a8 = 0
q:
	et = a7
	eu = a8
bn:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if eu-hu != 0 {
		goto bo
	}
	if (aw^1)&base.B2i32(t == C+8) != 0 {
		goto g
	}
bp:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	bc = 9114855
	Fn27733(m)
	a = m.M
	eT = Fn27947(m, bc, 61)
	a = m.M
	if bc == eT {
		goto bq
	}
	cm = eT - bc
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[111]))))
	if h1 != 0 {
		aG = aF
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, _consts[112]))
	if cn == 0 {
		aG = aF
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if eU == 0 {
		aG = aF
		goto h
	}
	co = eU
	cp = cn + 4
br:
	h2 = Fn27958(m, bc, co, cm)
	a = m.M
	if h2 == 0 {
		goto bs
	}
bt:
	eW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if eW != 0 {
		co = eW
		cp = cp + 4
		goto br
	}
	aG = aF
h:
	cq = aG
bu:
	if cq == 0 {
		goto bv
	}
	T = cq
bw:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if h5 != 61 {
		goto bx
	}
	eX = t + 1
	eY = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	if eY < 0 {
		ad = eX
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = eY
	cr = eX
by:
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(h6+eZ&255<<1))))
	if h7&24 != 16 {
		ad = cr
		goto r
	}
	cs = cr + 1
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	if 0 <= e0 {
		eZ = e0
		cr = cs
		goto by
	}
	ad = cs
r:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = ad - 1
bz:
	e2 = ct + 1
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(e2))))
	if e3 < 0 {
		goto O
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+e3<<1))))
	if h8&8 == 0 {
		goto O
	}
	aH = ct
bA:
	if uint32(aH) < uint32(ad) {
		goto P
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if e4 < 0 {
		goto P
	}
	e5 = 1
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+e4<<(uint(e5)%32)))))
	if h9&16 != 0 {
		aH = aH - e5
		goto bA
	}
P:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+1))) = uint8(ia)
	ib = Fn14614(m, l0, Z, b+48, ad)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if ib != 0 {
		goto bB
	}
	fr = d
bC:
	j = l0
	o = n
	k = l2
	e = b
	g = fr
	p = f
	i = c
	l = r
	q = h
	goto b
I:
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(gY)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bV = gZ
	goto J
Q:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	u = bU
	E = gX
	goto d
a2:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = E & 255
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am+P<<1))))
	if an&128 != 0 {
		dt = u
		goto I
	}
	if an&1024 != 0 {
		goto bD
	}
	if an&64 != 0 {
		goto bE
	}
	if an&32 != 0 {
		goto bF
	}
	if an&8 != 0 {
		bV = aV
		goto J
	}
	goto a3
bD:
	Q = u
R:
	dk = Q + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(Q)+1)))
	if 0 <= aX {
		goto bG
	}
bH:
	if aX&255 != P {
		Q = dk
		goto R
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if gP == P {
		Q = Q + 2
		goto R
	}
	dl = E
bI:
	if dl&255 == P {
		goto bJ
	}
	dm = dk
bK:
	bU = dm
	goto Q
bG:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(am+aX<<1))))
	if gO&8 != 0 {
		dl = aX
		goto bI
	}
	goto bH
bJ:
	dm = Q + 2
	goto bK
bE:
	D = u
i:
	bQ = D + 1
	ao = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if ao < 0 {
		D = bQ
		goto i
	}
	gQ = base.B2i32(ao&255 == P)
	if ao&255 == P {
		goto S
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(am+ao<<1))))
	if dn&8 != 0 {
		goto S
	}
	if dn&32 == 0 {
		D = bQ
		goto i
	}
	bR = D + 2
	do = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if do < 0 {
		D = bR
		goto i
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(am+do<<1))))
	if gR&8 != 0 {
		bU = bR
		goto Q
	}
	D = bR
	goto i
bL:
	if ao&255 == P {
		goto bM
	}
	bS = bQ
bN:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	u = bS
	E = gS
	goto d
S:
	goto bL
bM:
	bS = D + 2
	goto bN
bF:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if dp < 0 {
		goto bO
	}
	dr = 1
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(am+dp<<(uint(dr)%32)))))
	if gU&8 != 0 {
		goto bP
	}
	bT = u + 2
bQ:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	u = bT
	E = gV
	goto d
bO:
	dq = u + 2
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	u = dq
	E = gT
	goto d
bP:
	bT = u + dr
	goto bQ
c:
	cM = ah
	bk = r
	bl = 0
	goto E
a5:
	if dw&8 != 0 {
		ah = 0
		goto c
	}
	if dv != 91 {
		goto bR
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if bW < 0 {
		aY = R
		b1 = bW
		goto T
	}
	bX = R
	bY = bW
bS:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+bY&255<<1))))
	if g0&24 != 16 {
		aY = bX
		b1 = bY
		goto T
	}
	bZ = bX + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	if 0 <= b0 {
		bX = bZ
		bY = b0
		goto bS
	}
	aY = bZ
	b1 = b0
T:
	aZ = b1
	aq = aY
bT:
	if base.I32_extend8_s(aZ) < 0 {
		goto bU
	}
	z = aq
	b2 = aZ
bV:
	dz = ap + b2&255<<1
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if b3&32 != 0 {
		goto bW
	}
	if b3&775 == 0 {
		goto bX
	}
bY:
	W = z + 1
U:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 0 <= b4 {
		z = W
		b2 = b4
		goto bV
	}
	as = W
	X = W
	Y = b4
j:
	dE = Y & 255
	if dE != 0 {
		goto bZ
	}
b0:
	Fn14959(m)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	Fn14960(m, 8983943, 366, 8634800)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dF = 0
	Fn14961(m, 14, 100, dF, dF)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
bR:
	S = R - 1
	goto K
b1:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dG)
	g8 = Fn14614(m, l0, dG, b+44, aY)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 0 {
		j = l0
		o = n
		k = l2
		e = b
		g = d
		p = f
		i = c
		l = r
		q = h
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dI = Fn14600(m, l0, dH)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if dI != 0 {
		dL = dI
		goto V
	}
	dJ = Fn14607(m, l0, dH)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if dJ != 0 {
		dL = dJ
		goto V
	}
	Fn14959(m)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn14960(m, 8983943, 375, 8634800)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dK = 0
	Fn14961(m, 14, 103, dK, dK)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
bU:
	as = aq
	X = aq
	Y = aZ
	goto j
bW:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	if dA < 0 {
		goto b2
	}
	dB = 1
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+dA<<(uint(dB)%32)))))
	if g1&8 != 0 {
		goto b3
	}
	dC = z + 2
b4:
	W = dC
	goto U
b2:
	W = z + 2
	goto U
b3:
	dC = z + dB
	goto b4
W:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if g3&24 != 16 {
		goto b5
	}
	ar = z + 1
b6:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if a0 < 0 {
		as = z
		X = ar
		Y = a0
		goto j
	}
	dD = 1
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+a0<<(uint(dD)%32)))))
	if g4&24 == 16 {
		ar = ar + dD
		goto b6
	}
	as = z
	X = ar
	Y = a0
	goto j
bX:
	if b3&4096 == 0 {
		goto W
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if g2 == 0 {
		goto W
	}
	goto bY
b5:
	as = z
	X = z
	Y = b2
	goto j
bZ:
	if dE == 93 {
		goto b1
	}
	if X != aq {
		aZ = Y
		aq = X
		goto bT
	}
	goto b0
V:
	hf = Fn14434(m, f, 512)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf == 0 {
		bm = l0
		bn = n
		bo = l2
		bp = b
		bq = d
		br = f
		bs = c
		bt = r
		bu = h
		goto e
	}
	bx = n
	by = 0
	cZ = dL
	bz = r
	goto x
M:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b5 = dV
	Z = hp
	a2 = G
	C = S
	goto be
a7:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if dR < 0 {
		at = F + 2
		goto L
	}
	dS = 1
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(dN+dR<<(uint(dS)%32)))))
	if hh&8 != 0 {
		goto b7
	}
	dT = F + 2
b8:
	at = dT
	goto L
b7:
	dT = F + dS
	goto b8
a8:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hj == 0 {
		G = F
		goto n
	}
	if dQ&4096 == 0 {
		G = F
		goto n
	}
	goto a9
bb:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(H)+1)))
	if d2 < 0 {
		au = H + 2
		goto N
	}
	d3 = 1
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(dY+d2<<(uint(d3)%32)))))
	if hl&8 != 0 {
		goto b9
	}
	d4 = H + 2
ca:
	au = d4
	goto N
b9:
	d4 = H + d3
	goto ca
bc:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hn == 0 {
		av = H
		goto o
	}
	if d1&4096 == 0 {
		av = H
		goto o
	}
	goto bd
bf:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = a2
	b7 = b5
cb:
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(hq+b7&255<<1))))
	if hr&24 == 16 {
		goto cc
	}
	d7 = b6
	d8 = b7
cd:
	t = d7
	aw = base.B2i32(d8&255 == 61)
	goto bg
cc:
	b8 = b6 + 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	if 0 <= b9 {
		b6 = b8
		b7 = b9
		goto cb
	}
	d7 = b8
	d8 = b9
	goto cd
k:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cI = y - 1
ce:
	fx = cI + 1
	fy = int32(*(*int8)(unsafe.Add(a, uint32(fx))))
	if fy < 0 {
		goto X
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(fw+fy<<1))))
	if jc&8 == 0 {
		goto X
	}
	aI = cI
cf:
	if uint32(aI) < uint32(y) {
		goto Y
	}
	fz = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if fz < 0 {
		goto Y
	}
	fA = 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fw+fz<<(uint(fA)%32)))))
	if jd&16 != 0 {
		aI = aI - fA
		goto cf
	}
Y:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+1))) = uint8(je)
	fB = 58
	fC = Fn27947(m, y, fB)
	a = m.M
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if jf == fB {
		goto cg
	}
	U = 0
ch:
	if U == 0 {
		goto Z
	}
	if y == U {
		goto Z
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if jg != 0 {
		goto ci
	}
Z:
	Fn14959(m)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	Fn14960(m, 8983943, 405, 8634800)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	fD = 0
	Fn14961(m, 14, 122, fD, fD)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
aa:
	fs = t + 1
	ft = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	if ft < 0 {
		y = fs
		goto k
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = ft
	cG = fs
cj:
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja+fu&255<<1))))
	if jb&24 != 16 {
		y = cG
		goto k
	}
	cH = cG + 1
	fv = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	if 0 <= fv {
		fu = fv
		cG = cH
		goto cj
	}
	y = cH
	goto k
g:
	Fn14959(m)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	Fn14960(m, 8983943, 524, 8634800)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	Fn14961(m, 14, 101, 8559845, b+32)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
bh:
	ee = d9
	ef = 0
	goto bj
bk:
	eg = C + 7
	if eg == t {
		goto ck
	}
	if aw != 0 {
		goto aa
	}
	y = t
	goto k
cl:
	eh = 8850523
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if ei == 0 {
		goto cm
	}
	cd = C + 8
	ab = eh
	ce = 7
	ay = ei
cn:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ay != ej {
		a5 = ab
		a6 = ay
		goto s
	}
	if ej == 0 {
		a5 = ab
		a6 = ay
		goto s
	}
	if ce == 0 {
		a5 = ab
		a6 = ay
		goto s
	}
	cf = 1
	ek = ab + cf
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if el != 0 {
		cd = cd + cf
		ab = ek
		ce = ce - cf
		ay = el
		goto cn
	}
	a5 = ek
	a6 = 0
s:
	em = a5
	en = a6
co:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en-ht != 0 {
		goto g
	}
	if t != C+15 {
		goto bp
	}
	goto g
ck:
	if aw == 0 {
		goto cl
	}
	goto aa
cm:
	em = eh
	en = 0
	goto co
bl:
	et = eo
	eu = 0
	goto bn
bo:
	if aw == 0 {
		goto g
	}
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(ev)
	ew = t + 1
	ex = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	if ex < ev {
		aA = ew
		goto ab
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = ex
	cj = ew
cp:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(hv+ey&255<<1))))
	if hw&24 != 16 {
		aA = cj
		goto ab
	}
	ck = cj + 1
	ez = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	if 0 <= ez {
		ey = ez
		cj = ck
		goto cp
	}
	aA = ck
ab:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = aA - 1
cq:
	eB = cl + 1
	eC = int32(*(*int8)(unsafe.Add(a, uint32(eB))))
	if eC < 0 {
		goto ac
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(eA+eC<<1))))
	if hx&8 == 0 {
		goto ac
	}
	aB = cl
cr:
	if uint32(aB) < uint32(aA) {
		goto ad
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if eD < 0 {
		goto ad
	}
	eE = 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(eA+eD<<(uint(eE)%32)))))
	if hy&16 != 0 {
		aB = aB - eE
		goto cr
	}
ad:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+1))) = uint8(hz)
	A = Fn15838(m, 12, 8983943, 533)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if A == 0 {
		j = l0
		o = n
		k = l2
		e = b
		g = d
		p = f
		i = c
		l = r
		q = h
		goto b
	}
	eF = Fn15852(m, C, 8983943, 535)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = eF
	if eF == eG {
		goto cs
	}
	hC = Fn14614(m, l0, Z, A+8, aA)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC == 0 {
		goto ct
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hF = Fn27948(m, Z, hE)
	a = m.M
	if hF == 0 {
		a9 = cZ
		goto t
	}
	eH = Fn14600(m, l0, Z)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if eH != 0 {
		a9 = eH
		goto t
	}
	eI = Fn14607(m, l0, Z)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if eI != 0 {
		a9 = eI
		goto t
	}
	Fn14959(m)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	Fn14960(m, 8983943, 548, 8634800)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	eJ = 0
	Fn14961(m, 14, 103, eJ, eJ)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
ac:
	cl = eB
	goto cq
cs:
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
ct:
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
t:
	eK = 0
	hL = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = hL
	I = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hM = Fn16457(m, I, A)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM == 0 {
		eR = eK
		goto cu
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = Fn15736(m, hO, A)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if aC != 0 {
		goto cv
	}
cw:
	eR = 1
cu:
	if eR != 0 {
		ah = eK
		goto c
	}
	Fn14959(m)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	Fn14960(m, 8983943, 554, 8634800)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	eS = 0
	Fn14961(m, 14, 524302, eS, eS)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
cv:
	eL = 0
	if I == eL {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if aD <= 0 {
		goto u
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = hQ
	ba = aD<<2 - 4
	bb = eL
cx:
	hR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aC == hR {
		goto cy
	}
	eP = 4
	eQ = bb + 1
	if aD != eQ {
		aE = aE + eP
		ba = ba - eP
		bb = eQ
		goto cx
	}
u:
	hT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Fn15841(m, hT, 8981925, 59)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Fn15841(m, hV, 8981925, 60)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	Fn15841(m, aC, 8981925, 61)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto cw
cy:
	if bb != aD-1 {
		goto cz
	}
	eN = aD
	eO = bb
cA:
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	hS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = base.B2i32(hS != 0) | base.B2i32(eN < 3)
	goto u
cz:
	if ba != 0 {
		goto cB
	}
cC:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	eN = eM
	eO = eM - 1
	goto cA
cB:
	base.MemoryCopy(m, aE, aE+4, ba)
	goto cC
bq:
	cq = 0
	goto bu
cD:
	aG = eV + 1
	goto h
bs:
	eV = co + cm
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if h3 == 61 {
		goto cD
	}
	goto bt
bv:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = h4
	goto bw
bx:
	ad = t
	goto r
O:
	ct = e2
	goto bz
bB:
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T == 0 {
		goto cE
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if id == 47 {
		goto cF
	}
	ie = Fn27955(m, T)
	a = m.M
	ig = Fn27955(m, B)
	a = m.M
	v = ie + ig + 2
	w = Fn15838(m, v, 8983943, 471)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if w == 0 {
		goto cG
	}
	if 2 <= uint32(v) {
		goto cH
	}
	if v == 0 {
		e9 = T
		goto cI
	}
	cu = w
	cv = T
ae:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ij)
	e9 = cv
cI:
	ik = Fn27955(m, e9)
	a = m.M
	il = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if il != 0 {
		goto cJ
	}
cK:
	bf = 9215187
	fa = 0
	if v == fa {
		goto cL
	}
	ae = fa
cM:
	fb = w + ae
	io = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if io == 0 {
		goto cN
	}
	fc = ae + 1
	if v != fc {
		ae = fc
		goto cM
	}
	cz = bf
af:
	iq = Fn27955(m, cz)
	a = m.M
cO:
	fg = 0
	if v == fg {
		goto cP
	}
	ag = fg
cQ:
	fh = w + ag
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if ir == 0 {
		goto cR
	}
	fi = ag + 1
	if v != fi {
		ag = fi
		goto cQ
	}
	cC = B
ag:
	it = Fn27955(m, cC)
	a = m.M
	Fn15841(m, B, 8983943, 481)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	x = w
ah:
	iv = *(*int32)(unsafe.Add(a, uint32(cY)))
	if iv == 0 {
		goto ai
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if iw == 47 {
		goto ai
	}
	Fn14959(m)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	Fn14960(m, 8983943, 488, 8634800)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	fn = 0
	Fn14961(m, 14, 125, fn, fn)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	Fn15841(m, x, 8983943, 489)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
cE:
	x = B
	goto ah
cF:
	x = B
	goto ah
cG:
	Fn15841(m, B, 8983943, 473)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
cH:
	bd = 0
cS:
	e6 = w + bd
	e7 = T + bd
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if e8 == 0 {
		goto cT
	}
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(e8)
	be = bd + 1
	if v-1 != be {
		bd = be
		goto cS
	}
	cu = w + be
	cv = T + be
	goto ae
cT:
	cu = e6
	cv = e7
	goto ae
cJ:
	im = Fn27955(m, w)
	a = m.M
	in = int32(*(*uint8)(unsafe.Add(a, uint32(im+w-1))))
	if in == 47 {
		goto cO
	}
	goto cK
cL:
	cz = bf
	goto af
cN:
	if ae == v-1 {
		goto cU
	}
	fd = w + ae
	af = 0
cV:
	fe = af + fd
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[113]))))
	if ff == 0 {
		goto cW
	}
	*(*uint8)(unsafe.Add(a, uint32(fe))) = uint8(ff)
	cw = af + 1
	if ae^-1+v != cw {
		af = cw
		goto cV
	}
	cx = af + 9215188
	cy = cw + fd
aj:
	ip = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(ip)
	cz = cx
	goto af
cU:
	cx = bf
	cy = fb
	goto aj
cW:
	cx = bf + af
	cy = fe
	goto aj
cP:
	cC = B
	goto ag
cR:
	if ag == v-1 {
		goto cX
	}
	fj = w + ag
	bg = 0
cY:
	fk = bg + fj
	fl = B + bg
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if fm == 0 {
		goto cZ
	}
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(fm)
	bh = bg + 1
	if ag^-1+v != bh {
		bg = bh
		goto cY
	}
	cA = B + bh
	cB = bh + fj
ak:
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(is)
	cC = cA
	goto ag
cX:
	cA = B
	cB = fh
	goto ak
cZ:
	cA = fl
	cB = fk
	goto ak
ai:
	fo = b + 36
	iB = m.G0
	J = iB - 176
	m.G0 = J
	iC = Fn12064(m, x, J+32)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if iC < 0 {
		goto c0
	}
	iI = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if iI&61440 == 16384 {
		goto c1
	}
	iO = Fn14281(m, x, 8622652)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	K = iO
l:
	m.G0 = J + 176
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if iQ != x {
		goto c2
	}
c3:
	if K != 0 {
		goto c4
	}
	cE = n
	cF = d
c5:
	i0 = Fn14434(m, f, 512)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if i0 == 0 {
		bm = l0
		bn = cE
		bo = l2
		bp = b
		bq = cF
		br = f
		bs = c
		bt = r
		bu = h
		goto e
	}
	bx = cE
	by = 0
	d = cF
	bz = r
	goto x
c0:
	Fn14959(m)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	Fn14960(m, 8983943, 806, 8850481)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = x
	iG = *(*int32)(unsafe.Add(a, _consts[114]))
	Fn14961(m, 2, iG, 9231999, J)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	K = 0
	goto l
c1:
	iJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if iJ != 0 {
		goto c6
	}
	fp = Fn14613(m, x, fo)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if fp == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = x
	K = fp
	goto l
c6:
	Fn14959(m)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	Fn14960(m, 8983943, 813, 8850481)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = x
	Fn14961(m, 14, 111, 8580213, J+16)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	K = 0
	goto l
c7:
	K = 0
	goto l
c2:
	Fn15841(m, x, 8983943, 498)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto c3
c8:
	Fn14959(m)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	Fn14960(m, 8983943, 515, 8634800)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	fq = 0
	Fn14961(m, 14, 524303, fq, fq)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i5 = Fn14230(m, K)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	fr = bj
	goto bC
c4:
	if d != 0 {
		bj = d
		goto al
	}
	bi = Fn16444(m)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if bi != 0 {
		goto c9
	}
da:
	if bi != 0 {
		bj = bi
		goto al
	}
	Fn14959(m)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	Fn14960(m, 8983943, 509, 8634800)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	cD = 0
	Fn14961(m, 14, 524303, cD, cD)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = Fn14230(m, K)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = cD
	p = f
	i = c
	l = r
	q = h
	goto b
al:
	iY = Fn16457(m, bj, n)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if iY == 0 {
		goto c8
	}
	cE = K
	cF = bj
	goto c5
c9:
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = 9565
	goto da
X:
	cI = fx
	goto ce
ci:
	fE = 1
	fF = U + fE
	jk = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(jk)
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = y - fE
db:
	fH = cJ + 1
	fI = int32(*(*int8)(unsafe.Add(a, uint32(fH))))
	if fI < 0 {
		goto am
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(fG+fI<<1))))
	if jl&8 == 0 {
		goto am
	}
	aJ = cJ
dc:
	if uint32(aJ) < uint32(y) {
		goto an
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if fJ < 0 {
		goto an
	}
	fK = 1
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(fG+fJ<<(uint(fK)%32)))))
	if jm&16 != 0 {
		aJ = aJ - fK
		goto dc
	}
an:
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+1))) = uint8(jn)
	fL = int32(*(*int8)(unsafe.Add(a, uint32(U)+1)))
	if fL < 0 {
		aK = fF
		goto ao
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cK = fF
	fM = fL
dd:
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(jo+fM&255<<1))))
	if jp&24 != 16 {
		aK = cK
		goto ao
	}
	cL = cK + 1
	fN = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	if 0 <= fN {
		cK = cL
		fM = fN
		goto dd
	}
	aK = cL
ao:
	jq = Fn27948(m, y, 8889946)
	a = m.M
	if jq == 0 {
		goto de
	}
	jt = Fn27948(m, y, 8737658)
	a = m.M
	if jt == 0 {
		goto df
	}
	fO = 0
	jw = Fn27948(m, y, 8594016)
	a = m.M
	if jw != 0 {
		ah = fO
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, jx, 8983943, 427)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fP = Fn15852(m, aK, 8983943, 428)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fP
	if fP != 0 {
		ah = fO
		goto c
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
cg:
	U = fC
	goto ch
am:
	cJ = fH
	goto db
de:
	jr = Fn14617(m, aK, cX)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if jr != 0 {
		ah = 0
		goto c
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
df:
	ju = Fn14617(m, aK, cY)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju != 0 {
		ah = 0
		goto c
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
ax:
	fS = -1
	goto ay
az:
	fT = o
dg:
	cN = 0
	if g == cN {
		cP = cN
		goto ap
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		cP = cN
		goto ap
	}
	fU = cO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fU
	jM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(jM != 0) | base.B2i32(cO < 3)
	jN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+fU<<2)))
	cP = jO
ap:
	Fn14232(m, fT)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if g == 0 {
		goto dh
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(g)))
	fV = jQ
di:
	if 0 < fV {
		fT = cP
		goto dg
	}
	goto aA
dh:
	fV = -1
	goto di
aB:
	cQ = e + 36
	if cQ == 0 {
		goto aq
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if fW == 0 {
		goto aq
	}
	jV = *(*int32)(unsafe.Add(a, uint32(fW)))
	jW = Fn27697(m, jV)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Fn27978(m, jX)
	a = m.M
	switch jW + 1 {
	case 0:
		goto ar
	case 1:
		goto ar
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[114])) = 28
ar:
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	goto aE
aF:
	j1 = m.G0
	ai = j1 - 32
	m.G0 = ai
	fY = *(*int32)(unsafe.Add(a, _consts[115]))
	if fY == 0 {
		goto dj
	}
	f0 = fY
dk:
	j2 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	j3 = m.T0[j2].(func(*base.Module, int32) int32)(m, ai+4)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = fX
	j5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+16))
	j7 = m.T0[j6].(func(*base.Module, int32) int32)(m, ai+4)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	m.G0 = ai + 32
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	goto aG
dj:
	fZ = 25508156
	*(*int32)(unsafe.Add(a, _consts[115])) = fZ
	f0 = fZ
	goto dk
}
func Fn17683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, kp, b, kq, kr, ks, eD, kt, ku, q, kv, kw, kx, eE, ky, kz int32
	var kA, bq, eF, g, aw, kB, kC, eG, kD, br, kE, c, eH, d, eI, eJ int32
	var j, bs, ax, eK, r, kF, f, kG, bt, s, eL, ay, P, t, bu, Q int32
	var bv, R, eM, eN, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, eO, kW, eP, bw, kX, u, bx, S, T, eQ, eR, az, by int32
	var bz, U, eS, eT, eU, bA, bB, eV, v, bC, bD, eW, eX, bE, eY, bF int32
	var eZ, bG, e0, bH, e1, e2, e3, e4, e5, kY, e6, kZ, e7, bI, k0, w int32
	var bJ, V, W, e8, e9, aA, bK, bL, X, fa, fb, fc, bM, bN, fd, x int32
	var bO, bP, fe, ff, bQ, fg, bR, fh, bS, fi, bT, fj, fk, fl, fm, fn int32
	var k1, fo, k2, fp, bU, k3, y, bV, Y, Z, fq, fr, aB, bW, bX, aa int32
	var fs, ft, fu, bY, bZ, fv, z, b0, b1, fw, fx, b2, fy, b3, fz, b4 int32
	var fA, b5, fB, fC, fD, fE, fF, k4, fG, k5, b6, aC, b7, b8, k6, aD int32
	var b9, k7, k8, A, k9, la, lb, lc, aE, ld, le, lf, n, aF, lg, k int32
	var lh, ca, cb, fH, fI, aG, li, cc, aH, fJ, fK, fL, fM, aI, cd, aJ int32
	var fN, aK, aL, fO, fP, fQ, ce, fR, fS, fT, fU, fV, cf, fW, fX, fY int32
	var cg, fZ, f0, aM, lj, l, lk, aN, ch, f1, f2, aO, ll, ci, aP, f3 int32
	var f4, f5, f6, aQ, cj, aR, f7, aS, aT, f8, f9, ck, ga, gb, gc, gd int32
	var cl, ge, gf, gg, cm, gh, lm, gi, ln, lo, lp, gj, gk, cn, lq, lr int32
	var B, co, ab, ac, gl, gm, aU, cp, cq, ad, gn, gp, gq, cr, cs, gr int32
	var C, ct, cu, gs, gt, cv, gu, cw, gv, cx, gw, cy, gx, gy, gz, gA int32
	var gB, ls, lt, lu, gC, gD, cz, lv, gE, lw, D, cA, E, cB, gF, cC int32
	var cD, lx, ae, gG, gH, gI, gJ, cE, cF, gK, aV, gL, cG, gM, cH, gN int32
	var cI, gO, gP, gQ, cJ, cK, gR, cL, gS, gT, cM, gU, gV, gW, ly, lz int32
	var gX, aW, gY, lA, lB, aX, lC, gZ, g0, g1, g2, g3, g4, lD, lE, o int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, F, cN int32
	var af, ag, g5, g6, aY, cO, cP, ah, g7, g8, g9, cQ, cR, ha, G, cS int32
	var cT, hb, hc, cU, hd, cV, he, cW, hf, cX, hg, hh, hi, hj, hk, aZ int32
	var lT, lU, hl, ai, cY, hm, hn, cZ, ho, hp, hq, lV, hr, hs, c0, lW int32
	var ht, lX, H, c1, I, c2, hu, c3, c4, lY, aj, hv, hw, hx, hy, c5 int32
	var c6, hz, a0, hA, c7, hB, c8, hC, c9, hD, hE, hF, da, db, hG, dc int32
	var hH, hI, dd, hJ, hK, hL, lZ, de, hM, df, ma, hN, ak, dg, hO, hP int32
	var dh, hQ, hR, hS, hT, hU, a1, mb, J, di, K, dj, hV, dk, dl, mc int32
	var al, hW, hX, hY, hZ, dm, dn, h0, a2, h1, do, h2, dp, h3, dq, h4 int32
	var h5, h6, dr, ds, h7, dt, h8, h9, du, ia, ib, ic, md, dv, dw, id int32
	var dx, am, me, mf, dy, ie, ig, dz, ih, ii, dA, ij, ik, mg, mh, dB int32
	var dC, il, dD, an, mi, mj, dE, im, in, dF, io, ip, dG, iq, dH, mk int32
	var ir, is, dI, ml, dJ, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var a3, iE, dK, iF, dL, ao, a4, iG, dM, iH, iI, a5, dN, iJ, dO, iK int32
	var iL, a6, iM, mm, dP, iN, iO, dQ, ap, dR, dS, iP, dT, iQ, a7, dU int32
	var iR, dV, iS, iT, a8, iU, dW, dX, iV, iW, a9, mn, mo, iX, aq, dY int32
	var iY, iZ, dZ, i0, i1, i2, mp, i3, i4, i5, d0, mq, i6, mr, L, d1 int32
	var N, d2, i7, d3, d4, ms, ar, i8, i9, ja, jb, d5, d6, jc, ba, jd int32
	var d7, je, d8, jf, d9, jg, jh, ji, ea, eb, jj, ec, jk, jl, ed, jm int32
	var jn, jo, jp, jq, jr, js, bb, ee, ef, mt, mu, O, mv, mw, bc, mx int32
	var my, bd, jt, eg, eh, ju, jv, ei, ej, jw, ek, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, el, jL, mz, em, be, mA, en int32
	var jM, jN, eo, as, bf, jO, ep, jP, jQ, bg, eq, jR, er, jS, jT, bh int32
	var jU, jV, es, jW, et, bi, mB, mC, mD, jX, mE, eu, jY, jZ, bj, ev int32
	var ew, p, bk, mF, h, mG, mH, mI, mJ, mK, mL, mM, mN, mO, j0, ex int32
	var j1, mP, mQ, mR, j2, mS, mT, ey, j3, ez, mU, mV, mW, j4, eA, j5 int32
	var eB, bl, bm, bn, mX, mY, bo, mZ, m0, j6, m1, bp, j7, m2, j8, m3 int32
	var m4, m5, m6, m7, m8, eC, i, m9, na, nb, nc, at, au, nd, ne, av int32
	var nf, ng, j9, nh, ni, ka, nj, nk, kb, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, kc, kd, ke, nv, nw, kf, nx, ny, kg, kh, ki, nz, nA int64
	var kj, kk, kl, nB, nC, km, kn, ko int64
	_, _ = m3, m5
	e = 0
	kp = m.G0
	b = kp - 336
	m.G0 = b
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if kq == e {
		av = e
		goto c
	}
	if l9 != 0 {
		goto k
	}
l:
	if l8 == 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(eD)+56))
	if uint32(l10) < uint32(kt) {
		av = e
		goto c
	}
	if l1 == 0 {
		goto n
	}
	bq = l2
	eF = l3
	g = eD
	aw = e
o:
	if eF != 64 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eH = c * 5
	d = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eI = d * 3
	eJ = c * d
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j == 95232 {
		goto q
	}
	bs = 128
r:
	ax = bs * c
	eK = (eH+eI+eJ)<<10 + c<<11 + ax + 1024
	r = Fn15838(m, eK, 8979595, 197)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if r == 0 {
		at = e
		au = aw
		goto d
	}
	f = Fn15015(m)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if f == 0 {
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	bt = kE >> 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	s = r + ax
	eL = s + 1024
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eL
	ay = 10
	P = eL + eJ<<(uint(ay)%32)
	t = P + eH<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = t + d<<11
	bu = t + eI<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	Q = c << (uint(ay) % 32)
	bv = bu + Q
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bv
	R = Q + P
	eM = R + Q
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eM
	eN = Q + eM
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b - -64
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kI = Fn17663(m, f, kH, l0+16, b+220)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if kI == 0 {
		i = e
		goto b
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kL = Fn15018(m, f, kK, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL == 0 {
		i = e
		goto b
	}
	kN = Fn15023(m, f, l0+112, 32)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == 0 {
		i = e
		goto b
	}
	kP = Fn15023(m, f, l6, 32)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == 0 {
		i = e
		goto b
	}
	kR = Fn15023(m, f, bq, 64)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR == 0 {
		i = e
		goto b
	}
	kT = Fn15028(m, f, b+128, 64)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if kT == 0 {
		i = e
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	eO = kV << 10
	if eO != 0 {
		goto s
	}
t:
	if d != 0 {
		goto u
	}
v:
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	e6 = kY << 10
	if e6 != 0 {
		goto w
	}
x:
	if c != 0 {
		goto y
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	fG = k4 << 10
	if fG == 0 {
		goto h
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	base.MemoryCopy(m, R, k5, fG)
h:
	b6 = d<<10 + t
	aC = eN + Q
	b7 = d << 10
	b8 = e
z:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ns
	if d != 0 {
		goto A
	}
B:
	Fn15844(m, b+256, 66)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if b7 != 0 {
		goto C
	}
D:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if lp != 0 {
		goto E
	}
F:
	Fn17671(m, b+220, b+232, b+248)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if lu != 0 {
		goto G
	}
H:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if lz != 0 {
		goto I
	}
J:
	Fn17660(m, b+240, j, r, ax)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	o = 0
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lG = Fn15018(m, f, lF, o)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 0 {
		i = o
		goto b
	}
	lI = Fn15023(m, f, bq, 64)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if lI == 0 {
		i = o
		goto b
	}
	lK = Fn15023(m, f, r, ax)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK == 0 {
		i = o
		goto b
	}
	lM = Fn15028(m, f, b - -64, bt)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if lM == 0 {
		i = o
		goto b
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lQ = Fn17667(m, s, b - -64, bt, f, lO, lP)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ == 0 {
		i = o
		goto b
	}
	lS = m.G0
	F = lS - 16
	cN = 256
	af = 1
K:
	ag = int32(uint32(cN) >> 1)
	if 0 < af {
		goto L
	}
M:
	hj = af << 1
	if hj < 256 {
		cN = ag
		af = hj
		goto K
	}
	if d != 0 {
		goto N
	}
O:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if lV != 0 {
		goto P
	}
Q:
	if c != 0 {
		goto R
	}
S:
	if d != 0 {
		goto T
	}
U:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ik != 0 {
		goto V
	}
W:
	dH = 0
	mk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if mk != 0 {
		goto X
	}
	a3 = dH
Y:
	if d != 0 {
		goto Z
	}
	a6 = dH
aa:
	if a3 == 0 {
		goto ab
	}
	iM = 0
	mm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dP = mm
	iN = iM
	iO = iM
ac:
	dQ = 0
	ap = iO
ad:
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+dP)))
	dS = -1
	iP = 31
	dT = (dR ^ dS) >> (uint(iP) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dT
	iQ = dT ^ dS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iQ
	a7 = iQ&(0-dR) | dT&dR
	dU = (ap - a7 ^ a7 | (ap ^ a7) ^ ap) >> (uint(iP) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dU
	iR = dU ^ dS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iR
	dV = iR&ap | dU&a7
	iS = dQ + 4
	if iS != 1024 {
		dQ = iS
		ap = dV
		goto ad
	}
	iT = iN + 1
	if iT != a3 {
		dP = dP + 1024
		iN = iT
		iO = dV
		goto ac
	}
	a8 = dV
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dW = br - iU
	dX = j - iU
	iV = ((a6-dW^dW|(dW^a6)^a6)&(a8-dX^dX|(a8^dX)^a8) ^ -1) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iV
	if iV != 0 {
		goto i
	}
	if c != 0 {
		goto af
	}
	i3 = a3
ag:
	if i3 == 0 {
		goto ah
	}
	i4 = 0
	i5 = i4
	d0 = i4
ai:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	i6 = mq + d0
	mr = m.G0
	L = mr - 16
	d1 = 256
	N = 1
aj:
	d2 = int32(uint32(d1) >> 1)
	if d2 != 0 {
		goto ak
	}
	ea = N << 1
al:
	if ea < 256 {
		d1 = d2
		N = ea
		goto aj
	}
	eb = 0
am:
	jj = i6 + eb
	ko = int64(*(*uint32)(unsafe.Add(a, uint32(jj))))
	ec = base.I32_wrap_i64(int64(uint64(ko*8395782&4294967294*8380417+ko*41978) >> 32))
	jk = ec - 8380417
	jl = -1
	ed = jk & (ec ^ jl) >> 31
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ed
	jm = ed ^ jl
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = jm
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk&jm | ec&ed
	jn = eb + 4
	if jn != 1024 {
		eb = jn
		goto am
	}
	jo = i5 + 1
	jp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(jo) < uint32(jp) {
		i5 = jo
		d0 = d0 + 1024
		goto ai
	}
	jq = jp
an:
	if c != 0 {
		goto ao
	}
	em = jq
ap:
	be = 0
	if em != 0 {
		goto aq
	}
	bh = be
ar:
	if c != 0 {
		goto as
	}
	bj = be
at:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= bh-j^j|(j^bh)^bh {
		goto au
	}
	ew = (ev - bj ^ bj | (bj ^ ev) ^ ev) >> 31
av:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	if ew != 0 {
		goto i
	}
	p = b + 196
	bk = 0
	mF = m.G0
	h = mF - 32
	m.G0 = h
	if l8 == bk {
		eC = bk
		goto j
	}
	mG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(g)+56))
	mI = Fn15874(m, h, l8, mH)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if mI == 0 {
		goto e
	}
	mK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	mM = Fn15884(m, h, mK, mL)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if mM == 0 {
		goto e
	}
	mO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if mO != 0 {
		goto aw
	}
ax:
	mT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ez = ey + j3
	mU = Fn15867(m, h, ez, h+28)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU == 0 {
		goto e
	}
	if ez != 0 {
		goto ay
	}
az:
	if 0 < ey {
		goto aA
	}
aB:
	m3 = Fn15880(m, h)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	eC = 1
j:
	m.G0 = h + 32
	i = eC
b:
	Fn15016(m, f)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	Fn15843(m, r, eK, 8979595, 303)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	Fn15844(m, b+128, 64)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	Fn15844(m, b - -64, 64)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	at = i
	au = aw
d:
	Fn15016(m, au)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	Fn15844(m, b, 64)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	av = at
c:
	m.G0 = b + 336
	return av
k:
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	*(*int32)(unsafe.Add(a, uint32(l9))) = ks
	goto l
m:
	av = base.B2i32(l9 != 0)
	goto c
n:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Fn17681(m, ku, l0+48, l7, 0, l4, l5)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if q == 0 {
		av = e
		goto c
	}
	kw = Fn15023(m, q, l2, l3)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if kw == 0 {
		at = e
		au = q
		goto d
	}
	eE = 64
	ky = Fn15028(m, q, b, eE)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky == 0 {
		at = e
		au = q
		goto d
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = b
	eF = eE
	g = kA
	aw = q
	goto o
a:
	return 0
p:
	Fn14959(m)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	Fn14960(m, 8979595, 186, 8716550)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	eG = 0
	Fn14961(m, 57, 142, eG, eG)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	at = e
	au = aw
	goto d
q:
	bs = 192
	goto r
s:
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	base.MemoryCopy(m, t, kW, eO)
	goto t
u:
	eP = d
	bw = t
aC:
	kX = m.G0
	u = kX - 16
	bx = 256
	S = 1
aD:
	T = int32(uint32(bx) >> 1)
	if 0 < S {
		goto aE
	}
aF:
	e4 = S << 1
	if e4 < 256 {
		bx = T
		S = e4
		goto aD
	}
	e5 = eP - 1
	if e5 != 0 {
		eP = e5
		bw = bw + 1024
		goto aC
	}
	goto v
aE:
	eQ = 2
	eR = 0
	az = eR
	by = bw
	bz = eR
aG:
	if T != 0 {
		goto aH
	}
aI:
	e3 = bz + 1
	if e3 != S {
		az = az + bx&510
		by = by + T<<3
		bz = e3
		goto aG
	}
	goto aF
aH:
	nf = int64(*(*uint32)(unsafe.Add(a, uint32(S<<(uint(eQ)%32)+23641312+bz<<2))))
	U = by
	eS = az
aJ:
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	eU = U + T<<(uint(eQ)%32)
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(eU))))
	j9 = ng * nf
	bA = base.I32_wrap_i64(int64(uint64(j9*4236238847&4294967295*8380417+j9) >> 32))
	bB = 8380417
	eV = bA - bB
	v = -1
	bC = 31
	bD = eV & (bA ^ v) >> (uint(bC) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bD
	eW = bD ^ v
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eW
	eX = eV&eW | bA&bD
	bE = eT + eX
	eY = bE - bB
	bF = eY & (bE ^ v) >> (uint(bC) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bF
	eZ = bF ^ v
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eZ
	*(*int32)(unsafe.Add(a, uint32(U))) = eZ&eY | bE&bF
	bG = eT - eX
	e0 = bG + bB
	bH = bG & (e0 ^ v) >> (uint(bC) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bH
	e1 = bH ^ v
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(eU))) = e1&bG | e0&bH
	e2 = eS + 1
	if uint32(e2) < uint32(T+az) {
		U = U + 4
		eS = e2
		goto aJ
	}
	goto aI
w:
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	base.MemoryCopy(m, P, kZ, e6)
	goto x
y:
	e7 = c
	bI = P
aK:
	k0 = m.G0
	w = k0 - 16
	bJ = 256
	V = 1
aL:
	W = int32(uint32(bJ) >> 1)
	if 0 < V {
		goto aM
	}
aN:
	fm = V << 1
	if fm < 256 {
		bJ = W
		V = fm
		goto aL
	}
	fn = e7 - 1
	if fn != 0 {
		e7 = fn
		bI = bI + 1024
		goto aK
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	fo = k1 << 10
	if fo != 0 {
		goto aO
	}
aP:
	fp = c
	bU = R
aQ:
	k3 = m.G0
	y = k3 - 16
	bV = 256
	Y = 1
aR:
	Z = int32(uint32(bV) >> 1)
	if 0 < Y {
		goto aS
	}
aT:
	fE = Y << 1
	if fE < 256 {
		bV = Z
		Y = fE
		goto aR
	}
	fF = fp - 1
	if fF != 0 {
		fp = fF
		bU = bU + 1024
		goto aQ
	}
	goto h
aM:
	e8 = 2
	e9 = 0
	aA = e9
	bK = bI
	bL = e9
aU:
	if W != 0 {
		goto aV
	}
aW:
	fl = bL + 1
	if fl != V {
		aA = aA + bJ&510
		bK = bK + W<<3
		bL = fl
		goto aU
	}
	goto aN
aV:
	nh = int64(*(*uint32)(unsafe.Add(a, uint32(V<<(uint(e8)%32)+23641312+bL<<2))))
	X = bK
	fa = aA
aX:
	fb = *(*int32)(unsafe.Add(a, uint32(X)))
	fc = X + W<<(uint(e8)%32)
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(fc))))
	ka = ni * nh
	bM = base.I32_wrap_i64(int64(uint64(ka*4236238847&4294967295*8380417+ka) >> 32))
	bN = 8380417
	fd = bM - bN
	x = -1
	bO = 31
	bP = fd & (bM ^ x) >> (uint(bO) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bP
	fe = bP ^ x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fe
	ff = fd&fe | bM&bP
	bQ = fb + ff
	fg = bQ - bN
	bR = fg & (bQ ^ x) >> (uint(bO) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bR
	fh = bR ^ x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(X))) = fh&fg | bQ&bR
	bS = fb - ff
	fi = bS + bN
	bT = bS & (fi ^ x) >> (uint(bO) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bT
	fj = bT ^ x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(fc))) = fj&bS | fi&bT
	fk = fa + 1
	if uint32(fk) < uint32(W+aA) {
		X = X + 4
		fa = fk
		goto aX
	}
	goto aW
aO:
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	base.MemoryCopy(m, R, k2, fo)
	goto aP
aS:
	fq = 2
	fr = 0
	aB = fr
	bW = bU
	bX = fr
aY:
	if Z != 0 {
		goto aZ
	}
a0:
	fD = bX + 1
	if fD != Y {
		aB = aB + bV&510
		bW = bW + Z<<3
		bX = fD
		goto aY
	}
	goto aT
aZ:
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(Y<<(uint(fq)%32)+23641312+bX<<2))))
	aa = bW
	fs = aB
a1:
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	fu = aa + Z<<(uint(fq)%32)
	nk = int64(*(*uint32)(unsafe.Add(a, uint32(fu))))
	kb = nk * nj
	bY = base.I32_wrap_i64(int64(uint64(kb*4236238847&4294967295*8380417+kb) >> 32))
	bZ = 8380417
	fv = bY - bZ
	z = -1
	b0 = 31
	b1 = fv & (bY ^ z) >> (uint(b0) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b1
	fw = b1 ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fw
	fx = fv&fw | bY&b1
	b2 = ft + fx
	fy = b2 - bZ
	b3 = fy & (b2 ^ z) >> (uint(b0) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b3
	fz = b3 ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fz
	*(*int32)(unsafe.Add(a, uint32(aa))) = fz&fy | b2&b3
	b4 = ft - fx
	fA = b4 + bZ
	b5 = b4 & (fA ^ z) >> (uint(b0) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b5
	fB = b5 ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(fu))) = fB&b4 | fA&b5
	fC = fs + 1
	if uint32(fC) < uint32(Z+aB) {
		aa = aa + 4
		fs = fC
		goto a1
	}
	goto a0
A:
	aD = b6
	b9 = 0
a2:
	k7 = b9 + b8
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(k7)
	k8 = m.G0
	A = k8 - 640
	m.G0 = A
	k9 = Fn15018(m, f, k6, 0)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 != 1 {
		goto f
	}
	lb = Fn15023(m, f, b+256, 66)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if lb != 1 {
		goto f
	}
	if br == 524288 {
		goto a3
	}
	aE = 576
a4:
	ld = Fn15028(m, f, A, aE)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld != 1 {
		goto f
	}
	lf = m.G0
	n = lf - 16
	m.G0 = n
	if aE < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	if br == 524288 {
		goto a5
	}
	aM = n + 4
	lj = m.G0
	l = lj - 16
	lk = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = 0
	ch = lk
a6:
	if uint32(ch) < 9 {
		goto g
	}
	f1 = 9
	f2 = ch - f1
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = f2
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + f1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = 131072
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	f4 = 262143
	f5 = f3 & f4
	f6 = aP - f5
	aQ = 31
	cj = f6 >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cj
	aR = -1
	f7 = cj ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f7
	aS = aD + aN
	aT = 8511489
	*(*int32)(unsafe.Add(a, uint32(aS))) = f7&f6 | cj&(aT-f5)
	f8 = ci<<14&245760 | int32(uint32(f3)>>18)
	f9 = aP - f8
	ck = f9 >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ck
	ga = ck ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ga
	gb = 4
	*(*int32)(unsafe.Add(a, uint32(aS+gb))) = ga&f9 | ck&(aT-f8)
	gc = int32(uint32(ci)>>(uint(gb)%32)) & f4
	gd = aP - gc
	cl = gd >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cl
	ge = cl ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = ge&gd | cl&(aT-gc)
	gf = ll<<10 | int32(uint32(ci)>>22)
	gg = aP - gf
	cm = gg >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cm
	gh = cm ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gh
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = gh&gg | cm&(aT-gf)
	if uint32(aN) < 1008 {
		aN = aN + 16
		ch = f2
		goto a6
	}
g:
	m.G0 = n + 16
f:
	Fn15844(m, A, 640)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	m.G0 = A + 640
	gi = b9 + 1
	if d != gi {
		aD = aD + 1024
		b9 = gi
		goto a2
	}
	goto B
a3:
	aE = 640
	goto a4
a5:
	aF = n + 4
	lg = m.G0
	k = lg - 16
	lh = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ca = lh
	cb = 0
a7:
	if uint32(ca) < 10 {
		goto a8
	}
	fH = 10
	fI = ca - fH
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fI
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + fH
	li = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = 524288
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	fK = 1048575
	fL = fJ & fK
	fM = aH - fL
	aI = 31
	cd = fM >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cd
	aJ = -1
	fN = cd ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fN
	aK = aD + cb
	aL = 8904705
	*(*int32)(unsafe.Add(a, uint32(aK))) = fN&fM | cd&(aL-fL)
	fO = 12
	fP = cc<<(uint(fO)%32)&1044480 | int32(uint32(fJ)>>20)
	fQ = aH - fP
	ce = fQ >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ce
	fR = ce ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fR
	fS = 4
	*(*int32)(unsafe.Add(a, uint32(aK+fS))) = fR&fQ | ce&(aL-fP)
	fT = 8
	fU = int32(uint32(cc)>>(uint(fT)%32)) & fK
	fV = aH - fU
	cf = fV >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cf
	fW = cf ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(aK+fT))) = fW&fV | cf&(aL-fU)
	fX = li<<(uint(fS)%32) | int32(uint32(cc)>>28)
	fY = aH - fX
	cg = fY >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cg
	fZ = cg ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fZ
	*(*int32)(unsafe.Add(a, uint32(aK+fO))) = fZ&fY | cg&(aL-fX)
	f0 = cb + 16
	if f0 != 1024 {
		ca = fI
		cb = f0
		goto a7
	}
a8:
	goto g
C:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	base.MemoryCopy(m, lo, b6, b7)
	goto D
E:
	gj = 0
	gk = gj
	cn = gj
a9:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lr = m.G0
	B = lr - 16
	co = 256
	ab = 1
ba:
	ac = int32(uint32(co) >> 1)
	if 0 < ab {
		goto bb
	}
bc:
	gA = ab << 1
	if gA < 256 {
		co = ac
		ab = gA
		goto ba
	}
	gB = gk + 1
	ls = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(gB) < uint32(ls) {
		gk = gB
		cn = cn + 1024
		goto a9
	}
	goto F
bb:
	gl = 2
	gm = 0
	aU = gm
	cp = lq + cn
	cq = gm
bd:
	if ac != 0 {
		goto be
	}
bf:
	gz = cq + 1
	if gz != ab {
		aU = aU + co&510
		cp = cp + ac<<3
		cq = gz
		goto bd
	}
	goto bc
be:
	nt = int64(*(*uint32)(unsafe.Add(a, uint32(ab<<(uint(gl)%32)+23641312+cq<<2))))
	ad = cp
	gn = aU
bg:
	gp = *(*int32)(unsafe.Add(a, uint32(ad)))
	gq = ad + ac<<(uint(gl)%32)
	nu = int64(*(*uint32)(unsafe.Add(a, uint32(gq))))
	kc = nu * nt
	cr = base.I32_wrap_i64(int64(uint64(kc*4236238847&4294967295*8380417+kc) >> 32))
	cs = 8380417
	gr = cr - cs
	C = -1
	ct = 31
	cu = gr & (cr ^ C) >> (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cu
	gs = cu ^ C
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gs
	gt = gr&gs | cr&cu
	cv = gp + gt
	gu = cv - cs
	cw = gu & (cv ^ C) >> (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cw
	gv = cw ^ C
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(ad))) = gv&gu | cv&cw
	cx = gp - gt
	gw = cx + cs
	cy = cx & (gw ^ C) >> (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cy
	gx = cy ^ C
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(gq))) = gx&cx | gw&cy
	gy = gn + 1
	if uint32(gy) < uint32(ac+aU) {
		ad = ad + 4
		gn = gy
		goto bg
	}
	goto bf
G:
	gC = 0
	gD = gC
	cz = gC
bh:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gE = lv + cz
	lw = m.G0
	D = lw - 16
	cA = 256
	E = 1
bi:
	cB = int32(uint32(cA) >> 1)
	if cB != 0 {
		goto bj
	}
	cJ = E << 1
bk:
	if cJ < 256 {
		cA = cB
		E = cJ
		goto bi
	}
	cK = 0
bl:
	gR = gE + cK
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(gR))))
	cL = base.I32_wrap_i64(int64(uint64(ke*8395782&4294967294*8380417+ke*41978) >> 32))
	gS = cL - 8380417
	gT = -1
	cM = gS & (cL ^ gT) >> 31
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cM
	gU = cM ^ gT
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gU
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS&gU | cL&cM
	gV = cK + 4
	if gV != 1024 {
		cK = gV
		goto bl
	}
	gW = gD + 1
	ly = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(gW) < uint32(ly) {
		gD = gW
		cz = cz + 1024
		goto bh
	}
	goto H
bj:
	gF = 2
	cC = 0
	cD = gE
bm:
	lx = *(*int32)(unsafe.Add(a, uint32(cA&510<<(uint(gF)%32)+23641312+(cC^-1)<<2)))
	ae = cD
	gG = E
bn:
	gH = ae + E<<(uint(gF)%32)
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	cE = gI + gJ
	cF = 8380417
	gK = cE - cF
	aV = -1
	gL = 31
	cG = gK & (cE ^ aV) >> (uint(gL) % 32)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cG
	gM = cG ^ aV
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gM
	*(*int32)(unsafe.Add(a, uint32(ae))) = gM&gK | cE&cG
	kd = base.I64_extend_i32_u(gJ-gI+cF) * base.I64_extend_i32_u(8380417-lx)
	cH = base.I32_wrap_i64(int64(uint64(kd*4236238847&4294967295*8380417+kd) >> 32))
	gN = cH - cF
	cI = gN & (cH ^ aV) >> (uint(gL) % 32)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cI
	gO = cI ^ aV
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gO
	*(*int32)(unsafe.Add(a, uint32(gH))) = gO&gN | cH&cI
	gP = gG - 1
	if gP != 0 {
		ae = ae + 4
		gG = gP
		goto bn
	}
	gQ = cC + 1
	if gQ != cB {
		cC = gQ
		cD = cD + E<<3
		goto bm
	}
	cJ = E << 1
	goto bk
I:
	gX = 0
	aW = gX
	gY = gX
bo:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aX = 0
bp:
	lC = *(*int32)(unsafe.Add(a, uint32(lA+aW+aX)))
	gZ = lC + 127
	g0 = int32(uint32(gZ) >> 7)
	if uint32(gZ) <= 8285311 {
		goto bq
	}
	g1 = 0
br:
	if j == 261888 {
		goto bs
	}
	g2 = g1
bt:
	*(*int32)(unsafe.Add(a, uint32(lB+aW+aX))) = g2
	g3 = aX + 4
	if g3 != 1024 {
		aX = g3
		goto bp
	}
	g4 = gY + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(g4) < uint32(lD) {
		aW = aW + 1024
		gY = g4
		goto bo
	}
	goto J
bq:
	g1 = int32(uint32(g0*11275+8388608) >> 24)
	goto br
bs:
	g2 = int32(uint32(g0*1025+2097152)>>22) & 15
	goto bt
L:
	g5 = 2
	g6 = 0
	aY = g6
	cO = s
	cP = g6
bu:
	if ag != 0 {
		goto bv
	}
bw:
	hi = cP + 1
	if hi != af {
		aY = aY + cN&510
		cO = cO + ag<<3
		cP = hi
		goto bu
	}
	goto M
bv:
	nv = int64(*(*uint32)(unsafe.Add(a, uint32(af<<(uint(g5)%32)+23641312+cP<<2))))
	ah = cO
	g7 = aY
bx:
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	g9 = ah + ag<<(uint(g5)%32)
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(g9))))
	kf = nw * nv
	cQ = base.I32_wrap_i64(int64(uint64(kf*4236238847&4294967295*8380417+kf) >> 32))
	cR = 8380417
	ha = cQ - cR
	G = -1
	cS = 31
	cT = ha & (cQ ^ G) >> (uint(cS) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cT
	hb = cT ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hb
	hc = ha&hb | cQ&cT
	cU = g8 + hc
	hd = cU - cR
	cV = hd & (cU ^ G) >> (uint(cS) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cV
	he = cV ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(ah))) = he&hd | cU&cV
	cW = g8 - hc
	hf = cW + cR
	cX = cW & (hf ^ G) >> (uint(cS) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cX
	hg = cX ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(g9))) = hg&cW | hf&cX
	hh = g7 + 1
	if uint32(hh) < uint32(ag+aY) {
		ah = ah + 4
		g7 = hh
		goto bx
	}
	goto bw
N:
	hk = d
	aZ = o
by:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lU = m.G0
	hl = lU - 16
	ai = 0
bz:
	nx = int64(*(*uint32)(unsafe.Add(a, uint32(s+ai))))
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(aZ+t+ai))))
	kg = nx * ny
	cY = base.I32_wrap_i64(int64(uint64(kg*4236238847&4294967295*8380417+kg) >> 32))
	hm = cY - 8380417
	hn = -1
	cZ = hm & (cY ^ hn) >> 31
	*(*int32)(unsafe.Add(a, uint32(hl)+8)) = cZ
	ho = cZ ^ hn
	*(*int32)(unsafe.Add(a, uint32(hl)+12)) = ho
	*(*int32)(unsafe.Add(a, uint32(lT+aZ+ai))) = hm&ho | cY&cZ
	hp = ai + 4
	if hp != 1024 {
		ai = hp
		goto bz
	}
	hq = hk - 1
	if hq != 0 {
		hk = hq
		aZ = aZ + 1024
		goto by
	}
	goto O
P:
	hr = 0
	hs = hr
	c0 = hr
bA:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ht = lW + c0
	lX = m.G0
	H = lX - 16
	c1 = 256
	I = 1
bB:
	c2 = int32(uint32(c1) >> 1)
	if c2 != 0 {
		goto bC
	}
	da = I << 1
bD:
	if da < 256 {
		c1 = c2
		I = da
		goto bB
	}
	db = 0
bE:
	hG = ht + db
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(hG))))
	dc = base.I32_wrap_i64(int64(uint64(ki*8395782&4294967294*8380417+ki*41978) >> 32))
	hH = dc - 8380417
	hI = -1
	dd = hH & (dc ^ hI) >> 31
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dd
	hJ = dd ^ hI
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH&hJ | dc&dd
	hK = db + 4
	if hK != 1024 {
		db = hK
		goto bE
	}
	hL = hs + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(hL) < uint32(lZ) {
		hs = hL
		c0 = c0 + 1024
		goto bA
	}
	goto Q
bC:
	hu = 2
	c3 = 0
	c4 = ht
bF:
	lY = *(*int32)(unsafe.Add(a, uint32(c1&510<<(uint(hu)%32)+23641312+(c3^-1)<<2)))
	aj = c4
	hv = I
bG:
	hw = aj + I<<(uint(hu)%32)
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(aj)))
	c5 = hx + hy
	c6 = 8380417
	hz = c5 - c6
	a0 = -1
	hA = 31
	c7 = hz & (c5 ^ a0) >> (uint(hA) % 32)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c7
	hB = c7 ^ a0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hB
	*(*int32)(unsafe.Add(a, uint32(aj))) = hB&hz | c5&c7
	kh = base.I64_extend_i32_u(hy-hx+c6) * base.I64_extend_i32_u(8380417-lY)
	c8 = base.I32_wrap_i64(int64(uint64(kh*4236238847&4294967295*8380417+kh) >> 32))
	hC = c8 - c6
	c9 = hC & (c8 ^ a0) >> (uint(hA) % 32)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c9
	hD = c9 ^ a0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(hw))) = hD&hC | c8&c9
	hE = hv - 1
	if hE != 0 {
		aj = aj + 4
		hv = hE
		goto bG
	}
	hF = c3 + 1
	if hF != c2 {
		c3 = hF
		c4 = c4 + I<<3
		goto bF
	}
	da = I << 1
	goto bD
R:
	de = aC
	hM = c
	df = P
bH:
	ma = m.G0
	hN = ma - 16
	ak = 0
bI:
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(s+ak))))
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(df+ak))))
	kj = nz * nA
	dg = base.I32_wrap_i64(int64(uint64(kj*4236238847&4294967295*8380417+kj) >> 32))
	hO = dg - 8380417
	hP = -1
	dh = hO & (dg ^ hP) >> 31
	*(*int32)(unsafe.Add(a, uint32(hN)+8)) = dh
	hQ = dh ^ hP
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = hQ
	*(*int32)(unsafe.Add(a, uint32(de+ak))) = hO&hQ | dg&dh
	hR = ak + 4
	if hR != 1024 {
		ak = hR
		goto bI
	}
	hS = 1024
	hT = hM - 1
	if hT != 0 {
		de = de + hS
		hM = hT
		df = df + hS
		goto bH
	}
	hU = c
	a1 = aC
bJ:
	mb = m.G0
	J = mb - 16
	di = 256
	K = 1
bK:
	dj = int32(uint32(di) >> 1)
	if dj != 0 {
		goto bL
	}
	dr = K << 1
bM:
	if dr < 256 {
		di = dj
		K = dr
		goto bK
	}
	ds = 0
bN:
	h7 = a1 + ds
	kl = int64(*(*uint32)(unsafe.Add(a, uint32(h7))))
	dt = base.I32_wrap_i64(int64(uint64(kl*8395782&4294967294*8380417+kl*41978) >> 32))
	h8 = dt - 8380417
	h9 = -1
	du = h8 & (dt ^ h9) >> 31
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = du
	ia = du ^ h9
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ia
	*(*int32)(unsafe.Add(a, uint32(h7))) = h8&ia | dt&du
	ib = ds + 4
	if ib != 1024 {
		ds = ib
		goto bN
	}
	ic = hU - 1
	if ic != 0 {
		hU = ic
		a1 = a1 + 1024
		goto bJ
	}
	goto S
bL:
	hV = 2
	dk = 0
	dl = a1
bO:
	mc = *(*int32)(unsafe.Add(a, uint32(di&510<<(uint(hV)%32)+23641312+(dk^-1)<<2)))
	al = dl
	hW = K
bP:
	hX = al + K<<(uint(hV)%32)
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	dm = hY + hZ
	dn = 8380417
	h0 = dm - dn
	a2 = -1
	h1 = 31
	do = h0 & (dm ^ a2) >> (uint(h1) % 32)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = do
	h2 = do ^ a2
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h2
	*(*int32)(unsafe.Add(a, uint32(al))) = h2&h0 | dm&do
	kk = base.I64_extend_i32_u(hZ-hY+dn) * base.I64_extend_i32_u(8380417-mc)
	dp = base.I32_wrap_i64(int64(uint64(kk*4236238847&4294967295*8380417+kk) >> 32))
	h3 = dp - dn
	dq = h3 & (dp ^ a2) >> (uint(h1) % 32)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = dq
	h4 = dq ^ a2
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h4
	*(*int32)(unsafe.Add(a, uint32(hX))) = h4&h3 | dp&dq
	h5 = hW - 1
	if h5 != 0 {
		al = al + 4
		hW = h5
		goto bP
	}
	h6 = dk + 1
	if h6 != dj {
		dk = h6
		dl = dl + K<<3
		goto bO
	}
	dr = K << 1
	goto bM
T:
	md = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dv = b6
	dw = md
	id = 0
	dx = bv
bQ:
	am = 0
bR:
	me = *(*int32)(unsafe.Add(a, uint32(dw+am)))
	mf = *(*int32)(unsafe.Add(a, uint32(dv+am)))
	dy = me + mf
	ie = dy - 8380417
	ig = -1
	dz = ie & (dy ^ ig) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dz
	ih = dz ^ ig
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ih
	*(*int32)(unsafe.Add(a, uint32(am+dx))) = ih&ie | dz&dy
	ii = am + 4
	if ii != 1024 {
		am = ii
		goto bR
	}
	dA = 1024
	ij = id + 1
	if ij != d {
		dv = dv + dA
		dw = dw + dA
		id = ij
		dx = dx + dA
		goto bQ
	}
	goto U
V:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dB = mh
	dC = mg
	il = 0
	dD = aC
bS:
	an = 0
bT:
	mi = *(*int32)(unsafe.Add(a, uint32(dB+an)))
	mj = *(*int32)(unsafe.Add(a, uint32(an+dD)))
	dE = mi - mj
	im = dE + 8380417
	in = -1
	dF = dE & (im ^ in) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dF
	io = dF ^ in
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = io
	*(*int32)(unsafe.Add(a, uint32(dC+an))) = io&dE | dF&im
	ip = an + 4
	if ip != 1024 {
		an = ip
		goto bT
	}
	dG = 1024
	iq = il + 1
	if iq != ik {
		dB = dB + dG
		dC = dC + dG
		il = iq
		dD = dD + dG
		goto bS
	}
	goto W
X:
	ir = 0
	is = ir
	dI = ir
bU:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dJ = 0
bV:
	it = ml + dI + dJ
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = iu + 127
	iw = int32(uint32(iv) >> 7)
	if j == 261888 {
		goto bW
	}
	if uint32(iv) <= 8285311 {
		goto bX
	}
	ix = 0
bY:
	iy = ix
bZ:
	iz = iu - iy*j<<1
	if 4190208 < iz {
		goto b0
	}
	iA = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(it))) = iA + iz
	iB = dJ + 4
	if iB != 1024 {
		dJ = iB
		goto bV
	}
	iC = is + 1
	iD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(iC) < uint32(iD) {
		is = iC
		dI = dI + 1024
		goto bU
	}
	a3 = iD
	goto Y
bW:
	iy = int32(uint32(iw*1025+2097152)>>22) & 15
	goto bZ
bX:
	ix = int32(uint32(iw*11275+8388608) >> 24)
	goto bY
b0:
	iA = -8380417
	goto b1
Z:
	iE = 0
	dK = bv
	iF = dH
b2:
	dL = 0
	ao = iF
b3:
	a4 = *(*int32)(unsafe.Add(a, uint32(dK+dL)))
	iG = 31
	dM = (4190208 - a4 | a4) >> (uint(iG) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dM
	iH = -1
	iI = dM ^ iH
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iI
	a5 = a4&iI | dM&(8380417-a4)
	dN = (ao - a5 ^ a5 | (a5 ^ ao) ^ ao) >> (uint(iG) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
	iJ = dN ^ iH
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iJ
	dO = iJ&ao | dN&a5
	iK = dL + 4
	if iK != 1024 {
		dL = iK
		ao = dO
		goto b3
	}
	iL = iE + 1
	if iL != d {
		iE = iL
		dK = dK + 1024
		iF = dO
		goto b2
	}
	a6 = dO
	goto aa
ab:
	a8 = 0
	goto ae
i:
	b8 = d + b8
	goto z
af:
	iW = c
	a9 = 0
b4:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mo = m.G0
	iX = mo - 16
	aq = 0
b5:
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(s+aq))))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(a9+R+aq))))
	km = nB * nC
	dY = base.I32_wrap_i64(int64(uint64(km*4236238847&4294967295*8380417+km) >> 32))
	iY = dY - 8380417
	iZ = -1
	dZ = iY & (dY ^ iZ) >> 31
	*(*int32)(unsafe.Add(a, uint32(iX)+8)) = dZ
	i0 = dZ ^ iZ
	*(*int32)(unsafe.Add(a, uint32(iX)+12)) = i0
	*(*int32)(unsafe.Add(a, uint32(mn+a9+aq))) = iY&i0 | dY&dZ
	i1 = aq + 4
	if i1 != 1024 {
		aq = i1
		goto b5
	}
	i2 = iW - 1
	if i2 != 0 {
		iW = i2
		a9 = a9 + 1024
		goto b4
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	i3 = mp
	goto ag
ah:
	jq = 0
	goto an
ak:
	i7 = 2
	d3 = 0
	d4 = i6
b6:
	ms = *(*int32)(unsafe.Add(a, uint32(d1&510<<(uint(i7)%32)+23641312+(d3^-1)<<2)))
	ar = d4
	i8 = N
b7:
	i9 = ar + N<<(uint(i7)%32)
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ar)))
	d5 = ja + jb
	d6 = 8380417
	jc = d5 - d6
	ba = -1
	jd = 31
	d7 = jc & (d5 ^ ba) >> (uint(jd) % 32)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d7
	je = d7 ^ ba
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = je
	*(*int32)(unsafe.Add(a, uint32(ar))) = je&jc | d5&d7
	kn = base.I64_extend_i32_u(jb-ja+d6) * base.I64_extend_i32_u(8380417-ms)
	d8 = base.I32_wrap_i64(int64(uint64(kn*4236238847&4294967295*8380417+kn) >> 32))
	jf = d8 - d6
	d9 = jf & (d8 ^ ba) >> (uint(jd) % 32)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d9
	jg = d9 ^ ba
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = jg
	*(*int32)(unsafe.Add(a, uint32(i9))) = jg&jf | d8&d9
	jh = i8 - 1
	if jh != 0 {
		ar = ar + 4
		i8 = jh
		goto b7
	}
	ji = d3 + 1
	if ji != d2 {
		d3 = ji
		d4 = d4 + N<<3
		goto b6
	}
	ea = N << 1
	goto al
ao:
	jr = 0
	js = jr
	bb = jr
	ee = aC
	ef = bu
b8:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	O = 0
b9:
	mv = *(*int32)(unsafe.Add(a, uint32(mt+bb+O)))
	mw = m.G0
	bc = mw - 16
	mx = *(*int32)(unsafe.Add(a, uint32(mu+bb+O)))
	my = *(*int32)(unsafe.Add(a, uint32(ee+O)))
	bd = mx - my
	jt = 31
	eg = bd & (-8380418 - bd) >> (uint(jt) % 32)
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eg
	eh = -1
	ju = eg ^ eh
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ju
	jv = 8380417
	ei = ju&bd | eg&(bd+jv)
	ej = ei + mv
	jw = ej - jv
	ek = jw & (ej ^ eh) >> (uint(jt) % 32)
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ek
	jx = ek ^ eh
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = jx
	jy = 127
	jz = jx&jw | ej&ek + jy
	jA = 7
	jB = int32(uint32(jz) >> (uint(jA) % 32))
	jC = 1025
	jD = 2097152
	jE = 22
	jF = 15
	if j == 261888 {
		jJ = base.B2i32(int32(uint32(jB*jC+jD)>>(uint(jE)%32))&jF != int32(uint32(int32(uint32(ei+jy)>>(uint(jA)%32))*jC+jD)>>(uint(jE)%32))&jF)
		goto ca
	}
	if uint32(jz) <= 8285311 {
		goto cb
	}
	jG = 0
cc:
	jH = ei + 127
	if uint32(jH) <= 8285311 {
		goto cd
	}
	jI = 0
ce:
	jJ = base.B2i32(jG != jI)
ca:
	*(*int32)(unsafe.Add(a, uint32(ef+O))) = jJ
	jK = O + 4
	if jK != 1024 {
		O = jK
		goto b9
	}
	el = 1024
	jL = js + 1
	if jL != c {
		js = jL
		bb = bb + el
		ee = ee + el
		ef = ef + el
		goto b8
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	em = mz
	goto ap
cb:
	jG = int32(uint32(jB*11275+8388608) >> 24)
	goto cc
cd:
	jI = int32(uint32(int32(uint32(jH)>>7)*11275+8388608) >> 24)
	goto ce
aq:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	en = mA
	jM = 0
	jN = be
cf:
	eo = 0
	as = jN
cg:
	bf = *(*int32)(unsafe.Add(a, uint32(en+eo)))
	jO = 31
	ep = (4190208 - bf | bf) >> (uint(jO) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep
	jP = -1
	jQ = ep ^ jP
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jQ
	bg = bf&jQ | ep&(8380417-bf)
	eq = (as - bg ^ bg | (bg ^ as) ^ as) >> (uint(jO) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eq
	jR = eq ^ jP
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jR
	er = jR&as | eq&bg
	jS = eo + 4
	if jS != 1024 {
		eo = jS
		as = er
		goto cg
	}
	jT = jM + 1
	if jT != em {
		en = en + 1024
		jM = jT
		jN = er
		goto cf
	}
	bh = er
	goto ar
as:
	jU = be
	jV = 0
	es = r + (c*(bs|b7+5120) + d*3072)
ch:
	jW = jU
	et = 0
ci:
	bi = es + et
	mB = *(*int32)(unsafe.Add(a, uint32(bi+1036)))
	mC = *(*int32)(unsafe.Add(a, uint32(bi+1032)))
	mD = *(*int32)(unsafe.Add(a, uint32(bi+1028)))
	jX = 1024
	mE = *(*int32)(unsafe.Add(a, uint32(bi+jX)))
	eu = mB + (mC + (mD + (mE + jW)))
	jY = et + 16
	if jY != jX {
		jW = eu
		et = jY
		goto ci
	}
	jZ = jV + 1
	if jZ != c {
		jU = eu
		jV = jZ
		es = es + 1024
		goto ch
	}
	bj = eu
	goto at
au:
	ew = -1
	goto av
e:
	m5 = Fn15880(m, h)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	Fn15844(m, l8, m7)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	eC = bk
	goto j
aw:
	if mG == 524288 {
		goto cj
	}
	j0 = 11372
ck:
	ex = 0
	j1 = bk
cl:
	mP = *(*int32)(unsafe.Add(a, uint32(p)))
	mQ = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, mP+ex, h)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if mQ == 0 {
		goto e
	}
	j2 = j1 + 1
	mS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(j2) < uint32(mS) {
		ex = ex + 1024
		j1 = j2
		goto cl
	}
	goto ax
cj:
	j0 = 11371
	goto ck
ay:
	mW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	base.MemoryFill(m, mW, int32(0), ez)
	goto az
aA:
	j4 = 0
	eA = mT
	j5 = j4
	eB = j4
cm:
	bl = eA
	bm = j5
	bn = 0
cn:
	mX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if mX != 0 {
		goto co
	}
	bo = bm
cp:
	mZ = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if mZ != 0 {
		goto cq
	}
	bp = bo
cr:
	j7 = bn + 2
	if j7 != 256 {
		bl = bl + 8
		bm = bp
		bn = j7
		goto cn
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*uint8)(unsafe.Add(a, uint32(m2+j3+eB))) = uint8(bp)
	j8 = eB + 1
	if j8 != ey {
		eA = eA + 1024
		j5 = bp
		eB = j8
		goto cm
	}
	goto aB
co:
	mY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*uint8)(unsafe.Add(a, uint32(mY+bm))) = uint8(bn)
	bo = bm + 1
	goto cp
cq:
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j6 = 1
	m1 = bn + j6
	*(*uint8)(unsafe.Add(a, uint32(m0+bo))) = uint8(m1)
	bp = bo + j6
	goto cr
}
func Fn20498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aq = Fn27955(m, G)
	a = m.M
	H = aq & 1073741823
	k = H + 1
	l = (H + 60) & 2147483640
c:
	ar = Fn19876(m, l0, base.I64_extend_i32_u(l))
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
	ax = Fn27955(m, N)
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
	aE = Fn20513(m, l0, W, X)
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
	aO = Fn20498(m, l0, h, ac, ac)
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
	aQ = Fn20498(m, l0, ae, af, af)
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
	am = Fn27955(m, z)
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
	an = Fn20674(m, B)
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
	aB = Fn20512(m, l0, W, l2)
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
	aI = Fn20669(m, l0, b, aH)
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
	aK = Fn20498(m, l0, h, 1, c+12)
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
	aM = Fn20498(m, l0, ab, 1, c+12)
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
func Fn20512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn19876(m, l0, 68)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = Fn20513(m, l0, D, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = Fn20622(m, l0, G, l2)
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
	N = Fn20513(m, l0, L, l2)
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
	S = Fn20513(m, l0, R, l2)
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
	aa = Fn20668(m, l0, Z)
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
	Fn20320(m, l0, b, 1)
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
	J = Fn20498(m, l0, k, l2, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
	goto e
f:
	P = Fn20498(m, l0, n, l2, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
	goto g
h:
	V = Fn20498(m, l0, q, l2, 0)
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
	h = Fn20669(m, l0, 0, g)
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 14110
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14111
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	ag = Fn20504(m, d+4, b)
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
func Fn20513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn19876(m, l0, base.I64_extend_i32_s(p))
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
	I = *(*int32)(unsafe.Add(a, _consts[116]))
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
	d = Fn20498(m, l0, h, l2, 0)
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
	V = Fn27955(m, u)
	a = m.M
	v = V + 1
	D = base.I64_extend_i32_u(v)
	if l0 != 0 {
		goto n
	}
	Y = Fn19863(m, D)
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
	T = Fn20498(m, l0, n, l2, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = T
	goto s
n:
	W = Fn19876(m, l0, D)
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
func Fn20622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn19876(m, l0, base.I64_extend_i32_u(an*48|8))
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
	a6 = Fn27955(m, j)
	a = m.M
	v = a6 + 1
	aj = base.I64_extend_i32_u(v)
	if l0 != 0 {
		goto s
	}
	a9 = Fn19863(m, aj)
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
	bb = Fn27955(m, w)
	a = m.M
	x = bb + 1
	ak = base.I64_extend_i32_u(x)
	if l0 != 0 {
		goto w
	}
	be = Fn19863(m, ak)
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
	bg = Fn27955(m, z)
	a = m.M
	A = bg + 1
	al = base.I64_extend_i32_u(A)
	if l0 != 0 {
		goto A
	}
	bj = Fn19863(m, al)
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
	bB = Fn20498(m, l0, H, l2, 0)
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
	au = *(*int32)(unsafe.Add(a, _consts[117]))
	if au != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Q = Fn20512(m, l0, base.I32_wrap_i64(ai), l2)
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
	as = Fn19876(m, l0, 16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
	goto N
M:
	av = *(*int32)(unsafe.Add(a, _consts[119]))
	O = m.T0[av].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(ax) <= 15 {
		goto P
	}
Q:
	ae = *(*int64)(unsafe.Add(a, _consts[121]))
	if ae <= 0 {
		goto d
	}
	af = base.I64_extend_i32_s(O)
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	if ae-af <= ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
d:
	ay = *(*int32)(unsafe.Add(a, _consts[118]))
	i = m.T0[ay].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[122]))
	r = aB + aD
	*(*int32)(unsafe.Add(a, _consts[122])) = r
	aE = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(aE) < uint32(r) {
		goto S
	}
T:
	aF = 25702052
	aG = *(*int32)(unsafe.Add(a, _consts[125]))
	s = aG + 1
	*(*int32)(unsafe.Add(a, _consts[125])) = s
	aH = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(s) <= uint32(aH) {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = s
	c = i
	goto j
P:
	*(*int32)(unsafe.Add(a, _consts[120])) = 16
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[123])) = 1
	ah = *(*int64)(unsafe.Add(a, _consts[127]))
	if ah == 0 {
		goto d
	}
	if ag < ah-af {
		goto d
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[124])) = r
	goto T
k:
	aT = *(*int32)(unsafe.Add(a, _consts[117]))
	if aT != 0 {
		goto U
	}
V:
	a1 = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn19856(m, l0, c)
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
	aU = *(*int32)(unsafe.Add(a, _consts[116]))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 25702016
	aY = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = aY - aV
	aZ = 25702052
	a0 = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = a0 - 1
	goto V
r:
	e = j
	goto c
s:
	a7 = Fn19876(m, l0, aj)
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
	bc = Fn19876(m, l0, ak)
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
	bh = Fn19876(m, l0, al)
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
	bm = Fn27955(m, D)
	a = m.M
	E = bm + 1
	am = base.I64_extend_i32_u(E)
	if l0 != 0 {
		goto W
	}
	bp = Fn19863(m, am)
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
	bn = Fn19876(m, l0, am)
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
	bs = Fn20513(m, l0, br, l2)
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
	bz = Fn20672(m, l0, H)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	I = bz
	goto i
}
func Fn20667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	L = Fn19876(m, b3, 24)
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
	b7 = Fn20656(m, l0, l1)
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
	c = Fn20567(m, dK, t, 1)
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
	ci = Fn27948(m, cg, ch)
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
	cl = Fn20060(m, b, 76, aO, N, aO)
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
	cr = Fn20060(m, b, 15, ao, ao, ao)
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
	Fn20536(m, l0, 0, 8958604, x+-48)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto L
M:
	cA = Fn20060(m, b, 10, aR, aQ, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto N
O:
	cE = Fn20060(m, b, 117, l2, aT, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto P
Q:
	aV = 25702520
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
	cS = *(*int32)(unsafe.Add(a, _consts[117]))
	if cS != 0 {
		goto aR
	}
aS:
	c0 = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn19856(m, i, j)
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
	cT = *(*int32)(unsafe.Add(a, _consts[116]))
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 25702016
	cX = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = cX - cU
	cY = 25702052
	cZ = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = cZ - 1
	goto aS
q:
	da = *(*int32)(unsafe.Add(a, _consts[117]))
	if da != 0 {
		goto aT
	}
aU:
	di = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn19856(m, k, d)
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
	db = *(*int32)(unsafe.Add(a, _consts[116]))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = 25702016
	df = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = df - dc
	dg = 25702052
	dh = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = dh - 1
	goto aU
aK:
	Fn20064(m, aZ, -18, d)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto k
aL:
	Fn20051(m, b, ar-20, d, -18)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto k
aM:
	as = 0
	dy = Fn20060(m, b, 15, as, as, as)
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
	dH = Fn20060(m, b, 120, l2, t, 0)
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
	a7 = 9294941
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	Fn20536(m, l0, 1, 8958585, e)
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
	dR = Fn20656(m, l0, l1)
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
	au = Fn20512(m, Y, u, 0)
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
	*(*int32)(unsafe.Add(a, _consts[129])) = Z
	if Z != 0 {
		goto o
	}
	be = 25702520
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
	bk = Fn20086(m, l0, E)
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
	eB = Fn20086(m, l0, ay)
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
	a7 = 9355702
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
	dW = Fn20060(m, b, 79, 10000, V, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ba = dW
	goto a2
a3:
	d2 = Fn20429(m, l0, au, x+-28)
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
	Fn20320(m, av, au, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = d6
	goto a6
A:
	ee = *(*int32)(unsafe.Add(a, _consts[117]))
	if ee != 0 {
		goto bm
	}
bn:
	em = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn19856(m, l, n)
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
	ef = *(*int32)(unsafe.Add(a, _consts[116]))
	eg = m.T0[ef].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = 25702016
	ej = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ej - eg
	ek = 25702052
	el = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = el - 1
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
	eX = Fn20414(m, eW, 0)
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
	eZ = Fn20086(m, l0, eY)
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
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 14044
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 14045
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0
	e4 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(e4)
	if aE == 0 {
		H = G
		goto p
	}
	e5 = Fn20461(m, x+-28, aE)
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
	Fn20064(m, bF, fa, fb)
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
	Fn20064(m, bI, fg, fh)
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
	Fn20479(m, l0, aE, r)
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
	fn = Fn20060(m, b, 99, r, 1, v)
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
	Fn20051(m, b, fs+bK*20, x+-29, 1)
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
	fw = Fn20049(m, b, 140, l2, v, r, 1)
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
	fM = *(*int32)(unsafe.Add(a, _consts[117]))
	if fM != 0 {
		goto bA
	}
bB:
	fU = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn19856(m, o, c)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto c
bA:
	fN = *(*int32)(unsafe.Add(a, _consts[116]))
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = 25702016
	fR = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = fR - fO
	fS = 25702052
	fT = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = fT - 1
	goto bB
aB:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bQ = fX - 1
	goto aC
aD:
	Fn20051(m, b, ag, c, -9)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto c
aE:
	bR = 0
	f2 = Fn20060(m, b, 138, l2, bR, bR)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto aF
aG:
	bS = 25702520
	goto aH
aI:
	f9 = Fn20060(m, b, 69, bU, bT, 1)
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
	gk = *(*int32)(unsafe.Add(a, _consts[117]))
	if gk != 0 {
		goto bD
	}
bE:
	gt = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn19856(m, p, c)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto b
bD:
	gl = *(*int32)(unsafe.Add(a, _consts[116]))
	gm = m.T0[gl].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = 25702016
	gq = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = gq - gm
	gr = 25702052
	gs = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = gs - 1
	goto bE
}
func Fn20668(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn19863(m, v)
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
	y = Fn19876(m, l0, v)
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
	D = Fn20512(m, l0, C, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+p))) = D
	q = 16
	F = *(*int32)(unsafe.Add(a, uint32(f+q)))
	G = Fn20513(m, l0, F, 0)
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
	I = Fn27955(m, i)
	a = m.M
	j = I + 1
	w = base.I64_extend_i32_u(j)
	if l0 != 0 {
		goto k
	}
	L = Fn19863(m, w)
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
	J = Fn19876(m, l0, w)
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
func Fn20669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[117]))
	if N != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[118]))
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
	ae = Fn27955(m, l)
	a = m.M
	n = ae + 1
	I = base.I64_extend_i32_u(n)
	if l0 != 0 {
		goto j
	}
	ah = Fn19863(m, I)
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
	aj = Fn27955(m, p)
	a = m.M
	q = aj + 1
	J = base.I64_extend_i32_u(q)
	if l0 != 0 {
		goto n
	}
	am = Fn19863(m, J)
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
	as = Fn20513(m, l0, ar, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	au = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	av = Fn20513(m, l0, au, 0)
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
	K = Fn19876(m, l0, 100)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		j = K
		goto i
	}
a:
	return 0
h:
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	s = m.T0[O].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(Q) <= 99 {
		goto x
	}
y:
	E = *(*int64)(unsafe.Add(a, _consts[121]))
	if E <= 0 {
		goto c
	}
	F = base.I64_extend_i32_s(s)
	G = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	if E-F <= G {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
c:
	R = *(*int32)(unsafe.Add(a, _consts[118]))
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
	T = *(*int32)(unsafe.Add(a, _consts[116]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[122]))
	h = U + W
	*(*int32)(unsafe.Add(a, _consts[122])) = h
	X = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(X) < uint32(h) {
		goto A
	}
B:
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	i = Z + 1
	*(*int32)(unsafe.Add(a, _consts[125])) = i
	aa = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(i) <= uint32(aa) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = i
	b = e
	goto d
x:
	*(*int32)(unsafe.Add(a, _consts[120])) = 100
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[123])) = 1
	H = *(*int64)(unsafe.Add(a, _consts[127]))
	if H == 0 {
		goto c
	}
	if G < H-F {
		goto c
	}
	d = c
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[124])) = h
	goto B
j:
	af = Fn19876(m, l0, I)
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
	ak = Fn19876(m, l0, J)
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
	ao = Fn20498(m, l0, v, w, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = ao
	goto s
t:
	z = 0
	aD = Fn20498(m, l0, y, z, z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = aD
	goto u
v:
	C = 0
	aF = Fn20498(m, l0, B, C, C)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	D = aF
	goto w
}
func Fn20852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, dH, b, dI, c, ae, b3, b4, dJ, dK, dL, dM, f, af, b5, b6 int32
	var dN, dO, dP, dQ, ag, ah, b7, b8, dR, dS, dT, dU, y, z, a7, dV int32
	var dW, b9, ai, dX, dY, dZ, d0, aj, ca, cb, d1, d2, d3, d4, g, A int32
	var a8, d5, d6, cc, ak, d7, d8, d9, ea, B, a9, eb, ec, cd, al, ed int32
	var ee, ef, eg, o, j, ap, ce, aq, cf, ba, eh, ei, bb, ej, ek, bc int32
	var cg, bd, el, em, C, en, ch, eo, l, ep, ci, cj, eq, k, er, ar int32
	var es, ck, et, eu, ev, be, ew, ex, cl, bf, bg, bh, cm, ey, ez, bi int32
	var as, eA, eB, eC, cn, bj, at, eD, au, co, eE, eF, eG, eH, av, cp int32
	var eI, bk, aw, eJ, ax, cq, eK, eL, eM, eN, eO, eP, eQ, cr, bl, bm int32
	var cs, ay, bn, ct, eR, eS, cu, cv, bo, bp, cw, az, bq, cx, eT, eU int32
	var cy, cz, br, eV, bs, cA, n, eW, bt, eX, bu, eY, cB, eZ, e0, e1 int32
	var p, cC, e2, cD, e3, e4, e5, e6, cE, e7, e8, cF, e9, cG, cH, cI int32
	var U, am, fa, fb, fc, cJ, cK, bv, cL, cM, fd, cN, cO, fe, ff, fg int32
	var cP, aA, cQ, aB, cR, cS, bw, D, cT, fh, aC, aD, bx, cU, aE, fi int32
	var by, aF, fj, aG, cV, fk, fl, fm, fn, fo, fp, q, cW, aH, cX, fq int32
	var bz, V, E, aI, aJ, bA, cY, aK, fr, bB, aL, fs, an, cZ, ft, fu int32
	var fv, fw, fx, F, W, c0, aM, c1, fy, bC, G, r, c2, fz, aN, aO int32
	var bD, c3, aP, fA, bE, aQ, fB, ao, c4, fC, fD, fE, fF, fG, s, H int32
	var c5, c6, fH, c7, bF, c8, I, c9, da, db, dc, fI, aR, dd, aS, de int32
	var df, bG, X, aT, aU, bH, dg, aV, fJ, bI, aW, fK, aX, dh, fL, fM int32
	var fN, fO, fP, fQ, J, di, fR, dj, fS, bJ, bK, dk, dl, fT, fU, aY int32
	var Y, bL, dm, dn, do, aZ, bM, bN, bO, fV, a0, fW, bP, a1, fX, Z int32
	var dp, fY, dq, dr, bQ, bR, bS, bT, bU, ds, a2, a3, bV, dt, a4, fZ int32
	var bW, a5, f0, aa, du, f1, dv, f2, f3, f4, f5, dw, bX, dx, bY, dy int32
	var dz, dA, dB, t, K, u, L, N, O, P, f6, f7, v, w, ab, x int32
	var d, a6, f8, f9, ga, gb, gc, gd, ge, gf, dC, bZ, gg, ac, gh, gi int32
	var dD, h, dE, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, Q int32
	var ad, gB, gC, R, gD, gE, e, gF, gG, S, dF, dG, T, gH int64
	var b0, b1, b2 float64
	_, _, _, _, _, _, _, _, _, _ = d0, ea, eg, ew, eO, eZ, e4, e7, gv, gx
	i = 0
	ad = 0
	dH = m.G0
	b = dH - 336
	m.G0 = b
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae == i {
		f = i
		goto t
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+16)))
	b4 = 514
	if b3&b4 != b4 {
		goto F
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	if dJ != 1 {
		goto F
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	f = dK
t:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if af == 0 {
		ag = i
		goto u
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	b6 = 514
	if b5&b6 != b6 {
		goto G
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(af)+18)))
	if dN != 1 {
		goto G
	}
	dO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = dO
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ah == 0 {
		y = i
		goto v
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+16)))
	b8 = 514
	if b7&b8 != b8 {
		goto H
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+18)))
	if dR != 1 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	y = dS
v:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	if a7&36 != 0 {
		goto O
	}
	if a7&8 != 0 {
		goto P
	}
	if a7&18 == 0 {
		R = ad
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if dV == 0 {
		R = ad
		goto e
	}
	dW = m.G0
	b9 = 16
	ai = dW - b9
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	d0 = Fn20042(m, dX, ai+8, dY, dZ)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	m.G0 = ai + b9
	R = gC
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aj == 0 {
		g = i
		goto w
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+16)))
	cb = 514
	if ca&cb != cb {
		goto I
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+18)))
	if d1 != 1 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	g = d2
w:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	if a8&36 != 0 {
		goto Q
	}
	if a8&8 != 0 {
		goto R
	}
	if a8&18 == 0 {
		e = ad
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if d5 == 0 {
		e = ad
		goto f
	}
	d6 = m.G0
	cc = 16
	ak = d6 - cc
	m.G0 = ak
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	ea = Fn20042(m, d7, ak+8, d8, d9)
	a = m.M
	gE = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	m.G0 = ak + cc
	e = gE
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	if a9&36 != 0 {
		goto S
	}
	if a9&8 != 0 {
		goto T
	}
	if a9&18 == 0 {
		S = ad
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eb == 0 {
		S = ad
		goto g
	}
	ec = m.G0
	cd = 16
	al = ec - cd
	m.G0 = al
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	eg = Fn20042(m, ed, al+8, ee, ef)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(al)+8))
	m.G0 = al + cd
	S = gG
g:
	if f == 0 {
		Q = b
		goto h
	}
	if y == 0 {
		Q = b
		goto h
	}
	if g == 0 {
		Q = b
		goto h
	}
	o = base.I32_wrap_i64(R)
	if o < 0 {
		Q = b
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+364))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ap <= 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap != 1 {
		goto U
	}
	cg = i
V:
	bd = *(*int32)(unsafe.Add(a, uint32(ce+cg<<4)+4))
	if bd == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	em = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
x:
	C = Fn20055(m, c, y, ag)
	a = m.M
	if C == 0 {
		Q = b
		goto h
	}
	en = int32(*(*int16)(unsafe.Add(a, uint32(C)+34)))
	if en <= o {
		Q = b
		goto h
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = ch
	eo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int32)(unsafe.Add(a, uint32(eo+o*12)))
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dF
	ep = int32(*(*int16)(unsafe.Add(a, uint32(C)+32)))
	if o == ep {
		goto W
	}
	ci = o
X:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = Fn20853(m, b+28, ag, c, f, base.I32_wrap_i64(S))
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14146
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 312
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	if cj != 0 {
		v = l0
		w = cj
		ab = l2
		x = b
		d = c
		a6 = j
		goto y
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if k != 0 {
		goto Y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cD != 0 {
		goto Z
	}
	cF = Fn20856(m, b+28)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if cF != 0 {
		v = l0
		w = cF
		ab = l2
		x = b
		d = c
		a6 = j
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+28))
	if cH != 0 {
		goto aa
	}
	c7 = l0
	bF = cG
	c8 = l2
	I = b
	c9 = c
	dG = e
	da = f
	db = g
	dc = j
ab:
	fI = *(*int32)(unsafe.Add(a, uint32(I)+152))
	if C == fI {
		goto ac
	}
	dj = bF
ad:
	Fn20857(m, I, dj)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	t = c7
	K = c8
	u = I
	L = c9
	T = dG
	N = da
	O = db
	P = dc
i:
	f6 = Fn20858(m, t, u+312, N, O, base.I32_wrap_i64(T))
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	v = t
	w = f6
	ab = K
	x = u
	d = L
	a6 = P
y:
	switch w {
	case 0:
		goto r
	case 1:
		goto ae
	default:
	}
af:
	ga = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if ga != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = w
	ge = *(*int32)(unsafe.Add(a, uint32(v)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+16)))
	if gf&1 == 0 {
		goto r
	}
	switch w - 100 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if w == 516 {
		ac = 9086583
		goto l
	}
	dC = 8589549
	bZ = w & 255
	if 28 < uint32(bZ) {
		ac = dC
		goto l
	}
	if int32(1)<<(uint(bZ)%32)&21037060 != 0 {
		ac = dC
		goto l
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[130])))
	ac = gg
l:
	Fn19995(m, v, ac, -1, 1, 0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
r:
	Fn20860(m, x+28)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)+312))
	if dD != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = a6
	Q = x
h:
	m.G0 = Q + 336
	return
F:
	if b3&1 != 0 {
		f = 0
		goto t
	}
	dL = Fn19870(m, ae, 1)
	a = m.M
	dM = m.ExcPending
	if dM == 0 {
		f = dL
		goto t
	}
a:
	return
G:
	if b5&1 != 0 {
		ag = i
		goto u
	}
	dP = Fn19870(m, af, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ag = dP
	goto u
H:
	if b7&1 != 0 {
		y = i
		goto v
	}
	dT = Fn19870(m, ah, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	y = dT
	goto v
O:
	gB = *(*int64)(unsafe.Add(a, uint32(z)))
	R = gB
	goto e
P:
	b0 = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(b0, float64(-9.223372036854775e+18)) != 0 {
		goto al
	}
	if base.F64_gt(b0, float64(9.223372036854775e+18)) != 0 {
		goto am
	}
	R = base.I64_trunc_sat_f64_s(b0)
	goto e
al:
	R = int64(-9223372036854775807 - 1)
	goto e
am:
	R = 9223372036854775807
	goto e
I:
	if ca&1 != 0 {
		g = i
		goto w
	}
	d3 = Fn19870(m, aj, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	g = d3
	goto w
Q:
	gD = *(*int64)(unsafe.Add(a, uint32(A)))
	e = gD
	goto f
R:
	b1 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(b1, float64(-9.223372036854775e+18)) != 0 {
		goto an
	}
	if base.F64_gt(b1, float64(9.223372036854775e+18)) != 0 {
		goto ao
	}
	e = base.I64_trunc_sat_f64_s(b1)
	goto f
an:
	e = int64(-9223372036854775807 - 1)
	goto f
ao:
	e = 9223372036854775807
	goto f
S:
	gF = *(*int64)(unsafe.Add(a, uint32(B)))
	S = gF
	goto g
T:
	b2 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(b2, float64(-9.223372036854775e+18)) != 0 {
		goto ap
	}
	if base.F64_gt(b2, float64(9.223372036854775e+18)) != 0 {
		goto aq
	}
	S = base.I64_trunc_sat_f64_s(b2)
	goto g
ap:
	S = int64(-9223372036854775807 - 1)
	goto g
aq:
	S = 9223372036854775807
	goto g
U:
	aq = ce + 20
	cf = i
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(aq-16)))
	if ba != 0 {
		goto as
	}
at:
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bb != 0 {
		goto au
	}
av:
	bc = cf + 2
	if ap&2147483646 != bc {
		aq = aq + 32
		cf = bc
		goto ar
	}
	if ap&1 == 0 {
		goto x
	}
	cg = bc
	goto V
as:
	eh = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ei
	goto at
au:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ek
	goto av
W:
	ci = -1
	goto X
z:
	dk = *(*int32)(unsafe.Add(a, uint32(bJ)+48))
	if dk == 0 {
		t = l0
		K = l2
		u = b
		L = c
		T = e
		N = f
		O = g
		P = j
		goto i
	}
	dl = b + 308
	fT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+316))
	aY = fT
	Y = dk
	bL = fU
aw:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if 0 < dm {
		goto ax
	}
	dz = aY
	dA = bL
ay:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dB != 0 {
		aY = dz
		Y = dB
		bL = dA
		goto aw
	}
	t = l0
	K = l2
	u = b
	L = c
	T = e
	N = f
	O = g
	P = j
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k
	bJ = k
	bK = i
	goto z
Y:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	switch er {
	case 0:
	default:
		t = l0
		K = l2
		u = b
		L = c
		T = e
		N = f
		O = g
		P = j
		goto i
	case 2:
		goto az
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if cl == 0 {
		goto J
	}
	bf = cl
	bg = y
aA:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if bh == cm {
		goto aB
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[131]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[131]))))
	if eB != eC {
		goto J
	}
aC:
	cn = 1
	bf = bf + cn
	bg = bg + cn
	goto aA
az:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+44))
	es = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = es & -2097153
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	Fn20516(m, b+28, ar, ck)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ev != 0 {
		goto aD
	}
	be = eu
aE:
	if be != 0 {
		v = l0
		w = be
		ab = l2
		x = b
		d = c
		a6 = j
		goto y
	}
	ew = Fn20504(m, b, ar)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	t = l0
	K = l2
	u = b
	L = c
	T = e
	N = f
	O = g
	P = j
	goto i
aD:
	be = 7
	goto aE
m:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if 0 <= eH {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if av == 0 {
		goto A
	}
	cp = k + 32
	eI = *(*int32)(unsafe.Add(a, uint32(av)))
	if cp == eI {
		goto aF
	}
	bk = av
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if aw == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eJ != cp {
		bk = aw
		goto aG
	}
	ax = aw
	cq = bk + 12
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ax
	eM = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eM + 1
A:
	eN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eO = Fn20521(m, b, eN)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cr = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if cr != 0 {
		goto aI
	}
aJ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cv != 0 {
		goto aK
	}
aL:
	cz = 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(br)+34)))
	if eV <= 0 {
		bJ = br
		bK = cz
		goto z
	}
	bs = 8
	cA = 0
	n = br
aM:
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(eW+bs))))
	if bt == 0 {
		p = n
		goto n
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	if eX != 0 {
		p = n
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if bu == 0 {
		p = n
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if eY < bt {
		p = n
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bu+bt<<4-8)))
	if cB == 0 {
		p = n
		goto n
	}
	eZ = Fn20461(m, b, cB)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	p = e1
n:
	cC = cA + 1
	e2 = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if cC < e2 {
		bs = bs + 12
		cA = cC
		n = p
		goto aM
	}
	bJ = p
	bK = cz
	goto z
K:
	eE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(co))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	eG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eG + 1
	goto m
aN:
	bj = as
aO:
	at = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if at == 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(at)))
	if eD != bi {
		bj = at
		goto aO
	}
	au = at
	co = bj + 12
	goto K
aB:
	if bh != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k
	ey = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if ey <= o {
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ez+o*12)))
	if bi == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if as == 0 {
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(as)))
	if eA != bi {
		goto aN
	}
	au = as
	co = b + 308
	goto K
aF:
	ax = av
	cq = b + 308
	goto aH
aI:
	bl = cr
aP:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	if bm == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cs <= 0 {
		goto o
	}
	ay = cs
	bn = bm + 8
aQ:
	ct = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ct != 0 {
		goto aR
	}
	if ay < 2 {
		goto o
	}
aS:
	ay = ay - 1
	bn = bn + 16
	goto aQ
o:
	cu = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if cu != 0 {
		bl = cu
		goto aP
	}
	goto aJ
aR:
	eR = Fn20461(m, b, ct)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto o
	}
	if 1 < ay {
		goto aS
	}
	goto o
aK:
	bo = cv
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+40))
	if bp == 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cw <= 0 {
		goto p
	}
	az = cw
	bq = bp + 8
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cx != 0 {
		goto aV
	}
	if az < 2 {
		goto p
	}
aW:
	az = az - 1
	bq = bq + 16
	goto aU
p:
	cy = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if cy != 0 {
		bo = cy
		goto aT
	}
	goto aL
aV:
	eT = Fn20461(m, b, cx)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto p
	}
	if 1 < az {
		goto aW
	}
	goto p
Z:
	e3 = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	e4 = Fn20521(m, b, e3)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cE = *(*int32)(unsafe.Add(a, uint32(e6)+36))
	if cE == 0 {
		t = l0
		K = l2
		u = b
		L = c
		T = e
		N = f
		O = g
		P = j
		goto i
	}
	e7 = Fn20461(m, b, cE)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	t = l0
	K = l2
	u = b
	L = c
	T = e
	N = f
	O = g
	P = j
	goto i
aa:
	cI = b + 308
	U = cH
aX:
	am = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if am == 0 {
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(am)+23)))
	if fb&1 != 0 {
		goto aY
	}
	cO = am + 52
aZ:
	fe = *(*int32)(unsafe.Add(a, uint32(cO)))
	ff = Fn20045(m, b+28, 0, fa, fe)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff != C {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if cP != 0 {
		goto a0
	}
a1:
	aH = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if aH == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cX <= 0 {
		goto B
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bz = 0
	V = cX
	E = fq
a2:
	if l == 0 {
		F = V
		W = E
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4+bz<<2)))
	if aI == 0 {
		F = V
		W = E
		goto j
	}
	aJ = 0
a3:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+aI))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+l))))
	if bA == cY {
		goto a4
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[131]))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[131]))))
	if fw != fx {
		F = V
		W = E
		goto j
	}
a5:
	aJ = aJ + 1
	goto a3
a6:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+284))
	c7 = l0
	bF = fH
	c8 = l2
	I = b
	c9 = c
	dG = e
	da = f
	db = g
	dc = j
	goto ab
q:
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if c6 != 0 {
		U = c6
		goto aX
	}
	goto a6
aY:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(am)+52))
	if cK == 0 {
		goto a7
	}
	bv = cJ + 12
	cL = -1
a8:
	cM = cL + 1
	fd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fd != cK {
		bv = bv + 16
		cL = cM
		goto a8
	}
	cN = cM
a9:
	cO = cJ + cN<<4
	goto aZ
a7:
	cN = -32768
	goto a9
a0:
	aA = b + 312
	cQ = 0
	aB = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if aB == cQ {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cR <= 0 {
		goto C
	}
	cS = b + 308
	bw = cQ
	D = cR
ba:
	if l == 0 {
		q = D
		goto b
	}
	cT = aB + 8 + bw<<4
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(cT)+9)))
	if fh&3 != 0 {
		q = D
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if aC == 0 {
		q = D
		goto b
	}
	aD = 0
bb:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD+aC))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aD+l))))
	if bx == cU {
		goto bc
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[131]))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[131]))))
	if fo != fp {
		q = D
		goto b
	}
bd:
	aD = aD + 1
	goto bb
C:
	goto a1
b:
	cW = bw + 1
	if cW < q {
		bw = cW
		D = q
		goto ba
	}
	goto C
bc:
	if bx != 0 {
		goto bd
	}
	aE = *(*int32)(unsafe.Add(a, uint32(cS)))
	if aE == 0 {
		q = D
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aC != fi {
		goto be
	}
	aG = aE
	cV = cS
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fl + 1
	fm = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(aA))) = aG
	fn = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = fn
	goto b
be:
	by = aE
bg:
	aF = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if aF == 0 {
		q = D
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if fj != aC {
		by = aF
		goto bg
	}
	aG = aF
	cV = by + 12
	goto bf
B:
	aM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aM == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if c1 <= 0 {
		goto q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bC = 0
	G = c1
	r = fy
bh:
	if l == 0 {
		s = G
		H = r
		goto c
	}
	c2 = aM + 8 + bC<<4
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+9)))
	if fz&3 != 0 {
		s = G
		H = r
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if aN == 0 {
		s = G
		H = r
		goto c
	}
	aO = 0
bi:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aN))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+l))))
	if bD == c3 {
		goto bj
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[131]))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[131]))))
	if fF != fG {
		s = G
		H = r
		goto c
	}
bk:
	aO = aO + 1
	goto bi
j:
	c0 = bz + 1
	if c0 < F {
		bz = c0
		V = F
		E = W
		goto a2
	}
	goto B
a4:
	if bA != 0 {
		goto a5
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if aK == 0 {
		F = V
		W = E
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aI != fr {
		goto bl
	}
	an = aK
	cZ = cI
bm:
	ft = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = E
	fu = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = an
	fv = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = fv
	W = an
	goto j
bl:
	bB = aK
bn:
	aL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if aL == 0 {
		F = V
		W = E
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fs != aI {
		bB = aL
		goto bn
	}
	an = aL
	cZ = bB + 12
	goto bm
c:
	c5 = bC + 1
	if c5 < s {
		bC = c5
		G = s
		r = H
		goto bh
	}
	goto q
bj:
	if bD != 0 {
		goto bk
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if aP == 0 {
		s = G
		H = r
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aN != fA {
		goto bo
	}
	ao = aP
	c4 = cI
bp:
	fC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(c4))) = fC
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = r
	fD = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ao
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	s = fE
	H = ao
	goto c
bo:
	bE = aP
bq:
	aQ = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if aQ == 0 {
		s = G
		H = r
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fB != aN {
		bE = aQ
		goto bq
	}
	ao = aQ
	c4 = bE + 12
	goto bp
ac:
	aR = I + 312
	dd = 0
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if aS == dd {
		goto D
	}
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	if de <= 0 {
		goto D
	}
	df = I + 308
	bG = dd
	X = de
br:
	if l == 0 {
		J = X
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4+bG<<2)))
	if aT == 0 {
		J = X
		goto k
	}
	aU = 0
bs:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aT))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aU+l))))
	if bH == dg {
		goto bt
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[131]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[131]))))
	if fP != fQ {
		J = X
		goto k
	}
bu:
	aU = aU + 1
	goto bs
D:
	fR = *(*int32)(unsafe.Add(a, uint32(I)+284))
	dj = fR
	goto ad
k:
	di = bG + 1
	if di < J {
		bG = di
		X = J
		goto br
	}
	goto D
bt:
	if bH != 0 {
		goto bu
	}
	aV = *(*int32)(unsafe.Add(a, uint32(df)))
	if aV == 0 {
		J = X
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aT != fJ {
		goto bv
	}
	aX = aV
	dh = df
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(dh))) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = fM + 1
	fN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(aR))) = aX
	fO = *(*int32)(unsafe.Add(a, uint32(aS)))
	J = fO
	goto k
bv:
	bI = aV
bx:
	aW = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if aW == 0 {
		J = X
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fK != aT {
		bI = aW
		goto bx
	}
	aX = aW
	dh = bI + 12
	goto bw
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	do = aY
	aZ = 0
	bM = aY
	bN = bL
by:
	if bK == 0 {
		goto s
	}
	bO = Y + 36 + aZ<<3
	fV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fV != o {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a0 == 0 {
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if bO != fW {
		goto bz
	}
	Z = a0
	dp = dl
bA:
	fY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(dp))) = fY
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = Z
	dq = bN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dq
	dr = Z
	bQ = Z
	bR = dq
bB:
	if dn == 0 {
		goto d
	}
	bS = y
	bT = dn
bC:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if bU == ds {
		goto bD
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[131]))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[131]))))
	if f4 != f5 {
		goto d
	}
bE:
	dw = 1
	bS = bS + dw
	bT = bT + dw
	goto bC
bF:
	dz = bX
	dA = bY
	goto ay
s:
	dr = do
	bQ = bM
	bR = bN
	goto bB
bz:
	bP = a0
bG:
	a1 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if a1 == 0 {
		goto s
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fX != bO {
		bP = a1
		goto bG
	}
	Z = a1
	dp = bP + 12
	goto bA
L:
	dy = aZ + 1
	if dy < dm {
		do = bX
		aZ = dy
		bM = dx
		bN = bY
		goto by
	}
	goto bF
d:
	bX = dr
	dx = bQ
	bY = bR
	goto L
bD:
	if bU != 0 {
		goto bE
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+aZ<<3)+40))
	if a2 == 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	a3 = 0
bH:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a2))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a3+l))))
	if bV == dt {
		goto bI
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[131]))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[131]))))
	if f2 != f3 {
		goto d
	}
bJ:
	a3 = a3 + 1
	goto bH
bI:
	if bV != 0 {
		goto bJ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a4 == 0 {
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a2 != fZ {
		goto bK
	}
	aa = a4
	du = dl
bL:
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(du))) = f1
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aa
	dv = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dv
	bX = aa
	dx = aa
	bY = dv
	goto L
bK:
	bW = a4
bM:
	a5 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if a5 == 0 {
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if f0 != a2 {
		bW = a5
		goto bM
	}
	aa = a5
	du = bW + 12
	goto bL
ae:
	gH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if gH&268435457 != 1 {
		goto af
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn20006(m, v, f8)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto r
ag:
	gb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	Fn20859(m, v, 9355702, gb, gc, x+28)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto r
ai:
	ac = 8838729
	goto l
ah:
	ac = 8838418
	goto l
aj:
	h = dD
bN:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == 0 {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(gj) <= uint32(h) {
		goto N
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(gk) <= uint32(h) {
		goto bO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(h) < uint32(gm) {
		goto N
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = h
E:
	if dE != 0 {
		h = dE
		goto bN
	}
	goto ak
M:
	gr = *(*int32)(unsafe.Add(a, _consts[117]))
	if gr != 0 {
		goto bP
	}
bQ:
	gz = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[gz].(func(*base.Module, int32))(m, h)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto E
N:
	gp = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if gp == 0 {
		goto M
	}
	Fn19856(m, d, h)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto E
bO:
	gl = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = gl
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = h
	goto E
bP:
	gs = *(*int32)(unsafe.Add(a, _consts[116]))
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = 25702016
	gw = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = gw - gt
	gx = 25702052
	gy = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = gy - 1
	goto bQ
}
func Fn22755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, ci, b, aZ, a0, T, a1, n, a2, o, a3, p, cj, ck, v, a4 int32
	var w, U, x, y, cl, E, V, cm, W, cn, X, co, Y, Z, cp, cq int32
	var cr, aa, a5, ab, ac, ad, ae, q, a6, a7, a8, z, af, a9, r, ba int32
	var bb, bc, A, ag, bd, s, be, bf, bg, ah, ai, bh, bi, B, aj, bj int32
	var bk, F, G, H, cs, bl, I, ct, ak, cu, J, al, am, K, cv, bm int32
	var C, cw, L, an, cx, ao, bn, bo, ap, aq, cy, ar, bp, as, t, cz int32
	var at, bq, au, br, av, cA, cB, cC, aw, bs, f, ax, cD, ay, cE, az int32
	var cF, aA, j, k, l, bt, bu, bv, bw, bx, by, d, aB, aC, aD, u int32
	var aE, aF, aG, g, cG, aH, bz, cH, aI, bA, cI, bB, bC, cJ, N, bD int32
	var cK, aJ, bE, cL, aK, bF, cM, bG, bH, cN, O, bI, cO, aL, bJ, cP int32
	var aM, bK, cQ, bL, bM, cR, P, bN, cS, aN, bO, cT, aO, bP, cU, bQ int32
	var bR, cV, Q, bS, cW, aP, bT, cX, aQ, bU, cY, bV, bW, cZ, R, bX int32
	var c0, aR, bY, c1, aS, bZ, c2, b0, b1, c3, S, b2, c4, aT, b3, c5 int32
	var aU, b4, c6, b5, b6, c7, aV, b7, c8, aW, b8, c9, aX, b9, da, ca int32
	var cb, db, cc, cd, e, aY, dc, h, dd, i, de, df, dg, ce, dh, di int32
	var dj, dk, cf, dl, dm, dn, do, dp, dq, dr, ds, cg, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ch int32
	var c int64
	D = 0
	ci = m.G0
	b = ci - 24832
	m.G0 = b
	aZ = 7
	a0 = l3 << (uint(aZ) % 32)
	T = -512
	a1 = 64
	n = a0&T | a1
	a2 = l2 << 6
	o = a2&T | 32
	a3 = l1 << (uint(aZ) % 32)
	p = a3&T | a1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v <= D {
		goto e
	}
	a4 = 448
	w = a0 | a4
	U = 1
	x = a2 | 480
	y = a3 | a4
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = 2
	V = cl << (uint(E) % 32)
	cm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[132])))
	W = *(*int32)(unsafe.Add(a, uint32(cm<<(uint(E)%32))+uint32(_consts[133])))
	cn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	X = *(*int32)(unsafe.Add(a, uint32(cn<<(uint(E)%32))+uint32(_consts[133])))
	co = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135])))
	Y = *(*int32)(unsafe.Add(a, uint32(co<<(uint(E)%32))+uint32(_consts[133])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 2147483647
	a5 = v
	ab = cp
	ac = cq
	ad = cr
	ae = b + 8448
f:
	q = int32(*(*int16)(unsafe.Add(a, uint32(ad))))
	if q < p {
		goto g
	}
	if y < q {
		goto h
	}
	if (p+y)>>(uint(U)%32) < q {
		goto i
	}
	a8 = y
j:
	z = 0
	af = a8
b:
	a9 = (q - af) * Y
	r = int32(*(*int16)(unsafe.Add(a, uint32(ac))))
	if r < o {
		goto k
	}
	if x < r {
		goto l
	}
	if (o+x)>>(uint(U)%32) < r {
		goto m
	}
	bc = x
n:
	A = z
	ag = bc
c:
	bd = (r - ag) * X
	s = int32(*(*int16)(unsafe.Add(a, uint32(ab))))
	if s < n {
		goto o
	}
	if w < s {
		goto p
	}
	if (n+w)>>(uint(U)%32) < s {
		goto q
	}
	bg = w
r:
	ah = A
	ai = bg
d:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ah
	bh = (s - ai) * W
	bi = bd*bd + a9*a9 + bh*bh
	if bi < aa {
		goto s
	}
	B = aa
t:
	aj = 2
	bj = a5 - 1
	if bj != 0 {
		aa = B
		a5 = bj
		ab = ab + aj
		ac = ac + aj
		ad = ad + aj
		ae = ae + 4
		goto f
	}
	bk = 0
	if v != 1 {
		goto u
	}
	am = bk
	K = D
v:
	cv = *(*int32)(unsafe.Add(a, uint32(b+8448+am<<2)))
	if B < cv {
		C = K
		goto a
	}
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(b+256+K<<(uint(bm)%32)))) = uint16(am)
	C = K + bm
a:
	c = 9223372034707292159
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = c
	if 0 < C {
		goto w
	}
x:
	e = b
	aY = 0
y:
	dc = *(*int32)(unsafe.Add(a, uint32(aY+(ck+l1&1073741820<<2))))
	h = dc + l2&-8<<6 + l3&-4<<1
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	i = 1
	de = dd + i
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(de)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	dg = df + i
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(dg)
	ce = 4
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(e+ce))))
	di = dh + i
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(di)
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	dk = dj + i
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(dk)
	cf = -64
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(e+8))))
	dm = dl + i
	*(*uint16)(unsafe.Add(a, uint32(h-cf))) = uint16(dm)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(e+10))))
	do = dn + i
	*(*uint16)(unsafe.Add(a, uint32(h+66))) = uint16(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(e+12))))
	dq = dp + i
	*(*uint16)(unsafe.Add(a, uint32(h+68))) = uint16(dq)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(e+14))))
	ds = dr + i
	*(*uint16)(unsafe.Add(a, uint32(h+70))) = uint16(ds)
	cg = 16
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(e+cg))))
	du = dt + i
	*(*uint16)(unsafe.Add(a, uint32(h+128))) = uint16(du)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(e+18))))
	dw = dv + i
	*(*uint16)(unsafe.Add(a, uint32(h+130))) = uint16(dw)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(e+20))))
	dy = dx + i
	*(*uint16)(unsafe.Add(a, uint32(h+132))) = uint16(dy)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(e+22))))
	dA = dz + i
	*(*uint16)(unsafe.Add(a, uint32(h+134))) = uint16(dA)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(e+24))))
	dC = dB + i
	*(*uint16)(unsafe.Add(a, uint32(h+192))) = uint16(dC)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(e+26))))
	dE = dD + i
	*(*uint16)(unsafe.Add(a, uint32(h+194))) = uint16(dE)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(e+28))))
	dG = dF + i
	*(*uint16)(unsafe.Add(a, uint32(h+196))) = uint16(dG)
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(e+30))))
	dI = dH + i
	*(*uint16)(unsafe.Add(a, uint32(h+198))) = uint16(dI)
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+32))))
	dK = dJ + i
	*(*uint16)(unsafe.Add(a, uint32(h+256))) = uint16(dK)
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(e+34))))
	dM = dL + i
	*(*uint16)(unsafe.Add(a, uint32(h+258))) = uint16(dM)
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(e+36))))
	dO = dN + i
	*(*uint16)(unsafe.Add(a, uint32(h+260))) = uint16(dO)
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(e+38))))
	dQ = dP + i
	*(*uint16)(unsafe.Add(a, uint32(h+262))) = uint16(dQ)
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(e+40))))
	dS = dR + i
	*(*uint16)(unsafe.Add(a, uint32(h+320))) = uint16(dS)
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(e+42))))
	dU = dT + i
	*(*uint16)(unsafe.Add(a, uint32(h+322))) = uint16(dU)
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(e+44))))
	dW = dV + i
	*(*uint16)(unsafe.Add(a, uint32(h+324))) = uint16(dW)
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(e+46))))
	dY = dX + i
	*(*uint16)(unsafe.Add(a, uint32(h+326))) = uint16(dY)
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(e+48))))
	d0 = dZ + i
	*(*uint16)(unsafe.Add(a, uint32(h+384))) = uint16(d0)
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(e+50))))
	d2 = d1 + i
	*(*uint16)(unsafe.Add(a, uint32(h+386))) = uint16(d2)
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(e+52))))
	d4 = d3 + i
	*(*uint16)(unsafe.Add(a, uint32(h+388))) = uint16(d4)
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(e+54))))
	d6 = d5 + i
	*(*uint16)(unsafe.Add(a, uint32(h+390))) = uint16(d6)
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(e+56))))
	d8 = d7 + i
	*(*uint16)(unsafe.Add(a, uint32(h+448))) = uint16(d8)
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(e+58))))
	ea = d9 + i
	*(*uint16)(unsafe.Add(a, uint32(h+450))) = uint16(ea)
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(e+60))))
	ec = eb + i
	*(*uint16)(unsafe.Add(a, uint32(h+452))) = uint16(ec)
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(e+62))))
	ee = ed + i
	*(*uint16)(unsafe.Add(a, uint32(h+454))) = uint16(ee)
	ch = aY + ce
	if ch != cg {
		e = e - cf
		aY = ch
		goto y
	}
	m.G0 = b + 24832
	return
e:
	C = D
	goto a
g:
	a6 = Y * (q - p)
	z = a6 * a6
	af = y
	goto b
h:
	a7 = Y * (q - y)
	z = a7 * a7
	af = p
	goto b
i:
	a8 = p
	goto j
k:
	ba = X * (r - o)
	A = ba*ba + z
	ag = x
	goto c
l:
	bb = X * (r - x)
	A = bb*bb + z
	ag = o
	goto c
m:
	bc = o
	goto n
o:
	be = W * (s - n)
	ah = be*be + A
	ai = w
	goto d
p:
	bf = W * (s - w)
	ah = bf*bf + A
	ai = n
	goto d
q:
	bg = n
	goto r
s:
	B = bi
	goto t
u:
	F = b + 8448
	G = bk
	H = D
z:
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if cs <= B {
		goto A
	}
	I = H
B:
	ct = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ct <= B {
		goto C
	}
	J = I
D:
	al = G + 2
	if v&2147483646 != al {
		F = F + 8
		G = al
		H = J
		goto z
	}
	if v&1 == 0 {
		C = J
		goto a
	}
	am = al
	K = J
	goto v
A:
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(b+256+H<<(uint(bl)%32)))) = uint16(G)
	I = H + bl
	goto B
C:
	ak = 1
	cu = G + ak
	*(*uint16)(unsafe.Add(a, uint32(b+256+I<<(uint(ak)%32)))) = uint16(cu)
	J = I + ak
	goto D
w:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = 2
	an = cw << (uint(L) % 32)
	cx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[135])))
	ao = *(*int32)(unsafe.Add(a, uint32(cx<<(uint(L)%32))+uint32(_consts[133])))
	bn = 8
	bo = ao << (uint(bn) % 32)
	ap = 7
	aq = ao << (uint(ap) % 32)
	cy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[134])))
	ar = *(*int32)(unsafe.Add(a, uint32(cy<<(uint(L)%32))+uint32(_consts[133])))
	bp = ar << (uint(ap) % 32)
	as = ar << 6
	t = bp * as
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[132])))
	at = *(*int32)(unsafe.Add(a, uint32(cz<<(uint(L)%32))+uint32(_consts[133])))
	bq = at << (uint(bn) % 32)
	au = at << (uint(ap) % 32)
	br = bq * au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 0
E:
	bs = 1
	f = int32(*(*int16)(unsafe.Add(a, uint32(b+256+aw<<(uint(bs)%32)))))
	ax = f << (uint(bs) % 32)
	cD = int32(*(*int16)(unsafe.Add(a, uint32(cB+ax))))
	ay = (o - cD) * ar
	cE = int32(*(*int16)(unsafe.Add(a, uint32(ax+cC))))
	az = (p - cE) * ao
	cF = int32(*(*int16)(unsafe.Add(a, uint32(ax+cA))))
	aA = (n - cF) * at
	j = aA*bq + au*au
	k = j + br
	l = k + br
	bt = ay*bp + as*as
	bu = bt + t
	bv = bu + t
	bw = bv + t
	bx = bw + t
	by = bx + t
	aB = b + 8448
	aD = 0
	aE = ay*ay + az*az + aA*aA
	aG = az*bo + aq*aq
	d = aB
	aC = aD
	u = aE
	aF = aG
F:
	g = b + aC
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if u < cG {
		goto G
	}
H:
	aH = j + u
	bz = d + 4
	cH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if aH < cH {
		goto I
	}
J:
	aI = aH + k
	bA = d + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if aI < cI {
		goto K
	}
L:
	bB = aI + l
	bC = d + 12
	cJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bB < cJ {
		goto M
	}
N:
	N = u + bt
	bD = d + 16
	cK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if N < cK {
		goto O
	}
P:
	aJ = N + j
	bE = d + 20
	cL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if aJ < cL {
		goto Q
	}
R:
	aK = aJ + k
	bF = d + 24
	cM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if aK < cM {
		goto S
	}
T:
	bG = aK + l
	bH = d + 28
	cN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bG < cN {
		goto U
	}
V:
	O = N + bu
	bI = d + 32
	cO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if O < cO {
		goto W
	}
X:
	aL = O + j
	bJ = d + 36
	cP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if aL < cP {
		goto Y
	}
Z:
	aM = aL + k
	bK = d + 40
	cQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aM < cQ {
		goto aa
	}
ab:
	bL = aM + l
	bM = d + 44
	cR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bL < cR {
		goto ac
	}
ad:
	P = O + bv
	bN = d + 48
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if P < cS {
		goto ae
	}
af:
	aN = P + j
	bO = d + 52
	cT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if aN < cT {
		goto ag
	}
ah:
	aO = aN + k
	bP = d + 56
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if aO < cU {
		goto ai
	}
aj:
	bQ = aO + l
	bR = d + 60
	cV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bQ < cV {
		goto ak
	}
al:
	Q = P + bw
	bS = d - -64
	cW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if Q < cW {
		goto am
	}
an:
	aP = Q + j
	bT = d + 68
	cX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aP < cX {
		goto ao
	}
ap:
	aQ = aP + k
	bU = d + 72
	cY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if aQ < cY {
		goto aq
	}
ar:
	bV = aQ + l
	bW = d + 76
	cZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV < cZ {
		goto as
	}
at:
	R = Q + bx
	bX = d + 80
	c0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if R < c0 {
		goto au
	}
av:
	aR = R + j
	bY = d + 84
	c1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if aR < c1 {
		goto aw
	}
ax:
	aS = aR + k
	bZ = d + 88
	c2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if aS < c2 {
		goto ay
	}
az:
	b0 = aS + l
	b1 = d + 92
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b0 < c3 {
		goto aA
	}
aB:
	S = R + by
	b2 = d + 96
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if S < c4 {
		goto aC
	}
aD:
	aT = S + j
	b3 = d + 100
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if aT < c5 {
		goto aE
	}
aF:
	aU = aT + k
	b4 = d + 104
	c6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if aU < c6 {
		goto aG
	}
aH:
	b5 = aU + l
	b6 = d + 108
	c7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b5 < c7 {
		goto aI
	}
aJ:
	aV = S + (by + t)
	b7 = d + 112
	c8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if aV < c8 {
		goto aK
	}
aL:
	aW = aV + j
	b8 = d + 116
	c9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if aW < c9 {
		goto aM
	}
aN:
	aX = aW + k
	b9 = d + 120
	da = *(*int32)(unsafe.Add(a, uint32(b9)))
	if aX < da {
		goto aO
	}
aP:
	ca = aX + l
	cb = d + 124
	db = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ca < db {
		goto aQ
	}
aR:
	cc = aC - -64
	if cc != 256 {
		aB = d + 128
		aD = cc
		aE = u + aF
		aG = aF + bo*aq
		d = aB
		aC = aD
		u = aE
		aF = aG
		goto F
	}
	cd = aw + 1
	if cd != C {
		aw = cd
		goto E
	}
	goto x
G:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bz))) = aH
	*(*uint16)(unsafe.Add(a, uint32(g+2))) = uint16(f)
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(bA))) = aI
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(f)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(f)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(bD))) = N
	*(*uint16)(unsafe.Add(a, uint32(g+8))) = uint16(f)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(bE))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(f)
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(bF))) = aK
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(f)
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(f)
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(bI))) = O
	*(*uint16)(unsafe.Add(a, uint32(g+16))) = uint16(f)
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aL
	*(*uint16)(unsafe.Add(a, uint32(g+18))) = uint16(f)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(bK))) = aM
	*(*uint16)(unsafe.Add(a, uint32(g+20))) = uint16(f)
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	*(*uint16)(unsafe.Add(a, uint32(g+22))) = uint16(f)
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(bN))) = P
	*(*uint16)(unsafe.Add(a, uint32(g+24))) = uint16(f)
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(bO))) = aN
	*(*uint16)(unsafe.Add(a, uint32(g+26))) = uint16(f)
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(bP))) = aO
	*(*uint16)(unsafe.Add(a, uint32(g+28))) = uint16(f)
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ
	*(*uint16)(unsafe.Add(a, uint32(g+30))) = uint16(f)
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(bS))) = Q
	*(*uint16)(unsafe.Add(a, uint32(g+32))) = uint16(f)
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(bT))) = aP
	*(*uint16)(unsafe.Add(a, uint32(g+34))) = uint16(f)
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(bU))) = aQ
	*(*uint16)(unsafe.Add(a, uint32(g+36))) = uint16(f)
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	*(*uint16)(unsafe.Add(a, uint32(g+38))) = uint16(f)
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(bX))) = R
	*(*uint16)(unsafe.Add(a, uint32(g+40))) = uint16(f)
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(bY))) = aR
	*(*uint16)(unsafe.Add(a, uint32(g+42))) = uint16(f)
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aS
	*(*uint16)(unsafe.Add(a, uint32(g+44))) = uint16(f)
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0
	*(*uint16)(unsafe.Add(a, uint32(g+46))) = uint16(f)
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(b2))) = S
	*(*uint16)(unsafe.Add(a, uint32(g+48))) = uint16(f)
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b3))) = aT
	*(*uint16)(unsafe.Add(a, uint32(g+50))) = uint16(f)
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b4))) = aU
	*(*uint16)(unsafe.Add(a, uint32(g+52))) = uint16(f)
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	*(*uint16)(unsafe.Add(a, uint32(g+54))) = uint16(f)
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(b7))) = aV
	*(*uint16)(unsafe.Add(a, uint32(g+56))) = uint16(f)
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b8))) = aW
	*(*uint16)(unsafe.Add(a, uint32(g+58))) = uint16(f)
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX
	*(*uint16)(unsafe.Add(a, uint32(g+60))) = uint16(f)
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	*(*uint16)(unsafe.Add(a, uint32(g+62))) = uint16(f)
	goto aR
}
func Fn24620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, bT, b, bU, bV, ap, aq, F, g, f, G, ar, as, bW, at, H int32
	var au, av, h, aw, I, bX, ax, J, bY, ay, j, az, aA, K, aB, bZ int32
	var L, aC, aD, aE, N, aF, k, b0, aG, aH, l, n, b1, aI, aJ, aK int32
	var o, d, b2, aL, b3, aM, p, q, O, b4, aN, P, b5, aO, r, aP int32
	var aQ, Q, aR, b6, R, aS, aT, aU, S, aV, s, b7, aW, aX, t, u int32
	var b8, b9, ca, aY, cb, cc, v, cd, aZ, a0, a1, T, a2, a3, a4, U int32
	var a5, ce, a6, a7, a8, cf, cg, a9, ch, ci, ba, cj, bb, bc, ck, cl int32
	var V, cm, W, bd, cn, be, bf, X, w, co, bg, bh, cp, bi, cq, cr int32
	var cs, x, bj, ct, cu, cv, e, Y, cw, Z, bk, cx, y, cy, aa, z int32
	var ab, bl, bm, bn, A, cz, bo, cA, cB, bp, bq, cC, br, bs, bt, cD int32
	var ac, bu, bv, bw, bx, ad, cE, by, bz, bA, bB, ae, bC, af, cF, i int32
	var cG, ag, cH, cI, cJ, B, bD, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, c, C, bE, ah, cV, cW, bF, ai, cX, cY, bG, aj, cZ, c0 int32
	var bH, ak, c1, c2, bI, c3, al, bJ, c4, bK, c5, bL, bM, bN, bO, am int32
	var D, bP, c6, c7, c8, bQ, an, c9, da, db, dc, bR, E, bS, dd, de int32
	var df, dg, dh, di, dj, dk int32
	var dl int64
	_, _, _, _, _, _, _, _, _, _, _, _ = b8, cf, ck, cr, cA, cM, cQ, cT, db, df, dh, dj
	ao = 0
	bT = m.G0
	b = bT - 352
	m.G0 = b
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bU&1 != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bV {
		goto e
	}
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(ap)
	aq = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aq
	F = b + 48 | 8
	g = ao
	f = ao
q:
	G = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	ar = G >> 5
	as = 59
	if g < 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G < 0 {
		goto s
	}
	H = ar
t:
	if g < H {
		goto u
	}
	au = H
v:
	av = at
	h = au
w:
	if G < 0 {
		goto x
	}
	aw = ar
y:
	I = aw - h
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if ax&2 != 0 {
		goto z
	}
	J = bX
A:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = base.I32_extend16_s(ax)
	if ay < 0 {
		goto B
	}
	j = ay >> 5
C:
	if h < j {
		goto D
	}
	az = j
E:
	aA = 0
	if aA <= h {
		goto F
	}
	K = aA
G:
	aB = 0
	bZ = m.G0
	L = bZ - 16
	m.G0 = L
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(as)
	aC = j - K
	if I < aC {
		goto H
	}
	aD = aC
I:
	aE = 0
	if aE <= I {
		goto J
	}
	N = aE
K:
	if N <= 0 {
		l = aB
		goto f
	}
	aF = N << 1
	k = J + K<<1
L:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if as == b0 {
		goto M
	}
	aG = 2
	aH = aF - aG
	if aH != 0 {
		aF = aH
		k = k + aG
		goto L
	}
	l = aB
f:
	m.G0 = L + 16
	if l != 0 {
		goto N
	}
	n = -1
O:
	if n == -1 {
		goto P
	}
	aK = n
Q:
	o = aK - g
	d = Fn26645(m, b+160, l2, g, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aL = 61
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+164)))
	if aM < 0 {
		goto R
	}
	p = aM >> 5
S:
	q = p & (p >> 31)
	O = p - q
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aN&2 != 0 {
		goto T
	}
	P = b4
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = base.I32_extend16_s(aN)
	if aO < 0 {
		goto V
	}
	r = aO >> 5
W:
	if q < r {
		goto X
	}
	aP = r
Y:
	aQ = 0
	if aQ <= q {
		goto Z
	}
	Q = aQ
aa:
	aR = 0
	b6 = m.G0
	R = b6 - 16
	m.G0 = R
	*(*uint16)(unsafe.Add(a, uint32(R)+14)) = uint16(aL)
	aS = r - Q
	if O < aS {
		goto ab
	}
	aT = aS
ac:
	aU = 0
	if aU <= O {
		goto ad
	}
	S = aU
ae:
	if S <= 0 {
		t = aR
		goto g
	}
	aV = S << 1
	s = P + Q<<1
af:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aL == b7 {
		goto ag
	}
	aW = 2
	aX = aV - aW
	if aX != 0 {
		aV = aX
		s = s + aW
		goto af
	}
	t = aR
g:
	m.G0 = R + 16
	if t != 0 {
		goto ah
	}
	u = -1
ai:
	if u == -1 {
		goto aj
	}
	aY = b + 288
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if cb&1 != 0 {
		goto ak
	}
al:
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+164)))
	if u <= -2 {
		goto am
	}
	aZ = u + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = v >> 5
	if v < 0 {
		goto an
	}
	T = a1
ao:
	if aZ < T {
		goto ap
	}
	a2 = T
aq:
	a3 = a1
	a4 = a0
	U = a2
ar:
	a5 = 0
	ce = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if a6 < a5 {
		goto as
	}
	a7 = a6 >> 5
at:
	if v < 0 {
		goto au
	}
	a8 = a3
av:
	cf = Fn26684(m, b+288, a5, a7, d, U, a8-U)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a9 = b + 224
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if ch&1 != 0 {
		goto aw
	}
ax:
	ba = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b)+228)))
	if bb < ba {
		goto ay
	}
	bc = bb >> 5
az:
	ck = Fn26684(m, b+224, ba, bc, d, 0, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
aA:
	V = b + 288
	cm = *(*int32)(unsafe.Add(a, uint32(V)+16))
	W = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if W&2 != 0 {
		goto aB
	}
	bd = cm
aC:
	cn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W < 0 {
		goto aD
	}
	be = W >> 5
aE:
	bf = Fn26908(m, bd, be)
	a = m.M
	if uint32(bf) <= 1 {
		goto aF
	}
	X = bf
aG:
	if f != 0 {
		goto aH
	}
	bi = Fn25405(m, 12)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if bi != 0 {
		e = bi
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	cr = Fn26647(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
c:
	dh = Fn26647(m, b+224)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = Fn26647(m, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
e:
	m.G0 = b + 352
	return
i:
	df = Fn26647(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto c
aI:
	E = C
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn24616(m, E)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn24872(m, E)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if bS != 0 {
		E = bS
		goto aJ
	}
	goto c
r:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	av = bW
	h = 0
	goto w
s:
	H = at
	goto t
u:
	au = g
	goto v
x:
	aw = av
	goto y
z:
	J = l2 + 6
	goto A
B:
	j = bY
	goto C
D:
	az = h
	goto E
F:
	K = az
	goto G
H:
	aD = I
	goto I
J:
	N = aD
	goto K
M:
	l = k
	goto f
N:
	n = (l - J) >> 1
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aI < 0 {
		goto aK
	}
	aJ = aI >> 5
aL:
	aK = aJ
	goto Q
aK:
	aJ = b1
	goto aL
a:
	return
R:
	p = b3
	goto S
T:
	P = d + 6
	goto U
V:
	r = b5
	goto W
X:
	aP = q
	goto Y
Z:
	Q = aP
	goto aa
ab:
	aT = O
	goto ac
ad:
	S = aT
	goto ae
ag:
	t = s
	goto g
ah:
	u = (t - P) >> 1
	goto ai
aj:
	b8 = Fn26641(m, b+288, d, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn26629(m, b+224)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aA
ak:
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(aY)+4)) = uint16(cc)
	goto al
am:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a3 = v >> 5
	a4 = cd
	U = 0
	goto ar
an:
	T = a0
	goto ao
ap:
	a2 = aZ
	goto aq
as:
	a7 = ce
	goto at
au:
	a8 = a4
	goto av
aw:
	ci = 2
	*(*uint16)(unsafe.Add(a, uint32(a9)+4)) = uint16(ci)
	goto ax
ay:
	bc = cj
	goto az
aB:
	bd = b + 294
	goto aC
aD:
	be = cn
	goto aE
aF:
	X = 1
	goto aG
j:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	if bE&1 != 0 {
		goto aM
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	al = base.I32_extend16_s(bE)
	if al < 0 {
		goto aN
	}
	bJ = al >> 5
aO:
	if bJ != 0 {
		goto aP
	}
	bL = 65535
aQ:
	bM = bL & 65535
	if uint32(bM) <= 127 {
		goto aR
	}
	am = 38
aS:
	if am == 38 {
		goto aT
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	bQ = c8 + am<<2
	an = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if c == an {
		goto b
	}
	if an != 0 {
		goto aU
	}
k:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c
	if c != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = da + 1
	}
b:
	db = Fn26647(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bR = n + 1
	if bR != 0 {
		g = bR
		f = C
		goto q
	}
	goto aI
h:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(cw)
	dl = *(*int64)(unsafe.Add(a, _consts[201]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
	Z = b + 288
	bk = 92
	cx = m.G0
	y = cx - 16
	m.G0 = y
	if F == 0 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if aa < 0 {
		goto aW
	}
	z = aa >> 5
aX:
	if Y < z {
		goto aY
	}
	ab = z
aZ:
	bl = z - ab
	if o < bl {
		goto a0
	}
	bm = bl
a1:
	bn = 0
	if bn <= o {
		goto a2
	}
	A = bn
a3:
	if A <= bk {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	cA = Fn26907(m, F, bk, A, y+12)
	a = m.M
aV:
	m.G0 = y + 16
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch cB {
	case 0:
		bp = 9355702
		goto l
	case 1:
		goto a6
	case 2:
		goto a7
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	c = cv
	C = f
	goto j
a9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
ba:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn24616(m, x)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn24872(m, x)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if bj != 0 {
		x = bj
		goto ba
	}
	goto i
aH:
	w = f
bb:
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if co == X {
		goto a8
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bg != 0 {
		w = bg
		goto bb
	}
	bh = Fn25405(m, 12)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if bh == 0 {
		goto a9
	}
	e = bh
	goto h
aW:
	z = cy
	goto aX
aY:
	ab = Y
	goto aZ
a0:
	bm = o
	goto a1
a2:
	A = bm
	goto a3
a4:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aa&2 != 0 {
		goto bc
	}
	bo = cz
bd:
	Fn26399(m, ab<<1+bo, F, A)
	a = m.M
	goto a5
bc:
	bo = b + 294
	goto bd
m:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch cC {
	case 0:
		br = 9355702
		goto n
	case 1:
		goto be
	case 2:
		goto bf
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = bp
	goto m
a6:
	bp = l1 + 5
	goto l
a7:
	bq = l1 + 5
	goto m
o:
	bt = 9355702
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch cD {
	case 0:
		ae = bt
		goto d
	case 1:
		goto bg
	case 2:
		goto bh
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = br
	goto o
be:
	br = l1 + 14
	goto n
bf:
	bs = l1 + 23
	goto o
p:
	af = Fn25527(m, b+12, bq, bs, bC, b+48)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	i = Fn24621(m, af, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == ag {
		goto bi
	}
	if ag != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = cI + 1
	}
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cJ {
		goto bl
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = Fn25523(m, af)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	c = cS
	C = e
	goto j
d:
	bC = ae
	goto p
bg:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bA != 0 {
		goto bm
	}
	bB = 9355702
bn:
	ae = bB
	goto d
bh:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bu == 0 {
		ae = bt
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bv != 0 {
		goto bo
	}
	bw = 9355702
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bx != 0 {
		goto bp
	}
	ad = bw
bq:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cE == 64 {
		goto br
	}
	by = ad
bs:
	bz = by
bt:
	bC = bz + bu
	goto p
bo:
	bz = bv
	goto bt
bp:
	ad = bx
	goto bq
br:
	by = bw
	goto bs
bm:
	bB = l1 + bA + 19
	goto bn
bj:
	Fn25951(m, ag)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto bk
bl:
	if f != 0 {
		goto bu
	}
bv:
	cM = Fn25523(m, af)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn24616(m, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn24872(m, e)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn26647(m, d)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto c
bu:
	B = f
bw:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn24616(m, B)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn24872(m, B)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if bD != 0 {
		B = bD
		goto bw
	}
	goto bv
aM:
	switch l3 {
	case 0, 2:
		goto bx
	case 1:
	default:
		goto b
	}
by:
	aj = -40
bz:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[202])))
	bH = cZ + c0<<2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	if c == ak {
		goto bA
	}
	if ak != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(bH))) = c
	if c != 0 {
		c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = c2 + 1
	}
bA:
	bI = aj + 4
	if bI != 0 {
		aj = bI
		goto bz
	}
	goto b
bx:
	ah = -64
bD:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[203])))
	bF = cV + cW<<2
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	if c == ai {
		goto bE
	}
	if ai != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(bF))) = c
	if c != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY + 1
	}
bE:
	bG = ah + 4
	if bG != 0 {
		ah = bG
		goto bD
	}
	if l3 == 0 {
		goto b
	}
	goto by
bF:
	Fn25951(m, ai)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto bG
bB:
	Fn25951(m, ak)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto bC
aN:
	bJ = c3
	goto aO
aP:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if al&2 != 0 {
		goto bH
	}
	bK = c4
bI:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	bL = c5
	goto aQ
bH:
	bK = b + 230
	goto bI
aR:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[204]))))
	if bN == 255 {
		goto bJ
	}
	bO = bN
bK:
	am = base.I32_extend8_s(bO)
	goto aS
bJ:
	bO = 38
	goto bK
aT:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	D = C
bL:
	bP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn24616(m, D)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn24872(m, D)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bP != 0 {
		D = bP
		goto bL
	}
	goto i
aU:
	Fn25951(m, an)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn25542(m *base.Module) int32 {
	a := m.M
	var aw, b, ax, ay, az, c, aA, ak, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ab int32
	var be, bf, e, f, G, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ac int32
	var bq, br, d, H, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var ad, bE, bF, g, h, I, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var ae, bQ, bR, i, J, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, af int32
	var b2, b3, j, k, K, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ag int32
	var ce, cf, l, L, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, ah, cq int32
	var cr, n, o, N, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, ai, cC int32
	var cD, p, O, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, al, cO, cP int32
	var q, r, P, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, am, c0, c1 int32
	var s, Q, c2, c3, c4, c5, c6, c7, c8, c9, da, db, an, dc, dd, t int32
	var u, R, de, df, dg, dh, di, dj, dk, dl, dm, dn, ao, do, dp, v int32
	var S, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ap, dA, dB, w, x int32
	var T, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aq, dM, dN, y, U int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, ar, dY, dZ, z, A, V int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, as, ea, eb, B, W, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, at, em, en, C, D, X, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, au, ey, ez, E, Y, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, aj, eK, eL, F, Z, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, aa, eU, eV, av, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT, aV, aX, aZ, a1, a3, a5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a7, a9, bb, be, bo, bq, bC, bE, bO, bQ, b0, b2, cc, ce, co, cq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cA, cC, cM, cO, cY, c0, da, dc, dm, do, dy, dA, dK, dM, dW, dY
	_, _, _, _, _, _, _, _, _ = d8, ea, ek, em, ew, ey, eI, eK, eU
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, _consts[205]))
	if ax == 2 {
		goto v
	}
	ay = Fn26496(m, 25705936)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto v
	}
	c = Fn25405(m, 688)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = 0
	av = 7
x:
	*(*int32)(unsafe.Add(a, _consts[207])) = av
	Fn26497(m, 25705936)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
v:
	eX = *(*int32)(unsafe.Add(a, _consts[206]))
	m.G0 = b + 48
	return eX
a:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = 19
	ak = c + 4
	aB = Fn25525(m, ak)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn25525(m, c+40)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn25525(m, c+76)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn25525(m, c+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn25525(m, c+148)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn25525(m, c+184)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn25525(m, c+220)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn25525(m, c+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn25525(m, c+292)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn25525(m, c+328)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn25525(m, c+364)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn25525(m, c+400)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn25525(m, c+436)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn25525(m, c+472)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn25525(m, c+508)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn25525(m, c+544)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn25525(m, c+580)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn25525(m, c+616)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn25525(m, c+652)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = ak
	Fn26125(m, 6, 17518)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ab = 0
	be = Fn25527(m, b+12, 9355702, ab, ab, ab)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = b + 16
	f = *(*int32)(unsafe.Add(a, _consts[206]))
	if f == b-636 {
		goto c
	}
	G = f + 652
	Fn25521(m, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bi {
	case 0:
		goto c
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eU = Fn25523(m, b+12)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	av = aj
	goto x
A:
	aa = b + 16
	gK = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = gN
	goto d
c:
	bo = Fn25523(m, b+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 0
	bq = Fn25527(m, b+12, 8687615, ac, ac, ac)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[206]))
	if d == b+12 {
		goto e
	}
	H = d + 4
	Fn25521(m, H)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bu {
	case 0:
		goto e
	case 1:
		goto B
	case 2:
		goto C
	default:
		goto b
	}
y:
	e0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(G))) = e3
	goto c
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+676)) = bj
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+652)) = uint8(bk)
	eY = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(f)+653)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(f)+661)) = eZ
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(f)+669)) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(f)+671)) = bm
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bn)
	goto c
e:
	bC = Fn25523(m, b+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ad = 0
	bE = Fn25527(m, b+12, 8595177, ad, ad, ad)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = b + 16
	h = *(*int32)(unsafe.Add(a, _consts[206]))
	if h == b-24 {
		goto f
	}
	I = h + 40
	Fn25521(m, I)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bI {
	case 0:
		goto f
	case 1:
		goto D
	case 2:
		goto E
	default:
		goto b
	}
B:
	e5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(H))) = e8
	goto e
C:
	bv = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+25))
	*(*int32)(unsafe.Add(a, uint32(d)+13)) = bx
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(d)+5)) = e4
	by = *(*int32)(unsafe.Add(a, uint32(b)+29))
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = by
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bw
	bA = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = bA
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bB)
	goto e
f:
	bO = Fn25523(m, b+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = 0
	bQ = Fn25527(m, b+12, 8867887, ae, ae, ae)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[206]))
	if i == b-60 {
		goto g
	}
	J = i + 76
	Fn25521(m, J)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bU {
	case 0:
		goto g
	case 1:
		goto F
	case 2:
		goto G
	default:
		goto b
	}
D:
	fb = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(I))) = fe
	goto f
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bJ
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(bK)
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(h)+41)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(h)+49)) = fa
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(h)+57)) = uint16(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(h)+59)) = bM
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bN)
	goto f
g:
	b0 = Fn25523(m, b+12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	af = 0
	b2 = Fn25527(m, b+12, 8478214, af, af, af)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	j = b + 16
	k = *(*int32)(unsafe.Add(a, _consts[206]))
	if k == b-96 {
		goto h
	}
	K = k + 112
	Fn25521(m, K)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b5)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch b6 {
	case 0:
		goto h
	case 1:
		goto H
	case 2:
		goto I
	default:
		goto b
	}
F:
	fh = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(J))) = fk
	goto g
G:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = bV
	bW = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(bW)
	ff = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(i)+77)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(i)+85)) = fg
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(i)+93)) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(i)+95)) = bY
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bZ)
	goto g
h:
	cc = Fn25523(m, b+12)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ag = 0
	ce = Fn25527(m, b+12, 9002494, ag, ag, ag)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[206]))
	if l == b-132 {
		goto i
	}
	L = l + 148
	Fn25521(m, L)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ci {
	case 0:
		goto i
	case 1:
		goto J
	case 2:
		goto K
	default:
		goto b
	}
H:
	fn = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(K))) = fq
	goto h
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+136)) = b7
	b8 = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+112)) = uint8(b8)
	fl = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(k)+113)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(k)+121)) = fm
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(k)+129)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(k)+131)) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cb)
	goto h
i:
	co = Fn25523(m, b+12)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ah = 0
	cq = Fn25527(m, b+12, 8634195, ah, ah, ah)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	n = b + 16
	o = *(*int32)(unsafe.Add(a, _consts[206]))
	if o == b-168 {
		goto j
	}
	N = o + 184
	Fn25521(m, N)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ct)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch cu {
	case 0:
		goto j
	case 1:
		goto L
	case 2:
		goto M
	default:
		goto b
	}
J:
	ft = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(L))) = fw
	goto i
K:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+172)) = cj
	ck = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+148)) = uint8(ck)
	fr = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(l)+149)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l)+157)) = fs
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(l)+165)) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(l)+167)) = cm
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cn)
	goto i
j:
	cA = Fn25523(m, b+12)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ai = 0
	cC = Fn25527(m, b+12, 8733418, ai, ai, ai)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[206]))
	if p == b-204 {
		goto k
	}
	O = p + 220
	Fn25521(m, O)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch cG {
	case 0:
		goto k
	case 1:
		goto N
	case 2:
		goto O
	default:
		goto b
	}
L:
	fz = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(N))) = fC
	goto j
M:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = cv
	cw = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+184)) = uint8(cw)
	fx = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(o)+185)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(o)+193)) = fy
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(o)+201)) = uint16(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(o)+203)) = cy
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cz)
	goto j
k:
	cM = Fn25523(m, b+12)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	al = 0
	cO = Fn25527(m, b+12, 8595177, 9057508, al, al)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	q = b + 16
	r = *(*int32)(unsafe.Add(a, _consts[206]))
	if r == b-240 {
		goto l
	}
	P = r + 256
	Fn25521(m, P)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch cS {
	case 0:
		goto l
	case 1:
		goto P
	case 2:
		goto Q
	default:
		goto b
	}
N:
	fF = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(O))) = fI
	goto k
O:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+244)) = cH
	cI = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+220)) = uint8(cI)
	fD = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(p)+221)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(p)+229)) = fE
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(p)+237)) = uint16(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(p)+239)) = cK
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cL)
	goto k
l:
	cY = Fn25523(m, b+12)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	am = 0
	c0 = Fn25527(m, b+12, 8867887, 9116066, am, am)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[206]))
	if s == b-276 {
		goto m
	}
	Q = s + 292
	Fn25521(m, Q)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch c4 {
	case 0:
		goto m
	case 1:
		goto R
	case 2:
		goto S
	default:
		goto b
	}
P:
	fL = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = fO
	goto l
Q:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+280)) = cT
	cU = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+256)) = uint8(cU)
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(r)+257)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(r)+265)) = fK
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(r)+273)) = uint16(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(r)+275)) = cW
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cX)
	goto l
m:
	da = Fn25523(m, b+12)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	an = 0
	dc = Fn25527(m, b+12, 8478214, 9026882, an, an)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	t = b + 16
	u = *(*int32)(unsafe.Add(a, _consts[206]))
	if u == b-312 {
		goto n
	}
	R = u + 328
	Fn25521(m, R)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch dg {
	case 0:
		goto n
	case 1:
		goto T
	case 2:
		goto U
	default:
		goto b
	}
R:
	fR = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fU
	goto m
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+316)) = c5
	c6 = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+292)) = uint8(c6)
	fP = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(s)+293)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(s)+301)) = fQ
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(s)+309)) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(s)+311)) = c8
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c9)
	goto m
n:
	dm = Fn25523(m, b+12)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ao = 0
	do = Fn25527(m, b+12, 9002494, 9064495, ao, ao)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[206]))
	if v == b-348 {
		goto o
	}
	S = v + 364
	Fn25521(m, S)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ds {
	case 0:
		goto o
	case 1:
		goto V
	case 2:
		goto W
	default:
		goto b
	}
T:
	fX = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(R))) = f0
	goto n
U:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(u)+352)) = dh
	di = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+328)) = uint8(di)
	fV = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(u)+329)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(u)+337)) = fW
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(u)+345)) = uint16(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(u)+347)) = dk
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dl)
	goto n
o:
	dy = Fn25523(m, b+12)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ap = 0
	dA = Fn25527(m, b+12, 8634195, 9056962, ap, ap)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	w = b + 16
	x = *(*int32)(unsafe.Add(a, _consts[206]))
	if x == b-384 {
		goto p
	}
	T = x + 400
	Fn25521(m, T)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dD)
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch dE {
	case 0:
		goto p
	case 1:
		goto X
	case 2:
		goto Y
	default:
		goto b
	}
V:
	f3 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(S))) = f6
	goto o
W:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+388)) = dt
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+364)) = uint8(du)
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(v)+365)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(v)+373)) = f2
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(v)+381)) = uint16(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(v)+383)) = dw
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dx)
	goto o
p:
	dK = Fn25523(m, b+12)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aq = 0
	dM = Fn25527(m, b+12, 8733418, 9074503, aq, aq)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[206]))
	if y == b-420 {
		goto q
	}
	U = y + 436
	Fn25521(m, U)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch dQ {
	case 0:
		goto q
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		goto b
	}
X:
	f9 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(T))) = gc
	goto p
Y:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+424)) = dF
	dG = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+400)) = uint8(dG)
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(x)+401)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(x)+409)) = f8
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(x)+417)) = uint16(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(x)+419)) = dI
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dJ)
	goto p
q:
	dW = Fn25523(m, b+12)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ar = 0
	dY = Fn25527(m, b+12, 8733418, 9015048, ar, ar)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	z = b + 16
	A = *(*int32)(unsafe.Add(a, _consts[206]))
	if A == b-456 {
		goto r
	}
	V = A + 472
	Fn25521(m, V)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(d1)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch d2 {
	case 0:
		goto r
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		goto b
	}
Z:
	gf = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(U))) = gi
	goto q
aa:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(y)+460)) = dR
	dS = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+436)) = uint8(dS)
	gd = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(y)+437)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(y)+445)) = ge
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(y)+453)) = uint16(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(y)+455)) = dU
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dV)
	goto q
r:
	d8 = Fn25523(m, b+12)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	as = 0
	ea = Fn25527(m, b+12, 8687615, 9130157, as, as)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[206]))
	if B == b-492 {
		goto s
	}
	W = B + 508
	Fn25521(m, W)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ed)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ee {
	case 0:
		goto s
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		goto b
	}
ab:
	gl = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(V))) = gp
	goto r
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+496)) = d3
	d4 = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+472)) = uint8(d4)
	gj = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(A)+473)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(A)+481)) = gk
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(A)+489)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(A)+491)) = d6
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d7)
	goto r
s:
	ek = Fn25523(m, b+12)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	at = 0
	em = Fn25527(m, b+12, 8687615, 9037185, at, at)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	C = b + 16
	D = *(*int32)(unsafe.Add(a, _consts[206]))
	if D == b-528 {
		goto t
	}
	X = D + 544
	Fn25521(m, X)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ep)
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch eq {
	case 0:
		goto t
	case 1:
		goto af
	case 2:
		goto ag
	default:
		goto b
	}
ad:
	gs = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(W))) = gv
	goto s
ae:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(B)+532)) = ef
	eg = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+508)) = uint8(eg)
	gq = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(B)+509)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(B)+517)) = gr
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(B)+525)) = uint16(eh)
	ei = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(B)+527)) = ei
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ej)
	goto s
t:
	ew = Fn25523(m, b+12)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	au = 0
	ey = Fn25527(m, b+12, 8687615, 9136002, au, au)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[206]))
	if E == b-564 {
		goto u
	}
	Y = E + 580
	Fn25521(m, Y)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch eC {
	case 0:
		goto u
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		goto b
	}
af:
	gy = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(X))) = gB
	goto t
ag:
	er = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+568)) = er
	es = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+544)) = uint8(es)
	gw = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(D)+545)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(D)+553)) = gx
	et = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(D)+561)) = uint16(et)
	eu = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(D)+563)) = eu
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ev)
	goto t
u:
	eI = Fn25523(m, b+12)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aj = 0
	eK = Fn25527(m, b+12, 8595177, 9136002, aj, aj)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[206]))
	if F == b-600 {
		goto d
	}
	Z = F + 616
	Fn25521(m, Z)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eN)
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch eO {
	case 0:
		goto d
	case 1:
		goto A
	case 2:
		goto aj
	default:
		goto b
	}
ah:
	gE = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = gH
	goto u
ai:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(E)+604)) = eD
	eE = 2
	*(*uint8)(unsafe.Add(a, uint32(E)+580)) = uint8(eE)
	gC = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(E)+581)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(E)+589)) = gD
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(E)+597)) = uint16(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(E)+599)) = eG
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(eH)
	goto u
aj:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(F)+640)) = eP
	eQ = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+616)) = uint8(eQ)
	gI = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(F)+617)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(F)+625)) = gJ
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(F)+633)) = uint16(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(F)+635)) = eS
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(eT)
	goto d
}
func Fn26308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eG, f, X, b, p, cD, eH, eI, cE, e, C, eJ, eK, eL, ac, L int32
	var g, n, D, k, E, cF, cG, r, bk, au, av, cH, cI, eM, cJ, ad int32
	var cK, aw, aP, cL, ax, cM, eN, cN, bl, cO, cP, cQ, d, Q, F, V int32
	var cR, eO, eP, eQ, eR, eS, eT, eU, eV, eW, s, cS, cT, bm, ae, eX int32
	var cU, bn, cV, bo, ay, bp, eY, cW, bq, eZ, cX, R, br, aQ, N, cY int32
	var cZ, bs, c0, c1, bt, bu, aR, c2, bv, af, e0, c3, bw, az, bx, c4 int32
	var by, e1, c5, bz, e2, c6, ag, ah, ai, aS, bA, Y, G, j, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, t, fb, c7, c8, bB, aj, fc, c9, bC, da int32
	var bD, aA, bE, fd, db, bF, fe, dc, ff, dd, de, df, dg, dh, di, dj int32
	var dk, dl, H, S, dm, aB, dn, bG, do, bH, ak, fg, dp, bI, dq, bJ int32
	var aC, bK, fh, dr, bL, fi, ds, dt, du, dv, W, u, h, bM, o, l int32
	var c, dw, bN, aT, I, i, dx, dy, dz, fj, dA, dB, fk, fl, fm, fn int32
	var fo, fp, fq, fr, v, dC, dD, bO, al, fs, dE, bP, dF, bQ, aD, bR int32
	var ft, dG, bS, fu, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, J, T int32
	var dR, aE, dS, bT, dT, bU, am, fv, dU, bV, dV, bW, aF, bX, fw, dW int32
	var bY, fx, dX, fy, fz, fA, fB, fC, fD, fE, fF, q, aG, aH, dY, bZ int32
	var an, fG, dZ, b0, aI, b1, d0, b2, fH, d1, b3, fI, d2, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, d3, O, fR, U, b4, aU, P, d4, b5, d5, d6 int32
	var b6, b7, aV, d7, b8, ao, fS, d8, b9, aJ, ca, d9, cb, fT, ea, cc int32
	var fU, eb, fV, fW, ec, ed, ee, ef, eg, w, x, K, y, z, A, B int32
	var eh, cd, ce, cf, cg, ch, ci, ap, aq, aK, ar, as, at, Z, ei, ej int32
	var ek, el, em, aL, aW, cj, aM, aX, aY, aN, en, fX, ck, eo, ep, eq int32
	var cl, er, es, et, fY, cm, eu, ev, ew, cn, ex, ey, ez, eA, fZ, aa int32
	var co, aZ, ab, a0, a1, aO, cp, a2, f0, cq, f1, cr, f2, eB, a3, eC int32
	var f3, cs, f4, ct, cu, cv, cw, cx, cy, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, eD, eE, eF, cz, cA, cB, cC, bf, bg, bh, bi, bj int32
	eG = m.G0
	f = eG - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(X)+8))
	p = b + 32
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	eH = *(*int32)(unsafe.Add(a, uint32(p+cD<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = b + 76
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(X)+56))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	ac = eK
	L = eJ
	g = cD
	n = eH
	D = cE
	k = eL
	E = eI - cE
R:
	cF = 0
	cG = base.B2i32(ac != cF) & base.B2i32(cF < E)
	if k&255 != 0 {
		goto S
	}
	if cG == 0 {
		goto T
	}
	ag = ac
	ah = L
	ai = D
	aS = E
U:
	if uint32(C) <= uint32(ah) {
		eD = ag
		eE = ah
		eF = ai
		goto y
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if bA&64512 != 56320 {
		goto V
	}
	Y = ah + 2
	G = ag<<10 + bA
	j = G - 56613888
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(j-e3) < 128 {
		t = 0
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(j-e4) < 128 {
		t = 1
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(j-e5) < 128 {
		t = 2
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(j-e6) < 128 {
		t = 3
		goto f
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(j-e7) < 128 {
		t = 4
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(j-e8) < 128 {
		t = 5
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(j-e9) < 128 {
		t = 6
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(j-fa) {
		goto z
	}
	t = 7
f:
	if uint32(Y) < uint32(C) {
		goto W
	}
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(p+t<<2)))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bB = c8
Y:
	if bB <= 0 {
		goto Z
	}
	aj = bB - 1
aa:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+aj))))
	if fc != t {
		bB = aj
		goto Y
	}
	c9 = aj + 1
	if c9 != 8 {
		goto ab
	}
	bC = 0
ac:
	if c8 != bC {
		goto ad
	}
	dc = aj
ae:
	*(*uint8)(unsafe.Add(a, uint32(dc+e))) = uint8(t)
	w = j - c7 | t<<8 | 57472
	x = t
	K = c7
	y = ai
	z = Y
	A = 1
	B = aS
a:
	eh = 2
	if uint32(eh) <= uint32(B) {
		cm = w
		eu = -2
		ev = x
		ew = K
		cn = y
		ex = z
		ey = A
		ez = B
		goto A
	}
	cd = w
	ce = eh
	cf = x
	cg = y
	ch = z
	ci = A
B:
	aa = cd
	co = ce
	aZ = cf
	ab = cg
	a0 = ch
	a1 = ci
	aO = 1
C:
	cp = X + 76
	a2 = co - aO
	switch a2 - 1 {
	case 0:
		eB = cp
		goto D
	case 1:
		cr = cp
		goto E
	case 2:
		cq = cp
		goto F
	case 3:
		goto af
	default:
	}
ag:
	*(*uint8)(unsafe.Add(a, uint32(X)+63)) = uint8(a2)
	if a2 != 4 {
		goto ah
	}
	a3 = 0
ai:
	eC = 15
	switch aO - 1 {
	case 0:
		ct = ab
		goto G
	case 1:
		cs = ab
		goto H
	case 2:
		goto aj
	default:
		a9 = aZ
		ba = ab
		bb = a0
		bc = a1
		bd = aO
		be = eC
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	bf = a9
	bg = ba
	bh = bb
	bi = bc
	bj = bd
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bh
	m.G0 = f + 16
	return
s:
	bf = g
	bg = cB
	bh = cA
	bi = cC
	bj = cz
	goto r
y:
	cz = eD
	cA = eE
	cB = eF
	cC = 0
	goto s
m:
	a9 = g
	ba = a6
	bb = a5
	bc = a7
	bd = a4
	be = a8
	goto q
t:
	a9 = cu
	ba = cy
	bb = cv
	bc = cw
	bd = 0
	be = cx
	goto q
A:
	eA = 8
	fZ = cm<<(uint(eA)%32) | int32(uint32(cm&65280)>>(uint(eA)%32))
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(fZ)
	ac = 0
	L = ex
	g = ev
	n = ew
	D = cn + 2
	k = ey
	E = eu + ez
	goto R
I:
	fY = int32(uint32(ck) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(fY)
	cm = ck
	eu = eo
	ev = ep
	ew = eq
	cn = cl + 1
	ex = er
	ey = es
	ez = et
	goto A
u:
	en = 4
	if uint32(aN) < uint32(en) {
		aa = aL
		co = en
		aZ = aW
		ab = aM
		a0 = aX
		a1 = aY
		aO = aN
		goto C
	}
	fX = int32(uint32(aL) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(fX)
	ck = aL
	eo = -4
	ep = aW
	eq = cj
	cl = aM + 1
	er = aX
	es = aY
	et = aN
	goto I
J:
	aL = ej
	aW = g
	cj = n
	aM = ek
	aX = el
	aY = 0
	aN = em
	goto u
k:
	ei = 3
	if uint32(Z) < uint32(ei) {
		aa = ap
		co = ei
		aZ = aq
		ab = ar
		a0 = as
		a1 = at
		aO = Z
		goto C
	}
	ck = ap
	eo = -3
	ep = aq
	eq = aK
	cl = ar
	er = as
	es = at
	et = Z
	goto I
K:
	a9 = g
	ba = ee
	bb = ef
	bc = eg
	bd = ed
	be = 12
	goto q
L:
	W = ac
	u = L
	h = D
	bM = dv
	o = E
M:
	if bM == 0 {
		goto ak
	}
	if uint32(C) <= uint32(u) {
		cz = W
		cA = u
		cB = h
		cC = k
		goto s
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bN&64512 != 56320 {
		goto al
	}
	aT = u + 2
	I = W<<10 + bN
	i = I - 56613888
	dx = i - n
	if 128 <= uint32(dx) {
		goto am
	}
	dy = aT
	dz = dx
an:
	fj = dz | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fj)
	dA = dy
ao:
	dB = 1
	W = 0
	u = dA
	h = h + dB
	bM = 0
	o = o - dB
	goto M
ap:
	dv = 1
	goto L
S:
	if cG != 0 {
		goto ap
	}
	dv = 0
	goto L
aq:
	du = 2
	cd = ax
	ce = du
	cf = g
	cg = aw + du
	ch = aP + 4
	ci = r
	goto B
ar:
	dt = 2
	cu = g
	cv = L + bl + dt
	cw = r
	cx = bk
	cy = bl + D + dt
	goto t
as:
	ap = d | 15728640
	aq = g
	aK = n
	ar = Q
	as = F
	at = r
	Z = V
	goto k
T:
	if uint32(C) <= uint32(L) {
		eD = ac
		eE = L
		eF = D
		goto y
	}
	r = 0
	bk = 15
	if E <= r {
		a4 = ac
		a5 = L
		a6 = D
		a7 = r
		a8 = bk
		goto m
	}
	au = L + 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	cH = av - 13312
	if uint32(cH) <= 41983 {
		goto at
	}
	d = av
	Q = D
	F = au
	V = E
	cR = cH
au:
	if 48896 <= uint32(cR) {
		goto av
	}
	if 57343 < uint32(d) {
		goto as
	}
	if d&1024 != 0 {
		ed = d
		ee = Q
		ef = F
		eg = r
		goto K
	}
	ag = d
	ah = F
	ai = Q
	aS = V
	goto U
at:
	if E == 1 {
		goto aw
	}
	cI = 8
	eM = av<<(uint(cI)%32) | int32(uint32(av)>>(uint(cI)%32))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(eM)
	cJ = D + 2
	if uint32(C) <= uint32(au) {
		goto ax
	}
	if E < 3 {
		goto ay
	}
	ad = 0
	cK = E + 2
az:
	aw = ad + D
	aP = L + ad
	cL = aP + 4
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aP+2))))
	cM = ax - 13312
	if 41983 < uint32(cM) {
		goto aA
	}
	if ad == E-3 {
		goto aq
	}
	eN = int32(uint32(ax) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aw+2))) = uint8(eN)
	*(*uint8)(unsafe.Add(a, uint32(aw+3))) = uint8(ax)
	if uint32(cL) < uint32(C) {
		goto aB
	}
	cP = 4
	bf = g
	bg = aw + cP
	bh = aP + cP
	bi = r
	bj = 0
	goto r
aw:
	cd = av
	ce = 2
	cf = g
	cg = D
	ch = au
	ci = r
	goto B
ax:
	bf = g
	bg = cJ
	bh = au
	bi = r
	bj = 0
	goto r
ay:
	cu = g
	cv = au
	cw = r
	cx = bk
	cy = cJ
	goto t
aA:
	cQ = 2
	d = ax
	Q = aw + cQ
	F = cL
	V = E - ad - cQ
	cR = cM
	goto au
aB:
	cN = 2
	bl = ad + cN
	cO = cK - cN
	if cO < 5 {
		goto ar
	}
	ad = bl
	cK = cO
	goto az
av:
	if uint32(F) < uint32(C) {
		goto aC
	}
aD:
	if 10 <= uint32((d-48)&65535) {
		goto aE
	}
aF:
	w = g&255<<8 + 57344 | d
	x = g
	K = n
	y = Q
	z = F
	A = 1
	B = V
	goto a
aC:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32((eO-13312)&65535) < 41984 {
		w = d
		x = g
		K = n
		y = Q
		z = F
		A = r
		B = V
		goto a
	}
	goto aD
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(d-eP) < 128 {
		s = 0
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(d-eQ) < 128 {
		s = 1
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(d-eR) < 128 {
		s = 2
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(d-eS) < 128 {
		s = 3
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(d-eT) < 128 {
		s = 4
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(d-eU) < 128 {
		s = 5
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(d-eV) < 128 {
		s = 6
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(d-eW) {
		goto aH
	}
	s = 7
g:
	cS = *(*int32)(unsafe.Add(a, uint32(p+s<<2)))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bm = cT
aI:
	if bm <= 0 {
		goto aJ
	}
	ae = bm - 1
aK:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e+ae))))
	if eX != s {
		bm = ae
		goto aI
	}
	cU = ae + 1
	if cU != 8 {
		goto aL
	}
	bn = 0
aM:
	if cT != bn {
		goto aN
	}
	cX = ae
aO:
	*(*uint8)(unsafe.Add(a, uint32(cX+e))) = uint8(s)
	w = d - cS | s<<8 | 57472
	x = s
	K = cS
	y = Q
	z = F
	A = 1
	B = V
	goto a
aE:
	if 25 < uint32((d&65503-65)&65535) {
		goto aG
	}
	goto aF
aH:
	R = f + 12
	if uint32(d-192) <= 127 {
		goto aP
	}
	if uint32(d-592) < 128 {
		goto aQ
	}
	if uint32(d-880) < 128 {
		goto aR
	}
	if uint32(d-1328) < 128 {
		goto aS
	}
	if uint32(d-12352) < 128 {
		goto aT
	}
	if uint32(d-12448) < 128 {
		goto aU
	}
	if uint32(d-65376) < 128 {
		goto aV
	}
	br = -1
	if uint32(d) < 128 {
		aQ = br
		goto n
	}
	if uint32(d-118784) < 12288 {
		goto N
	}
	if uint32(d) < 13312 {
		goto N
	}
	if d&-16384 != 65536 {
		goto aW
	}
N:
	*(*int32)(unsafe.Add(a, uint32(R))) = d & 130944
	N = int32(uint32(d) >> 7)
b:
	if N < 0 {
		w = d
		x = g
		K = n
		y = Q
		z = F
		A = r
		B = V
		goto a
	}
	cY = 1
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+cZ))))
	c0 = cZ + cY
	if c0&255 != 8 {
		goto aX
	}
	c1 = 0
aY:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(c1)
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(p+bs<<2))) = bt
	bu = base.I32_extend8_s(bs)
	aR = b + 76
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bv = c2
aZ:
	if bv <= 0 {
		goto a0
	}
	af = bv - 1
a1:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+af))))
	if e0 != bu&255 {
		bv = af
		goto aZ
	}
	c3 = af + 1
	if c3 != 8 {
		goto a2
	}
	bw = 0
a3:
	if c2 != bw {
		goto a4
	}
	c6 = af
a5:
	*(*uint8)(unsafe.Add(a, uint32(c6+aR))) = uint8(bu)
	ap = d - bt | (bs<<16 + 15204352 | N<<8) | 128
	aq = bu
	aK = bt
	ar = Q
	as = F
	at = cY
	Z = V
	goto k
aJ:
	ae = 7
	goto aK
aL:
	bn = cU
	goto aM
aN:
	bo = ae
	bp = bn
	cV = bo
	ay = bp
a6:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	*(*uint8)(unsafe.Add(a, uint32(cV+e))) = uint8(eY)
	cW = ay + 1
	if cW != 8 {
		goto a7
	}
	bq = 0
a8:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bq != eZ {
		bo = ay
		bp = bq
		cV = bo
		ay = bp
		goto a6
	}
	cX = ay
	goto aO
a7:
	bq = cW
	goto a8
aP:
	*(*int32)(unsafe.Add(a, uint32(R))) = 192
	N = 249
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(R))) = 592
	N = 250
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(R))) = 880
	N = 251
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(R))) = 1328
	N = 252
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(R))) = 12352
	N = 253
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(R))) = 12448
	N = 254
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(R))) = 65376
	N = 255
	goto b
n:
	N = aQ
	goto b
aW:
	if d == 65279 {
		aQ = br
		goto n
	}
	if 8175 < uint32(d-57344) {
		aQ = br
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d & 65408
	aQ = int32(uint32(d-44032) >> 7)
	goto n
aX:
	c1 = c0
	goto aY
a0:
	af = 7
	goto a1
a2:
	bw = c3
	goto a3
a4:
	bx = bw
	by = af
	az = bx
	c4 = by
a9:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+az))))
	*(*uint8)(unsafe.Add(a, uint32(c4+aR))) = uint8(e1)
	c5 = az + 1
	if c5 != 8 {
		goto ba
	}
	bz = 0
bb:
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bz != e2 {
		bx = bz
		by = az
		az = bx
		c4 = by
		goto a9
	}
	c6 = az
	goto a5
ba:
	bz = c5
	goto bb
V:
	a4 = ag
	a5 = ah
	a6 = ai
	a7 = 0
	a8 = 12
	goto m
z:
	if uint32(C) <= uint32(Y) {
		goto l
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ff != ag&65535 {
		goto l
	}
	if uint32(G-56614080) <= 127 {
		goto bc
	}
	if uint32(G-56614480) < 128 {
		goto bd
	}
	if uint32(G-56614768) < 128 {
		goto be
	}
	if uint32(G-56615216) < 128 {
		goto bf
	}
	if uint32(G-56626240) < 128 {
		goto bg
	}
	if uint32(G-56626336) < 128 {
		goto bh
	}
	if uint32(G-56679264) < 128 {
		goto bi
	}
	if uint32(j) < 128 {
		goto l
	}
	if uint32(G-56732672) < 12288 {
		goto O
	}
	if uint32(j) < 13312 {
		goto O
	}
	if j&-16384 != 65536 {
		goto bj
	}
O:
	dk = j & 130944
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dk
	H = dk
	S = int32(uint32(j) >> 7)
c:
	dm = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e+dm))))
	*(*int32)(unsafe.Add(a, uint32(p+aB<<2))) = H
	dn = dm + 1
	if dn&255 != 8 {
		goto bk
	}
	bG = 0
bl:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bG)
	do = base.I32_extend8_s(bG)
	bH = do
bm:
	if bH <= 0 {
		goto bn
	}
	ak = bH - 1
bo:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e+ak))))
	if fg != aB {
		bH = ak
		goto bm
	}
	dp = ak + 1
	if dp != 8 {
		goto bp
	}
	bI = 0
bq:
	if do != bI {
		goto br
	}
	ds = ak
bs:
	*(*uint8)(unsafe.Add(a, uint32(ds+e))) = uint8(aB)
	aL = j - H | (S<<8 + 268304384 | aB<<21) | -251658112
	aW = aB
	cj = H
	aM = ai
	aX = Y
	aY = 1
	aN = aS
	goto u
W:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if uint32((fb-13312)&65535) < 41984 {
		goto z
	}
	goto X
Z:
	aj = 7
	goto aa
ab:
	bC = c9
	goto ac
ad:
	bD = aj
	bE = bC
	da = bD
	aA = bE
bt:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e+aA))))
	*(*uint8)(unsafe.Add(a, uint32(da+e))) = uint8(fd)
	db = aA + 1
	if db != 8 {
		goto bu
	}
	bF = 0
bv:
	fe = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bF != fe {
		bD = aA
		bE = bF
		da = bD
		aA = bE
		goto bt
	}
	dc = aA
	goto ae
bu:
	bF = db
	goto bv
l:
	ej = ag<<16 | bA
	ek = ai
	el = Y
	em = aS
	goto J
bc:
	dd = 192
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dd
	H = dd
	S = 249
	goto c
bd:
	de = 592
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = de
	H = de
	S = 250
	goto c
be:
	df = 880
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = df
	H = df
	S = 251
	goto c
bf:
	dg = 1328
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dg
	H = dg
	S = 252
	goto c
bg:
	dh = 12352
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dh
	H = dh
	S = 253
	goto c
bh:
	di = 12448
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = di
	H = di
	S = 254
	goto c
bi:
	dj = 65376
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dj
	H = dj
	S = 255
	goto c
bj:
	if j == 65279 {
		goto l
	}
	if 8175 < uint32(G-56671232) {
		goto l
	}
	dl = j & 65408
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dl
	H = dl
	S = int32(uint32(G-56657920) >> 7)
	goto c
bk:
	bG = dn
	goto bl
bn:
	ak = 7
	goto bo
bp:
	bI = dp
	goto bq
br:
	bJ = ak
	bK = bI
	dq = bJ
	aC = bK
bw:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e+aC))))
	*(*uint8)(unsafe.Add(a, uint32(dq+e))) = uint8(fh)
	dr = aC + 1
	if dr != 8 {
		goto bx
	}
	bL = 0
by:
	fi = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bL != fi {
		bJ = aC
		bK = bL
		dq = bJ
		aC = bK
		goto bw
	}
	ds = aC
	goto bs
bx:
	bL = dr
	goto by
v:
	w = q<<8 + 384 | (c - aG)
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
o:
	ap = c | 917504
	aq = g
	aK = n
	ar = h
	as = l
	at = k
	Z = o
	goto k
w:
	fW = 15
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fW)
	ec = 1
	ej = W<<16 | bN
	ek = h + ec
	el = aT
	em = o - ec
	goto J
bz:
	if uint32(c) <= 159 {
		goto bA
	}
	if c == 65279 {
		goto o
	}
	if 65520 <= uint32(c) {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c-fy) < 128 {
		q = 0
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(c-fz) < 128 {
		q = 1
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(c-fA) < 128 {
		q = 2
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(c-fB) < 128 {
		q = 3
		goto h
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(c-fC) < 128 {
		q = 4
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c-fD) < 128 {
		q = 5
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(c-fE) < 128 {
		q = 6
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(c-fF) {
		goto bB
	}
	q = 7
h:
	aG = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(C) <= uint32(l) {
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(aG+127) < uint32(aH) {
		goto v
	}
	if uint32(aG) <= uint32(aH) {
		goto x
	}
	if 127 < uint32(aH) {
		goto v
	}
	if 31 < uint32(aH) {
		goto x
	}
	if int32(1)<<(uint(aH)%32)&9729 == 0 {
		goto v
	}
x:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bZ = dY
bC:
	if bZ <= 0 {
		goto bD
	}
	an = bZ - 1
bE:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(e+an))))
	if fG != q {
		bZ = an
		goto bC
	}
	dZ = an + 1
	if dZ != 8 {
		goto bF
	}
	b0 = 0
bG:
	if dY != b0 {
		goto bH
	}
	d2 = an
bI:
	*(*uint8)(unsafe.Add(a, uint32(d2+e))) = uint8(q)
	w = c - aG | q<<8 | 4224
	x = q
	K = aG
	y = h
	z = l
	A = k
	B = o
	goto a
am:
	fk = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(i-fk) < 128 {
		v = 0
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(i-fl) < 128 {
		v = 1
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(i-fm) < 128 {
		v = 2
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(i-fn) < 128 {
		v = 3
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(i-fo) < 128 {
		v = 4
		goto i
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(i-fp) < 128 {
		v = 5
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(i-fq) < 128 {
		v = 6
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(i-fr) {
		goto bJ
	}
	v = 7
i:
	dC = *(*int32)(unsafe.Add(a, uint32(p+v<<2)))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bO = dD
bK:
	if bO <= 0 {
		goto bL
	}
	al = bO - 1
bM:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(e+al))))
	if fs != v {
		bO = al
		goto bK
	}
	dE = al + 1
	if dE != 8 {
		goto bN
	}
	bP = 0
bO:
	if dD != bP {
		goto bP
	}
	dH = al
bQ:
	*(*uint8)(unsafe.Add(a, uint32(dH+e))) = uint8(v)
	w = i - dC | v<<8 | 4224
	x = v
	K = dC
	y = h
	z = aT
	A = k
	B = o
	goto a
ak:
	if uint32(C) <= uint32(u) {
		cz = W
		cA = u
		cB = h
		cC = k
		goto s
	}
	if o <= 0 {
		goto bR
	}
	l = u + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if 95 < uint32((c-32)&65535) {
		goto bS
	}
bT:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	dA = l
	goto ao
bR:
	a4 = W
	a5 = u
	a6 = h
	a7 = k
	a8 = 15
	goto m
bU:
	dw = c - n
	if uint32(dw) < 128 {
		dy = l
		dz = dw
		goto an
	}
	if c&63488 != 55296 {
		goto bz
	}
	if c&1024 != 0 {
		ed = c
		ee = h
		ef = l
		eg = k
		goto K
	}
	W = c
	u = l
	bM = 1
	goto M
bV:
	w = c | 256
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
bS:
	if 31 < uint32(c) {
		goto bU
	}
	if int32(1)<<(uint(c)%32)&9729 == 0 {
		goto bV
	}
	goto bT
al:
	a4 = W
	a5 = u
	a6 = h
	a7 = k
	a8 = 12
	goto m
bJ:
	if uint32(I-56614080) <= 127 {
		goto bW
	}
	if uint32(I-56614480) < 128 {
		goto bX
	}
	if uint32(I-56614768) < 128 {
		goto bY
	}
	if uint32(I-56615216) < 128 {
		goto bZ
	}
	if uint32(I-56626240) < 128 {
		goto b0
	}
	if uint32(I-56626336) < 128 {
		goto b1
	}
	if uint32(I-56679264) < 128 {
		goto b2
	}
	if uint32(i) < 128 {
		goto w
	}
	if uint32(I-56732672) < 12288 {
		goto P
	}
	if uint32(i) < 13312 {
		goto P
	}
	if i&-16384 != 65536 {
		goto b3
	}
P:
	dP = i & 130944
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dP
	J = dP
	T = int32(uint32(i) >> 7)
d:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+dR))))
	*(*int32)(unsafe.Add(a, uint32(p+aE<<2))) = J
	dS = dR + 1
	if dS&255 != 8 {
		goto b4
	}
	bT = 0
b5:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bT)
	dT = base.I32_extend8_s(bT)
	bU = dT
b6:
	if bU <= 0 {
		goto b7
	}
	am = bU - 1
b8:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(e+am))))
	if fv != aE {
		bU = am
		goto b6
	}
	dU = am + 1
	if dU != 8 {
		goto b9
	}
	bV = 0
ca:
	if dT != bV {
		goto cb
	}
	dX = am
cc:
	*(*uint8)(unsafe.Add(a, uint32(dX+e))) = uint8(aE)
	aL = i - J | (T<<8 - 131072 | aE<<21) | 184549504
	aW = aE
	cj = J
	aM = h
	aX = aT
	aY = k
	aN = o
	goto u
bL:
	al = 7
	goto bM
bN:
	bP = dE
	goto bO
bP:
	bQ = al
	bR = bP
	dF = bQ
	aD = bR
cd:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e+aD))))
	*(*uint8)(unsafe.Add(a, uint32(dF+e))) = uint8(ft)
	dG = aD + 1
	if dG != 8 {
		goto ce
	}
	bS = 0
cf:
	fu = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bS != fu {
		bQ = aD
		bR = bS
		dF = bQ
		aD = bR
		goto cd
	}
	dH = aD
	goto bQ
ce:
	bS = dG
	goto cf
bW:
	dI = 192
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dI
	J = dI
	T = 249
	goto d
bX:
	dJ = 592
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dJ
	J = dJ
	T = 250
	goto d
bY:
	dK = 880
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dK
	J = dK
	T = 251
	goto d
bZ:
	dL = 1328
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dL
	J = dL
	T = 252
	goto d
b0:
	dM = 12352
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dM
	J = dM
	T = 253
	goto d
b1:
	dN = 12448
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dN
	J = dN
	T = 254
	goto d
b2:
	dO = 65376
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dO
	J = dO
	T = 255
	goto d
b3:
	if i == 65279 {
		goto w
	}
	if 8175 < uint32(I-56671232) {
		goto w
	}
	dQ = i & 65408
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dQ
	J = dQ
	T = int32(uint32(I-56657920) >> 7)
	goto d
b4:
	bT = dS
	goto b5
b7:
	am = 7
	goto b8
b9:
	bV = dU
	goto ca
cb:
	bW = am
	bX = bV
	dV = bW
	aF = bX
cg:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(e+aF))))
	*(*uint8)(unsafe.Add(a, uint32(dV+e))) = uint8(fw)
	dW = aF + 1
	if dW != 8 {
		goto ch
	}
	bY = 0
ci:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bY != fx {
		bW = aF
		bX = bY
		dV = bW
		aF = bX
		goto cg
	}
	dX = aF
	goto cc
ch:
	bY = dW
	goto ci
bA:
	w = c&127 | 512
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
bB:
	fJ = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(c-fJ) < 128 {
		goto cj
	}
	fK = *(*int32)(unsafe.Add(a, _consts[209]))
	if uint32(c-fK) < 128 {
		goto ck
	}
	fL = *(*int32)(unsafe.Add(a, _consts[210]))
	if uint32(c-fL) < 128 {
		goto cl
	}
	fM = *(*int32)(unsafe.Add(a, _consts[211]))
	if uint32(c-fM) < 128 {
		goto cm
	}
	fN = *(*int32)(unsafe.Add(a, _consts[212]))
	if uint32(c-fN) < 128 {
		goto cn
	}
	fO = *(*int32)(unsafe.Add(a, _consts[213]))
	if uint32(c-fO) < 128 {
		goto co
	}
	fP = *(*int32)(unsafe.Add(a, _consts[214]))
	if uint32(c-fP) < 128 {
		goto cp
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[215]))
	if uint32(c-fQ) < 128 {
		goto cq
	}
	d3 = -1
cr:
	O = d3
j:
	if 0 <= O {
		goto cs
	}
	U = f + 12
	if uint32(c-192) <= 127 {
		goto ct
	}
	if uint32(c-592) < 128 {
		goto cu
	}
	if uint32(c-880) < 128 {
		goto cv
	}
	if uint32(c-1328) < 128 {
		goto cw
	}
	if uint32(c-12352) < 128 {
		goto cx
	}
	if uint32(c-12448) < 128 {
		goto cy
	}
	if uint32(c-65376) < 128 {
		goto cz
	}
	b4 = -1
	if uint32(c) < 128 {
		aU = b4
		goto p
	}
	if uint32(c-118784) < 12288 {
		goto Q
	}
	if uint32(c) < 13312 {
		goto Q
	}
	if c&-16384 != 65536 {
		goto cA
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(U))) = c & 130944
	P = int32(uint32(c) >> 7)
e:
	if 0 <= P {
		goto cB
	}
	if 41983 < uint32((c-13312)&65535) {
		goto o
	}
	if uint32(l) < uint32(C) {
		goto cC
	}
cD:
	ap = c | 983040
	aq = g
	aK = n
	ar = h
	as = l
	at = 0
	Z = o
	goto k
bD:
	an = 7
	goto bE
bF:
	b0 = dZ
	goto bG
bH:
	b1 = b0
	b2 = an
	aI = b1
	d0 = b2
cE:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e+aI))))
	*(*uint8)(unsafe.Add(a, uint32(d0+e))) = uint8(fH)
	d1 = aI + 1
	if d1 != 8 {
		goto cF
	}
	b3 = 0
cG:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if b3 != fI {
		b1 = b3
		b2 = aI
		aI = b1
		d0 = b2
		goto cE
	}
	d2 = aI
	goto bI
cF:
	b3 = d1
	goto cG
cj:
	O = 0
	goto j
ck:
	O = 1
	goto j
cl:
	O = 2
	goto j
cm:
	O = 3
	goto j
cn:
	O = 4
	goto j
co:
	O = 5
	goto j
cp:
	O = 6
	goto j
cq:
	d3 = 7
	goto cr
cs:
	fR = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[208])))
	w = O<<8 + 256 | (c - fR)
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
ct:
	*(*int32)(unsafe.Add(a, uint32(U))) = 192
	P = 249
	goto e
cu:
	*(*int32)(unsafe.Add(a, uint32(U))) = 592
	P = 250
	goto e
cv:
	*(*int32)(unsafe.Add(a, uint32(U))) = 880
	P = 251
	goto e
cw:
	*(*int32)(unsafe.Add(a, uint32(U))) = 1328
	P = 252
	goto e
cx:
	*(*int32)(unsafe.Add(a, uint32(U))) = 12352
	P = 253
	goto e
cy:
	*(*int32)(unsafe.Add(a, uint32(U))) = 12448
	P = 254
	goto e
cz:
	*(*int32)(unsafe.Add(a, uint32(U))) = 65376
	P = 255
	goto e
p:
	P = aU
	goto e
cA:
	if c == 65279 {
		aU = b4
		goto p
	}
	if 8175 < uint32(c-57344) {
		aU = b4
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c & 65408
	aU = int32(uint32(c-44032) >> 7)
	goto p
cB:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+d4))))
	d5 = d4 + 1
	if d5&255 != 8 {
		goto cH
	}
	d6 = 0
cI:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(d6)
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(p+b5<<2))) = b6
	b7 = base.I32_extend8_s(b5)
	aV = b + 76
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	b8 = d7
cJ:
	if b8 <= 0 {
		goto cK
	}
	ao = b8 - 1
cL:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ao))))
	if fS != b7&255 {
		b8 = ao
		goto cJ
	}
	d8 = ao + 1
	if d8 != 8 {
		goto cM
	}
	b9 = 0
cN:
	if d7 != b9 {
		goto cO
	}
	eb = ao
cP:
	*(*uint8)(unsafe.Add(a, uint32(eb+aV))) = uint8(b7)
	ap = c - b6 | (b5<<16 + 1572864 | P<<8) | 128
	aq = b7
	aK = b6
	ar = h
	as = l
	at = k
	Z = o
	goto k
cH:
	d6 = d5
	goto cI
cK:
	ao = 7
	goto cL
cM:
	b9 = d8
	goto cN
cO:
	ca = b9
	cb = ao
	aJ = ca
	d9 = cb
cQ:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aV+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(d9+aV))) = uint8(fT)
	ea = aJ + 1
	if ea != 8 {
		goto cR
	}
	cc = 0
cS:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if cc != fU {
		ca = cc
		cb = aJ
		aJ = ca
		d9 = cb
		goto cQ
	}
	eb = aJ
	goto cP
cR:
	cc = ea
	goto cS
cC:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if 41983 < uint32((fV-13312)&65535) {
		goto o
	}
	goto cD
D:
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(aa)
	goto ag
E:
	f2 = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(f2)
	eB = cr + 1
	goto D
F:
	f1 = int32(uint32(aa) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(f1)
	cr = cq + 1
	goto E
af:
	f0 = int32(uint32(aa) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(X)+76)) = uint8(f0)
	cq = X + 77
	goto F
ah:
	a3 = int32(uint32(aa) >> (uint(a2<<3) % 32))
	goto ai
G:
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(a3)
	cu = aZ
	cv = a0
	cw = a1
	cx = eC
	cy = ct + 1
	goto t
H:
	f4 = int32(uint32(a3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(f4)
	ct = cs + 1
	goto G
aj:
	f3 = int32(uint32(a3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(f3)
	cs = ab + 1
	goto H
}
func Fn27828(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bi, ew, g, bj, l, bk, ap, bl, f, P, ex, b, bm, bn, bo, v int32
	var w, j, x, bp, aq, bq, br, Q, ar, R, bs, ey, ez, S, as, bt int32
	var eA, d, at, bu, y, au, bv, T, U, bw, bx, by, av, aw, bz, bA int32
	var bB, bC, bD, c, bE, bF, V, W, bG, bH, X, bI, bJ, bK, bL, bM int32
	var bN, z, A, ax, eB, bO, bP, bQ, bR, eC, ay, Y, az, bS, Z, B int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, aA, b1, aB, b2, b3, b4, b5, b6 int32
	var aa, b7, b8, eD, aC, b9, ca, cb, cc, cd, C, r, D, ce, cf, cg int32
	var s, ch, ci, cj, eE, aD, eF, eG, eH, aE, ck, cl, cm, cn, aF, co int32
	var cp, eI, cq, cr, cs, aG, ct, cu, cv, cw, eJ, aH, cx, aI, eK, aJ int32
	var aK, cy, ab, eL, cz, ac, ad, cA, cB, cC, aL, aM, cD, k, cE, cF int32
	var cG, cH, E, cI, cJ, aN, cK, e, h, cL, cM, cN, cO, F, eM, ae int32
	var af, ag, cP, eN, cQ, eO, cR, ah, ai, aO, aj, cS, cT, cU, aP, o int32
	var cV, ak, aQ, cW, al, cX, cY, cZ, aR, c0, c1, c2, c3, c4, aS, t int32
	var c5, c6, c7, c8, u, aT, c9, da, aU, db, dc, dd, i int32
	var p int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt float64
	var du, dv, dw, dx, dy, dz, dA, dB, q, am, dC, aV, dD, G, dE, aW float64
	var dF, aX, dG, dH, aY, aZ, a0, dI, dJ, dK, dL, dM, dN, eP, dO, dP float64
	var dQ, dR, dS, eQ, eR, eS, eT, a1, dT, eU, eV, a2, a3, a4, dU, dV float64
	var dW, eW, dX, dY, eX, a5, a6, dZ, eY, H, d0, d1, I, d2, d3, J float64
	var d4, a7, d5, d6, K, n, d7, d8, eZ, e0, e1, e2, a8, d9, e3, e4 float64
	var a9, ea, eb, L, an, ba, ec, ed, N, bb, ee, bc, ef, eg, eh, e5 float64
	var e6, e7, e8, e9, fa, fb, fc, bd, ei, ej, fd, fe, ek, be, el, ff float64
	var em, bf, en, fg, fh, fi, fj, eo, O, ep, fk, bg, eq, fl, fm, fn float64
	var fo, bh, er, es, fp, et, ao, eu, ev, fq, fr float64
	bi = 0
	ew = m.G0
	g = ew - 48
	m.G0 = g
	p = base.I64_reinterpret_f64(l0)
	bj = base.I32_wrap_i64(int64(uint64(p) >> 32))
	l = bj & 2147483647
	if uint32(l) <= 1074752122 {
		goto t
	}
	if uint32(l) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(l) {
		goto v
	}
g:
	q = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	am = base.F64_add(l0, base.F64_mul(q, float64(-1.5707963267341256)))
	dC = base.F64_mul(q, float64(6.077100506506192e-11))
	aV = base.F64_sub(am, dC)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aV
	bk = int32(uint32(l) >> 20)
	if bk-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aV))>>52))&2047 < 17 {
		aY = aV
		aZ = am
		a0 = dC
		goto i
	}
	dD = base.F64_mul(q, float64(6.077100506303966e-11))
	G = base.F64_sub(am, dD)
	dE = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(am, G), dD))
	aW = base.F64_sub(G, dE)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	if bk-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 50 {
		goto w
	}
	dF = base.F64_mul(q, float64(2.0222662487111665e-21))
	aX = base.F64_sub(G, dF)
	dG = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(G, aX), dF))
	dH = base.F64_sub(aX, dG)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dH
	aY = dH
	aZ = aX
	a0 = dG
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(aZ, aY), a0)
	i = base.I32_trunc_sat_f64_s(q)
a:
	m.G0 = g + 48
	return i
v:
	if 2146435072 <= uint32(l) {
		goto x
	}
	dJ = base.F64_reinterpret_i64(p&4503599627370495 | 4710765210229538816)
	dK = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dJ))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = dK
	dL = float64(1.6777216e+07)
	dM = base.F64_mul(base.F64_sub(dJ, dK), dL)
	dN = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dM))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dN
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_mul(base.F64_sub(dM, dN), dL)
	ap = g + 32
	bl = 4
y:
	f = bl - 1
	eP = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_eq(eP, float64(0)) != 0 {
		ap = ap - 8
		bl = f
		goto y
	}
	P = g + 16
	ex = m.G0
	b = ex - 560
	m.G0 = b
	bm = int32(uint32(l)>>20) - 1046
	bn = base.I32_div_s(bm-3, int32(24))
	bo = 0
	if bo < bn {
		goto z
	}
	v = bo
A:
	w = bm + v*-24
	j = *(*int32)(unsafe.Add(a, _consts[216]))
	x = f - 1
	bp = j + x
	if bp < 0 {
		goto j
	}
	aq = v - x
	if bp != 0 {
		goto B
	}
	as = aq
	bt = bi
C:
	if as < 0 {
		goto D
	}
	eA = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[217])))
	dQ = base.F64_convert_i32_s(eA)
E:
	*(*float64)(unsafe.Add(a, uint32(b+320+bt<<3))) = dQ
j:
	d = w - 24
	at = 0
	if at < j {
		goto F
	}
	bu = at
G:
	y = at
	au = f<<3 + b + 304
H:
	if f <= 0 {
		goto I
	}
	bv = 0
	dR = float64(0)
	if x != 0 {
		goto J
	}
	dT = dR
	aw = bv
K:
	bz = 3
	eU = *(*float64)(unsafe.Add(a, uint32(P+aw<<(uint(bz)%32))))
	eV = *(*float64)(unsafe.Add(a, uint32(b+320+(y+x-aw)<<(uint(bz)%32))))
	a2 = base.F64_add(base.F64_mul(eU, eV), dT)
k:
	*(*float64)(unsafe.Add(a, uint32(b+y<<3))) = a2
	if y != bu {
		y = y + 1
		au = au + 8
		goto H
	}
	bA = 1
	bB = 48 - w
	bC = b + 476
	bD = 2
	c = j
L:
	bE = c << 3
	a3 = *(*float64)(unsafe.Add(a, uint32(b+bE)))
	if c <= 0 {
		H = a3
		goto l
	}
	bF = 0
	if c == 1 {
		goto M
	}
	a4 = a3
	V = bE + (b - 16)
	W = b + 480
	bG = bF
N:
	dU = float64(5.960464477539063e-08)
	dV = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a4, dU)))
	dW = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(W))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dV, dW), a4))
	bH = 8
	eW = *(*float64)(unsafe.Add(a, uint32(V+bH)))
	dX = base.F64_add(eW, dV)
	dY = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dX, dU)))
	*(*int32)(unsafe.Add(a, uint32(W+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dY, dW), dX))
	eX = *(*float64)(unsafe.Add(a, uint32(V)))
	a5 = base.F64_add(eX, dY)
	X = bG + 2
	if c&2147483646 != X {
		a4 = a5
		V = V - 16
		W = W + bH
		bG = X
		goto N
	}
	if c&1 == 0 {
		H = a5
		goto l
	}
	a6 = a5
	bI = X
	bJ = c - X
O:
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a6, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, float64(-1.6777216e+07)), a6))
	eY = *(*float64)(unsafe.Add(a, uint32(b+bJ<<3-8)))
	H = base.F64_add(eY, dZ)
l:
	if 1024 <= d {
		goto P
	}
	if -1023 < d {
		I = H
		z = d
		goto b
	}
	d1 = base.F64_mul(H, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto Q
	}
	bM = -2960
	if uint32(d) <= uint32(bM) {
		goto R
	}
	bN = d
S:
	I = base.F64_mul(d1, float64(2.004168360008973e-292))
	z = bN + 1938
b:
	d2 = base.F64_mul(I, base.F64_reinterpret_i64(base.I64_extend_i32_u(z+1023)<<52))
	d3 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d2, float64(0.125))), float64(-8)), d2)
	A = base.I32_trunc_sat_f64_s(d3)
	J = base.F64_sub(d3, base.F64_convert_i32_s(A))
	ax = 0
	eB = base.B2i32(d <= ax)
	if eB == ax {
		goto T
	}
	if d != 0 {
		goto U
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c<<2+b+476)))
	ay = A
	Y = eC >> 23
V:
	if Y <= 0 {
		n = J
		r = Y
		D = ay
		goto c
	}
	az = Y
	bS = ay
W:
	if c <= 0 {
		aa = 1
		goto h
	}
	Z = 0
	if c != 1 {
		goto X
	}
	b2 = Z
	b3 = Z
Y:
	b4 = b + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		aa = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	aa = 0
h:
	if d <= ax {
		goto m
	}
	switch d - bA {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aC = bS + 1
	if az != 2 {
		n = J
		r = az
		D = aC
		goto c
	}
	d4 = base.F64_sub(float64(1), J)
	b9 = 2
	if aa != 0 {
		n = d4
		r = b9
		D = aC
		goto c
	}
	a7 = float64(1)
	if 1024 <= d {
		goto ac
	}
	if -1023 < d {
		K = a7
		C = d
		goto d
	}
	d6 = base.F64_mul(a7, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto ad
	}
	cc = -2960
	if uint32(d) <= uint32(cc) {
		goto ae
	}
	cd = d
af:
	K = base.F64_mul(d6, float64(2.004168360008973e-292))
	C = cd + 1938
d:
	n = base.F64_sub(d4, base.F64_mul(K, base.F64_reinterpret_i64(base.I64_extend_i32_u(C+1023)<<52)))
	r = b9
	D = aC
c:
	if base.F64_eq(n, float64(0)) != 0 {
		goto ag
	}
	k = 24 - w
	if 1024 <= k {
		goto ah
	}
	if -1023 < k {
		L = n
		E = k
		goto e
	}
	eb = base.F64_mul(n, float64(2.004168360008973e-292))
	if 4294965304 < uint32(k) {
		goto ai
	}
	cG = -2960
	if uint32(k) <= uint32(cG) {
		goto aj
	}
	cH = k
ak:
	L = base.F64_mul(eb, float64(2.004168360008973e-292))
	E = cH + 1938
e:
	an = base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(E+1023)<<52))
	if base.F64_ge(an, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(an)
	aN = c
	cK = d
am:
	*(*int32)(unsafe.Add(a, uint32(b+480+aN<<2))) = cJ
	e = aN
	h = cK
an:
	if 0 <= e {
		goto ao
	}
ap:
	if e < 0 {
		goto aq
	}
	cZ = (e + 1) & 3
	if cZ == 0 {
		goto ar
	}
	el = float64(0)
	aR = b + 160 + e<<3
	c0 = e
	c1 = cZ
as:
	c2 = 1
	c3 = c0 - c2
	ff = *(*float64)(unsafe.Add(a, uint32(aR)))
	em = base.F64_add(el, ff)
	c4 = c1 - c2
	if c4 != 0 {
		el = em
		aR = aR - 8
		c0 = c3
		c1 = c4
		goto as
	}
	bf = em
	aS = c3
at:
	if uint32(e) < 3 {
		O = bf
		goto o
	}
	en = bf
	t = aS<<3 + b + 136
	c5 = aS + 1
au:
	fg = *(*float64)(unsafe.Add(a, uint32(t+24)))
	fh = *(*float64)(unsafe.Add(a, uint32(t+16)))
	fi = *(*float64)(unsafe.Add(a, uint32(t+8)))
	fj = *(*float64)(unsafe.Add(a, uint32(t)))
	eo = base.F64_add(base.F64_add(base.F64_add(base.F64_add(en, fg), fh), fi), fj)
	c6 = c5 - 4
	if c6 != 0 {
		en = eo
		t = t - 32
		c5 = c6
		goto au
	}
	O = eo
o:
	if r != 0 {
		goto av
	}
	ep = O
aw:
	*(*float64)(unsafe.Add(a, uint32(g))) = ep
	fk = *(*float64)(unsafe.Add(a, uint32(b)+160))
	bg = base.F64_sub(fk, O)
	if e <= 0 {
		ao = bg
		goto p
	}
	c7 = 3
	c8 = e & c7
	if uint32(c7) <= uint32(e-1) {
		goto ax
	}
	er = bg
	da = 1
ay:
	es = er
	aU = b + 160 + da<<3
	db = c8
az:
	fp = *(*float64)(unsafe.Add(a, uint32(aU)))
	et = base.F64_add(es, fp)
	dc = db - 1
	if dc != 0 {
		es = et
		aU = aU + 8
		db = dc
		goto az
	}
	ao = et
p:
	if r != 0 {
		goto aA
	}
	eu = ao
aB:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = eu
	m.G0 = b + 560
	dd = D & 7
	ev = *(*float64)(unsafe.Add(a, uint32(g)))
	if p < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ev
	fr = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fr
	i = dd
	goto a
t:
	if bj&1048575 == 598523 {
		goto g
	}
	if uint32(l) <= 1073928572 {
		goto aD
	}
	if 0 <= p {
		goto aE
	}
	dn = base.F64_add(l0, float64(3.1415926534682512))
	do = float64(1.2154201013012384e-10)
	dp = base.F64_add(dn, do)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dp
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dn, dp), do)
	i = -2
	goto a
aD:
	if !(0 <= p) {
		dh = base.F64_add(l0, float64(1.5707963267341256))
		di = float64(6.077100506506192e-11)
		dj = base.F64_add(dh, di)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dj
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dh, dj), di)
		i = -1
		goto a
	}
	de = base.F64_add(l0, float64(-1.5707963267341256))
	df = float64(-6.077100506506192e-11)
	dg = base.F64_add(de, df)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dg
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(de, dg), df)
	i = 1
	goto a
aE:
	dk = base.F64_add(l0, float64(-3.1415926534682512))
	dl = float64(-1.2154201013012384e-10)
	dm = base.F64_add(dk, dl)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dm
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dk, dm), dl)
	i = 2
	goto a
u:
	if uint32(l) <= 1075183036 {
		goto aF
	}
	if l == 1075388923 {
		goto g
	}
	if 0 <= p {
		goto aG
	}
	dz = base.F64_add(l0, float64(6.2831853069365025))
	dA = float64(2.430840202602477e-10)
	dB = base.F64_add(dz, dA)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dB
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dz, dB), dA)
	i = -4
	goto a
aF:
	if l == 1074977148 {
		goto g
	}
	if !(0 <= p) {
		dt = base.F64_add(l0, float64(4.712388980202377))
		du = float64(1.8231301519518578e-10)
		dv = base.F64_add(dt, du)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dv
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dt, dv), du)
		i = -3
		goto a
	}
	dq = base.F64_add(l0, float64(-4.712388980202377))
	dr = float64(-1.8231301519518578e-10)
	ds = base.F64_add(dq, dr)
	*(*float64)(unsafe.Add(a, uint32(l1))) = ds
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dq, ds), dr)
	i = 3
	goto a
aG:
	dw = base.F64_add(l0, float64(-6.2831853069365025))
	dx = float64(-2.430840202602477e-10)
	dy = base.F64_add(dw, dx)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dy
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dw, dy), dx)
	i = 4
	goto a
w:
	aY = aW
	aZ = G
	a0 = dE
	goto i
x:
	dI = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dI
	i = 0
	goto a
z:
	v = bn
	goto A
B:
	bq = f + j
	br = 2
	Q = b + 320
	ar = bi
	R = v<<(uint(br)%32) - f<<(uint(br)%32) + 24599848
aH:
	bs = aq + ar
	if 0 <= bs {
		goto aI
	}
	dO = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(Q))) = dO
	if -1 <= bs {
		goto aK
	}
	dP = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(Q+8))) = dP
	S = ar + 2
	if bq&-2 != S {
		Q = Q + 16
		ar = S
		R = R + 8
		goto aH
	}
	if bq&1 == 0 {
		goto j
	}
	as = aq + S
	bt = S
	goto C
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(R-4)))
	dO = base.F64_convert_i32_s(ey)
	goto aJ
aK:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	dP = base.F64_convert_i32_s(ez)
	goto aL
D:
	dQ = float64(0)
	goto E
F:
	bu = j
	goto G
I:
	a2 = float64(0)
	goto k
J:
	dS = dR
	T = au
	U = P
	bw = bv
aM:
	bx = 8
	eQ = *(*float64)(unsafe.Add(a, uint32(U+bx)))
	eR = *(*float64)(unsafe.Add(a, uint32(T)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(T+bx)))
	a1 = base.F64_add(base.F64_mul(eQ, eR), base.F64_add(base.F64_mul(eS, eT), dS))
	by = 16
	av = bw + 2
	if f&2147483646 != av {
		dS = a1
		T = T - by
		U = U + by
		bw = av
		goto aM
	}
	if f&1 == 0 {
		a2 = a1
		goto k
	}
	dT = a1
	aw = av
	goto K
M:
	a6 = a3
	bI = bF
	bJ = c
	goto O
P:
	d0 = base.F64_mul(H, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(d) {
		goto aO
	}
	bL = d
aP:
	I = base.F64_mul(d0, float64(8.98846567431158e+307))
	z = bL - 2046
	goto b
aN:
	I = d0
	z = d - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	I = d1
	z = d + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(J, float64(0.5)) != 0 {
		az = 2
		bS = A
		goto W
	}
	n = J
	r = 0
	D = A
	goto c
T:
	bO = c<<2 + b + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	ay = bQ + A
	Y = bR >> (uint(47-w) % 32)
	goto V
X:
	B = b + 480
	bT = Z
	bU = Z
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(B))) = bW - bV
	bX = 0
aU:
	bY = B + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aA = 1
	b1 = 0
aX:
	aB = bT + 2
	if c&2147483646 != aB {
		B = B + 8
		bT = aB
		bU = aA
		goto aQ
	}
	if c&1 == 0 {
		aa = b1
		goto h
	}
	b2 = aB
	b3 = aA
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aA = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = c<<2 + b + 476
	eD = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eD & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d5 = base.F64_mul(a7, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(d) {
		goto a0
	}
	cb = d
a1:
	K = base.F64_mul(d5, float64(8.98846567431158e+307))
	C = cb - 2046
	goto d
aZ:
	K = d5
	C = d - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	K = d6
	C = d + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if c <= j {
		goto q
	}
	ce = c - j
	cf = ce & 3
	cg = 0
	if uint32(j-c) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = c
a3:
	aF = bC + cn<<2
	co = cm
	cp = cf
a4:
	eI = *(*int32)(unsafe.Add(a, uint32(aF)))
	cq = eI | co
	cr = cp - 1
	if cr != 0 {
		aF = aF - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aG = c<<2 + b + 476
	ct = c
	cu = d
a6:
	cv = ct - 1
	cw = cu - 24
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eJ == 0 {
		aG = aG - 4
		ct = cv
		cu = cw
		goto a6
	}
	e = cv
	h = cw
	goto an
q:
	aH = bC + j<<(uint(bD)%32)
	cx = c
a7:
	aI = cx + 1
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		cx = aI
		goto a7
	}
	aJ = c
	aK = b + 312 + (c+f)<<3
a8:
	cy = aJ + f
	ab = aJ + 1
	eL = *(*int32)(unsafe.Add(a, uint32(v<<(uint(bD)%32)+24599840+ab<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+320+cy<<3))) = base.F64_convert_i32_s(eL)
	if f <= 0 {
		goto a9
	}
	cz = 0
	d7 = float64(0)
	if x != 0 {
		goto ba
	}
	d9 = d7
	aM = cz
bb:
	cD = 3
	e3 = *(*float64)(unsafe.Add(a, uint32(P+aM<<(uint(cD)%32))))
	e4 = *(*float64)(unsafe.Add(a, uint32(b+320+(cy-aM)<<(uint(cD)%32))))
	a9 = base.F64_add(base.F64_mul(e3, e4), d9)
r:
	*(*float64)(unsafe.Add(a, uint32(b+ab<<3))) = a9
	if ab < aI {
		aJ = ab
		aK = aK + 8
		goto a8
	}
	c = aI
	goto L
a2:
	s = b + 464 + c<<2
	ch = cg
	ci = c
	cj = ce & -4
bc:
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = 4
	eF = *(*int32)(unsafe.Add(a, uint32(s+aD)))
	eG = *(*int32)(unsafe.Add(a, uint32(s+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aE = eE | (eF | (eG | (eH | ch)))
	ck = ci - aD
	cl = cj - aD
	if cl != 0 {
		s = s - 16
		ch = aE
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aE
		goto a5
	}
	cm = aE
	cn = ck
	goto a3
a9:
	a9 = float64(0)
	goto r
ba:
	d8 = d7
	ac = aK
	ad = P
	cA = cz
bd:
	cB = 8
	eZ = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	e0 = *(*float64)(unsafe.Add(a, uint32(ac)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ac+cB)))
	a8 = base.F64_add(base.F64_mul(eZ, e0), base.F64_add(base.F64_mul(e1, e2), d8))
	cC = 16
	aL = cA + 2
	if f&2147483646 != aL {
		d8 = a8
		ac = ac - cC
		ad = ad + cC
		cA = aL
		goto bd
	}
	if f&bA == 0 {
		a9 = a8
		goto r
	}
	d9 = a8
	aM = aL
	goto bb
ah:
	ea = base.F64_mul(n, float64(8.98846567431158e+307))
	if uint32(k) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(k) {
		goto bf
	}
	cF = k
bg:
	L = base.F64_mul(ea, float64(8.98846567431158e+307))
	E = cF - 2046
	goto e
be:
	L = ea
	E = k - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	L = eb
	E = k + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(an, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+480+c<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), an))
	cJ = cI
	aN = c + 1
	cK = w
	goto am
ao:
	ba = float64(1)
	if 1024 <= h {
		goto bh
	}
	if -1023 < h {
		N = ba
		F = h
		goto f
	}
	ed = base.F64_mul(ba, float64(2.004168360008973e-292))
	if 4294965304 < uint32(h) {
		goto bi
	}
	cN = -2960
	if uint32(h) <= uint32(cN) {
		goto bj
	}
	cO = h
bk:
	N = base.F64_mul(ed, float64(2.004168360008973e-292))
	F = cO + 1938
f:
	bb = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if e&1 != 0 {
		goto bl
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+480+e<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+e<<3))) = base.F64_mul(bb, base.F64_convert_i32_s(eM))
	ee = base.F64_mul(bb, float64(5.960464477539063e-08))
	ae = e - 1
bm:
	if e != 0 {
		goto bn
	}
bo:
	ah = e
	ai = b + e<<3
bp:
	aO = e - ah
	if j < aO {
		goto bq
	}
	aj = aO
br:
	if aj < 0 {
		goto bs
	}
	cS = aj + 1
	cT = 3
	cU = cS & cT
	if uint32(aj) < uint32(cT) {
		goto bt
	}
	aP = 0
	eh = float64(0)
	o = aP
	cV = aP
bu:
	e5 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	ak = o + ai
	e6 = *(*float64)(unsafe.Add(a, uint32(ak+24)))
	e7 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	e8 = *(*float64)(unsafe.Add(a, uint32(ak+16)))
	e9 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	fa = *(*float64)(unsafe.Add(a, uint32(ak+8)))
	fb = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	fc = *(*float64)(unsafe.Add(a, uint32(ak)))
	bd = base.F64_add(base.F64_mul(e5, e6), base.F64_add(base.F64_mul(e7, e8), base.F64_add(base.F64_mul(e9, fa), base.F64_add(base.F64_mul(fb, fc), eh))))
	aQ = cV - 4
	if aP-cS&-4 != aQ {
		eh = bd
		o = o + 32
		cV = aQ
		goto bu
	}
	if cU == 0 {
		be = bd
		goto s
	}
	ei = bd
	cW = 0 - aQ
bv:
	ej = ei
	al = cW << 3
	cX = cU
bw:
	fd = *(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[221])))
	fe = *(*float64)(unsafe.Add(a, uint32(al+ai)))
	ek = base.F64_add(base.F64_mul(fd, fe), ej)
	cY = cX - 1
	if cY != 0 {
		ej = ek
		al = al + 8
		cX = cY
		goto bw
	}
	be = ek
s:
	*(*float64)(unsafe.Add(a, uint32(b+160+aO<<3))) = be
	if 0 < ah {
		ah = ah - 1
		ai = ai - 8
		goto bp
	}
	goto ap
bh:
	ec = base.F64_mul(ba, float64(8.98846567431158e+307))
	if uint32(h) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(h) {
		goto by
	}
	cM = h
bz:
	N = base.F64_mul(ec, float64(8.98846567431158e+307))
	F = cM - 2046
	goto f
bx:
	N = ec
	F = h - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	N = ed
	F = h + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ee = bb
	ae = e
	goto bm
bn:
	bc = ee
	af = ae<<2 + b + 476
	ag = ae<<3 + b - 8
	cP = ae + 1
bA:
	ef = float64(5.960464477539063e-08)
	eg = base.F64_mul(bc, ef)
	eN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_mul(eg, base.F64_convert_i32_s(eN))
	cQ = 8
	eO = *(*int32)(unsafe.Add(a, uint32(af+4)))
	*(*float64)(unsafe.Add(a, uint32(ag+cQ))) = base.F64_mul(bc, base.F64_convert_i32_s(eO))
	cR = cP - 2
	if cR != 0 {
		bc = base.F64_mul(eg, ef)
		af = af - cQ
		ag = ag - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	aj = j
	goto br
bs:
	be = float64(0)
	goto s
bt:
	ei = float64(0)
	cW = 0
	goto bv
aq:
	O = float64(0)
	goto o
ar:
	bf = float64(0)
	aS = e
	goto at
av:
	ep = base.F64_neg(O)
	goto aw
ax:
	eq = bg
	u = b + 192
	aT = 0
bB:
	fl = *(*float64)(unsafe.Add(a, uint32(u-24)))
	fm = *(*float64)(unsafe.Add(a, uint32(u-16)))
	fn = *(*float64)(unsafe.Add(a, uint32(u-8)))
	fo = *(*float64)(unsafe.Add(a, uint32(u)))
	bh = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eq, fl), fm), fn), fo)
	c9 = aT + 4
	if e&2147483644 != c9 {
		eq = bh
		u = u + 32
		aT = c9
		goto bB
	}
	if c8 == 0 {
		ao = bh
		goto p
	}
	er = bh
	da = aT + 5
	goto ay
aA:
	eu = base.F64_neg(ao)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ev)
	fq = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fq)
	i = 0 - dd
	goto a
}
