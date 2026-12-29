//go:build !arm64 && !amd64

package p62

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p61"
	"unsafe"
)

func Fn469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b7, b, b8, b9, ca, cb, cc, cd, Z, aF, aG, ce, aH, aI, cf int32
	var aa, aJ, cg, ab, ch, ci, cj, aK, ck, c, cl, cm, aL, cn, d, q int32
	var co, cp, aM, cq, cr, j, cs, ct, cu, cv, cw, aN, cx, cy, cz, cA int32
	var aO, cB, k, cC, cD, aP, cE, cF, cG, cH, aQ, f, cI, ac, aR, cJ int32
	var l, aS, aT, cK, cL, E, aU, cM, aV, ad, cN, cO, ae, aW, cP, F int32
	var aX, cQ, cR, cS, cT, aY, aZ, cU, cV, cW, a0, cX, cY, a1, w, G int32
	var cZ, c0, c1, t, af, a2, ag, c2, a3, H, c3, x, a4, a5, c4, a6 int32
	var I, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, a7, a8, a9 int32
	var ba, bb, dh, di, bc, dj, bd, dk, dl, be, dm, dn, do, ah, bf, dp int32
	var bg, n, bh, dq, dr, J, bi, ds, bj, dt, bk, ai, du, dv, y, dw int32
	var dx, bl, dy, e, dz, dA, dB, dC, dD, bm, aj, dE, bn, dF, bo, dG int32
	var bp, dH, dI, bq, dJ, br, z, K, dK, dL, dM, r, dN, dO, dP, dQ int32
	var dR, dS, bs, dT, ak, dU, dV, bt, dW, dX, L, al, dY, dZ, d0, d1 int32
	var am, d2, d3, d4, d5, d6, an, bu, bv, ao, d7, d8, bw, d9, bx, N int32
	var ea, eb, ec, by, ed, u, o, ap, bz, aq, ee, ar, bA, bB, as, ef int32
	var g, eg, eh, at, bC, au, bD, O, ei, ej, bE, ek, av, bF, aw, P int32
	var el, em, Q, ax, bG, ay, en, bH, bI, eo, i, ep, bJ, eq, bK, er int32
	var es, bL, et, bM, h, eu, ev, bN, ew, ex, bO, bP, ey, ez, bQ, eA int32
	var R, S, eB, az, eC, bR, bS, bT, bU, eD, T, U, V, eE, eF, bV int32
	var eG, eH, eI, eJ, aA, eK, eL, A, eM, eN, eO, eP, eQ, eR, eS, bW int32
	var eT, eU, bX, eV, p, eW, eX, aB, B, W, eY, eZ, e0, X, e1, e2 int32
	var bY, e3, bZ, e4, e5, e6, e7, e8, e9, aC, fa, fb, fc, fd, fe, b0 int32
	var ff, aD, fg, fh, fi, fj, b1, fk, fl, C, fm, fn, fo, fp, b2, fq int32
	var b3, b4, fr, v, b5, fs, Y, ft, fu, b6, fv, aE, fw, fx int32
	var s, fy, fz int64
	_, _, _, _, _ = ch, cv, cy, fb, fi
	D = 0
	b7 = m.G0
	b = b7 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	b9 = Fn9565(m, b8, 9291153, b+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != -1 {
		goto E
	}
F:
	m.G0 = b + 160
	return
a:
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cc = Fn518(m, b+96, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aF == 10 {
		goto G
	}
	aH = Z
	aI = aF
H:
	if aI&255 == 1 {
		goto I
	}
	aa = 0
	aJ = Fn531(m, aH, aa, aa, aa, 2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	ab = aJ
J:
	if ab != 0 {
		goto p
	}
	ch = Fn534(m, b+96)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cj != 0 {
		goto p
	}
	aK = 0
	Fn8929(m, aK, 2, 8409154, aK)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
d:
	Fn519(m, b+96)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto F
G:
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	aH = aG + 8
	aI = ce
	goto H
I:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ab = cf
	goto J
p:
	c = Fn14198(m, 23567340)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if c != 0 {
		goto K
	}
	b2 = Fn15016(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if b2 == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b3 == 0 {
		goto L
	}
	v = b3
M:
	b5 = b2
N:
	fs = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Y = base.I32_rem_s(fs+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = Y
	ft = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if ft == Y {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(v+Y<<2))) = b5
	b6 = Fn15016(m)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if b6 != 0 {
		b5 = b6
		goto N
	}
	goto d
j:
	Fn17088(m, aE)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto d
K:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cn = m.G0
	d = cn - 288
	m.G0 = d
	q = b + 96
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aM = Fn14691(m, co, cp, 8825409)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aM == 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = Fn14690(m, cr, aM)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = Fn15030(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aN = Fn14691(m, cu, ct, 8542692)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn15031(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if aN != 0 {
		goto Q
	}
	k = D
R:
	if c == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = Fn14099(m, cF, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aQ = cG
T:
	if aQ == 0 {
		goto e
	}
	f = Fn14198(m, 23566888)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cm)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if aR == 0 {
		goto U
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	l = cJ
	aS = D
	aT = aR
V:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if cK&4 != 0 {
		goto W
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	E = cL
	aU = l + 24
X:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if cM == 0 {
		goto f
	}
	if E == 0 {
		goto f
	}
	aV = E + 16
	ad = Fn16145(m, aV)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if ad != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	Fn8929(m, 0, 2, 8827734, d - -64)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
f:
	a0 = aT - 1
	if a0 != 0 {
		l = aU
		aS = E
		aT = a0
		goto V
	}
U:
	if j == 0 {
		goto Z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = cY
aa:
	if 0 < a1 {
		goto ab
	}
ac:
	if c != 0 {
		goto ad
	}
	be = 0
ae:
	if be != 0 {
		goto af
	}
	Fn446(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
q:
	Fn17054(m, f)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
b:
	u = -1
g:
	m.G0 = d + 288
	if u != 0 {
		aE = c
		goto j
	}
	o = b + 48
	ap = 0
	if o != 0 {
		goto ag
	}
ah:
	aq = b + 48
	ee = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq != 0 {
		goto ai
	}
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bB = b + 48
	as = 0
	ef = m.G0
	g = ef - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	if c == as {
		goto ak
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if bC == 0 {
		aw = as
		P = at
		goto s
	}
	au = at
	bD = bC
al:
	O = Fn16939(m, c, bD)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if O == 0 {
		goto am
	}
	ej = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = ej
an:
	if 0 < bE {
		aw = O
		P = au
		goto s
	}
	Fn16515(m, O)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	av = au + 4
	bF = *(*int32)(unsafe.Add(a, uint32(av)))
	if bF != 0 {
		au = av
		bD = bF
		goto al
	}
	aw = 0
	P = av
s:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	el = Fn16602(m, bA, bB, ar, g+8)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto ao
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ax
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if bG == ax {
		goto ap
	}
	bH = bG
	bI = P
aq:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = Fn16880(m, eo, bH, -1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if Q == 0 {
		bK = ax
		goto t
	}
	bJ = Fn14188(m, Q, g+12, 23566764)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if 0 < bJ {
		bK = bJ
		goto t
	}
	A = 0
h:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn16527(m, eM, 9081)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	m.G0 = g + 16
	if A != 0 {
		goto r
	}
	Fn446(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	Fn8929(m, 0, 2, 8566214, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aE = c
	goto j
af:
	Fn17054(m, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if aL == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aL)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if bf != 0 {
		goto ar
	}
as:
	if k == 0 {
		goto at
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	br = dJ
au:
	if br <= 0 {
		goto k
	}
	z = 0
av:
	K = 0
	if k == K {
		r = K
		goto l
	}
	if z < 0 {
		r = K
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if dK <= z {
		r = K
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+z<<2)))
	r = dM
l:
	dN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dO = Fn16145(m, dN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dR = Fn16880(m, dQ, dO, -1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if 0 <= dR {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = 0
	if c == ak {
		goto aw
	}
	dX = m.G0
	L = dX - 16
	m.G0 = L
	al = Fn16138(m, bs, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if al == 0 {
		goto ax
	}
	am = Fn16884(m, al, 4096, dT, -1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn14113(m, al)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if am == 0 {
		an = ak
		goto v
	}
	d4 = Fn16883(m, c+24, am)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn17033(m, am)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	an = d4
v:
	m.G0 = L + 16
	bu = 0
	if an == bu {
		ao = bu
		goto w
	}
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	ao = bv
w:
	if ao != 0 {
		goto u
	}
	Fn446(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = fy
	Fn8929(m, 0, 2, 9240698, d)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
e:
	Fn446(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = Fn14690(m, cA, aN)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aO == 0 {
		goto e
	}
	k = aO
	goto R
S:
	Fn15026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15027(m, 8977904, 21, 8669103)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aP = 0
	Fn15028(m, 11, 524550, aP, aP)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aQ = 0
	goto T
W:
	E = aS
	aU = l + 16
	goto X
Y:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if cO == 7 {
		goto ay
	}
	cU = Fn529(m, l, f, ad)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != -1 {
		goto f
	}
	goto q
ay:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if aW == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	F = cP
	aX = aW
az:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if cR != 0 {
		goto aA
	}
aB:
	if cQ&4 != 0 {
		goto aC
	}
	aY = 24
aD:
	aZ = aX - 1
	if aZ != 0 {
		F = F + aY
		aX = aZ
		goto az
	}
	goto f
aA:
	cS = Fn529(m, F, f, ad)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == -1 {
		goto q
	}
	goto aB
aC:
	aY = 16
	goto aD
Z:
	a1 = -1
	goto aa
ab:
	w = 0
aE:
	G = 0
	if j == G {
		t = G
		goto m
	}
	if w < 0 {
		t = G
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cZ <= w {
		t = G
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+w<<2)))
	t = c1
m:
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = Fn28022(m, af)
	a = m.M
	if uint32(a2) < 9 {
		goto i
	}
	ag = a2 - 8
	c2 = Fn28015(m, 8472398, af+ag)
	a = m.M
	if c2 != 0 {
		goto i
	}
	a3 = 200
	if uint32(a3) <= uint32(ag) {
		goto aF
	}
	H = ag
aG:
	if H != 0 {
		goto aH
	}
aI:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d+80+H))) = uint8(c3)
	x = d + 80 | 1
aJ:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	a5 = a4 - 44
	if 14 < uint32(a5) {
		goto x
	}
	if int32(1)<<(uint(a5)%32)&16389 == 0 {
		goto x
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if c4 != 0 {
		goto aK
	}
	a6 = d + 80
aL:
	I = a6
aM:
	c5 = Fn16145(m, I)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn17020(m, f, c5, -1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if 0 <= c7 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	da = Fn17023(m, f, I, 4096, c9, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto aN
	}
	if f == 0 {
		goto aO
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = Fn16528(m, dg)
	a = m.M
	a8 = 0
	if a8 < a7 {
		goto aP
	}
	a9 = a8
aQ:
	ba = a9
aR:
	if ba != 0 {
		goto i
	}
	bb = 0
	Fn8929(m, bb, 2, 8833310, bb)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn17054(m, f)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
i:
	bc = w + 1
	if j == 0 {
		goto aS
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = dj
aT:
	if bc < bd {
		w = bc
		goto aE
	}
	goto ac
aF:
	H = a3
	goto aG
aH:
	base.MemoryCopy(m, d+80, af, H)
	goto aI
aU:
	I = d + 80
	goto aM
x:
	if a4 != 0 {
		goto aV
	}
	goto aU
aK:
	a6 = x
	goto aL
aV:
	x = x + 1
	goto aJ
aN:
	Fn446(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = I
	Fn8929(m, 0, 2, 9241217, d+48)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn17054(m, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
aO:
	ba = 0
	goto aR
aP:
	a9 = a7
	goto aQ
aS:
	bd = -1
	goto aT
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	dk = Fn17056(m, c+16, f)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	be = dk
	goto ae
k:
	N = 0
	ea = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if c == N {
		by = N
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	eb = Fn17071(m, c+20, ea)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	by = eb
aW:
	if by != 0 {
		u = N
		goto g
	}
	Fn446(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	u = N
	goto g
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bg = 0
	n = dp
	bh = bf
aX:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if dq&4 != 0 {
		goto aY
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = dr
	bi = n + 24
aZ:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ds == 0 {
		goto c
	}
	if J == 0 {
		goto a0
	}
	bk = J + 16
	ai = Fn16145(m, bk)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if ai != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	Fn8929(m, 0, 2, 8827352, d+16)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
c:
	bq = bh - 1
	if bq != 0 {
		bg = J
		n = bi
		bh = bq
		goto aX
	}
	goto as
aY:
	J = bg
	bi = n + 16
	goto aZ
a0:
	bj = 0
	Fn8929(m, bj, 2, 8902375, bj)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
a1:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dv == 6 {
		goto a2
	}
	bl = Fn11650(m, n)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if bl == 0 {
		goto b
	}
	e = bl
y:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dA = Fn16940(m, c, ai, 4096, e+16, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		goto a3
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bo&64 != 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = dG - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto c
	}
	if bo&128 != 0 {
		goto a4
	}
	Fn9443(m, e)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto c
a2:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if dw&64 != 0 {
		e = y
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dx + 1
	e = y
	goto y
a3:
	Fn446(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e + 16
	Fn8929(m, 0, 2, 9241252, d+32)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bm&64 != 0 {
		goto b
	}
	aj = -1
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = dE - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		u = aj
		goto g
	}
	if bm&128 != 0 {
		goto a5
	}
	Fn9443(m, e)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	u = aj
	goto g
a5:
	Fn28045(m, e)
	a = m.M
	u = aj
	goto g
a4:
	Fn28045(m, e)
	a = m.M
	goto c
at:
	br = -1
	goto au
u:
	bw = z + 1
	if k == 0 {
		goto a6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = d9
a7:
	if bw < bx {
		z = bw
		goto av
	}
	goto k
aw:
	Fn15026(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn15027(m, 8979965, 296, 8433309)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bt = 0
	Fn15028(m, 11, 786690, bt, bt)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ao = 0
	goto w
ax:
	Fn15026(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn15027(m, 8976496, 327, 8433365)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	Fn15028(m, 11, 119, 8560547, L)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	an = ak
	goto v
a6:
	bx = -1
	goto a7
ag:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bz
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = ee
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 25510864
	goto aj
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	eR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bW = 0
	if c == bW {
		goto a8
	}
	p = Fn16939(m, c, 172)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if p != 0 {
		goto a9
	}
	bZ = 0
ba:
	Fn16527(m, bZ, 9081)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e8 = Fn14648(m, 23567192, c+28, 0, e5, c, eR, eS, e6, e7)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aC = e8
z:
	if aC != 0 {
		goto bb
	}
	Fn446(m)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	b0 = 0
	Fn8929(m, b0, 2, 8444644, b0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aD = c
bc:
	if ab == 0 {
		goto bd
	}
be:
	if aD != 0 {
		aE = aD
		goto j
	}
	goto d
ak:
	eg = Fn16602(m, bA, bB, ar, g+8)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	A = eg
	goto h
am:
	bE = -1
	goto an
ao:
	A = 0
	goto h
ap:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay != 0 {
		en = *(*int32)(unsafe.Add(a, uint32(ay)))
		bH = en
		bI = ay
		goto aq
	}
	A = 0
	goto h
t:
	if i != -1 {
		goto bf
	}
bg:
	if Q == 0 {
		goto bh
	}
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	bV = eF
bi:
	if bV <= 0 {
		aA = 1
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	eH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eI = Fn16940(m, c, eG, 16, eH, bK)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aA = eI
A:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn15908(m, eK, 8985342, 433)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	A = aA
	goto h
bf:
	if c == 0 {
		goto bj
	}
	bM = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h == bM {
		goto bk
	}
	if h == 0 {
		goto bl
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	bO = ex
bm:
	bP = 0
	if base.B2i32(i < bO)&base.B2i32(bP <= i) == bP {
		goto bn
	}
	R = 0
	if h == R {
		T = R
		goto n
	}
	if i < 0 {
		T = R
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S <= i {
		T = R
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = eB + i<<2
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if S-1 != i {
		goto bo
	}
	bT = S
	bU = i
bp:
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	eD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.B2i32(eD != 0) | base.B2i32(bT < 3)
	T = eC
n:
	U = T
B:
	if U == 0 {
		V = bM
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	V = U
C:
	if V == 0 {
		goto bq
	}
	Fn17033(m, V)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto bg
bj:
	Fn15026(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn15027(m, 8979965, 240, 8581047)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bL = 0
	Fn15028(m, 11, 786690, bL, bL)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	V = 0
	goto C
bk:
	Fn15026(m)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	Fn15027(m, 8976496, 72, 8581028)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bN = 0
	Fn15028(m, 11, 786690, bN, bN)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	U = 0
	goto B
bl:
	bO = -1
	goto bm
bn:
	Fn15026(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn15027(m, 8976496, 76, 8581028)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bQ = 0
	Fn15028(m, 11, 524550, bQ, bQ)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	U = 0
	goto B
bo:
	bR = (S + (i ^ -1)) << 2
	if bR != 0 {
		goto br
	}
bs:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = bS
	bU = bS - 1
	goto bp
br:
	base.MemoryCopy(m, az, az+4, bR)
	goto bs
bq:
	aA = 0
	goto A
bh:
	bV = -1
	goto bi
a8:
	Fn15026(m)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	Fn15027(m, 8982816, 170, 8677399)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bX = 0
	Fn15028(m, 11, 786690, bX, bX)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	aC = 0
	goto z
a9:
	if p == 0 {
		goto bt
	}
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = eX
bu:
	if aB <= 0 {
		goto D
	}
	B = bW
bv:
	W = 0
	if p == W {
		X = W
		goto o
	}
	if B < 0 {
		X = W
		goto o
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if eY <= B {
		X = W
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+B<<2)))
	X = e0
o:
	e1 = Fn16754(m, X, 0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		goto bw
	}
	Fn16527(m, p, 9081)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aC = 0
	goto z
D:
	bZ = p
	goto ba
bt:
	aB = -1
	goto bu
bw:
	bY = B + 1
	if bY != aB {
		B = bY
		goto bv
	}
	goto D
bb:
	fa = *(*int32)(unsafe.Add(a, _consts[2]))
	fb = Fn9574(m, l1, fa)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(fd-8))) = c
	aD = 0
	goto bc
bd:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fh = *(*int32)(unsafe.Add(a, _consts[3]))
	fi = Fn9574(m, b+32, fh)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(b1-4))) = uint8(fk)
	*(*int32)(unsafe.Add(a, uint32(b1-8))) = fg
	fl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if fm != 0 {
		goto bx
	}
	Fn11806(m, C+8)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = fz
	fp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fp
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto be
bx:
	Fn9637(m, C, b+32)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto by
L:
	b4 = Fn9519(m, 1, 72)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b4
	v = b4
	goto M
O:
	fu = base.I32_rem_s(base.I32_extend8_s(Y+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = fu
	goto P
}
func Fn645(m *base.Module, l0 int32, l1 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	if ac == 0 {
		b = l0
		goto r
	}
	aL = 16
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cs = Fn11787(m, ac+aL, cq, l0+aL, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	b = cs
r:
	cu = 25533056
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == 0 {
		goto E
	}
	ad = aM
F:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = *(*int32)(unsafe.Add(a, _consts[6]))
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
	cA = Fn28009(m, T+16, b+16, aP)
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
	Fn9443(m, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
k:
	ak = 0
	Fn8929(m, ak, 2, 8785479, ak)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	h = ak
d:
	m.G0 = d + 208
	return h
a:
	return 0
E:
	cv = Fn11774(m, b)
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
	Fn9443(m, b)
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
	Fn9443(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
m:
	aj = 0
	Fn8929(m, aj, 2, 8667001, aj)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	h = aj
	goto d
N:
	y = ai + 17
	aW = Fn28008(m, 9139773, C, 15)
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
	am = 8883739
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
	N = Fn9500(m, y, a6)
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
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	cY = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	G = Fn11302(m, 25533152, bf+16, cY)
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
	dy = 25533200
	dz = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(dz)+20)) = aG
	dA = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(dA)+40)) = be
	dB = *(*int32)(unsafe.Add(a, _consts[8]))
	c = Fn599(m, N, a6, as, d+56, d+60, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if c == 0 {
		goto T
	}
	Fn9443(m, N)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn9443(m, b)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
n:
	en = *(*int32)(unsafe.Add(a, uint32(d)+64))
	Fn595(m, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cc
	ce = 0
	Fn8929(m, ce, 2, 8956308, d+32)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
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
	an = 8883779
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
	Fn9443(m, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = E
	a5 = 0
	Fn8929(m, a5, 2, F, d+48)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	h = a5
	goto d
y:
	Fn9443(m, b)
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
	Fn8929(m, 0, 2, 9269033, d)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
av:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	Fn9443(m, N)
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
	Fn8929(m, ba, 2, 8607254, ba)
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
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	if at != 0 {
		goto ax
	}
	c5 = Fn28044(m, 1088)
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
	dk = Fn27863(m, g)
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
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	dp = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	dq = Fn11318(m, 25533152, bG+16, dp)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bH = 0
	Fn8929(m, bH, 2, 8548293, bH)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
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
	Fn9443(m, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
C:
	Fn9443(m, N)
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
	Fn9443(m, b)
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
	bW = 8607287
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bW
	dI = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dI
	bX = 0
	Fn8929(m, bX, 2, 8427772, d+16)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	Fn9443(m, N)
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
	ab = 9766592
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
	dG = Fn28022(m, aI)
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
	ab = 9762048
	goto bi
bh:
	bL = 9769109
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
	Fn11326(m, 25533056, 334, d - -64)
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
	cm = Fn11292(m, 25533056, b, d+192)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if cm == 0 {
		x = cl
		goto i
	}
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if eC&128 != 0 {
		goto bs
	}
	eF = Fn9465(m)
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
	r = Fn9441(m, Q&-8+24)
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
	ci = Fn11292(m, 25533056, r, d+192)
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
	Fn9443(m, r)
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
	et = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if et&128 != 0 {
		goto cM
	}
	ew = Fn9465(m)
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
	eu = Fn9441(m, 28)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	A = eu
	goto cN
cL:
	Fn28045(m, r)
	a = m.M
	x = R
	goto i
bs:
	eD = Fn9441(m, 28)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	B = eD
	goto bt
}
func Fn2280(m *base.Module, l0 int32) {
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
		aP = *(*int64)(unsafe.Add(a, uint32(O&c<<(uint(b)%32))+uint32(_consts[12])))
		P = base.I32_wrap_i64(y)
		f = 5
		d = 2040
		aQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[13])))
		Q = base.I32_wrap_i64(x)
		g = 13
		aR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[14])))
		R = base.I32_wrap_i64(s)
		h = 21
		aS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[15])))
		aT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		aU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		aV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		l = 56
		aW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		ax = aP ^ (aQ ^ (aR ^ (aS ^ (aT ^ (aU ^ (aV ^ aW))))))
		S = base.I32_wrap_i64(w)
		aX = *(*int64)(unsafe.Add(a, uint32(S&c<<(uint(b)%32))+uint32(_consts[12])))
		T = base.I32_wrap_i64(v)
		aY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[13])))
		U = base.I32_wrap_i64(u)
		aZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[14])))
		V = base.I32_wrap_i64(t)
		a0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[15])))
		a1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		a2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		a3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		a4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		ae = ax ^ (aX ^ (aY ^ (aZ ^ (a0 ^ (a1 ^ (a2 ^ (a3 ^ a4)))))))
		a5 = *(*int64)(unsafe.Add(a, uint32(F&c<<(uint(b)%32))+uint32(_consts[12])))
		a6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[13])))
		a7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[14])))
		a8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[15])))
		a9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		ba = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		bb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		bc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		ay = a5 ^ (a6 ^ (a7 ^ (a8 ^ (a9 ^ (ba ^ (bb ^ bc))))))
		bd = *(*int64)(unsafe.Add(a, uint32(J&c<<(uint(b)%32))+uint32(_consts[12])))
		be = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[13])))
		bf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[14])))
		bg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[15])))
		bh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		bj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		bk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		af = ay ^ (bd ^ (be ^ (bf ^ (bg ^ (bh ^ (bi ^ (bj ^ bk)))))))
		bl = *(*int64)(unsafe.Add(a, uint32(G&c<<(uint(b)%32))+uint32(_consts[12])))
		bm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&d)+uint32(_consts[13])))
		bn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[14])))
		bo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[15])))
		bp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		br = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		bs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		az = bl ^ (bm ^ (bn ^ (bo ^ (bp ^ (bq ^ (br ^ bs))))))
		bt = *(*int64)(unsafe.Add(a, uint32(K&c<<(uint(b)%32))+uint32(_consts[12])))
		bu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[13])))
		bv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[14])))
		bw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[15])))
		bx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		by = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		bz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		bA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		ag = az ^ (bt ^ (bu ^ (bv ^ (bw ^ (bx ^ (by ^ (bz ^ bA)))))))
		bB = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
		bC = *(*int64)(unsafe.Add(a, uint32(H&c<<(uint(b)%32))+uint32(_consts[12])))
		bD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&d)+uint32(_consts[13])))
		bE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&d)+uint32(_consts[14])))
		bF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[15])))
		bG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		bI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		bJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		aA = bB ^ (bC ^ (bD ^ (bE ^ (bF ^ (bG ^ (bH ^ (bI ^ bJ)))))))
		bK = *(*int64)(unsafe.Add(a, uint32(L&c<<(uint(b)%32))+uint32(_consts[12])))
		bL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[13])))
		bM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[14])))
		bN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[15])))
		bO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		bQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		bR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		ah = aA ^ (bK ^ (bL ^ (bM ^ (bN ^ (bO ^ (bP ^ (bQ ^ bR)))))))
		bS = *(*int64)(unsafe.Add(a, uint32(I&c<<(uint(b)%32))+uint32(_consts[12])))
		bT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[13])))
		bU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&d)+uint32(_consts[14])))
		bV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&d)+uint32(_consts[15])))
		bW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		bX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		bY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		bZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		aB = bS ^ (bT ^ (bU ^ (bV ^ (bW ^ (bX ^ (bY ^ bZ))))))
		b0 = *(*int64)(unsafe.Add(a, uint32(R&c<<(uint(b)%32))+uint32(_consts[12])))
		b1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[13])))
		b2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[14])))
		b3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&d)+uint32(_consts[15])))
		b4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		b5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		b6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		b7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		aC = b0 ^ (b1 ^ (b2 ^ (b3 ^ (b4 ^ (b5 ^ (b6 ^ b7))))))
		b8 = *(*int64)(unsafe.Add(a, uint32(Q&c<<(uint(b)%32))+uint32(_consts[12])))
		b9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[13])))
		ca = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[14])))
		cb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[15])))
		cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		cf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		aD = b8 ^ (b9 ^ (ca ^ (cb ^ (cc ^ (cd ^ (ce ^ cf))))))
		cg = *(*int64)(unsafe.Add(a, uint32(P&c<<(uint(b)%32))+uint32(_consts[12])))
		ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[13])))
		ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[14])))
		cj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[15])))
		ck = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		cl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		cm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		cn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		aE = cg ^ (ch ^ (ci ^ (cj ^ (ck ^ (cl ^ (cm ^ cn))))))
		co = *(*int64)(unsafe.Add(a, uint32(N&c<<(uint(b)%32))+uint32(_consts[12])))
		cp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[13])))
		cq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[14])))
		cr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[15])))
		cs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		ct = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		ai = co ^ (cp ^ (cq ^ (cr ^ (cs ^ (ct ^ (cu ^ cv)))))) ^ aB
		cw = *(*int64)(unsafe.Add(a, uint32(V&c<<(uint(b)%32))+uint32(_consts[12])))
		cx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[13])))
		cy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[14])))
		cz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[15])))
		cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		aj = cw ^ (cx ^ (cy ^ (cz ^ (cA ^ (cB ^ (cC ^ cD)))))) ^ aC
		cE = *(*int64)(unsafe.Add(a, uint32(U&c<<(uint(b)%32))+uint32(_consts[12])))
		cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[13])))
		cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[14])))
		cH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[15])))
		cI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		cJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		cK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
		ak = cE ^ (cF ^ (cG ^ (cH ^ (cI ^ (cJ ^ (cK ^ cL)))))) ^ aD
		cM = *(*int64)(unsafe.Add(a, uint32(T&c<<(uint(b)%32))+uint32(_consts[12])))
		cN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[13])))
		cO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[14])))
		cP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[15])))
		cQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[16])))
		cR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[17])))
		cS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[18])))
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
func Fn3640(m *base.Module, l0 int32, l1 int32) {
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
	cF = *(*int32)(unsafe.Add(a, _consts[21]))
	T = l0 + 48
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cG == 6 {
		goto w
	}
	bd = 1
	be = Fn9547(m, T, bd)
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
	cL = Fn9553(m, U, b+4, bf)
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
	cP = Fn9553(m, V, b, bg)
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
	bi = Fn9547(m, W, bh)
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
	d = Fn3621(m, s, 5)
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
	Fn9538(m, 2, 8846060, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
c:
	m.G0 = b + 1088
	return
g:
	Fn9530(m, R, Q, 0, P, O)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto c
v:
	Fn9529(m, 3, 5)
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
	bl = Fn9547(m, X, bk)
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
	if d == 22405776 {
		goto m
	}
	if uint32(i) < uint32(N) {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9538(m, 3, 8846060, 0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto c
L:
	bx = 0
	Fn8929(m, bx, 8192, 8913980, bx)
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
	dc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	if uint32(ad) < uint32(dc) {
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[23])))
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
	if d == 22405776 {
		goto o
	}
	if u != 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9443(m, g)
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
	do = Fn3631(m, D, u, 0, al, d)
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm<<2)+uint32(_consts[24])))
	g = dn
	goto d
