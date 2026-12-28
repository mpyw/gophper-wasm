//go:build !arm64 && !amd64

package p83

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p82"
	"unsafe"
)

func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cr, D, q, r, E, F, G, aG, cs, c, ct, d, cu, s, cv, aH int32
	var aI, aJ, aK, aL, aM, g, i, aN, cw, cx, cy, aO, H, cz, I, aP int32
	var aQ, aR, aS, aT, aU, J, K, aV, cA, aW, aX, aY, t, L, aZ, a0 int32
	var a1, a2, a3, h, a4, j, a5, cB, cC, cD, a6, N, cE, O, a7, a8 int32
	var a9, ba, bb, P, bc, Q, bd, cF, be, bf, bg, u, R, S, cG, bh int32
	var T, U, bi, bj, cH, bk, cI, V, W, bl, X, Y, Z, k, v, aa int32
	var cJ, cK, l, n, w, ab, bm, x, bn, ac, ad, bo, cL, bp, bq, br int32
	var bs, bt, bu, bv, bw, y, o, z, ae, bx, A, by, af, ag, bz, cM int32
	var bA, bB, bC, bD, bE, bF, bG, bH, e, bI, f, bJ, ah, ai, aj, ak int32
	var al, cN, bK, am, an, bL, bM, ao, cO, bN, bO, ap, bP, aq, p, bQ int32
	var ar, cP, cQ, cR, bR, bS, cS, cT, cU, as, bT, bU, bV, cV, cW, cX int32
	var bW, bX, cY, bY, at, au, bZ, b0, av, cZ, b1, b2, aw, c0, ax, b3 int32
	var b4, ay, az, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aA, c1, aB int32
	var aC, cf, cg, c2, ch, c3, b, c4, c5, c6, ci, c7, cj, B, ck, aD int32
	var c8, cl, c9, da, db, cm, dc, aE, aF, cn, co, cp, C, cq int32
	cr = m.G0
	D = cr - 32
	m.G0 = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(r) < uint32(q) {
		goto k
	}
	E = r
l:
	if uint32(E) < uint32(l2) {
		goto m
	}
	F = E
n:
	G = q + r
	if uint32(F) < uint32(G) {
		goto o
	}
	aG = G
p:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = r + cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = q + ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = d + cu
	if 4 < uint32(d) {
		goto g
	}
	if 4 < uint32(c) {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d {
	case 0:
		t = d
		goto b
	default:
	case 4:
		goto q
	}
	aH = 3
	aI = d & aH
	if uint32(aH) <= uint32(d-1) {
		goto r
	}
	aR = 0
	aS = 1
	aT = s
s:
	aU = aR
	J = aS
	K = aT - 1
	aV = aI
t:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aW = J*cA + aU
	aX = 1
	aY = aV - aX
	if aY != 0 {
		aU = aW
		J = J * 10
		K = K - aX
		aV = aY
		goto t
	}
	t = aW
b:
	L = c + cv
	switch c {
	case 0:
		u = c
		goto c
	default:
	case 4:
		goto u
	}
	aZ = 3
	a0 = c & aZ
	if uint32(aZ) <= uint32(c-1) {
		goto v
	}
	a9 = 1
	ba = 0
	bb = L
w:
	P = a9
	bc = ba
	Q = bb - 1
	bd = a0
x:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	be = P*cF + bc
	bf = 1
	bg = bd - bf
	if bg != 0 {
		P = P * 10
		bc = be
		Q = Q - bf
		bd = bg
		goto x
	}
	u = be
c:
	R = c + d
	S = Fn889(m, R, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if R == 0 {
		b = S
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = t * u
	U = bh + R - 1
y:
	bi = 10
	bj = base.I32_div_u_s(T, bi)
	cH = T - bj*bi
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cH)
	bk = U - 1
	if uint32(bh) <= uint32(bk) {
		T = bj
		U = bk
		goto y
	}
	b = S
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(c4 != c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c6 - G
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if c7 != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cj) < 2 {
		goto e
	}
	B = ci + 1
	ck = cj
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	aD = ck - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c8 != 0 {
		goto e
	}
	if 2 <= uint32(aD) {
		B = B + 1
		ck = aD
		goto z
	}
e:
	cl = 1
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == c9 {
		C = cl
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = da + db
	if cm == 0 {
		C = cl
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = dc
	aF = cm - 1
A:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	co = base.B2i32(cn == 0)
	if cn != 0 {
		C = co
		goto f
	}
	cp = 1
	if aF != 0 {
		aE = aE + cp
		aF = aF - cp
		goto A
	}
	C = co
f:
	if C != 0 {
		goto B
	}
C:
	m.G0 = D + 32
	return b
k:
	E = q
	goto l
m:
	F = l2
	goto n
o:
	aG = F
	goto p
g:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = c + d
	W = 3
	bl = V + W
	X = 2
	Y = int32(uint32(bl) >> (uint(X) % 32))
	Z = c + W
	k = int32(uint32(Z) >> (uint(X) % 32))
	v = int32(uint32(d+W) >> (uint(X) % 32))
	aa = Y + (k + v)
	if 9 <= uint32(aa) {
		goto D
	}
	l = D
E:
	if d != 0 {
		goto F
	}
G:
	y = v<<2 + l
	if c != 0 {
		goto H
	}
I:
	e = y + k<<2
	if Y == 0 {
		goto h
	}
	bI = bl & -4
	if bI == 0 {
		goto h
	}
	base.MemoryFill(m, e, int32(0), bI)
h:
	f = Y - 1
	if v != 0 {
		goto J
	}
K:
	if f != 0 {
		goto L
	}
M:
	aw = Fn889(m, V, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	b3 = ax + V - 1
	if f != 0 {
		goto N
	}
	aA = b3
O:
	if uint32(ax) <= uint32(aA) {
		goto P
	}
Q:
	if uint32(aa) < 9 {
		b = aw
		goto d
	}
	Fn9438(m, l)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	b = aw
	goto d
r:
	aM = 0
	g = 1
	i = s
	aN = d & 4
R:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(i-1))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(i-2))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(i-3))))
	aO = 4
	H = i - aO
	cz = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	I = g*cw + aM + g*cx*10 + g*cy*100 + g*cz*1000
	aP = g * 10000
	aQ = aN - aO
	if aQ != 0 {
		aM = I
		g = aP
		i = H
		aN = aQ
		goto R
	}
	if aI == 0 {
		t = I
		goto b
	}
	aR = I
	aS = aP
	aT = H
	goto s
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(s-4)))
	aK = 983055
	aL = int32(uint32(aJ)>>8)&aK + aJ&aK*10
	t = aL&255*100 + int32(uint32(aL)>>16)
	goto b
v:
	h = 1
	a4 = 0
	j = L
	a5 = c & 4
S:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(j-1))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(j-2))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(j-3))))
	a6 = 4
	N = j - a6
	cE = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	O = h*cB + a4 + h*cC*10 + h*cD*100 + h*cE*1000
	a7 = h * 10000
	a8 = a5 - a6
	if a8 != 0 {
		h = a7
		a4 = O
		j = N
		a5 = a8
		goto S
	}
	if a0 == 0 {
		u = O
		goto c
	}
	a9 = a7
	ba = O
	bb = N
	goto w
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(L-4)))
	a2 = 983055
	a3 = int32(uint32(a1)>>8)&a2 + a1&a2*10
	u = a3&255*100 + int32(uint32(a3)>>16)
	goto c
a:
	return 0
D:
	cJ = Fn9488(m, aa, 4, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	l = cJ
	goto E
F:
	n = d
	w = s - 1
	ab = 0
T:
	bm = 4
	if uint32(bm) <= uint32(n) {
		goto U
	}
	x = n
V:
	if uint32(n) <= 3 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w-3)))
	bt = 983055
	bu = int32(uint32(bs)>>8)&bt + bs&bt*10
	bv = bu&255*100 + int32(uint32(bu)>>16)
X:
	*(*int32)(unsafe.Add(a, uint32(l+ab<<2))) = bv
	bw = n - x
	if bw != 0 {
		n = bw
		w = w - x
		ab = ab + 1
		goto T
	}
	goto G
U:
	x = bm
	goto V
W:
	bn = 0
	ac = 1
	ad = w
	bo = x
Y:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bp = ac*cL + bn
	bq = 1
	br = bo - bq
	if br != 0 {
		bn = bp
		ac = ac * 10
		ad = ad - bq
		bo = br
		goto Y
	}
	bv = bp
	goto X
H:
	o = c
	z = c + cI - 1
	ae = 0
Z:
	bx = 4
	if uint32(bx) <= uint32(o) {
		goto aa
	}
	A = o
ab:
	if uint32(o) <= 3 {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z-3)))
	bE = 983055
	bF = int32(uint32(bD)>>8)&bE + bD&bE*10
	bG = bF&255*100 + int32(uint32(bF)>>16)
ad:
	*(*int32)(unsafe.Add(a, uint32(y+ae<<2))) = bG
	bH = o - A
	if bH != 0 {
		o = bH
		z = z - A
		ae = ae + 1
		goto Z
	}
	goto I
aa:
	A = bx
	goto ab
ac:
	by = 0
	af = 1
	ag = z
	bz = A
ae:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bA = af*cM + by
	bB = 1
	bC = bz - bB
	if bC != 0 {
		by = bA
		af = af * 10
		ag = ag - bB
		bz = bC
		goto ae
	}
	bG = bA
	goto ad
J:
	bJ = 2
	ah = 0
	ai = k << (uint(bJ) % 32)
	aj = ah
	ak = ah
af:
	if uint32(aj) < 42 {
		ap = aj
		goto i
	}
	al = 0
	if f == al {
		ap = al
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = f
	am = e
	an = cN
ag:
	bL = 10000
	bM = base.I32_div_u_s(an, bL)
	*(*int32)(unsafe.Add(a, uint32(am))) = an - bM*bL
	ao = am + 4
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	bN = cO + bM
	*(*int32)(unsafe.Add(a, uint32(ao))) = bN
	bO = bK - 1
	if bO != 0 {
		bK = bO
		am = ao
		an = bN
		goto ag
	}
	ap = al
i:
	if k == 0 {
		goto j
	}
	bP = ak << 2
	aq = l + bP
	if k != 1 {
		goto ah
	}
	bT = 0
ai:
	bU = bT << 2
	bV = bU + (e + bP)
	cV = *(*int32)(unsafe.Add(a, uint32(bV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bU+y)))
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = cV + cW*cX
j:
	bW = 1
	bX = ak + bW
	if bX != v {
		ai = ai + 4
		aj = ap + bW
		ak = bX
		goto af
	}
	goto K
ah:
	p = y
	bQ = 0
aj:
	ar = p + ai
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP + cQ*cR
	bR = 4
	bS = ar + bR
	cS = *(*int32)(unsafe.Add(a, uint32(bS)))
	cT = *(*int32)(unsafe.Add(a, uint32(p+bR)))
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = cS + cT*cU
	as = bQ - 2
	if ah-int32(uint32(Z)>>(uint(bJ)%32))&1073741822 != as {
		p = p + 8
		bQ = as
		goto aj
	}
	if Z&4 == 0 {
		goto j
	}
	bT = 0 - as
	goto ai
L:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = f
	at = e
	au = cY
ak:
	bZ = 10000
	b0 = base.I32_div_u_s(au, bZ)
	*(*int32)(unsafe.Add(a, uint32(at))) = au - b0*bZ
	av = at + 4
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	b1 = cZ + b0
	*(*int32)(unsafe.Add(a, uint32(av))) = b1
	b2 = bY - 1
	if b2 != 0 {
		bY = b2
		at = av
		au = b1
		goto ak
	}
	goto M
N:
	b4 = f
	ay = b3
	az = e
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	b6 = 100
	b7 = base.I32_div_u_s(b5, b6)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b5-b7*b6)+uint32(_consts[1]))))
	b9 = 4
	ca = 3855
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(ay-3))) = (b8<<(uint(b9)%32)|b8)&ca<<16 | (cb<<(uint(b9)%32)|cb)&ca
	cc = 4
	cd = ay - cc
	ce = b4 - 1
	if ce != 0 {
		b4 = ce
		ay = cd
		az = az + cc
		goto al
	}
	aA = cd
	goto O
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	aB = aA
	aC = c1
am:
	cf = 10
	cg = base.I32_div_u_s(aC, cf)
	c2 = aC - cg*cf
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(c2)
	ch = aB - 1
	if uint32(ax) <= uint32(ch) {
		aB = ch
		aC = cg
		goto am
	}
	goto Q
B:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	goto C
}
func Fn1662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cY, eG, i, j, k, cZ, eH, c0, l, eI, n, eJ, o, p, q, c1 int32
	var eK, c2, r, eL, s, c3, eM, t, u, v, c4, eN, c5, w, c6, eO int32
	var x, y, z, c7, eP, c8, A, eQ, d, eR, B, C, D, c9, eS, da int32
	var E, eT, F, G, eU, H, I, J, db, eV, dc, K, dd, eW, L, N int32
	var O, de, eX, df, P, dg, eY, Q, R, S, dh, eZ, di, T, e0, c int32
	var e1, U, V, W, dj, e2, dk, X, e3, Y, e4, Z, aa, ab, dl, e5 int32
	var dm, ac, e6, ad, e7, ae, af, ag, dn, e8, do, ah, e9, ai, dp, fa int32
	var aj, ak, al, dq, fb, dr, am, ds, fc, an, ao, ap, dt, fd, du, aq int32
	var fe, e, ff, ar, as, at, dv, fg, dw, au, fh, av, fi, aw, ax, ay int32
	var dx, fj, dy, az, fk, aA, fl, aB, aC, aD, dz, fm, dA, aE, fn, aF int32
	var fo, aG, aH, aI, dB, fp, dC, aJ, fq, aK, fr, aL, aM, aN, dD, fs int32
	var dE, aO, ft, aP, fu, aQ, aR, aS, dF, fv, dG, aT, fw, aU, fx, aV int32
	var aW, aX, dH, fy, dI, aY, fz, aZ, fA, a0, a1, a2, dJ, fB, dK, a3 int32
	var fC, a4, fD, a5, a6, a7, dL, fE, dM, a8, fF, a9, fG, ba, bb, bc int32
	var dN, fH, dO, bd, fI, be, fJ, bf, bg, bh, dP, fK, dQ, bi, fL, bj int32
	var fM, bk, bl, bm, dR, fN, dS, bn, fO, bo, fP, bp, bq, br, dT, fQ int32
	var dU, bs, fR, bt, fS, bu, bv, bw, dV, fT, dW, bx, fU, by, fV, bz int32
	var bA, bB, dX, fW, dY, bC, fX, bD, fY, bE, bF, bG, dZ, fZ, d0, bH int32
	var f0, bI, f1, bJ, bK, bL, d1, f2, d2, bM, f3, bN, f4, bO, bP, bQ int32
	var d3, f5, d4, bR, f6, bS, f7, bT, bU, bV, d5, f8, d6, bW, f9, bX int32
	var ga, bY, bZ, b0, d7, gb, d8, b1, gc, b2, d9, gd, b3, b4, b5, ea int32
	var ge, eb, b6, ec, gf, b7, b8, b9, ed, gg, ee, ca, gh, f, ef, gi int32
	var cb, cc, cd, eg, gj, eh, ce, ei, gk, cf, cg, ch, ej, gl, ek, ci int32
	var gm, g, gn, cj, ck, cl, el, gp, em, cm, gq, cn, gr, co, cp, cq int32
	var en, gs, eo, cr, gt, cs, gu, ct, cu, cv, ep, gv, eq, cw, gw, cx int32
	var gx, cy, cz, cA, er, gy, es, cB, gz, cC, et, gA, cD, cE, cF, eu int32
	var gB, ev, cG, ew, gC, cH, cI, cJ, ex, gD, ey, cK, gE, h, gF, cL int32
	var cM, cN, ez, gG, eA, cO, gH, cP, gI, cQ, cR, cS, eB, gJ, eC, cT int32
	var gK, eD, gL, cU, cV, cW, eE, gM, eF, cX, b, gN int32
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cY == 6 {
		goto h
	}
	n = cY
i:
	if n == 14 {
		goto j
	}
	s = n
k:
	if s != 5 {
		d = s
		goto c
	}
	c3 = 1
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = 8676772
	u = eM
	v = 4
l:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[2]))))
	if c4 != c5 {
		goto m
	}
	w = 1
	if v != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto l
	}
m:
	if c4 == c5 {
		b = c3
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c6 != 5 {
		d = c6
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = 8721366
	y = eO
	z = 4
n:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[2]))))
	if c7 != c8 {
		goto o
	}
	A = 1
	if z != 0 {
		x = x + A
		y = y + A
		z = z - A
		goto n
	}
o:
	if c7 == c8 {
		b = c3
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = eQ
c:
	if d == 4 {
		goto p
	}
	F = d
q:
	if F != 7 {
		c = F
		goto b
	}
	G = 1
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = 8593311
	I = eU
	J = 6
r:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[2]))))
	if db != dc {
		goto s
	}
	K = 1
	if J != 0 {
		H = H + K
		I = I + K
		J = J - K
		goto r
	}
s:
	if db == dc {
		b = G
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dd != 7 {
		c = dd
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = 8479954
	N = eW
	O = 6
t:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[2]))))
	if de != df {
		goto u
	}
	P = 1
	if O != 0 {
		L = L + P
		N = N + P
		O = O - P
		goto t
	}
u:
	if de == df {
		b = G
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dg != 7 {
		c = dg
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = 8929398
	R = eY
	S = 6
v:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[2]))))
	if dh != di {
		goto w
	}
	T = 1
	if S != 0 {
		Q = Q + T
		R = R + T
		S = S - T
		goto v
	}
w:
	if dh == di {
		b = G
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e0
b:
	if c == 5 {
		goto x
	}
	Y = c
y:
	if Y == 8 {
		goto z
	}
	ad = Y
A:
	if ad == 5 {
		goto B
	}
	ai = ad
C:
	if ai != 7 {
		e = ai
		goto d
	}
	dp = 1
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = 8493569
	ak = fa
	al = 6
D:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[2]))))
	if dq != dr {
		goto E
	}
	am = 1
	if al != 0 {
		aj = aj + am
		ak = ak + am
		al = al - am
		goto D
	}
E:
	if dq == dr {
		b = dp
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ds != 7 {
		e = ds
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = 8806959
	ao = fc
	ap = 6
F:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[2]))))
	if dt != du {
		goto G
	}
	aq = 1
	if ap != 0 {
		an = an + aq
		ao = ao + aq
		ap = ap - aq
		goto F
	}
G:
	if dt == du {
		b = dp
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = fe
d:
	if e == 5 {
		goto H
	}
	av = e
I:
	if av == 3 {
		goto J
	}
	aA = av
K:
	if aA == 9 {
		goto L
	}
	aF = aA
M:
	if aF == 8 {
		goto N
	}
	aK = aF
O:
	if aK == 7 {
		goto P
	}
	aP = aK
Q:
	if aP == 4 {
		goto R
	}
	aU = aP
S:
	if aU == 5 {
		goto T
	}
	aZ = aU
U:
	if aZ == 8 {
		goto V
	}
	a4 = aZ
W:
	if a4 == 10 {
		goto X
	}
	a9 = a4
Y:
	if a9 == 4 {
		goto Z
	}
	be = a9
aa:
	if be == 8 {
		goto ab
	}
	bj = be
ac:
	if bj == 4 {
		goto ad
	}
	bo = bj
ae:
	if bo == 5 {
		goto af
	}
	bt = bo
ag:
	if bt == 6 {
		goto ah
	}
	by = bt
ai:
	if by == 8 {
		goto aj
	}
	bD = by
ak:
	if bD == 6 {
		goto al
	}
	bI = bD
am:
	if bI == 8 {
		goto an
	}
	bN = bI
ao:
	if bN == 7 {
		goto ap
	}
	bS = bN
aq:
	if bS == 6 {
		goto ar
	}
	bX = bS
as:
	if bX == 8 {
		goto at
	}
	b2 = bX
au:
	if b2 != 3 {
		f = b2
		goto e
	}
	d9 = 1
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = 8713941
	b4 = gd
	b5 = 2
av:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[2]))))
	if ea != eb {
		goto aw
	}
	b6 = 1
	if b5 != 0 {
		b3 = b3 + b6
		b4 = b4 + b6
		b5 = b5 - b6
		goto av
	}
aw:
	if ea == eb {
		b = d9
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ec != 3 {
		f = ec
		goto e
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = 8426973
	b8 = gf
	b9 = 2
ax:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+uint32(_consts[2]))))
	if ed != ee {
		goto ay
	}
	ca = 1
	if b9 != 0 {
		b7 = b7 + ca
		b8 = b8 + ca
		b9 = b9 - ca
		goto ax
	}
ay:
	if ed == ee {
		b = d9
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = gh
e:
	if f != 5 {
		g = f
		goto f
	}
	ef = 1
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = 8547149
	cc = gi
	cd = 4
az:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+uint32(_consts[2]))))
	if eg != eh {
		goto aA
	}
	ce = 1
	if cd != 0 {
		cb = cb + ce
		cc = cc + ce
		cd = cd - ce
		goto az
	}
aA:
	if eg == eh {
		b = ef
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ei != 5 {
		g = ei
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = 8816143
	cg = gk
	ch = 4
aB:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[2]))))
	if ej != ek {
		goto aC
	}
	ci = 1
	if ch != 0 {
		cf = cf + ci
		cg = cg + ci
		ch = ch - ci
		goto aB
	}
aC:
	if ej == ek {
		b = ef
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = gm
f:
	if g == 9 {
		goto aD
	}
	cn = g
aE:
	if cn == 8 {
		goto aF
	}
	cs = cn
aG:
	if cs == 5 {
		goto aH
	}
	cx = cs
aI:
	if cx == 6 {
		goto aJ
	}
	cC = cx
aK:
	if cC != 4 {
		h = cC
		goto g
	}
	et = 1
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = 8436020
	cE = gA
	cF = 3
aL:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[2]))))
	if eu != ev {
		goto aM
	}
	cG = 1
	if cF != 0 {
		cD = cD + cG
		cE = cE + cG
		cF = cF - cG
		goto aL
	}
aM:
	if eu == ev {
		b = et
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ew != 4 {
		h = ew
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cH = 8814154
	cI = gC
	cJ = 3
aN:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[2]))))
	if ex != ey {
		goto aO
	}
	cK = 1
	if cJ != 0 {
		cH = cH + cK
		cI = cI + cK
		cJ = cJ - cK
		goto aN
	}
aO:
	if ex == ey {
		b = et
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = gE
g:
	if h == 6 {
		goto aP
	}
	cP = h
aQ:
	if cP == 9 {
		goto aR
	}
	eD = cP
aS:
	if eD != 5 {
		goto aT
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = 8721150
	cV = gL
	cW = 4
aU:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[2]))))
	if eE != eF {
		goto aV
	}
	cX = 1
	if cW != 0 {
		cU = cU + cX
		cV = cV + cX
		cW = cW - cX
		goto aU
	}
aV:
	b = base.B2i32(eE == eF)
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b)
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = gN
	return
h:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 8453885
	j = eG
	k = 5
aW:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[2]))))
	if cZ != c0 {
		goto aX
	}
	l = 1
	if k != 0 {
		i = i + l
		j = j + l
		k = k - l
		goto aW
	}
aX:
	if cZ != c0 {
		eI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		n = eI
		goto i
	}
	b = 1
	goto a
j:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 8479947
	p = eJ
	q = 13
aY:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[2]))))
	if c1 != c2 {
		goto aZ
	}
	r = 1
	if q != 0 {
		o = o + r
		p = p + r
		q = q - r
		goto aY
	}
aZ:
	if c1 != c2 {
		eL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		s = eL
		goto k
	}
	b = 1
	goto a
p:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = 8534145
	C = eR
	D = 3
a0:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[2]))))
	if c9 != da {
		goto a1
	}
	E = 1
	if D != 0 {
		B = B + E
		C = C + E
		D = D - E
		goto a0
	}
a1:
	if c9 != da {
		eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		F = eT
		goto q
	}
	b = 1
	goto a
x:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 8621349
	V = e1
	W = 4
a2:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[2]))))
	if dj != dk {
		goto a3
	}
	X = 1
	if W != 0 {
		U = U + X
		V = V + X
		W = W - X
		goto a2
	}
a3:
	if dj != dk {
		e3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		Y = e3
		goto y
	}
	b = 1
	goto a
z:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = 8807503
	aa = e4
	ab = 7
a4:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[2]))))
	if dl != dm {
		goto a5
	}
	ac = 1
	if ab != 0 {
		Z = Z + ac
		aa = aa + ac
		ab = ab - ac
		goto a4
	}
a5:
	if dl != dm {
		e6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ad = e6
		goto A
	}
	b = 1
	goto a
B:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = 8593515
	af = e7
	ag = 4
a6:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[2]))))
	if dn != do {
		goto a7
	}
	ah = 1
	if ag != 0 {
		ae = ae + ah
		af = af + ah
		ag = ag - ah
		goto a6
	}
a7:
	if dn != do {
		e9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ai = e9
		goto C
	}
	b = 1
	goto a
H:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = 8609714
	as = ff
	at = 4
a8:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[2]))))
	if dv != dw {
		goto a9
	}
	au = 1
	if at != 0 {
		ar = ar + au
		as = as + au
		at = at - au
		goto a8
	}
a9:
	if dv != dw {
		fh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		av = fh
		goto I
	}
	b = 1
	goto a
J:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = 8594286
	ax = fi
	ay = 2
ba:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[2]))))
	if dx != dy {
		goto bb
	}
	az = 1
	if ay != 0 {
		aw = aw + az
		ax = ax + az
		ay = ay - az
		goto ba
	}
bb:
	if dx != dy {
		fk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aA = fk
		goto K
	}
	b = 1
	goto a
L:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = 8653614
	aC = fl
	aD = 8
bc:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[2]))))
	if dz != dA {
		goto bd
	}
	aE = 1
	if aD != 0 {
		aB = aB + aE
		aC = aC + aE
		aD = aD - aE
		goto bc
	}
bd:
	if dz != dA {
		fn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aF = fn
		goto M
	}
	b = 1
	goto a
N:
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = 8928102
	aH = fo
	aI = 7
be:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+uint32(_consts[2]))))
	if dB != dC {
		goto bf
	}
	aJ = 1
	if aI != 0 {
		aG = aG + aJ
		aH = aH + aJ
		aI = aI - aJ
		goto be
	}
bf:
	if dB != dC {
		fq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aK = fq
		goto O
	}
	b = 1
	goto a
P:
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = 8807549
	aM = fr
	aN = 6
bg:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+uint32(_consts[2]))))
	if dD != dE {
		goto bh
	}
	aO = 1
	if aN != 0 {
		aL = aL + aO
		aM = aM + aO
		aN = aN - aO
		goto bg
	}
bh:
	if dD != dE {
		ft = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aP = ft
		goto Q
	}
	b = 1
	goto a
R:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = 8875174
	aR = fu
	aS = 3
bi:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+uint32(_consts[2]))))
	if dF != dG {
		goto bj
	}
	aT = 1
	if aS != 0 {
		aQ = aQ + aT
		aR = aR + aT
		aS = aS - aT
		goto bi
	}
bj:
	if dF != dG {
		fw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aU = fw
		goto S
	}
	b = 1
	goto a
T:
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = 8822255
	aW = fx
	aX = 4
bk:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[2]))))
	if dH != dI {
		goto bl
	}
	aY = 1
	if aX != 0 {
		aV = aV + aY
		aW = aW + aY
		aX = aX - aY
		goto bk
	}
bl:
	if dH != dI {
		fz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aZ = fz
		goto U
	}
	b = 1
	goto a
V:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = 8764577
	a1 = fA
	a2 = 7
bm:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[2]))))
	if dJ != dK {
		goto bn
	}
	a3 = 1
	if a2 != 0 {
		a0 = a0 + a3
		a1 = a1 + a3
		a2 = a2 - a3
		goto bm
	}
bn:
	if dJ != dK {
		fC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		a4 = fC
		goto W
	}
	b = 1
	goto a
X:
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = 8426594
	a6 = fD
	a7 = 9
bo:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[2]))))
	if dL != dM {
		goto bp
	}
	a8 = 1
	if a7 != 0 {
		a5 = a5 + a8
		a6 = a6 + a8
		a7 = a7 - a8
		goto bo
	}
bp:
	if dL != dM {
		fF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		a9 = fF
		goto Y
	}
	b = 1
	goto a
Z:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = 8764604
	bb = fG
	bc = 3
bq:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[2]))))
	if dN != dO {
		goto br
	}
	bd = 1
	if bc != 0 {
		ba = ba + bd
		bb = bb + bd
		bc = bc - bd
		goto bq
	}
br:
	if dN != dO {
		fI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		be = fI
		goto aa
	}
	b = 1
	goto a
ab:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = 8846710
	bg = fJ
	bh = 7
bs:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+uint32(_consts[2]))))
	if dP != dQ {
		goto bt
	}
	bi = 1
	if bh != 0 {
		bf = bf + bi
		bg = bg + bi
		bh = bh - bi
		goto bs
	}
bt:
	if dP != dQ {
		fL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bj = fL
		goto ac
	}
	b = 1
	goto a
ad:
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = 8721464
	bl = fM
	bm = 3
bu:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+uint32(_consts[2]))))
	if dR != dS {
		goto bv
	}
	bn = 1
	if bm != 0 {
		bk = bk + bn
		bl = bl + bn
		bm = bm - bn
		goto bu
	}
bv:
	if dR != dS {
		fO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bo = fO
		goto ae
	}
	b = 1
	goto a
af:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = 9002759
	bq = fP
	br = 4
bw:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[2]))))
	if dT != dU {
		goto bx
	}
	bs = 1
	if br != 0 {
		bp = bp + bs
		bq = bq + bs
		br = br - bs
		goto bw
	}
bx:
	if dT != dU {
		fR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bt = fR
		goto ag
	}
	b = 1
	goto a
ah:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = 8879568
	bv = fS
	bw = 5
by:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[2]))))
	if dV != dW {
		goto bz
	}
	bx = 1
	if bw != 0 {
		bu = bu + bx
		bv = bv + bx
		bw = bw - bx
		goto by
	}
bz:
	if dV != dW {
		fU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		by = fU
		goto ai
	}
	b = 1
	goto a
aj:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = 8829084
	bA = fV
	bB = 7
bA:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[2]))))
	if dX != dY {
		goto bB
	}
	bC = 1
	if bB != 0 {
		bz = bz + bC
		bA = bA + bC
		bB = bB - bC
		goto bA
	}
bB:
	if dX != dY {
		fX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bD = fX
		goto ak
	}
	b = 1
	goto a
al:
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = 8770777
	bF = fY
	bG = 5
bC:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[2]))))
	if dZ != d0 {
		goto bD
	}
	bH = 1
	if bG != 0 {
		bE = bE + bH
		bF = bF + bH
		bG = bG - bH
		goto bC
	}
bD:
	if dZ != d0 {
		f0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bI = f0
		goto am
	}
	b = 1
	goto a
an:
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = 8772174
	bK = f1
	bL = 7
bE:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[2]))))
	if d1 != d2 {
		goto bF
	}
	bM = 1
	if bL != 0 {
		bJ = bJ + bM
		bK = bK + bM
		bL = bL - bM
		goto bE
	}
bF:
	if d1 != d2 {
		f3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bN = f3
		goto ao
	}
	b = 1
	goto a
ap:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = 8867759
	bP = f4
	bQ = 6
bG:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[2]))))
	if d3 != d4 {
		goto bH
	}
	bR = 1
	if bQ != 0 {
		bO = bO + bR
		bP = bP + bR
		bQ = bQ - bR
		goto bG
	}
bH:
	if d3 != d4 {
		f6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bS = f6
		goto aq
	}
	b = 1
	goto a
ar:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = 8630060
	bU = f7
	bV = 5
bI:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+uint32(_consts[2]))))
	if d5 != d6 {
		goto bJ
	}
	bW = 1
	if bV != 0 {
		bT = bT + bW
		bU = bU + bW
		bV = bV - bW
		goto bI
	}
bJ:
	if d5 != d6 {
		f9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bX = f9
		goto as
	}
	b = 1
	goto a
at:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = 8401870
	bZ = ga
	b0 = 7
bK:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[2]))))
	if d7 != d8 {
		goto bL
	}
	b1 = 1
	if b0 != 0 {
		bY = bY + b1
		bZ = bZ + b1
		b0 = b0 - b1
		goto bK
	}
bL:
	if d7 != d8 {
		gc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		b2 = gc
		goto au
	}
	b = 1
	goto a
aD:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = 8759920
	ck = gn
	cl = 8
bM:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[2]))))
	if el != em {
		goto bN
	}
	cm = 1
	if cl != 0 {
		cj = cj + cm
		ck = ck + cm
		cl = cl - cm
		goto bM
	}
bN:
	if el != em {
		gq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cn = gq
		goto aE
	}
	b = 1
	goto a
aF:
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = 8907442
	cp = gr
	cq = 7
bO:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[2]))))
	if en != eo {
		goto bP
	}
	cr = 1
	if cq != 0 {
		co = co + cr
		cp = cp + cr
		cq = cq - cr
		goto bO
	}
bP:
	if en != eo {
		gt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cs = gt
		goto aG
	}
	b = 1
	goto a
aH:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = 8816268
	cu = gu
	cv = 4
bQ:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[2]))))
	if ep != eq {
		goto bR
	}
	cw = 1
	if cv != 0 {
		ct = ct + cw
		cu = cu + cw
		cv = cv - cw
		goto bQ
	}
bR:
	if ep != eq {
		gw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cx = gw
		goto aI
	}
	b = 1
	goto a
aJ:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = 8485566
	cz = gx
	cA = 5
bS:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[2]))))
	if er != es {
		goto bT
	}
	cB = 1
	if cA != 0 {
		cy = cy + cB
		cz = cz + cB
		cA = cA - cB
		goto bS
	}
bT:
	if er != es {
		gz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cC = gz
		goto aK
	}
	b = 1
	goto a
aP:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = 8676771
	cM = gF
	cN = 5
bU:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+uint32(_consts[2]))))
	if ez != eA {
		goto bV
	}
	cO = 1
	if cN != 0 {
		cL = cL + cO
		cM = cM + cO
		cN = cN - cO
		goto bU
	}
bV:
	if ez != eA {
		gH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cP = gH
		goto aQ
	}
	b = 1
	goto a
aR:
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = 8807370
	cR = gI
	cS = 8
bW:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+uint32(_consts[2]))))
	if eB != eC {
		goto bX
	}
	cT = 1
	if cS != 0 {
		cQ = cQ + cT
		cR = cR + cT
		cS = cS - cT
		goto bW
	}
bX:
	if eB != eC {
		gK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		eD = gK
		goto aS
	}
	b = 1
	goto a
aT:
	b = 0
	goto a
}
func Fn1940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bx, b, by, ay, bz, y, bA, z, g, bB, bC, A, bD, az, bE, R int32
	var S, aA, aB, aC, B, aD, C, aE, aF, T, bF, h, n, bG, bH, D int32
	var bI, aG, bJ, U, V, aH, aI, aJ, E, aK, F, aL, bK, W, aM, bL int32
	var aN, aO, bM, bN, bO, G, X, bP, bQ, bR, bS, aP, bT, bU, bV, Y int32
	var bW, bX, bY, bZ, aQ, b0, Z, b1, b2, b3, b4, aR, b5, aa, b6, b7 int32
	var b8, b9, aS, ca, ab, cb, cc, cd, ce, aT, cf, ac, cg, ch, ci, cj int32
	var aU, ck, ad, cl, aV, cm, cn, aW, aX, co, cp, ae, cq, aY, c, cr int32
	var d, i, j, aZ, cs, H, I, af, ag, a0, a1, a2, a3, a4, s, ah int32
	var ai, a5, J, aj, ak, al, a6, a7, a8, a9, ba, bb, bc, k, o, am int32
	var t, p, an, K, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, e int32
	var cE, L, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, f, ao, cQ int32
	var bd, ap, cR, be, aq, cS, bf, cT, bg, ar, cU, bh, cV, bi, as, N int32
	var cW, u, bj, l, q, O, P, v, cX, cY, cZ, bk, c0, bl, c1, bm int32
	var c2, bn, at, r, w, Q, bo, au, x, bp, av, bq, br, bs, bt, bu int32
	var bv int32
	var bw, aw, ax float64
	bx = m.G0
	b = bx - 32
	m.G0 = b
	by = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if by != 9 {
		goto t
	}
	z = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bB == 8 {
		goto u
	}
	T = g
v:
	if T != 0 {
		goto w
	}
	Fn9525(m, 9, 1, 0, 18, z)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
t:
	ay = 9
	Fn9524(m, ay, ay)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	y = 0
	Fn9525(m, 1, y, y, y, y)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto b
	}
a:
	return
j:
	Y = l0 + 96
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bW == 4 {
		goto x
	}
	bY = Fn9548(m, Y, b+8, 4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto k
	}
	aQ = 0
	Fn9525(m, 9, 4, aQ, aQ, Y)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
w:
	bU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Fn9525(m, 3, 1, bU+16, 0, z)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
f:
	X = l0 + 80
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bP == 4 {
		goto y
	}
	bR = Fn9548(m, X, b+12, 3)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto j
	}
	aP = 0
	Fn9525(m, 9, 3, aP, aP, X)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
z:
	bN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Fn9525(m, 3, 2, bN+16, 0, n)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
l:
	Fn9525(m, 9, 2, 0, aO, aN)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
A:
	aM = l0 - -64
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bL == 8 {
		G = aM
		goto f
	}
	aN = aM
	aO = 18
	goto l
m:
	n = l0 - -64
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bG == 8 {
		goto B
	}
	W = h
C:
	if W != 0 {
		goto z
	}
	aN = n
	aO = 18
	goto l
u:
	if g == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if A == g {
		h = g
		goto m
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bD&1 != 0 {
		goto D
	}
	aC = A
E:
	B = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(B == g)
	if B == g {
		C = aD
		goto h
	}
	if B != 0 {
		aC = B
		goto E
	}
	C = aD
h:
	aE = C
F:
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if aE != 0 {
		h = aF
		goto m
	}
	T = aF
	goto v
D:
	az = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if az == 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)+288))
	R = bE
	S = az - 1
H:
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = base.B2i32(aA == g)
	if aA == g {
		C = aB
		goto h
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto H
	}
	C = aB
	goto h
G:
	aE = 0
	goto F
B:
	if h == 0 {
		G = n
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if D == h {
		G = n
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bI&1 != 0 {
		goto I
	}
	aJ = D
J:
	E = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = base.B2i32(E == h)
	if E == h {
		F = aK
		goto i
	}
	if E != 0 {
		aJ = E
		goto J
	}
	F = aK
i:
	aL = F
K:
	if aL != 0 {
		G = n
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	W = bK
	goto C
I:
	aG = *(*int32)(unsafe.Add(a, uint32(D)+272))
	if aG == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+288))
	U = bJ
	V = aG - 1
M:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	aI = base.B2i32(aH == h)
	if aH == h {
		F = aI
		goto i
	}
	if V != 0 {
		U = U + 4
		V = V - 1
		goto M
	}
	F = aI
	goto i
L:
	aL = 0
	goto K
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	goto j
k:
	Z = l0 + 112
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b1 == 4 {
		goto N
	}
	b3 = Fn9548(m, Z, b+28, 5)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto n
	}
	aR = 0
	Fn9525(m, 9, 5, aR, aR, Z)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	goto k
n:
	aa = l0 + 128
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b6 == 4 {
		goto O
	}
	b8 = Fn9548(m, aa, b+24, 6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto o
	}
	aS = 0
	Fn9525(m, 9, 6, aS, aS, aa)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b2
	goto n
o:
	ab = l0 + 144
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if cb == 4 {
		goto P
	}
	cd = Fn9548(m, ab, b+20, 7)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto p
	}
	aT = 0
	Fn9525(m, 9, 7, aT, aT, ab)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b7
	goto o
p:
	ac = l0 + 160
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if cg == 4 {
		goto Q
	}
	ci = Fn9548(m, ac, b+16, 8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto q
	}
	aU = 0
	Fn9525(m, 9, 8, aU, aU, ac)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
P:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	goto p
q:
	ad = l0 + 176
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if cl == 4 {
		goto R
	}
	cm = Fn9548(m, ad, b+4, 9)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = cp
T:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = 8
	c = *(*int32)(unsafe.Add(a, uint32(cq-aY)))
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(cr-aY)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I <= 0 {
		goto c
	}
	if H <= 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af <= i {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag <= j {
		goto c
	}
	a0 = 0
	a1 = I + i
	if (base.B2i32(i <= a0)|base.B2i32(uint32(I) <= uint32(i^2147483647)))&base.B2i32(a1 <= a0) != 0 {
		goto c
	}
	a2 = 0
	a3 = H + j
	if (base.B2i32(j <= a2)|base.B2i32(uint32(H) <= uint32(j^2147483647)))&base.B2i32(a3 <= a2) != 0 {
		goto c
	}
	a4 = 0
	if a4 < i {
		goto U
	}
	s = a4
V:
	if i < 0 {
		goto W
	}
	ah = I
X:
	if af < ah+s {
		goto Y
	}
	ai = ah
Z:
	if ai <= 0 {
		goto c
	}
	a5 = 0
	if a5 < j {
		goto aa
	}
	J = a5
ab:
	if j < 0 {
		goto ac
	}
	aj = H
ad:
	if ag < aj+J {
		goto ae
	}
	ak = aj
af:
	if ak <= 0 {
		goto c
	}
	al = 2
	a6 = 31
	a7 = i & (i >> (uint(a6) % 32))
	a8 = 2064
	a9 = 1040
	ba = 16
	bb = aZ - a7
	bw = float64(100)
	aw = base.F64_div(base.F64_convert_i32_s(ae), bw)
	ax = base.F64_div(base.F64_convert_i32_s(100-ae), bw)
	bc = cs - j&(j>>(uint(a6)%32))
	k = J
	o = bc
ag:
	am = s << (uint(al) % 32)
	t = bb
	p = s
	an = aZ<<(uint(al)%32) - a7<<(uint(al)%32)
ah:
	K = 0
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if o < ct {
		e = K
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if cu < o {
		e = K
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if t < cv {
		e = K
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if cw < t {
		e = K
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if cx != 0 {
		goto ai
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+o<<2)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+t))))
	e = cD
d:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if e != cE {
		goto aj
	}
ak:
	br = 4
	bs = 1
	bt = t + bs
	if bt < ai+bb {
		am = am + br
		t = bt
		p = p + bs
		an = an + br
		goto ah
	}
	bu = 1
	bv = o + bu
	if bv < ak+bc {
		k = k + bu
		o = bv
		goto ag
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	goto q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	ae = aV
	goto T
S:
	aW = 9
	aX = 0
	Fn9525(m, aW, aW, aX, aX, ad)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
U:
	s = i
	goto V
W:
	ah = a1
	goto X
Y:
	ai = af - s
	goto Z
aa:
	J = j
	goto ab
ac:
	aj = a3
	goto ad
ae:
	ak = ag - J
	goto af
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+o<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+an)))
	e = cA
	goto d
aj:
	if c != d {
		goto al
	}
	bq = e
am:
	Fn2115(m, c, p, k, bq)
	a = m.M
	goto ak
al:
	L = 0
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if k < cF {
		f = L
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if cG < k {
		f = L
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if p < cH {
		f = L
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if cI < p {
		f = L
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if cJ != 0 {
		goto an
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+k<<2)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+p))))
	f = cP
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if ao != 0 {
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+ba+e<<2)))
	bd = cQ
ap:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if ap != 0 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+ba+f<<2)))
	be = cR
ar:
	aq = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw, base.F64_convert_i32_s(bd)), base.F64_mul(ax, base.F64_convert_i32_s(be))))
	if ao != 0 {
		goto as
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d+a9+e<<2)))
	bf = cS
at:
	if ap != 0 {
		goto au
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+a9+f<<2)))
	bg = cT
av:
	ar = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw, base.F64_convert_i32_s(bf)), base.F64_mul(ax, base.F64_convert_i32_s(bg))))
	if ao != 0 {
		goto aw
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d+a8+e<<2)))
	bh = cU
ax:
	if ap != 0 {
		goto ay
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+a8+f<<2)))
	bi = cV
az:
	as = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw, base.F64_convert_i32_s(bh)), base.F64_mul(ax, base.F64_convert_i32_s(bi))))
	N = 0
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if cW == N {
		goto aA
	}
	av = ar<<8 + aq<<16 + as + 0
r:
	bq = av
	goto am
an:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+k<<2)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+am)))
	f = cM
	goto e
ao:
	bd = int32(uint32(e)>>16) & 255
	goto ap
aq:
	be = int32(uint32(f)>>16) & 255
	goto ar
as:
	bf = int32(uint32(e)>>8) & 255
	goto at
au:
	bg = int32(uint32(f)>>8) & 255
	goto av
aw:
	bh = e & 255
	goto ax
ay:
	bi = f & 255
	goto az
aA:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < u {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 1
	au = u
aD:
	x = c + au<<2
	*(*int32)(unsafe.Add(a, uint32(x+1040))) = ar
	*(*int32)(unsafe.Add(a, uint32(x+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(x+2064))) = as
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))) = N
	*(*int32)(unsafe.Add(a, uint32(x+3088))) = 0
	av = au
	goto r
s:
	av = bp
	goto r
aB:
	bj = -1
	l = c + 6200
	q = N
	O = bj
	P = bj
	v = 260100
aE:
	cX = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if cX != 0 {
		goto aF
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if q == cY {
		r = O
		w = P
		Q = v
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	bk = cZ - ar
	c0 = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	bl = c0 - aq
	c1 = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	bm = c1 - as
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = c2 - N
	at = bk*bk + bl*bl + bm*bm + bn*bn
	if v <= at {
		r = O
		w = P
		Q = v
		goto g
	}
	if at != 0 {
		r = O
		w = q
		Q = at
		goto g
	}
	bp = q
	goto s
aG:
	if r != -1 {
		au = r
		goto aD
	}
	if u == 256 {
		bp = w
		goto s
	}
	goto aC
g:
	bo = q + 1
	if u != bo {
		l = l + 4
		q = bo
		O = r
		P = w
		v = Q
		goto aE
	}
	goto aG
aF:
	r = q
	w = P
	Q = v
	goto g
}
func Fn2772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, aY, b, aZ, n, J, a0, u, a1, o, ac, v, K, i, w, a2 int32
	var ad, a3, L, N, ae, af, ag, x, ah, y, ai, a4, a5, aj, a6, ak int32
	var a7, al, a8, a9, ba, bb, bc, bd, am, p, q, O, be, bf, an, bg int32
	var bh, P, bi, Q, bj, bk, bl, bm, ao, bn, R, bo, bp, bq, br, ap int32
	var bs, aq, ar, bt, bu, bv, bw, z, bx, by, as, bz, bA, S, T, U int32
	var at, bB, au, av, bC, bD, aw, ax, bE, V, f, bF, ay, bG, az, bH int32
	var bI, bJ, e, bK, bL, bM, bN, A, bO, aA, aB, bP, bQ, aC, bR, bS int32
	var bT, aD, bU, bV, aE, B, c, aF, aG, aH, aI, bW, W, C, g, bX int32
	var X, bY, h, bZ, aJ, Y, aK, b0, s, d, aL, b1, b2, aM, D, aN int32
	var b3, aO, aP, Z, E, aQ, b4, b5, b6, b7, b8, aR, b9, F, j, ca int32
	var r, cb, aa, cc, G, cd, aS, aT, ce, cf, cg, H, ch, aU, ci, cj int32
	var ck, cl, cm, cn, aV, co, cp, cq, cr, cs, ab, aW, ct, k, I, l int32
	var aX, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	_, _, _ = bD, bP, cf
	t = 0
	aY = m.G0
	b = aY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	Fn2371(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if n != 8 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	bc = Fn9560(m, bb, 8709025, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == -1 {
		goto b
	}
	T = l0 + 16
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U <= -2 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au < 0 {
		goto A
	}
	if U == -1 {
		goto l
	}
	if au <= U {
		goto l
	}
	bD = base.B2i32(n == 8)
	if n == 8 {
		goto B
	}
	aw = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if n == 8 {
		goto D
	}
	ax = 3
E:
	Fn9533(m, ax, 9238432, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
c:
	Fn11796(m, b - -64)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
d:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX != 0 {
		goto F
	}
G:
	if I == 0 {
		goto H
	}
	if k != 0 {
		goto I
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	O = l0 - -64
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if be == 6 {
		goto J
	}
	an = Fn9542(m, O, 2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if an != 0 {
		P = an
		goto n
	}
	Fn9525(m, 9, 2, 0, 4, O)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
o:
	p = am
	q = 0
	goto e
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-5) <= 4294967292 {
		goto K
	}
	o = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 8 {
		goto L
	}
	aj = ac
M:
	if aj&255 == 6 {
		goto N
	}
	ak = Fn9542(m, o, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ak != 0 {
		am = ak
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	if al == 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Fn9525(m, 5, 1, a9+16, 0, o)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
K:
	Fn9524(m, 2, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	u = 0
	Fn9525(m, 1, u, u, u, u)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
L:
	v = 0
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	if i == v {
		p = v
		q = K
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if w == i {
		p = v
		q = K
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if a2&1 != 0 {
		goto P
	}
	ag = w
Q:
	x = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(x == i)
	if x == i {
		y = ah
		goto h
	}
	if x != 0 {
		ag = x
		goto Q
	}
	y = ah
h:
	ai = y
R:
	if ai != 0 {
		goto S
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	aj = a5
	goto M
P:
	ad = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if ad == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+288))
	L = a3
	N = ad - 1
U:
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	af = base.B2i32(ae == i)
	if ae == i {
		y = af
		goto h
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto U
	}
	y = af
	goto h
T:
	ai = 0
	goto R
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = v
	q = a4
	goto e
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	am = a6
	goto o
O:
	Fn9525(m, 9, 1, 0, 34, o)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 16
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	if J == 2 {
		goto f
	}
	Q = l0 + 80
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bj == 4 {
		goto V
	}
	bl = Fn9548(m, Q, b+88, 3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto p
	}
	ao = 0
	Fn9525(m, 9, 3, ao, ao, Q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
J:
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bf
	goto n
f:
	if p != 0 {
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	T = b - -64
	goto k
p:
	if J != 4 {
		goto f
	}
	R = l0 + 96
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bo == 4 {
		goto X
	}
	bq = Fn9548(m, R, b+84, 4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto f
	}
	ap = 0
	Fn9525(m, 9, 4, ap, ap, R)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
V:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	goto p
X:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	goto f
g:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	k = S
	I = 1
	l = S
	goto d
Y:
	Fn9438(m, z)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto g
W:
	aq = b - -64
	ar = p + 16
	bt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = Fn2768(m, ar, bt, 0, aq)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != -1 {
		T = aq
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, _consts[13]))
	if bw != 0 {
		goto g
	}
	z = Fn2373(m, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 16
	Fn8924(m, 0, 2, 9233332, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if as&64 != 0 {
		goto g
	}
	if as&128 == 0 {
		goto Y
	}
	Fn27978(m, z)
	a = m.M
	goto g
z:
	if n == 8 {
		goto Z
	}
	at = 4
aa:
	Fn9533(m, at, 9205471, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
Z:
	at = 3
	goto aa
A:
	if n == 8 {
		goto ab
	}
	av = 3
ac:
	Fn9533(m, av, 9211118, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
ab:
	av = 2
	goto ac
l:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	f = V - 16
	Fn2371(m, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ay = V - 8
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bG == 0 {
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = V - 12
	Fn2363(m, b+104, b+96, bI, bJ, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[14])) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bM {
		goto ae
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO <= A {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	aB = 0
	bP = Fn11843(m, b+92, aB, 9242975, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC != 0 {
		goto ah
	}
ai:
	k = aB
	I = 1
	l = f
	goto d
B:
	aw = 3
	goto C
D:
	ax = 2
	goto E
ad:
	az = 0
	Fn11869(m, az, 8584849, az)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
ae:
	Fn2379(m, f, 8926615)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	aD = 2
	bU = Fn9488(m, A, aD, aD)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = aE
	c = bU
	aF = aE
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aG == -1 {
		goto ak
	}
	aH = aG
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = B << 1
	if aI != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	W = *(*int32)(unsafe.Add(a, uint32(ay)))
	C = b + 92
	g = aF + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	X = b + 60
	bY = m.G0
	h = bY - 80
	m.G0 = h
	if e == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bZ {
		goto i
	}
	if W == 0 {
		goto r
	}
	if c == 0 {
		goto r
	}
	if X != 0 {
		goto ao
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
i:
	m.G0 = h + 80
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H != 15 {
		goto ap
	}
	Fn9438(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = 2
	co = Fn9488(m, cn, aV, aV)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2371(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = cs
	c = co
	aF = cq
	goto aj
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == -1 {
		goto q
	}
	if aA <= A {
		goto q
	}
	goto ag
ah:
	Fn2377(m, f, 1, aC)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ai
aq:
	aW = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*uint16)(unsafe.Add(a, uint32(ab+ct<<1))) = uint16(aW)
	k = ab
	I = aW
	l = f
	goto d
ak:
	aH = B
	goto al
am:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, c, bW, aI)
	goto an
ao:
	if C != 0 {
		goto ar
	}
as:
	Y = 0
at:
	aK = Y + 2
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y))))
	if b0 != 0 {
		Y = aK
		goto at
	}
	s = (aK - 2) >> 1
au:
	d = h + 16
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	if c == aL {
		goto av
	}
	if g < s {
		goto s
	}
	if s < -1 {
		goto s
	}
	if 0 <= g {
		goto aw
	}
s:
	b2 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32, int32) int32)(m, W, d, bX, b4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	aR = h + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if F < 0 {
		goto ax
	}
	j = F >> 5
ay:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 0 {
		goto az
	}
	aS = j
aA:
	aT = aS
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ce
	if C != 0 {
		goto aC
	}
aD:
	cf = Fn26647(m, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto i
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 <= aJ {
		s = aJ
		goto au
	}
	goto as
av:
	b1 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b1)
	goto t
aw:
	if s == -1 {
		goto aE
	}
	E = s
aF:
	if E <= 1023 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	aQ = 65504
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	goto t
aE:
	if g == 0 {
		Z = c
		goto u
	}
	aM = g << 1
	D = c
	aN = aM
aI:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if b3 == 0 {
		Z = D
		goto u
	}
	aO = 2
	aP = aN - aO
	if aP != 0 {
		D = D + aO
		aN = aP
		goto aI
	}
	Z = c + aM
u:
	E = (Z - c) >> 1
	goto aF
aG:
	aQ = E << 5
	goto aH
ax:
	j = b9
	goto ay
az:
	if g < 0 {
		goto v
	}
	if F&1 != 0 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(aR)))
	if g == 0 {
		goto w
	}
	if r != 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	aT = j
	goto aB
w:
	if j <= 0 {
		G = r
		goto j
	}
	if g < j {
		G = r
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto aJ
	}
	aa = cb
aK:
	if aa == r {
		G = r
		goto j
	}
	Fn26902(m, r, aa, j)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	G = cc
j:
	cd = Fn26906(m, G, g, j, e)
	a = m.M
	aS = cd
	goto aA
aJ:
	aa = h + 22
	goto aK
aC:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	goto aD
x:
	goto aq
ap:
	if H == -124 {
		goto aL
	}
	if H <= 0 {
		ab = c
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = H
	Fn2379(m, f, 8924174)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	k = c
	I = 1
	l = f
	goto d
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = 2
	ci = Fn9490(m, c, ch, aU, aU)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn2371(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ab = ci
	goto x
F:
	Fn9438(m, aX)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto G
H:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cw = Fn2365(m, k, cv, l+4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn9438(m, k)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[14])) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cA <= 0 {
		goto aM
	}
	Fn2379(m, l, 9163981)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = cw
	goto c
I:
	Fn9438(m, k)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, aF, Y, b, Z, aG, w, aH, L, aI, aJ, aa, ab, aK, s, ac int32
	var N, aL, aM, ad, aN, aO, O, aP, aQ, ae, aR, aS, af, o, ag, aT int32
	var aU, aV, aW, ah, ai, aX, aY, x, aZ, t, a0, a1, a2, p, a3, aj int32
	var y, a4, n, a5, a6, a7, a8, a9, ba, bb, j, ak, bc, h, z, bd int32
	var A, B, C, D, d, e, be, al, am, bf, an, P, bg, k, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, q, bq, ao, br, ap, bs, aq, ar, Q int32
	var u, E, bt, F, G, H, I, f, g, bu, as, at, bv, au, R, bw int32
	var l, bx, by, bz, bA, bB, bC, bD, bE, bF, r, bG, av, bH, aw, bI int32
	var ax, ay, S, v, c, az, J, aA, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, aB, T, bW, bX, aC, bY, K, bZ, aD, aE, U int32
	var V, W, X, b0 int32
	var b1, b2, b3, b4 int64
	i = 0
	aF = m.G0
	Y = 48
	b = aF - Y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	Fn2371(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-5) <= 4294967291 {
		goto t
	}
	L = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto u
	}
	aa = 1
	ab = Fn9542(m, L, aa)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ab != 0 {
		s = ab
		goto j
	}
	U = L
	V = 9
	W = aa
	X = 4
k:
	Fn9525(m, V, W, 0, X, U)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
t:
	Fn9524(m, 1, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	U = i
	V = Z
	W = i
	X = 0
	goto k
j:
	ac = 0
	if w == 1 {
		o = ac
		goto l
	}
	N = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 4 {
		goto v
	}
	ad = 2
	aN = Fn9548(m, N, b+20, ad)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		aD = N
		aE = ad
		goto m
	}
w:
	if uint32(w) < 3 {
		o = ac
		goto l
	}
	O = l0 + 80
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aP == 4 {
		goto x
	}
	ae = 3
	aR = Fn9548(m, O, b+16, ae)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		aD = O
		aE = ae
		goto m
	}
y:
	if w == 4 {
		goto z
	}
	af = 0
A:
	o = af
l:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ag == 0 {
		goto B
	}
	if 2147483647 <= uint32(ag) {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aV != 1 {
		goto D
	}
	ah = 0
	if o == ah {
		p = ah
		goto n
	}
	ai = Fn11253(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aY != 10 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if aZ != 0 {
		goto F
	}
	t = x + 8
G:
	Fn11797(m, t)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	p = t
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	b1 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	y = b + 44
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a4 <= aj {
		goto H
	}
I:
	j = 0
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[14])) = ak
	if 0 < ak {
		goto J
	}
	h = s + 16
	if l2 == 0 {
		goto K
	}
	E = Fn9476(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4329327034368
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = E + 16
	H = b + 24
	I = m.G0
	f = I + -64
	m.G0 = f
	g = b + 44
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bu {
		v = i
		goto c
	}
	if H != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	v = i
c:
	m.G0 = f - -64
	c = E
	az = 1008
	J = v
N:
	if J < az {
		goto O
	}
P:
	Fn23931(m, j)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	s = aJ
	goto j
m:
	U = aD
	V = 9
	W = aE
	X = 0
	goto k
v:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	goto w
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	goto y
z:
	af = l0 + 96
	goto A
B:
	Fn9538(m, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 1, 8541441, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
D:
	Fn9533(m, 3, 9172108, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
F:
	a1 = Fn9640(m, x, ai)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto b
	}
	p = x + 8
	goto n
E:
	t = o
	goto G
H:
	n = Fn25405(m, 12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if n == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 24328752
	a6 = Fn25463(m, 9172102, 0, y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a6
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a8 <= 0 {
		j = n
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.T0[ba].(func(*base.Module, int32))(m, n)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto I
Q:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	j = 0
	goto o
J:
	Fn2372(m, 0, 8871582)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	z = Fn9473(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 1095216660480
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	A = *(*int32)(unsafe.Add(a, uint32(s)+12))
	B = z + 16
	C = b + 24
	D = m.G0
	d = D + -64
	m.G0 = d
	e = b + 44
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < be {
		u = i
		goto d
	}
	if C != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	u = i
d:
	m.G0 = d - -64
	c = z
	az = 255
	J = u
	goto N
T:
	if h == 0 {
		goto U
	}
	if A < -1 {
		goto g
	}
V:
	if B == 0 {
		goto g
	}
	if h == 0 {
		goto p
	}
	if h != B {
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	u = i
	goto d
R:
	al = int32(*(*int16)(unsafe.Add(a, uint32(C))))
	if 15 < al {
		goto T
	}
	goto S
p:
	am = al - 2
	if am != 0 {
		goto W
	}
X:
	if A < 0 {
		goto Y
	}
	an = A
Z:
	P = 0
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if P < bg {
		u = P
		goto d
	}
	k = D + -48
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23948636
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 255
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+58)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+36))
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b3
	m.T0[bl].(func(*base.Module, int32, int32, int32, int32, int32))(m, j, D+-56, k, D+-16, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bp {
		Q = P
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if bq != 0 {
		goto aa
	}
	ao = 255
	if e == 0 {
		goto e
	}
	if q < 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < br {
		goto e
	}
	if q < ao {
		goto ab
	}
	if ao == q {
		goto ac
	}
	aq = 15
ad:
	ar = aq
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
e:
	Q = q
q:
	u = Q
	goto d
U:
	if A == 0 {
		goto V
	}
	goto g
W:
	base.MemoryFill(m, b+26, int32(0), am)
	goto X
Y:
	bf = Fn27955(m, h)
	a = m.M
	an = bf
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
	Q = q
	goto q
ab:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(B+q))) = uint8(ap)
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs == -124 {
		ar = ap
		goto ae
	}
	goto e
ac:
	aq = -124
	goto ad
af:
	if h == 0 {
		goto ag
	}
	if F < -1 {
		goto h
	}
ah:
	if G == 0 {
		goto h
	}
	if h == 0 {
		goto r
	}
	if h != G {
		goto r
	}
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	v = i
	goto c
L:
	as = int32(*(*int16)(unsafe.Add(a, uint32(H))))
	if 15 < as {
		goto af
	}
	goto M
r:
	at = as - 2
	if at != 0 {
		goto ai
	}
aj:
	if F < 0 {
		goto ak
	}
	au = F
al:
	R = 0
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if R < bw {
		v = R
		goto c
	}
	l = I + -48
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l))) = 23948636
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1008
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = h
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+58)) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b4
	m.T0[bB].(func(*base.Module, int32, int32, int32, int32, int32))(m, j, I+-56, l, I+-16, g)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bF {
		S = R
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if bG != 0 {
		goto am
	}
	av = 1008
	if g == 0 {
		goto f
	}
	if r < 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bH {
		goto f
	}
	if r < av {
		goto an
	}
	if av == r {
		goto ao
	}
	ax = 15
ap:
	ay = ax
aq:
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
f:
	S = r
s:
	v = S
	goto c
ag:
	if F == 0 {
		goto ah
	}
	goto h
ai:
	base.MemoryFill(m, b+26, int32(0), at)
	goto aj
ak:
	bv = Fn27955(m, h)
	a = m.M
	au = bv
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(g))) = 15
	S = r
	goto s
an:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(G+r))) = uint8(aw)
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if bI == -124 {
		ay = aw
		goto aq
	}
	goto f
ao:
	ax = -124
	goto ap
ar:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(c+J+16))) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if p != 0 {
		goto as
	}
at:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bU == 0 {
		goto au
	}
	T = 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bW&64 != 0 {
		K = T
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = bX - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		K = T
		goto i
	}
	Fn9438(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	K = T
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	Fn23931(m, j)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[14])) = aA
	if aA <= 0 {
		goto ar
	}
	Fn2372(m, 0, 8825177)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto P
as:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bN&64 == 0 {
		goto av
	}
aw:
	Fn9576(m, p, 8471847, 6, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	Fn9574(m, p, 8462529, 23, base.B2i32(bQ != 0))
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9572(m, p, 8515591, 6, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto at
av:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
	goto aw
au:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		goto ax
	}
	aB = 262
ay:
	K = aB
	goto i
ax:
	aB = 6
	goto ay
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, a2, c, a3, aj, ak, a4, u, a5, al, am, a6, an, a7, v, ao int32
	var ap, a8, aq, O, P, Q, ar, as, at, a9, au, R, ba, av, bb, aw int32
	var w, x, y, z, bc, j, bd, be, bf, n, bg, A, S, T, ax, U int32
	var o, p, V, bh, bi, ay, az, aA, B, C, bj, bk, bl, aB, bm, q int32
	var W, X, aC, Y, r, s, Z, bn, bo, aD, aE, aF, D, E, bp, bq int32
	var br, aG, aH, bs, aI, bt, bu, bv, g, bw, bx, by, bz, h, d, aJ int32
	var e, bA, bB, bC, bD, bE, F, bF, b, f, bG, aK, bH, bI, aa, bJ int32
	var bK, bL, bM, G, ab, aL, ac, aM, aN, aO, bN, bO, t, bP, bQ, bR int32
	var ad, ae, bS, bT, bU, af, bV, bW, bX, bY, aP, bZ, aQ, aR, b0, b1 int32
	var H, b2, b3, b4, I, aS, J, b5, b6, b7, ag, b8, b9, ca, cb, K int32
	var aT, ah, aU, aV, aW, cc, cd, L, ce, cf, cg, aX, aY, k, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, i, aZ, cq, a0, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, a1, cG, N, cH, cI int32
	var ai, cJ, cK, cL int64
	_, _ = cs, cz
	l = 0
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	Fn2371(m, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(aj-3) <= 4294967293 {
		goto z
	}
	u = l1 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if a5 != 6 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an != 0 {
		v = an
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, 12))
	aq = 0
	O = a7
B:
	P = 0
	if aj == 1 {
		j = P
		goto e
	}
	Q = l1 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if ar != 6 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au == 0 {
		j = P
		goto e
	}
	R = au
D:
	ba = *(*int32)(unsafe.Add(a, uint32(R)+12))
	av = R + 16
	bb = Fn27955(m, av)
	a = m.M
	if ba == bb {
		j = av
		goto e
	}
	aw = 2
E:
	w = 9
	x = Q
	y = 17
	z = aw
g:
	Fn9525(m, w, z, 0, y, x)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
a:
	return
e:
	if 158 <= uint32(O) {
		goto F
	}
	if O != 0 {
		goto G
	}
	be = Fn2382(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = be
H:
	bg = Fn27948(m, l0, 8826753)
	a = m.M
	if bg == 0 {
		goto b
	}
	A = 0
	S = 8689042
I:
	T = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax == T {
		B = S
		C = T
		goto h
	}
	U = n + 1
	o = S
	p = ax
J:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if V == 0 {
		goto K
	}
	if p == V {
		goto n
	}
	bh = Fn27806(m, p)
	a = m.M
	bi = Fn27806(m, V)
	a = m.M
	if bh == bi {
		goto n
	}
	B = o
	C = p
h:
	bj = Fn27806(m, C)
	a = m.M
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bl = Fn27806(m, bk)
	a = m.M
	if bj-bl != 0 {
		goto L
	}
	if A&131072 != 0 {
		goto b
	}
	bm = Fn27948(m, l0, 8846710)
	a = m.M
	if bm == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto f
z:
	ak = 1
	Fn9524(m, ak, 2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = ak
	x = l
	y = l
	z = l
	goto g
m:
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a8 = Fn27955(m, v+ao)
	a = m.M
	if ap == a8 {
		aq = v
		O = ap
		goto B
	}
	w = 9
	x = u
	y = ao
	z = 1
	goto g
A:
	al = 1
	am = Fn9542(m, u, al)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if am != 0 {
		v = am
		goto m
	}
	w = 9
	x = u
	y = 16
	z = al
	goto g
C:
	if ar == 1 {
		j = P
		goto e
	}
	as = 2
	at = Fn9542(m, Q, as)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if at != 0 {
		R = at
		goto D
	}
	aw = as
	goto E
F:
	Fn2376(m, 1, 8750858)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto f
G:
	n = aq + 16
	goto H
o:
	if j == 0 {
		goto N
	}
	h = j
O:
	d = 512
	aJ = 0
P:
	e = Fn9486(m, aJ, d<<1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn27948(m, l0, 8846710)
	a = m.M
	if bB == 0 {
		goto Q
	}
	bE = Fn27948(m, l0, 8453634)
	a = m.M
	if bE == 0 {
		goto R
	}
	ch = Fn27948(m, l0, 8672761)
	a = m.M
	if ch == 0 {
		goto S
	}
	ck = Fn27948(m, l0, 8470609)
	a = m.M
	if ck == 0 {
		goto T
	}
	cn = Fn27948(m, l0, 8826753)
	a = m.M
	if cn != 0 {
		i = d
		goto d
	}
	co = Fn25490(m, g, h, e, d, c+28)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	i = co
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < aZ {
		goto U
	}
V:
	if d < i {
		d = i
		aJ = e
		goto P
	}
	if j == 0 {
		goto W
	}
X:
	a0 = Fn2365(m, e, i, c+28)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if a0 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	cs = Fn11843(m, c+24, 0, 9163895, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn2376(m, cu, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn9438(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	N = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = N
	if g != 0 {
		goto Z
	}
p:
	if e == 0 {
		goto f
	}
	Fn9438(m, e)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto f
b:
	bu = Fn9494(m, n)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = bu
	goto o
aa:
	B = az
	C = T
	goto h
K:
	B = o
	C = p
	goto h
n:
	ay = 1
	az = o + ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aA != 0 {
		U = U + ay
		o = az
		p = aA
		goto J
	}
	goto aa
L:
	aB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	if aB != 0 {
		A = A + 4
		S = aB
		goto I
	}
	goto b
ab:
	if q&131072 != 0 {
		goto b
	}
	if int64(1)<<(uint(ai)%64)&1196268651021410 == 0 {
		goto ac
	}
	aH = 20843280
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(aH+q)))
	aI = Fn9494(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aI != 0 {
		g = aI
		goto o
	}
	goto b
M:
	q = 0
	W = 8689042
	ai = 0
ae:
	X = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC == X {
		D = W
		E = X
		goto j
	}
	Y = n + 1
	r = W
	s = aC
af:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z == 0 {
		goto ag
	}
	if s == Z {
		goto q
	}
	bn = Fn27806(m, s)
	a = m.M
	bo = Fn27806(m, Z)
	a = m.M
	if bn == bo {
		goto q
	}
	D = r
	E = s
j:
	bp = Fn27806(m, E)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	br = Fn27806(m, bq)
	a = m.M
	if bp-br == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	if aG != 0 {
		q = q + 4
		W = aG
		ai = ai + 1
		goto ae
	}
	goto b
ah:
	D = aE
	E = X
	goto j
ag:
	D = r
	E = s
	goto j
q:
	aD = 1
	aE = r + aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aF != 0 {
		Y = Y + aD
		r = aE
		s = aF
		goto af
	}
	goto ah
ac:
	aH = 20843488
	goto ad
N:
	bw = Fn2382(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn9494(m, bw)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	h = by
	goto O
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	N = 262
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	cz = Fn11843(m, c+24, 0, 8568289, c+16)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn2376(m, cB, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn9438(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a1 = 2
	if j != 0 {
		N = a1
		goto i
	}
	Fn9438(m, h)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	N = a1
	goto i
Q:
	bC = Fn25486(m, g, h, e, d, c+28)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	i = bC
	goto d
R:
	F = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	f = c + 28
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if F < bG {
		k = F
		goto c
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	if aK <= d {
		goto aj
	}
ak:
	aX = F
	aY = 1
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	k = aX
c:
	m.G0 = b + 96
	i = k
	goto d
r:
	if g == 0 {
		goto am
	}
	aa = g
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	bJ = Fn27955(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	Fn26431(m, b+36, b+16, b+92)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < bL {
		goto ao
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bM == 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bN = Fn25487(m, 8764595, h, 23949824, 0, aO, aO, e, d, b+24)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	t = bN
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bP != 0 {
		goto aq
	}
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto t
	}
	if ad != 15 {
		goto t
	}
	ae = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae < bS {
		I = ae
		goto u
	}
	if g == 0 {
		goto as
	}
	af = g
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	bV = Fn27955(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	cK = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	Fn26431(m, b+36, b, b+92)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < bX {
		goto au
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bY == 0 {
		goto av
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b0 = Fn25487(m, 8764595, h, 23949844, aQ, aR, aR, e, aQ, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	H = b0
v:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if b2 == 0 {
		I = H
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25407(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	I = H
u:
	if t < I {
		goto aw
	}
	aS = t
ax:
	k = aS
	goto c
aj:
	if e != 0 {
		goto r
	}
	if d == 0 {
		goto r
	}
	goto ak
am:
	bH = Fn25518(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aa = bH
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = F
	goto s
ap:
	G = 0
	ab = b + 24
	if ab == G {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 0 < aL {
		goto k
	}
	if G < d {
		goto ay
	}
	if d == G {
		goto az
	}
	aM = 15
aA:
	aN = aM
aB:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
k:
	t = G
	goto s
ay:
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(e+ac))) = uint16(ac)
	if aL == -124 {
		aN = ac
		goto aB
	}
	goto k
az:
	aM = -124
	goto aA
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25407(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ar
t:
	if ad != -127 {
		aX = t
		aY = ad
		goto al
	}
	J = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if J < b5 {
		k = J
		goto c
	}
	if e != 0 {
		goto w
	}
	if d == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	k = J
	goto c
as:
	bT = Fn25518(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	af = bT
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	H = ae
	goto v
av:
	aP = 0
	if f == aP {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bZ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -124
x:
	H = aP
	goto v
aw:
	aS = I
	goto ax
w:
	if g == 0 {
		goto aC
	}
	ag = g
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	b8 = Fn27955(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	cL = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	Fn26431(m, b+36, b+8, b+92)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < ca {
		goto aE
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cb == 0 {
		goto aF
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cc = Fn25487(m, 8764595, h, 23949844, 0, aW, aW, e, d, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	L = cc
y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ce == 0 {
		k = L
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25407(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	k = L
	goto c
aC:
	b6 = Fn25518(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ag = b6
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	L = J
	goto y
aF:
	K = 0
	if f == K {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aT {
		goto l
	}
	if K < d {
		goto aG
	}
	if d == K {
		goto aH
	}
	aU = 15
aI:
	aV = aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
l:
	L = K
	goto y
aG:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(e+ah))) = uint16(ah)
	if aT == -124 {
		aV = ah
		goto aJ
	}
	goto l
aH:
	aU = -124
	goto aI
S:
	ci = Fn25488(m, g, h, e, d, c+28)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = ci
	goto d
T:
	cl = Fn25489(m, g, h, e, d, c+28)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	i = cl
	goto d
U:
	if aZ != 15 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto V
W:
	Fn9438(m, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto X
Z:
	Fn9438(m, g)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn3654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, a6, e, G, af, a7, H, a8, a9, ag, ah, ba, I, J, bb, bc int32
	var ai, aj, bd, K, ak, L, al, am, an, be, bf, q, ao, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, N, ap int32
	var h, i, O, aq, ar, j, P, Q, R, as, at, au, S, T, U, av int32
	var aw, ax, ay, bx, az, by, bz, bA, bB, bC, bD, aA, aB, V, W, X int32
	var Y, bE, d, y, z, bF, A, Z, bG, aa, n, bH, bI, bJ, aC, v int32
	var B, w, aD, aE, aF, b, ab, r, x, aG, s, bK, aH, C, bL, bM int32
	var bN, bO, bP, bQ, aI, ac, bR, bS, bT, bU, bV, bW, bX, bY, aJ, aK int32
	var aL, aM, bZ, aN, aO, b0, aP, o, f, aQ, D, b1, ad, t, b2, c int32
	var aR, u, b3, aS, b4, aT, b5, b6, b7, b8, aU, aV, aW, aX, b9, aY int32
	var aZ, ca, a0, p, g, a1, cb, E, F, a2, cc, cd, ce, a3, cf, cg int32
	var ch, k, ae, a4, ci, cj, ck, a5 int32
	var cl int64
	_, _, _, _ = bK, bW, b3, b6
	l = 0
	a6 = m.G0
	e = a6 - 848
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-4) <= 4294967292 {
		goto Q
	}
	H = l0 + 48
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a8 == 6 {
		goto R
	}
	ag = 1
	ah = Fn9542(m, H, ag)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	if ah == 0 {
		aA = H
		aB = ag
		goto B
	}
	I = ah
S:
	if G == 1 {
		goto T
	}
	J = l0 - -64
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bb == 6 {
		goto U
	}
	ai = 2
	aj = Fn9542(m, J, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	if aj == 0 {
		aA = J
		aB = ai
		goto B
	}
	K = aj
V:
	ak = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if G != 3 {
		q = l
		goto q
	}
	L = l0 + 80
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if al != 6 {
		goto W
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	q = bf
q:
	if ak != 0 {
		goto X
	}
	j = l
Y:
	P = j & int32(uint32(j)>>8) & 255
	if P != 0 {
		goto Z
	}
	az = 48
	if j&az == az {
		goto aa
	}
	if j&8192 != 0 {
		goto ab
	}
	if j&4096 == 0 {
		d = j
		y = q
		goto l
	}
	if j&128 != 0 {
		goto ac
	}
	if j&32768 == 0 {
		d = j
		y = q
		goto l
	}
	Fn9533(m, 2, 8537157, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto d
	}
e:
	m.G0 = e + 848
	return
l:
	z = Fn3616(m, y, 3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = I + 16
	A = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	cl = *(*int64)(unsafe.Add(a, _consts[18]))
	Z = Fn9485(m, A+17)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = base.I64_rotl(cl, int64(32))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Z
	aa = Z + 16
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aa + A
	if A != 0 {
		goto ad
	}
	k = Z
	ae = aa
ae:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae - k - 16
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a4)
	if z != 22730240 {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if ci == 4 {
		goto C
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cj | 512
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ck&64 != 0 {
		goto af
	}
	a5 = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a5
	goto e
r:
	Fn9525(m, V, X, 0, Y, W)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto d
	}
	goto e
Q:
	af = 1
	Fn9524(m, af, 3)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		V = af
		W = l
		X = l
		Y = 0
		goto r
	}
d:
	return
B:
	V = 9
	W = aA
	X = aB
	Y = 4
	goto r
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = a9
	goto S
T:
	d = 65552
	y = l
	goto l
U:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bc
	goto V
W:
	if al == 1 {
		q = l
		goto q
	}
	am = 3
	an = Fn9542(m, L, am)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	if an != 0 {
		q = an
		goto q
	}
	V = 9
	W = L
	X = am
	Y = 5
	goto r
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_extend8_s(h)
	Fn9533(m, 2, 9267576, e+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	goto e
X:
	ao = K + 16
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	br = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	N = ao
	ap = l
ai:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if h == 65 {
		O = 7
		goto D
	}
	if h != 97 {
		goto aj
	}
	O = 1792
D:
	aq = O | ap
	ar = N + 1
	if uint32(ar) < uint32(ao+ak) {
		N = ar
		ap = aq
		goto ai
	}
	j = aq
	goto Y
c:
	O = int32(1) << (uint(i) % 32)
	goto D
ak:
	if h == bh {
		i = 1
		goto c
	}
	if h == bi {
		i = 2
		goto c
	}
	if h == bj {
		i = 3
		goto c
	}
	if h == bk {
		i = 4
		goto c
	}
	if h == bl {
		i = 5
		goto c
	}
	if h == bm {
		i = 6
		goto c
	}
	if h == bn {
		i = 7
		goto c
	}
	if h == bo {
		i = 8
		goto c
	}
	if h == bp {
		i = 9
		goto c
	}
	if h == bq {
		i = 10
		goto c
	}
	if h == br {
		i = 11
		goto c
	}
	if h == bs {
		i = 12
		goto c
	}
	if h == bt {
		i = 13
		goto c
	}
	if h == bu {
		i = 14
		goto c
	}
	if h == bv {
		i = 15
		goto c
	}
	if h != bw {
		goto ah
	}
	i = 16
	goto c
aj:
	if h != bg {
		goto ak
	}
	i = 0
	goto c
Z:
	Q = 0
	if P&1 == Q {
		goto al
	}
	S = Q
am:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[19]))))
	switch U - 78 {
	case 0, 4:
		goto an
	default:
		aw = U
	}
ao:
	switch T - 110 {
	case 0, 4:
		goto ap
	default:
		ay = T
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = base.I32_extend8_s(ay)
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_extend8_s(aw)
	Fn9533(m, 2, 8537227, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	goto e
al:
	R = P
	as = Q
ar:
	at = 1
	au = as + at
	if R&2 == 0 {
		R = int32(uint32(R) >> (uint(at) % 32))
		as = au
		goto ar
	}
	S = au
	goto am
an:
	if j&1 != 0 {
		goto as
	}
	av = U
at:
	aw = av
	goto ao
as:
	av = 65
	goto at
ap:
	if j&256 != 0 {
		goto au
	}
	ax = T
av:
	ay = ax
	goto aq
au:
	ax = 97
	goto av
aa:
	Fn9533(m, 2, 8537264, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	goto e
ab:
	if j&128 != 0 {
		goto aw
	}
	if j&32768 == 0 {
		d = j
		y = q
		goto l
	}
	Fn9533(m, 2, 8537192, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	goto e
aw:
	Fn9533(m, 2, 8537334, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	goto e
ac:
	Fn9533(m, 2, 8537299, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	goto e
ad:
	n = 0
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e+72, e+68, e+592+n<<2, 64-n, e+76)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto d
	}
	aC = bI + n
	if aC != 0 {
		goto ay
	}
	a3 = n
az:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if cf != 0 {
		n = a3
		goto ax
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+64))
	k = ch
	ae = cg
	goto ae
ay:
	v = aC - 1
	if v == 0 {
		goto aA
	}
	B = 0
	w = e + 80
aB:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aD
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(aD)
	aE = e + 592
	aF = 2
	b = *(*int32)(unsafe.Add(a, uint32(aE+B<<(uint(aF)%32))))
	ab = B + 1
	r = *(*int32)(unsafe.Add(a, uint32(aE+ab<<(uint(aF)%32))))
	x = e + 35
	aG = e + 36
	if b == 92 {
		goto h
	}
	if b == 39 {
		goto h
	}
	if b == 34 {
		goto h
	}
	if 92 < uint32(b-33) {
		goto h
	}
	if d&1 == 0 {
		goto h
	}
	f = b + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aQ != 0 {
		goto aC
	}
	D = w + 4
aD:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if b1 != 1 {
		goto aE
	}
	if ab == v {
		goto aF
	}
	ad = B + 2
aG:
	if uint32(ad) < uint32(v) {
		B = ad
		w = D
		goto aB
	}
	t = D
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if b2 == 0 {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e+592+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+592)) = cb
	E = t
	F = 1
s:
	a2 = e + 80
	cc = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cd = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.T0[cd].(func(*base.Module, int32, int32, int32, int32))(m, a2, (E-a2)>>2, e+40, base.B2i32(cc == 0))
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	a3 = F
	goto az
aF:
	E = D
	F = 0
	goto s
aA:
	t = e + 80
	goto aH
h:
	if d&2 == 0 {
		goto aJ
	}
	if !(25 < uint32(b&-33-65)) {
		f = b + 65248
		goto a
	}
aJ:
	if 9 < uint32(b-48) {
		goto aK
	}
	if d&4 != 0 {
		f = b + 65248
		goto a
	}
aK:
	if b != 32 {
		goto aL
	}
	if d&8 != 0 {
		f = 12288
		goto a
	}
aL:
	if d&48 == 0 {
		goto t
	}
	s = b - 65377
	bK = base.B2i32(62 < uint32(s))
	if 62 < uint32(s) {
		goto E
	}
	aH = 65552
	if d&aH != aH {
		goto E
	}
	C = b - 65376
	if 62 < uint32(r-65377) {
		goto m
	}
	if r == 65438 {
		goto aM
	}
	if r != 65439 {
		goto m
	}
	if 4 < uint32(b-65418) {
		goto m
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[36]))))
	f = bP + 12290
	goto a
t:
	if d&64 == 0 {
		goto n
	}
	aJ = 65509
	if b <= 125 {
		goto aN
	}
	if b != 126 {
		goto aO
	}
aP:
	f = 65507
	goto a
E:
	if 62 < uint32(s) {
		goto F
	}
	aI = 65568
	if d&aI != aI {
		goto F
	}
	ac = b - 65376
	if 62 < uint32(r-65377) {
		goto o
	}
	if r == 65438 {
		goto aQ
	}
	if r != 65439 {
		goto o
	}
	if 4 < uint32(b-65418) {
		goto o
	}
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[37]))))
	f = bU + 12290
	goto a
m:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[36]))))
	f = bQ | 12288
	goto a
aM:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) == 0 {
		goto aR
	}
	if C != 19 {
		goto m
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bN)
	f = 12532
	goto a
aR:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[36]))))
	f = bM + 12289
	goto a
F:
	bW = base.B2i32(62 < uint32(s))
	if 62 < uint32(s) {
		goto G
	}
	if d&16 == 0 {
		goto G
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))))
	f = bX | 12288
	goto a
o:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[37]))))
	f = bV | 12288
	goto a
aQ:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) != 0 {
		goto o
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[37]))))
	f = bS + 12289
	goto a
G:
	if 62 < uint32(s) {
		goto t
	}
	if d&32 == 0 {
		goto t
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))))
	f = bY | 12288
	goto a
f:
	f = o
	goto a
n:
	if d&3840 == 0 {
		goto u
	}
	aK = d & 256
	if b == 65340 {
		goto i
	}
	if b == 65287 {
		goto i
	}
	if b == 65282 {
		goto i
	}
	if 92 < uint32(b-65281) {
		goto i
	}
	if aK == 0 {
		goto i
	}
	f = b - 65248
	goto a
aS:
	if b == 92 {
		o = aJ
		goto f
	}
	goto n
aT:
	f = 8221
	goto a
aU:
	f = 8217
	goto a
aN:
	switch b - 34 {
	case 0:
		goto aT
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto aU
	default:
		goto aS
	}
aO:
	if b == 165 {
		o = aJ
		goto f
	}
	if b != 8254 {
		goto n
	}
	goto aP
u:
	if d&12288 == 0 {
		goto v
	}
	if 83 < uint32(b-12449) {
		goto H
	}
	if d&4096 == 0 {
		goto H
	}
	aL = b << 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[40]))))
	if aM != 0 {
		goto aV
	}
aW:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[41]))))
	f = bZ | 65280
	goto a
i:
	if d&512 == 0 {
		goto aX
	}
	if base.B2i32(25 < uint32(b-65345))&base.B2i32(26 <= uint32(b-65313)) == 0 {
		f = b - 65248
		goto a
	}
aX:
	if 9 < uint32(b-65296) {
		goto aY
	}
	if d&1024 != 0 {
		f = b - 65248
		goto a
	}
aY:
	if b != 12288 {
		goto aZ
	}
	if d&2048 != 0 {
		f = 32
		goto a
	}
aZ:
	if b != 8722 {
		goto u
	}
	if aK == 0 {
		goto u
	}
	f = 45
	goto a
v:
	if d&32896 == 0 {
		goto w
	}
	if d&128 == 0 {
		goto I
	}
	if base.B2i32(1 < uint32(b-12445))&base.B2i32(83 <= uint32(b-12353)) != 0 {
		goto I
	}
	f = b + 96
	goto a
H:
	if 82 < uint32(b-12353) {
		goto J
	}
	if d&8192 == 0 {
		goto J
	}
	aN = b << 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[42]))))
	if aO != 0 {
		goto a0
	}
a1:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[43]))))
	f = b0 | 65280
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aM | 65280
	goto aW
J:
	switch b - 12289 {
	case 0:
		o = 65380
		goto f
	case 1:
		goto a2
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto v
	case 11:
		goto a3
	case 12:
		goto a4
	default:
	}
	switch b - 12443 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	switch b - 12539 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
		goto v
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aO | 65280
	goto a1
a7:
	f = 65381
	goto a
a8:
	f = 65392
	goto a
a6:
	f = 65439
	goto a
a5:
	f = 65438
	goto a
a4:
	f = 65379
	goto a
a3:
	f = 65378
	goto a
a2:
	f = 65377
	goto a
w:
	if d&16384 == 0 {
		goto a9
	}
	aP = 92
	switch b - 65507 {
	case 0:
		goto K
	case 1:
		goto ba
	case 2:
		o = aP
		goto f
	default:
	}
	if b == 8254 {
		goto K
	}
	if b == 65340 {
		o = aP
		goto f
	}
ba:
	switch b&-2 - 8216 {
	case 0:
		o = 39
		goto f
	default:
	case 4:
		goto bb
	}
	f = b
	goto a
I:
	if d&32768 == 0 {
		goto w
	}
	if base.B2i32(1 < uint32(b-12541))&base.B2i32(83 <= uint32(b-12449)) != 0 {
		goto w
	}
	f = b - 96
	goto a
a9:
	f = b
	goto a
bb:
	o = 34
	goto f
K:
	f = 126
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aQ
	D = w + 8
	goto aD
aE:
	ad = ab
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(e+592+v<<2)))
	aR = e + 36
	if c == 92 {
		goto j
	}
	if c == 39 {
		goto j
	}
	if c == 34 {
		goto j
	}
	if 92 < uint32(c-33) {
		goto j
	}
	if d&1 == 0 {
		goto j
	}
	g = c + 65248
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if a1 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a1
	E = t + 8
	F = n
	goto s
j:
	if d&2 == 0 {
		goto bd
	}
	if !(25 < uint32(c&-33-65)) {
		g = c + 65248
		goto b
	}
bd:
	if 9 < uint32(c-48) {
		goto be
	}
	if d&4 != 0 {
		g = c + 65248
		goto b
	}
be:
	if c != 32 {
		goto bf
	}
	if d&8 != 0 {
		g = 12288
		goto b
	}
bf:
	if d&48 == 0 {
		goto x
	}
	u = c - 65377
	b3 = base.B2i32(62 < uint32(u))
	if 62 < uint32(u) {
		goto L
	}
	aS = 65552
	if d&aS != aS {
		goto L
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c-65376)+uint32(_consts[36]))))
	g = b4 | 12288
	goto b
x:
	if d&64 == 0 {
		goto p
	}
	aU = 65509
	if c <= 125 {
		goto bg
	}
	if c != 126 {
		goto bh
	}
bi:
	g = 65507
	goto b
L:
	if 62 < uint32(u) {
		goto bj
	}
	aT = 65568
	if d&aT == aT {
		b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c-65376)+uint32(_consts[37]))))
		g = b5 | 12288
		goto b
	}
bj:
	b6 = base.B2i32(62 < uint32(u))
	if 62 < uint32(u) {
		goto bk
	}
	if d&16 != 0 {
		b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
		g = b7 | 12288
		goto b
	}
bk:
	if 62 < uint32(u) {
		goto x
	}
	if d&32 == 0 {
		goto x
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	g = b8 | 12288
	goto b
g:
	g = p
	goto b
p:
	if d&3840 == 0 {
		goto y
	}
	aV = d & 256
	if c == 65340 {
		goto k
	}
	if c == 65287 {
		goto k
	}
	if c == 65282 {
		goto k
	}
	if 92 < uint32(c-65281) {
		goto k
	}
	if aV == 0 {
		goto k
	}
	g = c - 65248
	goto b
bl:
	if c == 92 {
		p = aU
		goto g
	}
	goto p
bm:
	g = 8221
	goto b
bn:
	g = 8217
	goto b
bg:
	switch c - 34 {
	case 0:
		goto bm
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto bn
	default:
		goto bl
	}
bh:
	if c == 165 {
		p = aU
		goto g
	}
	if c != 8254 {
		goto p
	}
	goto bi
y:
	if d&12288 == 0 {
		goto z
	}
	if 83 < uint32(c-12449) {
		goto M
	}
	if d&4096 == 0 {
		goto M
	}
	aW = c << 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[40]))))
	if aX != 0 {
		goto bo
	}
bp:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[41]))))
	g = b9 | 65280
	goto b
k:
	if d&512 == 0 {
		goto bq
	}
	if base.B2i32(25 < uint32(c-65345))&base.B2i32(26 <= uint32(c-65313)) == 0 {
		g = c - 65248
		goto b
	}
bq:
	if 9 < uint32(c-65296) {
		goto br
	}
	if d&1024 != 0 {
		g = c - 65248
		goto b
	}
br:
	if c != 12288 {
		goto bs
	}
	if d&2048 != 0 {
		g = 32
		goto b
	}
bs:
	if c != 8722 {
		goto y
	}
	if aV == 0 {
		goto y
	}
	g = 45
	goto b
z:
	if d&32896 == 0 {
		goto A
	}
	if d&128 == 0 {
		goto N
	}
	if base.B2i32(1 < uint32(c-12445))&base.B2i32(83 <= uint32(c-12353)) != 0 {
		goto N
	}
	g = c + 96
	goto b
M:
	if 82 < uint32(c-12353) {
		goto O
	}
	if d&8192 == 0 {
		goto O
	}
	aY = c << 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[42]))))
	if aZ != 0 {
		goto bt
	}
bu:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[43]))))
	g = ca | 65280
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aX | 65280
	goto bp
O:
	switch c - 12289 {
	case 0:
		p = 65380
		goto g
	case 1:
		goto bv
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto z
	case 11:
		goto bw
	case 12:
		goto bx
	default:
	}
	switch c - 12443 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	switch c - 12539 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
		goto z
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aZ | 65280
	goto bu
bA:
	g = 65381
	goto b
bB:
	g = 65392
	goto b
bz:
	g = 65439
	goto b
by:
	g = 65438
	goto b
bx:
	g = 65379
	goto b
bw:
	g = 65378
	goto b
bv:
	g = 65377
	goto b
A:
	if d&16384 == 0 {
		goto bC
	}
	a0 = 92
	switch c - 65507 {
	case 0:
		goto P
	case 1:
		goto bD
	case 2:
		p = a0
		goto g
	default:
	}
	if c == 8254 {
		goto P
	}
	if c == 65340 {
		p = a0
		goto g
	}
bD:
	switch c&-2 - 8216 {
	case 0:
		p = 39
		goto g
	default:
	case 4:
		goto bE
	}
	g = c
	goto b
N:
	if d&32768 == 0 {
		goto A
	}
	if base.B2i32(1 < uint32(c-12541))&base.B2i32(83 <= uint32(c-12449)) != 0 {
		goto A
	}
	g = c - 96
	goto b
bC:
	g = c
	goto b
bE:
	p = 34
	goto g
P:
	g = 126
	goto b
bc:
	E = t + 4
	F = n
	goto s
af:
	a5 = 6
	goto ag
}
func Fn3738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, aw, j, L, ax, W, n, o, R, f, w, S, x, p, ay, y int32
	var z, C, q, X, D, Y, Z, az, aa, aA, E, ab, N, ac, ad, ae int32
	var r, A, af, T, F, G, s, t, c, g, u, k, O, aB, ag, ah int32
	var U, ai, aj, aC, h, ak, aD, aE, b, v, al, H, am, an, aF, ao int32
	var aG, I, ap, P, aq, ar, as, J, at, au, av, i, l, d, e, Q int32
	var K, B int32
	_ = ay
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = V + aw
	L = l2 + l3<<2 - 4
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ax != 0 {
		goto u
	}
	W = 0
v:
	n = l2
	o = V
	R = W
j:
	if R != 0 {
		goto w
	}
	s = n
	t = o
h:
	if uint32(j) <= uint32(t) {
		K = s
		B = t
		goto d
	}
	if uint32(L) <= uint32(s) {
		K = s
		B = t
		goto d
	}
	c = s
	g = t
x:
	u = g + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == 27 {
		goto y
	}
	aj = base.I32_extend8_s(k)
	if 0 <= aj {
		goto z
	}
	if uint32((aj+95)&255) <= 62 {
		goto A
	}
	if u == j {
		goto B
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	h = g + 2
	ak = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(ak)%32))+uint32(_consts[44]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(ak)%32))+uint32(_consts[45]))))
	b = aD + aE
	if uint32(b) <= 137 {
		goto C
	}
	if uint32(b-10153) <= 908 {
		goto D
	}
	if uint32(b-1128) <= 93 {
		J = b<<1 + 22136288
		goto f
	}
	if 7807 < uint32(b) {
		goto E
	}
k:
	J = b<<1 + 22055104
f:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if at != 0 {
		goto F
	}
	au = -1
G:
	i = c
	l = au
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	s = i + 4
	t = h
	goto h
u:
	W = 1
	goto v
H:
	return (K - l2) >> 2
w:
	if uint32(j) <= uint32(o) {
		F = n
		G = o
		goto g
	}
	if uint32(L) <= uint32(n) {
		F = n
		G = o
		goto g
	}
	f = n
	w = o
I:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == 15 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = (S - 33) & 255
	ay = base.B2i32(89 < uint32(p))
	if 89 < uint32(p) {
		goto l
	}
	if x != 71 {
		goto l
	}
	y = 10528
e:
	z = y + S
	C = z - 33
	if uint32(z-10186) <= 184 {
		goto K
	}
	if uint32(z-10562) <= 171 {
		goto L
	}
	if 156 < uint32(z-10938) {
		goto i
	}
	if uint32(z-11043) <= 9 {
		goto M
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[46]))))
	if 61440 < uint32(E) {
		goto N
	}
	if 57344 < uint32(E) {
		goto O
	}
	ab = E
P:
	N = ab
m:
	if N != 0 {
		r = f
		A = N
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	F = f + 4
	G = w + 1
g:
	n = F
	o = G
	R = 0
	goto j
Q:
	F = T
	G = w + 1
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	F = f
	G = w + 1
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	af = w + 1
	T = r + 4
	if base.B2i32(uint32(af) < uint32(j))&base.B2i32(uint32(T) < uint32(L)) != 0 {
		f = T
		w = af
		goto I
	}
	goto Q
N:
	r = f
	A = E | 65536
	goto c
R:
	r = f
	A = q | 65536
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	r = f + 4
	A = ad
	goto c
o:
	ac = 8419
	if q == 0 {
		r = f
		A = ac
		goto c
	}
	ad = ac
	ae = q
	goto n
l:
	if 89 < uint32(p) {
		goto S
	}
	if x == 69 {
		y = 10152
		goto e
	}
S:
	if 89 < uint32(p) {
		goto T
	}
	if x == 70 {
		y = 10246
		goto e
	}
T:
	if 76 < uint32(p) {
		goto U
	}
	if x == 79 {
		y = 10622
		goto e
	}
U:
	if 75 < uint32(p) {
		goto V
	}
	if x == 80 {
		y = 10904
		goto e
	}
V:
	if 61 < uint32(p) {
		goto i
	}
	if x != 81 {
		goto i
	}
	y = 10998
	goto e
K:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[47]))))
	if C == 10263 {
		goto o
	}
	if uint32(z-10308) < 10 {
		goto o
	}
	if 61440 < uint32(q) {
		goto R
	}
	if 57344 < uint32(q) {
		goto W
	}
	X = q
X:
	N = X
	goto m
W:
	X = q | 983040
	goto X
L:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[48]))))
	if !(uint32(D) <= 61440) {
		r = f
		A = D | 65536
		goto c
	}
	if 57344 < uint32(D) {
		goto Y
	}
	Y = D
Z:
	N = Y
	goto m
Y:
	Y = D | 983040
	goto Z
M:
	Z = C << 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[49]))))
	aa = 127397
	aA = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[50]))))
	ad = az + aa
	ae = aA + aa
	goto n
O:
	ab = E | 983040
	goto P
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - B
	goto H
d:
	goto aa
ab:
	K = Q
	B = d
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Q = c + 4
	if uint32(j) <= uint32(d) {
		K = Q
		B = d
		goto d
	}
	if uint32(Q) < uint32(L) {
		c = Q
		g = d
		goto x
	}
	goto ab
y:
	O = -1
	if u == j {
		goto ac
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ag = g + 2
	if base.B2i32(aB == 36)&base.B2i32(ag != j) == 0 {
		goto ad
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	U = g + 3
	ai = ah - 69
	if 12 < uint32(ai) {
		d = U
		e = O
		goto a
	}
	if int32(1)<<(uint(ai)%32)&7175 == 0 {
		d = U
		e = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	n = c
	o = U
	R = 1
	goto j
ac:
	d = u
	e = O
	goto a
ad:
	d = ag
	e = O
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	s = c + 4
	t = u
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 65216
	s = c + 4
	t = u
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	K = c + 4
	B = u
	goto d
ae:
	i = c
	l = I | 65536
	goto b
af:
	av = -1
	if uint32(k-253) < 3 {
		goto p
	}
	if k == 160 {
		goto p
	}
	if k != 128 {
		d = h
		e = av
		goto a
	}
p:
	d = u
	e = av
	goto a
q:
	i = c
	l = b + 48508
	goto b
ag:
	if 1879 < uint32(b-8836) {
		goto af
	}
	goto q
E:
	if uint32(b-8272) <= 375 {
		J = b<<1 + 22122528
		goto f
	}
	if 387 < uint32(b-10716) {
		goto ag
	}
	J = b<<1 + 22118392
	goto f
C:
	switch b - 31 {
	case 0:
		d = h
		e = 65340
		goto a
	case 1:
		goto ah
	case 2:
		goto ai
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto k
	case 29:
		goto aj
	case 49:
		goto ak
	case 50:
		goto al
	default:
	}
	if b != 137 {
		goto k
	}
	d = h
	e = 65506
	goto a
al:
	d = h
	e = 65505
	goto a
ak:
	d = h
	e = 65504
	goto a
aj:
	d = h
	e = 65293
	goto a
ai:
	d = h
	e = 8741
	goto a
ah:
	d = h
	e = 65374
	goto a
D:
	if uint32(b) <= 10337 {
		goto am
	}
	if uint32(b-10529) <= 171 {
		goto an
	}
	if 156 < uint32(b-10905) {
		goto ao
	}
	if uint32(b-11010) <= 9 {
		goto ap
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[46]))))
	if 61440 < uint32(I) {
		goto ae
	}
	if 57344 < uint32(I) {
		goto aq
	}
	ap = I
ar:
	P = ap
r:
	if P != 0 {
		i = c
		l = P
		goto b
	}
ao:
	if 387 < uint32(b-10716) {
		goto q
	}
	J = b<<1 + 22118392
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	i = c + 4
	l = ar
	goto b
t:
	aq = 8419
	if v == 0 {
		i = c
		l = aq
		goto b
	}
	ar = aq
	as = v
	goto s
am:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[47]))))
	if b == 10263 {
		goto t
	}
	if uint32(b-10275) < 10 {
		goto t
	}
	if 57344 < uint32(v) {
		goto as
	}
	al = v
at:
	if uint32(v) <= 61440 {
		P = al
		goto r
	}
	i = c
	l = v | 65536
	goto b
as:
	al = v | 983040
	goto at
an:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[48]))))
	if !(uint32(H) <= 61440) {
		i = c
		l = H | 65536
		goto b
	}
	if 57344 < uint32(H) {
		goto au
	}
	am = H
av:
	P = am
	goto r
au:
	am = H | 983040
	goto av
ap:
	an = b << 1
	aF = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[49]))))
	ao = 127397
	aG = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[50]))))
	ar = aF + ao
	as = aG + ao
	goto s
aq:
	ap = I | 983040
	goto ar
F:
	au = at
	goto G
}
func Fn3899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, at, au, av, aw, ax, ay, S, cf, cg, az, aA, T, aB, u int32
	var aC, aD, aE, aF, aG, aH, aI, v, r, k, l, b, c, aJ, g, aK int32
	var h, d, U, aL, aM, aN, aO, aP, aQ, V, ch, ci, aR, aS, w, aT int32
	var aU, cj, W, ck, X, aV, aW, cl, x, y, aX, aY, aZ, a0, a1, a2 int32
	var Y, cm, cn, a3, a4, a5, a6, Z, a7, a8, a9, ba, bb, bc, bd, be int32
	var aa, co, cp, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ab, cq int32
	var cr, bq, br, bs, bt, bu, z, bv, bw, bx, A, by, bz, cs, bA, bB int32
	var bC, ac, ad, ct, bD, bE, bF, ae, af, s, n, B, C, cu, cv, cw int32
	var cx, bG, ag, ah, ai, bH, bI, bJ, bK, bL, bM, aj, cy, cz, bN, bO int32
	var ak, bP, cA, cB, D, E, bQ, bR, bS, bT, bU, bV, al, cC, cD, bW int32
	var bX, bY, bZ, am, cE, b0, b1, b2, F, G, H, I, J, an, K, L int32
	var N, O, P, Q, ao, t, i, ap, aq, b3, b4, cF, o, b5, R, b6 int32
	var b7, b8, b9, ar, cG, cH, ca, cb, as, cc, cI, cd, ce, e, f int32
	var j int64
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(l1) {
		goto g
	}
	aB = l2 + 8
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aC = int32(uint32(u) >> 4)
	aD = int32(uint32(u)>>1) & 7
	if l1 == 0 {
		ao = aD
		t = q
		i = p
		ap = u
		aq = aC
		b3 = aB
		goto h
	}
	aE = aD
	aF = q
	aG = p
	aH = u
	aI = aC
	v = aB
i:
	r = l0
	k = l1
	l = aE
	b = aF
	c = aG
	aJ = aH
	g = aI
j:
	aK = 1
	h = k - aK
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if aJ&aK != 0 {
		goto k
	}
	if d == 38 {
		goto l
	}
	if uint32(d-32) <= 94 {
		goto m
	}
	if 1114112 <= uint32(d) {
		goto n
	}
	cE = 38
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cE)
	b0 = 1
	an = r
	K = k
	L = l
	N = b + b0
	O = c
	P = b0
	Q = g
d:
	if K != 0 {
		r = an
		k = K
		l = L
		b = N
		c = O
		aJ = P
		g = Q
		goto j
	}
	ao = L
	t = N
	i = O
	ap = P
	aq = Q
	b3 = v
h:
	if l3 != 0 {
		goto o
	}
	cd = 1
	ce = 255
	*(*int32)(unsafe.Add(a, uint32(b3))) = ap&cd | ao&ce<<(uint(cd)%32) | aq&ce<<4
	e = t
	f = i
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return
g:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	au = 1
	av = p - at - 16
	aw = int32(uint32(av) >> (uint(au) % 32))
	if uint32(l1) < uint32(aw) {
		goto p
	}
	ax = l1
q:
	ay = ax + av
	S = Fn9502(m, at, au, ay, 17)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if S == 0 {
		e = q
		f = p
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	az = 16
	aA = S + az
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aE = int32(uint32(T)>>1) & 7
	aF = aA + (q - cg) - az
	aG = aA + ay
	aH = T
	aI = int32(uint32(T) >> 4)
	v = l2 + 8
	goto i
p:
	ax = aw
	goto q
b:
	return
c:
	an = r + 4
	K = h
	L = F
	N = G
	O = H
	P = I
	Q = J
	goto d
k:
	if uint32(d-32) <= 94 {
		goto r
	}
	if 1114112 <= uint32(d) {
		goto s
	}
	a7 = c - b
	if 65536 <= uint32(d) {
		goto t
	}
	if uint32(a7) <= 3 {
		goto u
	}
	bs = b
	bt = c
v:
	bu = 16
	z = bs
	bv = bt
	j = base.I64_extend_i32_u(d | g&255<<(uint(bu)%32))
	bw = bu
w:
	bx = bw + l
	A = bx & 255
	if uint32(A) < 6 {
		goto x
	}
	by = 6
	bz = A - by
	cs = base.I32_div_u_s(bz, by)
	bA = (cs + 1) & 3
	if bA != 0 {
		goto y
	}
	ae = A
	af = z
z:
	if uint32(bz) < 18 {
		ag = ae
		ah = af
		goto e
	}
	s = ae
	n = af
A:
	B = s - 24
	C = 63
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(B))%64)))&C)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-18))%64)))&C)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-12))%64)))&C)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-6))%64)))&C)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cx)
	bG = n + 4
	if 5 < uint32(B) {
		s = B
		n = bG
		goto A
	}
	ag = B
	ah = bG
e:
	F = ag
	G = ah
	H = bv
	I = 1
	J = base.I32_wrap_i64(j)
	goto c
r:
	U = k + 2
	if uint32(c-b) < uint32(U) {
		goto B
	}
	w = b
	aT = c
C:
	aU = l & 255
	if aU != 0 {
		goto D
	}
	W = w
E:
	ck = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ck)
	X = 0
	an = r
	K = k
	L = X
	N = W + 1
	O = aT
	P = X
	Q = X
	goto d
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aM = 1
	aN = c - aL - 16
	aO = int32(uint32(aN) >> (uint(aM) % 32))
	if uint32(U) < uint32(aO) {
		goto F
	}
	aP = U
G:
	aQ = aP + aN
	V = Fn9502(m, aL, aM, aQ, 17)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if V == 0 {
		e = b
		f = c
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = V
	aR = 16
	aS = V + aR
	w = aS + (b - ci) - aR
	aT = aS + aQ
	goto C
F:
	aP = aO
	goto G
D:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g<<(uint(6-aU)%32)&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cj)
	W = w + 1
	goto E
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	aV = 255
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&aV<<(uint(aW)%32) | g&aV<<4 | aW
	Fn3932(m, d, 2925, l2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x-y) < uint32(h) {
		goto H
	}
	a5 = y
	a6 = x
I:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	F = int32(uint32(Z)>>1) & 7
	G = a5
	H = a6
	I = Z
	J = int32(uint32(Z) >> 4)
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aY = 1
	aZ = x - aX - 16
	a0 = int32(uint32(aZ) >> (uint(aY) % 32))
	if uint32(h) < uint32(a0) {
		goto J
	}
	a1 = h
K:
	a2 = a1 + aZ
	Y = Fn9502(m, aX, aY, a2, 17)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if Y == 0 {
		e = y
		f = x
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Y
	a3 = 16
	a4 = Y + a3
	a5 = a4 + (y - cn) - a3
	a6 = a2 + a4
	goto I
J:
	a1 = a0
	goto K
t:
	if uint32(a7) <= 6 {
		goto L
	}
	bh = b
	bi = c
M:
	z = bh
	bv = bi
	j = base.I64_extend_i32_u(d&1023) | (base.I64_extend_i32_u((d<<6+62914560)&67043328) | base.I64_extend_i32_u(g)&255<<32) | 3623934976
	bw = 32
	goto w
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = 1
	ba = 7
	bb = c - a8 - 16
	bc = int32(uint32(bb) >> (uint(a9) % 32))
	if uint32(bc) <= uint32(ba) {
		goto N
	}
	bd = bc
O:
	be = bd + bb
	aa = Fn9502(m, a8, a9, be, 17)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if aa == 0 {
		e = b
		f = c
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aa
	bf = 16
	bg = aa + bf
	bh = bg + (b - cp) - bf
	bi = be + bg
	goto M
N:
	bd = ba
	goto O
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bk = 1
	bl = 4
	bm = c - bj - 16
	bn = int32(uint32(bm) >> (uint(bk) % 32))
	if uint32(bn) <= uint32(bl) {
		goto P
	}
	bo = bn
Q:
	bp = bo + bm
	ab = Fn9502(m, bj, bk, bp, 17)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if ab == 0 {
		e = b
		f = c
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ab
	bq = 16
	br = ab + bq
	bs = br + (b - cr) - bq
	bt = bp + br
	goto v
P:
	bo = bl
	goto Q
x:
	ag = bx
	ah = z
	goto e
y:
	bB = bA
	bC = A
	ac = z
R:
	ad = bC - 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(ad))%64)))&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ct)
	bD = 1
	bE = ac + bD
	bF = bB - bD
	if bF != 0 {
		bB = bF
		bC = ad
		ac = bE
		goto R
	}
	ae = ad
	af = bE
	goto z
f:
	F = l
	G = b1
	H = b2
	I = 0
	J = g
	goto c
l:
	ai = k + 1
	if uint32(c-b) < uint32(ai) {
		goto S
	}
	ak = b
	bP = c
T:
	cA = 11558
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(cA)
	b1 = ak + 2
	b2 = bP
	goto f
S:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bI = 1
	bJ = c - bH - 16
	bK = int32(uint32(bJ) >> (uint(bI) % 32))
	if uint32(ai) < uint32(bK) {
		goto U
	}
	bL = ai
V:
	bM = bL + bJ
	aj = Fn9502(m, bH, bI, bM, 17)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if aj == 0 {
		e = b
		f = c
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aj
	bN = 16
	bO = aj + bN
	ak = bO + (b - cz) - bN
	bP = bO + bM
	goto T
U:
	bL = bK
	goto V
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	b1 = b + 1
	b2 = c
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	Fn3932(m, d, 2925, l2)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(D-E) < uint32(h) {
		goto W
	}
	bY = E
	bZ = D
X:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	F = int32(uint32(am)>>1) & 7
	G = bY
	H = bZ
	I = am
	J = int32(uint32(am) >> 4)
	goto c
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bR = 1
	bS = D - bQ - 16
	bT = int32(uint32(bS) >> (uint(bR) % 32))
	if uint32(h) < uint32(bT) {
		goto Y
	}
	bU = h
Z:
	bV = bU + bS
	al = Fn9502(m, bQ, bR, bV, 17)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if al == 0 {
		e = E
		f = D
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = al
	bW = 16
	bX = al + bW
	bY = bX + (E - cD) - bW
	bZ = bV + bX
	goto X
Y:
	bU = bT
	goto Z
o:
	b4 = ao & 255
	if b4 != 0 {
		goto aa
	}
	o = t
ab:
	if ap&1 == 0 {
		e = o
		f = i
		goto a
	}
	if o == i {
		goto ac
	}
	as = o
	cc = i
ad:
	cI = 45
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cI)
	e = as + 1
	f = cc
	goto a
aa:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aq<<(uint(6-b4)%32)&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cF)
	o = t + 1
	goto ab
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = 1
	b6 = i - b5 - 16
	b7 = int32(uint32(b6) >> (uint(R) % 32))
	if uint32(b7) <= uint32(R) {
		goto ae
	}
	b8 = b7
af:
	b9 = b8 + b6
	ar = Fn9502(m, b5, R, b9, 17)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	if ar == 0 {
		e = o
		f = i
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ar
	ca = 16
	cb = ar + ca
	as = cb + (o - cH) - ca
	cc = b9 + cb
	goto ad
ae:
	b8 = R
	goto af
}
func Fn4303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, a8, b, G, U, a9, w, ba, V, W, bb, X, x, Y, bc, bd int32
	var Z, y, H, aa, ab, be, ac, ad, bf, o, p, q, r, bg, bh, k int32
	var d, ae, bi, I, bj, af, J, K, z, ag, bk, ah, ai, aj, ak, bl int32
	var s, A, al, bm, bn, bo, am, an, ao, bp, ap, bq, br, bs, bt, l int32
	var bu, g, bv, aq, ar, bw, bx, t, B, as, by, bz, bA, bB, at, bC int32
	var au, bD, bE, bF, L, av, aw, ax, bG, ay, h, bH, az, aA, bI, aB int32
	var f, C, aC, D, bJ, bK, bL, e, aD, aE, aF, aG, aH, bM, u, bN int32
	var bO, c, aI, aJ, bP, bQ, bR, bS, aK, bT, aL, bU, bV, bW, aM, bX int32
	var bY, bZ, b0, aN, b1, b2, b3, i, j, n, aO, N, b4, O, b5, b6 int32
	var b7, b8, aP, b9, ca, cb, aQ, cc, P, aR, aS, cd, E, aT, aU, aV int32
	var aW, ce, cf, cg, ch, aX, aY, Q, ci, aZ, cj, R, ck, S, cl, cm int32
	var F, a0, a1, a2, a3, cn, co, cp, cq, a4, cr, cs, a5, ct, a6, cu int32
	var a7, cv int32
	var T int64
	v = 0
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-4) <= 4294967292 {
		goto s
	}
	w = l0 + 48
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ba != 6 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if X != 0 {
		x = X
		goto g
	}
	Z = 0
u:
	y = Z + 16
	if G == 1 {
		goto v
	}
	H = l0 - -64
	aa = 9
	ab = 6
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if be != 7 {
		goto w
	}
	ac = 3
	if G != ac {
		k = 0
		goto h
	}
	ad = l0 + 80
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bf == 7 {
		goto x
	}
	o = ab
	p = aa
	q = ac
	r = ad
d:
	Fn9525(m, p, q, 0, o, r)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
y:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -4294967295
	Fn11865(m, a7, 9228203, b - -64)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	Fn11865(m, a6, 9228203, b+48)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	Fn11865(m, a5, 9228203, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9533(m, 2, 8413675, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto e
i:
	Fn9438(m, a4)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
j:
	cl = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn12050(m, y, S, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = F
	a0 = *(*int32)(unsafe.Add(a, _consts[55]))
	if a0 == 0 {
		goto B
	}
	a2 = a0
C:
	if uint32(F) <= 76 {
		goto D
	}
	a3 = 0
E:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[56]))))
	co = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	cp = Fn27816(m, cn+24457136, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn8924(m, 0, 2, 8579870, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a4 = S
	goto i
v:
	R = Fn9457(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	S = R
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ae == 0 {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bi&4 != 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = bl + 20
	A = 0
	al = ak * 24
G:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s-12))))
	if bm != 0 {
		goto H
	}
	am = A
I:
	an = 24
	ao = al - an
	if ao != 0 {
		s = s + an
		A = am
		al = ao
		goto G
	}
c:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bp) < 2 {
		goto J
	}
	ap = Fn11278(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ap
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if br&64 != 0 {
		l = ap
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bs - 1
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	l = bt
k:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	g = Fn9488(m, bu+2, 4, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	aq = g + 4
	ar = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ar != 0 {
		goto K
	}
	aw = aq
L:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if k == ax {
		S = g
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ay = bG + 1
	h = Fn9488(m, ay, 4, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	az = ay << 2
	if az != 0 {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aA != 0 {
		goto O
	}
	aS = h
P:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	Fn12050(m, y, g, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = E
	aT = *(*int32)(unsafe.Add(a, _consts[55]))
	if aT == 0 {
		goto Q
	}
	aV = aT
R:
	if uint32(E) <= 76 {
		goto S
	}
	aW = 0
T:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[56]))))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	cg = Fn27816(m, ce+24457136, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn8924(m, 0, 2, 8579870, b+16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
b:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX != 0 {
		goto U
	}
V:
	Fn9438(m, h)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a4 = g
	goto i
x:
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = bh
	goto h
s:
	U = 1
	Fn9524(m, U, 3)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		o = v
		p = U
		q = v
		r = v
		goto d
	}
a:
	return
g:
	Y = 16
	bc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bd = Fn27955(m, x+Y)
	a = m.M
	if bc == bd {
		Z = x
		goto u
	}
	o = Y
	p = 9
	q = 1
	r = w
	goto d
t:
	V = 1
	W = Fn9542(m, w, V)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if W != 0 {
		x = W
		goto g
	}
	o = 16
	p = 9
	q = V
	r = w
	goto d
w:
	o = ab
	p = aa
	q = 2
	r = H
	goto d
F:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == ae {
		goto c
	}
	if I == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = 0
	J = bj + 8
	K = af
	z = af
	ag = I << 4
W:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bk != 0 {
		goto X
	}
	ah = z
Y:
	ai = 16
	aj = ag - ai
	if aj != 0 {
		J = J + ai
		K = K + 1
		z = ah
		ag = aj
		goto W
	}
	goto c
X:
	if K != z {
		goto f
	}
	ah = z + 1
	goto Y
H:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if bn != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s-4)))
	if bo != A {
		goto f
	}
	am = A + 1
	goto I
J:
	l = d
	goto k
K:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = bx
	B = aq
	as = ar
Z:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	switch by {
	case 0:
		L = B
		goto l
	default:
	case 6:
		goto m
	}
	bz = Fn11640(m, t)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto m
	}
	Fn9438(m, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
aa:
	aw = L
	goto L
l:
	av = as - 1
	if av != 0 {
		t = t + (bw<<1&8 ^ 24)
		B = L
		as = av
		goto Z
	}
	goto aa
m:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = at + 16
	bD = Fn27955(m, au)
	a = m.M
	if bC == bD {
		*(*int32)(unsafe.Add(a, uint32(B))) = au
		L = B + 4
		goto l
	}
	Fn9533(m, 2, 8540492, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto e
M:
	base.MemoryFill(m, h, int32(0), az)
	goto N
O:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aB = 0
	f = bI
	C = h
	aC = aA
	D = v
ab:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bJ&4 != 0 {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = bK
	aD = bL
	aE = D
	aF = f + 24
ad:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aG != 6 {
		goto ae
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bN&64 != 0 {
		c = u
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bO + 1
	c = u
n:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = c + 16
	bP = Fn27955(m, aJ)
	a = m.M
	if aI != bP {
		goto af
	}
	if e == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = Fn27955(m, e+16)
	a = m.M
	if aM != bX {
		goto ah
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b2&64 == 0 {
		goto ai
	}
aj:
	i = aM
	j = aI
	n = e
ak:
	if i == -1 {
		goto A
	}
	aO = i + 1
	T = base.I64_extend_i32_u(aO) + base.I64_extend_i32_u(j)
	if 4294967296 <= uint64(T) {
		goto z
	}
	if T == 4294967295 {
		goto y
	}
	N = Fn9485(m, base.I32_wrap_i64(T)+1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	if i == 0 {
		goto o
	}
	base.MemoryCopy(m, N, n+16, i)
o:
	O = i + N
	b5 = 61
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(b5)
	if j == 0 {
		goto p
	}
	if j == 0 {
		goto p
	}
	base.MemoryCopy(m, O+1, aJ, j)
p:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(O+j+1))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(C))) = N
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if b7&64 != 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto q
	}
	Fn9438(m, n)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
q:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ca&64 != 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = cb - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto r
	}
	Fn9438(m, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
r:
	P = C + 4
al:
	aR = aC - 1
	if aR != 0 {
		aB = e
		f = aF
		C = P
		aC = aR
		D = aE
		goto ab
	}
	aS = P
	goto P
ac:
	e = aB
	aD = D
	aE = D + 1
	aF = f + 16
	goto ad
ae:
	if aG == 0 {
		P = C
		goto al
	}
	aH = Fn11641(m, f)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if aH != 0 {
		c = aH
		goto n
	}
	goto b
af:
	Fn9533(m, 3, 8540581, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bR&64 != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = bS - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
ag:
	aL = Fn11639(m, aD)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i = bW
	j = bV
	n = aL
	goto ak
ah:
	Fn9533(m, 3, 8540640, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bZ&64 != 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
	goto aj
Q:
	aU = 25709480
	*(*int32)(unsafe.Add(a, _consts[55])) = aU
	aV = aU
	goto R
S:
	aW = E
	goto T
U:
	aY = aX
	Q = h + 4
am:
	Fn9438(m, aY)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aZ != 0 {
		aY = aZ
		Q = Q + 4
		goto am
	}
	goto V
B:
	a1 = 25709480
	*(*int32)(unsafe.Add(a, _consts[55])) = a1
	a2 = a1
	goto C
D:
	a3 = F
	goto E
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, f, bM, aj, s, ak, C, bN, h, bO, al, bP, D, bQ, bR int32
	var g, bS, bT, am, bU, E, bV, bW, F, bX, an, bY, bZ, G, b0, ao int32
	var b1, ap, t, b2, b3, i, b4, b5, b6, b7, b8, u, j, b9, ca, aq int32
	var cb, H, ar, I, cc, J, cd, ce, as, cf, at, au, av, cg, ch, K int32
	var aw, L, ci, N, cj, ck, ax, cl, O, ay, az, P, cm, aA, v, cn int32
	var k, co, cp, cq, cr, cs, w, l, ct, cu, aB, cv, Q, aC, R, cw int32
	var S, cx, cy, aD, cz, aE, aF, aG, cA, cB, T, aH, U, cC, V, cD int32
	var cE, aI, cF, W, X, aJ, aK, Y, cG, cH, cI, cJ, c, cK, cL, aL int32
	var cM, x, cN, n, cO, cP, aM, cQ, cR, o, cS, cT, aN, cU, Z, d int32
	var cV, cW, cX, cY, y, p, aa, aO, aP, aQ, cZ, aR, aS, aT, aU, aV int32
	var ab, aW, aX, aY, aZ, c0, a0, ac, a1, c1, c2, c3, c4, a2, c5, c6 int32
	var z, q, ad, a3, a4, a5, c7, a6, a7, a8, a9, ba, ae, bb, bc, bd int32
	var be, c8, bf, af, bg, c9, A, bh, da, db, dc, bi, dd, bj, de, df int32
	var dg, bk, dh, di, dj, B, r, ag, bl, bm, bn, dk, bo, bp, bq, br int32
	var bs, ah, bt, bu, bv, bw, dl, bx, ai, by, dm, bz, bA, dn, do, dp int32
	var bB, dq, bC, bD, dr, ds, dt, bE, du, bF, dv, dw, dx, bG, dy, bH int32
	var dz, dA, dB, bI, dC, dD, dE, dF, bJ, dG, dH, dI, bK, dJ, e int32
	var dK, dL, dM, dN int64
	_, _, _, _, _, _ = bV, bY, cd, cj, cx, cD
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = Fn9494(m, l1+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aj = 9225378
	s = b + 92
	if f != 0 {
		C = f
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak != 0 {
		C = ak
		goto d
	}
	g = 0
c:
	if g == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	E = 8968932
p:
	if l3 != 0 {
		goto q
	}
	bY = Fn11736(m, b+80, 287, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ao = 287
	base.MemoryCopy(m, G+b0+16, int32(9271408), ao)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ap = Fn27955(m, b1)
	a = m.M
	t = Fn9488(m, ap, 2, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = Fn27127(m, l0, t, b3, ap, b+76)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b5 != 0 {
		goto s
	}
	if i != 0 {
		goto t
	}
u:
	Fn9438(m, t)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aw + 19
	ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(L) < uint32(ci) {
		O = K
		ay = L
		az = aw
		goto w
	}
	N = L
x:
	cj = Fn11736(m, b+80, N, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cl = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	O = ax
	ay = N
	az = cl
w:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	P = O + az
	cm = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(P)+31)) = cm
	dK = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = dL
	aA = Fn27955(m, E)
	a = m.M
	v = Fn9488(m, aA, 2, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	k = Fn27127(m, l0, v, E, aA, b+76)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cp != 0 {
		goto y
	}
	if k != 0 {
		goto z
	}
A:
	Fn9438(m, v)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aH + 20
	cC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(U) < uint32(cC) {
		W = U
		X = T
		aJ = aH
		goto C
	}
	V = U
D:
	cD = Fn11736(m, b+80, V, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	W = V
	X = aI
	aJ = cF
C:
	aK = X + 16
	Y = aK + aJ
	cG = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cG
	dM = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(Y))) = dN
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(W+aK))) = uint8(cH)
	Fn9438(m, f)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = Fn27097(m, l0, cJ+16)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if c == 0 {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = cL
F:
	if aL == 2 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn8924(m, 0, 2, 8500707, b+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Fn27076(m, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 96
	return e
a:
	return 0
d:
	bN = Fn27962(m, C, aj)
	a = m.M
	h = bN + C
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bO == 0 {
		goto K
	}
	bP = Fn27950(m, h, aj)
	a = m.M
	D = bP + h
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bQ != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	g = h
	goto c
K:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	g = al
	goto c
L:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	g = h
	goto c
m:
	Fn9438(m, f)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9533(m, 2, 9244031, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = -1
	goto b
n:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bU != 0 {
		E = g
		goto p
	}
	goto o
q:
	bV = Fn11736(m, b+80, 399, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	an = 399
	base.MemoryCopy(m, F+bX+16, int32(9271696), an)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = an
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn8924(m, 0, 2, 8926881, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn9438(m, t)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	u = -1
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		e = u
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b9&64 != 0 {
		e = u
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = ca - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		e = u
		goto b
	}
	Fn9438(m, j)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = u
	goto b
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H != 0 {
		goto M
	}
	J = i
N:
	cd = Fn11736(m, b+80, J, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cf = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = J
	au = as
	av = cf
O:
	if i != 0 {
		goto P
	}
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = at
	goto u
M:
	ar = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = ar + i
	cc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(I) < uint32(cc) {
		at = I
		au = H
		av = ar
		goto O
	}
	J = I
	goto N
P:
	base.MemoryCopy(m, au+av+16, t, i)
	goto Q
v:
	N = 19
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn8924(m, 0, 2, 8926914, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn9438(m, v)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	w = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		e = w
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ct&64 != 0 {
		e = w
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = cu - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		e = w
		goto b
	}
	Fn9438(m, l)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = w
	goto b
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q != 0 {
		goto R
	}
	S = k
S:
	cx = Fn11736(m, b+80, S, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = S
	aF = aD
	aG = cz
T:
	if k != 0 {
		goto U
	}
V:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = aE
	goto A
R:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aC + k
	cw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(R) < uint32(cw) {
		aE = R
		aF = Q
		aG = aC
		goto T
	}
	S = R
	goto S
U:
	base.MemoryCopy(m, aF+aG+16, v, k)
	goto V
B:
	V = 20
	goto D
W:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o != 0 {
		goto X
	}
Y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z < x {
		goto Z
	}
aa:
	Fn27076(m, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	e = Z
	goto b
E:
	aL = 7
	goto F
G:
	if c == 0 {
		goto ab
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	x = cM
ac:
	if x != 0 {
		goto W
	}
	goto H
ab:
	x = 0
	goto ac
I:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cO&64 != 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = cP - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto e
	}
	Fn9438(m, n)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto J
X:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if cS&64 != 0 {
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = cT - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto f
	}
	Fn9438(m, o)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto Y
Z:
	d = 0
ad:
	cV = Fn11253(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	cX = Fn27121(m, c, d, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	y = cX
g:
	p = y + 1
	aa = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	aO = aa & 255
	if aO == 32 {
		y = p
		goto g
	}
	if 4294967290 < uint32(aa-14) {
		y = p
		goto g
	}
	aP = 1
	switch aO - 43 {
	case 0:
		aQ = aP
		goto h
	default:
	case 2:
		goto ae
	}
	aR = p - 1
	aS = aa
	aT = aP
af:
	aU = 0
	aV = aS - 48
	if uint32(aV) <= 9 {
		goto ag
	}
	ac = aU
ah:
	if aT != 0 {
		goto ai
	}
	a1 = ac
aj:
	Fn9572(m, b+56, 8692569, 3, a1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn27121(m, c, d, 2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn9577(m, b+56, 8814154, 4, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a2 = 3
	c5 = Fn27121(m, c, d, a2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	z = c5
i:
	q = z + 1
	ad = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	a3 = ad & 255
	if a3 == 32 {
		z = q
		goto i
	}
	if 4294967290 < uint32(ad-14) {
		z = q
		goto i
	}
	a4 = 1
	switch a3 - 43 {
	case 0:
		a5 = a4
		goto j
	default:
	case 2:
		goto ak
	}
	a6 = q - 1
	a7 = ad
	a8 = a4
al:
	a9 = 0
	ba = a7 - 48
	if uint32(ba) <= 9 {
		goto am
	}
	af = a9
an:
	if a8 != 0 {
		goto ao
	}
	bg = af
ap:
	Fn9572(m, b+56, 8686230, a2, bg)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	A = 0
	bh = Fn27121(m, c, d, 4)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if db == 116 {
		goto aq
	}
	bi = A
ar:
	Fn9574(m, b+56, 8709626, 8, bi)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bj = Fn27121(m, c, d, 5)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if df == 116 {
		goto as
	}
	bk = 0
at:
	Fn9574(m, b+56, 8472438, 11, bk)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn27121(m, c, d, 6)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	B = di
k:
	r = B + 1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bl = ag & 255
	if bl == 32 {
		B = r
		goto k
	}
	if 4294967290 < uint32(ag-14) {
		B = r
		goto k
	}
	bm = 1
	switch bl - 43 {
	case 0:
		bn = bm
		goto l
	default:
	case 2:
		goto au
	}
	bo = r - 1
	bp = ag
	bq = bm
av:
	br = 0
	bs = bp - 48
	if uint32(bs) <= 9 {
		goto aw
	}
	ai = br
ax:
	if bq != 0 {
		goto ay
	}
	by = ai
az:
	Fn9572(m, b+56, 8528290, 10, by)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bz = 7
	bA = Fn27121(m, c, d, bz)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if do == 101 {
		goto aA
	}
	bB = A
aB:
	Fn9574(m, b+56, 8690433, bz, bB)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if l3 != 0 {
		goto aC
	}
aD:
	bJ = Fn27121(m, c, d, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = Fn27955(m, bJ)
	a = m.M
	Fn9579(m, l2, bJ, dH, b+56)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bK = d + 1
	if x != bK {
		d = bK
		goto ad
	}
	goto aa
h:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	aR = p
	aS = cZ
	aT = aQ
	goto af
ae:
	aQ = 0
	goto h
ag:
	ab = aR + 1
	aW = aV
	aX = aU
aE:
	aY = 10
	aZ = aX*aY - aW
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a0 = c0 - 48
	if uint32(a0) < uint32(aY) {
		ab = ab + 1
		aW = a0
		aX = aZ
		goto aE
	}
	ac = aZ
	goto ah
ai:
	a1 = 0 - ac
	goto aj
j:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	a6 = q
	a7 = c7
	a8 = a5
	goto al
ak:
	a5 = 0
	goto j
am:
	ae = a6 + 1
	bb = ba
	bc = a9
aF:
	bd = 10
	be = bc*bd - bb
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bf = c8 - 48
	if uint32(bf) < uint32(bd) {
		ae = ae + 1
		bb = bf
		bc = be
		goto aF
	}
	af = be
	goto an
ao:
	bg = 0 - af
	goto ap
aq:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	bi = base.B2i32(dc == 0)
	goto ar
as:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	bk = base.B2i32(dg == 0)
	goto at
l:
	dk = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	bo = r
	bp = dk
	bq = bn
	goto av
au:
	bn = 0
	goto l
aw:
	ah = bo + 1
	bt = bs
	bu = br
aG:
	bv = 10
	bw = bu*bv - bt
	dl = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bx = dl - 48
	if uint32(bx) < uint32(bv) {
		ah = ah + 1
		bt = bx
		bu = bw
		goto aG
	}
	ai = bw
	goto ax
ay:
	by = 0 - ai
	goto az
aA:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	bB = base.B2i32(dp == 0)
	goto aB
aC:
	bC = 7
	bD = Fn27121(m, c, d, bC)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ds == 98 {
		goto aH
	}
	bE = 0
aI:
	Fn9574(m, b+56, 8801555, bC, bE)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bF = Fn27121(m, c, d, 7)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dw == 99 {
		goto aJ
	}
	bG = A
aK:
	Fn9574(m, b+56, 8786816, 12, bG)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bH = Fn27121(m, c, d, 7)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dA == 112 {
		goto aL
	}
	bI = A
aM:
	Fn9574(m, b+56, 8639799, 9, bI)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn27121(m, c, d, 8)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn9577(m, b+56, 8646451, 11, dD)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aD
aH:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	bE = base.B2i32(dt == 0)
	goto aI
aJ:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	bG = base.B2i32(dx == 0)
	goto aK
aL:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	bI = base.B2i32(dB == 0)
	goto aM
}
func Fn4787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, S, b, T, j, p, U, q, r, k, V, W, s, t, X, Y int32
	var Z, aa, ab, u, l, ac, ad, v, ae, af, w, ag, ah, ai, aj, ak int32
	var f, h, x, al, y, am, z, an, A, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, B, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, C, D, E int32
	var n, i, aX, F, d, aY, aZ, a0, G, a1, a2, H, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, I, J, bp, bq, br, bs, K, bt, bu, L, e, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, N, bI, bJ, bK, bL, bM int32
	var bN, bO, O, P, Q, bP, bQ, bR, bS, bT, bU, bV, bW, o, R, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ag, ao, av, aG, aR, a9, bj, by, bP, bR, bV, b1, b5, ce, ci
	_, _ = ck, cs
	g = 0
	S = m.G0
	b = S - 400
	m.G0 = b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if T&16 != 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	q = base.B2i32(U == 47)
	r = p - q
	if uint32(r) < 5 {
		goto c
	}
	k = j + 16 + q
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if V^1634234414|(W^114) != 0 {
		goto c
	}
	if r == 5 {
		c = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if s == 47 {
		c = g
		goto b
	}
	if s == 92 {
		c = g
		goto b
	}
c:
	t = Fn9457(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 47
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aa = Fn11805(m, b+244, Z+16, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	if ac != 28 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(ad) < 51 {
		goto e
	}
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2 + v
	*(*int32)(unsafe.Add(a, uint32(b))) = l + v
	ae = Fn11843(m, l3, 4096, 8697790, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 400
	return c
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l2 + 16
	ak = *(*int32)(unsafe.Add(a, uint32(b)+244))
	f = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f
	h = -1
	x = Fn11843(m, b+252, 0, 8561871, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 4096 <= uint32(x) {
		goto n
	}
	if x == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aC = Fn8907(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto p
	}
	if l0 != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	B = 0
	aN = Fn9261(m, aM, B, b+256, B)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aP + 16
	aR = Fn11843(m, l3, 4096, 8500048, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = h
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint32(u) {
		goto m
	}
	goto k
e:
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + w
	ag = Fn11843(m, l3, 4096, 8590573, b+w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+50)) = uint8(am)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	an = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 16
	if 50 < uint32(an) {
		goto q
	}
	A = 8697712
r:
	ao = Fn11843(m, l3, 4096, A, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = h
	goto b
q:
	A = 8697790
	goto r
o:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au + 16
	av = Fn11843(m, l3, 4096, 8590573, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = h
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE + 16
	aG = Fn11843(m, l3, 4096, 8492864, b+208)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = h
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+252))
	E = u - 1
	n = 0
	if E == n {
		d = n
		goto g
	}
	i = E
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i+(f-1)))))
	if 47 != aX {
		goto t
	}
	d = f + i - 1
g:
	if d != 0 {
		goto u
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(C+D))) = uint8(aZ)
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	G = 0
	a1 = Fn9261(m, a0, G, b+256, G)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != -1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+252))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if a3&8 != 0 {
		goto w
	}
	bf = Fn9260(m, H, 511, 1, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 16
	bj = Fn11843(m, l3, 4096, 9273754, b - -64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = -1
	goto b
t:
	F = i - 1
	if F != 0 {
		i = F
		goto s
	}
	d = n
	goto g
u:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(C+D+(d-f)+1))) = uint8(aY)
	goto v
d:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if d != 0 {
		goto x
	}
	bq = 47
	*(*uint8)(unsafe.Add(a, uint32(J+I))) = uint8(bq)
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if bt&8 != 0 {
		goto z
	}
	L = 0
	e = Fn9264(m, K, 8993324, 8, L, L)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if e == 0 {
		goto A
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+107)))
	if bC&1 != 0 {
		goto B
	}
	N = l1 + 72
C:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if bI == 0 {
		goto D
	}
E:
	bK = Fn4871(m, l1, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto h
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	bM = Fn4882(m, l1, b+240, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != -1 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	O = bO + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if Q != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	bR = Fn11843(m, l3, 4096, 8598881, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
H:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn9230(m, e, 3)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = -1
	goto b
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = Fn9260(m, H, a4&511, 1, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a7 + 16
	a9 = Fn11843(m, l3, 4096, 9273754, b+176)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = -1
	goto b
x:
	bp = 47
	*(*uint8)(unsafe.Add(a, uint32(J+I+(d-f)+1))) = uint8(bp)
	goto y
i:
	c = 0
	goto b
z:
	Fn9438(m, K)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto i
A:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw + 16
	by = Fn11843(m, l3, 4096, 9278890, b+80)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = -1
	goto b
h:
	o = -1
	R = 0
	bX = Fn4873(m, l1, R, R)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == -1 {
		goto I
	}
	b7 = Fn4871(m, l1, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = Fn9253(m, b7, e, b9, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto J
	}
	ck = Fn9230(m, e, 3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	co = Fn12067(m, cm, cn&511)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == -1 {
		goto K
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto i
B:
	bD = *(*int32)(unsafe.Add(a, _consts[63]))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+224))
	bG = *(*int32)(unsafe.Add(a, uint32(bD+bF*12)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	N = bG + bH<<3
	goto C
D:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if bJ&240 != 0 {
		goto F
	}
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bP = Fn11843(m, l3, 4096, 8571802, b+112)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto H
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ + 16
	b1 = Fn11843(m, l3, 4096, 8598947, b+128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn9230(m, e, 3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c = o
	goto b
J:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc + 16
	ce = Fn11843(m, l3, 4096, 8923025, b+160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn9230(m, e, 3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = o
	goto b
K:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq + 16
	cs = Fn11843(m, l3, 4096, 8923124, b+144)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	c = o
	goto b
}
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, o, z, ac, A, bI, B, bJ, bK, ad, bL, ae, e, af, ag, C int32
	var bM, bN, bO, ah, bP, ai, aj, ak, bQ, al, f, bR, bS, bT, bU, am int32
	var bV, j, k, bW, bX, bY, an, bZ, ao, ap, aq, b0, D, p, b1, b2 int32
	var b3, ar, b4, as, at, b5, au, av, E, q, b6, b7, b8, aw, b9, ax int32
	var ay, az, aA, F, G, r, ca, cb, cc, aB, cd, aC, aD, ce, aE, H int32
	var cf, aF, I, s, cg, ch, ci, aG, cj, aH, aI, aJ, ck, aK, aL, J int32
	var K, cl, cm, cn, aM, co, aN, aO, cp, cq, aP, aQ, cr, aR, aS, cs int32
	var ct, cu, aT, b, t, L, aU, N, cv, O, cw, cx, aV, cy, aW, P int32
	var aX, aY, h, cz, cA, cB, cC, aZ, cD, a0, Q, l, cE, cF, cG, a1 int32
	var cH, a2, a3, a4, a5, c, cI, cJ, cK, a6, cL, a7, a8, a9, cM, cN int32
	var n, cO, cP, ba, R, u, cQ, cR, cS, bb, cT, bc, bd, be, bf, S int32
	var v, cU, cV, cW, bg, cX, bh, bi, bj, cY, cZ, c0, bk, T, w, c1 int32
	var c2, c3, bl, c4, bm, bn, bo, c5, bp, U, x, c6, c7, c8, bq, c9 int32
	var br, bs, bt, i, da, y, V, bu, W, db, X, dc, dd, bv, de, bw int32
	var bx, by, bz, df, dg, dh, bA, di, Y, dj, d, bB, bC, Z, aa, dk int32
	var ab, dl, dm, bD, dn, bE, bF, bG, bH, do, dp, dq int32
	var dr, ds, dt, du, dv int64
	var dw float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJ, bN, bS, bX, b2, b7, cb, ch, cm, cw, cA, cF, cJ, cR, cV, c2
	_, _, _ = c7, dc, dl
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = Fn27955(m, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto f
	}
	B = o
g:
	bJ = Fn11736(m, l0, B, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad
	e = B
	af = bL
h:
	if o != 0 {
		goto i
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = e
	C = e + 11
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bM) <= uint32(C) {
		goto k
	}
	ai = e
	aj = ag
l:
	ak = ai + aj
	bQ = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ak)+23)) = bQ
	dr = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = dr
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = C
	if g&7 != 0 {
		goto m
	}
n:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aP == 10 {
		goto o
	}
	aR = l2
	aS = aP
p:
	switch aS&255 - 2 {
	case 0, 1, 16:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 17:
		goto C
	default:
		aT = 8710061
	}
D:
	b = aT
b:
	t = Fn27955(m, b)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto E
	}
	O = t
F:
	cw = Fn11736(m, l0, O, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = aV
	P = O
	aX = cy
G:
	if t != 0 {
		goto H
	}
I:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = P
	h = P + 1
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cz) <= uint32(h) {
		goto J
	}
	aZ = aY
K:
	cD = 32
	*(*uint8)(unsafe.Add(a, uint32(aZ+h+15))) = uint8(cD)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Q + h
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cE) <= uint32(l) {
		goto L
	}
	a2 = h
	a3 = a0
M:
	if Q != 0 {
		goto N
	}
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = l
	c = l + 5
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cI) <= uint32(c) {
		goto P
	}
	a7 = a5
	a8 = l
Q:
	a9 = a8 + a7
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(a9)+20)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = cN
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch cO - 2 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	}
	i = Fn11646(m, l2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto W
	}
	X = y
X:
	dc = Fn11736(m, l0, X, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = X
	by = de
Y:
	if y != 0 {
		goto Z
	}
aa:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = bx
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dg&64 != 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = dh - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto d
	}
	Fn9438(m, i)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bC = Y
	Z = dj
ac:
	aa = Z + 3
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(dk) {
		bE = bC
		bF = aa
		bG = Z
		goto ad
	}
	ab = aa
ae:
	dl = Fn11736(m, l0, ab, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dn = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = bD
	bF = ab
	bG = dn
ad:
	bH = bE + bG
	do = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(bH)+18)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+16)) = uint16(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = bF
	return
f:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ac + o
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(bI) {
		ae = z
		e = A
		af = ac
		goto h
	}
	B = A
	goto g
a:
	return
i:
	base.MemoryCopy(m, ae+af+16, l3, o)
	goto j
k:
	bN = Fn11736(m, l0, C, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = bP
	aj = ah
	goto l
m:
	f = e + 12
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bR) <= uint32(f) {
		goto af
	}
	am = al
ag:
	bV = 60
	*(*uint8)(unsafe.Add(a, uint32(am+f+15))) = uint8(bV)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	if g&1 != 0 {
		goto ah
	}
	if g&2 == 0 {
		goto ai
	}
	av = j
	E = f
aj:
	q = E + 13
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b6) <= uint32(q) {
		goto ak
	}
	ax = av
	ay = E
al:
	az = ay + ax
	dt = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(az)+21)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = du
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = q
	F = q
	G = aA
am:
	if g&4 == 0 {
		H = G
		goto e
	}
	r = F + 2
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ca) <= uint32(r) {
		goto an
	}
	aC = G
	aD = F
ao:
	ce = 8236
	*(*uint16)(unsafe.Add(a, uint32(aD+aC)+16)) = uint16(ce)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = r
	aF = aE
	I = r
ap:
	s = I + 10
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cg) <= uint32(s) {
		goto aq
	}
	aH = aF
	aI = I
ar:
	aJ = aI + aH
	ck = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+24)) = uint16(ck)
	dv = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = dv
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = s
	aL = aK
	J = s
as:
	K = J + 2
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cl) <= uint32(K) {
		goto at
	}
	aN = aL
	aO = J
au:
	cp = 8254
	*(*uint16)(unsafe.Add(a, uint32(aO+aN)+16)) = uint16(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = K
	goto n
af:
	bS = Fn11736(m, l0, f, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = bU
	goto ag
e:
	cf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aL = H
	J = cf
	goto as
ai:
	if g&4 != 0 {
		aF = j
		I = f
		goto ap
	}
	H = j
	goto e
ah:
	k = e + 22
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bW) <= uint32(k) {
		goto av
	}
	ao = j
	ap = f
aw:
	aq = ap + ao
	b0 = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(aq)+24)) = uint16(b0)
	ds = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = ds
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	if g&2 == 0 {
		F = k
		G = D
		goto am
	}
	p = e + 24
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b1) <= uint32(p) {
		goto ax
	}
	as = D
	at = k
ay:
	b5 = 8236
	*(*uint16)(unsafe.Add(a, uint32(at+as)+16)) = uint16(b5)
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = p
	av = au
	E = p
	goto aj
av:
	bX = Fn11736(m, l0, k, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = an
	ap = bZ
	goto aw
ax:
	b2 = Fn11736(m, l0, p, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ar
	at = b4
	goto ay
ak:
	b7 = Fn11736(m, l0, q, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = b9
	goto al
an:
	cb = Fn11736(m, l0, r, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = cd
	goto ao
aq:
	ch = Fn11736(m, l0, s, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = aG
	aI = cj
	goto ar
at:
	cm = Fn11736(m, l0, K, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = aM
	aO = co
	goto au
q:
	aT = 8704188
	goto D
x:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b = 8493834
	goto b
B:
	b = 8894789
	goto b
A:
	b = 8890053
	goto b
u:
	b = 8414624
	goto b
z:
	b = 8837936
	goto b
y:
	b = 8838188
	goto b
w:
	b = 8868385
	goto b
t:
	b = 8757634
	goto b
s:
	b = 8493975
	goto b
r:
	b = 8459706
	goto b
v:
	cs = *(*int32)(unsafe.Add(a, uint32(aR)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	b = cu + 16
	goto b
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	aR = aQ + 8
	aS = cr
	goto p
E:
	aU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aU + t
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(cv) {
		aW = L
		P = N
		aX = aU
		goto G
	}
	O = N
	goto F
H:
	base.MemoryCopy(m, aW+aX+16, b, t)
	goto I
J:
	cA = Fn11736(m, l0, h, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = cC
	goto K
L:
	cF = Fn11736(m, l0, l, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = cH
	a3 = a1
	goto M
N:
	a4 = 16
	base.MemoryCopy(m, a2+a3+a4, l1+a4, Q)
	goto O
P:
	cJ = Fn11736(m, l0, c, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = a6
	a8 = cL
	goto Q
c:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = d
	bC = bB
	Z = d
	goto ac
S:
	c5 = *(*int32)(unsafe.Add(a, _consts[76]))
	bp = *(*int32)(unsafe.Add(a, uint32(c5)+244))
	U = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	x = U + c
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c6) <= uint32(x) {
		goto az
	}
	br = c
	bs = n
aA:
	if U == 0 {
		d = x
		goto c
	}
	bt = 16
	base.MemoryCopy(m, br+bs+bt, bp+bt, U)
	d = x
	goto c
R:
	c0 = *(*int32)(unsafe.Add(a, _consts[76]))
	bk = *(*int32)(unsafe.Add(a, uint32(c0)+240))
	T = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	w = T + c
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c1) <= uint32(w) {
		goto aB
	}
	bm = c
	bn = n
aC:
	if T == 0 {
		d = w
		goto c
	}
	bo = 16
	base.MemoryCopy(m, bm+bn+bo, bk+bo, T)
	d = w
	goto c
T:
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn11739(m, l0, dw, cY, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
U:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	v = S + c
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cU) <= uint32(v) {
		goto aD
	}
	bh = c
	bi = n
aE:
	if S == 0 {
		d = v
		goto c
	}
	bj = 16
	base.MemoryCopy(m, bh+bi+bj, bf+bj, S)
	d = v
	goto c
V:
	cP = *(*int32)(unsafe.Add(a, _consts[76]))
	ba = *(*int32)(unsafe.Add(a, uint32(cP)+208))
	R = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	u = R + c
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cQ) <= uint32(u) {
		goto aF
	}
	bc = c
	bd = n
aG:
	if R == 0 {
		d = u
		goto c
	}
	be = 16
	base.MemoryCopy(m, bc+bd+be, ba+be, R)
	d = u
	goto c
aF:
	cR = Fn11736(m, l0, u, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = cT
	bd = bb
	goto aG
aD:
	cV = Fn11736(m, l0, v, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = cX
	bi = bg
	goto aE
aB:
	c2 = Fn11736(m, l0, w, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = c4
	bn = bl
	goto aC
az:
	c7 = Fn11736(m, l0, x, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = c9
	bs = bq
	goto aA
W:
	bu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bu + y
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(db) {
		bw = V
		bx = W
		by = bu
		goto Y
	}
	X = W
	goto X
Z:
	bz = 16
	base.MemoryCopy(m, bw+by+bz, i+bz, y)
	goto aa
ab:
	ab = 3
	goto ae
}
func Fn6318(m *base.Module) int32 {
	a := m.M
	var C, j, b, D, u, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, E, aA, aB, aC, aD, aE, f, aF, aG, aH, F, aI, aJ, aK int32
	var G, aL, aM, aN, aO, aP, aQ, aR, aS, H, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, I, a1, a2, n, a3, a4, J, a5, a6, a7, a8, K, a9, ba int32
	var bb, bc, bd, be, bf, bg, L, bh, bi, bj, bk, bl, bm, bn, o, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, d, bR, bS, bT int32
	var bU, N, bV, bW, bX, bY, O, bZ, g, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, k, ca, cb, P, cc, h, cd, ce, cf, cg, ch, p, ci int32
	var cj, Q, ck, i, R, cl, S, cm, T, U, v, V, w, x, cn, W int32
	var co, e, cp, cq, X, y, Y, q, z, cr, Z, r, cs, ct, cu, cv int32
	var aa, A, cw, s, c int32
	var cx, cy, ab, ac, ad, t, l, ae, af, B, ag, ah, ai, aj, ak, al int64
	var am, cz, cA int64
	_, _, _, _, _, _, _, _ = ay, aR, a6, bf, bv, bJ, b8, cg
	C = 0
	j = m.G0
	b = j + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[78])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	if D == C {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
	ap = *(*int32)(unsafe.Add(a, _consts[81]))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, 25549620, ao, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, _consts[82]))
	if f != 0 {
		goto q
	}
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[79]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	G = m.T0[aK].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = G
	if G == 0 {
		goto s
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aY != 0 {
		goto j
	}
c:
	o = -1
	bo = Fn6314(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == -1 {
		goto t
	}
	Fn6319(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[82]))
	bz = *(*int32)(unsafe.Add(a, _consts[84]))
	bA = *(*int32)(unsafe.Add(a, _consts[79]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25549620, by, j+-4, bz)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == -1 {
		goto u
	}
	bQ = m.G0
	d = bQ - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = -1
	bR = *(*int32)(unsafe.Add(a, _consts[85]))
	if bR == 0 {
		goto v
	}
w:
	bT = *(*int32)(unsafe.Add(a, _consts[86]))
	if bT <= 0 {
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if bU == 0 {
		goto x
	}
y:
	cA = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA
	b1 = *(*int32)(unsafe.Add(a, _consts[89]))
	b2 = Fn4971(m, d+8, 0, b1-1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b4 <= b2 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[84]))
	b6 = *(*int32)(unsafe.Add(a, _consts[79]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+24))
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, 25549620, b5, d+44)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
d:
	m.G0 = d + 48
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	if k != 0 {
		goto z
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h == 0 {
		goto e
	}
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if cd == 1 {
		goto B
	}
C:
	cg = Fn6320(m, h)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ci&64 != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = cj - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto e
	}
	Fn9438(m, p)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[92]))
	if i != 0 {
		goto D
	}
E:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[93]))
	if U != 0 {
		e = U
		goto f
	}
	v = 0
	V = *(*int32)(unsafe.Add(a, _consts[94]))
	if V == v {
		e = v
		goto f
	}
	w = V
F:
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto G
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if W != 0 {
		w = W
		goto F
	}
	e = v
f:
	if e == 0 {
		c = T
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cp&64 == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[92])) = e
	X = *(*int32)(unsafe.Add(a, _consts[95]))
	if X != -1 {
		s = X
		goto g
	}
	y = 0
	Y = *(*int32)(unsafe.Add(a, _consts[94]))
	if Y == y {
		s = y
		goto g
	}
	q = Y
K:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != 0 {
		goto L
	}
M:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if Z != 0 {
		q = Z
		goto K
	}
	s = y
g:
	*(*int32)(unsafe.Add(a, _consts[96])) = s
	c = T
b:
	m.G0 = b - -64
	return c
o:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = u
	Fn8924(m, u, 2, 8665250, u)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		c = -1
		goto b
	}
a:
	return 0
p:
	at = *(*int32)(unsafe.Add(a, _consts[78]))
	if at == 2 {
		goto N
	}
O:
	E = -1
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	if aA != 0 {
		c = E
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[79]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	Fn8924(m, 0, 2, 9244475, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = E
	goto b
N:
	au = *(*int32)(unsafe.Add(a, _consts[85]))
	if au == 0 {
		goto P
	}
Q:
	aw = *(*int32)(unsafe.Add(a, _consts[79]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto O
P:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if av&1 == 0 {
		goto R
	}
	goto Q
j:
	bn = 1
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(bn)
	goto c
S:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if aZ != 1 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[79]))
	I = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if I == 0 {
		goto c
	}
	a1 = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 25549620, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[82]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if a3&64 != 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	J = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto k
	}
	Fn9438(m, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	a6 = 25549576
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[79]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	K = m.T0[a8].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = K
	if K == 0 {
		goto T
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bm != 1 {
		goto c
	}
	goto j
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aF != 0 {
		goto S
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aG&64 != 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	F = aH - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto l
	}
	Fn9438(m, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	goto r
s:
	aM = *(*int32)(unsafe.Add(a, _consts[78]))
	if aM == 2 {
		goto U
	}
V:
	H = -1
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	if aT != 0 {
		c = H
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, _consts[79]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	Fn11869(m, 0, 9244619, j+-48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = H
	goto b
U:
	aN = *(*int32)(unsafe.Add(a, _consts[85]))
	if aN == 0 {
		goto W
	}
X:
	aP = *(*int32)(unsafe.Add(a, _consts[79]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto V
W:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if aO&1 == 0 {
		goto Y
	}
	goto X
T:
	ba = *(*int32)(unsafe.Add(a, _consts[78]))
	if ba == 2 {
		goto Z
	}
aa:
	L = -1
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	if bh != 0 {
		c = L
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[79]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 16
	Fn11869(m, 0, 9233954, j+-16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = L
	goto b
Z:
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	if bb == 0 {
		goto ab
	}
ac:
	bd = *(*int32)(unsafe.Add(a, _consts[79]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto aa
ab:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bc&1 == 0 {
		goto ad
	}
	goto ac
t:
	bq = *(*int32)(unsafe.Add(a, _consts[78]))
	if bq != 2 {
		c = o
		goto b
	}
	br = *(*int32)(unsafe.Add(a, _consts[85]))
	if br == 0 {
		goto ae
	}
af:
	bt = *(*int32)(unsafe.Add(a, _consts[79]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	c = o
	goto b
ae:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bs&1 == 0 {
		goto ag
	}
	goto af
u:
	bE = *(*int32)(unsafe.Add(a, _consts[78]))
	if bE == 2 {
		goto ah
	}
ai:
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	if bL != 0 {
		c = o
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[79]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bO
	Fn8924(m, 0, 2, 9244527, j+-32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c = o
	goto b
ah:
	bF = *(*int32)(unsafe.Add(a, _consts[85]))
	if bF == 0 {
		goto aj
	}
ak:
	bH = *(*int32)(unsafe.Add(a, _consts[79]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
al:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto ai
aj:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bG&1 == 0 {
		goto al
	}
	goto ak
v:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bS&1 == 0 {
		goto d
	}
	goto w
x:
	N = 16
	bV = Fn4936(m, d+N, N, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != -1 {
		goto am
	}
	ab = Fn4975(m, 25545718)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ac = Fn4975(m, 25545718)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	ad = ab
	t = ac
an:
	O = *(*int32)(unsafe.Add(a, _consts[100]))
	bZ = m.G0
	g = bZ - 16
	m.G0 = g
	l = 32
	ae = 1132846948
	af = int64(uint64(t) >> (uint(l) % 64))
	B = 4294967295
	ag = 2681009733
	ah = t & B
	ai = ag * ah
	aj = int64(uint64(ai)>>(uint(l)%64)) + ag*af
	ak = ah*ae + aj&B
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = t*2549297995355413924 + ad*4865540595714422341 + ae*af + int64(uint64(aj)>>(uint(l)%64)) + int64(uint64(ak)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(g))) = ai&B | ak<<(uint(l)%64)
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	am = al - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(O))) = am
	cz = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cz + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + 5220163216168088568
	m.G0 = g + 16
	b0 = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(b0)
	goto y
am:
	cx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ad = cx
	t = cy
	goto an
z:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ca&64 != 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	P = cb - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto m
	}
	Fn9438(m, k)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	goto A
B:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ce&64 == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[90])) = h
	goto C
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cf + 1
	goto ap
D:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	S = cl - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto h
	}
	if R&128 != 0 {
		goto aq
	}
	Fn9438(m, i)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	goto E
aq:
	Fn27978(m, i)
	a = m.M
	goto h
ar:
	co = *(*int32)(unsafe.Add(a, uint32(x)+104))
	e = co
	goto f
G:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cn != 1 {
		goto ar
	}
	goto H
I:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
	goto J
as:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto at
	}
	ct = *(*int32)(unsafe.Add(a, _consts[13]))
	if ct == 0 {
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if cu != 149 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cv != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
	if aa != 0 {
		A = aa
		goto n
	}
i:
	A = r
n:
	cw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	s = cw
	goto g
L:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cr != 1 {
		goto as
	}
	goto M
at:
	cs = *(*int32)(unsafe.Add(a, uint32(z)+68))
	A = cs
	goto n
}
func Fn7200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, aY, p, j, aZ, I, a0, J, k, K, a1, T, U, a2, V, W int32
	var a3, a4, a5, X, d, a6, a7, Y, a8, e, Z, a9, ba, f, v, bb int32
	var bc, bd, be, aa, bf, ab, bg, z, ac, bh, bi, ad, ae, bj, af, bk int32
	var bl, bm, bn, bo, bp, ag, bq, g, br, bs, A, ah, ai, bt, bu, q int32
	var L, w, aj, bv, ak, bw, r, N, bx, by, bz, al, O, am, an, ao int32
	var bA, B, ap, aq, bB, c, bC, bD, ar, bE, l, as, at, au, bF, n int32
	var h, bG, av, bH, aw, ax, bI, x, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var ay, bR, az, bS, bT, bU, bV, bW, bX, aA, aB, b, C, aC, aD, aE int32
	var P, o, aF, bY, bZ, b0, b1, b2, D, aG, aH, b3, b4, s, Q, aI int32
	var y, b5, aJ, b6, t, R, b7, b8, b9, aK, S, aL, aM, aN, ca, E int32
	var aO, cb, aP, cc, aQ, i, aR, cd, ce, F, aS, cf, aT, cg, u, ch int32
	var aU, ci, cj, ck, cl, cm, aV, aW, cn int32
	var aX, co, G, cp, cq, cr int64
	_, _, _ = bW, cj, cl
	H = 0
	aY = m.G0
	p = aY - 32
	m.G0 = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aZ&8 != 0 {
		goto n
	}
	if j != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
c:
	m.G0 = p + 32
	return
n:
	I = 0
	Fn9525(m, 10, j, I, I, I)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto c
	}
b:
	return
o:
	J = l0 + 48
	k = J
	K = H
	aX = 0
p:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if a1 != 7 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(a7)+24)))
	G = aX + co
	Y = K + 1
	if j != Y {
		k = k + 16
		K = Y
		aX = G
		goto p
	}
	if 33554432 <= uint64(G) {
		goto r
	}
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	if j != 2 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a9 == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if ba != 0 {
		goto d
	}
	f = e
	v = J
t:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bb&4 != 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ab != 0 {
		goto v
	}
w:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if af&65280 == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
	goto c
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T == 10 {
		goto x
	}
	V = k
	W = T
y:
	switch W&255 - 2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8, 9, 13, 15:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	case 12:
		goto K
	case 14:
		goto L
	case 16:
		goto M
	case 17:
		goto N
	default:
		X = 8710061
	}
O:
	d = X
a:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	Fn9532(m, K+1, 8677769, p+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto c
M:
	X = 8704188
	goto O
A:
	d = 8779819
	goto a
z:
	d = 8799752
	goto a
H:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	d = 8493834
	goto a
L:
	d = 8894789
	goto a
K:
	d = 8890053
	goto a
E:
	d = 8414624
	goto a
J:
	d = 8837936
	goto a
I:
	d = 8838188
	goto a
G:
	d = 8868385
	goto a
D:
	d = 8757634
	goto a
C:
	d = 8493975
	goto a
B:
	d = 8459706
	goto a
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	d = a5 + 16
	goto a
x:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	W = a2
	goto y
r:
	*(*int32)(unsafe.Add(a, uint32(p))) = 33554432
	Fn11869(m, 0, 8431806, p)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto c
d:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bl&4 != 0 {
		goto P
	}
	c = Fn11256(m, base.I32_wrap_i64(G))
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Fn11264(m, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ar == 0 {
		b = c
		C = H
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bE
	as = ar * 24
Q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if at == 0 {
		goto h
	}
	if at != 10 {
		n = l
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if bF != 1 {
		n = l
		goto i
	}
	n = au + 8
i:
	h = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bG != 0 {
		goto R
	}
S:
	if h != 0 {
		goto T
	}
	bW = Fn11301(m, c, n)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
h:
	aA = 24
	aB = as - aA
	if aB != 0 {
		l = l + aA
		as = aB
		goto Q
	}
	b = c
	C = H
e:
	if j != 1 {
		goto U
	}
V:
	if C == 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn + 1
	goto c
s:
	f = Z
	v = l0 - -64
	goto t
u:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc != bd {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if aa&65280 == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
	goto c
v:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = bg + 20
	ac = ab * 24
W:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z-12))))
	if bh != 0 {
		goto X
	}
Y:
	ad = 24
	ae = ac - ad
	if ae != 0 {
		z = z + ad
		ac = ae
		goto W
	}
	goto w
X:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if bi == 0 {
		goto d
	}
	goto Y
P:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bm != bn {
		goto f
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if bo == 0 {
		goto f
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bp&192 != 0 {
		goto f
	}
	ag = 1
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq == ag {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		b = e
		C = ag
		goto e
	}
f:
	g = Fn11256(m, base.I32_wrap_i64(G))
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Fn11262(m, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah != 0 {
		goto Z
	}
	B = A
	ap = A
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aq
	bB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bB + (B - ap)
	b = g
	C = aq
	goto e
Z:
	ai = 4
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = bt
	L = A
	w = bu + A<<(uint(ai)%32)
	aj = ah << (uint(ai) % 32)
ab:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	switch bv {
	case 0:
		O = L
		am = w
		goto ac
	default:
	case 10:
		goto ad
	}
	r = q
j:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bx != 0 {
		goto ae
	}
	al = N
af:
	cp = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	O = L + 1
	am = w + 16
ac:
	an = 16
	ao = aj - an
	if ao != 0 {
		q = q + an
		L = O
		w = am
		aj = ao
		goto ab
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = O
	ap = bA
	goto aa
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bw != 1 {
		r = q
		goto j
	}
	r = ak + 8
	goto j
ae:
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	al = bz
	goto af
R:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	bH = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bH + 1
	goto S
T:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + 1
	cq = *(*int64)(unsafe.Add(a, uint32(n)))
	ax = aw * 24
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = ax + bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(x))) = cq
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bK&64 != 0 {
		goto ag
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL & -17
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bM&64 == 0 {
		goto ah
	}
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bO == 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
		bQ = Fn11766(m, h+16, bP)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = bQ
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = h
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ay
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = (ay | bR) << 2
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(az+bS)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bU+az))) = ax
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV + 1
	goto h
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bN + 1
	goto ai
U:
	aC = 2
	if uint32(j) <= uint32(aC) {
		goto aj
	}
	aD = j
ak:
	aE = aD - 1
	P = l0 - -64
al:
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bY&4 == aF {
		goto k
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bZ&4 == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11269(m, b, b0+b1, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aG != 0 {
		goto am
	}
	E = D
	aO = D
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb + (E - aO)
ao:
	aW = aE - 1
	if aW != 0 {
		aE = aW
		P = P + 16
		goto al
	}
	goto V
aj:
	aD = aC
	goto ak
k:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aP != 0 {
		goto ap
	}
aq:
	goto ao
am:
	aH = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = b3
	Q = D
	aI = aG << (uint(aH) % 32)
	y = b4 + D<<(uint(aH)%32)
ar:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	switch b5 {
	case 0:
		S = Q
		aL = y
		goto as
	default:
		t = s
	case 10:
		goto at
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if b7 != 0 {
		goto au
	}
	aK = R
av:
	cr = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	S = Q + 1
	aL = y + 16
as:
	aM = 16
	aN = aI - aM
	if aN != 0 {
		s = s + aM
		Q = S
		aI = aN
		y = aL
		goto ar
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = S
	aO = ca
	goto an
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b6 != 1 {
		t = s
		goto l
	}
	t = aJ + 8
	goto l
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = b9
	goto av
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aQ = aF
	i = cc
	aR = aP
aw:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if cd&4 != 0 {
		goto ax
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = ce
	aS = i + 24
ay:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch cf {
	case 0:
		goto g
	default:
		u = i
	case 10:
		goto az
	}
m:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ch != 0 {
		goto aA
	}
aB:
	if F != 0 {
		goto aC
	}
	cl = Fn11301(m, b, u)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
g:
	aV = aR - 1
	if aV != 0 {
		aQ = F
		i = aS
		aR = aV
		goto aw
	}
	goto aq
ax:
	F = aQ
	aS = i + 16
	goto ay
az:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cg != 1 {
		u = i
		goto m
	}
	u = aT + 8
	goto m
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
	goto aB
aC:
	cj = Fn11285(m, b, F, u)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn7241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, bM, b, h, ao, bN, bO, ap, O, bP, l, bQ, aq, ar, bR, as int32
	var at, bS, bT, bU, au, c, bV, o, bW, t, P, bX, av, aw, bY, ax int32
	var ay, bZ, b0, b1, az, d, b2, aA, aB, b3, b4, y, aC, aD, aE, aF int32
	var aG, u, Q, b5, aH, aI, b6, aJ, aK, b7, b8, b9, aL, e, ca, aM int32
	var cb, aN, cc, i, E, aO, aP, aQ, F, aR, z, cd, ce, cf, aS, cg int32
	var aT, aU, ch, aV, aW, ci, cj, ck, aX, f, cl, aY, R, S, aZ, cm int32
	var cn, A, a0, a1, a2, co, cp, j, G, T, cq, U, V, W, a3, a4 int32
	var a5, X, a6, Y, H, B, cr, cs, a7, ct, cu, cv, a8, cw, a9, p int32
	var q, ba, bb, cx, cy, bc, cz, Z, cA, bd, cB, r, aa, cC, be, bf int32
	var cD, bg, bh, cE, cF, cG, bi, g, cH, cI, bj, cJ, bk, cK, cL, bl int32
	var cM, ab, ac, bm, cN, cO, C, bn, bo, v, cP, cQ, cR, cS, cT, bp int32
	var cU, cV, cW, cX, bq, br, cY, cZ, c0, c1, ad, bs, c2, bt, k, I int32
	var bu, c3, c4, c5, bv, J, bw, bx, by, bz, bA, c6, c7, w, n, bB int32
	var c8, c9, ae, af, da, bC, ag, bD, K, L, db, bE, dc, dd, bF, ah int32
	var bG, ai, aj, bH, de, df, dg, dh, s, di, x, ak, dj, al, dk, bI int32
	var dl, am, an, dm, dn, bJ, do, bK, dp int32
	var bL, dq, N int64
	_, _, _ = cQ, cW, c8
	D = 0
	bM = m.G0
	b = bM - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == D {
		goto v
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bO&8 == 0 {
		goto w
	}
	ap = 10
x:
	O = 0
	Fn9525(m, ap, h, O, O, O)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
w:
	l = l0 + 48
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bQ != 7 {
		goto y
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+24))
	switch bW {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if h != 1 {
		goto B
	}
C:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if bk&65280 == 0 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cK + 1
	goto b
v:
	ao = 1
	Fn9524(m, ao, -1)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		ap = ao
		goto x
	}
a:
	return
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aq == 10 {
		goto D
	}
	as = l
	at = aq
E:
	switch at&255 - 2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8, 9, 13, 15:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 14:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	default:
		au = 8710061
	}
U:
	c = au
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn9532(m, 1, 8677769, b+80)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
S:
	au = 8704188
	goto U
G:
	c = 8779819
	goto c
F:
	c = 8799752
	goto c
N:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	c = 8493834
	goto c
R:
	c = 8894789
	goto c
Q:
	c = 8890053
	goto c
K:
	c = 8414624
	goto c
P:
	c = 8837936
	goto c
O:
	c = 8838188
	goto c
M:
	c = 8868385
	goto c
J:
	c = 8757634
	goto c
I:
	c = 8493975
	goto c
H:
	c = 8459706
	goto c
L:
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	c = bU + 16
	goto c
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bR
	goto E
A:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aB != 0 {
		goto V
	}
W:
	if h != 1 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
z:
	if h != 1 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
Z:
	t = l0 - -64
	P = 1
ab:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if bX != 7 {
		goto ac
	}
	aA = P + 1
	if h != aA {
		t = t + 16
		P = aA
		goto ab
	}
	goto aa
ac:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if av == 10 {
		goto ad
	}
	ax = t
	ay = av
ae:
	switch ay&255 - 2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8, 9, 13, 15:
		goto an
	case 10:
		goto ao
	case 11:
		goto ap
	case 12:
		goto aq
	case 14:
		goto ar
	case 16:
		goto as
	case 17:
		goto at
	default:
		az = 8710061
	}
au:
	d = az
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn9532(m, P+1, 8677769, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
as:
	az = 8704188
	goto au
ag:
	d = 8779819
	goto d
af:
	d = 8799752
	goto d
an:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	d = 8493834
	goto d
ar:
	d = 8894789
	goto d
aq:
	d = 8890053
	goto d
ak:
	d = 8414624
	goto d
ap:
	d = 8837936
	goto d
ao:
	d = 8838188
	goto d
am:
	d = 8868385
	goto d
aj:
	d = 8757634
	goto d
ai:
	d = 8493975
	goto d
ah:
	d = 8459706
	goto d
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	d = b1 + 16
	goto d
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	ay = bY
	goto ae
o:
	aO = 1
	if h != aO {
		goto av
	}
	bb = aO
aw:
	if i == 0 {
		goto l
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cx&64 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	bc = cy - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto l
	}
	Fn9438(m, i)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
l:
	if bb == 0 {
		goto ax
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	if bd&65280 == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB + 1
	goto b
ay:
	aN = Fn11646(m, y)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	i = aN
	E = aN
	goto o
az:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	i = D
	E = cb
	goto o
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = b4
	aC = aB
aA:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if aD == 6 {
		goto az
	}
	if aD != 0 {
		goto ay
	}
	aE = aC - 1
	if aE != 0 {
		y = y + (b3<<1&8 ^ 24)
		aC = aE
		goto aA
	}
	goto W
X:
	aF = 2
	if uint32(h) <= uint32(aF) {
		goto aB
	}
	aG = h
aC:
	u = l0 - -64
	Q = 1
aD:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if b5 != 7 {
		goto aE
	}
	aM = Q + 1
	if aG != aM {
		u = u + 16
		Q = aM
		goto aD
	}
	goto Y
aB:
	aG = aF
	goto aC
aE:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aH == 10 {
		goto aF
	}
	aJ = u
	aK = aH
aG:
	switch aK&255 - 2 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	case 6:
		goto aN
	case 7:
		goto aO
	case 8, 9, 13, 15:
		goto aP
	case 10:
		goto aQ
	case 11:
		goto aR
	case 12:
		goto aS
	case 14:
		goto aT
	case 16:
		goto aU
	case 17:
		goto aV
	default:
		aL = 8710061
	}
aW:
	e = aL
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn9532(m, Q+1, 8677769, b+48)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
aU:
	aL = 8704188
	goto aW
aI:
	e = 8779819
	goto e
aH:
	e = 8799752
	goto e
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	e = 8493834
	goto e
aT:
	e = 8894789
	goto e
aS:
	e = 8890053
	goto e
aM:
	e = 8414624
	goto e
aR:
	e = 8837936
	goto e
aQ:
	e = 8838188
	goto e
aO:
	e = 8868385
	goto e
aL:
	e = 8757634
	goto e
aK:
	e = 8493975
	goto e
aJ:
	e = 8459706
	goto e
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e = b9 + 16
	goto e
aF:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	aJ = aI + 8
	aK = b6
	goto aG
av:
	aP = 2
	if uint32(h) <= uint32(aP) {
		goto aX
	}
	aQ = h
aY:
	F = 1
	aR = D
aZ:
	z = l + F<<4
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if cd != 7 {
		goto a0
	}
	if aR != 0 {
		goto a1
	}
	aY = 1
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aZ == R {
		p = aY
		q = R
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(S)+16))
	A = cn
	a0 = aZ
a2:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if a1 != 6 {
		goto a3
	}
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	j = 0
	G = cp
a4:
	if E != G {
		goto a5
	}
a6:
	H = 1
	B = 0
	if j == B {
		p = B
		q = H
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cr&64 != 0 {
		p = B
		q = H
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = cs - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		p = B
		q = H
		goto h
	}
	Fn9438(m, j)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	p = B
	q = H
h:
	ba = F + 1
	if ba != aQ {
		F = ba
		aR = q
		goto aZ
	}
	bb = p
	goto aw
aX:
	aQ = aP
	goto aY
a0:
	if i == 0 {
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ce&64 != 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = cf - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto m
	}
	Fn9438(m, i)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
m:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aT == 10 {
		goto a7
	}
	aV = z
	aW = aT
a8:
	switch aW&255 - 2 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8, 9, 13, 15:
		goto bh
	case 10:
		goto bi
	case 11:
		goto bj
	case 12:
		goto bk
	case 14:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	default:
		aX = 8710061
	}
bo:
	f = aX
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn9532(m, F+1, 8677769, b - -64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
bm:
	aX = 8704188
	goto bo
ba:
	f = 8779819
	goto f
a9:
	f = 8799752
	goto f
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	f = 8493834
	goto f
bl:
	f = 8894789
	goto f
bk:
	f = 8890053
	goto f
be:
	f = 8414624
	goto f
bj:
	f = 8837936
	goto f
bi:
	f = 8838188
	goto f
bg:
	f = 8868385
	goto f
bd:
	f = 8757634
	goto f
bc:
	f = 8493975
	goto f
bb:
	f = 8459706
	goto f
bf:
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	f = ck + 16
	goto f
a7:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	aV = aU + 8
	aW = ch
	goto a8
a1:
	p = 0
	q = 1
	goto h
bp:
	p = aY
	q = R
	goto h
i:
	a9 = a0 - 1
	if a9 != 0 {
		A = A + (cm<<1&8 ^ 24)
		a0 = a9
		goto a2
	}
	goto bp
p:
	if j == 0 {
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cu&64 != 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = cv - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto i
	}
	Fn9438(m, j)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto i
a3:
	if a1 == 0 {
		goto i
	}
	a2 = Fn11646(m, A)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	j = a2
	G = a2
	goto a4
a5:
	T = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if T != cq {
		goto p
	}
	U = 0
	if T == U {
		Y = U
		goto q
	}
	V = E + 16
	W = G + 16
	a3 = T
bq:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if a4 == a5 {
		goto br
	}
	Y = a4 - a5
q:
	if Y != 0 {
		goto p
	}
	goto a6
br:
	X = 1
	a6 = a3 - X
	if a6 != 0 {
		V = V + X
		W = W + X
		a3 = a6
		goto bq
	}
	Y = U
	goto q
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
bs:
	if 33554432 <= uint64(N) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bl = 0
	Fn11252(m, b+116, base.I32_wrap_i64(N), bl, bl)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ab = 1
bu:
	ac = *(*int32)(unsafe.Add(a, uint32(l+ab<<4)))
	bm = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bm != 0 {
		goto bv
	}
bw:
	br = ab + 1
	if br != h {
		ab = br
		goto bu
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+24))
	c0 = Fn11256(m, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c0
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bs != 0 {
		goto bx
	}
by:
	Fn11312(m, b+116)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
B:
	r = l0 - -64
	aa = 1
	bL = 0
bz:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if cC != 7 {
		goto bA
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(cI)+24)))
	N = bL + dq
	bj = aa + 1
	if h != bj {
		r = r + 16
		aa = bj
		bL = N
		goto bz
	}
	if N != 0 {
		goto bs
	}
	goto C
bA:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if be == 10 {
		goto bB
	}
	bg = r
	bh = be
bC:
	switch bh&255 - 2 {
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
	case 7:
		goto bK
	case 8, 9, 13, 15:
		goto bL
	case 10:
		goto bM
	case 11:
		goto bN
	case 12:
		goto bO
	case 14:
		goto bP
	case 16:
		goto bQ
	case 17:
		goto bR
	default:
		bi = 8710061
	}
bS:
	g = bi
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9532(m, aa+1, 8677769, b+16)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
bQ:
	bi = 8704188
	goto bS
bE:
	g = 8779819
	goto g
bD:
	g = 8799752
	goto g
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	g = 8493834
	goto g
bP:
	g = 8894789
	goto g
bO:
	g = 8890053
	goto g
bI:
	g = 8414624
	goto g
bN:
	g = 8837936
	goto g
bM:
	g = 8838188
	goto g
bK:
	g = 8868385
	goto g
bH:
	g = 8757634
	goto g
bG:
	g = 8493975
	goto g
bF:
	g = 8459706
	goto g
bJ:
	cE = *(*int32)(unsafe.Add(a, uint32(bg)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	g = cG + 16
	goto g
bB:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	bg = bf + 8
	bh = cD
	goto bC
bt:
	*(*int32)(unsafe.Add(a, uint32(b))) = 33554432
	Fn11869(m, 0, 8431806, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
bv:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	C = cO
	bn = bm
bT:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if bo != 6 {
		goto bU
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	cW = Fn11283(m, b+116, cV, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
j:
	bq = bn - 1
	if bq != 0 {
		C = C + (cN<<1&8 ^ 24)
		bn = bq
		goto bT
	}
	goto bw
bU:
	if bo == 0 {
		goto j
	}
	v = Fn11646(m, C)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn11283(m, b+116, v, b+96)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cS&64 != 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = cT - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto j
	}
	Fn9438(m, v)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto j
bx:
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bt = bs
	k = c2
	I = 0
	bu = D
bV:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if c3&4 != 0 {
		goto bW
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = I
	J = c4
	bw = c5
	bx = k + 24
bX:
	by = b + 116
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bz != 6 {
		goto bY
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	w = 0
	n = c7
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bB == 0 {
		goto b0
	}
	ae = bB
b1:
	af = *(*int32)(unsafe.Add(a, uint32(by)+16))
	da = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(af+(da|ae)<<2)))
	if bC == -1 {
		goto b2
	}
	ag = bC + af
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if bD == n {
		ai = ag
		goto r
	}
	K = ag
	L = bD
b3:
	db = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if db != ae {
		goto n
	}
	if L == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bE != dc {
		goto n
	}
	dd = Fn27942(m, L+16, n+16, bE)
	a = m.M
	if dd == 0 {
		ai = K
		goto r
	}
n:
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bF == -1 {
		goto b4
	}
	ah = bF + af
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if bG != n {
		K = ah
		L = bG
		goto b3
	}
	ai = ah
r:
	aj = ai
s:
	if aj == 0 {
		goto b5
	}
b6:
	if w == 0 {
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if dm&64 != 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	bJ = dn - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto k
	}
	Fn9438(m, w)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
k:
	bK = bt - 1
	if bK != 0 {
		bt = bK
		k = bx
		I = bv
		bu = J
		goto bV
	}
	goto by
bW:
	bv = I + 1
	J = bu
	bw = I
	bx = k + 16
	goto bX
bY:
	if bz == 0 {
		goto k
	}
	bA = Fn11646(m, k)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	w = bA
	n = bA
	goto bZ
b0:
	c8 = Fn11765(m, n)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = c9
	goto b1
b2:
	aj = 0
	goto s
b4:
	aj = 0
	goto s
b5:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J != 0 {
		goto b7
	}
	dg = Fn11299(m, bH, bw, k)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	s = dg
b8:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if di == 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dj != 10 {
		goto b9
	}
	if ak != 1 {
		goto ca
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if bI&65280 == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	am = dl
	an = al
u:
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
t:
	goto b6
b7:
	de = Fn11284(m, bH, J, k)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	s = de
	goto b8
b9:
	am = ak
	an = x
	goto u
ca:
	am = ak
	an = x
	goto u
}
func Fn8144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, S, aY, T, aZ, y, U, V, W, a0, X, Y, Z, aa, a1, ab int32
	var ac, a2, a3, i, a4, b, z, ad, q, j, ae, A, c, B, af, ag int32
	var ah, ai, a5, k, aj, ak, al, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, am, br, bs, bt int32
	var bu, bv, g, C, d, bw, D, an, h, r, ao, E, ap, s, aq, F int32
	var ar, t, G, as, u, H, at, v, au, av, aw, ax, ay, I, w, az int32
	var J, aA, K, aB, aC, e, aD, bx, L, by, aE, bz, aF, aG, bA, aH int32
	var bB, bC, aI, aJ, aK, N, bD, x, O, bE, bF, l, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, aL, bO, bP, bQ, n, aM, aN, bR, bS, P, aO, aP int32
	var bT, aQ, bU, bV, bW, o, aR, aS, aT, bX, aU, bY, bZ, b0, b1, b2 int32
	var b3, Q, b4, aV, b5, b6, b7, b8, p, aW, b9, ca, R, cb, aX, cc int32
	_, _, _, _, _ = a8, bo, bG, bK, bU
	f = 0
	S = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aY != S {
		goto p
	}
	y = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto q
	}
	V = 1
	if U == V {
		goto f
	}
	W = Fn9542(m, y, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if W != 0 {
		i = W
		goto g
	}
	X = y
	Y = 9
	Z = V
	aa = 5
r:
	Fn9525(m, Y, Z, 0, aa, X)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	return
d:
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	if aX&65280 == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cc + 1
	goto d
g:
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == 0 {
		p = f
		goto b
	}
	ad = i + 16
	q = ad + z
	j = ad
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 13 < uint32(ae) {
		c = j
		goto i
	}
	if int32(1)<<(uint(ae)%32)&9728 == 0 {
		c = j
		goto i
	}
	A = j + 1
	if uint32(A) < uint32(q) {
		j = A
		goto s
	}
	c = A
i:
	if uint32(c) < uint32(q) {
		goto t
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv != 91 {
		p = f
		goto b
	}
	g = q
e:
	C = g - c
	d = Fn9485(m, C+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	D = 0
	if uint32(g) <= uint32(c) {
		e = D
		goto j
	}
	an = C & 3
	if uint32(c-g) <= 4294967292 {
		goto u
	}
	ax = c
	ay = D
v:
	I = ax
	w = ay
	az = an
w:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if int32(1)<<(uint(J)%32)&9728 != 0 {
		goto x
	}
	aA = 0
y:
	if aA == 0 {
		goto z
	}
	K = w
A:
	aB = 1
	aC = az - aB
	if aC != 0 {
		I = I + aB
		w = K
		az = aC
		goto w
	}
	e = K
j:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(aD)
	bx = m.G0
	L = bx - 32
	m.G0 = L
	if e == aD {
		goto B
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if by != 91 {
		x = d
		O = e
		goto k
	}
	aE = d + e - 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bz != 93 {
		goto C
	}
	x = d + 1
	O = e - 2
k:
	bE = Fn3572(m, 25632212, x, x+O, b - -64)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	l = bE
c:
	if L != 25632200 {
		goto l
	}
	bG = 25632220
	bH = *(*int32)(unsafe.Add(a, _consts[102]))
	bI = Fn2986(m, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = bI
	bK = 25632224
	bL = *(*int32)(unsafe.Add(a, _consts[103]))
	bM = Fn3539(m, bL, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = bM
	aL = *(*int32)(unsafe.Add(a, _consts[104]))
	if aL == 0 {
		goto l
	}
	bO = Fn3532(m, aL)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = bO
l:
	m.G0 = L + 32
	Fn9438(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if l == 0 {
		p = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	if n == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aM == 0 {
		goto D
	}
	aN = aM - 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aN
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = bR + bS*aN
E:
	if P == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aP = Fn11253(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	if aO != 29 {
		goto F
	}
	o = aQ
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8439047
	if o != 0 {
		goto H
	}
	aR = 9355702
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	if o != 0 {
		goto J
	}
	aS = 9355702
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	if o != 0 {
		goto L
	}
	aT = 9355702
M:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	bX = *(*int32)(unsafe.Add(a, _consts[105]))
	aU = Fn10001(m, bX, 0, 8558530, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	Fn9645(m, bZ, aU, 8515591, 6, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
n:
	p = -1
b:
	m.G0 = b + 96
	if p == -1 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	Fn9650(m, b9, aW, 8439047, 4, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto h
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	Fn9646(m, a2, ac, 8439047, 4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto h
q:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab != 0 {
		i = ab
		goto g
	}
	goto f
p:
	T = 1
	Fn9524(m, T, T)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		X = f
		Y = S
		Z = f
		aa = 0
		goto r
	}
a:
	return
t:
	B = 0
N:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	ag = af - 35
	if int32(1)<<(uint(ag)%32)&268439553 != 0 {
		goto O
	}
	ah = 0
P:
	if ah != 0 {
		goto o
	}
	if af == 92 {
		goto o
	}
	ai = B + 1
	if i+z-c+16 != ai {
		B = ai
		goto N
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 != 91 {
		p = f
		goto b
	}
	k = q
Q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 13 < uint32(aj) {
		g = k
		goto e
	}
	if int32(1)<<(uint(aj)%32)&9728 == 0 {
		g = k
		goto e
	}
	ak = k - 1
	if uint32(c) < uint32(ak) {
		k = ak
		goto Q
	}
	g = c
	goto e
o:
	al = Fn11253(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	a7 = *(*int32)(unsafe.Add(a, _consts[106]))
	a8 = Fn9569(m, b+80, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[106]))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9651(m, ba, bb, 8435126, 7, 9355702)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[107]))
	be = Fn9970(m, bd, 8457778)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bg = *(*int32)(unsafe.Add(a, _consts[106]))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bi = *(*int32)(unsafe.Add(a, _consts[76]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	Fn9644(m, bg, bh, bj, b - -64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[106]))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9648(m, bl, bm, 8805118, 7, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn11300(m, al, b+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8439047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8457778
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 9258561
	bq = *(*int32)(unsafe.Add(a, _consts[105]))
	am = Fn10001(m, bq, 0, 8558530, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(am)+16))
	Fn9645(m, bs, am, 8515591, 6, b+48)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto n
O:
	ah = base.B2i32(uint32(ag) <= 28)
	goto P
u:
	h = c
	r = D
	ao = C & -4
R:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if int32(1)<<(uint(E)%32)&9728 != 0 {
		goto S
	}
	ap = 0
T:
	if ap == 0 {
		goto U
	}
	s = r
V:
	aq = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h+aq))))
	if aq<<(uint(F)%32)&9728 != 0 {
		goto W
	}
	ar = 0
X:
	if ar == 0 {
		goto Y
	}
	t = s
Z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if int32(1)<<(uint(G)%32)&9728 != 0 {
		goto aa
	}
	as = 0
ab:
	if as == 0 {
		goto ac
	}
	u = t
ad:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if int32(1)<<(uint(H)%32)&9728 != 0 {
		goto ae
	}
	at = 0
af:
	if at == 0 {
		goto ag
	}
	v = u
ah:
	au = 4
	av = h + au
	aw = ao - au
	if aw != 0 {
		h = av
		r = v
		ao = aw
		goto R
	}
	if an == 0 {
		e = v
		goto j
	}
	ax = av
	ay = v
	goto v
S:
	ap = base.B2i32(uint32(E) <= 13)
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(E)
	s = r + 1
	goto V
W:
	ar = base.B2i32(uint32(F) <= 13)
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(s+d))) = uint8(F)
	t = s + 1
	goto Z
aa:
	as = base.B2i32(uint32(G) <= 13)
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(G)
	u = t + 1
	goto ad
ae:
	at = base.B2i32(uint32(H) <= 13)
	goto af
ag:
	*(*uint8)(unsafe.Add(a, uint32(u+d))) = uint8(H)
	v = u + 1
	goto ah
x:
	aA = base.B2i32(uint32(J) <= 13)
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(w+d))) = uint8(J)
	K = w + 1
	goto A
B:
	x = d
	O = 0
	goto k
C:
	aF = *(*int32)(unsafe.Add(a, _consts[102]))
	if aF == 0 {
		goto ai
	}
	aJ = aF
aj:
	aK = 12
	N = Fn2946(m, aJ)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if N == 0 {
		l = aK
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 38654705664
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	l = aK
	goto c
ai:
	aG = Fn3531(m, 1, 16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = aG
	aH = 12
	bB = Fn2985(m, aG)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		l = aH
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, _consts[102]))
	if aI == 0 {
		l = aH
		goto c
	}
	aJ = aI
	goto aj
m:
	b2 = Fn11253(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8439047
	Q = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	b4 = *(*int32)(unsafe.Add(a, _consts[105]))
	aV = Fn10001(m, b4, 0, 8558530, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	Fn9645(m, b6, aV, 8515591, 6, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto n
D:
	P = 0
	goto E
F:
	bU = Fn8188(m, aP, aO, 9355702, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = bW
	goto G
H:
	aR = 9258761
	goto I
J:
	aS = o
	goto K
L:
	aT = 9258561
	goto M
}
func Fn10920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, bn, t, G, H, u, o, b, bo, bp, I, bq, J, X, K, v int32
	var w, Y, Z, br, aa, ab, ac, ad, ae, af, L, c, d, ag, ah, bs int32
	var ai, aj, bt, ak, al, bu, am, an, bv, ao, ap, aq, x, bw, bx, y int32
	var by, bz, bA, ar, bB, as, bC, f, at, au, av, bD, N, bE, bF, aw int32
	var bG, bH, bI, bJ, O, bK, bL, bM, g, bN, P, bO, bP, ax, bQ, ay int32
	var j, bR, z, A, n, bS, bT, az, bU, bV, aA, Q, aB, bW, aC, aD int32
	var aE, aF, k, aG, aH, B, aI, aJ, aK, aL, R, aM, aN, aO, aP, S int32
	var aQ, aR, aS, p, aT, aU, aV, bX, bY, C, aW, aX, T, U, aY, aZ int32
	var a0, a1, a2, e, a3, i, a4, a5, V, bZ, b0, a6, a7, b1, b2, b3 int32
	var q, a8, b4, a9, b5, b6, ba, r, bb, b7, bc, b8, bd, b9, ca, be int32
	var cb, cc, cd, D, E, bf, ce, s, cf, bg, cg, ch, ci, cj, ck, h int32
	var bh, cl, bi, bj, cm, cn, co, bk, cp, cq, cr, cs, F, ct, cu, bl int32
	var bm, l int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	_, _, _ = ck, cm, cq
	W = 0
	bn = m.G0
	t = bn - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == W {
		goto m
	}
	b = Fn11256(m, o)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn11262(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	I = l0 + 48
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = bq + J<<4
	K = o & 3
	if K == 0 {
		goto n
	}
	v = X
	w = I
	Y = K
o:
	cv = *(*int64)(unsafe.Add(a, uint32(w)))
	Z = 8
	br = *(*int32)(unsafe.Add(a, uint32(w+Z)))
	*(*int32)(unsafe.Add(a, uint32(v+Z))) = br
	*(*int64)(unsafe.Add(a, uint32(v))) = cv
	aa = 16
	ab = w + aa
	ac = v + aa
	ad = Y - 1
	if ad != 0 {
		v = ac
		w = ab
		Y = ad
		goto o
	}
	ae = ac
	af = ab
	L = K + J
p:
	if 3 <= uint32((o-1)&268435455) {
		goto q
	}
	x = L
r:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx + (x - bw)
	y = b
s:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bA&16 != 0 {
		goto t
	}
	ar = 216
u:
	bB = *(*int32)(unsafe.Add(a, uint32(bz+ar)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = as
	bC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if y != 0 {
		goto v
	}
	f = 23159960
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if y != 0 {
		goto x
	}
	at = 7
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = at
	if bC&64 != 0 {
		goto z
	}
	au = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au
	av = G & 134217728
	if av == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bD == 0 {
		goto B
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bF) < 2 {
		goto C
	}
	aw = Fn11278(m, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aw
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bH&64 != 0 {
		O = aw
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bI - 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = bJ
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn11320(m, O, bK, 1894)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
e:
	Fn11569(m, u)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bN == 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	if H != 0 {
		goto E
	}
	q = t
F:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	a8 = *(*int32)(unsafe.Add(a, _consts[108]))
	if a8 != 0 {
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	a9 = b4
H:
	m.T0[a9].(func(*base.Module, int32, int32))(m, l0, q)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[94])) = b6
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ba != 0 {
		goto I
	}
J:
	if av != 0 {
		goto K
	}
L:
	if q != t {
		goto g
	}
	Fn11796(m, q)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
g:
	D = 1
	E = *(*int32)(unsafe.Add(a, _consts[94]))
	if E == 0 {
		l = D
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bf == 0 {
		l = D
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if ce == 1 {
		l = D
		goto b
	}
	if G&131072 != 0 {
		l = D
		goto b
	}
	if G&2097152 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = cf - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ch&-1008 != 0 {
		goto d
	}
	Fn11207(m, s)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
d:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cj&4 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = l0
c:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, _consts[13]))
	if ct != 0 {
		goto O
	}
	l = F + 28 | 1
b:
	m.G0 = t + 16
	return l
m:
	y = W
	goto s
a:
	return 0
n:
	ae = X
	af = I
	L = J
	goto p
q:
	c = ae
	d = af
	ag = L
P:
	cw = *(*int64)(unsafe.Add(a, uint32(d)))
	ah = 8
	bs = *(*int32)(unsafe.Add(a, uint32(d+ah)))
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = bs
	*(*int64)(unsafe.Add(a, uint32(c))) = cw
	ai = 16
	cx = *(*int64)(unsafe.Add(a, uint32(d+ai)))
	aj = 24
	bt = *(*int32)(unsafe.Add(a, uint32(d+aj)))
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = bt
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = cx
	ak = 32
	cy = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	al = 40
	bu = *(*int32)(unsafe.Add(a, uint32(d+al)))
	*(*int32)(unsafe.Add(a, uint32(c+al))) = bu
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = cy
	am = 48
	cz = *(*int64)(unsafe.Add(a, uint32(d+am)))
	an = 56
	bv = *(*int32)(unsafe.Add(a, uint32(d+an)))
	*(*int32)(unsafe.Add(a, uint32(c+an))) = bv
	*(*int64)(unsafe.Add(a, uint32(c+am))) = cz
	ao = ag + 4
	ap = -64
	aq = d - ap
	if aq != I+o<<4 {
		c = c - ap
		d = aq
		ag = ao
		goto P
	}
	x = ao
	goto r
t:
	ar = 220
	goto u
v:
	f = y
	goto w
x:
	at = 775
	goto y
z:
	au = 6
	goto A
B:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = N
	goto e
C:
	O = f
	goto f
D:
	P = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if P&1 != 0 {
		goto Q
	}
	ax = P
R:
	if ax == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bR) < uint32(j) {
		goto U
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bY&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay + j*28
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(C) <= uint32(j) {
		goto i
	}
	aW = l0 + j<<4 + 48
	aX = C - j
	T = aX & 7
	if T != 0 {
		goto V
	}
	a1 = aW
	a2 = aX
W:
	if 4294967288 < uint32(j-C) {
		goto i
	}
	e = a1
	a3 = a2
X:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e+120))) = i
	*(*int32)(unsafe.Add(a, uint32(e+104))) = i
	*(*int32)(unsafe.Add(a, uint32(e+88))) = i
	*(*int32)(unsafe.Add(a, uint32(e+72))) = i
	*(*int32)(unsafe.Add(a, uint32(e+56))) = i
	*(*int32)(unsafe.Add(a, uint32(e+40))) = i
	*(*int32)(unsafe.Add(a, uint32(e+24))) = i
	a4 = 8
	*(*int32)(unsafe.Add(a, uint32(e+a4))) = i
	a5 = a3 - a4
	if a5 != 0 {
		e = e + 128
		a3 = a5
		goto X
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if V&1 != 0 {
		goto Y
	}
	a6 = V
Z:
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a6
	a7 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a7 == 7408 {
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b2 | 131072
	m.T0[a7].(func(*base.Module, int32))(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto g
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[111]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+P)))
	ax = bP
	goto R
S:
	Fn10109(m, g)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto T
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if bS&1 == 0 {
		goto ab
	}
ac:
	az = z << 4
	bU = *(*int32)(unsafe.Add(a, uint32(A)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+60))
	aA = bU + bV
	if n == aA {
		goto ad
	}
	aD = l0 + az
	aE = (aA - n) << 4
	if n+1 == z {
		goto ae
	}
	aF = z - n
	k = aD
	aG = 0
	aH = aF & -2
af:
	B = k + aE
	aI = 40
	aJ = k + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B+aI))) = aK
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	R = 32
	cA = *(*int64)(unsafe.Add(a, uint32(k+R)))
	*(*int64)(unsafe.Add(a, uint32(B+R))) = cA
	aM = 24
	aN = k + aM
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(B+aM))) = aO
	aP = 16
	cB = *(*int64)(unsafe.Add(a, uint32(k+aP)))
	*(*int64)(unsafe.Add(a, uint32(B+aP))) = cB
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	S = aO | (aG | aK)
	aQ = k - R
	aR = aH - 2
	if aR != 0 {
		k = aQ
		aG = S
		aH = aR
		goto af
	}
	if aF&1 == 0 {
		aV = S
		goto ag
	}
	aS = S
	p = aQ + 32
ah:
	aT = aE + p
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aU
	cC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = cC
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	aV = aS | aU
ag:
	if aV&65280 == 0 {
		goto j
	}
ai:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bX | 524288
j:
	goto h
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bT + n*28
	goto ac
ad:
	Q = l0 + az + 41
	aB = n - z
aj:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bW != 0 {
		goto ai
	}
	aC = aB + 1
	if aC != 0 {
		Q = Q - 16
		aB = aC
		goto aj
	}
	goto j
ae:
	aS = 0
	p = aD + 32
	goto ah
V:
	U = aW
	aY = T
ak:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = 0
	aZ = U + 16
	a0 = aY - 1
	if a0 != 0 {
		U = aZ
		aY = a0
		goto ak
	}
	a1 = aZ
	a2 = C - j - T
	goto W
Y:
	bZ = *(*int32)(unsafe.Add(a, _consts[111]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+V)))
	a6 = b0
	goto Z
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = b1 | 1
	goto b
E:
	q = H
	goto F
G:
	a9 = a8
	goto H
I:
	r = l0 + 48
	bb = ba
al:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if b7 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
k:
	be = bb - 1
	if be != 0 {
		r = r + 16
		bb = be
		goto al
	}
	goto J
K:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn10114(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto L
M:
	Fn11591(m, s)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto d
N:
	ck = 25636336
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, _consts[112])) = bh
	cD = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, _consts[109])) = cD
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = cl - h
	if bi == 16384 {
		goto am
	}
	bk = *(*int32)(unsafe.Add(a, _consts[113]))
	if 31 < uint32(bk) {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, _consts[114]))
	if bi != cp {
		goto l
	}
	cq = 25637460
	cr = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cr
	*(*int32)(unsafe.Add(a, _consts[113])) = bk + 1
	*(*int32)(unsafe.Add(a, _consts[115])) = h
	goto c
am:
	bj = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(bj) <= 31 {
		goto an
	}
	Fn9438(m, h)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto c
an:
	cm = 25637468
	cn = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cn
	*(*int32)(unsafe.Add(a, _consts[116])) = bj + 1
	*(*int32)(unsafe.Add(a, _consts[117])) = h
	goto c
l:
	Fn9438(m, h)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(F)+24)))
	if cu != 149 {
		goto ao
	}
	bm = F
ap:
	l = bm | 1
	goto b
ao:
	*(*int32)(unsafe.Add(a, _consts[101])) = F
	bl = 25636712
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	bm = bl
	goto ap
}
func Fn11326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, b, h, i, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c+(g|l1)<<2)))
	if d != -1 {
		goto b
	}
a:
	return 0
b:
	e = d
c:
	b = e + c
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != l1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i == 0 {
		return b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != -1 {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bd, e, be, H, bf, p, bg, bh, bi, bj, u, bk, v, bl, bm, ai int32
	var bn, bo, aj, ak, bp, bq, g, h, c, br, bs, al, bt, bu, am, bv int32
	var bw, bx, by, bz, bA, bB, bC, an, ao, bD, bE, bF, bG, w, bH, ap int32
	var bI, bJ, bK, bL, b, aq, x, y, ar, n, i, bM, bN, bO, as, I int32
	var J, z, at, au, A, K, av, aw, q, L, N, O, ax, ay, P, r int32
	var az, aA, aB, aC, aD, aE, Q, R, bP, bQ, B, bR, aF, S, aG, aH int32
	var aI, T, U, bS, bT, bU, bV, bW, V, bX, bY, bZ, b0, b1, aJ, aK int32
	var b2, b3, b4, b5, b6, aL, b7, j, W, b8, aM, aN, aO, aP, b9, ca int32
	var cb, cc, cd, aQ, X, ce, Y, o, cf, cg, aR, Z, s, aS, aT, aU int32
	var aV, aW, aX, aa, ab, ch, ci, C, cj, aY, ac, aZ, a0, a1, ad, ae int32
	var ck, cl, cm, f, a2, af, ag, a3, cn, a4, D, co, cp, cq, cr, cs int32
	var ct, cu, E, cv, F, cw, t, a5, d, G, cx, cy, cz, cA, a6, cB int32
	var cC, cD, cE, cF, cG, cH, a7, ah, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, k, cV, a8, a9, cW, cX, ba, cY, bb, cZ, bc int32
	var c0, c1, c2, c3, c4 int32
	var l int64
	_, _ = bR, cj
	bd = m.G0
	e = bd - 48
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if be == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if bf != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if p == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if bg != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if bh != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if bi != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if bj != 0 {
		goto c
	}
m:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	u = 0
	Fn12326(m, l0, 4, 522, 2, u, u, u, u, 9290044, e+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
c:
	v = 0
	if l2 == v {
		g = l1
		h = v
		goto h
	}
	if l3 != 0 {
		g = l1
		h = v
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bl != 0 {
		goto y
	}
	aj = 0
	ak = Fn12397(m, l1, l2, aj, aj)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ak != 0 {
		g = l1
		h = ak
		goto h
	}
	Fn12324(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = e + 48
	return
a:
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if c != 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bz != 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto B
	}
	bF = Fn12430(m, an, 0, h)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = bF
n:
	if w != 0 {
		b = w
		goto i
	}
	Fn12324(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
y:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	ai = Fn12162(m, bm, l2, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ai != 0 {
		g = ai
		h = v
		goto h
	}
	Fn12324(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
i:
	if 0 < l4 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch b2 - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aL != 0 {
		j = aL
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = b7
j:
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b8 == 3 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aM == 0 {
		goto o
	}
	aN = 65535
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	if uint32(aN) <= uint32(aO) {
		goto I
	}
	aP = aO
J:
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aP)
o:
	b9 = Fn12247(m, l0, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 < 0 {
		goto K
	}
	if l7 != 0 {
		goto L
	}
	X = l6
M:
	if l3 == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ce != 0 {
		goto f
	}
	Y = b + 36
	o = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == cf {
		f = o
		goto d
	}
	if l2 != 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if a1 == 2147483647 {
		f = o
		goto d
	}
	ad = a0
	ae = a1
O:
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae < ck {
		f = o
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+ae*20)))
	f = cm
d:
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	if f != 0 {
		goto f
	}
	a2 = 8708488
	if l2 == a2 {
		goto P
	}
	if l2 == 0 {
		goto Q
	}
	af = l2
	ag = a2
R:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a3 != cn {
		goto S
	}
	a4 = 1
	if a3 != 0 {
		af = af + a4
		ag = ag + a4
		goto R
	}
	D = 1
k:
	if D == 0 {
		goto p
	}
	co = Fn12453(m, b, l2, Y)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if 0 <= co {
		goto p
	}
	Fn12324(m, l0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
p:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cr != 0 {
		goto f
	}
	cs = Fn12404(m, b, 0, l2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto T
	}
	if l2 != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	F = 0
	Fn12326(m, l0, 3, 201, 1, F, F, F, F, 9321957, e+16)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
f:
	if 0 < X {
		goto V
	}
W:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cW == 0 {
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cX&1 != 0 {
		goto b
	}
	ba = l0 + 108
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = Fn12581(m, ba, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if 0 < bb {
		goto q
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bc
	if bc <= bb {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = Fn12577(m, ba, c0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c1 & c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c4 | 1
	goto b
r:
	bI = *(*int32)(unsafe.Add(a, _consts[118]))
	if bI == 0 {
		b = c
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[119]))
	if bJ == 0 {
		b = c
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[bK].(func(*base.Module, int32))(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	b = c
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	goto r
z:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = bs - al
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bu != 0 {
		goto X
	}
	if h != 0 {
		ap = h
		goto s
	}
	am = Fn12622(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	if am != 0 {
		goto r
	}
	Fn12324(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[bx].(func(*base.Module, int32))(m, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
X:
	ap = g
	goto s
A:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = Fn12430(m, bA, 0, g)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	w = bB
	goto n
B:
	ao = 0
	bD = Fn12429(m, an, ao, g, ao)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	w = bD
	goto n
C:
	aq = l4
	x = l5
	y = 0
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(x+4)))
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	i = Fn12404(m, 0, ar, n)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if i != 0 {
		goto Z
	}
	Fn12324(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aJ = y
aa:
	aK = aq - 1
	if aK != 0 {
		aq = aK
		x = x + 8
		y = aJ
		goto Y
	}
	goto D
Z:
	if y == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = i
ac:
	if l3 == 0 {
		goto t
	}
	if l2 != n {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
t:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if n == bN {
		goto e
	}
	if n != 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if aI == 2147483647 {
		goto e
	}
	T = aH
	U = aI
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if U < bS {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(bT+U*20))) = i
e:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bU != 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bV == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bW == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if bX == 0 {
		goto g
	}
	bY = Fn12570(m, l0+108, V, b, l2, i, ar)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bY & b0
g:
	aJ = i
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	goto ac
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	I = base.I32_rotl(as, int32(15))
	J = as ^ 15104
	z = 0
af:
	at = n + z
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au == 0 {
		q = I
		L = J
		goto l
	}
	A = (J + au) * 9
	K = base.I32_rotl(A+I, int32(7)) * 5
	if z == -2 {
		q = K
		L = A
		goto l
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	if av == 0 {
		q = K
		L = A
		goto l
	}
	aw = (A + av) * 9
	I = base.I32_rotl(aw+K, int32(7)) * 5
	J = aw
	z = z + 2
	goto af
ag:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	r = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if r == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aA = (r - 1) & ay
	aB = az + aA<<3
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto e
	}
	aD = aA
	aE = aC
	Q = aB
ah:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 2147483647 {
		goto u
	}
	if aE != ay {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+R<<3)))
	if bQ == n {
		T = P
		U = R
		goto ae
	}
u:
	B = aD + 1
	bR = base.B2i32(B == r)
	if B == r {
		goto ai
	}
	aF = B
aj:
	if B == r {
		goto ak
	}
	S = Q + 8
al:
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if aG != 0 {
		aD = aF
		aE = aG
		Q = S
		goto ah
	}
	goto e
am:
	N = q ^ L + base.I32_rotl(q, int32(14))
	O = N ^ q + base.I32_rotl(N, int32(26))
	ax = O ^ N + base.I32_rotl(O, int32(5))
	ay = ax ^ O + base.I32_rotl(ax, int32(24)) | -2147483648
	goto ag
l:
	goto am
ai:
	aF = 0
	goto aj
ak:
	S = az
	goto al
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+48))
	j = b6
	goto j
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	j = b4
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	goto H
I:
	aP = aN
	goto J
K:
	Fn12449(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn12410(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
L:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cd&4 != 0 {
		goto an
	}
	aQ = l7
ao:
	X = l6 - aQ
	goto M
an:
	aQ = 0
	goto ao
N:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	aR = Fn12156(m, cg, l2)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	s = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if s == 0 {
		f = o
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aT = (s - 1) & aR
	aU = aS + aT<<3
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		f = o
		goto d
	}
	aW = aT
	aX = aV
	aa = aU
ap:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 2147483647 {
		goto v
	}
	if aX != aR {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+ab<<3)))
	if ci == l2 {
		ad = Z
		ae = ab
		goto O
	}
v:
	C = aW + 1
	cj = base.B2i32(C == s)
	if C == s {
		goto aq
	}
	aY = C
ar:
	if C == s {
		goto as
	}
	ac = aa + 8
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ != 0 {
		aW = aY
		aX = aZ
		aa = ac
		goto ap
	}
	f = o
	goto d
aq:
	aY = 0
	goto ar
as:
	ac = aS
	goto at
P:
	D = 1
	goto k
Q:
	D = 0
	goto k
S:
	D = 0
	goto k
T:
	Fn12324(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
U:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	Fn12326(m, l0, 3, 201, 1, l2, E, E, E, 9321997, e)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto f
V:
	t = 0
	a5 = X
	d = l8
au:
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cx != 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if cy != 0 {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = 0
	ah = Fn12397(m, cH, G, a7, a7)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if ah == 0 {
		goto aw
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cM = Fn12385(m, l0, ah, 0, cK, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[cO].(func(*base.Module, int32))(m, ah)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	k = cM
x:
	if k != 0 {
		goto ax
	}
	a8 = t
ay:
	a9 = a5 - 1
	if a9 != 0 {
		t = a8
		a5 = a9
		d = d + 20
		goto au
	}
	goto W
w:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cT = Fn12385(m, l0, cQ, G, cR, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	k = cT
	goto x
av:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = Fn12162(m, cz, G, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if a6 == 0 {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cF = Fn12385(m, l0, a6, 0, cD, cE)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	k = cF
	goto x
az:
	Fn12324(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
aw:
	Fn12324(m, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
ax:
	if t == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
aB:
	a8 = k
	goto ay
aA:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(cV)+44)) = k
	goto aB
}
func Fn12418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bm, k, bn, R, d, bo, A, j, h, e, b, aL, aM, aN, aO int32
	var bp, bq, br, bs, I, J, S, s, aP, T, aj, aQ, aR, bt, bu, K int32
	var ak, U, al, aS, aT, am, aU, aV, aW, an, B, ao, aX, aY, n, bv int32
	var aZ, a0, a1, bw, a2, a3, a4, bx, g, by, bz, bA, bB, bC, a5, bD int32
	var bE, ap, q, bF, bG, bH, L, N, a6, a7, bI, bJ, bK, a8, bL, c int32
	var bM, a9, bN, bO, ba, bb, bP, bQ, bR, aq, V, W, X, bS, bT, bc int32
	var bd, be, C, D, O, o, l, E, bU, ar, as, at, P, bV, bW, bX int32
	var bY, Y, Z, bf, bZ, b0, b1, aa, Q, ab, ac, au, av, aw, ax, ay int32
	var t, F, G, u, b2, b3, v, r, bg, b4, b5, az, bh, b6, b7, aA int32
	var aB, ad, b8, f, b9, bi, ca, cb, cc, cd, ce, cf, bj, cg, i, ch int32
	var bk, ci, cj, ck, cl, cm, aC, aD, aE, aF, aG, cn, H, aH, aI, aJ int32
	var bl, co, cp, cq, w, cr, aK, cs, ct, cu, ae, af, ag, cv, ah, ai int32
	var x, y, z int64
	_, _ = bt, bU
	p = 0
	bm = m.G0
	k = bm - 16
	m.G0 = k
	if l2 == p {
		H = l1
		aH = p
		aI = p
		aJ = k
		goto o
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bn == 0 {
		H = l1
		aH = p
		aI = p
		aJ = k
		goto o
	}
	R = -1
	d = Fn12132(m, 50)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if d == 0 {
		ah = k
		ai = R
		goto g
	}
	if l3 != 0 {
		goto H
	}
	bh = -1
	if d == 0 {
		aA = bh
		goto p
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b6&3 != 0 {
		aA = bh
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = base.B2i32(b7 == 0)
p:
	if aA != 0 {
		goto q
	}
	aB = p
	ad = 0
I:
	b8 = *(*int32)(unsafe.Add(a, _consts[121]))
	f = m.T0[b8].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if f == 0 {
		w = aB
		goto b
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bi
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	ca = *(*int32)(unsafe.Add(a, _consts[118]))
	if ca == bi {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, _consts[119]))
	if cb == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[cc].(func(*base.Module, int32))(m, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l0
	ce = Fn12134(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ce
	if ad == 0 {
		aC = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = f
	aD = l1
	aE = f
	aF = aB
	aG = k
t:
	Fn12135(m, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	H = aD
	aH = aE
	aI = aF
	aJ = aG
o:
	if H != 0 {
		goto J
	}
K:
	ah = aJ
	ai = 0
g:
	m.G0 = ah + 16
	return ai
h:
	if ae == 0 {
		ah = af
		ai = ag
		goto g
	}
	Fn12415(m, ae)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ah = af
	ai = ag
	goto g
i:
	Fn12135(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[ct].(func(*base.Module, int32))(m, n)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ae = aK
	af = k
	ag = R
	goto h
b:
	Fn12135(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ae = w
	af = k
	ag = R
	goto h
L:
	Fn12410(m, i)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn12135(m, d)
	a = m.M
	cq = m.ExcPending
	if cq == 0 {
		ae = bj
		af = k
		ag = R
		goto h
	}
a:
	return 0
s:
	aD = l1
	aE = aC
	aF = aC
	aG = k
	goto t
q:
	bj = 0
	cg = *(*int32)(unsafe.Add(a, _consts[121]))
	i = m.T0[cg].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if i == 0 {
		w = bj
		goto b
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	bk = Fn12622(m, 9355702)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bk
	if bk == 0 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, _consts[118]))
	if cj == 0 {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, _consts[119]))
	if ck == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[cl].(func(*base.Module, int32))(m, i)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l0
	aC = i
	goto s
M:
	if r != 0 {
		aD = l1
		aE = v
		aF = r
		aG = k
		goto t
	}
	goto q
H:
	A = l2
	j = l3
	h = l2
	e = p
	b = p
v:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aL != 38 {
		goto N
	}
	if A != h {
		goto O
	}
P:
	if 3 <= uint32(j) {
		goto Q
	}
	bt = base.B2i32(j == 1)
	if j == 1 {
		v = e
		r = b
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bu != 35 {
		goto R
	}
	if j == 2 {
		v = e
		r = b
		goto c
	}
S:
	K = h + 2
	ak = 0
	U = j - 3
T:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if al == 59 {
		goto U
	}
	if 9 < uint32((al-48)&255) {
		goto V
	}
	aS = 1114112
	aT = ak*10 + al - 48
	if aS <= aT {
		goto W
	}
	am = aT
X:
	aU = 1
	aV = U - aU
	if aV != -1 {
		K = K + aU
		ak = am
		U = aV
		goto T
	}
	C = j + h
	D = am
	O = 0
j:
	if D == 0 {
		aa = O
		Q = C
		ab = e
		ac = b
		goto e
	}
	o = k + 6
	if 1114111 < D {
		goto Y
	}
	l = D
Z:
	E = 0
	if o == E {
		Y = E
		goto k
	}
	if l < 0 {
		Y = E
		goto k
	}
	if 128 <= uint32(l) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(l)
	Y = 1
k:
	Z = Y
l:
	bf = k + 6
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bf))) = uint8(bZ)
	b0 = Fn12146(m, d, bf)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		au = C
		av = O
		aw = C
		ax = e
		ay = b
		goto w
	}
	w = b
	goto b
c:
	bg = -1
	if d == 0 {
		az = bg
		goto x
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b4&3 != 0 {
		az = bg
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = base.B2i32(b5 == 0)
x:
	if az != 0 {
		goto M
	}
	aB = r
	ad = v
	goto I
d:
	if t == F {
		v = G
		r = u
		goto c
	}
	b2 = Fn12145(m, d, t, F-t)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		w = u
		goto b
	}
	v = G
	r = u
	goto c
ab:
	t = an
	F = ao + 1
	G = e
	u = b
	goto d
N:
	if aL == 0 {
		t = A
		F = h
		G = e
		u = b
		goto d
	}
	aM = 1
	aN = h + aM
	aO = j - aM
	if aO != 0 {
		j = aO
		h = aN
		goto v
	}
	t = A
	F = aN
	G = e
	u = b
	goto d
O:
	bp = Fn12145(m, d, A, h-A)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		w = b
		goto b
	}
	goto P
w:
	if av != 0 {
		A = au
		j = av
		h = aw
		e = ax
		b = ay
		goto v
	}
	t = au
	F = aw
	G = ax
	u = ay
	goto d
e:
	au = Q
	av = aa
	aw = Q
	ax = ab
	ay = ac
	goto w
V:
	aa = U + 1
	Q = K
	ab = e
	ac = b
	goto e
ac:
	aa = S + 1
	Q = I
	ab = e
	ac = b
	goto e
ad:
	C = I + 1
	D = J
	O = S
	goto j
y:
	aW = 1
	an = h + aW
	B = 0
ae:
	ao = h + B
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if aX == 0 {
		goto ab
	}
	if aX == 59 {
		goto af
	}
	aY = B + 1
	if j-aW != aY {
		B = aY
		goto ae
	}
	t = an
	F = j + h
	G = e
	u = b
	goto d
R:
	if j == 1 {
		v = e
		r = b
		goto c
	}
	goto y
Q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if br != 35 {
		goto y
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if bs != 120 {
		goto S
	}
	if j == 3 {
		v = e
		r = b
		goto c
	}
	I = h + 3
	J = 0
	S = j - 4
ag:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if s == 59 {
		goto ad
	}
	aP = 48
	if uint32((s-aP)&255) <= 9 {
		T = s + J<<4 - aP
		goto z
	}
	if uint32((s-97)&255) <= 5 {
		T = J<<4 + s - 87
		goto z
	}
	if 5 < uint32((s-65)&255) {
		goto ac
	}
	T = J<<4 + s - 55
z:
	if 1114112 <= T {
		goto ah
	}
	aj = T
ai:
	aQ = 1
	aR = S - aQ
	if aR != -1 {
		I = I + aQ
		J = aj
		S = aR
		goto ag
	}
	C = j + h
	D = aj
	O = 0
	goto j
ah:
	aj = 1114112
	goto ai
U:
	C = K + 1
	D = ak
	O = U
	goto j
W:
	am = aS
	goto X
af:
	if B != 0 {
		goto aj
	}
	bc = e
	bd = b
ak:
	be = 2
	aa = j - B - be
	Q = ao + be
	ab = bc
	ac = bd
	goto e
aj:
	n = Fn12621(m, an, B)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if n == 0 {
		w = b
		goto b
	}
	if l0 == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	if a0 == 0 {
		goto A
	}
	a1 = Fn12230(m, a0, n)
	a = m.M
	if a1 != 0 {
		g = a1
		goto B
	}
A:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bw == 1 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a2 == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	if a3 == 0 {
		goto f
	}
	a4 = Fn12230(m, a3, n)
	a = m.M
	if a4 != 0 {
		g = a4
		goto B
	}
f:
	bx = Fn12167(m, n)
	a = m.M
	g = bx
B:
	if g != 0 {
		goto al
	}
am:
	a5 = -1
	if d == 0 {
		ap = a5
		goto C
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bD&3 != 0 {
		ap = a5
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = base.B2i32(bE == 0)
C:
	if ap != 0 {
		goto an
	}
	q = Fn12419(m, l0, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if q == 0 {
		aK = b
		goto i
	}
	bG = Fn12134(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = bG
	if e == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	L = q
	N = b
D:
	if g == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if a6&1 != 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if a7 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = a6 | 8
	bI = Fn12418(m, l0, g, a7, -1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+72))
	a8 = bK & -9
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = a8
	if bI < 0 {
		aK = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = a8 | 1
m:
	bL = *(*int32)(unsafe.Add(a, _consts[121]))
	c = m.T0[bL].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if c != 0 {
		goto ap
	}
	ba = n
	bb = 25496368
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.T0[bP].(func(*base.Module, int32))(m, ba)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
E:
	if c == 0 {
		w = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	if g != 0 {
		goto ar
	}
as:
	aq = 0
	if L == aq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = c
	V = aq
	W = c
	X = N
n:
	bS = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[bS].(func(*base.Module, int32))(m, V)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bc = W
	bd = X
	goto ak
al:
	by = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if by == 6 {
		goto au
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+72)))
	if bC&8 != 0 {
		V = n
		W = e
		X = b
		goto n
	}
	goto am
au:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bA = Fn12146(m, d, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		V = n
		W = e
		X = b
		goto n
	}
	aK = b
	goto i
an:
	L = e
	N = b
	goto D
ao:
	L = q
	N = q
	goto D
ap:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	bN = *(*int32)(unsafe.Add(a, _consts[118]))
	if bN == a9 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, _consts[119]))
	if bO == 0 {
		goto E
	}
	ba = c
	bb = 25695204
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	bR = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bR
	goto as
at:
	V = aq
	W = c
	X = c
	goto n
Y:
	l = 65533
	goto Z
aa:
	bU = base.B2i32(uint32(l) < 2048)
	if uint32(l) < 2048 {
		goto av
	}
	if uint32(l) < 65536 {
		goto aw
	}
	if 1114111 < uint32(l) {
		Y = E
		goto k
	}
	ar = 1
	as = 240
	at = 18
	P = 12
F:
	bV = as | int32(uint32(l)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bV)
	bW = int32(uint32(l)>>(uint(P)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bW)
	if uint32(l) < 2048 {
		goto ax
	}
	bX = int32(uint32(l)>>(uint(P-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bX)
	if ar == 0 {
		goto ay
	}
	bY = int32(uint32(l)>>(uint(P-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(bY)
	Z = k + 10 - o
	goto l
av:
	ar = E
	as = 192
	at = 6
	P = 0
	goto F
aw:
	ar = E
	as = 224
	at = 12
	P = 6
	goto F
ax:
	Z = k + 8 - o
	goto l
ay:
	Z = k + 9 - o
	goto l
J:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bl != 0 {
		goto az
	}
G:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aI
	goto K
az:
	Fn12415(m, bl)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn12797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, D, E, aW, q, t, g, r, e, af, s, u, ag, N, ah, ai int32
	var aj, ak, al, am, O, an, ao, ap, aq, F, aX, x, y, z, aY, aZ int32
	var P, ar, G, a0, Q, as, at, au, av, a1, aw, R, ax, ay, az, a2 int32
	var A, aA, i, a3, aB, aC, S, T, a4, U, V, aD, a5, B, a6, a7 int32
	var a8, a9, ba, W, aE, H, aF, bb, X, bc, aG, bd, Y, v, be, w int32
	var aH, aI, bf, aJ, Z, I, aa, l, bg, ab, C, bh, ac, J, aK, bi int32
	var k, K, n, o, f, bj, bk, bl, bm, p, aL, bn, h, bo, aM, bp int32
	var aN, aO, aP, bq, L, br, bs, bt, bu, ad, aQ, bv, bw, j, aR, bx int32
	var ae, aS, aT, d, aU, by, bz, aV, b int32
	_, _, _ = aW, aZ, bi
	c = 0
	if l0 == l1 {
		goto i
	}
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 6 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 6 {
		goto i
	}
	aW = base.B2i32(uint32(E) < uint32(D))
	if uint32(E) < uint32(D) {
		goto r
	}
	q = l0
s:
	t = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(E) < uint32(D) {
		goto t
	}
	g = l1
u:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t == r {
		goto c
	}
	if uint32(t-1) < 6 {
		goto c
	}
	if uint32(r-1) < 6 {
		goto c
	}
	if uint32(r) < uint32(t) {
		goto v
	}
	e = r
w:
	if uint32(t) < uint32(r) {
		goto x
	}
	af = r
y:
	switch af - 7 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 4:
		goto B
	case 6:
		goto C
	case 8:
		goto D
	case 93:
		goto E
	case 94, 95, 96, 97, 98, 100, 101, 102, 104, 105, 106, 108, 109, 110, 111, 112, 113, 114, 116, 117, 118, 120, 121, 122, 123, 125, 126, 127, 128:
		b = c
		goto a
	case 99:
		goto F
	case 103:
		goto G
	case 107:
		goto H
	case 115:
		goto I
	case 119:
		goto J
	case 124:
		goto K
	}
c:
	switch t - 2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
i:
	b = 1
a:
	return b
r:
	q = l1
	goto s
t:
	g = l0
	goto u
v:
	e = t
	goto w
I:
	if 125 < uint32(e) {
		b = c
		goto a
	}
	goto c
K:
	if uint32(e) < 136 {
		goto c
	}
	b = c
	goto a
J:
	if uint32(e) < 131 {
		goto c
	}
	b = c
	goto a
H:
	if uint32(e) < 122 {
		goto c
	}
	b = c
	goto a
G:
	if uint32(e) < 114 {
		goto c
	}
	b = c
	goto a
F:
	if uint32(e) < 110 {
		goto c
	}
	b = c
	goto a
E:
	if uint32(e) < 106 {
		goto c
	}
	b = c
	goto a
D:
	if uint32(e-114) < 22 {
		b = c
		goto a
	}
	if uint32(e-106) < 4 {
		b = c
		goto a
	}
	if e != 14 {
		goto c
	}
	b = c
	goto a
C:
	switch e - 14 {
	case 0, 1, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121:
		b = c
		goto a
	default:
		goto c
	}
B:
	if uint32(e-114) < 22 {
		b = c
		goto a
	}
	if uint32(e-106) < 4 {
		b = c
		goto a
	}
	if e != 12 {
		goto c
	}
	b = c
	goto a
A:
	if uint32(e-106) < 30 {
		b = c
		goto a
	}
	if e != 10 {
		goto c
	}
	b = c
	goto a
z:
	if uint32(e-100) < 22 {
		b = c
		goto a
	}
	if uint32(e-126) < 5 {
		b = c
		goto a
	}
	if e != 8 {
		goto c
	}
	b = c
	goto a
x:
	af = t
	goto y
b:
	aU = 0
	by = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if by == bz {
		goto O
	}
	aV = base.B2i32(d == aU)
P:
	if aV == 0 {
		b = aU
		goto a
	}
	goto i
M:
	if r != 3 {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if aI <= 0 {
		d = c
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aJ = aI
	Z = 0
	I = bf
R:
	if 0 < I {
		goto S
	}
	ae = aJ
	aS = I
T:
	aT = Z + 1
	if aT < ae {
		aJ = ae
		Z = aT
		I = aS
		goto R
	}
	d = 0
	goto b
L:
	i = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if r == 2 {
		goto U
	}
	aB = 0
	if i <= 255 {
		goto V
	}
	if uint32(i) < 55296 {
		goto h
	}
	if uint32(i-57344) < 8190 {
		goto h
	}
	if uint32(i-65536) <= 1048575 {
		goto h
	}
	w = -1
j:
	if w < 0 {
		goto W
	}
	aH = w
X:
	d = aH
	goto b
N:
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if l2 == 0 {
		goto Y
	}
	if u == 0 {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag == 0 {
		goto m
	}
	N = u
	ah = ag
Z:
	if 124 == ah {
		goto aa
	}
	ai = N + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj != 0 {
		N = ai
		ah = aj
		goto Z
	}
m:
	ak = 0
ab:
	al = 0
	if s == al {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am == 0 {
		goto n
	}
	O = s
	an = am
ac:
	if 124 == an {
		goto ad
	}
	ao = O + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap != 0 {
		O = ao
		an = ap
		goto ac
	}
n:
	aq = 0
ae:
	if base.B2i32(ak != al) == base.B2i32(aq == 0) {
		b = c
		goto a
	}
	F = 0
	if s == u {
		aA = 1
		goto af
	}
	if u == 0 {
		A = F
		goto k
	}
	if s == 0 {
		A = F
		goto k
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x = s
	y = u
	z = aX
ag:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aY != z {
		goto ah
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	aw = y
	R = a1
	ax = x + 1
ai:
	ay = aw + 1
	if R != 0 {
		x = ax
		y = ay
		z = R
		goto ag
	}
	az = ay
aj:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	A = base.B2i32(a2 == 0)
k:
	aA = A
af:
	d = aA
	goto b
Y:
	d = base.B2i32(s != u)
	goto b
aa:
	ak = N
	goto ab
ad:
	aq = O
	goto ae
ah:
	aZ = base.B2i32(z == 42)
	if z == 42 {
		goto ak
	}
	P = x
al:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ar == 0 {
		A = F
		goto k
	}
	if z == 42 {
		goto am
	}
	G = y
an:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a0 != 42 {
		A = F
		goto k
	}
	Q = P
	as = ar
ao:
	at = 124
	if as == at {
		aw = G
		R = at
		ax = Q
		goto ai
	}
	au = Q + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av != 0 {
		Q = au
		as = av
		goto ao
	}
	az = G + 1
	goto aj
ak:
	P = y
	goto al
am:
	G = x
	goto an
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d = base.B2i32(i == a3)
	goto b
ap:
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	w = base.B2i32(i == be)
	goto j
g:
	w = v
	goto j
h:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(S-100) < 37 {
		goto o
	}
	switch S - 1 {
	case 0, 3, 4:
		v = -1
		goto g
	case 1:
		goto ap
	case 2:
		goto aq
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto o
	default:
		Y = aB
	}
p:
	v = Y
	goto g
V:
	if 31 < i {
		goto h
	}
	aC = -1
	if 13 < uint32(i) {
		v = aC
		goto g
	}
	if int32(1)<<(uint(i)%32)&9728 == 0 {
		v = aC
		goto g
	}
	goto h
o:
	X = 0
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = Fn12825(m, S, i, X, X, bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bd == X {
		Y = aG
		goto p
	}
	Y = base.B2i32(aG == 0)
	goto p
aq:
	T = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a4 <= T {
		v = T
		goto g
	}
	U = T
	V = 0
	aD = aB
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	B = *(*int32)(unsafe.Add(a, uint32(a5+V)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+16))
	W = Fn12825(m, a7, i, a8, a9, ba)
	a = m.M
	switch a6 {
	case 0:
		goto as
	default:
	case 2:
		goto at
	}
	if W == 0 {
		H = 1
		goto l
	}
	w = 0
	goto j
au:
	v = H
	goto g
l:
	aF = aD + 1
	bb = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if aF < bb {
		U = H
		V = V + 4
		aD = aF
		goto ar
	}
	goto au
as:
	if W != 0 {
		goto av
	}
	aE = U
aw:
	H = aE
	goto l
at:
	if W == 0 {
		H = U
		goto l
	}
	w = 0
	goto j
av:
	aE = 1
	goto aw
W:
	aH = 1
	goto X
Q:
	d = 1
	goto b
S:
	aa = 0
	l = I
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(bg+Z<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if C == 3 {
		j = l
		goto e
	}
	if C&-2 == 4 {
		j = l
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(bh+aa<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aK = 3
	if uint32(J-aK) < uint32(aK) {
		j = l
		goto e
	}
	bi = base.B2i32(uint32(J) < uint32(C))
	if uint32(J) < uint32(C) {
		goto ay
	}
	k = ac
az:
	K = 1
	if uint32(J) < uint32(C) {
		goto aA
	}
	n = ab
aB:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 6 {
		h = K
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f == 6 {
		h = K
		goto d
	}
	if o == 1 {
		j = l
		goto e
	}
	if f == 1 {
		j = l
		goto e
	}
	if o == f {
		goto aC
	}
	if o != 2 {
		goto aD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if bn == 0 {
		goto aE
	}
	if aL != 0 {
		goto q
	}
aF:
	aN = K
	aO = 0
aG:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bq < aP {
		j = l
		goto e
	}
	L = aP
aH:
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ad = Fn12825(m, br, L, bs, bt, bu)
	a = m.M
	if 0 <= ad {
		goto aI
	}
aJ:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+52))
	j = bw
e:
	aR = aa + 1
	if aR < j {
		aa = aR
		l = j
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+52))
	ae = bx
	aS = j
	goto T
ay:
	k = ab
	goto az
q:
	aN = 0
	aO = 1
	goto aG
d:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = 0
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(bo == aM) != base.B2i32(bp == aM) {
		goto aK
	}
	if h == 0 {
		j = l
		goto e
	}
	d = 1
	goto b
aA:
	n = ac
	goto aB
f:
	h = 0
	goto d
aC:
	if o != 2 {
		h = K
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bj < bk {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h = base.B2i32(bm <= bl)
	goto d
aL:
	switch o - 100 {
	case 0:
		goto aM
	default:
	case 6:
		goto aN
	case 10:
		goto aO
	case 14:
		goto aP
	case 22:
		goto aQ
	case 26:
		goto aR
	case 31:
		goto aS
	}
	if 135 < uint32(f) {
		d = p
		goto b
	}
	goto f
aT:
	if f == 16 {
		goto f
	}
	d = p
	goto b
aU:
	if f == 14 {
		goto f
	}
	d = p
	goto b
aV:
	if f == 12 {
		goto f
	}
	d = p
	goto b
aW:
	if f == 10 {
		goto f
	}
	d = p
	goto b
aX:
	if f == 8 {
		goto f
	}
	d = p
	goto b
aD:
	p = 1
	if o == 136 {
		d = p
		goto b
	}
	if f == 136 {
		d = p
		goto b
	}
	if base.B2i32(99 < uint32(f))&base.B2i32(100 <= uint32(o)) != 0 {
		goto aL
	}
	switch o - 7 {
	case 0:
		goto aX
	default:
		d = p
		goto b
	case 2:
		goto aW
	case 4:
		goto aV
	case 6:
		goto aU
	case 8:
		goto aT
	}
aE:
	if aL != 0 {
		goto aF
	}
	goto q
aS:
	h = base.B2i32(uint32(f-132) < 3)
	goto d
aR:
	h = base.B2i32(uint32(f-127) < 4)
	goto d
aQ:
	h = base.B2i32(uint32(f-123) < 3)
	goto d
aP:
	h = base.B2i32(uint32(f-115) < 7)
	goto d
aO:
	h = base.B2i32(uint32(f-111) < 3)
	goto d
aN:
	h = base.B2i32(uint32(f-107) < 3)
	goto d
aM:
	h = base.B2i32(uint32(f-101) < 5)
	goto d
aK:
	if h != 0 {
		j = l
		goto e
	}
	d = 1
	goto b
aI:
	aQ = 1
	if aN&base.B2i32(ad == 0) != 0 {
		d = aQ
		goto b
	}
	if aO&base.B2i32(ad == 1) != 0 {
		d = aQ
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.B2i32(bv <= L) == 0 {
		L = L + 1
		goto aH
	}
	goto aJ
O:
	aV = d
	goto P
}
func Fn12825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, aQ, ij, f, Z, aJ, jD, k, aR, jE, aS, aT, aU, ik, jF, jG int32
	var aV, aW, aX, jH, aY, aZ, a0, il, jI, jJ, a1, a2, aa, a3, d, l int32
	var n, jK, o, a4, jL, a5, a6, a7, im, jM, jN, a8, a9, ba, jO, bb int32
	var bc, bd, in, jP, jQ, be, bf, ab, bg, jR, p, bh, jS, bi, bj, bk int32
	var io, jT, jU, bl, bm, bn, jV, bo, bp, bq, ip, jW, jX, br, bs, ac int32
	var bt, aK, iq, ir, jY, q, bu, jZ, bv, bw, bx, is, j0, j1, by, bz int32
	var bA, j2, bB, bC, bD, it, j3, j4, bE, bF, ad, bG, aL, j5, r, bH int32
	var j6, bI, bJ, bK, iu, j7, j8, bL, bM, bN, j9, bO, bP, bQ, iv, ka int32
	var kb, bR, bS, ae, aM, kc, s, bT, kd, bU, bV, bW, iw, ke, kf, bX int32
	var bY, bZ, kg, b0, b1, b2, ix, kh, ki, b3, b4, af, aN, kj, t, b5 int32
	var kk, b6, b7, b8, iy, kl, km, b9, ca, cb, kn, cc, cd, ce, iz, ko int32
	var kp, cf, cg, ag, ch, kq, u, ci, kr, cj, ck, cl, iA, ks, kt, cm int32
	var cn, co, ku, cp, cq, cr, iB, kv, kw, cs, ct, ah, cu, kx, v, cv int32
	var ky, cw, cx, cy, iC, kz, kA, cz, cA, cB, kB, cC, cD, cE, iD, kC int32
	var kD, cF, cG, ai, cH, kE, w, cI, kF, cJ, cK, cL, iE, kG, kH, cM int32
	var cN, cO, kI, cP, cQ, cR, iF, kJ, kK, cS, cT, aj, cU, kL, x, cV int32
	var kM, cW, cX, cY, iG, kN, kO, cZ, c0, c1, kP, c2, c3, c4, iH, kQ int32
	var kR, c5, c6, ak, c7, kS, y, c8, kT, c9, da, db, iI, kU, kV, dc int32
	var dd, de, kW, df, dg, dh, iJ, kX, kY, di, dj, al, dk, kZ, z, dl int32
	var k0, dm, dn, do, iK, k1, k2, dp, dq, dr, k3, ds, dt, du, iL, k4 int32
	var k5, dv, dw, am, dx, k6, A, dy, k7, dz, dA, dB, iM, k8, k9, dC int32
	var dD, dE, la, dF, dG, dH, iN, lb, lc, dI, dJ, an, dK, ld, B, dL int32
	var le, dM, dN, dO, iO, lf, lg, dP, dQ, dR, lh, dS, dT, dU, iP, li int32
	var lj, dV, dW, ao, dX, lk, C, dY, ll, dZ, d0, d1, iQ, lm, ln, d2 int32
	var d3, d4, lo, d5, d6, d7, iR, lp, lq, d8, d9, ap, ea, eb, lr, D int32
	var ec, ls, ed, ee, ef, iS, lt, lu, eg, eh, ei, lv, ej, ek, el, iT int32
	var lw, lx, em, en, aq, eo, ly, E, ep, lz, eq, er, es, iU, lA, lB int32
	var et, eu, ev, lC, ew, ex, ey, iV, lD, lE, ez, eA, ar, eB, as, F int32
	var lF, G, eC, lG, eD, eE, eF, iW, lH, lI, eG, eH, eI, lJ, eJ, eK int32
	var eL, iX, lK, lL, eM, eN, at, eO, lM, H, eP, lN, eQ, eR, eS, iY int32
	var lO, lP, eT, eU, eV, lQ, eW, eX, eY, iZ, lR, lS, eZ, e0, au, e1 int32
	var i0, i1, i2, lT, I, e2, lU, e3, e4, e5, i3, lV, lW, e6, e7, e8 int32
	var lX, e9, fa, fb, i4, lY, lZ, fc, fd, av, fe, l5, J, ff, l6, fg int32
	var fh, fi, i5, l7, l8, fj, fk, fl, l9, fm, fn, fo, i6, ma, mb, fp int32
	var fq, aw, fr, mc, K, fs, md, ft, fu, fv, i7, me, mf, fw, fx, fy int32
	var mg, fz, fA, fB, i8, mh, mi, fC, fD, ax, fE, i9, ja, jb, mj, L int32
	var fF, mk, fG, fH, fI, jc, ml, mm, fJ, fK, fL, mn, fM, fN, fO, jd int32
	var mo, mp, fP, fQ, ay, fR, mq, N, fS, mr, fT, fU, fV, je, ms, mt int32
	var fW, fX, fY, mu, fZ, f0, f1, jf, mv, mw, f2, f3, az, f4, i, g int32
	var mx, O, f5, my, f6, f7, f8, jg, mz, mA, f9, ga, gb, mB, gc, gd int32
	var ge, jh, mC, mD, gf, gg, aA, gh, mE, P, gi, mF, gj, gk, gl, ji int32
	var mG, mH, gm, gn, gp, mI, gq, gr, gs, jj, mJ, mK, gt, gu, aB, gv int32
	var mL, Q, gw, mM, gx, gy, gz, jk, mN, mO, gA, gB, gC, mP, gD, gE int32
	var gF, jl, mQ, mR, gG, gH, aC, gI, mS, R, gJ, mT, gK, gL, gM, jm int32
	var mU, mV, gN, gO, gP, mW, gQ, gR, gS, jn, mX, mY, gT, gU, aD, gV int32
	var mZ, S, gW, m0, gX, gY, gZ, jo, m1, m2, g0, g1, g2, m3, g3, g4 int32
	var g5, jp, m4, m5, g6, g7, aE, g8, m6, T, g9, m7, ha, hb, hc, jq int32
	var m8, m9, hd, he, hf, na, hg, hh, hi, jr, nb, nc, hj, hk, aF, hl int32
	var nd, U, hm, ne, hn, ho, hp, js, nf, ng, hq, hr, hs, nh, ht, hu int32
	var hv, jt, ni, nj, hw, hx, aG, hy, aO, ju, hz, hA, hB, V, nk, aP int32
	var nl, hC, hD, h, hE, nm, hF, hG, hH, jv, nn, no, hI, hJ, hK, np int32
	var hL, hM, hN, jw, nq, nr, hO, hP, W, hQ, jx, jy, e, ns, X, hR int32
	var nt, hS, hT, hU, jz, nu, nv, hV, hW, hX, nw, hY, hZ, h0, jA, nx int32
	var ny, h1, h2, aH, h3, nz, Y, h4, nA, h5, h6, h7, jB, nB, nC, h8 int32
	var h9, ia, nD, ib, ic, id, jC, nE, nF, ie, ig, aI, ih, b, c, ii int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jD, jK, jR, jY, j5, kc, kj, kq, kx, kE, kL, kS, kZ, k6, ld, lk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lr, ly, lF, lM, lT, l5, mc, mj, mq, mx, mE, mL, mS, mZ, m6, nd
	_, _, _ = nl, ns, nz
	j = 0
	switch l0 - 1 {
	case 0, 2, 3, 4:
		ii = -1
		goto O
	case 1:
		goto aG
	case 5:
		goto aH
	case 6:
		aQ = j
		goto P
	case 7:
		goto aI
	case 8:
		f = j
		goto Q
	case 9:
		goto aJ
	case 10:
		d = j
		goto R
	case 11:
		goto aK
	case 12:
		ir = j
		goto S
	case 13:
		goto aL
	case 14:
		goto aM
	case 15:
		aL = j
		goto T
	default:
		e = j
	case 99:
		goto aN
	case 100:
		goto aO
	case 101:
		goto aP
	case 102:
		goto aQ
	case 103:
		goto aR
	case 104:
		goto aS
	case 105:
		goto aT
	case 106:
		goto aU
	case 107:
		goto aV
	case 108:
		goto aW
	case 109:
		goto aX
	case 110:
		goto aY
	case 111:
		goto aZ
	case 112:
		goto a0
	case 113:
		goto a1
	case 114:
		goto a2
	case 115:
		goto a3
	case 116:
		goto a4
	case 117:
		goto a5
	case 118:
		goto a6
	case 119:
		goto a7
	case 120:
		goto a8
	case 121:
		goto a9
	case 122:
		goto ba
	case 123:
		goto bb
	case 124:
		goto bc
	case 125:
		goto bd
	case 126:
		goto be
	case 127:
		goto bf
	case 128:
		goto bg
	case 129:
		goto bh
	case 130:
		goto bi
	case 131:
		goto bj
	case 132:
		goto bk
	case 133:
		goto bl
	case 135:
		goto bm
	}
b:
	return e
O:
	return ii
a:
	if c == 0 {
		ii = b
		goto O
	}
	ii = base.B2i32(b == 0)
	goto O
U:
	if l1 == 95 {
		b = aK
		c = d
		goto a
	}
	if 256 <= l1 {
		goto bn
	}
	b = base.B2i32(l1 == 183)
	c = d
	goto a
V:
	if l1 == 171 {
		e = i9
		goto b
	}
	return base.B2i32(l1 == 8249)
W:
	return base.B2i32(l1 == 1114109)
bo:
	if int32(1)<<(uint(iq)%32)&8195 == 0 {
		goto U
	}
	b = aK
	c = d
	goto a
bp:
	switch l1 - 1048573 {
	case 0, 3:
		e = aO
		goto b
	default:
		goto W
	}
bm:
	ju = 0
	if l4 == ju {
		jy = -1
		goto bq
	}
	hz = 127
	hA = ju
br:
	hB = base.I32_div_s(hz+hA, int32(2))
	V = hB * 20
	nk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	aP = Fn27948(m, l4, nk)
	a = m.M
	if aP != 0 {
		goto bs
	}
	h = 0
	if V+23295140 == h {
		W = h
		goto e
	}
	if uint32(l1) <= 65535 {
		goto bt
	}
	hK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[123])))
	if hK == 0 {
		W = h
		goto e
	}
	if hK <= 0 {
		W = h
		goto e
	}
	np = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[124])))
	hL = hK - 1
	hM = h
bu:
	hN = int32(uint32(hL+hM) >> 1)
	jw = np + hN<<3
	nq = *(*int32)(unsafe.Add(a, uint32(jw)))
	if uint32(l1) < uint32(nq) {
		goto bv
	}
	nr = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	if uint32(l1) <= uint32(nr) {
		goto bw
	}
	hO = hL
	hP = hN + 1
bx:
	if hP <= hO {
		hL = hO
		hM = hP
		goto bu
	}
by:
	W = 0
e:
	hQ = W
X:
	jx = hQ
bz:
	jy = jx
bq:
	e = jy
	goto b
bl:
	aO = 1
	if 1048572 < l1 {
		goto bp
	}
	if l1 == 57344 {
		e = aO
		goto b
	}
	if l1 == 63743 {
		e = aO
		goto b
	}
	if l1 == 983040 {
		e = aO
		goto b
	}
	goto W
bk:
	nd = 23295040
	U = 0
	if uint32(l1) <= 65535 {
		goto bA
	}
	hs = *(*int32)(unsafe.Add(a, _consts[125]))
	if hs == 0 {
		aG = U
		goto g
	}
	if hs <= 0 {
		aG = U
		goto g
	}
	nh = *(*int32)(unsafe.Add(a, _consts[126]))
	ht = hs - 1
	hu = U
bB:
	hv = int32(uint32(ht+hu) >> 1)
	jt = nh + hv<<3
	ni = *(*int32)(unsafe.Add(a, uint32(jt)))
	if uint32(l1) < uint32(ni) {
		goto bC
	}
	nj = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	if uint32(l1) <= uint32(nj) {
		goto bD
	}
	hw = ht
	hx = hv + 1
bE:
	if hx <= hw {
		ht = hw
		hu = hx
		goto bB
	}
bF:
	aG = 0
g:
	hy = aG
Y:
	return hy
bj:
	return base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1-127) < 33)
bi:
	m6 = 23284196
	T = 0
	if uint32(l1) <= 65535 {
		goto bG
	}
	hf = *(*int32)(unsafe.Add(a, _consts[127]))
	if hf == 0 {
		aF = T
		goto h
	}
	if hf <= 0 {
		aF = T
		goto h
	}
	na = *(*int32)(unsafe.Add(a, _consts[128]))
	hg = hf - 1
	hh = T
bH:
	hi = int32(uint32(hg+hh) >> 1)
	jr = na + hi<<3
	nb = *(*int32)(unsafe.Add(a, uint32(jr)))
	if uint32(l1) < uint32(nb) {
		goto bI
	}
	nc = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	if uint32(l1) <= uint32(nc) {
		goto bJ
	}
	hj = hg
	hk = hi + 1
bK:
	if hk <= hj {
		hg = hj
		hh = hk
		goto bH
	}
bL:
	aF = 0
h:
	hl = aF
Z:
	return hl
bh:
	mZ = 23294520
	S = 0
	if uint32(l1) <= 65535 {
		goto bM
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[129]))
	if g2 == 0 {
		aE = S
		goto i
	}
	if g2 <= 0 {
		aE = S
		goto i
	}
	m3 = *(*int32)(unsafe.Add(a, _consts[130]))
	g3 = g2 - 1
	g4 = S
bN:
	g5 = int32(uint32(g3+g4) >> 1)
	jp = m3 + g5<<3
	m4 = *(*int32)(unsafe.Add(a, uint32(jp)))
	if uint32(l1) < uint32(m4) {
		goto bO
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	if uint32(l1) <= uint32(m5) {
		goto bP
	}
	g6 = g3
	g7 = g5 + 1
bQ:
	if g7 <= g6 {
		g3 = g6
		g4 = g7
		goto bN
	}
bR:
	aE = 0
i:
	g8 = aE
aa:
	return g8
bg:
	mS = 23294404
	R = 0
	if uint32(l1) <= 65535 {
		goto bS
	}
	gP = *(*int32)(unsafe.Add(a, _consts[131]))
	if gP == 0 {
		aD = R
		goto j
	}
	if gP <= 0 {
		aD = R
		goto j
	}
	mW = *(*int32)(unsafe.Add(a, _consts[132]))
	gQ = gP - 1
	gR = R
bT:
	gS = int32(uint32(gQ+gR) >> 1)
	jn = mW + gS<<3
	mX = *(*int32)(unsafe.Add(a, uint32(jn)))
	if uint32(l1) < uint32(mX) {
		goto bU
	}
	mY = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	if uint32(l1) <= uint32(mY) {
		goto bV
	}
	gT = gQ
	gU = gS + 1
bW:
	if gU <= gT {
		gQ = gT
		gR = gU
		goto bT
	}
bX:
	aD = 0
j:
	gV = aD
ab:
	return gV
bf:
	mL = 23294336
	Q = 0
	if uint32(l1) <= 65535 {
		goto bY
	}
	gC = *(*int32)(unsafe.Add(a, _consts[133]))
	if gC == 0 {
		aC = Q
		goto k
	}
	if gC <= 0 {
		aC = Q
		goto k
	}
	mP = *(*int32)(unsafe.Add(a, _consts[134]))
	gD = gC - 1
	gE = Q
bZ:
	gF = int32(uint32(gD+gE) >> 1)
	jl = mP + gF<<3
	mQ = *(*int32)(unsafe.Add(a, uint32(jl)))
	if uint32(l1) < uint32(mQ) {
		goto b0
	}
	mR = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if uint32(l1) <= uint32(mR) {
		goto b1
	}
	gG = gD
	gH = gF + 1
b2:
	if gH <= gG {
		gD = gG
		gE = gH
		goto bZ
	}
b3:
	aC = 0
k:
	gI = aC
ac:
	return gI
be:
	mE = 23294048
	P = 0
	if uint32(l1) <= 65535 {
		goto b4
	}
	gp = *(*int32)(unsafe.Add(a, _consts[135]))
	if gp == 0 {
		aB = P
		goto l
	}
	if gp <= 0 {
		aB = P
		goto l
	}
	mI = *(*int32)(unsafe.Add(a, _consts[136]))
	gq = gp - 1
	gr = P
b5:
	gs = int32(uint32(gq+gr) >> 1)
	jj = mI + gs<<3
	mJ = *(*int32)(unsafe.Add(a, uint32(jj)))
	if uint32(l1) < uint32(mJ) {
		goto b6
	}
	mK = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	if uint32(l1) <= uint32(mK) {
		goto b7
	}
	gt = gq
	gu = gs + 1
b8:
	if gu <= gt {
		gq = gt
		gr = gu
		goto b5
	}
b9:
	aB = 0
l:
	gv = aB
ad:
	return gv
bd:
	mx = 23293328
	O = 0
	if uint32(l1) <= 65535 {
		goto ca
	}
	gb = *(*int32)(unsafe.Add(a, _consts[137]))
	if gb == 0 {
		aA = O
		goto m
	}
	if gb <= 0 {
		aA = O
		goto m
	}
	mB = *(*int32)(unsafe.Add(a, _consts[138]))
	gc = gb - 1
	gd = O
cb:
	ge = int32(uint32(gc+gd) >> 1)
	jh = mB + ge<<3
	mC = *(*int32)(unsafe.Add(a, uint32(jh)))
	if uint32(l1) < uint32(mC) {
		goto cc
	}
	mD = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	if uint32(l1) <= uint32(mD) {
		goto cd
	}
	gf = gc
	gg = ge + 1
ce:
	if gg <= gf {
		gc = gf
		gd = gg
		goto cb
	}
cf:
	aA = 0
m:
	gh = aA
ae:
	return gh
bc:
	return base.B2i32(l1 == 8233)
bb:
	return base.B2i32(l1 == 8232)
ba:
	i = 1
	if l1 <= 5759 {
		goto cg
	}
	if l1 == 5760 {
		g = i
		goto c
	}
	if l1 == 6158 {
		g = i
		goto c
	}
ch:
	if uint32(l1+-8192) < 11 {
		g = i
		goto c
	}
	if l1 == 8239 {
		g = i
		goto c
	}
	if l1 == 8287 {
		g = i
		goto c
	}
	g = base.B2i32(l1 == 12288)
c:
	return g
a9:
	mq = 23284144
	N = 0
	if uint32(l1) <= 65535 {
		goto ci
	}
	fY = *(*int32)(unsafe.Add(a, _consts[139]))
	if fY == 0 {
		az = N
		goto n
	}
	if fY <= 0 {
		az = N
		goto n
	}
	mu = *(*int32)(unsafe.Add(a, _consts[140]))
	fZ = fY - 1
	f0 = N
cj:
	f1 = int32(uint32(fZ+f0) >> 1)
	jf = mu + f1<<3
	mv = *(*int32)(unsafe.Add(a, uint32(jf)))
	if uint32(l1) < uint32(mv) {
		goto ck
	}
	mw = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	if uint32(l1) <= uint32(mw) {
		goto cl
	}
	f2 = fZ
	f3 = f1 + 1
cm:
	if f3 <= f2 {
		fZ = f2
		f0 = f3
		goto cj
	}
cn:
	az = 0
n:
	f4 = az
af:
	return f4
a8:
	mj = 23293004
	L = 0
	if uint32(l1) <= 65535 {
		goto co
	}
	fL = *(*int32)(unsafe.Add(a, _consts[141]))
	if fL == 0 {
		ay = L
		goto o
	}
	if fL <= 0 {
		ay = L
		goto o
	}
	mn = *(*int32)(unsafe.Add(a, _consts[142]))
	fM = fL - 1
	fN = L
cp:
	fO = int32(uint32(fM+fN) >> 1)
	jd = mn + fO<<3
	mo = *(*int32)(unsafe.Add(a, uint32(jd)))
	if uint32(l1) < uint32(mo) {
		goto cq
	}
	mp = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if uint32(l1) <= uint32(mp) {
		goto cr
	}
	fP = fM
	fQ = fO + 1
cs:
	if fQ <= fP {
		fM = fP
		fN = fQ
		goto cp
	}
ct:
	ay = 0
o:
	fR = ay
ag:
	return fR
a7:
	jb = 1
	switch l1 - 8217 {
	case 0, 4:
		e = jb
		goto b
	case 1, 2, 3:
		goto cu
	default:
	}
	if l1 == 187 {
		e = jb
		goto b
	}
cu:
	return base.B2i32(l1 == 8250)
a6:
	i9 = 1
	ja = l1 - 8216
	if 7 < uint32(ja) {
		goto V
	}
	if int32(1)<<(uint(ja)%32)&153 == 0 {
		goto V
	}
	e = i9
	goto b
a5:
	mc = 23292724
	K = 0
	if uint32(l1) <= 65535 {
		goto cv
	}
	fy = *(*int32)(unsafe.Add(a, _consts[143]))
	if fy == 0 {
		ax = K
		goto p
	}
	if fy <= 0 {
		ax = K
		goto p
	}
	mg = *(*int32)(unsafe.Add(a, _consts[144]))
	fz = fy - 1
	fA = K
cw:
	fB = int32(uint32(fz+fA) >> 1)
	i8 = mg + fB<<3
	mh = *(*int32)(unsafe.Add(a, uint32(i8)))
	if uint32(l1) < uint32(mh) {
		goto cx
	}
	mi = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	if uint32(l1) <= uint32(mi) {
		goto cy
	}
	fC = fz
	fD = fB + 1
cz:
	if fD <= fC {
		fz = fC
		fA = fD
		goto cw
	}
cA:
	ax = 0
p:
	fE = ax
ah:
	return fE
a4:
	l5 = 23292444
	J = 0
	if uint32(l1) <= 65535 {
		goto cB
	}
	fl = *(*int32)(unsafe.Add(a, _consts[145]))
	if fl == 0 {
		aw = J
		goto q
	}
	if fl <= 0 {
		aw = J
		goto q
	}
	l9 = *(*int32)(unsafe.Add(a, _consts[146]))
	fm = fl - 1
	fn = J
cC:
	fo = int32(uint32(fm+fn) >> 1)
	i6 = l9 + fo<<3
	ma = *(*int32)(unsafe.Add(a, uint32(i6)))
	if uint32(l1) < uint32(ma) {
		goto cD
	}
	mb = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	if uint32(l1) <= uint32(mb) {
		goto cE
	}
	fp = fm
	fq = fo + 1
cF:
	if fq <= fp {
		fm = fp
		fn = fq
		goto cC
	}
cG:
	aw = 0
q:
	fr = aw
ai:
	return fr
a3:
	lT = 23292384
	I = 0
	if uint32(l1) <= 65535 {
		goto cH
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[147]))
	if e8 == 0 {
		av = I
		goto r
	}
	if e8 <= 0 {
		av = I
		goto r
	}
	lX = *(*int32)(unsafe.Add(a, _consts[148]))
	e9 = e8 - 1
	fa = I
cI:
	fb = int32(uint32(e9+fa) >> 1)
	i4 = lX + fb<<3
	lY = *(*int32)(unsafe.Add(a, uint32(i4)))
	if uint32(l1) < uint32(lY) {
		goto cJ
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	if uint32(l1) <= uint32(lZ) {
		goto cK
	}
	fc = e9
	fd = fb + 1
cL:
	if fd <= fc {
		e9 = fc
		fa = fd
		goto cI
	}
cM:
	av = 0
r:
	fe = av
aj:
	return fe
a2:
	i0 = l1 - 8255
	if int32(1)<<(uint(i0)%32)&2097155 != 0 {
		goto cN
	}
	i1 = 0
cO:
	if i1 != 0 {
		goto d
	}
	if l1 == 95 {
		goto d
	}
	if l1 == 12539 {
		goto d
	}
	if uint32(l1-65075) < 2 {
		goto d
	}
	if uint32(l1-65101) < 3 {
		goto d
	}
	if l1 == 65343 {
		goto d
	}
	i2 = base.B2i32(l1 == 65381)
cP:
	return i2
a1:
	lM = 23283776
	H = 0
	if uint32(l1) <= 65535 {
		goto cQ
	}
	eV = *(*int32)(unsafe.Add(a, _consts[149]))
	if eV == 0 {
		au = H
		goto s
	}
	if eV <= 0 {
		au = H
		goto s
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[150]))
	eW = eV - 1
	eX = H
cR:
	eY = int32(uint32(eW+eX) >> 1)
	iZ = lQ + eY<<3
	lR = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if uint32(l1) < uint32(lR) {
		goto cS
	}
	lS = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if uint32(l1) <= uint32(lS) {
		goto cT
	}
	eZ = eW
	e0 = eY + 1
cU:
	if e0 <= eZ {
		eW = eZ
		eX = e0
		goto cR
	}
cV:
	au = 0
s:
	e1 = au
ak:
	return e1
a0:
	lF = 23292264
	G = 0
	if uint32(l1) <= 65535 {
		goto cW
	}
	eI = *(*int32)(unsafe.Add(a, _consts[151]))
	if eI == 0 {
		at = G
		goto t
	}
	if eI <= 0 {
		at = G
		goto t
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[152]))
	eJ = eI - 1
	eK = G
cX:
	eL = int32(uint32(eJ+eK) >> 1)
	iX = lJ + eL<<3
	lK = *(*int32)(unsafe.Add(a, uint32(iX)))
	if uint32(l1) < uint32(lK) {
		goto cY
	}
	lL = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	if uint32(l1) <= uint32(lL) {
		goto cZ
	}
	eM = eJ
	eN = eL + 1
c0:
	if eN <= eM {
		eJ = eM
		eK = eN
		goto cX
	}
c1:
	at = 0
t:
	eO = at
al:
	return eO
aZ:
	as = 1
	if uint32(l1-5870) < 3 {
		F = as
		goto f
	}
	if uint32(l1-12344) < 3 {
		F = as
		goto f
	}
	if uint32(l1-12321) < 9 {
		F = as
		goto f
	}
	if l1 == 12295 {
		F = as
		goto f
	}
	if uint32(l1-8544) < 36 {
		F = as
		goto f
	}
	F = base.B2i32(l1 == 66378)
f:
	return F
aY:
	ly = 23283636
	E = 0
	if uint32(l1) <= 65535 {
		goto c2
	}
	ev = *(*int32)(unsafe.Add(a, _consts[153]))
	if ev == 0 {
		ar = E
		goto u
	}
	if ev <= 0 {
		ar = E
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, _consts[154]))
	ew = ev - 1
	ex = E
c3:
	ey = int32(uint32(ew+ex) >> 1)
	iV = lC + ey<<3
	lD = *(*int32)(unsafe.Add(a, uint32(iV)))
	if uint32(l1) < uint32(lD) {
		goto c4
	}
	lE = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	if uint32(l1) <= uint32(lE) {
		goto c5
	}
	ez = ew
	eA = ey + 1
c6:
	if eA <= ez {
		ew = ez
		ex = eA
		goto c3
	}
c7:
	ar = 0
u:
	eB = ar
am:
	return eB
aX:
	lr = 23292032
	D = 0
	if uint32(l1) <= 65535 {
		goto c8
	}
	ei = *(*int32)(unsafe.Add(a, _consts[155]))
	if ei == 0 {
		aq = D
		goto v
	}
	if ei <= 0 {
		aq = D
		goto v
	}
	lv = *(*int32)(unsafe.Add(a, _consts[156]))
	ej = ei - 1
	ek = D
c9:
	el = int32(uint32(ej+ek) >> 1)
	iT = lv + el<<3
	lw = *(*int32)(unsafe.Add(a, uint32(iT)))
	if uint32(l1) < uint32(lw) {
		goto da
	}
	lx = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	if uint32(l1) <= uint32(lx) {
		goto db
	}
	em = ej
	en = el + 1
dc:
	if en <= em {
		ej = em
		ek = en
		goto c9
	}
dd:
	aq = 0
v:
	eo = aq
an:
	return eo
aW:
	eb = 1
	if uint32(l1-1160) < 2 {
		e = eb
		goto b
	}
	if l1 == 1758 {
		e = eb
		goto b
	}
	if uint32(l1-8413) < 4 {
		e = eb
		goto b
	}
	return base.B2i32(uint32(l1-8418) < 3)
aV:
	lk = 23291768
	C = 0
	if uint32(l1) <= 65535 {
		goto de
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[157]))
	if d4 == 0 {
		ap = C
		goto w
	}
	if d4 <= 0 {
		ap = C
		goto w
	}
	lo = *(*int32)(unsafe.Add(a, _consts[158]))
	d5 = d4 - 1
	d6 = C
df:
	d7 = int32(uint32(d5+d6) >> 1)
	iR = lo + d7<<3
	lp = *(*int32)(unsafe.Add(a, uint32(iR)))
	if uint32(l1) < uint32(lp) {
		goto dg
	}
	lq = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	if uint32(l1) <= uint32(lq) {
		goto dh
	}
	d8 = d5
	d9 = d7 + 1
di:
	if d9 <= d8 {
		d5 = d8
		d6 = d9
		goto df
	}
dj:
	ap = 0
w:
	ea = ap
ao:
	return ea
aU:
	ld = 23291280
	B = 0
	if uint32(l1) <= 65535 {
		goto dk
	}
	dR = *(*int32)(unsafe.Add(a, _consts[159]))
	if dR == 0 {
		ao = B
		goto x
	}
	if dR <= 0 {
		ao = B
		goto x
	}
	lh = *(*int32)(unsafe.Add(a, _consts[160]))
	dS = dR - 1
	dT = B
dl:
	dU = int32(uint32(dS+dT) >> 1)
	iP = lh + dU<<3
	li = *(*int32)(unsafe.Add(a, uint32(iP)))
	if uint32(l1) < uint32(li) {
		goto dm
	}
	lj = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	if uint32(l1) <= uint32(lj) {
		goto dn
	}
	dV = dS
	dW = dU + 1
do:
	if dW <= dV {
		dS = dV
		dT = dW
		goto dl
	}
dp:
	ao = 0
x:
	dX = ao
ap:
	return dX
aT:
	k6 = 23290752
	A = 0
	if uint32(l1) <= 65535 {
		goto dq
	}
	dE = *(*int32)(unsafe.Add(a, _consts[161]))
	if dE == 0 {
		an = A
		goto y
	}
	if dE <= 0 {
		an = A
		goto y
	}
	la = *(*int32)(unsafe.Add(a, _consts[162]))
	dF = dE - 1
	dG = A
dr:
	dH = int32(uint32(dF+dG) >> 1)
	iN = la + dH<<3
	lb = *(*int32)(unsafe.Add(a, uint32(iN)))
	if uint32(l1) < uint32(lb) {
		goto ds
	}
	lc = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	if uint32(l1) <= uint32(lc) {
		goto dt
	}
	dI = dF
	dJ = dH + 1
du:
	if dJ <= dI {
		dF = dI
		dG = dJ
		goto dr
	}
dv:
	an = 0
y:
	dK = an
aq:
	return dK
aS:
	kZ = 23289728
	z = 0
	if uint32(l1) <= 65535 {
		goto dw
	}
	dr = *(*int32)(unsafe.Add(a, _consts[163]))
	if dr == 0 {
		am = z
		goto z
	}
	if dr <= 0 {
		am = z
		goto z
	}
	k3 = *(*int32)(unsafe.Add(a, _consts[164]))
	ds = dr - 1
	dt = z
dx:
	du = int32(uint32(ds+dt) >> 1)
	iL = k3 + du<<3
	k4 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if uint32(l1) < uint32(k4) {
		goto dy
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	if uint32(l1) <= uint32(k5) {
		goto dz
	}
	dv = ds
	dw = du + 1
dA:
	if dw <= dv {
		ds = dv
		dt = dw
		goto dx
	}
dB:
	am = 0
z:
	dx = am
ar:
	return dx
aR:
	kS = 23289624
	y = 0
	if uint32(l1) <= 65535 {
		goto dC
	}
	de = *(*int32)(unsafe.Add(a, _consts[165]))
	if de == 0 {
		al = y
		goto A
	}
	if de <= 0 {
		al = y
		goto A
	}
	kW = *(*int32)(unsafe.Add(a, _consts[166]))
	df = de - 1
	dg = y
dD:
	dh = int32(uint32(df+dg) >> 1)
	iJ = kW + dh<<3
	kX = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if uint32(l1) < uint32(kX) {
		goto dE
	}
	kY = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	if uint32(l1) <= uint32(kY) {
		goto dF
	}
	di = df
	dj = dh + 1
dG:
	if dj <= di {
		df = di
		dg = dj
		goto dD
	}
dH:
	al = 0
A:
	dk = al
as:
	return dk
aQ:
	kL = 23289568
	x = 0
	if uint32(l1) <= 65535 {
		goto dI
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[167]))
	if c1 == 0 {
		ak = x
		goto B
	}
	if c1 <= 0 {
		ak = x
		goto B
	}
	kP = *(*int32)(unsafe.Add(a, _consts[168]))
	c2 = c1 - 1
	c3 = x
dJ:
	c4 = int32(uint32(c2+c3) >> 1)
	iH = kP + c4<<3
	kQ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if uint32(l1) < uint32(kQ) {
		goto dK
	}
	kR = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if uint32(l1) <= uint32(kR) {
		goto dL
	}
	c5 = c2
	c6 = c4 + 1
dM:
	if c6 <= c5 {
		c2 = c5
		c3 = c6
		goto dJ
	}
dN:
	ak = 0
B:
	c7 = ak
at:
	return c7
aP:
	kE = 23287736
	w = 0
	if uint32(l1) <= 65535 {
		goto dO
	}
	cO = *(*int32)(unsafe.Add(a, _consts[169]))
	if cO == 0 {
		aj = w
		goto C
	}
	if cO <= 0 {
		aj = w
		goto C
	}
	kI = *(*int32)(unsafe.Add(a, _consts[170]))
	cP = cO - 1
	cQ = w
dP:
	cR = int32(uint32(cP+cQ) >> 1)
	iF = kI + cR<<3
	kJ = *(*int32)(unsafe.Add(a, uint32(iF)))
	if uint32(l1) < uint32(kJ) {
		goto dQ
	}
	kK = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	if uint32(l1) <= uint32(kK) {
		goto dR
	}
	cS = cP
	cT = cR + 1
dS:
	if cT <= cS {
		cP = cS
		cQ = cT
		goto dP
	}
dT:
	aj = 0
C:
	cU = aj
au:
	return cU
aO:
	kx = 23285904
	v = 0
	if uint32(l1) <= 65535 {
		goto dU
	}
	cB = *(*int32)(unsafe.Add(a, _consts[171]))
	if cB == 0 {
		ai = v
		goto D
	}
	if cB <= 0 {
		ai = v
		goto D
	}
	kB = *(*int32)(unsafe.Add(a, _consts[172]))
	cC = cB - 1
	cD = v
dV:
	cE = int32(uint32(cC+cD) >> 1)
	iD = kB + cE<<3
	kC = *(*int32)(unsafe.Add(a, uint32(iD)))
	if uint32(l1) < uint32(kC) {
		goto dW
	}
	kD = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	if uint32(l1) <= uint32(kD) {
		goto dX
	}
	cF = cC
	cG = cE + 1
dY:
	if cG <= cF {
		cC = cF
		cD = cG
		goto dV
	}
dZ:
	ai = 0
D:
	cH = ai
av:
	return cH
aN:
	kq = 23284360
	u = 0
	if uint32(l1) <= 65535 {
		goto d0
	}
	co = *(*int32)(unsafe.Add(a, _consts[173]))
	if co == 0 {
		ah = u
		goto E
	}
	if co <= 0 {
		ah = u
		goto E
	}
	ku = *(*int32)(unsafe.Add(a, _consts[174]))
	cp = co - 1
	cq = u
d1:
	cr = int32(uint32(cp+cq) >> 1)
	iB = ku + cr<<3
	kv = *(*int32)(unsafe.Add(a, uint32(iB)))
	if uint32(l1) < uint32(kv) {
		goto d2
	}
	kw = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if uint32(l1) <= uint32(kw) {
		goto d3
	}
	cs = cp
	ct = cr + 1
d4:
	if ct <= cs {
		cp = cs
		cq = ct
		goto d1
	}
d5:
	ah = 0
E:
	cu = ah
aw:
	return cu
T:
	j5 = 23283776
	r = 0
	if uint32(l1) <= 65535 {
		goto d6
	}
	bN = *(*int32)(unsafe.Add(a, _consts[149]))
	if bN == 0 {
		ae = r
		goto F
	}
	if bN <= 0 {
		ae = r
		goto F
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[150]))
	bO = bN - 1
	bP = r
d7:
	bQ = int32(uint32(bO+bP) >> 1)
	iv = j9 + bQ<<3
	ka = *(*int32)(unsafe.Add(a, uint32(iv)))
	if uint32(l1) < uint32(ka) {
		goto d8
	}
	kb = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if uint32(l1) <= uint32(kb) {
		goto d9
	}
	bR = bO
	bS = bQ + 1
ea:
	if bS <= bR {
		bO = bR
		bP = bS
		goto d7
	}
eb:
	ae = 0
F:
	aM = ae
ax:
	if aM != 0 {
		b = aM
		c = aL
		goto a
	}
	kc = 23284144
	s = 0
	if uint32(l1) <= 65535 {
		goto ec
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[139]))
	if bZ == 0 {
		af = s
		goto G
	}
	if bZ <= 0 {
		af = s
		goto G
	}
	kg = *(*int32)(unsafe.Add(a, _consts[140]))
	b0 = bZ - 1
	b1 = s
ed:
	b2 = int32(uint32(b0+b1) >> 1)
	ix = kg + b2<<3
	kh = *(*int32)(unsafe.Add(a, uint32(ix)))
	if uint32(l1) < uint32(kh) {
		goto ee
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	if uint32(l1) <= uint32(ki) {
		goto ef
	}
	b3 = b0
	b4 = b2 + 1
eg:
	if b4 <= b3 {
		b0 = b3
		b1 = b4
		goto ed
	}
eh:
	af = 0
G:
	aN = af
ay:
	if aN != 0 {
		b = aN
		c = aL
		goto a
	}
	kj = 23284196
	t = 0
	if uint32(l1) <= 65535 {
		goto ei
	}
	cb = *(*int32)(unsafe.Add(a, _consts[127]))
	if cb == 0 {
		ag = t
		goto H
	}
	if cb <= 0 {
		ag = t
		goto H
	}
	kn = *(*int32)(unsafe.Add(a, _consts[128]))
	cc = cb - 1
	cd = t
ej:
	ce = int32(uint32(cc+cd) >> 1)
	iz = kn + ce<<3
	ko = *(*int32)(unsafe.Add(a, uint32(iz)))
	if uint32(l1) < uint32(ko) {
		goto ek
	}
	kp = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if uint32(l1) <= uint32(kp) {
		goto el
	}
	cf = cc
	cg = ce + 1
em:
	if cg <= cf {
		cc = cf
		cd = cg
		goto ej
	}
en:
	ag = 0
H:
	ch = ag
az:
	b = ch
	c = aL
	goto a
aM:
	aL = 1
	goto T
S:
	jY = 23283636
	q = 0
	if uint32(l1) <= 65535 {
		goto eo
	}
	bA = *(*int32)(unsafe.Add(a, _consts[153]))
	if bA == 0 {
		ad = q
		goto I
	}
	if bA <= 0 {
		ad = q
		goto I
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[154]))
	bB = bA - 1
	bC = q
ep:
	bD = int32(uint32(bB+bC) >> 1)
	it = j2 + bD<<3
	j3 = *(*int32)(unsafe.Add(a, uint32(it)))
	if uint32(l1) < uint32(j3) {
		goto eq
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(it)+4))
	if uint32(l1) <= uint32(j4) {
		goto er
	}
	bE = bB
	bF = bD + 1
es:
	if bF <= bE {
		bB = bE
		bC = bF
		goto ep
	}
et:
	ad = 0
I:
	bG = ad
aA:
	b = bG
	c = ir
	goto a
aL:
	ir = 1
	goto S
R:
	if l1 <= 255 {
		goto eu
	}
	n = 1
	jK = 23246836
	o = 0
	if uint32(l1) <= 65535 {
		goto ev
	}
	ba = *(*int32)(unsafe.Add(a, _consts[175]))
	if ba == 0 {
		ab = o
		goto J
	}
	if ba <= 0 {
		ab = o
		goto J
	}
	jO = *(*int32)(unsafe.Add(a, _consts[176]))
	bb = ba - 1
	bc = o
ew:
	bd = int32(uint32(bb+bc) >> 1)
	in = jO + bd<<3
	jP = *(*int32)(unsafe.Add(a, uint32(in)))
	if uint32(l1) < uint32(jP) {
		goto ex
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if uint32(l1) <= uint32(jQ) {
		goto ey
	}
	be = bb
	bf = bd + 1
ez:
	if bf <= be {
		bb = be
		bc = bf
		goto ew
	}
eA:
	ab = 0
J:
	bg = ab
aB:
	if bg != 0 {
		b = n
		c = d
		goto a
	}
	if l1 == 12295 {
		b = n
		c = d
		goto a
	}
	if uint32(l1-19968) < 20902 {
		b = n
		c = d
		goto a
	}
	if uint32(l1-12321) < 9 {
		b = n
		c = d
		goto a
	}
	jR = 23247320
	p = 0
	if uint32(l1) <= 65535 {
		goto eB
	}
	bn = *(*int32)(unsafe.Add(a, _consts[177]))
	if bn == 0 {
		ac = p
		goto K
	}
	if bn <= 0 {
		ac = p
		goto K
	}
	jV = *(*int32)(unsafe.Add(a, _consts[178]))
	bo = bn - 1
	bp = p
eC:
	bq = int32(uint32(bo+bp) >> 1)
	ip = jV + bq<<3
	jW = *(*int32)(unsafe.Add(a, uint32(ip)))
	if uint32(l1) < uint32(jW) {
		goto eD
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if uint32(l1) <= uint32(jX) {
		goto eE
	}
	br = bo
	bs = bq + 1
eF:
	if bs <= br {
		bo = br
		bp = bs
		goto eC
	}
eG:
	ac = 0
K:
	bt = ac
aC:
	if bt != 0 {
		b = n
		c = d
		goto a
	}
	aK = n
eH:
	iq = l1 - 45
	if uint32(iq) <= 13 {
		goto bo
	}
	goto U
aK:
	d = 1
	goto R
Q:
	if l1 <= 255 {
		goto eI
	}
	aJ = 1
	jD = 23246836
	k = 0
	if uint32(l1) <= 65535 {
		goto eJ
	}
	aX = *(*int32)(unsafe.Add(a, _consts[175]))
	if aX == 0 {
		aa = k
		goto L
	}
	if aX <= 0 {
		aa = k
		goto L
	}
	jH = *(*int32)(unsafe.Add(a, _consts[176]))
	aY = aX - 1
	aZ = k
eK:
	a0 = int32(uint32(aY+aZ) >> 1)
	il = jH + a0<<3
	jI = *(*int32)(unsafe.Add(a, uint32(il)))
	if uint32(l1) < uint32(jI) {
		goto eL
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(il)+4))
	if uint32(l1) <= uint32(jJ) {
		goto eM
	}
	a1 = aY
	a2 = a0 + 1
eN:
	if a2 <= a1 {
		aY = a1
		aZ = a2
		goto eK
	}
eO:
	aa = 0
L:
	a3 = aa
aD:
	if a3 != 0 {
		b = aJ
		c = f
		goto a
	}
	if l1 == 12295 {
		b = aJ
		c = f
		goto a
	}
	if uint32(l1-19968) < 20902 {
		b = aJ
		c = f
		goto a
	}
	if uint32(l1-12321) < 9 {
		b = aJ
		c = f
		goto a
	}
eP:
	b = base.B2i32(l1 == 58)
	c = f
	goto a
aJ:
	f = 1
	goto Q
P:
	if uint32(l1) <= 13 {
		goto eQ
	}
eR:
	b = base.B2i32(l1 == 32)
	c = aQ
	goto a
aI:
	aQ = 1
	goto P
aG:
	return base.B2i32(l1 <= l3) & base.B2i32(l2 <= l1)
aH:
	return base.B2i32(l1 != 10) & base.B2i32(l1 != 13)
eQ:
	ij = 1
	if ij<<(uint(l1)%32)&9728 != 0 {
		b = ij
		c = aQ
		goto a
	}
	goto eR
eI:
	Z = 1
	if uint32(l1-192) < 23 {
		b = Z
		c = f
		goto a
	}
	if uint32(l1&-33-65) < 26 {
		b = Z
		c = f
		goto a
	}
	if l1 == 95 {
		b = Z
		c = f
		goto a
	}
	if 247 < l1 {
		b = Z
		c = f
		goto a
	}
	if 31 <= uint32(l1-216) {
		goto eP
	}
	b = Z
	c = f
	goto a
eJ:
	aR = *(*int32)(unsafe.Add(a, _consts[179]))
	if aR == 0 {
		aa = k
		goto L
	}
	if aR <= 0 {
		aa = k
		goto L
	}
	jE = *(*int32)(unsafe.Add(a, _consts[180]))
	aS = aR - 1
	aT = k
eS:
	aU = int32(uint32(aS+aT) >> 1)
	ik = jE + aU<<2
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(ik))))
	if l1 < jF {
		goto eT
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(ik)+2)))
	if uint32(l1&65535) <= uint32(jG) {
		goto eU
	}
	aV = aS
	aW = aU + 1
eV:
	if aW <= aV {
		aS = aV
		aT = aW
		goto eS
	}
	goto eO
eT:
	aV = aU - 1
	aW = aT
	goto eV
eU:
	a3 = 1
	goto aD
eL:
	a1 = a0 - 1
	a2 = aZ
	goto eN
eM:
	a3 = 1
	goto aD
eu:
	l = 1
	if uint32(l1-192) < 23 {
		b = l
		c = d
		goto a
	}
	if uint32(l1&-33-65) < 26 {
		b = l
		c = d
		goto a
	}
	if uint32(l1-48) < 10 {
		b = l
		c = d
		goto a
	}
	if 247 < l1 {
		b = l
		c = d
		goto a
	}
	if 31 <= uint32(l1-216) {
		aK = l
		goto eH
	}
	b = l
	c = d
	goto a
ev:
	a4 = *(*int32)(unsafe.Add(a, _consts[179]))
	if a4 == 0 {
		ab = o
		goto J
	}
	if a4 <= 0 {
		ab = o
		goto J
	}
	jL = *(*int32)(unsafe.Add(a, _consts[180]))
	a5 = a4 - 1
	a6 = o
eW:
	a7 = int32(uint32(a5+a6) >> 1)
	im = jL + a7<<2
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(im))))
	if l1 < jM {
		goto eX
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(im)+2)))
	if uint32(l1&65535) <= uint32(jN) {
		goto eY
	}
	a8 = a5
	a9 = a7 + 1
eZ:
	if a9 <= a8 {
		a5 = a8
		a6 = a9
		goto eW
	}
	goto eA
eX:
	a8 = a7 - 1
	a9 = a6
	goto eZ
eY:
	bg = 1
	goto aB
ex:
	be = bd - 1
	bf = bc
	goto ez
ey:
	bg = 1
	goto aB
eB:
	bh = *(*int32)(unsafe.Add(a, _consts[181]))
	if bh == 0 {
		ac = p
		goto K
	}
	if bh <= 0 {
		ac = p
		goto K
	}
	jS = *(*int32)(unsafe.Add(a, _consts[182]))
	bi = bh - 1
	bj = p
e0:
	bk = int32(uint32(bi+bj) >> 1)
	io = jS + bk<<2
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	if l1 < jT {
		goto e1
	}
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(io)+2)))
	if uint32(l1&65535) <= uint32(jU) {
		goto e2
	}
	bl = bi
	bm = bk + 1
e3:
	if bm <= bl {
		bi = bl
		bj = bm
		goto e0
	}
	goto eG
e1:
	bl = bk - 1
	bm = bj
	goto e3
e2:
	bt = 1
	goto aC
eD:
	br = bq - 1
	bs = bp
	goto eF
eE:
	bt = 1
	goto aC
eo:
	bu = *(*int32)(unsafe.Add(a, _consts[183]))
	if bu == 0 {
		ad = q
		goto I
	}
	if bu <= 0 {
		ad = q
		goto I
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[184]))
	bv = bu - 1
	bw = q
e4:
	bx = int32(uint32(bv+bw) >> 1)
	is = jZ + bx<<2
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(is))))
	if l1 < j0 {
		goto e5
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(is)+2)))
	if uint32(l1&65535) <= uint32(j1) {
		goto e6
	}
	by = bv
	bz = bx + 1
e7:
	if bz <= by {
		bv = by
		bw = bz
		goto e4
	}
	goto et
e5:
	by = bx - 1
	bz = bw
	goto e7
e6:
	bG = 1
	goto aA
eq:
	bE = bD - 1
	bF = bC
	goto es
er:
	bG = 1
	goto aA
d6:
	bH = *(*int32)(unsafe.Add(a, _consts[185]))
	if bH == 0 {
		ae = r
		goto F
	}
	if bH <= 0 {
		ae = r
		goto F
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[186]))
	bI = bH - 1
	bJ = r
e8:
	bK = int32(uint32(bI+bJ) >> 1)
	iu = j6 + bK<<2
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(iu))))
	if l1 < j7 {
		goto e9
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(iu)+2)))
	if uint32(l1&65535) <= uint32(j8) {
		goto fa
	}
	bL = bI
	bM = bK + 1
fb:
	if bM <= bL {
		bI = bL
		bJ = bM
		goto e8
	}
	goto eb
e9:
	bL = bK - 1
	bM = bJ
	goto fb
fa:
	aM = 1
	goto ax
d8:
	bR = bQ - 1
	bS = bP
	goto ea
d9:
	aM = 1
	goto ax
ec:
	bT = *(*int32)(unsafe.Add(a, _consts[187]))
	if bT == 0 {
		af = s
		goto G
	}
	if bT <= 0 {
		af = s
		goto G
	}
	kd = *(*int32)(unsafe.Add(a, _consts[188]))
	bU = bT - 1
	bV = s
fc:
	bW = int32(uint32(bU+bV) >> 1)
	iw = kd + bW<<2
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(iw))))
	if l1 < ke {
		goto fd
	}
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(iw)+2)))
	if uint32(l1&65535) <= uint32(kf) {
		goto fe
	}
	bX = bU
	bY = bW + 1
ff:
	if bY <= bX {
		bU = bX
		bV = bY
		goto fc
	}
	goto eh
fd:
	bX = bW - 1
	bY = bV
	goto ff
fe:
	aN = 1
	goto ay
ee:
	b3 = b2 - 1
	b4 = b1
	goto eg
ef:
	aN = 1
	goto ay
ei:
	b5 = *(*int32)(unsafe.Add(a, _consts[189]))
	if b5 == 0 {
		ag = t
		goto H
	}
	if b5 <= 0 {
		ag = t
		goto H
	}
	kk = *(*int32)(unsafe.Add(a, _consts[190]))
	b6 = b5 - 1
	b7 = t
fg:
	b8 = int32(uint32(b6+b7) >> 1)
	iy = kk + b8<<2
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(iy))))
	if l1 < kl {
		goto fh
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(iy)+2)))
	if uint32(l1&65535) <= uint32(km) {
		goto fi
	}
	b9 = b6
	ca = b8 + 1
fj:
	if ca <= b9 {
		b6 = b9
		b7 = ca
		goto fg
	}
	goto en
fh:
	b9 = b8 - 1
	ca = b7
	goto fj
fi:
	ch = 1
	goto az
ek:
	cf = ce - 1
	cg = cd
	goto em
el:
	ch = 1
	goto az
d0:
	ci = *(*int32)(unsafe.Add(a, _consts[191]))
	if ci == 0 {
		ah = u
		goto E
	}
	if ci <= 0 {
		ah = u
		goto E
	}
	kr = *(*int32)(unsafe.Add(a, _consts[192]))
	cj = ci - 1
	ck = u
fk:
	cl = int32(uint32(cj+ck) >> 1)
	iA = kr + cl<<2
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(iA))))
	if l1 < ks {
		goto fl
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(iA)+2)))
	if uint32(l1&65535) <= uint32(kt) {
		goto fm
	}
	cm = cj
	cn = cl + 1
fn:
	if cn <= cm {
		cj = cm
		ck = cn
		goto fk
	}
	goto d5
fl:
	cm = cl - 1
	cn = ck
	goto fn
fm:
	cu = 1
	goto aw
d2:
	cs = cr - 1
	ct = cq
	goto d4
d3:
	cu = 1
	goto aw
dU:
	cv = *(*int32)(unsafe.Add(a, _consts[193]))
	if cv == 0 {
		ai = v
		goto D
	}
	if cv <= 0 {
		ai = v
		goto D
	}
	ky = *(*int32)(unsafe.Add(a, _consts[194]))
	cw = cv - 1
	cx = v
fo:
	cy = int32(uint32(cw+cx) >> 1)
	iC = ky + cy<<2
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(iC))))
	if l1 < kz {
		goto fp
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(iC)+2)))
	if uint32(l1&65535) <= uint32(kA) {
		goto fq
	}
	cz = cw
	cA = cy + 1
fr:
	if cA <= cz {
		cw = cz
		cx = cA
		goto fo
	}
	goto dZ
fp:
	cz = cy - 1
	cA = cx
	goto fr
fq:
	cH = 1
	goto av
dW:
	cF = cE - 1
	cG = cD
	goto dY
dX:
	cH = 1
	goto av
dO:
	cI = *(*int32)(unsafe.Add(a, _consts[195]))
	if cI == 0 {
		aj = w
		goto C
	}
	if cI <= 0 {
		aj = w
		goto C
	}
	kF = *(*int32)(unsafe.Add(a, _consts[196]))
	cJ = cI - 1
	cK = w
fs:
	cL = int32(uint32(cJ+cK) >> 1)
	iE = kF + cL<<2
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(iE))))
	if l1 < kG {
		goto ft
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(iE)+2)))
	if uint32(l1&65535) <= uint32(kH) {
		goto fu
	}
	cM = cJ
	cN = cL + 1
fv:
	if cN <= cM {
		cJ = cM
		cK = cN
		goto fs
	}
	goto dT
ft:
	cM = cL - 1
	cN = cK
	goto fv
fu:
	cU = 1
	goto au
dQ:
	cS = cR - 1
	cT = cQ
	goto dS
dR:
	cU = 1
	goto au
dI:
	cV = *(*int32)(unsafe.Add(a, _consts[197]))
	if cV == 0 {
		ak = x
		goto B
	}
	if cV <= 0 {
		ak = x
		goto B
	}
	kM = *(*int32)(unsafe.Add(a, _consts[198]))
	cW = cV - 1
	cX = x
fw:
	cY = int32(uint32(cW+cX) >> 1)
	iG = kM + cY<<2
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(iG))))
	if l1 < kN {
		goto fx
	}
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(iG)+2)))
	if uint32(l1&65535) <= uint32(kO) {
		goto fy
	}
	cZ = cW
	c0 = cY + 1
fz:
	if c0 <= cZ {
		cW = cZ
		cX = c0
		goto fw
	}
	goto dN
fx:
	cZ = cY - 1
	c0 = cX
	goto fz
fy:
	c7 = 1
	goto at
dK:
	c5 = c4 - 1
	c6 = c3
	goto dM
dL:
	c7 = 1
	goto at
dC:
	c8 = *(*int32)(unsafe.Add(a, _consts[199]))
	if c8 == 0 {
		al = y
		goto A
	}
	if c8 <= 0 {
		al = y
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, _consts[200]))
	c9 = c8 - 1
	da = y
fA:
	db = int32(uint32(c9+da) >> 1)
	iI = kT + db<<2
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	if l1 < kU {
		goto fB
	}
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(iI)+2)))
	if uint32(l1&65535) <= uint32(kV) {
		goto fC
	}
	dc = c9
	dd = db + 1
fD:
	if dd <= dc {
		c9 = dc
		da = dd
		goto fA
	}
	goto dH
fB:
	dc = db - 1
	dd = da
	goto fD
fC:
	dk = 1
	goto as
dE:
	di = dh - 1
	dj = dg
	goto dG
dF:
	dk = 1
	goto as
dw:
	dl = *(*int32)(unsafe.Add(a, _consts[201]))
	if dl == 0 {
		am = z
		goto z
	}
	if dl <= 0 {
		am = z
		goto z
	}
	k0 = *(*int32)(unsafe.Add(a, _consts[202]))
	dm = dl - 1
	dn = z
fE:
	do = int32(uint32(dm+dn) >> 1)
	iK = k0 + do<<2
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(iK))))
	if l1 < k1 {
		goto fF
	}
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(iK)+2)))
	if uint32(l1&65535) <= uint32(k2) {
		goto fG
	}
	dp = dm
	dq = do + 1
fH:
	if dq <= dp {
		dm = dp
		dn = dq
		goto fE
	}
	goto dB
fF:
	dp = do - 1
	dq = dn
	goto fH
fG:
	dx = 1
	goto ar
dy:
	dv = du - 1
	dw = dt
	goto dA
dz:
	dx = 1
	goto ar
dq:
	dy = *(*int32)(unsafe.Add(a, _consts[203]))
	if dy == 0 {
		an = A
		goto y
	}
	if dy <= 0 {
		an = A
		goto y
	}
	k7 = *(*int32)(unsafe.Add(a, _consts[204]))
	dz = dy - 1
	dA = A
fI:
	dB = int32(uint32(dz+dA) >> 1)
	iM = k7 + dB<<2
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	if l1 < k8 {
		goto fJ
	}
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(iM)+2)))
	if uint32(l1&65535) <= uint32(k9) {
		goto fK
	}
	dC = dz
	dD = dB + 1
fL:
	if dD <= dC {
		dz = dC
		dA = dD
		goto fI
	}
	goto dv
fJ:
	dC = dB - 1
	dD = dA
	goto fL
fK:
	dK = 1
	goto aq
ds:
	dI = dH - 1
	dJ = dG
	goto du
dt:
	dK = 1
	goto aq
dk:
	dL = *(*int32)(unsafe.Add(a, _consts[205]))
	if dL == 0 {
		ao = B
		goto x
	}
	if dL <= 0 {
		ao = B
		goto x
	}
	le = *(*int32)(unsafe.Add(a, _consts[206]))
	dM = dL - 1
	dN = B
fM:
	dO = int32(uint32(dM+dN) >> 1)
	iO = le + dO<<2
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
	if l1 < lf {
		goto fN
	}
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(iO)+2)))
	if uint32(l1&65535) <= uint32(lg) {
		goto fO
	}
	dP = dM
	dQ = dO + 1
fP:
	if dQ <= dP {
		dM = dP
		dN = dQ
		goto fM
	}
	goto dp
fN:
	dP = dO - 1
	dQ = dN
	goto fP
fO:
	dX = 1
	goto ap
dm:
	dV = dU - 1
	dW = dT
	goto do
dn:
	dX = 1
	goto ap
de:
	dY = *(*int32)(unsafe.Add(a, _consts[207]))
	if dY == 0 {
		ap = C
		goto w
	}
	if dY <= 0 {
		ap = C
		goto w
	}
	ll = *(*int32)(unsafe.Add(a, _consts[208]))
	dZ = dY - 1
	d0 = C
fQ:
	d1 = int32(uint32(dZ+d0) >> 1)
	iQ = ll + d1<<2
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	if l1 < lm {
		goto fR
	}
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(iQ)+2)))
	if uint32(l1&65535) <= uint32(ln) {
		goto fS
	}
	d2 = dZ
	d3 = d1 + 1
fT:
	if d3 <= d2 {
		dZ = d2
		d0 = d3
		goto fQ
	}
	goto dj
fR:
	d2 = d1 - 1
	d3 = d0
	goto fT
fS:
	ea = 1
	goto ao
dg:
	d8 = d7 - 1
	d9 = d6
	goto di
dh:
	ea = 1
	goto ao
c8:
	ec = *(*int32)(unsafe.Add(a, _consts[209]))
	if ec == 0 {
		aq = D
		goto v
	}
	if ec <= 0 {
		aq = D
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, _consts[210]))
	ed = ec - 1
	ee = D
fU:
	ef = int32(uint32(ed+ee) >> 1)
	iS = ls + ef<<2
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
	if l1 < lt {
		goto fV
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(iS)+2)))
	if uint32(l1&65535) <= uint32(lu) {
		goto fW
	}
	eg = ed
	eh = ef + 1
fX:
	if eh <= eg {
		ed = eg
		ee = eh
		goto fU
	}
	goto dd
fV:
	eg = ef - 1
	eh = ee
	goto fX
fW:
	eo = 1
	goto an
da:
	em = el - 1
	en = ek
	goto dc
db:
	eo = 1
	goto an
c2:
	ep = *(*int32)(unsafe.Add(a, _consts[183]))
	if ep == 0 {
		ar = E
		goto u
	}
	if ep <= 0 {
		ar = E
		goto u
	}
	lz = *(*int32)(unsafe.Add(a, _consts[184]))
	eq = ep - 1
	er = E
fY:
	es = int32(uint32(eq+er) >> 1)
	iU = lz + es<<2
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(iU))))
	if l1 < lA {
		goto fZ
	}
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(iU)+2)))
	if uint32(l1&65535) <= uint32(lB) {
		goto f0
	}
	et = eq
	eu = es + 1
f1:
	if eu <= et {
		eq = et
		er = eu
		goto fY
	}
	goto c7
fZ:
	et = es - 1
	eu = er
	goto f1
f0:
	eB = 1
	goto am
c4:
	ez = ey - 1
	eA = ex
	goto c6
c5:
	eB = 1
	goto am
cW:
	eC = *(*int32)(unsafe.Add(a, _consts[211]))
	if eC == 0 {
		at = G
		goto t
	}
	if eC <= 0 {
		at = G
		goto t
	}
	lG = *(*int32)(unsafe.Add(a, _consts[212]))
	eD = eC - 1
	eE = G
f2:
	eF = int32(uint32(eD+eE) >> 1)
	iW = lG + eF<<2
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(iW))))
	if l1 < lH {
		goto f3
	}
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(iW)+2)))
	if uint32(l1&65535) <= uint32(lI) {
		goto f4
	}
	eG = eD
	eH = eF + 1
f5:
	if eH <= eG {
		eD = eG
		eE = eH
		goto f2
	}
	goto c1
f3:
	eG = eF - 1
	eH = eE
	goto f5
f4:
	eO = 1
	goto al
cY:
	eM = eL - 1
	eN = eK
	goto c0
cZ:
	eO = 1
	goto al
cQ:
	eP = *(*int32)(unsafe.Add(a, _consts[185]))
	if eP == 0 {
		au = H
		goto s
	}
	if eP <= 0 {
		au = H
		goto s
	}
	lN = *(*int32)(unsafe.Add(a, _consts[186]))
	eQ = eP - 1
	eR = H
f6:
	eS = int32(uint32(eQ+eR) >> 1)
	iY = lN + eS<<2
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(iY))))
	if l1 < lO {
		goto f7
	}
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(iY)+2)))
	if uint32(l1&65535) <= uint32(lP) {
		goto f8
	}
	eT = eQ
	eU = eS + 1
f9:
	if eU <= eT {
		eQ = eT
		eR = eU
		goto f6
	}
	goto cV
f7:
	eT = eS - 1
	eU = eR
	goto f9
f8:
	e1 = 1
	goto ak
cS:
	eZ = eY - 1
	e0 = eX
	goto cU
cT:
	e1 = 1
	goto ak
d:
	i2 = 1
	goto cP
cN:
	i1 = base.B2i32(uint32(i0) <= 21)
	goto cO
cH:
	e2 = *(*int32)(unsafe.Add(a, _consts[213]))
	if e2 == 0 {
		av = I
		goto r
	}
	if e2 <= 0 {
		av = I
		goto r
	}
	lU = *(*int32)(unsafe.Add(a, _consts[214]))
	e3 = e2 - 1
	e4 = I
ga:
	e5 = int32(uint32(e3+e4) >> 1)
	i3 = lU + e5<<2
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(i3))))
	if l1 < lV {
		goto gb
	}
	lW = int32(*(*uint16)(unsafe.Add(a, uint32(i3)+2)))
	if uint32(l1&65535) <= uint32(lW) {
		goto gc
	}
	e6 = e3
	e7 = e5 + 1
gd:
	if e7 <= e6 {
		e3 = e6
		e4 = e7
		goto ga
	}
	goto cM
gb:
	e6 = e5 - 1
	e7 = e4
	goto gd
gc:
	fe = 1
	goto aj
cJ:
	fc = fb - 1
	fd = fa
	goto cL
cK:
	fe = 1
	goto aj
cB:
	ff = *(*int32)(unsafe.Add(a, _consts[215]))
	if ff == 0 {
		aw = J
		goto q
	}
	if ff <= 0 {
		aw = J
		goto q
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[216]))
	fg = ff - 1
	fh = J
ge:
	fi = int32(uint32(fg+fh) >> 1)
	i5 = l6 + fi<<2
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(i5))))
	if l1 < l7 {
		goto gf
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(i5)+2)))
	if uint32(l1&65535) <= uint32(l8) {
		goto gg
	}
	fj = fg
	fk = fi + 1
gh:
	if fk <= fj {
		fg = fj
		fh = fk
		goto ge
	}
	goto cG
gf:
	fj = fi - 1
	fk = fh
	goto gh
gg:
	fr = 1
	goto ai
cD:
	fp = fo - 1
	fq = fn
	goto cF
cE:
	fr = 1
	goto ai
cv:
	fs = *(*int32)(unsafe.Add(a, _consts[217]))
	if fs == 0 {
		ax = K
		goto p
	}
	if fs <= 0 {
		ax = K
		goto p
	}
	md = *(*int32)(unsafe.Add(a, _consts[218]))
	ft = fs - 1
	fu = K
gi:
	fv = int32(uint32(ft+fu) >> 1)
	i7 = md + fv<<2
	me = int32(*(*uint16)(unsafe.Add(a, uint32(i7))))
	if l1 < me {
		goto gj
	}
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(i7)+2)))
	if uint32(l1&65535) <= uint32(mf) {
		goto gk
	}
	fw = ft
	fx = fv + 1
gl:
	if fx <= fw {
		ft = fw
		fu = fx
		goto gi
	}
	goto cA
gj:
	fw = fv - 1
	fx = fu
	goto gl
gk:
	fE = 1
	goto ah
cx:
	fC = fB - 1
	fD = fA
	goto cz
cy:
	fE = 1
	goto ah
co:
	fF = *(*int32)(unsafe.Add(a, _consts[219]))
	if fF == 0 {
		ay = L
		goto o
	}
	if fF <= 0 {
		ay = L
		goto o
	}
	mk = *(*int32)(unsafe.Add(a, _consts[220]))
	fG = fF - 1
	fH = L
gm:
	fI = int32(uint32(fG+fH) >> 1)
	jc = mk + fI<<2
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	if l1 < ml {
		goto gn
	}
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(jc)+2)))
	if uint32(l1&65535) <= uint32(mm) {
		goto gp
	}
	fJ = fG
	fK = fI + 1
gq:
	if fK <= fJ {
		fG = fJ
		fH = fK
		goto gm
	}
	goto ct
gn:
	fJ = fI - 1
	fK = fH
	goto gq
gp:
	fR = 1
	goto ag
cq:
	fP = fO - 1
	fQ = fN
	goto cs
cr:
	fR = 1
	goto ag
ci:
	fS = *(*int32)(unsafe.Add(a, _consts[187]))
	if fS == 0 {
		az = N
		goto n
	}
	if fS <= 0 {
		az = N
		goto n
	}
	mr = *(*int32)(unsafe.Add(a, _consts[188]))
	fT = fS - 1
	fU = N
gr:
	fV = int32(uint32(fT+fU) >> 1)
	je = mr + fV<<2
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(je))))
	if l1 < ms {
		goto gs
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(je)+2)))
	if uint32(l1&65535) <= uint32(mt) {
		goto gt
	}
	fW = fT
	fX = fV + 1
gu:
	if fX <= fW {
		fT = fW
		fU = fX
		goto gr
	}
	goto cn
gs:
	fW = fV - 1
	fX = fU
	goto gu
gt:
	f4 = 1
	goto af
ck:
	f2 = f1 - 1
	f3 = f0
	goto cm
cl:
	f4 = 1
	goto af
cg:
	if l1 == 32 {
		g = i
		goto c
	}
	if l1 != 160 {
		goto ch
	}
	g = i
	goto c
ca:
	f5 = *(*int32)(unsafe.Add(a, _consts[221]))
	if f5 == 0 {
		aA = O
		goto m
	}
	if f5 <= 0 {
		aA = O
		goto m
	}
	my = *(*int32)(unsafe.Add(a, _consts[222]))
	f6 = f5 - 1
	f7 = O
gv:
	f8 = int32(uint32(f6+f7) >> 1)
	jg = my + f8<<2
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(jg))))
	if l1 < mz {
		goto gw
	}
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(jg)+2)))
	if uint32(l1&65535) <= uint32(mA) {
		goto gx
	}
	f9 = f6
	ga = f8 + 1
gy:
	if ga <= f9 {
		f6 = f9
		f7 = ga
		goto gv
	}
	goto cf
gw:
	f9 = f8 - 1
	ga = f7
	goto gy
gx:
	gh = 1
	goto ae
cc:
	gf = ge - 1
	gg = gd
	goto ce
cd:
	gh = 1
	goto ae
b4:
	gi = *(*int32)(unsafe.Add(a, _consts[223]))
	if gi == 0 {
		aB = P
		goto l
	}
	if gi <= 0 {
		aB = P
		goto l
	}
	mF = *(*int32)(unsafe.Add(a, _consts[224]))
	gj = gi - 1
	gk = P
gz:
	gl = int32(uint32(gj+gk) >> 1)
	ji = mF + gl<<2
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(ji))))
	if l1 < mG {
		goto gA
	}
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(ji)+2)))
	if uint32(l1&65535) <= uint32(mH) {
		goto gB
	}
	gm = gj
	gn = gl + 1
gC:
	if gn <= gm {
		gj = gm
		gk = gn
		goto gz
	}
	goto b9
gA:
	gm = gl - 1
	gn = gk
	goto gC
gB:
	gv = 1
	goto ad
b6:
	gt = gs - 1
	gu = gr
	goto b8
b7:
	gv = 1
	goto ad
bY:
	gw = *(*int32)(unsafe.Add(a, _consts[225]))
	if gw == 0 {
		aC = Q
		goto k
	}
	if gw <= 0 {
		aC = Q
		goto k
	}
	mM = *(*int32)(unsafe.Add(a, _consts[226]))
	gx = gw - 1
	gy = Q
gD:
	gz = int32(uint32(gx+gy) >> 1)
	jk = mM + gz<<2
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(jk))))
	if l1 < mN {
		goto gE
	}
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(jk)+2)))
	if uint32(l1&65535) <= uint32(mO) {
		goto gF
	}
	gA = gx
	gB = gz + 1
gG:
	if gB <= gA {
		gx = gA
		gy = gB
		goto gD
	}
	goto b3
gE:
	gA = gz - 1
	gB = gy
	goto gG
gF:
	gI = 1
	goto ac
b0:
	gG = gF - 1
	gH = gE
	goto b2
b1:
	gI = 1
	goto ac
bS:
	gJ = *(*int32)(unsafe.Add(a, _consts[227]))
	if gJ == 0 {
		aD = R
		goto j
	}
	if gJ <= 0 {
		aD = R
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, _consts[228]))
	gK = gJ - 1
	gL = R
gH:
	gM = int32(uint32(gK+gL) >> 1)
	jm = mT + gM<<2
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(jm))))
	if l1 < mU {
		goto gI
	}
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(jm)+2)))
	if uint32(l1&65535) <= uint32(mV) {
		goto gJ
	}
	gN = gK
	gO = gM + 1
gK:
	if gO <= gN {
		gK = gN
		gL = gO
		goto gH
	}
	goto bX
gI:
	gN = gM - 1
	gO = gL
	goto gK
gJ:
	gV = 1
	goto ab
bU:
	gT = gS - 1
	gU = gR
	goto bW
bV:
	gV = 1
	goto ab
bM:
	gW = *(*int32)(unsafe.Add(a, _consts[229]))
	if gW == 0 {
		aE = S
		goto i
	}
	if gW <= 0 {
		aE = S
		goto i
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[230]))
	gX = gW - 1
	gY = S
gL:
	gZ = int32(uint32(gX+gY) >> 1)
	jo = m0 + gZ<<2
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(jo))))
	if l1 < m1 {
		goto gM
	}
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(jo)+2)))
	if uint32(l1&65535) <= uint32(m2) {
		goto gN
	}
	g0 = gX
	g1 = gZ + 1
gO:
	if g1 <= g0 {
		gX = g0
		gY = g1
		goto gL
	}
	goto bR
gM:
	g0 = gZ - 1
	g1 = gY
	goto gO
gN:
	g8 = 1
	goto aa
bO:
	g6 = g5 - 1
	g7 = g4
	goto bQ
bP:
	g8 = 1
	goto aa
bG:
	g9 = *(*int32)(unsafe.Add(a, _consts[189]))
	if g9 == 0 {
		aF = T
		goto h
	}
	if g9 <= 0 {
		aF = T
		goto h
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[190]))
	ha = g9 - 1
	hb = T
gP:
	hc = int32(uint32(ha+hb) >> 1)
	jq = m7 + hc<<2
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(jq))))
	if l1 < m8 {
		goto gQ
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(jq)+2)))
	if uint32(l1&65535) <= uint32(m9) {
		goto gR
	}
	hd = ha
	he = hc + 1
gS:
	if he <= hd {
		ha = hd
		hb = he
		goto gP
	}
	goto bL
gQ:
	hd = hc - 1
	he = hb
	goto gS
gR:
	hl = 1
	goto Z
bI:
	hj = hi - 1
	hk = hh
	goto bK
bJ:
	hl = 1
	goto Z
bA:
	hm = *(*int32)(unsafe.Add(a, _consts[231]))
	if hm == 0 {
		aG = U
		goto g
	}
	if hm <= 0 {
		aG = U
		goto g
	}
	ne = *(*int32)(unsafe.Add(a, _consts[232]))
	hn = hm - 1
	ho = U
gT:
	hp = int32(uint32(hn+ho) >> 1)
	js = ne + hp<<2
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(js))))
	if l1 < nf {
		goto gU
	}
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(js)+2)))
	if uint32(l1&65535) <= uint32(ng) {
		goto gV
	}
	hq = hn
	hr = hp + 1
gW:
	if hr <= hq {
		hn = hq
		ho = hr
		goto gT
	}
	goto bF
gU:
	hq = hp - 1
	hr = ho
	goto gW
gV:
	hy = 1
	goto Y
bC:
	hw = hv - 1
	hx = hu
	goto bE
bD:
	hy = 1
	goto Y
bs:
	nl = base.B2i32(aP < 0)
	if aP < 0 {
		goto gX
	}
	hC = hB + 1
gY:
	if aP < 0 {
		goto gZ
	}
	hD = hz
g0:
	if hC <= hD {
		hz = hD
		hA = hC
		goto br
	}
	jx = -1
	goto bz
gX:
	hC = hA
	goto gY
gZ:
	hD = hB - 1
	goto g0
bt:
	hE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[233])))
	if hE == 0 {
		W = h
		goto e
	}
	if hE <= 0 {
		W = h
		goto e
	}
	nm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[234])))
	hF = hE - 1
	hG = h
g1:
	hH = int32(uint32(hF+hG) >> 1)
	jv = nm + hH<<2
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(jv))))
	if l1 < nn {
		goto g2
	}
	no = int32(*(*uint16)(unsafe.Add(a, uint32(jv)+2)))
	if uint32(l1&65535) <= uint32(no) {
		goto g3
	}
	hI = hF
	hJ = hH + 1
g4:
	if hJ <= hI {
		hF = hI
		hG = hJ
		goto g1
	}
	goto by
g2:
	hI = hH - 1
	hJ = hG
	goto g4
g3:
	hQ = 1
	goto X
bv:
	hO = hN - 1
	hP = hM
	goto bx
bw:
	hQ = 1
	goto X
bn:
	ns = 23247244
	X = 0
	if uint32(l1) <= 65535 {
		goto g5
	}
	hX = *(*int32)(unsafe.Add(a, _consts[235]))
	if hX == 0 {
		aH = X
		goto M
	}
	if hX <= 0 {
		aH = X
		goto M
	}
	nw = *(*int32)(unsafe.Add(a, _consts[236]))
	hY = hX - 1
	hZ = X
g6:
	h0 = int32(uint32(hY+hZ) >> 1)
	jA = nw + h0<<3
	nx = *(*int32)(unsafe.Add(a, uint32(jA)))
	if uint32(l1) < uint32(nx) {
		goto g7
	}
	ny = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	if uint32(l1) <= uint32(ny) {
		goto g8
	}
	h1 = hY
	h2 = h0 + 1
g9:
	if h2 <= h1 {
		hY = h1
		hZ = h2
		goto g6
	}
ha:
	aH = 0
M:
	h3 = aH
aE:
	if h3 != 0 {
		b = aK
		c = d
		goto a
	}
	nz = 23247384
	Y = 0
	if uint32(l1) <= 65535 {
		goto hb
	}
	ia = *(*int32)(unsafe.Add(a, _consts[237]))
	if ia == 0 {
		aI = Y
		goto N
	}
	if ia <= 0 {
		aI = Y
		goto N
	}
	nD = *(*int32)(unsafe.Add(a, _consts[238]))
	ib = ia - 1
	ic = Y
hc:
	id = int32(uint32(ib+ic) >> 1)
	jC = nD + id<<3
	nE = *(*int32)(unsafe.Add(a, uint32(jC)))
	if uint32(l1) < uint32(nE) {
		goto hd
	}
	nF = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	if uint32(l1) <= uint32(nF) {
		goto he
	}
	ie = ib
	ig = id + 1
hf:
	if ig <= ie {
		ib = ie
		ic = ig
		goto hc
	}
hg:
	aI = 0
N:
	ih = aI
aF:
	b = base.B2i32(ih != 0)
	c = d
	goto a
g5:
	hR = *(*int32)(unsafe.Add(a, _consts[239]))
	if hR == 0 {
		aH = X
		goto M
	}
	if hR <= 0 {
		aH = X
		goto M
	}
	nt = *(*int32)(unsafe.Add(a, _consts[240]))
	hS = hR - 1
	hT = X
hh:
	hU = int32(uint32(hS+hT) >> 1)
	jz = nt + hU<<2
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	if l1 < nu {
		goto hi
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(jz)+2)))
	if uint32(l1&65535) <= uint32(nv) {
		goto hj
	}
	hV = hS
	hW = hU + 1
hk:
	if hW <= hV {
		hS = hV
		hT = hW
		goto hh
	}
	goto ha
hi:
	hV = hU - 1
	hW = hT
	goto hk
hj:
	h3 = 1
	goto aE
g7:
	h1 = h0 - 1
	h2 = hZ
	goto g9
g8:
	h3 = 1
	goto aE
hb:
	h4 = *(*int32)(unsafe.Add(a, _consts[241]))
	if h4 == 0 {
		aI = Y
		goto N
	}
	if h4 <= 0 {
		aI = Y
		goto N
	}
	nA = *(*int32)(unsafe.Add(a, _consts[242]))
	h5 = h4 - 1
	h6 = Y
hl:
	h7 = int32(uint32(h5+h6) >> 1)
	jB = nA + h7<<2
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(jB))))
	if l1 < nB {
		goto hm
	}
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(jB)+2)))
	if uint32(l1&65535) <= uint32(nC) {
		goto hn
	}
	h8 = h5
	h9 = h7 + 1
ho:
	if h9 <= h8 {
		h5 = h8
		h6 = h9
		goto hl
	}
	goto hg
hm:
	h8 = h7 - 1
	h9 = h6
	goto ho
hn:
	ih = 1
	goto aF
hd:
	ie = id - 1
	ig = ic
	goto hf
he:
	ih = 1
	goto aF
}
func Fn13672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, aS, k, O, aT, P, Q, R, S, aU, aV, aW, T, aX, e, aY int32
	var aZ, a0, U, a1, t, l, a2, a3, V, a4, a5, a6, a7, a8, a9, W int32
	var ba, bb, bc, bd, be, bf, bg, n, bh, X, Y, u, v, bi, f, bj int32
	var bk, bl, w, g, Z, bm, bn, aa, o, ab, bo, bp, bq, br, ac, bs int32
	var bt, bu, bv, ad, bw, bx, ae, by, bz, af, ag, ah, ai, x, bA, bB int32
	var c, y, bC, aj, ak, bD, al, am, bE, bF, bG, an, ao, bH, ap, aq int32
	var ar, as, bI, bJ, bK, bL, bM, bN, at, bO, bP, au, bQ, p, bR, bS int32
	var bT, bU, bV, bW, bX, b, z, bY, av, aw, bZ, b0, b1, A, b2, b3 int32
	var b4, B, b5, b6, b7, C, D, b8, b9, E, ca, ax, cb, cc, cd, F int32
	var ce, h, cf, cg, ch, G, ci, ay, i, cj, ck, az, aA, aB, cl, H int32
	var I, aC, q, r, J, K, cm, cn, s, co, aD, aE, aF, cp, aG, aH int32
	var cq, cr, cs, aI, aJ, ct, aK, aL, aM, cu, cv, cw, aN, cx, cy, L int32
	var cz, j, cA, aO, aP, aQ, cB, aR, d int32
	N = 0
	aS = m.G0
	k = aS + -64
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(l0)+716)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(O)+116))
	P = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if P&8 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if Q < 772 {
		goto g
	}
	if Q == 65536 {
		goto g
	}
	R = 0
	S = Fn13666(m, l0, R, R)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if S != 0 {
		j = S
		goto e
	}
	if l1 == 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8987455, 4828, 8764734)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = 0
	Fn13931(m, l0, 40, 118, T, T)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = N
c:
	m.G0 = k - -64
	return d
i:
	d = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+716)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	aR = cB + aO*20
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = aR
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	goto i
e:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aO = cA
	aP = j
	goto j
g:
	e = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+20)))
	if aZ&171 == 0 {
		d = e
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a0 == 0 {
		goto t
	}
u:
	if P&2 != 0 {
		goto v
	}
	ax = Fn13640(m, l0, -1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ax != 0 {
		j = ax
		goto e
	}
	if l1 == 0 {
		d = e
		goto c
	}
	Fn14959(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn14960(m, 8987455, 4945, 8764734)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	F = 0
	Fn13931(m, l0, 80, 118, F, F)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		d = F
		goto c
	}
a:
	return 0
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	t = *(*int32)(unsafe.Add(a, uint32(U)+20))
	l = a1 - t
	if l < 0 {
		d = e
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	a3 = base.I32_div_u_s(l, int32(20))
	if a2 <= a3 {
		d = e
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[243])))
	if V != 0 {
		goto w
	}
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+t)))
	if a6 == 0 {
		d = e
		goto c
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+t)+4))
	if a7 == 0 {
		d = e
		goto c
	}
	goto u
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[244])))
	a5 = Fn27941(m, V, 2, a4)
	a = m.M
	if a5 != 0 {
		goto y
	}
	goto x
z:
	h = Fn13640(m, l0, -1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if h == 0 {
		goto A
	}
	ay = 23321668
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+18)))
	switch cj&3 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		q = ay
		r = 2
		goto h
	default:
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ck != 1 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if az == 0 {
		goto k
	}
	H = az
	I = i + 48
l:
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if aC == 0 {
		goto m
	}
	q = H
	r = aC
h:
	J = q
	K = r
D:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if cm != cn {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s < 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if co <= s {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aD != 0 {
		goto E
	}
	aE = 4160
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	if aF == 0 {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if aD != 0 {
		goto H
	}
	aH = 4164
I:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	cr = Fn27941(m, aF, 2, cq)
	a = m.M
	if cr == 0 {
		aI = aG
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	aK = cs
J:
	aL = aK + s*20
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	cv = Fn13669(m, l0, h, cu, aM)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto K
	}
d:
	aN = K - 1
	if aN != 0 {
		J = J + 2
		K = aN
		goto D
	}
m:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8987455, 4936, 8764734)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	L = 0
	Fn13931(m, l0, 40, 370, L, L)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d = L
	goto c
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	if ba&3 == 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	bd = Fn15616(m, bc, k, 50, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd <= 0 {
		n = N
		goto o
	}
	bf = Fn16078(m, k)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = bf
o:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[245])))
	if bh != 0 {
		goto M
	}
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+20)))
	if b1&160 == 0 {
		goto p
	}
	A = Fn13640(m, l0, -1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if A == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[245])))
	if b6 == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	C = b7
	D = A
P:
	if C != -1 {
		aO = C
		aP = D
		goto j
	}
	j = D
	goto e
L:
	n = -1
	goto o
p:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn14959(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn14960(m, 8987455, 4907, 8764734)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 40, 118, E, E)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = E
	goto c
M:
	X = 0
	Y = -1
	u = X
	v = X
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[246])))
	f = *(*int32)(unsafe.Add(a, uint32(bi+u)))
	bj = Fn13644(m, l0, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		b = Y
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bl != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	af = by - bz
	ag = base.I32_div_s(af, int32(20))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ag != ah {
		b = ah
		goto b
	}
	if af == -20 {
		b = -1
		goto b
	}
	c = ag
	y = 0
S:
	if c < 0 {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if bC <= c {
		goto U
	}
	if y != 0 {
		goto V
	}
	aj = 4160
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak == 0 {
		goto X
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if y != 0 {
		goto Y
	}
	am = 4164
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	bF = Fn27941(m, ak, 2, bE)
	a = m.M
	if bF == 0 {
		an = al
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(al)+20))
	ap = bG
aa:
	aq = c * 20
	ar = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	bJ = Fn13669(m, l0, f, bI, as)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto ac
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bL != 912 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	at = *(*int32)(unsafe.Add(a, uint32(bN+aq)+4))
	if at == 0 {
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bO == 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = bP & 255
	if uint32(au) <= 14 {
		goto af
	}
	p = 0
ag:
	if p == 0 {
		goto ah
	}
	bR = Fn15111(m, p)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR <= 0 {
		goto ai
	}
	bT = Fn15623(m, at)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn15111(m, p)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV<<1+2 <= bT {
		goto r
	}
	b = c
b:
	z = v + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[245])))
	if uint32(z) < uint32(bY) {
		Y = b
		u = u + 4
		v = z
		goto Q
	}
	av = b
	aw = z
aj:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[245])))
	if aw != bZ {
		C = av
		D = f
		goto P
	}
	goto N
s:
	x = -1
	if g == x {
		b = x
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+g<<2)))
	if bB&ai == 0 {
		b = x
		goto b
	}
	c = g
	y = ac
	goto S
f:
	ai = 1
	goto s
R:
	w = -1
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+992))
	if uint32(g) < uint32(bm+9) {
		goto ak
	}
	aa = 0
al:
	o = aa
am:
	if o == 0 {
		b = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bo&bp == 0 {
		b = w
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if bq == 912 {
		goto an
	}
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto ap
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if bt != 2 {
		goto f
	}
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	ad = bv + g*20
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bw == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bx != 0 {
		goto f
	}
	ai = 4096
	goto s
ak:
	if !(9 <= uint32(g)) {
		aa = g<<3 + 23312672
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Z)+220))
	o = bn + g<<3 - 72
	goto am
an:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if br&1 != 0 {
		b = w
		goto b
	}
	goto ao
ap:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	if bs == 2 {
		goto aq
	}
	goto f
T:
	b = c
	goto b
U:
	b = c
	goto b
q:
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ao+c*20)))
	if bH != 0 {
		ap = ao
		goto aa
	}
	b = c
	goto b
V:
	aj = 4168
	goto W
X:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	an = bD
	goto q
Y:
	am = 4172
	goto Z
ab:
	b = c
	goto b
ac:
	b = c
	goto b
r:
	if n != -1 {
		goto ar
	}
as:
	av = c
	aw = v
	goto aj
ad:
	b = c
	goto b
ae:
	b = c
	goto b
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(a9+au<<2)+840))
	p = bQ
	goto ag
ah:
	b = c
	goto b
ai:
	b = c
	goto b
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bX != n {
		b = c
		goto b
	}
	goto as
O:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn14959(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14960(m, 8987455, 4895, 8764734)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 40, 118, B, B)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = B
	goto c
A:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn14959(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn14960(m, 8987455, 4921, 8764734)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	G = 0
	Fn13931(m, l0, 40, 118, G, G)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = G
	goto c
C:
	q = 23321670
	r = 1
	goto h
B:
	q = ay
	r = 1
	goto h
k:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aA == 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		cl = *(*int32)(unsafe.Add(a, uint32(aB)+972))
		H = cl
		I = aB + 964
		goto l
	}
	H = aA
	I = i + 40
	goto l
K:
	if K != 0 {
		j = h
		goto e
	}
	goto m
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(aJ+s*20)))
	if ct == 0 {
		goto d
	}
	aK = aJ
	goto J
E:
	aE = 4168
	goto F
G:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aI = cp
	goto n
H:
	aH = 4172
	goto I
}
func Fn14548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, c, aA, f, aB, N, o, aC, B, aD, C, aE, O, aF, P int32
	var Q, aG, aH, R, aI, S, aJ, T, aK, g, aL, aM, aN, D, aO, aP int32
	var U, aQ, aR, V, aS, aT, aU, aV, aW, E, aX, aY, aZ, a0, a1, a2 int32
	var W, a3, a4, a5, a6, a7, F, a8, X, a9, ba, bb, bc, G, H, bd int32
	var be, bf, bg, bh, bi, Y, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, Z, bw, bx, aa, p, by, ab, bz, ac, ad, bA, bB, ae int32
	var bC, af, q, h, bD, bE, bF, ag, bG, bH, bI, bJ, bK, ah, ai, I int32
	var bL, bM, bN, aj, bO, bP, bQ, bR, bS, J, bT, K, bU, ak, bV, al int32
	var i, bW, bX, bY, am, bZ, b0, b1, u, j, b2, an, k, b3, b4, b5 int32
	var L, b6, b7, b8, b9, ao, ca, cb, cc, cd, ce, cf, cg, ch, ci, ap int32
	var cj, ck, cl, cm, e, aq, cn, co, cp, ar, cq, cr, l, cs, ct, cu int32
	var cv, cw, as, cx, cy, cz, cA, at, au, av, cB, cC, cD, n, cE, cF int32
	var cG, cH, cI, aw, cJ, cK, cL, cM, v, cN, cO, cP, cQ, cR, cS, r int32
	var s, cT, cU, w, cV, cW, ax, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var ay, az, x, y, z, A, c6, c7, c8, d int32
	_, _, _, _, _ = aT, aV, a4, a9, cs
	b = 0
	t = m.G0
	c = t + -64
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aA {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 5:
		goto p
	}
	Fn14959(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1046, 8452018)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ax = 0
	Fn14961(m, 46, 155, ax, ax)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	d = b
b:
	m.G0 = c - -64
	return d
c:
	Fn15057(m, x)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn15843(m, z, A, 8974657, 1024)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn15059(m, y)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = 0
	goto b
j:
	az = 0
	x = az
	y = az
	z = ay
	A = b
	goto c
q:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Fn15843(m, c0, c1, 8974657, 1015)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = c3
	Fn15057(m, i)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15059(m, k)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	d = 1
	goto b
p:
	cm = m.G0
	e = cm - 16
	m.G0 = e
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cn != 5 {
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = Fn14543(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cu == 0 {
		goto s
	}
	cy = Fn14542(m, l1, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)+36))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	cB = Fn15445(m, cA, 0, e+12, au, av)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB <= 0 {
		w = b
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = Fn15838(m, cD, 8981880, 405)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+36))
	cG = Fn15445(m, cF, n, e+12, au, av)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG <= 0 {
		r = n
		s = b
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	cL = Fn14534(m, e+8, e+4, n, cI, cJ, cK, l, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		r = n
		s = b
		goto d
	}
	v = Fn14543(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Fn15843(m, cO, cP, 8981880, 418)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cS
	r = n
	s = 1
d:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15843(m, r, cT, 8981880, 424)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	w = s
g:
	m.G0 = e + 16
	d = w
	goto b
o:
	ck = Fn14575(m, l0, l1, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = ck
	goto b
n:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	if l0 != 0 {
		goto v
	}
	p = aa
w:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = Fn16077(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ab == 1059 {
		goto x
	}
	ac = 0
y:
	if ab == 23 {
		goto z
	}
	ad = ac
A:
	switch ad - 1 {
	case 0, 1:
		goto B
	default:
	}
	Fn14959(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn14960(m, 8974657, 57, 8808534)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 46, 107, ae, ae)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = b
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	if l0 != 0 {
		goto C
	}
	o = N
D:
	if o == 0 {
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aC
F:
	if o == 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = aD
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = Fn16077(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if O == 1059 {
		goto I
	}
	P = 0
J:
	if O == 23 {
		goto K
	}
	Q = P
L:
	switch Q - 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8974657, 57, 8808534)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 46, 107, R, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	g = b
e:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aL == 0 {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if aQ == 0 {
		G = b
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if aR != 0 {
		G = b
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	aT = Fn16076(m, c, 50, aS, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn14963(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = Fn15078(m, B, c, C)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if E != 0 {
		X = E
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = Fn16077(m, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn16069(m, aZ)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = Fn15502(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if W != 0 {
		X = W
		goto k
	}
	a4 = Fn14966(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8974657, 628, 8452097)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 46, 148, F, F)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = F
	goto b
C:
	o = l0 + 8
	goto D
E:
	B = 0
	goto F
G:
	C = 0
	goto H
N:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		g = b
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g = aK
	goto e
M:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		g = b
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	g = aJ
	goto e
a:
	return 0
I:
	P = 2
	goto J
K:
	Q = 1
	goto L
O:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8974657, 608, 8452097)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 46, 133, D, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = D
	goto b
h:
	H = Fn15646(m, B, aB, C)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	if H == 0 {
		goto f
	}
	be = Fn14985(m, H)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto f
	}
	bg = Fn14542(m, l1, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	bl = Fn14987(m, bi, t+-4, t+-8, G, bj, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn15843(m, bn, bo, 8974657, 655)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn15645(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	d = 1
	goto b
k:
	a9 = Fn14964(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Fn15057(m, E)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	G = bb
	goto h
f:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn15645(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	bw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn15841(m, bw, 8974657, 663)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = Z
	goto b
v:
	p = l0 + 8
	goto w
B:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == 0 {
		d = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if q == 0 {
		d = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bD == 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn16077(m, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ah = bJ - 788
	ai = 3
	if uint32(ah) < uint32(ai) {
		goto Q
	}
	I = 0
R:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != bL {
		goto S
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ <= 15 {
		goto T
	}
	switch I - 16 {
	case 0:
		K = 9065930
		goto i
	default:
	case 8:
		goto U
	case 16:
		goto V
	}
W:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8974657, 990, 8452165)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 46, 118, am, am)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ay = 0
	goto j
x:
	ac = 2
	goto y
z:
	ad = 1
	goto A
P:
	Fn14959(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn14960(m, 8974657, 971, 8452165)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 46, 130, ag, ag)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = b
	goto b
Q:
	I = ah<<(uint(ai)%32) + 16
	goto R
S:
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8974657, 977, 8452165)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 46, 118, aj, aj)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = b
	goto b
T:
	Fn14959(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn14960(m, 8974657, 984, 8452165)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 46, 117, J, J)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ay = J
	goto j
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	u = b1 - 8
	j = Fn15838(m, u, 8974657, 995)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if j == 0 {
		goto Y
	}
	k = Fn15058(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if k == 0 {
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b8 = Fn15071(m, k, i, b7, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ao)))
	cc = Fn15066(m, k, j, c, ca, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = Fn15069(m, k, j+ce, t+-4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto q
	}
l:
	Fn14959(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1010, 8452165)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 46, 157, ap, ap)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	x = i
	y = k
	z = j
	A = u
	goto c
i:
	if p == 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = bU
ab:
	if p == 0 {
		goto ac
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = bV
ad:
	i = Fn15078(m, ak, K, al)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if i != 0 {
		goto X
	}
	goto W
V:
	K = 9065943
	goto i
U:
	K = 9065966
	goto i
aa:
	ak = 0
	goto ab
ac:
	al = 0
	goto ad
Y:
	an = 0
	x = i
	y = an
	z = an
	A = u
	goto c
Z:
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1001, 8452165)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 46, 524294, L, L)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	x = i
	y = L
	z = j
	A = u
	goto c
r:
	Fn14959(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn14960(m, 8981880, 383, 8452128)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 46, 197, ar, ar)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	w = b
	goto g
s:
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8981880, 392, 8452128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	as = 0
	Fn14961(m, 46, 133, as, as)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	w = b
	goto g
t:
	r = 0
	s = b
	goto d
u:
	r = 0
	s = b
	goto d
}
func Fn14559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, bi, A, bj, bk, bl, bm, bn, bo, bp, bq, br, B, bs, bt, aj int32
	var bu, C, bv, ak, bw, bx, by, al, bz, bA, R, am, bB, bC, an, bD int32
	var bE, q, bF, n, c, f, bG, ao, g, bH, h, bI, ap, r, D, bJ int32
	var bK, bL, E, bM, bN, aq, bO, ar, bP, bQ, S, bR, bS, bT, bU, bV int32
	var bW, bX, i, bY, bZ, T, b0, b1, as, b2, at, b3, b4, b5, b6, U int32
	var b7, b8, b9, au, ca, cb, cc, cd, ce, V, cf, av, cg, ch, ci, aw int32
	var cj, ck, ax, cl, cm, cn, o, co, cp, cq, ay, cr, cs, W, ct, X int32
	var cu, az, cv, cw, cx, cy, cz, cA, cB, j, cC, cD, aA, cE, Y, cF int32
	var cG, cH, cI, cJ, aB, cK, b, cL, cM, aC, cN, aD, s, Z, F, cO int32
	var cP, cQ, G, cR, aE, cS, aF, cT, cU, aa, aG, aH, cV, aI, aJ, cW int32
	var aK, t, ab, H, cX, cY, cZ, I, c0, c1, aL, aM, c2, aN, c3, c4 int32
	var c5, c6, c7, aO, c8, aP, u, ac, J, c9, da, db, k, aQ, dc, dd int32
	var de, aR, aS, df, aT, dg, aU, dh, aV, v, w, ad, K, di, dj, dk int32
	var L, aW, ae, dl, dm, dn, af, aX, aY, do, aZ, dp, N, a0, dq, e int32
	var x, d, dr, a1, ds, dt, a2, y, du, a3, a4, dv, dw, a5, a6, dx int32
	var dy, a7, a8, dz, a9, dA, dB, dC, ag, ah, dD, dE, ba, dF, dG, dH int32
	var dI, dJ, dK, l, dL, bb, z, O, dM, dN, dO, P, dP, dQ, bc, dR int32
	var bd, dS, dT, be, dU, bf, dV, dW, dX, dY, dZ, bg, d0, d1, d2, Q int32
	var p, d3, d4, bh, d5, d6 int32
	_, _, _, _, _, _ = bV, cr, cA, dm, dY, d5
	if l1 != 0 {
		C = l1
		goto r
	}
	ai = Fn14557(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ai != 0 {
		goto F
	}
G:
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8986778, 154, 8475266)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 46, 127, aj, aj)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	return 0
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = Fn16077(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	switch ak - 21 {
	case 0:
		bh = C
		goto s
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	default:
	}
	if ak == 1059 {
		goto M
	}
J:
	Fn14959(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn14960(m, 8986778, 188, 8475266)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 46, 156, aA, aA)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
N:
	if l1 == 0 {
		goto O
	}
t:
	return 0
a:
	return 0
F:
	A = *(*int32)(unsafe.Add(a, uint32(ai)))
	if A == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bl == 32 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = Fn14289(m, bo, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	B = bq
u:
	if B != 0 {
		C = B
		goto r
	}
	goto G
P:
	bj = Fn14229(m, 23329468)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = bj
	goto u
Q:
	bm = Fn14229(m, 23329356)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	B = bm
	goto u
s:
	return bh
c:
	if p == 0 {
		goto N
	}
	d3 = Fn14252(m, p, C)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bh = d3
	goto s
M:
	dq = m.G0
	e = dq - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dr == 0 {
		goto R
	}
S:
	if l0 != 0 {
		goto T
	}
	a2 = 0
U:
	y = Fn14540(m, d, a2, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if y == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a3 != 0 {
		goto W
	}
X:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dK == 0 {
		goto Y
	}
	l = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if l == 0 {
		goto Z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = dL
aa:
	if bb <= 0 {
		goto v
	}
	z = 0
ab:
	O = 0
	if l == O {
		P = O
		goto f
	}
	if z < 0 {
		P = O
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if dM <= z {
		P = O
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+z<<2)))
	P = dO
f:
	dP = Fn14549(m, l0, P)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if 0 < dP {
		goto ac
	}
	Fn14959(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1301, 8634679)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	be = 0
	Fn14961(m, 46, 116, be, be)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
w:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15843(m, dV, dW, 8974657, 1156)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	dY = Fn14230(m, y)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Q = bf
g:
	m.G0 = e + 16
	p = Q
	goto c
H:
	Y = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = Fn16077(m, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 22 {
		goto ad
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		N = Y
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if cM == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC == 0 {
		goto ae
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cN
af:
	if 0 < aD {
		goto ag
	}
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aJ == 0 {
		goto ai
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cW
aj:
	if 0 < aK {
		goto ak
	}
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = Fn16077(m, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 21 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < c7 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
y:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aO == 0 {
		goto am
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = c8
an:
	if 0 < aP {
		goto ao
	}
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < dg {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
x:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aU == 0 {
		goto aq
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dh
ar:
	if aV <= 0 {
		N = Y
		goto h
	}
	v = 0
	w = Y
as:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 0
	if ad == K {
		L = K
		goto i
	}
	if v < 0 {
		L = K
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if di <= v {
		L = K
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+v<<2)))
	L = dk
i:
	if l0 != 0 {
		goto at
	}
	aW = 0
au:
	ae = Fn14563(m, L, aW)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if ae != 0 {
		goto av
	}
	Fn14256(m, w)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	N = 0
h:
	a0 = N
aw:
	p = a0
	goto c
I:
	q = 0
	bF = m.G0
	n = bF - 16
	m.G0 = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l0 != 0 {
		goto ax
	}
	ao = q
ay:
	g = Fn14540(m, f, ao, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto az
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ay
	if g == ay {
		j = q
		goto b
	}
	cr = Fn14237(m, g, 129, 0, n+12)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == 0 {
		goto z
	}
	if W == 0 {
		goto aA
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	X = ct
aB:
	if X == 0 {
		goto aC
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)+16))
	az = cu
aD:
	if az&33554432 == 0 {
		goto aE
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	cy = Fn15074(m, cv, 40, 0, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy <= 0 {
		goto z
	}
	j = g
b:
	m.G0 = n + 16
	p = j
	goto c
L:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bB == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bC == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
A:
	if l0 != 0 {
		goto aF
	}
	an = 0
aG:
	bD = Fn14540(m, am, an, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	p = bD
	goto c
K:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if l0 != 0 {
		goto aH
	}
	al = 0
aI:
	bz = Fn14563(m, by, al)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	p = bz
	goto c
aH:
	al = l0 + 8
	goto aI
aF:
	an = l0 + 8
	goto aG
ax:
	ao = l0 + 8
	goto ay
az:
	if g == 0 {
		j = q
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bI
aK:
	if ap <= 0 {
		goto B
	}
	r = q
aL:
	D = 0
	if h == D {
		E = D
		goto j
	}
	if r < 0 {
		E = D
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ <= r {
		E = D
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+r<<2)))
	E = bL
j:
	bM = Fn14549(m, l0, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if 0 < bM {
		goto aM
	}
	Fn14959(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1213, 8634607)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 46, 116, S, S)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn15843(m, bS, bT, 8974657, 1156)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bV = Fn14230(m, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	j = S
	goto b
B:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 3 < bX {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = Fn16461(m, bY)
	a = m.M
	if 0 < bZ {
		goto aN
	}
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = Fn16461(m, b5)
	a = m.M
	if b6 <= 0 {
		goto l
	}
	U = 0
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = Fn16462(m, b7, U)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 != 1 {
		goto aQ
	}
	o = 4
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn15843(m, co, cp, 8974657, 1156)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	j = g
	goto b
aJ:
	ap = -1
	goto aK
aM:
	aq = r + 1
	if h == 0 {
		goto aR
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = bO
aS:
	if aq < ar {
		r = aq
		goto aL
	}
	goto B
aR:
	ar = -1
	goto aS
l:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < cc {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = Fn16461(m, cd)
	a = m.M
	if 0 < ce {
		goto aT
	}
aU:
	ax = 2
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cl != 0 {
		o = ax
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cm != 0 {
		o = ax
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if cn == 2 {
		goto k
	}
	o = 0
	goto d
aN:
	T = 0
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = Fn16462(m, b0, T)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	switch as - 3 {
	case 0:
		goto aW
	case 1:
		o = as
		goto d
	default:
	}
C:
	at = T + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = Fn16461(m, b3)
	a = m.M
	if at < b4 {
		T = at
		goto aV
	}
	goto aO
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < b2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto C
aQ:
	au = U + 1
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = Fn16461(m, ca)
	a = m.M
	if au < cb {
		U = au
		goto aP
	}
	goto l
aX:
	o = 3
	goto d
aT:
	V = 0
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = Fn16462(m, cf, V)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	switch cg {
	case 0:
		goto aZ
	default:
	case 3, 4, 5:
		goto aX
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
a1:
	aw = V + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = Fn16461(m, cj)
	a = m.M
	if aw < ck {
		V = aw
		goto aY
	}
	goto aU
aZ:
	ch = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci == 0 {
		goto a1
	}
	goto a0
z:
	cA = Fn14230(m, g)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	j = q
	goto b
aA:
	X = 0
	goto aB
aC:
	az = 0
	goto aD
aE:
	j = g
	goto b
ad:
	Fn14959(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn14960(m, 8985513, 30, 8921459)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aB = 0
	Fn14961(m, 46, 108, aB, aB)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a0 = 0
	goto aw
ae:
	aD = -1
	goto af
ag:
	s = 0
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 0
	if Z == F {
		G = F
		goto m
	}
	if s < 0 {
		G = F
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cO <= s {
		G = F
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+s<<2)))
	G = cQ
m:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	switch cR - 2 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	}
e:
	aG = s + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aH == 0 {
		goto a6
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cV
a7:
	if aG < aI {
		s = aG
		goto a2
	}
	goto ah
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	goto e
a3:
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < cU {
		goto e
	}
	aa = 3
	goto n
a4:
	aF = 4
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	if cT < aF {
		aa = aF
		goto n
	}
	goto e
a5:
	aE = 5
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	if cS < aE {
		aa = aE
		goto n
	}
	goto e
a6:
	aI = -1
	goto a7
ai:
	aK = -1
	goto aj
ak:
	t = 0
a8:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = 0
	if ab == H {
		I = H
		goto o
	}
	if t < 0 {
		I = H
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cX <= t {
		I = H
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+t<<2)))
	I = cZ
o:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c0 != 1 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 4 < c1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
D:
	aL = t + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM == 0 {
		goto a9
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = c2
ba:
	if aL < aN {
		t = aL
		goto a8
	}
	goto al
a9:
	aN = -1
	goto ba
am:
	aP = -1
	goto an
ao:
	u = 0
bb:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	if ac == J {
		k = J
		goto p
	}
	if u < 0 {
		k = J
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c9 <= u {
		k = J
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da+u<<2)))
	k = db
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd == 1 {
		goto bc
	}
	if 0 < aQ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
q:
	aR = u + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS == 0 {
		goto bd
	}
	df = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = df
be:
	if aR < aT {
		u = aR
		goto bb
	}
	goto ap
bc:
	if aQ <= 2 {
		goto bf
	}
bg:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < de {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	goto q
bf:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	goto bg
bd:
	aT = -1
	goto be
aq:
	aV = -1
	goto ar
at:
	aW = l0 + 8
	goto au
av:
	if w == 0 {
		goto bh
	}
	dm = Fn14252(m, w, ae)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	af = w
bi:
	aX = v + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aY == 0 {
		goto bj
	}
	do = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = do
bk:
	if aX < aZ {
		v = aX
		w = af
		goto as
	}
	N = af
	goto h
bh:
	af = ae
	goto bi
bj:
	aZ = -1
	goto bk
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dt
	goto S
T:
	a2 = l0 + 8
	goto U
V:
	Q = 0
	goto g
v:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15843(m, d0, d1, 8974657, 1156)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Q = y
	goto g
W:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	dv = Fn14237(m, y, 129, a4, e+12)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto w
	}
	a5 = 524301
	a6 = 1257
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy != 0 {
		goto bl
	}
	a7 = 23347140
bm:
	a8 = Fn14121(m, a3, e+8, a7)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if a8 <= 0 {
		ag = a5
		ah = a6
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 == 0 {
		ag = a5
		ah = a6
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = Fn15064(m, dA, 0, e+4, a9, a8)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if 0 < dB {
		goto bn
	}
	ag = 111
	ah = 1261
E:
	Fn14959(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn14960(m, 8974657, ah, 8948415)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ba = 0
	Fn14961(m, 46, ag, ba, ba)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15841(m, dG, 8974657, 1266)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto w
bn:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15841(m, dI, 8974657, 1266)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto X
bl:
	a7 = 23347092
	goto bm
Y:
	Q = y
	goto g
Z:
	bb = -1
	goto aa
ac:
	bc = z + 1
	if l == 0 {
		goto bo
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = dR
bp:
	if bc < bd {
		z = bc
		goto ab
	}
	goto v
bo:
	bd = -1
	goto bp
O:
	d5 = Fn14230(m, C)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn15966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, aW, g, aX, aY, ag, ah, aZ, a0, O, a1, l, B, a2, a3 int32
	var a4, n, o, C, ai, P, aj, ak, a5, Q, h, a6, R, a7, al, am int32
	var p, q, r, D, a8, a9, ba, s, E, an, ao, ap, bb, S, i, bc int32
	var bd, be, bf, bg, bh, bi, bj, d, e, aq, bk, ar, bl, as, t, bm int32
	var bn, bo, bp, bq, j, br, T, at, u, F, bs, bt, bu, G, bv, bw int32
	var au, H, bx, by, bz, av, bA, bB, bC, bD, bE, U, bF, bG, aw, bH int32
	var ax, bI, bJ, ay, f, bK, bL, az, bM, bN, v, bO, aA, I, bP, bQ int32
	var J, bR, bS, bT, bU, bV, bW, aB, bX, bY, bZ, b0, aC, w, b1, aD int32
	var b2, b3, b4, b5, b6, b7, b8, b9, k, ca, K, cb, cc, cd, aE, ce int32
	var V, aF, W, cf, aG, aH, aI, cg, x, ch, aJ, X, ci, cj, ck, cl int32
	var y, c, cm, cn, co, aK, cp, cq, cr, cs, aL, ct, cu, cv, cw, aM int32
	var cx, cy, cz, Y, Z, cA, aN, cB, cC, cD, aO, aa, cE, ab, cF, ac int32
	var cG, cH, aP, ad, z, L, ae, cI, cJ, cK, cL, af, cM, A, aQ, aR int32
	var cN, aS, N int32
	var aT, aU, cO, cP int64
	_, _ = bV, b6
	aV = m.G0
	b = aV - 48
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn14623(m, l1, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g != 0 {
		goto x
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8983752, 412, 8474342)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 15, 105, O, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	N = O
g:
	m.G0 = b + 48
	return N
y:
	l = 0
z:
	B = 0
	if g == B {
		n = B
		goto h
	}
	if l < 0 {
		n = B
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2 <= l {
		n = B
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+l<<2)))
	n = a4
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	aj = 46
	ak = Fn27947(m, ai, aj)
	a = m.M
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a5 == aj {
		goto A
	}
	Q = P
B:
	h = Fn14623(m, l1, C)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if h != 0 {
		goto C
	}
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8983752, 328, 8937005)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn14961(m, 15, 105, 8879952, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
i:
	N = 0
	goto g
a:
	return 0
x:
	if g == 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = aY
E:
	if ag <= 0 {
		N = 1
		goto g
	}
	ah = b + 20
	goto y
D:
	ag = -1
	goto E
A:
	Q = ak
	goto B
b:
	if A < 0 {
		goto i
	}
	aQ = 1
	aR = l + aQ
	if g == 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = cN
G:
	if aR < aS {
		l = aR
		goto z
	}
	N = aQ
	goto g
d:
	ae = b + 16
	cI = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn15841(m, cI, 8984816, 282)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Fn15841(m, cK, 8984816, 283)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af != 0 {
		goto H
	}
I:
	Fn16460(m, af, 10122)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	A = L
	goto b
j:
	L = 0
	goto d
k:
	x = Fn16444(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if x != 0 {
		goto J
	}
K:
	if x == 0 {
		goto L
	}
	aJ = 0
	X = Fn15968(m, aJ, b+16, aJ, C, l1, x)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn16448(m, x)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if X <= 0 {
		L = X
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ck|cl == 0 {
		L = X
		goto d
	}
	y = b + 16
	c = Fn15762(m, o, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if c == 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if cu != 0 {
		goto N
	}
O:
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8984816, 362, 8805589)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aM = 0
	Fn14961(m, 15, 786690, aM, aM)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	z = 0
l:
	if z != 0 {
		A = z
		goto b
	}
	goto j
o:
	aI = Fn15852(m, aH, 8983752, 374)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	if aI == 0 {
		goto j
	}
	goto k
p:
	W = Fn15852(m, aF, 8983752, 369)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if V != 0 {
		goto P
	}
	aG = 0
Q:
	if aG != 0 {
		aH = V
		goto o
	}
	if W != 0 {
		goto k
	}
	goto j
R:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(ah))) = aU
	V = 0
	aF = R
	goto p
q:
	aE = 0
	Fn14961(m, 15, 786691, aE, aE)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	A = -1
	goto b
C:
	if Q != 0 {
		goto S
	}
	R = ai
T:
	if h == 0 {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	al = a7
V:
	if al <= 0 {
		goto R
	}
	am = 0
	p = am
	q = am
	r = R
W:
	D = 0
	if h == D {
		s = D
		goto m
	}
	if p < 0 {
		s = D
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 <= p {
		s = D
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+p<<2)))
	s = ba
m:
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = 46
	ap = Fn27947(m, an, ao)
	a = m.M
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bb == ao {
		goto X
	}
	S = 0
Y:
	if S != 0 {
		goto Z
	}
	i = an
aa:
	bc = Fn27948(m, i, 8392534)
	a = m.M
	if bc == 0 {
		goto ab
	}
	bd = Fn27948(m, i, 8936965)
	a = m.M
	if bd == 0 {
		goto ac
	}
	bg = Fn27948(m, i, 8828736)
	a = m.M
	if bg == 0 {
		goto ad
	}
	bh = Fn27948(m, i, 8787595)
	a = m.M
	if bh != 0 {
		d = q
		e = r
		goto e
	}
	bi = Fn15967(m, i, E, b+40)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto i
	}
	d = q
	e = r
e:
	aq = p + 1
	if h == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = bk
af:
	if aq < ar {
		p = aq
		q = d
		r = e
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	if e != 0 {
		V = d
		aF = e
		goto p
	}
	if d == 0 {
		goto k
	}
	aH = d
	goto o
S:
	R = Q + 1
	goto T
U:
	al = -1
	goto V
X:
	S = ap
	goto Y
Z:
	i = S + 1
	goto aa
ab:
	d = q
	e = E
	goto e
ac:
	be = Fn15967(m, i, E, b+44)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		d = q
		e = r
		goto e
	}
	goto i
ad:
	d = E
	e = r
	goto e
ae:
	ar = -1
	goto af
ag:
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = Fn15762(m, o, 16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if t != 0 {
		goto ah
	}
ai:
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8983752, 211, 8787581)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto q
aj:
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if j == 0 {
		goto r
	}
	if j == 0 {
		goto ak
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	T = br
al:
	if T <= 0 {
		goto r
	}
	at = 0
	u = at
am:
	F = 0
	if j == F {
		G = F
		goto n
	}
	if u < 0 {
		G = F
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= u {
		G = F
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+u<<2)))
	G = bu
n:
	bv = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bw = Fn27948(m, bv, e)
	a = m.M
	if bw == 0 {
		K = at
		goto f
	}
	au = u + 1
	if T != au {
		u = au
		goto am
	}
r:
	H = Fn15762(m, o, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if H == 0 {
		goto an
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(bC == 1) == 0 {
		U = 0
		goto s
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+36)))
	bE = bD & 254
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(bE)
	U = 1
s:
	if U == 0 {
		goto ao
	}
	aw = Fn15977(m, o, e, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aw != 0 {
		f = aw
		goto t
	}
	ax = Fn15979(m, o, e, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ax != 0 {
		f = ax
		goto t
	}
	if as != 0 {
		goto ap
	}
aq:
	if as != 0 {
		goto ar
	}
	ay = -1
as:
	A = ay
	goto b
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == 1 {
		goto aj
	}
	goto ai
f:
	A = K
	goto b
ak:
	T = -1
	goto al
an:
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	av = 0
	Fn14961(m, 15, 786691, av, av)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	U = 0
	goto s
ao:
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn14960(m, 8983752, 224, 8787581)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto q
t:
	if d != 0 {
		goto at
	}
au:
	v = Fn16444(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if v != 0 {
		goto av
	}
aw:
	if v == 0 {
		goto ax
	}
	aA = 0
	I = Fn15968(m, f, aA, aA, C, l1, v)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn16448(m, v)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if I == 1 {
		goto ay
	}
	if 0 < I {
		K = I
		goto f
	}
	k = I
c:
	Fn15975(m, f)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	K = k
	goto f
ap:
	Fn14946(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto aq
ar:
	ay = 0
	goto as
at:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn15841(m, bK, 8984816, 800)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = az
	if d == az {
		goto az
	}
	bM = Fn15852(m, d, 8984816, 804)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bM
az:
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 10120
	goto aw
ax:
	k = -1
	goto c
ay:
	J = 0
	bR = Fn15985(m, f, 1, J)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		k = J
		goto c
	}
	bT = Fn15983(m, f, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto aA
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB == f {
		goto u
	}
	bX = Fn15985(m, aB, 1, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15975(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	k = J
	goto c
aA:
	bV = Fn15984(m, f, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	k = J
	goto c
u:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aC == 0 {
		goto aB
	}
	aD = aC
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b3 = Fn16457(m, aD, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		K = 1
		goto f
	}
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b6 = Fn15984(m, b5, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15975(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	k = 0
	goto c
aB:
	w = Fn16444(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if w != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	if w == 0 {
		goto aD
	}
	aD = w
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 10117
	goto aF
P:
	aG = W
	goto Q
J:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 10120
	goto K
L:
	L = -1
	goto d
N:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if base.B2i32(cz == 1) == 0 {
		z = 0
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Y == 0 {
		goto aG
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Y != cB {
		goto aH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = Y + 10
	aa = Fn15746(m, cD, aO, 20, 8984816, 384)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aa == 0 {
		ad = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = aa
w:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = ab + cF*20
	cG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cG
	cO = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = cP
	cH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cH + aP
	ad = aP
v:
	z = ad
	goto l
M:
	Fn14959(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 15, 786691, aK, aK)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if cq == 0 {
		goto O
	}
	Fn14959(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14960(m, 8984816, 367, 8805589)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 15, 786691, aL, aL)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	z = 0
	goto l
aG:
	Z = Fn15744(m, 10, 20, 8984816, 375)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	aN = 0
	if Z == aN {
		ad = aN
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 10
	ab = Z
	goto w
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = cC
	goto w
H:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 10121
	goto I
F:
	aS = -1
	goto G
}
func Fn20070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aJ, b, aK, I, aL, Y, aM, g, aN, J, aO, aP, t, Z, aQ, k int32
	var aa, p, u, aR, aS, aT, aU, aV, aW, ab, aX, aY, aZ, a0, a1, a2 int32
	var z, K, A, q, B, ac, a3, ad, L, ae, N, af, h, a4, ag, a5 int32
	var a6, a7, a8, ah, a9, ba, bb, O, bc, ai, aj, bd, be, bf, P, Q int32
	var R, ak, al, am, an, l, n, f, S, d, bg, ao, bh, bi, ap, aq int32
	var ar, bj, i, C, as, at, bk, bl, au, bm, bn, bo, av, bp, aw, ax int32
	var bq, br, bs, v, bt, bu, ay, bv, bw, bx, by, bz, bA, bB, bC, az int32
	var bD, aA, bE, c, bF, bG, bH, bI, D, bJ, bK, aB, T, aC, aD, w int32
	var bL, bM, bN, bO, bP, bQ, aE, bR, bS, bT, bU, bV, bW, E, x, F int32
	var r, bX, G, bY, bZ, b0, b1, aF, b2, o, y, U, H, V, W, aG int32
	var j, s, aH, b3, e int32
	var b4, aI, X, b5 int64
	_ = bm
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(I)+24)))
	if uint32(aL) <= uint32(aK) {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20012(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(I)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(aP-t) < uint32(J-aO) {
		goto s
	}
	if uint32(l1) < uint32(t) {
		goto t
	}
	A = 0
	q = l2
	B = l1 - t
	ac = l3
u:
	if A != 0 {
		j = A
		s = q
		goto d
	}
	if q == 0 {
		j = A
		s = q
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	L = *(*int32)(unsafe.Add(a, uint32(J+ad)))
	ae = 8
	N = int32(uint32((L^base.I32_rotr(L, int32(16)))&-16711936)>>(uint(ae)%32)) ^ base.I32_rotr(L, ae)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	af = 4
	h = a3 - af
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a4&af == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = base.I32_div_u_s(B, h)
	Q = *(*int32)(unsafe.Add(a, uint32(bf+P<<2)))
	if Q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	ak = P
	al = Q
	am = B - P*h
w:
	if l4 != 0 {
		goto x
	}
	an = 2
y:
	l = q
	n = al
	f = am
	S = ak << 2
	d = ac
z:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if uint32(bg) < uint32(n) {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = bi + S
	*(*int32)(unsafe.Add(a, uint32(ap))) = n
	if uint32(h) <= uint32(f) {
		goto B
	}
	if uint32(h) < uint32(l+f) {
		goto C
	}
	i = l
D:
	if l4|f != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(C)+64))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+228))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(C)+232))
	if au != 0 {
		goto E
	}
	aw = as
	ax = at
F:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br&32768 == 0 {
		goto c
	}
	v = d - 4
	if uint32(v) < uint32(l3) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+64))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+36)))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int64) int32)(m, ay, v, i+4, b5*base.I64_extend_i32_u(n-1))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz | (bA<<16 | bB<<24 | bC<<8)
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	o = bx
	y = 0
e:
	U = l - i
	if U == 0 {
		e = o
		goto b
	}
	if o != 0 {
		j = o
		s = U
		goto d
	}
	H = U
	V = y
	W = i + d
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG != 0 {
		l = H
		n = aG
		f = V
		S = S + 4
		d = W
		goto z
	}
	j = 0
	s = H
d:
	if j != 0 {
		e = j
		goto b
	}
	if s == 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78548
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	aH = 11
	Fn19851(m, aH, 9005116, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = aH
b:
	m.G0 = b + 96
	return e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 78370
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	Y = 11
	Fn19851(m, Y, 9005116, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		e = Y
		goto b
	}
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78385
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	Z = 11
	Fn19851(m, Z, 9005116, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = Z
	goto b
t:
	if uint32(t) < uint32(l1+l2) {
		goto G
	}
	k = l2
H:
	aa = l1 + J
	if l4 != 0 {
		goto I
	}
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, l3, aa, k)
f:
	K = 0
j:
	A = K
	q = l2 - k
	B = 0
	ac = l3 + k
	goto u
G:
	k = t - l1
	goto H
I:
	p = *(*int32)(unsafe.Add(a, uint32(I)+72))
	u = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if aR&4 == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(aS) < uint32(aT) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if aU == 0 {
		goto J
	}
	aV = Fn19946(m, p)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = aV
l:
	if z != 0 {
		K = z
		goto j
	}
J:
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, aa, l3, k)
	goto f
k:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if ab != 0 {
		K = ab
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+156))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+168))
	if uint32(aY) < uint32(aX) {
		goto K
	}
	a1 = Fn19948(m, p)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = a1
	goto l
K:
	aZ = Fn19947(m, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = aZ
	goto l
h:
	R = 0
	if N == R {
		j = R
		s = q
		goto d
	}
	ak = R
	al = N
	am = B
	goto w
v:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	aI = base.I64_extend_i32_u(h)
	X = base.I64_div_s(b4+(aI+(base.I64_extend_i32_u(ad)^-1)), aI)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[247]))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(a6) < X<<2 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = a8
L:
	aj = base.I32_wrap_i64(X) << 2
	if aj != 0 {
		goto M
	}
N:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	be = bd | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(be)
	goto h
m:
	ah = *(*int32)(unsafe.Add(a, _consts[248]))
	if ah == 0 {
		goto O
	}
	a9 = m.T0[ah].(func(*base.Module, int32) int32)(m, 413)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		e = 7
		goto b
	}
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = Fn19865(m, bb, X<<3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if O != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
		ai = O
		goto L
	}
	e = 7
	goto b
M:
	base.MemoryFill(m, ai, int32(0), aj)
	goto N
x:
	an = 0
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 78458
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	ao = 11
	Fn19851(m, ao, 9005116, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = ao
	goto b
B:
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if aq != 0 {
		goto P
	}
	ar = Fn20214(m, g, n, 0, b+88)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ar != 0 {
		j = ar
		s = l
		goto d
	}
	H = l
	V = f - h
	W = d
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	H = l
	V = f - h
	W = d
	goto i
C:
	i = h - f
	goto D
c:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*int32)(unsafe.Add(a, uint32(az)+220))
	aA = m.T0[bD].(func(*base.Module, int32, int32, int32, int32) int32)(m, az, n, b+92, an)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aA != 0 {
		o = aA
		y = f
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l4 == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bF == 1 {
		goto Q
	}
R:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bI&32 == 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(D)+128))
	*(*int32)(unsafe.Add(a, uint32(D)+128)) = bK - 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 78528
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	aF = 11
	Fn19851(m, aF, 9005116, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = aF
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bm = Fn20187(m, au, n, b+92)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bo != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = av
	ax = bp
	goto F
S:
	Fn19910(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto T
n:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = int32(uint32((T^base.I32_rotr(T, int32(16)))&-16711936)>>(uint(aC)%32)) ^ base.I32_rotr(T, aC)
	aD = f + aB + 4
	if l4 != 0 {
		goto U
	}
	if i == 0 {
		goto g
	}
	base.MemoryCopy(m, d, aD, i)
g:
	x = 0
o:
	F = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == F {
		o = x
		y = F
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if bX&32 != 0 {
		goto V
	}
	Fn19910(m, r)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	o = x
	y = F
	goto e
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bH == 0 {
		goto n
	}
	goto R
U:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bL&4 == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bM) < uint32(bN) {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if bO == 0 {
		goto W
	}
	bP = Fn19946(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	E = bP
q:
	if E != 0 {
		x = E
		goto o
	}
W:
	if i == 0 {
		goto g
	}
	base.MemoryCopy(m, aD, d, i)
	goto g
p:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if aE != 0 {
		x = aE
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)+156))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if uint32(bS) < uint32(bR) {
		goto X
	}
	bV = Fn19948(m, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = bV
	goto q
X:
	bT = Fn19947(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	E = bT
	goto q
V:
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+128)) = bZ - 1
	o = x
	y = F
	goto e
}
func Fn20100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ay, az, J, K, w, L, N, O, n, o, aA, aB, P, Q, R int32
	var S, T, U, V, p, aC, aD, x, y, z, W, aE, aF, X, Y, d int32
	var q, h, A, aG, aH, aI, r, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, Z, aa, B, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, ab, s, ac, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var ad, bi, bj, bk, t, bl, bm, bn, bo, bp, C, bq, br, bs, D, bt int32
	var bu, ae, bv, b, bw, i, af, E, ag, bx, j, by, ah, bz, F, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ai, bL, aj, ak, al, am int32
	var c, k, an, bM, bN, f, ao, l, G, ap, aq, bO, bP, bQ, g, ar int32
	var u, H, as, I, at, e, bR int32
	var au, av, aw, ax int64
	_, _, _, _, _, _, _, _, _ = aP, aR, a0, a2, ba, bc, br, bE, bG
	v = 0
	ay = m.G0
	m.G0 = ay - 32
	az = m.G0
	if az < v {
		goto j
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J == 0 {
		goto k
	}
	K = J
	w = l1 + 1
	L = v
l:
	N = (L + K&223) * -1640531535
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != 0 {
		K = O
		w = w + 1
		L = N
		goto l
	}
	n = N
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto n
	}
	Q = l0 + 4
	R = l0 + 8
o:
	S = 25702500
	T = *(*int32)(unsafe.Add(a, uint32(Q)))
	if T == 0 {
		d = S
		goto d
	}
	U = R
	V = T
p:
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if n != aC {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = aD
	y = l1
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z == W {
		goto r
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[249]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[249]))))
	if aE != aF {
		goto h
	}
s:
	X = 1
	x = x + X
	y = y + X
	goto q
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bR = m.G0
	m.G0 = bR + 32
	return e
k:
	n = v
	goto m
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = base.I32_rem_u_s(n, aA)
	P = o + aB<<3
	Q = P
	R = P + 4
	goto o
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q != 0 {
		goto t
	}
	if l2 != 0 {
		goto u
	}
v:
	as = 0
w:
	e = as
	goto b
x:
	d = S
	goto d
h:
	Y = V - 1
	if Y != 0 {
		U = p
		V = Y
		goto p
	}
	goto x
r:
	if z != 0 {
		goto s
	}
	d = p
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	e = at
	goto b
t:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
		e = q
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
B:
	if h != 0 {
		goto C
	}
D:
	if o != 0 {
		goto E
	}
F:
	aL = *(*int32)(unsafe.Add(a, _consts[250]))
	if aL != 0 {
		goto G
	}
H:
	aT = *(*int32)(unsafe.Add(a, _consts[251]))
	m.T0[aT].(func(*base.Module, int32))(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = aV - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	if Z != 0 {
		as = q
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto I
	}
J:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	if aa != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = q
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = base.I32_rem_u_s(aG, aH)
	r = o + aI<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == aJ {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aK - 1
	goto F
M:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	goto N
G:
	aM = *(*int32)(unsafe.Add(a, _consts[247]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		aP = 25702016
		aQ = *(*int32)(unsafe.Add(a, _consts[252]))
		*(*int32)(unsafe.Add(a, _consts[252])) = aQ - aN
		aR = 25702052
		aS = *(*int32)(unsafe.Add(a, _consts[253]))
		*(*int32)(unsafe.Add(a, _consts[253])) = aS - 1
		goto H
	}
a:
	return 0
I:
	aW = *(*int32)(unsafe.Add(a, _consts[250]))
	if aW != 0 {
		goto O
	}
P:
	a4 = *(*int32)(unsafe.Add(a, _consts[251]))
	m.T0[a4].(func(*base.Module, int32))(m, B)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto J
O:
	aX = *(*int32)(unsafe.Add(a, _consts[247]))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 25702016
	a1 = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, _consts[252])) = a1 - aY
	a2 = 25702052
	a3 = *(*int32)(unsafe.Add(a, _consts[253]))
	*(*int32)(unsafe.Add(a, _consts[253])) = a3 - 1
	goto P
K:
	s = aa
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = *(*int32)(unsafe.Add(a, _consts[250]))
	if a6 != 0 {
		goto R
	}
S:
	be = *(*int32)(unsafe.Add(a, _consts[251]))
	m.T0[be].(func(*base.Module, int32))(m, s)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ac != 0 {
		s = ac
		goto Q
	}
	goto L
R:
	a7 = *(*int32)(unsafe.Add(a, _consts[247]))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 25702016
	bb = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, _consts[252])) = bb - a8
	bc = 25702052
	bd = *(*int32)(unsafe.Add(a, _consts[253]))
	*(*int32)(unsafe.Add(a, _consts[253])) = bd - 1
	goto S
u:
	bg = *(*int32)(unsafe.Add(a, _consts[250]))
	if bg != 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, _consts[254]))
	ae = m.T0[bu].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ae != 0 {
		b = ae
		goto f
	}
	e = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if uint32(i) < 5 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(i) <= uint32(af<<1) {
		goto c
	}
	if 1024 < uint32(i*24) {
		goto U
	}
	E = i * 3
V:
	if E == af {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[255]))
	if ag != 0 {
		goto W
	}
X:
	j = Fn19863(m, base.I64_extend_i32_u(E<<3))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[256]))
	if ah != 0 {
		goto Y
	}
Z:
	if j == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	bK = *(*int32)(unsafe.Add(a, _consts[247]))
	ai = m.T0[bK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aj = int32(uint32(ai) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	ak = ai & -8
	if ak != 0 {
		goto ac
	}
ad:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	if al == am {
		goto c
	}
	c = al
	k = 0
ae:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = base.I32_rem_u_s(bM, aj)
	f = j + bN<<3
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == 0 {
		goto af
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if G != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
ah:
	ap = c
ai:
	if an != 0 {
		c = an
		k = ap
		goto ae
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = base.I32_rem_u_s(bO, bP)
	g = aq + bQ<<3
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		goto aj
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if H != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
al:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b
	goto v
T:
	bh = *(*int32)(unsafe.Add(a, _consts[257]))
	ad = m.T0[bh].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[258]))
	if uint32(bj) <= 19 {
		goto am
	}
an:
	au = *(*int64)(unsafe.Add(a, _consts[259]))
	if au <= 0 {
		goto g
	}
	av = base.I64_extend_i32_s(ad)
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[252])))
	if au-av <= aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[260])) = 0
g:
	bk = *(*int32)(unsafe.Add(a, _consts[254]))
	t = m.T0[bk].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if t == 0 {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, _consts[247]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[252]))
	C = bn + bp
	*(*int32)(unsafe.Add(a, _consts[252])) = C
	bq = *(*int32)(unsafe.Add(a, _consts[261]))
	if uint32(bq) < uint32(C) {
		goto aq
	}
ar:
	br = 25702052
	bs = *(*int32)(unsafe.Add(a, _consts[253]))
	D = bs + 1
	*(*int32)(unsafe.Add(a, _consts[253])) = D
	bt = *(*int32)(unsafe.Add(a, _consts[262]))
	if uint32(D) <= uint32(bt) {
		b = t
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[262])) = D
	b = t
	goto f
am:
	*(*int32)(unsafe.Add(a, _consts[258])) = 20
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[260])) = 1
	ax = *(*int64)(unsafe.Add(a, _consts[263]))
	if ax == 0 {
		goto g
	}
	if aw < ax-av {
		goto g
	}
	e = l2
	goto b
ap:
	e = l2
	goto b
aq:
	*(*int32)(unsafe.Add(a, _consts[261])) = C
	goto ar
U:
	E = 128
	goto V
W:
	m.T0[ag].(func(*base.Module))(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto X
Y:
	m.T0[ah].(func(*base.Module))(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto Z
aa:
	bA = *(*int32)(unsafe.Add(a, _consts[250]))
	if bA != 0 {
		goto as
	}
at:
	bI = *(*int32)(unsafe.Add(a, _consts[251]))
	m.T0[bI].(func(*base.Module, int32))(m, F)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto ab
as:
	bB = *(*int32)(unsafe.Add(a, _consts[247]))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 25702016
	bF = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, _consts[252])) = bF - bC
	bG = 25702052
	bH = *(*int32)(unsafe.Add(a, _consts[253]))
	*(*int32)(unsafe.Add(a, _consts[253])) = bH - 1
	goto at
ac:
	base.MemoryFill(m, j, int32(0), ak)
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto ah
af:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto i
ag:
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	ap = k
	goto ai
au:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	goto av
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(H))) = b
	goto al
y:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b
	goto z
}
func Fn20267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, b, h, v, D, w, ax, ay, c, E, i, F, az, j, G, H int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, I, J, p, K, aJ, L, N int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, O, aS, x, y, aT, aU, aV, aW int32
	var aX, P, aY, aZ, a0, Q, a1, R, S, z, k, a2, T, a3, A, a4 int32
	var a5, a6, a7, a8, a9, U, f, ba, bb, bc, bd, V, g, l, be, bf int32
	var bg, bh, bi, bj, W, bk, bl, bm, bn, bo, bp, q, bq, br, bs, bt int32
	var bu, bv, X, bw, bx, Y, by, e, bz, Z, bA, bB, bC, bD, aa, ab int32
	var bE, bF, ac, ad, bG, bH, ae, bI, bJ, bK, af, bL, ag, bM, bN, bO int32
	var ah, bP, ai, bQ, bR, bS, bT, aj, bU, bV, bW, bX, ak, bY, bZ, b0 int32
	var n, b1, r, b2, b3, b4, b5, al, s, am, an, B, ao, o, b6, t int32
	var b7, b8, b9, ca, u, C, ap, cb, aq, cc, cd, ar, ce, as, cf, cg int32
	var ch, at, au, ci, av, cj, d int32
	var ck, cl int64
	aw = m.G0
	b = aw - 112
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if uint32(E) <= uint32(i) {
		goto p
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+64))
	H = G + i<<1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aE < 0 {
		goto q
	}
	I = E
	J = G
r:
	p = aD + (aA<<8|aB)&aC
	if uint32(p) < uint32(J+I&65535) {
		goto s
	}
	L = 0
	N = l1 & 2
	if N == L {
		x = L
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aK == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)+40))
	aQ = base.I32_div_u_s(aP<<1, int32(3))
	if aQ < aL+aN+2 {
		goto g
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if aR != 1 {
		x = 1
		goto f
	}
g:
	O = Fn20212(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if O != 0 {
		d = O
		goto b
	}
	x = 0
f:
	y = l0 + 116
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aT != 0 {
		goto h
	}
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aW = aV & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aX != 0 {
		goto c
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if P == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if aZ == 0 {
		goto c
	}
	a0 = P - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(a0)
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if R&32 == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if S != 0 {
		goto t
	}
u:
	a3 = R & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a3)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a5 != 0 {
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if a6 == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if U != 0 {
		goto w
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if be&4 == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(bf) < uint32(bg) {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if bh == 0 {
		goto x
	}
	bi = Fn19946(m, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	q = bi
k:
	if q != 0 {
		d = q
		goto b
	}
x:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[bq].(func(*base.Module, int32, int32, int32))(m, c, p, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	if bs != bt {
		goto y
	}
	X = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+98)))
	Fn20301(m, c, i, bw, b+108)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		d = Y
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if by == 0 {
		goto A
	}
B:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	if bX<<1 < bV*3 {
		goto C
	}
D:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j < bZ {
		goto E
	}
F:
	if x != 0 {
		goto G
	}
	as = Fn20272(m, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if N != 0 {
		goto H
	}
I:
	if as != 16 {
		goto J
	}
	at = 0
K:
	d = at
b:
	m.G0 = b + 112
	return d
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 83103
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	av = 11
	Fn19851(m, av, 9005116, b+32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = av
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 83090
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	au = 11
	Fn19851(m, au, 9005116, b - -64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = au
	goto b
n:
	if uint32(D) < 3 {
		goto M
	}
	w = Fn20073(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		d = w
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ay != 0 {
		d = 0
		goto b
	}
	goto o
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 83099
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	F = 11
	Fn19851(m, F, 9005116, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = F
	goto b
q:
	aF = Fn20299(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	I = aI
	J = aH
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 83106
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	K = 11
	Fn19851(m, K, 9005116, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = K
	goto b
c:
	Q = Fn20270(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if Q != 0 {
		d = Q
		goto b
	}
	goto h
l:
	A = Fn19968(m, k, z, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A != 0 {
		d = A
		goto b
	}
	goto i
t:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = S
N:
	if l0 != k {
		goto O
	}
P:
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		k = T
		goto N
	}
	if l0 == 0 {
		goto v
	}
	goto u
O:
	if z == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if a2 == z {
		goto l
	}
	goto P
w:
	f = U
Q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ba&16 == 0 {
		goto e
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if bc != a7 {
		goto e
	}
	cl = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if cl != ck {
		goto e
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bd)
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if V != 0 {
		f = V
		goto Q
	}
	goto d
j:
	W = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if W != 0 {
		d = W
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+156))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if uint32(bl) < uint32(bk) {
		goto R
	}
	bo = Fn19948(m, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	q = bo
	goto k
R:
	bm = Fn19947(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	q = bm
	goto k
y:
	bu = Fn20300(m, c, p, b+80)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	X = bu
	goto z
A:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bz < 0 {
		goto S
	}
T:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	aa = 1
	ab = bC + bD<<(uint(aa)%32)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ab-2))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ab-aa))))
	ac = bB & (bE<<8 | bF)
	if uint32(ac) <= 3 {
		goto U
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j < bH-1 {
		goto V
	}
	ae = y
W:
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+56))
	af = bK + ac
	bL = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ag = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ah = Fn19956(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if ah == 0 {
		goto X
	}
Y:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	Fn20301(m, e, bS-1, ag, b+108)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		d = aj
		goto b
	}
	goto B
S:
	Z = Fn20299(m, e)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if Z != 0 {
		d = Z
		goto b
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83197
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	ad = 11
	Fn19851(m, ad, 9005116, b+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = ad
	goto b
V:
	ae = l0 + j<<2 + 124
	goto W
X:
	ai = 4
	bQ = Fn20305(m, c, i, af-ai, ag+ai, bN, bJ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	goto Y
C:
	ak = Fn20304(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if ak != 0 {
		d = ak
		goto b
	}
	goto D
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if b1&32 != 0 {
		goto Z
	}
	Fn19910(m, n)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
aa:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	al = b5 - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(al)
	s = base.I32_extend8_s(al)
	if j < s {
		goto ab
	}
	ap = s
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+ap<<2+120)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cb
	aq = Fn20304(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aq != 0 {
		d = aq
		goto b
	}
	goto F
Z:
	r = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+144))
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+128))
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = b3 - 1
	goto aa
ab:
	am = s
	an = s
ad:
	B = an - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(B)
	ao = *(*int32)(unsafe.Add(a, uint32(l0+120+am<<2)))
	if ao == 0 {
		u = B
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if b6&32 != 0 {
		goto ae
	}
	Fn19910(m, o)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = ca
m:
	C = base.I32_extend8_s(u)
	if j < C {
		am = C
		an = u
		goto ad
	}
	ap = C
	goto ac
ae:
	t = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+144))
	*(*int32)(unsafe.Add(a, uint32(t)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int32)(unsafe.Add(a, uint32(t)+128)) = b8 - 1
	u = B
	goto m
G:
	cd = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cd)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if !(uint32(ar) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	ce = ar - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(ce)
	d = 0
	goto b
H:
	Fn20213(m, l0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ch)
	goto I
J:
	at = as
	goto K
}
func Fn20468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bd, o, b, be, bf, ab, bg, ac, bh, bi, ad, ae, bj, B, af, C int32
	var D, bk, bl, bm, ag, bn, ah, bo, bp, bq, br, bs, bt, E, bu, ai int32
	var bv, bw, aj, bx, by, bz, ak, bA, bB, al, bC, bD, bE, bF, bG, p int32
	var d, am, q, c, bH, an, F, bI, r, s, t, ao, ap, bJ, aq, ar int32
	var as, bK, at, au, bL, l, av, aw, u, bM, G, H, I, ax, bN, bO int32
	var ay, v, J, az, bP, bQ, aA, aB, K, aC, aD, aE, L, aF, bR, bS int32
	var aG, aH, aI, aJ, aK, aL, aM, w, bT, bU, N, O, P, aN, bV, bW int32
	var aO, aP, Q, aQ, aR, n, aS, aT, bX, bY, R, aU, aV, bZ, e, aW int32
	var f, aX, S, b0, b1, b2, T, b3, b4, b5, b6, b7, aY, b8, b9, ca int32
	var cb, cc, aZ, cd, g, U, ce, a0, cf, cg, ch, x, y, ci, a1, cj int32
	var ck, V, a2, a3, cl, h, a4, i, a5, W, cm, cn, co, X, cp, cq int32
	var cr, cs, ct, a6, cu, cv, cw, cx, cy, a7, cz, j, Y, cA, a8, cB int32
	var cC, cD, z, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, a9, cW, cX, cY, cZ, c0, ba, c1, k, Z, c2 int32
	var aa, c3, c4, c5, A, c6, bb, c7 int32
	var bc int64
	_, _, _, _, _, _, _ = b0, cf, cm, cB, cP, cR, c3
	bd = m.G0
	o = bd - 16
	m.G0 = o
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if be != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(bg)
	ac = l0 + 4
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+78)))
	if bi&1 == 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 2 <= B {
		goto u
	}
v:
	if bh&1 == 0 {
		goto w
	}
x:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if bp == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq | 16
h:
	if l1 == 0 {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bw != 0 {
		goto i
	}
	aj = Fn20480(m, b, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 <= aj {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bz != 0 {
		goto i
	}
	p = l1
	d = 0
j:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if am == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = Fn19876(m, b, base.I64_extend_i32_u(q)+1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if q != 0 {
		goto A
	}
B:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(an)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(F)+uint32(_consts[264]))))
	if bI < an {
		goto C
	}
D:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if at < au {
		goto E
	}
F:
	n = 0
G:
	if n != 0 {
		goto H
	}
	y = Fn20045(m, l0, 0, c, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if a1 == 0 {
		goto I
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	V = ck + 12
	a2 = -1
J:
	a3 = a2 + 1
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if cl != a1 {
		V = V + 16
		a2 = a3
		goto J
	}
	h = a3
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a4 != 0 {
		goto L
	}
	i = l0
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	W = int32(1) << (uint(h) % 32)
	if a5&W != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = int32(int64(W) | int64(a5))
	if h != 1 {
		goto k
	}
	cm = Fn19935(m, i)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
k:
	co = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = int32(int64(co) | int64(W))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = X + 3
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn20625(m, l0, h, X, cp, 8715025)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20626(m, l0, y, 0, X, cr+1, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a6 == 0 {
		goto N
	}
	j = a6
O:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if cA <= Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = Y + 1
	cD = *(*int32)(unsafe.Add(a, uint32(j)+104))
	z = cD + Y*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z))) = 152
c:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(cE) <= uint32(c) {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(cF) <= uint32(c) {
		goto Q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(cH) {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
b:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if cV != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9 == 0 {
		goto R
	}
	k = a9
S:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if c2 <= Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = Z + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+104))
	A = c5 + Z*20
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = bc
	c6 = 168
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(c6)
	*(*int64)(unsafe.Add(a, uint32(A)+9)) = bc
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
d:
	m.G0 = o + 16
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c7 + 1
	goto d
s:
	ad = 0
	ae = Fn20054(m, b, ad, ac, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ae != 0 {
		bb = ae
		goto m
	}
	goto t
a:
	return
u:
	af = 4
	C = B<<(uint(af)%32) - af
	D = B + 1
U:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+C)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+78)))
	if bm&1 == 0 {
		goto V
	}
W:
	ah = D - 1
	if 2 < uint32(ah) {
		C = C - 16
		D = ah
		goto U
	}
	goto v
V:
	ag = Fn20054(m, b, D-2, ac, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ag != 0 {
		bb = ag
		goto m
	}
	goto W
w:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo & -2
	goto x
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if br <= 0 {
		goto b
	}
	Fn20624(m, l0, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bt < 3 {
		goto b
	}
	E = 2
X:
	Fn20624(m, l0, E)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ai = E + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai < bv {
		E = ai
		goto X
	}
	goto b
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+181)))
	if bA != 0 {
		goto Y
	}
	al = Fn20480(m, ak, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if al < 0 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bE == 0 {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+al<<4)))
	p = l2
	d = bG
	goto j
z:
	Fn20624(m, l0, aj)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
Y:
	Fn19917(m, l0, 8801117, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	Fn19917(m, l0, 9029876, o)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
aa:
	p = l2
	d = 0
	goto j
A:
	base.MemoryCopy(m, c, am, q)
	goto B
C:
	if F == 91 {
		goto ab
	}
	r = F
ac:
	s = 1
	t = c
ad:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	if r == ao {
		goto ae
	}
	aq = ao
	ar = s
af:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aq)
	as = 1
	s = ar + as
	t = t + as
	goto ad
ab:
	r = 93
	goto ac
ag:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bK)
	goto D
ae:
	ap = s + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+ap))))
	if r != bJ {
		goto ag
	}
	aq = r
	ar = ap
	goto af
E:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = at
ah:
	av = base.B2i32(uint32(l) < 2)
	aw = bL + (l^av)<<4
	u = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if d == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = bM
	H = d
ai:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == ax {
		goto aj
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[249]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[249]))))
	if bN != bO {
		goto ak
	}
al:
	ay = 1
	G = G + ay
	H = H + ay
	goto ai
f:
	aR = l + 1
	if aR != au {
		l = aR
		goto ah
	}
	goto F
e:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA == 0 {
		goto am
	}
	aB = aA
	K = c + 1
	aC = 0
an:
	aD = (aC + aB&223) * -1640531535
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aE != 0 {
		aB = aE
		K = K + 1
		aC = aD
		goto an
	}
	L = aD
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if aF != 0 {
		goto ap
	}
	aH = u + 28
	aI = u + 32
aq:
	aJ = 25702500
	aK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aK == 0 {
		Q = aJ
		goto g
	}
	aL = aI
	aM = aK
ar:
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if L != bT {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	N = bU
	O = c
as:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P == aN {
		goto at
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[249]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[249]))))
	if bV != bW {
		goto n
	}
au:
	aO = 1
	N = N + aO
	O = O + aO
	goto as
ak:
	if av != l {
		goto f
	}
	v = 0
av:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[265]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v+d))))
	if J == az {
		goto aw
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[249]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[249]))))
	if bP != bQ {
		goto f
	}
ax:
	v = v + 1
	goto av
aj:
	if I != 0 {
		goto al
	}
	goto e
aw:
	if J != 0 {
		goto ax
	}
	goto e
am:
	L = 0
	goto ao
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bS = base.I32_rem_u_s(L, bR)
	aG = aF + bS<<3
	aH = aG
	aI = aG + 4
	goto aq
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aQ != 0 {
		n = aQ
		goto G
	}
	goto f
ay:
	Q = aJ
	goto g
n:
	aP = aM - 1
	if aP != 0 {
		aL = w
		aM = aP
		goto ar
	}
	goto ay
at:
	if P != 0 {
		goto au
	}
	Q = w
	goto g
H:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	if aT == 0 {
		goto az
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	R = bY + 12
	aU = -1
aA:
	aV = aU + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if bZ != aT {
		R = R + 16
		aU = aV
		goto aA
	}
	e = aV
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aW != 0 {
		goto aC
	}
	f = l0
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+92))
	S = int32(1) << (uint(e) % 32)
	if aX&S != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = int32(int64(S) | int64(aX))
	if e != 1 {
		goto o
	}
	b0 = Fn19935(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = int32(int64(b2) | int64(S))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = T + 3
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn20625(m, l0, e, T, b3, 8420719)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20626(m, l0, aS, n, T, b5+1, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aY == 0 {
		goto aE
	}
	g = aY
aF:
	U = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if ce <= U {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = U + 1
	ch = *(*int32)(unsafe.Add(a, uint32(g)+104))
	x = ch + U*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x))) = 152
	goto c
az:
	e = -32768
	goto aB
aC:
	f = aW
	goto aD
aE:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b8 != 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+80)))
	if ca&8 != 0 {
		goto p
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cc = cb | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cc)
p:
	aZ = Fn20048(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aZ == 0 {
		goto c
	}
	g = aZ
	goto aF
aG:
	a0 = 0
	cf = Fn20060(m, g, 152, e, a0, a0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto c
I:
	h = -32768
	goto K
L:
	i = a4
	goto M
N:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cu != 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+80)))
	if cw&8 != 0 {
		goto q
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cy = cx | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cy)
q:
	a7 = Fn20048(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	j = a7
	goto O
P:
	a8 = 0
	cB = Fn20060(m, j, 152, h, a8, a8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
l:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if cJ != 0 {
		goto aH
	}
	cL = *(*int32)(unsafe.Add(a, _consts[250]))
	if cL != 0 {
		goto aI
	}
aJ:
	cT = *(*int32)(unsafe.Add(a, _consts[251]))
	m.T0[cT].(func(*base.Module, int32))(m, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
aH:
	Fn19856(m, b, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
aI:
	cM = *(*int32)(unsafe.Add(a, _consts[247]))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 25702016
	cQ = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, _consts[252])) = cQ - cN
	cR = 25702052
	cS = *(*int32)(unsafe.Add(a, _consts[253]))
	*(*int32)(unsafe.Add(a, _consts[253])) = cS - 1
	goto aJ
R:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cW != 0 {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+80)))
	if cY&8 != 0 {
		goto r
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c0 = cZ | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c0)
r:
	ba = Fn20048(m, l0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if ba == 0 {
		goto d
	}
	k = ba
	goto S
T:
	aa = 0
	c3 = Fn20060(m, k, 168, aa, aa, aa)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20712(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var ag, ct, c, cu, cv, aS, cw, aT, cx, aU, bJ, bK, bL, cy, n, f int32
	var ah, y, E, F, q, G, H, I, J, K, L, N, O, cz, aV, bM int32
	var bN, P, b, aW, bO, Q, bP, d, z, R, r, aX, S, s, t, T int32
	var A, B, U, ai, cA, cB, cC, bQ, cD, cE, bR, cF, cG, cH, cI, cJ int32
	var cK, cL, aY, cM, cN, aj, V, bS, aZ, bT, a0, bU, a1, a2, k, a3 int32
	var g, a4, h, cO, cP, u, i, j, cQ, cR, o, W, C, bV, a5, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, l, b5, a6, a7, a8, ak, a9, al int32
	var b6, ba, X, am, bb, b7, b8, bc, cS, an, b9, ca, cb, cc, bd, ao int32
	var cd, ce, ap, aq, cf, cT, be, cg, ch, ci, cj, ck, cU, D, ar, cV int32
	var v, cl, cm, bf, as, at, bg, au, av, aw, ax, ay, az, bh, aA, aB int32
	var aC, aD, aE, aF, aG, aH, cn, aI, bi, Y, e, Z, bj, aJ, bk, aa int32
	var bl, bm, bn, bo, bp, aK, cW, cX, co, cp, ab, bq, cY, cZ, c0, br int32
	var c1, aL, bs, ac, bt, ad, bu, bv, bw, bx, by, bz, bA, bB, aM, bC int32
	var bD, bE, cq, aN, aO int32
	var w, ae, af, c2, c3, c4, c5, c6, p, x, c7, c8, aP, c9, cr, aQ int64
	var aR, bF, bG, cs, da, bH, bI int64
	ag = 0
	w = 0
	ct = m.G0
	c = ct - 608
	m.G0 = c
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = w
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	aT = cv + cw*48
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+20)))
	if cx&16 != 0 {
		aN = c
		aO = ag
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if bJ <= 0 {
		aN = c
		aO = ag
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	bL = 8
	cy = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	n = l0
	ae = l1
	af = l2
	f = c
	ah = ag
	y = aS
	E = ag
	F = c + 120
	q = bK
	G = aU
	H = aS + 24
	I = c + bL
	J = c - -64
	K = bK + bJ*48
	L = aT + bL
	N = cy
	O = c + 130
l:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+13)))
	if cz&2 == 0 {
		goto m
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c3 = *(*int64)(unsafe.Add(a, uint32(aV)+416))
	if c2&c3 == 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	c4 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+168)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = c6
	bN = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = f + 56
	if bM <= 0 {
		goto o
	}
	P = n
	p = ae
	x = af
	b = f
	aW = ah
	bO = 0
	Q = y
	bP = E
	d = F
	z = bN
	R = q
	r = G
	aX = 1
	S = H
	s = I
	t = J
	T = K
	A = L
	B = N
	U = O
	ai = bN + bM*48
p:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+13)))
	if cA&4 != 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if cC != B {
		as = P
		aQ = p
		aR = x
		at = b
		bg = aW
		au = bO
		av = Q
		aw = bP
		ax = d
		ay = R
		az = r
		bh = aX
		aA = S
		aB = s
		aC = t
		aD = T
		aE = A
		aF = B
		aG = U
		aH = ai
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bQ
	cD = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	bR = b + 192
r:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bR
	cG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+43)))
	if cH == 1 {
		goto s
	}
	cK = Fn20711(m, b+168, p)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto d
	}
	aY = cK
t:
	if aY == 0 {
		goto u
	}
	aj = aY
v:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if V == 0 {
		goto w
	}
	if aX != 0 {
		goto x
	}
	aZ = aW & 65535
	bT = aZ << 4
	if bT != 0 {
		goto y
	}
z:
	a0 = 0
	if aZ != 0 {
		goto A
	}
	bf = a0
B:
	as = P
	aQ = p
	aR = x
	at = b
	bg = bf
	au = aj
	av = Q
	aw = bf
	ax = d
	ay = R
	az = r
	bh = a0
	aA = S
	aB = s
	aC = t
	aD = T
	aE = A
	aF = B
	aG = U
	aH = ai
g:
	cn = z + 48
	if uint32(cn) < uint32(aH) {
		P = as
		p = aQ
		x = aR
		b = at
		aW = bg
		bO = au
		Q = av
		bP = aw
		d = ax
		z = cn
		R = ay
		r = az
		aX = bh
		S = aA
		s = aB
		t = aC
		T = aD
		A = aE
		B = aF
		U = aG
		ai = aH
		goto p
	}
	aI = as
	bF = aQ
	bG = aR
	bi = at
	Y = au
	e = av
	Z = aw
	bj = ax
	aJ = ay
	bk = az
	aa = aA
	bl = aB
	bm = aC
	bn = aD
	bo = aE
	bp = aF
	aK = aG
h:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aJ
	cX = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 8192
	co = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(co)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(co)
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = cs
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cs
	if Y != 0 {
		aL = Y
		goto e
	}
	cp = Z & 65535
	if cp == 0 {
		aL = Y
		goto e
	}
	ab = aK
	bq = 1
C:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(cY)
	da = *(*int64)(unsafe.Add(a, uint32(ab-10)))
	*(*int64)(unsafe.Add(a, uint32(e))) = da
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	c0 = cZ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(c0)
	br = Fn20756(m, aI, e)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto d
	}
	if br != 0 {
		aL = br
		goto e
	}
	if uint32(bq) < uint32(cp) {
		ab = ab + 16
		bq = bq + 1
		goto C
	}
	aL = br
e:
	bs = aI
	bH = bF
	bI = bG
	ac = bi
	bt = Z
	ad = aL
	bu = e
	bv = Z
	bw = bj
	bx = aJ
	by = bk
	bz = aa
	bA = bl
	bB = bm
	aM = bn
	bC = bo
	bD = bp
	bE = aK
i:
	if ad != 0 {
		aN = ac
		aO = ad
		goto c
	}
	cq = bx + 48
	if uint32(cq) < uint32(aM) {
		n = bs
		ae = bH
		af = bI
		f = ac
		ah = bt
		y = bu
		E = bv
		F = bw
		q = cq
		G = by
		H = bz
		I = bA
		J = bB
		K = aM
		L = bC
		N = bD
		O = bE
		goto l
	}
	aN = ac
	aO = ad
c:
	m.G0 = aN + 608
	return aO
m:
	bs = n
	bH = ae
	bI = af
	ac = f
	bt = ah
	ad = 0
	bu = y
	bv = E
	bw = F
	bx = q
	by = G
	bz = H
	bA = I
	bB = J
	aM = K
	bC = L
	bD = N
	bE = O
	goto i
n:
	bs = n
	bH = ae
	bI = af
	ac = f
	bt = ah
	ad = 0
	bu = y
	bv = E
	bw = F
	bx = q
	by = G
	bz = H
	bA = I
	bB = J
	aM = K
	bC = L
	bD = N
	bE = O
	goto i
o:
	aI = n
	bF = ae
	bG = af
	bi = f
	Y = 0
	e = y
	Z = E
	bj = F
	aJ = q
	bk = G
	aa = H
	bl = I
	bm = J
	bn = K
	bo = L
	bp = N
	aK = O
	goto h
q:
	cB = *(*int32)(unsafe.Add(a, uint32(z)+24))
	bR = cB
	goto r
s:
	cI = Fn20710(m, b+168, p, x)
	a = m.M
	cJ = m.ExcPending
	if cJ == 0 {
		aY = cI
		goto t
	}
d:
	return 0
u:
	cM = Fn20712(m, b+168, p, x)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto d
	}
	aj = cM
	goto v
w:
	aI = P
	bF = p
	bG = x
	bi = b
	Y = aj
	e = Q
	Z = 0
	bj = d
	aJ = R
	bk = r
	aa = S
	bl = s
	bm = t
	bn = T
	bo = A
	bp = B
	aK = U
	goto h
x:
	bS = V << 4
	if bS != 0 {
		goto D
	}
E:
	as = P
	aQ = p
	aR = x
	at = b
	bg = V
	au = aj
	av = Q
	aw = V
	ax = d
	ay = R
	az = r
	bh = 0
	aA = S
	aB = s
	aC = t
	aD = T
	aE = A
	aF = B
	aG = U
	aH = ai
	goto g
D:
	base.MemoryCopy(m, d, t, bS)
	goto E
y:
	base.MemoryCopy(m, s, d, bT)
	goto z
A:
	bU = a0
	a1 = 0
F:
	a2 = s + a1<<4
	k = bU
	a3 = 0
G:
	g = int32(*(*int16)(unsafe.Add(a, uint32(a2)+8)))
	a4 = t + a3<<4
	h = int32(*(*int16)(unsafe.Add(a, uint32(a4)+8)))
	if h <= g {
		goto H
	}
	if g+49 < h {
		u = h
		goto a
	}
	if g+31 < h {
		u = h + 1
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h-g)+uint32(_consts[266]))))
	u = h + cP
a:
	c7 = *(*int64)(unsafe.Add(a, uint32(a4)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(a2)+10)))
	j = int32(*(*int16)(unsafe.Add(a, uint32(a4)+10)))
	if j <= i {
		goto I
	}
	if i+49 < j {
		o = j
		goto b
	}
	if i+31 < j {
		o = j + 1
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j-i)+uint32(_consts[266]))))
	o = j + cR
b:
	c8 = *(*int64)(unsafe.Add(a, uint32(a2)))
	aP = c7 | c8
	W = k & 65535
	if W == 0 {
		goto j
	}
	C = d
	bV = k
J:
	a5 = base.I32_extend16_s(u)
	bW = int32(*(*int16)(unsafe.Add(a, uint32(C+8))))
	if a5 <= bW {
		goto K
	}
L:
	if bW <= a5 {
		goto M
	}
N:
	bX = bV - 1
	if bX&65535 != 0 {
		C = C + 16
		bV = bX
		goto J
	}
	if uint32(W) < 3 {
		goto j
	}
	bY = 1
	bZ = W - bY
	b0 = 3
	b1 = bZ & b0
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if uint32(b0) <= uint32((k-2)&65535) {
		goto O
	}
	ca = d
	cb = bY
	cc = b2
P:
	bd = ca
	ao = d + cb<<4
	cd = cc
	ce = b1
Q:
	ap = base.I32_extend16_s(cd)
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ao+8))))
	if ap < aq {
		goto R
	}
	cf = aq
S:
	cT = base.B2i32(aq < ap)
	if aq < ap {
		goto T
	}
	be = bd
U:
	cg = ce - 1
	if cg != 0 {
		bd = be
		ao = ao + 16
		cd = cf
		ce = cg
		goto Q
	}
	ch = be
	ci = cT
	cj = bd
V:
	if ci != 0 {
		goto W
	}
	ck = cj + 8
X:
	cU = int32(*(*int16)(unsafe.Add(a, uint32(ck))))
	if cU <= a5 {
		v = k
		goto f
	}
	D = ch
	ar = k
k:
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(D))) = aP
	cV = int32(*(*int16)(unsafe.Add(a, uint32(D)+10)))
	if cV <= base.I32_extend16_s(o) {
		v = ar
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(D)+10)) = uint16(o)
	v = ar
f:
	cl = a3 + 1
	if cl != V {
		k = v
		a3 = cl
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(v)
	cm = a1 + 1
	if cm != aZ {
		bU = v
		a1 = cm
		goto F
	}
	bf = v
	goto B
H:
	if h+49 < g {
		u = g
		goto a
	}
	if h+31 < g {
		u = g + 1
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g-h)+uint32(_consts[266]))))
	u = g + cO
	goto a
I:
	if j+49 < i {
		o = i
		goto b
	}
	if j+31 < i {
		o = i + 1
		goto b
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i-j)+uint32(_consts[266]))))
	o = i + cQ
	goto b
O:
	b4 = d
	l = b + 112
	b5 = b2
	a6 = 0
Y:
	a7 = base.I32_extend16_s(b5)
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l+32))))
	if a7 < a8 {
		goto Z
	}
	ak = a8
aa:
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l+48))))
	if ak < a9 {
		goto ab
	}
	al = a9
ac:
	b6 = l - -64
	ba = int32(*(*int16)(unsafe.Add(a, uint32(b6))))
	if al < ba {
		goto ad
	}
	X = ba
ae:
	am = int32(*(*int16)(unsafe.Add(a, uint32(l+80))))
	if X < am {
		goto af
	}
	bb = am
ag:
	if a8 < a7 {
		goto ah
	}
	b7 = b4
ai:
	if a9 < ak {
		goto aj
	}
	b8 = b7
ak:
	if ba < al {
		goto al
	}
	bc = b8
am:
	cS = base.B2i32(am < X)
	if am < X {
		goto an
	}
	an = bc
ao:
	b9 = a6 + 4
	if bZ&-4 != b9 {
		b4 = an
		l = b6
		b5 = bb
		a6 = b9
		goto Y
	}
	if b1 == 0 {
		ch = an
		ci = cS
		cj = bc
		goto V
	}
	ca = an
	cb = a6 + 5
	cc = bb
	goto P
j:
	b3 = d + W<<4
	*(*uint16)(unsafe.Add(a, uint32(b3)+10)) = uint16(o)
	D = b3
	ar = k + 1
	goto k
K:
	c9 = *(*int64)(unsafe.Add(a, uint32(C)))
	if c9&aP == aP {
		D = C
		ar = k
		goto k
	}
	goto L
M:
	cr = *(*int64)(unsafe.Add(a, uint32(C)))
	if cr&aP == cr {
		v = k
		goto f
	}
	goto N
Z:
	ak = a7
	goto aa
ab:
	al = ak
	goto ac
ad:
	X = al
	goto ae
af:
	bb = X
	goto ag
ah:
	b7 = l + 24
	goto ai
aj:
	b8 = l + 40
	goto ak
al:
	bc = l + 56
	goto am
an:
	an = l + 72
	goto ao
R:
	cf = ap
	goto S
T:
	be = ao
	goto U
W:
	ck = b + 112 + W<<4
	goto X
}
func Fn20914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, B, V, aI, aJ, aK, aL, w, x, aM, aN, W, aO, aP, aQ, i int32
	var aR, X, y, aS, Y, r, C, j, Z, D, E, aT, aU, aa, F, G int32
	var ab, aV, aW, H, I, J, ac, ad, ae, K, af, L, ag, k, ah, ai int32
	var aj, N, aX, ak, al, am, s, aY, an, e, ao, ap, aZ, l, h, a0 int32
	var a1, a2, a3, aq, a4, a5, a6, d, a7, a8, a9, ba, bb, O, bc, bd int32
	var be, P, bf, ar, bg, bh, bi, c, Q, bj, bk, b, bl, bm, bn, bo int32
	var z, as, bp, bq, br, bs, bt, t, R, bu, bv, at, au, bw, bx, by int32
	var u, bz, av, bA, bB, bC, bD, bE, aw, bF, bG, bH, S, bI, T, ax int32
	var bJ, bK, bL, bM, ay, bN, bO, bP, bQ, bR, az, bS, bT, bU, aA, aB int32
	var bV, bW, n, v, A, bX, bY, bZ, f, b0, b1, b2, q int32
	var U, aC, aD, aE, aF, o, p, aG, b3, b4, aH int64
	_, _ = bd, bT
	g = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	U = int64(1) << (uint(base.I64_extend_i32_u(B)) % 64)
	if U&-6148914691236517206 != 0 {
		q = g
		goto d
	}
	if U&1125899907104772 == 0 {
		e = g
		goto c
	}
	V = 514
	if B&V != V {
		goto j
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aI != 1 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = aJ
u:
	if w == 0 {
		e = g
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if x&2 == 0 {
		goto k
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aM != 1 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aN
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+228))
	if X == 0 {
		e = g
		goto c
	}
	y = X
v:
	aS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aS == -429938 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if Y != 0 {
		y = Y
		goto v
	}
	e = g
c:
	if uint32(l2) < 2 {
		goto x
	}
	ao = 0
y:
	ap = l2 & 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	h = e
z:
	if l != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[250]))
	if a2 != 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, _consts[254]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = bh
C:
	if c == 0 {
		goto D
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	if h == 0 {
		b = c
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = base.I64_extend_i32_u(Q)
	if l == 0 {
		aA = c
		aB = Q
		aH = aG
		goto m
	}
	bj = Fn19876(m, l, aG)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = c
	v = Q
	A = bj
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A == 0 {
		goto F
	}
	if v != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+37)))
	*(*uint8)(unsafe.Add(a, uint32(n)+37)) = uint8(bY)
	Fn20410(m, h)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	return n
d:
	return q
j:
	if B&1 != 0 {
		e = g
		goto c
	}
	aK = Fn19870(m, l1, 1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		w = aK
		goto u
	}
a:
	return 0
k:
	if x&16 != 0 {
		goto I
	}
	if x&1 != 0 {
		i = 0
		goto e
	}
	aP = Fn19987(m, l1, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = aP
	goto e
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x&1024 == 0 {
		i = W
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = aO + W
	goto e
w:
	r = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if r == 0 {
		e = g
		goto c
	}
	C = 0
	j = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if j <= C {
		k = C
		goto f
	}
	Z = r + 8
	D = C
	E = Z
J:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if aU == w {
		k = D
		goto f
	}
	aa = D + 1
	if j != aa {
		D = aa
		E = E + 4
		goto J
	}
	F = 0
	G = Z
K:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if i == aV {
		goto L
	}
M:
	ag = F + 1
	if j != ag {
		F = ag
		G = G + 4
		goto K
	}
	e = g
	goto c
f:
	if j <= k {
		goto N
	}
	ah = j - 1
	if ah <= k {
		goto O
	}
	ai = r + 8
	aj = 2
	N = ai + k<<(uint(aj)%32)
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = (j + (k ^ -1)) << (uint(aj) % 32)
	if ak != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(ai+j<<2-4))) = aX
	al = ah
R:
	am = 0
	s = *(*int32)(unsafe.Add(a, uint32(r+al<<2+8)))
	if s == am {
		e = am
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+24))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aY + an
	if l2&an == 0 {
		q = s
		goto d
	}
	e = s
	goto c
L:
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	H = 0
	if i == H {
		L = H
		goto n
	}
	I = aW
	J = w
	ac = i
S:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ad == ae {
		goto T
	}
	L = ad - ae
n:
	if L == 0 {
		k = F
		goto f
	}
	goto M
T:
	K = 1
	af = ac - K
	if af != 0 {
		I = I + K
		J = J + K
		ac = af
		goto S
	}
	L = H
	goto n
N:
	e = g
	goto c
O:
	al = k
	goto R
P:
	base.MemoryCopy(m, N, N+4, ak)
	goto Q
x:
	ao = l0
	goto y
g:
	q = 0
	goto d
b:
	Fn20410(m, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn20410(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn19997(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto g
m:
	bV = Fn19863(m, aH)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	n = aA
	v = aB
	A = bV
	goto E
U:
	if 2 <= uint32(l2) {
		goto V
	}
	Fn20410(m, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = Fn19921(m, bS, 9068794, -1, az, -1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto g
l:
	if U&281474976776193 == 0 {
		goto o
	}
	bl = Fn20372(m, l1, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto o
	}
	if ap == 0 {
		q = b
		goto d
	}
	bn = Fn20392(m, b, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		f = b
		goto b
	}
	q = b
	goto d
A:
	a0 = Fn19876(m, l, 56)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = a0
	goto C
B:
	a3 = *(*int32)(unsafe.Add(a, _consts[257]))
	aq = m.T0[a3].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[258]))
	if uint32(a5) <= 55 {
		goto W
	}
X:
	aC = *(*int64)(unsafe.Add(a, _consts[259]))
	if aC <= 0 {
		goto h
	}
	aD = base.I64_extend_i32_s(aq)
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[252])))
	if aC-aD <= aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[260])) = 0
h:
	a6 = *(*int32)(unsafe.Add(a, _consts[254]))
	d = m.T0[a6].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[247]))
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[252]))
	O = a9 + bb
	*(*int32)(unsafe.Add(a, _consts[252])) = O
	bc = *(*int32)(unsafe.Add(a, _consts[261]))
	if uint32(bc) < uint32(O) {
		goto Z
	}
aa:
	bd = 25702052
	be = *(*int32)(unsafe.Add(a, _consts[253]))
	P = be + 1
	*(*int32)(unsafe.Add(a, _consts[253])) = P
	bf = *(*int32)(unsafe.Add(a, _consts[262]))
	if uint32(bf) < uint32(P) {
		goto ab
	}
ac:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	if h == 0 {
		b = d
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = d
	aB = ar
	aH = base.I64_extend_i32_u(ar)
	goto m
W:
	*(*int32)(unsafe.Add(a, _consts[258])) = 56
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[260])) = 1
	aF = *(*int64)(unsafe.Add(a, _consts[263]))
	if aF == 0 {
		goto h
	}
	if aE < aF-aD {
		goto h
	}
	f = 0
	goto b
Z:
	*(*int32)(unsafe.Add(a, _consts[261])) = O
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[262])) = P
	goto ac
D:
	f = 0
	goto b
o:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	as = 514
	if z&as != as {
		goto p
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bp != 1 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = z
	R = bq
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	if t&2 == 0 {
		goto r
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bu != 1 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = bv
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if bz == 0 {
		goto ad
	}
	f = b
	goto b
p:
	if z&1 != 0 {
		t = z
		R = 0
		goto q
	}
	br = Fn19870(m, l1, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	t = bt
	R = br
	goto q
s:
	goto U
ad:
	if u == 0 {
		goto s
	}
	bB = Fn20386(m, b, ao)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto ae
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if aw&18 == 0 {
		goto t
	}
	if aw&4096 == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bF == 14030 {
		goto af
	}
t:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	bG = Fn19861(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto ag
	}
	S = Fn19863(m, b3+9)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if S == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = 1
	T = S + 8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(T+bK))) = uint8(bL)
ak:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bN)
	bO = Fn20408(m, l0, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 7 {
		goto al
	}
	if ap != 0 {
		h = b
		goto z
	}
	q = b
	goto d
am:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if bA == av {
		goto s
	}
	f = b
	goto b
r:
	at = t & 65535
	if t&16 != 0 {
		goto an
	}
	if at&1 != 0 {
		goto am
	}
	bx = Fn19987(m, l1, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	u = bx
	goto i
an:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at&1024 == 0 {
		u = au
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = bw + au
	goto i
ae:
	if 2 <= uint32(l2) {
		goto ao
	}
	Fn20410(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto g
ao:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bD)
	return b
af:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = bM - 8
	b4 = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = b4 + 1
	goto ak
ag:
	f = b
	goto b
ah:
	f = b
	goto b
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, T, bJ, ax)
	goto aj
al:
	f = b
	goto b
V:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bQ)
	return b
F:
	f = n
	goto b
G:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, A, bX, v)
	goto H
}
func Fn21956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, r, ag, ah, E, ai, aj, ak, d, s, al, am, an, f, i int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, e, t, az, aA, aB int32
	var h, aC, u, aD, aE, aF, aG, F, aH, aI, aJ, aK, G, H, I, aL int32
	var J, aM, aN, K, aO, aP, L, aQ, aR, N, aS, O, v, aT, aU, w int32
	var P, Q, R, x, p, S, aV, aW, aX, T, U, aY, aZ, a0, V, a1 int32
	var a2, a3, y, W, X, Y, q, a4, Z, a5, a6, a7, a8, a9, ba, aa int32
	var z, bb, g int32
	var A, j, k, l, n, o, ab, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var B, ac, ad, bl, ae, bm, C, bn, bo, bp, bq, af, br, D int64
	_ = aD
	c = m.G0
	b = c + -64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = base.B2i32(uint32(ah) <= uint32(ag))
q:
	if E != 0 {
		g = 81
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch ai {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
		g = 2
	}
d:
	m.G0 = b - -64
	return g
p:
	E = 1
	goto q
l:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = ae - bm
	w = -1
	if 0 <= C {
		goto t
	}
	R = 0
u:
	x = R
v:
	if x != 0 {
		goto w
	}
x:
	Fn21957(m, l0, l1, 8753495)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	g = aa
	goto d
s:
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ae = bl
	goto l
k:
	aj = Fn21281(m, l2, c+-4, c+-8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto y
	}
z:
	g = 81
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 4294967296
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	goto k
a:
	return 0
y:
	d = l0 + 36
A:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	switch s {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s < F {
		goto D
	}
	I = F
E:
	switch I - 2 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	case 8:
		goto H
	}
	Fn21447(m, l1, 8736058, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	K = 56
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn21447(m, l1, 8954661, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = K
	goto d
g:
	aT = Fn21281(m, l2, c+-4, c+-8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto A
	}
	goto z
m:
	if v&3 != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	Fn21957(m, l0, l1, 8948223)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		ae = ac
		goto l
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(L)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = 0
	N = Fn21964(m, c+-8, L, aQ, aR, ad, ad, l3, c+-4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if N != 0 {
		g = N
		goto d
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O
	g = O
	goto d
G:
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	B = bj | bk<<8
	goto h
H:
	ab = int64(*(*int8)(unsafe.Add(a, uint32(l0)+26)))
	if ab < 0 {
		goto K
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+30)))
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	B = bc | (bd<<48 | ab<<56 | be<<40 | bf<<32 | bg<<24 | bh<<16 | bi<<8)
	goto h
n:
	B = base.I64_extend_i32_u(J) & 255
	goto h
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aA)
	Fn21282(m, l2, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if base.I32_extend8_s(h) < 0 {
		goto L
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = base.B2i32(uint32(h) < 126)
	if uint32(h) < 126 {
		goto o
	}
	if u&16 == 0 {
		goto o
	}
	Fn21447(m, l1, 8765776, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	goto e
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(am)
	Fn21282(m, l2, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	switch i - 128 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3, 4, 5, 6, 7:
		goto P
	case 8:
		e = 8
		goto c
	case 9:
		goto Q
	case 10:
		goto R
	default:
	}
	switch i {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	case 8:
		goto V
	case 9:
		goto W
	case 10:
		goto X
	}
P:
	if i&112 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn21447(m, l1, 8421864, c+-32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	goto e
Z:
	t = f & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	if t != 0 {
		v = t
		goto m
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	v = e
	goto m
Q:
	e = 16
	goto c
R:
	e = 64
	goto c
X:
	Fn21447(m, l1, 8822155, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
W:
	Fn21447(m, l1, 8822190, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
V:
	Fn21447(m, l1, 8822225, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
O:
	if f&4 == 0 {
		goto aa
	}
	Fn21447(m, l1, 8745145, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
U:
	if f&4 == 0 {
		goto ab
	}
	Fn21447(m, l1, 8745145, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
N:
	if f&4 == 0 {
		goto ac
	}
	Fn21447(m, l1, 8745199, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
T:
	if f&4 == 0 {
		goto ad
	}
	Fn21447(m, l1, 8745199, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
M:
	if f&4 != 0 {
		goto Z
	}
	Fn21447(m, l1, 8819060, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
S:
	if f&4 != 0 {
		e = f
		goto c
	}
	Fn21447(m, l1, 8819060, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
ad:
	e = 5
	goto c
ac:
	e = 1
	goto c
ab:
	e = 6
	goto c
aa:
	e = 2
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	Fn21447(m, l1, 8421809, c+-16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
L:
	Fn21447(m, l1, 8822092, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	goto e
o:
	if u&64 != 0 {
		goto ae
	}
	if uint32(h) < 126 {
		goto i
	}
	if u&8 == 0 {
		goto i
	}
	Fn21447(m, l1, 8765846, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	goto e
i:
	switch h - 126 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	J = h
	goto n
ae:
	if uint32(h) < 126 {
		goto i
	}
	Fn21447(m, l1, 8765707, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 10
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 4
	goto g
D:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(s+(l0+24)))) = uint8(aI)
	Fn21282(m, l2, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G < H {
		goto g
	}
	I = H
	goto E
F:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	J = aL
	goto n
K:
	Fn21447(m, l1, 8899167, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	goto J
j:
	Fn21957(m, l0, l1, 8753495)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = z
	goto d
t:
	if 4294967295 < uint64(C) {
		goto ah
	}
	P = base.I32_wrap_i64(C)
	if uint32(P) < uint32(w) {
		goto ai
	}
	Q = w
aj:
	R = Q
	goto u
ah:
	x = w
	goto v
ai:
	Q = P
	goto aj
w:
	p = x
ak:
	S = 81
	aV = Fn21281(m, l2, c+-4, c+-8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		z = S
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+204)))
	if aX&1 != 0 {
		z = S
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(p) < uint32(T) {
		goto al
	}
	U = T
am:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	V = Fn21964(m, aY, U, aZ, a0, bn, bo, l3, c+-12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V != 0 {
		z = V
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn21282(m, l2, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	af = bp + bq
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	br = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = br - af
	y = -1
	if 0 <= D {
		goto an
	}
	Y = 0
ao:
	q = Y
ap:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if a4&8 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if Z != 0 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[267]))
	if a7 <= 0 {
		goto f
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn21461(m, l1, 8675260, c+-48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
f:
	if q != 0 {
		p = q
		goto ak
	}
	goto x
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	U = p
	goto am
an:
	if 4294967295 < uint64(D) {
		goto as
	}
	W = base.I32_wrap_i64(D)
	if uint32(W) < uint32(y) {
		goto at
	}
	X = y
au:
	Y = X
	goto ao
as:
	q = y
	goto ap
at:
	X = W
	goto au
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if a5 <= 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[267]))
	if 0 < a6 {
		goto ar
	}
	goto f
	goto f
}
func Fn22334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aq, aY, aZ, a0, ar, c, as, a1, a2, a3, at, a4, a5, au int32
	var a6, v, d, e, w, O, av, a7, a8, f, x, P, aw, a9, ba, g int32
	var y, Q, ax, bb, bc, h, z, R, ay, bd, be, i, A, S, az, bf int32
	var bg, j, B, T, aA, bh, bi, k, C, U, aB, bj, bk, l, D, V int32
	var aC, bl, bm, n, E, W, aD, bn, bo, o, F, X, aE, bp, bq, p int32
	var G, Y, aF, br, bs, q, H, Z, aG, bt, bu, r, I, aa, aH, bv int32
	var bw, s, J, ab, aI, bx, by, t, K, ac, aJ, bz, bA, ad, bB, ae int32
	var af, L, ag, u, ah, ai, aj, aK, aL, aM, aN, ak, aO, al, aP, bC int32
	var bD, aQ, bE, bF, aR, aS, aT, am, an, ao, aU, N, bG, aV, bH, bI int32
	var bJ, bK, ap, aW int32
	aX = m.G0
	b = aX - 1312
	m.G0 = b
	if 4 <= uint32(l2) {
		goto r
	}
s:
	if l1 != 0 {
		goto t
	}
	ar = 104
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0+ar+l2<<2)))
	if c == 0 {
		goto v
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if at == 0 {
		goto x
	}
	v = at
y:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d == 0 {
		goto z
	}
	if d == 0 {
		e = d
		goto b
	}
	base.MemoryFill(m, b+1040, int32(1), d)
	e = d
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = e + w
	if 257 <= uint32(O) {
		goto A
	}
B:
	if w == 0 {
		goto C
	}
	if w == 0 {
		f = O
		goto c
	}
	base.MemoryFill(m, b+1040+e, int32(2), w)
	f = O
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	P = f + x
	if 257 <= P {
		goto D
	}
E:
	if x == 0 {
		goto F
	}
	if x == 0 {
		g = P
		goto d
	}
	base.MemoryFill(m, b+1040+f, int32(3), x)
	g = P
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Q = g + y
	if 257 <= Q {
		goto G
	}
H:
	if y == 0 {
		goto I
	}
	if y == 0 {
		h = Q
		goto e
	}
	base.MemoryFill(m, b+1040+g, int32(4), y)
	h = Q
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	R = h + z
	if 257 <= R {
		goto J
	}
K:
	if z == 0 {
		goto L
	}
	if z == 0 {
		i = R
		goto f
	}
	base.MemoryFill(m, b+1040+h, int32(5), z)
	i = R
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	S = i + A
	if 257 <= S {
		goto M
	}
N:
	if A == 0 {
		goto O
	}
	if A == 0 {
		j = S
		goto g
	}
	base.MemoryFill(m, b+1040+i, int32(6), A)
	j = S
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	T = j + B
	if 257 <= T {
		goto P
	}
Q:
	if B == 0 {
		goto R
	}
	if B == 0 {
		k = T
		goto h
	}
	base.MemoryFill(m, b+1040+j, int32(7), B)
	k = T
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	U = k + C
	if 257 <= U {
		goto S
	}
T:
	if C == 0 {
		goto U
	}
	if C == 0 {
		l = U
		goto i
	}
	base.MemoryFill(m, b+1040+k, int32(8), C)
	l = U
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	V = l + D
	if 257 <= V {
		goto V
	}
W:
	if D == 0 {
		goto X
	}
	if D == 0 {
		n = V
		goto j
	}
	base.MemoryFill(m, b+1040+l, int32(9), D)
	n = V
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	W = n + E
	if 257 <= W {
		goto Y
	}
Z:
	if E == 0 {
		goto aa
	}
	if E == 0 {
		o = W
		goto k
	}
	base.MemoryFill(m, b+1040+n, int32(10), E)
	o = W
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	X = o + F
	if 257 <= X {
		goto ab
	}
ac:
	if F == 0 {
		goto ad
	}
	if F == 0 {
		p = X
		goto l
	}
	base.MemoryFill(m, b+1040+o, int32(11), F)
	p = X
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	Y = p + G
	if 257 <= Y {
		goto ae
	}
af:
	if G == 0 {
		goto ag
	}
	if G == 0 {
		q = Y
		goto m
	}
	base.MemoryFill(m, b+1040+p, int32(12), G)
	q = Y
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	Z = q + H
	if 257 <= Z {
		goto ah
	}
ai:
	if H == 0 {
		goto aj
	}
	if H == 0 {
		r = Z
		goto n
	}
	base.MemoryFill(m, b+1040+q, int32(13), H)
	r = Z
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	aa = r + I
	if 257 <= aa {
		goto ak
	}
al:
	if I == 0 {
		goto am
	}
	if I == 0 {
		s = aa
		goto o
	}
	base.MemoryFill(m, b+1040+r, int32(14), I)
	s = aa
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	ab = s + J
	if 257 <= ab {
		goto an
	}
ao:
	if J == 0 {
		goto ap
	}
	if J == 0 {
		t = ab
		goto p
	}
	base.MemoryFill(m, b+1040+s, int32(15), J)
	t = ab
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ac = t + K
	if 257 <= ac {
		goto aq
	}
ar:
	if K != 0 {
		goto as
	}
	ad = t
at:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1040+ad))) = uint8(bB)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1040)))
	if ae != 0 {
		goto au
	}
av:
	base.MemoryFill(m, v, int32(0), int32(1280))
	if l1 != 0 {
		goto aw
	}
	aS = 255
ax:
	if 0 < ad {
		goto ay
	}
az:
	m.G0 = b + 1312
	return
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 50
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.T0[aZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto s
	}
a:
	return
t:
	ar = 88
	goto u
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = 50
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto w
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	au = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = au
	v = au
	goto y
z:
	e = 0
	goto b
A:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	m.T0[a7].(func(*base.Module, int32))(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto B
C:
	f = e
	goto c
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto E
F:
	g = f
	goto d
G:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = 8
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.T0[bb].(func(*base.Module, int32))(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto H
I:
	h = g
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = 8
	bd = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.T0[bd].(func(*base.Module, int32))(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto K
L:
	i = h
	goto f
M:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = 8
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	m.T0[bf].(func(*base.Module, int32))(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto N
O:
	j = i
	goto g
P:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = 8
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.T0[bh].(func(*base.Module, int32))(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto Q
R:
	k = j
	goto h
S:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = 8
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.T0[bj].(func(*base.Module, int32))(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto T
U:
	l = k
	goto i
V:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 8
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.T0[bl].(func(*base.Module, int32))(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto W
X:
	n = l
	goto j
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = 8
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.T0[bn].(func(*base.Module, int32))(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto Z
aa:
	o = n
	goto k
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = 8
	bp = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.T0[bp].(func(*base.Module, int32))(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ac
ad:
	p = o
	goto l
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 8
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.T0[br].(func(*base.Module, int32))(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto af
ag:
	q = p
	goto m
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 8
	bt = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.T0[bt].(func(*base.Module, int32))(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto ai
aj:
	r = q
	goto n
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = 8
	bv = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.T0[bv].(func(*base.Module, int32))(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto al
am:
	s = r
	goto o
an:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = 8
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.T0[bx].(func(*base.Module, int32))(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto ao
ap:
	t = s
	goto p
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = 8
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.T0[bz].(func(*base.Module, int32))(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ar
as:
	if K != 0 {
		goto aA
	}
aB:
	ad = ac
	goto at
aA:
	base.MemoryFill(m, b+1040+t, int32(16), K)
	goto aB
au:
	af = 0
	L = 0
	ag = ae
	u = base.I32_extend8_s(ae)
aC:
	if base.I32_extend8_s(ag) == u {
		goto aD
	}
	ak = af
	aO = L
	al = ag
aE:
	if int32(1)<<(uint(u)%32) <= ak {
		goto aF
	}
aG:
	aQ = 1
	if al&255 != 0 {
		af = ak << (uint(aQ) % 32)
		L = aO
		ag = al
		u = u + aQ
		goto aC
	}
	goto av
aD:
	ah = af
	ai = b + L<<2
	aj = L
aH:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	aK = 1
	aL = ah + aK
	aM = aj + aK
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aj+(b+1040|1)))))
	if u == aN {
		ah = aL
		ai = ai + 4
		aj = aM
		goto aH
	}
	ak = aL
	aO = aM
	al = aN
	goto aE
aF:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = 8
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.T0[bC].(func(*base.Module, int32))(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto aG
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if bF != 0 {
		goto aI
	}
	aR = 15
aJ:
	aS = aR
	goto ax
aI:
	aR = 16
	goto aJ
ay:
	aT = v + 1024
	am = c + 17
	an = b
	ao = b + 1040
	aU = ac
aK:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(N) <= uint32(aS) {
		goto aL
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = 8
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.T0[bH].(func(*base.Module, int32))(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
aM:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(N+aT))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(v+N<<2))) = bK
	ap = 1
	aW = aU - ap
	if aW != 0 {
		am = am + ap
		an = an + 4
		ao = ao + ap
		aU = aW
		goto aK
	}
	goto az
aL:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(N+aT))))
	if bG == 0 {
		goto aM
	}
	goto q
	goto q
}
func Fn22828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bX, p, bY, bZ, b0, b1, av, b2, aw, h, b, w, ax, x, y, z int32
	var A, ay, B, az, C, aA, aB, aC, aD, q, aE, aF, aG, aH, b3, aI int32
	var D, b4, aJ, i, aK, b5, aL, j, c, E, aM, F, G, H, I, aN int32
	var J, aO, K, aP, aQ, aR, aS, r, aT, aU, aV, aW, b6, aX, b7, L int32
	var N, aY, b8, aZ, k, d, O, a0, P, Q, R, S, a1, T, a2, U int32
	var a3, a4, a5, a6, s, a7, a8, a9, ba, b9, bb, ca, bc, V, bd, be int32
	var cb, bf, l, e, W, bg, X, Y, Z, aa, bh, ab, bi, ac, bj, bk int32
	var bl, bm, t, bn, bo, bp, bq, cc, br, cd, ad, ae, bs, ce, bt, n int32
	var f, af, bu, ag, ah, ai, aj, bv, ak, bw, al, bx, by, bz, bA, u int32
	var bB, bC, bD, bE, cf, bF, cg, bG, am, bH, bI, ch, bJ, o, g, an int32
	var bK, ao, ap, aq, ar, bL, as, bM, at, bN, bO, bP, bQ, v, bR, bS int32
	var bT, bU, ci, bV, cj, au, bW, ck int32
	bX = m.G0
	p = bX - 16
	m.G0 = p
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bY&8 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if av == 127 {
		goto c
	}
	D = av
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+101)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aJ = b4 & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aJ)
	i = l0 + 100
	aK = D + 1
	if aK&255 == 127 {
		goto e
	}
	L = aJ
	N = aK
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	aY = N + 1
	if aY&255 == 127 {
		goto g
	}
	bc = L
	V = aY
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l4
	bd = bc & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bd)
	be = V + 1
	if be&255 == 127 {
		goto i
	}
	ad = bd
	ae = be
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(l0)+111)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l5
	bs = ae + 1
	if bs&255 == 127 {
		goto k
	}
	bG = ad
	am = bs
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l6
	bH = bG & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bH)
	bI = am + 1
	if bI&255 == 127 {
		goto m
	}
	au = bI
	bW = bH
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(l0)+113)) = uint8(au)
	ck = au + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ck)
	m.G0 = p + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	m.T0[b0].(func(*base.Module, int32, int32))(m, l0, p+12)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		goto b
	}
	return
c:
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b2)
	aw = 0
o:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	b = 0
	w = 127
	ax = -1
p:
	x = l0 + b
	y = int32(*(*int8)(unsafe.Add(a, uint32(x+102))))
	z = int32(*(*int8)(unsafe.Add(a, uint32(x+101))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(x+100))))
	ay = base.B2i32(h < A) & base.B2i32(A < w)
	if ay != 0 {
		goto q
	}
	B = w
r:
	az = base.B2i32(h < z) & base.B2i32(z < B)
	if az != 0 {
		goto s
	}
	C = B
t:
	aA = base.B2i32(h < y) & base.B2i32(y < C)
	if aA != 0 {
		goto u
	}
	aB = C
v:
	if ay != 0 {
		goto w
	}
	aC = ax
x:
	if az != 0 {
		goto y
	}
	aD = aC
z:
	if aA != 0 {
		goto A
	}
	q = aD
B:
	aE = b + 3
	if aE != 24 {
		b = aE
		w = aB
		ax = q
		goto p
	}
	if q < 0 {
		aI = h
		goto C
	}
	aF = 1
	aG = h + aF
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(q+(l0+100)))) = uint8(aG)
	aH = aw + aF
	if aH != 24 {
		aw = aH
		goto o
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aI = b3
C:
	D = aI + 1
	goto d
q:
	B = A
	goto r
s:
	C = z
	goto t
u:
	aB = y
	goto v
w:
	aC = b
	goto x
y:
	aD = b + 1
	goto z
A:
	q = b + 2
	goto B
e:
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b5)
	aL = 0
D:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	E = 127
	aM = -1
E:
	F = l0 + c
	G = int32(*(*int8)(unsafe.Add(a, uint32(F+102))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(F+101))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(F+100))))
	aN = base.B2i32(j < I) & base.B2i32(I < E)
	if aN != 0 {
		goto F
	}
	J = E
G:
	aO = base.B2i32(j < H) & base.B2i32(H < J)
	if aO != 0 {
		goto H
	}
	K = J
I:
	aP = base.B2i32(j < G) & base.B2i32(G < K)
	if aP != 0 {
		goto J
	}
	aQ = K
K:
	if aN != 0 {
		goto L
	}
	aR = aM
M:
	if aO != 0 {
		goto N
	}
	aS = aR
O:
	if aP != 0 {
		goto P
	}
	r = aS
Q:
	aT = c + 3
	if aT != 24 {
		c = aT
		E = aQ
		aM = r
		goto E
	}
	if r < 0 {
		aX = j
		goto R
	}
	aU = 1
	aV = j + aU
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(r+i))) = uint8(aV)
	aW = aL + aU
	if aW != 24 {
		aL = aW
		goto D
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aX = b6
R:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	L = b7 & -12
	N = aX + 1
	goto f
F:
	J = I
	goto G
H:
	K = H
	goto I
J:
	aQ = G
	goto K
L:
	aR = c
	goto M
N:
	aS = c + 1
	goto O
P:
	r = c + 2
	goto Q
g:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b8)
	aZ = 0
S:
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	O = 127
	a0 = -1
T:
	P = l0 + d
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P+102))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(P+101))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(P+100))))
	a1 = base.B2i32(k < S) & base.B2i32(S < O)
	if a1 != 0 {
		goto U
	}
	T = O
V:
	a2 = base.B2i32(k < R) & base.B2i32(R < T)
	if a2 != 0 {
		goto W
	}
	U = T
X:
	a3 = base.B2i32(k < Q) & base.B2i32(Q < U)
	if a3 != 0 {
		goto Y
	}
	a4 = U
Z:
	if a1 != 0 {
		goto aa
	}
	a5 = a0
ab:
	if a2 != 0 {
		goto ac
	}
	a6 = a5
ad:
	if a3 != 0 {
		goto ae
	}
	s = a6
af:
	a7 = d + 3
	if a7 != 24 {
		d = a7
		O = a4
		a0 = s
		goto T
	}
	if s < 0 {
		bb = k
		goto ag
	}
	a8 = 1
	a9 = k + a8
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(s+i))) = uint8(a9)
	ba = aZ + a8
	if ba != 24 {
		aZ = ba
		goto S
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bb = b9
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bc = ca
	V = bb + 1
	goto h
U:
	T = S
	goto V
W:
	U = R
	goto X
Y:
	a4 = Q
	goto Z
aa:
	a5 = d
	goto ab
ac:
	a6 = d + 1
	goto ad
ae:
	s = d + 2
	goto af
i:
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cb)
	bf = 0
ah:
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	e = 0
	W = 127
	bg = -1
ai:
	X = l0 + e
	Y = int32(*(*int8)(unsafe.Add(a, uint32(X+102))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(X+101))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(X+100))))
	bh = base.B2i32(l < aa) & base.B2i32(aa < W)
	if bh != 0 {
		goto aj
	}
	ab = W
ak:
	bi = base.B2i32(l < Z) & base.B2i32(Z < ab)
	if bi != 0 {
		goto al
	}
	ac = ab
am:
	bj = base.B2i32(l < Y) & base.B2i32(Y < ac)
	if bj != 0 {
		goto an
	}
	bk = ac
ao:
	if bh != 0 {
		goto ap
	}
	bl = bg
aq:
	if bi != 0 {
		goto ar
	}
	bm = bl
as:
	if bj != 0 {
		goto at
	}
	t = bm
au:
	bn = e + 3
	if bn != 24 {
		e = bn
		W = bk
		bg = t
		goto ai
	}
	if t < 0 {
		br = l
		goto av
	}
	bo = 1
	bp = l + bo
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(bp)
	bq = bf + bo
	if bq != 24 {
		bf = bq
		goto ah
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	br = cc
av:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ad = cd & -12
	ae = br + 1
	goto j
aj:
	ab = aa
	goto ak
al:
	ac = Z
	goto am
an:
	bk = Y
	goto ao
ap:
	bl = e
	goto aq
ar:
	bm = e + 1
	goto as
at:
	t = e + 2
	goto au
k:
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ce)
	bt = 0
aw:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	f = 0
	af = 127
	bu = -1
ax:
	ag = l0 + f
	ah = int32(*(*int8)(unsafe.Add(a, uint32(ag+102))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(ag+101))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(ag+100))))
	bv = base.B2i32(n < aj) & base.B2i32(aj < af)
	if bv != 0 {
		goto ay
	}
	ak = af
az:
	bw = base.B2i32(n < ai) & base.B2i32(ai < ak)
	if bw != 0 {
		goto aA
	}
	al = ak
aB:
	bx = base.B2i32(n < ah) & base.B2i32(ah < al)
	if bx != 0 {
		goto aC
	}
	by = al
aD:
	if bv != 0 {
		goto aE
	}
	bz = bu
aF:
	if bw != 0 {
		goto aG
	}
	bA = bz
aH:
	if bx != 0 {
		goto aI
	}
	u = bA
aJ:
	bB = f + 3
	if bB != 24 {
		f = bB
		af = by
		bu = u
		goto ax
	}
	if u < 0 {
		bF = n
		goto aK
	}
	bC = 1
	bD = n + bC
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(u+i))) = uint8(bD)
	bE = bt + bC
	if bE != 24 {
		bt = bE
		goto aw
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bF = cf
aK:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bG = cg
	am = bF + 1
	goto l
ay:
	ak = aj
	goto az
aA:
	al = ai
	goto aB
aC:
	by = ah
	goto aD
aE:
	bz = f
	goto aF
aG:
	bA = f + 1
	goto aH
aI:
	u = f + 2
	goto aJ
m:
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ch)
	bJ = 0
aL:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	g = 0
	an = 127
	bK = -1
aM:
	ao = l0 + g
	ap = int32(*(*int8)(unsafe.Add(a, uint32(ao+102))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(ao+101))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(ao+100))))
	bL = base.B2i32(o < ar) & base.B2i32(ar < an)
	if bL != 0 {
		goto aN
	}
	as = an
aO:
	bM = base.B2i32(o < aq) & base.B2i32(aq < as)
	if bM != 0 {
		goto aP
	}
	at = as
aQ:
	bN = base.B2i32(o < ap) & base.B2i32(ap < at)
	if bN != 0 {
		goto aR
	}
	bO = at
aS:
	if bL != 0 {
		goto aT
	}
	bP = bK
aU:
	if bM != 0 {
		goto aV
	}
	bQ = bP
aW:
	if bN != 0 {
		goto aX
	}
	v = bQ
aY:
	bR = g + 3
	if bR != 24 {
		g = bR
		an = bO
		bK = v
		goto aM
	}
	if v < 0 {
		bV = o
		goto aZ
	}
	bS = 1
	bT = o + bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(v+i))) = uint8(bT)
	bU = bJ + bS
	if bU != 24 {
		bJ = bU
		goto aL
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bV = ci
aZ:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	au = bV + 1
	bW = cj & -12
	goto n
aN:
	as = ar
	goto aO
aP:
	at = aq
	goto aQ
aR:
	bO = ap
	goto aS
aT:
	bP = g
	goto aU
aV:
	bQ = g + 1
	goto aW
aX:
	v = g + 2
	goto aY
}
func Fn24732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, bz, b, bA, av, bB, c, bC, aw, ax, bD, bE, ay, bF, U, az int32
	var I, aA, r, n, V, aB, J, W, bG, aC, aD, aE, aF, aG, aH, X int32
	var Y, Z, K, z, s, L, N, t, A, l, e, O, aa, o, B, aI int32
	var C, ab, bH, u, bI, ac, bJ, bK, ad, bL, v, bM, ae, bN, bO, aJ int32
	var aK, bP, bQ, bR, aL, aM, bS, aN, aO, af, bT, w, bU, bV, ag, bW int32
	var bX, bY, bZ, b0, b1, aP, aQ, P, ah, b2, ai, aR, b3, b4, b5, b6 int32
	var aS, aT, aU, aV, b7, aj, aW, b8, aX, aY, aZ, a0, b9, a1, ak, a2 int32
	var a3, a4, a5, a6, a7, a8, ca, cb, a9, D, Q, ba, E, bb, F, G int32
	var cc, al, bc, cd, bd, be, am, ce, x, cf, an, cg, ch, bf, bg, bh int32
	var bi, bj, ci, bk, cj, ck, bl, bm, bn, bo, bp, bq, R, S, ao, ap int32
	var aq, T, br, cl, ar, bs, y, p, H, cm, cn, bt, bu, co, cp, q int32
	var cq, as, cr, cs, ct, bv, f, g, h, i, d, j, cu, cv, cw, bw int32
	var bx, by, cx, cy, at, au int32
	_, _, _, _ = bP, ca, cj, cx
	k = 0
	bz = m.G0
	b = bz - 144
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < bA {
		at = k
		au = b
		goto f
	}
	av = Fn25405(m, 24)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if av == 0 {
		goto B
	}
	c = Fn26999(m, av, 16934, 0, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aw = b - -64
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	if aw == ax {
		goto C
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
D:
	ay = 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto E
	}
	az = U >> 5
F:
	if az <= 0 {
		y = k
		p = ay
		H = k
		goto d
	}
	I = l0 + 6
	aA = U
	r = k
	n = ay
	V = k
	aB = k
	J = 0
	W = k
G:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA&2 != 0 {
		goto H
	}
	aC = bG
I:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1+aC))))
	if aD != 39 {
		X = r
		Y = n
		Z = 0
		goto l
	}
	if aB&255 != 0 {
		bf = r
		bg = n
		bh = V
		bi = J
		bj = W
		goto m
	}
	switch r - 1 {
	case 0:
		goto J
	case 1, 3:
		goto K
	case 2:
		goto e
	default:
	}
	X = r
	Y = n
	Z = 2
l:
	K = Z
	z = X
	s = Y
	L = V
	N = aD
	t = J
	A = W
g:
	switch K {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	a9 = 0
	D = s
	Q = base.B2i32(L&255 == a9)
	ba = t
	E = A
	bb = a9
N:
	F = 0
	G = ba + 1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if al < F {
		goto O
	}
	bc = al >> 5
P:
	if bc <= G {
		y = F
		p = D
		H = E
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al&2 != 0 {
		goto Q
	}
	bd = cd
R:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+bd))))
	if be == 39 {
		goto S
	}
	K = 0
	z = F
	s = D
	L = Q
	N = be
	t = G
	A = E
	goto g
f:
	m.G0 = au + 144
	return at
a:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	at = k
	au = b
	goto f
C:
	bD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bD)
	goto D
n:
	cx = Fn26647(m, bw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	at = bx
	au = by
	goto f
b:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.T0[cv].(func(*base.Module, int32))(m, d)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bw = i
	bx = 0
	by = j
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	i = f
	d = g
	j = h
	goto b
o:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cs {
		i = b
		d = c
		j = b
		goto b
	}
	if uint32(l1) <= 2 {
		goto T
	}
	bv = 0
U:
	if bv != H {
		i = b
		d = c
		j = b
		goto b
	}
	bw = b
	bx = c
	by = b
	goto n
h:
	Fn27005(m, c, as, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto o
p:
	q = Fn25405(m, 16)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if q == 0 {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 23938716
	as = q
	goto h
W:
	if p != 2 {
		f = b
		g = c
		h = b
		goto c
	}
	goto p
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cm {
		i = b
		d = c
		j = b
		goto b
	}
	switch y - 1 {
	case 0:
		goto X
	case 1, 3:
		goto W
	case 2:
		goto e
	default:
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bt < 0 {
		goto Y
	}
	bu = bt >> 5
Z:
	if bu <= 0 {
		goto o
	}
	co = Fn24726(m, b, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	as = co
	goto h
E:
	az = bF
	goto F
aa:
	y = R
	p = S
	H = T
	goto d
i:
	br = aq + 1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ar < 0 {
		goto ab
	}
	bs = ar >> 5
ac:
	if br < bs {
		aA = ar
		r = R
		n = S
		V = ao
		aB = ap
		J = br
		W = T
		goto G
	}
	goto aa
q:
	R = bl
	S = bm
	ao = base.B2i32(bn&255 == 0)
	ap = bo
	aq = bp
	T = bq
	goto i
m:
	ci = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(ci)
	bk = 0
	cj = Fn26628(m, b, b+142, bk, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bl = bf
	bm = bg
	bn = bh
	bo = bk
	bp = bi
	bq = bj
	goto q
H:
	aC = I
	goto I
r:
	X = aG
	Y = aH
	Z = 1
	goto l
K:
	aF = 2
	if base.B2i32(n == aF) == 0 {
		f = b
		g = c
		h = b
		goto c
	}
	aG = r
	aH = aF
	goto r
J:
	aE = 1
	if uint32(n-aE) < 2 {
		aG = aE
		aH = n
		goto r
	}
	f = b
	g = c
	h = b
	goto c
M:
	am = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am < ce {
		an = am
		goto s
	}
	x = Fn25405(m, 16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if x == 0 {
		goto ad
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = 23938716
	an = x
s:
	Fn27005(m, c, an, l2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ch {
		i = b
		d = c
		j = b
		goto b
	}
	K = 2
	goto g
L:
	if L&255 == 0 {
		goto ae
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(N)
	a7 = 1
	a8 = 0
	ca = Fn26628(m, b, b+142, a8, a7)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	R = z
	S = s
	ao = a7
	ap = a8
	aq = t
	T = A
	goto i
ae:
	l = z
	e = s
	O = t<<1 + 2
	aa = N
	o = t
	B = A
af:
	aI = aa & 65535
	switch aI - 109 {
	case 0:
		C = 2
		goto t
	case 1, 2, 3, 4, 5:
		goto ag
	case 6:
		goto ah
	default:
	}
	if aI == 72 {
		goto ai
	}
ag:
	switch l - 1 {
	case 0:
		goto aj
	case 1, 3:
		goto ak
	case 2:
		goto e
	default:
	}
al:
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(aa)
	aJ = 1
	aK = 0
	bP = Fn26628(m, b, b+142, aK, aJ)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	D = e
	Q = aK
	ba = o
	E = B
	bb = aJ
	goto N
am:
	a6 = 1
	K = a0
	z = P
	s = a6
	L = 0
	N = ak
	t = o + a6
	A = ah
	goto g
u:
	a5 = 1
	l = a2
	e = a5
	O = O + 2
	aa = a3
	o = o + a5
	B = a4
	goto af
an:
	a0 = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai&2 != 0 {
		goto ao
	}
	a1 = b9
ap:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(a1+O))))
	if ak == 39 {
		goto am
	}
	a2 = a0
	a3 = ak
	a4 = ah
	goto u
v:
	aZ = 0
	R = l
	S = e + 1
	ao = aZ
	ap = aZ
	aq = o
	T = B
	goto i
j:
	aU = 1
	aV = C | B
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aj < 0 {
		goto aq
	}
	aW = aj >> 5
ar:
	if aW <= o+aU {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj&2 != 0 {
		goto at
	}
	aX = b8
au:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+O))))
	if aY != 39 {
		a2 = C
		a3 = aY
		a4 = aV
		goto u
	}
	f = b
	g = c
	h = b
	goto c
av:
	b3 = Fn24726(m, b, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn27005(m, c, b3, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b6 {
		i = b
		d = c
		j = b
		goto b
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aS&1 != 0 {
		goto aw
	}
	aT = aS & 30
ax:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aT)
	goto j
ai:
	switch l {
	case 0:
		goto ay
	case 1:
		goto v
	default:
	}
	if e != 2 {
		f = b
		g = c
		h = b
		goto c
	}
	af = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af < bT {
		ag = af
		goto w
	}
	w = Fn25405(m, 16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if w == 0 {
		goto az
	}
	bV = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 23938716
	ag = w
w:
	Fn27005(m, c, ag, l2)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bX <= 0 {
		goto k
	}
	i = b
	d = c
	j = b
	goto b
aA:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aL < 0 {
		goto aB
	}
	aM = aL >> 5
aC:
	if 0 < aM {
		goto av
	}
	goto j
t:
	if C == l {
		goto v
	}
	switch l - 1 {
	case 0:
		goto aD
	case 1, 3:
		goto aE
	case 2:
		goto e
	default:
		goto aA
	}
ah:
	C = 4
	goto t
x:
	ab = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab < bH {
		ac = ab
		goto y
	}
	u = Fn25405(m, 16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if u == 0 {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 23938716
	ac = u
y:
	Fn27005(m, c, ac, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bK <= 0 {
		goto j
	}
	i = b
	d = c
	j = b
	goto b
aD:
	if 2 <= uint32(e-1) {
		f = b
		g = c
		h = b
		goto c
	}
	goto x
aE:
	if e == 2 {
		goto x
	}
	f = b
	g = c
	h = b
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ac = ab
	goto y
z:
	ad = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad < bL {
		ae = ad
		goto A
	}
	v = Fn25405(m, 16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if v == 0 {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = 23938716
	ae = v
A:
	Fn27005(m, c, ae, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bO {
		i = b
		d = c
		j = b
		goto b
	}
	goto al
ak:
	if e != 2 {
		f = b
		g = c
		h = b
		goto c
	}
	goto z
aj:
	if uint32(e-1) < 2 {
		goto z
	}
	f = b
	g = c
	h = b
	goto c
aG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ae = ad
	goto A
aB:
	aM = bR
	goto aC
k:
	P = 1
	ah = B | P
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ai < 0 {
		goto aH
	}
	aR = ai >> 5
aI:
	if o+P < aR {
		goto an
	}
	y = P
	p = 1
	H = ah
	goto d
aJ:
	bY = Fn24726(m, b, l2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn27005(m, c, bY, l2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b1 {
		i = b
		d = c
		j = b
		goto b
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aP&1 != 0 {
		goto aK
	}
	aQ = aP & 30
aL:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aQ)
	goto k
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aN < 0 {
		goto aM
	}
	aO = aN >> 5
aN:
	if 0 < aO {
		goto aJ
	}
	goto k
aM:
	aO = bS
	goto aN
az:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ag = af
	goto w
aK:
	aQ = 2
	goto aL
aH:
	aR = b2
	goto aI
aw:
	aT = 2
	goto ax
aq:
	aW = b7
	goto ar
as:
	y = C
	p = aU
	H = aV
	goto d
at:
	aX = I
	goto au
ao:
	a1 = I
	goto ap
O:
	bc = cc
	goto P
Q:
	bd = I
	goto R
S:
	if bb == 0 {
		bf = F
		bg = D
		bh = Q
		bi = G
		bj = E
		goto m
	}
	bl = F
	bm = D
	bn = Q
	bo = 1
	bp = G
	bq = E
	goto q
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	an = am
	goto s
ab:
	bs = cl
	goto ac
X:
	if uint32(p-1) < 2 {
		goto p
	}
	f = b
	g = c
	h = b
	goto c
Y:
	bu = cn
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	as = q
	goto h
T:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[268]))))
	bv = ct
	goto U
}
func Fn25337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, a5, b, a6, a7, a8, a9, ba, bb, bc, E, ap, bd, F, be, o int32
	var bf, bg, p, aq, bh, q, bi, G, bj, H, I, J, ar, as, at, K int32
	var au, L, r, av, bk, s, bl, N, bm, O, P, Q, aw, ax, ay, R int32
	var az, S, t, aA, bn, u, bo, T, bp, U, V, W, aB, aC, aD, X int32
	var aE, Y, h, v, bq, br, bs, bt, bu, aF, w, bv, bw, bx, by, aG int32
	var x, bz, bA, bB, Z, aH, bC, aa, bD, y, bE, bF, bG, bH, bI, bJ int32
	var z, aI, bK, A, bL, aJ, bM, ab, ac, ad, aK, aL, aM, ae, aN, af int32
	var B, bN, bO, bP, bQ, aO, bR, bS, bT, bU, k, bV, bW, bX, bY, d int32
	var bZ, f, b0, b1, b2, c, b3, b4, b5, b6, aP, aQ, aR, aS, ag, b7 int32
	var aT, ah, aU, ai, b8, aj, aV, ak, b9, al, aW, am, ca, an, aX, cb int32
	var aY, g, cc, ao, cd, aZ, ce, cf, cg, a0, a1, C, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, a2, l, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, i, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, e, cL, cM int32
	var cN, cO, n int32
	var a3, a4, D, cP, cQ int64
	_, _, _, _ = bt, bQ, co, cq
	j = 0
	a5 = m.G0
	b = a5 - 240
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < a6 {
		n = j
		goto e
	}
	switch l1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	n = j
e:
	m.G0 = b + 240
	return n
G:
	if e == 0 {
		n = j
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	m.T0[cN].(func(*base.Module, int32))(m, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	n = j
	goto e
b:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cL {
		goto G
	}
	n = e
	goto e
F:
	cJ = Fn25333(m, l0, 8828907, l2)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	e = cJ
	goto b
E:
	k = Fn25333(m, l0, 8869579, l2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bW = Fn25546(m, l0, 8514385, b+128, 32, b+40)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW <= 0 {
		e = k
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 < bY {
		e = k
		goto b
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if cP|(cQ^7237954635114312819) != 0 {
		e = k
		goto b
	}
	d = b + 40
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bZ {
		goto g
	}
	f = Fn25405(m, 28)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if f == 0 {
		goto H
	}
	b2 = m.G0
	c = b2 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 23949224
	b3 = Fn26997(m, f+4, 15796, 15813, 1, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = 23949256
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < b5 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch b6 {
	case 0:
		ah = 9355702
		goto i
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[269])))
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, _consts[270]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	E = b + 120
	ap = 8991430
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	bd = Fn27955(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bd
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 137
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(F)
	be = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if F < be {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(E)))
	o = b + 40
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(o))) = 23948564
	*(*int32)(unsafe.Add(a, uint32(o))) = 23941996
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	Fn25547(m, l0, b+16, o, b+188)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < bg {
		goto f
	}
	p = b + 112
	aq = 8488184
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	bh = Fn27955(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bh
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if q == bi {
		goto K
	}
L:
	r = b + 104
	av = 8717969
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	bk = Fn27955(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bk
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if s == bl {
		goto M
	}
N:
	t = b + 96
	aA = 8797622
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	bn = Fn27955(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bn
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if u != bo {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		h = T
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	U = 0
	if u == U {
		Y = U
		goto m
	}
	V = T
	W = bp
	aB = u
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aC == aD {
		goto P
	}
	Y = aC - aD
m:
	if Y != 0 {
		goto f
	}
	h = T
d:
	v = b + 192
	bq = Fn27955(m, v)
	a = m.M
	br = 95
	*(*uint16)(unsafe.Add(a, uint32(bq+v))) = uint16(br)
	bs = Fn27955(m, v)
	a = m.M
	bt = Fn27949(m, bs+v, h)
	a = m.M
f:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch bu {
	case 0:
		aF = 9355702
		goto n
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a9 = Fn25333(m, l0, 8877405, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = a9
	goto b
B:
	a7 = Fn25333(m, l0, 8821324, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		e = a7
		goto b
	}
a:
	return 0
K:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		h = G
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	H = 0
	if q == H {
		L = H
		goto o
	}
	I = G
	J = bj
	ar = q
S:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if as == at {
		goto T
	}
	L = as - at
o:
	if L == 0 {
		h = G
		goto d
	}
	goto L
T:
	K = 1
	au = ar - K
	if au != 0 {
		I = I + K
		J = J + K
		ar = au
		goto S
	}
	L = H
	goto o
M:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		h = N
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	O = 0
	if s == O {
		S = O
		goto p
	}
	P = N
	Q = bm
	aw = s
U:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ax == ay {
		goto V
	}
	S = ax - ay
p:
	if S == 0 {
		h = N
		goto d
	}
	goto N
V:
	R = 1
	az = aw - R
	if az != 0 {
		P = P + R
		Q = Q + R
		aw = az
		goto U
	}
	S = O
	goto p
P:
	X = 1
	aE = aB - X
	if aE != 0 {
		V = V + X
		W = W + X
		aB = aE
		goto O
	}
	Y = U
	goto m
c:
	aO = Fn25333(m, l0, b+192, l2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bS == 0 {
		e = aO
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25407(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e = aO
	goto b
q:
	Z = b + 32
	aH = 8424726
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH
	bC = Fn27955(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bC
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 49
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aa)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bD <= aa {
		goto W
	}
X:
	Fn25392(m, b+128, b+40)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bG != 0 {
		goto Y
	}
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < bJ {
		goto c
	}
	z = b + 24
	aI = 8800164
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	bK = Fn27955(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bK
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if A != bL {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A != 0 {
		goto aa
	}
ab:
	B = b + 192
	bN = Fn27955(m, B)
	a = m.M
	bO = 95
	*(*uint16)(unsafe.Add(a, uint32(bN+B))) = uint16(bO)
	bP = Fn27955(m, B)
	a = m.M
	bQ = Fn27949(m, bP+B, aJ)
	a = m.M
	goto c
j:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch by {
	case 0:
		aG = 9355702
		goto r
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bv != 106 {
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bw != 97 {
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if bx == 0 {
		goto q
	}
	goto j
n:
	w = aF
	goto s
Q:
	aF = l0 + 5
	goto n
R:
	w = l0 + 5
	goto s
t:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bz != 107 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bA != 111 {
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if bB != 0 {
		goto c
	}
	goto q
r:
	x = aG
	goto t
ac:
	aG = l0 + 5
	goto r
ad:
	x = l0 + 5
	goto t
W:
	a4 = *(*int64)(unsafe.Add(a, uint32(Z)))
	y = b + 232
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(y))) = 23948564
	*(*int32)(unsafe.Add(a, uint32(y))) = 23941996
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn25547(m, l0, b+8, y, b+188)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto X
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn25407(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto Z
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = 0
	if A == ab {
		af = ab
		goto u
	}
	ac = aJ
	ad = bM
	aK = A
ae:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aL == aM {
		goto af
	}
	af = aL - aM
u:
	if af != 0 {
		goto c
	}
	goto ab
af:
	ae = 1
	aN = aK - ae
	if aN != 0 {
		ac = ac + ae
		ad = ad + ae
		aK = aN
		goto ae
	}
	af = ab
	goto u
k:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 < cB {
		e = k
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, i, k, l2)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	m.T0[cH].(func(*base.Module, int32))(m, i)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = cE
	goto b
g:
	i = 0
	goto k
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < b1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	i = 0
	goto k
h:
	m.G0 = c + 96
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx <= 0 {
		i = f
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.T0[cz].(func(*base.Module, int32))(m, f)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto g
v:
	ai = Fn26784(m, 8581250, aU, c+84)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aV = 0
	if base.B2i32(aj <= aV)&base.B2i32(aj != -127) == aV {
		goto ag
	}
	ak = Fn26786(m, ai, 8524262, 0, c+84)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aW = 0
	if base.B2i32(al <= aW)&base.B2i32(al != -127) == aW {
		goto ah
	}
	am = Fn26786(m, ak, 8725705, 0, c+84)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aX = 0
	if base.B2i32(an <= aX)&base.B2i32(an != -127) == aX {
		goto ai
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cb
	aY = 0
aj:
	g = Fn26780(m, am, aY, c+84)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if g == 0 {
		l = ao
		goto w
	}
	if 0 < ao {
		l = ao
		goto w
	}
	cd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 24307284
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aZ
	if d != 0 {
		goto ak
	}
al:
	C = 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch <= 0 {
		goto am
	}
	Fn26629(m, c+20)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
an:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, f, c+20, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn26647(m, c+20)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a2 <= 0 {
		aY = g
		goto aj
	}
	l = a2
w:
	if l <= 0 {
		goto l
	}
	if l == 8 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < cs {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
l:
	if g == 0 {
		goto y
	}
	Fn26767(m, g)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
y:
	if am == 0 {
		goto z
	}
	Fn26767(m, am)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
z:
	if ak == 0 {
		goto A
	}
	Fn26767(m, ak)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
A:
	if ai == 0 {
		goto h
	}
	Fn26767(m, ai)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto h
i:
	aU = ah
	goto v
I:
	ah = l0 + 19
	goto i
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ != 0 {
		ah = aQ
		goto i
	}
	aR = 9355702
	aS = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aS != 0 {
		goto ao
	}
	ag = aR
ap:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if b7 == 64 {
		goto aq
	}
	aT = ag
ar:
	aU = aT
	goto v
ao:
	ag = aS
	goto ap
aq:
	aT = aR
	goto ar
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	goto A
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	goto z
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	goto y
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ce {
		C = aZ
		goto x
	}
	if g != 0 {
		goto as
	}
	a1 = 1
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	goto al
as:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+88))
	a0 = Fn26820(m, cf+20, cg, c+92)
	a = m.M
	if a0 != 0 {
		C = a0
		goto x
	}
	a1 = 17
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = C
	ci = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Fn26639(m, c+20, 1, c+88, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	goto an
}
func Fn25445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, bJ, x, h, bK, q, bL, bM, aK, bN, bO, e, bP, bQ, aL, g int32
	var y, aM, aN, X, bR, z, aO, J, aP, bS, aQ, aR, aS, b, i, j int32
	var aT, f, Y, Z, bT, bU, n, bV, aU, A, aa, ab, ac, bW, bX, bY int32
	var K, bZ, b0, aV, b1, aW, B, r, c, aX, ad, b2, aY, L, b3, aZ int32
	var ae, b4, a0, N, af, a1, b5, ag, a2, a3, a4, ah, a5, O, b6, a6 int32
	var a7, P, ai, o, b7, a8, a9, s, Q, R, C, ba, b8, bb, b9, aj int32
	var ak, ca, S, bc, bd, al, be, cb, am, T, an, bf, bg, bh, t, cc int32
	var bi, ao, cd, D, ce, ap, aq, bj, bk, ar, bl, as, bm, bn, bo, bp int32
	var bq, E, br, bs, bt, bu, F, bv, at, cf, bw, cg, ch, bx, by, ci int32
	var cj, au, ck, cl, U, bz, p, av, aw, bA, ax, cm, cn, bB, bC, co int32
	var cp, cq, ay, az, bD, aA, bE, cr, cs, V, bF, ct, cu, u, v, d int32
	var cv, cw, k, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, w, cL, bG, cM, cN, cO, cP, cQ, cR, cS, aB, aC, cT, cU, cV int32
	var W, aD, cW, cX, cY, G, H, cZ, bH, bI, aE, c0, c1, c2, aF, aG int32
	var c3, c4, c5, I, aH, c6, c7, c8, c9, da, db int32
	var aI, aJ int64
	_, _, _, _, _, _, _ = bZ, ck, cz, cB, cF, cH, cJ
	l = 0
	bJ = m.G0
	x = bJ + -64
	m.G0 = x
	h = Fn25405(m, 96)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if h != 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bM {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	aK = Fn25405(m, 96)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aK == 0 {
		goto t
	}
	e = Fn25972(m, aK)
	a = m.M
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aJ
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(e))) = 24277392
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bQ {
		aF = l1
		aG = l
		goto g
	}
	aL = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(aL) {
		goto u
	}
	y = g
v:
	aM = y << 6
	if 67108863 < uint32(g) {
		goto w
	}
	aN = aM | 4
x:
	X = Fn25405(m, aN)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if X == 0 {
		f = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	z = X + 4
	aO = y & 7
	if aO != 0 {
		goto y
	}
	aS = z
z:
	if uint32((y-1)&67108863) < 7 {
		f = z
		goto h
	}
	b = aS
A:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(i)
	j = 24307284
	*(*int32)(unsafe.Add(a, uint32(b+448))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aT = b + 512
	if aT != aM+z {
		b = aT
		goto A
	}
	f = z
h:
	if g <= 0 {
		n = l
		goto i
	}
	Y = g << 2
	Z = Fn25405(m, Y)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if Z == 0 {
		n = l
		goto i
	}
	if Y != 0 {
		goto B
	}
C:
	Fn25407(m, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	n = Z
i:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < bV {
		goto D
	}
E:
	if 0 < g {
		goto F
	}
	aW = 0
	u = aW
	v = aW
j:
	d = Fn25405(m, 124)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if d == 0 {
		aB = u
		aC = v
		goto k
	}
	cw = m.G0
	k = cw - 80
	m.G0 = k
	Fn25343(m, k+44, l1, 1, l2)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn25343(m, k+8, l1, 0, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948148
	cz = Fn25528(m, d+4, k+8)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn25528(m, d+40, k+44)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn25541(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn25528(m, d+76, cD)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn25523(m, k+8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn25523(m, k+44)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23949124
	w = Fn25405(m, 16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if w != 0 {
		goto G
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bG
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bG
	if v != 0 {
		goto H
	}
I:
	if u != 0 {
		goto J
	}
K:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cS {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
l:
	m.G0 = k + 80
	G = 0
	H = d
c:
	Fn25407(m, n)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if f == 0 {
		aF = G
		aG = H
		goto g
	}
	bH = f - 4
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI != 0 {
		goto L
	}
M:
	Fn24872(m, bH)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aF = G
	aG = H
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	m.T0[c4].(func(*base.Module, int32))(m, e)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	I = aF
	aH = aG
m:
	if h != 0 {
		goto N
	}
O:
	if I != 0 {
		goto P
	}
n:
	m.G0 = x - -64
	return aH
a:
	return 0
s:
	q = Fn25972(m, h)
	a = m.M
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(q)+72)) = aI
	bL = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(q))) = 24277392
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = aI
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = aI
	goto f
t:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bO {
		I = l1
		aH = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	I = l1
	aH = l
	goto m
u:
	y = aL
	goto v
w:
	aN = -1
	goto x
y:
	J = z
	aP = aO
Q:
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(J))) = 24307284
	aQ = J - -64
	aR = aP - 1
	if aR != 0 {
		J = aQ
		aP = aR
		goto Q
	}
	aS = aQ
	goto z
B:
	base.MemoryFill(m, Z, int32(0), Y)
	goto C
d:
	aD = 0
	if W == aD {
		G = l1
		H = aD
		goto c
	}
	cW = Fn23371(m, W)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn24872(m, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	G = l1
	H = aD
	goto c
k:
	if aC == 0 {
		W = aB
		goto d
	}
	cT = Fn23371(m, aC)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn24872(m, cT)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	W = aB
	goto d
F:
	B = 0
	r = l
R:
	c = f + B<<6
	aX = 46
	ad = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aY < ad {
		goto S
	}
	L = aY >> 5
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aZ&2 != 0 {
		goto U
	}
	ae = b3
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = base.I32_extend16_s(aZ)
	if a0 < 0 {
		goto W
	}
	N = a0 >> 5
X:
	if ad < N {
		goto Y
	}
	af = N
Z:
	a1 = 0
	b5 = m.G0
	ag = b5 - 16
	m.G0 = ag
	*(*uint16)(unsafe.Add(a, uint32(ag)+14)) = uint16(aX)
	a2 = N - af
	if L < a2 {
		goto aa
	}
	a3 = a2
ab:
	a4 = 0
	if a4 <= L {
		goto ac
	}
	ah = a4
ad:
	if ah <= 0 {
		P = a1
		goto o
	}
	a5 = ah << 1
	O = ae + af<<1
ae:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if aX == b6 {
		goto af
	}
	a6 = 2
	a7 = a5 - a6
	if a7 != 0 {
		a5 = a7
		O = O + a6
		goto ae
	}
	P = a1
o:
	m.G0 = ag + 16
	if P != 0 {
		goto ag
	}
	ai = -1
ah:
	if ai < 0 {
		U = r
		goto p
	}
	o = ai + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if a8 < 0 {
		goto ai
	}
	a9 = a8 >> 5
aj:
	if o == a9 {
		U = r
		goto p
	}
	s = f + 16
	Q = 0
	R = n
	C = -1
ak:
	if Q == B {
		F = C
		goto e
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(s-12))))
	if ba&1 != 0 {
		goto al
	}
	bb = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = base.I32_extend16_s(ba)
	if aj&2 != 0 {
		goto am
	}
	ak = b9
an:
	ca = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if aj < 0 {
		goto ao
	}
	S = aj >> 5
ap:
	bc = S & (S >> 31)
	bd = S - bc
	if o < bd {
		goto aq
	}
	al = bd
ar:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if be&1 != 0 {
		E = 255
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = base.I32_extend16_s(be)
	if am < 0 {
		goto as
	}
	T = am >> 5
at:
	if bb < T {
		goto au
	}
	an = T
av:
	bf = T - an
	if o < bf {
		goto aw
	}
	bg = bf
ax:
	bh = 0
	if bh <= o {
		goto ay
	}
	t = bh
az:
	if ak == 0 {
		goto aA
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = bc << 1
	ao = ak + bi
	if al < 0 {
		goto aB
	}
	D = al
aC:
	ce = base.B2i32(t < D)
	ap = base.B2i32(D < t) - ce
	if t < D {
		goto aD
	}
	aq = D
aE:
	if aq <= 0 {
		E = ap
		goto b
	}
	if am&2 != 0 {
		goto aF
	}
	bj = cc
aG:
	bk = an<<1 + bj
	if bk == ao {
		E = ap
		goto b
	}
	ar = bk
	bl = aq + 1
	as = ao
aH:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if bm == bn {
		goto aI
	}
	E = int32(uint32(bm-bn)>>15) | 1
b:
	br = base.I32_extend8_s(E)
aJ:
	bs = br
aK:
	if bs != 0 {
		F = C
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if bt == 0 {
		goto aL
	}
	if bt&1 != 0 {
		goto aM
	}
	bu = C
aN:
	F = bu
e:
	bv = Q + 1
	if g != bv {
		s = s - -64
		Q = bv
		R = R + 4
		C = F
		goto ak
	}
	at = Fn26645(m, x, c, 0, o)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if F != -1 {
		au = r
		goto q
	}
	bw = n + B<<2
	cg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cg != 0 {
		au = r
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if bx < 0 {
		goto aO
	}
	by = bx >> 5
aP:
	Fn26690(m, at, by)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn26070(m, h, at, 1, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = 3
	au = r + 1
q:
	ck = Fn26647(m, at)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	U = au
p:
	bz = B + 1
	if bz != g {
		B = bz
		r = U
		goto R
	}
	p = f
	av = n
	aw = 0
	bA = g
	ax = U
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if cm == 0 {
		goto aR
	}
	Fn26070(m, e, p, 2, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ay = aw + 1
	az = ax
aS:
	bD = bA - 1
	if bD != 0 {
		p = p - -64
		av = av + 4
		aw = ay
		bA = bD
		ax = az
		goto aQ
	}
	aA = 0
	if aA < az {
		goto aT
	}
	V = aA
aU:
	if ay <= 0 {
		u = V
		v = aA
		goto j
	}
	bF = Fn26071(m, e, l2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cu {
		aB = V
		aC = bF
		goto k
	}
	u = V
	v = bF
	goto j
aV:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	G = l1
	H = 0
	goto c
D:
	aU = l0 + 4
	A = 0
	aa = f
	ab = n
aW:
	ac = 0
	if A < ac {
		K = ac
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bW <= A {
		K = ac
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+A<<2)))
	K = bY
r:
	if K == 0 {
		goto aV
	}
	bZ = Fn26653(m, aa, K)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	aV = A + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV < b1 {
		A = aV
		aa = aa - -64
		ab = ab + 4
		goto aW
	}
	goto E
S:
	L = b2
	goto T
U:
	ae = c + 6
	goto V
W:
	N = b4
	goto X
Y:
	af = ad
	goto Z
aa:
	a3 = L
	goto ab
ac:
	ah = a3
	goto ad
af:
	P = O
	goto o
ag:
	ai = (P - ae) >> 1
	goto ah
ai:
	a9 = b7
	goto aj
al:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bs = (b8 ^ -1) & 1
	goto aK
am:
	ak = s - 10
	goto an
ao:
	S = ca
	goto ap
aq:
	al = o
	goto ar
as:
	T = cb
	goto at
au:
	an = bb
	goto av
aw:
	bg = o
	goto ax
ay:
	t = bg
	goto az
aA:
	br = base.I32_extend8_s(base.B2i32(t != 0))
	goto aJ
aB:
	cd = Fn26892(m, ao+bi)
	a = m.M
	D = cd
	goto aC
aD:
	aq = t
	goto aE
aF:
	bj = c + 6
	goto aG
aI:
	bo = 2
	bp = 1
	bq = bl - bp
	if bp < bq {
		ar = ar + bo
		bl = bq
		as = as + bo
		goto aH
	}
	E = ap
	goto b
aL:
	*(*int32)(unsafe.Add(a, uint32(R))) = 3
	F = C
	goto e
aM:
	bu = Q
	goto aN
aO:
	by = ch
	goto aP
aR:
	cn = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(p+4))))
	if bB < 0 {
		goto aX
	}
	bC = bB >> 5
aY:
	Fn26690(m, p, bC)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn26070(m, h, p, 2, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ay = aw
	az = ax + 1
	goto aS
aX:
	bC = cn
	goto aY
aT:
	bE = Fn26071(m, h, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cs {
		W = bE
		goto d
	}
	V = bE
	goto aU
G:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = 23949108
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = w
	goto l
H:
	cM = Fn23371(m, v)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn24872(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto I
J:
	cP = Fn23371(m, u)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn24872(m, cP)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto K
L:
	aE = bI<<6 + f + -64
aZ:
	c0 = Fn26647(m, aE)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != f {
		aE = aE + -64
		goto aZ
	}
	goto M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	m.T0[c7].(func(*base.Module, int32))(m, h)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto O
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	m.T0[da].(func(*base.Module, int32))(m, I)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto n
	goto n
}
