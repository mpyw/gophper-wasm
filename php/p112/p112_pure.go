//go:build !arm64 && !amd64

package p112

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p111"
	"unsafe"
)

func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e0, ai, bC, aK, aL, e1, e2, aj, e3, e4, e5, c, e6, e7, y, e8 int32
	var e9, fa, fb, fc, fd, bD, fe, bE, ff, fg, b, fh, bF, fi, fj, fk int32
	var ak, fl, e, fm, n, o, bG, al, bH, fn, bI, bJ, bK, bL, bM, bN int32
	var aM, fo, bO, bP, aN, bQ, bR, bS, aO, z, fp, fq, p, q, bT, am int32
	var bU, fr, bV, bW, bX, bY, bZ, b0, aP, fs, b1, b2, aQ, b3, b4, b5 int32
	var aR, A, ft, fu, fv, d, fw, j, b6, fx, b7, fy, fz int32
	var b8, aS, b9, aT, aU, ca, an, fA, fB, fC, fD, fE, aV, B, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, fF, fG, fH, fI, fJ, r, fK int64
	var cm, aW, cn, co, ao, cp, cq, fL, C, fM, cr, aX, cs, ct, D, cu int64
	var cv, fN, cw, fO, E, cx, cy, aY, cz, cA, cB, ap, aZ, cC, cD, cE int64
	var F, fP, cF, a0, cG, cH, aq, cI, cJ, fQ, ar, fR, a1, cK, cL, G int64
	var cM, cN, fS, cO, cP, fT, as, a2, cQ, H, I, cR, a3, cS, cT, cU int64
	var cV, at, a4, a5, cW, cX, a6, J, cY, a7, cZ, c0, c1, a8, f, a9 int64
	var g, fU, fV, ba, fW, fX, c2, fY, K, c3, k, bb, fZ, f0, f1, s int64
	var c4, c5, c6, bc, t, au, c7, c8, c9, L, av, aw, da, db, N, dc int64
	var dd, bd, ax, de, df, O, P, u, Q, be, dg, dh, di, ay, dj, dk int64
	var dl, dm, bf, dn, do, R, f2, f3, dp, f4, bg, dq, f5, f6, dr, ds int64
	var dt, du, dv, dw, f7, dx, dy, f8, S, f9, dz, bh, dA, dB, az, dC int64
	var dD, ga, T, gb, dE, bi, dF, dG, U, dH, dI, gc, dJ, gd, V, dK int64
	var dL, bj, dM, dN, dO, aA, bk, dP, dQ, dR, W, ge, dS, bl, dT, dU int64
	var aB, dV, dW, gf, aC, gg, bm, dX, dY, X, dZ, d0, gh, d1, d2, gi int64
	var aD, bn, d3, Y, Z, d4, bo, d5, d6, d7, d8, aE, bp, bq, d9, ea int64
	var br, aa, eb, bs, ec, ed, ee, bt, h, bu, i, gj, gk, bv, gl, gm int64
	var ef, gn, ab, eg, l, bw, gp, gq, gr, v, eh, ei, ej, bx, w, aF int64
	var ek, el, em, ac, aG, aH, en, eo, ad, ep, eq, by, aI, er, es, ae int64
	var af, x, ag, bz, et, eu, ev, aJ, ew, ex, ey, ez, bA, eA, eB, ah int64
	var gs, gt, eC, gu, bB, eD, gv, gw, eE, eF, eG, eH, eI, eJ, gx, eK int64
	var eL, gy, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	_ = fa
	e0 = m.G0
	ai = e0 - 16
	m.G0 = ai
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = bC - 8
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj-8))))
	if e3 == 0 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(aj-16)))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if e6 == 0 {
		goto q
	}
r:
	if l2 != 0 {
		goto s
	}
	bE = 0
	Fn8924(m, bE, 2, 8655505, bE)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
b:
	m.G0 = ai + 16
	return
o:
	e1 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	Fn146(m, e1)
	a = m.M
	e2 = m.ExcPending
	if e2 == 0 {
		goto b
	}
a:
	return
p:
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	Fn146(m, e4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto b
t:
	fg = *(*int32)(unsafe.Add(a, uint32(aj-12)))
	if fg == 2 {
		goto u
	}
	d = Fn322(m, aL)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b6 = 0
	base.MemoryFill(m, d+72, b6, int32(104))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	eM = *(*int64)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto v
	}
	eN = 0 - eM
w:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto x
	}
	eP = 0 - eO
y:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if j != 0 {
		goto z
	}
	eR = 0 - eQ
A:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if j != 0 {
		goto B
	}
	eT = 0 - eS
C:
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if j != 0 {
		goto D
	}
	eV = 0 - eU
E:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if j != 0 {
		goto F
	}
	eX = 0 - eW
G:
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if j != 0 {
		goto H
	}
	eZ = 0 - eY
I:
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = eZ
	Fn338(m, d, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	Fn341(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	b7 = d
J:
	fy = *(*int32)(unsafe.Add(a, uint32(aK)))
	Fn320(m, fy)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b7
	goto b
q:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if e7 == 0 {
		goto t
	}
	goto r
s:
	y = Fn10019(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = y + 16
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = Fn10001(m, e9, 0, 8655499, ai)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fc&64 != 0 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(y)))
	bD = fd - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto b
	}
	Fn9438(m, y)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto b
u:
	b = Fn322(m, aL)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	fi = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if fi == bF {
		goto K
	}
L:
	base.MemoryCopy(m, b+72, c, int32(104))
	Fn338(m, b, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn341(m, b)
	a = m.M
M:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ft == 3 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	b7 = b
	goto J
P:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryFill(m, b+72, int32(0), int32(104))
	b8 = *(*int64)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto Q
	}
	aS = 0 - b8
R:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ak != 0 {
		goto S
	}
	aT = 0 - b9
T:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if ak != 0 {
		goto U
	}
	ca = 0 - aU
V:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	if aS|(aU|aT) != 0 {
		goto W
	}
X:
	if ak != 0 {
		goto Y
	}
	an = 1
Z:
	fA = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if fA == 0 {
		goto aa
	}
	e = Fn325(m, c)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(e)+40))
	B = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if B < 0 {
		goto ab
	}
	if uint64(B) < 1000000 {
		cl = aV
		goto ac
	}
	cg = 1000000
	ch = base.I64_div_u_s(B, cg)
	ci = aV + ch
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ci
	cj = ci
	ck = B - ch*cg
ad:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ck
	cl = cj
ac:
	fF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	fG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fH - (fG*60+fF*3600+cl)*an
	Fn341(m, b)
	a = m.M
	fI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	fJ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	r = fI - fJ*an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	if r == -9999999 {
		goto i
	}
	if r < 0 {
		goto ae
	}
	ao = r
af:
	if ao < 1000000 {
		goto i
	}
	cp = 1000000
	cq = base.I64_div_u_s(ao, cp)
	fL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq + fL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao - cq*cp
i:
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if C == -9999999 {
		goto e
	}
	if C < 0 {
		goto ag
	}
	D = C
ah:
	if 60 <= D {
		goto ai
	}
	if D == -9999999 {
		goto e
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	E = fO
aj:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if E < 0 {
		goto ak
	}
	ap = E
	aZ = cx
al:
	if 60 <= ap {
		goto am
	}
	F = aZ
an:
	if F < 0 {
		goto ao
	}
	aq = F
ap:
	if aq < 24 {
		goto e
	}
	cI = 24
	cJ = base.I64_div_u_s(aq, cI)
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ + fQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq - cJ*cI
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ar <= 0 {
		goto aq
	}
	G = ar
ar:
	if 13 <= G {
		goto as
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)))
	as = G
	a2 = fT
at:
	n = b + 8
	o = b + 16
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(a2 == 1970)&base.B2i32(as == 1) == 0 {
		goto au
	}
	dm = cQ - 1
	bf = dm + 719468
	if bf < 0 {
		goto av
	}
	dn = bf
aw:
	do = base.I64_div_s(dn, int64(146097))
	R = do*-146097 + bf
	f2 = base.I64_div_u_s(R, int64(36524))
	f3 = base.I64_div_u_s(R, int64(146096))
	dp = 1460
	f4 = base.I64_div_u_s(R, dp)
	bg = f2 + R - (f3 + f4)
	dq = base.I64_div_u_s(bg, int64(365))
	*(*int64)(unsafe.Add(a, uint32(b))) = dq + do*400
	f5 = base.I64_div_u_s(bg, dp)
	f6 = base.I64_div_u_s(bg, int64(36500))
	dr = R - f5 + f6 + dq*-365
	ds = 5
	dt = 2
	du = dr*ds + dt
	dv = 153
	dw = base.I64_div_u_s(du, dv)
	f7 = base.I64_div_u_s(dw*dv+dt, ds)
	*(*int64)(unsafe.Add(a, uint32(o))) = dr - f7 + 1
	if uint64(du) < 1530 {
		goto ax
	}
	dx = -9
ay:
	dy = dx + dw
	*(*int64)(unsafe.Add(a, uint32(n))) = dy
	f8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f8 + base.I64_extend_i32_u(base.B2i32(dy < 3))
az:
	Fn338(m, b, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn324(m, e)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
aA:
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if S == -9999999 {
		goto j
	}
	if S < 0 {
		goto aB
	}
	az = S
aC:
	if az < 1000000 {
		goto j
	}
	dC = 1000000
	dD = base.I64_div_u_s(az, dC)
	ga = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD + ga
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az - dD*dC
j:
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if T == -9999999 {
		goto f
	}
	if T < 0 {
		goto aD
	}
	U = T
aE:
	if 60 <= U {
		goto aF
	}
	if U == -9999999 {
		goto f
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	V = gd
aG:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if V < 0 {
		goto aH
	}
	aA = V
	bk = dK
aI:
	if 60 <= aA {
		goto aJ
	}
	W = bk
aK:
	if W < 0 {
		goto aL
	}
	aB = W
aM:
	if aB < 24 {
		goto f
	}
	dV = 24
	dW = base.I64_div_u_s(aB, dV)
	gf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dW + gf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB - dW*dV
f:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aC <= 0 {
		goto aN
	}
	X = aC
aO:
	if 13 <= X {
		goto aP
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)))
	aD = X
	bn = gi
aQ:
	p = b + 8
	q = b + 16
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(bn == 1970)&base.B2i32(aD == 1) == 0 {
		goto aR
	}
	ez = d3 - 1
	bA = ez + 719468
	if bA < 0 {
		goto aS
	}
	eA = bA
aT:
	eB = base.I64_div_s(eA, int64(146097))
	ah = eB*-146097 + bA
	gs = base.I64_div_u_s(ah, int64(36524))
	gt = base.I64_div_u_s(ah, int64(146096))
	eC = 1460
	gu = base.I64_div_u_s(ah, eC)
	bB = gs + ah - (gt + gu)
	eD = base.I64_div_u_s(bB, int64(365))
	*(*int64)(unsafe.Add(a, uint32(b))) = eD + eB*400
	gv = base.I64_div_u_s(bB, eC)
	gw = base.I64_div_u_s(bB, int64(36500))
	eE = ah - gv + gw + eD*-365
	eF = 5
	eG = 2
	eH = eE*eF + eG
	eI = 153
	eJ = base.I64_div_u_s(eH, eI)
	gx = base.I64_div_u_s(eJ*eI+eG, eF)
	*(*int64)(unsafe.Add(a, uint32(q))) = eE - gx + 1
	if uint64(eH) < 1530 {
		goto aU
	}
	eK = -9
aV:
	eL = eK + eJ
	*(*int64)(unsafe.Add(a, uint32(p))) = eL
	gy = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gy + base.I64_extend_i32_u(base.B2i32(eL < 3))
aW:
	goto M
K:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if fj == 0 {
		goto P
	}
	goto L
Q:
	aS = b8
	goto R
S:
	aT = b9
	goto T
U:
	ca = aU
	goto V
W:
	Fn338(m, b, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto X
Y:
	an = -1
	goto Z
aa:
	fB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	fC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	fD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE - (fC*60+fB*3600+fD)*an
	Fn341(m, b)
	a = m.M
	goto aA
ab:
	cb = -1
	cc = B ^ cb
	cd = 1000000
	ce = base.I64_div_u_s(cc, cd)
	cf = aV + (ce ^ cb)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cf
	cj = cf
	ck = ce*cd - cc + 999999
	goto ad
ae:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	cm = -1
	aW = 1000000
	cn = base.I64_div_u_s(r^cm, aW)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fK + (cn ^ cm)
	co = r + cn*aW + aW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	ao = co
	goto af
ag:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cr = -1
	aX = 60
	cs = base.I64_div_u_s(C^cr, aX)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fM + (cs ^ cr)
	ct = C + cs*aX + aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	D = ct
	goto ah
ai:
	cu = 60
	cv = base.I64_div_u_s(D, cu)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cw = cv + fN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D - cv*cu
	E = cw
	goto aj
ak:
	cy = -1
	aY = 60
	cz = base.I64_div_u_s(E^cy, aY)
	cA = cx + (cz ^ cy)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	cB = E + cz*aY + aY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	ap = cB
	aZ = cA
	goto al
am:
	cC = 60
	cD = base.I64_div_u_s(ap, cC)
	cE = aZ + cD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap - cD*cC
	F = cE
	goto an
ao:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cF = -1
	a0 = 24
	cG = base.I64_div_u_s(F^cF, a0)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fP + (cG ^ cF)
	cH = F + cG*a0 + a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	aq = cH
	goto ap
aq:
	fR = *(*int64)(unsafe.Add(a, uint32(b)))
	a1 = 12
	cK = base.I64_div_s(0-ar, a1)
	*(*int64)(unsafe.Add(a, uint32(b))) = fR + (cK ^ -1)
	cL = ar + cK*a1 + a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	G = cL
	goto ar
as:
	cM = 12
	cN = base.I64_div_u_s(G, cM)
	fS = *(*int64)(unsafe.Add(a, uint32(b)))
	cO = cN + fS
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	cP = G - cN*cM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	as = cP
	a2 = cO
	goto at
au:
	H = as
	I = cQ
	cR = as
	a3 = a2
aX:
	if uint64(I-146097) <= 18446744073709259422 {
		goto aY
	}
	at = I
	a4 = a3
aZ:
	if H <= 0 {
		goto a0
	}
	J = H
	cY = cR
	a7 = a4
a1:
	if 13 <= J {
		goto a2
	}
	f = J
	a9 = cY
	g = a7
a3:
	if g&3 != 0 {
		al = 9748688
		goto k
	}
	fU = base.I64_rem_s(g, int64(100))
	if fU != 0 {
		al = 9748624
		goto k
	}
	fV = base.I64_rem_s(g, int64(400))
	if fV == 0 {
		goto a4
	}
	bG = 9748688
a5:
	al = bG
k:
	if 0 < at {
		goto a6
	}
	if f <= 0 {
		Q = a9
		goto a7
	}
	bH = base.I32_wrap_i64(f)
	fn = base.B2i32(f == 1)
	if f == 1 {
		goto a8
	}
	bI = bH - 1
a9:
	ba = g - base.I64_extend_i32_u(fn)
	if ba&3 == 0 {
		goto ba
	}
	bM = 9748688
bb:
	c2 = f - 1
	*(*int64)(unsafe.Add(a, uint32(n))) = c2
	fY = int64(*(*int32)(unsafe.Add(a, uint32(bM+bI<<2))))
	K = at + fY
	*(*int64)(unsafe.Add(a, uint32(o))) = K
	if K <= 0 {
		goto bc
	}
	c6 = K
	bc = c2
bd:
	t = bc
	au = c6
	c7 = bc
	bQ = 1
be:
	bR = base.I32_wrap_i64(t)
	c8 = int64(*(*int32)(unsafe.Add(a, uint32(al+bR<<2))))
	if au <= c8 {
		O = t
		P = au
		u = c7
		z = bQ
		goto c
	}
	c9 = t + 1
	*(*int64)(unsafe.Add(a, uint32(n))) = c9
	L = au - c8
	*(*int64)(unsafe.Add(a, uint32(o))) = L
	bS = 1
	if L <= 0 {
		bd = L
		ax = c9
		goto g
	}
	if 11 < t {
		de = L
		goto bf
	}
	av = t
	aw = L
	aO = al + bR<<2 + 4
bg:
	da = int64(*(*int32)(unsafe.Add(a, uint32(aO))))
	if aw <= da {
		goto bh
	}
	db = av + 2
	*(*int64)(unsafe.Add(a, uint32(n))) = db
	N = aw - da
	*(*int64)(unsafe.Add(a, uint32(o))) = N
	if N <= 0 {
		bd = N
		ax = db
		goto g
	}
	dc = av + 1
	if dc <= 11 {
		av = dc
		aw = N
		aO = aO + 4
		goto bg
	}
	de = N
bf:
	df = 13
	O = df
	P = de
	u = df
	z = bS
c:
	if z != 0 {
		H = O
		I = P
		cR = u
		a3 = g
		goto aX
	}
	Q = u
a7:
	if Q <= 0 {
		goto bi
	}
	ay = Q
	dj = g
bj:
	if 13 <= ay {
		goto bk
	}
bl:
	goto az
aY:
	cS = 146097
	cT = base.I64_div_s(I, cS)
	cU = I - cT*cS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	cV = a3 + cT*400
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	at = cU
	a4 = cV
	goto aZ
a0:
	a5 = 12
	cW = base.I64_div_s(0-H, a5)
	cX = a4 + (cW ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	a6 = H + cW*a5 + a5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	J = a6
	cY = a6
	a7 = cX
	goto a1
a2:
	cZ = 12
	c0 = base.I64_div_u_s(J, cZ)
	c1 = a7 + c0
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	a8 = J - c0*cZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	f = a8
	a9 = a8
	g = c1
	goto a3
a4:
	bG = 9748624
	goto a5
g:
	O = ax
	P = bd
	u = ax
	z = bS
	goto c
bh:
	bd = aw
	ax = av + 1
	goto g
bm:
	*(*int64)(unsafe.Add(a, uint32(o))) = s
	*(*int64)(unsafe.Add(a, uint32(n))) = c5 + 1
	dd = 0
	O = dd
	P = s
	u = dd
	z = bN
	goto c
a6:
	t = f
	au = at
	c7 = a9
	bQ = 0
	goto be
a8:
	bI = 12
	goto a9
ba:
	bJ = 9748624
	fW = base.I64_rem_s(ba, int64(400))
	if fW == 0 {
		goto bn
	}
	bK = 9748688
bo:
	fX = base.I64_rem_s(ba, int64(100))
	if fX != 0 {
		goto bp
	}
	bL = bK
bq:
	bM = bL
	goto bb
bn:
	bK = bJ
	goto bo
bp:
	bL = bJ
	goto bq
bc:
	bN = 1
	if f == 1 {
		goto br
	}
	c3 = K
	k = f - 2
	aM = bH - 2
bs:
	fo = base.B2i32(k == 0)
	if k == 0 {
		goto bt
	}
	bO = aM
bu:
	bb = g - base.I64_extend_i32_u(fo)
	if bb&3 == 0 {
		goto bv
	}
bw:
	aN = 9748688
l:
	f1 = int64(*(*int32)(unsafe.Add(a, uint32(aN+bO<<2))))
	s = c3 + f1
	if s <= 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = k
	*(*int64)(unsafe.Add(a, uint32(o))) = s
	c6 = s
	bc = k
	goto bd
br:
	O = 0
	P = K
	u = 0
	z = bN
	goto c
bt:
	bO = 12
	goto bu
bv:
	fZ = base.I64_rem_s(bb, int64(400))
	bP = 9748624
	f0 = base.I64_rem_s(bb, int64(100))
	if f0 != 0 {
		aN = bP
		goto l
	}
	if fZ == 0 {
		aN = bP
		goto l
	}
	goto bw
bx:
	c4 = 1
	c5 = k - c4
	if k+c4 < 2 {
		goto bm
	}
	c3 = s
	k = c5
	aM = aM - 1
	goto bs
bi:
	be = 12
	dg = base.I64_div_s(0-Q, be)
	dh = g + (dg ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = dh
	di = Q + dg*be + be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	ay = di
	dj = dh
	goto bj
bk:
	dk = 12
	dl = base.I64_div_u_s(ay, dk)
	*(*int64)(unsafe.Add(a, uint32(b))) = dj + dl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay - dl*dk
	goto bl
av:
	dn = dm + 573372
	goto aw
ax:
	dx = 3
	goto ay
aB:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dz = -1
	bh = 1000000
	dA = base.I64_div_u_s(S^dz, bh)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f9 + (dA ^ dz)
	dB = S + dA*bh + bh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	az = dB
	goto aC
aD:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dE = -1
	bi = 60
	dF = base.I64_div_u_s(T^dE, bi)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb + (dF ^ dE)
	dG = T + dF*bi + bi
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	U = dG
	goto aE
aF:
	dH = 60
	dI = base.I64_div_u_s(U, dH)
	gc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dJ = dI + gc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U - dI*dH
	V = dJ
	goto aG
aH:
	dL = -1
	bj = 60
	dM = base.I64_div_u_s(V^dL, bj)
	dN = dK + (dM ^ dL)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dN
	dO = V + dM*bj + bj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	aA = dO
	bk = dN
	goto aI
aJ:
	dP = 60
	dQ = base.I64_div_u_s(aA, dP)
	dR = bk + dQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA - dQ*dP
	W = dR
	goto aK
aL:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dS = -1
	bl = 24
	dT = base.I64_div_u_s(W^dS, bl)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge + (dT ^ dS)
	dU = W + dT*bl + bl
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	aB = dU
	goto aM
aN:
	gg = *(*int64)(unsafe.Add(a, uint32(b)))
	bm = 12
	dX = base.I64_div_s(0-aC, bm)
	*(*int64)(unsafe.Add(a, uint32(b))) = gg + (dX ^ -1)
	dY = aC + dX*bm + bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	X = dY
	goto aO
aP:
	dZ = 12
	d0 = base.I64_div_u_s(X, dZ)
	gh = *(*int64)(unsafe.Add(a, uint32(b)))
	d1 = d0 + gh
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	d2 = X - d0*dZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	aD = d2
	bn = d1
	goto aQ
aR:
	Y = aD
	Z = d3
	d4 = aD
	bo = bn
by:
	if uint64(Z-146097) <= 18446744073709259422 {
		goto bz
	}
	aE = Z
	bp = bo
bA:
	if Y <= 0 {
		goto bB
	}
	aa = Y
	eb = d4
	bs = bp
bC:
	if 13 <= aa {
		goto bD
	}
	h = aa
	bu = eb
	i = bs
bE:
	if i&3 != 0 {
		am = 9748688
		goto m
	}
	gj = base.I64_rem_s(i, int64(100))
	if gj != 0 {
		am = 9748624
		goto m
	}
	gk = base.I64_rem_s(i, int64(400))
	if gk == 0 {
		goto bF
	}
	bT = 9748688
bG:
	am = bT
m:
	if 0 < aE {
		goto bH
	}
	if h <= 0 {
		ag = bu
		goto bI
	}
	bU = base.I32_wrap_i64(h)
	fr = base.B2i32(h == 1)
	if h == 1 {
		goto bJ
	}
	bV = bU - 1
bK:
	bv = i - base.I64_extend_i32_u(fr)
	if bv&3 == 0 {
		goto bL
	}
	bZ = 9748688
bM:
	ef = h - 1
	*(*int64)(unsafe.Add(a, uint32(p))) = ef
	gn = int64(*(*int32)(unsafe.Add(a, uint32(bZ+bV<<2))))
	ab = aE + gn
	*(*int64)(unsafe.Add(a, uint32(q))) = ab
	if ab <= 0 {
		goto bN
	}
	ej = ab
	bx = ef
bO:
	w = bx
	aF = ej
	ek = bx
	b3 = 1
bP:
	b4 = base.I32_wrap_i64(w)
	el = int64(*(*int32)(unsafe.Add(a, uint32(am+b4<<2))))
	if aF <= el {
		ae = w
		af = aF
		x = ek
		A = b3
		goto d
	}
	em = w + 1
	*(*int64)(unsafe.Add(a, uint32(p))) = em
	ac = aF - el
	*(*int64)(unsafe.Add(a, uint32(q))) = ac
	b5 = 1
	if ac <= 0 {
		by = ac
		aI = em
		goto h
	}
	if 11 < w {
		er = ac
		goto bQ
	}
	aG = w
	aH = ac
	aR = am + b4<<2 + 4
bR:
	en = int64(*(*int32)(unsafe.Add(a, uint32(aR))))
	if aH <= en {
		goto bS
	}
	eo = aG + 2
	*(*int64)(unsafe.Add(a, uint32(p))) = eo
	ad = aH - en
	*(*int64)(unsafe.Add(a, uint32(q))) = ad
	if ad <= 0 {
		by = ad
		aI = eo
		goto h
	}
	ep = aG + 1
	if ep <= 11 {
		aG = ep
		aH = ad
		aR = aR + 4
		goto bR
	}
	er = ad
bQ:
	es = 13
	ae = es
	af = er
	x = es
	A = b5
d:
	if A != 0 {
		Y = ae
		Z = af
		d4 = x
		bo = i
		goto by
	}
	ag = x
bI:
	if ag <= 0 {
		goto bT
	}
	aJ = ag
	ew = i
bU:
	if 13 <= aJ {
		goto bV
	}
bW:
	goto aW
bz:
	d5 = 146097
	d6 = base.I64_div_s(Z, d5)
	d7 = Z - d6*d5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d7
	d8 = bo + d6*400
	*(*int64)(unsafe.Add(a, uint32(b))) = d8
	aE = d7
	bp = d8
	goto bA
bB:
	bq = 12
	d9 = base.I64_div_s(0-Y, bq)
	ea = bp + (d9 ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	br = Y + d9*bq + bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	aa = br
	eb = br
	bs = ea
	goto bC
bD:
	ec = 12
	ed = base.I64_div_u_s(aa, ec)
	ee = bs + ed
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	bt = aa - ed*ec
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	h = bt
	bu = bt
	i = ee
	goto bE
bF:
	bT = 9748624
	goto bG
h:
	ae = aI
	af = by
	x = aI
	A = b5
	goto d
bS:
	by = aH
	aI = aG + 1
	goto h
bX:
	*(*int64)(unsafe.Add(a, uint32(q))) = v
	*(*int64)(unsafe.Add(a, uint32(p))) = ei + 1
	eq = 0
	ae = eq
	af = v
	x = eq
	A = b0
	goto d
bH:
	w = h
	aF = aE
	ek = bu
	b3 = 0
	goto bP
bJ:
	bV = 12
	goto bK
bL:
	bW = 9748624
	gl = base.I64_rem_s(bv, int64(400))
	if gl == 0 {
		goto bY
	}
	bX = 9748688
bZ:
	gm = base.I64_rem_s(bv, int64(100))
	if gm != 0 {
		goto b0
	}
	bY = bX
b1:
	bZ = bY
	goto bM
bY:
	bX = bW
	goto bZ
b0:
	bY = bW
	goto b1
bN:
	b0 = 1
	if h == 1 {
		goto b2
	}
	eg = ab
	l = h - 2
	aP = bU - 2
b3:
	fs = base.B2i32(l == 0)
	if l == 0 {
		goto b4
	}
	b1 = aP
b5:
	bw = i - base.I64_extend_i32_u(fs)
	if bw&3 == 0 {
		goto b6
	}
b7:
	aQ = 9748688
n:
	gr = int64(*(*int32)(unsafe.Add(a, uint32(aQ+b1<<2))))
	v = eg + gr
	if v <= 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = l
	*(*int64)(unsafe.Add(a, uint32(q))) = v
	ej = v
	bx = l
	goto bO
b2:
	ae = 0
	af = ab
	x = 0
	A = b0
	goto d
b4:
	b1 = 12
	goto b5
b6:
	gp = base.I64_rem_s(bw, int64(400))
	b2 = 9748624
	gq = base.I64_rem_s(bw, int64(100))
	if gq != 0 {
		aQ = b2
		goto n
	}
	if gp == 0 {
		aQ = b2
		goto n
	}
	goto b7
b8:
	eh = 1
	ei = l - eh
	if l+eh < 2 {
		goto bX
	}
	eg = v
	l = ei
	aP = aP - 1
	goto b3
bT:
	bz = 12
	et = base.I64_div_s(0-ag, bz)
	eu = i + (et ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	ev = ag + et*bz + bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	aJ = ev
	ew = eu
	goto bU
bV:
	ex = 12
	ey = base.I64_div_u_s(aJ, ex)
	*(*int64)(unsafe.Add(a, uint32(b))) = ew + ey
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ - ey*ex
	goto bW
aS:
	eA = ez + 573372
	goto aT
aU:
	eK = 3
	goto aV
N:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn344(m, b, fu)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto O
v:
	eN = eM
	goto w
x:
	eP = eO
	goto y
z:
	eR = eQ
	goto A
B:
	eT = eS
	goto C
D:
	eV = eU
	goto E
F:
	eX = eW
	goto G
H:
	eZ = eY
	goto I
}
func Fn450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, ak, g, B, al, n, am, c, C, y, b, o, an, D, ao, z int32
	var A, E, F, G, p, H, q, I, ap, aq, J, ar, K, as, L, at int32
	var au, av, N, r, h, O, P, Q, aw, ax, s, t, ay, R, az, i int32
	var aA, S, aB, T, U, aC, d, V, aD, u, aE, aF, W, aG, aH, aI int32
	var X, aJ, Y, Z, aK, e, aa, aL, v, aM, aN, ab, aO, aP, aQ, aR int32
	var aS, j, aT, ac, aU, aV, aW, aX, ad, aY, k, l, aZ, ae, a0, af int32
	var a1, ag, ah, a2, f, ai, a3, w, a4, a5, aj, a6, a7, a8, a9 int32
	_ = a7
	x = 0
	ak = m.G0
	g = ak - 16
	m.G0 = g
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto k
	}
	c = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto l
	}
	J = C
m:
	if J&255 == 6 {
		goto n
	}
	K = Fn9542(m, c, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if K != 0 {
		N = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if L == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9525(m, 5, 1, au+16, 0, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	return
k:
	Fn9524(m, 2, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = 0
	Fn9525(m, 1, n, n, n, n)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto b
	}
a:
	return
c:
	if B == 2 {
		s = 1
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 3 {
		s = 1
		goto e
	}
	if O != 2 {
		goto p
	}
	s = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	t = Fn516(m, r, h, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if t == 0 {
		goto q
	}
	i = Fn14229(m, 23329356)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if i == 0 {
		goto r
	}
	if s != 0 {
		goto h
	}
	aH = Fn16529(m, i, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto h
	}
	X = Fn14949(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y == 0 {
		goto s
	}
	e = Y
t:
	aa = X
u:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+64))
	v = base.I32_rem_s(aL+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aM == v {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e+v<<2))) = aa
	ab = Fn14949(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		aa = ab
		goto u
	}
d:
	a7 = Fn14230(m, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	if h == 0 {
		goto b
	}
	Fn17028(m, t)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
g:
	r = 0
	h = N
	goto c
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == 0 {
		r = y
		h = x
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if o == b {
		r = y
		h = x
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if an&1 != 0 {
		goto x
	}
	G = o
y:
	p = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(p == b)
	if p == b {
		q = H
		goto f
	}
	if p != 0 {
		G = p
		goto y
	}
	q = H
f:
	I = q
z:
	if I != 0 {
		goto A
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	J = aq
	goto m
x:
	D = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if D == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+288))
	z = ao
	A = D - 1
C:
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	F = base.B2i32(E == b)
	if E == b {
		q = F
		goto f
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto C
	}
	q = F
	goto f
B:
	I = 0
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ap
	h = x
	goto c
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	N = ar
	goto g
o:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	P = l0 + 80
	Q = Fn9545(m, P, 3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if Q != 2 {
		s = base.B2i32(Q != 0)
		goto e
	}
	Fn9525(m, 9, 3, 0, 2, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
q:
	R = 0
	Fn8924(m, R, 2, 8897616, R)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
r:
	S = Fn14949(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if T == 0 {
		goto D
	}
	d = T
E:
	V = S
F:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+64))
	u = base.I32_rem_s(aD+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aE == u {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d+u<<2))) = V
	W = Fn14949(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if W != 0 {
		V = W
		goto F
	}
	goto i
D:
	U = Fn9514(m, 1, 72)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = U
	d = U
	goto E
G:
	aF = base.I32_rem_s(base.I32_extend8_s(u+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aF
	goto H
h:
	aP = Fn16152(m, i, t)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto j
	}
	aR = Fn14237(m, i, 115, 0, g+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aT != 0 {
		goto I
	}
	Fn11797(m, j+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = Fn9485(m, k&-8+24)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ae = l + 16
	if k != 0 {
		goto J
	}
K:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ae))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
s:
	Z = Fn9514(m, 1, 72)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	e = Z
	goto t
v:
	aN = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aN
	goto w
j:
	af = Fn14949(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag == 0 {
		goto M
	}
	f = ag
N:
	ai = af
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	w = base.I32_rem_s(a3+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = w
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if a4 == w {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(f+w<<2))) = ai
	aj = Fn14949(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if aj != 0 {
		ai = aj
		goto O
	}
	goto d
I:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn9639(m, j, aU, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto L
J:
	base.MemoryCopy(m, ae, aY, k)
	goto K
M:
	ah = Fn9514(m, 1, 72)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = ah
	f = ah
	goto N
P:
	a5 = base.I32_rem_s(base.I32_extend8_s(w+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = a5
	goto Q
}
func Fn781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, O, P, Q, R, v, S, T, h, e, q, U, w, V, W int32
	var d, X, Y, n, x, r, Z, y, s, aa, z, o, i, ab, ac, A int32
	var ad, t, b, ae, p, af, ag, u, g, ah, ai, aj, ak, al, B, am int32
	var an, ao, ap, aq, C, ar, as, D, at, E, au, av, aw, F, ax, G int32
	var ay, az, aA, H, aB, I, aC, aD, aE, aF, l, aG, aH, j, aI, J int32
	var K, aJ, aK, k, aL, aM, L, aN int32
	var N int64
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f+-32))) = f + -20
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + -16
	Q = Fn9560(m, O, 8701593, f+-48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 6 <= uint32(v) {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	e = h - 88
	q = h - 28
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U == 1 {
		goto m
	}
	y = v
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if s != 0 {
		goto f
	}
	if y == 4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
b:
	m.G0 = c - -64
	return
a:
	return
l:
	Fn9533(m, 3, 9090811, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	if e == w {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if V == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if W == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X != e {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(Y-16180) {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	N = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != 0 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = -4294967295
	r = d + 1332
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = r
c:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = Z
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = x & 1
	goto p
f:
	z = 8192
	if uint32(s) <= uint32(z) {
		goto q
	}
	o = s
r:
	i = Fn9485(m, o&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(h-76))) = i + 16
	A = h - 72
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(h-84))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	t = h - 32
	b = i
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = Fn13291(m, e, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(A)))
	g = ag - u
	switch p + 5 {
	case 0:
		goto t
	default:
	case 5:
		goto u
	case 6:
		goto d
	case 7:
		goto v
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if az&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto g
	}
	Fn9438(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	if uint32(p-3) < 4294967287 {
		goto w
	}
	I = 2 - p
x:
	aC = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	Fn8924(m, 0, 2, 8580213, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	o = z
	goto r
e:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b = aN
	goto s
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE&64 != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF != 1 {
		goto h
	}
	l = Fn9490(m, b, 1, g, 24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aH & -513
	k = l
i:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(k+g)+16)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aM&64 != 0 {
		goto y
	}
	L = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		goto A
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if av&64 != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	G = 0
	Fn8924(m, G, 2, 9251263, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aj != 4 {
		goto d
	}
	if u != 0 {
		goto d
	}
	ak = Fn782(m, f+-4, g, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto e
u:
	if u != 0 {
		goto d
	}
	ah = Fn782(m, f+-4, g, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto e
	}
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(h-24)))
	an = Fn13294(m, e, B, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn9438(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	if an == C {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	D = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	E = 0
	Fn8924(m, E, 2, 9236167, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	I = 9
	goto x
h:
	j = Fn9485(m, g&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	J = g + 1
	if J != 0 {
		goto B
	}
C:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aJ&64 != 0 {
		k = j
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK - 1
	k = j
	goto i
B:
	K = 16
	base.MemoryCopy(m, j+K, b+K, J)
	goto C
y:
	L = 6
	goto z
}
func Fn787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w, x, e, c, y, f int32
	var g, z, A, B, h, d, C, i, D, E, F, G, H, I, J, K int32
	var L, N, O, P, j, Q, R, S, T, U, V, W, X, Y, Z, k int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var l, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o, q, D, F, H, J, L, O, Q, S, U, W, Y, aa, ac, ae
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, ak, am, ao, aq, as, au, aw, ay, aA, aC, aE
	n = m.G0
	b = n - 336
	m.G0 = b
	o = Fn9255(m, 8991464, 9896912)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn9142(m, 9226208, 9896924)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9005(m, 8603615, 12, 437)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9004(m, 8603615, 12, 438)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9004(m, 8666868, 23, 438)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.MemoryFill(m, b+4, int32(0), int32(332))
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 8435242, 14, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	c = Fn9617(m, b+4, e, 536879136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 439
	f = 25531560
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = f
	base.MemoryCopy(m, f, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[8])) = 440
	*(*int32)(unsafe.Add(a, _consts[9])) = 441
	*(*int32)(unsafe.Add(a, _consts[10])) = 88
	*(*int32)(unsafe.Add(a, _consts[11])) = 207
	g = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = g
	base.MemoryFill(m, b+4, g, int32(332))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, 8435257, 14, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	d = Fn9617(m, b+4, h, 536879136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 442
	i = 25531664
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = i
	base.MemoryCopy(m, i, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[14])) = 443
	*(*int32)(unsafe.Add(a, _consts[15])) = 444
	*(*int32)(unsafe.Add(a, _consts[16])) = 88
	*(*int32)(unsafe.Add(a, _consts[17])) = 207
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	D = Fn9949(m, 9064699, 10, 31, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9949(m, 9104729, 13, 15, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9949(m, 9016266, 17, -15, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9949(m, 9064680, 18, 31, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9104707, 21, 15, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9949(m, 9090677, 13, 0, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 1
	Q = Fn9949(m, 9090707, 18, j, j, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9949(m, 9090726, 15, 2, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9949(m, 9090691, 15, 3, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9949(m, 9086234, 10, 5, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9949(m, 9090910, 11, 4, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = 1
	aa = Fn9949(m, 9123193, 13, k, k, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9949(m, 9008832, 17, 2, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9949(m, 9111530, 8, 3, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9949(m, 9121480, 10, 4, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9949(m, 9009351, 21, 0, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9952(m, 9071960, 12, 9195003, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9949(m, 9075571, 11, 4896, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9949(m, 9085444, 7, 0, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 1
	aq = Fn9949(m, 9119160, 15, l, l, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9949(m, 9028546, 14, 2, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9949(m, 9066449, 10, -1, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9949(m, 9055610, 17, -2, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9949(m, 9056644, 15, -3, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9949(m, 9055558, 14, -4, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9949(m, 9056077, 14, -5, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9949(m, 9055491, 18, -6, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn11404(m, 9896688, l1, l0)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		m.G0 = b + 336
		return 0
	}
a:
	return 0
}
func Fn1803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, d, e, u, b, v, i, w, x, y, z, j, A, B, C, k int32
	var D, E, F, G, g, c, H, I, J, K, l, L, N, O, n, P int32
	var o, Q, p, R, q, S, T, U, V, r, W, f, h, X, s, Y int32
	var Z, aa int64
	_, _, _ = E, N, T
	t = m.G0
	d = t - 32
	m.G0 = d
	e = d + 20
	switch l1 - 513 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto e
	case 9:
		goto n
	case 10:
		goto o
	default:
	}
	switch l1 - 257 {
	case 0:
		b = 20735600
		goto a
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	default:
	}
	if l1 == 1024 {
		goto x
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	Z = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
y:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch y - 6 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
B:
	Fn11638(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
z:
	if i != 0 {
		goto C
	}
	g = 1164
D:
	if l2&268435456 != 0 {
		goto E
	}
	T = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
d:
	if l3 == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if V != 7 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2&134217728 != 0 {
		goto F
	}
	if r&255 != 2 {
		goto b
	}
G:
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = Fn11250(m, W, 8472682, 7)
	a = m.M
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if s&65280 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
b:
	m.G0 = d + 32
	return
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	goto y
x:
	b = 20735840
	goto a
o:
	b = 20735828
	goto a
m:
	b = 20735816
	goto a
l:
	b = 20735804
	goto a
k:
	b = 20735792
	goto a
j:
	b = 20735780
	goto a
i:
	b = 20735768
	goto a
n:
	b = 20735756
	goto a
h:
	b = 20735744
	goto a
g:
	b = 20735732
	goto a
f:
	b = 20735708
	goto a
v:
	b = 20735696
	goto a
u:
	b = 20735684
	goto a
t:
	b = 20735672
	goto a
s:
	b = 20735660
	goto a
w:
	b = 20735648
	goto a
r:
	b = 20735636
	goto a
q:
	b = 20735624
	goto a
p:
	b = 20735612
	goto a
A:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(z)+16))
	A = *(*int32)(unsafe.Add(a, uint32(j)+224))
	if A != 0 {
		goto B
	}
	Fn11796(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if l2&268435456 != 0 {
		goto H
	}
	if l2&134217728 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
c:
	return
H:
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C + k
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = Fn10001(m, D, 0, 8879504, d+k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
C:
	g = w
	goto D
E:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 == 0 {
		goto J
	}
K:
	J = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if J == -1 {
		goto L
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&64 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	if p&128 != 0 {
		goto M
	}
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto d
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	goto K
L:
	if i != 0 {
		goto N
	}
	l = 8425616
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	N = Fn10001(m, L, 0, 9261204, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	o = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto P
	}
	Fn9438(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto b
N:
	l = x
	goto O
P:
	Fn27978(m, c)
	a = m.M
	goto b
M:
	Fn27978(m, c)
	a = m.M
	goto d
F:
	if r&255 == 1 {
		goto G
	}
	goto b
	goto b
}
func Fn2223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, b, F, G, H, I, aW, aX, ax, J, f, K, k, L, l, N int32
	var ay, O, n, P, o, Q, p, R, g, S, aY, az, aZ, a0, aA, a1 int32
	var a2, a3, aB, aC, aD, T, c, U, q, V, aE, W, r, X, s, Y int32
	var t, Z, h, aa, u, ab, a4, ac, a5, aF, a6, a7, aG, a8, a9, ba int32
	var bb, aH, aI, aJ, ad, d, ae, v, af, w, ag, aK, ah, x, ai, y int32
	var aj, z, ak, i, al, bc, am, bd, aL, be, bf, aM, bg, bh, bi, bj int32
	var aN, aO, aP, an, e, ao, A, ap, aQ, aq, B, ar, C, as, j, at int32
	var D, au, E, av, bk, aw, bl, aR, bm, bn, aS, bo, bp, bq, br, aT int32
	var aU int32
	var bs, bt, bu, bv, bw, bx, by int64
	aV = m.G0
	b = aV + -64
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = by
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	J = I
	K = -16
	L = F
	N = G
	O = I
	P = F
	Q = H
	R = H
	S = G
	ax = J
	f = K
	k = L
	l = N
	ay = O
	n = P
	o = Q
	p = R
	g = S
	for {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
		az = 2
		aZ = *(*int32)(unsafe.Add(a, uint32(b+aY<<(uint(az)%32))))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
		aA = base.I32_rotl(aZ+(ay+(n^(l^p))), a0)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
		a2 = *(*int32)(unsafe.Add(a, uint32(b+a1<<(uint(az)%32))))
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
		aB = base.I32_rotl(a2+(ax+(k&(o^g)^g))+1352829926, a3)
		aC = f + 1
		if aC != 0 {
			J = k
			K = aC
			L = g
			N = p
			O = n
			P = l
			Q = aB
			R = aA
			S = o
			ax = J
			f = K
			k = L
			l = N
			ay = O
			n = P
			o = Q
			p = R
			g = S
			continue
		}
		break
		break
	}
	T = k
	U = 16
	V = g
	W = n
	X = aB
	Y = aA
	Z = p
	aa = l
	ab = o
	aD = T
	c = U
	q = V
	aE = W
	r = X
	s = Y
	t = Z
	h = aa
	u = ab
	for {
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
		ac = 2
		a5 = *(*int32)(unsafe.Add(a, uint32(b+a4<<(uint(ac)%32))))
		aF = int32(uint32(c)>>(uint(ac)%32)) & 1073741820
		a6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
		aG = base.I32_rotl(a5+(aD+(q^(r|(u^-1))))+a6, a7)
		a8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[29])))
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
		ba = *(*int32)(unsafe.Add(a, uint32(b+a9<<(uint(ac)%32))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
		aH = base.I32_rotl(a8+(ba+(aE+(s&(t^h)^h))), bb)
		aI = c + 1
		if aI != 32 {
			T = q
			U = aI
			V = u
			W = h
			X = aG
			Y = aH
			Z = s
			aa = t
			ab = r
			aD = T
			c = U
			q = V
			aE = W
			r = X
			s = Y
			t = Z
			h = aa
			u = ab
			continue
		}
		break
		break
	}
	ad = q
	ae = 32
	af = r
	ag = s
	ah = h
	ai = t
	aj = aG
	ak = aH
	al = u
	aJ = ad
	d = ae
	v = af
	w = ag
	aK = ah
	x = ai
	y = aj
	z = ak
	i = al
	for {
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
		am = 2
		bd = *(*int32)(unsafe.Add(a, uint32(b+bc<<(uint(am)%32))))
		aL = int32(uint32(d)>>(uint(am)%32)) & 1073741820
		be = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27])))
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
		aM = base.I32_rotl(bd+(aJ+(y&(v^i)^i))+be, bf)
		bg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
		bi = *(*int32)(unsafe.Add(a, uint32(b+bh<<(uint(am)%32))))
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
		aN = base.I32_rotl(bg+(bi+(aK+(x^(z|(w^-1))))), bj)
		aO = d + 1
		if aO != 48 {
			ad = i
			ae = aO
			af = y
			ag = z
			ah = x
			ai = w
			aj = aM
			ak = aN
			al = v
			aJ = ad
			d = ae
			v = af
			w = ag
			aK = ah
			x = ai
			y = aj
			z = ak
			i = al
			continue
		}
		break
		break
	}
	an = i
	ao = 48
	ap = v
	aq = x
	ar = aM
	as = aN
	at = z
	au = y
	av = w
	aP = an
	e = ao
	A = ap
	aQ = aq
	B = ar
	C = as
	j = at
	D = au
	E = av
	for {
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
		aw = 2
		bl = *(*int32)(unsafe.Add(a, uint32(b+bk<<(uint(aw)%32))))
		aR = int32(uint32(e)>>(uint(aw)%32)) & 1073741820
		bm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[27])))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
		aS = base.I32_rotl(bl+(aP+(A^(D^B)))+bm, bn)
		bo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[29])))
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
		bq = *(*int32)(unsafe.Add(a, uint32(b+bp<<(uint(aw)%32))))
		br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
		aT = base.I32_rotl(bo+(bq+(aQ+(E&(C^j)^j))), br)
		aU = e + 1
		if aU != 64 {
			an = A
			ao = aU
			ap = D
			aq = E
			ar = aS
			as = aT
			at = C
			au = B
			av = j
			aP = an
			e = ao
			A = ap
			aQ = aq
			B = ar
			C = as
			j = at
			D = au
			E = av
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT + I + B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + F + aS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + G + A
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + H + D
	base.MemoryFill(m, b, int32(0), int32(64))
	m.G0 = b - -64
	return
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, o, O, p, y, j, P, Q, R, q, S, T, U, z, V int32
	var W, c, X, Y, Z, A, k, aa, ab, ac, ad, B, r, s, C, l int32
	var ae, t, af, u, i, D, E, ag, ah, ai, v, aj, ak, al, F, am int32
	var an, d, ao, ap, aq, ar, G, as, at, au, av, w, H, n, aw, ax int32
	var ay, x, az, aA, aB, I, aC, aD, e, aE, aF, aG, J, K, b, aH int32
	var f, aI, g, h, aJ int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[32])))
	if O != 255 {
		goto e
	}
	if o != 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ad != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(B) < uint32(r+2) {
		goto g
	}
	t = r
h:
	af = 12092
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(af)
	u = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if u != E {
		goto i
	}
	G = D
j:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, as, G, 11)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = l2
b:
	aH = m.G0
	m.G0 = aH + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2575
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p != y {
		goto k
	}
	A = p
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aI
	aa = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aa | 1
	b = l1
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if P&16 == 0 {
		goto m
	}
	q = j
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if S&1 != 0 {
		goto o
	}
	z = q
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto q
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = Z
	goto l
m:
	Fn3365(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		q = R
		goto n
	}
a:
	return 0
o:
	Fn3366(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = U
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	au = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, au, l1, 20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if w != H {
		goto s
	}
	J = w
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(K))) = l1
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aJ
	b = l1
	goto b
f:
	if o != 62 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2573
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ab, l1, 25)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = l1 + 1
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = B - s + 4098
	l = Fn3530(m, s, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	if l == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + C
	t = l + (r - s)
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ag&16 == 0 {
		goto u
	}
	v = i
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+44)))
	if aj&1 != 0 {
		goto w
	}
	F = v
x:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, F, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto y
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	G = ar
	goto j
u:
	Fn3365(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = ai
	goto v
w:
	Fn3366(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = al
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ap == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aw&16 == 0 {
		goto z
	}
	x = n
A:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x)+44)))
	if az&1 != 0 {
		goto B
	}
	I = x
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l0, I, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto D
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = aG
	goto t
z:
	Fn3365(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = ay
	goto A
B:
	Fn3366(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = aB
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aF == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn4332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, aQ, g, O, P, aR, t, b, C, aS, aT, Q, R, aU, i, S int32
	var aV, T, U, V, W, X, Y, Z, aW, u, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, aa, k, a7, ab, a8, a9, ba, ac, l, D, ad, bb int32
	var bc, bd, ae, be, af, bf, ag, ah, v, bg, bh, ai, E, e, bi, aj int32
	var ak, bj, al, am, bk, bl, bm, an, c, bn, n, o, bo, bp, bq, ao int32
	var br, ap, bs, aq, ar, w, bt, bu, as, F, p, bv, bw, bx, h, by int32
	var bz, j, bA, at, bB, G, H, au, av, aw, x, ax, y, ay, bC, az int32
	var bD, bE, q, I, aA, bF, bG, bH, aB, bI, aC, bJ, aD, aE, z, bK int32
	var bL, aF, J, f, bM, aG, aH, bN, aI, aJ, bO, bP, bQ, aK, d, bR int32
	var bS, A, aL, aM, aN, aO, bT, r, K, L, bU, bV, bW, aP, bX, s int32
	var N, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	B = 0
	aQ = m.G0
	g = aQ - 48
	m.G0 = g
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(O-3) <= 4294967293 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(t-8)))
	C = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 6 {
		goto z
	}
	Q = 1
	R = Fn9542(m, C, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if R != 0 {
		i = R
		goto j
	}
	T = Q
	U = C
	V = 4
A:
	W = V
	X = 9
	Y = T
	Z = U
B:
	Fn9525(m, X, Y, 0, W, Z)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = g + 48
	return
k:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX == 0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a2 == 0 {
		goto D
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 != 0 {
		goto E
	}
F:
	ac = 0
	if u == ac {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	D = 13
	ad = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bb&4 != 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(bf|D)<<2)))
	if ag == -1 {
		E = ad
		goto e
	}
	ah = ag
H:
	v = ah + af
	bg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bg != D {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bh != 0 {
		goto m
	}
	e = v
n:
	if e == 0 {
		goto l
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bi != 7 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bo&4 != 0 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(bs|o)<<2)))
	if aq == -1 {
		F = o
		goto f
	}
	ar = aq
K:
	w = ar + ap
	bt = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bt != o {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bu != 0 {
		goto o
	}
	p = w
p:
	if p == 0 {
		goto L
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bw == 6 {
		goto M
	}
N:
	Fn11871(m, 8513686, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
y:
	P = 1
	Fn9524(m, P, 2)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		W = 0
		X = P
		Y = B
		Z = B
		goto B
	}
a:
	return
j:
	if O == 1 {
		goto O
	}
	S = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 7 {
		u = S
		goto k
	}
	T = 2
	U = S
	V = 6
	goto A
z:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	i = aT
	goto j
O:
	u = 0
	goto k
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = a0 + 16
	Fn11869(m, 0, 8893807, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
D:
	Fn9538(m, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
E:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab == aa {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9&-1008 != 0 {
		goto q
	}
	Fn11207(m, k)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto F
P:
	Fn11591(m, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto q
Q:
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = s - 88
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bY&64 == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(s-12))) = i
	*(*int32)(unsafe.Add(a, uint32(s-24))) = b
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	*(*int32)(unsafe.Add(a, uint32(s-52))) = b0
	*(*int32)(unsafe.Add(a, uint32(s-20))) = t
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, i, N, u)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto T
	}
	b8 = Fn27948(m, b+32, 9209722)
	a = m.M
	if b8 != 0 {
		goto U
	}
r:
	Fn11796(m, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	Fn11869(m, ac, aP, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
g:
	bU = Fn9569(m, l1, r)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto Q
	}
	bW = *(*int32)(unsafe.Add(a, _consts[35]))
	if bW != 0 {
		goto b
	}
	aP = 8512906
	goto s
t:
	aN = *(*int32)(unsafe.Add(a, uint32(aL)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aO&255 == 0 {
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)+188))
	if bT != 0 {
		r = A
		K = aO
		L = aN
		goto g
	}
	aP = 8503529
	goto s
l:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = bS
	aL = b + 72
	aM = b + 80
	goto t
e:
	e = E
	goto n
G:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(D) < uint32(bc) {
		goto W
	}
X:
	e = 0
	goto n
W:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = bd + 208
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if be != 0 {
		E = ae
		goto e
	}
	goto X
Y:
	E = ad
	goto e
m:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ai != -1 {
		ah = ai
		goto H
	}
	goto Y
I:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj == 10 {
		goto Z
	}
	al = e
	am = aj
aa:
	switch am&255 - 2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8, 9, 13, 15:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	case 12:
		goto am
	case 14:
		goto an
	case 16:
		goto ao
	case 17:
		goto ap
	default:
		an = 8710061
	}
aq:
	c = an
c:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	Fn11871(m, 8677588, g+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
ao:
	an = 8704188
	goto aq
ac:
	c = 8779819
	goto c
ab:
	c = 8799752
	goto c
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c = 8493834
	goto c
an:
	c = 8894789
	goto c
am:
	c = 8890053
	goto c
ag:
	c = 8414624
	goto c
al:
	c = 8837936
	goto c
ak:
	c = 8838188
	goto c
ai:
	c = 8868385
	goto c
af:
	c = 8757634
	goto c
ae:
	c = 8493975
	goto c
ad:
	c = 8459706
	goto c
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	c = bm + 16
	goto c
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	al = ak + 8
	am = bj
	goto aa
f:
	p = F
	goto p
J:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(o) < uint32(bp) {
		goto ar
	}
as:
	p = 0
	goto p
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ao = bq + 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if br != 0 {
		F = ao
		goto f
	}
	goto as
at:
	F = o
	goto f
o:
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if as != -1 {
		ar = as
		goto K
	}
	goto at
L:
	Fn11873(m, 9230487, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
au:
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	if h == j {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bA&1 != 0 {
		goto av
	}
	aw = h
aw:
	x = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(x == j)
	if x == j {
		y = ax
		goto h
	}
	if x != 0 {
		aw = x
		goto aw
	}
	y = ax
h:
	ay = y
ax:
	if ay != 0 {
		goto u
	}
	Fn11871(m, 8467861, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
M:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	h = Fn10037(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if h != 0 {
		goto au
	}
	goto N
u:
	az = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if az == 0 {
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if bD&6 != 0 {
		goto v
	}
	Fn11871(m, 8583809, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
av:
	at = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if at == 0 {
		goto ay
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+288))
	G = bB
	H = at - 1
az:
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	av = base.B2i32(au == j)
	if au == j {
		y = av
		goto h
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto az
	}
	y = av
	goto h
ay:
	ay = 0
	goto ax
v:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	I = 1
	aA = 0
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bF&4 != 0 {
		goto aA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+(bJ|I)<<2)))
	if aD == -1 {
		J = aA
		goto i
	}
	aE = aD
aB:
	z = aE + aC
	bK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bK != I {
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bL != 0 {
		goto w
	}
	f = z
x:
	if f == 0 {
		goto aC
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bM == 7 {
		A = h
		aL = f
		aM = f + 8
		goto t
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aG == 10 {
		goto aD
	}
	aI = f
	aJ = aG
aE:
	switch aJ&255 - 2 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	case 4:
		goto aJ
	case 5:
		goto aK
	case 6:
		goto aL
	case 7:
		goto aM
	case 8, 9, 13, 15:
		goto aN
	case 10:
		goto aO
	case 11:
		goto aP
	case 12:
		goto aQ
	case 14:
		goto aR
	case 16:
		goto aS
	case 17:
		goto aT
	default:
		aK = 8710061
	}
aU:
	d = aK
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	Fn11871(m, 8677454, g+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
i:
	f = J
	goto x
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(I) < uint32(bG) {
		goto aV
	}
aW:
	f = 0
	goto x
aV:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aB = bH + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if bI != 0 {
		J = aB
		goto i
	}
	goto aW
aX:
	J = aA
	goto i
w:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aF != -1 {
		aE = aF
		goto aB
	}
	goto aX
aC:
	r = h
	K = 0
	L = B
	goto g
aS:
	aK = 8704188
	goto aU
aG:
	d = 8779819
	goto d
aF:
	d = 8799752
	goto d
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	d = 8493834
	goto d
aR:
	d = 8894789
	goto d
aQ:
	d = 8890053
	goto d
aK:
	d = 8414624
	goto d
aP:
	d = 8837936
	goto d
aO:
	d = 8838188
	goto d
aM:
	d = 8868385
	goto d
aJ:
	d = 8757634
	goto d
aI:
	d = 8493975
	goto d
aH:
	d = 8459706
	goto d
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(aI)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	d = bQ + 16
	goto d
aD:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	aI = aH + 8
	aJ = bN
	goto aE
V:
	r = A
	K = 0
	L = aN
	goto g
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
	goto S
T:
	if K&255 == 7 {
		goto aY
	}
	Fn4333(m, N, l1, r, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
aY:
	Fn4333(m, N, l1, r, L)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
U:
	Fn4327(m, b, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn4620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, K, b, L, N, O, P, k, l, Q, R, S, T, U, V, W int32
	var n, X, o, Y, Z, aa, ab, ac, p, ad, ae, af, q, ag, r, ah int32
	var ai, aj, ak, s, t, al, am, an, ao, ap, u, v, aq, w, ar, as int32
	var at, au, x, av, y, z, aw, A, ax, ay, az, d, e, c, f, aA int32
	var aB, B, aC, aD, aE, C, g, i, D, aF, j, aG, E, aH, F, aI int32
	var aJ, aK, G, aL, H, aM, I, aN, aO, aP, J int32
	_ = aO
	h = 0
	K = m.G0
	b = K - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 92
	O = Fn9556(m, L, 9038731, b - -64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 92
	ab = Fn9556(m, Z, 9036604, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 96
	aj = Fn9556(m, ai, 9039558, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 100
	at = Fn9556(m, as, 9036605, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	Fn11872(m, 8682061, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch aA - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
e:
	Fn11873(m, 9270395, 0)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto b
	}
a:
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = k + 16
	Q = Fn27939(m, l, b+108, 10)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if S != l+T {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	n = W - 16
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X != 0 {
		d = n
		e = Q
		goto c
	}
	o = 0
	Fn11869(m, o, 8915501, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	Fn11873(m, 8914128, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p <= 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = af - 16
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag != 0 {
		d = q
		e = p
		goto c
	}
	r = 0
	Fn11869(m, r, 8915501, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	Fn11873(m, 8914128, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	t = s + 16
	al = Fn27939(m, t, b+108, 10)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if an != t+ao {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	v = 0
	Fn8924(m, v, 8192, 8910371, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if u != 0 {
		goto q
	}
	w = 0
	Fn11869(m, w, 8479551, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	Fn11873(m, 8914128, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	d = u - 16
	e = al
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x <= 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, _consts[38]))
	z = 0
	Fn8924(m, z, 8192, 8910371, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if y != 0 {
		goto s
	}
	A = 0
	Fn11869(m, A, 8479551, A)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
r:
	Fn11873(m, 8914128, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	d = y - 16
	e = x
	goto c
d:
	D = Fn27135(m, c, e, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if D != -1 {
		I = D
		goto f
	}
	if i != 0 {
		goto t
	}
	H = 0
	Fn8924(m, H, 2, 8491831, H)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = C
	i = 1
	goto d
u:
	C = 131072
	goto g
m:
	B = 393216
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aC == 11122 {
		goto v
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aD == 11127 {
		C = B
		goto g
	}
	goto e
l:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch aB - 114 {
	case 0:
		g = 262144
		i = h
		goto d
	default:
		goto e
	case 5:
		goto u
	}
v:
	g = B
	i = h
	goto d
f:
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
	aO = Fn9569(m, l1, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(J-4))) = I
	*(*int32)(unsafe.Add(a, uint32(J-8))) = c
	goto b
t:
	j = Fn27141(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if j == 0 {
		goto w
	}
	F = Fn27135(m, c, j, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if F != -1 {
		I = F
		goto f
	}
	aJ = Fn27143(m, c, j)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == -1 {
		goto x
	}
	G = 8491831
y:
	Fn8924(m, 0, 2, G, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	E = 0
	Fn8924(m, E, 2, 8491870, E)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	G = 9065123
	goto y
}
func Fn4674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, z, X, g, Y, h, d, Z, aa, i, ab, A, ac, q, r int32
	var B, C, D, j, E, k, F, ad, s, ae, af, ag, l, ah, G, ai int32
	var aj, H, n, ak, al, am, o, t, an, ao, u, ap, aq, ar, as, I int32
	var at, au, av, aw, ax, ay, c, J, az, aA, aB, K, aC, p, L, aD int32
	var aE, N, O, v, aF, aG, aH, P, aI, aJ, aK, aL, e, aM, aN, Q int32
	var aO, R, w, aP, aQ, x, f, aR, aS, S, aT, T, aU, aV, aW, aX int32
	var aY, y, aZ, a0, a1, U, a2, V int32
	_ = aX
	W = m.G0
	b = W - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-5) <= 4294967293 {
		goto k
	}
	h = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 8 {
		goto l
	}
	s = d
m:
	if s == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn9525(m, 3, 1, af+16, 0, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
k:
	Fn9524(m, 3, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return
c:
	l = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah != 6 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		n = H
		goto g
	}
	o = 0
p:
	t = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an != 7 {
		goto q
	}
	if z == 3 {
		goto d
	}
	u = l0 + 96
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ap == 4 {
		goto r
	}
	ar = Fn9548(m, u, b+12, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto d
	}
	I = 0
	Fn9525(m, 9, 4, I, I, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
l:
	if d == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if i == d {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ab&1 != 0 {
		goto s
	}
	D = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(j == d)
	if j == d {
		k = E
		goto e
	}
	if j != 0 {
		D = j
		goto t
	}
	k = E
e:
	F = k
u:
	if F != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[37]))
	s = ad
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if A == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = ac
	r = A - 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = base.B2i32(B == d)
	if B == d {
		k = C
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto w
	}
	k = C
	goto e
v:
	F = 0
	goto u
n:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	al = Fn27955(m, n+16)
	a = m.M
	if ak == al {
		o = n
		goto p
	}
	Fn9525(m, 9, 2, 0, 16, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
o:
	G = Fn9542(m, l, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G != 0 {
		n = G
		goto g
	}
	Fn9525(m, 9, 2, 0, 16, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
q:
	Fn9525(m, 9, 3, 0, 6, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
d:
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if au == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw&-7951 != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(ay-16)))
	if c == 0 {
		goto z
	}
	aA = Fn4670(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto A
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p&512 != 0 {
		goto C
	}
	a0 = Fn4671(m, c, o, t, p, b+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == -1 {
		goto D
	}
	if p&2048 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	goto d
x:
	Fn9538(m, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
y:
	Fn9533(m, 4, 9094829, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
z:
	J = 0
	Fn11869(m, J, 8915501, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
A:
	K = 0
	Fn8924(m, K, 8, 8653862, K)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto B
C:
	L = p & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	aD = Fn4671(m, c, o, t, L|2048, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = N + 16
	v = Fn27097(m, c, O)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if aG&2 == 0 {
		e = v
		goto h
	}
	if c == 0 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+256))
	P = aH
H:
	if P == 0 {
		e = v
		goto h
	}
	Fn27076(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn27062(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn27097(m, c, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = aK
h:
	Fn9438(m, N)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e != 0 {
		goto I
	}
	if c == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+256))
	R = aO
K:
	w = R
L:
	if 7 < uint32(w) {
		goto i
	}
	if int32(1)<<(uint(w)%32)&225 == 0 {
		goto i
	}
	if c == 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+732))
	if aP == 0 {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+724))
	x = aQ
j:
	f = Fn4567(m, x)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 16
	Fn8924(m, 0, 2, 8575593, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&64 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	T = aT - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	if S&128 != 0 {
		goto O
	}
	Fn9438(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	Fn27076(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	P = 1
	goto H
i:
	if e != 0 {
		goto P
	}
	Fn27076(m, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	if e == 0 {
		goto Q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Q = aN
R:
	w = Q
	goto L
Q:
	Q = 7
	goto R
J:
	R = 1
	goto K
M:
	x = 9327185
	goto j
N:
	x = 9301590
	goto j
O:
	Fn27978(m, f)
	a = m.M
	goto f
P:
	aW = *(*int32)(unsafe.Add(a, _consts[41]))
	aX = Fn9569(m, l1, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(y-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(y-12))) = e
	*(*int32)(unsafe.Add(a, uint32(y-16))) = c
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if a2&64 != 0 {
		goto S
	}
	V = 262
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto b
S:
	V = 6
	goto T
}
func Fn4788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, K, l, L, N, n, O, P, o, Q, R, g, p int32
	var S, T, U, V, W, q, c, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, r, ah, ai, aj, s, t, u, ak, al, am, an, ao, ap, aq, v int32
	var ar, w, d, as, at, k, x, y, au, av, aw, h, ax, ay, z, az int32
	var aA, aB, A, aC, i, aD, aE, B, aF, aG, aH, C, aI, aJ, aK, D int32
	var E, aL, aM, e, f, aN, F, j, aO, aP, G, aQ, aR, aS int32
	_, _, _, _, _, _ = Q, V, aa, ak, ao, av
	H = m.G0
	b = H - 128
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 124
	J = Fn9560(m, I, 8631466, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	n = l - N
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 7 <= uint32(p) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	V = Fn10001(m, U, 0, 9234366, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
a:
	return
g:
	P = *(*int32)(unsafe.Add(a, _consts[42]))
	o = 0
	Q = Fn10001(m, P, o, 8872095, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	c = Fn4836(m, g, p, b+92, 2, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = Fn4810(m, c+16, ac, 0, 8, b+112, b+120)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = 1
	d = Fn4879(m, aq, v+16, ar, w, b+120, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aD&64 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	B = aE - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto c
	}
	Fn9438(m, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	if aJ&288 == 0 {
		goto n
	}
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f = Fn9485(m, e&-8+24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = f + 16
	if e != 0 {
		goto p
	}
q:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aO = *(*int32)(unsafe.Add(a, _consts[44]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+188))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Fn10032(m, aP, G, aQ, j, 1, b+96, j, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn11796(m, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g+3)))
	if S^1918986352|(T^791624306) == 0 {
		goto j
	}
	goto i
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[43]))
	aa = Fn10001(m, Z, 0, 9234366, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	ao = Fn10001(m, s, 0, 9264172, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	ak = Fn10001(m, s, 0, 8578057, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9438(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if k != 0 {
		goto s
	}
	x = 9355702
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if k != 0 {
		goto u
	}
	y = 9355702
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	au = *(*int32)(unsafe.Add(a, _consts[43]))
	av = Fn10001(m, au, 0, 8559051, b - -64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ax&64 != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	z = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto f
	}
	Fn9438(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	x = 9298037
	goto t
u:
	y = k
	goto v
n:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+80))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aK + D
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+176))
	*(*int32)(unsafe.Add(a, uint32(E)+176)) = aL + D
	goto o
p:
	base.MemoryCopy(m, F, aM, e)
	goto q
}
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, E, am, F, an, ao, ap, i, G, aq, ar, H, e, j, I int32
	var J, as, k, at, f, K, l, L, N, au, n, c, O, av, P, aw int32
	var ax, ay, o, Q, p, R, az, aA, aB, aC, S, q, aD, r, T, aE int32
	var aF, aG, aH, U, s, aI, V, W, t, g, X, Y, aJ, u, aK, aL int32
	var Z, h, v, aa, ab, aM, w, d, ac, aN, ad, aO, aP, aQ, x, ae int32
	var y, af, aR, aS, aT, aU, ag, z, aV, A, ah, aW, aX, aY, aZ, ai int32
	var B, C, aj, a0, a1, a2, a3, ak, D, a4 int32
	al = m.G0
	b = al - 32
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto c
	}
d:
	Fn11741(m, l0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = ap
	G = ao
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 1
	aq = 42
	*(*uint8)(unsafe.Add(a, uint32(i+G))) = uint8(aq)
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ar)
	H = b + 31
	if l1 <= -2 {
		goto f
	}
	f = l1 + 1
	K = H
g:
	l = K - 1
	L = 10
	N = base.I32_div_u_s(f, L)
	au = f - N*L | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(au)
	if 9 < uint32(f) {
		f = N
		K = l
		goto g
	}
	n = l
h:
	c = H - n
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto i
	}
j:
	Fn11741(m, l0, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = ay
	Q = ax
k:
	if c != 0 {
		goto l
	}
m:
	p = c + o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		goto n
	}
o:
	Fn11741(m, l0, 2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = aB
	q = aC
p:
	aD = 2573
	*(*uint16)(unsafe.Add(a, uint32(S+q))) = uint16(aD)
	r = q + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto q
	}
r:
	Fn11741(m, l0, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = aG
	s = aH
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + 1
	aI = 36
	*(*uint8)(unsafe.Add(a, uint32(U+s))) = uint8(aI)
	V = b + 31
	if l3 < 0 {
		goto t
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aL)
	Z = V
	h = l3
u:
	v = Z - 1
	aa = 10
	ab = base.I32_div_u_s(h, aa)
	aM = h - ab*aa | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aM)
	if 9 < uint32(h) {
		Z = v
		h = ab
		goto u
	}
	w = v
v:
	d = V - w
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		goto w
	}
x:
	Fn11741(m, l0, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = aQ
	ae = aP
y:
	if d != 0 {
		goto z
	}
A:
	y = d + x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		goto B
	}
C:
	Fn11741(m, l0, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = aT
	z = aU
D:
	aV = 2573
	*(*uint16)(unsafe.Add(a, uint32(ag+z))) = uint16(aV)
	A = z + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah != 0 {
		goto E
	}
F:
	Fn11741(m, l0, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = aY
	B = aZ
G:
	if l3 != 0 {
		goto H
	}
I:
	C = l3 + B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto J
	}
b:
	Fn11741(m, l0, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = a2
	D = a3
K:
	a4 = 2573
	*(*uint16)(unsafe.Add(a, uint32(ak+D))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + 2
	m.G0 = b + 32
	return
c:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < uint32(am-F) {
		i = F
		G = E
		goto e
	}
	goto d
a:
	return
f:
	e = l1 ^ -1
	j = b + 30
L:
	I = 10
	J = base.I32_div_u_s(e, I)
	as = e - J*I | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(as)
	k = j - 1
	if 9 < uint32(e) {
		e = J
		j = k
		goto L
	}
	at = 45
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(at)
	n = k
	goto h
i:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(av-P) {
		o = P
		Q = O
		goto k
	}
	goto j
l:
	base.MemoryCopy(m, o+Q, n, c)
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(az-p) {
		S = R
		q = p
		goto p
	}
	goto o
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint32(aE-r) {
		U = T
		s = r
		goto s
	}
	goto r
t:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(W)
	t = b + 30
	g = W - l3
M:
	X = 10
	Y = base.I32_div_u_s(g, X)
	aJ = g - Y*X | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aJ)
	u = t - 1
	if 9 < uint32(g) {
		t = u
		g = Y
		goto M
	}
	aK = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aK)
	w = u
	goto v
w:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(aN-ad) {
		x = ad
		ae = ac
		goto y
	}
	goto x
z:
	base.MemoryCopy(m, x+ae, w, d)
	goto A
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(aR-y) {
		ag = af
		z = y
		goto D
	}
	goto C
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l3) < uint32(aW-A) {
		ai = ah
		B = A
		goto G
	}
	goto F
H:
	base.MemoryCopy(m, ai+B, l2, l3)
	goto I
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(a0-C) {
		ak = aj
		D = C
		goto K
	}
	goto b
	goto b
}
func Fn5671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, e, n, i, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, c, T, o, U, V, p, W, q, X int32
	var f, Y, Z, r, aa, k, ab, s, ac, ad, ae, g, t, j, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, d int32
	var aw, u, ax, ay, v, az, w, aA, h, aB, aC, x, aD, l, aE, y int32
	var aF, aG, aH, aI int32
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch A - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn9517(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*uint16)(unsafe.Add(a, uint32(g-83304))) = uint16(t)
	j = g - 83312
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = Fn5315(m, l0, af, 9064070, b, b+8, b+6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == -1 {
		goto e
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = Fn5927(m, j, ai, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if 0 <= al {
		goto f
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*uint16)(unsafe.Add(a, uint32(e-83304))) = uint16(n)
	i = e - 83312
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = Fn5318(m, l0, B, 9064070, b, b+8, b+6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto h
	}
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = Fn5927(m, i, E, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if 0 <= H {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, K)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+120)))
	if Q == 1 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5929(m, l0, l1, i, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(e-1328)))
	if J == 0 {
		goto k
	}
	goto j
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	p = e - 17756
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if W == o {
		goto m
	}
	q = e - 17752
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = c
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y != 10 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if s&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if r&65280 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as)+120)))
	if at == 1 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5941(m, l0, l1, j, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
f:
	an = *(*int32)(unsafe.Add(a, uint32(g-1328)))
	if an == 0 {
		goto p
	}
	goto g
q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9459(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(d))) = 4233
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+172)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ay)
	v = g - 17756
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == u {
		goto r
	}
	w = g - 17752
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = d
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aB != 10 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if y&65280 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(g-17752))) = d
	goto s
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if x&65280 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	goto a
}
func Fn5799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, e, n, i, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, c, T, o, U, V, p, W, q, X int32
	var f, Y, Z, r, aa, k, ab, s, ac, ad, ae, g, t, j, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, d int32
	var aw, u, ax, ay, v, az, w, aA, h, aB, aC, x, aD, l, aE, y int32
	var aF, aG, aH, aI int32
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch A - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn9517(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*uint16)(unsafe.Add(a, uint32(g-83304))) = uint16(t)
	j = g - 83312
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = Fn5315(m, l0, af, 9014508, b, b+8, b+6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == -1 {
		goto e
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = Fn5927(m, j, ai, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if 0 <= al {
		goto f
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*uint16)(unsafe.Add(a, uint32(e-83304))) = uint16(n)
	i = e - 83312
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = Fn5318(m, l0, B, 9014508, b, b+8, b+6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto h
	}
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = Fn5927(m, i, E, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if 0 <= H {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, K)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+120)))
	if Q == 1 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5938(m, l0, l1, i, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(e-1328)))
	if J == 0 {
		goto k
	}
	goto j
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4248
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	p = e - 17756
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if W == o {
		goto m
	}
	q = e - 17752
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = c
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y != 10 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if s&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if r&65280 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as)+120)))
	if at == 1 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5938(m, l0, l1, j, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
f:
	an = *(*int32)(unsafe.Add(a, uint32(g-1328)))
	if an == 0 {
		goto p
	}
	goto g
q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9459(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(d))) = 4248
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+172)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ay)
	v = g - 17756
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == u {
		goto r
	}
	w = g - 17752
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = d
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aB != 10 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if y&65280 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(g-17752))) = d
	goto s
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if x&65280 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	goto a
}
func Fn5800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, e, n, i, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, c, T, o, U, V, p, W, q, X int32
	var f, Y, Z, r, aa, k, ab, s, ac, ad, ae, g, t, j, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, d int32
	var aw, u, ax, ay, v, az, w, aA, h, aB, aC, x, aD, l, aE, y int32
	var aF, aG, aH, aI int32
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch A - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn9517(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*uint16)(unsafe.Add(a, uint32(g-83304))) = uint16(t)
	j = g - 83312
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = Fn5315(m, l0, af, 9073133, b, b+8, b+6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == -1 {
		goto e
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = Fn5927(m, j, ai, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if 0 <= al {
		goto f
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*uint16)(unsafe.Add(a, uint32(e-83304))) = uint16(n)
	i = e - 83312
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = Fn5318(m, l0, B, 9073133, b, b+8, b+6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto h
	}
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = Fn5927(m, i, E, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if 0 <= H {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, K)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+120)))
	if Q == 1 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5938(m, l0, l1, i, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(e-1328)))
	if J == 0 {
		goto k
	}
	goto j
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4248
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	p = e - 17756
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if W == o {
		goto m
	}
	q = e - 17752
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = c
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y != 10 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if s&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if r&65280 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as)+120)))
	if at == 1 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5938(m, l0, l1, j, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
f:
	an = *(*int32)(unsafe.Add(a, uint32(g-1328)))
	if an == 0 {
		goto p
	}
	goto g
q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9459(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(d))) = 4248
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+172)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ay)
	v = g - 17756
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == u {
		goto r
	}
	w = g - 17752
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w))) = d
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aB != 10 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if y&65280 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(g-17752))) = d
	goto s
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if x&65280 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	goto a
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, c, C, D, l, b, E, h, n, F, o, G, H, d, e, I int32
	var p, J, K, f, g, L, q, N, O, P, Q, i, R, S, T, U int32
	var V, W, X, j, k, Y, r, Z, aa, ab, ac, ad, s, ae, af, ag int32
	var ah, t, ai, aj, ak, u, v, al, w, am, an, ao int32
	var ap, x, aq, ar, y, z, as, at, A, au int64
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[45])))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[46])))
	if l2 != 0 {
		goto f
	}
	l = 0
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[47])))
	b = Fn5907(m, C, D, l, ap)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	if b == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&65535 != 1 {
		goto i
	}
	switch o - 36 {
	case 0:
		goto j
	default:
	case 6:
		goto k
	case 7:
		goto l
	case 9:
		goto m
	case 22:
		goto n
	}
	Fn9588(m, l1+81952, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
a:
	Fn5905(m, b, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
f:
	l = l1 + 81998
	goto g
b:
	return
h:
	if n&65535 != 1 {
		goto o
	}
	Fn9588(m, l1+81952, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
i:
	switch o - 36 {
	case 0:
		goto p
	default:
	case 6:
		goto q
	case 7:
		goto r
	case 9:
		goto s
	case 22:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
q:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if 0 <= aq {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+158)))
	if O != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if x < 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = base.I32_wrap_i64(x)
	g = Fn9485(m, f&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(N)
	goto a
r:
	if l2 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	goto a
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn9485(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(J)
	goto a
y:
	base.MemoryCopy(m, p, H, d)
	goto z
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
v:
	base.MemoryCopy(m, q, K, f)
	goto w
d:
	P = Fn11253(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if 0 < ar {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto a
C:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if r&65280 != 0 {
		goto D
	}
E:
	Fn11796(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
A:
	i = 0
	y = 0
F:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(R+i)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+158)))
	Fn5955(m, S, U, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	z = y + 1
	as = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if z < as {
		i = i + 4
		y = z
		goto F
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == 10 {
		goto C
	}
	goto B
D:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	goto E
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+158)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if 0 <= au {
		w = u
		goto e
	}
	v = 0
	if u == v {
		w = v
		goto e
	}
	Fn9587(m, l1+81952)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
j:
	t = l1 + 81952
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if A < 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9593(m, t, aj, base.I32_wrap_i64(A))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
l:
	s = l1 + 81952
	if l2 != 0 {
		goto H
	}
	Fn9588(m, s, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
m:
	Fn9588(m, l1+81952, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9586(m, l1+81952, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9593(m, s, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
G:
	Fn9587(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
e:
	Fn5955(m, b, w, l1+81952)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, ai, b, aj, ak, al, A, am, B, C, an, ao, ap, aq, c, ar int32
	var as, D, d, at, E, au, k, F, av, l, aw, r, s, ax, t, u int32
	var v, G, H, I, w, J, x, ay, az, aA, K, e, aB, aC, aD, L int32
	var N, n, aE, aF, O, aG, aH, aI, P, Q, R, aJ, S, aK, T, U int32
	var V, f, aL, h, aM, aN, aO, i, aP, aQ, W, aR, y, z, X, Y int32
	var Z, o, aa, p, ab, aS, aT, aU, ac, g, aV, aW, aX, ad, ae, q int32
	var aY, aZ, af, a0, a1, a2, ag, a3, ah int32
	_, _, _, _ = az, aH, aT, a1
	j = 0
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	ak = Fn9560(m, aj, 8719160, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A&-3 != 0 {
		goto l
	}
	if A == 0 {
		c = j
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		c = j
		goto f
	}
	C = Fn10037(m, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = C
f:
	if l2 == 0 {
		goto n
	}
	ar = Fn11253(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if T == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	V = U + T<<4
	f = U
g:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aL == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aM != l3 {
		goto d
	}
	if c == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = Fn10036(m, aN, aO, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if i == 0 {
		goto p
	}
	if i == c {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aQ&1 != 0 {
		goto q
	}
	Z = i
r:
	o = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = base.B2i32(o == c)
	if o == c {
		p = aa
		goto e
	}
	if o != 0 {
		Z = o
		goto r
	}
	p = aa
e:
	ab = p
s:
	if ab == 0 {
		goto d
	}
h:
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	aT = Fn9569(m, b+32, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = Fn9459(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	if l6 == 0 {
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if aW&64 != 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aX + 1
i:
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(ac-ad))) = ad
	*(*int32)(unsafe.Add(a, uint32(ac-16))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l6
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = q
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aY&64 != 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
	af = 262
u:
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = Fn11300(m, a0, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	ag = f + 16
	if ag != V {
		f = ag
		goto g
	}
b:
	m.G0 = b + 48
	return
a:
	return
l:
	Fn9533(m, 2, 8766998, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	Fn11869(m, 0, 8880636, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
o:
	d = Fn11703(m, D, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if E != 0 {
		goto v
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R&64 != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto b
	}
	if R&128 != 0 {
		goto x
	}
	Fn9438(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
v:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = au
	F = E << 4
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if av == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aw != l3 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if d != r {
		goto z
	}
A:
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	az = Fn9569(m, b+32, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = Fn9459(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if l6 == 0 {
		goto j
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if aC&64 != 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aD + 1
j:
	L = 8
	*(*int32)(unsafe.Add(a, uint32(K-L))) = L
	*(*int32)(unsafe.Add(a, uint32(K-16))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = n
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aE&64 != 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
	O = 262
C:
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = O
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = Fn11300(m, aG, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	P = 16
	Q = F - P
	if Q != 0 {
		k = k + P
		F = Q
		goto y
	}
	goto w
z:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != ax {
		goto c
	}
	t = 0
	if s == t {
		x = t
		goto k
	}
	u = r + 16
	v = d + 16
	G = s
D:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if H == I {
		goto E
	}
	x = H - I
k:
	if x != 0 {
		goto c
	}
	goto A
E:
	w = 1
	J = G - w
	if J != 0 {
		u = u + w
		v = v + w
		G = J
		goto D
	}
	x = t
	goto k
B:
	O = 6
	goto C
x:
	Fn27978(m, d)
	a = m.M
	goto b
p:
	a3 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a3 != 0 {
		goto b
	}
	ah = f + 16
	if ah != V {
		f = ah
		goto g
	}
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if W == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+288))
	y = aR
	z = W - 1
G:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == c)
	if X == c {
		p = Y
		goto e
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto G
	}
	p = Y
	goto e
F:
	ab = 0
	goto s
t:
	af = 6
	goto u
}
func Fn6228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, bf, p, al, am, bg, I, an, ao, ap, bh, bi, k, aq, ar, as int32
	var J, K, L, N, bj, bk, c, O, q, at, bl, bm, au, bn, h, bo int32
	var bp, bq, br, l, i, bs, av, bt, P, Q, aw, ax, ay, r, az, s int32
	var aA, bu, bv, n, t, bw, g, bx, aB, aC, by, bz, R, S, bA, aD int32
	var T, aE, u, v, bB, aF, bC, bD, aG, U, aH, V, w, bE, x, aI int32
	var aJ, W, bF, bG, bH, d, X, aK, bI, bJ, bK, bL, bM, b, j, e int32
	var bN, aL, bO, Y, Z, aM, aN, aO, y, aP, z, aQ, bP, bQ, aR, bR int32
	var aa, ab, aS, aT, aU, A, aV, B, aW, aX, ac, o, ad, ae, f, aY int32
	var bS, aZ, bT, af, ag, a0, a1, a2, C, a3, D, a4, bU, a5, bV, ah int32
	var ai, a6, a7, a8, E, a9, F, ba, aj, bb, bW, G, bX, ak, bY, bZ int32
	var b0, bc, b1, b2, bd, b3, be int32
	_, _, _ = bq, by, bL
	H = 0
	bf = m.G0
	p = bf - 16
	m.G0 = p
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(al-3) <= 4294967293 {
		goto y
	}
	I = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an != 6 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	k = bi
p:
	aq = 0
	if al == 1 {
		c = aq
		goto f
	}
	ar = l0 - -64
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 8 {
		goto A
	}
	if as == 1 {
		c = aq
		goto f
	}
	J = 9
	K = ar
	L = 2
	N = 19
q:
	Fn9525(m, J, L, 0, N, K)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
a:
	m.G0 = p + 16
	return
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if q == 0 {
		goto B
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 0 {
		x = h
		goto g
	}
	if c == 0 {
		x = h
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bo&16 != 0 {
		goto C
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if l != i {
		goto D
	}
	n = h
	t = l
E:
	bw = *(*int32)(unsafe.Add(a, uint32(O-12)))
	if bw == t {
		x = n
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if n != 0 {
		goto F
	}
G:
	aB = t + 88
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aC == 0 {
		goto H
	}
	R = aC
I:
	S = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(S+(bA|R)<<2)))
	if aD == -1 {
		goto J
	}
	T = aD + S
	aE = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aE == g {
		V = T
		goto r
	}
	u = T
	v = aE
K:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bB != R {
		goto h
	}
	if v == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aF != bC {
		goto h
	}
	bD = Fn27942(m, v+16, g+16, aF)
	a = m.M
	if bD == 0 {
		V = u
		goto r
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aG == -1 {
		goto L
	}
	U = aG + S
	aH = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aH != g {
		u = U
		v = aH
		goto K
	}
	V = U
r:
	w = V
s:
	if w != 0 {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = bE
N:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+17)))
	if bF&32 != 0 {
		bd = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
A:
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	c = bk
	goto f
y:
	am = 1
	Fn9524(m, am, 2)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		J = am
		K = H
		L = H
		N = 0
		goto q
	}
b:
	return
z:
	ao = 1
	if an == ao {
		k = H
		goto p
	}
	ap = Fn9542(m, I, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if ap != 0 {
		k = ap
		goto p
	}
	J = 9
	K = I
	L = ao
	N = 5
	goto q
B:
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	if at != 0 {
		goto O
	}
P:
	au = 0
	Fn11869(m, au, 8491073, au)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	goto a
O:
	bl = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bm = *(*int32)(unsafe.Add(a, _consts[49]))
	if bl == bm {
		goto a
	}
	goto P
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(bd)+204))
	if b3 != 0 {
		goto Q
	}
	be = 2
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be
	goto a
u:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b == e {
		o = j
		goto d
	}
	if j&1 != 0 {
		o = j
		goto d
	}
	if b == 0 {
		ac = j
		goto v
	}
	if 3 < uint32(j&7) {
		ac = j
		goto v
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bN&1 != 0 {
		goto S
	}
	aO = b
T:
	y = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = base.B2i32(y == e)
	if y == e {
		z = aP
		goto i
	}
	if y != 0 {
		aO = y
		goto T
	}
	z = aP
i:
	aQ = z
U:
	if aQ != 0 {
		goto V
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bQ&1 != 0 {
		goto W
	}
	aU = e
X:
	A = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = base.B2i32(A == b)
	if A == b {
		B = aV
		goto j
	}
	if A != 0 {
		aU = A
		goto X
	}
	B = aV
j:
	aW = B
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aW != 0 {
		o = aX
		goto d
	}
	ac = aX
v:
	if ac&16 == 0 {
		bd = X
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
Z:
	bK = *(*int32)(unsafe.Add(a, _consts[49]))
	bL = Fn9980(m, bK, 8676049, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto a
k:
	if k == 0 {
		goto aa
	}
	aK = Fn10037(m, k)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if aK != 0 {
		b = aK
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	Fn11869(m, 0, 8880636, p)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	goto a
M:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	d = bH
	X = bG
	goto k
g:
	if c != 0 {
		goto ab
	}
	aI = O - 12
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if x != 0 {
		d = x
		X = aJ
		goto k
	}
	W = aJ
	goto N
C:
	bp = *(*int32)(unsafe.Add(a, _consts[49]))
	bq = Fn9980(m, bp, 8549294, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
D:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bs&1 != 0 {
		goto ad
	}
	ay = l
ae:
	r = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = base.B2i32(r == i)
	if r == i {
		s = az
		goto l
	}
	if r != 0 {
		ay = r
		goto ae
	}
	s = az
l:
	aA = s
af:
	if aA == 0 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	n = bv
	t = bu
	goto E
ad:
	av = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if av == 0 {
		goto ag
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+288))
	P = bt
	Q = av - 1
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = base.B2i32(aw == i)
	if aw == i {
		s = ax
		goto l
	}
	if Q != 0 {
		P = P + 4
		Q = Q - 1
		goto ah
	}
	s = ax
	goto l
ag:
	aA = 0
	goto af
F:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bx&4 != 0 {
		d = n
		X = t
		goto k
	}
	goto G
H:
	by = Fn11765(m, g)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = bz
	goto I
J:
	w = 0
	goto s
L:
	w = 0
	goto s
ab:
	aI = c + 16
	goto ac
aa:
	b = 0
	goto u
d:
	ad = 1
	switch int32(uint32(o)>>10)&7 - ad {
	case 0:
		goto e
	case 1:
		ae = ad
		goto m
	case 2:
		goto w
	case 3:
		goto x
	default:
	}
	switch o&7 - 2 {
	case 0:
		ae = ad
		goto m
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj&512 != 0 {
		goto ai
	}
	if aj&128 == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	G = c
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = G + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if bY == 0 {
		goto ak
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	if b2&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
S:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aL == 0 {
		goto al
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Y = bO
	Z = aL - 1
am:
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	aN = base.B2i32(aM == e)
	if aM == e {
		z = aN
		goto i
	}
	if Z != 0 {
		Y = Y + 4
		Z = Z - 1
		goto am
	}
	z = aN
	goto i
al:
	aQ = 0
	goto U
V:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bP
	goto d
W:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if aR == 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aa = bR
	ab = aR - 1
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = base.B2i32(aS == b)
	if aS == b {
		B = aT
		goto j
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab - 1
		goto ao
	}
	B = aT
	goto j
an:
	aW = 0
	goto Y
m:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b == f {
		goto e
	}
	aY = 0
	if base.B2i32(b == aY)|(ae^1) == aY {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
x:
	ae = 0
	goto m
w:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bS&1 != 0 {
		goto ar
	}
	a2 = b
as:
	C = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = base.B2i32(C == f)
	if C == f {
		D = a3
		goto n
	}
	if C != 0 {
		a2 = C
		goto as
	}
	D = a3
n:
	a4 = D
at:
	if a4 != 0 {
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bU&1 != 0 {
		goto au
	}
	a8 = f
av:
	E = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = base.B2i32(E == b)
	if E == b {
		F = a9
		goto o
	}
	if E != 0 {
		a8 = E
		goto av
	}
	F = a9
o:
	ba = F
aw:
	if ba != 0 {
		goto e
	}
	goto aq
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aZ == 0 {
		goto ax
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+288))
	af = bT
	ag = aZ - 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	a1 = base.B2i32(a0 == f)
	if a0 == f {
		D = a1
		goto n
	}
	if ag != 0 {
		af = af + 4
		ag = ag - 1
		goto ay
	}
	D = a1
	goto n
ax:
	a4 = 0
	goto at
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if a5 == 0 {
		goto az
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+288))
	ah = bV
	ai = a5 - 1
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a7 = base.B2i32(a6 == b)
	if a6 == b {
		F = a7
		goto o
	}
	if ai != 0 {
		ah = ah + 4
		ai = ai - 1
		goto aA
	}
	F = a7
	goto o
az:
	ba = 0
	goto aw
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bb != 0 {
		goto aB
	}
	if aj&128 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
aB:
	bW = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uint32(bZ) < 1073741824 {
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	if b0&4 == 0 {
		goto c
	}
	bc = Fn11492(m, G)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if bc != 0 {
		G = bc
		goto aj
	}
	goto a
Q:
	be = 3
	goto R
}
func Fn6550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, F, i, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, e, U, k, g, V, l, W, d, n, p, c int32
	var q, r, o, s, X, h, f, Y, j, Z, aa, ab, t, ac, ad, ae int32
	var af, ag, ah, u int32
	var ai, v, aj, ak, al, w, x, am, an, y, z int64
	_ = ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	C = Fn9560(m, B, 8509581, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i <= 15 {
		goto f
	}
	if 65 <= uint32(i) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K < 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 8 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 32 {
		goto j
	}
	e = Fn9485(m, i&120+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = m.G0
	d = W - 32
	m.G0 = d
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	if uint32(g-65) <= 4294967246 {
		goto k
	}
	n = d + 16
	if 4294967232 <= uint32(g-65) {
		goto l
	}
d:
	m.G0 = d + 32
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(k+af))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah&64 != 0 {
		goto m
	}
	u = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = b + 48
	return
a:
	return
e:
	E = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn6476(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9536(m, G, 1, 9073008, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9536(m, I, 1, 9014127, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9536(m, L, 2, 9211118, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	P = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9536(m, P, 3, 8747994, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9536(m, S, 4, 8747041, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[51])) = 28
	goto d
l:
	p = m.G0
	c = (p - 512) & -64
	m.G0 = c
	if k == 0 {
		goto c
	}
	if uint32((g-65)&255) <= 191 {
		goto c
	}
	if l == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	if d == 0 {
		goto o
	}
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	w = ak ^ -7276294671716946913
	x = al ^ 5840696475078001361
p:
	if n == 0 {
		goto q
	}
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	y = am ^ 6620516959819538809
	z = an ^ 2270897969802886507
r:
	q = 0
	base.MemoryFill(m, c - -64, q, int32(293))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(g) | 8192 ^ 7640891576939301128
	r = 96
	base.MemoryFill(m, c+416, q, r)
	o = c + 384
	base.MemoryCopy(m, o, l, int32(32))
	s = 128
	base.MemoryCopy(m, c+r, o, s)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = s
	X = m.G0
	h = X - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	f = 0
s:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+f))) = uint8(j)
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+f+1))) = uint8(j)
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa+f+2))) = uint8(j)
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ab+f+3))) = uint8(j)
	t = f + 4
	if 128 != t {
		f = t
		goto s
	}
	ac = Fn27349(m, c, k, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = p
	goto d
c:
	Fn27482(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	w = -7276294671716946913
	x = 5840696475078001361
	goto p
q:
	y = 6620516959819538809
	z = 2270897969802886507
	goto r
m:
	u = 6
	goto n
}
func Fn7101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, b, aj, ak, aZ, a0, a1, a2, a3, f, p, a4, a5, C, D, a6 int32
	var al, a7, E, F, a8, am, G, q, r, h, a9, an, ba, H, I, bb int32
	var ao, bc, J, K, bd, ap, v, aq, i, L, be, ar, as, w, c, bf int32
	var N, at, bg, bh, au, bi, bj, x, bk, av, bl, aw, bm, bn, y, bo int32
	var bp, bq, br, ax, bs, bt, bu, bv, bw, bx, by, ay, bz, az, bA, bB int32
	var bC, bD, aA, bE, bF, aB, bG, bH, bI, bJ, bK, aC, s, O, z, bL int32
	var P, Q, j, aD, R, aE, S, aF, T, aG, aH, aI, U, bM, aJ, V int32
	var aK, aL, A, bN, g, bO, bP, bQ, bR, bS, bT, bU, aM, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, aN, b6, b7, b8, b9, d, k, ca int32
	var aO, cb, W, X, cc, aP, cd, Y, Z, ce, aQ, e, aR, cf, cg, aa int32
	var ab, ch, aS, ac, ad, ci, aT, l, t, u, n, cj, aU, ck, ae, af int32
	var cl, aV, cm, ag, ah, cn, aW, B, aX, o, ai, co, cp, cq int32
	_, _, _, _, _, _, _, _, _ = a0, bx, bE, bJ, bP, bR, b0, b3, cp
	aY = m.G0
	b = aY - 48
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj <= 0 {
		goto v
	}
	a2 = Fn11256(m, aj)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2
	f = l0 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a4&4 != 0 {
		goto w
	}
	if p != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
k:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = a9 & 4
	if an != 0 {
		goto y
	}
	if uint32(r) <= uint32(h) {
		i = q
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = h
	K = bc + h*24 + 8
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bd != 0 {
		v = J
		goto l
	}
	ap = J + 1
	if r != ap {
		J = ap
		K = K + 24
		goto z
	}
	i = q
d:
	L = i
A:
	if L == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, _consts[35]))
	if be != 0 {
		goto b
	}
	if l1 == 1 {
		goto B
	}
	ar = 12
C:
	as = L
D:
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if at&65280 != 0 {
		goto E
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+244))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	x = 0
	Fn10032(m, bj, c, au, b+24, x, x, x, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if av == 0 {
		goto m
	}
	Fn11796(m, b+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if av != 3 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+244))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+ar)))
	y = 0
	Fn10032(m, bn, c, aw, b+24, y, y, y, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bp != 0 {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = br - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bt&-1008 != 0 {
		goto n
	}
	Fn11207(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
n:
	Fn11796(m, b+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
	bx = Fn9980(m, bw, 8878964, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
v:
	if l1 == 1 {
		goto I
	}
	ak = 8410788
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	aZ = *(*int32)(unsafe.Add(a, _consts[43]))
	a0 = Fn10001(m, aZ, 0, 8585121, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
I:
	ak = 8462463
	goto J
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	goto k
o:
	G = p
	goto i
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 0
	F = a7 + 8
K:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a8 != 0 {
		G = E
		goto i
	}
	am = E + 1
	if p != am {
		E = am
		F = F + 24
		goto K
	}
	goto o
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 0
	D = a5 + 8
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a6 != 0 {
		G = C
		goto i
	}
	al = C + 1
	if p != al {
		C = al
		D = D + 16
		goto M
	}
	goto o
w:
	if p != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto k
l:
	if uint32(r) <= uint32(v) {
		i = q
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto N
	}
	i = aq + v*24
	goto d
y:
	if uint32(r) <= uint32(h) {
		i = q
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = h
	I = ba + h<<4 + 8
O:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bb != 0 {
		v = H
		goto l
	}
	ao = H + 1
	if r != ao {
		H = ao
		I = I + 16
		goto O
	}
	i = q
	goto d
N:
	L = aq + v<<4
	goto A
B:
	ar = 8
	goto C
P:
	cp = Fn9980(m, aA, 8585156, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
E:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	goto F
p:
	if aB&2 != 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = Fn11300(m, b2, b+24)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b7&-1008 != 0 {
		goto q
	}
	Fn11207(m, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
q:
	Fn11796(m, b+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = ca & 4
	if aO != 0 {
		goto S
	}
	if uint32(d) <= uint32(k) {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = k
	Z = cd + k*24 + 8
T:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ce != 0 {
		e = Y
		goto r
	}
	aQ = Y + 1
	if d != aQ {
		Y = aQ
		Z = Z + 24
		goto T
	}
e:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = cj & 4
	if aU != 0 {
		goto U
	}
	if uint32(u) <= uint32(n) {
		o = t
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = n
	ah = cm + n*24 + 8
V:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cn != 0 {
		B = ag
		goto s
	}
	aW = ag + 1
	if u != aW {
		ag = aW
		ah = ah + 24
		goto V
	}
	o = t
f:
	ai = o
W:
	if ai == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	if co == 0 {
		as = ai
		goto D
	}
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ay&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	aB = ay
	goto p
G:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = bq
	goto p
H:
	Fn11591(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto n
X:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bz - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az == 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bB&-1008 != 0 {
		goto t
	}
	Fn11207(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
t:
	Fn11796(m, b+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[43]))
	if l1 != 1 {
		goto P
	}
	bE = Fn9980(m, aA, 8585197, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Y:
	Fn11591(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto t
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bG - 4 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
	Fn11796(m, b+24)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = bU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM == 0 {
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bW&-1008 != 0 {
		goto u
	}
	Fn11207(m, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
u:
	Fn11796(m, b+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[52]))
	b0 = Fn9980(m, bZ, 9080814, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if 57 < O {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if O <= 47 {
		goto ac
	}
ad:
	P = s + 16
	Q = b + 44
	j = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	R = base.B2i32(aD == 45)
	aE = P + R
	S = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		g = j
		goto c
	}
	aF = z - R
	if 10 < aF {
		g = j
		goto c
	}
	if base.B2i32(aF == 10)&base.B2i32(51 <= S) != 0 {
		g = j
		goto c
	}
	T = S - 48
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	if aD == 45 {
		goto ae
	}
	aG = 1
af:
	if z != aG {
		goto ag
	}
	A = T
ah:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bN == 45 {
		goto ai
	}
	if A < 0 {
		g = j
		goto c
	}
aj:
	g = 1
c:
	if g == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bP = Fn11302(m, aC, bO, b+24)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto j
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = Fn11302(m, bH, bI, b+24)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto j
h:
	bR = Fn11285(m, aC, s, b+24)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto j
ac:
	if O != 45 {
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if uint32((bL-58)&255) < 246 {
		goto h
	}
	goto ad
ae:
	aG = 2
	goto af
ag:
	aH = R ^ -1 + z
	aI = T
	U = aE + 1
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aJ = (bM - 48) & 255
	if 9 < uint32(aJ) {
		g = j
		goto c
	}
	V = aI*10 + aJ
	*(*int32)(unsafe.Add(a, uint32(Q))) = V
	aK = 1
	aL = aH - aK
	if aL != 0 {
		aH = aL
		aI = V
		U = U + aK
		goto ak
	}
	A = V
	goto ah
ai:
	if A-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0 - A
	goto aj
ab:
	Fn11591(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto u
R:
	Fn11591(m, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto q
r:
	if uint32(d) <= uint32(e) {
		goto e
	}
	aR = d - 1
	if aO != 0 {
		goto al
	}
	if e == aR {
		l = d
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = cg + e*24 + 32
	ad = e + 1
am:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ci == 0 {
		goto an
	}
	l = ad
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto e
S:
	if uint32(d) <= uint32(k) {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = k
	X = cb + k<<4 + 8
ao:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cc != 0 {
		e = W
		goto r
	}
	aP = W + 1
	if d != aP {
		W = aP
		X = X + 16
		goto ao
	}
	goto e
ap:
	aa = cf + e<<4 + 24
	ab = e + 1
aq:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ch == 0 {
		goto ar
	}
	l = ab
	goto g
al:
	if e == aR {
		l = d
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	goto ap
ar:
	aS = ab + 1
	if aS != d {
		aa = aa + 16
		ab = aS
		goto aq
	}
	l = d
	goto g
an:
	aT = ad + 1
	if aT != d {
		ac = ac + 24
		ad = aT
		goto am
	}
	l = d
	goto g
s:
	if uint32(u) <= uint32(B) {
		o = t
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU != 0 {
		goto as
	}
	o = aX + B*24
	goto f
U:
	if uint32(u) <= uint32(n) {
		o = t
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = n
	af = ck + n<<4 + 8
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cl != 0 {
		B = ae
		goto s
	}
	aV = ae + 1
	if u != aV {
		ae = aV
		af = af + 16
		goto at
	}
	o = t
	goto f
as:
	ai = aX + B<<4
	goto W
}
func Fn7779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, Z, b, h, z, aa, A, ab, ac, k, ad, ae, af, ag, B, C int32
	var D, E, l, n, F, G, ah, o, p, q, r, ai, H, I, aj, J int32
	var s, t, ak, al, c, u, i, K, v, L, am, N, an, ao, ap, aq int32
	var ar, O, d, as, f, at, au, av, P, aw, Q, w, ax, ay, az, R int32
	var aA, S, aB, T, U, aC, aD, g, aE, aF, V, aG, aH int32
	var x, aI, y, j float64
	var W, X, Y int64
	e = 0
	Z = m.G0
	b = Z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-4) <= 4294967292 {
		goto l
	}
	A = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 9 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	if B != 0 {
		goto o
	}
	C = 14
p:
	D = 1
	if B != 0 {
		goto q
	}
	E = 9
r:
	o = E
	p = A
	q = C
	r = D
d:
	Fn9525(m, o, r, 0, q, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
s:
	Fn9533(m, 2, 8782887, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
e:
	if base.F64_lt(j, float64(0)) != 0 {
		t = 0
		goto f
	}
	if base.F64_ge(j, float64(1.844674407370955e+13)) != 0 {
		t = 0
		goto f
	}
	W = base.I64_trunc_sat_f64_u(base.F64_mul(j, float64(1e+06)))
	X = 1000000
	Y = base.I64_div_u_s(W, X)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W - Y*X
	t = b + 24
f:
	Fn9208(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	c = al - 80
	m.G0 = c
	u = 0
	base.MemoryFill(m, c+12, u, int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	if s != 0 {
		goto t
	}
	i = u
u:
	if i != 0 {
		goto v
	}
	K = u
w:
	v = b + 16
	if v != 0 {
		goto x
	}
	L = 0
y:
	am = K | L
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(am)
	N = Fn9238(m, l, 7, 0, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if N == 0 {
		goto z
	}
	O = N
A:
	m.G0 = c + 80
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as == 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if at != 0 {
		goto B
	}
	Fn11797(m, f+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aw&64 != 0 {
		goto C
	}
	Q = 262
D:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(w)+64)))
	az = ay | 16
	*(*uint16)(unsafe.Add(a, uint32(w)+64)) = uint16(az)
E:
	Fn9211(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aE&64 != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	V = aF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto b
	}
	Fn9438(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
i:
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(y)<<1) {
		goto s
	}
	if h == 3 {
		goto F
	}
	J = 0
G:
	s = J
	j = y
	goto e
H:
	aI = *(*float64)(unsafe.Add(a, uint32(n)))
	y = aI
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	s = I
	j = base.F64_convert_i32_s(aj)
	goto e
I:
	if h == 3 {
		goto J
	}
	H = 0
K:
	I = H
	goto j
l:
	z = 1
	Fn9524(m, z, 3)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		o = z
		p = e
		q = e
		r = e
		goto d
	}
a:
	return
k:
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if h == 1 {
		I = 0
		goto j
	}
	n = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 5 {
		goto H
	}
	if F == 1 {
		goto I
	}
	G = 2
	x = Fn9551(m, n, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if base.F64_eq(x, x) != 0 {
		y = x
		goto i
	}
	o = 9
	p = n
	q = 21
	r = G
	goto d
m:
	ac = *(*int32)(unsafe.Add(a, _consts[54]))
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == ad {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ae == af {
		goto k
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	C = 0
	goto p
q:
	E = D
	goto r
J:
	H = l0 + 80
	goto K
F:
	J = l0 + 80
	goto G
t:
	i = b + 44
	goto u
v:
	K = 2
	goto w
x:
	L = 4
	goto y
z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ao
	if i != 0 {
		goto L
	}
M:
	if v != 0 {
		goto N
	}
O:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+72))
	O = ar
	goto A
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	goto O
g:
	if d == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R&64 != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto c
	}
	if R&128 != 0 {
		goto P
	}
	Fn9438(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T != 0 {
		goto Q
	}
	U = 8589576
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn9216(m, l, 0, 2, 1, 12, 8575667, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto E
B:
	Fn9637(m, f, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
C:
	Q = 6
	goto D
P:
	Fn27978(m, d)
	a = m.M
	goto c
Q:
	U = T + 16
	goto R
}
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var o, c, b, V, W, X, C, p, Y, q, Z, r, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, D int32
	var at, au, av, aw, ax, E, ay, az, aA, aB, aC, j, aD, F, aE, aF int32
	var G, aG, H, s, t, aH, d, aI, aJ, I, aK, u, aL, aM, aN, aO int32
	var aP, J, aQ, k, aR, aS, e, f, aT, aU, K, g, L, N, v, w int32
	var l, x, aV, aW, O, aX, aY, P, Q, aZ, a0, a1, R, y, z, S int32
	var a2, a3, a4, a5, n, a6, a7, T, a8, a9, ba, A, h, bb, bc, bd int32
	var be, bf, bg, bh, U, bi, bj, B, bk, i int32
	_, _, _ = aB, aM, aR
	o = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	if q != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	if r != 0 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	m.T0[ac].(func(*base.Module, int32))(m, c+-12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	m.T0[af].(func(*base.Module, int32))(m, c+-32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l2, c+-12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l2, c+-32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42
	Fn11863(m, 2, 8951617, c+-48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+696))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32, int32))(m, l2+692, 6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = o
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if F != 0 {
		goto p
	}
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if G == 0 {
		e = j
		goto f
	}
	m.T0[G].(func(*base.Module, int32))(m, c+-32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = j
f:
	if e == 0 {
		goto r
	}
	f = l5 + 1
	if 32769 <= uint32(f) {
		goto s
	}
	K = b - (l5+16)&-16
	m.G0 = K
	g = K
t:
	if l5 != 0 {
		goto u
	}
v:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+g))) = uint8(L)
	if 2 <= uint32(f) {
		goto w
	}
	z = L
x:
	S = z + g
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a3 = base.I32_rem_u_s(z, int32(20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+a3))))
	a5 = a2 ^ a4
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(a5)
y:
	n = Fn15623(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if uint32(n) <= uint32(l5+41) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	A = Fn27977(m, n)
	a = m.M
	h = Fn15648(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	bc = Fn14979(m, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto b
	}
	be = Fn16395(m, h, 4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto b
	}
	bg = Fn14984(m, h, A, c+-32, g, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		goto b
	}
	U = A
A:
	Fn15645(m, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15598(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = U
B:
	if uint32(f) < 32769 {
		i = B
		goto c
	}
	Fn9438(m, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = B
c:
	m.G0 = b - -64
	return i
h:
	C = l5 + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	p = Fn27977(m, C)
	a = m.M
	if l5 != 0 {
		goto C
	}
D:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+p))) = uint8(Y)
	i = p
	goto c
C:
	base.MemoryCopy(m, p, l4, l5)
	goto D
g:
	s = 0
	t = Fn9264(m, H, 8990680, 8, s, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if t == 0 {
		i = s
		goto c
	}
	d = Fn9252(m, t, -1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if d == 0 {
		k = o
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = Fn14289(m, d+16, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = Fn16147(m, I)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn14230(m, I)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		k = u
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		k = u
		goto d
	}
	Fn9438(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = u
d:
	aR = Fn9230(m, t, 3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = k
	goto f
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Z != 0 {
		H = q
		goto g
	}
	goto j
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aa != 0 {
		H = r
		goto g
	}
	goto l
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 42
	Fn11863(m, 2, 8951658, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+696))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, l2+692, 6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = o
	goto e
E:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = Fn14289(m, D, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn16147(m, E)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn14230(m, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = az
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D != 0 {
		goto E
	}
	goto o
p:
	m.T0[F].(func(*base.Module, int32))(m, c+-12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto q
r:
	i = 0
	goto c
s:
	aT = Fn9485(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
	goto t
u:
	base.MemoryCopy(m, g, l4, l5)
	goto v
w:
	N = 1
	if uint32(f) <= uint32(N) {
		goto F
	}
	v = f
G:
	w = l6
	l = 0
H:
	x = l + g
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aW = base.I32_div_u_s(l, int32(20))
	O = w + aW*-20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aY = aV ^ aX
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aY)
	P = 1
	Q = x + P
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a1)
	R = 2
	y = l + R
	if v&-2 != y {
		w = w + R
		l = y
		goto H
	}
	if v&1 == 0 {
		goto y
	}
	z = y
	goto x
F:
	v = N
	goto G
z:
	Fn15598(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+556))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32))(m, T, 2000, 9209277, 8750221)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = 0
	goto B
b:
	Fn27978(m, A)
	a = m.M
	U = 0
	goto A
}
func Fn8730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, c, s, t, u, v, w, x, y, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, b, z, A, aw, ax, ay int64
	var az, d, B int64
	var aA, g, o, aB, p, k, C, e, f, h, i, j, q, aC, D, aD int32
	var aE, E, aF, F, aG, aH, G, aI, aJ, r, aK, H, I, J, K, aL int32
	var aM, L, aN, aO, N, l, aP, O int32
	n = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	if l2 == 0 {
		goto e
	}
	if uint32(l4) <= uint32(l2) {
		goto e
	}
	o = 0
	Fn8924(m, o, 2, 8485387, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	O = o
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	m.G0 = g + 16
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if p&32 != 0 {
		goto h
	}
	switch l4 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		B = n
	case 7:
		goto m
	}
n:
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(B)
o:
	l = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = aP + l4
	goto g
c:
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	switch l4 - 1 {
	case 0:
		goto p
	case 1:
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
	default:
	}
	if p&64 == 0 {
		A = n
		goto f
	}
	z = n
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	F = Fn11845(m, 0, 8429250, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if aH&64 != 0 {
		goto y
	}
	G = 262
z:
	l = G
	goto d
f:
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(A)
	goto o
a:
	if p&64 != 0 {
		z = b
		goto x
	}
	if uint64(b) < 2147483648 {
		A = b
		goto f
	}
	D = Fn11710(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if aE&64 != 0 {
		goto A
	}
	E = 262
B:
	l = E
	goto d
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	b = av
	goto a
q:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == 16 {
		goto C
	}
	au = int64(*(*uint16)(unsafe.Add(a, uint32(q))))
	b = au
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == 16 {
		goto D
	}
	aq = int64(*(*uint16)(unsafe.Add(a, uint32(j))))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	b = aq | ar<<16
	goto a
s:
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == 16 {
		goto E
	}
	am = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	b = am
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	b = ad<<8 | ae | af<<16 | ag<<24 | ah<<32
	goto a
u:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	b = X<<8 | Y | Z<<16 | aa<<24 | ab<<32 | ac<<40
	goto a
v:
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	b = Q<<8 | R | S<<16 | T<<24 | U<<32 | V<<40 | W<<48
	goto a
w:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k != 16 {
		P = *(*int64)(unsafe.Add(a, uint32(C)))
		b = P
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(C)))
	s = 56
	t = 65280
	u = 40
	v = 16711680
	w = 24
	x = 4278190080
	y = 8
	b = c<<(uint(s)%64) | c&t<<(uint(u)%64) | (c&v<<(uint(w)%64) | c&x<<(uint(y)%64)) | (int64(uint64(c)>>(uint(y)%64))&x | int64(uint64(c)>>(uint(w)%64))&v | (int64(uint64(c)>>(uint(u)%64))&t | int64(uint64(c)>>(uint(s)%64))))
	goto a
E:
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	b = ai | aj<<8 | ak<<16 | al<<24
	goto a
D:
	an = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	b = an | ao<<8 | ap<<16
	goto a
C:
	as = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	b = as | at<<8
	goto a
A:
	E = 6
	goto B
y:
	G = 6
	goto z
b:
	if 18446744069414584319 < uint64(d-2147483648) {
		B = d
		goto n
	}
	L = Fn11711(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aO&64 != 0 {
		goto F
	}
	N = 262
G:
	l = N
	goto d
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = int64(*(*int8)(unsafe.Add(a, uint32(aM))))
	d = az
	goto b
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = int64(*(*int16)(unsafe.Add(a, uint32(aL))))
	d = ay
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	H = aK << 8
	I = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	J = I & 255 << 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if I < 0 {
		d = base.I64_extend_i32_s(K | H | J | -16777216)
		goto b
	}
	d = base.I64_extend_i32_s(K | J | H)
	goto b
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = int64(*(*int32)(unsafe.Add(a, uint32(aJ))))
	d = ax
	goto b
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(aI)))
	d = aw
	goto b
F:
	N = 6
	goto G
}
func Fn8782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, k, b, c, l, Z, aa, ab, ac, ad, v, ae, n, w, o int32
	var x, af, ag, ah, ai, y, aj, ak, al, am, an, ao, ap, aq, ar, z int32
	var A, as, at, au, B, av, aw, ax, p, q, ay, az, C, aA, aB, aC int32
	var aD, aE, aF, e, D, E, F, r, aG, aH, G, aI, aJ, aK, H, I int32
	var aL, J, aM, K, s, h, L, N, O, P, Q, R, f, aN, aO, aP int32
	var aQ, S, aR, aS, aT, aU, aV, aW, aX, aY, aZ, T, a0, a1, a2, a3 int32
	var a4, a5, a6, t, u, g, a7, U, i, a8, j, a9, d, V, ba int32
	var bb, bc, bd, be, W, bf, bg, bh int64
	_ = aq
	X = m.G0
	m.G0 = X - 32
	Y = m.G0
	if Y < 0 {
		goto f
	}
	k = 1
	if l0 == 0 {
		d = k
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		d = k
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		d = k
		goto b
	}
	l = c + 692
	Z = *(*int32)(unsafe.Add(a, uint32(c)+696))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32, int32))(m, l, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	v = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if v == 1 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	as = *(*int32)(unsafe.Add(a, uint32(A)+556))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.T0[at].(func(*base.Module, int32))(m, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+128))
	av = *(*int32)(unsafe.Add(a, uint32(B)+556))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.T0[aw].(func(*base.Module, int32))(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = be
	ay = *(*int32)(unsafe.Add(a, uint32(c)+700))
	switch ay {
	case 0, 2:
		goto h
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 2
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA == 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+712))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D == 0 {
		f = e
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == E {
		f = e
		goto d
	}
	if uint32(e) < uint32(E) {
		goto k
	}
	H = e
	I = D
l:
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	J = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, I, H*24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+712))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(K) <= uint32(s) {
		f = K
		goto d
	}
	h = s*24 + 16
	L = s
	N = J
m:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(h+N-8))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*uint8)(unsafe.Add(a, uint32(P+h))) = uint8(O)
	Q = L + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if uint32(Q) < uint32(R) {
		h = h + 24
		L = Q
		N = P
		goto m
	}
	f = R
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aO&1 != 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = aZ
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if a0&16 != 0 {
		goto o
	}
	t = T
	u = v
p:
	if u != 0 {
		d = u
		goto b
	}
	g = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if a7 != 0 {
		d = g
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if W == 0 {
		d = g
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if U != 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[59]))
	if i == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 == 44 {
		goto e
	}
	bf = *(*int64)(unsafe.Add(a, uint32(i)+360))
	*(*int64)(unsafe.Add(a, uint32(i)+360)) = bf + W
e:
	if U == 0 {
		d = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+780))
	if j == 0 {
		d = g
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 44 {
		d = g
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(j)+360))
	bh = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+360)) = bg + bh
	d = g
b:
	V = d
q:
	ba = m.G0
	m.G0 = ba + 32
	return V
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(n)+556))
	o = *(*int32)(unsafe.Add(a, uint32(c)+128))
	x = *(*int32)(unsafe.Add(a, uint32(o)+520))
	if x != 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.T0[ak].(func(*base.Module, int32))(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bb = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = bb
	ao = *(*int32)(unsafe.Add(a, uint32(c)+696))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	goto c
r:
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[af].(func(*base.Module, int32, int32, int32, int32))(m, n, x, o+513, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto s
h:
	az = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	V = 0
	goto q
i:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+856))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+164))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD
	goto j
k:
	F = e
	r = e * 24
t:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11796(m, aG+r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	G = F + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(G) < uint32(aI) {
		F = G
		r = r + 24
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+712))
	H = aK
	I = aJ
	goto l
n:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if aQ&64 == 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+648)) = aX
		goto c
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+645)) = uint8(S)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+696))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32, int32))(m, l, S)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = aV
	goto c
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+156))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn8782(m, l0, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = a6
	u = a4
	goto p
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, b, n, ad, ae, af, s, B, C, ag, h, ah, o, ai, D, E int32
	var aj, p, ak, t, F, al, am, an, i, ao, ap, G, aq, ar, as, j int32
	var at, au, H, I, av, q, J, K, k, aw, ax, ay, az, L, aA, N int32
	var O, u, v, w, aB, P, x, aC, aD, Q, aE, R, S, y, T, aF int32
	var aG, z, aH, U, c, e, aI, aJ, aK, l, aL, aM, g, aN, V, W int32
	var X, Y, aO, aP, A, Z, aQ, f, aR, aS, aT, aU, aV, aW, r, aa int32
	var aX, ab, aY, d int32
	_, _ = ax, aC
	ac = m.G0
	b = ac - 4112
	m.G0 = b
	n = l2 + l3
	if base.I32_popcnt(l5) != 1 {
		goto e
	}
	if l5&15 == 0 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if ad == 1 {
		goto i
	}
j:
	s = 0
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(s)
	if l1 != 0 {
		goto k
	}
	B = s
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	d = s
b:
	m.G0 = b + 4112
	return d
e:
	C = -1
	if l1 == 0 {
		d = C
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ag == 0 {
		d = C
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 0
	h = Fn9494(m, l1+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	o = h
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		goto d
	}
	D = 58
	E = Fn27947(m, o, D)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj == D {
		goto n
	}
	p = 0
o:
	if p != 0 {
		goto p
	}
	t = 0
q:
	F = 0
	al = Fn8903(m, o, b, F, F, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto r
	}
	aq = Fn8904(m, b, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto s
	}
	Fn9438(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if j == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	H = au - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto c
	}
	I = j
t:
	Fn9438(m, I)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = -1
	goto b
i:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9438(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto j
	}
a:
	return 0
k:
	B = l1 + 16
	goto l
c:
	d = -1
	goto b
d:
	Fn9438(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if z != 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	f = aQ
f:
	aR = Fn9494(m, f+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if aT == 1 {
		goto v
	}
w:
	aW = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	r = 0
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		d = r
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		d = r
		goto b
	}
	if aa&128 != 0 {
		goto x
	}
	Fn9438(m, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = r
	goto b
n:
	p = E
	goto o
p:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ak)
	t = p + 1
	goto q
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if q == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if K == 0 {
		goto z
	}
	k = K + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if uint32(aw) <= uint32(k) {
		goto A
	}
	L = q
B:
	aA = 58
	*(*uint8)(unsafe.Add(a, uint32(L+k+15))) = uint8(aA)
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = k
	O = N
	u = k
C:
	v = Fn27955(m, b)
	a = m.M
	w = u + v
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if uint32(w) < uint32(aB) {
		R = O
		S = u
		y = v
		T = w
		goto D
	}
	P = v
	x = w
E:
	aC = Fn11736(m, b+4104, x, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = Q
	S = aE
	y = P
	T = x
D:
	if y != 0 {
		goto F
	}
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = T
	if t != 0 {
		o = t
		goto m
	}
	goto d
r:
	Fn9438(m, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if i == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ao&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	G = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G == 0 {
		I = i
		goto t
	}
	goto c
y:
	J = Fn27955(m, b)
	a = m.M
	P = J
	x = J
	goto E
z:
	O = q
	u = 0
	goto C
A:
	ax = Fn11736(m, b+4104, k, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	L = az
	goto B
F:
	base.MemoryCopy(m, R+S+16, b, y)
	goto G
u:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(z+aH)+16)) = uint8(U)
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if c != 0 {
		goto H
	}
	Z = U
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 0
	f = Z
	goto f
H:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if uint32(aI) <= uint32(e) {
		goto J
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK != 1 {
		goto g
	}
	l = Fn9490(m, c, 1, e, 24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aM & -513
	A = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	Z = A
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 0
	f = c
	goto f
g:
	g = Fn9485(m, e&-8+24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(V) {
		goto K
	}
	W = V
L:
	X = W + 1
	if X != 0 {
		goto M
	}
N:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aO&64 != 0 {
		A = g
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP - 1
	A = g
	goto h
K:
	W = e
	goto L
M:
	Y = 16
	base.MemoryCopy(m, g+Y, c+Y, X)
	goto N
v:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9438(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto w
x:
	Fn27978(m, f)
	a = m.M
	d = r
	goto b
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, ai, p, e, aj, L, ak, al, am, an, u, v, ao, ap, N, aq int32
	var f, ar, O, as, at, au, av, w, aw, ax, ay, g, az, P, aA, aB int32
	var aC, aD, x, aE, aF, h, aG, Q, aH, aI, aJ, aK, y, aL, aM, i int32
	var aN, R, aO, aP, aQ, aR, z, aS, aT, aU, n, j, aV, aW, aX, S int32
	var aY, aZ, a0, a1, T, a2, a3, k, a4, U, a5, a6, a7, a8, q, o int32
	var A, r, a9, B, C, l, V, D, W, E, X, F, Y, Z, aa, G int32
	var ba, ab, H, ac, ad, s, bb, d, bc, bd, be, bf, bg, b, bh, ae int32
	var af, bi, t int32
	var c, ag, I, ah, bj, J float64
	K = 0
	ai = m.G0
	p = ai - 16
	m.G0 = p
	if l2 == K {
		goto o
	}
	N = -1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch aq - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
		t = N
	}
e:
	m.G0 = p + 16
	return t
f:
	t = 0
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bi + 1
	goto f
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aj) < 2 {
		goto v
	}
	L = Fn11278(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		u = L
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = an
h:
	v = Fn11300(m, u, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if v == 0 {
		goto w
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if ap != 0 {
		ae = v
		goto g
	}
	goto f
v:
	u = e
	goto h
a:
	return 0
w:
	t = -1
	goto e
b:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if bh == 0 {
		goto f
	}
	ae = b
	goto g
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(a4) < 2 {
		goto x
	}
	U = Fn11278(m, k)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a6&64 != 0 {
		q = U
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 - 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = a8
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if 57 < A {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if A <= 47 {
		goto y
	}
z:
	B = o + 16
	C = p + 12
	l = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = base.B2i32(V == 45)
	W = B + D
	E = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(E == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		d = l
		goto c
	}
	X = r - D
	if 10 < X {
		d = l
		goto c
	}
	if base.B2i32(X == 10)&base.B2i32(51 <= E) != 0 {
		d = l
		goto c
	}
	F = E - 48
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	if V == 45 {
		goto A
	}
	Y = 1
B:
	if r != Y {
		goto C
	}
	s = F
D:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bb == 45 {
		goto E
	}
	if s < 0 {
		d = l
		goto c
	}
F:
	d = 1
c:
	if d == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bd = Fn11302(m, q, bc, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b = bd
	goto b
t:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto G
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto H
	}
	n = base.I32_trunc_sat_f64_s(c)
	J = c
j:
	if base.F64_ne(J, base.F64_convert_i32_s(n)) != 0 {
		t = N
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aV) < 2 {
		goto I
	}
	S = Fn11278(m, j)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aZ&64 != 0 {
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 - 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = a1
K:
	a2 = Fn11302(m, T, n, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b = a2
	goto b
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aN) < 2 {
		goto L
	}
	R = Fn11278(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aP&64 != 0 {
		z = R
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ - 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aR
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = Fn11302(m, z, aS, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b = aT
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aG) < 2 {
		goto M
	}
	Q = Fn11278(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aI&64 != 0 {
		y = Q
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ - 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = aK
l:
	aL = Fn11302(m, y, 1, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b = aL
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(az) < 2 {
		goto N
	}
	P = Fn11278(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aB&64 != 0 {
		x = P
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aC - 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = aD
m:
	aE = Fn11302(m, x, 0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = aE
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ar) < 2 {
		goto O
	}
	O = Fn11278(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 != 0 {
		w = O
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = av
n:
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = Fn11285(m, w, aw, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = ax
	goto b
O:
	w = f
	goto n
N:
	x = g
	goto m
M:
	y = h
	goto l
L:
	z = i
	goto k
G:
	n = K
	J = c
	goto j
H:
	ag = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ag)), c)
	if base.F64_lt(I, float64(0)) != 0 {
		goto P
	}
	ah = I
Q:
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(ah)
	J = bj
	goto j
P:
	ah = base.F64_add(base.F64_ceil(I), ag)
	goto Q
I:
	aW = Fn11302(m, j, n, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b = aW
	goto b
J:
	T = S
	goto K
x:
	q = k
	goto i
d:
	bf = Fn11285(m, q, o, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	b = bf
	goto b
y:
	if A != 45 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if uint32((a9-58)&255) < 246 {
		goto d
	}
	goto z
A:
	Y = 2
	goto B
C:
	Z = D ^ -1 + r
	aa = F
	G = W + 1
R:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ab = (ba - 48) & 255
	if 9 < uint32(ab) {
		d = l
		goto c
	}
	H = aa*10 + ab
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	ac = 1
	ad = Z - ac
	if ad != 0 {
		Z = ad
		aa = H
		G = G + ac
		goto R
	}
	s = H
	goto D
E:
	if s-1 < 0 {
		d = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0 - s
	goto F
}
func Fn9409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, aa, ab, l, n, ac, C, o, D, g, h, ad, E, ae, af int32
	var F, p, G, q, i, ag, H, I, ah, ai, r, s, aj, J, t, K int32
	var j, k, ak, L, al, am, N, u, O, v, e, an, P, d, ao, ap int32
	var aq, ar, as, at, au, Q, f, R, S, av, c, T, U, V, w, x int32
	var W, aw, X, ax, Y, y, Z, z, ay, b int32
	_, _ = aa, ah
	if l0 == 0 {
		goto k
	}
	A = l0 + 204
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto l
	}
	l = B
m:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(ac|l)<<2)))
	if C == -1 {
		goto n
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == l2 {
		q = o
		goto f
	}
	g = o
	h = D
o:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad != l {
		goto b
	}
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != ae {
		goto b
	}
	af = Fn27942(m, h+16, l2+16, E)
	a = m.M
	if af == 0 {
		q = g
		goto f
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto p
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != l2 {
		g = p
		h = G
		goto o
	}
	q = p
f:
	i = q
g:
	if i != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(i)))
		return ag
	}
k:
	H = *(*int32)(unsafe.Add(a, _consts[63]))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto q
	}
	r = I
r:
	s = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(s+(aj|r)<<2)))
	if J == -1 {
		goto s
	}
	t = J + s
	K = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if K == l2 {
		v = t
		goto h
	}
	j = t
	k = K
t:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ak != r {
		goto c
	}
	if k == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if L != al {
		goto c
	}
	am = Fn27942(m, k+16, l2+16, L)
	a = m.M
	if am == 0 {
		v = j
		goto h
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto u
	}
	u = N + s
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O != l2 {
		j = u
		k = O
		goto t
	}
	v = u
h:
	e = v
i:
	if e == 0 {
		goto d
	}
	if l1 != 0 {
		goto v
	}
	P = 0
w:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ao&4 != 0 {
		goto x
	}
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au != 2 {
		b = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+320))
	if Q == 0 {
		goto d
	}
	if Q == P {
		b = d
		goto a
	}
d:
	f = 0
	if l1 == f {
		b = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R == 0 {
		b = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if av != c {
		b = f
		goto a
	}
	T = 16
	U = S + T
	V = l2 + T
	if U == V {
		goto z
	}
	if c == 0 {
		goto e
	}
	w = U
	x = V
	W = c
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[64]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[64]))))
	if X == Y {
		goto B
	}
	z = X - Y
j:
	if z != 0 {
		b = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = ay
a:
	return b
l:
	aa = Fn11765(m, l2)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = ab
	goto m
n:
	i = 0
	goto g
p:
	i = 0
	goto g
q:
	ah = Fn11765(m, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = ai
	goto r
s:
	e = 0
	goto i
u:
	e = 0
	goto i
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	P = an
	goto w
x:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if ap&16 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[66]))
	ar = *(*int32)(unsafe.Add(a, _consts[67]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = base.I32_div_s(e-as, int32(24))
	if uint32(at) < uint32(aq) {
		b = d
		goto a
	}
	goto y
z:
	z = 0
	goto j
e:
	z = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto j
B:
	y = 1
	Z = W - y
	if Z != 0 {
		w = w + y
		x = x + y
		W = Z
		goto A
	}
	goto e
	goto e
}
func Fn9625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bA, j, k, aB, G, bB, bC, aC, e, aD, n, H, I, J, bD, bE int32
	var aE, aF, bF, bG, K, L, f, bH, N, O, P, aG, aH, aI, Q, aJ int32
	var R, S, bI, bJ, bK, o, T, bL, bM, U, bN, bO, aK, aL, g, bP int32
	var aM, bQ, V, W, aN, aO, aP, w, aQ, x, aR, aS, bR, p, bS, bT int32
	var X, bU, bV, aT, aU, Y, bW, Z, aa, ab, aV, aW, aX, ac, aY, ad int32
	var ae, bX, bY, bZ, af, b0, b1, b2, q, ag, b3, b4, ah, b5, b6, aZ int32
	var a0, h, i, b7, a1, b8, ai, aj, a2, a3, a4, y, a5, z, a6, b9 int32
	var a7, ak, ca, r, cb, cc, al, cd, ce, a8, a9, am, cf, an, ao, ap int32
	var ba, bb, bc, aq, bd, ar, s, as, cg, ch, at, ci, cj, be, bf, A int32
	var au, ck, cl, cm, cn, t, co, cp, av, cq, cr, bg, bh, c, cs, bi int32
	var d, ct, u, cu, cv, aw, cw, cx, bj, v, B, cy, bk, cz, ax, ay int32
	var bl, bm, bn, C, bo, D, bp, cA, bq, cB, az, aA, br, bs, bt, E int32
	var bu, F, bv, cC, bw, cD, cE, bx, cF, l, by, bz, b, cG, cH int32
	_ = cD
	bA = m.G0
	j = bA - 16
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = k & -8
	G = aB + 24
	if 32769 <= uint32(G) {
		goto A
	}
	aC = j - (aB+39)&-16
	m.G0 = aC
	e = aC
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aD = 16
	n = e + aD
	H = l0 + aD
	if k != 0 {
		goto C
	}
D:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(n+k))) = uint8(bF)
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bG)
	K = *(*int32)(unsafe.Add(a, _consts[68]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+260))
	if L != e {
		goto E
	}
F:
	if l1 == 0 {
		goto G
	}
	if l6 == 0 {
		goto H
	}
I:
	if l2 == 0 {
		goto d
	}
	o = l2
J:
	T = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if bL == 8 {
		goto K
	}
	if T != 0 {
		aL = T
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if U != 0 {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aK != 0 {
		o = aK
		goto J
	}
d:
	aL = 0
L:
	g = aL
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = g
	if g != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l1
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l1
	aS = 1
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bR != 0 {
		b = aS
		goto a
	}
	if l2 == 0 {
		goto e
	}
	p = l2
R:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if bS == 8 {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if X != 0 {
		goto T
	}
U:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if aT != 0 {
		p = aT
		goto R
	}
e:
	aU = 0
V:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aU
	b = aS
a:
	if 32769 <= uint32(G) {
		goto W
	}
r:
	cH = *(*int32)(unsafe.Add(a, _consts[35]))
	m.G0 = j + 16
	return b & base.B2i32(cH == 0)
A:
	bB = Fn9485(m, G)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		e = bB
		goto B
	}
b:
	return 0
C:
	I = H
	J = n
X:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bE)
	aE = 1
	aF = I + aE
	if uint32(aF) < uint32(H+k) {
		I = aF
		J = J + aE
		goto X
	}
	goto D
s:
	Y = *(*int32)(unsafe.Add(a, uint32(K)+264))
	if Y != e {
		goto Y
	}
Z:
	if l1 == 0 {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 0 {
		goto ab
	}
	if l6 == 0 {
		goto ac
	}
ad:
	if l2 == 0 {
		goto f
	}
	q = l2
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if b3 == 8 {
		goto af
	}
	if ag != 0 {
		a0 = ag
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ah != 0 {
		goto ah
	}
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if aZ != 0 {
		q = aZ
		goto ae
	}
f:
	a0 = 0
ag:
	h = a0
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	if h == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == i {
		ak = i
		goto u
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if b7&1 != 0 {
		goto ak
	}
	a4 = h
al:
	y = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	a5 = base.B2i32(y == i)
	if y == i {
		z = a5
		goto g
	}
	if y != 0 {
		a4 = y
		goto al
	}
	z = a5
g:
	a6 = z
am:
	if a6 == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = b9
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ak
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ca != 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	r = l2
an:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if cb == 8 {
		goto ao
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if al != 0 {
		goto ap
	}
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if a8 != 0 {
		r = a8
		goto an
	}
i:
	a9 = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = a9
h:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bz)
	b = bz
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if f != bH {
		goto s
	}
	N = 0
	if f == N {
		R = N
		goto v
	}
	O = n
	P = L + 16
	aG = f
as:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aH == aI {
		goto at
	}
	R = aH - aI
v:
	if R != 0 {
		goto s
	}
	goto F
at:
	Q = 1
	aJ = aG - Q
	if aJ != 0 {
		O = O + Q
		P = P + Q
		aG = aJ
		goto as
	}
	R = N
	goto v
G:
	S = 0
	if l5 == S {
		b = S
		goto a
	}
	bI = Fn9494(m, 8776549)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = bI
	b = S
	goto a
H:
	Fn11863(m, 8192, 8909721, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	goto I
K:
	bM = *(*int32)(unsafe.Add(a, uint32(T)+16))
	g = bM
	goto O
M:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bN != 1 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bO != 0 {
		goto d
	}
	goto N
P:
	if g == l1 {
		goto q
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bP&1 != 0 {
		goto au
	}
	aP = g
av:
	w = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = base.B2i32(w == l1)
	if w == l1 {
		x = aQ
		goto j
	}
	if w != 0 {
		aP = w
		goto av
	}
	x = aQ
j:
	aR = x
aw:
	if aR != 0 {
		goto q
	}
	goto Q
au:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if aM == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+288))
	V = bQ
	W = aM - 1
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	aO = base.B2i32(aN == l1)
	if aN == l1 {
		x = aO
		goto j
	}
	if W != 0 {
		V = V + 4
		W = W - 1
		goto ay
	}
	x = aO
	goto j
ax:
	aR = 0
	goto aw
S:
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aU = bT
	goto V
T:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bU != 1 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bV != 0 {
		goto e
	}
	goto U
w:
	am = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if am != e {
		goto az
	}
aA:
	if l2 == 0 {
		goto k
	}
	s = l2
aB:
	as = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if cg == 8 {
		goto aC
	}
	if as != 0 {
		bf = as
		goto aD
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if at != 0 {
		goto aE
	}
aF:
	be = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if be != 0 {
		s = be
		goto aB
	}
k:
	bf = 0
aD:
	A = bf
aG:
	if A == 0 {
		goto aH
	}
	if l6 == 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cn != 0 {
		goto h
	}
	if l2 == 0 {
		goto l
	}
	t = l2
aK:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if co == 8 {
		goto aL
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if av != 0 {
		goto aM
	}
aN:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if bg != 0 {
		t = bg
		goto aK
	}
l:
	bh = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bh
	goto h
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if f != bW {
		goto w
	}
	Z = 0
	if f == Z {
		ad = Z
		goto x
	}
	aa = n
	ab = Y + 16
	aV = f
aP:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aW == aX {
		goto aQ
	}
	ad = aW - aX
x:
	if ad != 0 {
		goto w
	}
	goto Z
aQ:
	ac = 1
	aY = aV - ac
	if aY != 0 {
		aa = aa + ac
		ab = ab + ac
		aV = aY
		goto aP
	}
	ad = Z
	goto x
aa:
	ae = 0
	if l5 == ae {
		b = ae
		goto a
	}
	bX = Fn9494(m, 8776347)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = bX
	b = ae
	goto a
ab:
	af = 0
	if l5 == af {
		b = af
		goto a
	}
	b0 = Fn9494(m, 8462673)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b0
	b = af
	goto a
ac:
	Fn11863(m, 8192, 8909678, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	goto ad
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	h = b4
	goto aj
ah:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b5 != 1 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if b6 != 0 {
		goto f
	}
	goto ai
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = a7
	ak = a7
	goto u
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if a1 == 0 {
		goto aR
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ai = b8
	aj = a1 - 1
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a3 = base.B2i32(a2 == i)
	if a2 == i {
		z = a3
		goto g
	}
	if aj != 0 {
		ai = ai + 4
		aj = aj - 1
		goto aS
	}
	z = a3
	goto g
aR:
	a6 = 0
	goto am
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a9 = cc
	goto ar
ap:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cd != 1 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if ce != 0 {
		goto i
	}
	goto aq
y:
	c = Fn10037(m, l0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if c != 0 {
		goto aT
	}
	if l5 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	bw = 0
	cD = Fn11843(m, l5, bw, 8880494, j)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	b = bw
	goto a
az:
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if f != cf {
		goto y
	}
	an = 0
	if f == an {
		ar = an
		goto z
	}
	ao = n
	ap = am + 16
	ba = f
aV:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bb == bc {
		goto aW
	}
	ar = bb - bc
z:
	if ar != 0 {
		goto y
	}
	goto aA
aW:
	aq = 1
	bd = ba - aq
	if bd != 0 {
		ao = ao + aq
		ap = ap + aq
		ba = bd
		goto aV
	}
	ar = an
	goto z
aC:
	ch = *(*int32)(unsafe.Add(a, uint32(as)+16))
	A = ch
	goto aG
aE:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if ci != 1 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if cj != 0 {
		goto k
	}
	goto aF
aH:
	au = 0
	if l5 == au {
		b = au
		goto a
	}
	ck = Fn9494(m, 8776699)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ck
	b = au
	goto a
aI:
	Fn11863(m, 8192, 8909762, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	goto aJ
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bh = cp
	goto aO
aM:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cq != 1 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if cr != 0 {
		goto l
	}
	goto aN
c:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
	b = by
	goto a
m:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bx == 0 {
		l = c
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	l = cF
	goto c
aT:
	if l2 != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto m
aZ:
	d = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	if d == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ct != 0 {
		goto m
	}
	if l2 == 0 {
		goto n
	}
	u = l2
a0:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if cu == 8 {
		goto a1
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aw != 0 {
		goto a2
	}
a3:
	bj = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if bj != 0 {
		u = bj
		goto a0
	}
n:
	v = 0
a4:
	if v == 0 {
		l = c
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if d != B {
		goto a5
	}
a6:
	if d != c {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = v
	cC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	l = cC
	goto c
aX:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bi != 0 {
		goto aZ
	}
	goto aY
a1:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = cv
	goto a4
a2:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cw != 1 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cx != 0 {
		goto n
	}
	goto a3
a5:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cy&1 != 0 {
		goto a9
	}
	bn = B
ba:
	C = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = base.B2i32(C == d)
	if C == d {
		D = bo
		goto o
	}
	if C != 0 {
		bn = C
		goto ba
	}
	D = bo
o:
	bp = D
bb:
	if bp == 0 {
		l = c
		goto c
	}
	goto a6
a9:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if bk == 0 {
		goto bc
	}
	cz = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ax = cz
	ay = bk - 1
bd:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	bm = base.B2i32(bl == d)
	if bl == d {
		D = bm
		goto o
	}
	if ay != 0 {
		ax = ax + 4
		ay = ay - 1
		goto bd
	}
	D = bm
	goto o
bc:
	bp = 0
	goto bb
a7:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cA&1 != 0 {
		goto be
	}
	bt = d
bf:
	E = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = base.B2i32(E == c)
	if E == c {
		F = bu
		goto p
	}
	if E != 0 {
		bt = E
		goto bf
	}
	F = bu
p:
	bv = F
bg:
	if bv == 0 {
		l = c
		goto c
	}
	goto a8
be:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if bq == 0 {
		goto bh
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+288))
	az = cB
	aA = bq - 1
bi:
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	bs = base.B2i32(br == c)
	if br == c {
		F = bs
		goto p
	}
	if aA != 0 {
		az = az + 4
		aA = aA - 1
		goto bi
	}
	F = bs
	goto p
bh:
	bv = 0
	goto bg
aU:
	b = 0
	goto a
W:
	Fn9438(m, e)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	goto r
	goto r
}
func Fn9939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, f, an, ao, ap, b, aq, D, E, ar, as, o, p, at, F, q int32
	var G, k, l, au, H, av, aw, I, r, J, s, n, d, ax, ay, K int32
	var t, az, aA, aB, aC, e, u, v, aD, aE, L, aF, N, c, aG, aH int32
	var O, aI, aJ, P, Q, R, S, aK, g, h, w, T, U, V, x, aL int32
	var W, aM, aN, X, aO, Y, aP, aQ, y, Z, aa, ab, aR, aS, ac, aT int32
	var aU, aV, aW, aX, ad, z, aY, aZ, a0, a1, ae, i, j, A, af, ag int32
	var ah, B, a2, ai, a3, a4, a5, aj, a6, ak, a7, a8, C, al int32
	_ = ar
	am = m.G0
	f = am - 32
	m.G0 = f
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if an != 64 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ao != 6 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn11703(m, ap, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto i
	}
	o = E
j:
	p = *(*int32)(unsafe.Add(a, uint32(D)+16))
	at = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(p+(at|o)<<2)))
	if F == -1 {
		goto k
	}
	q = F + p
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G == b {
		s = q
		goto e
	}
	k = q
	l = G
l:
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if au != o {
		goto d
	}
	if l == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != av {
		goto d
	}
	aw = Fn27942(m, l+16, b+16, H)
	a = m.M
	if aw == 0 {
		s = k
		goto e
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if I == -1 {
		goto m
	}
	r = I + p
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J != b {
		k = r
		l = J
		goto l
	}
	s = r
e:
	n = s
f:
	if n == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax != 1 {
		goto n
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aB&8 != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[71]))
	e = aC
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = u + 1
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(u) < uint32(v) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = v << 2
	aE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	L = Fn9486(m, aE, v*112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = L
	N = L
p:
	c = N + u*28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 61
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	aG = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	O = l1 + aH + 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI != 1 {
		goto q
	}
	R = O
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R << 4
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(S)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+116))
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = h + S
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(w) <= uint32(h) {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+124))
	X = aN
t:
	aO = *(*int32)(unsafe.Add(a, _consts[75]))
	Y = m.T0[aO].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	y = X + h<<4
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if aQ&64|aK&64 != 0 {
		goto u
	}
	Z = 262
v:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aa = *(*int32)(unsafe.Add(a, _consts[71]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = ab + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
w:
	m.G0 = f + 32
	return
b:
	aU = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(aU) < uint32(f) {
		goto x
	}
	Fn9876(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aR&64 != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = aS - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
i:
	ar = Fn11765(m, b)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = as
	goto j
k:
	n = 0
	goto f
m:
	n = 0
	goto f
n:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if ay&2 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	if K&512 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	if K&8192 == 0 {
		e = t
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if az == aA {
		e = t
		goto g
	}
	goto c
o:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+68))
	N = aD
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) < uint32(l1) {
		goto y
	}
	Q = l1
z:
	R = aJ + O - Q
	goto r
y:
	Q = P
	goto z
s:
	T = w
	U = w << 4
A:
	V = U + 256
	x = T + 16
	if uint32(x) <= uint32(h) {
		T = x
		U = V
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = x
	aL = *(*int32)(unsafe.Add(a, uint32(g)+124))
	W = Fn9486(m, aL, V)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = W
	X = W
	goto t
u:
	Z = 6
	goto v
h:
	a6 = *(*int32)(unsafe.Add(a, _consts[75]))
	ak = m.T0[a6].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	C = aj + j<<4
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	if a8&64 != 0 {
		goto B
	}
	al = ae
C:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	goto w
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+124))
	aj = a5
	goto h
x:
	aV = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9904(m, f+8, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9905(m, aV, f+8, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ad = 0
	z = Fn9860(m, ad, 118, ad, f+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+25)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if a0&64 == 0 {
		goto E
	}
	ae = 6
F:
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+116))
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = j + 1
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(j) < uint32(A) {
		goto D
	}
	af = A
	ag = A << 4
G:
	ah = ag + 256
	B = af + 16
	if uint32(B) <= uint32(j) {
		af = B
		ag = ah
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = B
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+124))
	ai = Fn9486(m, a2, ah)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = ai
	aj = ai
	goto h
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1 + 1
	ae = 262
	goto F
B:
	al = 6
	goto C
}
func Fn9940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, o, ac, ad, C, ae, D, b, p, af, ag, ah, ai, E, d int32
	var e, q, F, G, H, r, aj, I, ak, al, am, J, K, an, ao, j int32
	var ap, aq, ar, s, t, L, f, g, u, N, O, P, v, as, Q, at int32
	var au, av, R, S, aw, ax, k, ay, az, aA, w, x, T, U, h, i int32
	var y, V, W, X, z, aB, Y, aC, aD, aE, Z, aa, aF, aG, l, aH int32
	var aI, aJ, A, B, ab int32
	var aK, aL, aM int64
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	n = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n + 1
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(n) < uint32(o) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = o << 2
	ad = *(*int32)(unsafe.Add(a, uint32(c)+68))
	C = Fn9486(m, ad, o*112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = C
	D = C
j:
	b = D + n*28
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(p)
	af = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if l1 == p {
		goto k
	}
	ai = 55
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ai)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(E)
	if E == 1 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(L)
	if L == 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	T = au
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(U)
	if U == 1 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = aD
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	return b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = ac
	goto j
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	ag = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	ah = 54
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ah)
	goto b
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if an != 6 {
		s = K
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[75]))
	j = m.T0[ao].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aq&64 == 0 {
		s = j
		goto d
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ar)
	s = j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	t = J + e<<4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto b
q:
	am = *(*int32)(unsafe.Add(a, uint32(d)+124))
	J = am
	goto c
l:
	d = *(*int32)(unsafe.Add(a, _consts[71]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(e) < uint32(q) {
		goto q
	}
	F = q
	G = q << 4
r:
	H = G + 256
	r = F + 16
	if uint32(r) <= uint32(e) {
		F = r
		G = H
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = r
	aj = *(*int32)(unsafe.Add(a, uint32(d)+124))
	I = Fn9486(m, aj, H)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = I
	J = I
	goto c
e:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aw != 6 {
		w = S
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[75]))
	k = m.T0[ax].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = k
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if az&64 == 0 {
		w = k
		goto f
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(aA)
	w = k
f:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	x = R + g<<4
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	T = g
	goto n
s:
	av = *(*int32)(unsafe.Add(a, uint32(f)+124))
	R = av
	goto e
m:
	f = *(*int32)(unsafe.Add(a, _consts[71]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = g + 1
	u = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(g) < uint32(u) {
		goto s
	}
	N = u
	O = u << 4
t:
	P = O + 256
	v = N + 16
	if uint32(v) <= uint32(g) {
		N = v
		O = P
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = v
	as = *(*int32)(unsafe.Add(a, uint32(f)+124))
	Q = Fn9486(m, as, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = Q
	R = Q
	goto e
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aF != 6 {
		A = aa
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, _consts[75]))
	l = m.T0[aG].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aI&64 == 0 {
		A = l
		goto h
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aJ)
	A = l
h:
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	B = Z + i<<4
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	ab = i
	goto p
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+124))
	Z = aE
	goto g
o:
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = i + 1
	y = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(i) < uint32(y) {
		goto u
	}
	V = y
	W = y << 4
v:
	X = W + 256
	z = V + 16
	if uint32(z) <= uint32(i) {
		V = z
		W = X
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = z
	aB = *(*int32)(unsafe.Add(a, uint32(h)+124))
	Y = Fn9486(m, aB, X)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = Y
	Z = Y
	goto g
}
func Fn10303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, f, S, k, o, z, A, B, b, p, T, U, V, g, W, C int32
	var D, X, E, F, r, Y, Z, aa, s, ab, ac, G, ad, H, ae, af int32
	var ag, ah, ai, h, aj, ak, al, am, an, I, ao, ap, c, i, aq, J int32
	var ar, as, at, au, t, av, d, aw, K, L, ax, ay, l, az, aA, u int32
	var aB, aC, aD, aE, aF, N, aG, v, aH, e, aI, aJ, q, w, aK, O int32
	var aL, n, aM, x, aN, aO, y, P, aP, j, aQ, Q, aR, aS, aT, aU int32
	var aV, aW int32
	R = m.G0
	f = R - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if o == 7 {
		goto k
	}
	if o == 10 {
		goto l
	}
	b = k
	p = o
m:
	if p != 8 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if X == C {
		goto o
	}
	E = 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + F
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch Y {
	case 0:
		goto q
	default:
		s = r
	case 10:
		goto r
	}
f:
	Fn10285(m, g, D+E, s, l1, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ac - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	Fn11591(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aW + 56
d:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aq) < 2 {
		goto s
	}
	J = Fn11278(m, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if as&64 != 0 {
		t = J
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at - 1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	t = au
g:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10287(m, t, av, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = l0 + K
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ax == 0 {
		goto t
	}
	l = L
u:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if az == 0 {
		e = d
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA == 10 {
		goto v
	}
	v = d
w:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	e = v
h:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aI == 10 {
		goto x
	}
	q = l
y:
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if O&65280 == 0 {
		n = e
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	n = e
i:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + aO
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if P&65280 == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q == 0 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aS&-1008 != 0 {
		goto b
	}
	Fn11207(m, j)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
k:
	c = k
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = z + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if B == 7 {
		c = A
		goto c
	}
	b = A
	p = B
	goto m
A:
	if uint32(p) <= 2 {
		goto B
	}
	Fn10286(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
n:
	if p != 6 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, T, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return 0
o:
	E = 16
	goto p
r:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aa + 8
	goto f
q:
	Fn10097(m, F, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 25636024
	goto f
B:
	if o != 10 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ae == 0 {
		goto e
	}
	af = Fn10094(m, H)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah&6 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto b
e:
	h = Fn11253(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ak != 2 {
		c = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	I = an - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		c = b
		goto c
	}
	Fn11314(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
s:
	t = i
	goto g
t:
	Fn10097(m, K, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = 25636024
	goto u
v:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aB != 0 {
		goto C
	}
	N = u + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if aG == 0 {
		e = N
		goto h
	}
	v = N
	goto w
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = Fn10099(m, d, l, 8, int32(uint32(aD)>>31), f+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
	goto i
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	q = aJ + 8
	goto y
z:
	Fn11795(m, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, d, U, v, V, W, X, w, Y, x, y, z, A, Z, aa, ab int32
	var k, ac, B, ad, C, ae, af, ag, ah, ai, b, D, f, aj, E, ak int32
	var l, al, am, an, ao, ap, n, aq, ar, as, o, at, F, au, G, av int32
	var aw, ax, ay, az, H, aA, j, aB, aC, p, aD, aE, h, aF, aG, aH int32
	var aI, c, aJ, aK, aL, aM, i, aN, aO, I, aP, q, J, aQ, aR, g int32
	var aS, r, aT, aU, s, K, aV, e, aW, L, aX, N, aY, O, aZ, P int32
	var Q, a0, a1, a2, t, a3, R, a4, S, a5, a6, a7, u int32
	var a8 int64
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = U & -2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if V != 1 {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch W {
	case 0:
		goto p
	case 1:
		goto i
	default:
	}
e:
	z = d + 12
	A = Fn10095(m, z, v, 1, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A != 0 {
		b = A
		D = z
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aa&6 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ac == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ad - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag&6 != 0 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = ai
k:
	m.G0 = d + 16
	return u
j:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if aj&28 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	if E == 0 {
		goto s
	}
	l = E
t:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if l == al {
		goto u
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if am&8 == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ap = Fn11543(m, ao, l)
	a = m.M
	n = ap
m:
	if n != 0 {
		goto l
	}
	Fn10064(m, f, 8405026)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ar&6 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if at == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	G = au - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax&6 != 0 {
		goto w
	}
x:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = az
	goto k
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = Y + v
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == 0 {
		goto e
	}
	b = y
	D = x + 8
	goto j
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 1
	if uint32(w) < uint32(X&15-w) {
		goto e
	}
	goto i
a:
	return 0
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 0
	goto r
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA == 8 {
		goto y
	}
	p = l0 + H
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aD != 12 {
		h = p
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	h = aE
n:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aF&1 == 0 {
		c = h
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aG == 10 {
		c = h
		goto b
	}
	aH = Fn10377(m, b, h, d+8, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		g = b
		goto c
	}
	g = 25636024
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aU
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if K&65280 == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
o:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aW - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N == 26 {
		goto A
	}
	P = e
	Q = N
B:
	if Q&-1008 != 0 {
		goto d
	}
	Fn11207(m, P)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
d:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if a1&6 == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a3 == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = a7 + 56
	goto k
s:
	ak = Fn10026(m)
	a = m.M
	l = ak
	goto t
u:
	n = 1
	goto m
v:
	n = 0
	goto m
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ay)+8)) = 0
	goto x
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aJ&33554431 != 0 {
		goto C
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aM != 10 {
		goto D
	}
	if c == b {
		g = b
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	q = I
	J = aP + 1
E:
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aQ != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = b
	goto c
y:
	j = l0 + H
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aB != 0 {
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aC == 4 {
		h = j
		goto n
	}
	c = j
	goto b
C:
	aK = Fn10408(m, f, b, c, d+8, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = aK
	goto c
D:
	i = Fn9460(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	a8 = *(*int64)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	q = i
	J = 2
	goto E
F:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	goto G
z:
	Fn11795(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
A:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aY&2 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	Q = aZ
	goto B
}
func Fn10452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, p, q, K, L, c, b, i, N, O, P, Q, r, R, S, T int32
	var f, U, V, W, X, h, Y, s, t, u, Z, d, j, k, aa, v int32
	var ab, ac, g, ad, ae, af, w, ag, ah, ai, aj, ak, l, e, al, x int32
	var am, an, ao, ap, n, aq, ar, as, at, y, au, av, aw, ax, ay, az int32
	var o, aA, aB, aC, aD, z, aE, aF, A, aG, aH, aI, aJ, B, aK, aL int32
	var C, aM, D, aN, E, aO, aP, F, aQ, aR int32
	var aS, aT, G, H, I float64
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 0 {
		goto h
	}
	c = q
i:
	b = l0 + J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch i - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 10 {
		goto m
	}
	d = c
	j = t
n:
	if j&255 == i {
		goto o
	}
	if i == 7 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, _consts[79]))
	aw = Fn11597(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ay - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto q
	case 6:
		goto r
	}
e:
	A = Fn11253(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = A
	aI = *(*int32)(unsafe.Add(a, _consts[68]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	B = Fn11284(m, A, aJ, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aL == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aR + 28
h:
	Fn10097(m, p, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = 25636024
		goto i
	}
a:
	return 0
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T == 6 {
		goto s
	}
	W = Fn11646(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = W
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Y&64 != 0 {
		goto t
	}
	s = 262
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	goto b
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R == 5 {
		goto v
	}
	aT = Fn11645(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	G = aT
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = G
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N == 4 {
		goto x
	}
	P = Fn11633(m, c, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	goto b
x:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = O
	goto y
v:
	aS = *(*float64)(unsafe.Add(a, uint32(c)))
	G = aS
	goto w
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if U&64 != 0 {
		h = f
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	h = f
	goto f
t:
	s = 6
	goto u
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	d = u + 8
	j = Z
	goto n
o:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if v&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	goto b
c:
	D = Fn11253(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = Fn11299(m, D, 0, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if aP == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
	goto b
p:
	switch j&255 - 1 {
	case 0:
		goto z
	default:
		goto c
	case 4:
		goto A
	case 7:
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[80]))
	if ad == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if af != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if ag != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if ah != 2075 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai&-1073741824 == 1073741824 {
		goto d
	}
	aj = Fn11535(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
	goto b
A:
	H = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(H, H) != 0 {
		goto c
	}
	Fn11636(m, 7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
d:
	l = 1
	e = Fn11588(m, d, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(x)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != 0 {
		n = l
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ao != 23221520 {
		n = l
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	n = int32(uint32(ap&32) >> 5)
g:
	aq = Fn11343(m, e, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if as&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	y = at - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	Fn11314(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
q:
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(I, I) != 0 {
		goto e
	}
	Fn11636(m, 8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
r:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Fn11342(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aB&64 != 0 {
		goto B
	}
	z = o
C:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = z
	goto b
B:
	aC = Fn11278(m, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = aC
	goto C
}
func Fn10723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, c, aP, b, A, X, Y, Z, aa, f, l, ab, aQ, g, B, r int32
	var aR, C, D, n, ac, E, ad, F, ae, G, af, ag, ah, H, aS, ai int32
	var I, aj, ak, s, aT, i, aU, aV, aW, aX, aY, J, K, aZ, p, a0 int32
	var a1, a2, al, am, a3, an, ao, a4, a5, a6, ap, d, a7, j, a8, a9 int32
	var ba, t, bb, aq, ar, bc, bd, k, be, as, at, au, bf, L, av, bg int32
	var u, bh, bi, q, aw, bj, bk, N, O, bl, ax, bm, bn, ay, bo, e int32
	var az, bp, bq, P, Q, br, aA, R, aB, v, w, bs, aC, bt, bu, aD int32
	var S, aE, T, x, bv, o, bw, bx, by, aF, bz, aG, bA, aH, aI, y int32
	var bB, bC, aJ, U, bD, V, bE, h, aK, aL, aM, bF, W, aN, bG, z int32
	var bH int32
	var bI, bJ, bK int64
	_ = bp
	aO = m.G0
	c = aO - 32
	m.G0 = c
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b = l4 + aP
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A != 7 {
		goto q
	}
	aa = l0
r:
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = l1
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ab != 4 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bw&4 != 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+(bA|o)<<2)))
	if aH != -1 {
		goto v
	}
w:
	U = 0
x:
	if U != 0 {
		h = U
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = bD
j:
	Fn10080(m, V)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	h = 25636024
f:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aK&65280 == 0 {
		z = h
		goto k
	}
	if aK&255 == 10 {
		goto y
	}
	W = h
z:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	bG = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bG + 1
	z = W
k:
	bK = *(*int64)(unsafe.Add(a, uint32(z)))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
g:
	m.G0 = c + 32
	return
l:
	h = 25636024
	goto f
d:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if az == 0 {
		goto A
	}
	P = az
B:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q+(br|P)<<2)))
	if aA == -1 {
		goto C
	}
	R = aA + Q
	aB = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aB == e {
		T = R
		goto m
	}
	v = R
	w = aB
D:
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bs != P {
		goto h
	}
	if w == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aC != bt {
		goto h
	}
	bu = Fn27942(m, w+16, e+16, aC)
	a = m.M
	if bu == 0 {
		T = v
		goto m
	}
h:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aD == -1 {
		goto E
	}
	S = aD + Q
	aE = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aE != e {
		v = S
		w = aE
		goto D
	}
	T = S
m:
	x = T
n:
	if x != 0 {
		h = x
		goto f
	}
	Fn10082(m, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	goto l
o:
	if K != 8 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a8 + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a9 == 0 {
		goto G
	}
	t = l1
H:
	if l2 == 1 {
		goto I
	}
	ar = t
J:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+28))
	k = m.T0[bd].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, ar, 0, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if k != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
e:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = bn - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto g
	}
	Fn11591(m, j)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto g
q:
	if A != 10 {
		J = l0
		K = A
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = X + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if Z != 7 {
		J = Y
		K = Z
		goto o
	}
	aa = Y
	goto r
L:
	aV = Fn10089(m, f, l, c+16, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	switch aV - 4 {
	case 0:
		goto M
	default:
		goto l
	case 2:
		goto N
	}
O:
	goto L
P:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	l = aU + 8
	goto s
Q:
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < B {
		e = g
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B <= 47 {
		goto R
	}
S:
	C = g + 16
	D = c + 28
	n = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = base.B2i32(ac == 45)
	ad = C + E
	F = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(F == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = n
		goto c
	}
	ae = r - E
	if 10 < ae {
		i = n
		goto c
	}
	if base.B2i32(ae == 10)&base.B2i32(51 <= F) != 0 {
		i = n
		goto c
	}
	G = F - 48
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	if ac == 45 {
		goto T
	}
	af = 1
U:
	if r != af {
		goto V
	}
	s = G
W:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aT == 45 {
		goto X
	}
	if s < 0 {
		i = n
		goto c
	}
Y:
	i = 1
c:
	if i != 0 {
		goto i
	}
	e = g
	goto d
t:
	switch ab - 6 {
	case 0:
		goto Q
	default:
		goto O
	case 4:
		goto P
	}
R:
	if B != 45 {
		e = g
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((aR-58)&255) < 246 {
		e = g
		goto d
	}
	goto S
T:
	af = 2
	goto U
V:
	ag = E ^ -1 + r
	ah = G
	H = ad + 1
Z:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ai = (aS - 48) & 255
	if 9 < uint32(ai) {
		i = n
		goto c
	}
	I = ah*10 + ai
	*(*int32)(unsafe.Add(a, uint32(D))) = I
	aj = 1
	ak = ag - aj
	if ak != 0 {
		ag = ak
		ah = I
		H = H + aj
		goto Z
	}
	s = I
	goto W
X:
	if s-1 < 0 {
		i = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0 - s
	goto Y
M:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY
	goto i
N:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = aX
	goto d
b:
	return
F:
	if K == 0 {
		goto aa
	}
	p = J
ab:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a0 == 0 {
		goto ac
	}
ad:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if 2 <= uint32(a2) {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto g
aa:
	Fn10091(m, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	p = 25636024
	goto ab
ac:
	Fn10093(m, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto ad
ae:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if al == 10 {
		goto ag
	}
	an = p
	ao = al
ah:
	switch ao&255 - 2 {
	case 0, 1, 16:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8, 9, 13, 15:
		goto ap
	case 10:
		goto aq
	case 11:
		goto ar
	case 12:
		goto as
	case 14:
		goto at
	case 17:
		goto au
	default:
		ap = 8710061
	}
av:
	d = ap
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn11863(m, 2, 8413737, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto af
ai:
	ap = 8704188
	goto av
ap:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	d = 8493834
	goto a
at:
	d = 8894789
	goto a
as:
	d = 8890053
	goto a
am:
	d = 8414624
	goto a
ar:
	d = 8837936
	goto a
aq:
	d = 8838188
	goto a
ao:
	d = 8868385
	goto a
al:
	d = 8757634
	goto a
ak:
	d = 8493975
	goto a
aj:
	d = 8459706
	goto a
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	d = a6 + 16
	goto a
ag:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	an = am + 8
	ao = a3
	goto ah
G:
	Fn10093(m, l4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	t = 25636024
	goto H
I:
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bb == 1 {
		goto aw
	}
	aq = 0
ax:
	ar = t + aq
	goto J
aw:
	aq = 16
	goto ax
K:
	if k != b {
		goto ay
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bi != 10 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if aw == 1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aw - 1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if ax&65280 == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bm + 1
	goto e
ay:
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if as&65280 == 0 {
		u = k
		goto p
	}
	if as&255 == 10 {
		goto aA
	}
	L = k
aB:
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bg + 1
	u = L
p:
	bI = *(*int64)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	goto e
aA:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = at + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at)+17)))
	if bf == 0 {
		u = au
		goto p
	}
	L = au
	goto aB
az:
	bJ = *(*int64)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	Fn9481(m, q)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto e
A:
	bp = Fn11765(m, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = bq
	goto B
C:
	x = 0
	goto n
E:
	x = 0
	goto n
u:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(bx) <= uint32(o) {
		V = o
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = by + o<<4
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if bz == 0 {
		V = o
		goto j
	}
	h = aF
	goto f
v:
	aI = aH
aC:
	y = aI + aG
	bB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bB != o {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bC == 0 {
		U = y
		goto x
	}
aD:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aJ != -1 {
		aI = aJ
		goto aC
	}
	goto w
y:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = aL + 8
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+17)))
	if bF == 0 {
		z = aM
		goto k
	}
	W = aM
	goto z
}
func Fn10795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, l, aO, j, aP, o, aQ, b, U, n, V, aR, aS, aT, W, aU int32
	var X, aV, Y, Z, p, aW, aX, aa, w, x, c, y, q, aY, z, A int32
	var k, ab, B, ac, C, ad, D, ae, af, ag, E, aZ, ah, F, ai, aj int32
	var r, a0, h, s, ak, a1, a2, a3, al, a4, am, a5, an, ao, t, a6 int32
	var a7, ap, G, H, a8, a9, ba, aq, bb, bc, I, J, bd, ar, K, as int32
	var u, v, be, at, bf, bg, au, L, av, N, O, g, aw, bh, P, ax int32
	var bi, bj, d, ay, bk, bl, az, aA, Q, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, f, bw, bx, by, bz, bA, bB, e, bC, R, bD, aB, bE int32
	var aC, bF, bG, bH, S, bI, aD, bJ, aE, bK, bL, bM, bN, aF, bO, aG int32
	var bP, bQ, aH, aI, bR, bS, bT, aJ, aK, bU, aL, bV, bW, i int32
	var T, bX, aM float64
	_, _, _ = bb, bP, bS
	aN = m.G0
	l = aN - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aQ == 7 {
		goto u
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bx&1 == 0 {
		goto v
	}
	bA = Fn10791(m, o, j, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = bA
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if bD == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bE - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn11795(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
l:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = l0 + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bI == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11795(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
m:
	bM = *(*int32)(unsafe.Add(a, _consts[35]))
	if bM != 0 {
		goto w
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aF != 18 {
		goto x
	}
	if e != 0 {
		goto y
	}
	bP = 25491588
	bQ = *(*int32)(unsafe.Add(a, _consts[81]))
	aH = bQ - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aH == 0 {
		goto z
	}
A:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if bR == 1 {
		aL = aI
		goto n
	}
	i = aI
d:
	m.G0 = l + 16
	return i
u:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if U != 6 {
		goto B
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < y {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y <= 47 {
		goto C
	}
D:
	z = c + 16
	A = l + 12
	k = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = base.B2i32(ab == 45)
	ac = z + B
	C = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(C == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		h = k
		goto e
	}
	ad = q - B
	if 10 < ad {
		h = k
		goto e
	}
	if base.B2i32(ad == 10)&base.B2i32(51 <= C) != 0 {
		h = k
		goto e
	}
	D = C - 48
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	if ab == 45 {
		goto E
	}
	ae = 1
F:
	if q != ae {
		goto G
	}
	r = D
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a0 == 45 {
		goto I
	}
	if r < 0 {
		h = k
		goto e
	}
J:
	h = 1
e:
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ak = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a1&4 != 0 {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+(a5|s)<<2)))
	if an == -1 {
		G = ak
		goto h
	}
	ao = an
L:
	t = ao + am
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if a6 != s {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a7 != 0 {
		goto o
	}
	H = t
p:
	g = H
i:
	aw = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bh&aw == 0 {
		goto M
	}
	if g == 0 {
		e = aw
		goto b
	}
	d = g
N:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ay != 10 {
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	d = bw + 8
	goto N
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq == 0 {
		goto P
	}
	I = aq
Q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(J+(bd|I)<<2)))
	if ar == -1 {
		goto R
	}
	K = ar + J
	as = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if as == c {
		N = K
		goto q
	}
	u = K
	v = as
S:
	be = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if be != I {
		goto j
	}
	if v == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at != bf {
		goto j
	}
	bg = Fn27942(m, v+16, c+16, at)
	a = m.M
	if bg == 0 {
		N = u
		goto q
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if au == -1 {
		goto T
	}
	L = au + J
	av = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if av != c {
		u = L
		v = av
		goto S
	}
	N = L
q:
	O = N
r:
	g = O
	goto i
U:
	a8 = Fn10789(m, b, j, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[35]))
	if ba == 0 {
		g = a8
		goto i
	}
	e = 0
	goto b
B:
	if U != 4 {
		goto U
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	V = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aR&4 != 0 {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(aV|n)<<2)))
	if Y == -1 {
		w = V
		goto k
	}
	Z = Y
W:
	p = Z + X
	aW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aW != n {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aX != 0 {
		goto s
	}
	x = p
t:
	g = x
	goto i
k:
	x = w
	goto t
V:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(n) < uint32(aS) {
		goto X
	}
Y:
	x = 0
	goto t
X:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = aT + n<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aU != 0 {
		w = W
		goto k
	}
	goto Y
Z:
	w = V
	goto k
s:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aa != -1 {
		Z = aa
		goto W
	}
	goto Z
C:
	if y != 45 {
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((aY-58)&255) < 246 {
		goto f
	}
	goto D
E:
	ae = 2
	goto F
G:
	af = B ^ -1 + q
	ag = D
	E = ac + 1
aa:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ah = (aZ - 48) & 255
	if 9 < uint32(ah) {
		h = k
		goto e
	}
	F = ag*10 + ah
	*(*int32)(unsafe.Add(a, uint32(A))) = F
	ai = 1
	aj = af - ai
	if aj != 0 {
		af = aj
		ag = F
		E = E + ai
		goto aa
	}
	r = F
	goto H
I:
	if r-1 < 0 {
		h = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0 - r
	goto J
h:
	H = G
	goto p
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) < uint32(a2) {
		goto ab
	}
ac:
	H = 0
	goto p
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = a3 + s<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if a4 != 0 {
		G = al
		goto h
	}
	goto ac
ad:
	G = ak
	goto h
o:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ap != -1 {
		ao = ap
		goto L
	}
	goto ad
a:
	return 0
P:
	bb = Fn11765(m, c)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = bc
	goto Q
R:
	O = 0
	goto r
T:
	O = 0
	goto r
M:
	P = 0
	if g == P {
		e = P
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(ax) < 2 {
		e = P
		goto b
	}
	if ax != 10 {
		e = 1
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	e = base.B2i32(bj != 1)
	goto b
O:
	switch ay - 3 {
	case 0:
		goto g
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	default:
	}
ak:
	f = 0
c:
	e = f ^ 1
	goto b
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	f = base.B2i32(bv != 0)
	goto c
ai:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if br == 3283 {
		goto al
	}
	bs = Fn11660(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = bs
	goto c
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	f = base.B2i32(bo != 0)
	goto c
g:
	f = 1
	goto c
ag:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if 1 < uint32(aA) {
		goto g
	}
	Q = 0
	if aA == Q {
		f = Q
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if bm == 48 {
		f = Q
		goto c
	}
	goto g
af:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(T, T) != 0 {
		goto am
	}
	aM = T
an:
	if base.F64_ne(aM, float64(0)) != 0 {
		goto g
	}
	goto ak
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	f = base.B2i32(bk != 0)
	goto c
am:
	Fn11636(m, 18)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(d)))
	aM = bX
	goto an
al:
	f = 1
	goto c
v:
	by = Fn10790(m, o, j, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e = by
	goto b
w:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = bN
	goto d
n:
	bV = Fn10119(m, l0, aL)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	i = bV
	goto d
ao:
	if e == 0 {
		goto ap
	}
	bS = 25491588
	bT = *(*int32)(unsafe.Add(a, _consts[81]))
	aJ = bT - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aJ == 0 {
		goto aq
	}
ar:
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if bU != 1 {
		i = aK
		goto d
	}
	aL = aK
	goto n
x:
	if aF == 34 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto as
	}
	aG = 2
at:
	*(*int32)(unsafe.Add(a, uint32(l0+bO)+8)) = aG
	i = l1 + 28
	goto d
as:
	aG = 3
	goto at
y:
	i = l1 + 56
	goto d
z:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto A
ap:
	i = l1 + 56
	goto d
aq:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ar
}
func Fn11302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, U, p, q, V, r, W, X, Y, e, Z, aa, ab, ac, ad, b int32
	var ae, af, ag, ah, ai, aj, ak, j, al, am, s, an, ao, ap, c, aq int32
	var ar, as, at, t, u, v, k, w, au, x, av, y, z, h, aw, ax int32
	var A, ay, az, aA, B, C, D, f, aB, E, aC, aD, aE, F, G, aF int32
	var aG, aH, aI, H, I, J, K, L, l, N, O, P, Q, R, aJ, aK int32
	var aL, aM, i, S, aN, aO, aP, aQ, n, g, o, aR int32
	var d int64
	_, _, _, _ = X, aa, ac, az
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p&4 != 0 {
		goto j
	}
	if p&8 != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+(av|l1)<<2)))
	if y != -1 {
		goto l
	}
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ay) < uint32(au) {
		goto b
	}
	az = Fn11287(m, l0, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = B * 24
	f = C + D
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = (aB | l1) << 2
	aC = *(*int32)(unsafe.Add(a, uint32(C+E)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+E))) = D
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aE <= l1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	n = aG
	g = f
	o = aH
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	aR = m.G0
	m.G0 = aR + 32
	return g
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S != 0 {
		goto p
	}
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	n = aO
	g = i
	o = aP
	goto d
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = l1 << 4
	J = H + I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(K) < uint32(l1) {
		goto q
	}
r:
	Q = 1
	R = l1 + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aJ + Q
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	n = aK
	g = J
	o = aL
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(q) {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Z) <= uint32(int32(uint32(e)>>1)) {
		goto g
	}
	aa = Fn11259(m, l0, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = V + l1<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if W != 0 {
		i = r
		goto e
	}
	X = Fn11266(m, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return 0
g:
	if uint32(e) <= uint32(q) {
		goto t
	}
u:
	ac = Fn11266(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto u
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&128 != 0 {
		goto w
	}
	if b == 8 {
		goto x
	}
	as = Fn9485(m, b<<5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
y:
	u = 0
	v = u - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	k = b << 3
	w = t + k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if k == u {
		goto b
	}
	base.MemoryFill(m, w+v<<2, int32(255), k)
	goto b
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ae&128 != 0 {
		goto z
	}
	if b == 8 {
		goto A
	}
	aj = Fn9485(m, b<<4|8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = aj
h:
	al = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = j - am<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(s-8))) = -1
	goto c
z:
	af = Fn9436(m, b<<4|8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = af
	goto h
A:
	ah = Fn9469(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = ah
	goto h
w:
	ao = Fn9436(m, b<<5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = ao
	goto y
x:
	c = Fn9472(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	ar = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ar)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
	goto b
l:
	z = y
B:
	h = z + x
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l1 == aw {
		goto C
	}
D:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A != -1 {
		z = A
		goto B
	}
	goto m
C:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ax == 0 {
		i = h
		goto e
	}
	goto D
n:
	F = l1 + 1
	if F < l1 {
		goto E
	}
	G = F
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	goto o
E:
	G = 2147483647
	goto F
q:
	L = K << 4
	l = H + L + 8
	N = I - L
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	O = 16
	P = N - O
	if P != 0 {
		l = l + O
		N = P
		goto G
	}
	goto r
p:
	m.T0[S].(func(*base.Module, int32))(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn11757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, al, e, L, am, N, O, an, ao, D, ap, aq, ar, as, P, at int32
	var Q, f, au, av, aw, ax, R, l, b, n, ay, az, S, T, U, aA int32
	var o, aB, V, E, W, aC, aD, p, aE, X, aF, F, g, q, G, aG int32
	var r, aH, aI, aJ, aK, aL, s, Y, t, aM, aN, aO, aP, aQ, j, H int32
	var Z, aa, ab, aR, u, c, d, I, aS, v, aT, aU, aV, aW, aX, w int32
	var ac, x, aY, aZ, a0, a1, a2, h, y, ad, ae, af, a3, ag, z, ah int32
	var ai, a4, a5, k, A, a6, J, a7, aj, a8, B, a9, ba, ak, bb, i int32
	var C int64
	_ = ay
	K = 0
	al = m.G0
	e = al - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L != 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if N != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	if O == 0 {
		goto r
	}
	aq = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		i = -1
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	P = as
s:
	if P&255 != 1 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		f = Q
		goto e
	}
	i = -1
b:
	m.G0 = e + 16
	return i
f:
	Fn9438(m, ak)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = -1
	goto b
g:
	i = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	goto g
h:
	if W != 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = m.T0[aD].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	switch p + 1 {
	case 0:
		i = p
		goto b
	case 1:
		goto i
	default:
	}
	X = Fn9488(m, 1, p, 32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	F = X
	g = K
u:
	q = p - g
	G = F + g
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG != 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aN, G, q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = aP
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < j {
		goto w
	}
	if j < 0 {
		ak = H
		goto f
	}
	Z = H
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	k = Z
	A = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	if A == 0 {
		goto y
	}
	aj = k
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aj + a8
	C = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
	goto g
e:
	au = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if av < 0 {
		goto A
	}
	ax = Fn27882(m, f)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if ax == 0 {
		l = R
		goto k
	}
	Fn27883(m, f)
	a = m.M
	l = R
k:
	if l < 0 {
		goto B
	}
	b = l
C:
	n = 0
	ay = base.B2i32(b < n)
	if b < n {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, _consts[84]))
	if az <= b {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	if S == 0 {
		goto D
	}
	T = S + b*20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 0 <= U {
		o = U
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aA != 1 {
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 8
	E = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8585
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8586
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8587
	W = E
	goto h
q:
	P = N
	goto s
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	D = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, an, e+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	if D != 0 {
		f = D
		goto e
	}
	i = -1
	goto b
a:
	return 0
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = at
	goto h
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	l = aw
	goto k
B:
	*(*int32)(unsafe.Add(a, _consts[51])) = 8
	b = -1
	goto C
m:
	E = V
	goto E
c:
	aB = Fn27737(m, o)
	a = m.M
	V = aB
	goto m
l:
	if b < n {
		V = n
		goto m
	}
	o = b
	goto c
D:
	o = b
	goto c
i:
	aa = 4096
	ab = Fn9477(m, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	u = ab
	c = K
	d = aa
n:
	I = u + c
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS != 0 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aZ, I, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
o:
	if 0 < h {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < 0 {
		ak = ag
		goto f
	}
	z = ag
	ah = d
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	if c == 0 {
		k = z
		A = c
		goto d
	}
	if 31 < uint32(ah) {
		k = z
		A = c
		goto d
	}
	ai = Fn9490(m, z, c, 1, 32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = ai
	A = a5
	goto d
v:
	if q == 0 {
		Z = F
		goto x
	}
	r = 0
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aH, e+14, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(e)+14)))
	if aJ != 0 {
		goto J
	}
	s = -1
K:
	switch s + 1 {
	case 0, 11:
		t = r
		goto L
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(r+G))) = uint8(s)
	Y = r + 1
	if q != Y {
		r = Y
		goto I
	}
	t = q
L:
	if s != 10 {
		j = t
		goto j
	}
	aM = 10
	*(*uint8)(unsafe.Add(a, uint32(t+G))) = uint8(aM)
	j = t + 1
	goto j
J:
	s = aL
	goto K
w:
	F = H
	g = j + g
	goto u
F:
	if d == 0 {
		goto M
	}
	v = 0
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aT, e+15, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	if aV != 0 {
		goto O
	}
	w = -1
P:
	switch w + 1 {
	case 0, 11:
		x = v
		goto Q
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(v+I))) = uint8(w)
	ac = v + 1
	if d != ac {
		v = ac
		goto N
	}
	x = d
Q:
	if w != 10 {
		h = x
		goto o
	}
	aY = 10
	*(*uint8)(unsafe.Add(a, uint32(x+I))) = uint8(aY)
	h = x + 1
	goto o
M:
	z = u
	ah = 0
	goto H
O:
	w = aX
	goto P
G:
	y = h + c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = d - h
	if ae != 0 {
		u = ad
		c = y
		d = ae
		goto n
	}
	af = Fn9490(m, ad, y, 2, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	u = af
	c = y
	d = y
	goto n
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn9486(m, a6, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	aj = J
	goto z
}
func Fn12817(m *base.Module, l0 int32) {
	a := m.M
	var w, am, d, e, x, J, K, y, L, N, f, O, P, z, i, an int32
	var Q, j, k, ao, A, R, B, S, T, U, l, V, W, X, b, ap int32
	var aq, n, ar, o, g, Y, Z, C, aa, h, ab, D, ac, p, as, q int32
	var r, at, E, ad, F, G, ae, au, af, av, s, H, t, ag, ah, ai int32
	var aj, ak, c, aw, ax, u, ay, I, v, al int32
	_, _ = ao, at
	w = 0
	am = m.G0
	d = am - 32
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = x - 42
	if 21 < uint32(J) {
		goto f
	}
	if int32(1)<<(uint(J)%32)&2097155 == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K == 0 {
		goto g
	}
	switch x - 42 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 21:
		y = 3
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 1
d:
	m.G0 = d + 32
	return
f:
	if x != 123 {
		goto d
	}
	L = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((N-58)&255) < 246 {
		l = L
		goto e
	}
	f = e + 2
	O = N
	P = w
	z = 0
l:
	if 214748365 <= z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	j = z * 10
	k = O & 255
	ao = base.B2i32(-2147483601-k < j)
	if -2147483601-k < j {
		goto n
	}
	A = P
o:
	if -2147483601-k < j {
		goto p
	}
	R = k - 48
q:
	B = R + j
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	T = f + 1
	if uint32((S-48)&255) < 10 {
		f = T
		O = S
		P = A
		z = B
		goto l
	}
	U = T - 1
	if A != 0 {
		l = U
		goto e
	}
	if 0 <= B {
		o = B
		goto h
	}
	l = U
e:
	V = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 8606485
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	b = 0
	ap = Fn12213(m, b, b, b, b, b, 14, V, 3, b, X, W, b, l-W, 9312576, d+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		o = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	Fn12202(m, n, n, n, 14, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y != 44 {
		s = g
		H = Y
		t = w
		goto i
	}
	Z = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if C == 125 {
		ag = Z
		ah = 2147483647
		goto r
	}
	if uint32((C-58)&255) < 246 {
		goto b
	}
	aa = 0
	h = g + 2
	ab = C
	D = aa
	ac = aa
s:
	if 214748365 <= D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	q = D * 10
	r = ab & 255
	at = base.B2i32(-2147483601-r < q)
	if -2147483601-r < q {
		goto u
	}
	E = ac
v:
	if -2147483601-r < q {
		goto w
	}
	ad = r - 48
x:
	F = ad + q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ae = h + 1
	if uint32((G-48)&255) < 10 {
		h = ae
		ab = G
		D = F
		ac = E
		goto s
	}
	if E != 0 {
		goto b
	}
	if F < 0 {
		goto b
	}
	s = ae - 1
	H = G
	t = F
i:
	if H&255 != 125 {
		goto y
	}
	ag = s
	ah = t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag + 1
	I = ah
z:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 8
	if I != 0 {
		goto A
	}
	al = o
B:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = al
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = y
	goto g
k:
	y = 5
	goto c
j:
	y = 4
	goto c
m:
	i = f
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Q = i + 1
	if uint32((an-48)&255) < 10 {
		i = Q
		goto C
	}
	l = Q - 1
	goto e
n:
	A = 1
	goto o
p:
	R = 0
	goto q
a:
	return
y:
	ai = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = 8606505
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	c = 0
	aw = Fn12213(m, c, c, c, c, c, 14, ai, 3, c, ak, aj, c, s-aj, 9312576, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		goto D
	}
E:
	I = t
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	Fn12787(m, l0, 8606485)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	s = af
	H = av
	t = w
	goto i
t:
	p = h
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((as-48)&255) < 10 {
		p = p + 1
		goto F
	}
	goto b
u:
	E = 1
	goto v
w:
	ad = 0
	goto x
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	u = 0
	Fn12202(m, u, u, u, 14, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto E
A:
	al = I
	goto B
}
func Fn12859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, aL, aM, aN, aO, aP, O, x, aQ, aR, aS, P, y, Q, R, S int32
	var z, T, U, q, aT, V, W, aU, X, Y, c, aV, Z, aa, ab, ac int32
	var ad, f, aW, d, aX, ae, af, aY, ag, aZ, a0, a1, a2, a3, e, A int32
	var ah, g, B, C, r, a4, ai, aj, ak, s, D, a5, a6, a7, j, E int32
	var a8, a9, ba, al, bb, bc, bd, am, an, be, bf, n, ao, ap, k, aq int32
	var ar, o, t, as, bg, F, l, u, G, bh, H, at, au, h, I, J int32
	var p, bi, av, K, bj, bk, bl, L, aw, ax, ay, az, aA, aB, aC, i int32
	var aD, v, aE, bm, bn, aF, w, aG, aH, bo, bp, aI, bq, br, N, aJ int32
	var aK, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	b = 0
	if l1 == b {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL != 17 {
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if aM&32 != 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aN != 0 {
		goto d
	}
	aO = m.G0
	m.G0 = aO - 32
	aP = m.G0
	if aP < 0 {
		goto q
	}
	if l1 == 0 {
		c = -1
		goto b
	}
	O = 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if x&O != 0 {
		c = O
		goto b
	}
	if x&2 != 0 {
		c = 0
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aQ + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto r
	case 1, 4:
		V = x
		goto j
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto e
	default:
		c = -1
	case 18:
		goto s
	case 19, 20, 21:
		goto t
	}
b:
	aV = m.G0
	m.G0 = aV + 32
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Z != 0 {
		goto u
	}
	f = b
v:
	aW = *(*int32)(unsafe.Add(a, _consts[87]))
	d = m.T0[aW].(func(*base.Module, int32) int32)(m, f<<2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	if c == 0 {
		goto x
	}
	e = b
	A = b
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ah != 0 {
		goto z
	}
	ar = A
A:
	if f != 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bm].(func(*base.Module, int32))(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
k:
	if ar == 1 {
		goto C
	}
	if e == 0 {
		goto l
	}
	Fn12220(m, e, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
l:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	bC = bB | 32
	*(*uint16)(unsafe.Add(a, uint32(l1)+50)) = uint16(bC)
d:
	return
q:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint16)(unsafe.Add(a, uint32(l1)+50)) = uint16(Y)
	c = X
	goto b
e:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	X = 0
	Y = aU | 2
	goto m
j:
	W = 1
	X = W
	Y = V | W
	goto m
h:
	switch q {
	case 0:
		goto e
	case 1:
		goto D
	default:
		c = q
		goto b
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if S == 0 {
		c = 1
		goto b
	}
	z = S
E:
	T = Fn12898(m, z)
	a = m.M
	if T != 1 {
		q = T
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if U != 0 {
		z = U
		goto E
	}
	c = 1
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if P == 0 {
		goto e
	}
	y = P
F:
	Q = Fn12898(m, y)
	a = m.M
	if Q != 0 {
		q = Q
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if R != 0 {
		y = R
		goto F
	}
	goto e
r:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = Fn12898(m, aR)
	a = m.M
	q = aS
	goto h
D:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	V = aT
	goto j
u:
	aa = Z
	ab = b
G:
	ac = ab + 1
	ad = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if ad != 0 {
		aa = ad
		ab = ac
		goto G
	}
	f = ac
	goto v
a:
	return
w:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af == ae {
		goto H
	}
	ag = ae
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, af, ag, a0, 18, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	return
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = aY
	goto I
x:
	a2 = Fn12218(m, 10)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = a2
	A = 1
	goto y
z:
	g = ah
	B = b
	C = A
J:
	r = Fn12860(m, l0, g, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+B<<2))) = r
	ai = 0
	if r == ai {
		k = ai
		goto f
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if ak == aj {
		k = aj
		goto f
	}
	if C != 1 {
		k = C
		goto f
	}
	s = ak
	D = r + 4
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	switch a5 - 3 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	k = -1
f:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if aq != 0 {
		g = aq
		B = B + 1
		C = k
		goto J
	}
	ar = k
	goto A
N:
	if n != 0 {
		goto O
	}
	ap = 1
P:
	k = ap
	goto f
g:
	if n == 0 {
		goto Q
	}
R:
	goto N
M:
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if E != 0 {
		goto S
	}
	if j != 0 {
		goto T
	}
	an = 0
U:
	be = Fn12228(m, e, 8400844, an, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = be
	goto g
L:
	a6 = Fn12228(m, e, 8435960, 0, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = a6
	goto g
S:
	if j == 0 {
		goto V
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ba != 0 {
		goto W
	}
	al = 0
X:
	bb = Fn12228(m, e, E, al, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = bb
	goto g
V:
	a8 = Fn12228(m, e, E, 0, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = a8
	goto g
W:
	al = j
	goto X
T:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bd != 0 {
		goto Y
	}
	am = 0
Z:
	an = am
	goto U
Y:
	am = j
	goto Z
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if ao != 0 {
		s = ao
		D = D + 4
		goto K
	}
	goto R
O:
	ap = -1
	goto P
aa:
	aF = 0
	if f != 1 {
		goto ab
	}
	aJ = aF
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(d+aJ<<2)))
	if aK == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bs].(func(*base.Module, int32))(m, aK)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
n:
	bu = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bu].(func(*base.Module, int32))(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	bx = bw | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+50)) = uint16(bx)
	goto k
B:
	o = b
	t = b
ad:
	as = d + o<<2
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if bg == 0 {
		v = t
		goto i
	}
	if o == 0 {
		v = t
		goto i
	}
	F = 0
	l = t
ae:
	u = *(*int32)(unsafe.Add(a, uint32(d+F<<2)))
	if u == 0 {
		i = l
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	if G == 0 {
		i = l
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if bh == 0 {
		i = l
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H == 0 {
		i = l
		goto c
	}
	at = u + 4
	if H != 0 {
		goto af
	}
	au = 0
ag:
	h = G
	I = H
	J = au
	p = at
o:
	if J == 0 {
		goto ah
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = Fn12861(m, bj, I)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = p + 4
	if L == 0 {
		aA = h
		aB = L
		aC = aw
		goto p
	}
	ax = h
	ay = L
	az = aw
aj:
	h = ax
	I = ay
	J = 1
	p = az
	goto o
i:
	aE = o + 1
	if f != aE {
		o = aE
		t = v
		goto ad
	}
	goto aa
ak:
	v = i
	goto i
c:
	aD = F + 1
	if aD != o {
		F = aD
		l = i
		goto ae
	}
	goto ak
af:
	au = 1
	goto ag
p:
	h = aA
	I = aB
	J = 0
	p = aC
	goto o
ai:
	i = 1
	goto c
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bi == 0 {
		i = l
		goto c
	}
	av = h + 4
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K == 0 {
		aA = av
		aB = K
		aC = p
		goto p
	}
	ax = av
	ay = K
	az = at
	goto aj
ab:
	w = d
	aG = aF
al:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if aH != 0 {
		goto am
	}
an:
	aI = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if aI != 0 {
		goto ao
	}
ap:
	N = aG + 2
	if f&-2 != N {
		w = w + 8
		aG = N
		goto al
	}
	if f&1 == 0 {
		goto n
	}
	aJ = N
	goto ac
am:
	bo = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bo].(func(*base.Module, int32))(m, aH)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto an
ao:
	bq = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bq].(func(*base.Module, int32))(m, aI)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ap
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	bz = by | 16
	*(*uint16)(unsafe.Add(a, uint32(l1)+50)) = uint16(bz)
	goto l
}
func Fn12952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, bR, c, bS, n, bT, bU, bV, bW, bX, bY, o, aF, g, aG, G int32
	var aH, H, I, aI, bZ, aJ, p, aK, aL, J, aM, K, L, aN, b0, aO int32
	var q, b1, aP, aQ, k, b2, N, aR, O, P, aS, b3, aT, r, aU, b4 int32
	var b5, aV, b, d, b6, Q, aW, R, S, aX, b7, aY, s, b8, T, aZ int32
	var U, V, a0, b9, a1, t, a2, h, a3, W, a4, X, Y, a5, ca, a6 int32
	var u, a7, a8, Z, a9, aa, ab, ba, cb, bb, v, cc, bc, w, cd, ce int32
	var bd, ac, cf, be, l, cg, ad, bf, ae, af, bg, ch, bh, x, bi, ci int32
	var cj, ck, ag, bj, ah, ai, bk, cl, bl, y, cm, aj, bm, ak, al, bn int32
	var cn, bo, z, bp, f, bq, am, br, an, ao, bs, co, bt, A, ap, bu int32
	var aq, ar, bv, cp, bw, B, as, bx, at, au, by, cq, bz, C, cr, av int32
	var bA, aw, ax, bB, cs, bC, D, ct, bD, bE, i, cu, ay, bF, az, aA int32
	var bG, cv, bH, E, cw, aB, bI, aC, aD, bJ, cx, bK, F, bL, cy, cz int32
	var cA, cB, bM, cC, cD, bN, bO, cE, bP, cF, cG, e, bQ, aE int32
	_, _, _, _ = b4, ci, cA, cC
	j = 0
	bR = m.G0
	c = bR - 32
	m.G0 = c
	if l1 == j {
		aE = j
		goto v
	}
	if l2 == 0 {
		o = j
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, _consts[87]))
	n = m.T0[bS].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if n == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	o = n
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aF == 0 {
		goto d
	}
	g = aF
E:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aG == 0 {
		goto F
	}
	aL = aG
G:
	J = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = 9001877
	if J == aM {
		goto H
	}
	if J == 0 {
		goto I
	}
	K = J
	L = aM
J:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aN != b0 {
		goto K
	}
	aO = 1
	if aN != 0 {
		K = K + aO
		L = L + aO
		goto J
	}
	q = 1
e:
	if q == 0 {
		goto x
	}
L:
	Fn12953(m, l0, g)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aP != 0 {
		g = aP
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aQ == 0 {
		goto d
	}
	k = aQ
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if b2 == 0 {
		goto N
	}
O:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aU != 0 {
		k = aU
		goto M
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aV == 0 {
		aE = o
		goto v
	}
	b = aV
	d = j
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b6 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = 8635413
	if Q == aW {
		goto Q
	}
	if Q == 0 {
		goto R
	}
	R = Q
	S = aW
S:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aX != b7 {
		goto T
	}
	aY = 1
	if aX != 0 {
		R = R + aY
		S = S + aY
		goto S
	}
	s = 1
f:
	if s == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	aZ = 9001877
	if T == aZ {
		goto U
	}
	if T == 0 {
		goto V
	}
	U = T
	V = aZ
W:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a0 != b9 {
		goto X
	}
	a1 = 1
	if a0 != 0 {
		U = U + a1
		V = V + a1
		goto W
	}
	t = 1
g:
	if t == 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a2 != 0 {
		goto Y
	}
Z:
	w = Fn13090(m, 29)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if w == 0 {
		e = d
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if ce != 1 {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if be == 0 {
		e = d
		goto b
	}
	l = be
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cg == 0 {
		goto ac
	}
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if bi != 0 {
		l = bi
		goto ab
	}
	e = d
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bQ != 0 {
		b = bQ
		d = e
		goto P
	}
	aE = o
v:
	m.G0 = c + 32
	return aE
a:
	return 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, bV, bW, bX, 16, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	o = j
	goto w
F:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = 8893217
	if G == aH {
		goto ae
	}
	if G == 0 {
		goto af
	}
	H = G
	I = aH
ag:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aI != bZ {
		goto ah
	}
	aJ = 1
	if aI != 0 {
		H = H + aJ
		I = I + aJ
		goto ag
	}
	p = 1
h:
	if p == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aK == 0 {
		goto x
	}
	aL = aK
	goto G
ae:
	p = 1
	goto h
af:
	p = 0
	goto h
ah:
	p = 0
	goto h
H:
	q = 1
	goto e
I:
	q = 0
	goto e
K:
	q = 0
	goto e
ai:
	b4 = Fn12948(m, l0, k)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto d
N:
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = 8893217
	if N == aR {
		goto aj
	}
	if N == 0 {
		goto ak
	}
	O = N
	P = aR
al:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != b3 {
		goto am
	}
	aT = 1
	if aS != 0 {
		O = O + aT
		P = P + aT
		goto al
	}
	r = 1
i:
	if r != 0 {
		goto ai
	}
	goto O
aj:
	r = 1
	goto i
ak:
	r = 0
	goto i
am:
	r = 0
	goto i
c:
	if d != 0 {
		goto z
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	cC = Fn12938(m, c+28, bM, l1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bN = 9226227
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	Fn12946(m, l0, b, 3033, 2, bO, bN, 0, 9339512, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bP == 0 {
		goto z
	}
	cF = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[cF].(func(*base.Module, int32))(m, bP)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
z:
	e = 1
	goto b
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ck == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = 8657294
	if ag == bj {
		goto an
	}
	if ag == 0 {
		goto ao
	}
	ah = ag
	ai = bj
ap:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bk != cl {
		goto aq
	}
	bl = 1
	if bk != 0 {
		ah = ah + bl
		ai = ai + bl
		goto ap
	}
	y = 1
j:
	if y == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bm = 9001877
	if aj == bm {
		goto ar
	}
	if aj == 0 {
		goto as
	}
	ak = aj
	al = bm
at:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bn != cn {
		goto au
	}
	bo = 1
	if bn != 0 {
		ak = ak + bo
		al = al + bo
		goto at
	}
	z = 1
k:
	if z == 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bp == 0 {
		e = d
		goto b
	}
	f = bp
av:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bq == 0 {
		goto aw
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	bu = 9001877
	if ap == bu {
		goto ax
	}
	if ap == 0 {
		goto ay
	}
	aq = ap
	ar = bu
az:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bv != cp {
		goto aA
	}
	bw = 1
	if bv != 0 {
		aq = aq + bw
		ar = ar + bw
		goto az
	}
	B = 1
l:
	if B != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = 8764604
	if as == bx {
		goto aB
	}
	if as == 0 {
		goto aC
	}
	at = as
	au = bx
aD:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if by != cq {
		goto aE
	}
	bz = 1
	if by != 0 {
		at = at + bz
		au = au + bz
		goto aD
	}
	C = 1
m:
	if C == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+36))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bA = 8873668
	if av == bA {
		goto aF
	}
	if av == 0 {
		goto aG
	}
	aw = av
	ax = bA
aH:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bB != cs {
		goto aI
	}
	bC = 1
	if bB != 0 {
		aw = aw + bC
		ax = ax + bC
		goto aH
	}
	D = 1
o:
	if D != 0 {
		goto n
	}
A:
	Fn12953(m, l0, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
n:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bD != 0 {
		f = bD
		goto av
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bE == 0 {
		e = d
		goto b
	}
	i = bE
aJ:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cu == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bF = 8764604
	if ay == bF {
		goto aK
	}
	if ay == 0 {
		goto aL
	}
	az = ay
	aA = bF
aM:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bG != cv {
		goto aN
	}
	bH = 1
	if bG != 0 {
		az = az + bH
		aA = aA + bH
		goto aM
	}
	E = 1
p:
	if E == 0 {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	bI = 8873668
	if aB == bI {
		goto aO
	}
	if aB == 0 {
		goto aP
	}
	aC = aB
	aD = bI
aQ:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bJ != cx {
		goto aR
	}
	bK = 1
	if bJ != 0 {
		aC = aC + bK
		aD = aD + bK
		goto aQ
	}
	F = 1
q:
	if F != 0 {
		goto aS
	}
B:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bL != 0 {
		i = bL
		goto aJ
	}
	e = d
	goto b
Q:
	s = 1
	goto f
R:
	s = 0
	goto f
T:
	s = 0
	goto f
U:
	t = 1
	goto g
V:
	t = 0
	goto g
X:
	t = 0
	goto g
Y:
	h = a2
aT:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if a3 == 0 {
		goto aU
	}
	a8 = a3
aV:
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = 9001877
	if Z == a9 {
		goto aW
	}
	if Z == 0 {
		goto aX
	}
	aa = Z
	ab = a9
aY:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ba != cb {
		goto aZ
	}
	bb = 1
	if ba != 0 {
		aa = aa + bb
		ab = ab + bb
		goto aY
	}
	v = 1
r:
	if v == 0 {
		goto C
	}
a0:
	Fn12953(m, l0, h)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
C:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bc != 0 {
		h = bc
		goto aT
	}
	goto Z
aU:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = 8868572
	if W == a4 {
		goto a1
	}
	if W == 0 {
		goto a2
	}
	X = W
	Y = a4
a3:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a5 != ca {
		goto a4
	}
	a6 = 1
	if a5 != 0 {
		X = X + a6
		Y = Y + a6
		goto a3
	}
	u = 1
s:
	if u == 0 {
		goto a0
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if a7 == 0 {
		goto C
	}
	a8 = a7
	goto aV
a1:
	u = 1
	goto s
a2:
	u = 0
	goto s
a4:
	u = 0
	goto s
aW:
	v = 1
	goto r
aX:
	v = 0
	goto r
aZ:
	v = 0
	goto r
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	Fn12946(m, l0, b, 3069, 2, bd, ac, ac, 9340968, c+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = d
	goto b
a5:
	ci = Fn12949(m, l0, l, w, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e = d
	goto b
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bf = 8868572
	if ad == bf {
		goto a6
	}
	if ad == 0 {
		goto a7
	}
	ae = ad
	af = bf
a8:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bg != ch {
		goto a9
	}
	bh = 1
	if bg != 0 {
		ae = ae + bh
		af = af + bh
		goto a8
	}
	x = 1
t:
	if x != 0 {
		goto a5
	}
	goto ad
a6:
	x = 1
	goto t
a7:
	x = 0
	goto t
a9:
	x = 0
	goto t
an:
	y = 1
	goto j
ao:
	y = 0
	goto j
aq:
	y = 0
	goto j
ar:
	z = 1
	goto k
as:
	z = 0
	goto k
au:
	z = 0
	goto k
aw:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = 8868572
	if am == br {
		goto ba
	}
	if am == 0 {
		goto bb
	}
	an = am
	ao = br
bc:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bs != co {
		goto bd
	}
	bt = 1
	if bs != 0 {
		an = an + bt
		ao = ao + bt
		goto bc
	}
	A = 1
u:
	if A == 0 {
		goto A
	}
	goto n
ba:
	A = 1
	goto u
bb:
	A = 0
	goto u
bd:
	A = 0
	goto u
ax:
	B = 1
	goto l
ay:
	B = 0
	goto l
aA:
	B = 0
	goto l
aB:
	C = 1
	goto m
aC:
	C = 0
	goto m
aE:
	C = 0
	goto m
aF:
	D = 1
	goto o
aG:
	D = 0
	goto o
aI:
	D = 0
	goto o
aS:
	cy = Fn13090(m, 17)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn12949(m, l0, i, cy, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e = d
	goto b
aK:
	E = 1
	goto p
aL:
	E = 0
	goto p
aN:
	E = 0
	goto p
aO:
	F = 1
	goto q
aP:
	F = 0
	goto q
aR:
	F = 0
	goto q
}
func Fn12972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, ad, g, v, w, ae, x, l, y, af, b, ag, ah, z, A, ai int32
	var B, C, aj, ak, D, E, al, am, an, F, G, ao, ap, aq, H, I int32
	var ar, as, J, K, at, au, L, N, av, aw, ax, ay, az, aA, n, aB int32
	var aC, O, h, aD, aE, aF, aG, e, d, P, aH, o, aI, aJ, aK, aL int32
	var aM, p, aN, Q, aO, R, i, aP, aQ, aR, S, aS, aT, q, T, f int32
	var aU, r, s, aV, U, V, c, W, aW, aX, X, aY, Y, aZ, a0, Z int32
	var aa, a1, ab, t, u, a2, a3, a4, ac, j int32
	k = 0
	ad = m.G0
	g = ad - 16
	m.G0 = g
	if l1 == k {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v&2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v | 2
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if 0 < ae {
		goto n
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ab == 0 {
		goto g
	}
	t = ab
p:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if a2&2 != 0 {
		goto h
	}
	a3 = Fn12972(m, l0, u)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 == -1 {
		j = -1
		goto f
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac != 0 {
		t = ac
		goto p
	}
g:
	j = 0
f:
	m.G0 = g + 16
	return j
m:
	j = -1
	goto f
n:
	x = w
	l = k
	y = k
q:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	b = *(*int32)(unsafe.Add(a, uint32(af+l)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ag - 4 {
	case 0, 1:
		goto r
	default:
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 18, 19, 20:
		goto x
	}
	ax = Fn12622(m, 9297755)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = Fn12636(m, ax, 8810133)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	n = Fn12636(m, az, 9343065)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aC - 1 {
	case 0:
		goto y
	case 1:
		O = 1818
		goto i
	default:
	}
z:
	if n == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aE].(func(*base.Module, int32))(m, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
d:
	Z = y + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if Z < a1 {
		x = aa
		l = l + 4
		y = Z
		goto q
	}
	goto o
j:
	aS = Fn12227(m, S, e, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS == 0 {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	switch T - 2 {
	case 0, 19, 20, 21, 22:
		goto A
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		r = q
		goto k
	case 2, 3, 12:
		f = 36
		goto e
	case 4, 5, 6:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15, 23:
		goto E
	case 24:
		goto F
	default:
	}
	if T != 2000 {
		r = q
		goto k
	}
F:
	f = 20
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b+f)))
	r = aU
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == 1 {
		goto G
	}
	switch s - 1 {
	case 0, 3:
		V = 8649970
		goto H
	case 1:
		goto I
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 13:
		goto O
	case 14:
		goto P
	case 15:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	case 21:
		goto T
	case 22:
		goto U
	case 23:
		goto V
	case 24:
		goto W
	case 25:
		goto X
	default:
	}
	switch s - 2000 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
J:
	V = 8463208
H:
	c = V
a:
	W = c
aa:
	aW = Fn12981(m, g+12, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	X = 0
	Fn12929(m, l0, 1761, r, b, 8439481, W, aW, X, X)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Y == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aZ].(func(*base.Module, int32))(m, Y)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto d
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		S = P
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = Fn12219(m, 10, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		S = o
		goto j
	}
	aJ = Fn12622(m, 9297755)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = Fn12636(m, aJ, 8837014)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	p = Fn12636(m, aL, 9343065)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	Q = -1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aO - 1 {
	case 0:
		goto ab
	case 1:
		R = 1818
		goto l
	default:
	}
ac:
	if p == 0 {
		j = Q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aQ].(func(*base.Module, int32))(m, p)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	j = Q
	goto f
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+52))
	e = A
	d = aG + 28
	goto c
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(av) <= 1 {
		e = N
		d = L + 44
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)+52))
	e = N
	d = aw + 44
	goto c
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(at) <= 1 {
		e = K
		d = J + 76
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)+52))
	e = K
	d = au + 76
	goto c
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aq&8 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ar) <= 1 {
		e = I
		d = H + 36
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)+52))
	e = I
	d = as + 36
	goto c
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if an&2 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ao) <= 1 {
		e = G
		d = F + 56
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)+52))
	e = G
	d = ap + 56
	goto c
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(al) <= 1 {
		e = E
		d = D + 32
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+52))
	e = E
	d = am + 32
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aj) <= 1 {
		e = C
		d = B + 40
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B)+52))
	e = C
	d = ak + 40
	goto c
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if ah&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(ai) {
		goto ad
	}
	e = A
	d = z + 28
	goto c
b:
	return 0
i:
	h = 0
	Fn12930(m, l0, 2, O, h, h, n, 8503141, h, h, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto z
y:
	O = 3069
	goto i
l:
	i = 0
	Fn12930(m, l0, 2, R, i, i, p, 8503141, i, i, i)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto ac
ab:
	R = 3069
	goto l
D:
	f = 32
	goto e
B:
	f = 16
	goto e
E:
	f = 24
	goto e
A:
	f = 12
	goto e
C:
	f = 52
	goto e
G:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 45 {
		goto ae
	}
	U = 8649970
af:
	W = U
	goto aa
ae:
	U = 8649684
	goto af
Z:
	c = 8650987
	goto a
Y:
	c = 8870899
	goto a
I:
	c = 9227063
	goto a
V:
	c = 8458210
	goto a
U:
	c = 8458186
	goto a
T:
	c = 8458237
	goto a
W:
	c = 8835241
	goto a
N:
	c = 9235731
	goto a
M:
	c = 9238243
	goto a
L:
	c = 9238220
	goto a
S:
	c = 8660708
	goto a
Q:
	c = 8649575
	goto a
R:
	c = 8649552
	goto a
P:
	c = 8660729
	goto a
X:
	c = 8797076
	goto a
O:
	c = 8660688
	goto a
K:
	c = 8649684
	goto a
}
func Fn13129(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, g, l, z, n, h, o, A, B, i, C, d, D, p, E, F int32
	var q, G, H, I, c, r, J, s, K, t, L, N, e, O, f, P int32
	var u, Q, v, R, b, S, T, U, V, W, X, Y, Z, j, w, x int32
	var aa, y int32
	k = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == k {
		goto c
	}
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = base.B2i32(z == l)
e:
	if n != 0 {
		goto f
	}
	h = k
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
i:
	if i == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = C
k:
	if d != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12525(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = h
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = base.B2i32(aa == x)
o:
	if y == 0 {
		h = j
		goto g
	}
	return j
c:
	return -1
d:
	n = -1
	goto e
f:
	return 0
h:
	i = 0
	goto i
j:
	d = 0
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = Fn12622(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	q = Fn12622(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12525(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = -1
	r = Fn13134(m, l0, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r < 0 {
		b = c
		goto b
	}
	s = Fn13135(m, l0, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s < 0 {
		b = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	e = N
q:
	if e == 0 {
		b = c
		goto b
	}
	if e == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = O
s:
	if f == 0 {
		b = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if P != 2 {
		b = c
		goto b
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn12586(m, Q, u, l0+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v < 0 {
		b = c
		goto b
	}
	b = r + s + v
b:
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[S].(func(*base.Module, int32))(m, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[U].(func(*base.Module, int32))(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b < 0 {
		goto t
	}
	j = b + h
	goto m
a:
	return 0
p:
	e = 0
	goto q
r:
	f = 0
	goto s
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12522(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return -1
n:
	y = -1
	goto o
}
func Fn13135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, q, r, d, s, e, t, u, i, v, j, w, x, y, f int32
	var b, k, l, n, o, p, z, A, B, c int32
	g = -1
	if l0 == 0 {
		c = g
		goto a
	}
	if l1 == 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	d = r
e:
	if d == 0 {
		b = l1
		goto c
	}
	if d == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = s
g:
	if e == 0 {
		b = l1
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch t - 1 {
	case 0, 2:
		goto h
	case 1:
		goto i
	default:
		b = l1
	}
c:
	if b == 0 {
		goto j
	}
	k = Fn27955(m, b)
	a = m.M
	l = 0
	if l < k {
		goto k
	}
	n = l
l:
	o = n
m:
	p = Fn13136(m, l0, b, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if l1 == b {
		c = p
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = p
a:
	return c
d:
	d = 0
	goto e
f:
	e = 0
	goto g
h:
	if l1 != 0 {
		goto n
	}
	f = 0
o:
	if f == 0 {
		c = 0
		goto a
	}
	b = f
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto p
	}
q:
	j = 3
r:
	Fn12585(m, u, l1, -1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if v != 0 {
		j = 1
		goto r
	}
	goto q
b:
	return 0
n:
	x = Fn12584(m, l1, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = x
	goto o
j:
	o = 0
	goto m
k:
	n = k
	goto l
}
func Fn13136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, w, e, c, x, y, l, n, z, d, A, B, o, C, D, i int32
	var E, j, F, b, G, H, p, I, J, K, L, N, O, P, Q, f int32
	var g, R, q, S, r, h, s, T, U, t, V, u, v int32
	_, _ = x, A
	k = 0
	w = m.G0
	e = w - 32
	m.G0 = e
	if l0 == k {
		goto f
	}
	l = 0
	if l <= l2 {
		goto g
	}
	n = l
h:
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	i = D
k:
	if i == 0 {
		goto l
	}
	if i == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = E
n:
	F = m.G0
	b = F - 16
	m.G0 = b
	if j == 0 {
		h = k
		goto c
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch H - 1 {
	case 0:
		goto o
	default:
		h = k
	case 3:
		goto p
	case 6:
		goto q
	case 8:
		goto r
	case 10:
		goto s
	case 12, 14:
		goto t
	}
c:
	m.G0 = b + 16
	if 0 <= h {
		s = h
		goto d
	}
e:
	v = -1
u:
	m.G0 = e + 32
	return v
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T != 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn12586(m, U, l2, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if t < 0 {
		goto x
	}
	u = t + s
y:
	v = u
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 9348812
	c = 0
	x = Fn12213(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8580213, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto e
	}
b:
	return 0
g:
	n = l1
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9348497
	d = 0
	A = Fn12213(m, d, d, d, z, d, 25, 1, 3, d, d, d, d, d, 8580213, e+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto e
j:
	i = 0
	goto k
l:
	s = 0
	goto d
m:
	j = 0
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn12618(m, R, b+13)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if q < 0 {
		goto z
	}
	r = f + q
A:
	h = r
	goto c
t:
	P = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(Q)
	f = 0
	g = 14
	goto a
s:
	O = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(O)
	f = 0
	g = 12
	goto a
r:
	N = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(N)
	f = 0
	g = 10
	goto a
q:
	L = 23328
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(L)
	f = 0
	g = 8
	goto a
p:
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(K)
	f = 0
	g = 5
	goto a
o:
	p = Fn13129(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if p < 0 {
		h = -1
		goto c
	}
	J = 62
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(J)
	f = p
	g = 3
	goto a
z:
	r = -1
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto w
x:
	u = -1
	goto y
}
func Fn13195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, N, e, z, A, j, f, O, P, Q, R, b, S, T, q, U int32
	var V, W, X, x, Y, r, Z, aa, ab, B, k, g, ac, ad, C, ae int32
	var c, af, s, ag, ah, ai, t, aj, ak, al, am, u, an, D, E, F int32
	var ao, G, H, v, ap, aq, ar, as, I, l, h, at, au, J, av, d int32
	var aw, w, ax, ay, az, n, aA int32
	var i, o, p int64
	var K, L float64
	y = 0
	N = m.G0
	e = N - 32
	m.G0 = e
	if l0 == y {
		goto b
	}
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8503715
	Fn13163(m, l0, 12, 9313814, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	return
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u <= 0 {
		goto k
	}
	D = 1
	E = u - D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != D {
		goto l
	}
	G = y
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	H = F + E<<2
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if ap == 3 {
		n = v
		goto c
	}
	L = Fn13169(m, l0, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ar, v)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(I)+200))
	if l == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if h == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	at = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = au - 1
	n = h
c:
	Fn13167(m, l0, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto n
	}
	x = Fn12456(m, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+128))
	Fn12202(m, Z, 0, aa, 12, r+136)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	K = Fn13170(m, x)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+200))
	if k == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if g == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ad - 1
	t = g
f:
	Fn13167(m, l0, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[ak].(func(*base.Module, int32))(m, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
n:
	j = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if j == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	O = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P - 1
	Fn13167(m, l0, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	R = *(*int32)(unsafe.Add(a, _consts[87]))
	b = m.T0[R].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto p
	}
q:
	Fn13167(m, l0, 0)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	return
o:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	Fn13167(m, l0, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(q)+132))
	V = *(*int32)(unsafe.Add(a, uint32(q)+128))
	Fn12202(m, U, 0, V, 12, q+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
e:
	C = 0
	ae = *(*int32)(unsafe.Add(a, _consts[87]))
	c = m.T0[ae].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		t = C
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)+132))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+128))
	Fn12202(m, ag, 0, ah, 12, s+136)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = C
	goto f
r:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	t = c
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8591548
	Fn13163(m, l0, 23, 9313814, e+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(F+u<<2-8)))
	G = ao
	goto m
d:
	J = 0
	av = *(*int32)(unsafe.Add(a, _consts[87]))
	d = m.T0[av].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		n = J
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+132))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+128))
	Fn12202(m, ax, 0, ay, 12, w+136)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = J
	goto c
s:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	n = d
	goto c
}
func Fn13470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, W, c, X, Y, Z, aa, g, j, ab, ac, ad, ae, af, ag, ah int32
	var ai, s, aj, ak, al, am, an, ao, ap, aq, t, ar, u, as, at, au int32
	var v, av, w, x, aw, y, z, ax, k, ay, l, az, aA, n, aB, aC int32
	var aD, A, B, C, D, E, o, F, G, aE, H, I, J, p, h, e int32
	var aF, q, K, L, N, O, P, Q, R, aG, S, T, U, r, i, f int32
	var aH, aI, aJ, aK, aL, b int32
	var V, aM, aN int64
	_ = af
	d = 0
	W = m.G0
	c = W - 80
	m.G0 = c
	if l0 == d {
		b = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		b = d
		goto a
	}
	switch l1 - 33 {
	case 0:
		goto j
	default:
	case 7:
		goto k
	case 8:
		goto l
	case 17:
		goto m
	case 18:
		goto n
	case 19:
		goto o
	case 43:
		goto p
	case 45:
		goto q
	case 66:
		goto r
	case 67:
		goto s
	case 77:
		goto t
	case 89:
		goto u
	case 90:
		goto v
	case 91:
		goto w
	case 92:
		goto x
	case 93:
		goto y
	case 97:
		goto z
	case 98:
		goto A
	case 103:
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	b = aK
a:
	m.G0 = c + 80
	return b
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	b = aH
	goto a
w:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	K = 0
	L = -256
	N = 65024
	O = base.B2i32(q != 256) & base.B2i32(q&L != N)
	P = base.B2i32(q != K) & O
	if l2&L == N {
		goto C
	}
	Q = (O ^ 1) & base.B2i32(l2 != K)
D:
	if l2 == 256 {
		goto E
	}
	R = Q
F:
	if R != 0 {
		b = d
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aG)))
	T = 0
	if l2 == T {
		goto G
	}
	U = l2 - 769
	if uint32(l2-65277) < 3 {
		goto g
	}
	if uint32(U) < 4 {
		goto g
	}
	if l2 != 256 {
		f = T
		goto c
	}
g:
	r = 1
	if S != 131071 {
		goto H
	}
	if uint32(l2-65277) < 3 {
		i = l2
		goto e
	}
	if l2 != 256 {
		f = r
		goto c
	}
	i = l2
e:
	*(*int32)(unsafe.Add(a, uint32(l0+2024))) = i
	f = 1
c:
	b = base.B2i32(f != 0)
	goto a
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	b = aF
	goto a
v:
	A = -256
	B = 65024
	C = base.B2i32(l2 != 256) & base.B2i32(l2&A != B)
	D = 0
	E = C & base.B2i32(l2 != D)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o&A == B {
		goto I
	}
	F = (C ^ -1) & base.B2i32(o != D)
J:
	if o == 256 {
		goto K
	}
	G = F
L:
	if G != 0 {
		b = d
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = 0
	if l2 == I {
		goto M
	}
	J = l2 - 769
	if uint32(l2-65277) < 3 {
		goto h
	}
	if uint32(J) < 4 {
		goto h
	}
	if l2 != 256 {
		e = I
		goto d
	}
h:
	p = 1
	if H != 131071 {
		goto N
	}
	if uint32(l2-65277) < 3 {
		h = l2
		goto f
	}
	if l2 != 256 {
		e = p
		goto d
	}
	h = l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0+2020))) = h
	e = 1
d:
	b = base.B2i32(e != 0)
	goto a
u:
	k = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ay == 0 {
		b = k
		goto a
	}
	l = 0
	if l0 == l {
		n = l
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		n = l
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n = aA
i:
	if n != 0 {
		b = k
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aB != 0 {
		b = k
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+784))
	b = aD & 1
	goto a
t:
	if l3 == 0 {
		goto O
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	if z == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	b = ax
	goto a
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aw = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = aw & (l2 ^ -1)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	b = y
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	av = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = av | l2
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = w
	b = w
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8
	b = 1
	goto a
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	b = au
	goto a
y:
	if uint32(l2-33) < 4294967264 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2048)) = l2
	t = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	u = *(*int32)(unsafe.Add(a, uint32(ar)+60))
	if u == 0 {
		b = t
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[u].(func(*base.Module, int32, int32))(m, as, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	b = t
	goto a
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	if uint32(aq) <= uint32(l2-1) {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = l2
	b = 1
	goto a
o:
	if uint32(l2-16385) < 4294951423 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2044)) = l2
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2040))
	if uint32(l2) < uint32(al) {
		goto P
	}
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+80))
	m.T0[ao].(func(*base.Module, int32, int32))(m, am, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	b = 1
	goto a
n:
	if l2 < 0 {
		b = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	*(*int32)(unsafe.Add(a, uint32(l0)+2028)) = l2
	b = ak
	goto a
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	b = aj
	goto a
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	s = ai & (l2 ^ -1)
	*(*int32)(unsafe.Add(a, uint32(l0)+2016)) = s
	b = s
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	*(*int32)(unsafe.Add(a, uint32(l0)+2016)) = aa | l2
	g = c + 32
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 2016
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = 8854400
	j = c + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = V
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ab
	aM = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aN
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ac, c+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	b = ah
	goto a
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2744))
	*(*int32)(unsafe.Add(a, uint32(l0)+2744)) = l2
	b = Z
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+2744))
	b = Y
	goto a
b:
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = l2
	goto Q
O:
	b = 2
	goto a
I:
	F = E
	goto J
K:
	G = E
	goto L
M:
	h = 0
	goto f
N:
	if H != 65536 {
		e = p
		goto d
	}
	if uint32(J) < 4 {
		h = l2
		goto f
	}
	e = p
	goto d
C:
	Q = P
	goto D
E:
	R = P
	goto F
G:
	i = 0
	goto e
H:
	if S != 65536 {
		f = r
		goto c
	}
	if uint32(U) < 4 {
		i = l2
		goto e
	}
	f = r
	goto c
}
func Fn14015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, i, y, U, V, z, W, X, Y, A, n, Z, B, aa, ab, C int32
	var ac, o, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, D, ao, ap int32
	var aq, ar, as, at, au, p, av, aw, ax, ay, d, E, F, az, aA, aB int32
	var aC, aD, G, q, g, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var r, H, aP, aQ, aR, aS, I, aT, aU, aV, J, aW, aX, aY, aZ, a0 int32
	var a1, b, a2, a3, a4, a5, s, a6, a7, a8, a9, e, h, ba, bb, K int32
	var bc, L, bd, N, be, bf, f, bg, bh, O, P, bi, bj, bk, bl, bm int32
	var bn, bo, t, bp, u, bq, br, bs, bt, Q, bu, bv, j, k, bw, v int32
	var bx, R, by, bz, l, S, bA, bB, w, bC, bD, x, bE, c int32
	T = m.G0
	i = T - 16
	m.G0 = i
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(y)+116))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+40)))
	if V&8 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z < 772 {
		goto e
	}
	if z == 65536 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if W == 3 {
		goto s
	}
	ar = Fn15882(m, l1, 0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3201, 8443891)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 786691, p, p)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = p
c:
	m.G0 = i + 16
	return c
k:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = x
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	*(*int32)(unsafe.Add(a, uint32(l0)+2632)) = bE + x
	c = x
	goto c
j:
	w = 0
	bC = Fn13785(m, l0, l1, 16384, w, w)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		c = w
		goto c
	}
	goto k
e:
	aw = Fn15871(m, l1, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto l
	}
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if F != 0 {
		goto t
	}
	Fn13648(m, d+12, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	G = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q < 769 {
		r = q
		goto m
	}
	if G&16 == 0 {
		r = q
		goto m
	}
	g = 0
	aE = Fn15882(m, l1, 22, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		b = g
		goto b
	}
	aG = Fn15882(m, l1, 67, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		b = g
		goto b
	}
	aI = Fn15882(m, l1, 68, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		b = g
		goto b
	}
	aK = Fn15882(m, l1, 238, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = g
		goto b
	}
	aM = Fn15882(m, l1, 239, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		b = g
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = aO
m:
	if r < 771 {
		goto n
	}
	if G&512 == 0 {
		goto n
	}
	H = 0
	aP = Fn15882(m, l1, 67, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		b = H
		goto b
	}
	aR = Fn15882(m, l1, 68, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		b = H
		goto b
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I&1 != 0 {
		goto u
	}
	aT = Fn15882(m, l1, 1, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = aV
w:
	if J&2 != 0 {
		goto o
	}
	aW = Fn15882(m, l1, 2, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto o
	}
	b = 0
b:
	m.G0 = d + 16
	if b == 0 {
		goto l
	}
	a2 = Fn15872(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto x
	}
l:
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3218, 8443891)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 80, 786691, s, s)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c = s
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	Fn15841(m, X, 8977723, 3179)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+2628)) = A
	n = Fn15838(m, A, 8977723, 3181)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2624)) = n
	if n == 0 {
		goto y
	}
	o = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2628))
	ag = Fn16293(m, ae, n, af, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto z
	}
A:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3191, 8443891)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		c = o
		goto c
	}
a:
	return 0
y:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2628)) = B
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3183, 8443891)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 80, 786691, C, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = B
	goto c
B:
	ap = Fn14003(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto j
	}
	c = o
	goto c
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2628))
	ak = Fn15885(m, l1, ai, aj, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto B
	}
	goto A
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+116))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+40)))
	if a9&2 == 0 {
		goto p
	}
	e = i + 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(h)+18)))
	switch ba&3 - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bb != 1 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if K == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	bc = *(*int32)(unsafe.Add(a, uint32(h)+48))
	f = bc
d:
	bg = Fn15871(m, l1, 2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if O == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 1
	P = 1
G:
	if P == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = Fn13658(m, l0, l1, bi, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto f
	}
	bl = Fn15872(m, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto p
	}
f:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3230, 8443891)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 80, 786691, t, t)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c = t
	goto c
t:
	az = *(*int32)(unsafe.Add(a, uint32(E)+32))
	aA = Fn15884(m, l1, F, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = aA
	goto b
o:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aY < 769 {
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aZ&8 != 0 {
		goto g
	}
	a0 = Fn15882(m, l1, 64, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto g
	}
	b = 0
	goto b
u:
	J = I
	goto w
v:
	b = 0
	goto b
g:
	b = 1
	goto b
p:
	u = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bq == u {
		goto r
	}
	if l0 == 0 {
		j = u
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br != 0 {
		j = u
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bs == 0 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2000))
	if Q != 0 {
		j = Q
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+184))
	j = bv
h:
	k = j
I:
	if k == 0 {
		goto r
	}
	bw = Fn16461(m, k)
	a = m.M
	if bw != 0 {
		S = k
		goto J
	}
r:
	v = 0
	if l0 == v {
		l = v
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx != 0 {
		l = v
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1996))
	if R != 0 {
		l = R
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+180))
	l = bz
i:
	S = l
J:
	bA = Fn14001(m, l0, S, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto k
	}
	c = 0
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23321670
	f = 1
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23321668
	f = 1
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23321668
	f = 2
	goto d
q:
	L = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		be = *(*int32)(unsafe.Add(a, uint32(N)+972))
		*(*int32)(unsafe.Add(a, uint32(e))) = be
		bf = *(*int32)(unsafe.Add(a, uint32(N)+964))
		f = bf
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	bd = *(*int32)(unsafe.Add(a, uint32(h)+40))
	f = bd
	goto d
F:
	P = 0
	goto G
H:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	k = bt
	goto I
}
func Fn14279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aF, aG, aa, aH, aI, aJ, aK, aL, aM, ab, aN, ac, aO, n, o int32
	var aP, aQ, g, ad, ae, b, aR, aS, aT, af, ag, h, p, q, B, C int32
	var D, ah, r, e, s, E, ai, aj, F, ak, G, al, am, H, I, J int32
	var aU, an, t, aV, f, i, u, j, K, k, v, ao, L, w, d, aW int32
	var N, x, ap, aq, O, P, ar, Q, R, S, as, at, au, av, aw, ax int32
	var ay, T, aX, y, z, U, V, az, A, l, aA, aB, W, aC, aD, aE int32
	var c, aY, aZ, X, a0, Y int32
	Z = 0
	if l2 < Z {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(aK == 1) == 0 {
		goto h
	}
	ac = -1
	aO = m.G0
	n = aO - 240
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aP & -16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aQ == 0 {
		goto i
	}
	g = -104
	if o == 0 {
		c = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad != 0 {
		goto j
	}
	b = o
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aR == 0 {
		c = g
		goto a
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	c = -125
a:
	m.G0 = n + 240
	if 0 <= c {
		goto l
	}
	if c == -112 {
		Y = ac
		goto d
	}
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	Fn14960(m, 8978009, 1132, 8947699)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	X = 0
	Fn14961(m, 32, X-c, X, X)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	Y = ac
d:
	return Y
g:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	Fn14960(m, 8978009, 1120, 8947699)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aa = 0
	Fn14961(m, 32, 125, aa, aa)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		return -1
	}
b:
	return 0
h:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	Fn14960(m, 8978009, 1125, 8947699)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	ab = 0
	Fn14961(m, 32, 786704, ab, ab)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	return -1
i:
	c = -120
	goto a
j:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	if ae == 0 {
		c = g
		goto a
	}
	b = ae
	goto k
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = af
	p = ag
	q = 240
	B = n
	C = Z
	D = aT
m:
	ah = D - p
	if uint32(ah) < uint32(h) {
		goto n
	}
	r = h
o:
	if r != 0 {
		goto p
	}
	H = p
	I = C
	J = D
q:
	if I != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aU | 9
	c = -112
	goto a
n:
	r = ah
	goto o
p:
	if uint32(r) < uint32(q) {
		goto s
	}
	e = q
t:
	if e != 0 {
		goto u
	}
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e) <= uint32(s-E) {
		goto w
	}
	ak = h
	G = E
x:
	al = e + C
	am = q - e
	if am != 0 {
		h = ak
		p = G
		q = am
		B = e + B
		C = al
		D = s
		goto m
	}
	H = G
	I = al
	J = s
	goto q
s:
	e = r
	goto t
u:
	base.MemoryCopy(m, B, p+aS, e)
	goto v
w:
	ai = h - e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = e + E
	if aj != s {
		goto y
	}
	F = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ak = ai
	G = F
	goto x
y:
	F = aj
	goto z
A:
	an = 0
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(t) < uint32(l2) {
		goto B
	}
	if uint32(t) <= uint32(l2) {
		f = l2
		i = an
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if aV&1 != 0 {
		goto C
	}
	f = l2
	i = t - l2
e:
	if f != 0 {
		goto D
	}
	ay = H
	T = J
E:
	if i != 0 {
		goto F
	}
G:
	c = f
	goto a
r:
	if I == 240 {
		goto A
	}
	c = -124
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	c = -112
	goto a
B:
	f = t
	i = an
	goto e
D:
	u = f
	j = H
	K = 0
	k = J
	v = l1
H:
	ao = k - j
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ao) < uint32(L) {
		goto I
	}
	w = L
J:
	if w != 0 {
		goto K
	}
	av = j
	aw = K
	ax = k
L:
	if f != aw {
		c = g
		goto a
	}
	ay = av
	T = ax
	goto E
I:
	w = ao
	goto J
K:
	if uint32(w) < uint32(u) {
		goto M
	}
	d = u
N:
	if v != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L - d
	ar = d + j
	if ar != k {
		goto P
	}
	Q = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = Q
	S = k
	as = 0
R:
	at = d + K
	au = u - d
	if au != 0 {
		u = au
		j = R
		K = at
		k = S
		v = as
		goto H
	}
	av = R
	aw = at
	ax = S
	goto L
M:
	d = w
	goto N
O:
	if d != 0 {
		goto S
	}
T:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(N-x) < uint32(d) {
		P = x
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ap) < uint32(d) {
		P = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap - d
	aq = d + x
	if aq != N {
		goto U
	}
	O = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	P = O
f:
	R = P
	S = N
	as = d + v
	goto R
S:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, v, aW+j, d)
	goto T
U:
	O = aq
	goto V
P:
	Q = ar
	goto Q
F:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = i
	z = aX
	U = ay
	V = 0
W:
	az = T - U
	if uint32(az) < uint32(z) {
		goto X
	}
	A = z
Y:
	if A != 0 {
		goto Z
	}
	aE = V
aa:
	if aE != i {
		c = g
		goto a
	}
	goto G
X:
	A = az
	goto Y
Z:
	if uint32(A) < uint32(y) {
		goto ab
	}
	l = y
ac:
	aA = z - l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	aB = U + l
	if aB != T {
		goto ad
	}
	W = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	aC = l + V
	aD = y - l
	if aD != 0 {
		y = aD
		z = aA
		U = W
		V = aC
		goto W
	}
	aE = aC
	goto aa
ab:
	l = A
	goto ac
ad:
	W = aB
	goto ae
l:
	Y = c
	goto d
}
func Fn14412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var jC, jD, a4, a5, ad, u, o, a6, jE, dZ, jF, jG, x, Q, ae, a7 int32
	var a8, af, jH, jI, a9, jJ, jK, ba, jL, jM, bb, d0, jN, jO, d1, y int32
	var i, p, d2, bc, d3, jP, d4, d5, bd, d6, jQ, d7, ag, d8, d9, ea int32
	var eb, ec, be, bf, ed, ee, ef, eg, eh, ei, ah, ai, j, q, ej, bg int32
	var ek, jR, el, em, bh, en, jS, eo, aj, ep, eq, er, es, et, bi, bj int32
	var eu, ev, ew, ex, ey, ez, ak, al, am, g, eA, h, b, eB, eC, eD int32
	var bk, bl, eE, eF, bm, bn, bo, eG, eH, bp, bq, br, bs, eI, eJ, bt int32
	var bu, bv, bw, bx, eK, eL, by, bz, bA, bB, bC, bD, eM, eN, bE, bF int32
	var bG, bH, bI, bJ, bK, eO, eP, bL, bM, bN, bO, bP, bQ, eQ, eR, bR int32
	var bS, bT, bU, bV, eS, eT, bW, bX, bY, bZ, eU, eV, b0, b1, b2, eW int32
	var eX, b3, b4, eY, eZ, b5, e0, e1, e2, e3, b6, b7, e4, e5, b8, b9 int32
	var ca, e6, e7, cb, cc, cd, ce, e8, e9, cf, cg, ch, ci, cj, fa, fb int32
	var ck, cl, cm, cn, co, cp, fc, fd, cq, cr, cs, ct, cu, cv, cw, fe int32
	var ff, cx, cy, cz, cA, cB, cC, fg, fh, cD, cE, cF, cG, cH, fi, fj int32
	var cI, cJ, cK, cL, fk, fl, cM, cN, cO, fm, fn, cP, cQ, fo, fp, cR int32
	var fq, z, an, v, r, cS, jT, fr, jU, jV, A, R, ao, cT, cU, ap int32
	var jW, jX, cV, jY, jZ, cW, j0, j1, cX, fs, j2, j3, ft, fu, fv, cY int32
	var aq, B, ar, n, fw, fx, fy, k, fz, fA, fB, as, w, s, cZ, j4 int32
	var fC, j5, j6, C, S, at, c0, c1, au, j7, j8, c2, j9, ka, c3, kb int32
	var kc, c4, fD, kd, ke, fE, l, fF, t, fG, fH, D, E, F, fI, T int32
	var c5, c6, c7, fJ, fK, fL, av, c8, c9, da, db, U, fM, aw, dc, fN int32
	var fO, V, ax, ay, az, aA, dd, de, fP, df, dg, G, H, I, fQ, dh int32
	var fR, fS, fT, fU, aB, fV, di, fW, dj, fX, dk, fY, dl, fZ, dm, f0 int32
	var dn, do, f1, f2, f3, aC, aD, aE, aF, W, aG, f4, f5, f6, dp, f7 int32
	var f8, f9, dq, ga, aH, aI, aJ, dr, gb, gc, gd, ge, ds, gf, gg, gh int32
	var gi, gj, dt, gk, du, gl, gm, J, K, L, gn, X, dv, dw, dx, gp int32
	var gq, gr, aK, dy, dz, dA, dB, Y, gs, aL, dC, gt, gu, Z, aM, aN int32
	var aO, aP, dD, dE, gv, gw, gx, gy, aQ, gz, gA, N, O, P, gB, aa int32
	var dF, dG, dH, gC, gD, gE, aR, dI, dJ, dK, dL, ab, gF, aS, dM, gG int32
	var gH, ac, aT, aU, aV, aW, dN, dO, gI, gJ, gK, dP, gL, gM, aX, kf int32
	var gN, kg int32
	var kh, ki, gO, kj, kk, kl, km, c, gP, e, gQ, kn, ko, kp, kq, kr int64
	var ks, gR, gS, gT, kt, ku, kv, kw, kx, ky, kz, kA, gU, gV, gW, gX int64
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, gY, gZ, g0, g1, g2, kL int64
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, g3, g4, g5, g6, g7 int64
	var g8, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, g9 int64
	var ha, hb, hc, hd, he, hf, lb, lc, ld, le, lf, lg, lh, li, lj, lk int64
	var ll, lm, ln, lo, lp, lq, hg, hh, hi, hj, hk, hl, hm, hn, lr, ls int64
	var lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, ho, hp, hq, hr int64
	var hs, ht, hu, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, hv int64
	var hw, hx, hy, hz, hA, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l7, hB int64
	var hC, hD, hE, hF, l8, l9, ma, mb, mc, md, me, mf, hG, hH, hI, hJ int64
	var mg, mh, mi, mj, mk, ml, hK, hL, hM, mm, mn, mo, mp, hN, hO, mq int64
	var mr, hP, ms, mt, hQ, mu, mv, mw, mx, d, hR, f, hS, my, mz, mA int64
	var mB, mC, mD, hT, hU, hV, mE, mF, mG, mH, mI, mJ, mK, mL, hW, hX int64
	var hY, hZ, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, h0, h1, h2, h3 int64
	var h4, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, h5, h6, h7 int64
	var h8, h9, ia, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int64
	var nl, ib, ic, id, ie, ig, ih, ii, nm, nn, no, np, nq, nr, ns, nt int64
	var nu, nv, nw, nx, ny, nz, nA, nB, ij, ik, il, im, in, io, ip, iq int64
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, ir, is int64
	var it, iu, iv, iw, ix, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0 int64
	var n1, iy, iz, iA, iB, iC, iD, n2, n3, n4, n5, n6, n7, n8, n9, oa int64
	var ob, iE, iF, iG, iH, iI, oc, od, oe, of, og, oh, oi, oj, iJ, iK int64
	var iL, iM, ok, ol, om, on, oo, op, iN, iO, iP, oq, or, os, ot, iQ int64
	var iR, ou, ov, iS, iT, iU, ow, ox, iV, oy, oz, aY, iW, oA, oB, iX int64
	var oC, oD, iY, dQ, iZ, i0, oE, oF, i1, dR, i2, oG, oH, i3, oI, oJ int64
	var aZ, i4, oK, oL, i5, oM, oN, i6, i7, dS, i8, i9, oO, oP, ja, oQ int64
	var oR, a0, jb, oS, oT, jc, oU, oV, jd, dT, je, jf, oW, oX, jg, dU int64
	var jh, oY, oZ, ji, o0, o1, a1, jj, o2, o3, jk, o4, o5, jl, jm, dV int64
	var jn, jo, o6, o7, jp, o8, o9, a2, jq, pa, pb, jr, pc, pd, js, dW int64
	var jt, ju, pe, pf, jv, dX, jw, pg, ph, jx, pi, pj, a3, jy, pk, pl int64
	var jz, pm, pn, jA, jB, dY int64
	_, _, _ = jE, jT, j4
	jC = m.G0
	m.G0 = jC - 32
	jD = m.G0
	if jD < 0 {
		goto t
	}
	if l3 <= 7 {
		goto u
	}
	d1 = 1
	y = l3 << 2
	i = l1 + y
	p = l3 - l4
	if 0 <= p {
		goto j
	}
	d2 = 2
	bc = l4<<(uint(d2)%32) - p<<(uint(d2)%32) + i - 4
	d3 = p
v:
	jP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if jP == 0 {
		goto w
	}
	ai = -1
d:
	j = l2 + y
	q = l5 - l3
	if 0 <= q {
		goto k
	}
	ej = 2
	bg = l5<<(uint(ej)%32) - q<<(uint(ej)%32) + l2 - 4
	ek = q
x:
	jR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if jR == 0 {
		goto y
	}
	al = -1
e:
	switch ai*3 + al + 4 {
	case 0:
		goto z
	case 1, 2:
		goto A
	case 3, 4, 5, 6:
		goto B
	case 7, 8:
		goto C
	default:
		am = d1
	}
f:
	g = l3 << 1
	if l3 == 8 {
		goto D
	}
	fv = 2
	cY = g << (uint(fv) % 32)
	aq = 0
	B = l6 + l3<<4
	Fn14410(m, l6+cY, l6, l6+l3<<(uint(fv)%32), l3, aq, aq, B)
	a = m.M
	Fn14410(m, l0, l1, l2, l3, aq, aq, B)
	a = m.M
	if l5 < l4 {
		goto E
	}
	ar = l5
F:
	n = int32(uint32(l3) >> 1)
	if ar == n {
		goto G
	}
	k = l0 + cY
	if n < ar {
		goto H
	}
	fB = l3 << 3
	if fB != 0 {
		goto I
	}
J:
	if 15 < l4 {
		goto l
	}
	if 16 <= l5 {
		goto l
	}
	if l5 <= l4 {
		goto K
	}
	as = l4
	w = j
	s = l5
	cZ = i
L:
	if as <= 0 {
		goto M
	}
	fC = k + s<<2
	j5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	j6 = Fn14322(m, k, w, s, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC))) = j6
	if as == 1 {
		goto a
	}
	C = as
	S = 0
N:
	at = S + fC
	c0 = 4
	c1 = k + S
	au = S + cZ
	j7 = *(*int32)(unsafe.Add(a, uint32(au+c0)))
	j8 = Fn14321(m, c1+c0, w, s, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at+c0))) = j8
	if C == 2 {
		goto a
	}
	c2 = 8
	j9 = *(*int32)(unsafe.Add(a, uint32(au+c2)))
	ka = Fn14321(m, c1+c2, w, s, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at+c2))) = ka
	if uint32(C) < 4 {
		goto a
	}
	c3 = 12
	kb = *(*int32)(unsafe.Add(a, uint32(au+c3)))
	kc = Fn14321(m, c1+c3, w, s, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at+c3))) = kc
	if C == 4 {
		goto a
	}
	c4 = 16
	fD = S + c4
	kd = *(*int32)(unsafe.Add(a, uint32(au+c4)))
	ke = Fn14321(m, fD+k, w, s, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at+c4))) = ke
	if 5 < uint32(C) {
		C = C - 4
		S = fD
		goto N
	}
a:
	fF = g << 2
	t = l6 + fF
	fG = l0 + fF
	iT = 0
	fH = 0
	if g <= fH {
		goto O
	}
	if 4 <= uint32(g) {
		goto P
	}
	c8 = l6
	c9 = l0
	da = fG
	db = g
	iZ = iT
Q:
	i0 = iZ
	U = fH
	fM = db
R:
	oE = int64(*(*uint32)(unsafe.Add(a, uint32(da+U))))
	oF = int64(*(*uint32)(unsafe.Add(a, uint32(c9+U))))
	i1 = oE + (i0 + oF)
	*(*uint32)(unsafe.Add(a, uint32(c8+U))) = uint32(i1)
	dR = int64(uint64(i1) >> 32)
	aw = U + 4
	dc = fM - 1
	if dc != 0 {
		i0 = dR
		U = aw
		fM = dc
		goto R
	}
	if uint32(db) < 4 {
		dS = dR
		goto m
	}
	fN = 0
	fO = fN
	i2 = dR
	V = fN
S:
	ax = V + (c8 + aw)
	ay = V + (da + aw)
	oG = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	az = V + (c9 + aw)
	oH = int64(*(*uint32)(unsafe.Add(a, uint32(az))))
	i3 = oG + (i2 + oH)
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(i3)
	aA = 4
	oI = int64(*(*uint32)(unsafe.Add(a, uint32(ay+aA))))
	oJ = int64(*(*uint32)(unsafe.Add(a, uint32(az+aA))))
	aZ = 32
	i4 = oI + (oJ + int64(uint64(i3)>>(uint(aZ)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ax+aA))) = uint32(i4)
	dd = 8
	oK = int64(*(*uint32)(unsafe.Add(a, uint32(ay+dd))))
	oL = int64(*(*uint32)(unsafe.Add(a, uint32(az+dd))))
	i5 = oK + (oL + int64(uint64(i4)>>(uint(aZ)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ax+dd))) = uint32(i5)
	de = 12
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(ay+de))))
	oN = int64(*(*uint32)(unsafe.Add(a, uint32(az+de))))
	i6 = oM + (oN + int64(uint64(i5)>>(uint(aZ)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ax+de))) = uint32(i6)
	i7 = int64(uint64(i6) >> (uint(aZ) % 64))
	fP = fO + aA
	if dc != fP {
		fO = fP
		i2 = i7
		V = V + 16
		goto S
	}
	dS = i7
m:
	df = base.I32_wrap_i64(dS)
T:
	if am == 0 {
		goto U
	}
	i8 = 0
	gm = 0
	if g <= gm {
		goto V
	}
	if 4 <= uint32(g) {
		goto W
	}
	dy = t
	dz = t
	dA = l6
	dB = g
	je = i8
X:
	jf = je
	Y = gm
	gs = dB
Y:
	oW = int64(*(*uint32)(unsafe.Add(a, uint32(dA+Y))))
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(dz+Y))))
	jg = oW + (jf + oX)
	*(*uint32)(unsafe.Add(a, uint32(dy+Y))) = uint32(jg)
	dU = int64(uint64(jg) >> 32)
	aL = Y + 4
	dC = gs - 1
	if dC != 0 {
		jf = dU
		Y = aL
		gs = dC
		goto Y
	}
	if uint32(dB) < 4 {
		dV = dU
		goto n
	}
	gt = 0
	gu = gt
	jh = dU
	Z = gt
Z:
	aM = Z + (dy + aL)
	aN = Z + (dA + aL)
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	aO = Z + (dz + aL)
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	ji = oY + (jh + oZ)
	*(*uint32)(unsafe.Add(a, uint32(aM))) = uint32(ji)
	aP = 4
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(aN+aP))))
	o1 = int64(*(*uint32)(unsafe.Add(a, uint32(aO+aP))))
	a1 = 32
	jj = o0 + (o1 + int64(uint64(ji)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aM+aP))) = uint32(jj)
	dD = 8
	o2 = int64(*(*uint32)(unsafe.Add(a, uint32(aN+dD))))
	o3 = int64(*(*uint32)(unsafe.Add(a, uint32(aO+dD))))
	jk = o2 + (o3 + int64(uint64(jj)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aM+dD))) = uint32(jk)
	dE = 12
	o4 = int64(*(*uint32)(unsafe.Add(a, uint32(aN+dE))))
	o5 = int64(*(*uint32)(unsafe.Add(a, uint32(aO+dE))))
	jl = o4 + (o5 + int64(uint64(jk)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aM+dE))) = uint32(jl)
	jm = int64(uint64(jl) >> (uint(a1) % 64))
	gv = gu + aP
	if dC != gv {
		gu = gv
		jh = jm
		Z = Z + 16
		goto Z
	}
	dV = jm
n:
	gw = base.I32_wrap_i64(dV)
aa:
	gx = gw + df
ab:
	gy = 2
	aQ = l0 + l3<<(uint(gy)%32)
	gz = l6 + g<<(uint(gy)%32)
	jn = 0
	gA = 0
	if g <= gA {
		goto ac
	}
	if 4 <= uint32(g) {
		goto ad
	}
	dI = aQ
	dJ = aQ
	dK = gz
	dL = g
	jt = jn
ae:
	ju = jt
	ab = gA
	gF = dL
af:
	pe = int64(*(*uint32)(unsafe.Add(a, uint32(dK+ab))))
	pf = int64(*(*uint32)(unsafe.Add(a, uint32(dJ+ab))))
	jv = pe + (ju + pf)
	*(*uint32)(unsafe.Add(a, uint32(dI+ab))) = uint32(jv)
	dX = int64(uint64(jv) >> 32)
	aS = ab + 4
	dM = gF - 1
	if dM != 0 {
		ju = dX
		ab = aS
		gF = dM
		goto af
	}
	if uint32(dL) < 4 {
		dY = dX
		goto o
	}
	gG = 0
	gH = gG
	jw = dX
	ac = gG
ag:
	aT = ac + (dI + aS)
	aU = ac + (dK + aS)
	pg = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	aV = ac + (dJ + aS)
	ph = int64(*(*uint32)(unsafe.Add(a, uint32(aV))))
	jx = pg + (jw + ph)
	*(*uint32)(unsafe.Add(a, uint32(aT))) = uint32(jx)
	aW = 4
	pi = int64(*(*uint32)(unsafe.Add(a, uint32(aU+aW))))
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(aV+aW))))
	a3 = 32
	jy = pi + (pj + int64(uint64(jx)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aT+aW))) = uint32(jy)
	dN = 8
	pk = int64(*(*uint32)(unsafe.Add(a, uint32(aU+dN))))
	pl = int64(*(*uint32)(unsafe.Add(a, uint32(aV+dN))))
	jz = pk + (pl + int64(uint64(jy)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aT+dN))) = uint32(jz)
	dO = 12
	pm = int64(*(*uint32)(unsafe.Add(a, uint32(aU+dO))))
	pn = int64(*(*uint32)(unsafe.Add(a, uint32(aV+dO))))
	jA = pm + (pn + int64(uint64(jz)>>(uint(a3)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aT+dO))) = uint32(jA)
	jB = int64(uint64(jA) >> (uint(a3) % 64))
	gI = gH + aW
	if dM != gI {
		gH = gI
		jw = jB
		ac = ac + 16
		goto ag
	}
	dY = jB
o:
	gJ = base.I32_wrap_i64(dY)
ah:
	gK = gJ + gx
	if gK == 0 {
		goto g
	}
	dP = l0 + l3*12
	gL = *(*int32)(unsafe.Add(a, uint32(dP)))
	gM = gL + gK
	*(*int32)(unsafe.Add(a, uint32(dP))) = gM
	if uint32(gL) <= uint32(gM) {
		goto g
	}
	aX = dP + 4
ai:
	kf = *(*int32)(unsafe.Add(a, uint32(aX)))
	gN = kf + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gN
	if gN == 0 {
		aX = aX + 4
		goto ai
	}
g:
	kg = m.G0
	m.G0 = kg + 32
	return
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a4 = l3 + l4
	a5 = l3 + l5
	if a5 <= a4 {
		goto aj
	}
	ad = a4
	u = l2
	o = a5
	a6 = l1
ak:
	if ad <= 0 {
		goto al
	}
	dZ = l0 + o<<2
	jF = *(*int32)(unsafe.Add(a, uint32(a6)))
	jG = Fn14322(m, l0, u, o, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ))) = jG
	if ad == 1 {
		goto b
	}
	x = ad
	Q = 0
am:
	ae = Q + dZ
	a7 = 4
	a8 = l0 + Q
	af = Q + a6
	jH = *(*int32)(unsafe.Add(a, uint32(af+a7)))
	jI = Fn14321(m, a8+a7, u, o, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae+a7))) = jI
	if x == 2 {
		goto b
	}
	a9 = 8
	jJ = *(*int32)(unsafe.Add(a, uint32(af+a9)))
	jK = Fn14321(m, a8+a9, u, o, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae+a9))) = jK
	if uint32(x) < 4 {
		goto b
	}
	ba = 12
	jL = *(*int32)(unsafe.Add(a, uint32(af+ba)))
	jM = Fn14321(m, a8+ba, u, o, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae+ba))) = jM
	if x == 4 {
		goto b
	}
	bb = 16
	d0 = Q + bb
	jN = *(*int32)(unsafe.Add(a, uint32(af+bb)))
	jO = Fn14321(m, d0+l0, u, o, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae+bb))) = jO
	if 5 < uint32(x) {
		x = x - 4
		Q = d0
		goto am
	}
b:
	goto g
aj:
	ad = a5
	u = l1
	o = a4
	a6 = l2
	goto ak
al:
	jE = Fn14322(m, l0, u, o, 0)
	a = m.M
	goto b
p:
	am = d1
	goto f
C:
	Fn14409(m, l6, l1, i, l4, p)
	a = m.M
	Fn14409(m, l6+y, j, l2, l5, q)
	a = m.M
	goto p
B:
	Fn14409(m, l6, l1, i, l4, p)
	a = m.M
	Fn14409(m, l6+y, l2, j, l5, l3-l5)
	a = m.M
	am = 0
	goto f
A:
	Fn14409(m, l6, i, l1, l4, l4-l3)
	a = m.M
	Fn14409(m, l6+y, j, l2, l5, q)
	a = m.M
	am = 0
	goto f
z:
	Fn14409(m, l6, i, l1, l4, l4-l3)
	a = m.M
	Fn14409(m, l6+y, l2, j, l5, l3-l5)
	a = m.M
	goto p
j:
	if p <= 0 {
		goto q
	}
	d5 = 2
	bd = p<<(uint(d5)%32) + l4<<(uint(d5)%32) + l1 - 4
	d6 = p + 1
an:
	jQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if jQ == 0 {
		goto ao
	}
	ai = 1
	goto d
w:
	d4 = d3 + 1
	if d4 != 0 {
		bc = bc - 4
		d3 = d4
		goto v
	}
	goto j
q:
	ag = 0
	if l4 == ag {
		ah = ag
		goto h
	}
	d8 = (l4 - 1) << 2
	d9 = *(*int32)(unsafe.Add(a, uint32(l1+d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(i+d8)))
	if d9 != ea {
		goto ap
	}
	if l4 < 2 {
		ah = ag
		goto h
	}
	ec = l4<<2 - 8
	be = l1 + ec
	bf = i + ec
	ed = l4 - 1
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(be)))
	ef = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ee == ef {
		goto ar
	}
	if uint32(ef) < uint32(ee) {
		goto as
	}
	ei = -1
at:
	ah = ei
h:
	ai = ah
	goto d
ao:
	d7 = d6 - 1
	if 2 <= d7 {
		bd = bd - 4
		d6 = d7
		goto an
	}
	goto q
ap:
	if uint32(ea) < uint32(d9) {
		goto au
	}
	eb = -1
av:
	ai = eb
	goto d
au:
	eb = 1
	goto av
ar:
	eg = 4
	eh = ed - 1
	if 0 < eh {
		be = be - eg
		bf = bf - eg
		ed = eh
		goto aq
	}
	ah = ag
	goto h
as:
	ei = 1
	goto at
k:
	if q <= 0 {
		goto r
	}
	em = 2
	bh = q<<(uint(em)%32) + l5<<(uint(em)%32) + j - 4
	en = q + 1
aw:
	jS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if jS == 0 {
		goto ax
	}
	al = 1
	goto e
y:
	el = ek + 1
	if el != 0 {
		bg = bg - 4
		ek = el
		goto x
	}
	goto k
r:
	aj = 0
	if l5 == aj {
		ak = aj
		goto i
	}
	ep = (l5 - 1) << 2
	eq = *(*int32)(unsafe.Add(a, uint32(j+ep)))
	er = *(*int32)(unsafe.Add(a, uint32(l2+ep)))
	if eq != er {
		goto ay
	}
	if l5 < 2 {
		ak = aj
		goto i
	}
	et = l5<<2 - 8
	bi = j + et
	bj = l2 + et
	eu = l5 - 1
az:
	ev = *(*int32)(unsafe.Add(a, uint32(bi)))
	ew = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ev == ew {
		goto aA
	}
	if uint32(ew) < uint32(ev) {
		goto aB
	}
	ez = -1
aC:
	ak = ez
i:
	al = ak
	goto e
ax:
	eo = en - 1
	if 2 <= eo {
		bh = bh - 4
		en = eo
		goto aw
	}
	goto r
ay:
	if uint32(er) < uint32(eq) {
		goto aD
	}
	es = -1
aE:
	al = es
	goto e
aD:
	es = 1
	goto aE
aA:
	ex = 4
	ey = eu - 1
	if 0 < ey {
		bi = bi - ex
		bj = bj - ex
		eu = ey
		goto az
	}
	ak = aj
	goto i
aB:
	ez = 1
	goto aC
D:
	eA = g << 2
	h = l6 + eA
	b = l6 + 32
	kh = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	gO = kh * ki
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(gO)
	kj = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	kk = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	kl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	km = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	c = 32
	gP = kl*km + int64(uint64(gO)>>(uint(c)%64))
	e = 4294967295
	gQ = kj*kk + gP&e
	*(*uint32)(unsafe.Add(a, uint32(h)+4)) = uint32(gQ)
	kn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	ko = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	kq = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	eB = base.I32_wrap_i64(int64(uint64(gQ) >> (uint(c) % 64)))
	eC = eB + base.I32_wrap_i64(int64(uint64(gP)>>(uint(c)%64)))
	kr = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	ks = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	gR = base.I64_extend_i32_u(eC) + kr*ks
	gS = kp*kq + gR&e
	gT = kn*ko + gS&e
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(gT)
	kt = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	ku = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	kv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	kw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	kx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	ky = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	eD = base.I32_wrap_i64(int64(uint64(gR) >> (uint(c) % 64)))
	bk = eD + base.B2i32(uint32(eC) < uint32(eB))
	bl = bk + base.I32_wrap_i64(int64(uint64(gS)>>(uint(c)%64)))
	eE = bl + base.I32_wrap_i64(int64(uint64(gT)>>(uint(c)%64)))
	kz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	kA = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	gU = base.I64_extend_i32_u(eE) + kz*kA
	gV = kx*ky + gU&e
	gW = kv*kw + gV&e
	gX = kt*ku + gW&e
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(gX)
	kB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	kE = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	kF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	kG = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	eF = base.B2i32(uint32(bk) < uint32(eD)) + base.B2i32(uint32(bl) < uint32(bk)) + base.B2i32(uint32(eE) < uint32(bl))
	bm = eF + base.I32_wrap_i64(int64(uint64(gU)>>(uint(c)%64)))
	bn = bm + base.I32_wrap_i64(int64(uint64(gV)>>(uint(c)%64)))
	bo = bn + base.I32_wrap_i64(int64(uint64(gW)>>(uint(c)%64)))
	eG = bo + base.I32_wrap_i64(int64(uint64(gX)>>(uint(c)%64)))
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	gY = base.I64_extend_i32_u(eG) + kJ*kK
	gZ = kH*kI + gY&e
	g0 = kF*kG + gZ&e
	g1 = kD*kE + g0&e
	g2 = kB*kC + g1&e
	*(*uint32)(unsafe.Add(a, uint32(h)+16)) = uint32(g2)
	kL = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	kN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	kQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	kS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	kT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	kU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	eH = base.B2i32(uint32(bm) < uint32(eF)) + base.B2i32(uint32(bn) < uint32(bm)) + base.B2i32(uint32(bo) < uint32(bn)) + base.B2i32(uint32(eG) < uint32(bo))
	bp = eH + base.I32_wrap_i64(int64(uint64(gY)>>(uint(c)%64)))
	bq = bp + base.I32_wrap_i64(int64(uint64(gZ)>>(uint(c)%64)))
	br = bq + base.I32_wrap_i64(int64(uint64(g0)>>(uint(c)%64)))
	bs = br + base.I32_wrap_i64(int64(uint64(g1)>>(uint(c)%64)))
	eI = bs + base.I32_wrap_i64(int64(uint64(g2)>>(uint(c)%64)))
	kV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	g3 = base.I64_extend_i32_u(eI) + kV*kW
	g4 = kT*kU + g3&e
	g5 = kR*kS + g4&e
	g6 = kP*kQ + g5&e
	g7 = kN*kO + g6&e
	g8 = kL*kM + g7&e
	*(*uint32)(unsafe.Add(a, uint32(h)+20)) = uint32(g8)
	kX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	kY = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	kZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	k0 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	k1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	k2 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	k3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	k4 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	k6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	k7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	k8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	eJ = base.B2i32(uint32(bp) < uint32(eH)) + base.B2i32(uint32(bq) < uint32(bp)) + base.B2i32(uint32(br) < uint32(bq)) + base.B2i32(uint32(bs) < uint32(br)) + base.B2i32(uint32(eI) < uint32(bs))
	bt = eJ + base.I32_wrap_i64(int64(uint64(g3)>>(uint(c)%64)))
	bu = bt + base.I32_wrap_i64(int64(uint64(g4)>>(uint(c)%64)))
	bv = bu + base.I32_wrap_i64(int64(uint64(g5)>>(uint(c)%64)))
	bw = bv + base.I32_wrap_i64(int64(uint64(g6)>>(uint(c)%64)))
	bx = bw + base.I32_wrap_i64(int64(uint64(g7)>>(uint(c)%64)))
	eK = bx + base.I32_wrap_i64(int64(uint64(g8)>>(uint(c)%64)))
	k9 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	la = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	g9 = base.I64_extend_i32_u(eK) + k9*la
	ha = k7*k8 + g9&e
	hb = k5*k6 + ha&e
	hc = k3*k4 + hb&e
	hd = k1*k2 + hc&e
	he = kZ*k0 + hd&e
	hf = kX*kY + he&e
	*(*uint32)(unsafe.Add(a, uint32(h)+24)) = uint32(hf)
	lb = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	ld = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	le = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	lh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	li = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	lj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	lk = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	ll = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	lm = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	ln = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	lo = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	eL = base.B2i32(uint32(bt) < uint32(eJ)) + base.B2i32(uint32(bu) < uint32(bt)) + base.B2i32(uint32(bv) < uint32(bu)) + base.B2i32(uint32(bw) < uint32(bv)) + base.B2i32(uint32(bx) < uint32(bw)) + base.B2i32(uint32(eK) < uint32(bx))
	by = eL + base.I32_wrap_i64(int64(uint64(g9)>>(uint(c)%64)))
	bz = by + base.I32_wrap_i64(int64(uint64(ha)>>(uint(c)%64)))
	bA = bz + base.I32_wrap_i64(int64(uint64(hb)>>(uint(c)%64)))
	bB = bA + base.I32_wrap_i64(int64(uint64(hc)>>(uint(c)%64)))
	bC = bB + base.I32_wrap_i64(int64(uint64(hd)>>(uint(c)%64)))
	bD = bC + base.I32_wrap_i64(int64(uint64(he)>>(uint(c)%64)))
	eM = bD + base.I32_wrap_i64(int64(uint64(hf)>>(uint(c)%64)))
	lp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	lq = int64(*(*uint32)(unsafe.Add(a, uint32(l6))))
	hg = base.I64_extend_i32_u(eM) + lp*lq
	hh = ln*lo + hg&e
	hi = ll*lm + hh&e
	hj = lj*lk + hi&e
	hk = lh*li + hj&e
	hl = lf*lg + hk&e
	hm = ld*le + hl&e
	hn = lb*lc + hm&e
	*(*uint32)(unsafe.Add(a, uint32(h)+28)) = uint32(hn)
	lr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	ls = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+4)))
	lt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	lv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	lw = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	lx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ly = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	lA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	lB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lC = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	eN = base.B2i32(uint32(by) < uint32(eL)) + base.B2i32(uint32(bz) < uint32(by)) + base.B2i32(uint32(bA) < uint32(bz)) + base.B2i32(uint32(bB) < uint32(bA)) + base.B2i32(uint32(bC) < uint32(bB)) + base.B2i32(uint32(bD) < uint32(bC)) + base.B2i32(uint32(eM) < uint32(bD))
	bE = eN + base.I32_wrap_i64(int64(uint64(hg)>>(uint(c)%64)))
	bF = bE + base.I32_wrap_i64(int64(uint64(hh)>>(uint(c)%64)))
	bG = bF + base.I32_wrap_i64(int64(uint64(hi)>>(uint(c)%64)))
	bH = bG + base.I32_wrap_i64(int64(uint64(hj)>>(uint(c)%64)))
	bI = bH + base.I32_wrap_i64(int64(uint64(hk)>>(uint(c)%64)))
	bJ = bI + base.I32_wrap_i64(int64(uint64(hl)>>(uint(c)%64)))
	bK = bJ + base.I32_wrap_i64(int64(uint64(hm)>>(uint(c)%64)))
	eO = bK + base.I32_wrap_i64(int64(uint64(hn)>>(uint(c)%64)))
	lD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	lE = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	ho = base.I64_extend_i32_u(eO) + lD*lE
	hp = lB*lC + ho&e
	hq = lz*lA + hp&e
	hr = lx*ly + hq&e
	hs = lv*lw + hr&e
	ht = lt*lu + hs&e
	hu = lr*ls + ht&e
	*(*uint32)(unsafe.Add(a, uint32(h)+32)) = uint32(hu)
	lF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	lG = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	lH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	lI = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	lK = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	lL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	lM = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	lN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	lO = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	eP = base.B2i32(uint32(bE) < uint32(eN)) + base.B2i32(uint32(bF) < uint32(bE)) + base.B2i32(uint32(bG) < uint32(bF)) + base.B2i32(uint32(bH) < uint32(bG)) + base.B2i32(uint32(bI) < uint32(bH)) + base.B2i32(uint32(bJ) < uint32(bI)) + base.B2i32(uint32(bK) < uint32(bJ)) + base.B2i32(uint32(eO) < uint32(bK))
	bL = eP + base.I32_wrap_i64(int64(uint64(ho)>>(uint(c)%64)))
	bM = bL + base.I32_wrap_i64(int64(uint64(hp)>>(uint(c)%64)))
	bN = bM + base.I32_wrap_i64(int64(uint64(hq)>>(uint(c)%64)))
	bO = bN + base.I32_wrap_i64(int64(uint64(hr)>>(uint(c)%64)))
	bP = bO + base.I32_wrap_i64(int64(uint64(hs)>>(uint(c)%64)))
	bQ = bP + base.I32_wrap_i64(int64(uint64(ht)>>(uint(c)%64)))
	eQ = bQ + base.I32_wrap_i64(int64(uint64(hu)>>(uint(c)%64)))
	lP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	lQ = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	hv = base.I64_extend_i32_u(eQ) + lP*lQ
	hw = lN*lO + hv&e
	hx = lL*lM + hw&e
	hy = lJ*lK + hx&e
	hz = lH*lI + hy&e
	hA = lF*lG + hz&e
	*(*uint32)(unsafe.Add(a, uint32(h)+36)) = uint32(hA)
	lR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	lS = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+12)))
	lT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	lU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	lV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	lW = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	lX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	lY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	eR = base.B2i32(uint32(bL) < uint32(eP)) + base.B2i32(uint32(bM) < uint32(bL)) + base.B2i32(uint32(bN) < uint32(bM)) + base.B2i32(uint32(bO) < uint32(bN)) + base.B2i32(uint32(bP) < uint32(bO)) + base.B2i32(uint32(bQ) < uint32(bP)) + base.B2i32(uint32(eQ) < uint32(bQ))
	bR = eR + base.I32_wrap_i64(int64(uint64(hv)>>(uint(c)%64)))
	bS = bR + base.I32_wrap_i64(int64(uint64(hw)>>(uint(c)%64)))
	bT = bS + base.I32_wrap_i64(int64(uint64(hx)>>(uint(c)%64)))
	bU = bT + base.I32_wrap_i64(int64(uint64(hy)>>(uint(c)%64)))
	bV = bU + base.I32_wrap_i64(int64(uint64(hz)>>(uint(c)%64)))
	eS = bV + base.I32_wrap_i64(int64(uint64(hA)>>(uint(c)%64)))
	lZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	l7 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	hB = base.I64_extend_i32_u(eS) + lZ*l7
	hC = lX*lY + hB&e
	hD = lV*lW + hC&e
	hE = lT*lU + hD&e
	hF = lR*lS + hE&e
	*(*uint32)(unsafe.Add(a, uint32(h)+40)) = uint32(hF)
	l8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	l9 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	ma = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	mb = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	mc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	md = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	eT = base.B2i32(uint32(bR) < uint32(eR)) + base.B2i32(uint32(bS) < uint32(bR)) + base.B2i32(uint32(bT) < uint32(bS)) + base.B2i32(uint32(bU) < uint32(bT)) + base.B2i32(uint32(bV) < uint32(bU)) + base.B2i32(uint32(eS) < uint32(bV))
	bW = eT + base.I32_wrap_i64(int64(uint64(hB)>>(uint(c)%64)))
	bX = bW + base.I32_wrap_i64(int64(uint64(hC)>>(uint(c)%64)))
	bY = bX + base.I32_wrap_i64(int64(uint64(hD)>>(uint(c)%64)))
	bZ = bY + base.I32_wrap_i64(int64(uint64(hE)>>(uint(c)%64)))
	eU = bZ + base.I32_wrap_i64(int64(uint64(hF)>>(uint(c)%64)))
	me = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	mf = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+16)))
	hG = base.I64_extend_i32_u(eU) + me*mf
	hH = mc*md + hG&e
	hI = ma*mb + hH&e
	hJ = l8*l9 + hI&e
	*(*uint32)(unsafe.Add(a, uint32(h)+44)) = uint32(hJ)
	mg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	mh = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+20)))
	mi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	mj = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	eV = base.B2i32(uint32(bW) < uint32(eT)) + base.B2i32(uint32(bX) < uint32(bW)) + base.B2i32(uint32(bY) < uint32(bX)) + base.B2i32(uint32(bZ) < uint32(bY)) + base.B2i32(uint32(eU) < uint32(bZ))
	b0 = eV + base.I32_wrap_i64(int64(uint64(hG)>>(uint(c)%64)))
	b1 = b0 + base.I32_wrap_i64(int64(uint64(hH)>>(uint(c)%64)))
	b2 = b1 + base.I32_wrap_i64(int64(uint64(hI)>>(uint(c)%64)))
	eW = b2 + base.I32_wrap_i64(int64(uint64(hJ)>>(uint(c)%64)))
	mk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	ml = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	hK = base.I64_extend_i32_u(eW) + mk*ml
	hL = mi*mj + hK&e
	hM = mg*mh + hL&e
	*(*uint32)(unsafe.Add(a, uint32(h)+48)) = uint32(hM)
	mm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	mn = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	eX = base.B2i32(uint32(b0) < uint32(eV)) + base.B2i32(uint32(b1) < uint32(b0)) + base.B2i32(uint32(b2) < uint32(b1)) + base.B2i32(uint32(eW) < uint32(b2))
	b3 = eX + base.I32_wrap_i64(int64(uint64(hK)>>(uint(c)%64)))
	b4 = b3 + base.I32_wrap_i64(int64(uint64(hL)>>(uint(c)%64)))
	eY = b4 + base.I32_wrap_i64(int64(uint64(hM)>>(uint(c)%64)))
	mo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	mp = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+24)))
	hN = base.I64_extend_i32_u(eY) + mo*mp
	hO = mm*mn + hN&e
	*(*uint32)(unsafe.Add(a, uint32(h)+52)) = uint32(hO)
	mq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	mr = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+28)))
	eZ = base.B2i32(uint32(b3) < uint32(eX)) + base.B2i32(uint32(b4) < uint32(b3)) + base.B2i32(uint32(eY) < uint32(b4))
	b5 = eZ + base.I32_wrap_i64(int64(uint64(hN)>>(uint(c)%64)))
	e0 = b5 + base.I32_wrap_i64(int64(uint64(hO)>>(uint(c)%64)))
	hP = mq*mr + base.I64_extend_i32_u(e0)
	*(*uint32)(unsafe.Add(a, uint32(h)+56)) = uint32(hP)
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = base.I32_wrap_i64(int64(uint64(hP)>>(uint(c)%64))) + (base.B2i32(uint32(b5) < uint32(eZ)) + base.B2i32(uint32(e0) < uint32(b5)))
	ms = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	mt = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	hQ = ms * mt
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(hQ)
	mu = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	mv = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	mw = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	mx = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	d = 32
	hR = mw*mx + int64(uint64(hQ)>>(uint(d)%64))
	f = 4294967295
	hS = mu*mv + hR&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(hS)
	my = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	mz = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	mA = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	mB = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	e1 = base.I32_wrap_i64(int64(uint64(hS) >> (uint(d) % 64)))
	e2 = e1 + base.I32_wrap_i64(int64(uint64(hR)>>(uint(d)%64)))
	mC = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	mD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	hT = base.I64_extend_i32_u(e2) + mC*mD
	hU = mA*mB + hT&f
	hV = my*mz + hU&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(hV)
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	e3 = base.I32_wrap_i64(int64(uint64(hT) >> (uint(d) % 64)))
	b6 = e3 + base.B2i32(uint32(e2) < uint32(e1))
	b7 = b6 + base.I32_wrap_i64(int64(uint64(hU)>>(uint(d)%64)))
	e4 = b7 + base.I32_wrap_i64(int64(uint64(hV)>>(uint(d)%64)))
	mK = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	mL = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	hW = base.I64_extend_i32_u(e4) + mK*mL
	hX = mI*mJ + hW&f
	hY = mG*mH + hX&f
	hZ = mE*mF + hY&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(hZ)
	mM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	mN = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	mO = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	mP = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	mQ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	mR = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	mS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	mT = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	e5 = base.B2i32(uint32(b6) < uint32(e3)) + base.B2i32(uint32(b7) < uint32(b6)) + base.B2i32(uint32(e4) < uint32(b7))
	b8 = e5 + base.I32_wrap_i64(int64(uint64(hW)>>(uint(d)%64)))
	b9 = b8 + base.I32_wrap_i64(int64(uint64(hX)>>(uint(d)%64)))
	ca = b9 + base.I32_wrap_i64(int64(uint64(hY)>>(uint(d)%64)))
	e6 = ca + base.I32_wrap_i64(int64(uint64(hZ)>>(uint(d)%64)))
	mU = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	mV = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	h0 = base.I64_extend_i32_u(e6) + mU*mV
	h1 = mS*mT + h0&f
	h2 = mQ*mR + h1&f
	h3 = mO*mP + h2&f
	h4 = mM*mN + h3&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(h4)
	mW = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	mX = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	mY = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	mZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	m0 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	m1 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	m2 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	m3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	m4 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	m5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	e7 = base.B2i32(uint32(b8) < uint32(e5)) + base.B2i32(uint32(b9) < uint32(b8)) + base.B2i32(uint32(ca) < uint32(b9)) + base.B2i32(uint32(e6) < uint32(ca))
	cb = e7 + base.I32_wrap_i64(int64(uint64(h0)>>(uint(d)%64)))
	cc = cb + base.I32_wrap_i64(int64(uint64(h1)>>(uint(d)%64)))
	cd = cc + base.I32_wrap_i64(int64(uint64(h2)>>(uint(d)%64)))
	ce = cd + base.I32_wrap_i64(int64(uint64(h3)>>(uint(d)%64)))
	e8 = ce + base.I32_wrap_i64(int64(uint64(h4)>>(uint(d)%64)))
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	m7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	h5 = base.I64_extend_i32_u(e8) + m6*m7
	h6 = m4*m5 + h5&f
	h7 = m2*m3 + h6&f
	h8 = m0*m1 + h7&f
	h9 = mY*mZ + h8&f
	ia = mW*mX + h9&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(ia)
	m8 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	m9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	na = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	nb = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	nc = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	nf = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	nh = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	e9 = base.B2i32(uint32(cb) < uint32(e7)) + base.B2i32(uint32(cc) < uint32(cb)) + base.B2i32(uint32(cd) < uint32(cc)) + base.B2i32(uint32(ce) < uint32(cd)) + base.B2i32(uint32(e8) < uint32(ce))
	cf = e9 + base.I32_wrap_i64(int64(uint64(h5)>>(uint(d)%64)))
	cg = cf + base.I32_wrap_i64(int64(uint64(h6)>>(uint(d)%64)))
	ch = cg + base.I32_wrap_i64(int64(uint64(h7)>>(uint(d)%64)))
	ci = ch + base.I32_wrap_i64(int64(uint64(h8)>>(uint(d)%64)))
	cj = ci + base.I32_wrap_i64(int64(uint64(h9)>>(uint(d)%64)))
	fa = cj + base.I32_wrap_i64(int64(uint64(ia)>>(uint(d)%64)))
	nk = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	nl = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	ib = base.I64_extend_i32_u(fa) + nk*nl
	ic = ni*nj + ib&f
	id = ng*nh + ic&f
	ie = ne*nf + id&f
	ig = nc*nd + ie&f
	ih = na*nb + ig&f
	ii = m8*m9 + ih&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(ii)
	nm = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	nn = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	no = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	np = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	nq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	nr = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	ns = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	nt = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	nu = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	nv = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	nx = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fb = base.B2i32(uint32(cf) < uint32(e9)) + base.B2i32(uint32(cg) < uint32(cf)) + base.B2i32(uint32(ch) < uint32(cg)) + base.B2i32(uint32(ci) < uint32(ch)) + base.B2i32(uint32(cj) < uint32(ci)) + base.B2i32(uint32(fa) < uint32(cj))
	ck = fb + base.I32_wrap_i64(int64(uint64(ib)>>(uint(d)%64)))
	cl = ck + base.I32_wrap_i64(int64(uint64(ic)>>(uint(d)%64)))
	cm = cl + base.I32_wrap_i64(int64(uint64(id)>>(uint(d)%64)))
	cn = cm + base.I32_wrap_i64(int64(uint64(ie)>>(uint(d)%64)))
	co = cn + base.I32_wrap_i64(int64(uint64(ig)>>(uint(d)%64)))
	cp = co + base.I32_wrap_i64(int64(uint64(ih)>>(uint(d)%64)))
	fc = cp + base.I32_wrap_i64(int64(uint64(ii)>>(uint(d)%64)))
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ij = base.I64_extend_i32_u(fc) + nA*nB
	ik = ny*nz + ij&f
	il = nw*nx + ik&f
	im = nu*nv + il&f
	in = ns*nt + im&f
	io = nq*nr + in&f
	ip = no*np + io&f
	iq = nm*nn + ip&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(iq)
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	nD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	nF = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	nG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	nJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	nL = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	nM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	nN = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fd = base.B2i32(uint32(ck) < uint32(fb)) + base.B2i32(uint32(cl) < uint32(ck)) + base.B2i32(uint32(cm) < uint32(cl)) + base.B2i32(uint32(cn) < uint32(cm)) + base.B2i32(uint32(co) < uint32(cn)) + base.B2i32(uint32(cp) < uint32(co)) + base.B2i32(uint32(fc) < uint32(cp))
	cq = fd + base.I32_wrap_i64(int64(uint64(ij)>>(uint(d)%64)))
	cr = cq + base.I32_wrap_i64(int64(uint64(ik)>>(uint(d)%64)))
	cs = cr + base.I32_wrap_i64(int64(uint64(il)>>(uint(d)%64)))
	ct = cs + base.I32_wrap_i64(int64(uint64(im)>>(uint(d)%64)))
	cu = ct + base.I32_wrap_i64(int64(uint64(in)>>(uint(d)%64)))
	cv = cu + base.I32_wrap_i64(int64(uint64(io)>>(uint(d)%64)))
	cw = cv + base.I32_wrap_i64(int64(uint64(ip)>>(uint(d)%64)))
	fe = cw + base.I32_wrap_i64(int64(uint64(iq)>>(uint(d)%64)))
	nO = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	nP = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	ir = base.I64_extend_i32_u(fe) + nO*nP
	is = nM*nN + ir&f
	it = nK*nL + is&f
	iu = nI*nJ + it&f
	iv = nG*nH + iu&f
	iw = nE*nF + iv&f
	ix = nC*nD + iw&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(ix)
	nQ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	nR = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	nS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	nT = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	nU = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	nV = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	nW = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	nX = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	nY = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	nZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	ff = base.B2i32(uint32(cq) < uint32(fd)) + base.B2i32(uint32(cr) < uint32(cq)) + base.B2i32(uint32(cs) < uint32(cr)) + base.B2i32(uint32(ct) < uint32(cs)) + base.B2i32(uint32(cu) < uint32(ct)) + base.B2i32(uint32(cv) < uint32(cu)) + base.B2i32(uint32(cw) < uint32(cv)) + base.B2i32(uint32(fe) < uint32(cw))
	cx = ff + base.I32_wrap_i64(int64(uint64(ir)>>(uint(d)%64)))
	cy = cx + base.I32_wrap_i64(int64(uint64(is)>>(uint(d)%64)))
	cz = cy + base.I32_wrap_i64(int64(uint64(it)>>(uint(d)%64)))
	cA = cz + base.I32_wrap_i64(int64(uint64(iu)>>(uint(d)%64)))
	cB = cA + base.I32_wrap_i64(int64(uint64(iv)>>(uint(d)%64)))
	cC = cB + base.I32_wrap_i64(int64(uint64(iw)>>(uint(d)%64)))
	fg = cC + base.I32_wrap_i64(int64(uint64(ix)>>(uint(d)%64)))
	n0 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	n1 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	iy = base.I64_extend_i32_u(fg) + n0*n1
	iz = nY*nZ + iy&f
	iA = nW*nX + iz&f
	iB = nU*nV + iA&f
	iC = nS*nT + iB&f
	iD = nQ*nR + iC&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(iD)
	n2 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	n4 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	n5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	n6 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	n7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	n8 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	n9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fh = base.B2i32(uint32(cx) < uint32(ff)) + base.B2i32(uint32(cy) < uint32(cx)) + base.B2i32(uint32(cz) < uint32(cy)) + base.B2i32(uint32(cA) < uint32(cz)) + base.B2i32(uint32(cB) < uint32(cA)) + base.B2i32(uint32(cC) < uint32(cB)) + base.B2i32(uint32(fg) < uint32(cC))
	cD = fh + base.I32_wrap_i64(int64(uint64(iy)>>(uint(d)%64)))
	cE = cD + base.I32_wrap_i64(int64(uint64(iz)>>(uint(d)%64)))
	cF = cE + base.I32_wrap_i64(int64(uint64(iA)>>(uint(d)%64)))
	cG = cF + base.I32_wrap_i64(int64(uint64(iB)>>(uint(d)%64)))
	cH = cG + base.I32_wrap_i64(int64(uint64(iC)>>(uint(d)%64)))
	fi = cH + base.I32_wrap_i64(int64(uint64(iD)>>(uint(d)%64)))
	oa = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	ob = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	iE = base.I64_extend_i32_u(fi) + oa*ob
	iF = n8*n9 + iE&f
	iG = n6*n7 + iF&f
	iH = n4*n5 + iG&f
	iI = n2*n3 + iH&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(iI)
	oc = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	od = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	oe = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	of = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	og = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	oh = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	fj = base.B2i32(uint32(cD) < uint32(fh)) + base.B2i32(uint32(cE) < uint32(cD)) + base.B2i32(uint32(cF) < uint32(cE)) + base.B2i32(uint32(cG) < uint32(cF)) + base.B2i32(uint32(cH) < uint32(cG)) + base.B2i32(uint32(fi) < uint32(cH))
	cI = fj + base.I32_wrap_i64(int64(uint64(iE)>>(uint(d)%64)))
	cJ = cI + base.I32_wrap_i64(int64(uint64(iF)>>(uint(d)%64)))
	cK = cJ + base.I32_wrap_i64(int64(uint64(iG)>>(uint(d)%64)))
	cL = cK + base.I32_wrap_i64(int64(uint64(iH)>>(uint(d)%64)))
	fk = cL + base.I32_wrap_i64(int64(uint64(iI)>>(uint(d)%64)))
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	oj = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	iJ = base.I64_extend_i32_u(fk) + oi*oj
	iK = og*oh + iJ&f
	iL = oe*of + iK&f
	iM = oc*od + iL&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(iM)
	ok = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ol = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	om = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	on = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	fl = base.B2i32(uint32(cI) < uint32(fj)) + base.B2i32(uint32(cJ) < uint32(cI)) + base.B2i32(uint32(cK) < uint32(cJ)) + base.B2i32(uint32(cL) < uint32(cK)) + base.B2i32(uint32(fk) < uint32(cL))
	cM = fl + base.I32_wrap_i64(int64(uint64(iJ)>>(uint(d)%64)))
	cN = cM + base.I32_wrap_i64(int64(uint64(iK)>>(uint(d)%64)))
	cO = cN + base.I32_wrap_i64(int64(uint64(iL)>>(uint(d)%64)))
	fm = cO + base.I32_wrap_i64(int64(uint64(iM)>>(uint(d)%64)))
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	op = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	iN = base.I64_extend_i32_u(fm) + oo*op
	iO = om*on + iN&f
	iP = ok*ol + iO&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(iP)
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	or = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	fn = base.B2i32(uint32(cM) < uint32(fl)) + base.B2i32(uint32(cN) < uint32(cM)) + base.B2i32(uint32(cO) < uint32(cN)) + base.B2i32(uint32(fm) < uint32(cO))
	cP = fn + base.I32_wrap_i64(int64(uint64(iN)>>(uint(d)%64)))
	cQ = cP + base.I32_wrap_i64(int64(uint64(iO)>>(uint(d)%64)))
	fo = cQ + base.I32_wrap_i64(int64(uint64(iP)>>(uint(d)%64)))
	os = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ot = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	iQ = base.I64_extend_i32_u(fo) + os*ot
	iR = oq*or + iQ&f
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(iR)
	ou = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ov = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	fp = base.B2i32(uint32(cP) < uint32(fn)) + base.B2i32(uint32(cQ) < uint32(cP)) + base.B2i32(uint32(fo) < uint32(cQ))
	cR = fp + base.I32_wrap_i64(int64(uint64(iQ)>>(uint(d)%64)))
	fq = cR + base.I32_wrap_i64(int64(uint64(iR)>>(uint(d)%64)))
	iS = ou*ov + base.I64_extend_i32_u(fq)
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(iS)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(iS)>>(uint(d)%64))) + (base.B2i32(uint32(cR) < uint32(fp)) + base.B2i32(uint32(fq) < uint32(cR)))
	z = l0 + eA
	if l5 <= l4 {
		goto aF
	}
	an = l4
	v = j
	r = l5
	cS = i
aG:
	if an <= 0 {
		goto aH
	}
	fr = z + r<<2
	jU = *(*int32)(unsafe.Add(a, uint32(cS)))
	jV = Fn14322(m, z, v, r, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr))) = jV
	if an == 1 {
		goto c
	}
	A = an
	R = 0
aI:
	ao = R + fr
	cT = 4
	cU = z + R
	ap = R + cS
	jW = *(*int32)(unsafe.Add(a, uint32(ap+cT)))
	jX = Fn14321(m, cU+cT, v, r, jW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao+cT))) = jX
	if A == 2 {
		goto c
	}
	cV = 8
	jY = *(*int32)(unsafe.Add(a, uint32(ap+cV)))
	jZ = Fn14321(m, cU+cV, v, r, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao+cV))) = jZ
	if uint32(A) < 4 {
		goto c
	}
	cW = 12
	j0 = *(*int32)(unsafe.Add(a, uint32(ap+cW)))
	j1 = Fn14321(m, cU+cW, v, r, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao+cW))) = j1
	if A == 4 {
		goto c
	}
	cX = 16
	fs = R + cX
	j2 = *(*int32)(unsafe.Add(a, uint32(ap+cX)))
	j3 = Fn14321(m, fs+z, v, r, j2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao+cX))) = j3
	if 5 < uint32(A) {
		A = A - 4
		R = fs
		goto aI
	}
c:
	ft = 64 - (l4+l5)<<2
	if ft == 0 {
		goto a
	}
	fu = 2
	base.MemoryFill(m, z+l4<<(uint(fu)%32)+l5<<(uint(fu)%32), int32(0), ft)
	goto a
aF:
	an = l5
	v = i
	r = l4
	cS = j
	goto aG
aH:
	jT = Fn14322(m, z, v, r, 0)
	a = m.M
	goto c
E:
	ar = l4
	goto F
G:
	fw = l0 + cY
	Fn14410(m, fw, i, j, n, l4-n, l5-n, B)
	a = m.M
	fx = l3 & 2147483646
	fy = (g - fx) << 2
	if fy == 0 {
		goto a
	}
	base.MemoryFill(m, fw+fx<<2, int32(0), fy)
	goto a
H:
	Fn14412(m, k, i, j, n, l4-n, l5-n, B)
	a = m.M
	fz = (g - (l4 + l5)) << 2
	if fz == 0 {
		goto a
	}
	fA = 2
	base.MemoryFill(m, k+l4<<(uint(fA)%32)+l5<<(uint(fA)%32), int32(0), fz)
	goto a
I:
	base.MemoryFill(m, k, int32(0), fB)
	goto J
l:
	fE = n
aJ:
	l = base.I32_div_s(fE, int32(2))
	if l < ar {
		goto aK
	}
	if base.B2i32(l != l4)&base.B2i32(l != l5) != 0 {
		fE = l
		goto aJ
	}
	Fn14410(m, k, i, j, l, l4-l, l5-l, B)
	a = m.M
	goto a
K:
	as = l5
	w = i
	s = l4
	cZ = j
	goto L
M:
	j4 = Fn14322(m, k, w, s, 0)
	a = m.M
	goto a
aK:
	Fn14412(m, k, i, j, l, l4-l, l5-l, B)
	a = m.M
	goto a
O:
	df = 0
	goto T
P:
	D = l6
	E = l0
	F = fG
	fI = g
	iU = iT
aL:
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	iV = ow + (iU + ox)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(iV)
	T = 4
	oy = int64(*(*uint32)(unsafe.Add(a, uint32(F+T))))
	oz = int64(*(*uint32)(unsafe.Add(a, uint32(E+T))))
	aY = 32
	iW = oy + oz + int64(uint64(iV)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(D+T))) = uint32(iW)
	c5 = 8
	oA = int64(*(*uint32)(unsafe.Add(a, uint32(F+c5))))
	oB = int64(*(*uint32)(unsafe.Add(a, uint32(E+c5))))
	iX = oA + oB + int64(uint64(iW)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(D+c5))) = uint32(iX)
	c6 = 12
	oC = int64(*(*uint32)(unsafe.Add(a, uint32(F+c6))))
	oD = int64(*(*uint32)(unsafe.Add(a, uint32(E+c6))))
	iY = oC + oD + int64(uint64(iX)>>(uint(aY)%64))
	*(*uint32)(unsafe.Add(a, uint32(D+c6))) = uint32(iY)
	dQ = int64(uint64(iY) >> (uint(aY) % 64))
	c7 = 16
	fJ = D + c7
	fK = F + c7
	fL = E + c7
	av = fI - T
	if uint32(T) <= uint32(av) {
		D = fJ
		E = fL
		F = fK
		fI = av
		iU = dQ
		goto aL
	}
	if av == 0 {
		dS = dQ
		goto m
	}
	c8 = fJ
	c9 = fL
	da = fK
	db = av
	iZ = dQ
	goto Q
U:
	dg = 0
	if g <= dg {
		goto aM
	}
	if 4 <= uint32(g) {
		goto aN
	}
	aD = t
	aE = l6
	aF = t
	W = g
	aG = dg
aO:
	if W&1 != 0 {
		goto aP
	}
	f7 = aD
	f8 = aE
	f9 = aF
	dq = aG
	ga = W
aQ:
	if W == 1 {
		du = dq
		goto s
	}
	aH = f7
	aI = f8
	aJ = f9
	dr = dq
	gb = ga
aR:
	gc = *(*int32)(unsafe.Add(a, uint32(aI)))
	gd = gc - dr
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = gd - ge
	ds = 4
	gf = *(*int32)(unsafe.Add(a, uint32(aI+ds)))
	gg = base.B2i32(uint32(gd) < uint32(ge)) + base.B2i32(uint32(gc) < uint32(dr))
	gh = gf - gg
	gi = *(*int32)(unsafe.Add(a, uint32(aJ+ds)))
	*(*int32)(unsafe.Add(a, uint32(aH+ds))) = gh - gi
	gj = base.B2i32(uint32(gh) < uint32(gi)) + base.B2i32(uint32(gf) < uint32(gg))
	dt = 8
	gk = gb - 2
	if gk != 0 {
		aH = aH + dt
		aI = aI + dt
		aJ = aJ + dt
		dr = gj
		gb = gk
		goto aR
	}
	du = gj
s:
	gl = du
aS:
	gx = df - gl
	goto ab
aM:
	gl = 0
	goto aS
aN:
	G = t
	H = l6
	I = t
	fQ = g
	dh = dg
aT:
	fR = *(*int32)(unsafe.Add(a, uint32(H)))
	fS = fR - dh
	fT = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(G))) = fS - fT
	if uint32(fR) < uint32(dh) {
		goto aU
	}
	fU = 0
aV:
	aB = 4
	fV = *(*int32)(unsafe.Add(a, uint32(H+aB)))
	di = fU - base.B2i32(uint32(fS) < uint32(fT)) + fV
	fW = *(*int32)(unsafe.Add(a, uint32(I+aB)))
	*(*int32)(unsafe.Add(a, uint32(G+4))) = di - fW
	dj = 8
	fX = *(*int32)(unsafe.Add(a, uint32(H+dj)))
	dk = fX - base.B2i32(uint32(di) < uint32(fW)) - base.B2i32(uint32(fV) < uint32(di))
	fY = *(*int32)(unsafe.Add(a, uint32(I+dj)))
	*(*int32)(unsafe.Add(a, uint32(G+dj))) = dk - fY
	dl = 12
	fZ = *(*int32)(unsafe.Add(a, uint32(H+dl)))
	dm = fZ - base.B2i32(uint32(dk) < uint32(fY)) - base.B2i32(uint32(fX) < uint32(dk))
	f0 = *(*int32)(unsafe.Add(a, uint32(I+dl)))
	*(*int32)(unsafe.Add(a, uint32(G+dl))) = dm - f0
	dn = base.B2i32(uint32(dm) < uint32(f0)) + base.B2i32(uint32(fZ) < uint32(dm))
	do = 16
	f1 = G + do
	f2 = I + do
	f3 = H + do
	aC = fQ - aB
	if uint32(aB) <= uint32(aC) {
		G = f1
		H = f3
		I = f2
		fQ = aC
		dh = dn
		goto aT
	}
	if aC == 0 {
		du = dn
		goto s
	}
	aD = f1
	aE = f3
	aF = f2
	W = aC
	aG = dn
	goto aO
aU:
	fU = -1
	goto aV
aP:
	f4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	f5 = f4 - aG
	f6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = f5 - f6
	dp = 4
	f7 = aD + dp
	f8 = aE + dp
	f9 = aF + dp
	dq = base.B2i32(uint32(f5) < uint32(f6)) + base.B2i32(uint32(f4) < uint32(aG))
	ga = W - 1
	goto aQ
V:
	gw = 0
	goto aa
W:
	J = t
	K = t
	L = l6
	gn = g
	i9 = i8
aW:
	oO = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	oP = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	ja = oO + (i9 + oP)
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(ja)
	X = 4
	oQ = int64(*(*uint32)(unsafe.Add(a, uint32(L+X))))
	oR = int64(*(*uint32)(unsafe.Add(a, uint32(K+X))))
	a0 = 32
	jb = oQ + oR + int64(uint64(ja)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+X))) = uint32(jb)
	dv = 8
	oS = int64(*(*uint32)(unsafe.Add(a, uint32(L+dv))))
	oT = int64(*(*uint32)(unsafe.Add(a, uint32(K+dv))))
	jc = oS + oT + int64(uint64(jb)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+dv))) = uint32(jc)
	dw = 12
	oU = int64(*(*uint32)(unsafe.Add(a, uint32(L+dw))))
	oV = int64(*(*uint32)(unsafe.Add(a, uint32(K+dw))))
	jd = oU + oV + int64(uint64(jc)>>(uint(a0)%64))
	*(*uint32)(unsafe.Add(a, uint32(J+dw))) = uint32(jd)
	dT = int64(uint64(jd) >> (uint(a0) % 64))
	dx = 16
	gp = J + dx
	gq = L + dx
	gr = K + dx
	aK = gn - X
	if uint32(X) <= uint32(aK) {
		J = gp
		K = gr
		L = gq
		gn = aK
		i9 = dT
		goto aW
	}
	if aK == 0 {
		dV = dT
		goto n
	}
	dy = gp
	dz = gr
	dA = gq
	dB = aK
	je = dT
	goto X
ac:
	gJ = 0
	goto ah
ad:
	N = aQ
	O = aQ
	P = gz
	gB = g
	jo = jn
aX:
	o6 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	o7 = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	jp = o6 + (jo + o7)
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(jp)
	aa = 4
	o8 = int64(*(*uint32)(unsafe.Add(a, uint32(P+aa))))
	o9 = int64(*(*uint32)(unsafe.Add(a, uint32(O+aa))))
	a2 = 32
	jq = o8 + o9 + int64(uint64(jp)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+aa))) = uint32(jq)
	dF = 8
	pa = int64(*(*uint32)(unsafe.Add(a, uint32(P+dF))))
	pb = int64(*(*uint32)(unsafe.Add(a, uint32(O+dF))))
	jr = pa + pb + int64(uint64(jq)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+dF))) = uint32(jr)
	dG = 12
	pc = int64(*(*uint32)(unsafe.Add(a, uint32(P+dG))))
	pd = int64(*(*uint32)(unsafe.Add(a, uint32(O+dG))))
	js = pc + pd + int64(uint64(jr)>>(uint(a2)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+dG))) = uint32(js)
	dW = int64(uint64(js) >> (uint(a2) % 64))
	dH = 16
	gC = N + dH
	gD = P + dH
	gE = O + dH
	aR = gB - aa
	if uint32(aa) <= uint32(aR) {
		N = gC
		O = gE
		P = gD
		gB = aR
		jo = dW
		goto aX
	}
	if aR == 0 {
		dY = dW
		goto o
	}
	dI = gC
	dJ = gE
	dK = gD
	dL = aR
	jt = dW
	goto ae
}
func Fn14583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, L, b, N, e, O, P, o, Q, R, S, T, U, p, V, W int32
	var X, Y, Z, aa, ab, ac, q, ad, ae, af, ag, ah, r, s, ai, aj int32
	var g, ak, t, h, al, am, an, u, ao, v, ap, aq, ar, as, at, au int32
	var i, av, w, aw, ax, ay, az, x, aA, y, z, aB, aC, aD, aE, aF int32
	var aG, j, aH, A, B, aI, aJ, C, aK, aL, aM, aN, aO, D, aP, aQ int32
	var aR, aS, k, aT, E, l, aU, aV, aW, F, aX, G, aY, aZ, H, a0 int32
	var a1, a2, I, a3, a4, a5, J, a6, K, c, d, a7, a8, n int32
	f = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	N = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if e == f {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if R != 3 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if S&7 == 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972635, 130, 8415868)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 13, 220, p, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = -1
e:
	m.G0 = b + 16
	return n
j:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8972635, 125, 8415868)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 13, 786690, o, o)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		n = -1
		goto e
	}
a:
	return 0
d:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = Fn16077(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn16086(m, X, b+8, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae != 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ah != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r != 0 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8972635, 142, 8415868)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, 199, g, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = -1
	d = g
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, a7, d, 8972635, 225)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = c
	goto e
k:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8972635, 136, 8415868)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 13, 199, q, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = -1
	d = f
	goto b
c:
	E = 0
	l = Fn14121(m, l3, b+12, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if l <= 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = Fn15485(m, l4, a1, a2, G, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 < I {
		goto q
	}
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8972635, 220, 8415868)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 13, 524294, J, J)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	K = I
r:
	c = K
	d = l
	goto b
g:
	aB = Fn16069(m, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn15612(m, e, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto s
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == A {
		D = A
		goto h
	}
	aI = Fn16069(m, B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	C = Fn15505(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto h
	}
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8972635, 185, 8415868)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	Fn14961(m, 13, 161, 8422004, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = -1
	d = 0
	goto b
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = af
	goto g
t:
	y = 1
	if h == y {
		c = y
		d = t
		goto b
	}
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 912 {
		z = v
		goto g
	}
	ap = Fn15612(m, e, 9132780)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto i
	}
	ar = Fn15612(m, e, 9038709)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8972635, 167, 8415868)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 200, i, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = -1
	d = i
	goto b
u:
	t = 0
	h = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l4, l0, l3, l1, l2, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 < h {
		goto t
	}
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8972635, 153, 8415868)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 13, 524294, u, u)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = h
	d = t
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if s != 0 {
		goto u
	}
	goto n
i:
	w = 0
	aw = Fn16317(m, l4, w, l1, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 < aw {
		goto c
	}
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8972635, 172, 8415868)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 13, 786691, x, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = -1
	d = w
	goto b
s:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8972635, 178, 8415868)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 13, 200, j, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = -1
	d = j
	goto b
h:
	aP = Fn15479(m, l4, 0, D, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8972635, 197, 8415868)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 13, 524294, k, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = k
	d = 0
	goto b
o:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8972635, 206, 8415868)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 13, 786691, F, F)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = -1
	d = E
	goto b
p:
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8972635, 211, 8415868)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 13, 524301, H, H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = -1
	d = E
	goto b
q:
	K = 1
	goto r
}
func Fn14866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, h, K, q int32
	var g, au, v, av, b, L, aw, f, ax, i, ay, n, az, k, aA, l int32
	var aB, j, aC, o, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, N, bm, O, w, bn, r, P, s, x, y, Q, R, bo, bp, z int32
	var A, B, S, bq, br, C, bs, bt, T, U, bu, bv, V, W, bw, bx int32
	var by, bz, X, bA, bB, bC, bD, bE, bF, bG, Y, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, Z, ce, cf, cg int32
	var ch, ci, c, d, aa, cj, ab, D, ck, t, ac, u, E, F, ad, ae int32
	var cl, cm, G, H, I, af, cn, co, J, cp, cq, ag, ah, cr, p, cs int32
	e = 0
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < e {
		goto l
	}
	if l2 == l3 {
		goto m
	}
	am = Fn14808(m, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto n
	}
	aq = Fn14808(m, l0, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(K)+132))
	g = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if l4 != 0 {
		b = l4
		L = 0
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = Fn14312(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if v != 0 {
		b = v
		L = v
		goto d
	}
	p = 0
c:
	cs = m.G0
	m.G0 = cs + 32
	return p
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ak = Fn14810(m, l0, l1, l2, l4)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		p = ak
		goto c
	}
a:
	return 0
n:
	ao = Fn14791(m, l1, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = ao
	goto c
o:
	as = Fn14791(m, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto c
d:
	Fn14317(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = Fn14319(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = Fn14319(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = Fn14319(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = Fn14319(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = Fn14319(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = Fn14319(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = Fn14319(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if o == 0 {
		c = b
		d = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aE != 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aM = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, aL, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = b
		d = e
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aP = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, aO, f, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		c = b
		d = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aS = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, aR, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		c = b
		d = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aV = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, n, aU, f, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = b
		d = e
		goto b
	}
q:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aX != 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a5 = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, a4, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		c = b
		d = e
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a8 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, a7, f, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		c = b
		d = e
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bb = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, ba, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		c = b
		d = e
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	be = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, bd, f, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		c = b
		d = e
		goto b
	}
s:
	bg = Fn14390(m, j, i, k, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		c = b
		d = e
		goto b
	}
	bi = Fn14390(m, o, n, l, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c = b
		d = e
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bk == 0 {
		goto t
	}
	bw = Fn14387(m, i, i, k, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		c = b
		d = e
		goto b
	}
	by = Fn14387(m, n, n, l, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		c = b
		d = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bA != 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if X != 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bK = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, Y, bJ, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		c = b
		d = e
		goto b
	}
e:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bN = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bM, f, j, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		c = b
		d = e
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	bP = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, o, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		c = b
		d = e
		goto b
	}
	bR = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, j, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		c = b
		d = e
		goto b
	}
	bT = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, i, l, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		c = b
		d = e
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = Fn14390(m, bV, f, k, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		c = b
		d = e
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = Fn14393(m, f, bY, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		c = b
		d = e
		goto b
	}
	b1 = Fn14390(m, f, k, f, h)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		c = b
		d = e
		goto b
	}
	b3 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, o, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		c = b
		d = e
		goto b
	}
	b5 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, l, j, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		c = b
		d = e
		goto b
	}
	b7 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, n, j, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		c = b
		d = e
		goto b
	}
	b9 = Fn14390(m, f, f, i, h)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		c = b
		d = e
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cb <= 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd & 1
y:
	if Z != 0 {
		goto z
	}
A:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = Fn14418(m, cg, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	c = b
	d = base.B2i32(ch != 0)
b:
	if c != 0 {
		goto B
	}
f:
	Fn14316(m, L)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	p = d
	goto c
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aG = Fn14344(m, i, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = b
		d = e
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aJ = Fn14344(m, n, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto q
	}
	c = b
	d = e
	goto b
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aZ = Fn14344(m, k, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = b
		d = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a2 = Fn14344(m, l, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto s
	}
	c = b
	d = e
	goto b
t:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bl != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		W = 0
		*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
		*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
		c = b
		d = 1
		goto b
	}
	if b != 0 {
		goto C
	}
g:
	bu = Fn14810(m, l0, l1, l2, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
	d = bu
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N != 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = bm - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(bn+O<<2)))
	if uint32(w) <= uint32(r) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = w - r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P - s
	x = 1
	y = (P - x) & 15
	if s&x == 0 {
		z = s
		A = y
		goto i
	}
	Q = 1
	R = s - Q
	if y != 0 {
		z = R
		A = y - Q
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	z = R
	A = 15
i:
	if w == r+x {
		goto h
	}
	B = A
	S = z
E:
	if B == 0 {
		goto F
	}
	C = B - 1
G:
	if C != 0 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	T = 15
I:
	U = S - 2
	if U != 0 {
		B = T
		S = U
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N - 1
	goto g
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	C = 15
	goto G
H:
	T = C - 1
	goto I
u:
	if X != 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bF = Fn14344(m, f, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto e
	}
	c = b
	d = e
	goto b
J:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = Fn14344(m, bB, j)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto w
	}
	c = b
	d = e
	goto b
v:
	bH = Fn14344(m, f, Y)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto e
	}
	c = b
	d = e
	goto b
x:
	Z = 0
	goto y
z:
	ce = Fn14380(m, f, f, h)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		c = b
		d = e
		goto b
	}
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aa != 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = cj - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = *(*int32)(unsafe.Add(a, uint32(ck+ab<<2)))
	if uint32(D) <= uint32(t) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = D - t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac - u
	E = 1
	F = (ac - E) & 15
	if u&E == 0 {
		G = u
		H = F
		goto k
	}
	ad = 1
	ae = u - ad
	if F != 0 {
		G = ae
		H = F - ad
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cm
	G = ae
	H = 15
k:
	if D == t+E {
		goto j
	}
	I = H
	af = G
L:
	if I == 0 {
		goto M
	}
	J = I - 1
N:
	if J != 0 {
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cq
	ag = 15
P:
	ah = af - 2
	if ah != 0 {
		I = ag
		af = ah
		goto L
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa - 1
	goto f
M:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = co
	J = 15
	goto N
O:
	ag = J - 1
	goto P
}
func Fn15427(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, Q, c, R, S, q, T, U, V, W, r, s, e, X, Y, Z int32
	var aa, ab, t, ac, ad, u, i, v, ae, af, ag, ah, w, ai, j, aj int32
	var d, h, x, y, ak, al, am, an, ao, ap, aq, ar, as, k, at, z int32
	var au, av, A, aw, B, ax, l, C, ay, az, aA, n, aB, aC, aD, aE int32
	var D, aF, aG, E, aH, b, f, aI, aJ, F, G, aK, aL, aM, aN, aO int32
	var aP, aQ, H, aR, aS, I, aT, J, o, aU, aV, aW, K, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, L, a8, a9, ba, bb, bc, N, bd int32
	var be, bf, bg, bh, O, bi, bj, P, bk, bl, g int32
	_, _, _, _, _, _ = V, ae, aI, a3, a9, be
	p = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if l0 == p {
		goto i
	}
	Fn15647(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2048
	V = Fn14963(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s == 0 {
		goto j
	}
	u = s
	i = r
k:
	v = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if v == 0 {
		goto e
	}
	if v == i {
		goto e
	}
	ae = Fn14966(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8985245, 261, 8419404)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 786691, w, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	Fn15647(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15461(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = P
c:
	m.G0 = c + 16
	return g
i:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8985245, 225, 8419404)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 6, 786690, q, q)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		g = -2
		goto c
	}
a:
	return 0
l:
	be = Fn14964(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8985245, 314, 8419404)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 6, 150, O, O)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = -2
	goto c
m:
	a9 = Fn14966(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8985245, 268, 8419404)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 6, 134, N, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
d:
	a3 = Fn14966(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15598(m, e)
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
	Fn14960(m, 8985245, 249, 8419404)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 6, 134, L, L)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	e = Fn15594(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = Fn15590(m, e, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn15466(m, ab, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = e
	i = ad
	goto k
e:
	j = Fn15457(m, i, 11)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	d = 0
	h = 1
n:
	if d == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x - y
	if y < x {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn15841(m, ak, 8985245, 170)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn15975(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15841(m, d, 8985245, 173)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15461(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if h == 1 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(av)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = Fn15082(m, A, 11, j, aw, 9972, 9973, 9974)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	l = B
	C = A
p:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = Fn15458(m, C, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn15592(m, aC, aD, c+12, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aG != 0 {
		b = l
		f = D
		goto g
	}
	E = D
r:
	Fn15461(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = l
	f = E
g:
	if uint32(h) <= 1 {
		goto s
	}
t:
	aI = Fn14964(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)+108))
	J = aT
w:
	o = m.T0[aS].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	if o == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, o, f, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15461(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = base.B2i32(aZ != 0)
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn15080(m, ar, 11, j, as, 9972, 9973, 9974)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if k != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(k)+12))
		l = k
		C = au
		goto p
	}
	z = 0
	b = z
	f = z
	goto g
q:
	E = 0
	goto r
s:
	if f == 0 {
		d = b
		h = h + 1
		goto n
	}
	goto t
u:
	if b == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F - G
	if G < F {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, aK, 8985245, 170)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15841(m, b, 8985245, 173)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	Fn14959(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14960(m, 8985245, 344, 8419404)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 6, 150, H, H)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = -2
	goto c
v:
	J = 0
	goto w
x:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8985245, 358, 8419404)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 6, 134, K, K)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, R, S, T, i, U, d, j, k, V, l, W, X, Y, Z int32
	var n, o, aa, p, ab, ac, ad, ae, q, r, af, s, ag, ah, ai, aj int32
	var t, u, ak, v, al, am, an, ao, ap, aq, ar, as, at, w, e, x int32
	var y, f, z, A, au, av, aw, g, B, C, ax, ay, az, aA, aB, D int32
	var aC, E, F, G, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, H, aN int32
	var aO, aP, aQ, I, aR, aS, aT, aU, J, aV, aW, aX, aY, K, aZ, a0 int32
	var a1, a2, a3, L, a4, a5, h, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var N, O, bf, P, bg, bh, bi, bj, bk, c int32
	_, _, _ = as, av, bb
	Q = m.G0
	b = Q - 576
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch R {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	default:
	}
b:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+572))
	c = bk
c:
	m.G0 = b + 576
	return c
o:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf != 12 {
		c = N
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	bi = Fn16787(m, 9068619, bg, bh, b+572)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c = N
		goto c
	}
	goto b
d:
	c = 0
	goto c
n:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = Fn14042(m, b+16, 256, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn16786(m, 9121222, b+16, b+572)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto b
	}
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	h = Fn16807(m, a4, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 0
q:
	Fn15841(m, h, 8979824, 195)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
j:
	K = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = Fn16870(m, aZ, b+16, 256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		c = K
		goto c
	}
	a2 = Fn16786(m, 8827278, b+16, b+572)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto b
	}
	c = K
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	aX = Fn16787(m, 9087857, aV, aW, b+572)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	aT = Fn16787(m, 9042239, aR, aS, b+572)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto b
	}
	goto d
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	aP = Fn16787(m, 8712870, aN, aO, b+572)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto b
	}
	goto d
k:
	aL = Fn16786(m, 8826799, 9139845, b+572)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto b
	}
	goto d
i:
	aJ = Fn16786(m, 8828142, 9139845, b+572)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
	goto d
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	i = Fn16077(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch i - 1208 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
	if i == 649 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = Fn16076(m, b+16, 256, ap, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto v
	}
	w = b + 272
	e = 0
w:
	x = w + e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))))
	if y == 0 {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	f = e + 1
	if 299 != f {
		e = f
		goto w
	}
	z = w + f
	A = e + 8822859
y:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(au)
	av = Fn27955(m, A)
	a = m.M
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 22 {
		goto A
	}
	E = g
	F = B
B:
	if F == 12 {
		goto C
	}
D:
	aH = Fn16786(m, b+272, 9139845, b+572)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto b
	}
	goto d
a:
	return 0
u:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if ak != 12 {
		c = t
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	an = Fn16787(m, 8694964, al, am, b+572)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	c = t
	goto c
t:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if af != 22 {
		c = q
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = Fn16787(m, 8828062, ag, ah, b+572)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	c = q
	goto c
s:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa != 12 {
		c = n
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = Fn16787(m, 8619205, ab, ac, b+572)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto b
	}
	c = n
	goto c
r:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V != 12 {
		c = j
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = Fn16787(m, 8416454, W, X, b+572)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	c = j
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	as = Fn14270(m, b+272, 300, 8573993, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto z
x:
	z = x
	A = 8822858 + e
	goto y
A:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	az = Fn16787(m, b+272, ax, ay, b+572)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	E = D
	F = aC
	goto B
C:
	G = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = Fn16787(m, b+272, aD, aE, b+572)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto b
	}
	goto D
p:
	a7 = Fn16786(m, 8511073, h, b+572)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto q
	}
	goto e
	goto e
}
func Fn16926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, c, T, U, e, V, k, W, X, l, Y, Z, aa, ab, ac, ad int32
	var f, ae, g, n, af, ag, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, b, ah, ai, h, aj, ak, al int32
	var H, am, I, an, ao, ap, J, aq, ar, as, at, au, av, aw, K, ax int32
	var ay, d, az, L, aA, aB, N, i, aC, aD, aE, aF, aG, aH, O, aI int32
	var P, aJ, aK, Q, aL, aM, aN, aO, R, aP, aQ, aR, j int32
	_, _ = W, aJ
	S = m.G0
	c = S - 16
	m.G0 = c
	if l0 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn16900(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn16528(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	f = l0 + 128
	Fn15812(m, 5, l0, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	base.MemoryFill(m, l0+76, g, int32(72))
	if l1 == g {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ag
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o != 0 {
		goto n
	}
	p = 10708
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if q != 0 {
		goto p
	}
	r = 10709
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s != 0 {
		goto r
	}
	t = 10710
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto t
	}
	v = 10716
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w != 0 {
		goto v
	}
	x = 10715
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y != 0 {
		goto x
	}
	z = 10714
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A != 0 {
		goto z
	}
	B = 10713
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if C != 0 {
		goto B
	}
	D = 10712
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if E != 0 {
		goto D
	}
	F = 10711
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if G != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 10717
	b = Fn16940(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	if b == 0 {
		goto c
	}
	if l1 != 0 {
		I = b
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai | 17
H:
	J = Fn16949(m, 8472682)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J == 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = Fn16943(m, au, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if ax != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K)+24))
	d = Fn16724(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = 0
	if L <= d {
		goto J
	}
	N = L
K:
	i = N
L:
	if i == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = aD
e:
	aE = Fn15809(m, 5, l0, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		j = 1
		goto f
	}
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8972590, 3081, 8474785)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 11, 524303, O, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if P != 0 {
		goto M
	}
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q != 0 {
		goto O
	}
P:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn16900(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn16528(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	Fn15812(m, 5, l0, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	j = R
f:
	m.G0 = c + 16
	return j
h:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2960, 8474785)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 11, 786690, e, e)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		j = e
		goto f
	}
a:
	return 0
i:
	W = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Y == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
Q:
	Fn16941(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto R
d:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = Fn16943(m, I, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto H
c:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8972590, 3053, 8474785)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 11, 524301, H, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	h = Fn16940(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if h != 0 {
		I = h
		goto d
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 10708
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 10709
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10710
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10711
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 10712
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10713
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 10714
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 10715
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 10716
	goto G
n:
	p = o
	goto o
p:
	r = q
	goto q
r:
	t = s
	goto s
t:
	v = u
	goto u
v:
	x = w
	goto w
x:
	z = y
	goto y
z:
	B = A
	goto A
B:
	D = C
	goto C
D:
	F = E
	goto E
I:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8972590, 3284, 8471968)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8472682
	Fn14961(m, 11, 121, 8560351, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
J:
	if !(uint32(d) <= 9) {
		aA = *(*int32)(unsafe.Add(a, _consts[90]))
		aB = Fn16462(m, aA, d-10)
		a = m.M
		N = aB
		goto K
	}
	i = d*28 + 25509248
	goto L
M:
	aJ = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto N
O:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aL == 0 {
		goto S
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto P
S:
	Fn16941(m, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn18040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ab, ac, l, C, ad, b, D, ae, e, E, af, h, ag, F, G int32
	var H, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, i, au int32
	var t, av, I, aw, ax, ay, az, aA, aB, u, J, j, v, w, x, c int32
	var aC, n, aD, K, L, N, y, aE, z, aF, aG, aH, aI, aJ, O, o int32
	var P, aK, Q, R, S, f, T, aL, U, aM, A, V, W, aN, p, aO int32
	var aP, X, q, aQ, B, aR, aS, aT, Y, aU, aV, aW, Z, aX, aY, aZ int32
	var aa, r, k, s, a0, a1, a2, g, a3 int32
	d = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	l = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = m.G0
	b = ad - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	D = l - 1457
	if uint32(D) <= 2 {
		goto i
	}
	e = d
j:
	if e == 0 {
		g = d
		goto c
	}
	E = l - 1457
	if 2 < uint32(E) {
		g = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[91])))
	h = Fn14101(m, b+44, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h == 0 {
		g = d
		goto c
	}
	F = 0
	G = b + 40
	H = b + 36
	if G != 0 {
		goto k
	}
l:
	if H != 0 {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = Fn16077(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != l {
		r = F
		k = d
		s = d
		goto e
	}
	aq = Fn19825(m, C, 8509099, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(af)+4))
	i = Fn18471(m, as, at, 8436948, aq)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if i == 0 {
		r = F
		k = d
		s = d
		goto e
	}
	t = b + 28
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if I == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ax != -1 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u < 4 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = 8
	x = i + w
	c = J
q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC == u {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K != 0 {
		x = x + 8
		c = K
		goto q
	}
d:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8977638, 210, 9161266)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	Fn14961(m, 57, 245, 8509338, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	r = i
	k = 0
	s = d
e:
	Fn15841(m, r, 8977638, 263)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14103(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if k != 0 {
		g = k
		goto c
	}
	Fn17675(m, s)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = b + 48
	if g != 0 {
		goto t
	}
u:
	return g
i:
	ae = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[92])))
	e = ae
	goto j
a:
	return 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ak
	goto l
m:
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	goto f
p:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8977638, 187, 9161266)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn14961(m, 57, 249, 8408541, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
g:
	O = 4 - n
	o = j + O
	if L != 0 {
		goto v
	}
	f = o
w:
	if y != 0 {
		goto x
	}
	p = f
y:
	if z != 0 {
		goto z
	}
	X = p
A:
	if X != u+j {
		goto b
	}
	q = Fn18895(m, C, l2+4, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	B = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aR != 0 {
		goto B
	}
	Y = 0
C:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aU != 0 {
		goto D
	}
	Z = 0
E:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aY = Fn17672(m, q, B, B, Y, 32, Z, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto F
	}
	aa = B
G:
	r = i
	k = aa
	s = q
	goto e
H:
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = 32
	if L|N != N {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y != 0 {
		goto I
	}
J:
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if z == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if z == aF {
		goto g
	}
	goto d
h:
	goto H
r:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 4 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == int32(uint32(int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(v, w))>>(uint(n<<3)%32)) {
		goto h
	}
	goto s
I:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if y != aE {
		goto d
	}
	goto J
v:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 6-n == P {
		goto K
	}
	if P != O {
		goto b
	}
	S = o
L:
	f = S + 32
	goto w
K:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	R = 8
	if aK != (Q<<(uint(R)%32)|int32(uint32(Q)>>(uint(R)%32)))&65535 {
		goto b
	}
	S = o + 2
	goto L
x:
	T = f + 4
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = j + aL
	if T == U {
		goto M
	}
	if f != U {
		goto b
	}
	W = f
N:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	p = W + aN
	goto y
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	V = 8
	if aM != int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(A, V) {
		goto b
	}
	W = T
	goto N
z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p != j+aO {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+52))
	X = p + aP
	goto A
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = aS + aT
	goto C
D:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Z = aV + aW
	goto E
F:
	aa = q
	goto G
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + l1
	goto u
}
func Fn18556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, A, s, B, u, t, b, c, d, e, f, g, h, i, K, L int32
	var C, D, N, z, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, j, k, l, n, o, p, q, r, E, F, ad, ae, af int32
	var ag, ah, G, ai, aj, ak, al, H, am, an, ao, ap, aq, ar, I, as int32
	var at, au, av, aw, ax, ay, J, az, aA, aB, w, aC, aD, aE, x int32
	var y int64
	v = 0
	A = m.G0
	s = A + -64
	m.G0 = s
	if l0 == v {
		x = v
		goto d
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = y
	if l1 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto e
	}
	u = l1
	t = B
	b = v
	c = v
	d = v
	e = v
	f = v
	g = v
	h = v
	i = v
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch K - 100 {
	case 0:
		goto i
	default:
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 12:
		goto m
	case 15:
		goto n
	}
a:
	E = u + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		u = E
		t = F
		b = j
		c = k
		d = l
		e = n
		f = o
		g = p
		h = q
		i = r
		goto h
	}
e:
	ad = Fn18546(m, l0, A+-56)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		x = v
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if aj != 0 {
		goto p
	}
q:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if ap != 0 {
		goto r
	}
s:
	av = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if av != 0 {
		goto t
	}
f:
	x = 1
d:
	m.G0 = s - -64
	return x
c:
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn14960(m, 8966589, w, 8612455)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	x = v
	goto d
n:
	ac = Fn27948(m, 8473149, t+1)
	a = m.M
	if ac != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if i != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = u
	j = b
	k = c
	l = d
	n = e
	o = f
	p = g
	q = h
	r = u
	goto a
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Y != 114 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	switch Z - 101 {
	case 0:
		goto v
	default:
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	case 10:
		goto w
	}
l:
	X = Fn27948(m, 8867296, t+1)
	a = m.M
	if X != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if f != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	j = b
	k = c
	l = d
	n = e
	o = u
	p = g
	q = h
	r = i
	goto a
k:
	W = Fn27948(m, 8714778, t+1)
	a = m.M
	if W != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if e != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = u
	j = b
	k = c
	l = d
	n = u
	o = f
	p = g
	q = h
	r = i
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if T != 101 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if U != 121 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if V != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if d != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = u
	j = b
	k = c
	l = u
	n = e
	o = f
	p = g
	q = h
	r = i
	goto a
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch L - 97 {
	case 0:
		goto A
	default:
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	case 8:
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if O != 103 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if P != 101 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if Q != 115 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if R != 116 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if S != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if c != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = u
	j = b
	k = u
	l = d
	n = e
	o = f
	p = g
	q = h
	r = i
	goto a
A:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if C != 116 {
		goto C
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if D != 97 {
		goto D
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	z = N
g:
	if z != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if b != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = u
	j = u
	k = c
	l = d
	n = e
	o = f
	p = g
	q = h
	r = i
	goto a
C:
	z = 116 - C
	goto g
D:
	z = 97 - D
	goto g
E:
	w = 454
	goto c
B:
	w = 496
	goto c
z:
	w = 535
	goto c
y:
	w = 548
	goto c
x:
	w = 559
	goto c
w:
	ab = Fn27948(m, 8549527, t+3)
	a = m.M
	if ab != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if h != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = u
	j = b
	k = c
	l = d
	n = e
	o = f
	p = g
	q = u
	r = i
	goto a
v:
	aa = Fn27948(m, 8417499, t+3)
	a = m.M
	if aa != 0 {
		j = b
		k = c
		l = d
		n = e
		o = f
		p = g
		q = h
		r = i
		goto a
	}
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+28)) = u
		j = b
		k = c
		l = d
		n = e
		o = f
		p = u
		q = h
		r = i
		goto a
	}
	w = 578
	goto c
F:
	w = 589
	goto c
u:
	w = 602
	goto c
b:
	return 0
o:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn14960(m, 8984167, 986, 8530000)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	G = 0
	Fn14961(m, 57, 125, G, G)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	x = v
	goto d
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, ak, 8984167, 991)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	am = *(*int32)(unsafe.Add(a, uint32(s)+28))
	an = Fn15926(m, am, l0+32, H, l0+36)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		x = v
		goto d
	}
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15841(m, aq, 8984167, 999)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I
	as = *(*int32)(unsafe.Add(a, uint32(s)+32))
	at = Fn15926(m, as, l0+40, I, l0+44)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		x = v
		goto d
	}
	goto s
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15843(m, aw, ax, 8984167, 1007)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = J
	az = *(*int32)(unsafe.Add(a, uint32(s)+36))
	aA = Fn15926(m, az, l0+48, J, l0+52)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		x = v
		goto d
	}
	goto f
	goto f
}
func Fn19157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, i, c, B, ad, o, C, D, ae, af, E, ag, p, F, q, ah int32
	var ai, j, k, g, aj, G, r, l, s, ak, t, al, H, I, am, J int32
	var an, ao, K, ap, aq, ar, n, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, L, aI, b, N, aJ, aK, u, aL, v int32
	var O, P, aM, w, aN, Q, aO, R, S, T, U, V, W, aP, X, aQ int32
	var aR, aS, aT, Y, aU, aV, aW, Z, x, aX, aa, aY, aZ, a0, y, a1 int32
	var z, a2, a3, h, a4, a5, e, f, a6, a7, A, a8, a9, ba, bb, bc int32
	var d int32
	var ab int64
	ac = m.G0
	i = ac - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)+4))
	o = ad
k:
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		p = C
		goto e
	}
	ae = Fn15907(m, D, i+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		p = C
		goto e
	}
	E = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.B2i32(ag != E)
	p = E
e:
	F = 8472249
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		j = F
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ah != 4 {
		j = F
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	j = ai
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto l
	}
	if p != 0 {
		goto d
	}
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O == 0 {
		goto o
	}
	w = O
p:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aN == 0 {
		goto q
	}
	if w != 0 {
		U = w
		goto g
	}
	e = 587
	f = 524294
c:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8977832, e, 8473959)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, f, A, A)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15059(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15059(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = A
b:
	m.G0 = i + 16
	return d
j:
	o = 0
	goto k
a:
	return 0
d:
	a4 = Fn19146(m, l0, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = a4
	goto b
l:
	g = 0
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aj != 4 {
		d = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(G) < 3 {
		d = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = 9052649
	s = r + G - 3
r:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	t = Fn15801(m, ak)
	a = m.M
	al = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	H = Fn15801(m, al)
	a = m.M
	if t != H {
		J = H
		goto s
	}
	I = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am != 0 {
		l = l + I
		s = s + I
		goto r
	}
	J = t
s:
	if t-J != 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	n = Fn15853(m, r, ar, 8977832, 771)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if n == 0 {
		d = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(n+au-3))) = 4342597
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15057(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15057(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	az = Fn15078(m, o, r, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	aB = Fn15078(m, o, n, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	Fn15841(m, n, 8977832, 785)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE != 0 {
		goto u
	}
v:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8977832, 787, 8929188)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 57, 207, L, L)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = g
	goto b
t:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8977832, 768, 8929188)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 57, 206, K, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = g
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aF != 0 {
		goto m
	}
	goto v
n:
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8977832, 578, 8473959)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 155, u, u)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = u
	goto b
o:
	P = Fn15058(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	w = P
	goto p
g:
	V = 208
	W = 595
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = 0
	aQ = Fn15060(m, U, aP, X, X, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		e = W
		f = V
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 0
	aU = Fn15060(m, aS, aT, Y, Y, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		e = W
		f = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v << 3
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z != 0 {
		aa = Z
		goto i
	}
	x = Fn15058(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if x != 0 {
		aa = x
		goto i
	}
	e = 626
	f = 524294
	goto c
q:
	Q = Fn15058(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	R = 524294
	S = 587
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == 0 {
		e = S
		f = R
		goto c
	}
	if Q == 0 {
		e = S
		f = R
		goto c
	}
	U = T
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 65536
	y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if a1 != 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if a2 != 0 {
		goto x
	}
	h = 2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	goto d
i:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = Fn15060(m, aa, aY, 23705504, 0, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto h
	}
	e = 632
	f = 205
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 9223372034707292159
	ab = 9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ab
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = int32(uint32(z) >> 1)
	goto d
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	h = a3
	goto y
}
func Fn20305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, Y, b, Z, j, aa, k, x, r, y, ab, e, f, ac, ad, ae int32
	var af, ag, ah, z, ai, aj, ak, al, am, an, l, ao, g, ap, aq, h int32
	var d, ar, as, n, A, B, at, au, av, aw, i, ax, ay, C, az, s int32
	var D, E, aA, F, G, H, aB, aC, aD, I, J, o, t, aE, u, K int32
	var aF, L, N, O, P, aG, Q, p, aH, R, aI, S, aJ, aK, T, aL int32
	var v, aM, U, aN, aO, aP, aQ, aR, V, W, aS, w, X, aT, c int32
	q = l1
	Y = m.G0
	b = Y - 32
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z == 0 {
		goto i
	}
j:
	if l4 == 0 {
		goto k
	}
	if l3 == 0 {
		k = l4
		goto e
	}
	base.MemoryCopy(m, l4, l2, l3)
	k = l4
e:
	x = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32((l5^base.I32_rotr(l5, int32(16)))&-16711936)>>(uint(x)%32)) ^ base.I32_rotr(l5, x)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	y = 1
	ab = r + y
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0+r<<2)+36)) = k
	*(*uint16)(unsafe.Add(a, uint32(l0+r<<(uint(y)%32))+28)) = uint16(q)
f:
	c = 0
a:
	m.G0 = b + 32
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	X = 11
	Fn19851(m, X, 9005116, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	c = X
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75094
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	W = 11
	Fn19851(m, W, 9005116, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = W
	goto a
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ac&4 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(ad) < uint32(ae) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if af == 0 {
		goto n
	}
	ag = Fn19946(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	l = ag
h:
	if l != 0 {
		c = l
		goto a
	}
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	h = ap + aq<<1
	d = ao + g
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	n = ar<<8 | as
	if uint32(n) < uint32(h) {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+40))
	if aw < n {
		w = 75077
		goto c
	}
	i = n
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ax == 0 {
		goto q
	}
	if uint32(i) < uint32(h+2) {
		goto d
	}
r:
	C = Fn20302(m, l0, l3, b+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if C != 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D != 0 {
		c = D
		goto a
	}
d:
	if i < h+j {
		goto t
	}
	J = i
u:
	o = J - l3
	t = 8
	aE = o<<(uint(t)%32) | int32(uint32(o&65280)>>(uint(t)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(aE)
	u = o
	K = int32(uint32(o) >> (uint(t) % 32))
v:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF - j&65535
	L = u + g
	N = l3 - 4
	if N != 0 {
		goto w
	}
x:
	P = 8
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(uint32((l5^base.I32_rotr(l5, int32(16)))&-16711936)>>(uint(P)%32)) ^ base.I32_rotr(l5, P)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = 1
	p = aG + q<<(uint(Q)%32)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	R = (aH - q) << (uint(Q) % 32)
	if R != 0 {
		goto y
	}
z:
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(K)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	S = 1
	aJ = aI + S
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	T = g + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	v = aL + S
	*(*uint8)(unsafe.Add(a, uint32(T)+4)) = uint8(v)
	if v != v&255 {
		goto A
	}
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+17)))
	if aQ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn20220(m, l0, l0, l2, b+28)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V != 0 {
		c = V
		goto a
	}
	goto f
i:
	j = l3 + 2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j <= aa {
		goto m
	}
	goto j
k:
	k = l2
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if z != 0 {
		c = z
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+156))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if uint32(aj) < uint32(ai) {
		goto C
	}
	am = Fn19948(m, e)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		l = am
		goto h
	}
b:
	return 0
C:
	ak = Fn19947(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	l = ak
	goto h
o:
	A = 75074
	if n != 0 {
		w = A
		goto c
	}
	B = 65536
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	au = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if au == B {
		i = B
		goto p
	}
	w = A
	goto c
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ay == 0 {
		goto d
	}
	if uint32(h+2) <= uint32(i) {
		goto r
	}
	goto d
s:
	s = C - g
	if s <= h {
		goto l
	}
	u = s
	K = int32(uint32(s) >> 8)
	goto v
t:
	E = 4
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = aA - j
	if E <= F {
		goto D
	}
	G = F
E:
	H = Fn20303(m, l0, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if H != 0 {
		c = H
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	I = 1
	J = (aC|aD<<8-I)&65535 + I
	goto u
D:
	G = E
	goto E
w:
	O = 4
	base.MemoryCopy(m, L+O, l2+O, N)
	goto x
y:
	base.MemoryCopy(m, p+2, p, R)
	goto z
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	U = g + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	aO = aN + 1
	*(*uint8)(unsafe.Add(a, uint32(U)+3)) = uint8(aO)
	goto B
}
func Fn21001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ar, as, E, g, F, G, p, H, q, I, r, J, b, K, L int32
	var h, s, at, au, av, N, aw, ax, O, ay, az, aA, aB, P, aC, Q int32
	var aD, R, aE, aF, aG, t, S, T, aH, aI, u, U, i, aJ, V, v int32
	var W, w, X, Y, aK, aL, Z, aa, aM, x, ab, y, ac, ad, ae, aN int32
	var aO, aP, z, af, aQ, ag, aR, aS, ah, aT, aU, aV, A, ai, aW, aj int32
	var aX, aY, aZ, a0, ak, a1, a2, a3, a4, B, C, al, a5, a6, a7, am int32
	var a8, a9, an, ao, ap, D, c, j, ba, bb, bc, bd, d, aq, k, be int32
	var bf, bg, bh, l, e, bi int32
	var bj, bk, n, o, bl int64
	_ = aw
	f = 0
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < f {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch E - 4 {
	case 0, 5:
		goto k
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aJ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	e = 0
b:
	bi = m.G0
	m.G0 = bi + 32
	return e
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = l
	goto b
g:
	if ak != 0 {
		l = 0
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch a1 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	case 8:
		goto p
	}
	bg = Fn21081(m, l0, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = bg
	goto c
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < F {
		goto q
	}
r:
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	ak = i
	goto g
q:
	G = F
	p = f
s:
	H = 1
	q = *(*int32)(unsafe.Add(a, uint32(g+12+p<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if I == 0 {
		i = H
		goto h
	}
	if 0 < I {
		goto t
	}
	u = G
u:
	U = p + 1
	if U < u {
		G = u
		p = U
		goto s
	}
	goto r
t:
	r = 0
v:
	J = q + 20 + r*24
	b = J
	K = 0
w:
	L = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto x
	}
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	P = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC != 0 {
		goto z
	}
	Q = P
A:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = Fn21098(m, ay, az, aA, base.B2i32(aB != P)|Q, aD, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if R != 0 {
		l = R
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if aG != 0 {
		goto B
	}
	t = 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S != 0 {
		b = S
		K = t
		goto w
	}
	if t == 0 {
		i = H
		goto h
	}
	T = r + 1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if T < aH {
		r = T
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = aI
	goto u
x:
	s = *(*int32)(unsafe.Add(a, uint32(h)+28))
	at = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn21059(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn21060(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if N != 0 {
		goto D
	}
E:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = O
	goto y
a:
	return 0
D:
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = 0
	aw = Fn20067(m, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
z:
	Q = 2
	goto A
B:
	t = K
	goto C
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bj = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bj
	switch ab - 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
d:
	if x != 0 {
		l = x
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = a0
	goto g
H:
	v = l1 + 40
	W = f
	w = 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = Fn21001(m, l0, X)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = aL + W
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aa <= w {
		goto J
	}
	if Y == 0 {
		v = v + 4
		W = Z
		w = w + 1
		goto I
	}
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Y
	ab = aM
	y = Z
	ac = aa
	goto i
l:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < V {
		goto H
	}
	x = f
	ab = E
	y = f
	ac = V
	goto i
F:
	if y != ac {
		goto d
	}
	ah = 0
	aT = m.G0
	m.G0 = aT - 32
	aU = m.G0
	if aU < ah {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < aV {
		goto L
	}
M:
	aY = m.G0
	m.G0 = aY + 32
	goto d
G:
	if y <= 0 {
		goto d
	}
	ae = 0
	aN = m.G0
	m.G0 = aN - 32
	aO = m.G0
	if aO < ae {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < aP {
		goto O
	}
P:
	aS = m.G0
	m.G0 = aS + 32
	goto d
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	z = l1 + 40
	af = ae
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn21096(m, aQ)
	a = m.M
	ag = af + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag < aR {
		z = z + 4
		af = ag
		goto Q
	}
	goto P
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = l1 + 40
	ai = ah
R:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn21096(m, aW)
	a = m.M
	aj = ai + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aj < aX {
		A = A + 4
		ai = aj
		goto R
	}
	goto M
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 2 <= ao {
		goto S
	}
	k = an
T:
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be
	bl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bl
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	e = 0
	goto b
n:
	a8 = Fn21080(m, l0, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a8
	goto b
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = al
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	if a6 == 0 {
		goto U
	}
V:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(al == am)
	bk = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bk
	e = am
	goto b
p:
	a2 = Fn21079(m, l0, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = a2
	goto b
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a7
	goto V
S:
	ap = ao - 1
	D = l1 + 44
	c = an
W:
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ba != 0 {
		d = c
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb != 0 {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(j)+24))
	o = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bc == 0 {
		goto X
	}
	if n < o {
		d = c
		goto e
	}
	if o < n {
		goto f
	}
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bd != 0 {
		d = c
		goto e
	}
f:
	d = j
e:
	aq = ap - 1
	if aq != 0 {
		ap = aq
		D = D + 4
		c = d
		goto W
	}
	k = d
	goto T
X:
	if o < n {
		d = c
		goto e
	}
	if o <= n {
		goto Y
	}
	goto f
	goto f
}
func Fn21565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, F, d, G, o, g, H, p, I, J, K, L, q, k int32
	var N, O, r, P, Q, s, R, e, j, S, h, T, t, U, V, W int32
	var X, Y, Z, aa, ab, ac, u, c, ad, v, ae, af, ag, w, ah, ai int32
	var aj, x, ak, f, al, am, y, an, ao, ap, aq, ar, l, as, at, n int32
	var au, z, av, aw, ax, ay, az, A, aA, aB, B, aC, aD, aE, C, aF int32
	var aG, aH, i int32
	D = m.G0
	b = D - 80
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if E&1 != 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	o = G & 254
	if o == 4 {
		goto r
	}
	g = 9028947
s:
	if l1 == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if H&8 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn21452(m, l1, l0, 8580213, b - -64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	q = base.B2i32(o == 4)
v:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto w
	}
x:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(s)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if R&1 == s {
		goto y
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	B = 1
	aC = aB | B
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(B)
j:
	i = 0
d:
	m.G0 = b + 80
	return i
q:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(F)
	goto j
r:
	g = 9065776
	goto s
t:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if I <= 0 {
		goto c
	}
	goto u
a:
	return 0
w:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	r = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, k, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Q != 1 {
		goto j
	}
	goto x
k:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	aH = aG | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aH)
	goto v
b:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = Fn21445(m, l0, aE, 10, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if C != 0 {
		i = C
		goto d
	}
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn21447(m, l1, 8901942, b+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = 7
	goto d
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto l
	}
	j = 0
	S = m.G0
	h = S - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	if l1 == j {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if T&8 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if t != 0 {
		goto A
	}
	if e != 0 {
		goto m
	}
	c = j
n:
	m.G0 = h + 16
	if c == 0 {
		goto l
	}
	if l1 == 0 {
		goto B
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ad&8 == 0 {
		f = c
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if v != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn21450(m, l1, 8907834, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = c
f:
	al = Fn27948(m, f, 9210453)
	a = m.M
	if al != 0 {
		l = f
		goto o
	}
	if l1 == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if am&8 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if y != 0 {
		goto E
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ap <= 0 {
		goto b
	}
	Fn21452(m, l1, l0, 9210498, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
o:
	as = Fn27948(m, l, 9205069)
	a = m.M
	if as != 0 {
		goto z
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at == 1 {
		goto G
	}
	n = 11
H:
	if l1 == 0 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if au&8 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if z != 0 {
		goto I
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n - 10
	Fn21452(m, l1, l0, 8952488, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = Fn21445(m, l0, az, n, q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if A != 0 {
		i = A
		goto d
	}
	goto k
B:
	ar = Fn27948(m, c, 9210453)
	a = m.M
	if ar == 0 {
		goto b
	}
	l = c
	goto o
l:
	if l1 == 0 {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ag&8 == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if w != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn21450(m, l1, 8907811, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = (aj - 1) & 255
	if 7 < uint32(x) {
		f = 9205069
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[93])))
	f = ak
	goto f
i:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l1, 15, 0, h+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aa != 0 {
		goto L
	}
	u = ac
M:
	c = u
	goto n
m:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W <= 0 {
		goto i
	}
	Fn21452(m, l1, e, 9068681, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto i
e:
	if e == 0 {
		c = j
		goto n
	}
	goto i
A:
	if e == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if U <= 0 {
		goto e
	}
	goto m
L:
	u = 0
	goto M
C:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ae <= 0 {
		f = c
		goto f
	}
	goto D
J:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ah <= 0 {
		goto h
	}
	goto K
E:
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if an <= 0 {
		goto b
	}
	goto F
G:
	n = 10
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if av <= 0 {
		goto g
	}
	goto p
	goto p
}
func Fn22398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, u, ai, aj, ak, p, v, l, n, al, w, am, x, an, y int32
	var ao, c, z, ap, d, A, B, aq, ar, C, as, at, au, D, av, aw int32
	var e, E, F, ax, ay, G, az, aA, aB, H, aC, aD, f, I, J, aE int32
	var aF, K, aG, aH, aI, L, aJ, aK, g, N, O, aL, P, aM, aN, aO int32
	var Q, aP, aQ, h, R, S, aR, aS, T, aT, aU, aV, U, aW, aX, q int32
	var i, V, r, aY, W, aZ, a0, X, a1, a2, a3, Y, a4, a5, j, Z int32
	var aa, a6, ab, a7, a8, a9, ac, ba, bb, ad, s, k, ae, t, bc, bd int32
	var be, af, bf, bg, bh, ag, bi, bj, ah int32
	o = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+72)))
	if b == o {
		goto k
	}
l:
	p = o
	v = o
m:
	l = 1
	n = p + b
	al = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 255 < uint32(al) {
		goto n
	}
	w = v
o:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	if 255 < uint32(am) {
		goto p
	}
	x = w
q:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(n+4))))
	if 255 < uint32(an) {
		goto r
	}
	y = x
s:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(n+6))))
	if 255 < uint32(ao) {
		goto t
	}
	c = y
u:
	z = p + 8
	if z != 128 {
		p = z
		v = c
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ap == 0 {
		goto v
	}
w:
	return c
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 52
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.T0[aj].(func(*base.Module, int32))(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto l
	}
a:
	return 0
n:
	w = l
	goto o
p:
	x = l
	goto q
r:
	y = l
	goto s
t:
	c = l
	goto u
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A + B
	aq = 255
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = ar - B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	if C != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 24
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[av].(func(*base.Module, int32))(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E + F
	ax = 219
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = ay - F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	if G != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 24
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[aC].(func(*base.Module, int32))(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I + J
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = aF - J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	if K != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 24
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	if c != 0 {
		goto x
	}
	O = 67
y:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = aL - 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	if P != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 24
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R + S
	aR = c<<4 + l1
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = aS - S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	if T != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 24
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	m.T0[aW].(func(*base.Module, int32))(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	if c != 0 {
		goto z
	}
	s = -256
A:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + t
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+bc<<(uint(t)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = be - t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = af
	if af != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = 24
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.T0[bi].(func(*base.Module, int32))(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	ah = s + 4
	if ah != 0 {
		s = ah
		goto A
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	goto w
x:
	O = -125
	goto y
z:
	q = -256
B:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = V + r
	aY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b+aY<<(uint(r)%32)))))
	aZ = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = a0 - r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	if X != 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = 24
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.T0[a4].(func(*base.Module, int32))(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + aa
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(W)
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = a6 - aa
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	if ab != 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = 24
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.T0[ba].(func(*base.Module, int32))(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
j:
	ad = q + 4
	if ad != 0 {
		q = ad
		goto B
	}
	goto h
	goto h
}
func Fn22569(m *base.Module, l0 int32) {
	a := m.M
	var j, ab, ac, k, ad, ae, af, ag, p, ah, ai, aj, q, ak, r, l int32
	var al, b, c, e, n, s, t, d, am, an, ao, ap, aq, ar, as, at int32
	var au, av, f, g, u, h, i, aw, ax, v, w, x, ay, y, az, z int32
	var A, B, aA, aB, C, D, E, aC, aD, F, G, H, aE, aF, I, J int32
	var K, aG, aH, L, N, O, aI, aJ, P, Q, R, aK, aL, S, T, U int32
	var aM, aN, V, W, X, o, Y, Z, aa, aO int32
	j = 0
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ad != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	aO = m.G0
	m.G0 = aO + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ag == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+136))
	if p == 0 {
		goto e
	}
	r = p
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l <= 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = r
	c = j
	e = l
	n = al + 76
	s = j
	t = j
g:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if am == 0 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if an == 0 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if ao == 0 {
		goto a
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	if ap == 0 {
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	if aq == 0 {
		goto a
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ar == 0 {
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if as == 0 {
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if at == 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	if au == 0 {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if av == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	g = f + c
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = -1
	i = b + l*40
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aw {
		goto h
	}
	v = h
i:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = v
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(b+w))) = x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= ay {
		goto j
	}
	z = h
k:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = z
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(b+A))) = B
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aA {
		goto l
	}
	C = h
m:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = C
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(g+D)))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = E
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aC {
		goto n
	}
	F = h
o:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = F
	G = 16
	H = *(*int32)(unsafe.Add(a, uint32(g+G)))
	*(*int32)(unsafe.Add(a, uint32(b+G))) = H
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aE {
		goto p
	}
	I = h
q:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = I
	J = 20
	K = *(*int32)(unsafe.Add(a, uint32(g+J)))
	*(*int32)(unsafe.Add(a, uint32(b+J))) = K
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aG {
		goto r
	}
	L = h
s:
	*(*int32)(unsafe.Add(a, uint32(i+24))) = L
	N = 24
	O = *(*int32)(unsafe.Add(a, uint32(g+N)))
	*(*int32)(unsafe.Add(a, uint32(b+N))) = O
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aI {
		goto t
	}
	P = h
u:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = P
	Q = 28
	R = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	*(*int32)(unsafe.Add(a, uint32(b+Q))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aK {
		goto v
	}
	S = h
w:
	*(*int32)(unsafe.Add(a, uint32(i+32))) = S
	T = 32
	U = *(*int32)(unsafe.Add(a, uint32(g+T)))
	*(*int32)(unsafe.Add(a, uint32(b+T))) = U
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aM {
		goto x
	}
	V = h
y:
	*(*int32)(unsafe.Add(a, uint32(i+36))) = V
	W = 36
	X = *(*int32)(unsafe.Add(a, uint32(g+W)))
	*(*int32)(unsafe.Add(a, uint32(b+W))) = X
	if X|U|(R|(O|(K|(H|(E|(x|B)))))) != 0 {
		goto z
	}
	o = s
A:
	Y = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y < Z {
		b = b + 40
		c = c + 256
		e = Z
		n = n + 84
		s = o
		t = Y
		goto g
	}
	if o != 0 {
		aa = 15304
		goto B
	}
a:
	aa = 15300
B:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aa
	goto d
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, ah*80)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+136)) = q
		r = q
		goto f
	}
	return
h:
	ax = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+4)))
	v = ax
	goto i
j:
	y = 8
	az = *(*int32)(unsafe.Add(a, uint32(f+e<<(uint(y)%32)+c+y)))
	z = az
	goto k
l:
	aB = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+12)))
	C = aB
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+16)))
	F = aD
	goto o
p:
	aF = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+20)))
	I = aF
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+24)))
	L = aH
	goto s
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+28)))
	P = aJ
	goto u
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+32)))
	S = aL
	goto w
x:
	aN = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+36)))
	V = aN
	goto y
z:
	o = 1
	goto A
}
func Fn22575(m *base.Module, l0 int32) {
	a := m.M
	var j, ab, ac, k, ad, ae, af, ag, p, ah, ai, aj, q, ak, r, l int32
	var al, b, c, e, n, s, t, d, am, an, ao, ap, aq, ar, as, at int32
	var au, av, f, g, u, h, i, aw, ax, v, w, x, ay, y, az, z int32
	var A, B, aA, aB, C, D, E, aC, aD, F, G, H, aE, aF, I, J int32
	var K, aG, aH, L, N, O, aI, aJ, P, Q, R, aK, aL, S, T, U int32
	var aM, aN, V, W, X, o, Y, Z, aa, aO int32
	j = 0
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ad != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	aO = m.G0
	m.G0 = aO + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ag == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+136))
	if p == 0 {
		goto e
	}
	r = p
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l <= 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = r
	c = j
	e = l
	n = al + 76
	s = j
	t = j
g:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if am == 0 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if an == 0 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if ao == 0 {
		goto a
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	if ap == 0 {
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	if aq == 0 {
		goto a
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ar == 0 {
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if as == 0 {
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if at == 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	if au == 0 {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if av == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	g = f + c
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = -1
	i = b + l*40
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aw {
		goto h
	}
	v = h
i:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = v
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(b+w))) = x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= ay {
		goto j
	}
	z = h
k:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = z
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(b+A))) = B
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aA {
		goto l
	}
	C = h
m:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = C
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(g+D)))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = E
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aC {
		goto n
	}
	F = h
o:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = F
	G = 16
	H = *(*int32)(unsafe.Add(a, uint32(g+G)))
	*(*int32)(unsafe.Add(a, uint32(b+G))) = H
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aE {
		goto p
	}
	I = h
q:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = I
	J = 20
	K = *(*int32)(unsafe.Add(a, uint32(g+J)))
	*(*int32)(unsafe.Add(a, uint32(b+J))) = K
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aG {
		goto r
	}
	L = h
s:
	*(*int32)(unsafe.Add(a, uint32(i+24))) = L
	N = 24
	O = *(*int32)(unsafe.Add(a, uint32(g+N)))
	*(*int32)(unsafe.Add(a, uint32(b+N))) = O
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aI {
		goto t
	}
	P = h
u:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = P
	Q = 28
	R = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	*(*int32)(unsafe.Add(a, uint32(b+Q))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aK {
		goto v
	}
	S = h
w:
	*(*int32)(unsafe.Add(a, uint32(i+32))) = S
	T = 32
	U = *(*int32)(unsafe.Add(a, uint32(g+T)))
	*(*int32)(unsafe.Add(a, uint32(b+T))) = U
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aM {
		goto x
	}
	V = h
y:
	*(*int32)(unsafe.Add(a, uint32(i+36))) = V
	W = 36
	X = *(*int32)(unsafe.Add(a, uint32(g+W)))
	*(*int32)(unsafe.Add(a, uint32(b+W))) = X
	if X|U|(R|(O|(K|(H|(E|(x|B)))))) != 0 {
		goto z
	}
	o = s
A:
	Y = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y < Z {
		b = b + 40
		c = c + 256
		e = Z
		n = n + 84
		s = o
		t = Y
		goto g
	}
	if o != 0 {
		aa = 15311
		goto B
	}
a:
	aa = 15307
B:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aa
	goto d
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, ah*80)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+136)) = q
		r = q
		goto f
	}
	return
h:
	ax = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+4)))
	v = ax
	goto i
j:
	y = 8
	az = *(*int32)(unsafe.Add(a, uint32(f+e<<(uint(y)%32)+c+y)))
	z = az
	goto k
l:
	aB = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+12)))
	C = aB
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+16)))
	F = aD
	goto o
p:
	aF = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+20)))
	I = aF
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+24)))
	L = aH
	goto s
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+28)))
	P = aJ
	goto u
v:
	aL = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+32)))
	S = aL
	goto w
x:
	aN = *(*int32)(unsafe.Add(a, uint32(f+e<<8+c+36)))
	V = aN
	goto y
z:
	o = 1
	goto A
}
func Fn22751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, j, q, r, s, aF, aG, aH, t, aI, J, u, K, L, N int32
	var aJ, aK, aL, O, P, Q, v, R, S, T, U, c, e, f, w, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, g, aM, k, h, i, aN, d int32
	var aO, af, ag, ah, aP, ai, aQ, aR, aS, x, aj, aT, aU, aV, ak, al int32
	var am, an, aW, ao, y, ap, z, aX, l, A, aY, n, aZ, o, B, C int32
	var aq, ar, as, at, au, p, D, av, E, F, aw, ax, ay, az, aA, G int32
	var aB, H, aC, aD int32
	var aE int64
	I = 0
	if I < l3 {
		goto a
	}
b:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l3 != 1 {
		goto d
	}
	G = p
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if G != 0 {
		goto f
	}
	H = aB
g:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	aD = base.B2i32(G == aC)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = j * 12
	if j == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = j - 1
	u = I
i:
	K = u << 2
	L = *(*int32)(unsafe.Add(a, uint32(l2+K)))
	N = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ != 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = 1
	P = N
	Q = aL
	v = 3
	R = O
	S = L
	T = O
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	U = 1
	c = 0
	e = P
	f = Q
	w = S
	V = c
	W = c
	X = c
	Y = c
	Z = c
	aa = c
	ab = c
	ac = c
	ad = c
	ae = j
l:
	g = f + v<<2
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	k = 8
	h = 4
	i = 2
	aN = *(*int32)(unsafe.Add(a, uint32(t+(V+aM+k)>>(uint(h)%32)<<(uint(i)%32))))
	d = 1
	aO = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	af = int32(*(*int16)(unsafe.Add(a, uint32(r+aN<<(uint(d)%32)+aO<<(uint(d)%32)))))
	ag = 7
	ah = af >> (uint(ag) % 32)
	aP = *(*int32)(unsafe.Add(a, uint32(aI+ah<<(uint(i)%32))))
	ai = g + h
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	aR = *(*int32)(unsafe.Add(a, uint32(t+(W+aQ+k)>>(uint(h)%32)<<(uint(i)%32))))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(e+i))))
	x = int32(*(*int16)(unsafe.Add(a, uint32(r+aR<<(uint(d)%32)+aS<<(uint(d)%32)))))
	aj = g + k
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	aU = *(*int32)(unsafe.Add(a, uint32(t+(X+aT+k)>>(uint(h)%32)<<(uint(i)%32))))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(e+h))))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(r+aU<<(uint(d)%32)+aV<<(uint(d)%32)))))
	al = ak >> (uint(ag) % 32)
	am = aP + x&-64 + al<<(uint(d)%32)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if an != 0 {
		goto m
	}
	Fn22755(m, l0, ah, x>>6, al)
	a = m.M
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	ao = aW
n:
	y = 1
	ap = ao&65535 - y
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ap)
	z = ap << (uint(y) % 32)
	aX = int32(*(*int16)(unsafe.Add(a, uint32(aF+z))))
	l = ak - aX
	A = 3
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l*A + aa
	aY = int32(*(*int16)(unsafe.Add(a, uint32(z+aG))))
	n = x - aY
	*(*int32)(unsafe.Add(a, uint32(f+4))) = n*A + Z
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(z+aH))))
	o = af - aZ
	*(*int32)(unsafe.Add(a, uint32(f))) = o*A + Y
	B = 7
	C = 5
	aq = l*C + ad
	ar = n*C + ac
	as = o*C + ab
	at = ae - y
	if at != 0 {
		e = e + v<<(uint(U)%32)
		f = g
		w = w + T<<(uint(U)%32)
		V = o * B
		W = n * B
		X = l * B
		Y = as
		Z = ar
		aa = aq
		ab = o
		ac = n
		ad = l
		ae = at
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	*(*int32)(unsafe.Add(a, uint32(aj))) = aq
	*(*int32)(unsafe.Add(a, uint32(ai))) = ar
	au = u + 1
	if au != l3 {
		u = au
		goto i
	}
	goto b
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P = N + J*6
	Q = aK + q + 12
	v = -3
	R = 0
	S = L + J<<1
	T = -1
	goto k
m:
	ao = an
	goto n
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = D + q + 12
	if p != 0 {
		goto o
	}
	E = av
p:
	if p != 0 {
		goto q
	}
	F = D
r:
	aw = l3 & 2147483646
s:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ax
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = aE
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(E))) = aE
	ay = aw - 2
	if ay != 0 {
		aw = ay
		goto s
	}
	az = 0
	aA = base.B2i32(p != az)
	if l3&1 == az {
		aD = aA
		goto h
	}
	G = aA
	goto e
o:
	E = D
	goto p
q:
	F = av
	goto r
f:
	H = aB + q + 12
	goto g
}
func Fn22834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, b, at, H, au, av, aw, ax, ay, az, I, aA, i, aB, J, q int32
	var K, e, aC, f, aD, aE, aF, r, L, aG, N, O, aH, s, P, aI int32
	var Q, j, aJ, R, S, t, u, v, w, T, U, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, V, k, aV, W, x, X, g, y, h, c int32
	var Y, aW, Z, l, aa, aX, aY, aZ, a0, a1, ab, a2, ac, z, A, ad int32
	var a3, a4, a5, a6, n, a7, a8, ae, B, af, a9, ag, o, p, ah, C int32
	var ai, D, ba, bb, E, F, aj, bc, bd, be, bf, bg, d, ak, bh, al int32
	var am, an, bi, bj, bk, bl int32
	var ao, ap, aq, ar, G float64
	as = m.G0
	b = as - 32
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < at {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+24))
	m.T0[av].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, H, ao, 0, b+20, b+16, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ax {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 282578783371521
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 72057598349672448
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = base.F64_add(ao, base.F64_convert_i32_s(ay+az))
	I = b + 12
	aq = base.F64_convert_i32_s(int32(86400000))
	ar = base.F64_floor(base.F64_div(ap, aq))
	if I != 0 {
		goto h
	}
i:
	G = base.F64_add(ar, float64(2.440588e+06))
	if base.F64_gt(G, float64(2.147483647e+09))|base.F64_lt(G, float64(-2.147483648e+09)) != 0 {
		goto j
	}
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+120)) = uint8(aA)
	i = base.I32_trunc_sat_f64_s(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aB {
		goto c
	}
	J = i + -2440588
	*(*int32)(unsafe.Add(a, uint32(b+28))) = J
	if 1^base.B2i32(J < i) != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = l0 + 152
	e = l0 + 158
	aC = m.G0
	f = aC - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	aD = Fn23282(m, q, e, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aE {
		goto f
	}
	aF = Fn25721(m, q, 719162, f+12)
	a = m.M
	if aF != 0 {
		goto l
	}
	r = 0
	L = 1
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = base.I32_rem_s(aG+L, int32(7))
	if N < r {
		goto m
	}
	O = L
n:
	aH = O + N
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(aH)
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	if s&3 != 0 {
		goto o
	}
	aI = base.I32_rem_s(s, int32(100))
	if aI != 0 {
		goto p
	}
	j = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	aJ = base.I32_rem_s(s, int32(400))
	if aJ != 0 {
		goto q
	}
	R = j
	S = base.B2i32(60 < j)
r:
	t = 12
	u = S
	v = R
	w = 1
g:
	if u != 0 {
		goto s
	}
	T = 0
t:
	U = base.I32_div_s((T+v)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(l0+156))) = uint8(U)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t<<1+U<<24>>23)+uint32(_consts[95]))))
	aM = aK - aL
	*(*uint8)(unsafe.Add(a, uint32(l0+157))) = uint8(aM)
f:
	m.G0 = f + 16
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aN {
		goto c
	}
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+107)) = uint8(aO)
	aP = int32(*(*int8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+192))
	m.T0[aS].(func(*base.Module, int32, int32, int32))(m, l0, aQ, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aU {
		goto d
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+118)) = uint8(V)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	W = int32(uint32(aV)>>3) & 15
	x = k - W
	if x < 0 {
		goto u
	}
	X = V
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = X + x
	g = 7
	y = base.I32_rem_s(x+g, g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = base.I32_rem_s(k-(W+c)+7001, g)
	aW = base.I32_div_s(c+Y-1, g)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	l = aW + base.B2i32(uint32(Z) <= uint32(g-Y))
	if l == 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+168))
	n = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a8 {
		goto d
	}
	if c < n-5 {
		o = h
		p = l
		goto e
	}
	ae = 7
	B = base.I32_rem_s(y-c+n, ae)
	if B < 0 {
		goto x
	}
	af = B
y:
	if uint32(6-af) < uint32(Z) {
		o = h
		p = l
		goto e
	}
	a9 = base.B2i32(n < c-y+7)
	if n < c-y+7 {
		goto z
	}
	ag = l
A:
	o = a9 + h
	p = ag
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = 1
	ai = ah - C
	D = 7
	ba = base.I32_div_s(ai, D)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ba + C
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	E = base.I32_rem_s(k-(ah+int32(uint32(bb)>>3)&15)+C, D)
	if E < 0 {
		goto B
	}
	F = E
C:
	aj = 7
	bc = base.I32_div_s(F+ai, aj)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bc + base.B2i32(bd <= aj-F)
d:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < be {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bg
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	ak = base.I32_div_s(d, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ak
	bh = base.I32_div_s(d, int32(43200000))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bh
	al = 1000
	am = base.I32_div_s(d, al)
	an = 60
	bi = base.I32_rem_s(am, an)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bi
	bj = base.I32_div_s(d, int32(60000))
	bk = base.I32_rem_s(bj, an)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d - am*al
	bl = base.I32_rem_s(base.I32_extend16_s(ak), int32(12))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bl
a:
	m.G0 = b + 32
	return
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(ap), base.F64_mul(ar, aq)))
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto f
m:
	O = 8
	goto n
o:
	P = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	t = r
	u = base.B2i32(59 < P)
	v = P
	w = 2
	goto g
p:
	Q = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	R = Q
	S = base.B2i32(60 < Q)
	goto r
q:
	t = r
	u = base.B2i32(59 < j)
	v = j
	w = 2
	goto g
s:
	T = w
	goto t
u:
	X = 8
	goto v
w:
	aa = h - 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+168))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l0, aa, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a1 {
		goto d
	}
	ab = aZ + c
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	ac = 7
	z = base.I32_rem_s(k-(ab+int32(uint32(a2)>>3)&15)+1, ac)
	if z < 0 {
		goto D
	}
	A = z
E:
	ad = 7
	a3 = base.I32_div_s(ab+A-1, ad)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	o = aa
	p = a3 + base.B2i32(a4 <= ad-A)
	goto e
D:
	A = z + ac
	goto E
x:
	af = B + ae
	goto y
z:
	ag = 1
	goto A
B:
	F = E + D
	goto C
}
func Fn22858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, ag, g, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, b, aw, ax, ay, az, B, aA, C, e, c, j, D, k, l int32
	var n, o, E, p, F, q, G, H, I, J, h, K, L, N, O, aB int32
	var P, r, aC, Q, R, aD, S, f, d, s, T, t, u, v, w, U int32
	var x, V, y, W, X, Y, Z, i, aa, ab, ac, ad, aE, ae, aF, z int32
	var af, aG int32
	A = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < ah {
		goto c
	}
	ai = Fn27955(m, l1)
	a = m.M
	if ai != 3 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 77 {
		goto b
	}
	ak = Fn27948(m, l1, 9203843)
	a = m.M
	if ak == 0 {
		goto d
	}
	al = Fn27948(m, l1, 9194616)
	a = m.M
	if al == 0 {
		goto e
	}
	am = Fn27948(m, l1, 9187183)
	a = m.M
	if am == 0 {
		goto f
	}
	an = Fn27948(m, l1, 9182263)
	a = m.M
	if an == 0 {
		goto g
	}
	ao = Fn27948(m, l1, 9176355)
	a = m.M
	if ao == 0 {
		goto h
	}
	ap = Fn27948(m, l1, 9173532)
	a = m.M
	if ap == 0 {
		goto i
	}
	aq = Fn27948(m, l1, 9165737)
	a = m.M
	if aq == 0 {
		goto j
	}
	ar = Fn27948(m, l1, 9163355)
	a = m.M
	if ar == 0 {
		goto k
	}
	as = Fn27948(m, l1, 9159220)
	a = m.M
	if as == 0 {
		goto l
	}
	at = Fn27948(m, l1, 9208464)
	a = m.M
	if at == 0 {
		goto m
	}
	au = Fn27948(m, l1, 9203361)
	a = m.M
	if au == 0 {
		goto n
	}
	av = Fn27948(m, l1, 9192205)
	a = m.M
	if av != 0 {
		goto b
	}
	b = 11
a:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aw&8 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if B == 127 {
		goto q
	}
	r = B
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Q = aC & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Q)
	R = r + 1
	if R&255 == 127 {
		goto s
	}
	z = R
	af = Q
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(z)
	aG = z + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aG)
c:
	m.G0 = g + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
d:
	b = 0
	goto a
e:
	b = 1
	goto a
f:
	b = 2
	goto a
g:
	b = 3
	goto a
h:
	b = 4
	goto a
i:
	b = 5
	goto a
j:
	b = 6
	goto a
k:
	b = 7
	goto a
l:
	b = 8
	goto a
m:
	b = 9
	goto a
n:
	b = 10
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	m.T0[ay].(func(*base.Module, int32, int32))(m, l0, g+12)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto p
	}
	return
q:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aA)
	C = A
u:
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	j = 127
	D = -1
v:
	k = l0 + c
	l = int32(*(*int8)(unsafe.Add(a, uint32(k+102))))
	n = int32(*(*int8)(unsafe.Add(a, uint32(k+101))))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k+100))))
	E = base.B2i32(e < o) & base.B2i32(o < j)
	if E != 0 {
		goto w
	}
	p = j
x:
	F = base.B2i32(e < n) & base.B2i32(n < p)
	if F != 0 {
		goto y
	}
	q = p
z:
	G = base.B2i32(e < l) & base.B2i32(l < q)
	if G != 0 {
		goto A
	}
	H = q
B:
	if E != 0 {
		goto C
	}
	I = D
D:
	if F != 0 {
		goto E
	}
	J = I
F:
	if G != 0 {
		goto G
	}
	h = J
H:
	K = c + 3
	if K != 24 {
		c = K
		j = H
		D = h
		goto v
	}
	if h < 0 {
		P = e
		goto I
	}
	L = 1
	N = e + L
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(h+(l0+100)))) = uint8(N)
	O = C + L
	if O != 24 {
		C = O
		goto u
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	P = aB
I:
	r = P + 1
	goto r
w:
	p = o
	goto x
y:
	q = n
	goto z
A:
	H = l
	goto B
C:
	I = c
	goto D
E:
	J = c + 1
	goto F
G:
	h = c + 2
	goto H
s:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aD)
	S = 0
J:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	s = 127
	T = -1
K:
	t = l0 + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(t+102))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(t+101))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(t+100))))
	U = base.B2i32(f < w) & base.B2i32(w < s)
	if U != 0 {
		goto L
	}
	x = s
M:
	V = base.B2i32(f < v) & base.B2i32(v < x)
	if V != 0 {
		goto N
	}
	y = x
O:
	W = base.B2i32(f < u) & base.B2i32(u < y)
	if W != 0 {
		goto P
	}
	X = y
Q:
	if U != 0 {
		goto R
	}
	Y = T
S:
	if V != 0 {
		goto T
	}
	Z = Y
U:
	if W != 0 {
		goto V
	}
	i = Z
W:
	aa = d + 3
	if aa != 24 {
		d = aa
		s = X
		T = i
		goto K
	}
	if i < 0 {
		ae = f
		goto X
	}
	ab = 1
	ac = f + ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(i+(l0+100)))) = uint8(ac)
	ad = S + ab
	if ad != 24 {
		S = ad
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ae = aE
X:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	z = ae + 1
	af = aF & -12
	goto t
L:
	x = w
	goto M
N:
	y = v
	goto O
P:
	X = u
	goto Q
R:
	Y = d
	goto S
T:
	Z = d + 1
	goto U
V:
	i = d + 2
	goto W
}
func Fn23155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bG, b, bH, bI, bJ, bK, A, aK, bL, aL, B, aM, ai, bM, bN, P int32
	var bO, aN, aj, bP, bQ, C, Q, aO, ak, aP, bR, aQ, bS, bT, aR, aS int32
	var aT, bU, bV, bW, bX, bY, al, D, bZ, aU, E, aV, am, b0, b1, R int32
	var b2, aW, an, b3, b4, F, S, aX, ao, aY, b5, aZ, b6, b7, a0, a1 int32
	var ap, j, aq, T, a2, a3, b8, b9, ca, cb, cc, G, cd, ce, cf, cg int32
	var ch, ci, c, k, cj, U, ck, cl, cm, cn, co, u, V, a4, cp, cq int32
	var W, a5, cr, f, a6, cs, ct, cu, cv, cw, cx, cy, a7, cz, a8, cA int32
	var a9, l, cB, cC, cD, cE, cF, H, ar, X, cG, cH, v, as, at, cI int32
	var ba, au, bb, bc, cJ, bd, cK, cL, be, cM, cN, cO, cP, d, n, cQ int32
	var Y, cR, cS, cT, cU, cV, w, Z, bf, cW, cX, aa, bg, cY, g, bh int32
	var cZ, c0, c1, c2, c3, c4, c5, bi, c6, bj, c7, bk, o, c8, c9, bl int32
	var da, db, dc, dd, de, e, p, df, ab, dg, dh, di, dj, dk, x, ac int32
	var bm, dl, dm, ad, bn, dn, h, bo, do, dp, dq, dr, ds, dt, du, bp int32
	var dv, bq, dw, br, q, dx, dy, i, y, r, I, s, av, dz, bs, J int32
	var bt, aw, dA, dB, ae, dC, ax, dD, dE, K, af, bu, ay, bv, dF, bw int32
	var dG, dH, bx, az, dI, by, aA, aB, z, dJ, dK, aC, aD, bz, dL, dM int32
	var dN, dO, L, t, aE, dP, bA, N, bB, aF, dQ, dR, ag, dS, aG, dT int32
	var dU, O, ah, bC, aH, bD, dV, bE, dW, dX, bF, aI, aJ, dY int32
	_, _, _ = cB, c8, dx
	bG = m.G0
	b = bG - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	m.T0[bI].(func(*base.Module, int32, int32, int32))(m, b+124, l2, l4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bK {
		goto b
	}
	A = b + 124
	aK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bL <= aK {
		aS = aK
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL != 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = 0
	aj = *(*int32)(unsafe.Add(a, uint32(bO+aN)))
	if aN <= aj {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	C = P
	Q = bQ + aj&2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = Q
	aO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aO != 0 {
		goto I
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+0)))
	aR = bT
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aR
	aS = 1
F:
	if aS == 0 {
		goto b
	}
	aT = 0
K:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	m.T0[bW].(func(*base.Module, int32, int32, int32))(m, b+100, l2, l4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bY {
		goto b
	}
	al = 0
	D = b + 100
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bZ <= al {
		a1 = al
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if aU != 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aW = 0
	an = *(*int32)(unsafe.Add(a, uint32(b2+aW)))
	if aW <= an {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	F = R
	S = b4 + an&2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = S
	aX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aX != 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+0)))
	a0 = b7
P:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a0
	a1 = 1
L:
	if a1 == 0 {
		goto Q
	}
	ap = 0
	j = ap
	aq = ap
	T = -1
	a2 = ap
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	b8 = Fn27948(m, a3, 8896889)
	a = m.M
	if b8 == 0 {
		goto S
	}
	da = Fn27948(m, a3, 8916047)
	a = m.M
	if da != 0 {
		i = j
		y = aq
		r = T
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+16))
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+20, l4)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	e = b + 36
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	df = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	ab = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if ab == 0 {
		goto T
	}
	if p < -1 {
		goto l
	}
	if 0&base.B2i32(p == -1) != 0 {
		goto l
	}
	if p == -1 {
		goto U
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(ab+p<<1))))
	if dh != 0 {
		goto l
	}
	x = p
	ac = 8
r:
	if x <= 1023 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bm = ac | -32
W:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x + 1
s:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ad < 0 {
		goto X
	}
	bn = ad >> 5
Y:
	switch bn - 1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
c:
	q = -1
d:
	dx = Fn26647(m, e)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	i = j
	y = aq
	r = q
k:
	I = b + 100
	s = a2 + 1
	av = 0
	if s < av {
		az = av
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if dz <= s {
		az = av
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if bs != 0 {
		goto ab
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(dC+s<<2)))
	if 0 <= ax {
		goto ac
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	K = ae
	af = dE + ax&2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = af
	bu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bu != 0 {
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+s<<2)))
	bx = dH
ae:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bx
	az = 1
t:
	if az != 0 {
		j = i
		aq = y
		T = r
		a2 = s
		goto R
	}
	if y < 2 {
		goto af
	}
	if r == -1 {
		goto ag
	}
	by = r
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	aD = i
	bz = y
ai:
	*(*int32)(unsafe.Add(a, uint32(aD+bz<<2))) = -1
	dL = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn26378(m, dL, bU, aD, l4)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn25407(m, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if 0 < dN {
		goto b
	}
	L = b + 124
	t = aT + 1
	aE = 0
	if t < aE {
		aI = aE
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if dP <= t {
		aI = aE
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if bA != 0 {
		goto aj
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(dS+t<<2)))
	if 0 <= aG {
		goto ak
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	O = ag
	ah = dU + aG&2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = ah
	bC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bC != 0 {
		goto al
	}
	dW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+t<<2)))
	bF = dX
am:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bF
	aI = 1
u:
	if aI == 0 {
		goto b
	}
	aT = t
	goto K
a:
	return
b:
	m.G0 = b + 160
	return
G:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aL+0))))
	if !(ai < aM) {
		bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
		C = B
		Q = bN + ai - aM
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	Q = bM + ai
	goto i
H:
	bP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	C = P
	Q = bP + aj
	goto i
I:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aO+0))))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if aP <= ak {
		goto an
	}
	aQ = ak
ao:
	aR = aQ | 1610612736
	goto J
an:
	bR = *(*int32)(unsafe.Add(a, uint32(C)+28))
	aQ = bR + (ak - aP)
	goto ao
ap:
	Fn25407(m, aJ)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
o:
	goto ap
v:
	z = Fn25405(m, 12)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if z == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	Fn25407(m, aA)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if aB == -1 {
		goto ar
	}
	aC = aB
as:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	aD = z
	bz = 2
	goto ai
M:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+20))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(aU+0))))
	if !(am < aV) {
		b1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
		F = E
		S = b1 + am - aV
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = E
	S = b0 + am
	goto j
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	F = R
	S = b3 + an
	goto j
O:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(aX+0))))
	aY = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if aY <= ao {
		goto at
	}
	aZ = ao
au:
	a0 = aZ | 1610612736
	goto P
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aZ = b5 + (ao - aY)
	goto au
Q:
	aA = al
	aB = -1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aJ = j
	goto o
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto av
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	m.T0[cE].(func(*base.Module, int32, int32, int32))(m, b+20, l2, l4)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H < -1 {
		goto w
	}
	ar = H<<2 + 8
	X = Fn25405(m, ar)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if X == 0 {
		goto w
	}
	if ar != 0 {
		goto aw
	}
ax:
	Fn25407(m, j)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if 0 < H {
		goto ay
	}
az:
	i = X
	y = H + 1
	r = T
	goto k
av:
	G = Fn25405(m, 12)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if G == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	Fn25407(m, j)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+20, l4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	c = b + 36
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cj = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	U = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if U == 0 {
		goto aB
	}
	if k < -1 {
		goto p
	}
	if 0&base.B2i32(k == -1) != 0 {
		goto p
	}
	if k == -1 {
		goto aC
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(U+k<<1))))
	if cl != 0 {
		goto p
	}
	u = k
	V = 8
x:
	if u <= 1023 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	a4 = V | -32
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 1
y:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if W < 0 {
		goto aF
	}
	a5 = W >> 5
aG:
	switch a5 - 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
e:
	l = -1
f:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	cB = Fn26647(m, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	i = G
	y = 2
	r = T
	goto k
aA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aJ = j
	goto o
aB:
	ck = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ck)
	goto y
aC:
	if k != -1 {
		u = k
		V = 8
		goto x
	}
	cn = Fn26892(m, U)
	a = m.M
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = cn
	V = co
	goto x
p:
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto y
aD:
	a4 = V&31 | u<<5
	goto aE
z:
	l = a9
	goto f
aJ:
	cA = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[97])))
	a9 = cA
	goto z
aH:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W&2 != 0 {
		goto aK
	}
	a7 = cy
aL:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	a8 = (cz - 72) & 65535
	if uint32(a8) < 36 {
		goto aJ
	}
	goto e
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W&2 != 0 {
		goto aM
	}
	f = cr
aN:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch a6 - 72 {
	case 0:
		goto aO
	case 1, 2:
		goto e
	case 3:
		goto aP
	default:
	}
	if a6 != 104 {
		goto e
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if cs == 98 {
		goto aQ
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if ct != 66 {
		goto e
	}
	l = 5
	goto f
aF:
	a5 = cq
	goto aG
aO:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if cw == 98 {
		goto aR
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if cx != 66 {
		goto e
	}
	l = 9
	goto f
aP:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if cu == 98 {
		a9 = 6
		goto z
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if cv != 66 {
		goto e
	}
	l = 7
	goto f
aM:
	f = b + 42
	goto aN
aQ:
	l = 4
	goto f
aR:
	l = 8
	goto f
aK:
	a7 = b + 42
	goto aL
aw:
	base.MemoryFill(m, X, int32(0), ar)
	goto ax
ay:
	v = 0
	as = X + 4
aS:
	at = b + 20
	if v < 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if cI <= v {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at)))
	if ba != 0 {
		goto aT
	}
	cK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+v<<2)))
	be = cL
aU:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = be
A:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	cO = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+156, l4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	d = b + 36
	n = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cQ = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	Y = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if Y == 0 {
		goto aV
	}
	if n < -1 {
		goto q
	}
	if 0&base.B2i32(n == -1) != 0 {
		goto q
	}
	if n == -1 {
		goto aW
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(Y+n<<1))))
	if cS != 0 {
		goto q
	}
	w = n
	Z = 8
B:
	if w <= 1023 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	bf = Z | -32
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w + 1
C:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aa < 0 {
		goto aZ
	}
	bg = aa >> 5
a0:
	switch bg - 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
g:
	o = -1
h:
	*(*int32)(unsafe.Add(a, uint32(as))) = o
	c8 = Fn26647(m, d)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bl = v + 1
	if H != bl {
		v = bl
		as = as + 4
		goto aS
	}
	goto az
aT:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(ba+v<<1))))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	if bc <= au {
		goto a3
	}
	bd = au
a4:
	be = bd | 1610612736
	goto aU
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	bd = cJ + (au - bc)
	goto a4
aV:
	cR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cR)
	goto C
aW:
	if n != -1 {
		w = n
		Z = 8
		goto B
	}
	cU = Fn26892(m, Y)
	a = m.M
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	w = cU
	Z = cV
	goto B
q:
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cT)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto C
aX:
	bf = Z&31 | w<<5
	goto aY
D:
	o = bk
	goto h
a5:
	c7 = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[97])))
	bk = c7
	goto D
a1:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa&2 != 0 {
		goto a6
	}
	bi = c5
a7:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	bj = (c6 - 72) & 65535
	if uint32(bj) < 36 {
		goto a5
	}
	goto g
a2:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa&2 != 0 {
		goto a8
	}
	g = cY
a9:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch bh - 72 {
	case 0:
		goto ba
	case 1, 2:
		goto g
	case 3:
		goto bb
	default:
	}
	if bh != 104 {
		goto g
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if cZ == 98 {
		goto bc
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if c0 != 66 {
		goto g
	}
	o = 5
	goto h
aZ:
	bg = cX
	goto a0
ba:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if c3 == 98 {
		goto bd
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if c4 != 66 {
		goto g
	}
	o = 9
	goto h
bb:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if c1 == 98 {
		bk = 6
		goto D
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if c2 != 66 {
		goto g
	}
	o = 7
	goto h
a8:
	g = b + 42
	goto a9
bc:
	o = 4
	goto h
bd:
	o = 8
	goto h
a6:
	bi = b + 42
	goto a7
T:
	dg = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dg)
	goto s
U:
	if p != -1 {
		x = p
		ac = 8
		goto r
	}
	dj = Fn26892(m, ab)
	a = m.M
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	x = dj
	ac = dk
	goto r
l:
	di = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(di)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto s
V:
	bm = ac&31 | x<<5
	goto W
E:
	q = br
	goto d
be:
	dw = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[97])))
	br = dw
	goto E
Z:
	du = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ad&2 != 0 {
		goto bf
	}
	bp = du
bg:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	bq = (dv - 72) & 65535
	if uint32(bq) < 36 {
		goto be
	}
	goto c
aa:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ad&2 != 0 {
		goto bh
	}
	h = dn
bi:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch bo - 72 {
	case 0:
		goto bj
	case 1, 2:
		goto c
	case 3:
		goto bk
	default:
	}
	if bo != 104 {
		goto c
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if do == 98 {
		goto bl
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dp != 66 {
		goto c
	}
	q = 5
	goto d
X:
	bn = dm
	goto Y
bj:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if ds == 98 {
		goto bm
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dt != 66 {
		goto c
	}
	q = 9
	goto d
bk:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dq == 98 {
		br = 6
		goto E
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dr != 66 {
		goto c
	}
	q = 7
	goto d
bh:
	h = b + 42
	goto bi
bl:
	q = 4
	goto d
bm:
	q = 8
	goto d
bf:
	bp = b + 42
	goto bg
ab:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(bs+s<<1))))
	if !(aw < bt) {
		dB = *(*int32)(unsafe.Add(a, uint32(J)+12))
		K = J
		af = dB + aw - bt
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = J
	af = dA + aw
	goto m
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	K = ae
	af = dD + ax
	goto m
ad:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(bu+s<<1))))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if bv <= ay {
		goto bn
	}
	bw = ay
bo:
	bx = bw | 1610612736
	goto ae
bn:
	dF = *(*int32)(unsafe.Add(a, uint32(K)+28))
	bw = dF + (ay - bv)
	goto bo
af:
	aA = i
	aB = r
	goto v
ag:
	dI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = dI
	goto ah
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aJ = aA
	goto o
ar:
	aC = 1
	goto as
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bA+t<<1))))
	if !(aF < bB) {
		dR = *(*int32)(unsafe.Add(a, uint32(N)+12))
		O = N
		ah = dR + aF - bB
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = N
	ah = dQ + aF
	goto n
ak:
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	O = ag
	ah = dT + aG
	goto n
al:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(bC+t<<1))))
	bD = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if bD <= aH {
		goto bp
	}
	bE = aH
bq:
	bF = bE | 1610612736
	goto am
bp:
	dV = *(*int32)(unsafe.Add(a, uint32(O)+28))
	bE = dV + (aH - bD)
	goto bq
}
func Fn23265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, ba, c, bb, bc, bd, o, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var ai, bn, bo, aj, p, A, b, g, d, j, bp, q, bq, r, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, s, bE, ak, al, bF int32
	var bG, B, bH, bI, bJ, bK, am, C, D, bL, E, bM, an, F, G, H int32
	var ao, bN, bO, ap, bP, bQ, aq, ar, bR, bS, bT, as, I, at, au, av int32
	var aw, J, t, ax, ay, az, K, u, aA, aB, L, aC, aD, v, bU, aE int32
	var aF, bV, bW, N, bX, bY, bZ, aG, b0, b1, O, P, aH, Q, R, b2 int32
	var aI, S, T, b3, aJ, aK, aL, U, aM, b4, aN, aO, b5, b6, V, b7 int32
	var b8, b9 int32
	var aP, aQ, W, k, e, aR, l, ca, h, aS, aT, f, aU, w, aV, aW float64
	var X, x, aX, aY, Y float64
	var n, Z, i, aZ, a0, a1, a2, aa, a3, a4, a5, ab, ac, ad, a6, a7 int64
	var ae, af, y, ag, a8, ah, a9 int64
	z = 0
	aP = float64(0)
	ba = m.G0
	c = ba - 16
	m.G0 = c
	if l2 == z {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bb {
		goto b
	}
	bc = Fn22823(m, l0, 19, l3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	o = 1
	if l1&-2 != 4 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if be != bc {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+140))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+232))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l0, bh, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ai = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ai < bn {
		goto b
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*float64)(unsafe.Add(a, uint32(l0)+232))
	if base.F64_ge(aQ, W) != 0 {
		goto o
	}
	aj = 0
p:
	p = bo + aj
	k = base.F64_add(aQ, base.F64_mul(base.F64_convert_i32_s(p-1), float64(-8.64e+07)))
	if base.F64_lt(k, W) == 0 {
		b = ai
		g = o
		e = k
		d = p
		goto c
	}
	A = bl - 10
	if base.F64_ge(base.F64_add(base.F64_mul(base.F64_convert_i32_s(A), float64(8.64e+07)), k), W) == 0 {
		b = A
		g = o
		e = k
		d = p
		goto c
	}
	b = A
	g = 0
	e = k
	d = p
c:
	switch l1 - 3 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	Fn22838(m, l0, l1, l2, l3)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
m:
	b = 0
	g = o
	e = aP
	d = z
	goto c
n:
	b = 0
	g = o
	e = aP
	d = z
	goto c
o:
	aj = -10
	goto p
r:
	if g != 0 {
		goto t
	}
	aG = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	O = b0 - int32(uint32(b1)>>3)&15
	if O < 0 {
		goto u
	}
	P = O
v:
	aH = 7
	Q = base.I32_rem_s(P-d+1, aH)
	if Q < 0 {
		goto w
	}
	R = Q
x:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if uint32(R^7) < uint32(b2) {
		goto y
	}
	aI = aG
z:
	S = aI - R
	T = 7
	b3 = base.I32_rem_s(b-d+P, T)
	aJ = b - (S + b3) + T
	aK = base.I32_rem_s(d+l2*T-S, aJ)
	aL = S + aK + aK>>31&aJ
	if aL <= 1 {
		goto A
	}
	U = aL
B:
	if U < b {
		goto C
	}
	aM = b
D:
	x = base.F64_add(base.F64_mul(base.F64_convert_i32_s(aM-1), float64(8.64e+07)), e)
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b4 <= 0 {
		goto E
	}
d:
	goto b
s:
	if g != 0 {
		goto F
	}
	aR = float64(8.64e+07)
	l = base.F64_mul(base.F64_convert_i32_s(b), aR)
	ca = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	h = base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), aR), base.F64_sub(ca, e))
	n = base.I64_reinterpret_f64(l)
	Z = n << 1
	if Z == 0 {
		goto h
	}
	if base.F64_ne(l, l) != 0 {
		goto h
	}
	i = base.I64_reinterpret_f64(h)
	as = 2047
	I = base.I32_wrap_i64(int64(uint64(i)>>52)) & as
	if I != as {
		goto G
	}
h:
	aS = base.F64_mul(h, l)
	f = base.F64_div(aS, aS)
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto H
	}
	aU = f
I:
	w = base.F64_add(e, aU)
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bU <= 0 {
		goto J
	}
f:
	goto b
q:
	j = Fn22823(m, l0, 3, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	q = Fn22823(m, l0, 17, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+140))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bv {
		goto b
	}
	if bt == 0 {
		goto K
	}
	if j != 1 {
		s = r
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+168))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, q-1, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	s = r - bC
g:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bE {
		goto b
	}
	ak = j + l2
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ak
	if base.B2i32(l2 < 0)^base.B2i32(ak < j) != 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(al-53) <= 4294967243 {
		goto M
	}
	ar = al
N:
	Fn22825(m, l0, 3, ar)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn22825(m, l0, 17, q)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
K:
	if j < 52 {
		s = r
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+168))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, l3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	s = by + r
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
M:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+168))
	B = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, l3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bI {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	am = 7
	C = base.I32_rem_s(B+bJ-(int32(uint32(bK)>>3)&15+s), am)
	if C < 0 {
		goto O
	}
	D = C
P:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if uint32(6-D) < uint32(bL) {
		goto Q
	}
	E = B - 7
R:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	an = 7
	F = base.I32_rem_s(D-(E+int32(uint32(bM)>>3)&15)+2, an)
	if F < 0 {
		goto S
	}
	G = F
T:
	H = 1
	ao = 7
	bN = base.I32_div_s(E+G-H, ao)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	ap = bN + base.B2i32(bO <= ao-G)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = base.I32_rem_s(ap+bP-H, ap)
	aq = bQ + H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	ar = aq
	goto N
O:
	D = C + am
	goto P
Q:
	E = B
	goto R
S:
	G = F + an
	goto T
F:
	Fn22838(m, l0, 5, l2, l3)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
G:
	aZ = i << 1
	if uint64(aZ) <= uint64(Z) {
		goto U
	}
	at = base.I32_wrap_i64(int64(uint64(n)>>52)) & 2047
	if I == 0 {
		goto V
	}
	t = I
	aa = i&4503599627370495 | 4503599627370496
W:
	if at == 0 {
		goto X
	}
	u = at
	ab = n&4503599627370495 | 4503599627370496
Y:
	if u < t {
		goto Z
	}
	ae = aa
	L = t
aa:
	af = ae - ab
	if af < 0 {
		y = ae
		goto i
	}
	if af != 0 {
		y = af
		goto i
	}
	f = base.F64_mul(h, float64(0))
	goto e
U:
	if Z == aZ {
		goto ab
	}
	aT = h
ac:
	f = aT
	goto e
ab:
	aT = base.F64_mul(h, float64(0))
	goto ac
V:
	au = 0
	a0 = i << 12
	if 0 <= a0 {
		goto ad
	}
	J = au
ae:
	t = J
	aa = i << (uint(base.I64_extend_i32_u(1-J)) % 64)
	goto W
ad:
	a1 = a0
	av = au
af:
	aw = av - 1
	a2 = a1 << 1
	if 0 <= a2 {
		a1 = a2
		av = aw
		goto af
	}
	J = aw
	goto ae
X:
	ax = 0
	a3 = n << 12
	if 0 <= a3 {
		goto ag
	}
	K = ax
ah:
	u = K
	ab = n << (uint(base.I64_extend_i32_u(1-K)) % 64)
	goto Y
ag:
	a4 = a3
	ay = ax
ai:
	az = ay - 1
	a5 = a4 << 1
	if 0 <= a5 {
		a4 = a5
		ay = az
		goto ai
	}
	K = az
	goto ah
Z:
	ac = aa
	aA = t
aj:
	ad = ac - ab
	if ad < 0 {
		a6 = ac
		goto j
	}
	if ad != 0 {
		a6 = ad
		goto j
	}
	f = base.F64_mul(h, float64(0))
	goto e
ak:
	ae = a7
	L = u
	goto aa
j:
	a7 = a6 << 1
	aB = aA - 1
	if u < aB {
		ac = a7
		aA = aB
		goto aj
	}
	goto ak
i:
	if uint64(y) <= 4503599627370495 {
		goto al
	}
	ah = y
	v = L
am:
	if 0 < v {
		goto an
	}
	a9 = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(1-v)) % 64))
ao:
	f = base.F64_reinterpret_i64(a9 | i&int64(-9223372036854775807-1))
	goto e
al:
	ag = y
	aC = L
ap:
	aD = aC - 1
	a8 = ag << 1
	if uint64(ag) < 2251799813685248 {
		ag = a8
		aC = aD
		goto ap
	}
	ah = a8
	v = aD
	goto am
an:
	a9 = ah - 4503599627370496 | base.I64_extend_i32_u(v)<<52
	goto ao
H:
	aU = base.F64_add(l, f)
	goto I
aq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
J:
	aV = float64(1.838821689216e+17)
	if base.F64_gt(w, aV) != 0 {
		goto ar
	}
	aW = float64(-1.84303902528e+17)
	if base.F64_lt(w, aW) != 0 {
		goto as
	}
	bV = Fn25718(m, w)
	a = m.M
	if bV != 0 {
		goto aq
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	X = w
	N = bW
k:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = X
	bX = N&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bX)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bY = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bY)
	goto f
ar:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aE&16 != 0 {
		X = aV
		N = aE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
as:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aF&16 != 0 {
		X = aW
		N = aF
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
t:
	Fn22838(m, l0, 4, l2, l3)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
u:
	P = O + 7
	goto v
w:
	R = Q + aH
	goto x
y:
	aI = 8
	goto z
A:
	U = aG
	goto B
C:
	aM = U
	goto D
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
E:
	aX = float64(1.838821689216e+17)
	if base.F64_gt(x, aX) != 0 {
		goto au
	}
	aY = float64(-1.84303902528e+17)
	if base.F64_lt(x, aY) != 0 {
		goto av
	}
	b5 = Fn25718(m, x)
	a = m.M
	if b5 != 0 {
		goto at
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Y = x
	V = b6
l:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = Y
	b7 = V&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b7)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	b8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b8)
	goto d
au:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aN&16 != 0 {
		Y = aX
		V = aN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
av:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aO&16 != 0 {
		Y = aY
		V = aO
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
}
func Fn24285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, aw, c, ax, ay, H, k, az, aA, aB, h, I, y, J, aC, f int32
	var l, n, o, d, K, p, L, aD, N, O, P, q, z, A, Q, r int32
	var s, R, aE, S, aF, T, aG, B, U, C, V, W, t, u, X, i int32
	var D, Y, Z, v, aa, ab, ac, ad, b, e, ae, aH, af, aI, ag, aJ int32
	var ah, aK, ai, aL, aj, aM, ak, aN, al, g, am, w, an, ao, aO, E int32
	var F, aP, ap, aQ, aR, aS, x, aq, ar, G, as, at, au, av, aT, aU int32
	var aV, aW int32
	_ = aV
	j = 0
	aw = m.G0
	c = aw - 288
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j < ax {
		goto c
	}
	switch l3 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	k = Fn27020(m, c+268, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn24185(m, l1, l2, l3, 0, k, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aB {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = 2
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(y+h<<(uint(J)%32)-J))))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aC << 16
	if h <= 0 {
		goto j
	}
	f = j
	l = -1
	n = j
k:
	o = *(*int32)(unsafe.Add(a, uint32(y+n<<2)))
	d = int32(uint32(o) >> 24)
	if d <= f {
		C = f
		goto e
	}
	K = (d - f) & 3
	if K != 0 {
		goto l
	}
	q = f
m:
	if 4294967292 < uint32(f-d) {
		C = d
		goto e
	}
	z = c
	A = o
	Q = d
n:
	r = q + z
	s = q + A
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	R = 3
	aE = s + R
	*(*uint8)(unsafe.Add(a, uint32(r+R))) = uint8(aE)
	S = 2
	aF = s + S
	*(*uint8)(unsafe.Add(a, uint32(r+S))) = uint8(aF)
	T = 1
	aG = s + T
	*(*uint8)(unsafe.Add(a, uint32(r+T))) = uint8(aG)
	B = 4
	U = Q - B
	if q != U {
		z = z + B
		A = A + B
		Q = U
		goto n
	}
	C = d
e:
	if o&16711680 != 0 {
		goto o
	}
	t = C
	u = l
p:
	X = n + 1
	if X != h {
		f = t
		l = u
		n = X
		goto k
	}
	if 255 < uint32(t) {
		g = u
		goto f
	}
	i = t
	D = u
q:
	Y = (0 - i) & 7
	if Y != 0 {
		goto r
	}
	ad = i
s:
	if uint32(i^255) < 7 {
		g = D
		goto f
	}
	b = ad
t:
	e = b + c
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	ae = 7
	aH = b + ae
	*(*uint8)(unsafe.Add(a, uint32(e+ae))) = uint8(aH)
	af = 6
	aI = b + af
	*(*uint8)(unsafe.Add(a, uint32(e+af))) = uint8(aI)
	ag = 5
	aJ = b + ag
	*(*uint8)(unsafe.Add(a, uint32(e+ag))) = uint8(aJ)
	ah = 4
	aK = b + ah
	*(*uint8)(unsafe.Add(a, uint32(e+ah))) = uint8(aK)
	ai = 3
	aL = b + ai
	*(*uint8)(unsafe.Add(a, uint32(e+ai))) = uint8(aL)
	aj = 2
	aM = b + aj
	*(*uint8)(unsafe.Add(a, uint32(e+aj))) = uint8(aM)
	ak = 1
	aN = b + ak
	*(*uint8)(unsafe.Add(a, uint32(e+ak))) = uint8(aN)
	al = b + 8
	if al != 256 {
		b = al
		goto t
	}
	g = D
f:
	am = 0
	if am <= g {
		goto u
	}
	w = am
v:
	an = w + l3
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if an <= ao {
		goto w
	}
	E = (an + 3) & -4
	F = Fn25405(m, E<<2+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if F == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aQ != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	x = F
	aq = E
A:
	ar = 2
	base.MemoryCopy(m, x+aq<<(uint(ar)%32), c, int32(256))
	G = l3 << (uint(ar) % 32)
	if G != 0 {
		goto B
	}
C:
	as = x + G
	at = w << 2
	if at != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aT + aU<<2
b:
	aV = Fn27022(m, k)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	m.G0 = c + 288
	return
d:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto c
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay != 103 {
		goto h
	}
	goto d
a:
	return
i:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto b
j:
	i = j
	D = -1
	goto q
l:
	p = f
	L = K
F:
	aD = p + o
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(aD)
	N = 1
	O = p + N
	P = L - N
	if P != 0 {
		p = O
		L = P
		goto F
	}
	q = O
	goto m
o:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(V)
	if l < V {
		goto G
	}
	W = l
H:
	t = d + 1
	u = W
	goto p
G:
	W = n
	goto H
r:
	Z = Y
	v = i
I:
	*(*uint8)(unsafe.Add(a, uint32(v+c))) = uint8(v)
	aa = 1
	ab = v + aa
	ac = Z - aa
	if ac != 0 {
		Z = ac
		v = ab
		goto I
	}
	ad = ab
	goto s
u:
	w = h - g
	goto v
w:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = aO
	aq = ao
	goto A
x:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn25407(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto z
B:
	base.MemoryCopy(m, x, l2, G)
	goto C
D:
	au = 0
	if au < g {
		goto J
	}
	av = au
K:
	base.MemoryCopy(m, as, y+av<<2, at)
	goto E
J:
	av = g
	goto K
}
func Fn24702(m *base.Module) int32 {
	a := m.M
	var z, a3, a4, a5, a6, a7, a8, a9, ba, bb, e, ab, A, B, ac, J int32
	var bc, K, ad, L, N, bd, ae, be, af, u, f, O, P, v, ag, ah int32
	var C, Q, ai, aj, bf, R, bg, bh, bi, bj, p, ak, al, S, q, T int32
	var w, am, U, an, ao, D, E, ap, aq, bk, ar, as, V, r, W, x int32
	var at, X, au, av, F, G, aw, ax, bl, H, s, b, ay, bm, y, bn int32
	var t, h, k, c, az, aA, aB, bo, aC, aD, bp, bq, aE, br, l, i int32
	var n, d, aF, aG, aH, bs, aI, aJ, bt, bu, aK, aL, j, bv, bw, aM int32
	var Y, g, bx, Z, by, bz, bA, bB, bC, bD, bE, bF, bG, aN, o, bH int32
	var aO, bI, bJ, bK, bL, bM, aP, bN, bO, bP, aQ, bQ, bR, bS, aR, bT int32
	var bU, bV, bW, bX, I, bY, bZ, b0, b1, b2, aa, b3, b4, b5, b6, aS int32
	var b7, b8 int32
	var aT, b9, ca, cb, cc, cd, ce, cf, aU, cg, aV, aW, aX, ch, ci, cj int64
	var ck, cl, cm, cn, aY, co, cp, cq, cr, cs, ct, cu, cv, aZ, a0, a1 int64
	var cw, cx, cy, cz, cA, cB, cC, a2 int64
	_, _, _, _ = bn, bC, bE, bY
	z = 0
	a3 = m.G0
	m.G0 = a3 - 32
	a4 = m.G0
	if a4 < z {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a5 == 2 {
		goto i
	}
	a6 = Fn26496(m, 25704812)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto i
	}
	Fn24923(m, 20, 16924)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn26494(m, 25704820)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[99]))
	if ba == 0 {
		goto n
	}
o:
	b0 = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn27779(m, b0)
	a = m.M
	Fn26497(m, 25704812)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
i:
	Fn26494(m, 25704820)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	if aa != 0 {
		goto p
	}
	aS = z
q:
	b7 = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn27779(m, b7)
	a = m.M
	b8 = m.G0
	m.G0 = b8 + 32
	return aS
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	bb = m.G0
	e = bb - 144
	m.G0 = e
	ab = 9355702
	A = 9006546
	B = 0
	Fn27733(m)
	a = m.M
	ac = Fn27947(m, A, 61)
	a = m.M
	if A == ac {
		goto r
	}
	J = ac - A
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[101]))))
	if bc != 0 {
		u = B
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[102]))
	if K == 0 {
		u = B
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if ad == 0 {
		u = B
		goto b
	}
	L = ad
	N = K + 4
s:
	bd = Fn27958(m, A, L, J)
	a = m.M
	if bd == 0 {
		goto t
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if af != 0 {
		L = af
		N = N + 4
		goto s
	}
	u = B
b:
	f = u
v:
	if f == 0 {
		H = ab
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if O == 0 {
		C = z
		goto e
	}
	P = O
	v = z
w:
	if P&255 == 44 {
		C = v
		goto e
	}
	if uint32((P-48)&255) < 10 {
		C = v
		goto e
	}
	ag = v + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v+(f+1)))))
	if ah != 0 {
		P = ah
		v = ag
		goto w
	}
	C = ag
e:
	Q = f + C
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 9 < uint32((ai-48)&255) {
		R = ai
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if 9 < uint32((aj-48)&255) {
		R = aj
		goto j
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	R = bf
j:
	if R&255 == 0 {
		goto c
	}
	bg = Fn27948(m, f, 9028343)
	a = m.M
	if bg == 0 {
		goto c
	}
	bh = Fn27948(m, f, 9028351)
	a = m.M
	if bh == 0 {
		goto c
	}
	bi = Fn27948(m, f, 9028367)
	a = m.M
	if bi == 0 {
		goto c
	}
	bj = Fn27948(m, f, 9028359)
	a = m.M
	if bj != 0 {
		H = ab
		goto d
	}
c:
	p = f + base.B2i32(O == 58)
	ak = 9212213
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al == 0 {
		goto x
	}
	S = p + 1
	q = ak
	T = 5
	w = al
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != am {
		D = q
		E = w
		goto f
	}
	if am == 0 {
		D = q
		E = w
		goto f
	}
	if T == 0 {
		D = q
		E = w
		goto f
	}
	U = 1
	an = q + U
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ao != 0 {
		S = S + U
		q = an
		T = T - U
		w = ao
		goto y
	}
	D = an
	E = 0
f:
	ap = D
	aq = E
z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq-bk != 0 {
		goto A
	}
B:
	H = p + 6
d:
	s = m.G0
	b = s + -64
	m.G0 = b
	ay = s + -8
	bm = m.G0
	y = bm - 16
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	aT = 1000000000
	bn = Fn27713(m, 0, aT, y+8)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	ca = base.I64_div_u_s(b9, aT)
	if ay != 0 {
		goto C
	}
D:
	m.G0 = y + 16
	t = Fn27786(m, s+-8, 25709692)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	aU = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	h = s + -56
	k = m.G0
	c = k + -64
	m.G0 = c
	cg = Fn27787(m, h)
	a = m.M
	az = k + -16
	aA = k + -12
	aB = k + -8
	Fn27785(m, az, aA, k+-52, aB)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aD != bp {
		goto E
	}
	aV = 0
F:
	if 0 <= aD {
		goto G
	}
	aW = 0
H:
	aX = cg - (aW + base.I64_extend_i32_s(aC))
	Fn27785(m, az, aA, k+-52, aB)
	a = m.M
	ch = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	bq = Fn27782(m, aX+ch, k+-48)
	a = m.M
	if 0 <= bq {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
	aY = -1
J:
	m.G0 = c - -64
	aE = 25709644
	co = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	br = Fn27782(m, co, aE)
	a = m.M
	if br < 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 24458854
	*(*int64)(unsafe.Add(a, _consts[104])) = 0
	l = aE
L:
	cp = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	i = s + -56
	n = m.G0
	d = n + -64
	m.G0 = d
	cv = Fn27787(m, i)
	a = m.M
	aF = n + -16
	aG = n + -12
	aH = n + -8
	Fn27785(m, aF, aG, n+-52, aH)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aJ != bt {
		goto M
	}
	aZ = 0
N:
	if 0 <= aJ {
		goto O
	}
	a0 = 0
P:
	a1 = cv - (a0 + base.I64_extend_i32_s(aI))
	Fn27785(m, aF, aG, n+-52, aH)
	a = m.M
	cw = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	bu = Fn27782(m, a1+cw, n+-48)
	a = m.M
	if 0 <= bu {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
	a2 = -1
R:
	m.G0 = d - -64
	m.G0 = b - -64
	aK = base.I32_wrap_i64(a2 - aY)
	if base.I32_wrap_i64(aU) != 0 {
		goto S
	}
	aL = aK
T:
	j = Fn26638(m, e+80, H, -1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aM < 0 {
		goto U
	}
	Y = aM >> 5
V:
	if Y == 0 {
		goto W
	}
X:
	aN = aL * -1000
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	o = Fn24698(m, j, e+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if o != 0 {
		goto Y
	}
Z:
	if Y == 0 {
		goto k
	}
	aQ = Fn25405(m, 136)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aQ == 0 {
		goto k
	}
	bR = Fn24556(m, aQ, aN, j)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	I = bR
g:
	bY = Fn26647(m, j)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.G0 = e + 144
	*(*int32)(unsafe.Add(a, _consts[99])) = I
	goto o
r:
	f = 0
	goto v
aa:
	u = ae + 1
	goto b
t:
	ae = L + J
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if be == 61 {
		goto aa
	}
	goto u
x:
	ap = ak
	aq = 0
	goto z
A:
	ar = 9212306
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if as == 0 {
		goto ab
	}
	V = p + 1
	r = ar
	W = 5
	x = as
ac:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if x != at {
		F = r
		G = x
		goto h
	}
	if at == 0 {
		F = r
		G = x
		goto h
	}
	if W == 0 {
		F = r
		G = x
		goto h
	}
	X = 1
	au = r + X
	av = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if av != 0 {
		V = V + X
		r = au
		W = W - X
		x = av
		goto ac
	}
	F = au
	G = 0
h:
	aw = F
	ax = G
ad:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax-bl != 0 {
		H = p
		goto d
	}
	goto B
ab:
	aw = ar
	ax = 0
	goto ad
C:
	*(*int64)(unsafe.Add(a, uint32(ay))) = ca
	goto D
E:
	aV = base.I64_extend_i32_s(bo - aC)
	goto F
G:
	aW = aV
	goto H
I:
	ci = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = cn
	aY = aX
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
	l = 0
	goto L
M:
	aZ = base.I64_extend_i32_s(bs - aI)
	goto N
O:
	a0 = aZ
	goto P
Q:
	cx = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = cC
	a2 = a1
	goto R
S:
	aL = aK + 3600
	goto T
U:
	Y = bw
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 23938544
	g = e + 16
	bx = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	Z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Z == 0 {
		goto ae
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(Z+22))))
	if bz != 0 {
		goto af
	}
	bB = 360
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 12
l:
	bC = Fn26655(m, j, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn26647(m, g)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bG
	goto X
ae:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(by)
	goto l
af:
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto l
Y:
	aO = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == aN {
		I = o
		goto g
	}
	if aO < 0 {
		goto ag
	}
	aP = aO >> 5
ah:
	if 1 < uint32(aP-3) {
		I = o
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	m.T0[bO].(func(*base.Module, int32))(m, o)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto Z
ag:
	aP = bI
	goto ah
k:
	aR = Fn24691(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+48))
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	I = bW
	goto g
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+48))
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aS = b5
	goto q
}
func Fn24733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, b, F, G, H, c, d, I, e, g, J, K, L, h, N int32
	var O, P, i, Q, R, S, r, T, U, s, V, W, X, Y, j, Z int32
	var aa, ab, ac, t, ad, ae, u, af, ag, v, ah, ai, w, aj, ak, k int32
	var al, am, an, x, ao, ap, l, aq, ar, as, y, at, au, n, av, aw int32
	var ax, z, ay, az, o, aA, aB, aC, A, aD, aE, p, aF, aG, aH, B int32
	var aI, aJ, q, aK, aL, aM, aN, C, aO, aP, aQ, aR int32
	var f, aS, aT, aU, aV, aW int64
	_, _, _, _, _, _, _, _, _, _, _ = G, ad, af, ah, aj, ao, at, ay, aD, aI, aO
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto c
	}
	b = Fn23199(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23938732
	G = Fn25525(m, b+76)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+748)) = uint16(c)
	d = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+684)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+616)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+512)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+448)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	I = m.G0
	e = I - 16
	m.G0 = e
	if b != l1 {
		goto d
	}
e:
	m.G0 = e + 16
	aR = m.G0
	m.G0 = aR + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+836))
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	r = 76
	Fn25530(m, b+r, l1+r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	s = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	j = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if j != 0 {
		goto l
	}
m:
	t = 124
	ad = Fn26653(m, b+t, l1+t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = 680
	af = Fn26653(m, b+u, l1+u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 744
	ah = Fn26653(m, b+v, l1+v)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = 188
	aj = Fn26653(m, b+w, l1+w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if k != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = 0
	x = 252
	ao = Fn26653(m, b+x, l1+x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+812))
	if l != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = 0
	y = 316
	at = Fn26653(m, b+y, l1+y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+816))
	if n != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 0
	z = 380
	ay = Fn26653(m, b+z, l1+z)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+820))
	if o != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 0
	A = 444
	aD = Fn26653(m, b+A, l1+A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if p != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = 0
	B = 508
	aI = Fn26653(m, b+B, l1+B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if q != 0 {
		goto x
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = 0
	Fn24730(m, b, e+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	C = 612
	aO = Fn26653(m, b+C, l1+C)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+604))
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+596))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = aW
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+676))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = aQ
	goto e
f:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32))(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.T0[ar].(func(*base.Module, int32))(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.T0[aw].(func(*base.Module, int32))(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto s
t:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.T0[aB].(func(*base.Module, int32))(m, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32))(m, p)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto w
x:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.T0[aL].(func(*base.Module, int32))(m, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, ak, f, al, i, am, x, b, q, K, r, s, L, g, y, N int32
	var an, O, j, h, d, k, ao, ap, aq, P, z, ar, as, Q, at, A int32
	var B, R, C, S, au, D, T, av, aw, ax, U, t, V, W, ay, az int32
	var E, u, X, v, Y, F, Z, w, l, G, aa, aA, aB, aC, aD, ab int32
	var H, ac, ad, ae, aE, aF, aG, I, n, af, J, ag, ah, ai, aH, aI int32
	var aJ, aj, o, p, e int32
	c = 0
	ak = m.G0
	f = ak - 208
	m.G0 = f
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < al {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		e = c
		goto a
	}
	switch l1 - 45 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto g
	case 19:
		w = i
		l = c
		goto h
	default:
	}
	if l1 != 95 {
		goto g
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = l3
	b = i
	q = am
	K = c
k:
	r = 1
	s = -1
	L = 0
	if b == L {
		j = r
		h = s
		d = L
		goto d
	}
	g = 0
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	if uint32(y-45) < 2 {
		goto e
	}
	if y == 64 {
		goto e
	}
	if y == 95 {
		goto e
	}
	N = g + 1
	if b != N {
		g = N
		goto l
	}
	j = r
	h = s
	d = b
d:
	k = d + K
	if 180 <= uint32(k) {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	U = x
o:
	if j != 0 {
		e = k
		goto a
	}
	t = q + h
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch V - 46 {
	case 0, 18:
		e = k
		goto a
	default:
	}
	W = b - h
	if uint32(W) < 3 {
		goto f
	}
	if V != 45 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch ay - 84 {
	case 0, 1, 4, 32, 33, 36:
		goto p
	default:
	}
f:
	E = 1
	x = U
	b = W - E
	q = t + E
	K = k + E
	goto k
a:
	m.G0 = f + 208
	return e
b:
	e = o + p
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch aa - 46 {
	case 0, 18:
		o = c
		p = l
		goto b
	default:
	}
	if l3 == 0 {
		goto q
	}
	if l2 == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.T0[aB].(func(*base.Module, int32, int32, int32))(m, l2, 9005075, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ab = aD
r:
	H = base.I32_extend8_s(ab)
	if uint32((H-97)&255) < 26 {
		goto s
	}
	ac = H
t:
	ad = base.I32_extend8_s(ac)
	if ad&-2 == 44 {
		goto u
	}
	ae = ad
v:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.T0[aF].(func(*base.Module, int32, int32, int32))(m, l2, f+16, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
i:
	I = 1
	if w == I {
		o = I
		p = l
		goto b
	}
	n = I
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G+n))))
	switch af - 46 {
	case 0, 18:
		o = n
		p = l
		goto b
	default:
	}
	if n == 179 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
z:
	aj = n + 1
	if w != aj {
		n = aj
		goto w
	}
	o = w
	p = l
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = Fn27941(m, u, 64, i)
	a = m.M
	if u == 0 {
		e = c
		goto a
	}
	if X != 0 {
		goto A
	}
	v = -1
B:
	if v == -1 {
		e = c
		goto a
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + v + Y
	F = v + Y
	Z = i - F
	if Z != 0 {
		w = Z
		l = F
		goto h
	}
	o = c
	p = F
	goto b
e:
	if g == b {
		j = r
		h = s
		d = b
		goto d
	}
	if g == -1 {
		j = r
		h = s
		d = b
		goto d
	}
	an = base.B2i32(b-1 == g)
	if b-1 == g {
		goto C
	}
	O = g
D:
	j = an
	h = g
	d = O
	goto d
C:
	O = b
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = 0
	goto a
n:
	if x&1 != 0 {
		goto E
	}
F:
	P = 179
	if d < P {
		goto G
	}
	z = P
H:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Q = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, z, z, f+16, 179, f+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if d != 0 {
		goto I
	}
J:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, l2, Q, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	U = 1
	goto o
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, l2, 9005075, 1)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto F
	}
c:
	return 0
G:
	z = d
	goto H
I:
	A = q
	B = Q
	R = d
K:
	C = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if uint32((C-97)&255) < 26 {
		goto L
	}
	S = C
M:
	au = base.I32_extend8_s(S)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(au)
	D = 1
	T = R - D
	if T != 0 {
		A = A + D
		B = B + D
		R = T
		goto K
	}
	goto J
L:
	S = C - 32
	goto M
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if az == 45 {
		e = k
		goto a
	}
	goto f
A:
	v = X - u
	goto B
q:
	if l2 != 0 {
		ab = aa
		goto r
	}
	goto i
s:
	ac = H - 32
	goto t
u:
	ae = 95
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = c
	goto a
y:
	J = base.I32_extend8_s(af)
	if uint32((J-97)&255) < 26 {
		goto N
	}
	ag = J
O:
	ah = base.I32_extend8_s(ag)
	if ah&-2 == 44 {
		goto P
	}
	ai = ah
Q:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ai)
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	m.T0[aI].(func(*base.Module, int32, int32, int32))(m, l2, f+16, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto z
N:
	ag = J - 32
	goto O
P:
	ai = 95
	goto Q
}
func Fn26603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ag, ah, ai, aj, ak, al, b, d, am, B, an, t, ao, ap, C int32
	var aq, o, ar, D, as, at, E, c, F, p, au, av, aw, ax, ay, az int32
	var aA, G, q, aB, aC, aD, aE, aF, aG, aH, H, r, aI, aJ, aK, aL int32
	var aM, aN, aO, u, I, aP, J, aQ, aR, aS, i, j, K, g, L, e int32
	var N, O, v, P, Q, R, S, aT, T, aU, aV, w, U, V, W, aW int32
	var X, aX, aY, k, Y, f, aZ, a0, a1, a2, a3, a4, Z, aa, ab, a5 int32
	var ac, x, l, a6, s, a7, a8, ad, a9, y, n, z, ba, bb, bc, h int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, ae, af, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK int32
	_, _, _, _, _, _, _, _, _, _ = av, aC, aJ, aZ, bn, bs, bz, bC, bE, bG
	A = 0
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < A {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ai|aj != 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ak&1 != 0 {
		goto c
	}
	switch l1&6 - 1 {
	case 0, 2, 4:
		goto p
	case 1:
		goto q
	case 3:
		goto r
	case 5:
		goto s
	default:
	}
c:
	bK = m.G0
	m.G0 = bK + 32
	return l0
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn26605(m, l0, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn26605(m, l0, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
r:
	al = m.G0
	b = al - 432
	m.G0 = b
	d = Fn26534(m, b+280, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = Fn26529(m, b+128, 0, 1114111)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = Fn26606(m, l0, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+16))
	C = base.I32_div_s(ap, int32(2))
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 24307284
	if 0 < C {
		goto t
	}
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = base.B2i32(a5 != 0)
w:
	if ac != 0 {
		goto x
	}
y:
	Fn26536(m, l0, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn26647(m, b+60)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn26540(m, B)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn26540(m, d)
	a = m.M
	bH = m.ExcPending
	if bH == 0 {
		m.G0 = b + 432
		goto c
	}
a:
	return 0
t:
	o = A
z:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = *(*int32)(unsafe.Add(a, uint32(ar+o<<3)))
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as+o<<3+4)))
	E = at - 1
	if D <= E {
		goto A
	}
B:
	aa = o + 1
	if aa != C {
		o = aa
		goto z
	}
	goto u
A:
	c = D
C:
	F = 0
	p = Fn26034(m, c, F, F, b+124, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p < 0 {
		goto g
	}
	if 32 <= uint32(p) {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	Fn26639(m, b+60, 0, b+24, p)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	Fn26566(m, d, b+60)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	G = 0
	q = Fn26038(m, c, G, G, b+124, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if q < 0 {
		goto h
	}
	if 32 <= uint32(q) {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn26639(m, b+60, 0, b+24, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	Fn26566(m, d, b+60)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	H = 0
	r = Fn26036(m, c, H, H, b+124, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if r < 0 {
		goto i
	}
	if 32 <= uint32(r) {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn26639(m, b+60, 0, b+24, r)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn26566(m, d, b+60)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	u = b + 124
	I = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if uint32(c) <= 55295 {
		goto G
	}
	if uint32(c) <= 65535 {
		goto H
	}
	if 1114111 < uint32(c) {
		i = 3596
		goto d
	}
	if 919551 < uint32(c) {
		i = 13540
		goto d
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[105]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aR<<1)+uint32(_consts[106]))))
	i = c&31 + aS<<2
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[106]))))
	if j&8 == 0 {
		goto I
	}
	K = int32(uint32(j)>>3) & 8190
	g = K + 24075186
	L = int32(*(*int16)(unsafe.Add(a, uint32(K)+uint32(_consts[107]))))
	e = L & 65535
	if L < 0 {
		goto J
	}
	if e&128 == 0 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e&127)+uint32(_consts[108]))))
	O = 2
	if e&256 != 0 {
		goto K
	}
	v = g + N<<1
L:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	Q = int32(uint32(P)>>4) & 15
	if Q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = v + P&15<<1 + 2
	f = Q
b:
	if f < 0 {
		goto j
	}
	if 32 <= uint32(f) {
		goto M
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	Fn26639(m, b+60, 0, b+24, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	Fn26566(m, d, b+60)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	Z = c + 1
	if E+1 != Z {
		c = Z
		goto C
	}
	goto B
D:
	av = Fn26533(m, d, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
E:
	aC = Fn26533(m, d, q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
F:
	aJ = Fn26533(m, d, r)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
N:
	f = c ^ -1
	goto b
e:
	if k == c {
		goto O
	}
	Y = I
P:
	f = Y ^ k
	goto b
G:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[106]))))
	i = c&31 + aP<<2
	goto d
H:
	if uint32(c) < 56320 {
		goto Q
	}
	J = 0
R:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+J)+uint32(_consts[106]))))
	i = c&31 + aQ<<2
	goto d
Q:
	J = 640
	goto R
I:
	if j&2 == 0 {
		k = c
		goto e
	}
	k = c + base.I32_extend16_s(j)>>7
	goto e
f:
	if e&512 != 0 {
		goto S
	}
	if j&2 == 0 {
		goto k
	}
	if e&16 == 0 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[108]))))
	S = 0
	if e&256 == S {
		goto T
	}
	T = g + R<<2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	w = aU<<16 | aV
U:
	if e&1024 != 0 {
		goto V
	}
	U = w
W:
	f = U + c
	goto b
J:
	if c == 73 {
		goto X
	}
	if c != 304 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 24073536
	f = 2
	goto b
X:
	f = 105
	goto b
K:
	v = g + N<<(uint(O)%32) + O
	goto L
S:
	f = c ^ -1
	goto b
k:
	if e&2 != 0 {
		goto Y
	}
	if e&1 == 0 {
		goto N
	}
	V = 0
Z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(V)%32))^int64(int32(-1)))&e)+uint32(_consts[108]))))
	if e&256 == 0 {
		goto aa
	}
	X = g + W<<2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	k = aX<<16 | aY
	goto e
T:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(g+R<<1))))
	w = aT
	goto U
V:
	U = S - w
	goto W
Y:
	V = 1
	goto Z
aa:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(g+W<<1))))
	k = aW
	goto e
O:
	Y = -1
	goto P
M:
	aZ = Fn26533(m, d, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
v:
	ac = 0
	goto w
x:
	x = 0
	l = Fn25527(m, b+24, 9355702, x, x, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	s = Fn25334(m, l, b+20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < a8 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a9 <= 0 {
		goto l
	}
	y = ad
	n = 0
ab:
	z = 0
	if n < z {
		h = z
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ba <= n {
		h = z
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+n<<2)))
	h = bc
m:
	bd = Fn26653(m, b+60, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn26704(m, bd, l)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn26566(m, d, b+60)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn26653(m, b+60, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn26708(m, bh, s, l, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn26566(m, d, b+60)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn26653(m, b+60, h)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn26705(m, bl, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn26566(m, d, b+60)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26653(m, b+60, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn26701(m, bq)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn26566(m, d, b+60)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ae = n + 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ae < bv {
		y = af
		n = ae
		goto ab
	}
l:
	if s != 0 {
		goto ac
	}
n:
	bz = Fn25523(m, l)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto y
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.T0[bx].(func(*base.Module, int32))(m, s)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto n
	goto n
}