ak:
	di = *(*int32)(unsafe.Add(a, _consts[21]))
	g = di
	goto d
al:
	n = am
	goto am
an:
	v = Fn9493(m, n, 1, 24)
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
	dl = *(*int32)(unsafe.Add(a, _consts[21]))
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
	ds = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[22])))
	if uint32(ar) < uint32(ds) {
		goto aw
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[23])))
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
	Fn28045(m, g)
	a = m.M
	goto p
az:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	ef = *(*int32)(unsafe.Add(a, uint32(ee<<2)+uint32(_consts[24])))
	q = ef
	goto h
aA:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ec = Fn3631(m, w, eb, i, -1, d)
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
	dB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[22])))
	if uint32(H) < uint32(dB) {
		goto aF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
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
	ej = *(*int64)(unsafe.Add(a, _consts[25]))
	aW = E - aV
	b3 = Fn9490(m, aW+17)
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
	dF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[22])))
	if uint32(aN) < uint32(dF) {
		goto aX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[23])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[22])))
	if uint32(a0) < uint32(dP) {
		goto a2
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[23])))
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
	if d != 22731904 {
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
	a7 = Fn9507(m, cc, cd, ch, 17)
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
	d9 = Fn3631(m, w, N, i, -1, d)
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
	A = Fn9493(m, o, 1, 24)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[21]))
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
func Fn4036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b2, b, N, b3, aD, e, b4, b5, b6, b7, aE, b8, b9, k, aF int32
	var ca, cb, O, cc, cd, aG, ce, cf, w, aH, P, aI, cg, ch, ci, cj int32
	var aJ, ck, cl, cm, x, y, cn, co, cp, cq, cr, cs, ct, aK, cu, cv int32
	var cw, cx, cy, c, i, Q, cz, cA, cB, cC, cD, cE, cF, cG, R, aL int32
	var cH, cI, cJ, aM, cK, aN, z, cL, aO, cM, cN, g, S, aP, cO, aQ int32
	var aR, aS, T, l, U, n, V, cP, cQ, W, aT, aU, aV, A, B, cR int32
	var cS, cT, aW, cU, aX, cV, aY, aZ, a0, a1, a2, a3, a4, cW, a5, a6 int32
	var a7, f, cX, cY, a8, cZ, c0, X, Y, c1, a9, Z, ba, C, D, c2 int32
	var bb, c3, c4, bc, aa, bd, ab, E, c5, be, c6, u, c7, ac, c8, c9 int32
	var da, db, dc, bf, dd, F, de, df, bg, bh, dg, dh, di, dj, dk, dl int32
	var dm, dn, ad, ae, do, dp, dq, dr, ds, dt, bi, du, dv, dw, dx, dy int32
	var bj, dz, dA, af, dB, bk, dC, ag, dD, dE, dF, ah, dG, ai, bl, bm int32
	var bn, dH, dI, bo, dJ, dK, dL, bp, aj, ak, bq, dM, dN, br, dO, dP int32
	var dQ, bs, al, am, bt, bu, dR, dS, bv, dT, dU, dV, bw, an, ao, bx int32
	var dW, dX, by, dY, dZ, d0, bz, ap, bA, bB, d1, d2, d3, G, aq, ar int32
	var as, at, au, bC, d4, d5, d6, d7, av, j, d8, d9, ea, eb, ec, ed int32
	var bD, bE, bF, bG, o, h, p, q, r, s, H, bH, bI, ee, bJ, ef int32
	var eg, bK, eh, aw, ax, ei, bL, bM, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, bN, eF int32
	var eG, eH, eI, eJ, bO, eK, eL, t, eM, I, eN, ay, eO, eP, eQ, az int32
	var eR, bP, eS, eT, eU, eV, eW, bQ, eX, eY, eZ, e0, e1, bR, e2, e3 int32
	var e4, e5, e6, bS, e7, e8, e9, fa, fb, aA, fc, fd, fe, aB, aC, ff int32
	var fg, bT, fh, fi, fj, fk, bU, fl, fm, fn, bV, fo, fp, fq, fr, fs int32
	var J, K, bW, ft, L, fu, fv, fw, fx, bX, fy, fz, bY, fA, v, fB int32
	var fC, bZ, fD, b0, fE int32
	var b1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cY, cZ, da, de, dr, d6, ec, el, e9, fj, fr, fu, fw
	d = 0
	b2 = m.G0
	b = b2 - 320
	m.G0 = b
	N = l0 + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if b3 == 8 {
		goto y
	}
	aD = d
z:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aD
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+267)) = uint8(b4)
	if l3 == e {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b5 != 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6-8)))
	if b7 != 0 {
		goto A
	}
	Fn3982(m, l0, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
y:
	aD = N
	goto z
j:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == k {
		goto B
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	cj = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	*(*int32)(unsafe.Add(a, uint32(b+144))) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b+148))) = b + 288
	*(*int32)(unsafe.Add(a, uint32(b+152))) = b + 304
	*(*int32)(unsafe.Add(a, uint32(b+156))) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b+160))) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b+164))) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b+168))) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b+172))) = b + 267
	*(*int32)(unsafe.Add(a, uint32(b+176))) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b+180))) = b + 276
	*(*int32)(unsafe.Add(a, uint32(b+184))) = b + 268
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 316
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 312
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 292
	if ci == 8 {
		goto C
	}
	aJ = 0
D:
	ck = Fn9566(m, aF, aJ, 8720019, b+128)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == -1 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+316))
	x = *(*int32)(unsafe.Add(a, uint32(cm)))
	y = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if y == 0 {
		goto E
	}
	cq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cq == 0 {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	cu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cu == 0 {
		goto G
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cy & -65537
	c = aK
	i = y
	Q = d
k:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cz | 131072
	cA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cA != 0 {
		goto H
	}
I:
	cC = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cC
J:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+267)))
	if cD == 0 {
		goto K
	}
L:
	cF = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cF
M:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cG == 0 {
		goto N
	}
O:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cI == 0 {
		goto P
	}
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aM != 0 {
		goto R
	}
S:
	aN = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aN
	z = aN
T:
	if i == 0 {
		g = z
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL == 0 {
		g = z
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(aO) < 2 {
		g = z
		goto e
	}
	Fn3953(m, c, 1, aO)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+312))
	g = cN
e:
	S = 0
	if g != 0 {
		goto U
	}
	aP = 9357320
V:
	cO = Fn28022(m, aP)
	a = m.M
	if uint32(cO) < 3 {
		o = d
		h = S
		p = d
		q = d
		r = d
		s = d
		H = d
		goto f
	}
	aQ = 9158763
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aR != 0 {
		goto W
	}
	aV = aQ
X:
	A = aV
	B = 0
g:
	cR = Fn27873(m, B)
	a = m.M
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cT = Fn27873(m, cS)
	a = m.M
	if cR-cT != 0 {
		o = d
		h = S
		p = d
		q = d
		r = d
		s = d
		H = d
		goto f
	}
	aW = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aW
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if cU == 0 {
		goto Y
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if aZ != 0 {
		goto Z
	}
	a0 = 9357320
aa:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if a1 != 0 {
		goto ab
	}
	a2 = 9357320
ac:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if a3 != 0 {
		goto ad
	}
	a4 = 9357320
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	cW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a5 != 0 {
		goto af
	}
	a6 = 9357320
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = 0
	f = Fn11854(m, a7, 8558799, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	cY = 25638516
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a8 == 0 {
		goto ah
	}
	X = a8
ai:
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	c1 = *(*int32)(unsafe.Add(a, _consts[32]))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+(c1|X)<<2)))
	if a9 == -1 {
		goto aj
	}
	Z = a9 + Y
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if ba == f {
		ab = Z
		goto l
	}
	C = Z
	D = ba
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if c2 != X {
		goto h
	}
	if D == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bb != c3 {
		goto h
	}
	c4 = Fn28009(m, D+16, f+16, bb)
	a = m.M
	if c4 == 0 {
		ab = C
		goto l
	}
h:
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bc == -1 {
		goto al
	}
	aa = bc + Y
	bd = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if bd != f {
		C = aa
		D = bd
		goto ak
	}
	ab = aa
l:
	E = ab
m:
	if E != 0 {
		goto am
	}
	av = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20)))
	j = Fn28044(m, av)
	a = m.M
	if j == 0 {
		goto i
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	if d8&3 == 0 {
		goto i
	}
	if av == 0 {
		goto i
	}
	base.MemoryFill(m, j, int32(0), av)
i:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(j))) = b1
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eb = *(*int32)(unsafe.Add(a, _consts[33]))
	ec = Fn11520(m, f+16, ea, j, eb)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
an:
	bD = 0
ao:
	bE = bD
	bF = aY
	bG = 0
ap:
	o = bE
	h = bF
	p = bG
	q = d
	r = d
	s = d
	H = d
f:
	bH = *(*int32)(unsafe.Add(a, _consts[34]))
	if bH == -1 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, _consts[35]))
	if bI < bH {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	Fn8929(m, 0, 2, 9242556, b+80)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 0 {
		goto aq
	}
ar:
	if Q != 0 {
		goto as
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	aE = 0
	Fn11878(m, aE, 8873261, aE)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		goto b
	}
a:
	return
B:
	*(*int32)(unsafe.Add(a, uint32(b+236))) = b + 276
	*(*int32)(unsafe.Add(a, uint32(b+232))) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b+228))) = b + 267
	*(*int32)(unsafe.Add(a, uint32(b+224))) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b+220))) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b+216))) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b+212))) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b+208))) = b + 304
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 288
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b + 292
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 312
	ca = Fn9565(m, aF, 9288981, b+192)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == -1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if l3 != 0 {
		goto at
	}
	if O != 0 {
		goto p
	}
	P = 0
q:
	aI = 1
	cg = Fn9498(m, aI, 20)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	c = cg
	i = P
	Q = aI
	goto k
p:
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	w = *(*int32)(unsafe.Add(a, uint32(cf-8)))
	if w == 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if aH != 0 {
		c = aH
		i = w
		Q = d
		goto k
	}
	P = w
	goto q
at:
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc-8)))
	if cd == 0 {
		goto p
	}
	aG = 0
	Fn11878(m, aG, 8873261, aG)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
au:
	P = 0
	goto q
C:
	aJ = N
	goto D
E:
	cn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	Fn11878(m, 0, 8916315, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
F:
	cr = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
G:
	cv = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cw
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
H:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cB != 0 {
		goto J
	}
	goto I
K:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cE != 0 {
		goto M
	}
	goto L
N:
	R = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = R
	if R != 0 {
		goto av
	}
	aL = 9357320
aw:
	cH = Fn28022(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cH
	goto O
av:
	aL = R
	goto aw
P:
	cJ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cJ
	goto Q
R:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cK != 0 {
		z = aM
		goto T
	}
	goto S
d:
	if i == 0 {
		goto ax
	}
	L = i
ay:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 2
	if K&(l2|J) == 1 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fw = 25541252
	fx = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = fx + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bX != 0 {
		goto aB
	}
	fz = *(*int32)(unsafe.Add(a, _consts[26]))
	bY = Fn4122(m, fz)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = bY
	*(*int32)(unsafe.Add(a, uint32(bY-8))) = L
	goto b
U:
	aP = g
	goto V
W:
	aS = 1
	T = g + aS
	l = aQ
	U = aS
	n = aR
aC:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if V == 0 {
		A = l
		B = n
		goto g
	}
	if U == 0 {
		A = l
		B = n
		goto g
	}
	if n != V {
		goto aD
	}
aE:
	W = 1
	aT = l + W
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aU != 0 {
		T = T + W
		l = aT
		U = U - W
		n = aU
		goto aC
	}
	aV = aT
	goto X
aD:
	cP = Fn27873(m, n)
	a = m.M
	cQ = Fn27873(m, V)
	a = m.M
	if cP != cQ {
		A = l
		B = n
		goto g
	}
	goto aE
Y:
	aX = 0
	Fn8929(m, aX, 2, 8718838, aX)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bE = d
	bF = S
	bG = 0
	goto ap
Z:
	a0 = aZ
	goto aa
ab:
	a2 = a1
	goto ac
ad:
	a4 = a3
	goto ae
af:
	a6 = a5
	goto ag
ah:
	cZ = Fn11774(m, f)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = c0
	goto ai
aj:
	E = 0
	goto m
al:
	E = 0
	goto m
am:
	c5 = *(*int32)(unsafe.Add(a, _consts[33]))
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	c6 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if c5 != c6 {
		bD = a7
		goto ao
	}
	u = *(*int32)(unsafe.Add(a, uint32(be)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c7 == 0 {
		goto an
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac != 0 {
		goto aF
	}
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bf = dc - 4
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bf
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dd - F
	de = 25541264
	df = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = df - F
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+304))
	di = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dk = *(*int32)(unsafe.Add(a, uint32(bh)+856))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+64))
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bh, dg, dh, di, F, dj)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dm == 0 {
		goto aH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dG)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if bl != 1 {
		goto aI
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if bn != 0 {
		goto aJ
	}
	bp = ad
	aj = ai
	ak = d
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	if bq != 0 {
		goto aL
	}
	bs = bp
	al = aj
	am = d
aM:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if bu != 0 {
		goto aN
	}
	bw = bs
	an = bt
	ao = al
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	if bx != 0 {
		goto aP
	}
	bz = bw
	ap = bt
	bA = ao
aQ:
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	if bB == 0 {
		goto aR
	}
	d1 = Fn9499(m, bB)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = d3
	aq = an
	ar = ap
	as = d1
	at = ak
	au = am
r:
	bC = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d6 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, G, bC)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	o = aq
	h = bC
	p = ar
	q = as
	r = at
	s = au
	H = bl
	goto f
