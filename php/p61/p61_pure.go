//go:build !arm64 && !amd64

package p61

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p60"
	"unsafe"
)

func Fn464(m *base.Module, l0 int32, l1 int32) {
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
	b9 = Fn9560(m, b8, 9289535, b+16)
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
	cc = Fn513(m, b+96, cb)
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
	aJ = Fn526(m, aH, aa, aa, aa, 2)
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
	ch = Fn529(m, b+96)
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
	Fn8924(m, aK, 2, 8409144, aK)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
d:
	Fn514(m, b+96)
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
	c = Fn14131(m, 23565308)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if c != 0 {
		goto K
	}
	b2 = Fn14949(m)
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
	b6 = Fn14949(m)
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
	Fn17021(m, aE)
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
	aM = Fn14624(m, co, cp, 8824488)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aM == 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = Fn14623(m, cr, aM)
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
	cv = Fn14963(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aN = Fn14624(m, cu, ct, 8542496)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn14964(m)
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
	cG = Fn14032(m, cF, 0)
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
	f = Fn14131(m, 23564856)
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
	ad = Fn16078(m, aV)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if ad != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	Fn8924(m, 0, 2, 8826604, d - -64)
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
	Fn441(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
q:
	Fn16987(m, f)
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
	O = Fn16872(m, c, bD)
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
	Fn16448(m, O)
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
	el = Fn16535(m, bA, bB, ar, g+8)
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
	i = Fn16813(m, eo, bH, -1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if Q == 0 {
		bK = ax
		goto t
	}
	bJ = Fn14121(m, Q, g+12, 23564732)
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
	Fn16460(m, eM, 9058)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	m.G0 = g + 16
	if A != 0 {
		goto r
	}
	Fn441(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	Fn8924(m, 0, 2, 8565943, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aE = c
	goto j
af:
	Fn16987(m, f)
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
	dO = Fn16078(m, dN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dR = Fn16813(m, dQ, dO, -1)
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
	al = Fn16071(m, bs, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if al == 0 {
		goto ax
	}
	am = Fn16817(m, al, 4096, dT, -1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn14046(m, al)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if am == 0 {
		an = ak
		goto v
	}
	d4 = Fn16816(m, c+24, am)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn16966(m, am)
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
	Fn441(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = fy
	Fn8924(m, 0, 2, 9239146, d)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
e:
	Fn441(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = Fn14623(m, cA, aN)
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
	Fn14959(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn14960(m, 8976378, 21, 8668322)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aP = 0
	Fn14961(m, 11, 524550, aP, aP)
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
	cU = Fn524(m, l, f, ad)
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
	cS = Fn524(m, F, f, ad)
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
	a2 = Fn27955(m, af)
	a = m.M
	if uint32(a2) < 9 {
		goto i
	}
	ag = a2 - 8
	c2 = Fn27948(m, 8472240, af+ag)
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
	c5 = Fn16078(m, I)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn16953(m, f, c5, -1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if 0 <= c7 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	da = Fn16956(m, f, I, 4096, c9, 0)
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
	a7 = Fn16461(m, dg)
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
	Fn8924(m, bb, 2, 8832180, bb)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn16987(m, f)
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
	Fn441(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = I
	Fn8924(m, 0, 2, 9239665, d+48)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn16987(m, f)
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
	dk = Fn16989(m, c+16, f)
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
	eb = Fn17004(m, c+20, ea)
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
	Fn441(m)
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
	ai = Fn16078(m, bk)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if ai != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	Fn8924(m, 0, 2, 8826222, d+16)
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
	Fn8924(m, bj, 2, 8901141, bj)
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
	bl = Fn11641(m, n)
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
	dA = Fn16873(m, c, ai, 4096, e+16, dz)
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
	Fn9438(m, e)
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
	Fn441(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e + 16
	Fn8924(m, 0, 2, 9239700, d+32)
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
	Fn9438(m, e)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	u = aj
	goto g
a5:
	Fn27978(m, e)
	a = m.M
	u = aj
	goto g
a4:
	Fn27978(m, e)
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
	Fn14959(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn14960(m, 8978439, 296, 8433201)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bt = 0
	Fn14961(m, 11, 786690, bt, bt)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ao = 0
	goto w
ax:
	Fn14959(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn14960(m, 8974970, 327, 8433257)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	Fn14961(m, 11, 119, 8560351, L)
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
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 25508832
	goto aj
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	eR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bW = 0
	if c == bW {
		goto a8
	}
	p = Fn16872(m, c, 172)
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
	Fn16460(m, bZ, 9058)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e8 = Fn14581(m, 23565160, c+28, 0, e5, c, eR, eS, e6, e7)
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
	Fn441(m)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	b0 = 0
	Fn8924(m, b0, 2, 8444486, b0)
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
	eg = Fn16535(m, bA, bB, ar, g+8)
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
	eI = Fn16873(m, c, eG, 16, eH, bK)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aA = eI
A:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn15841(m, eK, 8983790, 433)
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
	Fn16966(m, V)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto bg
bj:
	Fn14959(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn14960(m, 8978439, 240, 8580587)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bL = 0
	Fn14961(m, 11, 786690, bL, bL)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	V = 0
	goto C
bk:
	Fn14959(m)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	Fn14960(m, 8974970, 72, 8580568)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bN = 0
	Fn14961(m, 11, 786690, bN, bN)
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
	Fn14959(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn14960(m, 8974970, 76, 8580568)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bQ = 0
	Fn14961(m, 11, 524550, bQ, bQ)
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
	Fn14959(m)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	Fn14960(m, 8981264, 170, 8676618)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bX = 0
	Fn14961(m, 11, 786690, bX, bX)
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
	e1 = Fn16687(m, X, 0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		goto bw
	}
	Fn16460(m, p, 9058)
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
	fb = Fn9569(m, l1, fa)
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
	fi = Fn9569(m, b+32, fh)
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
	Fn11797(m, C+8)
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
	Fn9631(m, C, b+32)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto by
L:
	b4 = Fn9514(m, 1, 72)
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
func Fn477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b6, b, b7, b8, b9, aR, ca, aS, cb, f, cc, cd, k, ce, cf int32
	var cg, p, ch, aT, d, ci, aU, cj, aV, aW, ck, I, aX, cl, Z, cm int32
	var cn, aY, co, aZ, cp, a0, cq, D, a1, cr, a2, cs, T, U, y, ct int32
	var q, a3, cu, cv, a4, cw, cx, cy, cz, cA, cB, a5, cC, cD, cE, cF int32
	var cG, ao, cH, cI, cJ, cK, cL, ap, cM, l, cN, cO, a6, cP, cQ, aq int32
	var cR, g, cS, V, cT, a7, cU, a8, E, cV, cW, cX, cY, cZ, a9, c0 int32
	var c1, c2, ba, W, aa, c3, c4, c5, ab, c6, c7, c8, c9, da, ar, db int32
	var dc, dd, de, df, dg, dh, bb, di, bc, bd, dj, dk, dl, be, dm, h int32
	var dn, bf, as, do, dp, dq, at, dr, bg, bh, ds, dt, n, r, du, bi int32
	var bj, dv, bk, dw, dx, bl, dy, dz, dA, dB, dC, au, dD, av, dE, bm int32
	var z, ac, dF, dG, dH, J, ad, dI, dJ, dK, ae, af, dL, e, X, dM int32
	var aw, dN, ax, F, dO, dP, dQ, bn, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, bo, d0, d1, d2, ay, d3, bp, ag, d4, d5, d6, az, d7, d8, aA int32
	var d9, ea, bq, eb, br, ec, bs, ed, ee, aB, ef, eg, eh, aC, K, ei int32
	var bt, ej, ek, bu, bv, bw, bx, el, em, en, aD, eo, ep, ah, aE, ai int32
	var by, bz, aF, eq, er, aG, aH, aI, bA, bB, bC, aJ, bD, aK, es, et int32
	var G, eu, ev, ew, bE, bF, bG, ex, bH, ey, ez, Y, bI, bJ, bK, eA int32
	var eB, eC, eD, eE, eF, eG, bL, eH, L, N, O, P, eI, eJ, bM, eK int32
	var bN, eL, eM, aL, eN, i, j, eO, eP, eQ, eR, bO, eS, bP, eT, eU int32
	var aM, eV, bQ, aN, o, A, B, C, eW, eX, eY, eZ, aO, aP, e0, e1 int32
	var e2, e3, e4, e5, H, bR, e6, aj, e7, e8, s, e9, fa, bS, Q, ak int32
	var fb, fc, fd, al, fe, ff, bT, fg, bU, bV, fh, R, bW, fi, am, fj int32
	var fk, bX, fl, fm, bY, fn, bZ, fo, fp, fq, fr, fs, ft, fu, fv, aQ int32
	var fw, fx, b0, fy, fz, b1, fA, b2, b3, fB, S, b4, fC, an, fD, fE int32
	var b5, fF, fG, fH, t, u, v, w, x, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR int32
	_, _, _, _, _, _, _, _, _, _, _ = ds, dw, d5, eW, e1, fp, fs, fG, fK, fM, fO
	c = 0
	b6 = m.G0
	b = b6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	b8 = Fn9560(m, b7, 9287504, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != -1 {
		goto B
	}
C:
	m.G0 = b + 144
	return
a:
	return
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR == 0 {
		f = c
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aS = Fn519(m, aR, ca, 5)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aS != 0 {
		f = aS
		goto r
	}
	t = c
	u = 0
	v = c
	w = c
	x = c
c:
	Fn16858(m, v)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fK = Fn14230(m, fJ)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = Fn14230(m, w)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = Fn14230(m, x)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	Fn16186(m, t)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	Fn16460(m, u, 219)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto C
r:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc & -65
	cd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	k = Fn521(m, cd, 4)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if k == 0 {
		goto D
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	p = Fn531(m, cf, cg, 1, 8622652)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if p != 0 {
		goto E
	}
	aT = k
F:
	t = c
	u = f
	v = aT
	w = 0
	x = c
	goto c
E:
	d = Fn16217(m, p, b+136)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if d == 0 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		D = c
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = Fn531(m, aZ, cp, 6, 8425703)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a0 != 0 {
		D = a0
		goto s
	}
	t = d
	u = f
	v = k
	w = p
	x = 0
	goto c
D:
	aT = 0
	goto F
G:
	aU = Fn14949(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aU == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if aV == 0 {
		goto I
	}
	I = aV
J:
	aX = aU
K:
	cl = *(*int32)(unsafe.Add(a, uint32(I)+64))
	Z = base.I32_rem_s(cl+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = Z
	cm = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if cm == Z {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(I+Z<<2))) = aX
	aY = Fn14949(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aY != 0 {
		aX = aY
		goto K
	}
	t = 0
	u = f
	v = k
	w = p
	x = c
	goto c
H:
	t = 0
	u = f
	v = k
	w = p
	x = c
	goto c
I:
	aW = Fn9514(m, 1, 72)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = aW
	I = aW
	goto J
L:
	cn = base.I32_rem_s(base.I32_extend8_s(Z+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = cn
	goto M
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 != 0 {
		goto N
	}
	T = c
O:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ct = m.G0
	q = ct - 16
	m.G0 = q
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a3
	if d == a3 {
		goto P
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = Fn16077(m, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 22 {
		goto Q
	}
	cD = Fn16209(m, d, 2, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if U != 0 {
		goto t
	}
	if cD == 0 {
		goto t
	}
	Fn14959(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn14960(m, 8984985, 239, 8404876)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 33, 122, ao, ao)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	H = ao
e:
	m.G0 = q + 16
	if H != 0 {
		goto R
	}
	b1 = Fn14949(m)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if b1 != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
U:
	if T == 0 {
		t = d
		u = f
		v = k
		w = p
		x = D
		goto c
	}
u:
	fG = Fn14230(m, T)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	t = d
	u = f
	v = k
	w = p
	x = D
	goto c
N:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a2 = Fn531(m, a1, cr, 7, 8425703)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if a2 == 0 {
		t = d
		u = f
		v = k
		w = p
		x = D
		goto c
	}
	T = a2
	goto O
P:
	Fn14959(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn14960(m, 8984985, 228, 8404876)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a4 = 0
	Fn14961(m, 33, 143, a4, a4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	H = c
	goto e
Q:
	Fn14959(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn14960(m, 8984985, 233, 8404876)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a5 = 0
	Fn14961(m, 33, 113, a5, a5)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	H = c
	goto e
t:
	if y&65536 == 0 {
		goto h
	}
	cI = Fn16209(m, d, 2, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	if cI != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn14960(m, 8984985, 252, 8404876)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 33, 118, ap, ap)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	H = ap
	goto e
h:
	l = Fn16215(m, d)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if l != 0 {
		goto V
	}
W:
	Fn14959(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn14960(m, 8984985, 260, 8404876)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 33, 123, aq, aq)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	H = aq
	goto e
X:
	g = Fn16221(m, d, f, y)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if g == 0 {
		goto Y
	}
	if d != 0 {
		goto Z
	}
	V = 0
aa:
	if V == 0 {
		goto ab
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	a7 = cT
ac:
	if V == 0 {
		goto ad
	}
	cU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a8 = cU
ae:
	E = Fn16923(m, a7, a8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if E == 0 {
		goto g
	}
	if y&32 != 0 {
		goto i
	}
	cW = Fn16832(m, q+12, f, 4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto g
	}
	cY = Fn16213(m, d)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a9 = y & 8
	if a9 == 0 {
		goto af
	}
ag:
	if g == 0 {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = c2
ai:
	if ba <= 0 {
		goto i
	}
	W = 0
aj:
	aa = 0
	if g == aa {
		ab = aa
		goto j
	}
	if W < 0 {
		ab = aa
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c3 <= W {
		ab = aa
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+W<<2)))
	ab = c5
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c7 = Fn16926(m, E, k, ab, c6)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		goto ak
	}
	if a9 == 0 {
		goto al
	}
am:
	if y&8192 == 0 {
		goto an
	}
ao:
	dg = Fn16911(m, E)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if 0 < dg {
		goto ap
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+100))
	Fn14959(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn14960(m, 8984985, 297, 8404876)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if uint32(bd) <= 103 {
		goto aq
	}
	be = 8590004
ar:
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	Fn14961(m, 33, 117, 8571263, q)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
g:
	bQ = 0
as:
	aN = 0
	o = aN
	A = aN
	B = aN
	C = bQ
d:
	if y&1 != 0 {
		goto at
	}
au:
	Fn16925(m, E)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	Fn15841(m, C, 8984985, 354)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	if o == U {
		goto k
	}
	aO = o
av:
	aP = Fn14253(m, aO)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = Fn14230(m, aO)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if aP == 0 {
		goto k
	}
	if aP != U {
		aO = aP
		goto av
	}
k:
	Fn16448(m, g)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn16448(m, e4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	H = A
	goto e
V:
	if l == 0 {
		goto aw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	a6 = cO
ax:
	if a6 != 0 {
		goto X
	}
	goto W
aw:
	a6 = -1
	goto ax
Y:
	H = 0
	goto e
Z:
	V = d + 24
	goto aa
ab:
	a7 = 0
	goto ac
ad:
	a8 = 0
	goto ae
i:
	h = Fn16202(m, d, U)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	bf = y & 1
	if bf != 0 {
		goto ay
	}
	n = D
az:
	r = Fn15838(m, 4096, 8984985, 319)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if r == 0 {
		goto aA
	}
	bj = Fn14239(m, h, r, 4096)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if 0 < bj {
		goto aB
	}
aC:
	if bf == 0 {
		goto v
	}
	dz = Fn14508(m, n, D)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto v
	}
	Fn14959(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn14960(m, 8984985, 331, 8404876)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	au = 0
	Fn14961(m, 33, 129, au, au)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	o = h
	A = au
	B = n
	C = r
	goto d
af:
	c0 = Fn16832(m, q+12, cY, 4)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto g
	}
	goto ag
ah:
	ba = -1
	goto ai
ak:
	Fn14959(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn14960(m, 8984985, 286, 8404876)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 33, 524299, ar, ar)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bQ = ar
	goto as
al:
	dc = Fn16935(m, E, 8676535)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		goto g
	}
	goto am
an:
	de = *(*int32)(unsafe.Add(a, uint32(d)+20))
	df = *(*int32)(unsafe.Add(a, uint32(de)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = df
	goto ao
ap:
	bb = W + 1
	if g == 0 {
		goto aD
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = di
aE:
	if bc <= bb {
		goto i
	}
	W = bb
	goto aj
aD:
	bc = -1
	goto aE
aq:
	dl = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[4])))
	be = dl
	goto ar
ay:
	as = Fn14229(m, 23329356)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if as == 0 {
		goto aF
	}
	bh = 0
	ds = Fn14237(m, as, 130, bh, bh)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	n = as
	goto az
aF:
	Fn14959(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn14960(m, 8984985, 311, 8404876)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 33, 524320, at, at)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bg = 0
	o = h
	A = bg
	B = bg
	C = at
	goto d
aA:
	bi = 0
	o = h
	A = bi
	B = n
	C = bi
	goto d
aB:
	bk = bj
aG:
	if n != 0 {
		goto aH
	}
aI:
	bl = Fn14239(m, h, r, 4096)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if 0 < bl {
		bk = bl
		goto aG
	}
	goto aC
aH:
	dw = Fn14242(m, n, r, bk)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aI
v:
	av = 1
	if y&4 != 0 {
		o = h
		A = av
		B = n
		C = r
		goto d
	}
	if l == 0 {
		goto aJ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = dE
aK:
	if bm <= 0 {
		o = h
		A = av
		B = n
		C = r
		goto d
	}
	z = 0
aL:
	ac = 0
	if l == ac {
		J = ac
		goto l
	}
	if z < 0 {
		J = ac
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if dF <= z {
		J = ac
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+z<<2)))
	J = dH
l:
	ad = 0
	if g == ad {
		ae = ad
		goto m
	}
	if z < 0 {
		ae = ad
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if dI <= z {
		ae = ad
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+z<<2)))
	ae = dK
m:
	af = 0
	dL = m.G0
	e = dL - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = af
	if d != 0 {
		goto aM
	}
	X = af
aN:
	if X == 0 {
		goto aO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	aw = dM
aP:
	if X == 0 {
		goto aQ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ax = dN
aR:
	F = Fn15015(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if F == 0 {
		goto aS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = Fn16077(m, dS)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 22 {
		goto w
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = Fn16077(m, dV)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 24 {
		goto w
	}
	Fn14959(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn14960(m, 8976244, 1060, 8404970)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bo = 0
	Fn14961(m, 33, 114, bo, bo)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	i = 0
	j = af
b:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Fn15841(m, eO, 8976244, 1147)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn15016(m, F)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn15012(m, i)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	m.G0 = e + 96
	if 0 < j {
		goto aT
	}
	Fn14959(m)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	Fn14960(m, 8984985, 343, 8404876)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aM = 0
	Fn14961(m, 33, 105, aM, aM)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	o = h
	A = aM
	B = n
	C = r
	goto d
aJ:
	bm = -1
	goto aK
aM:
	X = d + 24
	goto aN
aO:
	aw = 0
	goto aP
aQ:
	ax = 0
	goto aR
aS:
	Fn14959(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn14960(m, 8976244, 1055, 8404970)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bn = 0
	Fn14961(m, 33, 524294, bn, bn)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	i = 0
	j = af
	goto b
w:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ay = Fn16077(m, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if h == 0 {
		goto x
	}
	bp = h
aU:
	ag = Fn14254(m, bp, 520)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if ag == 0 {
		goto x
	}
	d5 = Fn14237(m, ag, 120, 0, e+92)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if az == 0 {
		goto aV
	}
	if az == 0 {
		goto aW
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	bq = ea
aX:
	eb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if ay == eb {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if br == 0 {
		goto aY
	}
	ec = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = ec
aZ:
	ed = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if ay == ed {
		goto y
	}
	if ag == 0 {
		goto a0
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	aB = ee
a1:
	if aB != 0 {
		bp = aB
		goto aU
	}
x:
	Fn14959(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14960(m, 8976244, 1069, 8404970)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 33, 108, aL, aL)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	i = 0
	j = aL
	goto b
a2:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+92))
	eg = Fn15030(m, F, ef)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto n
	}
	aC = 0
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K == aC {
		Y = aC
		goto o
	}
	if K == 0 {
		goto a3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(K)))
	bt = ei
a4:
	if bt == 0 {
		Y = aC
		goto o
	}
	ej = Fn15025(m, F, e+16, e+12)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto n
	}
	bu = 108
	bv = 1106
	bw = 0
	bx = Fn16813(m, K, 51, -1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if bx < 0 {
		goto p
	}
	em = Fn16814(m, K, bx)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aD = Fn16822(m, em, 0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if aD == 0 {
		goto p
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ep != 4 {
		goto p
	}
	ah = 0
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE == ah {
		L = ah
		N = bw
		O = bu
		P = bv
		goto f
	}
	ai = -1
	by = 101
	bz = 1110
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF != eq {
		L = ah
		N = ai
		O = by
		P = bz
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aG = 0
	if aF == aG {
		aK = aG
		goto z
	}
	aH = er
	aI = e + 16
	bA = aF
a5:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bB == bC {
		goto a6
	}
	aK = bB - bC
z:
	if aK != 0 {
		L = ah
		N = ai
		O = by
		P = bz
		goto f
	}
	es = Fn16069(m, ay)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	G = Fn15034(m, aw, es, ax)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if G == 0 {
		goto n
	}
	ev = Fn15022(m, F, G)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto a7
	}
	bE = 524301
	bF = 1124
	bG = Fn14121(m, K, e+88, 23542560)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if bG <= 0 {
		L = G
		N = ai
		O = bE
		P = bF
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bH == 0 {
		L = G
		N = ai
		O = bE
		P = bF
		goto f
	}
	ey = Fn15023(m, F, bH, bG)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 0 {
		Y = G
		goto o
	}
	i = G
	j = 0
	goto b
aV:
	Fn14959(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 1074, 8404970)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 33, 786691, aA, aA)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	i = 0
	j = aA
	goto b
y:
	goto a2
aW:
	bq = 0
	goto aX
aY:
	bs = 0
	goto aZ
a0:
	aB = 0
	goto a1
n:
	bN = 0
	i = bN
	j = bN
	goto b
f:
	Fn14959(m)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn14960(m, 8976244, P, 8404970)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bM = 0
	Fn14961(m, 33, O, bM, bM)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	i = L
	j = N
	goto b
p:
	L = 0
	N = bw
	O = bu
	P = bv
	goto f
o:
	bI = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bJ = -1
	bK = Fn16834(m, ae)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if bK == 0 {
		i = Y
		j = bJ
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(bI)))
	eD = Fn15628(m, F, eB, eC, bK, aw, ax)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if 0 < eD {
		goto a8
	}
	Fn14959(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn14960(m, 8976244, 1141, 8404970)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bL = 0
	Fn14961(m, 33, 105, bL, bL)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	i = Y
	j = bJ
	goto b
a3:
	bt = -1
	goto a4
a6:
	aJ = 1
	bD = bA - aJ
	if bD != 0 {
		aH = aH + aJ
		aI = aI + aJ
		bA = bD
		goto a5
	}
	aK = aG
	goto z
a7:
	i = G
	j = 0
	goto b
a8:
	i = Y
	j = 1
	goto b
aT:
	bO = z + 1
	if l == 0 {
		goto a9
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l)))
	bP = eS
ba:
	if bO < bP {
		z = bO
		goto aL
	}
	o = h
	A = av
	B = n
	C = r
	goto d
a9:
	bP = -1
	goto ba
at:
	eW = Fn14230(m, B)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto au
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR == 0 {
		goto U
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aj = Fn531(m, bR, e6, 3, 8425703)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if aj != 0 {
		goto bb
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	Fn8924(m, 0, 2, 8752018, b)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
A:
	if T == 0 {
		t = d
		u = f
		v = k
		w = p
		x = D
		goto c
	}
	aQ = 0
	fw = Fn16133(m, 10238, 9164731, T, d, aQ, aQ, aQ)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw != 0 {
		goto u
	}
	b0 = 0
	Fn8924(m, b0, 2, 8831582, b0)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn441(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto u
bb:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	s = Fn16221(m, d, f, e8)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if s != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	Fn441(m)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = Fn14230(m, aj)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto A
bc:
	if s == 0 {
		goto bd
	}
	fa = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = fa
be:
	if 0 < bS {
		goto bf
	}
bg:
	Fn16448(m, s)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = Fn14230(m, aj)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto A
bd:
	bS = -1
	goto be
bf:
	Q = c
bh:
	ak = 0
	if s == ak {
		al = ak
		goto q
	}
	if Q < 0 {
		al = ak
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(s)))
	if fb <= Q {
		al = ak
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+Q<<2)))
	al = fd
q:
	fe = Fn16152(m, aj, al)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto bi
	}
bj:
	bY = Q + 1
	if s == 0 {
		goto bk
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = fn
bl:
	if bY < bZ {
		Q = bY
		goto bh
	}
	goto bg
bi:
	bT = Fn14949(m)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if bT != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn8924(m, 0, 2, 8954912, b+16)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto bj
bm:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	if bU == 0 {
		goto bo
	}
	R = bU
bp:
	bW = bT
bq:
	fi = *(*int32)(unsafe.Add(a, uint32(R)+64))
	am = base.I32_rem_s(fi+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = am
	fj = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if fj == am {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(R+am<<2))) = bW
	bX = Fn14949(m)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if bX != 0 {
		bW = bX
		goto bq
	}
	goto bn
bo:
	bV = Fn9514(m, 1, 72)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = bV
	R = bV
	goto bp
br:
	fk = base.I32_rem_s(base.I32_extend8_s(am+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = fk
	goto bs
bk:
	bZ = -1
	goto bl
S:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b2 == 0 {
		goto bt
	}
	S = b2
bu:
	b4 = b1
bv:
	fC = *(*int32)(unsafe.Add(a, uint32(S)+64))
	an = base.I32_rem_s(fC+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = an
	fD = *(*int32)(unsafe.Add(a, uint32(S)+68))
	if fD == an {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(S+an<<2))) = b4
	b5 = Fn14949(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if b5 != 0 {
		b4 = b5
		goto bv
	}
	goto T
bt:
	b3 = Fn9514(m, 1, 72)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b3
	S = b3
	goto bu
bw:
	fE = base.I32_rem_s(base.I32_extend8_s(an+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = fE
	goto bx
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, aO, b6, b7, b8, b9, ca, cb, a8, cc, cd, a9, ce, cf, H, W int32
	var i, cg, ch, ci, cj, ck, cl, cm, cn, co, I, cp, cq, cr, ba, cs int32
	var e, ct, bb, an, cu, cv, cw, cx, cy, cz, bc, cA, cB, cC, cD, cE int32
	var X, ao, cF, cG, bd, s, be, cH, ap, bf, bg, J, bh, Y, y, Z int32
	var b, bi, aP, bj, f, t, aq, aQ, cI, ar, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, K, g, cU, as, at, cV, au, cW, cX, cY, cZ int32
	var c0, c1, bk, c2, c3, c4, c5, c6, j, c7, c8, bl, c9, av, bm, da int32
	var db, dc, dd, aR, de, aw, df, dg, dh, di, dj, bn, aa, bo, ab, aS int32
	var dk, dl, bp, dm, bq, ac, ad, br, bs, bt, bu, bv, bw, aT, w, aU int32
	var o, L, ax, q, aV, dn, ay, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, N, h, dz, az, aA, dA, aB, dB, dC, dD, dE, dF, dG, bx int32
	var dH, dI, dJ, dK, dL, k, dM, dN, by, dO, aC, bz, dP, dQ, dR, dS int32
	var aW, dT, aD, dU, dV, dW, dX, dY, bA, ae, bB, aX, aE, D, dZ, d0 int32
	var bC, d1, bD, bE, l, bF, af, aY, aZ, ag, O, d2, aF, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, P, bG, ee, ef, eg, eh, ei, ej int32
	var bH, ek, el, em, en, eo, u, ah, E, z, F, a0, aG, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, Q, eA, bI, eB, bJ, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, bK, eL, d, eM, bL, eN, eO, bM, v, bN int32
	var eP, aH, bO, R, bP, bQ, ai, A, aj, c, bR, aI, bS, B, a1, C int32
	var aJ, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, S, aK, a2, e1 int32
	var e2, bT, e3, ak, bU, bV, bW, bX, bY, r, a3, p, a4, G, a5, aL int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, T, bZ, U, ff, fg int32
	var b0, fh, b1, b2, n, b3, al, b4, fi, a6, am, a7, aM, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, V, b5, aN, ft int32
	x = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if aO == x {
		goto K
	}
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = 0
	if l3 == -5 {
		goto M
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if l2 < ef {
		u = x
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if eg < l2 {
		u = x
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if l1 < eh {
		u = x
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if ei < l1 {
		u = x
		goto c
	}
	if aO != 0 {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = *(*int32)(unsafe.Add(a, uint32(em+l2<<2)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en+l1))))
	u = eo
c:
	if l1 < 0 {
		goto a
	}
	if l3 == u {
		goto a
	}
	if l2 < 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah < l1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E < l2 {
		goto a
	}
	if uint32(ah) <= 3 {
		goto O
	}
	eC = Fn2084(m, E, ah)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto b
	}
	if eC != 0 {
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eG = base.I32_div_s(eE*eF, int32(4))
	eH = Fn2084(m, 16, eG)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	if eH != 0 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = 4
	eL = base.I32_div_s(eJ*eK, bK)
	d = Fn9497(m, eL<<(uint(bK)%32))
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto b
	}
	if d == 0 {
		goto d
	}
	bL = l2 + 1
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = eN * eO
	if bM < 4 {
		v = d
		goto z
	}
	if E <= bL {
		v = d
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	v = d + 16
z:
	bN = 4
	eP = base.I32_div_s(bM, bN)
	if uint32(d+eP<<(uint(bN)%32)) <= uint32(v) {
		aH = v
		goto A
	}
	if E <= l2 {
		aH = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	aH = v + 16
A:
	if uint32(aH) <= uint32(d) {
		aN = d
		goto o
	}
	bO = ah + 1
	R = aH
	bP = x
P:
	bQ = R - 4
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)))
	A = R - 16
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	c = ai + aj
	bR = R - 8
	aI = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = R - 12
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	if B < 0 {
		goto Q
	}
	a1 = B << 2
	C = B
R:
	aJ = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if c < eQ {
		S = aJ
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if eR < c {
		S = aJ
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if C < eS {
		S = aJ
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if eT < C {
		S = aJ
		goto e
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if eU != 0 {
		goto S
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+c<<2)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+C))))
	S = e0
e:
	if u != S {
		goto T
	}
	Fn2115(m, l0, C, c, l3)
	a = m.M
	if 0 < C {
		a1 = a1 - 4
		C = C - 1
		goto R
	}
	aK = -1
U:
	if B <= aK {
		goto V
	}
	a2 = aK + 1
	if uint32(B) <= uint32(a2) {
		goto W
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = 4
	e3 = base.I32_div_s(e1*e2, bT)
	if uint32(d+e3<<(uint(bT)%32)) <= uint32(A) {
		goto X
	}
	if aj < 0 {
		goto Y
	}
	if E <= aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = a2
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(bR))) = B - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0 - ai
	ak = R
p:
	bV = B + 1
	bW = ak
	bX = a2
	bY = 0
aa:
	r = bV
	a3 = bY
	p = bW
	a4 = bX
B:
	if a3 == 0 {
		goto ab
	}
	if aI <= r {
		goto C
	}
	if aI < r {
		goto ac
	}
	b4 = aI
ad:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	a6 = r<<2 + 4
	am = r
ae:
	a7 = am + 1
	aM = 0
	if c < fi {
		V = aM
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if fj < c {
		V = aM
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if a7 < fk {
		V = aM
		goto f
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if fl <= am {
		V = aM
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if fm != 0 {
		goto af
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+c<<2)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+am+1))))
	V = fs
f:
	if u != V {
		goto ag
	}
	b5 = am + 1
	r = b5
	a3 = 0
	a4 = b5
	goto B
d:
	return
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b6 <= l3 {
		goto d
	}
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = b7
	goto d
o:
	Fn9438(m, aN)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	goto a
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if b8 == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if l2 < b9 {
		H = 0
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if ca < l2 {
		H = 0
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if l1 < cb {
		H = 0
		goto g
	}
	a8 = 0
	if aO == a8 {
		H = a8
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if cc < l1 {
		H = 0
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	a9 = 2
	ce = *(*int32)(unsafe.Add(a, uint32(cd+l2<<(uint(a9)%32))))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+l1<<(uint(a9)%32))))
	H = base.B2i32(cf == -5)
g:
	if l1 < 0 {
		goto a
	}
	if H != 0 {
		goto a
	}
	if l2 < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W < l1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < l2 {
		goto a
	}
	cg = Fn2084(m, i, W)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = base.I32_div_s(ci*cj, int32(4))
	cl = Fn2084(m, 16, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if cl != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn9498(m, cn*co, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if I == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = 4
	cs = base.I32_div_s(cq*cr, ba)
	e = Fn9497(m, cs<<(uint(ba)%32))
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if e == 0 {
		goto ah
	}
	bb = l2 + 1
	an = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if l2 < cu {
		X = an
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if cv < l2 {
		X = an
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if l1 < cw {
		X = an
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if cx < l1 {
		X = an
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if cy != 0 {
		goto ai
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+l2<<2)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+l1))))
	X = cE
q:
	ao = X
aj:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = cF * cG
	if bd < 4 {
		s = e
		goto D
	}
	if i <= bb {
		s = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	s = e + 16
D:
	be = 4
	cH = base.I32_div_s(bd, be)
	if uint32(e+cH<<(uint(be)%32)) <= uint32(s) {
		ap = s
		goto E
	}
	if i <= l2 {
		ap = s
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	ap = s + 16
E:
	if uint32(e) < uint32(ap) {
		goto ak
	}
al:
	Fn9438(m, I)
	a = m.M
	ee = m.ExcPending
	if ee == 0 {
		aN = e
		goto o
	}
b:
	return
ah:
	aN = I
	goto o
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	bc = 2
	cA = *(*int32)(unsafe.Add(a, uint32(cz+l2<<(uint(bc)%32))))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+l1<<(uint(bc)%32))))
	ao = cB
	goto aj
ak:
	bf = x
	bg = x
	J = ap
am:
	bh = J - 4
	Y = *(*int32)(unsafe.Add(a, uint32(bh)))
	y = J - 16
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	b = Y + Z
	bi = J - 8
	aP = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = J - 12
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	if f < 0 {
		goto an
	}
	t = f
	aq = I + (b + f*i)
	aQ = f << 2
ao:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cI != 0 {
		goto ap
	}
	ar = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if b < cJ {
		K = ar
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if cK < b {
		K = ar
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if t < cL {
		K = ar
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if cM < t {
		K = ar
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if cN != 0 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+b<<2)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+t))))
	K = cT
h:
	if K != ao {
		goto ar
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if g == 0 {
		goto as
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = base.I32_rem_s(t, cU)
	at = 0
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = base.I32_rem_s(b, cV)
	cW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if au < cW {
		j = at
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if cX < au {
		j = at
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if as < cY {
		j = at
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if cZ < as {
		j = at
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if c0 != 0 {
		goto at
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+au<<2)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+as))))
	j = c6
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if c7 == j {
		goto au
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if c9 != 0 {
		goto av
	}
	if bl != 0 {
		goto aw
	}
	aw = g + j<<2
	df = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(aw+1040)))
	dh = *(*int32)(unsafe.Add(a, uint32(aw+2064)))
	di = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	dj = Fn2112(m, l0, df, dg, dh, di)
	a = m.M
	bn = dj
ax:
	aa = bn
r:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bo)
	Fn2115(m, l0, t, b, aa)
	a = m.M
	if 0 < t {
		t = t - bo
		aq = aq + (0 - i)
		aQ = aQ - 4
		goto ao
	}
	ab = -1
F:
	if f <= ab {
		goto ay
	}
	aS = ab + 1
	if uint32(f) <= uint32(aS) {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = 4
	dm = base.I32_div_s(dk*dl, bp)
	if uint32(e+dm<<(uint(bp)%32)) <= uint32(y) {
		goto aA
	}
	if Z < 0 {
		goto aB
	}
	if i <= Z {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = aS
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f - bq
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0 - Y
	ac = J
	ad = f + bq
s:
	bs = ad
	bt = aS
	bu = ac
	bv = f
	bw = 0
aD:
	aT = bw
	w = bs
	aU = bt
	o = bu
	L = bv
G:
	if aT == 0 {
		goto aE
	}
	if aP <= L {
		bG = w
		goto aF
	}
	aY = I + (b + i*(L+1))
	aZ = L<<2 + 4
	ag = L
aG:
	O = ag + 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if d2 == 0 {
		goto aH
	}
aI:
	if aP != O {
		aY = aY + i
		aZ = aZ + 4
		ag = O
		goto aG
	}
	bG = O
aF:
	if uint32(e) < uint32(o) {
		bf = bG
		bg = aU
		J = o
		goto am
	}
	goto al
H:
	bs = bf
	bt = bg
	bu = y
	bv = br
	bw = 1
	goto aD
an:
	br = f
	goto H
ap:
	ab = t
	goto F
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+b<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+aQ)))
	K = cQ
	goto h
ar:
	ab = t
	goto F
as:
	aa = -1
	goto r
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	bk = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+au<<(uint(bk)%32))))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+as<<(uint(bk)%32))))
	j = c3
	goto i
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	aa = c8
	goto r
av:
	if bl != 0 {
		bn = j
		goto ax
	}
	av = g + j<<2
	bm = 16
	da = *(*int32)(unsafe.Add(a, uint32(av+bm)))
	db = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[14])))
	dc = *(*int32)(unsafe.Add(a, uint32(av+1040)))
	dd = *(*int32)(unsafe.Add(a, uint32(av+2064)))
	aa = da<<(uint(bm)%32) + db<<24 + dc<<8 + dd
	goto r
aw:
	aR = 255
	de = Fn2112(m, l0, int32(uint32(j)>>16)&aR, int32(uint32(j)>>8)&aR, j&aR, int32(uint32(j)>>24)&127)
	a = m.M
	aa = de
	goto r
ay:
	br = ab
	goto H
az:
	ac = y
	ad = f + 1
	goto s
aA:
	ac = y
	ad = f + 1
	goto s
aB:
	ac = y
	ad = f + 1
	goto s
aC:
	ac = y
	ad = f + 1
	goto s
aE:
	if W <= w {
		aE = w
		D = w
		goto w
	}
	ax = I + (b + w*i)
	q = w
	aV = w << 2
aJ:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dn != 0 {
		aE = q
		D = q
		goto w
	}
	ay = 0
	do = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if b < do {
		N = ay
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if dp < b {
		N = ay
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if q < dq {
		N = ay
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if dr < q {
		N = ay
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if ds != 0 {
		goto aK
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+b<<2)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+q))))
	N = dy
j:
	if N != ao {
		aE = q
		D = q
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if h == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = base.I32_rem_s(q, dz)
	aA = 0
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = base.I32_rem_s(b, dA)
	dB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if aB < dB {
		k = aA
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	if dC < aB {
		k = aA
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if az < dD {
		k = aA
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if dE < az {
		k = aA
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if dF != 0 {
		goto aM
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+aB<<2)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+az))))
	k = dL
k:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	if dM == k {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if dO != 0 {
		goto aO
	}
	if by != 0 {
		goto aP
	}
	aD = h + k<<2
	dU = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	dV = *(*int32)(unsafe.Add(a, uint32(aD+1040)))
	dW = *(*int32)(unsafe.Add(a, uint32(aD+2064)))
	dX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14])))
	dY = Fn2112(m, l0, dU, dV, dW, dX)
	a = m.M
	bA = dY
aQ:
	ae = bA
t:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bB)
	Fn2115(m, l0, q, b, ae)
	a = m.M
	aX = q + bB
	if W != aX {
		ax = ax + i
		q = aX
		aV = aV + 4
		goto aJ
	}
	aE = aX
	D = W
w:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = 4
	d1 = base.I32_div_s(dZ*d0, bC)
	bD = e + d1<<(uint(bC)%32)
	if uint32(bD) <= uint32(o) {
		l = o
		goto x
	}
	bE = b + Y
	if bE < 0 {
		l = o
		goto x
	}
	if i <= bE {
		l = o
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D - 1
	l = o + 16
x:
	bF = aP + 1
	if D <= bF {
		af = l
		goto u
	}
	if uint32(bD) <= uint32(l) {
		af = l
		goto u
	}
	if Z < 0 {
		af = l
		goto u
	}
	if i <= Z {
		af = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0 - Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D - 1
	af = l + 16
u:
	aT = 1
	w = aE
	o = af
	L = D
	goto G
aK:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	du = *(*int32)(unsafe.Add(a, uint32(dt+b<<2)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+aV)))
	N = dv
	goto j
aL:
	ae = -1
	goto t
aM:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	bx = 2
	dH = *(*int32)(unsafe.Add(a, uint32(dG+aB<<(uint(bx)%32))))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+az<<(uint(bx)%32))))
	k = dI
	goto k
aN:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	ae = dN
	goto t
aO:
	if by != 0 {
		bA = k
		goto aQ
	}
	aC = h + k<<2
	bz = 16
	dP = *(*int32)(unsafe.Add(a, uint32(aC+bz)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14])))
	dR = *(*int32)(unsafe.Add(a, uint32(aC+1040)))
	dS = *(*int32)(unsafe.Add(a, uint32(aC+2064)))
	ae = dP<<(uint(bz)%32) + dQ<<24 + dR<<8 + dS
	goto t
aP:
	aW = 255
	dT = Fn2112(m, l0, int32(uint32(k)>>16)&aW, int32(uint32(k)>>8)&aW, k&aW, int32(uint32(k)>>24)&127)
	a = m.M
	ae = dT
	goto t
aR:
	aT = 0
	w = O
	aU = O
	L = ag
	goto G
aH:
	aF = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if b < d3 {
		P = aF
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if d4 < b {
		P = aF
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if O < d5 {
		P = aF
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if d6 <= ag {
		P = aF
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if d7 != 0 {
		goto aS
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+b<<2)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec+ag+1))))
	P = ed
l:
	if P == ao {
		goto aR
	}
	goto aI
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+b<<2)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+aZ)))
	P = ea
	goto l
N:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	bH = 2
	ek = *(*int32)(unsafe.Add(a, uint32(ej+l2<<(uint(bH)%32))))
	el = *(*int32)(unsafe.Add(a, uint32(ek+l1<<(uint(bH)%32))))
	u = el
	goto c
O:
	z = l2
aT:
	F = l1
	a0 = l1 << 2
aU:
	aG = 0
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if z < ep {
		Q = aG
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if eq < z {
		Q = aG
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if F < er {
		Q = aG
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if es < F {
		Q = aG
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if et != 0 {
		goto aV
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+z<<2)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey+F))))
	Q = ez
m:
	if Q != u {
		goto a
	}
	Fn2115(m, l0, F, z, l3)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bI = 1
	if F < eA-bI {
		F = F + bI
		a0 = a0 + 4
		goto aU
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = 1
	if z < eB-bJ {
		z = z + bJ
		goto aT
	}
	goto a
aV:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+z<<2)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+a0)))
	Q = ew
	goto m
aW:
	aN = d
	goto o
I:
	bV = bU
	bW = A
	bX = bP
	bY = 1
	goto aa
Q:
	bU = B
	goto I
S:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	eW = *(*int32)(unsafe.Add(a, uint32(eV+c<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+a1)))
	S = eX
	goto e
T:
	aK = C
	goto U
V:
	bU = aK
	goto I
W:
	ak = A
	goto p
X:
	ak = A
	goto p
Y:
	ak = A
	goto p
Z:
	ak = A
	goto p
aX:
	if uint32(d) < uint32(p) {
		R = p
		bP = a4
		goto P
	}
	goto aW
ab:
	if ah < r {
		U = r
		goto J
	}
	G = r
	a5 = r << 2
aY:
	aL = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if c < e4 {
		T = aL
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if e5 < c {
		T = aL
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if G < e6 {
		T = aL
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if e7 < G {
		T = aL
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if e8 != 0 {
		goto aZ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+c<<2)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+G))))
	T = fe
n:
	if T != u {
		U = G
		goto J
	}
	Fn2115(m, l0, G, c, l3)
	a = m.M
	bZ = G + 1
	if bO != bZ {
		G = bZ
		a5 = a5 + 4
		goto aY
	}
	U = bO
J:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = 4
	fh = base.I32_div_s(ff*fg, b0)
	b1 = d + fh<<(uint(b0)%32)
	if uint32(b1) <= uint32(p) {
		n = p
		goto y
	}
	b2 = c + ai
	if b2 < 0 {
		n = p
		goto y
	}
	if E <= b2 {
		n = p
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U - 1
	n = p + 16
y:
	b3 = aI + 1
	if U <= b3 {
		al = n
		goto v
	}
	if uint32(b1) <= uint32(n) {
		al = n
		goto v
	}
	if aj < 0 {
		al = n
		goto v
	}
	if E <= aj {
		al = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0 - ai
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = U - 1
	al = n + 16
v:
	r = U
	a3 = 1
	p = al
	goto B
aZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+c<<2)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+a5)))
	T = fb
	goto n
C:
	goto aX
ac:
	b4 = r
	goto ad
af:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+c<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+a6)))
	V = fp
	goto f
ag:
	if b4 == a7 {
		goto C
	}
	a6 = a6 + 4
	am = a7
	goto ae
}
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3977(m, l0, l1)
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
	cj = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ck = Fn9561(m, aF, aJ, 8719098, b+128)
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
	cC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cC
J:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+267)))
	if cD == 0 {
		goto K
	}
L:
	cF = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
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
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn3948(m, c, 1, aO)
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
	aP = 9355702
V:
	cO = Fn27955(m, aP)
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
	aQ = 9157211
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aR != 0 {
		goto W
	}
	aV = aQ
X:
	A = aV
	B = 0
g:
	cR = Fn27806(m, B)
	a = m.M
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cT = Fn27806(m, cS)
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
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if cU == 0 {
		goto Y
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if aZ != 0 {
		goto Z
	}
	a0 = 9355702
aa:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if a1 != 0 {
		goto ab
	}
	a2 = 9355702
ac:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if a3 != 0 {
		goto ad
	}
	a4 = 9355702
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	cW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a5 != 0 {
		goto af
	}
	a6 = 9355702
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = 0
	f = Fn11845(m, a7, 8558603, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	cY = 25636484
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a8 == 0 {
		goto ah
	}
	X = a8
ai:
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	c1 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	c4 = Fn27942(m, D+16, f+16, bb)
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
	j = Fn27977(m, av)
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
	eb = *(*int32)(unsafe.Add(a, _consts[22]))
	ec = Fn11512(m, f+16, ea, j, eb)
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
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	if bH == -1 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, _consts[24]))
	if bI < bH {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	Fn8924(m, 0, 2, 9241004, b+80)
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
	Fn11869(m, aE, 8872095, aE)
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
	ca = Fn9560(m, aF, 9287363, b+192)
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
	cg = Fn9493(m, aI, 20)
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
	Fn11869(m, aG, 8872095, aG)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, b+16)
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
	Fn11869(m, 0, 8893983, b+32)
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
	R = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = R
	if R != 0 {
		goto av
	}
	aL = 9355702
aw:
	cH = Fn27955(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cH
	goto O
av:
	aL = R
	goto aw
P:
	cJ = *(*int32)(unsafe.Add(a, _consts[26]))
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
	fw = 25539220
	fx = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = fx + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bX != 0 {
		goto aB
	}
	fz = *(*int32)(unsafe.Add(a, _consts[15]))
	bY = Fn4117(m, fz)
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
	cP = Fn27806(m, n)
	a = m.M
	cQ = Fn27806(m, V)
	a = m.M
	if cP != cQ {
		A = l
		B = n
		goto g
	}
	goto aE
Y:
	aX = 0
	Fn8924(m, aX, 2, 8717917, aX)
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
	cZ = Fn11765(m, f)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	de = 25539232
	df = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = df - F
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
	d1 = Fn9494(m, bB)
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
	dr = 25539228
	ds = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ds + 1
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
	*(*int32)(unsafe.Add(a, _consts[29])) = dw
	bk = *(*int32)(unsafe.Add(a, _consts[30]))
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
	dE = Fn9494(m, af)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ah = dE
s:
	*(*int32)(unsafe.Add(a, _consts[30])) = ah
	J = 0
	K = F
	goto d
aS:
	Fn9438(m, bk)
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
	dH = Fn9494(m, bn)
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
	dM = Fn9494(m, bq)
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
	dR = Fn9494(m, bu)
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
	dW = Fn9494(m, bx)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[31]))
	if h&base.B2i32(bJ != -1) == 0 {
		goto t
	}
	ef = *(*int32)(unsafe.Add(a, _consts[27]))
	eg = *(*int32)(unsafe.Add(a, _consts[28]))
	bK = ef + eg
	if bK < bJ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn8924(m, 0, 2, 9240944, b - -64)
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
	Fn9438(m, q)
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
	eC = Fn8673(m, es, et, eu, ev, ew, ex, ey, ez, eA, eB)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = eH
	I = *(*int32)(unsafe.Add(a, _consts[30]))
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
	fd = Fn9494(m, t)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	aB = fd
v:
	aC = base.B2i32(aw == 0)
	*(*int32)(unsafe.Add(a, _consts[30])) = aB
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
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
	bU = *(*int32)(unsafe.Add(a, _consts[33]))
	if bU == 0 {
		J = aC
		K = h
		goto d
	}
	fl = Fn8907(m, bU)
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
	fo = *(*int32)(unsafe.Add(a, _consts[33]))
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
	ax = Fn8674(m, h)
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
	Fn9438(m, r)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto aX
aY:
	Fn9438(m, s)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aZ
a0:
	Fn9438(m, o)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto a1
a2:
	Fn9438(m, p)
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
	eP = Fn9494(m, t)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	az = eP
w:
	*(*int32)(unsafe.Add(a, _consts[30])) = az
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
	Fn4029(m, eU, eZ, 8580213, b+48)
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
	Fn9438(m, I)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto a8
a5:
	Fn9438(m, I)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto a6
ax:
	bW = Fn9493(m, 1, 12)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c
	L = bW
	goto ay
az:
	fu = 25539228
	fv = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = fv + 1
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
	Fn9438(m, v)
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
	Fn9438(m, c)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn4252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	by = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn11856(m, 1, aC)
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
	dz = *(*int32)(unsafe.Add(a, _consts[36]))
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
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	br = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = br
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn11868(m)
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
	Fn11853(m)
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
	bG = *(*int32)(unsafe.Add(a, _consts[41]))
	aD = *(*int32)(unsafe.Add(a, _consts[42]))
	if aD != 0 {
		goto F
	}
G:
	aF = 0
H:
	if aF == 0 {
		goto n
	}
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if bO == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	aH = *(*int32)(unsafe.Add(a, _consts[44]))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bQ + aI
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn11856(m, 2, aC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	y = E
	goto b
n:
	aJ = *(*int32)(unsafe.Add(a, _consts[45]))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bV != 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, _consts[47]))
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
	R = Fn4239(m, l0, aK)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[47]))
	if aL != 0 {
		goto L
	}
M:
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	if aM <= 0 {
		az = R
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(bY) <= uint32(aM) {
		az = R
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if bZ == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = r
	aO = *(*int32)(unsafe.Add(a, _consts[44]))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b1 + aP
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	T = Fn644(m, 0, bH)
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
	bK = Fn624(m, bJ, S+16, bF, aE, aE, T, bG)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn645(m, T)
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
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bP + 1
	goto o
d:
	b3 = 25636280
	b4 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = b + 16
	b5 = *(*int32)(unsafe.Add(a, _consts[39]))
	b6 = *(*int32)(unsafe.Add(a, _consts[48]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	b8 = *(*int32)(unsafe.Add(a, _consts[49]))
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
	dK = *(*int64)(unsafe.Add(a, _consts[50]))
	if dK-base.I64_extend_i32_u(aL) < R {
		goto c
	}
	goto M
N:
	aN = *(*int32)(unsafe.Add(a, _consts[44]))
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
	dy = Fn11766(m, x+16, dx)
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
	ca = 25635680
	W = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = W | 270436
	cb = *(*int32)(unsafe.Add(a, _consts[51]))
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
	cc = *(*int32)(unsafe.Add(a, _consts[36]))
	F = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	*(*int32)(unsafe.Add(a, _consts[38])) = W
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	c = Fn4167(m)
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
	s = *(*int32)(unsafe.Add(a, _consts[52]))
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
	t = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn4170(m, c)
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
	Fn9438(m, F)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if c1 == 1 {
		goto Z
	}
aa:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	*(*int32)(unsafe.Add(a, _consts[38])) = W | 274548
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(s)+40))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = aT
	ch = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn11269(m, c+160, X, aT)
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
		cv = Fn11766(m, p+16, cu)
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
	Fn11307(m, s, G)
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
	Fn11269(m, c+204, aa, a0)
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
		cS = Fn11766(m, q+16, cR)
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
	Fn11307(m, t, H)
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
	c2 = 25636192
	c3 = *(*int32)(unsafe.Add(a, _consts[55]))
	u = *(*int32)(unsafe.Add(a, uint32(c3)+292))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a7 == 0 {
		goto ap
	}
	ad = a7
aq:
	ae = *(*int32)(unsafe.Add(a, _consts[56]))
	c6 = *(*int32)(unsafe.Add(a, _consts[57]))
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
	c9 = Fn27942(m, J+16, u+16, ba)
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
	da = 25636192
	db = *(*int32)(unsafe.Add(a, _consts[55]))
	v = *(*int32)(unsafe.Add(a, uint32(db)+296))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bd == 0 {
		goto au
	}
	aj = bd
av:
	ak = *(*int32)(unsafe.Add(a, _consts[56]))
	de = *(*int32)(unsafe.Add(a, _consts[57]))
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
	dh = Fn27942(m, L+16, v+16, bg)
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
	di = 25636192
	dj = *(*int32)(unsafe.Add(a, _consts[55]))
	w = *(*int32)(unsafe.Add(a, uint32(dj)+300))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bj == 0 {
		goto az
	}
	ap = bj
aA:
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	dm = *(*int32)(unsafe.Add(a, _consts[57]))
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
	dp = Fn27942(m, O+16, w+16, bm)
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
	c4 = Fn11765(m, u)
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
	dc = Fn11765(m, v)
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
	dk = Fn11765(m, w)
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
	dL = *(*int64)(unsafe.Add(a, _consts[50]))
	dM = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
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
	Fn12098(m, ax, bt)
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
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c3, b, aU, c4, c5, aV, c6, c7, c, c8, c9, aW, da, aX, aa int32
	var ab, db, aY, dc, aZ, dd, de, df, dg, dh, di, a0, a1, dj, a2, dk int32
	var a3, I, dl, a4, J, dm, dn, a5, do, dp, a6, dq, dr, ds, a7, a8 int32
	var a9, ba, dt, du, dv, dw, bb, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, ac, dL, dM, dN, bc, dO, bd, be, dP, bf, dQ int32
	var dR, ad, ae, bg, bh, af, bi, t, x, bj, ag, bk, bl, k, bm, bn int32
	var bo, dS, dT, dU, dV, dW, dX, dY, dZ, q, bp, bq, br, ah, n, bs int32
	var o, d0, ai, bt, d1, aj, bu, d2, ak, bv, d3, al, bw, d4, am, bx int32
	var d5, by, bz, d6, bA, d7, K, bB, d8, bC, bD, d9, bE, ea, eb, ec int32
	var ed, ee, ef, an, bF, eg, eh, bG, bH, bI, bJ, L, bK, ei, ej, ek int32
	var el, em, en, eo, ep, N, ao, bL, bM, bN, bO, eq, l, ap, er, es int32
	var et, d, f, eu, bP, bQ, bR, ev, bS, bT, ew, ex, bU, bV, bW, O int32
	var P, ey, bX, bY, y, aq, ez, eA, eB, eC, eD, bZ, b0, Q, b1, b2 int32
	var b3, u, v, eE, b4, b5, eF, r, b6, b7, b8, eG, eH, eI, eJ, eK int32
	var b9, z, h, eL, eM, R, ar, as, S, eN, ca, T, cb, eO, cc, A int32
	var B, eP, at, cd, C, ce, au, av, aw, cf, cg, ch, ax, ci, ay, cj int32
	var eQ, ck, cl, eR, az, eS, cm, cn, co, eT, eU, eV, eW, cp, eX, eY int32
	var g, eZ, e0, e1, e2, e3, e4, e5, e6, e7, cq, e8, e9, aA, aB, fa int32
	var cr, aC, cs, U, V, fb, ct, fc, fd, cu, aD, cv, aE, aF, fe, ff int32
	var fg, fh, fi, cw, fj, fk, aG, aH, fl, cx, aI, cy, W, X, fm, cz int32
	var fn, fo, cA, aJ, cB, aK, D, j, aL, Y, aM, fp, cC, aN, aO, aP int32
	var cD, cE, cF, aQ, cG, aR, fq, fr, fs, cH, ft, cI, fu, fv, fw, cJ int32
	var fx, fy, fz, p, E, F, e, G, cK, fA, fB, fC, fD, fE, cL, cM int32
	var fF, aS, fG, fH, fI, fJ, fK, fL, fM, fN, fO, cN, cO, fP, fQ, fR int32
	var fS, cP, fT, fU, fV, fW, fX, cQ, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, cR, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, cS int32
	var gk, cT, gl, cU, gm, cV, gn, cW, gp, gq, gr, cX, gs, gt, gu, s int32
	var cY, gv, cZ, gw, i, aT, gx, gy, gz, gA, c0, gB, gC, w, gD, c1 int32
	var gE, c2, gF, gG, H int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c6, dt, dx, dJ, ei, en, ey, eH, eJ, eT, e7, e8, fg, fi, fj, fD
	_, _, _, _, _, _, _, _, _ = fL, fW, f3, f7, f9, gc, gg, gt, gB
	Z = 0
	c3 = m.G0
	b = c3 - 4496
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = Z
	aU = Fn9183(m, Z)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if aU == 0 {
		goto O
	}
	c = Fn9493(m, 1, 232)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = l3
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	aW = c9 & -129
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	aX = aW | da&128
	switch l1 - 2 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
		aa = aW
	}
v:
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(aa)
	ab = c + 36
	Fn11252(m, ab, 112, 3602, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aY = 0
	Fn11252(m, c+124, 4, aY, aY)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aZ = 0
	Fn11252(m, c+80, 4, aZ, aZ)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aU
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = df
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	di = dg&65534 | dh&1
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(di)
	a0 = 200
	a1 = c + a0
	Fn4822(m, a1, l0+a0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a2 != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = l2
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bI
	if l2 != 0 {
		goto T
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bJ
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if L&32 == bJ {
		goto U
	}
	if L&128 != 0 {
		goto V
	}
	bK = 8628058
W:
	z = bK
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = z
X:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if eL&64 == 0 {
		goto Y
	}
Z:
	R = h + 16
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = 0
	if ar == as {
		T = as
		goto w
	}
	S = ar
aa:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(S+(R-1)))))
	if 47 != eN {
		goto ab
	}
	T = R + S - 1
w:
	if T != 0 {
		goto ac
	}
	cc = R
	A = ar
ad:
	B = Fn9495(m, cc, A)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	at = -48
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[65])))
	C = Fn27955(m, cd)
	a = m.M
	if C == 0 {
		goto x
	}
	if uint32(A) <= uint32(C) {
		goto x
	}
	ce = B + (A - C)
	au = 0
	if C == au {
		ay = au
		goto y
	}
	av = cd
	aw = ce
	cf = C
af:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cg == ch {
		goto ag
	}
	ay = cg - ch
y:
	if ay == 0 {
		cl = ce
		goto ah
	}
x:
	cj = at + 4
	if cj != 0 {
		at = cj
		goto ae
	}
	eQ = Fn27955(m, B)
	a = m.M
	ck = Fn27943(m, B, 46, eQ+1)
	a = m.M
	if ck == 0 {
		goto ai
	}
	cl = ck
ah:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(eR)
ai:
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eS == 46 {
		goto aj
	}
	cn = az
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	co = 0
	eT = Fn11843(m, b+4472, co, 8562329, b+112)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn9438(m, B)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cp = Fn9495(m, R, eW-A)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	eY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	g = Fn11845(m, 0, 8559507, b+96)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	e2 = Fn27955(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + e0 - e2 + 15
	Fn9438(m, cp)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	Fn9438(m, e4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if e6 != 1 {
		goto z
	}
	e7 = 25545656
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cq == 0 {
		goto al
	}
	aA = cq
am:
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	fa = *(*int32)(unsafe.Add(a, _consts[68]))
	cr = *(*int32)(unsafe.Add(a, uint32(aB+(fa|aA)<<2)))
	if cr == -1 {
		goto an
	}
	aC = cr + aB
	cs = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if cs == g {
		aE = aC
		goto A
	}
	U = aC
	V = cs
ao:
	fb = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fb != aA {
		goto l
	}
	if V == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ct != fc {
		goto l
	}
	fd = Fn27942(m, V+16, g+16, ct)
	a = m.M
	if fd == 0 {
		aE = U
		goto A
	}
l:
	cu = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if cu == -1 {
		goto ap
	}
	aD = cu + aB
	cv = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if cv != g {
		U = aD
		V = cv
		goto ao
	}
	aE = aD
A:
	aF = aE
B:
	if aF == 0 {
		goto z
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fe
	ff = *(*int32)(unsafe.Add(a, _consts[69]))
	fg = Fn10001(m, ff, 0, 8442268, b+80)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	s = c
i:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cY&64 != 0 {
		i = s
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = gv - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != 0 {
		i = s
		goto e
	}
	if cY&128 != 0 {
		goto aq
	}
	Fn9438(m, h)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	i = s
e:
	aT = 0
	if i == aT {
		H = aT
		goto j
	}
	Fn4812(m, i+200)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn11312(m, i+36)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	Fn11312(m, i+124)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn11312(m, i+80)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if c0 != 0 {
		goto ar
	}
as:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == gD {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if c1&64 != 0 {
		goto k
	}
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	c2 = gE - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto k
	}
	if c1&128 != 0 {
		goto at
	}
	Fn9438(m, w)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
k:
	Fn9438(m, i)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	H = aT
j:
	m.G0 = b + 4496
	return H
a:
	return 0
O:
	c5 = *(*int32)(unsafe.Add(a, _consts[70]))
	aV = 0
	c6 = Fn10001(m, c5, aV, 8831281, aV)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	H = Z
	goto j
Q:
	aa = aX | 32
	goto v
P:
	aa = aX | 64
	goto v
au:
	if ao != 0 {
		goto av
	}
	b9 = 9188220
aw:
	z = b9
	goto h
T:
	eq = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = eq
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	switch ap - 1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
m:
	d = l
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 91 {
		goto az
	}
	if 236 < uint32(f) {
		goto aA
	}
	if 193 < uint32(f) {
		goto aB
	}
	if f == 92 {
		goto aC
	}
	if base.I32_extend8_s(f) < 0 {
		goto b
	}
n:
	d = d + 1
	goto c
U:
	N = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if L&64 != 0 {
		goto aD
	}
	if N == 2097152 {
		goto aE
	}
	bN = 8620901
aF:
	if N == 1048576 {
		goto aG
	}
	bO = bN
aH:
	z = bO
	goto h
o:
	Fn4812(m, a1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn11312(m, ab)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+180))
	en = Fn9230(m, em, 3)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	H = 0
	goto j
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	ei = Fn10001(m, a8, 0, 8502867, b+160)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto o
R:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a3 = a2 * 24
	I = dk
aJ:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if dl != 0 {
		goto aK
	}
aL:
	bG = 24
	bH = a3 - bG
	if bH != 0 {
		a3 = bH
		I = I + bG
		goto aJ
	}
	goto S
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	base.MemoryCopy(m, b+208, a4, int32(112))
	J = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if J != 0 {
		goto aM
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if a5 != 0 {
		goto aN
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	dq = Fn4882(m, b+208, b+320, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == -1 {
		goto aO
	}
	bb = 0
	dx = Fn4873(m, b+208, bb, bb)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a6)+104))
	dA = Fn4871(m, b+208, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dD = Fn9253(m, dA, a6, dC, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
p:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if dL&64 == 0 {
		goto aQ
	}
aR:
	Fn4823(m, b+232)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+314)))
	bd = bc & 64
	be = bc<<2&128 | dO&-193 | bd
	*(*uint16)(unsafe.Add(a, uint32(b)+314)) = uint16(be)
	if bd != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	dQ = be | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+314)) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dR & -61441
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != 0 {
		goto aU
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bB != 0 {
		goto aV
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bC = Fn11766(m, K+16, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bC
	bD = bC
aW:
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(bD)
aX:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	bE = Fn11283(m, ab, d9, b+320)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if bE != 0 {
		goto aY
	}
aZ:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eg = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Fn4887(m, c, bF+16, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto aL
aM:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dm&64 != 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = dn + 1
	goto p
aN:
	do = Fn9494(m, a5)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = do
	goto p
aO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a7 = *(*int32)(unsafe.Add(a, uint32(ds)))
	a8 = *(*int32)(unsafe.Add(a, _consts[71]))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ba == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a7
	dt = Fn10001(m, a8, 0, 8570425, b+176)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9438(m, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto o
aP:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dH
	dI = *(*int32)(unsafe.Add(a, _consts[71]))
	dJ = Fn10001(m, dI, 0, 8502796, b+192)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto o
aQ:
	dM = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dM + 1
	goto aR
aS:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+106)))
	if dP&8 != 0 {
		goto a0
	}
	bf = 48
a1:
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(bf)
	goto aT
a0:
	bf = 53
	goto a1
aU:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bg = 4096
	bh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = ae + af
	if uint32(bg) <= uint32(bi) {
		goto a2
	}
	t = bi
a3:
	if uint32(ae) < uint32(t) {
		goto a4
	}
	x = t
a5:
	if x != 0 {
		goto a6
	}
a7:
	bj = t - x
	if uint32(bj) < uint32(af) {
		goto a8
	}
	ag = af
a9:
	if ag != 0 {
		goto ba
	}
bb:
	bk = b + 320
	bl = 5381
	if 8 <= uint32(t) {
		goto bc
	}
	n = bk
	bs = t
	o = bl
bd:
	switch bs - 1 {
	case 0:
		by = n
		bz = o
		goto C
	case 1:
		am = n
		bx = o
		goto D
	case 2:
		al = n
		bw = o
		goto E
	case 3:
		ak = n
		bv = o
		goto F
	case 4:
		aj = n
		bu = o
		goto G
	case 5:
		ai = n
		bt = o
		goto H
	case 6:
		goto be
	default:
		bA = o
	}
bf:
	d7 = bA | -2147483648
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(d7)
	goto aX
a2:
	t = bg
	goto a3
a4:
	x = ae
	goto a5
a6:
	base.MemoryCopy(m, b+320, ad+16, x)
	goto a7
a8:
	ag = bj
	goto a9
ba:
	base.MemoryCopy(m, b+320+x, bh, ag)
	goto bb
bc:
	k = bk
	bm = t
	bn = bl
bg:
	bo = 7
	dS = int32(*(*int8)(unsafe.Add(a, uint32(k+bo))))
	dT = int32(*(*int8)(unsafe.Add(a, uint32(k+6))))
	dU = int32(*(*int8)(unsafe.Add(a, uint32(k+5))))
	dV = int32(*(*int8)(unsafe.Add(a, uint32(k+4))))
	dW = int32(*(*int8)(unsafe.Add(a, uint32(k+3))))
	dX = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	dY = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	q = 33
	bp = dS + (dT+(dU+(dV+(dW+(dX+(dY+(dZ+bn*q)*q)*q)*q)*q)*q)*q)*q
	bq = 8
	br = k + bq
	ah = bm - bq
	if uint32(bo) < uint32(ah) {
		k = br
		bm = ah
		bn = bp
		goto bg
	}
	n = br
	bs = ah
	o = bp
	goto bd
C:
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	bA = d6 + bz*33
	goto bf
D:
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	by = am + 1
	bz = d5 + bx*33
	goto C
E:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	am = al + 1
	bx = d4 + bw*33
	goto D
F:
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	al = ak + 1
	bw = d3 + bv*33
	goto E
G:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	ak = aj + 1
	bv = d2 + bu*33
	goto F
H:
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	aj = ai + 1
	bu = d1 + bt*33
	goto G
be:
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	ai = n + 1
	bt = d0 + o*33
	goto H
aV:
	bD = bB
	goto aW
aY:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if eb&128 != 0 {
		goto bh
	}
	ee = Fn9467(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	an = ee
bi:
	*(*int32)(unsafe.Add(a, uint32(bE))) = an
	base.MemoryCopy(m, an, b+208, int32(112))
	goto aZ
bh:
	ec = Fn9436(m, 112)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	an = ec
	goto bi
V:
	bK = 8628937
	goto W
aD:
	ao = L & 128
	if N == 2097152 {
		goto au
	}
	if ao != 0 {
		goto bj
	}
	bL = 8389771
bk:
	if N == 1048576 {
		z = bL
		goto h
	}
	if ao != 0 {
		goto bl
	}
	bM = 8620038
bm:
	z = bM
	goto h
bj:
	bL = 8389776
	goto bk
bl:
	bM = 8620061
	goto bm
aE:
	bN = 9188234
	goto aF
aG:
	bO = 8389784
	goto aH
d:
	if uint32(r) < 2 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = *(*int32)(unsafe.Add(a, _consts[69]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if eG&128 != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	eJ = Fn10001(m, b7, 0, 8566055, b+128)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	i = c
	goto e
ay:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if es != 46 {
		goto m
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if et != 46 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 8870195
	r = 3
	goto d
ax:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if er != 46 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 8870167
	r = 4
	goto d
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 8601491
	r = 7
	goto d
b:
	goto bo
I:
	b5 = b4 + d
	eF = int32(*(*int8)(unsafe.Add(a, uint32(b5)+1)))
	if -64 <= eF {
		goto b
	}
	d = b5 + 2
	goto c
q:
	eE = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= eE {
		goto b
	}
	b4 = 2
	goto I
r:
	b4 = 1
	goto I
f:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = v
	r = u
	goto d
bp:
	bZ = 4
	b0 = 8870167
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if Q == 0 {
		u = bZ
		v = b0
		goto f
	}
	if uint32(Q) < 46 {
		d = y
		goto c
	}
	if Q != 46 {
		goto bq
	}
	b1 = 3
	b2 = 8870195
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if b3 == 47 {
		u = b1
		v = b2
		goto f
	}
	if b3 != 0 {
		d = y
		goto c
	}
	u = b1
	v = b2
	goto f
br:
	eD = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= eD {
		goto b
	}
	goto q
bs:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((eC+112)&255) {
		goto b
	}
	goto q
bt:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= eB {
		goto b
	}
	goto r
J:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= eA {
		goto b
	}
	goto r
bu:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= ez {
		goto b
	}
	d = d + 2
	goto c
bv:
	y = d + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(aq) < 46 {
		d = y
		goto c
	}
	if aq == 46 {
		goto bp
	}
	if 48 <= uint32(aq) {
		d = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 8739445
	r = 2
	goto d
bw:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ex == 47 {
		goto bx
	}
	O = l
	P = ap
by:
	ey = base.B2i32(O^-1+(d+1) == P)
	if O^-1+(d+1) == P {
		goto bz
	}
	bX = 8601491
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bX
	if O^-1+(d+1) == P {
		goto bB
	}
	bY = 7
bC:
	r = bY
	goto d
aA:
	if uint32(f) <= 240 {
		goto bD
	}
	if uint32(f) < 244 {
		goto br
	}
	bS = 7
	bT = 8601491
	if f != 244 {
		u = bS
		v = bT
		goto f
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= ew {
		u = bS
		v = bT
		goto f
	}
	goto q
aB:
	if uint32(f) < 224 {
		goto bu
	}
	if f != 224 {
		goto J
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ev&224 != 160 {
		goto b
	}
	goto r
az:
	if uint32(f) <= 41 {
		goto bE
	}
	if uint32(f) <= 47 {
		goto bF
	}
	if f != 63 {
		goto n
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eu == 47 {
		goto bG
	}
	bQ = l
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bQ ^ -1 + (d + 1)
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = bR
	r = bR
	goto d
bE:
	if uint32(f) <= 12 {
		goto bI
	}
	if uint32(f) < 26 {
		goto b
	}
	goto n
bI:
	if f == 0 {
		goto bw
	}
	goto b
bF:
	switch f - 42 {
	case 0:
		u = 6
		v = 8619935
		goto f
	default:
		goto n
	case 5:
		goto bv
	}
bG:
	bP = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bP
	bQ = bP
	goto bH
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 8739434
	r = 5
	goto d
bD:
	switch f - 237 {
	case 0:
		goto bt
	default:
		goto J
	case 3:
		goto bs
	}
bx:
	bU = 1
	bV = ap - bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bV
	bW = l + bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bW
	O = bW
	P = bV
	goto by
bz:
	bX = 0
	goto bA
bB:
	bY = 1
	goto bC
bq:
	if 48 <= uint32(Q) {
		d = y
		goto c
	}
	u = bZ
	v = b0
	goto f
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	eH = Fn10001(m, b7, 0, 8566050, b+144)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i = c
	goto e
av:
	b9 = 9188225
	goto aw
Y:
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = eM + 1
	goto Z
ab:
	ca = S - 1
	if ca != 0 {
		S = ca
		goto aa
	}
	T = as
	goto w
ac:
	cb = T + 1
	eO = Fn27955(m, cb)
	a = m.M
	cc = cb
	A = eO
	goto ad
ag:
	ax = 1
	ci = cf - ax
	if ci != 0 {
		av = av + ax
		aw = aw + ax
		cf = ci
		goto af
	}
	ay = au
	goto y
aj:
	cm = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = cm
	cn = cm
	goto ak
z:
	fi = 25545332
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cw == 0 {
		goto bJ
	}
	aG = cw
bK:
	aH = *(*int32)(unsafe.Add(a, _consts[73]))
	fl = *(*int32)(unsafe.Add(a, _consts[74]))
	cx = *(*int32)(unsafe.Add(a, uint32(aH+(fl|aG)<<2)))
	if cx == -1 {
		goto bL
	}
	aI = cx + aH
	cy = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if cy == g {
		aK = aI
		goto K
	}
	W = aI
	X = cy
bM:
	fm = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if fm != aG {
		goto s
	}
	if X == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cz != fn {
		goto s
	}
	fo = Fn27942(m, X+16, g+16, cz)
	a = m.M
	if fo == 0 {
		aK = W
		goto K
	}
s:
	cA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cA == -1 {
		goto bN
	}
	aJ = cA + aH
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if cB != g {
		W = aJ
		X = cB
		goto bM
	}
	aK = aJ
K:
	D = aK
L:
	if D != 0 {
		goto bO
	}
	p = g
	E = co
	F = c
	e = c
bP:
	G = p + 16
	cK = 0
	fA = Fn9261(m, G, cK, b+320, cK)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto bQ
	}
	cL = e + 8
	cM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if fF&128 == 0 {
		goto bR
	}
	cQ = 1
	fY = Fn4826(m, G, cM, cL, b+4428, 0, cQ, cQ)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY == 0 {
		goto bS
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f1
	f2 = *(*int32)(unsafe.Add(a, _consts[69]))
	f3 = Fn10001(m, f2, 0, 8566009, b+48)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
M:
	if E != e {
		s = F
		goto i
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = f5 - 1
	s = F
	goto i
al:
	e8 = Fn11765(m, g)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = e9
	goto am
an:
	aF = 0
	goto B
ap:
	aF = 0
	goto B
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	gs = *(*int32)(unsafe.Add(a, _consts[69]))
	gt = Fn10001(m, gs, 0, 8500122, b - -64)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	s = c
	goto i
bJ:
	fj = Fn11765(m, g)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = fk
	goto bK
bL:
	D = 0
	goto L
bN:
	D = 0
	goto L
bO:
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL != Y {
		goto bT
	}
bU:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fq != 0 {
		goto t
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(j)+228)))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	cH = fr&-65 | fs&64
	*(*uint16)(unsafe.Add(a, uint32(j)+228)) = uint16(cH)
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	cI = cH&-33 | ft&32
	*(*uint16)(unsafe.Add(a, uint32(j)+228)) = uint16(cI)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	fv = cI&65407 | fu&128
	*(*uint16)(unsafe.Add(a, uint32(j)+228)) = uint16(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = fw
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJ
	fx = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cJ
	Fn4811(m, c)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(j)+176))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = fz + 1
	p = h
	E = j
	F = 0
	e = j
	goto bP
bT:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aM != fp {
		goto t
	}
	cC = 16
	aN = 0
	if aM == aN {
		aR = aN
		goto N
	}
	aO = aL + cC
	aP = Y + cC
	cD = aM
bV:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cE == cF {
		goto bW
	}
	aR = cE - cF
N:
	if aR != 0 {
		goto t
	}
	goto bU
bW:
	aQ = 1
	cG = cD - aQ
	if cG != 0 {
		aO = aO + aQ
		aP = aP + aQ
		cD = cG
		goto bV
	}
	aR = aN
	goto N
g:
	if E != e {
		goto bX
	}
	cR = 0
bY:
	if cR == 0 {
		goto bZ
	}
b0:
	f9 = Fn4817(m, e, 0, 1, b+4436)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if gb != 0 {
		goto b1
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cS&64 != 0 {
		goto u
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = gk - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT != 0 {
		goto u
	}
	if cS&128 != 0 {
		goto b2
	}
	Fn9438(m, h)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
u:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = cU
	gm = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if gm&64 != 0 {
		goto b3
	}
	cV = 262
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = cV
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	if gn&128 != 0 {
		goto b5
	}
	cW = 25545284
b6:
	gp = *(*int32)(unsafe.Add(a, uint32(cW)))
	gq = Fn9570(m, b+4456, gp, 1, b+4440, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != 0 {
		i = F
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if cX == 0 {
		i = F
		goto e
	}
	H = cX
	goto j
bS:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f6
	if E == e {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto g
bQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	fC = *(*int32)(unsafe.Add(a, _consts[69]))
	fD = Fn10001(m, fC, 0, 8667849, b)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto M
bR:
	aS = 1
	fG = Fn4826(m, G, cM, cL, b+4428, aS, aS, aS)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG != 0 {
		goto b7
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fN
	if E == e {
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fO == 0 {
		goto g
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	if cN&1 != 0 {
		goto b8
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if cN&256 != 0 {
		goto b9
	}
	fR = Fn9495(m, G, cO)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cP = fR
ca:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cP
	fT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fT
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	fV = fU | 1
	*(*uint16)(unsafe.Add(a, uint32(e)+228)) = uint16(fV)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	fW = Fn11285(m, 25545380, p, b+4480)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto g
b7:
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fJ
	fK = *(*int32)(unsafe.Add(a, _consts[69]))
	fL = Fn10001(m, fK, 0, 8566014, b+32)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto M
b8:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto g
b9:
	fP = Fn9496(m, G, cO)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cP = fP
	goto ca
bX:
	cR = D
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	f7 = Fn11285(m, 25545332, p, b+4480)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto b0
b1:
	gc = Fn11308(m, 25545332, p)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ge
	gf = *(*int32)(unsafe.Add(a, _consts[69]))
	gg = Fn10001(m, gf, 0, 8580213, b+16)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	Fn9438(m, gi)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	s = 0
	goto i
b2:
	Fn27978(m, h)
	a = m.M
	goto u
b3:
	cV = 6
	goto b4
b5:
	cW = 25545276
	goto b6
aq:
	Fn27978(m, h)
	a = m.M
	i = s
	goto e
ar:
	gB = Fn9230(m, c0, 3)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto as
at:
	Fn27978(m, w)
	a = m.M
	goto k
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, fQ, b, cA, bg, bh, cB, bi, fR, cC, cD, cE, ac, ad, cF, ae int32
	var cG, bj, fS, cH, cI, cJ, bk, cK, cL, K, fT, cM, fU, cN, fV, cO int32
	var fW, cP, fX, cQ, cR, fY, cS, cT, r, z, fZ, cU, af, cV, cW, f0 int32
	var cX, cY, cZ, c0, C, c1, f1, c2, c3, f2, c4, c5, f3, c6, c7, f4 int32
	var c8, ag, f5, Y, f6, Z, c9, f7, bl, da, db, f8, bm, dc, bn, bo int32
	var f9, bp, dd, de, A, h, p, ga, df, ah, dg, dh, gb, di, dj, dk int32
	var dl, D, dm, gc, dn, do, gd, dp, dq, ge, dr, ds, gf, dt, gg, gh int32
	var ai, gi, L, gj, du, aa, dv, gk, bq, dw, dx, gl, br, dy, bs, bt int32
	var gm, bu, dz, dA, dB, dC, bv, bw, i, gn, bx, gp, by, aj, ak, bz int32
	var s, al, dD, dE, gq, gr, dF, dG, dH, gs, gt, dI, gu, gv, am, an int32
	var dJ, dK, N, ao, dL, bA, bB, dM, gw, bC, dN, dO, dP, ap, bD, aq int32
	var ar, as, gx, dQ, gy, dR, gz, dS, gA, bE, bF, gB, gC, gD, bG, bH int32
	var E, bI, gE, bJ, dT, f, j, gF, at, gG, dU, au, bK, bL, dV, gH int32
	var gI, dW, bM, gJ, gK, gL, bN, bO, dX, O, gM, dY, gN, dZ, gO, d0 int32
	var gP, d1, gQ, d2, d3, gR, d4, d5, av, gS, d6, aw, k, bP, gT, bQ int32
	var ax, ay, bR, t, az, d7, d8, gU, gV, d9, ea, eb, gW, gX, ec, gY int32
	var gZ, aA, aB, ed, ee, P, aC, ef, bS, bT, eg, g0, bU, eh, ei, ej int32
	var aD, bV, aE, aF, aG, g1, ek, g2, el, g3, em, g4, bW, bX, g5, g6 int32
	var en, g7, eo, g8, g9, ep, aH, ha, aI, q, eq, bY, aJ, aK, bZ, u int32
	var aL, er, es, hb, hc, et, eu, ev, hd, he, ew, hf, hg, aM, aN, ex int32
	var ey, Q, aO, ez, b0, b1, eA, hh, b2, eB, eC, eD, aP, b3, aQ, aR int32
	var aS, hi, eE, hj, eF, hk, eG, hl, b4, b5, eH, aT, hm, hn, ho, hp int32
	var eI, hq, eJ, eK, hr, hs, ht, hu, hv, hw, hx, eL, aU, F, aV, hy int32
	var hz, hA, eM, R, hB, eN, hC, eO, hD, eP, hE, eQ, hF, eR, eS, hG int32
	var eT, eU, eV, hH, b6, eW, b7, b8, b9, G, H, ca, ab, S, cb, cc int32
	var eX, T, hI, cd, eY, hJ, eZ, hK, e0, hL, e1, hM, e2, e3, hN, e4 int32
	var e5, e6, I, ce, cf, e7, U, hO, cg, e8, hP, e9, hQ, fa, hR, fb int32
	var hS, fc, fd, hT, fe, ff, fg, J, hU, hV, c, ch, v, l, n, ci int32
	var hW, cj, aW, aX, ck, w, aY, fh, fi, hX, hY, fj, fk, fl, hZ, h0 int32
	var fm, h1, h2, aZ, a0, fn, fo, V, a1, fp, cl, cm, fq, h3, cn, fr int32
	var fs, ft, a2, co, a3, a4, a5, h4, fu, h5, fv, h6, fw, h7, cp, cq int32
	var h8, h9, fx, ia, o, cr, ib, cs, a6, a7, ct, x, a8, fy, fz, ic int32
	var id, fA, fB, fC, ie, ig, fD, ih, ii, a9, ba, fE, fF, W, bb, fG int32
	var cu, cv, fH, ij, cw, fI, fJ, fK, bc, cx, bd, be, bf, ik, fL, il int32
	var fM, im, fN, in, cy, cz, io, ip, fO, iq, B, X, y, fP, ir, is int32
	var it, iu, iv, d, e int32
	g = 0
	fQ = m.G0
	b = fQ - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == g {
		goto U
	}
	if l2 == 0 {
		goto V
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = cA
	bg = 1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh == cA {
		ac = bg
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cB) <= uint32(bh) {
		ac = bg
		goto l
	}
	bi = bh
W:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cC = (fR - 91) & 255
	cD = base.B2i32(uint32(cC) < 230)
	if 229 < uint32(cC) {
		ac = cD
		goto l
	}
	cE = bi + 1
	if cE != cB {
		bi = cE
		goto W
	}
	ac = cD
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cF = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cG = base.B2i32(ad != cF) & base.B2i32(uint32(ad) < uint32(ae))
	if cG == cF {
		bk = bg
		goto s
	}
	bj = ad
X:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cH = (fS - 91) & 255
	cI = base.B2i32(uint32(cH) < 230)
	if 229 < uint32(cH) {
		bk = cI
		goto s
	}
	cJ = bj + 1
	if cJ != ae {
		bj = cJ
		goto X
	}
	bk = cI
s:
	if ac != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	cK = 5
Z:
	if bk == 0 {
		dW = cK
		goto t
	}
	cL = ad + 2
	if cG&base.B2i32(uint32(cL) < uint32(ae)) == 0 {
		goto c
	}
	K = cL
aa:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(K-2))))
	if fT == 37 {
		goto ab
	}
ac:
	cT = K + 1
	if uint32(cT) < uint32(ae) {
		K = cT
		goto aa
	}
c:
	if l2 != 0 {
		goto u
	}
	if l1&64 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if gF == 0 {
		goto ad
	}
	if f == j {
		goto d
	}
	if uint32(j) <= uint32(f) {
		au = f
		goto v
	}
	at = f
ae:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gG != 48 {
		au = at
		goto v
	}
	dU = at + 1
	if dU != j {
		at = dU
		goto ae
	}
	au = j
v:
	bK = au - base.B2i32(au == j)
	if uint32(bK) <= uint32(f) {
		goto d
	}
	bL = j - bK
	if bL != 0 {
		goto af
	}
ag:
	dV = f + bL
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(gH)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dV
d:
	if l1&2 == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto k
	}
	bP = l0 + 12
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if gT != 0 {
		goto ah
	}
	g5 = Fn8255(m, l0+8, bP, l3)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g5 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = en | 2
k:
	if l1&8 == 0 {
		c = l0
		ch = l1
		v = l3
		l = b
		goto w
	}
	eo = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g8 == eo {
		goto aj
	}
	ep = eo
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ha != 0 {
		goto al
	}
	if aH != 0 {
		goto am
	}
an:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hq | 8
x:
	eJ = 3
	eK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	hs = Fn8229(m, l0, ep, int32(uint32(eK&8)>>(uint(eJ)%32))|base.B2i32(hr == 1), l3)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		goto ao
	}
	Fn8238(m, l0, l3)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	b6 = l0
	eW = l1
	b7 = l2
	b8 = l3
	b9 = b
ap:
	if b7 == 0 {
		c = b6
		ch = eW
		v = b8
		l = b9
		goto w
	}
	G = b6
	H = b7
	ca = b8
	ab = b9
y:
	S = 1
	cb = *(*int32)(unsafe.Add(a, uint32(G)+56))
	if cb == 0 {
		I = S
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if uint32(cc) <= uint32(cb) {
		I = S
		goto e
	}
	eX = cb + 2
	if uint32(cc) <= uint32(eX) {
		I = S
		goto e
	}
	T = eX
aq:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(T-2))))
	if hI == 37 {
		goto ar
	}
as:
	e5 = 1
	e6 = T + e5
	if uint32(e6) < uint32(cc) {
		T = e6
		goto aq
	}
	I = e5
e:
	ce = *(*int32)(unsafe.Add(a, uint32(G)+64))
	if ce == 0 {
		J = S
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if uint32(cf) <= uint32(ce) {
		J = S
		goto f
	}
	e7 = ce + 2
	if uint32(cf) <= uint32(e7) {
		J = S
		goto f
	}
	U = e7
at:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(U-2))))
	if hO == 37 {
		goto au
	}
av:
	ff = 1
	fg = U + ff
	if uint32(fg) < uint32(cf) {
		U = fg
		goto at
	}
	J = ff
f:
	if I == 0 {
		goto aw
	}
ax:
	if J != 0 {
		goto ay
	}
	hV = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = hV | 32
	d = 0
	e = ab
b:
	m.G0 = e + 16
	return d
U:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		d = g
		e = b
		goto b
	}
	d = 2
	e = b
	goto b
g:
	fP = 0
	ir = *(*int32)(unsafe.Add(a, uint32(B)+76))
	if ir != 0 {
		d = fP
		e = y
		goto b
	}
	is = Fn8256(m, B, y+12, X)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if is == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = 1
	d = fP
	e = y
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fO | 32
	B = c
	X = v
	y = l
	goto g
ay:
	if H == 0 {
		B = G
		X = ca
		y = ab
		goto g
	}
	d = 0
	e = ab
	goto b
w:
	if ch&16 == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if n == 0 {
		goto m
	}
	ci = c + 60
	hW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if hW != 0 {
		goto aB
	}
	h8 = Fn8255(m, c+56, ci, v)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if h8 == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fx | 16
m:
	if ch&32 == 0 {
		B = c
		X = v
		y = l
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if o == 0 {
		B = c
		X = v
		y = l
		goto g
	}
	cr = c + 68
	ib = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ib != 0 {
		goto aD
	}
	io = Fn8255(m, c - -64, cr, v)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if io != 0 {
		goto aA
	}
	Fn8251(m, c, fO, v)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	d = 3
	e = l
	goto b
h:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if eL == 0 {
		G = l0
		H = l2
		ca = l3
		ab = b
		goto y
	}
	aU = eL
aE:
	F = *(*int32)(unsafe.Add(a, uint32(aU)))
	if F == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if uint32(aV) <= uint32(F) {
		goto n
	}
	switch F ^ -1 + aV {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
o:
	eM = F + 2
	if uint32(aV) <= uint32(eM) {
		goto n
	}
	R = eM
aH:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(R-2))))
	if hB == 37 {
		goto aI
	}
aJ:
	eU = R + 1
	if uint32(eU) < uint32(aV) {
		R = eU
		goto aH
	}
n:
	eV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if eV != 0 {
		aU = eV
		goto aE
	}
	b6 = l0
	eW = l1
	b7 = l2
	b8 = l3
	b9 = b
	goto ap
p:
	hx = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hx | 2
	goto h
z:
	Fn8251(m, l0, 0, l3)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	d = 3
	e = b
	goto b
ad:
	if f == j {
		goto d
	}
	if uint32(j) <= uint32(f) {
		aw = f
		goto A
	}
	av = f
aK:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gS != 48 {
		aw = av
		goto A
	}
	d6 = av + 1
	if d6 != j {
		av = d6
		goto aK
	}
	aw = j
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aw - base.B2i32(aw == j)
	goto d
u:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bM == 0 {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(gJ-bM) < 2 {
		goto q
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if gK != 48 {
		goto q
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gL | 64
q:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bN == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bO) <= uint32(bN) {
		goto h
	}
	dX = bN + 2
	if uint32(bO) <= uint32(dX) {
		goto h
	}
	O = dX
aL:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(O-2))))
	if gM == 37 {
		goto aM
	}
aN:
	d5 = O + 1
	if uint32(d5) < uint32(bO) {
		O = d5
		goto aL
	}
	if l2 == 0 {
		goto k
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dW
	goto u
r:
	gI = *(*int32)(unsafe.Add(a, uint32(l2)))
	dW = gI | 4
	goto t
aO:
	if l1&1 == 0 {
		A = g
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		A = g
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fZ != 0 {
		goto aP
	}
	if z == 0 {
		goto z
	}
	if z != r {
		goto aQ
	}
aR:
	de = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	A = de
i:
	if l1&4 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto aS
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gn != 0 {
		goto c
	}
	bx = l0 + 20
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if gp != 0 {
		goto aT
	}
	gB = Fn8255(m, l0+16, bx, l3)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if gB != 0 {
		goto aU
	}
B:
	Fn8251(m, l0, A, l3)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	d = 3
	e = b
	goto b
V:
	if l1 != 0 {
		goto aO
	}
	d = g
	e = b
	goto b
Y:
	cK = 4
	goto Z
ab:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(K-1))))
	if uint32((cM-97)&255) < 6 {
		goto r
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((fU-97)&255) < 6 {
		goto r
	}
	cN = (cM - 48) & 255
	if uint32(cN) <= 54 {
		goto aV
	}
	cO = 0
aW:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	cP = (fW - 48) & 255
	if uint32(cP) <= 54 {
		goto aX
	}
	cQ = 0
aY:
	cR = cO<<4 + cQ - 45
	if uint32(cR) <= 81 {
		goto aZ
	}
	cS = 0
a0:
	if cS != 0 {
		goto r
	}
	goto ac
aV:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[80]))))
	cO = fV
	goto aW
aX:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[80]))))
	cQ = fX
	goto aY
aZ:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[81]))))
	cS = fY
	goto a0
aP:
	if uint32(z) <= uint32(r) {
		A = g
		goto i
	}
	cU = (z - r) & 3
	if cU != 0 {
		goto a1
	}
	c0 = r
a2:
	if 4294967292 < uint32(r-z) {
		A = g
		goto i
	}
	C = c0
a3:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((c1-65)&255) <= 25 {
		goto a4
	}
a5:
	c2 = C + 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if uint32((c3-65)&255) <= 25 {
		goto a6
	}
a7:
	c4 = C + 2
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32((c5-65)&255) <= 25 {
		goto a8
	}
a9:
	c6 = C + 3
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if uint32((c7-65)&255) <= 25 {
		goto ba
	}
bb:
	c8 = C + 4
	if c8 != z {
		C = c8
		goto a3
	}
	A = g
	goto i
a1:
	af = r
	cV = cU
bc:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((cW-65)&255) <= 25 {
		goto bd
	}
be:
	cX = 1
	cY = af + cX
	cZ = cV - cX
	if cZ != 0 {
		af = cY
		cV = cZ
		goto bc
	}
	c0 = cY
	goto a2
bd:
	f0 = cW | 32
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(f0)
	goto be
a4:
	f1 = c1 | 32
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(f1)
	goto a5
a6:
	f2 = c3 | 32
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(f2)
	goto a7
a8:
	f3 = c5 | 32
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(f3)
	goto a9
ba:
	f4 = c7 | 32
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(f4)
	goto bb
aQ:
	ag = z - r
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, l3, ag)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if Y == 0 {
		goto z
	}
	if r != z-1 {
		goto bf
	}
	bo = g
bg:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f9+bo))))
	if uint32((bp-65)&255) < 26 {
		goto bh
	}
	dd = bp
bi:
	*(*uint8)(unsafe.Add(a, uint32(bo+Y))) = uint8(dd)
bj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y + ag
	goto aR
a:
	return 0
bf:
	Z = g
bk:
	c9 = Z + Y
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f7+Z))))
	if uint32((bl-65)&255) < 26 {
		goto bl
	}
	da = bl
bm:
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(da)
	db = 1
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f8+Z+db))))
	if uint32((bm-65)&255) < 26 {
		goto bn
	}
	dc = bm
bo:
	*(*uint8)(unsafe.Add(a, uint32(c9+db))) = uint8(dc)
	bn = Z + 2
	if ag&-2 != bn {
		Z = bn
		goto bk
	}
	if ag&1 == 0 {
		goto bj
	}
	bo = bn
	goto bg
bl:
	da = bl | 32
	goto bm
bn:
	dc = bm | 32
	goto bo
bh:
	dd = bp | 32
	goto bi
C:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bG == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bH) <= uint32(bG) {
		goto c
	}
	E = bG
bp:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32((bI-65)&255) <= 25 {
		goto bq
	}
	if bI&255 != 37 {
		bJ = E
		goto D
	}
	if uint32(bH) <= uint32(E+3) {
		goto c
	}
	bJ = E + 2
D:
	dT = bJ + 1
	if uint32(dT) < uint32(bH) {
		E = dT
		goto bp
	}
	goto c
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A | 4
	goto C
aS:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ga != 0 {
		goto br
	}
	if p == 0 {
		goto B
	}
	if p == h {
		goto bs
	}
	ai = p - h
	gi = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, l3, ai)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if L == 0 {
		goto B
	}
	du = 0
	if h != p-1 {
		goto bt
	}
	bt = du
bu:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(gm+bt))))
	if uint32((bu-65)&255) < 26 {
		goto bv
	}
	dz = bu
bw:
	*(*uint8)(unsafe.Add(a, uint32(bt+L))) = uint8(dz)
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	dA = L + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dA
	dB = L
	dC = dA
by:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A | 4
	bv = dB
	bw = dC
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bv
	goto c
br:
	if uint32(p) <= uint32(h) {
		goto bz
	}
	df = (p - h) & 3
	if df != 0 {
		goto bA
	}
	dl = h
bB:
	if uint32(h-p) <= 4294967292 {
		goto bC
	}
bD:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bv = gh
	bw = gg
	goto E
bz:
	bv = h
	bw = p
	goto E
bA:
	ah = h
	dg = df
bE:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if uint32((dh-65)&255) <= 25 {
		goto bF
	}
bG:
	di = 1
	dj = ah + di
	dk = dg - di
	if dk != 0 {
		ah = dj
		dg = dk
		goto bE
	}
	dl = dj
	goto bB
bF:
	gb = dh | 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(gb)
	goto bG
bC:
	D = dl
bH:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32((dm-65)&255) <= 25 {
		goto bI
	}
bJ:
	dn = D + 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if uint32((do-65)&255) <= 25 {
		goto bK
	}
bL:
	dp = D + 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if uint32((dq-65)&255) <= 25 {
		goto bM
	}
bN:
	dr = D + 3
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if uint32((ds-65)&255) <= 25 {
		goto bO
	}
bP:
	dt = D + 4
	if dt != p {
		D = dt
		goto bH
	}
	goto bD
bI:
	gc = dm | 32
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(gc)
	goto bJ
bK:
	gd = do | 32
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(gd)
	goto bL
bM:
	ge = dq | 32
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(ge)
	goto bN
bO:
	gf = ds | 32
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(gf)
	goto bP
bs:
	dB = h
	dC = p
	goto by
bt:
	aa = du
bQ:
	dv = aa + L
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(gk+aa))))
	if uint32((bq-65)&255) < 26 {
		goto bR
	}
	dw = bq
bS:
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(dw)
	dx = 1
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(gl+aa+dx))))
	if uint32((br-65)&255) < 26 {
		goto bT
	}
	dy = br
bU:
	*(*uint8)(unsafe.Add(a, uint32(dv+dx))) = uint8(dy)
	bs = aa + 2
	if ai&-2 != bs {
		aa = bs
		goto bQ
	}
	if ai&1 == 0 {
		goto bx
	}
	bt = bs
	goto bu
bR:
	dw = bq | 32
	goto bS
bT:
	dy = br | 32
	goto bU
bv:
	dz = bu | 32
	goto bw
aT:
	by = 0
	if i == by {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if aj == 0 {
		goto F
	}
	ak = aj - i
	if 3 <= uint32(ak) {
		goto bV
	}
	N = by
	ao = i
bW:
	if uint32(ak) <= uint32(N) {
		bF = ao
		goto G
	}
	dL = (aj - (i + N)) & 3
	if dL == 0 {
		goto bX
	}
	bA = ao
	bB = N
	dM = dL
bY:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(i+bB))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(gw)
	bC = 1
	dN = bB + bC
	dO = bA + bC
	dP = dM - bC
	if dP != 0 {
		bA = dO
		bB = dN
		dM = dP
		goto bY
	}
	ap = dO
	bD = dN
bZ:
	if 4294967292 < uint32(N-aj+i) {
		bF = ap
		goto G
	}
	aq = 0
b0:
	ar = aq + ap
	as = aq + (i + bD)
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(gx)
	dQ = 1
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(as+dQ))))
	*(*uint8)(unsafe.Add(a, uint32(ar+dQ))) = uint8(gy)
	dR = 2
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(as+dR))))
	*(*uint8)(unsafe.Add(a, uint32(ar+dR))) = uint8(gz)
	dS = 3
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(as+dS))))
	*(*uint8)(unsafe.Add(a, uint32(ar+dS))) = uint8(gA)
	bE = aq + 4
	if uint32(bD+bE) < uint32(ak) {
		aq = bE
		goto b0
	}
	bF = bE + ap
G:
	*(*int32)(unsafe.Add(a, uint32(bx))) = bF
F:
	goto C
bV:
	bz = by
	s = i
	al = 2
b1:
	dD = i + bz
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if dE != 37 {
		goto b2
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(i+al))))
	gr = int32(*(*int8)(unsafe.Add(a, uint32(dD+1))))
	dF = Fn8232(m, gr)
	a = m.M
	dG = Fn8232(m, gq)
	a = m.M
	dH = dF<<4 + dG
	gs = Fn8259(m, dH)
	a = m.M
	if gs != 0 {
		goto b3
	}
	gt = 37
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(gt)
	dI = 1
	gu = Fn8233(m, dF, dI)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(gu)
	gv = Fn8233(m, dG, dI)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(gv)
	am = al
	an = s + 3
H:
	dJ = am + 1
	dK = am + 3
	if uint32(dK) < uint32(ak) {
		bz = dJ
		s = an
		al = dK
		goto b1
	}
	N = dJ
	ao = an
	goto bW
b2:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dE)
	am = bz
	an = s + 1
	goto H
b3:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dH)
	am = al
	an = s + 1
	goto H
bX:
	ap = ao
	bD = N
	goto bZ
bq:
	gE = bI | 32
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(gE)
	bJ = E
	goto D
af:
	base.MemoryCopy(m, f, bK, bL)
	goto ag
aM:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(O-1))))
	if uint32((dY-97)&255) < 6 {
		goto p
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((gN-97)&255) < 6 {
		goto p
	}
	dZ = (dY - 48) & 255
	if uint32(dZ) <= 54 {
		goto b4
	}
	d0 = 0
b5:
	gP = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	d1 = (gP - 48) & 255
	if uint32(d1) <= 54 {
		goto b6
	}
	d2 = 0
b7:
	d3 = d0<<4 + d2 - 45
	if uint32(d3) <= 81 {
		goto b8
	}
	d4 = 0
b9:
	if d4 != 0 {
		goto p
	}
	goto aN
b4:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[80]))))
	d0 = gO
	goto b5
b6:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[80]))))
	d2 = gQ
	goto b7
b8:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[81]))))
	d4 = gR
	goto b9
ah:
	bQ = 0
	if k == bQ {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ax == 0 {
		goto I
	}
	ay = ax - k
	if 3 <= uint32(ay) {
		goto ca
	}
	P = bQ
	aC = k
cb:
	if uint32(ay) <= uint32(P) {
		bX = aC
		goto J
	}
	ef = (ax - (k + P)) & 3
	if ef == 0 {
		goto cc
	}
	bS = aC
	bT = P
	eg = ef
cd:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bT))))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(g0)
	bU = 1
	eh = bT + bU
	ei = bS + bU
	ej = eg - bU
	if ej != 0 {
		bS = ei
		bT = eh
		eg = ej
		goto cd
	}
	aD = ei
	bV = eh
ce:
	if 4294967292 < uint32(P-ax+k) {
		bX = aD
		goto J
	}
	aE = 0
cf:
	aF = aE + aD
	aG = aE + (k + bV)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(g1)
	ek = 1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+ek))))
	*(*uint8)(unsafe.Add(a, uint32(aF+ek))) = uint8(g2)
	el = 2
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+el))))
	*(*uint8)(unsafe.Add(a, uint32(aF+el))) = uint8(g3)
	em = 3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+em))))
	*(*uint8)(unsafe.Add(a, uint32(aF+em))) = uint8(g4)
	bW = aE + 4
	if uint32(bV+bW) < uint32(ay) {
		aE = bW
		goto cf
	}
	bX = bW + aD
J:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bX
I:
	goto k
ca:
	bR = bQ
	t = k
	az = 2
cg:
	d7 = k + bR
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if d8 != 37 {
		goto ch
	}
	gU = int32(*(*int8)(unsafe.Add(a, uint32(k+az))))
	gV = int32(*(*int8)(unsafe.Add(a, uint32(d7+1))))
	d9 = Fn8232(m, gV)
	a = m.M
	ea = Fn8232(m, gU)
	a = m.M
	eb = d9<<4 + ea
	gW = Fn8259(m, eb)
	a = m.M
	if gW != 0 {
		goto ci
	}
	gX = 37
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(gX)
	ec = 1
	gY = Fn8233(m, d9, ec)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(gY)
	gZ = Fn8233(m, ea, ec)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(gZ)
	aA = az
	aB = t + 3
K:
	ed = aA + 1
	ee = aA + 3
	if uint32(ee) < uint32(ay) {
		bR = ed
		t = aB
		az = ee
		goto cg
	}
	P = ed
	aC = aB
	goto cb
ch:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(d8)
	aA = bR
	aB = t + 1
	goto K
ci:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eb)
	aA = az
	aB = t + 1
	goto K
cc:
	aD = aC
	bV = P
	goto ce
ai:
	Fn8251(m, l0, en, l3)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	d = 3
	e = b
	goto b
aj:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ep = base.B2i32(g9 == 0)
	goto ak
al:
	if aH == 0 {
		goto x
	}
	aI = aH
cj:
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	eq = aI + 4
	bY = 0
	if q == bY {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(eq)))
	if aJ == 0 {
		goto L
	}
	aK = aJ - q
	if 3 <= uint32(aK) {
		goto ck
	}
	Q = bY
	aO = q
cl:
	if uint32(aK) <= uint32(Q) {
		b5 = aO
		goto M
	}
	ez = (aJ - (q + Q)) & 3
	if ez == 0 {
		goto cm
	}
	b0 = aO
	b1 = Q
	eA = ez
cn:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(q+b1))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(hh)
	b2 = 1
	eB = b1 + b2
	eC = b0 + b2
	eD = eA - b2
	if eD != 0 {
		b0 = eC
		b1 = eB
		eA = eD
		goto cn
	}
	aP = eC
	b3 = eB
co:
	if 4294967292 < uint32(Q-aJ+q) {
		b5 = aP
		goto M
	}
	aQ = 0
cp:
	aR = aQ + aP
	aS = aQ + (q + b3)
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(hi)
	eE = 1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aS+eE))))
	*(*uint8)(unsafe.Add(a, uint32(aR+eE))) = uint8(hj)
	eF = 2
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aS+eF))))
	*(*uint8)(unsafe.Add(a, uint32(aR+eF))) = uint8(hk)
	eG = 3
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aS+eG))))
	*(*uint8)(unsafe.Add(a, uint32(aR+eG))) = uint8(hl)
	b4 = aQ + 4
	if uint32(b3+b4) < uint32(aK) {
		aQ = b4
		goto cp
	}
	b5 = b4 + aP
M:
	*(*int32)(unsafe.Add(a, uint32(eq))) = b5
L:
	eH = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if eH != 0 {
		aI = eH
		goto cj
	}
	goto x
ck:
	bZ = bY
	u = q
	aL = 2
cq:
	er = q + bZ
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if es != 37 {
		goto cr
	}
	hb = int32(*(*int8)(unsafe.Add(a, uint32(q+aL))))
	hc = int32(*(*int8)(unsafe.Add(a, uint32(er+1))))
	et = Fn8232(m, hc)
	a = m.M
	eu = Fn8232(m, hb)
	a = m.M
	ev = et<<4 + eu
	hd = Fn8259(m, ev)
	a = m.M
	if hd != 0 {
		goto cs
	}
	he = 37
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(he)
	ew = 1
	hf = Fn8233(m, et, ew)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(hf)
	hg = Fn8233(m, eu, ew)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(hg)
	aM = aL
	aN = u + 3
N:
	ex = aM + 1
	ey = aM + 3
	if uint32(ey) < uint32(aK) {
		bZ = ex
		u = aN
		aL = ey
		goto cq
	}
	Q = ex
	aO = aN
	goto cl
cr:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(es)
	aM = bZ
	aN = u + 1
	goto N
cs:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ev)
	aM = aL
	aN = u + 1
	goto N
cm:
	aP = aO
	b3 = Q
	goto co
am:
	aT = aH
ct:
	hm = Fn8255(m, aT, aT+4, l3)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if hm == 0 {
		goto cu
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if eI != 0 {
		aT = eI
		goto ct
	}
	goto an
cu:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8251(m, l0, ho, l3)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	d = 3
	e = b
	goto b
ao:
	Fn8251(m, l0, eK, l3)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	d = eJ
	e = b
	goto b
cv:
	hH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hH | 8
	G = l0
	H = l2
	ca = l3
	ab = b
	goto y
j:
	goto cv
aF:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if hA == 46 {
		goto j
	}
	goto o
aG:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if hy != 46 {
		goto o
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if hz == 46 {
		goto j
	}
	goto o
aI:
	eN = int32(*(*int8)(unsafe.Add(a, uint32(R-1))))
	if uint32((eN-97)&255) < 6 {
		goto j
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if uint32((hC-97)&255) < 6 {
		goto j
	}
	eO = (eN - 48) & 255
	if uint32(eO) <= 54 {
		goto cw
	}
	eP = 0
cx:
	hE = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	eQ = (hE - 48) & 255
	if uint32(eQ) <= 54 {
		goto cy
	}
	eR = 0
cz:
	eS = eP<<4 + eR - 45
	if uint32(eS) <= 81 {
		goto cA
	}
	eT = 0
cB:
	if eT != 0 {
		goto j
	}
	goto aJ
cw:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[80]))))
	eP = hD
	goto cx
cy:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[80]))))
	eR = hF
	goto cz
cA:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[81]))))
	eT = hG
	goto cB
ar:
	cd = 0
	eY = int32(*(*int8)(unsafe.Add(a, uint32(T-1))))
	if uint32((eY-97)&255) < 6 {
		I = cd
		goto e
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((hJ-97)&255) < 6 {
		I = cd
		goto e
	}
	eZ = (eY - 48) & 255
	if uint32(eZ) <= 54 {
		goto cC
	}
	e0 = 0
cD:
	hL = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	e1 = (hL - 48) & 255
	if uint32(e1) <= 54 {
		goto cE
	}
	e2 = 0
cF:
	e3 = e0<<4 + e2 - 45
	if uint32(e3) <= 81 {
		goto cG
	}
	e4 = 0
cH:
	if e4 != 0 {
		I = cd
		goto e
	}
	goto as
cC:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[80]))))
	e0 = hK
	goto cD
cE:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[80]))))
	e2 = hM
	goto cF
cG:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[81]))))
	e4 = hN
	goto cH
au:
	cg = 0
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(U-1))))
	if uint32((e8-97)&255) < 6 {
		J = cg
		goto f
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32((hP-97)&255) < 6 {
		J = cg
		goto f
	}
	e9 = (e8 - 48) & 255
	if uint32(e9) <= 54 {
		goto cI
	}
	fa = 0
cJ:
	hR = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	fb = (hR - 48) & 255
	if uint32(fb) <= 54 {
		goto cK
	}
	fc = 0
cL:
	fd = fa<<4 + fc - 45
	if uint32(fd) <= 81 {
		goto cM
	}
	fe = 0
cN:
	if fe != 0 {
		J = cg
		goto f
	}
	goto av
cI:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[80]))))
	fa = hQ
	goto cJ
cK:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[80]))))
	fc = hS
	goto cL
cM:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[81]))))
	fe = hT
	goto cN
aw:
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = hU | 16
	goto ax
aB:
	cj = 0
	if n == cj {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if aW == 0 {
		goto O
	}
	aX = aW - n
	if 3 <= uint32(aX) {
		goto cO
	}
	V = cj
	a1 = n
cP:
	if uint32(aX) <= uint32(V) {
		cq = a1
		goto P
	}
	fp = (aW - (n + V)) & 3
	if fp == 0 {
		goto cQ
	}
	cl = a1
	cm = V
	fq = fp
cR:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+cm))))
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(h3)
	cn = 1
	fr = cm + cn
	fs = cl + cn
	ft = fq - cn
	if ft != 0 {
		cl = fs
		cm = fr
		fq = ft
		goto cR
	}
	a2 = fs
	co = fr
cS:
	if 4294967292 < uint32(V-aW+n) {
		cq = a2
		goto P
	}
	a3 = 0
cT:
	a4 = a3 + a2
	a5 = a3 + (n + co)
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(h4)
	fu = 1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+fu))))
	*(*uint8)(unsafe.Add(a, uint32(a4+fu))) = uint8(h5)
	fv = 2
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+fv))))
	*(*uint8)(unsafe.Add(a, uint32(a4+fv))) = uint8(h6)
	fw = 3
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+fw))))
	*(*uint8)(unsafe.Add(a, uint32(a4+fw))) = uint8(h7)
	cp = a3 + 4
	if uint32(co+cp) < uint32(aX) {
		a3 = cp
		goto cT
	}
	cq = cp + a2
P:
	*(*int32)(unsafe.Add(a, uint32(ci))) = cq
O:
	goto m
cO:
	ck = cj
	w = n
	aY = 2
cU:
	fh = n + ck
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if fi != 37 {
		goto cV
	}
	hX = int32(*(*int8)(unsafe.Add(a, uint32(n+aY))))
	hY = int32(*(*int8)(unsafe.Add(a, uint32(fh+1))))
	fj = Fn8232(m, hY)
	a = m.M
	fk = Fn8232(m, hX)
	a = m.M
	fl = fj<<4 + fk
	hZ = Fn8259(m, fl)
	a = m.M
	if hZ != 0 {
		goto cW
	}
	h0 = 37
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(h0)
	fm = 1
	h1 = Fn8233(m, fj, fm)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(h1)
	h2 = Fn8233(m, fk, fm)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(h2)
	aZ = aY
	a0 = w + 3
Q:
	fn = aZ + 1
	fo = aZ + 3
	if uint32(fo) < uint32(aX) {
		ck = fn
		w = a0
		aY = fo
		goto cU
	}
	V = fn
	a1 = a0
	goto cP
cV:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fi)
	aZ = ck
	a0 = w + 1
	goto Q
cW:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fl)
	aZ = aY
	a0 = w + 1
	goto Q
cQ:
	a2 = a1
	co = V
	goto cS
aC:
	Fn8251(m, c, fx, v)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	d = 3
	e = l
	goto b
aD:
	cs = 0
	if o == cs {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if a6 == 0 {
		goto R
	}
	a7 = a6 - o
	if 3 <= uint32(a7) {
		goto cX
	}
	W = cs
	bb = o
cY:
	if uint32(a7) <= uint32(W) {
		cz = bb
		goto S
	}
	fG = (a6 - (o + W)) & 3
	if fG == 0 {
		goto cZ
	}
	cu = bb
	cv = W
	fH = fG
c0:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(o+cv))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ij)
	cw = 1
	fI = cv + cw
	fJ = cu + cw
	fK = fH - cw
	if fK != 0 {
		cu = fJ
		cv = fI
		fH = fK
		goto c0
	}
	bc = fJ
	cx = fI
c1:
	if 4294967292 < uint32(W-a6+o) {
		cz = bc
		goto S
	}
	bd = 0
c2:
	be = bd + bc
	bf = bd + (o + cx)
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(ik)
	fL = 1
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bf+fL))))
	*(*uint8)(unsafe.Add(a, uint32(be+fL))) = uint8(il)
	fM = 2
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bf+fM))))
	*(*uint8)(unsafe.Add(a, uint32(be+fM))) = uint8(im)
	fN = 3
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bf+fN))))
	*(*uint8)(unsafe.Add(a, uint32(be+fN))) = uint8(in)
	cy = bd + 4
	if uint32(cx+cy) < uint32(a7) {
		bd = cy
		goto c2
	}
	cz = cy + bc
S:
	*(*int32)(unsafe.Add(a, uint32(cr))) = cz
R:
	B = c
	X = v
	y = l
	goto g
cX:
	ct = cs
	x = o
	a8 = 2
c3:
	fy = o + ct
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if fz != 37 {
		goto c4
	}
	ic = int32(*(*int8)(unsafe.Add(a, uint32(o+a8))))
	id = int32(*(*int8)(unsafe.Add(a, uint32(fy+1))))
	fA = Fn8232(m, id)
	a = m.M
	fB = Fn8232(m, ic)
	a = m.M
	fC = fA<<4 + fB
	ie = Fn8259(m, fC)
	a = m.M
	if ie != 0 {
		goto c5
	}
	ig = 37
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ig)
	fD = 1
	ih = Fn8233(m, fA, fD)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(ih)
	ii = Fn8233(m, fB, fD)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(ii)
	a9 = a8
	ba = x + 3
T:
	fE = a9 + 1
	fF = a9 + 3
	if uint32(fF) < uint32(a7) {
		ct = fE
		x = ba
		a8 = fF
		goto c3
	}
	W = fE
	bb = ba
	goto cY
c4:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(fz)
	a9 = ct
	ba = x + 1
	goto T
c5:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(fC)
	a9 = a8
	ba = x + 1
	goto T
cZ:
	bc = bb
	cx = W
	goto c1
az:
	iu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8251(m, B, iu, X)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	d = 3
	e = y
	goto b
}
func Fn13946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, i, a2, af, a3, a4, a5, ag, a6, ah, a7, a8, a9, ba, bb int32
	var y, bc, bd, C, be, bf, bg, bh, D, bi, bj, bk, bl, ai, aj, bm int32
	var bn, bo, E, bp, bq, br, s, bs, bt, bu, bv, bw, bx, F, by, ak int32
	var bz, bA, bB, G, bC, bD, bE, bF, al, bG, bH, bI, bJ, bK, am, bL int32
	var z, bM, bN, H, bO, p, bP, t, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, an, ao, I, ap, b1, b2, J, b3, b4, aq, ar, as, b5 int32
	var b6, b7, b8, b9, at, ca, cb, au, cc, cd, av, ce, cf, cg, ch, aw int32
	var ci, cj, ck, cl, cm, ax, cn, K, co, g, ay, az, cp, cq, cr, cs int32
	var L, ct, cu, u, aA, cv, aB, cw, aC, aD, cx, cy, N, cz, O, aE int32
	var aF, aG, P, cA, cB, cC, cD, Q, aH, cE, cF, cG, cH, cI, cJ, R int32
	var cK, v, cL, cM, cN, S, cO, T, w, cP, cQ, U, e, h, V, cR int32
	var b, cS, cT, cU, W, cV, cW, cX, cY, X, cZ, c0, c1, Y, c2, c3 int32
	var c, c4, c5, Z, c6, c7, c8, c9, aa, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, A, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var j, aI, dw, l, dx, dy, ab, dz, dA, dB, ac, dC, k, dD, dE, aJ int32
	var dF, dG, dH, dI, aK, dJ, dK, dL, dM, dN, dO, aL, dP, dQ, dR, dS int32
	var dT, dU, aM, dV, dW, dX, dY, dZ, aN, d0, d1, d2, d3, d4, aO, d5 int32
	var aP, d6, d7, d8, d9, aQ, ea, eb, ec, ed, ee, ef, eg, aR, eh, ei int32
	var ej, ek, el, aS, em, B, en, eo, ad, ep, eq, er, n, es, et, eu int32
	var aT, ev, aU, ew, ex, aV, ey, ez, o, eA, eB, aW, eC, aX, aY, eD int32
	var eE, eF, q, eG, eH, aZ, eI, eJ, eK, eL, eM, a0, eN, ae, a1, eO int32
	var eP, eQ, eR, f int32
	var eS, eT, eU, eV, r, eW int64
	x = 0
	d = m.G0
	i = d + -64
	m.G0 = i
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	af = Fn13995(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if af != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if ah == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a9 == 0 {
		goto j
	}
	ba = Fn13453(m, l0, d+-56, d+-50)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 1 {
		goto y
	}
z:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1237, 8633856)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 80, 524556, C, C)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = C
b:
	m.G0 = i - -64
	return f
a:
	return 0
w:
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1228, 8633856)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ag = 0
	Fn13931(m, l0, 80, af, ag, ag)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	f = x
	goto b
x:
	a7 = Fn13951(m, l0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = a7
	goto b
j:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if bq != 1 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if br != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = 0
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if s == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = Fn13992(m, l0, bs, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)+664))
	if bv != 0 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)+584))
	if bw != 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)+744))
	F = base.B2i32(bx != 0)
p:
	if F != 0 {
		goto q
	}
o:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if by != 0 {
		goto q
	}
	ak = 0
	bz = Fn13593(m, l0, ak)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		f = ak
		goto b
	}
q:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bB == 0 {
		goto C
	}
D:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bD != 772 {
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if bE&16 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = 32
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bF != 0 {
		goto r
	}
	al = 0
	bG = *(*int32)(unsafe.Add(a, uint32(a2)))
	bH = Fn16293(m, bG, l0+1916, 32, al)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 < bH {
		goto r
	}
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1280, 8633856)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	am = 0
	Fn13931(m, l0, 80, 786691, am, am)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	f = al
	goto b
E:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if bf != 65037 {
		goto F
	}
	bj = 65037
	*(*uint16)(unsafe.Add(a, uint32(l0)+2408)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(l0)+2400)) = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+25)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2412)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+2292))
	if bl != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ai == 0 {
		goto j
	}
	aj = Fn15852(m, ai, 8975438, 1249)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2292)) = aj
	if aj != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1251, 8633856)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = E
	goto b
y:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if y != 0 {
		goto E
	}
	goto z
F:
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1242, 8633856)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 524556, D, D)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = D
	goto b
A:
	F = 0
	goto p
B:
	F = 1
	goto p
c:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bO != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+2396)) = 1
	p = Fn14432(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if p != 0 {
		goto I
	}
	Fn14959(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1309, 8633856)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	a0 = 0
	Fn13931(m, l0, 80, 786691, a0, a0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
d:
	ae = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if a1 == ae {
		f = ae
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a1)+620))
	Fn15841(m, eO, 8975438, 1388)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	Fn15841(m, eQ, 8975438, 1389)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2572)) = 0
	f = ae
	goto b
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bN != 772 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+584))
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = H
	if H == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+1916, G+588, H)
	goto c
C:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if bC != 772 {
		goto J
	}
	goto D
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+1940))
	*(*int64)(unsafe.Add(a, uint32(z)+612)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+1932))
	*(*int64)(unsafe.Add(a, uint32(z)+604)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+1924))
	*(*int64)(unsafe.Add(a, uint32(z)+596)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+1916))
	*(*int64)(unsafe.Add(a, uint32(z)+588)) = eV
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(bM)+584)) = 32
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+2388)) = 0
	goto H
I:
	t = 1309
	bQ = Fn15876(m, d+-28, p)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		q = t
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+116))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+-28, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		q = t
		goto e
	}
	bX = Fn13951(m, l0, d+-28)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		q = t
		goto e
	}
	bZ = Fn15872(m, d+-28)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		q = t
		goto e
	}
	an = d + -28
	ao = d + -44
	I = 0
	if ao == I {
		J = I
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if ap == 0 {
		J = I
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 - b2
	J = 1
s:
	if J == 0 {
		q = t
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	Fn15841(m, b3, 8975438, 1312)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+2320)) = aq
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+2324)) = as
	b5 = Fn13460(m, l0, aq, as, ar)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 1 {
		q = 1318
		goto e
	}
	Fn15888(m, d+-28)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14433(m, p)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
	at = b9 - 4
	if at < 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = at
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	av = cd + 4
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = av
	ce = Fn14024(m, l0, d+-40)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2396)) = 0
	cj = Fn13951(m, l0, l1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto M
	}
	K = 1
	co = m.G0
	g = co - 16
	m.G0 = g
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ay
	if l0 == ay {
		o = x
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if az == 0 {
		goto k
	}
	if l1 == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(az)))
	if cp == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cq != 0 {
		goto N
	}
k:
	Fn14959(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14960(m, 8981437, 698, 8451559)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	L = 0
	Fn13931(m, l0, 80, 786691, L, L)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	o = L
f:
	m.G0 = g + 16
	if o != 1 {
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if aX == 0 {
		f = K
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+620))
	if aY == 0 {
		f = K
		goto b
	}
	Fn15841(m, aY, 8975438, 1377)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	Fn15841(m, eE, 8975438, 1378)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2572)) = 0
	f = K
	goto b
e:
	Fn14959(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14960(m, 8975438, q, 8633856)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	aZ = 0
	Fn13931(m, l0, 80, 786691, aZ, aZ)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn15888(m, d+-28)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn14433(m, p)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto d
K:
	Fn14959(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1334, 8633856)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = 0
	Fn13931(m, l0, 80, 786691, au, au)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto d
L:
	Fn14959(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1343, 8633856)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aw = 0
	Fn13931(m, l0, 80, 786691, aw, aw)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto d
M:
	Fn14959(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1360, 8633856)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ax = 0
	Fn13931(m, l0, 80, 786691, ax, ax)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto d
N:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+2340))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cu
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2336))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2332))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+2328))
	aB = g + 8
	if aB == 0 {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw
	aC = 1
Q:
	if aC != 0 {
		goto R
	}
S:
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8981437, 707, 8451559)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	N = 0
	Fn13931(m, l0, 80, 786691, N, N)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	o = N
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aD - 4
	O = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aE == O {
		goto U
	}
	P = aE
V:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cA&1 != 0 {
		goto W
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = P + cD
t:
	aH = Q
X:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+2344))
	cG = Fn15872(m, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto Y
	}
	v = Fn15839(m, u, 8981437, 727)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if v == 0 {
		goto Z
	}
	T = aH - cE
	w = T + cF
	if aA != 0 {
		goto aa
	}
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+2328))
	Fn15841(m, cP, 8981437, 737)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2328)) = U
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2468))
	h = g + 12
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cR = m.G0
	b = cR - 16
	m.G0 = b
	if e == U {
		goto i
	}
	if w == 0 {
		goto i
	}
	if h == 0 {
		goto i
	}
	if u == 0 {
		goto i
	}
	if v == 0 {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if cS != 0 {
		goto ac
	}
i:
	Fn14959(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1175, 8718471)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 15, 524550, W, W)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	n = W
g:
	m.G0 = b + 16
	Fn15841(m, v, 8981437, 741)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if n != 1 {
		goto ad
	}
	aU = g + 8
	if aU == 0 {
		goto ae
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
ae:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ex == 0 {
		goto af
	}
ag:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ez&1 == 0 {
	}
u:
	o = 1
	goto f
P:
	aC = 0
	goto Q
R:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 3 < uint32(aD) {
		goto T
	}
	goto S
U:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF == 0 {
		Q = O
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		Q = O
		goto t
	}
	P = aG
	goto V
W:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = P + cB - cC
	goto X
Y:
	Fn14959(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn14960(m, 8981437, 721, 8451559)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	R = 0
	Fn13931(m, l0, 80, 786691, R, R)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	o = R
	goto f
Z:
	Fn14959(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn14960(m, 8981437, 729, 8451559)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	S = 0
	Fn13931(m, l0, 80, 786691, S, S)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	o = S
	goto f
aa:
	base.MemoryCopy(m, v, cv, aA)
	goto ab
ac:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cW != 0 {
		goto ah
	}
	r = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if r == -1 {
		goto ai
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if c3 != 0 {
		goto aj
	}
ak:
	Fn14959(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1188, 8718471)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 15, 524550, Z, Z)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	n = Z
	goto g
ah:
	Fn14959(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1179, 8718471)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	X = 0
	Fn14961(m, 15, 524550, X, X)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	n = X
	goto g
ai:
	Fn14959(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1183, 8718471)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 15, 786689, Y, Y)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	n = Y
	goto g
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if c7 != 12 {
		goto am
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dd)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dc)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	A = base.I32_wrap_i64(r)
	dl = dk ^ int32(uint32(A)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(dl)
	dm = dj ^ int32(uint32(A)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dm)
	dn = di ^ base.I32_wrap_i64(int64(uint64(r)>>32))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(dn)
	do = dh ^ base.I32_wrap_i64(int64(uint64(r)>>40))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(do)
	dp = dg ^ base.I32_wrap_i64(int64(uint64(r)>>48))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(dp)
	dq = df ^ base.I32_wrap_i64(int64(uint64(r)>>56))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	ds = dr ^ int32(uint32(A)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	du = dt ^ A
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(du)
	dv = m.G0
	j = dv - 32
	m.G0 = j
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	l = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if uint32(aI) <= uint32(l) {
		goto v
	}
	if u|V < 0 {
		goto v
	}
	if uint32(u) <= uint32(aI-l) {
		goto an
	}
v:
	Fn14959(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn14960(m, 8985173, 233, 8967634)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 15, 524550, ab, ab)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	B = ab
l:
	m.G0 = j + 32
	if B == 0 {
		goto ao
	}
	eW = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = eW + 1
	Fn15844(m, b+4, 12)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	n = 1
	goto g
aj:
	c = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if c != 0 {
		goto al
	}
	goto ak
am:
	Fn14959(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1193, 8718471)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 15, 786691, aa, aa)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	n = aa
	goto g
an:
	if 17 <= uint32(l) {
		goto ap
	}
	k = Fn15058(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if k == 0 {
		goto aq
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = 0
	dF = Fn15070(m, k, dE, aJ, aJ)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 1 {
		goto ar
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dL = Fn15074(m, k, 9, dK, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 1 {
		goto as
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dR = Fn15070(m, k, 0, dQ, b+4)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 1 {
		goto at
	}
	if T == 0 {
		goto m
	}
	if V == 0 {
		goto m
	}
	dW = Fn15065(m, k, 0, j+28, T, V)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 1 {
		goto m
	}
	Fn14959(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn14960(m, 8985173, 262, 8967634)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aN = 0
	Fn14961(m, 15, 786691, aN, aN)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
h:
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn15844(m, w, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aS = 0
au:
	Fn15059(m, k)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	B = aS
	goto l
ap:
	Fn14959(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn14960(m, 8985173, 237, 8967634)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 15, 524550, ac, ac)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	B = ac
	goto l
aq:
	B = 0
	goto l
ar:
	Fn14959(m)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn14960(m, 8985173, 245, 8967634)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 15, 786691, aK, aK)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto h
as:
	Fn14959(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn14960(m, 8985173, 251, 8967634)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 15, 786691, aL, aL)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto h
at:
	Fn14959(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn14960(m, 8985173, 256, 8967634)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aM = 0
	Fn14961(m, 15, 786691, aM, aM)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto h
m:
	d1 = Fn15065(m, k, w, j+28, v, u)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 1 {
		goto av
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	d6 = Fn15068(m, k, aP+w, j+28)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 1 {
		goto aw
	}
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(h))) = eb + ec
	ed = Fn15074(m, k, 16, l, j)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed != 1 {
		goto ax
	}
	if l != 0 {
		goto ay
	}
az:
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ej + l
	aS = 1
	goto au
av:
	Fn14959(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn14960(m, 8985173, 267, 8967634)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aO = 0
	Fn14961(m, 15, 786691, aO, aO)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto h
aw:
	Fn14959(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn14960(m, 8985173, 273, 8967634)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aQ = 0
	Fn14961(m, 15, 786691, aQ, aQ)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto h
ax:
	Fn14959(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn14960(m, 8985173, 279, 8967634)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aR = 0
	Fn14961(m, 15, 786691, aR, aR)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto h
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, w+ei, j, l)
	goto az
ao:
	Fn14959(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1197, 8718471)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 15, 786691, ad, ad)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15844(m, b+4, 12)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	n = ad
	goto g
ad:
	Fn14959(m)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	Fn14960(m, 8981437, 743, 8451559)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aT = 0
	Fn13931(m, l0, 80, 786691, aT, aT)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	o = U
	goto f
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV == 0 {
		goto u
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if ey == 0 {
		goto u
	}
	goto ag
O:
	Fn14959(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1371, 8633856)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aW = 0
	Fn13931(m, l0, 80, 786691, aW, aW)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13957(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, aS, cm, cn, co, aT, cp, cq, aU, cr, cs, ct, aV, cu, cv, cw int32
	var aW, cx, cy, s, aX, cz, R, cA, ag, cB, aY, aZ, cC, a0, a1, cD int32
	var a2, cE, a3, y, cF, a4, cG, cH, cI, e, cJ, cK, a5, cL, ah, ai int32
	var cM, cN, cO, E, a6, a7, cP, cQ, a8, aj, cR, S, cS, cT, a9, ba int32
	var cU, bb, cV, cW, cX, cY, ak, cZ, bc, F, G, al, T, c0, c1, c2 int32
	var H, k, c3, c4, c5, bd, am, an, c6, c7, ao, c8, ap, c9, be, da int32
	var db, aq, bf, dc, dd, bg, ar, de, bh, bi, df, bj, as, bk, dg, dh int32
	var di, bl, bm, bn, bo, dj, dk, dl, dm, dn, f, bp, bq, do, at, I int32
	var au, U, dp, dq, dr, c, t, ds, h, dt, du, br, bs, av, bt, dv int32
	var bu, J, aw, V, dw, dx, dy, K, ax, ay, az, bv, bw, bx, aA, by int32
	var aB, bz, bA, dz, bB, W, L, dA, bC, z, dB, bD, dC, dD, b, dE int32
	var dF, dG, bE, aC, dH, dI, dJ, dK, dL, dM, bF, bG, dN, bH, dO, dP int32
	var dQ, dR, dS, dT, dU, N, A, dV, i, O, dW, dX, dY, bI, dZ, aD int32
	var X, d0, d1, d2, n, u, d3, aE, P, v, Y, Z, d4, aF, d5, bJ int32
	var bK, bL, bM, d6, Q, bN, d7, bO, d8, d9, aa, ea, eb, bP, ec, bQ int32
	var bR, ed, ee, ef, eg, eh, ei, ej, aG, ek, el, em, en, eo, bS, w int32
	var ep, eq, er, es, et, eu, ev, B, bT, ew, ex, ey, ez, eA, bU, eB int32
	var eC, eD, eE, bV, eF, aH, eG, eH, eI, aI, aJ, aK, bW, bX, bY, aL int32
	var bZ, aM, eJ, eK, b0, eL, eM, eN, b1, eO, g, eP, eQ, b2, eR, eS int32
	var eT, eU, eV, l, eW, d, aN, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, b3, b4, b5, ab, e8, e9, fa, fb, fc, fd, b6, b7, fe, ff int32
	var fg, b8, fh, fi, fj, j, fk, fl, b9, fm, fn, fo, aO, fp, ac, fq int32
	var x, fr, ca, o, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, ad, aP, cb, cc, aQ, fJ, fK, cd, fL, fM, fN int32
	var ce, fO, fP, fQ, cf, fR, fS, fT, p, ae, cg, ch, fU, q, fV, af int32
	var fW, fX, fY, fZ, f0, aR, f1, C int32
	var ci, cj, ck, f2, f3, f4, cl, f5, f6, f7, r, f8, f9, ga, gb, gc int64
	var gd, ge int64
	D = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = Fn13956(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		C = D
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2096))
	if co == -1 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+372))
	if aT == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)+376))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, cp, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aU == 0 {
		goto K
	}
	if 0 <= aU {
		goto j
	}
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3406, 8478553)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aW = 0
	Fn13931(m, l0, 80, 305, aW, aW)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	return 0
e:
	return C
a:
	return 0
j:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	if cy == 0 {
		q = l0
		goto r
	}
	s = 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if aX == 0 {
		p = s
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	if cz == 0 {
		p = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(aX)+672))
	if R == 0 {
		p = s
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	if cA != 0 {
		p = s
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+1988))
	if ag == 0 {
		p = s
		goto c
	}
	if ag == 0 {
		goto L
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	aY = cB
M:
	if aY < 2 {
		p = s
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	if aZ == 0 {
		goto N
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cC
O:
	if a0 <= 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	if a1 == 0 {
		goto s
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cD&254 == 2 {
		p = s
		goto c
	}
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+672))
	y = Fn15839(m, 32, 8973228, 31)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if y == 0 {
		e = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cE
	if a3 == 0 {
		goto u
	}
	a4 = Fn15852(m, a3, 8973228, 39)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = a4
	if a4 != 0 {
		goto u
	}
	Fn15841(m, y, 8973228, 41)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = 0
t:
	if e == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1988))
	ai = 0
	if ah == ai {
		E = ai
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cM <= 1 {
		E = ai
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	E = cO
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(R)+112)) = a6 + 1
	if 0 < a6 {
		goto Q
	}
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+112))
	*(*int32)(unsafe.Add(a, uint32(E)+112)) = a7 + 1
	if 0 < a7 {
		goto S
	}
T:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+292))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cQ
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if a8 == 0 {
		goto U
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(a8)+696))
	f4 = base.I64_div_u_s(f3, int64(1000000000))
	cl = f4
V:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cl * 1000
	aj = 0
	cR = m.G0
	S = cR - 16
	m.G0 = S
	if l0 == aj {
		f = aj
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS != 0 {
		f = aj
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+2592))
	if cT == 0 {
		goto W
	}
X:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2588))
	f = dn
f:
	m.G0 = S + 16
	bp = 0
	if f == bp {
		aQ = 1
		goto w
	}
	bq = 1
	if f == 0 {
		goto Y
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	at = do
Z:
	if 0 < at {
		goto aa
	}
	cc = bq
ab:
	aQ = cc
w:
	if aQ < 0 {
		goto ac
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	ce = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, e, f, fM)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if 0 < ce {
		goto ad
	}
	Fn14959(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	Fn14960(m, 8987124, 6941, 8493577)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cf = 0
	Fn13931(m, l0, 40, 234, cf, cf)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
x:
	Fn14653(m, e)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = 71
	ae = l0
	cg = D
	ch = 0
ae:
	if ch != 0 {
		q = ae
		goto r
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1952)))
	if fU&1 != 0 {
		C = cg
		goto e
	}
	q = ae
r:
	fV = *(*int32)(unsafe.Add(a, uint32(q)+2284))
	if fV == 0 {
		goto af
	}
	af = 1
	fW = *(*int32)(unsafe.Add(a, uint32(q)+2400))
	if fW != af {
		C = af
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(q)+2424))
	if fX == 1 {
		C = af
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(q)+2436))
	if fY == 1 {
		C = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+2428)) = 1
	Fn14959(m)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3427, 8478553)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	aR = 0
	Fn13931(m, q, 121, 424, aR, aR)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	C = aR
	goto e
K:
	Fn14959(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3401, 8478553)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aV = 0
	Fn13931(m, l0, 113, 328, aV, aV)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	return 0
c:
	ae = l0
	cg = D
	ch = p
	goto ae
L:
	aY = -1
	goto M
N:
	a0 = -1
	goto O
ad:
	Fn14653(m, e)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	p = ce
	goto c
u:
	ci = Fn16051(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cj = ci + 300000000000
	if uint64(cj) < uint64(ci) {
		goto ag
	}
	ck = cj
ah:
	f2 = base.I64_div_u_s(ck, int64(1000000))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = f2
	e = y
	goto t
ag:
	ck = -1
	goto ah
P:
	Fn14959(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14960(m, 8987124, 6904, 8493577)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a5 = 0
	Fn13931(m, l0, 80, 524338, a5, a5)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto x
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	goto T
U:
	cl = 0
	goto V
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+2100))
	if a9 != 0 {
		goto ai
	}
aj:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if ak == 0 {
		goto y
	}
	if ak == 0 {
		goto ak
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	bc = cZ
al:
	if bc <= 0 {
		goto y
	}
	F = D
	G = D
am:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	T = 0
	if al == T {
		H = T
		goto k
	}
	if G < 0 {
		H = T
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c0 <= G {
		H = T
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+G<<2)))
	H = c2
k:
	if H == 0 {
		as = F
		goto z
	}
	k = Fn16112(m, H)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if k == 0 {
		as = F
		goto z
	}
	if k == 0 {
		goto an
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c5 = Fn16461(m, c4)
	a = m.M
	bd = c5
ao:
	if 0 < bd {
		goto ap
	}
	ar = F
aq:
	Fn16108(m, k)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bh = G + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if bi == 0 {
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = df
as:
	if bh < bj {
		F = ar
		G = bh
		goto am
	}
	as = ar
z:
	bk = 0
	Fn16108(m, bk)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if 0 <= as {
		goto A
	}
	f = bk
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a9
	ba = 0
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2104)))
	bb = Fn14650(m, ba, S+12, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn13535(m, l0+2588, bb, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn14655(m, bb)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cW < 0 {
		f = ba
		goto f
	}
	goto aj
A:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+672))
	if bm == 0 {
		goto B
	}
	bn = 0
	bo = Fn16848(m, bm, 951, bn)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn13535(m, l0+2588, bo, 2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn14655(m, bo)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dk < 0 {
		f = bn
		goto f
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+2592)) = 1
	goto X
y:
	Fn16108(m, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto A
ak:
	bc = -1
	goto al
C:
	Fn16108(m, k)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f = 0
	goto f
an:
	bd = -1
	goto ao
ap:
	am = 0
	an = F
at:
	if k == 0 {
		goto au
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c7 = Fn16462(m, c6, am)
	a = m.M
	ao = c7
av:
	if ao != 0 {
		goto aw
	}
	aq = an
ax:
	bf = am + 1
	if k == 0 {
		goto ay
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dd = Fn16461(m, dc)
	a = m.M
	bg = dd
az:
	if bf < bg {
		am = bf
		an = aq
		goto at
	}
	ar = aq
	goto aq
au:
	ao = 0
	goto av
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ap = Fn16689(m, c8, 954, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if ap == 0 {
		goto C
	}
	be = Fn13535(m, l0+2588, ap, 3)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn14655(m, ap)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if be < 0 {
		goto C
	}
	aq = an + be
	goto ax
ay:
	bg = -1
	goto az
ar:
	bj = -1
	goto as
aA:
	aQ = -1
	goto w
Y:
	at = -1
	goto Z
aa:
	I = bp
	au = bq
aB:
	U = 0
	if f == U {
		c = U
		goto l
	}
	if I < 0 {
		c = U
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if dp <= I {
		c = U
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+I<<2)))
	c = dr
l:
	if c != 0 {
		goto aC
	}
	aP = au
aD:
	cb = I + 1
	if at != cb {
		I = cb
		au = aP
		goto aB
	}
	cc = aP
	goto ab
aC:
	t = 0
	ds = m.G0
	h = ds - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if dt != 0 {
		goto aE
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = 0
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bt == bs {
		goto aF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dv
aG:
	if bu <= 0 {
		W = bs
		goto D
	}
	J = t
aH:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	V = 0
	if aw == V {
		K = V
		goto m
	}
	if J < 0 {
		K = V
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dw <= J {
		K = V
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+J<<2)))
	K = dy
m:
	ax = 0
	if br == ax {
		aB = ax
		goto E
	}
	ay = K + 12
	az = du
	bv = br
aI:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bw == bx {
		goto aJ
	}
	aB = bw - bx
E:
	if aB == 0 {
		goto aK
	}
	bz = J + 1
	bA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bA == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dz
aM:
	if bz < bB {
		J = bz
		goto aH
	}
	W = 0
D:
	if W == 0 {
		goto aN
	}
	L = -1
	dA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	z = Fn15839(m, 56, 8973294, 25)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if z != 0 {
		goto aO
	}
aP:
	b = 0
F:
	if b == 0 {
		o = L
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)+44))
	dF = Fn17004(m, h+8, dE)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 1 {
		o = L
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = Fn17006(m, bE)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if aC != 0 {
		goto aQ
	}
	bG = 0
aR:
	if bG != 1 {
		o = L
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dN == 1 {
		goto aS
	}
aT:
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f5
	N = 0
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = m.G0
	i = dV - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	O = Fn16846(m, A, 952, -1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if 0 <= O {
		goto aU
	}
	if O != -1 {
		aD = t
		goto G
	}
	bI = Fn17027(m, A, i+12)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bI < 0 {
		aG = N
		goto n
	}
	aD = bI
G:
	X = Fn16846(m, A, 951, -1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if 0 <= X {
		goto aV
	}
aW:
	if X == -1 {
		goto aX
	}
	n = X
aY:
	if n < 0 {
		goto aZ
	}
	u = Fn17029(m, A)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	aE = 0
	P = u + 56
	if P == aE {
		aa = aE
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	Y = 0
	if v == Y {
		Q = Y
		goto p
	}
	if n < 0 {
		Q = Y
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z <= n {
		Q = Y
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = d4 + n<<2
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if Z-1 != n {
		goto a0
	}
	bL = Z
	bM = n
a1:
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = base.B2i32(d6 != 0) | base.B2i32(bL < 3)
	Q = d5
p:
	if Q == 0 {
		aa = aE
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if bN == 0 {
		goto a2
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = d7
a3:
	if bO == 0 {
		goto a4
	}
a5:
	aa = Q
H:
	if aa != 0 {
		goto a6
	}
a7:
	Fn16980(m, aa)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn16980(m, 0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = 1
	bP = Fn14121(m, u, i+8, 23565432)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if bP <= 0 {
		aG = u
		goto n
	}
	bQ = bP
	bR = u
a8:
	Fn17028(m, bR)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15841(m, ee, 8973294, 197)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15841(m, eh, 8973294, 201)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ej
	bS = 1
a9:
	m.G0 = i + 16
	if bS != 1 {
		goto ba
	}
	w = 0
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ep + 1 {
	case 0:
		B = w
		goto g
	case 1:
		goto bb
	default:
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = base.B2i32(ev != 0)
g:
	bT = B
bc:
	if bT == 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)))
	if ew == 0 {
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch ex + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto bd
	}
be:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC != 0 {
		goto bf
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == eG {
		goto bg
	}
bh:
	Fn14959(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn14960(m, 8972548, 110, 8404768)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b0 = 0
	Fn14961(m, 50, 114, b0, b0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	x = 0
h:
	fr = base.B2i32(x == 1)
	if x == 1 {
		goto bi
	}
	ca = 3
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ca
	o = fr
d:
	fs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn17002(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn17002(m, fu)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if b != 0 {
		goto bk
	}
bl:
	ad = o
I:
	m.G0 = h + 16
	if ad < 0 {
		goto aA
	}
	aP = ad & au
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 5
	ad = t
	goto I
aF:
	bu = -1
	goto aG
aK:
	W = K
	goto D
aJ:
	aA = 1
	by = bv - aA
	if by != 0 {
		ay = ay + aA
		az = az + aA
		bv = by
		goto aI
	}
	aB = ax
	goto E
aL:
	bB = -1
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	ad = t
	goto I
aO:
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = dA
	if bC == 0 {
		b = z
		goto F
	}
	bD = Fn15852(m, bC, 8973294, 32)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = bD
	if bD != 0 {
		b = z
		goto F
	}
	Fn15841(m, z, 8973294, 34)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aP
aQ:
	dI = Fn14659(m, b, bE, b+4, b+8)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto bm
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15598(m, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	bF = 1
bn:
	bG = bF
	goto aR
bm:
	Fn15598(m, aC)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bF = 0
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 4
	o = 0
	goto d
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bH == 0 {
		goto bo
	}
	dO = Fn16834(m, bH)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = Fn17004(m, h+12, dO)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 1 {
		o = L
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dT = Fn14659(m, b, dS, b+12, b+16)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 1 {
		o = L
		goto d
	}
	goto aT
n:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn15841(m, ek, 8973294, 207)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn15841(m, em, 8973294, 208)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn17028(m, aG)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bS = 0
	goto a9
o:
	aG = 0
	goto n
aU:
	dX = Fn16846(m, A, 952, O)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX < 0 {
		aD = t
		goto G
	}
	goto o
aV:
	d1 = Fn16846(m, A, 951, X)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if 0 <= d1&O {
		goto o
	}
	goto aW
aX:
	n = O
	goto aY
aZ:
	bQ = 0
	bR = N
	goto a8
a0:
	bJ = (Z + (n ^ -1)) << 2
	if bJ != 0 {
		goto bp
	}
bq:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	bL = bK
	bM = bK - 1
	goto a1
bp:
	base.MemoryCopy(m, aF, aF+4, bJ)
	goto bq
a2:
	bO = -1
	goto a3
a4:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn16448(m, d8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = 1
	goto a7
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 4
	o = N
	goto d
i:
	Fn14959(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn14960(m, 8972548, 102, 8404768)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bU = 0
	Fn14961(m, 50, 106, bU, bU)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	x = 0
	goto h
bb:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eq == 0 {
		B = w
		goto g
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if er != 4 {
		B = w
		goto g
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if es&253 != 1 {
		B = w
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if et == 0 {
		B = w
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bT = base.B2i32(eu != 0)
	goto bc
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ey != 0 {
		goto be
	}
	goto i
bf:
	Fn14959(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn14960(m, 8972548, 106, 8404768)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bV = 0
	Fn14961(m, 50, 115, bV, bV)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	x = 0
	goto h
br:
	f6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if uint64(f7) < uint64(f6) {
		goto bs
	}
	g = Fn15015(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if g == 0 {
		goto bt
	}
	b2 = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	eU = Fn15478(m, g, b2, 9171683, eR, eS, eT, b2)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		ac = w
		goto q
	}
	l = 0
	eW = m.G0
	d = eW - 16
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch aN + 1 {
	case 0:
		j = l
		goto b
	default:
	case 2:
		goto bu
	}
bv:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(eZ)
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aN)
	e0 = int32(uint32(aN) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(e0)
	f8 = int64(uint64(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(f8)
	f9 = int64(uint64(r) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(f9)
	ga = int64(uint64(r) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ga)
	gb = int64(uint64(r) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(gb)
	gc = int64(uint64(r) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gc)
	gd = int64(uint64(r) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(gd)
	ge = int64(uint64(r) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ge)
	e1 = Fn15023(m, g, d+4, 12)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		j = l
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e3 == 0 {
		goto bw
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e6 = Fn15023(m, g, e4, e5)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		j = l
		goto b
	}
	b3 = 32
	b4 = 28
bx:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+b)))
	if b5 == 0 {
		j = l
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+b3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ab)
	e8 = int32(uint32(ab) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(e8)
	e9 = int32(uint32(ab) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(e9)
	fa = Fn15023(m, g, d+4, 3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		j = l
		goto b
	}
	fc = Fn15023(m, g, b5, ab)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		j = l
		goto b
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	b7 = 8
	fe = b6<<(uint(b7)%32) | int32(uint32(b6)>>(uint(b7)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(fe)
	ff = Fn15023(m, g, d+4, 2)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		j = l
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b8 != 0 {
		goto by
	}
bz:
	j = 1
b:
	m.G0 = d + 16
	if j == 0 {
		ac = w
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b9 = Fn15484(m, g, fk, fl)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if b9 != 0 {
		ac = b9
		goto q
	}
	Fn14959(m)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	Fn14960(m, 8972548, 133, 8404768)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aO = 0
	Fn14961(m, 50, 107, aO, aO)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	ac = aO
q:
	Fn15016(m, g)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	x = ac
	goto h
bg:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = 0
	if aH == aI {
		aM = aI
		goto J
	}
	aJ = eH
	aK = eI
	bW = aH
bA:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bX == bY {
		goto bB
	}
	aM = bX - bY
J:
	if aM == 0 {
		goto br
	}
	goto bh
bB:
	aL = 1
	bZ = bW - aL
	if bZ != 0 {
		aJ = aJ + aL
		aK = aK + aL
		bW = bZ
		goto bA
	}
	aM = aI
	goto J
bs:
	Fn14959(m)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn14960(m, 8972548, 114, 8404768)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	b1 = 0
	Fn14961(m, 50, 116, b1, b1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	x = 0
	goto h
bt:
	Fn15016(m, g)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	x = 0
	goto h
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eX == 0 {
		j = l
		goto b
	}
	goto bv
bw:
	b3 = 24
	b4 = 20
	goto bx
by:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fi = Fn15023(m, g, fh, b8)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		j = l
		goto b
	}
	goto bz
bi:
	ca = 2
	goto bj
bk:
	fw = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15598(m, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, fy, 8973294, 47)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, fA, 8973294, 48)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15841(m, fC, 8973294, 49)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15841(m, fE, 8973294, 50)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn15841(m, fG, 8973294, 51)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn15841(m, b, 8973294, 52)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bl
ac:
	Fn14959(m)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	Fn14960(m, 8987124, 6933, 8493577)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cd = 0
	Fn13931(m, l0, 40, 208, cd, cd)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto x
af:
	return 1
}
func Fn15523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dS, b, bF, dT, B, dU, dV, dW, dX, bG, dY, dZ, d0, d1, d2, o int32
	var t, d3, d4, d5, d6, d7, d8, d9, ea, bH, eb, bI, ec, ae, L, ed int32
	var ee, u, af, ag, ah, ef, bJ, eg, ai, N, bK, bL, bM, aj, bN, bO int32
	var ak, al, bP, bQ, am, an, bR, ao, ap, bS, aq, ar, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, eh, as, b1, b2, at, b3, au, av, b4, aw, ax, b5 int32
	var ay, az, b6, b7, aA, b8, aB, ei, ej, b9, ca, ek, cb, el, em, cc int32
	var aC, C, en, eo, ep, eq, er, es, et, eu, aD, O, ev, ew, aE, D int32
	var ex, aF, aG, ey, aH, ez, aI, eA, eB, eC, E, eD, aJ, F, eE, eF int32
	var eG, eH, aK, G, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, cd, aL, eR int32
	var eS, eT, eU, eV, v, eW, aM, aN, aO, p, ce, eX, cf, cg, ch, H int32
	var ci, cj, ck, P, aP, aQ, aR, eY, cl, cm, cn, eZ, e0, e1, co, e2 int32
	var I, aS, e3, e4, e5, e6, e7, cp, cq, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var cr, cs, ct, fv, fw, fx, aT, fy, fz, fA, cu, fB, fC, fD, cv, cw int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, w, f1, Q, f2, J, e, f3, cx, x int32
	var f4, g, cy, f5, f6, cz, f7, cA, aU, y, cB, cC, aV, cD, f8, cE int32
	var cF, h, f9, ga, gb, aW, gc, R, gd, ge, gf, gg, gh, gi, gj, cG int32
	var gk, aX, cH, aY, cI, gl, gm, gn, cJ, gp, gq, gr, aZ, cK, gs, cL int32
	var gt, gu, gv, q, a0, a1, a2, gw, cM, gx, a3, S, cN, cO, cP, a4 int32
	var cQ, cR, a5, a6, cS, cT, a7, a8, cU, a9, ba, cV, bb, bc, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, gy, bd, c4, c5, be, c6, bf, bg, c7, bh int32
	var bi, c8, bj, bk, c9, da, z, db, gz, bl, bm, gA, gB, dc, gC, gD int32
	var gE, dd, gF, de, gG, d, df, dg, f, gH, gI, dh, di, gJ, gK, gL int32
	var dj, T, dk, gM, gN, dl, dm, dn, do, dp, r, dq, gO, U, gP, dr int32
	var gQ, gR, ds, gS, gT, dt, gU, gV, du, dv, dw, dx, dy, bn, bo, V int32
	var dz, bp, dA, bq, br, W, dB, bs, dC, X, bt, Y, dD, bu, dE, bv int32
	var dF, j, k, l, A, gW, bw, Z, aa, bx, dG, by, dH, dI, bz, ab int32
	var ac, bA, dJ, dK, dL, bB, ad, bC, dM, bD, dN, dO, bE, n, s, dP int32
	var gX, gY, gZ, g0, g1, i, g2, g3, g4, g5, dQ, g6, g7, g8, K, g9 int32
	var ha, hb, hc, hd, dR, he, hf, c int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	_ = gJ
	dS = m.G0
	b = dS - 128
	m.G0 = b
	bF = Fn15524(m, l0, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bF <= 0 {
		c = bF
		goto b
	}
	B = 1
	switch l0 {
	case 0, 8:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	case 4:
		goto G
	case 5:
		c = B
		goto b
	case 7:
		aS = B
		goto m
	}
	Fn14959(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn14960(m, 8984482, 407, 8535364)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	Fn14961(m, 6, 786689, 9005971, b)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 128
	return c
a:
	return 0
j:
	f1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = Fn15653(m, f1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f3 = Fn27955(m, e)
	a = m.M
	cx = b + 108
	x = 0
	f4 = m.G0
	g = f4 - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	if J == x {
		K = x
		goto i
	}
	if Q == 0 {
		K = x
		goto i
	}
	cy = 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if f5 != 104 {
		aU = x
		y = cy
		goto n
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if f6 != 101 {
		aU = x
		y = cy
		goto n
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	f7 = base.B2i32(cz != 120)
	if cz != 120 {
		goto H
	}
	cA = 3
I:
	aU = cA
	y = f7
n:
	cB = aU + w
	if Q == 0 {
		goto k
	}
	if cB == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cC == 0 {
		goto k
	}
	aV = Q
	cD = cC
J:
	f8 = Fn27948(m, cB, cD)
	a = m.M
	if f8 == 0 {
		goto K
	}
	cE = aV + 20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF != 0 {
		aV = cE
		cD = cF
		goto J
	}
k:
	h = 0
L:
	if cx != 0 {
		goto M
	}
N:
	if h == 0 {
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch f9 - 1 {
	case 0, 1:
		goto O
	default:
		d = 0
	case 3:
		goto P
	case 4:
		goto Q
	}
f:
	df = 1
	if uint32(d) <= uint32(df) {
		goto R
	}
	dg = d
S:
	f = Fn15839(m, dg, 8974865, 327)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if d == 0 {
		goto T
	}
	gI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch gI - 1 {
	case 0, 1:
		goto U
	default:
		i = d
	case 3:
		goto V
	case 4:
		goto W
	}
d:
	hu = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(J))) = hu
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn14339(m, g2)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	K = 1
i:
	m.G0 = g + 16
	if K == 0 {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	he = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = hf
	c = 1
	goto b
Y:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f0 == 7 {
		goto Z
	}
aa:
	c = aS
	goto b
ab:
	switch l0 {
	case 0, 8:
		goto ac
	default:
		c = I
		goto b
	}
m:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch e3 - 1 {
	case 0:
		goto Y
	case 1:
		goto ad
	default:
		c = aS
		goto b
	}
D:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 != 7 {
		goto ab
	}
	aS = I
	goto m
G:
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eR != 2 {
		goto ae
	}
	if l1 == 0 {
		w = cd
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = v
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eW == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 7890280
	aM = l2 + 40
	aN = 50
	aO = 0
	p = aO
ag:
	ce = aM + p
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if eX == 0 {
		goto ah
	}
	cf = p + 1
	if aN != cf {
		p = cf
		goto ag
	}
	cl = v
	cm = aN
	cn = aO
ai:
	eZ = Fn27955(m, cl)
	a = m.M
	if 3 < uint32(eZ+(cm+cn)) {
		w = aM
		goto j
	}
	Fn14959(m)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	Fn14960(m, 8984482, 573, 8535364)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	co = 0
	Fn14961(m, 6, 786691, co, co)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c = -1
	goto b
F:
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eM != 1 {
		c = B
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if eN&-4 != 4 {
		c = B
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = eP
	c = B
	goto b
E:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bG == 0 {
		goto aj
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d2 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t&49648 != 0 {
		goto ak
	}
al:
	if t&2048 != 0 {
		goto am
	}
an:
	if t&1536 != 0 {
		goto ao
	}
ap:
	if t&12288 != 0 {
		goto aq
	}
ar:
	if t&6 != 0 {
		goto as
	}
at:
	if t&8 == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d8 != 0 {
		goto l
	}
g:
	Fn14959(m)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn14960(m, 8984482, 446, 8535364)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bH = 0
	Fn14961(m, 6, 147, bH, bH)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	c = -2
	goto b
aj:
	Fn14959(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn14960(m, 8984482, 424, 8535364)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0
	Fn14961(m, 6, 524556, 9005971, b+16)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	c = 0
	goto b
l:
	bI = 1
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch ec - bI {
	case 0:
		goto au
	case 1:
		goto av
	default:
		c = bI
		goto b
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	}
ak:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if d3 == 0 {
		goto g
	}
	goto al
am:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if d4 == 0 {
		goto g
	}
	goto an
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if d5 == 0 {
		goto g
	}
	goto ap
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if d6 == 0 {
		goto g
	}
	goto ar
as:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d7 == 0 {
		goto g
	}
	goto at
az:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	G = b + 108
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(G))) = eI
	eL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = eL
	hs = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(aK))) = ht
	c = 1
	goto b
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	F = b + 108
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(F))) = eE
	eH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = eH
	hq = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = hr
	c = 1
	goto b
ay:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	E = b + 108
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	eD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = eD
	ho = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(aI))) = hp
	c = 1
	goto b
aw:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	D = b + 108
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aF == 0 {
		aH = aG
		goto o
	}
	if aG != 0 {
		aH = aG
		goto o
	}
	ey = Fn27955(m, aF)
	a = m.M
	aH = ey
o:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	ez = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = ez
	hm = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(aE))) = hn
	c = 1
	goto b
av:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if u != 0 {
		goto aA
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	O = b + 108
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(O))) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ew
	hk = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(aD))) = hl
	c = 1
	goto b
au:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = b + 108
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ee
	hg = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(ae))) = hh
	c = 1
	goto b
aA:
	if bG == 2 {
		goto aB
	}
	Fn14959(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn14960(m, 8984482, 492, 8535364)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = et
	Fn14961(m, 6, 524556, 8711826, b+32)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	c = 0
	goto b
aB:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ah = ag - 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ef&4 != 0 {
		goto aC
	}
	if ag == 0 {
		goto aD
	}
	eh = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(eh+ah<<2)))
	b1 = 0
	b2 = 16
	at = int32(uint32(as) >> (uint(b2) % 32))
	if at != 0 {
		goto aE
	}
	b3 = b1
aF:
	if at != 0 {
		goto aG
	}
	au = as
aH:
	av = int32(uint32(au) >> 8)
	if av != 0 {
		goto aI
	}
	b4 = 0
aJ:
	if av != 0 {
		goto aK
	}
	aw = au
aL:
	ax = int32(uint32(aw) >> 4)
	if ax != 0 {
		goto aM
	}
	b5 = 0
aN:
	if ax != 0 {
		goto aO
	}
	ay = aw
aP:
	az = int32(uint32(ay) >> 2)
	if az != 0 {
		goto aQ
	}
	b6 = 0
aR:
	if az != 0 {
		goto aS
	}
	b7 = ay
aT:
	aA = ah<<5 | base.B2i32(as != b1) | b3 | b4 | b5 | b6 + base.B2i32(1 < uint32(b7))
p:
	b8 = base.I32_div_s(aA+7, int32(8))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = b8
	aB = Fn15838(m, b8, 8984482, 473)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = aB
	if aB == 0 {
		goto aU
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	if b9 < 0 {
		goto aV
	}
	ca = 1
	ek = Fn14352(m, ej, aB, b9, ca, ca)
	a = m.M
	cb = ek
aW:
	if cb < 0 {
		goto aX
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	C = b + 108
	en = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	eq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = eq
	hi = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(aC))) = hj
	c = 1
	goto b
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 0 < bJ {
		goto aY
	}
	bZ = af
aZ:
	if ag != 0 {
		goto a0
	}
	b0 = 0
a1:
	aA = b0
	goto p
aY:
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = eg
	N = ah
	bK = af
	bL = bJ
	bM = af
a2:
	if N != 0 {
		goto a3
	}
	aj = -1
a4:
	bN = 0
	bO = 16
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	al = int32(uint32(ak) >> (uint(bO) % 32))
	if al != 0 {
		goto a5
	}
	bP = bN
a6:
	bQ = 0
	if al != 0 {
		goto a7
	}
	am = ak
a8:
	an = int32(uint32(am) >> 8)
	if an != 0 {
		goto a9
	}
	bR = bQ
ba:
	if an != 0 {
		goto bb
	}
	ao = am
bc:
	ap = int32(uint32(ao) >> 4)
	if ap != 0 {
		goto bd
	}
	bS = 0
be:
	if ap != 0 {
		goto bf
	}
	aq = ao
bg:
	ar = int32(uint32(aq) >> 2)
	if ar != 0 {
		goto bh
	}
	bT = 0
bi:
	if ar != 0 {
		goto bj
	}
	bU = aq
bk:
	if N != 0 {
		goto bl
	}
	bV = bP | base.B2i32(ak != bQ) | bR | bS | bT + base.B2i32(1 < uint32(bU))
bm:
	bW = (aj^-1)&32 + bK + bV
	bX = 1
	bY = bL - bX
	if bY != 0 {
		ai = ai + 4
		N = N - bX
		bK = bW
		bL = bY
		bM = aj
		goto a2
	}
	bZ = bW
	goto aZ
a3:
	aj = bM
	goto a4
a5:
	bP = bO
	goto a6
a7:
	am = al
	goto a8
a9:
	bR = 8
	goto ba
bb:
	ao = an
	goto bc
bd:
	bS = 4
	goto be
bf:
	aq = ap
	goto bg
bh:
	bT = 2
	goto bi
bj:
	bU = ar
	goto bk
bl:
	bV = bN
	goto bm
a0:
	b0 = bZ
	goto a1
aD:
	aA = 0
	goto p
aE:
	b3 = b2
	goto aF
aG:
	au = at
	goto aH
aI:
	b4 = 8
	goto aJ
aK:
	aw = av
	goto aL
aM:
	b5 = 4
	goto aN
aO:
	ay = ax
	goto aP
aQ:
	b6 = 2
	goto aR
aS:
	b7 = az
	goto aT
aU:
	c = 0
	goto b
aV:
	cb = -1
	goto aW
aX:
	el = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	Fn15841(m, el, 8984482, 480)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = cc
	c = cc
	goto b
ae:
	Fn14959(m)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	Fn14960(m, 8984482, 555, 8535364)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eU
	Fn14961(m, 6, 147, 8896314, b - -64)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	c = aL
	goto b
af:
	w = v
	goto j
ah:
	if p == 49 {
		goto bn
	}
	cg = aM + p
	ch = p ^ -1 + aN
	H = 0
bo:
	ci = H + cg
	cj = v + H
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ck == 0 {
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(ck)
	P = H + 1
	if ch != P {
		H = P
		goto bo
	}
	aP = v + P
	aQ = ch
	aR = P + cg
q:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(eY)
	cl = aP
	cm = p
	cn = aQ
	goto ai
bn:
	aP = v
	aQ = aO
	aR = ce
	goto q
bp:
	aP = cj
	aQ = H
	aR = ci
	goto q
ad:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch e4 - 1 {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	case 3:
		goto bs
	case 4:
		goto bt
	case 6:
		goto bu
	}
	Fn14959(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn14960(m, 8984482, 649, 8535364)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	Fn14961(m, 6, 524556, 8957080, b+80)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	c = 0
	goto b
bu:
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fn = Fn15934(m, fl, fm, l2+28)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	c = fn
	goto b
bt:
	fh = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fi = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fj = Fn15926(m, fh, l2+24, fi, l2+20)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	c = fj
	goto b
bs:
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ff = Fn15924(m, fc, fd, fe)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	c = ff
	goto b
br:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cq != 0 {
		goto bv
	}
	fa = Fn15912(m, cp, l2+20)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != 0 {
		goto r
	}
	c = 0
	goto b
bq:
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e6 = Fn15907(m, e5, l2+20)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	c = e6
	goto b
r:
	c = 1
	goto b
bv:
	e8 = Fn15921(m, cp, cq)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 != 0 {
		goto r
	}
	c = 0
	goto b
ac:
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fu != 1 {
		c = I
		goto b
	}
	if l0 != 0 {
		goto bw
	}
	cr = 28
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(l2+cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ct != 0 {
		goto by
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if fv == 0 {
		goto bz
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	cu = fA
bA:
	switch cu - 1 {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	case 3:
		goto bD
	case 4:
		goto bE
	case 6:
		goto bF
	}
	Fn14959(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn14960(m, 8984482, 695, 8535364)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fX
	Fn14961(m, 6, 524556, 8957134, b+96)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	c = 0
	goto b
bw:
	cr = 20
	goto bx
bF:
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn15936(m, fQ, fS, cs)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	c = fT
	goto b
bE:
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fO = Fn15929(m, fM, fN, cs)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	c = fO
	goto b
bD:
	fI = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fK = Fn15927(m, fI, fJ)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	c = fK
	goto b
bC:
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cw != 0 {
		goto bG
	}
	fG = Fn15914(m, cv, I)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	c = fG
	goto b
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fC = Fn15909(m, fB, I)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	c = fC
	goto b
by:
	cu = ct
	goto bA
bz:
	Fn14959(m)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	Fn14960(m, 8984482, 667, 8535364)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aT = 0
	Fn14961(m, 6, 786691, aT, aT)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c = aT
	goto b
bG:
	fE = Fn15922(m, cv, cw)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	c = fE
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 96
	goto aa
H:
	cA = 0
	goto I
K:
	h = aV
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(cx))) = base.B2i32(h != 0)
	goto N
c:
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn14339(m, g7)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	K = 0
	goto i
bH:
	Fn14959(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	Fn14960(m, 8974865, 122, 8435621)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dQ = 0
	Fn14961(m, 15, 103, dQ, dQ)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto c
bI:
	gG = Fn27955(m, e)
	a = m.M
	d = gG + 1
	goto f
Q:
	if y != 0 {
		d = f3
		goto f
	}
	de = Fn27955(m, e)
	a = m.M
	if de&1 != 0 {
		goto bH
	}
	d = int32(uint32(de) >> 1)
	goto f
P:
	if y != 0 {
		goto bI
	}
	Fn14959(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	Fn14960(m, 8974865, 112, 8435621)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dd = 0
	Fn14961(m, 15, 524550, dd, dd)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto c
O:
	if y == 0 {
		goto bJ
	}
	aW = g + 8
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = base.B2i32(gc == 45) + e
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if gd != 48 {
		goto s
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if ge|32 != 120 {
		goto s
	}
	gf = Fn14310(m, aW, R+2)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf != 0 {
		goto t
	}
	aX = 0
u:
	cH = aX
bK:
	if cH == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aY == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cI == 2 {
		goto bL
	}
	aZ = aY
	cK = cI
bM:
	if cK != 1 {
		q = aZ
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(gs != 0) == 0 {
		q = cL
		goto v
	}
	gt = Fn14429(m, cL, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto c
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = gv
v:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = a1 - 1
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if gw&4 != 0 {
		goto bN
	}
	if a1 == 0 {
		goto bO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(gy+a2<<2)))
	c4 = 0
	c5 = 16
	be = int32(uint32(bd) >> (uint(c5) % 32))
	if be != 0 {
		goto bP
	}
	c6 = c4
bQ:
	if be != 0 {
		goto bR
	}
	bf = bd
bS:
	bg = int32(uint32(bf) >> 8)
	if bg != 0 {
		goto bT
	}
	c7 = 0
bU:
	if bg != 0 {
		goto bV
	}
	bh = bf
bW:
	bi = int32(uint32(bh) >> 4)
	if bi != 0 {
		goto bX
	}
	c8 = 0
bY:
	if bi != 0 {
		goto bZ
	}
	bj = bh
b0:
	bk = int32(uint32(bj) >> 2)
	if bk != 0 {
		goto b1
	}
	c9 = 0
b2:
	if bk != 0 {
		goto b3
	}
	da = bj
b4:
	z = a2<<5 | base.B2i32(bd != c4) | c6 | c7 | c8 | c9 + base.B2i32(1 < uint32(da))
w:
	if z&7 != 0 {
		goto b5
	}
	db = z + 8
b6:
	gz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gz == 1 {
		goto b7
	}
	bl = z
b8:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bm == 0 {
		goto b9
	}
	if uint32(bl) <= uint32(bm<<3) {
		d = bm
		goto f
	}
	Fn14959(m)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	Fn14960(m, 8974865, 102, 8435621)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dc = 0
	Fn14961(m, 15, 116, dc, dc)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto c
bJ:
	ga = Fn14310(m, g+8, e)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cH = ga
	goto bK
t:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gj != 45 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aW)))
	gk = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if gk == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = 1
x:
	aX = 1
	goto u
s:
	gh = Fn14311(m, aW, R)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		goto t
	}
	aX = 0
	goto u
bL:
	gl = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if gl == 0 {
		gq = *(*int32)(unsafe.Add(a, uint32(g)+8))
		gr = *(*int32)(unsafe.Add(a, uint32(h)+4))
		aZ = gq
		cK = gr
		goto bM
	}
	Fn14959(m)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	Fn14960(m, 8974865, 60, 8435621)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cJ = 0
	Fn14961(m, 15, 122, cJ, cJ)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto c
bN:
	cM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < cM {
		goto ca
	}
	c2 = a0
cb:
	if a1 != 0 {
		goto cc
	}
	c3 = 0
cd:
	z = c3
	goto w
ca:
	gx = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = gx
	S = a2
	cN = a0
	cO = cM
	cP = a0
ce:
	if S != 0 {
		goto cf
	}
	a4 = -1
cg:
	cQ = 0
	cR = 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a6 = int32(uint32(a5) >> (uint(cR) % 32))
	if a6 != 0 {
		goto ch
	}
	cS = cQ
ci:
	cT = 0
	if a6 != 0 {
		goto cj
	}
	a7 = a5
ck:
	a8 = int32(uint32(a7) >> 8)
	if a8 != 0 {
		goto cl
	}
	cU = cT
cm:
	if a8 != 0 {
		goto cn
	}
	a9 = a7
co:
	ba = int32(uint32(a9) >> 4)
	if ba != 0 {
		goto cp
	}
	cV = 0
cq:
	if ba != 0 {
		goto cr
	}
	bb = a9
cs:
	bc = int32(uint32(bb) >> 2)
	if bc != 0 {
		goto ct
	}
	cW = 0
cu:
	if bc != 0 {
		goto cv
	}
	cX = bb
cw:
	if S != 0 {
		goto cx
	}
	cY = cS | base.B2i32(a5 != cT) | cU | cV | cW + base.B2i32(1 < uint32(cX))
cy:
	cZ = (a4^-1)&32 + cN + cY
	c0 = 1
	c1 = cO - c0
	if c1 != 0 {
		a3 = a3 + 4
		S = S - c0
		cN = cZ
		cO = c1
		cP = a4
		goto ce
	}
	c2 = cZ
	goto cb
cf:
	a4 = cP
	goto cg
ch:
	cS = cR
	goto ci
cj:
	a7 = a6
	goto ck
cl:
	cU = 8
	goto cm
cn:
	a9 = a8
	goto co
cp:
	cV = 4
	goto cq
cr:
	bb = ba
	goto cs
ct:
	cW = 2
	goto cu
cv:
	cX = bc
	goto cw
cx:
	cY = cQ
	goto cy
cc:
	c3 = c2
	goto cd
bO:
	z = 0
	goto w
bP:
	c6 = c5
	goto bQ
bR:
	bf = be
	goto bS
bT:
	c7 = 8
	goto bU
bV:
	bh = bg
	goto bW
bX:
	c8 = 4
	goto bY
bZ:
	bj = bi
	goto b0
b1:
	c9 = 2
	goto b2
b3:
	da = bk
	goto b4
b5:
	db = z
	goto b6
b7:
	bl = db
	goto b8
b9:
	d = int32(uint32(bl+7) >> 3)
	goto f
R:
	dg = df
	goto S
T:
	i = 0
	goto d
W:
	if y == 0 {
		goto cz
	}
	if d == 0 {
		i = d
		goto d
	}
	base.MemoryCopy(m, f, e, d)
	i = d
	goto d
V:
	if (f^e)&3 != 0 {
		goto cA
	}
	dw = 0
	dx = base.B2i32(d != dw)
	if e&3 == dw {
		goto cB
	}
	if d == 0 {
		goto cC
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dy)
	if dy == 0 {
		goto cD
	}
	bn = 1
	bo = f + bn
	V = d - bn
	dz = 0
	bp = e + bn
	if bp&3 == dz {
		goto y
	}
	if V == 0 {
		goto y
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(dA)
	if dA == 0 {
		n = V
		s = bo
		goto e
	}
	bq = 2
	br = f + bq
	W = d - bq
	dB = 0
	bs = e + bq
	if bs&3 == dB {
		goto z
	}
	if W == 0 {
		goto z
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(dC)
	if dC == 0 {
		n = W
		s = br
		goto e
	}
	X = 3
	bt = f + X
	Y = d - X
	dD = 0
	bu = e + X
	if bu&X == dD {
		goto A
	}
	if Y == 0 {
		goto A
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(dE)
	if dE == 0 {
		n = Y
		s = bt
		goto e
	}
	bv = 4
	dF = d - bv
	j = dF
	k = f + bv
	l = e + bv
	A = base.B2i32(dF != 0)
h:
	if A == 0 {
		bE = k
		goto B
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if gW == 0 {
		goto cE
	}
	if uint32(j) < 4 {
		ab = j
		ac = k
		bA = l
		goto C
	}
	bw = j
	Z = k
	aa = l
cF:
	bx = *(*int32)(unsafe.Add(a, uint32(aa)))
	dG = -2139062144
	if (16843008-bx|bx)&dG != dG {
		dJ = bw
		dK = Z
		dL = aa
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bx
	by = 4
	dH = Z + by
	dI = aa + by
	bz = bw - by
	if 3 < uint32(bz) {
		bw = bz
		Z = dH
		aa = dI
		goto cF
	}
	ab = bz
	ac = dH
	bA = dI
C:
	if ab == 0 {
		bE = ac
		goto B
	}
	dJ = ab
	dK = ac
	dL = bA
cG:
	bB = dJ
	ad = dK
	bC = dL
cH:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(dM)
	if dM == 0 {
		goto cI
	}
	bD = 1
	dN = ad + bD
	dO = bB - bD
	if dO != 0 {
		bB = dO
		ad = dN
		bC = bC + bD
		goto cH
	}
	bE = dN
B:
	n = 0
	s = bE
e:
	if n != 0 {
		goto cJ
	}
cK:
	i = d - 1
	goto d
U:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d < 0 {
		goto cL
	}
	di = 1
	gJ = Fn14352(m, dh, f, d, di, di)
	a = m.M
cL:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gK != 1 {
		i = d
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if base.B2i32(gL != 0) == 0 {
		i = d
		goto d
	}
	dj = d & 3
	if dj != 0 {
		goto cM
	}
	do = f
	dp = d
cN:
	if uint32(d) < 4 {
		i = d
		goto d
	}
	r = do
	dq = dp
cO:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = -1
	gP = gO ^ U
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(gP)
	dr = r + 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	gR = gQ ^ U
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(gR)
	ds = r + 2
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	gT = gS ^ U
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(gT)
	dt = r + 3
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	gV = gU ^ U
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(gV)
	du = 4
	dv = dq - du
	if dv != 0 {
		r = r + du
		dq = dv
		goto cO
	}
	i = d
	goto d
cM:
	T = f
	dk = dj
cP:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	gN = gM ^ -1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(gN)
	dl = 1
	dm = T + dl
	dn = dk - dl
	if dn != 0 {
		T = dm
		dk = dn
		goto cP
	}
	do = dm
	dp = d & -4
	goto cN
cA:
	ab = d
	ac = f
	bA = e
	goto C
cB:
	j = d
	k = f
	l = e
	A = dx
	goto h
cC:
	j = d
	k = f
	l = e
	A = dx
	goto h
cD:
	n = d
	s = f
	goto e
y:
	j = V
	k = bo
	l = bp
	A = base.B2i32(V != dz)
	goto h
z:
	j = W
	k = br
	l = bs
	A = base.B2i32(W != dB)
	goto h
A:
	j = Y
	k = bt
	l = bu
	A = base.B2i32(Y != dD)
	goto h
cE:
	n = j
	s = k
	goto e
cI:
	n = bB
	s = ad
	goto e
cJ:
	base.MemoryFill(m, s, int32(0), n)
	goto cK
cz:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dP
	gX = Fn15860(m, f, d, g+12, e)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX != 0 {
		i = d
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn14339(m, gZ)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn15841(m, f, 8974865, 334)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	K = dP
	goto i
X:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g9 != 0 {
		c = aL
		goto b
	}
	Fn14959(m)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	Fn14960(m, 8984482, 586, 8535364)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hc
	Fn14961(m, 6, 147, 8560160, b+48)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	c = -2
	goto b
}
func Fn19546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, dA, k, dB, dC, dD, dE, dF, dG, dH, dI, i, d, dJ, dK, dL int32
	var b, bn, bo, dM, dN, w, W, f, x, N, dO, dP, dQ, dR, dS, dT int32
	var aq, dU, dV, dW, X, bp, dX, dY, Y, bq, dZ, d0, d1, d2, r, y int32
	var ar, br, bs, bt, as, d3, d4, d5, d6, at, bu, d7, d8, l, bv, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, au, z, bw, bx, Z, by, A, av, aw int32
	var aa, bz, B, bA, bB, C, bC, bD, bE, bF, ax, bG, bH, bI, bJ, D int32
	var bK, bL, bM, bN, bO, bP, ay, bQ, bR, bS, az, bT, eh, ei, ej, bU int32
	var ek, el, E, aA, bV, bW, bX, aB, em, en, eo, ep, aC, ab, aD, bY int32
	var aE, eq, g, er, aF, aG, s, bZ, b0, aH, aI, ac, aJ, b1, b2, aK int32
	var b3, b4, es, b5, b6, aL, aM, b7, b8, b9, ca, cb, ad, aN, cc, cd int32
	var ae, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aO int32
	var aP, aQ, aR, eH, eI, eJ, eK, aS, ce, cf, cg, F, eL, G, aT, ch int32
	var ci, cj, aU, eM, eN, eO, eP, aV, ck, cl, eQ, eR, h, eS, e, cm int32
	var aW, aX, cn, co, aY, eT, eU, cp, O, af, eV, eW, eX, aZ, cq, cr int32
	var cs, a0, eY, eZ, e0, e1, a1, ag, ct, cu, cv, e2, cw, H, cx, cy int32
	var cz, cA, n, ah, e3, e4, e5, e6, e7, e8, e9, c, a2, fa, P, t int32
	var ai, cB, fb, fc, cC, cD, j, I, cE, cF, cG, aj, fd, u, fe, cH int32
	var cI, ff, cJ, fg, cK, fh, fi, cL, fj, fk, cM, cN, cO, cP, cQ, ak int32
	var a3, cR, a4, cS, fl, fm, cT, al, a5, cU, a6, am, fn, fo, fp, fq int32
	var a7, a8, cV, cW, cX, a9, fr, cY, cZ, an, ba, bb, bc, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, Q, fB, c0, fC, fD, fE, c1, fF, fG, fH int32
	var c2, c3, bd, c4, fI, fJ, fK, fL, be, bf, fM, fN, fO, fP, fQ, bg int32
	var c5, R, S, c6, c7, c8, bh, fR, fS, fT, fU, bi, c9, da, db, fV int32
	var fW, dc, dd, de, T, fX, o, fY, fZ, f0, f1, df, f2, p, J, K int32
	var L, f3, f4, ao, U, v, ap, f5, bj, bk int32
	var dg, dh, f6, f7, di, f8, dj, f9, bl, dk, dl, ga, dm, dn, do, dp int64
	var dq, dr, gb, gc, ds, gd, dt, ge, bm, du, dv, gf, dw, dx, dy, V int64
	var dz int64
	q = 0
	dg = 0
	dA = m.G0
	k = dA - 32
	m.G0 = k
	if l1 == q {
		i = q
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if dB != 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if dC != 0 {
		i = q
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+144))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	dH = Fn16289(m, dG, k, dF, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH <= 0 {
		bj = k
		bk = q
		goto j
	}
	i = k
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	dL = m.G0
	b = dL - 1232
	m.G0 = b
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	if l1 == bn {
		goto t
	}
	bo = Fn19541(m, l4, l5, l0+8, dJ, dK, b+16, b+12)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bo == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = bo
	W = dN
v:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+144))
	N = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if l1 == 0 {
		goto k
	}
	if uint32(l3) < uint32(N) {
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if dR == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(x)+28))
	X = *(*int32)(unsafe.Add(a, uint32(f)+148))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+152))
	dX = Fn15874(m, b+1128, l1, N)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		p = b
		J = 0
		K = k
		L = i
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if Y < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = Y
	bq = b + 1168
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = bq
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+144))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+36))
	m.T0[d1].(func(*base.Module, int32))(m, b+1040)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	r = 1
	y = b + 1128
	ar = 0
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if br == ar {
		goto z
	}
	as = br
A:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if d3&1 != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	at = as + d6
l:
	bu = at
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	l = f + d0<<1
	if i != 0 {
		goto D
	}
	bv = l
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, f+d8, bv, w, W, b+1128)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		o = r
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)+144))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ef = m.T0[ee].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, bu, l, f+ed*3, w, W, b+1168, 49)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == 0 {
		o = r
		goto b
	}
	au = int32(uint32(dV*dW+7) >> 3)
	if uint32(Y) < uint32(au) {
		o = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = Y - au
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = b + 1168 + au
	z = b + 1156
	bw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+24))
	by = bx - Z + 7
	A = int32(uint32(by) >> 3)
	if uint32(bw) < uint32(A) {
		az = q
		goto m
	}
	av = bw - A
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = aw + A
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	bz = Z + 7
	B = int32(uint32(bz) >> 3)
	if uint32(av) < uint32(B) {
		az = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av - B
	*(*int32)(unsafe.Add(a, uint32(z))) = B + aa
	if A != 0 {
		goto F
	}
	do = 0
G:
	*(*int64)(unsafe.Add(a, uint32(b+1080))) = do
	if B != 0 {
		goto H
	}
	bS = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b+1076))) = bS
	az = 1
m:
	if az == 0 {
		o = r
		goto b
	}
	bT = b + 1040
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	eh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[eh].(func(*base.Module, int32, int64))(m, bT, dy)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(X)+8))
	m.T0[ei].(func(*base.Module, int32, int32))(m, bT, 3)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	ek = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.T0[ek].(func(*base.Module, int32, int32))(m, b+1040, bU)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	E = b + 1128
	aA = 0
	bV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bV == aA {
		goto J
	}
	aB = bV
K:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	if em&1 != 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aC = aB + ep
n:
	ab = aC
M:
	aD = b + 1040
	bY = b + 1128
	aE = 0
	eq = m.G0
	g = eq - 208
	m.G0 = g
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(er)+144))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	if aG == aE {
		F = 1
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	bZ = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = aE
	aI = b + 1168
	ac = 0
	aJ = g + 32
	b1 = aE
N:
	if uint32(ac) < uint32(s) {
		goto O
	}
	aM = aH
	b7 = aI
	b8 = ac
P:
	b9 = b8 - s
	*(*int32)(unsafe.Add(a, uint32(aJ))) = int32(uint32(aM)>>(uint(b9)%32)) & int32(int64(bZ<<(uint(s)%32))^int64(bZ))
	ca = b1 + 1
	if ca != aG {
		aH = aM
		aI = b7
		ac = b9
		aJ = aJ + 4
		b1 = ca
		goto N
	}
	cb = 0
	ad = cb
	aN = cb
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(g+32+aN<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(cd)+148))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	m.T0[et].(func(*base.Module, int32, int32))(m, g+176, aD)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.T0[ev].(func(*base.Module, int32, int32))(m, g+176, 6)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.T0[ex].(func(*base.Module, int32, int32))(m, g+176, aD)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	m.T0[ez].(func(*base.Module, int32, int32))(m, g+176, ad+cc)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cd)+152))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, l, f, g+176, g, 32)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto R
	}
	eF = Fn15884(m, bY, g, b0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto S
	}
	if s != 0 {
		goto T
	}
U:
	cf = 1
	cg = aN + cf
	if cg != aG {
		ad = int32(int64(ad) + int64(int32(1)<<(uint(s)%32)))
		aN = cg
		goto Q
	}
	F = cf
c:
	Fn15844(m, g, 32)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.G0 = g + 208
	if F == 0 {
		o = r
		goto b
	}
	G = b + 1128
	aT = 0
	ch = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ch == aT {
		goto V
	}
	aU = ch
W:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if eM&1 != 0 {
		goto X
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aV = aU + eP
o:
	ck = aV
Y:
	cl = ck - ab
	if cl < 0 {
		o = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = ab
	eQ = Fn19540(m, d, b+1156, b+1168, l, b+1040, b+1088)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		o = r
		goto b
	}
	h = b + 1128
	eS = m.G0
	e = eS - 80
	m.G0 = e
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+144))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	co = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+148))
	eT = *(*int32)(unsafe.Add(a, uint32(aY)+36))
	m.T0[eT].(func(*base.Module, int32))(m, e+48)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if co != 0 {
		goto Z
	}
aa:
	if aX == 0 {
		goto ab
	}
	cp = -1
	O = bU
	af = 0
	V = dy
ac:
	eV = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.T0[eV].(func(*base.Module, int32, int32))(m, e+48, af)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.T0[eX].(func(*base.Module, int32, int64))(m, e+48, V)
	a = m.M
	aZ = 0
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cq == aZ {
		goto ad
	}
	a0 = cq
ae:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if eY&1 != 0 {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = a0 + e1
p:
	ag = a1
ag:
	ct = 16
	cu = e + ct
	cv = 0
	e2 = m.G0
	cw = 48
	H = e2 - cw
	m.G0 = H
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+144))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	n = e + cw
	ah = *(*int32)(unsafe.Add(a, uint32(cx)+148))
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	m.T0[e3].(func(*base.Module, int32, int32))(m, H+ct, n)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.T0[e5].(func(*base.Module, int32, int32))(m, n, 0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.T0[e7].(func(*base.Module, int32, int32))(m, n, O)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = m.G0
	c = e9 - 144
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = *(*int32)(unsafe.Add(a, uint32(a2)+144))
	P = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	t = P << 1
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+148))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(a2)+152))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cC = 0
	if P == cC {
		an = cC
		goto h
	}
	cD = P & 3
	if 4 <= uint32(P) {
		goto ah
	}
	cP = c - -64
	cQ = cu
ai:
	ak = cP
	a3 = cQ
	cR = cD
aj:
	a4 = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	fl = cS & 15
	*(*uint8)(unsafe.Add(a, uint32(ak+a4))) = uint8(fl)
	fm = int32(uint32(cS) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(fm)
	cT = cR - a4
	if cT != 0 {
		ak = ak + 2
		a3 = a3 + a4
		cR = cT
		goto aj
	}
ak:
	al = 0
	if t == al {
		an = al
		goto h
	}
	a5 = 0
	if 4 <= uint32(t) {
		goto al
	}
	cV = al
	cW = a5
am:
	cX = cV
	a9 = a5
an:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(a9+(c - -64 + cW)))))
	cY = cX + fr
	cZ = a9 + 1
	if cZ != 2 {
		cX = cY
		a9 = cZ
		goto an
	}
	an = cY
h:
	ba = c - -64 + t
	bb = 15
	bc = t*bb - an
	fs = bc & bb
	*(*uint8)(unsafe.Add(a, uint32(ba)+2)) = uint8(fs)
	ft = int32(uint32(bc&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(ba)+1)) = uint8(ft)
	fu = int32(uint32(bc)>>8) & bb
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	m.T0[fv].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.T0[fx].(func(*base.Module, int32, int32))(m, c, 5)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	m.T0[fz].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	Q = cv
ao:
	m.T0[cB].(func(*base.Module, int32, int32))(m, c, Q)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c0 = 32
	fC = m.T0[fc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, l, f, c, c+c0, c0)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto ap
	}
	m.T0[cB].(func(*base.Module, int32, int32))(m, n, Q)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c1 = 0
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c - -64 + Q))))
	fG = Fn17896(m, d, c+32, c1, fF, l, n, h)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		bd = c1
		goto q
	}
	c2 = 1
	c3 = Q + c2
	if t+3 != c3 {
		Q = c3
		goto ao
	}
	bd = c2
q:
	c4 = 32
	Fn15844(m, c+c4, c4)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Fn15844(m, c - -64, 67)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.G0 = c + 144
	if bd == 0 {
		R = cv
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	m.T0[fK].(func(*base.Module, int32, int32))(m, n, H+16)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if cz == 0 {
		goto aq
	}
	be = O
	bf = 0
ar:
	fM = Fn15867(m, h, cA, H+12)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fP = Fn17897(m, d, f, be^1, bf, l, n, fO, cA)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		goto at
	}
	bg = 1
	c5 = bf + bg
	if cz != c5 {
		be = int32(uint32(be) >> (uint(bg) % 32))
		bf = c5
		goto ar
	}
	R = bg
d:
	m.G0 = H + 48
	if R == 0 {
		goto au
	}
	if uint32(af) < uint32(aX-1) {
		goto av
	}
	dc = O
	dz = V
aw:
	dd = 1
	de = af + dd
	if aX != de {
		O = dc
		af = de
		V = dz
		goto ac
	}
	T = dd
e:
	Fn15844(m, e+16, 32)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.G0 = e + 80
	o = base.B2i32(T == 0)
b:
	fY = Fn15880(m, b+1128)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	Fn15844(m, b+1168, 49)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn15844(m, b+1088, 32)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if o != 0 {
		goto ax
	}
	df = fY
ay:
	if df != 0 {
		goto k
	}
	Fn15844(m, l1, N)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
az:
	p = b
	J = 0
	K = k
	L = i
g:
	if w == l4 {
		ao = p
		U = J
		v = K
		ap = L
		goto i
	}
	if p+16 != w {
		goto aA
	}
	Fn15844(m, p+16, 1024)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ao = p
	U = J
	v = K
	ap = L
i:
	m.G0 = ao + 1232
	if v != ap {
		bj = v
		bk = U
		goto j
	}
	Fn15844(m, v, 32)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bj = v
	bk = U
j:
	m.G0 = bj + 32
	return bk
s:
	i = l0 + 268
	goto f
a:
	return 0
t:
	w = b + 16
	W = q
	goto v
u:
	ao = b
	U = 0
	v = k
	ap = i
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	p = b
	J = 1
	K = k
	L = i
	goto g
w:
	Fn14959(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn14960(m, 8987630, 74, 8716532)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn14961(m, 57, 179, 8427633, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto az
x:
	Fn14959(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn14960(m, 8987630, 80, 8716532)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 57, 128, aq, aq)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	p = b
	J = aq
	K = k
	L = i
	goto g
y:
	o = 1
	goto b
z:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if bs == 0 {
		at = ar
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		at = ar
		goto l
	}
	as = bt
	goto A
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bu = as + d4 - d5
	goto C
D:
	bv = i
	goto E
F:
	bA = A & 3
	if 32 <= uint32(by) {
		goto aB
	}
	bF = aw
	dk = dg
aC:
	ax = bF
	bG = bA
	dl = dk
aD:
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dm = ga | dl<<8
	bH = 1
	bI = bG - bH
	if bI != 0 {
		ax = ax + bH
		bG = bI
		dl = dm
		goto aD
	}
	dn = dm
aE:
	do = dn & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(Z-bx - -64))%64))
	goto G
aB:
	bB = A & 536870908
	C = aw
	dh = dg
aF:
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	di = 16
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	dj = 8
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	bl = f6 | ((f7|(dh<<(uint(di)%64)|f8<<(uint(dj)%64)))<<(uint(di)%64) | f9<<(uint(dj)%64))
	bC = 4
	bD = C + bC
	bE = bB - bC
	if bE != 0 {
		bB = bE
		C = bD
		dh = bl
		goto aF
	}
	if bA == 0 {
		dn = bl
		goto aE
	}
	bF = bD
	dk = bl
	goto aC
H:
	dp = -1
	bJ = B & 3
	dq = 0
	if 32 <= uint32(bz) {
		goto aG
	}
	bO = aa
	du = dq
aH:
	bP = bJ
	ay = bO
	dv = du
aI:
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dw = gf | dv<<8
	bQ = 1
	bR = bP - bQ
	if bR != 0 {
		bP = bR
		ay = ay + bQ
		dv = dw
		goto aI
	}
	dx = dw
aJ:
	bS = base.I32_wrap_i64(dx & (dp<<(uint(base.I64_extend_i32_u(Z))%64) ^ dp))
	goto I
aG:
	D = aa
	bK = B & 536870908
	dr = dq
aK:
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	ds = 16
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(D))))
	dt = 8
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	bm = gb | ((gc|(dr<<(uint(ds)%64)|gd<<(uint(dt)%64)))<<(uint(ds)%64) | ge<<(uint(dt)%64))
	bL = 4
	bM = D + bL
	bN = bK - bL
	if bN != 0 {
		D = bM
		bK = bN
		dr = bm
		goto aK
	}
	if bJ == 0 {
		dx = bm
		goto aJ
	}
	bO = bM
	du = bm
	goto aH
J:
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if bW == 0 {
		aC = aA
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		aC = aA
		goto n
	}
	aB = bX
	goto K
L:
	en = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ab = aB + en - eo
	goto M
O:
	b2 = aH
	aK = aI
	b3 = ac
aL:
	b4 = aK + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b5 = 8
	b6 = es | b2<<(uint(b5)%32)
	aL = b3 + b5
	if uint32(aL) < uint32(s) {
		b2 = b6
		aK = b4
		b3 = aL
		goto aL
	}
	aM = b6
	b7 = b4
	b8 = aL
	goto P
R:
	F = 0
	goto c
S:
	F = 0
	goto c
T:
	aO = 0
	aP = ad
	aQ = aO
	aR = cc
aM:
	eH = Fn19539(m, d, f, l, aD, aR^1+aP, aQ, g)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		F = aO
		goto c
	}
	eJ = Fn15884(m, bY, g, b0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		F = aO
		goto c
	}
	aS = 1
	ce = aQ + aS
	if s != ce {
		aP = int32(uint32(aP) >> (uint(aS) % 32))
		aQ = ce
		aR = int32(uint32(aR) >> (uint(aS) % 32))
		goto aM
	}
	goto U
V:
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if ci == 0 {
		aV = aT
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		aV = aT
		goto o
	}
	aU = cj
	goto W
X:
	eN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ck = aU + eN - eO
	goto Y
Z:
	base.MemoryCopy(m, e+16, b+1088, co)
	goto aa
ab:
	T = 1
	goto e
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if cr == 0 {
		a1 = aZ
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		a1 = aZ
		goto p
	}
	a0 = cs
	goto ae
af:
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = a0 + eZ - e0
	goto ag
ah:
	j = c - -64
	I = cu
	cE = P & -4
aN:
	cF = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aj = 15
	fd = cG & aj
	*(*uint8)(unsafe.Add(a, uint32(j+cF))) = uint8(fd)
	u = 4
	fe = int32(uint32(cG) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(fe)
	cH = 3
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(I+cF))))
	ff = cI & aj
	*(*uint8)(unsafe.Add(a, uint32(j+cH))) = uint8(ff)
	cJ = 2
	fg = int32(uint32(cI) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j+cJ))) = uint8(fg)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(I+cJ))))
	fh = cK & aj
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(fh)
	fi = int32(uint32(cK) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j+u))) = uint8(fi)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(I+cH))))
	fj = cL & aj
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(fj)
	fk = int32(uint32(cL) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(fk)
	cM = I + u
	cN = j + 8
	cO = cE - u
	if cO != 0 {
		j = cN
		I = cM
		cE = cO
		goto aN
	}
	if cD == 0 {
		goto ak
	}
	cP = cN
	cQ = cM
	goto ai
al:
	cU = al
	a6 = a5
aO:
	am = c - -64 + a6
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(am+3))))
	a7 = cU + fn + fo + fp + fq
	a8 = a6 + 4
	if t&-4 != a8 {
		cU = a7
		a6 = a8
		goto aO
	}
	if t&2 == 0 {
		an = a7
		goto h
	}
	cV = a7
	cW = a8
	goto am
ap:
	bd = 0
	goto q
aq:
	R = 1
	goto d
as:
	R = 0
	goto d
at:
	R = 0
	goto d
au:
	T = 0
	goto e
av:
	S = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c6 == S {
		goto aP
	}
	bh = c6
aQ:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if fR&1 != 0 {
		goto aR
	}
	fU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = bh + fU
r:
	c9 = bi
aS:
	da = c9 - ag
	if da < 0 {
		T = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	db = e + 16
	fV = Fn17898(m, d, O, e+4, db, l, e+48, db)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		T = S
		goto e
	}
	dc = base.I32_wrap_i64(V) & int32(int64(cp<<(uint(cn)%32))^int64(cp))
	dz = int64(uint64(V) >> (uint(base.I64_extend_i32_u(cn)) % 64))
	goto aw
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c7 == 0 {
		bi = S
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		bi = S
		goto r
	}
	bh = c8
	goto aQ
aR:
	fS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = bh + fS - fT
	goto aS
ax:
	df = 0
	goto ay
aA:
	Fn15843(m, w, W, 8987630, 309)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ao = p
	U = J
	v = K
	ap = L
	goto i
}
func Fn20045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn20055(m, d, l2, l3)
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
	aC = 8837081
K:
	if l3 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	Fn19917(m, l0, 8571256, e)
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
	aH = Fn20054(m, d, aG, aF, aG)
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
	aJ = Fn20054(m, d, J-2, aF, 0)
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
	aU = 25702500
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
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[82]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[82]))))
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
	k = W + 23762144
	l = 9004834
e:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	i = l
	j = bI
c:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[82]))))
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
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[83])))
	w = 0
an:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2+w+7))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+bL))))
	if ab == a2 {
		goto ao
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[82]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[82]))))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[84]))
	if b9 != 0 {
		goto av
	}
	cn = *(*int32)(unsafe.Add(a, _consts[85]))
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
	z = ai + 23762144
	A = 8643454
m:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	r = A
	s = bT
g:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[82]))))
	if s != bV {
		goto b
	}
aH:
	B = 0
aI:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[86]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+B))))
	if aj == a5 {
		goto aJ
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[82]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[82]))))
	if bW == bX {
		goto u
	}
	C = 0
aK:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[87]))))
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
	i = 9004828
	j = h
	goto c
Z:
	k = v + 23762144
	l = 9004828
	goto e
aa:
	i = 9004829
	j = h
	goto c
ab:
	k = R + 23762144
	l = 9004829
	goto e
ac:
	i = 9004830
	j = h
	goto c
ad:
	k = S + 23762144
	l = 9004830
	goto e
ae:
	i = 9004831
	j = h
	goto c
af:
	k = T + 23762144
	l = 9004831
	goto e
ag:
	i = 9004832
	j = h
	goto c
ah:
	k = U + 23762144
	l = 9004832
	goto e
ai:
	i = 9004833
	j = h
	goto c
aj:
	k = V + 23762144
	l = 9004833
	goto e
ak:
	i = 9004834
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
	bQ = Fn20079(m, d, l2, 23767136, aa+23767248, 0)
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
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[88]))))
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
	r = 8643451
	s = q
	goto g
aB:
	z = a4 + 23762144
	A = 8643451
	goto m
aC:
	r = 8643452
	s = q
	goto g
aD:
	z = ag + 23762144
	A = 8643452
	goto m
aE:
	r = 8643453
	s = q
	goto g
aF:
	z = ah + 23762144
	A = 8643453
	goto m
aG:
	r = 8643454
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
	b4 = Fn20079(m, d, F, 25510992, a9, a9)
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
	F = 8744480
	goto h
aT:
	D = 0
aU:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[89]))))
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
	F = 8849969
	goto h
aL:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[82]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[82]))))
	if bY == bZ {
		goto aN
	}
	goto aT
aY:
	E = 0
aZ:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[90]))))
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
	F = 8744490
	goto h
aV:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[82]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[82]))))
	if b0 == b1 {
		goto aX
	}
	goto aY
a1:
	F = 8849979
	goto h
a0:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[82]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[82]))))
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
	b7 = Fn19876(m, b, 80)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ar = b7
	goto aw
av:
	ca = *(*int32)(unsafe.Add(a, _consts[91]))
	bc = m.T0[ca].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(cc) <= 79 {
		goto a3
	}
a4:
	bi = *(*int64)(unsafe.Add(a, _consts[93]))
	if bi <= 0 {
		goto n
	}
	bj = base.I64_extend_i32_s(bc)
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	if bi-bj <= bk {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
n:
	cd = *(*int32)(unsafe.Add(a, _consts[85]))
	G = m.T0[cd].(func(*base.Module, int32) int32)(m, bc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[96]))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[94]))
	ap = cg + ci
	*(*int32)(unsafe.Add(a, _consts[94])) = ap
	cj = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(cj) < uint32(ap) {
		goto a6
	}
a7:
	ck = 25702052
	cl = *(*int32)(unsafe.Add(a, _consts[98]))
	aq = cl + 1
	*(*int32)(unsafe.Add(a, _consts[98])) = aq
	cm = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(aq) <= uint32(cm) {
		c = G
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = aq
	c = G
	goto r
a3:
	*(*int32)(unsafe.Add(a, _consts[92])) = 80
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[95])) = 1
	bl = *(*int64)(unsafe.Add(a, _consts[100]))
	if bl == 0 {
		goto n
	}
	if bk < bl-bj {
		goto n
	}
	goto b
a6:
	*(*int32)(unsafe.Add(a, _consts[97])) = ap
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
	cQ = Fn27955(m, o)
	a = m.M
	av = cQ + au
	aw = Fn19876(m, b, base.I64_extend_i32_u(av))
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
	Fn20056(m, l0, c, aw)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ax = 0
	Fn20056(m, l0, c, ax)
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
	cU = Fn27955(m, ay)
	a = m.M
	az = cU + 1
	aA = Fn19876(m, b, base.I64_extend_i32_u(az))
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
	Fn20056(m, l0, c, aB)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX + 1
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	be = Fn20057(m, b, c, g, cY, e+44)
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
	Fn19917(m, l0, 8580213, e+32)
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
	Fn19853(m, b, p)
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
	cq = Fn27955(m, as)
	a = m.M
	at = cq + 1
	bm = base.I64_extend_i32_u(at)
	if b != 0 {
		goto bi
	}
	ct = Fn19863(m, bm)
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
	cr = Fn19876(m, b, bm)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	o = cr
	goto bj
s:
	cC = *(*int32)(unsafe.Add(a, _consts[84]))
	if cC != 0 {
		goto bk
	}
bl:
	cK = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn19856(m, b, c)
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
	cD = *(*int32)(unsafe.Add(a, _consts[96]))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 25702016
	cH = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cH - cE
	cI = 25702052
	cJ = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = cJ - 1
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
	da = *(*int32)(unsafe.Add(a, _consts[84]))
	if da != 0 {
		goto bn
	}
bo:
	di = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn19856(m, b, f)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto i
bn:
	db = *(*int32)(unsafe.Add(a, _consts[96]))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = 25702016
	df = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = df - dc
	dg = 25702052
	dh = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = dh - 1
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
	aC = 8425348
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	Fn19917(m, l0, 8562239, e+16)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, bk, bl, bm, bn, N, bo, aH, aR, bp, bq, as, aI, aJ, br, aK int64
	var aS, bs, bt, bu, bv, bw int64
	var eL, b, K, aT, bx, eM, eN, eO, eP, eQ, aU, eR, by, aV, aW, eS int32
	var eT, bz, eU, bA, v, O, bB, at, e, bC, bD, bE, bF, eV, bG, bH int32
	var eW, eX, bI, bJ, eY, eZ, e0, e1, bK, bL, e2, bM, e3, bN, e4, bO int32
	var e5, bP, e6, e7, e8, e9, Y, Z, fa, bQ, bR, w, fb, bS, aX, bT int32
	var bU, fc, fd, fe, ff, fg, fh, fi, fj, aa, au, fk, bV, ab, bW, aY int32
	var fl, bX, P, aZ, bY, bZ, fm, b0, fn, b1, b2, x, aL, aM, aN, y int32
	var Q, b3, av, f, b4, b5, b6, b7, fo, b8, b9, fp, fq, ca, cb, fr int32
	var fs, ft, fu, cc, cd, fv, ce, fw, cf, fx, cg, fy, ch, fz, fA, fB int32
	var fC, ac, ad, fD, ci, cj, z, aO, fE, aw, o, L, fF, a0, A, R int32
	var ck, ax, g, cl, cm, cn, co, fG, cp, cq, fH, fI, cr, cs, fJ, fK int32
	var fL, fM, ct, cu, fN, cv, fO, cw, fP, cx, fQ, cy, fR, fS, fT, fU int32
	var ae, af, fV, cz, cA, p, a1, cB, d, cC, cD, a2, a3, a4, cE, cF int32
	var cG, a5, cH, a6, fW, fX, B, S, cI, ay, h, cJ, cK, cL, cM, fY int32
	var cN, cO, fZ, f0, cP, cQ, f1, f2, f3, f4, cR, cS, f5, cT, f6, cU int32
	var f7, cV, f8, cW, f9, ga, gb, gc, ag, ah, gd, cX, cY, q, ge, a7 int32
	var az, cZ, gf, gg, c0, gh, gi, gj, gk, c1, gl, aP, c2, gm, gn, gp int32
	var c3, gq, gr, gs, gt, gu, c4, gv, c5, gw, gx, gy, gz, gA, gB, gC int32
	var gD, C, T, c6, aA, i, c7, c8, c9, da, gE, db, dc, gF, gG, dd int32
	var de, gH, gI, gJ, gK, df, dg, gL, dh, gM, di, gN, dj, gO, dk, gP int32
	var gQ, gR, gS, ai, aj, gT, dl, dm, D, a8, dn, a9, do, ba, bb, E int32
	var U, dp, aB, j, dq, dr, ds, dt, gU, du, dv, gV, gW, dw, dx, gX int32
	var gY, gZ, g0, dy, dz, g1, dA, g2, dB, g3, dC, g4, dD, g5, g6, g7 int32
	var g8, ak, al, g9, dE, dF, r, bc, ha, dG, dH, I, dI, F, V, dJ int32
	var aC, k, dK, dL, dM, dN, hb, dO, dP, hc, hd, dQ, dR, he, hf, hg int32
	var hh, dS, dT, hi, dU, hj, dV, hk, dW, hl, dX, hm, hn, ho, hp, am int32
	var an, hq, dY, dZ, s, hr, d0, d1, d2, d3, bd, d4, d5, be, d6, d7 int32
	var bf, aD, hs, bg, J, G, W, d8, aE, l, d9, ea, eb, ec, ht, ed int32
	var ee, hu, hv, ef, eg, hw, hx, hy, hz, eh, ei, hA, ej, hB, ek, hC int32
	var el, hD, em, hE, hF, hG, hH, ao, ap, hI, en, eo, t, hJ, aQ, ep int32
	var hK, eq, er, hL, hM, hN, hO, bh, hP, bi, hQ, hR, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, H, X, es, aF, n, et, eu, ev, ew, h0, ex, ey int32
	var h1, h2, ez, eA, h3, h4, h5, h6, eB, eC, h7, eD, h8, eE, h9, eF int32
	var ia, eG, ib, ic, id, ie, aq, ar, ig, eH, eI, u, ih, ii, eJ, eK int32
	var ij, ik, il, im, bj, in, c int32
	aG = 0
	eL = m.G0
	b = eL - 128
	m.G0 = b
	K = -5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aT != 91 {
		goto G
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC+l1))))
	if gD&15 != 11 {
		goto H
	}
	C = b + 124
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) <= uint32(l1) {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aA + l1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c8 = int32(uint32(c7) >> 4)
	if uint32(c7) <= 191 {
		ai = c8
		aj = 1
		goto m
	}
	switch c8 - 12 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	df = l1 + 8
	if uint32(T) <= uint32(df) {
		goto M
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if gL != 0 {
		goto N
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if gM != 0 {
		goto O
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if gN != 0 {
		goto P
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if gO != 0 {
		goto Q
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(df+aA))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	ai = gP | (gQ<<16 | gR<<24 | gS<<8)
	aj = 9
m:
	bo = base.I64_extend_i32_u(aj) + (base.I64_extend_i32_u(ai) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(T)) < uint64(bo) {
		goto R
	}
S:
	dl = ai
	dm = aj
T:
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	D = dm
c:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 246 <= uint32((a8-58)&255) {
		goto U
	}
	if a8&255 != 35 {
		c = K
		goto a
	}
	E = b + 68
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) <= uint32(l1) {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = aB + l1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	dr = int32(uint32(dq) >> 4)
	if uint32(dq) <= 191 {
		ak = dr
		al = 1
		goto n
	}
	switch dr - 12 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	dy = l1 + 8
	if uint32(U) <= uint32(dy) {
		goto Z
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if g1 != 0 {
		goto aa
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if g2 != 0 {
		goto ab
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if g3 != 0 {
		goto ac
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if g4 != 0 {
		goto ad
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dy+aB))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	ak = g5 | (g6<<16 | g7<<24 | g8<<8)
	al = 9
n:
	bp = base.I64_extend_i32_u(al) + (base.I64_extend_i32_u(ak) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(U)) < uint64(bp) {
		goto ae
	}
af:
	dE = ak
	dF = al
ag:
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	r = dF
d:
	if r == 0 {
		as = aG
		goto z
	}
	bc = l1 + r
	ha = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dG = bc + ha
	if uint32(dG) <= uint32(bc) {
		as = aG
		goto z
	}
	dH = 0
	I = bc
ah:
	dI = dH + 1
	F = b + 68
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) <= uint32(I) {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aC + I
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	dL = int32(uint32(dK) >> 4)
	if uint32(dK) <= 191 {
		am = dL
		an = 1
		goto o
	}
	switch dL - 12 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	dS = I + 8
	if uint32(V) <= uint32(dS) {
		goto am
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if hi != 0 {
		goto an
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if hj != 0 {
		goto ao
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if hk != 0 {
		goto ap
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if hl != 0 {
		goto aq
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dS+aC))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	am = hm | (hn<<16 | ho<<24 | hp<<8)
	an = 9
o:
	bq = base.I64_extend_i32_u(an) + (base.I64_extend_i32_u(am) + base.I64_extend_i32_u(I))
	if uint64(base.I64_extend_i32_u(V)) < uint64(bq) {
		goto ar
	}
as:
	dY = am
	dZ = an
at:
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	s = dZ
e:
	if s == 0 {
		goto au
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d0 = hr + (I + s)
	if uint32(d0) < uint32(dG) {
		dH = dI
		I = d0
		goto ah
	}
au:
	as = base.I64_extend_i32_u(dI)
z:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if d1 == 45 {
		goto av
	}
	d6 = d1
	d7 = 2
	br = as
aw:
	if d6&255 != 93 {
		c = K
		goto a
	}
	bf = d7
	aK = br
ax:
	aD = l1 + D
	hs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bg = aD + hs
	if uint32(bg) <= uint32(aD) {
		bh = aD
		bv = aK
		goto A
	}
	if aK != 0 {
		goto ay
	}
	ep = aD
az:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eq = hK + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(eq)
	if 999 < uint32(eq&65535) {
		goto aA
	}
	er = Fn20376(m, l0, ep, l2+bf+1, 0)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto b
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	hN = hM - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(hN)
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hO != 0 {
		bj = er
		goto w
	}
	c = er
a:
	m.G0 = b + 128
	return c
w:
	Fn20393(m, l0, l1)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto b
	}
	c = bj
	goto a
B:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	if 12 < uint32(hZ&15) {
		c = L
		goto a
	}
	H = b + 124
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) <= uint32(d) {
		goto aB
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = aF + d
	et = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	eu = int32(uint32(et) >> 4)
	if uint32(et) <= 191 {
		aq = eu
		ar = 1
		goto p
	}
	switch eu - 12 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
	}
	eB = d + 8
	if uint32(X) <= uint32(eB) {
		goto aF
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if h7 != 0 {
		goto aG
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if h8 != 0 {
		goto aH
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	if h9 != 0 {
		goto aI
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if ia != 0 {
		goto aJ
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(eB+aF))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	aq = ib | (ic<<16 | id<<24 | ie<<8)
	ar = 9
p:
	bw = base.I64_extend_i32_u(ar) + (base.I64_extend_i32_u(aq) + base.I64_extend_i32_u(d))
	if uint64(base.I64_extend_i32_u(X)) < uint64(bw) {
		goto aK
	}
aL:
	eH = aq
	eI = ar
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = eH
	u = eI
f:
	if u == 0 {
		c = L
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(aw) < uint32(ih+(u+d)) {
		c = L
		goto a
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eJ = ii + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(eJ)
	if 999 < uint32(eJ&65535) {
		goto aN
	}
	eK = Fn20376(m, l0, d, aa+aM, o)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto b
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	il = ik - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(il)
	im = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if im == 0 {
		c = eK
		goto a
	}
	bj = eK
	goto w
G:
	if aT != 46 {
		goto aO
	}
	aa = l2 + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(au+l1))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if bV != 34 {
		goto aP
	}
	bX = l2 + 2
	P = 1
aQ:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P+aa))))
	if aZ != 92 {
		goto aR
	}
	b0 = P + 1
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b0))))
	if fn != 0 {
		goto aS
	}
	b1 = P
aT:
	b2 = b1
aU:
	P = b2 + 1
	goto aQ
aO:
	if aT != 0 {
		c = K
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if bx == 0 {
		goto l
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if eM != 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eN == 0 {
		goto aV
	}
	bA = bx
aW:
	v = b + 124
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) <= uint32(l1) {
		goto aX
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = at + l1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bD = int32(uint32(bC) >> 4)
	if uint32(bC) <= 191 {
		Y = bD
		Z = 1
		goto q
	}
	switch bD - 12 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	bK = l1 + 8
	if uint32(O) <= uint32(bK) {
		goto a1
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if e2 != 0 {
		goto a2
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if e3 != 0 {
		goto a3
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if e4 != 0 {
		goto a4
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if e5 != 0 {
		goto a5
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bK+at))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	Y = e6 | (e7<<16 | e8<<24 | e9<<8)
	Z = 9
q:
	bk = base.I64_extend_i32_u(Z) + (base.I64_extend_i32_u(Y) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(O)) < uint64(bk) {
		goto a6
	}
a7:
	bQ = Y
	bR = Z
a8:
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	w = bR
g:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bS = w + fb
	switch bA&255 - 1 {
	case 0:
		goto a9
	default:
	case 2:
		goto l
	case 4:
		goto ba
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20388(m, l0, l1, bS, fh, fi)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	c = l1
	goto a
aV:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = 100
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = eO + eR
	if uint32(by) <= uint32(aU) {
		goto bb
	}
	aV = by + aU
bc:
	aW = Fn19876(m, eQ, base.I64_extend_i32_u(aV))
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if aW == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bz != 0 {
		goto be
	}
bf:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	bA = eU
	goto aW
bb:
	aV = aU
	goto bc
b:
	return 0
bd:
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(eT)
	goto l
be:
	base.MemoryCopy(m, aW, eP, bz)
	goto bf
aX:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	w = bB
	goto g
a0:
	bI = l1 + 4
	if uint32(O) <= uint32(bI) {
		goto bg
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bI+at))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	Y = eY | (eZ<<16 | e0<<24 | e1<<8)
	Z = 5
	goto q
aZ:
	bG = l1 + 2
	if uint32(O) <= uint32(bG) {
		goto bh
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bG+at))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Y = eW | eX<<8
	Z = 3
	goto q
aY:
	bE = l1 + 1
	if !(uint32(O) <= uint32(bE)) {
		eV = int32(*(*uint8)(unsafe.Add(a, uint32(bE+at))))
		Y = eV
		Z = 2
		goto q
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	w = bF
	goto g
bh:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	w = bH
	goto g
bg:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	w = bJ
	goto g
a1:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	w = bL
	goto g
a2:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	w = bM
	goto g
a3:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	w = bN
	goto g
a4:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	w = bO
	goto g
a5:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	w = bP
	goto g
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(O-fa)) < uint64(bk) {
		bQ = 0
		bR = 0
		goto a8
	}
	goto a7
ba:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l2-1))))
	if fd != 93 {
		goto bi
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20388(m, l0, l1, 0, fe, ff)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	goto l
a9:
	if l3 != 0 {
		goto bj
	}
	aX = l1
bk:
	if l3 != 0 {
		goto bl
	}
	bT = 0
bm:
	bU = 0
	Fn20388(m, l0, aX, bS+bT, bU, bU)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	c = aX
	goto a
bj:
	aX = l3
	goto bk
bl:
	bT = l1 - l3
	goto bm
bi:
	c = -3
	goto a
C:
	if fk&15 != 12 {
		c = -2
		goto a
	}
	y = b + 124
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) <= uint32(l1) {
		goto bn
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = av + l1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b5 = int32(uint32(b4) >> 4)
	if uint32(b4) <= 191 {
		ac = b5
		ad = 1
		goto r
	}
	switch b5 - 12 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	}
	cc = l1 + 8
	if uint32(Q) <= uint32(cc) {
		goto br
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if fv != 0 {
		goto bs
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if fw != 0 {
		goto bt
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if fx != 0 {
		goto bu
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if fy != 0 {
		goto bv
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cc+av))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	ac = fz | (fA<<16 | fB<<24 | fC<<8)
	ad = 9
r:
	bl = base.I64_extend_i32_u(ad) + (base.I64_extend_i32_u(ac) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(Q)) < uint64(bl) {
		goto bw
	}
bx:
	ci = ac
	cj = ad
by:
	*(*int32)(unsafe.Add(a, uint32(y))) = ci
	z = cj
h:
	aO = z + l1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aw = aO + fE
	if uint32(aO) < uint32(aw) {
		goto bz
	}
	az = aO
bA:
	if uint32(aw) < uint32(az) {
		goto bB
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if uint32(cZ) < 3 {
		c = -2
		goto a
	}
	if cZ == 5 {
		goto bC
	}
bD:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gg
	if aN != 0 {
		goto bE
	}
	c0 = 9
bF:
	Fn20390(m, b+8, c0, base.I64_extend_i32_u(x), 0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto b
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	gk = gi | gj
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(gk)
	c1 = Fn20391(m, l0, b+68, aa+aM)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto b
	}
	if 4294967290 < uint32(c1) {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c2 = aP + x
	gm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gn = Fn20392(m, l0, c2+gm)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	if gn == 0 {
		goto s
	}
	c3 = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn20388(m, l0, az, c3, c3, gq+c2)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if gs != 0 {
		goto s
	}
	if aP != 0 {
		goto bG
	}
bH:
	c4 = az + aP
	if x != 0 {
		goto bI
	}
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c5 != 0 {
		goto bK
	}
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if gy == 0 {
		goto s
	}
	Fn20393(m, l0, l1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto b
	}
s:
	Fn20375(m, b+68)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	Fn20375(m, b+8)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	c = c1
	goto a
x:
	if ab == 0 {
		c = K
		goto a
	}
	x = ab
	aL = aa
	aM = ab
	aN = 1
	goto C
aP:
	ab = 0
	bW = bV
bM:
	aY = bW & 255
	if aY == 0 {
		goto x
	}
	if aY == 46 {
		goto x
	}
	if aY == 91 {
		goto x
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(l2+2)))))
	ab = ab + 1
	bW = fl
	goto bM
aR:
	if aZ == 0 {
		c = K
		goto a
	}
	if aZ != 34 {
		b2 = P
		goto aU
	}
	bY = 1
	bZ = P - bY
	fm = Fn27941(m, bX, 92, bZ)
	a = m.M
	x = bZ
	aL = bX
	aM = P + bY
	aN = base.B2i32(fm == 0)
	goto C
aS:
	b1 = b0
	goto aT
bn:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	z = b3
	goto h
bq:
	ca = l1 + 4
	if uint32(Q) <= uint32(ca) {
		goto bN
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ca+av))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	ac = fr | (fs<<16 | ft<<24 | fu<<8)
	ad = 5
	goto r
bp:
	b8 = l1 + 2
	if uint32(Q) <= uint32(b8) {
		goto bO
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b8+av))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	ac = fp | fq<<8
	ad = 3
	goto r
bo:
	b6 = l1 + 1
	if !(uint32(Q) <= uint32(b6)) {
		fo = int32(*(*uint8)(unsafe.Add(a, uint32(b6+av))))
		ac = fo
		ad = 2
		goto r
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	z = b7
	goto h
bO:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	z = b9
	goto h
bN:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	z = cb
	goto h
br:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	z = cd
	goto h
bs:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	z = ce
	goto h
bt:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	z = cf
	goto h
bu:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	z = cg
	goto h
bv:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	z = ch
	goto h
bw:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-fD)) < uint64(bl) {
		ci = 0
		cj = 0
		goto by
	}
	goto bx
bz:
	o = aO
bP:
	L = -1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(o+au))))
	a0 = fF & 15
	if uint32(a0-11) < 4294967292 {
		c = L
		goto a
	}
	A = b + 124
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) <= uint32(o) {
		goto bQ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ax + o
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cm = int32(uint32(cl) >> 4)
	if uint32(cl) <= 191 {
		ae = cm
		af = 1
		goto t
	}
	switch cm - 12 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
	ct = o + 8
	if uint32(R) <= uint32(ct) {
		goto bU
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if fN != 0 {
		goto bV
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if fO != 0 {
		goto bW
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if fP != 0 {
		goto bX
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if fQ != 0 {
		goto bY
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ct+ax))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	ae = fR | (fS<<16 | fT<<24 | fU<<8)
	af = 9
t:
	bm = base.I64_extend_i32_u(af) + (base.I64_extend_i32_u(ae) + base.I64_extend_i32_u(o))
	if uint64(base.I64_extend_i32_u(R)) < uint64(bm) {
		goto bZ
	}
b0:
	cz = ae
	cA = af
b1:
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	p = cA
i:
	if p == 0 {
		c = L
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cB = o + p
	d = a1 + cB
	if uint32(aw) <= uint32(d) {
		c = L
		goto a
	}
	cC = base.B2i32(a0 == 7) | base.B2i32(a0 == 10)
	cD = au + cB
	if aN == 0 {
		goto D
	}
	if cC == 0 {
		goto D
	}
	if x != a1 {
		goto y
	}
	a2 = 0
	if x == a2 {
		a6 = a2
		goto E
	}
	a3 = aL
	a4 = cD
	cE = x
b2:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cF == cG {
		goto b3
	}
	a6 = cF - cG
E:
	if a6 != 0 {
		goto y
	}
	goto B
b4:
	az = a7
	goto bA
bQ:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	p = ck
	goto i
bT:
	cr = o + 4
	if uint32(R) <= uint32(cr) {
		goto b5
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cr+ax))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	ae = fJ | (fK<<16 | fL<<24 | fM<<8)
	af = 5
	goto t
bS:
	cp = o + 2
	if uint32(R) <= uint32(cp) {
		goto b6
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cp+ax))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	ae = fH | fI<<8
	af = 3
	goto t
bR:
	cn = o + 1
	if !(uint32(R) <= uint32(cn)) {
		fG = int32(*(*uint8)(unsafe.Add(a, uint32(cn+ax))))
		ae = fG
		af = 2
		goto t
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	p = co
	goto i
b6:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	p = cq
	goto i
b5:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	p = cs
	goto i
bU:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	p = cu
	goto i
bV:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	p = cv
	goto i
bW:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	p = cw
	goto i
bX:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	p = cx
	goto i
bY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	p = cy
	goto i
bZ:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(R-fV)) < uint64(bm) {
		cz = 0
		cA = 0
		goto b1
	}
	goto b0
y:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	if 12 < uint32(fX&15) {
		c = L
		goto a
	}
	B = b + 124
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) <= uint32(d) {
		goto b7
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ay + d
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cK = int32(uint32(cJ) >> 4)
	if uint32(cJ) <= 191 {
		ag = cK
		ah = 1
		goto u
	}
	switch cK - 12 {
	case 0:
		goto b8
	case 1:
		goto b9
	case 2:
		goto ca
	default:
	}
	cR = d + 8
	if uint32(S) <= uint32(cR) {
		goto cb
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if f5 != 0 {
		goto cc
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if f6 != 0 {
		goto cd
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if f7 != 0 {
		goto ce
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if f8 != 0 {
		goto cf
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+ay))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	ag = f9 | (ga<<16 | gb<<24 | gc<<8)
	ah = 9
u:
	bn = base.I64_extend_i32_u(ah) + (base.I64_extend_i32_u(ag) + base.I64_extend_i32_u(d))
	if uint64(base.I64_extend_i32_u(S)) < uint64(bn) {
		goto cg
	}
ch:
	cX = ag
	cY = ah
ci:
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	q = cY
j:
	if q == 0 {
		c = L
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = ge + (q + d)
	if uint32(a7) < uint32(aw) {
		o = a7
		goto bP
	}
	goto b4
D:
	fW = Fn20389(m, aL, x, aN, cD, a1, cC)
	a = m.M
	if fW != 0 {
		goto B
	}
	goto y
b3:
	a5 = 1
	cH = cE - a5
	if cH != 0 {
		a3 = a3 + a5
		a4 = a4 + a5
		cE = cH
		goto b2
	}
	a6 = a2
	goto E
b7:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	q = cI
	goto j
ca:
	cP = d + 4
	if uint32(S) <= uint32(cP) {
		goto cj
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP+ay))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	ag = f1 | (f2<<16 | f3<<24 | f4<<8)
	ah = 5
	goto u
b9:
	cN = d + 2
	if uint32(S) <= uint32(cN) {
		goto ck
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cN+ay))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	ag = fZ | f0<<8
	ah = 3
	goto u
b8:
	cL = d + 1
	if !(uint32(S) <= uint32(cL)) {
		fY = int32(*(*uint8)(unsafe.Add(a, uint32(cL+ay))))
		ag = fY
		ah = 2
		goto u
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	q = cM
	goto j
ck:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cO
	q = cO
	goto j
cj:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	q = cQ
	goto j
cb:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	q = cS
	goto j
cc:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	q = cT
	goto j
cd:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	q = cU
	goto j
ce:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cV
	q = cV
	goto j
cf:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	q = cW
	goto j
cg:
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(S-gd)) < uint64(bn) {
		cX = 0
		cY = 0
		goto ci
	}
	goto ch
bB:
	c = -1
	goto a
bC:
	gf = Fn20077(m, 9006110, aa+aM, 23762496, 91)
	a = m.M
	if gf != 0 {
		c = -3
		goto a
	}
	goto bD
bE:
	c0 = 10
	goto bF
bG:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, gt+az, gu, aP)
	goto bH
bI:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, gv+c4, aL, x)
	goto bJ
bK:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	base.MemoryCopy(m, gw+c4+x, gx, c5)
	goto bL
H:
	c = -2
	goto a
I:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	D = c6
	goto c
L:
	dd = l1 + 4
	if uint32(T) <= uint32(dd) {
		goto cl
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dd+aA))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	ai = gH | (gI<<16 | gJ<<24 | gK<<8)
	aj = 5
	goto m
K:
	db = l1 + 2
	if uint32(T) <= uint32(db) {
		goto cm
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(db+aA))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	ai = gF | gG<<8
	aj = 3
	goto m
J:
	c9 = l1 + 1
	if !(uint32(T) <= uint32(c9)) {
		gE = int32(*(*uint8)(unsafe.Add(a, uint32(c9+aA))))
		ai = gE
		aj = 2
		goto m
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	D = da
	goto c
cm:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dc
	D = dc
	goto c
cl:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = de
	D = de
	goto c
M:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	D = dg
	goto c
N:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dh
	D = dh
	goto c
O:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = di
	D = di
	goto c
P:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dj
	D = dj
	goto c
Q:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	D = dk
	goto c
R:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(T-gT)) < uint64(bo) {
		dl = 0
		dm = 0
		goto T
	}
	goto S
U:
	dn = a8
	a9 = 1
	aH = aG
cn:
	if uint64(aH) < 4294967295 {
		goto co
	}
	aR = aH
cp:
	do = 1
	ba = a9 + do
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2+a9+do))))
	if 245 < uint32((bb-58)&255) {
		dn = bb
		a9 = ba
		aH = aR
		goto cn
	}
	if uint32(ba) < 2 {
		c = K
		goto a
	}
	if bb&255 == 93 {
		bf = ba
		aK = aR
		goto ax
	}
	c = K
	goto a
co:
	aR = aH*10 + base.I64_extend_i32_u(dn)&255 - 48
	goto cp
V:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dp
	r = dp
	goto d
Y:
	dw = l1 + 4
	if uint32(U) <= uint32(dw) {
		goto cq
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dw+aB))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	ak = gX | (gY<<16 | gZ<<24 | g0<<8)
	al = 5
	goto n
X:
	du = l1 + 2
	if uint32(U) <= uint32(du) {
		goto cr
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(du+aB))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ak = gV | gW<<8
	al = 3
	goto n
W:
	ds = l1 + 1
	if !(uint32(U) <= uint32(ds)) {
		gU = int32(*(*uint8)(unsafe.Add(a, uint32(ds+aB))))
		ak = gU
		al = 2
		goto n
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	r = dt
	goto d
cr:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	r = dv
	goto d
cq:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	r = dx
	goto d
Z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dz
	r = dz
	goto d
aa:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	r = dA
	goto d
ab:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dB
	r = dB
	goto d
ac:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	r = dC
	goto d
ad:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	r = dD
	goto d
ae:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(U-g9)) < uint64(bp) {
		dE = 0
		dF = 0
		goto ag
	}
	goto af
ai:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dJ
	s = dJ
	goto e
al:
	dQ = I + 4
	if uint32(V) <= uint32(dQ) {
		goto cs
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aC))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	am = he | (hf<<16 | hg<<24 | hh<<8)
	an = 5
	goto o
ak:
	dO = I + 2
	if uint32(V) <= uint32(dO) {
		goto ct
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dO+aC))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	am = hc | hd<<8
	an = 3
	goto o
aj:
	dM = I + 1
	if !(uint32(V) <= uint32(dM)) {
		hb = int32(*(*uint8)(unsafe.Add(a, uint32(dM+aC))))
		am = hb
		an = 2
		goto o
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dN
	s = dN
	goto e
ct:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	s = dP
	goto e
cs:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	s = dR
	goto e
am:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	s = dT
	goto e
an:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	s = dU
	goto e
ao:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dV
	s = dV
	goto e
ap:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	s = dW
	goto e
aq:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	s = dX
	goto e
ar:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(V-hq)) < uint64(bq) {
		dY = 0
		dZ = 0
		goto at
	}
	goto as
av:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if uint32((d2-58)&255) < 246 {
		c = K
		goto a
	}
	d3 = d2
	bd = 3
	aI = aG
cu:
	if uint64(aI) < 4294967295 {
		goto cv
	}
	aJ = aI
cw:
	d4 = 1
	d5 = bd + d4
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bd+d4))))
	if 245 < uint32((be-58)&255) {
		d3 = be
		bd = d5
		aI = aJ
		goto cu
	}
	if uint64(as) < uint64(aJ) {
		goto cx
	}
	d6 = be
	d7 = d5
	br = as - aJ
	goto aw
cv:
	aJ = aI*10 + base.I64_extend_i32_u(d3)&255 - 48
	goto cw
cx:
	c = -2
	goto a
A:
	if uint32(bg) < uint32(bh) {
		goto cy
	}
	if bv != 0 {
		goto cz
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if uint32(hP) < 3 {
		c = -2
		goto a
	}
	bi = Fn20391(m, l0, b+68, l2+bf+1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto b
	}
	if 4294967290 < uint32(bi) {
		goto F
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hS = Fn20392(m, l0, hR)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto b
	}
	if hS == 0 {
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn20388(m, l0, bh, 0, hU, hV)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto b
	}
F:
	Fn20375(m, b+68)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hY == 0 {
		c = bi
		goto a
	}
	bj = bi
	goto w
ay:
	J = aD
	aS = 1 - aK
cA:
	G = b + 124
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) <= uint32(J) {
		goto cB
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = aE + J
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ea = int32(uint32(d9) >> 4)
	if uint32(d9) <= 191 {
		ao = ea
		ap = 1
		goto v
	}
	switch ea - 12 {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2:
		goto cE
	default:
	}
	eh = J + 8
	if uint32(W) <= uint32(eh) {
		goto cF
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if hA != 0 {
		goto cG
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if hB != 0 {
		goto cH
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if hC != 0 {
		goto cI
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if hD != 0 {
		goto cJ
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(eh+aE))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	ao = hE | (hF<<16 | hG<<24 | hH<<8)
	ap = 9
v:
	bs = base.I64_extend_i32_u(ap) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(J))
	if uint64(base.I64_extend_i32_u(W)) < uint64(bs) {
		goto cK
	}
cL:
	en = ao
	eo = ap
cM:
	*(*int32)(unsafe.Add(a, uint32(G))) = en
	t = eo
k:
	if t == 0 {
		goto cN
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aQ = hJ + (J + t)
	if uint32(bg) <= uint32(aQ) {
		goto cO
	}
	bt = 1
	bu = aS + bt
	if bu != bt {
		J = aQ
		aS = bu
		goto cA
	}
	ep = aQ
	goto az
cB:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = d8
	t = d8
	goto k
cE:
	ef = J + 4
	if uint32(W) <= uint32(ef) {
		goto cP
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ef+aE))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ao = hw | (hx<<16 | hy<<24 | hz<<8)
	ap = 5
	goto v
cD:
	ed = J + 2
	if uint32(W) <= uint32(ed) {
		goto cQ
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ed+aE))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ao = hu | hv<<8
	ap = 3
	goto v
cC:
	eb = J + 1
	if !(uint32(W) <= uint32(eb)) {
		ht = int32(*(*uint8)(unsafe.Add(a, uint32(eb+aE))))
		ao = ht
		ap = 2
		goto v
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ec
	t = ec
	goto k
cQ:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ee
	t = ee
	goto k
cP:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = eg
	t = eg
	goto k
cF:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	t = ei
	goto k
cG:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	t = ej
	goto k
cH:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	t = ek
	goto k
cI:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	t = el
	goto k
cJ:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = em
	t = em
	goto k
cK:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(W-hI)) < uint64(bs) {
		en = 0
		eo = 0
		goto cM
	}
	goto cL
cN:
	c = -1
	goto a
cO:
	bh = aQ
	bv = 0 - aS
	goto A
aA:
	c = -4
	goto a
cy:
	c = -1
	goto a
cz:
	c = -2
	goto a
aB:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	u = es
	goto f
aE:
	ez = d + 4
	if uint32(X) <= uint32(ez) {
		goto cR
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ez+aF))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	aq = h3 | (h4<<16 | h5<<24 | h6<<8)
	ar = 5
	goto p
aD:
	ex = d + 2
	if uint32(X) <= uint32(ex) {
		goto cS
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(ex+aF))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	aq = h1 | h2<<8
	ar = 3
	goto p
aC:
	ev = d + 1
	if !(uint32(X) <= uint32(ev)) {
		h0 = int32(*(*uint8)(unsafe.Add(a, uint32(ev+aF))))
		aq = h0
		ar = 2
		goto p
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ew
	u = ew
	goto f
cS:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	u = ey
	goto f
cR:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eA
	u = eA
	goto f
aF:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	u = eC
	goto f
aG:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	u = eD
	goto f
aH:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	u = eE
	goto f
aI:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eF
	u = eF
	goto f
aJ:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eG
	u = eG
	goto f
aK:
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(X-ig)) < uint64(bw) {
		eH = 0
		eI = 0
		goto aM
	}
	goto aL
aN:
	c = -4
	goto a
}
func Fn20391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int64
	var g, h, i, j, c, k, l, n, o, p, d, e, q, r, s, t int32
	var u, v, w, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if h == 0 {
		goto a
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+39)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	d = p + c
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(k == 46) + 23769160
	if uint32(d&65535) <= 999 {
		goto b
	}
	f = -4
c:
	return f
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	return 0
b:
	e = 0
	q = Fn20376(m, l1, e, l2, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
		t = s - 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(t)
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
		w = u | v
		*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(w)
		f = q
		goto c
	}
	return 0
}
func Fn20755(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var S, cf, aI, i, j, b, cg, aJ, ch, T, r, c, aK, ci, aL, s int32
	var U, aM, aN, aO, V, W, aP, aQ, aR, cj, ck, X, cl, cm, cn, aS int32
	var Y, aT, Z, aa, co, aU, aV, ab, cp, cq, t, cr, cs, l, ct, d int32
	var cu, cv, cw, cx, cy, aW, cz, aX, cA, aY, aZ, u, cB, a0, a1, a2 int32
	var ac, cC, k, cD, cE, cF, cG, e, a3, v, ad, a4, ae, cH, cI, a5 int32
	var A, a6, w, B, a7, a8, C, a9, ba, D, bb, bc, bd, af, be, bf int32
	var cJ, bg, g, ag, bh, ah, cK, bi, bj, cL, cM, cN, bk, bl, bm, n int32
	var bn, bo, x, E, bp, ai, bq, F, aj, br, G, bs, ak, bt, bu, al int32
	var bv, bw, am, bx, an, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var ao, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, by, c9, da, db, H int32
	var h, I, bz, ap, bA, y, J, K, bB, bC, bD, dc, bE, dd, de, df int32
	var dg, dh, bF, di, aq, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, z int32
	var dt, du, dv, dw, dx, dy, dz, bG, dA, dB, dC, L, dD, dE, ar, bH int32
	var dF, bI, dG, as, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, o, bJ int32
	var bK, dR, at, bL, dS, bM, dT, dU, dV, bN, dW, au, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, N, eb, ec, ed, bO, ee int32
	var ef, eg, eh, bP, bQ, bR, av, bS, bT, bU, bV, aw, ei, O, bW, bX int32
	var bY, ax, bZ, b0, b1, b2, ay, ej, b3, ek, el, b4, em, b5, az, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, b6, ey, f int32
	var b7, b8, ez, eA, p, aA, b9, P, aB, ca, aC, cb, aD, q, aE, cc int64
	var Q, aF, cd, aG, ce, aH int64
	var R float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cH, cL, cS, cU, c3, c5, dn, dp, dL, dN, d1, d3, er, et
	S = 0
	cf = m.G0
	aI = 48
	i = cf - aI
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = S
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = l1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if S < j {
		goto r
	}
s:
	Y = ch + cg*aI
	aT = j << 3
	if aT != 0 {
		goto t
	}
u:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(l4)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(l4)+48)) = 25
	*(*int64)(unsafe.Add(a, uint32(l4)+40)) = 6083591989465947950
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	co = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aU = co + 52
	aV = aU
v:
	ab = *(*int32)(unsafe.Add(a, uint32(aV)))
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cp != aa {
		aV = ab + 24
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = cq + 1
	t = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	l = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, t, l4)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cu - 1
	switch l {
	case 0, 19:
		goto c
	default:
	case 7:
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a1 != 0 {
		k = a1
		goto d
	}
	switch l - 100 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if l == 516 {
		k = 9086583
		goto d
	}
	a2 = 8589549
	ac = l & 255
	if 28 < uint32(ac) {
		k = a2
		goto d
	}
	if int32(1)<<(uint(ac)%32)&21037060 != 0 {
		k = a2
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[102])))
	k = cC
d:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = k
	Fn19917(m, c, 8580213, i+32)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
c:
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+17)))
	if cF == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if e <= 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if a3 != 0 {
		goto z
	}
	v = c
A:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if ad&1 == 0 {
		goto B
	}
	ae = ad
C:
	if e == 1 {
		goto g
	}
	if ae&2 == 0 {
		goto D
	}
E:
	if e == 2 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if a5 != 0 {
		goto F
	}
	A = c
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	if e != 3 {
		goto H
	}
	af = a6
	be = 2
I:
	bf = int32(1) << (uint(be) % 32)
	if bf&af != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A)+92)) = int32(int64(bf) | int64(af))
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cJ == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bg != 0 {
		goto J
	}
	g = c
K:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if ag&1 == 0 {
		goto L
	}
	ah = ag
M:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+88))
	bi = 1
	bj = cK | bi
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = bj
	if e == bi {
		goto f
	}
	if ah&2 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = ah | 2
	cL = Fn19935(m, g)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+88))
	bk = cN
O:
	bl = 2
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = bk | bl
	if e == bl {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bm != 0 {
		goto P
	}
	n = c
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+88))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if e != 3 {
		goto R
	}
	al = bo
	bv = 2
	bw = bn
S:
	am = int32(1) << (uint(bv) % 32)
	if am&al == 0 {
		goto T
	}
U:
	bx = int32(int64(am) | int64(bw))
V:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bx
f:
	an = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if an != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	switch l {
	case 0:
		goto Y
	default:
		f = l
	case 19:
		goto Z
	}
b:
	m.G0 = i + 48
	return f
r:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aL = S
	s = ci
aa:
	U = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aK <= U {
		goto ab
	}
	aQ = r
	aR = U
ac:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	X = ck + aR*48
	b7 = *(*int64)(unsafe.Add(a, uint32(X)+32))
	if b7&l2 != b7 {
		goto i
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(X)+12)))
	if cl&l3 != 0 {
		goto i
	}
	if l7 == 0 {
		goto ad
	}
ae:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(cn)
i:
	aS = aL + 1
	if aS != j {
		aL = aS
		s = s + 12
		goto aa
	}
	goto s
ab:
	aM = r
	aN = U
	aO = aK
af:
	V = aN - aO
	W = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if aP <= V {
		aM = W
		aN = V
		aO = aP
		goto af
	}
	aQ = W
	aR = V
	goto ac
ad:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(X)+15)))
	if 253 < uint32((cm-75)&255) {
		goto i
	}
	goto ae
t:
	base.MemoryFill(m, T, int32(0), aT)
	goto u
a:
	return 0
w:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cv != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if cw != 0 {
		goto c
	}
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+87)) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if 0 < cy {
		goto ag
	}
ah:
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+308)) = uint16(aW)
	cz = *(*int32)(unsafe.Add(a, uint32(d)+304))
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = cz + 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aX == aW {
		goto c
	}
	Fn19917(m, aX, 8397341, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+268))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = 7
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+168))
	if aZ == 0 {
		goto c
	}
	u = aZ
ai:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 7
	cB = *(*int32)(unsafe.Add(a, uint32(u)+40))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = cB + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+168))
	if a0 != 0 {
		u = a0
		goto ai
	}
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = 1
	goto ah
y:
	k = 8838729
	goto d
x:
	k = 8838418
	goto d
z:
	v = a3
	goto A
B:
	a4 = ad | 1
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = a4
	ae = a4
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = ae | 2
	cH = Fn19935(m, v)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto E
F:
	A = a5
	goto G
H:
	w = 2
	B = a6
aj:
	a7 = int32(1) << (uint(w) % 32)
	a8 = B & a7
	if a8 != 0 {
		goto ak
	}
	C = int32(int64(a7) | int64(B))
al:
	a9 = int32(2) << (uint(w) % 32)
	ba = C & a9
	if ba != 0 {
		goto am
	}
	D = int32(int64(C) | int64(a9))
an:
	if ba != 0 {
		goto ao
	}
	bb = 0
ap:
	if bb == 0 {
		goto aq
	}
ar:
	bc = 2
	bd = w + bc
	if w-bc != e&2147483646-4 {
		w = bd
		B = D
		goto aj
	}
	if e&1 == 0 {
		goto g
	}
	af = D
	be = bd
	goto I
ak:
	C = B
	goto al
am:
	D = C
	goto an
ao:
	bb = a8
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(A)+92)) = D
	goto ar
J:
	g = bg
	goto K
L:
	bh = ag | 1
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = bh
	ah = bh
	goto M
N:
	bk = bj
	goto O
P:
	n = bm
	goto Q
R:
	x = 2
	E = bo
	bp = bn
as:
	ai = int32(1) << (uint(x) % 32)
	bq = E & ai
	if bq != 0 {
		goto at
	}
	F = int32(int64(ai) | int64(E))
au:
	aj = int32(2) << (uint(x) % 32)
	br = F & aj
	if br != 0 {
		goto av
	}
	G = int32(int64(F) | int64(aj))
aw:
	if br != 0 {
		goto ax
	}
	bs = 0
ay:
	if bs == 0 {
		goto az
	}
aA:
	ak = int32(int64(int32(int64(ai)|int64(bp))) | int64(aj))
	bt = 2
	bu = x + bt
	if x-bt != e&2147483646-4 {
		x = bu
		E = G
		bp = ak
		goto as
	}
	if e&1 == 0 {
		bx = ak
		goto V
	}
	al = G
	bv = bu
	bw = ak
	goto S
at:
	F = E
	goto au
av:
	G = F
	goto aw
ax:
	bs = bq
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(n)+92)) = G
	goto aA
T:
	*(*int32)(unsafe.Add(a, uint32(n)+92)) = int32(int64(am) | int64(al))
	goto U
W:
	cO = *(*int32)(unsafe.Add(a, _consts[84]))
	if cO != 0 {
		goto aB
	}
aC:
	cW = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cW].(func(*base.Module, int32))(m, an)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto X
aB:
	cP = *(*int32)(unsafe.Add(a, _consts[96]))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = 25702016
	cT = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cT - cQ
	cU = 25702052
	cV = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = cV - 1
	goto aC
Y:
	by = j << 2
	if by != 0 {
		goto aD
	}
aE:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	if j <= 0 {
		goto aF
	}
	db = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	H = db
	h = 0
	I = -1
aG:
	bz = T + h<<3
	ap = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ap <= 0 {
		o = I
		goto h
	}
	if j < ap {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bA < 0 {
		goto e
	}
	if r == 0 {
		goto e
	}
	y = ap - 1
	J = r
	K = bA
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bB <= K {
		goto aI
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bD == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bE = dc + y<<2
	dd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dd != 0 {
		goto e
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if de != 0 {
		goto aJ
	}
e:
	df = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	Fn19917(m, c, 8651336, i)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bF = 1
	di = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if di == 0 {
		f = bF
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if aq != 0 {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	f = bF
	goto b
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if cY == 0 {
		goto aM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if ao != 0 {
		goto aN
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	f = 0
	goto b
aM:
	f = 0
	goto b
aN:
	cZ = *(*int32)(unsafe.Add(a, _consts[84]))
	if cZ != 0 {
		goto aP
	}
aQ:
	c7 = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[c7].(func(*base.Module, int32))(m, ao)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aO
aP:
	c0 = *(*int32)(unsafe.Add(a, _consts[96]))
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 25702016
	c4 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = c4 - c1
	c5 = 25702052
	c6 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = c6 - 1
	goto aQ
aD:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryFill(m, c9, int32(0), by)
	goto aE
j:
	d7 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+28)))
	ea = d8&254 | d9&1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ea)
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = N
	eb = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if ec != 0 {
		goto aR
	}
	bO = N
aS:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bO)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+56)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	eg = ee<<1&4 | ef&251
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(eg)
	eh = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(eh)
	R = *(*float64)(unsafe.Add(a, uint32(l4)+40))
	if base.F64_le(R, float64(1)) != 0 {
		O = N
		goto k
	}
	if base.F64_le(R, float64(2e+09)) != 0 {
		goto aT
	}
	O = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(R))>>52))*10 - 10220
k:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(O)
	q = *(*int64)(unsafe.Add(a, uint32(l4)+48))
	if 8 <= uint64(q) {
		goto aU
	}
	if uint64(q) < 2 {
		b3 = 0
		goto aV
	}
	aG = q
	b1 = 40
aW:
	ce = aG << 1
	b2 = b1 - 10
	if uint64(aG) < 4 {
		aG = ce
		b1 = b2
		goto aW
	}
	aH = ce
	ay = b2
l:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aH)&7<<1)+uint32(_consts[103]))))
	b3 = ay + ej - 10
aV:
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(b3)
	ek = *(*int32)(unsafe.Add(a, uint32(b)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ek&-4097 | el<<12&4096
	b4 = Fn20756(m, l0, b)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if b5&1 == 0 {
		f = b4
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if az != 0 {
		goto aX
	}
	b6 = b5
aY:
	ey = b6 & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ey)
	f = b4
	goto b
aF:
	da = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(da)
	goto j
aZ:
	bK = o + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bK)
	if o < 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	at = dR
	bL = bK
a0:
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if dS != 0 {
		goto a1
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dU
	Fn19917(m, c, 8651336, i+16)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bN = 1
	dW = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if dW == 0 {
		f = bN
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if au != 0 {
		goto a2
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	f = bN
	goto b
h:
	bJ = h + 1
	if bJ != j {
		H = H + 12
		h = bJ
		I = o
		goto aG
	}
	goto aZ
aJ:
	z = bD + K*48
	*(*int32)(unsafe.Add(a, uint32(bE))) = z
	ez = *(*int64)(unsafe.Add(a, uint32(b)))
	eA = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = ez | eA
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	if dt == 0 {
		goto m
	}
	if 15 < uint32(h) {
		goto n
	}
	if int32(uint32(l5)>>(uint(h)%32))&1 != 0 {
		goto n
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	dv = int32(int64(du) | int64(int32(1)<<(uint(y)%32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(dv)
n:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if dw != 74 {
		goto m
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	dy = dx | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(dy)
m:
	dz = *(*int32)(unsafe.Add(a, uint32(l4)+88))
	if uint32(h) < 32 {
		goto a4
	}
	bG = 0
a5:
	if dz&bG != 0 {
		goto a6
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	if dB&1 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	*(*int32)(unsafe.Add(a, uint32(l4)+56)) = dC & -2
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
o:
	if I < y {
		goto a7
	}
	L = I
a8:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if uint32((dD-75)&255) < 254 {
		o = L
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l6)))
	if dE != 0 {
		goto p
	}
	if h == 0 {
		o = L
		goto h
	}
	ar = T
	bH = h
a9:
	dF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dF <= 0 {
		goto p
	}
	bI = bH - 1
	if bI != 0 {
		ar = ar + 8
		bH = bI
		goto a9
	}
	o = L
	goto h
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bC != 0 {
		J = bC
		K = K - bB
		goto aH
	}
	goto e
aK:
	dj = *(*int32)(unsafe.Add(a, _consts[84]))
	if dj != 0 {
		goto ba
	}
bb:
	dr = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dr].(func(*base.Module, int32))(m, aq)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aL
ba:
	dk = *(*int32)(unsafe.Add(a, _consts[96]))
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = 25702016
	do = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = do - dl
	dp = 25702052
	dq = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = dq - 1
	goto bb
a4:
	bG = int32(1) << (uint(h) % 32)
	goto a5
a6:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(int64(dA) | int64(int32(1)<<(uint(y)%32)))
	goto o
a7:
	L = y
	goto a8
p:
	dG = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if dG != 0 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	f = 0
	goto b
bc:
	as = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if as != 0 {
		goto be
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	goto bd
be:
	dH = *(*int32)(unsafe.Add(a, _consts[84]))
	if dH != 0 {
		goto bg
	}
bh:
	dP = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dP].(func(*base.Module, int32))(m, as)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto bf
bg:
	dI = *(*int32)(unsafe.Add(a, _consts[96]))
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = 25702016
	dM = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = dM - dJ
	dN = 25702052
	dO = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = dO - 1
	goto bh
a1:
	bM = bL - 1
	if bM != 0 {
		at = at + 4
		bL = bM
		goto a0
	}
	goto j
a2:
	dX = *(*int32)(unsafe.Add(a, _consts[84]))
	if dX != 0 {
		goto bi
	}
bj:
	d5 = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[d5].(func(*base.Module, int32))(m, au)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto a3
bi:
	dY = *(*int32)(unsafe.Add(a, _consts[96]))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = 25702016
	d2 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = d2 - dZ
	d3 = 25702052
	d4 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = d4 - 1
	goto bj
aR:
	ed = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bO = ed
	goto aS
aT:
	p = base.I64_trunc_sat_f64_u(R)
	if 8 <= uint64(p) {
		goto bk
	}
	if uint64(p) < 2 {
		O = N
		goto k
	}
	aC = p
	bU = 40
bl:
	cb = aC << 1
	bV = bU - 10
	if uint64(aC) < 4 {
		aC = cb
		bU = bV
		goto bl
	}
	aD = cb
	aw = bV
q:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aD)&7<<1)+uint32(_consts[103]))))
	O = aw + ei - 10
	goto k
bk:
	bP = 40
	if 256 <= uint64(p) {
		goto bm
	}
	P = p
	av = bP
bn:
	if uint64(P) < 16 {
		aD = P
		aw = av
		goto q
	}
	aB = P
	bS = av
bo:
	ca = int64(uint64(aB) >> 1)
	bT = bS + 10
	if 31 < uint64(aB) {
		aB = ca
		bS = bT
		goto bo
	}
	aD = ca
	aw = bT
	goto q
bm:
	aA = p
	bQ = bP
bp:
	b9 = int64(uint64(aA) >> 4)
	bR = bQ + 40
	if 4095 < uint64(aA) {
		aA = b9
		bQ = bR
		goto bp
	}
	P = b9
	av = bR
	goto bn
aU:
	bW = 40
	if 256 <= uint64(q) {
		goto bq
	}
	Q = q
	ax = bW
br:
	if uint64(Q) < 16 {
		aH = Q
		ay = ax
		goto l
	}
	aF = Q
	bZ = ax
bs:
	cd = int64(uint64(aF) >> 1)
	b0 = bZ + 10
	if 31 < uint64(aF) {
		aF = cd
		bZ = b0
		goto bs
	}
	aH = cd
	ay = b0
	goto l
bq:
	aE = q
	bX = bW
bt:
	cc = int64(uint64(aE) >> 4)
	bY = bX + 40
	if 4095 < uint64(aE) {
		aE = cc
		bX = bY
		goto bt
	}
	Q = cc
	ax = bY
	goto br
aX:
	en = *(*int32)(unsafe.Add(a, _consts[84]))
	if en != 0 {
		goto bu
	}
bv:
	ev = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[ev].(func(*base.Module, int32))(m, az)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	b6 = ex
	goto aY
bu:
	eo = *(*int32)(unsafe.Add(a, _consts[96]))
	ep = m.T0[eo].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = 25702016
	es = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = es - ep
	et = 25702052
	eu = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = eu - 1
	goto bv
}
func Fn21753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, cs, b, c, z, aA, aB, ct, aC, aD, aE, cu, cv, P, aF, aG int32
	var cw, Q, R, aH, cx, aI, S, i, aJ, aK, cy, aL, aM, aN, cz, A int32
	var aO, aP, T, aQ, aR, cA, U, aS, aT, aU, aV, aW, aX, aY, B, aZ int32
	var a0, V, a1, u, a2, a3, cB, a4, a5, a6, a7, a8, a9, ba, bb, C int32
	var bc, bd, W, be, cC, k, l, s, cD, X, Y, bf, Z, bg, o, bh int32
	var cE, v, bi, aa, bj, cF, cG, cH, cI, cJ, bk, ab, bl, bm, bn, bo int32
	var bp, ac, ad, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bq, ae, af, ag int32
	var D, E, ah, ai, w, aj, cT, br, bs, cU, cV, bt, cW, cX, cY, bu int32
	var j, F, cZ, bv, p, c0, ak, bw, bx, by, bz, bA, G, c1, c2, c3 int32
	var H, bB, c4, bC, c5, c6, c7, c8, bD, c9, da, db, dc, dd, de, bE int32
	var bF, df, dg, bG, al, bH, q, dh, bI, bJ, bK, di, dj, dk, dl, am int32
	var dm, bL, dn, do, dp, dq, bM, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, an, ao, dB, dC, dD, dE, dF, dG, bN, dH, dI, dJ, dK, dL, dM int32
	var dN, bO, dO, dP, dQ, dR, dS, dT, dU, dV, bP, bQ, x, bR, bS, bT int32
	var I, dW, dX, bU, dY, bV, bW, bX, bY, J, ap, aq, bZ, b0, dZ, d0 int32
	var K, d1, d2, b1, d3, b2, b3, L, b4, d4, b5, d5, d6, d7, d8, d9 int32
	var ea, b6, b7, eb, f, ec, ed, e, ee, ef, eg, eh, ei, b8, ej, b9 int32
	var ek, ar, el, n, as, ca, em, cb, en, eo, ep, eq, er, es, cc, cd int32
	var et, eu, ev, ew, r, ex, ey, ez, eA, g, h, eB, eC, ce, eD, cf int32
	var eE, eF, eG, eH, eI, eJ, N, eK, eL, at, cg, au, eM, av, aw, ch int32
	var y, eN, eO, eP, O, eQ, eR, ci, ax, cj, eS, eT int32
	var ck, ay, cl, eU, cm, cn, az, co, eV, cp, t, eW, eX, cq, cr int64
	_, _, _ = cD, dZ, eT
	d = 0
	cs = m.G0
	b = cs - 912
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = -1
	z = l0 + 780
	aA = 36
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(z)+62)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[104]))))
	aD = aC & aA
	aE = *(*int32)(unsafe.Add(a, uint32(aB+aD<<2)))
	if aE == d {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	P = aD
	aF = aE
	aG = d
C:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(P+cu))))
	if cw == aA {
		S = aF
		goto q
	}
	Q = 0
	R = (P + 1) & aC
	aH = *(*int32)(unsafe.Add(a, uint32(aB+R<<2)))
	if aH == Q {
		S = Q
		goto q
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(R+cv))))
	aI = aG + 1
	if uint32(aI&255) <= uint32(cx) {
		P = R
		aF = aH
		aG = aI
		goto C
	}
	S = Q
q:
	i = S
D:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aJ
	if i == aJ {
		ac = d
		ad = d
		goto m
	}
	aK = Fn27955(m, i)
	a = m.M
	if uint32(aK) < 2 {
		ac = d
		ad = d
		goto m
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cy == 58 {
		goto E
	}
	aM = 58
	aN = Fn27947(m, i, aM)
	a = m.M
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cz == aM {
		goto F
	}
	A = 0
G:
	if A == 0 {
		goto H
	}
	aO = A
	aP = i
	T = A - i
I:
	aQ = 58
	aR = Fn27947(m, aO, aQ)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cA == aQ {
		goto J
	}
	U = 0
K:
	if U == 0 {
		k = d
		l = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = U + 1
	aS = b + 864
	aT = b + 272
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = ck
	aU = 8
	aV = *(*int32)(unsafe.Add(a, uint32(aS)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((aW-58)&255) < 246 {
		V = aU
		goto r
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[105]))))
	if aX == 0 {
		V = aU
		goto r
	}
	aY = aX
	B = aV + 1
	ay = ck
L:
	cl = base.I64_extend_i32_u(aY) & 15
	eU = base.I64_div_s(65535-cl, int64(10))
	if eU < ay {
		goto M
	}
	cm = ay*10 + cl
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32((aZ-58)&255) < 246 {
		goto N
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105]))))
	if a0 != 0 {
		aY = a0
		B = B + 1
		ay = cm
		goto L
	}
N:
	*(*int32)(unsafe.Add(a, uint32(aS))) = B
	*(*int64)(unsafe.Add(a, uint32(aT))) = cm
	V = 0
r:
	a1 = V
O:
	if a1 != 0 {
		k = d
		l = d
		goto h
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	a2 = b + 864
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cB == 45 {
		goto P
	}
	a4 = 5
Q:
	if a4 != 0 {
		goto R
	}
	a5 = b + 864
	a6 = b + 544
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(a6))) = cn
	a7 = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if uint32((a9-58)&255) < 246 {
		W = a7
		goto s
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[105]))))
	if ba == 0 {
		W = a7
		goto s
	}
	bb = ba
	C = a8 + 1
	az = cn
S:
	co = base.I64_extend_i32_u(bb) & 15
	eV = base.I64_div_s(65535-co, int64(10))
	if eV < az {
		goto T
	}
	cp = az*10 + co
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((bc-58)&255) < 246 {
		goto U
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[105]))))
	if bd != 0 {
		bb = bd
		C = C + 1
		az = cp
		goto S
	}
U:
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	*(*int64)(unsafe.Add(a, uint32(a6))) = cp
	W = 0
s:
	be = W
V:
	if be != 0 {
		goto W
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+544)))
	k = u
	l = cC
h:
	s = 65535
	cD = base.B2i32(uint32(l&s) < uint32(k&s))
	if uint32(l&s) < uint32(k&s) {
		goto X
	}
	X = l
Y:
	if uint32(l&s) < uint32(k&s) {
		goto Z
	}
	Y = k
aa:
	if T == 0 {
		ac = X
		ad = Y
		goto m
	}
	bf = X
	Z = aP
	bg = Y
	o = T
ab:
	bh = 0
	cE = m.G0
	v = cE - 16
	m.G0 = v
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == bh {
		ab = d
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+192))
	if aa == 0 {
		ab = d
		goto t
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bj
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+52))
	cH = m.T0[cG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aa, l0, 10, bj, v+12)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if cH != 0 {
		goto ac
	}
	bk = cJ
ad:
	ab = bk
t:
	m.G0 = v + 16
	if 49 < uint32(o) {
		goto u
	}
	if ab == 0 {
		goto u
	}
	bl = 0
	bm = base.B2i32(o == bl)
	if bm == bl {
		goto ae
	}
af:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b+608+o))) = uint8(bn)
	if bm == bn {
		goto ag
	}
ah:
	bo = b + 272
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(bo+o))) = uint8(bp)
	D = bp
	E = bo
	ah = 1
	ai = bf
	w = bg
v:
	if D != 0 {
		goto ai
	}
	aj = 0
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+455)))
	br = 2
	if cT == br {
		goto aj
	}
	bs = 1
ak:
	cU = Fn21318(m, l0, c)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bt = Fn22007(m, l0, bs, E, 0, cU, b+268)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if bt != 0 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+268))
	bu = *(*int32)(unsafe.Add(a, uint32(cY)))
	if bu != 0 {
		goto am
	}
	bC = 0
an:
	c5 = Fn22116(m, bC, b+608, 256)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c5
	Fn21447(m, l0, 8573940, b+16)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	g = 30
	h = aj
b:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if eB != 0 {
		goto ao
	}
ap:
	if h == 0 {
		goto aq
	}
	N = 0
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	if eK&8 == N {
		O = N
		goto n
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1030)))
	if eL&32 == 0 {
		O = N
		goto n
	}
	at = 0
	if c == at {
		y = at
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+4)+192))
	if cg == 0 {
		y = at
		goto i
	}
	au = cg
ar:
	eM = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	aw = base.B2i32(av&10 == 2)
	if av&10 == 2 {
		y = aw
		goto i
	}
	if av&1 != 0 {
		y = aw
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if ch != 0 {
		au = ch
		goto ar
	}
	y = aw
i:
	if y != 0 {
		O = N
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eO = Fn22062(m, l0, eN, c, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	O = eO
n:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = eQ & -65
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+760))
	if cq <= 0 {
		goto as
	}
	cr = cq
at:
	Fn21657(m, l0, cr, 9)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ci = O
au:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+604))
	cj = base.B2i32(ax != -1)
	if cj&cj != 0 {
		goto av
	}
aw:
	m.G0 = b + 912
	return ci
B:
	i = 0
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 48
	cK = *(*int32)(unsafe.Add(a, uint32(c)+216))
	cL = Fn12011(m, cK, b+544, b+540)
	a = m.M
	if cL != 0 {
		goto ax
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+544)))
	cR = Fn22108(m, cQ, b+544|4, b+272, 255)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		goto ay
	}
	bq = 0
	ae = b + 272
	af = bq
	ag = bq
w:
	D = ag
	E = ae
	ah = af
	ai = ac
	w = ad
	goto v
E:
	aL = 0
	aO = i
	aP = aL
	T = aL
	goto I
F:
	A = aN
	goto G
H:
	bf = 0
	Z = i
	bg = d
	o = aK
	goto ab
J:
	U = aR
	goto K
M:
	a1 = 7
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 + 1
	a4 = 0
	goto Q
R:
	k = u
	l = u
	goto h
T:
	be = 7
	goto V
W:
	k = u
	l = u
	goto h
X:
	X = 0
	goto Y
Z:
	Y = 0
	goto aa
a:
	return 0
ac:
	bk = 0
	goto ad
u:
	D = 30
	E = bh
	ah = 1
	ai = d
	w = d
	goto v
ae:
	base.MemoryCopy(m, b+608, Z, o)
	goto af
ag:
	base.MemoryCopy(m, b+272, Z, o)
	goto ah
ax:
	cM = *(*int32)(unsafe.Add(a, _consts[106]))
	cN = Fn22116(m, cM, b+608, 256)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cN
	Fn21447(m, l0, 8576200, b+256)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ae = 0
	af = 1
	ag = 30
	goto w
ay:
	ae = 0
	af = 1
	ag = 30
	goto w
ai:
	g = D
	h = 0
	goto b
aj:
	bs = br
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = E
	Fn21447(m, l0, 8577446, b+240)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	g = bt
	h = aj
	goto b
az:
	if l0 == 0 {
		goto e
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if c8&8 == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bD != 0 {
		goto aA
	}
	db = *(*int32)(unsafe.Add(a, _consts[107]))
	if db <= 0 {
		goto e
	}
aB:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dd
	Fn21459(m, l0, 8484429, b+224)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
e:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+604))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bF != 0 {
		goto aC
	}
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dg
	bG = 65535
	al = ai & bG
	if uint32(al) < uint32(w&bG) {
		goto aE
	}
	bH = ah
aF:
	q = w
aG:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+544)))
	if dh == 1 {
		goto aH
	}
aI:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+540))
	dk = Fn12006(m, bE, b+544, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		ao = q
		goto x
	}
	am = *(*int32)(unsafe.Add(a, _consts[106]))
	if base.B2i32(am == 4)&bH != 0 {
		goto aJ
	}
	if uint32(am-4) <= 4294967293 {
		goto aK
	}
	if al == q&65535 {
		goto aL
	}
	an = q + 1
	if uint32(an&65535) <= uint32(al) {
		q = an
		goto aG
	}
	ao = an
x:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 48
	dB = Fn12011(m, bE, b+544, b+540)
	a = m.M
	if dB != 0 {
		goto aM
	}
	if l0 != 0 {
		goto aN
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dT = Fn12007(m, dS, 1)
	a = m.M
	if dT != 0 {
		goto y
	}
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+903)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = t
	Fn22005(m, j, b+864, 47)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+440))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+546)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+544)))
	x = l2
aO:
	if x|dV&1024 == 0 {
		goto o
	}
	if x == 1 {
		goto aP
	}
	if bQ != 1 {
		goto o
	}
	bR = 65535
	bS = bP & bR
	bT = 8
	if x != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = (bS<<(uint(bT)%32) | int32(uint32(bS)>>(uint(bT)%32))) & bR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 23804437
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 864
	I = Fn21717(m, l0, l1, 8389012, b+112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if I == 0 {
		goto aQ
	}
	if uint32(I) <= 101 {
		goto aR
	}
	bU = 8589576
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	Fn21447(m, l0, 8575023, b+96)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	g = I
	h = 0
	goto b
am:
	j = bu
aT:
	F = Fn21318(m, l0, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bv = m.G0
	p = bv + -64
	m.G0 = p
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	ak = 6
	if F == ak {
		goto aU
	}
	bw = 5
aV:
	if F == 3 {
		goto aW
	}
	bx = bw
aX:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bx
	by = 6
	if F != by {
		goto aY
	}
	bz = 0
aZ:
	if F == 3 {
		goto a0
	}
	bA = bz
a1:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bA
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G
	if uint32(G) <= 48 {
		goto a2
	}
	H = 100
a3:
	m.G0 = p - -64
	if H == 0 {
		goto az
	}
	if H == 27 {
		g = H
		h = aj
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bB != 0 {
		j = bB
		goto aT
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[106]))
	bC = c4
	goto an
aU:
	bw = ak
	goto aV
aW:
	bx = ak
	goto aX
aY:
	bz = 17
	goto aZ
a0:
	bA = by
	goto a1
a2:
	if G != 0 {
		goto a4
	}
a5:
	c2 = Fn21337(m, l0, p, b+604)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	H = c2
	goto a3
a4:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	base.MemoryCopy(m, bv+-48, c1, G)
	goto a5
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if c9 <= 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < da {
		goto aB
	}
	goto e
aC:
	df = *(*int32)(unsafe.Add(a, uint32(j)+24))
	base.MemoryCopy(m, b+544, df, bF)
	goto aD
j:
	g = 30
	h = 0
	goto b
aE:
	ao = w
	goto x
aH:
	bI = 65535
	bJ = q & bI
	bK = 8
	di = (bJ<<(uint(bK)%32) | int32(uint32(bJ)>>(uint(bK)%32))) & bI
	*(*uint16)(unsafe.Add(a, uint32(b)+546)) = uint16(di)
	goto aI
aJ:
	if l0 == 0 {
		goto p
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dm&8 == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bL != 0 {
		goto a6
	}
a7:
	do = Fn22116(m, 4, b+608, 256)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q & 65535
	Fn21450(m, l0, 8575685, b+192)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 48
	bM = 0
	dr = *(*int32)(unsafe.Add(a, uint32(c)+216))
	ds = Fn12011(m, dr, b+544, b+540)
	a = m.M
	if ds == bM {
		bH = bM
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, _consts[106]))
	du = Fn22116(m, dt, b+608, 256)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	Fn21447(m, l0, 8576200, b+176)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto j
a6:
	dn = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if dn <= 0 {
		goto p
	}
	goto a7
aK:
	dx = Fn22116(m, am, b+608, 256)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = q & 65535
	Fn21447(m, l0, 8576027, b+208)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto j
aL:
	Fn21447(m, l0, 8501350, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto j
aM:
	dC = *(*int32)(unsafe.Add(a, _consts[106]))
	dD = Fn22116(m, dC, b+608, 256)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dD
	Fn21447(m, l0, 8576200, b+160)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto j
y:
	ex = *(*int32)(unsafe.Add(a, _consts[106]))
	ey = Fn22116(m, ex, b+608, 256)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	Fn21447(m, l0, 8573940, b+128)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	g = 30
	h = 0
	goto b
aN:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dG&8 == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bN != 0 {
		goto a8
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[107]))
	if dJ <= 0 {
		goto k
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao & 65535
	Fn21459(m, l0, 8953507, b+144)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
k:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dM = Fn12007(m, dL, 1)
	a = m.M
	if dM != 0 {
		goto y
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dN&8 == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bO != 0 {
		goto ba
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[107]))
	if dQ <= 0 {
		goto f
	}
bb:
	Fn21459(m, l0, 8447978, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
a8:
	dH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if dH <= 0 {
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < dI {
		goto a9
	}
	goto k
ba:
	dO = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if dO <= 0 {
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < dP {
		goto bb
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = L
	if l0 == 0 {
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if b4 == 30 {
		goto c
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if d4&8 == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if b5 != 0 {
		goto bc
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[107]))
	if d7 <= 0 {
		goto c
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9020459
	d8 = *(*int32)(unsafe.Add(a, uint32(b4<<2)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	Fn21459(m, l0, 9005384, b+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
c:
	ea = 30
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(ea)
	b6 = 1
	b7 = 0
	eb = m.G0
	f = eb - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7
	Fn21295(m, l0, c, b6)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[109]))
	e = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, 1, 240)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if e == 0 {
		goto be
	}
	ef = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+236)) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(b+604)))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = eg
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+237)))
	ei = eh&249 | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+237)) = uint8(ei)
	b8 = Fn21302(m, f+12, 25518368, e)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b8 != 0 {
		cc = b9
		cd = b8
		goto z
	}
	Fn21303(m, l0, c, 1, b9)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ar = l0 + 1056
	Fn22133(m, ar)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(e)+184)) = eX
	el = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(c+220))) = el
	n = 0
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*uint8)(unsafe.Add(a, uint32(ca)+130)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(ca)+178)) = uint16(n)
	if l0 == n {
		r = n
		goto g
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if em&8 == 0 {
		r = n
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if cb != 0 {
		goto bf
	}
bg:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if ep <= 0 {
		r = n
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)+80))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(e)+178)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 130
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	Fn21452(m, l0, as, 8951948, f)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	r = n
g:
	m.G0 = f + 16
	if r != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = -1
	g = 0
	h = b6
	goto b
bi:
	L = 1
	goto l
o:
	b2 = 2
	b3 = x + 1
	if b3 != b2 {
		x = b3
		goto aO
	}
	L = b2
	goto l
bj:
	bV = 65535
	bW = bP & bV
	bX = 8
	bY = (bW<<(uint(bX)%32) | int32(uint32(bW)>>(uint(bX)%32))) & bV
	J = 0
bk:
	ap = b + 608 + J
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+864+J))))
	if aq != 46 {
		goto bl
	}
	bZ = 44
bm:
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bZ)
	J = J + 1
	goto bk
aP:
	if bQ&65535 == 1 {
		goto bj
	}
	L = 2
	goto l
aQ:
	L = 0
	goto l
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[110])))
	bU = dX
	goto aS
bn:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = int32(uint32(bY) >> 8)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY & 255
	dZ = Fn21616(m, ap, 20, 8952630, b+80)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23804442
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 608
	K = Fn21717(m, l0, l1, 8564537, b - -64)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if K == 0 {
		goto bi
	}
	if uint32(K) <= 101 {
		goto bo
	}
	b1 = 8589576
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	Fn21447(m, l0, 8575056, b+48)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	g = K
	h = b0
	goto b
bl:
	if aq == 0 {
		goto bn
	}
	bZ = aq
	goto bm
bo:
	d2 = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[110])))
	b1 = d2
	goto bp
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if d5 <= 0 {
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < d6 {
		goto bd
	}
	goto c
z:
	et = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[et].(func(*base.Module, int32))(m, cc)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ev = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ev].(func(*base.Module, int32))(m, e)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	r = cd
	goto g
be:
	cc = b7
	cd = 27
	goto z
bf:
	en = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if en <= 0 {
		r = n
		goto g
	}
	goto bg
bh:
	g = r
	h = 0
	goto b
ao:
	Fn21991(m, l0, b+268)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto ap
aq:
	if l0 == 0 {
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if ce == 0 {
		goto d
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if eD&8 == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if cf != 0 {
		goto bq
	}
	eG = *(*int32)(unsafe.Add(a, _consts[107]))
	if eG <= 0 {
		goto d
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9063818
	eH = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	Fn21459(m, l0, 9005384, b)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
d:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(eJ)
	ci = g
	goto au
bq:
	eE = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if eE <= 0 {
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < eF {
		goto br
	}
	goto d
as:
	cr = 60000
	goto at
av:
	if c != 0 {
		goto bs
	}
A:
	eT = Fn12021(m, ax)
	a = m.M
	goto aw
bs:
	Fn21653(m, l0, ax)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn22397(m *base.Module, l0 int32) {
	a := m.M
	var cm, cn, c, O, P, co, cp, cq, Q, cr, cs, ct, R, cu, cv, d int32
	var S, T, cw, cx, U, cy, cz, cA, V, cB, cC, W, cD, e, X, Y int32
	var cE, cF, Z, cG, cH, cI, aa, cJ, cK, f, ab, ac, cL, cM, ad, cN int32
	var cO, cP, ae, cQ, cR, g, af, ag, cS, cT, ah, cU, cV, cW, ai, cX int32
	var cY, h, aj, ak, cZ, c0, al, c1, c2, c3, am, c4, c5, i, an, ao int32
	var c6, c7, ap, c8, c9, da, aq, db, dc, j, ar, as, dd, de, at, df int32
	var dg, dh, au, di, dj, k, av, aw, dk, dl, ax, dm, dn, do, ay, dp int32
	var dq, l, az, aA, dr, ds, aB, dt, du, dv, aC, dw, dx, n, aD, aE int32
	var dy, dz, aF, dA, dB, dC, aG, dD, dE, o, aH, aI, dF, dG, aJ, dH int32
	var dI, dJ, aK, dK, dL, p, aL, aM, dM, dN, aN, dO, dP, dQ, aO, dR int32
	var dS, q, aP, aQ, dT, dU, aR, dV, dW, dX, aS, dY, dZ, r, aT, aU int32
	var aV, d0, d1, aW, d2, d3, d4, aX, d5, d6, s, aY, aZ, d7, a0, d8 int32
	var d9, ea, a1, eb, ec, t, a2, a3, a4, ed, ee, a5, ef, eg, eh, a6 int32
	var ei, ej, u, a7, a8, ek, a9, el, em, en, ba, eo, ep, v, bb, bc int32
	var eq, er, bd, es, et, eu, be, ev, ew, w, bf, bg, ex, ey, bh, ez int32
	var eA, eB, bi, eC, eD, eE, x, bj, bk, eF, eG, bl, eH, eI, eJ, bm int32
	var eK, eL, y, bn, bo, eM, eN, bp, eO, eP, eQ, bq, eR, eS, z, br int32
	var bs, eT, eU, bt, eV, eW, eX, bu, eY, eZ, A, bv, bw, e0, e1, bx int32
	var e2, e3, e4, by, e5, e6, B, bz, bA, e7, e8, bB, e9, fa, fb, bC int32
	var fc, fd, C, bD, bE, fe, ff, bF, fg, fh, fi, bG, fj, fk, D, bH int32
	var bI, fl, fm, bJ, fn, fo, fp, bK, fq, fr, E, bL, bM, fs, ft, bN int32
	var fu, fv, fw, bO, fx, fy, F, bP, bQ, fz, fA, bR, fB, fC, fD, bS int32
	var fE, fF, G, bT, bU, fG, fH, bV, fI, fJ, fK, bW, fL, fM, H, bX int32
	var bY, fN, fO, bZ, fP, fQ, fR, b0, fS, fT, I, b1, b2, fU, fV, b3 int32
	var fW, fX, fY, b4, fZ, f0, J, b5, b6, f1, f2, b7, f3, f4, f5, b8 int32
	var f6, f7, K, b9, ca, f8, f9, cb, ga, gb, gc, cc, gd, ge, L, cd int32
	var ce, gf, gg, cf, gh, gi, gj, cg, gk, gl, b, N, gm, ch, gn, ci int32
	var gp, gq, gr, gs, gt, cj, gu, gv, gw, gx, gy, ck, gz, gA, gB, cl int32
	var gC, gD, gE int32
	cm = m.G0
	m.G0 = cm - 32
	cn = m.G0
	if cn < 0 {
		goto M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O + P
	co = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	cp = 255
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = cq - P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	if Q != 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 24
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	m.T0[cu].(func(*base.Module, int32))(m, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S + T
	cw = 216
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = cx - T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	if U != 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 24
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	m.T0[cB].(func(*base.Module, int32))(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
e:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(co)+28)) = W
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if cD == W {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	cE = 255
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = cF - Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	if Z != 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = 24
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.T0[cJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + ac
	cL = 224
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cL)
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = cM - ac
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad
	if ad != 0 {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = m.T0[cN].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = 24
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.T0[cQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = af + ag
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = cT - ag
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	if ah != 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cV = m.T0[cU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = 24
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.T0[cX].(func(*base.Module, int32))(m, l0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + ak
	cZ = 16
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = c0 - ak
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = al
	if al != 0 {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = 24
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	m.T0[c4].(func(*base.Module, int32))(m, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = an + ao
	c6 = 74
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = c7 - ao
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	if ap != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 24
	db = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.T0[db].(func(*base.Module, int32))(m, l0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + as
	dd = 70
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(dd)
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = de - as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	if at != 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = 24
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	m.T0[di].(func(*base.Module, int32))(m, l0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = av + aw
	dk = 73
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = dl - aw
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ax
	if ax != 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = 24
	dp = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.T0[dp].(func(*base.Module, int32))(m, l0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = az + aA
	dr = 70
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = ds - aA
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aB
	if aB != 0 {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 24
	dw = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.T0[dw].(func(*base.Module, int32))(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + aE
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aF = dz - aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aF
	if aF != 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 24
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.T0[dD].(func(*base.Module, int32))(m, l0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + aI
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = dG - aI
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aJ
	if aJ != 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = 24
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.T0[dK].(func(*base.Module, int32))(m, l0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + aM
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+213)))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = dN - aM
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aN
	if aN != 0 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dP = m.T0[dO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = 24
	dR = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.T0[dR].(func(*base.Module, int32))(m, l0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + aQ
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+214)))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = dU - aQ
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aR
	if aR != 0 {
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = 24
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.T0[dY].(func(*base.Module, int32))(m, l0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + aU
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+216)))
	d0 = int32(uint32(aV) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = d1 - aU
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aW
	if aW != 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = 24
	d5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.T0[d5].(func(*base.Module, int32))(m, l0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + aZ
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aV)
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = d7 - aZ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a0
	if a0 != 0 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 != 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = 24
	eb = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.T0[eb].(func(*base.Module, int32))(m, l0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2 + a3
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+218)))
	ed = int32(uint32(a4) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a5 = ee - a3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a5
	if a5 != 0 {
		goto t
	}
	ef = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eg = m.T0[ef].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = 24
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.T0[ei].(func(*base.Module, int32))(m, l0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7 + a8
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a4)
	ek = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a9 = ek - a8
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a9
	if a9 != 0 {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+12))
	em = m.T0[el].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = 24
	eo = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.T0[eo].(func(*base.Module, int32))(m, l0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb + bc
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = er - bc
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bd
	if bd != 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(v)+12))
	et = m.T0[es].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 0 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = 24
	ev = *(*int32)(unsafe.Add(a, uint32(be)))
	m.T0[ev].(func(*base.Module, int32))(m, l0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf + bg
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bh = ey - bg
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bh
	if bh != 0 {
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eA = m.T0[ez].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = 24
	eC = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.T0[eC].(func(*base.Module, int32))(m, l0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
c:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if eE == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + bk
	eF = 255
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = eG - bk
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bl
	if bl != 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eI = m.T0[eH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = 24
	eK = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.T0[eK].(func(*base.Module, int32))(m, l0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + bo
	eM = 238
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = eN - bo
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bp
	if bp != 0 {
		goto x
	}
	eO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = m.T0[eO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP != 0 {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = 24
	eR = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.T0[eR].(func(*base.Module, int32))(m, l0)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = br + bs
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bt = eU - bs
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bt
	if bt != 0 {
		goto y
	}
	eV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eW = m.T0[eV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW != 0 {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = 24
	eY = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.T0[eY].(func(*base.Module, int32))(m, l0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv + bw
	e0 = 14
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = e1 - bw
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bx
	if bx != 0 {
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e3 = m.T0[e2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = 24
	e5 = *(*int32)(unsafe.Add(a, uint32(by)))
	m.T0[e5].(func(*base.Module, int32))(m, l0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + bA
	e7 = 65
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(e7)
	e8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bB = e8 - bA
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bB
	if bB != 0 {
		goto A
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fa = m.T0[e9].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = 24
	fc = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.T0[fc].(func(*base.Module, int32))(m, l0)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD + bE
	fe = 100
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bF = ff - bE
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bF
	if bF != 0 {
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fh = m.T0[fg].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh != 0 {
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = 24
	fj = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.T0[fj].(func(*base.Module, int32))(m, l0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH + bI
	fl = 111
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(fl)
	fm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bJ = fm - bI
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bJ
	if bJ != 0 {
		goto C
	}
	fn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fo = m.T0[fn].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo != 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = 24
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.T0[fq].(func(*base.Module, int32))(m, l0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + bM
	fs = 98
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(fs)
	ft = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bN = ft - bM
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bN
	if bN != 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fv = m.T0[fu].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = 24
	fx = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.T0[fx].(func(*base.Module, int32))(m, l0)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP + bQ
	fz = 101
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = fA - bQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bR
	if bR != 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fC = m.T0[fB].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC != 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = 24
	fE = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.T0[fE].(func(*base.Module, int32))(m, l0)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT + bU
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bV = fH - bU
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bV
	if bV != 0 {
		goto F
	}
	fI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = 24
	fL = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.T0[fL].(func(*base.Module, int32))(m, l0)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + bY
	fN = 100
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bZ = fO - bY
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bZ
	if bZ != 0 {
		goto G
	}
	fP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fQ = m.T0[fP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ != 0 {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b0)+20)) = 24
	fS = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.T0[fS].(func(*base.Module, int32))(m, l0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = b1 + b2
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(fU)
	fV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b3 = fV - b2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b3
	if b3 != 0 {
		goto H
	}
	fW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX != 0 {
		goto H
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+20)) = 24
	fZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.T0[fZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = b5 + b6
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(f1)
	f2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b7 = f2 - b6
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b7
	if b7 != 0 {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f4 = m.T0[f3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 != 0 {
		goto I
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b8)+20)) = 24
	f6 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.T0[f6].(func(*base.Module, int32))(m, l0)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9 + ca
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cb = f9 - ca
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cb
	if cb != 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gb = m.T0[ga].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb != 0 {
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cc)+20)) = 24
	gd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.T0[gd].(func(*base.Module, int32))(m, l0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd + ce
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cf = gg - ce
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cf
	if cf != 0 {
		goto K
	}
	gh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi != 0 {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = 24
	gk = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.T0[gk].(func(*base.Module, int32))(m, l0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
K:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch gm - 3 {
	case 0:
		goto N
	default:
	case 2:
		goto O
	}
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(gx)
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = gy - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	if ck != 0 {
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gA = m.T0[gz].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA != 0 {
		goto b
	}
L:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cl)+20)) = 24
	gC = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.T0[gC].(func(*base.Module, int32))(m, l0)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
b:
	gE = m.G0
	m.G0 = gE + 32
	return
M:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
O:
	gs = 2
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(gs)
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = gt - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	if cj != 0 {
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gv = m.T0[gu].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv == 0 {
		goto L
	}
	goto b
N:
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ch)
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = gn - ch
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	if ci != 0 {
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gq = m.T0[gp].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq == 0 {
		goto L
	}
	goto b
	goto b
}
func Fn23401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, as, n, dm, l, dn, V, do, dp, bm, bn, bo, W, dq, bp, dr int32
	var ds, dt, du, H, dv, dw, dx, dy, dz, dA, X, dB, dC, bq, dD, I int32
	var dE, B, dF, at, au, dG, dH, dI, dJ, dK, dL, br, dM, bs, dN, dO int32
	var C, dP, b, dQ, dR, bt, bu, bv, bw, bx, dS, Y, dT, dU, dV, Z int32
	var dW, aa, av, by, bz, aw, bA, ax, bB, bC, ay, bD, az, bE, aA, aB int32
	var bF, aC, bG, bH, t, u, x, J, dX, aD, ab, ac, aE, bI, aF, bJ int32
	var bK, aG, ad, ae, aH, bL, bM, bN, aI, af, aJ, bO, aK, bP, bQ, aL int32
	var v, y, dY, dZ, d0, d1, z, d2, d3, bR, bS, aM, bT, bU, aN, bV int32
	var bW, bX, aO, bY, A, D, ag, bZ, b0, b1, aP, b2, b3, aQ, ah, b4 int32
	var aR, ai, aj, aS, b5, b6, b7, b8, d4, d5, d6, d, b9, ca, e, d7 int32
	var d8, d9, ea, eb, ec, r, ed, aT, ee, aU, ef, eg, cb, w, eh, c int32
	var ei, ej, ek, f, el, aV, em, ak, cc, cd, en, ce, eo, cf, ep, cg int32
	var aW, eq, aX, ch, er, ci, es, et, cj, eu, K, ck, ev, cl, cm, ew int32
	var cn, aY, ex, aZ, co, ey, cp, ez, eA, cq, eB, L, o, eC, a0, eD int32
	var al, cr, cs, eE, h, eF, a1, eG, a2, eH, eI, ct, cu, eJ, eK, cv int32
	var cw, eL, eM, eN, eO, eP, i, eQ, a3, eR, am, cx, cy, eS, cz, eT int32
	var cA, cB, eU, cC, a4, eV, a5, cD, eW, cE, eX, eY, cF, eZ, N, an int32
	var e0, cG, cH, e1, cI, a6, e2, O, cJ, e3, cK, e4, e5, cL, e6, ao int32
	var P, cM, p, e7, a7, e8, ap, cN, cO, e9, j, fa, a8, fb, a9, fc int32
	var fd, cP, cQ, fe, ff, cR, cS, fg, fh, fi, cT, fj, fk, fl, fm, fn int32
	var fo, fp, fq, g, fr, ba, fs, aq, cU, cV, ft, cW, fu, cX, fv, cY int32
	var bb, fw, bc, cZ, fx, c0, fy, fz, c1, fA, Q, c2, fB, c3, c4, fC int32
	var c5, bd, fD, be, c6, fE, c7, fF, fG, c8, fH, R, fI, fJ, q, fK int32
	var bf, fL, ar, c9, da, fM, k, fN, bg, fO, bh, fP, fQ, db, dc, fR int32
	var fS, dd, de, fT, fU, fV, fW, fX, s, fY, bi, fZ, bj, f0, E, f1 int32
	var f2, f3, f4, f5, S, f6, f7, f8, f9, ga, gb, gc, gd, T, df, ge int32
	var gf, gg, gh, dg, gi, gj, gk, gl, gm, gn, gp, gq, gr, dh, di, gs int32
	var F, gt, gu, gv, gw, gx, bk, dj, gy, U, gz, dk int32
	var dl, bl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dr, dy, eM, eO, fh, fj, fl, fI, fU, fW, f6, f8, ga, gc, gt
	G = 0
	switch l1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
J:
	dk = 0
K:
	return dk
l:
	n = *(*int32)(unsafe.Add(a, uint32(as+l2<<2)))
	dm = m.G0
	l = dm - 144
	m.G0 = l
	dn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dn {
		bk = G
		goto m
	}
	V = l + 80
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch do {
	case 0:
		bo = 9355702
		goto u
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if 3 <= uint32(l2) {
		goto k
	}
	as = 23903104
	goto l
H:
	if 3 <= uint32(l2) {
		goto k
	}
	as = 23903092
	goto l
G:
	if 3 <= uint32(l2) {
		goto k
	}
	as = 23903080
	goto l
m:
	m.G0 = l + 144
	dj = 0
	gy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dj < gy {
		dk = dj
		goto K
	}
	U = Fn25405(m, 12)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if U != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto J
v:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W == 0 {
		goto O
	}
	dq = Fn27955(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dq
P:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = bp
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = 40
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 97
	*(*uint16)(unsafe.Add(a, uint32(l)+96)) = uint16(bp)
	dl = *(*int64)(unsafe.Add(a, uint32(V)))
	dr = Fn25397(m, l+88, base.I32_wrap_i64(dl), base.I32_wrap_i64(int64(uint64(dl)>>32)), l3)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn25400(m, l+88, 58, l3)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	H = l + 72
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	if n == 0 {
		goto Q
	}
	dv = Fn27955(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dv
R:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	dx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dy = Fn25397(m, dt, dw, dx, l3)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l)+88))
	X = Fn26638(m, l+8, dA, -1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn26494(m, 25703228)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[112]))
	if bq != 0 {
		goto S
	}
	dD = m.G0
	I = dD - 16
	m.G0 = I
	dE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dE {
		goto w
	}
	B = Fn25405(m, 56)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if B != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
w:
	m.G0 = I + 16
	dK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dK {
		goto U
	}
	dL = *(*int32)(unsafe.Add(a, _consts[112]))
	br = dL
V:
	dM = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = Fn26376(m, dM, X)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn27779(m, dO)
	a = m.M
	if bs != 0 {
		F = bs
		goto d
	}
	C = 0
	dP = m.G0
	b = dP - 320
	m.G0 = b
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch dQ {
	case 0:
		bv = 9355702
		goto x
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	W = bo
	goto v
L:
	bo = l0 + 19
	goto u
M:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if bm != 0 {
		goto Y
	}
	bn = 9355702
Z:
	W = bn
	goto v
Y:
	bn = bm
	goto Z
O:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 0
	goto P
a:
	return 0
Q:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	goto R
d:
	gt = Fn26647(m, X)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+96)))
	if gv == 0 {
		bk = F
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l)+88))
	Fn25407(m, gw)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	bk = F
	goto m
U:
	gs = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn27779(m, gs)
	a = m.M
	F = 0
	goto d
S:
	br = bq
	goto V
T:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = at
	au = B + 4
	Fn26369(m, au, 15812, 15813, at, I+12)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dH <= 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[112])) = B
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(dI)+20)) = 16013
	Fn24923(m, 35, 16014)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto w
aa:
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 15796
	goto ab
y:
	bx = Fn26784(m, C, bw, l3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Y = Fn26786(m, bx, 8642154, bx, l3)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dU {
		goto ac
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = bl
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23902504
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = bl
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(dW)
	aa = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	av = 24
	if (b^n)&3 != 0 {
		goto ad
	}
	if n&3 == 0 {
		goto ae
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(by)
	if by == 0 {
		goto af
	}
	bz = 1
	aw = b + bz
	bA = 23
	ax = n + bz
	if ax&3 == 0 {
		goto ag
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bB)
	if bB == 0 {
		v = bA
		y = aw
		goto c
	}
	bC = 2
	ay = b + bC
	bD = 22
	az = n + bC
	if az&3 == 0 {
		goto ah
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bE)
	if bE == 0 {
		v = bD
		y = ay
		goto c
	}
	aA = 3
	aB = b + aA
	bF = 21
	aC = n + aA
	if aC&aA == 0 {
		goto ai
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bG)
	if bG == 0 {
		v = bF
		y = aB
		goto c
	}
	bH = 4
	t = 20
	u = b + bH
	x = n + bH
	J = 1
f:
	if J == 0 {
		aL = u
		goto z
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dX == 0 {
		goto aj
	}
	if uint32(t) < 4 {
		ad = t
		ae = u
		aH = x
		goto A
	}
	aD = t
	ab = u
	ac = x
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	bI = -2139062144
	if (16843008-aE|aE)&bI != bI {
		bL = aD
		bM = ab
		bN = ac
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE
	aF = 4
	bJ = ab + aF
	bK = ac + aF
	aG = aD - aF
	if 3 < uint32(aG) {
		aD = aG
		ab = bJ
		ac = bK
		goto ak
	}
	ad = aG
	ae = bJ
	aH = bK
A:
	if ad == 0 {
		aL = ae
		goto z
	}
	bL = ad
	bM = ae
	bN = aH
al:
	aI = bL
	af = bM
	aJ = bN
am:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bO)
	if bO == 0 {
		goto an
	}
	aK = 1
	bP = af + aK
	bQ = aI - aK
	if bQ != 0 {
		aI = bQ
		af = bP
		aJ = aJ + aK
		goto am
	}
	aL = bP
z:
	v = 0
	y = aL
c:
	if v != 0 {
		goto ao
	}
ap:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dY)
	Fn26790(m, Y, b, b+32, l3)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d0 {
		goto g
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	if d1 == 0 {
		goto g
	}
	z = b + 292
aq:
	d2 = Fn27948(m, b, z)
	a = m.M
	if d2 == 0 {
		goto g
	}
	if (z^b)&3 != 0 {
		goto ar
	}
	if z&3 == 0 {
		A = z
		D = b
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bR)
	if bR == 0 {
		goto e
	}
	bS = b + 1
	aM = b + 293
	if aM&3 == 0 {
		goto as
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(bT)
	if bT == 0 {
		goto e
	}
	bU = b + 2
	aN = b + 294
	if aN&3 == 0 {
		goto at
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(bV)
	if bV == 0 {
		goto e
	}
	bW = 3
	bX = b + bW
	aO = b + 295
	if aO&bW == 0 {
		goto au
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(bY)
	if bY == 0 {
		goto e
	}
	A = b + 296
	D = b + 4
h:
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	bZ = -2139062144
	if (16843008-ag|ag)&bZ != bZ {
		aR = A
		ai = ag
		aj = D
		goto B
	}
	b0 = A
	b1 = ag
	aP = D
av:
	*(*int32)(unsafe.Add(a, uint32(aP))) = b1
	b2 = 4
	b3 = aP + b2
	aQ = b0 + b2
	ah = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b4 = -2139062144
	if (16843008-ah|ah)&b4 == b4 {
		b0 = aQ
		b1 = ah
		aP = b3
		goto av
	}
	aR = aQ
	ai = ah
	aj = b3
B:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ai)
	if ai&255 == 0 {
		goto e
	}
	aS = aR + 1
	b5 = aj
aw:
	b6 = 1
	b7 = b5 + b6
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b8)
	if b8 != 0 {
		aS = aS + b6
		b5 = b7
		goto aw
	}
e:
	Fn26790(m, Y, b, b+32, l3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d5 {
		goto g
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	if d6 != 0 {
		goto aq
	}
g:
	d = b + 228
	b9 = b + 164
	ca = b + 100
	e = b + 36
	Fn26767(m, Y)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d8 {
		S = C
		goto i
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if uint32(d9) < 32 {
		goto n
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	if uint32(ea) < 32 {
		goto n
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+168)))
	if uint32(eb) < 32 {
		goto n
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b)+232)))
	if 31 < uint32(ec) {
		goto ax
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	S = C
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23902504
	f6 = Fn26647(m, d)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = Fn26647(m, b9)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = Fn26647(m, ca)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = Fn26647(m, e)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	T = S
ay:
	m.G0 = b + 320
	df = 0
	ge = *(*int32)(unsafe.Add(a, uint32(l3)))
	if df < ge {
		F = df
		goto d
	}
	Fn26494(m, 25703228)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, _consts[112]))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	dg = Fn26376(m, gh, X)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if dg != 0 {
		goto az
	}
	gn = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn23042(m, gn, X, T, l3)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l3)))
	gr = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn27779(m, gr)
	a = m.M
	dh = 0
	if gq <= dh {
		goto aA
	}
	di = dh
aB:
	F = di
	goto d
x:
	bw = bv
	goto y
W:
	bv = l0 + 19
	goto x
X:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if bt != 0 {
		goto aC
	}
	bu = 9355702
aD:
	bw = bu
	goto y
aC:
	bu = bt
	goto aD
ac:
	Fn26767(m, Y)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	T = C
	goto ay
ad:
	ad = av
	ae = b
	aH = n
	goto A
ae:
	t = av
	u = b
	x = n
	J = 1
	goto f
af:
	v = av
	y = b
	goto c
ag:
	t = bA
	u = aw
	x = ax
	J = 1
	goto f
ah:
	t = bD
	u = ay
	x = az
	J = 1
	goto f
ai:
	t = bF
	u = aB
	x = aC
	J = 1
	goto f
aj:
	v = t
	y = u
	goto c
an:
	v = aI
	y = af
	goto c
ao:
	base.MemoryFill(m, y, int32(0), v)
	goto ap
ar:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aR = z
	ai = d3
	aj = b
	goto B
as:
	A = aM
	D = bS
	goto h
at:
	A = aN
	D = bU
	goto h
au:
	A = aO
	D = bX
	goto h
ax:
	r = Fn25405(m, 144)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if r == 0 {
		goto aE
	}
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 24307284
	Fn25954(m, r+4, ca, aT, aT, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+80)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = 24307284
	Fn25954(m, r+72, b9, aU, aU, l3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch eg {
	case 0:
		cb = 9355702
		goto C
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	S = C
	goto i
D:
	eh = m.G0
	c = eh - 240
	m.G0 = c
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch ei - 101 {
	case 0:
		goto aH
	default:
	case 3:
		goto aI
	case 4:
		goto aJ
	}
b:
	s = Fn25405(m, 140)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if s == 0 {
		goto aK
	}
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(s))) = 23902940
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 24307284
	Fn25954(m, s+4, e, bi, bi, l3)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+80)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = 24307284
	Fn25954(m, s+72, d, bj, bj, l3)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	E = s
j:
	m.G0 = c + 240
	*(*int32)(unsafe.Add(a, uint32(r)+140)) = E
	if E != 0 {
		goto E
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
E:
	f2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f2 <= 0 {
		goto aL
	}
	f3 = Fn23396(m, r)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn24872(m, f3)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	S = C
	goto i
C:
	w = cb
	goto D
aF:
	cb = l0 + 5
	goto C
aG:
	w = l0 + 5
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 23903004
	g = c + 176
	fr = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	ba = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ba == 0 {
		goto aM
	}
	aq = Fn26892(m, ba)
	a = m.M
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if aq <= 1023 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aq
	cV = cU | -32
aO:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ba
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq + 1
aP:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ft
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cW&1 != 0 {
		goto aQ
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cX&1 != 0 {
		Q = G
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cY = base.I32_extend16_s(cW)
	if cY < 0 {
		goto aR
	}
	bb = cY >> 5
aS:
	fw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = base.I32_extend16_s(cX)
	if bc < 0 {
		goto aT
	}
	cZ = bc >> 5
aU:
	if bb != cZ {
		Q = G
		goto o
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bc&2 != 0 {
		goto aV
	}
	c0 = fx
aW:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if fz&2 != 0 {
		goto aX
	}
	c1 = fy
aY:
	fA = Fn27942(m, c1, c0, bb<<1)
	a = m.M
	Q = base.B2i32(base.B2i32(fA == 0) != 0)
o:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if c2&1 != 0 {
		goto aZ
	}
	c3 = 0
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if c4&1 != 0 {
		R = c3
		goto p
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c5 = base.I32_extend16_s(c2)
	if c5 < 0 {
		goto a0
	}
	bd = c5 >> 5
a1:
	fD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = base.I32_extend16_s(c4)
	if be < 0 {
		goto a2
	}
	c6 = be >> 5
a3:
	if bd != c6 {
		R = c3
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if be&2 != 0 {
		goto a4
	}
	c7 = fE
a5:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if fG&2 != 0 {
		goto a6
	}
	c8 = fF
a7:
	fH = Fn27942(m, c8, c7, bd<<1)
	a = m.M
	R = base.B2i32(base.B2i32(fH == 0) != 0)
p:
	if (Q|R)&1 == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23903022
	q = c + 108
	fK = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fK)
	*(*int32)(unsafe.Add(a, uint32(q))) = 24307284
	bf = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bf == 0 {
		goto a9
	}
	ar = Fn26892(m, bf)
	a = m.M
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if ar <= 1023 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	da = c9 | -32
bb:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bf
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar + 1
bc:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fM
	k = Fn25405(m, 280)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if k != 0 {
		goto bd
	}
be:
	fU = Fn26647(m, q)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = Fn26647(m, g)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	E = k
	goto j
aJ:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fp != 119 {
		goto b
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if fq != 0 {
		goto b
	}
	goto F
aI:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fn != 101 {
		goto b
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if fo == 0 {
		goto F
	}
	goto b
aH:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ej != 115 {
		goto b
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if ek != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 23902752
	f = c + 176
	el = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	aV = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if aV == 0 {
		goto bf
	}
	ak = Fn26892(m, aV)
	a = m.M
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ak <= 1023 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	cd = cc | -32
bh:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aV
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak + 1
bi:
	en = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = en
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ce&1 != 0 {
		goto bj
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cf&1 != 0 {
		K = G
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = base.I32_extend16_s(ce)
	if cg < 0 {
		goto bk
	}
	aW = cg >> 5
bl:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = base.I32_extend16_s(cf)
	if aX < 0 {
		goto bm
	}
	ch = aX >> 5
bn:
	if aW != ch {
		K = G
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aX&2 != 0 {
		goto bo
	}
	ci = er
bp:
	es = *(*int32)(unsafe.Add(a, uint32(e)+16))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if et&2 != 0 {
		goto bq
	}
	cj = es
br:
	eu = Fn27942(m, cj, ci, aW<<1)
	a = m.M
	K = base.B2i32(base.B2i32(eu == 0) != 0)
q:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ck&1 != 0 {
		goto bs
	}
	cl = 0
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cm&1 != 0 {
		L = cl
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cn = base.I32_extend16_s(ck)
	if cn < 0 {
		goto bt
	}
	aY = cn >> 5
bu:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = base.I32_extend16_s(cm)
	if aZ < 0 {
		goto bv
	}
	co = aZ >> 5
bw:
	if aY != co {
		L = cl
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aZ&2 != 0 {
		goto bx
	}
	cp = ey
by:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if eA&2 != 0 {
		goto bz
	}
	cq = ez
bA:
	eB = Fn27942(m, cq, cp, aY<<1)
	a = m.M
	L = base.B2i32(base.B2i32(eB == 0) != 0)
r:
	if (K|L)&1 != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 23902964
	i = c + 108
	eQ = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	a3 = *(*int32)(unsafe.Add(a, uint32(c+100)))
	if a3 == 0 {
		goto bC
	}
	am = Fn26892(m, a3)
	a = m.M
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if am <= 1023 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = am
	cy = cx | -32
bE:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a3
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am + 1
bF:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eS
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cz&1 != 0 {
		goto bG
	}
	cA = 0
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cB&1 != 0 {
		N = cA
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cC = base.I32_extend16_s(cz)
	if cC < 0 {
		goto bH
	}
	a4 = cC >> 5
bI:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = base.I32_extend16_s(cB)
	if a5 < 0 {
		goto bJ
	}
	cD = a5 >> 5
bK:
	if a4 != cD {
		N = cA
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a5&2 != 0 {
		goto bL
	}
	cE = eW
bM:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if eY&2 != 0 {
		goto bN
	}
	cF = eX
bO:
	eZ = Fn27942(m, cF, cE, a4<<1)
	a = m.M
	N = base.B2i32(base.B2i32(eZ == 0) != 0)
s:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if an&1 != 0 {
		goto bP
	}
	cG = 0
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cH&1 != 0 {
		ao = an
		P = cG
		goto t
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cI = base.I32_extend16_s(an)
	if cI < 0 {
		goto bQ
	}
	a6 = cI >> 5
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = base.I32_extend16_s(cH)
	if O < 0 {
		goto bS
	}
	cJ = O >> 5
bT:
	if a6 != cJ {
		ao = O
		P = cG
		goto t
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if O&2 != 0 {
		goto bU
	}
	cK = e3
bV:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if e5&2 != 0 {
		goto bW
	}
	cL = e4
bX:
	e6 = Fn27942(m, cL, cK, a6<<1)
	a = m.M
	ao = O
	P = base.B2i32(base.B2i32(e6 == 0) != 0)
t:
	cM = (P | N) & 1
	if cM != 0 {
		goto bY
	}
	cT = ao
bZ:
	fj = Fn26647(m, i)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = Fn26647(m, f)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if cM == 0 {
		goto b
	}
	E = cT
	goto j
bf:
	em = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(em)
	goto bi
bg:
	cd = cc&31 | ak<<5
	goto bh
bj:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	K = eo
	goto q
bk:
	aW = ep
	goto bl
bm:
	ch = eq
	goto bn
bo:
	ci = c + 182
	goto bp
bq:
	cj = b + 42
	goto br
bs:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	L = ev
	goto r
bt:
	aY = ew
	goto bu
bv:
	co = ex
	goto bw
bx:
	cp = c + 182
	goto by
bz:
	cq = b + 234
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 23902772
	o = c + 108
	eC = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24307284
	a0 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	if a0 == 0 {
		goto b0
	}
	al = Fn26892(m, a0)
	a = m.M
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if al <= 1023 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	cs = cr | -32
b2:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a0
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = al + 1
b3:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	h = Fn25405(m, 280)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if h != 0 {
		goto b4
	}
b5:
	eM = Fn26647(m, o)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = Fn26647(m, f)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	E = h
	goto j
b0:
	eD = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(eD)
	goto b3
b1:
	cs = cr&31 | al<<5
	goto b2
b4:
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(h))) = 23902940
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 24307284
	Fn25954(m, h+4, e, a1, a1, l3)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+80)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 24307284
	Fn25954(m, h+72, d, a2, a2, l3)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+152)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = 16015
	*(*int32)(unsafe.Add(a, uint32(h))) = 23902800
	if K&1 != 0 {
		goto b6
	}
	ct = e
b7:
	cu = 2
	Fn25954(m, h+144, ct, cu, cu, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+220)) = uint16(eK)
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = 24307284
	if L&1 != 0 {
		goto b8
	}
	cv = d
b9:
	cw = 2
	Fn25954(m, h+212, cv, cw, cw, l3)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto b5
b6:
	ct = o
	goto b7
b8:
	cv = o
	goto b9
bC:
	eR = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(eR)
	goto bF
bD:
	cy = cx&31 | am<<5
	goto bE
bG:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	N = eT
	goto s
bH:
	a4 = eU
	goto bI
bJ:
	cD = eV
	goto bK
bL:
	cE = c + 114
	goto bM
bN:
	cF = b + 42
	goto bO
bP:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	ao = an
	P = e0
	goto t
bQ:
	a6 = e1
	goto bR
bS:
	cJ = e2
	goto bT
bU:
	cK = c + 114
	goto bV
bW:
	cL = b + 234
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 23902984
	p = c + 36
	e7 = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(e7)
	*(*int32)(unsafe.Add(a, uint32(p))) = 24307284
	a7 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if a7 == 0 {
		goto ca
	}
	ap = Fn26892(m, a7)
	a = m.M
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if ap <= 1023 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ap
	cO = cN | -32
cc:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a7
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap + 1
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e9
	j = Fn25405(m, 280)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if j != 0 {
		goto ce
	}
cf:
	fh = Fn26647(m, p)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cT = j
	goto bZ
ca:
	e8 = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(e8)
	goto cd
cb:
	cO = cN&31 | ap<<5
	goto cc
ce:
	a8 = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(j))) = 23902940
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 24307284
	Fn25954(m, j+4, e, a8, a8, l3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+80)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 24307284
	Fn25954(m, j+72, d, a9, a9, l3)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+152)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(j)+148)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = 16016
	*(*int32)(unsafe.Add(a, uint32(j))) = 23902800
	if N&1 != 0 {
		goto cg
	}
	cP = e
ch:
	cQ = 2
	Fn25954(m, j+144, cP, cQ, cQ, l3)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+220)) = uint16(ff)
	*(*int32)(unsafe.Add(a, uint32(j)+216)) = 24307284
	if P&1 != 0 {
		goto ci
	}
	cR = d
cj:
	cS = 2
	Fn25954(m, j+212, cR, cS, cS, l3)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto cf
cg:
	cP = p
	goto ch
ci:
	cR = p
	goto cj
aM:
	fs = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(fs)
	goto aP
aN:
	cV = cU&31 | aq<<5
	goto aO
aQ:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	Q = fu
	goto o
aR:
	bb = fv
	goto aS
aT:
	cZ = fw
	goto aU
aV:
	c0 = c + 182
	goto aW
aX:
	c1 = b + 42
	goto aY
aZ:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	R = fB
	goto p
a0:
	bd = fC
	goto a1
a2:
	c6 = fD
	goto a3
a4:
	c7 = c + 182
	goto a5
a6:
	c8 = b + 234
	goto a7
a8:
	fI = Fn26647(m, g)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto b
a9:
	fL = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fL)
	goto bc
ba:
	da = c9&31 | ar<<5
	goto bb
bd:
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23902940
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 24307284
	Fn25954(m, k+4, e, bg, bg, l3)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+80)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = 24307284
	Fn25954(m, k+72, d, bh, bh, l3)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+152)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(k)+148)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 16017
	*(*int32)(unsafe.Add(a, uint32(k))) = 23902800
	if Q&1 != 0 {
		goto ck
	}
	db = e
cl:
	dc = 2
	Fn25954(m, k+144, db, dc, dc, l3)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+220)) = uint16(fS)
	*(*int32)(unsafe.Add(a, uint32(k)+216)) = 24307284
	if R&1 != 0 {
		goto cm
	}
	dd = d
cn:
	de = 2
	Fn25954(m, k+212, dd, de, de, l3)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto be
ck:
	db = q
	goto cl
cm:
	dd = q
	goto cn
aK:
	E = 0
	goto j
aL:
	S = r
	goto i
az:
	if T != 0 {
		goto co
	}
cp:
	gm = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn27779(m, gm)
	a = m.M
	F = dg
	goto d
co:
	gj = Fn23396(m, T)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	Fn24872(m, gj)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto cp
aA:
	di = T
	goto aB
N:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = 23902484
	return U
}
func Fn24384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, dC, J, dD, d, bo, bp, f, bq, g, ae, br, b, w, K, n int32
	var af, ag, ah, L, bs, bt, bu, ai, aj, N, bv, O, x, o, ak, al int32
	var P, bw, am, bx, by, bz, an, e, ao, ap, aq, ar, as, at, bA, p int32
	var bB, y, bC, z, au, bD, bE, bF, dE, bG, bH, bI, dF, Q, R, av int32
	var aw, bJ, bK, dG, bL, bM, bN, dH, ax, ay, bO, az, bP, bQ, bR, bS int32
	var bT, dI, bU, aA, bV, bW, aB, aC, bX, bY, bZ, aD, b0, q, r, b1 int32
	var h, b2, b3, b4, b5, b6, b7, b8, b9, ca, aE, cb, cc, aF, s, S int32
	var cd, ce, cf, A, B, aG, cg, dJ, ch, dK, ci, aH, dL, cj, dM, ck int32
	var aI, cl, cm, cn, aJ, co, dN, C, c, T, D, U, cp, cq, cr, aK int32
	var dO, cs, E, aL, aM, aN, V, dP, dQ, ct, cu, i, F, aO, cv, aP int32
	var cw, aQ, dR, cx, aR, dS, aS, cy, aT, aU, cz, cA, t, aV, aW, aX int32
	var cB, cC, aY, W, cD, cE, aZ, X, cF, a0, a1, cG, cH, cI, cJ, cK int32
	var cL, j, u, G, a2, cM, cN, a3, Y, dT, a4, a5, a6, cO, cP, cQ int32
	var dU, cR, dV, dW, dX, H, v, a7, cS, cT, cU, Z, cV, a8, cW, aa int32
	var cX, a9, cY, ba, cZ, c0, c1, c2, c3, c4, c5, bb, bc, bd, be, c6 int32
	var c7, c8, c9, da, ab, db, dY, bf, bg, ac, ad, dc, dd, dZ, de, df int32
	var dg, d0, bh, bi, dh, di, dj, bj, dk, dl, dm, dn, do, d1, bk, dp int32
	var d2, d3, d4, dq, dr, I, bl, ds, dt, du, bm, dv, k, dw, dx, dy int32
	var d5, d6, d7, dz, d8, d9, ea, eb, ec, dA, dB, bn int32
	var ed, ee, ef, eg int64
	l = 0
	dC = m.G0
	J = dC - 16
	m.G0 = J
	dD = m.G0
	d = dD - 160
	m.G0 = d
	bo = 1
	if l1&16777215 == l {
		f = bo
		goto f
	}
	if l1&65535 == 0 {
		f = 2
		goto f
	}
	if l1&255 != 0 {
		goto m
	}
	bp = 3
n:
	f = bp
f:
	if l2&16777215 == 0 {
		g = bo
		goto g
	}
	if l2&65535 == 0 {
		goto o
	}
	if l2&255 != 0 {
		goto p
	}
	bq = 3
q:
	g = bq
g:
	if uint32(l2) <= uint32(l1) {
		aJ = l
		goto h
	}
	if uint32(f) < uint32(g) {
		goto r
	}
s:
	ae = 80
	br = 0
	base.MemoryFill(m, d+ae, br, ae)
	base.MemoryFill(m, d, br, ae)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < f {
		goto t
	}
	ai = l1
u:
	aj = 32 - b<<3
	if 4278190080 <= uint32(ai) {
		goto v
	}
	N = int32(int64(int32(1)<<(uint(aj)%32)) + int64(ai))
w:
	if b < g {
		goto x
	}
	bz = l2
y:
	an = int32(int64(bz) + int64(int32(-1)<<(uint(aj)%32)))
	if uint32(an) < uint32(N) {
		goto z
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aE
	cb = l0 + 160
	cc = int32(uint32(an-N) >> (uint(aj) % 32))
	if cc < aE {
		s = cb
		S = aE
		goto i
	}
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cc + aF
	s = cb
	S = aF
i:
	if b <= 3 {
		goto A
	}
	cn = S
B:
	aJ = base.B2i32(0 < cn)
h:
	m.G0 = d + 160
	if aJ == 0 {
		bn = l
		goto c
	}
	co = l0 + 56
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	C = dN
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C <= 0 {
		goto j
	}
	T = l3
	D = co
	U = 0
C:
	cp = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if c+1 < cp {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if T <= cq {
		goto D
	}
	cs = U + 1
	if C != cs {
		T = T - cq
		D = D + 16
		U = cs
		goto C
	}
j:
	if c == 4 {
		bn = l
		goto c
	}
	E = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aL <= E {
		i = E
		F = E
		goto k
	}
	aM = E
	aN = E
	V = l0 + 56
E:
	dP = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if dP != c {
		i = aM
		F = aN
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	ct = dQ + aM
	cu = aN + 1
	if aL != cu {
		aM = ct
		aN = cu
		V = V + 16
		goto E
	}
	i = ct
	F = aL
k:
	aO = l0 + 24
	cv = 1
	aP = c + cv
	cw = aP << 2
	aQ = aO + cw
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cx = l0 + 4
	aR = cx + cw
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = dR - dS + cv
	if l3 <= aS*i {
		goto F
	}
	dr = 0
G:
	if dr != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if I <= 0 {
		C = I
		goto d
	}
	bl = c + 1
	ds = bl << 2
	dt = l0 + 24 + ds
	du = ds + (l0 + 4)
	bm = 32 - bl<<3
	dv = int32(-256) << (uint(bm) % 32)
	k = co
	dw = I
H:
	dx = k - 12
	dy = k - 4
	d5 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if d5 != c {
		C = I
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(dx)))
	d7 = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = int32(int64(d6&dv) | int64(d7<<(uint(bm)%32)))
	dz = k - 8
	d8 = *(*int32)(unsafe.Add(a, uint32(dz)))
	d9 = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = int32(int64(d8&dv) | int64(d9<<(uint(bm)%32)))
	ea = *(*int32)(unsafe.Add(a, uint32(du)))
	eb = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bl
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ec * (eb - ea + dA)
	dB = dw - dA
	if dB != 0 {
		k = k + 16
		dw = dB
		goto H
	}
	C = I
	goto d
m:
	bp = 4
	goto n
o:
	g = 2
	goto g
p:
	bq = 4
	goto q
r:
	if l1 == int32(-1)<<(uint(32-f<<3)%32)&l2 {
		aJ = l
		goto h
	}
	goto s
t:
	w = l1
	K = 40 - f<<3
	n = d + 80 + f<<4
	af = f<<2 + l0 + 24
	ag = f
I:
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	L = K - 8
	bs = int32(uint32(w)>>(uint(L)%32)) & 255
	if uint32(bs) < uint32(ah) {
		goto J
	}
K:
	bt = int32(-1) << (uint(K) % 32) & w
	bu = ag - 1
	if b < bu {
		w = bt
		K = K + 8
		n = n - 16
		af = af - 4
		ag = bu
		goto I
	}
	ai = bt
	goto u
J:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ah - bs
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(int32(1)<<(uint(L)%32)) + int64(w))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = int32(int64(int32(-256)<<(uint(L)%32)&w) | int64(ah<<(uint(L)%32)))
	goto K
v:
	N = -1
	goto w
x:
	bv = 4
	O = 40 - g<<3
	x = l2
	o = d + g<<(uint(bv)%32)
	ak = g<<2 + l0 + bv
	al = g
L:
	P = O - 8
	bw = int32(uint32(x)>>(uint(P)%32)) & 255
	am = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(am) < uint32(bw) {
		goto M
	}
N:
	bx = int32(-1) << (uint(O) % 32) & x
	by = al - 1
	if b < by {
		O = O + 8
		x = bx
		o = o - 16
		ak = ak - 4
		al = by
		goto L
	}
	bz = bx
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bw - am
	*(*int32)(unsafe.Add(a, uint32(o+8))) = al
	*(*int32)(unsafe.Add(a, uint32(o+4))) = int32(int64(int32(-1)<<(uint(P)%32)) + int64(x))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(int32(-256)<<(uint(P)%32)&x) | int64(am<<(uint(P)%32)))
	goto N
z:
	if 3 < b {
		goto a
	}
	e = 4
	ao = l
	ap = l0 + 36
	aq = d + 60
	ar = d + 140
	as = b ^ 3
	at = 32
O:
	bA = e << 4
	p = bA + (d + 80)
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bB <= 0 {
		goto b
	}
	y = bA + d
	bC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bC <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(au) < uint32(z) {
		goto P
	}
	if z == au {
		goto b
	}
	bG = e << 3
	bH = 32 - bG
	bI = int32(uint32(z)>>(uint(bH)%32)) & 255
	dF = *(*int32)(unsafe.Add(a, uint32(l0+24+e<<2)))
	if uint32(bI) < uint32(dF) {
		goto Q
	}
	Q = ao
	R = ap
	av = at
	aw = e
	bJ = z
R:
	bK = 4
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	bL = av - 8
	bM = aw - 1
	if aw < bK {
		goto S
	}
	bN = 0
T:
	dH = *(*int32)(unsafe.Add(a, uint32(R-16)))
	ax = int32(int64(int32(int64(int32(-256)<<(uint(Q)%32))|int64(bN))&bJ) | int64(dH<<(uint(Q)%32)))
	ay = Q + 8
	bO = int32(uint32(ax)>>(uint(ay)%32)) & 255
	if uint32(dG) <= uint32(bO) {
		Q = ay
		R = R - bK
		av = bL
		aw = bM
		bJ = ax
		goto R
	}
	az = ay
	bP = bL
	bQ = bM
	bR = bO
	bS = ax
U:
	if bQ < 4 {
		goto V
	}
	bT = 0
W:
	if int32(int64(int32(int64(int32(-256)<<(uint(az)%32))|int64(bT))&bS)|int64((bR+1)<<(uint(az)%32))) != au {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dI
	bU = bB + bC
X:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bU
	aA = e - 1
	if aA <= b {
		goto a
	}
	bV = (e + (b ^ -1)) & 3
	if bV != 0 {
		goto Y
	}
	aD = aA
Z:
	if uint32(e-b-2) < 3 {
		goto a
	}
	b0 = aD<<4 | 12
	q = d + b0
	r = d + 80 + b0
	b1 = aD
aa:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	b2 = 16
	*(*int32)(unsafe.Add(a, uint32(q-b2))) = h
	*(*int32)(unsafe.Add(a, uint32(r-b2))) = h
	b3 = 32
	*(*int32)(unsafe.Add(a, uint32(q-b3))) = h
	*(*int32)(unsafe.Add(a, uint32(r-b3))) = h
	b4 = 48
	*(*int32)(unsafe.Add(a, uint32(q-b4))) = h
	*(*int32)(unsafe.Add(a, uint32(r-b4))) = h
	b5 = -64
	b6 = b1 - 4
	if b < b6 {
		q = q + b5
		r = r + b5
		b1 = b6
		goto aa
	}
a:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ca
	s = l0 + 160
	S = ca
	goto i
b:
	b7 = 8
	b8 = 16
	b9 = e - 1
	if b < b9 {
		e = b9
		ao = ao + b7
		ap = ap - 4
		aq = aq - b8
		ar = ar - b8
		as = as + 3
		at = at - b7
		goto O
	}
	goto a
P:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bD
	bE = 32 - e<<3
	bF = 255
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	bU = int32(uint32(bD)>>(uint(bE)%32))&bF - int32(uint32(dE)>>(uint(bE)%32))&bF + 1
	goto X
Q:
	az = bH
	bP = bG
	bQ = e
	bR = bI
	bS = z
	goto U
S:
	bN = int32(base.Ui32(int32(-1)) >> (uint(av) % 32))
	goto T
V:
	bT = int32(base.Ui32(int32(-1)) >> (uint(bP) % 32))
	goto W
Y:
	bW = as & 3
	aB = aq
	aC = ar
ab:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = bX
	*(*int32)(unsafe.Add(a, uint32(aB))) = bX
	bY = 16
	bZ = bW - 1
	if bZ != 0 {
		bW = bZ
		aB = aB - bY
		aC = aC - bY
		goto ab
	}
	aD = aA - bV
	goto Z
A:
	cd = 4
	ce = l0 + 44
	cf = b<<(uint(cd)%32) + 16
	A = d + cf
	B = d + 80 + cf
	aG = S
	cg = b - cd
ac:
	dJ = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if 0 < dJ {
		goto ad
	}
	aH = aG
ae:
	dL = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if 0 < dL {
		goto af
	}
	aI = aH
ag:
	cl = 16
	cm = cg + 1
	if cm != 0 {
		A = A + cl
		B = B + cl
		aG = aI
		cg = cm
		goto ac
	}
	cn = aI
	goto B
ad:
	ch = ce + aG<<4
	ed = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = ee
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	ci = dK + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	aH = ci
	goto ae
af:
	cj = ce + aH<<4
	ef = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = eg
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	ck = dM + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	aI = ck
	goto ag
c:
	m.G0 = J + 16
	return bn
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	bn = 1
	goto c
e:
	goto ah
D:
	if c < cp {
		goto ai
	}
aj:
	cr = U + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cr
	if U == 0 {
		goto e
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aK
	Fn25994(m, l0+44, cr, 16, 16694, aK, aK, J+12)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto ak
	}
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(D))) = T
	goto aj
ak:
	return 0
F:
	cy = l0 + 44
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(F) < 2 {
		j = aU
		u = aT
		goto l
	}
	if F != 2 {
		goto al
	}
	a0 = aU
	a1 = aT
	cG = 1
am:
	cH = cy + cG<<4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if uint32(a1) < uint32(cI) {
		goto an
	}
	cJ = a1
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(cK) < uint32(a0) {
		goto ap
	}
	cL = a0
aq:
	j = cL
	u = cJ
l:
	G = base.I32_div_s(l3-i, aS-1)
	a2 = i - G
	if l3 <= a2+aS*G {
		goto ar
	}
	cM = 0
as:
	if cM == 0 {
		goto at
	}
	a3 = G
	Y = a2
au:
	*(*int32)(unsafe.Add(a, uint32(cy))) = j
	if Y == 0 {
		goto av
	}
	H = c << 3
	v = 32 - H
	a7 = int32(uint32(j)>>(uint(v)%32))&255 + Y - 1
	cS = c << 2
	cT = aO + cS
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(a7) <= uint32(cU) {
		goto aw
	}
	Z = v
	cV = j
	a8 = c
	cW = cU
	aa = l0 + cS + 20
	cX = a7
	a9 = H
ax:
	cY = 4
	ba = *(*int32)(unsafe.Add(a, uint32(aa-16)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	c0 = a9 - 8
	c1 = a8 - 1
	if a8 < cY {
		goto ay
	}
	c2 = 0
az:
	c3 = cX - ba
	c4 = cW - ba + 1
	c5 = base.I32_div_s(c3, c4)
	bb = int32(int64(int32(int64(int32(-256)<<(uint(Z)%32))|int64(c2))&cV) | int64((c3-c5*c4+ba)<<(uint(Z)%32)))
	bc = Z + 8
	bd = int32(uint32(bb)>>(uint(bc)%32))&255 + c5
	if uint32(cZ) < uint32(bd) {
		Z = bc
		cV = bb
		a8 = c1
		cW = cZ
		aa = aa - cY
		cX = bd
		a9 = c0
		goto ax
	}
	be = bc
	c6 = bb
	c7 = c1
	c8 = bd
	c9 = c0
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Y
	if c7 < 4 {
		goto aB
	}
	da = 0
aC:
	ab = int32(int64(int32(int64(int32(-256)<<(uint(be)%32))|int64(da))&c6) | int64(c8<<(uint(be)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ab
	db = int32(uint32(ab)>>(uint(v)%32)) & 255
	dY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(db) < uint32(dY) {
		goto aD
	}
	bf = c
	bg = H
	ac = v
	ad = c<<2 + l0 + 20
	dc = ab
aE:
	dd = 4
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	de = bg - 8
	df = bf - 1
	if bf < dd {
		goto aF
	}
	dg = 0
aG:
	d0 = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	bh = int32(int64(int32(int64(int32(-256)<<(uint(ac)%32))|int64(dg))&dc) | int64(d0<<(uint(ac)%32)))
	bi = ac + 8
	dh = int32(uint32(bh)>>(uint(bi)%32)) & 255
	if uint32(dZ) <= uint32(dh) {
		bf = df
		bg = de
		ac = bi
		ad = ad - dd
		dc = bh
		goto aE
	}
	di = df
	dj = de
	bj = bi
	dk = dh
	dl = bh
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if di < 4 {
		goto aI
	}
	dm = 0
aJ:
	dn = 1
	do = int32(int64(int32(int64(int32(-256)<<(uint(bj)%32))|int64(dm))&dl) | int64((dk+dn)<<(uint(bj)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = do
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bk = 32 - aP<<3
	dp = int32(-256) << (uint(bk) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = int32(int64(d1<<(uint(bk)%32)) | int64(do&dp))
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = int32(int64(dp&u) | int64(d2<<(uint(bk)%32)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a3 * (d4 - d3 + dn)
	dq = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dq
	dr = 1
	goto G
al:
	cz = 1
	cA = F - cz
	t = l0 + 80
	aV = aU
	aW = 0
	aX = aT
aL:
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	cC = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if uint32(aX) < uint32(cC) {
		goto aM
	}
	aY = aX
aN:
	if uint32(aY) < uint32(cB) {
		goto aO
	}
	W = aY
aP:
	cD = *(*int32)(unsafe.Add(a, uint32(t-4)))
	cE = *(*int32)(unsafe.Add(a, uint32(t-20)))
	if uint32(cE) < uint32(aV) {
		goto aQ
	}
	aZ = aV
aR:
	if uint32(cD) < uint32(aZ) {
		goto aS
	}
	X = aZ
aT:
	cF = aW + 2
	if cA&-2 != cF {
		t = t + 32
		aV = X
		aW = cF
		aX = W
		goto aL
	}
	if cA&cz == 0 {
		j = X
		u = W
		goto l
	}
	a0 = X
	a1 = W
	cG = aW + 3
	goto am
aM:
	aY = cC
	goto aN
aO:
	W = cB
	goto aP
aQ:
	aZ = cE
	goto aR
aS:
	X = cD
	goto aT
an:
	cJ = cI
	goto ao
ap:
	cL = cK
	goto aq
ar:
	cM = G
	goto as
at:
	cN = 1
	a3 = G + cN
	Y = a2 - cN
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = u
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = 1
	a5 = dT + a4
	a6 = 32 - a5<<3
	cO = int32(-256) << (uint(a6) % 32)
	cP = a5 << 2
	cQ = cx + cP
	dU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = int32(int64(cO&j) | int64(dU<<(uint(a6)%32)))
	cR = cP + aO
	dV = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = int32(int64(cO&u) | int64(dV<<(uint(a6)%32)))
	dW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	dX = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i * (dX - dW + a4)
	dq = a4
	goto aK
aw:
	be = v
	c6 = j
	c7 = c
	c8 = a7
	c9 = H
	goto aA
ay:
	c2 = int32(base.Ui32(int32(-1)) >> (uint(a9) % 32))
	goto az
aB:
	da = int32(base.Ui32(int32(-1)) >> (uint(c9) % 32))
	goto aC
aD:
	di = c
	dj = H
	bj = v
	dk = db
	dl = ab
	goto aH
aF:
	dg = int32(base.Ui32(int32(-1)) >> (uint(bg) % 32))
	goto aG
aI:
	dm = int32(base.Ui32(int32(-1)) >> (uint(dj) % 32))
	goto aJ
}
func Fn25013(m *base.Module, l0 int32, l1 int32) {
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
	dQ = Fn24197(m, dP)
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
	Fn25006(m, gb, dc, c+12)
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
	Fn25006(m, di, aX, c+12)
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
	Fn25014(m, l0, l1)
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
	Fn25006(m, dy, a3, c+12)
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
	dN = Fn24197(m, dM)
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
	gg = Fn25003(m, dD, a6, a6, l1)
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
	Fn24998(m, a1, dv)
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
	a2 = Fn25405(m, 288)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if a2 == 0 {
		goto af
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dt = Fn24997(m, a2, ds)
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
	Fn25006(m, dH, a9, c+12)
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
	b = Fn25015(m, f, l0, l1)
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
	Fn25006(m, eq, h, l1)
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
	ca = Fn26019(m, b8, eS, eT, l1)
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
	Fn25407(m, c9)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ad = u
	goto i
ai:
	Fn25014(m, l0, l1)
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
	bm = Fn26019(m, bk, ea, eb, l1)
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
	ef = Fn26026(m, al, h)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25006(m, eh, ef, l1)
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
	if d4 != 23934216 {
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
	bg = Fn25517(m, O)
	a = m.M
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if d9 != 0 {
		goto aL
	}
	bh = 8454269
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
	gh = Fn25004(m, em, bq+8, bq+12, f+1564)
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
	gi = Fn25004(m, eu, bC+8, bC+12, f+1564)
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
	de = Fn25004(m, eB, bJ+8, bJ+12, f+1564)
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
	gk = Fn25004(m, eH, bZ+8, bZ+12, f+1564)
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
	eX = Fn26027(m, aF, g)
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
	c0 = Fn26019(m, cY, fZ, f0, l1)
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
	f4 = Fn26026(m, aR, q)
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
	f6 = Fn25018(m, l0, g, t)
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
	if eM != 23934216 {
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
	b4 = Fn25517(m, V)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if eR != 0 {
		goto bh
	}
	b5 = 8454269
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
	cQ = Fn26019(m, cO, fK, fL, l1)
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
	gl = Fn25004(m, e4, cg+8, cg+12, f+1564)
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
	cD = Fn26019(m, cB, fu, fv, l1)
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
	fz = Fn26026(m, aK, q)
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
	if fo != 23934216 {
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
	cx = Fn25517(m, Y)
	a = m.M
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if ft != 0 {
		goto bO
	}
	cy = 8454269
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
	fP = Fn26027(m, aN, k)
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
	if fE != 23934216 {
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
	cK = Fn25517(m, aa)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fJ != 0 {
		goto bX
	}
	cL = 8454269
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
	if fT != 23934216 {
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
	cU = Fn25517(m, ab)
	a = m.M
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if fY != 0 {
		goto b4
	}
	cV = 8454269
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
func Fn26147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, ec, b, a2, ed, u, cb, q, ee, r, W, cc, cd, ce, a3, X int32
	var a4, a5, a6, Y, Z, aa, p, ab, o, a7, cf, a8, a9, ac, cg, am int32
	var c, G, ch, ci, ef, eg, an, cj, ck, cl, ba, v, ao, cm, eh, ap int32
	var ei, bb, aq, cn, bc, ar, ej, bd, as, ek, be, at, el, bf, au, co int32
	var bg, av, em, aw, cp, en, ad, cq, bh, ax, cr, bi, ay, cs, eo, bj int32
	var ep, eq, er, az, f, e, k, l, n, K, es, ct, cu, cv, cw, aA int32
	var et, eu, cx, cy, cz, ev, cA, N, ew, cB, cC, cD, O, ex, aB, ey int32
	var bk, bl, cE, cF, aC, cG, cH, cI, cJ, ez, cK, aD, cL, cM, cN, ae int32
	var eA, cO, cP, cQ, cR, bm, eB, P, eC, cS, eD, eE, af, eF, aE, eG int32
	var eH, cT, cU, cV, eI, cW, ag, eJ, cX, cY, cZ, Q, eK, aF, eL, bn int32
	var bo, c0, c1, aG, c2, c3, bp, aH, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, bq, eM, dd, d, j, g, h, i, eN, de, eO, eP, eQ, eR, eS int32
	var br, bs, eT, eU, eV, eW, D, bt, df, bu, dg, aI, eX, eY, aJ, R int32
	var dh, bv, H, aK, bw, bx, by, eZ, bz, bA, aL, bB, bC, bD, bE, bF int32
	var e0, bG, bH, bI, aM, bJ, aN, aO, aP, aQ, S, ah, w, di, dj, bK int32
	var dk, bL, e1, bM, dl, dm, dn, do, dp, dq, x, dr, y, e2, ds, e3 int32
	var dt, e4, du, e5, dv, e6, dw, e7, dx, e8, dy, e9, aR, dz, fa, L int32
	var E, I, F, dA, dB, dC, bN, dD, fb, aS, bO, bP, dE, fc, dF, bQ int32
	var fd, T, dG, dH, fe, dI, ff, ai, dJ, dK, fg, z, dL, dM, fh, dN int32
	var bR, fi, dO, bS, fj, fk, aT, fl, dP, dQ, fm, U, dR, bT, dS, J int32
	var aU, bU, bV, bW, fn, bX, bY, aV, bZ, b0, b1, b2, b3, fo, b4, b5 int32
	var b6, aW, b7, aX, aY, aZ, a0, V, aj, A, dT, dU, b8, dV, b9, fp int32
	var ca, dW, dX, dY, dZ, d0, d1, B, d2, C, fq, d3, fr, d4, fs, d5 int32
	var ft, d6, fu, d7, fv, d8, fw, d9, fx, a1, ea, eb, fy, s, t, ak int32
	_, _, _, _, _ = ep, eq, er, ew, eA
	al = 0
	ec = m.G0
	b = ec - 32
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ee
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	W = r + 54
	cc = b + 17
	cd = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if cd == al {
		goto H
	}
	if uint32(cb) < uint32(u) {
		goto I
	}
H:
	ce = 0
J:
	X = ce
	a5 = al
	Y = al
	aa = cd
	ab = ed
	a7 = cb
	a8 = al
	a3 = X
	a4 = a5
	a6 = Y
	Z = aa
	p = ab
	o = a7
	cf = a8
m:
	if a3 == 0 {
		goto K
	}
	if uint32(a2) <= uint32(p) {
		goto L
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if cg&64512 == 56320 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	s = p
	t = o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	m.G0 = b + 32
	return
I:
	ce = 1
	goto J
d:
	X = 0
	a5 = dM
	Y = ad
	aa = c
	ab = G
	a7 = ak
	a8 = F
	a3 = X
	a4 = a5
	a6 = Y
	Z = aa
	p = ab
	o = a7
	cf = a8
	goto m
c:
	dA = L >> 31
	dB = 0
	dC = b + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+58)))
	if bN != 1 {
		aS = dB
		bO = bN
		bP = dC
		goto n
	}
	if E != 0 {
		aS = dB
		bO = bN
		bP = dC
		goto n
	}
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+58)) = uint8(dD)
	fb = 15
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(fb)
	aS = 1
	bO = dD
	bP = cc
n:
	dE = E + W
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if fc == I&255 {
		goto N
	}
	dF = base.I32_extend8_s(I)
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(dF)+uint32(_consts[114]))))
	if bQ != 0 {
		goto O
	}
P:
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(I)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+58)))
	T = aS + bQ
	dG = fd
	dH = 0
Q:
	if dG&255 == E {
		ai = T
		goto o
	}
	if E == 1 {
		goto R
	}
	ff = 19995
	*(*uint16)(unsafe.Add(a, uint32(b+16+T))) = uint16(ff)
	ai = T + 2
o:
	dJ = b + 16 + ai
	if L^dA-dA == 1 {
		goto S
	}
	dK = 8
	fg = F<<(uint(dK)%32) | int32(uint32(F&65280)>>(uint(dK)%32))
	*(*uint16)(unsafe.Add(a, uint32(dJ))) = uint16(fg)
	z = ai + 2
T:
	switch c - 10 {
	case 0, 3:
		goto U
	default:
		dM = dH
	}
V:
	switch z - 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
Y:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	U = b + 16
	dR = b + 28
	bT = b + 24
	if uint32(c) < 65536 {
		goto Z
	}
	dS = -2
aa:
	J = *(*int32)(unsafe.Add(a, uint32(dR)))
	if bT == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aU == 0 {
		goto p
	}
	if z <= 0 {
		goto ab
	}
	if uint32(J) < uint32(u) {
		goto ac
	}
	aX = U
	aY = J
	aZ = z
	a0 = aU
g:
	*(*int32)(unsafe.Add(a, uint32(bT))) = a0
	V = aX
	aj = aY
	A = aZ
e:
	*(*int32)(unsafe.Add(a, uint32(dR))) = aj
	if 0 < A {
		goto ad
	}
ae:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fy <= 0 {
		ak = eb
		goto d
	}
	s = G
	t = eb
	goto b
q:
	L = 1
	E = 0
	I = K
	F = c
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = p
	t = o
	goto b
r:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eN {
		s = p
		t = o
		goto b
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r)+58)))
	if de == 0 {
		goto ag
	}
ah:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if eP == 0 {
		s = p
		t = o
		goto b
	}
	if uint32(p) < uint32(a2) {
		s = p
		t = o
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if eQ != 0 {
		s = p
		t = o
		goto b
	}
	if de == 0 {
		goto ai
	}
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+58)) = uint8(eR)
	eS = 15
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(eS)
	br = cc
	bs = 1
aj:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eT != 0 {
		goto ak
	}
	D = bs
al:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	df = p - bt
	bu = df >> 1
	if bu <= 0 {
		goto am
	}
	dg = 1
	aI = bu - dg
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bt+aI<<(uint(dg)%32)))))
	if eX&64512 != 56320 {
		aJ = aI
		goto h
	}
	if aI != 0 {
		goto an
	}
ao:
	aJ = bu - 2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	R = b + 16
	dh = b + 28
	bv = b + 24
	H = *(*int32)(unsafe.Add(a, uint32(dh)))
	if bv == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aK == 0 {
		goto s
	}
	if D <= 0 {
		goto ap
	}
	if uint32(H) < uint32(u) {
		goto aq
	}
	aN = R
	aO = H
	aP = D
	aQ = aK
i:
	*(*int32)(unsafe.Add(a, uint32(bv))) = aQ
	S = aN
	ah = aO
	w = aP
f:
	*(*int32)(unsafe.Add(a, uint32(dh))) = ah
	if 0 < w {
		goto ar
	}
as:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = p
	t = fa
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = Z
	goto r
t:
	if 31 < c {
		goto u
	}
	if int32(1)<<(uint(c)%32)&134266880 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	s = G
	t = o
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 0
	am = a6
	c = Z<<10 + cg - 56613888
	G = p + 2
	goto t
at:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	s = a9
	t = o
	goto b
K:
	if uint32(a2) <= uint32(p) {
		goto r
	}
	if uint32(u) <= uint32(o) {
		goto af
	}
	a9 = p + 2
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ac&63488 != 55296 {
		goto au
	}
	if ac&1024 != 0 {
		goto at
	}
	X = 1
	Y = a4
	aa = ac
	ab = a9
	a3 = X
	a6 = Y
	Z = aa
	p = ab
	goto m
au:
	am = a4
	c = ac
	G = a9
	goto t
u:
	if am == 0 {
		goto av
	}
	if am <= 0 {
		goto aw
	}
	ad = am
v:
	cq = 128
	bh = c >> 10
	ax = c & 15
	cr = int32(65536) << (uint(ax) % 32)
	bi = int32(uint32(c)>>4) & 63
	ay = c - 65377
	cs = 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(q)+35)))
	bj = 0
	ep = base.B2i32(uint32(c-57344) < 6400)
	eq = base.B2i32(131071 < uint32(c-983040))
	er = base.B2i32(62 < uint32(ay))
	az = cs
	f = bj
	e = eo
	k = bj
	l = bj
	n = cf
ax:
	K = int32(*(*int8)(unsafe.Add(a, uint32(az+b+5))))
	switch K & 255 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	default:
	case 8:
		goto aD
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r+K<<2)))
	if 65536 <= c {
		goto aE
	}
aF:
	eH = *(*int32)(unsafe.Add(a, uint32(aE)+188))
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	cU = 2
	cV = 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(cT+bh<<(uint(cV)%32)))))
	cW = *(*int32)(unsafe.Add(a, uint32(cT+bi<<(uint(cU)%32)+eI<<(uint(cU)%32))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(eH+cW<<5&2097120+ax<<(uint(cV)%32)))))
	eJ = base.B2i32(uint32(ag) < 256)
	if cW&cr != 0 {
		goto aG
	}
	if e&255 != 0 {
		goto w
	}
	if uint32(c-57344) < 6400 {
		goto w
	}
	if 131071 < uint32(c-983040) {
		goto j
	}
w:
	if ag == 0 {
		goto j
	}
	if uint32(ag) < 256 {
		goto aH
	}
	cX = -2
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	c2 = cX
aJ:
	c3 = -2
	if c2 != c3 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	if f != 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	bp = c3
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K != 7 {
		goto aK
	}
	if 23901 < uint32((aH+24159)&65534) {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	if 93 < uint32((aH+95)&254) {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	c4 = aH - 32896
	if c4 == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	c5 = 0
	c6 = 7
	c7 = c4
aL:
	d = bp
	j = c5
	g = 0
	h = c6
	i = c7
a:
	if az < ad {
		goto aM
	}
aN:
	if d != 0 {
		L = d
		E = g
		I = h
		F = i
		goto c
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	s = G
	t = o
	goto b
av:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+64))
	ci = 1
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<(uint(ci)%32))+uint32(_consts[115]))))
	if uint32(ch-3) <= uint32(ci) {
		goto aO
	}
	an = 0
aP:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+54)))
	*(*uint8)(unsafe.Add(a, uint32(b+6+an))) = uint8(cj)
	ck = an + 1
	cl = ef & base.I32_rotl(int32(-2), cj) & -257
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r)+56)))
	if ba != 0 {
		goto aQ
	}
	v = cl
	ao = ck
aR:
	cm = v & 65535
	if v&1 != 0 {
		goto aS
	}
	ap = ao
aT:
	if cm&8 != 0 {
		goto aU
	}
	bb = cm
	aq = ap
aV:
	if bb&2 != 0 {
		goto aW
	}
	bc = bb
	ar = aq
aX:
	if bc&16 != 0 {
		goto aY
	}
	bd = bc
	as = ar
aZ:
	if bd&4 != 0 {
		goto a0
	}
	be = bd
	at = as
a1:
	if be&32 != 0 {
		goto a2
	}
	bf = be
	au = at
a3:
	if bf&64 != 0 {
		goto a4
	}
	bg = bf
	av = au
a5:
	if bg&128 != 0 {
		goto a6
	}
	aw = av
	cp = bg
a7:
	if cp&256 == 0 {
		ad = aw
		goto v
	}
	en = 8
	*(*uint8)(unsafe.Add(a, uint32(b+6+aw))) = uint8(en)
	ad = aw + 1
	goto v
aO:
	eg = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(eg)
	an = 1
	goto aP
aQ:
	*(*uint8)(unsafe.Add(a, uint32(b+6+ck))) = uint8(ba)
	v = cl & base.I32_rotl(int32(-2), ba)
	ao = an | 2
	goto aR
aS:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(b+6+ao))) = uint8(eh)
	ap = ao + 1
	goto aT
aU:
	ei = 3
	*(*uint8)(unsafe.Add(a, uint32(b+6+ap))) = uint8(ei)
	bb = v & 65535
	aq = ap + 1
	goto aV
aW:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b+6+aq))) = uint8(cn)
	bc = v & 65535
	ar = aq + cn
	goto aX
aY:
	ej = 4
	*(*uint8)(unsafe.Add(a, uint32(b+6+ar))) = uint8(ej)
	bd = v & 65535
	as = ar + 1
	goto aZ
a0:
	ek = 2
	*(*uint8)(unsafe.Add(a, uint32(b+6+as))) = uint8(ek)
	be = v & 65535
	at = as + 1
	goto a1
a2:
	el = 5
	*(*uint8)(unsafe.Add(a, uint32(b+6+at))) = uint8(el)
	bf = v & 65535
	au = at + 1
	goto a3
a4:
	co = 6
	*(*uint8)(unsafe.Add(a, uint32(b+co+au))) = uint8(co)
	bg = v & 65535
	av = au + 1
	goto a5
a6:
	em = 7
	*(*uint8)(unsafe.Add(a, uint32(b+6+av))) = uint8(em)
	aw = av + 1
	cp = v & 65535
	goto a7
k:
	if bq == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	if e&255 == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	if 62 < uint32(ay) {
		goto a8
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(cs)%32))+uint32(_consts[116]))))
	dd = 0
	d = -2
	j = dd
	g = dd
	h = 4
	i = eM
	goto a
y:
	if eF|base.B2i32(f == 0) != 1 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	db = af & 255
	if uint32(db) < 160 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	dc = 2
	d = da
	j = 0
	g = dc
	h = dc
	i = db - 128
	goto a
z:
	da = -1
	goto y
A:
	L = 1
	E = 0
	I = c8
	F = c9
	goto c
a9:
	if base.B2i32(c == 8254) == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	c8 = 3
	c9 = 126
	goto A
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 65536 <= c {
		goto ba
	}
bb:
	P = 1
	eC = *(*int32)(unsafe.Add(a, uint32(bm)+188))
	cS = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cS+bh<<(uint(P)%32)))))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(cS+bi<<(uint(P)%32)+eD<<(uint(P)%32)))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(eC+ax<<(uint(P)%32)+eE<<(uint(P)%32)))))
	eF = base.B2i32(3839 < uint32(af))
	if 3839 < uint32(af) {
		da = P
		goto y
	}
	if e&255 != 0 {
		goto bc
	}
	if 3072 <= uint32(af) {
		goto z
	}
	d = f
	j = 0
	g = k
	h = l
	i = n
	goto a
aC:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if 65536 <= c {
		goto bd
	}
be:
	eu = *(*int32)(unsafe.Add(a, uint32(aA)+188))
	cx = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	cy = 2
	cz = 1
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(cx+bh<<(uint(cz)%32)))))
	cA = *(*int32)(unsafe.Add(a, uint32(cx+bi<<(uint(cy)%32)+ev<<(uint(cy)%32))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(eu+cA<<5&2097120+ax<<(uint(cz)%32)))))
	ew = base.B2i32(uint32(N) < 256)
	if cA&cr != 0 {
		goto bf
	}
	if e&255 != 0 {
		goto B
	}
	if uint32(c-57344) < 6400 {
		goto B
	}
	if 131071 < uint32(c-983040) {
		goto l
	}
B:
	if N == 0 {
		goto l
	}
	if uint32(N) < 256 {
		goto bg
	}
	cB = -2
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	cG = cB
bi:
	cH = -2
	cI = base.B2i32(f == 0)
	if cG != cH {
		bq = cI
		goto k
	}
	if f != 0 {
		bq = cI
		goto k
	}
	cJ = cH
bj:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cK = cJ
	aD = ez
bk:
	if 61436 < uint32(aD) {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	cL = aD & 65280
	if uint32(cL) < 40705 {
		goto bl
	}
	cM = -45056
bm:
	cN = (cM + cL) << 1
	ae = aD & 255
	eA = base.B2i32(uint32(ae) < 159)
	if uint32(ae) < 159 {
		goto bn
	}
	cO = cN
bo:
	if uint32(ae) < 127 {
		goto bp
	}
	cP = -32
bq:
	if uint32(ae) < 159 {
		goto br
	}
	cQ = -126
bs:
	cR = 0
	d = cK
	j = cR
	g = cR
	h = 4
	i = cO | (ae + cQ)
	goto a
aB:
	if base.B2i32(127 < uint32(c)) == 0 {
		goto bt
	}
	if base.B2i32(c == 165) == 0 {
		goto a9
	}
	c8 = K
	c9 = 92
	goto A
aD:
	if 62 < uint32(ay) {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(r)+64))
	switch es - 3 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
az:
	if base.B2i32(uint32(c-160) < 96) == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	L = 1
	E = 2
	I = K
	F = c - cq
	goto c
ay:
	if base.B2i32(c < cq) == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	goto q
bv:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cv&252 == 4 {
		goto bw
	}
	cw = cv
bx:
	L = 1
	E = 0
	I = cw
	F = c - 65216
	goto c
bu:
	ct = 8
	*(*uint8)(unsafe.Add(a, uint32(r)+55)) = uint8(ct)
	cu = 1
	L = cu
	E = cu
	I = ct
	F = c - 65344
	goto c
bw:
	cw = 3
	goto bx
bt:
	if c == 92 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	if base.B2i32(c == 126) == 0 {
		goto q
	}
	d = f
	j = e
	g = k
	h = l
	i = n
	goto a
by:
	cD = 2
	O = 0
	ex = m.G0
	aB = ex - 16
	m.G0 = aB
	ey = Fn26181(m, cC, c, O, O, O, O, aB+12, base.I32_extend8_s(e), 1)
	a = m.M
	if ey < cD {
		aC = O
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bl = int32(uint32(bk)>>24) & 31
	if 3 < uint32(bl) {
		aC = O
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bk & 16777215
	cE = 0
	if bk < cE {
		goto bz
	}
	cF = cE - bl
bA:
	aC = cF
C:
	m.G0 = aB + 16
	if aC == 2 {
		cJ = cD
		goto bj
	}
	cG = aC
	goto bi
D:
	bq = base.B2i32(f == 0)
	goto k
l:
	cC = *(*int32)(unsafe.Add(a, uint32(aA)+224))
	if cC != 0 {
		goto by
	}
	goto D
bd:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+201)))
	if et&1 == 0 {
		goto l
	}
	goto be
bf:
	if uint32(N) < 256 {
		goto D
	}
	cK = 2
	aD = N
	goto bk
bg:
	cB = -1
	goto bh
bz:
	cF = bl
	goto bA
bl:
	cM = -28672
	goto bm
bn:
	cO = cN - 256
	goto bo
bp:
	cP = -31
	goto bq
br:
	cQ = cP
	goto bs
ba:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+201)))
	if eB&1 == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	goto bb
bc:
	if uint32(af) <= 2047 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	goto z
j:
	cY = *(*int32)(unsafe.Add(a, uint32(aE)+224))
	if cY == 0 {
		d = f
		j = e
		g = k
		h = l
		i = n
		goto a
	}
	cZ = 2
	Q = 0
	eK = m.G0
	aF = eK - 16
	m.G0 = aF
	eL = Fn26181(m, cY, c, Q, Q, Q, Q, aF+12, base.I32_extend8_s(e), 1)
	a = m.M
	if eL < cZ {
		aG = Q
		goto E
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bo = int32(uint32(bn)>>24) & 31
	if 3 < uint32(bo) {
		aG = Q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bn & 16777215
	c0 = 0
	if bn < c0 {
		goto bB
	}
	c1 = c0 - bo
bC:
	aG = c1
E:
	m.G0 = aF + 16
	if aG == 2 {
		bp = cZ
		goto x
	}
	c2 = aG
	goto aJ
aE:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+201)))
	if eG&1 == 0 {
		goto j
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	if eJ == 0 {
		bp = 2
		goto x
	}
	d = f
	j = e
	g = k
	h = l
	i = n
	goto a
aH:
	cX = -1
	goto aI
bB:
	c1 = bo
	goto bC
aK:
	c5 = 0
	c6 = K
	c7 = aH
	goto aL
a8:
	d = 0
	j = e
	g = k
	h = l
	i = n
	goto a
aM:
	if d <= 0 {
		az = az + 1
		f = d
		e = j
		k = g
		l = h
		n = i
		goto ax
	}
	goto aN
ag:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eO == 0 {
		s = p
		t = o
		goto b
	}
	goto ah
ai:
	br = b + 16
	bs = 0
	goto aj
ak:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(br)+2)) = uint8(eV)
	eW = int32(*(*uint16)(unsafe.Add(a, _consts[118])))
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(eW)
	D = bs + 3
	goto al
am:
	aJ = -1
	goto h
an:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bt+df-4))))
	if eY&64512 != 55296 {
		aJ = aI
		goto h
	}
	goto ao
aq:
	bC = R
	bD = D
	bE = H
	bF = aK
bD:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(e0)
	*(*int32)(unsafe.Add(a, uint32(bF))) = aJ
	bG = 1
	bH = bD - bG
	bI = bF + 4
	aM = bE + bG
	bJ = bC + bG
	if uint32(bD) < 2 {
		aN = bJ
		aO = aM
		aP = bH
		aQ = bI
		goto i
	}
	if uint32(aM) < uint32(u) {
		bC = bJ
		bD = bH
		bE = aM
		bF = bI
		goto bD
	}
	aN = bJ
	aO = aM
	aP = bH
	aQ = bI
	goto i
s:
	if D <= 0 {
		goto bE
	}
	if uint32(u) <= uint32(H) {
		goto bF
	}
	bw = R
	bx = D
	by = H
bG:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(eZ)
	bz = 1
	bA = bx - bz
	aL = by + bz
	bB = bw + bz
	if uint32(bx) < 2 {
		S = bB
		ah = aL
		w = bA
		goto f
	}
	if uint32(aL) < uint32(u) {
		bw = bB
		bx = bA
		by = aL
		goto bG
	}
	S = bB
	ah = aL
	w = bA
	goto f
ap:
	aN = R
	aO = H
	aP = D
	aQ = aK
	goto i
bE:
	S = R
	ah = H
	w = D
	goto f
bF:
	S = R
	ah = H
	w = D
	goto f
ar:
	if q == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+63)) = uint8(w)
	di = q + 76
	dj = w & 7
	if dj == 0 {
		goto bH
	}
	bK = S
	dk = dj
	bL = di
bI:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(e1)
	bM = 1
	dl = bL + bM
	dm = bK + bM
	dn = dk - bM
	if dn != 0 {
		bK = dm
		dk = dn
		bL = dl
		goto bI
	}
	do = dm
	dp = dl
	dq = w & -8
bJ:
	if uint32(w) < 8 {
		goto F
	}
	x = do
	dr = dq + 8
	y = dp
bK:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(e2)
	ds = 1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(x+ds))))
	*(*uint8)(unsafe.Add(a, uint32(y+ds))) = uint8(e3)
	dt = 2
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(x+dt))))
	*(*uint8)(unsafe.Add(a, uint32(y+dt))) = uint8(e4)
	du = 3
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(x+du))))
	*(*uint8)(unsafe.Add(a, uint32(y+du))) = uint8(e5)
	dv = 4
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(x+dv))))
	*(*uint8)(unsafe.Add(a, uint32(y+dv))) = uint8(e6)
	dw = 5
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+dw))))
	*(*uint8)(unsafe.Add(a, uint32(y+dw))) = uint8(e7)
	dx = 6
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(x+dx))))
	*(*uint8)(unsafe.Add(a, uint32(y+dx))) = uint8(e8)
	dy = 7
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(x+dy))))
	*(*uint8)(unsafe.Add(a, uint32(y+dy))) = uint8(e9)
	aR = 8
	dz = dr - aR
	if aR < dz {
		x = x + aR
		dr = dz
		y = y + aR
		goto bK
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto as
bH:
	do = S
	dp = di
	dq = w
	goto bJ
N:
	T = aS
	dG = bO
	dH = ad
	goto Q
O:
	base.MemoryCopy(m, bP, dF*6+24280288, bQ)
	goto P
R:
	fe = 14
	*(*uint8)(unsafe.Add(a, uint32(b+16+T))) = uint8(fe)
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+58)) = uint8(dI)
	ai = T + dI
	goto o
S:
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(F)
	z = ai + 1
	goto T
U:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+56)) = uint8(dL)
	dM = dL
	goto V
X:
	bS = o + 2
	if uint32(u) < uint32(bS) {
		goto Y
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(fk)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == 0 {
		goto bL
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) < 65536 {
		goto bM
	}
	dP = -2
bN:
	dQ = (G-fl)>>1 + dP
	*(*int32)(unsafe.Add(a, uint32(aT))) = dQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT + 8
	ak = bS
	goto d
W:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fh)
	dN = o + 1
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bR == 0 {
		ak = dN
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = (G-fi)>>(uint(dO)%32) - dO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR + 4
	ak = dN
	goto d
bL:
	ak = bS
	goto d
bM:
	dP = -1
	goto bN
Z:
	dS = -1
	goto aa
ac:
	b0 = U
	b1 = z
	b2 = J
	b3 = aU
bO:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(fo)
	*(*int32)(unsafe.Add(a, uint32(b3))) = (G-fm)>>1 + dS
	b4 = 1
	b5 = b1 - b4
	b6 = b3 + 4
	aW = b2 + b4
	b7 = b0 + b4
	if uint32(b1) < 2 {
		aX = b7
		aY = aW
		aZ = b5
		a0 = b6
		goto g
	}
	if uint32(aW) < uint32(u) {
		b0 = b7
		b1 = b5
		b2 = aW
		b3 = b6
		goto bO
	}
	aX = b7
	aY = aW
	aZ = b5
	a0 = b6
	goto g
p:
	if z <= 0 {
		goto bP
	}
	if uint32(u) <= uint32(J) {
		goto bQ
	}
	bU = U
	bV = z
	bW = J
bR:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(fn)
	bX = 1
	bY = bV - bX
	aV = bW + bX
	bZ = bU + bX
	if uint32(bV) < 2 {
		V = bZ
		aj = aV
		A = bY
		goto e
	}
	if uint32(aV) < uint32(u) {
		bU = bZ
		bV = bY
		bW = aV
		goto bR
	}
	V = bZ
	aj = aV
	A = bY
	goto e
ab:
	aX = U
	aY = J
	aZ = z
	a0 = aU
	goto g
bP:
	V = U
	aj = J
	A = z
	goto e
bQ:
	V = U
	aj = J
	A = z
	goto e
ad:
	if q == 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+63)) = uint8(A)
	dT = q + 76
	dU = A & 7
	if dU == 0 {
		goto bS
	}
	b8 = V
	dV = dU
	b9 = dT
bT:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fp)
	ca = 1
	dW = b9 + ca
	dX = b8 + ca
	dY = dV - ca
	if dY != 0 {
		b8 = dX
		dV = dY
		b9 = dW
		goto bT
	}
	dZ = dX
	d0 = dW
	d1 = A & -8
bU:
	if uint32(A) < 8 {
		goto G
	}
	B = dZ
	d2 = d1 + 8
	C = d0
bV:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(fq)
	d3 = 1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(B+d3))))
	*(*uint8)(unsafe.Add(a, uint32(C+d3))) = uint8(fr)
	d4 = 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(B+d4))))
	*(*uint8)(unsafe.Add(a, uint32(C+d4))) = uint8(fs)
	d5 = 3
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(B+d5))))
	*(*uint8)(unsafe.Add(a, uint32(C+d5))) = uint8(ft)
	d6 = 4
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(B+d6))))
	*(*uint8)(unsafe.Add(a, uint32(C+d6))) = uint8(fu)
	d7 = 5
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(B+d7))))
	*(*uint8)(unsafe.Add(a, uint32(C+d7))) = uint8(fv)
	d8 = 6
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(B+d8))))
	*(*uint8)(unsafe.Add(a, uint32(C+d8))) = uint8(fw)
	d9 = 7
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(B+d9))))
	*(*uint8)(unsafe.Add(a, uint32(C+d9))) = uint8(fx)
	a1 = 8
	ea = d2 - a1
	if a1 < ea {
		B = B + a1
		d2 = ea
		C = C + a1
		goto bV
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto ae
bS:
	dZ = V
	d0 = dT
	d1 = A
	goto bU
}
func Fn27498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, aK, aV, aW, X, Y, Z, aa, ab, ac, ad, c, bC, bD, b, aX int32
	var bE, R, d, e, f, aq, aL, aY, bF, C, D, g, h, i, aM, ae int32
	var q, bG, aZ, bH, a0, E, r, bI, a1, bJ, a2, F, s, bK, a3, bL int32
	var a4, G, t, bM, a5, bN, a6, u, H, bO, a7, bP, a8, v, I, bQ int32
	var a9, bR, ba, w, J, bS, bb, bT, bc, x, K, bU, bd, bV, be, y int32
	var L, bW, aN, bX, bf, z, N, bY, aO, bZ, bg, A, O, b0, aP, b1 int32
	var bh, B, P, b2, aQ, b3, bi, Q, S, b4, aR, b5, bj, U, W, b6 int32
	var aS, b7, bk, af, ag, b8, aT, b9, bl, bm, ca, bn, ar, j, k, l int32
	var as, n, o, p, T, at, V, au, ah, av, aw, ai, ax, ay, aj, az int32
	var aA, ak, aB, aC, al, aD, aE, am, an, aF, aU, ao, cb, aG, cc, aH int32
	var cd, aI, ce, aJ, cf, cg, bo, bp, ch, ci, bq, br, cj, ck, bs, bt int32
	var cl, cm, bu, bv, cn, co, bw, bx, cp, cq, by, bz, cr, cs, bA, bB int32
	var ct, cu int32
	var cv, cw, cx, cy int64
	ap = 0
	for {
		aK = *(*int32)(unsafe.Add(a, uint32(l1+ap)))
		aV = 8
		*(*int32)(unsafe.Add(a, uint32(l2+ap))) = int32(uint32((aK^base.I32_rotr(aK, int32(16)))&-16711936)>>(uint(aV)%32)) ^ base.I32_rotr(aK, aV)
		aW = ap + 4
		if aW != 64 {
			ap = aW
			continue
		}
		break
		break
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cy
	X = l3 + 20
	Y = l3 + 24
	Z = l3 + 16
	aa = l3 + 28
	ab = l3 + 12
	ac = l3 + 4
	ad = l3 + 8
	c = -192
	for {
		bC = *(*int32)(unsafe.Add(a, uint32(aa)))
		bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
		b = l2 + c
		aX = b + 192
		bE = *(*int32)(unsafe.Add(a, uint32(aX)))
		R = *(*int32)(unsafe.Add(a, uint32(Z)))
		d = 26
		e = 21
		f = 7
		aq = *(*int32)(unsafe.Add(a, uint32(X)))
		aL = *(*int32)(unsafe.Add(a, uint32(Y)))
		aY = bC + (bD + (bE + (base.I32_rotl(R, d) ^ base.I32_rotl(R, e) ^ base.I32_rotl(R, f))) + (R&(aq^aL) ^ aL))
		bF = *(*int32)(unsafe.Add(a, uint32(ab)))
		C = aY + bF
		*(*int32)(unsafe.Add(a, uint32(ab))) = C
		D = *(*int32)(unsafe.Add(a, uint32(l3)))
		g = 30
		h = 19
		i = 10
		aM = *(*int32)(unsafe.Add(a, uint32(ad)))
		ae = *(*int32)(unsafe.Add(a, uint32(ac)))
		q = base.I32_rotl(D, g) ^ base.I32_rotl(D, h) ^ base.I32_rotl(D, i) + aY + ((aM|ae)&D | aM&ae)
		*(*int32)(unsafe.Add(a, uint32(aa))) = q
		bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
		aZ = b + 196
		bH = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a0 = bG + (bH + (aL + (aq ^ C&(aq^R)) + (base.I32_rotl(C, d) ^ base.I32_rotl(C, e) ^ base.I32_rotl(C, f))))
		E = aM + a0
		*(*int32)(unsafe.Add(a, uint32(ad))) = E
		r = q&(D|ae) | D&ae + a0 + (base.I32_rotl(q, g) ^ base.I32_rotl(q, h) ^ base.I32_rotl(q, i))
		*(*int32)(unsafe.Add(a, uint32(Y))) = r
		bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
		a1 = b + 200
		bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
		a2 = bI + (aq + bJ) + (R ^ E&(R^C)) + (base.I32_rotl(E, d) ^ base.I32_rotl(E, e) ^ base.I32_rotl(E, f))
		F = ae + a2
		*(*int32)(unsafe.Add(a, uint32(ac))) = F
		s = r&(q|D) | q&D + (base.I32_rotl(r, g) ^ base.I32_rotl(r, h) ^ base.I32_rotl(r, i)) + a2
		*(*int32)(unsafe.Add(a, uint32(X))) = s
		bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
		a3 = b + 204
		bL = *(*int32)(unsafe.Add(a, uint32(a3)))
		a4 = bK + (R + bL) + (F&(E^C) ^ C) + (base.I32_rotl(F, d) ^ base.I32_rotl(F, e) ^ base.I32_rotl(F, f))
		G = D + a4
		*(*int32)(unsafe.Add(a, uint32(l3))) = G
		t = s&(q|r) | q&r + (base.I32_rotl(s, g) ^ base.I32_rotl(s, h) ^ base.I32_rotl(s, i)) + a4
		*(*int32)(unsafe.Add(a, uint32(Z))) = t
		bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
		a5 = b + 208
		bN = *(*int32)(unsafe.Add(a, uint32(a5)))
		a6 = bM + (bN + C) + (G&(E^F) ^ E) + (base.I32_rotl(G, d) ^ base.I32_rotl(G, e) ^ base.I32_rotl(G, f))
		u = a6 + (t&(s|r) | s&r + (base.I32_rotl(t, g) ^ base.I32_rotl(t, h) ^ base.I32_rotl(t, i)))
		*(*int32)(unsafe.Add(a, uint32(ab))) = u
		H = q + a6
		*(*int32)(unsafe.Add(a, uint32(aa))) = H
		bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
		a7 = b + 212
		bP = *(*int32)(unsafe.Add(a, uint32(a7)))
		a8 = bO + (bP + E) + (H&(G^F) ^ F) + (base.I32_rotl(H, d) ^ base.I32_rotl(H, e) ^ base.I32_rotl(H, f))
		v = a8 + (u&(s|t) | s&t + (base.I32_rotl(u, g) ^ base.I32_rotl(u, h) ^ base.I32_rotl(u, i)))
		*(*int32)(unsafe.Add(a, uint32(ad))) = v
		I = a8 + r
		*(*int32)(unsafe.Add(a, uint32(Y))) = I
		bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
		a9 = b + 216
		bR = *(*int32)(unsafe.Add(a, uint32(a9)))
		ba = bQ + (bR + F) + (I&(G^H) ^ G) + (base.I32_rotl(I, d) ^ base.I32_rotl(I, e) ^ base.I32_rotl(I, f))
		w = ba + (v&(t|u) | t&u + (base.I32_rotl(v, g) ^ base.I32_rotl(v, h) ^ base.I32_rotl(v, i)))
		*(*int32)(unsafe.Add(a, uint32(ac))) = w
		J = s + ba
		*(*int32)(unsafe.Add(a, uint32(X))) = J
		bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
		bb = b + 220
		bT = *(*int32)(unsafe.Add(a, uint32(bb)))
		bc = bS + (bT + G) + (J&(I^H) ^ H) + (base.I32_rotl(J, d) ^ base.I32_rotl(J, e) ^ base.I32_rotl(J, f))
		x = bc + (w&(v|u) | v&u + (base.I32_rotl(w, g) ^ base.I32_rotl(w, h) ^ base.I32_rotl(w, i)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = x
		K = t + bc
		*(*int32)(unsafe.Add(a, uint32(Z))) = K
		bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
		bd = b + 224
		bV = *(*int32)(unsafe.Add(a, uint32(bd)))
		be = bU + (bV + H) + (K&(I^J) ^ I) + (base.I32_rotl(K, d) ^ base.I32_rotl(K, e) ^ base.I32_rotl(K, f))
		y = be + (x&(v|w) | v&w + (base.I32_rotl(x, g) ^ base.I32_rotl(x, h) ^ base.I32_rotl(x, i)))
		*(*int32)(unsafe.Add(a, uint32(aa))) = y
		L = u + be
		*(*int32)(unsafe.Add(a, uint32(ab))) = L
		bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
		aN = b + 228
		bX = *(*int32)(unsafe.Add(a, uint32(aN)))
		bf = bW + (bX + I) + (L&(K^J) ^ J) + (base.I32_rotl(L, d) ^ base.I32_rotl(L, e) ^ base.I32_rotl(L, f))
		z = bf + (y&(x|w) | x&w + (base.I32_rotl(y, g) ^ base.I32_rotl(y, h) ^ base.I32_rotl(y, i)))
		*(*int32)(unsafe.Add(a, uint32(Y))) = z
		N = v + bf
		*(*int32)(unsafe.Add(a, uint32(ad))) = N
		bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
		aO = b + 232
		bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
		bg = bY + (J + bZ) + (N&(K^L) ^ K) + (base.I32_rotl(N, d) ^ base.I32_rotl(N, e) ^ base.I32_rotl(N, f))
		A = bg + (z&(x|y) | x&y + (base.I32_rotl(z, g) ^ base.I32_rotl(z, h) ^ base.I32_rotl(z, i)))
		*(*int32)(unsafe.Add(a, uint32(X))) = A
		O = w + bg
		*(*int32)(unsafe.Add(a, uint32(ac))) = O
		b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
		aP = b + 236
		b1 = *(*int32)(unsafe.Add(a, uint32(aP)))
		bh = b0 + b1 + K + (O&(N^L) ^ L) + (base.I32_rotl(O, d) ^ base.I32_rotl(O, e) ^ base.I32_rotl(O, f))
		B = bh + (A&(y|z) | y&z + (base.I32_rotl(A, g) ^ base.I32_rotl(A, h) ^ base.I32_rotl(A, i)))
		*(*int32)(unsafe.Add(a, uint32(Z))) = B
		P = x + bh
		*(*int32)(unsafe.Add(a, uint32(l3))) = P
		b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
		aQ = b + 240
		b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
		bi = b2 + b3 + L + (P&(N^O) ^ N) + (base.I32_rotl(P, d) ^ base.I32_rotl(P, e) ^ base.I32_rotl(P, f))
		Q = bi + (B&(A|z) | A&z + (base.I32_rotl(B, g) ^ base.I32_rotl(B, h) ^ base.I32_rotl(B, i)))
		*(*int32)(unsafe.Add(a, uint32(ab))) = Q
		S = y + bi
		*(*int32)(unsafe.Add(a, uint32(aa))) = S
		b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
		aR = b + 244
		b5 = *(*int32)(unsafe.Add(a, uint32(aR)))
		bj = b4 + b5 + N + (S&(P^O) ^ O) + (base.I32_rotl(S, d) ^ base.I32_rotl(S, e) ^ base.I32_rotl(S, f))
		U = bj + (Q&(A|B) | A&B + (base.I32_rotl(Q, g) ^ base.I32_rotl(Q, h) ^ base.I32_rotl(Q, i)))
		*(*int32)(unsafe.Add(a, uint32(ad))) = U
		W = z + bj
		*(*int32)(unsafe.Add(a, uint32(Y))) = W
		b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
		aS = b + 248
		b7 = *(*int32)(unsafe.Add(a, uint32(aS)))
		bk = b6 + b7 + O + (W&(P^S) ^ P) + (base.I32_rotl(W, d) ^ base.I32_rotl(W, e) ^ base.I32_rotl(W, f))
		af = bk + (U&(Q|B) | Q&B + (base.I32_rotl(U, g) ^ base.I32_rotl(U, h) ^ base.I32_rotl(U, i)))
		*(*int32)(unsafe.Add(a, uint32(ac))) = af
		ag = A + bk
		*(*int32)(unsafe.Add(a, uint32(X))) = ag
		b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
		aT = b + 252
		b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
		bl = b8 + b9 + P + (ag&(S^W) ^ S) + (base.I32_rotl(ag, d) ^ base.I32_rotl(ag, e) ^ base.I32_rotl(ag, f))
		bm = bl + (af&(U|Q) | U&Q + (base.I32_rotl(af, g) ^ base.I32_rotl(af, h) ^ base.I32_rotl(af, i)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = bm
		*(*int32)(unsafe.Add(a, uint32(Z))) = B + bl
		if c != 0 {
			ca = *(*int32)(unsafe.Add(a, uint32(aX)))
			bn = *(*int32)(unsafe.Add(a, uint32(aN)))
			ar = *(*int32)(unsafe.Add(a, uint32(aS)))
			j = 15
			k = 13
			l = 10
			as = *(*int32)(unsafe.Add(a, uint32(aZ)))
			n = 25
			o = 14
			p = 3
			T = ca + (bn + (base.I32_rotl(ar, j) ^ base.I32_rotl(ar, k) ^ int32(uint32(ar)>>(uint(l)%32)))) + (base.I32_rotl(as, n) ^ base.I32_rotl(as, o) ^ int32(uint32(as)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+256))) = T
			at = *(*int32)(unsafe.Add(a, uint32(aO)))
			V = *(*int32)(unsafe.Add(a, uint32(aT)))
			au = *(*int32)(unsafe.Add(a, uint32(a1)))
			ah = as + at + (base.I32_rotl(V, j) ^ base.I32_rotl(V, k) ^ int32(uint32(V)>>(uint(l)%32))) + (base.I32_rotl(au, n) ^ base.I32_rotl(au, o) ^ int32(uint32(au)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+260))) = ah
			av = *(*int32)(unsafe.Add(a, uint32(aP)))
			aw = *(*int32)(unsafe.Add(a, uint32(a3)))
			ai = au + (av + (base.I32_rotl(T, j) ^ base.I32_rotl(T, k) ^ int32(uint32(T)>>(uint(l)%32)))) + (base.I32_rotl(aw, n) ^ base.I32_rotl(aw, o) ^ int32(uint32(aw)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+264))) = ai
			ax = *(*int32)(unsafe.Add(a, uint32(aQ)))
			ay = *(*int32)(unsafe.Add(a, uint32(a5)))
			aj = aw + (ax + (base.I32_rotl(ah, j) ^ base.I32_rotl(ah, k) ^ int32(uint32(ah)>>(uint(l)%32)))) + (base.I32_rotl(ay, n) ^ base.I32_rotl(ay, o) ^ int32(uint32(ay)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+268))) = aj
			az = *(*int32)(unsafe.Add(a, uint32(aR)))
			aA = *(*int32)(unsafe.Add(a, uint32(a7)))
			ak = ay + (az + (base.I32_rotl(ai, j) ^ base.I32_rotl(ai, k) ^ int32(uint32(ai)>>(uint(l)%32)))) + (base.I32_rotl(aA, n) ^ base.I32_rotl(aA, o) ^ int32(uint32(aA)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+272))) = ak
			aB = *(*int32)(unsafe.Add(a, uint32(aS)))
			aC = *(*int32)(unsafe.Add(a, uint32(a9)))
			al = aA + (aB + (base.I32_rotl(aj, j) ^ base.I32_rotl(aj, k) ^ int32(uint32(aj)>>(uint(l)%32)))) + (base.I32_rotl(aC, n) ^ base.I32_rotl(aC, o) ^ int32(uint32(aC)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+276))) = al
			aD = *(*int32)(unsafe.Add(a, uint32(bb)))
			aE = *(*int32)(unsafe.Add(a, uint32(bd)))
			am = aD + T + (base.I32_rotl(al, j) ^ base.I32_rotl(al, k) ^ int32(uint32(al)>>(uint(l)%32))) + (base.I32_rotl(aE, n) ^ base.I32_rotl(aE, o) ^ int32(uint32(aE)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+284))) = am
			an = aC + (V + (base.I32_rotl(ak, j) ^ base.I32_rotl(ak, k) ^ int32(uint32(ak)>>(uint(l)%32)))) + (base.I32_rotl(aD, n) ^ base.I32_rotl(aD, o) ^ int32(uint32(aD)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+280))) = an
			aF = bn + (base.I32_rotl(at, n) ^ base.I32_rotl(at, o) ^ int32(uint32(at)>>(uint(p)%32))) + ai + (base.I32_rotl(am, j) ^ base.I32_rotl(am, k) ^ int32(uint32(am)>>(uint(l)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+292))) = aF
			aU = *(*int32)(unsafe.Add(a, uint32(aN)))
			ao = ah + aE + (base.I32_rotl(an, j) ^ base.I32_rotl(an, k) ^ int32(uint32(an)>>(uint(l)%32))) + (base.I32_rotl(aU, n) ^ base.I32_rotl(aU, o) ^ int32(uint32(aU)>>(uint(p)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+288))) = ao
			cb = *(*int32)(unsafe.Add(a, uint32(aP)))
			aG = cb + (ak + (base.I32_rotl(ax, n) ^ base.I32_rotl(ax, o) ^ int32(uint32(ax)>>(uint(p)%32)))) + (base.I32_rotl(aF, j) ^ base.I32_rotl(aF, k) ^ int32(uint32(aF)>>(uint(l)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+300))) = aG
			cc = *(*int32)(unsafe.Add(a, uint32(aO)))
			aH = cc + (aj + (base.I32_rotl(av, n) ^ base.I32_rotl(av, o) ^ int32(uint32(av)>>(uint(p)%32)))) + (base.I32_rotl(ao, j) ^ base.I32_rotl(ao, k) ^ int32(uint32(ao)>>(uint(l)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+296))) = aH
			cd = *(*int32)(unsafe.Add(a, uint32(aQ)))
			aI = cd + (al + (base.I32_rotl(az, n) ^ base.I32_rotl(az, o) ^ int32(uint32(az)>>(uint(p)%32)))) + (base.I32_rotl(aH, j) ^ base.I32_rotl(aH, k) ^ int32(uint32(aH)>>(uint(l)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+304))) = aI
			ce = *(*int32)(unsafe.Add(a, uint32(aR)))
			aJ = ce + (an + (base.I32_rotl(aB, n) ^ base.I32_rotl(aB, o) ^ int32(uint32(aB)>>(uint(p)%32)))) + (base.I32_rotl(aG, j) ^ base.I32_rotl(aG, k) ^ int32(uint32(aG)>>(uint(l)%32)))
			*(*int32)(unsafe.Add(a, uint32(b+308))) = aJ
			*(*int32)(unsafe.Add(a, uint32(b+312))) = ar + (base.I32_rotl(V, n) ^ base.I32_rotl(V, o) ^ int32(uint32(V)>>(uint(p)%32))) + am + (base.I32_rotl(aI, j) ^ base.I32_rotl(aI, k) ^ int32(uint32(aI)>>(uint(l)%32)))
			cf = *(*int32)(unsafe.Add(a, uint32(aT)))
			*(*int32)(unsafe.Add(a, uint32(b+316))) = cf + (ao + (base.I32_rotl(T, n) ^ base.I32_rotl(T, o) ^ int32(uint32(T)>>(uint(p)%32)))) + (base.I32_rotl(aJ, j) ^ base.I32_rotl(aJ, k) ^ int32(uint32(aJ)>>(uint(l)%32)))
			c = c - -64
			continue
		}
		break
		break
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg + bm
	bo = 4
	bp = l0 + bo
	ch = *(*int32)(unsafe.Add(a, uint32(bp)))
	ci = *(*int32)(unsafe.Add(a, uint32(l3+bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ch + ci
	bq = 8
	br = l0 + bq
	cj = *(*int32)(unsafe.Add(a, uint32(br)))
	ck = *(*int32)(unsafe.Add(a, uint32(l3+bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cj + ck
	bs = 12
	bt = l0 + bs
	cl = *(*int32)(unsafe.Add(a, uint32(bt)))
	cm = *(*int32)(unsafe.Add(a, uint32(l3+bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cl + cm
	bu = 16
	bv = l0 + bu
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	co = *(*int32)(unsafe.Add(a, uint32(l3+bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + co
	bw = 20
	bx = l0 + bw
	cp = *(*int32)(unsafe.Add(a, uint32(bx)))
	cq = *(*int32)(unsafe.Add(a, uint32(l3+bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cp + cq
	by = 24
	bz = l0 + by
	cr = *(*int32)(unsafe.Add(a, uint32(bz)))
	cs = *(*int32)(unsafe.Add(a, uint32(l3+by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cr + cs
	bA = 28
	bB = l0 + bA
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	cu = *(*int32)(unsafe.Add(a, uint32(l3+bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + cu
	return
}
