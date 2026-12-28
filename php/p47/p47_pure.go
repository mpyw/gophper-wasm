//go:build !arm64 && !amd64

package p47

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p46"
	"unsafe"
)

func Fn536(m *base.Module) {
	return
}
func Fn2553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, co, i, cp, aX, cq, aY, ar, cr, aZ, cs, ct, as, cu, a0, cv int32
	var cw, a1, a2, a3, a4, a5, a6, cx, t, cy, at, o, cz, cA, cB, cC int32
	var au, p, cD, cE, cF, cG, j, h, e, cH, g, cI, a7, a8, a9, cJ int32
	var av, r, aw, s, ax, ba, cK, bb, cL, bc, cM, cN, bd, cO, be, c int32
	var cP, bf, cQ, cR, d, bg, cS, cT, cU, cV, cW, ay, cX, cY, cZ, az int32
	var c0, c1, aA, c2, c3, bh, U, c4, bi, x, c5, c6, V, c7, bj, B int32
	var aB, bk, c8, c9, aC, da, db, aD, dc, dd, bl, bm, bn, bo, de, W int32
	var df, dg, bp, dh, di, dj, dk, dl, dm, dn, do, dp, aE, C, bq, X int32
	var dq, aF, dr, br, ds, dt, bs, du, Y, Z, dv, aG, dw, bt, bu, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, bv, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, bw, bx, aH, aI, ep, eq, by, er, es, et int32
	var eu, bz, ev, aa, bA, bB, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, ab, k, eI, eJ, b, eK, n, bC, eL, eM, bD, eN, bE, eO int32
	var aJ, eP, eQ, bF, ac, eR, bG, u, eS, eT, D, eU, bH, E, bI, eV int32
	var bJ, eW, aK, eX, eY, bK, ad, eZ, bL, v, e0, e1, F, e2, bM, aL int32
	var bN, e3, e4, bO, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, bP, G, q, fk, H, fl, fm, fn, aM, fo, aN, fp, bQ int32
	var fq, bR, fr, fs, bS, ae, aO, af, ft, fu, fv, bT, fw, I, ag, y int32
	var aP, fx, J, aQ, fy, K, bU, bV, L, bW, aR, fz, aS, fA, fB, f int32
	var fC, fD, fE, bX, fF, bY, fG, aT, fH, fI, bZ, ah, fJ, b0, w, fK int32
	var fL, N, fM, b1, aU, fN, b2, ai, b3, fO, b4, fP, fQ, fR, fS, b5 int32
	var b6, fT, fU, fV, fW, b7, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, z, ge, gf, O, aj, gg, b8, gh, gi int32
	var aV, gj, aW, gk, gl, gm, gn, gp, gq, gr, gs, b9, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, ca, ak, al, am, an, ao int32
	var gX, gY, gZ, ap, P, l, aq, Q, g0, g1, g2, g3, cb, g4, g5, cc int32
	var cd, ce, g6, cf, g7, cg, ch, ci, g8, g9, ha, hb, hc, hd, he, cj int32
	var hf, hg, hh, hi float64
	var hj, hk, R, S, hl, ck, A, hm, hn, ho, hp, hq, cl, cm, hr, hs int64
	var cn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cJ, cS, cU, c6, dh, dj, dl, dE, dG, d9, eb, eh, ej, et, ez, eB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eD, eF, eT, e1, fL, fZ, f4, f6, f9, gc, gm, gv, gC, gE, gH, gM
	_, _, _, _, _, _, _, _, _ = gO, gR, gT, g1, g3, g5, g9, hb, hd
	T = 0
	co = m.G0
	i = co - 288
	m.G0 = i
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cp != 2 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = l0 + 48
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cr&254 == 4 {
		goto A
	}
	aZ = 1
	cs = Fn9552(m, ar, i+284, aZ)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		a1 = aZ
		a2 = ar
		goto B
	}
C:
	as = l0 - -64
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cu&254 == 4 {
		goto D
	}
	a0 = 2
	cv = Fn9552(m, as, i+280, a0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto m
	}
	a1 = a0
	a2 = as
B:
	a3 = 22
	a4 = a1
	a5 = a2
	a6 = 9
E:
	Fn9525(m, a6, a4, 0, a3, a5)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cj = i
F:
	m.G0 = cj + 288
	return
m:
	t = aY - 16
	Fn2380(m, t)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+276)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(i)+284))
	o = Fn23174(m, i+176)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if cA == 5 {
		goto G
	}
	hj = int64(*(*int32)(unsafe.Add(a, uint32(at))))
	Fn23189(m, o, hj)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
H:
	au = *(*int32)(unsafe.Add(a, uint32(i)+280))
	p = Fn23174(m, i+80)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if cE == 5 {
		goto I
	}
	hk = int64(*(*int32)(unsafe.Add(a, uint32(au))))
	Fn23189(m, p, hk)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
J:
	j = i + 4
	h = *(*int32)(unsafe.Add(a, uint32(aY-8)))
	e = i + 276
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < cH {
		goto K
	}
	g = Fn25405(m, 424)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if g == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 23895680
	cJ = Fn23205(m, g+4)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g)+280)) = av
	*(*uint8)(unsafe.Add(a, uint32(g)+148)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = g + 152
	*(*uint8)(unsafe.Add(a, uint32(g)+136)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23911428
	r = g + 288
	R = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = R
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aw)
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = R
	*(*uint16)(unsafe.Add(a, uint32(r)+56)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(r))) = 23908372
	s = g + 352
	S = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = S
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(ax)
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = S
	*(*uint16)(unsafe.Add(a, uint32(s)+56)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(s))) = 23908372
	*(*int32)(unsafe.Add(a, uint32(g)+416)) = 3
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba <= 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 23911396
	ak = o
	al = l1
	am = i
	an = p
	ao = t
i:
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	m.T0[gY].(func(*base.Module, int32))(m, g)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ap = ak
	P = al
	l = am
	aq = an
	Q = ao
j:
	Fn23392(m, l+16, l+4, l+276)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = Fn23762(m, l+4)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = 25536368
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	g4 = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(g4)
	g5 = 25536364
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l)+276))
	if cd < ce {
		goto N
	}
	cf = Fn2391(m, l+16, l+276)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if cf != 0 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)+276))
	if cg <= 0 {
		goto P
	}
	ci = cg
Q:
	Fn2377(m, Q, ci, 9163795)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, _consts[1])) = cc
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(cb)
S:
	g9 = Fn26647(m, l+16)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = Fn23181(m, aq)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn23181(m, ap)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cj = l
	goto F
z:
	aX = 2
	Fn9524(m, aX, aX)
	a = m.M
	cq = m.ExcPending
	if cq == 0 {
		a3 = T
		a4 = T
		a5 = T
		a6 = 1
		goto E
	}
a:
	return
A:
	*(*int32)(unsafe.Add(a, uint32(i)+284)) = ar
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(i)+280)) = as
	goto m
G:
	hf = *(*float64)(unsafe.Add(a, uint32(at)))
	Fn23187(m, o, hf)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto H
I:
	hg = *(*float64)(unsafe.Add(a, uint32(au)))
	Fn23187(m, p, hg)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j))) = 23911396
	ap = o
	P = l1
	l = i
	aq = p
	Q = t
	goto j
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 <= 0 {
		goto T
	}
	a9 = a7
U:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 23911396
	ap = o
	P = l1
	l = i
	aq = p
	Q = t
	goto j
T:
	a8 = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	a9 = a8
	goto U
M:
	Fn23194(m, o, r, e)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bb {
		goto V
	}
	Fn23194(m, p, g+352, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bc {
		goto W
	}
	cM = Fn23180(m, o, p)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bd = 0
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd < cO {
		ab = bd
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+520))
	if be != 0 {
		ab = be
		goto c
	}
	c = Fn25405(m, 1536)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if c == 0 {
		goto X
	}
	cR = m.G0
	d = cR - 448
	m.G0 = d
	bg = 8
	cS = Fn23629(m, c+bg, h+bg, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn23629(m, c+472, h+240, e)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+472)))
	*(*uint8)(unsafe.Add(a, uint32(c)+936)) = uint8(cW)
	hl = *(*int64)(unsafe.Add(a, uint32(h)+476))
	*(*int64)(unsafe.Add(a, uint32(c)+940)) = hl
	ay = c + 952
	cX = 0
	*(*uint16)(unsafe.Add(a, uint32(ay)+6)) = uint16(cX)
	cY = 34
	*(*uint16)(unsafe.Add(a, uint32(ay)+4)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(ay))) = 24307284
	cZ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1056)) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(c)+1052)) = 24307284
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = az
	*(*uint8)(unsafe.Add(a, uint32(c)+1044)) = uint8(az)
	c0 = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(c)+1024)) = 23908748
	*(*int32)(unsafe.Add(a, uint32(c)+1016)) = az
	Fn26629(m, c+1052)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1180)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+1160)) = -2
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1156)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(c)+1144)) = aA
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1116)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+1208)) = aA
	c3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+1172)) = uint16(c3)
	bh = c + 1216
	*(*int64)(unsafe.Add(a, uint32(bh)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(bh))) = 23912496
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1244)) = 23911232
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1240)) = uint8(c4)
	bi = 23909656
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = bi
	*(*uint8)(unsafe.Add(a, uint32(c)+1232)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+1228)) = bi
	x = c + 1264
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(x)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(x)+68)) = uint16(U)
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(x))) = 23910712
	c6 = Fn23708(m, c+1348)
	a = m.M
	V = c + 1360
	c7 = 17
	*(*uint8)(unsafe.Add(a, uint32(V)+10)) = uint8(c7)
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+8)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(V))) = 23903124
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1432)) = A
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+1384)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+1380)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+1376)) = c + 1392
	*(*int64)(unsafe.Add(a, uint32(c)+1440)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+1448)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+1456)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+1464)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+1472)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+1528)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+1488)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+1484)) = 3
	aB = c + 1492
	*(*int32)(unsafe.Add(a, uint32(c)+1480)) = aB
	bk = c + 180
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+936)))
	if c8 != 0 {
		goto n
	}
	c9 = Fn27948(m, bk, c+644)
	a = m.M
	if c9 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
Y:
	m.G0 = d + 448
	bz = 0
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz < ev {
		bB = bz
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+520))
	if aa != 0 {
		goto Z
	}
	bA = c
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+520)) = bA
	if aa != 0 {
		bB = aa
		goto o
	}
	k = c
p:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < eI {
		goto k
	}
	if k == 0 {
		goto ab
	}
	eJ = m.G0
	b = eJ - 944
	m.G0 = b
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if eK <= 0 {
		goto ac
	}
ad:
	m.G0 = b + 944
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < gV {
		goto k
	}
	Fn23218(m, g+4, e)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23911396
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	ak = o
	al = l1
	am = i
	an = p
	ao = t
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 23911396
	ak = o
	al = l1
	am = i
	an = p
	ao = t
	goto i
W:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 23911396
	ak = o
	al = l1
	am = i
	an = p
	ao = t
	goto i
c:
	k = ab
	goto p
X:
	bf = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf < cQ {
		ab = bf
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	k = 0
	goto p
n:
	aC = d + 244
	da = 0
	*(*uint16)(unsafe.Add(a, uint32(aC)+6)) = uint16(da)
	db = 34
	*(*uint16)(unsafe.Add(a, uint32(aC)+4)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(aC))) = 24307284
	aD = h + 484
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	switch dc {
	case 0:
		bn = 9355702
		goto q
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < de {
		goto d
	}
	W = Fn26784(m, 0, bo, e)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if dg <= 0 {
		goto ah
	}
ai:
	if W != 0 {
		goto aj
	}
ak:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < dM {
		goto d
	}
	Fn24695(m, c+948, d+240)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+936)))
	if dO != 1 {
		goto s
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+944))
	bv = 1
	if uint32(bv) < uint32(dP-bv) {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dQ
	hn = *(*int64)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = hn
	dR = Fn23426(m, d+32, h+24)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn23426(m, d+44, h+36)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.MemoryCopy(m, d+56, h+48, int32(69))
	dV = Fn23851(m, d+128, h+120)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(h)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(h)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = hp
	dX = Fn23740(m, d+152, h+144)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = Fn23857(m, d+164, h+156)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn23857(m, d+176, h+168)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = d3
	hq = *(*int64)(unsafe.Add(a, uint32(h)+180))
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = hq
	d4 = Fn25528(m, d+200, h+192)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(d6)
	d7 = Fn23583(m, c+1016)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = Fn23629(m, d7, d+16, e)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = Fn25523(m, d4)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	Fn23861(m, d1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn23861(m, dZ)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn23744(m, dX)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn23854(m, dV)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = Fn23435(m, dT)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = Fn23435(m, dR)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
s:
	Fn24096(m, d+16, aD, e)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1488)))
	if em != 0 {
		goto al
	}
am:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+1484)) = bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1488)) = uint8(bx)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = d + 28
	if aH != aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1480)) = aB
	by = bw * 12
	if by != 0 {
		goto ao
	}
ap:
	er = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+1528)) = er
	if bx&255 == 0 {
		goto d
	}
	Fn25407(m, aH)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
d:
	et = Fn25953(m, d+240)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto Y
q:
	bo = bn
	goto r
af:
	bn = h + 503
	goto q
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if bl != 0 {
		goto aq
	}
	bm = 9355702
ar:
	bo = bm
	goto r
aq:
	bm = bl
	goto ar
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = 23919356
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = d + 240
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = d + 321
	*(*uint16)(unsafe.Add(a, uint32(d)+320)) = uint16(bp)
	dh = Fn25397(m, d+312, 9212313, -1, e)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = Fn25397(m, d+312, bk, -1, e)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn25397(m, d+312, 8523659, -1, e)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < dn {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)+312))
	Fn26790(m, W, do, d+368, d+308)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if aE <= 0 {
		goto t
	}
	if aE == 2 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
l:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	if dI != 0 {
		goto as
	}
at:
	goto ai
t:
	C = *(*int32)(unsafe.Add(a, uint32(d)+372))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(C)+8)))
	X = base.I32_extend16_s(bq)
	if bq&17 != 0 {
		aF = T
		goto u
	}
	if X&2 != 0 {
		goto au
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aF = dq
u:
	dr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if X < 0 {
		goto av
	}
	br = X >> 5
aw:
	if br != 0 {
		goto ax
	}
ay:
	Fn26790(m, W, 8523640, d+368, e)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+372))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+8)))
	Y = du
	Z = bs
az:
	if Y&17 != 0 {
		aG = 0
		goto v
	}
	if Y&2 != 0 {
		aG = Z + 10
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aG = dv
v:
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bt = base.I32_extend16_s(Y)
	if bt < 0 {
		goto aA
	}
	bu = bt >> 5
aB:
	if bu != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+444)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = 23919422
	dy = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+380)) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = 24307284
	hm = *(*int64)(unsafe.Add(a, uint32(d)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hm
	Fn26687(m, d+376, d+8)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 24307284
	Fn25954(m, d+16, d+376, 0, 2147483647, e)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+372))
	Fn24695(m, dC, d+16)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = Fn25953(m, d+16)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = Fn26647(m, d+376)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto l
au:
	aF = C + 10
	goto u
av:
	br = dr
	goto aw
ax:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if ds != 0 {
		Y = X
		Z = C
		goto az
	}
	goto ay
aA:
	bu = dw
	goto aB
aC:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if dx != 0 {
		goto l
	}
	goto aD
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+312))
	Fn25407(m, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto at
aj:
	Fn26767(m, W)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ak
al:
	en = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	Fn25407(m, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(c)+1480)) = aH
	ep = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+1528)) = ep
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	goto d
ao:
	base.MemoryCopy(m, aB, aI, by)
	goto ap
o:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1488)))
	if ew != 0 {
		goto aE
	}
aF:
	ez = Fn23583(m, c+1016)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn25953(m, c+948)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = Fn23583(m, c+472)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = Fn23583(m, c+8)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn24872(m, c)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ab = bB
	goto c
Z:
	bA = aa
	goto aa
aE:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	Fn25407(m, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto aF
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto k
ac:
	n = g + 288
	bC = Fn23532(m, b+880, n)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+504)) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 24307284
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bD
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(bD)
	eN = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+480)) = uint16(eN)
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 23908748
	bE = b + 500
	Fn26629(m, bE)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+628)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = -2
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+604)) = uint8(eP)
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aJ
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = aJ
	eQ = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+620)) = uint16(eQ)
	bF = b + 664
	*(*int64)(unsafe.Add(a, uint32(bF)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bF))) = 23912496
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 23911232
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+688)) = uint8(eR)
	bG = 23909656
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = bG
	*(*uint8)(unsafe.Add(a, uint32(b)+680)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bG
	u = b + 712
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(u)+68)) = uint16(ac)
	eS = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(eS)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(u))) = 23910712
	eT = Fn23708(m, b+796)
	a = m.M
	D = b + 808
	eU = 17
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(eU)
	bH = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(D))) = 23903124
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+872)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+832)) = uint8(E)
	bI = 2
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = b + 840
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(E)
	eV = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23908748
	bJ = b + 92
	Fn26629(m, bJ)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -2
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aK
	eY = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(eY)
	bK = b + 256
	*(*int64)(unsafe.Add(a, uint32(bK)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(bK))) = 23912496
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 23911232
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(eZ)
	bL = 23909656
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bL
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	v = b + 304
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(v)+68)) = uint16(ad)
	e0 = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(e0)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(v))) = 23910712
	e1 = Fn23708(m, b+388)
	a = m.M
	F = b + 400
	e2 = 17
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(e2)
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(F))) = 23903124
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+464)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aL
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 432
	bN = k + 8
	Fn23632(m, bN, n, b+472, e)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+936)))
	if e4 != 0 {
		goto aG
	}
	bO = k + 472
aH:
	Fn23632(m, bO, g+352, b - -64, e)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < e6 {
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	e9 = Fn23710(m, e7, e8)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 == 0 {
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+656))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fd = Fn23710(m, fb, fc)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd == 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+652))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fh = Fn23710(m, ff, fg)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh != 0 {
		goto aI
	}
w:
	Fn24038(m, k, g, b+472, b - -64, e)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+416)) = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23908748
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if gz != 0 {
		goto aJ
	}
aK:
	gC = Fn23435(m, F)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 23910712
	gE = Fn26647(m, b+308)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 23911232
	Fn23744(m, b+288)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = Fn26647(m, bJ)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 23908748
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+832)))
	if gJ != 0 {
		goto aL
	}
aM:
	gM = Fn23435(m, D)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 23910712
	gO = Fn26647(m, b+716)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 23911232
	Fn23744(m, b+696)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = Fn26647(m, bE)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = Fn23530(m, bC)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto ad
aG:
	bO = bN
	goto aH
aI:
	if cM != 0 {
		goto aN
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	q = g + 352
	fk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if G != fk {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if H != fl {
		goto b
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fm != fn {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fo = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if aM != fo {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+40))
	fp = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if aN != fp {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bQ != fq {
		goto b
	}
	bR = 1
	if H == 0 {
		L = bR
		goto f
	}
	if bQ != 0 {
		goto aO
	}
	bS = G + H
	if bS < aM {
		goto aP
	}
	ae = bS
aQ:
	if aN < G {
		goto aR
	}
	aO = G
aS:
	if ae <= aO {
		L = bR
		goto f
	}
	af = G ^ -1
	ft = *(*int32)(unsafe.Add(a, uint32(n)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(q)+48))
	hr = *(*int64)(unsafe.Add(a, uint32(q)+48))
	hs = *(*int64)(unsafe.Add(a, uint32(n)+48))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+56)))
	bT = 1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+56)))
	I = ae
	ag = (ae + af) << 2
aT:
	y = I + af
	if fv&bT != 0 {
		goto aU
	}
	if 15 < uint32(y) {
		J = 0
		goto g
	}
	J = base.I32_wrap_i64(int64(uint64(hs)>>(uint(base.I64_extend_i32_u(ag))%64))) & 15
g:
	if fw&bT != 0 {
		goto aV
	}
	if 15 < uint32(y) {
		K = 0
		goto h
	}
	K = base.I32_wrap_i64(int64(uint64(hr)>>(uint(base.I64_extend_i32_u(ag))%64))) & 15
h:
	if J&255 != K {
		goto b
	}
	bU = 1
	bV = I - bU
	if aO < bV {
		I = bV
		ag = ag - 4
		goto aT
	}
	L = bU
f:
	bW = L
aW:
	if bW != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g)+416)) = 2
	aR = 32
x:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+944)))
	switch aR | fz {
	case 0, 1, 16:
		goto aY
	case 2, 17, 18:
		goto aZ
	case 3, 19, 32, 33, 34, 35:
		goto a0
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+416)) = bP
	aR = bP
	goto x
b:
	L = 0
	goto f
aO:
	hh = *(*float64)(unsafe.Add(a, uint32(n)+24))
	hi = *(*float64)(unsafe.Add(a, uint32(q)+24))
	if base.F64_ne(hh, hi) != 0 {
		L = 0
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	fs = *(*int32)(unsafe.Add(a, uint32(q)+32))
	bW = base.B2i32(fr == fs)
	goto aW
aP:
	ae = aM
	goto aQ
aR:
	aO = aN
	goto aS
aU:
	aP = 0
	if y < aP {
		J = aP
		goto g
	}
	if H <= y {
		J = aP
		goto g
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(I+(af+ft)))))
	J = fx
	goto g
aV:
	aQ = 0
	if y < aQ {
		K = aQ
		goto h
	}
	if H <= y {
		K = aQ
		goto h
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(I+(fu+af)))))
	K = fy
	goto h
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+416)) = 1
	aR = 16
	goto x
a0:
	Fn24038(m, k, g, b+472, b - -64, e)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto e
aY:
	z = b + 472
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	if ge <= 0 {
		goto a1
	}
a2:
	goto e
aZ:
	aS = Fn23532(m, b, bC)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = m.G0
	f = fB - 416
	m.G0 = f
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < fC {
		goto y
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+936)))
	if fD == 1 {
		goto a3
	}
	Fn24038(m, k, g, b+472, b - -64, e)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
y:
	m.G0 = f + 416
	gc = Fn23530(m, aS)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto e
a3:
	fE = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(fE)
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bX
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(bX)
	fF = 65533
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fF)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 23908748
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 24307284
	bY = f + 36
	Fn26629(m, bY)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = -2
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = aT
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = cn
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aT
	fI = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+156)) = uint16(fI)
	bZ = f + 200
	*(*int64)(unsafe.Add(a, uint32(bZ)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 23912496
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = 23911232
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+224)) = uint8(fJ)
	b0 = 23909656
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = b0
	*(*uint8)(unsafe.Add(a, uint32(f)+216)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = b0
	w = f + 248
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(w)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(w)+68)) = uint16(ah)
	fK = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(fK)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(w))) = 23910712
	fL = Fn23708(m, f+332)
	a = m.M
	N = f + 344
	fM = 17
	*(*uint8)(unsafe.Add(a, uint32(N)+10)) = uint8(fM)
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+8)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(N))) = 23903124
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+408)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(f)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f)+392)) = aU
	*(*uint8)(unsafe.Add(a, uint32(f)+368)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+360)) = f + 376
	Fn23632(m, k+1016, aS, f+8, e)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	b2 = 4
	ai = g + b2
	b3 = Fn23631(m, f+8|b2, aS, ai, 0, e)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	fP = *(*int32)(unsafe.Add(a, uint32(b4)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	fR = m.T0[fQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b4, ai, 0, b3, e)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+192))
	b6 = b3 + fR
	fT = *(*int32)(unsafe.Add(a, uint32(b5)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b5, ai, 0, b6, e)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	fX = *(*int32)(unsafe.Add(a, uint32(b7)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	fZ = m.T0[fY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b7, ai, 0, b6+fV, e)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 23908748
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+368)))
	if f1 != 0 {
		goto a4
	}
a5:
	f4 = Fn23435(m, N)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 23910712
	f6 = Fn26647(m, f+252)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = 23911232
	Fn23744(m, f+232)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = Fn26647(m, bY)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto y
a4:
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+360))
	Fn25407(m, f2)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto a5
a1:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+936)))
	if gf == 1 {
		goto a6
	}
	Fn24038(m, k, g, z, b - -64, e)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
a7:
	goto a2
a6:
	O = g + 4
	aj = Fn23631(m, b+476, g+288, O, 0, e)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+188))
	gh = *(*int32)(unsafe.Add(a, uint32(b8)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	aV = m.T0[gi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b8, O, 0, aj, e)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+184))
	gk = *(*int32)(unsafe.Add(a, uint32(z)+136))
	if 0 < gk {
		goto a8
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aW)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	gr = m.T0[gq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aW, O, 0, aV+aj, e)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+180))
	gt = *(*int32)(unsafe.Add(a, uint32(b9)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	gv = m.T0[gu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b9, O, 0, gr+aV+aj, e)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
a9:
	goto a7
a8:
	gl = *(*int32)(unsafe.Add(a, uint32(z)+180))
	gm = Fn23766(m, b+608, aW, gl, O, aV+aj, e)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto a9
aJ:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	Fn25407(m, gA)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto aK
aL:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+824))
	Fn25407(m, gK)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto aM
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	ap = o
	P = l1
	l = i
	aq = p
	Q = t
	goto j
O:
	*(*int32)(unsafe.Add(a, _consts[1])) = cc
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	goto S
N:
	Fn2377(m, Q, ce, 8844475)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto R
P:
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(l)+276)) = ch
	ci = ch
	goto Q
}
func Fn7766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, fZ, b, aV, f0, aW, cm, f1, cn, co, f2, f3, cp, ab, ac, at int32
	var f4, aX, aY, cq, cr, cs, f5, ct, br, f6, cu, f7, ad, cv, cw, bs int32
	var cx, f8, aZ, cy, cz, L, N, O, P, f9, v, Q, cA, ga, cB, A int32
	var gb, cC, gc, gd, u, au, cD, B, cE, av, ge, gf, cF, gg, d, cG int32
	var aw, gh, cH, gi, cI, cJ, cK, gj, gk, cL, gl, cM, cN, gm, C, cO int32
	var gn, gp, cP, gq, gr, gs, bt, gt, gu, cQ, gv, cR, gw, bu, a0, cS int32
	var cT, bv, cU, gx, cV, gy, gz, gA, f, h, bw, gB, gC, gD, gE, D int32
	var gF, cW, gG, cX, gH, cY, ae, R, cZ, gI, gJ, ax, c0, c1, gK, gL int32
	var ay, gM, gN, w, c2, gO, gP, c3, gQ, c4, c5, gR, gS, gT, gU, S int32
	var c6, c7, c8, gV, c9, gW, da, gX, af, db, dc, a1, ag, gY, gZ, az int32
	var dd, g0, ah, bx, de, g1, by, bz, bA, df, g2, bB, g3, g4, dg, g5 int32
	var a2, a3, dh, g6, g7, x, aA, g8, i, g9, di, dj, dk, ha, bC, y int32
	var j, dl, a4, dm, hb, hc, hd, bD, dn, bE, do, he, hf, s, dp, dq int32
	var hg, bF, dr, hh, hi, ds, hj, hk, hl, hm, dt, hn, du, dv, dw, dx int32
	var dy, ho, hp, hq, hr, c, aB, hs, ht, hu, dz, hv, dA, hw, dB, dC int32
	var a5, hx, hy, dD, bG, ai, hz, hA, aC, hB, hC, dE, hD, g, z, hE int32
	var bH, dF, hF, hG, hH, dG, hI, dH, hJ, dI, dJ, a6, hK, hL, dK, bI int32
	var aj, hM, hN, aD, hO, hP, dL, hQ, hR, hS, hT, hU, hV, ak, hW, hX int32
	var a7, dM, hY, dN, hZ, dO, dP, h0, h1, h2, dQ, bJ, h3, dR, bK, bL int32
	var bM, dS, dT, dU, bN, dV, bO, bP, dW, h4, h5, h6, dX, h7, dY, h8 int32
	var dZ, d0, a8, h9, ia, d1, bQ, al, ib, ic, aE, id, ie, d2, ig, bR int32
	var d3, ih, ii, ij, d4, ik, d5, il, d6, d7, a9, im, in, d8, bS, am int32
	var d9, ea, io, aF, eb, ec, ed, ip, ee, ef, iq, ir, is, eg, l, it int32
	var ba, bb, eh, iu, ei, ej, ek, el, iv, em, en, eo, ep, eq, iw, ix int32
	var iy, iz, bT, iA, er, bU, bV, bW, es, et, eu, bX, ev, bY, ew, ex int32
	var iB, ey, ez, eA, eB, eC, iC, iD, iE, iF, iG, iH, eD, iI, iJ, iK int32
	var iL, iM, E, bZ, eE, iN, iO, iP, eF, iQ, eG, iR, eH, eI, bc, iS int32
	var iT, eJ, b0, an, iU, iV, aG, iW, iX, eK, iY, ao, eL, eM, eN, iZ int32
	var i0, i1, i2, aH, i3, i4, eO, eP, eQ, eR, eS, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, eT, eU, b1, jf, jg, eV, aI, F, aJ, eW, jh int32
	var eX, ji, T, ap, eY, jj, eZ, jk, e, e0, jl, e1, jm, U, e2, e3 int32
	var e4, aq, e5, jn, G, b2, bd, jo, jp, jq, b3, b4, jr, b5, e6, be int32
	var e7, aK, e8, e9, fa, fb, js, jt, ju, jv, V, bf, H, bg, jw, jx int32
	var jy, b6, b7, jz, fc, b8, fd, aL, fe, aM, ff, fg, fh, fi, jA, jB int32
	var jC, jD, I, bh, jE, jF, jG, b9, ca, jH, cb, fj, bi, fk, aN, fl int32
	var fm, fn, fo, jI, jJ, jK, jL, fp, W, cc, X, jM, cd, aO, aP, jN int32
	var jO, jP, ce, cf, fq, bj, fr, fs, bk, ft, fu, fv, fw, jQ, jR, jS int32
	var jT, jU, fx, jV, jW, fy, jX, fz, jY, jZ, bl, ar, fA, j0, cg, fB int32
	var j1, j2, fC, j3, j4, fD, fE, fF, fG, j5, j6, j7, j8, fH, fI, j9 int32
	var ka, bm, kb, aQ, kc, kd, ke, fJ, J, kf, kg, kh, fK, ki, kj, kk int32
	var K, fL, bn, kl, km, kn, ko, ch, bo, fM, kp, kq, kr, ks, kt, Y int32
	var ku, kv, kw, kx, ky, kz, kA, kB, ci, kC, fN, kD, kE, kF, as, fO int32
	var kG, cj, fP, kH, kI, fQ, kJ, kK, o, t, p, q, r, k, kL, kM int32
	var ck, aR, fR, kN, kO, kP, kQ, kR, fS, bp, aS, bq, Z, aa, aT, kS int32
	var kT, fT, kU, fU, cl, fV, kV, fW, kW, kX, aU int32
	var kY, fX, fY int64
	_, _, _, _, _, _, _, _ = gR, gT, h0, jf, km, kA, kO, kR
	n = 0
	fZ = m.G0
	b = fZ - 368
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aV-7) <= 4294967291 {
		goto aq
	}
	aW = l0 + 48
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cm != 6 {
		goto ar
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	cp = f3
as:
	ab = cp
	ac = 0
at:
	at = 9
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if f4 != 7 {
		goto au
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aV == 3 {
		v = n
		Q = n
		goto g
	}
	aY = l0 + 96
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cq != 6 {
		goto av
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ct == 0 {
		ad = n
		goto l
	}
	br = ct
aw:
	f6 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	cu = br + 16
	f7 = Fn27955(m, cu)
	a = m.M
	if f6 == f7 {
		ad = cu
		goto l
	}
	L = aY
	N = at
	O = 4
	P = 17
f:
	Fn9525(m, N, O, 0, P, L)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aU = b
i:
	m.G0 = aU + 368
	return
g:
	if ac != 0 {
		goto ax
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if gz&64 != 0 {
		f = ab
		h = n
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = gA + 1
	f = ab
	h = n
C:
	if v == 0 {
		x = n
		aA = n
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if bw == 0 {
		goto ay
	}
	D = Fn9462(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	cW = 0
	Fn11252(m, D, bw, cW, cW)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if cX != 0 {
		goto az
	}
	c7 = 4
aA:
	c8 = Fn9493(m, bw+1, 4)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	c9 = Fn9493(m, c7, 1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if da != 0 {
		goto aB
	}
aC:
	Fn11312(m, D)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	Fn9482(m, D)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	x = c8
	aA = c9
D:
	g8 = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	i = Fn9493(m, g8, 20)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if di == 0 {
		goto aD
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	bC = 0
	y = ha
	j = bC
	dl = di
	a4 = bC
	dm = bC
aE:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if hb&4 != 0 {
		goto aF
	}
	hc = *(*int32)(unsafe.Add(a, uint32(y)+20))
	hd = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bD = hd
	dn = a4
	bE = hc
	do = y + 24
aG:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if he != 0 {
		goto aH
	}
	U = j
aI:
	e2 = dl - 1
	if e2 != 0 {
		y = do
		j = U
		dl = e2
		a4 = dn
		dm = bE
		goto aE
	}
	e3 = b + 336
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e3))) = 0
	e4 = 0
	if U <= e4 {
		W = U
		cc = e4
		goto m
	}
	aq = i
	e5 = U
aJ:
	jn = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if jn == 0 {
		goto E
	}
	G = b + 336
	b2 = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if b2 < 0 {
		goto aK
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	jo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bd != jo {
		goto aL
	}
	jq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bd != 0 {
		goto aM
	}
	b3 = 8
aN:
	b4 = Fn27980(m, jq, b3*24)
	a = m.M
	if b4 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b4
	jr = *(*int32)(unsafe.Add(a, uint32(G)))
	b5 = jr
	e6 = b4
aP:
	*(*int32)(unsafe.Add(a, uint32(G))) = b5 + 1
	be = e6 + b5*24
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = b2
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = fX
	aK = e7
F:
	if aK == 0 {
		goto E
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if e8 == 0 {
		goto aQ
	}
	fa = e8
aR:
	if uint32(aK) <= 76 {
		goto aS
	}
	fb = 0
aT:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(fb<<1)+uint32(_consts[3]))))
	jt = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	ju = Fn27816(m, js+24457136, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	Fn8924(m, 0, 2, 8576936, b - -64)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
G:
	as = b + 336
	fO = 0
	kG = *(*int32)(unsafe.Add(a, uint32(as)))
	if fO < kG {
		goto aU
	}
aV:
	kK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	Fn27978(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	o = l1
	t = U
	p = b
	q = f
	r = h
	k = i
d:
	if x != 0 {
		goto aW
	}
aX:
	if aA != 0 {
		goto aY
	}
aZ:
	ck = 2
	if k == 0 {
		bp = o
		aS = p
		bq = ck
		Z = q
		aa = r
		aT = k
		goto n
	}
	if t <= 0 {
		bp = o
		aS = p
		bq = ck
		Z = q
		aa = r
		aT = k
		goto n
	}
	aR = k + 12
	fR = t
a0:
	kN = *(*int32)(unsafe.Add(a, uint32(aR-4)))
	kO = Fn12021(m, kN)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aR-8)))
	if kP != 0 {
		goto a1
	}
a2:
	fS = fR - 1
	if fS != 0 {
		aR = aR + 20
		fR = fS
		goto a0
	}
	bp = o
	aS = p
	bq = ck
	Z = q
	aa = r
	aT = k
n:
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bq
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if kS&64 != 0 {
		goto H
	}
	kT = *(*int32)(unsafe.Add(a, uint32(Z)))
	fT = kT - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fT
	if fT != 0 {
		goto H
	}
	Fn9438(m, Z)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
H:
	if aa != 0 {
		goto a3
	}
a4:
	if aT == 0 {
		aU = aS
		goto i
	}
	Fn9438(m, aT)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	aU = aS
	goto i
aq:
	Fn9524(m, 3, 6)
	a = m.M
	f0 = m.ExcPending
	if f0 == 0 {
		L = n
		N = 1
		O = n
		P = n
		goto f
	}
a:
	return
ar:
	if cm == 7 {
		goto a5
	}
	cn = 1
	co = Fn9542(m, aW, cn)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if co != 0 {
		cp = co
		goto as
	}
	L = aW
	N = 9
	O = cn
	P = 26
	goto f
a5:
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	ab = n
	ac = f1
	goto at
au:
	L = l0 - -64
	N = at
	O = 2
	P = 6
	goto f
l:
	cv = 5
	if uint32(aV) < uint32(cv) {
		v = n
		Q = ad
		goto g
	}
	cw = l0 + 112
	bs = 7
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cx != bs {
		goto a6
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = f8
a7:
	cy = 6
	if aV != cy {
		v = aZ
		Q = ad
		goto g
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cz == 7 {
		v = aZ
		Q = ad
		goto g
	}
	if cz == 1 {
		v = aZ
		Q = ad
		goto g
	}
	L = l0 + 128
	N = at
	O = cy
	P = bs
	goto f
av:
	if cq == 1 {
		ad = n
		goto l
	}
	cr = 4
	cs = Fn9542(m, aY, cr)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if cs != 0 {
		br = cs
		goto aw
	}
	L = aY
	N = at
	O = cr
	P = 17
	goto f
a6:
	if cx == 1 {
		aZ = 0
		goto a7
	}
	L = cw
	N = at
	O = cv
	P = bs
	goto f
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if cA == 0 {
		goto a8
	}
	cB = 0
	A = Fn9488(m, 4, cA+1, cB)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if cC == 0 {
		goto a9
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	u = 0
	au = gd
	cD = cC
	B = cB
ba:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	if cE != 0 {
		goto bb
	}
	bu = u
	a0 = B
bc:
	cS = cD - 1
	if cS != 0 {
		u = bu
		au = au + (gc<<1&8 ^ 24)
		cD = cS
		B = a0
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(A+bu<<2))) = 0
	if a0 != 0 {
		f = a0
		h = A
		goto C
	}
j:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if cT == 0 {
		goto I
	}
	bv = A + 4
	cU = cT
bd:
	Fn9438(m, cU)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cV != 0 {
		bv = bv + 4
		cU = cV
		goto bd
	}
I:
	Fn9438(m, A)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aU = b
	goto i
a8:
	Fn9538(m, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	aU = b
	goto i
a9:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto I
bb:
	if cE == 6 {
		goto be
	}
	cF = Fn11641(m, au)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if cF == 0 {
		C = u
		goto e
	}
	d = cF
J:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u|cG == 0 {
		goto bf
	}
	cJ = u + 1
	cK = d + 16
	gj = Fn27955(m, cK)
	a = m.M
	if gj == cG {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cJ
	Fn11873(m, 8784474, b+304)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cL&64 != 0 {
		C = u
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = gl - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		C = u
		goto e
	}
	if cL&128 == 0 {
		cN = u
		goto K
	}
	Fn27978(m, d)
	a = m.M
	C = u
e:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(A+C<<2))) = cO
	if B == cO {
		goto j
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if gn&64 != 0 {
		goto j
	}
	gp = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = gp - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		goto j
	}
	Fn9438(m, B)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto j
bg:
	if u != 0 {
		bt = B
		goto L
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if gr&64 != 0 {
		bt = d
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gs + 1
	bt = d
L:
	gt = Fn9494(m, cK)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A+u<<2))) = gt
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cQ&64 != 0 {
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = gv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto o
	}
	if cQ&128 != 0 {
		goto bh
	}
	Fn9438(m, d)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
o:
	bu = cJ
	a0 = bt
	goto bc
be:
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if ge&64 != 0 {
		d = av
		goto J
	}
	gf = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = gf + 1
	d = av
	goto J
K:
	Fn9438(m, d)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	C = cN
	goto e
bf:
	aw = 0
	Fn11873(m, 8826036, aw)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cH&64 != 0 {
		C = aw
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = gi - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		C = aw
		goto e
	}
	if cH&128 == 0 {
		cN = aw
		goto K
	}
	Fn27978(m, d)
	a = m.M
	C = aw
	goto e
bh:
	Fn27978(m, d)
	a = m.M
	goto o
ay:
	gB = Fn9493(m, 1, 4)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = Fn9493(m, 4, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	x = gB
	aA = gD
	goto D
az:
	gH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cY = cX
	ae = 0
	R = gH
	cZ = 0
bi:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if gI&4 != 0 {
		goto bj
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ax = gJ
	c0 = R + 24
bk:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if c1 != 6 {
		goto bl
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if gM&64 != 0 {
		w = ay
		goto M
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = gN + 1
	w = ay
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if c2 == 0 {
		goto bm
	}
	c4 = c2 + ae + 1
	if ax == 0 {
		goto N
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if c5 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = w
	gR = Fn11283(m, D, ax, b+352)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	S = c5 + c4 + 1
h:
	c6 = cY - 1
	if c6 != 0 {
		cY = c6
		ae = S
		R = c0
		cZ = ax
		goto bi
	}
	c7 = S + 4
	goto aA
bj:
	ax = cZ
	c0 = R + 16
	goto bk
bl:
	if c1 == 0 {
		S = ae
		goto h
	}
	gK = Fn11646(m, R)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	w = gK
	goto M
bm:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if gO&64 != 0 {
		S = ae
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(w)))
	c3 = gP - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		S = ae
		goto h
	}
	Fn9438(m, w)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	S = ae
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = w
	gT = Fn11300(m, D, b+352)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	S = c4
	goto h
aB:
	gX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	af = c9
	db = da
	dc = 0
	a1 = c8
	ag = gX
bn:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if gY&4 != 0 {
		goto bo
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	az = gZ
	dd = ag + 24
bp:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if g0 == 0 {
		a2 = af
		a3 = a1
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = af
	if az != 0 {
		goto bq
	}
	by = af
br:
	bz = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bz != 0 {
		goto bs
	}
bt:
	bA = a1 + 4
	df = by + bz
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(g2)
	bB = df + 1
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if g3&64 != 0 {
		a2 = bB
		a3 = bA
		goto p
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	dg = g4 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg
	if dg != 0 {
		a2 = bB
		a3 = bA
		goto p
	}
	Fn9438(m, ah)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	a2 = bB
	a3 = bA
p:
	dh = db - 1
	if dh != 0 {
		af = a2
		db = dh
		dc = az
		a1 = a3
		ag = dd
		goto bn
	}
	goto aC
bo:
	az = dc
	dd = ag + 16
	goto bp
bq:
	bx = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bx != 0 {
		goto bu
	}
bv:
	de = af + bx
	g1 = 61
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(g1)
	by = de + 1
	goto br
bu:
	base.MemoryCopy(m, af, az+16, bx)
	goto bv
bs:
	base.MemoryCopy(m, by, ah+16, bz)
	goto bt
m:
	if Q == 0 {
		goto O
	}
	X = b + 336
	jM = Fn27955(m, Q)
	a = m.M
	cd = jM + 1
	aO = Fn27977(m, cd)
	a = m.M
	if aO == 0 {
		goto P
	}
	if cd == 0 {
		goto P
	}
	base.MemoryCopy(m, aO, Q, cd)
P:
	if aO != 0 {
		goto bw
	}
	fs = 48
bx:
	bk = fs
by:
	if bk == 0 {
		goto O
	}
	ft = *(*int32)(unsafe.Add(a, _consts[2]))
	if ft == 0 {
		goto bz
	}
	fv = ft
bA:
	if uint32(bk) <= 76 {
		goto bB
	}
	fw = 0
bC:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(fw<<1)+uint32(_consts[3]))))
	jR = *(*int32)(unsafe.Add(a, uint32(fv)+20))
	jS = Fn27816(m, jQ+24457136, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jS
	Fn8924(m, 0, 2, 8576108, b+16)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
O:
	if h != 0 {
		goto bD
	}
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8988939
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 8740388
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f + 16
	jX = *(*int32)(unsafe.Add(a, _consts[4]))
	if x != 0 {
		goto bE
	}
	fz = jX
bF:
	jY = Fn12044(m, b+348, 8740366, fy, b+336, b+320, fz)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	bl = jY
bG:
	ar = b + 336
	fA = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fA < j0 {
		goto bH
	}
bI:
	j4 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	Fn27978(m, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	if bl != 0 {
		goto bJ
	}
	fH = l0 + 80
	fI = Fn11253(m)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ka == 10 {
		goto bK
	}
	aQ = fH
bL:
	Fn11797(m, aQ)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fI
	fJ = aQ
bM:
	J = Fn9460(m)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if kg&64 == 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = f
	fK = Fn9485(m, W<<2)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = fK
	kj = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+28)) = uint8(kj)
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aA
	kk = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(J))) = kk
	if cc != 0 {
		goto bP
	}
bQ:
	kD = *(*int32)(unsafe.Add(a, _consts[5]))
	kE = Fn11500(m, J, kD)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kE
	bp = l1
	aS = b
	bq = 265
	Z = f
	aa = h
	aT = i
	goto n
aD:
	dj = b + 336
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(dj))) = 0
	dk = 0
	W = dk
	cc = dk
	goto m
aF:
	bD = a4
	dn = a4 + 1
	bE = dm
	do = y + 16
	goto aG
aH:
	if bE != 0 {
		goto bR
	}
	s = i + j*20
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if dp == 10 {
		goto bS
	}
	bF = y
	dr = dp
bT:
	switch dr&255 - 7 {
	case 0:
		goto bU
	default:
	case 2:
		goto bV
	}
	Fn9533(m, 2, 8531752, 0)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	o = l1
	t = j
	p = b
	q = f
	r = h
	k = i
	goto d
bR:
	Fn9533(m, 2, 8414517, 0)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	o = l1
	t = j
	p = b
	q = f
	r = h
	k = i
	goto d
Q:
	U = j + 1
	goto aI
b:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e0&64 != 0 {
		goto q
	}
	jl = *(*int32)(unsafe.Add(a, uint32(g)))
	e1 = jl - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 != 0 {
		goto q
	}
	if e0&128 != 0 {
		goto bW
	}
	Fn9438(m, g)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
q:
	if e == -1 {
		o = l1
		t = j
		p = b
		q = f
		r = h
		k = i
		goto d
	}
	goto Q
r:
	eY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eY&64 != 0 {
		e = ap
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(T)))
	eZ = jj - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		e = ap
		goto b
	}
	if eY&128 != 0 {
		goto bX
	}
	Fn9438(m, T)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	e = ap
	goto b
k:
	eW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if eW&64 != 0 {
		goto s
	}
	jh = *(*int32)(unsafe.Add(a, uint32(F)))
	eX = jh - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	if eX != 0 {
		goto s
	}
	if eW&128 != 0 {
		goto bY
	}
	Fn9438(m, F)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
s:
	if aI == 0 {
		e = aJ
		goto b
	}
	T = aI
	ap = aJ
	goto r
t:
	i3 = Fn12041(m, b+352)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	i9 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if i9 != 0 {
		goto b0
	}
b1:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+352))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+356))
	eT = 268435456
	eU = jb
	b1 = jc
b2:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eT
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	jf = Fn12022(m, b1, 2, b+240)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b1
	eV = 0
b3:
	aI = 0
	F = aH
	aJ = eV
	goto k
u:
	bZ = 2
	eE = 0
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if iN&4 != 0 {
		goto b4
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+(iR|bZ)<<2)))
	if eH == -1 {
		b0 = eE
		goto v
	}
	eI = eH
b5:
	bc = eI + eG
	iS = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if iS != bZ {
		goto R
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if iT != 0 {
		goto R
	}
	an = bc
S:
	if an == 0 {
		goto b6
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if iV == 6 {
		goto b7
	}
	eK = Fn11641(m, an)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if eK != 0 {
		ao = eK
		goto w
	}
	T = E
	ap = -1
	goto r
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	Fn8924(m, 0, 2, 8880356, b+144)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	e = -1
	goto b
b9:
	Fn11873(m, 8485536, 0)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	e = -1
	goto b
bU:
	c = *(*int32)(unsafe.Add(a, uint32(bF)))
	aB = 0
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hs&4 != 0 {
		goto ca
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+(hw|aB)<<2)))
	if dB == -1 {
		bG = aB
		goto x
	}
	dC = dB
cb:
	a5 = dC + dA
	hx = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if hx != aB {
		goto T
	}
	hy = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if hy != 0 {
		goto T
	}
	ai = a5
U:
	if ai == 0 {
		goto cc
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if hA == 6 {
		goto cd
	}
	dE = Fn11641(m, ai)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if dE == 0 {
		o = l1
		t = j
		p = b
		q = f
		r = h
		k = i
		goto d
	}
	g = dE
V:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch z - 4 {
	case 0:
		goto ce
	default:
	case 2:
		goto cf
	}
W:
	dQ = *(*int32)(unsafe.Add(a, _consts[6]))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if bJ != g {
		goto cg
	}
ch:
	bP = 1
	dW = 0
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h4&4 != 0 {
		goto ci
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+(h8|bP)<<2)))
	if dZ == -1 {
		bQ = dW
		goto y
	}
	d0 = dZ
cj:
	a8 = d0 + dY
	h9 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if h9 != bP {
		goto X
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if ia != 0 {
		goto X
	}
	al = a8
Y:
	if al == 0 {
		goto ck
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if ic == 6 {
		goto cl
	}
	d2 = Fn11641(m, al)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	if d2 != 0 {
		E = d2
		goto u
	}
	e = -1
	goto b
bV:
	hh = *(*int32)(unsafe.Add(a, uint32(bF)))
	hi = *(*int32)(unsafe.Add(a, _consts[7]))
	ds = Fn11502(m, hh, 8701267, hi)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if ds == 0 {
		o = l1
		t = j
		p = b
		q = f
		r = h
		k = i
		goto d
	}
	hk = Fn9138(m, ds, 1, b+352, 8)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == -1 {
		o = l1
		t = j
		p = b
		q = f
		r = h
		k = i
		goto d
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+352))
	dt = Fn12034(m, hm)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dt
	if 0 <= dt {
		goto Q
	}
	du = *(*int32)(unsafe.Add(a, _consts[8]))
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	if dv == 0 {
		goto cm
	}
	dx = dv
cn:
	if uint32(du) <= 76 {
		goto co
	}
	dy = 0
cp:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(dy<<1)+uint32(_consts[3]))))
	hp = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	hq = Fn27816(m, ho+24457136, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	Fn8924(m, 0, 2, 8576825, b+80)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	o = l1
	t = j
	p = b
	q = f
	r = h
	k = i
	goto d
bS:
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+16)))
	bF = dq + 8
	dr = hg
	goto bT
cm:
	dw = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = dw
	dx = dw
	goto cn
co:
	dy = du
	goto cp
x:
	ai = bG
	goto U
ca:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aB) < uint32(ht) {
		goto cq
	}
cr:
	ai = 0
	goto U
cq:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dz = hu + 0
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+8)))
	if hv != 0 {
		bG = dz
		goto x
	}
	goto cr
cs:
	bG = aB
	goto x
T:
	dD = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if dD != -1 {
		dC = dD
		goto cb
	}
	goto cs
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8606529
	Fn11873(m, 8567156, b+96)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	o = l1
	t = j
	p = b
	q = f
	r = h
	k = i
	goto d
cd:
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if hB&64 != 0 {
		g = aC
		goto V
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = hC + 1
	g = aC
	goto V
cf:
	hR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(g+20))))
	if hR^1801678707|(hS^29797) != 0 {
		goto W
	}
	hT = Fn12003(m, 3, 6, b+352)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT != 0 {
		goto ct
	}
	dO = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+352))
	h0 = Fn12022(m, dP, dO, b+272)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dP
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h2
	e = 0
	goto b
ce:
	hE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if hE != 1701865840 {
		goto W
	}
	bH = 1
	dF = 0
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hF&4 != 0 {
		goto cu
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+(hJ|bH)<<2)))
	if dI == -1 {
		bI = dF
		goto z
	}
	dJ = dI
cv:
	a6 = dJ + dH
	hK = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if hK != bH {
		goto Z
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if hL != 0 {
		goto Z
	}
	aj = a6
aa:
	if aj == 0 {
		goto cw
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if hN == 6 {
		goto cx
	}
	dL = Fn11641(m, aj)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if dL != 0 {
		aH = dL
		goto t
	}
	e = -1
	goto b
z:
	aj = bI
	goto aa
cu:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bH) < uint32(hG) {
		goto cy
	}
cz:
	aj = 0
	goto aa
cy:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dG = hH + 16
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+8)))
	if hI != 0 {
		bI = dG
		goto z
	}
	goto cz
cA:
	bI = dF
	goto z
Z:
	dK = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dK != -1 {
		dJ = dK
		goto cv
	}
	goto cA
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 9266460
	Fn11873(m, 8567156, b+224)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	e = -1
	goto b
cx:
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if hO&64 != 0 {
		aH = aD
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = hP + 1
	aH = aD
	goto t
ct:
	hV = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = Fn8969(m, hV)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ak
	Fn8924(m, 0, 2, 9036453, b+288)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	a7 = -1
	dM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if dM&64 != 0 {
		e = a7
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ak)))
	dN = hY - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dN
	if dN != 0 {
		e = a7
		goto b
	}
	if dM&128 != 0 {
		goto cB
	}
	Fn9438(m, ak)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	e = a7
	goto b
cB:
	Fn27978(m, ak)
	a = m.M
	e = a7
	goto b
ab:
	if z != 8 {
		goto ac
	}
	kY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if kY != 8386658473162859890 {
		goto ac
	}
	bR = 1
	d3 = 0
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ih&4 != 0 {
		goto cC
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	il = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+(il|bR)<<2)))
	if d6 == -1 {
		bS = d3
		goto A
	}
	d7 = d6
cD:
	a9 = d7 + d5
	im = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if im != bR {
		goto ad
	}
	in = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if in != 0 {
		goto ad
	}
	am = a9
ae:
	if am == 0 {
		goto b9
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if d9 == 10 {
		goto cE
	}
	aF = am
	eb = d9
cF:
	if eb&255 != 4 {
		goto cG
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if j <= 0 {
		goto af
	}
	bb = i
	eh = j
cH:
	iu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ba != iu {
		goto cI
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if ej != -1 {
		ek = ej
		goto cJ
	}
af:
	if 3 <= uint32(ba) {
		goto b8
	}
	ek = ba
cJ:
	el = Fn12034(m, ek)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = el
	if 0 <= el {
		goto cK
	}
	em = *(*int32)(unsafe.Add(a, _consts[8]))
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	if en == 0 {
		goto cL
	}
	ep = en
cM:
	if uint32(em) <= 76 {
		goto cN
	}
	eq = 0
cO:
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(eq<<1)+uint32(_consts[3]))))
	ix = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	iy = Fn27816(m, iw+24457136, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	Fn8924(m, 0, 2, 8576825, b+160)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	e = -1
	goto b
cg:
	h3 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if z != h3 {
		goto ab
	}
	dR = 16
	bK = 0
	if z == bK {
		bO = bK
		goto ag
	}
	bL = g + dR
	bM = bJ + dR
	dS = z
cP:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if dT == dU {
		goto cQ
	}
	bO = dT - dU
ag:
	if bO != 0 {
		goto ab
	}
	goto ch
cQ:
	bN = 1
	dV = dS - bN
	if dV != 0 {
		bL = bL + bN
		bM = bM + bN
		dS = dV
		goto cP
	}
	bO = bK
	goto ag
y:
	al = bQ
	goto Y
ci:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bP) < uint32(h5) {
		goto cR
	}
cS:
	al = 0
	goto Y
cR:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dX = h6 + 16
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+8)))
	if h7 != 0 {
		bQ = dX
		goto y
	}
	goto cS
cT:
	bQ = dW
	goto y
X:
	d1 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if d1 != -1 {
		d0 = d1
		goto cj
	}
	goto cT
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9266551
	Fn11873(m, 8567156, b+112)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	e = -1
	goto b
cl:
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if id&64 != 0 {
		E = aE
		goto u
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ie + 1
	E = aE
	goto u
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(dQ)+248))
	if bT != g {
		goto cU
	}
cV:
	ew = 0
	ex = Fn12033(m, 8709579, 335544320, ew)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ex
	if 0 <= ex {
		e = ew
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, _consts[8]))
	ez = *(*int32)(unsafe.Add(a, _consts[2]))
	if ez == 0 {
		goto cW
	}
	eB = ez
cX:
	if uint32(ey) <= 76 {
		goto cY
	}
	eC = 0
cZ:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(eC<<1)+uint32(_consts[3]))))
	iD = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	iE = Fn27816(m, iC+24457136, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iE
	Fn8924(m, 0, 2, 8572936, b+192)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	e = -1
	goto b
A:
	am = bS
	goto ae
cC:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bR) < uint32(ii) {
		goto c0
	}
c1:
	am = 0
	goto ae
c0:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = ij + 16
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+8)))
	if ik != 0 {
		bS = d4
		goto A
	}
	goto c1
c2:
	bS = d3
	goto A
ad:
	d8 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if d8 != -1 {
		d7 = d8
		goto cD
	}
	goto c2
cE:
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+16)))
	aF = ea + 8
	eb = io
	goto cF
cG:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if ec == 10 {
		goto c3
	}
	ee = aF
	ef = ec
c4:
	switch ef&255 - 2 {
	case 0:
		goto c5
	case 1:
		goto c6
	case 2:
		goto c7
	case 3:
		goto c8
	case 4:
		goto c9
	case 5:
		goto da
	case 6:
		goto db
	case 7:
		goto dc
	case 8, 9, 13, 15:
		goto dd
	case 10:
		goto de
	case 11:
		goto df
	case 12:
		goto dg
	case 14:
		goto dh
	case 16:
		goto di
	case 17:
		goto dj
	default:
		eg = 8710061
	}
dk:
	l = eg
c:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	Fn11873(m, 8678126, b+176)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	e = -1
	goto b
di:
	eg = 8704188
	goto dk
c6:
	l = 8779819
	goto c
c5:
	l = 8799752
	goto c
dd:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	l = 8493834
	goto c
dh:
	l = 8894789
	goto c
dg:
	l = 8890053
	goto c
da:
	l = 8414624
	goto c
df:
	l = 8837936
	goto c
de:
	l = 8838188
	goto c
dc:
	l = 8868385
	goto c
c9:
	l = 8757634
	goto c
c8:
	l = 8493975
	goto c
c7:
	l = 8459706
	goto c
db:
	iq = *(*int32)(unsafe.Add(a, uint32(ee)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+16))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	l = is + 16
	goto c
c3:
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+16)))
	ee = ed + 8
	ef = ip
	goto c4
cI:
	ei = eh - 1
	if ei != 0 {
		bb = bb + 20
		eh = ei
		goto cH
	}
	goto af
cK:
	e = 0
	goto b
cL:
	eo = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = eo
	ep = eo
	goto cM
cN:
	eq = em
	goto cO
ah:
	if z != 3 {
		goto ai
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(g+18))))
	if iG^29808|(iH^121) != 0 {
		goto ai
	}
	eD = 0
	Fn8924(m, eD, 2, 8697950, eD)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	e = -1
	goto b
cU:
	iA = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if z != iA {
		goto ah
	}
	er = 16
	bU = 0
	if z == bU {
		bY = bU
		goto aj
	}
	bV = g + er
	bW = bT + er
	es = z
dl:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if et == eu {
		goto dm
	}
	bY = et - eu
aj:
	if bY != 0 {
		goto ah
	}
	goto cV
dm:
	bX = 1
	ev = es - bX
	if ev != 0 {
		bV = bV + bX
		bW = bW + bX
		es = ev
		goto dl
	}
	bY = bU
	goto aj
cW:
	eA = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = eA
	eB = eA
	goto cX
cY:
	eC = ey
	goto cZ
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	Fn8924(m, 0, 2, 8851788, b+208)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	e = -1
	goto b
v:
	an = b0
	goto S
b4:
	iO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bZ) < uint32(iO) {
		goto dn
	}
do:
	an = 0
	goto S
dn:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eF = iP + 32
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+8)))
	if iQ != 0 {
		b0 = eF
		goto v
	}
	goto do
dp:
	b0 = eE
	goto v
R:
	eJ = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if eJ != -1 {
		eI = eJ
		goto b5
	}
	goto dp
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9266582
	Fn11873(m, 8567156, b+128)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	T = E
	ap = -1
	goto r
w:
	eL = 16
	eM = 0
	eN = Fn9264(m, E+eL, ao+eL, 40, eM, eM)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if eN == 0 {
		goto dq
	}
	i0 = Fn9138(m, eN, 1073741825, b+352, 8)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if i0 == -1 {
		aI = E
		F = ao
		aJ = -1
		goto k
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i2
	aI = E
	F = ao
	aJ = 0
	goto k
b7:
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if iW&64 != 0 {
		ao = aG
		goto w
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = iX + 1
	ao = aG
	goto w
dq:
	aI = E
	F = ao
	aJ = -1
	goto k
bZ:
	eO = *(*int32)(unsafe.Add(a, _consts[8]))
	eP = *(*int32)(unsafe.Add(a, _consts[2]))
	if eP == 0 {
		goto dr
	}
	eR = eP
ds:
	if uint32(eO) <= 76 {
		goto dt
	}
	eS = 0
du:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(eS<<1)+uint32(_consts[3]))))
	i6 = *(*int32)(unsafe.Add(a, uint32(eR)+20))
	i7 = Fn27816(m, i5+24457136, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i7
	Fn8924(m, 0, 2, 8567761, b+256)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	eV = -1
	goto b3
dr:
	eQ = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = eQ
	eR = eQ
	goto ds
dt:
	eS = eO
	goto du
dv:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+356))
	je = *(*int32)(unsafe.Add(a, uint32(b)+352))
	eT = 67108864
	eU = jd
	b1 = je
	goto b2
b0:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if ja == 119 {
		goto dv
	}
	goto b1
bY:
	Fn27978(m, F)
	a = m.M
	goto s
bX:
	Fn27978(m, T)
	a = m.M
	e = ap
	goto b
bW:
	Fn27978(m, g)
	a = m.M
	goto q
dw:
	W = U
	cc = 1
	goto m
E:
	V = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if V == bf {
		goto ak
	}
	H = b + 336
	if bf|V < 0 {
		aM = 8
		goto al
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	jw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bg != jw {
		goto dx
	}
	jy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bg != 0 {
		goto dy
	}
	b6 = 8
dz:
	b7 = Fn27980(m, jy, b6*24)
	a = m.M
	if b7 == 0 {
		aM = 48
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b7
	jz = *(*int32)(unsafe.Add(a, uint32(H)))
	fc = b7
	b8 = jz
dA:
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8 + fd
	aL = fc + b8*24
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = 0
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aL))) = fd
	aM = fe
al:
	if aM != 0 {
		goto dB
	}
	I = b + 336
	if V < 0 {
		goto dC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	jE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bh != jE {
		goto dD
	}
	jG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bh != 0 {
		goto dE
	}
	b9 = 8
dF:
	ca = Fn27980(m, jG, b9*24)
	a = m.M
	if ca == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ca
	jH = *(*int32)(unsafe.Add(a, uint32(I)))
	cb = jH
	fj = ca
dH:
	*(*int32)(unsafe.Add(a, uint32(I))) = cb + 1
	bi = fj + cb*24
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = V
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = fY
	aN = fk
am:
	if aN == 0 {
		goto ak
	}
	fl = *(*int32)(unsafe.Add(a, _consts[2]))
	if fl == 0 {
		goto dI
	}
	fn = fl
dJ:
	if uint32(aN) <= 76 {
		goto dK
	}
	fo = 0
dL:
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(fo<<1)+uint32(_consts[3]))))
	jJ = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	jK = Fn27816(m, jI+24457136, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	Fn8924(m, 0, 2, 8576936, b+32)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto G
aK:
	aK = 8
	goto F
aL:
	jp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b5 = bd
	e6 = jp
	goto aP
aM:
	b3 = bd << 1
	goto aN
aO:
	aK = 48
	goto F
aQ:
	e9 = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = e9
	fa = e9
	goto aR
aS:
	fb = aK
	goto aT
ak:
	fp = e5 - 1
	if fp != 0 {
		aq = aq + 20
		e5 = fp
		goto aJ
	}
	goto dw
dx:
	jx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fc = jx
	b8 = bg
	goto dA
dy:
	b6 = bg << 1
	goto dz
dB:
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	if ff == 0 {
		goto dM
	}
	fh = ff
dN:
	if uint32(aM) <= 76 {
		goto dO
	}
	fi = 0
dP:
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(fi<<1)+uint32(_consts[3]))))
	jB = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	jC = Fn27816(m, jA+24457136, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	Fn8924(m, 0, 2, 8576863, b+48)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto G
dM:
	fg = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = fg
	fh = fg
	goto dN
dO:
	fi = aM
	goto dP
dC:
	aN = 8
	goto am
dD:
	jF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cb = bh
	fj = jF
	goto dH
dE:
	b9 = bh << 1
	goto dF
dG:
	aN = 48
	goto am
dI:
	fm = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = fm
	fn = fm
	goto dJ
dK:
	fo = aN
	goto dL
dQ:
	Fn27978(m, aO)
	a = m.M
	bk = 48
	goto by
bw:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	jN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aP != jN {
		goto dR
	}
	jP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aP != 0 {
		goto dS
	}
	ce = 8
dT:
	cf = Fn27980(m, jP, ce*24)
	a = m.M
	if cf == 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cf
	fq = cf
dU:
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
	bj = fq + aP*24
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = aO
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(bj))) = 3
	fs = fr
	goto bx
dR:
	jO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fq = jO
	goto dU
dS:
	ce = aP << 1
	goto dT
bz:
	fu = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = fu
	fv = fu
	goto bA
bB:
	fw = bk
	goto bC
bD:
	jU = *(*int32)(unsafe.Add(a, _consts[4]))
	if x != 0 {
		goto dV
	}
	fx = jU
dW:
	jV = Fn12044(m, b+348, f+16, 1, b+336, h, fx)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	bl = jV
	goto bG
dV:
	fx = x
	goto dW
bE:
	fz = x
	goto bF
bH:
	cg = 12
	fB = fA
dX:
	j1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1+cg)))
	Fn27978(m, j2)
	a = m.M
	fC = fB + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fC < j3 {
		cg = cg + 24
		fB = fC
		goto dX
	}
	goto bI
bJ:
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	if fD == 0 {
		goto dY
	}
	fF = fD
dZ:
	if uint32(bl) <= 76 {
		goto d0
	}
	fG = 0
d1:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(fG<<1)+uint32(_consts[3]))))
	j6 = *(*int32)(unsafe.Add(a, uint32(fF)+20))
	j7 = Fn27816(m, j5+24457136, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = j7
	Fn8924(m, 0, 2, 8576155, b)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	o = l1
	t = W
	p = b
	q = f
	r = h
	k = i
	goto d
dY:
	fE = 25709480
	*(*int32)(unsafe.Add(a, _consts[2])) = fE
	fF = fE
	goto dZ
d0:
	fG = bl
	goto d1
d2:
	kd = Fn9640(m, bm, fI)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd == -1 {
		o = l1
		t = W
		p = b
		q = f
		r = h
		k = i
		goto d
	}
	fJ = bm + 8
	goto bM
bK:
	bm = *(*int32)(unsafe.Add(a, uint32(fH)))
	kb = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if kb != 0 {
		goto d2
	}
	aQ = bm + 8
	goto bL
bN:
	kh = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = kh + 1
	goto bO
bP:
	K = i
	fL = W
	bn = fK
d3:
	kl = *(*int32)(unsafe.Add(a, uint32(K+8)))
	km = Fn12021(m, kl)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(K+4)))
	switch kn - 1 {
	case 0:
		goto d4
	case 1:
		goto d5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
an:
	fN = fL - 1
	if fN != 0 {
		K = K + 20
		fL = fN
		bn = bn + 4
		goto d3
	}
	goto bQ
ao:
	if Y == 0 {
		goto an
	}
	ku = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	*(*int32)(unsafe.Add(a, uint32(Y)+84)) = ku | 1
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+64)))
	kw = kv | 16
	*(*uint16)(unsafe.Add(a, uint32(Y)+64)) = uint16(kw)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 265
	kx = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(fJ)))
	kz = *(*int32)(unsafe.Add(a, uint32(K)))
	kA = Fn11302(m, ky, kz, b+352)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci
	kC = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = kC + 1
	goto an
d5:
	kr = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ks = Fn8973(m, kr)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	Y = ks
	goto ao
d4:
	ko = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if ch != 67108864 {
		goto d6
	}
	bo = 8622652
B:
	fM = 0
	kp = Fn9184(m, ko, bo, fM, fM)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	Y = kp
	goto ao
d7:
	bo = 9225977
	goto B
d6:
	if ch == 335544320 {
		goto d7
	}
	if ch != 268435456 {
		bo = 0
		goto B
	}
	bo = 8425703
	goto B
aU:
	cj = 12
	fP = fO
d8:
	kH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+cj)))
	Fn27978(m, kI)
	a = m.M
	fQ = fP + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if fQ < kJ {
		cj = cj + 24
		fP = fQ
		goto d8
	}
	goto aV
aW:
	Fn9438(m, x)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto aX
aY:
	Fn9438(m, aA)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto aZ
a1:
	kQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	kR = Fn12021(m, kQ)
	a = m.M
	goto a2
a3:
	fU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fU != 0 {
		goto d9
	}
ap:
	Fn9438(m, aa)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto a4
d9:
	cl = aa + 4
	fV = fU
ea:
	Fn9438(m, fV)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fW != 0 {
		cl = cl + 4
		fV = fW
		goto ea
	}
	goto ap
	goto ap
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cd, ce, v, w, A, cf, c, ag, B, C, d, cg, ch, ah, ci, p int32
	var ai, cj, aj, ak, ck, cl, cm, al, cn, D, co, cp, am, an, ao, cq int32
	var cr, cs, ap, ct, cu, cv, E, cw, aq, ar, as, cx, at, cy, q, au int32
	var cz, av, aw, cA, cB, cC, ax, cD, F, cE, cF, ay, az, aA, cG, cH int32
	var cI, aB, cJ, cK, cL, G, cM, aC, aD, aE, cN, aF, cO, h, cP, cQ int32
	var aG, aH, cR, cS, cT, aI, cU, H, cV, cW, aJ, aK, aL, cX, cY, I int32
	var cZ, c0, c1, c2, c3, aM, c4, aN, aO, c5, r, e, c6, aP, c7, aQ int32
	var aR, c8, c9, da, aS, db, J, dc, dd, aT, aU, aV, de, df, dg, aW int32
	var dh, di, dj, K, dk, aX, aY, aZ, dl, a0, dm, dn, do, a1, a2, dp int32
	var dq, dr, a3, ds, L, dt, du, a4, a5, a6, dv, dw, N, dx, O, a7 int32
	var a8, dy, a9, dz, ba, bb, bc, dA, bd, dB, be, dC, g, dD, bf, dE int32
	var dF, dG, s, dH, dI, dJ, dK, dL, dM, bg, f, dN, dO, bh, bi, dP int32
	var dQ, P, Q, dR, bj, R, bk, x, y, dS, bl, dT, dU, bm, S, bn int32
	var T, z, U, dV, dW, dX, dY, dZ, bo, bp, V, d0, d1, d2, bq, d3 int32
	var br, bs, d4, bt, d5, bu, d6, d7, bv, d8, d9, ea, eb, t, W, ec int32
	var i, k, ed, ee, X, bw, Y, bx, by, bz, bA, Z, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, aa, l, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, u, ab, bW, bX, ef, bY, eg, bZ, b0, ac, b1, n, ad int32
	var b2, eh, b3, ae, b4, ei, b5, af, b6, o, b7, b8, ej, b9, ca, cb int32
	var cc, ek, j, b, el int32
	_ = dP
	cd = m.G0
	m.G0 = cd - 32
	ce = m.G0
	if ce < 0 {
		goto r
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if v == 8 {
		goto s
	}
	if l4&918272 == 0 {
		goto d
	}
	if l4&1073741824 == 0 {
		goto d
	}
	if v&6 == 0 {
		goto d
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	switch cf - 31 {
	case 0, 17, 19, 27, 34, 35, 36, 47, 67, 75, 85, 86, 95, 109, 125, 154, 165:
		goto d
	default:
		b = 1
	}
a:
	el = m.G0
	m.G0 = el + 32
	return b & 1
r:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if c == 8 {
		goto t
	}
	if l5&918272 == 0 {
		goto c
	}
	if l5&1073741824 == 0 {
		goto c
	}
	if c&6 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C == 22 {
		goto c
	}
	if C == 126 {
		goto c
	}
	if C != 78 {
		goto b
	}
c:
	d = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	switch cg {
	case 0, 31, 42, 49, 57, 58, 61, 70, 114, 122, 123, 127, 140, 156, 167, 169, 171, 172, 186, 187, 188, 195, 198, 208:
		b = d
		goto a
	case 1:
		goto u
	case 2, 3, 12:
		goto g
	case 4:
		goto v
	case 5:
		goto w
	case 6, 7:
		goto h
	case 8, 53:
		goto x
	case 9, 10, 11:
		goto y
	case 13:
		goto z
	case 14, 52:
		goto A
	case 15:
		goto B
	case 16, 17, 196:
		goto C
	case 18, 19, 20, 21, 48, 170:
		goto D
	case 22:
		goto E
	case 23:
		goto F
	case 24:
		goto G
	default:
	case 26:
		goto H
	case 34, 36:
		goto I
	case 35, 37:
		goto J
	case 43, 44, 46, 47, 152:
		goto K
	case 51:
		goto L
	case 54, 55, 56:
		goto M
	case 64:
		goto N
	case 65, 66, 67, 100, 117, 185:
		goto O
	case 71:
		goto P
	case 72:
		goto Q
	case 74:
		goto k
	case 77, 125:
		goto R
	case 78:
		goto S
	case 84, 155:
		goto T
	case 89:
		goto U
	case 90:
		goto V
	case 115:
		goto W
	case 121:
		goto X
	case 154:
		goto Y
	case 166:
		goto Z
	case 168:
		goto aa
	case 183, 203:
		goto ab
	case 190:
		goto ac
	case 194:
		goto ad
	}
b:
	b = 1
	goto a
ae:
	if A != 115 {
		b = w
		goto a
	}
	goto d
s:
	w = 1
	if l4&w == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	switch A - 22 {
	case 0, 1, 8, 45, 62, 68, 69:
		goto d
	case 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 63, 64, 65, 66, 67:
		b = w
		goto a
	default:
	}
	switch A - 140 {
	case 0, 8, 13, 14, 28, 43, 63:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		b = w
		goto a
	default:
		goto ae
	}
t:
	ag = 1
	if l5&ag == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B == 30 {
		goto c
	}
	if B == 78 {
		goto c
	}
	if B == 126 {
		goto c
	}
	b = ag
	goto a
Z:
	if v == 1 {
		goto af
	}
	ca = -486539265
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if cb == 0 {
		j = ca
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cc < 0 {
		j = ca
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cb+cc*24)))
	j = ek
e:
	b = base.B2i32(j&551551999 != 536871040)
	goto a
T:
	if c != 0 {
		goto ag
	}
	bv = 1
ah:
	b = bv
	goto a
S:
	if l4&2046 != 128 {
		goto b
	}
	b = int32(uint32(l5)>>30) & base.B2i32(l5&918272 != 0) & base.B2i32(c == 8)
	goto a
R:
	b = base.B2i32(l4&2046 != 128)
	goto a
ad:
	if l5&1022 != 128 {
		goto b
	}
	b = base.B2i32(l4&896 != 0)
	goto a
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch d7 - 5 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		b = d
		goto a
	default:
	}
	b = base.B2i32(l4&352 != 0)
	goto a
V:
	b = base.B2i32(l5&928|l4&256 != 0)
	goto a
W:
	b = base.B2i32(l5&416|l4&256 != 0)
	goto a
U:
	b = base.B2i32(l5&384 != 0)
	goto a
N:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V&33554432 != 0 {
		goto al
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = d1 + d2<<4
am:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if d3 == 11 {
		goto b
	}
	if V&256 == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(br) <= uint32(bs) {
		goto ao
	}
	if V&16384 == 0 {
		b = d
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bu = d5 + bs*20
ap:
	d6 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	b = base.B2i32(d6&33554431 != 0)
	goto a
ac:
	b = base.B2i32(l4&1022 != 128)
	goto a
X:
	b = base.B2i32(l4&1022 != 64)
	goto a
Q:
	bp = 0
	b = base.B2i32(c == bp) | base.B2i32(l5&898 != bp)
	goto a
P:
	bo = 0
	b = base.B2i32(l5&896 != bo) & base.B2i32(c != bo)
	goto a
M:
	b = base.B2i32(l5&384 != 0)
	goto a
G:
	if l4&766 != 0 {
		goto b
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if dz == 8 {
		goto aq
	}
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bd == 0 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	be = dB + bd*24
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if dC&2 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if g == 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+252))
	if dD != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+240))
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if dE != 4550 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	if dF != 7284 {
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if dG != 0 {
		goto b
	}
	s = 1
	dH = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if dH != 0 {
		b = s
		goto a
	}
	if c != 1 {
		b = s
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dI != 0 {
		b = s
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if dJ&2 != 0 {
		goto as
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = dL + dM<<4
at:
	f = *(*int32)(unsafe.Add(a, uint32(bg)))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dN != 0 {
		goto au
	}
av:
	bh = g + 88
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bi == 0 {
		goto aw
	}
	P = bi
ax:
	Q = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(Q+(dR|P)<<2)))
	if bj == -1 {
		goto ay
	}
	R = bj + Q
	bk = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if bk == f {
		T = R
		goto l
	}
	x = R
	y = bk
az:
	dS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if dS != P {
		goto j
	}
	if y == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bl != dT {
		goto j
	}
	dU = Fn27942(m, y+16, f+16, bl)
	a = m.M
	if dU == 0 {
		T = x
		goto l
	}
j:
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bm == -1 {
		goto aA
	}
	S = bm + Q
	bn = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bn != f {
		x = S
		y = bn
		goto az
	}
	T = S
l:
	z = T
m:
	if z != 0 {
		goto aB
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	b = base.B2i32(dZ&128 == 0)
	goto a
F:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if dx == 8 {
		goto aC
	}
	if l4&1966080 != 0 {
		goto b
	}
aD:
	a9 = 1
	if l4&892 != 0 {
		b = a9
		goto a
	}
	if c == 0 {
		b = a9
		goto a
	}
	b = base.B2i32(l5&897 != 0)
	goto a
ab:
	b = base.B2i32(l4&918272 != 0)
	goto a
k:
	b = base.B2i32(l4&918272 != 0)
	goto a
E:
	if l4&1024 != 0 {
		goto b
	}
	goto k
H:
	e = 1
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch c6 - e {
	case 0:
		goto aE
	case 1, 2, 11:
		goto aF
	case 3, 4:
		goto aG
	case 5, 6:
		goto aH
	case 7:
		goto aI
	case 8, 9, 10:
		goto aJ
	default:
		b = e
		goto a
	}
D:
	if l4&1022 == 2 {
		goto aK
	}
	if l5&1022 == 2 {
		b = d
		goto a
	}
	b = base.B2i32((l4|l5)&393472 != 0)
	goto a
B:
	b = int32(uint32((l4|l5)&256) >> 8)
	goto a
A:
	if l4&256 != 0 {
		goto b
	}
	if l4&32 == 0 {
		b = d
		goto a
	}
	switch v {
	case 0:
		r = d
		goto i
	case 1:
		goto aL
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aN == 0 {
		r = d
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO < 0 {
		r = d
		goto i
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO*24)+4)))
	r = c5
i:
	b = r ^ 1
	goto a
Y:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if cZ&1 == 0 {
		b = d
		goto a
	}
	b = base.B2i32(l4&288 != 0)
	goto a
K:
	b = base.B2i32(l4&288 != 0)
	goto a
J:
	b = base.B2i32(l4&974 != 0)
	goto a
I:
	b = base.B2i32(l4&972 != 0)
	goto a
z:
	b = base.B2i32(l4&942 != 0)
	goto a
y:
	if l4&1022 == 64 {
		goto aM
	}
aN:
	b = base.B2i32((l4|l5)&992 != 0)
	goto a
x:
	b = base.B2i32((l4|l5)&384 != 0)
	goto a
h:
	h = 1
	if (l4|l5)&992 != 0 {
		b = h
		goto a
	}
	switch c {
	case 0:
		b = h
		goto a
	case 1:
		goto aO
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aJ == 0 {
		b = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aK < 0 {
		b = h
		goto a
	}
	aL = aJ + aK*24
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if cX&1 == 0 {
		b = h
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	I = cY
n:
	b = int32(uint32(I) >> 31)
	goto a
w:
	q = 1
	switch c {
	case 0:
		b = q
		goto a
	case 1:
		goto aP
	default:
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if ay == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az < 0 {
		goto b
	}
	aA = ay + az*24
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if cG&1 == 0 {
		b = q
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if 0 < cH {
		goto h
	}
	if c != 1 {
		goto aQ
	}
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = cI
aS:
	if aB&33554432 != 0 {
		goto aT
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = cK + cL<<4
aU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if cM != 4 {
		goto b
	}
	aF = G
aV:
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 0 <= cO {
		b = 1
		goto a
	}
	goto h
g:
	b = base.B2i32((l4|l5)&960 != 0)
	goto a
v:
	p = 1
	switch c {
	case 0:
		b = p
		goto a
	case 1:
		goto aW
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if an < 0 {
		goto b
	}
	ao = am + an*24
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if cq&1 == 0 {
		b = p
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if 0 < cr {
		goto g
	}
	if c != 1 {
		goto aX
	}
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = cs
aZ:
	if ap&33554432 != 0 {
		goto a0
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = cu + cv<<4
a1:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cw == 4 {
		at = E
		goto o
	}
	goto b
u:
	if l4&1022 == 128 {
		goto a2
	}
a3:
	b = base.B2i32((l4|l5)&960 != 0)
	goto a
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ch != 168 {
		b = d
		goto a
	}
	if l1 != 0 {
		goto a4
	}
	ah = 0
a5:
	ci = Fn9390(m, l0+28, ah, l2, l3)
	a = m.M
	b = ci
	goto a
O:
	b = base.B2i32(c == 1)
	goto a
C:
	b = int32(uint32(l4&l5&131072) >> 17)
	goto a
a4:
	ah = l1 + 36
	goto a5
a2:
	if l5&1022 == 128 {
		b = d
		goto a
	}
	goto a3
o:
	cy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 0 <= cy {
		b = 1
		goto a
	}
	goto g
aX:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aq == 0 {
		b = p
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ar < 0 {
		b = p
		goto a
	}
	as = aq + ar*24
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if cx&1 == 0 {
		b = p
		goto a
	}
	at = as + 12
	goto o
aW:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ai&33554432 == 0 {
		goto a6
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if cn != 4 {
		goto b
	}
	D = al
a7:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if co != 4 {
		ap = ai
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if cp <= 0 {
		goto aY
	}
	goto g
a6:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = 4
	ak = cj << (uint(aj) % 32)
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ak+ck)+8)))
	if cl != aj {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	D = cm + ak
	goto a7
a0:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = ct
	goto a1
aQ:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aC == 0 {
		b = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aD < 0 {
		b = q
		goto a
	}
	aE = aC + aD*24
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if cN&1 == 0 {
		b = q
		goto a
	}
	aF = aE + 12
	goto aV
aP:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if au&33554432 == 0 {
		goto a8
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if cD != 4 {
		goto b
	}
	F = ax
a9:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if cE != 4 {
		aB = au
		goto aS
	}
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	if cF <= 0 {
		goto aR
	}
	goto h
a8:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = 4
	aw = cz << (uint(av) % 32)
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aw+cA)+8)))
	if cB != av {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	F = cC + aw
	goto a9
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = cJ
	goto aU
aO:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if cP&2 == 0 {
		goto ba
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if cU != 4 {
		b = h
		goto a
	}
	H = aI
bb:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cV != 4 {
		I = -2147483648
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	I = cW
	goto n
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = 4
	aH = cQ << (uint(aG) % 32)
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aH+cR)+8)))
	if cS != aG {
		b = h
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	H = cT + aH
	goto bb
aM:
	if l5&1022 == 64 {
		b = d
		goto a
	}
	goto aN
aL:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if c0&2 != 0 {
		goto bc
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = c2 + c3<<4
bd:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	r = base.B2i32(c4 == 4)
	goto i
bc:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = c1
	goto bd
aK:
	b = d
	goto a
aJ:
	if l4&1022 == 64 {
		goto be
	}
bf:
	b = base.B2i32((l4|l5)&960 != 0)
	goto a
aI:
	b = base.B2i32((l4|l5)&384 != 0)
	goto a
aH:
	if (l4|l5)&960 != 0 {
		goto b
	}
	switch c {
	case 0:
		b = e
		goto a
	case 1:
		goto bg
	default:
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 < 0 {
		b = e
		goto a
	}
	a6 = a4 + a5*24
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if dv&1 == 0 {
		b = e
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	N = dw
p:
	b = int32(uint32(N) >> 31)
	goto a
aF:
	b = base.B2i32((l4|l5)&960 != 0)
	goto a
aG:
	switch c {
	case 0:
		b = e
		goto a
	case 1:
		goto bh
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aT == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aU < 0 {
		goto b
	}
	aV = aT + aU*24
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if de&1 == 0 {
		b = e
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 0 < df {
		goto q
	}
	if c != 1 {
		goto bi
	}
bj:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aW = dg
bk:
	if aW&33554432 != 0 {
		goto bl
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = di + dj<<4
bm:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if dk != 4 {
		goto b
	}
	a0 = K
bn:
	dm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 0 <= dm {
		b = 1
		goto a
	}
q:
	b = base.B2i32((l4|l5)&960 != 0)
	goto a
aE:
	if l4&1022 == 128 {
		goto bo
	}
bp:
	b = base.B2i32((l4|l5)&960 != 0)
	goto a
bo:
	if l5&1022 == 128 {
		b = 0
		goto a
	}
	goto bp
bi:
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aX == 0 {
		b = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY < 0 {
		b = e
		goto a
	}
	aZ = aX + aY*24
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if dl&1 == 0 {
		b = e
		goto a
	}
	a0 = aZ + 12
	goto bn
bh:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aP&33554432 == 0 {
		goto bq
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if db != 4 {
		goto b
	}
	J = aS
br:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if dc != 4 {
		aW = aP
		goto bk
	}
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	if dd <= 0 {
		goto bj
	}
	goto q
bq:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = 4
	aR = c7 << (uint(aQ) % 32)
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+c8)+8)))
	if c9 != aQ {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	J = da + aR
	goto br
bl:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = dh
	goto bm
bg:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if dn&2 == 0 {
		goto bs
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if ds != 4 {
		b = e
		goto a
	}
	L = a3
bt:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if dt != 4 {
		N = -2147483648
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	N = du
	goto p
bs:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = 4
	a2 = do << (uint(a1) % 32)
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a2+dp)+8)))
	if dq != a1 {
		b = e
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	L = dr + a2
	goto bt
be:
	if l5&1022 == 64 {
		b = 0
		goto a
	}
	goto bf
aC:
	O = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if a7 == 0 {
		b = O
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a8 < 0 {
		b = O
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a7+a8*24)))
	if dy&1|l4&1966080 == 0 {
		goto aD
	}
	b = O
	goto a
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if ba == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bb < 0 {
		goto b
	}
	bc = 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ba+bb*24))))
	if dA&bc != 0 {
		b = bc
		goto a
	}
	goto ar
as:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = dK
	goto at
au:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if dO == 0 {
		b = s
		goto a
	}
	goto av
aw:
	dP = Fn11765(m, f)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = dQ
	goto ax
ay:
	z = 0
	goto m
aA:
	z = 0
	goto m
aB:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if dV&33554431 != 0 {
		b = s
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if dW&1 != 0 {
		b = 0
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(U)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b = base.B2i32(dX != dY)
	goto a
al:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = d0
	goto am
an:
	b = d
	goto a
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bt = 20
	bu = d4 + br*bt - bt
	goto ap
ak:
	b = int32(uint32(l4&256) >> 8)
	goto a
aj:
	b = base.B2i32(l4&384 != 0)
	goto a
ai:
	b = int32(uint32(l4&256) >> 8)
	goto a
ag:
	bv = base.B2i32(l5&896|l4&1916 != 0)
	goto ah
af:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if d8&2 != 0 {
		goto bu
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = ea + eb<<4
bv:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	switch W - 7 {
	case 0:
		goto bw
	default:
	case 4:
		j = -521143298
		goto e
	}
	b8 = int32(1) << (uint(W) % 32)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ej != 0 {
		j = b8
		goto e
	}
	if W == 6 {
		goto bx
	}
	b9 = b8
by:
	j = b9
	goto e
bu:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = d9
	goto bv
bw:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ec != 0 {
		goto bz
	}
	i = -2147483520
bA:
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ed == 0 {
		goto bB
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ee&4 != 0 {
		goto bC
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bV == 0 {
		o = i
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ab = 24
	bW = bV * ab
	bX = bW - ab
	ef = base.I32_div_u_s(bX, ab)
	if ef&1 != 0 {
		goto bD
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bY != 0 {
		goto bE
	}
	b0 = i
bF:
	ac = b0
	b1 = u + 24
bG:
	if uint32(bX) < 24 {
		o = ac
		goto f
	}
	n = b1
	ad = ac
bH:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if b2 != 0 {
		goto bI
	}
	ae = ad
bJ:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	if b4 != 0 {
		goto bK
	}
	af = ae
bL:
	b6 = n + 48
	if b6 != u+bW {
		n = b6
		ad = af
		goto bH
	}
	o = af
f:
	b7 = o
bM:
	j = b7
	goto e
bz:
	i = -1073741696
	goto bA
bB:
	b7 = i | 536870912
	goto bM
bC:
	X = i | 2097152
	bw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bw == 0 {
		o = X
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bx = 4
	by = bw << (uint(bx) % 32)
	bz = by - 16
	bA = (int32(uint32(bz)>>(uint(bx)%32)) + 1) & 3
	if bA == 0 {
		goto bN
	}
	Z = Y
	bB = bA << 4
	bC = X
bO:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Z+8))))
	if bD != 0 {
		goto bP
	}
	bE = 0
bQ:
	bF = bE | bC
	bG = 16
	bH = Z + bG
	bI = bB - bG
	if bI != 0 {
		Z = bH
		bB = bI
		bC = bF
		goto bO
	}
	bJ = bH
	aa = bF
bR:
	if uint32(bz) < 48 {
		o = aa
		goto f
	}
	l = bJ
	bK = aa
bS:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l+56))))
	if bL != 0 {
		goto bT
	}
	bM = 0
bU:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l+40))))
	if bN != 0 {
		goto bV
	}
	bO = 0
bW:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l+24))))
	if bP != 0 {
		goto bX
	}
	bQ = 0
bY:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bR != 0 {
		goto bZ
	}
	bS = 0
b0:
	bT = bM | (bO | (bQ | (bS | bK)))
	bU = l - -64
	if bU != Y+by {
		l = bU
		bK = bT
		goto bS
	}
	o = bT
	goto f
bN:
	bJ = Y
	aa = X
	goto bR
bP:
	bE = int32(1024) << (uint(bD) % 32)
	goto bQ
bT:
	bM = int32(1024) << (uint(bL) % 32)
	goto bU
bV:
	bO = int32(1024) << (uint(bN) % 32)
	goto bW
bX:
	bQ = int32(1024) << (uint(bP) % 32)
	goto bY
bZ:
	bS = int32(1024) << (uint(bR) % 32)
	goto b0
bD:
	ac = i
	b1 = u
	goto bG
bE:
	eg = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if eg != 0 {
		goto b1
	}
	bZ = 4194304
b2:
	b0 = int32(int64(int32(1024)<<(uint(bY)%32))|int64(bZ)) | i
	goto bF
b1:
	bZ = 8388608
	goto b2
bI:
	eh = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if eh != 0 {
		goto b3
	}
	b3 = 4194304
b4:
	ae = int32(int64(int32(1024)<<(uint(b2)%32))|int64(b3)) | ad
	goto bJ
b3:
	b3 = 8388608
	goto b4
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ei != 0 {
		goto b5
	}
	b5 = 4194304
b6:
	af = int32(int64(int32(1024)<<(uint(b4)%32))|int64(b5)) | ae
	goto bL
b5:
	b5 = 8388608
	goto b6
bx:
	b9 = -2147483584
	goto by
}
func Fn9390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, bi, bj, bk, bl, l, q, bm, d, f, bn, bo, r, K, s, L int32
	var N, O, P, Q, t, R, S, T, U, V, W, X, Y, u, g, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, n, v, al, am, bp int32
	var an, bq, ao, ap, w, aq, h, x, ar, br, as, y, at, bs, au, z int32
	var av, aw, bt, ax, ay, az, aA, bu, b, bv, bw, bx, by, bz, o, A int32
	var bA, e, i, bB, bC, bD, B, aB, C, aC, aD, aE, aF, D, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, E, j, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, p, F, a1, a2, bE, a3, bF, a4, a5, G, a6 int32
	var k, H, a7, bG, a8, I, a9, bH, ba, J, bb, bc, bI, bJ, bd, bK int32
	var be, bf, bg, bL, c, bM int32
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if bh == 1 {
		goto c
	}
	ay = -486539265
	az = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if az == 0 {
		b = ay
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA < 0 {
		b = ay
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(az+aA*24)))
	b = bu
a:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bv == 1 {
		goto d
	}
	be = -486539265
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if bf == 0 {
		c = be
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bg < 0 {
		c = be
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bf+bg*24)))
	c = bL
b:
	bM = Fn9389(m, l0, l1, l2, l3, b, c)
	a = m.M
	return bM
c:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if bi&2 != 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = bk + bl<<4
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch q - 7 {
	case 0:
		goto g
	default:
	case 4:
		b = -521143298
		goto a
	}
	aw = int32(1) << (uint(q) % 32)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if bt != 0 {
		goto h
	}
	if q == 6 {
		goto i
	}
	ax = aw
j:
	b = ax
	goto a
g:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if bm != 0 {
		goto k
	}
	d = -2147483520
l:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bn == 0 {
		goto m
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bo&4 != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ak == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = 24
	al = ak * v
	am = al - v
	bp = base.I32_div_u_s(am, v)
	if bp&1 != 0 {
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if an != 0 {
		goto p
	}
	ap = d
q:
	w = ap
	aq = n + 24
r:
	if uint32(am) < 24 {
		b = w
		goto a
	}
	h = aq
	x = w
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ar != 0 {
		goto t
	}
	y = x
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	if at != 0 {
		goto v
	}
	z = y
w:
	av = h + 48
	if av != n+al {
		h = av
		x = z
		goto s
	}
	b = z
	goto a
e:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = bj
	goto f
k:
	d = -1073741696
	goto l
m:
	b = d | 536870912
	goto a
n:
	r = d | 2097152
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if K == 0 {
		b = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = 4
	N = K << (uint(L) % 32)
	O = N - 16
	P = (int32(uint32(O)>>(uint(L)%32)) + 1) & 3
	if P == 0 {
		goto x
	}
	Q = P << 4
	t = s
	R = r
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if S != 0 {
		goto z
	}
	T = 0
A:
	U = T | R
	V = 16
	W = t + V
	X = Q - V
	if X != 0 {
		Q = X
		t = W
		R = U
		goto y
	}
	Y = W
	u = U
B:
	if uint32(O) < 48 {
		b = u
		goto a
	}
	g = Y
	Z = u
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+56))))
	if aa != 0 {
		goto D
	}
	ab = 0
E:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g+40))))
	if ac != 0 {
		goto F
	}
	ad = 0
G:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	if ae != 0 {
		goto H
	}
	af = 0
I:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ag != 0 {
		goto J
	}
	ah = 0
K:
	ai = ab | (ad | (af | (ah | Z)))
	aj = g - -64
	if aj != s+N {
		g = aj
		Z = ai
		goto C
	}
	b = ai
	goto a
x:
	Y = s
	u = r
	goto B
z:
	T = int32(1024) << (uint(S) % 32)
	goto A
D:
	ab = int32(1024) << (uint(aa) % 32)
	goto E
F:
	ad = int32(1024) << (uint(ac) % 32)
	goto G
H:
	af = int32(1024) << (uint(ae) % 32)
	goto I
J:
	ah = int32(1024) << (uint(ag) % 32)
	goto K
o:
	w = d
	aq = n
	goto r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if bq != 0 {
		goto L
	}
	ao = 4194304
M:
	ap = int32(int64(int32(1024)<<(uint(an)%32))|int64(ao)) | d
	goto q
L:
	ao = 8388608
	goto M
t:
	br = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if br != 0 {
		goto N
	}
	as = 4194304
O:
	y = int32(int64(int32(1024)<<(uint(ar)%32))|int64(as)) | x
	goto u
N:
	as = 8388608
	goto O
v:
	bs = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if bs != 0 {
		goto P
	}
	au = 4194304
Q:
	z = int32(int64(int32(1024)<<(uint(at)%32))|int64(au)) | y
	goto w
P:
	au = 8388608
	goto Q
h:
	b = int32(int64(aw) | int64(int32(-1073741824)))
	goto a
i:
	ax = -2147483584
	goto j
d:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if bw&2 != 0 {
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = by + bz<<4
S:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch A - 7 {
	case 0:
		goto T
	default:
	case 4:
		c = -521143298
		goto b
	}
	bc = int32(1) << (uint(A) % 32)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bI != 0 {
		goto U
	}
	if A == 6 {
		goto V
	}
	bd = bc
W:
	bK = Fn9389(m, l0, l1, l2, l3, b, bd)
	a = m.M
	return bK
T:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bA != 0 {
		goto X
	}
	e = -2147483520
Y:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bB == 0 {
		goto Z
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bD&4 != 0 {
		goto aa
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if a0 == 0 {
		c = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = 24
	a1 = a0 * F
	a2 = a1 - F
	bE = base.I32_div_u_s(a2, F)
	if bE&1 != 0 {
		goto ab
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if a3 != 0 {
		goto ac
	}
	a5 = e
ad:
	G = a5
	a6 = p + 24
ae:
	if uint32(a2) < 24 {
		c = G
		goto b
	}
	k = a6
	H = G
af:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if a7 != 0 {
		goto ag
	}
	I = H
ah:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k+32))))
	if a9 != 0 {
		goto ai
	}
	J = I
aj:
	bb = k + 48
	if bb != p+a1 {
		k = bb
		H = J
		goto af
	}
	c = J
	goto b
R:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = bx
	goto S
X:
	e = -1073741696
	goto Y
Z:
	bC = Fn9389(m, l0, l1, l2, l3, b, e|536870912)
	a = m.M
	return bC
aa:
	B = e | 2097152
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aB == 0 {
		c = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aC = 4
	aD = aB << (uint(aC) % 32)
	aE = aD - 16
	aF = (int32(uint32(aE)>>(uint(aC)%32)) + 1) & 3
	if aF == 0 {
		goto ak
	}
	D = C
	aG = B
	aH = aF << 4
al:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if aI != 0 {
		goto am
	}
	aJ = 0
an:
	aK = aJ | aG
	aL = 16
	aM = D + aL
	aN = aH - aL
	if aN != 0 {
		D = aM
		aG = aK
		aH = aN
		goto al
	}
	aO = aM
	E = aK
ao:
	if uint32(aE) < 48 {
		c = E
		goto b
	}
	j = aO
	aP = E
ap:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+56))))
	if aQ != 0 {
		goto aq
	}
	aR = 0
ar:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j+40))))
	if aS != 0 {
		goto as
	}
	aT = 0
at:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j+24))))
	if aU != 0 {
		goto au
	}
	aV = 0
av:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if aW != 0 {
		goto aw
	}
	aX = 0
ax:
	aY = aR | (aT | (aV | (aX | aP)))
	aZ = j - -64
	if aZ != C+aD {
		j = aZ
		aP = aY
		goto ap
	}
	c = aY
	goto b
ak:
	aO = C
	E = B
	goto ao
am:
	aJ = int32(1024) << (uint(aI) % 32)
	goto an
aq:
	aR = int32(1024) << (uint(aQ) % 32)
	goto ar
as:
	aT = int32(1024) << (uint(aS) % 32)
	goto at
au:
	aV = int32(1024) << (uint(aU) % 32)
	goto av
aw:
	aX = int32(1024) << (uint(aW) % 32)
	goto ax
ab:
	G = e
	a6 = p
	goto ae
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bF != 0 {
		goto ay
	}
	a4 = 4194304
az:
	a5 = int32(int64(int32(1024)<<(uint(a3)%32))|int64(a4)) | e
	goto ad
ay:
	a4 = 8388608
	goto az
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if bG != 0 {
		goto aA
	}
	a8 = 4194304
aB:
	I = int32(int64(int32(1024)<<(uint(a7)%32))|int64(a8)) | H
	goto ah
aA:
	a8 = 8388608
	goto aB
ai:
	bH = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if bH != 0 {
		goto aC
	}
	ba = 4194304
aD:
	J = int32(int64(int32(1024)<<(uint(a9)%32))|int64(ba)) | I
	goto aj
aC:
	ba = 8388608
	goto aD
U:
	bJ = Fn9389(m, l0, l1, l2, l3, b, int32(int64(bc)|int64(int32(-1073741824))))
	a = m.M
	return bJ
V:
	bd = -2147483584
	goto W
}
func Fn11791(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bb, hn, b, bc, bd, be, dH, ho, dI, dJ, b3, dK, dL, R, hp, b4 int32
	var D, b5, b6, hq, b7, S, b8, dM, b9, hr, ca, T, cb, dN, hs, g int32
	var ht, cc, cd, hu, hv, aj, dO, dP, dQ, dR, dS, dT, ce, E, dU, dV int32
	var d, bf, bg, ak, dW, al, hw, cf, cg, ch, v, ci, bh, dX, cj, am int32
	var F, dY, dZ, an, d0, ck, d1, cl, d2, bi, bj, bk, bl, bm, d3, d4 int32
	var d5, cm, d6, d7, d8, d9, ao, bn, bo, bp, bq, ea, cn, eb, ap, ec int32
	var ed, ee, br, hx, hy, hz, hA, hB, f, ef, w, G, co, aq, x, eg int32
	var eh, cp, cq, cr, cs, ct, cu, ei, ej, ek, cv, el, bs, em, cw, cx int32
	var cy, cz, en, ar, U, eo, ep, V, bt, eq, cA, cB, er, es, hC, W int32
	var et, hD, eu, ev, hE, cC, bu, ew, ex, hF, ey, ez, cD, bv, cE, eA int32
	var hG, bw, as, eB, eC, cF, hH, at, cG, hI, eD, eE, bx, eF, cH, hJ int32
	var cI, by, cJ, H, bz, bA, bB, I, J, cK, cL, hK, eG, hL, eH, eI int32
	var hM, hN, hO, au, X, cM, hP, cN, av, aw, hQ, hR, ax, eJ, ay, K int32
	var az, eK, hS, aA, hT, cO, Y, hU, cP, Z, hV, cQ, aa, hW, cR, cS int32
	var eL, eM, eN, eO, cT, eP, eQ, hX, hY, aB, hZ, h0, e, cU, eR, aC int32
	var eS, eT, eU, eV, eW, h1, h2, h3, eX, h4, h5, y, s, t, L, bC int32
	var h6, h7, eY, eZ, aD, e0, e1, e2, e3, e4, e5, e6, e7, aE, h, e8 int32
	var e9, bD, fa, aF, fb, fc, cV, fd, cW, cX, h8, fe, bE, ff, bF, cY int32
	var fg, fh, h9, ia, cZ, c0, ib, fi, fj, aG, aH, ab, fk, aI, fl, fm int32
	var fn, bG, c1, fo, fp, fq, fr, ic, c2, c3, id, fs, ft, c4, aJ, fu int32
	var ie, ig, ih, ii, fv, fw, ij, fx, aK, aL, fy, c5, ik, bH, bI, il int32
	var fz, fA, im, in, fB, c, p, q, aM, aN, fC, bJ, fD, aO, fE, fF int32
	var c6, fG, c7, c8, io, fH, bK, fI, bL, c9, fJ, fK, ip, iq, da, db int32
	var ir, fL, fM, aP, aQ, ac, fN, aR, fO, fP, fQ, bM, dc, fR, fS, fT int32
	var fU, is, dd, de, it, fV, fW, df, z, iu, fX, fY, aS, fZ, f0, f1 int32
	var f2, aT, N, iv, iw, ix, f3, f4, aU, f5, f6, f7, f8, O, f9, ga int32
	var iy, A, r, iz, gb, iA, iB, ad, iC, iD, gc, gd, aV, ge, gf, gg int32
	var gh, gi, dg, ae, af, dh, iE, iF, di, gj, iG, gk, iH, iI, iJ, iK int32
	var iL, gl, gm, aW, aX, aY, ag, iM, dj, gn, aZ, gp, gq, gr, iN, dk int32
	var gs, iO, a0, a1, a2, bN, dl, dm, gt, iP, gu, gv, iQ, bO, gw, dn int32
	var do, dp, dq, iR, a3, a4, a5, l, k, n, i, j, o, gx, gy, iS int32
	var gz, gA, iT, gB, gC, iU, gD, gE, dr, bP, bQ, ds, gF, iV, gG, gH int32
	var gI, gJ, B, u, C, gK, gL, iW, a6, bR, gM, bS, bT, bU, a7, a8 int32
	var dt, du, gN, gO, gP, gQ, gR, gS, iX, iY, gT, gU, gV, gW, iZ, i0 int64
	var gX, gY, gZ, g0, i1, i2, g1, g2, g3, g4, i3, i4, g5 int64
	var i5, bV, g6, i6, ah, g7, g8, dv, i7, dw, g9, i8, ha, dx, i9, dy float64
	var ai, P, bW, dz, hb, bX, ja, dA, jb, bY, a9, dB, bZ, dC, hc, hd float64
	var he, dD, hf, hg, b0, hh, hi, dE, ba, Q, hj, b1, hk, hl, b2, dF float64
	var dG, jc, hm float64
	_, _, _, _, _, _ = hw, hT, hU, hV, hW, iz
	bb = 0
	hn = m.G0
	b = hn - 16
	m.G0 = b
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	if bc != 0 {
		goto aa
	}
ab:
	*(*float64)(unsafe.Add(a, uint32(b))) = l0
	dt = base.I64_reinterpret_f64(l0)
	dI = base.I32_wrap_i64(int64(uint64(dt) >> 32))
	if dt < 0 {
		goto ac
	}
	b3 = dI
	dK = 0
ad:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(dK)
	dL = 2146435072
	if b3&dL == dL {
		goto ae
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(i5, float64(0)) != 0 {
		goto af
	}
	g = Fn11782(m, b, b+8, b+12)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = int32(uint32(cc)>>20) & 2047
	if cd != 0 {
		goto ag
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = hu + hv
	if -1041 <= aj {
		goto ah
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	dQ = dP
	dR = dP << (uint(-1042-aj) % 32)
ai:
	dS = cc
	dT = dQ
	gN = base.I64_reinterpret_f64(base.F64_convert_i32_u(dR)) - 139611588448485376
	ce = aj - 1
aj:
	bV = base.F64_add(base.F64_mul(base.F64_convert_i32_s(ce), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(gN), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	E = base.I32_trunc_sat_f64_s(bV) - base.F64_ne(bV, base.F64_trunc(bV))&base.F64_lt(bV, float64(0))
	if 22 < uint32(E) {
		d = E
		bf = dS
		bg = dT
		goto C
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)))
	gO = base.I64_reinterpret_f64(g6)
	dU = base.I32_wrap_i64(int64(uint64(gO) >> 32))
	dV = base.I32_wrap_i64(gO)
	i6 = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[10])))
	if base.F64_lt(g6, i6) == 0 {
		d = E
		bf = dU
		bg = dV
		goto C
	}
	d = E - 1
	bf = dU
	bg = dV
C:
	ak = 0
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = dW + (ce ^ -1)
	hw = base.B2i32(ak <= al)
	if ak <= al {
		goto ak
	}
	cf = ak - al
al:
	if ak <= al {
		goto am
	}
	cg = 0
an:
	if 0 <= d {
		goto ao
	}
	ch = cg
	v = cf - d
	ci = bb
	bh = 0 - d
ap:
	dX = -1
	cj = 1
	if uint32(l1) <= 9 {
		goto aq
	}
	am = 0
ar:
	if uint32(am) < 6 {
		goto as
	}
	F = am - 4
at:
	switch F - 2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		dY = cj
		goto D
	case 3:
		d0 = cj
		goto E
	default:
		ao = bb
		bn = dX
		bo = cj
		bp = bb
		bq = dX
	}
F:
	ea = ao << 2
	cn = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[11])))
	if cn != 0 {
		goto aw
	}
	eb = bp
	ap = ao
	ec = bn
	ed = bo
	ee = bq
ax:
	br = Fn27977(m, int32(int64(int32(4)<<(uint(ap)%32))+int64(int32(20))))
	a = m.M
	if br == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = int32(1) << (uint(ap) % 32)
	f = br
	ef = ap
	w = ec
	G = ed
	co = eb
	aq = ee
az:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	x = f + 4
	*(*int32)(unsafe.Add(a, _consts[9])) = x
	if 5 < uint32(am) {
		bw = bf
		as = bg
		goto m
	}
	if 14 < uint32(w) {
		bw = bf
		as = bg
		goto m
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)))
	if 0 < d {
		goto aA
	}
	ek = 0
	cv = 2
	if d == ek {
		goto aB
	}
	el = 0
	bs = el - d
	i8 = *(*float64)(unsafe.Add(a, uint32(bs&15<<3)+uint32(_consts[10])))
	ha = base.F64_mul(ah, i8)
	em = int32(uint32(bs) >> 4)
	if em == el {
		ai = ha
		ar = cv
		U = bs
		goto n
	}
	dx = ha
	cw = 23223600
	cx = cv
	cy = em
aC:
	if cy&1 != 0 {
		goto aD
	}
	dy = dx
	cz = cx
aE:
	en = int32(uint32(cy) >> 1)
	if en != 0 {
		dx = dy
		cw = cw + 8
		cx = cz
		cy = en
		goto aC
	}
	ai = dy
	ar = cz
	U = bs
n:
	if w <= 0 {
		goto o
	}
	if uint32(E) < 23 {
		goto o
	}
	if base.F64_lt(ai, float64(1)) == 0 {
		goto o
	}
	if aq <= 0 {
		goto f
	}
	eo = 1
	P = base.F64_mul(ai, float64(10))
	ep = ar + eo
	V = aq
	bt = d - eo
aF:
	bW = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(P, base.F64_convert_i32_s(ep)), float64(7))) - 234187180623265792)
	if V == 0 {
		goto aG
	}
	hb = *(*float64)(unsafe.Add(a, uint32(V<<3)+uint32(_consts[12])))
	if G != 0 {
		goto aH
	}
	ev = base.I32_trunc_sat_f64_s(P)
	hE = ev + 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(hE)
	hg = base.F64_mul(hb, bW)
	cC = 5
	b0 = base.F64_sub(P, base.F64_convert_i32_s(ev))
	if base.F64_eq(b0, float64(0)) != 0 {
		ba = b0
		bv = cC
		goto G
	}
	if V == 1 {
		ba = b0
		bv = cC
		goto G
	}
	hh = b0
	bu = cC
	ew = V
aI:
	hi = base.F64_mul(hh, float64(10))
	ex = base.I32_trunc_sat_f64_s(hi)
	hF = ex + 48
	*(*uint8)(unsafe.Add(a, uint32(f+bu))) = uint8(hF)
	ey = bu - 3
	ez = bu + 1
	dE = base.F64_sub(hi, base.F64_convert_i32_s(ex))
	if base.F64_ne(dE, float64(0)) != 0 {
		goto aJ
	}
	cD = ey
aK:
	if ey != cD {
		hh = dE
		bu = ez
		ew = cD
		goto aI
	}
	ba = dE
	bv = ez
G:
	*(*float64)(unsafe.Add(a, uint32(b))) = ba
	if base.F64_gt(ba, base.F64_add(hg, float64(0.5))) != 0 {
		gE = bv
		goto H
	}
	if base.F64_lt(ba, base.F64_sub(float64(0.5), hg)) == 0 {
		goto f
	}
	cE = f + bv + 1
aL:
	eA = cE - 1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(cE-2))))
	if hG == 48 {
		cE = eA
		goto aL
	}
	eX = eA
aM:
	B = eX
	u = g
	C = bt
c:
	gK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 8 <= gK {
		goto aN
	}
	gL = gK << 2
	iW = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(u))) = iW
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[11]))) = u
	a6 = B
	bR = C
p:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bR + 1
	if l5 == gM {
		a7 = b
		a8 = x
		goto g
	}
	bS = a6
	bT = b
	bU = x
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bS
	a7 = bT
	a8 = bU
g:
	m.G0 = a7 + 16
	return a8
aa:
	bd = bc - 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = int32(1) << (uint(be) % 32)
	if be <= 7 {
		goto aO
	}
	Fn27978(m, bd)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	goto ab
aO:
	dH = be << 2
	ho = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ho
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[11]))) = bd
	goto aP
ac:
	dJ = dI & 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	b3 = dJ
	dK = 1
	goto ad
ay:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	hA = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[11]))) = hA
	f = cn
	ef = ao
	w = bn
	G = bo
	co = bp
	aq = bq
	goto az
aQ:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9999
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	if base.I32_wrap_i64(dt)|b3&1048575 == 0 {
		goto aT
	}
	if R != 0 {
		goto aU
	}
	b7 = Fn27977(m, 24)
	a = m.M
	if b7 == 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b7)+4)) = 4294967296
	S = b7
aV:
	b8 = S + 4
	*(*int32)(unsafe.Add(a, _consts[9])) = b8
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 0
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = dM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 5136718
	if l5 == dM {
		a7 = b
		a8 = b8
		goto g
	}
	bS = S + 7
	bT = b
	bU = b8
	goto q
aT:
	if R != 0 {
		goto aW
	}
	b4 = Fn27977(m, 24)
	a = m.M
	if b4 == 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b4)+4)) = 4294967296
	D = b4
aX:
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	b5 = D + 4
	*(*int32)(unsafe.Add(a, _consts[9])) = b5
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 8751735898823355977
	if l5 == b6 {
		a7 = b
		a8 = b5
		goto g
	}
	bS = D + 12
	bT = b
	bU = b5
	goto q
aW:
	hp = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[11])) = hp
	D = R
	goto aX
aU:
	hq = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[11])) = hq
	S = R
	goto aV
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b9 != 0 {
		goto aY
	}
	ca = Fn27977(m, 24)
	a = m.M
	if ca == 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(ca)+4)) = 4294967296
	T = ca
aZ:
	cb = T + 4
	*(*int32)(unsafe.Add(a, _consts[9])) = cb
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 0
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	hs = 48
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(hs)
	if l5 == dN {
		a7 = b
		a8 = cb
		goto g
	}
	bS = T + 5
	bT = b
	bU = cb
	goto q
aY:
	hr = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, _consts[11])) = hr
	T = b9
	goto aZ
a:
	return 0
ag:
	du = *(*int64)(unsafe.Add(a, uint32(b)))
	dS = base.I32_wrap_i64(int64(uint64(du) >> 32))
	dT = base.I32_wrap_i64(du)
	gN = du&4503599627370495 | 4607182418800017408
	ce = cd - 1023
	goto aj
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	dQ = dO
	dR = int32(int64(cc<<(uint(-1010-aj)%32)) | int64(int32(uint32(dO)>>(uint(aj+1042)%32))))
	goto ai
ak:
	cf = ak
	goto al
am:
	cg = al
	goto an
ao:
	ch = cg + d
	v = cf
	ci = d
	bh = 0
	goto ap
I:
	if uint32(bj) < 20 {
		goto a0
	}
	d3 = 536870927
	if uint32(d3) <= uint32(bj) {
		goto a1
	}
	d4 = bj
a2:
	d5 = 4
	cm = -1
a3:
	d6 = 1
	d7 = cm + d6
	d8 = d5 << (uint(d6) % 32)
	if uint32(d8+16) <= uint32(d4) {
		d5 = d8
		cm = d7
		goto a3
	}
	d9 = cm + 2
	if 6 < uint32(d7) {
		eb = bi
		ap = d9
		ec = bk
		ed = bl
		ee = bm
		goto ax
	}
	ao = d9
	bn = bk
	bo = bl
	bp = bi
	bq = bm
	goto F
E:
	ck = 1
	d1 = l2 + d
	cl = d1 + ck
	if cl <= ck {
		goto a4
	}
	d2 = cl
a5:
	bi = l2
	bj = d2
	bk = cl
	bl = d0
	bm = d1
	goto I
av:
	d0 = 0
	goto E
D:
	dZ = 1
	if l2 <= dZ {
		goto a6
	}
	an = l2
a7:
	bi = an
	bj = an
	bk = an
	bl = dY
	bm = an
	goto I
au:
	dY = 0
	goto D
aq:
	am = l1
	goto ar
as:
	F = am
	goto at
a6:
	an = dZ
	goto a7
a4:
	d2 = ck
	goto a5
a0:
	ao = bb
	bn = bk
	bo = bl
	bp = bi
	bq = bm
	goto F
a1:
	d4 = d3
	goto a2
r:
	bQ = dr
a8:
	ds = bQ - 1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ds+f))))
	if gF != 57 {
		goto a9
	}
	if ds != 4 {
		bQ = ds
		goto a8
	}
	iV = 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(iV)
	gH = 49
	gI = bP + 1
	gJ = x
ba:
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(gH)
	B = bQ + f
	u = g
	C = gI
	goto c
H:
	dr = gE
	bP = bt
	goto r
J:
	*(*float64)(unsafe.Add(a, uint32(b))) = hm
	B = f + gD
	u = g
	C = d
	goto c
b:
	if k == 0 {
		goto K
	}
	gx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 8 <= gx {
		goto bb
	}
	gy = gx << 2
	iS = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(k))) = iS
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[11]))) = k
K:
	if i != 0 {
		goto bc
	}
bd:
	if n != 0 {
		B = l
		u = n
		C = o
		goto c
	}
	a6 = l
	bR = o
	goto p
d:
	l = x
	k = a3
	n = a4
	i = a5
	j = 0
	o = co ^ -1
	goto b
s:
	iR = 49
	*(*uint8)(unsafe.Add(a, uint32(f+4))) = uint8(iR)
	l = f + 5
	k = dn
	n = do
	i = dp
	j = 0
	o = dq + 1
	goto b
be:
	bO = 0
	if w < bO {
		goto bf
	}
	gw = 0
	jc = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_le(jc, base.F64_mul(Q, float64(5))) != 0 {
		a3 = gw
		a4 = g
		a5 = bO
		goto d
	}
	dn = gw
	do = g
	dp = bO
	dq = d
	goto s
t:
	if 0 < L {
		goto bg
	}
	switch F - 3 {
	case 0, 2:
		goto bh
	default:
	}
bg:
	if G == 0 {
		goto bi
	}
	fv = cT + cK
	if fv <= 0 {
		goto bj
	}
	fw = Fn11785(m, s, fv)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	fx = fw
	aK = fw
bk:
	if az == 0 {
		goto bl
	}
	fB = fx
bm:
	c = y
	p = fB
	q = aK
	aM = 4
	aN = 1
L:
	gY = 0
	fC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fC < bJ {
		z = 0
		goto h
	}
	fD = 1
	aO = bJ - fD
	fE = aO << 2
	fF = c + fE
	c6 = 20
	fG = *(*int32)(unsafe.Add(a, uint32(fF+c6)))
	c7 = e + c6
	c8 = c7 + fE
	io = *(*int32)(unsafe.Add(a, uint32(c8)))
	fH = io + fD
	bK = base.I32_div_u_s(fG, fH)
	fI = c + c6
	if uint32(fG) < uint32(fH) {
		aQ = fC
		ac = aO
		goto M
	}
	bL = fI
	c9 = c7
	gZ = gY
	g0 = gY
bn:
	i1 = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	i2 = int64(*(*uint32)(unsafe.Add(a, uint32(c9))))
	g1 = i2*base.I64_extend_i32_u(bK) + g0
	g2 = i1 - (gZ + g1&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(g2)
	fJ = 4
	g3 = 32
	fK = c9 + fJ
	if uint32(fK) <= uint32(c8) {
		bL = bL + fJ
		c9 = fK
		gZ = int64(uint64(g2)>>(uint(g3)%64)) & 1
		g0 = int64(uint64(g1) >> (uint(g3) % 64))
		goto bn
	}
	ip = *(*int32)(unsafe.Add(a, uint32(fF+20)))
	if ip != 0 {
		goto bo
	}
	if bJ < 3 {
		goto bp
	}
	da = aO
	db = bJ<<2 + 16
bq:
	ir = *(*int32)(unsafe.Add(a, uint32(c+db-4)))
	if ir != 0 {
		aP = da
		goto N
	}
	fL = da - 1
	fM = db - 4
	if 24 < fM {
		da = fL
		db = fM
		goto bq
	}
	aP = fL
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	aQ = aP
	ac = aP
M:
	fN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fN == aQ {
		goto br
	}
	if aQ < fN {
		z = bK
		goto h
	}
O:
	bM = fI
	g4 = 0
	dc = c7
bs:
	i3 = int64(*(*uint32)(unsafe.Add(a, uint32(bM))))
	i4 = int64(*(*uint32)(unsafe.Add(a, uint32(dc))))
	g5 = i3 - (g4 + i4)
	*(*uint32)(unsafe.Add(a, uint32(bM))) = uint32(g5)
	fR = 4
	fS = dc + fR
	if uint32(fS) <= uint32(c8) {
		bM = bM + fR
		g4 = int64(uint64(g5)>>32) & 1
		dc = fS
		goto bs
	}
	fT = bK + 1
	fU = ac << 2
	is = *(*int32)(unsafe.Add(a, uint32(c+fU+20)))
	if is != 0 {
		z = fT
		goto h
	}
	if ac < 2 {
		df = ac
		goto P
	}
	dd = fU + 20
	de = ac
bt:
	it = *(*int32)(unsafe.Add(a, uint32(c+dd-4)))
	if it != 0 {
		df = de
		goto P
	}
	fV = de - 1
	fW = dd - 4
	if 24 < fW {
		dd = fW
		de = fV
		goto bt
	}
	df = fV
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
	z = fT
h:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fY = iu - fX
	if fY != 0 {
		aT = fY
		goto Q
	}
	aS = fX<<2 + 16
bu:
	fZ = *(*int32)(unsafe.Add(a, uint32(aS+c)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aS+q)))
	if fZ != f0 {
		goto bv
	}
	f2 = 4
	if 24 < aS+f2 {
		aS = aS - f2
		goto bu
	}
	aT = 0
Q:
	N = Fn11786(m, e, p)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if iw != 0 {
		goto bw
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	f4 = ix - f3
	if f4 != 0 {
		O = f4
		goto u
	}
	aU = f3<<2 + 16
bx:
	f5 = *(*int32)(unsafe.Add(a, uint32(aU+c)))
	f6 = *(*int32)(unsafe.Add(a, uint32(N+aU)))
	if f5 != f6 {
		goto by
	}
	f8 = 4
	if 24 < aU+f8 {
		aU = aU - f8
		goto bx
	}
	O = 0
u:
	f9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if 8 <= f9 {
		goto bz
	}
	ga = f9 << 2
	iy = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(N))) = iy
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[11]))) = N
bA:
	A = f + aM
	r = z + 48
	iz = base.B2i32(F == 1)
	if F == 1 {
		goto v
	}
	if O != 0 {
		goto v
	}
	if as&1 != 0 {
		goto v
	}
	if r == 57 {
		dh = c
		goto w
	}
	if 0 < aT {
		goto bB
	}
	gb = r
bC:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(gb)
	l = A + 1
	k = e
	n = c
	i = p
	j = q
	o = t
	goto b
i:
	y = aB
	s = X
	t = d
	L = w
	goto t
bD:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*float64)(unsafe.Add(a, uint32(b))) = bZ
	eX = f + W + 5
	goto aM
m:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 14 < d {
		goto R
	}
	if eB < 0 {
		goto R
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[10])))
	eC = 0
	if base.B2i32(co < eC)&base.B2i32(w <= eC) != 0 {
		goto be
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)))
	cF = base.I32_trunc_sat_f64_s(base.F64_div(hj, Q))
	hH = cF + 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(hH)
	b1 = base.F64_sub(hj, base.F64_mul(Q, base.F64_convert_i32_s(cF)))
	if base.F64_eq(b1, float64(0)) != 0 {
		goto bG
	}
	if w != 1 {
		goto bH
	}
	eE = cF
	bx = 5
	dF = b1
bI:
	dG = base.F64_add(dF, dF)
	*(*float64)(unsafe.Add(a, uint32(b))) = dG
	if base.F64_lt(Q, dG) != 0 {
		dr = bx
		bP = d
		goto r
	}
	eF = f + bx
	if eE&1 == 0 {
		B = eF
		u = g
		C = d
		goto c
	}
	if base.F64_ne(Q, dG) != 0 {
		B = eF
		u = g
		C = d
		goto c
	}
	dr = bx
	bP = d
	goto r
aA:
	eg = int32(uint32(d) >> 4)
	eh = 3
	if d&256 == 0 {
		goto bJ
	}
	cp = eh
	cq = eg & 15
	g7 = base.F64_div(ah, float64(1e+256))
bK:
	g8 = *(*float64)(unsafe.Add(a, uint32(d&15<<(uint(eh)%32))+uint32(_consts[10])))
	if cq != 0 {
		goto bL
	}
	g9 = g8
	ej = cp
bM:
	ai = base.F64_div(g7, g9)
	ar = ej
	U = 0
	goto n
bJ:
	cp = 2
	cq = eg
	g7 = ah
	goto bK
bL:
	dv = g8
	cr = 23223600
	cs = cp
	ct = cq
bN:
	if ct&1 != 0 {
		goto bO
	}
	dw = dv
	cu = cs
bP:
	ei = int32(uint32(ct) >> 1)
	if ei != 0 {
		dv = dw
		cr = cr + 8
		cs = cu
		ct = ei
		goto bN
	}
	g9 = dw
	ej = cu
	goto bM
bO:
	i7 = *(*float64)(unsafe.Add(a, uint32(cr)))
	dw = base.F64_mul(dv, i7)
	cu = cs + 1
	goto bP
aB:
	ai = ah
	ar = cv
	U = ek
	goto n
aD:
	i9 = *(*float64)(unsafe.Add(a, uint32(cw)))
	dy = base.F64_mul(i9, dx)
	cz = cx + 1
	goto aE
f:
	*(*float64)(unsafe.Add(a, uint32(b))) = ah
	gP = base.I64_reinterpret_f64(ah)
	bw = base.I32_wrap_i64(int64(uint64(gP) >> 32))
	as = base.I32_wrap_i64(gP)
	goto m
o:
	P = ai
	ep = ar
	V = w
	bt = d
	goto aF
aG:
	dz = base.F64_add(P, float64(-5))
	*(*float64)(unsafe.Add(a, uint32(b))) = dz
	eq = 0
	if base.F64_gt(dz, bW) != 0 {
		goto bQ
	}
	if base.F64_lt(dz, base.F64_neg(bW)) == 0 {
		goto f
	}
	a3 = 0
	a4 = g
	a5 = eq
	goto d
bQ:
	dn = 0
	do = g
	dp = eq
	dq = bt
	goto s
aH:
	bX = base.F64_sub(base.F64_div(float64(0.5), hb), bW)
	if 0 <= d {
		a9 = bX
		goto x
	}
	if U < 307 {
		a9 = bX
		goto x
	}
	ja = *(*float64)(unsafe.Add(a, uint32(U&15<<3)+uint32(_consts[10])))
	cA = 23223600
	cB = int32(uint32(U-256) >> 4)
	dA = base.F64_mul(ja, float64(2.495031511498295e-68))
bR:
	if cB&1 != 0 {
		goto bS
	}
	bY = dA
bT:
	er = int32(uint32(cB) >> 1)
	if er != 0 {
		cA = cA + 8
		cB = er
		dA = bY
		goto bR
	}
	if base.F64_lt(bX, bY) == 0 {
		a9 = bX
		goto x
	}
	a9 = bY
x:
	es = base.I32_trunc_sat_f64_s(P)
	hC = es + 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(hC)
	dB = base.F64_sub(P, base.F64_convert_i32_s(es))
	if base.F64_lt(base.F64_sub(float64(1), dB), a9) == 0 {
		goto bU
	}
	hf = dB
	eu = 5
bV:
	*(*float64)(unsafe.Add(a, uint32(b))) = hf
	gE = eu
	goto H
bS:
	jb = *(*float64)(unsafe.Add(a, uint32(cA)))
	bY = base.F64_mul(dA, jb)
	goto bT
bU:
	bZ = dB
	W = 0
	dC = a9
bW:
	if base.F64_lt(bZ, dC) != 0 {
		goto bF
	}
	if V-1 == W {
		goto f
	}
	hc = float64(10)
	hd = base.F64_mul(bZ, hc)
	et = base.I32_trunc_sat_f64_s(hd)
	hD = et + 48
	*(*uint8)(unsafe.Add(a, uint32(W+(f+5)))) = uint8(hD)
	he = base.F64_mul(dC, hc)
	dD = base.F64_sub(hd, base.F64_convert_i32_s(et))
	if base.F64_gt(he, base.F64_sub(float64(1), dD)) == 0 {
		bZ = dD
		W = W + 1
		dC = he
		goto bW
	}
	hf = dD
	eu = W + 6
	goto bV
aJ:
	cD = ew
	goto aK
R:
	if G == 0 {
		goto bX
	}
	cH = *(*int32)(unsafe.Add(a, _consts[13]))
	if cH != 0 {
		goto bY
	}
	cI = Fn27977(m, 28)
	a = m.M
	if cI == 0 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(cI)+4)) = 8589934593
	by = cI
bZ:
	if cd != 0 {
		goto b0
	}
	cJ = eB + 1075
b1:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(by)+12)) = 4294967296
	H = cJ + ch
	bz = by
	bA = cJ + v
b2:
	if v <= 0 {
		I = bA
		J = H
		cK = v
		goto S
	}
	if H <= 0 {
		I = bA
		J = H
		cK = v
		goto S
	}
	if uint32(v) < uint32(H) {
		goto b3
	}
	bB = H
b4:
	I = bA - bB
	J = H - bB
	cK = v - bB
S:
	if bh == 0 {
		goto b5
	}
	if G != 0 {
		goto b6
	}
	hN = Fn11783(m, g, bh)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	au = hN
	X = bz
y:
	cM = *(*int32)(unsafe.Add(a, _consts[13]))
	if cM != 0 {
		goto b7
	}
	cN = Fn27977(m, 28)
	a = m.M
	if cN == 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(cN)+4)) = 8589934593
	av = cN
b8:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = aw
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = 4294967296
	if 0 < ci {
		goto b9
	}
	ax = av
ca:
	if base.B2i32(G == 0)&base.B2i32(1 < F) != 0 {
		ay = I
		K = J
		az = aw
		goto j
	}
	if as != 0 {
		ay = I
		K = J
		az = aw
		goto j
	}
	if bw&1048575 != 0 {
		ay = I
		K = J
		az = aw
		goto j
	}
	if bw&2145386496 == 0 {
		ay = I
		K = J
		az = aw
		goto j
	}
	eJ = 1
	ay = I + eJ
	K = J + eJ
	az = 0
j:
	eK = 16
	hS = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(ax+eK+hS<<2)))
	hT = base.B2i32(uint32(aA) < 65536)
	if uint32(aA) < 65536 {
		goto cb
	}
	cO = 0
cc:
	if uint32(aA) < 65536 {
		goto cd
	}
	Y = aA
ce:
	hU = base.B2i32(uint32(Y) < 16777216)
	if uint32(Y) < 16777216 {
		goto cf
	}
	cP = cO
cg:
	if uint32(Y) < 16777216 {
		goto ch
	}
	Z = Y
ci:
	hV = base.B2i32(uint32(Z) < 268435456)
	if uint32(Z) < 268435456 {
		goto cj
	}
	cQ = cP
ck:
	if uint32(Z) < 268435456 {
		goto cl
	}
	aa = Z
cm:
	hW = base.B2i32(uint32(aa) < 1073741824)
	if uint32(aa) < 1073741824 {
		goto cn
	}
	cR = cQ
co:
	if uint32(aa) < 1073741824 {
		goto cp
	}
	cS = aa
cq:
	if uint32(cS) < 1073741824 {
		goto cr
	}
	eL = cR + 1
cs:
	if cS < 0 {
		goto ct
	}
	eM = eL
cu:
	eN = 0
	if eN < K {
		goto cv
	}
	eO = eN
cw:
	cT = (eM - eO + 28) & 31
	eP = cT + K
	eQ = ay + cT
	if 0 < eQ {
		goto cx
	}
	aB = au
cy:
	if 0 < eP {
		goto cz
	}
	e = ax
cA:
	if uint32(E) < 23 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cU == eR {
		goto cB
	}
	if eR <= cU {
		goto i
	}
cC:
	eV = d - 1
	eW = Fn11781(m, aB, 10, 0)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if G == 0 {
		y = eW
		s = X
		t = eV
		L = aq
		goto t
	}
	h2 = Fn11781(m, X, 10, 0)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	y = eW
	s = h2
	t = eV
	L = aq
	goto t
bG:
	gD = 5
	hm = b1
	goto J
bH:
	at = 0
	hk = b1
cD:
	hl = base.F64_mul(hk, float64(10))
	cG = base.I32_trunc_sat_f64_s(base.F64_div(hl, Q))
	hI = cG + 48
	*(*uint8)(unsafe.Add(a, uint32(f+5+at))) = uint8(hI)
	b2 = base.F64_sub(hl, base.F64_mul(Q, base.F64_convert_i32_s(cG)))
	if base.F64_eq(b2, float64(0)) != 0 {
		goto cE
	}
	eD = at + 1
	if w-1 != eD {
		at = eD
		hk = b2
		goto cD
	}
	eE = cG
	bx = at + 6
	dF = b2
	goto bI
cE:
	gD = at + 6
	hm = b2
	goto J
bX:
	H = ch
	bz = 0
	bA = v
	goto b2
bY:
	hJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, _consts[13])) = hJ
	by = cH
	goto bZ
b0:
	cJ = 54 - dW
	goto b1
b3:
	bB = v
	goto b4
b5:
	au = g
	X = bz
	goto y
b6:
	cL = Fn11783(m, bz, bh)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	eG = Fn11784(m, cL, g)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(8 <= eH) {
		eI = eH << 2
		hM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[11])))
		*(*int32)(unsafe.Add(a, uint32(g))) = hM
		*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[11]))) = g
		au = eG
		X = cL
		goto y
	}
	Fn27978(m, g)
	a = m.M
	au = eG
	X = cL
	goto y
b7:
	hP = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, _consts[13])) = hP
	av = cM
	goto b8
b9:
	hQ = Fn11783(m, av, ci)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	ax = hQ
	goto ca
cb:
	cO = eK
	goto cc
cd:
	Y = aA << 16
	goto ce
cf:
	cP = cO | 8
	goto cg
ch:
	Z = Y << 8
	goto ci
cj:
	cQ = cP | 4
	goto ck
cl:
	aa = Z << 4
	goto cm
cn:
	cR = cQ | 2
	goto co
cp:
	cS = aa << 2
	goto cq
cr:
	eL = 1073741824
	goto cs
ct:
	eM = cR
	goto cu
cv:
	eO = K
	goto cw
cx:
	hX = Fn11785(m, au, eQ)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	aB = hX
	goto cy
cz:
	hZ = Fn11785(m, ax, eP)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	e = hZ
	goto cA
cB:
	aC = cU<<2 + 16
cF:
	eS = *(*int32)(unsafe.Add(a, uint32(aB+aC)))
	eT = *(*int32)(unsafe.Add(a, uint32(e+aC)))
	if eS != eT {
		goto cG
	}
	eU = 4
	if 24 < aC+eU {
		aC = aC - eU
		goto cF
	}
	goto i
cG:
	if uint32(eT) <= uint32(eS) {
		goto i
	}
	goto cC
bh:
	if L < 0 {
		a3 = e
		a4 = y
		a5 = s
		goto d
	}
	bC = Fn11781(m, e, 5, 0)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	eZ = h7 - eY
	if eZ != 0 {
		goto cH
	}
	aD = eY<<2 + 16
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(y+aD)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bC+aD)))
	if e0 != e1 {
		goto cJ
	}
	e3 = 4
	if 24 < aD+e3 {
		aD = aD - e3
		goto cI
	}
	e4 = 0
cK:
	e5 = e4
cL:
	if 0 < e5 {
		dn = bC
		do = y
		dp = s
		dq = t
		goto s
	}
	a3 = bC
	a4 = y
	a5 = s
	goto d
cH:
	e4 = eZ
	goto cK
cJ:
	if uint32(e0) < uint32(e1) {
		goto cM
	}
	e2 = 1
cN:
	e5 = e2
	goto cL
cM:
	e2 = -1
	goto cN
k:
	dl = bN
cO:
	dm = dl - 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dm+f))))
	if gt != 57 {
		goto cP
	}
	if dm != 4 {
		dl = dm
		goto cO
	}
	iP = 49
	*(*uint8)(unsafe.Add(a, uint32(f+4))) = uint8(iP)
	l = f + 5
	k = e
	n = a0
	i = a1
	j = a2
	o = t + 1
	goto b
z:
	dk = f + aY + 1
cQ:
	gs = dk - 1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dk-2))))
	if iO == 48 {
		dk = gs
		goto cQ
	}
	l = gs
	k = e
	n = ag
	i = aW
	j = aX
	o = t
	goto b
cR:
	if gn < dj {
		a0 = ag
		a1 = aW
		a2 = aX
		bN = aY
		goto k
	}
	goto z
cS:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ag = Fn11785(m, gm, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dj != gn {
		goto cR
	}
	aZ = dj<<2 + 16
cT:
	gp = *(*int32)(unsafe.Add(a, uint32(aZ+ag)))
	gq = *(*int32)(unsafe.Add(a, uint32(e+aZ)))
	if gp != gq {
		goto cU
	}
	gr = 4
	if 24 < aZ+gr {
		aZ = aZ - gr
		goto cT
	}
	if gl&1 != 0 {
		a0 = ag
		a1 = aW
		a2 = aX
		bN = aY
		goto k
	}
	goto z
bi:
	e6 = 1
	if L <= e6 {
		goto cV
	}
	e7 = L
cW:
	aE = 0
	h = y
cX:
	e8 = f + aE
	gQ = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if e9 < bD {
		aJ = 0
		goto l
	}
	fa = 1
	aF = bD - fa
	fb = aF << 2
	fc = h + fb
	cV = 20
	fd = *(*int32)(unsafe.Add(a, uint32(fc+cV)))
	cW = e + cV
	cX = cW + fb
	h8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	fe = h8 + fa
	bE = base.I32_div_u_s(fd, fe)
	ff = h + cV
	if uint32(fd) < uint32(fe) {
		aH = e9
		ab = aF
		goto U
	}
	bF = ff
	cY = cW
	gR = gQ
	gS = gQ
cY:
	iX = int64(*(*uint32)(unsafe.Add(a, uint32(bF))))
	iY = int64(*(*uint32)(unsafe.Add(a, uint32(cY))))
	gT = iY*base.I64_extend_i32_u(bE) + gS
	gU = iX - (gR + gT&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bF))) = uint32(gU)
	fg = 4
	gV = 32
	fh = cY + fg
	if uint32(fh) <= uint32(cX) {
		bF = bF + fg
		cY = fh
		gR = int64(uint64(gU)>>(uint(gV)%64)) & 1
		gS = int64(uint64(gT) >> (uint(gV) % 64))
		goto cY
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(fc+20)))
	if h9 != 0 {
		goto cZ
	}
	if bD < 3 {
		goto c0
	}
	cZ = aF
	c0 = bD<<2 + 16
c1:
	ib = *(*int32)(unsafe.Add(a, uint32(h+c0-4)))
	if ib != 0 {
		aG = cZ
		goto V
	}
	fi = cZ - 1
	fj = c0 - 4
	if 24 < fj {
		cZ = fi
		c0 = fj
		goto c1
	}
	aG = fi
V:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aG
	aH = aG
	ab = aG
U:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fk == aH {
		goto c2
	}
	if aH < fk {
		aJ = bE
		goto l
	}
W:
	bG = ff
	gW = 0
	c1 = cW
c3:
	iZ = int64(*(*uint32)(unsafe.Add(a, uint32(bG))))
	i0 = int64(*(*uint32)(unsafe.Add(a, uint32(c1))))
	gX = iZ - (gW + i0)
	*(*uint32)(unsafe.Add(a, uint32(bG))) = uint32(gX)
	fo = 4
	fp = c1 + fo
	if uint32(fp) <= uint32(cX) {
		bG = bG + fo
		gW = int64(uint64(gX)>>32) & 1
		c1 = fp
		goto c3
	}
	fq = bE + 1
	fr = ab << 2
	ic = *(*int32)(unsafe.Add(a, uint32(h+fr+20)))
	if ic != 0 {
		aJ = fq
		goto l
	}
	if ab < 2 {
		c4 = ab
		goto X
	}
	c2 = fr + 20
	c3 = ab
c4:
	id = *(*int32)(unsafe.Add(a, uint32(h+c2-4)))
	if id != 0 {
		c4 = c3
		goto X
	}
	fs = c3 - 1
	ft = c2 - 4
	if 24 < ft {
		c2 = ft
		c3 = fs
		goto c4
	}
	c4 = fs
X:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c4
	aJ = fq
l:
	fu = aJ + 48
	*(*uint8)(unsafe.Add(a, uint32(e8+4))) = uint8(fu)
	ie = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ie != 0 {
		goto Y
	}
	ig = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if 2 <= ig {
		goto Y
	}
	l = e8 + 5
	k = e
	n = h
	i = s
	j = 0
	o = t
	goto b
cV:
	e7 = e6
	goto cW
c5:
	gl = fu
	gm = h
	aW = s
	aX = 0
	aY = aE + 5
	goto T
cZ:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = ia
	ab = aF
	goto U
c0:
	aG = aF
	goto V
c2:
	aI = aH<<2 + 16
c6:
	fl = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	fm = *(*int32)(unsafe.Add(a, uint32(e+aI)))
	if fl != fm {
		goto c7
	}
	fn = 4
	if 24 < aI+fn {
		aI = aI - fn
		goto c6
	}
	goto W
c7:
	if uint32(fm) <= uint32(fl) {
		goto W
	}
	aJ = bE
	goto l
Y:
	if aE == e7-1 {
		goto c5
	}
	ih = Fn11781(m, h, 10, 0)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	aE = aE + 1
	h = ih
	goto cX
bj:
	fx = s
	aK = s
	goto bk
bl:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if 7 < aL {
		goto Z
	}
	fy = aL << 2
	c5 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[11])))
	if c5 == 0 {
		goto Z
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[11]))) = ik
	bI = c5
c8:
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = 0
	il = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	fz = il<<2 + 8
	if fz != 0 {
		goto c9
	}
da:
	im = Fn11785(m, bI, 1)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	fB = im
	goto bm
Z:
	bH = Fn27977(m, int32(int64(int32(4)<<(uint(aL)%32))+int64(int32(20))))
	a = m.M
	if bH == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = int32(1) << (uint(aL) % 32)
	bI = bH
	goto c8
c9:
	fA = 12
	base.MemoryCopy(m, bI+fA, aK+fA, fz)
	goto da
bo:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = iq
	ac = aO
	goto M
bp:
	aP = aO
	goto N
br:
	aR = aQ<<2 + 16
db:
	fO = *(*int32)(unsafe.Add(a, uint32(c+aR)))
	fP = *(*int32)(unsafe.Add(a, uint32(e+aR)))
	if fO != fP {
		goto dc
	}
	fQ = 4
	if 24 < aR+fQ {
		aR = aR - fQ
		goto db
	}
	goto O
dc:
	if uint32(fP) <= uint32(fO) {
		goto O
	}
	z = bK
	goto h
bv:
	if uint32(fZ) < uint32(f0) {
		goto dd
	}
	f1 = 1
de:
	aT = f1
	goto Q
dd:
	f1 = -1
	goto de
bw:
	O = 1
	goto u
by:
	if uint32(f5) < uint32(f6) {
		goto df
	}
	f7 = 1
dg:
	O = f7
	goto u
df:
	f7 = -1
	goto dg
bz:
	Fn27978(m, N)
	a = m.M
	goto bA
dh:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(r)
	di = aM + 1
	if aN == L {
		gl = r
		gm = c
		aW = p
		aX = q
		aY = di
		goto T
	}
	gj = Fn11781(m, c, 10, 0)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if p == q {
		goto di
	}
	iI = Fn11781(m, q, 10, 0)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = Fn11781(m, p, 10, 0)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	c = gj
	p = iK
	q = iI
	aM = di
	aN = aN + 1
	goto L
dj:
	iF = z + 49
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(iF)
	l = A + 1
	k = e
	n = c
	i = p
	j = q
	o = t
	goto b
w:
	iE = 57
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(iE)
	a0 = dh
	a1 = p
	a2 = q
	bN = aM + 1
	goto k
v:
	if 0 <= aT {
		goto dk
	}
dl:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if iA == 0 {
		goto dm
	}
	if O <= 0 {
		ae = r
		af = c
		goto e
	}
dn:
	ad = Fn11785(m, c, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gd = iD - gc
	if gd != 0 {
		goto do
	}
	aV = gc<<2 + 16
dp:
	ge = *(*int32)(unsafe.Add(a, uint32(ad+aV)))
	gf = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	if ge != gf {
		goto dq
	}
	gh = 4
	if 24 < aV+gh {
		aV = aV - gh
		goto dp
	}
	gi = 0
dr:
	dg = gi
ds:
	if dg <= 0 {
		goto dt
	}
du:
	if r == 57 {
		dh = ad
		goto w
	}
	ae = z + 49
	af = ad
e:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ae)
	l = A + 1
	k = e
	n = af
	i = p
	j = q
	o = t
	goto b
bB:
	gb = z + 49
	goto bC
A:
	if O <= 0 {
		goto dh
	}
	if r != 57 {
		goto dj
	}
	dh = c
	goto w
dk:
	if F == 1 {
		goto A
	}
	if aT != 0 {
		goto A
	}
	if as&1 != 0 {
		goto A
	}
	goto dl
dm:
	if O <= 0 {
		ae = r
		af = c
		goto e
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 1 < iB {
		goto dn
	}
	ae = r
	af = c
	goto e
do:
	gi = gd
	goto dr
dq:
	if uint32(ge) < uint32(gf) {
		goto dv
	}
	gg = 1
dw:
	dg = gg
	goto ds
dv:
	gg = -1
	goto dw
dt:
	if dg != 0 {
		ae = r
		af = ad
		goto e
	}
	if z&1 == 0 {
		ae = r
		af = ad
		goto e
	}
	goto du
di:
	gk = Fn11781(m, p, 10, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	c = gj
	p = gk
	q = gk
	aM = di
	aN = aN + 1
	goto L
cU:
	if uint32(gq) <= uint32(gp) {
		a0 = ag
		a1 = aW
		a2 = aX
		bN = aY
		goto k
	}
	goto z
cP:
	gu = f + dl
	gv = 1
	iQ = gt + gv
	*(*uint8)(unsafe.Add(a, uint32(gu-gv))) = uint8(iQ)
	l = gu
	k = e
	n = a0
	i = a1
	j = a2
	o = t
	goto b
bf:
	a3 = 0
	a4 = g
	a5 = bO
	goto d
bb:
	Fn27978(m, k)
	a = m.M
	goto K
bc:
	if j == 0 {
		goto B
	}
	if i == j {
		goto B
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 8 <= gz {
		goto dx
	}
	gA = gz << 2
	iT = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(j))) = iT
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[11]))) = j
B:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 8 <= gB {
		goto dy
	}
	gC = gB << 2
	iU = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(i))) = iU
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[11]))) = i
	goto bd
dx:
	Fn27978(m, j)
	a = m.M
	goto B
dy:
	Fn27978(m, i)
	a = m.M
	if n != 0 {
		B = l
		u = n
		C = o
		goto c
	}
	a6 = l
	bR = o
	goto p
a9:
	gG = 1
	gH = gF + gG
	gI = bP
	gJ = bQ + f - gG
	goto ba
aN:
	Fn27978(m, u)
	a = m.M
	a6 = B
	bR = C
	goto p
}
func Fn12306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, f0, c, x, bX, L, f1, f2, f3, f4, f5, f6, bY, N, O, aH int32
	var f7, f8, f9, ga, gb, y, gc, aI, aJ, gd, P, ge, gf, gg, gh, gi int32
	var v, aK, gj, gk, Q, gl, aL, bZ, b0, b1, b2, gm, gn, R, i, b int32
	var e, gp, gq, gr, gs, gt, gu, gv, gw, b3, b4, aM, gx, b5, b6, gy int32
	var gz, gA, gB, b7, gC, b8, gD, gE, b9, gF, gG, S, gH, gI, T, gJ int32
	var ca, cb, gK, gL, aN, aO, cc, aP, aQ, cd, gM, ce, U, cf, cg, ch int32
	var ci, cj, ck, aR, aS, aT, V, aU, cl, cm, W, cn, co, cp, X, cq int32
	var cr, cs, ct, cu, cv, cw, z, gN, gO, gP, gQ, aV, gR, gS, gT, aW int32
	var cx, cy, cz, j, gU, cA, gV, cB, aX, gW, gX, aY, gY, gZ, g0, cC int32
	var aZ, cD, cE, g1, cF, a0, g2, g3, a1, g4, g5, g6, cG, a2, cH, cI int32
	var cJ, cK, a3, cL, cM, cN, cO, a4, cP, cQ, cR, cS, cT, a5, g7, a6 int32
	var cU, cV, cW, cX, cY, cZ, c0, g8, g9, a7, a8, c1, c2, c3, a9, c4 int32
	var c5, ha, ba, c6, c7, c8, c9, da, db, dc, hb, hc, hd, he, A, dd int32
	var bb, de, hf, df, hg, hh, bc, h, dg, bd, Y, Z, be, aa, dh, hi int32
	var hj, hk, hl, hm, hn, B, w, f, ho, ab, di, dj, dk, bf, hp, dl int32
	var dm, hq, dn, hr, do, dp, bg, hs, dq, dr, ht, ds, hu, hv, hw, hx int32
	var hy, hz, dt, du, dv, dw, dx, dy, bh, bi, bj, ac, bk, dz, dA, ad int32
	var dB, dC, dD, ae, dE, dF, dG, dH, dI, dJ, dK, hA, hB, hC, dL, hD int32
	var dM, hE, dN, hF, hG, hH, hI, hJ, hK, hL, dO, hM, hN, dP, dQ, hO int32
	var hP, bl, bm, dR, bn, bo, dS, hQ, dT, af, hR, hS, dU, bp, dV, bq int32
	var hT, hU, hV, dW, hW, hX, dX, ag, hY, dY, dZ, d0, d1, C, k, d int32
	var p, g, d2, ah, hZ, h0, h1, d3, d4, d5, D, l, E, h2, h3, h4 int32
	var d6, d7, br, q, r, s, t, n, ai, aj, bs, d8, d9, ea, eb, ec int32
	var ak, ed, ee, ef, h5, eg, h6, eh, h7, h8, h9, ia, ib, ei, ej, ic int32
	var ek, id, el, ie, ig, em, ih, en, eo, ep, eq, er, bt, es, et, eu int32
	var ev, ew, bu, ii, ij, ik, il, im, in, io, ex, ey, ez, eA, eB, bv int32
	var eC, eD, eE, eF, eG, bw, ip, iq, ir, is, it, iu, u, al, eH, eI int32
	var bx, eJ, eK, eL, eM, iv, iw, by, bz, eN, bA, bB, eO, ix, eP, am int32
	var iy, iz, bC, eQ, iA, iB, iC, iD, an, ao, iE, iF, eR, iG, iH, iI int32
	var iJ, ap, iK, eS, iL, iM, iN, iO, iP, bD, eT, eU, eV, aq, iQ, eW int32
	var ar, bE, eX, iR, eY, eZ, as, e0, bF, e1, F, G, e2, e3, e4, e5 int32
	var iS, at, au, iT, e6, av, e7, e8, bG, e9, fa, iU, fb, iV, iW, iX int32
	var aw, fc, fd, bH, fe, ff, bI, iY, ax, fg, fh, fi, iZ, fj, ay, fk int32
	var fl, bJ, fm, fn, bK, fo, fp, fq, az, i0, fr, aA, bL, fs, i1, ft int32
	var fu, aB, fv, bM, fw, H, I, fx, fy, fz, fA, i2, aC, aD, i3, fB int32
	var aE, fC, fD, bN, fE, fF, i4, i5, i6, i7, i8, i9, ja, fG, fH, jb int32
	var bO, fI, jc, jd, fJ, fK, fL, je, jf, jg, jh, fM, ji, jj, jk, fN int32
	var jl, fO, jm, bP, jn, jo, jp, jq, jr, J, js, bQ, bR, jt, ju, jv int32
	var jw, jx, fP, fQ, jy, fR, fS, fT, jz, fU, bS, jA, jB, aF, jC, jD int32
	var jE, fV, fW, jF, jG, bT, bU, fX, bV, bW, fY, jH, fZ, aG, jI, jJ int32
	var jK, o int32
	_, _, _, _, _, _ = hl, hU, h1, iI, iT, i3
	K = 0
	f0 = m.G0
	c = f0 - 80
	m.G0 = c
	x = 115
	if l0 == K {
		o = x
		goto f
	}
	if l2 < 0 {
		o = x
		goto f
	}
	if l2 != 0 {
		goto ai
	}
	bX = 1
aj:
	if bX == 0 {
		o = x
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if L == 0 {
		o = x
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if f1 == 0 {
		o = x
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if f2 != 0 {
		goto s
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(L)+52))
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = f3 | 64
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f4 == 0 {
		goto ak
	}
al:
	if l3 != 0 {
		N = l2
		O = K
		goto t
	}
	if l1 == 0 {
		N = l2
		O = K
		goto t
	}
	if l2 == 0 {
		N = l2
		O = K
		goto t
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	bY = base.B2i32(f6 == 13)
	N = l2 - bY
	O = bY
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f7 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ga = Fn12615(m, f9, N, l1)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	aI = *(*int32)(unsafe.Add(a, uint32(gc)+16))
	if aI == 0 {
		goto F
	}
	if y == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = f8 - f7 + aJ
	gd = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aJ + gd
F:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ga < 0 {
		goto am
	}
	if P == 0 {
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 4097 <= gh-gi {
		goto an
	}
ao:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if gn != 0 {
		goto b
	}
ap:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(R)+20))
	b = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if i == b {
		goto b
	}
	e = i - b
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	switch gp + 1 {
	case 0:
		goto b
	case 1:
		goto aq
	case 2, 5, 15:
		goto ar
	default:
	case 4:
		goto as
	case 7:
		goto at
	case 8:
		goto au
	case 10:
		goto av
	case 18:
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9313992
	dX = 1
	ag = 0
	Fn12326(m, l0, dX, dX, 3, ag, ag, ag, ag, 8580213, c+32)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
c:
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if jh == 0 {
		goto ap
	}
b:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ji = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if jk&8 != 0 {
		goto ax
	}
	fN = 10000000
ay:
	if uint32(fN) < uint32(ji-jj) {
		goto az
	}
aA:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if fO != 0 {
		goto aB
	}
aC:
	if O == 0 {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	jn = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(bP)))
	jq = Fn12615(m, jp, 1, 9298519)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	js = *(*int32)(unsafe.Add(a, uint32(J)))
	bQ = *(*int32)(unsafe.Add(a, uint32(js)+16))
	if bQ == 0 {
		goto H
	}
	if J == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = jo - jn + bR
	jt = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bR + jt
H:
	if 0 <= jq {
		goto G
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+28))
	Fn12325(m, l0, jw)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
s:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = jK
f:
	m.G0 = c + 80
	return o
ai:
	bX = l1
	goto aj
ak:
	Fn12285(m, l0)
	a = m.M
	f5 = m.ExcPending
	if f5 == 0 {
		goto al
	}
a:
	return 0
am:
	ge = *(*int32)(unsafe.Add(a, uint32(P)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+28))
	Fn12325(m, l0, gf)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto s
an:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if aK == 0 {
		goto I
	}
	gj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = gj - gk
	if uint32(Q) < 81 {
		goto I
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aL = Fn12136(m, gl, Q-80)
	a = m.M
	if aL != 0 {
		goto aD
	}
	b2 = Q
aE:
	gm = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	Fn12148(m, gm, v, b2)
	a = m.M
I:
	goto ao
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+36))
	b0 = bZ + aL
	if uint32(b0) < uint32(bZ) {
		goto aF
	}
	b1 = b0
aG:
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = b1
	b2 = Q - aL
	goto aE
aF:
	b1 = -1
	goto aG
u:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bO)+44))
	if fI != 0 {
		goto aH
	}
	fK = bO
aI:
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+48))
	if fL == 0 {
		goto o
	}
	je = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if je != 0 {
		goto o
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[fL].(func(*base.Module, int32))(m, jf)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 1
	goto c
J:
	Fn12417(m, fH)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
g:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if iq != 0 {
		goto aJ
	}
	it = Fn12290(m, l0)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	u = it
aK:
	if u == 0 {
		goto aL
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if iy == 0 {
		goto i
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if iz == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC == 0 {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if eQ == 0 {
		goto i
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if eQ != iA {
		goto i
	}
	iB = Fn12577(m, l0+108, bC)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = iB & iD
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	switch iE - 47 {
	case 0:
		goto aM
	default:
	case 15:
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	bI = 0
	Fn12326(m, l0, 1, 73, 3, u, bI, bI, bI, 9310635, c+48)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 0 < ax {
		goto aP
	}
aQ:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < ay {
		goto aR
	}
aS:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bK <= 0 {
		goto p
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	fp = fo - bK
	if 0 < bK {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = fp
p:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if ja != 0 {
		goto aV
	}
	fG = 14
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = fG
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 6
	goto c
aX:
	if base.B2i32(l3 == 0)&base.B2i32(uint32(e) < 3) != 0 {
		goto b
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if em != 91 {
		goto aY
	}
	if base.B2i32(l3 == 0)&base.B2i32(uint32(e) < 9) != 0 {
		goto b
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ij != 67 {
		goto d
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ik != 68 {
		goto d
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if il != 65 {
		goto d
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if im != 84 {
		goto d
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if in != 65 {
		goto d
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if io != 91 {
		goto d
	}
	if l3 == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 8
	Fn12293(m, l0)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 7
	goto c
as:
	if l3 != 0 {
		goto K
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	dZ = 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(d0) <= uint32(dZ) {
		goto a1
	}
	d1 = d0
a2:
	C = b + d1
	if uint32(i) <= uint32(C) {
		goto a3
	}
	k = dY
	d = C
	p = C
a4:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch k - 32 {
	case 0:
		goto a5
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto L
	case 13:
		goto a6
	default:
	}
	if k != 0 {
		goto a7
	}
	l = p
M:
	E = 0
	switch g - 34 {
	case 0, 5:
		goto a8
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		q = E
		r = l
		goto h
	case 26:
		goto a9
	default:
	}
	if g != 93 {
		q = E
		r = l
		goto h
	}
a8:
	s = g
	t = l
	n = d + 1
j:
	if uint32(n) < uint32(i) {
		k = s
		d = n
		p = t
		goto a4
	}
	ai = s
	aj = n
	bs = t
ba:
	d8 = 0
	if ai != 0 {
		goto bb
	}
	d9 = d8
bc:
	if d9 != 0 {
		goto bd
	}
	ea = 3
	if aj-bs < ea {
		goto be
	}
	eb = aj - ea
bf:
	ec = eb
bg:
	ak = ec - b
	if 0 <= ak {
		goto bh
	}
	ed = d8
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = ed
	ee = 0
	if ee < ak {
		goto bj
	}
	ef = ee
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = ef
	if 0 <= ak {
		goto b
	}
K:
	Fn12303(m, l0)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 2
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eg == 0 {
		goto v
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if h6 != 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+104))
	if eh == 0 {
		goto v
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	m.T0[eh].(func(*base.Module, int32, int32, int32, int32))(m, h7, h8, h9, ia)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
v:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if ej == ei {
		goto N
	}
	Fn12234(m, ej, l0)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if ek == 0 {
		goto bl
	}
	id = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	el = id
bm:
	if el != 0 {
		goto N
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	Fn12220(m, ie, 0)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 4
	goto c
O:
	Fn12324(m, l0)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto g
ar:
	h = R
	dg = 0
	bd = b
bn:
	Y = bd
	Z = dg
	be = bd
bo:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aa == 32 {
		goto w
	}
	if 2 <= uint32((aa-9)&255) {
		goto bp
	}
	if aa != 10 {
		goto w
	}
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dh
	hi = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = hi + dh
bq:
	dU = Z + 1
	if dU < Z {
		goto br
	}
	bp = dU
bs:
	dV = 1
	bq = Y + dV
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if hT != 0 {
		Y = bq
		Z = bp
		be = be + dV
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bq
	hU = Fn12331(m, l0)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hW = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	h = dW
	dg = bp
	bd = hW
	goto bn
av:
	if l3 != 0 {
		goto P
	}
	ba = 0
	if ba < e {
		goto bt
	}
	c6 = ba
bu:
	c7 = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(c8) <= uint32(c7) {
		goto bv
	}
	c9 = c8
bw:
	da = b + c9
	db = Fn27941(m, da, 62, i-da)
	a = m.M
	if db != 0 {
		goto bx
	}
	dc = c6
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dc
	if e < 0 {
		goto P
	}
	if db == 0 {
		goto b
	}
P:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if hb != 0 {
		goto bz
	}
	Fn12291(m, l0)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bc = hh
Q:
	if bc == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 7
	goto c
au:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cJ != 38 {
		goto bB
	}
	if l3 != 0 {
		goto R
	}
	a6 = 0
	if a6 < e {
		goto bC
	}
	cU = a6
bD:
	cV = 1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(cW) <= uint32(cV) {
		goto bE
	}
	cX = cW
bF:
	cY = b + cX
	cZ = Fn27941(m, cY, 59, i-cY)
	a = m.M
	if cZ != 0 {
		goto bG
	}
	c0 = cU
bH:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c0
	if e < 0 {
		goto R
	}
	if cZ == 0 {
		goto b
	}
R:
	Fn12287(m, l0)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto c
at:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	gH = *(*int32)(unsafe.Add(a, uint32(R)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	if base.B2i32(l3 == S)&base.B2i32(uint32(e) < 2) != 0 {
		goto b
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gI != 60 {
		goto bI
	}
	if l3 == 0 {
		goto bJ
	}
bK:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if z == 0 {
		goto bL
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	cA = *(*int32)(unsafe.Add(a, uint32(gU)))
	if cA == -2 {
		goto bM
	}
	if z < j {
		goto bN
	}
	if j <= 0 {
		goto bO
	}
	if 536870911 < uint32(j) {
		goto O
	}
	cF = 1
	a0 = int32(uint32(j+cF)>>(uint(cF)%32)) + j
bP:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	g3 = *(*int32)(unsafe.Add(a, _consts[14]))
	a1 = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, g2, a0<<2)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if a1 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = a1
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	cG = g6
	a2 = a1
bR:
	cH = 2
	*(*int32)(unsafe.Add(a, uint32(a2+cG<<(uint(cH)%32)))) = cA
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = cI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = a2 + cI<<(uint(cH)%32)
	goto g
aw:
	if base.B2i32(l3 == 0)&base.B2i32(uint32(e) < 2) != 0 {
		goto b
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gv != 60 {
		goto S
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gw != 63 {
		goto S
	}
	if l3 == 0 {
		goto bS
	}
bT:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if gy != 120 {
		goto k
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if gz != 109 {
		goto k
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gA != 108 {
		goto k
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b7 = gB - 9
	if 23 < uint32(b7) {
		goto k
	}
	if int32(1)<<(uint(b7)%32)&8388627 == 0 {
		goto k
	}
	Fn12300(m, l0)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto u
aq:
	if base.B2i32(l3 == 0)&base.B2i32(uint32(e) < 4) != 0 {
		goto b
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gq != 76 {
		goto l
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gr != 111 {
		goto l
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if gs != 167 {
		goto l
	}
	if l3 != 0 {
		goto l
	}
	if 199 < uint32(e) {
		goto l
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if gt == 148 {
		goto b
	}
l:
	Fn12341(m, l0)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 17
	goto c
S:
	b9 = Fn12623(m, 9210684)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b9
	if b9 != 0 {
		goto u
	}
	Fn12324(m, l0)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto c
bS:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if b3 != 0 {
		goto bU
	}
	b4 = 2
bV:
	aM = b + b4
	gx = Fn27963(m, aM, 9154474)
	a = m.M
	if gx != 0 {
		goto bW
	}
	if uint32(i-aM) < 2 {
		goto bX
	}
	b5 = i - 1
bY:
	b6 = b5 - b
	if !(b6 < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b6
		goto b
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	goto bT
bU:
	b4 = b3
	goto bV
bX:
	b5 = aM
	goto bY
k:
	b8 = Fn12623(m, 9210684)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8
	if b8 != 0 {
		goto u
	}
	Fn12324(m, l0)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto c
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8880437
	T = 0
	Fn12326(m, l0, 1, 4, 3, T, T, T, T, 8580213, c - -64)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ca == 0 {
		goto T
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	if cb == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[cb].(func(*base.Module, int32))(m, gK)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	cc = 8464714
	if aO == cc {
		goto bZ
	}
	if aO == 0 {
		goto b0
	}
	aP = aO
	aQ = cc
b1:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cd != gM {
		goto b2
	}
	ce = 1
	if cd != 0 {
		aP = aP + ce
		aQ = aQ + ce
		goto b1
	}
	U = 1
x:
	if U == 0 {
		goto b
	}
	fH = aN
	goto J
bZ:
	U = 1
	goto x
b0:
	U = 0
	goto x
b2:
	U = 0
	goto x
bJ:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	ci = 1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(cj) <= uint32(ci) {
		goto b3
	}
	ck = cj
b4:
	aR = ch + ck
	aS = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if uint32(aR) < uint32(aS) {
		goto b5
	}
	co = cf
	cp = aR
b6:
	X = cp - ch
	cq = 0
	if cq < X {
		goto b7
	}
	cr = cq
b8:
	cs = 0
	if cs <= X {
		goto b9
	}
	ct = cs
ca:
	cu = ct
	cv = cr
	cw = int32(uint32(X) >> 31)
cb:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = cv
	if cw == 0 {
		goto b
	}
	goto bK
cc:
	cu = cm
	cv = 0
	cw = 1
	goto cb
b3:
	ck = ci
	goto b4
b5:
	aT = aR
	V = cf
cd:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if V != 0 {
		goto ce
	}
	cm = 0
	switch aU - 34 {
	case 0, 5:
		goto cf
	default:
		W = cm
	case 28:
		goto cc
	}
U:
	cn = aT + 1
	if uint32(cn) < uint32(aS) {
		aT = cn
		V = W
		goto cd
	}
	co = W
	cp = aS
	goto b6
ce:
	if V != aU {
		goto cg
	}
	cl = 0
ch:
	W = cl
	goto U
cg:
	cl = V
	goto ch
cf:
	W = aU
	goto U
b7:
	cr = X
	goto b8
b9:
	ct = co
	goto ca
bL:
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if 0 < gN {
		goto ci
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	gQ = *(*int32)(unsafe.Add(a, _consts[14]))
	aV = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, gP, 40)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if aV == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = aV
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aW = aV
	cx = gT
ck:
	cy = 2
	*(*int32)(unsafe.Add(a, uint32(cx<<(uint(cy)%32)+aW))) = -1
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = cz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aW + cz<<(uint(cy)%32)
	goto g
ci:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aW = gO
	cx = 0
	goto ck
cj:
	Fn12324(m, l0)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto g
bM:
	if z < j {
		goto cl
	}
	if j <= 0 {
		goto cm
	}
	if 536870911 < uint32(j) {
		goto O
	}
	cB = 1
	aX = int32(uint32(j+cB)>>(uint(cB)%32)) + j
cn:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	gX = *(*int32)(unsafe.Add(a, _consts[14]))
	aY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, gW, aX<<2)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if aY == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = aY
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	cC = g0
	aZ = aY
cp:
	cD = 2
	*(*int32)(unsafe.Add(a, uint32(aZ+cC<<(uint(cD)%32)))) = -1
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = cE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aZ + cE<<(uint(cD)%32)
	goto g
cl:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	cC = z
	aZ = gV
	goto cp
cm:
	aX = 10
	goto cn
co:
	Fn12324(m, l0)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto g
bN:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	cG = z
	a2 = g1
	goto bR
bO:
	a0 = 10
	goto bP
bQ:
	Fn12324(m, l0)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto g
cq:
	if cK == 33 {
		goto aX
	}
	goto d
cr:
	if l3 != 0 {
		goto q
	}
	if 299 < uint32(e) {
		goto q
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	a7 = b + g9
	if uint32(a7) < uint32(i) {
		goto cs
	}
	c3 = a7
ct:
	a9 = c3 - b
	c4 = 0
	if c4 < a9 {
		goto cu
	}
	c5 = c4
cv:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c5
	if 0 <= a9 {
		goto b
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	Fn12270(m, l0, base.B2i32(l3 == 0))
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto c
bB:
	if cJ != 60 {
		goto cr
	}
	if base.B2i32(l3 == 0)&base.B2i32(uint32(e) < 2) != 0 {
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch cK - 47 {
	case 0:
		goto cw
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto d
	case 16:
	default:
		goto cq
	}
	if l3 == 0 {
		goto cx
	}
cy:
	Fn12274(m, l0)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 7
	goto c
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 9
	goto c
cx:
	a3 = 2
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if cN != 0 {
		goto cz
	}
	cO = a3
cA:
	a4 = cM + cO
	cP = Fn27963(m, a4, 9154474)
	a = m.M
	if cP == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	a5 = cP
V:
	if a5 == 0 {
		goto b
	}
	goto cy
cz:
	cO = cN
	goto cA
cB:
	cQ = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	cR = cQ - a3
	if uint32(cQ-a4) < uint32(a3) {
		goto cC
	}
	cS = cR + 1
cD:
	cT = cS - cM
	if 0 <= cT {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	a5 = cR
	goto V
cC:
	cS = a4
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = cT
	a5 = 0
	goto V
bC:
	cU = e
	goto bD
bE:
	cX = cV
	goto bF
bG:
	c0 = a6
	goto bH
cs:
	a8 = a7
cF:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if c1 == 38 {
		goto q
	}
	if c1 == 60 {
		goto q
	}
	c2 = a8 + 1
	if uint32(c2) < uint32(i) {
		a8 = c2
		goto cF
	}
	c3 = e + b
	goto ct
cu:
	c5 = a9
	goto cv
bt:
	c6 = e
	goto bu
bv:
	c9 = c7
	goto bw
bx:
	dc = ba
	goto by
bz:
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Fn12299(m, l0, hc+hd<<4-16)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if A <= 0 {
		goto cG
	}
	dd = 1
	bb = A - dd
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bb
	de = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if A != dd {
		goto cH
	}
	df = 0
cI:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = df
	*(*int32)(unsafe.Add(a, uint32(de+bb<<2))) = 0
	bc = bb
	goto Q
cG:
	bc = A
	goto Q
cH:
	hf = *(*int32)(unsafe.Add(a, uint32(de+A<<2-8)))
	df = hf
	goto cI
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 14
	goto c
w:
	hS = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = hS + 1
	goto bq
cJ:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	if Z < 5 {
		B = h
		goto y
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if hj&64 != 0 {
		B = h
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < hk-be {
		B = h
		goto y
	}
	hl = Fn12331(m, l0)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = hn
y:
	w = *(*int32)(unsafe.Add(a, uint32(B)+20))
	f = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if w == f {
		goto b
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ho != 60 {
		goto e
	}
	ab = w - f
	if base.B2i32(l3 == 0)&base.B2i32(uint32(ab) < 2) != 0 {
		goto b
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if di != 33 {
		goto cK
	}
	if base.B2i32(l3 == 0)&base.B2i32(uint32(ab) < 3) != 0 {
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if dn == 45 {
		goto cL
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if ds != 1 {
		dO = ds
		goto W
	}
	if base.B2i32(l3 == 0)&base.B2i32(uint32(ab) < 9) != 0 {
		goto b
	}
	if dn != 68 {
		goto e
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if hu != 79 {
		goto e
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if hv != 67 {
		goto e
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if hw != 84 {
		goto e
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if hx != 89 {
		goto e
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if hy != 80 {
		goto e
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hz != 69 {
		goto e
	}
	if l3 == 0 {
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 1
	Fn12289(m, l0)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+16))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if dL != 62 {
		goto cO
	}
	Fn12334(m, l0)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 2
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dM == 0 {
		goto z
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if hE != 0 {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+104))
	if dN == 0 {
		goto z
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	m.T0[dN].(func(*base.Module, int32, int32, int32, int32))(m, hF, hG, hH, hI)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 0
	Fn12304(m, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 4
	goto c
bp:
	if aa != 13 {
		goto cJ
	}
	goto w
W:
	if dO == 14 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 6
	goto c
e:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	dO = hL
	goto W
cK:
	if di != 63 {
		goto e
	}
	if l3 == 0 {
		goto cR
	}
cS:
	Fn12274(m, l0)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto c
cR:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if dj != 0 {
		goto cT
	}
	dk = 2
cU:
	bf = f + dk
	hp = Fn27963(m, bf, 9154474)
	a = m.M
	if hp != 0 {
		goto cV
	}
	if uint32(w-bf) < 2 {
		goto cW
	}
	dl = w - 1
cX:
	dm = dl - f
	if !(dm < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dm
		goto b
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	goto cS
cT:
	dk = dj
	goto cU
cW:
	dl = bf
	goto cX
cL:
	if base.B2i32(l3 == 0)&base.B2i32(uint32(ab) < 4) != 0 {
		goto b
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if hr != 45 {
		goto e
	}
	if l3 == 0 {
		goto cY
	}
cZ:
	Fn12273(m, l0)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto c
cY:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if do != 0 {
		goto c0
	}
	dp = 4
c1:
	bg = f + dp
	hs = Fn27963(m, bg, 9154651)
	a = m.M
	if hs != 0 {
		goto c2
	}
	if uint32(w-bg) < 3 {
		goto c3
	}
	dq = w - 2
c4:
	dr = dq - f
	if !(dr < 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dr
		goto b
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	goto cZ
c0:
	dp = do
	goto c1
c3:
	dq = bg
	goto c4
cM:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+16))
	dw = 1
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(dx) <= uint32(dw) {
		goto c5
	}
	dy = dx
c6:
	bh = dv + dy
	bi = *(*int32)(unsafe.Add(a, uint32(du)+20))
	if uint32(bh) < uint32(bi) {
		goto c7
	}
	dC = dt
	dD = bh
c8:
	ae = dD - dv
	dE = 0
	if dE < ae {
		goto c9
	}
	dF = dE
da:
	dG = 0
	if dG <= ae {
		goto db
	}
	dH = dG
dc:
	dI = dH
	dJ = dF
	dK = int32(uint32(ae) >> 31)
dd:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dJ
	if dK == 0 {
		goto b
	}
	goto cN
de:
	dI = dA
	dJ = 0
	dK = 1
	goto dd
c5:
	dy = dw
	goto c6
c7:
	bj = bh
	ac = dt
df:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if ac != 0 {
		goto dg
	}
	dA = 0
	switch bk - 34 {
	case 0, 5:
		goto dh
	default:
		ad = dA
	case 28:
		goto de
	}
X:
	dB = bj + 1
	if uint32(dB) < uint32(bi) {
		bj = dB
		ac = ad
		goto df
	}
	dC = ad
	dD = bi
	goto c8
dg:
	if ac != bk {
		goto di
	}
	dz = 0
dj:
	ad = dz
	goto X
di:
	dz = ac
	goto dj
dh:
	ad = bk
	goto X
c9:
	dF = ae
	goto da
db:
	dH = dC
	goto dc
cO:
	if dL != 91 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 3
	goto c
cQ:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if hM == 0 {
		goto dk
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dP == 0 {
		goto Y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+52))
	if dQ == 0 {
		goto Y
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[dQ].(func(*base.Module, int32))(m, hO)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bl == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	dR = 8464714
	if bm == dR {
		goto dm
	}
	if bm == 0 {
		goto dn
	}
	bn = bm
	bo = dR
do:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if dS != hQ {
		goto dp
	}
	dT = 1
	if dS != 0 {
		bn = bn + dT
		bo = bo + dT
		goto do
	}
	af = 1
A:
	if af == 0 {
		goto c
	}
	Fn12417(m, bl)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto c
dk:
	Fn12329(m, l0, 5, 0)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto dl
dm:
	af = 1
	goto A
dn:
	af = 0
	goto A
dp:
	af = 0
	goto A
br:
	bp = 2147483647
	goto bs
a1:
	d1 = dZ
	goto a2
a3:
	ai = dY
	aj = C
	bs = C
	goto ba
h:
	s = q
	t = r
	n = d + 1
	goto j
Z:
	s = d7
	t = br
	n = br
	goto j
aa:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = d6
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = d6
	goto K
ab:
	if g == 62 {
		goto aa
	}
	l = d
	goto M
m:
	s = D
	t = p
	n = d + 1
	goto j
dq:
	if g == 32 {
		goto dr
	}
	if g == 62 {
		goto aa
	}
	d5 = 32
	if uint32((g-9)&255) < 2 {
		D = d5
		goto m
	}
	if g == 13 {
		D = d5
		goto m
	}
	if g != 93 {
		l = d
		goto M
	}
	D = 93
	goto m
L:
	h1 = base.B2i32(k == g)
	if k == g {
		goto ds
	}
	d3 = p
dt:
	if k == g {
		goto du
	}
	d4 = k
dv:
	s = d4
	t = d3
	n = d + 1
	goto j
a7:
	if k == 93 {
		goto dq
	}
	goto L
a6:
	ah = 45
	if g != ah {
		D = ah
		goto m
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hZ != 45 {
		D = ah
		goto m
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if h0 != 62 {
		q = ah
		r = p
		goto h
	}
	d7 = 0
	br = d + 3
	goto Z
a5:
	d2 = g - 9
	if 23 < uint32(d2) {
		goto ab
	}
	if int32(1)<<(uint(d2)%32)&8388627 == 0 {
		goto ab
	}
	q = 32
	r = p
	goto h
ds:
	d3 = d + 1
	goto dt
du:
	d4 = 0
	goto dv
dr:
	s = g
	t = p
	n = d + 1
	goto j
a9:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if h2 != 33 {
		q = E
		r = l
		goto h
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if h3 != 45 {
		q = E
		r = l
		goto h
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if h4 != 45 {
		q = E
		r = l
		goto h
	}
	d7 = 45
	br = d + 4
	goto Z
bb:
	d9 = base.B2i32(ai != 45)
	goto bc
bd:
	ec = aj
	goto bg
be:
	eb = bs
	goto bf
bh:
	ed = ai
	goto bi
bj:
	ef = ak
	goto bk
bl:
	el = -1
	goto bm
aY:
	if em != 45 {
		goto d
	}
	if base.B2i32(l3 == 0)&base.B2i32(uint32(e) < 4) != 0 {
		goto b
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ih != 45 {
		goto d
	}
	if l3 == 0 {
		goto dw
	}
dx:
	Fn12273(m, l0)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 7
	goto c
dw:
	en = 3
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if eq != 0 {
		goto dy
	}
	er = 4
dz:
	bt = ep + er
	es = Fn27963(m, bt, 9154651)
	a = m.M
	if es == 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	bu = es
ac:
	if bu == 0 {
		goto b
	}
	goto dx
dy:
	er = eq
	goto dz
dA:
	et = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	eu = et - en
	if uint32(et-bt) < uint32(en) {
		goto dB
	}
	ev = eu + 1
dC:
	ew = ev - ep
	if 0 <= ew {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	bu = eu
	goto ac
dB:
	ev = bt
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = ew
	bu = 0
	goto ac
aZ:
	ex = 3
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if eA != 0 {
		goto dE
	}
	eB = 9
dF:
	bv = ez + eB
	eC = Fn27963(m, bv, 9154432)
	a = m.M
	if eC == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	bw = eC
ad:
	if bw == 0 {
		goto b
	}
	goto a0
dE:
	eB = eA
	goto dF
dG:
	eD = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	eE = eD - ex
	if uint32(eD-bv) < uint32(ex) {
		goto dH
	}
	eF = eE + 1
dI:
	eG = eF - ez
	if 0 <= eG {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	bw = eE
	goto ad
dH:
	eF = bv
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = eG
	bw = 0
	goto ad
aJ:
	ir = Fn12297(m, l0, c+76, c+72, c+68)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	u = ir
	goto aK
aL:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < al {
		goto dK
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eL == 0 {
		goto ae
	}
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+52))
	if eM == 0 {
		goto ae
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[eM].(func(*base.Module, int32))(m, iv)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
ae:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if by == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+56))
	eN = 8464714
	if bz == eN {
		goto dM
	}
	if bz == 0 {
		goto dN
	}
	bA = bz
	bB = eN
dO:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eO != ix {
		goto dP
	}
	eP = 1
	if eO != 0 {
		bA = bA + eP
		bB = bB + eP
		goto dO
	}
	am = 1
B:
	if am != 0 {
		fH = by
		goto J
	}
	goto b
dK:
	eH = 1
	eI = al - eH
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = eI
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	eJ = 2
	*(*int32)(unsafe.Add(a, uint32(bx+eI<<(uint(eJ)%32)))) = -1
	if al == eH {
		goto dQ
	}
	eK = bx + al<<(uint(eJ)%32) - 8
dR:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = eK
	goto dL
dQ:
	eK = bx
	goto dR
dM:
	am = 1
	goto B
dN:
	am = 0
	goto B
dP:
	am = 0
	goto B
aN:
	Fn12334(m, l0)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Fn12298(m, l0, u, i6, i7, gH, i8)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto p
aM:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if iF != 62 {
		goto aO
	}
	eR = 2
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = ao + eR
	iG = *(*int32)(unsafe.Add(a, uint32(an)+32))
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = iG + eR
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	if iH == 0 {
		goto dS
	}
dT:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if iK != 0 {
		goto dU
	}
	if ap == 0 {
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	if fb == 0 {
		goto n
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if iV != 0 {
		goto n
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[fb].(func(*base.Module, int32, int32))(m, iW, u)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if aw <= 0 {
		goto p
	}
	fc = 1
	fd = aw - fc
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = fd
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	fe = 2
	*(*int32)(unsafe.Add(a, uint32(bH+fd<<(uint(fe)%32)))) = -1
	if aw == fc {
		goto dV
	}
	ff = bH + aw<<(uint(fe)%32) - 8
dW:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = ff
	goto p
dS:
	iI = Fn12331(m, l0)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto dT
dU:
	if ap == 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ap)+120))
	if eS == 0 {
		goto C
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if iL != 0 {
		goto C
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.T0[eS].(func(*base.Module, int32, int32, int32, int32))(m, iM, u, iN, iO)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
C:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bD <= 0 {
		goto n
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	eU = eT - bD
	if 0 < bD {
		goto dX
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = eU
	goto n
dX:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	iQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	eW = eT
dZ:
	ar = eW - 1
	bE = iQ + ar*20
	eX = *(*int32)(unsafe.Add(a, uint32(eV+ar<<3)))
	if eX == 0 {
		goto d0
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e0 = eZ & (as - 1)
	bF = eY + e0<<3
	e1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if e1 == 0 {
		goto d1
	}
	F = bF
	G = 0
	e2 = e0
	e3 = e1
d2:
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if e4 == 2147483647 {
		goto d3
	}
	if e3 != eZ {
		at = G
		goto af
	}
	iS = *(*int32)(unsafe.Add(a, uint32(eV+e4<<3)))
	if iS == eX {
		fa = F
		goto d4
	}
	at = G
af:
	au = e2 + 1
	iT = base.B2i32(au == as)
	if au == as {
		goto d5
	}
	e6 = au
d6:
	if au == as {
		goto d7
	}
	av = F + 8
d8:
	e7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if e7 != 0 {
		F = av
		G = at
		e2 = e6
		e3 = e7
		goto d2
	}
	e8 = av
	bG = at
d9:
	if bG != 0 {
		goto ea
	}
	e9 = e8
eb:
	fa = e9
d4:
	iU = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = iU
ec:
	if eU < ar {
		eW = ar
		goto dZ
	}
	goto dY
d0:
	iR = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = iR
	goto ec
d1:
	e8 = bF
	bG = 0
	goto d9
d3:
	if G != 0 {
		goto ed
	}
	e5 = F
ee:
	at = e5
	goto af
ed:
	e5 = G
	goto ee
d5:
	e6 = 0
	goto d6
d7:
	av = eY
	goto d8
ea:
	e9 = bG
	goto eb
dV:
	ff = bH
	goto dW
aP:
	fg = 1
	fh = ax - fg
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ax != fg {
		goto ef
	}
	fj = 0
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fj
	*(*int32)(unsafe.Add(a, uint32(fi+fh<<2))) = 0
	goto aQ
ef:
	iZ = *(*int32)(unsafe.Add(a, uint32(fi+ax<<2-8)))
	fj = iZ
	goto eg
aR:
	fk = 1
	fl = ay - fk
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = fl
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	fm = 2
	*(*int32)(unsafe.Add(a, uint32(bJ+fl<<(uint(fm)%32)))) = -1
	if ay == fk {
		goto eh
	}
	fn = bJ + ay<<(uint(fm)%32) - 8
ei:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = fn
	goto aS
eh:
	fn = bJ
	goto ei
aT:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	i0 = *(*int32)(unsafe.Add(a, uint32(az)))
	fr = fo
ej:
	aA = fr - 1
	bL = i0 + aA*20
	fs = *(*int32)(unsafe.Add(a, uint32(fq+aA<<3)))
	if fs == 0 {
		goto ek
	}
	ft = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fv = fu & (aB - 1)
	bM = ft + fv<<3
	fw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fw == 0 {
		goto el
	}
	H = bM
	I = 0
	fx = fv
	fy = fw
em:
	fz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fz == 2147483647 {
		goto en
	}
	if fy != fu {
		aC = I
		goto ag
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(fq+fz<<3)))
	if i2 == fs {
		fF = H
		goto eo
	}
	aC = I
ag:
	aD = fx + 1
	i3 = base.B2i32(aD == aB)
	if aD == aB {
		goto ep
	}
	fB = aD
eq:
	if aD == aB {
		goto er
	}
	aE = H + 8
es:
	fC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fC != 0 {
		H = aE
		I = aC
		fx = fB
		fy = fC
		goto em
	}
	fD = aE
	bN = aC
et:
	if bN != 0 {
		goto eu
	}
	fE = fD
ev:
	fF = fE
eo:
	i4 = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = i4
ew:
	if fp < aA {
		fr = aA
		goto ej
	}
	goto aU
ek:
	i1 = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = i1
	goto ew
el:
	fD = bM
	bN = 0
	goto et
en:
	if I != 0 {
		goto ex
	}
	fA = H
ey:
	aC = fA
	goto ag
ex:
	fA = I
	goto ey
ep:
	fB = 0
	goto eq
er:
	aE = ft
	goto es
eu:
	fE = bN
	goto ev
aV:
	fG = 7
	goto aW
aH:
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[fI].(func(*base.Module, int32, int32))(m, jc, 23245768)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fJ == 0 {
		goto o
	}
	fK = fJ
	goto aI
ax:
	fN = 1000000000
	goto ay
az:
	Fn12329(m, l0, 114, 9327884)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto aA
aB:
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if jm != 0 {
		o = fO
		goto f
	}
	goto aC
G:
	if l3 == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	switch fP + 1 {
	case 0, 15:
		goto ez
	default:
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < fQ {
		goto eA
	}
	if fP == 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9322032
	aF = 0
	Fn12326(m, l0, 1, 4, 3, aF, aF, aF, aF, 8580213, c+16)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
D:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if jE == -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fV == 0 {
		goto ah
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+52))
	if fW == 0 {
		goto ah
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[fW].(func(*base.Module, int32))(m, jF)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bT == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	fX = 8464714
	if bU == fX {
		goto eC
	}
	if bU == 0 {
		goto eD
	}
	bV = bU
	bW = fX
eE:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fY != jH {
		goto eF
	}
	fZ = 1
	if fY != 0 {
		bV = bV + fZ
		bW = bW + fZ
		goto eE
	}
	aG = 1
E:
	if aG == 0 {
		goto r
	}
	Fn12417(m, bT)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
r:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if jJ != 0 {
		o = 0
		goto f
	}
	goto s
ez:
	Fn12332(m, l0, 5)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto D
eA:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	fR = 1
	fS = fQ - fR
	fT = *(*int32)(unsafe.Add(a, uint32(jy+fS<<2)))
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	fU = *(*int32)(unsafe.Add(a, uint32(jz+fS<<4)+8))
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	Fn12326(m, l0, fR, 77, 3, fT, bS, bS, fU, 9325160, c)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto D
eB:
	Fn12329(m, l0, 4, 0)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto D
eC:
	aG = 1
	goto E
eD:
	aG = 0
	goto E
eF:
	aG = 0
	goto E
}
func Fn12645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cF, gt, b, c, cG, gu, gv, gw, gx, e, q, cH, cI, ak, cJ, cK int32
	var cL, cM, cN, gy, gz, gA, cO, cP, al, gB, gC, cQ, cR, cS, cT, cU int32
	var cV, cW, gD, gE, gF, gG, cX, am, T, gH, cY, gI, gJ, gK, cZ, c0 int32
	var c1, c2, gL, gM, gN, c3, c4, c5, c6, c7, c8, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, a5, c9, g0, a6, g1, D, g2, an, ao int32
	var g3, da, r, U, g4, g5, g6, a7, db, a8, a9, dc, g7, dd, ap, ba int32
	var de, bb, bc, df, g8, dg, aq, dh, g9, ha, hb, hc, hd, he, l, bd int32
	var be, di, V, dj, dk, bf, dl, hf, dm, hg, hh, hi, bg, hj, hk, hl int32
	var dn, do, bh, dp, hm, dq, dr, ds, dt, du, dv, W, dw, bi, dx, dy int32
	var hn, ho, hp, hq, hr, hs, bj, ht, g, hu, ar, hv, dz, dA, dB, dC int32
	var v, bk, X, dD, dE, bl, bm, dF, hw, dG, as, dH, bn, bo, dI, hx int32
	var dJ, at, dK, bp, w, hy, bq, dL, br, bs, dM, hz, dN, au, bt, dO int32
	var bu, bv, dP, hA, dQ, av, dR, hB, hC, hD, hE, hF, hG, n, bw, bx int32
	var dS, Y, dT, dU, by, dV, hH, dW, hI, hJ, hK, bz, hL, hM, hN, dX int32
	var dY, bA, dZ, hO, d0, d1, d2, d3, d4, d5, Z, hP, d6, d7, aa, hQ int32
	var hR, hS, hT, hU, hV, d8, aw, hW, d9, hX, hY, ea, hZ, h0, h1, h2 int32
	var h3, h4, eb, h5, h6, h7, h8, h9, bB, ia, ax, ib, ic, id, ie, ig int32
	var ih, ec, ii, ij, ik, il, im, in, io, ip, ed, iq, ir, ee, bC, is int32
	var ay, it, iu, iv, iw, ix, iy, ef, iz, iA, iB, iC, iD, eg, iE, iF int32
	var eh, iG, ei, iH, ej, iI, ek, iJ, el, iK, az, iL, em, aA, bD, en int32
	var eo, ep, iM, x, bE, bF, eq, bG, bH, er, iN, es, aB, bI, et, bJ int32
	var bK, eu, iO, ev, aC, ew, iP, iQ, iR, iS, iT, iU, iV, o, bL, bM int32
	var ex, ab, ey, ez, bN, eA, iW, eB, iX, iY, iZ, bO, i0, i1, i2, eC int32
	var eD, bP, eE, eF, eG, eH, eI, eJ, eK, aD, aE, eL, s, H, I, bQ int32
	var bR, eM, bS, bT, eN, i3, eO, aF, bU, eP, bV, bW, eQ, i4, eR, aG int32
	var eS, i5, i6, i7, i8, i9, ja, jb, aH, p, bX, bY, eT, ac, eU, eV int32
	var bZ, eW, jc, eX, jd, je, jf, b0, jg, jh, ji, eY, eZ, b1, e0, jj int32
	var J, jk, jl, b2, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var jm, fd, fe, ff, fg, fh, fi, K, L, fj, b3, fk, aI, jn, jo, jp int32
	var jq, jr, js, b4, jt, ju, jv, jw, jx, jy, u, aJ, jz, jA, aK, jB int32
	var aL, jC, ad, aM, jD, jE, jF, jG, b5, jH, j, jI, aN, jJ, i, jK int32
	var fl, aO, fm, jL, jM, jN, jO, fn, b6, fo, jP, jQ, jR, jS, fp, aP int32
	var jT, fq, ae, b7, b8, fr, b9, ca, fs, jU, ft, aQ, cb, fu, cc, cd int32
	var fv, jV, fw, aR, jW, jX, jY, fx, fy, fz, aS, fA, jZ, j0, j1, j2 int32
	var fB, fC, ce, k, y, E, t, cf, cg, fD, ch, ci, fE, j3, fF, aT int32
	var cj, fG, ck, cl, fH, j4, fI, aU, fJ, j5, j6, j7, cm, fK, cn, co int32
	var fL, j8, fM, aV, cp, fN, cq, cr, fO, j9, fP, N, fQ, cs, ct, fR int32
	var cu, cv, fS, ka, fT, aW, af, ag, fU, kb, kc, kd, aX, aY, ke, z int32
	var A, B, fV, fW, kf, kg, kh, O, P, fX, ah, fY, ki, kj, kk, kl int32
	var fZ, km, f0, f1, f2, f3, kn, Q, R, ko, f4, kp, f5, kq, kr, f6 int32
	var ks, ai, kt, cw, ku, kv, kw, cx, kx, ky, f7, S, C, f8, kz, kA int32
	var kB, kC, f9, kD, kE, kF, F, kG, kH, kI, ga, gb, gc, cy, kJ, gd int32
	var kK, kL, kM, aZ, ge, kN, kO, kP, kQ, kR, kS, kT, cz, gf, a0, G int32
	var gg, cA, cB, gh, kU, gi, a1, gj, kV, kW, kX, a2, kY, kZ, k0, k1 int32
	var a3, k2, h, k3, k4, k5, k6, k7, k8, gk, k9, la, lb, lc, ld, gl int32
	var gm, gn, gp, gq, gr, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, a4, aj, lt, f, gs, d int32
	var cC, cD, cE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gM, gR, gU, gY, hq, hS, hZ, h3, h7, id, ij, il, iq, iv, iA, iC
	_, _, _, _, _, _, _, _ = jq, jw, k7, lc, lh, lk, lo, lr
	cF = 0
	gt = m.G0
	b = gt - 256
	m.G0 = b
	if l1 == cF {
		goto al
	}
	c = l1
am:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cG != 0 {
		goto an
	}
	e = 1
ao:
	q = 0
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch cH - 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2, 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto av
	case 8, 10, 12:
		goto aw
	case 9, 11, 13, 14, 15, 16, 18, 19:
		f = q
		goto c
	case 17:
		goto ax
	default:
	}
	el = 8850955
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	Fn12644(m, l0, 0, 1954, el, 9313396, b)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 256
	return d
al:
	d = cF
	goto b
ay:
	d = f
	goto b
an:
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gw = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, gu, c, gv)
	a = m.M
	gx = m.ExcPending
	if gx == 0 {
		e = gw
		goto ao
	}
a:
	return 0
c:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if gs == 0 {
		d = f
		goto b
	}
	if 0 <= f {
		c = gs
		goto am
	}
	goto ay
p:
	jG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jG != 1 {
		goto az
	}
	j = Fn12518(m, 0, 8847)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if j == 0 {
		goto aA
	}
	i = 0
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	switch jK {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		h = i
	}
d:
	Fn12528(m, j, 8848, l0)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	Fn12427(m, h)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	Fn12522(m, j)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if e == 0 {
		goto R
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k7 = Fn12618(m, k6, 9154849)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
R:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gk == 0 {
		goto S
	}
	k9 = Fn12645(m, l0, gk)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if 0 <= k9 {
		goto S
	}
	d = -1
	goto b
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad == 0 {
		goto aE
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = jF
	goto p
i:
	Fn12522(m, aL)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	goto T
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aK = 0
	Fn12202(m, aK, aK, aK, 21, aK)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	aL = g
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aJ = 0
	Fn12202(m, aJ, aJ, aJ, 21, aJ)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	Fn12522(m, u)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto T
U:
	en = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if en == 0 {
		goto aF
	}
	x = en
	bE = dz
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eq = 8708488
	if bF == eq {
		goto aH
	}
	if bF == 0 {
		goto aI
	}
	bG = bF
	bH = eq
aJ:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if er != iN {
		goto aK
	}
	es = 1
	if er != 0 {
		bG = bG + es
		bH = bH + es
		goto aJ
	}
	aB = 1
r:
	if aB != 0 {
		goto aL
	}
aM:
	if e == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ew != 0 {
		goto aN
	}
aO:
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	iT = Fn12652(m, iS, x, l0)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT != 0 {
		goto V
	}
	Fn12521(m, g, x)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
V:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bM == 0 {
		goto aP
	}
	if bL == 0 {
		goto j
	}
	ex = bL
aQ:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab <= ey {
		goto aR
	}
	eC = ex
	eD = bM
	bP = ey
aS:
	*(*int32)(unsafe.Add(a, uint32(o))) = bP + 1
	eE = bP << 2
	*(*int32)(unsafe.Add(a, uint32(eC+eE))) = c
	*(*int32)(unsafe.Add(a, uint32(eE+eD))) = x
j:
	eF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if eF == 0 {
		goto aT
	}
	eG = Fn27955(m, eF)
	a = m.M
	eH = 0
	if eH < eG {
		goto aU
	}
	eI = eH
aV:
	eJ = eI
aW:
	if eJ != 0 {
		goto aX
	}
	eK = 1
aY:
	aD = eK
	aE = bE
W:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eL != 0 {
		goto aZ
	}
	b3 = aD
	fk = aE
a0:
	aI = 0
	if (base.B2i32(e == aI)|base.B2i32(fk == aI)|base.B2i32(b3 != aI)|bD)&1 == aI {
		goto a1
	}
	b4 = 0
	if base.B2i32(b3 == b4)&base.B2i32(e != b4)&bD == b4 {
		goto s
	}
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ju = Fn12648(m, jt, b+232)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju != 0 {
		goto s
	}
	jw = Fn12649(m, b+232, l0)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
s:
	Fn12528(m, g, 8846, l0)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	aL = g
	goto i
X:
	em = 0
	aA = em
	bD = em
	goto U
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	az = 0
	Fn12202(m, az, az, az, 21, az)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	d = -1
	goto b
at:
	ek = 8850955
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 9114892
	Fn12644(m, l0, 0, 1953, ek, 9313322, b+224)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	d = -1
	goto b
as:
	ej = 8850955
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 9115164
	Fn12644(m, l0, 0, 1953, ej, 9313322, b+208)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	d = -1
	goto b
ax:
	ei = 8850955
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 9082654
	Fn12644(m, l0, 0, 1953, ei, 9313322, b+192)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	d = -1
	goto b
aq:
	eh = 8850955
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 9115184
	Fn12644(m, l0, 0, 1953, eh, 9313322, b+176)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	d = -1
	goto b
aw:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eg == 0 {
		f = q
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 4294967296
	iE = Fn12645(m, l0, eg)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	f = iE
	goto c
av:
	if e == 0 {
		f = q
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if in == 0 {
		f = q
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ip == 2 {
		goto a3
	}
	ed = 9225754
a4:
	iq = Fn12618(m, io, ed)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ee != 0 {
		goto a5
	}
a6:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if iz == 0 {
		goto a7
	}
	iC = Fn12618(m, ef, 9154651)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	f = q
	goto c
au:
	if e == 0 {
		f = q
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hY == 2 {
		goto a8
	}
	ea = 9137938
a9:
	hZ = Fn12618(m, hX, ea)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h3 = Fn12618(m, h1, h2)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eb == 0 {
		goto Y
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if h5 == 0 {
		goto Y
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h7 = Fn12618(m, h6, 9298503)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bB = Fn12651(m, h9, 2)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if bB == 0 {
		goto ba
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	id = Fn12618(m, ic, bB)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[ig].(func(*base.Module, int32))(m, bB)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
Y:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ii == 0 {
		goto bb
	}
	il = Fn12618(m, ec, 9154474)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	f = q
	goto c
ar:
	if e == 0 {
		f = q
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d7 == 0 {
		f = q
		goto c
	}
	aa = Fn12651(m, d7, 3)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if aa != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aw = 0
	Fn12202(m, aw, aw, aw, 21, aw)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if aa != 0 {
		goto bd
	}
	d9 = -1
be:
	f = d9
	goto c
ap:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cI != 0 {
		goto bf
	}
bg:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am == 0 {
		goto bh
	}
	gI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(am)))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cZ = gJ
	c0 = gI
	c1 = gK
bi:
	if e == 0 {
		goto bj
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c2 != 0 {
		goto bk
	}
bl:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gM = Fn12618(m, gL, 9155420)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c3 == 0 {
		goto Z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if c4 == 0 {
		goto bm
	}
	c5 = Fn27955(m, c4)
	a = m.M
	c6 = 0
	if c6 < c5 {
		goto bn
	}
	c7 = c6
bo:
	c8 = c7
bp:
	if c8 <= 0 {
		goto Z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	gR = Fn12618(m, gO, gQ)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gU = Fn12618(m, gT, 9158226)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
Z:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gY = Fn12618(m, gW, gX)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	a5 = c2
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g0 != 1 {
		goto br
	}
	if c9 != 1 {
		goto bs
	}
	g = Fn12518(m, 0, 8845)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if g == 0 {
		goto bt
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dA == dz {
		goto X
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if dB == 0 {
		goto X
	}
	dC = 0
	v = dB
	bk = 4
	X = dC
	dD = dC
bu:
	dE = 8472333
	if v == dE {
		goto bv
	}
	if v == 0 {
		goto bw
	}
	bl = v
	bm = dE
bx:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if dF != hw {
		goto by
	}
	dG = 1
	if dF != 0 {
		bl = bl + dG
		bm = bm + dG
		goto bx
	}
	as = 1
t:
	if as == 0 {
		goto bz
	}
bA:
	dK = 0
	bp = 1
bB:
	w = Fn12479(m, c, dK)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if w == 0 {
		Z = X
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dL = 8708488
	if bq == dL {
		goto bC
	}
	if bq == 0 {
		goto bD
	}
	br = bq
	bs = dL
bE:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if dM != hz {
		goto bF
	}
	dN = 1
	if dM != 0 {
		br = br + dN
		bs = bs + dN
		goto bE
	}
	au = 1
v:
	if au != 0 {
		goto bG
	}
bH:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dR != 0 {
		goto bI
	}
bJ:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	hF = Fn12648(m, hE, w)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bx == 0 {
		goto bK
	}
	if bw == 0 {
		goto k
	}
	dS = bw
bL:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if Y <= dT {
		goto bM
	}
	dX = dS
	dY = bx
	bA = dT
bN:
	*(*int32)(unsafe.Add(a, uint32(n))) = bA + 1
	dZ = bA << 2
	*(*int32)(unsafe.Add(a, uint32(dX+dZ))) = c
	*(*int32)(unsafe.Add(a, uint32(dZ+dY))) = w
k:
	if hF == 0 {
		goto bO
	}
bP:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d0 == 0 {
		goto bQ
	}
	d1 = Fn27955(m, d0)
	a = m.M
	d2 = 0
	if d2 < d1 {
		goto bR
	}
	d3 = d2
bS:
	d4 = d3
bT:
	if d4 != 0 {
		goto bU
	}
	d5 = 1
bV:
	Z = d5
u:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(hP+bk)))
	if d6 != 0 {
		v = d6
		bk = bk + 4
		X = Z
		dD = bp
		goto bu
	}
	aA = Z
	bD = base.B2i32(bp != 0)
	goto U
bf:
	ak = cI
bW:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if cJ == 0 {
		goto bX
	}
	cK = Fn27955(m, cJ)
	a = m.M
	cL = 0
	if cL < cK {
		goto bY
	}
	cM = cL
bZ:
	cN = cM
b0:
	if 0 < cN {
		goto b1
	}
b2:
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cX != 0 {
		ak = cX
		goto bW
	}
	goto bg
bX:
	cN = 0
	goto b0
bY:
	cM = cK
	goto bZ
b1:
	gy = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gz = Fn12494(m, gy, b+232)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cO == 0 {
		goto b3
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cQ == 0 {
		goto b4
	}
	cR = Fn27955(m, cQ)
	a = m.M
	cS = 0
	if cS < cR {
		goto b5
	}
	cT = cS
b6:
	cU = cT
b7:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cU == 0 {
		goto b8
	}
	Fn12496(m, cV)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto b2
b3:
	cP = -1
	if gz < 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8726643
	Fn12644(m, l0, c, 91, 0, 8580213, b+144)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	d = cP
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	al = 0
	Fn12202(m, al, al, al, 21, al)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	d = cP
	goto b
b4:
	cU = 0
	goto b7
b5:
	cT = cR
	goto b6
b8:
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	Fn12644(m, l0, 0, 1955, cW, 9313352, b+160)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn12496(m, gE)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	d = -1
	goto b
bh:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	Fn12644(m, T, T, 115, T, 9303953, b+128)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cY = 0
	cZ = T
	c0 = cY
	c1 = cY
	goto bi
bj:
	a5 = 0
	goto bq
bk:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 1
	goto bl
bm:
	c8 = 0
	goto bp
bn:
	c7 = c5
	goto bo
br:
	if c9 != 1 {
		goto ca
	}
	D = Fn12518(m, 0, 8845)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if D == 0 {
		goto a2
	}
	an = 0
	ao = c
cb:
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if g3 == 1 {
		goto cc
	}
	dy = an
cd:
	if e == 0 {
		goto w
	}
	if dy != 0 {
		goto w
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cC
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ho = Fn12648(m, hn, b+232)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 0 {
		goto w
	}
	hq = Fn12649(m, b+232, l0)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
w:
	Fn12528(m, D, 8846, l0)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	aL = D
	goto i
ca:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	Fn12644(m, l0, a6, 115, a6, 9303953, b+112)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	d = -1
	goto b
cc:
	da = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if da != 0 {
		goto ce
	}
	bi = an
cf:
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if dx != 0 {
		an = bi
		ao = dx
		goto cb
	}
	dy = bi
	goto cd
ce:
	r = da
	U = an
cg:
	g4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g5 = Fn12479(m, c, g4)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if g5 != r {
		W = U
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	db = 8708488
	if a7 == db {
		goto ch
	}
	if a7 == 0 {
		goto ci
	}
	a8 = a7
	a9 = db
cj:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if dc != g7 {
		goto ck
	}
	dd = 1
	if dc != 0 {
		a8 = a8 + dd
		a9 = a9 + dd
		goto cj
	}
	ap = 1
y:
	if ap != 0 {
		goto cl
	}
cm:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dh != 0 {
		goto cn
	}
co:
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	hd = Fn12648(m, hc, r)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	be = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if be == 0 {
		goto cp
	}
	if bd == 0 {
		goto l
	}
	di = bd
cq:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if V <= dj {
		goto cr
	}
	dn = be
	do = di
	bh = dj
cs:
	*(*int32)(unsafe.Add(a, uint32(l))) = bh + 1
	dp = bh << 2
	*(*int32)(unsafe.Add(a, uint32(do+dp))) = c
	*(*int32)(unsafe.Add(a, uint32(dp+dn))) = r
l:
	if hd == 0 {
		goto ct
	}
cu:
	dq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if dq == 0 {
		goto cv
	}
	dr = Fn27955(m, dq)
	a = m.M
	ds = 0
	if ds < dr {
		goto cw
	}
	dt = ds
cx:
	du = dt
cy:
	if du != 0 {
		goto cz
	}
	dv = 1
cA:
	W = dv
x:
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if dw != 0 {
		r = dw
		U = W
		goto cg
	}
	bi = W
	goto cf
ch:
	ap = 1
	goto y
ci:
	ap = 0
	goto y
ck:
	ap = 0
	goto y
cl:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	de = 8873668
	if ba == de {
		goto cB
	}
	if ba == 0 {
		goto cC
	}
	bb = ba
	bc = de
cD:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if df != g8 {
		goto cE
	}
	dg = 1
	if df != 0 {
		bb = bb + dg
		bc = bc + dg
		goto cD
	}
	aq = 1
z:
	if aq != 0 {
		W = U
		goto x
	}
	goto cm
cB:
	aq = 1
	goto z
cC:
	aq = 0
	goto z
cE:
	aq = 0
	goto z
cn:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ha = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, g9, r, c)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if ha == 0 {
		W = U
		goto x
	}
	goto co
cp:
	if bd != 0 {
		goto l
	}
	di = 0
	goto cq
cr:
	if V <= 0 {
		goto cF
	}
	if 268435455 < uint32(V) {
		u = D
		goto e
	}
	dk = 1
	bf = int32(uint32(V+dk)>>(uint(dk)%32)) + V
cG:
	dl = bf << 2
	hf = *(*int32)(unsafe.Add(a, _consts[14]))
	dm = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, be, dl)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if dm == 0 {
		u = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dm
	hh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hi = *(*int32)(unsafe.Add(a, _consts[14]))
	bg = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, hh, dl)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if bg == 0 {
		u = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bg
	hk = *(*int32)(unsafe.Add(a, uint32(l)))
	hl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dn = hl
	do = bg
	bh = hk
	goto cs
cF:
	bf = 16
	goto cG
ct:
	Fn12521(m, D, r)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto cu
cv:
	du = 0
	goto cy
cw:
	dt = dr
	goto cx
cz:
	dv = U
	goto cA
bs:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	Fn12644(m, l0, bj, 115, bj, 9303953, b+96)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	d = -1
	goto b
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	ar = 0
	Fn12202(m, ar, ar, ar, 21, ar)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	d = -1
	goto b
bv:
	as = 1
	goto t
bw:
	as = 0
	goto t
by:
	as = 0
	goto t
bz:
	dH = 9355702
	if v == dH {
		goto cH
	}
	if v == 0 {
		goto cI
	}
	bn = v
	bo = dH
cJ:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if dI != hx {
		goto cK
	}
	dJ = 1
	if dI != 0 {
		bn = bn + dJ
		bo = bo + dJ
		goto cJ
	}
	at = 1
A:
	if at == 0 {
		dK = v
		bp = dD
		goto bB
	}
	goto bA
cH:
	at = 1
	goto A
cI:
	at = 0
	goto A
cK:
	at = 0
	goto A
bC:
	au = 1
	goto v
bD:
	au = 0
	goto v
bF:
	au = 0
	goto v
bG:
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dO = 8873668
	if bt == dO {
		goto cL
	}
	if bt == 0 {
		goto cM
	}
	bu = bt
	bv = dO
cN:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dP != hA {
		goto cO
	}
	dQ = 1
	if dP != 0 {
		bu = bu + dQ
		bv = bv + dQ
		goto cN
	}
	av = 1
B:
	if av != 0 {
		Z = X
		goto u
	}
	goto bH
cL:
	av = 1
	goto B
cM:
	av = 0
	goto B
cO:
	av = 0
	goto B
bI:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hC = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, hB, w, c)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC == 0 {
		Z = X
		goto u
	}
	goto bJ
bK:
	if bw != 0 {
		goto k
	}
	dS = 0
	goto bL
bM:
	if Y <= 0 {
		goto cP
	}
	if 268435455 < uint32(Y) {
		u = g
		goto e
	}
	dU = 1
	by = int32(uint32(Y+dU)>>(uint(dU)%32)) + Y
cQ:
	dV = by << 2
	hH = *(*int32)(unsafe.Add(a, _consts[14]))
	dW = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, bx, dV)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if dW == 0 {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dW
	hJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	hK = *(*int32)(unsafe.Add(a, _consts[14]))
	bz = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, hJ, dV)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if bz == 0 {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bz
	hM = *(*int32)(unsafe.Add(a, uint32(n)))
	hN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dX = bz
	dY = hN
	bA = hM
	goto bN
cP:
	by = 16
	goto cQ
bO:
	Fn12521(m, g, w)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto bP
bQ:
	d4 = 0
	goto bT
bR:
	d3 = d1
	goto bS
bU:
	d5 = X
	goto bV
bc:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hS = Fn12618(m, hR, aa)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[hU].(func(*base.Module, int32))(m, aa)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if aa != 0 {
		goto cR
	}
	d8 = -1
cS:
	f = d8
	goto c
cR:
	d8 = 0
	goto cS
bd:
	d9 = 0
	goto be
a8:
	ea = 9137937
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	ax = 0
	Fn12202(m, ax, ax, ax, 21, ax)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	d = -1
	goto b
bb:
	ij = Fn12618(m, ec, 9335944)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	f = q
	goto c
a3:
	ed = 9225753
	goto a4
a5:
	bC = Fn12651(m, ee, 1)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if bC == 0 {
		goto cT
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iv = Fn12618(m, iu, bC)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[ix].(func(*base.Module, int32))(m, bC)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto a6
cT:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	ay = 0
	Fn12202(m, ay, ay, ay, 21, ay)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	d = -1
	goto b
a7:
	iA = Fn12618(m, ef, 9336231)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	f = q
	goto c
aF:
	eo = 1
	ep = Fn12479(m, c, 0)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if ep == 0 {
		aD = aA
		aE = eo
		goto W
	}
	x = ep
	bE = eo
	goto aG
aH:
	aB = 1
	goto r
aI:
	aB = 0
	goto r
aK:
	aB = 0
	goto r
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	et = 8873668
	if bI == et {
		goto cU
	}
	if bI == 0 {
		goto cV
	}
	bJ = bI
	bK = et
cW:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if eu != iO {
		goto cX
	}
	ev = 1
	if eu != 0 {
		bJ = bJ + ev
		bK = bK + ev
		goto cW
	}
	aC = 1
C:
	if aC != 0 {
		aD = aA
		aE = bE
		goto W
	}
	goto aM
cU:
	aC = 1
	goto C
cV:
	aC = 0
	goto C
cX:
	aC = 0
	goto C
aN:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iQ = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, iP, x, c)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ == 0 {
		goto V
	}
	goto aO
aP:
	if bL != 0 {
		goto j
	}
	ex = 0
	goto aQ
aR:
	if ab <= 0 {
		goto cY
	}
	if 268435455 < uint32(ab) {
		u = g
		goto e
	}
	ez = 1
	bN = int32(uint32(ab+ez)>>(uint(ez)%32)) + ab
cZ:
	eA = bN << 2
	iW = *(*int32)(unsafe.Add(a, _consts[14]))
	eB = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, bM, eA)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if eB == 0 {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eB
	iY = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iZ = *(*int32)(unsafe.Add(a, _consts[14]))
	bO = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, iY, eA)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if bO == 0 {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bO
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	i2 = *(*int32)(unsafe.Add(a, uint32(o)))
	eC = bO
	eD = i1
	bP = i2
	goto aS
cY:
	bN = 16
	goto cZ
aT:
	eJ = 0
	goto aW
aU:
	eI = eG
	goto aV
aX:
	eK = aA
	goto aY
aZ:
	s = eL
	H = aD
	I = aE
c0:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if bQ == 0 {
		K = H
		L = I
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	eM = 8708488
	if bR == eM {
		goto c1
	}
	if bR == 0 {
		goto c2
	}
	bS = bR
	bT = eM
c3:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eN != i3 {
		goto c4
	}
	eO = 1
	if eN != 0 {
		bS = bS + eO
		bT = bT + eO
		goto c3
	}
	aF = 1
D:
	if aF != 0 {
		goto c5
	}
c6:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eS != 0 {
		goto c7
	}
c8:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i9 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	ja = Fn12652(m, i8, i9, l0)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+36))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		J = aH
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bY == 0 {
		goto c9
	}
	if bX == 0 {
		J = aH
		goto E
	}
	eT = bX
da:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if ac <= eU {
		goto db
	}
	eY = bY
	eZ = eT
	b1 = eU
dc:
	e0 = b1 << 2
	*(*int32)(unsafe.Add(a, uint32(eY+e0))) = aH
	*(*int32)(unsafe.Add(a, uint32(p))) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(eZ+e0))) = c
	jj = *(*int32)(unsafe.Add(a, uint32(s)+36))
	J = jj
E:
	if e == 0 {
		b2 = J
		goto aa
	}
	if ja != 0 {
		b2 = J
		goto aa
	}
	Fn12521(m, g, J)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(s)+36))
	b2 = jl
aa:
	e1 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if e1 == 0 {
		goto dd
	}
	e2 = Fn27955(m, e1)
	a = m.M
	e3 = 0
	if e3 < e2 {
		goto de
	}
	e4 = e3
df:
	e5 = e4
dg:
	if e5 != 0 {
		goto dh
	}
	e6 = 1
di:
	K = e6
	L = I
m:
	fj = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if fj != 0 {
		s = fj
		H = K
		I = L
		goto c0
	}
	b3 = K
	fk = L
	goto a0
ab:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if e7 == 0 {
		K = H
		L = I
		goto m
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if e8 == 0 {
		goto dj
	}
	e9 = Fn27955(m, e8)
	a = m.M
	fa = 0
	if fa < e9 {
		goto dk
	}
	fb = fa
dl:
	fc = fb
dm:
	if fc != 0 {
		K = H
		L = I
		goto m
	}
	jm = *(*int32)(unsafe.Add(a, uint32(s)+36))
	fd = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	if fd == 0 {
		goto dn
	}
	fe = Fn27955(m, fd)
	a = m.M
	ff = 0
	if ff < fe {
		goto do
	}
	fg = ff
dp:
	fh = fg
dq:
	if fh != 0 {
		goto dr
	}
	fi = 1
ds:
	K = H
	L = fi
	goto m
c1:
	aF = 1
	goto D
c2:
	aF = 0
	goto D
c4:
	aF = 0
	goto D
c5:
	bU = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	eP = 8873668
	if bU == eP {
		goto dt
	}
	if bU == 0 {
		goto du
	}
	bV = bU
	bW = eP
dv:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if eQ != i4 {
		goto dw
	}
	eR = 1
	if eQ != 0 {
		bV = bV + eR
		bW = bW + eR
		goto dv
	}
	aG = 1
F:
	if aG != 0 {
		goto ab
	}
	goto c6
dt:
	aG = 1
	goto F
du:
	aG = 0
	goto F
dw:
	aG = 0
	goto F
c7:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i6 = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, i5, s, c)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i6 == 0 {
		goto ab
	}
	goto c8
c9:
	if bX != 0 {
		J = aH
		goto E
	}
	eT = 0
	goto da
db:
	if ac <= 0 {
		goto dx
	}
	if 268435455 < uint32(ac) {
		goto q
	}
	eV = 1
	bZ = int32(uint32(ac+eV)>>(uint(eV)%32)) + ac
dy:
	eW = bZ << 2
	jc = *(*int32)(unsafe.Add(a, _consts[14]))
	eX = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, bY, eW)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if eX == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = eX
	je = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jf = *(*int32)(unsafe.Add(a, _consts[14]))
	b0 = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, je, eW)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if b0 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b0
	jh = *(*int32)(unsafe.Add(a, uint32(p)))
	ji = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eY = ji
	eZ = b0
	b1 = jh
	goto dc
dx:
	bZ = 16
	goto dy
dd:
	e5 = 0
	goto dg
de:
	e4 = e2
	goto df
dh:
	e6 = H
	goto di
dj:
	fc = 0
	goto dm
dk:
	fb = e9
	goto dl
dn:
	fh = 0
	goto dq
do:
	fg = fe
	goto dp
dr:
	fi = I
	goto ds
a1:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jo = Fn12652(m, jn, b+232, l0)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if jo != 0 {
		goto s
	}
	jq = Fn12649(m, b+232, l0)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	Fn12528(m, g, 8846, l0)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	aL = g
	goto i
aE:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn12644(m, aM, aM, 115, aM, 9303953, b+80)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto p
az:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	Fn12644(m, l0, b5, 115, b5, 9303953, b - -64)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	d = -1
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aN = 0
	Fn12202(m, aN, aN, aN, 21, aN)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	d = -1
	goto b
f:
	if Q == 0 {
		goto dz
	}
	f5 = Q
dA:
	Fn12521(m, j, f5)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
dB:
	if R == 0 {
		goto dC
	}
	ai = R
dD:
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if kt == 0 {
		goto dE
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0)))
	kw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cx = Fn12422(m, kv, kw, 1)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if cx == 0 {
		goto g
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	f7 = *(*int32)(unsafe.Add(a, uint32(ky)+20))
	if f7 == 0 {
		G = cx
		goto ac
	}
	S = f7
	C = cx
dF:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f8 == 0 {
		a0 = C
		goto ad
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(S)+20))
	kB = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, kz, S, kA)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if kB != 0 {
		a0 = C
		goto ad
	}
	f9 = Fn12483(m, S, 8801599, 8873668)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if f9 != 0 {
		goto dG
	}
	cz = C
dH:
	gf = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if gf != 0 {
		S = gf
		C = cz
		goto dF
	}
	a0 = cz
ad:
	if a0 != 0 {
		G = a0
		goto ac
	}
	gj = 0
dI:
	kV = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[kV].(func(*base.Module, int32))(m, gj)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	h = i
	goto d
ae:
	Fn12521(m, j, f2)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	Q = f1
	R = f3
	goto f
af:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fX == 0 {
		Q = O
		R = P
		goto f
	}
	ah = fX
dJ:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fY == 0 {
		Q = O
		R = P
		goto f
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	kk = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, ki, ah, kj)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk != 0 {
		Q = O
		R = P
		goto f
	}
	fZ = Fn12483(m, ah, 8764604, 8873668)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if fZ != 0 {
		f1 = O
		f2 = fZ
		f3 = P
		goto ae
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if f0 != 0 {
		ah = f0
		goto dJ
	}
	Q = O
	R = P
	goto f
G:
	Fn12528(m, j, 8848, l0)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	Fn12427(m, 0)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	Fn12522(m, j)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto R
aD:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fC != 0 {
		goto dK
	}
	fW = 0
	if e != 0 {
		O = fW
		P = fW
		goto af
	}
	goto G
aC:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fz == 0 {
		h = i
		goto d
	}
	aS = fz
dL:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fA != 0 {
		goto dM
	}
dN:
	Fn12521(m, j, aS)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
dO:
	fB = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if fB != 0 {
		aS = fB
		goto dL
	}
	h = i
	goto d
aB:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fl != 0 {
		goto dP
	}
dQ:
	if e == 0 {
		goto G
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b6 == 0 {
		h = i
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fo == 0 {
		h = i
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	jR = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, jP, b6, jQ)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if jR != 0 {
		h = i
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fp == 0 {
		h = i
		goto d
	}
	aP = fp
dR:
	jT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if jT != 1 {
		h = i
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	if fq != 0 {
		goto dS
	}
dT:
	fy = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if fy != 0 {
		aP = fy
		goto dR
	}
	h = i
	goto d
dP:
	aO = fl
dU:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fm != 0 {
		goto dV
	}
dW:
	Fn12521(m, j, aO)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
dX:
	fn = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if fn != 0 {
		aO = fn
		goto dU
	}
	goto dQ
dV:
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jM = m.T0[fm].(func(*base.Module, int32, int32, int32) int32)(m, jL, aO, c)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if jM == 0 {
		goto dX
	}
	goto dW
dS:
	ae = fq
dY:
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	if b7 == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	fr = 8708488
	if b8 == fr {
		goto dZ
	}
	if b8 == 0 {
		goto d0
	}
	b9 = b8
	ca = fr
d1:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fs != jU {
		goto d2
	}
	ft = 1
	if fs != 0 {
		b9 = b9 + ft
		ca = ca + ft
		goto d1
	}
	aQ = 1
H:
	if aQ == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	fu = 8873668
	if cb == fu {
		goto d3
	}
	if cb == 0 {
		goto d4
	}
	cc = cb
	cd = fu
d5:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fv != jV {
		goto d6
	}
	fw = 1
	if fv != 0 {
		cc = cc + fw
		cd = cd + fw
		goto d5
	}
	aR = 1
I:
	if aR == 0 {
		goto n
	}
	jW = Fn12520(m, j, ae)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 0 {
		goto n
	}
	Fn12521(m, j, ae)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
n:
	fx = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if fx != 0 {
		ae = fx
		goto dY
	}
	goto dT
dZ:
	aQ = 1
	goto H
d0:
	aQ = 0
	goto H
d2:
	aQ = 0
	goto H
d3:
	aR = 1
	goto I
d4:
	aR = 0
	goto I
d6:
	aR = 0
	goto I
dM:
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j0 = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, jZ, aS, c)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 == 0 {
		goto dO
	}
	goto dN
dK:
	ce = 0
	k = fC
	y = ce
	E = ce
	t = ce
d7:
	if e == 0 {
		goto J
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cf == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	fD = 8708488
	if cg == fD {
		goto d8
	}
	if cg == 0 {
		goto d9
	}
	ch = cg
	ci = fD
ea:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if fE != j3 {
		goto eb
	}
	fF = 1
	if fE != 0 {
		ch = ch + fF
		ci = ci + fF
		goto ea
	}
	aT = 1
K:
	if aT == 0 {
		goto J
	}
	cj = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	fG = 8873668
	if cj == fG {
		goto ec
	}
	if cj == 0 {
		goto ed
	}
	ck = cj
	cl = fG
ee:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if fH != j4 {
		goto ef
	}
	fI = 1
	if fH != 0 {
		ck = ck + fI
		cl = cl + fI
		goto ee
	}
	aU = 1
L:
	if aU != 0 {
		goto eg
	}
J:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fJ == 0 {
		aX = y
		aY = t
		goto o
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j6 = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, j5, k, c)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 0 {
		aX = y
		aY = t
		goto o
	}
	z = y
	A = E
	B = t
h:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if fV != 0 {
		k = fV
		y = z
		E = A
		t = B
		goto d7
	}
	if e == 0 {
		goto G
	}
	if A != 0 {
		f1 = z
		f2 = A
		f3 = B
		goto ae
	}
	O = z
	P = B
	goto af
o:
	Fn12521(m, j, k)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	z = aX
	A = E
	B = aY
	goto h
eg:
	if E != 0 {
		goto ag
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fK = 8764604
	if cm == fK {
		goto eh
	}
	if cm == 0 {
		goto ei
	}
	cn = cm
	co = fK
ej:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if fL != j8 {
		goto ek
	}
	fM = 1
	if fL != 0 {
		cn = cn + fM
		co = co + fM
		goto ej
	}
	aV = 1
M:
	if aV == 0 {
		goto ag
	}
	z = y
	A = k
	B = t
	goto h
d8:
	aT = 1
	goto K
d9:
	aT = 0
	goto K
eb:
	aT = 0
	goto K
ec:
	aU = 1
	goto L
ed:
	aU = 0
	goto L
ef:
	aU = 0
	goto L
ag:
	if y == 0 {
		goto el
	}
	if t != 0 {
		af = y
		ag = t
		goto ah
	}
	cs = y
em:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fR = 8801599
	if ct == fR {
		goto en
	}
	if ct == 0 {
		goto eo
	}
	cu = ct
	cv = fR
ep:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if fS != ka {
		goto eq
	}
	fT = 1
	if fS != 0 {
		cu = cu + fT
		cv = cv + fT
		goto ep
	}
	aW = 1
N:
	if aW != 0 {
		goto er
	}
	af = cs
	ag = 0
ah:
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fU == 0 {
		aX = af
		aY = ag
		goto o
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kc = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, kb, k, c)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == 0 {
		z = af
		A = E
		B = ag
		goto h
	}
	aX = af
	aY = ag
	goto o
eh:
	aV = 1
	goto M
ei:
	aV = 0
	goto M
ek:
	aV = 0
	goto M
ai:
	if N != 0 {
		goto es
	}
	af = 0
	ag = t
	goto ah
el:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fN = 8874456
	if cp == fN {
		goto et
	}
	if cp == 0 {
		goto eu
	}
	cq = cp
	cr = fN
ev:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if fO != j9 {
		goto ew
	}
	fP = 1
	if fO != 0 {
		cq = cq + fP
		cr = cr + fP
		goto ev
	}
	N = 1
O:
	if N != 0 {
		goto ai
	}
	if t != 0 {
		goto ai
	}
	if N != 0 {
		goto ex
	}
	fQ = 0
ey:
	cs = fQ
	goto em
et:
	N = 1
	goto O
eu:
	N = 0
	goto O
ew:
	N = 0
	goto O
ex:
	fQ = k
	goto ey
en:
	aW = 1
	goto N
eo:
	aW = 0
	goto N
eq:
	aW = 0
	goto N
er:
	z = cs
	A = E
	B = k
	goto h
es:
	z = k
	A = E
	B = t
	goto h
dz:
	ko = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f4 = Fn12655(m, l0, ko, 8874456)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if f4 == 0 {
		goto dB
	}
	f5 = f4
	goto dA
dC:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f6 = Fn12655(m, l0, kr, 8801599)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if f6 == 0 {
		h = i
		goto d
	}
	ai = f6
	goto dD
dE:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cw
	Fn12644(m, l0, cw, 115, cw, 9303953, b+32)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	h = i
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	a3 = 0
	Fn12202(m, a3, a3, a3, 21, a3)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	h = i
	goto d
ez:
	kX = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	a2 = Fn12425(m, 0, kX, 8801599, G)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	kZ = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[kZ].(func(*base.Module, int32))(m, G)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if a2 == 0 {
		goto g
	}
	Fn12521(m, j, a2)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = 0
	h = a2
	goto d
ac:
	gg = 9355702
	if G == gg {
		goto eA
	}
	if G == 0 {
		goto eB
	}
	cA = G
	cB = gg
eC:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gh != kU {
		goto eD
	}
	gi = 1
	if gh != 0 {
		cA = cA + gi
		cB = cB + gi
		goto eC
	}
	a1 = 1
P:
	if a1 == 0 {
		goto ez
	}
	gj = G
	goto dI
dG:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	kF = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	F = Fn12422(m, kE, kF, 1)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if F == 0 {
		goto eE
	}
	if F == 0 {
		goto eF
	}
	ga = Fn27955(m, F)
	a = m.M
	gb = 0
	if gb < ga {
		goto eG
	}
	gc = gb
eH:
	cy = gc
eI:
	if cy < 2 {
		aZ = F
		goto Q
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(F+cy-2))))
	if kJ != 46 {
		aZ = F
		goto Q
	}
	gd = Fn12636(m, F, 9215187)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if gd != 0 {
		aZ = gd
		goto Q
	}
	kL = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[kL].(func(*base.Module, int32))(m, C)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto g
eE:
	kH = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[kH].(func(*base.Module, int32))(m, C)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto g
Q:
	ge = Fn12513(m, C, aZ, b+232)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[kO].(func(*base.Module, int32))(m, aZ)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[kQ].(func(*base.Module, int32))(m, C)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if ge != 0 {
		goto eJ
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cz = kT
	goto dH
eF:
	cy = 0
	goto eI
eG:
	gc = ga
	goto eH
eJ:
	if ge < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8726591
	Fn12644(m, l0, S, 91, 0, 8580213, b+48)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	h = i
	goto d
eA:
	a1 = 1
	goto P
eB:
	a1 = 0
	goto P
eD:
	a1 = 0
	goto P
S:
	if e == 0 {
		goto aj
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lc = Fn12618(m, lb, 9212657)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gl == 0 {
		goto ak
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	if gm == 0 {
		goto eK
	}
	gn = Fn27955(m, gm)
	a = m.M
	gp = 0
	if gp < gn {
		goto eL
	}
	gq = gp
eM:
	gr = gq
eN:
	if gr <= 0 {
		goto ak
	}
	le = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	lh = Fn12618(m, le, lg)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lk = Fn12618(m, lj, 9158226)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
ak:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lo = Fn12618(m, lm, ln)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lr = Fn12618(m, lq, 9154849)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if a5 == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a5
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a4 == 0 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cZ
	f = 0
	goto c
eK:
	gr = 0
	goto eN
eL:
	gq = gn
	goto eM
eO:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn12644(m, aj, aj, 115, aj, 9303953, b+16)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	f = aj
	goto c
}
func Fn13109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, a1, cz, cA, hz, hA, a2, cB, a3, cC, cD, hB, ab, cE, a4, cF int32
	var cG, hC, hD, a5, cH, a6, cI, cJ, hE, ac, cK, a7, cL, hF, hG, z int32
	var hH, hI, ad, cM, ae, K, a8, cN, a9, cO, cP, cQ, cR, hJ, ba, hK int32
	var cS, cT, bb, u, hL, hM, hN, cU, cV, hO, e, hP, cW, cX, cY, bc int32
	var j, cZ, c0, hQ, bd, hR, hS, hT, hU, c1, c2, hV, af, c3, hW, hX int32
	var hY, hZ, c4, c5, h0, c6, h, h1, h2, ag, c7, ah, c8, be, k, c9 int32
	var da, h3, bf, h4, h5, h6, h7, db, dc, h8, ai, dd, h9, ia, ib, ic int32
	var de, df, id, dg, dh, di, dj, dk, ie, dl, dm, dn, do, dp, dq, ig int32
	var A, ih, aj, dr, ds, bg, l, dt, du, ii, bh, ij, ik, il, im, dv int32
	var dw, in, ak, dx, io, ip, iq, ir, dy, dz, is, dA, dB, dC, dD, dE int32
	var it, dF, dG, dH, dI, dJ, dK, iu, dL, dM, dN, dO, iv, iw, ix, f int32
	var iy, dP, dQ, dR, bi, n, dS, dT, iz, bj, iA, iB, iC, iD, dU, dV int32
	var iE, al, dW, iF, iG, iH, iI, dX, dY, iJ, dZ, i, iK, am, d0, an int32
	var d1, bk, o, d2, d3, iL, bl, iM, iN, iO, iP, d4, d5, iQ, ao, d6 int32
	var iR, iS, iT, iU, d7, d8, iV, d9, ea, eb, ec, iW, ed, ee, ef, eg int32
	var eh, ei, ej, iX, B, iY, ap, ek, el, bm, p, em, en, iZ, bn, i0 int32
	var i1, i2, i3, eo, ep, i4, aq, eq, i5, i6, i7, i8, er, es, i9, et int32
	var eu, ev, ew, ja, ex, ey, ez, eA, eB, eC, eD, jb, eE, eF, eG, eH int32
	var jc, jd, je, eI, eJ, jf, jg, eK, eL, s, jh, eM, eN, eO, bo, q int32
	var eP, eQ, ji, bp, jj, jk, jl, jm, eR, eS, jn, ar, eT, jo, jp, jq int32
	var jr, eU, eV, js, eW, C, jt, ju, eX, eY, as, eZ, bq, r, e0, e1 int32
	var jv, br, jw, jx, jy, jz, e2, e3, jA, at, e4, jB, jC, jD, jE, e5 int32
	var e6, jF, e7, e8, e9, fa, fb, jG, fc, fd, fe, ff, fg, fh, fi, jH int32
	var fj, au, jI, jJ, fk, fl, jK, av, fm, jL, aw, bs, ax, fn, fo, ay int32
	var jM, fp, fq, jN, fr, jO, fs, ft, fu, jP, fv, bt, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, jQ, c, jR, d, bu, bv, fG, jS, fH, L int32
	var fI, fJ, bw, bx, N, by, fK, fL, fM, fN, jT, v, O, bz, fO, fP int32
	var fQ, bA, bB, az, aA, fR, aB, jU, fS, fT, P, fU, fV, fW, bC, bD int32
	var bE, fX, jV, bF, D, fY, bG, bH, Q, bI, fZ, f0, f1, f2, jW, w int32
	var f3, bJ, E, bK, bL, aC, f4, f5, f6, f7, f8, f9, ga, gb, gc, jX int32
	var gd, bM, aD, R, bN, ge, gf, gg, bO, bP, aE, bQ, bR, gh, gi, aF int32
	var jY, gj, bS, gk, S, gl, gm, gn, bT, bU, bV, gp, jZ, aG, x, T int32
	var bW, gq, gr, gs, bX, bY, aH, aI, gt, aJ, j0, gu, gv, U, gw, gx int32
	var gy, bZ, b0, b1, gz, j1, b2, F, V, b3, gA, gB, gC, b4, b5, aK int32
	var b6, b7, gD, gE, aL, j2, gF, b8, gG, W, gH, gI, gJ, b9, ca, cb int32
	var gK, j3, aM, y, X, aN, gL, G, aO, gM, aP, H, aQ, cc, gN, gO int32
	var gP, gQ, aR, aS, gR, gS, j4, gT, aT, gU, gV, j5, gW, gX, j6, Y int32
	var aU, I, gY, gZ, g0, g1, g2, cd, j7, ce, j8, cf, g3, cg, g4, ch int32
	var j9, ci, aV, cj, ck, cl, cm, g5, ka, g6, Z, cn, co, cp, cq, g7 int32
	var kb, g8, aa, kc, kd, g9, ha, hb, ke, hc, hd, he, cr, cs, ct, cu int32
	var kf, hf, hg, hh, hi, aW, hj, hk, cv, cw, cx, cy, kg, hl, hm, hn int32
	var ho, aX, hp, hq, b, hr, hs, kh, ht, ki, aY, aZ, kj, kk int32
	var kl, km, hu, hv, a0, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, hw float64
	var hx, hy, kx, J, ky, t float64
	var kz, kA float32
	g = -2
	switch l0 - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto ag
	case 2, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		goto ah
	case 3, 4, 5, 6, 7, 8, 9, 10:
		goto ai
	case 11:
		goto aj
	case 12, 13:
		goto ak
	case 14:
		goto al
	default:
		b = g
	case 20, 27:
		goto am
	case 42:
		goto an
	case 43:
		goto ao
	}
a:
	return b
k:
	Fn13094(m, aY)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto b
	}
	Fn13094(m, aZ)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto b
	}
	return -1
y:
	Fn13094(m, ht)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto b
	}
	return -2
z:
	Fn13094(m, hr)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto b
	}
	ht = hs
	goto y
ao:
	if l4 != 44 {
		goto ap
	}
	if l1 == 0 {
		goto aq
	}
	if l5 == 0 {
		b = g
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if hj == hk {
		goto ar
	}
	if uint32(hk) < uint32(hj) {
		goto as
	}
	hq = -1
at:
	b = hq
	goto a
an:
	if l4 != 43 {
		goto au
	}
	if l1 == 0 {
		goto av
	}
	if l5 == 0 {
		b = g
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	he = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if hd == he {
		goto aw
	}
	if uint32(hd) <= uint32(he) {
		goto A
	}
	return 1
al:
	if l4 != 15 {
		goto ax
	}
	if l1 == 0 {
		goto ay
	}
	if l5 == 0 {
		b = g
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if hb == ke {
		goto az
	}
	if hb != 0 {
		goto aA
	}
	hc = -1
aB:
	return hc
ak:
	if 1 < uint32(l4-13) {
		goto aC
	}
	if l1 == 0 {
		goto aD
	}
	if l5 == 0 {
		goto aE
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch kc - 13 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
		b = g
		goto a
	}
am:
	if l1 == 0 {
		goto aH
	}
	if l5 == 0 {
		goto aI
	}
	switch l4 - 21 {
	case 0, 7:
		goto aJ
	default:
		b = g
		goto a
	}
ag:
	if l1 != 0 {
		goto aK
	}
	c = l2
aL:
	if l5 != 0 {
		goto aM
	}
	d = l6
aN:
	switch l4 - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto aO
	default:
		b = g
		goto a
	}
ai:
	if 7 < uint32(l4-4) {
		goto aP
	}
	if l1 == 0 {
		goto aQ
	}
	if l5 == 0 {
		goto aR
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(hL-5867442) < 4283232413 {
		goto aS
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(hM-5867442) < 4283232413 {
		goto aT
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+24)))
	cU = 1
	cV = hN & cU
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if hO&cU != 0 {
		goto aU
	}
	if cV == 0 {
		goto h
	}
	f = Fn13110(m, l5, float64(0))
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto b
	}
	if f == 0 {
		goto aV
	}
	dP = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dR = dQ & 15
	if uint32(dR) <= uint32(dP) {
		goto aW
	}
	bi = dR
aX:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n <= 0 {
		goto aY
	}
	al = n - 1
	dW = 100
	iF = base.I32_div_u_s(al, dW)
	iG = base.I32_div_u_s(al, int32(400))
	iH = base.I32_rem_u_s(n, dW)
	if n&3 == 0 {
		goto aZ
	}
a0:
	iI = base.I32_rem_u_s(n, int32(400))
	if iI != 0 {
		goto a1
	}
	dX = 23298800
a2:
	dY = dX
a3:
	iJ = *(*int32)(unsafe.Add(a, uint32(dY+bi<<2-4)))
	dZ = int32(uint32(al)>>2) - iF + iG + al*365 + iJ
a4:
	i = Fn13110(m, l1, float64(-50400))
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto b
	}
	if i == 0 {
		ht = f
		goto y
	}
	am = dZ + int32(uint32(dQ)>>4)&31
	d0 = 1
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d1 = an & 15
	if uint32(d1) <= uint32(d0) {
		goto a5
	}
	bk = d1
a6:
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o <= 0 {
		goto a7
	}
	ao = o - 1
	d6 = 100
	iR = base.I32_div_u_s(ao, d6)
	iS = base.I32_div_u_s(ao, int32(400))
	iT = base.I32_rem_u_s(o, d6)
	if o&3 == 0 {
		goto a8
	}
a9:
	iU = base.I32_rem_u_s(o, int32(400))
	if iU != 0 {
		goto ba
	}
	d7 = 23298800
bb:
	d8 = d7
bc:
	iV = *(*int32)(unsafe.Add(a, uint32(d8+bk<<2-4)))
	d9 = int32(uint32(ao)>>2) - iR + iS + ao*365 + iV
bd:
	ea = d9 + int32(uint32(an)>>4)&31
	if ea < am {
		aY = i
		aZ = f
		goto k
	}
	if am != ea {
		eI = i
		eJ = f
		goto B
	}
	kr = *(*float64)(unsafe.Add(a, uint32(i)+16))
	eb = 14
	ec = 63
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	ed = 3
	ee = 4
	ef = 60
	eg = 9
	eh = 31
	ei = 3600
	ks = *(*float64)(unsafe.Add(a, uint32(f)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if base.F64_lt(base.F64_add(kr, base.F64_convert_i32_s((int32(uint32(an)>>(uint(eb)%32))&ec+base.I32_extend16_s(iW<<(uint(ed)%32))>>(uint(ee)%32))*ef+int32(uint32(an)>>(uint(eg)%32))&eh*ei)), base.F64_add(ks, base.F64_convert_i32_s((int32(uint32(ej)>>(uint(eb)%32))&ec+base.I32_extend16_s(iX<<(uint(ed)%32))>>(uint(ee)%32))*ef+int32(uint32(ej)>>(uint(eg)%32))&eh*ei))) != 0 {
		aY = i
		aZ = f
		goto k
	}
	B = Fn13110(m, l1, float64(50400))
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto b
	}
	if B == 0 {
		hr = i
		hs = f
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ek = 1
	el = ap & 15
	if uint32(el) <= uint32(ek) {
		goto be
	}
	bm = el
bf:
	p = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if p <= 0 {
		goto bg
	}
	aq = p - 1
	eq = 100
	i5 = base.I32_div_u_s(aq, eq)
	i6 = base.I32_div_u_s(aq, int32(400))
	i7 = base.I32_rem_u_s(p, eq)
	if p&3 == 0 {
		goto bh
	}
bi:
	i8 = base.I32_rem_u_s(p, int32(400))
	if i8 != 0 {
		goto bj
	}
	er = 23298800
bk:
	es = er
bl:
	i9 = *(*int32)(unsafe.Add(a, uint32(es+bm<<2-4)))
	et = int32(uint32(aq)>>2) - i5 + i6 + aq*365 + i9
bm:
	eu = int32(uint32(ap)>>4)&31 + et
	if am < eu {
		goto bn
	}
	if eu != am {
		goto bo
	}
	kt = *(*float64)(unsafe.Add(a, uint32(B)+16))
	ev = 14
	ew = 63
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(B)+24)))
	ex = 3
	ey = 4
	ez = 60
	eA = 9
	eB = 31
	eC = 3600
	ku = *(*float64)(unsafe.Add(a, uint32(f)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if base.F64_gt(base.F64_add(kt, base.F64_convert_i32_s((int32(uint32(ap)>>(uint(ev)%32))&ew+base.I32_extend16_s(ja<<(uint(ex)%32))>>(uint(ey)%32))*ez+int32(uint32(ap)>>(uint(eA)%32))&eB*eC)), base.F64_add(ku, base.F64_convert_i32_s((int32(uint32(eD)>>(uint(ev)%32))&ew+base.I32_extend16_s(jb<<(uint(ex)%32))>>(uint(ey)%32))*ez+int32(uint32(eD)>>(uint(eA)%32))&eB*eC))) != 0 {
		goto bp
	}
	eE = 2
bq:
	eF = eE
br:
	eG = eF
	eH = 0
bs:
	Fn13094(m, i)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto b
	}
	Fn13094(m, f)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto b
	}
	Fn13094(m, B)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto b
	}
	if eH != 0 {
		goto h
	}
	b = eG
	goto a
aj:
	if l4 != 12 {
		goto bt
	}
	if l1 == 0 {
		goto bu
	}
	if l5 == 0 {
		b = g
		goto a
	}
	a7 = 0
	kl = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	km = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	hu = base.F64_sub(kl, km)
	hv = float64(86400)
	cL = base.I32_trunc_sat_f64_s(base.F64_div(hu, hv))
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	z = cL + (hF - hG)
	a0 = base.F64_sub(hu, base.F64_mul(base.F64_convert_i32_s(cL), hv))
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ad = hH - hI
	if ad == a7 {
		goto bv
	}
	if 0 < ad {
		goto bw
	}
	if 0 < z {
		goto C
	}
	if base.F64_le(a0, float64(0)) == 0 {
		goto C
	}
	u = -1
c:
	return u
ah:
	if l1 == 0 {
		goto bx
	}
	if l5 == 0 {
		goto by
	}
	if l0 == l4 {
		goto bz
	}
	if base.B2i32(l4 != 3)&base.B2i32(13 <= uint32(l4-30)) != 0 {
		b = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = cF + 1
	hC = Fn27948(m, cG, 9210699)
	a = m.M
	if hC != 0 {
		goto D
	}
	hD = Fn27948(m, a4+1, 9210699)
	a = m.M
	if hD != 0 {
		goto D
	}
	return 0
bx:
	return -2
by:
	return -2
bz:
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = cz + 1
	hz = Fn27948(m, cA, 9210699)
	a = m.M
	if hz != 0 {
		goto bA
	}
	hA = Fn27948(m, a1+1, 9210699)
	a = m.M
	if hA == 0 {
		return 0
	}
bA:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if a2 != cB {
		goto bB
	}
	if a2 == 45 {
		goto bC
	}
	a3 = 1
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if cC != cD {
		goto bE
	}
	hB = Fn27948(m, cA, a1+1)
	a = m.M
	ab = hB * a3
E:
	cE = 0
	return base.B2i32(cE < ab) - base.B2i32(ab < cE)
bB:
	ab = cB - a2
	goto E
bC:
	a3 = -1
	goto bD
bE:
	ab = (cC - cD) * a3
	goto E
D:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if a5 != cH {
		goto bF
	}
	if a5 == 45 {
		goto bG
	}
	a6 = 1
bH:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if cI != cJ {
		goto bI
	}
	hE = Fn27948(m, cG, a4+1)
	a = m.M
	ac = hE * a6
F:
	cK = 0
	return base.B2i32(cK < ac) - base.B2i32(ac < cK)
bF:
	ac = cH - a5
	goto F
bG:
	a6 = -1
	goto bH
bI:
	ac = (cI - cJ) * a6
	goto F
bt:
	return -2
bu:
	return -2
bv:
	if z != 0 {
		u = z>>31 | 1
		goto c
	}
	if base.F64_eq(a0, float64(0)) != 0 {
		u = 0
		goto c
	}
	if base.F64_lt(a0, float64(0)) != 0 {
		goto bJ
	}
	cM = 1
bK:
	u = cM
	goto c
bJ:
	cM = -1
	goto bK
p:
	u = bb
	goto c
G:
	cN = 12
	a9 = base.I32_div_u_s(K, cN)
	if uint32(cN) <= uint32(K) {
		goto bL
	}
	cP = a7
	cQ = a7
bM:
	cR = (K - a9*12) << 2
	hJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[16])))
	ba = hJ + cQ
	hK = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[17])))
	cS = hK + cP
	if base.B2i32(ba == cS)&base.B2i32(ae == ba) != 0 {
		bb = 0
		goto p
	}
	if ba < ae {
		u = 0 - a8
		goto c
	}
	if cS <= ae {
		goto bN
	}
	cT = a8
bO:
	bb = cT
	goto p
bw:
	if base.B2i32(0 <= z)&base.F64_ge(a0, float64(0)) != 0 {
		bb = 1
		goto p
	}
	ae = 0 - z
	K = ad
	a8 = 1
	goto G
C:
	ae = z
	K = 0 - ad
	a8 = -1
	goto G
bL:
	if 70409303 < uint32(K) {
		u = -2
		goto c
	}
	cO = a9*365 + int32(uint32(a9+3)>>2)
	cP = cO - 1
	cQ = cO
	goto bM
bN:
	cT = 2
	goto bO
aP:
	return -2
aQ:
	return -2
aR:
	return -2
aS:
	return -2
aT:
	return -2
h:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if eK == eL {
		goto bP
	}
	fk = 0
	fl = eK - 4
	if uint32(fl) <= 7 {
		goto bQ
	}
	av = fk
bR:
	fm = eL - 4
	if uint32(fm) <= 7 {
		goto bS
	}
	aw = fk
bT:
	bs = aw ^ av
	if bs&1 != 0 {
		goto bU
	}
	ax = aw & av
	if ax&1 == 0 {
		goto H
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if fn < fo {
		goto bV
	}
	if fn <= fo {
		goto H
	}
	return 1
B:
	Fn13094(m, eI)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto b
	}
	Fn13094(m, eJ)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto b
	}
	goto h
aU:
	if cV != 0 {
		goto h
	}
	e = Fn13110(m, l1, float64(0))
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto b
	}
	if e == 0 {
		goto bW
	}
	cW = 1
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = cX & 15
	if uint32(cY) <= uint32(cW) {
		goto bX
	}
	bc = cY
bY:
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j <= 0 {
		goto bZ
	}
	af = j - 1
	c3 = 100
	hW = base.I32_div_u_s(af, c3)
	hX = base.I32_div_u_s(af, int32(400))
	hY = base.I32_rem_u_s(j, c3)
	if j&3 == 0 {
		goto b0
	}
b1:
	hZ = base.I32_rem_u_s(j, int32(400))
	if hZ != 0 {
		goto b2
	}
	c4 = 23298800
b3:
	c5 = c4
b4:
	h0 = *(*int32)(unsafe.Add(a, uint32(c5+bc<<2-4)))
	c6 = int32(uint32(af)>>2) - hW + hX + af*365 + h0
b5:
	h = Fn13110(m, l5, float64(50400))
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto b
	}
	if h == 0 {
		goto b6
	}
	ag = c6 + int32(uint32(cX)>>4)&31
	c7 = 1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = ah & 15
	if uint32(c8) <= uint32(c7) {
		goto b7
	}
	be = c8
b8:
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k <= 0 {
		goto b9
	}
	ai = k - 1
	dd = 100
	h9 = base.I32_div_u_s(ai, dd)
	ia = base.I32_div_u_s(ai, int32(400))
	ib = base.I32_rem_u_s(k, dd)
	if k&3 == 0 {
		goto ca
	}
cb:
	ic = base.I32_rem_u_s(k, int32(400))
	if ic != 0 {
		goto cc
	}
	de = 23298800
cd:
	df = de
ce:
	id = *(*int32)(unsafe.Add(a, uint32(df+be<<2-4)))
	dg = int32(uint32(ai)>>2) - h9 + ia + ai*365 + id
cf:
	dh = dg + int32(uint32(ah)>>4)&31
	if ag < dh {
		aY = e
		aZ = h
		goto k
	}
	if ag != dh {
		eI = e
		eJ = h
		goto B
	}
	kn = *(*float64)(unsafe.Add(a, uint32(e)+16))
	di = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = 14
	dk = 63
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	dl = 3
	dm = 4
	dn = 60
	do = 9
	dp = 31
	dq = 3600
	ko = *(*float64)(unsafe.Add(a, uint32(h)+16))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	if base.F64_lt(base.F64_add(kn, base.F64_convert_i32_s((int32(uint32(di)>>(uint(dj)%32))&dk+base.I32_extend16_s(ie<<(uint(dl)%32))>>(uint(dm)%32))*dn+int32(uint32(di)>>(uint(do)%32))&dp*dq)), base.F64_add(ko, base.F64_convert_i32_s((int32(uint32(ah)>>(uint(dj)%32))&dk+base.I32_extend16_s(ig<<(uint(dl)%32))>>(uint(dm)%32))*dn+int32(uint32(ah)>>(uint(do)%32))&dp*dq))) != 0 {
		aY = e
		aZ = h
		goto k
	}
	A = Fn13110(m, l5, float64(-50400))
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto b
	}
	if A == 0 {
		hr = e
		hs = h
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dr = 1
	ds = aj & 15
	if uint32(ds) <= uint32(dr) {
		goto cg
	}
	bg = ds
ch:
	l = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if l <= 0 {
		goto ci
	}
	ak = l - 1
	dx = 100
	io = base.I32_div_u_s(ak, dx)
	ip = base.I32_div_u_s(ak, int32(400))
	iq = base.I32_rem_u_s(l, dx)
	if l&3 == 0 {
		goto cj
	}
ck:
	ir = base.I32_rem_u_s(l, int32(400))
	if ir != 0 {
		goto cl
	}
	dy = 23298800
cm:
	dz = dy
cn:
	is = *(*int32)(unsafe.Add(a, uint32(dz+bg<<2-4)))
	dA = int32(uint32(ak)>>2) - io + ip + ak*365 + is
co:
	dB = int32(uint32(aj)>>4)&31 + dA
	if dB < ag {
		goto cp
	}
	if dB != ag {
		goto cq
	}
	kp = *(*float64)(unsafe.Add(a, uint32(e)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dD = 14
	dE = 63
	it = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	dF = 3
	dG = 4
	dH = 60
	dI = 9
	dJ = 31
	dK = 3600
	kq = *(*float64)(unsafe.Add(a, uint32(A)+16))
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	if base.F64_gt(base.F64_add(kp, base.F64_convert_i32_s((int32(uint32(dC)>>(uint(dD)%32))&dE+base.I32_extend16_s(it<<(uint(dF)%32))>>(uint(dG)%32))*dH+int32(uint32(dC)>>(uint(dI)%32))&dJ*dK)), base.F64_add(kq, base.F64_convert_i32_s((int32(uint32(aj)>>(uint(dD)%32))&dE+base.I32_extend16_s(iu<<(uint(dF)%32))>>(uint(dG)%32))*dH+int32(uint32(aj)>>(uint(dI)%32))&dJ*dK))) != 0 {
		goto cr
	}
	dL = 2
cs:
	dM = dL
ct:
	dN = dM
	dO = 0
cu:
	Fn13094(m, e)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto b
	}
	Fn13094(m, h)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto b
	}
	Fn13094(m, A)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto b
	}
	if dO != 0 {
		goto h
	}
	b = dN
	goto a
b:
	return 0
bW:
	return -2
bX:
	bc = cW
	goto bY
bZ:
	cZ = 0
	c0 = cZ - j
	hQ = base.I32_rem_u_s(c0, int32(100))
	bd = j + 1
	hR = base.I32_div_s(bd, int32(400))
	hS = base.I32_div_s(bd, int32(-100))
	hT = base.I32_div_s(bd, int32(4))
	if j&3 == cZ {
		goto cv
	}
cw:
	hU = base.I32_rem_u_s(c0, int32(400))
	if hU != 0 {
		goto cx
	}
	c1 = 23298800
cy:
	c2 = c1
cz:
	hV = *(*int32)(unsafe.Add(a, uint32(c2+bc<<2-4)))
	c6 = hV + (j*365 + hT + hS + hR)
	goto b5
cv:
	if hQ != 0 {
		c2 = 23298800
		goto cz
	}
	goto cw
cx:
	c1 = 23298848
	goto cy
b0:
	if hY != 0 {
		c5 = 23298800
		goto b4
	}
	goto b1
b2:
	c4 = 23298848
	goto b3
b6:
	Fn13094(m, e)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto b
	}
	return -2
b7:
	be = c7
	goto b8
b9:
	c9 = 0
	da = c9 - k
	h3 = base.I32_rem_u_s(da, int32(100))
	bf = k + 1
	h4 = base.I32_div_s(bf, int32(400))
	h5 = base.I32_div_s(bf, int32(-100))
	h6 = base.I32_div_s(bf, int32(4))
	if k&3 == c9 {
		goto cA
	}
cB:
	h7 = base.I32_rem_u_s(da, int32(400))
	if h7 != 0 {
		goto cC
	}
	db = 23298800
cD:
	dc = db
cE:
	h8 = *(*int32)(unsafe.Add(a, uint32(dc+be<<2-4)))
	dg = h8 + (h6 + k*365 + h5 + h4)
	goto cf
cA:
	if h3 != 0 {
		dc = 23298800
		goto cE
	}
	goto cB
cC:
	db = 23298848
	goto cD
ca:
	if ib != 0 {
		df = 23298800
		goto ce
	}
	goto cb
cc:
	de = 23298848
	goto cd
cg:
	bg = dr
	goto ch
ci:
	dt = 0
	du = dt - l
	ii = base.I32_rem_u_s(du, int32(100))
	bh = l + 1
	ij = base.I32_div_s(bh, int32(400))
	ik = base.I32_div_s(bh, int32(-100))
	il = base.I32_div_s(bh, int32(4))
	if l&3 == dt {
		goto cF
	}
cG:
	im = base.I32_rem_u_s(du, int32(400))
	if im != 0 {
		goto cH
	}
	dv = 23298800
cI:
	dw = dv
cJ:
	in = *(*int32)(unsafe.Add(a, uint32(dw+bg<<2-4)))
	dA = in + (il + l*365 + ik + ij)
	goto co
cF:
	if ii != 0 {
		dw = 23298800
		goto cJ
	}
	goto cG
cH:
	dv = 23298848
	goto cI
cj:
	if iq != 0 {
		dz = 23298800
		goto cn
	}
	goto ck
cl:
	dy = 23298848
	goto cm
cp:
	dM = 1
	goto ct
cq:
	dN = 0
	dO = 1
	goto cu
cr:
	dL = 1
	goto cs
aV:
	return -2
aW:
	bi = dP
	goto aX
aY:
	dS = 0
	dT = dS - n
	iz = base.I32_rem_u_s(dT, int32(100))
	bj = n + 1
	iA = base.I32_div_s(bj, int32(400))
	iB = base.I32_div_s(bj, int32(-100))
	iC = base.I32_div_s(bj, int32(4))
	if n&3 == dS {
		goto cK
	}
cL:
	iD = base.I32_rem_u_s(dT, int32(400))
	if iD != 0 {
		goto cM
	}
	dU = 23298800
cN:
	dV = dU
cO:
	iE = *(*int32)(unsafe.Add(a, uint32(dV+bi<<2-4)))
	dZ = iE + (n*365 + iC + iB + iA)
	goto a4
cK:
	if iz != 0 {
		dV = 23298800
		goto cO
	}
	goto cL
cM:
	dU = 23298848
	goto cN
aZ:
	if iH != 0 {
		dY = 23298800
		goto a3
	}
	goto a0
a1:
	dX = 23298848
	goto a2
a5:
	bk = d0
	goto a6
a7:
	d2 = 0
	d3 = d2 - o
	iL = base.I32_rem_u_s(d3, int32(100))
	bl = o + 1
	iM = base.I32_div_s(bl, int32(400))
	iN = base.I32_div_s(bl, int32(-100))
	iO = base.I32_div_s(bl, int32(4))
	if o&3 == d2 {
		goto cP
	}
cQ:
	iP = base.I32_rem_u_s(d3, int32(400))
	if iP != 0 {
		goto cR
	}
	d4 = 23298800
cS:
	d5 = d4
cT:
	iQ = *(*int32)(unsafe.Add(a, uint32(d5+bk<<2-4)))
	d9 = iQ + (iO + o*365 + iN + iM)
	goto bd
cP:
	if iL != 0 {
		d5 = 23298800
		goto cT
	}
	goto cQ
cR:
	d4 = 23298848
	goto cS
a8:
	if iT != 0 {
		d8 = 23298800
		goto bc
	}
	goto a9
ba:
	d7 = 23298848
	goto bb
be:
	bm = ek
	goto bf
bg:
	em = 0
	en = em - p
	iZ = base.I32_rem_u_s(en, int32(100))
	bn = p + 1
	i0 = base.I32_div_s(bn, int32(400))
	i1 = base.I32_div_s(bn, int32(-100))
	i2 = base.I32_div_s(bn, int32(4))
	if p&3 == em {
		goto cU
	}
cV:
	i3 = base.I32_rem_u_s(en, int32(400))
	if i3 != 0 {
		goto cW
	}
	eo = 23298800
cX:
	ep = eo
cY:
	i4 = *(*int32)(unsafe.Add(a, uint32(ep+bm<<2-4)))
	et = i4 + (i2 + p*365 + i1 + i0)
	goto bm
cU:
	if iZ != 0 {
		ep = 23298800
		goto cY
	}
	goto cV
cW:
	eo = 23298848
	goto cX
bh:
	if i7 != 0 {
		es = 23298800
		goto bl
	}
	goto bi
bj:
	er = 23298848
	goto bk
bn:
	eF = 1
	goto br
bo:
	eG = 0
	eH = 1
	goto bs
bp:
	eE = 1
	goto bq
bP:
	s = Fn13110(m, l5, float64(0))
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto b
	}
	if s == 0 {
		goto cZ
	}
	eM = 1
	eN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eO = eN & 15
	if uint32(eO) <= uint32(eM) {
		goto c0
	}
	bo = eO
c1:
	q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if q <= 0 {
		goto c2
	}
	ar = q - 1
	eT = 100
	jo = base.I32_div_u_s(ar, eT)
	jp = base.I32_div_u_s(ar, int32(400))
	jq = base.I32_rem_u_s(q, eT)
	if q&3 == 0 {
		goto c3
	}
c4:
	jr = base.I32_rem_u_s(q, int32(400))
	if jr != 0 {
		goto c5
	}
	eU = 23298800
c6:
	eV = eU
c7:
	js = *(*int32)(unsafe.Add(a, uint32(eV+bo<<2-4)))
	eW = int32(uint32(ar)>>2) - jo + jp + ar*365 + js
c8:
	C = Fn13110(m, l1, float64(0))
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto b
	}
	if C == 0 {
		goto c9
	}
	eX = eW + int32(uint32(eN)>>4)&31
	eY = 1
	as = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eZ = as & 15
	if uint32(eZ) <= uint32(eY) {
		goto da
	}
	bq = eZ
db:
	r = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if r <= 0 {
		goto dc
	}
	at = r - 1
	e4 = 100
	jB = base.I32_div_u_s(at, e4)
	jC = base.I32_div_u_s(at, int32(400))
	jD = base.I32_rem_u_s(r, e4)
	if r&3 == 0 {
		goto dd
	}
de:
	jE = base.I32_rem_u_s(r, int32(400))
	if jE != 0 {
		goto df
	}
	e5 = 23298800
dg:
	e6 = e5
dh:
	jF = *(*int32)(unsafe.Add(a, uint32(e6+bq<<2-4)))
	e7 = int32(uint32(at)>>2) - jB + jC + at*365 + jF
di:
	e8 = -1
	e9 = e7 + int32(uint32(as)>>4)&31
	if e9 < eX {
		au = e8
		goto q
	}
	if e9 <= eX {
		goto dj
	}
dk:
	au = 1
q:
	Fn13094(m, C)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto b
	}
	Fn13094(m, s)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto b
	}
	return au
cZ:
	return -2
c0:
	bo = eM
	goto c1
c2:
	eP = 0
	eQ = eP - q
	ji = base.I32_rem_u_s(eQ, int32(100))
	bp = q + 1
	jj = base.I32_div_s(bp, int32(400))
	jk = base.I32_div_s(bp, int32(-100))
	jl = base.I32_div_s(bp, int32(4))
	if q&3 == eP {
		goto dl
	}
dm:
	jm = base.I32_rem_u_s(eQ, int32(400))
	if jm != 0 {
		goto dn
	}
	eR = 23298800
do:
	eS = eR
dp:
	jn = *(*int32)(unsafe.Add(a, uint32(eS+bo<<2-4)))
	eW = jn + (q*365 + jl + jk + jj)
	goto c8
dl:
	if ji != 0 {
		eS = 23298800
		goto dp
	}
	goto dm
dn:
	eR = 23298848
	goto do
c3:
	if jq != 0 {
		eV = 23298800
		goto c7
	}
	goto c4
c5:
	eU = 23298848
	goto c6
c9:
	Fn13094(m, s)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto b
	}
	return -2
da:
	bq = eY
	goto db
dc:
	e0 = 0
	e1 = e0 - r
	jv = base.I32_rem_u_s(e1, int32(100))
	br = r + 1
	jw = base.I32_div_s(br, int32(400))
	jx = base.I32_div_s(br, int32(-100))
	jy = base.I32_div_s(br, int32(4))
	if r&3 == e0 {
		goto dq
	}
dr:
	jz = base.I32_rem_u_s(e1, int32(400))
	if jz != 0 {
		goto ds
	}
	e2 = 23298800
dt:
	e3 = e2
du:
	jA = *(*int32)(unsafe.Add(a, uint32(e3+bq<<2-4)))
	e7 = jA + (r*365 + jy + jx + jw)
	goto di
dq:
	if jv != 0 {
		e3 = 23298800
		goto du
	}
	goto dr
ds:
	e2 = 23298848
	goto dt
dd:
	if jD != 0 {
		e6 = 23298800
		goto dh
	}
	goto de
df:
	e5 = 23298848
	goto dg
dj:
	kv = *(*float64)(unsafe.Add(a, uint32(C)+16))
	fa = 14
	fb = 63
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(C)+24)))
	fc = 3
	fd = 4
	fe = 60
	ff = 9
	fg = 31
	fh = 3600
	kw = *(*float64)(unsafe.Add(a, uint32(s)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(s)+24)))
	hw = base.F64_sub(base.F64_add(kv, base.F64_convert_i32_s((int32(uint32(as)>>(uint(fa)%32))&fb+base.I32_extend16_s(jG<<(uint(fc)%32))>>(uint(fd)%32))*fe+int32(uint32(as)>>(uint(ff)%32))&fg*fh)), base.F64_add(kw, base.F64_convert_i32_s((int32(uint32(fi)>>(uint(fa)%32))&fb+base.I32_extend16_s(jH<<(uint(fc)%32))>>(uint(fd)%32))*fe+int32(uint32(fi)>>(uint(ff)%32))&fg*fh)))
	if base.F64_lt(hw, float64(0)) != 0 {
		au = e8
		goto q
	}
	fj = 0
	if base.F64_gt(hw, float64(0)) == fj {
		au = fj
		goto q
	}
	goto dk
bQ:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[18]))))
	av = jK
	goto bR
bS:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[18]))))
	aw = jL
	goto bT
bU:
	return 2
H:
	ay = 2
	if bs&ay != 0 {
		b = ay
		goto a
	}
	if ax&2 == 0 {
		goto I
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fp = 15
	fq = jM & fp
	jN = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	fr = jN & fp
	if uint32(fq) < uint32(fr) {
		goto dv
	}
	if uint32(fq) <= uint32(fr) {
		goto I
	}
	return 1
bV:
	return -1
I:
	if bs&4 != 0 {
		b = ay
		goto a
	}
	if ax&4 == 0 {
		goto J
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fs = 4
	ft = 31
	fu = int32(uint32(jO)>>(uint(fs)%32)) & ft
	jP = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	fv = int32(uint32(jP)>>(uint(fs)%32)) & ft
	if uint32(fu) < uint32(fv) {
		goto dw
	}
	if uint32(fu) <= uint32(fv) {
		goto J
	}
	return 1
dv:
	return -1
J:
	if aw != av {
		b = ay
		goto a
	}
	if 8 <= uint32(ax) {
		goto dx
	}
dy:
	return 0
dw:
	return -1
dx:
	bt = -1
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fx = 9
	fy = 31
	fz = int32(uint32(fw)>>(uint(fx)%32)) & fy
	fA = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	fB = int32(uint32(fA)>>(uint(fx)%32)) & fy
	if uint32(fz) < uint32(fB) {
		b = bt
		goto a
	}
	if uint32(fB) < uint32(fz) {
		goto dz
	}
	fC = 14
	fD = 63
	fE = int32(uint32(fw)>>(uint(fC)%32)) & fD
	fF = int32(uint32(fA)>>(uint(fC)%32)) & fD
	if uint32(fE) < uint32(fF) {
		b = bt
		goto a
	}
	if uint32(fF) < uint32(fE) {
		goto dA
	}
	hx = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	hy = *(*float64)(unsafe.Add(a, uint32(l5)+16))
	if base.F64_lt(hx, hy) != 0 {
		b = bt
		goto a
	}
	if base.F64_gt(hx, hy) != 0 {
		b = 1
		goto a
	}
	goto dy
dz:
	return 1
dA:
	return 1
aK:
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = jQ
	goto aL
aM:
	jR = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	d = jR
	goto aN
aO:
	switch l3 - 1 {
	case 0:
		goto dB
	case 1:
		goto dC
	case 2:
	default:
		b = g
		goto a
	}
	switch l7 - 1 {
	case 0:
		goto dD
	case 1:
		goto dE
	case 2:
		goto dF
	default:
		b = g
		goto a
	}
dC:
	switch l7 - 1 {
	case 0:
		goto dG
	case 1:
		goto dH
	case 2:
		goto dI
	default:
		b = g
		goto a
	}
dB:
	switch l7 - 1 {
	case 0:
		goto dJ
	case 1:
		goto dK
	case 2:
	default:
		b = g
		goto a
	}
	O = d
dL:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	fO = bz - 9
	if int32(1)<<(uint(fO)%32)&8388627 != 0 {
		goto dM
	}
	fP = 0
dN:
	if fP != 0 {
		goto dO
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fQ != 0 {
		goto dP
	}
	fW = O
	bC = bz
dQ:
	bD = 0
	if bC == bD {
		bF = bD
		goto K
	}
	bE = fW + 1
	fX = bC
dR:
	switch fX {
	case 0:
		bF = bD
		goto K
	default:
	case 9, 10, 13, 32:
		goto dS
	}
	bF = -1
K:
	D = bF
i:
	return D
dK:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fJ != 0 {
		goto dT
	}
	fN = d
dU:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if jT == 0 {
		goto dV
	}
	v = -1
d:
	return v
dJ:
	if c == d {
		goto dW
	}
	if c == 0 {
		goto dX
	}
	if d == 0 {
		goto dY
	}
	bu = c
	bv = d
dZ:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if fG != jS {
		goto d0
	}
	fH = 1
	if fG != 0 {
		bu = bu + fH
		bv = bv + fH
		goto dZ
	}
	L = 1
l:
	if L != 0 {
		goto d1
	}
	fI = 2
d2:
	return fI
dW:
	L = 1
	goto l
dX:
	L = 0
	goto l
dY:
	L = 0
	goto l
d0:
	L = 0
	goto l
d1:
	fI = 0
	goto d2
dT:
	bw = c + 1
	bx = d
	N = fJ
d3:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	switch by {
	case 0:
		goto d4
	default:
	case 9, 10, 13:
		goto d5
	}
	if uint32(N) < uint32(by) {
		goto d6
	}
	if N == by {
		goto L
	}
	v = 1
	goto d
d7:
	fN = fL
	goto dU
L:
	fK = 1
	fL = bx + fK
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if fM != 0 {
		bw = bw + fK
		bx = fL
		N = fM
		goto d3
	}
	goto d7
d4:
	v = 1
	goto d
d5:
	if N == 32 {
		goto L
	}
	if !(uint32(N) <= 31) {
		v = 1
		goto d
	}
	v = -1
	goto d
d6:
	v = -1
	goto d
dV:
	v = 0
	goto d
d8:
	D = 1
	goto i
d9:
	D = 1
	goto i
dM:
	fP = base.B2i32(uint32(fO) <= 23)
	goto dN
dO:
	O = O + 1
	goto dL
dP:
	bA = c
	bB = O
	az = fQ
	aA = bz
ea:
	switch aA {
	case 0:
		goto d9
	default:
	case 9, 10, 13, 32:
		goto eb
	}
	fT = az & 255
	if uint32(fT) < uint32(aA) {
		goto ec
	}
	if fT != aA {
		goto d8
	}
	P = bB + 1
M:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	if fV != 0 {
		bA = bA + 1
		bB = P
		az = fV
		aA = fU
		goto ea
	}
	fW = P
	bC = fU
	goto dQ
eb:
	if az&255 == 32 {
		goto ed
	}
	if uint32(az&255) <= 31 {
		goto ee
	}
	D = 1
	goto i
ed:
	fR = bB
ef:
	aB = fR + 1
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fS = jU - 9
	if 23 < uint32(fS) {
		P = aB
		goto M
	}
	if int32(1)<<(uint(fS)%32)&8388627 != 0 {
		fR = aB
		goto ef
	}
	P = aB
	goto M
ee:
	D = -1
	goto i
ec:
	D = -1
	goto i
dS:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	bE = bE + 1
	fX = jV
	goto dR
dI:
	R = d
eg:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ge = bN - 9
	if int32(1)<<(uint(ge)%32)&8388627 != 0 {
		goto eh
	}
	gf = 0
ei:
	if gf != 0 {
		goto ej
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gg != 0 {
		goto ek
	}
	gn = R
	bT = bN
el:
	bU = 0
	if bT&255 == bU {
		aG = bU
		goto r
	}
	bV = gn + 1
	gp = bT
em:
	switch gp & 255 {
	case 0:
		aG = bU
		goto r
	default:
	case 9, 10, 13, 32:
		goto en
	}
	aG = -1
r:
	x = aG
e:
	return x
dH:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f3 != 0 {
		goto eo
	}
	gc = d
ep:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if jX != 0 {
		goto eq
	}
	gd = 0
er:
	bM = gd
N:
	aD = bM
s:
	return aD
dG:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fY != 0 {
		goto es
	}
	f2 = c
et:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	if jW == 0 {
		goto eu
	}
	w = 1
f:
	return w
es:
	bG = d + 1
	bH = c
	Q = fY
ev:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	switch bI {
	case 0:
		goto ew
	default:
	case 9, 10, 13:
		goto ex
	}
	if uint32(Q) < uint32(bI) {
		goto ey
	}
	if Q == bI {
		goto O
	}
	w = -1
	goto f
ez:
	f2 = f0
	goto et
O:
	fZ = 1
	f0 = bH + fZ
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if f1 != 0 {
		bG = bG + fZ
		bH = f0
		Q = f1
		goto ev
	}
	goto ez
ew:
	w = -1
	goto f
ex:
	if Q == 32 {
		goto O
	}
	if !(uint32(Q) <= 31) {
		w = -1
		goto f
	}
	w = 1
	goto f
ey:
	w = 1
	goto f
eu:
	w = 0
	goto f
eo:
	bJ = 1
	E = f3
	bK = c + bJ
	bL = d
eA:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	switch aC {
	case 0:
		bM = bJ
		goto N
	default:
	case 9, 10, 13, 32:
		goto eB
	}
	f7 = E - 9
	if 23 < uint32(f7) {
		goto P
	}
	if int32(1)<<(uint(f7)%32)&8388627 == 0 {
		goto P
	}
	if 32 < uint32(aC) {
		goto eC
	}
	f8 = 1
eD:
	aD = f8
	goto s
eE:
	gc = ga
	goto ep
Q:
	f9 = 1
	ga = bL + f9
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gb != 0 {
		E = gb
		bK = bK + f9
		bL = ga
		goto eA
	}
	goto eE
eB:
	f4 = E - 9
	if int32(1)<<(uint(f4)%32)&8388627 != 0 {
		goto eF
	}
	f5 = 0
eG:
	if f5 != 0 {
		goto Q
	}
	if uint32(E) < 32 {
		goto eH
	}
	f6 = 1
eI:
	aD = f6
	goto s
eF:
	f5 = base.B2i32(uint32(f4) <= 23)
	goto eG
eH:
	f6 = -1
	goto eI
P:
	if uint32(E) < uint32(aC) {
		aD = -1
		goto s
	}
	if E != aC {
		bM = bJ
		goto N
	}
	goto Q
eC:
	f8 = -1
	goto eD
eq:
	gd = -1
	goto er
eJ:
	x = 1
	goto e
eh:
	gf = base.B2i32(uint32(ge) <= 23)
	goto ei
ej:
	R = R + 1
	goto eg
ek:
	bO = c
	bP = R
	aE = gg
	bQ = bN
eK:
	bR = bQ & 255
	switch bR {
	case 0:
		goto eJ
	default:
	case 9, 10, 13, 32:
		goto eL
	}
	bS = aE & 255
	gk = bS - 9
	if 23 < uint32(gk) {
		goto R
	}
	if int32(1)<<(uint(gk)%32)&8388627 == 0 {
		goto R
	}
	if 33 <= uint32(bQ&255) {
		goto eM
	}
	x = 1
	goto e
eN:
	gn = S
	bT = gl
	goto el
t:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+1)))
	if gm != 0 {
		bO = bO + 1
		bP = S
		aE = gm
		bQ = gl
		goto eK
	}
	goto eN
eL:
	gh = aE&255 - 9
	if 23 < uint32(gh) {
		goto S
	}
	if int32(1)<<(uint(gh)%32)&8388627 == 0 {
		goto S
	}
	gi = bP
eO:
	aF = gi + 1
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	gj = jY - 9
	if 23 < uint32(gj) {
		S = aF
		goto t
	}
	if int32(1)<<(uint(gj)%32)&8388627 != 0 {
		gi = aF
		goto eO
	}
	S = aF
	goto t
S:
	if !(uint32(aE&255) <= 31) {
		x = 1
		goto e
	}
	x = -1
	goto e
R:
	if uint32(bS) < uint32(bR) {
		goto eP
	}
	if bS != bR {
		aG = 1
		goto r
	}
	S = bP + 1
	goto t
eM:
	x = -1
	goto e
eP:
	x = -1
	goto e
en:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bV = bV + 1
	gp = jZ
	goto em
dF:
	X = c
eQ:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	gL = aN - 9
	if 23 < uint32(gL) {
		goto T
	}
	if int32(1)<<(uint(gL)%32)&8388627 == 0 {
		goto T
	}
	X = X + 1
	goto eQ
dE:
	V = c
eR:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	gA = b3 - 9
	if int32(1)<<(uint(gA)%32)&8388627 != 0 {
		goto eS
	}
	gB = 0
eT:
	if gB != 0 {
		goto eU
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gC != 0 {
		goto eV
	}
	gJ = V
	b9 = b3
eW:
	ca = 0
	if b9&255 == ca {
		aM = ca
		goto u
	}
	cb = gJ + 1
	gK = b9
eX:
	switch gK & 255 {
	case 0:
		aM = ca
		goto u
	default:
	case 9, 10, 13, 32:
		goto eY
	}
	aM = 1
u:
	y = aM
g:
	return y
dD:
	T = c
eZ:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	gq = bW - 9
	if int32(1)<<(uint(gq)%32)&8388627 != 0 {
		goto e0
	}
	gr = 0
e1:
	if gr != 0 {
		goto e2
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gs != 0 {
		goto e3
	}
	gy = T
	bZ = bW
e4:
	b0 = 0
	if bZ == b0 {
		b2 = b0
		goto U
	}
	b1 = gy + 1
	gz = bZ
e5:
	switch gz {
	case 0:
		b2 = b0
		goto U
	default:
	case 9, 10, 13, 32:
		goto e6
	}
	b2 = 1
U:
	F = b2
j:
	return F
e7:
	F = -1
	goto j
e8:
	F = -1
	goto j
e0:
	gr = base.B2i32(uint32(gq) <= 23)
	goto e1
e2:
	T = T + 1
	goto eZ
e3:
	bX = d
	bY = T
	aH = gs
	aI = bW
e9:
	switch aI {
	case 0:
		goto e8
	default:
	case 9, 10, 13, 32:
		goto fa
	}
	gv = aH & 255
	if uint32(gv) < uint32(aI) {
		goto fb
	}
	if gv != aI {
		goto e7
	}
	U = bY + 1
V:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	if gx != 0 {
		bX = bX + 1
		bY = U
		aH = gx
		aI = gw
		goto e9
	}
	gy = U
	bZ = gw
	goto e4
fa:
	if aH&255 == 32 {
		goto fc
	}
	if uint32(aH&255) <= 31 {
		goto fd
	}
	F = -1
	goto j
fc:
	gt = bY
fe:
	aJ = gt + 1
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	gu = j0 - 9
	if 23 < uint32(gu) {
		U = aJ
		goto V
	}
	if int32(1)<<(uint(gu)%32)&8388627 != 0 {
		gt = aJ
		goto fe
	}
	U = aJ
	goto V
fd:
	F = 1
	goto j
fb:
	F = 1
	goto j
e6:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	b1 = b1 + 1
	gz = j1
	goto e5
ff:
	y = -1
	goto g
eS:
	gB = base.B2i32(uint32(gA) <= 23)
	goto eT
eU:
	V = V + 1
	goto eR
eV:
	b4 = d
	b5 = V
	aK = gC
	b6 = b3
fg:
	b7 = b6 & 255
	switch b7 {
	case 0:
		goto ff
	default:
	case 9, 10, 13, 32:
		goto fh
	}
	b8 = aK & 255
	gG = b8 - 9
	if 23 < uint32(gG) {
		goto W
	}
	if int32(1)<<(uint(gG)%32)&8388627 == 0 {
		goto W
	}
	if 33 <= uint32(b6&255) {
		goto fi
	}
	y = -1
	goto g
fj:
	gJ = W
	b9 = gH
	goto eW
v:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	if gI != 0 {
		b4 = b4 + 1
		b5 = W
		aK = gI
		b6 = gH
		goto fg
	}
	goto fj
fh:
	gD = aK&255 - 9
	if 23 < uint32(gD) {
		goto X
	}
	if int32(1)<<(uint(gD)%32)&8388627 == 0 {
		goto X
	}
	gE = b5
fk:
	aL = gE + 1
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	gF = j2 - 9
	if 23 < uint32(gF) {
		W = aL
		goto v
	}
	if int32(1)<<(uint(gF)%32)&8388627 != 0 {
		gE = aL
		goto fk
	}
	W = aL
	goto v
X:
	if !(uint32(aK&255) <= 31) {
		y = -1
		goto g
	}
	y = 1
	goto g
W:
	if uint32(b8) < uint32(b7) {
		goto fl
	}
	if b8 != b7 {
		aM = 1
		goto u
	}
	W = b5 + 1
	goto v
fi:
	y = 1
	goto g
fl:
	y = -1
	goto g
eY:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	cb = cb + 1
	gK = j3
	goto eX
m:
	return aV
fm:
	G = d
fn:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	gM = aO - 9
	if 23 < uint32(gM) {
		goto Y
	}
	if int32(1)<<(uint(gM)%32)&8388627 == 0 {
		goto Y
	}
	G = G + 1
	goto fn
T:
	goto fm
fo:
	if aN != 0 {
		goto fp
	}
	cf = aO
	g3 = G
fq:
	cg = 0
	if cf&255 == cg {
		ci = cg
		goto w
	}
	g4 = cf
	ch = g3 + 1
fr:
	switch g4 & 255 {
	case 0:
		ci = cg
		goto w
	default:
	case 9, 10, 13, 32:
		goto fs
	}
	aV = -1
	goto m
Y:
	goto fo
w:
	aV = ci
	goto m
fp:
	if aO != 0 {
		goto ft
	}
	gZ = aN
	g0 = X
	g1 = G
fu:
	g2 = gZ
	cd = g0 + 1
fv:
	switch g2 {
	case 0:
		ce = g1
		goto Z
	default:
	case 9, 10, 13, 32:
		goto fw
	}
fx:
	ci = 1
	goto w
Z:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	cf = j8
	g3 = ce
	goto fq
ft:
	aP = aO
	H = aN
	aQ = X
	cc = G
fy:
	gN = H - 9
	if 23 < uint32(gN) {
		goto aa
	}
	if int32(1)<<(uint(gN)%32)&8388627 == 0 {
		goto aa
	}
	gO = aP & 255
	gP = gO - 9
	if int32(1)<<(uint(gP)%32)&8388627 != 0 {
		goto fz
	}
	gQ = 0
fA:
	if gQ == 0 {
		aV = H - gO
		goto m
	}
	aR = H
	aS = aQ
fB:
	gR = aR - 9
	if 23 < uint32(gR) {
		goto ab
	}
	if int32(1)<<(uint(gR)%32)&8388627 == 0 {
		goto ab
	}
	gS = aS + 1
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	aR = j4
	aS = gS
	goto fB
fC:
	gZ = Y
	g0 = aU
	g1 = I
	goto fu
x:
	if Y == 0 {
		ce = I
		goto Z
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if gY != 0 {
		aP = gY
		H = Y
		aQ = aU
		cc = I
		goto fy
	}
	goto fC
aa:
	gW = aP & 255
	if uint32(H) < uint32(gW) {
		aV = -1
		goto m
	}
	if gW != H {
		goto fx
	}
	gX = 1
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	Y = j6
	aU = aQ + gX
	I = cc + gX
	goto x
fz:
	gQ = base.B2i32(uint32(gP) <= 23)
	goto fA
fD:
	gT = aP
	aT = cc
fE:
	gU = gT&255 - 9
	if 23 < uint32(gU) {
		Y = aR
		aU = aS
		I = aT
		goto x
	}
	if int32(1)<<(uint(gU)%32)&8388627 == 0 {
		Y = aR
		aU = aS
		I = aT
		goto x
	}
	gV = aT + 1
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	gT = j5
	aT = gV
	goto fE
ab:
	goto fD
fw:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	g2 = j7
	cd = cd + 1
	goto fv
fs:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	g4 = j9
	ch = ch + 1
	goto fr
aH:
	return -2
aI:
	return -2
aJ:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cj == ck {
		goto fF
	}
	if cj == 0 {
		goto fG
	}
	if ck == 0 {
		goto fH
	}
	cl = cj
	cm = ck
fI:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if g5 != ka {
		goto fJ
	}
	g6 = 1
	if g5 != 0 {
		cl = cl + g6
		cm = cm + g6
		goto fI
	}
	Z = 1
n:
	if Z == 0 {
		goto fK
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	co = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if cn == co {
		goto fL
	}
	if cn == 0 {
		goto fM
	}
	if co == 0 {
		goto fN
	}
	cp = cn
	cq = co
fO:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if g7 != kb {
		goto fP
	}
	g8 = 1
	if g7 != 0 {
		cp = cp + g8
		cq = cq + g8
		goto fO
	}
	aa = 1
o:
	if aa != 0 {
		return 0
	}
fK:
	return 2
fF:
	Z = 1
	goto n
fG:
	Z = 0
	goto n
fH:
	Z = 0
	goto n
fJ:
	Z = 0
	goto n
fL:
	aa = 1
	goto o
fM:
	aa = 0
	goto o
fN:
	aa = 0
	goto o
fP:
	aa = 0
	goto o
aC:
	return -2
aD:
	return -2
aE:
	return -2
ac:
	kd = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch kd - 13 {
	case 0:
		goto fQ
	case 1:
		goto fR
	default:
		b = g
		goto a
	}
aF:
	kz = *(*float32)(unsafe.Add(a, uint32(l1)+8))
	J = base.F64_promote_f32(kz)
	goto ac
aG:
	kx = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	J = kx
	goto ac
ad:
	if base.F64_ne(J, J) != 0 {
		goto fS
	}
	g9 = -1
	if base.F64_ne(t, t) != 0 {
		b = g9
		goto a
	}
	if base.F64_lt(J, t) != 0 {
		b = g9
		goto a
	}
	if base.F64_gt(J, t) != 0 {
		goto fT
	}
	if base.F64_ne(J, t) != 0 {
		goto fU
	}
	ha = 0
fV:
	return ha
fQ:
	kA = *(*float32)(unsafe.Add(a, uint32(l5)+8))
	t = base.F64_promote_f32(kA)
	goto ad
fR:
	ky = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	t = ky
	goto ad
fS:
	return base.F64_eq(t, t)
fT:
	return 1
fU:
	ha = 2
	goto fV
ax:
	return -2
ay:
	return -2
az:
	return 0
aA:
	hc = 1
	goto aB
au:
	return -2
av:
	return -2
A:
	return -1
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cr != cs {
		goto fW
	}
fX:
	hi = 0
fY:
	aW = hi
ae:
	if aW < 0 {
		goto A
	}
	return base.B2i32(aW != 0)
fW:
	if cr == 0 {
		goto fZ
	}
	if cs == 0 {
		goto f0
	}
	ct = cr
	cu = cs
f1:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	hg = kf - hf
	if hg != 0 {
		hi = hg
		goto fY
	}
	hh = 1
	if hf != 0 {
		ct = ct + hh
		cu = cu + hh
		goto f1
	}
	goto fX
fZ:
	aW = -1
	goto ae
f0:
	aW = 1
	goto ae
ap:
	return -2
aq:
	return -2
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cv != cw {
		goto f2
	}
f3:
	ho = 0
f4:
	aX = ho
af:
	hp = 0
	return base.B2i32(hp < aX) - base.B2i32(aX < hp)
f2:
	if cv == 0 {
		goto f5
	}
	if cw == 0 {
		goto f6
	}
	cx = cv
	cy = cw
f7:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	hm = kg - hl
	if hm != 0 {
		ho = hm
		goto f4
	}
	hn = 1
	if hl != 0 {
		cx = cx + hn
		cy = cy + hn
		goto f7
	}
	goto f3
f5:
	aX = -1
	goto af
f6:
	aX = 1
	goto af
as:
	hq = 1
	goto at
}
func Fn17603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.M
	var kn, ko, J, x, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, D, y int32
	var z, A, B, C, E, F, G, K, f, g, h, i, j, k, l, n int32
	var a, o, p, q, r, s, b, t, c, u, v, w, H, I, L, N int32
	var O, P, Q, R, S, d, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, kl, km int32
	kn = *(*int32)(unsafe.Add(e, uint32(l0)+44))
	ko = *(*int32)(unsafe.Add(e, uint32(l0)+40))
	J = 64
	if uint32(J) <= uint32(l2) {
		x = J
	} else {
		x = l2
	}
	kp = *(*int32)(unsafe.Add(e, uint32(l0)+32))
	kq = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	kr = *(*int32)(unsafe.Add(e, uint32(l0)+24))
	ks = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	kt = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	ku = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	kv = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	kw = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	kx = *(*int32)(unsafe.Add(e, uint32(l0)))
	ky = *(*int32)(unsafe.Add(e, uint32(l0)+36))
	D = kw
	y = kq
	z = kr
	A = ks
	B = kt
	C = 0
	E = ku
	F = kv
	G = kx
	K = ky
	for {
		f = l1 + C
		g = *(*int32)(unsafe.Add(e, uint32(f+60)))
		h = *(*int32)(unsafe.Add(e, uint32(f+56)))
		i = *(*int32)(unsafe.Add(e, uint32(f+52)))
		j = *(*int32)(unsafe.Add(e, uint32(f+48)))
		k = *(*int32)(unsafe.Add(e, uint32(f+36)))
		l = *(*int32)(unsafe.Add(e, uint32(f+32)))
		n = *(*int32)(unsafe.Add(e, uint32(f+28)))
		a = 24
		o = *(*int32)(unsafe.Add(e, uint32(f+a)))
		p = *(*int32)(unsafe.Add(e, uint32(f+4)))
		q = *(*int32)(unsafe.Add(e, uint32(f)))
		r = *(*int32)(unsafe.Add(e, uint32(f+44)))
		s = *(*int32)(unsafe.Add(e, uint32(f+40)))
		b = 20
		t = *(*int32)(unsafe.Add(e, uint32(f+b)))
		c = 16
		u = *(*int32)(unsafe.Add(e, uint32(f+c)))
		v = *(*int32)(unsafe.Add(e, uint32(f+12)))
		w = *(*int32)(unsafe.Add(e, uint32(f+8)))
		H = C + (x + kp)
		I = K + base.B2i32(uint32(H) < uint32(x))
		*(*int32)(unsafe.Add(e, uint32(l0)+36)) = I
		*(*int32)(unsafe.Add(e, uint32(l0)+32)) = H
		L = u + (z + F)
		N = base.I32_rotl(L^(ko^528734635), c)
		O = N + 1013904242
		P = base.I32_rotl(O^z, b)
		Q = t + L + P
		R = base.I32_rotl(Q^N, a)
		S = R + O
		d = 25
		T = base.I32_rotl(S^P, d)
		U = w + (D + A)
		V = base.I32_rotl(U^I^-1694144372, c)
		W = V - 1150833019
		X = base.I32_rotl(W^A, b)
		Y = v + U + X
		Z = s + (T + Y)
		aa = q + (B + G)
		ab = base.I32_rotl(H^aa^1359893119, c)
		ac = ab + 1779033703
		ad = base.I32_rotl(ac^B, b)
		ae = p + aa + ad
		af = base.I32_rotl(ae^ab, a)
		ag = base.I32_rotl(Z^af, c)
		ah = o + (y + E)
		ai = base.I32_rotl(ah^(kn^1541459225), c)
		aj = ai - 1521486534
		ak = base.I32_rotl(aj^y, b)
		al = n + ah + ak
		am = base.I32_rotl(al^ai, a)
		an = am + aj
		ao = ag + an
		ap = base.I32_rotl(ao^T, b)
		aq = r + Z + ap
		ar = base.I32_rotl(aq^ag, a)
		as = ar + ao
		at = base.I32_rotl(as^ap, d)
		au = base.I32_rotl(an^ak, d)
		av = j + (au + Q)
		aw = base.I32_rotl(V^Y, a)
		ax = base.I32_rotl(av^aw, c)
		ay = af + ac
		az = ax + ay
		aA = base.I32_rotl(az^au, b)
		aB = i + av + aA
		aC = k + at + aB
		aD = base.I32_rotl(ay^ad, d)
		aE = h + (al + aD)
		aF = base.I32_rotl(R^aE, c)
		aG = aw + W
		aH = aF + aG
		aI = base.I32_rotl(aH^aD, b)
		aJ = g + aE + aI
		aK = base.I32_rotl(aJ^aF, a)
		aL = base.I32_rotl(aK^aC, c)
		aM = base.I32_rotl(aG^X, d)
		aN = l + (aM + ae)
		aO = base.I32_rotl(aN^am, c)
		aP = aO + S
		aQ = base.I32_rotl(aP^aM, b)
		aR = k + aN + aQ
		aS = base.I32_rotl(aR^aO, a)
		aT = aS + aP
		aU = aL + aT
		aV = base.I32_rotl(aU^at, b)
		aW = g + aC + aV
		aX = base.I32_rotl(ax^aB, a)
		aY = aX + az
		aZ = base.I32_rotl(aY^aA, d)
		a0 = i + aZ + aJ
		a1 = base.I32_rotl(aS^a0, c)
		a2 = a1 + as
		a3 = base.I32_rotl(a2^aZ, b)
		a4 = o + a0 + a3
		a5 = base.I32_rotl(a4^a1, a)
		a6 = a5 + a2
		a7 = base.I32_rotl(a6^a3, d)
		a8 = r + aW + a7
		a9 = base.I32_rotl(aQ^aT, d)
		ba = u + a9 + aq
		bb = aH + aK
		bc = base.I32_rotl(ba^aX, c)
		bd = bb + bc
		be = base.I32_rotl(bd^a9, b)
		bf = l + ba + be
		bg = base.I32_rotl(bf^bc, a)
		bh = base.I32_rotl(a8^bg, c)
		bi = base.I32_rotl(bb^aI, d)
		bj = bi + (aR + h)
		bk = base.I32_rotl(bj^ar, c)
		bl = bk + aY
		bm = base.I32_rotl(bl^bi, b)
		bn = s + bj + bm
		bo = base.I32_rotl(bn^bk, a)
		bp = bo + bl
		bq = bh + bp
		br = base.I32_rotl(bq^a7, b)
		bs = n + a8 + br
		bt = base.I32_rotl(bs^bh, a)
		bu = bt + bq
		bv = base.I32_rotl(bu^br, d)
		bw = base.I32_rotl(bm^bp, d)
		bx = t + (bw + a4)
		by = base.I32_rotl(aL^aW, a)
		bz = base.I32_rotl(bx^by, c)
		bA = bd + bg
		bB = bz + bA
		bC = base.I32_rotl(bB^bw, b)
		bD = v + bx + bC
		bE = g + bv + bD
		bF = base.I32_rotl(bA^be, d)
		bG = p + bF + bn
		bH = base.I32_rotl(bG^a5, c)
		bI = aU + by
		bJ = bH + bI
		bK = base.I32_rotl(bJ^bF, b)
		bL = j + bG + bK
		bM = base.I32_rotl(bL^bH, a)
		bN = base.I32_rotl(bE^bM, c)
		bO = base.I32_rotl(bI^aV, d)
		bP = q + (bO + bf)
		bQ = base.I32_rotl(bP^bo, c)
		bR = bQ + a6
		bS = base.I32_rotl(bR^bO, b)
		bT = w + bP + bS
		bU = base.I32_rotl(bT^bQ, a)
		bV = bU + bR
		bW = bN + bV
		bX = base.I32_rotl(bW^bv, b)
		bY = i + (bX + bE)
		bZ = base.I32_rotl(bz^bD, a)
		b0 = bZ + bB
		b1 = base.I32_rotl(b0^bC, d)
		b2 = b1 + (bL + r)
		b3 = base.I32_rotl(bU^b2, c)
		b4 = b3 + bu
		b5 = base.I32_rotl(b4^b1, b)
		b6 = l + b2 + b5
		b7 = base.I32_rotl(b6^b3, a)
		b8 = b7 + b4
		b9 = base.I32_rotl(b8^b5, d)
		ca = k + (bY + b9)
		cb = base.I32_rotl(bV^bS, d)
		cc = t + (cb + bs)
		cd = base.I32_rotl(cc^bZ, c)
		ce = bM + bJ
		cf = cd + ce
		cg = base.I32_rotl(cf^cb, b)
		ch = w + cc + cg
		ci = base.I32_rotl(ch^cd, a)
		cj = base.I32_rotl(ca^ci, c)
		ck = base.I32_rotl(ce^bK, d)
		cl = j + ck + bT
		cm = base.I32_rotl(cl^bt, c)
		cn = b0 + cm
		co = base.I32_rotl(cn^ck, b)
		cp = q + cl + co
		cq = base.I32_rotl(cp^cm, a)
		cr = cq + cn
		cs = cj + cr
		ct = base.I32_rotl(cs^b9, b)
		cu = u + ca + ct
		cv = base.I32_rotl(bN^bY, a)
		cw = cv + bW
		cx = base.I32_rotl(cw^bX, d)
		cy = n + (cx + ch)
		cz = base.I32_rotl(cq^cy, c)
		cA = cz + b8
		cB = base.I32_rotl(cA^cx, b)
		cC = p + cy + cB
		cD = base.I32_rotl(cC^cz, a)
		cE = cD + cA
		cF = base.I32_rotl(cE^cB, d)
		cG = r + (cu + cF)
		cH = base.I32_rotl(cr^co, d)
		cI = s + (b6 + cH)
		cJ = base.I32_rotl(cI^cv, c)
		cK = ci + cf
		cL = cJ + cK
		cM = base.I32_rotl(cL^cH, b)
		cN = h + cI + cM
		cO = base.I32_rotl(cN^cJ, a)
		cP = base.I32_rotl(cG^cO, c)
		cQ = base.I32_rotl(cK^cg, d)
		cR = cQ + (cp + v)
		cS = base.I32_rotl(b7^cR, c)
		cT = cw + cS
		cU = base.I32_rotl(cT^cQ, b)
		cV = o + (cU + cR)
		cW = base.I32_rotl(cV^cS, a)
		cX = cW + cT
		cY = cP + cX
		cZ = base.I32_rotl(cY^cF, b)
		c0 = h + cG + cZ
		c1 = base.I32_rotl(cj^cu, a)
		c2 = c1 + cs
		c3 = base.I32_rotl(c2^ct, d)
		c4 = cN + n + c3
		c5 = base.I32_rotl(cW^c4, c)
		c6 = c5 + cE
		c7 = base.I32_rotl(c6^c3, b)
		c8 = k + c4 + c7
		c9 = base.I32_rotl(c8^c5, a)
		da = c9 + c6
		db = base.I32_rotl(da^c7, d)
		dc = g + (c0 + db)
		dd = base.I32_rotl(cX^cU, d)
		de = i + dd + cC
		df = base.I32_rotl(c1^de, c)
		dg = cO + cL
		dh = df + dg
		di = base.I32_rotl(dh^dd, b)
		dj = j + (di + de)
		dk = base.I32_rotl(dj^df, a)
		dl = base.I32_rotl(dc^dk, c)
		dm = base.I32_rotl(dg^cM, d)
		dn = v + dm + cV
		do = base.I32_rotl(dn^cD, c)
		dp = c2 + do
		dq = base.I32_rotl(dp^dm, b)
		dr = p + dn + dq
		ds = base.I32_rotl(dr^do, a)
		dt = ds + dp
		du = dl + dt
		dv = base.I32_rotl(du^db, b)
		dw = l + dc + dv
		dx = base.I32_rotl(cP^c0, a)
		dy = dx + cY
		dz = base.I32_rotl(dy^cZ, d)
		dA = dj + u + dz
		dB = base.I32_rotl(dA^ds, c)
		dC = dB + da
		dD = base.I32_rotl(dC^dz, b)
		dE = q + (dD + dA)
		dF = base.I32_rotl(dE^dB, a)
		dG = dF + dC
		dH = base.I32_rotl(dG^dD, d)
		dI = s + (dw + dH)
		dJ = base.I32_rotl(dt^dq, d)
		dK = w + (c8 + dJ)
		dL = base.I32_rotl(dK^dx, c)
		dM = dh + dk
		dN = dL + dM
		dO = base.I32_rotl(dN^dJ, b)
		dP = o + dK + dO
		dQ = base.I32_rotl(dP^dL, a)
		dR = base.I32_rotl(dI^dQ, c)
		dS = base.I32_rotl(dM^di, d)
		dT = t + (dS + dr)
		dU = base.I32_rotl(dT^c9, c)
		dV = dU + dy
		dW = base.I32_rotl(dV^dS, b)
		dX = s + dT + dW
		dY = base.I32_rotl(dX^dU, a)
		dZ = dY + dV
		d0 = dR + dZ
		d1 = base.I32_rotl(d0^dH, b)
		d2 = g + dI + d1
		d3 = base.I32_rotl(dl^dw, a)
		d4 = d3 + du
		d5 = base.I32_rotl(d4^dv, d)
		d6 = dP + k + d5
		d7 = base.I32_rotl(dY^d6, c)
		d8 = d7 + dG
		d9 = base.I32_rotl(d8^d5, b)
		ea = q + d6 + d9
		eb = base.I32_rotl(ea^d7, a)
		ec = eb + d8
		ed = base.I32_rotl(ec^d9, d)
		ee = v + (d2 + ed)
		ef = base.I32_rotl(dZ^dW, d)
		eg = w + ef + dE
		eh = base.I32_rotl(eg^d3, c)
		ei = dQ + dN
		ej = eh + ei
		ek = base.I32_rotl(ej^ef, b)
		el = u + eg + ek
		em = base.I32_rotl(el^eh, a)
		en = base.I32_rotl(ee^em, c)
		eo = base.I32_rotl(ei^dO, d)
		ep = t + eo + dX
		eq = base.I32_rotl(ep^dF, c)
		er = d4 + eq
		es = base.I32_rotl(er^eo, b)
		et = n + ep + es
		eu = base.I32_rotl(et^eq, a)
		ev = eu + er
		ew = en + ev
		ex = base.I32_rotl(ew^ed, b)
		ey = i + ee + ex
		ez = base.I32_rotl(ey^en, a)
		eA = em + ej
		eB = base.I32_rotl(eA^ek, d)
		eC = eB + (et + r)
		eD = base.I32_rotl(dR^d2, a)
		eE = eD + d0
		eF = base.I32_rotl(eb^eC, c)
		eG = eE + eF
		eH = base.I32_rotl(eG^eB, b)
		eI = j + eC + eH
		eJ = base.I32_rotl(eI^eF, a)
		eK = eJ + eG
		eL = base.I32_rotl(eK^eH, d)
		eM = base.I32_rotl(d1^eE, d)
		eN = o + (eM + el)
		eO = base.I32_rotl(eu^eN, c)
		eP = eO + ec
		eQ = base.I32_rotl(eP^eM, b)
		eR = l + eN + eQ
		eS = q + eL + eR
		eT = base.I32_rotl(ez^eS, c)
		eU = base.I32_rotl(ev^es, d)
		eV = h + (ea + eU)
		eW = base.I32_rotl(eV^eD, c)
		eX = eW + eA
		eY = base.I32_rotl(eX^eU, b)
		eZ = p + eV + eY
		e0 = base.I32_rotl(eZ^eW, a)
		e1 = e0 + eX
		e2 = eT + e1
		e3 = base.I32_rotl(e2^eL, b)
		e4 = r + (e3 + eS)
		e5 = base.I32_rotl(e4^eT, a)
		e6 = base.I32_rotl(eO^eR, a)
		e7 = e6 + eP
		e8 = base.I32_rotl(e7^eQ, d)
		e9 = l + e8 + ey
		fa = base.I32_rotl(e0^e9, c)
		fb = fa + eK
		fc = base.I32_rotl(fb^e8, b)
		fd = v + e9 + fc
		fe = ew + ez
		ff = base.I32_rotl(fe^ex, d)
		fg = eZ + w + ff
		fh = base.I32_rotl(eJ^fg, c)
		fi = fh + e7
		fj = base.I32_rotl(fi^ff, b)
		fk = j + fg + fj
		fl = base.I32_rotl(fk^fh, a)
		fm = fl + fi
		fn = base.I32_rotl(fm^fj, d)
		fo = p + fd + fn
		fp = base.I32_rotl(e5^fo, c)
		fq = base.I32_rotl(e1^eY, d)
		fr = o + (fq + eI)
		fs = base.I32_rotl(e6^fr, c)
		ft = fe + fs
		fu = base.I32_rotl(ft^fq, b)
		fv = s + fr + fu
		fw = base.I32_rotl(fv^fs, a)
		fx = fw + ft
		fy = fp + fx
		fz = base.I32_rotl(fy^fn, b)
		fA = k + (fz + fo)
		fB = base.I32_rotl(fA^fp, a)
		fC = fB + fy
		fD = base.I32_rotl(fa^fd, a)
		fE = fD + fb
		fF = base.I32_rotl(fE^fc, d)
		fG = g + (e4 + fF)
		fH = base.I32_rotl(fw^fG, c)
		fI = fH + fm
		fJ = base.I32_rotl(fI^fF, b)
		fK = h + fG + fJ
		fL = base.I32_rotl(fK^fH, a)
		fM = base.I32_rotl(fx^fu, d)
		fN = u + (fk + fM)
		fO = base.I32_rotl(fD^fN, c)
		fP = e2 + e5
		fQ = fO + fP
		fR = base.I32_rotl(fQ^fM, b)
		fS = i + fN + fR
		fT = base.I32_rotl(fS^fO, a)
		fU = fT + fQ
		fV = base.I32_rotl(fU^fR, d)
		fW = base.I32_rotl(fP^e3, d)
		fX = n + (fW + fv)
		fY = base.I32_rotl(fX^fl, c)
		fZ = fY + fE
		f0 = base.I32_rotl(fZ^fW, b)
		f1 = t + fX + f0
		f2 = p + (fV + f1)
		f3 = base.I32_rotl(fL^f2, c)
		f4 = fC + f3
		f5 = base.I32_rotl(fV^f4, b)
		f6 = g + (f2 + f5)
		f7 = base.I32_rotl(f3^f6, a)
		f8 = f4 + f7
		f9 = base.I32_rotl(fY^f1, a)
		ga = f9 + fZ
		gb = base.I32_rotl(ga^f0, d)
		gc = h + (gb + fK)
		gd = base.I32_rotl(fB^gc, c)
		ge = fU + gd
		gf = base.I32_rotl(gb^ge, b)
		gg = i + (gc + gf)
		gh = base.I32_rotl(gd^gg, a)
		gi = base.I32_rotl(fz^fC, d)
		gj = fL + fI
		gk = j + (gi + fS)
		gl = base.I32_rotl(f9^gk, c)
		gm = gj + gl
		gn = base.I32_rotl(gi^gm, b)
		gp = t + (gk + gn)
		gq = base.I32_rotl(gl^gp, a)
		gr = gm + gq
		gs = base.I32_rotl(gn^gr, d)
		gt = base.I32_rotl(gj^fJ, d)
		gu = u + (gt + fA)
		gv = base.I32_rotl(fT^gu, c)
		gw = ga + gv
		gx = base.I32_rotl(gt^gw, b)
		gy = s + (gu + gx)
		gz = l + (gs + gy)
		gA = base.I32_rotl(gh^gz, c)
		gB = f8 + gA
		gC = base.I32_rotl(gs^gB, b)
		gD = r + (gz + gC)
		gE = base.I32_rotl(gA^gD, a)
		gF = gB + gE
		gG = base.I32_rotl(gv^gy, a)
		gH = gw + gG
		gI = base.I32_rotl(gx^gH, d)
		gJ = k + (gI + gg)
		gK = base.I32_rotl(f7^gJ, c)
		gL = gr + gK
		gM = base.I32_rotl(gI^gL, b)
		gN = w + (gJ + gM)
		gO = base.I32_rotl(gK^gN, a)
		gP = base.I32_rotl(f5^f8, d)
		gQ = gh + ge
		gR = q + (gp + gP)
		gS = base.I32_rotl(gG^gR, c)
		gT = gQ + gS
		gU = base.I32_rotl(gP^gT, b)
		gV = n + (gR + gU)
		gW = base.I32_rotl(gS^gV, a)
		gX = gT + gW
		gY = base.I32_rotl(gU^gX, d)
		gZ = base.I32_rotl(gf^gQ, d)
		g0 = o + (gZ + f6)
		g1 = base.I32_rotl(gq^g0, c)
		g2 = gH + g1
		g3 = base.I32_rotl(gZ^g2, b)
		g4 = v + (g0 + g3)
		g5 = n + (gY + g4)
		g6 = base.I32_rotl(gO^g5, c)
		g7 = gF + g6
		g8 = base.I32_rotl(gY^g7, b)
		g9 = h + (g5 + g8)
		ha = base.I32_rotl(g6^g9, a)
		hb = g7 + ha
		hc = base.I32_rotl(g1^g4, a)
		hd = g2 + hc
		he = base.I32_rotl(g3^hd, d)
		hf = j + (he + gN)
		hg = base.I32_rotl(gE^hf, c)
		hh = gX + hg
		hi = base.I32_rotl(he^hh, b)
		hj = p + (hf + hi)
		hk = base.I32_rotl(hg^hj, a)
		hl = base.I32_rotl(gC^gF, d)
		hm = gL + gO
		hn = i + (gV + hl)
		ho = base.I32_rotl(hc^hn, c)
		hp = hm + ho
		hq = base.I32_rotl(hl^hp, b)
		hr = r + (hn + hq)
		hs = base.I32_rotl(ho^hr, a)
		ht = hp + hs
		hu = base.I32_rotl(hq^ht, d)
		hv = base.I32_rotl(gM^hm, d)
		hw = v + (hv + gD)
		hx = base.I32_rotl(gW^hw, c)
		hy = hd + hx
		hz = base.I32_rotl(hv^hy, b)
		hA = k + (hw + hz)
		hB = w + (hu + hA)
		hC = base.I32_rotl(hk^hB, c)
		hD = hb + hC
		hE = base.I32_rotl(hu^hD, b)
		hF = s + (hB + hE)
		hG = base.I32_rotl(hC^hF, a)
		hH = hD + hG
		hI = base.I32_rotl(hx^hA, a)
		hJ = hy + hI
		hK = base.I32_rotl(hz^hJ, d)
		hL = l + (hK + hj)
		hM = base.I32_rotl(ha^hL, c)
		hN = hM + ht
		hO = base.I32_rotl(hK^hN, b)
		hP = o + (hL + hO)
		hQ = base.I32_rotl(hM^hP, a)
		hR = base.I32_rotl(g8^hb, d)
		hS = hh + hk
		hT = t + (hr + hR)
		hU = base.I32_rotl(hI^hT, c)
		hV = hS + hU
		hW = base.I32_rotl(hR^hV, b)
		hX = q + (hT + hW)
		hY = base.I32_rotl(hU^hX, a)
		hZ = hV + hY
		h0 = base.I32_rotl(hW^hZ, d)
		h1 = base.I32_rotl(hS^hi, d)
		h2 = g + (h1 + g9)
		h3 = base.I32_rotl(h2^hs, c)
		h4 = hJ + h3
		h5 = base.I32_rotl(h1^h4, b)
		h6 = u + (h2 + h5)
		h7 = h + (h0 + h6)
		h8 = base.I32_rotl(hQ^h7, c)
		h9 = hH + h8
		ia = base.I32_rotl(h0^h9, b)
		ib = k + (h7 + ia)
		ic = base.I32_rotl(h8^ib, a)
		id = h9 + ic
		ie = base.I32_rotl(h6^h3, a)
		ig = h4 + ie
		ih = base.I32_rotl(h5^ig, d)
		ii = r + (ih + hP)
		ij = base.I32_rotl(hG^ii, c)
		ik = ij + hZ
		il = base.I32_rotl(ih^ik, b)
		im = v + (ii + il)
		in = base.I32_rotl(ij^im, a)
		io = base.I32_rotl(hE^hH, d)
		ip = hN + hQ
		iq = o + (hX + io)
		ir = base.I32_rotl(ie^iq, c)
		is = ip + ir
		it = base.I32_rotl(io^is, b)
		iu = g + (iq + it)
		iv = base.I32_rotl(ir^iu, a)
		iw = is + iv
		ix = base.I32_rotl(it^iw, d)
		iy = base.I32_rotl(hO^ip, d)
		iz = q + (iy + hF)
		iA = base.I32_rotl(hY^iz, c)
		iB = ig + iA
		iC = base.I32_rotl(iy^iB, b)
		iD = l + (iz + iC)
		iE = s + (ix + iD)
		iF = base.I32_rotl(in^iE, c)
		iG = id + iF
		iH = base.I32_rotl(ix^iG, b)
		iI = t + (iE + iH)
		iJ = base.I32_rotl(iF^iI, a)
		iK = iG + iJ
		iL = base.I32_rotl(iA^iD, a)
		iM = iB + iL
		iN = base.I32_rotl(iC^iM, d)
		iO = p + (iN + im)
		iP = base.I32_rotl(ic^iO, c)
		iQ = iP + iw
		iR = base.I32_rotl(iN^iQ, b)
		iS = u + (iO + iR)
		iT = base.I32_rotl(iP^iS, a)
		iU = base.I32_rotl(ia^id, d)
		iV = ik + in
		iW = j + (iu + iU)
		iX = base.I32_rotl(iL^iW, c)
		iY = iV + iX
		iZ = base.I32_rotl(iU^iY, b)
		i0 = w + (iW + iZ)
		i1 = base.I32_rotl(iX^i0, a)
		i2 = iY + i1
		i3 = base.I32_rotl(iZ^i2, d)
		i4 = base.I32_rotl(iV^il, d)
		i5 = i + (i4 + ib)
		i6 = base.I32_rotl(iv^i5, c)
		i7 = iM + i6
		i8 = base.I32_rotl(i4^i7, b)
		i9 = n + (i5 + i8)
		ja = l + (i3 + i9)
		jb = base.I32_rotl(iT^ja, c)
		jc = iK + jb
		jd = base.I32_rotl(i3^jc, b)
		je = u + (ja + jd)
		jf = base.I32_rotl(jb^je, a)
		jg = jc + jf
		jh = base.I32_rotl(i6^i9, a)
		ji = i7 + jh
		jj = base.I32_rotl(i8^ji, d)
		jk = n + (jj + iS)
		jl = base.I32_rotl(iJ^jk, c)
		jm = jl + i2
		jn = base.I32_rotl(jj^jm, b)
		jo = o + (jk + jn)
		jp = base.I32_rotl(jl^jo, a)
		jq = base.I32_rotl(iH^iK, d)
		jr = iQ + iT
		js = s + (i0 + jq)
		jt = base.I32_rotl(jh^js, c)
		ju = jr + jt
		jv = base.I32_rotl(jq^ju, b)
		jw = w + (jv + js)
		jx = base.I32_rotl(jt^jw, a)
		jy = ju + jx
		jz = base.I32_rotl(jv^jy, d)
		jA = base.I32_rotl(iR^jr, d)
		jB = p + (jA + iI)
		jC = base.I32_rotl(i1^jB, c)
		jD = ji + jC
		jE = base.I32_rotl(jA^jD, b)
		jF = t + (jB + jE)
		jG = i + (jz + jF)
		jH = base.I32_rotl(jp^jG, c)
		jI = jg + jH
		jJ = base.I32_rotl(jz^jI, b)
		jK = q + (jG + jJ)
		jL = base.I32_rotl(jH^jK, a)
		jM = jI + jL
		jN = jm + jp
		jO = base.I32_rotl(jn^jN, d)
		jP = k + (jO + je)
		jQ = base.I32_rotl(jC^jF, a)
		jR = jD + jQ
		jS = base.I32_rotl(jP^jx, c)
		jT = jR + jS
		jU = base.I32_rotl(jO^jT, b)
		jV = h + (jP + jU)
		jW = D ^ jM ^ jV
		*(*int32)(unsafe.Add(e, uint32(l0)+4)) = jW
		jX = base.I32_rotl(jS^jV, a)
		jY = jX ^ (B ^ base.I32_rotl(jM^jJ, d))
		*(*int32)(unsafe.Add(e, uint32(l0)+16)) = jY
		jZ = base.I32_rotl(jE^jR, d)
		j0 = v + (jZ + jo)
		j1 = base.I32_rotl(jf^j0, c)
		j2 = jy + j1
		j3 = base.I32_rotl(jZ^j2, b)
		j4 = j + (j0 + j3)
		j5 = base.I32_rotl(j1^j4, a)
		j6 = j2 + j5
		j7 = base.I32_rotl(jd^jg, d)
		j8 = g + (j7 + jw)
		j9 = base.I32_rotl(j8^jQ, c)
		ka = jN + j9
		kb = base.I32_rotl(j7^ka, b)
		kc = r + (j8 + kb)
		kd = G ^ j6 ^ kc
		*(*int32)(unsafe.Add(e, uint32(l0))) = kd
		ke = jX + jT
		kf = E ^ ke ^ jK
		*(*int32)(unsafe.Add(e, uint32(l0)+12)) = kf
		kg = base.I32_rotl(j9^kc, a)
		kh = ka + kg
		ki = F ^ kh ^ j4
		*(*int32)(unsafe.Add(e, uint32(l0)+8)) = ki
		kj = y ^ base.I32_rotl(j6^j3, d) ^ kg
		*(*int32)(unsafe.Add(e, uint32(l0)+28)) = kj
		kk = z ^ base.I32_rotl(ke^jU, d) ^ jL
		*(*int32)(unsafe.Add(e, uint32(l0)+24)) = kk
		kl = A ^ base.I32_rotl(kb^kh, d) ^ j5
		*(*int32)(unsafe.Add(e, uint32(l0)+20)) = kl
		km = C + x
		if l2 != km {
			D = jW
			y = kj
			z = kk
			A = kl
			B = jY
			C = km
			E = kf
			F = ki
			G = kd
			K = I
			continue
		}
		break
		break
	}
	return
}
func Fn19369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var hn, aF, cd, ho, hp, ce, hq, cf, hr, hs, cg, ht, bQ, cH, hu, hv int32
	var hw, cI, hx, hy, hz, hA, hB, cJ, hC, cK, hD, hE, ch, hF, hG, hH int32
	var ci, hI, bR, bS, bu, cj, o, ck, cl, cL, hJ, hK, hL, i, cm, aD int32
	var bv, hM, y, hN, cM, cN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, c int32
	var cO, cn, ay, id, cP, az, cQ, co, cR, cS, cT, cU, cV, cW, ie, ig int32
	var cX, aA, cp, cY, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var it, d, cZ, cq, aB, iu, c0, aC, c1, cr, c2, c3, c4, c5, c6, c7 int32
	var j, v, w, iv, cs, c8, V, c9, aG, W, iw, da, db, ct, dc, dd int32
	var de, cu, df, x, dg, dh, di, ix, dj, dk, r, iy, iz, iA, iB, iC int32
	var iD, dl, iE, aE int32
	var iF, iG, iH, iI, aH, z, iJ, iK, T, cv, dm, l, dn, e, aI, iL int64
	var aJ, p, aK, A, iM, av, iN, aL, aM, B, iO, iP, aN, C, iQ, bT int64
	var aO, D, iR, iS, bw, aP, E, do, dp, s, iT, iU, dq, dr, ds, dt int64
	var du, dv, iV, iW, bx, dw, dx, dy, dz, aQ, iX, iY, dA, dB, dC, dD int64
	var aR, dE, dF, dG, dH, iZ, i0, dI, dJ, dK, dL, aS, aT, dM, dN, dO int64
	var dP, i1, i2, i3, dQ, dR, aU, dS, dT, dU, dV, dW, dX, aV, i4, i5 int64
	var i6, dY, dZ, d0, d1, i7, i8, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, cw, aW, bU, i9, by, eh, ja, jb, ei, cx int64
	var jc, bV, jd, ej, ek, je, bz, el, jf, jg, em, en, jh, bA, ji, eo int64
	var jj, ep, jk, bW, jl, jm, bB, jn, jo, jp, bX, jq, jr, bY, js, jt int64
	var bC, ju, jv, jw, bZ, jx, jy, eq, cy, jz, jA, jB, jC, aX, F, jD int64
	var jE, U, cz, er, n, es, f, aY, jF, aZ, q, a0, G, jG, aw, jH int64
	var a1, a2, H, jI, jJ, a3, I, jK, b0, a4, J, jL, jM, bD, a5, K int64
	var et, eu, t, jN, jO, ev, ew, ex, ey, ez, eA, jP, jQ, bE, eB, eC int64
	var eD, eE, a6, jR, jS, eF, eG, eH, eI, a7, eJ, eK, eL, eM, jT, jU int64
	var eN, eO, eP, eQ, a8, a9, eR, eS, eT, eU, jV, jW, jX, eV, eW, ba int64
	var eX, eY, eZ, e0, e1, e2, bb, jY, jZ, j0, e3, e4, e5, e6, j1, j2 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, cA int64
	var bc, b1, j3, bF, fm, j4, j5, fn, cB, j6, b2, j7, fo, fp, j8, bG int64
	var fq, j9, ka, fr, fs, kb, bH, kc, ft, kd, fu, ke, b3, kf, kg, bI int64
	var kh, ki, kj, b4, kk, kl, b5, km, kn, bJ, ko, kp, kq, b6, kr, ks int64
	var fv, cC, kt, ku, kv, kw, kx, ky, u, bd, X, Y, kz, L, kA, ax int64
	var k, Z, aa, kB, kC, ab, ac, kD, kE, ad, ae, kF, kG, be, af, kH int64
	var kI, ag, fw, g, fx, b, fy, fz, fA, fB, fC, bf, N, fD, fE, bg int64
	var O, h, bh, P, ah, ai, kJ, kK, bK, aj, kL, kM, ak, fF, fG, fH int64
	var fI, bi, Q, kN, kO, al, am, kP, bj, an, ao, kQ, kR, ap, kS, aq int64
	var ar, kT, kU, as, kV, kW, at, au, kX, kY, fJ, fK, fL, fM, kZ, k0 int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, bk, R, fX, fY, fZ, f0 int64
	var f1, f2, bl, k1, k2, f3, bm, S, f4, f5, f6, f7, f8, f9, ga, gb int64
	var gc, gd, ge, gf, bn, bo, k3, k4, gg, gh, gi, gj, gk, gl, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, bp, bq, gA, gB, gC int64
	var gD, gE, gF, br, k5, k6, k7, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, bs, k8, k9, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, cD, bt, b7, la, bL int64
	var hd, lb, lc, he, cE, ld, b8, cF, le, hf, hg, lf, bM, hh, lg, lh int64
	var hi, hj, li, bN, lj, hk, lk, hl, ll, b9, lm, ln, bO, lo, lp, lq int64
	var ca, lr, ls, cb, lt, lu, bP, lv, lw, lx, cc, ly, lz, hm, cG, lA int64
	var lB, lC, lD int64
	hn = m.G0
	aF = hn - 80
	m.G0 = aF
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto g
	}
	if uint32(l3) <= 63 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+68))
	if cf == 0 {
		goto i
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	cH = bQ & 2
	if bQ&8 != 0 {
		goto j
	}
	if cH == 0 {
		bR = l4
		bS = l5
		bu = bQ
		cj = cf
		goto d
	}
	Fn14959(m)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	Fn14960(m, 8983315, 479, 8676664)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ci = 0
	Fn14961(m, 57, 243, ci, ci)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	aE = ci
c:
	m.G0 = aF + 80
	return aE
e:
	aE = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 64
	goto e
h:
	Fn14959(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	Fn14960(m, 8983315, 434, 8676664)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	ce = 0
	Fn14961(m, 57, 106, ce, ce)
	a = m.M
	hq = m.ExcPending
	if hq == 0 {
		aE = ce
		goto c
	}
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	Fn14960(m, 8983315, 438, 8676664)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cg = 0
	Fn14961(m, 57, 221, cg, cg)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	aE = cg
	goto c
d:
	o = 0
	ck = 1
	cl = int32(uint32(bu)>>2) & ck
	cL = int32(uint32(bu)>>3) & ck
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	hK = *(*int32)(unsafe.Add(a, uint32(l0)))
	hL = m.G0
	i = hL - 368
	m.G0 = i
	cm = l0 + 273
	if cm != 0 {
		goto k
	}
	aD = o
l:
	bv = Fn15034(m, hK, 9193169, 0)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	y = Fn15015(m)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if aD != 0 {
		goto m
	}
	cM = int32(uint32(bu)>>4) & ck
n:
	if cM != 0 {
		r = o
		goto b
	}
	if aD != 0 {
		goto o
	}
	cN = 1
p:
	if cN == 0 {
		r = o
		goto b
	}
	if bv == 0 {
		r = o
		goto b
	}
	if y == 0 {
		r = o
		goto b
	}
	hO = Fn15022(m, y, bv)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO == 0 {
		r = o
		goto b
	}
	hQ = Fn15023(m, y, cj, 32)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	if hQ == 0 {
		r = o
		goto b
	}
	hS = Fn15025(m, y, i+304, i+12)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS == 0 {
		r = o
		goto b
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+304)))
	hV = hU & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+304)) = uint8(hV)
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+335)))
	hX = hW&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(i)+335)) = uint8(hX)
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(i)+112)) = uint8(hY)
	iF = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = iF
	iG = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = iG
	iH = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = iH
	iI = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = iI
	hZ = Fn15022(m, y, bv)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ == 0 {
		r = o
		goto b
	}
	if cl == 0 {
		goto f
	}
	if 255 < uint32(aD) {
		r = o
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+241)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(i)+240)) = uint8(cL)
	h1 = Fn15023(m, y, i+80, 32)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 == 0 {
		r = o
		goto b
	}
	h3 = Fn15023(m, y, i+240, 2)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 == 0 {
		r = o
		goto b
	}
	h5 = Fn15023(m, y, cm, aD)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if h5 != 0 {
		goto f
	}
	r = o
b:
	Fn15844(m, i+240, 64)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	Fn15844(m, i+304, 64)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	Fn15012(m, bv)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	Fn15016(m, y)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.G0 = i + 368
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 64
	goto e
j:
	if cH == 0 {
		goto r
	}
	cK = 64
	if l5 == cK {
		bR = l4
		bS = cK
		bu = bQ
		cj = cf
		goto d
	}
	Fn14959(m)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	Fn14960(m, 8983315, 473, 8676664)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ch = 0
	Fn14961(m, 57, 166, ch, ch)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	aE = ch
	goto c
r:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)))
	hv = Fn15033(m, hu, l4, l5, aF+16, aF+12)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv == 0 {
		goto s
	}
	cI = 64
	hx = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if hx == cI {
		hy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
		hz = *(*int32)(unsafe.Add(a, uint32(cd)+68))
		bR = aF + 16
		bS = cI
		bu = hy
		cj = hz
		goto d
	}
s:
	Fn14959(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	Fn14960(m, 8983315, 467, 8676664)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	cJ = 0
	Fn14961(m, 57, 241, cJ, cJ)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	aE = 0
	goto c
k:
	aD = hJ
	goto l
m:
	cM = 0
	goto n
o:
	cN = cl
	goto p
f:
	h7 = Fn15023(m, y, i+336, 32)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if h7 == 0 {
		r = o
		goto b
	}
	h9 = Fn15023(m, y, bR, bS)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 == 0 {
		r = o
		goto b
	}
	ib = Fn15025(m, y, i+240, i+12)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if ib == 0 {
		r = o
		goto b
	}
	c = i + 240
	cO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = 5
	ay = 2097151
	id = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aH = base.I64_extend_i32_u(int32(uint32(id) >> 3))
	z = -683901
	iJ = int64(*(*uint16)(unsafe.Add(a, uint32(c)+42)))
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	T = 16
	cv = 2031616
	dm = aH*z + (iJ | iK<<(uint(T)%64)&cv)
	l = -1048576
	dn = dm - l
	e = 21
	aI = base.I64_extend_i32_u(int32(uint32(cO)>>(uint(cn)%32))&ay) + dn>>(uint(e)%64)
	iL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+49)))
	aJ = 7
	p = 2097151
	aK = int64(uint64(iL)>>(uint(aJ)%64)) & p
	A = -997805
	cP = *(*int32)(unsafe.Add(a, uint32(c)+23))
	az = 24
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	av = 8
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	aL = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	co = 4
	aM = base.I64_extend_i32_u(int32(uint32(cQ)>>(uint(co)%32)) & ay)
	B = 654183
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	aN = int64(uint64(base.I64_extend_i32_u(int32(uint32(cO)>>(uint(az)%32)))|iO<<(uint(av)%64)|iP<<(uint(T)%64))>>(uint(aL)%64)) & p
	C = 136657
	iQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+57)))
	bT = 6
	aO = int64(uint64(iQ)>>(uint(bT)%64)) & p
	D = 666643
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	iS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	bw = 1
	aP = int64(uint64(base.I64_extend_i32_u(int32(uint32(cQ)>>(uint(az)%32)))|iR<<(uint(av)%64)|iS<<(uint(T)%64))>>(uint(bw)%64)) & p
	E = 470296
	do = aK*A + int64(uint64(base.I64_extend_i32_u(int32(uint32(cP)>>(uint(az)%32)))|iM<<(uint(av)%64)|iN<<(uint(T)%64))>>(uint(aL)%64))&p + aM*B + aN*C + aO*D + aP*E
	dp = do - l
	s = -2097152
	iT = int64(*(*uint16)(unsafe.Add(a, uint32(c)+21)))
	iU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	dq = aK*E + (iT | iU<<(uint(T)%64)&cv) + aM*D + aN*B
	dr = dq - l
	ds = base.I64_extend_i32_u(int32(uint32(cP)>>(uint(cn)%32))&ay) + aK*B + aM*E + aN*A + aP*D + int64(uint64(dr)>>(uint(e)%64))
	dt = ds - l
	du = aI*z + do - dp&s + dt>>(uint(e)%64)
	dv = du - l
	cR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	bx = 3
	cS = 6
	dw = base.I64_extend_i32_u(int32(uint32(cR)>>(uint(cS)%32))&ay) + aH*A + aO*C + aP*z
	dx = dw - l
	dy = aH*C + int64(uint64(base.I64_extend_i32_u(int32(uint32(cR)>>(uint(az)%32)))|iV<<(uint(av)%64)|iW<<(uint(T)%64))>>(uint(bx)%64)) + aO*z + dx>>(uint(e)%64)
	dz = dy - l
	aQ = dm - dn&s + dz>>(uint(e)%64)
	cT = *(*int32)(unsafe.Add(a, uint32(c)+15))
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	dA = base.I64_extend_i32_u(int32(uint32(cT)>>(uint(cS)%32))&ay) + aN*D
	dB = dA - l
	dC = aK*D + int64(uint64(base.I64_extend_i32_u(int32(uint32(cT)>>(uint(az)%32)))|iX<<(uint(av)%64)|iY<<(uint(T)%64))>>(uint(bx)%64)) + aN*E + int64(uint64(dB)>>(uint(e)%64))
	dD = dC - l
	aR = dy - dz&s
	dE = dq - dr&17592183947264 + int64(uint64(dD)>>(uint(e)%64)) + aI*A + aQ*C + aR*z
	dF = dE - l
	dG = ds + aI*C - dt&s + aQ*z + dF>>(uint(e)%64)
	dH = dG - l
	cU = *(*int32)(unsafe.Add(a, uint32(c)+31))
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	dI = base.I64_extend_i32_u(int32(uint32(cU)>>(uint(co)%32))&ay) + aK*z + aM*C + aH*E + aO*B + aP*A
	dJ = dI - l
	dK = aM*z + int64(uint64(base.I64_extend_i32_u(int32(uint32(cU)>>(uint(az)%32)))|iZ<<(uint(av)%64)|i0<<(uint(T)%64))>>(uint(bw)%64))&p + aH*B + aO*A + aP*C + dJ>>(uint(e)%64)
	dL = dK - l
	aS = dw - dx&s + dL>>(uint(e)%64)
	aT = dK - dL&s
	dM = dA - dB&8796090925056 + aI*E + aQ*B + aR*A + aS*C + aT*z
	dN = dM - l
	dO = dC - dD&9223372036852678656 + aI*B + aQ*A + aR*C + aS*z + dN>>(uint(e)%64)
	dP = dO - l
	cV = *(*int32)(unsafe.Add(a, uint32(c)+10))
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	i3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	dQ = aK*C + int64(uint64(i3)>>(uint(aJ)%64))&p + aM*A + aN*z + aH*D + aO*E + aP*B + dp>>(uint(e)%64)
	dR = dQ - l
	aU = dI - dJ&s + dR>>(uint(e)%64)
	dS = base.I64_extend_i32_u(int32(uint32(cV)>>(uint(co)%32))&ay) + aQ*D + aR*E + aS*B + aT*A + aU*C
	dT = dS - l
	dU = aI*D + int64(uint64(base.I64_extend_i32_u(int32(uint32(cV)>>(uint(az)%32)))|i1<<(uint(av)%64)|i2<<(uint(T)%64))>>(uint(bw)%64))&p + aQ*E + aR*B + aS*A + aT*C + aU*z + dT>>(uint(e)%64)
	dV = dU - l
	dW = dQ - dR&s + dv>>(uint(e)%64)
	dX = dW - l
	aV = dX >> (uint(e) % 64)
	i4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+7)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+2))
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	dY = aS*D + int64(uint64(base.I64_extend_i32_u(int32(uint32(cW)>>(uint(az)%32)))|i5<<(uint(av)%64)|i6<<(uint(T)%64))>>(uint(aL)%64))&p + aT*E + aU*B
	dZ = dY - l
	d0 = aR*D + int64(uint64(i4)>>(uint(aJ)%64))&p + aS*E + aT*B + aU*A + dZ>>(uint(e)%64)
	d1 = d0 - l
	i7 = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	d2 = aU*D + (i7 | i8<<(uint(T)%64)&cv)
	d3 = d2 - l
	d4 = base.I64_extend_i32_u(int32(uint32(cW)>>(uint(cn)%32))&ay) + aT*D + aU*E + d3>>(uint(e)%64)
	d5 = d4 - l
	d6 = d2 - d3&s + aV*D
	d7 = aV*E + d4 - d5&s + d6>>(uint(e)%64)
	d8 = aV*B + dY - dZ&s + d5>>(uint(e)%64) + d7>>(uint(e)%64)
	d9 = d0 + aV*A - d1&s + d8>>(uint(e)%64)
	ea = aV*C + dS - dT&s + d1>>(uint(e)%64) + d9>>(uint(e)%64)
	eb = dU + aV*z - dV&s + ea>>(uint(e)%64)
	ec = dM - dN&s + dV>>(uint(e)%64) + eb>>(uint(e)%64)
	ed = dO - dP&s + ec>>(uint(e)%64)
	ee = dE - dF&s + dP>>(uint(e)%64) + ed>>(uint(e)%64)
	ef = dG - dH&s + ee>>(uint(e)%64)
	eg = du - dv&s + dH>>(uint(e)%64) + ef>>(uint(e)%64)
	cw = eg>>(uint(e)%64) + (dW - dX&s)
	aW = cw >> (uint(e) % 64)
	bU = aW*D + d6&p
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bU)
	i9 = int64(uint64(bU) >> (uint(av) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(i9)
	by = aW*E + d7&p + bU>>(uint(e)%64)
	eh = 11
	ja = int64(uint64(by) >> (uint(eh) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ja)
	jb = int64(uint64(by) >> (uint(bx) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(jb)
	ei = 31
	cx = 5
	jc = int64(uint64(bU)>>(uint(T)%64))&ei | by<<(uint(cx)%64)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(jc)
	bV = aW*B + d8&p + by>>(uint(e)%64)
	jd = int64(uint64(bV) >> (uint(bT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(jd)
	ej = 1572864
	ek = 19
	je = bV<<(uint(aL)%64) | int64(uint64(by&ej)>>(uint(ek)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(je)
	bz = aW*A + d9&p + bV>>(uint(e)%64)
	el = 9
	jf = int64(uint64(bz) >> (uint(el) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(jf)
	jg = int64(uint64(bz) >> (uint(bw) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(jg)
	em = 2080768
	en = 14
	jh = bz<<(uint(aJ)%64) | int64(uint64(bV&em)>>(uint(en)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(jh)
	bA = aW*C + ea&p + bz>>(uint(e)%64)
	ji = int64(uint64(bA) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ji)
	eo = 4
	jj = int64(uint64(bA) >> (uint(eo) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(jj)
	ep = 17
	jk = bA<<(uint(eo)%64) | int64(uint64(bz&1966080)>>(uint(ep)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(jk)
	bW = aW*z + eb&p + bA>>(uint(e)%64)
	jl = int64(uint64(bW) >> (uint(aJ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(jl)
	jm = bW<<(uint(bw)%64) | int64(uint64(bA&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(jm)
	bB = ec&p + bW>>(uint(e)%64)
	jn = int64(uint64(bB) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(jn)
	jo = int64(uint64(bB) >> (uint(aL) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(jo)
	jp = bB<<(uint(bT)%64) | int64(uint64(bW&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(jp)
	bX = ed&p + bB>>(uint(e)%64)
	jq = int64(uint64(bX) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(jq)
	jr = int64(uint64(bX) >> (uint(cx) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jr)
	bY = ee&p + bX>>(uint(e)%64)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(bY)
	js = bX<<(uint(bx)%64) | int64(uint64(bB&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(js)
	jt = int64(uint64(bY) >> (uint(av) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(jt)
	bC = ef&p + bY>>(uint(e)%64)
	ju = int64(uint64(bC) >> (uint(eh) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(ju)
	jv = int64(uint64(bC) >> (uint(bx) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(jv)
	jw = int64(uint64(bY)>>(uint(T)%64))&ei | bC<<(uint(cx)%64)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(jw)
	bZ = eg&p + bC>>(uint(e)%64)
	jx = int64(uint64(bZ) >> (uint(bT) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(jx)
	jy = bZ<<(uint(aL)%64) | int64(uint64(bC&ej)>>(uint(ek)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(jy)
	eq = bZ >> (uint(e) % 64)
	cy = eq + cw&p
	jz = int64(uint64(cy) >> (uint(ep) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(jz)
	jA = int64(uint64(cy) >> (uint(el) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(jA)
	jB = cy<<(uint(aJ)%64) | int64(uint64(bZ&em)>>(uint(en)%64))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(jB)
	jC = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(eq)+base.I32_wrap_i64(cw)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(jC)
	Fn15326(m, i+80, i+240)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = m.G0
	cX = 176
	aA = ig - cX
	m.G0 = aA
	cp = aA + 96
	Fn15333(m, cp, i+160)
	a = m.M
	cY = aA + 48
	Fn15331(m, cY, i+80, cp)
	a = m.M
	Fn15331(m, aA, i+120, cp)
	a = m.M
	Fn15334(m, l1, aA)
	a = m.M
	Fn15334(m, aA+144, cY)
	a = m.M
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+144)))
	ij = ih ^ ii<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(ij)
	m.G0 = aA + cX
	ik = Fn15328(m, y, bv, cl, cL, cm, aD)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if ik == 0 {
		r = o
		goto b
	}
	im = Fn15023(m, y, l1, 32)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im == 0 {
		r = o
		goto b
	}
	io = Fn15023(m, y, cd+9, 32)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if io == 0 {
		r = o
		goto b
	}
	iq = Fn15023(m, y, bR, bS)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if iq == 0 {
		r = o
		goto b
	}
	is = Fn15025(m, y, i+16, i+12)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if is == 0 {
		r = o
		goto b
	}
	d = i + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cq = 5
	aB = 2097151
	iu = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aX = base.I64_extend_i32_u(int32(uint32(iu) >> 3))
	F = -683901
	jD = int64(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	U = 16
	cz = 2031616
	er = aX*F + (jD | jE<<(uint(U)%64)&cz)
	n = -1048576
	es = er - n
	f = 21
	aY = base.I64_extend_i32_u(int32(uint32(cZ)>>(uint(cq)%32))&aB) + es>>(uint(f)%64)
	jF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+49)))
	aZ = 7
	q = 2097151
	a0 = int64(uint64(jF)>>(uint(aZ)%64)) & q
	G = -997805
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+23))
	aC = 24
	jG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	aw = 8
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	a1 = 2
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cr = 4
	a2 = base.I64_extend_i32_u(int32(uint32(c1)>>(uint(cr)%32)) & aB)
	H = 654183
	jI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	a3 = int64(uint64(base.I64_extend_i32_u(int32(uint32(cZ)>>(uint(aC)%32)))|jI<<(uint(aw)%64)|jJ<<(uint(U)%64))>>(uint(a1)%64)) & q
	I = 136657
	jK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+57)))
	b0 = 6
	a4 = int64(uint64(jK)>>(uint(b0)%64)) & q
	J = 666643
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	bD = 1
	a5 = int64(uint64(base.I64_extend_i32_u(int32(uint32(c1)>>(uint(aC)%32)))|jL<<(uint(aw)%64)|jM<<(uint(U)%64))>>(uint(bD)%64)) & q
	K = 470296
	et = a0*G + int64(uint64(base.I64_extend_i32_u(int32(uint32(c0)>>(uint(aC)%32)))|jG<<(uint(aw)%64)|jH<<(uint(U)%64))>>(uint(a1)%64))&q + a2*H + a3*I + a4*J + a5*K
	eu = et - n
	t = -2097152
	jN = int64(*(*uint16)(unsafe.Add(a, uint32(d)+21)))
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	ev = a0*K + (jN | jO<<(uint(U)%64)&cz) + a2*J + a3*H
	ew = ev - n
	ex = base.I64_extend_i32_u(int32(uint32(c0)>>(uint(cq)%32))&aB) + a0*H + a2*K + a3*G + a5*J + int64(uint64(ew)>>(uint(f)%64))
	ey = ex - n
	ez = aY*F + et - eu&t + ey>>(uint(f)%64)
	eA = ez - n
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	bE = 3
	c3 = 6
	eB = base.I64_extend_i32_u(int32(uint32(c2)>>(uint(c3)%32))&aB) + aX*G + a4*I + a5*F
	eC = eB - n
	eD = aX*I + int64(uint64(base.I64_extend_i32_u(int32(uint32(c2)>>(uint(aC)%32)))|jP<<(uint(aw)%64)|jQ<<(uint(U)%64))>>(uint(bE)%64)) + a4*F + eC>>(uint(f)%64)
	eE = eD - n
	a6 = er - es&t + eE>>(uint(f)%64)
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+15))
	jR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	eF = base.I64_extend_i32_u(int32(uint32(c4)>>(uint(c3)%32))&aB) + a3*J
	eG = eF - n
	eH = a0*J + int64(uint64(base.I64_extend_i32_u(int32(uint32(c4)>>(uint(aC)%32)))|jR<<(uint(aw)%64)|jS<<(uint(U)%64))>>(uint(bE)%64)) + a3*K + int64(uint64(eG)>>(uint(f)%64))
	eI = eH - n
	a7 = eD - eE&t
	eJ = ev - ew&17592183947264 + int64(uint64(eI)>>(uint(f)%64)) + aY*G + a6*I + a7*F
	eK = eJ - n
	eL = ex + aY*I - ey&t + a6*F + eK>>(uint(f)%64)
	eM = eL - n
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+31))
	jT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	eN = base.I64_extend_i32_u(int32(uint32(c5)>>(uint(cr)%32))&aB) + a0*F + a2*I + aX*K + a4*H + a5*G
	eO = eN - n
	eP = a2*F + int64(uint64(base.I64_extend_i32_u(int32(uint32(c5)>>(uint(aC)%32)))|jT<<(uint(aw)%64)|jU<<(uint(U)%64))>>(uint(bD)%64))&q + aX*H + a4*G + a5*I + eO>>(uint(f)%64)
	eQ = eP - n
	a8 = eB - eC&t + eQ>>(uint(f)%64)
	a9 = eP - eQ&t
	eR = eF - eG&8796090925056 + aY*K + a6*H + a7*G + a8*I + a9*F
	eS = eR - n
	eT = eH - eI&9223372036852678656 + aY*H + a6*G + a7*I + a8*F + eS>>(uint(f)%64)
	eU = eT - n
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+10))
	jV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	jW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	eV = a0*I + int64(uint64(jX)>>(uint(aZ)%64))&q + a2*G + a3*F + aX*J + a4*K + a5*H + eu>>(uint(f)%64)
	eW = eV - n
	ba = eN - eO&t + eW>>(uint(f)%64)
	eX = base.I64_extend_i32_u(int32(uint32(c6)>>(uint(cr)%32))&aB) + a6*J + a7*K + a8*H + a9*G + ba*I
	eY = eX - n
	eZ = aY*J + int64(uint64(base.I64_extend_i32_u(int32(uint32(c6)>>(uint(aC)%32)))|jV<<(uint(aw)%64)|jW<<(uint(U)%64))>>(uint(bD)%64))&q + a6*K + a7*H + a8*G + a9*I + ba*F + eY>>(uint(f)%64)
	e0 = eZ - n
	e1 = eV - eW&t + eA>>(uint(f)%64)
	e2 = e1 - n
	bb = e2 >> (uint(f) % 64)
	jY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+7)))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+2))
	jZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	j0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	e3 = a8*J + int64(uint64(base.I64_extend_i32_u(int32(uint32(c7)>>(uint(aC)%32)))|jZ<<(uint(aw)%64)|j0<<(uint(U)%64))>>(uint(a1)%64))&q + a9*K + ba*H
	e4 = e3 - n
	e5 = a7*J + int64(uint64(jY)>>(uint(aZ)%64))&q + a8*K + a9*H + ba*G + e4>>(uint(f)%64)
	e6 = e5 - n
	j1 = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	e7 = ba*J + (j1 | j2<<(uint(U)%64)&cz)
	e8 = e7 - n
	e9 = base.I64_extend_i32_u(int32(uint32(c7)>>(uint(cq)%32))&aB) + a9*J + ba*K + e8>>(uint(f)%64)
	fa = e9 - n
	fb = e7 - e8&t + bb*J
	fc = bb*K + e9 - fa&t + fb>>(uint(f)%64)
	fd = bb*H + e3 - e4&t + fa>>(uint(f)%64) + fc>>(uint(f)%64)
	fe = e5 + bb*G - e6&t + fd>>(uint(f)%64)
	ff = bb*I + eX - eY&t + e6>>(uint(f)%64) + fe>>(uint(f)%64)
	fg = eZ + bb*F - e0&t + ff>>(uint(f)%64)
	fh = eR - eS&t + e0>>(uint(f)%64) + fg>>(uint(f)%64)
	fi = eT - eU&t + fh>>(uint(f)%64)
	fj = eJ - eK&t + eU>>(uint(f)%64) + fi>>(uint(f)%64)
	fk = eL - eM&t + fj>>(uint(f)%64)
	fl = ez - eA&t + eM>>(uint(f)%64) + fk>>(uint(f)%64)
	cA = fl>>(uint(f)%64) + (e1 - e2&t)
	bc = cA >> (uint(f) % 64)
	b1 = bc*J + fb&q
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b1)
	j3 = int64(uint64(b1) >> (uint(aw) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(j3)
	bF = bc*K + fc&q + b1>>(uint(f)%64)
	fm = 11
	j4 = int64(uint64(bF) >> (uint(fm) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(j4)
	j5 = int64(uint64(bF) >> (uint(bE) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(j5)
	fn = 31
	cB = 5
	j6 = int64(uint64(b1)>>(uint(U)%64))&fn | bF<<(uint(cB)%64)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(j6)
	b2 = bc*H + fd&q + bF>>(uint(f)%64)
	j7 = int64(uint64(b2) >> (uint(b0) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(j7)
	fo = 1572864
	fp = 19
	j8 = b2<<(uint(a1)%64) | int64(uint64(bF&fo)>>(uint(fp)%64))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(j8)
	bG = bc*G + fe&q + b2>>(uint(f)%64)
	fq = 9
	j9 = int64(uint64(bG) >> (uint(fq) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(j9)
	ka = int64(uint64(bG) >> (uint(bD) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ka)
	fr = 2080768
	fs = 14
	kb = bG<<(uint(aZ)%64) | int64(uint64(b2&fr)>>(uint(fs)%64))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(kb)
	bH = bc*I + ff&q + bG>>(uint(f)%64)
	kc = int64(uint64(bH) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(kc)
	ft = 4
	kd = int64(uint64(bH) >> (uint(ft) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(kd)
	fu = 17
	ke = bH<<(uint(ft)%64) | int64(uint64(bG&1966080)>>(uint(fu)%64))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ke)
	b3 = bc*F + fg&q + bH>>(uint(f)%64)
	kf = int64(uint64(b3) >> (uint(aZ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(kf)
	kg = b3<<(uint(bD)%64) | int64(uint64(bH&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(kg)
	bI = fh&q + b3>>(uint(f)%64)
	kh = int64(uint64(bI) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(kh)
	ki = int64(uint64(bI) >> (uint(a1) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ki)
	kj = bI<<(uint(b0)%64) | int64(uint64(b3&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(kj)
	b4 = fi&q + bI>>(uint(f)%64)
	kk = int64(uint64(b4) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(kk)
	kl = int64(uint64(b4) >> (uint(cB) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(kl)
	b5 = fj&q + b4>>(uint(f)%64)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(b5)
	km = b4<<(uint(bE)%64) | int64(uint64(bI&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(km)
	kn = int64(uint64(b5) >> (uint(aw) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(kn)
	bJ = fk&q + b5>>(uint(f)%64)
	ko = int64(uint64(bJ) >> (uint(fm) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(ko)
	kp = int64(uint64(bJ) >> (uint(bE) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(kp)
	kq = int64(uint64(b5)>>(uint(U)%64))&fn | bJ<<(uint(cB)%64)
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(kq)
	b6 = fl&q + bJ>>(uint(f)%64)
	kr = int64(uint64(b6) >> (uint(b0) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(kr)
	ks = b6<<(uint(a1)%64) | int64(uint64(bJ&fo)>>(uint(fp)%64))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(ks)
	fv = b6 >> (uint(f) % 64)
	cC = fv + cA&q
	kt = int64(uint64(cC) >> (uint(fu) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(kt)
	ku = int64(uint64(cC) >> (uint(fq) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(ku)
	kv = cC<<(uint(aZ)%64) | int64(uint64(b6&fr)>>(uint(fs)%64))
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(kv)
	kw = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(fv)+base.I32_wrap_i64(cA)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(kw)
	j = l1 + 32
	v = i + 304
	kx = int64(*(*uint16)(unsafe.Add(a, uint32(v)+21)))
	ky = int64(*(*uint8)(unsafe.Add(a, uint32(v)+23)))
	u = 16
	bd = 2031616
	X = kx | ky<<(uint(u)%64)&bd
	w = i + 16
	iv = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cs = 7
	Y = base.I64_extend_i32_u(int32(uint32(iv) >> (uint(cs) % 32)))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+23))
	V = 24
	kz = int64(*(*uint8)(unsafe.Add(a, uint32(w)+27)))
	L = 8
	kA = int64(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	ax = 2
	k = 2097151
	Z = int64(uint64(base.I64_extend_i32_u(int32(uint32(c8)>>(uint(V)%32)))|kz<<(uint(L)%64)|kA<<(uint(u)%64))>>(uint(ax)%64)) & k
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+23))
	aG = 5
	W = 2097151
	aa = base.I64_extend_i32_u(int32(uint32(c9)>>(uint(aG)%32)) & W)
	kB = int64(*(*uint16)(unsafe.Add(a, uint32(w)+21)))
	kC = int64(*(*uint8)(unsafe.Add(a, uint32(w)+23)))
	ab = kB | kC<<(uint(u)%64)&bd
	iw = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ac = base.I64_extend_i32_u(int32(uint32(iw) >> (uint(cs) % 32)))
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(v)+27)))
	kE = int64(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	ad = int64(uint64(base.I64_extend_i32_u(int32(uint32(c9)>>(uint(V)%32)))|kD<<(uint(L)%64)|kE<<(uint(u)%64))>>(uint(ax)%64)) & k
	ae = base.I64_extend_i32_u(int32(uint32(c8)>>(uint(aG)%32)) & W)
	da = *(*int32)(unsafe.Add(a, uint32(v)+15))
	kF = int64(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	kG = int64(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	be = 3
	af = int64(uint64(base.I64_extend_i32_u(int32(uint32(da)>>(uint(V)%32)))|kF<<(uint(L)%64)|kG<<(uint(u)%64)) >> (uint(be) % 64))
	db = *(*int32)(unsafe.Add(a, uint32(w)+15))
	kH = int64(*(*uint8)(unsafe.Add(a, uint32(w)+19)))
	kI = int64(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	ag = int64(uint64(base.I64_extend_i32_u(int32(uint32(db)>>(uint(V)%32)))|kH<<(uint(L)%64)|kI<<(uint(u)%64)) >> (uint(be) % 64))
	fw = aa*ae + af*Y + X*Z + ag*ac + ab*ad
	g = -1048576
	fx = fw - g
	b = 21
	fy = X*Y + Z*aa + ab*ac + ad*ae + int64(uint64(fx)>>(uint(b)%64))
	fz = fy - g
	fA = ac*ae + Y*aa + Z*ad
	fB = fA - g
	fC = 562949951324160
	bf = int64(uint64(fz)>>(uint(b)%64)) + (fA - fB&fC)
	N = 470296
	fD = Y*ad + Z*ac + int64(uint64(fB)>>(uint(b)%64))
	fE = fD - g
	bg = fD - fE&fC
	O = 666643
	h = -2097152
	bh = fy - fz&h
	P = 654183
	ct = 6
	ah = base.I64_extend_i32_u(int32(uint32(da)>>(uint(ct)%32)) & W)
	ai = base.I64_extend_i32_u(int32(uint32(db)>>(uint(ct)%32)) & W)
	dc = *(*int32)(unsafe.Add(a, uint32(v)+10))
	kJ = int64(*(*uint8)(unsafe.Add(a, uint32(v)+14)))
	kK = int64(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
	bK = 1
	aj = int64(uint64(base.I64_extend_i32_u(int32(uint32(dc)>>(uint(V)%32)))|kJ<<(uint(L)%64)|kK<<(uint(u)%64))>>(uint(bK)%64)) & k
	dd = *(*int32)(unsafe.Add(a, uint32(w)+10))
	kL = int64(*(*uint8)(unsafe.Add(a, uint32(w)+14)))
	kM = int64(*(*uint8)(unsafe.Add(a, uint32(w)+15)))
	ak = int64(uint64(base.I64_extend_i32_u(int32(uint32(dd)>>(uint(V)%32)))|kL<<(uint(L)%64)|kM<<(uint(u)%64))>>(uint(bK)%64)) & k
	fF = aj*Y + Z*ah + ae*af + aa*ag + X*ab + ak*ac + ad*ai
	fG = fF - g
	fH = Z*af + ah*Y + aa*ab + X*ae + ac*ai + ad*ag + int64(uint64(fG)>>(uint(b)%64))
	fI = fH - g
	bi = fw - fx&h + int64(uint64(fI)>>(uint(b)%64))
	Q = -997805
	kN = int64(*(*uint16)(unsafe.Add(a, uint32(v))))
	kO = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	al = kN | kO<<(uint(u)%64)&bd
	de = *(*int32)(unsafe.Add(a, uint32(v)+2))
	am = base.I64_extend_i32_u(int32(uint32(de)>>(uint(aG)%32)) & W)
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(v)+7)))
	bj = 7
	an = int64(uint64(kP)>>(uint(bj)%64)) & k
	cu = 4
	ao = base.I64_extend_i32_u(int32(uint32(dc)>>(uint(cu)%32)) & W)
	kQ = int64(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	kR = int64(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	ap = int64(uint64(base.I64_extend_i32_u(int32(uint32(de)>>(uint(V)%32)))|kQ<<(uint(L)%64)|kR<<(uint(u)%64))>>(uint(ax)%64)) & k
	kS = int64(*(*uint32)(unsafe.Add(a, uint32(w)+7)))
	aq = int64(uint64(kS)>>(uint(bj)%64)) & k
	ar = base.I64_extend_i32_u(int32(uint32(dd)>>(uint(cu)%32)) & W)
	df = *(*int32)(unsafe.Add(a, uint32(w)+2))
	kT = int64(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	kU = int64(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	as = int64(uint64(base.I64_extend_i32_u(int32(uint32(df)>>(uint(V)%32)))|kT<<(uint(L)%64)|kU<<(uint(u)%64))>>(uint(ax)%64)) & k
	kV = int64(*(*uint16)(unsafe.Add(a, uint32(w))))
	kW = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	at = kV | kW<<(uint(u)%64)&bd
	au = base.I64_extend_i32_u(int32(uint32(df)>>(uint(aG)%32)) & W)
	x = i + 240
	dg = *(*int32)(unsafe.Add(a, uint32(x)+23))
	kX = int64(*(*uint16)(unsafe.Add(a, uint32(x)+21)))
	kY = int64(*(*uint8)(unsafe.Add(a, uint32(x)+23)))
	fJ = kX + (ab*al + ag*am + ak*an + ao*ar + ai*ap + ah*as + aj*aq + af*au + X*at) + kY<<(uint(u)%64)&bd
	fK = fJ - g
	fL = al*ae + ab*am + an*ai + ak*ao + ap*ag + ah*aq + aj*ar + af*as + at*aa + X*au + base.I64_extend_i32_u(int32(uint32(dg)>>(uint(aG)%32))&W) + int64(uint64(fK)>>(uint(b)%64))
	fM = fL - g
	dh = *(*int32)(unsafe.Add(a, uint32(x)+15))
	kZ = int64(*(*uint8)(unsafe.Add(a, uint32(x)+19)))
	k0 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	fN = base.I64_extend_i32_u(int32(uint32(dh)>>(uint(ct)%32))&W) + (ai*al + ak*am + an*aq + ao*as + ap*ar + ah*at + aj*au)
	fO = fN - g
	fP = ag*al + ai*am + an*ar + ao*aq + ak*ap + ah*au + aj*as + af*at + int64(uint64(base.I64_extend_i32_u(int32(uint32(dh)>>(uint(V)%32)))|kZ<<(uint(L)%64)|k0<<(uint(u)%64))>>(uint(be)%64)) + int64(uint64(fO)>>(uint(b)%64))
	fQ = fP - g
	fR = bh*N + bf*O + bi*P + int64(uint64(fQ)>>(uint(b)%64)) + fJ - fK&h
	fS = fR - g
	fT = bf*N + bg*O + bh*P + bi*Q + fL - fM&h + fS>>(uint(b)%64)
	fU = fT - g
	fV = Y * ac
	fW = fV - g
	bk = int64(uint64(fW) >> (uint(b) % 64))
	R = -683901
	fX = Z*ao + Y*an + ab*ah + aj*ae + af*ag + aa*ak + X*ai + ac*aq + ad*ar
	fY = fX - g
	fZ = ae*ah + Y*ao + Z*aj + ab*af + aa*ai + X*ag + ac*ar + ad*ak + int64(uint64(fY)>>(uint(b)%64))
	f0 = fZ - g
	f1 = fF + bk*R - fG&h + int64(uint64(f0)>>(uint(b)%64))
	f2 = f1 - g
	bl = fH - fI&h + f2>>(uint(b)%64)
	k1 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+27)))
	k2 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	f3 = Z*al + ae*am + ag*an + ai*ao + ab*ap + ah*ar + aj*ak + af*aq + aa*au + X*as + ad*at + int64(uint64(base.I64_extend_i32_u(int32(uint32(dg)>>(uint(V)%32)))|k1<<(uint(L)%64)|k2<<(uint(u)%64))>>(uint(ax)%64))&k
	bm = fV - fW&2251799811588096 + int64(uint64(fE)>>(uint(b)%64))
	S = 136657
	f4 = f3 - g
	f5 = f3 + (bg*N + bm*O + bf*P + bh*Q + bi*S + int64(uint64(fM)>>(uint(b)%64))) - f4&h
	f6 = f5 - g
	f7 = fU>>(uint(b)%64) + bl*R + f5 - f6&h
	f8 = ae*an + Y*am + ab*ao + Z*ap + ah*ai + aj*ag + ak*af + aa*aq + X*ar + ac*au + ad*as
	f9 = f8 - g
	ga = ae*ao + Z*an + Y*ap + ah*ag + aj*ab + ai*af + aa*ar + X*ak + ac*as + ad*aq + int64(uint64(f9)>>(uint(b)%64))
	gb = ga - g
	gc = fX + bk*Q + bm*S + bg*R - fY&h + int64(uint64(gb)>>(uint(b)%64))
	gd = gc - g
	ge = bm*R + bk*S + fZ - f0&h + gd>>(uint(b)%64)
	gf = ge - g
	bn = f1 - f2&h + gf>>(uint(b)%64)
	bo = ge - gf&h
	di = *(*int32)(unsafe.Add(a, uint32(x)+10))
	k3 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+14)))
	k4 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+15)))
	gg = base.I64_extend_i32_u(int32(uint32(di)>>(uint(cu)%32))&W) + (al*ar + am*aq + an*au + ao*at + ap*as)
	gh = gg - g
	gi = ak*al + am*ar + an*as + ao*au + ap*aq + aj*at + int64(uint64(base.I64_extend_i32_u(int32(uint32(di)>>(uint(V)%32)))|k3<<(uint(L)%64)|k4<<(uint(u)%64))>>(uint(bK)%64))&k + int64(uint64(gh)>>(uint(b)%64))
	gj = gi - g
	gk = fN + bi*O - fO&h + int64(uint64(gj)>>(uint(b)%64))
	gl = gk - g
	gm = bi*N + bh*O + fP + gl>>(uint(b)%64) - fQ&h
	gn = gm - g
	gp = bn*S + bl*Q + bo*R + gn>>(uint(b)%64) + fR - fS&h
	gq = gp - g
	gr = bn*R + bl*S + fT - fU&h + gq>>(uint(b)%64)
	gs = gr - g
	gt = f7 - g
	ix = *(*int32)(unsafe.Add(a, uint32(x)+28))
	gu = base.I64_extend_i32_u(int32(uint32(ix)>>(uint(cs)%32))) + (Y*al + Z*am + ab*an + ag*ao + ae*ap + ah*ak + aj*ai + af*ar + aa*as + X*aq + ac*at + ad*au) + int64(uint64(f4)>>(uint(b)%64))
	gv = gu - g
	gw = bm*P + bk*N + bg*Q + f8 + bf*S + bh*R - f9&h + int64(uint64(gv)>>(uint(b)%64))
	gx = gw - g
	gy = bm*Q + bk*P + bg*S + bf*R + ga - gb&h + gx>>(uint(b)%64)
	gz = gy - g
	bp = gc - gd&h + gz>>(uint(b)%64)
	bq = gy - gz&h
	gA = gk + bl*N - gl&h + bn*P + bo*Q + bp*S + bq*R
	gB = gA - g
	gC = bn*Q + bl*P + bo*S + gm - gn&h + bp*R + gB>>(uint(b)%64)
	gD = gC - g
	gE = bm*N + bk*O + bg*P + bf*Q + bh*S + bi*R + gu - gv&h + f6>>(uint(b)%64)
	gF = gE - g
	br = gw - gx&h + gF>>(uint(b)%64)
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(x)+7)))
	dj = *(*int32)(unsafe.Add(a, uint32(x)+2))
	k6 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	k7 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+7)))
	gG = al*as + am*au + ap*at + int64(uint64(base.I64_extend_i32_u(int32(uint32(dj)>>(uint(V)%32)))|k6<<(uint(L)%64)|k7<<(uint(u)%64))>>(uint(ax)%64))&k
	gH = gG - g
	gI = al*aq + am*as + an*at + ap*au + int64(uint64(k5)>>(uint(bj)%64))&k + int64(uint64(gH)>>(uint(b)%64))
	gJ = gI - g
	gK = gg - gh&h + int64(uint64(gJ)>>(uint(b)%64)) + bn*O + bo*N + br*S + bp*P + bq*Q
	gL = gK - g
	gM = bl*O + gi - gj&h + bn*N + bo*P + br*R + bp*Q + bq*S + gL>>(uint(b)%64)
	gN = gM - g
	gO = gE - gF&h + gt>>(uint(b)%64)
	gP = gO - g
	bs = gP >> (uint(b) % 64)
	k8 = int64(*(*uint16)(unsafe.Add(a, uint32(x))))
	k9 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	gQ = al*at + (k8 | k9<<(uint(u)%64)&bd)
	gR = gQ - g
	gS = base.I64_extend_i32_u(int32(uint32(dj)>>(uint(aG)%32))&W) + (al*au + am*at) + int64(uint64(gR)>>(uint(b)%64))
	gT = gS - g
	gU = gG + int64(uint64(gT)>>(uint(b)%64)) - gH&h + br*P + bp*O + bq*N
	gV = gU - g
	gW = gI - gJ&h + bo*O + br*Q + bp*N + bq*P + gV>>(uint(b)%64)
	gX = gW - g
	gY = gQ - gR&17592183947264 + br*O
	gZ = gY - g
	g0 = gS - gT&h + br*N + bq*O + gZ>>(uint(b)%64)
	g1 = g0 - g
	g2 = gY - gZ&h + bs*O
	g3 = g0 + bs*N - g1&h + g2>>(uint(b)%64)
	g4 = gU + bs*P - gV&h + g1>>(uint(b)%64) + g3>>(uint(b)%64)
	g5 = gW + bs*Q - gX&h + g4>>(uint(b)%64)
	g6 = gK + bs*S - gL&h + gX>>(uint(b)%64) + g5>>(uint(b)%64)
	g7 = gM + bs*R - gN&h + g6>>(uint(b)%64)
	g8 = gA - gB&h + gN>>(uint(b)%64) + g7>>(uint(b)%64)
	g9 = gC - gD&h + g8>>(uint(b)%64)
	ha = gp - gq&h + gD>>(uint(b)%64) + g9>>(uint(b)%64)
	hb = gr - gs&h + ha>>(uint(b)%64)
	hc = f7 + gs>>(uint(b)%64) - gt&h + hb>>(uint(b)%64)
	cD = hc>>(uint(b)%64) + (gO - gP&h)
	bt = cD >> (uint(b) % 64)
	b7 = bt*O + g2&k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b7)
	la = int64(uint64(b7) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(la)
	bL = bt*N + g3&k + b7>>(uint(b)%64)
	hd = 11
	lb = int64(uint64(bL) >> (uint(hd) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(lb)
	lc = int64(uint64(bL) >> (uint(be) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(lc)
	he = 31
	cE = 5
	ld = int64(uint64(b7)>>(uint(u)%64))&he | bL<<(uint(cE)%64)
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ld)
	b8 = bt*P + g4&k + bL>>(uint(b)%64)
	cF = 6
	le = int64(uint64(b8) >> (uint(cF) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(le)
	hf = 1572864
	hg = 19
	lf = b8<<(uint(ax)%64) | int64(uint64(bL&hf)>>(uint(hg)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(lf)
	bM = bt*Q + g5&k + b8>>(uint(b)%64)
	hh = 9
	lg = int64(uint64(bM) >> (uint(hh) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(lg)
	lh = int64(uint64(bM) >> (uint(bK) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(lh)
	hi = 2080768
	hj = 14
	li = bM<<(uint(bj)%64) | int64(uint64(b8&hi)>>(uint(hj)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(li)
	bN = bt*S + g6&k + bM>>(uint(b)%64)
	lj = int64(uint64(bN) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(lj)
	hk = 4
	lk = int64(uint64(bN) >> (uint(hk) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(lk)
	hl = 17
	ll = bN<<(uint(hk)%64) | int64(uint64(bM&1966080)>>(uint(hl)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(ll)
	b9 = bt*R + g7&k + bN>>(uint(b)%64)
	lm = int64(uint64(b9) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(lm)
	ln = b9<<(uint(bK)%64) | int64(uint64(bN&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(ln)
	bO = g8&k + b9>>(uint(b)%64)
	lo = int64(uint64(bO) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(lo)
	lp = int64(uint64(bO) >> (uint(ax) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(lp)
	lq = bO<<(uint(cF)%64) | int64(uint64(b9&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(lq)
	ca = g9&k + bO>>(uint(b)%64)
	lr = int64(uint64(ca) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(lr)
	ls = int64(uint64(ca) >> (uint(cE) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ls)
	cb = ha&k + ca>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(cb)
	lt = ca<<(uint(be)%64) | int64(uint64(bO&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(lt)
	lu = int64(uint64(cb) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+22)) = uint8(lu)
	bP = hb&k + cb>>(uint(b)%64)
	lv = int64(uint64(bP) >> (uint(hd) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+25)) = uint8(lv)
	lw = int64(uint64(bP) >> (uint(be) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(lw)
	lx = int64(uint64(cb)>>(uint(u)%64))&he | bP<<(uint(cE)%64)
	*(*uint8)(unsafe.Add(a, uint32(j)+23)) = uint8(lx)
	cc = hc&k + bP>>(uint(b)%64)
	ly = int64(uint64(cc) >> (uint(cF) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(ly)
	lz = cc<<(uint(ax)%64) | int64(uint64(bP&hf)>>(uint(hg)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+26)) = uint8(lz)
	hm = cc >> (uint(b) % 64)
	cG = hm + cD&k
	lA = int64(uint64(cG) >> (uint(hl) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+31)) = uint8(lA)
	lB = int64(uint64(cG) >> (uint(hh) % 64))
	*(*uint8)(unsafe.Add(a, uint32(j)+30)) = uint8(lB)
	lC = cG<<(uint(bj)%64) | int64(uint64(cc&hi)>>(uint(hj)%64))
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(lC)
	dk = 1
	lD = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(hm)+base.I32_wrap_i64(cD)) >> (uint(dk) % 32)))
	*(*uint8)(unsafe.Add(a, uint32(j)+29)) = uint8(lD)
	r = dk
	goto b
q:
	Fn14959(m)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	Fn14960(m, 8983315, 488, 8676664)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	dl = 0
	Fn14961(m, 57, 175, dl, dl)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	aE = o
	goto c
}
func Fn21953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ba, jm, c, bb, bc, p, d1, bd, d2, d3, d4, d5, jn, d6, jo, B int32
	var d7, Q, d8, F, d9, jp, af, C, t, jq, be, ag, bf, jr, js, jt int32
	var bg, ea, ju, jv, q, jw, jx, eb, u, ec, ed, bh, bi, ee, bj, bk int32
	var bl, bm, ef, jy, jz, jA, eg, bn, bo, ah, eh, bp, bq, br, jB, jC int32
	var jD, ai, bs, ei, bt, bu, bv, bw, ej, jE, jF, jG, ek, bx, by, aj int32
	var el, bz, bA, bB, jH, jI, jJ, ak, em, bC, bD, en, v, R, jK, eo int32
	var bE, jL, jM, ep, jN, eq, jO, er, es, et, jP, eu, jQ, ev, bF, jR int32
	var ew, ex, bG, bH, bI, bJ, jS, ey, jT, j, ez, jU, jV, w, bK, jW int32
	var jX, bL, bM, eA, jY, eB, eC, eD, bN, bO, jZ, bP, eE, al, am, S int32
	var an, g, d, T, j0, b, bQ, eF, eG, eH, eI, j1, j2, ao, bR, j3 int32
	var j4, bS, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, bT, bU, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, bV, eJ, kG, eK, eL, ap, kH int32
	var kI, kJ, eM, eN, kK, aq, eO, eP, eQ, kL, bW, ar, bX, kM, kN, kO int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, as, e1, e2, bY, e3, kP int32
	var e4, kQ, kR, x, kS, bZ, e5, e6, e7, kT, e8, kU, kV, kW, kX, kY int32
	var kZ, k0, e9, k1, k2, k3, k4, fa, at, fb, k5, k6, fc, fd, fe, ff int32
	var fg, fh, fi, au, fj, fk, b0, fl, fm, fn, fo, fp, fq, fr, fs, av int32
	var ft, fu, b1, fv, fw, fx, fy, fz, fA, fB, fC, aw, fD, fE, b2, fF int32
	var k7, k8, k9, la, k, U, fG, lb, fH, fI, fJ, fK, fL, fM, fN, ax int32
	var fO, fP, b3, fQ, lc, ld, fR, fS, fT, fU, fV, fW, fX, ay, fY, fZ int32
	var b4, f0, b5, b6, f1, f2, f3, f4, f5, f6, f7, az, f8, f9, b7, ga int32
	var G, V, gb, le, gc, gd, ge, gf, gg, gh, gi, aA, gj, gk, b8, gl int32
	var lf, lg, gm, gn, gp, gq, gr, gs, gt, aB, gu, gv, b9, gw, ca, gx int32
	var gy, gz, gA, gB, gC, gD, aC, gE, gF, cb, gG, aD, W, gH, lh, gI int32
	var gJ, gK, gL, gM, gN, gO, aE, gP, gQ, cc, gR, li, lj, gS, gT, gU int32
	var gV, gW, gX, gY, aF, gZ, g0, cd, g1, ce, g2, g3, g4, g5, g6, g7 int32
	var g8, aG, g9, ha, cf, hb, hc, hd, he, lk, ll, lm, ln, lo, lp, cg int32
	var ch, ci, aH, lq, lr, ls, lt, lu, cj, hf, lv, lw, X, lx, ly, lz int32
	var hg, lA, lB, aI, ck, lC, lD, lE, lF, lG, aJ, hh, y, Y, hi, lH int32
	var lI, cl, lJ, lK, z, cm, lL, lM, cn, co, hj, lN, hk, hl, hm, cp int32
	var cq, lO, cr, hn, aK, ho, lP, lQ, aL, cs, r, ct, lR, cu, f, cv int32
	var hp, cw, cx, cy, cz, hq, lS, lT, lU, hr, cA, cB, aM, hs, cC, cD int32
	var cE, lV, lW, lX, aN, cF, ht, cG, cH, cI, cJ, hu, lY, lZ, l3, hv int32
	var cK, cL, aO, hw, cM, cN, cO, l4, l5, l6, aP, cP, hx, cQ, cR, cS int32
	var cT, hy, l7, l8, l9, hz, cU, cV, aQ, hA, cW, cX, cY, ma, mb, mc int32
	var aR, cZ, hB, c0, c1, c2, c3, hC, md, me, mf, hD, c4, c5, aS, hE int32
	var c6, c7, c8, mg, mh, mi, aT, c9, hF, da, db, dc, dd, hG, mj, mk int32
	var ml, hH, de, df, aU, hI, dg, dh, di, mm, mn, mo, aV, dj, hJ, dk int32
	var dl, dm, dn, hK, mp, mq, mr, hL, do, dp, aW, hM, dq, dr, ds, ms int32
	var mt, mu, aX, hN, H, mv, aY, mw, mx, my, mz, hO, mA, mB, Z, dt int32
	var hP, du, I, J, mC, hQ, mD, aa, l, K, hR, hS, mE, ab, mF, mG int32
	var hT, dv, dw, dx, hU, mH, mI, hV, hW, mJ, aZ, a0, mK, hX, mL, hY int32
	var dy, dz, dA, hZ, mM, mN, h0, h1, mO, mP, h2, mQ, a1, h3, dB, h4 int32
	var mR, h5, mS, h6, a2, h, h7, dC, mT, mU, i, a3, L, h8, mV, mW int32
	var h9, ia, D, A, ib, mX, mY, ic, id, ie, ig, mZ, ih, dD, ii, ij int32
	var m0, m1, ik, il, dE, ac, im, in, E, N, m2, m3, io, ip, iq, ir int32
	var m4, is, it, iu, n, o, s, a4, m5, iv, iw, ix, m6, m7, ad, O int32
	var iy, iz, m8, m9, iA, iB, iC, dF, na, dG, dH, dI, a5, nb, iD, a6 int32
	var dJ, dK, nc, nd, ne, nf, ng, dL, nh, ni, ae, a7, dM, dN, nj, nk int32
	var iE, nl, iF, iG, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, e, nT, nU, nV, nW, nX, nY, nZ, iH, n0, n1 int32
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh int32
	var oi, oj, ok, iI int32
	var P, a8, iJ, dO, iK, ol, iL, om, iM, dP, iN, iO, iP, dQ, iQ, on int64
	var iR, iS, dR, iT, oo, iU, iV, dS, iW, op, iX, iY, dT, iZ, oq, i0 int64
	var i1, dU, i2, i3, i4, dV, i5, or, i6, i7, dW, i8, os, i9, ja, dX int64
	var jb, jc, jd, dY, je, ot, jf, jg, dZ, jh, ou, ji, jj, d0, jk, jl int64
	var a9, ov, ow, ox, oy, oz int64
	_, _, _, _ = jR, jU, lJ, mx
	ba = 0
	jm = m.G0
	c = jm - 128
	m.G0 = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	bb = c + 48
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(bb))) = P
	bc = 3
	p = Fn27955(m, l0)
	a = m.M
	if 8000000 < uint32(p) {
		e = bc
		goto b
	}
	if p != 0 {
		goto aF
	}
aG:
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(jn)
	d6 = l2 & 516
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 25 < uint32((jo&223-65)&255) {
		goto m
	}
	B = 2
aH:
	d7 = l0 + B
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d7-1))))
	if Q == 0 {
		goto m
	}
	if uint32((Q-48)&255) < 10 {
		goto J
	}
	if uint32((Q&-33-65)&255) < 26 {
		goto J
	}
	d8 = Q&255 - 43
	if 3 < uint32(d8) {
		goto K
	}
	if d8 == 1 {
		goto K
	}
J:
	if B != 40 {
		goto aI
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	af = jp
	C = 40
o:
	if af&255 != 58 {
		goto m
	}
	t = l0 + C
	if d6 != 0 {
		goto aJ
	}
aK:
	if C == 0 {
		goto L
	}
	be = c - -64
	ag = l0
	bf = C - 1
aL:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(js)
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if jt == 0 {
		goto L
	}
	bg = 1
	if bf != 0 {
		be = be + bg
		ag = ag + bg
		bf = bf - bg
		goto aL
	}
L:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c - -64 + C))) = uint8(ea)
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ju|(jv^1701603686) == ea {
		goto aM
	}
	jL = Fn21766(m, c - -64)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	if l2&8 != 0 {
		goto M
	}
	if jL != 0 {
		goto M
	}
	e = 5
b:
	Fn21905(m, c+48)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nV = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nV].(func(*base.Module, int32))(m, nU)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nY = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nY].(func(*base.Module, int32))(m, nX)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn22115(m, iH)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[n1].(func(*base.Module, int32))(m, iH)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n4 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[n4].(func(*base.Module, int32))(m, n3)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n7 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[n7].(func(*base.Module, int32))(m, n6)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	oa = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[oa].(func(*base.Module, int32))(m, n9)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	od = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[od].(func(*base.Module, int32))(m, oc)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(c)+36))
	og = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[og].(func(*base.Module, int32))(m, of)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	oj = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[oj].(func(*base.Module, int32))(m, oi)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	iI = e
aN:
	m.G0 = c + 128
	return iI
aF:
	if l2&2048 != 0 {
		goto aO
	}
	d1 = 32
aP:
	bd = l0
	d2 = p
aQ:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if d3 == 127 {
		e = bc
		goto b
	}
	if uint32(d3) <= uint32(d1) {
		e = bc
		goto b
	}
	d4 = 1
	d5 = d2 - d4
	if d5 != 0 {
		bd = bd + d4
		d2 = d5
		goto aQ
	}
	goto aG
aO:
	d1 = 31
	goto aP
k:
	hR = 35
	hS = Fn27947(m, l, hR)
	a = m.M
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	if mE == hR {
		goto aR
	}
	ab = 0
aS:
	if ab != 0 {
		goto aT
	}
	aZ = K
aU:
	a0 = Fn27941(m, l, 63, aZ)
	a = m.M
	if a0 != 0 {
		goto aV
	}
	a1 = aZ
aW:
	if a1 == 0 {
		goto f
	}
	h3 = l2 & 128
	if h3 != 0 {
		goto aX
	}
	a2 = l
	h = a1
aY:
	if uint32(h) < uint32(aa) {
		goto f
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if h7 == 0 {
		goto aZ
	}
	if h3 == 0 {
		i = a2
		goto N
	}
	mU = 0
	*(*uint8)(unsafe.Add(a, uint32(h7+h))) = uint8(mU)
	i = a2
N:
	if l2&16 != 0 {
		goto f
	}
	if uint32(h) < 2 {
		goto f
	}
	a3 = h
	L = i
a0:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if h8 != 46 {
		goto a1
	}
	h9 = 1
	ia = -1
a2:
	D = ia + a3
	if D == 0 {
		goto p
	}
	A = L + h9
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch ib - 46 {
	case 0:
		ic = -1
		id = 1
		goto a3
	case 1:
		goto p
	default:
	}
	if uint32(D) < 3 {
		E = D
		N = A
		goto i
	}
	if ib != 37 {
		E = D
		N = A
		goto i
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if mX != 50 {
		E = D
		N = A
		goto i
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if mY&223 != 69 {
		E = D
		N = A
		goto i
	}
	ic = -3
	id = 3
a3:
	ie = ic + D
	if ie == 0 {
		goto p
	}
	ig = id + A
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if mZ != 47 {
		E = ie
		N = ig
		goto i
	}
p:
	ih = 1
	dD = c + 112
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = h + ih
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(dD))) = 0
	ii = -1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ij != 46 {
		goto a4
	}
	ik = 1
	il = ii
a5:
	dE = il + h
	ac = ik + i
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch im - 46 {
	case 0:
		io = ih
		ip = ii
		goto a6
	case 1:
		is = ac
		it = dE
		goto a7
	default:
	}
	if uint32(dE) < 3 {
		n = i
		o = h
		goto e
	}
	if im != 37 {
		n = i
		o = h
		goto e
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if m2 != 50 {
		n = i
		o = h
		goto e
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if m3&223 != 69 {
		n = i
		o = h
		goto e
	}
	io = 3
	ip = -3
a6:
	iq = dE + ip
	if iq == 0 {
		goto q
	}
	ir = io + ac
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if m4 != 47 {
		n = i
		o = h
		goto e
	}
	is = ir
	it = iq
a7:
	iu = it - 1
	if iu == 0 {
		goto q
	}
	n = is + 1
	o = iu
e:
	s = n
	a4 = o
a8:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if m5 != 47 {
		goto d
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if iv == 46 {
		goto a9
	}
	ix = a4 - 4
	if 4294967292 < uint32(ix) {
		goto d
	}
	if iv != 37 {
		goto d
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if m6 != 50 {
		goto d
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if m7&223 != 69 {
		goto d
	}
	ad = ix
	O = s + 4
ba:
	if ad != 0 {
		goto bb
	}
bc:
	nf = Fn22102(m, c+112, 9215187, 1)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	dN = nf
O:
	if dN == 0 {
		goto q
	}
	e = 7
	goto b
j:
	mC = *(*int32)(unsafe.Add(a, _consts[26]))
	hQ = m.T0[mC].(func(*base.Module, int32) int32)(m, 8833270)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hQ
	if hQ != 0 {
		goto bd
	}
	e = 7
	goto b
P:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if base.B2i32(hP != 124)&base.B2i32(hP != 58) != 0 {
		I = Z
		J = dt
		goto j
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if du == 0 {
		e = q
		goto b
	}
	if du == 47 {
		e = q
		goto b
	}
	if du == 92 {
		e = q
		goto b
	}
	I = Z
	J = dt
	goto j
be:
	e = 7
	goto b
r:
	Z = u
	dt = p - 7
	goto P
Q:
	jU = 9272397
	jV = m.G0
	w = jV - 32
	m.G0 = w
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bK != 0 {
		goto bf
	}
bg:
	jX = Fn27947(m, j, base.I32_extend8_s(bK))
	a = m.M
	al = jX
s:
	m.G0 = w + 32
	am = al - j
	S = j + am
	an = l0 - S + p
	if am != 0 {
		goto bh
	}
	if l2&1024 == 0 {
		goto bi
	}
	mA = Fn22103(m, c+48, 9355702)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA != 0 {
		goto bj
	}
	aa = 2
	l = S
	K = an
	goto k
t:
	jS = *(*int32)(unsafe.Add(a, _consts[26]))
	ey = m.T0[jS].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	if ey == 0 {
		goto be
	}
	j = bI
	ez = 1
	goto Q
R:
	if l2&4 == 0 {
		goto bk
	}
	bI = l0
	bJ = 8522692
	goto t
m:
	if d6 != 0 {
		goto R
	}
	e = 27
	goto b
K:
	af = Q
	C = B - 1
	goto o
aI:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if F == 0 {
		goto m
	}
	if uint32((F-48)&255) < 10 {
		goto S
	}
	if uint32((F&-33-65)&255) < 26 {
		goto S
	}
	d9 = F&255 - 43
	if 3 < uint32(d9) {
		af = F
		C = B
		goto o
	}
	if d9 == 1 {
		af = F
		C = B
		goto o
	}
S:
	B = B + 2
	goto aH
aJ:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if jq != 47 {
		goto R
	}
	goto aK
aM:
	q = 19
	if uint32(p) < 7 {
		e = q
		goto b
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if jw != 47 {
		e = q
		goto b
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if jx != 47 {
		goto bl
	}
	u = l0 + 7
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ec == 47 {
		goto bm
	}
	if 25 < uint32((ec&223-65)&255) {
		goto T
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(ed != 124)&base.B2i32(ed != 58) != 0 {
		goto T
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bh == 0 {
		goto r
	}
	if bh == 47 {
		goto r
	}
	if bh == 92 {
		goto r
	}
T:
	bi = 9212272
	ee = 10
	if u == 0 {
		goto bn
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bj == 0 {
		goto bo
	}
	bk = l0 + 8
	bl = bi
	bm = ee
	ef = bj
bp:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[28]))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+uint32(_consts[28]))))
	if jy != jA {
		goto bq
	}
	eg = 1
	bn = bl + eg
	bo = bm - eg
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if ah == 0 {
		bp = bn
		bq = ah
		br = bo
		goto U
	}
	eh = 1
	if bm != eh {
		bk = bk + eh
		bl = bn
		bm = bo
		ef = ah
		goto bp
	}
	bp = bn
	bq = ah
	br = bo
U:
	if br == 0 {
		goto br
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[28]))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+uint32(_consts[28]))))
	ai = base.B2i32(jB == jD)
u:
	if ai == 0 {
		goto bs
	}
bt:
	em = 16
	bC = p - em
	bD = l0 + em
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if en != 47 {
		goto bu
	}
	v = bD
	R = bC
V:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if 25 < uint32((jK&223-65)&255) {
		I = v
		J = R
		goto j
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if base.B2i32(eo != 124)&base.B2i32(eo != 58) != 0 {
		I = v
		J = R
		goto j
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if bE == 0 {
		e = q
		goto b
	}
	if bE == 47 {
		e = q
		goto b
	}
	if bE != 92 {
		I = v
		J = R
		goto j
	}
	e = q
	goto b
bu:
	if 25 < uint32((en&223-65)&255) {
		I = bD
		J = bC
		goto j
	}
	Z = bD
	dt = bC
	goto P
bl:
	eb = 5
	v = l0 + eb
	R = p - eb
	goto V
bm:
	v = u
	R = p - 7
	goto V
bn:
	ai = base.B2i32(u|bi == 0) & 1
	goto u
bo:
	bp = bi
	bq = bj
	br = ee
	goto U
bq:
	ai = 0
	goto u
br:
	ai = 1
	goto u
bs:
	bs = 9212667
	ei = 10
	if u == 0 {
		goto bv
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bt == 0 {
		goto bw
	}
	bu = l0 + 8
	bv = bs
	bw = ei
	ej = bt
bx:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[28]))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[28]))))
	if jE != jG {
		goto by
	}
	ek = 1
	bx = bv + ek
	by = bw - ek
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if aj == 0 {
		bz = bx
		bA = aj
		bB = by
		goto W
	}
	el = 1
	if bw != el {
		bu = bu + el
		bv = bx
		bw = by
		ej = aj
		goto bx
	}
	bz = bx
	bA = aj
	bB = by
W:
	if bB == 0 {
		goto bz
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[28]))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[28]))))
	ak = base.B2i32(jH == jJ)
v:
	if ak == 0 {
		e = q
		goto b
	}
	goto bt
bv:
	ak = base.B2i32(u|bs == 0) & 1
	goto v
bw:
	bz = bs
	bA = bt
	bB = ei
	goto W
by:
	ak = 0
	goto v
bz:
	ak = 1
	goto v
a:
	return 0
M:
	ep = 28
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if jN != 47 {
		e = ep
		goto b
	}
	if l2&1024 != 0 {
		goto bA
	}
	es = 0
	et = t + 2
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if jP != 47 {
		bG = et
		bH = es
		goto X
	}
	eu = t + 3
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if jQ != 47 {
		bG = eu
		bH = es
		goto X
	}
	ev = t + 4
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	jR = base.B2i32(bF == 47)
	if bF == 47 {
		goto bB
	}
	ew = ev
bC:
	if bF == 47 {
		goto bD
	}
	ex = 0
bE:
	bG = ew
	bH = ex
X:
	if bH&1 != 0 {
		e = ep
		goto b
	}
	bI = bG
	bJ = c - -64
	goto t
bA:
	eq = t + 2
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if jO == 47 {
		goto bF
	}
	er = eq
bG:
	bI = er
	bJ = c - -64
	goto t
bF:
	er = t + 3
	goto bG
bB:
	ew = t + 5
	goto bC
bD:
	ex = -1
	goto bE
bk:
	j = l0
	ez = 0
	goto Q
bH:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = a8
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(w))) = a8
	bL = 9272398
	bM = bK
bI:
	eA = w + int32(uint32(bM)>>3)&28
	jY = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = int32(int64(jY) | int64(eB<<(uint(bM)%32)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eC != 0 {
		bL = bL + eB
		bM = eC
		goto bI
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eD == 0 {
		al = j
		goto s
	}
	bN = j
	bO = eD
bJ:
	jZ = *(*int32)(unsafe.Add(a, uint32(w+int32(uint32(bO)>>3)&28)))
	if int32(uint32(jZ)>>(uint(bO)%32))&1 != 0 {
		al = bN
		goto s
	}
	bP = bN + 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if eE != 0 {
		bN = bP
		bO = eE
		goto bJ
	}
	al = bP
	goto s
bf:
	jW = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if jW != 0 {
		goto bH
	}
	goto bg
bh:
	g = c + 8
	d = c + 48
	T = 0
	j0 = m.G0
	b = j0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bQ = Fn27941(m, j, 64, am)
	a = m.M
	if bQ == T {
		bT = ba
		bU = ba
		goto w
	}
	eF = bQ + 1
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	if eG == 0 {
		goto bK
	}
	eH = eF - j
	eI = Fn21766(m, eG)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if eI == 0 {
		ao = eH
		bR = 0
		goto Y
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(eI)+24))
	ao = eH
	bR = (b + 76) & (j2 << 21 >> 31)
Y:
	j3 = Fn21935(m, j, ao-1, b+80, b+92, bR)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j3 != 0 {
		goto bL
	}
	if bS != 0 {
		goto bM
	}
bN:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if j9 != 0 {
		goto bO
	}
bP:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if kg != 0 {
		goto bQ
	}
bR:
	bV = ao
bS:
	eJ = Fn22102(m, d, j+bV, am-bV)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if eJ != 0 {
		goto bT
	}
	eL = 0
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint16)(unsafe.Add(a, uint32(g)+36)) = uint16(eL)
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+38)))
	kI = kH & 254
	*(*uint8)(unsafe.Add(a, uint32(g)+38)) = uint8(kI)
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if kJ == 91 {
		goto bU
	}
	eP = 58
	eQ = Fn27947(m, ap, eP)
	a = m.M
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if kL == eP {
		goto bV
	}
	bW = 0
bW:
	if bW == 0 {
		x = eL
		goto g
	}
	ar = bW
bX:
	bX = ar - ap
	kM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bX) <= uint32(kM) {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 1
	eR = 32
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if eS == 92 {
		x = eR
		goto g
	}
	if eS == 0 {
		goto b0
	}
	eU = b + 92
	eV = b + 80
	iJ = 0
	*(*int64)(unsafe.Add(a, uint32(eV))) = iJ
	eW = 8
	eX = *(*int32)(unsafe.Add(a, uint32(eU)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if uint32((eY-58)&255) < 246 {
		bY = eW
		goto Z
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[30]))))
	if eZ == 0 {
		bY = eW
		goto Z
	}
	e0 = eZ
	as = eX + 1
	dO = iJ
b1:
	iK = base.I64_extend_i32_u(e0) & 15
	ol = base.I64_div_s(65535-iK, int64(10))
	if ol < dO {
		goto b2
	}
	iL = dO*10 + iK
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if uint32((e1-58)&255) < 246 {
		goto b3
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[30]))))
	if e2 != 0 {
		e0 = e2
		as = as + 1
		dO = iL
		goto b1
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(eU))) = as
	*(*int64)(unsafe.Add(a, uint32(eV))) = iL
	bY = 0
Z:
	e3 = bY
b4:
	if e3 == 0 {
		goto b5
	}
b6:
	x = 4
g:
	kS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kS != 0 {
		goto b7
	}
	bZ = 14
b8:
	if bZ != 0 {
		r = bZ
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	e6 = 37
	e7 = Fn27947(m, e5, e6)
	a = m.M
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if kT == e6 {
		goto b9
	}
	e8 = 0
ca:
	if e8 == 0 {
		goto aa
	}
	kU = Fn21476(m, e5, 0, b+92, b+80, 3)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if kU != 0 {
		r = 21
		goto h
	}
	kW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kW != 0 {
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e9 = Fn22102(m, d, kZ, k0)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k3 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[k3].(func(*base.Module, int32))(m, k2)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if e9 == 0 {
		goto aa
	}
	if e9 == 100 {
		goto cd
	}
	fa = 7
ce:
	r = fa
h:
	m.G0 = b + 96
	if r != 0 {
		e = r
		goto b
	}
	ct = 2
	if l2&512 == 0 {
		aa = ct
		l = S
		K = an
		goto k
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lR != 0 {
		aa = ct
		l = S
		K = an
		goto k
	}
	cu = c + 8
	f = *(*int32)(unsafe.Add(a, uint32(c+48)))
	cv = 9217476
	hp = 4
	if f == 0 {
		goto cf
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cw == 0 {
		goto cg
	}
	cx = f + 1
	cy = cv
	cz = hp
	hq = cw
ch:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[28]))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(lT)+uint32(_consts[28]))))
	if lS != lU {
		goto ci
	}
	hr = 1
	cA = cy + hr
	cB = cz - hr
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if aM == 0 {
		cC = cA
		cD = aM
		cE = cB
		goto ab
	}
	hs = 1
	if cz != hs {
		cx = cx + hs
		cy = cA
		cz = cB
		hq = aM
		goto ch
	}
	cC = cA
	cD = aM
	cE = cB
ab:
	if cE == 0 {
		goto cj
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[28]))))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[28]))))
	aN = base.B2i32(lV == lX)
x:
	if aN != 0 {
		H = 8625294
		goto l
	}
	cF = 9216344
	ht = 5
	if f == 0 {
		goto ck
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cG == 0 {
		goto cl
	}
	cH = f + 1
	cI = cF
	cJ = ht
	hu = cG
cm:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[28]))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+uint32(_consts[28]))))
	if lY != l3 {
		goto cn
	}
	hv = 1
	cK = cI + hv
	cL = cJ - hv
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if aO == 0 {
		cM = cK
		cN = aO
		cO = cL
		goto ac
	}
	hw = 1
	if cJ != hw {
		cH = cH + hw
		cI = cK
		cJ = cL
		hu = aO
		goto cm
	}
	cM = cK
	cN = aO
	cO = cL
ac:
	if cO == 0 {
		goto co
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[28]))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+uint32(_consts[28]))))
	aP = base.B2i32(l4 == l6)
y:
	if aP != 0 {
		H = 8488323
		goto l
	}
	cP = 9217522
	hx = 5
	if f == 0 {
		goto cp
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cQ == 0 {
		goto cq
	}
	cR = f + 1
	cS = cP
	cT = hx
	hy = cQ
cr:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[28]))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+uint32(_consts[28]))))
	if l7 != l9 {
		goto cs
	}
	hz = 1
	cU = cS + hz
	cV = cT - hz
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if aQ == 0 {
		cW = cU
		cX = aQ
		cY = cV
		goto ad
	}
	hA = 1
	if cT != hA {
		cR = cR + hA
		cS = cU
		cT = cV
		hy = aQ
		goto cr
	}
	cW = cU
	cX = aQ
	cY = cV
ad:
	if cY == 0 {
		goto ct
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[28]))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+uint32(_consts[28]))))
	aR = base.B2i32(ma == mc)
z:
	if aR != 0 {
		H = 8630813
		goto l
	}
	cZ = 9217516
	hB = 5
	if f == 0 {
		goto cu
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c0 == 0 {
		goto cv
	}
	c1 = f + 1
	c2 = cZ
	c3 = hB
	hC = c0
cw:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[28]))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+uint32(_consts[28]))))
	if md != mf {
		goto cx
	}
	hD = 1
	c4 = c2 + hD
	c5 = c3 - hD
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if aS == 0 {
		c6 = c4
		c7 = aS
		c8 = c5
		goto ae
	}
	hE = 1
	if c3 != hE {
		c1 = c1 + hE
		c2 = c4
		c3 = c5
		hC = aS
		goto cw
	}
	c6 = c4
	c7 = aS
	c8 = c5
ae:
	if c8 == 0 {
		goto cy
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[28]))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[28]))))
	aT = base.B2i32(mg == mi)
A:
	if aT != 0 {
		H = 8630604
		goto l
	}
	c9 = 9217470
	hF = 5
	if f == 0 {
		goto cz
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if da == 0 {
		goto cA
	}
	db = f + 1
	dc = c9
	dd = hF
	hG = da
cB:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[28]))))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(mk)+uint32(_consts[28]))))
	if mj != ml {
		goto cC
	}
	hH = 1
	de = dc + hH
	df = dd - hH
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if aU == 0 {
		dg = de
		dh = aU
		di = df
		goto af
	}
	hI = 1
	if dd != hI {
		db = db + hI
		dc = de
		dd = df
		hG = aU
		goto cB
	}
	dg = de
	dh = aU
	di = df
af:
	if di == 0 {
		goto cD
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[28]))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[28]))))
	aV = base.B2i32(mm == mo)
B:
	if aV != 0 {
		H = 8625279
		goto l
	}
	dj = 9224531
	hJ = 5
	if f == 0 {
		goto cE
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dk == 0 {
		goto cF
	}
	dl = f + 1
	dm = dj
	dn = hJ
	hK = dk
cG:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[28]))))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+uint32(_consts[28]))))
	if mp != mr {
		goto cH
	}
	hL = 1
	do = dm + hL
	dp = dn - hL
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if aW == 0 {
		dq = do
		dr = aW
		ds = dp
		goto ag
	}
	hM = 1
	if dn != hM {
		dl = dl + hM
		dm = do
		dn = dp
		hK = aW
		goto cG
	}
	dq = do
	dr = aW
	ds = dp
ag:
	if ds == 0 {
		goto cI
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[28]))))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(mt)+uint32(_consts[28]))))
	aX = base.B2i32(ms == mu)
C:
	if aX != 0 {
		goto cJ
	}
	hN = 8625147
cK:
	H = hN
l:
	mv = *(*int32)(unsafe.Add(a, _consts[26]))
	aY = m.T0[mv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = aY
	mx = base.B2i32(aY == 0)
	if aY == 0 {
		hO = 7
		goto cL
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+38)))
	mz = my | 8
	*(*uint8)(unsafe.Add(a, uint32(cu)+38)) = uint8(mz)
	hO = 0
cL:
	if aY == 0 {
		e = hO
		goto b
	}
	aa = ct
	l = S
	K = an
	goto k
w:
	kl = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[kl].(func(*base.Module, int32))(m, bU)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn22115(m, kn)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kq = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[kq].(func(*base.Module, int32))(m, kp)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kt = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[kt].(func(*base.Module, int32))(m, ks)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kw = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[kw].(func(*base.Module, int32))(m, kv)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn22115(m, ky)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kB = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[kB].(func(*base.Module, int32))(m, kA)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	kD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kE = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[kE].(func(*base.Module, int32))(m, kD)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	if bQ != 0 {
		r = bT
		goto h
	}
	bV = T
	goto bS
bK:
	ao = eF - j
	bR = 0
	goto Y
bL:
	bT = 7
	bU = bS
	goto w
bM:
	if l2&32 != 0 {
		goto cM
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j6 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[j6].(func(*base.Module, int32))(m, j5)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j8
	goto bN
cM:
	bT = 8
	bU = bS
	goto w
bO:
	ka = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn22115(m, ka)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kd = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[kd].(func(*base.Module, int32))(m, kc)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = kf
	goto bP
bQ:
	kh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ki = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[ki].(func(*base.Module, int32))(m, kh)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = kk
	goto bR
bT:
	if eJ == 100 {
		goto cN
	}
	eK = 7
cO:
	r = eK
	goto h
cN:
	eK = 31
	goto cO
ah:
	x = 0
	goto g
bU:
	eM = 93
	eN = Fn27947(m, ap, eM)
	a = m.M
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if kK == eM {
		goto cP
	}
	aq = 0
cQ:
	if aq == 0 {
		goto cR
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if eO == 58 {
		goto cS
	}
	if eO == 0 {
		goto ah
	}
	x = 4
	goto g
cP:
	aq = eN
	goto cQ
cR:
	x = 22
	goto g
cS:
	ar = aq + 1
	goto bX
bV:
	bW = eQ
	goto bW
bY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bX
	kN = *(*int32)(unsafe.Add(a, uint32(d)))
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(kN+bX))) = uint8(kO)
	goto bZ
b0:
	if ez != 0 {
		goto cT
	}
	eT = 4
cU:
	x = eT
	goto g
cT:
	eT = 0
	goto cU
cV:
	om = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*uint16)(unsafe.Add(a, uint32(g)+36)) = uint16(om)
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+38)))
	kR = kQ | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+38)) = uint8(kR)
	goto ah
b2:
	e3 = 7
	goto b4
b5:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	if e4 == 0 {
		goto cV
	}
	if e4 == 92 {
		x = eR
		goto g
	}
	goto b6
b7:
	bZ = x
	goto b8
aa:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if fb != 91 {
		goto cW
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)))
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k9 = Fn21946(m, g, k7, k8)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	r = k9
	goto h
b9:
	e8 = e7
	goto ca
cb:
	kX = *(*int32)(unsafe.Add(a, uint32(d)))
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(kX))) = uint8(kY)
	goto cc
cd:
	fa = 31
	goto ce
c:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y == 0 {
		cs = 14
		goto ai
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if hi == 91 {
		goto cX
	}
	cl = 21
	lJ = 8389027
	lK = m.G0
	z = lK - 32
	m.G0 = z
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if cm != 0 {
		goto cY
	}
cZ:
	lM = Fn27947(m, y, base.I32_extend8_s(cm))
	a = m.M
	aK = lM
D:
	m.G0 = z + 32
	if aK-y != Y {
		aL = cl
		goto E
	}
	if Y != 1 {
		goto c0
	}
	if hi == 46 {
		aL = cl
		goto E
	}
aj:
	aL = 0
E:
	cs = aL
ai:
	r = cs
	goto h
F:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fG != 46 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U + 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if lb != 48 {
		goto c2
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc)+uint32(_consts[24]))))
	if ld == 120 {
		goto c3
	}
	fR = b + 92
	fS = b + 80
	iY = 0
	*(*int64)(unsafe.Add(a, uint32(fS))) = iY
	fT = 8
	fU = *(*int32)(unsafe.Add(a, uint32(fR)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if uint32((fV-56)&255) < 248 {
		b4 = fT
		goto ak
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[30]))))
	if fW == 0 {
		b4 = fT
		goto ak
	}
	fX = fW
	ay = fU + 1
	dT = iY
c4:
	iZ = base.I64_extend_i32_u(fX) & 15
	oq = base.I64_div_s(4294967295-iZ, int64(8))
	if oq < dT {
		goto c5
	}
	i0 = dT<<3 + iZ
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32((fY-56)&255) < 248 {
		goto c6
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[30]))))
	if fZ != 0 {
		fX = fZ
		ay = ay + 1
		dT = i0
		goto c4
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(fR))) = ay
	*(*int64)(unsafe.Add(a, uint32(fS))) = i0
	b4 = 0
ak:
	f0 = b4
c7:
	b5 = f0
c8:
	if b5 == 0 {
		goto al
	}
	b6 = 0
	cg = b5
	ch = b6
	ci = b6
	aH = b6
am:
	if cg != 8 {
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(lq))))
	if lr != 0 {
		goto c
	}
	switch ch - 1 {
	case 0:
		X = aH
		goto an
	case 1:
		aI = ci
		ck = aH
		goto ao
	default:
	}
c9:
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ls != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	cj = 255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k & cj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(k) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32(k)>>8) & cj
	hf = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32(k)>>(uint(hf)%32)) & cj
	lv = Fn22104(m, d, 8431224, b+hf)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	aJ = lv
G:
	if aJ != 0 {
		goto dc
	}
	hh = 0
dd:
	r = hh
	goto h
cW:
	if fb == 48 {
		goto de
	}
	fm = b + 92
	fn = b + 80
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(fn))) = iP
	fo = 8
	fp = *(*int32)(unsafe.Add(a, uint32(fm)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if uint32((fq-58)&255) < 246 {
		b1 = fo
		goto ap
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[30]))))
	if fr == 0 {
		b1 = fo
		goto ap
	}
	fs = fr
	av = fp + 1
	dQ = iP
df:
	iQ = base.I64_extend_i32_u(fs) & 15
	on = base.I64_div_s(4294967295-iQ, int64(10))
	if on < dQ {
		goto dg
	}
	iR = dQ*10 + iQ
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32((ft-58)&255) < 246 {
		goto dh
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[30]))))
	if fu != 0 {
		fs = fu
		av = av + 1
		dQ = iR
		goto df
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(fm))) = av
	*(*int64)(unsafe.Add(a, uint32(fn))) = iR
	b1 = 0
ap:
	fv = b1
di:
	if fv != 0 {
		goto c
	}
	goto F
dj:
	fw = b + 92
	fx = b + 80
	iS = 0
	*(*int64)(unsafe.Add(a, uint32(fx))) = iS
	fy = 8
	fz = *(*int32)(unsafe.Add(a, uint32(fw)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if uint32((fA-56)&255) < 248 {
		b2 = fy
		goto aq
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+uint32(_consts[30]))))
	if fB == 0 {
		b2 = fy
		goto aq
	}
	fC = fB
	aw = fz + 1
	dR = iS
dk:
	iT = base.I64_extend_i32_u(fC) & 15
	oo = base.I64_div_s(4294967295-iT, int64(8))
	if oo < dR {
		goto dl
	}
	iU = dR<<3 + iT
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if uint32((fD-56)&255) < 248 {
		goto dm
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[30]))))
	if fE != 0 {
		fC = fE
		aw = aw + 1
		dR = iU
		goto dk
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(fw))) = aw
	*(*int64)(unsafe.Add(a, uint32(fx))) = iU
	b2 = 0
aq:
	fF = b2
dn:
	if fF == 0 {
		goto F
	}
	goto c
de:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5)+uint32(_consts[24]))))
	if k6 != 120 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at + 2
	fc = b + 92
	fd = b + 80
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(fd))) = iM
	fe = 8
	ff = *(*int32)(unsafe.Add(a, uint32(fc)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if uint32((fg-103)&255) < 201 {
		b0 = fe
		goto ar
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[30]))))
	if fh == 0 {
		b0 = fe
		goto ar
	}
	fi = fh
	au = ff + 1
	dP = iM
do:
	iN = base.I64_extend_i32_u(fi) & 15
	if int64(uint64(4294967295-iN)>>4) < dP {
		goto dp
	}
	iO = dP<<4 | iN
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if uint32((fj-103)&255) < 201 {
		goto dq
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[30]))))
	if fk != 0 {
		fi = fk
		au = au + 1
		dP = iO
		goto do
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(fc))) = au
	*(*int64)(unsafe.Add(a, uint32(fd))) = iO
	b0 = 0
ar:
	fl = b0
dr:
	if fl == 0 {
		goto F
	}
	goto c
dp:
	fl = 7
	goto dr
dg:
	fv = 7
	goto di
dl:
	fF = 7
	goto dn
ao:
	if 255 < uint32(k) {
		goto c
	}
	if 255 < uint32(ck) {
		goto c
	}
	if 65535 < uint32(aI) {
		goto c
	}
	lC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lC != 0 {
		goto ds
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI & 255
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = int32(uint32(aI) >> 8)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	lF = Fn22104(m, d, 8431224, b+48)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	aJ = lF
	goto G
an:
	if 255 < uint32(k) {
		goto c
	}
	if 16777215 < uint32(X) {
		goto c
	}
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lx != 0 {
		goto du
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	hg = 255
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X & hg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(X) >> 16)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = int32(uint32(X)>>8) & hg
	lA = Fn22104(m, d, 8431224, b+32)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	aJ = lA
	goto G
c1:
	if fG != 0 {
		goto c
	}
	goto c9
al:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gb != 46 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 1
	le = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if le != 48 {
		goto dx
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+uint32(_consts[24]))))
	if lg == 120 {
		goto dy
	}
	gm = b + 92
	gn = b + 80
	i7 = 0
	*(*int64)(unsafe.Add(a, uint32(gn))) = i7
	gp = 8
	gq = *(*int32)(unsafe.Add(a, uint32(gm)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if uint32((gr-56)&255) < 248 {
		b9 = gp
		goto as
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+uint32(_consts[30]))))
	if gs == 0 {
		b9 = gp
		goto as
	}
	gt = gs
	aB = gq + 1
	dW = i7
dz:
	i8 = base.I64_extend_i32_u(gt) & 15
	os = base.I64_div_s(4294967295-i8, int64(8))
	if os < dW {
		goto dA
	}
	i9 = dW<<3 + i8
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32((gu-56)&255) < 248 {
		goto dB
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+uint32(_consts[30]))))
	if gv != 0 {
		gt = gv
		aB = aB + 1
		dW = i9
		goto dz
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(gm))) = aB
	*(*int64)(unsafe.Add(a, uint32(gn))) = i9
	b9 = 0
as:
	gw = b9
dC:
	ca = gw
dD:
	if ca == 0 {
		goto at
	}
	cg = ca
	ch = 1
	ci = 0
	aH = G
	goto am
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U + 3
	f1 = b + 92
	f2 = b + 80
	i1 = 0
	*(*int64)(unsafe.Add(a, uint32(f2))) = i1
	f3 = 8
	f4 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	if uint32((f5-103)&255) < 201 {
		b7 = f3
		goto au
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[30]))))
	if f6 == 0 {
		b7 = f3
		goto au
	}
	f7 = f6
	az = f4 + 1
	dU = i1
dE:
	i2 = base.I64_extend_i32_u(f7) & 15
	if int64(uint64(4294967295-i2)>>4) < dU {
		goto dF
	}
	i3 = dU<<4 | i2
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if uint32((f8-103)&255) < 201 {
		goto dG
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+uint32(_consts[30]))))
	if f9 != 0 {
		f7 = f9
		az = az + 1
		dU = i3
		goto dE
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(f1))) = az
	*(*int64)(unsafe.Add(a, uint32(f2))) = i3
	b7 = 0
au:
	ga = b7
dH:
	if ga != 0 {
		goto c
	}
	goto al
c2:
	fH = b + 92
	fI = b + 80
	iV = 0
	*(*int64)(unsafe.Add(a, uint32(fI))) = iV
	fJ = 8
	fK = *(*int32)(unsafe.Add(a, uint32(fH)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if uint32((fL-58)&255) < 246 {
		b3 = fJ
		goto av
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[30]))))
	if fM == 0 {
		b3 = fJ
		goto av
	}
	fN = fM
	ax = fK + 1
	dS = iV
dI:
	iW = base.I64_extend_i32_u(fN) & 15
	op = base.I64_div_s(4294967295-iW, int64(10))
	if op < dS {
		goto dJ
	}
	iX = dS*10 + iW
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if uint32((fO-58)&255) < 246 {
		goto dK
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[30]))))
	if fP != 0 {
		fN = fP
		ax = ax + 1
		dS = iX
		goto dI
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(fH))) = ax
	*(*int64)(unsafe.Add(a, uint32(fI))) = iX
	b3 = 0
av:
	fQ = b3
dL:
	b5 = fQ
	goto c8
dJ:
	fQ = 7
	goto dL
c5:
	f0 = 7
	goto c7
dF:
	ga = 7
	goto dH
dw:
	if gb != 0 {
		goto c
	}
	X = G
	goto an
at:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if gH != 46 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if lh != 48 {
		goto dN
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+uint32(_consts[24]))))
	if lj == 120 {
		goto dO
	}
	gS = b + 92
	gT = b + 80
	jg = 0
	*(*int64)(unsafe.Add(a, uint32(gT))) = jg
	gU = 8
	gV = *(*int32)(unsafe.Add(a, uint32(gS)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	if uint32((gW-56)&255) < 248 {
		cd = gU
		goto aw
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[30]))))
	if gX == 0 {
		cd = gU
		goto aw
	}
	gY = gX
	aF = gV + 1
	dZ = jg
dP:
	jh = base.I64_extend_i32_u(gY) & 15
	ou = base.I64_div_s(4294967295-jh, int64(8))
	if ou < dZ {
		goto dQ
	}
	ji = dZ<<3 + jh
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if uint32((gZ-56)&255) < 248 {
		goto dR
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[30]))))
	if g0 != 0 {
		gY = g0
		aF = aF + 1
		dZ = ji
		goto dP
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(gS))) = aF
	*(*int64)(unsafe.Add(a, uint32(gT))) = ji
	cd = 0
aw:
	g1 = cd
dS:
	ce = g1
dT:
	if ce == 0 {
		goto ax
	}
	cg = ce
	ch = 2
	ci = aD
	aH = G
	goto am
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 3
	gx = b + 92
	gy = b + 80
	ja = 0
	*(*int64)(unsafe.Add(a, uint32(gy))) = ja
	gz = 8
	gA = *(*int32)(unsafe.Add(a, uint32(gx)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if uint32((gB-103)&255) < 201 {
		cb = gz
		goto ay
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[30]))))
	if gC == 0 {
		cb = gz
		goto ay
	}
	gD = gC
	aC = gA + 1
	dX = ja
dU:
	jb = base.I64_extend_i32_u(gD) & 15
	if int64(uint64(4294967295-jb)>>4) < dX {
		goto dV
	}
	jc = dX<<4 | jb
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32((gE-103)&255) < 201 {
		goto dW
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[30]))))
	if gF != 0 {
		gD = gF
		aC = aC + 1
		dX = jc
		goto dU
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(gx))) = aC
	*(*int64)(unsafe.Add(a, uint32(gy))) = jc
	cb = 0
ay:
	gG = cb
dX:
	if gG != 0 {
		goto c
	}
	goto at
dx:
	gc = b + 92
	gd = b + 80
	i4 = 0
	*(*int64)(unsafe.Add(a, uint32(gd))) = i4
	ge = 8
	gf = *(*int32)(unsafe.Add(a, uint32(gc)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	if uint32((gg-58)&255) < 246 {
		b8 = ge
		goto az
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+uint32(_consts[30]))))
	if gh == 0 {
		b8 = ge
		goto az
	}
	gi = gh
	aA = gf + 1
	dV = i4
dY:
	i5 = base.I64_extend_i32_u(gi) & 15
	or = base.I64_div_s(4294967295-i5, int64(10))
	if or < dV {
		goto dZ
	}
	i6 = dV*10 + i5
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32((gj-58)&255) < 246 {
		goto d0
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+uint32(_consts[30]))))
	if gk != 0 {
		gi = gk
		aA = aA + 1
		dV = i6
		goto dY
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(gc))) = aA
	*(*int64)(unsafe.Add(a, uint32(gd))) = i6
	b8 = 0
az:
	gl = b8
d1:
	ca = gl
	goto dD
dZ:
	gl = 7
	goto d1
dA:
	gw = 7
	goto dC
dV:
	gG = 7
	goto dX
dM:
	if gH != 0 {
		goto c
	}
	aI = aD
	ck = G
	goto ao
ax:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if he != 0 {
		goto d2
	}
d3:
	if 255 < uint32(k) {
		goto c
	}
	if 255 < uint32(G) {
		goto c
	}
	if 255 < uint32(aD) {
		goto c
	}
	if 255 < uint32(hc) {
		goto c
	}
	ll = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ll != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	lo = Fn22104(m, d, 8431224, b)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	aJ = lo
	goto G
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 3
	g2 = b + 92
	g3 = b + 80
	jj = 0
	*(*int64)(unsafe.Add(a, uint32(g3))) = jj
	g4 = 8
	g5 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if uint32((g6-103)&255) < 201 {
		cf = g4
		goto aA
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+uint32(_consts[30]))))
	if g7 == 0 {
		cf = g4
		goto aA
	}
	g8 = g7
	aG = g5 + 1
	d0 = jj
d6:
	jk = base.I64_extend_i32_u(g8) & 15
	if int64(uint64(4294967295-jk)>>4) < d0 {
		goto d7
	}
	jl = d0<<4 | jk
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if uint32((g9-103)&255) < 201 {
		goto d8
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[30]))))
	if ha != 0 {
		g8 = ha
		aG = aG + 1
		d0 = jl
		goto d6
	}
d8:
	*(*int32)(unsafe.Add(a, uint32(g2))) = aG
	*(*int64)(unsafe.Add(a, uint32(g3))) = jl
	cf = 0
aA:
	hb = cf
d9:
	if hb != 0 {
		goto c
	}
	goto ax
dN:
	gI = b + 92
	gJ = b + 80
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(gJ))) = jd
	gK = 8
	gL = *(*int32)(unsafe.Add(a, uint32(gI)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if uint32((gM-58)&255) < 246 {
		cc = gK
		goto aB
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[30]))))
	if gN == 0 {
		cc = gK
		goto aB
	}
	gO = gN
	aE = gL + 1
	dY = jd
ea:
	je = base.I64_extend_i32_u(gO) & 15
	ot = base.I64_div_s(4294967295-je, int64(10))
	if ot < dY {
		goto eb
	}
	jf = dY*10 + je
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if uint32((gP-58)&255) < 246 {
		goto ec
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[30]))))
	if gQ != 0 {
		gO = gQ
		aE = aE + 1
		dY = jf
		goto ea
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(gI))) = aE
	*(*int64)(unsafe.Add(a, uint32(gJ))) = jf
	cc = 0
aB:
	gR = cc
ed:
	ce = gR
	goto dT
eb:
	gR = 7
	goto ed
dQ:
	g1 = 7
	goto dS
d7:
	hb = 7
	goto d9
d2:
	if he != 46 {
		goto c
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+1)))
	if lk != 0 {
		goto c
	}
	goto d3
d4:
	lm = *(*int32)(unsafe.Add(a, uint32(d)))
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(ln)
	goto d5
da:
	lt = *(*int32)(unsafe.Add(a, uint32(d)))
	lu = 0
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(lu)
	goto db
du:
	ly = *(*int32)(unsafe.Add(a, uint32(d)))
	lz = 0
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(lz)
	goto dv
ds:
	lD = *(*int32)(unsafe.Add(a, uint32(d)))
	lE = 0
	*(*uint8)(unsafe.Add(a, uint32(lD))) = uint8(lE)
	goto dt
dc:
	hh = 7
	goto dd
cX:
	lH = Fn21946(m, g, y, Y)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	cs = lH
	goto ai
ee:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(z))) = a9
	cn = 8389028
	co = cm
ef:
	hj = z + int32(uint32(co)>>3)&28
	lN = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = 1
	*(*int32)(unsafe.Add(a, uint32(hj))) = int32(int64(lN) | int64(hk<<(uint(co)%32)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if hl != 0 {
		cn = cn + hk
		co = hl
		goto ef
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if hm == 0 {
		aK = y
		goto D
	}
	cp = y
	cq = hm
eg:
	lO = *(*int32)(unsafe.Add(a, uint32(z+int32(uint32(cq)>>3)&28)))
	if int32(uint32(lO)>>(uint(cq)%32))&1 != 0 {
		aK = cp
		goto D
	}
	cr = cp + 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if hn != 0 {
		cp = cr
		cq = hn
		goto eg
	}
	aK = cr
	goto D
cY:
	lL = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if lL != 0 {
		goto ee
	}
	goto cZ
c0:
	ho = Y + y
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(ho-1))))
	if lP != 46 {
		goto aj
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(ho-2))))
	if lQ != 46 {
		goto aj
	}
	aL = cl
	goto E
cf:
	aN = base.B2i32(f|cv == 0) & 1
	goto x
cg:
	cC = cv
	cD = cw
	cE = hp
	goto ab
ci:
	aN = 0
	goto x
cj:
	aN = 1
	goto x
ck:
	aP = base.B2i32(f|cF == 0) & 1
	goto y
cl:
	cM = cF
	cN = cG
	cO = ht
	goto ac
cn:
	aP = 0
	goto y
co:
	aP = 1
	goto y
cp:
	aR = base.B2i32(f|cP == 0) & 1
	goto z
cq:
	cW = cP
	cX = cQ
	cY = hx
	goto ad
cs:
	aR = 0
	goto z
ct:
	aR = 1
	goto z
cu:
	aT = base.B2i32(f|cZ == 0) & 1
	goto A
cv:
	c6 = cZ
	c7 = c0
	c8 = hB
	goto ae
cx:
	aT = 0
	goto A
cy:
	aT = 1
	goto A
cz:
	aV = base.B2i32(f|c9 == 0) & 1
	goto B
cA:
	dg = c9
	dh = da
	di = hF
	goto af
cC:
	aV = 0
	goto B
cD:
	aV = 1
	goto B
cE:
	aX = base.B2i32(f|dj == 0) & 1
	goto C
cF:
	dq = dj
	dr = dk
	ds = hJ
	goto ag
cH:
	aX = 0
	goto C
cI:
	aX = 1
	goto C
cJ:
	hN = 9184021
	goto cK
bi:
	e = 14
	goto b
bj:
	e = 7
	goto b
bd:
	aa = 1
	l = I
	K = J
	goto k
aR:
	ab = hS
	goto aS
aT:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	mG = mF | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(mG)
	hT = l - ab
	dv = hT + K
	if uint32(dv) < 2 {
		goto aC
	}
	if l2&128 != 0 {
		goto eh
	}
	hV = 1
	hW = Fn22113(m, ab+hV, dv-hV)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hW
	if hW == 0 {
		e = 7
		goto b
	}
aC:
	aZ = 0 - hT
	goto aU
eh:
	dw = c + 112
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(dw))) = 0
	dx = 1
	hU = Fn21951(m, c+112, ab+dx, dv-dx, dx, 2)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if hU != 0 {
		e = hU
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c+112)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mI
	goto aC
aV:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	hX = 2
	mL = mK | hX
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(mL)
	hY = l - a0
	dy = hY + aZ
	if uint32(hX) <= uint32(dy) {
		goto ei
	}
	mP = *(*int32)(unsafe.Add(a, _consts[26]))
	h2 = m.T0[mP].(func(*base.Module, int32) int32)(m, 9355702)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h2
	if h2 == 0 {
		e = 7
		goto b
	}
aD:
	a1 = 0 - hY
	goto aW
ei:
	if l2&128 != 0 {
		goto ej
	}
	h0 = 1
	h1 = Fn22113(m, a0+h0, dy-h0)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h1
	if h1 != 0 {
		goto aD
	}
	e = 7
	goto b
ej:
	dz = c + 112
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(dz))) = 0
	dA = 1
	hZ = Fn21951(m, c+112, a0+dA, dy-dA, dA, 4)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if hZ != 0 {
		e = hZ
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c+112)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mN
	goto aD
f:
	np = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(l1)))
	nr = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nr].(func(*base.Module, int32))(m, nq)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nu = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nu].(func(*base.Module, int32))(m, nt)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn22115(m, nw)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	nz = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nz].(func(*base.Module, int32))(m, ny)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	nC = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nC].(func(*base.Module, int32))(m, nB)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nF = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nF].(func(*base.Module, int32))(m, nE)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	nI = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nI].(func(*base.Module, int32))(m, nH)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	nL = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nL].(func(*base.Module, int32))(m, nK)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	nO = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nO].(func(*base.Module, int32))(m, nN)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	nR = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nR].(func(*base.Module, int32))(m, nQ)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = oz
	iI = 0
	goto aN
aX:
	dB = c + 112
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(dB))) = 0
	h4 = Fn21951(m, c+112, l, a1, 1, 2)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if h4 != 0 {
		e = h4
		goto b
	}
	h5 = c + 112
	mS = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h6
	a2 = h6
	h = mS
	goto aY
aZ:
	dC = Fn22113(m, a2, h)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dC
	if dC != 0 {
		i = dC
		goto N
	}
	e = 7
	goto b
q:
	nj = *(*int32)(unsafe.Add(a, uint32(c+112)+4))
	if nj == 0 {
		goto ek
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c+112)))
	if iF == 0 {
		goto f
	}
	iG = iF
el:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nn = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[nn].(func(*base.Module, int32))(m, nm)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iG
	goto f
i:
	if E != 0 {
		a3 = E
		L = N
		goto a0
	}
	goto f
n:
	in = 1
	E = a3 - in
	N = L + in
	goto i
a1:
	if uint32(a3) < 3 {
		goto n
	}
	if h8 != 37 {
		goto n
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if mV != 50 {
		goto n
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if mW&223 != 69 {
		goto n
	}
	h9 = 3
	ia = -3
	goto a2
a4:
	if h == 2 {
		n = i
		o = h
		goto e
	}
	if ij != 37 {
		n = i
		o = h
		goto e
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if m0 != 50 {
		n = i
		o = h
		goto e
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if m1&223 != 69 {
		n = i
		o = h
		goto e
	}
	ik = 3
	il = -3
	goto a5
H:
	if a7 == 0 {
		dN = ae
		goto O
	}
	if ae == 0 {
		s = dM
		a4 = a7
		goto a8
	}
	dN = ae
	goto O
d:
	dL = 1
	nh = Fn22102(m, c+112, s, dL)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	ae = nh
	a7 = a4 - dL
	dM = s + dL
	goto H
a9:
	iw = 2
	ad = a4 - iw
	O = s + iw
	goto ba
bb:
	iy = 0
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch iz - 46 {
	case 0:
		iA = -1
		iB = 1
		goto em
	case 1:
		ae = iy
		a7 = ad
		dM = O
		goto H
	default:
	}
	if uint32(ad) < 3 {
		goto d
	}
	if iz != 37 {
		goto d
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if m8 != 50 {
		goto d
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if m9&223 != 69 {
		goto d
	}
	iA = -3
	iB = 3
em:
	iC = O + iB
	dF = iA + ad
	if dF != 0 {
		goto en
	}
eo:
	dG = *(*int32)(unsafe.Add(a, uint32(c+112)+4))
	if dG == 0 {
		goto I
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+112)))
	dI = 0
	if dG == dI {
		a6 = dI
		goto aE
	}
	a5 = dH + dG - 1
ep:
	if uint32(a5) < uint32(dH) {
		a6 = dI
		goto aE
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	iD = a5 - 1
	if nb != 47 {
		a5 = iD
		goto ep
	}
	a6 = iD + 1
aE:
	if a6 == 0 {
		goto I
	}
	dJ = c + 112
	dK = a6 - dH
	nc = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if uint32(dK) <= uint32(nc) {
		goto eq
	}
I:
	if dF != 0 {
		ae = iy
		a7 = dF
		dM = iC
		goto H
	}
	goto bc
en:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	if na != 47 {
		goto d
	}
	goto eo
eq:
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = dK
	nd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ne = 0
	*(*uint8)(unsafe.Add(a, uint32(nd+dK))) = uint8(ne)
	goto I
ek:
	nk = *(*int32)(unsafe.Add(a, _consts[26]))
	iE = m.T0[nk].(func(*base.Module, int32) int32)(m, 9355702)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if iE != 0 {
		iG = iE
		goto el
	}
	e = 7
	goto b
}
func Fn23944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, gp, k, bS, gq, dm, bT, gr, gs, bU, gt, dn, do, gu, gv, gw int32
	var gx, e, gy, ah, aX, gz, gA, gB, dp, dq, gC, ai, bV, dr, ds, dt int32
	var aY, gD, bW, du, gE, dv, gF, dw, dx, aZ, dy, dz, gG, dA, gH, dB int32
	var bX, gI, dC, gJ, bY, aj, gK, gL, dD, gM, dE, dF, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, a0, gV, gW, q, gX, dG, dH, gY, gZ, g0, g1, g2 int32
	var g3, g4, dI, dJ, g5, g6, dK, dL, g7, g8, dM, dN, g9, ha, dO, dP int32
	var hb, hc, dQ, dR, hd, he, dS, dT, hf, hg, dU, dV, hh, C, hi, dW int32
	var dX, dY, hj, dZ, a1, a2, a3, a4, a5, a6, a7, a8, d0, d1, a9, d2 int32
	var ba, d3, bb, d4, bc, d5, bd, d6, be, d7, bf, d8, bZ, hk, hl, hm int32
	var hn, ho, d9, hp, K, b0, ea, hq, b1, eb, hr, hs, ht, ec, f, ak int32
	var al, am, hu, D, hv, hw, b, hx, b2, hy, b3, hz, b4, hA, b5, hB int32
	var b6, hC, b7, hD, b8, hE, b9, hF, ca, hG, cb, hH, hI, hJ, h, hK int32
	var hL, cc, hM, ed, hN, hO, E, hP, hQ, hR, cd, an, ao, hS, hT, hU int32
	var hV, hW, ee, hX, ce, hY, cf, cg, hZ, bg, h0, ap, h1, h2, bh, ef int32
	var ch, eg, ci, h3, h4, h5, i, F, h6, bi, h7, h8, h9, ia, ib, L int32
	var bj, eh, ic, ei, id, G, bk, ej, ie, ek, ig, el, cj, ih, ck, em int32
	var ii, en, ij, ik, eo, il, ep, im, eq, in, bl, io, ip, iq, er, ir int32
	var es, et, eu, cl, cm, ev, aq, is, it, cn, co, ew, bm, iu, iv, ex int32
	var iw, ey, ez, cp, ix, iy, iz, iA, iB, eA, eB, eC, iC, iD, iE, u int32
	var iF, v, iG, iH, cq, bn, iI, bo, iJ, cr, cs, ct, bp, iK, bq, iL int32
	var ar, iM, iN, cu, as, br, cv, w, iO, eD, iP, iQ, r, iR, iS, iT int32
	var eE, bs, x, cw, j, iU, bt, iV, iW, iX, iY, iZ, N, bu, eF, i0 int32
	var i1, eG, i2, O, l, bv, eH, at, i3, eI, i4, cx, i5, cy, eJ, i6 int32
	var eK, i7, i8, eL, i9, ja, P, jb, cz, jc, eM, eN, eO, eP, jd, eQ int32
	var je, bw, jf, jg, au, cA, jh, Q, cB, cC, ji, eR, bx, jj, jk, jl int32
	var jm, eS, by, eT, jn, eU, cD, jo, cE, cF, eV, jp, eW, eX, cG, cH int32
	var cI, jq, eY, cJ, cK, eZ, av, jr, js, cL, R, cM, s, jt, ju, aw int32
	var jv, jw, jx, jy, cN, S, bz, cO, jz, T, cP, cQ, jA, e0, bA, jB int32
	var jC, jD, jE, e1, e2, jF, cR, bB, jG, e3, e4, jH, jI, e5, cS, e6 int32
	var jJ, e7, e8, jK, bC, bD, jL, ax, y, z, jM, jN, jO, jP, e9, fa int32
	var jQ, fb, bE, fc, jR, jS, jT, fd, jU, bF, fe, jV, jW, jX, ff, jY int32
	var bG, cT, cU, cV, cW, jZ, j0, bH, ay, az, aA, aB, H, I, c, U int32
	var V, W, aC, aD, aE, X, aF, aG, aH, aI, j1, j2, j3, fg, j4, j5 int32
	var fh, j6, fi, j7, fj, j8, fk, j9, fl, ka, fm, kb, fn, kc, fo, kd int32
	var fp, ke, fq, kf, kg, bI, kh, fr, ki, g, kj, kk, kl, fs, km, ft int32
	var fu, fv, cX, fw, fx, fy, cY, fz, cZ, fA, c0, fB, fC, J, Y, bJ int32
	var fD, fE, fF, c1, fG, fH, c2, bK, fI, c3, bL, bM, c4, fJ, fK, fL int32
	var fM, kn, ko, o, bN, fN, kp, kq, kr, fO, ks, bO, fP, kt, ku, kv int32
	var fQ, kw, c5, kx, fR, ky, Z, aa, ab, ac, n, aJ, aK, aL, p, d int32
	var ad, t, ae, aM, af, kz, fS, kA, fT, kB, aN, kC, fU, fV, fW, aO int32
	var fX, kD, fY, fZ, kE, f0, bP, f1, f2, c6, f3, f4, f5, f6, c7, f7 int32
	var f8, f9, kF, c8, c9, ga, gb, gc, gd, kG, da, db, ge, kH, gf, gg int32
	var kI, kJ, gh, kK, kL, dc, A, bQ, dd, de, df, ag, dg, kM, kN, kO int32
	var gi, kP, gj, kQ, kR, kS, kT, aP, aQ, aR, aS, aT, aU, aV, B, bR int32
	var aW, gk, kU, dh, kV, gl, di, kW, kX, dj, kY, gm, gn, kZ, k0, k1 int32
	var dk int32
	var k2 int64
	_, _, _, _, _, _, _ = hs, hV, io, jf, jk, jC, kS
	dl = 0
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+200)))
	if gp != 0 {
		goto R
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if gq != bS {
		bT = bS
		goto r
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if dm&64 != 0 {
		bT = bS
		goto r
	}
	bT = int32(uint32(dm&128) >> 7)
r:
	if bT == 0 {
		goto s
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+724)))
	if uint32(gr) < 32 {
		goto s
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bU = Fn24681(m, l1, l0+720, gs)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(l0)+724)))
	if dn < 0 {
		goto S
	}
	do = dn >> 5
T:
	if bU == do {
		goto U
	}
V:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if gv-gw == bU {
		aV = l0
		B = l1
		bR = l2
		aW = 1
		gk = k
		goto W
	}
s:
	gx = m.G0
	e = gx - 80
	m.G0 = e
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 32 <= uint32(gy) {
		goto X
	}
	aj = -1
Y:
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dD = gK - gL
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if dE < 0 {
		goto Z
	}
	dF = dE >> 5
aa:
	if dF == aj {
		goto ab
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if 32 <= uint32(gS) {
		goto ac
	}
	a0 = -1
ad:
	if aj != dD {
		goto ae
	}
	q = 1
af:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if dG < 0 {
		goto ag
	}
	dH = dG >> 5
ah:
	if dH == a0 {
		goto ai
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g3 == 0 {
		goto aj
	}
	d9 = 16
	hp = m.G0
	K = hp - d9
	m.G0 = K
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+4)))
	if ea&17 != 0 {
		b1 = 0
		goto t
	}
	if ea&2 != 0 {
		b1 = b0 + 6
		goto t
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	b1 = hq
t:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b1 + eb<<1
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hs = Fn26636(m, e+d9, 0, K+12, hr-eb)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ht
	m.G0 = K + 16
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23988876
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = ec
	f = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	ak = e + 16
	al = e + 4
	am = l2 + 200
	hu = m.G0
	D = hu - 448
	m.G0 = D
	hv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ec < hv {
		dc = l0
		A = l1
		bQ = l2
		dd = l3
		de = D
		df = q
		ag = e
		dg = k
		goto u
	}
	hw = m.G0
	b = hw - 240
	m.G0 = b
	Fn26494(m, 25707272)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[33]))
	if b2 != 0 {
		goto ak
	}
al:
	b3 = *(*int32)(unsafe.Add(a, _consts[34]))
	if b3 != 0 {
		goto am
	}
an:
	b4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if b4 != 0 {
		goto ao
	}
ap:
	b5 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b5 != 0 {
		goto aq
	}
ar:
	b6 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b6 != 0 {
		goto as
	}
at:
	b7 = *(*int32)(unsafe.Add(a, _consts[38]))
	if b7 != 0 {
		goto au
	}
av:
	b8 = *(*int32)(unsafe.Add(a, _consts[39]))
	if b8 != 0 {
		goto aw
	}
ax:
	b9 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b9 != 0 {
		goto ay
	}
az:
	ca = *(*int32)(unsafe.Add(a, _consts[41]))
	if ca != 0 {
		goto aA
	}
aB:
	cb = *(*int32)(unsafe.Add(a, _consts[42]))
	if cb != 0 {
		goto aC
	}
aD:
	hI = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn27779(m, hI)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hJ <= 0 {
		goto aE
	}
	Z = l0
	aa = l1
	ab = l2
	ac = l3
	n = 0
	aJ = b
	aK = l3
	aL = f
	p = ak
	d = D
	ad = q
	t = e
	ae = al
	aM = am
	af = k
e:
	m.G0 = aJ + 240
	kz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 0 < kz {
		dc = Z
		A = aa
		bQ = ab
		dd = ac
		de = d
		df = ad
		ag = t
		dg = af
		goto u
	}
	fS = *(*int32)(unsafe.Add(a, uint32(n)+168))
	kA = *(*int32)(unsafe.Add(a, uint32(n)+172))
	fT = *(*int32)(unsafe.Add(a, uint32(n)+160))
	kB = *(*int32)(unsafe.Add(a, uint32(n)+164))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fU = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if fU < 0 {
		goto aF
	}
	fV = fU >> 5
aG:
	fW = fV - aN
	if 100 <= fW {
		goto aH
	}
	aO = fW
aI:
	fX = d + 240
	kD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if fY&2 != 0 {
		goto aJ
	}
	fZ = kD
aK:
	kE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f0 = base.I32_extend16_s(fY)
	if f0 < 0 {
		goto aL
	}
	bP = f0 >> 5
aM:
	if aN < bP {
		goto aN
	}
	f1 = bP
aO:
	f2 = 0
	if f2 <= aN {
		goto aP
	}
	c6 = f2
aQ:
	f3 = fZ + c6<<1
	if fX == f3 {
		goto h
	}
	f4 = bP - c6
	if aO < f4 {
		goto aR
	}
	f5 = f4
aS:
	f6 = 0
	if f6 <= aO {
		goto aT
	}
	c7 = f6
aU:
	if c7 <= 0 {
		goto h
	}
	f7 = c7 << 1
	if f7 == 0 {
		goto h
	}
	base.MemoryCopy(m, fX, f3, f7)
h:
	f8 = d + 240
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	f9 = Fn26875(m, d+32, 100, f8, aO, aL, d+28)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	Fn26327(m, fT, kB, d+32, f9, t, d+24, d+20)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	Fn26327(m, fS, kA, d+240, f9, t, d+16, d+12)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c9 < c8 {
		goto v
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ga == -1 {
		goto v
	}
	gc = c9
	gd = fT + ga<<4
aV:
	kG = *(*int32)(unsafe.Add(a, uint32(gd)))
	da = kG
	db = aM
	ge = 4
aW:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(kH)
	gf = 1
	gg = ge - gf
	if gg != 0 {
		da = da + gf
		db = db + 2
		ge = gg
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aN + gc
w:
	Fn26494(m, 25707272)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+176))
	gh = kJ - 1
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = gh
	if gh == 0 {
		goto aX
	}
aY:
	kL = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn27779(m, kL)
	a = m.M
	dc = Z
	A = aa
	bQ = ab
	dd = ac
	de = d
	df = ad
	ag = t
	dg = af
u:
	m.G0 = de + 448
	if df == 0 {
		goto aZ
	}
	gi = 1
a0:
	kP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 0 < kP {
		goto a1
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if gj != 0 {
		kQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = kQ + gj
		kR = *(*int32)(unsafe.Add(a, uint32(A)+4))
		*(*int32)(unsafe.Add(a, uint32(bQ)+64)) = kR
	}
a1:
	kS = Fn26647(m, ag+16)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	aP = dc
	aQ = A
	aR = bQ
	aS = gi
	aT = ag
	aU = dg
f:
	m.G0 = aT + 80
	aV = aP
	B = aQ
	bR = aR
	aW = aS & 1
	gk = aU
W:
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+200)))
	if kU == 0 {
		goto a2
	}
	dh = 1
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	if kV != dh {
		di = dh
		goto x
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bR)+68))
	if gl&64 != 0 {
		di = dh
		goto x
	}
	di = int32(uint32(gl&128) >> 7)
x:
	if di != 0 {
		dk = aW
		goto y
	}
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+660)))
	if uint32(kW) < 32 {
		dk = aW
		goto y
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	dj = Fn24681(m, B, aV+656, kX)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(aV)+664))
	gm = int32(*(*int16)(unsafe.Add(a, uint32(aV)+660)))
	if gm < 0 {
		goto a3
	}
	gn = gm >> 5
a4:
	if dj == gn {
		goto a5
	}
a6:
	if aW != 0 {
		goto a7
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dk = base.B2i32(k0-k1 == dj)
y:
	return dk
R:
	return 0
S:
	do = gt
	goto T
U:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gu + bU
	goto V
X:
	ah = l0 + 12
	aX = 0
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dp = int32(*(*int16)(unsafe.Add(a, uint32(ah)+4)))
	if dp < aX {
		goto a8
	}
	dq = dp >> 5
a9:
	gC = Fn26477(m, gz-gA, dq)
	a = m.M
	if gC <= 0 {
		bY = aX
		goto z
	}
	ai = aX
	bV = aX
ba:
	dr = 65535
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = ai + ds
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	gD = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	bW = int32(*(*int16)(unsafe.Add(a, uint32(aY)+4)))
	if bW < 0 {
		goto bb
	}
	du = bW >> 5
bc:
	if uint32(dt) < uint32(du) {
		goto bd
	}
	dw = dr
be:
	dx = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(ah)+4)))
	dy = aZ >> 5
	if aZ < 0 {
		goto bf
	}
	dz = dy
bg:
	if uint32(ai) < uint32(dz) {
		goto bh
	}
	dB = dr
bi:
	if dB != dw {
		bY = ai
		goto z
	}
	bX = ai + 1
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ < 0 {
		goto bj
	}
	dC = dy
bk:
	gJ = Fn26477(m, gI-ds, dC)
	a = m.M
	if bX < gJ {
		ai = bX
		bV = bV + 2
		goto ba
	}
	bY = bX
z:
	aj = bY
	goto Y
a8:
	dq = gB
	goto a9
bb:
	du = gD
	goto bc
bd:
	gE = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if bW&2 != 0 {
		goto bl
	}
	dv = gE
bm:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(dt<<1+dv))))
	dw = gF
	goto be
bl:
	dv = aY + 6
	goto bm
bf:
	dz = dx
	goto bg
bh:
	gG = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if aZ&2 != 0 {
		goto bn
	}
	dA = gG
bo:
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(dA+bV))))
	dB = gH
	goto bi
bn:
	dA = l0 + 18
	goto bo
bj:
	dC = dx
	goto bk
Z:
	dF = gM
	goto aa
ab:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+204)) = uint16(gN)
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = gO
	gP = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+206)) = uint16(gP)
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gQ + aj
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = gR
	aP = l0
	aQ = l1
	aR = l2
	aS = base.B2i32(aj == dD)
	aT = e
	aU = k
	goto f
ac:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gU = Fn24681(m, l1, l0+76, gT)
	a = m.M
	a0 = gU
	goto ad
ae:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = base.B2i32(gV-gW == a0)
	goto af
ag:
	dH = gX
	goto ah
ai:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+204)) = uint16(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = gZ
	g0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+206)) = uint16(g0)
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g1 + a0
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = g2
	aP = l0
	aQ = l1
	aR = l2
	aS = q
	aT = e
	aU = k
	goto f
aj:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dI = Fn24681(m, l1, l0+144, g4)
	a = m.M
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+148)))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dK = Fn24681(m, l1, l0+208, g6)
	a = m.M
	dL = int32(*(*int16)(unsafe.Add(a, uint32(l0)+212)))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dM = Fn24681(m, l1, l0+272, g8)
	a = m.M
	dN = int32(*(*int16)(unsafe.Add(a, uint32(l0)+276)))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dO = Fn24681(m, l1, l0+336, ha)
	a = m.M
	dP = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dQ = Fn24681(m, l1, l0+400, hc)
	a = m.M
	dR = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dS = Fn24681(m, l1, l0+464, he)
	a = m.M
	dT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dU = Fn24681(m, l1, l0+528, hg)
	a = m.M
	dV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	C = 0
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dW = Fn24681(m, l1, l0+592, hi)
	a = m.M
	dX = 0
	dY = base.B2i32(C < dI) | base.B2i32(C < dK) | base.B2i32(C < dM) | base.B2i32(C < dO) | base.B2i32(C < dQ) | base.B2i32(C < dS) | base.B2i32(C < dU) | base.B2i32(dX < dW) | q
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+596)))
	if dZ < dX {
		goto bp
	}
	a1 = dZ >> 5
bq:
	if dV < 0 {
		goto br
	}
	a2 = dV >> 5
bs:
	if dT < 0 {
		goto bt
	}
	a3 = dT >> 5
bu:
	if dR < 0 {
		goto bv
	}
	a4 = dR >> 5
bw:
	if dP < 0 {
		goto bx
	}
	a5 = dP >> 5
by:
	if dN < 0 {
		goto bz
	}
	a6 = dN >> 5
bA:
	if dL < 0 {
		goto bB
	}
	a7 = dL >> 5
bC:
	if dJ < 0 {
		goto bD
	}
	a8 = dJ >> 5
bE:
	d0 = 0
	if d0 < a8 {
		goto bF
	}
	d1 = d0
bG:
	if dI == a8 {
		goto bH
	}
	a9 = 0
bI:
	if a9 < a7 {
		goto bJ
	}
	d2 = a9
bK:
	if dK == a7 {
		goto bL
	}
	ba = a9
bM:
	if ba < a6 {
		goto bN
	}
	d3 = ba
bO:
	if a6 == dM {
		goto bP
	}
	bb = ba
bQ:
	if bb < a5 {
		goto bR
	}
	d4 = bb
bS:
	if a5 == dO {
		goto bT
	}
	bc = bb
bU:
	if bc < a4 {
		goto bV
	}
	d5 = bc
bW:
	if a4 == dQ {
		goto bX
	}
	bd = bc
bY:
	if bd < a3 {
		goto bZ
	}
	d6 = bd
b0:
	if a3 == dS {
		goto b1
	}
	be = bd
b2:
	if be < a2 {
		goto b3
	}
	d7 = be
b4:
	if a2 == dU {
		goto b5
	}
	bf = be
b6:
	if bf < a1 {
		goto b7
	}
	d8 = bf
b8:
	if dW == a1 {
		goto b9
	}
	bZ = bf
ca:
	if bZ == 0 {
		aP = l0
		aQ = l1
		aR = l2
		aS = dY
		aT = e
		aU = k
		goto f
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+204)) = uint16(hk)
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = hl
	hm = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+206)) = uint16(hm)
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hn + bZ
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ho
	aP = l0
	aQ = l1
	aR = l2
	aS = dY
	aT = e
	aU = k
	goto f
bp:
	a1 = hj
	goto bq
br:
	a2 = hh
	goto bs
bt:
	a3 = hf
	goto bu
bv:
	a4 = hd
	goto bw
bx:
	a5 = hb
	goto by
bz:
	a6 = g9
	goto bA
bB:
	a7 = g7
	goto bC
bD:
	a8 = g5
	goto bE
bF:
	d1 = a8
	goto bG
bH:
	a9 = d1
	goto bI
bJ:
	d2 = a7
	goto bK
bL:
	ba = d2
	goto bM
bN:
	d3 = a6
	goto bO
bP:
	bb = d3
	goto bQ
bR:
	d4 = a5
	goto bS
bT:
	bc = d4
	goto bU
bV:
	d5 = a4
	goto bW
bX:
	bd = d5
	goto bY
bZ:
	d6 = a3
	goto b0
b1:
	be = d6
	goto b2
b3:
	d7 = a2
	goto b4
b5:
	bf = d7
	goto b6
b7:
	d8 = a1
	goto b8
b9:
	bZ = d8
	goto ca
a:
	return 0
aE:
	cc = Fn26329(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ed
	if f == ed {
		goto cb
	}
	E = f
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	hP = Fn27955(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hP
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k2
	Fn26441(m, b+40, b+16, b+96)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if 0 < hR {
		goto cd
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 193
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = b + 176
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd
	if cd == an {
		goto ce
	}
	hS = Fn27955(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = hS
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(ao)))
	hU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hV = Fn25397(m, b+184, hT, hU, b+104)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	ee = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if hX <= ee {
		goto cg
	}
	eB = an
	eC = ee
ch:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if iC != 0 {
		goto ci
	}
cj:
	u = Fn25405(m, eB)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if u == 0 {
		goto ck
	}
	v = Fn25405(m, eC)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if v == 0 {
		goto cl
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cq
	bn = Fn26366(m, 15808, 15809, cq, b+184)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	bo = Fn26366(m, 15808, 15809, 0, b+176)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	cr = 0
	cs = cr
	ct = cr
	bp = cr
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = Fn26784(m, 8581621, iK, b+96)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ar = Fn26792(m, bq, 24297475, 0, b+96)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if ar == 0 {
		goto cn
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	cu = iN
co:
	if 0 < cu {
		goto cp
	}
	cJ = cs
	cK = ct
cq:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	av = Fn26792(m, bq, 24297488, eZ, b+172)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if av == 0 {
		goto cr
	}
	js = *(*int32)(unsafe.Add(a, uint32(av)+108))
	cL = js
cs:
	if 0 < cL {
		goto ct
	}
	e4 = cJ
cu:
	jH = Fn26330(m, b+40)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if jH != 0 {
		goto cv
	}
	e5 = 2
cw:
	bC = e5
	bD = e4
A:
	if av == 0 {
		ax = bC
		y = bD
		z = cK
		goto i
	}
	Fn26767(m, av)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	ax = bC
	y = bD
	z = cK
i:
	if ar != 0 {
		goto cx
	}
cy:
	if bq != 0 {
		goto cz
	}
cA:
	if ax != 0 {
		goto cB
	}
	cs = y
	ct = z
	bp = bp + 1
	goto cm
b:
	hK = *(*int32)(unsafe.Add(a, uint32(h)+176))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = hK + 1
	hL = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn27779(m, hL)
	a = m.M
	Z = l0
	aa = l1
	ab = l2
	ac = l3
	n = h
	aJ = b
	aK = l3
	aL = f
	p = ak
	d = D
	ad = q
	t = e
	ae = al
	aM = am
	af = k
	goto e
ak:
	hy = Fn27948(m, f, b2)
	a = m.M
	if hy == 0 {
		h = b2
		goto b
	}
	goto al
am:
	hz = Fn27948(m, f, b3)
	a = m.M
	if hz == 0 {
		h = b3
		goto b
	}
	goto an
ao:
	hA = Fn27948(m, f, b4)
	a = m.M
	if hA == 0 {
		h = b4
		goto b
	}
	goto ap
aq:
	hB = Fn27948(m, f, b5)
	a = m.M
	if hB == 0 {
		h = b5
		goto b
	}
	goto ar
as:
	hC = Fn27948(m, f, b6)
	a = m.M
	if hC == 0 {
		h = b6
		goto b
	}
	goto at
au:
	hD = Fn27948(m, f, b7)
	a = m.M
	if hD == 0 {
		h = b7
		goto b
	}
	goto av
aw:
	hE = Fn27948(m, f, b8)
	a = m.M
	if hE == 0 {
		h = b8
		goto b
	}
	goto ax
ay:
	hF = Fn27948(m, f, b9)
	a = m.M
	if hF == 0 {
		h = b9
		goto b
	}
	goto az
aA:
	hG = Fn27948(m, f, ca)
	a = m.M
	if hG == 0 {
		h = ca
		goto b
	}
	goto aB
aC:
	hH = Fn27948(m, f, cb)
	a = m.M
	if hH == 0 {
		h = cb
		goto b
	}
	goto aD
cb:
	hN = Fn25518(m)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	E = hN
	goto cc
j:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+48)))
	if j1 != 0 {
		goto cC
	}
cD:
	fg = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if fg < j4 {
		Z = ay
		aa = az
		ab = aA
		ac = aB
		n = fg
		aJ = H
		aK = I
		aL = c
		p = aC
		d = aD
		ad = aE
		t = aF
		ae = aG
		aM = aH
		af = aI
		goto e
	}
	Fn26494(m, 25707272)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, _consts[33]))
	if fh != 0 {
		goto cE
	}
cF:
	fi = *(*int32)(unsafe.Add(a, _consts[34]))
	if fi == 0 {
		goto B
	}
	j7 = Fn27948(m, c, fi)
	a = m.M
	if j7 != 0 {
		goto B
	}
	o = 1
c:
	if 0 < V {
		goto cG
	}
cH:
	Fn25407(m, X)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if 0 < W {
		goto cI
	}
cJ:
	Fn25407(m, U)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[33])))
	kx = *(*int32)(unsafe.Add(a, uint32(c5)+176))
	*(*int32)(unsafe.Add(a, uint32(c5)+176)) = kx + 1
	fR = c5
cK:
	ky = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn27779(m, ky)
	a = m.M
	Z = ay
	aa = az
	ab = aA
	ac = aB
	n = fR
	aJ = H
	aK = I
	aL = c
	p = aC
	d = aD
	ad = aE
	t = aF
	ae = aG
	aM = aH
	af = aI
	goto e
k:
	bH = 0
	ay = l0
	az = l1
	aA = l2
	aB = l3
	H = b
	I = l3
	c = f
	U = bH
	V = bH
	W = bH
	aC = ak
	aD = D
	aE = q
	X = bH
	aF = e
	aG = al
	aH = am
	aI = k
	goto j
cd:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
ce:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 0
	goto cf
cg:
	ce = Fn26329(m)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	cf = dl
	cg = dl
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bg = Fn26784(m, 8581621, hZ, b+172)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	ap = Fn26792(m, bg, 24297475, 0, b+172)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if ap == 0 {
		goto cM
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	bh = h2
cN:
	if 0 < bh {
		goto cO
	}
	cl = cf
	cm = cg
cP:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ev
	aq = Fn26792(m, bg, 24297488, ev, b+104)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if aq == 0 {
		goto cQ
	}
	it = *(*int32)(unsafe.Add(a, uint32(aq)+108))
	cn = it
cR:
	if 0 < cn {
		goto cS
	}
	cp = cm
cT:
	ix = Fn26330(m, b+184)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if aq != 0 {
		goto cU
	}
cV:
	if ap != 0 {
		goto cW
	}
cX:
	if bg != 0 {
		goto cY
	}
cZ:
	if ix != 0 {
		cf = cl
		cg = cp
		goto cL
	}
	eA = 4
	eB = cp << (uint(eA) % 32)
	eC = cl << (uint(eA) % 32)
	goto ch
cM:
	bh = 0
	goto cN
cO:
	ef = cf
	ch = 0
c0:
	eg = ef + 1
	ci = Fn26779(m, ap, ch, 0, b+172)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = Fn26782(m, ci, 0, b+168, b+172)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if ce != 0 {
		goto c1
	}
	er = eg
c2:
	if ci != 0 {
		goto c3
	}
c4:
	es = 1
	et = er + es
	eu = ch + es
	if eu != bh {
		ef = et
		ch = eu
		goto c0
	}
	cl = et
	cm = bh + cg
	goto cP
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h4
	i = b + 104
	F = *(*int32)(unsafe.Add(a, uint32(b)+168))
	h6 = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(h6)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	bi = *(*int32)(unsafe.Add(a, uint32(b+100)))
	if bi == 0 {
		goto c5
	}
	if F < -1 {
		goto l
	}
	if 0&base.B2i32(F == -1) != 0 {
		goto l
	}
	if F == -1 {
		goto c6
	}
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(bi+F<<1))))
	if h8 != 0 {
		goto l
	}
	L = F
	bj = 8
C:
	if L <= 1023 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	eh = bj | -32
c8:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bi
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L + 1
D:
	ic = *(*int32)(unsafe.Add(a, uint32(ce)))
	ei = Fn26376(m, ic, i)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ei == 0 {
		goto c9
	}
	G = ei
	bk = 0
da:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if ej&1 != 0 {
		goto db
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(b)+108)))
	if ek&1 != 0 {
		goto m
	}
	ig = *(*int32)(unsafe.Add(a, uint32(G)+8))
	el = base.I32_extend16_s(ej)
	if el < 0 {
		goto dc
	}
	cj = el >> 5
dd:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = base.I32_extend16_s(ek)
	if ck < 0 {
		goto de
	}
	em = ck >> 5
df:
	if cj != em {
		goto m
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ck&2 != 0 {
		goto dg
	}
	en = ii
dh:
	ij = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if ik&2 != 0 {
		goto di
	}
	eo = ij
dj:
	il = Fn27942(m, eo, en, cj<<1)
	a = m.M
	if il == 0 {
		bl = bk
		goto n
	}
m:
	ep = bk + 1
	im = *(*int32)(unsafe.Add(a, uint32(ce)))
	eq = Fn26376(m, im, G)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if eq != 0 {
		G = eq
		bk = ep
		goto da
	}
	bl = ep
n:
	io = Fn26647(m, i)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iq
	er = bl + eg
	goto c2
c5:
	h7 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(h7)
	goto D
c6:
	if F != -1 {
		L = F
		bj = 8
		goto C
	}
	ia = Fn26892(m, bi)
	a = m.M
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	L = ia
	bj = ib
	goto C
l:
	h9 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(h9)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto D
c7:
	eh = bj&31 | L<<5
	goto c8
c9:
	bl = 0
	goto n
db:
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(b)+108)))
	if ie&1 == 0 {
		goto m
	}
	bl = bk
	goto n
dc:
	cj = ig
	goto dd
de:
	em = ih
	goto df
dg:
	en = b + 110
	goto dh
di:
	eo = G + 6
	goto dj
c3:
	Fn26767(m, ci)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto c4
cQ:
	cn = 0
	goto cR
cS:
	co = 0
	ew = cm
dk:
	bm = Fn26779(m, aq, co, 0, b+104)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if bm == 0 {
		goto dl
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bm)+108))
	ex = iv
dm:
	if bm != 0 {
		goto dn
	}
do:
	ey = ew + ex
	ez = co + 1
	if cn != ez {
		co = ez
		ew = ey
		goto dk
	}
	cp = ey
	goto cT
dl:
	ex = 0
	goto dm
dn:
	Fn26767(m, bm)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto do
cU:
	Fn26767(m, aq)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto cV
cW:
	Fn26767(m, ap)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto cX
cY:
	Fn26767(m, bg)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto cZ
ci:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn25407(m, iD)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto k
cl:
	Fn25407(m, u)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto k
dp:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if bo != 0 {
		goto dq
	}
dr:
	if bn == 0 {
		ay = l0
		az = l1
		aA = l2
		aB = l3
		H = b
		I = l3
		c = f
		U = cT
		V = cU
		W = cV
		aC = ak
		aD = D
		aE = q
		X = cW
		aF = e
		aG = al
		aH = am
		aI = k
		goto j
	}
	Fn26371(m, bn)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	ay = l0
	az = l1
	aA = l2
	aB = l3
	H = b
	I = l3
	c = f
	U = cT
	V = cU
	W = cV
	aC = ak
	aD = D
	aE = q
	X = cW
	aF = e
	aG = al
	aH = am
	aI = k
	goto j
F:
	if 0 < y {
		goto ds
	}
dt:
	Fn25407(m, u)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if 0 < z {
		goto du
	}
dv:
	Fn25407(m, v)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	bG = 0
	cT = bG
	cU = bG
	cV = bG
	cW = bG
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = fb
	goto F
H:
	jQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jQ {
		goto F
	}
	cT = v
	cU = y
	cV = z
	cW = u
	goto E
dw:
	Fn27931(m, u, y, 16, 18010)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	Fn27931(m, v, z, 16, 18010)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if 0 < e9 {
		fb = e9
		goto G
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if 0 < fa {
		fb = fa
		goto G
	}
	goto H
dx:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	e7 = bz + R
	e8 = 10
	if s == 0 {
		bC = e8
		bD = e7
		goto A
	}
	Fn26767(m, s)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	bC = e8
	bD = e7
	goto A
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	e6 = 10
	if w == 0 {
		ax = e6
		y = cS
		z = au
		goto i
	}
	Fn26767(m, w)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	ax = e6
	y = cS
	z = au
	goto i
cn:
	cu = 0
	goto co
cp:
	as = cs
	br = ct
	cv = 0
dy:
	w = Fn26779(m, ar, cv, 0, b+96)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	eD = Fn26782(m, w, 0, b+172, b+96)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if w == 0 {
		goto dz
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(w)))
	r = iQ
dA:
	if bp != 0 {
		goto dB
	}
dC:
	Fn26378(m, bn, r, r, b+184)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	eE = br << 4
	bs = v + eE
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(bs))) = r
	cw = br + 1
	if cc != 0 {
		goto dD
	}
	au = cw
dE:
	cA = Fn26782(m, w, 1, b+172, b+96)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = Fn26875(m, cB, cB, cA, Q, E, b+104)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Q < cC {
		goto dF
	}
	eR = Q
dG:
	bx = Fn25405(m, eR<<1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if bx == 0 {
		cS = as
		goto I
	}
	jk = Fn26875(m, bx, cC, cA, Q, E, b+104)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 0 < jm {
		goto dH
	}
dI:
	by = u + as<<4
	eT = 1
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = eT
	jn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = jn
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(by))) = r
	eU = as + eT
	cD = Fn25405(m, 6)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if cD == 0 {
		cS = eU
		goto I
	}
	cE = r
	cF = cD
	eV = 3
dJ:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(jp)
	eW = 1
	eX = eV - eW
	if eX != 0 {
		cE = cE + eW
		cF = cF + 2
		eV = eX
		goto dJ
	}
	cG = v + au<<4
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cG))) = r
	cH = eU
	cI = au + 1
dK:
	if w != 0 {
		goto dL
	}
dM:
	eY = cv + 1
	if eY != cu {
		as = cH
		br = cI
		cv = eY
		goto dy
	}
	cJ = cH
	cK = cI
	goto cq
dz:
	r = 0
	goto dA
dB:
	iR = Fn26376(m, bn, r)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR != 0 {
		cH = as
		cI = br
		goto dK
	}
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eD
	j = b + 104
	iU = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(iU)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	bt = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if bt == 0 {
		goto dN
	}
	if x < -1 {
		goto o
	}
	if 0&base.B2i32(x == -1) != 0 {
		goto o
	}
	if x == -1 {
		goto dO
	}
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(bt+x<<1))))
	if iW != 0 {
		goto o
	}
	N = x
	bu = 8
J:
	if N <= 1023 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	eF = bu | -32
dQ:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bt
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(eF)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N + 1
K:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	eG = Fn26376(m, i1, j)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if eG == 0 {
		bw = cw
		goto p
	}
	O = eE + (v + 28)
	l = eG
	bv = cw
dR:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	at = base.I32_extend16_s(eH)
	if eH&1 != 0 {
		goto dS
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+108)))
	if eI&1 != 0 {
		P = at
		goto q
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if at < 0 {
		goto dT
	}
	cx = at >> 5
dU:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cy = base.I32_extend16_s(eI)
	if cy < 0 {
		goto dV
	}
	eJ = cy >> 5
dW:
	if cx != eJ {
		P = at
		goto q
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cy&2 != 0 {
		goto dX
	}
	eK = i6
dY:
	i7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if i8&2 != 0 {
		goto dZ
	}
	eL = i7
d0:
	i9 = Fn27942(m, eL, eK, cx<<1)
	a = m.M
	if i9 == 0 {
		bw = bv
		goto p
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	P = ja
q:
	if P&17 != 0 {
		cz = 0
		goto L
	}
	if P&2 != 0 {
		cz = l + 6
		goto L
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cz = jb
L:
	jc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = eM
	*(*int32)(unsafe.Add(a, uint32(O-8))) = cz
	*(*int32)(unsafe.Add(a, uint32(O-12))) = r
	eN = base.I32_extend16_s(P)
	if eN < eM {
		goto d1
	}
	eO = eN >> 5
d2:
	*(*int32)(unsafe.Add(a, uint32(O-4))) = eO
	eP = bv + 1
	jd = *(*int32)(unsafe.Add(a, uint32(cc)))
	eQ = Fn26376(m, jd, l)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if eQ != 0 {
		O = O + 16
		l = eQ
		bv = eP
		goto dR
	}
	bw = eP
p:
	jf = Fn26647(m, j)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	au = bw
	goto dE
dN:
	iV = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(iV)
	goto K
dO:
	if x != -1 {
		N = x
		bu = 8
		goto J
	}
	iY = Fn26892(m, bt)
	a = m.M
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	N = iY
	bu = iZ
	goto J
o:
	iX = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(iX)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	goto K
dP:
	eF = bu&31 | N<<5
	goto dQ
dS:
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+108)))
	if i3&1 == 0 {
		P = at
		goto q
	}
	bw = bv
	goto p
dT:
	cx = i4
	goto dU
dV:
	eJ = i5
	goto dW
dX:
	eK = b + 110
	goto dY
dZ:
	eL = l + 6
	goto d0
d1:
	eO = jc
	goto d2
dF:
	eR = cC
	goto dG
dH:
	if Q <= 0 {
		goto M
	}
	eS = Q << 1
	if eS == 0 {
		goto M
	}
	base.MemoryCopy(m, bx, cA, eS)
M:
	goto dI
dL:
	Fn26767(m, w)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto dM
cr:
	cL = 0
	goto cs
ct:
	R = cJ
	cM = 0
d3:
	s = Fn26779(m, av, cM, 0, b+172)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if s == 0 {
		goto d4
	}
	ju = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = ju
d5:
	if bp != 0 {
		goto d6
	}
d7:
	Fn26378(m, bo, aw, aw, b+176)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if s == 0 {
		goto d8
	}
	jy = *(*int32)(unsafe.Add(a, uint32(s)+108))
	cN = jy
d9:
	if cN <= 0 {
		bB = R
		goto N
	}
	S = u + R<<4
	bz = 0
ea:
	cO = Fn26782(m, s, bz, b+168, b+172)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = Fn26875(m, cP, cP, cO, T, E, b+104)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if T < cQ {
		goto eb
	}
	e0 = T
ec:
	bA = Fn25405(m, e0<<1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if bA == 0 {
		goto dx
	}
	jC = Fn26875(m, bA, cQ, cO, T, E, b+104)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 0 < jE {
		goto ed
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(S+12))) = e2
	jF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = jF
	*(*int32)(unsafe.Add(a, uint32(S+4))) = bA
	cR = bz + e2
	if cN != cR {
		S = S + 16
		bz = cR
		goto ea
	}
	bB = cR + R
N:
	if s != 0 {
		goto ef
	}
eg:
	e3 = cM + 1
	if e3 != cL {
		R = bB
		cM = e3
		goto d3
	}
	e4 = bB
	goto cu
d4:
	aw = 0
	goto d5
d6:
	jv = Fn26376(m, bo, aw)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if jv != 0 {
		bB = R
		goto N
	}
	goto d7
d8:
	cN = 0
	goto d9
eb:
	e0 = cQ
	goto ec
ed:
	if T <= 0 {
		goto O
	}
	e1 = T << 1
	if e1 == 0 {
		goto O
	}
	base.MemoryCopy(m, bA, cO, e1)
O:
	goto ee
ef:
	Fn26767(m, s)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto eg
cv:
	e5 = 0
	goto cw
cx:
	Fn26767(m, ar)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto cy
cz:
	Fn26767(m, bq)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto cA
cB:
	switch ax - 3 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto dp
	case 7:
		goto H
	default:
		goto dw
	}
ds:
	bE = u + 12
	fc = y
eh:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if jR&1 != 0 {
		goto ei
	}
ej:
	fd = fc - 1
	if fd != 0 {
		bE = bE + 16
		fc = fd
		goto eh
	}
	goto dt
ei:
	jS = *(*int32)(unsafe.Add(a, uint32(bE-8)))
	Fn25407(m, jS)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto ej
du:
	bF = v + 12
	fe = z
ek:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if jV&1 != 0 {
		goto el
	}
em:
	ff = fe - 1
	if ff != 0 {
		bF = bF + 16
		fe = ff
		goto ek
	}
	goto dv
el:
	jW = *(*int32)(unsafe.Add(a, uint32(bF-8)))
	Fn25407(m, jW)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto em
dq:
	Fn26371(m, bo)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto dr
cC:
	j2 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	Fn25407(m, j2)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto cD
cE:
	j6 = Fn27948(m, c, fh)
	a = m.M
	if j6 == 0 {
		o = 0
		goto c
	}
	goto cF
B:
	fj = *(*int32)(unsafe.Add(a, _consts[35]))
	if fj == 0 {
		goto en
	}
	j8 = Fn27948(m, c, fj)
	a = m.M
	if j8 == 0 {
		o = 2
		goto c
	}
en:
	fk = *(*int32)(unsafe.Add(a, _consts[36]))
	if fk == 0 {
		goto eo
	}
	j9 = Fn27948(m, c, fk)
	a = m.M
	if j9 == 0 {
		o = 3
		goto c
	}
eo:
	fl = *(*int32)(unsafe.Add(a, _consts[37]))
	if fl == 0 {
		goto ep
	}
	ka = Fn27948(m, c, fl)
	a = m.M
	if ka == 0 {
		o = 4
		goto c
	}
ep:
	fm = *(*int32)(unsafe.Add(a, _consts[38]))
	if fm == 0 {
		goto eq
	}
	kb = Fn27948(m, c, fm)
	a = m.M
	if kb == 0 {
		o = 5
		goto c
	}
eq:
	fn = *(*int32)(unsafe.Add(a, _consts[39]))
	if fn == 0 {
		goto er
	}
	kc = Fn27948(m, c, fn)
	a = m.M
	if kc == 0 {
		o = 6
		goto c
	}
er:
	fo = *(*int32)(unsafe.Add(a, _consts[40]))
	if fo == 0 {
		goto es
	}
	kd = Fn27948(m, c, fo)
	a = m.M
	if kd == 0 {
		o = 7
		goto c
	}
es:
	fp = *(*int32)(unsafe.Add(a, _consts[41]))
	if fp == 0 {
		goto et
	}
	ke = Fn27948(m, c, fp)
	a = m.M
	if ke == 0 {
		o = 8
		goto c
	}
et:
	fq = *(*int32)(unsafe.Add(a, _consts[42]))
	if fq == 0 {
		goto eu
	}
	kf = Fn27948(m, c, fq)
	a = m.M
	if kf == 0 {
		o = 9
		goto c
	}
eu:
	kg = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bI = *(*int32)(unsafe.Add(a, uint32(kg<<2)+uint32(_consts[33])))
	if bI == 0 {
		goto P
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bI)+176))
	fr = kh - 1
	*(*int32)(unsafe.Add(a, uint32(bI)+176)) = fr
	if fr != 0 {
		goto P
	}
	Fn26328(m, bI)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
P:
	g = Fn25405(m, 180)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if g == 0 {
		goto ev
	}
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*int32)(unsafe.Add(a, uint32(fs<<2)+uint32(_consts[33]))) = g
	if (c^g)&3 != 0 {
		goto ew
	}
	if c&3 == 0 {
		J = c
		Y = g
		goto g
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ft)
	if ft == 0 {
		goto d
	}
	fu = 1
	fv = g + fu
	cX = c + fu
	if cX&3 == 0 {
		goto ex
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(fw)
	if fw == 0 {
		goto d
	}
	fx = 2
	fy = g + fx
	cY = c + fx
	if cY&3 == 0 {
		goto ey
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(fz)
	if fz == 0 {
		goto d
	}
	cZ = 3
	fA = g + cZ
	c0 = c + cZ
	if c0&cZ == 0 {
		goto ez
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(fB)
	if fB == 0 {
		goto d
	}
	fC = 4
	J = c + fC
	Y = g + fC
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	fD = -2139062144
	if (16843008-bJ|bJ)&fD != fD {
		c3 = J
		bL = bJ
		bM = Y
		goto Q
	}
	fE = J
	fF = bJ
	c1 = Y
eA:
	*(*int32)(unsafe.Add(a, uint32(c1))) = fF
	fG = 4
	fH = c1 + fG
	c2 = fE + fG
	bK = *(*int32)(unsafe.Add(a, uint32(c2)))
	fI = -2139062144
	if (16843008-bK|bK)&fI == fI {
		fE = c2
		fF = bK
		c1 = fH
		goto eA
	}
	c3 = c2
	bL = bK
	bM = fH
Q:
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bL)
	if bL&255 == 0 {
		goto d
	}
	c4 = c3 + 1
	fJ = bM
eB:
	fK = 1
	fL = fJ + fK
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(fM)
	if fM != 0 {
		c4 = c4 + fK
		fJ = fL
		goto eB
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+172)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = X
	kn = base.I32_rem_u_s((fs+1)&255, int32(10))
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(kn)
	Fn26125(m, 13, 18009)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	fR = g
	goto cK
ev:
	Fn26332(m, X, V)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	Fn26332(m, U, W)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 7
	Z = ay
	aa = az
	ab = aA
	ac = aB
	n = 0
	aJ = H
	aK = I
	aL = c
	p = aC
	d = aD
	ad = aE
	t = aF
	ae = aG
	aM = aH
	af = aI
	goto e
ew:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c3 = c
	bL = km
	bM = g
	goto Q
ex:
	J = cX
	Y = fv
	goto g
ey:
	J = cY
	Y = fy
	goto g
ez:
	J = c0
	Y = fA
	goto g
cG:
	bN = X + 12
	fN = V
eC:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if kp&1 != 0 {
		goto eD
	}
eE:
	fO = fN - 1
	if fO != 0 {
		bN = bN + 16
		fN = fO
		goto eC
	}
	goto cH
eD:
	kq = *(*int32)(unsafe.Add(a, uint32(bN-8)))
	Fn25407(m, kq)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto eE
cI:
	bO = U + 12
	fP = W
eF:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if kt&1 != 0 {
		goto eG
	}
eH:
	fQ = fP - 1
	if fQ != 0 {
		bO = bO + 16
		fP = fQ
		goto eF
	}
	goto cJ
eG:
	ku = *(*int32)(unsafe.Add(a, uint32(bO-8)))
	Fn25407(m, ku)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto eH
aF:
	fV = kC
	goto aG
aH:
	aO = 100
	goto aI
aJ:
	fZ = p + 6
	goto aK
aL:
	bP = kE
	goto aM
aN:
	f1 = aN
	goto aO
aP:
	c6 = f1
	goto aQ
aR:
	f5 = aO
	goto aS
aT:
	c7 = f5
	goto aU
v:
	if c8 < c9 {
		goto w
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gb == -1 {
		goto w
	}
	gc = c8
	gd = fS + gb<<4
	goto aV
aX:
	Fn26328(m, n)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto aY
aZ:
	kM = *(*int32)(unsafe.Add(a, uint32(ag)))
	kN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gi = base.B2i32(kM == kN-kO)
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = gk
	return aW
a3:
	gn = kY
	goto a4
a5:
	kZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = kZ + dj
	goto a6
a7:
	return 1
}
func Fn24302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bZ, iQ, fd, b, iR, fe, ff, d, c, b0, b1, aB, b2, b3, K, bA int32
	var fg, fh, iS, fi, fj, fk, fl, iT, cX, fm, fn, fo, cY, iU, fp, fq int32
	var b4, aC, h, bB, cZ, c0, iV, aD, iW, b5, L, N, aE, fr, fs, aF int32
	var c1, iX, ft, iY, iZ, fu, aG, bC, i0, fv, fw, c2, fx, fy, c3, c4 int32
	var c5, i1, fz, fA, fB, i2, n, O, c6, fC, b6, i, aH, b7, b8, P int32
	var bD, fD, fE, i3, fF, fG, fH, fI, i4, c7, fJ, fK, fL, c8, i5, fM int32
	var fN, b9, aI, j, bE, c9, i6, aJ, i7, ca, Q, R, aK, fO, fP, aL int32
	var da, i8, fQ, i9, ja, fR, aM, bF, jb, fS, fT, db, fU, fV, dc, dd int32
	var de, jc, fW, fX, fY, jd, o, S, df, fZ, cb, B, dg, f0, f1, f2 int32
	var f3, f4, bG, cc, cd, ce, bH, je, dh, aN, jf, f5, di, dj, f6, dk int32
	var f7, T, f8, dl, dm, jg, aO, jh, cf, U, V, aP, f9, ga, aQ, dn int32
	var ji, gb, jj, jk, gc, aR, bI, jl, gd, ge, do, gf, gg, dp, dq, dr int32
	var jm, gh, gi, gj, jn, p, q, ds, gk, dt, gl, du, f, bJ, jo, dv int32
	var aS, jp, gm, dw, dx, gn, dy, gp, W, gq, dz, jq, aT, jr, cg, X int32
	var Y, aU, gr, gs, aV, dA, js, gt, jt, ju, gu, aW, bK, jv, gv, gw int32
	var dB, gx, gy, dC, dD, dE, jw, gz, gA, gB, jx, r, s, dF, gC, dG int32
	var gD, dH, k, dI, gE, gF, gG, gH, gI, ch, ci, cj, ck, cl, jy, Z int32
	var dJ, cm, aX, gJ, jz, dK, gK, dL, dM, dN, aY, dO, dP, jA, aZ, jB int32
	var cn, aa, ab, a0, gL, gM, a1, dQ, jC, gN, jD, jE, gO, a2, bL, jF int32
	var gP, gQ, dR, gR, gS, dS, dT, dU, jG, gT, gU, gV, jH, t, F, co int32
	var bM, ac, cp, gW, dV, gX, gY, dW, bN, bO, cq, G, l, jI, ad, dX int32
	var cr, a3, gZ, jJ, dY, g0, dZ, d0, d1, a4, d2, jK, a5, jL, cs, ae int32
	var af, a6, g1, g2, a7, d3, jM, g3, jN, jO, g4, a8, bP, jP, g5, g6 int32
	var d4, g7, g8, d5, d6, d7, jQ, g9, ha, hb, jR, u, H, ct, bQ, ag int32
	var cu, hc, d8, hd, he, d9, bR, bS, cv, I, C, ea, hf, eb, ec, hg int32
	var hh, hi, a9, jS, ed, ee, ef, cw, cx, cy, cz, cA, jT, ah, eg, cB int32
	var ba, hj, jU, eh, hk, ei, ej, ek, bb, el, em, jV, bc, jW, cC, ai int32
	var aj, bd, hl, hm, be, en, jX, hn, jY, jZ, ho, bf, bT, j0, hp, hq int32
	var eo, hr, hs, ep, eq, er, j1, ht, hu, hv, j2, v, ak, hw, cD, al int32
	var cE, hx, cF, es, hy, hz, hA, hB, hC, et, hD, eu, D, g, j3, am int32
	var ev, cG, bg, hE, j4, ew, hF, ex, ey, ez, bh, eA, j5, bi, j6, cH int32
	var an, ao, bj, hG, hH, bk, eB, j7, hI, j8, j9, hJ, bl, bU, ka, hK int32
	var hL, eC, hM, hN, eD, eE, eF, kb, hO, hP, hQ, kc, w, ap, hR, cI int32
	var aq, cJ, hS, cK, eG, hT, hU, hV, hW, hX, eH, hY, eI, E, x, eJ int32
	var hZ, bV, bW, h0, h1, h2, h3, h4, h5, cL, cM, cN, cO, cP, kd, ar int32
	var eK, cQ, bm, h6, ke, eL, h7, eM, eN, eO, bn, eP, eQ, kf, bo, kg int32
	var cR, as, at, bp, h8, h9, bq, eR, kh, ia, ki, kj, ib, br, bX, kk int32
	var ic, id, eS, ie, ig, eT, eU, eV, kl, ih, ii, ij, km, y, bs, ik int32
	var eW, au, cS, il, im, in, io, ip, eX, iq, eY, av, z, kn, aw, eZ int32
	var cT, bt, ir, ko, e0, is, e1, e2, e3, bu, e4, kp, bv, kq, cU, ax int32
	var ay, bw, it, iu, bx, e5, kr, iv, ks, kt, iw, by, bY, ku, ix, iy int32
	var e6, iz, iA, e7, e8, e9, kv, iB, iC, iD, kw, A, bz, iE, fa, az int32
	var cV, iF, iG, iH, iI, iJ, fb, iK, fc, J, aA, cW, iL, iM, iN, iO int32
	var iP, e int32
	_ = jS
	bZ = 0
	iQ = m.G0
	fd = 16
	b = iQ - fd
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	fe = l2 & 2
	ff = l2 & 65535
	d = int32(uint32(l2) >> (uint(fd) % 32))
	c = l0 + iR<<1
	b0 = bZ
	b1 = bZ
ab:
	if b0 != 0 {
		i = b0
		goto p
	}
bh:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB == b2 {
		goto bi
	}
	b3 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aB))))
	bA = base.I32_extend8_s(K)
	if 0 <= bA {
		goto bj
	}
	if uint32((bA+58)&255) < 252 {
		goto J
	}
	if b2 == b3 {
		goto J
	}
	fi = int32(*(*int8)(unsafe.Add(a, uint32(l3+b3))))
	if -65 < fi {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB + 2
	fj = fi&255 + K<<6 - 12416
	fk = fj << 1
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(l1+fk))))
	if fl != 0 {
		i = fl
		goto p
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(c+fk))))
	b4 = fj
	aC = iT
K:
	if uint32(aC) < 4096 {
		h = aC
		bB = b4
		goto t
	}
	i = aC & 64512
p:
	if b1 != 0 {
		B = b1
		goto q
	}
bk:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == b7 {
		goto bl
	}
	b8 = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l5+aH))))
	bD = base.I32_extend8_s(P)
	if 0 <= bD {
		goto bm
	}
	if uint32((bD+58)&255) < 252 {
		goto L
	}
	if b7 == b8 {
		goto L
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(l5+b8))))
	if -65 < fF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 2
	fG = fF&255 + P<<6 - 12416
	fH = fG << 1
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(l1+fH))))
	if fI != 0 {
		B = fI
		goto q
	}
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+fH))))
	b9 = fG
	aI = i4
M:
	if uint32(aI) < 4096 {
		j = aI
		bE = b9
		goto u
	}
	B = aI & 64512
q:
	if i == B {
		goto bn
	}
	f0 = 65535
	f1 = i & f0
	f2 = B & f0
	if f1 != f2 {
		goto bo
	}
	if i == 2 {
		goto ac
	}
	f4 = 16
	b0 = int32(uint32(i) >> (uint(f4) % 32))
	b1 = int32(uint32(B) >> (uint(f4) % 32))
	goto ab
a:
	m.G0 = b + 16
	return e
bp:
	bG = l2 & 61440
	if bG == 0 {
		goto N
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = cc
	ce = cc
ad:
	if cd != 0 {
		f = cd
		goto l
	}
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	je = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bH == je {
		goto bq
	}
	dh = bH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bH))))
	if 0 <= base.I32_extend8_s(aN) {
		goto br
	}
	if uint32(aN) <= 197 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH + 3
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dh+1))))
	if aN != 226 {
		goto bt
	}
	di = c + f5<<1 + 512
af:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if 4096 <= uint32(dj) {
		f6 = dj
		goto ag
	}
	T = dj
bu:
	f8 = 192
	if uint32(d) < uint32(T) {
		f = f8
		goto l
	}
	dl = b + 4
	dm = b + 12
	if uint32(T-3072) < 4294965248 {
		p = T
		goto b
	}
	if 2048 <= uint32(T) {
		goto bv
	}
	aO = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aN != 0 {
		goto ah
	}
	if 0 <= aO {
		goto ah
	}
	jh = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = jh - 1
	q = 2
ai:
	if uint32(q) <= 65535 {
		goto bw
	}
	gl = q & 65535
	if uint32(gl) <= 4095 {
		goto bx
	}
	f = q&65012704 + 2097184
l:
	if ce != 0 {
		k = ce
		goto m
	}
aj:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bJ == jo {
		goto by
	}
	dv = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l5+bJ))))
	if 0 <= base.I32_extend8_s(aS) {
		goto bz
	}
	if uint32(aS) <= 197 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 3
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dv+1))))
	if aS != 226 {
		goto bB
	}
	dw = c + gm<<1 + 512
ak:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	if 4096 <= uint32(dx) {
		gn = dx
		goto al
	}
	W = dx
bC:
	gq = 192
	if uint32(d) < uint32(W) {
		k = gq
		goto m
	}
	dz = b + 8
	if uint32(W-3072) < 4294965248 {
		r = W
		goto c
	}
	if 2048 <= uint32(W) {
		goto bD
	}
	aT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if aS != 0 {
		goto am
	}
	if 0 <= aT {
		goto am
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = jr - 1
	s = 2
an:
	if uint32(s) <= 65535 {
		goto bE
	}
	gD = s & 65535
	if uint32(gD) <= 4095 {
		goto bF
	}
	k = s&65012704 + 2097184
m:
	if f == k {
		goto bG
	}
	gE = 65535
	gF = f & gE
	gG = k & gE
	if gF != gG {
		goto bH
	}
	if f == 2 {
		goto N
	}
	gH = 16
	cd = int32(uint32(f) >> (uint(gH) % 32))
	ce = int32(uint32(k) >> (uint(gH) % 32))
	goto ad
bI:
	i = b6
	goto p
bi:
	i = 2
	goto p
t:
	if uint32(d) < uint32(h) {
		goto bJ
	}
	cZ = b + 4
	c0 = b + 12
	if uint32(h-3072) < 4294965248 {
		n = h
		goto d
	}
	if 2048 <= uint32(h) {
		goto bK
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c0)))
	if bB != 0 {
		goto ao
	}
	if 0 <= aD {
		goto ao
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = iW - 1
	O = 2
ap:
	if O == 1 {
		goto bL
	}
	c6 = O & 65535
	if 4096 <= uint32(c6) {
		b6 = O & -67044352
		goto aq
	}
	if uint32(d) < uint32(c6) {
		b6 = O & -458760
		goto aq
	}
	if uint32(c6) <= 3071 {
		goto bM
	}
	fC = 0
bN:
	b6 = fC
aq:
	if b6 == 0 {
		goto bh
	}
	goto bI
bj:
	fg = K << 1
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(l1+fg))))
	if fh != 0 {
		i = fh
		goto p
	}
	if fe == 0 {
		goto bO
	}
	if !(uint32((bA-58)&255) <= 245) {
		e = -2
		goto a
	}
bO:
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(c+fg))))
	b4 = K
	aC = iS
	goto K
J:
	cX = 1
	fm = aB + 2
	if base.B2i32(0 <= b2)&base.B2i32(b2 <= fm) != 0 {
		h = cX
		bB = K
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB + 3
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b3))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l3+fm))))
	cY = base.I32_extend8_s(fo)
	if bA != -30 {
		goto ar
	}
	if fn&255 != 128 {
		goto ar
	}
	if !(-65 < cY) {
		iU = int32(*(*uint16)(unsafe.Add(a, uint32(c+fo<<1)+512)))
		b4 = 226
		aC = iU
		goto K
	}
ar:
	if bA != -17 {
		h = cX
		bB = K
		goto t
	}
	if fn&255 != 191 {
		h = cX
		bB = K
		goto t
	}
	fp = 239
	if cY == -66 {
		h = 3
		bB = fp
		goto t
	}
	if cY == -65 {
		goto bP
	}
	fq = 1
bQ:
	b4 = fp
	aC = fq
	goto K
bP:
	fq = 64680
	goto bQ
bJ:
	i = h & 4088
	goto p
d:
	O = n
	goto ap
bK:
	iV = *(*int32)(unsafe.Add(a, uint32(c+h&1023<<1+896)))
	O = iV
	goto ap
ao:
	b5 = h&1023 + 448
	L = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if L == aD {
		c3 = b5
		goto as
	}
	N = L + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3+L))))
	fr = base.I32_extend8_s(aE)
	if 0 <= fr {
		goto bR
	}
	if uint32((fr+58)&255) < 252 {
		goto O
	}
	if N == aD {
		goto O
	}
	fs = int32(*(*int8)(unsafe.Add(a, uint32(l3+N))))
	if -65 < fs {
		goto O
	}
	aG = fs&255 + aE<<6 - 12416
	bC = L + 2
x:
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+b5<<1))))
	fv = b5
	fw = i0
bS:
	c2 = int32(uint32(fw)>>9) + fv
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c+c2<<1))))
	fy = fx & 511
	if fy < aG {
		fv = c2
		fw = fx
		goto bS
	}
	if aG != fy {
		c3 = b5
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bC
	c3 = c2
as:
	c4 = 1
	c5 = c + c3<<(uint(c4)%32)
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	fz = int32(uint32(i1) >> 9)
	if fz == c4 {
		n = c4
		goto d
	}
	fA = 2
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c5+fA))))
	if fz == fA {
		n = fB
		goto d
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(c5+4))))
	n = i2<<16 | fB
	goto d
bR:
	if aE != 0 {
		goto bT
	}
	if 0 <= aD {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = L
	aG = -1
	bC = N
	goto x
O:
	aF = 1
	c1 = L + 2
	if base.B2i32(aD <= c1)&base.B2i32(0 <= aD) != 0 {
		n = aF
		goto d
	}
	switch aE - 226 {
	case 0:
		goto bV
	default:
		n = aF
		goto d
	case 13:
		goto bW
	}
at:
	aG = fu
	bC = L + 3
	goto x
bW:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l3+N))))
	if iY != 191 {
		n = aF
		goto d
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c1))))
	if iZ&254 != 190 {
		n = aF
		goto d
	}
	fu = -1
	goto at
bV:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l3+N))))
	if iX != 128 {
		n = aF
		goto d
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(l3+c1))))
	if -65 < ft {
		n = aF
		goto d
	}
	fu = ft&255 | 256
	goto at
bT:
	aG = aE
	bC = N
	goto x
bU:
	aG = aE
	bC = N
	goto x
bL:
	e = -2
	goto a
bM:
	fC = O
	goto bN
bX:
	B = cb
	goto q
bl:
	B = 2
	goto q
u:
	if uint32(d) < uint32(j) {
		goto bY
	}
	c9 = b + 8
	if uint32(j-3072) < 4294965248 {
		o = j
		goto e
	}
	if 2048 <= uint32(j) {
		goto bZ
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if bE != 0 {
		goto au
	}
	if 0 <= aJ {
		goto au
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = i7 - 1
	S = 2
av:
	if S == 1 {
		goto b0
	}
	df = S & 65535
	if 4096 <= uint32(df) {
		cb = S & -67044352
		goto aw
	}
	if uint32(d) < uint32(df) {
		cb = S & -458760
		goto aw
	}
	if uint32(df) <= 3071 {
		goto b1
	}
	fZ = 0
b2:
	cb = fZ
aw:
	if cb == 0 {
		goto bk
	}
	goto bX
bm:
	fD = P << 1
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(l1+fD))))
	if fE != 0 {
		B = fE
		goto q
	}
	if fe == 0 {
		goto b3
	}
	if !(uint32((bD-58)&255) <= 245) {
		e = -2
		goto a
	}
b3:
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+fD))))
	b9 = P
	aI = i3
	goto M
L:
	c7 = 1
	fJ = aH + 2
	if base.B2i32(0 <= b7)&base.B2i32(b7 <= fJ) != 0 {
		j = c7
		bE = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 3
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l5+b8))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l5+fJ))))
	c8 = base.I32_extend8_s(fL)
	if bD != -30 {
		goto ax
	}
	if fK&255 != 128 {
		goto ax
	}
	if !(-65 < c8) {
		i5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+fL<<1)+512)))
		b9 = 226
		aI = i5
		goto M
	}
ax:
	if bD != -17 {
		j = c7
		bE = P
		goto u
	}
	if fK&255 != 191 {
		j = c7
		bE = P
		goto u
	}
	fM = 239
	if c8 == -66 {
		j = 3
		bE = fM
		goto u
	}
	if c8 == -65 {
		goto b4
	}
	fN = 1
b5:
	b9 = fM
	aI = fN
	goto M
b4:
	fN = 64680
	goto b5
bY:
	B = j & 4088
	goto q
e:
	S = o
	goto av
bZ:
	i6 = *(*int32)(unsafe.Add(a, uint32(c+j&1023<<1+896)))
	S = i6
	goto av
au:
	ca = j&1023 + 448
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q == aJ {
		dc = ca
		goto ay
	}
	R = Q + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l5+Q))))
	fO = base.I32_extend8_s(aK)
	if 0 <= fO {
		goto b6
	}
	if uint32((fO+58)&255) < 252 {
		goto P
	}
	if R == aJ {
		goto P
	}
	fP = int32(*(*int8)(unsafe.Add(a, uint32(l5+R))))
	if -65 < fP {
		goto P
	}
	aM = fP&255 + aK<<6 - 12416
	bF = Q + 2
y:
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(c+ca<<1))))
	fS = ca
	fT = jb
b7:
	db = int32(uint32(fT)>>9) + fS
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c+db<<1))))
	fV = fU & 511
	if fV < aM {
		fS = db
		fT = fU
		goto b7
	}
	if aM != fV {
		dc = ca
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	dc = db
ay:
	dd = 1
	de = c + dc<<(uint(dd)%32)
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	fW = int32(uint32(jc) >> 9)
	if fW == dd {
		o = dd
		goto e
	}
	fX = 2
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(de+fX))))
	if fW == fX {
		o = fY
		goto e
	}
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(de+4))))
	o = jd<<16 | fY
	goto e
b6:
	if aK != 0 {
		goto b8
	}
	if 0 <= aJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = Q
	aM = -1
	bF = R
	goto y
P:
	aL = 1
	da = Q + 2
	if base.B2i32(aJ <= da)&base.B2i32(0 <= aJ) != 0 {
		o = aL
		goto e
	}
	switch aK - 226 {
	case 0:
		goto ca
	default:
		o = aL
		goto e
	case 13:
		goto cb
	}
az:
	aM = fR
	bF = Q + 3
	goto y
cb:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+R))))
	if i9 != 191 {
		o = aL
		goto e
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(l5+da))))
	if ja&254 != 190 {
		o = aL
		goto e
	}
	fR = -1
	goto az
ca:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+R))))
	if i8 != 128 {
		o = aL
		goto e
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(l5+da))))
	if -65 < fQ {
		o = aL
		goto e
	}
	fR = fQ&255 | 256
	goto az
b8:
	aM = aK
	bF = R
	goto y
b9:
	aM = aK
	bF = R
	goto y
b0:
	e = -2
	goto a
b1:
	fZ = S
	goto b2
ac:
	goto bp
bn:
	dg = 0
	if base.B2i32(i == 2) == dg {
		b0 = dg
		b1 = dg
		goto ab
	}
	goto ac
bo:
	if uint32(f1) < uint32(f2) {
		goto cc
	}
	f3 = 1
cd:
	e = f3
	goto a
cc:
	f3 = -1
	goto cd
N:
	if l2&1024 == 0 {
		goto Q
	}
	ch = 0
	ci = ch
	cj = ch
	ck = ch
	cl = ch
aA:
	if ck != 0 {
		G = cj
		l = ck
		goto r
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = cj
	dJ = jy
ce:
	if Z == dJ {
		goto cf
	}
	cm = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l3+Z))))
	if 0 <= base.I32_extend8_s(aX) {
		goto cg
	}
	if uint32(aX) <= 197 {
		goto ch
	}
	dK = Z + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cm+1))))
	if aX != 226 {
		goto ci
	}
	dL = c + gK<<1 + 512
	dM = dK
aB:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if 3071 < uint32(dN) {
		ac = dN
		cp = dM
		gW = dJ
		goto cj
	}
	aY = dN
ck:
	dO = b + 4
	dP = b + 12
	if uint32(aY-3072) < 4294965248 {
		t = aY
		goto f
	}
	if 2048 <= uint32(aY) {
		goto cl
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if aX != 0 {
		goto aC
	}
	if 0 <= aZ {
		goto aC
	}
	jB = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = jB - 1
	F = 2
aD:
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(F) {
		goto cm
	}
	ac = F
	cp = bM
	gW = co
cj:
	if 4096 <= uint32(ac) {
		goto cn
	}
	if uint32(ac) <= uint32(d) {
		goto co
	}
	G = cp
	l = 8
r:
	if cl != 0 {
		I = ci
		C = cl
		goto s
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = ci
	dX = jI
cp:
	if ad == dX {
		goto cq
	}
	cr = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ad))))
	if 0 <= base.I32_extend8_s(a3) {
		goto cr
	}
	if uint32(a3) <= 197 {
		goto cs
	}
	dY = ad + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cr+1))))
	if a3 != 226 {
		goto ct
	}
	dZ = c + g0<<1 + 512
	d0 = dY
aE:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if 3071 < uint32(d1) {
		ag = d1
		cu = d0
		hc = dX
		goto cu
	}
	a4 = d1
cv:
	d2 = b + 8
	if uint32(a4-3072) < 4294965248 {
		u = a4
		goto g
	}
	if 2048 <= uint32(a4) {
		goto cw
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if a3 != 0 {
		goto aF
	}
	if 0 <= a5 {
		goto aF
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = jL - 1
	H = 2
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(H) {
		goto cx
	}
	ag = H
	cu = bQ
	hc = ct
cu:
	if 4096 <= uint32(ag) {
		goto cy
	}
	if uint32(ag) <= uint32(d) {
		goto cz
	}
	I = cu
	C = 8
s:
	if l == C {
		goto cA
	}
	hf = 65535
	eb = l & hf
	ec = C & hf
	if eb != ec {
		goto cB
	}
	if l == 2 {
		goto Q
	}
	hi = 16
	ci = I
	cj = G
	ck = int32(uint32(l) >> (uint(hi) % 32))
	cl = int32(uint32(C) >> (uint(hi) % 32))
	goto aA
cC:
	if uint32(gF) < uint32(gG) {
		goto cD
	}
	gI = 1
cE:
	e = gI
	goto a
bq:
	f = 2
	goto l
ag:
	dk = f6 & 992
	if uint32(dk) < 384 {
		goto cF
	}
	f7 = dk<<16 + 2097344
cG:
	f = f7
	goto l
bt:
	if f5 == 190 {
		T = 3
		goto bu
	}
	f6 = 64680
	goto ag
br:
	di = c + aN<<1
	goto af
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH + 2
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dh))))
	di = c + aN<<7 + jf<<1 - 24832
	goto af
cF:
	f7 = dk + 32
	goto cG
b:
	q = p
	goto ai
bv:
	jg = *(*int32)(unsafe.Add(a, uint32(c+T&1023<<1+896)))
	q = jg
	goto ai
ah:
	cf = T&1023 + 448
	U = *(*int32)(unsafe.Add(a, uint32(dl)))
	if U == aO {
		dp = cf
		goto aH
	}
	V = U + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l3+U))))
	f9 = base.I32_extend8_s(aP)
	if 0 <= f9 {
		goto cH
	}
	if uint32((f9+58)&255) < 252 {
		goto R
	}
	if V == aO {
		goto R
	}
	ga = int32(*(*int8)(unsafe.Add(a, uint32(l3+V))))
	if -65 < ga {
		goto R
	}
	aR = ga&255 + aP<<6 - 12416
	bI = U + 2
z:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(c+cf<<1))))
	gd = cf
	ge = jl
cI:
	do = int32(uint32(ge)>>9) + gd
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c+do<<1))))
	gg = gf & 511
	if gg < aR {
		gd = do
		ge = gf
		goto cI
	}
	if aR != gg {
		dp = cf
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = bI
	dp = do
aH:
	dq = 1
	dr = c + dp<<(uint(dq)%32)
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	gh = int32(uint32(jm) >> 9)
	if gh == dq {
		p = dq
		goto b
	}
	gi = 2
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(dr+gi))))
	if gh == gi {
		p = gj
		goto b
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(dr+4))))
	p = jn<<16 | gj
	goto b
cH:
	if aP != 0 {
		goto cJ
	}
	if 0 <= aO {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = U
	aR = -1
	bI = V
	goto z
R:
	aQ = 1
	dn = U + 2
	if base.B2i32(aO <= dn)&base.B2i32(0 <= aO) != 0 {
		p = aQ
		goto b
	}
	switch aP - 226 {
	case 0:
		goto cL
	default:
		p = aQ
		goto b
	case 13:
		goto cM
	}
aI:
	aR = gc
	bI = U + 3
	goto z
cM:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l3+V))))
	if jj != 191 {
		p = aQ
		goto b
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dn))))
	if jk&254 != 190 {
		p = aQ
		goto b
	}
	gc = -1
	goto aI
cL:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(l3+V))))
	if ji != 128 {
		p = aQ
		goto b
	}
	gb = int32(*(*int8)(unsafe.Add(a, uint32(l3+dn))))
	if -65 < gb {
		p = aQ
		goto b
	}
	gc = gb&255 | 256
	goto aI
cJ:
	aR = aP
	bI = V
	goto z
cK:
	aR = aP
	bI = V
	goto z
bw:
	if 4096 <= uint32(q) {
		goto cN
	}
	if uint32(d) < uint32(q) {
		f = f8
		goto l
	}
	if uint32(q) <= 3071 {
		goto cO
	}
	dt = 0
cP:
	if dt == 0 {
		goto ae
	}
	f = dt
	goto l
cN:
	ds = q & 992
	if uint32(ds) < 384 {
		goto cQ
	}
	gk = ds<<16 + 2097344
cR:
	f = gk
	goto l
cQ:
	gk = ds + 32
	goto cR
cO:
	dt = q
	goto cP
bx:
	if uint32(d) < uint32(gl) {
		goto cS
	}
	du = 0
cT:
	if du == 0 {
		goto ae
	}
	f = du
	goto l
cS:
	du = 12583104
	goto cT
by:
	k = 2
	goto m
al:
	dy = gn & 992
	if uint32(dy) < 384 {
		goto cU
	}
	gp = dy<<16 + 2097344
cV:
	k = gp
	goto m
bB:
	if gm == 190 {
		W = 3
		goto bC
	}
	gn = 64680
	goto al
bz:
	dw = c + aS<<1
	goto ak
bA:
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 2
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dv))))
	dw = c + aS<<7 + jp<<1 - 24832
	goto ak
cU:
	gp = dy + 32
	goto cV
c:
	s = r
	goto an
bD:
	jq = *(*int32)(unsafe.Add(a, uint32(c+W&1023<<1+896)))
	s = jq
	goto an
am:
	cg = W&1023 + 448
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X == aT {
		dC = cg
		goto aJ
	}
	Y = X + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l5+X))))
	gr = base.I32_extend8_s(aU)
	if 0 <= gr {
		goto cW
	}
	if uint32((gr+58)&255) < 252 {
		goto S
	}
	if Y == aT {
		goto S
	}
	gs = int32(*(*int8)(unsafe.Add(a, uint32(l5+Y))))
	if -65 < gs {
		goto S
	}
	aW = gs&255 + aU<<6 - 12416
	bK = X + 2
A:
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(c+cg<<1))))
	gv = cg
	gw = jv
cX:
	dB = int32(uint32(gw)>>9) + gv
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(c+dB<<1))))
	gy = gx & 511
	if gy < aW {
		gv = dB
		gw = gx
		goto cX
	}
	if aW != gy {
		dC = cg
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	dC = dB
aJ:
	dD = 1
	dE = c + dC<<(uint(dD)%32)
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	gz = int32(uint32(jw) >> 9)
	if gz == dD {
		r = dD
		goto c
	}
	gA = 2
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(dE+gA))))
	if gz == gA {
		r = gB
		goto c
	}
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(dE+4))))
	r = jx<<16 | gB
	goto c
cW:
	if aU != 0 {
		goto cY
	}
	if 0 <= aT {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = X
	aW = -1
	bK = Y
	goto A
S:
	aV = 1
	dA = X + 2
	if base.B2i32(aT <= dA)&base.B2i32(0 <= aT) != 0 {
		r = aV
		goto c
	}
	switch aU - 226 {
	case 0:
		goto c0
	default:
		r = aV
		goto c
	case 13:
		goto c1
	}
aK:
	aW = gu
	bK = X + 3
	goto A
c1:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l5+Y))))
	if jt != 191 {
		r = aV
		goto c
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dA))))
	if ju&254 != 190 {
		r = aV
		goto c
	}
	gu = -1
	goto aK
c0:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l5+Y))))
	if js != 128 {
		r = aV
		goto c
	}
	gt = int32(*(*int8)(unsafe.Add(a, uint32(l5+dA))))
	if -65 < gt {
		r = aV
		goto c
	}
	gu = gt&255 | 256
	goto aK
cY:
	aW = aU
	bK = Y
	goto A
cZ:
	aW = aU
	bK = Y
	goto A
bE:
	if 4096 <= uint32(s) {
		goto c2
	}
	if uint32(d) < uint32(s) {
		k = gq
		goto m
	}
	if uint32(s) <= 3071 {
		goto c3
	}
	dG = 0
c4:
	if dG == 0 {
		goto aj
	}
	k = dG
	goto m
c2:
	dF = s & 992
	if uint32(dF) < 384 {
		goto c5
	}
	gC = dF<<16 + 2097344
c6:
	k = gC
	goto m
c5:
	gC = dF + 32
	goto c6
c3:
	dG = s
	goto c4
bF:
	if uint32(d) < uint32(gD) {
		goto c7
	}
	dH = 0
c8:
	if dH == 0 {
		goto aj
	}
	k = dH
	goto m
c7:
	dH = 12583104
	goto c8
bG:
	dI = 0
	if base.B2i32(f == 2) == dI {
		cd = dI
		ce = dI
		goto ad
	}
	goto N
bH:
	if l2&2048 == 0 {
		goto cC
	}
	e = -2
	goto a
cD:
	gI = -1
	goto cE
Q:
	if uint32(ff) < 8192 {
		goto c9
	}
	a9 = l2 & 1536
	jS = base.B2i32(a9 == 512)
	if a9 == 512 {
		goto da
	}
	ed = 32
db:
	if a9 == 512 {
		goto dc
	}
	ee = 458759
dd:
	if a9 == 512 {
		goto de
	}
	ef = 2097184
df:
	cw = 0
	cx = cw
	cy = cw
	cz = cw
	cA = cw
aL:
	if cz != 0 {
		D = cy
		g = cz
		goto n
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = cy
	eg = jT
dg:
	if ah == eg {
		goto dh
	}
	cB = ah + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ah))))
	if 0 <= base.I32_extend8_s(ba) {
		goto di
	}
	if uint32(ba) <= 197 {
		goto dj
	}
	eh = ah + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cB+1))))
	if ba != 226 {
		goto dk
	}
	ei = c + hk<<1 + 512
	ej = eh
aM:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	if 3071 < uint32(ek) {
		al = ek
		cE = ej
		hx = eg
		goto dl
	}
	bb = ek
dm:
	el = b + 4
	em = b + 12
	if uint32(bb-3072) < 4294965248 {
		v = bb
		goto h
	}
	if 2048 <= uint32(bb) {
		goto dn
	}
	bc = *(*int32)(unsafe.Add(a, uint32(em)))
	if ba != 0 {
		goto aN
	}
	if 0 <= bc {
		goto aN
	}
	jW = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = jW - 1
	ak = 2
aO:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(ak) {
		goto do
	}
	al = ak
	cE = cD
	hx = hw
dl:
	if uint32(al) < 4096 {
		goto dp
	}
	cF = al
	es = cE
dq:
	hy = cF & 896
	if a9 == 512 {
		goto dr
	}
	if 383 < uint32(hy) {
		goto ds
	}
	hA = 32
dt:
	D = es
	g = cF&7 | hA
n:
	if cA != 0 {
		E = cx
		x = cA
		goto o
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = cx
	ev = j3
du:
	if am == ev {
		goto dv
	}
	cG = am + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l5+am))))
	if 0 <= base.I32_extend8_s(bg) {
		goto dw
	}
	if uint32(bg) <= 197 {
		goto dx
	}
	ew = am + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cG+1))))
	if bg != 226 {
		goto dy
	}
	ex = c + hF<<1 + 512
	ey = ew
aP:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	if 3071 < uint32(ez) {
		aq = ez
		cJ = ey
		hS = ev
		goto dz
	}
	bh = ez
dA:
	eA = b + 8
	if uint32(bh-3072) < 4294965248 {
		w = bh
		goto i
	}
	if 2048 <= uint32(bh) {
		goto dB
	}
	bi = *(*int32)(unsafe.Add(a, uint32(eA)))
	if bg != 0 {
		goto aQ
	}
	if 0 <= bi {
		goto aQ
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = j6 - 1
	ap = 2
aR:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(ap) {
		goto dC
	}
	aq = ap
	cJ = cI
	hS = hR
dz:
	if uint32(aq) < 4096 {
		goto dD
	}
	cK = aq
	eG = cJ
dE:
	hT = cK & 896
	if a9 == 512 {
		goto dF
	}
	if 383 < uint32(hT) {
		goto dG
	}
	hV = 32
dH:
	E = eG
	x = cK&7 | hV
o:
	if g == x {
		goto dI
	}
	hZ = 65535
	bV = g & hZ
	bW = x & hZ
	if bV != bW {
		goto dJ
	}
	if g == 2 {
		goto aS
	}
	h5 = 16
	cx = E
	cy = D
	cz = int32(uint32(g) >> (uint(h5) % 32))
	cA = int32(uint32(x) >> (uint(h5) % 32))
	goto aL
dK:
	G = bN
	l = bO
	goto r
cf:
	G = Z
	l = 2
	goto r
B:
	if bO == 0 {
		Z = bN
		dJ = cq
		goto ce
	}
	goto dK
T:
	bN = cp
	bO = dW
	cq = gW
	goto B
co:
	if uint32(ac) <= 3071 {
		goto dL
	}
	gY = 0
dM:
	dW = gY
	goto T
cm:
	gX = F & 65535
	if 4096 <= uint32(gX) {
		goto dN
	}
	if uint32(gX) <= uint32(d) {
		bN = bM
		bO = 0
		cq = co
		goto B
	}
	G = bM
	l = 524296
	goto r
ci:
	if gK == 190 {
		aY = 3
		goto ck
	}
	G = dK
	l = 8
	goto r
cg:
	dL = c + aX<<1
	dM = cm
	goto aB
ch:
	gJ = Z + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gJ
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cm))))
	dL = c + aX<<7 + jz<<1 - 24832
	dM = gJ
	goto aB
f:
	F = t
	goto aD
cl:
	jA = *(*int32)(unsafe.Add(a, uint32(c+aY&1023<<1+896)))
	F = jA
	goto aD
aC:
	cn = aY&1023 + 448
	aa = *(*int32)(unsafe.Add(a, uint32(dO)))
	if aa == aZ {
		dS = cn
		goto aT
	}
	ab = aa + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aa))))
	gL = base.I32_extend8_s(a0)
	if 0 <= gL {
		goto dO
	}
	if uint32((gL+58)&255) < 252 {
		goto U
	}
	if ab == aZ {
		goto U
	}
	gM = int32(*(*int8)(unsafe.Add(a, uint32(l3+ab))))
	if -65 < gM {
		goto U
	}
	a2 = gM&255 + a0<<6 - 12416
	bL = aa + 2
C:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(c+cn<<1))))
	gP = cn
	gQ = jF
dP:
	dR = int32(uint32(gQ)>>9) + gP
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c+dR<<1))))
	gS = gR & 511
	if gS < a2 {
		gP = dR
		gQ = gR
		goto dP
	}
	if a2 != gS {
		dS = cn
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = bL
	dS = dR
aT:
	dT = 1
	dU = c + dS<<(uint(dT)%32)
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	gT = int32(uint32(jG) >> 9)
	if gT == dT {
		t = dT
		goto f
	}
	gU = 2
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(dU+gU))))
	if gT == gU {
		t = gV
		goto f
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(dU+4))))
	t = jH<<16 | gV
	goto f
dO:
	if a0 != 0 {
		goto dQ
	}
	if 0 <= aZ {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = aa
	a2 = -1
	bL = ab
	goto C
U:
	a1 = 1
	dQ = aa + 2
	if base.B2i32(aZ <= dQ)&base.B2i32(0 <= aZ) != 0 {
		t = a1
		goto f
	}
	switch a0 - 226 {
	case 0:
		goto dS
	default:
		t = a1
		goto f
	case 13:
		goto dT
	}
aU:
	a2 = gO
	bL = aa + 3
	goto C
dT:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ab))))
	if jD != 191 {
		t = a1
		goto f
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dQ))))
	if jE&254 != 190 {
		t = a1
		goto f
	}
	gO = -1
	goto aU
dS:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ab))))
	if jC != 128 {
		t = a1
		goto f
	}
	gN = int32(*(*int8)(unsafe.Add(a, uint32(l3+dQ))))
	if -65 < gN {
		t = a1
		goto f
	}
	gO = gN&255 | 256
	goto aU
dQ:
	a2 = a0
	bL = ab
	goto C
dR:
	a2 = a0
	bL = ab
	goto C
cn:
	dV = ac & 24
	if bG == 0 {
		dW = dV
		goto T
	}
	if uint32(ac&896) < 384 {
		dW = dV
		goto T
	}
	G = cp
	l = dV | 524288
	goto r
dN:
	if bG != 0 {
		goto dU
	}
	if !(67108863 < uint32(F)) {
		bN = bM
		bO = F & 24
		cq = co
		goto B
	}
dU:
	bN = bM
	bO = F & 1572888
	cq = co
	goto B
dL:
	gY = ac
	goto dM
dV:
	I = bR
	C = bS
	goto s
cq:
	I = ad
	C = 2
	goto s
D:
	if bS == 0 {
		ad = bR
		dX = cv
		goto cp
	}
	goto dV
V:
	bR = cu
	bS = d9
	cv = hc
	goto D
cz:
	if uint32(ag) <= 3071 {
		goto dW
	}
	he = 0
dX:
	d9 = he
	goto V
cx:
	hd = H & 65535
	if 4096 <= uint32(hd) {
		goto dY
	}
	if uint32(hd) <= uint32(d) {
		bR = bQ
		bS = 0
		cv = ct
		goto D
	}
	I = bQ
	C = 524296
	goto s
ct:
	if g0 == 190 {
		a4 = 3
		goto cv
	}
	I = dY
	C = 8
	goto s
cr:
	dZ = c + a3<<1
	d0 = cr
	goto aE
cs:
	gZ = ad + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cr))))
	dZ = c + a3<<7 + jJ<<1 - 24832
	d0 = gZ
	goto aE
g:
	H = u
	goto aG
cw:
	jK = *(*int32)(unsafe.Add(a, uint32(c+a4&1023<<1+896)))
	H = jK
	goto aG
aF:
	cs = a4&1023 + 448
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == a5 {
		d5 = cs
		goto aV
	}
	af = ae + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ae))))
	g1 = base.I32_extend8_s(a6)
	if 0 <= g1 {
		goto dZ
	}
	if uint32((g1+58)&255) < 252 {
		goto W
	}
	if af == a5 {
		goto W
	}
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(l5+af))))
	if -65 < g2 {
		goto W
	}
	a8 = g2&255 + a6<<6 - 12416
	bP = ae + 2
E:
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(c+cs<<1))))
	g5 = cs
	g6 = jP
d0:
	d4 = int32(uint32(g6)>>9) + g5
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d4<<1))))
	g8 = g7 & 511
	if g8 < a8 {
		g5 = d4
		g6 = g7
		goto d0
	}
	if a8 != g8 {
		d5 = cs
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	d5 = d4
aV:
	d6 = 1
	d7 = c + d5<<(uint(d6)%32)
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	g9 = int32(uint32(jQ) >> 9)
	if g9 == d6 {
		u = d6
		goto g
	}
	ha = 2
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(d7+ha))))
	if g9 == ha {
		u = hb
		goto g
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(d7+4))))
	u = jR<<16 | hb
	goto g
dZ:
	if a6 != 0 {
		goto d1
	}
	if 0 <= a5 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = ae
	a8 = -1
	bP = af
	goto E
W:
	a7 = 1
	d3 = ae + 2
	if base.B2i32(a5 <= d3)&base.B2i32(0 <= a5) != 0 {
		u = a7
		goto g
	}
	switch a6 - 226 {
	case 0:
		goto d3
	default:
		u = a7
		goto g
	case 13:
		goto d4
	}
aW:
	a8 = g4
	bP = ae + 3
	goto E
d4:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l5+af))))
	if jN != 191 {
		u = a7
		goto g
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(l5+d3))))
	if jO&254 != 190 {
		u = a7
		goto g
	}
	g4 = -1
	goto aW
d3:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l5+af))))
	if jM != 128 {
		u = a7
		goto g
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(l5+d3))))
	if -65 < g3 {
		u = a7
		goto g
	}
	g4 = g3&255 | 256
	goto aW
d1:
	a8 = a6
	bP = af
	goto E
d2:
	a8 = a6
	bP = af
	goto E
cy:
	d8 = ag & 24
	if bG == 0 {
		d9 = d8
		goto V
	}
	if uint32(ag&896) < 384 {
		d9 = d8
		goto V
	}
	I = cu
	C = d8 | 524288
	goto s
dY:
	if bG != 0 {
		goto d5
	}
	if !(67108863 < uint32(H)) {
		bR = bQ
		bS = H & 24
		cv = ct
		goto D
	}
d5:
	bR = bQ
	bS = H & 1572888
	cv = ct
	goto D
dW:
	he = ag
	goto dX
cA:
	ea = 0
	if base.B2i32(l == 2) == ea {
		ci = I
		cj = G
		ck = ea
		cl = ea
		goto aA
	}
	goto Q
cB:
	if l2&256 == 0 {
		goto d6
	}
	if uint32(eb) < uint32(ec) {
		goto d7
	}
	hh = -1
d8:
	e = hh
	goto a
d6:
	if uint32(eb) < uint32(ec) {
		goto d9
	}
	hg = 1
ea:
	e = hg
	goto a
d9:
	hg = -1
	goto ea
d7:
	hh = 1
	goto d8
c9:
	e = 0
	goto a
da:
	ed = 40
	goto db
dc:
	ee = 2031647
	goto dd
de:
	ef = 2621480
	goto df
eb:
	if uint32(ff) < 12288 {
		goto ec
	}
	cL = 0
	cM = cL
	cN = cL
	cO = cL
	cP = cL
aX:
	if cP != 0 {
		av = cO
		z = cP
		goto v
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = cO
	eK = kd
ed:
	if ar == eK {
		goto ee
	}
	cQ = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ar))))
	if 0 <= base.I32_extend8_s(bm) {
		goto ef
	}
	if uint32(bm) <= 197 {
		goto eg
	}
	eL = ar + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cQ+1))))
	if bm != 226 {
		goto eh
	}
	eM = c + h7<<1 + 512
	eN = eL
aY:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(eM))))
	if 3071 < uint32(eO) {
		au = eO
		cS = eN
		il = eK
		goto ei
	}
	bn = eO
ej:
	eP = b + 4
	eQ = b + 12
	if uint32(bn-3072) < 4294965248 {
		y = bn
		goto j
	}
	if 2048 <= uint32(bn) {
		goto ek
	}
	bo = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if bm != 0 {
		goto aZ
	}
	if 0 <= bo {
		goto aZ
	}
	kg = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kg - 1
	bs = 2
a0:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(bs) {
		goto el
	}
	au = bs
	cS = eW
	il = ik
ei:
	if uint32(au) < 4096 {
		goto em
	}
	im = au
	in = cS
en:
	if 383 < uint32(im&896) {
		goto eo
	}
	io = 64512
ep:
	av = in
	z = io
v:
	if cM != 0 {
		J = cM
		aA = cN
		goto w
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = cN
	eZ = kn
eq:
	if aw == eZ {
		goto er
	}
	cT = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l5+aw))))
	if 0 <= base.I32_extend8_s(bt) {
		goto es
	}
	if uint32(bt) <= 197 {
		goto et
	}
	e0 = aw + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = e0
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cT+1))))
	if bt != 226 {
		goto eu
	}
	e1 = c + is<<1 + 512
	e2 = e0
a1:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	if 3071 < uint32(e3) {
		az = e3
		cV = e2
		iF = eZ
		goto ev
	}
	bu = e3
ew:
	e4 = b + 8
	if uint32(bu-3072) < 4294965248 {
		A = bu
		goto k
	}
	if 2048 <= uint32(bu) {
		goto ex
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if bt != 0 {
		goto a2
	}
	if 0 <= bv {
		goto a2
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = kq - 1
	bz = 2
a3:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(bz) {
		goto ey
	}
	az = bz
	cV = fa
	iF = iE
ev:
	if uint32(az) < 4096 {
		goto ez
	}
	iG = az
	iH = cV
eA:
	if 383 < uint32(iG&896) {
		goto eB
	}
	iI = 64512
eC:
	J = iI
	aA = iH
w:
	if J == z {
		goto eD
	}
	iL = 65535
	iM = z & iL
	iN = J & iL
	if iM != iN {
		goto eE
	}
	if z == 2 {
		goto a4
	}
	iP = 16
	cM = int32(uint32(J) >> (uint(iP) % 32))
	cN = aA
	cO = av
	cP = int32(uint32(z) >> (uint(iP) % 32))
	goto aX
eF:
	D = et
	g = eu
	goto n
dh:
	D = ah
	g = 2
	goto n
a5:
	if eu == 0 {
		ah = et
		eg = hD
		goto dg
	}
	goto eF
eG:
	if uint32(al) <= 3071 {
		goto eH
	}
	hC = 0
eI:
	et = cE
	hD = hx
	eu = hC
	goto a5
do:
	hB = ak & 65535
	if 4096 <= uint32(hB) {
		goto eJ
	}
	if uint32(hB) <= uint32(d) {
		et = cD
		hD = hw
		eu = 0
		goto a5
	}
	D = cD
	g = ak&458759 | ef
	goto n
dp:
	if uint32(al) <= uint32(d) {
		goto eG
	}
	D = cE
	g = al&7 | ed
	goto n
dk:
	if hk == 190 {
		bb = 3
		goto dm
	}
	cF = 64680
	es = eh
	goto dq
di:
	ei = c + ba<<1
	ej = cB
	goto aM
dj:
	hj = ah + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hj
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cB))))
	ei = c + ba<<7 + jU<<1 - 24832
	ej = hj
	goto aM
h:
	ak = v
	goto aO
dn:
	jV = *(*int32)(unsafe.Add(a, uint32(c+bb&1023<<1+896)))
	ak = jV
	goto aO
aN:
	cC = bb&1023 + 448
	ai = *(*int32)(unsafe.Add(a, uint32(el)))
	if ai == bc {
		ep = cC
		goto a6
	}
	aj = ai + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ai))))
	hl = base.I32_extend8_s(bd)
	if 0 <= hl {
		goto eK
	}
	if uint32((hl+58)&255) < 252 {
		goto X
	}
	if aj == bc {
		goto X
	}
	hm = int32(*(*int8)(unsafe.Add(a, uint32(l3+aj))))
	if -65 < hm {
		goto X
	}
	bf = hm&255 + bd<<6 - 12416
	bT = ai + 2
F:
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+cC<<1))))
	hp = cC
	hq = j0
eL:
	eo = int32(uint32(hq)>>9) + hp
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c+eo<<1))))
	hs = hr & 511
	if hs < bf {
		hp = eo
		hq = hr
		goto eL
	}
	if bf != hs {
		ep = cC
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = bT
	ep = eo
a6:
	eq = 1
	er = c + ep<<(uint(eq)%32)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	ht = int32(uint32(j1) >> 9)
	if ht == eq {
		v = eq
		goto h
	}
	hu = 2
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(er+hu))))
	if ht == hu {
		v = hv
		goto h
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(er+4))))
	v = j2<<16 | hv
	goto h
eK:
	if bd != 0 {
		goto eM
	}
	if 0 <= bc {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = ai
	bf = -1
	bT = aj
	goto F
X:
	be = 1
	en = ai + 2
	if base.B2i32(bc <= en)&base.B2i32(0 <= bc) != 0 {
		v = be
		goto h
	}
	switch bd - 226 {
	case 0:
		goto eO
	default:
		v = be
		goto h
	case 13:
		goto eP
	}
a7:
	bf = ho
	bT = ai + 3
	goto F
eP:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if jY != 191 {
		v = be
		goto h
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+en))))
	if jZ&254 != 190 {
		v = be
		goto h
	}
	ho = -1
	goto a7
eO:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if jX != 128 {
		v = be
		goto h
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(l3+en))))
	if -65 < hn {
		v = be
		goto h
	}
	ho = hn&255 | 256
	goto a7
eM:
	bf = bd
	bT = aj
	goto F
eN:
	bf = bd
	bT = aj
	goto F
dr:
	if 383 < uint32(hy) {
		goto eQ
	}
	hz = 32
eR:
	D = es
	g = cF&31 | hz
	goto n
eQ:
	hz = 2621472
	goto eR
ds:
	hA = 2097184
	goto dt
eJ:
	D = cD
	g = ak&ee | 2097184
	goto n
eH:
	hC = al
	goto eI
eS:
	E = eH
	x = eI
	goto o
dv:
	E = am
	x = 2
	goto o
a8:
	if eI == 0 {
		am = eH
		ev = hY
		goto du
	}
	goto eS
eT:
	if uint32(aq) <= 3071 {
		goto eU
	}
	hX = 0
eV:
	eH = cJ
	hY = hS
	eI = hX
	goto a8
dC:
	hW = ap & 65535
	if 4096 <= uint32(hW) {
		goto eW
	}
	if uint32(hW) <= uint32(d) {
		eH = cI
		hY = hR
		eI = 0
		goto a8
	}
	E = cI
	x = ap&458759 | ef
	goto o
dD:
	if uint32(aq) <= uint32(d) {
		goto eT
	}
	E = cJ
	x = aq&7 | ed
	goto o
dy:
	if hF == 190 {
		bh = 3
		goto dA
	}
	cK = 64680
	eG = ew
	goto dE
dw:
	ex = c + bg<<1
	ey = cG
	goto aP
dx:
	hE = am + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = hE
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cG))))
	ex = c + bg<<7 + j4<<1 - 24832
	ey = hE
	goto aP
i:
	ap = w
	goto aR
dB:
	j5 = *(*int32)(unsafe.Add(a, uint32(c+bh&1023<<1+896)))
	ap = j5
	goto aR
aQ:
	cH = bh&1023 + 448
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == bi {
		eD = cH
		goto a9
	}
	ao = an + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l5+an))))
	hG = base.I32_extend8_s(bj)
	if 0 <= hG {
		goto eX
	}
	if uint32((hG+58)&255) < 252 {
		goto Y
	}
	if ao == bi {
		goto Y
	}
	hH = int32(*(*int8)(unsafe.Add(a, uint32(l5+ao))))
	if -65 < hH {
		goto Y
	}
	bl = hH&255 + bj<<6 - 12416
	bU = an + 2
G:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(c+cH<<1))))
	hK = cH
	hL = ka
eY:
	eC = int32(uint32(hL)>>9) + hK
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(c+eC<<1))))
	hN = hM & 511
	if hN < bl {
		hK = eC
		hL = hM
		goto eY
	}
	if bl != hN {
		eD = cH
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	eD = eC
a9:
	eE = 1
	eF = c + eD<<(uint(eE)%32)
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	hO = int32(uint32(kb) >> 9)
	if hO == eE {
		w = eE
		goto i
	}
	hP = 2
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(eF+hP))))
	if hO == hP {
		w = hQ
		goto i
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(eF+4))))
	w = kc<<16 | hQ
	goto i
eX:
	if bj != 0 {
		goto eZ
	}
	if 0 <= bi {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = an
	bl = -1
	bU = ao
	goto G
Y:
	bk = 1
	eB = an + 2
	if base.B2i32(bi <= eB)&base.B2i32(0 <= bi) != 0 {
		w = bk
		goto i
	}
	switch bj - 226 {
	case 0:
		goto e1
	default:
		w = bk
		goto i
	case 13:
		goto e2
	}
ba:
	bl = hJ
	bU = an + 3
	goto G
e2:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ao))))
	if j8 != 191 {
		w = bk
		goto i
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+eB))))
	if j9&254 != 190 {
		w = bk
		goto i
	}
	hJ = -1
	goto ba
e1:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ao))))
	if j7 != 128 {
		w = bk
		goto i
	}
	hI = int32(*(*int8)(unsafe.Add(a, uint32(l5+eB))))
	if -65 < hI {
		w = bk
		goto i
	}
	hJ = hI&255 | 256
	goto ba
eZ:
	bl = bj
	bU = ao
	goto G
e0:
	bl = bj
	bU = ao
	goto G
dF:
	if 383 < uint32(hT) {
		goto e3
	}
	hU = 32
e4:
	E = eG
	x = cK&31 | hU
	goto o
e3:
	hU = 2621472
	goto e4
dG:
	hV = 2097184
	goto dH
eW:
	E = cI
	x = ap&ee | 2097184
	goto o
eU:
	hX = aq
	goto eV
aS:
	goto eb
dI:
	eJ = 0
	if base.B2i32(g == 2) == eJ {
		cx = E
		cy = D
		cz = eJ
		cA = eJ
		goto aL
	}
	goto aS
dJ:
	if l2&1792 == 768 {
		goto e5
	}
	h2 = bW
	h3 = bV
e6:
	if uint32(h3) < uint32(h2) {
		goto e7
	}
	h4 = 1
e8:
	e = h4
	goto a
e5:
	if 3 < uint32(bW) {
		goto e9
	}
	h0 = bW
fa:
	if 3 < uint32(bV) {
		goto fb
	}
	h1 = bV
fc:
	h2 = h0
	h3 = h1
	goto e6
e9:
	h0 = bW ^ 24
	goto fa
fb:
	h1 = bV ^ 24
	goto fc
e7:
	h4 = -1
	goto e8
ec:
	e = 0
	goto a
a4:
	e = 0
	goto a
fd:
	av = eX
	z = eY
	goto v
ee:
	av = ar
	z = 2
	goto v
bb:
	if eY == 0 {
		ar = eX
		eK = iq
		goto ed
	}
	goto fd
fe:
	if 3071 < uint32(au) {
		goto ff
	}
	ip = au
fg:
	eX = cS
	iq = il
	eY = ip
	goto bb
el:
	if uint32(bs&65535) <= uint32(d) {
		eX = eW
		iq = ik
		eY = bs & -458760
		goto bb
	}
	av = eW
	z = -67044352
	goto v
em:
	if uint32(au) <= uint32(d) {
		goto fe
	}
	av = cS
	z = 64512
	goto v
eh:
	if h7 == 190 {
		bn = 3
		goto ej
	}
	im = 64680
	in = eL
	goto en
ef:
	eM = c + bm<<1
	eN = cQ
	goto aY
eg:
	h6 = ar + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h6
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cQ))))
	eM = c + bm<<7 + ke<<1 - 24832
	eN = h6
	goto aY
j:
	bs = y
	goto a0
ek:
	kf = *(*int32)(unsafe.Add(a, uint32(c+bn&1023<<1+896)))
	bs = kf
	goto a0
aZ:
	cR = bn&1023 + 448
	as = *(*int32)(unsafe.Add(a, uint32(eP)))
	if as == bo {
		eT = cR
		goto bc
	}
	at = as + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l3+as))))
	h8 = base.I32_extend8_s(bp)
	if 0 <= h8 {
		goto fh
	}
	if uint32((h8+58)&255) < 252 {
		goto Z
	}
	if at == bo {
		goto Z
	}
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(l3+at))))
	if -65 < h9 {
		goto Z
	}
	br = h9&255 + bp<<6 - 12416
	bX = as + 2
H:
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(c+cR<<1))))
	ic = cR
	id = kk
fi:
	eS = int32(uint32(id)>>9) + ic
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(c+eS<<1))))
	ig = ie & 511
	if ig < br {
		ic = eS
		id = ie
		goto fi
	}
	if br != ig {
		eT = cR
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = bX
	eT = eS
bc:
	eU = 1
	eV = c + eT<<(uint(eU)%32)
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	ih = int32(uint32(kl) >> 9)
	if ih == eU {
		y = eU
		goto j
	}
	ii = 2
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(eV+ii))))
	if ih == ii {
		y = ij
		goto j
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(eV+4))))
	y = km<<16 | ij
	goto j
fh:
	if bp != 0 {
		goto fj
	}
	if 0 <= bo {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = as
	br = -1
	bX = at
	goto H
Z:
	bq = 1
	eR = as + 2
	if base.B2i32(bo <= eR)&base.B2i32(0 <= bo) != 0 {
		y = bq
		goto j
	}
	switch bp - 226 {
	case 0:
		goto fl
	default:
		y = bq
		goto j
	case 13:
		goto fm
	}
bd:
	br = ib
	bX = as + 3
	goto H
fm:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l3+at))))
	if ki != 191 {
		y = bq
		goto j
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(l3+eR))))
	if kj&254 != 190 {
		y = bq
		goto j
	}
	ib = -1
	goto bd
fl:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l3+at))))
	if kh != 128 {
		y = bq
		goto j
	}
	ia = int32(*(*int8)(unsafe.Add(a, uint32(l3+eR))))
	if -65 < ia {
		y = bq
		goto j
	}
	ib = ia&255 | 256
	goto bd
fj:
	br = bp
	bX = at
	goto H
fk:
	br = bp
	bX = at
	goto H
eo:
	io = -67044352
	goto ep
ff:
	ip = au & 4088
	goto fg
fn:
	J = fc
	aA = fb
	goto w
er:
	J = 2
	aA = aw
	goto w
be:
	if fc == 0 {
		aw = fb
		eZ = iK
		goto eq
	}
	goto fn
fo:
	if 3071 < uint32(az) {
		goto fp
	}
	iJ = az
fq:
	fb = cV
	iK = iF
	fc = iJ
	goto be
ey:
	if uint32(bz&65535) <= uint32(d) {
		fb = fa
		iK = iE
		fc = bz & -458760
		goto be
	}
	J = -67044352
	aA = fa
	goto w
ez:
	if uint32(az) <= uint32(d) {
		goto fo
	}
	J = 64512
	aA = cV
	goto w
eu:
	if is == 190 {
		bu = 3
		goto ew
	}
	iG = 64680
	iH = e0
	goto eA
es:
	e1 = c + bt<<1
	e2 = cT
	goto a1
et:
	ir = aw + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ir
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cT))))
	e1 = c + bt<<7 + ko<<1 - 24832
	e2 = ir
	goto a1
k:
	bz = A
	goto a3
ex:
	kp = *(*int32)(unsafe.Add(a, uint32(c+bu&1023<<1+896)))
	bz = kp
	goto a3
a2:
	cU = bu&1023 + 448
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax == bv {
		e7 = cU
		goto bf
	}
	ay = ax + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ax))))
	it = base.I32_extend8_s(bw)
	if 0 <= it {
		goto fr
	}
	if uint32((it+58)&255) < 252 {
		goto aa
	}
	if ay == bv {
		goto aa
	}
	iu = int32(*(*int8)(unsafe.Add(a, uint32(l5+ay))))
	if -65 < iu {
		goto aa
	}
	by = iu&255 + bw<<6 - 12416
	bY = ax + 2
I:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(c+cU<<1))))
	ix = cU
	iy = ku
fs:
	e6 = int32(uint32(iy)>>9) + ix
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(c+e6<<1))))
	iA = iz & 511
	if iA < by {
		ix = e6
		iy = iz
		goto fs
	}
	if by != iA {
		e7 = cU
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	e7 = e6
bf:
	e8 = 1
	e9 = c + e7<<(uint(e8)%32)
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	iB = int32(uint32(kv) >> 9)
	if iB == e8 {
		A = e8
		goto k
	}
	iC = 2
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(e9+iC))))
	if iB == iC {
		A = iD
		goto k
	}
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(e9+4))))
	A = kw<<16 | iD
	goto k
fr:
	if bw != 0 {
		goto ft
	}
	if 0 <= bv {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = ax
	by = -1
	bY = ay
	goto I
aa:
	bx = 1
	e5 = ax + 2
	if base.B2i32(bv <= e5)&base.B2i32(0 <= bv) != 0 {
		A = bx
		goto k
	}
	switch bw - 226 {
	case 0:
		goto fv
	default:
		A = bx
		goto k
	case 13:
		goto fw
	}
bg:
	by = iw
	bY = ax + 3
	goto I
fw:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ay))))
	if ks != 191 {
		A = bx
		goto k
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l5+e5))))
	if kt&254 != 190 {
		A = bx
		goto k
	}
	iw = -1
	goto bg
fv:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ay))))
	if kr != 128 {
		A = bx
		goto k
	}
	iv = int32(*(*int8)(unsafe.Add(a, uint32(l5+e5))))
	if -65 < iv {
		A = bx
		goto k
	}
	iw = iv&255 | 256
	goto bg
ft:
	by = bw
	bY = ay
	goto I
fu:
	by = bw
	bY = ay
	goto I
eB:
	iI = -67044352
	goto eC
fp:
	iJ = az & 4088
	goto fq
eD:
	cW = 0
	if base.B2i32(z == 2) == cW {
		cM = cW
		cN = aA
		cO = av
		cP = cW
		goto aX
	}
	e = cW
	goto a
eE:
	if uint32(iM) < uint32(iN) {
		goto fx
	}
	iO = 1
fy:
	e = iO
	goto a
fx:
	iO = -1
	goto fy
	goto a4
}
func Fn27433(m *base.Module, l0 int32) {
	a := m.M
	var bI, ah, ai, aj, O, p, ak, X, al, o, am, Y, an, P, ao, ap int32
	var aq, ar, Z, aa, as, at, au, av, aw, ax, ay, az, ab, ac, aA, aB int32
	var aC int32
	var q, f, bJ, bK, l, ad, aD, c, aE, b, r, bL, s, d, t, g int64
	var bM, n, bN, u, v, h, bO, bP, w, i, bQ, Q, x, j, bR, bS int64
	var G, y, k, aF, aG, e, bT, bU, aH, aI, aJ, aK, aL, aM, bV, bW int64
	var H, aN, aO, aP, aQ, z, bX, bY, aR, aS, aT, aU, A, aV, aW, aX int64
	var aY, bZ, b0, aZ, a0, a1, a2, B, C, a3, a4, a5, a6, b1, b2, b3 int64
	var a7, a8, D, a9, ba, bb, bc, bd, be, E, b4, b5, b6, bf, bg, bh int64
	var bi, b7, b8, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, ae, F, R, b9, I, by, ca, cb, bz, af, cc, S, cd, bA int64
	var bB, ce, J, bC, cf, cg, bD, bE, ch, K, ci, bF, cj, bG, ck, T int64
	var cl, cm, L, cn, co, cp, U, cq, cr, V, cs, ct, N, cu, cv, cw int64
	var W, cx, cy, bH, ag, cz, cA, cB, cC int64
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ah = 3
	q = base.I64_extend_i32_u(int32(uint32(bI) >> (uint(ah) % 32)))
	f = -683901
	bJ = int64(*(*uint16)(unsafe.Add(a, uint32(l0+42))))
	ai = l0 + 44
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	l = 16
	ad = 2031616
	aD = q*f + (bJ | bK<<(uint(l)%64)&ad)
	c = -1048576
	aE = aD - c
	b = 21
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	O = 5
	p = 2097151
	r = aE>>(uint(b)%64) + base.I64_extend_i32_u(int32(uint32(aj)>>(uint(O)%32))&p)
	ak = l0 + 49
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	s = 7
	d = 2097151
	t = int64(uint64(bL)>>(uint(s)%64)) & d
	g = -997805
	X = l0 + 23
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	o = 24
	am = l0 + 27
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	n = 8
	Y = l0 + 28
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	u = 2
	an = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	P = 4
	v = base.I64_extend_i32_u(int32(uint32(an)>>(uint(P)%32)) & p)
	h = 654183
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	w = int64(uint64(base.I64_extend_i32_u(int32(uint32(aj)>>(uint(o)%32)))|bO<<(uint(n)%64)|bP<<(uint(l)%64))>>(uint(u)%64)) & d
	i = 136657
	ao = l0 + 57
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(ao))))
	Q = 6
	x = int64(uint64(bQ)>>(uint(Q)%64)) & d
	j = 666643
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(ao))))
	G = 1
	y = int64(uint64(base.I64_extend_i32_u(int32(uint32(an)>>(uint(o)%32)))|bR<<(uint(n)%64)|bS<<(uint(l)%64))>>(uint(G)%64)) & d
	k = 470296
	aF = t*g + int64(uint64(base.I64_extend_i32_u(int32(uint32(al)>>(uint(o)%32)))|bM<<(uint(n)%64)|bN<<(uint(l)%64))>>(uint(u)%64))&d + v*h + w*i + x*j + y*k
	aG = aF - c
	e = -2097152
	ap = l0 + 21
	bT = int64(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(X))))
	aH = t*k + (bT | bU<<(uint(l)%64)&ad) + v*j + w*h
	aI = aH - c
	aJ = base.I64_extend_i32_u(int32(uint32(al)>>(uint(O)%32))&p) + t*h + v*k + w*g + y*j + int64(uint64(aI)>>(uint(b)%64))
	aK = aJ - c
	aL = r*f + aF - aG&e + aK>>(uint(b)%64)
	aM = aL - c
	aq = l0 + 36
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(l0+40))))
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(l0+41))))
	H = 3
	Z = 6
	aN = base.I64_extend_i32_u(int32(uint32(ar)>>(uint(Z)%32))&p) + q*g + x*i + y*f
	aO = aN - c
	aP = q*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(ar)>>(uint(o)%32)))|bV<<(uint(n)%64)|bW<<(uint(l)%64))>>(uint(H)%64)) + x*f + aO>>(uint(b)%64)
	aQ = aP - c
	z = aD - aE&e + aQ>>(uint(b)%64)
	aa = l0 + 15
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	at = l0 + 19
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = l0 + 20
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	aR = base.I64_extend_i32_u(int32(uint32(as)>>(uint(Z)%32))&p) + w*j
	aS = aR - c
	aT = t*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(as)>>(uint(o)%32)))|bX<<(uint(n)%64)|bY<<(uint(l)%64))>>(uint(H)%64)) + w*k + int64(uint64(aS)>>(uint(b)%64))
	aU = aT - c
	A = aP - aQ&e
	aV = aH - aI&17592183947264 + int64(uint64(aU)>>(uint(b)%64)) + r*g + z*i + A*f
	aW = aV - c
	aX = aJ + r*i - aK&e + z*f + aW>>(uint(b)%64)
	aY = aX - c
	av = l0 + 31
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(aq))))
	aZ = base.I64_extend_i32_u(int32(uint32(aw)>>(uint(P)%32))&p) + t*f + v*i + q*k + x*h + y*g
	a0 = aZ - c
	a1 = v*f + int64(uint64(base.I64_extend_i32_u(int32(uint32(aw)>>(uint(o)%32)))|bZ<<(uint(n)%64)|b0<<(uint(l)%64))>>(uint(G)%64))&d + q*h + x*g + y*i + a0>>(uint(b)%64)
	a2 = a1 - c
	B = aN - aO&e + a2>>(uint(b)%64)
	C = a1 - a2&e
	a3 = aR - aS&8796090925056 + r*k + z*h + A*g + B*i + C*f
	a4 = a3 - c
	a5 = aT - aU&9223372036852678656 + r*h + z*g + A*i + B*f + a4>>(uint(b)%64)
	a6 = a5 - c
	ax = l0 + 10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = l0 + 14
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(az))))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	a7 = t*i + int64(uint64(b3)>>(uint(s)%64))&d + v*g + w*f + q*j + x*k + y*h + aG>>(uint(b)%64)
	a8 = a7 - c
	D = aZ - a0&e + a8>>(uint(b)%64)
	a9 = base.I64_extend_i32_u(int32(uint32(ay)>>(uint(P)%32))&p) + z*j + A*k + B*h + C*g + D*i
	ba = a9 - c
	bb = r*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ay)>>(uint(o)%32)))|b1<<(uint(n)%64)|b2<<(uint(l)%64))>>(uint(G)%64))&d + z*k + A*h + B*g + C*i + D*f + ba>>(uint(b)%64)
	bc = bb - c
	bd = a7 - a8&e + aM>>(uint(b)%64)
	be = bd - c
	E = be >> (uint(b) % 64)
	ab = l0 + 7
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	ac = l0 + 2
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	aB = l0 + Z
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(aB))))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bf = B*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(aA)>>(uint(o)%32)))|b5<<(uint(n)%64)|b6<<(uint(l)%64))>>(uint(u)%64))&d + C*k + D*h
	bg = bf - c
	bh = A*j + int64(uint64(b4)>>(uint(s)%64))&d + B*k + C*h + D*g + bg>>(uint(b)%64)
	bi = bh - c
	b7 = int64(*(*uint16)(unsafe.Add(a, uint32(l0))))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bj = D*j + (b7 | b8<<(uint(l)%64)&ad)
	bk = bj - c
	bl = base.I64_extend_i32_u(int32(uint32(aA)>>(uint(O)%32))&p) + C*j + D*k + bk>>(uint(b)%64)
	bm = bl - c
	bn = bj - bk&e + E*j
	bo = E*k + bl - bm&e + bn>>(uint(b)%64)
	bp = E*h + bf - bg&e + bm>>(uint(b)%64) + bo>>(uint(b)%64)
	bq = bh + E*g - bi&e + bp>>(uint(b)%64)
	br = E*i + a9 - ba&e + bi>>(uint(b)%64) + bq>>(uint(b)%64)
	bs = bb + E*f - bc&e + br>>(uint(b)%64)
	bt = a3 - a4&e + bc>>(uint(b)%64) + bs>>(uint(b)%64)
	bu = a5 - a6&e + bt>>(uint(b)%64)
	bv = aV - aW&e + a6>>(uint(b)%64) + bu>>(uint(b)%64)
	bw = aX - aY&e + bv>>(uint(b)%64)
	bx = aL - aM&e + aY>>(uint(b)%64) + bw>>(uint(b)%64)
	ae = bx>>(uint(b)%64) + (bd - be&e)
	F = ae >> (uint(b) % 64)
	R = F*j + bn&d
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	aC = 1
	b9 = int64(uint64(R) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+aC))) = uint8(b9)
	I = F*k + bo&d + R>>(uint(b)%64)
	by = 11
	ca = int64(uint64(I) >> (uint(by) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+P))) = uint8(ca)
	cb = int64(uint64(I) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+ah))) = uint8(cb)
	bz = 31
	af = 5
	cc = int64(uint64(R)>>(uint(l)%64))&bz | I<<(uint(af)%64)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cc)
	S = F*h + bp&d + I>>(uint(b)%64)
	cd = int64(uint64(S) >> (uint(Q) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cd)
	bA = 1572864
	bB = 19
	ce = S<<(uint(u)%64) | int64(uint64(I&bA)>>(uint(bB)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0+O))) = uint8(ce)
	J = F*g + bq&d + S>>(uint(b)%64)
	bC = 9
	cf = int64(uint64(J) >> (uint(bC) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+9))) = uint8(cf)
	cg = int64(uint64(J) >> (uint(G) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+8))) = uint8(cg)
	bD = 2080768
	bE = 14
	ch = J<<(uint(s)%64) | int64(uint64(S&bD)>>(uint(bE)%64))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ch)
	K = F*i + br&d + J>>(uint(b)%64)
	ci = int64(uint64(K) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0+12))) = uint8(ci)
	bF = 4
	cj = int64(uint64(K) >> (uint(bF) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(cj)
	bG = 17
	ck = K<<(uint(bF)%64) | int64(uint64(J&1966080)>>(uint(bG)%64))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ck)
	T = F*f + bs&d + K>>(uint(b)%64)
	cl = int64(uint64(T) >> (uint(s) % 64))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(cl)
	cm = T<<(uint(G)%64) | int64(uint64(K&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0+13))) = uint8(cm)
	L = bt&d + T>>(uint(b)%64)
	cn = int64(uint64(L) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(l0+17))) = uint8(cn)
	co = int64(uint64(L) >> (uint(u) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(co)
	cp = L<<(uint(Q)%64) | int64(uint64(T&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cp)
	U = bu&d + L>>(uint(b)%64)
	cq = int64(uint64(U) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cq)
	cr = int64(uint64(U) >> (uint(af) % 64))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cr)
	V = bv&d + U>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(V)
	cs = U<<(uint(H)%64) | int64(uint64(L&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(l0+18))) = uint8(cs)
	ct = int64(uint64(V) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+22))) = uint8(ct)
	N = bw&d + V>>(uint(b)%64)
	cu = int64(uint64(N) >> (uint(by) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+25))) = uint8(cu)
	cv = int64(uint64(N) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+o))) = uint8(cv)
	cw = int64(uint64(V)>>(uint(l)%64))&bz | N<<(uint(af)%64)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cw)
	W = bx&d + N>>(uint(b)%64)
	cx = int64(uint64(W) >> (uint(Q) % 64))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cx)
	cy = W<<(uint(u)%64) | int64(uint64(N&bA)>>(uint(bB)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0+26))) = uint8(cy)
	bH = W >> (uint(b) % 64)
	ag = bH + ae&d
	cz = int64(uint64(ag) >> (uint(bG) % 64))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cz)
	cA = int64(uint64(ag) >> (uint(bC) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+30))) = uint8(cA)
	cB = ag<<(uint(s)%64) | int64(uint64(W&bD)>>(uint(bE)%64))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cB)
	cC = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bH)+base.I32_wrap_i64(ae)) >> (uint(aC) % 32)))
	*(*uint8)(unsafe.Add(a, uint32(l0+29))) = uint8(cC)
	return
}