aF:
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	da = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, ac, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aG
aH:
	do = *(*int32)(unsafe.Add(a, uint32(ae)+856))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+172))
	m.T0[dp].(func(*base.Module, int32))(m, ae)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = 25541260
	ds = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ds + 1
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bi)+856))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+68))
	dw = m.T0[dv].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bj)+856))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	af = m.T0[dA].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = dw
	bk = *(*int32)(unsafe.Add(a, _consts[41]))
	if bk != 0 {
		goto aS
	}
aT:
	ag = 0
	if af == ag {
		ah = ag
		goto s
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dD == 0 {
		ah = ag
		goto s
	}
	dE = Fn9499(m, af)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ah = dE
s:
	*(*int32)(unsafe.Add(a, _consts[41])) = ah
	J = 0
	K = F
	goto d
aS:
	Fn9443(m, bk)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aT
aI:
	bm = 0
	G = ad
	aq = bm
	ar = bm
	as = d
	at = d
	au = d
	goto r
aJ:
	dH = Fn9499(m, bn)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bp = bo
	aj = dL
	ak = dH
	goto aK
aL:
	dM = Fn9499(m, bq)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	dO = *(*int32)(unsafe.Add(a, uint32(br)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bs = br
	al = dQ
	am = dM
	goto aM
aN:
	dR = Fn9499(m, bu)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	dT = *(*int32)(unsafe.Add(a, uint32(bv)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bw = bv
	an = dR
	ao = dV
	goto aO
aP:
	dW = Fn9499(m, bx)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	dY = *(*int32)(unsafe.Add(a, uint32(by)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bz = by
	ap = dW
	bA = d0
	goto aQ
aR:
	G = bz
	aq = an
	ar = ap
	as = 0
	at = ak
	au = am
	goto r
n:
	bJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if h&base.B2i32(bJ != -1) == 0 {
		goto t
	}
	ef = *(*int32)(unsafe.Add(a, _consts[38]))
	eg = *(*int32)(unsafe.Add(a, _consts[39]))
	bK = ef + eg
	if bK < bJ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn8929(m, 0, 2, 9242496, b - -64)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto c
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == 0 {
		goto aU
	}
	bL = aw
aV:
	if H == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ej = *(*int32)(unsafe.Add(a, uint32(bM)+856))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+184))
	el = m.T0[ek].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bM, r, s, o, p, q)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if r != 0 {
		goto aW
	}
aX:
	if s != 0 {
		goto aY
	}
aZ:
	if o != 0 {
		goto a0
	}
a1:
	if p != 0 {
		goto a2
	}
a3:
	if q == 0 {
		goto u
	}
	Fn9443(m, q)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
u:
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	et = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eC = Fn8678(m, es, et, eu, ev, ew, ex, ey, ez, eA, eB)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bN)+856))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+68))
	eH = m.T0[eG].(func(*base.Module, int32) int32)(m, bN)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bO)+856))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	t = m.T0[eL].(func(*base.Module, int32) int32)(m, bO)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = eH
	I = *(*int32)(unsafe.Add(a, _consts[41]))
	if eC == 0 {
		goto a4
	}
	if I != 0 {
		goto a5
	}
a6:
	aA = 0
	if t == aA {
		aB = aA
		goto v
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if fc == 0 {
		aB = aA
		goto v
	}
	fd = Fn9499(m, t)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	aB = fd
v:
	aC = base.B2i32(aw == 0)
	*(*int32)(unsafe.Add(a, _consts[41])) = aB
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(bT)+856))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+144))
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, bT, 8, b+260)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[44]))
	if bU == 0 {
		J = aC
		K = h
		goto d
	}
	fl = Fn8912(m, bU)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != 0 {
		J = aC
		K = h
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, _consts[44]))
	fp = *(*int32)(unsafe.Add(a, uint32(bV)+856))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+144))
	fr = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, bV, 43, fo)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	J = aC
	K = h
	goto d
aU:
	ax = Fn8679(m, h)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		goto c
	}
	bL = ax
	goto aV
aW:
	Fn9443(m, r)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto aX
aY:
	Fn9443(m, s)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aZ
a0:
	Fn9443(m, o)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto a1
a2:
	Fn9443(m, p)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto a3
a4:
	if I != 0 {
		goto a7
	}
a8:
	ay = 0
	if t == ay {
		az = ay
		goto w
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if eO == 0 {
		az = ay
		goto w
	}
	eP = Fn9499(m, t)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	az = eP
w:
	*(*int32)(unsafe.Add(a, _consts[41])) = az
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bP)+856))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	eU = m.T0[eT].(func(*base.Module, int32) int32)(m, bP)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bQ)+856))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+68))
	eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, bQ)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bR)+856))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	e4 = m.T0[e3].(func(*base.Module, int32) int32)(m, bR)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e4
	Fn4034(m, eU, eZ, 8580673, b+48)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	e9 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, bS, 2)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto c
a7:
	Fn9443(m, I)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto a8
a5:
	Fn9443(m, I)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto a6
ax:
	bW = Fn9498(m, 1, 12)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c
	L = bW
	goto ay
az:
	fu = 25541260
	fv = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = fv + 1
	goto aA
aB:
	fy = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(fy-8))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
aq:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if fB&64 != 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = fC - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		goto x
	}
	Fn9443(m, v)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
x:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b0
	goto ar
as:
	Fn9443(m, c)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, bw, b, r, aA, A, j, k, aB, l, n, bx, by, bz, bA, E int32
	var bB, bC, aC, bD, bE, S, bF, bG, aD, B, bH, T, bI, bJ, aE, bK int32
	var bL, bM, bN, U, aF, bO, aG, bP, aH, bQ, aI, bR, bS, bT, bU, aJ int32
	var bV, bW, V, aK, bX, aL, aM, bY, bZ, aN, b0, aO, b1, aP, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, aQ, aR, f, d, e, aS, g, h, ca, W int32
	var cb, cc, F, cd, c, ce, s, cf, X, cg, aT, ch, ci, aU, cj, ck int32
	var Y, G, cl, Z, cm, cn, aV, p, aW, co, C, cp, cq, cr, cs, ct int32
	var cu, cv, aX, cw, aY, cx, cy, cz, cA, cB, aZ, t, cC, aa, cD, a0 int32
	var cE, cF, a1, cG, cH, ab, H, cI, ac, cJ, cK, a2, q, a3, cL, D int32
	var cM, cN, cO, cP, cQ, cR, cS, a4, cT, a5, cU, cV, cW, cX, cY, a6 int32
	var cZ, c0, c1, c2, c3, u, a7, c4, c5, ad, ae, c6, a8, af, a9, I int32
	var J, c7, ba, c8, c9, bb, ag, bc, ah, ai, da, db, v, bd, dc, dd int32
	var aj, ak, de, be, al, bf, K, L, df, bg, dg, dh, bh, am, bi, an int32
	var ao, di, dj, w, bj, dk, dl, ap, aq, dm, bk, ar, bl, N, O, dn int32
	var bm, do, dp, bn, as, bo, at, au, bp, av, bq, dq, P, dr, br, ds int32
	var dt, aw, du, Q, dv, x, dw, dx, dy, dz, dA, dB, dC, bs, bt, ax int32
	var bu, bv, dD, ay, dE, dF, dG, dH, dI, dJ, y int32
	var o, R, dK, az, i, dL, dM, dN, dO int64
	_, _, _, _, _, _, _, _ = b3, ca, c2, c4, da, dc, di, dk
	z = 0
	bw = m.G0
	b = bw - 224
	m.G0 = b
	r = l0 + 24
	aA = -1
	A = z
	j = z
	k = z
	aB = z
	l = z
	n = z
	o = 0
