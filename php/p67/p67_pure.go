//go:build !arm64 && !amd64

package p67

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p66"
	"unsafe"
)

func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d0, ak, bg, d1, d2, d3, bh, d4, al, am, bi, bj, bk, s, d5 int32
	var bl, d6, d7, d8, bm, d9, an, ao, bn, bo, bp, D, ea, eb, bq, ec int32
	var ed, br, ap, bs, ee, ef, bt, eg, eh, E, bu, ei, ej, ek, bv, el int32
	var aq, ar, bw, bx, by, F, em, en, eo, ep, as, eq, bz, at, bA, bB int32
	var i, au, c, av, bC, er, aw, bD, es, bE, bF, bG, bH, ax, et, j int32
	var G, H, ay, az, eu, bI, bJ, k, aA, I, t, bK, ev, ew, ex, ey int32
	var g, l, ez, eA, aB, bL, bM, bN, aC, J, n, K, bO, aD, eB, bP int32
	var bQ, eC, bR, eD, L, bS, eE, eF, eG, bT, eH, aE, aF, bU, bV, bW int32
	var N, eI, eJ, eK, eL, bX, bY, d, e, O, bZ, u, aG, eM, eN, b int32
	var b0, aH, v, aI, P, f, b1, b2, Q, w, b3, o, R, b4, aJ, b5 int32
	var p, b6, b7, q, eO, b8, eP, b9, eQ, ca, eR, aK, cb, aL, cc, cd int32
	var ce, cf, cg, aM, ch, aN, ci, cj, aO, eS, ck, cl, cm, cn, aP, co int32
	var aQ, cp, r, aR, S, x, cq, T, aS, aT, cr, cs, eT, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, U, y, V, aU, cC, W, aV, aW, cD, cE int32
	var eU, cF, cG, cH, cI, cJ, cK, cL, cM, X, cN, cO, cP, h, Y, cQ int32
	var Z, cR, eV, eW, cS, eX, eY, cT, cU, eZ, e0, z, cV, aX, e1, cW int32
	var aY, cX, cY, e2, cZ, e3, c0, aZ, c1, c2, c3, c4, A, aa, c5, B int32
	var e4, c6, e5, e6, c7, ab, c8, ac, c9, da, db, ad, a0, e7, dc, dd int32
	var a1, e8, de, df, dg, dh, ae, di, e9, dj, dk, dl, af, dm, dn, do int32
	var fa, fb, dp, dq, a2, dr, fc, ds, dt, fd, a3, fe, a4, a5, ff, fg int32
	var du, dv, dw, a6, dx, dy, dz, dA, dB, a7, a8, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, a9, fh, ba, bb, dN, dO, fi, dP, fj, ag int32
	var dQ, fk, dR, ah, dS, bc, fl, ai, dT, fm, fn, fo, dU, fp, bd, be int32
	var dV, dW, dX, aj, dY, dZ, fq, fr, fs, bf, ft int32
	C = 0
	d0 = m.G0
	ak = d0 - 32
	m.G0 = ak
	bg = 1
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == d1 {
		s = bg
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = d2 + d3
	if bh == 0 {
		s = bg
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = d4
	am = bh - 1
p:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bj = base.B2i32(bi == 0)
	if bi != 0 {
		s = bj
		goto c
	}
	bk = 1
	if am != 0 {
		al = al + bk
		am = am - bk
		goto p
	}
	s = bj
c:
	if s != 0 {
		goto a
	}
	Fn890(m, l2)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	bl = 1
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == d6 {
		D = bl
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = d7 + d8
	if bm == 0 {
		D = bl
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = d9
	ao = bm - 1
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bo = base.B2i32(bn == 0)
	if bn != 0 {
		D = bo
		goto d
	}
	bp = 1
	if ao != 0 {
		an = an + bp
		ao = ao - bp
		goto q
	}
	D = bo
d:
	if D != 0 {
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = 0
	ec = Fn876(m, l1, ea, eb, bq)
	a = m.M
	if ec == bq {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = as + eq
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = bB + l3 + as
	au = C
	c = C
	av = i
s:
	bC = au + bA
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if er == 0 {
		goto t
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if es == 0 {
		goto u
	}
	j = bz
	G = at
v:
	if uint32(c+i) < uint32(j) {
		goto e
	}
	H = j - 1
	if H == 0 {
		k = C
		goto j
	}
	ay = G
	az = C
w:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ay+H))))
	if eu != 0 {
		k = az
		goto j
	}
	bI = 1
	bJ = az + bI
	if H != bJ {
		ay = ay - bI
		az = bJ
		goto w
	}
	k = H
j:
	aA = 1
	I = i - j + c
	t = I + aA
	if uint32(t) <= uint32(l3) {
		goto x
	}
	bK = as + bB - j + c + aA
y:
	ev = Fn889(m, bK, l3)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ev
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ex + ey + c
	l = j - k
	if l != 1 {
		goto k
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ez != 1 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	if uint32(t) <= uint32(l3) {
		goto z
	}
	J = aB
A:
	if uint32(t) < uint32(g) {
		goto B
	}
	n = g
C:
	if n != 0 {
		goto D
	}
E:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(n) < uint32(bO) {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bR + (n + J) - (eD + bO + bR)
G:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	bS = 1
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	if L == eE {
		N = bS
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bT = eF + eG
	if bT == 0 {
		N = bS
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aE = eH
	aF = bT - 1
H:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bV = base.B2i32(bU == 0)
	if bU != 0 {
		N = bV
		goto f
	}
	bW = 1
	if aF != 0 {
		aE = aE + bW
		aF = aF - bW
		goto H
	}
	N = bV
f:
	if N != 0 {
		goto I
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(eJ)+16)) = base.B2i32(eK != eL)
a:
	m.G0 = ak + 32
	return s ^ 1
b:
	return 0
e:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf
	ft = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ft + 1
	goto a
r:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(br) < uint32(l3) {
		goto J
	}
	ap = l3
K:
	bs = Fn889(m, ed, ap)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = ef + ap
	if bt != 0 {
		goto L
	}
M:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	bu = 1
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	if E == ei {
		F = bu
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(E)))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bv = ej + ek
	if bv == 0 {
		F = bu
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aq = el
	ar = bv - 1
N:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bx = base.B2i32(bw == 0)
	if bw != 0 {
		F = bx
		goto g
	}
	by = 1
	if ar != 0 {
		aq = aq + by
		ar = ar - by
		goto N
	}
	F = bx
g:
	if F != 0 {
		goto O
	}
	en = *(*int32)(unsafe.Add(a, uint32(l2)))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(en)+16)) = base.B2i32(eo != ep)
	goto a
J:
	ap = br
	goto K
L:
	eg = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, eg, eh, bt)
	goto M
O:
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(em)+16)) = 0
	goto a
t:
	aw = 1
	bD = c - aw
	if i+bD != 0 {
		au = au + aw
		c = bD
		av = av - aw
		goto s
	}
	goto e
u:
	bE = bz
	bF = at
P:
	bG = 1
	bH = bE - bG
	ax = bF + bG
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if et == 0 {
		bE = bH
		bF = ax
		goto P
	}
	j = bH
	G = ax
	goto v
x:
	bK = aA
	goto y
k:
	bX = 3
	bY = 2
	d = int32(uint32(l+bX) >> (uint(bY) % 32))
	e = i - k + c
	O = int32(uint32(e+bX) >> (uint(bY) % 32))
	bZ = O - d
	u = bZ + 1
	aG = d + O + u
	if 9 <= uint32(aG) {
		goto Q
	}
	b = ak
R:
	b0 = av - k
	if uint32(g) < uint32(b0) {
		goto S
	}
	aH = b0
T:
	v = i - (aH + k) + c
	if 4 <= uint32(v) {
		goto U
	}
	P = v
	f = b
V:
	b1 = 2
	b2 = int32(uint32(I+4) >> (uint(b1) % 32))
	Q = bA + aH + (c ^ -1)
	w = e - v
	if P != 0 {
		goto W
	}
	co = Q
	aQ = w
	cp = f
X:
	r = O<<(uint(b1)%32) + b
	if aQ != 0 {
		goto Y
	}
Z:
	if uint32(u) < uint32(b2) {
		goto aa
	}
	cB = b2
ab:
	U = r + d<<2
	if l == 0 {
		goto l
	}
	y = l
	V = G + l - 1
	aU = 0
ac:
	cC = 4
	if uint32(cC) <= uint32(y) {
		goto ad
	}
	W = y
ae:
	if uint32(y) <= 3 {
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V-3)))
	cJ = 983055
	cK = int32(uint32(cI)>>8)&cJ + cI&cJ*10
	cL = cK&255*100 + int32(uint32(cK)>>16)
ag:
	*(*int32)(unsafe.Add(a, uint32(r+aU<<2))) = cL
	cM = y - W
	if cM != 0 {
		y = cM
		V = V - W
		aU = aU + 1
		goto ac
	}
	if d != 1 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if O != 1 {
		goto ah
	}
ai:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)))
	e0 = base.I32_div_u_s(eZ, X)
	*(*int32)(unsafe.Add(a, uint32(U))) = e0
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(a4)))
	fg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	du = 1
	dv = a5 + ff + fg - du
	dw = cB - du
	if dw != 0 {
		goto aj
	}
	a9 = dv
ak:
	if uint32(a5) <= uint32(a9) {
		goto al
	}
am:
	if 9 <= uint32(aG) {
		goto an
	}
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if fk != 0 {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(dR) < 2 {
		goto h
	}
	ah = dQ + 1
	dS = dR
ap:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ah
	bc = dS - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bc
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if fl != 0 {
		goto h
	}
	if 2 <= uint32(bc) {
		ah = ah + 1
		dS = bc
		goto ap
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	dT = 1
	fm = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai == fm {
		aj = dT
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ai)))
	fo = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dU = fn + fo
	if dU == 0 {
		aj = dT
		goto i
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bd = fp
	be = dU - 1
aq:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	dW = base.B2i32(dV == 0)
	if dV != 0 {
		aj = dW
		goto i
	}
	dX = 1
	if be != 0 {
		bd = bd + dX
		be = be - dX
		goto aq
	}
	aj = dW
i:
	if aj != 0 {
		goto ar
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(fq)+16)) = base.B2i32(fr != fs)
	goto a
z:
	bL = l3 + 1
	bM = I + 2
	if uint32(bM) < uint32(bL) {
		goto as
	}
	bN = bM
at:
	aC = bN - t
	if aC != 0 {
		goto au
	}
av:
	J = aC + aB
	goto A
as:
	bN = bL
	goto at
au:
	base.MemoryFill(m, aB, int32(0), aC)
	goto av
B:
	n = t
	goto C
D:
	base.MemoryCopy(m, J, bC, n)
	goto E
F:
	aD = n
aw:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+J))) = uint8(eB)
	bP = aD + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	eC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(bP) < uint32(eC) {
		aD = bP
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 0
	goto G
I:
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(eI)+16)) = 0
	goto a
Q:
	eM = Fn9488(m, aG, 4, 0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto b
	}
	b = eM
	goto R
S:
	aH = g
	goto T
U:
	aI = v & -4
	if aI != 0 {
		goto ax
	}
ay:
	P = v & 3
	f = aI + b
	goto V
ax:
	base.MemoryFill(m, b, int32(0), aI)
	goto ay
W:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	o = 4 - P
	if uint32(o) < uint32(w) {
		goto az
	}
	R = w
aA:
	if w == 0 {
		aP = Q
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[2])))
	if 4 <= uint32(R) {
		goto aB
	}
	ce = b4
	cf = b3
	cg = Q
aC:
	if uint32(g) < uint32(e) {
		goto aD
	}
	aM = e
aE:
	if uint32(aM) < uint32(o) {
		goto aF
	}
	ch = o
aG:
	aN = ce
	ci = cf
	cj = 0 - ch&3
	aO = cg
aH:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	ck = aN*eS + ci
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	cl = 1
	cm = aO - cl
	cn = cj + cl
	if cn != 0 {
		aN = aN * 10
		ci = ck
		cj = cn
		aO = cm
		goto aH
	}
	aP = cm
n:
	co = aP
	aQ = w - R
	cp = f + 4
	goto X
az:
	R = o
	goto aA
aB:
	if uint32(g) < uint32(e) {
		goto aI
	}
	aJ = e
aJ:
	if uint32(aJ) < uint32(o) {
		goto aK
	}
	b5 = o
aL:
	p = b4
	b6 = 0
	b7 = b5 & -4
	q = Q
aM:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	b8 = p*eO + b6
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	eP = int32(*(*int8)(unsafe.Add(a, uint32(q-1))))
	b9 = p*eP*10 + b8
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(q-2))))
	ca = p*eQ*100 + b9
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	eR = int32(*(*int8)(unsafe.Add(a, uint32(q-3))))
	aK = p*eR*1000 + ca
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	cb = 4
	aL = q - cb
	cc = p * 10000
	cd = b7 - cb
	if cd != 0 {
		p = cc
		b6 = aK
		b7 = cd
		q = aL
		goto aM
	}
	if R&3 == 0 {
		aP = aL
		goto n
	}
	ce = cc
	cf = aK
	cg = aL
	goto aC
aI:
	aJ = g
	goto aJ
aK:
	b5 = aJ
	goto aL
aD:
	aM = g
	goto aE
aF:
	ch = aM
	goto aG
Y:
	aR = 0
	S = co
	x = aQ
aN:
	cq = 4
	if uint32(cq) <= uint32(x) {
		goto aO
	}
	T = x
aP:
	if uint32(x) <= 3 {
		goto aQ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S-3)))
	cx = 983055
	cy = int32(uint32(cw)>>8)&cx + cw&cx*10
	cz = cy&255*100 + int32(uint32(cy)>>16)
aR:
	*(*int32)(unsafe.Add(a, uint32(cp+aR<<2))) = cz
	cA = x - T
	if cA != 0 {
		aR = aR + 1
		S = S - T
		x = cA
		goto aN
	}
	goto Z
aO:
	T = cq
	goto aP
aQ:
	aS = 1
	aT = S
	cr = 0
	cs = T
aS:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	ct = aS*eT + cr
	cu = 1
	cv = cs - cu
	if cv != 0 {
		aS = aS * 10
		aT = aT - cu
		cr = ct
		cs = cv
		goto aS
	}
	cz = ct
	goto aR
aa:
	cB = u
	goto ab
l:
	z = d - 1
	cV = z << 2
	aX = r + cV
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	cW = l & 3
	if cW != 0 {
		goto aT
	}
	aY = 4
aU:
	cX = 2
	cY = *(*int32)(unsafe.Add(a, uint32((5-aY)<<(uint(cX)%32))+uint32(_consts[2])))
	e2 = *(*int32)(unsafe.Add(a, uint32(U-8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(cX)%32))+uint32(_consts[3])))
	e3 = base.I32_div_u_s(e2, cZ)
	if u == 0 {
		goto m
	}
	c0 = e3 + e1*cY
	aZ = 0
	c1 = 2
	c2 = d << (uint(c1) % 32)
	c3 = b + (e+3)&-4
	c4 = aZ
	A = aZ
	aa = aZ - c2
aV:
	c5 = (A ^ -1) << 2
	B = r + c5
	e4 = *(*int32)(unsafe.Add(a, uint32(B)))
	c6 = e4 + c4*10000
	e5 = *(*int32)(unsafe.Add(a, uint32(B-4)))
	e6 = base.I32_div_u_s(e5, cZ)
	c7 = c6*cY + e6
	if uint32(c7) < uint32(c0) {
		a3 = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c6
	ab = base.I32_div_u_s(c7, c0)
	c8 = 0
	if z != 0 {
		goto aW
	}
	dh = c8
aX:
	ae = r - c2 - A<<2 + cV
	di = *(*int32)(unsafe.Add(a, uint32(ae)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	dj = e9*ab + dh
	dk = di - dj
	*(*int32)(unsafe.Add(a, uint32(ae))) = dk
	if uint32(dj) <= uint32(di) {
		a3 = ab
		goto o
	}
	dl = 0
	if z != 0 {
		goto aY
	}
	ds = dl
	dt = dk
aZ:
	fd = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fd + (ds + dt)
	a3 = ab - 1
o:
	*(*int32)(unsafe.Add(a, uint32(c5+(U+u<<(uint(c1)%32))))) = a3
	fe = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	if A != bZ {
		c4 = fe
		A = A + 1
		aa = aa - 4
		goto aV
	}
	goto m
ad:
	W = cC
	goto ae
af:
	aV = 1
	aW = V
	cD = 0
	cE = W
a0:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	cF = aV*eU + cD
	cG = 1
	cH = cE - cG
	if cH != 0 {
		aV = aV * 10
		aW = aW - cG
		cD = cF
		cE = cH
		goto a0
	}
	cL = cF
	goto ag
ah:
	cN = 3
	cO = e + cN
	cP = int32(uint32(cO) >> 2)
	h = b + cO&-4 - 8
	Y = b + cP<<(uint(cN)%32)
	cQ = cP - d
a1:
	Z = h + 4
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(cR) < uint32(X) {
		goto a2
	}
	cS = base.I32_div_u_s(cR, X)
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	eX = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = eY + (eX-X*cS)*10000
a3:
	cT = 4
	cU = cQ - 1
	if cU != 0 {
		h = h - cT
		Y = Y - cT
		cQ = cU
		goto a1
	}
	goto ai
a2:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	eW = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(h))) = eV + eW*10000
	goto a3
aT:
	aY = cW
	goto aU
aW:
	ac = c3
	c9 = c8
	da = z
a4:
	db = ac + aa
	ad = *(*int32)(unsafe.Add(a, uint32(db)))
	a0 = 10000
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dc = e7*ab + c9
	dd = base.I32_div_u_s(dc, a0)
	a1 = dc - dd*a0
	e8 = base.B2i32(uint32(ad) < uint32(a1))
	if uint32(ad) < uint32(a1) {
		goto a5
	}
	de = ad
a6:
	*(*int32)(unsafe.Add(a, uint32(db))) = de - a1
	df = dd + e8
	dg = da - 1
	if dg != 0 {
		ac = ac + 4
		c9 = df
		da = dg
		goto a4
	}
	dh = df
	goto aX
a5:
	de = ad + a0
	goto a6
aY:
	af = c3
	dm = dl
	dn = z
a7:
	do = af + aa
	fa = *(*int32)(unsafe.Add(a, uint32(do)))
	fb = *(*int32)(unsafe.Add(a, uint32(af)))
	dp = fa + (fb + dm)
	dq = 10000
	a2 = base.I32_div_u_s(dp, dq)
	*(*int32)(unsafe.Add(a, uint32(do))) = dp - a2*dq
	dr = dn - 1
	if dr != 0 {
		af = af + 4
		dm = a2
		dn = dr
		goto a7
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ae)))
	ds = a2
	dt = fc
	goto aZ
aj:
	a6 = 2
	dx = e + 3
	dy = 1
	dz = int32(uint32(I+4) >> (uint(a6) % 32))
	dA = int32(uint32(dx)>>(uint(a6)%32)) - d + dy
	if uint32(dz) < uint32(dA) {
		goto a8
	}
	dB = dA
a9:
	a7 = dv
	a8 = b + d<<(uint(a6)%32) + dx&-4
	dC = dy - dB
ba:
	dD = *(*int32)(unsafe.Add(a, uint32(a8)))
	dE = 100
	dF = base.I32_div_u_s(dD, dE)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dD-dF*dE)+uint32(_consts[4]))))
	dH = 4
	dI = 3855
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(a7-3))) = (dG<<(uint(dH)%32)|dG)&dI<<16 | (dJ<<(uint(dH)%32)|dJ)&dI
	dK = 4
	dL = a7 - dK
	dM = dC + 1
	if dM != 0 {
		a7 = dL
		a8 = a8 + dK
		dC = dM
		goto ba
	}
	a9 = dL
	goto ak
a8:
	dB = dz
	goto a9
al:
	fh = *(*int32)(unsafe.Add(a, uint32(U+dw<<2)))
	ba = a9
	bb = fh
bb:
	dN = 10
	dO = base.I32_div_u_s(bb, dN)
	fi = bb - dO*dN
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(fi)
	dP = ba - 1
	if uint32(a5) <= uint32(dP) {
		ba = dP
		bb = dO
		goto bb
	}
	goto am
an:
	Fn9438(m, b)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	goto ao
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(dY)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = dZ
	goto a
}
func Fn2087(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c8, g, b, c9, aS, da, d, db, dc, dd, af, B, v, de, df int32
	var aT, dg, dh, aU, aV, aW, t, ag, aX, aY, di, aZ, dj, a0, dk, dl int32
	var a1, dm, a2, dn, do, dp, a3, a4, ah, dq, dr, ds, dt, du, dv, C int32
	var a5, dw, a6, dx, a7, dy, dz, e, o, dA, dB, dC, dD, dE, dF, f int32
	var dG, dH, a8, dI, a9, dJ, dK, dL, dM, ba, dN, dO, bb, ai, bc, dP int32
	var dQ, dR, l, bd, be, bf, aj, bg, bh, bi, bj, bk, D, bl, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, bm, ak, d1, bn, d2, d3, d4, bo, d5 int32
	var d6, h, u, d7, d8, w, bp, al, bq, d9, ea, eb, ec, br, ed, ee int32
	var bs, n, E, bt, am, bu, bv, bw, i, bx, by, x, bz, an, ef, eg int32
	var eh, bA, y, r, ei, ej, ek, F, el, bB, em, bC, p, ao, ap, en int32
	var bD, eo, G, bE, bF, aq, ar, H, as, bG, I, ep, eq, er, es, J int32
	var bH, K, bI, bJ, et, eu, ev, ew, ex, ey, bK, bL, bM, bN, bO, bP int32
	var s, bQ, ez, L, bR, bS, eA, bT, eB, bU, eC, at, bV, N, bW, eD int32
	var bX, eE, j, bY, eF, bZ, eG, b0, eH, eI, eJ, b1, eK, b2, eL, b3 int32
	var eM, b4, eN, eO, eP, eQ, b5, b6, O, au, eR, eS, eT, b7, eU, eV int32
	var av, b8, aw, eW, b9, ax, eX, eY, ay, ca, cb, cc, eZ, c, cd, P int32
	var e0, e1, e2, ce, Q, az, cf, cg, R, S, ch, e3, e4, ci, cj, ck int32
	var cl, e5, aA, cm, cn, e6, co, T, aB, e7, cp, U, aC, cq, e8, e9 int32
	var aD, cr, cs, fa, aE, ct, cu, cv, V, fb, fc, cw, aF, aG, W, aH int32
	var cx, fd, fe, cy, z, cz, cA, ff, fg, fh, fi, cB, cC, fj, aI, cD int32
	var cE, fk, fl, cF, aJ, X, cG, A, cH, aK, fm, cI, fn, fo, fp, fq int32
	var fr, fs, ft, cJ, cK, fu, aL, cL, cM, fv, k, cN, Y, fw, fx, fy int32
	var cO, Z, aM, cP, cQ, aa, ab, cR, fz, fA, cS, cT, cU, cV, fB, aN int32
	var cW, cX, fC, cY, ac, aO, fD, cZ, ad, aP, c0, fE, fF, aQ, c1, c2 int32
	var fG, aR, c3, c4, c5, fH, c6, fI, c7, fJ, fK, fL, fM, ae int32
	var fN, fO, fP int64
	_ = ex
	q = 0
	c8 = m.G0
	g = c8 - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	if l0 == q {
		ae = q
		goto i
	}
	b = Fn9497(m, 52)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if b == 0 {
		ae = q
		goto i
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aS)
	da = m.G0
	d = da - 96
	m.G0 = d
	db = Fn2053(m, d - -64, 18, l0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db <= 17 {
		goto u
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(af)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+66)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(v)
	de = int32(*(*uint16)(unsafe.Add(a, uint32(d)+67)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+69)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = df
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aT)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+76)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+78)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(t)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+81)))
	aX = ag & 15
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aX)
	aY = 1
	di = int32(uint32(ag)>>4) & aY
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(di)
	aZ = -1
	dj = int32(uint32(ag^aZ)>>5) & aY
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(dj)
	if aW != 0 {
		goto v
	}
	a0 = aV
w:
	if a0 == 0 {
		goto x
	}
	if 2 <= uint32(B) {
		goto y
	}
	if 11 < uint32(v) {
		goto q
	}
	a1 = int32(1) << (uint(v) % 32)
	if a1&514 == 0 {
		goto z
	}
	if B != 1 {
		goto j
	}
	if t != 8 {
		goto j
	}
	a2 = aT - 15
	if 17 < uint32(a2) {
		goto j
	}
	if int32(1)<<(uint(a2)%32)&131587 != 0 {
		goto g
	}
j:
	Fn2104(m, 4, 9321369, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
d:
	C = -1
k:
	m.G0 = d + 96
	if C < 0 {
		goto A
	}
	dz = m.G0
	e = dz - 16
	m.G0 = e
	o = -1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dC = Fn2084(m, dA, dB)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != 0 {
		j = o
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = dE * dF
	dG = Fn2084(m, f, 4)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		j = o
		goto c
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a8
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dI == a8 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 <= 0 {
		j = o
		goto c
	}
	dJ = Fn2084(m, a9, 4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != 0 {
		j = o
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = Fn9497(m, dM<<2)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	if ba == 0 {
		j = o
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dO <= 0 {
		goto l
	}
	bb = int32(uint32(dL+7) >> 3)
	ai = 0
	bc = 0
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	dP = Fn2053(m, e+8, bb, l0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != bb {
		goto C
	}
	l = e + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	be = e + 12
	switch bd - 15 {
	case 0, 1:
		goto D
	default:
		bm = 0
	case 9:
		goto E
	case 17:
		goto F
	}
G:
	ak = bm
r:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d1+ai))) = ak
	bn = bc + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bn < d2 {
		ai = ai + 4
		bc = bn
		goto B
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d3 == 0 {
		goto l
	}
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(d4)
l:
	bo = Fn9497(m, f<<2)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	if bo == 0 {
		j = o
		goto c
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 253 <= uint32((d6-12)&255) {
		goto H
	}
	if f <= 0 {
		goto m
	}
	bz = f
	an = 0
I:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eg = Fn2089(m, l0, b, ef+an)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg < 0 {
		j = o
		goto c
	}
	bA = bz - 1
	if bA != 0 {
		bz = bA
		an = an + 4
		goto I
	}
m:
	y = m.G0
	r = y + -64
	m.G0 = r
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if ei == 0 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ej == 0 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ek == 0 {
		goto b
	}
	F = Fn2055(m, l0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if F < 0 {
		goto b
	}
	bB = Fn2046(m, l0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if bB == -1 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(bB)
	bC = 1
	p = 2
	ao = bC
	ap = y + -32 | bC
J:
	en = base.I32_div_u_s(ao, int32(26))
	bD = Fn2046(m, l0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if bD == -1 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(en*-26+r+p+31))) = uint8(bD)
	G = 1
	bE = p + G
	if bE != G {
		p = bE
		ao = ao + G
		ap = ap + G
		goto J
	}
b:
	m.G0 = r - -64
	j = 1
c:
	m.G0 = e + 16
	if j < 0 {
		goto L
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = Fn2107(m, eI, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b1
	if b1 == 0 {
		goto M
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if eO != 0 {
		goto N
	}
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < b5 {
		goto P
	}
Q:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if eZ != 0 {
		goto R
	}
	if cc&255 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cN = 0
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if fw != 0 {
		goto S
	}
	if Y <= 0 {
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cY = Y
	ac = fC
	aO = cN
T:
	if 2 <= ac {
		goto U
	}
	aR = cY
	c3 = ac
V:
	c4 = aO + 1
	if c4 < aR {
		cY = aR
		ac = c3
		aO = c4
		goto T
	}
e:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c5 != 0 {
		goto W
	}
X:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c6 != 0 {
		goto Y
	}
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c7 != 0 {
		goto aa
	}
s:
	Fn9438(m, b)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = fL
i:
	m.G0 = g + 16
	return ae
a:
	return 0
u:
	Fn2103(m, 8616737, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto d
v:
	a0 = aU
	goto w
x:
	Fn2103(m, 9306693, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	C = aZ
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	Fn2104(m, 4, 9302862, d)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto d
g:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = 1
	if af == a3 {
		C = a4
		goto k
	}
	ah = Fn9497(m, af)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	if ah == 0 {
		goto d
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ds = Fn2053(m, ah, dr, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ds == du {
		C = a4
		goto k
	}
	Fn2103(m, 8469738, 0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	Fn2104(m, 4, 9302901, d+16)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto d
ab:
	switch t - 16 {
	case 0, 8:
		goto g
	default:
	case 16:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	Fn2104(m, 4, 9302782, d+32)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto d
z:
	if a1&1028 != 0 {
		goto ab
	}
	if int32(1)<<(uint(v)%32)&2056 == 0 {
		goto q
	}
	if t == 8 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	Fn2104(m, 4, 9302822, d+48)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto d
ac:
	if aX == 8 {
		goto g
	}
	goto ad
f:
	Fn9438(m, b)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ae = q
	goto i
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a5 != 0 {
		goto ae
	}
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a6 != 0 {
		goto ag
	}
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a7 == 0 {
		goto f
	}
	Fn9438(m, a7)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto f
ae:
	Fn9438(m, a5)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto af
ag:
	Fn9438(m, a6)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto ah
C:
	Fn2103(m, 9326027, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	j = o
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bm = dX | ((dY^-1)&254<<23 | dZ<<16 | d0<<8)
	goto G
E:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	ak = dU | (dV<<8 | dW<<16)
	goto r
D:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bg = 31
	bh = base.I32_div_u_s(int32(uint32(aj)>>2)&bg*255, bg)
	if bd == 32 {
		goto ai
	}
	bk = bh << 16
aj:
	D = 31
	bl = 255
	dS = base.I32_div_u_s(int32(uint32(bf|aj<<8)>>5)&D*bl, D)
	dT = base.I32_div_u_s(bf&D*bl, D)
	ak = bk + dS<<8 + dT
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	bi = 0
	if bi <= base.I32_extend8_s(aj) {
		goto ak
	}
	bj = bi
al:
	bk = bh<<16 + bj
	goto aj
ak:
	bj = 2130706432
	goto al
h:
	j = -1
	goto c
H:
	if f <= 0 {
		goto m
	}
	h = 0
am:
	u = Fn2046(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if u == -1 {
		goto an
	}
	w = u & -129
	if f-h <= w {
		goto h
	}
	if u&128 == 0 {
		goto ao
	}
	ed = Fn2089(m, l0, b, e+4)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed < 0 {
		goto h
	}
	if u < 0 {
		x = h
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = (u + 1) & 7
	if E != 0 {
		goto ap
	}
	bv = h
aq:
	if 7 <= uint32(w) {
		goto ar
	}
as:
	x = h + w + 1
n:
	if x < f {
		h = x
		goto am
	}
	goto m
an:
	Fn2103(m, 9326172, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto h
ao:
	if u < 0 {
		x = h
		goto n
	}
	bp = w + 1
	al = h << 2
	bq = bp
at:
	d9 = Fn2089(m, l0, b, e+4)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 < 0 {
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(eb+al))) = ec
	br = bq - 1
	if br != 0 {
		al = al + 4
		bq = br
		goto at
	}
	x = bp + h
	goto n
ap:
	bt = E
	am = bs + h<<2
au:
	*(*int32)(unsafe.Add(a, uint32(am))) = n
	bu = bt - 1
	if bu != 0 {
		bt = bu
		am = am + 4
		goto au
	}
	bv = h + E
	goto aq
ar:
	bw = w - E + 1
	i = bs + bv<<2
av:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i+28))) = n
	*(*int32)(unsafe.Add(a, uint32(i+24))) = n
	*(*int32)(unsafe.Add(a, uint32(i+20))) = n
	*(*int32)(unsafe.Add(a, uint32(i+16))) = n
	*(*int32)(unsafe.Add(a, uint32(i+12))) = n
	bx = 8
	*(*int32)(unsafe.Add(a, uint32(i+bx))) = n
	*(*int32)(unsafe.Add(a, uint32(i+4))) = n
	by = bw - bx
	if by != 0 {
		bw = by
		i = i + 32
		goto av
	}
	goto as
K:
	bF = p - 2
	if uint32(bF) < 25 {
		goto b
	}
	aq = p - 1
	ar = y + -32 + p
	H = 0
	as = p
aw:
	bG = r + H
	I = 26
	ep = base.I32_div_u_s(as, I)
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ep*-26))))
	*(*uint8)(unsafe.Add(a, uint32(bG+1))) = uint8(eq)
	er = base.I32_div_u_s(aq, I)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ap+(H-er*I)))))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(es)
	J = 2
	bH = H + J
	if bH != I {
		aq = aq + J
		ar = ar + J
		H = bH
		as = as + J
		goto aw
	}
	fN = *(*int64)(unsafe.Add(a, uint32(r)+8))
	fO = *(*int64)(unsafe.Add(a, uint32(y+-48)))
	fP = int64(*(*uint16)(unsafe.Add(a, uint32(y+-40))))
	if fN^5283647422714958420|(fO^4993446653322939983)|(fP^46) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if K == 0 {
		goto b
	}
	if uint32(K) < uint32(F) {
		goto b
	}
	if 2147483153 < uint32(K) {
		goto b
	}
	if uint32(F^2147483647) <= uint32(bF) {
		goto b
	}
	bI = K + 494
	bJ = p + F
	if uint32(bJ-27) <= uint32(bI) {
		goto b
	}
	et = Fn2054(m, l0, bI)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		goto b
	}
	ev = Fn2046(m, l0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = Fn2054(m, l0, bJ-1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bK = 1
	bL = ev + bK
	if bK<<(uint(bL)%32)&49 != 0 {
		goto ax
	}
	bM = 0
ay:
	if bM != 0 {
		goto b
	}
	if f <= 0 {
		goto t
	}
	bN = f & 3
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bP = 0
	if 4 <= uint32(f) {
		goto az
	}
	bV = bP
aA:
	N = bO + bV<<2
	bW = bN
aB:
	eD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = eD & 16777215
	bX = bW - 1
	if bX != 0 {
		N = N + 4
		bW = bX
		goto aB
	}
t:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(eE)
	goto b
ax:
	bM = base.B2i32(uint32(bL) <= 5)
	goto ay
az:
	s = bO
	bQ = bP
aC:
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	L = 16777215
	*(*int32)(unsafe.Add(a, uint32(s))) = ez & L
	bR = 4
	bS = s + bR
	eA = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = eA & L
	bT = s + 8
	eB = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = eB & L
	bU = s + 12
	eC = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eC & L
	at = bQ + bR
	if f&2147483644 != at {
		s = s + 16
		bQ = at
		goto aC
	}
	if bN == 0 {
		goto t
	}
	bV = at
	goto aA
L:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bY != 0 {
		goto aD
	}
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bZ != 0 {
		goto aF
	}
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b0 == 0 {
		goto f
	}
	Fn9438(m, b0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto f
aD:
	Fn9438(m, bY)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto aE
aF:
	Fn9438(m, bZ)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aG
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b2 != 0 {
		goto aH
	}
aI:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b3 != 0 {
		goto aJ
	}
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b4 == 0 {
		goto f
	}
	Fn9438(m, b4)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto f
aH:
	Fn9438(m, b2)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto aI
aJ:
	Fn9438(m, b3)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aK
N:
	eP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[6]))) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[7]))) = 1
	goto O
P:
	b6 = b5
	O = q
	au = q
aL:
	eR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < eS {
		goto aM
	}
	ay = b6
	ca = O
aN:
	cb = au + 1
	if cb < ay {
		b6 = ay
		O = ca
		au = cb
		goto aL
	}
	goto Q
aM:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b7 = 2
	eU = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[8])))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+au<<(uint(b7)%32))))
	av = eT + O<<(uint(b7)%32)
	b8 = 0
	aw = eV
aO:
	eW = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = eW
	b9 = 4
	ax = b8 + 1
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ax < eX {
		av = av + b9
		b8 = ax
		aw = aw + b9
		goto aO
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = eY
	ca = ax + O
	goto aN
R:
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cc&255 != 0 {
		goto aP
	}
	cv = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if fb != 0 {
		goto aQ
	}
	if V < 2 {
		goto o
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = V
	aJ = fl
	X = cv
aR:
	if 0 < aJ {
		goto aS
	}
	aL = cF
	cL = aJ
aT:
	cM = X + 1
	fv = base.I32_div_s(aL, int32(2))
	if cM < fv {
		cF = aL
		aJ = cL
		X = cM
		goto aR
	}
o:
	goto e
aP:
	cd = 0
	Fn2094(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if e0 != 0 {
		goto aU
	}
	if P <= 0 {
		goto p
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = P
	T = e6
	aB = cd
aV:
	if 2 <= T {
		goto aW
	}
	aE = co
	ct = T
aX:
	cu = aB + 1
	if cu < aE {
		co = aE
		T = ct
		aB = cu
		goto aV
	}
p:
	goto e
aU:
	if P <= 0 {
		goto p
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	ce = P
	Q = e1
	az = cd
aY:
	if 2 <= Q {
		goto aZ
	}
	aA = ce
	cm = Q
a0:
	cn = az + 1
	if cn < aA {
		ce = aA
		Q = cm
		az = cn
		goto aY
	}
	goto p
aZ:
	cf = 2
	cg = *(*int32)(unsafe.Add(a, uint32(e2+az<<(uint(cf)%32))))
	R = cg
	S = cg + Q<<(uint(cf)%32) - 4
	ch = 0
a1:
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	e4 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e4
	*(*int32)(unsafe.Add(a, uint32(S))) = e3
	ci = 4
	cj = 1
	ck = ch + cj
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ck < cl>>(uint(cj)%32) {
		R = R + ci
		S = S - ci
		ch = ck
		goto a1
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = e5
	cm = cl
	goto a0
aW:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(e7+aB<<2)))
	U = cp + T - 1
	aC = 0
a2:
	cq = aC + cp
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(e9)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(e8)
	aD = 1
	cr = aC + aD
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cr < cs>>(uint(aD)%32) {
		U = U - aD
		aC = cr
		goto a2
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = fa
	ct = cs
	goto aX
aQ:
	if V < 2 {
		goto o
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	aF = V
	aG = fc
	W = cv
a3:
	if 0 < aG {
		goto a4
	}
	aI = aF
	cD = aG
a5:
	cE = W + 1
	fk = base.I32_div_s(aI, int32(2))
	if cE < fk {
		aF = aI
		aG = cD
		W = cE
		goto a3
	}
	goto o
a4:
	aH = 2
	cx = cw + (W^-1)<<(uint(aH)%32)
	fd = *(*int32)(unsafe.Add(a, uint32(cx+aF<<(uint(aH)%32))))
	fe = *(*int32)(unsafe.Add(a, uint32(cw+W<<(uint(aH)%32))))
	cy = 0
	z = cy
	cz = cy
a6:
	cA = z + fe
	ff = *(*int32)(unsafe.Add(a, uint32(cA)))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cx+fg<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+z)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fi
	*(*int32)(unsafe.Add(a, uint32(z+fd))) = ff
	cB = cz + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cB < cC {
		z = z + 4
		cz = cB
		goto a6
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = fj
	cD = cC
	goto a5
aS:
	cG = (X ^ -1) << 2
	A = 0
a7:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 2
	fm = *(*int32)(unsafe.Add(a, uint32(cH+X<<(uint(aK)%32))))
	cI = fm + A
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(cH+fo<<(uint(aK)%32)+cG)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+A))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(fq)
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(fr+fs<<(uint(aK)%32)+cG)))
	*(*uint8)(unsafe.Add(a, uint32(ft+A))) = uint8(fn)
	cJ = A + 1
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cJ < cK {
		A = cJ
		goto a7
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = fu
	cL = cK
	goto aT
S:
	if Y <= 0 {
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	cO = Y
	Z = fx
	aM = cN
a8:
	if 2 <= Z {
		goto a9
	}
	aN = cO
	cW = Z
ba:
	cX = aM + 1
	if cX < aN {
		cO = aN
		Z = cW
		aM = cX
		goto a8
	}
	goto e
a9:
	cP = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(fy+aM<<(uint(cP)%32))))
	aa = cQ
	ab = cQ + Z<<(uint(cP)%32) - 4
	cR = 0
bb:
	fz = *(*int32)(unsafe.Add(a, uint32(aa)))
	fA = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = fA
	*(*int32)(unsafe.Add(a, uint32(ab))) = fz
	cS = 4
	cT = 1
	cU = cR + cT
	cV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cU < cV>>(uint(cT)%32) {
		aa = aa + cS
		ab = ab - cS
		cR = cU
		goto bb
	}
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = fB
	cW = cV
	goto ba
U:
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	cZ = *(*int32)(unsafe.Add(a, uint32(fD+aO<<2)))
	ad = cZ + ac - 1
	aP = 0
bc:
	c0 = aP + cZ
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(fF)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(fE)
	aQ = 1
	c1 = aP + aQ
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c1 < c2>>(uint(aQ)%32) {
		ad = ad - aQ
		aP = c1
		goto bc
	}
	fG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = fG
	c3 = c2
	goto V
W:
	Fn9438(m, c5)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto X
Y:
	Fn9438(m, c6)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto Z
aa:
	Fn9438(m, c7)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, a2, c, ak, al, am, an, a3, ao, a4, a5, ap, aq, ar, a6, a7 int32
	var as, a8, a9, b, ba, g, bb, h, at, bc, v, bd, be, bf, bg, bh int32
	var au, bi, bj, bk, bl, bm, i, bn, bo, w, av, bp, bq, br, bs, x int32
	var bt, bu, bv, bw, bx, aw, by, bz, bA, bB, bC, e, bD, bE, F, G int32
	var H, I, J, ax, bF, p, ay, j, l, y, z, q, bG, bH, bI, az int32
	var bJ, aA, bK, aB, bL, aC, K, n, r, A, aD, L, s, aE, N, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, aF, bU, k, bV, t, u, aG, O, B int32
	var C, P, o, D, Q, R, bW, bX, S, bY, bZ, T, aH, aI, aJ, U int32
	var E, V, aK, aL, b0, b1, aM, aN, aO, W, X, aP, aQ, b2, b3, aR int32
	var aS, Y, Z, aT, aU, b4, b5, aV, aW, aa, ab, b6, ac, f, aX, aY int32
	var aZ, b7, ad, a0, ae, d, b8, af, ag, b9, ah, ca, ai, cb, cc, cd int32
	var aj, ce, cf, cg, ch, ci, cj int32
	a1 = m.G0
	m.G0 = a1 - 32
	a2 = m.G0
	if a2 < 0 {
		goto i
	}
	c = l3
b:
	switch c + 7 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if l2 < bO {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if bP < l2 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if l1 < bQ {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if bR < l1 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if bS != 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+l2<<2)))
	*(*uint8)(unsafe.Add(a, uint32(ci+l1))) = uint8(c)
a:
	cj = m.G0
	m.G0 = cj + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	c = bN
	goto b
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if b == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I32_rem_s(l2, ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = base.I32_rem_s(l1, bb)
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if bc != 0 {
		goto p
	}
	x = 0
	if g < at {
		e = x
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if bt < g {
		e = x
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if h < bu {
		e = x
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if bv < h {
		e = x
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bw != 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+g<<2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+h))))
	e = bC
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if e == bD {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bE != 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+5156+e<<2)))
	c = bM
	goto b
m:
	Fn2116(m, l0, l1, l2)
	a = m.M
	goto a
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if ap == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = ar
	a6 = *(*int32)(unsafe.Add(a, uint32(ap+aq<<2)))
	switch a6 + 6 {
	case 0, 6:
		as = ar
		goto s
	default:
	}
	Fn2116(m, l0, l1, l2)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	as = a7
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	a9 = base.I32_rem_s(as, a8)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = a9
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if ak == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if an != -6 {
		goto t
	}
	ao = am
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	a5 = base.I32_rem_s(ao, a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = a5
	goto a
t:
	Fn2115(m, l0, l1, l2, an)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	ao = a3
	goto u
p:
	v = 0
	if g < at {
		i = v
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if bd < g {
		i = v
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if h < be {
		i = v
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if bf < h {
		i = v
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bg != 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+g<<2)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+h))))
	i = bm
d:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if i == bn {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bo != 0 {
		c = i
		goto b
	}
	w = b + i<<2
	av = 16
	bp = *(*int32)(unsafe.Add(a, uint32(w+av)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	br = *(*int32)(unsafe.Add(a, uint32(w+1040)))
	bs = *(*int32)(unsafe.Add(a, uint32(w+2064)))
	c = bp<<(uint(av)%32) + bq<<24 + br<<8 + bs
	goto b
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	au = 2
	bi = *(*int32)(unsafe.Add(a, uint32(bh+g<<(uint(au)%32))))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+h<<(uint(au)%32))))
	i = bj
	goto d
q:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	aw = 2
	by = *(*int32)(unsafe.Add(a, uint32(bx+g<<(uint(aw)%32))))
	bz = *(*int32)(unsafe.Add(a, uint32(by+h<<(uint(aw)%32))))
	e = bz
	goto c
r:
	F = 255
	G = int32(uint32(e)>>16) & F
	H = int32(uint32(e)>>8) & F
	I = e & F
	J = int32(uint32(e)>>24) & 127
	ax = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if bF == ax {
		goto w
	}
	N = H<<8 + G<<16 + I + J<<24
f:
	c = N
	goto b
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < p {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 1
	L = p
z:
	s = l0 + L<<2
	*(*int32)(unsafe.Add(a, uint32(s+1040))) = H
	*(*int32)(unsafe.Add(a, uint32(s+16))) = G
	*(*int32)(unsafe.Add(a, uint32(s+2064))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19]))) = J
	*(*int32)(unsafe.Add(a, uint32(s+3088))) = 0
	N = L
	goto f
g:
	N = aE
	goto f
x:
	ay = -1
	j = l0 + 6200
	l = ax
	y = ay
	z = ay
	q = 260100
A:
	bG = *(*int32)(unsafe.Add(a, uint32(j-3112)))
	if bG != 0 {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if l == bH {
		n = y
		r = z
		A = q
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j-5160)))
	az = bI - H
	bJ = *(*int32)(unsafe.Add(a, uint32(j-6184)))
	aA = bJ - G
	bK = *(*int32)(unsafe.Add(a, uint32(j-4136)))
	aB = bK - I
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = bL - J
	K = az*az + aA*aA + aB*aB + aC*aC
	if q <= K {
		n = y
		r = z
		A = q
		goto e
	}
	if K != 0 {
		n = y
		r = l
		A = K
		goto e
	}
	aE = l
	goto g
C:
	if n != -1 {
		L = n
		goto z
	}
	if p == 256 {
		aE = r
		goto g
	}
	goto y
e:
	aD = l + 1
	if p != aD {
		j = j + 4
		l = aD
		y = n
		z = r
		q = A
		goto A
	}
	goto C
B:
	n = l
	r = z
	A = q
	goto e
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	aF = 2
	bU = *(*int32)(unsafe.Add(a, uint32(bT+l2<<(uint(aF)%32))))
	k = bU + l1<<(uint(aF)%32)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	switch bV - 1 {
	case 0, 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	goto a
F:
	ac = 24
	f = 127
	aX = int32(uint32(c)>>(uint(ac)%32)) & f
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = int32(uint32(aY)>>(uint(ac)%32)) & f
	b7 = base.I32_div_u_s(aX*aZ, f)
	ad = aX ^ f
	a0 = -1
	ae = c ^ a0
	d = 255
	b8 = base.I32_div_u_s(ad*(ae&d), f)
	af = aZ ^ f
	ag = aY ^ a0
	b9 = base.I32_div_u_s(af*(ag&d), f)
	ah = 65535
	ca = base.I32_div_u_s((b8^d)*(b9^d)&ah, d)
	ai = 16
	cb = base.I32_div_u_s(ad*(int32(uint32(ae)>>(uint(ai)%32))&d), f)
	cc = base.I32_div_u_s(af*(int32(uint32(ag)>>(uint(ai)%32))&d), f)
	cd = base.I32_div_u_s((cb^d)*(cc^d)&ah, d)
	aj = 8
	ce = base.I32_div_u_s(ad*(int32(uint32(ae)>>(uint(aj)%32))&d), f)
	cf = base.I32_div_u_s(af*(int32(uint32(ag)>>(uint(aj)%32))&d), f)
	cg = base.I32_div_u_s((ce^d)*(cf^d)&ah, d)
	*(*int32)(unsafe.Add(a, uint32(k))) = b7<<(uint(ac)%32) | ca + cd<<(uint(ai)%32) + cg<<(uint(aj)%32)
	goto a
E:
	aI = 16
	aJ = 255
	U = int32(uint32(c)>>(uint(aI)%32)) & aJ
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	V = int32(uint32(E)>>(uint(aI)%32)) & aJ
	aK = V << 1
	if 128 <= uint32(V) {
		goto G
	}
	b1 = base.I32_div_u_s(U*aK, int32(255))
	aM = b1
H:
	aN = 8
	aO = 255
	W = int32(uint32(c)>>(uint(aN)%32)) & aO
	X = int32(uint32(E)>>(uint(aN)%32)) & aO
	aP = X << 1
	if 128 <= uint32(X) {
		goto I
	}
	b3 = base.I32_div_u_s(W*aP, int32(255))
	aR = b3
J:
	aS = 255
	Y = c & aS
	Z = E & aS
	aT = Z << 1
	if 128 <= uint32(Z) {
		goto K
	}
	b5 = base.I32_div_u_s(Y*aT, int32(255))
	aV = b5
L:
	aW = -1
	aa = 24
	ab = 127
	b6 = base.I32_div_u_s(int32(uint32(c^aW)>>(uint(aa)%32))&ab*(int32(uint32(E^aW)>>(uint(aa)%32))&ab), ab)
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + (aM<<16 - b6<<(uint(aa)%32) + aR<<8) + 2130706432
	goto a
D:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = int32(uint32(c)>>24) & 127
	if u == 0 {
		T = c
		goto h
	}
	if u == 127 {
		aH = t
		goto M
	}
	aG = 127
	O = int32(uint32(t)>>24) & aG
	if O == aG {
		T = c
		goto h
	}
	B = 127
	C = base.I32_div_u_s((O^B)*u, B)
	P = 16
	o = 255
	D = u ^ B
	Q = 65535
	R = C + D
	bW = base.I32_div_u_s((C*(int32(uint32(t)>>(uint(P)%32))&o)+D*(int32(uint32(c)>>(uint(P)%32))&o))&Q, R)
	bX = base.I32_div_u_s(u*O, B)
	S = 8
	bY = base.I32_div_u_s((int32(uint32(t)>>(uint(S)%32))&o*C+D*(int32(uint32(c)>>(uint(S)%32))&o))&Q, R)
	bZ = base.I32_div_u_s((t&o*C+D*(c&o))&Q, R)
	T = bW<<(uint(P)%32) + bX<<24 + bY<<(uint(S)%32) + bZ
h:
	aH = T
M:
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	goto a
G:
	aL = 255
	b0 = base.I32_div_u_s(U*aK, aL)
	aM = (U+V)<<1 - b0 - aL
	goto H
I:
	aQ = 255
	b2 = base.I32_div_u_s(W*aP, aQ)
	aR = (W+X)<<1 - b2 - aQ
	goto J
K:
	aU = 255
	b4 = base.I32_div_u_s(Y*aT, aU)
	aV = (Y+Z)<<1 - b4 - aU
	goto L
}
func Fn2116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, ad, aJ, j, J, B, aK, C, K, aL, n, L, ae, N int32
	var o, D, e, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, c, aX int32
	var aY, O, P, Q, R, S, af, aZ, u, ag, k, p, E, F, v, a0 int32
	var a1, a2, ah, a3, ai, a4, aj, a5, ak, T, q, w, G, al, U, x int32
	var am, V, a6, an, ao, ap, aq, ar, as, a7, r, W, at, s, X, H int32
	var d, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, f, au, bj, bk int32
	var av, Y, aw, bl, bm, bn, Z, ax, ay, az, i, aa, aA, g, I, aB int32
	var b, bo, ab, bp, bq, br, bs, bt, bu, bv, bw, bx, by, l, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, t, h, aC, bI, bJ, aD, ac, aE, bK int32
	var bL, bM, aF, aG, aH, aI int32
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if z == y {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = -2
	aJ = base.I32_div_s(A, ad)
	j = aJ + l1
	J = j + A
	B = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aK = base.I32_div_s(B, ad)
	C = aK + l2
	K = C + B
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if aL == 0 {
		goto i
	}
	ar = 0
	as = base.B2i32(ar < B) & base.B2i32(ar < A)
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if a7 != 0 {
		goto j
	}
	if as == 0 {
		goto a
	}
	i = y
	aa = C
k:
	aA = 0
	g = aA
	I = aA
l:
	aB = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if i < bo {
		goto m
	}
	ab = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if bp < i {
		t = aB
		h = ab
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if g < bq {
		l = 0
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if br < g {
		l = 0
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bs != 0 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+i<<2)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+g))))
	l = by
f:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if g < bz {
		t = l
		h = ab
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if bA < g {
		t = l
		h = ab
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bB != 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+i<<2)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+g))))
	t = l
	h = bH
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bI == 0 {
		goto p
	}
	aF = h
q:
	if t != aC {
		goto r
	}
s:
	aG = g + 1
	if j+aG < J {
		g = aG
		I = I + 4
		goto l
	}
	aH = 1
	aI = aa + aH
	if aI < K {
		i = i + aH
		aa = aI
		goto k
	}
a:
	return
i:
	if B <= 0 {
		goto a
	}
	if A <= 0 {
		goto a
	}
	n = y
	L = C
t:
	ae = 0
	N = ae
	o = ae
u:
	D = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if n < aM {
		c = D
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if aN < n {
		c = D
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if o < aO {
		c = D
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if aP < o {
		c = D
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if aQ != 0 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+n<<2)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+o))))
	c = aW
c:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if aX != c {
		goto w
	}
x:
	ao = o + 1
	if j+ao < J {
		N = N + 4
		o = ao
		goto u
	}
	ap = 1
	aq = L + ap
	if aq < K {
		n = n + ap
		L = aq
		goto t
	}
	goto a
v:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+n<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+N)))
	c = aT
	goto c
w:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if aY != 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4132+c<<2)))
	an = a6
z:
	Fn2115(m, l0, o+j, L, an)
	a = m.M
	goto x
y:
	O = 255
	P = int32(uint32(c)>>16) & O
	Q = int32(uint32(c)>>8) & O
	R = c & O
	S = int32(uint32(c)>>24) & 127
	af = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if aZ == af {
		goto A
	}
	V = Q<<8 + P<<16 + R + S<<24
g:
	an = V
	goto z
A:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < u {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + 1
	U = u
D:
	x = l0 + U<<2
	*(*int32)(unsafe.Add(a, uint32(x+1040))) = Q
	*(*int32)(unsafe.Add(a, uint32(x+16))) = P
	*(*int32)(unsafe.Add(a, uint32(x+2064))) = R
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))) = S
	*(*int32)(unsafe.Add(a, uint32(x+3088))) = 0
	V = U
	goto g
h:
	V = am
	goto g
B:
	ag = -1
	k = l0 + 6200
	p = af
	E = ag
	F = ag
	v = 260100
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(k-3112)))
	if a0 != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if p == a1 {
		q = E
		w = F
		G = v
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k-5160)))
	ah = a2 - Q
	a3 = *(*int32)(unsafe.Add(a, uint32(k-6184)))
	ai = a3 - P
	a4 = *(*int32)(unsafe.Add(a, uint32(k-4136)))
	aj = a4 - R
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = a5 - S
	T = ah*ah + ai*ai + aj*aj + ak*ak
	if v <= T {
		q = E
		w = F
		G = v
		goto e
	}
	if T != 0 {
		q = E
		w = p
		G = T
		goto e
	}
	am = p
	goto h
G:
	if q != -1 {
		U = q
		goto D
	}
	if u == 256 {
		am = w
		goto h
	}
	goto C
e:
	al = p + 1
	if u != al {
		k = k + 4
		p = al
		E = q
		F = w
		v = G
		goto E
	}
	goto G
F:
	q = p
	w = F
	G = v
	goto e
j:
	if as == 0 {
		goto a
	}
	r = y
	W = C
H:
	at = 0
	s = at
	X = at
I:
	H = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if r < a8 {
		f = H
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if a9 < r {
		f = H
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if s < ba {
		f = H
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if bb < s {
		f = H
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if bc != 0 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+r<<2)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+s))))
	f = bi
d:
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if bj == 0 {
		goto K
	}
	Z = f
L:
	if Z != au {
		goto M
	}
N:
	ax = s + 1
	if j+ax < J {
		s = ax
		X = X + 4
		goto I
	}
	ay = 1
	az = W + ay
	if az < K {
		r = r + ay
		W = az
		goto H
	}
	goto a
J:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	be = *(*int32)(unsafe.Add(a, uint32(bd+r<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+X)))
	f = bf
	goto d
K:
	if f != au {
		goto O
	}
	av = 2130706432
P:
	Y = d + f<<2
	aw = 16
	bl = *(*int32)(unsafe.Add(a, uint32(Y+aw)))
	bm = *(*int32)(unsafe.Add(a, uint32(Y+1040)))
	bn = *(*int32)(unsafe.Add(a, uint32(Y+2064)))
	Z = av + bl<<(uint(aw)%32) + bm<<8 + bn
	goto L
O:
	bk = *(*int32)(unsafe.Add(a, uint32(d+f<<2)+uint32(_consts[19])))
	av = bk << 24
	goto P
M:
	Fn2115(m, l0, s+j, W, Z)
	a = m.M
	goto N
m:
	t = aB
	h = 0
	goto b
n:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+i<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+I)))
	l = bv
	goto f
o:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+i<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+I)))
	t = l
	h = bE
	goto b
p:
	if h != aC {
		goto Q
	}
	aD = 2130706432
R:
	ac = b + h<<2
	aE = 16
	bK = *(*int32)(unsafe.Add(a, uint32(ac+aE)))
	bL = *(*int32)(unsafe.Add(a, uint32(ac+1040)))
	bM = *(*int32)(unsafe.Add(a, uint32(ac+2064)))
	aF = aD + bK<<(uint(aE)%32) + bL<<8 + bM
	goto q
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+h<<2)+uint32(_consts[19])))
	aD = bJ << 24
	goto R
r:
	Fn2115(m, l0, g+j, aa, aF)
	a = m.M
	goto s
}
func Fn2804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, cj, c, ck, V, cl, aA, u, cm, H, cn, aB, aC, co, aD, cp int32
	var I, aE, aF, cq, W, aG, aH, aI, aJ, aK, aL, cr, J, X, aM, aN int32
	var aO, cs, aP, K, ct, cu, aQ, f, L, cv, aR, cw, cx, Y, v, cy int32
	var cz, cA, cB, cC, cD, w, aS, cE, aT, e, cF, aU, cG, cH, g, x int32
	var aV, aW, aX, cI, aY, N, Z, cJ, aa, aZ, a0, cK, a1, a2, a3, a4 int32
	var cL, ab, cM, ac, a5, a6, cN, a7, a8, a9, cO, ba, bb, O, ad, bc int32
	var y, bd, be, bf, cP, bg, cQ, ae, bh, bi, cR, bj, cS, cT, h, bk int32
	var bl, bm, af, bn, bo, d, cU, cV, cW, cX, bp, cY, ag, cZ, c0, bq int32
	var c1, c2, ah, br, bs, c3, bt, P, ai, bu, z, bv, bw, bx, c4, c5 int32
	var by, c6, c7, bz, c8, bA, bB, c9, aj, bC, bD, da, bE, bF, ak, i int32
	var db, dc, dd, de, df, dg, dh, bG, di, al, am, bH, bI, dj, bJ, j int32
	var n, an, A, bK, dk, k, dl, ao, Q, ap, bL, B, bM, bN, bO, dm int32
	var dn, do, dp, bP, dq, dr, bQ, ds, aq, bR, bS, dt, bT, bU, C, R int32
	var bV, D, du, bW, bX, ar, p, as, E, bY, at, bZ, b0, S, T, b1 int32
	var b2, dv, b3, dw, au, F, G, dx, b4, dy, dz, av, b5, b6, dA, b7 int32
	var b8, l, b9, ca, cb, cc, cd, U, aw, dB, ax, ay, ce, cf, dC, cg int32
	var b, dD, dE, dF, dG, dH, ch, dI, dJ, dK, dL, az, dM, ci, dN, q int32
	var r, s, t, dO int32
	_ = cy
	o = 0
	cj = m.G0
	c = cj - 16
	m.G0 = c
	Fn2371(m, o)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(V-5) <= 4294967292 {
		goto C
	}
	aA = l0 + 48
	u = 9
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cm != 7 {
		goto D
	}
	H = l0 - -64
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cn != 6 {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if aD != 0 {
		I = aD
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, 12))
	W = cp
	aG = 0
F:
	if V == 2 {
		goto G
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aH == 3 {
		J = 1
		goto m
	}
	aI = 2
	if aH != aI {
		goto H
	}
	J = 0
m:
	if V != 4 {
		goto n
	}
	X = l0 + 96
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aM != 6 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if aP != 0 {
		K = aP
		goto o
	}
n:
	f = 0
	L = J
p:
	if W != 0 {
		goto J
	}
	if f != 0 {
		goto K
	}
	aR = Fn2382(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn27955(m, aR)
	a = m.M
	Y = cx
	v = aR
q:
	if 157 <= uint32(Y) {
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	if w != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	cE = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cE
c:
	m.G0 = c + 16
	return
a:
	return
d:
	Fn9525(m, t, s, 0, r, q)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto c
C:
	Fn9524(m, 2, 4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	q = o
	r = o
	s = o
	t = 1
	goto d
D:
	q = aA
	r = 6
	s = 1
	t = u
	goto d
l:
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cq = Fn27955(m, I+aE)
	a = m.M
	if aF == cq {
		W = aF
		aG = I
		goto F
	}
	q = H
	r = aE
	s = 2
	t = u
	goto d
E:
	aB = 2
	aC = Fn9542(m, H, aB)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aC != 0 {
		I = aC
		goto l
	}
	q = H
	r = 16
	s = aB
	t = u
	goto d
G:
	f = o
	L = o
	goto p
H:
	aJ = 3
	aK = l0 + 80
	aL = Fn9545(m, aK, aJ)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aL != 2 {
		J = base.B2i32(aL != 0)
		goto m
	}
	q = aK
	r = aI
	s = aJ
	t = u
	goto d
r:
	q = X
	r = 17
	s = aQ
	t = u
	goto d
o:
	ct = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cu = Fn27955(m, K+16)
	a = m.M
	if ct == cu {
		f = K
		L = J
		goto p
	}
	aQ = 4
	goto r
I:
	if aM == 1 {
		goto n
	}
	aN = 4
	aO = Fn9542(m, X, aN)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if aO == 0 {
		aQ = aN
		goto r
	}
	K = aO
	goto o
J:
	Y = W
	v = aG + 16
	goto q
K:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = cv
	v = f + 16
	goto q
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 156
	cy = Fn11843(m, c+8, 0, 8517996, c)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2376(m, 1, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9438(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aT = 1
	e = Fn9493(m, aS<<(uint(aT)%32), 4)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aU != 0 {
		goto P
	}
	bl = 0
	if L != 0 {
		bm = bl
		goto s
	}
	j = bl
	n = 0
	an = aT
	A = v
t:
	bK = 1
	dk = Fn27955(m, A)
	a = m.M
	k = Fn9493(m, bK, dk+bK)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ao != 0 {
		goto Q
	}
R:
	if n == 0 {
		goto f
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if do&64 != 0 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	bP = dp - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto f
	}
	Fn9438(m, n)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
f:
	if ao == 0 {
		goto S
	}
	bU = Fn27955(m, k)
	a = m.M
	if bU <= 0 {
		goto g
	}
	C = bU
T:
	if base.B2i32(j <= 0) == 0 {
		goto U
	}
V:
	l = C - 3
W:
	b9 = l + k
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+2))))
	switch ca - 45 {
	case 0, 19:
		goto u
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto X
	default:
	}
	if ca == 95 {
		goto u
	}
X:
	if 2 <= l+3 {
		l = l - 1
		goto W
	}
g:
	Fn9438(m, k)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ax = 0
	if j <= ax {
		b = ax
		goto b
	}
	ay = e
	ce = j
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cf != 0 {
		goto Z
	}
aa:
	cg = ce - 1
	if cg != 0 {
		ay = ay + 8
		ce = cg
		goto Y
	}
	b = ax
b:
	Fn9438(m, e)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[22]))
	if dE != 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, _consts[23]))
	if 0 < dF {
		goto ab
	}
	if b != 0 {
		goto ac
	}
ad:
	if f == 0 {
		goto ae
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dK&64 == 0 {
		goto af
	}
ag:
	az = f
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	dM = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if dM&64 != 0 {
		goto ai
	}
	ci = 262
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ci
	goto c
M:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aS != 0 {
		goto O
	}
	goto N
v:
	i = Fn2783(m, v, 8774145, c+12, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if i == 0 {
		goto w
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dc != 1 {
		goto w
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if dd != 0 {
		goto ak
	}
	Fn2376(m, 1, 8844141)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
al:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dg&64 != 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = dh - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto h
	}
	Fn9438(m, i)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
h:
	al = 0
	if bF == al {
		b = al
		goto b
	}
	am = e
	bH = ak
am:
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	if bI != 0 {
		goto an
	}
ao:
	bJ = bH - 1
	if bJ != 0 {
		am = am + 8
		bH = bJ
		goto am
	}
	b = al
	goto b
ap:
	af = 0
aq:
	bn = e + af<<3
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	d = Fn2783(m, bo, 8774145, c+12, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if d == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cV != 1 {
		goto x
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cW == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = Fn9486(m, bo, cX+1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ag != 0 {
		goto ar
	}
	by = 0
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if c6&64 != 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto z
	}
	Fn9438(m, d)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
z:
	if ag != 0 {
		goto at
	}
	Fn2376(m, 1, 8766535)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aj = e
	bC = h
au:
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bD != 0 {
		goto av
	}
aw:
	bE = bC - 1
	if bE != 0 {
		aj = aj + 8
		bC = bE
		goto au
	}
	b = 0
	goto b
s:
	bF = 0
	ak = bm
	goto v
ax:
	if 0 < h {
		goto ap
	}
	bm = h
	goto s
P:
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	g = 0
	x = cH
	aV = aU
ay:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	switch aW {
	case 0:
		h = g
		goto A
	default:
		aY = aW
		N = x
	case 10:
		goto az
	}
aA:
	if aY&255 != 6 {
		goto aB
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = a2 + 16
	cL = Fn27955(m, a4)
	a = m.M
	if a3 != cL {
		goto aC
	}
	a8 = e + g<<3
	a9 = Fn9495(m, a4, a3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if bb != 0 {
		goto aD
	}
	bg = 0
	Fn2376(m, 1, 8766535)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if g < 0 {
		b = bg
		goto b
	}
	ae = e
	bh = g + 1
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bi != 0 {
		goto aF
	}
aG:
	bj = bh - 1
	if bj != 0 {
		ae = ae + 8
		bh = bj
		goto aE
	}
	b = bg
	goto b
aH:
	if L != 0 {
		goto ax
	}
	j = h
	n = 0
	an = 1
	A = v
	goto t
A:
	bk = aV - 1
	if bk != 0 {
		g = h
		x = x + (cG<<1&8 ^ 24)
		aV = bk
		goto ay
	}
	goto aH
az:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+16)))
	aY = cI
	N = aX + 8
	goto aA
aB:
	Z = 0
	Fn9532(m, 2, 8539036, Z)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if g <= 0 {
		b = Z
		goto b
	}
	aa = e
	aZ = g
aI:
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a0 != 0 {
		goto aJ
	}
aK:
	a1 = aZ - 1
	if a1 != 0 {
		aa = aa + 8
		aZ = a1
		goto aI
	}
	b = Z
	goto b
aJ:
	Fn9438(m, a0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aK
aC:
	ab = 0
	Fn9533(m, 2, 8540414, ab)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if g <= 0 {
		b = ab
		goto b
	}
	ac = e
	a5 = g
aL:
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a6 != 0 {
		goto aM
	}
aN:
	a7 = a5 - 1
	if a7 != 0 {
		ac = ac + 8
		a5 = a7
		goto aL
	}
	b = ab
	goto b
aM:
	Fn9438(m, a6)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aN
aO:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = cT + 16
	h = g + 1
	goto A
aD:
	O = a9
	ad = ba + 17
	bc = bb
aP:
	y = bc & 255
	if y != 45 {
		goto aQ
	}
	be = 95
aR:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(be)
	bf = 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	O = O + bf
	ad = ad + bf
	bc = cP
	goto aP
aQ:
	if y == 0 {
		goto aO
	}
	if uint32(y-65) < 26 {
		goto aS
	}
	bd = y
aT:
	be = bd
	goto aR
aS:
	bd = y | 32
	goto aT
aF:
	Fn9438(m, bi)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aG
ar:
	P = bp
	ai = d + 17
	bu = ag
aU:
	z = bu & 255
	if z != 45 {
		goto aV
	}
	bw = 95
aW:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bw)
	bx = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	P = P + bx
	ai = ai + bx
	bu = c4
	goto aU
e:
	Fn2376(m, 1, 8766535)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ah = e
	br = h
aX:
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bs != 0 {
		goto aY
	}
aZ:
	bt = br - 1
	if bt != 0 {
		ah = ah + 8
		br = bt
		goto aX
	}
	b = 0
	goto b
y:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cZ&64 != 0 {
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto e
	}
	Fn9438(m, d)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto e
x:
	if d == 0 {
		goto e
	}
	goto y
aY:
	Fn9438(m, bs)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aZ
a0:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(c5)
	by = 1
	goto as
aV:
	if z == 0 {
		goto a0
	}
	if uint32(z-65) < 26 {
		goto a1
	}
	bv = z
a2:
	bw = bv
	goto aW
a1:
	bv = z | 32
	goto a2
at:
	bA = 1
	bB = af + bA
	if bB == h {
		bF = bA
		ak = h
		goto v
	}
	af = bB
	goto aq
av:
	Fn9438(m, bD)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto aw
w:
	Fn2376(m, 1, 8844141)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	goto al
ak:
	j = ak
	n = i
	an = 0
	A = i + 16
	goto t
an:
	Fn9438(m, bI)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ao
Q:
	Q = k
	ap = A + 1
	bL = ao
a3:
	B = bL & 255
	if B != 45 {
		goto a4
	}
	bN = 95
a5:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bN)
	bO = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	Q = Q + bO
	ap = ap + bO
	bL = dm
	goto a3
a6:
	dn = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(dn)
	goto R
a4:
	if B == 0 {
		goto a6
	}
	if uint32(B-65) < 26 {
		goto a7
	}
	bM = B
a8:
	bN = bM
	goto a5
a7:
	bM = B | 32
	goto a8
S:
	Fn9438(m, k)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bQ = 0
	Fn2376(m, 1, 8766535)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if j <= 0 {
		b = bQ
		goto b
	}
	aq = e
	bR = j
a9:
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bS != 0 {
		goto ba
	}
bb:
	bT = bR - 1
	if bT != 0 {
		aq = aq + 8
		bR = bT
		goto a9
	}
	b = bQ
	goto b
ba:
	Fn9438(m, bS)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto bb
U:
	R = e
	bV = j
bc:
	D = *(*int32)(unsafe.Add(a, uint32(R)))
	if D == 0 {
		goto i
	}
	du = Fn27955(m, D)
	a = m.M
	if du != C {
		goto i
	}
	if C == 0 {
		goto bd
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bW == 0 {
		goto be
	}
	bX = 1
	ar = k + bX
	p = D
	as = C - bX
	E = bW
bf:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != bY {
		S = p
		T = E
		goto j
	}
	if bY == 0 {
		S = p
		T = E
		goto j
	}
	if as == 0 {
		S = p
		T = E
		goto j
	}
	at = 1
	bZ = p + at
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if b0 != 0 {
		ar = ar + at
		p = bZ
		as = as - at
		E = b0
		goto bf
	}
	S = bZ
	T = 0
j:
	b1 = S
	b2 = T
bg:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	b3 = b2 - dv
bh:
	if b3 != 0 {
		goto i
	}
	if an != 0 {
		goto bi
	}
	au = D
bj:
	F = Fn27955(m, au)
	a = m.M
	G = Fn9485(m, F&-8+24)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	b4 = G + 16
	if F != 0 {
		goto bk
	}
bl:
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(F+b4))) = uint8(dy)
	Fn9438(m, k)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	av = e
	b5 = j
bm:
	b6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b6 != 0 {
		goto bn
	}
bo:
	b7 = b5 - 1
	if b7 != 0 {
		av = av + 8
		b5 = b7
		goto bm
	}
	b = G
	goto b
i:
	b8 = bV - 1
	if b8 != 0 {
		R = R + 8
		bV = b8
		goto bc
	}
	goto V
bd:
	b3 = 0
	goto bh
be:
	b1 = D
	b2 = 0
	goto bg
bi:
	dw = *(*int32)(unsafe.Add(a, uint32(R+4)))
	au = dw
	goto bj
bk:
	base.MemoryCopy(m, b4, au, F)
	goto bl
bn:
	Fn9438(m, b6)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bo
bp:
	cb = l + 2
	cc = 3
	if uint32(l+cc) < uint32(cc) {
		goto bq
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if cd == 45 {
		U = l
		goto B
	}
	if cd != 95 {
		aw = cb
		goto br
	}
	U = l
B:
	if U == 0 {
		goto g
	}
	aw = U
br:
	if 0 < aw {
		C = aw
		goto T
	}
	goto g
u:
	goto bp
bq:
	U = cb
	goto B
Z:
	Fn9438(m, cf)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aa
ab:
	if b == 0 {
		goto k
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dG&64 != 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = dH - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	if ch != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	dN = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dN
	goto c
ac:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dJ != 0 {
		az = b
		goto ah
	}
	goto ad
af:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dL + 1
	goto ag
ai:
	ci = 6
	goto aj
}
func Fn3783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, as, at, c, au, J, av, aw, ax, ay, o, p, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, K, aJ, aK, aL, aM, aN, aO, aP, aQ, L int32
	var aR, aS, aT, aU, N, aV, aW, aX, aY, j, aZ, a0, O, P, a1, a2 int32
	var a3, a4, Q, R, S, a5, a6, a7, a8, T, a9, ba, bb, bc, h, i int32
	var f, q, r, s, U, V, t, u, W, bd, be, bf, bg, bh, X, k int32
	var Y, v, w, Z, x, aa, y, z, bi, l, bj, bk, bl, bm, bn, bo int32
	var bp, bq, ab, br, bs, bt, bu, ac, ad, ae, bv, bw, bx, by, bz, bA int32
	var A, af, bB, bC, bD, bE, n, g, b, ag, bF, B, ah, C, D, ai int32
	var E, aj, F, G, bG, H, bH, bI, bJ, bK, ak, bL, bM, bN, bO, bP int32
	var al, am, an, bQ, bR, bS, bT, ao, bU, bV, bW, bX, ap, bY, bZ, b0 int32
	var b1, aq, b2, b3, b4, b5, ar, b6, b7, b8, b9, d, e, ca int32
	I = 0
	as = m.G0
	m.G0 = as - 32
	at = m.G0
	if at < I {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(l0) <= 127 {
		goto A
	}
	switch J - 30 {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
	N = -1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, N, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if 0 <= aX {
		goto a
	}
	d = N
d:
	e = d
e:
	ca = m.G0
	m.G0 = ca + 32
	return e
q:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = 0
	goto d
z:
	if l0 == 66 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	ar = -1
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, ar, b6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if b8 < 0 {
		d = ar
		goto d
	}
	goto a
y:
	switch l0 - 80 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	aq = -1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aq, b2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if 0 <= b4 {
		goto a
	}
	d = aq
	goto d
x:
	if l0 != 40 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 1
	goto a
w:
	switch l0 - 36 {
	case 0:
		goto H
	default:
	case 4:
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	ao = -1
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, ao, bU)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if 0 <= bW {
		goto a
	}
	d = ao
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	if 93 < uint32(l0-33) {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	al = l0 + bP*94
	if 7807 < uint32(al-3135) {
		goto k
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[24]))))
	if am != 0 {
		an = am
		goto J
	}
k:
	an = -1
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, an, bQ)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if 0 <= bS {
		goto a
	}
	e = -1
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == 30 {
		goto K
	}
	A = l0
L:
	if uint32(A-127) <= 4294967201 {
		goto M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = n - 33
	if g == 7 {
		goto i
	}
	if base.B2i32(g != 1)&base.B2i32(uint32(g) < 5) != 0 {
		goto i
	}
	if n&-4 == 44 {
		goto i
	}
	if 16 < uint32(n-110) {
		goto N
	}
i:
	switch g {
	case 0, 7:
		b = base.B2i32(g != 0)
		goto c
	default:
	case 2, 3, 4:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 77:
		goto T
	case 78:
		goto U
	case 79:
		goto V
	case 80:
		goto W
	case 81:
		goto X
	case 82:
		goto Y
	case 83:
		goto Z
	case 84:
		goto aa
	case 85:
		goto ab
	case 86:
		goto ac
	case 87:
		goto ad
	case 88:
		goto ae
	case 89:
		goto af
	case 90:
		goto ag
	case 91:
		goto ah
	case 92:
		goto ai
	case 93:
		goto aj
	}
	b = 26
c:
	ag = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(ag)%32))+uint32(_consts[25]))))
	B = (b+n-bF)*94 + (A - 33) + 5734
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(ag)%32))+uint32(_consts[26]))))
	if ah != 0 {
		H = ah
		goto l
	}
	C = 302
	D = 0
ak:
	ai = C + D
	E = int32(uint32(ai) >> 1)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai&-2)+uint32(_consts[27]))))
	if B < aj {
		goto al
	}
	if uint32(B) <= uint32(aj) {
		goto am
	}
	F = C
	G = E + 1
an:
	if G <= F {
		C = F
		D = G
		goto ak
	}
	H = -1
l:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, H, bH)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if 0 <= bJ {
		goto a
	}
	e = -1
	goto e
t:
	ac = l0 - 161
	if int32(1)<<(uint(ac)%32)&157 != 0 {
		goto ao
	}
	ad = 0
ap:
	if ad != 0 {
		goto m
	}
	if l0&-4 == 172 {
		goto m
	}
	if 16 < uint32(l0-238) {
		goto aq
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0 - 128
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	if uint32(l0-161) <= 62 {
		goto ar
	}
	ab = -1
	br = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, ab, br)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if 0 <= bt {
		goto a
	}
	d = ab
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	switch a0 - 30 {
	case 0:
		goto as
	default:
	case 7:
		goto at
	}
	if uint32(l0-33) < 94 {
		h = l0
		i = j
		goto h
	}
	T = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, T, a9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if 0 <= bb {
		goto a
	}
	d = T
	goto d
A:
	switch J - 30 {
	case 0:
		goto au
	default:
	case 7:
		goto av
	}
	if l0 == 27 {
		goto aw
	}
	switch c - 128 {
	case 0, 16:
		goto ax
	default:
	}
	if l0 == 127 {
		goto f
	}
	if uint32(l0) < 33 {
		goto f
	}
	if c != 160 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 164
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	goto a
av:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l0 != 126 {
		goto ay
	}
	aB = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 8254, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if 0 <= aB {
		goto a
	}
	e = -1
	goto e
au:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l0, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if 0 <= ax {
		goto a
	}
	e = -1
	goto e
b:
	return 0
az:
	aD = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if 0 <= aD {
		goto a
	}
	e = -1
	goto e
ay:
	if l0 != 92 {
		goto az
	}
	az = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 165, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if 0 <= az {
		goto a
	}
	e = -1
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 6
	goto a
f:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, l0, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if 0 <= aH {
		goto a
	}
	e = -1
	goto e
ax:
	if uint32(l0) < 33 {
		goto f
	}
	if l0 == 127 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	if c != 144 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 145
	goto a
C:
	if uint32(l0-161) <= 62 {
		goto aA
	}
	if l0 == 160 {
		goto n
	}
	if 123 < uint32(l0-129) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto a
B:
	if uint32(l0-161) <= 93 {
		goto aB
	}
	switch l0 - 142 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	K = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, K, aJ)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if 0 <= aL {
		goto a
	}
	d = K
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	goto a
aC:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 609885356034
	goto a
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l0+65216, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if 0 <= aP {
		goto a
	}
	e = -1
	goto e
n:
	L = -1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, L, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if 0 <= aT {
		goto a
	}
	d = L
	goto d
h:
	f = i<<8 | h
	if uint32(f-9335) < 5 {
		goto g
	}
	if uint32(f-9591) < 8 {
		goto g
	}
	if f == 9848 {
		goto g
	}
	if f == 11076 {
		goto g
	}
	if f&-8 == 11080 {
		goto g
	}
	if 1 < uint32(f-11109) {
		goto o
	}
g:
	q = I
	r = 24
aE:
	s = q + r
	U = int32(uint32(s) >> 1)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(s&-2)+uint32(_consts[28]))))
	if f < V {
		goto aF
	}
	if uint32(f) <= uint32(V) {
		goto aG
	}
	t = U + 1
	u = r
aH:
	if t <= u {
		q = t
		r = u
		goto aE
	}
o:
	k = i*94 + h - 3135
	if uint32(k) <= 11279 {
		goto aI
	}
aJ:
	v = 302
	w = 0
aK:
	Z = v + w
	x = int32(uint32(Z) >> 1)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z&-2)+uint32(_consts[27]))))
	if k < aa {
		goto aL
	}
	if uint32(k) <= uint32(aa) {
		goto aM
	}
	y = v
	z = x + 1
aN:
	if z <= y {
		v = y
		w = z
		goto aK
	}
	l = -1
j:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if 0 <= bl {
		goto a
	}
	e = -1
	goto e
aO:
	h = l0 - 126
	i = R + 1
	goto h
at:
	if l0 == 127 {
		goto p
	}
	if 188 < uint32(l0+-64) {
		goto p
	}
	if j < 160 {
		goto aP
	}
	Q = -353
aQ:
	R = j<<1 + Q
	if 158 < uint32(l0) {
		goto aO
	}
	h = l0 + base.B2i32(uint32(l0) < 127) - 32
	i = R
	goto h
as:
	if uint32(l0-161) <= 93 {
		goto aR
	}
	P = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, P, a1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if 0 <= a3 {
		goto a
	}
	d = P
	goto d
aR:
	O = 128
	h = l0 - O
	i = j - O
	goto h
p:
	S = -1
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, S, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if 0 <= a7 {
		goto a
	}
	d = S
	goto d
aP:
	Q = -225
	goto aQ
aG:
	W = s & 2147483646 << 1
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[29]))))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, bd, be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg < 0 {
		goto aS
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[30]))))
	if X != 0 {
		l = X
		goto j
	}
	goto o
aF:
	t = q
	u = U - 1
	goto aH
aS:
	e = -1
	goto e
aI:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[26]))))
	if Y != 0 {
		l = Y
		goto j
	}
	goto aJ
aM:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[31]))))
	l = bi | 131072
	goto j
aL:
	y = x - 1
	z = w
	goto aN
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l0+65216, bn)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if 0 <= bp {
		goto a
	}
	e = -1
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	ae = -1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, ae, bv)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if 0 <= bx {
		goto a
	}
	d = ae
	goto d
ao:
	ad = base.B2i32(uint32(ac) <= 7)
	goto ap
K:
	A = l0 - 128
	goto L
M:
	af = -1
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, af, bB)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if 0 <= bD {
		goto a
	}
	d = af
	goto d
N:
	ak = -1
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, ak, bL)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if 0 <= bN {
		goto a
	}
	d = ak
	goto d
O:
	b = g
	goto c
aj:
	b = 25
	goto c
ai:
	b = 24
	goto c
ah:
	b = 23
	goto c
ag:
	b = 22
	goto c
af:
	b = 21
	goto c
ae:
	b = 20
	goto c
ad:
	b = 19
	goto c
ac:
	b = 18
	goto c
ab:
	b = 17
	goto c
aa:
	b = 16
	goto c
Z:
	b = 15
	goto c
Y:
	b = 14
	goto c
X:
	b = 13
	goto c
W:
	b = 12
	goto c
V:
	b = 11
	goto c
U:
	b = 10
	goto c
T:
	b = 9
	goto c
S:
	b = 8
	goto c
R:
	b = 7
	goto c
Q:
	b = 6
	goto c
P:
	b = 5
	goto c
am:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[31]))))
	H = bG | 131072
	goto l
al:
	F = E - 1
	G = D
	goto an
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 3
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 1
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	ap = -1
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, ap, bY)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if 0 <= b0 {
		goto a
	}
	d = ap
	goto d
G:
	if l0 != 66 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 128
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 160
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 144
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
}
func Fn4177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, bL, T, U, b, h, V, bM, bN, bO, bP, bQ, W, f, bR, X int32
	var bS, bT, bU, bV, bW, bX, C, bY, D, Y, Z, aa, E, F, bZ, ab int32
	var G, ac, ad, ae, H, I, b0, af, b1, i, ag, b2, b3, b4, b5, b6 int32
	var ah, j, ai, b7, b8, b9, ca, cb, aj, y, cc, ak, al, am, cd, ce int32
	var J, K, an, ao, ap, z, aq, ar, as, cf, L, at, au, av, aw, k int32
	var ax, l, ay, cg, ch, ci, cj, ck, az, aA, n, aB, cl, cm, cn, co int32
	var cp, aC, aD, cq, cr, N, aE, aF, aG, aH, o, aI, p, aJ, cs, ct int32
	var cu, cv, cw, aK, aL, q, aM, cx, cy, cz, cA, cB, aN, aO, cC, O int32
	var aP, aQ, aR, aS, aT, aU, P, aV, aW, g, r, aX, cD, cE, cF, cG int32
	var aY, s, aZ, cH, cI, cJ, cK, cL, a0, t, a1, cM, cN, cO, cP, cQ int32
	var a2, a3, a4, Q, a5, a6, a7, a8, a9, ba, A, bb, bc, e, u, bd int32
	var cR, cS, cT, cU, be, v, bf, cV, cW, cX, cY, cZ, bg, bh, w, bi int32
	var R, x, bj, c0, c1, c2, c3, c4, c5, B, bk, bl, bm, c6, bn, c7 int32
	var bo, c8, bp, c9, bq, da, br, db, bs, dc, bt, dd, bu, de, bv, df int32
	var bw, dg, bx, dh, by, di, c, bz, dj, bA, dk, bB, dl, bC, dm, bD int32
	var dn, bE, bF, d, bG, do, bH, dp, bI, dq, bJ, bK, dr int32
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	T = S - bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	U = T
y:
	b = l3 + U
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto z
	}
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto B
	}
C:
	Fn4178(m, b+44, l1, l2, l3, 3169)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	Z = D - Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa <= 0 {
		goto c
	}
	if D != Y {
		goto D
	}
	E = 0
E:
	F = E
F:
	Fn4187(m, F, l1, l2, l3)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ab = F + 16
	if uint32(ab) < uint32(E+aa<<4) {
		F = ab
		goto F
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if G == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ad = G - ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae == 0 {
		goto d
	}
	if G != ac {
		goto G
	}
	H = 0
H:
	I = H
I:
	Fn4187(m, I, l1, l2, l3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	af = I + 16
	if uint32(af) < uint32(H+ae<<4) {
		I = af
		goto I
	}
d:
	Fn4178(m, b+132, l1, l2, l3, 3170)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if i != 0 {
		goto J
	}
K:
	j = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if j != 0 {
		goto L
	}
M:
	y = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if y == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(y) <= uint32(cc) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	al = y - ak
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = al
	if y != ak {
		goto N
	}
	am = 0
O:
	Fn4178(m, am, l1, l2, l3, 3171)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
e:
	Fn4178(m, b+88, l1, l2, l3, 3172)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if J == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	an = J - K
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 0 {
		goto f
	}
	if J != K {
		goto P
	}
	ap = 0
Q:
	z = ap
	aq = ao
R:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar != 0 {
		goto S
	}
T:
	as = aq - 1
	if as != 0 {
		z = z + 4
		aq = as
		goto R
	}
f:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cf != 0 {
		goto U
	}
V:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cr == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if N != 0 {
		goto W
	}
	aH = 0
X:
	o = aH
	aI = 0
Y:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto Z
	}
aa:
	aL = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if q != 0 {
		goto ab
	}
ac:
	aO = aI + 1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if uint32(aO) < uint32(cC) {
		o = o + 8
		aI = aO
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if O == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aQ = O - aP
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = aQ + l3
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto g
	}
	if O != aP {
		goto ad
	}
	aT = 0
ae:
	aU = aS
	P = aT
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aW = aU - aV
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	g = aW + l3
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		goto ag
	}
ah:
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 0 {
		goto ai
	}
aj:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if t != 0 {
		goto ak
	}
al:
	a3 = P + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 0 {
		aU = a4
		P = a3
		goto af
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Q == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	a6 = Q - a5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a6
	a7 = a6 + l3
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto b
	}
	if Q != a5 {
		goto am
	}
	a9 = 0
an:
	ba = a8
	A = a9
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bc = ba - bb
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	e = bc + l3
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != 0 {
		goto ap
	}
aq:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v != 0 {
		goto ar
	}
as:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh != 0 {
		goto at
	}
au:
	bl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bl != 0 {
		ba = bl
		A = A + 4
		goto ao
	}
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bm != 0 {
		goto av
	}
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bn != 0 {
		goto ax
	}
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bo != 0 {
		goto az
	}
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bp != 0 {
		goto aB
	}
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bq != 0 {
		goto aD
	}
aE:
	br = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if br != 0 {
		goto aF
	}
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bs != 0 {
		goto aH
	}
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bt != 0 {
		goto aJ
	}
aK:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bu != 0 {
		goto aL
	}
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bv != 0 {
		goto aN
	}
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bw != 0 {
		goto aP
	}
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bx != 0 {
		goto aR
	}
aS:
	by = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if by != 0 {
		goto aT
	}
aU:
	c = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c != 0 {
		goto aV
	}
aW:
	d = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if d != 0 {
		goto aX
	}
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dr != 0 {
		goto aZ
	}
a0:
	return
x:
	U = 0
	goto y
z:
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	bM = *(*int32)(unsafe.Add(a, uint32(V)+128))
	if uint32(h) < uint32(bM) {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)+132))
	if uint32(bN) <= uint32(h) {
		goto h
	}
	bO = Fn4176(m, h, l2)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	W = bO
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	goto A
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	W = h - bQ
	goto a1
a:
	return
B:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bR&8 == 0 {
		goto a2
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	C = f - bX
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	goto C
a2:
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if uint32(f) < uint32(bS) {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)+132))
	if uint32(bT) <= uint32(f) {
		goto j
	}
	bU = Fn4176(m, f, l2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	C = bU
	goto i
j:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	C = f - bW
	goto i
D:
	E = l3 + Z
	goto E
G:
	H = l3 + ad
	goto H
J:
	ag = *(*int32)(unsafe.Add(a, _consts[32]))
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if uint32(i) < uint32(b2) {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)+132))
	if uint32(b3) <= uint32(i) {
		goto k
	}
	b4 = Fn4176(m, i, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ah = b4
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ah
	goto K
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ah = i - b6
	goto a3
L:
	ai = *(*int32)(unsafe.Add(a, _consts[32]))
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if uint32(j) < uint32(b7) {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+132))
	if uint32(b8) <= uint32(j) {
		goto l
	}
	b9 = Fn4176(m, j, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aj = b9
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aj
	goto M
l:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aj = j - cb
	goto a4
N:
	am = l3 + al
	goto O
P:
	ap = l3 + an
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = ar - K
	goto T
U:
	L = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if L != 0 {
		goto a5
	}
	aw = 0
a6:
	k = aw
	ax = 0
a7:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto a8
	}
a9:
	aA = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	if n != 0 {
		goto ba
	}
bb:
	aD = ax + 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if uint32(aD) < uint32(cq) {
		k = k + 8
		ax = aD
		goto a7
	}
	goto V
a5:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	au = L - at
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = au
	if at != L {
		goto bc
	}
	av = 0
bd:
	aw = av
	goto a6
bc:
	av = l3 + au
	goto bd
a8:
	ay = *(*int32)(unsafe.Add(a, _consts[32]))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if uint32(l) < uint32(cg) {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+132))
	if uint32(ch) <= uint32(l) {
		goto m
	}
	ci = Fn4176(m, l, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	az = ci
be:
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	goto a9
m:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	az = l - ck
	goto be
ba:
	aB = *(*int32)(unsafe.Add(a, _consts[32]))
	cl = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if uint32(n) < uint32(cl) {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aB)+132))
	if uint32(cm) <= uint32(n) {
		goto n
	}
	cn = Fn4176(m, n, l2)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aC = cn
bf:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
	goto bb
n:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aC = n - cp
	goto bf
W:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aF = N - aE
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aF
	if aE != N {
		goto bg
	}
	aG = 0
bh:
	aH = aG
	goto X
bg:
	aG = l3 + aF
	goto bh
Z:
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if uint32(p) < uint32(cs) {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+132))
	if uint32(ct) <= uint32(p) {
		goto o
	}
	cu = Fn4176(m, p, l2)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aK = cu
bi:
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	goto aa
o:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aK = p - cw
	goto bi
ab:
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	cx = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if uint32(q) < uint32(cx) {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aM)+132))
	if uint32(cy) <= uint32(q) {
		goto p
	}
	cz = Fn4176(m, q, l2)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aN = cz
bj:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN
	goto ac
p:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aN = q - cB
	goto bj
ad:
	aT = aR
	goto ae
ag:
	aX = *(*int32)(unsafe.Add(a, _consts[32]))
	cD = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if uint32(r) < uint32(cD) {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aX)+132))
	if uint32(cE) <= uint32(r) {
		goto q
	}
	cF = Fn4176(m, r, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aY = cF
bk:
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	goto ah
q:
	aY = r - aV
	goto bk
ai:
	aZ = *(*int32)(unsafe.Add(a, _consts[32]))
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if uint32(s) < uint32(cH) {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aZ)+132))
	if uint32(cI) <= uint32(s) {
		goto r
	}
	cJ = Fn4176(m, s, l2)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a0 = cJ
bl:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a0
	goto aj
r:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	a0 = s - cL
	goto bl
ak:
	a1 = *(*int32)(unsafe.Add(a, _consts[32]))
	cM = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if uint32(t) < uint32(cM) {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+132))
	if uint32(cN) <= uint32(t) {
		goto s
	}
	cO = Fn4176(m, t, l2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a2 = cO
bm:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2
	goto al
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	a2 = t - cQ
	goto bm
am:
	a9 = a7
	goto an
ap:
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if uint32(u) < uint32(cR) {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+132))
	if uint32(cS) <= uint32(u) {
		goto t
	}
	cT = Fn4176(m, u, l2)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	be = cT
bn:
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	goto aq
t:
	be = u - bb
	goto bn
ar:
	bf = *(*int32)(unsafe.Add(a, _consts[32]))
	cV = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if uint32(v) < uint32(cV) {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bf)+132))
	if uint32(cW) <= uint32(v) {
		goto u
	}
	cX = Fn4176(m, v, l2)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bg = cX
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bg
	goto as
u:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bg = v - cZ
	goto bo
at:
	w = e + 12
	bi = 0
	R = bh
bp:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		B = R
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
	c0 = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if uint32(x) < uint32(c0) {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)+132))
	if uint32(c1) <= uint32(x) {
		goto w
	}
	c2 = Fn4176(m, x, l2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = c4
v:
	bk = bi + 1
	if uint32(bk) < uint32(B) {
		w = w + 4
		bi = bk
		R = B
		goto bp
	}
	goto au
w:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(w))) = x - c5
	B = R
	goto v
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bm - c6
	goto aw
ax:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bn - c7
	goto ay
az:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo - c8
	goto aA
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp - c9
	goto aC
aD:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq - da
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = br - db
	goto aG
aH:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bs - dc
	goto aI
aJ:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bt - dd
	goto aK
aL:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bu - de
	goto aM
aN:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bv - df
	goto aO
aP:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bw - dg
	goto aQ
aR:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bx - dh
	goto aS
aT:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = by - di
	goto aU
aV:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz != 0 {
		goto bq
	}
br:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bA != 0 {
		goto bs
	}
bt:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bB != 0 {
		goto bu
	}
bv:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC != 0 {
		goto bw
	}
bx:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD != 0 {
		goto by
	}
bz:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bF != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c - bE
	goto aW
bq:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(c))) = bz - dj
	goto br
bs:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA - dk
	goto bt
bu:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB - dl
	goto bv
bw:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC - dm
	goto bx
by:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD - dn
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF - bE
	goto bB
aX:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG != 0 {
		goto bC
	}
bD:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bH != 0 {
		goto bE
	}
bF:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bI != 0 {
		goto bG
	}
bH:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bK != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d - bJ
	goto aY
bC:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(d))) = bG - do
	goto bD
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH - dp
	goto bF
bG:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bI - dq
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bK - bJ
	goto bJ
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	goto a0
}
func Fn4221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bB, b, bC, af, bD, P, ag, bE, bF, ah, bG, Q, j, bH, bI, ai int32
	var bJ, bK, k, bL, E, bM, bN, aj, bO, bP, bQ, bR, bS, y, bT, ak int32
	var bU, al, bV, am, bW, an, ao, bX, bY, bZ, ap, b0, b1, b2, aq, b3 int32
	var ar, b4, b5, as, b6, l, at, b7, e, R, au, b8, b9, av, ca, S int32
	var n, cb, cc, aw, cd, ce, o, cf, F, cg, ch, ax, ci, cj, ck, cl int32
	var cm, z, cn, ay, co, az, cp, aA, cq, aB, aC, cr, cs, ct, aD, aE int32
	var aF, cu, G, aG, cv, cw, cx, aH, aI, cy, aJ, cz, d, aK, cA, f int32
	var T, aL, cB, cC, aM, cD, U, p, cE, cF, aN, cG, cH, q, cI, H int32
	var cJ, cK, aO, cL, cM, cN, cO, cP, A, cQ, aP, cR, aQ, cS, aR, cT int32
	var aS, aT, cU, aU, cV, V, cW, g, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, aV, aW, c7, c8, aX, c9, da, db, dc, dd, de, df, aY, W int32
	var X, dg, c, aZ, Y, a0, dh, di, a1, dj, Z, r, dk, dl, a2, dm int32
	var dn, s, do, I, dp, dq, a3, dr, ds, dt, du, dv, B, dw, a4, dx int32
	var a5, dy, a6, dz, a7, a8, h, aa, a9, dA, dB, ba, dC, ab, t, dD int32
	var dE, bb, dF, dG, u, dH, J, dI, dJ, bc, dK, dL, dM, dN, dO, C int32
	var dP, bd, dQ, be, dR, bf, dS, bg, bh, i, ac, bi, dT, dU, bj, dV int32
	var ad, v, dW, dX, bk, dY, dZ, w, d0, K, d1, d2, bl, d3, d4, d5 int32
	var d6, d7, D, d8, bm, d9, bn, ea, bo, eb, bp, bq, br, ae, bs, ec int32
	var ed, L, bt, ee, N, bu, x, ef, eg, O, bv, bw, eh, ei, ej, bx int32
	var by, bz, ek, el, em, bA int32
	bB = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = bB
	b = Fn4225(m, l0, 320)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = b
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(af)
	if l1 == af {
		goto E
	}
F:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, _consts[32]))
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if uint32(bE) <= uint32(P) {
		goto G
	}
H:
	ah = Fn11325(m, 25543944, base.I32_rotl(P, int32(29)))
	a = m.M
	if ah == 0 {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	Q = bG
J:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != 0 {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = Fn4226(m, j, bK+17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bM&64 != 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = bN - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	if aj != 0 {
		goto c
	}
	Fn9438(m, E)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bP == 0 {
		goto L
	}
	y = k
M:
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	bT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ak = bT & 512
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bU == 0 {
		goto N
	}
O:
	am = 86
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bW
	ao = ak | am
P:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ao
d:
	bX = *(*int32)(unsafe.Add(a, _consts[32]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	Fn11878(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if l1 != 0 {
		goto Q
	}
R:
	Fn4212(m, b+204)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if as == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	l = b6
	at = as * 24
S:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if b7 != 0 {
		goto T
	}
U:
	aD = 24
	aE = at - aD
	if aE != 0 {
		l = l + aD
		at = aE
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aF == 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	G = cu
	aG = aF * 24
V:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	switch cv {
	case 0, 14:
		goto W
	default:
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn4219(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
W:
	aH = 24
	aI = aG - aH
	if aI != 0 {
		G = G + aH
		aG = aI
		goto V
	}
e:
	Fn4212(m, b+160)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aJ != 0 {
		goto X
	}
Y:
	Fn4217(m, b+4, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if c8 != 0 {
		goto f
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c9 == aX {
		goto f
	}
	da = Fn11877(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
f:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+276))
	de = Fn4220(m, dc, dd)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = de
	aY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aY == 0 {
		goto Z
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+272))
	X = Fn4225(m, aY, W<<4)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if W == 0 {
		ae = X
		goto g
	}
	c = X
	aZ = W
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if uint32(dh) <= uint32(Y) {
		goto ab
	}
ac:
	a1 = Fn11325(m, 25543944, base.I32_rotl(Y, int32(29)))
	a = m.M
	if a1 == 0 {
		goto ad
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = dj
ae:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z != 0 {
		goto af
	}
	dn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = Fn4226(m, r, dn+17)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if dp&64 != 0 {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(I)))
	a3 = dq - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto h
	}
	Fn9438(m, I)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	ds = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ds == 0 {
		goto ag
	}
	B = s
ah:
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a4 = dw & 512
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dx == 0 {
		goto ai
	}
aj:
	a6 = 86
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a6
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = dz
	a8 = a4 | a6
ak:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a8
i:
	h = c + 4
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	dA = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if uint32(dA) <= uint32(aa) {
		goto al
	}
am:
	ba = Fn11325(m, 25543944, base.I32_rotl(aa, int32(29)))
	a = m.M
	if ba == 0 {
		goto an
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = dC
ao:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab != 0 {
		goto ap
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = Fn4226(m, t, dG+17)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dI&64 != 0 {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	bc = dJ - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto j
	}
	Fn9438(m, J)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	dL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dL == 0 {
		goto aq
	}
	C = u
ar:
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	dP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bd = dP & 512
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dQ == 0 {
		goto as
	}
at:
	bf = 86
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bf
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = dS
	bh = bd | bf
au:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bh
k:
	i = c + 8
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, _consts[32]))
	dT = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if uint32(dT) <= uint32(ac) {
		goto av
	}
aw:
	bj = Fn11325(m, 25543944, base.I32_rotl(ac, int32(29)))
	a = m.M
	if bj == 0 {
		goto ax
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bj)))
	ad = dV
ay:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad != 0 {
		goto az
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = Fn4226(m, v, dZ+17)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if d1&64 != 0 {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	bl = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto l
	}
	Fn9438(m, K)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if d4 == 0 {
		goto aA
	}
	D = w
aB:
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bm = d8 & 512
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if d9 == 0 {
		goto aC
	}
aD:
	bo = 86
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bo
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = eb
	bq = bm | bo
aE:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bq
m:
	br = aZ - 1
	if br != 0 {
		c = c + 16
		aZ = br
		goto aa
	}
	ae = X
g:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ae
	if l1 == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
	ec = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(bs)+44)) = ec
	ed = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(bs)+48)) = ed
	L = *(*int32)(unsafe.Add(a, _consts[38]))
	bt = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bt != 0 {
		goto aF
	}
	bz = L
aG:
	Fn11312(m, bz)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9438(m, el)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
n:
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = bA
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(bA)
	return b
a:
	return 0
E:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(bD)
	goto F
G:
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+132))
	if uint32(P) < uint32(bF) {
		goto d
	}
	goto H
I:
	Q = 0
	goto J
K:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bH&64 != 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = bI - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto o
	}
	Fn9438(m, j)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	goto d
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = Fn11766(m, k+16, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	y = bS
	goto M
p:
	an = y
	ao = ak | 342
	goto P
N:
	al = *(*int32)(unsafe.Add(a, _consts[34]))
	if al == 0 {
		goto p
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+264)))
	if bV != 1 {
		goto p
	}
	goto O
Q:
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	if ap != 0 {
		goto aH
	}
aI:
	aq = Fn9462(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = aq
	ar = 0
	Fn11252(m, aq, 8, ar, ar)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto R
aH:
	Fn11312(m, ap)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9438(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	goto aI
T:
	e = l + 20
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, _consts[32]))
	b8 = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if uint32(b8) <= uint32(R) {
		goto aJ
	}
aK:
	av = Fn11325(m, 25543944, base.I32_rotl(R, int32(29)))
	a = m.M
	if av == 0 {
		goto aL
	}
	ca = *(*int32)(unsafe.Add(a, uint32(av)))
	S = ca
aM:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if S != 0 {
		goto aN
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = Fn4226(m, n, ce+17)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cg&64 != 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	ax = ch - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		goto q
	}
	Fn9438(m, F)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	cj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cj == 0 {
		goto aO
	}
	z = o
aP:
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	cn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ay = cn & 512
	co = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if co == 0 {
		goto aQ
	}
aR:
	aA = 86
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aA
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = cq
	aC = ay | aA
aS:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aC
r:
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	cs = Fn4211(m, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cs
	goto U
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(au)+132))
	if uint32(R) < uint32(b9) {
		goto r
	}
	goto aK
aL:
	S = 0
	goto aM
aN:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cb&64 != 0 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = cc - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto s
	}
	Fn9438(m, n)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	goto r
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = Fn11766(m, o+16, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	z = cm
	goto aP
t:
	aB = z
	aC = ay | 342
	goto aS
aQ:
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	if az == 0 {
		goto t
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(az)+264)))
	if cp != 1 {
		goto t
	}
	goto aR
X:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	d = cz
	aK = aJ * 24
aT:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if cA == 0 {
		goto b
	}
	f = d + 20
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	if uint32(cB) <= uint32(T) {
		goto aU
	}
aV:
	aM = Fn11325(m, 25543944, base.I32_rotl(T, int32(29)))
	a = m.M
	if aM == 0 {
		goto aW
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aM)))
	U = cD
aX:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if U != 0 {
		goto aY
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = Fn4226(m, p, cH+17)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if cJ&64 != 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	aO = cK - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aO
	if aO != 0 {
		goto u
	}
	Fn9438(m, H)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	cM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cM == 0 {
		goto aZ
	}
	A = q
a0:
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aP = cQ & 512
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if cR == 0 {
		goto a1
	}
a2:
	aR = 86
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aR
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = cT
	aT = aP | aR
a3:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aT
v:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = Fn11325(m, 25543944, base.I32_rotl(cU, int32(29)))
	a = m.M
	if aU == 0 {
		goto a4
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = cV
a5:
	if V == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
b:
	aV = 24
	aW = aK - aV
	if aW != 0 {
		d = d + aV
		aK = aW
		goto aT
	}
	goto Y
aU:
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+132))
	if uint32(T) < uint32(cC) {
		goto v
	}
	goto aV
aW:
	U = 0
	goto aX
aY:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cE&64 != 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = cF - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto w
	}
	Fn9438(m, p)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	goto v
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cO = Fn11766(m, q+16, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	A = cP
	goto a0
x:
	aS = A
	aT = aP | 342
	goto a3
a1:
	aQ = *(*int32)(unsafe.Add(a, _consts[34]))
	if aQ == 0 {
		goto x
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+264)))
	if cS != 1 {
		goto x
	}
	goto a2
a4:
	V = 0
	goto a5
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	g = Fn4226(m, cW, 156)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	Fn4217(m, g, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[34]))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+264)))
	if c0 != 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c1 | 128
	c2 = Fn11877(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c2
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if c4 == 0 {
		goto b
	}
	c5 = Fn11877(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = c5
	goto b
Z:
	ae = 0
	goto g
ab:
	di = *(*int32)(unsafe.Add(a, uint32(a0)+132))
	if uint32(Y) < uint32(di) {
		goto i
	}
	goto ac
ad:
	Z = 0
	goto ae
af:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if dk&64 != 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = dl - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto y
	}
	Fn9438(m, r)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto i
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	du = Fn11766(m, s+16, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	B = dv
	goto ah
z:
	a7 = B
	a8 = a4 | 342
	goto ak
ai:
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a5 == 0 {
		goto z
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+264)))
	if dy != 1 {
		goto z
	}
	goto aj
al:
	dB = *(*int32)(unsafe.Add(a, uint32(a9)+132))
	if uint32(aa) < uint32(dB) {
		goto k
	}
	goto am
an:
	ab = 0
	goto ao
ap:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dD&64 != 0 {
		goto A
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = dE - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto A
	}
	Fn9438(m, t)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	goto k
aq:
	dM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dN = Fn11766(m, u+16, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	C = dO
	goto ar
B:
	bg = C
	bh = bd | 342
	goto au
as:
	be = *(*int32)(unsafe.Add(a, _consts[34]))
	if be == 0 {
		goto B
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(be)+264)))
	if dR != 1 {
		goto B
	}
	goto at
av:
	dU = *(*int32)(unsafe.Add(a, uint32(bi)+132))
	if uint32(ac) < uint32(dU) {
		goto m
	}
	goto aw
ax:
	ad = 0
	goto ay
az:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dW&64 != 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	bk = dX - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto C
	}
	Fn9438(m, v)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	goto m
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d6 = Fn11766(m, w+16, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	D = d7
	goto aB
D:
	bp = D
	bq = bm | 342
	goto aE
aC:
	bn = *(*int32)(unsafe.Add(a, _consts[34]))
	if bn == 0 {
		goto D
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+264)))
	if ea != 1 {
		goto D
	}
	goto aD
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = 0
	bu = bt
	x = ee
a7:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ef&4 != 0 {
		goto a8
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)+16))
	O = eg
	bv = N
	bw = x + 24
a9:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if eh != 0 {
		goto ba
	}
bb:
	bx = bu - 1
	if bx != 0 {
		N = bv
		bu = bx
		x = bw
		goto a7
	}
	by = *(*int32)(unsafe.Add(a, _consts[38]))
	if by == 0 {
		goto n
	}
	bz = by
	goto aG
a8:
	O = N
	bv = N + 1
	bw = x + 16
	goto a9
ba:
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ej | 32
	goto bb
}
func Fn4250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, b, Y, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, Z, aa, ab, ac, ad, bg, bh, bi, bj, bk, bl, bm int32
	var bn, ae, D, bo, bp, af, bq, br, bs, ag, bt, ah, k, bu, x, E int32
	var y, ai, g, bv, bw, bx, by, i, bz, bA, bB, bC, aj, bD, bE, bF int32
	var bG, bH, bI, bJ, ak, F, al, bK, am, bL, bM, an, bN, bO, ao, l int32
	var bP, G, ap, bQ, bR, aq, bS, bT, ar, H, I, e, bU, J, bV, bW int32
	var bX, bY, bZ, as, b0, b1, n, b2, at, au, b3, av, b4, b5, aw, b6 int32
	var b7, ax, j, b8, K, ay, b9, ca, cb, cc, az, r, o, cd, ce, cf int32
	var cg, ch, s, t, z, L, aA, ci, aB, N, d, cj, ck, cl, cm, aC int32
	var aD, aE, aF, aG, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, u, cB, cC, cD, cE, cF, O, cG, aH, cH, cI, cJ, cK, aI int32
	var P, cL, cM, aJ, cN, cO, cP, cQ, cR, cS, cT, cU, aK, Q, cV, cW int32
	var aL, cX, cY, aM, cZ, c0, c1, c2, v, c3, c4, c5, A, c6, aN, R int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, B, di, dj, dk, dl int32
	var dm, dn, do, p, dp, dq, dr, ds, dt, du, S, dv, aO, aP, dw, T int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, f, dH, aQ, aR, dI, aS int32
	var U, aT, dJ, V, dK, dL, dM, dN, dO, aU, h, q, dP, dQ, dR, W int32
	var dS, dT, dU, dV, dW, dX, aV, C, X, dY, dZ, w, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, aW, eh, ei int32
	var ej, ek, el, em, en, c int32
	var aX, eo, ep, eq, er, es, et, eu int64
	var ev float64
	_, _, _, _, _, _, _ = dq, dx, dS, d2, d6, ea, ec
	aY = m.G0
	b = aY - 240
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Y != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	if Y == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a0 == 0 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if a1&1 == 0 {
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if a2&1 == 0 {
		goto f
	}
	a3 = Fn4251(m, l0, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = a3
b:
	m.G0 = b + 240
	return c
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if a8 == 1 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, _consts[32]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+89)))
	if bc == 1 {
		goto E
	}
F:
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	if ae == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	if D == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if af == 0 {
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bq == 1 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if br != bs {
		goto d
	}
H:
	ag = *(*int32)(unsafe.Add(a, _consts[45]))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if bt != 0 {
		goto I
	}
	ah = 0
J:
	s = ae
	t = ah
g:
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	L = s
	aA = t
K:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L)+264)))
	if ci != 0 {
		goto L
	}
	aB = L
M:
	N = aA
	d = aB
p:
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if cj == 0 {
		goto N
	}
O:
	if d == 0 {
		goto h
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cz&1 == 0 {
		goto h
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if cA != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 13 <= uint32(cB) {
		goto P
	}
Q:
	cE = Fn12066(m, u+16, 4)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aI = cE
R:
	if aI == 0 {
		goto h
	}
	P = 0
	cL = *(*int32)(unsafe.Add(a, _consts[22]))
	if cL != 0 {
		c = P
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = cM + 16
	if l1 == 8 {
		goto S
	}
	Fn11856(m, 1, aJ)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	c = P
	goto b
A:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aZ&1 != 0 {
		goto C
	}
	goto B
f:
	a5 = *(*int32)(unsafe.Add(a, _consts[49]))
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		c = a6
		goto b
	}
a:
	return 0
D:
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	a9 = Fn4251(m, l0, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = a9
	goto b
q:
	ei = *(*int32)(unsafe.Add(a, _consts[40]))
	if ei != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	el = *(*int32)(unsafe.Add(a, _consts[49]))
	em = m.T0[el].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	c = em
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 88
	bd = *(*int32)(unsafe.Add(a, _consts[50]))
	be = Fn12022(m, bd, 7, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == -1 {
		goto U
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	if bl != 2 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, _consts[32]))
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(bm)+89)) = uint8(bn)
	goto F
U:
	Z = *(*int32)(unsafe.Add(a, _consts[51]))
	aa = *(*int32)(unsafe.Add(a, _consts[52]))
	if aa == 0 {
		goto V
	}
	ac = aa
W:
	if uint32(Z) <= 76 {
		goto X
	}
	ad = 0
Y:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[53]))))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bi = Fn27816(m, bg+24457136, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	Fn4139(m, 4, 9241797, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto q
V:
	ab = 25709480
	*(*int32)(unsafe.Add(a, _consts[52])) = ab
	ac = ab
	goto W
X:
	ad = Z
	goto Y
Z:
	z = 0
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	if o == z {
		N = z
		d = z
		goto p
	}
	L = o
	aA = z
	goto K
r:
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	N = e
	d = 0
	goto p
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bu == 1 {
		goto aa
	}
	g = Fn4243(m, k)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if g != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	bw = *(*int32)(unsafe.Add(a, _consts[49]))
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c = bx
	goto b
G:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if bo != 1 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, _consts[39]))
	if bp == 0 {
		goto H
	}
	goto d
I:
	ah = ag
	goto J
c:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bU != 0 {
		goto s
	}
	J = 0
	bV = *(*int32)(unsafe.Add(a, _consts[55]))
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != -1 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, _consts[22]))
	if bY != 0 {
		c = J
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = bZ + 16
	if l1 == 8 {
		goto ac
	}
	Fn11856(m, 1, as)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	c = J
	goto b
ab:
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	ak = bJ + 24
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if al == F {
		goto ad
	}
	am = al
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	bM = *(*int32)(unsafe.Add(a, _consts[56]))
	an = bM ^ am
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bO = base.I32_rem_u_s(an, bN)
	ao = *(*int32)(unsafe.Add(a, uint32(bL+bO<<2)))
	if ao == 0 {
		H = F
		goto k
	}
	l = ao
af:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if bP != an {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if g != G {
		goto ag
	}
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bS != 1 {
		H = aq
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	I = bT
ai:
	if I != 0 {
		s = I
		t = g
		goto g
	}
	e = g
	goto c
t:
	i = 0
	if x == i {
		e = i
		goto c
	}
	if y != 58 {
		e = i
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E+17))))
	if bz != 47 {
		e = i
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(E+18))))
	if bA != 47 {
		e = i
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 7 <= uint32(bB) {
		goto aj
	}
ak:
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	bG = *(*int32)(unsafe.Add(a, _consts[49]))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c = bH
	goto b
aa:
	x = 0
al:
	E = x + k
	y = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if uint32((y-48)&255) < 10 {
		goto u
	}
	if uint32((y&223-65)&255) < 26 {
		goto u
	}
	ai = y - 43
	if 3 < uint32(ai) {
		goto t
	}
	if ai == 1 {
		goto t
	}
u:
	x = x + 1
	goto al
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = k + 19
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bC^1701603686|(bD^791624293) == 0 {
		e = i
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bE^1918986352|(bF^791624306) == 0 {
		e = i
		goto c
	}
	goto ak
ad:
	bK = Fn11765(m, g)
	a = m.M
	am = bK
	goto ae
k:
	I = H
	goto ai
am:
	H = F
	goto k
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ar != 0 {
		l = ar
		goto af
	}
	goto am
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ap != bQ {
		goto l
	}
	bR = Fn27942(m, G+16, g+16, ap)
	a = m.M
	if bR != 0 {
		goto l
	}
	goto ah
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[32]))
	at = b2 + 24
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if au == 0 {
		goto an
	}
	av = au
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(at)))
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	aw = b5 ^ av
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	b7 = base.I32_rem_u_s(aw, b6)
	ax = *(*int32)(unsafe.Add(a, uint32(b4+b7<<2)))
	if ax != 0 {
		goto ap
	}
aq:
	r = 0
v:
	if r == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if e == 0 {
		goto Z
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+264)))
	if cd != 0 {
		s = o
		t = e
		goto g
	}
	Fn4229(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn4248(m, e, r)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn4228(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ch != 1 {
		s = o
		t = e
		goto g
	}
	s = o
	t = e
	goto g
ac:
	Fn11856(m, 2, as)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	c = J
	goto b
an:
	b3 = Fn11765(m, n)
	a = m.M
	av = b3
	goto ao
ap:
	j = ax
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b8 != aw {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if n != K {
		goto as
	}
at:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cb != 1 {
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = cc
	goto v
m:
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if az != 0 {
		j = az
		goto ar
	}
	goto aq
as:
	ay = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ay != b9 {
		goto m
	}
	ca = Fn27942(m, K+16, n+16, ay)
	a = m.M
	if ca != 0 {
		goto m
	}
	goto at
au:
	r = j
	goto v
L:
	aB = 0
	goto M
N:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ck = *(*int32)(unsafe.Add(a, _consts[50]))
	cl = Fn12022(m, ck, 8, b - -64)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != -1 {
		cy = 1
		*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(cy)
		goto O
	}
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	aD = *(*int32)(unsafe.Add(a, _consts[52]))
	if aD == 0 {
		goto av
	}
	aF = aD
aw:
	if uint32(aC) <= 76 {
		goto ax
	}
	aG = 0
ay:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[53]))))
	co = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	cp = Fn27816(m, cn+24457136, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	Fn4139(m, 4, 9241902, b+48)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[40]))
	if cs != 0 {
		goto az
	}
	cv = *(*int32)(unsafe.Add(a, _consts[49]))
	cw = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	c = cw
	goto b
av:
	aE = 25709480
	*(*int32)(unsafe.Add(a, _consts[52])) = aE
	aF = aE
	goto aw
ax:
	aG = aC
	goto ay
az:
	ct = Fn4251(m, l0, l1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = ct
	goto b
h:
	if d == 0 {
		v = d
		goto w
	}
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cP&1 == 0 {
		v = d
		goto w
	}
	eo = *(*int64)(unsafe.Add(a, uint32(d)+256))
	if eo == 0 {
		f = d
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[59]))
	if cQ != 0 {
		goto aA
	}
aB:
	cR = Fn4241(m, d, l0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != -1 {
		goto aC
	}
	Fn4229(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+264)))
	if cU != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = 0
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+264)) = uint8(aK)
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+308))
	aL = cV + cW
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aL
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if cX != aK {
		goto n
	}
	ev = *(*float64)(unsafe.Add(a, _consts[61]))
	cY = *(*int32)(unsafe.Add(a, _consts[62]))
	if base.F64_le(ev, base.F64_div(base.F64_convert_i32_u(aL), base.F64_convert_i32_s(cY))) == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	Fn4237(m, base.B2i32(cZ == c0))
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
n:
	Fn4228(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	v = 0
w:
	if v != 0 {
		A = v
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c3 == 0 {
		A = v
		goto x
	}
	c4 = Fn4181(m, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	A = c4
x:
	if A != 0 {
		f = A
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[63]))
	aN = *(*int32)(unsafe.Add(a, uint32(c6)+36))
	R = *(*int32)(unsafe.Add(a, _consts[32]))
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c7 + 1
	c8 = *(*int32)(unsafe.Add(a, _consts[60]))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+16)))
	if c9 == 0 {
		goto aD
	}
aE:
	db = *(*int32)(unsafe.Add(a, _consts[40]))
	if db != 0 {
		goto aF
	}
	de = *(*int32)(unsafe.Add(a, _consts[49]))
	df = m.T0[de].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	c = df
	goto b
aG:
	O = Fn9494(m, u+23)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aH = Fn27963(m, O, 9212461)
	a = m.M
	if aH != 0 {
		goto aH
	}
aI:
	cI = Fn12066(m, O, 4)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn9438(m, O)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aI = cI
	goto R
P:
	cC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(u+19)))
	if cC^1918986352|(cD^791624306) == 0 {
		goto aG
	}
	goto Q
aH:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(aH)+5)) = uint8(cH)
	goto aI
S:
	Fn11856(m, 2, aJ)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c = P
	goto b
aJ:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	Fn11865(m, aW, 9228203, b+32)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30064771073
	Fn11865(m, 1, 9228203, b+16)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dY = *(*int32)(unsafe.Add(a, uint32(C)+252))
	dZ = *(*int32)(unsafe.Add(a, _consts[64]))
	w = dY & (dZ ^ -1)
	if w != 0 {
		goto aL
	}
aM:
	ee = Fn4172(m, C, X)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	c = ee
	goto b
i:
	dH = *(*int32)(unsafe.Add(a, uint32(f)+304))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = dH + aQ
	aR = *(*int32)(unsafe.Add(a, _consts[32]))
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = dI + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[44]))
	if U == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aT == 0 {
		goto e
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if dJ == 1 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto e
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+24)))
	if dK != 73 {
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(V)+16))
	switch dL - 4 {
	case 0, 12:
		goto j
	default:
	}
e:
	dM = Fn11297(m, 25636236, aS)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		goto j
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+265)))
	if dO != 1 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if 4294967289 <= uint32(h) {
		goto aK
	}
	if h == -8 {
		goto aJ
	}
	q = Fn9485(m, h+8)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(q)+3)) = dQ
	dR = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if h == 0 {
		goto y
	}
	if h == 0 {
		goto y
	}
	base.MemoryCopy(m, q+7, aU+16, h)
y:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h+q+7))) = uint8(W)
	dS = Fn9261(m, q, W, b+88, W)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn9438(m, q)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
j:
	eu = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(f)+296)) = eu
	dV = *(*int32)(unsafe.Add(a, uint32(f)+268))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+276))
	Fn11859(m, dV, dW)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(aV)
	C = f
	X = aV
	goto o
aA:
	ep = *(*int64)(unsafe.Add(a, uint32(d)+312))
	eq = *(*int64)(unsafe.Add(a, _consts[67]))
	if eq <= ep {
		f = d
		goto i
	}
	goto aB
aC:
	er = *(*int64)(unsafe.Add(a, _consts[67]))
	es = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = er + es
	f = d
	goto i
aN:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	dh = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(dh)
	B = Fn4252(m, l0, l1, b+88)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(dj)
	if B != 0 {
		goto aO
	}
aP:
	Fn11867(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn11868(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = du
	goto b
aD:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(R)+81)))
	if da != 1 {
		goto aN
	}
	goto aE
aF:
	dc = Fn4251(m, l0, l1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	c = dc
	goto b
aQ:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+239)))
	if S != 1 {
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, _consts[63]))
	aO = *(*int32)(unsafe.Add(a, uint32(dv)+36))
	if uint32(aO) <= uint32(aN) {
		goto z
	}
	aP = aO
aR:
	dw = *(*int32)(unsafe.Add(a, _consts[63]))
	T = aP - 1
	dx = Fn11311(m, dw, T)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if uint32(aN) < uint32(T) {
		aP = T
		goto aR
	}
z:
	et = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(p)+296)) = et
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if dz == 1 {
		goto aS
	}
	Fn11867(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn11868(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	C = p
	X = S
	goto o
aO:
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if dk == 1 {
		goto aT
	}
aU:
	dn = Fn11206(m, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	p = Fn4247(m, B, N, b+239)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = Fn11206(m, dn)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if p != 0 {
		goto aQ
	}
	goto aP
aT:
	dl = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(B)+268)) = dl
	dm = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(B)+276)) = dm
	goto aU
aS:
	dA = 0
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(p)+268))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+276))
	Fn11859(m, dB, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn11868(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	C = p
	X = S
	goto o
aL:
	if w&1 != 0 {
		goto aV
	}
aW:
	if w&2 != 0 {
		goto aX
	}
aY:
	if w&4 != 0 {
		goto aZ
	}
a0:
	ec = 25543920
	ed = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ed | w
	goto aM
aV:
	d0 = *(*int32)(unsafe.Add(a, _consts[72]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+292))
	d2 = Fn9854(m, d1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aW
aX:
	d4 = *(*int32)(unsafe.Add(a, _consts[72]))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+296))
	d6 = Fn9854(m, d5)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto aY
aZ:
	d8 = *(*int32)(unsafe.Add(a, _consts[72]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+300))
	ea = Fn9854(m, d9)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto a0
T:
	ej = Fn4251(m, l0, l1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	c = ej
	goto b
}
func Fn7563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aA, e, b, b6, b7, aB, b8, aC, b9, ca, aD, u, aE, aF, aG, v int32
	var aH, w, cb, I, aI, aJ, f, x, cc, cd, ce, p, d, aK, aL, cf int32
	var aM, cg, aN, y, J, aO, ch, ci, cj, ck, cl, aP, aQ, cm, cn, aR int32
	var aS, co, g, aT, cp, cq, cr, aU, cs, aV, aW, ct, cu, cv, cw, h int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, i, cG, cH, K, q, cI, L int32
	var N, aX, aY, cJ, aZ, cK, cL, cM, cN, cO, cP, cQ, a0, cR, cS, cT int32
	var cU, z, cV, cW, A, a1, O, cX, cY, a2, cZ, c0, c1, c2, c3, a3 int32
	var P, Q, a4, c4, a5, c5, c6, a6, R, a7, S, r, c7, c8, c9, a8 int32
	var da, a9, ba, T, bb, U, V, db, bc, W, dc, dd, bd, de, be, bf int32
	var X, bg, bh, n, Y, df, dg, bi, Z, dh, aa, di, dj, bj, dk, bk int32
	var bl, bm, bn, B, bo, C, ab, bp, bq, dl, ac, dm, dn, D, br, ad int32
	var bs, bt, do, ae, E, bu, af, dp, ag, dq, dr, bv, ds, bw, bx, by int32
	var bz, j, bA, ah, dt, ai, du, dv, bB, dw, bC, aj, bD, bE, dx, dy int32
	var bF, dz, bG, bH, ak, dA, al, dB, dC, dD, bI, k, dE, l, o, bJ int32
	var bK, dF, dG, am, bL, an, F, bM, bN, dH, ao, dI, dJ, bO, G, ap int32
	var bP, bQ, dK, aq, H, ar, dL, as, dM, dN, bR, dO, bS, bT, bU, dP int32
	var dQ, s, bV, bW, bX, dR, dS, t, c, dT, bY, dU, dV, dW, bZ, dX int32
	var dY, b0, dZ, at, d0, au, d1, d2, d3, av, b1, d4, d5, aw, d6, ax int32
	var d7, d8, d9, ay, b2, ea, eb, b3, b4, ec, ed, ee, b5 int32
	var az float64
	_, _, _, _, _, _, _, _, _, _, _ = cm, c8, dc, di, dq, du, dB, dM, dR, d1, d7
	aA = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b6&32 != 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(b) <= uint32(b7) {
		goto j
	}
	if l6 == 0 {
		goto k
	}
	u = l6
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aE == 0 {
		goto c
	}
	aF = 0
	aG = 16
	v = l4 + aG
	aH = e + -2
	w = e + -1
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = base.B2i32(l7 == 2)
	aI = aA
	aJ = aE
	f = cb
	x = aA
m:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cc&4 != 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = ce
	d = cd
	aK = x
	aL = f + 24
o:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch cf {
	case 0:
		goto b
	default:
		aN = 1
		y = f
	case 12:
		goto p
	}
q:
	if d != 0 {
		goto r
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
e:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aR == 10 {
		goto s
	}
	g = y
	aT = aR
t:
	switch aT&255 - 1 {
	case 0, 8:
		goto b
	default:
	case 6:
		goto f
	case 7:
		goto u
	}
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R != 0 {
		goto w
	}
	if l4 == 0 {
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bc = bb
	W = bb
y:
	dc = Fn11736(m, l1, W, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = de
	bf = bd
	X = bc
	bg = W
z:
	if X != 0 {
		goto A
	}
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bg
	n = bh
	Y = 0
g:
	if a6 != 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	B = n
E:
	if p < 0 {
		goto F
	}
	dn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(dn)
	D = p
	br = w
G:
	ad = br - 1
	bs = 10
	bt = base.I32_div_u_s(D, bs)
	do = D - bt*bs | 48
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(do)
	if 9 < uint32(D) {
		D = bt
		br = ad
		goto G
	}
	ae = ad
H:
	E = w - ae
	if B != 0 {
		goto I
	}
	ag = E
J:
	dq = Fn11736(m, l1, ag, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = ag
	bx = bv
	by = ds
K:
	if E != 0 {
		goto L
	}
M:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bw
	j = bz
N:
	if Y == 0 {
		goto O
	}
	if j == 0 {
		goto P
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = j
	bH = dz
Q:
	ak = bH + 1
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ak) < uint32(dA) {
		bI = bG
		k = ak
		goto R
	}
	al = ak
S:
	dB = Fn11736(m, l1, al, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = dD
	k = al
R:
	dE = 61
	*(*uint8)(unsafe.Add(a, uint32(bI+k+15))) = uint8(dE)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	o = g
T:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bJ != 8 {
		goto U
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(b4)+308))
	if ec != 0 {
		o = b3 + 48
		goto T
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	Fn11873(m, 8756994, b)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
b:
	b5 = aJ - 1
	if b5 != 0 {
		aI = d
		aJ = b5
		f = aL
		x = aK
		goto m
	}
c:
	m.G0 = b - -64
	return
j:
	aB = 0
	Fn11869(m, aB, 9223521, aB)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		goto c
	}
a:
	return
k:
	aC = *(*int32)(unsafe.Add(a, _consts[74]))
	b9 = *(*int32)(unsafe.Add(a, _consts[75]))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if ca != 0 {
		goto V
	}
	aD = b9
W:
	u = aD
	goto l
V:
	aD = aC
	goto W
n:
	p = x
	d = aI
	aK = x + 1
	aL = f + 16
	goto o
p:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if cg == 0 {
		goto b
	}
	aN = 0
	y = aM
	goto q
X:
	cm = Fn9852(m, d, e+-32, e+-36, e+-40)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto e
r:
	J = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	if l5 != 0 {
		goto Y
	}
	aP = aO
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	goto e
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(l5)))
	ci = Fn11545(m, ch, d, aN)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ck == 0 {
		goto X
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = cl
	goto Z
f:
	if d != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	i = Fn11843(m, e+-32, 0, 8961680, e+-48)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if base.B2i32(l2 != aF)&base.B2i32(l4 != aF) != 0 {
		goto ab
	}
	if l4 != 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l2 != 0 {
		goto ad
	}
	cT = Fn11778(m, a0, i, 9131070, 3)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	z = cT
d:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	A = z
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a1&64 == 0 {
		goto ae
	}
af:
	O = 0
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch cX - 7 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		P = O
		Q = O
	}
i:
	a4 = 0
	Fn7563(m, P, l1, a4, a4, A, Q, u, l7)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a5&64 == 0 {
		goto ai
	}
aj:
	Fn9438(m, A)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
u:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+19)))
	if cr&16 != 0 {
		goto v
	}
	aU = 0
	Fn8924(m, aU, 8192, 9251738, aU)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto f
s:
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	g = aS + 8
	aT = co
	goto t
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l7 == 2 {
		goto ak
	}
	cv = Fn7984(m, aW, aV)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	h = cv
al:
	if l4 != 0 {
		goto am
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cD = Fn11778(m, h+16, cC, 9131070, 3)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	A = cD
	goto h
ak:
	ct = Fn7988(m, aW, aV)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	h = ct
	goto al
am:
	cx = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cz = Fn11779(m, v, cx, h+16, cy, 9131067, 6)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	A = cz
	goto h
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	K = cH + (i + (l3 + 6))
	q = Fn9485(m, K&-8+24)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	L = q + 16
	N = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if N != 0 {
		goto an
	}
ao:
	aX = L + N
	if l3 != 0 {
		goto ap
	}
aq:
	aY = l3 + aX
	if i != 0 {
		goto ar
	}
as:
	aZ = i + aY
	cK = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(aZ)+4)) = uint16(cK)
	cL = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cL
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(L+K))) = uint8(cM)
	z = q
	goto d
an:
	base.MemoryCopy(m, L, v, N)
	goto ao
ap:
	base.MemoryCopy(m, aX, l2, l3)
	goto aq
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, aY, cJ, i)
	goto as
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cP = Fn11779(m, v, cN, cO, i, 9131067, 6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	z = cP
	goto d
ad:
	cR = Fn11779(m, l2, l3, a0, i, 9131070, 3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	z = cR
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a1 | 32
	goto af
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c3 == 8 {
		goto at
	}
	a3 = 0
au:
	P = c1
	Q = a3
	goto i
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	P = cY
	Q = O
	goto i
at:
	a3 = g
	goto au
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5 & -97
	goto aj
av:
	U = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	V = U + r
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(V) < uint32(db) {
		be = r
		bf = T
		X = U
		bg = V
		goto z
	}
	bc = U
	W = V
	goto y
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	r = a7 + S
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c7) <= uint32(r) {
		goto aw
	}
	a9 = R
	ba = a7
ax:
	if S != 0 {
		goto ay
	}
az:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	if l4 != 0 {
		goto av
	}
	n = T
	Y = 1
	goto g
aw:
	c8 = Fn11736(m, l1, r, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = da
	goto ax
ay:
	base.MemoryCopy(m, a9+ba+16, u+aG, S)
	goto az
x:
	n = 0
	Y = 1
	goto g
A:
	base.MemoryCopy(m, be+bf+16, v, X)
	goto B
C:
	Fn7989(m, l1, a6, c6, I)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = dg
	goto N
D:
	if n != 0 {
		goto aA
	}
	aa = l3
aB:
	di = Fn11736(m, l1, aa, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = aa
	bl = dk
	bm = bj
aC:
	if l3 != 0 {
		goto aD
	}
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bk
	B = bn
	goto E
aA:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = bi + l3
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Z) < uint32(dh) {
		bk = Z
		bl = bi
		bm = n
		goto aC
	}
	aa = Z
	goto aB
aD:
	base.MemoryCopy(m, bl+bm+16, l2, l3)
	goto aE
F:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(bo)
	C = bo - p
	ab = aH
aF:
	bp = 10
	bq = base.I32_div_u_s(C, bp)
	dl = C - bq*bp | 48
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(dl)
	ac = ab - 1
	if 9 < uint32(C) {
		C = bq
		ab = ac
		goto aF
	}
	dm = 45
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(dm)
	ae = ac
	goto H
I:
	bu = *(*int32)(unsafe.Add(a, uint32(B)+12))
	af = bu + E
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(af) < uint32(dp) {
		bw = af
		bx = B
		by = bu
		goto K
	}
	ag = af
	goto J
L:
	base.MemoryCopy(m, bx+by+16, ae, E)
	goto M
O:
	if j == 0 {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = bA + 3
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ah) < uint32(dt) {
		bC = j
		aj = ah
		bD = bA
		goto aH
	}
	ai = ah
aI:
	du = Fn11736(m, l1, ai, 0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = bB
	aj = ai
	bD = dw
aH:
	bE = bC + bD
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(bE)+18)) = uint8(dx)
	dy = int32(*(*uint16)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(bE)+16)) = uint16(dy)
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = aj
	bG = bF
	bH = aj
	goto Q
aG:
	ai = 3
	goto aI
P:
	al = 1
	goto S
U:
	switch bJ - 3 {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	default:
	}
	if l == 0 {
		goto aN
	}
	at = k + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(at) < uint32(d0) {
		av = at
		b1 = l
		goto aO
	}
	au = at
aP:
	d1 = Fn11736(m, l1, au, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = au
	b1 = d3
aO:
	d4 = 48
	*(*uint8)(unsafe.Add(a, uint32(av+b1+15))) = uint8(d4)
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = av
	goto b
aJ:
	if l == 0 {
		goto aQ
	}
	aw = k + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aw) < uint32(d6) {
		ay = aw
		b2 = l
		goto aR
	}
	ax = aw
aS:
	d7 = Fn11736(m, l1, ax, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = ax
	b2 = d9
aR:
	ea = 49
	*(*uint8)(unsafe.Add(a, uint32(ay+b2+15))) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = ay
	goto b
aL:
	az = *(*float64)(unsafe.Add(a, uint32(o)))
	dQ = m.G0
	s = dQ - 1088
	m.G0 = s
	bV = 1
	bW = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(bW) <= uint32(bV) {
		goto aT
	}
	bX = bW
aU:
	dR = Fn11793(m, az, bX, 46, 69, s)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	t = Fn27955(m, s)
	a = m.M
	c = Fn9485(m, t&-8+24)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	bY = c + 16
	if t != 0 {
		goto aV
	}
aW:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(t+bY))) = uint8(dU)
	if base.F64_ne(az, az) != 0 {
		goto aX
	}
	bZ = 534
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bZ
	m.G0 = s + 1088
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn7989(m, l1, c+16, dX, I)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b0&64 != 0 {
		goto b
	}
	if b0&128 != 0 {
		goto aZ
	}
	Fn9438(m, c)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
aK:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am < 0 {
		goto a0
	}
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(dJ)
	bO = w
	G = am
a1:
	ap = bO - 1
	bP = 10
	bQ = base.I32_div_u_s(G, bP)
	dK = G - bQ*bP | 48
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(dK)
	if 9 < uint32(G) {
		bO = ap
		G = bQ
		goto a1
	}
	aq = ap
a2:
	H = w - aq
	if l != 0 {
		goto a3
	}
	as = H
a4:
	dM = Fn11736(m, l1, as, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dO = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = as
	bT = bR
	bU = dO
a5:
	if H != 0 {
		goto a6
	}
a7:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = bS
	goto b
aM:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	dF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Fn7989(m, l1, bK+16, dF, I)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
a0:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(bL)
	an = aH
	F = bL - am
a8:
	bM = 10
	bN = base.I32_div_u_s(F, bM)
	dH = F - bN*bM | 48
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dH)
	ao = an - 1
	if 9 < uint32(F) {
		an = ao
		F = bN
		goto a8
	}
	dI = 45
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(dI)
	aq = ao
	goto a2
a3:
	ar = H + k
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ar) < uint32(dL) {
		bS = ar
		bT = l
		bU = k
		goto a5
	}
	as = ar
	goto a4
a6:
	base.MemoryCopy(m, bT+bU+16, aq, H)
	goto a7
aT:
	bX = bV
	goto aU
aV:
	base.MemoryCopy(m, bY, s, t)
	goto aW
aX:
	Fn11636(m, 6)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = dW | 512
	goto aY
aZ:
	Fn27978(m, c)
	a = m.M
	goto b
aN:
	au = 1
	goto aP
aQ:
	ax = 1
	goto aS
}
func Fn11171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, K, L, c, w, x, N, y, z, O, A, B, P, aH, aI, aJ int32
	var aK, aL, aM, j, k, l, n, Q, R, S, T, U, V, W, X, Y int32
	var o, p, f, g, Z, aN, aO, aP, aa, ab, q, r, h, i, ac, aQ int32
	var aR, aS, ad, ae, s, t, C, D, u, v, E, F, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, af, ag, ah, ai, aj, ak, al, am, a4 int32
	var an, a5, a6, ao, a7, ap, a8, a9, ba, bb, aq, bc, bd, ar, as, be int32
	var at, au, bf, bg, bh, bi, bj, bk, bl, av, bm, aw, ax, bn, ay, az int32
	var aA, aB, bo, aC, aD, b, bp, bq, br, G, bs, bt, e, bu, H, bv int32
	var aE, aF, bw, bx, by, bz, aG, I, bA, bB, d, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	J = *(*int32)(unsafe.Add(a, _consts[81]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[82]))))
	c = *(*int32)(unsafe.Add(a, uint32(J+L<<2)))
	switch L - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		b = c
	case 8, 9, 10, 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	case 18:
		goto E
	case 19:
		goto F
	case 20:
		goto G
	case 30:
		goto H
	case 33:
		goto I
	case 34:
		goto J
	case 35:
		goto K
	case 36:
		goto L
	case 41:
		goto M
	case 60:
		goto N
	case 62:
		goto O
	case 64:
		goto P
	case 65:
		goto Q
	case 77:
		goto R
	case 80:
		goto S
	case 115:
		goto T
	case 116:
		goto U
	case 149:
		goto V
	case 189:
		goto W
	}
a:
	bp = *(*int32)(unsafe.Add(a, _consts[83]))
	if b&65536 != 0 {
		goto X
	}
	G = 0
Y:
	if b&131072 != 0 {
		goto Z
	}
	e = G
aa:
	if uint32(b) < 262144 {
		d = e
		goto c
	}
	if b&524288 != 0 {
		goto ab
	}
	if b&1048576 != 0 {
		goto ac
	}
	if b&262144 != 0 {
		goto ad
	}
	if b&16777216 != 0 {
		goto ae
	}
	if b&2097152 != 0 {
		goto af
	}
	if b&33554432 == 0 {
		d = e
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	d = e<<1 | base.B2i32(bB != -1)
c:
	bC = *(*int32)(unsafe.Add(a, uint32(bp+(d+b&65535)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC
	return
b:
	b = c
	goto a
V:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J+K<<2)+2)))
	if bo&128 == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aD) <= uint32(aC) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aC)
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bM, int64(32))
	goto b
A:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aB) <= uint32(aA) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aA)
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bL, int64(32))
	goto b
W:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if bn != 1 {
		goto ag
	}
	ay = c
ah:
	if l1&2047 == 128 {
		goto ai
	}
	az = c
aj:
	b = az
	goto a
U:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bm != 0 {
		goto ak
	}
	aw = 69006
al:
	if l1&1025 != 0 {
		goto am
	}
	ax = aw
an:
	b = ax
	goto a
T:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 12 < uint32(bi) {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if bj != 1 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+9)))
	if bl != 0 {
		goto ao
	}
	av = 3481
ap:
	b = av
	goto a
S:
	if l2&1987 != 0 {
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if bf == 1 {
		goto aq
	}
ar:
	b = 200053
	goto a
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if be == 8 {
		goto as
	}
	at = c
at:
	if l1&2046 == 128 {
		goto au
	}
	au = c
av:
	b = au
	goto a
Q:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bd) < 13 {
		goto aw
	}
	ar = c
ax:
	if l1&1025 != 0 {
		goto ay
	}
	as = ar
az:
	b = as
	goto a
P:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if a8 != 1 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+9)))
	if bb != 0 {
		goto aA
	}
	aq = 3480
aB:
	b = aq
	goto a
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 == 1022 {
		goto aC
	}
	ap = c
aD:
	b = ap
	goto a
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aE
	}
	ao = c
aF:
	b = ao
	goto a
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l0) < uint32(a4) {
		goto aG
	}
	an = c
aH:
	b = an
	goto a
L:
	if l3 == 16 {
		goto aI
	}
	al = 3429
aJ:
	if l1 == 16 {
		goto aK
	}
	am = c
aL:
	b = am
	goto a
K:
	if l3 == 16 {
		goto aM
	}
	aj = 3427
aN:
	if l1 == 16 {
		goto aO
	}
	ak = c
aP:
	b = ak
	goto a
J:
	if l3 == 16 {
		goto aQ
	}
	ah = 527712
aR:
	if l1 == 16 {
		goto aS
	}
	ai = c
aT:
	b = ai
	goto a
I:
	if l3 == 16 {
		goto aU
	}
	af = 527708
aV:
	if l1 == 16 {
		goto aW
	}
	ag = c
aX:
	b = ag
	goto a
H:
	switch l1 - 16 {
	case 0:
		b = 68966
		goto a
	default:
	case 16:
		goto aY
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if a1 == 1 {
		goto aZ
	}
	if l1&961 != 0 {
		b = c
		goto a
	}
a0:
	b = 68976
	goto a
G:
	if l1 != 16 {
		goto m
	}
	if l2 != 16 {
		goto m
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aX == 1 {
		goto a1
	}
a2:
	b = 2297028
	goto a
F:
	if l1 != 16 {
		goto n
	}
	if l2 != 16 {
		goto n
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aT == 1 {
		goto a3
	}
a4:
	b = 2296878
	goto a
d:
	b = 10685395
	goto a
o:
	if l1 != 32 {
		goto b
	}
	if l2 != 32 {
		goto b
	}
	if F != 1 {
		goto d
	}
	if E == 1 {
		b = c
		goto a
	}
	goto d
e:
	b = 10685320
	goto a
E:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(v) <= uint32(u) {
		goto a5
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(u)
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bK, int64(32))
	E = u
	F = v
a6:
	if l1 != 16 {
		goto o
	}
	if l2 != 16 {
		goto o
	}
	if F != 1 {
		goto e
	}
	if E == 1 {
		b = c
		goto a
	}
	goto e
f:
	b = 10685245
	goto a
p:
	if l1 != 32 {
		goto b
	}
	if l2 != 32 {
		goto b
	}
	if D != 1 {
		goto f
	}
	if C == 1 {
		b = c
		goto a
	}
	goto f
g:
	b = 10685170
	goto a
D:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(t) <= uint32(s) {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(s)
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bJ, int64(32))
	C = s
	D = t
a8:
	if l1 != 16 {
		goto p
	}
	if l2 != 16 {
		goto p
	}
	if D != 1 {
		goto g
	}
	if C == 1 {
		b = c
		goto a
	}
	goto g
C:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(r) <= uint32(q) {
		goto a9
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(q)
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bI, int64(32))
	h = r
	i = q
ba:
	if l1 != 16 {
		goto q
	}
	if l2 != 16 {
		goto q
	}
	if h != 1 {
		goto e
	}
	if i != 1 {
		goto e
	}
	b = c
	goto a
B:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(p) <= uint32(o) {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(o)
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bH, int64(32))
	f = p
	g = o
bc:
	if l1 != 16 {
		goto r
	}
	if l2 != 16 {
		goto r
	}
	if f != 1 {
		goto g
	}
	if g != 1 {
		goto g
	}
	b = c
	goto a
z:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(k) <= uint32(j) {
		goto bd
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(j)
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bG, int64(32))
	l = k
	n = j
be:
	if l2 != 16 {
		goto h
	}
	if l1 != 16 {
		goto h
	}
	if l3 != 16 {
		goto h
	}
	Q = 8587943
	if n != 1 {
		goto bf
	}
	R = c
bg:
	if l != 1 {
		goto bh
	}
	S = R
bi:
	b = S
	goto a
y:
	if l2 != 16 {
		goto i
	}
	if l1 != 16 {
		goto i
	}
	if l3 != 16 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aH == 1 {
		goto bj
	}
bk:
	b = 199260
	goto a
x:
	if l2 != 16 {
		goto j
	}
	if l1 != 16 {
		goto j
	}
	if l3 != 16 {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if x == 1 {
		goto bl
	}
bm:
	N = 8587793
	if uint32(w&255) <= uint32(x) {
		b = N
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(x)
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bD, int64(32))
	b = N
	goto a
j:
	if l1 != 16 {
		goto s
	}
	if l2 != 16 {
		goto s
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if z == 1 {
		goto bn
	}
bo:
	O = 8587818
	if uint32(y&255) <= uint32(z) {
		b = O
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(z)
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bE, int64(32))
	b = O
	goto a
bl:
	if w&255 == 1 {
		b = c
		goto a
	}
	goto bm
s:
	if l1 != 32 {
		goto b
	}
	if l2 != 32 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if B == 1 {
		goto bp
	}
bq:
	P = 8587843
	if uint32(A&255) <= uint32(B) {
		b = P
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(B)
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bF, int64(32))
	b = P
	goto a
bn:
	if y&255 == 1 {
		b = c
		goto a
	}
	goto bo
bp:
	if A&255 == 1 {
		b = c
		goto a
	}
	goto bq
i:
	if l1 != 16 {
		goto t
	}
	if l2 != 16 {
		goto t
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aJ == 1 {
		goto br
	}
bs:
	b = 199285
	goto a
bj:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aI == 1 {
		b = c
		goto a
	}
	goto bk
t:
	if l1 != 32 {
		goto b
	}
	if l2 != 32 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aL == 1 {
		goto bt
	}
bu:
	b = 199310
	goto a
br:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aK == 1 {
		b = c
		goto a
	}
	goto bs
bt:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aM == 1 {
		b = c
		goto a
	}
	goto bu
bd:
	l = j
	n = k
	goto be
h:
	if l1 != 16 {
		goto u
	}
	if l2 != 16 {
		goto u
	}
	T = 8587968
	if n != 1 {
		goto bv
	}
	U = c
bw:
	if l != 1 {
		goto bx
	}
	V = U
by:
	b = V
	goto a
bf:
	R = Q
	goto bg
bh:
	S = Q
	goto bi
u:
	if l1 != 32 {
		goto b
	}
	if l2 != 32 {
		goto b
	}
	W = 8587993
	if n != 1 {
		goto bz
	}
	X = c
bA:
	if l != 1 {
		goto bB
	}
	Y = X
bC:
	b = Y
	goto a
bv:
	U = T
	goto bw
bx:
	V = T
	goto by
bz:
	X = W
	goto bA
bB:
	Y = W
	goto bC
bb:
	f = o
	g = p
	goto bc
r:
	if l1 != 32 {
		goto v
	}
	if l2 != 32 {
		goto v
	}
	if f != 1 {
		goto f
	}
	if g != 1 {
		goto f
	}
	b = c
	goto a
v:
	if g != 1 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aN != 7 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if aP != 0 {
		goto k
	}
	if f != 1 {
		goto bD
	}
	aa = c
bE:
	b = aa
	goto a
k:
	if f != 8 {
		goto b
	}
	if (l1|l2)&1025 != 0 {
		goto b
	}
	if g&9 == 0 {
		goto b
	}
	if l1&l2&131072 != 0 {
		goto bF
	}
	ab = 8522788
bG:
	b = ab
	goto a
bD:
	aa = 10488862
	goto bE
bF:
	ab = c
	goto bG
a9:
	h = q
	i = r
	goto ba
q:
	if l1 != 32 {
		goto w
	}
	if l2 != 32 {
		goto w
	}
	if h != 1 {
		goto d
	}
	if i != 1 {
		goto d
	}
	b = c
	goto a
w:
	if i != 1 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if aQ != 7 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	if aS != 0 {
		goto l
	}
	if h != 1 {
		goto bH
	}
	ad = c
bI:
	b = ad
	goto a
l:
	if h != 8 {
		goto b
	}
	if (l1|l2)&1025 != 0 {
		goto b
	}
	if i&9 == 0 {
		goto b
	}
	if l1&l2&131072 != 0 {
		goto bJ
	}
	ae = 8522793
bK:
	b = ae
	goto a
bH:
	ad = 10488865
	goto bI
bJ:
	ae = c
	goto bK
a7:
	C = t
	D = s
	goto a8
a5:
	E = v
	F = u
	goto a6
n:
	if l1 != 32 {
		goto b
	}
	if l2 != 32 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aV == 1 {
		goto bL
	}
bM:
	b = 2296953
	goto a
a3:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aU == 1 {
		b = c
		goto a
	}
	goto a4
bL:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aW == 1 {
		b = c
		goto a
	}
	goto bM
m:
	if l1 != 32 {
		goto b
	}
	if l2 != 32 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aZ == 1 {
		goto bN
	}
bO:
	b = 2297103
	goto a
a1:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aY == 1 {
		b = c
		goto a
	}
	goto a2
bN:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if a0 == 1 {
		b = c
		goto a
	}
	goto bO
aY:
	b = 68971
	goto a
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+9)))
	if a3 == 0 {
		goto a0
	}
	b = c
	goto a
aU:
	af = 527706
	goto aV
aW:
	ag = af
	goto aX
aQ:
	ah = 527710
	goto aR
aS:
	ai = ah
	goto aT
aM:
	aj = 3426
	goto aN
aO:
	ak = aj
	goto aP
aI:
	al = 3428
	goto aJ
aK:
	am = al
	goto aL
aG:
	an = 2576
	goto aH
aE:
	ao = 2569
	goto aF
aC:
	ap = 2570
	goto aD
aA:
	aq = c
	goto aB
aw:
	ar = 69011
	goto ax
ay:
	as = c
	goto az
as:
	at = 527770
	goto at
au:
	au = at
	goto av
aq:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bg == 1 {
		b = c
		goto a
	}
	goto ar
ao:
	av = c
	goto ap
ak:
	aw = c
	goto al
am:
	ax = c
	goto an
ag:
	ay = 68107
	goto ah
ai:
	az = ay
	goto aj
X:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	br = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[85])))
	G = br
	goto Y
Z:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[85])))
	e = bt + G*5
	goto aa
ab:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	H = e<<1 | base.B2i32(bu != 0)
	bv = *(*int32)(unsafe.Add(a, _consts[84]))
	if bv != -1 {
		goto bP
	}
	aE = H
bQ:
	if int32(uint32(b&33554432)>>25) != 0 {
		goto bR
	}
	aF = H
bS:
	d = aF
	goto c
bP:
	aE = H + 2
	goto bQ
bR:
	aF = aE
	goto bS
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = e<<1 | base.B2i32(uint32(bw) < 13)
	goto c
ad:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[85])))
	d = by + e*5
	goto c
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = 1
	d = bz&aG | e<<(uint(aG)%32)
	goto c
af:
	I = e * 3
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	switch bA - 18 {
	case 0:
		goto bT
	default:
		d = I
		goto c
	case 16:
	}
	d = I + 2
	goto c
bT:
	d = I + 1
	goto c
}
func Fn11465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, b, dD, dE, c, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	switch l0 - 21 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	default:
	case 169:
		goto o
	case 170:
		goto p
	case 171:
		goto q
	case 172:
		goto r
	case 173:
		goto s
	case 174:
		goto t
	case 175:
		goto u
	case 176:
		goto v
	case 177:
		goto w
	case 178:
		goto x
	case 179:
		goto y
	case 180:
		goto z
	case 181:
		goto A
	case 185:
		goto B
	case 186:
		goto C
	case 188:
		goto D
	case 189:
		goto E
	case 190:
		goto F
	case 191:
		goto G
	case 192:
		goto H
	case 193:
		goto I
	case 194:
		goto J
	case 195:
		goto K
	case 196:
		goto L
	case 197:
		goto M
	case 199:
		goto N
	case 200:
		goto O
	case 201:
		goto P
	case 202:
		goto Q
	case 203:
		goto R
	case 204:
		goto S
	case 205:
		goto T
	case 206:
		goto U
	case 209:
		goto V
	case 216:
		goto W
	case 218:
		goto X
	case 220:
		goto Y
	case 222:
		goto Z
	case 223:
		goto aa
	case 224:
		goto ab
	case 225:
		goto ac
	case 226:
		goto ad
	case 227:
		goto ae
	case 228:
		goto af
	case 229:
		goto ag
	case 230:
		goto ah
	case 231:
		goto ai
	case 232:
		goto aj
	case 233:
		goto ak
	case 234:
		goto al
	case 235:
		goto am
	case 236:
		goto an
	case 237:
		goto ao
	case 238:
		goto ap
	case 239:
		goto aq
	case 240:
		goto ar
	case 241:
		goto as
	case 242:
		goto at
	case 243:
		goto au
	case 244:
		goto av
	case 245:
		goto aw
	case 246:
		goto ax
	case 248:
		goto ay
	case 249:
		goto az
	case 250:
		goto aA
	case 251:
		goto aB
	case 252:
		goto aC
	case 253:
		goto aD
	case 254:
		goto aE
	case 255:
		goto aF
	case 256:
		goto aG
	case 257:
		goto aH
	case 258:
		goto aI
	case 259:
		goto aJ
	case 260:
		goto aK
	case 261:
		goto aL
	case 262:
		goto aM
	case 263:
		goto aN
	case 264:
		goto aO
	case 265:
		goto aP
	case 266:
		goto aQ
	case 267:
		goto aR
	case 268:
		goto aS
	case 269:
		goto aT
	case 270:
		goto aU
	case 271:
		goto aV
	case 272:
		goto aW
	case 273:
		goto aX
	case 274:
		goto aY
	case 275:
		goto aZ
	case 276:
		goto a0
	case 277:
		goto a1
	case 278:
		goto a2
	case 279:
		goto a3
	case 280:
		goto a4
	case 281:
		goto a5
	case 282:
		goto a6
	case 286:
		goto a7
	case 288:
		goto a8
	case 289:
		goto a9
	case 290:
		goto ba
	case 291:
		goto bb
	case 292:
		goto bc
	case 294:
		goto bd
	case 296:
		goto be
	case 297:
		goto bf
	case 298:
		goto bg
	case 299:
		goto bh
	case 300:
		goto bi
	case 301:
		goto bj
	case 302:
		goto bk
	case 303:
		goto bl
	case 304:
		goto bm
	case 305:
		goto bn
	case 306:
		goto bo
	case 308:
		goto bp
	case 309:
		goto bq
	case 310:
		goto br
	case 311:
		goto bs
	case 314:
		goto bt
	case 317:
		goto bu
	case 318:
		goto bv
	case 319:
		goto bw
	case 320:
		goto bx
	case 322:
		goto by
	case 323:
		goto bz
	case 324:
		goto bA
	case 325:
		goto bB
	case 326:
		goto bC
	case 327:
		goto bD
	case 328:
		goto bE
	case 329:
		goto bF
	case 330:
		goto bG
	case 331:
		goto bH
	case 332:
		goto bI
	case 333:
		goto bJ
	case 334:
		goto bK
	case 335:
		goto bL
	case 336:
		goto bM
	case 337:
		goto bN
	case 338:
		goto bO
	case 339:
		goto bP
	case 340:
		goto bQ
	case 341:
		goto bR
	case 342:
		goto bS
	case 343:
		goto bT
	case 344:
		goto bU
	case 345:
		goto bV
	case 346:
		goto bW
	case 347:
		goto bX
	case 348:
		goto bY
	case 349:
		goto bZ
	case 350:
		goto b0
	case 351:
		goto b1
	}
b:
	return
b1:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eK)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto b
b0:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	return
bZ:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	return
bY:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	return
bX:
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eC)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	return
bW:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eA)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	return
bV:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ey)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	return
bU:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ew)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	return
bT:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	return
bS:
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	return
bR:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eq)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	return
bQ:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	return
bP:
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, em)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	return
bO:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	return
bN:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	return
bM:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	return
bL:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	return
bK:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ec)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	return
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ea)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	return
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, d8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	return
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	return
bG:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, d4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	return
bF:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	return
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	return
bD:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dY)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	return
bC:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dW)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	return
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	return
bA:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dS)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	return
bz:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dQ)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	return
by:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	return
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	return
bw:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dK)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	return
bv:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	return
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dG)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	return
bt:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dD&64 != 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	c = dE - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	return
bs:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	return
br:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	return
bq:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dx)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	return
bp:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	return
bo:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dt)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	return
bn:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	return
bm:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	return
bl:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	return
bk:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	return
bj:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	return
bi:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	return
bh:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	return
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	return
bf:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, db)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	return
be:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	return
bd:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	return
bc:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	return
bb:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	return
ba:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	return
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	return
a8:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	return
a7:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	return
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	return
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	return
a4:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	return
a3:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	return
a2:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	return
a1:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	return
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	return
aZ:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	return
aY:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	return
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	return
aW:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	return
aV:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	return
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	return
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	return
aS:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	return
aR:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	return
aQ:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	return
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	return
aO:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	return
aN:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	return
aM:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return
aL:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	return
aK:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	return
aJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	return
aI:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	return
aH:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	return
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	return
aF:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	return
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	return
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	return
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	return
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	return
aA:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	return
az:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	return
ay:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	return
ax:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return
aw:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	return
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	return
au:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	return
at:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	return
as:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	return
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	return
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	return
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	return
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	return
an:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	return
am:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	return
al:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	return
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	return
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	return
ai:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	return
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	return
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return
af:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	return
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return
X:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return
W:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return
V:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return
U:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return
S:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
P:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return
O:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return
N:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
M:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
L:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return
K:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return
J:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
H:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
F:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
C:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn12273(m *base.Module, l0 int32) {
	a := m.M
	var aO, bR, q, F, R, bS, bT, bU, aP, aQ, bV, aR, bW, bX, aS, aT int32
	var bY, G, S, aU, bZ, aV, b0, b1, b2, b3, b4, x, b5, b6, b7, b8 int32
	var b9, ca, T, aW, aX, cb, y, U, af, ag, ah, ai, cc, aj, aY, ak int32
	var al, cd, aZ, n, am, r, t, z, ce, d, V, an, a0, a1, cf, ao int32
	var a2, W, ap, cg, a3, A, H, ch, ci, cj, ck, a4, a5, cl, a6, cm int32
	var cn, a7, a8, co, a9, cp, cq, cr, cs, I, X, aq, ct, cu, ba, cv int32
	var cw, g, e, B, C, bb, ar, cx, cy, bc, Y, cz, as, cA, bd, D int32
	var at, cB, cC, Z, cD, au, be, bf, bg, bh, cE, bi, cF, J, bj, cG int32
	var cH, cI, cJ, cK, l, o, K, cL, cM, cN, bk, cO, cP, cQ, cR, bl int32
	var av, cS, bm, cT, cU, cV, cW, aw, cX, L, cY, bn, ax, cZ, bo, ay int32
	var bp, bq, br, c0, b, c1, bs, c2, bt, c3, c4, N, bu, bv, bw, c5 int32
	var h, az, c6, c7, c8, u, bx, c9, by, da, db, dc, bz, dd, i, aA int32
	var de, df, dg, v, bA, dh, bB, di, dj, dk, bC, dl, aB, aa, ab, aC int32
	var c, aD, j, aE, f, aF, s, aG, p, aH, bD, dm, aI, dn, do, aJ int32
	var dp, dq, bE, bF, bG, aK, dr, bH, ds, dt, du, dv, dw, dx, bI, bJ int32
	var dy, dz, dA, dB, dC, O, dD, dE, dF, ac, bK, k, E, dG, aL, aM int32
	var aN, P, dH, dI, dJ, dK, ad, ae, bL, dL, bM, w, bN, dM, bO, dN int32
	var dO, bP, dP, bQ, Q, dQ, dR, dS int32
	_, _, _, _, _, _ = bW, b2, b8, cI, cQ, dG
	aO = 0
	bR = m.G0
	q = bR - 48
	m.G0 = q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bS != 60 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if bT != 33 {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	aP = 2
	aQ = R + aP
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aQ
	bV = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = bV + aP
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if aR != 0 {
		goto C
	}
	bW = Fn12331(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	G = aS
	S = aT
	aU = bY
D:
	if aU&255 != 45 {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if bZ != 45 {
		goto b
	}
	aV = 2
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = S + aV
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = b0 + aV
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if b1 == 0 {
		goto E
	}
	x = G
F:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+52)))
	if b5&64 != 0 {
		T = x
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if 249 < b6-b7 {
		T = x
		goto m
	}
	b8 = Fn12331(m, l0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = ca
m:
	if bU&8 != 0 {
		goto G
	}
	aW = 10000000
H:
	aX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	y = T
	U = aX
	af = cb
	ag = aO
	ah = aO
	ai = 100
n:
	if af&255 == 10 {
		goto I
	}
	aZ = U
J:
	n = y
	am = aZ
	r = ag
	t = ah
	z = ai
o:
	ce = *(*int32)(unsafe.Add(a, uint32(n)+32))
	d = am
	V = ce
p:
	an = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 45 < an {
		goto q
	}
	if an == 9 {
		goto q
	}
	if 12 < uint32((an-32)&255) {
		goto K
	}
q:
	a0 = 1
	d = d + a0
	V = V + a0
	goto p
b:
	m.G0 = q + 48
	return
C:
	G = F
	S = aQ
	aU = aR
	goto D
a:
	return
E:
	b2 = Fn12331(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = b4
	goto F
G:
	aW = 1000000000
	goto H
L:
	c0 = m.G0
	b = c0 - 96
	m.G0 = b
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if e != 0 {
		N = e
		bu = C
		bv = B
		goto r
	}
	bs = 100
	c2 = *(*int32)(unsafe.Add(a, _consts[86]))
	bt = m.T0[c2].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if bt != 0 {
		N = bt
		bu = bs
		bv = 0
		goto r
	}
	Fn12324(m, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
d:
	m.G0 = b + 96
	goto b
I:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+28))
	aj = cc + 1
	aY = U
M:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = aj
	al = aY + ak
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cd == 10 {
		aj = aj + ak
		aY = al
		goto M
	}
	aZ = al
	goto J
N:
	if 31 < K {
		y = l
		U = o
		af = K
		ag = e
		ah = B
		ai = C
		goto n
	}
	if uint32((K-9)&255) < 2 {
		y = l
		U = o
		af = K
		ag = e
		ah = B
		ai = C
		goto n
	}
	goto L
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a3 == d {
		goto P
	}
	A = d - a3
	if uint32(aW-t) < uint32(A) {
		goto Q
	}
	if r == 0 {
		goto R
	}
	a7 = A + t
	if uint32(a7+1) < uint32(z) {
		goto S
	}
	a8 = a7 + z + 100
	co = *(*int32)(unsafe.Add(a, _consts[87]))
	a9 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, r, a8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if a9 != 0 {
		I = a9
		X = t
		aq = a8
		goto h
	}
	Fn12324(m, l0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[cr].(func(*base.Module, int32))(m, r)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = V
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 != 10 {
		goto O
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ao = cf + 1
	a2 = d
T:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ao
	ap = a2 + W
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cg == 10 {
		ao = ao + W
		a2 = ap
		goto T
	}
	d = ap
	V = W
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bb != 10 {
		goto U
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ar
	cx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cx + ar
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bc = cy
	Y = d + ar
V:
	if bc&255 != 13 {
		goto t
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if cz != 10 {
		goto t
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y + as
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = as
	cA = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cA + as
	n = g
	am = Y + 2
	r = e
	t = B
	z = C
	goto o
P:
	g = n
	e = r
	B = t
	C = z
	goto s
Q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = H
	Fn12326(m, l0, 1, 45, 3, H, H, H, H, 8881146, q+32)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[ci].(func(*base.Module, int32))(m, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
h:
	if A != 0 {
		goto W
	}
X:
	ba = A + X
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(I+ba))) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = cw
	e = I
	B = ba
	C = aq
	goto s
R:
	if a1 == 45 {
		goto Y
	}
Z:
	a4 = 100
aa:
	a5 = a4 + A
	cl = *(*int32)(unsafe.Add(a, _consts[86]))
	a6 = m.T0[cl].(func(*base.Module, int32) int32)(m, a5)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if a6 != 0 {
		I = a6
		X = 0
		aq = a5
		goto h
	}
	Fn12324(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
Y:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ck == 45 {
		a4 = 1
		goto aa
	}
	goto Z
S:
	I = r
	X = t
	aq = z
	goto h
W:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	base.MemoryCopy(m, I+X, cu, A)
	goto X
U:
	bc = bb
	Y = d
	goto V
t:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if bd&64 != 0 {
		goto ab
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if at == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Z = cB - cC
	if uint32(Z) < 81 {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(at)+16))
	au = Fn12136(m, cD, Z-80)
	a = m.M
	if au != 0 {
		goto ac
	}
	bh = Z
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(at)+16))
	Fn12148(m, cE, D, bh)
	a = m.M
u:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	J = bi
	bj = cF
ae:
	if bj&64 != 0 {
		l = J
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if 249 < cG-cH {
		l = J
		goto v
	}
	cI = Fn12331(m, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = cK
v:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	K = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if K == 45 {
		goto af
	}
	goto N
ab:
	J = g
	bj = bd
	goto ae
ac:
	be = *(*int32)(unsafe.Add(a, uint32(D)+36))
	bf = be + au
	if uint32(bf) < uint32(be) {
		goto ag
	}
	bg = bf
ah:
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = bg
	bh = Z - au
	goto ad
ag:
	bg = -1
	goto ah
af:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cL != 45 {
		goto ai
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if cN == 62 {
		goto aj
	}
	if e != 0 {
		goto ak
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	Fn12326(m, l0, 1, 80, 3, L, L, L, L, 9304058, q)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
al:
	bn = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	bo = cZ + bn
	*(*int32)(unsafe.Add(a, uint32(ax)+32)) = bo
	ay = ax
	bp = o + bn
	bq = bo
am:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = bq + br
	n = ay
	am = bp + br
	r = e
	t = B
	z = C
	goto o
ai:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ay = l
	bp = o
	bq = cM
	goto am
aj:
	bk = 3
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o + bk
	cO = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cO + bk
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if cP == 0 {
		goto an
	}
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(bl)+80))
	if av == 0 {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cS != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto ap
	}
	m.T0[av].(func(*base.Module, int32, int32))(m, bm, 9355702)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
an:
	cQ = Fn12331(m, l0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ao
w:
	cV = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[cV].(func(*base.Module, int32))(m, e)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
i:
	if e == 0 {
		goto b
	}
	goto w
ap:
	m.T0[av].(func(*base.Module, int32, int32))(m, bm, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto w
ak:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = e
	aw = 0
	Fn12326(m, l0, 1, 80, 3, e, aw, aw, aw, 9307832, q+16)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto al
r:
	bw = Fn12335(m, l0, b+92)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bw == 2097152 {
		goto aq
	}
	h = bw
ar:
	if h == 0 {
		goto j
	}
	if h <= 255 {
		goto as
	}
	if uint32(h) < 55296 {
		goto e
	}
	if uint32(h-57344) < 8190 {
		goto e
	}
	if uint32(h-65536) < 1048576 {
		goto e
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	az = 0
	Fn12326(m, l0, 1, 9, 3, az, az, az, h, 9324939, b+80)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[c7].(func(*base.Module, int32))(m, N)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto d
j:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn12326(m, l0, 1, 45, 3, Q, Q, Q, Q, 9323306, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[dR].(func(*base.Module, int32))(m, N)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto d
aq:
	h = 65533
	goto ar
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if c9 == 10 {
		goto at
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = db + 1
au:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bx + dc
	bz = Fn12335(m, l0, b+88)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if bz == 2097152 {
		goto av
	}
	i = bz
aw:
	if i == 0 {
		goto j
	}
	if i <= 255 {
		goto ax
	}
	if uint32(i) < 55296 {
		goto f
	}
	if uint32(i-57344) < 8190 {
		goto f
	}
	if uint32(i-65536) < 1048576 {
		goto f
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aA = 0
	Fn12326(m, l0, 1, 9, 3, aA, aA, aA, i, 9324939, b - -64)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[df].(func(*base.Module, int32))(m, N)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto d
as:
	if 31 < h {
		goto e
	}
	if 13 < uint32(h) {
		goto x
	}
	if int32(1)<<(uint(h)%32)&9728 == 0 {
		goto x
	}
	goto e
at:
	by = 1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = by
	da = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = da + by
	goto au
av:
	i = 65533
	goto aw
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dh == 10 {
		goto ay
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = dj + 1
az:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bA + dk
	bC = Fn12335(m, l0, b+84)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if bC == 2097152 {
		goto aA
	}
	aB = bC
aB:
	if aB == 0 {
		goto j
	}
	if c1&8 != 0 {
		goto aC
	}
	aa = 10000000
aD:
	aC = i
	aD = h
	aE = N
	aF = aB
	aG = bu
	aH = bv
	ab = aC
	c = aD
	j = aE
	f = aF
	s = aG
	p = aH
aE:
	if f <= 255 {
		goto aF
	}
	if uint32(f) < 55296 {
		goto c
	}
	if uint32(f-57344) < 8190 {
		goto c
	}
	if uint32(f-65536) < 1048576 {
		goto c
	}
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(j+p))) = uint8(do)
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	aJ = 0
	Fn12326(m, l0, 1, 9, 3, aJ, aJ, aJ, f, 9324939, b+48)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
g:
	dB = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[dB].(func(*base.Module, int32))(m, j)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto d
ax:
	if 31 < i {
		goto f
	}
	if 13 < uint32(i) {
		goto y
	}
	if int32(1)<<(uint(i)%32)&9728 == 0 {
		goto y
	}
	goto f
ay:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bB
	di = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = di + bB
	goto az
aA:
	aB = 65533
	goto aB
aC:
	aa = 1000000000
	goto aD
z:
	if uint32(c) <= 127 {
		goto aH
	}
	k = ac + p
	E = 0
	if k == E {
		ad = E
		goto k
	}
	if c < 0 {
		ad = E
		goto k
	}
	if 128 <= uint32(c) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	ad = 1
k:
	ae = ad
l:
	bL = ae + p
aJ:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dM == 10 {
		goto aK
	}
	dO = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = dO + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bN + bM
	bP = Fn12335(m, l0, b+84)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if bP == 2097152 {
		goto aM
	}
	bQ = bP
aN:
	aC = f
	aD = ab
	aE = ac
	aF = bQ
	aG = bK
	aH = bL
	ab = aC
	c = aD
	j = aE
	f = aF
	s = aG
	p = aH
	goto aE
aO:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	Fn12326(m, l0, 1, 45, 3, O, O, O, O, 8881146, b+16)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[dE].(func(*base.Module, int32))(m, j)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto d
aP:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+p))) = uint8(dw)
	Fn12334(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bI == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+80))
	if bJ == 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dy != 0 {
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bJ].(func(*base.Module, int32, int32))(m, dz, j)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto g
c:
	if c != 45 {
		goto A
	}
	if ab != 45 {
		goto A
	}
	Fn12329(m, l0, 80, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
A:
	if uint32(p+5) < uint32(s) {
		goto aQ
	}
	if 0 < s {
		goto aR
	}
	aK = 1
aS:
	dr = *(*int32)(unsafe.Add(a, _consts[87]))
	bH = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if bH != 0 {
		ac = bH
		bK = aK
		goto z
	}
	Fn12324(m, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[du].(func(*base.Module, int32))(m, j)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto d
aT:
	if c != 45 {
		goto c
	}
	if ab != 45 {
		goto c
	}
	if f == 62 {
		goto aP
	}
	goto c
aF:
	if 31 < f {
		goto aT
	}
	if int32(1)<<(uint(f)%32)&9728 != 0 {
		goto aU
	}
	bD = 0
aV:
	if bD != 0 {
		goto c
	}
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(j+p))) = uint8(dm)
	if f != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	aI = 0
	Fn12326(m, l0, 1, 45, 3, j, aI, aI, aI, 9307873, b+32)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto g
aU:
	bD = base.B2i32(uint32(f) <= 13)
	goto aV
aQ:
	ac = j
	bK = s
	goto z
aR:
	if uint32(aa) <= uint32(s) {
		goto aO
	}
	bE = 1
	bF = int32(uint32(s+bE) >> (uint(bE) % 32))
	if aa-bF < s {
		goto aW
	}
	bG = bF + s
aX:
	aK = bG
	goto aS
aW:
	bG = aa
	goto aX
aH:
	*(*uint8)(unsafe.Add(a, uint32(ac+p))) = uint8(c)
	bL = p + 1
	goto aJ
aI:
	dG = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto aY
	}
	if uint32(c) < 65536 {
		goto aZ
	}
	if 1114111 < uint32(c) {
		ad = E
		goto k
	}
	aL = 1
	aM = 240
	aN = 18
	P = 12
B:
	dH = aM | int32(uint32(c)>>(uint(aN)%32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(dH)
	dI = int32(uint32(c)>>(uint(P)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(dI)
	if uint32(c) < 2048 {
		goto a0
	}
	dJ = int32(uint32(c)>>(uint(P-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(dJ)
	if aL == 0 {
		goto a1
	}
	dK = int32(uint32(c)>>(uint(P-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(dK)
	ae = k + 4 - k
	goto l
aY:
	aL = E
	aM = 192
	aN = 6
	P = 0
	goto B
aZ:
	aL = E
	aM = 224
	aN = 12
	P = 6
	goto B
a0:
	ae = k + 2 - k
	goto l
a1:
	ae = k + 3 - k
	goto l
aK:
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bO
	dN = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = dN + bO
	goto aL
aM:
	bQ = 65533
	goto aN
}
func Fn13072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, e, aN, u, c, aO, k, v, aP, aQ, i, P, Q, w, aR int32
	var R, x, aS, S, d, l, aT, b, h, aU, T, aV, aW, U, aX, aY int32
	var V, aZ, a0, a1, a2, W, X, a3, a4, a5, a6, a7, a8, a9, ba, Y int32
	var bb, bc, Z, bd, aa, be, bf, bg, bh, ab, bi, bj, bk, bl, ac, ad int32
	var bm, ae, af, bn, y, bo, bp, bq, br, bs, bt, bu, bv, z, ag, ah int32
	var ai, aj, A, ak, B, C, al, am, an, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, D, bG, bH, bI, bJ, bK, E, bL, bM, bN, bO, bP, F int32
	var bQ, ao, bR, bS, G, bT, bU, bV, bW, bX, bY, bZ, b0, b1, n, b2 int32
	var ap, b3, b4, b5, aq, b6, b7, b8, b9, ca, o, cb, ar, cc, cd, ce int32
	var cf, as, cg, ch, ci, cj, ck, cl, j, cm, cn, p, at, co, cp, cq int32
	var cr, q, au, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, av, f, aw, cP, cQ, ax int32
	var cR, cS, ay, az, cT, cU, r, aA, aB, aC, H, s, aD, cV, aE, cW int32
	var cX, cY, g, aF, cZ, c0, aG, c1, c2, c3, c4, c5, c6, I, aH, c7 int32
	var c8, c9, J, t int32
	var aI, aJ, aK, K, aL, L, N, da, db, dc, dd, de float64
	var df float32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bp, bw, bB, bI, bN, bR, bU, bX, b3, b6, cd, ch, co, cs, cC, cG
	O = 0
	aM = m.G0
	e = aM - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	if l0 == O {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aN
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = l0
n:
	if c == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aO
p:
	if base.B2i32(2 <= uint32(k-1))&base.B2i32(k != 46) == 0 {
		goto q
	}
	d = e + 12
	l = 0
	aT = m.G0
	b = aT - 416
	m.G0 = b
	h = -1
	if c == l {
		f = h
		goto c
	}
	if d == 0 {
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aU - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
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
	case 14:
		goto F
	case 15, 16, 17, 19, 21, 22, 23, 25, 27, 28:
		goto G
	default:
	case 20:
		goto H
	case 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		goto I
	case 42:
		goto J
	case 43:
		goto K
	}
	cK = Fn12622(m, 9137611)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	f = 1
c:
	m.G0 = b + 416
	if f == -1 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l3 == 0 {
		g = r
		goto d
	}
	if k != 3 {
		g = r
		goto d
	}
	if r == 0 {
		goto M
	}
	aA = Fn27955(m, r)
	a = m.M
	aB = 0
	if aB < aA {
		goto N
	}
	aC = aB
O:
	H = aC
P:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H < 3 {
		g = s
		goto d
	}
	aD = s + H
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aD-1))))
	if cV != 48 {
		g = s
		goto d
	}
	aE = aD - 2
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cW != 46 {
		g = s
		goto d
	}
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = cY
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF == 0 {
		goto Q
	}
	if g == 0 {
		goto e
	}
	aG = Fn12636(m, aF, 9298503)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	c2 = Fn12636(m, aG, g)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	I = c2
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
e:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH != 0 {
		goto R
	}
S:
	if c == 0 {
		goto T
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = c9
U:
	if J != 0 {
		c = J
		goto n
	}
	t = 0
f:
	m.G0 = e + 16
	return t
k:
	t = -1
	goto f
l:
	u = 0
	goto m
h:
	c5 = Fn12622(m, 9355702)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	I = c5
	goto g
V:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c4|u != 0 {
		goto e
	}
	goto h
o:
	k = 0
	goto p
q:
	v = 0
	if c == v {
		i = v
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aP - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto W
	default:
		i = v
	}
i:
	if i == 0 {
		goto V
	}
	switch l1 - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		goto Z
	}
	Q = i
aa:
	g = Q
	goto d
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aQ
	goto i
X:
	x = Fn13096(m, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	if x != 0 {
		goto ab
	}
	S = i
ac:
	g = S
	goto d
Y:
	w = Fn13097(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	if w != 0 {
		goto ad
	}
	R = i
ae:
	g = R
	goto d
Z:
	Q = P
	goto aa
a:
	return 0
ad:
	R = w
	goto ae
ab:
	S = x
	goto ac
b:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if cO != 0 {
		goto af
	}
	av = -1
ag:
	f = av
	goto c
ah:
	cM = Fn12622(m, T)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	goto b
E:
	de = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = de
	cG = Fn27917(m, b+304, 40, 8875525, b+288)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn12622(m, b+304)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	goto b
D:
	df = *(*float32)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_promote_f32(df)
	cC = Fn27917(m, b+304, 30, 8875525, b+272)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn12622(m, b+304)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	goto b
K:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = Fn12622(m, cz)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	goto b
J:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = Fn12622(m, cw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	goto b
B:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cl&1 != 0 {
		goto ai
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(b+232))) = dd
	*(*int32)(unsafe.Add(a, uint32(b+224))) = int32(uint32(q)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q & 15
	au = 31
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = int32(uint32(q)>>9) & au
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = int32(uint32(q)>>4) & au
	cs = Fn27917(m, b+304, 50, 8767517, b+208)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
aj:
	cu = Fn12622(m, b+304)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	goto b
A:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ca&1 != 0 {
		goto ak
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as & 15
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = int32(uint32(as)>>4) & 31
	ch = Fn27917(m, b+304, 30, 8430163, b+176)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
al:
	cj = Fn12622(m, b+304)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	goto b
u:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if b1&1 != 0 {
		goto am
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	db = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = int32(uint32(aq)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = int32(uint32(aq)>>9) & 31
	b6 = Fn27917(m, b+304, 30, 8767533, b+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
an:
	b8 = Fn12622(m, b+304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	goto b
z:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G < 0 {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW & 15
	bX = Fn27917(m, b+304, 35, 8430192, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
ap:
	bZ = Fn12622(m, b+304)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	goto b
x:
	bP = *(*int32)(unsafe.Add(a, _consts[86]))
	F = m.T0[bP].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F == 0 {
		f = h
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao & 15
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = int32(uint32(ao)>>4) & 31
	bR = Fn27917(m, F, 8, 8430179, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
v:
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	E = m.T0[bK].(func(*base.Module, int32) int32)(m, 6)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E == 0 {
		f = h
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = int32(uint32(bM)>>4) & 31
	bN = Fn27917(m, E, 6, 8430203, b+80)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
w:
	bF = *(*int32)(unsafe.Add(a, _consts[86]))
	D = m.T0[bF].(func(*base.Module, int32) int32)(m, 6)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D == 0 {
		f = h
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH & 15
	bI = Fn27917(m, D, 6, 8430204, b - -64)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
y:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = Fn27917(m, b+304, 30, 8889009, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn12622(m, b+304)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	goto b
C:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = z >> 31
	ah = z ^ ag - ag
	ai = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(base.F64_convert_i32_u(ah), float64(12))))
	aI = float64(0)
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+16))
	aK = base.F64_abs(aJ)
	aj = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(aK, float64(86400))))
	K = base.F64_sub(aK, base.F64_convert_i32_u(aj*86400))
	if base.F64_gt(K, aI) == 0 {
		B = l
		C = l
		N = aI
		goto j
	}
	aL = float64(0)
	A = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(K, float64(3600))))
	L = base.F64_sub(K, base.F64_convert_i32_u(A*3600))
	if base.F64_gt(L, aL) == 0 {
		B = l
		C = A
		N = aL
		goto j
	}
	ak = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(L, float64(60))))
	B = ak
	C = A
	N = base.F64_sub(L, base.F64_convert_i32_u(ak*60))
j:
	*(*float64)(unsafe.Add(a, uint32(b+40))) = N
	*(*int32)(unsafe.Add(a, uint32(b+32))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai*-12 + ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	al = 9036609
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto aq
	}
	am = 9036608
ar:
	if z < 0 {
		goto as
	}
	an = am
at:
	bw = Fn27917(m, b+304, 100, an, b+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn12622(m, b+304)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	goto b
F:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br != 0 {
		goto au
	}
	bu = Fn12622(m, 8799752)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	goto b
I:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bm = base.B2i32(ad == 43)
	if ad == 43 {
		goto av
	}
	ae = 2
aw:
	af = bl + ae
	bn = *(*int32)(unsafe.Add(a, _consts[86]))
	y = m.T0[bn].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + bm
	bp = Fn27917(m, y, af, 8580213, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bj = Fn12622(m, ab+base.B2i32(bi == 43))
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	goto b
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		goto ax
	}
	Y = Fn12622(m, 8389264)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = Fn12636(m, Y, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = Fn12636(m, Z, 8389010)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = Fn12636(m, aa, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	goto b
G:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		f = h
		goto c
	}
	X = Fn13097(m, W)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = Fn12622(m, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == 0 {
		goto ay
	}
	V = Fn13096(m, U)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = Fn12622(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != 0 {
		goto ah
	}
	aV = Fn12622(m, 9355702)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	goto b
ay:
	aX = Fn12622(m, 9355702)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	goto b
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = Fn12622(m, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	f = 0
	goto c
av:
	ae = 1
	goto aw
au:
	bs = Fn12622(m, 8779819)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	goto b
aq:
	am = al
	goto ar
as:
	an = al
	goto at
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0 - G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT & 15
	bU = Fn27917(m, b+304, 35, 8430191, b+112)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ap
am:
	n = Fn13110(m, c, float64(0))
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if n == 0 {
		f = h
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	da = *(*float64)(unsafe.Add(a, uint32(n)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = int32(uint32(ap)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(uint32(ap)>>9) & 31
	b3 = Fn27917(m, b+304, 30, 9006399, b+160)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn13094(m, n)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto an
ak:
	o = Fn13110(m, c, float64(0))
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if o == 0 {
		f = h
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ar & 15
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = int32(uint32(ar)>>4) & 31
	cd = Fn27917(m, b+304, 30, 9006306, b+192)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn13094(m, o)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto al
ai:
	j = Fn13110(m, c, float64(0))
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if j == 0 {
		f = h
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dc = *(*float64)(unsafe.Add(a, uint32(j)+16))
	*(*float64)(unsafe.Add(a, uint32(b+264))) = dc
	*(*int32)(unsafe.Add(a, uint32(b+256))) = int32(uint32(p)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = p & 15
	at = 31
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = int32(uint32(p)>>9) & at
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = int32(uint32(p)>>4) & at
	co = Fn27917(m, b+304, 50, 9006383, b+240)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn13094(m, j)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto aj
af:
	av = 0
	goto ag
L:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != 0 {
		goto az
	}
aA:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax != 0 {
		goto aB
	}
aC:
	ay = -1
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if az == 0 {
		t = ay
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[cT].(func(*base.Module, int32))(m, az)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	t = ay
	goto f
az:
	cP = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[cP].(func(*base.Module, int32))(m, aw)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto aA
aB:
	cR = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[cR].(func(*base.Module, int32))(m, ax)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aC
M:
	H = 0
	goto P
N:
	aC = aA
	goto O
Q:
	if g == 0 {
		goto aD
	}
	cZ = Fn12622(m, g)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	I = cZ
	goto g
aD:
	if u != 0 {
		goto e
	}
	goto h
R:
	c7 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[c7].(func(*base.Module, int32))(m, aH)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto S
T:
	J = 0
	goto U
}
func Fn13085(m *base.Module) int32 {
	a := m.M
	var aD, aE, P, aF, n, aG, aH, b, aI, o, aJ, Q, R, aK, aL, aM int32
	var aN, aO, g, aP, p, aQ, S, aR, aS, j, aT, q, aU, aV, h, aW int32
	var r, aX, aY, f, aZ, s, a0, T, a1, i, a2, t, a3, U, a4, c int32
	var a5, u, a6, V, W, a7, a8, a9, ba, bb, d, bc, v, bd, X, Y int32
	var be, bf, bg, bh, bi, bj, e, bk, w, bl, Z, aa, bm, bn, bo, bp int32
	var bq, ab, br, bs, ac, bt, bu, ad, bv, bw, ae, bx, by, af, bz, bA int32
	var ag, bB, bC, ah, bD, bE, ai, bF, bG, aj, bH, bI, ak, bJ, bK, al int32
	var bL, bM, am, bN, bO, an, bP, bQ, ao, bR, bS, ap, bT, bU, aq, bV int32
	var bW, ar, bX, bY, x, bZ, y, b0, as, b1, b2, z, b3, A, b4, B int32
	var b5, at, b6, b7, C, b8, D, b9, E, ca, F, cb, au, cc, cd, av int32
	var ce, cf, G, cg, H, ch, aw, ci, cj, ax, ck, cl, ay, cm, cn, I int32
	var co, az, cp, cq, aA, cr, cs, aB, ct, cu, J, cv, cw, cx, K, cy int32
	var cz, cA, L, cB, cC, cD, cE int32
	var N, aC, O, k, l int64
	Fn12395(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aE == 0 {
		goto d
	}
e:
	return 0
a:
	return 0
b:
	Fn13087(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	return -1
d:
	*(*int64)(unsafe.Add(a, _consts[90])) = 9218868437227405312
	*(*int64)(unsafe.Add(a, _consts[91])) = 9221120237041090560
	*(*int64)(unsafe.Add(a, _consts[92])) = -4503599627370496
	P = Fn12218(m, 40)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = P
	if P == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, _consts[86]))
	b = m.T0[aH].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	base.MemoryFill(m, b+4, int32(0), int32(116))
	Q = 9001877
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	R = 8814173
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	aK = *(*int32)(unsafe.Add(a, _consts[93]))
	aL = Fn12228(m, aK, R, Q, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 0 <= aL {
		goto h
	}
	Fn12915(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	goto b
f:
	n = 0
	Fn12202(m, n, n, n, 15, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 45
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	aO = *(*int32)(unsafe.Add(a, _consts[86]))
	g = m.T0[aO].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	S = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(aR)+28)) = g
	aS = *(*int32)(unsafe.Add(a, _consts[86]))
	j = m.T0[aS].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if j == 0 {
		goto k
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = aC
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(j))) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	aV = *(*int32)(unsafe.Add(a, _consts[86]))
	h = m.T0[aV].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 1073741824
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	f = m.T0[aY].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = k
	T = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	a1 = *(*int32)(unsafe.Add(a, _consts[86]))
	i = m.T0[a1].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = l
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4294967298
	U = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(U)+84)) = i
	a4 = *(*int32)(unsafe.Add(a, _consts[86]))
	c = m.T0[a4].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	base.MemoryFill(m, c+4, int32(0), int32(116))
	V = 9001877
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = V
	W = 8815152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 6
	a7 = *(*int32)(unsafe.Add(a, _consts[93]))
	a8 = Fn12228(m, a7, W, V, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		goto p
	}
	Fn12915(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	goto b
g:
	o = 0
	Fn12202(m, o, o, o, 15, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto i
j:
	p = 0
	Fn12202(m, p, p, p, 15, p)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
k:
	q = 0
	Fn12202(m, q, q, q, 15, q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
l:
	r = 0
	Fn12202(m, r, r, r, 15, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
m:
	s = 0
	Fn12202(m, s, s, s, 15, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
n:
	t = 0
	Fn12202(m, t, t, t, 15, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 46
	bb = *(*int32)(unsafe.Add(a, _consts[86]))
	d = m.T0[bb].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if d == 0 {
		goto r
	}
	base.MemoryFill(m, d+4, int32(0), int32(116))
	X = 9001877
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = X
	Y = 8757634
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 25769820416
	be = *(*int32)(unsafe.Add(a, _consts[93]))
	bf = Fn12228(m, be, Y, X, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 0 <= bf {
		goto s
	}
	Fn12915(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	goto b
o:
	u = 0
	Fn12202(m, u, u, u, 15, u)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, _consts[96])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 1
	bi = *(*int32)(unsafe.Add(a, _consts[95]))
	bj = *(*int32)(unsafe.Add(a, _consts[86]))
	e = m.T0[bj].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if e == 0 {
		goto u
	}
	base.MemoryFill(m, e+4, int32(0), int32(116))
	Z = 9001877
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = Z
	aa = 8718024
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bi
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 25769820416
	bm = *(*int32)(unsafe.Add(a, _consts[93]))
	bn = Fn12228(m, bm, aa, Z, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if 0 <= bn {
		goto v
	}
	Fn12915(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	goto b
r:
	v = 0
	Fn12202(m, v, v, v, 15, v)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, _consts[97])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 3
	bq = *(*int32)(unsafe.Add(a, _consts[95]))
	ab = Fn13086(m, 8793099, 10, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = ab
	if ab == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, _consts[95]))
	ac = Fn13086(m, 8821077, 11, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = ac
	if ac == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[95]))
	ad = Fn13086(m, 8820486, 4, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = ad
	if ad == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, _consts[95]))
	ae = Fn13086(m, 8621446, 8, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = ae
	if ae == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[95]))
	af = Fn13086(m, 8734427, 9, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = af
	if af == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, _consts[95]))
	ag = Fn13086(m, 8734452, 6, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = ag
	if ag == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, _consts[95]))
	ah = Fn13086(m, 8415314, 7, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = ah
	if ah == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, _consts[95]))
	ai = Fn13086(m, 8415324, 5, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = ai
	if ai == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, _consts[95]))
	aj = Fn13086(m, 8659606, 12, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aj
	if aj == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, _consts[95]))
	ak = Fn13086(m, 8493975, 13, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = ak
	if ak == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, _consts[95]))
	al = Fn13086(m, 8835340, 14, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = al
	if al == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[95]))
	am = Fn13086(m, 8688814, 15, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = am
	if am == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, _consts[95]))
	an = Fn13086(m, 9087400, 29, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = an
	if an == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[95]))
	ao = Fn13086(m, 8400116, 43, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = ao
	if ao == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, _consts[95]))
	ap = Fn13086(m, 8400126, 44, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = ap
	if ap == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[95]))
	aq = Fn13086(m, 9070871, 28, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = aq
	if aq == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, _consts[95]))
	ar = Fn13086(m, 8828108, 21, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = ar
	if ar == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[97]))
	x = Fn13086(m, 8608487, 30, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = x
	if x == 0 {
		goto b
	}
	y = Fn13086(m, 8608511, 31, x)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = y
	if y == 0 {
		goto b
	}
	as = Fn13086(m, 8608530, 32, y)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = as
	if as == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[115]))
	z = Fn13086(m, 8750993, 37, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = z
	if z == 0 {
		goto b
	}
	A = Fn13086(m, 8459706, 35, z)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = A
	if A == 0 {
		goto b
	}
	B = Fn13086(m, 8448626, 39, A)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = B
	if B == 0 {
		goto b
	}
	at = Fn13086(m, 8784612, 41, B)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = at
	if at == 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[115]))
	C = Fn13086(m, 8608549, 33, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = C
	if C == 0 {
		goto b
	}
	D = Fn13086(m, 8751069, 38, C)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = D
	if D == 0 {
		goto b
	}
	E = Fn13086(m, 8471095, 36, D)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = E
	if E == 0 {
		goto b
	}
	F = Fn13086(m, 8448647, 40, E)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = F
	if F == 0 {
		goto b
	}
	au = Fn13086(m, 8784617, 42, F)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = au
	if au == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, _consts[122]))
	av = Fn13086(m, 8608495, 34, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = av
	if av == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[96]))
	G = Fn13086(m, 8758115, 2, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = G
	if G == 0 {
		goto b
	}
	H = Fn13086(m, 8686551, 16, G)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = H
	if H == 0 {
		goto b
	}
	aw = Fn13086(m, 8846710, 17, H)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = aw
	if aw == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, _consts[129]))
	ax = Fn13086(m, 8828362, 20, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = ax
	if ax == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[129]))
	ay = Fn13086(m, 9074041, 18, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = ay
	if ay == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[131]))
	I = Fn13086(m, 8828122, 22, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = I
	if I == 0 {
		goto b
	}
	az = Fn13086(m, 9121310, 23, I)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = az
	if az == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, _consts[133]))
	aA = Fn13086(m, 9100063, 24, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = aA
	if aA == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, _consts[133]))
	aB = Fn13086(m, 9007200, 26, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = aB
	if aB == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, _consts[95]))
	J = Fn13086(m, 9049986, 27, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = J
	if J == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = cw
	cx = *(*int32)(unsafe.Add(a, _consts[95]))
	K = Fn13086(m, 9045316, 25, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = K
	if K == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = cz
	cA = *(*int32)(unsafe.Add(a, _consts[95]))
	L = Fn13086(m, 9042177, 19, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = L
	if L == 0 {
		goto b
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = cD
	goto e
u:
	w = 0
	Fn12202(m, w, w, w, 15, w)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, ck, cl, cm, at, I, cn, co, cp, ah, cq, cr, u, A, J, cs int32
	var ct, cu, B, cv, au, q, cw, cx, cy, av, C, K, cz, cA, cB, D int32
	var cC, cD, cE, aw, E, L, cF, cG, cH, F, cI, cJ, cK, ax, c, d int32
	var f, ay, cL, cM, az, cN, aA, ai, aB, N, O, aC, aD, aE, cO, aF int32
	var aG, cP, cQ, cR, aH, aI, cS, aJ, cT, aK, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, aL, G, n, dc int32
	var dd, de, df, dg, P, aM, aN, aO, dh, Q, aP, aQ, aR, di, aS, aT int32
	var dj, dk, dl, aU, aV, dm, aW, dn, aj, aX, aY, aZ, do, a0, a1, dp int32
	var dq, dr, a2, a3, ds, a4, dt, ak, a5, a6, R, S, a7, a8, a9, du int32
	var ba, bb, dv, dw, dx, bc, bd, dy, be, dz, T, o, bf, bg, bh, dA int32
	var bi, bj, dB, dC, dD, bk, bl, dE, bm, dF, dG, dH, dI, v, bn, bo int32
	var bp, bq, al, dJ, dK, dL, br, dM, dN, w, dO, dP, dQ, dR, bs, dS int32
	var bt, h, am, dT, bu, bv, bw, dU, bx, by, dV, dW, dX, bz, bA, dY int32
	var bB, dZ, d0, d1, bC, bD, b, bE, d2, bF, bG, bH, d3, bI, bJ, d4 int32
	var d5, d6, bK, bL, d7, bM, d8, d9, ea, bN, bO, r, bP, an, eb, bQ int32
	var ec, ao, H, U, V, e, W, ed, ee, ef, p, eg, eh, ei, bR, X int32
	var Y, Z, ej, ek, el, bS, bT, bU, bV, bW, bX, aa, em, en, eo, bY int32
	var bZ, b0, b1, b2, b3, b4, ep, eq, b5, er, es, et, x, i, eu, b6 int32
	var ab, b7, ev, b8, ap, b9, ew, ex, ca, ey, aq, cb, ez, cc, ac, ad int32
	var eA, cd, eB, eC, eD, eE, eF, eG, eH, eI, ce, ar, s, t, y, eJ int32
	var eK, eL, eM, eN, ae, eO, eP, eQ, af, ag, eR, eS, eT, z, eU, eV int32
	var eW, cf, eX, as, eY, eZ, e0, cg, j, k, g, ch, e1, ci, e2 int32
	var cj int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cx, cD, cJ, cU, cW, cY, c0, c2, c4, c6, c8, da
	l = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+18)))
	if cl&3 != 0 {
		goto L
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	if cj&4194304 == 0 {
		goto M
	}
	if cj&2097152 == 0 {
		goto N
	}
	if l1 == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = cm
P:
	if at <= 0 {
		goto Q
	}
	I = 0
	if l1 == I {
		ah = I
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cn <= I {
		ah = I
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co+0)))
	ah = cp
u:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if cq != 524288 {
		goto R
	}
	if l2 == 0 {
		goto S
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = cr
T:
	if u <= 0 {
		goto U
	}
	A = l
V:
	J = 0
	if l2 == J {
		B = J
		goto g
	}
	if A < 0 {
		B = J
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cs <= A {
		B = J
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+A<<2)))
	B = cu
g:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if cv == 524288 {
		goto W
	}
	au = A + 1
	if u != au {
		A = au
		goto V
	}
	c = l2
	d = l1
	f = l
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+116))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+40)))
	if cM&8 != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az < 772 {
		goto h
	}
	if az == 65536 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	if cN == 0 {
		goto i
	}
	aA = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if ai == aA {
		an = aA
		goto v
	}
	aB = 0
	N = aB
	O = aB
X:
	if N < 0 {
		goto j
	}
	if ai <= N {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aC != 0 {
		goto Y
	}
	aD = 4160
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	if aE == 0 {
		goto aa
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if aC != 0 {
		goto ab
	}
	aG = 4164
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+aG)))
	cQ = Fn27941(m, aE, 2, cP)
	a = m.M
	if cQ == 0 {
		aH = aF
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	aJ = cR
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(O+aJ+4)))
	if cT != 0 {
		goto i
	}
j:
	aK = N + 1
	if ai != aK {
		N = aK
		O = O + 20
		goto X
	}
	an = 0
v:
	if c == 0 {
		goto ae
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = eb
af:
	if bQ <= 0 {
		goto ag
	}
	ao = 0
	H = ao
	U = ao
	V = ao
	e = l
ah:
	W = 0
	if c == W {
		p = W
		goto k
	}
	if H < 0 {
		p = W
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if ed <= H {
		p = W
		goto k
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+H<<2)))
	p = ef
k:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+116))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+40))
	bR = p + ei&8
	X = *(*int32)(unsafe.Add(a, uint32(bR)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(bR)+32))
	if Y != Z {
		goto ai
	}
	bW = 0
aj:
	bX = bW
ak:
	if bX < 0 {
		j = U
		k = V
		g = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa != X {
		goto al
	}
	b2 = 0
am:
	b3 = b2
an:
	if 0 < b3 {
		j = U
		k = V
		g = e
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(b4)+116))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+40)))
	if eq&8 != 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 < 772 {
		goto x
	}
	if b5 != 65536 {
		s = U
		t = V
		goto y
	}
x:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+2700))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	et = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if i&456 != 0 {
		goto ao
	}
ap:
	b6 = er & 32
	ab = 0
	b7 = base.B2i32((b6|es)&i != ab) & base.B2i32((b6<<1|et)&x != ab)
	ev = base.B2i32(i&258 == ab)
	b8 = b7 & ev
	if i&258 == ab {
		ad = b8
		goto z
	}
	if b7 == 0 {
		ad = b8
		goto z
	}
	ap = 1
	b9 = 0
	ew = Fn13631(m, l0, b9, b9)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew != 0 {
		ac = ap
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	if ca == 0 {
		ac = ap
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	aq = ey
	cb = ca
aq:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if ez<<8 != 256 {
		goto ar
	}
	ac = 0
l:
	ad = ac
z:
	if i&132 != 0 {
		goto as
	}
	if ad == 0 {
		j = i
		k = x
		g = e
		goto b
	}
	s = i
	t = x
y:
	y = Fn16455(m, d, p)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if y < 0 {
		j = s
		k = t
		g = e
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)+56))
	eL = Fn13422(m, l0, 65538, eK, 0, p)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		j = s
		k = t
		g = e
		goto b
	}
	if s&4 == 0 {
		goto m
	}
	if t&8 == 0 {
		goto m
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+928)))
	if eN == 0 {
		goto m
	}
	if e != 0 {
		j = s
		k = t
		g = e
		goto b
	}
	ae = 0
	if d == ae {
		af = ae
		goto n
	}
	if y < 0 {
		af = ae
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if eO <= y {
		af = ae
		goto n
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+y<<2)))
	af = eQ
n:
	j = s
	k = t
	g = af
b:
	ch = H + 1
	if c == 0 {
		goto at
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = e1
au:
	if ch < ci {
		H = ch
		U = j
		V = k
		e = g
		goto ah
	}
	Fn16448(m, f)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	return g
L:
	c = l2
	d = l1
	f = l
	goto c
M:
	c = l1
	d = l2
	f = l
	goto c
N:
	c = l2
	d = l1
	f = l
	goto c
O:
	at = -1
	goto P
Q:
	c = l2
	d = l1
	f = l
	goto c
R:
	c = l2
	d = l1
	f = l
	goto c
S:
	u = -1
	goto T
U:
	c = l2
	d = l1
	f = l
	goto c
W:
	q = Fn16445(m, u)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if q != 0 {
		goto av
	}
aw:
	if q == 0 {
		goto ax
	}
	cx = Fn16457(m, q, B)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	av = A + 1
	if av < u {
		goto ay
	}
az:
	E = 0
aA:
	L = 0
	if l2 == L {
		F = L
		goto o
	}
	if E < 0 {
		F = L
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cF <= E {
		F = L
		goto o
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+E<<2)))
	F = cH
o:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if cI != 524288 {
		goto aB
	}
aC:
	ax = E + 1
	if u != ax {
		E = ax
		goto aA
	}
	c = q
	d = l1
	f = q
	goto c
a:
	return 0
av:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 9026
	goto aw
ax:
	c = l2
	d = l1
	f = 0
	goto c
ay:
	C = av
aD:
	K = 0
	if l2 == K {
		D = K
		goto p
	}
	if C < 0 {
		D = K
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cz <= C {
		D = K
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+C<<2)))
	D = cB
p:
	cC = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if cC == 524288 {
		goto aE
	}
aF:
	aw = C + 1
	if u != aw {
		C = aw
		goto aD
	}
	goto az
aE:
	cD = Fn16457(m, q, D)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aF
aB:
	cJ = Fn16457(m, q, F)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aC
i:
	an = 1
	goto v
h:
	cU = Fn13665(m, l0, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn13665(m, l0, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn13665(m, l0, 2)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn13665(m, l0, 3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn13665(m, l0, 4)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn13665(m, l0, 5)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn13665(m, l0, 6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = Fn13665(m, l0, 7)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn13665(m, l0, 8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aL = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if G != 0 {
		goto aG
	}
aH:
	goto i
w:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(aI+O)))
	if cS == 0 {
		goto j
	}
	aJ = aI
	goto ad
Y:
	aD = 4168
	goto Z
aa:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aH = cO
	goto w
ab:
	aG = 4172
	goto ac
aG:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dc != 0 {
		P = 1
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dd != 0 {
		P = 1
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if de != 0 {
		P = 1
		goto q
	}
	df = Fn13631(m, l0, -2, 0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	P = base.B2i32(df != 0)
q:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = aN & 1
	dh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 7 <= Q {
		goto aI
	}
	if Q == 6 {
		goto A
	}
	if Q < 5 {
		T = aL
		o = 0
		goto r
	}
	R = aL
	S = l
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a7 != 0 {
		goto aK
	}
	a8 = 4160
aL:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	if a9 == 0 {
		goto aM
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if a7 != 0 {
		goto aN
	}
	bb = 4164
aO:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+bb)))
	dw = Fn27941(m, a9, 2, dv)
	a = m.M
	if dw == 0 {
		bc = ba
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	be = dx
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(be)+84))
	if dz == 0 {
		T = R
		o = S
		goto r
	}
	T = R | 16
	o = S | 32
r:
	if aO == 0 {
		goto aQ
	}
aR:
	v = o | 1
f:
	bn = aO | T
	bo = 1
	bp = aN & 4096
	if bp != 0 {
		goto aS
	}
	bq = 4
aT:
	al = int32(uint32(aM)>>9)&8 | (dh<<(uint(bo)%32)&2 | bq) | v
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dJ != 0 {
		w = al
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dK != 771 {
		w = al
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = int32(uint32(dL)>>12)&1 | al
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+29)))
	if dM&16 == 0 {
		goto aU
	}
aV:
	w = br | 8
s:
	if aM&bo != 0 {
		goto aW
	}
	h = w
aX:
	if P != 0 {
		goto aY
	}
	am = bn
aZ:
	if h&8 != 0 {
		b = h
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if dT < 8 {
		b = h
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bu != 0 {
		goto a0
	}
	bv = 4160
a1:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	if bw == 0 {
		goto a2
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if bu != 0 {
		goto a3
	}
	by = 4164
a4:
	dV = *(*int32)(unsafe.Add(a, uint32(l0+by)))
	dW = Fn27941(m, bw, 2, dV)
	a = m.M
	if dW == 0 {
		bz = bx
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	bB = dX
a5:
	dZ = *(*int32)(unsafe.Add(a, uint32(bB)+144))
	if dZ == 0 {
		b = h
		goto d
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+29)))
	if d0&1 == 0 {
		b = h
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d1 != 0 {
		b = h
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bC&-256 != 768 {
		b = h
		goto d
	}
	if bC == 771 {
		goto a6
	}
	bD = h
a7:
	b = bD
d:
	bE = int32(uint32(bp)>>12) | am
	if b&8 != 0 {
		r = b
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if d2 < 9 {
		r = b
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bF != 0 {
		goto a8
	}
	bG = 4160
a9:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+bG)))
	if bH == 0 {
		goto ba
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if bF != 0 {
		goto bb
	}
	bJ = 4164
bc:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+bJ)))
	d5 = Fn27941(m, bH, 2, d4)
	a = m.M
	if d5 == 0 {
		bK = bI
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	bM = d6
bd:
	d8 = *(*int32)(unsafe.Add(a, uint32(bM)+164))
	if d8 == 0 {
		r = b
		goto e
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+33)))
	if d9&1 == 0 {
		r = b
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ea != 0 {
		r = b
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bN&-256 != 768 {
		r = b
		goto e
	}
	if bN == 771 {
		goto be
	}
	bO = b
bf:
	r = bO
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = r | 16
	if bE&1 != 0 {
		goto bg
	}
	bP = 12
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = am<<7&256 | bP | bE | 128
	goto aH
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aX != 0 {
		goto bi
	}
	aY = 4160
bj:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	if aZ == 0 {
		goto bk
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if aX != 0 {
		goto bl
	}
	a1 = 4164
bm:
	dp = *(*int32)(unsafe.Add(a, uint32(l0+a1)))
	dq = Fn27941(m, aZ, 2, dp)
	a = m.M
	if dq == 0 {
		a2 = a0
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	a4 = dr
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(a4)+104))
	ak = base.B2i32(dt == 0) & aj
bo:
	if ak != 0 {
		goto bp
	}
	a5 = 528
bq:
	if ak != 0 {
		goto br
	}
	a6 = 128
bs:
	R = a5
	S = a6
	goto aJ
A:
	aj = 1
	goto E
G:
	dn = *(*int32)(unsafe.Add(a, uint32(aW)+124))
	aj = base.B2i32(dn == 0)
	goto E
H:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(aV)+120))
	if dm == 0 {
		goto A
	}
	aW = aV
	goto G
aI:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aP != 0 {
		goto bt
	}
	aQ = 4160
bu:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	if aR == 0 {
		goto bv
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if aP != 0 {
		goto bw
	}
	aT = 4164
bx:
	dj = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	dk = Fn27941(m, aR, 2, dj)
	a = m.M
	if dk == 0 {
		aU = aS
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	aW = dl
	goto G
bt:
	aQ = 4168
	goto bu
bv:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aU = di
	goto H
bw:
	aT = 4172
	goto bx
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(a3)+100))
	if ds == 0 {
		ak = aj
		goto bo
	}
	a4 = a3
	goto bn
bi:
	aY = 4168
	goto bj
bk:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	a2 = do
	goto F
bl:
	a1 = 4172
	goto bm
bp:
	a5 = 0
	goto bq
br:
	a6 = 0
	goto bs
B:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(bd)+80))
	if dy != 0 {
		be = bd
		goto aP
	}
	T = R
	o = S
	goto r
aK:
	a8 = 4168
	goto aL
aM:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bc = du
	goto B
aN:
	bb = 4172
	goto aO
aQ:
	if Q < 2 {
		v = o
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bf != 0 {
		goto by
	}
	bg = 4160
bz:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+bg)))
	if bh == 0 {
		goto bA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if bf != 0 {
		goto bB
	}
	bj = 4164
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	dC = Fn27941(m, bh, 2, dB)
	a = m.M
	if dC == 0 {
		bk = bi
		goto I
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bm = dD
bD:
	dF = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if dF == 0 {
		v = o
		goto f
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if dG&1 == 0 {
		v = o
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dH != 0 {
		v = o
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dI != 771 {
		v = o
		goto f
	}
	goto aR
I:
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if dE == 0 {
		v = o
		goto f
	}
	bm = bl
	goto bD
by:
	bg = 4168
	goto bz
bA:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bk = dA
	goto I
bB:
	bj = 4172
	goto bC
aS:
	bq = 5
	goto aT
aU:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+33)))
	if dN&16 == 0 {
		w = br
		goto s
	}
	goto aV
aW:
	dO = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+60))
	dQ = Fn16731(m, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ&128 != 0 {
		goto bE
	}
	bs = w
bF:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dS&2 != 0 {
		goto bG
	}
	bt = w
bH:
	h = bt
	goto aX
bE:
	bs = w | 8
	goto bF
bG:
	bt = bs
	goto bH
aY:
	am = bn | 2
	goto aZ
C:
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(bA)+140))
	if dY == 0 {
		b = h
		goto d
	}
	bB = bA
	goto a5
a0:
	bv = 4168
	goto a1
a2:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bz = dU
	goto C
a3:
	by = 4172
	goto a4
a6:
	bD = h | 8
	goto a7
D:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(bL)+160))
	if d7 == 0 {
		r = b
		goto e
	}
	bM = bL
	goto bd
a8:
	bG = 4168
	goto a9
ba:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bK = d3
	goto D
bb:
	bJ = 4172
	goto bc
be:
	bO = b | 8
	goto bf
bg:
	bP = 76
	goto bh
ae:
	bQ = -1
	goto af
ag:
	Fn16448(m, f)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	return 0
ai:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+116))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+40)))
	if el&8 == 0 {
		goto bI
	}
	if Y == 256 {
		goto bJ
	}
	bT = Y
bK:
	if Z == 256 {
		goto bL
	}
	bU = Z
bM:
	if bU < bT {
		goto bN
	}
	bV = 1
bO:
	bW = bV
	goto aj
bI:
	if Y < Z {
		goto bP
	}
	bS = 1
bQ:
	bX = bS
	goto ak
bP:
	bS = -1
	goto bQ
bJ:
	bT = 65280
	goto bK
bL:
	bU = 65280
	goto bM
bN:
	bV = -1
	goto bO
al:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	en = *(*int32)(unsafe.Add(a, uint32(em)+116))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en)+40)))
	if eo&8 == 0 {
		goto bR
	}
	if aa == 256 {
		goto bS
	}
	bZ = aa
bT:
	if X == 256 {
		goto bU
	}
	b0 = X
bV:
	if b0 < bZ {
		goto bW
	}
	b1 = 1
bX:
	b2 = b1
	goto am
bR:
	if aa < X {
		goto bY
	}
	bY = 1
bZ:
	b3 = bY
	goto an
bY:
	bY = -1
	goto bZ
bS:
	bZ = 65280
	goto bT
bU:
	b0 = 65280
	goto bV
bW:
	b1 = -1
	goto bX
ao:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	if eu == 0 {
		j = i
		k = x
		g = e
		goto b
	}
	goto ap
ar:
	cc = cb - 1
	if cc != 0 {
		aq = aq + 2
		cb = cc
		goto aq
	}
	ac = ap
	goto l
as:
	if ad == 0 {
		j = i
		k = x
		g = e
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cd = 0
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+18)))
	if eC&3 == cd {
		goto b0
	}
	switch eA - 50380843 {
	case 0:
		goto b1
	case 1:
		goto b2
	default:
		ce = cd
	}
b3:
	ar = ce
J:
	if ar != 0 {
		s = i
		t = x
		goto y
	}
	j = i
	k = x
	g = e
	goto b
b0:
	eD = Fn13631(m, l0, 0, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ar = base.B2i32(eD != 0)
	goto J
b2:
	eH = Fn13636(m, l0, 24, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ce = eH
	goto b3
b1:
	eF = Fn13636(m, l0, 23, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ar = eF
	goto J
m:
	ag = 0
	if d == ag {
		z = ag
		goto t
	}
	if y < 0 {
		z = ag
		goto t
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if eR <= y {
		z = ag
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+y<<2)))
	z = eT
t:
	if an != 0 {
		goto b4
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(z)+52))
	cf = eW & 255
	if uint32(cf) <= 14 {
		goto b5
	}
	as = 0
b6:
	if as == 0 {
		goto K
	}
	eY = Fn15101(m, as, 9171683)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto K
	}
	Fn16448(m, f)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	return z
b4:
	Fn16448(m, f)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	return z
K:
	if e != 0 {
		goto b7
	}
	cg = z
b8:
	j = s
	k = t
	g = cg
	goto b
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(eV+cf<<2)+840))
	as = eX
	goto b6
b7:
	cg = e
	goto b8
at:
	ci = -1
	goto au
}
func Fn13692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ay, br, q, bs, bt, bu, az, bv, bw, ad, bx, by, ae, bz, af, bA int32
	var n, aA, aB, z, bB, bC, bD, A, bE, bF, bG, aC, r, bH, u, bI int32
	var bJ, bK, bL, bM, bN, aD, bO, aE, bP, h, bQ, bR, bS, bT, v, bU int32
	var bV, bW, aF, bX, bY, bZ, b0, aG, b1, ag, b2, b3, ah, ai, b4, b5 int32
	var B, b6, b7, b8, aj, C, b9, ca, cb, cc, cd, ce, aH, cf, aI, b int32
	var o, cg, ch, ci, cj, D, aJ, aK, aL, aM, aN, aO, ck, e, cl, d int32
	var cm, aP, cn, co, cp, cq, aQ, cr, cs, ct, ak, cu, cv, cw, cx, cy int32
	var aR, cz, aS, E, aT, F, aU, G, aV, al, aW, w, cA, cB, cC, cD int32
	var cE, cF, aX, cG, cH, aY, am, cI, cJ, an, cK, cL, cM, cN, aZ, cO int32
	var cP, ao, cQ, cR, x, cS, cT, cU, cV, cW, cX, cY, ap, cZ, c0, a0 int32
	var c1, c2, c3, aq, ar, p, a1, c4, c5, c6, a2, c7, a3, as, at, c8 int32
	var a4, c9, da, a5, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, a6 int32
	var dm, dn, a7, do, dp, dq, dr, a8, ds, dt, du, a9, dv, ba, dw, dx int32
	var bb, dy, dz, dA, dB, bc, dC, dD, dE, dF, dG, dH, f, H, g, dI int32
	var dJ, dK, y, dL, bd, dM, dN, dO, dP, dQ, dR, dS, dT, I, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, au, d7, d8, s, d9 int32
	var ea, J, eb, ec, ed, K, ee, ef, be, eg, eh, ei, av, ej, bf, ek int32
	var el, em, en, eo, ep, aw, eq, er, t, es, et, eu, ev, bg, ew, ex int32
	var ey, bh, ez, eA, eB, L, eC, eD, eE, ax, eF, N, bi, eG, eH, bj int32
	var eI, c int32
	var eJ, eK, eL, eM, eN, eO, eP, bk, bl, bm, eQ, eR, eS, eT, eU, i int64
	var O, P, Q, R, S, T, U, bn, j, bo, k, V, W, X, Y, Z int64
	var aa, ab, bp, l, bq, ac int64
	_ = dh
	ay = 0
	br = m.G0
	q = br - 48
	m.G0 = q
	if l0 == ay {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs != 0 {
		goto b
	}
	if 23 < uint32(l1) {
		goto m
	}
	if int32(1)<<(uint(l1)%32)&12582913 == 0 {
		goto m
	}
	if l1 == 23 {
		goto n
	}
	if l5 == 0 {
		goto n
	}
m:
	Fn14959(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn14960(m, 8988833, 211, 8539635)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	az = 0
	Fn13931(m, l0, 80, 786691, az, az)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	c = -1
c:
	m.G0 = q + 48
	return c
n:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bw != 0 {
		goto o
	}
	ad = 0
	if l0 == ad {
		ae = ad
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx != 0 {
		ae = ad
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ae = by
p:
	if ae == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = m.T0[bz].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if af < 0 {
		c = af
		goto c
	}
	if af == 0 {
		goto b
	}
o:
	n = l0 + 2804
	aA = 0
	aB = ay
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	z = 0
	if l0 == z {
		A = z
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bB != 0 {
		A = z
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bC != 0 {
		A = z
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = base.B2i32(bD == 1)
f:
	if A == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+2800))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+2796))
	if uint32(bE) < uint32(bF) {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+2776))
	aC = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	r = *(*int32)(unsafe.Add(a, uint32(aC)))
	if r != 0 {
		goto C
	}
D:
	if r == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eJ = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(n))) = eN
	*(*int64)(unsafe.Add(a, uint32(l0)+2796)) = 1
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Fn15841(m, bI, 8988833, 163)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn13347(m, r)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
g:
	bL = Fn13327(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if 0 < bL {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bN == 1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+2800))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+2796))
	if uint32(bO) <= uint32(aD) {
		goto E
	}
	aI = aD
F:
	b = n + aI*40
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 21 {
		goto G
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if ci == 0 {
		goto h
	}
H:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+2776))
	D = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		goto I
	}
	aK = 0
	aL = aJ
J:
	aM = aK + 1
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if aN != 0 {
		aK = aM
		aL = aN
		goto J
	}
	aO = aM
K:
	if 99 < uint32(aO) {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ck != 0 {
		goto b
	}
	e = Fn15838(m, 40, 8988833, 89)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = Fn13346(m, b+30, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if d != 0 {
		goto L
	}
	aP = 0
M:
	if aP == 0 {
		goto N
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eU
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = Fn15855(m, cs, ct, 8988833, 104)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	if ak == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	w = d
e:
	if w != 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn15841(m, cA, 8988833, 129)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15841(m, e, 8988833, 130)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn13347(m, d)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
q:
	cE = Fn13697(m, l0, b, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto d
	}
	goto b
a:
	return 0
Q:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if eA == 0 {
		goto i
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if eB == 0 {
		goto i
	}
	L = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if eC == L {
		N = L
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if eD == 0 {
		N = L
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if eE == 0 {
		N = L
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if eF != 0 {
		goto R
	}
	N = base.B2i32(ax == 13)
j:
	bi = N
S:
	if bi == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 2
	goto b
T:
	Fn14959(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn14960(m, 8988833, 586, 8539635)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bh = 0
	Fn13931(m, l0, 10, 786691, bh, bh)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto b
U:
	Fn14959(m)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	Fn14960(m, 8988833, 576, 8539635)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bg = 0
	Fn13931(m, l0, 10, 245, bg, bg)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 3
	aw = 0
	if l0 == aw {
		t = aw
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eq != 0 {
		t = aw
		goto r
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = er
r:
	es = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = es & -16
	et = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = et | 9
	c = bf
	goto c
C:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bH
	goto D
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aX&2 != 0 {
		goto W
	}
	if l1 != o {
		goto X
	}
Y:
	am = 0
	if l0 == am {
		an = am
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cI != 0 {
		an = am
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	an = cJ
s:
	if l1 != 23 {
		goto k
	}
	if an == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if cK != 0 {
		goto Z
	}
aa:
	Fn14959(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn14960(m, 8988833, 325, 8539635)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aZ = 0
	Fn13931(m, l0, 10, 100, aZ, aZ)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+2796)) = 0
	aE = 0
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	h = n + aE*40
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bP, h, h+4, h+8, h+12, h+20, h+28, h+30)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	v = Fn13698(m, l0, 0, bS, 8988833, 254)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if v <= 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+2796))
	*(*int32)(unsafe.Add(a, uint32(l0)+2796)) = b9 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cd = m.T0[cc].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto ad
	}
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+2800))
	aI = cf
	goto F
ac:
	if 0 < v {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	eO = *(*int64)(unsafe.Add(a, uint32(bY)+360))
	if eO == 0 {
		goto ag
	}
	eP = Fn16051(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	bk = *(*int64)(unsafe.Add(a, uint32(b0)+360))
	bl = bk - eP
	if uint64(bl) <= uint64(bk) {
		goto ah
	}
	bm = 0
ai:
	aG = base.B2i32(uint64(bm) < 15000001)
aj:
	if aG == 0 {
		aj = v
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b1 == 1 {
		aj = v
		goto t
	}
	ag = 0
	if l0 == ag {
		ah = ag
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b2 != 0 {
		ah = ag
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ah = b3
u:
	if ah == 0 {
		goto ak
	}
	b7 = Fn13327(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aj = b7
t:
	C = aj
v:
	if 0 < C {
		goto d
	}
	c = C
	goto c
af:
	Fn14959(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn14960(m, 8977267, 1069, 8922546)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aF = 0
	Fn13931(m, l0, 80, 786691, aF, aF)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	C = 0
	goto v
ag:
	aG = 0
	goto aj
ah:
	bm = bl
	goto ai
ak:
	ai = 0
	if l0 == ai {
		B = ai
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b4 != 0 {
		B = ai
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = b5
w:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = b6 | 1
	C = v
	goto v
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2796))
	if uint32(aH) < 32 {
		aE = aH
		goto ab
	}
	goto ae
G:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cg != 0 {
		goto al
	}
am:
	if o == 22 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if ch != 0 {
		goto H
	}
	goto h
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+2772)) = 0
	goto am
I:
	aO = 0
	goto K
L:
	aP = e
	goto M
N:
	Fn15841(m, e, 8988833, 92)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn13347(m, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn14960(m, 8988833, 94, 8877546)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aQ = 0
	Fn13931(m, l0, 80, 786691, aQ, aQ)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
O:
	Fn15841(m, e, 8988833, 106)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn13347(m, d)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8988833, 108, 8877546)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aR = 0
	Fn13931(m, l0, 80, 524303, aR, aR)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = d
	w = d
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW
	if al == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	w = d
	goto e
ap:
	F = E
	aU = aT
aq:
	if aU == 0 {
		goto ar
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G == 0 {
		goto an
	}
	k = *(*int64)(unsafe.Add(a, uint32(G)))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	bp = k<<(uint(V)%64) | k&W<<(uint(X)%64) | (k&Y<<(uint(Z)%64) | k&aa<<(uint(ab)%64)) | (int64(uint64(k)>>(uint(ab)%64))&aa | int64(uint64(k)>>(uint(Z)%64))&Y | (int64(uint64(k)>>(uint(X)%64))&W | int64(uint64(k)>>(uint(V)%64))))
	l = *(*int64)(unsafe.Add(a, uint32(d)))
	bq = l<<(uint(V)%64) | l&W<<(uint(X)%64) | (l&Y<<(uint(Z)%64) | l&aa<<(uint(ab)%64)) | (int64(uint64(l)>>(uint(ab)%64))&aa | int64(uint64(l)>>(uint(Z)%64))&Y | (int64(uint64(l)>>(uint(X)%64))&W | int64(uint64(l)>>(uint(V)%64))))
	aV = base.B2i32(uint64(bq) < uint64(bp)) - base.B2i32(uint64(bp) < uint64(bq))
	if aV <= 0 {
		F = G
		aU = aV
		goto aq
	}
	al = F
	aW = G
	goto x
P:
	i = *(*int64)(unsafe.Add(a, uint32(E)))
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bn = i<<(uint(O)%64) | i&P<<(uint(Q)%64) | (i&R<<(uint(S)%64) | i&T<<(uint(U)%64)) | (int64(uint64(i)>>(uint(U)%64))&T | int64(uint64(i)>>(uint(S)%64))&R | (int64(uint64(i)>>(uint(Q)%64))&P | int64(uint64(i)>>(uint(O)%64))))
	j = *(*int64)(unsafe.Add(a, uint32(d)))
	bo = j<<(uint(O)%64) | j&P<<(uint(Q)%64) | (j&R<<(uint(S)%64) | j&T<<(uint(U)%64)) | (int64(uint64(j)>>(uint(U)%64))&T | int64(uint64(j)>>(uint(S)%64))&R | (int64(uint64(j)>>(uint(Q)%64))&P | int64(uint64(j)>>(uint(O)%64))))
	aT = base.B2i32(uint64(bo) < uint64(bn)) - base.B2i32(uint64(bn) < uint64(bo))
	if aT <= 0 {
		goto ap
	}
	al = aS
	aW = E
	goto x
ar:
	w = 0
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	w = d
	goto e
W:
	cG = Fn13697(m, l0, b, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		c = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	c = 0
	goto c
as:
	if o == 21 {
		goto at
	}
	if aX&1 != 0 {
		goto au
	}
	if aY == 0 {
		goto av
	}
	if o == 22 {
		goto aw
	}
	bc = o
ax:
	switch bc&255 - 20 {
	case 0, 1, 2:
		goto T
	case 3:
		goto Q
	default:
		goto U
	}
X:
	aY = base.B2i32(o != 20)
	if base.B2i32(base.B2i32(l1 == 22)&base.B2i32(l2 != aA) == aA)|aY != 0 {
		goto as
	}
	goto Y
k:
	if l2 != 0 {
		goto ay
	}
az:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l4 == 0 {
		goto aA
	}
	if uint32(l4) < uint32(ao) {
		goto aB
	}
	x = ao
aC:
	if x != 0 {
		goto aD
	}
aE:
	if l5 != 0 {
		goto aF
	}
	cX = Fn13697(m, l0, b, x)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		c = -1
		goto c
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l6))) = x
	c = 1
	goto c
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if cL != 0 {
		goto k
	}
	goto aa
ay:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cP)
	goto az
aA:
	if ao == 0 {
		goto aG
	}
aH:
	c = 0
	goto c
aG:
	cQ = Fn13697(m, l0, b, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		c = -1
		goto c
	}
	goto aH
aB:
	x = l4
	goto aC
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, l3, cS+cT, x)
	goto aE
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cU != 0 {
		goto y
	}
	cV = Fn13697(m, l0, b, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto y
	}
	c = -1
	goto c
at:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap <= 0 {
		goto z
	}
	if ap == 1 {
		goto z
	}
	if ap == 2 {
		goto aI
	}
z:
	Fn14959(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn14960(m, 8988833, 386, 8539635)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a0 = 0
	Fn13931(m, l0, 10, 205, a0, a0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
aI:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = c2 + c3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if a1 != 0 {
		goto aJ
	}
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if a2 != 0 {
		at = a2
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)+176))
	if a3 != 0 {
		goto aL
	}
	as = aB
aM:
	if as != 0 {
		at = as
		goto A
	}
	a4 = 0
aN:
	if ar != 1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = p
	dj = Fn13697(m, l0, b, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2772))
	a6 = dl + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2772)) = a6
	if a6 == 5 {
		goto aP
	}
	if p != 100 {
		goto aQ
	}
	Fn14959(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn14960(m, 8988833, 442, 8539635)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	a8 = 0
	Fn13931(m, l0, 40, 339, a8, a8)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[a1].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, c4, 21, aq, 2, l0, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aK
A:
	m.T0[at].(func(*base.Module, int32, int32, int32))(m, l0, 16388, ar<<8|p)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a4 = at
	goto aN
aL:
	as = a3
	goto aM
aR:
	Fn14959(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn14960(m, 8988833, 457, 8539635)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a9 = 0
	Fn13931(m, l0, 47, 246, a9, a9)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
aO:
	if ar != 2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	Fn14959(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn14960(m, 8988833, 448, 8539635)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	a5 = -1
	Fn13931(m, l0, a5, p+1000, 8955020, q)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dc | 2
	dd = Fn13697(m, l0, b, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		c = a5
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	dh = Fn13597(m, df, dg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	c = 0
	goto c
aP:
	Fn14959(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn14960(m, 8988833, 412, 8539635)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a7 = 0
	Fn13931(m, l0, 10, 409, a7, a7)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
aQ:
	if p != 0 {
		aB = a4
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dp | 2
	c = 0
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	ba = 0
	dw = Fn13697(m, l0, b, ba)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		goto aS
	}
	bb = -1
aT:
	c = bb
	goto c
aS:
	bb = ba
	goto aT
av:
	dy = Fn13697(m, l0, b, 0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		goto d
	}
	goto b
aU:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+2776))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	if dC == dE {
		goto aV
	}
aW:
	dG = Fn13697(m, l0, b, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto d
	}
	goto b
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dA == 0 {
		goto aU
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	bc = dB
	goto ax
aX:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = 16
	g = q + H
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(g))) = ac
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	y = 8
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dJ | (dK<<(uint(y)%32) | dL<<(uint(H)%32))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	dM = bd<<(uint(y)%32) | int32(uint32(bd)>>(uint(y)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(dM)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dN | (dO<<(uint(y)%32) | dP<<(uint(H)%32))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dQ | (dR<<(uint(y)%32) | dS<<(uint(H)%32))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if dT == 20 {
		goto aY
	}
	J = 0
	if l0 == J {
		K = J
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eb != 0 {
		K = J
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ec != 0 {
		K = J
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	K = base.B2i32(ed == 1)
l:
	if K == 0 {
		goto aZ
	}
	Fn13928(m, l0, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	av = m.T0[ei].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if av < 0 {
		goto a0
	}
	bf = -1
	if av == 0 {
		c = bf
		goto c
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if ek&4 != 0 {
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	en = *(*int32)(unsafe.Add(a, uint32(em)+8))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, el)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto d
	}
	goto V
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 11 < uint32(dF) {
		goto aX
	}
	goto aW
aY:
	I = -1
	dU = Fn13328(m, l0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU < 0 {
		c = I
		goto c
	}
	dW = Fn13965(m, l0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW <= 0 {
		goto a1
	}
a2:
	dZ = Fn13697(m, l0, b, 0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		c = I
		goto c
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if d1&4 != 0 {
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, d2)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 3
	au = 0
	if l0 == au {
		s = au
		goto B
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d7 != 0 {
		s = au
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = d8
B:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = d9 & -16
	ea = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = ea | 9
	c = I
	goto c
a1:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if dY == 1 {
		c = I
		goto c
	}
	goto a2
aZ:
	Fn14959(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn14960(m, 8988833, 540, 8539635)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	be = 0
	Fn13931(m, l0, 80, 786691, be, be)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
a0:
	c = av
	goto c
i:
	Fn14959(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14960(m, 8988833, 600, 8539635)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bj = 0
	Fn13931(m, l0, 10, 245, bj, bj)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto b
R:
	bi = base.B2i32(ax == 0) | base.B2i32(ax == 22)
	goto S
}
func Fn20211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, bk, e, x, al, bl, b, k, bm, y, bn, bo, bp, bq, br, bs int32
	var am, bt, bu, bv, bw, bx, by, D, an, ao, bz, bA, Q, ap, bB, s int32
	var bC, bD, bE, bF, t, bG, z, E, bH, bI, i, bJ, bK, q, bL, aq int32
	var g, ar, F, bM, bN, bO, as, bP, bQ, bR, bS, at, bT, bU, n, bV int32
	var u, bW, G, bX, au, bY, bZ, b0, b1, o, H, b2, b3, I, av, b4 int32
	var r, R, b5, b6, b7, b8, b9, ca, J, cb, cc, cd, ce, S, cf, cg int32
	var aw, ax, ay, v, p, T, az, aA, ch, aB, ci, cj, K, aC, aD, U int32
	var aE, V, ck, aF, aG, aH, cl, aI, aJ, W, aK, cm, aL, cn, aM, j int32
	var X, Y, Z, co, A, aa, cp, cq, aN, cr, ab, w, L, cs, ct, cu int32
	var aO, cv, cw, ac, aP, aQ, cx, aR, aS, cy, aT, cz, N, c, cA, cB int32
	var cC, aU, aV, aW, cD, cE, ad, cF, d, aX, ae, aY, aZ, cG, a0, cH int32
	var a1, cI, O, af, ag, ah, cJ, cK, a2, cL, cM, a3, cN, P, cO, cP int32
	var cQ, cR, cS, B, cT, cU, cV, a4, cW, a5, ai, a6, cX, cY, a7, cZ int32
	var aj, a8, a9, c0, c1, c2, ba, bb, c3, c4, bc, ak, bd, be, c5, bf int32
	var l, c6, c7, c8, h int32
	var c9, bg, da, bh, C, db, bi, dc, dd, bj, de int64
	f = l4
	bk = m.G0
	e = bk - 48
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(x) <= 2 {
		goto v
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if bm == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bn&4 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bo) < uint32(bp) {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if bq == 0 {
		goto i
	}
	br = Fn19946(m, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	D = br
k:
	if D != 0 {
		h = D
		goto b
	}
i:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if an&2 != 0 {
		goto w
	}
	Q = an
x:
	if l5 != 0 {
		s = 0
		goto l
	}
	ap = 0
	if Q&8 == ap {
		s = ap
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = bB
l:
	bC = Q & 65527
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(k)+228))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+52))
	bF = *(*int32)(unsafe.Add(a, _consts[140]))
	t = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bE, f, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if t == 0 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+228))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if bH != 0 {
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = bI
A:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = C
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 48
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bJ
	q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if bL == 0 {
		i = q
		goto A
	}
	db = *(*int64)(unsafe.Add(a, uint32(z)+16))
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = db + bi
	dc = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dc + bi
	if q == 0 {
		goto B
	}
	dd = *(*int64)(unsafe.Add(a, uint32(q)+32))
	g = q
	bj = dd
C:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g)+28)))
	if 2 <= bj {
		goto D
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	bR = bQ | ar&8
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if bS != 0 {
		goto E
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if bV&2 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g == bW {
		goto F
	}
G:
	G = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if G == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = u
	if u != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G
e:
	de = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = de - 1
	au = 1
	bY = *(*int32)(unsafe.Add(a, uint32(n)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	b0 = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[b0].(func(*base.Module, int32, int32, int32))(m, bY, bZ, au)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	o = g
	H = au
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn20216(m, b, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if I&17 == 0 {
		goto d
	}
	av = I & 65519
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(av)
	if I&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b4 = av ^ 3
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(b4)
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+40)))
	if b5 == 0 {
		goto n
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+41)) = uint8(b6)
n:
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	if I&8 != 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b7 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
d:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if base.B2i32(b8 == 0)|(H^1) != 0 {
		goto o
	}
	Fn20216(m, o, b2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if ca&32 != 0 {
		goto J
	}
	Fn19910(m, o)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
o:
	if s == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+220))
	S = m.T0[ce].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, s, e+44, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if S != 0 {
		goto K
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+44))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(j)+28)))
	Y = X | 8
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(Y)
	if X&17 == 0 {
		ab = Y
		w = j
		goto q
	}
	Z = Y & 65519
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(Z)
	if X&1 == 0 {
		ab = Z
		w = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	co = Z ^ 3
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(co)
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aa
	if aa != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+40)))
	if cp == 0 {
		goto r
	}
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+41)) = uint8(cq)
r:
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	aN = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+28)))
	ab = cr
	w = aN
q:
	if ab&32 != 0 {
		goto M
	}
	Fn19910(m, w)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	if l2&251 == 1 {
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(cw)))
	aP = 8
	aQ = int32(uint32((ac^base.I32_rotr(ac, int32(16)))&-16711936)>>(uint(aP)%32)) ^ base.I32_rotr(ac, aP)
	if aQ == 0 {
		goto s
	}
	Fn20218(m, l0, aQ, 4, f, e+40)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aR != 0 {
		h = aR
		goto b
	}
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = *(*int32)(unsafe.Add(a, uint32(aS)+220))
	aT = m.T0[cy].(func(*base.Module, int32, int32, int32, int32) int32)(m, aS, l3, e+44, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if aT != 0 {
		h = aT
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cA == l3 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cC
	if l3 == 1 {
		goto P
	}
	aU = 0
Q:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aU)
	aV = N
R:
	aW = Fn19956(m, aV)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aW != 0 {
		goto S
	}
	ad = 0
	cF = m.G0
	d = cF - 96
	m.G0 = d
	if l2 == 4 {
		goto T
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cH == 0 {
		goto U
	}
V:
	O = 0
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if af == O {
		bb = ad
		goto W
	}
	ag = 1
	ah = ad
X:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a2 = cK + ag
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a2-1))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = cJ & (cL<<8 | cM)
	cN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	P = a3 + cN
	if base.B2i32(l2 != 3) == 0 {
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	if uint32(cY) < uint32(a3+4) {
		goto Z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	a8 = 8
	if int32(uint32((aj^base.I32_rotr(aj, int32(16)))&-16711936)>>(uint(a8)%32))^base.I32_rotr(aj, a8) != x {
		goto g
	}
	a9 = 8
	*(*int32)(unsafe.Add(a, uint32(P))) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(a9)%32)) ^ base.I32_rotr(f, a9)
	bb = ah
W:
	if bb != af {
		l = O
		goto c
	}
aa:
	if l2 == 5 {
		goto ab
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 77151
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8645452
	be = 11
	Fn19851(m, be, 9005116, d+16)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	l = be
c:
	m.G0 = d + 96
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = l
	Fn20210(m, c)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto b
	}
	Fn20218(m, l0, f, l2, l3, e+40)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	h = c8
b:
	m.G0 = e + 48
	return h
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 77186
	*(*int32)(unsafe.Add(a, uint32(e))) = 8645452
	al = 11
	Fn19851(m, al, 9005116, e)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		h = al
		goto b
	}
a:
	return 0
j:
	am = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if am != 0 {
		h = am
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)+156))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+168))
	if uint32(bu) < uint32(bt) {
		goto ac
	}
	bx = Fn19948(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	D = bx
	goto k
ac:
	bv = Fn19947(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	D = bv
	goto k
w:
	ao = Fn19946(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ao != 0 {
		h = ao
		goto b
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	Q = bA
	goto x
y:
	o = 0
	H = 0
	goto f
z:
	c9 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = c9 + bg
	da = *(*int64)(unsafe.Add(a, uint32(E)+32))
	bh = da + bg
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = bh
	g = E
	bj = bh
	goto C
B:
	aq = 0
	o = aq
	H = aq
	goto f
D:
	if ar&32 != 0 {
		goto ad
	}
	Fn19910(m, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 66913
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8645452
	as = 11
	Fn19851(m, as, 9005116, e+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = as
	goto b
ad:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+144))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(F)+128))
	*(*int32)(unsafe.Add(a, uint32(F)+128)) = bN - 1
	goto ae
E:
	at = 1
	bT = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Fn20216(m, g, bT+at)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	o = g
	H = at
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = G
	goto e
af:
	bX = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+41)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	if u == 0 {
		goto af
	}
	goto m
I:
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = b
	goto n
J:
	J = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(J)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = cc - 1
	goto o
K:
	cg = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(cg) < uint32(s) {
		h = S
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+224))
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if ay == ax {
		goto h
	}
	v = s - 1
	p = ay
ag:
	T = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if T != 0 {
		goto ah
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ch) <= 4000 {
		goto ai
	}
	K = p + 12
	aC = 500
	base.MemoryCopy(m, aw, K, aC)
	aD = 0
	base.MemoryFill(m, K, aD, aC)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aD
	U = ax
aj:
	aE = aw + U<<2
	V = *(*int32)(unsafe.Add(a, uint32(aE)))
	if V == 0 {
		goto u
	}
	if v+1 == V {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ck + aF
	aG = base.I32_rem_u_s(V-aF, int32(125))
	aH = K + aG<<2
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cl != 0 {
		goto ak
	}
	aL = aH
al:
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn
u:
	aM = U + 1
	if aM != 125 {
		U = aM
		goto aj
	}
h:
	h = S
	goto b
ah:
	az = base.I32_div_u_s(v, T)
	aA = *(*int32)(unsafe.Add(a, uint32(p+az<<2)+12))
	if aA != 0 {
		v = v - az*T
		p = aA
		goto ag
	}
	goto h
ai:
	aB = p + int32(uint32(v)>>3)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+12)))
	cj = ci & base.I32_rotl(int32(-2), v&7)
	*(*uint8)(unsafe.Add(a, uint32(aB)+12)) = uint8(cj)
	goto h
ak:
	aI = aG
am:
	aJ = aI + 1
	if uint32(aJ) <= 124 {
		goto an
	}
	W = 0
ao:
	aK = K + W<<2
	cm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cm != 0 {
		aI = W
		goto am
	}
	aL = aK
	goto al
an:
	W = aJ
	goto ao
L:
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = j
	goto r
M:
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(L)+144))
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(L)+128))
	*(*int32)(unsafe.Add(a, uint32(L)+128)) = ct - 1
	goto p
N:
	aO = Fn20217(m, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if aO != 0 {
		h = aO
		goto b
	}
	if l2 != 1 {
		goto s
	}
	h = 0
	goto b
O:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = cB
	goto R
P:
	aU = 100
	goto Q
S:
	Fn20210(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	h = aW
	goto b
T:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 8
	if x == int32(uint32((ae^base.I32_rotr(ae, int32(16)))&-16711936)>>(uint(aY)%32))^base.I32_rotr(ae, aY) {
		a0 = 8
		*(*int32)(unsafe.Add(a, uint32(aX))) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(a0)%32)) ^ base.I32_rotr(f, a0)
		l = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 77111
	*(*int32)(unsafe.Add(a, uint32(d))) = 8645452
	aZ = 11
	Fn19851(m, aZ, 9005116, d)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	l = aZ
	goto c
U:
	a1 = Fn20219(m, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if a1 != 0 {
		l = a1
		goto c
	}
	goto V
g:
	ba = ah + 1
	if af != ba {
		ag = ag + 2
		ah = ba
		goto X
	}
	goto aa
ap:
	*(*uint8)(unsafe.Add(a, uint32(B-1))) = uint8(f)
	c0 = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B-3))) = uint8(c0)
	c1 = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(c1)
	c2 = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(B-2))) = uint8(c2)
	l = O
	goto c
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[cO].(func(*base.Module, int32, int32, int32))(m, c, P, d+72)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if uint32(cQ) <= uint32(cR) {
		goto g
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+90)))
	B = P + cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+40))
	if uint32(cT+cV) < uint32(B) {
		goto aq
	}
	a5 = B - 4
	ai = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = 8
	if x == int32(uint32((ai^base.I32_rotr(ai, int32(16)))&-16711936)>>(uint(a6)%32))^base.I32_rotr(ai, a6) {
		goto ap
	}
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 77130
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8645452
	a4 = 11
	Fn19851(m, a4, 9005116, d+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	l = a4
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 77139
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8645452
	a7 = 11
	Fn19851(m, a7, 9005116, d+48)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	l = a7
	goto c
ar:
	bf = 8
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(bf)%32)) ^ base.I32_rotr(f, bf)
	l = O
	goto c
ab:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bc = c3 + c4
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bd = 8
	if int32(uint32((ak^base.I32_rotr(ak, int32(16)))&-16711936)>>(uint(bd)%32))^base.I32_rotr(ak, bd) == x {
		goto ar
	}
	goto t
	goto t
}
func Fn20562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, j, h, u, ab, ac, i, ad, ae, af, n, ag, ah, k, o, d int32
	var f, p, v, e, w, g, x, q, y, b, z, c, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, ai int32
	var U, V, r, W, X, l int32
	var Y, Z, s, t, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN int64
	aa = m.G0
	j = aa - 16
	m.G0 = j
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = h + l2
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < uint32(u) {
		goto d
	}
	d = l1
	f = h
e:
	if l3 < f {
		goto f
	}
	U = f
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = U + l2
	V = l2 * 48
	if V != 0 {
		goto h
	}
i:
	if l2 <= 0 {
		l = d
		goto a
	}
	r = l3*48 + d + 24
	W = l3
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	X = W + 1
	if X < l2+l3 {
		r = r + 48
		W = X
		goto j
	}
	l = d
a:
	m.G0 = j + 16
	return l
d:
	if 200 <= u {
		goto k
	}
	Y = 200
	Z = base.I64_extend_i32_s(l2) + base.I64_extend_i32_s(h)<<1
	if Y <= Z {
		goto l
	}
	s = Z
m:
	t = s*48 | 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(ad) <= uint32(l1) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(ae) <= uint32(l1) {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(l1) < uint32(af) {
		goto b
	}
	aj = int64(*(*uint16)(unsafe.Add(a, uint32(i)+310)))
	if uint64(t) <= uint64(aj) {
		k = l1
		o = h
		goto c
	}
b:
	n = Fn19877(m, i, l1, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
	if n == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	k = n
	o = ah
c:
	*(*uint32)(unsafe.Add(a, uint32(k)+4)) = uint32(s)
	d = k
	f = o
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = 200
	Fn19917(m, l0, 8960322, j)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		l = 0
		goto a
	}
o:
	return 0
l:
	s = Y
	goto m
n:
	if 129 <= uint64(t) {
		goto b
	}
	k = l1
	o = h
	goto c
p:
	l = 0
	goto a
f:
	p = (f - l3) & 3
	if p != 0 {
		goto q
	}
	q = f
r:
	if uint32(l3-f) <= 4294967292 {
		goto s
	}
t:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	U = ai
	goto g
q:
	v = 48
	e = f*v + d - 40
	w = p
u:
	g = e + l2*v
	ak = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	x = w - 1
	if x != 0 {
		e = e - 48
		w = x
		goto u
	}
	q = f - p
	goto r
s:
	y = 48
	b = q*y + d - 184
	z = q
v:
	c = b + l2*y
	A = 184
	aq = *(*int64)(unsafe.Add(a, uint32(b+A)))
	*(*int64)(unsafe.Add(a, uint32(c+A))) = aq
	B = 176
	ar = *(*int64)(unsafe.Add(a, uint32(b+B)))
	*(*int64)(unsafe.Add(a, uint32(c+B))) = ar
	C = 168
	as = *(*int64)(unsafe.Add(a, uint32(b+C)))
	*(*int64)(unsafe.Add(a, uint32(c+C))) = as
	D = 160
	at = *(*int64)(unsafe.Add(a, uint32(b+D)))
	*(*int64)(unsafe.Add(a, uint32(c+D))) = at
	E = 152
	au = *(*int64)(unsafe.Add(a, uint32(b+E)))
	*(*int64)(unsafe.Add(a, uint32(c+E))) = au
	F = 144
	av = *(*int64)(unsafe.Add(a, uint32(b+F)))
	*(*int64)(unsafe.Add(a, uint32(c+F))) = av
	G = 96
	aw = *(*int64)(unsafe.Add(a, uint32(b+G)))
	*(*int64)(unsafe.Add(a, uint32(c+G))) = aw
	H = 104
	ax = *(*int64)(unsafe.Add(a, uint32(b+H)))
	*(*int64)(unsafe.Add(a, uint32(c+H))) = ax
	I = 112
	ay = *(*int64)(unsafe.Add(a, uint32(b+I)))
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ay
	J = 120
	az = *(*int64)(unsafe.Add(a, uint32(b+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = az
	K = 128
	aA = *(*int64)(unsafe.Add(a, uint32(b+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aA
	L = 136
	aB = *(*int64)(unsafe.Add(a, uint32(b+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aB
	N = 88
	aC = *(*int64)(unsafe.Add(a, uint32(b+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aC
	O = 80
	aD = *(*int64)(unsafe.Add(a, uint32(b+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aD
	P = 72
	aE = *(*int64)(unsafe.Add(a, uint32(b+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aE
	Q = -64
	aF = *(*int64)(unsafe.Add(a, uint32(b-Q)))
	*(*int64)(unsafe.Add(a, uint32(c-Q))) = aF
	R = 56
	aG = *(*int64)(unsafe.Add(a, uint32(b+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = aG
	S = 48
	aH = *(*int64)(unsafe.Add(a, uint32(b+S)))
	*(*int64)(unsafe.Add(a, uint32(c+S))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	T = z - 4
	if l3 < T {
		b = b - 192
		z = T
		goto v
	}
	goto t
h:
	base.MemoryFill(m, d+l3*48+8, int32(0), V)
	goto i
}
func Fn20861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, bs, b, bt, c, u, aJ, aK, bu, bv, bw, bx, v, w, aL, aM int32
	var by, bz, bA, bB, k, aN, x, aO, aP, bC, bD, bE, bF, f, y, aQ int32
	var aR, bG, bH, bI, bJ, z, i, ak, bK, bL, aS, A, bM, bN, bO, bP int32
	var bQ, aT, G, aU, H, aV, al, bR, bS, am, bT, bU, an, aW, ao, bV int32
	var bW, aX, bX, aY, aZ, bY, I, e, a0, a1, bZ, a2, b0, b1, b2, b3 int32
	var b4, b5, a3, b6, b7, ap, l, n, J, K, aq, a4, L, b8, ar, N int32
	var b9, B, a5, ca, a6, cb, cc, C, D, a7, as, O, at, a8, cd, ce int32
	var cf, cg, P, Q, ch, ci, cj, au, R, ck, S, a9, cl, cm, cn, ba int32
	var av, aw, T, co, ax, U, cp, V, bb, cq, cr, cs, bc, ct, cu, W int32
	var X, Y, ay, bd, cv, cw, cx, Z, cy, cz, cA, az, aa, cB, ab, be int32
	var cC, cD, cE, bf, cF, cG, bg, cH, cI, ac, ad, aA, ae, bh, aB, E int32
	var o, p, af, ag, aC, bi, ah, cJ, aD, ai, cK, F, bj, cL, bk, cM int32
	var cN, cO, q, r, s, bl, aE, aF, bm, cP, cQ, h, cR, cS, cT, cU int32
	var cV, cW, cX, cY, bn, aG, cZ, t, c0, c1, bo, d, bp, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var bq, dj, dk, j, aH, br, aj, dl int64
	var aI float64
	_, _, _, _, _, _ = bP, b4, ce, ct, dd, df
	g = 0
	bq = 0
	bs = m.G0
	b = bs - 368
	m.G0 = b
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u == g {
		v = g
		goto l
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	aK = 514
	if aJ&aK != aK {
		goto t
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	if bu != 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = bv
l:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if w == 0 {
		k = g
		goto m
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	aM = 514
	if aL&aM != aM {
		goto u
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	if by != 1 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	k = bz
m:
	aN = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if x == aN {
		f = aN
		goto n
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	aP = 514
	if aO&aP != aP {
		goto v
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if bC != 1 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f = bD
n:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if y == 0 {
		z = g
		goto o
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	aR = 514
	if aQ&aR != aR {
		goto w
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if bG != 1 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = bH
o:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if ak&36 != 0 {
		goto B
	}
	if ak&8 != 0 {
		goto C
	}
	if ak&18 == 0 {
		j = bq
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK == 0 {
		j = bq
		goto c
	}
	bL = m.G0
	aS = 16
	A = bL - aS
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	bP = Fn20042(m, bM, A+8, bN, bO)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + aS
	j = dk
c:
	if k == 0 {
		goto h
	}
	if f == 0 {
		goto h
	}
	if z == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+364))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = aT
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G <= aT {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 1 {
		goto D
	}
	aW = g
E:
	ao = *(*int32)(unsafe.Add(a, uint32(aU+aW<<4)+4))
	if ao == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bW
p:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	bX = Fn20055(m, c, f, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 14147
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 14148
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b - -64
	aY = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	aZ = Fn20853(m, aY, v, c, k, base.I32_wrap_i64(j))
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aZ != 0 {
		h = aZ
		goto i
	}
	br = *(*int64)(unsafe.Add(a, uint32(c)+32))
	I = base.I32_wrap_i64(br) & 67108864
	e = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if e != 0 {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if av != 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+340))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto d
	}
	Y = 0
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Y+X))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Y+f))))
	if ay == bd {
		goto I
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[142]))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[142]))))
	if cz != cA {
		goto d
	}
J:
	Y = Y + 1
	goto H
t:
	if aJ&1 != 0 {
		v = 0
		goto l
	}
	bw = Fn19870(m, u, 1)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		v = bw
		goto l
	}
a:
	return
u:
	if aL&1 != 0 {
		k = g
		goto m
	}
	bA = Fn19870(m, w, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	k = bA
	goto m
v:
	if aO&1 != 0 {
		f = 0
		goto n
	}
	bE = Fn19870(m, x, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = bE
	goto n
w:
	if aQ&1 != 0 {
		z = g
		goto o
	}
	bI = Fn19870(m, y, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	z = bI
	goto o
B:
	dj = *(*int64)(unsafe.Add(a, uint32(i)))
	j = dj
	goto c
C:
	aI = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(aI, float64(-9.223372036854775e+18)) != 0 {
		goto K
	}
	if base.F64_gt(aI, float64(9.223372036854775e+18)) != 0 {
		goto L
	}
	j = base.I64_trunc_sat_f64_s(aI)
	goto c
K:
	j = int64(-9223372036854775807 - 1)
	goto c
L:
	j = 9223372036854775807
	goto c
h:
	m.G0 = b + 368
	return
D:
	H = aU + 20
	aV = g
M:
	al = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if al != 0 {
		goto N
	}
O:
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am != 0 {
		goto P
	}
Q:
	an = aV + 2
	if G&2147483646 != an {
		H = H + 32
		aV = an
		goto M
	}
	if G&1 == 0 {
		goto p
	}
	aW = an
	goto E
N:
	bR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bS
	goto O
P:
	bT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bU
	goto Q
i:
	switch h {
	case 0:
		goto j
	case 1:
		goto R
	default:
	}
S:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+16)))
	if cY&1 == 0 {
		goto j
	}
	switch h - 100 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	if h == 516 {
		t = 9086583
		goto e
	}
	bn = 8589549
	aG = h & 255
	if 28 < uint32(aG) {
		t = bn
		goto e
	}
	if int32(1)<<(uint(aG)%32)&21037060 != 0 {
		t = bn
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[143])))
	t = cZ
e:
	Fn19995(m, l0, t, -1, 1, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
j:
	Fn20860(m, b+84)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = bQ
	goto h
b:
	cP = Fn20858(m, l0, b - -64, k, z, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	h = cP
	goto i
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if a0 == 2 {
		goto Y
	}
	if br&67125248 == 67108864 {
		goto k
	}
	if a0 == 1 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if a3 == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ap = a3
	l = b6
	n = b7
Z:
	J = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if J == 0 {
		C = l
		D = n
		goto f
	}
	K = 0
aa:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+J))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(K+f))))
	if aq == a4 {
		goto ab
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[142]))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[142]))))
	if cb != cc {
		C = l
		D = n
		goto f
	}
ac:
	K = K + 1
	goto aa
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		h = ba
		goto i
	}
	goto b
Y:
	if I != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aj
	bZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bZ & -2097153
	a2 = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn20516(m, a2, b0, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b2 != 0 {
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = Fn20504(m, b+36, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
k:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as == 0 {
		goto b
	}
	O = 0
ae:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O+f))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+as))))
	if at == a8 {
		goto af
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[142]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[142]))))
	if ci != cj {
		goto b
	}
ag:
	O = O + 1
	goto ae
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a7 != 0 {
		ap = a7
		l = C
		n = D
		goto Z
	}
	goto k
ab:
	if aq != 0 {
		goto ac
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if L == 0 {
		C = l
		D = n
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if J != b8 {
		goto ah
	}
	B = L
	a5 = b + 364
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	a6 = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	C = B
	D = a6
	goto f
ah:
	ar = L
aj:
	N = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if N == 0 {
		C = l
		D = n
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b9 != J {
		ar = N
		goto aj
	}
	B = N
	a5 = ar + 12
	goto ai
x:
	cl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	cn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn + 1
	goto b
ak:
	au = Q
al:
	R = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if R == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if ck != P {
		au = R
		goto al
	}
	S = R
	a9 = au + 12
	goto x
af:
	if at != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if I == 0 {
		goto am
	}
	P = as
an:
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if Q == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ch != P {
		goto ak
	}
	S = Q
	a9 = b + 364
	goto x
am:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ce = Fn20521(m, b+36, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	P = cg
	goto an
G:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if T == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw == co {
		goto ao
	}
	ax = T
ap:
	U = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if U == 0 {
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if cp != aw {
		ax = U
		goto ap
	}
	V = U
	bb = ax + 12
aq:
	cq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs + 1
q:
	if I != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(av)+36))
	if bc == 0 {
		goto b
	}
	ct = Fn20461(m, b+36, bc)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
ao:
	V = T
	bb = b + 364
	goto aq
d:
	if I != 0 {
		goto b
	}
	bf = Fn20856(m, b+84)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if bf != 0 {
		h = bf
		goto i
	}
	Fn20857(m, b+36, W)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)+28))
	if bg == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = cH
	ad = cI
	aA = bg
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if ae == 0 {
		aE = ac
		aF = ad
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bh <= 0 {
		aE = ac
		aF = ad
		goto r
	}
	aB = 0
	E = bh
	o = ac
	p = ad
as:
	af = *(*int32)(unsafe.Add(a, uint32(ae+8+aB*48)))
	if af == 0 {
		q = E
		r = o
		s = p
		goto g
	}
	ag = 0
at:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ag+af))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ag+f))))
	if aC == bi {
		goto au
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[142]))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[142]))))
	if cN != cO {
		q = E
		r = o
		s = p
		goto g
	}
av:
	ag = ag + 1
	goto at
y:
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(be))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE + 1
	goto d
aw:
	az = Z
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aa == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cB != X {
		az = aa
		goto ax
	}
	ab = aa
	be = az + 12
	goto y
I:
	if ay != 0 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+60))
	cx = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if cw != cx {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if Z == 0 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cy != X {
		goto aw
	}
	ab = Z
	be = b + 364
	goto y
r:
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+36))
	if bm != 0 {
		ac = aE
		ad = aF
		aA = bm
		goto ar
	}
	goto b
ay:
	aE = r
	aF = s
	goto r
g:
	bl = aB + 1
	if bl < q {
		aB = bl
		E = q
		o = r
		p = s
		goto as
	}
	goto ay
au:
	if aC != 0 {
		goto av
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ah == 0 {
		q = E
		r = o
		s = p
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if af != cJ {
		goto az
	}
	F = ah
	bj = b + 364
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cL
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	bk = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = cM
	r = F
	s = bk
	goto g
az:
	aD = ah
aB:
	ai = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ai == 0 {
		q = E
		r = o
		s = p
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cK != af {
		aD = ai
		goto aB
	}
	F = ai
	bj = aD + 12
	goto aA
R:
	dl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if dl&268435457 != 1 {
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn20006(m, l0, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto j
T:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn20859(m, l0, 9355702, cU, cV, b+84)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto j
V:
	t = 8838729
	goto e
U:
	t = 8838418
	goto e
W:
	d = bo
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(c2) <= uint32(d) {
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(c3) <= uint32(d) {
		goto aD
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(d) < uint32(c5) {
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = d
s:
	if bp != 0 {
		d = bp
		goto aC
	}
	goto X
z:
	c9 = *(*int32)(unsafe.Add(a, _consts[144]))
	if c9 != 0 {
		goto aE
	}
aF:
	dh = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[dh].(func(*base.Module, int32))(m, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto s
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if c7 == 0 {
		goto z
	}
	Fn19856(m, c, d)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto s
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
	goto s
aE:
	da = *(*int32)(unsafe.Add(a, _consts[146]))
	db = m.T0[da].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = 25702016
	de = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = de - db
	df = 25702052
	dg = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = dg - 1
	goto aF
}
func Fn21004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c4, b, af, i, aB, bm, ag, c5, c6, c7, ah, c8, c9, da, D int32
	var bn, db, o, N, dc, E, ai, y, O, bo, dd, bp, bq, de, df, br int32
	var bs, dg, dh, bt, di, bu, aC, d, bv, dj, dk, dl, P, Q, aD, aj int32
	var dm, aE, aF, dn, do, bw, bx, F, aG, ak, by, dp, bz, bA, dq, dr int32
	var ds, bB, al, bC, bD, aH, aI, bE, dt, aJ, bF, aK, t, du, dv, dw int32
	var dx, dy, dz, dA, dB, bG, aL, am, an, ao, G, R, aM, S, ap, bH int32
	var dC, T, bI, dD, dE, bJ, dF, bK, bL, dG, dH, dI, dJ, dK, H, l int32
	var bM, bN, dL, dM, bO, dN, aN, aq, e, dO, dP, dQ, U, V, aO, ar int32
	var dR, aP, aQ, dS, dT, bP, bQ, I, aR, as, bR, dU, bS, bT, dV, dW int32
	var dX, bU, at, bV, bW, aS, aT, bX, dY, aU, bY, aV, u, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, bZ, aW, b0, b1, b2, aX, b3, au, d7, d8, d9 int32
	var b4, b5, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, f, el, em int32
	var en, av, eo, ep, aY, aw, eq, aZ, er, a0, a1, a2, a3, b6, b7, es int32
	var b8, b9, et, W, ca, eu, cb, cc, cd, ev, ew, ex, ce, ey, cf, ez int32
	var eA, eB, J, eC, cg, X, a4, a5, a6, a7, ch, eD, eE, ci, cj, eF int32
	var eG, ck, eH, eI, cl, eJ, cm, eK, cn, co, v, cp, eL, cq, cr, eM int32
	var K, cs, eN, ct, cu, cv, eO, eP, eQ, cw, eR, eS, eT, eU, cx, eV int32
	var cy, eW, eX, eY, eZ, e0, a8, a9, e1, e2, e3, e4, cz, ba, cA, bb int32
	var w, n, bc, x, cB, e5, bd, cC, e6, e7, ax, e8, be, cD, e9, fa int32
	var cE, fb, cF, bf, z, L, A, cG, ay, cH, az, cI, p, q, bg, r int32
	var cJ, fc, Y, cK, fd, fe, ff, cL, cM, cN, cO, fg, fh, cP, cQ, cR int32
	var bh, aA, fi, bi, cS, fj, fk, cT, fl, cU, bj, B, Z, aa, C, cV int32
	var j, k, cW, fm, g int32
	var cX, cY, cZ, fn, fo, fp, c, ab, bk, c0, c1, fq, ac, s, bl, c2 int64
	var fr, fs, ad, c3, ft, ae int64
	_, _ = ef, eh
	h = 0
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bm == 3 {
		goto x
	}
	if l2 == aB {
		goto y
	}
	if aB+1 == l2 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+16)))
	cl = 1025
	if eI&cl == cl {
		g = h
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if eJ == 1 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = af + 8
	cm = Fn21006(m, l0, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if cm != 0 {
		a8 = cm
		goto k
	}
	cn = l2 + 1
	co = 23766712
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		K = co
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)+120))
	if cp == 0 {
		goto m
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(v)+144)))
	if uint32(eL) <= uint32(cn) {
		goto m
	}
	K = cp + cn*40
l:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	if cs&8192 != 0 {
		goto A
	}
B:
	if v != 0 {
		goto C
	}
D:
	eR = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if eR == 0 {
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if eS != 2 {
		goto h
	}
	eT = Fn20990(m, i, K)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT == 0 {
		goto h
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cx
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cy = Fn21007(m, i, eV, l2, b+28, b+24)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if cy == 0 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(i)+100)) = 0
	a8 = cy
k:
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = 0
	g = a8
b:
	m.G0 = b + 32
	return g
x:
	if l2 != aB {
		g = h
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if c5&144 == 0 {
		c7 = 4
		*(*uint16)(unsafe.Add(a, uint32(ag)+16)) = uint16(c7)
		*(*int64)(unsafe.Add(a, uint32(ag))) = cX
		g = h
		goto b
	}
	Fn19920(m, ag, cX)
	a = m.M
	c6 = m.ExcPending
	if c6 == 0 {
		g = h
		goto b
	}
a:
	return 0
y:
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if c8&144 == 0 {
		da = 4
		*(*uint16)(unsafe.Add(a, uint32(ah)+16)) = uint16(da)
		*(*int64)(unsafe.Add(a, uint32(ah))) = cY
		g = h
		goto b
	}
	Fn19920(m, ah, cY)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	g = h
	goto b
c:
	cW = 0
	Fn19995(m, l1, k, j, cW, 14029)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	g = cW
	goto b
n:
	if cI == 0 {
		j = ay
		k = az
		goto c
	}
	if o <= 0 {
		j = ay
		k = az
		goto c
	}
	p = ay
	q = cH
	bg = 0
	r = az
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fc = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(fc+bg<<2)))
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	fd = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if fd != 0 {
		goto H
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(cK)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	ft = *(*int64)(unsafe.Add(a, uint32(fe)+24))
	if c3 != ft {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ff <= 0 {
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if cL != 0 {
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	cQ = cP + 12
	cR = cP + 8
	bh = 0
L:
	aA = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aA == 0 {
		B = p
		Z = q
		aa = bh
		C = r
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cR)))
	bi = p + aA
	if uint32(bi) <= uint32(q) {
		goto M
	}
	if q != 0 {
		goto N
	}
	cS = 64
O:
	ae = base.I64_extend_i32_s(cS)
P:
	if uint64(ae) < uint64(base.I64_extend_i32_u(bi)) {
		ae = ae << 1
		goto P
	}
	fj = Fn19861(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj != 0 {
		j = p
		k = r
		goto c
	}
	cT = Fn19865(m, r, ae)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if cT == 0 {
		j = p
		k = r
		goto c
	}
	cU = base.I32_wrap_i64(ae)
	bj = cT
Q:
	if aA != 0 {
		goto R
	}
S:
	B = bi
	Z = cU
	aa = bh
	C = bj
e:
	if aa != 0 {
		j = B
		k = C
		goto c
	}
	cV = bg + 1
	if cV < o {
		p = B
		q = Z
		bg = cV
		r = C
		goto G
	}
	j = B
	k = C
	goto c
o:
	if o <= 0 {
		j = ba
		k = bb
		goto c
	}
	w = ba
	n = cA
	bc = 0
	x = bb
T:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e5 = *(*int32)(unsafe.Add(a, uint32(cB)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(e5+bc<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bd)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if e6 != 0 {
		z = w
		L = n
		A = x
		goto d
	}
	fr = *(*int64)(unsafe.Add(a, uint32(cC)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	fs = *(*int64)(unsafe.Add(a, uint32(e7)+24))
	if fr != fs {
		z = w
		L = n
		A = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if ax == 0 {
		z = w
		L = n
		A = x
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	be = w + ax
	if uint32(n) < uint32(be) {
		goto U
	}
	cF = n
	bf = x
V:
	if ax != 0 {
		goto W
	}
X:
	z = be
	L = cF
	A = bf
d:
	cG = bc + 1
	if cG != o {
		w = z
		n = L
		bc = cG
		x = A
		goto T
	}
	j = z
	k = A
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = a9
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e3 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	m.T0[e3].(func(*base.Module, int32, int32, int32, int32, int32))(m, 23787220, l0, l1, e1, e2)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cz
	g = cz
	goto b
z:
	switch bm - 1 {
	case 0, 3:
	case 1:
		goto Y
	default:
		g = h
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b2 != 0 {
		a9 = b2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if b3 != 0 {
		goto Z
	}
aa:
	eC = *(*int32)(unsafe.Add(a, uint32(af)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(eC)+40))
	if cg != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	eF = Fn19881(m, 8572232, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = eF
	ck = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	g = ck
	goto b
Y:
	D = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bn != 0 {
		goto ae
	}
	o = D
af:
	N = 0
	dc = *(*int32)(unsafe.Add(a, uint32(i)+68))
	switch dc {
	case 0:
		goto ag
	default:
		j = N
		k = D
		goto c
	case 2:
		goto ah
	}
ae:
	db = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	o = db
	goto af
ai:
	G = N
	R = 0
	aM = h
	S = D
aj:
	ap = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	T = *(*int32)(unsafe.Add(a, uint32(dC+aM<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	dD = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if dD != 0 {
		H = ap
		l = 0
		goto f
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(bI)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	fq = *(*int64)(unsafe.Add(a, uint32(dE)+24))
	if c1 != fq {
		H = ap
		l = 0
		goto f
	}
	bJ = 0
	dF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dF <= bJ {
		H = ap
		l = bJ
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if bK != 0 {
		goto ak
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	H = ap
	l = dK
f:
	bM = G + 9
	if uint32(R) < uint32(bM) {
		goto al
	}
	aN = R
	aq = S
am:
	e = G + aq
	if uint32(l) <= 127 {
		goto an
	}
	if uint32(l) <= 16383 {
		goto ao
	}
	s = base.I64_extend_i32_s(l)
	if uint64(s) <= 72057594037927935 {
		goto ap
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(s)
	aV = base.I32_wrap_i64(s)
	u = 128
	dZ = int32(uint32(aV)>>8) | u
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(dZ)
	d0 = int32(uint32(aV)>>15) | u
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(d0)
	d1 = int32(uint32(aV)>>22) | u
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(d1)
	d2 = base.I32_wrap_i64(int64(uint64(s)>>29)) | u
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(d2)
	d3 = base.I32_wrap_i64(int64(uint64(s)>>36)) | u
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(d3)
	d4 = base.I32_wrap_i64(int64(uint64(s)>>43)) | u
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(d4)
	d5 = base.I32_wrap_i64(int64(uint64(s)>>50)) | u
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(d5)
	d6 = base.I32_wrap_i64(int64(uint64(s)>>57)) | u
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d6)
	bZ = 9
aq:
	aW = bZ
q:
	b0 = aW + G
	b1 = aM + 1
	if base.B2i32(b1 < o-1)&H != 0 {
		G = b0
		R = aN
		aM = b1
		S = aq
		goto aj
	}
	ay = b0
	cH = aN
	az = aq
	cI = H
	goto n
ag:
	if o < 2 {
		ba = N
		cA = h
		bb = D
		goto o
	}
	E = N
	ai = 0
	y = h
	O = D
ar:
	cZ = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(dd+ai<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	de = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if de != 0 {
		c = cZ
		goto r
	}
	fn = *(*int64)(unsafe.Add(a, uint32(bq)+24))
	df = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	fo = *(*int64)(unsafe.Add(a, uint32(df)+24))
	if fn != fo {
		c = cZ
		goto r
	}
	fp = int64(*(*int32)(unsafe.Add(a, uint32(bp)+8)))
	c = fp
r:
	br = E + 9
	if uint32(y) < uint32(br) {
		goto as
	}
	bu = y
	aC = O
at:
	d = E + aC
	if uint64(c) <= 127 {
		goto au
	}
	if uint64(c) <= 16383 {
		goto av
	}
	if uint64(c) <= 72057594037927935 {
		goto aw
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(c)
	aK = base.I32_wrap_i64(c)
	t = 128
	du = int32(uint32(aK)>>8) | t
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(du)
	dv = int32(uint32(aK)>>15) | t
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(dv)
	dw = int32(uint32(aK)>>22) | t
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(dw)
	dx = base.I32_wrap_i64(int64(uint64(c)>>29)) | t
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dx)
	dy = base.I32_wrap_i64(int64(uint64(c)>>36)) | t
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(dy)
	dz = base.I32_wrap_i64(int64(uint64(c)>>43)) | t
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(dz)
	dA = base.I32_wrap_i64(int64(uint64(c)>>50)) | t
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(dA)
	dB = base.I32_wrap_i64(int64(uint64(c)>>57)) | t
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dB)
	bG = 9
ax:
	aL = bG
s:
	am = aL + E
	an = bu
	ao = aC
t:
	if ai != o-2 {
		E = am
		ai = ai + 1
		y = an
		O = ao
		goto ar
	}
	ba = am
	cA = an
	bb = ao
	goto o
ah:
	if 2 <= o {
		goto ai
	}
	ay = N
	cH = 0
	az = D
	cI = 1
	goto n
as:
	if y != 0 {
		goto ay
	}
	bs = 64
az:
	ab = base.I64_extend_i32_s(bs)
aA:
	if uint64(ab) < uint64(base.I64_extend_i32_u(br)) {
		ab = ab << 1
		goto aA
	}
	dg = Fn19861(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		am = E
		an = y
		ao = O
		goto t
	}
	bt = Fn19865(m, O, ab)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if bt == 0 {
		am = E
		an = y
		ao = O
		goto t
	}
	bu = base.I32_wrap_i64(ab)
	aC = bt
	goto at
ay:
	bs = y
	goto az
au:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	aL = 1
	goto s
av:
	bv = base.I32_wrap_i64(c)
	dj = bv & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(dj)
	dk = int32(uint32(bv)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dk)
	aL = 2
	goto s
aw:
	dl = m.G0
	P = dl - 16
	bk = c
	Q = 1
	aD = P + 3
	aj = 0
aB:
	dm = base.I32_wrap_i64(bk) | 128
	*(*uint8)(unsafe.Add(a, uint32(aj+(P+6)))) = uint8(dm)
	aE = 1
	aF = aj + aE
	c0 = int64(uint64(bk) >> 7)
	if c0 != 0 {
		bk = c0
		Q = Q + aE
		aD = aD + aE
		aj = aF
		goto aB
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	do = dn & 127
	*(*uint8)(unsafe.Add(a, uint32(P)+6)) = uint8(do)
	bw = Q & 3
	bx = 0
	if 4 <= uint32(Q) {
		goto aC
	}
	bC = aj
	bD = bx
aD:
	aH = d + bD
	aI = P + 6 + bC
	bE = bw
aE:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dt)
	aJ = 1
	bF = bE - aJ
	if bF != 0 {
		aH = aH + aJ
		aI = aI - aJ
		bE = bF
		goto aE
	}
aF:
	bG = aF
	goto ax
aC:
	F = aD
	aG = bx
aG:
	ak = d + aG
	by = 3
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(F+by))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(dp)
	bz = 1
	bA = 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(F+bA))))
	*(*uint8)(unsafe.Add(a, uint32(ak+bz))) = uint8(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(F+bz))))
	*(*uint8)(unsafe.Add(a, uint32(ak+bA))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ak+by))) = uint8(ds)
	bB = 4
	al = aG + bB
	if Q&-4 != al {
		F = F - bB
		aG = al
		goto aG
	}
	if bw == 0 {
		goto aF
	}
	bC = al ^ -1 + aF
	bD = al
	goto aD
ak:
	bL = 24
	dG = Fn21005(m, T+20, c1, bK+bL, b+28, b+bL)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = base.B2i32(dG == 0)
	l = dI
	goto f
al:
	if R != 0 {
		goto aH
	}
	bN = 64
aI:
	ac = base.I64_extend_i32_s(bN)
aJ:
	if uint64(ac) < uint64(base.I64_extend_i32_u(bM)) {
		ac = ac << 1
		goto aJ
	}
	dL = Fn19861(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		j = G
		k = S
		goto c
	}
	bO = Fn19865(m, S, ac)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if bO == 0 {
		j = G
		k = S
		goto c
	}
	aN = base.I32_wrap_i64(ac)
	aq = bO
	goto am
aH:
	bN = R
	goto aI
an:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(l)
	aW = 1
	goto q
ao:
	dO = l & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(dO)
	dP = int32(uint32(l)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dP)
	aW = 2
	goto q
ap:
	dQ = m.G0
	U = dQ - 16
	bl = s
	V = 1
	aO = U + 3
	ar = 0
aK:
	dR = base.I32_wrap_i64(bl) | 128
	*(*uint8)(unsafe.Add(a, uint32(ar+(U+6)))) = uint8(dR)
	aP = 1
	aQ = ar + aP
	c2 = int64(uint64(bl) >> 7)
	if c2 != 0 {
		bl = c2
		V = V + aP
		aO = aO + aP
		ar = aQ
		goto aK
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	dT = dS & 127
	*(*uint8)(unsafe.Add(a, uint32(U)+6)) = uint8(dT)
	bP = V & 3
	bQ = 0
	if 4 <= uint32(V) {
		goto aL
	}
	bV = ar
	bW = bQ
aM:
	aS = e + bW
	aT = U + 6 + bV
	bX = bP
aN:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dY)
	aU = 1
	bY = bX - aU
	if bY != 0 {
		aS = aS + aU
		aT = aT - aU
		bX = bY
		goto aN
	}
aO:
	bZ = aQ
	goto aq
aL:
	I = aO
	aR = bQ
aP:
	as = e + aR
	bR = 3
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(I+bR))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dU)
	bS = 1
	bT = 2
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(I+bT))))
	*(*uint8)(unsafe.Add(a, uint32(as+bS))) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(I+bS))))
	*(*uint8)(unsafe.Add(a, uint32(as+bT))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(as+bR))) = uint8(dX)
	bU = 4
	at = aR + bU
	if V&-4 != at {
		I = I - bU
		aR = at
		goto aP
	}
	if bP == 0 {
		goto aO
	}
	bV = at ^ -1 + aQ
	bW = at
	goto aM
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	au = Fn20993(m, b+28, 8568990, b+16)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if au == 0 {
		goto aQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = 0
	b5 = Fn19904(m, d9, au, -1, 129, b4, b+24, b4)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, _consts[144]))
	if eb != 0 {
		goto aR
	}
aS:
	ej = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[ej].(func(*base.Module, int32))(m, au)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if b5 != 0 {
		J = b5
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	el = Fn19905(m, f)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 100 {
		goto aT
	}
	eA = Fn19911(m, f)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	J = eA
g:
	if J != 0 {
		ck = J
		goto ad
	}
	goto aa
aQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = d8
	goto g
aR:
	ec = *(*int32)(unsafe.Add(a, _consts[146]))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = 25702016
	eg = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = eg - ed
	eh = 25702052
	ei = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = ei - 1
	goto aS
aT:
	if f != 0 {
		goto aU
	}
	av = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = av
	eo = Fn19861(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto aW
	}
aX:
	if av == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = f
	J = 7
	goto g
aU:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	av = en
	goto aV
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aZ
	er = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 0 < er {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = f
	J = 0
	goto g
a1:
	if aY == 0 {
		aZ = aw
		goto i
	}
	base.MemoryFill(m, aw, int32(0), aY)
	aZ = aw
	goto i
aW:
	aY = av << 2
	aw = Fn19863(m, base.I64_extend_i32_u(aY))
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if aw != 0 {
		goto a1
	}
	goto aX
aY:
	aZ = 0
	goto i
aZ:
	a0 = 0
	a1 = a0
	a2 = a0
	a3 = a0
a2:
	b6 = 23766712
	if f == 0 {
		W = b6
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if b7 == 0 {
		goto v
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	if uint32(es) <= uint32(a1) {
		goto v
	}
	W = a3 + b7
u:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(W)+16)))
	if ca&8192 != 0 {
		goto a3
	}
a4:
	if f != 0 {
		goto a5
	}
a6:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(ey+a2))) = W
	cf = a1 + 1
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if cf < ez {
		a1 = cf
		a2 = a2 + 4
		a3 = a3 + 40
		goto a2
	}
	goto a0
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = 25
	*(*int32)(unsafe.Add(a, uint32(b8)+64)) = b9
	Fn19925(m, b8, b9)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	W = b6
	goto u
a3:
	eu = ca&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(eu)
	goto a4
a5:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cc == 0 {
		goto a7
	}
a8:
	ew = Fn19916(m, cb, cc)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ce = ew
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ce
	goto a6
a7:
	cd = 0
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if ev == cd {
		ce = cd
		goto a9
	}
	goto a8
ab:
	X = cg
ba:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aX == 0 {
		goto bb
	}
	if a4 == 0 {
		goto j
	}
	a5 = a4
	a6 = aX
bc:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a7 == ch {
		goto bd
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[142]))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[142]))))
	if eD != eE {
		goto j
	}
be:
	ci = 1
	a5 = a5 + ci
	a6 = a6 + ci
	goto bc
j:
	cj = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if cj != 0 {
		X = cj
		goto ba
	}
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = X
	a9 = X
	goto p
bb:
	if a4 == 0 {
		goto w
	}
	goto j
bd:
	if a7 != 0 {
		goto be
	}
	goto w
m:
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	cr = 25
	*(*int32)(unsafe.Add(a, uint32(cq)+64)) = cr
	Fn19925(m, cq, cr)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	K = co
	goto l
A:
	eN = cs&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(eN)
	goto B
C:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if cu == 0 {
		goto bf
	}
bg:
	eP = Fn19916(m, ct, cu)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cw = eP
bh:
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = cw
	goto D
bf:
	cv = 0
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if eO == cv {
		cw = cv
		goto bh
	}
	goto bg
h:
	Fn20006(m, l1, K)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	a8 = 0
	goto k
E:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn19995(m, l1, eX, eY, 1, -1)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto F
U:
	if n != 0 {
		goto bi
	}
	cD = 64
bj:
	ad = base.I64_extend_i32_s(cD)
bk:
	if uint64(ad) < uint64(base.I64_extend_i32_u(be)) {
		ad = ad << 1
		goto bk
	}
	e9 = Fn19861(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		z = w
		L = n
		A = x
		goto d
	}
	cE = Fn19865(m, x, ad)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if cE == 0 {
		z = w
		L = n
		A = x
		goto d
	}
	cF = base.I32_wrap_i64(ad)
	bf = cE
	goto V
bi:
	cD = n
	goto bj
W:
	base.MemoryCopy(m, w+bf, e8, ax)
	goto X
H:
	B = p
	Z = q
	aa = 0
	C = r
	goto e
I:
	B = p
	Z = q
	aa = 0
	C = r
	goto e
J:
	B = p
	Z = q
	aa = 0
	C = r
	goto e
K:
	cM = 24
	cN = b + cM
	cO = b + 28
	fg = Fn21005(m, Y+20, c3, cL+cM, cO, cN)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cQ = cN
	cR = cO
	bh = fg
	goto L
M:
	cU = q
	bj = r
	goto Q
N:
	cS = q
	goto O
R:
	base.MemoryCopy(m, p+bj, fi, aA)
	goto S
}
func Fn21158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, d, e, a3, ad, a4, a5, ae, a6, a7, L, b, a8, t, a9, n int32
	var af, N, ba, bb, g, u, bc, bd, be, bf, ag, bg, bh, bi, v, bj int32
	var bk, bl, bm, bn, O, bo, bp, bq, P, br, bs, ah, bt, c, bu, bv int32
	var bw, bx, ai, by, bz, bA, w, bB, bC, bD, bE, bF, Q, bG, bH, bI int32
	var R, bJ, bK, aj, bL, x, bM, bN, bO, bP, ak, bQ, bR, bS, y, bT int32
	var bU, bV, bW, bX, S, bY, bZ, b0, T, b1, b2, al, b3, f, b4, b5 int32
	var b6, b7, am, b8, b9, ca, z, cb, cc, cd, ce, cf, U, cg, ch, ci int32
	var V, cj, ck, an, cl, cm, k, ao, cn, co, cp, W, cq, ap, cr, o int32
	var cs, ct, A, cu, cv, cw, aq, ar, as, cx, cy, cz, cA, B, cB, at int32
	var C, cC, cD, D, cE, au, av, aw, E, cF, cG, F, cH, ax, ay, az int32
	var p, G, cI, cJ, aA, aB, cK, cL, h, cM, aC, X, H, cN, I, q int32
	var Y, cO, J, aD, cP, cQ, cR, aE, aF, i, cS, cT, Z, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, aG, dg, dh, aa, di, aH, aI, dj, j, dk, l, dl, dm int32
	var dn, ab, aJ, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, K int32
	var dz, aK, aL, aM, aN, aO, ac, aP, aQ, aR, aS, aT, aU, aV, aW, r int64
	var aX, aY, aZ, a0, a1, s, dA int64
	_, _, _, _, _, _, _, _, _, _ = bp, bH, bZ, ch, cY, c0, c8, da, dt, dv
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = Fn20986(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ad != 0 {
		K = ad
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	ae = 7
	a6 = Fn19861(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		K = ae
		goto f
	}
	L = a5<<2 + 120
	b = Fn19863(m, base.I64_extend_i32_u(L))
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if b == 0 {
		K = ae
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if L != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	dz = *(*int64)(unsafe.Add(a, uint32(t)+32))
	aK = dz + 1
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	N = 25
	if l1 < af {
		j = N
		goto b
	}
	if n == 0 {
		j = N
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ba <= l1 {
		j = N
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	g = *(*int32)(unsafe.Add(a, uint32(bb+l1<<2)))
	u = 7
	bc = Fn19861(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		j = u
		goto b
	}
	be = *(*int32)(unsafe.Add(a, _consts[144]))
	if be != 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, _consts[149]))
	ah = m.T0[bs].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ah == 0 {
		j = u
		goto b
	}
	c = ah
s:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	bu = Fn19861(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, _consts[144]))
	if bw != 0 {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[149]))
	aj = m.T0[bK].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aj != 0 {
		x = aj
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	i = 7
c:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn21000(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z != 0 {
		goto y
	}
z:
	c4 = *(*int32)(unsafe.Add(a, _consts[144]))
	if c4 != 0 {
		goto A
	}
B:
	dc = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[dc].(func(*base.Module, int32))(m, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn21058(m, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if i != 0 {
		l = i
		goto d
	}
C:
	aG = Fn20995(m, e, b, 0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if aG != 0 {
		l = aG
		goto d
	}
D:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if dh&1 != 0 {
		goto E
	}
	aa = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, 23787220, b, l2)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if aa != 0 {
		goto F
	}
	aI = Fn20999(m, b)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if aI == 0 {
		goto D
	}
	l = aI
d:
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20988(m, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	ab = dn + 52
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aJ != b {
		ab = aJ + 4
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = do
	dp = *(*int32)(unsafe.Add(a, _consts[144]))
	if dp != 0 {
		goto H
	}
I:
	dx = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[dx].(func(*base.Module, int32))(m, b)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	K = l
f:
	m.G0 = d + 16
	return K
a:
	return 0
u:
	base.MemoryFill(m, b, int32(0), L)
	goto v
b:
	Fn21058(m, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = j
	goto d
w:
	bf = *(*int32)(unsafe.Add(a, _consts[150]))
	ag = m.T0[bf].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(bh) <= 23 {
		goto J
	}
K:
	aL = *(*int64)(unsafe.Add(a, _consts[152]))
	if aL <= 0 {
		goto i
	}
	aM = base.I64_extend_i32_s(ag)
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[147])))
	if aL-aM <= aN {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 0
i:
	bi = *(*int32)(unsafe.Add(a, _consts[149]))
	v = m.T0[bi].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if v == 0 {
		j = u
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[146]))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[147]))
	O = bl + bn
	*(*int32)(unsafe.Add(a, _consts[147])) = O
	bo = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(bo) < uint32(O) {
		goto M
	}
N:
	bp = 25702052
	bq = *(*int32)(unsafe.Add(a, _consts[148]))
	P = bq + 1
	*(*int32)(unsafe.Add(a, _consts[148])) = P
	br = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(P) <= uint32(br) {
		c = v
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = P
	c = v
	goto s
J:
	*(*int32)(unsafe.Add(a, _consts[151])) = 24
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[153])) = 1
	aO = *(*int64)(unsafe.Add(a, _consts[156]))
	if aO == 0 {
		goto i
	}
	if aN < aO-aM {
		goto i
	}
	j = u
	goto b
M:
	*(*int32)(unsafe.Add(a, _consts[154])) = O
	goto N
h:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	bM = Fn19861(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, _consts[144]))
	if bO != 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[149]))
	al = m.T0[b2].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if al != 0 {
		f = al
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	i = 7
	goto c
x:
	bx = *(*int32)(unsafe.Add(a, _consts[150]))
	ai = m.T0[bx].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(bz) <= 3 {
		goto P
	}
Q:
	aP = *(*int64)(unsafe.Add(a, _consts[152]))
	if aP <= 0 {
		goto l
	}
	aQ = base.I64_extend_i32_s(ai)
	aR = int64(*(*uint32)(unsafe.Add(a, _consts[147])))
	if aP-aQ <= aR {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 0
l:
	bA = *(*int32)(unsafe.Add(a, _consts[149]))
	w = m.T0[bA].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, _consts[146]))
	bD = m.T0[bC].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[147]))
	Q = bD + bF
	*(*int32)(unsafe.Add(a, _consts[147])) = Q
	bG = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(bG) < uint32(Q) {
		goto S
	}
T:
	bH = 25702052
	bI = *(*int32)(unsafe.Add(a, _consts[148]))
	R = bI + 1
	*(*int32)(unsafe.Add(a, _consts[148])) = R
	bJ = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(R) <= uint32(bJ) {
		x = w
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = R
	x = w
	goto h
P:
	*(*int32)(unsafe.Add(a, _consts[151])) = 4
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[153])) = 1
	aS = *(*int64)(unsafe.Add(a, _consts[156]))
	if aS == 0 {
		goto l
	}
	if aR < aS-aQ {
		goto l
	}
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[154])) = Q
	goto T
k:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	b4 = Fn19861(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[144]))
	if b6 != 0 {
		goto U
	}
	ck = *(*int32)(unsafe.Add(a, _consts[149]))
	an = m.T0[ck].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if an != 0 {
		k = an
		goto n
	}
m:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cm)+32)) = 0
	i = 7
	goto c
O:
	bP = *(*int32)(unsafe.Add(a, _consts[150]))
	ak = m.T0[bP].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(bR) <= 43 {
		goto V
	}
W:
	aT = *(*int64)(unsafe.Add(a, _consts[152]))
	if aT <= 0 {
		goto o
	}
	aU = base.I64_extend_i32_s(ak)
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[147])))
	if aT-aU <= aV {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 0
o:
	bS = *(*int32)(unsafe.Add(a, _consts[149]))
	y = m.T0[bS].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, _consts[146]))
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, _consts[147]))
	S = bV + bX
	*(*int32)(unsafe.Add(a, _consts[147])) = S
	bY = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(bY) < uint32(S) {
		goto Y
	}
Z:
	bZ = 25702052
	b0 = *(*int32)(unsafe.Add(a, _consts[148]))
	T = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[148])) = T
	b1 = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(T) <= uint32(b1) {
		f = y
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = T
	f = y
	goto k
V:
	*(*int32)(unsafe.Add(a, _consts[151])) = 44
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[153])) = 1
	aW = *(*int64)(unsafe.Add(a, _consts[156]))
	if aW == 0 {
		goto o
	}
	if aV < aW-aU {
		goto o
	}
	goto j
Y:
	*(*int32)(unsafe.Add(a, _consts[154])) = S
	goto Z
n:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ao
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(k))) = a1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cn)+32)) = k
	if g == ao {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+32))
	W = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if W == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	ap = 2
	cr = base.I32_div_s(cq+ap, ap)
	o = cr << 3
	cs = Fn19861(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto aa
	}
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+32))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = aq
	if o == aq {
		goto e
	}
	i = 7
	goto c
U:
	b7 = *(*int32)(unsafe.Add(a, _consts[150]))
	am = m.T0[b7].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(b9) <= 19 {
		goto ac
	}
ad:
	aX = *(*int64)(unsafe.Add(a, _consts[152]))
	if aX <= 0 {
		goto p
	}
	aY = base.I64_extend_i32_s(am)
	aZ = int64(*(*uint32)(unsafe.Add(a, _consts[147])))
	if aX-aY <= aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 0
p:
	ca = *(*int32)(unsafe.Add(a, _consts[149]))
	z = m.T0[ca].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, _consts[146]))
	cd = m.T0[cc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, _consts[147]))
	U = cd + cf
	*(*int32)(unsafe.Add(a, _consts[147])) = U
	cg = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(cg) < uint32(U) {
		goto af
	}
ag:
	ch = 25702052
	ci = *(*int32)(unsafe.Add(a, _consts[148]))
	V = ci + 1
	*(*int32)(unsafe.Add(a, _consts[148])) = V
	cj = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(V) <= uint32(cj) {
		k = z
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = V
	k = z
	goto n
ac:
	*(*int32)(unsafe.Add(a, _consts[151])) = 20
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[153])) = 1
	a0 = *(*int64)(unsafe.Add(a, _consts[156]))
	if a0 == 0 {
		goto p
	}
	if aZ < a0-aY {
		goto p
	}
	goto m
af:
	*(*int32)(unsafe.Add(a, _consts[154])) = U
	goto ag
e:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cz != 0 {
		goto ah
	}
	aA = 0
	aB = 7
	cK = Fn19861(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		X = aB
		H = aA
		goto t
	}
	h = Fn19863(m, 44)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if h == 0 {
		X = aB
		H = aA
		goto t
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aC
	s = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(h))) = s
	X = aC
	H = h
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = X
	q = H
ai:
	if I != 0 {
		i = I
		goto c
	}
	if q == 0 {
		i = I
		goto c
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	cO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cO))) = q
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+32))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = Y
	dA = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dA
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = q
	cP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cP != Y {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if cQ != 0 {
		goto q
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	if cR != 0 {
		goto q
	}
	aE = 4
	aF = 14165
aj:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(J))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	goto C
ak:
	ar = 0
	as = base.B2i32(o == ar)
	if as == ar {
		goto al
	}
am:
	if as == 0 {
		goto an
	}
ao:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+32))
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = A
	goto e
aa:
	A = Fn19863(m, base.I64_extend_i32_u(o))
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if A != 0 {
		goto ak
	}
	goto ab
al:
	base.MemoryFill(m, A, int32(0), o)
	goto am
an:
	base.MemoryCopy(m, A, W, o)
	goto ao
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	I = 0
	q = cN
	goto ai
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cA
	B = 0
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cB <= B {
		goto ap
	}
	at = B * 24
	C = g + 20 + at
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = Fn21075(m, d, 0, cC, cD, e, e)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	au = 0
	av = base.B2i32(D == au)
	aw = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aw == au {
		p = D
		G = av
		goto r
	}
	if D != 0 {
		p = D
		G = av
		goto r
	}
	E = aw
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = Fn21075(m, d, 1, cF, cG, e, e)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ax = 0
	ay = base.B2i32(F == ax)
	az = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if az == ax {
		p = F
		G = ay
		goto r
	}
	if F == 0 {
		E = az
		goto ar
	}
	p = F
	G = ay
r:
	if G != 0 {
		goto as
	}
at:
	if p == 0 {
		B = B + 1
		goto aq
	}
	i = p
	goto c
as:
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(cI+at)+20)) = uint16(cJ)
	goto at
q:
	aE = 9
	aF = 14164
	goto aj
y:
	cU = *(*int32)(unsafe.Add(a, _consts[144]))
	if cU != 0 {
		goto au
	}
av:
	c2 = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[c2].(func(*base.Module, int32))(m, Z)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto z
au:
	cV = *(*int32)(unsafe.Add(a, _consts[146]))
	cW = m.T0[cV].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = 25702016
	cZ = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = cZ - cW
	c0 = 25702052
	c1 = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = c1 - 1
	goto av
A:
	c5 = *(*int32)(unsafe.Add(a, _consts[146]))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = 25702016
	c9 = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = c9 - c6
	da = 25702052
	db = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = db - 1
	goto B
E:
	l = 0
	goto d
F:
	if aa != 101 {
		goto aw
	}
	aH = 0
ax:
	l = aH
	goto d
aw:
	aH = aa
	goto ax
H:
	dq = *(*int32)(unsafe.Add(a, _consts[146]))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = 25702016
	du = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = du - dr
	dv = 25702052
	dw = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = dw - 1
	goto I
}
func Fn21666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, bF, b, bG, D, bH, aA, bI, aB, bJ, bK, F, X, bL, aC, Y int32
	var bM, bN, bO, bP, Z, bQ, bR, E, G, bS, aD, aa, bT, bU, bV, d int32
	var v, bW, ab, H, bX, q, n, bY, aE, bZ, aF, ac, I, aG, J, aH int32
	var aI, K, aJ, b0, ad, ae, b1, b2, b3, aK, b4, i, b5, b6, b7, b8 int32
	var b9, ca, L, cb, aL, cc, cd, ce, cf, cg, N, aM, c, aN, af, r int32
	var O, aO, aP, k, ag, aQ, ah, aR, ch, ai, ci, o, cj, ck, l, j int32
	var cl, aj, P, cm, ak, t, cn, aS, aT, aU, p, al, co, aV, cp, cq int32
	var cr, aW, aX, w, aY, aZ, a0, a1, cs, a2, ct, x, Q, R, cu, cv int32
	var a3, cw, a4, cx, cy, S, cz, s, a5, cA, a6, am, cB, a7, f, cC int32
	var cD, cE, a8, cF, cG, cH, cI, an, T, a9, U, ba, bb, V, ao, bc int32
	var W, bd, be, bf, cJ, bg, cK, cL, cM, cN, bh, y, bi, bj, bk, bl int32
	var cO, bm, cP, cQ, bn, cR, cS, bo, cT, cU, cV, bp, z, bq, br, bs int32
	var bt, cW, cX, bu, cY, bv, cZ, e, ap, aq, c0, c1, bw, ar, as, c2 int32
	var c3, c4, bx, by, bz, at, bA, au, av, aw, c5, c6, c7, bB, c8, bC int32
	var c9, da, db, bD, ax, g, h, dc, ay, az int32
	var dd, A, de, df, dg, dh, di, dj, dk, dl, dm, dn, B, do, dp, dq int64
	var dr, ds, dt, C, du, dv, dw, bE, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL int64
	u = 0
	bF = m.G0
	b = bF - 128
	m.G0 = b
	if l0 == u {
		ay = b
		az = u
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if bG == 0 {
		ay = b
		az = u
		goto n
	}
	D = b + 92
	bH = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+24)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(D))) = b + 108
	if l2 != 0 {
		goto y
	}
	Fn21645(m, l1, b+92)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if l1 == 0 {
		goto z
	}
	Z = Fn21473(m, l1, 8522976)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if Z != 0 {
		E = Z
		G = u
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bR != 0 {
		goto o
	}
	E = Z
	G = u
g:
	if E == 0 {
		ax = b
		goto p
	}
	d = E
	v = G
q:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bW != 0 {
		goto A
	}
B:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cy != 0 {
		goto C
	}
D:
	e = b + 92
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = d + 16
	if ap == aq {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[c0].(func(*base.Module, int32))(m, ap)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	bw = aq
F:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = d + 24
	if ar == as {
		goto G
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[c2].(func(*base.Module, int32))(m, ar)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = as
	by = c4
H:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8589934592
	bz = 0
	at = by
I:
	*(*int32)(unsafe.Add(a, uint32(at))) = -1
	bA = bz + 1
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bA) < uint32(au) {
		bz = bA
		at = at + 4
		goto I
	}
	if au != 0 {
		goto J
	}
K:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = b + 108
	if av != aw {
		goto L
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = c7 << 2
	if bB != 0 {
		goto M
	}
N:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bC != 0 {
		goto O
	}
P:
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(bD)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD
Q:
	ax = b
p:
	g = ax
	h = 0
c:
	Fn21797(m, g+92)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ay = g
	az = h
n:
	m.G0 = ay + 128
	return az
o:
	aD = 3
	aa = Fn21796(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aa == 0 {
		g = b
		h = aD
		goto c
	}
	bU = Fn21471(m, l1, 8522976, aa, 14694)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		g = b
		h = aD
		goto c
	}
	d = aa
	v = base.B2i32(l1 == 0)
	goto q
z:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bS == 0 {
		ax = b
		goto p
	}
	goto o
y:
	aA = Fn21325(m, l1, l2, b+92)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aA != 0 {
		goto R
	}
	if l1 != 0 {
		goto S
	}
	F = 0
T:
	X = base.B2i32(l1 == 0)
	if F != 0 {
		E = F
		G = X
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bL == 0 {
		E = F
		G = X
		goto g
	}
	aC = 3
	Y = Fn21796(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if Y == 0 {
		g = b
		h = aC
		goto c
	}
	bN = Fn21939(m, l2, 8522976, Y, 14694)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		d = Y
		v = X
		goto q
	}
	g = b
	h = aC
	goto c
a:
	return 0
R:
	if aA == 27 {
		goto U
	}
	aB = 4
V:
	g = b
	h = aB
	goto c
U:
	aB = 3
	goto V
S:
	bJ = Fn21941(m, l2, 8522976)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	F = bJ
	goto T
A:
	ab = l0 + 256
	H = u
W:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = *(*int32)(unsafe.Add(a, uint32(bX+H<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != -1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
Y:
	b4 = *(*int32)(unsafe.Add(a, _consts[158]))
	i = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, 1, 72)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if i != 0 {
		goto Z
	}
aa:
	g = b
	h = 3
	goto c
f:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+H))))
	a3 = Fn21668(m, l0, l1, Q, q, R&255, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if a3 != 0 {
		g = b
		h = a3
		goto c
	}
	a4 = H + 1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(a4) < uint32(cx) {
		H = a4
		goto W
	}
	goto B
d:
	Q = x
	R = 0
	goto f
r:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if co&8 == 0 {
		x = p
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aV != 0 {
		goto ab
	}
	cr = *(*int32)(unsafe.Add(a, _consts[159]))
	if cr <= 0 {
		x = p
		goto d
	}
ac:
	if al != 0 {
		goto ad
	}
	aW = 8654431
ae:
	if al == 0 {
		goto af
	}
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bE = dw
ag:
	aX = 0
	if p == aX {
		goto ah
	}
	w = p
	aY = aX
ai:
	dx = *(*int64)(unsafe.Add(a, uint32(w)+32))
	dy = *(*int64)(unsafe.Add(a, uint32(w)+24))
	dz = *(*int64)(unsafe.Add(a, uint32(w)+16))
	dA = *(*int64)(unsafe.Add(a, uint32(w)+8))
	aZ = base.I32_wrap_i64(base.I64_popcnt(dx)) + (base.I32_wrap_i64(base.I64_popcnt(dy)) + (base.I32_wrap_i64(base.I64_popcnt(dz)) + (aY + base.I32_wrap_i64(base.I64_popcnt(dA)))))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a0 != 0 {
		w = a0
		aY = aZ
		goto ai
	}
	a1 = aZ
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+48))
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b+68))) = base.B2i32(cs != a2)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	Fn21455(m, l1, 9235139, b+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Q = p
	R = a2
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = l2
	aU = 0
	if v != 0 {
		Q = N
		R = aU
		goto f
	}
	p = N
	al = aU
	goto r
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = 0
	if c == af {
		ak = af
		goto h
	}
	r = aN & -256
	O = c
al:
	aO = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if r == aO {
		t = O
		goto i
	}
	if uint32(aO) <= uint32(r) {
		goto am
	}
an:
	ag = c
	ah = 0
	k = ag
	aQ = ah
ao:
	de = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if de != 0 {
		goto j
	}
	df = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if df != 0 {
		goto j
	}
	dg = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if dg != 0 {
		goto j
	}
	dh = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if dh == 0 {
		goto ap
	}
j:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if aR != 0 {
		ag = aR
		ah = k
		k = ag
		aQ = ah
		goto ao
	}
	ch = *(*int32)(unsafe.Add(a, _consts[158]))
	ai = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, 1, 48)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ai == 0 {
		ak = af
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = r
	j = ai
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(cl) <= uint32(r) {
		goto ar
	}
	do = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dt
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = j
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	t = c
i:
	if t != 0 {
		goto as
	}
at:
	if t != 0 {
		p = c
		al = 1
		goto r
	}
	g = b
	h = 3
	goto c
u:
	if aM == 0 {
		goto ak
	}
	g = b
	h = 3
	goto c
v:
	if v != 0 {
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cb&8 == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aL != 0 {
		goto au
	}
	ce = *(*int32)(unsafe.Add(a, _consts[159]))
	if ce <= 0 {
		goto e
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	Fn21455(m, l1, 8951209, b+80)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
e:
	if l2 == 0 {
		c = L
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(L)+48))
	N = L
	aM = cg
	goto u
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aJ == 0 {
		x = n
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = b0
	ae = 0
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b1 == q {
		goto ax
	}
	aK = ae + 1
	if aJ != aK {
		ad = ad + 4
		ae = aK
		goto aw
	}
	x = n
	goto d
X:
	n = Fn21484(m, ab, b+124, 4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if n == 0 {
		goto ay
	}
	if l2 != 0 {
		goto az
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 0
	if n == I {
		K = I
		goto k
	}
	aG = ac & -256
	J = n
aA:
	aH = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if aG != aH {
		goto aB
	}
	dd = *(*int64)(unsafe.Add(a, uint32(J+int32(uint32(ac)>>3)&24)+8))
	K = base.I32_wrap_i64(int64(uint64(dd)>>(uint(base.I64_extend_i32_u(ac))%64))) & 1
k:
	if K != 0 {
		goto w
	}
	c = n
	goto s
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	aE = Fn21484(m, ab, b+124, 4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if aE != 0 {
		L = aE
		goto v
	}
	goto Y
az:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if aF != l2 {
		N = n
		aM = aF
		goto u
	}
	goto w
aB:
	if uint32(aG) < uint32(aH) {
		K = I
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if aI != 0 {
		J = aI
		goto aA
	}
	K = I
	goto k
ax:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+ae))))
	Q = n
	R = b3
	goto f
Z:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(i))) = A
	b6 = Fn21482(m, ab, b+120, 4, i)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		L = i
		goto v
	}
	Fn21920(m, i)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[b9].(func(*base.Module, int32))(m, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aa
au:
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if cc <= 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < cd {
		goto av
	}
	goto e
h:
	t = ak
	goto i
am:
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if aP != 0 {
		O = aP
		goto al
	}
	goto an
ar:
	aj = c
aC:
	P = *(*int32)(unsafe.Add(a, uint32(aj)))
	if P == 0 {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if uint32(cm) <= uint32(r) {
		aj = P
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P
aD:
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	ak = j
	goto h
ap:
	if k == c {
		goto aE
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ck
	l = k
aF:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l))) = B
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = r
	if l != c {
		j = l
		goto aq
	}
	t = c
	goto i
aE:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if uint32(r) < uint32(cj) {
		goto t
	}
	di = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dn
	l = o
	goto aF
as:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+40))
	aS = aN - cn
	aT = t + int32(uint32(aS)>>3)&536870904
	du = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = du | int64(1)<<(uint(base.I64_extend_i32_u(aS))%64)
	goto at
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if cp <= 0 {
		x = p
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < cq {
		goto ac
	}
	x = p
	goto d
ad:
	aW = 8608767
	goto ae
af:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	bE = dv
	goto ag
ah:
	a1 = 0
	goto aj
C:
	S = 0
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(cz+S<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s == -1 {
		goto b
	}
	f = Fn21484(m, l0+256, b+124, 4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if l2 != 0 {
		goto aJ
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = 0
	if f == T {
		V = T
		goto l
	}
	a9 = an & -256
	U = f
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if a9 != ba {
		goto aL
	}
	dB = *(*int64)(unsafe.Add(a, uint32(U+int32(uint32(an)>>3)&24)+8))
	V = base.I32_wrap_i64(int64(uint64(dB)>>(uint(base.I64_extend_i32_u(an))%64))) & 1
l:
	if V != 0 {
		goto aM
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cJ&8 == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bg != 0 {
		goto aN
	}
	cM = *(*int32)(unsafe.Add(a, _consts[159]))
	if cM <= 0 {
		goto b
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Fn21455(m, l1, 8917797, b+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
b:
	bv = S + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bv) < uint32(cZ) {
		S = bv
		goto aG
	}
	goto D
aH:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a6 = a5
	am = cA
aP:
	cB = *(*int32)(unsafe.Add(a, uint32(am)))
	if s == cB {
		goto b
	}
	a7 = a6 - 1
	if a7 != 0 {
		a6 = a7
		am = am + 4
		goto aP
	}
	goto aI
x:
	bh = 0
	if f == bh {
		goto aQ
	}
	y = f
	bi = bh
aR:
	dD = *(*int64)(unsafe.Add(a, uint32(y)+32))
	dE = *(*int64)(unsafe.Add(a, uint32(y)+24))
	dF = *(*int64)(unsafe.Add(a, uint32(y)+16))
	dG = *(*int64)(unsafe.Add(a, uint32(y)+8))
	bj = base.I32_wrap_i64(base.I64_popcnt(dD)) + (base.I32_wrap_i64(base.I64_popcnt(dE)) + (base.I32_wrap_i64(base.I64_popcnt(dF)) + (bi + base.I32_wrap_i64(base.I64_popcnt(dG)))))
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if bk != 0 {
		y = bk
		bi = bj
		goto aR
	}
	bl = bj
aS:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if cO != 0 {
		goto aT
	}
	bm = 0
aU:
	if bl != bm {
		goto aV
	}
	bu = Fn21669(m, l0, l1, s, 8817193)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if bu != 0 {
		g = b
		h = bu
		goto c
	}
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	goto x
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if cD == l2 {
		goto aW
	}
	if v != 0 {
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cE&8 == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a8 != 0 {
		goto aX
	}
	cH = *(*int32)(unsafe.Add(a, _consts[159]))
	if cH <= 0 {
		goto b
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	Fn21455(m, l1, 8917858, b+32)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
aX:
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if cF <= 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < cG {
		goto aY
	}
	goto b
aL:
	if uint32(a9) < uint32(ba) {
		V = T
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if bb != 0 {
		U = bb
		goto aK
	}
	V = T
	goto l
aM:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto m
	}
	bc = ao & -256
	W = f
aZ:
	bd = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if bc != bd {
		goto a0
	}
	bf = W + int32(uint32(ao)>>3)&24
	dC = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = dC & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ao))
m:
	goto x
a0:
	if uint32(bc) < uint32(bd) {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if be != 0 {
		W = be
		goto aZ
	}
	goto m
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cK <= 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < cL {
		goto aO
	}
	goto b
aQ:
	bl = 0
	goto aS
aT:
	bm = -1
	goto aU
aV:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+S))))
	bn = Fn21668(m, l0, l1, f, s, cQ, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if bn != 0 {
		g = b
		h = bn
		goto c
	}
	if v != 0 {
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cS&8 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bo != 0 {
		goto a1
	}
	cV = *(*int32)(unsafe.Add(a, _consts[159]))
	if cV <= 0 {
		goto b
	}
a2:
	bp = 0
	if f == bp {
		goto a3
	}
	z = f
	bq = bp
a4:
	dH = *(*int64)(unsafe.Add(a, uint32(z)+32))
	dI = *(*int64)(unsafe.Add(a, uint32(z)+24))
	dJ = *(*int64)(unsafe.Add(a, uint32(z)+16))
	dK = *(*int64)(unsafe.Add(a, uint32(z)+8))
	br = base.I32_wrap_i64(base.I64_popcnt(dH)) + (base.I32_wrap_i64(base.I64_popcnt(dI)) + (base.I32_wrap_i64(base.I64_popcnt(dJ)) + (bq + base.I32_wrap_i64(base.I64_popcnt(dK)))))
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if bs != 0 {
		z = bs
		bq = br
		goto a4
	}
	bt = br
a5:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(cW != 0)
	Fn21455(m, l1, 9235081, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cT <= 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < cU {
		goto a2
	}
	goto b
a3:
	bt = 0
	goto a5
E:
	bw = ap
	goto F
G:
	bx = ar
	by = bw
	goto H
J:
	base.MemoryFill(m, bx, int32(0), au)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c5
	dL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	c6 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 116
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 8589934592
	goto Q
M:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, c8, av, bB)
	goto N
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, c9, da, bC)
	goto P
}
func Fn24529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, bu, b, t, bv, bw, ad, ae, bx, af, E, ag, ah, ai, by, A int32
	var g, bz, bA, u, bB, aj, f, F, bC, bD, ak, o, v, G, h, B int32
	var al, bE, am, an, bF, ao, U, bG, ap, aq, ar, as, at, au, av, bH int32
	var aw, c, bI, bJ, bK, w, H, i, C, ax, bL, ay, az, bM, aA, V int32
	var bN, aB, aC, aD, aE, aF, aG, aH, bO, aI, d, bP, bQ, bR, bS, W int32
	var p, x, I, J, e, aJ, aK, aL, bT, aM, K, q, aN, bU, bV, aO int32
	var aP, bW, aQ, X, L, bX, aR, aS, bY, bZ, b0, b1, b2, aT, k, r int32
	var D, Y, j, b3, b4, aU, aV, b5, aW, b6, aX, b7, Z, b8, y, b9 int32
	var aY, N, aZ, a0, aa, a1, a2, ca, cb, cc, cd, ce, cf, O, a3, z int32
	var a4, P, a5, a6, a7, a8, a9, cg, ch, ci, cj, ck, cl, Q, cm, ba int32
	var bb, cn, ab, bc, bd, be, ac, bf, bg, R, S, bh, bi, co, cp, bj int32
	var l, bk, bl, bm, bn, bo, bp, cq, cr, cs, ct, cu, cv, n int32
	var bq, br, bs, bt, T int64
	_, _, _, _, _, _ = cc, ce, ci, ck, cs, cu
	s = 0
	bu = m.G0
	b = bu - 1008
	m.G0 = b
	if base.B2i32(l1 == l3)&base.B2i32(l2 == l4) != 0 {
		n = s
		goto e
	}
	if 0 <= l2 {
		goto p
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ae != bx {
		A = s
		goto g
	}
	af = 1
	E = s
	ag = ae
q:
	if ag&255 == 0 {
		n = s
		goto e
	}
	ah = E + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E+(l1+af)))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E+(l3+af)))))
	if ai == by {
		E = ah
		ag = ai
		goto q
	}
	A = ah
g:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = A
	g = A
r:
	if 0 < g {
		goto s
	}
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+16)))
	aT = 1
	k = int32(uint32(b2)>>(uint(aT)%32)) & aT
	r = l0 + 8
f:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if Y < 0 {
		y = D
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	if j != l2 {
		goto u
	}
v:
	if l4 != j {
		goto w
	}
x:
	aU = l1 + j
	aV = D + 56
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b5)+52))
	if 0 <= l2 {
		goto y
	}
	aX = -1
	b7 = Fn24302(m, aW, aV, Y, aU, aX, l3+j, aX)
	a = m.M
	Z = b7
z:
	if Z != -2 {
		Q = Z
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	y = b8
h:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if b9&1 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = l2
	O = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+876)) = uint8(k)
	a3 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = a3
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = br
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+536)) = uint8(z)
	a4 = 40
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 544
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = P
	a5 = 23943020
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = a6
	a7 = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+912)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l3
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	cg = Fn24496(m, b+504, b+8, y, l5)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn25076(m, b+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn25076(m, b+504)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Q = cg
j:
	if Q != 0 {
		n = Q
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	ba = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if ba < 61440 {
		goto B
	}
	bb = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bb < cn {
		n = bb
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	bc = l3 + ab
	bd = l1 + ab
	be = 0
	if be < l2 {
		goto C
	}
	ac = be
D:
	bf = l2 - ac
	bg = l4 - ac
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if ba&1 == 0 {
		goto E
	}
	bj = 23934820
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bj
	bt = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = bf
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = bd
	*(*uint8)(unsafe.Add(a, uint32(b)+900)) = uint8(l)
	bk = -1
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = bk
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(l)
	bl = 40
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+916)) = T
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+936)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = b + 568
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bm
	bo = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = bo
	bp = 23943020
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bc
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	*(*uint16)(unsafe.Add(a, uint32(b)+440)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	cq = Fn24524(m, S, b+504, b+8)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23934820
	cs = Fn25076(m, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 23934820
	cu = Fn25076(m, b+528)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	n = cq
e:
	m.G0 = b + 1008
	return n
p:
	if l2 != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = l2
	if l4 != l2 {
		g = l2
		goto r
	}
	n = s
	goto e
F:
	t = s
H:
	if l4 == t {
		goto I
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+t))))
	if bv != bw {
		A = t
		goto g
	}
	ad = t + 1
	if l2 != ad {
		t = ad
		goto H
	}
	goto G
I:
	A = l4
	goto g
s:
	if l2 != g {
		goto J
	}
K:
	if g == l4 {
		f = l4
		goto k
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(l3+g))))
	if bA <= -65 {
		goto l
	}
	f = g
k:
	F = l0 + 8
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	ak = 1
	o = int32(uint32(bD)>>(uint(ak)%32)) & ak
	if l2 != f {
		goto L
	}
M:
	if l4 == f {
		k = o
		r = F
		goto f
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l3+f))))
	H = w & 255
	if 0 <= w {
		goto N
	}
	i = 65533
	C = f + 1
	if C == l4 {
		d = i
		goto c
	}
	if 4294967264 <= uint32(w) {
		goto O
	}
	if uint32(w) < 4294967234 {
		d = i
		goto c
	}
	aG = C
	aH = H & 31
P:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aG))))
	aI = (bO ^ -128) & 255
	if 63 < uint32(aI) {
		d = i
		goto c
	}
	d = aH<<6 | aI
c:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = Fn24180(m, bP, d, o)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		k = o
		r = F
		goto f
	}
m:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	W = bS - 1
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = W
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+W))))
	if base.I32_extend8_s(p) < 0 {
		goto Q
	}
	aR = p
	aS = W
R:
	if aS <= 0 {
		k = o
		r = F
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = Fn24180(m, bY, aR, o)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto m
	}
	k = o
	r = F
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = 0
	goto t
l:
	if g == 1 {
		goto n
	}
	u = g - 1
S:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(l1+u))))
	if bB < -64 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = u
	f = u
	goto k
J:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(l1+g))))
	if bz < -64 {
		goto l
	}
	goto K
T:
	aj = 1
	if 3 <= u+aj {
		u = u - aj
		goto S
	}
	goto n
L:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1+f))))
	G = v & 255
	if 0 <= v {
		goto U
	}
	h = 65533
	B = f + 1
	if B == l2 {
		c = h
		goto d
	}
	if 4294967264 <= uint32(v) {
		goto V
	}
	if uint32(v) < 4294967234 {
		c = h
		goto d
	}
	au = B
	av = G & 31
W:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+au))))
	aw = (bH ^ -128) & 255
	if 63 < uint32(aw) {
		c = h
		goto d
	}
	c = av<<6 | aw
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = Fn24180(m, bI, c, o)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto m
	}
	goto M
U:
	c = G
	goto d
V:
	if uint32(v) <= 4294967279 {
		goto X
	}
	if 4294967284 < uint32(v) {
		c = h
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(an)>>4))+uint32(_consts[160]))))
	ao = G - 240
	if int32(uint32(bF)>>(uint(ao)%32))&1 == 0 {
		c = h
		goto d
	}
	U = f + 2
	if U == l2 {
		c = h
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U))))
	ap = bG ^ -128
	if 63 < uint32(ap&255) {
		c = h
		goto d
	}
	aq = ap
	ar = an&63 | ao<<6
	as = U
Y:
	at = as + 1
	if at == l2 {
		c = h
		goto d
	}
	au = at
	av = aq&255 | ar<<6
	goto W
X:
	al = G & 15
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[161]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if int32(uint32(bE)>>(uint(int32(uint32(am)>>5))%32))&1 == 0 {
		c = h
		goto d
	}
	aq = am & 63
	ar = al
	as = B
	goto Y
a:
	return 0
N:
	d = H
	goto c
O:
	if uint32(w) <= 4294967279 {
		goto Z
	}
	if 4294967284 < uint32(w) {
		d = i
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3+C))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[160]))))
	aA = H - 240
	if int32(uint32(bM)>>(uint(aA)%32))&1 == 0 {
		d = i
		goto c
	}
	V = f + 2
	if V == l4 {
		d = i
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l3+V))))
	aB = bN ^ -128
	if 63 < uint32(aB&255) {
		d = i
		goto c
	}
	aC = aB
	aD = az&63 | aA<<6
	aE = V
aa:
	aF = aE + 1
	if aF == l4 {
		d = i
		goto c
	}
	aG = aF
	aH = aC&255 | aD<<6
	goto P
Z:
	ax = H & 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[161]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l3+C))))
	if int32(uint32(bL)>>(uint(int32(uint32(ay)>>5))%32))&1 == 0 {
		d = i
		goto c
	}
	aC = ay & 63
	aD = ax
	aE = C
	goto aa
Q:
	x = b + 1004
	if p&192 != 128 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if I <= 0 {
		goto b
	}
	J = I - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if uint32((e+62)&255) <= 50 {
		goto ab
	}
	if J <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(e) {
		goto b
	}
	aM = p & 63
	K = I - 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+K))))
	if uint32((q+32)&255) <= 20 {
		goto ac
	}
	if K <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(q) {
		goto b
	}
	aO = I - 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aO))))
	if 4 < uint32((aP+16)&255) {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>4))+uint32(_consts[162]))))
	aQ = aP & 7
	if int32(uint32(bW)>>(uint(aQ)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	X = q<<12&258048 | aQ<<18 | (e<<6&4032 | aM)
o:
	L = X
i:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	aR = L
	aS = bX
	goto R
ad:
	X = 65533
	goto o
b:
	goto ad
ab:
	if uint32(e) <= 223 {
		goto ae
	}
	if uint32(e) <= 239 {
		goto af
	}
	aK = e & 7
	aL = int32(uint32(p)>>4)&11 + 24328617
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if int32(uint32(bT)>>(uint(aK)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	L = 65533
	goto i
ae:
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	L = p&63 | e<<6 - 12288
	goto i
af:
	aJ = 5
	aK = int32(uint32(p)>>(uint(aJ)%32)) & aJ
	aL = e&15 + 9209741
	goto ag
ac:
	if uint32(q) <= 239 {
		goto ah
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[162]))))
	if int32(uint32(bV)>>(uint(q&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	L = 65533
	goto i
ah:
	aN = q & 15
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[161]))))
	if int32(uint32(bU)>>(uint(int32(uint32(e)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	X = e<<6&4032 | aN<<12 | aM
	goto o
u:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if 197 < uint32(b3) {
		y = D
		goto h
	}
	goto v
w:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+j))))
	if 197 < uint32(b4) {
		y = D
		goto h
	}
	goto x
y:
	b6 = Fn24302(m, aW, aV, Y, aU, l2-j, l3+j, l4-j)
	a = m.M
	Z = b6
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+876)) = uint8(k)
	aY = -1
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = aY
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bq
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+536)) = uint8(N)
	aZ = 40
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = l2
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 544
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aa
	a1 = 23943092
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = a2
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	ca = Fn24496(m, b+504, b+8, y, l5)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn24171(m, b+8)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn24171(m, b+504)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Q = ca
	goto j
B:
	n = 0
	goto e
C:
	ac = ab
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bf
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bd
	bi = 23934740
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bi
	bs = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	co = Fn24524(m, S, b+504, b+8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	n = co
	goto e
}
func Fn26605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, ck, b, i, cl, aP, cm, aQ, cn, co, aR, cp, aj, cq, cr, aS int32
	var S, cs, T, ct, cu, U, ak, cv, aT, e, f, cw, aU, cx, cy, cz int32
	var w, V, aV, cA, cB, cC, x, aW, cD, cE, cF, cG, cH, cI, j, g int32
	var r, cJ, cK, cL, cM, aX, cN, cO, aY, cP, aZ, cQ, cR, cS, a0, cT int32
	var cU, a1, cV, a2, cW, cX, cY, a3, cZ, c0, a4, c1, a5, c2, c3, c4 int32
	var a6, c5, c6, a7, c7, a8, c8, a9, c9, da, al, ba, db, dc, bb, bc int32
	var bd, dd, W, de, be, bf, df, X, dg, bg, bh, am, Y, an, Z, y int32
	var ao, bi, aa, bj, bk, ap, dh, bl, aq, di, dj, dk, bm, bn, bo, dl int32
	var bp, dm, bq, dn, ar, z, as, do, dp, dq, h, br, at, bs, dr, o int32
	var ds, s, A, bt, B, C, bu, c, p, dt, bv, du, dv, dw, D, E int32
	var bw, bx, k, ab, by, bz, bA, dx, bB, dy, dz, au, bC, bD, bE, dA int32
	var bF, dB, dC, F, t, bG, dD, dE, bH, dF, bI, bJ, bK, dG, dH, dI int32
	var dJ, ac, bL, G, H, bM, d, I, dK, bN, dL, dM, dN, J, K, bO int32
	var bP, l, ad, bQ, bR, bS, dO, bT, dP, dQ, av, bU, bV, bW, dR, bX int32
	var dS, dT, L, N, dU, dV, dW, u, dX, dY, dZ, d0, aw, bY, bZ, d1 int32
	var ax, ay, d2, az, q, b0, O, aA, b1, d3, d4, b2, d5, d6, b3, d7 int32
	var aB, b4, aC, b5, d8, d9, ea, eb, ec, ed, ae, b6, aD, ee, P, n int32
	var af, b7, aE, aF, aG, Q, b8, aH, aI, b9, ca, ef, cb, cc, cd, ce int32
	var eg, cf, aJ, aK, R, eh, ei, cg, ej, ek, el, em, en, eo, ep, ag int32
	var eq, aL, er, es, et, eu, ah, ai, ev, aM, aN, v, ch, ew, ci, cj int32
	var ex, ey, ez, eA, eB, eC, eD, eE int32
	_, _, _, _, _, _, _, _, _ = dG, dI, dU, d9, eb, ev, ey, eB, eD
	aO = 0
	ck = m.G0
	b = ck - 400
	m.G0 = b
	i = Fn26534(m, b+248, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if l1 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if aP == 0 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = base.B2i32(cm != 0)
A:
	if aQ == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn27001(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 18082
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 18083
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 18084
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i
	aR = Fn26529(m, b+72, 0, 1114111)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aj = Fn26606(m, l0, aR)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	aS = base.I32_div_s(cr, int32(2))
	if 0 < aS {
		goto B
	}
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bo == 0 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = base.B2i32(dl != 0)
E:
	if bp != 0 {
		goto F
	}
G:
	Fn26536(m, l0, i)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn26540(m, aR)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = Fn26540(m, i)
	a = m.M
	eE = m.ExcPending
	if eE == 0 {
		m.G0 = b + 400
		return
	}
a:
	return
z:
	aQ = 0
	goto A
B:
	S = aO
H:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	T = *(*int32)(unsafe.Add(a, uint32(cs+S<<3)))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+S<<3+4)))
	U = cu - 1
	if l1 == 0 {
		goto I
	}
	if U < T {
		goto n
	}
	e = T
J:
	f = b + 224
	if uint32(e) <= 55295 {
		goto K
	}
	if uint32(e) <= 65535 {
		goto L
	}
	if 1114111 < uint32(e) {
		w = 3596
		goto g
	}
	if 919551 < uint32(e) {
		w = 13540
		goto g
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[163]))))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+cy<<1)+uint32(_consts[164]))))
	w = e&31 + cz<<2
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[164]))))
	if V&8 == 0 {
		goto M
	}
	x = int32(uint32(V)>>3) & 8190
	aW = int32(*(*int16)(unsafe.Add(a, uint32(x)+uint32(_consts[165]))))
	if aW < 0 {
		goto N
	}
	if e == 305 {
		goto b
	}
	if e != 105 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[cH].(func(*base.Module, int32, int32))(m, cG, 73)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
b:
	bm = e + 1
	if U+1 != bm {
		e = bm
		goto J
	}
n:
	bn = S + 1
	if bn != aS {
		S = bn
		goto H
	}
	goto C
I:
	if U < T {
		goto n
	}
	ak = T
O:
	Fn26030(m, ak, b+224)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aT = ak + 1
	if U+1 != aT {
		ak = aT
		goto O
	}
	goto n
K:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[164]))))
	w = e&31 + cw<<2
	goto g
L:
	if uint32(e) < 56320 {
		goto P
	}
	aU = 0
Q:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+aU)+uint32(_consts[164]))))
	w = e&31 + cx<<2
	goto g
P:
	aU = 640
	goto Q
M:
	if V&3 == 0 {
		goto b
	}
	aV = base.I32_extend16_s(V) >> 7
	if aV == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[cB].(func(*base.Module, int32, int32))(m, cA, e+aV)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
r:
	j = x + 24075186
	g = aW & 65535
	r = g & 256
	if g&1 != 0 {
		goto R
	}
S:
	if g&2 != 0 {
		goto T
	}
U:
	if g&4 != 0 {
		goto V
	}
W:
	if g&8 != 0 {
		goto X
	}
Y:
	if g&16 != 0 {
		goto Z
	}
aa:
	if g&64 == 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g&63)+uint32(_consts[166]))))
	if r == 0 {
		goto ab
	}
	be = j + bb<<2
	bf = be + 4
	df = int32(*(*uint16)(unsafe.Add(a, uint32(be)+2)))
	X = df & 15
	if g&128 == 0 {
		Z = bf
		y = X
		goto h
	}
	if X == 0 {
		Z = bf
		y = X
		goto h
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g&127)+uint32(_consts[166]))))
	bg = 2
	bh = X
	am = j + dg<<(uint(bg)%32) + bg
ac:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	an = 30
	ao = Y&15<<1 + am + int32(uint32(Y)>>3)&an + int32(uint32(Y)>>7)&an + int32(uint32(Y)>>11)&an + 2
	bi = bh
ad:
	aa = 0
ae:
	bj = 1
	bk = aa + bj
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+aa<<(uint(bj)%32)))))
	if ap&64512 != 55296 {
		goto af
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(ao+bk<<1))))
	bl = dh + ap<<10 - 56613888
	aq = aa + 2
ag:
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[dj].(func(*base.Module, int32, int32))(m, di, bl)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if aq < bi {
		aa = aq
		goto ae
	}
	goto b
N:
	if e == 304 {
		goto b
	}
	if e != 73 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[cE].(func(*base.Module, int32, int32))(m, cD, 105)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
R:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto ah
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[167]))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[168]))))
	aX = cL<<16 | cM
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[cN].(func(*base.Module, int32, int32))(m, cJ, aX)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto S
ah:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[167]))))
	aX = cK
	goto ai
T:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g&1)+uint32(_consts[166]))))
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto aj
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(j+aY<<1))))
	a0 = cS
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[cT].(func(*base.Module, int32, int32))(m, cP, a0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto U
aj:
	aZ = j + aY<<2
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+2)))
	a0 = cQ<<16 | cR
	goto ak
V:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g&3)+uint32(_consts[166]))))
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto al
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(j+a1<<1))))
	a3 = cY
am:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[cZ].(func(*base.Module, int32, int32))(m, cV, a3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto W
al:
	a2 = j + a1<<2
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+2)))
	a3 = cW<<16 | cX
	goto am
X:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g&7)+uint32(_consts[166]))))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto an
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(j+a4<<1))))
	a6 = c4
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[c5].(func(*base.Module, int32, int32))(m, c1, a6)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto Y
an:
	a5 = j + a4<<2
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+2)))
	a6 = c2<<16 | c3
	goto ao
Z:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[166]))))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = 0
	if r == a8 {
		goto ap
	}
	a9 = j + a7<<2
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+2)))
	al = c9<<16 | da
aq:
	if g&1024 != 0 {
		goto ar
	}
	ba = al
as:
	db = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[db].(func(*base.Module, int32, int32))(m, c7, ba+e)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aa
ap:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(j+a7<<1))))
	al = c8
	goto aq
ar:
	ba = a8 - al
	goto as
h:
	if y == 0 {
		goto b
	}
	ao = Z
	bi = y
	goto ad
ab:
	bc = j + bb<<1
	bd = bc + 2
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	W = dd & 15
	if g&128 == 0 {
		Z = bd
		y = W
		goto h
	}
	if W == 0 {
		Z = bd
		y = W
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g&127)+uint32(_consts[166]))))
	bh = W
	am = j + de<<1
	goto ac
af:
	bl = ap
	aq = bk
	goto ag
D:
	bp = 0
	goto E
F:
	dm = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dn = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if 0 < dn {
		goto at
	}
au:
	ey = Fn26647(m, b+8)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto G
at:
	ar = bq
	z = aO
av:
	as = 0
	if z < as {
		h = as
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if do <= z {
		h = as
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+z<<2)))
	h = dq
s:
	if l1 != 0 {
		goto aw
	}
	d9 = Fn26653(m, b+8, h)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = Fn26701(m, b+8)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ae&2 != 0 {
		goto ax
	}
	b6 = ed
ay:
	if ae&17 != 0 {
		goto az
	}
	aD = b6
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae < 0 {
		goto aB
	}
	P = ae >> 5
aC:
	n = b + 224
	af = 0
	if aD == af {
		v = af
		goto d
	}
	if uint32(P-4) < 4294967294 {
		v = af
		goto d
	}
	b7 = 1
	aE = 73
	aF = af
aD:
	aG = base.I32_div_s(aE+aF, int32(2))
	Q = aG * 10
	b8 = Q + 24078538
	aH = b8
	aI = aD
	b9 = P + b7
aE:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ca == 0 {
		goto aF
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	cb = ef - ca
	if cb != 0 {
		aJ = cb
		goto aG
	}
	cc = 2
	cd = 1
	ce = b9 - cd
	if uint32(cd) < uint32(ce) {
		aH = aH + cc
		aI = aI + cc
		b9 = ce
		goto aE
	}
	if P == 3 {
		goto aH
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(b8+P<<(uint(b7)%32)))))
	if eg != 0 {
		goto aI
	}
	cf = 0
aJ:
	aJ = cf
aG:
	if aJ != 0 {
		ah = aJ
		goto t
	}
aH:
	aK = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+uint32(_consts[169]))))
	if R == 0 {
		v = aK
		goto d
	}
	if R&64512 == 55296 {
		goto aK
	}
	em = *(*int32)(unsafe.Add(a, uint32(n)))
	en = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[en].(func(*base.Module, int32, int32))(m, em, R)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn26030(m, R, n)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+uint32(_consts[170]))))
	if ag == 0 {
		v = aK
		goto d
	}
	if ag&64512 == 55296 {
		goto aL
	}
	aL = ag
aM:
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	es = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[es].(func(*base.Module, int32, int32))(m, er, aL)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	Fn26030(m, aL, n)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	v = aK
d:
	ch = v
aN:
	if ch != 0 {
		goto u
	}
aO:
	Fn26566(m, i, b+8)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
u:
	ci = z + 1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ci < ex {
		ar = cj
		z = ci
		goto av
	}
	goto au
aw:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	at = base.I32_extend16_s(br)
	bs = 0
	if br&17 != 0 {
		o = bs
		goto v
	}
	if at&2 != 0 {
		o = h + 6
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	o = dr
v:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if at < 0 {
		goto aP
	}
	s = at >> 5
aQ:
	A = bs
aR:
	if s <= A {
		goto u
	}
	bt = 1
	B = A + bt
	C = int32(*(*uint16)(unsafe.Add(a, uint32(o+A<<(uint(bt)%32)))))
	if C&64512 != 55296 {
		c = C
		p = B
		goto o
	}
	if B == s {
		c = C
		p = B
		goto o
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(o+B<<1))))
	if bu&64512 != 56320 {
		c = C
		p = B
		goto o
	}
	c = C<<10 + bu - 56613888
	p = A + 2
o:
	if uint32(c) <= 55295 {
		goto aS
	}
	if uint32(c) <= 65535 {
		goto aT
	}
	if 1114111 < uint32(c) {
		D = 3596
		goto i
	}
	if 919551 < uint32(c) {
		D = 13540
		goto i
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[163]))))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+dv<<1)+uint32(_consts[164]))))
	D = c&31 + dw<<2
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[164]))))
	if E&8 == 0 {
		goto aU
	}
	bw = int32(uint32(E)>>3) & 8190
	bx = int32(*(*int16)(unsafe.Add(a, uint32(bw)+uint32(_consts[165]))))
	if 0 <= bx {
		goto aV
	}
	if c == 73 {
		goto aW
	}
	if c == 304 {
		F = c
		goto e
	}
aV:
	k = bx & 65535
	if k&512 != 0 {
		F = c
		goto e
	}
	ab = bw + 24075186
	if k&16 != 0 {
		goto aX
	}
	by = 0
aY:
	if by == 0 {
		goto aZ
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[166]))))
	bA = 0
	if k&256 == bA {
		goto a0
	}
	bB = ab + bz<<2
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+2)))
	au = dy<<16 | dz
a1:
	if k&1024 != 0 {
		goto a2
	}
	bC = au
a3:
	t = bC + c
j:
	if t == c {
		A = p
		goto aR
	}
	bG = b + 8
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if dD&1 != 0 {
		goto a4
	}
a5:
	bH = 0
	dF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if bI < bH {
		goto a6
	}
	bJ = bI >> 5
a7:
	if uint32(c) < 65536 {
		goto a8
	}
	bK = -2
a9:
	dG = Fn26644(m, b+8, bH, bJ, o, 0, bK+p)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = Fn26658(m, b+8, t)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if p != s {
		goto ba
	}
bb:
	dW = m.G0
	u = dW - 16
	m.G0 = u
	dX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if dX|dY != 0 {
		goto c
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if dZ&1 != 0 {
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if aw < 0 {
		goto bc
	}
	bY = aw >> 5
bd:
	switch bY - 1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
bg:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if b1 == 0 {
		goto c
	}
	d3 = Fn27012(m, b1, h)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if b2 == 0 {
		goto c
	}
	Fn25407(m, b2)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
c:
	m.G0 = u + 16
	goto aO
aP:
	s = ds
	goto aQ
e:
	t = F
	goto j
aS:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[164]))))
	D = c&31 + dt<<2
	goto i
aT:
	if uint32(c) < 56320 {
		goto bh
	}
	bv = 0
bi:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bv)+uint32(_consts[164]))))
	D = c&31 + du<<2
	goto i
bh:
	bv = 640
	goto bi
aU:
	if E&2 == 0 {
		F = c
		goto e
	}
	t = c + base.I32_extend16_s(E)>>7
	goto j
aW:
	t = 105
	goto j
w:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bD)%32))^int64(int32(-1)))&k)+uint32(_consts[166]))))
	if k&256 == 0 {
		goto bj
	}
	bF = ab + bE<<2
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+2)))
	F = dB<<16 | dC
	goto e
bk:
	if k&1 == 0 {
		F = c
		goto e
	}
	bD = 0
	goto w
aX:
	by = E & 2
	goto aY
aZ:
	if k&2 == 0 {
		goto bk
	}
	bD = 1
	goto w
a0:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(ab+bz<<1))))
	au = dx
	goto a1
a2:
	bC = bA - au
	goto a3
bj:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(ab+bE<<1))))
	t = dA
	goto j
a4:
	dE = 2
	*(*uint16)(unsafe.Add(a, uint32(bG)+4)) = uint16(dE)
	goto a5
a6:
	bJ = dF
	goto a7
a8:
	bK = -1
	goto a9
ba:
	ac = p
bl:
	bL = 1
	G = ac + bL
	H = int32(*(*uint16)(unsafe.Add(a, uint32(o+ac<<(uint(bL)%32)))))
	if H&64512 != 55296 {
		d = H
		I = G
		goto p
	}
	if G == s {
		d = H
		I = G
		goto p
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(o+G<<1))))
	if bM&64512 != 56320 {
		d = H
		I = G
		goto p
	}
	d = H<<10 + bM - 56613888
	I = ac + 2
p:
	if uint32(d) <= 55295 {
		goto bm
	}
	if uint32(d) <= 65535 {
		goto bn
	}
	if 1114111 < uint32(d) {
		J = 3596
		goto k
	}
	if 919551 < uint32(d) {
		J = 13540
		goto k
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[163]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+dM<<1)+uint32(_consts[164]))))
	J = d&31 + dN<<2
k:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[164]))))
	if K&8 == 0 {
		goto bo
	}
	bO = int32(uint32(K)>>3) & 8190
	bP = int32(*(*int16)(unsafe.Add(a, uint32(bO)+uint32(_consts[165]))))
	if 0 <= bP {
		goto bp
	}
	if d == 73 {
		goto bq
	}
	if d == 304 {
		L = d
		goto f
	}
bp:
	l = bP & 65535
	if l&512 != 0 {
		L = d
		goto f
	}
	ad = bO + 24075186
	if l&16 != 0 {
		goto br
	}
	bQ = 0
bs:
	if bQ == 0 {
		goto bt
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[166]))))
	bS = 0
	if l&256 == bS {
		goto bu
	}
	bT = ad + bR<<2
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+2)))
	av = dP<<16 | dQ
bv:
	if l&1024 != 0 {
		goto bw
	}
	bU = av
bx:
	N = bU + d
l:
	dU = Fn26658(m, b+8, N)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if I != s {
		ac = I
		goto bl
	}
	goto bb
f:
	N = L
	goto l
bm:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[164]))))
	J = d&31 + dK<<2
	goto k
bn:
	if uint32(d) < 56320 {
		goto by
	}
	bN = 0
bz:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bN)+uint32(_consts[164]))))
	J = d&31 + dL<<2
	goto k
by:
	bN = 640
	goto bz
bo:
	if K&2 == 0 {
		L = d
		goto f
	}
	N = d + base.I32_extend16_s(K)>>7
	goto l
bq:
	N = 105
	goto l
x:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bV)%32))^int64(int32(-1)))&l)+uint32(_consts[166]))))
	if l&256 == 0 {
		goto bA
	}
	bX = ad + bW<<2
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+2)))
	L = dS<<16 | dT
	goto f
bB:
	if l&1 == 0 {
		L = d
		goto f
	}
	bV = 0
	goto x
br:
	bQ = K & 2
	goto bs
bt:
	if l&2 == 0 {
		goto bB
	}
	bV = 1
	goto x
bu:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(ad+bR<<1))))
	av = dO
	goto bv
bw:
	bU = bS - av
	goto bx
bA:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(ad+bW<<1))))
	N = dR
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1114112
	b4 = 1114111
	if uint32(b4) <= uint32(aB) {
		goto bC
	}
	aC = aB
bD:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aC + 1
	b5 = 2
	Fn26568(m, i, u+4, b5, b5)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto c
be:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aw&2 != 0 {
		goto bE
	}
	b3 = d6
bF:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	aB = d7
	goto y
bf:
	bZ = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ax < bZ {
		goto bG
	}
	ay = ax >> 5
bH:
	if uint32(ay) <= uint32(bZ) {
		O = 65535
		goto m
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ax&2 != 0 {
		goto bI
	}
	az = d2
bJ:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(az+0))))
	if q&63488 != 55296 {
		O = q
		goto m
	}
	if q&1024 == 0 {
		goto bK
	}
	O = q
m:
	aA = O
bL:
	if 65535 < aA {
		aB = aA
		goto y
	}
	goto bg
bc:
	bY = d0
	goto bd
bG:
	ay = d1
	goto bH
bI:
	az = h + 6
	goto bJ
bK:
	if 1 == ay {
		O = q
		goto m
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(az+2))))
	if b0&64512 != 56320 {
		O = q
		goto m
	}
	aA = q<<10 + b0 - 56613888
	goto bL
bE:
	b3 = h + 6
	goto bF
bC:
	aC = b4
	goto bD
ax:
	b6 = b + 14
	goto ay
az:
	aD = 0
	goto aA
aB:
	P = ee
	goto aC
bM:
	v = ai
	goto d
t:
	ai = 0
	ev = base.B2i32(ah < ai)
	if ah < ai {
		goto bN
	}
	aM = aG + 1
bO:
	if ah < ai {
		goto bP
	}
	aN = aE
bQ:
	if aM < aN {
		aE = aN
		aF = aM
		goto aD
	}
	goto bM
aF:
	ah = 1
	goto t
aI:
	cf = -1
	goto aJ
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+uint32(_consts[170]))))
	cg = ei + R<<10 - 56613888
	ej = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[ej].(func(*base.Module, int32, int32))(m, eh, cg)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn26030(m, cg, n)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ch = 1
	goto aN
aL:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+uint32(_consts[171]))))
	aL = eq + (ag<<10 - 56613888)
	goto aM
bN:
	aM = aF
	goto bO
bP:
	aN = aG
	goto bQ
}
func Fn27170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bA, gg, e, gh, gi, am, cY, bB, gj, cZ, c, gk, c0, bC, gl, gm int32
	var gn, c1, Q, an, gp, c2, c3, c4, ao, c5, R, gq, c6, gr, bD, gs int32
	var i, bE, s, S, c7, c8, c9, gt, da, db, gu, dc, y, gv, dd, bF int32
	var gw, de, ap, gx, gy, T, h, aq, gz, df, dg, bG, dh, di, bH, dj int32
	var dk, dl, bI, dm, t, z, ar, dn, do, dp, bJ, dq, dr, bK, as, ds int32
	var bL, at, au, bM, dt, du, dv, dw, gA, gB, l, bN, dx, bO, dy, av int32
	var dz, bP, bQ, aw, dA, dB, bR, dC, ax, dD, p, o, q, U, gC, ay int32
	var az, bS, bT, dE, bU, dF, dG, bV, V, W, X, A, B, C, aA, aB int32
	var dH, dI, bW, dJ, dK, dL, aC, aD, gD, gE, bX, bY, gF, gG, gH, dM int32
	var gI, dN, bZ, gJ, b0, gK, u, dO, dP, dQ, b1, gL, dR, b, dS, gM int32
	var gN, d, dT, aE, gO, gP, gQ, gR, dU, gS, gT, gU, aF, gV, aG, gW int32
	var gX, gY, gZ, dV, g0, g1, dW, aH, g2, g3, g4, g5, dX, g6, g7, b2 int32
	var dY, aI, g8, aJ, g9, dZ, b3, d0, aK, ha, aL, hb, d1, d2, b4, d3 int32
	var aM, hc, aN, hd, D, aO, b5, d4, aP, he, Y, aQ, hf, hg, hh, hi int32
	var d5, hj, hk, b6, d6, aR, hl, Z, d7, aS, aa, b7, d8, d9, ea, hm int32
	var eb, ec, ed, ee, ef, b8, eg, eh, ei, ej, hn, ek, b9, el, ho, em int32
	var ab, en, aT, hp, ac, ca, eo, aU, hq, ad, aV, ae, cb, ep, eq, er int32
	var hr, es, et, eu, ev, ew, cc, ex, ey, ez, eA, hs, eB, cd, eC, ht int32
	var v, E, hu, hv, hw, hx, hy, eD, hz, hA, F, hB, ce, j, hC, eE int32
	var eF, G, n, aW, hD, eG, eH, cf, cg, H, aX, ch, ci, eI, cj, aY int32
	var aZ, I, eJ, ck, hE, hF, hG, eK, a0, a1, cl, eL, hH, eM, hI, hJ int32
	var eN, eO, eP, eQ, cm, eR, eS, cn, co, eT, eU, eV, eW, r, af, J int32
	var eX, K, eY, hK, a2, eZ, cp, e0, e1, hL, e2, cq, cr, cs, e3, e4 int32
	var e5, e6, ct, e7, e8, e9, fa, cu, cv, cw, cx, cy, hM, hN, fb, hO int32
	var fc, a3, hP, hQ, hR, hS, fd, hT, hU, fe, hV, a4, ff, hW, fg, hX int32
	var fh, fi, hY, hZ, h0, fj, h1, fk, h2, fl, a5, h3, h4, h5, h6, fm int32
	var h7, h8, fn, a6, h9, ia, ib, ic, fo, id, ie, ig, ih, ii, ij, ik int32
	var fp, il, im, in, fq, fr, io, ip, iq, ir, is, fs, it, iu, ft, iv int32
	var iw, ix, iy, iz, fu, iA, iB, iC, iD, iE, iF, iG, fv, iH, iI, cz int32
	var fw, a7, iJ, a8, iK, cA, fx, a9, iL, ba, iM, cB, fy, bb, iN, bc int32
	var iO, iP, cC, fz, bd, iQ, be, iR, cD, fA, bf, iS, bg, iT, cE, fB int32
	var bh, iU, bi, iV, cF, fC, bj, iW, bk, iX, cG, fD, bl, iY, bm, iZ int32
	var cH, fE, bn, i0, bo, i1, cI, fF, bp, i2, ag, cJ, fG, bq, i3, ah int32
	var cK, fH, br, i4, ai, fI, bs, i5, i6, i7, i8, fJ, i9, ja, jb, jc int32
	var jd, je, jf, jg, jh, fK, ji, jj, f, jk, cL, jl, k, cM, w, aj int32
	var fL, fM, jm, fN, L, jn, fO, cN, jo, fP, bt, jp, jq, ak, g, jr int32
	var fQ, fR, fS, cO, fT, fU, fV, cP, fW, cQ, fX, cR, fY, fZ, x, N int32
	var bu, f0, f1, f2, cS, f3, f4, cT, bv, f5, cU, bw, bx, cV, f6, f7 int32
	var f8, f9, by, js, jt, ga, ju, O, gb, bz, jv, jw, jx, jy, gc, jz int32
	var jA, cW, jB, jC, gd, ge, jD, jE, jF, al, P, cX, gf int32
	_, _ = gE, gK
	bA = 0
	gg = m.G0
	e = gg - 16
	m.G0 = e
	if l1 != 0 {
		goto ak
	}
al:
	am = e + 4
	cY = 256
	bB = Fn27977(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = bB
	if bB == 0 {
		goto am
	}
	gj = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(gj)
	cZ = cY
an:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cZ
	c = Fn27073(m, l0, 0)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if c != 0 {
		goto ao
	}
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if bC < gl {
		goto aq
	}
	c1 = -1
ar:
	if c1 != 0 {
		goto v
	}
	Q = l0 + 268
	an = bA
as:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if gp == 0 {
		goto at
	}
	c2 = e + 4
	c3 = -1
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if c4 <= ao {
		bD = c3
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	R = 0
au:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(R+(c5+ao)))))
	if gq != 0 {
		goto av
	}
	Fn27189(m, c2)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27194(m, c2, c5+gr, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = R + ao + 1
	bD = 0
w:
	if bD != 0 {
		goto v
	}
	gs = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = Fn27955(m, i)
	a = m.M
	s = bE + 6
	S = 0
	if c == S {
		T = S
		goto f
	}
	if s == 0 {
		goto aw
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	c8 = base.I32_rem_s(c7, int32(8))
	if c8 == 0 {
		goto ax
	}
	c9 = 8 - c8
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c9 + c7
	gt = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = gt - c9
ax:
	da = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(s) <= uint32(da) {
		goto ay
	}
	if 1024 <= uint32(s) {
		goto az
	}
	ap = Fn27977(m, 2048)
	a = m.M
	if ap == 0 {
		T = S
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gy + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 2040 - s
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bE + 14
	T = 8 + ap
f:
	h = T
g:
	if h != 0 {
		goto aA
	}
aB:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	switch gB - 67 {
	case 0:
		goto aC
	default:
		bX = an
	case 13:
		goto aD
	}
x:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if bY < gF {
		goto aE
	}
	dM = -1
aF:
	if dM == 0 {
		an = bX
		goto as
	}
v:
	Fn27076(m, c)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	al = -1
	P = e
h:
	cX = P + 4
	gf = *(*int32)(unsafe.Add(a, uint32(cX)))
	if gf != 24330144 {
		goto aG
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(cX)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cX))) = 24330144
	m.G0 = P + 16
	return al
ak:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if gh != 0 {
		goto aI
	}
aJ:
	Fn27080(m, l0)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto al
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 2
	goto aJ
a:
	return 0
am:
	*(*int32)(unsafe.Add(a, uint32(am))) = 24330144
	cZ = 0
	goto an
ao:
	if l1 != 0 {
		goto aK
	}
	c0 = 6
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c0
	goto ap
aK:
	c0 = 7
	goto aL
at:
	if (base.B2i32(c == 0)|(an^-1))&1 != 0 {
		goto p
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if dN == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if bZ == 0 {
		goto p
	}
	gJ = Fn27955(m, bZ)
	a = m.M
	b0 = Fn27074(m, c, gJ+1, 0)
	a = m.M
	if b0 != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = b0
p:
	u = e + 4
	if u != 0 {
		goto aO
	}
y:
	b = e + 4
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	gN = m.G0
	d = gN - 272
	m.G0 = d
	if c == 0 {
		goto aP
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if gU == 0 {
		goto aQ
	}
	b2 = 0
	if c == b2 {
		aJ = b2
		goto z
	}
	dY = c + 132
aR:
	aI = *(*int32)(unsafe.Add(a, uint32(dY)))
	if aI == 0 {
		aJ = b2
		goto z
	}
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(aI)+4)))
	if 83 != g8 {
		dY = aI
		goto aR
	}
	aJ = aI + 5
z:
	if aJ != 0 {
		goto aS
	}
aT:
	dZ = 0
	switch dS - 2 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
		D = dS
		aO = dZ
	}
q:
	b5 = 0
	if c == b5 {
		Y = b5
		goto A
	}
	d4 = c + 132
aW:
	aP = *(*int32)(unsafe.Add(a, uint32(d4)))
	if aP == 0 {
		Y = b5
		goto A
	}
	he = int32(*(*int8)(unsafe.Add(a, uint32(aP)+4)))
	if 77 != he {
		d4 = aP
		goto aW
	}
	Y = aP + 5
A:
	if Y != 0 {
		goto aX
	}
aY:
	b6 = 0
	if c == b6 {
		Z = b6
		goto B
	}
	d6 = c + 132
aZ:
	aR = *(*int32)(unsafe.Add(a, uint32(d6)))
	if aR == 0 {
		Z = b6
		goto B
	}
	hl = int32(*(*int8)(unsafe.Add(a, uint32(aR)+4)))
	if 80 != hl {
		d6 = aR
		goto aZ
	}
	Z = aR + 5
B:
	if Z != 0 {
		goto a0
	}
	ab = 0
	if c == ab {
		ac = ab
		goto C
	}
	en = c + 132
a1:
	aT = *(*int32)(unsafe.Add(a, uint32(en)))
	if aT == 0 {
		ac = ab
		goto C
	}
	hp = int32(*(*int8)(unsafe.Add(a, uint32(aT)+4)))
	if 112 != hp {
		en = aT
		goto a1
	}
	ac = aT + 5
C:
	if ac == 0 {
		goto a2
	}
	ca = 0
	if c == ca {
		ad = ca
		goto D
	}
	eo = c + 132
a3:
	aU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aU == 0 {
		ad = ca
		goto D
	}
	hq = int32(*(*int8)(unsafe.Add(a, uint32(aU)+4)))
	if 113 != hq {
		eo = aU
		goto a3
	}
	ad = aU + 5
D:
	if D == 0 {
		goto E
	}
	if ad == 0 {
		goto E
	}
	aV = ac
F:
	ae = aV + 1
	cb = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	ep = cb & 255
	if ep == 32 {
		aV = ae
		goto F
	}
	if 4294967290 < uint32(cb-14) {
		aV = ae
		goto F
	}
	eq = 1
	switch ep - 43 {
	case 0:
		er = eq
		goto G
	default:
	case 2:
		goto a4
	}
	es = ae - 1
	et = cb
	eu = eq
a5:
	ev = 0
	ew = et - 48
	if uint32(ew) <= 9 {
		goto a6
	}
	cd = ev
a7:
	if eu != 0 {
		goto a8
	}
	eC = cd
a9:
	v = ad
	E = eC
i:
	hu = 10
	hv = Fn27190(m, b, 1)
	a = m.M
	if hv != 0 {
		goto ba
	}
bb:
	if D == 0 {
		goto j
	}
	if v == 0 {
		goto r
	}
	if E <= 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hB = Fn27955(m, v)
	a = m.M
	ce = hB + 1
	j = Fn27977(m, ce)
	a = m.M
	if j == 0 {
		goto H
	}
	if ce == 0 {
		goto H
	}
	base.MemoryCopy(m, j, v, ce)
H:
	if j == 0 {
		goto r
	}
	hC = Fn27955(m, j)
	a = m.M
	eE = hC + 1
	if 1073741823 < uint32(eE) {
		goto I
	}
	eF = eE << 2
	G = Fn27977(m, eF)
	a = m.M
	if G == 0 {
		goto I
	}
	n = Fn27977(m, eF)
	a = m.M
	if n != 0 {
		goto bc
	}
bd:
	Fn27978(m, G)
	a = m.M
I:
	Fn27978(m, j)
	a = m.M
r:
	cz = 0
	if c == cz {
		a8 = cz
		goto J
	}
	fw = c + 132
be:
	a7 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if a7 == 0 {
		a8 = cz
		goto J
	}
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(a7)+4)))
	if 68 != iJ {
		fw = a7
		goto be
	}
	a8 = a7 + 5
J:
	if a8 != 0 {
		goto bf
	}
bg:
	cA = 0
	if c == cA {
		ba = cA
		goto K
	}
	fx = c + 132
bh:
	a9 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if a9 == 0 {
		ba = cA
		goto K
	}
	iL = int32(*(*int8)(unsafe.Add(a, uint32(a9)+4)))
	if 72 != iL {
		fx = a9
		goto bh
	}
	ba = a9 + 5
K:
	if ba != 0 {
		goto bi
	}
bj:
	cB = 0
	if c == cB {
		bc = cB
		goto L
	}
	fy = c + 132
bk:
	bb = *(*int32)(unsafe.Add(a, uint32(fy)))
	if bb == 0 {
		bc = cB
		goto L
	}
	iN = int32(*(*int8)(unsafe.Add(a, uint32(bb)+4)))
	if 113 != iN {
		fy = bb
		goto bk
	}
	bc = bb + 5
L:
	if bc != 0 {
		goto bl
	}
bm:
	switch gM - 1 {
	case 0:
		goto bn
	case 1:
		goto M
	default:
	}
j:
	if aO == 0 {
		f = e
		goto b
	}
	cD = 0
	if c == cD {
		bg = cD
		goto N
	}
	fA = c + 132
bo:
	bf = *(*int32)(unsafe.Add(a, uint32(fA)))
	if bf == 0 {
		bg = cD
		goto N
	}
	iS = int32(*(*int8)(unsafe.Add(a, uint32(bf)+4)))
	if 115 != iS {
		fA = bf
		goto bo
	}
	bg = bf + 5
N:
	if bg != 0 {
		goto bp
	}
bq:
	cE = 0
	if c == cE {
		bi = cE
		goto O
	}
	fB = c + 132
br:
	bh = *(*int32)(unsafe.Add(a, uint32(fB)))
	if bh == 0 {
		bi = cE
		goto O
	}
	iU = int32(*(*int8)(unsafe.Add(a, uint32(bh)+4)))
	if 116 != iU {
		fB = bh
		goto br
	}
	bi = bh + 5
O:
	if bi != 0 {
		goto bs
	}
bt:
	cF = 0
	if c == cF {
		bk = cF
		goto P
	}
	fC = c + 132
bu:
	bj = *(*int32)(unsafe.Add(a, uint32(fC)))
	if bj == 0 {
		bk = cF
		goto P
	}
	iW = int32(*(*int8)(unsafe.Add(a, uint32(bj)+4)))
	if 99 != iW {
		fC = bj
		goto bu
	}
	bk = bj + 5
P:
	if bk != 0 {
		goto bv
	}
bw:
	cG = 0
	if c == cG {
		bm = cG
		goto Q
	}
	fD = c + 132
bx:
	bl = *(*int32)(unsafe.Add(a, uint32(fD)))
	if bl == 0 {
		bm = cG
		goto Q
	}
	iY = int32(*(*int8)(unsafe.Add(a, uint32(bl)+4)))
	if 100 != iY {
		fD = bl
		goto bx
	}
	bm = bl + 5
Q:
	if bm != 0 {
		goto by
	}
bz:
	cH = 0
	if c == cH {
		bo = cH
		goto R
	}
	fE = c + 132
bA:
	bn = *(*int32)(unsafe.Add(a, uint32(fE)))
	if bn == 0 {
		bo = cH
		goto R
	}
	i0 = int32(*(*int8)(unsafe.Add(a, uint32(bn)+4)))
	if 110 != i0 {
		fE = bn
		goto bA
	}
	bo = bn + 5
R:
	if bo != 0 {
		goto bB
	}
bC:
	cI = 0
	if c == cI {
		ag = cI
		goto S
	}
	fF = c + 132
bD:
	bp = *(*int32)(unsafe.Add(a, uint32(fF)))
	if bp == 0 {
		ag = cI
		goto S
	}
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(bp)+4)))
	if 70 != i2 {
		fF = bp
		goto bD
	}
	ag = bp + 5
S:
	cJ = 0
	if c == cJ {
		ah = cJ
		goto T
	}
	fG = c + 132
bE:
	bq = *(*int32)(unsafe.Add(a, uint32(fG)))
	if bq == 0 {
		ah = cJ
		goto T
	}
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(bq)+4)))
	if 76 != i3 {
		fG = bq
		goto bE
	}
	ah = bq + 5
T:
	cK = 0
	if c == cK {
		ai = cK
		goto U
	}
	fH = c + 132
bF:
	br = *(*int32)(unsafe.Add(a, uint32(fH)))
	if br == 0 {
		ai = cK
		goto U
	}
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(br)+4)))
	if 82 != i4 {
		fH = br
		goto bF
	}
	ai = br + 5
U:
	if ai != 0 {
		goto V
	}
	if ag != 0 {
		goto V
	}
	if ah == 0 {
		f = e
		goto b
	}
V:
	fI = 9298326
	bs = Fn27955(m, fI)
	a = m.M
	i5 = Fn27190(m, b, bs)
	a = m.M
	if i5 != 0 {
		goto bG
	}
bH:
	if ai != 0 {
		goto bI
	}
bJ:
	if ag == 0 {
		goto W
	}
	if ah == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	Fn27192(m, b, 8560941, d)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
W:
	jd = 10
	je = Fn27190(m, b, 1)
	a = m.M
	if je != 0 {
		goto bK
	}
bL:
	f = e
b:
	m.G0 = d + 272
	if l1 != 0 {
		goto bM
	}
	cW = 0
	if c == cW {
		al = cW
		P = f
		goto h
	}
	jB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if jC != 0 {
		goto bN
	}
	gd = 9301590
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ge != 0 {
		goto bP
	}
bQ:
	Fn27076(m, c)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	al = cW
	P = f
	goto h
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = bC + 1
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+bC))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(gn)
	c1 = 0
	goto ar
av:
	c6 = R + 1
	if c4-ao != c6 {
		R = c6
		goto au
	}
	bD = c3
	goto w
aw:
	h = c + 140
	goto g
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = da - s
	db = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = db + s
	gu = *(*int32)(unsafe.Add(a, uint32(c)+144))
	h = db + gu
	goto g
az:
	if 4294967287 < uint32(s) {
		T = S
		goto f
	}
	dc = bE + 14
	y = Fn27977(m, dc)
	a = m.M
	if y == 0 {
		T = S
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gv + dc
	dd = y + 8
	bF = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bF == 0 {
		de = 0
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = de
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = y
		*(*int32)(unsafe.Add(a, uint32(y))) = de
		h = dd
		goto g
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gw
	*(*int32)(unsafe.Add(a, uint32(bF))) = y
	h = dd
	goto g
aA:
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(gs)
	aq = h + 5
	if (i^aq)&3 != 0 {
		goto bR
	}
	if i&3 == 0 {
		t = i
		z = aq
		goto k
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(df)
	if df == 0 {
		goto c
	}
	dg = h + 6
	bG = i + 1
	if bG&3 == 0 {
		goto bS
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(dh)
	if dh == 0 {
		goto c
	}
	di = h + 7
	bH = i + 2
	if bH&3 == 0 {
		goto bT
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dj)
	if dj == 0 {
		goto c
	}
	dk = 3
	dl = h + 8
	bI = i + dk
	if bI&dk == 0 {
		goto bU
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(dm)
	if dm == 0 {
		goto c
	}
	t = i + 4
	z = h + 9
k:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	dn = -2139062144
	if (16843008-ar|ar)&dn != dn {
		bL = t
		at = ar
		au = z
		goto X
	}
	do = t
	dp = ar
	bJ = z
bV:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dp
	dq = 4
	dr = bJ + dq
	bK = do + dq
	as = *(*int32)(unsafe.Add(a, uint32(bK)))
	ds = -2139062144
	if (16843008-as|as)&ds == ds {
		do = bK
		dp = as
		bJ = dr
		goto bV
	}
	bL = bK
	at = as
	au = dr
X:
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(at)
	if at&255 == 0 {
		goto c
	}
	bM = bL + 1
	dt = au
bW:
	du = 1
	dv = dt + du
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(dw)
	if dw != 0 {
		bM = bM + du
		dt = dv
		goto bW
	}
c:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(h))) = gA
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h
	goto aB
bR:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bL = i
	at = gz
	au = aq
	goto X
bS:
	t = bG
	z = dg
	goto k
bT:
	t = bH
	z = di
	goto k
bU:
	t = bI
	z = dl
	goto k
aD:
	bX = 1
	goto x
aC:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = 5
	if (Q^l)&3 != 0 {
		goto bX
	}
	if l&3 == 0 {
		goto bY
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(dx)
	if dx == 0 {
		goto bZ
	}
	bO = l0 + 269
	dy = 4
	av = l + 1
	if av&3 == 0 {
		p = bO
		o = av
		q = dy
		U = 1
		goto l
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(dz)
	if dz == 0 {
		A = bO
		B = av
		C = dy
		goto d
	}
	bP = l0 + 270
	bQ = 3
	aw = l + 2
	if aw&bQ == 0 {
		p = bP
		o = aw
		q = bQ
		U = 1
		goto l
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(dA)
	if dA == 0 {
		A = bP
		B = aw
		C = bQ
		goto d
	}
	dB = 3
	bR = l0 + 271
	dC = 2
	ax = l + dB
	if ax&dB == 0 {
		p = bR
		o = ax
		q = dC
		U = 1
		goto l
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(dD)
	if dD == 0 {
		A = bR
		B = ax
		C = dC
		goto d
	}
	p = l0 + 272
	o = l + 4
	q = 1
	U = 1
l:
	if U == 0 {
		aC = p
		aD = o
		goto s
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gC == 0 {
		V = p
		W = o
		X = q
		goto t
	}
	if uint32(q) < 4 {
		V = p
		W = o
		X = q
		goto t
	}
	ay = p
	az = o
	bS = q
b0:
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	dE = -2139062144
	if (16843008-bT|bT)&dE != dE {
		A = ay
		B = az
		C = bS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bT
	bU = 4
	dF = ay + bU
	dG = az + bU
	bV = bS - bU
	if 3 < uint32(bV) {
		ay = dF
		az = dG
		bS = bV
		goto b0
	}
	V = dF
	W = dG
	X = bV
t:
	if X == 0 {
		aC = V
		aD = W
		goto s
	}
	A = V
	B = W
	C = X
d:
	aA = A
	aB = B
	dH = C
b1:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(dI)
	if dI == 0 {
		aC = aA
		aD = aB
		goto s
	}
	bW = 1
	dJ = aA + bW
	dK = aB + bW
	dL = dH - bW
	if dL != 0 {
		aA = dJ
		aB = dK
		dH = dL
		goto b1
	}
	aC = dJ
	aD = dK
s:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(gD)
	gE = Fn27955(m, aD)
	a = m.M
	bX = an
	goto x
bX:
	V = Q
	W = l
	X = bN
	goto t
bY:
	p = Q
	o = l
	q = bN
	U = 1
	goto l
bZ:
	A = Q
	B = l
	C = bN
	goto d
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = bY + 1
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+bY))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(gH)
	dM = 0
	goto aF
aM:
	gK = Fn27949(m, b0, bZ)
	a = m.M
	goto aN
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if dO != 24330144 {
		goto b2
	}
	dQ = 256
	b1 = Fn27977(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 == 0 {
		goto b3
	}
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(gL)
	dR = dQ
b4:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dR
	goto y
b2:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dP
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(dP)
	goto y
b3:
	*(*int32)(unsafe.Add(a, uint32(u))) = 24330144
	dR = 0
	goto b4
aP:
	dT = 9301590
	aE = Fn27955(m, dT)
	a = m.M
	gO = Fn27190(m, b, aE)
	a = m.M
	if gO != 0 {
		goto b5
	}
b6:
	f = e
	goto b
b5:
	if aE != 0 {
		goto b7
	}
b8:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dU = gR + aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	gS = *(*int32)(unsafe.Add(a, uint32(b)))
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(gS+dU))) = uint8(gT)
	goto b6
b7:
	gP = *(*int32)(unsafe.Add(a, uint32(b)))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, gP+gQ, dT, aE)
	goto b8
aQ:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aF == 0 {
		goto Y
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gV == 0 {
		goto Y
	}
	aG = Fn27955(m, aF)
	a = m.M
	gW = Fn27190(m, b, aG)
	a = m.M
	if gW != 0 {
		goto b9
	}
ca:
	f = e
	goto b
Y:
	dW = 9321219
	aH = Fn27955(m, dW)
	a = m.M
	g2 = Fn27190(m, b, aH)
	a = m.M
	if g2 != 0 {
		goto cb
	}
cc:
	f = e
	goto b
b9:
	if aG != 0 {
		goto cd
	}
ce:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dV = gZ + aG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	g0 = *(*int32)(unsafe.Add(a, uint32(b)))
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(g0+dV))) = uint8(g1)
	goto ca
cd:
	gX = *(*int32)(unsafe.Add(a, uint32(b)))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, gX+gY, aF, aG)
	goto ce
cb:
	if aH != 0 {
		goto cf
	}
cg:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = g5 + aH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	g6 = *(*int32)(unsafe.Add(a, uint32(b)))
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g6+dX))) = uint8(g7)
	goto cc
cf:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, g3+g4, dW, aH)
	goto cg
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = aJ
	Fn27192(m, b, 9298320, d+256)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto aT
aU:
	d1 = 2
	d2 = 1
	b4 = 0
	if c == b4 {
		aN = b4
		goto Z
	}
	d3 = c + 132
ch:
	aM = *(*int32)(unsafe.Add(a, uint32(d3)))
	if aM == 0 {
		aN = b4
		goto Z
	}
	hc = int32(*(*int8)(unsafe.Add(a, uint32(aM)+4)))
	if 67 != hc {
		d3 = aM
		goto ch
	}
	aN = aM + 5
Z:
	if aN == 0 {
		D = d1
		aO = d2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = aN
	Fn27192(m, b, 9295799, d+240)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	D = d1
	aO = d2
	goto q
aV:
	b3 = 0
	if c == b3 {
		aL = b3
		goto aa
	}
	d0 = c + 132
ci:
	aK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if aK == 0 {
		aL = b3
		goto aa
	}
	ha = int32(*(*int8)(unsafe.Add(a, uint32(aK)+4)))
	if 67 != ha {
		d0 = aK
		goto ci
	}
	aL = aK + 5
aa:
	if aL == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = aL
	Fn27192(m, b, 9313814, d+224)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	f = e
	goto b
cj:
	D = 0
	aO = dZ
	goto q
aX:
	aQ = Fn27955(m, Y)
	a = m.M
	hf = Fn27190(m, b, aQ)
	a = m.M
	if hf != 0 {
		goto ck
	}
cl:
	goto aY
ck:
	if aQ != 0 {
		goto cm
	}
cn:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = hi + aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d5
	hj = *(*int32)(unsafe.Add(a, uint32(b)))
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(hj+d5))) = uint8(hk)
	goto cl
cm:
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, hg+hh, Y, aQ)
	goto cn
a0:
	if D == 0 {
		goto ab
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if d7 == 0 {
		goto ab
	}
	aS = Z
ac:
	aa = aS + 1
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	d8 = b7 & 255
	if d8 == 32 {
		aS = aa
		goto ac
	}
	if 4294967290 < uint32(b7-14) {
		aS = aa
		goto ac
	}
	d9 = 1
	switch d8 - 43 {
	case 0:
		ea = d9
		goto ad
	default:
	case 2:
		goto co
	}
	eb = aa - 1
	ec = b7
	ed = d9
cp:
	ee = 0
	ef = ec - 48
	if uint32(ef) <= 9 {
		goto cq
	}
	b9 = ee
cr:
	if ed != 0 {
		goto cs
	}
	el = b9
ct:
	v = d7
	E = el
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = Z
	Fn27192(m, b, 8565124, d+208)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	em = 0
	v = em
	E = em
	goto i
ad:
	hm = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	eb = aa
	ec = hm
	ed = ea
	goto cp
co:
	ea = 0
	goto ad
cq:
	b8 = eb + 1
	eg = ef
	eh = ee
cu:
	ei = 10
	ej = eh*ei - eg
	hn = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	ek = hn - 48
	if uint32(ek) < uint32(ei) {
		b8 = b8 + 1
		eg = ek
		eh = ej
		goto cu
	}
	b9 = ej
	goto cr
cs:
	el = 0 - b9
	goto ct
a2:
	v = 0
	E = ab
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ac
	Fn27192(m, b, 8565124, d+192)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	v = ad
	E = ab
	goto i
G:
	hr = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	es = ae
	et = hr
	eu = er
	goto a5
a4:
	er = 0
	goto G
a6:
	cc = es + 1
	ex = ew
	ey = ev
cv:
	ez = 10
	eA = ey*ez - ex
	hs = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	eB = hs - 48
	if uint32(eB) < uint32(ez) {
		cc = cc + 1
		ex = eB
		ey = eA
		goto cv
	}
	cd = eA
	goto a7
a8:
	eC = 0 - cd
	goto a9
ba:
	hw = *(*int32)(unsafe.Add(a, uint32(b)))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(hw+hx))) = uint8(hu)
	hy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = hy + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	hz = *(*int32)(unsafe.Add(a, uint32(b)))
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(hz+eD))) = uint8(hA)
	goto bb
bc:
	aW = E - 1
	if uint32(F) <= 41 {
		goto cw
	}
	eG = 1
cx:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eH == 0 {
		goto cy
	}
	cg = 0
	H = cg
	aX = cg
	ch = cg
	ci = n
	eI = eH
	cj = G - 4
	aY = j
	aZ = bA
	I = 1
cz:
	*(*int32)(unsafe.Add(a, uint32(ci))) = aX
	eJ = cj + 4
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ch
	ck = eI & 255
	if ck == 9 {
		goto cA
	}
	switch ck - 10 {
	case 0, 3:
		goto cB
	default:
		a0 = aZ
		a1 = I
	}
ae:
	cl = 1
	if eG != cl {
		goto cC
	}
	eN = cl
	eO = cl
cD:
	eP = H + 1
	eQ = aX + eO
	cm = ch + eN
	eR = j + cm
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if eS != 0 {
		H = eP
		aX = eQ
		ch = cm
		ci = ci + 4
		eI = eS
		cj = eJ
		aY = eR
		aZ = a0
		I = a1
		goto cz
	}
	cn = eP
	co = eQ
	eT = cm
	eU = a0
	eV = a1
cE:
	eW = cn << 2
	*(*int32)(unsafe.Add(a, uint32(n+eW))) = co
	*(*int32)(unsafe.Add(a, uint32(eW+G))) = eT
	r = cn
	af = co
	J = eU
	eX = eV
cF:
	if aW <= r {
		goto cG
	}
cH:
	Fn27978(m, n)
	a = m.M
	goto bd
cw:
	hD = *(*int32)(unsafe.Add(a, uint32(F*28)+uint32(_consts[172])))
	eG = hD
	goto cx
cy:
	cf = 0
	cn = cf
	co = cf
	eT = cf
	eU = bA
	eV = 1
	goto cE
cA:
	hE = 32
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(hE)
	a0 = aZ
	a1 = I
	goto ae
cB:
	if aW <= H {
		r = H
		af = aX
		J = aZ
		eX = I
		goto cF
	}
	if ck == 13 {
		goto af
	}
	if H == 0 {
		goto af
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cj)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(j+hF))))
	if hG == 13 {
		eK = I
		goto cI
	}
af:
	eK = I + 1
cI:
	a0 = H + 1
	a1 = eK
	goto ae
cC:
	eL = Fn27289(m, F, aY)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if eL <= 1 {
		goto cJ
	}
	eM = eL
cK:
	hI = Fn27165(m, aY, F)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	eN = hI
	eO = eM
	goto cD
cJ:
	eM = 1
	goto cK
cG:
	K = *(*int32)(unsafe.Add(a, uint32(n+J<<2)))
	if af-K < 61 {
		goto cL
	}
	hK = *(*int32)(unsafe.Add(a, uint32(n+aW<<2)))
	a2 = hK + 10
	if a2 <= K+60 {
		goto cM
	}
	if af <= a2 {
		goto cN
	}
	e2 = r
	cq = r<<2 + n - 4
cO:
	cr = e2 - 1
	cs = *(*int32)(unsafe.Add(a, uint32(cq)))
	if a2 < cs {
		e2 = cr
		cq = cq - 4
		goto cO
	}
	if 61 <= cs-K {
		e5 = cr
		e6 = cs
		goto ag
	}
	e3 = cr
	e4 = 1
cP:
	cu = e3
	cv = K
	cw = e4
	cx = 0
	cy = J
ah:
	hM = *(*int32)(unsafe.Add(a, uint32(G+cu<<2)))
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(j+hM))) = uint8(hN)
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = eX
	Fn27192(m, b, 9297324, d+176)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if cx != 0 {
		goto cQ
	}
cR:
	fe = 0
	hV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fb) < uint32(hV) {
		goto cS
	}
	fk = fe
cT:
	h2 = *(*int32)(unsafe.Add(a, uint32(G+cy<<2)))
	fl = j + h2
	a5 = Fn27955(m, fl)
	a = m.M
	h3 = Fn27190(m, b, a5)
	a = m.M
	if h3 != 0 {
		goto cU
	}
cV:
	if cw != 0 {
		goto cW
	}
cX:
	ig = 10
	ih = Fn27190(m, b, 1)
	a = m.M
	if ih != 0 {
		goto cY
	}
cZ:
	in = *(*int32)(unsafe.Add(a, uint32(n+aW<<2)))
	fq = in + fk - cv
	if 0 < fq {
		goto c0
	}
c1:
	iv = 94
	iw = Fn27190(m, b, 1)
	a = m.M
	if iw != 0 {
		goto c2
	}
c3:
	iC = 10
	iD = Fn27190(m, b, 1)
	a = m.M
	if iD != 0 {
		goto c4
	}
c5:
	goto cH
cL:
	eY = 0
	cu = r
	cv = K
	cw = eY
	cx = eY
	cy = J
	goto ah
ag:
	ct = J<<2 + n + 4
	e7 = J
c6:
	e8 = 1
	e9 = e7 + e8
	fa = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 60 < e6-fa {
		ct = ct + 4
		e7 = e9
		goto c6
	}
	cu = e5
	cv = fa
	cw = base.B2i32(a2 < af)
	cx = e8
	cy = e9
	goto ah
cM:
	eZ = 1
	cp = n + r<<2
	e0 = r + eZ
c7:
	e1 = e0 - 1
	hL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 60 < hL-K {
		cp = cp - 4
		e0 = e1
		goto c7
	}
	e3 = e1
	e4 = eZ
	goto cP
cN:
	e5 = r
	e6 = af
	goto ag
cQ:
	fc = 9224904
	a3 = Fn27955(m, fc)
	a = m.M
	hP = Fn27190(m, b, a3)
	a = m.M
	if hP != 0 {
		goto c8
	}
c9:
	goto cR
c8:
	if a3 != 0 {
		goto da
	}
db:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = hS + a3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	hT = *(*int32)(unsafe.Add(a, uint32(b)))
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(hT+fd))) = uint8(hU)
	goto c9
da:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, hQ+hR, fc, a3)
	goto db
cS:
	a4 = fb
	ff = fe
dc:
	hW = *(*int32)(unsafe.Add(a, uint32(b)))
	fg = Fn27289(m, F, hW+a4)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if fg <= 1 {
		goto dd
	}
	fh = fg
de:
	fi = fh + ff
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	hZ = Fn27165(m, hY+a4, F)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	fj = hZ + a4
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fj) < uint32(h1) {
		a4 = fj
		ff = fi
		goto dc
	}
	fk = fi
	goto cT
dd:
	fh = 1
	goto de
cU:
	if a5 != 0 {
		goto df
	}
dg:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = h6 + a5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fm
	h7 = *(*int32)(unsafe.Add(a, uint32(b)))
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h7+fm))) = uint8(h8)
	goto cV
df:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, h4+h5, fl, a5)
	goto dg
cW:
	fn = 9224904
	a6 = Fn27955(m, fn)
	a = m.M
	h9 = Fn27190(m, b, a6)
	a = m.M
	if h9 != 0 {
		goto dh
	}
di:
	goto cX
dh:
	if a6 != 0 {
		goto dj
	}
dk:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fo = ic + a6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(id+fo))) = uint8(ie)
	goto di
dj:
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, ia+ib, fn, a6)
	goto dk
cY:
	ii = *(*int32)(unsafe.Add(a, uint32(b)))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(ii+ij))) = uint8(ig)
	ik = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fp = ik + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fp
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	im = 0
	*(*uint8)(unsafe.Add(a, uint32(il+fp))) = uint8(im)
	goto cZ
c0:
	fr = fq
dl:
	io = 32
	ip = Fn27190(m, b, 1)
	a = m.M
	if ip != 0 {
		goto dm
	}
dn:
	ft = fr - 1
	if ft != 0 {
		fr = ft
		goto dl
	}
	goto c1
dm:
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(iq+ir))) = uint8(io)
	is = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = is + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	iu = 0
	*(*uint8)(unsafe.Add(a, uint32(it+fs))) = uint8(iu)
	goto dn
c2:
	ix = *(*int32)(unsafe.Add(a, uint32(b)))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(ix+iy))) = uint8(iv)
	iz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = iz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	iA = *(*int32)(unsafe.Add(a, uint32(b)))
	iB = 0
	*(*uint8)(unsafe.Add(a, uint32(iA+fu))) = uint8(iB)
	goto c3
c4:
	iE = *(*int32)(unsafe.Add(a, uint32(b)))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(iE+iF))) = uint8(iC)
	iG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = iG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	iH = *(*int32)(unsafe.Add(a, uint32(b)))
	iI = 0
	*(*uint8)(unsafe.Add(a, uint32(iH+fv))) = uint8(iI)
	goto c5
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = a8
	Fn27192(m, b, 9313666, d+160)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ba
	Fn27192(m, b, 9313655, d+144)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bc
	Fn27192(m, b, 9313629, d+128)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bm
M:
	cC = 0
	if c == cC {
		be = cC
		goto ai
	}
	fz = c + 132
do:
	bd = *(*int32)(unsafe.Add(a, uint32(fz)))
	if bd == 0 {
		be = cC
		goto ai
	}
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(bd)+4)))
	if 87 != iQ {
		fz = bd
		goto do
	}
	be = bd + 5
ai:
	if be == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = be
	Fn27192(m, b, 9313641, d+112)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto j
bn:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iP != 7 {
		goto j
	}
	goto M
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bg
	Fn27192(m, b, 9313756, d+96)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto bq
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bi
	Fn27192(m, b, 9313739, d+80)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bk
	Fn27192(m, b, 9313701, d - -64)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bm
	Fn27192(m, b, 9313719, d+48)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto bz
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bo
	Fn27192(m, b, 9313679, d+32)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto bC
bG:
	if bs != 0 {
		goto dp
	}
dq:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fJ = i8 + bs
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fJ
	i9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ja = 0
	*(*uint8)(unsafe.Add(a, uint32(i9+fJ))) = uint8(ja)
	goto bH
dp:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, i6+i7, fI, bs)
	goto dq
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	Fn27192(m, b, 9297771, d+16)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto bJ
bK:
	jf = *(*int32)(unsafe.Add(a, uint32(b)))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(jf+jg))) = uint8(jd)
	jh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fK = jh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fK
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	jj = 0
	*(*uint8)(unsafe.Add(a, uint32(ji+fK))) = uint8(jj)
	goto bL
bM:
	Fn27080(m, l0)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if c != 0 {
		goto dr
	}
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(js)
ds:
	jt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if jt == 0 {
		goto dt
	}
	O = l0 + 724
	gb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = Fn27955(m, gb)
	a = m.M
	jv = Fn27190(m, O, bz)
	a = m.M
	if jv != 0 {
		goto du
	}
dv:
	al = 0
	P = f
	goto h
dr:
	cL = f + 4
	if c != 0 {
		goto dw
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = c
	goto ds
dw:
	if cL == 0 {
		by = 9301590
		goto u
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if jl == 0 {
		by = 9301590
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = Fn27955(m, k)
	a = m.M
	w = cM + 1
	aj = 0
	if c == aj {
		ak = aj
		goto m
	}
	if w == 0 {
		goto dy
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(w) <= uint32(fL) {
		goto dz
	}
	if 1024 <= uint32(w) {
		goto dA
	}
	bt = Fn27977(m, 2048)
	a = m.M
	if bt == 0 {
		ak = aj
		goto m
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jq + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 2044 - w
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cM + 5
	ak = 4 + bt
m:
	g = ak
n:
	if g == 0 {
		by = 9301590
		goto u
	}
	if (k^g)&3 != 0 {
		goto dB
	}
	if k&3 == 0 {
		x = k
		N = g
		goto o
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fQ)
	if fQ == 0 {
		goto e
	}
	fR = 1
	fS = g + fR
	cO = k + fR
	if cO&3 == 0 {
		goto dC
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(fT)
	if fT == 0 {
		goto e
	}
	fU = 2
	fV = g + fU
	cP = k + fU
	if cP&3 == 0 {
		goto dD
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(fW)
	if fW == 0 {
		goto e
	}
	cQ = 3
	fX = g + cQ
	cR = k + cQ
	if cR&cQ == 0 {
		goto dE
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(fY)
	if fY == 0 {
		goto e
	}
	fZ = 4
	x = k + fZ
	N = g + fZ
o:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	f0 = -2139062144
	if (16843008-bu|bu)&f0 != f0 {
		cU = x
		bw = bu
		bx = N
		goto aj
	}
	f1 = x
	f2 = bu
	cS = N
dF:
	*(*int32)(unsafe.Add(a, uint32(cS))) = f2
	f3 = 4
	f4 = cS + f3
	cT = f1 + f3
	bv = *(*int32)(unsafe.Add(a, uint32(cT)))
	f5 = -2139062144
	if (16843008-bv|bv)&f5 == f5 {
		f1 = cT
		f2 = bv
		cS = f4
		goto dF
	}
	cU = cT
	bw = bv
	bx = f4
aj:
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(bw)
	if bw&255 == 0 {
		goto e
	}
	cV = cU + 1
	f6 = bx
dG:
	f7 = 1
	f8 = f6 + f7
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(f9)
	if f9 != 0 {
		cV = cV + f7
		f6 = f8
		goto dG
	}
e:
	by = g
u:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = by
	goto dx
dy:
	g = c + 140
	goto n
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fL - w
	fM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fM + w
	jm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	g = fM + jm
	goto n
dA:
	if 4294967287 < uint32(w) {
		ak = aj
		goto m
	}
	fN = cM + 9
	L = Fn27977(m, fN)
	a = m.M
	if L == 0 {
		ak = aj
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jn + fN
	fO = L + 8
	cN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cN == 0 {
		fP = 0
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = fP
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = L
		*(*int32)(unsafe.Add(a, uint32(L))) = fP
		g = fO
		goto n
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = jo
	*(*int32)(unsafe.Add(a, uint32(cN))) = L
	g = fO
	goto n
dB:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cU = k
	bw = jr
	bx = g
	goto aj
dC:
	x = cO
	N = fS
	goto o
dD:
	x = cP
	N = fV
	goto o
dE:
	x = cR
	N = fX
	goto o
dt:
	ga = 0
	Fn27161(m, l0, 8397341, ga)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	al = ga
	P = f
	goto h
du:
	if bz != 0 {
		goto dH
	}
dI:
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gc = jy + bz
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = gc
	jz = *(*int32)(unsafe.Add(a, uint32(O)))
	jA = 0
	*(*uint8)(unsafe.Add(a, uint32(jz+gc))) = uint8(jA)
	goto dv
dH:
	jw = *(*int32)(unsafe.Add(a, uint32(O)))
	jx = *(*int32)(unsafe.Add(a, uint32(O)+4))
	base.MemoryCopy(m, jw+jx, gb, bz)
	goto dI
bN:
	gd = jB
	goto bO
bP:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.T0[ge].(func(*base.Module, int32, int32))(m, jD, c)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto bQ
aG:
	Fn27978(m, gf)
	a = m.M
	goto aH
}
func Fn27206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, bb, c, d, bc, bd, q, be, bf, ad, bg, ae, bh, A, u, bi int32
	var B, v, w, bj, af, bk, ag, bl, bm, C, ah, ai, D, E, x, aj int32
	var F, bn, ak, bo, bp, G, al, am, bq, H, r, I, an, br, bs, ao int32
	var bt, bu, bv, ap, bw, J, s, bx, by, bz, bA, bB, K, g, bC, L int32
	var l, aq, N, bD, ar, bE, b, bF, bG, bH, bI, i, as, O, bJ, at int32
	var P, bK, au, bL, bM, bN, bO, bP, bQ, bR, bS, y, bT, bU, bV, bW int32
	var av, Q, j, bX, aw, ax, bY, e, ay, k, az, aA, aB, R, bZ, aC int32
	var n, aD, S, b0, aE, b1, aF, b2, b3, b4, b5, b6, b7, aG, b8, b9 int32
	var ca, aH, cb, cc, cd, aI, ce, cf, cg, aJ, ch, ci, cj, aK, ck, cl int32
	var cm, aL, cn, co, cp, aM, cq, cr, cs, aN, ct, cu, cv, aO, cw, cx int32
	var cy, aP, cz, z, cA, cB, aQ, T, cC, cD, h, U, cE, aR, aS, cF int32
	var cG, aT, cH, cI, aU, cJ, cK, cL, cM, aV, cN, V, aW, cO, cP, cQ int32
	var aX, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aY, aZ, c0, c1, a0, c2 int32
	var c3, a1, c4, c5, c6, c7, a2, c8, W, a3, c9, da, db, a4, dc, dd int32
	var de, df, dg, dh, di, dj, dk, a5, X, t, dl, a6, dm, dn, do, Y int32
	var Z, dp, dq, dr, ds, dt, du, a7, dv, aa, a8, dw, dx, dy, o, dz int32
	var dA, dB, ab, dC, dD, dE, dF, dG, dH, dI, dJ, a9, ba, dK, f int32
	var p int64
	ac = 0
	bb = m.G0
	c = bb - 160
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ac
	*(*int32)(unsafe.Add(a, uint32(l5))) = ac
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bc {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
	}
	Fn27161(m, d, 8788989, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = c + 160
	return f
m:
	Fn27161(m, d, ba, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	f = 1
	goto b
n:
	Fn27161(m, d, 8686362, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(a9)
	f = a9
	goto b
e:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn27978(m, dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Fn27978(m, dA)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Fn27978(m, dB)
	a = m.M
	ab = 1
	if o == 0 {
		f = ab
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if dC != 0 {
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+504))
	if dD == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	f = 3
	goto b
o:
	o = 0
	goto e
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a7 == 0 {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if dv != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
p:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aa == 0 {
		goto K
	}
	dx = Fn27948(m, aa, 8686249)
	a = m.M
	if dx == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	Fn27161(m, d, 8572819, c+16)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto o
G:
	Fn27161(m, d, 8589019, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	f = 1
	goto b
F:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if dr != 0 {
		goto n
	}
	Fn27161(m, d, 8686462, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f = 1
	goto b
E:
	if l1 != 0 {
		goto M
	}
	ap = 9355701
	bw = Fn27955(m, ap)
	a = m.M
	J = bw + 1
	s = Fn27977(m, J)
	a = m.M
	if s == 0 {
		goto q
	}
	if J == 0 {
		goto q
	}
	base.MemoryCopy(m, s, ap, J)
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	if s == 0 {
		goto N
	}
	by = Fn27955(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5))) = by
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = p
	bz = Fn27955(m, l2)
	a = m.M
	if bz != l3 {
		goto O
	}
	bA = Fn27290(m, 6, l2, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != l3 {
		goto P
	}
	K = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(68)))
	g = Fn27977(m, K)
	a = m.M
	if g == 0 {
		goto g
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if bC&3 == 0 {
		goto g
	}
	if K == 0 {
		goto g
	}
	base.MemoryFill(m, g, int32(0), K)
g:
	if g != 0 {
		goto Q
	}
	b = 25708988
R:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bF == 1 {
		goto S
	}
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI&-5 | 4
U:
	i = c + 80 | 4
	as = 256
	O = Fn27977(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		goto V
	}
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bJ)
	at = as
W:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 18279
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 18280
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 18281
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 18282
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 18283
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 18284
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 80
	P = c + 120
	if b == 25708988 {
		j = 16
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bK != 0 {
		j = 2
		goto h
	}
	au = Fn27226(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if au != 0 {
		Q = au
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bM - 3 {
	case 0:
		goto X
	default:
	case 2:
		goto Y
	}
	bR = Fn27229(m, b, P)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = bR
s:
	if y != 0 {
		Q = y
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bT == 12 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bW != 0 {
		goto aa
	}
	av = 11
ab:
	Q = av
r:
	j = Q
h:
	if j == 0 {
		goto t
	}
	if j == 23 {
		goto ac
	}
	bY = m.G0
	e = bY - 192
	m.G0 = e
	ay = 8397341
	if j == 16 {
		h = ay
		goto c
	}
	if b == 25708988 {
		h = ay
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k != 0 {
		goto ad
	}
	n = Fn27977(m, 12)
	a = m.M
	if n != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
ag:
	switch j - 2 {
	case 0:
		goto ah
	case 1:
		h = 9224701
		goto c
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
	case 8:
		goto ao
	case 9:
		goto ap
	case 10:
		goto aq
	case 11:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	default:
	case 15:
		goto au
	case 16:
		goto av
	case 17:
		goto aw
	case 19:
		goto ax
	case 20:
		goto ay
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto az
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cA != 0 {
		T = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	Fn27192(m, z, 8960912, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ != 0 {
		T = aQ
		goto u
	}
	h = 8646383
c:
	m.G0 = e + 192
	if h == 0 {
		goto t
	}
	U = h
v:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	Fn27161(m, d, 8573596, c - -64)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR != 24330144 {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 24330144
	aS = 0
	if b == aS {
		goto i
	}
	if b == 25708988 {
		goto i
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cF&2 != 0 {
		goto aC
	}
aD:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT != 0 {
		goto aE
	}
aF:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cH == 1 {
		goto aG
	}
aH:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cZ&1 != 0 {
		goto aI
	}
	base.MemoryFill(m, b, int32(0), int32(68))
i:
	goto o
D:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if bd != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if q == 0 {
		w = 8483018
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if be == 0 {
		w = 8483018
		goto k
	}
	bf = Fn27963(m, q, 9212478)
	a = m.M
	if bf != 0 {
		goto aJ
	}
	bi = Fn27955(m, q)
	a = m.M
	B = bi + 1
	v = Fn27977(m, B)
	a = m.M
	if v == 0 {
		goto w
	}
	if B == 0 {
		goto w
	}
	base.MemoryCopy(m, v, q, B)
w:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = v
	if v != 0 {
		goto j
	}
	w = 8397341
k:
	Fn27161(m, d, w, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	f = 1
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if af != 0 {
		goto aK
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if bk == 0 {
		goto aL
	}
	bl = Fn27208(m, d, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto aM
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if C != 0 {
		goto aN
	}
	ah = 9355702
aO:
	if C != 0 {
		goto aP
	}
	ai = 9355702
aQ:
	D = ah
	E = ai
x:
	x = c + 120
	aj = 256
	F = Fn27977(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	if F == 0 {
		goto aR
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bn)
	ak = aj
aS:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	Fn27192(m, c+120, 9355687, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if bp == 0 {
		goto aT
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bq = Fn27955(m, am)
	a = m.M
	H = bq + 1
	r = Fn27977(m, H)
	a = m.M
	if r == 0 {
		goto y
	}
	if H == 0 {
		goto y
	}
	base.MemoryCopy(m, r, am, H)
y:
	I = c + 120
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if an != 24330144 {
		goto aU
	}
aV:
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = 24330144
	if r != 0 {
		goto aW
	}
aX:
	Fn27161(m, d, 8397341, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto b
aJ:
	ad = Fn27207(m, d, q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ad
	if ad == 0 {
		goto aY
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+188))
	bh = Fn27955(m, ae)
	a = m.M
	A = bh + 1
	u = Fn27977(m, A)
	a = m.M
	if u == 0 {
		goto z
	}
	if A == 0 {
		goto z
	}
	base.MemoryCopy(m, u, ae, A)
z:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = u
	if u != 0 {
		goto j
	}
	w = 8397341
	goto k
a:
	return 0
aY:
	f = 1
	goto b
aK:
	D = 9291424
	E = af
	goto x
aL:
	ag = 9355702
	D = ag
	E = ag
	goto x
aM:
	f = 1
	goto b
aN:
	ah = 9291424
	goto aO
aP:
	ai = C
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(x))) = 24330144
	ak = 0
	goto aS
aW:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	bs = Fn27955(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5))) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ao = 2
	bt = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if bt == 0 {
		f = ao
		goto b
	}
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+500)) = uint8(bu)
	f = ao
	goto b
aT:
	G = c + 120
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if al != 24330144 {
		goto aZ
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = 24330144
	goto aX
aZ:
	Fn27978(m, al)
	a = m.M
	goto a0
aU:
	Fn27978(m, an)
	a = m.M
	goto aV
M:
	Fn27161(m, d, 8996969, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	f = 1
	goto b
N:
	Fn27161(m, d, 8397341, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	f = 1
	goto b
O:
	ba = 8933302
	goto m
P:
	ba = 9164271
	goto m
Q:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	l = Fn27977(m, 12)
	a = m.M
	if l != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = l
	bE = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bE | 2
	b = g
	goto R
a1:
	aq = 256
	N = Fn27977(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N == 0 {
		goto a3
	}
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bD)
	ar = aq
a4:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(l))) = 24330144
	ar = 0
	goto a4
S:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bH != 0 {
		goto U
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(i))) = 24330144
	at = 0
	goto W
t:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if aY != 24330144 {
		goto a5
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 24330144
	aZ = 0
	if b == aZ {
		goto l
	}
	if b == 25708988 {
		goto l
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if c0&2 != 0 {
		goto a7
	}
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a0 != 0 {
		goto a9
	}
ba:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c2 == 1 {
		goto bb
	}
bc:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if dk&1 != 0 {
		goto bd
	}
	base.MemoryFill(m, b, int32(0), int32(68))
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if a5 == 0 {
		goto f
	}
	X = 0
	t = Fn27207(m, d, a5)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if t == 0 {
		o = X
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	dm = Fn27948(m, a6, t)
	a = m.M
	if dm != 0 {
		goto be
	}
	Fn27978(m, t)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if Z == 0 {
		goto bf
	}
	dp = Fn27948(m, Z, Y)
	a = m.M
	if dp == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	Fn27161(m, d, 9233503, c+32)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	o = X
	goto e
Y:
	bP = Fn27228(m, b, P)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	y = bP
	goto s
X:
	bN = Fn27227(m, b, P)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	y = bN
	goto s
Z:
	bU = Fn27226(m, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	j = bU
	goto h
aa:
	av = 9
	goto ab
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bX == 0 {
		goto bg
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aw != 0 {
		goto bh
	}
	ax = 9138452
bi:
	U = ax
	goto v
bg:
	U = 8397341
	goto v
bh:
	ax = aw
	goto bi
ad:
	if k != 0 {
		goto bj
	}
A:
	goto ag
bj:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if az != 24330144 {
		goto bk
	}
	aB = 256
	R = Fn27977(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R == 0 {
		goto bl
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bZ)
	aC = aB
bm:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC
	goto A
bk:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	goto A
bl:
	*(*int32)(unsafe.Add(a, uint32(k))) = 24330144
	aC = 0
	goto bm
ae:
	aD = 256
	S = Fn27977(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S == 0 {
		goto bn
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b0)
	aE = aD
bo:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aE
	goto af
bn:
	*(*int32)(unsafe.Add(a, uint32(n))) = 24330144
	aE = 0
	goto bo
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cy - aP
	Fn27192(m, cx, 9222493, e+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto d
ay:
	h = 9221020
	goto c
ax:
	h = 9221072
	goto c
aw:
	h = 9224269
	goto c
av:
	h = 9216393
	goto c
au:
	h = 9215763
	goto c
at:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = cv - aO
	Fn27192(m, cu, 9222529, e+176)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto d
as:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = cs - aN
	Fn27192(m, cr, 9225105, e+160)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
ar:
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = cp - aM
	Fn27192(m, co, 9225221, e+144)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto d
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = cm - aL
	Fn27192(m, cl, 9225179, e+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto d
ap:
	h = 9215541
	goto c
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = cj - aK
	Fn27192(m, ci, 9225140, e+112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto d
am:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = cg - aJ
	Fn27192(m, cf, 9225348, e+96)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto d
al:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cd - aI
	Fn27192(m, cc, 9225309, e+80)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto d
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ca - aH
	Fn27192(m, b9, 9225260, e - -64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto d
an:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = b7 - aG
	Fn27192(m, b6, 9225064, e+48)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto d
aj:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b4
	Fn27192(m, b2, 9222942, e+32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto d
ah:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b1 != 0 {
		goto bp
	}
	aF = 9217176
bq:
	h = aF
	goto c
bp:
	aF = 9217223
	goto bq
az:
	h = 8646383
	goto c
u:
	cC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cC != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(T)))
		h = cD
		goto c
	}
	h = 8646383
	goto c
aA:
	Fn27978(m, aR)
	a = m.M
	goto aB
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn27187(m, cG)
	a = m.M
	goto aD
aE:
	Fn27187(m, aT)
	a = m.M
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = 4
	Fn27188(m, cI+aU)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn27978(m, cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	Fn27978(m, cL)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cM&aU == 0 {
		goto B
	}
	aV = 0
	cN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cN < aV {
		goto B
	}
	V = aV
	aW = aS
br:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+V)))
	Fn27978(m, cQ)
	a = m.M
	aX = aW + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX <= cR {
		V = V + 4
		aW = aX
		goto br
	}
B:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	Fn27978(m, cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	Fn27978(m, cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+24))
	Fn27978(m, cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn27978(m, cY)
	a = m.M
	goto aH
aI:
	Fn27978(m, b)
	a = m.M
	goto i
a5:
	Fn27978(m, aY)
	a = m.M
	goto a6
a7:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn27187(m, c1)
	a = m.M
	goto a8
a9:
	Fn27187(m, a0)
	a = m.M
	goto ba
bb:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1 = 4
	Fn27188(m, c3+a1)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn27978(m, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	Fn27978(m, c6)
	a = m.M
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if c7&a1 == 0 {
		goto C
	}
	a2 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c8 < a2 {
		goto C
	}
	W = a2
	a3 = aZ
bs:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	db = *(*int32)(unsafe.Add(a, uint32(da+W)))
	Fn27978(m, db)
	a = m.M
	a4 = a3 + 1
	dc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a4 <= dc {
		W = W + 4
		a3 = a4
		goto bs
	}
C:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	Fn27978(m, de)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+16))
	Fn27978(m, dg)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+24))
	Fn27978(m, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn27978(m, dj)
	a = m.M
	goto bc
bd:
	Fn27978(m, b)
	a = m.M
	goto l
be:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a6
	Fn27161(m, d, 9232656, c+48)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn27978(m, t)
	a = m.M
	o = X
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto f
K:
	a8 = 0
	Fn27161(m, d, 8498076, a8)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	o = a8
	goto e
L:
	o = 1
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	f = 2
	goto b
I:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if dE == 0 {
		goto bt
	}
	dG = Fn27208(m, d, l0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		f = ab
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if dI != 0 {
		goto n
	}
	goto J
bt:
	Fn27161(m, d, 8934091, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	f = ab
	goto b
}