y:
	if aA == 1 {
		goto z
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bx != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	by = *(*int32)(unsafe.Add(a, _consts[45]))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto k
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	bB = *(*int32)(unsafe.Add(a, _consts[46]))
	if bB != 0 {
		y = E
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = bC + 16
	if base.B2i32(l1 != 8) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	Fn11865(m, 1, aC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	y = E
b:
	m.G0 = b + 224
	return y
l:
	y = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dA
	goto l
a:
	dC = int32(m.ExcTag)
	dN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dC == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	dz = *(*int32)(unsafe.Add(a, _consts[47]))
	dA = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto B
m:
	if aS == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = d
	br = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = br
	*(*int32)(unsafe.Add(a, _consts[50])) = e
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn11877(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn11862(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	f = A
	d = j
	e = k
	aS = aB
	g = l
	h = n
	i = o
	goto m
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	bF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bG = *(*int32)(unsafe.Add(a, _consts[52]))
	aD = *(*int32)(unsafe.Add(a, _consts[53]))
	if aD != 0 {
		goto F
	}
G:
	aF = 0
H:
	if aF == 0 {
		goto n
	}
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bO == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	aH = *(*int32)(unsafe.Add(a, _consts[55]))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bQ + aI
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bR != aI {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
o:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	bS = *(*int32)(unsafe.Add(a, _consts[47]))
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bT
	y = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	Fn11865(m, 2, aC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	y = E
	goto b
n:
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if bV != 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, _consts[58]))
	if bW != 0 {
		goto p
	}
	if aJ <= 0 {
		az = 0
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = V
	if V < aJ {
		goto J
	}
	aK = V
K:
	R = Fn4244(m, l0, aK)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[58]))
	if aL != 0 {
		goto L
	}
M:
	aM = *(*int32)(unsafe.Add(a, _consts[56]))
	if aM <= 0 {
		az = R
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(bY) <= uint32(aM) {
		az = R
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bZ == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	aO = *(*int32)(unsafe.Add(a, _consts[55]))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b1 + aP
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if b2 != aP {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	goto c
F:
	B = aD
O:
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	T = Fn649(m, 0, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if T != 0 {
		goto P
	}
	U = B
Q:
	if U != 0 {
		B = U
		goto O
	}
	goto G
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = 0
	bK = Fn629(m, bJ, S+16, bF, aE, aE, T, bG)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn650(m, T)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if 0 <= bK {
		aF = 1
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	U = bN
	goto Q
I:
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bP + 1
	goto o
d:
	b3 = 25638312
	b4 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b + 16
	b5 = *(*int32)(unsafe.Add(a, _consts[50]))
	b6 = *(*int32)(unsafe.Add(a, _consts[59]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	b8 = *(*int32)(unsafe.Add(a, _consts[60]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	aQ = b + 16
	aR = b + 12
	if aR == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	f = r
	d = b4
	e = b5
	aS = 0
	g = b7
	h = b9
	i = az
	goto m
J:
	aK = b + 188
	goto K
L:
	dK = *(*int64)(unsafe.Add(a, _consts[61]))
	if dK-base.I64_extend_i32_u(aL) < R {
		goto c
	}
	goto M
N:
	aN = *(*int32)(unsafe.Add(a, _consts[55]))
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b0 + 1
	goto c
R:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	dw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if dw != 0 {
		y = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dy = Fn11775(m, x+16, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dy
	y = c
	goto b
q:
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dv + 1
	x = Q
	goto e
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if du&64 != 0 {
		x = aw
		goto e
	}
	Q = aw
	goto q
E:
	ca = 25637712
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = W | 270436
	cb = *(*int32)(unsafe.Add(a, _consts[62]))
	if cb != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	cc = *(*int32)(unsafe.Add(a, _consts[47]))
	F = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	*(*int32)(unsafe.Add(a, _consts[49])) = W
	*(*int32)(unsafe.Add(a, _consts[48])) = d
	*(*int32)(unsafe.Add(a, _consts[50])) = e
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	c = Fn4172(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.MemoryCopy(m, c+4, F, int32(156))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+20))
	X = cf - h
	if X != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aa = cC - g
	if aa != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn4175(m, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn9443(m, F)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if c1 == 1 {
		goto Z
	}
aa:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if dq == 1 {
		goto ab
	}
ac:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 0 {
		goto S
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if dr&64 == 0 {
		Q = P
		goto q
	}
	x = P
	goto e
T:
	*(*int32)(unsafe.Add(a, _consts[49])) = W | 274548
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(s)+40))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = aT
	ch = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn11277(m, c+160, X, aT)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aU = X * -24
	if aU != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = cg
	goto W
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Y = aU
af:
	G = cj + ck*24 + Y
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if cl == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cm != 2 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	if cn != ch {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aV + 1
	p = *(*int32)(unsafe.Add(a, uint32(G+20)))
	aW = aV * 24
	co = *(*int32)(unsafe.Add(a, uint32(c)+176))
	C = aW + co
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cp&64 != 0 {
		goto ag
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cq & -17
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cr&64 == 0 {
		goto ah
	}
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ct == 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(p)+12))
		cv = Fn11775(m, p+16, cu)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = cv
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	aX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aX
	cw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aY = (aX | cw) << 2
	cx = *(*int32)(unsafe.Add(a, uint32(c)+176))
	cy = *(*int32)(unsafe.Add(a, uint32(aY+cx)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(cz+aY))) = aW
	cA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = cA + 1
	Fn11315(m, s, G)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
f:
	aZ = Y + 24
	if aZ != 0 {
		Y = aZ
		goto af
	}
	goto ae
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cs + 1
	goto ai
X:
	cD = *(*int32)(unsafe.Add(a, uint32(t)+40))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = a0
	cE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn11277(m, c+204, aa, a0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a1 = aa * -24
	if a1 != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = cD
	goto Y
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ab = a1
al:
	H = cG + cH*24 + ab
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if cI == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cJ != 2 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	if cK != cE {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = a2 + 1
	q = *(*int32)(unsafe.Add(a, uint32(H+20)))
	a3 = a2 * 24
	cL = *(*int32)(unsafe.Add(a, uint32(c)+220))
	D = a3 + cL
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cM&64 != 0 {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = cN & -17
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cO&64 == 0 {
		goto an
	}
ao:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cQ == 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(q)+12))
		cS = Fn11775(m, q+16, cR)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(q)+8)) = cS
	}
am:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a4
	cT = *(*int32)(unsafe.Add(a, uint32(c)+216))
	a5 = (a4 | cT) << 2
	cU = *(*int32)(unsafe.Add(a, uint32(c)+220))
	cV = *(*int32)(unsafe.Add(a, uint32(a5+cU)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(cW+a5))) = a3
	cX = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = cX + 1
	Fn11315(m, t, H)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
g:
	a6 = ab + 24
	if a6 != 0 {
		ab = a6
		goto al
	}
	goto ak
an:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cP + 1
	goto ao
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	c2 = 25638224
	c3 = *(*int32)(unsafe.Add(a, _consts[66]))
	u = *(*int32)(unsafe.Add(a, uint32(c3)+292))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a7 == 0 {
		goto ap
	}
	ad = a7
aq:
	ae = *(*int32)(unsafe.Add(a, _consts[67]))
	c6 = *(*int32)(unsafe.Add(a, _consts[68]))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae+(c6|ad)<<2)))
	if a8 == -1 {
		goto ar
	}
	af = a8 + ae
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if a9 == u {
		ah = af
		goto r
	}
	I = af
	J = a9
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if c7 != ad {
		goto h
	}
	if J == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ba != c8 {
		goto h
	}
	c9 = Fn28009(m, J+16, u+16, ba)
	a = m.M
	if c9 == 0 {
		ah = I
		goto r
	}
h:
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bb == -1 {
		goto at
	}
	ag = bb + ae
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if bc != u {
		I = ag
		J = bc
		goto as
	}
	ah = ag
r:
	ai = ah
s:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	da = 25638224
	db = *(*int32)(unsafe.Add(a, _consts[66]))
	v = *(*int32)(unsafe.Add(a, uint32(db)+296))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bd == 0 {
		goto au
	}
	aj = bd
av:
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	de = *(*int32)(unsafe.Add(a, _consts[68]))
	be = *(*int32)(unsafe.Add(a, uint32(ak+(de|aj)<<2)))
	if be == -1 {
		goto aw
	}
	al = be + ak
	bf = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bf == v {
		an = al
		goto t
	}
	K = al
	L = bf
ax:
	df = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if df != aj {
		goto i
	}
	if L == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bg != dg {
		goto i
	}
	dh = Fn28009(m, L+16, v+16, bg)
	a = m.M
	if dh == 0 {
		an = K
		goto t
	}
i:
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bh == -1 {
		goto ay
	}
	am = bh + ak
	bi = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bi != v {
		K = am
		L = bi
		goto ax
	}
	an = am
t:
	ao = an
u:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	di = 25638224
	dj = *(*int32)(unsafe.Add(a, _consts[66]))
	w = *(*int32)(unsafe.Add(a, uint32(dj)+300))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bj == 0 {
		goto az
	}
	ap = bj
aA:
	aq = *(*int32)(unsafe.Add(a, _consts[67]))
	dm = *(*int32)(unsafe.Add(a, _consts[68]))
	bk = *(*int32)(unsafe.Add(a, uint32(aq+(dm|ap)<<2)))
	if bk == -1 {
		goto aB
	}
	ar = bk + aq
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bl == w {
		at = ar
		goto v
	}
	N = ar
	O = bl
aC:
	dn = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dn != ap {
		goto j
	}
	if O == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	do = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bm != do {
		goto j
	}
	dp = Fn28009(m, O+16, w+16, bm)
	a = m.M
	if dp == 0 {
		at = N
		goto v
	}
j:
	bn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bn == -1 {
		goto aD
	}
	as = bn + aq
	bo = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if bo != w {
		N = as
		O = bo
		goto aC
	}
	at = as
v:
	au = at
w:
	bp = base.B2i32(ai != 0)
	if ao != 0 {
		goto aE
	}
	av = bp
aF:
	if au != 0 {
		goto aG
	}
	bq = av
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bq
	goto aa
ap:
	c4 = Fn11774(m, u)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ad = c5
	goto aq
ar:
	ai = 0
	goto s
at:
	ai = 0
	goto s
au:
	dc = Fn11774(m, v)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aj = dd
	goto av
aw:
	ao = 0
	goto u
ay:
	ao = 0
	goto u
az:
	dk = Fn11774(m, w)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ap = dl
	goto aA
aB:
	au = 0
	goto w
aD:
	au = 0
	goto w
aE:
	av = bp | 2
	goto aF
aG:
	bq = av | 4
	goto aH
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = i
	dL = *(*int64)(unsafe.Add(a, _consts[61]))
	dM = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dL + dM
	goto ac
C:
	bs = int32(dN)
	m.G0 = b
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = b + 12
	bv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bv == 0 {
		goto x
	}
	if bu == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dD == bu {
		goto aI
	}
	ay = 0
aJ:
	if ay != 0 {
		goto aK
	}
	Fn12165(m, ax, bt)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ay = bv
	goto aJ
aK:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aA = ay
	A = dE
	j = dI
	k = dF
	aB = bt
	l = dH
	n = dG
	o = dO
	goto y
}
func Fn4884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a6, b, a7, ad, a8, ae, af, F, a9, ba, ag, G, bb, bc, ah, H int32
	var bd, be, k, I, J, i, g, K, bf, bg, bh, d, e, bi, ai, aj int32
	var ak, bj, al, am, bk, bl, an, ao, ap, v, w, bm, aq, ar, q, L int32
	var bn, bo, bp, bq, br, as, at, x, au, av, aw, l, n, bs, ax, ay int32
	var bt, j, N, bu, bv, bw, bx, h, by, O, az, aA, y, bz, aB, aC int32
	var aD, aE, aF, bA, bB, bC, aG, P, bD, bE, bF, bG, bH, bI, r, bJ int32
	var bK, bL, bM, s, t, bN, aH, bO, bP, bQ, aI, bR, aJ, bS, z, aK int32
	var bT, f, Q, R, aL, S, p, T, u, aM, U, aN, aO, A, B, aP int32
	var aQ, bU, aR, aS, bV, bW, V, W, bX, aT, X, aU, C, D, bY, aV int32
	var bZ, b0, aW, Y, aX, Z, E, aa, b1, b2, aY, aZ, b3, ab, b4, b5 int32
	var b6, b7, b8, b9, o, ca, cb, cc, cd, ce, cf, a0, a1, cg, ch, ci int32
	var cj, ck, a2, cl, cm, cn, co, cp, cq, cr, ac, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, a3, cH, cI, cJ, cK, cL int32
	var cM, a4, a5, cN, cO, cP, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bb, bd, bm, bw, bB, bE, bV, b1, b4, cj, co, cz, cJ
	a6 = m.G0
	b = a6 - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l1
	if l2 != 0 {
		goto x
	}
	ad = 0
y:
	if l4 != 0 {
		goto z
	}
A:
	if l2 == 0 {
		goto p
	}
	if l5 == 0 {
		goto p
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ae = base.B2i32(a8 == 47)
	af = l2 - ae
	if uint32(af) < 5 {
		goto q
	}
	F = l1 + ae
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(F+4))))
	if a9^1634234414|(ba^114) != 0 {
		goto q
	}
	if af == 5 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if ag == 47 {
		goto g
	}
	if ag == 92 {
		goto g
	}
	k = base.B2i32(l3 != 0)
h:
	I = b + 332
	J = b + 328
	i = b + 324
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	switch K - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
i:
	d = g
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(e) <= 91 {
		goto D
	}
	if 236 < uint32(e) {
		goto E
	}
	if 193 < uint32(e) {
		goto F
	}
	if e == 92 {
		goto G
	}
	if base.I32_extend8_s(e) < 0 {
		goto c
	}
j:
	d = d + 1
	goto d
x:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	ad = base.B2i32(a7 == 47)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto A
a:
	m.G0 = b + 336
	return c
q:
	k = base.B2i32(l3 != 0)
	goto h
p:
	ah = base.B2i32(l3 != 0)
	if l2 != 0 {
		k = ah
		goto h
	}
	if l3 != 0 {
		k = ah
		goto h
	}
	H = 0
	if l4 == H {
		c = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1
	bd = Fn11852(m, l4, 4096, 8391942, b+160)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	c = H
	goto a
g:
	G = 0
	if l4 == G {
		c = G
		goto a
	}
	bb = Fn11852(m, l4, 4096, 8478279, 0)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		c = G
		goto a
	}
b:
	return 0
e:
	if 2 <= uint32(j) {
		goto H
	}
	h = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if by&8 != 0 {
		c = h
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ad != 0 {
		goto I
	}
	aA = O
J:
	y = l0 + 36
	bz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aB = Fn11258(m, y, bz, aA)
	a = m.M
	if aB != 0 {
		goto K
	}
	if k == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bI = Fn11258(m, l0+80, bG, bH)
	a = m.M
	if bI == 0 {
		goto r
	}
	r = Fn9498(m, 1, 112)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(r)+106)))
	bL = bK | 40
	*(*uint16)(unsafe.Add(a, uint32(r)+106)) = uint16(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+332))
	s = *(*int32)(unsafe.Add(a, uint32(b)+328))
	t = Fn9490(m, s&-8+24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aH = t + 16
	if s != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = t
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aH))) = uint8(bO)
	c = r
	goto a
C:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bg != 46 {
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bh != 46 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 8871361
	j = 3
	goto e
B:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bf != 46 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 8871333
	j = 4
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8602078
	j = 7
	goto e
c:
	goto N
s:
	ay = ax + d
	bt = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	if -64 <= bt {
		goto c
	}
	d = ay + 2
	goto d
k:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= bs {
		goto c
	}
	ax = 2
	goto s
l:
	ax = 1
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	j = l
	goto e
O:
	as = 4
	at = 8871333
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if x == 0 {
		l = as
		n = at
		goto f
	}
	if uint32(x) < 46 {
		d = q
		goto d
	}
	if x != 46 {
		goto P
	}
	au = 3
	av = 8871361
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aw == 47 {
		l = au
		n = av
		goto f
	}
	if aw != 0 {
		d = q
		goto d
	}
	l = au
	n = av
	goto f
Q:
	br = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= br {
		goto c
	}
	goto k
R:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((bq+112)&255) {
		goto c
	}
	goto k
S:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= bp {
		goto c
	}
	goto l
t:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= bo {
		goto c
	}
	goto l
T:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= bn {
		goto c
	}
	d = d + 2
	goto d
U:
	q = d + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(L) < 46 {
		d = q
		goto d
	}
	if L == 46 {
		goto O
	}
	if 48 <= uint32(L) {
		d = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 8740366
	j = 2
	goto e
V:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bl == 47 {
		goto W
	}
	v = g
	w = K
X:
	bm = base.B2i32(v^-1+(d+1) == w)
	if v^-1+(d+1) == w {
		goto Y
	}
	aq = 8602078
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if v^-1+(d+1) == w {
		goto aa
	}
	ar = 7
ab:
	j = ar
	goto e
E:
	if uint32(e) <= 240 {
		goto ac
	}
	if uint32(e) < 244 {
		goto Q
	}
	al = 7
	am = 8602078
	if e != 244 {
		l = al
		n = am
		goto f
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= bk {
		l = al
		n = am
		goto f
	}
	goto k
F:
	if uint32(e) < 224 {
		goto T
	}
	if e != 224 {
		goto t
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bj&224 != 160 {
		goto c
	}
	goto l
D:
	if uint32(e) <= 41 {
		goto ad
	}
	if uint32(e) <= 47 {
		goto ae
	}
	if e != 63 {
		goto j
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bi == 47 {
		goto af
	}
	aj = g
ag:
	*(*int32)(unsafe.Add(a, uint32(J))) = aj ^ -1 + (d + 1)
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	j = ak
	goto e
ad:
	if uint32(e) <= 12 {
		goto ah
	}
	if uint32(e) < 26 {
		goto c
	}
	goto j
ah:
	if e == 0 {
		goto V
	}
	goto c
ae:
	switch e - 42 {
	case 0:
		l = 6
		n = 8620522
		goto f
	default:
		goto j
	case 5:
		goto U
	}
af:
	ai = g + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	aj = ai
	goto ag
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8740355
	j = 5
	goto e
ac:
	switch e - 237 {
	case 0:
		goto S
	default:
		goto t
	case 3:
		goto R
	}
W:
	an = 1
	ao = K - an
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	ap = g + an
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	v = ap
	w = ao
	goto X
Y:
	aq = 0
	goto Z
aa:
	ar = 1
	goto ab
P:
	if 48 <= uint32(x) {
		d = q
		goto d
	}
	l = as
	n = at
	goto f
H:
	N = 0
	if l4 == N {
		c = N
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = Fn11852(m, l4, 4096, 8564120, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	c = N
	goto a
I:
	if uint32(O) < 2 {
		c = h
		goto a
	}
	az = O - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = az
	aA = az
	goto J
K:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+106)))
	if aD&4 != 0 {
		c = h
		goto a
	}
	aE = 0
	aF = base.B2i32(aD&8 == aE)
	if k|aF == aE {
		goto ai
	}
	aG = base.B2i32(l3 == 2) & aF
	if aG != 0 {
		goto aj
	}
	P = aC
ak:
	if l4 == 0 {
		c = P
		goto a
	}
	if aG == 0 {
		c = P
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = Fn11852(m, l4, 4096, 8396169, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	c = 0
	goto a
ai:
	if l4 == 0 {
		c = h
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = Fn11852(m, l4, 4096, 8396237, b+144)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	c = h
	goto a
aj:
	P = 0
	goto ak
r:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if bP&8 != 0 {
		c = h
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if bQ == 0 {
		c = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if aI == 0 {
		c = h
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+328))
	z = bR + 20
	aK = aI * 24
al:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(z-12))))
	if bT == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(bS) <= uint32(Q) {
		goto m
	}
	R = f + 16
	if Q == 0 {
		goto am
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aL == 0 {
		goto an
	}
	S = f + 17
	p = aJ
	T = Q - 1
	u = aL
ao:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if u != aM {
		A = p
		B = u
		goto n
	}
	if aM == 0 {
		A = p
		B = u
		goto n
	}
	if T == 0 {
		A = p
		B = u
		goto n
	}
	U = 1
	aN = p + U
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aO != 0 {
		S = S + U
		p = aN
		T = T - U
		u = aO
		goto ao
	}
	A = aN
	B = 0
n:
	aP = A
	aQ = B
ap:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aR = aQ - bU
aq:
	if aR != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS == 0 {
		goto ar
	}
	V = aS
as:
	W = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(W+(bX|V)<<2)))
	if aT == -1 {
		goto at
	}
	X = aT + W
	aU = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aU == f {
		Z = X
		goto u
	}
	C = X
	D = aU
au:
	bY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bY != V {
		goto o
	}
	if D == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aV != bZ {
		goto o
	}
	b0 = Fn28009(m, D+16, f+16, aV)
	a = m.M
	if b0 == 0 {
		Z = C
		goto u
	}
o:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aW == -1 {
		goto av
	}
	Y = aW + W
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aX != f {
		C = Y
		D = aX
		goto au
	}
	Z = Y
u:
	E = Z
v:
	if E == 0 {
		goto aw
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	if aZ != 0 {
		goto ax
	}
ay:
	ab = 0
	if l4 == ab {
		c = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	b4 = Fn11852(m, l4, 4096, 8739219, b+32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	c = ab
	goto a
L:
	base.MemoryCopy(m, aH, bM, s)
	goto M
az:
	cN = *(*int32)(unsafe.Add(a, uint32(a3)))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9443(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	c = cN
	goto a
m:
	a4 = 24
	a5 = aK - a4
	if a5 != 0 {
		z = z + a4
		aK = a5
		goto al
	}
	c = h
	goto a
am:
	aR = 0
	goto aq
an:
	aP = aJ
	aQ = 0
	goto ap
ar:
	bV = Fn11774(m, f)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = bW
	goto as
at:
	E = 0
	goto v
av:
	E = 0
	goto v
aw:
	aa = 0
	if l4 == aa {
		c = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	b1 = Fn11852(m, l4, 4096, 8445810, b+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	c = aa
	goto a
aA:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6 + b7
	b8 = Fn11852(m, b+320, 4096, 8559703, b+112)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	o = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cb = Fn9266(m, ca, o, b+176, o)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if cb != 0 {
		goto aB
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a0 = cf & 16384
	a1 = 0
	if k|base.B2i32(a0 == a1) == a1 {
		goto aC
	}
	a2 = 0
	if k^1|base.B2i32(a0 != a2) == a2 {
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ac = Fn9500(m, cq, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+328))
	cv = Fn4880(m, l0, ct, b8, ac, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv != 0 {
		goto aE
	}
	Fn9443(m, ac)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	a3 = Fn11258(m, y, cF, cG)
	a = m.M
	if a3 != 0 {
		goto az
	}
	if l4 != 0 {
		goto aF
	}
w:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9443(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	c = 0
	goto a
ax:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+106)))
	if b3&16 != 0 {
		goto aA
	}
	goto ay
aB:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9443(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	c = o
	goto a
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9443(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if l4 == 0 {
		c = o
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = Fn11852(m, l4, 4096, 8396237, b+96)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	c = o
	goto a
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9443(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if l4 == 0 {
		c = o
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	co = Fn11852(m, l4, 4096, 8396169, b+48)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	c = o
	goto a
aE:
	if l4 != 0 {
		goto aG
	}
aH:
	Fn9443(m, ac)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9443(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	c = 0
	goto a
aG:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	cz = Fn11852(m, l4, 4096, 8904804, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	goto aH
aF:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	cJ = Fn11852(m, l4, 4096, 8904715, b - -64)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	goto w
	goto w
}
func Fn9375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ay = *(*int32)(unsafe.Add(a, _consts[70]))
	k = *(*int32)(unsafe.Add(a, uint32(l0+ay<<2+132)))
	if k != 0 {
		goto r
	}
	i = B
s:
	h = j & (l1 << 28 >> 31)
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	aA = Fn27970(m, 10, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto t
	}
	aG = Fn27978(m, 8676231, 6, 1, b)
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
	aK = Fn27967(m, b, 8951942, c+224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aM
	aO = Fn27967(m, b, 8951629, c+208)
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
	aV = Fn27978(m, 8778609, 11, 1, b)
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
	aZ = Fn27978(m, 8401072, 11, 1, b)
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
	a9 = Fn27978(m, 9346527, 2, 1, b)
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
	be = Fn27967(m, b, 9304275, c+160)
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
	br = Fn27978(m, 9296929, 7, 1, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn9370(m, l0, j, p, 8, p, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn27970(m, 10, b)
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
	dS = Fn27978(m, 9339100, 13, 1, b)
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
	dX = Fn27967(m, b, 9292109, c - -64)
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
	ed = Fn27978(m, 9339114, 17, 1, b)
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
	ei = Fn27967(m, b, 8430155, c+48)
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
	en = Fn27978(m, 9227322, 3, 1, b)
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
	es = Fn27978(m, 9227322, 3, 1, b)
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
	ex = Fn27978(m, 9344780, 4, 1, b)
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
	aC = Fn27967(m, b, 8561973, c+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
n:
	aE = Fn27971(m, w+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aQ
	aR = Fn27967(m, b, 8951615, c+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto v
w:
	aT = Fn27978(m, 8970194, 9, 1, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto x
y:
	aX = Fn27978(m, 8401159, 9, 1, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto z
A:
	a1 = Fn27978(m, 8837053, 13, 1, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto B
C:
	a3 = Fn27978(m, 8522892, 10, 1, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto D
E:
	a5 = Fn27978(m, 8471317, 15, 1, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto F
G:
	a7 = Fn27978(m, 8712579, 16, 1, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l2
	bb = Fn27967(m, b, 9345321, c+176)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto J
K:
	bg = Fn27978(m, 9293251, 14, 1, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	Fn9371(m, bi, bj, int32(uint32(bk&2)>>1), l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn9372(m, k+76)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn27970(m, 10, b)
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
	c0 = Fn27978(m, 9339100, 13, 1, b)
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
	c5 = Fn27967(m, b, 9292109, c+144)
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
	dl = Fn27978(m, 9339114, 17, 1, b)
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
	ds = Fn27967(m, b, 8430420, c+128)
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
	dz = Fn27978(m, 9227322, 3, 1, b)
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
	dG = Fn27978(m, 9227322, 3, 1, b)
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
	dN = Fn27978(m, 9344780, 4, 1, b)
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
	Fn9376(m, g, l, l1)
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
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	x = l * 56
	d = H
aw:
	bC = Fn27978(m, 9300049, 5, 1, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn9370(m, l0, h, bE, 0, bF, l1)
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
	bZ = Fn27967(m, e, 9260248, f+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn9370(m, l0, h, b2, 0, b3, l1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn27978(m, 9273731, 2, 1, e)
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
	cN = *(*int32)(unsafe.Add(a, _consts[71]))
	cO = Fn27978(m, 9109506, 5, 1, cN)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn9371(m, cQ, cR, 1, l1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
b:
	cT = Fn27978(m, 9346527, 2, 1, e)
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
	Fn9374(m, l0, q, z, l1, j)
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
	bH = Fn27978(m, 9260234, 7, 1, e)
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
	Fn9370(m, l0, h, bM, 0, bN, l1)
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
	bR = Fn27978(m, 9299655, 2, 1, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+y)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Fn9370(m, l0, h, bU, 0, bV, l1)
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
	ca = Fn27978(m, 9116008, 6, 1, e)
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
	cf = Fn27970(m, 91, e)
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
	cv = Fn27967(m, e, 9299336, f+80)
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
	cL = Fn27967(m, e, 9007556, f+32)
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
	cd = Fn27970(m, 126, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto aE
aF:
	ci = Fn27978(m, 9299343, 6, 1, e)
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
	Fn9370(m, l0, h, L, O, N, l1)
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
	cs = Fn27978(m, 9299345, 4, 1, e)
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
	cm = Fn27967(m, e, 8963150, f+48)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn27978(m, 9299345, 4, 1, e)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0 - r
	cq = Fn27967(m, e, 8963084, f - -64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aN
aH:
	cy = Fn27978(m, 9007658, 3, 1, e)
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
	Fn9370(m, l0, h, P, R, Q, l1)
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
	cI = Fn27970(m, 93, e)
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
	cC = Fn27967(m, e, 8963150, f)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn27970(m, 93, e)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0 - s
	cG = Fn27967(m, e, 8963084, f+16)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aS
al:
	dh = Fn27978(m, 9345043, 6, 1, b)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto e
ak:
	df = Fn27978(m, 9345738, 7, 1, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto e
aj:
	dd = Fn27978(m, 9345952, 10, 1, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto e
ai:
	db = Fn27978(m, 9345429, 7, 1, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto e
ah:
	c9 = Fn27978(m, 9345418, 10, 1, b)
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
	dx = Fn27967(m, b, 8430413, c+112)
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
	dE = Fn27967(m, b, 8430413, c+96)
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
	dL = Fn27967(m, b, 9304235, c+80)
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
	Fn9374(m, l0, 0, A, l1, j)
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
	d9 = Fn27978(m, 9345043, 6, 1, b)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto c
U:
	d7 = Fn27978(m, 9345738, 7, 1, b)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto c
T:
	d5 = Fn27978(m, 9345952, 10, 1, b)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto c
S:
	d3 = Fn27978(m, 9345429, 7, 1, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto c
R:
	d1 = Fn27978(m, 9345418, 10, 1, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as
	el = Fn27967(m, b, 8430148, c+32)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	eq = Fn27967(m, b, 8430148, c+16)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	ev = Fn27967(m, b, 9304227, c)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn13049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d7 = Fn12689(m, 8389274)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = Fn12703(m, d7, aL)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cc = Fn12703(m, d9, 8389020)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if I == 0 {
		ce = cc
		goto k
	}
	ec = Fn12703(m, cc, I)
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
	Fn13006(m, g+12, l0, ca)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cg = Fn12703(m, eh, 8650698)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cg
	ch = Fn12703(m, cg, 9344683)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ch
	Z = 0
	Fn12997(m, l0, 1, 3086, ca, Z, ch, cf, Z, Z, Z)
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
	dY = *(*int32)(unsafe.Add(a, _consts[72]))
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
	do = *(*int32)(unsafe.Add(a, _consts[73]))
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
	ds = *(*int32)(unsafe.Add(a, _consts[73]))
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
	dk = Fn13132(m, l0, e, f)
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
	cP = Fn13049(m, l0, h, h+40, bb, 0)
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
	Fn12994(m, l0, 8537768, 8882067)
	a = m.M
	cB = m.ExcPending
	if cB == 0 {
		d = -1
		goto c
	}
a:
	return 0
at:
	cC = *(*int32)(unsafe.Add(a, _consts[73]))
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
	A = Fn13117(m, l0, cR, 21, af)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if A == 0 {
		goto aE
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = Fn13132(m, l0, A, cU)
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
	dh = Fn13132(m, l0, e, f)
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
	Fn13013(m, l0, c7, 1793, 2, ao, ao, ao, 9342724, g)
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
	df = *(*int32)(unsafe.Add(a, _consts[73]))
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
	dN = *(*int32)(unsafe.Add(a, _consts[72]))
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
	dv = *(*int32)(unsafe.Add(a, _consts[73]))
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
	Fn12269(m, U, U, U, 16, U)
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
	Fn12269(m, V, V, V, 16, V)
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
	ee = Fn12703(m, ce, 9247502)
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
	el = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[el].(func(*base.Module, int32))(m, ci)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto G
H:
	en = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[en].(func(*base.Module, int32))(m, aN)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto I
J:
	ep = *(*int32)(unsafe.Add(a, _consts[73]))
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
func Fn16611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn16863(m, l2)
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
	D = Fn16512(m, W)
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
	Fn15026(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn15027(m, 8978838, 109, 8704806)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	cT = 0
	Fn15028(m, 34, 524303, cT, cT)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	z = C
	A = K
	B = D
e:
	Fn16527(m, z, 9610)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	Fn16527(m, B, 10463)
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
	Fn15026(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn15027(m, 8978838, 103, 8704806)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a3 = 0
	Fn15028(m, 34, 524322, a3, a3)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a1 = K
	a2 = aq
	goto q
x:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 10461
	goto y
z:
	if 0 < W {
		goto A
	}
	cQ = C
	cR = K
	cS = D
B:
	Fn16527(m, cQ, 9610)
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
	Fn15026(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn15027(m, 8978838, 117, 8704806)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a4 = 0
	Fn15028(m, 34, 134, a4, a4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(b))) = 9156747
	Fn15024(m, 4, b)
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
	db = Fn28015(m, L, 8746307)
	a = m.M
	if db == 0 {
		goto H
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dc == 64 {
		goto I
	}
	aS = Fn16138(m, L, 0)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if aS == 0 {
		goto J
	}
	aT = Fn14198(m, 23552452)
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
	ge = Fn16524(m, ap, aW)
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
	Fn14193(m, aW, 23552452)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	Fn15027(m, 8978838, 155, 8704806)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cK = 0
	Fn15028(m, 34, 524303, cK, cK)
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
	Fn14193(m, u, 23552452)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	Fn16605(m, s, t)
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
	Fn15026(m)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	Fn15027(m, 8978838, 176, 8653878)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cL = 0
	Fn15028(m, 34, 524301, cL, cL)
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
	t = Fn16604(m, s, L+1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if t == 0 {
		goto N
	}
	u = Fn14198(m, 23552452)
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
	Fn16605(m, s, t)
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
	Fn15026(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15027(m, 8978838, 130, 8704806)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	Fn15028(m, 34, 135, 8580673, b+16)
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
	dn = Fn28015(m, ar, 8606171)
	a = m.M
	if dn == 0 {
		goto W
	}
	a9 = 9042622
	ba = Fn28022(m, a9)
	a = m.M
	bb = Fn28025(m, ar, a9, ba)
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
	bm = 8874154
	bn = Fn28022(m, bm)
	a = m.M
	bo = Fn28025(m, bl, bm, bn)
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
	Fn15026(m)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	Fn15027(m, 8978838, 242, 8653878)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cB = 0
	Fn15028(m, 34, 138, cB, cB)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+180))) = fW
	*(*int32)(unsafe.Add(a, uint32(b+176))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 9158795
	Fn15024(m, 6, b+160)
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
	a7 = Fn16138(m, do, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if a7 != 0 {
		goto af
	}
	Fn15026(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn15027(m, 8978838, 185, 8653878)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	a8 = 0
	Fn15028(m, 34, 110, a8, a8)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	du = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = dv
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9158795
	Fn15024(m, 6, b+32)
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
	O = Fn14198(m, 23552520)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if O == 0 {
		goto ai
	}
	dD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dE = Fn16524(m, dD, O)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		goto aj
	}
	bg = Fn16134(m, 164)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg == 0 {
		goto ak
	}
	at = Fn14153(m, 22)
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
	dS = Fn28022(m, bj)
	a = m.M
	dT = Fn14148(m, at, bj, dS)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn15027(m, 8978838, 213, 8653878)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bk = 0
	Fn15028(m, 34, 524301, bk, bk)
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
	as = Fn16511(m)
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
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 10462
	goto an
ai:
	Fn15026(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn15027(m, 8978838, 195, 8653878)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	be = 0
	Fn15028(m, 34, 524301, be, be)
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
	Fn14193(m, O, 23552520)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn15027(m, 8978838, 200, 8653878)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bf = 0
	Fn15028(m, 34, 524303, bf, bf)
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
	Fn15026(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn15027(m, 8978838, 204, 8653878)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bh = 0
	Fn15028(m, 34, 786691, bh, bh)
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
	Fn15026(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn15027(m, 8978838, 208, 8653878)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bi = 0
	Fn15028(m, 34, 524301, bi, bi)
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
	v = Fn16604(m, s, br+1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if v == 0 {
		goto ap
	}
	E = Fn14198(m, 23552520)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if E == 0 {
		goto aq
	}
	bv = Fn16134(m, 165)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv == 0 {
		goto ar
	}
	x = Fn14198(m, 23552600)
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
	Fn15026(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn15027(m, 8978838, 383, 8654006)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cx = 0
	Fn15028(m, 34, 142, cx, cx)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
d:
	Fn14193(m, E, 23552520)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn16605(m, s, v)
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
	Fn15026(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn15027(m, 8978838, 219, 8653878)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bs = 0
	Fn15028(m, 34, 137, bs, bs)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+148))) = d4
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9158795
	Fn15024(m, 6, b+128)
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
	Fn15026(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn15027(m, 8978838, 225, 8653878)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bt = 0
	Fn15028(m, 34, 135, bt, bt)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ec
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9158795
	Fn15024(m, 6, b - -64)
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
	Fn16605(m, s, v)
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
	fL = Fn16524(m, cz, E)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL != 0 {
		goto h
	}
	Fn14193(m, E, 23552520)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn15027(m, 8978838, 238, 8653878)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cA = 0
	Fn15028(m, 34, 524303, cA, cA)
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
	Fn15026(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn15027(m, 8978838, 303, 8654006)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bu = 0
	Fn15028(m, 34, 524301, bu, bu)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto d
ar:
	Fn15026(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn15027(m, 8978838, 307, 8654006)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bw = 0
	Fn15028(m, 34, 786691, bw, bw)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto d
as:
	Fn15026(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn15027(m, 8978838, 311, 8654006)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bx = 0
	Fn15028(m, 34, 524301, bx, bx)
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
	eu = Fn28015(m, au, 8436357)
	a = m.M
	if eu == 0 {
		goto aC
	}
	eO = Fn28015(m, au, 8656603)
	a = m.M
	if eO == 0 {
		goto aD
	}
	e0 = Fn28015(m, au, 8521166)
	a = m.M
	if e0 == 0 {
		goto aE
	}
	Fn15026(m)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	Fn15027(m, 8978838, 376, 8654006)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cu = 0
	Fn15028(m, 34, 138, cu, cu)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9156747
	Fn15024(m, 4, b+112)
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
	bA = Fn28014(m, f, bz)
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
	aL = Fn14153(m, g)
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
	eI = Fn28022(m, aM)
	a = m.M
	eJ = Fn14148(m, aL, aM, eI)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn15027(m, 8978838, 329, 8654006)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cc = 0
	Fn15028(m, 34, 524301, cc, cc)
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
	b4 = 9097338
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
	bX = 9114161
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
	bQ = 9097258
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
	bJ = 8759074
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
	bC = 9163081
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
	Fn15026(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn15027(m, 8978838, 322, 8654006)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cb = 0
	Fn15028(m, 34, 524301, cb, cb)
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
	eU = Fn28022(m, aO)
	a = m.M
	eV = Fn14148(m, cg, aO, eU)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	Fn15027(m, 8978838, 349, 8654006)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ch = 0
	Fn15028(m, 34, 524301, ch, ch)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto d
a7:
	aN = Fn14198(m, 23552680)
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
	Fn15026(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn15027(m, 8978838, 337, 8654006)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ce = 0
	Fn15028(m, 34, 524301, ce, ce)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto d
t:
	Fn16527(m, k, 9610)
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
	aP = Fn14198(m, 23552680)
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
	k = Fn16863(m, cl)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if k != 0 {
		goto bc
	}
bd:
	Fn15026(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Fn15027(m, 8978838, 366, 8654006)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cn = 0
	Fn15028(m, 34, 141, cn, cn)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 9156747
	Fn15024(m, 4, b+96)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	Fn16527(m, k, 9610)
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
	aQ = Fn16859(m, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if aQ == 0 {
		goto bi
	}
	fm = Fn16524(m, ff, aQ)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		goto bj
	}
	Fn14151(m, aQ)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cr = 524303
	cs = 409
bk:
	Fn15026(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn15027(m, 8978838, cs, 8523356)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ct = 0
	Fn15028(m, 34, cr, ct, ct)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn16527(m, k, 9610)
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
	Fn15026(m)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	Fn15027(m, 8978838, 358, 8654006)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cj = 0
	Fn15028(m, 34, 524301, cj, cj)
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
	ao = Fn16511(m)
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
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 10462
	goto bq
ad:
	cD = -1
	goto ae
S:
	Fn15026(m)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn15027(m, 8978838, 248, 8653878)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	cE = 0
	Fn15028(m, 34, 139, cE, cE)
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
	Fn15026(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn15027(m, 8978838, 140, 8704806)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f7
	Fn15028(m, 34, 110, 8580673, b+192)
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
	Fn14113(m, aS)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	Fn15027(m, 8978838, 148, 8704806)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cF = 0
	Fn15028(m, 34, 524301, cF, cF)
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
func Fn17413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	P = x ^ bA
	Q = 14
	s = 1020
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&s)+uint32(_consts[75])))
	R = 22
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(R)%32))&s)+uint32(_consts[76])))
	S = 6
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&s)+uint32(_consts[77])))
	T = 255
	bE = *(*int32)(unsafe.Add(a, uint32(P&T<<(uint(N)%32))+uint32(_consts[78])))
	aK = bB ^ bC ^ bD ^ bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aM = bF<<(uint(K)%32) | aL<<(uint(O)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	y = aM | (ap | bG<<(uint(B)%32))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	U = y ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(Q)%32))&s)+uint32(_consts[75])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(R)%32))&s)+uint32(_consts[76])))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(S)%32))&s)+uint32(_consts[77])))
	bL = *(*int32)(unsafe.Add(a, uint32(U&T<<(uint(N)%32))+uint32(_consts[78])))
	aN = bI ^ bJ ^ bK ^ bL
	aO = aK ^ aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aQ = bM<<(uint(K)%32) | aP<<(uint(O)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	z = aQ | (aq | bN<<(uint(B)%32))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	V = z ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&s)+uint32(_consts[75])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(R)%32))&s)+uint32(_consts[76])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&s)+uint32(_consts[77])))
	bS = *(*int32)(unsafe.Add(a, uint32(V&T<<(uint(N)%32))+uint32(_consts[78])))
	aR = bP ^ bQ ^ bR ^ bS
	aS = aO ^ aR
	aT = -16711936
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aV = bT<<(uint(K)%32) | aU<<(uint(O)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	A = aV | (ar | bU<<(uint(B)%32))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	W = A ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Q)%32))&s)+uint32(_consts[75])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&s)+uint32(_consts[76])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&s)+uint32(_consts[77])))
	bZ = *(*int32)(unsafe.Add(a, uint32(W&T<<(uint(N)%32))+uint32(_consts[78])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	Z = b1 ^ e
	C = 14
	b = 1020
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(C)%32))&b)+uint32(_consts[78])))
	D = 22
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(D)%32))&b)+uint32(_consts[77])))
	E = 6
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&b)+uint32(_consts[76])))
	F = 255
	G = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(Z&F<<(uint(G)%32))+uint32(_consts[75])))
	a8 = b2 ^ b3 ^ b4 ^ b5
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	aa = b6 ^ d
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(C)%32))&b)+uint32(_consts[78])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(D)%32))&b)+uint32(_consts[77])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&b)+uint32(_consts[76])))
	ca = *(*int32)(unsafe.Add(a, uint32(aa&F<<(uint(G)%32))+uint32(_consts[75])))
	a9 = b7 ^ b8 ^ b9 ^ ca
	ba = a8 ^ a9
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	ab = cb ^ k
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(C)%32))&b)+uint32(_consts[78])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(D)%32))&b)+uint32(_consts[77])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&b)+uint32(_consts[76])))
	cf = *(*int32)(unsafe.Add(a, uint32(ab&F<<(uint(G)%32))+uint32(_consts[75])))
	bb = cc ^ cd ^ ce ^ cf
	aD = ba ^ bb
	ac = 16
	ad = -16711936
	H = 8
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	ae = cg ^ l
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(C)%32))&b)+uint32(_consts[78])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(D)%32))&b)+uint32(_consts[77])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&b)+uint32(_consts[76])))
	ck = *(*int32)(unsafe.Add(a, uint32(ae&F<<(uint(G)%32))+uint32(_consts[75])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	af = p ^ cl
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(C)%32))&b)+uint32(_consts[75])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(D)%32))&b)+uint32(_consts[76])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&b)+uint32(_consts[77])))
	cp = *(*int32)(unsafe.Add(a, uint32(af&F<<(uint(G)%32))+uint32(_consts[78])))
	bm = cm ^ cn ^ co ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	ag = q ^ cq
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(C)%32))&b)+uint32(_consts[75])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(D)%32))&b)+uint32(_consts[76])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&b)+uint32(_consts[77])))
	cu = *(*int32)(unsafe.Add(a, uint32(ag&F<<(uint(G)%32))+uint32(_consts[78])))
	bn = cr ^ cs ^ ct ^ cu
	bo = bm ^ bn
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	ah = n ^ cv
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(C)%32))&b)+uint32(_consts[75])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(D)%32))&b)+uint32(_consts[76])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&b)+uint32(_consts[77])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah&F<<(uint(G)%32))+uint32(_consts[78])))
	bp = cw ^ cx ^ cy ^ cz
	bq = bo ^ bp
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	ai = o ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(C)%32))&b)+uint32(_consts[75])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(D)%32))&b)+uint32(_consts[76])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&b)+uint32(_consts[77])))
	cE = *(*int32)(unsafe.Add(a, uint32(ai&F<<(uint(G)%32))+uint32(_consts[78])))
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
func Fn17516(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	f = 24
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32)))+uint32(_consts[90]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A&c)+uint32(_consts[90]))))
	o = a4<<(uint(g)%32) | a5<<(uint(f)%32) | a6<<(uint(e)%32) | a7
	d = 2
	k = 10
	l = 18
	aB = int32(uint32((az^base.I32_rotr(az, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(az, e) ^ base.I32_rotl(o, d) ^ base.I32_rotl(o, k) ^ base.I32_rotl(o, l) ^ base.I32_rotl(o, f) ^ o
	B = ay ^ a2 ^ z ^ aB
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32)))+uint32(_consts[90]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B&c)+uint32(_consts[90]))))
	p = a8<<(uint(g)%32) | a9<<(uint(f)%32) | ba<<(uint(e)%32) | bb
	aC = base.I32_rotl(p, d) ^ base.I32_rotl(p, k) ^ base.I32_rotl(p, l) ^ base.I32_rotl(p, f) ^ aP ^ p
	aQ = aC ^ aB
	C = z ^ a1 ^ aQ
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32)))+uint32(_consts[90]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C&c)+uint32(_consts[90]))))
	q = bc<<(uint(g)%32) | bd<<(uint(f)%32) | be<<(uint(e)%32) | bf
	D = base.I32_rotl(q, d) ^ base.I32_rotl(q, k) ^ base.I32_rotl(q, l) ^ base.I32_rotl(q, f) ^ ay ^ q
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E = aQ ^ bh ^ D
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32)))+uint32(_consts[90]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E&c)+uint32(_consts[90]))))
	r = bi<<(uint(g)%32) | bj<<(uint(f)%32) | bk<<(uint(e)%32) | bl
	F = base.I32_rotl(r, d) ^ base.I32_rotl(r, k) ^ base.I32_rotl(r, l) ^ base.I32_rotl(r, f) ^ z ^ r
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = D ^ bm ^ F ^ aC
	h = 22
	b = 1020
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&b)+uint32(_consts[91])))
	i = 14
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[92])))
	j = 6
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bq = *(*int32)(unsafe.Add(a, uint32(G&c<<(uint(d)%32))+uint32(_consts[94])))
	aD = bn ^ bo ^ bp ^ bq ^ aB
	H = D ^ bg ^ F ^ aD
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bu = *(*int32)(unsafe.Add(a, uint32(H&c<<(uint(d)%32))+uint32(_consts[94])))
	aE = br ^ bs ^ bt ^ bu ^ aC
	aR = aE ^ aD
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = bw ^ F ^ aR
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&b)+uint32(_consts[91])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bA = *(*int32)(unsafe.Add(a, uint32(I&c<<(uint(d)%32))+uint32(_consts[94])))
	J = bx ^ by ^ bz ^ bA ^ D
	K = aR ^ bv ^ J
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bE = *(*int32)(unsafe.Add(a, uint32(K&c<<(uint(d)%32))+uint32(_consts[94])))
	L = bB ^ bC ^ bD ^ bE ^ F
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	N = J ^ bG ^ L ^ aE
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bK = *(*int32)(unsafe.Add(a, uint32(N&c<<(uint(d)%32))+uint32(_consts[94])))
	aF = bH ^ bI ^ bJ ^ bK ^ aD
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	O = aF ^ (J ^ bL ^ L)
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bP = *(*int32)(unsafe.Add(a, uint32(O&c<<(uint(d)%32))+uint32(_consts[94])))
	aG = bM ^ bN ^ bO ^ bP ^ aE
	aS = aG ^ aF
	P = L ^ bF ^ aS
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bT = *(*int32)(unsafe.Add(a, uint32(P&c<<(uint(d)%32))+uint32(_consts[94])))
	Q = bQ ^ bR ^ bS ^ bT ^ J
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	R = bV ^ aS ^ Q
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bZ = *(*int32)(unsafe.Add(a, uint32(R&c<<(uint(d)%32))+uint32(_consts[94])))
	S = bW ^ bX ^ bY ^ bZ ^ L
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	T = Q ^ b0 ^ S ^ aG
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&b)+uint32(_consts[91])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(i)%32))&b)+uint32(_consts[92])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(j)%32))&b)+uint32(_consts[93])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T&c<<(uint(d)%32))+uint32(_consts[94])))
	aH = b1 ^ b2 ^ b3 ^ b4 ^ aF
	U = Q ^ bU ^ S ^ aH
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&b)+uint32(_consts[91])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(i)%32))&b)+uint32(_consts[92])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(j)%32))&b)+uint32(_consts[93])))
	b8 = *(*int32)(unsafe.Add(a, uint32(U&c<<(uint(d)%32))+uint32(_consts[94])))
	aI = b5 ^ b6 ^ b7 ^ b8 ^ aG
	aT = aI ^ aH
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	V = ca ^ S ^ aT
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(j)%32))&b)+uint32(_consts[93])))
	ce = *(*int32)(unsafe.Add(a, uint32(V&c<<(uint(d)%32))+uint32(_consts[94])))
	W = cb ^ cc ^ cd ^ ce ^ Q
	X = aT ^ b9 ^ W
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(i)%32))&b)+uint32(_consts[92])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(j)%32))&b)+uint32(_consts[93])))
	ci = *(*int32)(unsafe.Add(a, uint32(X&c<<(uint(d)%32))+uint32(_consts[94])))
	Y = cf ^ cg ^ ch ^ ci ^ S
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	Z = W ^ ck ^ Y ^ aI
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(j)%32))&b)+uint32(_consts[93])))
	co = *(*int32)(unsafe.Add(a, uint32(Z&c<<(uint(d)%32))+uint32(_consts[94])))
	aJ = cl ^ cm ^ cn ^ co ^ aH
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	aa = aJ ^ (W ^ cp ^ Y)
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(j)%32))&b)+uint32(_consts[93])))
	ct = *(*int32)(unsafe.Add(a, uint32(aa&c<<(uint(d)%32))+uint32(_consts[94])))
	aK = cq ^ cr ^ cs ^ ct ^ aI
	aU = aK ^ aJ
	ab = Y ^ cj ^ aU
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cx = *(*int32)(unsafe.Add(a, uint32(ab&c<<(uint(d)%32))+uint32(_consts[94])))
	ac = cu ^ cv ^ cw ^ cx ^ W
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	ad = cz ^ aU ^ ac
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cD = *(*int32)(unsafe.Add(a, uint32(ad&c<<(uint(d)%32))+uint32(_consts[94])))
	ae = cA ^ cB ^ cC ^ cD ^ Y
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	af = ac ^ cE ^ ae ^ aK
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cI = *(*int32)(unsafe.Add(a, uint32(af&c<<(uint(d)%32))+uint32(_consts[94])))
	aL = cF ^ cG ^ cH ^ cI ^ aJ
	ag = ac ^ cy ^ ae ^ aL
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag&c<<(uint(d)%32))+uint32(_consts[94])))
	aM = cJ ^ cK ^ cL ^ cM ^ aK
	aV = aM ^ aL
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	ah = cO ^ ae ^ aV
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cS = *(*int32)(unsafe.Add(a, uint32(ah&c<<(uint(d)%32))+uint32(_consts[94])))
	ai = cP ^ cQ ^ cR ^ cS ^ ac
	aj = aV ^ cN ^ ai
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj&c<<(uint(d)%32))+uint32(_consts[94])))
	ak = cT ^ cU ^ cV ^ cW ^ ae
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	al = ai ^ cY ^ ak ^ aM
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[91])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[92])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[93])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al&c<<(uint(d)%32))+uint32(_consts[94])))
	aN = cZ ^ c0 ^ c1 ^ c2 ^ aL
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	am = aN ^ (ai ^ c3 ^ ak)
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[91])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[92])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[93])))
	c7 = *(*int32)(unsafe.Add(a, uint32(am&c<<(uint(d)%32))+uint32(_consts[94])))
	aO = c4 ^ c5 ^ c6 ^ c7 ^ aM
	aW = aO ^ aN
	an = ak ^ cX ^ aW
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[91])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[92])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[93])))
	db = *(*int32)(unsafe.Add(a, uint32(an&c<<(uint(d)%32))+uint32(_consts[94])))
	ao = c8 ^ c9 ^ da ^ db ^ ai
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	ap = dd ^ aW ^ ao
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[91])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[92])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[93])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap&c<<(uint(d)%32))+uint32(_consts[94])))
	aq = de ^ df ^ dg ^ dh ^ ak
	ar = ao ^ dc ^ aq ^ aO
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(f)%32)))+uint32(_consts[90]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ar&c)+uint32(_consts[90]))))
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
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(f)%32)))+uint32(_consts[90]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(as&c)+uint32(_consts[90]))))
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
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(f)%32)))+uint32(_consts[90]))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(at&c)+uint32(_consts[90]))))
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
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(f)%32)))+uint32(_consts[90]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(au&c)+uint32(_consts[90]))))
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
func Fn17517(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	f = 24
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32)))+uint32(_consts[90]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A&c)+uint32(_consts[90]))))
	o = a4<<(uint(g)%32) | a5<<(uint(f)%32) | a6<<(uint(e)%32) | a7
	d = 2
	k = 10
	l = 18
	aB = int32(uint32((az^base.I32_rotr(az, g))&y)>>(uint(e)%32)) ^ base.I32_rotr(az, e) ^ base.I32_rotl(o, d) ^ base.I32_rotl(o, k) ^ base.I32_rotl(o, l) ^ base.I32_rotl(o, f) ^ o
	B = ay ^ a2 ^ z ^ aB
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32)))+uint32(_consts[90]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B&c)+uint32(_consts[90]))))
	p = a8<<(uint(g)%32) | a9<<(uint(f)%32) | ba<<(uint(e)%32) | bb
	aC = base.I32_rotl(p, d) ^ base.I32_rotl(p, k) ^ base.I32_rotl(p, l) ^ base.I32_rotl(p, f) ^ aP ^ p
	aQ = aC ^ aB
	C = z ^ a1 ^ aQ
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32)))+uint32(_consts[90]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C&c)+uint32(_consts[90]))))
	q = bc<<(uint(g)%32) | bd<<(uint(f)%32) | be<<(uint(e)%32) | bf
	D = base.I32_rotl(q, d) ^ base.I32_rotl(q, k) ^ base.I32_rotl(q, l) ^ base.I32_rotl(q, f) ^ ay ^ q
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	E = aQ ^ bh ^ D
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32)))+uint32(_consts[90]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E&c)+uint32(_consts[90]))))
	r = bi<<(uint(g)%32) | bj<<(uint(f)%32) | bk<<(uint(e)%32) | bl
	F = base.I32_rotl(r, d) ^ base.I32_rotl(r, k) ^ base.I32_rotl(r, l) ^ base.I32_rotl(r, f) ^ z ^ r
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	G = D ^ bm ^ F ^ aC
	h = 22
	b = 1020
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&b)+uint32(_consts[91])))
	i = 14
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[92])))
	j = 6
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bq = *(*int32)(unsafe.Add(a, uint32(G&c<<(uint(d)%32))+uint32(_consts[94])))
	aD = bn ^ bo ^ bp ^ bq ^ aB
	H = D ^ bg ^ F ^ aD
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bu = *(*int32)(unsafe.Add(a, uint32(H&c<<(uint(d)%32))+uint32(_consts[94])))
	aE = br ^ bs ^ bt ^ bu ^ aC
	aR = aE ^ aD
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	I = bw ^ F ^ aR
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&b)+uint32(_consts[91])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bA = *(*int32)(unsafe.Add(a, uint32(I&c<<(uint(d)%32))+uint32(_consts[94])))
	J = bx ^ by ^ bz ^ bA ^ D
	K = aR ^ bv ^ J
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bE = *(*int32)(unsafe.Add(a, uint32(K&c<<(uint(d)%32))+uint32(_consts[94])))
	L = bB ^ bC ^ bD ^ bE ^ F
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	N = J ^ bG ^ L ^ aE
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bK = *(*int32)(unsafe.Add(a, uint32(N&c<<(uint(d)%32))+uint32(_consts[94])))
	aF = bH ^ bI ^ bJ ^ bK ^ aD
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	O = aF ^ (J ^ bL ^ L)
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bP = *(*int32)(unsafe.Add(a, uint32(O&c<<(uint(d)%32))+uint32(_consts[94])))
	aG = bM ^ bN ^ bO ^ bP ^ aE
	aS = aG ^ aF
	P = L ^ bF ^ aS
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bT = *(*int32)(unsafe.Add(a, uint32(P&c<<(uint(d)%32))+uint32(_consts[94])))
	Q = bQ ^ bR ^ bS ^ bT ^ J
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	R = bV ^ aS ^ Q
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&b)+uint32(_consts[91])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[92])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[93])))
	bZ = *(*int32)(unsafe.Add(a, uint32(R&c<<(uint(d)%32))+uint32(_consts[94])))
	S = bW ^ bX ^ bY ^ bZ ^ L
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	T = Q ^ b0 ^ S ^ aG
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&b)+uint32(_consts[91])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(i)%32))&b)+uint32(_consts[92])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(j)%32))&b)+uint32(_consts[93])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T&c<<(uint(d)%32))+uint32(_consts[94])))
	aH = b1 ^ b2 ^ b3 ^ b4 ^ aF
	U = Q ^ bU ^ S ^ aH
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&b)+uint32(_consts[91])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(i)%32))&b)+uint32(_consts[92])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(j)%32))&b)+uint32(_consts[93])))
	b8 = *(*int32)(unsafe.Add(a, uint32(U&c<<(uint(d)%32))+uint32(_consts[94])))
	aI = b5 ^ b6 ^ b7 ^ b8 ^ aG
	aT = aI ^ aH
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	V = ca ^ S ^ aT
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(j)%32))&b)+uint32(_consts[93])))
	ce = *(*int32)(unsafe.Add(a, uint32(V&c<<(uint(d)%32))+uint32(_consts[94])))
	W = cb ^ cc ^ cd ^ ce ^ Q
	X = aT ^ b9 ^ W
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(i)%32))&b)+uint32(_consts[92])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(j)%32))&b)+uint32(_consts[93])))
	ci = *(*int32)(unsafe.Add(a, uint32(X&c<<(uint(d)%32))+uint32(_consts[94])))
	Y = cf ^ cg ^ ch ^ ci ^ S
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	Z = W ^ ck ^ Y ^ aI
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(j)%32))&b)+uint32(_consts[93])))
	co = *(*int32)(unsafe.Add(a, uint32(Z&c<<(uint(d)%32))+uint32(_consts[94])))
	aJ = cl ^ cm ^ cn ^ co ^ aH
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	aa = aJ ^ (W ^ cp ^ Y)
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(j)%32))&b)+uint32(_consts[93])))
	ct = *(*int32)(unsafe.Add(a, uint32(aa&c<<(uint(d)%32))+uint32(_consts[94])))
	aK = cq ^ cr ^ cs ^ ct ^ aI
	aU = aK ^ aJ
	ab = Y ^ cj ^ aU
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cx = *(*int32)(unsafe.Add(a, uint32(ab&c<<(uint(d)%32))+uint32(_consts[94])))
	ac = cu ^ cv ^ cw ^ cx ^ W
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	ad = cz ^ aU ^ ac
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cD = *(*int32)(unsafe.Add(a, uint32(ad&c<<(uint(d)%32))+uint32(_consts[94])))
	ae = cA ^ cB ^ cC ^ cD ^ Y
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	af = ac ^ cE ^ ae ^ aK
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cI = *(*int32)(unsafe.Add(a, uint32(af&c<<(uint(d)%32))+uint32(_consts[94])))
	aL = cF ^ cG ^ cH ^ cI ^ aJ
	ag = ac ^ cy ^ ae ^ aL
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag&c<<(uint(d)%32))+uint32(_consts[94])))
	aM = cJ ^ cK ^ cL ^ cM ^ aK
	aV = aM ^ aL
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ah = cO ^ ae ^ aV
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cS = *(*int32)(unsafe.Add(a, uint32(ah&c<<(uint(d)%32))+uint32(_consts[94])))
	ai = cP ^ cQ ^ cR ^ cS ^ ac
	aj = aV ^ cN ^ ai
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[91])))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[92])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[93])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj&c<<(uint(d)%32))+uint32(_consts[94])))
	ak = cT ^ cU ^ cV ^ cW ^ ae
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	al = ai ^ cY ^ ak ^ aM
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[91])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[92])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[93])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al&c<<(uint(d)%32))+uint32(_consts[94])))
	aN = cZ ^ c0 ^ c1 ^ c2 ^ aL
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	am = aN ^ (ai ^ c3 ^ ak)
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[91])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[92])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[93])))
	c7 = *(*int32)(unsafe.Add(a, uint32(am&c<<(uint(d)%32))+uint32(_consts[94])))
	aO = c4 ^ c5 ^ c6 ^ c7 ^ aM
	aW = aO ^ aN
	an = ak ^ cX ^ aW
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[91])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[92])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[93])))
	db = *(*int32)(unsafe.Add(a, uint32(an&c<<(uint(d)%32))+uint32(_consts[94])))
	ao = c8 ^ c9 ^ da ^ db ^ ai
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ap = dd ^ aW ^ ao
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[91])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[92])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[93])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap&c<<(uint(d)%32))+uint32(_consts[94])))
	aq = de ^ df ^ dg ^ dh ^ ak
	ar = ao ^ dc ^ aq ^ aO
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(f)%32)))+uint32(_consts[90]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ar&c)+uint32(_consts[90]))))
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
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(f)%32)))+uint32(_consts[90]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(as&c)+uint32(_consts[90]))))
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
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(f)%32)))+uint32(_consts[90]))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(at&c)+uint32(_consts[90]))))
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
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[90]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(f)%32)))+uint32(_consts[90]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(e)%32))&c)+uint32(_consts[90]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(au&c)+uint32(_consts[90]))))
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
func Fn18592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	tN = Fn18593(m, l0, l3, aK+12)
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
	lt = Fn15563(m, tQ, 8973440, tR)
	a = m.M
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = lt
	if lt != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1030, 8778998)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	Fn15028(m, 57, 150, 8973427, 0)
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
	lu = Fn15101(m, tX, 9193849, tY)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = lu
	if lu != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1038, 8778998)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	Fn15028(m, 57, 129, 9193836, 0)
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
	Fn15026(m)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1044, 8778998)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	lv = 0
	Fn15028(m, 57, 131, lv, lv)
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
	uy = Fn15811(m, bH, 1024, 8990050, 737)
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
	I = Fn15082(m)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	uM = Fn15089(m, I, uL)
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
	uO = Fn15090(m, I, b+80, 4)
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
	uQ = Fn15090(m, I, b+80, 4)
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
	uS = Fn15090(m, I, b+80, 4)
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
	uU = Fn15090(m, I, b+80, 4)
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
	uW = Fn15090(m, I, b+80, lD)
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
	uY = Fn15090(m, I, b+80, 4)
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
	u0 = Fn15090(m, I, b+80, 4)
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
	u3 = Fn15090(m, I, lE, u2)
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
	Fn15911(m, u6, u7)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
i:
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u9
	va = Fn15090(m, I, b+80, 4)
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
	vg = Fn15090(m, I, b+80, 4)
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
	vj = Fn15090(m, I, lG, vi)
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
	Fn15911(m, vm, vn)
	a = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
j:
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vp
	vq = Fn15090(m, I, b+80, 4)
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
	vv = Fn15092(m, I, b, b+76)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
b:
	Fn15083(m, I)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	Fn15911(m, b - -64, 8)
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
	Fn15911(m, b+80, 1024)
	a = m.M
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	Fn15911(m, b, 72)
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
	Fn18600(m, v3, l1, v4, ad, ck)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	qW = 1024
	Fn15911(m, ad+qW, qW)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	Fn15911(m, ad, 1024)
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
	Fn15910(m, qY, qX, 8990050, 784)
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
	Fn15026(m)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1051, 8778998)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	lw = 0
	Fn15028(m, 57, 106, lw, lw)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	U = V
	goto c
ab:
	Fn15026(m)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1226, 8735973)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 4
	Fn15028(m, 57, 217, 8433178, aR)
	a = m.M
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	lx = 0
	goto ac
u:
	Fn15026(m)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1064, 8778998)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	Fn15028(m, 57, 125, 8815060, 0)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	U = V
	goto c
v:
	Fn15026(m)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1070, 8778998)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aK))) = uo
	Fn15028(m, 57, 234, 8402616, aK)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	U = V
	goto c
w:
	Fn15026(m)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1091, 8778998)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	Fn15028(m, 57, 235, 8546244, 0)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	U = V
	goto c
x:
	uw = Fn15811(m, bH, 1024, 8990050, 735)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	bI = uw
	goto y
z:
	Fn15026(m)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	Fn15027(m, 8990050, 740, 8774881)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	lC = 0
	Fn15028(m, 57, 235, 8397524, lC)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	a0 = lC
	goto e
A:
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vd = Fn15090(m, I, lF, vc)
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
	vt = Fn15090(m, I, lH, vs)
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
	Fn18600(m, vA, b+80, 1024, b, 72)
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
	Fn18600(m, vE, b+80, 1024, b, 72)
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
	Fn15915(m, qY, qX, 8990050, 781)
	a = m.M
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32 {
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
	b3 = *(*int32)(unsafe.Add(a, _consts[95]))
	if b3 != 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, _consts[96]))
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
	f = Fn20112(m, b - -64, 0, l2, l1)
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
	cM = Fn20002(m, b - -64)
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
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS&255)+uint32(_consts[97]))))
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
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[97]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[97]))))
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
	b1 = Fn19943(m, l0, 32)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		Y = b1
		goto H
	}
a:
	return 0
G:
	b4 = *(*int32)(unsafe.Add(a, _consts[98]))
	aC = m.T0[b4].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(b6) <= 31 {
		goto Z
	}
aa:
	bW = *(*int64)(unsafe.Add(a, _consts[100]))
	if bW <= 0 {
		goto j
	}
	bX = base.I64_extend_i32_s(aC)
	bY = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	if bW-bX <= bY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
j:
	b7 = *(*int32)(unsafe.Add(a, _consts[96]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[103]))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[101]))
	W = ca + cc
	*(*int32)(unsafe.Add(a, _consts[101])) = W
	cd = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(cd) < uint32(W) {
		goto ac
	}
ad:
	ce = 25704452
	cf = *(*int32)(unsafe.Add(a, _consts[105]))
	X = cf + 1
	*(*int32)(unsafe.Add(a, _consts[105])) = X
	cg = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(cg) < uint32(X) {
		goto ae
	}
af:
	r = V
	goto l
Z:
	*(*int32)(unsafe.Add(a, _consts[99])) = 32
	goto aa
ab:
	aD = 1
	*(*int32)(unsafe.Add(a, _consts[102])) = aD
	bZ = *(*int64)(unsafe.Add(a, _consts[107]))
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
	*(*int32)(unsafe.Add(a, _consts[106])) = X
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
	Fn19997(m, l0, o, bU, b)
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
	Fn20003(m, b - -64)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if o == 0 {
		goto aj
	}
u:
	ey = Fn19983(m, l0, o)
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
	Fn19984(m, b - -64, S, b+16)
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
	Fn19984(m, b - -64, 8397351, 0)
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
	cu = *(*int32)(unsafe.Add(a, _consts[95]))
	if cu != 0 {
		goto aq
	}
ar:
	cC = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn19923(m, l0, i)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
aq:
	cv = *(*int32)(unsafe.Add(a, _consts[103]))
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = 25704416
	cz = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cz - cw
	cA = 25704452
	cB = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = cB - 1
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
	S = 8574955
	goto f
Q:
	S = 8575615
	goto f
R:
	S = 8571056
	goto f
S:
	S = 8569992
	goto f
T:
	ak = ag
	n = -32768
	al = ah
	goto p
x:
	d = Fn20115(m, b - -64)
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
	aB = Fn20120(m, e, l4, b+348)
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
	Fn20003(m, b - -64)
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
	c8 = Fn20114(m, l0, 8752984, b+48)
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
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[97]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[97]))))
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
	c0 = Fn20114(m, l0, 9283063, b+32)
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
	H = 8408096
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
	av = 8408096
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
	bF = 8896204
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
	v = 8896204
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
	Fn20119(m, d, b - -64)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ay
bi:
	dc = Fn20116(m, d, 2, n, Z, bM, bL)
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
	di = Fn20117(m, d)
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
	Fn20118(m, d, dD+40, dE, 0)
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
	Fn19921(m, T)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto am
bt:
	dU = Fn19982(m, T)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto bu
v:
	d4 = *(*int32)(unsafe.Add(a, _consts[95]))
	if d4 != 0 {
		goto bv
	}
bw:
	ec = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn19923(m, l0, e)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[103]))
	d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = 25704416
	d9 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = d9 - d6
	ea = 25704452
	eb = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = eb - 1
	goto bw
ag:
	bU = 8580673
	goto ah
s:
	em = *(*int32)(unsafe.Add(a, _consts[95]))
	if em != 0 {
		goto bx
	}
by:
	eu = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn19923(m, l0, h)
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
	en = *(*int32)(unsafe.Add(a, _consts[103]))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = 25704416
	er = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = er - eo
	es = 25704452
	et = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = et - 1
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
func Fn20112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, e, d, aD, bo, bp, aE, bq, aF, br, aG, aH, bs, H, aI, I int32
	var J, bt, bu, bv, aJ, bw, aK, bx, by, bz, t, bA, bB, aL, aM, K int32
	var aN, aO, aP, L, aQ, bC, bD, aR, aS, aT, aU, aV, aW, aX, u, bE int32
	var bF, N, O, P, aY, bG, bH, aZ, a0, Q, a1, h, v, R, S, T int32
	var U, V, W, k, l, bI, i, j, bJ, bK, X, Y, Z, aa, bL, w int32
	var ab, a2, bM, bN, bO, x, y, bP, ac, ad, bQ, bR, a3, ae, bS, af int32
	var q, a4, ag, ah, ai, z, A, bT, r, s, bU, bV, B, aj, a5, bW int32
	var bX, C, ak, a6, bY, bZ, D, al, a7, b0, b1, E, am, a8, b2, b3 int32
	var F, a9, b4, b5, an, g, ao, ba, b, bb, b6, b7, b8, b9, ca, bc int32
	var cb, cc, cd, G, ce, cf, cg, ch, ci, ap, cj, ck, cl, aq, cm, cn int32
	var co, cp, ar, c, as, cq, at, cr, cs, ct, cu, o, bd, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, au, cM int32
	var cN, cO, cP, cQ, av, aw, cR, cS, ax, cT, ay, cU, az, aA, cV, aB int32
	var cW, cX, cY, be, cZ, c0, c1, f, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, p, dk, dl, dm, bf, dn int32
	var bg, do, dp, bh, dq, dr, ds, aC, dt, du, n int32
	var bi, bj, bk, bl, bm int64
	_, _, _, _, _, _ = bP, ck, cG, cI, de, dg
	bn = m.G0
	e = bn - 48
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aD&16 != 0 {
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if bo != 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+77)))
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(bq)
	aF = l0 + 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+78)))
	if br&1 == 0 {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 2 <= H {
		goto D
	}
E:
	if aD&1 == 0 {
		goto F
	}
G:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+95)))
	if by == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bz | 16
j:
	t = Fn20122(m, d, l2, l3)
	a = m.M
	if t == 0 {
		goto H
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(t)+43)))
	if do != 1 {
		n = t
		goto d
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if dp&4 == 0 {
		n = t
		goto d
	}
I:
	if l1&1 != 0 {
		goto J
	}
	aC = 8838211
K:
	if l3 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	Fn19984(m, l0, 8571673, e)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
f:
	n = 0
d:
	m.G0 = e + 48
	return n
b:
	if 1 < uint32(l1) {
		n = 0
		goto d
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ds = dr | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ds)
	goto I
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dq + 1
	goto f
B:
	aG = 0
	aH = Fn20121(m, d, aG, aF, aG)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aH != 0 {
		bh = aH
		goto o
	}
	goto C
a:
	return 0
D:
	aI = 4
	I = H<<(uint(aI)%32) - aI
	J = H + 1
M:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+I)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+78)))
	if bv&1 == 0 {
		goto N
	}
O:
	aK = J - 1
	if 2 < uint32(aK) {
		I = I - 16
		J = aK
		goto M
	}
	goto E
N:
	aJ = Fn20121(m, d, J-2, aF, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aJ != 0 {
		bh = aJ
		goto o
	}
	goto O
F:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bx & -2
	goto G
H:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bA&4 != 0 {
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if bB != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aL == 0 {
		goto P
	}
	aM = aL
	K = l2 + 1
	aN = 0
Q:
	aO = (aN + aM&223) * -1640531535
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aP != 0 {
		aM = aP
		K = K + 1
		aN = aO
		goto Q
	}
	L = aO
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+400))
	if aQ != 0 {
		goto S
	}
	aS = d + 392
	aT = d + 396
T:
	aU = 25704900
	aV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aV == 0 {
		Q = aU
		goto k
	}
	aW = aT
	aX = aV
U:
	u = *(*int32)(unsafe.Add(a, uint32(aW)))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if L != bE {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	N = bF
	O = l2
V:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P == aY {
		goto W
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[97]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[97]))))
	if bG != bH {
		goto p
	}
X:
	aZ = 1
	N = N + aZ
	O = O + aZ
	goto V
P:
	L = 0
	goto R
S:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+388))
	bD = base.I32_rem_u_s(L, bC)
	aR = aQ + bD<<3
	aS = aR
	aT = aR + 4
	goto T
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if a1 != 0 {
		g = a1
		goto l
	}
	h = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if v == h {
		goto Y
	}
	if v&223 != 80 {
		goto Z
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if R == 0 {
		goto aa
	}
	if R&223 != 82 {
		goto ab
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if S == 0 {
		goto ac
	}
	if S&223 != 65 {
		goto ad
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if T == 0 {
		goto ae
	}
	if T&223 != 71 {
		goto af
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if U == 0 {
		goto ag
	}
	if U&223 != 77 {
		goto ah
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if V == 0 {
		goto ai
	}
	if V&223 != 65 {
		goto aj
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	if W == 0 {
		goto ak
	}
	if W == 95 {
		goto al
	}
	k = W + 23764176
	l = 9006386
e:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	i = l
	j = bI
c:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97]))))
	if j != bK {
		af = v
		goto q
	}
al:
	X = 65
	Y = 0
am:
	Z = int32(uint32(X+Y) >> 1)
	aa = Z << 4
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[109])))
	w = 0
an:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2+w+7))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+bL))))
	if ab == a2 {
		goto ao
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[97]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[97]))))
	x = bN - bO
	if x != 0 {
		goto ap
	}
aq:
	w = w + 1
	goto an
ar:
	Q = aU
	goto k
p:
	a0 = aX - 1
	if a0 != 0 {
		aW = u
		aX = a0
		goto U
	}
	goto ar
W:
	if P != 0 {
		goto X
	}
	Q = u
	goto k
l:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ba != 0 {
		n = ba
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bb != 0 {
		goto as
	}
at:
	if b != 0 {
		goto au
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[95]))
	if b9 != 0 {
		goto av
	}
	cn = *(*int32)(unsafe.Add(a, _consts[96]))
	co = m.T0[cn].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ar = co
aw:
	if ar == 0 {
		goto b
	}
	c = ar
r:
	base.MemoryFill(m, c, int32(0), int32(80))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if as != 0 {
		goto ax
	}
ay:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if b == bd {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(cv) <= uint32(c) {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(cw) <= uint32(c) {
		goto az
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(cy) {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	goto b
q:
	q = 0
	a4 = af & 255
	if a4 == q {
		goto aA
	}
	if af&223 != 74 {
		goto aB
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if ag == 0 {
		goto aC
	}
	if ag&223 != 83 {
		goto aD
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if ah == 0 {
		goto aE
	}
	if ah&223 != 79 {
		goto aF
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if ai == 0 {
		goto aG
	}
	if ai&223 == 78 {
		goto aH
	}
	z = ai + 23764176
	A = 8644159
m:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	r = A
	s = bT
g:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[97]))))
	if s != bV {
		goto b
	}
aH:
	B = 0
aI:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[110]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+B))))
	if aj == a5 {
		goto aJ
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[97]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[97]))))
	if bW == bX {
		goto u
	}
	C = 0
aK:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[111]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	if ak != a6 {
		goto aL
	}
	if ak == 0 {
		goto aM
	}
aN:
	C = C + 1
	goto aK
Y:
	i = 9006380
	j = h
	goto c
Z:
	k = v + 23764176
	l = 9006380
	goto e
aa:
	i = 9006381
	j = h
	goto c
ab:
	k = R + 23764176
	l = 9006381
	goto e
ac:
	i = 9006382
	j = h
	goto c
ad:
	k = S + 23764176
	l = 9006382
	goto e
ae:
	i = 9006383
	j = h
	goto c
af:
	k = T + 23764176
	l = 9006383
	goto e
ag:
	i = 9006384
	j = h
	goto c
ah:
	k = U + 23764176
	l = 9006384
	goto e
ai:
	i = 9006385
	j = h
	goto c
aj:
	k = V + 23764176
	l = 9006385
	goto e
ak:
	i = 9006386
	j = h
	goto c
v:
	if ae != 0 {
		g = ae
		goto l
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	af = bS
	goto q
w:
	ae = a3
	goto v
aO:
	bQ = Fn20146(m, d, l2, 23769168, aa+23769280, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a3 = bQ
	goto w
ap:
	y = 0
	bP = base.B2i32(x < y)
	if x < y {
		goto aP
	}
	ac = Z + 1
aQ:
	if x < y {
		goto aR
	}
	ad = X
aS:
	if ac <= ad {
		X = ad
		Y = ac
		goto am
	}
	a3 = y
	goto w
ao:
	if ab != 0 {
		goto aq
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[112]))))
	if bM&48 != 0 {
		goto aO
	}
	ae = 0
	goto v
aP:
	ac = Y
	goto aQ
aR:
	ad = Z - 1
	goto aS
aA:
	r = 8644156
	s = q
	goto g
aB:
	z = a4 + 23764176
	A = 8644156
	goto m
aC:
	r = 8644157
	s = q
	goto g
aD:
	z = ag + 23764176
	A = 8644157
	goto m
aE:
	r = 8644158
	s = q
	goto g
aF:
	z = ah + 23764176
	A = 8644158
	goto m
aG:
	r = 8644159
	s = q
	goto g
x:
	if an == 0 {
		goto b
	}
	g = an
	goto l
h:
	a9 = 0
	b4 = Fn20146(m, d, F, 25513024, a9, a9)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	an = b4
	goto x
u:
	B = B + 1
	goto aI
aJ:
	if aj != 0 {
		goto u
	}
	F = 8745401
	goto h
aT:
	D = 0
aU:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[113]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+D))))
	if al != a7 {
		goto aV
	}
	if al == 0 {
		goto aW
	}
aX:
	D = D + 1
	goto aU
aM:
	F = 8851135
	goto h
aL:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[97]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[97]))))
	if bY == bZ {
		goto aN
	}
	goto aT
aY:
	E = 0
aZ:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[114]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+E))))
	if am != a8 {
		goto a0
	}
	if am == 0 {
		goto a1
	}
a2:
	E = E + 1
	goto aZ
aW:
	F = 8745411
	goto h
aV:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[97]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[97]))))
	if b0 == b1 {
		goto aX
	}
	goto aY
a1:
	F = 8851145
	goto h
a0:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[97]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[97]))))
	if b2 == b3 {
		goto a2
	}
	an = 0
	goto x
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bb != b6 {
		goto b
	}
	goto at
au:
	b7 = Fn19943(m, b, 80)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ar = b7
	goto aw
av:
	ca = *(*int32)(unsafe.Add(a, _consts[98]))
	bc = m.T0[ca].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(cc) <= 79 {
		goto a3
	}
a4:
	bi = *(*int64)(unsafe.Add(a, _consts[100]))
	if bi <= 0 {
		goto n
	}
	bj = base.I64_extend_i32_s(bc)
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	if bi-bj <= bk {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
n:
	cd = *(*int32)(unsafe.Add(a, _consts[96]))
	G = m.T0[cd].(func(*base.Module, int32) int32)(m, bc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[103]))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[101]))
	ap = cg + ci
	*(*int32)(unsafe.Add(a, _consts[101])) = ap
	cj = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(cj) < uint32(ap) {
		goto a6
	}
a7:
	ck = 25704452
	cl = *(*int32)(unsafe.Add(a, _consts[105]))
	aq = cl + 1
	*(*int32)(unsafe.Add(a, _consts[105])) = aq
	cm = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(aq) <= uint32(cm) {
		c = G
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aq
	c = G
	goto r
a3:
	*(*int32)(unsafe.Add(a, _consts[99])) = 80
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[102])) = 1
	bl = *(*int64)(unsafe.Add(a, _consts[107]))
	if bl == 0 {
		goto n
	}
	if bk < bl-bj {
		goto n
	}
	goto b
a6:
	*(*int32)(unsafe.Add(a, _consts[104])) = ap
	goto a7
a8:
	if at != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	cM = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cP | 32768
	cQ = Fn28022(m, o)
	a = m.M
	av = cQ + au
	aw = Fn19943(m, b, base.I64_extend_i32_u(av))
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if aw == 0 {
		goto y
	}
	if av == 0 {
		goto y
	}
	base.MemoryCopy(m, aw, o, av)
y:
	Fn20123(m, l0, c, aw)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ax = 0
	Fn20123(m, l0, c, ax)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		aB = ax
		goto z
	}
	cU = Fn28022(m, ay)
	a = m.M
	az = cU + 1
	aA = Fn19943(m, b, base.I64_extend_i32_u(az))
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if aA == 0 {
		aB = ax
		goto z
	}
	if az != 0 {
		goto bb
	}
bc:
	aB = aA
z:
	Fn20123(m, l0, c, aB)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX + 1
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	be = Fn20124(m, b, c, g, cY, e+44)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0 - 1
	if be == 0 {
		goto bd
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	Fn19984(m, l0, 8580673, e+32)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
	if f == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(c3) <= uint32(f) {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(c4) <= uint32(f) {
		goto be
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(f) < uint32(c6) {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == 0 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = dk | 16384
	dl = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dl == 0 {
		goto bf
	}
bg:
	Fn19920(m, b, p)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
bh:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bg
	n = bg
	goto d
ax:
	cq = Fn28022(m, as)
	a = m.M
	at = cq + 1
	bm = base.I64_extend_i32_u(at)
	if b != 0 {
		goto bi
	}
	ct = Fn19930(m, bm)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	o = ct
bj:
	if o != 0 {
		goto a8
	}
	goto ay
bi:
	cr = Fn19943(m, b, bm)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	o = cr
	goto bj
s:
	cC = *(*int32)(unsafe.Add(a, _consts[95]))
	if cC != 0 {
		goto bk
	}
bl:
	cK = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[cK].(func(*base.Module, int32))(m, c)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
t:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if cA == 0 {
		goto s
	}
	Fn19923(m, b, c)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
az:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
bk:
	cD = *(*int32)(unsafe.Add(a, _consts[103]))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 25704416
	cH = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cH - cE
	cI = 25704452
	cJ = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = cJ - 1
	goto bl
a9:
	base.MemoryCopy(m, o, as, at)
	goto ba
bb:
	base.MemoryCopy(m, aA, ay, az)
	goto bc
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	n = c1
	goto d
A:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if c8 != 0 {
		goto bm
	}
	da = *(*int32)(unsafe.Add(a, _consts[95]))
	if da != 0 {
		goto bn
	}
bo:
	di = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[di].(func(*base.Module, int32))(m, f)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto i
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	goto i
bm:
	Fn19923(m, b, f)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto i
bn:
	db = *(*int32)(unsafe.Add(a, _consts[103]))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = 25704416
	df = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = df - dc
	dg = 25704452
	dh = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = dh - 1
	goto bo
bf:
	dm = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bf = dm - 1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bf
	if bf != 0 {
		goto bh
	}
	goto bg
J:
	aC = 8425456
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	Fn19984(m, l0, 8562436, e+16)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	bW = Fn20775(m, b+16)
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
	bZ = Fn20775(m, b+16)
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
	b6 = Fn20153(m, a1, ew)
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
	b8 = Fn20152(m, a1, eA)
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
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[97]))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[97]))))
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
	fe = Fn20718(m, 0, cN, bg, I)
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
	cQ = Fn20153(m, cP, fh)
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
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[97]))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[97]))))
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
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 14067
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 14068
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+36)) = uint16(fx)
	fy = Fn20528(m, q+16, Q)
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
	d7 = Fn20804(m, br, Q)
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
func Fn20809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	dz = Fn20724(m, l0, c, 4, bW, bW, p+12)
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
	X = Fn19943(m, et, cT+16)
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
	cX = Fn20667(m, l0, cW, l5)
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
	c0 = Fn20127(m, O, 77, bs, l5, bs)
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
	q = Fn20565(m, t, c, bX, bX)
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
	am = Fn19943(m, t, base.I64_extend_i32_u(ba))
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
	eh = Fn20724(m, l0, q, 4, 0, am, p+12)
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
	Fn19924(m, t, q)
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
	dO = Fn20575(m, dN, j, ah)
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
	dK = Fn20509(m, dJ, ah)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aS = dK
	goto aM
aP:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dS = Fn20509(m, dR, aW)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aZ = dS
	goto z
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = Fn20575(m, dV, i, aW)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aZ = dW
	goto z
au:
	Fn20133(m, t, aO)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto av
aw:
	Fn20133(m, t, S)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(d1)+20)) = D
	goto ax
ay:
	Fn19924(m, t, ca)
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
	em = Fn20127(m, b, bd, z, cs, cs)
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
	eA = Fn20127(m, b, 137, z, G, 0)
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
	eF = Fn20127(m, b, 96, z, bm, G)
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
	eJ = Fn20127(m, b, 51, G, cC, cC)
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
	eQ = Fn20127(m, b, 127, cG, 0, h)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto e
n:
	e0 = *(*int32)(unsafe.Add(a, _consts[95]))
	if e0 != 0 {
		goto a7
	}
a8:
	e8 = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn19923(m, n, e)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[103]))
	e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = 25704416
	e5 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = e5 - e2
	e6 = 25704452
	e7 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = e7 - 1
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
func Fn22044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bm = Fn22053(m, l1, bk, bl, f)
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
	ch = Fn22069(m, l1, b)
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
	Fn21514(m, l1, 8431185, d+16)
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
	aG = 9139163
O:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	Fn21519(m, l1, l0, 8962290, c)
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
	be = Fn22045(m, l0, l1, f)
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
	Fn21517(m, l1, 8844152, d+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
l:
	Fn22067(m, l1, b)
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
	Fn22067(m, l1, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn22069(m, l1, b)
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
	cu = *(*int32)(unsafe.Add(a, _consts[115]))
	if cu <= 0 {
		e = n
		goto b
	}
U:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if uint32(aw) <= 7 {
		goto V
	}
	ax = 9139163
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ax
	Fn21525(m, l1, 8430908, d - -64)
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
	Fn21514(m, l1, 8573781, t)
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
	Fn22061(m, l1, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, _consts[116]))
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
	Fn22061(m, l1, b)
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
	bQ = Fn28022(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	bR = 65
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bR)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+20)))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bU = *(*int32)(unsafe.Add(a, _consts[117]))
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
	D = Fn22055(m, l1, j, bO, b+8, b+12)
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
	b0 = Fn22056(m, l1, D)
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
	Fn22200(m, C)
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
	ca = *(*int32)(unsafe.Add(a, _consts[115]))
	if ca <= 0 {
		e = l
		goto b
	}
ao:
	al = 9139163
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
	Fn21525(m, l1, 8953581, d+32)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < b9 {
		goto ao
	}
	e = l
	goto b
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[118])))
	an = cb
	goto aq
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[118])))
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
	cm = *(*int32)(unsafe.Add(a, _consts[115]))
	if cm <= 0 {
		e = g
		goto b
	}
au:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if uint32(as) <= 7 {
		goto av
	}
	at = 9139163
aw:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(au)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = at
	Fn21525(m, l1, 8430940, d+80)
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
	cl = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < cl {
		goto au
	}
	e = g
	goto b
av:
	cn = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[118])))
	at = cn
	goto aw
T:
	cs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if cs <= 0 {
		e = n
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < ct {
		goto U
	}
	e = n
	goto b
V:
	cv = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[118])))
	ax = cv
	goto W
I:
	aA = Fn22056(m, l1, az)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if aA == 0 {
		goto ax
	}
	Fn22058(m, l1, f)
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
	Fn21514(m, l1, 8431221, d)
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
	Fn22057(m, l1, cC, cD)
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
	Fn21769(m, l1, 4)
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
	c3 = Fn22176(m, 1, aL, F+12)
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
	Fn21517(m, l1, 9224171, c - -64)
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
	aV = 9238940
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9299076
	Fn21517(m, l1, 8559703, c+32)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
f:
	Fn21972(m, c+96)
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
	Fn22200(m, x)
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
	a3 = 9139163
aV:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	Fn21519(m, l1, l0, 8471940, c+16)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
i:
	Fn21722(m, l1, 3, R, x)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[118])))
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
	Fn21519(m, l1, l0, 8562128, c+80)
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
	I = 9357320
aY:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dj != 1 {
		aS = I
		goto w
	}
	Fn22072(m, w, c+112, 46)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 112
	dl = Fn22171(m, c+96, 8559703, c+48)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		aS = 9299655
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
	Fn21517(m, l1, 8424699, 0)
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
	L = Fn21372(m, K, l1, c+112)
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
	Fn21519(m, l1, l0, 8424572, 0)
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
	Fn22068(m, l1, O)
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
	dN = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[118])))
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
func Fn25071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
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
	bX = Fn24264(m, bW)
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
	dT = Fn24264(m, dS)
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
	G = Fn25472(m, bn*12+96)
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
	co = Fn24247(m, cm, e, cn)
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
	Fn24242(m, b, D, e, g, 0, l3)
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
	Fn24248(m, c, ds, l3)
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
	dw = Fn27095(m, c, w+1, l3)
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
	aq = Fn25472(m, 20)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aq == 0 {
		goto ah
	}
	ar = Fn27087(m, aq, l3)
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
	cU = Fn27095(m, c, s+1, l3)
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
	cv = Fn24247(m, ct, aw, cu)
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
	el = Fn24266(m, b, l3)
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
	cD = Fn27095(m, c, z+1, l3)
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
	cN = Fn27095(m, c, r+1, l3)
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
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aY+int32(uint32(e)>>10)&4194302)+uint32(_consts[119]))))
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
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aM+int32(uint32(e)>>10)&4194302)+uint32(_consts[119]))))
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
	dH = Fn27095(m, j, E+1, l3)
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
	dN = Fn27095(m, n, F+1, l3)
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
	Fn25474(m, W)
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
	I = Fn25472(m, bz<<4+128)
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
	Fn25474(m, ad)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bC = ed
	goto a4
G:
	Fn25474(m, bG)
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
func Fn25080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, dg, c, dh, ae, di, dj, dk, aX, dl, dm, aY, af, dn, aZ, do int32
	var dp, a0, dq, a1, a2, dr, ds, dt, du, dv, dw, dx, ag, dy, dz, dA int32
	var a3, dB, dC, a4, a5, dD, a6, dE, a7, a8, dF, dG, ah, dH, dI, dJ int32
	var a9, dK, dL, ba, dM, dN, dO, dP, dQ, dR, h, bb, bc, bd, dS, f int32
	var dT, dU, dV, dW, dX, dY, dZ, b, d0, ai, d1, d2, be, bf, w, aj int32
	var d3, d4, d5, d6, d7, O, d8, bg, d9, bh, ak, bi, bj, bk, bl, ea int32
	var eb, bm, ec, ed, ee, al, ef, eg, eh, ei, x, am, bn, bo, an, ej int32
	var ek, el, em, bp, en, bq, eo, br, bs, bt, ep, eq, er, bu, bv, es int32
	var bw, e, p, P, bx, by, bz, ao, bA, et, eu, bB, ev, bC, ew, bD int32
	var bE, ap, aq, Q, ar, as, R, i, S, ex, T, bF, bG, ey, U, at int32
	var ez, bH, eA, eB, bI, bJ, eC, bK, au, eD, y, bL, bM, bN, bO, bP int32
	var bQ, av, aw, bR, bS, bT, z, A, B, eE, bU, ax, bV, ay, az, bW int32
	var bX, aA, eF, eG, eH, bY, bZ, eI, eJ, b0, aB, g, aC, eK, b1, b2 int32
	var b3, C, aD, eL, eM, eN, eO, eP, V, eQ, b4, eR, b5, aE, b6, b7 int32
	var b8, b9, eS, eT, ca, eU, eV, eW, aF, eX, eY, cb, cc, eZ, e0, W int32
	var q, cd, ce, aG, e1, e2, e3, e4, cf, e5, cg, e6, e7, ch, D, d int32
	var ci, cj, aH, r, E, e8, e9, fa, fb, ck, cl, cm, F, cn, co, G int32
	var fc, fd, fe, ff, cp, fg, fh, cq, cr, H, cs, X, ct, fi, fj, fk int32
	var fl, j, fm, cu, cv, cw, I, aI, fn, fo, fp, fq, fr, Y, fs, cx int32
	var ft, cy, aJ, cz, cA, cB, cC, fu, fv, cD, fw, fx, fy, aK, fz, fA int32
	var s, cE, cF, fB, cG, k, Z, fC, cH, cI, cJ, J, aL, fD, fE, fF int32
	var fG, fH, aa, fI, cK, fJ, cL, aM, cM, cN, cO, cP, fK, fL, cQ, fM int32
	var fN, fO, aN, fP, fQ, aO, fR, cR, cS, cT, K, aP, fS, fT, fU, fV int32
	var fW, ab, fX, cU, fY, cV, aQ, cW, cX, cY, cZ, fZ, f0, c0, f1, f2 int32
	var f3, aR, f4, f5, ac, c1, c2, aS, t, f6, f7, aT, aU, l, n, o int32
	var c3, f8, c4, c5, c6, L, c7, c8, u, c9, f9, ad, da, db, ga, aV int32
	var gb, gc, gd, dc, ge, gf, dd int32
	var gg, gh, gi, aW, gj, de, N, df, gk, gl, gm, gn int64
	v = 0
	dg = m.G0
	c = dg - 16
	m.G0 = c
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < dh {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if dn != 0 {
		goto O
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dQ = Fn24264(m, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	h = dQ
A:
	bb = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bb
	bc = c + 8
	bd = c + 4
	dS = m.G0
	f = dS - 1568
	m.G0 = f
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dT {
		ad = v
		goto i
	}
	if h < 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dU == 0 {
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW < h {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dX != 0 {
		goto P
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ad = v
i:
	m.G0 = f + 1568
	if ad != 0 {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aV)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+28)))
	if gc != 0 {
		goto R
	}
	dc = 0
S:
	Fn25073(m, gb, dc, c+12)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gf {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dd <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dd
b:
	m.G0 = c + 16
	return
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+28)))
	if dj != 0 {
		goto T
	}
	aX = 0
U:
	Fn25073(m, di, aX, c+12)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dm {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	goto b
T:
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aX = dk
	goto U
a:
	return
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if aZ != -1 {
		goto V
	}
	Fn25081(m, l0, l1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	a0 = 0
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dq <= a0 {
		goto W
	}
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ag)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+28)))
	if dz != 0 {
		goto Y
	}
	a3 = 0
Z:
	Fn25073(m, dy, a3, c+12)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dC {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	goto b
V:
	do = *(*int32)(unsafe.Add(a, uint32(af)+24))
	h = aZ + do - 1
	goto A
k:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dG {
		goto aa
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dN = Fn24264(m, dM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	h = dN
	goto A
ab:
	a5 = a0
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	a6 = 0
	gg = Fn25070(m, dD, a6, a6, l1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if gg == 9223372036854775807 {
		goto k
	}
	a7 = 1
	a8 = a5 + a7
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if a8 < dF-a7 {
		a5 = a8
		goto ac
	}
	goto k
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	if a1 == 0 {
		goto ad
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25065(m, a1, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
ae:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if dx < 2 {
		goto k
	}
	goto ab
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+3124)) = 0
	goto X
ad:
	a2 = Fn25472(m, 288)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if a2 == 0 {
		goto af
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dt = Fn25064(m, a2, ds)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3124)) = dt
	goto ae
Y:
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a3 = dA
	goto Z
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ah)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+28)))
	if dI != 0 {
		goto ag
	}
	a9 = 0
ah:
	Fn25073(m, dH, a9, c+12)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dL {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ba <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	goto b
ag:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a9 = dJ
	goto ah
P:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	if dY == 0 {
		goto ai
	}
aj:
	b = Fn25082(m, f, l0, l1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if h < d1 {
		goto ak
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25073(m, eq, h, l1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bu = 0
al:
	bv = 0
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bv < es {
		u = bv
		goto g
	}
	bw = -1
	e = bu
	p = bw
	P = bw
am:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	by = base.I32_rem_s(e, bx)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if base.B2i32(e < bz)&base.B2i32(ao <= e) == 0 {
		goto an
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	if ap == 0 {
		goto B
	}
	aq = ap
	Q = ap + by<<4
ao:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if ar < as {
		goto ap
	}
	bU = ar
	ax = aq
	bV = as
aq:
	ay = bV + e + bU
	az = ay - 1
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	bX = base.I32_rem_s(az, bW)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if az < aA {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if eF <= az {
		goto C
	}
	aB = ax + bX<<4
ar:
	g = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = 1
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eK {
		l = aC
		n = p
		o = g
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if b2 != 0 {
		aF = b2
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if b3 != 0 {
		aF = b3
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aD = 0
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eL <= aD {
		goto as
	}
	b7 = 0
at:
	b8 = b7
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(b9)))
	eT = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ca = Fn26086(m, b8, eS, eT, l1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = ca
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eW <= 0 {
		aF = ca
		goto l
	}
	l = aC
	n = p
	o = g
c:
	c3 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f8 <= c3 {
		goto av
	}
	c4 = c3
aw:
	c5 = n
	c6 = o
	L = c4
ax:
	if bc != 0 {
		goto ay
	}
az:
	if bd == 0 {
		u = L
		goto g
	}
	if L != 0 {
		goto aA
	}
	c8 = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(bd))) = c8
	u = L
g:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	if c9 == b {
		ad = u
		goto i
	}
	Fn25474(m, c9)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ad = u
	goto i
ai:
	Fn25081(m, l0, l1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aj
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d2 {
		u = v
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if be != 0 {
		al = be
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bf != 0 {
		al = bf
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aj = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d3 <= aj {
		goto aC
	}
	bj = 0
aD:
	bk = bj
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(bl)))
	eb = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = Fn26086(m, bk, ea, eb, l1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = bm
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ee {
		u = v
		goto g
	}
	al = bm
D:
	ef = Fn26093(m, al, h)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25073(m, eh, ef, l1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	x = 1
aF:
	am = x - 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	bo = base.I32_rem_s(am, bn)
	an = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if am < an {
		goto E
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if ej <= am {
		goto E
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	bs = ek
aG:
	bt = x + 1
	ep = *(*int32)(unsafe.Add(a, uint32(bs+bo<<4)+8))
	if h <= ep {
		x = bt
		goto aF
	}
	bu = bt - 2
	goto al
aC:
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d4 != 23936248 {
		goto aH
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d5 {
		ak = aj
		goto m
	}
	switch int32(1) {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bi = 0
aK:
	bj = bi
	goto aD
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	bk = 0
	goto aE
m:
	bi = ak
	goto aK
n:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if d8 == 0 {
		ak = aj
		goto m
	}
	bg = Fn25584(m, O)
	a = m.M
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if d9 != 0 {
		goto aL
	}
	bh = 8454427
aM:
	ak = bh
	goto m
aN:
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = d7 + 88
	goto n
aJ:
	O = w + 20
	goto n
aI:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+60)))
	if d6 == 0 {
		goto aN
	}
	O = w + 20
	goto n
aL:
	bh = bg
	goto aM
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = x
	if bn <= x-an {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(f)+1564)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	em = *(*int32)(unsafe.Add(a, uint32(el)+3124))
	bp = bo << 4
	en = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	bq = bp + en
	gh = Fn25071(m, em, bq+8, bq+12, f+1564)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(br+bp))) = gh
	bs = br
	goto aG
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = an + 1
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	c5 = p
	c6 = P
	L = 0
	goto ax
B:
	goto aQ
an:
	if bz != e {
		goto B
	}
	bA = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = bA
	if bx <= bA-ao {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+1564)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+3124))
	bB = by << 4
	ev = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	bC = bB + ev
	gi = Fn25071(m, eu, bC+8, bC+12, f+1564)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	bE = bD + bB
	*(*int64)(unsafe.Add(a, uint32(bE))) = gi
	aq = bD
	Q = bE
	goto ao
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = ao + 1
	goto aS
o:
	e = e + 1
	p = aT
	P = aU
	goto am
ap:
	R = as
	i = ar
	S = aq
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	T = ex + (i + e - R)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	bG = base.I32_rem_s(T, bF)
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	U = R - 1
	aW = *(*int64)(unsafe.Add(a, uint32(ey+U<<3)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if T < at {
		goto F
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if ez <= T {
		goto F
	}
	gj = *(*int64)(unsafe.Add(a, uint32(S+bG<<4)))
	N = gj
	au = S
aU:
	if N == aW {
		z = i
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(eD)+10)))
	if y == 0 {
		goto f
	}
	df = 32
	bL = base.I32_wrap_i64(int64(uint64(N) >> (uint(df) % 64)))
	bM = -65536
	bN = bL & bM
	bO = base.I32_wrap_i64(int64(uint64(aW) >> (uint(df) % 64)))
	bP = bO & bM
	if bN != bP {
		goto aV
	}
	bQ = 65535
	av = bL & bQ
	aw = bO & bQ
	if av != aw {
		goto aW
	}
	bR = -65536
	bS = base.I32_wrap_i64(N) & bR
	bT = base.I32_wrap_i64(aW) & bR
	if bS == bT {
		z = i
		goto e
	}
	if bT == 327680 {
		z = i
		goto e
	}
	if base.B2i32(y == 4)&base.B2i32(bS == 327680) == 0 {
		goto f
	}
	A = U
	B = i
p:
	if 0 < A {
		R = A
		i = B
		S = au
		goto aT
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	bU = B
	ax = au
	bV = eE
	goto aq
F:
	bH = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = bH
	if bF <= bH-at {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+1564)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+3124))
	bI = bG << 4
	bJ = S + bI
	de = Fn25071(m, eB, bJ+8, bJ+12, f+1564)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(bK+bI))) = de
	N = de
	au = bK
	goto aU
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = at + 1
	goto aY
e:
	A = U
	B = z
	goto p
G:
	z = i - 1
	goto e
f:
	if N != 9223372036854775807 {
		aT = p
		aU = P
		goto o
	}
	l = 0
	n = p
	o = P
	goto c
H:
	A = R
	B = i + 1
	goto p
aV:
	if bN == 0 {
		goto H
	}
	if bP != 0 {
		goto f
	}
	if y != 4 {
		goto f
	}
	goto G
aW:
	if av == 0 {
		goto H
	}
	if base.B2i32(aw == 0)&base.B2i32(y == 4) != 0 {
		goto G
	}
	if aw == 5 {
		z = i
		goto e
	}
	if base.B2i32(y == 4)&base.B2i32(av == 5) != 0 {
		A = U
		B = i
		goto p
	}
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = ay
	if bW <= ay-aA {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+1564)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+3124))
	bY = bX << 4
	bZ = ax + bY
	gk = Fn25071(m, eH, bZ+8, bZ+12, f+1564)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	b0 = eJ + bY
	*(*int64)(unsafe.Add(a, uint32(b0))) = gk
	aB = b0
	goto ar
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = aA + 1
	goto a0
l:
	eX = Fn26094(m, aF, g)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cb = 0
	cc = base.B2i32(eX&255 != cb)
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cb < eZ {
		goto a1
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if g != e0 {
		goto a2
	}
	W = 0
a3:
	q = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if e != 0 {
		goto a4
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	if cS != 0 {
		aR = cS
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if cT != 0 {
		aR = cT
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aP = 0
	fS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fS <= aP {
		goto a5
	}
	cX = 0
a6:
	cY = cX
a7:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = Fn26086(m, cY, fZ, f0, l1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = c0
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f3 {
		ac = q
		goto a8
	}
	aR = c0
I:
	f4 = Fn26093(m, aR, q)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	ac = f4
a8:
	if h < ac {
		goto a9
	}
	c1 = ac
ba:
	if 0 < ac {
		goto bb
	}
	c2 = h
bc:
	aS = W
	t = c2
J:
	f6 = Fn25085(m, l0, g, t)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		aT = t
		aU = g
		goto o
	}
	if aS != 0 {
		l = aC
		n = t
		o = g
		goto c
	}
	aT = t
	aU = g
	goto o
as:
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	if eM != 23936248 {
		goto bd
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eN {
		aE = aD
		goto q
	}
	switch int32(1) {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b6 = 0
bg:
	b7 = b6
	goto at
bd:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	b8 = 0
	goto au
q:
	b6 = aE
	goto bg
r:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if eQ == 0 {
		aE = aD
		goto q
	}
	b4 = Fn25584(m, V)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if eR != 0 {
		goto bh
	}
	b5 = 8454427
bi:
	aE = b5
	goto q
bj:
	eP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	V = eP + 88
	goto r
bf:
	V = C + 20
	goto r
be:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+60)))
	if eO == 0 {
		goto bj
	}
	V = C + 20
	goto r
bh:
	b5 = b4
	goto bi
a1:
	l = cc
	n = p
	o = g
	goto c
a2:
	W = cc
	goto a3
a4:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	ce = base.I32_rem_s(e-1, cd)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if e <= aG {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if e1 < e {
		goto K
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	D = e2 + ce<<4
bk:
	d = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if d == ci {
		goto bl
	}
	aH = W
bm:
	r = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if e8 == 0 {
		j = r
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if e9 <= d {
		j = r
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if fa != 0 {
		j = r
		goto d
	}
	gn = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(gn) < 281474976710656 {
		j = r
		goto d
	}
	if ci <= d {
		j = r
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if d < fb {
		j = r
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cl <= d {
		G = -1
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(E)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(cm+d<<1))))
	if F&64512 != 55296 {
		G = F
		goto h
	}
	cn = d + 1
	if cn == cl {
		G = F
		goto h
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cm+cn<<1))))
	if co&64512 != 56320 {
		G = F
		goto h
	}
	G = F<<10 + co - 56613888
h:
	fc = *(*int32)(unsafe.Add(a, uint32(ck)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+60))
	fe = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, ck, G)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe != 0 {
		j = 0
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d <= 0 {
		goto bn
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cq = 1
	cr = fh + d<<(uint(cq)%32)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(cr-2))))
	if d == cq {
		X = H
		goto s
	}
	if H&64512 != 56320 {
		X = H
		goto s
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr-4))))
	if cs&64512 != 55296 {
		X = H
		goto s
	}
	X = H + cs<<10 - 56613888
s:
	ct = X
bo:
	fi = *(*int32)(unsafe.Add(a, uint32(cp)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+64))
	fk = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, cp, ct)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	j = base.B2i32(fk == 0)
d:
	if q < d {
		goto bp
	}
	k = d
bq:
	if j == 0 {
		aS = aH
		t = k
		goto J
	}
	if k <= d {
		goto br
	}
	Z = 0
bs:
	fC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fC {
		goto bt
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	if cI != 0 {
		aN = cI
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	if cJ != 0 {
		aN = cJ
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aL = 0
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fD <= aL {
		goto bu
	}
	cN = 0
bv:
	cO = cN
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = *(*int32)(unsafe.Add(a, uint32(cP)))
	fL = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = Fn26086(m, cO, fK, fL, l1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = cQ
	fO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fO <= 0 {
		aN = cQ
		goto t
	}
	l = Z
	n = k
	o = g
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	if cd <= e-aG {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(f)+1564)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+3124))
	cf = ce << 4
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	cg = cf + e5
	gl = Fn25071(m, e4, cg+8, cg+12, f+1564)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	ch = e7 + cf
	*(*int64)(unsafe.Add(a, uint32(ch))) = gl
	D = ch
	goto bk
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = aG + 1
	goto by
bl:
	gm = *(*int64)(unsafe.Add(a, uint32(D)))
	if gm == 9223372036854775807 {
		goto bz
	}
	cj = 0
bA:
	aH = cj
	goto bm
bz:
	cj = W
	goto bA
bn:
	ct = -1
	goto bo
bp:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fm {
		s = q
		goto L
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if cv != 0 {
		aK = cv
		goto M
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if cw != 0 {
		aK = cw
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aI = 0
	fn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fn <= aI {
		goto bB
	}
	cA = 0
bC:
	cB = cA
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(cC)))
	fv = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cD = Fn26086(m, cB, fu, fv, l1)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = cD
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fy {
		s = q
		goto L
	}
	aK = cD
M:
	fz = Fn26093(m, aK, q)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	s = fz
L:
	if s < d {
		goto bE
	}
	cE = d
bF:
	if j != 0 {
		goto bG
	}
	cF = cE
bH:
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if fB <= s {
		goto bI
	}
	cG = d
bJ:
	k = cG
	goto bq
bB:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if fo != 23936248 {
		goto bK
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fp {
		aJ = aI
		goto u
	}
	switch int32(1) {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cz = 0
bN:
	cA = cz
	goto bC
bK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cB = 0
	goto bD
u:
	cz = aJ
	goto bN
v:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if fs == 0 {
		aJ = aI
		goto u
	}
	cx = Fn25584(m, Y)
	a = m.M
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if ft != 0 {
		goto bO
	}
	cy = 8454427
bP:
	aJ = cy
	goto u
bQ:
	fr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Y = fr + 88
	goto v
bM:
	Y = I + 20
	goto v
bL:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+60)))
	if fq == 0 {
		goto bQ
	}
	Y = I + 20
	goto v
bO:
	cy = cx
	goto bP
bE:
	cE = s
	goto bF
bG:
	cF = s
	goto bH
bI:
	cG = cF
	goto bJ
br:
	Z = aH
	goto bs
bt:
	l = Z
	n = k
	o = g
	goto c
t:
	fP = Fn26094(m, aN, k)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP&255 != 0 {
		goto bR
	}
	aO = 0
bS:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fR <= 0 {
		aS = aO
		t = k
		goto J
	}
	l = aO
	n = k
	o = g
	goto c
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(J)))
	if fE != 23936248 {
		goto bT
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fF {
		aM = aL
		goto w
	}
	switch int32(1) {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cM = 0
bW:
	cN = cM
	goto bv
bT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cO = 0
	goto bw
w:
	cM = aM
	goto bW
x:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if fI == 0 {
		aM = aL
		goto w
	}
	cK = Fn25584(m, aa)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fJ != 0 {
		goto bX
	}
	cL = 8454427
bY:
	aM = cL
	goto w
bZ:
	fH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aa = fH + 88
	goto x
bV:
	aa = J + 20
	goto x
bU:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+60)))
	if fG == 0 {
		goto bZ
	}
	aa = J + 20
	goto x
bX:
	cL = cK
	goto bY
bR:
	aO = Z
	goto bS
a5:
	fT = *(*int32)(unsafe.Add(a, uint32(K)))
	if fT != 23936248 {
		goto b0
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fU {
		aQ = aP
		goto y
	}
	switch int32(1) {
	case 0:
		goto b1
	case 1:
		goto b2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cW = 0
b3:
	cX = cW
	goto a6
b0:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cY = 0
	goto a7
y:
	cW = aQ
	goto b3
z:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if fX == 0 {
		aQ = aP
		goto y
	}
	cU = Fn25584(m, ab)
	a = m.M
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if fY != 0 {
		goto b4
	}
	cV = 8454427
b5:
	aQ = cV
	goto y
b6:
	fW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ab = fW + 88
	goto z
b2:
	ab = K + 20
	goto z
b1:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+60)))
	if fV == 0 {
		goto b6
	}
	ab = K + 20
	goto z
b4:
	cV = cU
	goto b5
a9:
	c1 = h
	goto ba
bb:
	c2 = c1
	goto bc
av:
	c4 = l
	goto aw
ay:
	if L != 0 {
		goto b7
	}
	c7 = -1
b8:
	*(*int32)(unsafe.Add(a, uint32(bc))) = c7
	goto az
b7:
	c7 = c6
	goto b8
aA:
	c8 = c5
	goto aB
Q:
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(da)+20)) = db
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(da)+24)) = ga - db
	goto b
R:
	gd = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dc = gd
	goto S
}
func Fn27986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 18460
	c0 = m.G0
	c = c0 - 304
	m.G0 = c
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c1 < V {
		goto H
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c3 = 25711912
	c4 = *(*int32)(unsafe.Add(a, _consts[120]))
	if c4 != c3 {
		goto I
	}
J:
	aH = *(*int32)(unsafe.Add(a, _consts[121]))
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
	db = Fn28033(m, i, w, 0)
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
	dA = Fn28002(m, b)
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
	Fn27835(m)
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
	de = Fn27957(m, b)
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
	Fn28045(m, af)
	a = m.M
	Fn28045(m, ag)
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
	dn = Fn28002(m, b)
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
	dw = Fn28002(m, b)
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
	dS = Fn28002(m, b)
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
	dX = Fn28002(m, b)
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
	ev = Fn28002(m, b)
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
	cX = Fn28039(m, b, L, 0)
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
	ak = Fn28003(m, b, av, 0, -1)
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
	Fn28038(m)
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
	ec = Fn28002(m, b)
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
	ac = 25712352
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
	cm = *(*int32)(unsafe.Add(a, _consts[122]))
	if cm != 0 {
		goto bY
	}
	cn = 25711880
	*(*int32)(unsafe.Add(a, _consts[122])) = cn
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
	eg = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[123])))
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
	cA = Fn28047(m, x, cz<<2)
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
	ci = Fn28044(m, ab<<2)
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
	*(*int32)(unsafe.Add(a, _consts[124])) = 25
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
	cE = Fn28044(m, ab)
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
	el = Fn28002(m, b)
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
	cI = Fn28047(m, P, cH)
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
	eq = Fn28002(m, b)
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
