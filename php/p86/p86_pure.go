//go:build !arm64 && !amd64

package p86

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p85"
	"unsafe"
)

func Fn336(m *base.Module, l0 int32) {
	a := m.M
	var j, bM, am, O, an, ao, B, ap, aq, bN, k, bO, ar, P, as, at int64
	var l, au, av, bP, aw, bQ, n, ax, ay, Q, az, aA, aB, C, R, aC int64
	var aD, aE, o, bR, aF, S, aG, aH, D, aI, aJ, bS, E, bT, T, aK int64
	var aL, p, aM, aN, bU, aO, aP, bV, F, U, aQ, q, r, aR, V, aS int64
	var aT, aU, aV, G, W, X, aW, aX, Y, s, aY, Z, aZ, a0, a1, aa int64
	var b, ab, c, bW, bX, ac, bY, bZ, a2, b0, t, a3, d, ad, b1, b2 int64
	var b3, e, a4, a5, a6, ae, f, H, a7, a8, a9, u, I, J, ba, bb int64
	var v, bc, bd, af, K, be, bf, w, x, g, y, ag, bg, bh, bi, L int64
	var bj, bk, bl, bm, ah, bn, bo, z, b4, b5, bp, b6, ai, bq, b7, b8 int64
	var br, bs, bt, bu, bv, bw, b9, bx, by, ca int64
	var h, i, bz, N, bA, cb, bB, bC, bD, bE, bF, bG, aj, cc, bH, bI int32
	var ak, bJ, bK, bL, al, A int32
	j = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if j == -9999999 {
		goto d
	}
	if j < 0 {
		goto g
	}
	B = j
h:
	if B < 1000000 {
		goto d
	}
	ap = 1000000
	aq = base.I64_div_u_s(B, ap)
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aq + bN
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = B - aq*ap
d:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if k == -9999999 {
		goto b
	}
	if k < 0 {
		goto i
	}
	l = k
j:
	if 60 <= l {
		goto k
	}
	if l == -9999999 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	n = bQ
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if n < 0 {
		goto m
	}
	C = n
	R = ax
n:
	if 60 <= C {
		goto o
	}
	o = R
p:
	if o < 0 {
		goto q
	}
	D = o
r:
	if D < 24 {
		goto b
	}
	aI = 24
	aJ = base.I64_div_u_s(D, aI)
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ + bS
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D - aJ*aI
b:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if E <= 0 {
		goto s
	}
	p = E
t:
	if 13 <= p {
		goto u
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = p
	U = bV
v:
	h = l0 + 8
	i = l0 + 16
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(U == 1970)&base.B2i32(F == 1) == 0 {
		goto w
	}
	bm = aQ - 1
	ah = bm + 719468
	if ah < 0 {
		goto x
	}
	bn = ah
y:
	bo = base.I64_div_s(bn, int64(146097))
	z = bo*-146097 + ah
	b4 = base.I64_div_u_s(z, int64(36524))
	b5 = base.I64_div_u_s(z, int64(146096))
	bp = 1460
	b6 = base.I64_div_u_s(z, bp)
	ai = b4 + z - (b5 + b6)
	bq = base.I64_div_u_s(ai, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq + bo*400
	b7 = base.I64_div_u_s(ai, bp)
	b8 = base.I64_div_u_s(ai, int64(36500))
	br = z - b7 + b8 + bq*-365
	bs = 5
	bt = 2
	bu = br*bs + bt
	bv = 153
	bw = base.I64_div_u_s(bu, bv)
	b9 = base.I64_div_u_s(bw*bv+bt, bs)
	*(*int64)(unsafe.Add(a, uint32(i))) = br - b9 + 1
	if uint64(bu) < 1530 {
		goto z
	}
	bx = -9
A:
	by = bx + bw
	*(*int64)(unsafe.Add(a, uint32(h))) = by
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca + base.I64_extend_i32_u(base.B2i32(by < 3))
	return
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	am = -1
	O = 1000000
	an = base.I64_div_u_s(j^am, O)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bM + (an ^ am)
	ao = j + an*O + O
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ao
	B = ao
	goto h
i:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ar = -1
	P = 60
	as = base.I64_div_u_s(k^ar, P)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bO + (as ^ ar)
	at = k + as*P + P
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = at
	l = at
	goto j
k:
	au = 60
	av = base.I64_div_u_s(l, au)
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aw = av + bP
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l - av*au
	n = aw
	goto l
m:
	ay = -1
	Q = 60
	az = base.I64_div_u_s(n^ay, Q)
	aA = ax + (az ^ ay)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = n + az*Q + Q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	C = aB
	R = aA
	goto n
o:
	aC = 60
	aD = base.I64_div_u_s(C, aC)
	aE = R + aD
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C - aD*aC
	o = aE
	goto p
q:
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aF = -1
	S = 24
	aG = base.I64_div_u_s(o^aF, S)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bR + (aG ^ aF)
	aH = o + aG*S + S
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	D = aH
	goto r
s:
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	T = 12
	aK = base.I64_div_s(0-E, T)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT + (aK ^ -1)
	aL = E + aK*T + T
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	p = aL
	goto t
u:
	aM = 12
	aN = base.I64_div_u_s(p, aM)
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	aO = aN + bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	aP = p - aN*aM
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	F = aP
	U = aO
	goto v
w:
	q = F
	r = aQ
	aR = F
	V = U
B:
	if uint64(r-146097) <= 18446744073709259422 {
		goto C
	}
	G = r
	W = V
D:
	if q <= 0 {
		goto E
	}
	s = q
	aY = aR
	Z = W
F:
	if 13 <= s {
		goto G
	}
	b = s
	ab = aY
	c = Z
H:
	if c&3 != 0 {
		N = 9748688
		goto e
	}
	bW = base.I64_rem_s(c, int64(100))
	if bW != 0 {
		N = 9748624
		goto e
	}
	bX = base.I64_rem_s(c, int64(400))
	if bX == 0 {
		goto I
	}
	bz = 9748688
J:
	N = bz
e:
	if 0 < G {
		goto K
	}
	if b <= 0 {
		y = ab
		goto L
	}
	bA = base.I32_wrap_i64(b)
	cb = base.B2i32(b == 1)
	if b == 1 {
		goto M
	}
	bB = bA - 1
N:
	ac = c - base.I64_extend_i32_u(cb)
	if ac&3 == 0 {
		goto O
	}
	bF = 9748688
P:
	a2 = b - 1
	*(*int64)(unsafe.Add(a, uint32(h))) = a2
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(bF+bB<<2))))
	t = G + b0
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	if t <= 0 {
		goto Q
	}
	a6 = t
	ae = a2
R:
	f = ae
	H = a6
	a7 = ae
	bJ = 1
S:
	bK = base.I32_wrap_i64(f)
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(N+bK<<2))))
	if H <= a8 {
		w = f
		x = H
		g = a7
		A = bJ
		goto a
	}
	a9 = f + 1
	*(*int64)(unsafe.Add(a, uint32(h))) = a9
	u = H - a8
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	bL = 1
	if u <= 0 {
		af = u
		K = a9
		goto c
	}
	if 11 < f {
		be = u
		goto T
	}
	I = f
	J = u
	al = N + bK<<2 + 4
U:
	ba = int64(*(*int32)(unsafe.Add(a, uint32(al))))
	if J <= ba {
		goto V
	}
	bb = I + 2
	*(*int64)(unsafe.Add(a, uint32(h))) = bb
	v = J - ba
	*(*int64)(unsafe.Add(a, uint32(i))) = v
	if v <= 0 {
		af = v
		K = bb
		goto c
	}
	bc = I + 1
	if bc <= 11 {
		I = bc
		J = v
		al = al + 4
		goto U
	}
	be = v
T:
	bf = 13
	w = bf
	x = be
	g = bf
	A = bL
a:
	if A != 0 {
		q = w
		r = x
		aR = g
		V = c
		goto B
	}
	y = g
L:
	if y <= 0 {
		goto W
	}
	L = y
	bj = c
X:
	if 13 <= L {
		goto Y
	}
Z:
	return
C:
	aS = 146097
	aT = base.I64_div_s(r, aS)
	aU = r - aT*aS
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = V + aT*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	G = aU
	W = aV
	goto D
E:
	X = 12
	aW = base.I64_div_s(0-q, X)
	aX = W + (aW ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	Y = q + aW*X + X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	s = Y
	aY = Y
	Z = aX
	goto F
G:
	aZ = 12
	a0 = base.I64_div_u_s(s, aZ)
	a1 = Z + a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	aa = s - a0*aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	b = aa
	ab = aa
	c = a1
	goto H
I:
	bz = 9748624
	goto J
c:
	w = K
	x = af
	g = K
	A = bL
	goto a
V:
	af = J
	K = I + 1
	goto c
aa:
	*(*int64)(unsafe.Add(a, uint32(i))) = e
	*(*int64)(unsafe.Add(a, uint32(h))) = a5 + 1
	bd = 0
	w = bd
	x = e
	g = bd
	A = bG
	goto a
K:
	f = b
	H = G
	a7 = ab
	bJ = 0
	goto S
M:
	bB = 12
	goto N
O:
	bC = 9748624
	bY = base.I64_rem_s(ac, int64(400))
	if bY == 0 {
		goto ab
	}
	bD = 9748688
ac:
	bZ = base.I64_rem_s(ac, int64(100))
	if bZ != 0 {
		goto ad
	}
	bE = bD
ae:
	bF = bE
	goto P
ab:
	bD = bC
	goto ac
ad:
	bE = bC
	goto ae
Q:
	bG = 1
	if b == 1 {
		goto af
	}
	a3 = t
	d = b - 2
	aj = bA - 2
ag:
	cc = base.B2i32(d == 0)
	if d == 0 {
		goto ah
	}
	bH = aj
ai:
	ad = c - base.I64_extend_i32_u(cc)
	if ad&3 == 0 {
		goto aj
	}
ak:
	ak = 9748688
f:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(ak+bH<<2))))
	e = a3 + b3
	if e <= 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = e
	a6 = e
	ae = d
	goto R
af:
	w = 0
	x = t
	g = 0
	A = bG
	goto a
ah:
	bH = 12
	goto ai
aj:
	b1 = base.I64_rem_s(ad, int64(400))
	bI = 9748624
	b2 = base.I64_rem_s(ad, int64(100))
	if b2 != 0 {
		ak = bI
		goto f
	}
	if b1 == 0 {
		ak = bI
		goto f
	}
	goto ak
al:
	a4 = 1
	a5 = d - a4
	if d+a4 < 2 {
		goto aa
	}
	a3 = e
	d = a5
	aj = aj - 1
	goto ag
W:
	ag = 12
	bg = base.I64_div_s(0-y, ag)
	bh = c + (bg ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	bi = y + bg*ag + ag
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	L = bi
	bj = bh
	goto X
Y:
	bk = 12
	bl = base.I64_div_u_s(L, bk)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj + bl
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L - bl*bk
	goto Z
x:
	bn = bm + 573372
	goto y
z:
	bx = 3
	goto A
}
func Fn338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var kr, b, ks, kt, ku, x, y, d1, bc, d2, kv, d3, d4, d5, d6, d7 int32
	var d8, b8, kw, d9, ea, b9, eb, ec, ed, ca, S, kx, ee, cb, ky, ef int32
	var bd, cc, cd, ce, z, A, eg, be, eh, kz, ei, ej, ek, el, em, en int32
	var cf, kA, eo, ep, cg, eq, er, es, ch, T, kB, kC, B, C, et, bf int32
	var eu, kD, ev, ew, ex, ey, ez, eA, ci, kE, eB, eC, cj, eD, eE, eF int32
	var ck, U, kF, kG, eG, cl, kH, D, E, eH, bg, eI, kI, eJ, eK, eL int32
	var eM, eN, eO, cm, kJ, eP, eQ, cn, eR, eS, eT, co, V, kK, kL, kM int32
	var kN, kO, g, bh, eU, eV, eW, kP, bi, cp, kQ, kR, eX, eY, eZ, kS int32
	var bj, e0, kT, c, kU, kV, e1, kW, e2, kX, bk, e3, kY, W, kZ, k0 int32
	var e4, k1, e5, k2, bl, e6, k3, X, k4, k5, e7, e, e8, e9, fa, fb int32
	var k6, fc int32
	var k7, k8, fd, k9, la, lb, Y, lc, fe, cq, ff, fg, bm, fh, fi, ld int64
	var Z, le, fj, cr, fk, fl, aa, fm, fn, lf, fo, lg, ab, fp, fq, cs int64
	var fr, fs, ft, bn, ct, fu, fv, fw, ac, lh, fx, cu, fy, fz, bo, fA int64
	var fB, li, bp, lj, cv, fC, fD, ad, fE, fF, lk, fG, fH, ll, bq, cw int64
	var fI, ae, af, fJ, cx, fK, fL, fM, fN, br, cy, cz, fO, fP, cA, ag int64
	var fQ, cB, fR, fS, fT, cC, i, cD, j, lm, ln, cE, lo, lp, fU, lq int64
	var ah, fV, t, cF, lr, ls, lt, F, fW, fX, fY, cG, G, bs, fZ, f0 int64
	var f1, ai, bt, bu, f2, f3, aj, f4, f5, cH, bv, f6, f7, ak, al, H int64
	var am, cI, f8, f9, ga, bw, gb, gc, gd, ge, cJ, gf, gg, an, lu, lv int64
	var gh, lw, cK, gi, lx, ly, gj, gk, gl, gm, gn, gp, lz, gq, gr, lA int64
	var cL, lB, lC, cM, cN, lD, cO, gs, gt, gu, bx, lE, gv, ao, cP, lF int64
	var lG, gw, ap, lH, gx, cQ, gy, gz, by, gA, gB, lI, aq, lJ, gC, cR int64
	var gD, gE, ar, gF, gG, lK, gH, lL, as, gI, gJ, cS, gK, gL, gM, bz int64
	var cT, gN, gO, gP, at, lM, gQ, cU, gR, gS, bA, gT, gU, lN, bB, lO int64
	var cV, gV, gW, au, gX, gY, lP, gZ, g0, lQ, bC, cW, g1, av, aw, g2 int64
	var cX, g3, g4, g5, g6, bD, cY, cZ, g7, g8, c0, ax, g9, c1, ha, hb int64
	var hc, c2, k, c3, l, lR, lS, c4, lT, lU, hd, lV, ay, he, u, c5 int64
	var lW, lX, lY, I, hf, hg, hh, c6, J, bE, hi, hj, hk, az, bF, bG int64
	var hl, hm, aA, hn, ho, c7, bH, hp, hq, aB, aC, K, aD, c8, hr, hs int64
	var ht, bI, hu, hv, hw, hx, c9, hy, hz, aE, lZ, l2, hA, l3, da, hB int64
	var l4, l5, hC, hD, hE, hF, hG, hH, l6, hI, hJ, l7, l8, l9, ma, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, aF, mn, hK, db, hL int64
	var hM, bJ, hN, hO, mo, aG, mp, hP, dc, hQ, hR, aH, hS, hT, mq, hU int64
	var mr, aI, hV, hW, dd, hX, hY, hZ, bK, de, h0, h1, h2, aJ, ms, h3 int64
	var df, h4, h5, bL, h6, h7, mt, bM, mu, dg, h8, h9, aK, ia, ib, mv int64
	var ic, id, mw, bN, dh, ie, aL, aM, ig, di, ih, ii, ij, ik, bO, dj int64
	var dk, il, im, dl, aN, in, dm, io, ip, iq, dn, n, do, o, mx, my int64
	var dp, mz, mA, ir, mB, aO, is, v, dq, mC, mD, mE, L, it, iu, iv int64
	var dr, N, bP, iw, ix, iy, aP, bQ, bR, iz, iA, aQ, iB, iC, ds, bS int64
	var iD, iE, aR, aS, O, aT, dt, iF, iG, iH, bT, iI, iJ, iK, iL, du int64
	var iM, iN, aU, mF, mG, iO, mH, dv, iP, mI, mJ, iQ, iR, iS, iT, iU int64
	var iV, mK, iW, iX, mL, dw, iY, iZ, aV, dx, mM, mN, dy, dz, mO, dA int64
	var i0, i1, i2, s, mP, d, i3, i4, f, aW, mQ, i5, dB, i6, i7, bU int64
	var i8, i9, mR, aX, mS, ja, dC, jb, jc, aY, jd, je, mT, jf, mU, aZ int64
	var jg, jh, dD, ji, jj, jk, bV, dE, jl, jm, jn, a0, mV, jo, dF, jp int64
	var jq, bW, jr, js, mW, bX, mX, dG, jt, ju, a1, jv, jw, mY, jx, jy int64
	var mZ, bY, dH, jz, a2, a3, jA, dI, jB, jC, jD, jE, bZ, dJ, dK, jF int64
	var jG, dL, a4, jH, dM, jI, jJ, jK, dN, p, dO, q, m0, m1, dP, m2 int64
	var m3, jL, m4, a5, jM, w, dQ, m5, m6, m7, P, jN, jO, jP, dR, Q int64
	var b0, jQ, jR, jS, a6, b1, b2, jT, jU, a7, jV, jW, dS, b3, jX, jY int64
	var a8, a9, R, ba, dT, jZ, j0, j1, b4, j2, j3, j4, j5, dU, j6, j7 int64
	var bb, m8, m9, j8, na, dV, j9, nb, nc, ka, kb, kc, kd, ke, kf, nd int64
	var kg, kh, ne, ki, nf, ng, nh, ni, dW, kj, nj, nk, b5, kk, kl, dX int64
	var nl, nm, b6, km, nn, no, np, nq, r, nr, ns, nt, dY, dZ, kn, nu int64
	var nv, b7, d0, ko, h, kp, kq int64
	_, _ = k0, k5
	kr = m.G0
	b = kr - 48
	m.G0 = b
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if ks == 0 {
		goto g
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	switch kt - 2 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
g:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch ku - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
v:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if Y == -9999999 {
		goto w
	}
	if Y < 0 {
		goto T
	}
	bm = Y
U:
	if bm < 1000000 {
		goto w
	}
	fh = 1000000
	fi = base.I64_div_u_s(bm, fh)
	ld = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fi + ld
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bm - fi*fh
w:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if Z == -9999999 {
		goto h
	}
	if Z < 0 {
		goto V
	}
	aa = Z
W:
	if 60 <= aa {
		goto X
	}
	if aa == -9999999 {
		goto h
	}
	lg = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ab = lg
Y:
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if ab < 0 {
		goto Z
	}
	bn = ab
	ct = fp
aa:
	if 60 <= bn {
		goto ab
	}
	ac = ct
ac:
	if ac < 0 {
		goto ad
	}
	bo = ac
ae:
	if bo < 24 {
		goto h
	}
	fA = 24
	fB = base.I64_div_u_s(bo, fA)
	li = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fB + li
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo - fB*fA
h:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bp <= 0 {
		goto af
	}
	ad = bp
ag:
	if 13 <= ad {
		goto ah
	}
	ll = *(*int64)(unsafe.Add(a, uint32(l0)))
	bq = ad
	cw = ll
ai:
	x = l0 + 8
	y = l0 + 16
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(cw == 1970)&base.B2i32(bq == 1) == 0 {
		goto aj
	}
	ge = fI - 1
	cJ = ge + 719468
	if cJ < 0 {
		goto ak
	}
	gf = cJ
al:
	gg = base.I64_div_s(gf, int64(146097))
	an = gg*-146097 + cJ
	lu = base.I64_div_u_s(an, int64(36524))
	lv = base.I64_div_u_s(an, int64(146096))
	gh = 1460
	lw = base.I64_div_u_s(an, gh)
	cK = lu + an - (lv + lw)
	gi = base.I64_div_u_s(cK, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi + gg*400
	lx = base.I64_div_u_s(cK, gh)
	ly = base.I64_div_u_s(cK, int64(36500))
	gj = an - lx + ly + gi*-365
	gk = 5
	gl = 2
	gm = gj*gk + gl
	gn = 153
	gp = base.I64_div_u_s(gm, gn)
	lz = base.I64_div_u_s(gp*gn+gl, gk)
	*(*int64)(unsafe.Add(a, uint32(y))) = gj - lz + 1
	if uint64(gm) < 1530 {
		goto am
	}
	gq = -9
an:
	gr = gq + gp
	*(*int64)(unsafe.Add(a, uint32(x))) = gr
	lA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lA + base.I64_extend_i32_u(base.B2i32(gr < 3))
ao:
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if kx == 0 {
		goto x
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l0)))
	lB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	lC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	cM = base.I64_rem_s(cL, int64(100))
	cN = base.I64_rem_s(cL, int64(400))
	if cL&3 == 0 {
		goto ap
	}
aq:
	cb = 9365792
y:
	lD = int64(*(*int32)(unsafe.Add(a, uint32(cb+base.I32_wrap_i64(lB)<<2))))
	cO = 63
	gs = cM>>(uint(cO)%64)&100 + cM
	ky = base.I32_div_u_s(base.I32_wrap_i64(cN>>(uint(cO)%64)&400+cN)&65535, int32(100))
	gt = 7
	gu = base.I64_rem_s(lD+(lC+gs+int64(uint64(gs)>>2)-base.I64_extend_i32_u(ky<<1))+6, gt)
	bx = gu>>(uint(cO)%64)&gt + gu
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ef == 2 {
		goto ar
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ao = base.I64_extend_i32_s(ce) - bx
	if 0 <= gv&ao {
		goto as
	}
at:
	cP = ao + 7
z:
	if 0 <= ce {
		goto au
	}
	lG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gw = lG + (base.I64_extend_i32_s(0-ce) - bx) - 7
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gw
x:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if ap == -9999999 {
		goto A
	}
	if ap < 0 {
		goto aw
	}
	by = ap
ax:
	if by < 1000000 {
		goto A
	}
	gA = 1000000
	gB = base.I64_div_u_s(by, gA)
	lI = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gB + lI
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = by - gB*gA
A:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aq == -9999999 {
		goto i
	}
	if aq < 0 {
		goto ay
	}
	ar = aq
az:
	if 60 <= ar {
		goto aA
	}
	if ar == -9999999 {
		goto i
	}
	lL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	as = lL
aB:
	gI = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if as < 0 {
		goto aC
	}
	bz = as
	cT = gI
aD:
	if 60 <= bz {
		goto aE
	}
	at = cT
aF:
	if at < 0 {
		goto aG
	}
	bA = at
aH:
	if bA < 24 {
		goto i
	}
	gT = 24
	gU = base.I64_div_u_s(bA, gT)
	lN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gU + lN
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA - gU*gT
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bB <= 0 {
		goto aI
	}
	au = bB
aJ:
	if 13 <= au {
		goto aK
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bC = au
	cW = lQ
aL:
	z = l0 + 8
	A = l0 + 16
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(cW == 1970)&base.B2i32(bC == 1) == 0 {
		goto aM
	}
	hx = g1 - 1
	c9 = hx + 719468
	if c9 < 0 {
		goto aN
	}
	hy = c9
aO:
	hz = base.I64_div_s(hy, int64(146097))
	aE = hz*-146097 + c9
	lZ = base.I64_div_u_s(aE, int64(36524))
	l2 = base.I64_div_u_s(aE, int64(146096))
	hA = 1460
	l3 = base.I64_div_u_s(aE, hA)
	da = lZ + aE - (l2 + l3)
	hB = base.I64_div_u_s(da, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hB + hz*400
	l4 = base.I64_div_u_s(da, hA)
	l5 = base.I64_div_u_s(da, int64(36500))
	hC = aE - l4 + l5 + hB*-365
	hD = 5
	hE = 2
	hF = hC*hD + hE
	hG = 153
	hH = base.I64_div_u_s(hF, hG)
	l6 = base.I64_div_u_s(hH*hG+hE, hD)
	*(*int64)(unsafe.Add(a, uint32(A))) = hC - l6 + 1
	if uint64(hF) < 1530 {
		goto aP
	}
	hI = -9
aQ:
	hJ = hI + hH
	*(*int64)(unsafe.Add(a, uint32(z))) = hJ
	l7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l7 + base.I64_extend_i32_u(base.B2i32(hJ < 3))
aR:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if kB != 0 {
		goto aS
	}
aT:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch kC - 1 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
B:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aF == -9999999 {
		goto C
	}
	if aF < 0 {
		goto aW
	}
	bJ = aF
aX:
	if bJ < 1000000 {
		goto C
	}
	hN = 1000000
	hO = base.I64_div_u_s(bJ, hN)
	mo = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hO + mo
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bJ - hO*hN
C:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aG == -9999999 {
		goto j
	}
	if aG < 0 {
		goto aY
	}
	aH = aG
aZ:
	if 60 <= aH {
		goto a0
	}
	if aH == -9999999 {
		goto j
	}
	mr = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aI = mr
a1:
	hV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aI < 0 {
		goto a2
	}
	bK = aI
	de = hV
a3:
	if 60 <= bK {
		goto a4
	}
	aJ = de
a5:
	if aJ < 0 {
		goto a6
	}
	bL = aJ
a7:
	if bL < 24 {
		goto j
	}
	h6 = 24
	h7 = base.I64_div_u_s(bL, h6)
	mt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h7 + mt
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL - h7*h6
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bM <= 0 {
		goto a8
	}
	aK = bM
a9:
	if 13 <= aK {
		goto ba
	}
	mw = *(*int64)(unsafe.Add(a, uint32(l0)))
	bN = aK
	dh = mw
bb:
	B = l0 + 8
	C = l0 + 16
	ie = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(dh == 1970)&base.B2i32(bN == 1) == 0 {
		goto bc
	}
	iL = ie - 1
	du = iL + 719468
	if du < 0 {
		goto bd
	}
	iM = du
be:
	iN = base.I64_div_s(iM, int64(146097))
	aU = iN*-146097 + du
	mF = base.I64_div_u_s(aU, int64(36524))
	mG = base.I64_div_u_s(aU, int64(146096))
	iO = 1460
	mH = base.I64_div_u_s(aU, iO)
	dv = mF + aU - (mG + mH)
	iP = base.I64_div_u_s(dv, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iP + iN*400
	mI = base.I64_div_u_s(dv, iO)
	mJ = base.I64_div_u_s(dv, int64(36500))
	iQ = aU - mI + mJ + iP*-365
	iR = 5
	iS = 2
	iT = iQ*iR + iS
	iU = 153
	iV = base.I64_div_u_s(iT, iU)
	mK = base.I64_div_u_s(iV*iU+iS, iR)
	*(*int64)(unsafe.Add(a, uint32(C))) = iQ - mK + 1
	if uint64(iT) < 1530 {
		goto bf
	}
	iW = -9
bg:
	iX = iW + iV
	*(*int64)(unsafe.Add(a, uint32(B))) = iX
	mL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mL + base.I64_extend_i32_u(base.B2i32(iX < 3))
bh:
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if kF == 0 {
		goto D
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if kG != 1 {
		goto D
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	iY = 5
	iZ = base.I64_div_s(dw, iY)
	aV = dw - iZ*iY
	dx = *(*int64)(unsafe.Add(a, uint32(l0)))
	mM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	mN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	dy = base.I64_rem_s(dx, int64(100))
	dz = base.I64_rem_s(dx, int64(400))
	if dx&3 == 0 {
		goto bi
	}
bj:
	cl = 9365792
E:
	mO = int64(*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(mM)<<2))))
	dA = 63
	i0 = dy>>(uint(dA)%64)&100 + dy
	kH = base.I32_div_u_s(base.I32_wrap_i64(dz>>(uint(dA)%64)&400+dz)&65535, int32(100))
	i1 = 7
	i2 = base.I64_rem_s(mO+(mN+i0+int64(uint64(i0)>>2)-base.I64_extend_i32_u(kH<<1))+6, i1)
	s = i2>>(uint(dA)%64)&i1 + i2
	mP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = mP + iZ*7
	if 0 < dw {
		goto bk
	}
	if aV == 0 {
		goto bl
	}
	if s == 0 {
		goto bm
	}
	if aV+s <= 0 {
		goto bn
	}
	i4 = d
bo:
	f = i4
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f + aV
D:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aW == -9999999 {
		goto F
	}
	if aW < 0 {
		goto bp
	}
	bU = aW
bq:
	if bU < 1000000 {
		goto F
	}
	i8 = 1000000
	i9 = base.I64_div_u_s(bU, i8)
	mR = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = i9 + mR
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bU - i9*i8
F:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aX == -9999999 {
		goto k
	}
	if aX < 0 {
		goto br
	}
	aY = aX
bs:
	if 60 <= aY {
		goto bt
	}
	if aY == -9999999 {
		goto k
	}
	mU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aZ = mU
bu:
	jg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aZ < 0 {
		goto bv
	}
	bV = aZ
	dE = jg
bw:
	if 60 <= bV {
		goto bx
	}
	a0 = dE
by:
	if a0 < 0 {
		goto bz
	}
	bW = a0
bA:
	if bW < 24 {
		goto k
	}
	jr = 24
	js = base.I64_div_u_s(bW, jr)
	mW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = js + mW
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW - js*jr
k:
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bX <= 0 {
		goto bB
	}
	a1 = bX
bC:
	if 13 <= a1 {
		goto bD
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bY = a1
	dH = mZ
bE:
	D = l0 + 8
	E = l0 + 16
	jz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(dH == 1970)&base.B2i32(bY == 1) == 0 {
		goto bF
	}
	j5 = jz - 1
	dU = j5 + 719468
	if dU < 0 {
		goto bG
	}
	j6 = dU
bH:
	j7 = base.I64_div_s(j6, int64(146097))
	bb = j7*-146097 + dU
	m8 = base.I64_div_u_s(bb, int64(36524))
	m9 = base.I64_div_u_s(bb, int64(146096))
	j8 = 1460
	na = base.I64_div_u_s(bb, j8)
	dV = m8 + bb - (m9 + na)
	j9 = base.I64_div_u_s(dV, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j9 + j7*400
	nb = base.I64_div_u_s(dV, j8)
	nc = base.I64_div_u_s(dV, int64(36500))
	ka = bb - nb + nc + j9*-365
	kb = 5
	kc = 2
	kd = ka*kb + kc
	ke = 153
	kf = base.I64_div_u_s(kd, ke)
	nd = base.I64_div_u_s(kf*ke+kc, kb)
	*(*int64)(unsafe.Add(a, uint32(E))) = ka - nd + 1
	if uint64(kd) < 1530 {
		goto bI
	}
	kg = -9
bJ:
	kh = kg + kf
	*(*int64)(unsafe.Add(a, uint32(D))) = kh
	ne = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ne + base.I64_extend_i32_u(base.B2i32(kh < 3))
bK:
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = ki
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = ki
	nf = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ng = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	nh = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ni = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < dW {
		goto bL
	}
	kj = 9
bM:
	nj = base.I64_div_s((kj+dW)*153+2, int64(5))
	nk = *(*int64)(unsafe.Add(a, uint32(l0)))
	b5 = nk - base.I64_extend_i32_u(base.B2i32(dW < 3))
	if b5 < 0 {
		goto bN
	}
	kk = b5
bO:
	kl = base.I64_div_s(kk, int64(400))
	dX = kl*-400 + b5
	nl = base.I64_div_s(dX, int64(4))
	nm = base.I64_div_s(dX, int64(-100))
	b6 = ng*60 + nf*3600 + nh + (ni+nj+kl*146097+nl+dX*365+nm)*86400 - 62162121600
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b6
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch kK - 1 {
	case 0:
		goto bP
	case 1:
		goto bQ
	case 2:
		goto bR
	default:
		g = l1
	}
bS:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	km = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = km
	if g == bh {
		goto l
	}
	eU = b + 44
	eV = b + 32
	eW = b + 28
	kP = m.G0
	bi = kP - 16
	m.G0 = bi
	if g == 0 {
		goto m
	}
	cp = Fn309(m, g, b6, bi+8)
	a = m.M
	if cp == 0 {
		goto m
	}
	if eU != 0 {
		goto bT
	}
bU:
	if eW != 0 {
		goto bV
	}
bW:
	if eV == 0 {
		goto m
	}
	nn = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(eV))) = nn
m:
	m.G0 = bi + 16
	no = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	np = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	eX = b + 24
	eY = 16
	eZ = b + eY
	kS = m.G0
	bj = kS - eY
	m.G0 = bj
	if g == 0 {
		goto n
	}
	e0 = Fn309(m, g, no-np, bj+8)
	a = m.M
	if e0 == 0 {
		goto n
	}
	if eX != 0 {
		goto bX
	}
bY:
	if eZ == 0 {
		goto n
	}
	nq = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = nq
n:
	m.G0 = bj + 16
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != kU {
		h = r
		e = c
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if kV == 0 {
		h = r
		e = c
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c < 0 {
		goto o
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if kW == 0 {
		goto o
	}
	if e1 != 0 {
		goto o
	}
	nr = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	e2 = b + 12
	kX = m.G0
	bk = kX - 16
	m.G0 = bk
	if g == 0 {
		goto p
	}
	e3 = Fn309(m, g, nr-base.I64_extend_i32_u(c)-7200, bk+8)
	a = m.M
	if e3 == 0 {
		goto p
	}
	if e2 != 0 {
		goto bZ
	}
b0:
	if b == 0 {
		goto p
	}
	ns = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ns
p:
	m.G0 = bk + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == kZ {
		h = r
		e = c
		goto b
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k0 = base.B2i32(dZ-base.I64_extend_i32_s(W) < dY)
	if dZ-base.I64_extend_i32_s(W) < dY {
		goto b1
	}
	kn = r
b2:
	if dZ-base.I64_extend_i32_s(W) < dY {
		goto b3
	}
	e4 = c
b4:
	h = kn
	e = e4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	kp = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if h != int64(-9223372036854775807-1) {
		goto b5
	}
	fb = e
b6:
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = kp + base.I64_extend_i32_s(0-fb)
	Fn344(m, l0, g)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto b7
	}
l:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fc
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = fc
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	m.G0 = b + 48
	return
Q:
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fd
	k9 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	la = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k9 + la + fd
	goto g
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	k7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	k8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k7 + k8
	goto g
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	lb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lb + 1
	goto v
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto v
T:
	lc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	fe = -1
	cq = 1000000
	ff = base.I64_div_u_s(Y^fe, cq)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = lc + (ff ^ fe)
	fg = Y + ff*cq + cq
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fg
	bm = fg
	goto U
V:
	le = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fj = -1
	cr = 60
	fk = base.I64_div_u_s(Z^fj, cr)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = le + (fk ^ fj)
	fl = Z + fk*cr + cr
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fl
	aa = fl
	goto W
X:
	fm = 60
	fn = base.I64_div_u_s(aa, fm)
	lf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fo = fn + lf
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fo
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aa - fn*fm
	ab = fo
	goto Y
Z:
	fq = -1
	cs = 60
	fr = base.I64_div_u_s(ab^fq, cs)
	fs = fp + (fr ^ fq)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fs
	ft = ab + fr*cs + cs
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ft
	bn = ft
	ct = fs
	goto aa
ab:
	fu = 60
	fv = base.I64_div_u_s(bn, fu)
	fw = ct + fv
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fw
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn - fv*fu
	ac = fw
	goto ac
ad:
	lh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fx = -1
	cu = 24
	fy = base.I64_div_u_s(ac^fx, cu)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lh + (fy ^ fx)
	fz = ac + fy*cu + cu
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fz
	bo = fz
	goto ae
af:
	lj = *(*int64)(unsafe.Add(a, uint32(l0)))
	cv = 12
	fC = base.I64_div_s(0-bp, cv)
	*(*int64)(unsafe.Add(a, uint32(l0))) = lj + (fC ^ -1)
	fD = bp + fC*cv + cv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fD
	ad = fD
	goto ag
ah:
	fE = 12
	fF = base.I64_div_u_s(ad, fE)
	lk = *(*int64)(unsafe.Add(a, uint32(l0)))
	fG = fF + lk
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	fH = ad - fF*fE
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	bq = fH
	cw = fG
	goto ai
aj:
	ae = bq
	af = fI
	fJ = bq
	cx = cw
b8:
	if uint64(af-146097) <= 18446744073709259422 {
		goto b9
	}
	br = af
	cy = cx
ca:
	if ae <= 0 {
		goto cb
	}
	ag = ae
	fQ = fJ
	cB = cy
cc:
	if 13 <= ag {
		goto cd
	}
	i = ag
	cD = fQ
	j = cB
ce:
	if j&3 != 0 {
		bc = 9748688
		goto G
	}
	lm = base.I64_rem_s(j, int64(100))
	if lm != 0 {
		bc = 9748624
		goto G
	}
	ln = base.I64_rem_s(j, int64(400))
	if ln == 0 {
		goto cf
	}
	d1 = 9748688
cg:
	bc = d1
G:
	if 0 < br {
		goto ch
	}
	if i <= 0 {
		am = cD
		goto ci
	}
	d2 = base.I32_wrap_i64(i)
	kv = base.B2i32(i == 1)
	if i == 1 {
		goto cj
	}
	d3 = d2 - 1
ck:
	cE = j - base.I64_extend_i32_u(kv)
	if cE&3 == 0 {
		goto cl
	}
	d7 = 9748688
cm:
	fU = i - 1
	*(*int64)(unsafe.Add(a, uint32(x))) = fU
	lq = int64(*(*int32)(unsafe.Add(a, uint32(d7+d3<<2))))
	ah = br + lq
	*(*int64)(unsafe.Add(a, uint32(y))) = ah
	if ah <= 0 {
		goto cn
	}
	fY = ah
	cG = fU
co:
	G = cG
	bs = fY
	fZ = cG
	eb = 1
cp:
	ec = base.I32_wrap_i64(G)
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(bc+ec<<2))))
	if bs <= f0 {
		ak = G
		al = bs
		H = fZ
		S = eb
		goto c
	}
	f1 = G + 1
	*(*int64)(unsafe.Add(a, uint32(x))) = f1
	ai = bs - f0
	*(*int64)(unsafe.Add(a, uint32(y))) = ai
	ed = 1
	if ai <= 0 {
		cH = ai
		bv = f1
		goto q
	}
	if 11 < G {
		f6 = ai
		goto cq
	}
	bt = G
	bu = ai
	ca = bc + ec<<2 + 4
cr:
	f2 = int64(*(*int32)(unsafe.Add(a, uint32(ca))))
	if bu <= f2 {
		goto cs
	}
	f3 = bt + 2
	*(*int64)(unsafe.Add(a, uint32(x))) = f3
	aj = bu - f2
	*(*int64)(unsafe.Add(a, uint32(y))) = aj
	if aj <= 0 {
		cH = aj
		bv = f3
		goto q
	}
	f4 = bt + 1
	if f4 <= 11 {
		bt = f4
		bu = aj
		ca = ca + 4
		goto cr
	}
	f6 = aj
cq:
	f7 = 13
	ak = f7
	al = f6
	H = f7
	S = ed
c:
	if S != 0 {
		ae = ak
		af = al
		fJ = H
		cx = j
		goto b8
	}
	am = H
ci:
	if am <= 0 {
		goto ct
	}
	bw = am
	gb = j
cu:
	if 13 <= bw {
		goto cv
	}
cw:
	goto ao
b9:
	fK = 146097
	fL = base.I64_div_s(af, fK)
	fM = af - fL*fK
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fM
	fN = cx + fL*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = fN
	br = fM
	cy = fN
	goto ca
cb:
	cz = 12
	fO = base.I64_div_s(0-ae, cz)
	fP = cy + (fO ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	cA = ae + fO*cz + cz
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	ag = cA
	fQ = cA
	cB = fP
	goto cc
cd:
	fR = 12
	fS = base.I64_div_u_s(ag, fR)
	fT = cB + fS
	*(*int64)(unsafe.Add(a, uint32(l0))) = fT
	cC = ag - fS*fR
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	i = cC
	cD = cC
	j = fT
	goto ce
cf:
	d1 = 9748624
	goto cg
q:
	ak = bv
	al = cH
	H = bv
	S = ed
	goto c
cs:
	cH = bu
	bv = bt + 1
	goto q
cx:
	*(*int64)(unsafe.Add(a, uint32(y))) = F
	*(*int64)(unsafe.Add(a, uint32(x))) = fX + 1
	f5 = 0
	ak = f5
	al = F
	H = f5
	S = d8
	goto c
ch:
	G = i
	bs = br
	fZ = cD
	eb = 0
	goto cp
cj:
	d3 = 12
	goto ck
cl:
	d4 = 9748624
	lo = base.I64_rem_s(cE, int64(400))
	if lo == 0 {
		goto cy
	}
	d5 = 9748688
cz:
	lp = base.I64_rem_s(cE, int64(100))
	if lp != 0 {
		goto cA
	}
	d6 = d5
cB:
	d7 = d6
	goto cm
cy:
	d5 = d4
	goto cz
cA:
	d6 = d4
	goto cB
cn:
	d8 = 1
	if i == 1 {
		goto cC
	}
	fV = ah
	t = i - 2
	b8 = d2 - 2
cD:
	kw = base.B2i32(t == 0)
	if t == 0 {
		goto cE
	}
	d9 = b8
cF:
	cF = j - base.I64_extend_i32_u(kw)
	if cF&3 == 0 {
		goto cG
	}
cH:
	b9 = 9748688
H:
	lt = int64(*(*int32)(unsafe.Add(a, uint32(b9+d9<<2))))
	F = fV + lt
	if F <= 0 {
		goto cI
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = t
	*(*int64)(unsafe.Add(a, uint32(y))) = F
	fY = F
	cG = t
	goto co
cC:
	ak = 0
	al = ah
	H = 0
	S = d8
	goto c
cE:
	d9 = 12
	goto cF
cG:
	lr = base.I64_rem_s(cF, int64(400))
	ea = 9748624
	ls = base.I64_rem_s(cF, int64(100))
	if ls != 0 {
		b9 = ea
		goto H
	}
	if lr == 0 {
		b9 = ea
		goto H
	}
	goto cH
cI:
	fW = 1
	fX = t - fW
	if t+fW < 2 {
		goto cx
	}
	fV = F
	t = fX
	b8 = b8 - 1
	goto cD
ct:
	cI = 12
	f8 = base.I64_div_s(0-am, cI)
	f9 = j + (f8 ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	ga = am + f8*cI + cI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	bw = ga
	gb = f9
	goto cu
cv:
	gc = 12
	gd = base.I64_div_u_s(bw, gc)
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb + gd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw - gd*gc
	goto cw
ak:
	gf = ge + 573372
	goto al
am:
	gq = 3
	goto an
ap:
	ee = 9365728
	if cM != 0 {
		cb = ee
		goto y
	}
	if cN == 0 {
		cb = ee
		goto y
	}
	goto aq
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bx == 0 {
		goto cJ
	}
	if bd != 0 {
		cd = bd
		goto I
	}
	cc = 7
cK:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cc
	cd = cc
I:
	lE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(cd) + (lE - bx)
	goto x
cJ:
	if bd != 0 {
		cc = bd - 7
		goto cK
	}
	cd = 0
	goto I
as:
	if gv < 0 {
		cP = ao
		goto z
	}
	if base.I64_extend_i32_s(0-ef) < ao {
		cP = ao
		goto z
	}
	goto at
au:
	lF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gw = lF + cP
	goto av
aw:
	lH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	gx = -1
	cQ = 1000000
	gy = base.I64_div_u_s(ap^gx, cQ)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = lH + (gy ^ gx)
	gz = ap + gy*cQ + cQ
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gz
	by = gz
	goto ax
ay:
	lJ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	gC = -1
	cR = 60
	gD = base.I64_div_u_s(aq^gC, cR)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lJ + (gD ^ gC)
	gE = aq + gD*cR + cR
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gE
	ar = gE
	goto az
aA:
	gF = 60
	gG = base.I64_div_u_s(ar, gF)
	lK = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	gH = gG + lK
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gH
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ar - gG*gF
	as = gH
	goto aB
aC:
	gJ = -1
	cS = 60
	gK = base.I64_div_u_s(as^gJ, cS)
	gL = gI + (gK ^ gJ)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gL
	gM = as + gK*cS + cS
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gM
	bz = gM
	cT = gL
	goto aD
aE:
	gN = 60
	gO = base.I64_div_u_s(bz, gN)
	gP = cT + gO
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gP
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz - gO*gN
	at = gP
	goto aF
aG:
	lM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gQ = -1
	cU = 24
	gR = base.I64_div_u_s(at^gQ, cU)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lM + (gR ^ gQ)
	gS = at + gR*cU + cU
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gS
	bA = gS
	goto aH
aI:
	lO = *(*int64)(unsafe.Add(a, uint32(l0)))
	cV = 12
	gV = base.I64_div_s(0-bB, cV)
	*(*int64)(unsafe.Add(a, uint32(l0))) = lO + (gV ^ -1)
	gW = bB + gV*cV + cV
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	au = gW
	goto aJ
aK:
	gX = 12
	gY = base.I64_div_u_s(au, gX)
	lP = *(*int64)(unsafe.Add(a, uint32(l0)))
	gZ = gY + lP
	*(*int64)(unsafe.Add(a, uint32(l0))) = gZ
	g0 = au - gY*gX
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	bC = g0
	cW = gZ
	goto aL
aM:
	av = bC
	aw = g1
	g2 = bC
	cX = cW
cL:
	if uint64(aw-146097) <= 18446744073709259422 {
		goto cM
	}
	bD = aw
	cY = cX
cN:
	if av <= 0 {
		goto cO
	}
	ax = av
	g9 = g2
	c1 = cY
cP:
	if 13 <= ax {
		goto cQ
	}
	k = ax
	c3 = g9
	l = c1
cR:
	if l&3 != 0 {
		be = 9748688
		goto J
	}
	lR = base.I64_rem_s(l, int64(100))
	if lR != 0 {
		be = 9748624
		goto J
	}
	lS = base.I64_rem_s(l, int64(400))
	if lS == 0 {
		goto cS
	}
	eg = 9748688
cT:
	be = eg
J:
	if 0 < bD {
		goto cU
	}
	if k <= 0 {
		aD = c3
		goto cV
	}
	eh = base.I32_wrap_i64(k)
	kz = base.B2i32(k == 1)
	if k == 1 {
		goto cW
	}
	ei = eh - 1
cX:
	c4 = l - base.I64_extend_i32_u(kz)
	if c4&3 == 0 {
		goto cY
	}
	em = 9748688
cZ:
	hd = k - 1
	*(*int64)(unsafe.Add(a, uint32(z))) = hd
	lV = int64(*(*int32)(unsafe.Add(a, uint32(em+ei<<2))))
	ay = bD + lV
	*(*int64)(unsafe.Add(a, uint32(A))) = ay
	if ay <= 0 {
		goto c0
	}
	hh = ay
	c6 = hd
c1:
	J = c6
	bE = hh
	hi = c6
	eq = 1
c2:
	er = base.I32_wrap_i64(J)
	hj = int64(*(*int32)(unsafe.Add(a, uint32(be+er<<2))))
	if bE <= hj {
		aB = J
		aC = bE
		K = hi
		T = eq
		goto d
	}
	hk = J + 1
	*(*int64)(unsafe.Add(a, uint32(z))) = hk
	az = bE - hj
	*(*int64)(unsafe.Add(a, uint32(A))) = az
	es = 1
	if az <= 0 {
		c7 = az
		bH = hk
		goto r
	}
	if 11 < J {
		hp = az
		goto c3
	}
	bF = J
	bG = az
	ch = be + er<<2 + 4
c4:
	hl = int64(*(*int32)(unsafe.Add(a, uint32(ch))))
	if bG <= hl {
		goto c5
	}
	hm = bF + 2
	*(*int64)(unsafe.Add(a, uint32(z))) = hm
	aA = bG - hl
	*(*int64)(unsafe.Add(a, uint32(A))) = aA
	if aA <= 0 {
		c7 = aA
		bH = hm
		goto r
	}
	hn = bF + 1
	if hn <= 11 {
		bF = hn
		bG = aA
		ch = ch + 4
		goto c4
	}
	hp = aA
c3:
	hq = 13
	aB = hq
	aC = hp
	K = hq
	T = es
d:
	if T != 0 {
		av = aB
		aw = aC
		g2 = K
		cX = l
		goto cL
	}
	aD = K
cV:
	if aD <= 0 {
		goto c6
	}
	bI = aD
	hu = l
c7:
	if 13 <= bI {
		goto c8
	}
c9:
	goto aR
cM:
	g3 = 146097
	g4 = base.I64_div_s(aw, g3)
	g5 = aw - g4*g3
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g5
	g6 = cX + g4*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
	bD = g5
	cY = g6
	goto cN
cO:
	cZ = 12
	g7 = base.I64_div_s(0-av, cZ)
	g8 = cY + (g7 ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	c0 = av + g7*cZ + cZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	ax = c0
	g9 = c0
	c1 = g8
	goto cP
cQ:
	ha = 12
	hb = base.I64_div_u_s(ax, ha)
	hc = c1 + hb
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	c2 = ax - hb*ha
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	k = c2
	c3 = c2
	l = hc
	goto cR
cS:
	eg = 9748624
	goto cT
r:
	aB = bH
	aC = c7
	K = bH
	T = es
	goto d
c5:
	c7 = bG
	bH = bF + 1
	goto r
da:
	*(*int64)(unsafe.Add(a, uint32(A))) = I
	*(*int64)(unsafe.Add(a, uint32(z))) = hg + 1
	ho = 0
	aB = ho
	aC = I
	K = ho
	T = en
	goto d
cU:
	J = k
	bE = bD
	hi = c3
	eq = 0
	goto c2
cW:
	ei = 12
	goto cX
cY:
	ej = 9748624
	lT = base.I64_rem_s(c4, int64(400))
	if lT == 0 {
		goto db
	}
	ek = 9748688
dc:
	lU = base.I64_rem_s(c4, int64(100))
	if lU != 0 {
		goto dd
	}
	el = ek
de:
	em = el
	goto cZ
db:
	ek = ej
	goto dc
dd:
	el = ej
	goto de
c0:
	en = 1
	if k == 1 {
		goto df
	}
	he = ay
	u = k - 2
	cf = eh - 2
dg:
	kA = base.B2i32(u == 0)
	if u == 0 {
		goto dh
	}
	eo = cf
di:
	c5 = l - base.I64_extend_i32_u(kA)
	if c5&3 == 0 {
		goto dj
	}
dk:
	cg = 9748688
K:
	lY = int64(*(*int32)(unsafe.Add(a, uint32(cg+eo<<2))))
	I = he + lY
	if I <= 0 {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = u
	*(*int64)(unsafe.Add(a, uint32(A))) = I
	hh = I
	c6 = u
	goto c1
df:
	aB = 0
	aC = ay
	K = 0
	T = en
	goto d
dh:
	eo = 12
	goto di
dj:
	lW = base.I64_rem_s(c5, int64(400))
	ep = 9748624
	lX = base.I64_rem_s(c5, int64(100))
	if lX != 0 {
		cg = ep
		goto K
	}
	if lW == 0 {
		cg = ep
		goto K
	}
	goto dk
dl:
	hf = 1
	hg = u - hf
	if u+hf < 2 {
		goto da
	}
	he = I
	u = hg
	cf = cf - 1
	goto dg
c6:
	c8 = 12
	hr = base.I64_div_s(0-aD, c8)
	hs = l + (hr ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	ht = aD + hr*c8 + c8
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	bI = ht
	hu = hs
	goto c7
c8:
	hv = 12
	hw = base.I64_div_u_s(bI, hv)
	*(*int64)(unsafe.Add(a, uint32(l0))) = hu + hw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI - hw*hv
	goto c9
aN:
	hy = hx + 573372
	goto aO
aP:
	hI = 3
	goto aQ
aS:
	l8 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	l9 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l8 + l9
	ma = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	mb = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ma + mb
	mc = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	md = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mc + md
	me = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	mf = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = me + mf
	mg = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	mh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mg + mh
	mi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	mj = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mi + mj
	mk = *(*int64)(unsafe.Add(a, uint32(l0)))
	ml = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mk + ml
	goto aT
aV:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	mm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mm + 1
	goto B
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto B
aW:
	mn = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	hK = -1
	db = 1000000
	hL = base.I64_div_u_s(aF^hK, db)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = mn + (hL ^ hK)
	hM = aF + hL*db + db
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hM
	bJ = hM
	goto aX
aY:
	mp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hP = -1
	dc = 60
	hQ = base.I64_div_u_s(aG^hP, dc)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mp + (hQ ^ hP)
	hR = aG + hQ*dc + dc
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hR
	aH = hR
	goto aZ
a0:
	hS = 60
	hT = base.I64_div_u_s(aH, hS)
	mq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hU = hT + mq
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hU
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aH - hT*hS
	aI = hU
	goto a1
a2:
	hW = -1
	dd = 60
	hX = base.I64_div_u_s(aI^hW, dd)
	hY = hV + (hX ^ hW)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hY
	hZ = aI + hX*dd + dd
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hZ
	bK = hZ
	de = hY
	goto a3
a4:
	h0 = 60
	h1 = base.I64_div_u_s(bK, h0)
	h2 = de + h1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK - h1*h0
	aJ = h2
	goto a5
a6:
	ms = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	h3 = -1
	df = 24
	h4 = base.I64_div_u_s(aJ^h3, df)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ms + (h4 ^ h3)
	h5 = aJ + h4*df + df
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h5
	bL = h5
	goto a7
a8:
	mu = *(*int64)(unsafe.Add(a, uint32(l0)))
	dg = 12
	h8 = base.I64_div_s(0-bM, dg)
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu + (h8 ^ -1)
	h9 = bM + h8*dg + dg
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	aK = h9
	goto a9
ba:
	ia = 12
	ib = base.I64_div_u_s(aK, ia)
	mv = *(*int64)(unsafe.Add(a, uint32(l0)))
	ic = ib + mv
	*(*int64)(unsafe.Add(a, uint32(l0))) = ic
	id = aK - ib*ia
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = id
	bN = id
	dh = ic
	goto bb
bc:
	aL = bN
	aM = ie
	ig = bN
	di = dh
dm:
	if uint64(aM-146097) <= 18446744073709259422 {
		goto dn
	}
	bO = aM
	dj = di
do:
	if aL <= 0 {
		goto dp
	}
	aN = aL
	in = ig
	dm = dj
dq:
	if 13 <= aN {
		goto dr
	}
	n = aN
	do = in
	o = dm
ds:
	if o&3 != 0 {
		bf = 9748688
		goto L
	}
	mx = base.I64_rem_s(o, int64(100))
	if mx != 0 {
		bf = 9748624
		goto L
	}
	my = base.I64_rem_s(o, int64(400))
	if my == 0 {
		goto dt
	}
	et = 9748688
du:
	bf = et
L:
	if 0 < bO {
		goto dv
	}
	if n <= 0 {
		aT = do
		goto dw
	}
	eu = base.I32_wrap_i64(n)
	kD = base.B2i32(n == 1)
	if n == 1 {
		goto dx
	}
	ev = eu - 1
dy:
	dp = o - base.I64_extend_i32_u(kD)
	if dp&3 == 0 {
		goto dz
	}
	ez = 9748688
dA:
	ir = n - 1
	*(*int64)(unsafe.Add(a, uint32(B))) = ir
	mB = int64(*(*int32)(unsafe.Add(a, uint32(ez+ev<<2))))
	aO = bO + mB
	*(*int64)(unsafe.Add(a, uint32(C))) = aO
	if aO <= 0 {
		goto dB
	}
	iv = aO
	dr = ir
dC:
	N = dr
	bP = iv
	iw = dr
	eD = 1
dD:
	eE = base.I32_wrap_i64(N)
	ix = int64(*(*int32)(unsafe.Add(a, uint32(bf+eE<<2))))
	if bP <= ix {
		aR = N
		aS = bP
		O = iw
		U = eD
		goto e
	}
	iy = N + 1
	*(*int64)(unsafe.Add(a, uint32(B))) = iy
	aP = bP - ix
	*(*int64)(unsafe.Add(a, uint32(C))) = aP
	eF = 1
	if aP <= 0 {
		ds = aP
		bS = iy
		goto s
	}
	if 11 < N {
		iD = aP
		goto dE
	}
	bQ = N
	bR = aP
	ck = bf + eE<<2 + 4
dF:
	iz = int64(*(*int32)(unsafe.Add(a, uint32(ck))))
	if bR <= iz {
		goto dG
	}
	iA = bQ + 2
	*(*int64)(unsafe.Add(a, uint32(B))) = iA
	aQ = bR - iz
	*(*int64)(unsafe.Add(a, uint32(C))) = aQ
	if aQ <= 0 {
		ds = aQ
		bS = iA
		goto s
	}
	iB = bQ + 1
	if iB <= 11 {
		bQ = iB
		bR = aQ
		ck = ck + 4
		goto dF
	}
	iD = aQ
dE:
	iE = 13
	aR = iE
	aS = iD
	O = iE
	U = eF
e:
	if U != 0 {
		aL = aR
		aM = aS
		ig = O
		di = o
		goto dm
	}
	aT = O
dw:
	if aT <= 0 {
		goto dH
	}
	bT = aT
	iI = o
dI:
	if 13 <= bT {
		goto dJ
	}
dK:
	goto bh
dn:
	ih = 146097
	ii = base.I64_div_s(aM, ih)
	ij = aM - ii*ih
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ij
	ik = di + ii*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = ik
	bO = ij
	dj = ik
	goto do
dp:
	dk = 12
	il = base.I64_div_s(0-aL, dk)
	im = dj + (il ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = im
	dl = aL + il*dk + dk
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	aN = dl
	in = dl
	dm = im
	goto dq
dr:
	io = 12
	ip = base.I64_div_u_s(aN, io)
	iq = dm + ip
	*(*int64)(unsafe.Add(a, uint32(l0))) = iq
	dn = aN - ip*io
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	n = dn
	do = dn
	o = iq
	goto ds
dt:
	et = 9748624
	goto du
s:
	aR = bS
	aS = ds
	O = bS
	U = eF
	goto e
dG:
	ds = bR
	bS = bQ + 1
	goto s
dL:
	*(*int64)(unsafe.Add(a, uint32(C))) = L
	*(*int64)(unsafe.Add(a, uint32(B))) = iu + 1
	iC = 0
	aR = iC
	aS = L
	O = iC
	U = eA
	goto e
dv:
	N = n
	bP = bO
	iw = do
	eD = 0
	goto dD
dx:
	ev = 12
	goto dy
dz:
	ew = 9748624
	mz = base.I64_rem_s(dp, int64(400))
	if mz == 0 {
		goto dM
	}
	ex = 9748688
dN:
	mA = base.I64_rem_s(dp, int64(100))
	if mA != 0 {
		goto dO
	}
	ey = ex
dP:
	ez = ey
	goto dA
dM:
	ex = ew
	goto dN
dO:
	ey = ew
	goto dP
dB:
	eA = 1
	if n == 1 {
		goto dQ
	}
	is = aO
	v = n - 2
	ci = eu - 2
dR:
	kE = base.B2i32(v == 0)
	if v == 0 {
		goto dS
	}
	eB = ci
dT:
	dq = o - base.I64_extend_i32_u(kE)
	if dq&3 == 0 {
		goto dU
	}
dV:
	cj = 9748688
M:
	mE = int64(*(*int32)(unsafe.Add(a, uint32(cj+eB<<2))))
	L = is + mE
	if L <= 0 {
		goto dW
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = v
	*(*int64)(unsafe.Add(a, uint32(C))) = L
	iv = L
	dr = v
	goto dC
dQ:
	aR = 0
	aS = aO
	O = 0
	U = eA
	goto e
dS:
	eB = 12
	goto dT
dU:
	mC = base.I64_rem_s(dq, int64(400))
	eC = 9748624
	mD = base.I64_rem_s(dq, int64(100))
	if mD != 0 {
		cj = eC
		goto M
	}
	if mC == 0 {
		cj = eC
		goto M
	}
	goto dV
dW:
	it = 1
	iu = v - it
	if v+it < 2 {
		goto dL
	}
	is = L
	v = iu
	ci = ci - 1
	goto dR
dH:
	dt = 12
	iF = base.I64_div_s(0-aT, dt)
	iG = o + (iF ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	iH = aT + iF*dt + dt
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iH
	bT = iH
	iI = iG
	goto dI
dJ:
	iJ = 12
	iK = base.I64_div_u_s(bT, iJ)
	*(*int64)(unsafe.Add(a, uint32(l0))) = iI + iK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT - iK*iJ
	goto dK
bd:
	iM = iL + 573372
	goto be
bf:
	iW = 3
	goto bg
bi:
	eG = 9365728
	if dy != 0 {
		cl = eG
		goto E
	}
	if dz == 0 {
		cl = eG
		goto E
	}
	goto bj
bk:
	if aV == 0 {
		goto dX
	}
	if s == 6 {
		goto dY
	}
	if 5 < aV+s {
		goto dZ
	}
	i3 = d
d0:
	f = i3
	goto a
dX:
	if 6 < uint64(s) {
		f = d
		goto a
	}
	switch base.I32_wrap_i64(s) - 1 {
	case 0, 1, 2, 3, 4:
		f = d
		goto a
	case 5:
		goto d1
	default:
	}
	f = d - 2
	goto a
d1:
	f = d - 1
	goto a
dY:
	f = d + 1
	goto a
dZ:
	i3 = d + 2
	goto d0
bl:
	if 6 < uint64(s) {
		f = d
		goto a
	}
	switch base.I32_wrap_i64(s) - 1 {
	case 0, 1, 2, 3, 4:
		f = d
		goto a
	case 5:
		goto d2
	default:
	}
	f = d + 1
	goto a
d2:
	f = d + 2
	goto a
bm:
	f = d - 1
	goto a
bn:
	i4 = d - 2
	goto bo
bp:
	mQ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	i5 = -1
	dB = 1000000
	i6 = base.I64_div_u_s(aW^i5, dB)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = mQ + (i6 ^ i5)
	i7 = aW + i6*dB + dB
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i7
	bU = i7
	goto bq
br:
	mS = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ja = -1
	dC = 60
	jb = base.I64_div_u_s(aX^ja, dC)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mS + (jb ^ ja)
	jc = aX + jb*dC + dC
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jc
	aY = jc
	goto bs
bt:
	jd = 60
	je = base.I64_div_u_s(aY, jd)
	mT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	jf = je + mT
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jf
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aY - je*jd
	aZ = jf
	goto bu
bv:
	jh = -1
	dD = 60
	ji = base.I64_div_u_s(aZ^jh, dD)
	jj = jg + (ji ^ jh)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jj
	jk = aZ + ji*dD + dD
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jk
	bV = jk
	dE = jj
	goto bw
bx:
	jl = 60
	jm = base.I64_div_u_s(bV, jl)
	jn = dE + jm
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jn
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV - jm*jl
	a0 = jn
	goto by
bz:
	mV = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	jo = -1
	dF = 24
	jp = base.I64_div_u_s(a0^jo, dF)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mV + (jp ^ jo)
	jq = a0 + jp*dF + dF
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jq
	bW = jq
	goto bA
bB:
	mX = *(*int64)(unsafe.Add(a, uint32(l0)))
	dG = 12
	jt = base.I64_div_s(0-bX, dG)
	*(*int64)(unsafe.Add(a, uint32(l0))) = mX + (jt ^ -1)
	ju = bX + jt*dG + dG
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	a1 = ju
	goto bC
bD:
	jv = 12
	jw = base.I64_div_u_s(a1, jv)
	mY = *(*int64)(unsafe.Add(a, uint32(l0)))
	jx = jw + mY
	*(*int64)(unsafe.Add(a, uint32(l0))) = jx
	jy = a1 - jw*jv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jy
	bY = jy
	dH = jx
	goto bE
bF:
	a2 = bY
	a3 = jz
	jA = bY
	dI = dH
d3:
	if uint64(a3-146097) <= 18446744073709259422 {
		goto d4
	}
	bZ = a3
	dJ = dI
d5:
	if a2 <= 0 {
		goto d6
	}
	a4 = a2
	jH = jA
	dM = dJ
d7:
	if 13 <= a4 {
		goto d8
	}
	p = a4
	dO = jH
	q = dM
d9:
	if q&3 != 0 {
		bg = 9748688
		goto N
	}
	m0 = base.I64_rem_s(q, int64(100))
	if m0 != 0 {
		bg = 9748624
		goto N
	}
	m1 = base.I64_rem_s(q, int64(400))
	if m1 == 0 {
		goto ea
	}
	eH = 9748688
eb:
	bg = eH
N:
	if 0 < bZ {
		goto ec
	}
	if p <= 0 {
		ba = dO
		goto ed
	}
	eI = base.I32_wrap_i64(p)
	kI = base.B2i32(p == 1)
	if p == 1 {
		goto ee
	}
	eJ = eI - 1
ef:
	dP = q - base.I64_extend_i32_u(kI)
	if dP&3 == 0 {
		goto eg
	}
	eN = 9748688
eh:
	jL = p - 1
	*(*int64)(unsafe.Add(a, uint32(D))) = jL
	m4 = int64(*(*int32)(unsafe.Add(a, uint32(eN+eJ<<2))))
	a5 = bZ + m4
	*(*int64)(unsafe.Add(a, uint32(E))) = a5
	if a5 <= 0 {
		goto ei
	}
	jP = a5
	dR = jL
ej:
	Q = dR
	b0 = jP
	jQ = dR
	eR = 1
ek:
	eS = base.I32_wrap_i64(Q)
	jR = int64(*(*int32)(unsafe.Add(a, uint32(bg+eS<<2))))
	if b0 <= jR {
		a8 = Q
		a9 = b0
		R = jQ
		V = eR
		goto f
	}
	jS = Q + 1
	*(*int64)(unsafe.Add(a, uint32(D))) = jS
	a6 = b0 - jR
	*(*int64)(unsafe.Add(a, uint32(E))) = a6
	eT = 1
	if a6 <= 0 {
		dS = a6
		b3 = jS
		goto t
	}
	if 11 < Q {
		jX = a6
		goto el
	}
	b1 = Q
	b2 = a6
	co = bg + eS<<2 + 4
em:
	jT = int64(*(*int32)(unsafe.Add(a, uint32(co))))
	if b2 <= jT {
		goto en
	}
	jU = b1 + 2
	*(*int64)(unsafe.Add(a, uint32(D))) = jU
	a7 = b2 - jT
	*(*int64)(unsafe.Add(a, uint32(E))) = a7
	if a7 <= 0 {
		dS = a7
		b3 = jU
		goto t
	}
	jV = b1 + 1
	if jV <= 11 {
		b1 = jV
		b2 = a7
		co = co + 4
		goto em
	}
	jX = a7
el:
	jY = 13
	a8 = jY
	a9 = jX
	R = jY
	V = eT
f:
	if V != 0 {
		a2 = a8
		a3 = a9
		jA = R
		dI = q
		goto d3
	}
	ba = R
ed:
	if ba <= 0 {
		goto eo
	}
	b4 = ba
	j2 = q
ep:
	if 13 <= b4 {
		goto eq
	}
er:
	goto bK
d4:
	jB = 146097
	jC = base.I64_div_s(a3, jB)
	jD = a3 - jC*jB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jD
	jE = dI + jC*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = jE
	bZ = jD
	dJ = jE
	goto d5
d6:
	dK = 12
	jF = base.I64_div_s(0-a2, dK)
	jG = dJ + (jF ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	dL = a2 + jF*dK + dK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	a4 = dL
	jH = dL
	dM = jG
	goto d7
d8:
	jI = 12
	jJ = base.I64_div_u_s(a4, jI)
	jK = dM + jJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = jK
	dN = a4 - jJ*jI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	p = dN
	dO = dN
	q = jK
	goto d9
ea:
	eH = 9748624
	goto eb
t:
	a8 = b3
	a9 = dS
	R = b3
	V = eT
	goto f
en:
	dS = b2
	b3 = b1 + 1
	goto t
es:
	*(*int64)(unsafe.Add(a, uint32(E))) = P
	*(*int64)(unsafe.Add(a, uint32(D))) = jO + 1
	jW = 0
	a8 = jW
	a9 = P
	R = jW
	V = eO
	goto f
ec:
	Q = p
	b0 = bZ
	jQ = dO
	eR = 0
	goto ek
ee:
	eJ = 12
	goto ef
eg:
	eK = 9748624
	m2 = base.I64_rem_s(dP, int64(400))
	if m2 == 0 {
		goto et
	}
	eL = 9748688
eu:
	m3 = base.I64_rem_s(dP, int64(100))
	if m3 != 0 {
		goto ev
	}
	eM = eL
ew:
	eN = eM
	goto eh
et:
	eL = eK
	goto eu
ev:
	eM = eK
	goto ew
ei:
	eO = 1
	if p == 1 {
		goto ex
	}
	jM = a5
	w = p - 2
	cm = eI - 2
ey:
	kJ = base.B2i32(w == 0)
	if w == 0 {
		goto ez
	}
	eP = cm
eA:
	dQ = q - base.I64_extend_i32_u(kJ)
	if dQ&3 == 0 {
		goto eB
	}
eC:
	cn = 9748688
O:
	m7 = int64(*(*int32)(unsafe.Add(a, uint32(cn+eP<<2))))
	P = jM + m7
	if P <= 0 {
		goto eD
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = w
	*(*int64)(unsafe.Add(a, uint32(E))) = P
	jP = P
	dR = w
	goto ej
ex:
	a8 = 0
	a9 = a5
	R = 0
	V = eO
	goto f
ez:
	eP = 12
	goto eA
eB:
	m5 = base.I64_rem_s(dQ, int64(400))
	eQ = 9748624
	m6 = base.I64_rem_s(dQ, int64(100))
	if m6 != 0 {
		cn = eQ
		goto O
	}
	if m5 == 0 {
		cn = eQ
		goto O
	}
	goto eC
eD:
	jN = 1
	jO = w - jN
	if w+jN < 2 {
		goto es
	}
	jM = P
	w = jO
	cm = cm - 1
	goto ey
eo:
	dT = 12
	jZ = base.I64_div_s(0-ba, dT)
	j0 = q + (jZ ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = j0
	j1 = ba + jZ*dT + dT
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j1
	b4 = j1
	j2 = j0
	goto ep
eq:
	j3 = 12
	j4 = base.I64_div_u_s(b4, j3)
	*(*int64)(unsafe.Add(a, uint32(l0))) = j2 + j4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4 - j4*j3
	goto er
bG:
	j6 = j5 + 573372
	goto bH
bI:
	kg = 3
	goto bJ
bL:
	kj = -3
	goto bM
bN:
	kk = b5 - 399
	goto bO
bR:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = kO
	goto bS
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b6 + base.I64_extend_i32_s(kM*-3600-kN)
	goto l
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b6 + base.I64_extend_i32_s(0-kL)
	goto l
bT:
	kQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = kQ
	goto bU
bV:
	kR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	*(*int32)(unsafe.Add(a, uint32(eW))) = kR
	goto bW
bX:
	kT = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = kT
	goto bY
o:
	if 0 < c {
		h = r
		e = c
		goto b
	}
	if e1 == 0 {
		h = r
		e = c
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k1 != 0 {
		h = r
		e = c
		goto b
	}
	nu = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	e5 = b + 12
	k2 = m.G0
	bl = k2 - 16
	m.G0 = bl
	if g == 0 {
		goto u
	}
	e6 = Fn309(m, g, nu-base.I64_extend_i32_s(c)+7200, bl+8)
	a = m.M
	if e6 == 0 {
		goto u
	}
	if e5 != 0 {
		goto eE
	}
eF:
	if b == 0 {
		goto u
	}
	nv = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = nv
u:
	m.G0 = bl + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X == k4 {
		h = r
		e = c
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k5 = base.B2i32(d0-base.I64_extend_i32_s(X) < b7)
	if d0-base.I64_extend_i32_s(X) < b7 {
		goto eG
	}
	ko = b7
eH:
	if d0-base.I64_extend_i32_s(X) < b7 {
		goto eI
	}
	e7 = X
eJ:
	h = ko
	e = e7
	goto b
bZ:
	kY = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = kY
	goto b0
b1:
	kn = nt
	goto b2
b3:
	e4 = W
	goto b4
eE:
	k3 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = k3
	goto eF
eG:
	ko = r
	goto eH
eI:
	e7 = c
	goto eJ
b5:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kq = kp - base.I64_extend_i32_s(e)
	if h+base.I64_extend_i32_s(e8-e) <= kq {
		goto eK
	}
	e9 = e
eL:
	if kq < h {
		goto eM
	}
	fa = e
eN:
	fb = fa
	goto b6
eK:
	e9 = e8
	goto eL
eM:
	fa = e9
	goto eN
b7:
	return
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a0, b, a1, n, C, V, a2, a3, a4, W, a5, X, a6, Y, Z, t int32
	var a7, a8, aa, D, g, ab, a9, ba, E, bb, F, ac, bc, bd, ad, be int32
	var bf, bg, G, ae, bh, f, o, bi, bj, bk, af, bl, ag, bm, ah, ai int32
	var u, bn, bo, aj, H, v, e, I, ak, bp, bq, br, bs, al, am, an int32
	var J, j, bt, bu, bv, ao, bw, ap, bx, by, bz, bA, bB, aq, bC, ar int32
	var bD, bE, k, bF, bG, bH, as, bI, at, bJ, bK, bL, bM, au, bN, av int32
	var bO, bP, bQ, bR, bS, bT, bU, aw, bV, bW, bX, w, bY, bZ, ax, b0 int32
	var ay, b1, b2, p, b3, b4, az, b5, x, b6, b7, aA, b8, aB, b9, ca int32
	var d, K, cb, cc, cd, ce, aC, L, cf, cg, ch, ci, aD, cj, y, ck int32
	var cl, aE, cm, aF, cn, co, aG, aH, aI, aJ, cp, cq, aK, aL, N, aM int32
	var cr, O, aN, cs, ct, cu, cv, cw, z, cx, cy, cz, aO, cA, A, cB int32
	var cC, aP, cD, aQ, cE, cF, cG, cH, cI, cJ, l, cK, cL, aR, cM, B int32
	var cN, cO, aS, cP, aT, cQ, cR, aU, cS, cT, cU, cV, P, Q, cW, cX int32
	var aV, R, S, T, cY, cZ, aW, c0, i, q, c1, U, aX, c2, c3, h int32
	var r, s, c4, c5, c6, aY, c7, aZ, c8, c9, c int32
	_ = cW
	a0 = m.G0
	b = a0 - 4128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a1 == 7 {
		goto w
	}
	e = l0
	I = l2
	ak = l3
x:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bp == 8 {
		goto y
	}
	al = 0
z:
	if al == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am-4))))
	J = *(*int32)(unsafe.Add(a, uint32(am-8)))
	if l1 != 0 {
		goto i
	}
	if an&1 != 0 {
		goto i
	}
	j = 0
	Fn8924(m, j, 2, 8410333, j)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bu != 6 {
		c = j
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bv == 0 {
		c = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bw - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		c = j
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	c = j
a:
	m.G0 = b + 4128
	return c
A:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bR == 8 {
		goto B
	}
	aw = 0
C:
	if aw != 0 {
		goto D
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bX - 6 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	w = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bY != 6 {
		c = w
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bZ == 0 {
		c = w
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		c = w
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	c = w
	goto a
i:
	if l1 == 0 {
		goto j
	}
	if an&1 == 0 {
		goto j
	}
	k = 0
	Fn8924(m, k, 2, 8408380, k)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bG != 6 {
		c = k
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bH == 0 {
		c = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bI - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		c = k
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	c = k
	goto a
G:
	Fn11873(m, 9236963, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bA != 6 {
		c = f
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bB == 0 {
		c = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bC - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		c = f
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	c = f
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 1
	V = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a2&4 != 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(a6|C)<<2)))
	if Y == -1 {
		D = V
		goto d
	}
	Z = Y
I:
	t = Z + X
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if a7 != C {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a8 != 0 {
		goto k
	}
	g = t
l:
	if g == 0 {
		goto J
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ba == 6 {
		G = g
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	ac = b + 16
	if F&65280 != 0 {
		goto K
	}
	ad = F
L:
	if ad&255 == 6 {
		G = ac
		goto e
	}
	be = Fn11640(m, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be != 0 {
		G = ac
		goto e
	}
	Fn11796(m, b+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	c = 0
	goto a
d:
	g = D
	goto l
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(C) < uint32(a3) {
		goto M
	}
N:
	g = 0
	goto l
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = a4 + 16
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if a5 != 0 {
		D = W
		goto d
	}
	goto N
O:
	D = V
	goto d
k:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aa != -1 {
		Z = aa
		goto I
	}
	goto O
J:
	ab = 0
	Fn11873(m, 9236963, ab)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		c = ab
		goto a
	}
b:
	return 0
e:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bi&4 != 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+(bm|f)<<2)))
	if ah == -1 {
		H = f
		goto f
	}
	ai = ah
Q:
	u = ai + ag
	bn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bn != f {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bo != 0 {
		goto m
	}
	v = u
n:
	if v == 0 {
		goto G
	}
	e = v
	I = ae + 16
	ak = bh
	goto x
K:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ad = bd
	goto L
f:
	v = H
	goto n
P:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(f) < uint32(bj) {
		goto R
	}
S:
	v = 0
	goto n
R:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	af = bk + 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if bl != 0 {
		H = af
		goto f
	}
	goto S
T:
	H = f
	goto f
m:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aj != -1 {
		ai = aj
		goto Q
	}
	goto T
y:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	al = base.B2i32(br == bs)
	goto z
j:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bL != 6 {
		goto g
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bM == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bN - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bQ + 1
	c = J
	goto a
c:
	if s != 0 {
		goto U
	}
o:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c5 != 6 {
		c = h
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if c6 == 0 {
		c = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		c = h
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	c = h
	goto a
p:
	Fn441(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	U = 0
	if l1 == U {
		h = U
		r = i
		s = q
		goto c
	}
	if i == 0 {
		h = U
		r = i
		s = q
		goto c
	}
	aX = Fn16835(m, i)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	if aX != 0 {
		h = aX
		r = i
		s = q
		goto c
	}
	Fn441(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	h = 0
	r = i
	s = q
	goto c
B:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = base.B2i32(bT == bU)
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV-8)))
	i = bW
	q = 0
	goto p
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 8 <= uint32(K) {
		goto V
	}
W:
	if l1 != 0 {
		aG = 0
		goto q
	}
	cd = Fn14289(m, d+16, K)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	l = cd
X:
	if l == 0 {
		goto Y
	}
	if I == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	cU = Fn552(m, l, 304, b+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	P = l
	Q = cU
r:
	cW = Fn14230(m, P)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	aV = 0
	R = Q
	S = aV
	T = aV
aa:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cY&64 != 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto s
	}
	Fn9438(m, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
s:
	if R != 0 {
		h = R
		r = S
		s = T
		goto c
	}
	i = S
	q = T
	goto p
F:
	az = Fn11641(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if az != 0 {
		d = az
		goto h
	}
	x = 0
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b6 != 6 {
		c = x
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if b7 == 0 {
		c = x
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		c = x
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	c = x
	goto a
E:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if b3&64 != 0 {
		d = p
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b4 + 1
	d = p
	goto h
ab:
	cI = Fn14281(m, b+32, 8622652)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	l = cI
	goto X
q:
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	if aH != 0 {
		goto ac
	}
ad:
	N = 0
	aM = Fn515(m, d, l4, N, N)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	if aM != 0 {
		R = N
		S = aM
		T = 1
		goto aa
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if O != 0 {
		goto ae
	}
af:
	if aG != 0 {
		goto ag
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = Fn14289(m, d+16, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	z = cv
ah:
	if z == 0 {
		goto ai
	}
	cG = Fn551(m, z)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	P = z
	Q = cG
	goto r
aj:
	aC = 1
	L = 0
	cf = Fn442(m, d+16, K, b+32, l4, aC, L, L, L)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	if cf == 0 {
		goto ak
	}
	if l1 == 0 {
		goto ab
	}
	aG = aC
	goto q
V:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(d+19)))
	if cb^1701603686|(cc^791624293) == 0 {
		goto aj
	}
	goto W
ak:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ch&64 != 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = ci - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto t
	}
	Fn9438(m, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
t:
	y = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ck != 6 {
		c = y
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cl == 0 {
		c = y
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cm - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		c = y
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	c = y
	goto a
ac:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	if aI == 0 {
		goto al
	}
	aK = aI
	aL = aH
am:
	base.MemoryCopy(m, aK, aL, int32(72))
	goto ad
al:
	aJ = Fn9514(m, 1, 72)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = aJ
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = aJ
	aL = cq
	goto am
ae:
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	if aN == 0 {
		goto an
	}
	base.MemoryCopy(m, O, aN, int32(72))
ao:
	goto af
an:
	*(*int64)(unsafe.Add(a, uint32(O)+64)) = 0
	goto ao
ag:
	cs = Fn14281(m, b+32, 8622652)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	z = cs
	goto ah
ai:
	Fn441(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cy&64 != 0 {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = cz - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto u
	}
	Fn9438(m, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
u:
	A = 0
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cB != 6 {
		c = A
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cC == 0 {
		c = A
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cD - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		c = A
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	c = A
	goto a
Y:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cK&64 != 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	Fn9438(m, d)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
v:
	B = 0
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cN != 6 {
		c = B
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cO == 0 {
		c = B
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cP - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		c = B
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	c = B
	goto a
Z:
	aU = 0
	cS = Fn552(m, l, aU, aU)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	P = l
	Q = cS
	goto r
U:
	Fn17028(m, r)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	goto o
	goto o
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, v, B, C, o, D, E, F, i, G, H, I, J, q, b, K int32
	var d, w, f, ak, al, s, am, an, L, ao, ap, x, N, aq, O, ar int32
	var P, as, Q, l, n, t, c, y, g, at, au, u, av, aw, R, ax int32
	var ay, z, S, az, T, aA, U, aB, V, e, j, aC, aD, aE, aF, A int32
	var W, aG, aH, X, p, Y, Z, aa, ab, ac, ad, ae, af, aI, aJ, k int32
	var aK, ag, ah, aL, aM, ai, aj, r, aN, aO int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	v = l0 + 1
	if 64 < uint32((h-33)&255) {
		q = h
		b = v
		goto d
	}
	if 84 < uint32(h) {
		o = 85
		goto g
	}
	if 71 < uint32(h) {
		o = 72
		goto g
	}
	if 58 < uint32(h) {
		o = 59
		goto g
	}
	B = 46
	if uint32(h) < uint32(B) {
		goto l
	}
	C = B
m:
	o = C
g:
	D = h - o + 33
	E = D & 255
	F = E - 39
	if 6 < uint32(F) {
		i = v
		goto h
	}
	if int32(1)<<(uint(F)%32)&71 == 0 {
		i = v
		goto h
	}
	i = l0 + 3
h:
	G = E - 35
	if uint32(G) <= 6 {
		goto n
	}
o:
	H = base.B2i32(D&255 != 43)
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	I = 29
	switch o - 46 {
	case 0:
		t = I
		c = i
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		q = h
		b = i
		goto d
	case 13:
		goto q
	case 26:
		goto r
	case 39:
		goto s
	default:
	}
	if o != 33 {
		q = h
		b = i
		goto d
	}
	K = I
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = K
	d = i
u:
	w = d + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l1 == 0 {
		l = f
		n = w
		goto a
	}
	if uint32(f) < 192 {
		l = f
		n = w
		goto a
	}
	if f&32 == 0 {
		goto v
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	s = al & 63
	if f&16 == 0 {
		goto w
	}
	if f&8 == 0 {
		goto x
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	x = 63
	N = ap & x
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	O = aq & x
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	P = ar & x
	if f&4 == 0 {
		goto y
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Q = 6
	l = as&63 | (f<<30&1073741824 | s<<24 | P<<18 | O<<12 | N<<(uint(Q)%32))
	n = d + Q
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l
	return n
z:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aO
	return Z
f:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = r - b
	return r
A:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aj
	r = k + aj
	goto f
i:
	return ai
B:
	ai = 0
	goto i
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ag = aK - 98
	if 11 < uint32(ag) {
		r = k
		goto f
	}
	ah = int32(1) << (uint(ag) % 32)
	if ah&1331 != 0 {
		goto A
	}
	if ah&524 != 0 {
		goto C
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = base.B2i32(aL|aM == 0)
	r = k + 5
	goto f
D:
	k = b + 32
	goto j
E:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = aI + (b + aJ<<8) - 1
	goto j
F:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W != 10 {
		goto G
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	X = 2
	p = aH << (uint(X) % 32)
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = Y
	Z = b + X
	if Y == -1 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aa
	if aa == -1 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = ab
	if ab == -1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ac
	if ac == -1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = ad
	if ad == -1 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = ae
	if ae != -1 {
		goto z
	}
c:
	if q == 16 {
		goto H
	}
	af = 31
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	return Z
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	y = c + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l1 == 0 {
		e = g
		j = y
		goto b
	}
	if uint32(g) < 192 {
		e = g
		j = y
		goto b
	}
	if g&32 == 0 {
		goto J
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	u = au & 63
	if g&16 == 0 {
		goto K
	}
	if g&8 == 0 {
		goto L
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = 63
	S = ay & z
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	T = az & z
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = aA & z
	if g&4 == 0 {
		goto M
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	V = 6
	e = aB&63 | (g<<30&1073741824 | u<<24 | U<<18 | T<<12 | S<<(uint(V)%32))
	j = c + V
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	if 128 <= uint32(e) {
		goto N
	}
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	A = aC
P:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = A
	if A == e {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = -1
	return j
R:
	t = 29
	c = b
	goto e
q:
	K = 31
	goto t
d:
	switch q - 6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		ai = b
		goto i
	default:
		goto B
	case 9, 10:
		goto F
	case 23, 25:
		d = b
		goto u
	case 24:
		goto R
	case 26:
		t = 31
		c = b
		goto e
	case 104, 105:
		goto D
	case 106:
		goto E
	}
l:
	C = 33
	goto m
n:
	if int32(1)<<(uint(G)%32)&67 != 0 {
		H = 0
		goto p
	}
	goto o
s:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	q = J
	b = i + 1
	goto d
r:
	t = 31
	c = i
	goto e
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	l = f<<6&1984 | ak&63
	n = d + 2
	goto a
w:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = am&63 | (f<<12&61440 | s<<6)
	n = d + 3
	goto a
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	L = 63
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = an&L | (f<<18&1835008 | s<<12 | ao&L<<6)
	n = d + 4
	goto a
y:
	l = f<<24&50331648 | s<<18 | P<<12 | O<<6 | N
	n = d + 5
	goto a
J:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = g<<6&1984 | at&63
	j = c + 2
	goto b
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = av&63 | (g<<12&61440 | u<<6)
	j = c + 3
	goto b
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	R = 63
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = aw&R | (g<<18&1835008 | u<<12 | ax&R<<6)
	j = c + 4
	goto b
M:
	e = g<<24&50331648 | u<<18 | U<<12 | T<<6 | S
	j = c + 5
	goto b
k:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&33554430)+uint32(_consts[10]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<8+9812320+e&127<<1))))
	aF = *(*int32)(unsafe.Add(a, uint32(aE*12)+uint32(_consts[11])))
	A = aF + e
	goto P
N:
	if l1|l2 != 0 {
		goto k
	}
	if 255 < uint32(e) {
		goto k
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	return j
G:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = W
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aG
	return b + 2
H:
	af = 29
	goto I
C:
	r = k + 1
	goto f
}
func Fn2803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, a0, d, a1, T, a2, z, a3, U, V, a4, W, a5, A, X, Y int32
	var a6, J, K, B, a7, Z, aa, a8, ab, a9, C, ac, ba, ad, ae, af int32
	var ag, L, ah, ai, aj, ak, bb, n, o, p, q, bc, D, al, bd, be int32
	var l, E, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var am, b, bt, bu, bv, c, bw, bx, by, bz, an, bA, bB, ao, bC, e int32
	var bD, ap, F, aq, ar, as, r, at, au, bE, bF, bG, av, bH, aw, ax int32
	var bI, f, bJ, ay, G, az, aA, s, aB, aC, bK, bL, bM, aD, bN, bO int32
	var bP, aE, bQ, bR, aF, bS, N, bT, bU, aG, bV, O, bW, bX, aH, bY int32
	var bZ, b0, aI, b1, P, b2, b3, aJ, b4, aK, j, b5, aL, H, aM, aN int32
	var aO, t, aP, aQ, b6, aR, Q, k, b7, aS, I, aT, aU, u, aV, aW int32
	var b8, b9, aX, R, S, g, h, i, v, w, aY, aZ, ca, x, cb int32
	_, _ = bh, bn
	y = 0
	a0 = m.G0
	d = a0 - 32
	m.G0 = d
	Fn2371(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T&-2 != 2 {
		goto u
	}
	z = l0 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 != 6 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W != 0 {
		A = W
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, 12))
	J = 0
	K = a5
w:
	B = l0 - -64
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a7 != 6 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != 0 {
		C = ab
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, 12))
	ag = 0
	L = a9
y:
	if T == 2 {
		D = 0
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah == 3 {
		D = 1
		goto d
	}
	if ah == 2 {
		goto z
	}
	ai = 3
	aj = l0 + 80
	ak = Fn9545(m, aj, ai)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ak != 2 {
		goto A
	}
	n = 9
	o = 2
	p = aj
	q = ai
e:
	Fn9525(m, n, q, 0, o, p)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	return
a:
	return
d:
	if L != 0 {
		goto B
	}
	al = Fn2382(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn27955(m, al)
	a = m.M
	l = al
	E = be
C:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bf != 42 {
		goto k
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bg != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
A:
	D = base.B2i32(ak != 0)
	goto d
z:
	D = 0
	goto d
u:
	Fn9524(m, 2, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	n = 1
	o = y
	p = y
	q = y
	goto e
l:
	n = af
	o = 16
	p = ad
	q = ae
	goto e
i:
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a6 = Fn27955(m, A+X)
	a = m.M
	if Y == a6 {
		J = A
		K = Y
		goto w
	}
	n = 9
	o = X
	p = z
	q = 1
	goto e
v:
	U = 1
	V = Fn9542(m, z, U)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if V != 0 {
		A = V
		goto i
	}
	ad = z
	ae = U
	af = 9
	goto l
j:
	ac = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ba = Fn27955(m, C+16)
	a = m.M
	if ac == ba {
		ag = C
		L = ac
		goto y
	}
	ad = B
	ae = 2
	af = 9
	goto l
x:
	Z = 2
	aa = Fn9542(m, B, Z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aa != 0 {
		C = aa
		goto j
	}
	n = 9
	o = 16
	p = B
	q = Z
	goto e
B:
	l = ag + 16
	E = L
	goto C
k:
	if 157 <= uint32(E) {
		goto D
	}
	if 157 <= uint32(K) {
		goto E
	}
	am = J + 16
	if D != 0 {
		goto F
	}
	aK = 1
	j = Fn9493(m, aK, K+aK)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aL != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = j
g:
	if x == 0 {
		goto c
	}
	Fn9438(m, x)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 156
	bh = Fn11843(m, d+24, 0, 8517996, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn2376(m, 1, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn9438(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 156
	bn = Fn11843(m, d+24, 0, 8517996, d+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn2376(m, 1, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn9438(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
m:
	Fn9438(m, aY)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	x = aZ
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if v == 0 {
		x = w
		goto g
	}
	aY = v
	aZ = w
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	aY = h
	aZ = i
	goto m
F:
	b = Fn2783(m, l, 8774145, d+28, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bu <= 0 {
		goto H
	}
	c = Fn2783(m, am, 8774145, d+28, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bx <= 0 {
		goto I
	}
	ao = 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn9493(m, ao, bC+ao)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ap != 0 {
		goto J
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bF&64 != 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto n
	}
	Fn9438(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = e
	goto g
H:
	Fn2376(m, 0, 8844141)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if by&64 != 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bz - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto o
	}
	Fn9438(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
o:
	Fn2376(m, 0, 8766535)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
K:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(aw)
	ax = 1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn9493(m, ax, bI+ax)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ay != 0 {
		goto L
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bL&64 != 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = bM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	Fn9438(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
p:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bO&64 != 0 {
		v = f
		w = e
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = bP - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		v = f
		w = e
		goto f
	}
	Fn9438(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	v = f
	w = e
	goto f
J:
	F = 0
	aq = ap
M:
	ar = 95
	as = F + e
	r = aq & 255
	if r != 45 {
		goto N
	}
	au = ar
O:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(au)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(F+c+17))))
	F = F + 1
	aq = bE
	goto M
N:
	if r == 0 {
		goto K
	}
	if uint32(r-65) < 26 {
		goto P
	}
	at = r
Q:
	au = at
	goto O
P:
	at = r | 32
	goto Q
R:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bR)
	aF = Fn27963(m, e, f)
	a = m.M
	if aF != e {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aF+bS))))
	switch N - 45 {
	case 0, 19:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto h
	default:
	}
	if N == 95 {
		goto q
	}
	if N != 0 {
		goto h
	}
q:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bT&64 != 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto r
	}
	Fn9438(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
r:
	O = 3
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bW&64 != 0 {
		g = O
		h = f
		i = e
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bX - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		g = O
		h = f
		i = e
		goto b
	}
	Fn9438(m, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = O
	h = f
	i = e
	goto b
L:
	G = aw
	az = ay
S:
	aA = G + f
	s = az & 255
	if s != 45 {
		goto T
	}
	aC = ar
U:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aC)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G+b+17))))
	G = G + 1
	az = bK
	goto S
T:
	if s == 0 {
		goto R
	}
	if uint32(s-65) < 26 {
		goto V
	}
	aB = s
W:
	aC = aB
	goto U
V:
	aB = s | 32
	goto W
h:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bZ&64 != 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
s:
	P = 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if b2&64 != 0 {
		g = P
		h = f
		i = e
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		g = P
		h = f
		i = e
		goto b
	}
	Fn9438(m, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = P
	h = f
	i = e
	goto b
X:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aR)
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	k = Fn9493(m, Q, E+Q)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aS == 0 {
		v = k
		w = j
		goto f
	}
	I = aR
	aT = aS
Y:
	aU = I + k
	u = aT & 255
	if u != 45 {
		goto Z
	}
	aW = aN
aa:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aW)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+(l+1)))))
	I = I + 1
	aT = b8
	goto Y
G:
	H = 0
	aM = aL
ab:
	aN = 95
	aO = H + j
	t = aM & 255
	if t != 45 {
		goto ac
	}
	aQ = aN
ad:
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aQ)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(J+17)))))
	H = H + 1
	aM = b6
	goto ab
ac:
	if t == 0 {
		goto X
	}
	if uint32(t-65) < 26 {
		goto ae
	}
	aP = t
af:
	aQ = aP
	goto ad
ae:
	aP = t | 32
	goto af
ag:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(b9)
	aX = Fn27963(m, j, k)
	a = m.M
	if j == aX {
		goto ah
	}
t:
	g = 2
	h = k
	i = j
	goto b
Z:
	if u == 0 {
		goto ag
	}
	if uint32(u-65) < 26 {
		goto ai
	}
	aV = u
aj:
	aW = aV
	goto aa
ai:
	aV = u | 32
	goto aj
ah:
	R = 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aX+E))))
	if S == 0 {
		g = R
		h = k
		i = j
		goto b
	}
	if S == 45 {
		g = R
		h = k
		i = j
		goto b
	}
	if S == 95 {
		g = R
		h = k
		i = j
		goto b
	}
	goto t
	goto t
}
func Fn3379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, aA, aB, d, x, c, aC, y, z, h, o, p, aD, Q, aE, A int32
	var R, S, T, aF, U, V, aG, aH, W, B, C, i, q, r, aI, X int32
	var aJ, D, Y, Z, aa, aK, ab, ac, aL, ad, ae, aM, aN, aO, E, aP int32
	var aQ, aR, af, aS, aT, e, aU, aV, aW, F, G, f, s, t, aX, ag int32
	var aY, l, ah, ai, aj, aZ, a0, a1, ak, a2, a3, al, a4, a5, am, a6 int32
	var an, a7, ao, a8, a9, ba, bb, H, bc, bd, be, ap, bf, bg, g, bh int32
	var bi, bj, aq, I, ar, u, bk, v, bl, bm, bn, bo, bp, as, bq, at int32
	var au, av, br, J, K, aw, L, n, N, ax, w, bs, ay, bt, az, O int32
	var b, bu int32
	var j, k int64
	P = 0
	aA = m.G0
	m.G0 = aA - 32
	aB = m.G0
	if aB < P {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto d
	}
	d = P
	x = l1
e:
	c = l1 + d
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aC {
	case 0:
		goto f
	default:
	case 9, 10, 12, 13, 32:
		goto g
	case 62:
		goto h
	}
i:
	at = 1
	au = d + at
	av = l1 + au
	if av != l2 {
		d = au
		x = x + at
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = br
	K = av
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = K - J
	if uint32(aw) < uint32(L+n) {
		goto k
	}
	az = J
	O = L
l:
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = O + n
	b = K
b:
	bu = m.G0
	m.G0 = bu + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
d:
	J = l1
	K = l1
	goto j
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(G-f)) <= uint32(F) {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = Fn3530(m, s, c+(F-f-s)+4096)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	ag = t + (G - s)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + (F - s - f) + l1 + d + 4096
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = ag
	ah = aY
u:
	ai = c - f
	if ai != 0 {
		goto v
	}
w:
	aj = l - f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj + l1 + d
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aZ == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aj+c+3) <= uint32(aq) {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - I + 4099
	u = Fn3530(m, I, ar)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + ar
	v = u + (l - I - f) + l1 + d
z:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bl)
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v + 3
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bn, c, 45)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(as)+36))
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = bq | 1
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(C-i)) <= uint32(B) {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = Fn3530(m, q, l1+(B-i-q)+d+4096)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto r
	}
	X = r + (C - q)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + (B - q - i) + l1 + d + 4096
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = X
	Y = aJ
B:
	Z = c - i
	if Z != 0 {
		goto C
	}
D:
	aa = D - i
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa + l1 + d
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = Fn3123(m, aK, ab, l1+(aa-ab)+d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ac == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aM&16 == 0 {
		goto F
	}
	E = ad
G:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+44)))
	if aP&1 != 0 {
		goto H
	}
	af = E
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l0, af, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto J
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aW
	b = c + 1
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(z-h)) <= uint32(y) {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = Fn3530(m, o, l1+(y-h-o)+d+4096)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto s
	}
	Q = p + (z - o)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + (y - o - h) + l1 + d + 4096
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = Q
	R = aE
L:
	S = c - h
	if S != 0 {
		goto M
	}
N:
	T = A - h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T + l1 + d
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = Fn3123(m, aF, U, l1+(T-U)+d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if V == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2528
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	b = c + 1
	goto b
K:
	A = z
	R = h
	goto L
a:
	return 0
M:
	base.MemoryCopy(m, A, R, S)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
A:
	D = C
	Y = i
	goto B
C:
	base.MemoryCopy(m, D, Y, Z)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
F:
	Fn3365(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = aO
	goto G
H:
	Fn3366(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = aR
	goto I
J:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aV == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
t:
	l = G
	ah = f
	goto u
v:
	base.MemoryCopy(m, l, ah, ai)
	goto w
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ak
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, a2, ak, 14)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+44))
	*(*int32)(unsafe.Add(a, uint32(al)+44)) = a4 | 4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = Fn3123(m, a5, am, a6-am)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if an == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = an
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a9&16 == 0 {
		goto Q
	}
	H = ao
R:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+44)))
	if bc&1 != 0 {
		goto S
	}
	ap = H
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ap, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g == 0 {
		goto U
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bj
	b = l2
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
Q:
	Fn3365(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = bb
	goto R
S:
	Fn3366(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = be
	goto T
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bi == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
y:
	v = l + (x - f)
	goto z
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = aw + n - N + 4096
	w = Fn3530(m, N, ax)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + ax
	ay = w + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ay
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	az = bt
	O = ay
	goto l
m:
	base.MemoryCopy(m, O, az, n)
	goto n
}
func Fn3442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, aD, aE, c, y, b, aF, z, A, g, n, o, aG, U, aH, B int32
	var V, W, X, aI, Y, Z, aJ, aa, aK, C, D, h, p, q, aL, ab int32
	var aM, E, ac, ad, ae, aN, af, ag, aO, ah, aP, F, G, i, r, s int32
	var aQ, ai, aR, H, aj, ak, al, aS, am, an, aT, I, aU, aV, aW, aX int32
	var J, aY, aZ, a0, ao, a1, a2, e, a3, a4, a5, a6, a7, ap, a8, a9 int32
	var K, L, f, t, u, ba, aq, bb, k, ar, as, at, au, N, av, v int32
	var bc, w, bd, be, bf, bg, aw, ax, ay, bh, O, P, az, Q, l, R int32
	var aA, x, bi, aB, bj, aC, S, d, bk int32
	var j int64
	T = 0
	aD = m.G0
	m.G0 = aD - 32
	aE = m.G0
	if aE < T {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto d
	}
	c = T
	y = l1
e:
	b = l1 + c
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aF {
	case 0:
		goto f
	default:
	case 9, 10, 12, 13, 32:
		goto g
	case 47:
		goto h
	case 62:
		goto i
	}
j:
	aw = 1
	ax = c + aw
	ay = l1 + ax
	if ay != l2 {
		c = ax
		y = y + aw
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = bh
	P = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = P - O
	if uint32(az) < uint32(Q+l) {
		goto l
	}
	aC = O
	S = Q
m:
	if l != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = S + l
	d = P
a:
	bk = m.G0
	m.G0 = bk + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
d:
	O = l1
	P = l1
	goto k
f:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if a6 == 1 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(L-f)) <= uint32(K) {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = Fn3530(m, t, b+(K-f-t)+4096)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto r
	}
	aq = u + (L - t)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + (K - t - f) + l1 + c + 4096
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = aq
	ar = bb
x:
	as = b - f
	if as != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	at = b + (k - f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(at+3) <= uint32(au) {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = au - N + 4099
	v = Fn3530(m, N, av)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + av
	w = v + (k - N - f) + l1 + c
B:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w + 3
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bf, b, 45)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(G-i)) <= uint32(F) {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = Fn3530(m, r, l1+(F-i-r)+c+4096)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto s
	}
	ai = s + (G - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + (F - r - i) + l1 + c + 4096
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = ai
	aj = aR
D:
	ak = b - i
	if ak != 0 {
		goto E
	}
F:
	al = H - i
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = al + l1 + c
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = Fn3535(m, aS, am, l1+(al-am)+c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if an == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+28))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aV&16 == 0 {
		goto H
	}
	J = I
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if aY&1 != 0 {
		goto J
	}
	ao = J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto L
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a5
	d = b + 1
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(D-h)) <= uint32(C) {
		goto M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = Fn3530(m, p, l1+(C-h-p)+c+4096)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto t
	}
	ab = q + (D - p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + (C - p - h) + l1 + c + 4096
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = ab
	ac = aM
N:
	ad = b - h
	if ad != 0 {
		goto O
	}
P:
	ae = E - h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae + l1 + c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ag = Fn3535(m, aN, af, l1+(ae-af)+c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if ag == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2548
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = b
	d = b + 1
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(A-g)) <= uint32(z) {
		goto R
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = Fn3530(m, n, l1+(z-g-n)+c+4096)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	if o == 0 {
		goto u
	}
	U = o + (A - n)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o + (z - n - g) + l1 + c + 4096
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = U
	V = aH
S:
	W = b - g
	if W != 0 {
		goto T
	}
U:
	X = B - g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X + l1 + c
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = Fn3535(m, aI, Y, l1+(X-Y)+c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if Z == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b
	d = b + 1
	goto a
R:
	B = A
	V = g
	goto S
b:
	return 0
T:
	base.MemoryCopy(m, B, V, W)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
M:
	E = D
	ac = h
	goto N
O:
	base.MemoryCopy(m, E, ac, ad)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
C:
	H = G
	aj = i
	goto D
E:
	base.MemoryCopy(m, H, aj, ak)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
H:
	Fn3365(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = aX
	goto I
J:
	Fn3366(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = a0
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ap
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, a8, ap, 16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	d = l2
	goto a
w:
	k = L
	ar = f
	goto x
y:
	base.MemoryCopy(m, k, ar, as)
	goto z
A:
	w = k + (y - f)
	goto B
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az + l - R + 4096
	x = Fn3530(m, R, aA)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aA
	aB = x + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aC = bj
	S = aB
	goto m
n:
	base.MemoryCopy(m, S, aC, l)
	goto o
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, q, U, V, W, X, Y, Z, B, bt, bu, aa, ab, C, D int32
	var E, ac, b, c, e, d, ad, bv, r, h, ae, bw, af, ag, ah, ai int32
	var aj, ak, F, bx, by, al, am, s, an, bz, bA, G, ao, bB, H, t int32
	var u, ap, aq, ar, as, at, au, I, bC, bD, av, aw, ax, bE, ay, az int32
	var aA, aB, aC, aD, J, bF, bG, aE, aF, v, aG, bH, bI, K, aH, bJ int32
	var aI, aJ, aK, aL, aM, aN, L, bK, bL, aO, aP, w, aQ, bM, bN, N int32
	var aR, bO, bP, O, aS, aT, aU, aV, aW, aX, P, bQ, bR, aY, aZ, Q int32
	var a0, a1, x, a2, a3, bS, bT, i, bU, R, a4, a5, a6, a7, a8, a9 int32
	var S, bV, bW, ba, bb, y, bc, bX, bY, bd, z, be, bf, bZ, b0, bg int32
	var bh, j, k, bi, l, n, b1, bj, bk, bl, bm, bn, bo, bp, T, b2 int32
	var b3, bq, br, A, bs, b4, b5, f, g int32
	o = l1 << 1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(o) {
		goto j
	}
	C = q
	D = p
k:
	if l1 != 0 {
		goto l
	}
	l = C
	n = D
m:
	if l3 == 0 {
		f = l
		g = n
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 0 {
		f = l
		g = n
		goto a
	}
	if uint32(n-l) <= 2 {
		goto n
	}
	A = l
	bs = n
o:
	b4 = 66
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(b4)
	b5 = 10267
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(b5)
	f = A + 3
	g = bs
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return
j:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	V = 1
	W = p - U - 16
	X = int32(uint32(W) >> (uint(V) % 32))
	if uint32(o) < uint32(X) {
		goto p
	}
	Y = o
q:
	Z = Y + W
	B = Fn9502(m, U, V, Z, 17)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if B == 0 {
		f = q
		g = p
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	aa = 16
	ab = B + aa
	C = ab + (q - bu) - aa
	D = Z + ab
	goto k
p:
	Y = X
	goto q
b:
	return
l:
	E = l0
	ac = l1
	b = C
	c = D
	e = o + 2
r:
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(d) <= 1119 {
		goto s
	}
	if d == 8254 {
		ae = 126
		goto t
	}
	if uint32(d+-8192) <= 4351 {
		r = d<<1 + 22071008
		goto e
	}
	if uint32(d-19968) <= 20991 {
		r = d<<1 + 22056160
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(d) < uint32(ad) {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(bv) <= uint32(d) {
		goto f
	}
	r = (d-ad)<<1 + 22138080
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if h != 0 {
		goto u
	}
f:
	if 65292 < d {
		goto v
	}
	if d == 0 {
		goto w
	}
	if d != 165 {
		goto x
	}
	ae = 92
t:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw != 1 {
		goto y
	}
	G = b
	ao = c
z:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ae)
	j = G + 1
	k = ao
d:
	bi = ac - 1
	if bi != 0 {
		E = E + 4
		ac = bi
		b = j
		c = k
		e = e - 2
		goto r
	}
	l = j
	n = k
	goto m
g:
	j = bg + 2
	k = bh
	goto d
c:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bU != 3 {
		goto A
	}
	z = b
	be = c
B:
	bf = 127
	bZ = i & bf
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(bZ)
	b0 = int32(uint32(i)>>8) & bf
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b0)
	bg = z
	bh = be
	goto g
C:
	i = 8514
	goto c
D:
	if uint32((h-161)&65535) <= 62 {
		goto E
	}
	if uint32(h) <= 32895 {
		i = h
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP != 4 {
		goto F
	}
	x = b
	a2 = c
G:
	a3 = 127
	bS = h & a3
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(bS)
	bT = int32(uint32(h)>>8) & a3
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bT)
	bg = x
	bh = a2
	goto g
h:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 0 {
		goto H
	}
	K = b
	aH = c
I:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	j = K + 1
	k = aH
	goto d
u:
	if 127 < uint32(h) {
		goto D
	}
	ax = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, d, 2741, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	H = e - 4
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(H) <= uint32(t-u) {
		j = u
		k = t
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aq = 1
	ar = t - ap - 16
	as = int32(uint32(ar) >> (uint(aq) % 32))
	if uint32(H) < uint32(as) {
		goto J
	}
	at = H
K:
	au = at + ar
	I = Fn9502(m, ap, aq, au, 17)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if I == 0 {
		f = u
		g = t
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	av = 16
	aw = I + av
	j = aw + (u - bD) - av
	k = aw + au
	goto d
x:
	if d == 8741 {
		goto C
	}
	goto i
v:
	switch d - 65504 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	if d != 65293 {
		goto O
	}
	i = 8541
	goto c
s:
	r = d<<1 + 22085152
	goto e
w:
	ax = 0
	goto h
y:
	if uint32(c-b) < uint32(e) {
		goto P
	}
	s = b
	an = c
Q:
	bz = 74
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bz)
	bA = 10267
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	G = s + 3
	ao = an
	goto z
P:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = 1
	ah = c - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(e) < uint32(ai) {
		goto R
	}
	aj = e
S:
	ak = aj + ah
	F = Fn9502(m, af, ag, ak, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if F == 0 {
		f = b
		g = c
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = F
	al = 16
	am = F + al
	s = am + (b - by) - al
	an = am + ak
	goto Q
R:
	aj = ai
	goto S
N:
	i = 8780
	goto c
M:
	i = 8562
	goto c
L:
	i = 8561
	goto c
O:
	if d != 65340 {
		goto i
	}
	i = 8512
	goto c
J:
	at = as
	goto K
H:
	if uint32(c-b) < uint32(e) {
		goto T
	}
	v = b
	aG = c
U:
	bH = 66
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bH)
	bI = 10267
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	K = v + 3
	aH = aG
	goto I
T:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	az = 1
	aA = c - ay - 16
	aB = int32(uint32(aA) >> (uint(az) % 32))
	if uint32(e) < uint32(aB) {
		goto V
	}
	aC = e
W:
	aD = aC + aA
	J = Fn9502(m, ay, az, aD, 17)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if J == 0 {
		f = b
		g = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	aE = 16
	aF = J + aE
	v = aF + (b - bG) - aE
	aG = aF + aD
	goto U
V:
	aC = aB
	goto W
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ != 2 {
		goto X
	}
	N = b
	aR = c
Y:
	bO = h & 127
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bO)
	j = N + 1
	k = aR
	goto d
X:
	if uint32(c-b) < uint32(e) {
		goto Z
	}
	w = b
	aQ = c
aa:
	bM = 73
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bM)
	bN = 10267
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	N = w + 3
	aR = aQ
	goto Y
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aJ = 1
	aK = c - aI - 16
	aL = int32(uint32(aK) >> (uint(aJ) % 32))
	if uint32(e) < uint32(aL) {
		goto ab
	}
	aM = e
ac:
	aN = aM + aK
	L = Fn9502(m, aI, aJ, aN, 17)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if L == 0 {
		f = b
		g = c
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	aO = 16
	aP = L + aO
	w = aP + (b - bL) - aO
	aQ = aP + aN
	goto aa
ab:
	aM = aL
	goto ac
F:
	O = e + 2
	if uint32(c-b) < uint32(O) {
		goto ad
	}
	Q = b
	a0 = c
ae:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1143481371
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a1
	x = Q + a1
	a2 = a0
	goto G
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aT = 1
	aU = c - aS - 16
	aV = int32(uint32(aU) >> (uint(aT) % 32))
	if uint32(O) < uint32(aV) {
		goto af
	}
	aW = O
ag:
	aX = aW + aU
	P = Fn9502(m, aS, aT, aX, 17)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if P == 0 {
		f = b
		g = c
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aY = 16
	aZ = P + aY
	Q = aZ + (b - bR) - aY
	a0 = aZ + aX
	goto ae
af:
	aW = aV
	goto ag
A:
	R = e + 1
	if uint32(c-b) < uint32(R) {
		goto ah
	}
	y = b
	bc = c
ai:
	bX = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bX)
	bY = 9243
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bY)
	bd = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bd
	z = y + bd
	be = bc
	goto B
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a5 = 1
	a6 = c - a4 - 16
	a7 = int32(uint32(a6) >> (uint(a5) % 32))
	if uint32(R) < uint32(a7) {
		goto aj
	}
	a8 = R
ak:
	a9 = a8 + a6
	S = Fn9502(m, a4, a5, a9, 17)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if S == 0 {
		f = b
		g = c
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	ba = 16
	bb = S + ba
	y = bb + (b - bW) - ba
	bc = bb + a9
	goto ai
aj:
	a8 = a7
	goto ak
n:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bk = 1
	bl = 3
	bm = n - bj - 16
	bn = int32(uint32(bm) >> (uint(bk) % 32))
	if uint32(bn) <= uint32(bl) {
		goto al
	}
	bo = bn
am:
	bp = bo + bm
	T = Fn9502(m, bj, bk, bp, 17)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if T == 0 {
		f = l
		g = n
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = T
	bq = 16
	br = T + bq
	A = br + (l - b3) - bq
	bs = bp + br
	goto o
al:
	bo = bl
	goto am
}
func Fn4500(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, ab, ac, ad, z, k, ae, A, af, aJ, i, B, l, C, ag int32
	var n, D, h, aK, o, aL, E, F, G, aM, ah, ai, aN, aj, H, ak int32
	var I, p, aO, al, q, aP, J, aQ, r, K, s, aR, L, j, am, N int32
	var an, ao, O, aS, ap, P, t, aT, Q, R, aq, S, T, U, ar, as int32
	var f, aU, at, au, av, u, aV, aw, ax, V, v, ay, W, az, X, aA int32
	var Y, Z, aa, aB, aC, g, aD, aW, aE, aF, aG, w, aX, x, y, aH int32
	var a, b, aI int32
	_ = aM
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	ab = e - d
	if ab <= 1 {
		goto j
	}
k:
	ac = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	switch ac - 34 {
	case 0:
		goto l
	case 1, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto m
	case 2:
		goto n
	case 5:
		goto o
	case 11:
		goto p
	case 13:
		goto q
	case 24:
		goto r
	case 29:
		goto s
	case 35, 67:
		goto t
	default:
	}
	if ac == 0 {
		goto b
	}
m:
	ad = 6
	z = d + 1
	if uint32(e) <= uint32(z) {
		a = z
		b = ad
		goto a
	}
	k = z
u:
	ae = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	switch ae - 34 {
	case 0, 2, 5, 11, 13, 24, 29, 35, 67:
		goto d
	case 1, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto v
	default:
	}
	if ae == 0 {
		goto d
	}
v:
	A = k + 1
	if uint32(A) < uint32(e) {
		k = A
		goto u
	}
	a = A
	b = ad
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
	aI = b
w:
	return aI
j:
	if uint32(e-1) <= uint32(d) {
		aI = 6
		goto w
	}
	goto k
b:
	aH = 1
	a = d + aH
	b = aH
	goto a
c:
	if y == 0 {
		goto b
	}
	a = x
	b = 1
	goto a
l:
	X = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = X
	aA = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aA == 0 {
		goto b
	}
	Y = X
	Z = 0
	aa = X
	aB = aA
x:
	aC = aB & 255
	if aC != 34 {
		goto y
	}
	g = aa + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = g
	if uint32(e) <= uint32(g) {
		goto z
	}
	aD = 1
	aW = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if aW != 34 {
		a = g
		b = aD
		goto a
	}
	aE = g
	aF = aD
	aG = g
A:
	w = aG + 1
	if uint32(e) <= uint32(w) {
		goto B
	}
	aX = int32(*(*uint8)(unsafe.Add(c, uint32(w))))
	Y = aE
	Z = aF
	aa = w
	aB = aX
	goto x
n:
	*(*int32)(unsafe.Add(c, uint32(l0))) = d + 1
	aw = int32(*(*int8)(unsafe.Add(c, uint32(d)+1)))
	if aw < 0 {
		goto e
	}
	switch aw&255 - 36 {
	case 0:
		az = d
		goto f
	default:
		goto b
	case 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto e
	}
o:
	R = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = R
	aq = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aq == 0 {
		goto b
	}
	S = R
	T = 0
	U = R
	ar = aq
C:
	as = ar & 255
	if as != 39 {
		goto D
	}
	f = U + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = f
	if uint32(e) <= uint32(f) {
		goto E
	}
	aU = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if aU != 39 {
		goto F
	}
	at = f
	au = 2
	av = f
G:
	u = av + 1
	if uint32(e) <= uint32(u) {
		goto H
	}
	aV = int32(*(*uint8)(unsafe.Add(c, uint32(u))))
	S = at
	T = au
	U = u
	ar = aV
	goto C
p:
	aS = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aS != 45 {
		goto b
	}
	ap = 6
	P = d + 2
	if uint32(e) <= uint32(P) {
		a = P
		b = ap
		goto a
	}
	t = P
I:
	aT = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	if aT != 10 {
		goto J
	}
	a = t
	b = 1
	goto a
q:
	aQ = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aQ != 42 {
		goto b
	}
	r = 6
	K = d + 2
	if uint32(e) <= uint32(K) {
		a = K
		b = r
		goto a
	}
	s = K
K:
	aR = int32(*(*uint8)(unsafe.Add(c, uint32(s))))
	if aR != 42 {
		ao = s
		goto g
	}
	L = s + 1
	if uint32(e) <= uint32(L) {
		a = L
		b = r
		goto a
	}
	j = L
L:
	am = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if am == 42 {
		goto M
	}
	if am != 47 {
		ao = j
		goto g
	}
	an = 1
	a = j + an
	b = an
	goto a
r:
	aN = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	switch aN - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto N
	case 10:
		goto O
	default:
		goto b
	}
s:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	aM = base.B2i32(G == 63)
	if G == 63 {
		goto P
	}
	ah = d + 1
Q:
	if G == 63 {
		goto R
	}
	ai = 3
S:
	a = ah
	b = ai
	goto a
t:
	af = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = af
	aJ = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aJ != 39 {
		goto b
	}
	i = af
	B = 0
T:
	l = 6
	C = i + 1
	if uint32(e) <= uint32(C) {
		goto U
	}
	ag = C
	n = i
V:
	D = int32(*(*uint8)(unsafe.Add(c, uint32(n)+1)))
	if D != 92 {
		goto W
	}
	o = n + 2
	if uint32(e) <= uint32(o) {
		goto X
	}
	aL = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if aL != 0 {
		E = o
		goto h
	}
	x = i
	y = B
	goto c
Y:
	a = k
	b = 1
	goto a
d:
	goto Y
U:
	a = C
	b = l
	goto a
Z:
	a = F
	b = l
	goto a
h:
	F = E + 1
	if uint32(F) < uint32(e) {
		ag = F
		n = E
		goto V
	}
	goto Z
W:
	if D == 0 {
		goto aa
	}
	if D != 39 {
		E = ag
		goto h
	}
	h = n + 2
	*(*int32)(unsafe.Add(c, uint32(l0))) = h
	if uint32(e) <= uint32(h) {
		a = h
		b = l
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if aK != 39 {
		a = h
		b = 1
		goto a
	}
	i = h
	B = 3
	goto T
aa:
	x = i
	y = B
	goto c
X:
	a = o
	b = l
	goto a
P:
	ah = d + 2
	goto Q
R:
	ai = 4
	goto S
ab:
	a = p
	b = 2
	goto a
ac:
	q = H
ad:
	aP = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	if aP == 58 {
		goto ae
	}
	a = q
	b = 1
	goto a
N:
	ak = 6
	I = d + 2
	if uint32(e) <= uint32(I) {
		a = I
		b = ak
		goto a
	}
	p = I
af:
	aO = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	switch aO - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto ag
	default:
		goto ab
	}
O:
	aj = 6
	H = d + 2
	if uint32(e) <= uint32(H) {
		a = H
		b = aj
		goto a
	}
	goto ac
ah:
	a = d + ab
	b = ak
	goto a
ag:
	al = p + 1
	if al != e {
		p = al
		goto af
	}
	goto ah
ae:
	J = q + 1
	if uint32(J) < uint32(e) {
		q = J
		goto ad
	}
	a = J
	b = aj
	goto a
ai:
	a = O
	b = r
	goto a
g:
	O = ao + 1
	if uint32(O) < uint32(e) {
		s = O
		goto K
	}
	goto ai
M:
	N = j + 1
	if uint32(N) < uint32(e) {
		j = N
		goto L
	}
	a = N
	b = r
	goto a
J:
	Q = t + 1
	if uint32(Q) < uint32(e) {
		t = Q
		goto I
	}
	a = Q
	b = ap
	goto a
F:
	a = f
	b = 1
	goto a
D:
	if as == 0 {
		x = S
		y = T
		goto c
	}
	at = S
	au = T
	av = U
	goto G
E:
	a = f
	b = 6
	goto a
H:
	a = u
	b = 6
	goto a
f:
	a = az + 2
	b = 5
	goto a
e:
	ax = 6
	V = d + 2
	if uint32(e) <= uint32(V) {
		a = V
		b = ax
		goto a
	}
	v = V
aj:
	ay = int32(*(*int8)(unsafe.Add(c, uint32(v))))
	if ay < 0 {
		goto i
	}
	switch ay&255 - 36 {
	case 0:
	default:
		goto b
	case 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto i
	}
	az = v - 1
	goto f
i:
	W = v + 1
	if uint32(W) < uint32(e) {
		v = W
		goto aj
	}
	a = W
	b = ax
	goto a
z:
	a = g
	b = 6
	goto a
y:
	if aC == 0 {
		x = Y
		y = Z
		goto c
	}
	aE = Y
	aF = Z
	aG = aa
	goto A
B:
	a = w
	b = 6
	goto a
}
func Fn4638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, c, A, aJ, o, aK, l, e, aL, aM, p, aN, O, aO, B, C int32
	var P, Q, R, q, S, r, T, aP, D, aQ, s, aR, U, aS, aT, V int32
	var t, aU, aV, aW, aX, aY, W, u, aZ, a0, a1, a2, a3, X, Y, a4 int32
	var E, a5, a6, Z, a7, aa, a8, a9, ab, v, F, ba, bb, ac, bc, bd int32
	var ad, G, be, H, ae, af, bf, ag, bg, bh, bi, b, ah, ai, bj, bk int32
	var bl, aj, bm, bn, bo, n, bp, bq, br, bs, ak, bt, bu, al, bv, w int32
	var bw, am, bx, by, an, x, bz, bA, bB, bC, bD, I, f, bE, bF, ao int32
	var bG, ap, bH, aq, ar, bI, d, bJ, bK, as, at, bL, bM, au, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, J, g, b0, b1, av int32
	var b2, aw, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ax, cf int32
	var y, ay, cg, az, ch, ci, K, h, cj, aA, ck, z, aB, cl, aC, cm int32
	var i, cn, aD, co, cp, cq, cr, L, j, cs, ct, aE, cu, aF, cv, cw int32
	var cx, N, k, cy, cz, aG, cA, aH, cB int32
	_ = bk
	aI = m.G0
	c = aI - 96
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-6) <= 4294967292 {
		goto z
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto A
	}
	D = e
B:
	if D != 0 {
		goto C
	}
	Fn9525(m, 9, 1, 0, 18, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	return
z:
	Fn9524(m, 3, 5)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	o = 0
	Fn9525(m, 1, o, o, o, o)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	return
h:
	u = l0 + 80
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch aZ - 7 {
	case 0:
		X = 1
		goto D
	case 1:
		goto E
	default:
	}
	X = 0
D:
	Y = X
F:
	if Y == 0 {
		goto G
	}
	if A != 3 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(a9-16)))
	if ab != 0 {
		ae = ab
		af = 9067852
		goto i
	}
I:
	ag = 0
	Fn11869(m, ag, 8915501, ag)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
C:
	aX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9525(m, 3, 1, aX+16, 0, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
d:
	s = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR != 6 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if V != 0 {
		t = V
		goto j
	}
	W = 0
	goto h
A:
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if p == e {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aN&1 != 0 {
		goto K
	}
	R = p
L:
	q = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(q == e)
	if q == e {
		r = S
		goto e
	}
	if q != 0 {
		R = q
		goto L
	}
	r = S
e:
	T = r
M:
	if T != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	D = aP
	goto B
K:
	O = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if O == 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+288))
	B = aO
	C = O - 1
O:
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = base.B2i32(P == e)
	if P == e {
		r = Q
		goto e
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto O
	}
	r = Q
	goto e
N:
	T = 0
	goto M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aV = Fn27955(m, t+16)
	a = m.M
	if aU == aV {
		W = t
		goto h
	}
	Fn9525(m, 9, 2, 0, 16, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
J:
	U = Fn9542(m, s, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if U != 0 {
		t = U
		goto j
	}
	Fn9525(m, 9, 2, 0, 16, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	a3 = Fn11690(m, a1, a2)
	a = m.M
	Y = a3
	goto F
G:
	Fn9525(m, 9, 3, 0, 10, u)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
k:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ah)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = W + 16
	bk = Fn11843(m, c+92, 0, 9260627, c+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
P:
	aj = Fn27096(m, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if aj != 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n = Fn27097(m, b, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Fn9438(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if n == 0 {
		goto R
	}
	if n == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+28))
	al = bu
T:
	if al != 4 {
		goto l
	}
	Fn27076(m, n)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bw == 7 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+256))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, ar, u, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[18]))
	if bK != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+64))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if at != 0 {
		goto V
	}
	au = as
W:
	bN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if bQ != 0 {
		goto f
	}
X:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn4639(m, b, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == -1 {
		goto Y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	m.T0[b5].(func(*base.Module, int32))(m, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, _consts[18]))
	if cb == 0 {
		goto X
	}
f:
	Fn11459(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
m:
	cd = Fn27099(m, b, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 1 {
		goto Z
	}
	ax = Fn27096(m, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ax == 0 {
		goto n
	}
	y = ax
	ay = 0
aa:
	if y == 0 {
		goto ab
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+28))
	az = cg
ac:
	if az == 1 {
		i = ay
		goto c
	}
	if b == 0 {
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if ch == 0 {
		goto ae
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+724))
	K = ci
o:
	h = Fn4567(m, K)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h + aA
	Fn8924(m, 0, 2, 8575954, c+aA)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	z = 1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aB&64 != 0 {
		i = z
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = cl - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		i = z
		goto c
	}
	if aB&128 != 0 {
		goto af
	}
	Fn9438(m, h)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	i = z
c:
	Fn27076(m, y)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aD = Fn27096(m, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aD != 0 {
		y = aD
		ay = i
		goto aa
	}
	if i&1 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bh == 1 {
		b = H
		ah = v
		ai = G
		goto k
	}
	Fn9533(m, 4, 8601674, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
i:
	bf = *(*int32)(unsafe.Add(a, _consts[19]))
	b = ae
	ah = bf
	ai = af
	goto k
p:
	if A != 5 {
		goto ah
	}
	F = l0 + 112
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ba == 6 {
		goto ai
	}
	ac = Fn9542(m, F, 5)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ac != 0 {
		ad = ac
		goto q
	}
	Fn9525(m, 9, 5, 0, 4, F)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
H:
	E = l0 + 96
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a5 == 6 {
		goto aj
	}
	Z = Fn9542(m, E, 4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if Z != 0 {
		v = Z
		goto p
	}
	aa = 4
	Fn9525(m, 9, aa, 0, aa, E)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	v = a6
	goto p
ah:
	G = 9067852
ak:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(be-16)))
	if H == 0 {
		goto I
	}
	if v != 0 {
		goto ag
	}
	ae = H
	af = G
	goto i
q:
	G = ad + 16
	goto ak
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	ad = bb
	goto q
Q:
	Fn27076(m, aj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto P
Z:
	if b == 0 {
		goto al
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if cw == 0 {
		goto am
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+724))
	N = cx
r:
	k = Fn4567(m, N)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k + 16
	Fn8924(m, 0, 2, 8575932, c+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aG&64 != 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = cA - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	if aG&128 != 0 {
		goto an
	}
	Fn9438(m, k)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn27076(m, n)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if b == 0 {
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if cq == 0 {
		goto ap
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+724))
	L = cr
t:
	j = Fn4567(m, L)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	Fn8924(m, 0, 2, 8575954, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aE&64 != 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = cu - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto g
	}
	if aE&128 != 0 {
		goto aq
	}
	Fn9438(m, j)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	if b == 0 {
		goto ar
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ak = bs
as:
	if ak != 4 {
		goto l
	}
	Fn27076(m, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ar:
	ak = 1
	goto as
S:
	al = 7
	goto T
U:
	am = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if am == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+16))
	an = am
	x = by
at:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if bz == 0 {
		goto u
	}
	bA = Fn4639(m, b, x)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != -1 {
		goto u
	}
	if b == 0 {
		goto au
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if bC == 0 {
		goto av
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+724))
	I = bD
v:
	f = Fn4567(m, I)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + 16
	Fn8924(m, 0, 2, 8575610, c+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ao&64 != 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = bG - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto w
	}
	if ao&128 != 0 {
		goto aw
	}
	Fn9438(m, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aq = an - 1
	if aq != 0 {
		an = aq
		x = x + (bx<<1&8 ^ 24)
		goto at
	}
	goto m
au:
	I = 9327185
	goto v
av:
	I = 9301590
	goto v
aw:
	Fn27978(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
V:
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	au = bM
	goto W
Y:
	Fn11459(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if b == 0 {
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if bY == 0 {
		goto ay
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	J = bZ
x:
	g = Fn4567(m, J)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g + 16
	Fn8924(m, 0, 2, 8575610, c - -64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av&64 != 0 {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto y
	}
	if av&128 != 0 {
		goto az
	}
	Fn9438(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ax:
	J = 9327185
	goto x
ay:
	J = 9301590
	goto x
az:
	Fn27978(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
ab:
	az = 7
	goto ac
ad:
	K = 9327185
	goto o
ae:
	K = 9301590
	goto o
af:
	Fn27978(m, h)
	a = m.M
	i = z
	goto c
ao:
	L = 9327185
	goto t
ap:
	L = 9301590
	goto t
aq:
	Fn27978(m, j)
	a = m.M
	goto g
al:
	N = 9327185
	goto r
am:
	N = 9301590
	goto r
an:
	Fn27978(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, cq, b, aV, cr, cs, ct, aW, t, aX, z, aY, J, aZ, cu, a0 int32
	var a1, s, n, o, p, q, r, cv, cw, l, a2, cx, cy, d, a3, A int32
	var a4, K, L, a5, cz, a6, cA, a7, N, a8, O, a9, ba, P, Q, bb int32
	var cB, bc, cC, bd, R, be, S, cD, T, u, bf, U, V, bg, cE, bh int32
	var cF, bi, W, bj, X, cG, bk, Y, Z, bl, cH, bm, cI, bn, aa, bo int32
	var ab, cJ, cK, cL, ac, cM, cN, ad, cO, cP, cQ, cR, B, bp, cS, bq int32
	var ae, af, br, cT, bs, cU, bt, ag, bu, ah, cV, ai, bv, bw, bx, aj int32
	var ak, by, cW, bz, cX, bA, al, bB, am, bC, cY, an, ao, bD, bE, ap int32
	var aq, bF, cZ, bG, c0, bH, ar, bI, as, bJ, c1, bK, bL, bM, bN, at int32
	var au, bO, c2, bP, c3, bQ, av, bR, aw, bS, c4, bT, bU, ax, ay, bV int32
	var c5, bW, c6, bX, az, bY, aA, c7, h, e, f, g, i, bZ, b0, c8 int32
	var b1, b2, c9, b3, b4, da, db, dc, b5, j, dd, de, df, aB, dg, dh int32
	var aC, di, dj, dk, dl, C, aD, b6, aE, b7, b8, dm, b9, ca, dn, do int32
	var dp, cb, k, dq, x, cc, cd, ce, cf, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, dr, D, aN, aO, aP, aQ, cg, ch, ci, cj, ds, dt, du, dv, dw int32
	var ck, cl, aR, E, F, aS, aT, aU, y, G, H, I, dx, dy, dz, dA int32
	var dB, dC, dD, dE, cm, dF, v, cn, dG, dH, dI, dJ, co, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, cp, dV, w int32
	var dW, dX float64
	c = 0
	cq = m.G0
	b = cq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aV = -1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 100
	cs = Fn9560(m, cr, 8389267, b+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == -1 {
		w = aV
		goto e
	}
	aW = 2
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		goto F
	}
	z = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	switch aY - 1 {
	case 0:
		aR = z
		E = z
		F = c
		aS = c
		aT = c
		aU = aW
		y = c
		G = c
		H = c
		I = c
		goto i
	default:
	case 6:
		goto G
	}
	switch aY - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if b7 == 10 {
		goto K
	}
	b9 = aE
	ca = b7
L:
	switch ca&255 - 2 {
	case 0, 1, 16:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8, 9, 13, 15:
		goto T
	case 10:
		goto U
	case 11:
		goto V
	case 12:
		goto W
	case 14:
		goto X
	case 17:
		goto Y
	default:
		cb = 8710061
	}
Z:
	k = cb
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn8924(m, 0, 2, 9248333, b)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	w = -1
e:
	m.G0 = b + 112
	return w
a:
	return 0
aa:
	cp = 0
	Fn8924(m, cp, 2, 8646020, cp)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	w = -1
	goto e
q:
	w = 0
	goto e
i:
	Fn5440(m, b+80, E|aU+I+aT+F, 9027697, 3)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5480(m, b+80, dy, dz, l1, l4)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn5478(m, b+80, dB, l1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if aS&1 != 0 {
		goto ab
	}
	if E == 0 {
		goto f
	}
	dL = Fn27955(m, H)
	a = m.M
	Fn5441(m, b+80, H, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
f:
	if I != 0 {
		goto ac
	}
ad:
	if aR&1 != 0 {
		goto ae
	}
	if F == 0 {
		goto k
	}
	Fn5441(m, b+80, 9078180, 7)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
k:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dU
	goto q
F:
	aX = 0
	aR = aX
	E = aX
	F = c
	aS = c
	aT = c
	aU = aW
	y = c
	G = c
	H = c
	I = c
	goto i
r:
	if aN != 0 {
		goto h
	}
	if D&1 != 0 {
		goto h
	}
	if aO <= 0 {
		goto h
	}
	if aP != 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	du = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du
	dv = Fn5471(m, l1, l4, l2, 9013264, 8426519, b+16)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dv
	goto q
l:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = aF
	aN = aG
	aO = dr
	aP = aH
	aQ = aI
	cg = aJ
	ch = aK
	ci = aL
	cj = aM
	goto r
s:
	x = 0
	cc = base.B2i32(f != x)
	cd = base.B2i32(h != x)
	ce = base.B2i32(e != x)
	cf = base.B2i32(g != x)
	if g == x {
		aF = cc
		aG = cf
		aH = cd
		aI = ce
		aJ = e
		aK = f
		aL = g
		aM = i
		goto l
	}
	if e != 0 {
		goto aa
	}
	aF = cc
	aG = cf
	aH = cd
	aI = ce
	aJ = e
	aK = f
	aL = g
	aM = i
	goto l
G:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aZ == 0 {
		goto af
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)+16))
	a0 = aZ
	a1 = c
	s = cu
	n = 0
	o = c
	p = c
	q = c
	r = c
ag:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if cv&4 != 0 {
		goto ah
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	l = cw
	a2 = s + 24
ai:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch cx {
	case 0:
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	default:
		d = s
	case 10:
		goto aj
	}
ak:
	if l == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a3 != 2 {
		T = a3
		goto t
	}
	A = l + 16
	a4 = 9013672
	if A == a4 {
		goto al
	}
	K = A
	L = a4
	a5 = 2
am:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[20]))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[20]))))
	if a6 == a7 {
		goto an
	}
	O = a6 - a7
u:
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a9 != 2 {
		T = a9
		goto t
	}
	ba = 9012700
	if A == ba {
		goto ao
	}
	P = A
	Q = ba
	bb = 2
ap:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[20]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[20]))))
	if bc == bd {
		goto aq
	}
	S = bc - bd
v:
	if S == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = cD
t:
	if T != 4 {
		goto g
	}
	u = l + 16
	bf = 9029272
	if u == bf {
		goto ar
	}
	U = u
	V = bf
	bg = 4
as:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[20]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[20]))))
	if bh == bi {
		goto at
	}
	X = bh - bi
w:
	if X == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 4 {
		goto g
	}
	bk = 9029267
	if u == bk {
		goto au
	}
	Y = u
	Z = bk
	bl = 4
av:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[20]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[20]))))
	if bm == bn {
		goto aw
	}
	ab = bm - bn
x:
	if ab != 0 {
		goto ax
	}
m:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch cJ - 4 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
	}
n:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b1 == 10 {
		goto aB
	}
	b3 = d
	b4 = b1
aC:
	switch b4&255 - 2 {
	case 0, 1, 16:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8, 9, 13, 15:
		goto aK
	case 10:
		goto aL
	case 11:
		goto aM
	case 12:
		goto aN
	case 14:
		goto aO
	case 17:
		goto aP
	default:
		b5 = 8710061
	}
aQ:
	j = b5
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn8924(m, 0, 2, 9248333, b+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	w = -1
	goto e
af:
	aF = 0
	aG = z
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
	goto l
aR:
	if f == 0 {
		goto s
	}
	if h == 0 {
		goto s
	}
	b0 = 0
	Fn8924(m, b0, 2, 8646064, b0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	w = -1
	goto e
ah:
	l = a1
	a2 = s + 16
	goto ai
d:
	bZ = a0 - 1
	if bZ != 0 {
		a0 = bZ
		a1 = l
		s = a2
		n = h
		o = e
		p = f
		q = g
		r = i
		goto ag
	}
	goto aR
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	d = cy + 8
	goto ak
g:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cV != 6 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bv == 7 {
		goto aS
	}
	an = bv
	ao = ai
aT:
	if an == 3 {
		goto aU
	}
	bK = ao
	bL = an
aV:
	if bL != 2 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	bM = bK + 16
	bN = 9012780
	if bM == bN {
		goto aW
	}
	at = bM
	au = bN
	bO = 2
aX:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[20]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[20]))))
	if bP == bQ {
		goto aY
	}
	aw = bP - bQ
y:
	if aw != 0 {
		goto aZ
	}
a0:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	h = n
	e = o
	f = p
	g = c7 + 16
	i = r
	goto d
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cS != 4 {
		goto g
	}
	bq = 9062547
	if u == bq {
		goto a1
	}
	ae = u
	af = bq
	br = 4
a2:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[20]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[20]))))
	if bs == bt {
		goto a3
	}
	ah = bs - bt
z:
	if ah != 0 {
		goto g
	}
	h = n
	e = d
	f = p
	g = q
	i = r
	goto d
al:
	O = 0
	goto u
a4:
	O = 0
	goto u
an:
	N = 1
	a8 = a5 - N
	if a8 != 0 {
		K = K + N
		L = L + N
		a5 = a8
		goto am
	}
	goto a4
ao:
	S = 0
	goto v
a5:
	S = 0
	goto v
aq:
	R = 1
	be = bb - R
	if be != 0 {
		P = P + R
		Q = Q + R
		bb = be
		goto ap
	}
	goto a5
ar:
	X = 0
	goto w
a6:
	X = 0
	goto w
at:
	W = 1
	bj = bg - W
	if bj != 0 {
		U = U + W
		V = V + W
		bg = bj
		goto as
	}
	goto a6
au:
	ab = 0
	goto x
a7:
	ab = 0
	goto x
aw:
	aa = 1
	bo = bl - aa
	if bo != 0 {
		Y = Y + aa
		Z = Z + aa
		bl = bo
		goto av
	}
	goto a7
A:
	if bp <= 0 {
		goto n
	}
	h = n
	e = o
	f = l + 16
	g = q
	i = r
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	bp = B
	goto A
ay:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	B = cR
	goto o
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(ac)+16)))
	if 57 < cM {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = 0
	cO = Fn11629(m, ac+16, cN, b+76, b+104, ad, ad, ad)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	switch cO - 4 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		goto n
	}
az:
	cK = Fn11633(m, d, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	B = cK
	goto o
a9:
	dW = *(*float64)(unsafe.Add(a, uint32(b)+104))
	B = base.I32_trunc_sat_f64_s(dW)
	goto o
a8:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bp = cQ
	goto A
a1:
	ah = 0
	goto z
ba:
	ah = 0
	goto z
a3:
	ag = 1
	bu = br - ag
	if bu != 0 {
		ae = ae + ag
		af = af + ag
		br = bu
		goto a2
	}
	goto ba
aS:
	bw = ai + 16
	bx = 9078180
	if bw == bx {
		goto bb
	}
	aj = bw
	ak = bx
	by = 7
bc:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[20]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[20]))))
	if bz == bA {
		goto bd
	}
	am = bz - bA
B:
	if am == 0 {
		goto be
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	an = cY
	ao = bC
	goto aT
bb:
	am = 0
	goto B
bf:
	am = 0
	goto B
bd:
	al = 1
	bB = by - al
	if bB != 0 {
		aj = aj + al
		ak = ak + al
		by = bB
		goto bc
	}
	goto bf
be:
	h = 1
	e = o
	f = p
	g = q
	i = r
	goto d
aU:
	bD = ao + 16
	bE = 9028331
	if bD == bE {
		goto bg
	}
	ap = bD
	aq = bE
	bF = 3
bh:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[20]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[20]))))
	if bG == bH {
		goto bi
	}
	as = bG - bH
C:
	if as == 0 {
		goto bj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = bJ
	bL = c1
	goto aV
bg:
	as = 0
	goto C
bk:
	as = 0
	goto C
bi:
	ar = 1
	bI = bF - ar
	if bI != 0 {
		ap = ap + ar
		aq = aq + ar
		bF = bI
		goto bh
	}
	goto bk
bj:
	h = n
	e = o
	f = p
	g = q
	i = 1
	goto d
aW:
	aw = 0
	goto y
bl:
	aw = 0
	goto y
aY:
	av = 1
	bR = bO - av
	if bR != 0 {
		at = at + av
		au = au + av
		bO = bR
		goto aX
	}
	goto bl
aZ:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if c4 != 2 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	bT = bS + 16
	bU = 9012560
	if bT == bU {
		goto bm
	}
	ax = bT
	ay = bU
	bV = 2
bn:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[20]))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[20]))))
	if bW == bX {
		goto bo
	}
	aA = bW - bX
D:
	if aA != 0 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	goto a0
bm:
	aA = 0
	goto D
bp:
	aA = 0
	goto D
bo:
	az = 1
	bY = bV - az
	if bY != 0 {
		ax = ax + az
		ay = ay + az
		bV = bY
		goto bn
	}
	goto bp
aD:
	b5 = 8704188
	goto aQ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	j = 8493834
	goto c
aO:
	j = 8894789
	goto c
aN:
	j = 8890053
	goto c
aH:
	j = 8414624
	goto c
aM:
	j = 8837936
	goto c
aL:
	j = 8838188
	goto c
aJ:
	j = 8868385
	goto c
aG:
	j = 8757634
	goto c
aF:
	j = 8493975
	goto c
aE:
	j = 8459706
	goto c
aI:
	da = *(*int32)(unsafe.Add(a, uint32(b3)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	j = dc + 16
	goto c
aB:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+16)))
	b3 = b2 + 8
	b4 = c9
	goto aC
E:
	b6 = 0
	if b6 < aD {
		D = z
		aN = b6
		aO = aD
		aP = c
		aQ = c
		cg = c
		ch = c
		ci = c
		cj = c
		goto r
	}
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aD = C
	goto E
H:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	C = dl
	goto p
J:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	dg = int32(*(*int8)(unsafe.Add(a, uint32(aB)+16)))
	if 57 < dg {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = 0
	di = Fn11629(m, aB+16, dh, b+76, b+104, aC, aC, aC)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	switch di - 4 {
	case 0:
		goto bq
	case 1:
		goto br
	default:
		goto j
	}
I:
	de = Fn11633(m, t, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	C = de
	goto p
br:
	dX = *(*float64)(unsafe.Add(a, uint32(b)+104))
	C = base.I32_trunc_sat_f64_s(dX)
	goto p
bq:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = dk
	goto E
M:
	cb = 8704188
	goto Z
T:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	k = 8493834
	goto b
X:
	k = 8894789
	goto b
W:
	k = 8890053
	goto b
Q:
	k = 8414624
	goto b
V:
	k = 8837936
	goto b
U:
	k = 8838188
	goto b
S:
	k = 8868385
	goto b
P:
	k = 8757634
	goto b
O:
	k = 8493975
	goto b
N:
	k = 8459706
	goto b
R:
	dn = *(*int32)(unsafe.Add(a, uint32(b9)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	k = dp + 16
	goto b
K:
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+16)))
	b9 = b8 + 8
	ca = dm
	goto L
h:
	if D&1 != 0 {
		goto bs
	}
	ck = 0
bt:
	if aQ&1 != 0 {
		goto bu
	}
	cl = 2
bv:
	aR = D
	E = aN
	F = aP
	aS = aQ
	aT = ck
	aU = cl
	y = cg
	G = ch
	H = ci
	I = cj
	goto i
bs:
	ck = 2
	goto bt
bu:
	cl = 4
	goto bv
ab:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if dD == 6 {
		goto bw
	}
	cm = Fn11646(m, y)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	v = cm
	cn = cm
bx:
	Fn5441(m, b+80, 9062547, 4)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn5479(m, b+80, cn)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dI&64 != 0 {
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	co = dJ - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto f
	}
	Fn9438(m, v)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto f
bw:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	v = 0
	cn = dE
	goto bx
ac:
	Fn5441(m, b+80, 9028331, 3)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto ad
ae:
	dO = Fn27955(m, G)
	a = m.M
	Fn5441(m, b+80, G, dO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5476(m, b+80, dQ)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aL, c7, b, c8, d, c9, da, aM, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, n, e, U, y, dq, aN, r, aO, i int32
	var dr, aP, aQ, z, aR, V, W, ds, dt, aS, A, aT, du, X, aU, aV int32
	var aW, aX, Y, dv, aY, dw, aZ, B, a0, Z, aa, dx, dy, a1, C, a2 int32
	var dz, ab, a3, a4, a5, a6, ac, dA, a7, dB, a8, a9, ad, ba, ae, af int32
	var dC, bb, D, bc, bd, ag, dD, dE, ah, be, bf, ai, dF, bg, dG, j int32
	var dH, dI, g, bh, bi, aj, dJ, bj, dK, dL, bk, dM, bl, dN, dO, dP int32
	var bm, dQ, dR, bn, bo, ak, dS, bp, dT, dU, bq, br, E, dV, dW, bs int32
	var o, f, al, F, dX, bt, s, bu, k, dY, bv, bw, G, bx, am, an int32
	var dZ, d0, by, H, bz, d1, ao, bA, bB, bC, bD, ap, d2, bE, d3, bF int32
	var I, bG, aq, ar, d4, d5, bH, J, bI, d6, as, bJ, bK, bL, bM, at int32
	var d7, bN, d8, bO, bP, au, bQ, av, aw, d9, bR, K, bS, bT, ax, ea int32
	var eb, ay, bU, bV, az, ec, bW, ed, l, bX, ee, ef, bY, eg, bZ, eh int32
	var ei, ej, b0, ek, el, b1, b2, L, em, en, b3, eo, ep, aA, b4, eq int32
	var er, b5, t, N, es, et, b6, eu, ev, O, b7, b8, ew, ex, b9, ey int32
	var ca, ez, eA, cb, cc, cd, eB, eC, eD, ce, cf, aB, eE, h, u, eF int32
	var eG, eH, cg, eI, ch, eJ, ci, cj, P, eK, eL, ck, aC, p, aD, cl int32
	var eM, eN, eO, cm, eP, cn, eQ, co, cp, Q, eR, eS, cq, aE, q, eT int32
	var eU, cr, eV, eW, cs, eX, ct, eY, eZ, e0, e1, e2, R, v, aF, cu int32
	var cv, cw, e3, cx, cy, cz, cA, cB, aG, cC, cD, cE, cF, e4, cG, aH int32
	var cH, e5, cI, e6, e7, S, w, aI, cJ, cK, cL, e8, cM, cN, cO, cP int32
	var cQ, aJ, cR, cS, cT, cU, e9, cV, aK, cW, fa, cX, fb, fc, T, fd int32
	var fe, ff, cY, fg, fh, cZ, x, fi, c0, fj, fk, fl, fm, c1, fn, c2 int32
	var fo, c3, fp, fq, fr, fs, c4, ft, fu, c5, fv, c6, fw, fx, c int32
	aL = 0
	c7 = m.G0
	b = c7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	d = -1
	c9 = Fn9560(m, c8, 8993373, b+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == -1 {
		c = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM != 0 {
		goto D
	}
E:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	df = Fn5471(m, l1, l5, l3, l2, 8725775, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = df
F:
	c = 0
b:
	m.G0 = b + 80
	return c
a:
	return 0
m:
	c4 = 0
	Fn8924(m, c4, 2, 8598076, c4)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if fu == 0 {
		c = d
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fv = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = fv - 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 != 0 {
		c = d
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	c = d
	goto b
G:
	dh = Fn11253(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	dj = Fn5473(m, l1, b+52, b+36)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9593(m, b+56, dl, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dj != 0 {
		goto H
	}
I:
	if l5 != 0 {
		goto J
	}
K:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(dI)))
	bh = Fn11250(m, g, 8413033, 2)
	a = m.M
	if bh == 0 {
		goto L
	}
	aj = bh
M:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dJ != 6 {
		goto n
	}
	if l5 != 0 {
		goto N
	}
	Fn9593(m, b+56, 9011858, 2)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn9593(m, b+56, bm+16, dQ)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
n:
	bn = Fn11250(m, g, 8446350, 4)
	a = m.M
	if bn == 0 {
		goto O
	}
	ak = bn
P:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if dS != 6 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	dT = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn9593(m, b+56, bp+16, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
o:
	bq = Fn11250(m, g, 8805701, 5)
	a = m.M
	if bq == 0 {
		goto Q
	}
	E = bq
R:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if dV != 6 {
		goto h
	}
	if l5 == 0 {
		goto p
	}
	dW = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	o = bs + 16
	f = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	al = 0
	if f <= al {
		s = al
		goto q
	}
	F = al
S:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o+F))))
	if dX == 123 {
		s = F
		goto q
	}
	bt = F + 1
	if f != bt {
		F = bt
		goto S
	}
T:
	if f <= 0 {
		goto U
	}
	bw = 0
	if f != 1 {
		goto V
	}
	bD = o
	ap = bw
W:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = 8
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32((d2^int32(uint32(ap&65280)>>(uint(bE)%32)))<<1)+uint32(_consts[21]))))
	l = d3 ^ ap<<(uint(bE)%32)
c:
	if dW == l&16383 {
		goto p
	}
	bX = 0
	Fn8924(m, bX, 2, 9286875, bX)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ef == 0 {
		c = d
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = eg - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		c = d
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, eh)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	c = d
	goto b
D:
	db = *(*int32)(unsafe.Add(a, uint32(aM)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	if dc != 0 {
		goto G
	}
	goto E
H:
	do = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9438(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto I
J:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = 0
	if e <= U {
		r = U
		goto r
	}
	y = U
X:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	if dq == 123 {
		r = y
		goto r
	}
	aN = y + 1
	if e != aN {
		y = aN
		goto X
	}
Y:
	if e <= 0 {
		goto Z
	}
	aQ = 0
	if e != 1 {
		goto aa
	}
	aX = n
	Y = aQ
ab:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = 8
	dw = int32(*(*uint16)(unsafe.Add(a, uint32((dv^int32(uint32(Y&65280)>>(uint(aY)%32)))<<1)+uint32(_consts[21]))))
	j = dw ^ Y<<(uint(aY)%32)
d:
	dH = j & 16383
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(dH)
	goto K
ac:
	if i <= 0 {
		goto ad
	}
	a8 = n + r
	a9 = 0
	if i != 1 {
		goto ae
	}
	bf = a8
	ai = a9
af:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1)))
	bg = 8
	dG = int32(*(*uint16)(unsafe.Add(a, uint32((dF^int32(uint32(ai&65280)>>(uint(bg)%32)))<<1)+uint32(_consts[21]))))
	j = dG ^ ai<<(uint(bg)%32)
	goto d
f:
	if e <= 0 {
		goto ag
	}
	aZ = 0
	if e != 1 {
		goto ah
	}
	a6 = n
	ac = aZ
ai:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = 8
	dB = int32(*(*uint16)(unsafe.Add(a, uint32((dA^int32(uint32(ac&65280)>>(uint(a7)%32)))<<1)+uint32(_consts[21]))))
	j = dB ^ ac<<(uint(a7)%32)
	goto d
aj:
	if r^-1+e == i {
		goto f
	}
	if i != 0 {
		goto ac
	}
	goto f
r:
	if e == r {
		goto Y
	}
	aO = r + 1
	if e <= aO {
		goto f
	}
	i = 0
ak:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(i+(n+aO)))))
	if dr == 125 {
		goto aj
	}
	aP = i + 1
	if r^-1+e != aP {
		i = aP
		goto ak
	}
	goto f
Z:
	j = 0
	goto d
aa:
	z = n
	aR = e & 2147483646
	V = aQ
al:
	W = 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(z+W))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aS = 65280
	A = 8
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((dt^int32(uint32(V&aS)>>(uint(A)%32)))<<(uint(W)%32))+uint32(_consts[21]))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32((ds^int32(uint32((aT^V<<(uint(A)%32))&aS)>>(uint(A)%32)))<<(uint(W)%32))+uint32(_consts[21]))))
	X = du ^ aT<<(uint(A)%32)
	aU = 2
	aV = z + aU
	aW = aR - aU
	if aW != 0 {
		z = aV
		aR = aW
		V = X
		goto al
	}
	if e&1 == 0 {
		j = X
		goto d
	}
	aX = aV
	Y = X
	goto ab
ag:
	j = 0
	goto d
ah:
	B = n
	a0 = e & 2147483646
	Z = aZ
am:
	aa = 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(B+aa))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = 65280
	C = 8
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32((dy^int32(uint32(Z&a1)>>(uint(C)%32)))<<(uint(aa)%32))+uint32(_consts[21]))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32((dx^int32(uint32((a2^Z<<(uint(C)%32))&a1)>>(uint(C)%32)))<<(uint(aa)%32))+uint32(_consts[21]))))
	ab = dz ^ a2<<(uint(C)%32)
	a3 = 2
	a4 = B + a3
	a5 = a0 - a3
	if a5 != 0 {
		B = a4
		a0 = a5
		Z = ab
		goto am
	}
	if e&1 == 0 {
		j = ab
		goto d
	}
	a6 = a4
	ac = ab
	goto ai
ad:
	j = 0
	goto d
ae:
	ad = a8
	ba = i & 2147483646
	ae = a9
an:
	af = 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+af))))
	bb = 65280
	D = 8
	bc = int32(*(*uint16)(unsafe.Add(a, uint32((dC^int32(uint32(ae&bb)>>(uint(D)%32)))<<(uint(af)%32))+uint32(_consts[21]))))
	bd = 2
	ag = ad + bd
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((bc^ae<<(uint(D)%32))&bb)>>(uint(D)%32))^dD)<<(uint(af)%32))+uint32(_consts[21]))))
	ah = dE ^ bc<<(uint(D)%32)
	be = ba - bd
	if be != 0 {
		ad = ag
		ba = be
		ae = ah
		goto an
	}
	if i&1 == 0 {
		j = ah
		goto d
	}
	bf = ag
	ai = ah
	goto af
L:
	bi = Fn11250(m, g, 9011858, 2)
	a = m.M
	if bi == 0 {
		goto n
	}
	aj = bi
	goto M
N:
	bj = 0
	Fn8924(m, bj, 2, 8598029, bj)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if dL == 0 {
		c = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dM - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		c = d
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, dN)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	c = d
	goto b
O:
	bo = Fn11250(m, g, 9020198, 4)
	a = m.M
	if bo == 0 {
		goto o
	}
	ak = bo
	goto P
h:
	b1 = Fn11250(m, g, 8486121, 3)
	a = m.M
	if b1 == 0 {
		goto ao
	}
	L = b1
ap:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	switch em - 6 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
i:
	cb = Fn11250(m, g, 9003234, 5)
	a = m.M
	if cb == 0 {
		goto as
	}
	cd = cb
at:
	eB = Fn11659(m, cd)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		goto s
	}
	Fn9593(m, b+56, 9135641, 5)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
s:
	ce = Fn11250(m, g, 8475830, 5)
	a = m.M
	if ce == 0 {
		goto au
	}
	aB = ce
av:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if eE != 7 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	u = 0
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if eF&4 != 0 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+(eJ|u)<<2)))
	if ci == -1 {
		aC = u
		goto j
	}
	cj = ci
ax:
	P = cj + ch
	eK = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if eK != u {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if eL != 0 {
		goto t
	}
	p = P
u:
	if p == 0 {
		goto e
	}
	aD = 1
	cl = 0
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if eM&4 != 0 {
		goto ay
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(cn+(eQ|aD)<<2)))
	if co == -1 {
		aE = cl
		goto k
	}
	cp = co
az:
	Q = cp + cn
	eR = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if eR != aD {
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if eS != 0 {
		goto v
	}
	q = Q
w:
	if q == 0 {
		goto e
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch eT - 4 {
	case 0, 2:
		goto aA
	default:
	}
aB:
	cr = 0
	Fn8924(m, cr, 2, 8536032, cr)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if eW == 0 {
		c = d
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = eX - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		c = d
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	c = d
	goto b
Q:
	br = Fn11250(m, g, 9106713, 5)
	a = m.M
	if br == 0 {
		goto h
	}
	E = br
	goto R
p:
	Fn9593(m, b+56, 9106713, 5)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	ek = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	Fn9593(m, b+56, b0+16, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = -559038242
	goto h
aC:
	if k <= 0 {
		goto aD
	}
	bO = o + s
	bP = 0
	if k != 1 {
		goto aE
	}
	bV = bO
	az = bP
aF:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+1)))
	bW = 8
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((ec^int32(uint32(az&65280)>>(uint(bW)%32)))<<1)+uint32(_consts[21]))))
	l = ed ^ az<<(uint(bW)%32)
	goto c
g:
	if f <= 0 {
		goto aG
	}
	bF = 0
	if f != 1 {
		goto aH
	}
	bM = o
	at = bF
aI:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bN = 8
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32((d7^int32(uint32(at&65280)>>(uint(bN)%32)))<<1)+uint32(_consts[21]))))
	l = d8 ^ at<<(uint(bN)%32)
	goto c
aJ:
	if s^-1+f == k {
		goto g
	}
	if k != 0 {
		goto aC
	}
	goto g
q:
	if f == s {
		goto T
	}
	bu = s + 1
	if f <= bu {
		goto g
	}
	k = 0
aK:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(k+(o+bu)))))
	if dY == 125 {
		goto aJ
	}
	bv = k + 1
	if s^-1+f != bv {
		k = bv
		goto aK
	}
	goto g
U:
	l = 0
	goto c
V:
	G = o
	bx = f & 2147483646
	am = bw
aL:
	an = 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+an))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	by = 65280
	H = 8
	bz = int32(*(*uint16)(unsafe.Add(a, uint32((d0^int32(uint32(am&by)>>(uint(H)%32)))<<(uint(an)%32))+uint32(_consts[21]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32((dZ^int32(uint32((bz^am<<(uint(H)%32))&by)>>(uint(H)%32)))<<(uint(an)%32))+uint32(_consts[21]))))
	ao = d1 ^ bz<<(uint(H)%32)
	bA = 2
	bB = G + bA
	bC = bx - bA
	if bC != 0 {
		G = bB
		bx = bC
		am = ao
		goto aL
	}
	if f&1 == 0 {
		l = ao
		goto c
	}
	bD = bB
	ap = ao
	goto W
aG:
	l = 0
	goto c
aH:
	I = o
	bG = f & 2147483646
	aq = bF
aM:
	ar = 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(I+ar))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bH = 65280
	J = 8
	bI = int32(*(*uint16)(unsafe.Add(a, uint32((d5^int32(uint32(aq&bH)>>(uint(J)%32)))<<(uint(ar)%32))+uint32(_consts[21]))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32((d4^int32(uint32((bI^aq<<(uint(J)%32))&bH)>>(uint(J)%32)))<<(uint(ar)%32))+uint32(_consts[21]))))
	as = d6 ^ bI<<(uint(J)%32)
	bJ = 2
	bK = I + bJ
	bL = bG - bJ
	if bL != 0 {
		I = bK
		bG = bL
		aq = as
		goto aM
	}
	if f&1 == 0 {
		l = as
		goto c
	}
	bM = bK
	at = as
	goto aI
aD:
	l = 0
	goto c
aE:
	au = bO
	bQ = k & 2147483646
	av = bP
aN:
	aw = 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+aw))))
	bR = 65280
	K = 8
	bS = int32(*(*uint16)(unsafe.Add(a, uint32((d9^int32(uint32(av&bR)>>(uint(K)%32)))<<(uint(aw)%32))+uint32(_consts[21]))))
	bT = 2
	ax = au + bT
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((bS^av<<(uint(K)%32))&bR)>>(uint(K)%32))^ea)<<(uint(aw)%32))+uint32(_consts[21]))))
	ay = eb ^ bS<<(uint(K)%32)
	bU = bQ - bT
	if bU != 0 {
		au = ax
		bQ = bU
		av = ay
		goto aN
	}
	if k&1 == 0 {
		l = ay
		goto c
	}
	bV = ax
	az = ay
	goto aF
ao:
	b2 = Fn11250(m, g, 9028331, 3)
	a = m.M
	if b2 == 0 {
		goto i
	}
	L = b2
	goto ap
aO:
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if b4 != 0 {
		goto aP
	}
aQ:
	b8 = 0
	Fn8924(m, b8, 2, 8891796, b8)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ex == 0 {
		c = d
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = ey - 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	if ca != 0 {
		c = d
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	c = d
	goto b
aq:
	if l5 != 0 {
		goto m
	}
	Fn9593(m, b+56, 9028331, 3)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	eo = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	Fn9593(m, b+56, b3+16, eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto i
ar:
	if l5 == 0 {
		goto aO
	}
	goto m
aP:
	eq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	b5 = b4
	t = er
	N = 0
aR:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if es != 6 {
		O = N
		goto x
	}
	if t == 0 {
		O = N
		goto x
	}
	Fn9593(m, b+56, 9028331, 3)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	eu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Fn9593(m, b+56, b6+16, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	O = N + 1
x:
	b7 = b5 - 1
	if b7 != 0 {
		b5 = b7
		t = eq<<1&8 ^ 24 + t
		N = O
		goto aR
	}
	if O != 0 {
		goto i
	}
	goto aQ
as:
	cc = Fn11250(m, g, 9135641, 5)
	a = m.M
	if cc == 0 {
		goto s
	}
	cd = cc
	goto at
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fd = *(*int32)(unsafe.Add(a, uint32(T)+24))
	fe = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+40, fd, l2, fe)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cY != 0 {
		goto aS
	}
aT:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if fn == 0 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fo = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = fo - 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	if c3 != 0 {
		goto y
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, fp)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
y:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fs
	goto F
au:
	cf = Fn11250(m, g, 9026684, 5)
	a = m.M
	if cf == 0 {
		goto e
	}
	aB = cf
	goto av
j:
	p = aC
	goto u
aw:
	eG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(u) < uint32(eG) {
		goto aU
	}
aV:
	p = 0
	goto u
aU:
	eH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cg = eH + 0
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if eI != 0 {
		aC = cg
		goto j
	}
	goto aV
aW:
	aC = u
	goto j
t:
	ck = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ck != -1 {
		cj = ck
		goto ax
	}
	goto aW
k:
	q = aE
	goto w
ay:
	eN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aD) < uint32(eN) {
		goto aX
	}
aY:
	q = 0
	goto w
aX:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cm = eO + 16
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+8)))
	if eP != 0 {
		aE = cm
		goto k
	}
	goto aY
aZ:
	aE = cl
	goto k
v:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if cq != -1 {
		cp = cq
		goto az
	}
	goto aZ
a0:
	Fn9593(m, b+56, 9026684, 5)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if e1 == 6 {
		goto a1
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p)))
	cI = e5
a2:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if e6 == 6 {
		goto a3
	}
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	cX = fa
a4:
	Fn9586(m, b+56, cI)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn9586(m, b+56, cX)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto e
aA:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch eU - 4 {
	case 0, 2:
		goto a0
	default:
		goto aB
	}
a1:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)))
	R = e2 + 16
z:
	v = R + 1
	aF = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	cu = aF & 255
	if cu == 32 {
		R = v
		goto z
	}
	if 4294967290 < uint32(aF-14) {
		R = v
		goto z
	}
	cv = 1
	switch cu - 43 {
	case 0:
		cw = cv
		goto A
	default:
	case 2:
		goto a5
	}
	cx = v - 1
	cy = aF
	cz = cv
a6:
	cA = 0
	cB = cy - 48
	if uint32(cB) <= 9 {
		goto a7
	}
	aH = cA
a8:
	if cz != 0 {
		goto a9
	}
	cH = aH
ba:
	cI = cH
	goto a2
A:
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	cx = v
	cy = e3
	cz = cw
	goto a6
a5:
	cw = 0
	goto A
a7:
	aG = cx + 1
	cC = cB
	cD = cA
bb:
	cE = 10
	cF = cD*cE - cC
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	cG = e4 - 48
	if uint32(cG) < uint32(cE) {
		aG = aG + 1
		cC = cG
		cD = cF
		goto bb
	}
	aH = cF
	goto a8
a9:
	cH = 0 - aH
	goto ba
a3:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)))
	S = e7 + 16
B:
	w = S + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	cJ = aI & 255
	if cJ == 32 {
		S = w
		goto B
	}
	if 4294967290 < uint32(aI-14) {
		S = w
		goto B
	}
	cK = 1
	switch cJ - 43 {
	case 0:
		cL = cK
		goto C
	default:
	case 2:
		goto bc
	}
	cM = w - 1
	cN = aI
	cO = cK
bd:
	cP = 0
	cQ = cN - 48
	if uint32(cQ) <= 9 {
		goto be
	}
	aK = cP
bf:
	if cO != 0 {
		goto bg
	}
	cW = aK
bh:
	cX = cW
	goto a4
C:
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	cM = w
	cN = e8
	cO = cL
	goto bd
bc:
	cL = 0
	goto C
be:
	aJ = cM + 1
	cR = cQ
	cS = cP
bi:
	cT = 10
	cU = cS*cT - cR
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	cV = e9 - 48
	if uint32(cV) < uint32(cT) {
		aJ = aJ + 1
		cR = cV
		cS = cU
		goto bi
	}
	aK = cU
	goto bf
bg:
	cW = 0 - aK
	goto bh
aS:
	fg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cZ = cY
	x = fh
bj:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	switch fi {
	case 0:
		goto l
	default:
	case 6:
		goto bk
	}
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn5476(m, b+40, fl)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
l:
	c1 = cZ - 1
	if c1 != 0 {
		cZ = c1
		x = fg<<1&8 ^ 24 + x
		goto bj
	}
	goto aT
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	fj = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	Fn5441(m, b+40, c0+16, fj)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, bR, d, aN, bS, aO, bT, aP, aQ, bU, o, aR, bV, bW, aS, D int32
	var bX, bY, aT, c, p, l, b, aU, aV, T, bZ, U, V, E, aW, aX int32
	var aY, W, b0, b1, b2, b3, X, b4, aZ, a0, Y, a1, a2, Z, a3, b5 int32
	var b6, a4, b7, b8, q, b9, a5, ca, a6, cb, a7, a8, r, f, aa, cc int32
	var a9, ba, ab, n, ac, cd, ad, ae, af, bb, ce, bc, s, ag, ah, ai int32
	var bd, cf, be, t, F, aj, ak, al, cg, bf, am, G, an, ao, bg, ch int32
	var bh, u, ci, cj, ap, aq, bi, ck, bj, cl, cm, cn, bk, bl, bm, ar int32
	var co, cp, cq, cr, bn, cs, g, bo, bp, bq, v, as, at, ct, h, e int32
	var cu, H, cv, au, cw, br, cx, bs, cy, cz, cA, cB, cC, i, bt, I int32
	var w, bu, bv, J, K, cD, cE, bw, av, x, cF, L, cG, aw, cH, bx int32
	var ax, N, ay, az, by, cI, bz, y, aA, aB, aC, bA, cJ, bB, z, bC int32
	var cK, cL, cM, bD, aD, O, bE, cN, cO, cP, cQ, cR, cS, cT, cU, bF int32
	var bG, cV, cW, cX, cY, bH, bI, j, A, cZ, aE, c0, aF, aG, aH, bJ int32
	var c1, bK, B, P, c2, aI, c3, bL, aJ, Q, aK, aL, bM, c4, bN, C int32
	var c5, bO, c6, c7, c8, R, bP, c9, aM, da, bQ, db, k int32
	S = 0
	bR = m.G0
	d = bR - 32
	m.G0 = d
	if l1 == S {
		goto F
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aP == 10 {
		goto G
	}
	o = l1
	aR = aP
H:
	switch aR&255 - 4 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	}
	D = Fn11641(m, o)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if D == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	bY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bY&64 != 0 {
		goto L
	}
	aT = 262
M:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aT
	c = d + 16
	p = l2
	l = D
n:
	b = l0 - 72
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU != 0 {
		goto N
	}
O:
	T = 0
	Fn11869(m, T, 8893834, T)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	U = T
P:
	V = l0 - 56
	E = l0 - 44
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	switch aW {
	case 0:
		q = U
		goto s
	default:
	case 2:
		aZ = p
		a0 = 0
		Y = U
		a1 = 1
		goto t
	case 3:
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a2 != 0 {
		goto R
	}
S:
	a3 = 0
	Fn11869(m, a3, 8893834, a3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
a:
	if c != d+16 {
		k = l4
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if c9 == 0 {
		k = l4
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	bQ = da - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bQ
	if bQ != 0 {
		k = l4
		goto c
	}
	Fn9438(m, aM)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	k = l4
c:
	m.G0 = d + 32
	return k
F:
	aN = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if bS != 3 {
		c = aN
		p = aN
		l = S
		goto n
	}
	aO = 0
	Fn11869(m, aO, 8785741, aO)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		k = 25636024
		goto c
	}
b:
	return 0
I:
	bW = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if bW == 3 {
		goto U
	}
	aS = 0
V:
	c = o
	p = aS
	l = S
	goto n
J:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	c = o
	p = l2
	l = bV
	goto n
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	o = aQ + 8
	aR = bU
	goto H
U:
	aS = l2
	goto V
K:
	k = 25636024
	goto c
L:
	aT = 6
	goto M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 0 {
		U = aV
		goto P
	}
	goto O
u:
	if a8 == 1 {
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if cl == 0 {
		goto X
	}
Y:
	if c != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if bk == 2 {
		goto ab
	}
	g = f
	bo = bk
ac:
	if bo == 0 {
		goto ad
	}
	if c == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	as = d + 12
	at = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ct != 0 {
		goto af
	}
	if v != 0 {
		J = 0
		goto o
	}
	if as != 0 {
		bu = g
		bv = at
		goto v
	}
	J = g
o:
	K = J
w:
	if K != 0 {
		bF = K
		goto ag
	}
	if 2 <= uint32(l3-1) {
		goto a
	}
	if c == 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = 1
	aD = cE
	O = cD
ah:
	bE = 0
	if base.B2i32(bE <= O)&base.B2i32(O <= aD) == bE {
		goto ai
	}
aj:
	if bD == 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP < 0 {
		goto a
	}
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cT = Fn12433(m, cQ, cR, cS, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	bF = cT
ag:
	bG = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	Fn6406(m, b, bF, l4, bG, bG, cV, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto a
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if c != 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a5 == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if ca != 9 {
		goto p
	}
	a6 = 0
	Fn11869(m, a6, 8785741, a6)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	k = 25636024
	goto c
s:
	if q != 0 {
		goto ak
	}
	goto T
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	if Y != 0 {
		a8 = aZ
		r = a0
		f = Y
		aa = a1
		goto u
	}
	goto a
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX != 0 {
		goto al
	}
am:
	W = 0
	Fn11869(m, W, 8893834, W)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	X = W
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = 1
	a0 = X
	Y = X
	a1 = base.B2i32(b4 == 0)
	goto t
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	b2 = Fn6401(m, b, b1, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	X = b2
	goto an
al:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		goto ao
	}
	goto am
ap:
	if aW == 1 {
		goto aq
	}
	a4 = Z
ar:
	b7 = Fn6401(m, b, a4, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	q = b7
	goto s
R:
	Z = *(*int32)(unsafe.Add(a, uint32(a2)))
	if Z != 0 {
		goto ap
	}
	goto S
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	a4 = b6
	goto ar
p:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = a7
	a8 = p
	r = b9
	f = q
	aa = a7
	goto u
as:
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if cY != 3 {
		goto a
	}
	if r == 0 {
		goto a
	}
	bH = l0 - 48
	bI = l0 - 52
	j = 0
	A = r
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cZ < j {
		goto a
	}
	if aa == 0 {
		goto au
	}
av:
	P = *(*int32)(unsafe.Add(a, uint32(A)+36))
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	aI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if aI == 0 {
		goto aw
	}
	if P == 0 {
		R = j
		goto q
	}
ax:
	if c2 != 0 {
		goto ay
	}
	bL = 8
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(P+bL)))
	if aI != 0 {
		goto aA
	}
	Q = 0
aB:
	if aJ == Q {
		goto aC
	}
	if aJ == 0 {
		goto aD
	}
	if Q == 0 {
		goto aE
	}
	aK = aJ
	aL = Q
aF:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bM != c4 {
		goto aG
	}
	bN = 1
	if bM != 0 {
		aK = aK + bN
		aL = aL + bN
		goto aF
	}
	C = 1
e:
	if C == 0 {
		R = j
		goto q
	}
y:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5 == j {
		goto aH
	}
	R = j + 1
q:
	bP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if bP != 0 {
		j = R
		A = bP
		goto at
	}
	goto a
W:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cc == 4 {
		goto as
	}
	if r == 0 {
		goto a
	}
	a9 = l0 - 48
	ba = l0 - 52
	ab = l + 16
	n = r
aI:
	if aa == 0 {
		goto aJ
	}
aK:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag == ab {
		goto aL
	}
	if ag == 0 {
		goto aM
	}
	if ab == 0 {
		goto aN
	}
	ah = ag
	ai = ab
aO:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bd != cf {
		goto aP
	}
	be = 1
	if bd != 0 {
		ah = ah + be
		ai = ai + be
		goto aO
	}
	t = 1
f:
	if t == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ak == 0 {
		goto aQ
	}
	if F == 0 {
		goto g
	}
aR:
	if aj != 0 {
		goto aS
	}
	bf = 8
aT:
	am = *(*int32)(unsafe.Add(a, uint32(F+bf)))
	if ak != 0 {
		goto aU
	}
	G = 0
aV:
	if am == G {
		goto aW
	}
	if am == 0 {
		goto aX
	}
	if G == 0 {
		goto aY
	}
	an = am
	ao = G
aZ:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bg != ch {
		goto a0
	}
	bh = 1
	if bg != 0 {
		an = an + bh
		ao = ao + bh
		goto aZ
	}
	u = 1
h:
	if u == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	ap = ci
	aq = cj
z:
	bi = 0
	Fn6406(m, b, n, l4, bi, bi, aq, ap)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto a
g:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bj != 0 {
		n = bj
		goto aI
	}
	goto a
aJ:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	ad = cd + 16
	if ac == ad {
		goto a1
	}
	if ac == 0 {
		goto a2
	}
	if ad == 0 {
		goto a3
	}
	ae = ac
	af = ad
a4:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bb != ce {
		goto a5
	}
	bc = 1
	if bb != 0 {
		ae = ae + bc
		af = af + bc
		goto a4
	}
	s = 1
i:
	if s == 0 {
		goto g
	}
	goto aK
a1:
	s = 1
	goto i
a2:
	s = 0
	goto i
a3:
	s = 0
	goto i
a5:
	s = 0
	goto i
aL:
	t = 1
	goto f
aM:
	t = 0
	goto f
aN:
	t = 0
	goto f
aP:
	t = 0
	goto f
aQ:
	al = 0
	if F == al {
		ap = aj
		aq = al
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cg != 0 {
		goto aR
	}
	ap = aj
	aq = al
	goto z
aS:
	bf = 12
	goto aT
aU:
	G = ak + 16
	goto aV
aW:
	u = 1
	goto h
aX:
	u = 0
	goto h
aY:
	u = 0
	goto h
a0:
	u = 0
	goto h
X:
	Fn392(m, b, f, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	goto Y
a6:
	if l3 != 3 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bw == 0 {
		goto a
	}
	av = l + 16
	x = bw
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cF != 1 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if aw == 0 {
		goto a8
	}
	if L == 0 {
		goto r
	}
a9:
	if cG != 0 {
		goto ba
	}
	bx = 8
bb:
	ax = *(*int32)(unsafe.Add(a, uint32(L+bx)))
	if aw != 0 {
		goto bc
	}
	N = 0
bd:
	if ax == N {
		goto be
	}
	if ax == 0 {
		goto bf
	}
	if N == 0 {
		goto bg
	}
	ay = ax
	az = N
bh:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if by != cI {
		goto bi
	}
	bz = 1
	if by != 0 {
		ay = ay + bz
		az = az + bz
		goto bh
	}
	y = 1
j:
	if y == 0 {
		goto r
	}
B:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aA == av {
		goto bj
	}
	if aA == 0 {
		goto bk
	}
	if av == 0 {
		goto bl
	}
	aB = aA
	aC = av
bm:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bA != cJ {
		goto bn
	}
	bB = 1
	if bA != 0 {
		aB = aB + bB
		aC = aC + bB
		goto bm
	}
	z = 1
k:
	if z != 0 {
		goto A
	}
r:
	bC = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bC != 0 {
		x = bC
		goto a7
	}
	goto a
Z:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cn != 4 {
		goto a6
	}
	goto aa
ae:
	if 2 <= uint32(l3-1) {
		goto a
	}
	goto x
ab:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl != 0 {
		goto bo
	}
bp:
	ar = 0
	Fn11869(m, ar, 8893834, ar)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	bn = ar
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	g = bn
	bo = cs
	goto ac
br:
	cp = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	cq = Fn6401(m, b, cp, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	bn = cq
	goto bq
bo:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 0 {
		goto br
	}
	goto bp
ad:
	if c == 0 {
		K = g
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp == 0 {
		K = g
		goto w
	}
	bq = 0
	if 2 <= uint32(l3-1) {
		goto a
	}
	bD = bq
	aD = bq
	O = bp
	goto ah
v:
	*(*int32)(unsafe.Add(a, uint32(as))) = bv
	J = bu
	goto o
l:
	if as == 0 {
		J = w
		goto o
	}
	bu = w
	bv = I
	goto v
bs:
	h = g
	e = at
bt:
	if v < 0 {
		goto C
	}
	if e <= v {
		goto C
	}
	I = e
	w = h
	goto l
af:
	if g != 0 {
		goto bs
	}
	I = at
	w = 0
	goto l
bu:
	I = i
	w = 0
	goto l
C:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cu != 1 {
		i = e
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		goto bv
	}
	if H == 0 {
		i = e
		goto d
	}
bw:
	if cv != 0 {
		goto bx
	}
	br = 8
by:
	cx = *(*int32)(unsafe.Add(a, uint32(H+br)))
	if au != 0 {
		goto bz
	}
	bs = 0
bA:
	cy = Fn12625(m, cx, bs)
	a = m.M
	if cy == 0 {
		i = e
		goto d
	}
D:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch cz - 1 {
	case 0:
		goto bB
	case 1:
		goto E
	default:
		i = e
	}
d:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bt != 0 {
		h = bt
		e = i
		goto bt
	}
	goto bu
bv:
	if H == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cw != 0 {
		goto bw
	}
	goto D
bx:
	br = 12
	goto by
bz:
	bs = au + 16
	goto bA
E:
	if v == e {
		goto bC
	}
	i = e + 1
	goto d
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cC = Fn12625(m, cA, cB+16)
	a = m.M
	if cC == 0 {
		i = e
		goto d
	}
	goto E
bC:
	I = v
	w = h
	goto l
A:
	cK = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	Fn6406(m, b, f, l4, 1, l, cK, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	goto a
a8:
	if L == 0 {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cH != 0 {
		goto a9
	}
	goto B
ba:
	bx = 12
	goto bb
bc:
	N = aw + 16
	goto bd
be:
	y = 1
	goto j
bf:
	y = 0
	goto j
bg:
	y = 0
	goto j
bi:
	y = 0
	goto j
bj:
	z = 1
	goto k
bk:
	z = 0
	goto k
bl:
	z = 0
	goto k
bn:
	z = 0
	goto k
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	Fn8924(m, 0, 2, 8440681, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	goto aj
au:
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	aF = c0 + 16
	if aE == aF {
		goto bD
	}
	if aE == 0 {
		goto bE
	}
	if aF == 0 {
		goto bF
	}
	aG = aE
	aH = aF
bG:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bJ != c1 {
		goto bH
	}
	bK = 1
	if bJ != 0 {
		aG = aG + bK
		aH = aH + bK
		goto bG
	}
	B = 1
m:
	if B == 0 {
		R = j
		goto q
	}
	goto av
bD:
	B = 1
	goto m
bE:
	B = 0
	goto m
bF:
	B = 0
	goto m
bH:
	B = 0
	goto m
aw:
	if P == 0 {
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if c3 != 0 {
		goto ax
	}
	goto y
ay:
	bL = 12
	goto az
aA:
	Q = aI + 16
	goto aB
aC:
	C = 1
	goto e
aD:
	C = 0
	goto e
aE:
	C = 0
	goto e
aG:
	C = 0
	goto e
aH:
	bO = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	Fn6406(m, b, A, l4, bO, bO, c6, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var bX, d, bY, aI, aJ, aK, v, aL, C, S, aM, bZ, T, U, aN, aO int32
	var aP, D, aQ, V, w, b0, E, aR, W, i, aS, aT, aU, b1, X, b2 int32
	var Y, b3, Z, b4, b5, b6, aV, x, aW, b7, aX, aa, b8, b9, ca, aY int32
	var cb, aZ, a0, cc, ab, cd, a1, c, f, ce, cf, cg, y, ch, ci, j int32
	var cj, a2, a3, a4, a5, ck, cl, ac, a6, cm, b, g, h, z, a7, ad int32
	var a8, cn, a9, co, ba, bb, ae, bc, bd, F, be, bf, bg, e, bh, bi int32
	var af, k, ag, l, ah, cp, cq, ai, bj, bk, bl, G, H, cr, cs, ct int32
	var bm, bn, cu, cv, bo, cw, cx, cy, aj, cz, cA, cB, A, ak, bp, cC int32
	var cD, al, cE, cF, cG, bq, am, an, br, cH, cI, cJ, bs, bt, ao, n int32
	var ap, o, aq, cK, cL, ar, bu, bv, bw, I, J, cM, cN, cO, cP, K int32
	var cQ, bx, by, as, p, at, q, au, cR, cS, av, bz, bA, bB, L, N int32
	var cT, cU, cV, cW, bC, cX, bD, cY, bE, aw, cZ, ax, c0, bF, bG, ay int32
	var r, az, s, aA, c1, c2, aB, bH, bI, bJ, O, P, c3, c4, c5, bK int32
	var bL, aC, t, aD, u, aE, c6, c7, aF, bM, bN, bO, Q, R, c8, c9 int32
	var da, bP, bQ, db, dc, bR, dd, de, df, aG, dg, dh, bS, di, bT, dj int32
	var bU, dk, dl, dm, dn, do, bV, dp, aH, dq, B, bW int32
	_, _, _ = b4, b9, dm
	bX = m.G0
	d = bX - 32
	m.G0 = d
	if l5 == 0 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	switch bY - 10 {
	case 0, 3:
		goto d
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l6)))
	aJ = l5 + aI
	aK = aJ - 1
	if 0 < aI {
		goto u
	}
	S = aK
	aM = aJ
v:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = S
	U = bZ
	aN = aM
w:
	aO = U & 255
	if base.B2i32(aO != 32)&base.B2i32(aO != 9) != 0 {
		w = aN
		goto e
	}
	aP = T - 1
	if uint32(aP) < uint32(l5) {
		w = T
		goto e
	}
	D = aP
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(aQ != 32)&base.B2i32(aQ != 9) != 0 {
		goto y
	}
	V = D - 1
	if uint32(l5) <= uint32(V) {
		D = V
		goto x
	}
	w = V + 1
e:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(b0)
	E = w - l5
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	aR = U & 255
	if base.B2i32(aR != 32)&base.B2i32(aR != 9) != 0 {
		goto l
	}
	if E != 0 {
		goto l
	}
	B = 1
c:
	m.G0 = d + 32
	return B
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab != 0 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, _consts[22]))
	b = cm
m:
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = Fn27941(m, g, 58, h)
	a = m.M
	if z != 0 {
		goto A
	}
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(do)
	bV = 0
	Fn9217(m, l0, l2, l3, 62, 9289865, bV)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aH = bV
n:
	Fn9438(m, b)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	B = aH
	goto c
B:
	T = v
	U = aL
	aN = v + 1
	goto w
u:
	v = aK
C:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aL - 10 {
	case 0, 3:
		goto D
	default:
		goto B
	}
E:
	S = C
	aM = C + 1
	goto v
D:
	C = v - 1
	if uint32(l5) <= uint32(C) {
		v = C
		goto C
	}
	goto E
y:
	w = D + 1
	goto e
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if base.B2i32(W != 32)&base.B2i32(W != 9) != 0 {
		goto d
	}
	i = 0
	aS = W
F:
	aT = aS & 255
	if base.B2i32(aT != 32)&base.B2i32(aT != 9) == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	if X == 0 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = b2 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(Y) < uint32(b3) {
		aV = X
		x = Y
		goto I
	}
	Z = Y
J:
	b4 = Fn11736(m, l4, Z, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aV = b6
	x = Z
I:
	aW = E - i
	b7 = 32
	*(*uint8)(unsafe.Add(a, uint32(aV+x+15))) = uint8(b7)
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = x
	aa = x + E - i
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(b8) <= uint32(aa) {
		goto K
	}
	aZ = aX
	a0 = x
L:
	if aW != 0 {
		goto M
	}
N:
	cc = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = aa
	B = 1
	goto c
G:
	aU = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+i+aU))))
	i = i + aU
	aS = b1
	goto F
H:
	Z = 1
	goto J
a:
	return 0
K:
	b9 = Fn11736(m, l4, aa, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	cb = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = aY
	a0 = cb
	goto L
M:
	base.MemoryCopy(m, aZ+a0+16, l5+i, aW)
	goto N
z:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+cd)+16)) = uint8(a1)
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != 0 {
		goto O
	}
	a6 = a1
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = a6
	goto m
O:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(ce) <= uint32(f) {
		goto Q
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cf&64 != 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg != 1 {
		goto o
	}
	y = Fn9490(m, c, 1, f, 24)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	ci = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ci & -513
	ac = y
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = f
	a6 = ac
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = c
	goto m
o:
	j = Fn9485(m, f&-8+24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < uint32(a2) {
		goto R
	}
	a3 = a2
S:
	a4 = a3 + 1
	if a4 != 0 {
		goto T
	}
U:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ck&64 != 0 {
		ac = j
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cl - 1
	ac = j
	goto p
R:
	a3 = f
	goto S
T:
	a5 = 16
	base.MemoryCopy(m, j+a5, c+a5, a4)
	goto U
A:
	a7 = b + 17
	if uint32(a7) < uint32(z) {
		goto V
	}
W:
	bb = 1
	ae = z + bb
	if uint32(h+g-bb) <= uint32(ae) {
		e = ae
		goto q
	}
	bc = h + b
	bd = bc - z + 14
	F = ae
X:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(be != 32)&base.B2i32(be != 9) != 0 {
		e = F
		goto q
	}
	bf = 1
	bg = bd - bf
	if bg != 0 {
		bd = bg
		F = F + bf
		goto X
	}
	e = bc + 15
q:
	if uint32(h) < 9 {
		goto b
	}
	bh = 9157324
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bi != 0 {
		goto Y
	}
	bl = bh
Z:
	G = bl
	H = 0
f:
	cr = Fn27806(m, H)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ct = Fn27806(m, cs)
	a = m.M
	if cr-ct == 0 {
		goto aa
	}
	if uint32(h) < 13 {
		goto b
	}
	bs = 9157665
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bt != 0 {
		goto ab
	}
	bw = bs
ac:
	I = bw
	J = 0
g:
	cM = Fn27806(m, J)
	a = m.M
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cO = Fn27806(m, cN)
	a = m.M
	if cM-cO == 0 {
		goto ad
	}
	if uint32(h) < 15 {
		goto b
	}
	bx = 9157486
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by != 0 {
		goto ae
	}
	bB = bx
af:
	L = bB
	N = 0
h:
	cT = Fn27806(m, N)
	a = m.M
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cV = Fn27806(m, cU)
	a = m.M
	if cT-cV == 0 {
		goto ag
	}
	if uint32(h) < 18 {
		goto b
	}
	bF = 9157520
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bG != 0 {
		goto ah
	}
	bJ = bF
ai:
	O = bJ
	P = 0
i:
	c3 = Fn27806(m, P)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	c5 = Fn27806(m, c4)
	a = m.M
	if c3-c5 != 0 {
		goto b
	}
	bK = 8929040
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bL != 0 {
		goto aj
	}
	bO = bK
ak:
	Q = bO
	R = 0
j:
	c8 = Fn27806(m, R)
	a = m.M
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	da = Fn27806(m, c9)
	a = m.M
	if c8-da|l3&512 != 0 {
		goto b
	}
	if l2 == 0 {
		goto r
	}
	bP = 8625147
	bQ = 8864859
	db = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dc = Fn27955(m, bP)
	a = m.M
	bR = Fn11250(m, db, bP, dc)
	a = m.M
	if bR == 0 {
		goto al
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bR)))
	de = Fn27955(m, bQ)
	a = m.M
	df = Fn11250(m, dd, bQ, de)
	a = m.M
	aG = df
am:
	if aG == 0 {
		goto r
	}
	dg = Fn11659(m, aG)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto b
	}
r:
	bS = *(*int32)(unsafe.Add(a, uint32(l9)))
	if bS != 0 {
		goto an
	}
s:
	bT = 0
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	bU = Fn9149(m, 8720668, bT, dj&1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = bU
	if bU != 0 {
		aH = bT
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	dl = *(*int32)(unsafe.Add(a, uint32(l8)))
	dm = Fn11300(m, dl, d+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	B = 0
	goto c
V:
	ad = a7
ao:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(a8 != 32)&base.B2i32(a8 != 9) == 0 {
		goto ap
	}
	ba = ad + 1
	if ba != z {
		ad = ba
		goto ao
	}
	goto W
ap:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(cn)
	a9 = 0
	Fn9217(m, l0, l2, l3, 62, 9289921, a9)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aH = a9
	goto n
Y:
	af = b + 17
	k = bh
	ag = 8
	l = bi
aq:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		G = k
		H = l
		goto f
	}
	if ag == 0 {
		G = k
		H = l
		goto f
	}
	if l != ah {
		goto ar
	}
as:
	ai = 1
	bj = k + ai
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bk != 0 {
		af = af + ai
		k = bj
		ag = ag - ai
		l = bk
		goto aq
	}
	bl = bj
	goto Z
ar:
	cp = Fn27806(m, l)
	a = m.M
	cq = Fn27806(m, ah)
	a = m.M
	if cp != cq {
		G = k
		H = l
		goto f
	}
	goto as
aa:
	if l2 == 0 {
		goto t
	}
	bm = 8625147
	bn = 8663129
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cv = Fn27955(m, bm)
	a = m.M
	bo = Fn11250(m, cu, bm, cv)
	a = m.M
	if bo == 0 {
		goto at
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bo)))
	cx = Fn27955(m, bn)
	a = m.M
	cy = Fn11250(m, cw, bn, cx)
	a = m.M
	aj = cy
au:
	if aj == 0 {
		goto t
	}
	cz = Fn11659(m, aj)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(cz)
k:
	A = Fn27955(m, e)
	a = m.M
	if uint32(A) <= 8182 {
		goto av
	}
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(d))) = 8182
	Fn9217(m, l0, l2, l3, 62, 8541573, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	B = 0
	goto c
t:
	if l7&-4 == 300 {
		goto k
	}
	if uint32(l7-307) < 2 {
		goto k
	}
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(cB)
	goto k
at:
	aj = 0
	goto au
av:
	ak = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if ak == 0 {
		goto aw
	}
	al = A + 1
	cE = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	if uint32(A) < uint32(cE) {
		an = al
		br = ak
		goto ax
	}
	cF = Fn9486(m, ak, al)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bq = al
	am = cF
ay:
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = am
	an = bq
	br = am
ax:
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = A
	if an == 0 {
		goto b
	}
	base.MemoryCopy(m, br, e, an)
	goto b
aw:
	bp = A + 1
	cC = Fn9485(m, bp)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bq = bp
	am = cC
	goto ay
ab:
	ao = b + 17
	n = bs
	ap = 12
	o = bt
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aq == 0 {
		I = n
		J = o
		goto g
	}
	if ap == 0 {
		I = n
		J = o
		goto g
	}
	if o != aq {
		goto aA
	}
aB:
	ar = 1
	bu = n + ar
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bv != 0 {
		ao = ao + ar
		n = bu
		ap = ap - ar
		o = bv
		goto az
	}
	bw = bu
	goto ac
aA:
	cK = Fn27806(m, o)
	a = m.M
	cL = Fn27806(m, aq)
	a = m.M
	if cK != cL {
		I = n
		J = o
		goto g
	}
	goto aB
ad:
	if l2 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cP == 0 {
		goto b
	}
	K = 0
	Fn9234(m, l2, 4, K, e, K, K, K)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
ae:
	as = b + 17
	p = bx
	at = 14
	q = by
aC:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		L = p
		N = q
		goto h
	}
	if at == 0 {
		L = p
		N = q
		goto h
	}
	if q != au {
		goto aD
	}
aE:
	av = 1
	bz = p + av
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bA != 0 {
		as = as + av
		p = bz
		at = at - av
		q = bA
		goto aC
	}
	bB = bz
	goto af
aD:
	cR = Fn27806(m, q)
	a = m.M
	cS = Fn27806(m, au)
	a = m.M
	if cR != cS {
		L = p
		N = q
		goto h
	}
	goto aE
ag:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 9 < uint32((cW-48)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bC = Fn27939(m, e, d+16, 10)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bD == 0 {
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if cY != 0 {
		goto b
	}
	bE = 2147483647
	if uint32(bE) <= uint32(bC) {
		goto aF
	}
	aw = bC
aG:
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = aw
	if l2 == 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cZ == 0 {
		goto b
	}
	ax = 0
	Fn9234(m, l2, 5, ax, g, ax, ax, aw)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
aF:
	aw = bE
	goto aG
ah:
	bW = 17
	ay = b + bW
	r = bF
	az = bW
	s = bG
aH:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA == 0 {
		O = r
		P = s
		goto i
	}
	if az == 0 {
		O = r
		P = s
		goto i
	}
	if s != aA {
		goto aI
	}
aJ:
	aB = 1
	bH = r + aB
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bI != 0 {
		ay = ay + aB
		r = bH
		az = az - aB
		s = bI
		goto aH
	}
	bJ = bH
	goto ai
aI:
	c1 = Fn27806(m, s)
	a = m.M
	c2 = Fn27806(m, aA)
	a = m.M
	if c1 != c2 {
		O = r
		P = s
		goto i
	}
	goto aJ
aj:
	aC = e + 1
	t = bK
	aD = 6
	u = bL
aK:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 0 {
		Q = t
		R = u
		goto j
	}
	if aD == 0 {
		Q = t
		R = u
		goto j
	}
	if u != aE {
		goto aL
	}
aM:
	aF = 1
	bM = t + aF
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bN != 0 {
		aC = aC + aF
		t = bM
		aD = aD - aF
		u = bN
		goto aK
	}
	bO = bM
	goto ak
aL:
	c6 = Fn27806(m, u)
	a = m.M
	c7 = Fn27806(m, aE)
	a = m.M
	if c6 != c7 {
		Q = t
		R = u
		goto j
	}
	goto aM
al:
	aG = 0
	goto am
an:
	Fn9152(m, bS)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, aD, f, aE, aF, aG, aH, aI, R, S, T, aJ, aK, x, k, b int32
	var e, H, I, U, V, W, aL, aM, j, y, u, aN, aO, J, D, aP int32
	var X, aQ, K, E, aR, Y, z, A, Z, aS, aT, aa, aU, ab, L, aV int32
	var ac, l, g, h, i, ad, F, aW, aX, B, aY, aZ, a0, a1, ae, a2 int32
	var a3, a4, a5, a6, q, G, a7, a8, N, a9, ba, af, bb, bc, ag, bd int32
	var be, bf, ah, bg, ai, aj, ak, bh, c, d, bi, bj, al, bk, bl, bm int32
	var am, bn, bo, bp, an, bq, br, bs, bt, ao, bu, bv, ap, bw, bx, aq int32
	var by, bz, bA, bB, ar, bC, bD, bE, bF, as, bG, r, n, o, s, t int32
	var at, O, v, bH, au, bI, bJ, av, bK, aw, bL, bM, P, bN, bO, bP int32
	var ax, ay, bQ, bR, bS, C, bT, az, bU, Q, bV, bW, bX, aA, bY, w int32
	var bZ, b0, aB, b1, b2, b3, aC int32
	p = 0
	aD = m.G0
	f = aD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aE == p {
		goto p
	}
	if l1 != 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch aw {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if l6 != 0 {
		goto t
	}
	C = Fn11703(m, l4, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	az = 16
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Q = Fn7939(m, l4, C+az, l0, l2+az, bU, f+12)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bW&64 != 0 {
		w = Q
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = bX - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		w = Q
		goto e
	}
	Fn9438(m, C)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	w = Q
e:
	if w == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b0&64 != 0 {
		goto v
	}
	aB = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aB
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = b3
x:
	m.G0 = f + 16
	return aC
p:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aF
	aC = p
	goto x
q:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aG&64 == 0 {
		goto y
	}
z:
	if l3 == 0 {
		goto A
	}
	R = p
	S = p
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T != 0 {
		goto C
	}
	O = l4
	v = p
D:
	*(*int32)(unsafe.Add(a, uint32(l5))) = O
	bH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bH&64 != 0 {
		goto E
	}
	au = 262
F:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = au
	if v == 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bI&64 != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto b
	}
	Fn9438(m, v)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH + 1
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	R = aI
	S = l2 + 16
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = aK
	k = 0
	b = l4
	e = p
	H = R
	I = S
	U = T
G:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if V != 6 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	j = 0
	y = aM
I:
	if l3 == 0 {
		goto J
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aN&4 != 0 {
		goto K
	}
	if uint32(k) < uint32(u) {
		goto L
	}
M:
	z = k
	A = 0
j:
	if uint32(u) <= uint32(z) {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aS == 6 {
		goto O
	}
	aa = Fn11646(m, A)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ab = aa
	L = aa
P:
	aV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = z + 1
	g = ab
	h = aV
	i = L + 16
f:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+12))
	switch ad {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if l6 != 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e == 0 {
		goto T
	}
	q = e
U:
	G = Fn7939(m, b, q+16, y, i, h, f+12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a4 == a8 {
		goto V
	}
	N = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a9&64 != 0 {
		c = N
		d = G
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	af = ba - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af == 0 {
		ai = N
		aj = G
		ak = q
		goto k
	}
	c = N
	d = G
c:
	if j == 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bi&64 != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	al = bj - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto g
	}
	Fn9438(m, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
g:
	if g == 0 {
		goto h
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bl&64 != 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	am = bm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto h
	}
	Fn9438(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
h:
	if d == 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = bv & 64
	if b == d {
		goto X
	}
	if ap != 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
l:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz != 0 {
		goto Y
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto m
	}
	Fn9438(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bD = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bD
	if c == 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bE&64 != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
Z:
	O = n
	v = o
	goto D
d:
	at = U - 1
	if at != 0 {
		x = x + (aJ<<1&8 ^ 24)
		k = r
		b = n
		e = o
		H = s
		I = t
		U = at
		goto G
	}
	goto Z
H:
	if V == 0 {
		r = k
		n = b
		o = e
		s = H
		t = I
		goto d
	}
	W = Fn11646(m, x)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		j = W
		y = W
		goto I
	}
a:
	return 0
J:
	l = k
	g = 0
	h = H
	i = I
	goto f
n:
	ac = 0
	l = u
	g = ac
	h = ac
	i = 9355702
	goto f
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	K = k
	E = aQ + k*24
aa:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if aR != 0 {
		z = K
		A = E
		goto j
	}
	Y = K + 1
	if Y != u {
		K = Y
		E = E + 24
		goto aa
	}
	goto n
K:
	if uint32(u) <= uint32(k) {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	J = k
	D = aO + k<<4
ab:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if aP != 0 {
		z = J
		A = D
		goto j
	}
	X = J + 1
	if u != X {
		J = X
		D = D + 16
		goto ab
	}
	goto n
N:
	Z = 0
	l = z
	g = Z
	h = Z
	i = 9355702
	goto f
O:
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = 0
	L = aT
	goto P
k:
	Fn9438(m, ak)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = ai
	d = aj
	goto c
Q:
	if j == 0 {
		goto i
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bb&64 != 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = bc - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto i
	}
	Fn9438(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
i:
	if g == 0 {
		r = l
		n = b
		o = e
		s = h
		t = i
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if be&64 != 0 {
		r = l
		n = b
		o = e
		s = h
		t = i
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bf - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		r = l
		n = b
		o = e
		s = h
		t = i
		goto d
	}
	Fn9438(m, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	r = l
	n = b
	o = e
	s = h
	t = i
	goto d
R:
	F = 0
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	B = Fn7894(m, b, aX, i, h, l6, f+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e == 0 {
		c = F
		d = B
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aW == aZ {
		goto ac
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&64 != 0 {
		c = F
		d = B
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		c = F
		d = B
		goto c
	}
	ai = F
	aj = B
	ak = e
	goto k
ac:
	c = e
	d = B
	goto c
S:
	a2 = Fn7895(m, b, y+16, ad, i, h, f+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = e
	d = a2
	goto c
T:
	a5 = Fn11703(m, b, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = a5
	goto U
V:
	c = q
	d = G
	goto c
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bo&64 != 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bp - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto o
	}
	Fn9438(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	br = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = br
	if c == 0 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bs&64 != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bt - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
X:
	if ap == 0 {
		goto ad
	}
ae:
	r = l
	n = b
	o = c
	s = h
	t = i
	goto d
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw - 1
	goto ae
Y:
	r = l
	n = d
	o = c
	s = h
	t = i
	goto d
E:
	au = 6
	goto F
r:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if b1&64 != 0 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	goto b
s:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	P = Fn7894(m, l4, bL, l2+16, bM, l6, f+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if P == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = P
	bP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bP&64 != 0 {
		goto ah
	}
	ax = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ax
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bO
	goto b
ah:
	ax = 6
	goto ai
t:
	ay = 16
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bR = Fn7895(m, l4, l0+ay, aw, l2+ay, bQ, f+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	w = bR
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bZ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bZ
	goto b
v:
	aB = 6
	goto w
af:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	goto b
}
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, c, as, at, B, C, n, au, av, D int32
	var aw, o, ax, ay, E, az, f, g, aA, F, aB, h, aC, G, aD, aE int32
	var H, I, w, p, aF, aG, d, aH, aI, J, K, q, aJ, aK, L, N int32
	var aL, aM, O, aN, aO, P, aP, aQ, aR, aS, aT, Q, aU, aV, R, aW int32
	var aX, S, aY, aZ, a0, T, a1, r, a2, a3, x, a4, a5, y, a6, a7 int32
	var z, a8, a9, U, ba, V, bb, bc, bd, be, bf, W, bg, bh, bi, bj int32
	var s, bk, bl, X, bm, i, j, bn, Y, bo, k, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, Z, A, t, bz, bA, e, bB, bC, aa, ab, u int32
	var bD, bE, ac, ad, bF, bG, ae, bH, bI, af, bJ, bK, bL, bM, bN, ag int32
	var bO, bP, ah, bQ, bR, ai, bS, bT, bU, bV, bW, bX, bY, v, bZ, l int32
	var b0, b1, b2, b3, b4, b5, aj, b6, b7, b8, b9, ca, ak, cb, cc, cd int32
	var al, ce int32
	_, _, _ = aQ, bK, bW
	am = m.G0
	b = am - 80
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = ap + 1
	aq = Fn27955(m, l1)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn8306(m, l1, aq, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if at == 1 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw != 0 {
		goto r
	}
s:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if be == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[18]))
	if bf != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if W <= 255 {
		goto t
	}
	if W != 256 {
		goto c
	}
	ak = 0
	Fn8924(m, ak, 2, 8908431, ak)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
c:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cc&64 != 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	al = cd - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
p:
	B = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto u
	}
v:
	goto q
u:
	n = B
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(av)
	D = n + 1
	if uint32(D) < uint32(B+C) {
		n = D
		goto w
	}
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 280
	o = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if o == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(E) <= uint32(o) {
		goto y
	}
	f = E - o
	g = Fn9485(m, f&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if f != 0 {
		goto z
	}
A:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(f+F))) = uint8(aB)
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aC&64 != 0 {
		goto B
	}
	G = 262
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aD = Fn11253(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	H = b - -64
	if l2 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto e
	}
	w = I
	p = l2 + 8
D:
	aF = Fn27955(m, w)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn8306(m, w, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if aI == 1 {
		goto E
	}
F:
	N = *(*int32)(unsafe.Add(a, uint32(p-4)))
	aL = Fn27955(m, N)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = Fn8306(m, N, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	aO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aO&64 != 0 {
		goto G
	}
	P = 262
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = Fn11285(m, aP, d, b+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&64 != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto g
	}
	Fn9438(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	if aV == 0 {
		goto I
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
h:
	Fn11796(m, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn11796(m, H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		h = c
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	h = c
	goto d
y:
	az = *(*int32)(unsafe.Add(a, _consts[22]))
	h = az
	goto d
z:
	base.MemoryCopy(m, F, o+c+16, f)
	goto A
B:
	G = 6
	goto C
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	if a1&4 == 0 {
		y = T
		goto i
	}
	r = Fn9469(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, r, a3, int32(156))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if a4&64 != 0 {
		y = r
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	y = r
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = 0
	Fn10032(m, y, a6, a7, z, 3, b+32, z, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if a9 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ba - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9438(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
j:
	Fn11796(m, H)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto s
E:
	J = d + 16
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != 0 {
		goto J
	}
K:
	goto F
J:
	q = J
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aK)
	L = q + 1
	if uint32(L) < uint32(J+K) {
		q = L
		goto L
	}
	goto K
G:
	P = 6
	goto H
I:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R == 0 {
		goto e
	}
	w = R
	p = p + 8
	goto D
t:
	bg = Fn11253(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	bi = Fn11253(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	s = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if s == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) <= uint32(s) {
		goto N
	}
	i = X - s
	j = Fn9485(m, i&-8+24)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Y = j + 16
	if i != 0 {
		goto O
	}
P:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(bo)
	k = j
f:
	Fn8307(m, l0, k)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn9576(m, b+32, 8766793, 3, k)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn9577(m, b+32, 8814154, 4, 8685288)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn9572(m, b+32, 8713665, 5, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bu&64 == 0 {
		goto Q
	}
R:
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(bx+by<<2-4))) = c
	if l2 == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z == 0 {
		goto k
	}
	A = Z
	t = l2 + 8
S:
	bz = Fn27955(m, A)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn8306(m, A, bz, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if bC == 1 {
		goto T
	}
U:
	ad = *(*int32)(unsafe.Add(a, uint32(t-4)))
	bF = Fn27955(m, ad)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = Fn8306(m, ad, bF, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	bI = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bI&64 != 0 {
		goto V
	}
	af = 262
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = Fn11285(m, bJ, e, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bM&64 != 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto l
	}
	Fn9438(m, e)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
l:
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	if bP == 0 {
		goto X
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bQ&64 != 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto m
	}
	Fn9438(m, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
m:
	Fn11796(m, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
M:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bk&64 != 0 {
		k = c
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
	k = c
	goto f
N:
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	k = bm
	goto f
O:
	base.MemoryCopy(m, Y, s+c+16, i)
	goto P
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
	goto R
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if bZ == 7 {
		goto Y
	}
	Fn11796(m, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto c
k:
	Fn11796(m, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto n
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bW = Fn11290(m, bV, 8542496, 10, b+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto n
T:
	aa = e + 16
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != 0 {
		goto aa
	}
ab:
	goto U
aa:
	u = aa
ac:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bE)
	ac = u + 1
	if uint32(ac) < uint32(aa+ab) {
		u = ac
		goto ac
	}
	goto ab
V:
	af = 6
	goto W
X:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah == 0 {
		goto Z
	}
	A = ah
	t = t + 8
	goto S
Y:
	l = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(b0) < 2 {
		goto o
	}
	b1 = Fn11278(m, l)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b3&64 != 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 - 1
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aj = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = Fn11300(m, aj, b+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto ad
	}
	Fn11796(m, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto c
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b8 - 1
	goto c
}
func Fn8908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aG, b, aH, D, R, E, aa, aI, aJ, aK, aL, aM, ab, aN, ac int32
	var aO, aP, aQ, e, F, aR, d, ad, f, ae, G, af, ag, aS, l, n int32
	var o, aT, aU, aV, aW, h, i, ah, ai, aX, p, q, aj, aY, r, ak int32
	var aZ, s, al, H, a0, a1, am, I, a2, t, u, a3, an, a4, a5, a6 int32
	var ao, a7, a8, v, w, a9, ap, ba, bb, j, J, bc, aq, S, ar, T int32
	var U, bd, as, be, g, k, at, au, K, V, av, aw, W, ax, ay, az int32
	var bf, X, aA, L, Y, N, aB, O, bg, bh, Z, P, bi, bj, x, bk int32
	var bl, bm, aC, bn, bo, y, z, bp, aD, bq, aE, Q, br, A, B, bs int32
	var aF, bt, bu, c int32
	_ = aR
	C = 0
	aG = m.G0
	b = aG - 4256
	m.G0 = b
	if l0 == C {
		c = C
		goto a
	}
	aH = Fn27955(m, l0)
	a = m.M
	if aH != l1 {
		c = C
		goto a
	}
	D = C
p:
	R = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 26) == 0 {
		goto q
	}
r:
	D = D + 1
	goto p
a:
	m.G0 = b + 4256
	return c
s:
	if E != 58 {
		goto g
	}
	if D < 2 {
		goto g
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	if aI != 47 {
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	if aJ != 47 {
		goto g
	}
	aK = Fn9259(m, l0, b+156, 128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 25491428 {
		goto t
	}
u:
	c = 0
	goto a
j:
	goto s
q:
	aa = E - 43
	if 3 < uint32(aa) {
		goto j
	}
	if aa == 1 {
		goto j
	}
	goto r
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac != 46 {
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch aO - 46 {
	case 0:
		goto v
	case 1:
		goto c
	default:
	}
k:
	if l2 == 0 {
		goto c
	}
	if ac == 47 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aQ == 0 {
		goto c
	}
	e = l1 + 1
	F = 4094
	aR = base.B2i32(uint32(F) < uint32(l1))
	d = l2
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad == 0 {
		goto d
	}
	f = 0
	ae = ad
x:
	G = ae & 255
	if base.B2i32(uint32(G-48) < 10)|base.B2i32(uint32(G|32-97) < 26) == 0 {
		goto y
	}
z:
	ag = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+f+ag))))
	f = f + ag
	ae = aS
	goto x
b:
	return 0
t:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ab = Fn8909(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if ab != 0 {
		c = ab
		goto a
	}
	goto u
c:
	aE = 0
	Q = Fn11807(m, l0, aE)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if Q == 0 {
		c = aE
		goto a
	}
	A = Fn27955(m, Q)
	a = m.M
	B = Fn9485(m, A&-8+24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	aF = B + 16
	if A != 0 {
		goto A
	}
B:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(A+aF))) = uint8(bt)
	Fn9438(m, Q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	c = B
	goto a
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aP == 47 {
		goto c
	}
	goto k
C:
	J = 0
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	if base.B2i32(bc != J) == 0 {
		c = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[26]))
	if aq != 0 {
		g = aq
		goto i
	}
	S = 0
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	if ar == S {
		g = S
		goto i
	}
	T = ar
D:
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if U != 0 {
		goto E
	}
F:
	as = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if as != 0 {
		T = as
		goto D
	}
	g = S
i:
	if g == 0 {
		c = J
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		c = J
		goto a
	}
	at = 1
	au = k - at
	K = 0
	V = g + 15
	av = -2 - l1
	aw = b + 160 | at
G:
	W = 1
	ax = av + W
	ay = K + W
	az = aw - W
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(V+k))))
	if bf == 47 {
		goto H
	}
	if K != au {
		K = ay
		V = V - 1
		av = ax
		aw = az
		goto G
	}
H:
	X = 0
	if 4093 < uint32(l1) {
		c = X
		goto a
	}
	if K == au {
		c = X
		goto a
	}
	if 4095 < uint32(k-ax) {
		c = X
		goto a
	}
	aA = k - ay + 1
	if aA != 0 {
		goto I
	}
J:
	if e != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 160
	L = 0
M:
	Y = b + 160 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(uint32(N-48) < 10)|base.B2i32(uint32(N|32-97) < 26) == 0 {
		goto N
	}
O:
	L = L + 1
	goto M
d:
	goto C
P:
	l = d + f
	n = 1
	if G != 58 {
		h = n
		i = l
		goto e
	}
	if f < 2 {
		h = n
		i = l
		goto e
	}
	o = d + f
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if aT != 47 {
		h = n
		i = l
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if aU != 47 {
		h = n
		i = l
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if aV != 46 {
		goto l
	}
	if f != 2 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	if aW == 46 {
		h = n
		i = l
		goto e
	}
l:
	h = 0
	i = o + 3
e:
	ah = 58
	ai = Fn27947(m, i, ah)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aX == ah {
		goto Q
	}
	p = 0
R:
	if p != 0 {
		goto S
	}
	r = Fn27955(m, d)
	a = m.M
	if uint32(F) < uint32(l1) {
		goto d
	}
	if 4096 < uint32(r) {
		goto d
	}
	if 4094 < uint32(r+e) {
		goto d
	}
	if r != 0 {
		goto T
	}
U:
	ak = b + 160 + r
	aZ = 47
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aZ)
	if e != 0 {
		goto V
	}
W:
	s = 0
X:
	al = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	if h != 0 {
		goto Y
	}
	H = Fn9259(m, b+160, b+156, 128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if H == 0 {
		j = s
		goto f
	}
	if H != 25491428 {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	am = a1
aa:
	I = Fn11807(m, am, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if I == 0 {
		j = s
		goto f
	}
	t = Fn27955(m, I)
	a = m.M
	u = Fn9485(m, t&-8+24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	an = u + 16
	if t != 0 {
		goto ab
	}
ac:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(t+an))) = uint8(a4)
	Fn9438(m, I)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	c = u
	goto a
m:
	goto P
y:
	af = G - 43
	if 3 < uint32(af) {
		goto m
	}
	if af == 1 {
		goto m
	}
	goto z
f:
	if j != 0 {
		d = j
		goto w
	}
	goto d
Q:
	p = ai
	goto R
S:
	if uint32(F) < uint32(l1) {
		goto n
	}
	q = p - d
	if 4096 < q {
		goto n
	}
	if 4294963199 < uint32(q+(l1-F)) {
		goto ad
	}
n:
	j = p + 1
	goto f
ad:
	if q != 0 {
		goto ae
	}
af:
	aj = b + 160 + q
	aY = 47
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aY)
	if e != 0 {
		goto ag
	}
ah:
	s = p + 1
	goto X
ae:
	base.MemoryCopy(m, b+160, d, q)
	goto af
ag:
	base.MemoryCopy(m, aj+1, l0, e)
	goto ah
T:
	base.MemoryCopy(m, b+160, d, r)
	goto U
V:
	base.MemoryCopy(m, ak+1, l0, e)
	goto W
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if ao == 0 {
		j = s
		goto f
	}
	a7 = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, b+160, 2, b+8, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 == 0 {
		goto ai
	}
	bb = *(*int32)(unsafe.Add(a, _consts[18]))
	if bb == 0 {
		j = s
		goto f
	}
	c = 0
	goto a
Y:
	am = al
	goto aa
ab:
	base.MemoryCopy(m, an, I, t)
	goto ac
ai:
	v = Fn27955(m, b+160)
	a = m.M
	w = Fn9485(m, v&-8+24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	ap = w + 16
	if v != 0 {
		goto aj
	}
ak:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+v))) = uint8(ba)
	c = w
	goto a
aj:
	base.MemoryCopy(m, ap, b+160, v)
	goto ak
al:
	be = *(*int32)(unsafe.Add(a, uint32(U)+104))
	g = be
	goto i
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bd != 1 {
		goto al
	}
	goto F
I:
	base.MemoryCopy(m, b+160, g+16, aA)
	goto J
K:
	base.MemoryCopy(m, az+k, l0, e)
	goto L
am:
	O = b + 160
	if N != 58 {
		x = O
		goto h
	}
	if L < 2 {
		x = O
		goto h
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	if bg != 47 {
		x = O
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	if bh != 47 {
		x = O
		goto h
	}
	Z = 0
	P = Fn9259(m, b+160, b+156, 128)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if P == 0 {
		c = Z
		goto a
	}
	if P != 25491428 {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	x = bj
h:
	bk = Fn8909(m, x)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	c = bk
	goto a
o:
	goto am
N:
	aB = N - 43
	if 3 < uint32(aB) {
		goto o
	}
	if aB == 1 {
		goto o
	}
	goto O
an:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if aC == 0 {
		c = Z
		goto a
	}
	bn = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, P, b+160, 2, b+8, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn != 0 {
		c = Z
		goto a
	}
	y = Fn27955(m, b+160)
	a = m.M
	z = Fn9485(m, y&-8+24)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aD = z + 16
	if y != 0 {
		goto ao
	}
ap:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+y))) = uint8(bq)
	c = z
	goto a
ao:
	base.MemoryCopy(m, aD, b+160, y)
	goto ap
A:
	base.MemoryCopy(m, aF, Q, A)
	goto B
}
func Fn10480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, j, b, c, a3, C, a4, D, a5, a6, P, E, a7, a8, q, a9 int32
	var Q, r, ba, R, bb, bc, bd, S, be, bf, T, bg, bh, bi, U, V int32
	var W, k, bj, s, t, i, bk, bl, X, bm, bn, Y, F, Z, bo, aa int32
	var ab, ac, ad, f, ae, af, u, ag, ah, ai, aj, G, ak, al, am, an int32
	var H, ao, ap, aq, l, ar, as, at, bp, au, I, av, aw, J, bq, br int32
	var ax, v, bs, K, bt, w, bu, bv, ay, bw, az, bx, aA, by, bz, L int32
	var bA, x, bB, bC, aB, bD, aC, bE, aD, bF, bG, bH, y, aE, bI, bJ int32
	var bK, bL, bM, n, N, bN, z, bO, bP, aF, bQ, aG, bR, aH, bS, bT int32
	var aI, bU, aJ, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, A, aM, o int32
	var aN, b3, aO, b4, aP, b5, b6, aQ, b7, b8, b9, ca, cb, g, cc, aR int32
	var cd, aS, ce, aT, cf, aU, aV, cg, d, h, ch, p, ci, aW, cj, ck int32
	var cl, cm, cn, e, aX, co, aY, aZ, cp, cq, a0, cr, cs, ct, cu, cv int32
	var O, cw, a1, B int32
	var cx, cy, cz, cA int64
	_, _, _, _ = bZ, cn, cp, cs
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 != 0 {
		goto q
	}
	D = 536870912
r:
	if C&(D|2048) == 0 {
		goto k
	}
	if C&2048 != 0 {
		goto s
	}
	P = C
t:
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	if P&D == 0 {
		q = E
		goto l
	}
	if E != 0 {
		q = E
		goto l
	}
	Fn10076(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	q = a8
l:
	if q == 0 {
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if a9&64 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = Q - 48
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	R = ba - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q-44)))
	if bc&-1008 != 0 {
		goto c
	}
	Fn11207(m, r)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 != 0 {
		goto v
	}
	T = S
w:
	if T&255 != 0 {
		A = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	A = j
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM != 0 {
		goto x
	}
y:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if b7&8 != 0 {
		goto z
	}
A:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ca != 0 {
		d = l0
		h = l1
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if cb == 0 {
		d = l0
		h = l1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = cc - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR == 0 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aS == 26 {
		goto C
	}
	aU = g
	aV = aS
D:
	if aV&-1008 != 0 {
		d = l0
		h = l1
		goto b
	}
	Fn11207(m, aU)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d = l0
	h = l1
b:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ch&32 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = ci - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ck&-1008 != 0 {
		goto d
	}
	Fn11207(m, p)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
d:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if cm&4 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = b
e:
	cv = *(*int32)(unsafe.Add(a, _consts[18]))
	if cv != 0 {
		goto G
	}
	B = h + 28
f:
	m.G0 = j + 16
	return B
k:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg == 2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bL != 0 {
		goto I
	}
	n = j
J:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if bN&260 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if z == 0 {
		goto g
	}
	if z&1 != 0 {
		goto K
	}
	aF = z
L:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bQ == 1 {
		goto M
	}
	aG = 25641160
N:
	bR = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = aF + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bS == 3 {
		goto g
	}
	Fn11602(m, b, aH)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	aI = *(*int32)(unsafe.Add(a, _consts[28]))
	if aI != 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aJ = bU
P:
	m.T0[aJ].(func(*base.Module, int32, int32))(m, b, n)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[29]))
	if bW == b {
		goto Q
	}
R:
	bZ = 25491588
	b0 = *(*int32)(unsafe.Add(a, _consts[30]))
	aL = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aL
	if aL == 0 {
		goto S
	}
T:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if b1 == 1 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[25])) = l0
	A = n
	goto m
q:
	D = 0
	goto r
s:
	Fn10074(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
		P = a6
		goto t
	}
a:
	return 0
u:
	Fn11591(m, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
v:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	T = bf
	goto w
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bh != 0 {
		goto W
	}
	U = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bj) < uint32(k) {
		goto Y
	}
	if W&256 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V + k*28
h:
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(k) < uint32(au) {
		goto Z
	}
aa:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if J&1 != 0 {
		goto ab
	}
	ax = J
ac:
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	if v == 7408 {
		goto ad
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if bA&260 != 0 {
		y = v
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if x == 0 {
		y = v
		goto i
	}
	if x&1 != 0 {
		goto ae
	}
	aB = x
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bD == 1 {
		goto ag
	}
	aC = 25641160
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB + bE<<2
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bF == 3 {
		y = v
		goto i
	}
	Fn11602(m, b, aD)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[32]))
	y = bH
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(aE)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ | 131072
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = aE
	h = bI
	goto b
W:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = l0 + bi
	goto X
Y:
	if W&262144 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if bk&1 == 0 {
		goto ai
	}
aj:
	X = s << 4
	bm = *(*int32)(unsafe.Add(a, uint32(t)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+60))
	Y = bm + bn
	if i == Y {
		goto ak
	}
	ab = b + X
	ac = (Y - i) << 4
	if i+1 == s {
		goto al
	}
	ad = s - i
	f = ab
	ae = 0
	af = ad & -2
am:
	u = f + ac
	ag = 40
	ah = f + ag
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(u+ag))) = ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	G = 32
	cx = *(*int64)(unsafe.Add(a, uint32(f+G)))
	*(*int64)(unsafe.Add(a, uint32(u+G))) = cx
	ak = 24
	al = f + ak
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(u+ak))) = am
	an = 16
	cy = *(*int64)(unsafe.Add(a, uint32(f+an)))
	*(*int64)(unsafe.Add(a, uint32(u+an))) = cy
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	H = am | (ae | ai)
	ao = f - G
	ap = af - 2
	if ap != 0 {
		f = ao
		ae = H
		af = ap
		goto am
	}
	if ad&1 == 0 {
		at = H
		goto an
	}
	aq = H
	l = ao + 32
ao:
	ar = ac + l
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = as
	cz = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = cz
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	at = aq | as
an:
	if at&65280 == 0 {
		goto n
	}
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp | 524288
n:
	goto h
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + i*28
	goto aj
ak:
	F = b + X + 41
	Z = i - s
aq:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bo != 0 {
		goto ap
	}
	aa = Z + 1
	if aa != 0 {
		F = F - 16
		Z = aa
		goto aq
	}
	goto n
al:
	aq = 0
	l = ab + 32
	goto ao
Z:
	I = k<<4 + b + 56
	av = k - au
ar:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	aw = av + 1
	if aw != 0 {
		I = I + 16
		av = aw
		goto ar
	}
	goto aa
ab:
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+J)))
	ax = br
	goto ac
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if bt&260 != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if w == 0 {
		goto j
	}
	if w&1 != 0 {
		goto as
	}
	ay = w
at:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bw == 1 {
		goto au
	}
	az = 25641160
av:
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ay + bx<<2
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	if by == 3 {
		goto j
	}
	Fn11602(m, b, aA)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	B = bs | 1
	goto f
as:
	bu = *(*int32)(unsafe.Add(a, _consts[33]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+w)))
	ay = bv
	goto at
au:
	az = 25641164
	goto av
ae:
	bB = *(*int32)(unsafe.Add(a, _consts[33]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+x)))
	aB = bC
	goto af
ag:
	aC = 25641164
	goto ah
I:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + bM
	goto J
K:
	bO = *(*int32)(unsafe.Add(a, _consts[33]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+z)))
	aF = bP
	goto L
M:
	aG = 25641164
	goto N
O:
	aJ = aI
	goto P
Q:
	bX = *(*int32)(unsafe.Add(a, _consts[18]))
	if bX != 0 {
		goto aw
	}
	aK = n
ax:
	Fn11604(m, b, aK)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto R
aw:
	aK = 0
	goto ax
S:
	*(*int32)(unsafe.Add(a, _consts[30])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto T
U:
	Fn10106(m, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto V
x:
	o = b + 48
	aN = aM
ay:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if b3 == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
o:
	aQ = aN - 1
	if aQ != 0 {
		o = o + 16
		aN = aQ
		goto ay
	}
	goto y
z:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto A
B:
	Fn11795(m, g)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = l0
	h = l1
	goto b
C:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ce&2 == 0 {
		d = l0
		h = l1
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = aT
	aV = cf
	goto D
E:
	Fn11591(m, p)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto d
F:
	cn = 25636336
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[34])) = aX
	cA = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, _consts[27])) = cA
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = co - e
	if aY == 16384 {
		goto az
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if 31 < uint32(a0) {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, _consts[36]))
	if aY == cr {
		cs = 25637460
		ct = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ct
		*(*int32)(unsafe.Add(a, _consts[35])) = a0 + 1
		*(*int32)(unsafe.Add(a, _consts[37])) = e
		goto e
	}
p:
	Fn9438(m, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto e
az:
	aZ = *(*int32)(unsafe.Add(a, _consts[38]))
	if 31 < uint32(aZ) {
		goto p
	}
	cp = 25637468
	cq = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cq
	*(*int32)(unsafe.Add(a, _consts[38])) = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	goto e
G:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	if cw == 149 {
		B = O
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = O
	a1 = 25636712
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	B = a1
	goto f
}
func Fn10986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, e, aW, c, aX, aY, P, aZ, a0, r, a1, Q, a2, R, a3, a4 int32
	var a5, h, S, s, a6, a7, t, a8, a9, ba, g, T, bb, bc, U, bd int32
	var be, u, bf, V, bg, W, bh, bi, bj, d, bk, X, Y, v, w, Z int32
	var bl, aa, bm, ab, x, ac, y, bn, ad, i, bo, bp, ae, bq, br, z int32
	var bs, af, bt, ag, bu, bv, bw, ah, bx, ai, aj, by, bz, j, ak, bA int32
	var bB, A, B, bC, al, C, am, k, l, bD, an, bE, bF, ao, D, ap int32
	var E, n, b, bG, aq, ar, as, bH, bI, bJ, at, au, av, aw, ax, bK int32
	var bL, bM, ay, bN, bO, F, bP, az, bQ, aA, bR, bS, bT, G, bU, bV int32
	var bW, aB, bX, bY, H, bZ, aC, b0, aD, b1, b2, b3, I, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, o, cc, cd, ce, cf, cg, aE, ch, ci, J, cj int32
	var aF, ck, aG, cl, cm, cn, co, aH, cp, cq, K, cr, aI, cs, aJ, ct int32
	var cu, cv, cw, cx, cy, cz, cA, aK, cB, cC, L, cD, aL, cE, aM, cF int32
	var cG, cH, cI, cJ, cK, aN, cL, cM, N, cN, aO, cO, aP, cP, cQ, cR int32
	var p, cS, cT, q, aQ, aR, aS, cU, cV, cW, cX, O, cY, aT, cZ, aU int32
	var c0, c1, f int32
	_ = bA
	aV = m.G0
	e = aV - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn10044(m, 0, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if S&6 != 0 {
		goto z
	}
	t = l0 + h
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	switch a8 {
	case 0:
		goto A
	default:
		g = t
	case 10:
		goto B
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T != 6 {
		goto C
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bk != 5 {
		goto p
	}
	X = d + 16
	Y = 8513853
	if X == Y {
		goto D
	}
	v = X
	w = Y
	Z = 5
E:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[20]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[20]))))
	if aa == ab {
		goto F
	}
	y = aa - ab
q:
	if y != 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + bn
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bo&64 != 0 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bp + 1
	ae = 262
H:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ae
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bq&6 == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bs == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bt - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11795(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
e:
	f = l1 + 28
b:
	m.G0 = e + 48
	return f
a:
	return 0
y:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = P
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aZ&6 == P {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a5
	goto b
z:
	if S == 2 {
		goto I
	}
	s = l0 + h
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if a6 != 10 {
		g = s
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	g = a7 + 8
	goto c
I:
	g = l0 + h
	goto c
B:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	g = ba + 8
	goto c
A:
	Fn10097(m, h, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = 25636024
	goto c
C:
	Fn10063(m, T)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = U
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bd&6 == U {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bf == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bg - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bj
	goto b
p:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bw&1 == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ah == 0 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	ai = *(*int32)(unsafe.Add(a, uint32(bx+ah)))
	if ai != 0 {
		goto J
	}
K:
	by = Fn9563(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	j = by
s:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak == 0 {
		goto L
	}
	A = ak
M:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	al = *(*int32)(unsafe.Add(a, uint32(B+(bC|A)<<2)))
	if al == -1 {
		goto N
	}
	C = al + B
	am = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if am == d {
		E = C
		goto t
	}
	k = C
	l = am
O:
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bD != A {
		goto h
	}
	if l == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an != bE {
		goto h
	}
	bF = Fn27942(m, l+16, d+16, an)
	a = m.M
	if bF == 0 {
		E = k
		goto t
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == -1 {
		goto P
	}
	D = ao + B
	ap = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ap != d {
		k = D
		l = ap
		goto O
	}
	E = D
t:
	n = E
u:
	if n != 0 {
		goto Q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	Fn11869(m, 0, 9030561, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cK)+8)) = aN
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cL&6 == aN {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cO = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cO - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11795(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
i:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cR
	goto b
D:
	y = 0
	goto q
R:
	y = 0
	goto q
F:
	x = 1
	ac = Z - x
	if ac != 0 {
		v = v + x
		w = w + x
		Z = ac
		goto E
	}
	goto R
G:
	ae = 6
	goto H
r:
	j = c + 132
	goto s
J:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		j = aj
		goto s
	}
	goto K
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + cT
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if aQ&65280 == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aR&15 != 8 {
		goto S
	}
	aS = 0
T:
	if aS == 0 {
		goto U
	}
	Fn11800(m, q)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
w:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cW&6 == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cY == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11795(m, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
j:
	f = l1 + 28
	goto b
L:
	bA = Fn11765(m, d)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = bB
	goto M
N:
	n = 0
	goto u
P:
	n = 0
	goto u
Q:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ar = 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if as&ar != 0 {
		goto V
	}
	if as&4 != 0 {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = Fn11567(m, bI, aq)
	a = m.M
	at = bJ
X:
	au = at
Y:
	if au == 0 {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G&2 != 0 {
		goto aa
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I&2048 == 0 {
		o = G
		goto x
	}
	if I&16 != 0 {
		o = G
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if b5 == 2 {
		goto ab
	}
ac:
	Fn10077(m, b, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b8 == 2 {
		goto ad
	}
ae:
	ca = *(*int32)(unsafe.Add(a, _consts[18]))
	if ca != 0 {
		goto af
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = cb
x:
	if o&268435456 == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if cc == 0 {
		goto d
	}
	if o&4096 != 0 {
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cd != 2 {
		goto d
	}
	ce = Fn9565(m, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != -1 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cg)+8)) = aE
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ch&6 == aE {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if cj == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = ck - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11795(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
k:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cn
	goto b
V:
	at = ar
	goto X
W:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = base.B2i32(bH == aq)
	goto Y
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av&4 != 0 {
		goto ag
	}
	aw = 8905830
ah:
	if av&1 != 0 {
		goto ai
	}
	ax = aw
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	Fn11869(m, 0, 9030427, e+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bM)+8)) = ay
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bN&6 == ay {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bP == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn11795(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
l:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bT
	goto b
ag:
	aw = 8788201
	goto ah
ai:
	ax = 8968932
	goto aj
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bU
	Fn11869(m, 0, 8401112, e+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bW)+8)) = aB
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bX&6 == aB {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bZ == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn11795(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = b3
	goto b
d:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cw != 11 {
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cy = Fn9564(m, b, d, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cA)+8)) = aK
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cB&6 == aK {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cD == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cE - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn11795(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
n:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cH
	goto b
af:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+co)+8)) = aH
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cp&6 == aH {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cr == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cs - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11795(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
o:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cv
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I | 16
	goto ac
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9 & -17
	goto ae
S:
	aS = aR & 128
	goto T
U:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cU + 1
	goto w
}
func Fn13558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, i, a2, b, r, X, a3, a4, Y, a5, c, a6, a7, a8, Z, a9 int32
	var ba, bb, l, bc, bd, E, aa, j, s, ab, be, bf, ac, bg, ad, ae int32
	var F, o, G, t, af, H, ag, ah, x, y, ai, aj, bh, ak, bi, bj int32
	var al, bk, am, an, I, p, J, u, ao, K, ap, aq, z, A, ar, as int32
	var bl, bm, bn, at, bo, L, au, bp, bq, br, bs, av, bt, N, aw, ax int32
	var bu, bv, ay, az, d, h, bw, aA, aB, bx, aC, by, bz, bA, bB, bC int32
	var bD, aD, bE, bF, bG, bH, aE, bI, aF, bJ, bK, aG, bL, bM, bN, aH int32
	var bO, B, C, aI, aJ, bP, bQ, O, aK, bR, aL, bS, bT, aM, bU, bV int32
	var P, bW, bX, bY, bZ, b0, n, D, aN, aO, aP, b1, b2, Q, b3, b4 int32
	var R, aQ, S, aR, aS, aT, q, b5, v, b6, T, aU, b7, b8, U, V int32
	var b9, ca, aV, W, cb, cc, aW, cd, ce, aX, cf, cg, ch, aY, ci, aZ int32
	var w, cj, ck, a0, cl, a1, e, f, g, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu int32
	_ = ct
	k = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == k {
		goto m
	}
	a2 = m.G0
	b = a2 - 16
	m.G0 = b
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 != 0 {
		goto n
	}
	X = r
o:
	if X == 0 {
		goto p
	}
	c = Fn14229(m, 23329300)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	ba = Fn14237(m, c, 108, 3, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if 0 < ba {
		goto r
	}
	Fn14959(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn14960(m, 8987616, 891, 8830325)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a0 = 0
	Fn14961(m, 20, 524290, a0, a0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e = 0
	f = c
	g = k
b:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, cm, 8987616, 971)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, co, 8987616, 972)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, cq, 8987616, 973)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15841(m, g, 8987616, 974)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn14230(m, f)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.G0 = b + 16
	return base.B2i32(0 < e)
m:
	return 1
h:
	a1 = 0
	e = a1
	f = a1
	g = k
	goto b
n:
	X = i
	goto o
p:
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8987616, 881, 8830325)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 20, 786690, Y, Y)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		goto h
	}
a:
	return 0
q:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8987616, 887, 8830325)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 20, 524295, Z, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto h
r:
	l = 0
	bc = Fn16135(m, c, b+4, b, b+12, b+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto s
	}
	aF = k
t:
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8987616, 905, 8830325)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aG = 0
	Fn14961(m, 20, 389, aG, aG)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	e = l
	f = c
	g = aF
	goto b
u:
	if i == 0 {
		goto i
	}
	if h == 0 {
		goto i
	}
	if d != 0 {
		goto v
	}
i:
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8987616, 805, 8419718)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 20, 786690, aH, aH)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	w = 0
d:
	e = w
	f = c
	g = h
	goto b
s:
	E = k
	aa = k
	j = k
w:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = Fn27955(m, s)
	a = m.M
	if uint32(ab) <= 14 {
		goto x
	}
	ad = 9293776
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae == 0 {
		goto y
	}
	F = s + 1
	o = ad
	G = 14
	t = ae
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if t != af {
		x = o
		y = t
		goto f
	}
	if af == 0 {
		x = o
		y = t
		goto f
	}
	if G == 0 {
		x = o
		y = t
		goto f
	}
	H = 1
	ag = o + H
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah != 0 {
		F = F + H
		o = ag
		G = G - H
		t = ah
		goto z
	}
	x = ag
	y = 0
f:
	ai = x
	aj = y
A:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = aj - bh
	if ak != 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L < 4 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	if L-4 != bp<<8|bq {
		goto j
	}
	ay = L
	az = 4
C:
	d = az + E + ay
	h = Fn15840(m, j, d, 8987616, 951)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if h == 0 {
		e = l
		f = c
		g = j
		goto b
	}
	aA = E + h
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = -805240832
	aC = 4
E:
	if aB != 0 {
		goto F
	}
G:
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, by, 8987616, 959)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, bA, 8987616, 961)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, bC, 8987616, 963)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aD = aa - 1
	bE = Fn16135(m, c, b+4, b, b+12, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		E = d
		aa = aD
		j = h
		goto w
	}
	if aD != 0 {
		goto u
	}
	aF = h
	goto t
H:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8987616, 945, 8830325)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aE = 0
	Fn14961(m, 20, 390, aE, aE)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
x:
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8987616, 913, 8830325)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 20, 392, ac, ac)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
k:
	goto H
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N < 8 {
		goto k
	}
	aw = 8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+6)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+7)))
	if N-aw != bu<<(uint(aw)%32)|bv {
		goto k
	}
	ay = N
	az = 0
	goto C
y:
	ai = ad
	aj = 0
	goto A
B:
	if uint32(ab) <= 16 {
		goto J
	}
	am = 9293792
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if an == 0 {
		goto K
	}
	I = s + 1
	p = am
	J = 16
	u = an
L:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if u != ao {
		z = p
		A = u
		goto g
	}
	if ao == 0 {
		z = p
		A = u
		goto g
	}
	if J == 0 {
		z = p
		A = u
		goto g
	}
	K = 1
	ap = p + K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq != 0 {
		I = I + K
		p = ap
		J = J - K
		u = aq
		goto L
	}
	z = ap
	A = 0
g:
	ar = z
	as = A
M:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-bl == 0 {
		goto I
	}
	Fn14959(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn14960(m, 8987616, 924, 8830325)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 20, 391, at, at)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
J:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8987616, 920, 8830325)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 20, 392, al, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
K:
	ar = am
	as = 0
	goto M
j:
	Fn14959(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn14960(m, 8987616, 937, 8830325)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = 0
	Fn14961(m, 20, 390, av, av)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
D:
	aC = 0
	goto E
F:
	base.MemoryCopy(m, aA+aC, bx, aB)
	goto G
v:
	if d < 0 {
		goto e
	}
	B = d
	C = h
N:
	if uint32(B) < 4 {
		goto e
	}
	switch B&-2 - 4 {
	case 0, 2:
		goto e
	default:
	}
	aI = 8
	aJ = B - aI
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	O = bP | bQ<<(uint(aI)%32)
	if uint32(aJ) < uint32(O) {
		goto e
	}
	aK = aJ - O
	if aK != 0 {
		B = aK
		C = O + C + 8
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+216))
	aL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if aL == 0 {
		goto O
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	P = Fn15840(m, bV, d, 8987616, 840)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if P == 0 {
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+216))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = P
	if d != 0 {
		goto Q
	}
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+216))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = d
	n = h
	D = d
S:
	if uint32(D) < 4 {
		goto c
	}
	aN = D & -2
	if aN == 4 {
		goto c
	}
	if aN == 6 {
		goto c
	}
	aO = 8
	aP = D - aO
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	Q = b1 | b2<<(uint(aO)%32)
	if uint32(aP) < uint32(Q) {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	R = 8
	aQ = b3 | b4<<(uint(R)%32)
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = int32(uint32((S^base.I32_rotr(S, int32(16)))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(S, R)
	if aR == 464 {
		goto T
	}
	W = 0
	cb = Fn13875(m, i, 2, aQ, aR, 9108, W, W, 9109, W)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto c
	}
U:
	aW = aP - Q
	if aW != 0 {
		n = n + Q + 8
		D = aW
		goto S
	}
	aZ = 1
V:
	w = aZ
	goto d
P:
	aZ = 0
	goto V
c:
	Fn14959(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn14960(m, 8987616, 853, 8419718)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aY = 0
	Fn14961(m, 20, 388, aY, aY)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	w = 0
	goto d
e:
	Fn14959(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn14960(m, 8987616, 832, 8419718)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aX = 0
	Fn14961(m, 20, 388, aX, aX)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	w = 0
	goto d
O:
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8987616, 836, 8419718)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aM = 0
	Fn14961(m, 20, 786691, aM, aM)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	w = 0
	goto d
Q:
	base.MemoryCopy(m, P, h, d)
	goto R
T:
	aS = 551
	aT = 550
	q = Fn15838(m, 12, 8974993, 544)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	v = Fn15838(m, 8, 8974993, 546)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if q == 0 {
		U = aS
		V = aT
		goto l
	}
	if v == 0 {
		U = aS
		V = aT
		goto l
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 9106
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 9107
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	aU = 1
	b7 = Fn13875(m, i, aU, aQ, 464, 9326, 9327, q, 9328, v)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		aV = aU
		goto W
	}
	U = 571
	V = 570
l:
	Fn15841(m, q, 8974993, V)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15841(m, v, 8974993, U)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aV = 0
W:
	if aV != 0 {
		goto U
	}
	goto c
	goto c
}
func Fn13705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aE, d, aF, o, U, aG, aH, V, aI, aJ, aK, aL, aM, W, aN int32
	var aO, aP, y, aQ, aR, z, aS, aT, aU, A, aV, X, aW, aX, aY, aZ int32
	var a0, Y, a1, a2, a3, a4, a5, a6, Z, a7, a8, k, a9, ba, bb, aa int32
	var bc, ab, ac, bd, p, ad, ae, af, be, ag, ah, ai, r, bf, bg, aj int32
	var bh, ak, l, B, bi, bj, C, bk, D, bl, bm, E, F, bn, bo, G int32
	var bp, al, e, n, g, bq, br, bs, H, bt, h, bu, bv, am, bw, I int32
	var an, q, f, J, ao, ap, s, K, i, aq, L, t, N, O, P, ar int32
	var as, at, u, v, Q, R, j, S, au, av, aw, ax, ay, az, aA, aB int32
	var w, T, bx, by, bz, bA, bB, aC, bC, x, bD, aD, b int32
	c = l1
	aE = m.G0
	d = aE - 528
	m.G0 = d
	if l0 != 0 {
		goto r
	}
s:
	b = -1
b:
	m.G0 = d + 528
	return b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2748))
	if uint32(o) <= uint32(l3) {
		goto u
	}
v:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8988359, 301, 8539571)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = 0
	Fn13931(m, l0, 80, 271, V, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = -1
	goto b
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF == 0 {
		goto t
	}
	goto s
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aJ == 4 {
		goto x
	}
	W = U
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = 0
	if W != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if aN == -1 {
		goto z
	}
A:
	Fn13928(m, l0, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	y = 0
	if l0 == y {
		z = y
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ != 0 {
		z = y
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = aR
f:
	if z == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aT == 6 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if A < 0 {
		b = A
		goto b
	}
	if A != 0 {
		goto c
	}
	b = -1
	goto b
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	if uint32(U+o) <= uint32(l3) {
		goto w
	}
	goto v
a:
	return 0
x:
	aK = Fn13706(m, l0, l3, 0, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
		W = aM
		goto y
	}
	b = -1
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if aO <= 0 {
		goto e
	}
	goto A
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	if X != 0 {
		goto B
	}
	k = o
C:
	if k == 0 {
		goto D
	}
E:
	if l3 == k {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if a9 <= 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+80))
	aa = m.T0[bb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 < aa {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = k
	b = aa
	goto b
B:
	if uint32(l3) < uint32(X) {
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if aW&2 == 0 {
		goto G
	}
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2764)))
	if aY == c {
		goto I
	}
h:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8988359, 263, 8763813)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Y = 0
	Fn13931(m, l0, 80, 127, Y, Y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b = -1
	goto b
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Z = Fn13698(m, l0, 1, a5, 8988359, 344)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if Z <= 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = 0
	k = a8 + o
	goto C
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2768))
	if aX != l2 {
		goto h
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = o
	b = Z
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+2768)) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0)+2764)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = 0
	goto E
i:
	b = 1
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	goto i
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ab == 0 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+768)))
	if 3 < uint32((ac-1)&255) {
		goto j
	}
	p = int32(256) << (uint(ac) % 32)
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ad == 0 {
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+768)))
	if 3 < uint32((ae-1)&255) {
		goto k
	}
	af = int32(256) << (uint(ae) % 32)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+2040))
	if uint32(af) < uint32(be) {
		r = af
		goto L
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2040))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	if uint32(ag) < uint32(ah) {
		goto M
	}
	ai = ah
N:
	r = ai
L:
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = r
	if p == 0 {
		goto l
	}
	if r == 0 {
		goto l
	}
	if uint32(r) <= uint32(p) {
		goto O
	}
l:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8988359, 391, 8539571)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aj = 0
	Fn13931(m, l0, 80, 786691, aj, aj)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b = -1
	goto b
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	p = bd
	goto K
M:
	ai = ag
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ak == 772 {
		goto P
	}
	l = ak
Q:
	B = 0
	if l0 == B {
		C = B
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi != 0 {
		C = B
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	C = bj
m:
	if C != 13 {
		e = l
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if bk != 0 {
		e = l
		goto d
	}
	D = 0
	if l0 == D {
		E = D
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		E = D
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = bm
n:
	if E&-256 != 768 {
		e = l
		goto d
	}
	F = 0
	if l0 == F {
		G = F
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn != 0 {
		G = F
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = bo
o:
	if G < 770 {
		e = l
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bp != 0 {
		goto R
	}
	al = 769
S:
	e = al
d:
	n = k
	g = l3 - k
T:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	H = m.T0[bs].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bq, c, g, p, d+524)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+524))
	if uint32(p) < uint32(h) {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2048))
	if uint32(H) < uint32(I) {
		goto V
	}
	an = I
W:
	if I != 0 {
		goto X
	}
	q = H
Y:
	if 32 <= uint32(q) {
		goto Z
	}
	f = q
aa:
	J = base.I32_div_u_s(g, f)
	if uint32(h) <= uint32(J) {
		goto ab
	}
	N = l2 + n
	O = 0
	P = g - J*f
	ar = J + base.B2i32(P != O)
	if q == 1 {
		goto ac
	}
	as = 1
	at = 0
	u = ar
	v = at
	Q = O
	R = at
ad:
	j = d + R
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c)
	S = u - base.B2i32(v == P-as)
	*(*int32)(unsafe.Add(a, uint32(j+28))) = S
	au = u + Q
	*(*int32)(unsafe.Add(a, uint32(j+24))) = N + au
	*(*int32)(unsafe.Add(a, uint32(j+20))) = e
	*(*uint8)(unsafe.Add(a, uint32(j+16))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = u
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Q + N
	*(*int32)(unsafe.Add(a, uint32(j+4))) = e
	av = S - base.B2i32(v == P-2)
	aw = au + S
	ax = v + 2
	ay = R + 32
	if f<<4&-32 != ay {
		u = av
		v = ax
		Q = aw
		R = ay
		goto ad
	}
	if f&as == 0 {
		T = g
		goto p
	}
	az = av
	aA = ax
	aB = aw
ae:
	w = d + aA<<4
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aB + N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(c)
	T = g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+24))
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, bx, d, f)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aC = Fn13698(m, l0, 1, bA, 8988359, 471)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aC <= 0 {
		goto af
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	if x != g {
		goto ag
	}
	aD = g
ah:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD + n
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = 0
	goto i
P:
	l = 771
	goto Q
R:
	al = l
	goto S
U:
	Fn14959(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn14960(m, 8988359, 430, 8539571)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	am = 0
	Fn13931(m, l0, 80, 786691, am, am)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b = -1
	goto b
V:
	an = H
	goto W
X:
	q = an
	goto Y
Z:
	f = 32
	goto aa
ab:
	ao = l2 + n
	if q != 1 {
		goto ai
	}
	L = 0
aj:
	t = d + L<<4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ao + h*L
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c)
ak:
	T = h * f
	goto p
ai:
	ap = 1
	s = ao
	K = 0
al:
	i = d + K
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(i+28))) = h
	*(*int32)(unsafe.Add(a, uint32(i+24))) = s + h
	*(*int32)(unsafe.Add(a, uint32(i+20))) = e
	*(*uint8)(unsafe.Add(a, uint32(i+16))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(i+12))) = h
	*(*int32)(unsafe.Add(a, uint32(i+8))) = s
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	aq = K + 32
	if f<<4&-32 != aq {
		s = s + h<<(uint(ap)%32)
		K = aq
		goto al
	}
	if f&ap == 0 {
		goto ak
	}
	L = f & -2
	goto aj
ac:
	az = ar
	aA = 0
	aB = O
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = n
	b = aC
	goto b
q:
	n = x + n
	g = g - x
	goto T
ag:
	if c != 23 {
		goto q
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if bD&1 == 0 {
		goto q
	}
	aD = x
	goto ah
}
func Fn16407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var bE, c, p, q, b, bF, bG, bH, ak, bI, al, d, f, bJ, e, bK int32
	var N, am, an, r, ao, s, ap, aq, ar, bL, as, O, at, au, P, bM int32
	var av, aw, ax, ay, az, Q, aA, aB, aC, bN, aD, aE, R, aF, t, aG int32
	var bO, bP, aH, aI, u, i, bQ, v, aJ, bR, bS, aK, bT, aL, bU, bV int32
	var aM, bW, aN, bX, bY, aO, bZ, aP, b0, b1, S, T, aQ, w, U, b2 int32
	var b3, b4, V, aR, aS, b5, b6, aT, aU, aV, x, j, b7, y, aW, b8 int32
	var b9, aX, ca, aY, cb, cc, aZ, cd, a0, ce, cf, a1, cg, a2, ch, ci int32
	var W, X, a3, z, Y, cj, ck, cl, Z, a4, aa, cm, cn, h, A, a5 int32
	var a6, co, a7, cp, a8, cq, cr, ab, ac, ad, a9, cs, ct, ba, bb, bc int32
	var B, ae, bd, be, bf, C, cu, D, bg, E, bh, bi, cv, bj, bk, bl int32
	var bm, bn, F, G, af, bo, bp, H, bq, cw, br, bs, bt, k, bu, I int32
	var bv, J, bw, cx, cy, cz, bx, by, ag, K, ah, ai, bz, cA, cB, aj int32
	var bA, cC, L, bB, cD, cE, bC, cF, cG, g, l, n, cH, cI, cJ, bD int32
	var o int32
	_ = cu
	bE = m.G0
	c = bE - 144
	m.G0 = c
	p = -1
	if l7 != 0 {
		goto g
	}
	q = 23438188
h:
	b = Fn15111(m, q)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l1 <= 0 {
		o = p
		goto b
	}
	if l3 <= 0 {
		o = p
		goto b
	}
	if b <= 0 {
		o = p
		goto b
	}
	if l3 <= l4 {
		goto i
	}
j:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8978767, 222, 9200481)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 4, 121, ak, ak)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	o = p
b:
	m.G0 = c + 144
	return o
g:
	q = l7
	goto h
a:
	return 0
k:
	al = b ^ -1
	d = l4 + al
	f = Fn15838(m, d, 8978767, 227)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	e = Fn15838(m, l4, 8978767, 231)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if l8 != 0 {
		goto l
	}
	N = q
m:
	am = l2 + l3
	if l4 == 1 {
		goto n
	}
	an = l4 & -2
	r = l3
	ao = am
	s = l4 + e - 2
o:
	ap = 0
	aq = base.B2i32(r != ap)
	ar = ao - aq
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if r != 0 {
		goto p
	}
	as = ap
q:
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(as)
	O = r - aq
	at = 0
	au = base.B2i32(O != at)
	P = ar - au
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if O != 0 {
		goto r
	}
	av = at
s:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(av)
	aw = O - au
	ax = 2
	ay = s - ax
	az = an - ax
	if az != 0 {
		an = az
		r = aw
		ao = P
		s = ay
		goto o
	}
	if l4&1 == 0 {
		goto t
	}
	Q = aw
	aA = P
	aB = ay + 2
u:
	aC = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aA-base.B2i32(Q != aC)))))
	if Q != 0 {
		goto v
	}
	aD = aC
w:
	*(*uint8)(unsafe.Add(a, uint32(aB-1))) = uint8(aD)
t:
	aE = -1
	R = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF != 0 {
		goto x
	}
	t = aE
y:
	aG = b + e
	bO = Fn16406(m, c - -64, b, aG+1, d, N)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		g = t
		l = e
		n = aE
		goto c
	}
	aH = 3
	aI = b & aH
	if uint32(aH) <= uint32(b-1) {
		goto z
	}
	T = R
A:
	aQ = aI
	w = c - -64 + T
	U = T + e + 1
B:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b4 = b2 ^ b3
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(b4)
	V = 1
	aR = aQ - V
	if aR != 0 {
		aQ = aR
		w = w + V
		U = U + V
		goto B
	}
C:
	aS = -1
	b5 = Fn16406(m, f, d, c - -64, b, N)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		g = t
		l = e
		n = aS
		goto c
	}
	if d <= 0 {
		goto e
	}
	aT = 3
	aU = d & aT
	aV = 0
	if uint32(aT) <= uint32(l4-b-2) {
		goto D
	}
	X = aV
E:
	a3 = aU
	z = X + f
	Y = X + b + e + 1
F:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cl = cj ^ ck
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cl)
	Z = 1
	a4 = a3 - Z
	if a4 != 0 {
		a3 = a4
		z = z + Z
		Y = Y + Z
		goto F
	}
e:
	aa = 0
	cm = Fn15032(m, l5, l6, c, aa, q)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		g = t
		l = e
		n = aS
		goto c
	}
	h = 0
	if b == h {
		goto G
	}
	if b != 1 {
		goto H
	}
	ad = h
	a9 = h
I:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f+ad))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	ba = a9 | (cs ^ ct)
J:
	bb = ba
K:
	bc = h - base.B2i32(bb|aF == 0)
	if d <= b {
		goto L
	}
	B = b
	ae = 0
	bd = b<<1 ^ -1 + l4
	be = bc
	bf = aa
M:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+f))))
	cu = base.B2i32(C == 1)
	if C == 1 {
		goto N
	}
	D = 0
O:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = D
	bg = -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = D ^ bg
	if C == 1 {
		goto P
	}
	E = ae
Q:
	if C != 0 {
		goto R
	}
	bh = -1
S:
	bi = bh & be
	cv = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bj = cv&bf | B&D
	bk = 1
	bl = bd - bk
	if bl != 0 {
		B = B + bk
		ae = E
		bd = bl
		be = bi
		bf = bj
		goto M
	}
	bm = E
	bn = bi
	F = bj
T:
	G = d + al
	af = (G - l1) & (b - d) >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = af
	bo = -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = af ^ bo
	bp = 0
	H = d + (F ^ bo)
	if bp <= l1-H|H {
		goto U
	}
	bq = bp
V:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	br = cw&l1 | af&G
	if 2 <= G {
		goto W
	}
X:
	ag = bn & bq
	if 0 < br {
		goto Y
	}
f:
	Fn14959(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn14960(m, 8978767, 332, 9200481)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bC = 0
	Fn14961(m, 4, 121, bC, bC)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn14958(m, ag&1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	g = ag
	l = e
	n = H
c:
	Fn15844(m, c - -64, 64)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15843(m, f, d, 8978767, 337)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn15843(m, l, l4, 8978767, 338)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	bD = g ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bD
	o = bD | g&n
	goto b
i:
	if uint32(b<<1+2) <= uint32(l4) {
		goto k
	}
	goto j
d:
	g = 0
	l = 0
	n = -1
	goto c
l:
	N = l8
	goto m
n:
	Q = l3
	aA = am
	aB = l4 + e
	goto u
p:
	as = bL
	goto q
r:
	av = bM
	goto s
v:
	aD = bN
	goto w
x:
	t = R
	goto y
z:
	u = R
Z:
	i = c - -64 + u
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = u + e
	aJ = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v+aJ))))
	bS = bQ ^ bR
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bS)
	aK = i + aJ
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = 2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(v+aL))))
	bV = bT ^ bU
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bV)
	aM = i + aL
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = 3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(v+aN))))
	bY = bW ^ bX
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bY)
	aO = i + aN
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aP))))
	b1 = bZ ^ b0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(b1)
	S = u + aP
	if b&2147483644 != S {
		u = S
		goto Z
	}
	if aI == 0 {
		goto C
	}
	T = S
	goto A
D:
	x = aV
aa:
	j = x + f
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = x + aG
	aW = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+aW))))
	b9 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b9)
	aX = j + aW
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = 2
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(y+aY))))
	cc = ca ^ cb
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cc)
	aZ = j + aY
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = 3
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(y+a0))))
	cf = cd ^ ce
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cf)
	a1 = j + a0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = 4
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(y+a2))))
	ci = cg ^ ch
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(ci)
	W = x + a2
	if d&2147483644 != W {
		x = W
		goto aa
	}
	if aU == 0 {
		goto e
	}
	X = W
	goto E
G:
	bb = 0
	goto K
H:
	A = h
	a5 = h
ab:
	a6 = f + A
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = c + A
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	a8 = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a8))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a8))))
	ab = a5 | (co ^ cp) | (cq ^ cr)
	ac = A + 2
	if b&-2 != ac {
		A = ac
		a5 = ab
		goto ab
	}
	if b&1 == 0 {
		ba = ab
		goto J
	}
	ad = ac
	a9 = ab
	goto I
L:
	bm = 0
	bn = bc
	F = aa
	goto T
N:
	D = ae ^ -1
	goto O
P:
	E = bg
	goto Q
R:
	bh = E
	goto S
U:
	bq = bm
	goto V
W:
	bs = 1
	bt = b + bs
	k = bs
ac:
	bu = d - k
	if bt < bu {
		goto ad
	}
ae:
	by = k << 1
	if by < G {
		k = by
		goto ac
	}
	goto X
ad:
	if k&(F-b) != 0 {
		goto af
	}
	I = 0
ag:
	bv = I ^ -1
	J = bt
ah:
	bw = J + f
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(J+(k+f)))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bv
	cz = cx&bv | cy&I
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cz)
	bx = J + 1
	if bx < bu {
		J = bx
		goto ah
	}
	goto ae
af:
	I = 255
	goto ag
Y:
	K = l0
	ah = b + f + 1
	ai = b + F - l4 + 2
	bz = br
ai:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aj = (ai | H) >> 31 & (ag & 255)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aj
	bA = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bA
	cC = cA&bA | aj&cB
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cC)
	L = 1
	bB = bz - L
	if bB != 0 {
		K = K + L
		ah = ah + L
		ai = ai + L
		bz = bB
		goto ai
	}
	goto f
	goto f
}
func Fn16938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, Z, b3, I, b4, b5, b6, b7, b8, b9, ca, aa, cb, aM, cc, aN int32
	var aO, cd, ce, i, aP, aQ, aR, cf, aS, ab, J, K, cg, ch, ci, r int32
	var cj, ck, cl, aT, aU, cm, aV, s, ac, L, cn, co, cp, n, cq, cr int32
	var cs, ct, cu, cv, aW, aX, cw, aY, cx, cy, aZ, cz, a0, t, ad, N int32
	var cA, cB, cC, o, cD, cE, cF, cG, cH, cI, a1, a2, cJ, a3, f, ae int32
	var af, cK, ag, a4, cL, a5, u, ah, O, cM, cN, cO, c, cP, ai, cQ int32
	var a6, v, aj, P, cR, cS, cT, w, cU, cV, cW, cX, a7, a8, cY, a9 int32
	var ba, ak, cZ, bb, c0, bc, x, al, Q, c1, c2, c3, y, c4, bd, be int32
	var c5, bf, bg, c6, bh, c7, bi, c8, c9, da, bj, k, g, h, db, dc int32
	var dd, bk, bl, bm, l, de, bn, z, R, df, dg, dh, A, di, dj, dk int32
	var dl, bo, dm, bp, bq, dn, br, B, am, S, do, dp, dq, d, bs, dr int32
	var bt, C, an, T, ds, dt, du, e, bu, dv, bv, ao, ap, aq, dw, bw int32
	var dx, dy, bx, dz, dA, ar, as, at, D, U, au, dB, by, dC, dD, bz int32
	var dE, dF, V, W, X, av, dG, bA, dH, dI, bB, dJ, dK, aw, ax, ay int32
	var bC, bD, az, dL, bE, dM, dN, dO, bF, aA, E, F, aB, bG, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, G, aC, aD, aE, aF, dY, bH, dZ, d0 int32
	var bI, d1, d2, aG, d3, d4, d5, d6, aH, aI, aJ, d7, bJ, d8, d9, bK int32
	var ea, eb, aK, bL, bM, aL, ec, bN, ed, ee, ef, bO, bP, p, b, bQ int32
	var bR, eg, bS, bT, bU, eh, bV, bW, ei, ej, ek, el, H, em, en, bX int32
	var bY, eo, bZ, b0, ep, Y, b1, b2, j int32
	q = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if Z&2 != 0 {
		j = q
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	if b3 != 0 {
		j = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+21)))
	if b5&16 == 0 {
		goto F
	}
	if Z&64 == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if b6&(I^-1) == 0 {
		j = q
		goto c
	}
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b9 = Fn16823(m, b7, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto G
	}
	aM = 32
H:
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	aN = 256
	aO = int32(uint32(cc)>>1)&aN | aM ^ aN
	cd = Fn16916(m, l0, l3, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto I
	}
	i = aO
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aR == 0 {
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cf
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	J = aQ + base.B2i32(aQ != aS-1)
	K = 0
	if ab == K {
		r = K
		goto k
	}
	if J < 0 {
		r = K
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cg <= J {
		r = K
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+J<<2)))
	r = ci
k:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	ck = Fn16722(m, r, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto w
	}
	if i&32 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	f = i | 28
f:
	ae = 0
	if f&4 == ae {
		j = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if af&16 != 0 {
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+132)))
	if cK&16 != 0 {
		goto M
	}
	if af&8 != 0 {
		goto d
	}
N:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if a4 == 0 {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cL
P:
	if 0 < a5 {
		goto Q
	}
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	if b0 != 0 {
		goto S
	}
	if f&32 != 0 {
		Y = ag
		goto l
	}
d:
	b1 = I
	b2 = f
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b1
	j = b2
c:
	return j
F:
	if Z&96 == 0 {
		goto v
	}
	j = q
	goto c
a:
	return 0
G:
	aa = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+84)))
	if cb&32 == aa {
		j = aa
		goto c
	}
	aM = aa
	goto H
I:
	i = aO | 64
	goto J
K:
	aS = -1
	goto L
w:
	aT = J + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aU == 0 {
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cm
V:
	if aT < aV {
		goto W
	}
X:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+21)))
	if cy&16 == 0 {
		f = i
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aZ == 0 {
		goto Y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cz
Z:
	if a0 <= 0 {
		f = i
		goto f
	}
	t = 0
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = 0
	if ad == N {
		o = N
		goto m
	}
	if t < 0 {
		o = N
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cA <= t {
		o = N
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+t<<2)))
	o = cC
m:
	cD = *(*int32)(unsafe.Add(a, uint32(o)+40))
	cE = Fn16823(m, cD, aP)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	cH = Fn16722(m, o, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	f = i | 4
	goto f
U:
	aV = -1
	goto V
W:
	s = aT
ab:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = 0
	if ac == L {
		n = L
		goto n
	}
	if s < 0 {
		n = L
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cn <= s {
		n = L
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co+s<<2)))
	n = cp
n:
	cq = *(*int32)(unsafe.Add(a, uint32(n)+40))
	cr = Fn16823(m, cq, aP)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto ac
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	cu = Fn16722(m, n, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		f = i | 12
		goto f
	}
ac:
	aW = s + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aX == 0 {
		goto ad
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cw
ae:
	if aW < aY {
		s = aW
		goto ab
	}
	goto X
ad:
	aY = -1
	goto ae
Y:
	a0 = -1
	goto Z
af:
	f = i
	goto f
x:
	a1 = t + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 == 0 {
		goto ag
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cJ
ah:
	if a1 < a3 {
		t = a1
		goto aa
	}
	goto af
ag:
	a3 = -1
	goto ah
l:
	if Y&(I^-1) == 0 {
		j = ae
		goto c
	}
	b1 = I | Y
	b2 = f | 128
	goto T
M:
	if af&4 == 0 {
		goto N
	}
	goto d
O:
	a5 = -1
	goto P
Q:
	u = q
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	O = 0
	if ah == O {
		c = O
		goto o
	}
	if u < 0 {
		c = O
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cM <= u {
		c = O
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+u<<2)))
	c = cO
o:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != 0 {
		goto aj
	}
	if f&32 == 0 {
		goto g
	}
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	if ba == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cZ == 1 {
		goto am
	}
	bj = ba
	k = ak
	g = 0
an:
	if k == 0 {
		H = g
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	if h == 0 {
		H = g
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if db == 1 {
		goto ao
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if dd != 1 {
		goto ap
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bk == 0 {
		goto e
	}
	bl = k
	bm = bk
aq:
	l = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if l == 0 {
		goto ar
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = de
as:
	if bn <= 0 {
		goto e
	}
	z = 0
at:
	R = 0
	if l == R {
		A = R
		goto q
	}
	if z < 0 {
		A = R
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if df <= z {
		A = R
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+z<<2)))
	A = dh
q:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if di == 4 {
		goto au
	}
av:
	bo = z + 1
	if l == 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = dm
ax:
	if bo < bp {
		z = bo
		goto at
	}
e:
	Fn16987(m, g)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
g:
	bX = u + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bY == 0 {
		goto ay
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = eo
az:
	if bX < bZ {
		u = bX
		goto ai
	}
	goto R
aj:
	if ai == 0 {
		goto aA
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	a6 = cQ
aB:
	if a6 <= 0 {
		goto g
	}
	v = 0
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 0
	if aj == P {
		w = P
		goto r
	}
	if v < 0 {
		w = P
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cR <= v {
		w = P
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+v<<2)))
	w = cT
r:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if cU == 4 {
		goto aD
	}
aE:
	a7 = v + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 0 {
		goto aF
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cY
aG:
	if a7 < a9 {
		v = a7
		goto aC
	}
	goto g
aA:
	a6 = -1
	goto aB
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cW = Fn16823(m, cV, cP)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto ak
	}
	goto aE
aF:
	a9 = -1
	goto aG
p:
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = en & ag
	goto l
h:
	Fn16987(m, H)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto p
al:
	H = 0
	goto h
am:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb == 0 {
		goto aH
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = c0
aI:
	if bc <= 0 {
		goto y
	}
	x = 0
aJ:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 0
	if al == Q {
		y = Q
		goto s
	}
	if x < 0 {
		y = Q
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c1 <= x {
		y = Q
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+x<<2)))
	y = c3
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c4 != 4 {
		goto aK
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bg != 0 {
		bh = bg
		goto aL
	}
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	bh = c6
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = Fn16593(m, c7, bh)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if bi == 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	bj = da
	k = c9
	g = bi
	goto an
aH:
	bc = -1
	goto aI
aK:
	bd = x + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be == 0 {
		goto aM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = c5
aN:
	if bd < bf {
		x = bd
		goto aJ
	}
	goto y
aM:
	bf = -1
	goto aN
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bW == 0 {
		goto e
	}
	ei = Fn16823(m, g, bW)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn16987(m, g)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ei != 0 {
		goto g
	}
	goto p
ap:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bq == 0 {
		goto aP
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dn
aQ:
	if br <= 0 {
		goto e
	}
	B = 0
aR:
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = 0
	if am == S {
		d = S
		goto t
	}
	if B < 0 {
		d = S
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if do <= B {
		d = S
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+B<<2)))
	d = dq
t:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bs == 0 {
		goto aS
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dr
aT:
	if 0 < bt {
		goto aU
	}
aV:
	bT = B + 1
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bU == 0 {
		goto aW
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = eh
aX:
	if bT < bV {
		B = bT
		goto aR
	}
	goto e
ao:
	if g == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if dc == 1 {
		goto aO
	}
	bl = h
	bm = g
	goto aq
ar:
	bn = -1
	goto as
au:
	dj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dk = Fn16823(m, bm, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		H = g
		goto h
	}
	goto av
aw:
	bp = -1
	goto ax
aP:
	br = -1
	goto aQ
aS:
	bt = -1
	goto aT
aU:
	C = 0
aY:
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = 0
	if an == T {
		e = T
		goto u
	}
	if C < 0 {
		e = T
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if ds <= C {
		e = T
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt+C<<2)))
	e = du
u:
	if d == 0 {
		b = -1
		goto b
	}
	if e == 0 {
		b = -1
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu != dv {
		b = -1
		goto b
	}
	bv = -1
	switch bu {
	case 0:
		goto aZ
	case 1, 2, 6:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 7:
		goto a4
	case 8:
		goto a5
	default:
		p = bv
	}
i:
	b = p
b:
	if b == 0 {
		H = g
		goto h
	}
	bQ = C + 1
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bR == 0 {
		goto a6
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eg
a7:
	if bQ < bS {
		C = bQ
		goto aY
	}
	goto aV
a5:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = aL - ec
	if bN != 0 {
		goto a8
	}
	if aL == 0 {
		goto a9
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	ef = Fn27942(m, ed, ee, aL)
	a = m.M
	bO = ef
ba:
	bP = bO
bb:
	p = bP
	goto i
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	bJ = aJ - d7
	if bJ != 0 {
		aK = bJ
		goto z
	}
	if aJ != 0 {
		goto bc
	}
bd:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = ea - eb
z:
	b = aK
	goto b
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = Fn16823(m, d3, d4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b = d5
	goto b
a0:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	dY = *(*int32)(unsafe.Add(a, uint32(aE)))
	bH = aF - dY
	if bH != 0 {
		aG = bH
		goto A
	}
	if aF != 0 {
		goto be
	}
bf:
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = d1 - d2
A:
	b = aG
	goto b
aZ:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax == 0 {
		b = -1
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay == 0 {
		p = bv
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = az - dL
	if bE != 0 {
		goto bg
	}
	if az == 0 {
		goto bh
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	dO = Fn27942(m, dM, dN, az)
	a = m.M
	bF = dO
bi:
	aA = bF
bj:
	if aA != 0 {
		p = aA
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aB = -1
	if E == 0 {
		G = aB
		goto j
	}
	if F == 0 {
		G = aB
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if bG != dP {
		G = aB
		goto j
	}
	switch bG - 1 {
	case 0:
		goto bk
	default:
	case 4:
		G = 0
		goto j
	case 5:
		goto bl
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dX = Fn14088(m, dV, dW)
	a = m.M
	G = dX
j:
	aC = G
B:
	b = aC
	goto b
a3:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as == 0 {
		b = -1
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at == 0 {
		b = -1
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	U = *(*int32)(unsafe.Add(a, uint32(as)))
	if U == 0 {
		goto bm
	}
	if D == 0 {
		b = 1
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	by = au - dB
	if by != 0 {
		V = by
		goto C
	}
	if au != 0 {
		goto bn
	}
bo:
	dE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = dE - dF
C:
	if V != 0 {
		p = V
		goto i
	}
bp:
	W = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if W == 0 {
		b = -1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if X == 0 {
		p = -1
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	bA = av - dG
	if bA != 0 {
		aw = bA
		goto D
	}
	if av != 0 {
		goto bq
	}
br:
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aw = dJ - dK
D:
	b = aw
	goto b
a1:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	bw = aq - dw
	if bw != 0 {
		ar = bw
		goto E
	}
	if aq != 0 {
		goto bs
	}
bt:
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ar = dz - dA
E:
	b = ar
	goto b
bs:
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bx = Fn27942(m, dx, dy, aq)
	a = m.M
	if bx != 0 {
		ar = bx
		goto E
	}
	goto bt
bm:
	if D == 0 {
		goto bp
	}
	b = -1
	goto b
bn:
	dC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bz = Fn27942(m, dC, dD, au)
	a = m.M
	if bz != 0 {
		V = bz
		goto C
	}
	goto bo
bq:
	dH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bB = Fn27942(m, dH, dI, av)
	a = m.M
	if bB != 0 {
		aw = bB
		goto D
	}
	goto br
bg:
	bF = bE
	goto bi
bh:
	aA = 0
	goto bj
bk:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aC = dT - dU
	goto B
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dS = Fn16085(m, dQ, dR)
	a = m.M
	aC = dS
	goto B
be:
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bI = Fn27942(m, dZ, d0, aF)
	a = m.M
	if bI != 0 {
		aG = bI
		goto A
	}
	goto bf
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bK = Fn27942(m, d8, d9, aJ)
	a = m.M
	if bK != 0 {
		aK = bK
		goto z
	}
	goto bd
a8:
	bO = bN
	goto ba
a9:
	bP = 0
	goto bb
a6:
	bS = -1
	goto a7
aW:
	bV = -1
	goto aX
ay:
	bZ = -1
	goto az
S:
	if f&32 == 0 {
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ep == 0 {
		Y = ag
		goto l
	}
	goto d
	goto d
}
func Fn19908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, aV, b, ap, aq, I, ar, aW, aX, aY, aZ, as, R, a0, at, a1 int32
	var au, J, K, c, u, S, T, C, a2, a3, a4, v, L, a5, U, V int32
	var a6, a7, av, j, w, W, aw, N, X, Y, ax, a8, ay, a9, az, aA int32
	var ba, aB, bb, aC, aD, aE, bc, bd, be, aF, D, bf, bg, bh, bi, aG int32
	var bj, aH, bk, aI, aJ, E, bl, aK, aL, aM, O, Z, aa, bm, bn, P int32
	var bo, bp, bq, br, ab, bs, aN, ac, ad, aO, aP, x, d, bt, bu, bv int32
	var y, bw, bx, aQ, aR, l, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, z, n, ae, bS, af, ag int32
	var ah, ai, aj, aS, o, p, k, q, r, s, bT, bU, bV, bW, e, F int32
	var f, G, H, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, h, g, i, t, ce, aT, Q, cf, ak, cg, ch, al int32
	var am, ci, an, cj, aU, A, B int32
	_, _, _, _, _, _ = bp, bL, bN, bU, b8, ca
	ao = 0
	aV = m.G0
	b = aV - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	if l0 == ao {
		goto s
	}
	ap = 8891348
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch aq - 109 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8:
		I = ap
		goto g
	case 9:
		goto u
	default:
	}
	if aq != 186 {
		I = ap
		goto g
	}
t:
	I = 8921611
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ar = 21
	Fn19851(m, ar, 8598610, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 142342
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796037
	Fn19851(m, 21, 9005116, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	A = ar
	B = b
b:
	m.G0 = B + 32
	return A
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if aY != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
w:
	if l1 != 0 {
		goto x
	}
	as = 9355702
y:
	R = as
z:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a0 == 0 {
		goto A
	}
	at = Fn19904(m, l0, R, -1, 128, 0, b+24, b+28)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if at != 0 {
		ae = at
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if au != 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = bR
	n = 0
c:
	if n == 0 {
		R = z
		goto z
	}
	ae = n
i:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = l0
	ag = l4
	ah = bS
	ai = b
	aj = ae
C:
	aS = 0
	if ah == aS {
		h = af
		g = ag
		i = ai
		t = aj
		goto d
	}
	o = af
	p = ag
	k = ah
	q = aS
	r = ai
	s = aj
e:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+151)))
	if bT != 0 {
		goto D
	}
E:
	Fn19854(m, k)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if q == 0 {
		h = o
		g = p
		i = r
		t = s
		goto d
	}
	e = o
	F = p
	f = q
	G = r
	H = s
F:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(bX) <= uint32(f) {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(bY) <= uint32(f) {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(f) < uint32(b0) {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = f
	h = e
	g = F
	i = G
	t = H
d:
	if t != 0 {
		goto k
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ce != 0 {
		goto k
	}
	aT = 0
	if g != 0 {
		aU = aT
		goto l
	}
	A = aT
	B = i
	goto b
s:
	I = 9081039
	goto g
a:
	return 0
v:
	Fn19925(m, l0, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto w
x:
	as = l1
	goto y
A:
	ae = 0
	goto i
B:
	J = 0
	K = J
	c = au
	u = J
	S = J
	T = J
H:
	C = Fn19905(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l2 == 0 {
		aN = K
		ac = c
		ad = u
		aO = S
		aP = T
		goto m
	}
	if C != 100 {
		goto I
	}
	if K != 0 {
		j = u
		w = S
		goto J
	}
K:
	if c != 0 {
		goto L
	}
	v = 0
M:
	L = Fn19876(m, l0, base.I64_extend_i32_u(v<<3|4))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if L == 0 {
		af = l0
		ag = l4
		ah = c
		ai = b
		aj = C
		goto C
	}
	if v != 0 {
		goto N
	}
O:
	if C != 100 {
		O = L
		Z = v
		aa = T
		goto n
	}
	j = L
	w = v
J:
	W = j + w<<2
	if w <= 0 {
		goto P
	}
	aw = 0
	N = aw
	X = W
	Y = aw
Q:
	ax = Fn19927(m, c, N)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	if c == 0 {
		goto h
	}
	if ax != 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ay == 0 {
		goto o
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if uint32(a9) <= uint32(N) {
		goto o
	}
	aB = ay + Y
R:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aD == 0 {
		goto S
	}
T:
	bd = Fn19916(m, aC, aD)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aF = bd
U:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
	if int64(1)<<(uint(base.I64_extend_i32_u(bb&63))%64)&-6148914691236517206 != 0 {
		goto h
	}
	D = 100
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bf != 0 {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bg != 0 {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < bi {
		goto V
	}
W:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(aG)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = bj + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aH == aG {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	Fn19917(m, aH, 8397341, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+168))
	if aJ == 0 {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	E = aJ
X:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 7
	bl = *(*int32)(unsafe.Add(a, uint32(E)+40))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = bl + 1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+168))
	if aK != 0 {
		E = aK
		goto X
	}
	o = l0
	p = l4
	k = c
	q = j
	r = b
	s = D
	goto e
Y:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(x)+151)))
	if bt != 0 {
		goto Z
	}
	y = 0
aa:
	Fn19854(m, x)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = bx - 1
ab:
	aR = 1
	l = aQ + aR
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[41]))))
	if bz&aR != 0 {
		aQ = l
		goto ab
	}
	if d == 0 {
		z = l
		n = y
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bA) <= uint32(d) {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bB) <= uint32(d) {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(bD) {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
	z = l
	n = y
	goto c
f:
	goto Y
m:
	if C == 100 {
		K = aN
		c = ac
		u = ad
		S = aO
		T = aP
		goto H
	}
	x = ac
	d = ad
	goto f
n:
	bm = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, Z, aa, O)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bm == 0 {
		aN = 1
		ac = P
		ad = O
		aO = Z
		aP = aa
		goto m
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(P)+151)))
	if bo != 0 {
		goto ad
	}
ae:
	Fn19854(m, P)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn19925(m, l0, ab)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = l0
	F = l4
	f = O
	G = b
	H = ab
	goto F
I:
	if C != 101 {
		x = c
		d = u
		goto f
	}
	if K != 0 {
		x = c
		d = u
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a3&1 != 0 {
		goto K
	}
	x = c
	d = u
	goto f
L:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	v = a4
	goto M
N:
	U = 0
	V = L
af:
	a6 = Fn19926(m, c, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	av = U + 1
	if v != av {
		U = av
		V = V + 4
		goto af
	}
	goto O
P:
	aM = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(W+aM<<2))) = 0
	O = j
	Z = w
	aa = W
	goto n
ah:
	aM = w
	goto ag
h:
	aL = N + 1
	if w != aL {
		N = aL
		X = X + 4
		Y = Y + 40
		goto Q
	}
	goto ah
o:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = 25
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = aA
	Fn19925(m, az, aA)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aB = 23766712
	goto R
S:
	aE = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if bc == aE {
		aF = aE
		goto U
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto W
ad:
	bp = Fn19915(m, P)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ae
Z:
	bu = Fn19915(m, x)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	y = bu
	goto aa
p:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bF != 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, _consts[42]))
	if bH != 0 {
		goto aj
	}
ak:
	bP = *(*int32)(unsafe.Add(a, _consts[43]))
	m.T0[bP].(func(*base.Module, int32))(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	z = l
	n = y
	goto c
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	z = l
	n = y
	goto c
ai:
	Fn19856(m, l0, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	z = l
	n = y
	goto c
aj:
	bI = *(*int32)(unsafe.Add(a, _consts[44]))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = 25702016
	bM = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bM - bJ
	bN = 25702052
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = bO - 1
	goto ak
D:
	bU = Fn19915(m, k)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto E
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if b2 != 0 {
		goto al
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[42]))
	if b4 != 0 {
		goto am
	}
an:
	cc = *(*int32)(unsafe.Add(a, _consts[43]))
	m.T0[cc].(func(*base.Module, int32))(m, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	h = e
	g = F
	i = G
	t = H
	goto d
G:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = f
	h = e
	g = F
	i = G
	t = H
	goto d
al:
	Fn19856(m, e, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	h = e
	g = F
	i = G
	t = H
	goto d
am:
	b5 = *(*int32)(unsafe.Add(a, _consts[44]))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 25702016
	b9 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = b9 - b6
	ca = 25702052
	cb = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = cb - 1
	goto an
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	A = aU
	B = i
	goto b
k:
	Q = Fn19916(m, h, t)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	if Q == 0 {
		goto q
	}
	ak = Fn19928(m, h)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if ak == 0 {
		goto r
	}
	ch = Fn27955(m, ak)
	a = m.M
	al = ch + 1
	am = Fn19863(m, base.I64_extend_i32_u(al))
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	if al != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	A = Q
	B = i
	goto b
q:
	if g == 0 {
		A = Q
		B = i
		goto b
	}
	aU = Q
	goto l
r:
	an = 7
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Fn19925(m, h, an)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	A = an
	B = i
	goto b
ao:
	base.MemoryCopy(m, am, ak, al)
	goto ap
}
func Fn20135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, ae, b, s, c, t, A, B, u, af, ag, C, ah, j, D int32
	var ai, aj, ak, al, E, am, F, an, ao, ap, aq, ar, G, H, v, I int32
	var J, as, at, au, av, w, aw, k, ax, ay, az, K, aA, L, aB, aC int32
	var aD, aE, aF, N, l, O, f, g, h, i, aG, P, aH, n, aI, aJ int32
	var aK, Q, aL, R, aM, aN, aO, aP, aQ, o, S, p, aR, T, aS, x int32
	var U, aT, y, V, W, aU, q, aV, aW, aX, X, aY, Y, aZ, a0, a1 int32
	var a2, a3, Z, aa, z, ab, d int32
	var ac, ad int64
	e = l1
	r = 0
	ae = m.G0
	b = ae - 192
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e <= s {
		d = r
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if t != s {
		goto n
	}
	if e != 1 {
		goto o
	}
p:
	B = 1
	if uint32((t-B)&255) <= uint32(B) {
		goto q
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	j = C
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(j)
	D = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(D)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if ai&3 == 1 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 128
	ap = *(*int32)(unsafe.Add(a, _consts[48]))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, ao, 8, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	G = aq
t:
	if G == 0 {
		goto f
	}
u:
	H = 5
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	switch v - 2 {
	case 0, 4, 8, 25, 44:
		d = H
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto v
	default:
	}
	switch v - 63 {
	case 0:
		I = 3
		goto w
	default:
	case 10:
		d = H
		goto a
	}
v:
	I = 3850
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	d = I
a:
	m.G0 = b + 192
	return d
g:
	d = 0
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(W)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aU&3 == 1 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	a1 = *(*int32)(unsafe.Add(a, _consts[48]))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, a0, 8, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	Z = a2
y:
	if Z == 0 {
		goto d
	}
z:
	aa = 5
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	switch z - 2 {
	case 0, 4, 8, 25, 44:
		d = aa
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto A
	default:
	}
	switch z - 63 {
	case 0:
		ab = 3
		goto B
	default:
	case 10:
		d = aa
		goto a
	}
A:
	ab = 3850
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	d = ab
	goto a
i:
	V = y
	ad = 510
	W = y + 2
	goto h
C:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT + U
	goto d
j:
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(aS)
	x = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != 2 {
		y = x
		goto i
	}
	V = x
	ad = 1
	W = x + 1
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	av = *(*int32)(unsafe.Add(a, _consts[47]))
	ac = base.I64_extend_i32_s(av + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	w = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aw&3 == w {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	aD = *(*int32)(unsafe.Add(a, _consts[48]))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aC, 8, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	N = aE
E:
	if N != 0 {
		goto l
	}
	g = 0
	h = w
	i = r
c:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(aG)
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(P)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aH&3 == 1 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aN, 8, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	o = aP
e:
	S = h & base.B2i32(o != 0)
	if S != 0 {
		goto G
	}
	p = g
H:
	switch p {
	case 0:
		goto C
	default:
	case 5:
		d = p
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[49]))
	if S != 0 {
		goto I
	}
	T = i
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	d = p
	goto a
K:
	if j != 0 {
		goto j
	}
	goto k
m:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 1 < as {
		d = 5
		goto a
	}
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(at)
	au = *(*int32)(unsafe.Add(a, _consts[47]))
	y = au
	goto i
o:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	if e != 4 {
		goto j
	}
	if s != 2 {
		goto m
	}
	j = 1
	goto r
n:
	A = 5
	if 1 < uint32(e) {
		d = A
		goto a
	}
	if uint32(t) <= 2 {
		goto p
	}
	d = A
	goto a
q:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af + u
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag + u
	goto g
f:
	if e != 4 {
		goto K
	}
	J = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(J)
	if j == 0 {
		goto k
	}
	goto m
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if aj != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(D + 2)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 160
	al = *(*int32)(unsafe.Add(a, _consts[48]))
	E = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, ak, 8, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if E < 0 {
		goto u
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(F)
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an + F
	G = E
	goto t
b:
	return 0
l:
	l = 0
	O = 5
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	switch f - 2 {
	case 0, 4, 8, 25, 44:
		g = O
		h = l
		i = f
		goto c
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto L
	default:
	}
	switch f - 63 {
	case 0:
		goto M
	default:
	case 10:
		g = O
		h = l
		i = f
		goto c
	}
L:
	g = 3850
	h = l
	i = f
	goto c
D:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+29)))
	if ax != 0 {
		g = 0
		h = w
		i = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 160
	az = *(*int32)(unsafe.Add(a, _consts[48]))
	K = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ay, 8, b - -64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if K < 0 {
		goto l
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+29)) = uint8(L)
	aB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aB + L
	N = K
	goto E
M:
	g = 3
	h = l
	i = f
	goto c
N:
	o = 1
	goto e
F:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+29)))
	if aI != 0 {
		o = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(P + 2)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 160
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	Q = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 8, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if Q < 0 {
		goto N
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+29)) = uint8(R)
	aM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aM + R
	o = Q
	goto e
G:
	p = 2058
	goto H
I:
	T = aR
	goto J
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+29)))
	if aV != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(V + 2)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 160
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
	X = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aW, 8, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if X < 0 {
		goto z
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+29)) = uint8(Y)
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aZ + Y
	Z = X
	goto y
}
func Fn20510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, ah, d, b, ai, aj, A, n, ak, B, al, j, C, D, o, E int32
	var F, G, p, H, am, an, I, J, K, L, N, O, P, k, ao, ap int32
	var q, r, s, Q, aq, ar, R, S, t, u, as, at, au, f, av, c int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, g, aO, aP, aQ, aR, aS, h, aT, aU, v, aV, aW, l, aX int32
	var aY, aZ, i, T, U, a0, V, a1, a2, a3, a4, W, a5, a6, w, a7 int32
	var X, a8, Y, a9, e, ba, Z, bb, bc, bd, be, bf, bg, bh, bi, aa int32
	var bj, bk, bl, bm, bn, ab, bo, x, bp, bq, ac, ad, br, ae, af, ag int32
	var bs, bt, bu, bv, bw, y int32
	_, _ = aI, aK
	z = 0
	ah = m.G0
	d = ah - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if ai == 1 {
		goto m
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if aP < 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	h = Fn20512(m, b, aS, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(v)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aX = m.G0
	m.G0 = aX - 32
	aY = m.G0
	if aY < v {
		goto p
	}
	if l == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ <= 0 {
		goto e
	}
	i = l + 52
	T = v
q:
	U = i - 28
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 0 <= a0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i-31))))
	if a1&4 == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	Fn20527(m, l0, a4)
	a = m.M
f:
	W = T + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if W < a5 {
		i = i + 48
		T = W
		goto q
	}
e:
	a6 = m.G0
	m.G0 = a6 + 32
	w = l1 + 34
	a7 = 65535
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(a7)
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(X)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = X
	Y = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a9 + Y
	e = Fn20491(m, l0, h, 64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = a8
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+34)) = 0
	x = Y
g:
	Fn20320(m, b, h, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ac = bq - 1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = 0
	if ac == ad {
		goto s
	}
	ae = ad
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(aU)
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(ae)
	af = x
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+78)))
	bt = bs | 2
	*(*uint16)(unsafe.Add(a, uint32(ag)+78)) = uint16(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if bu != 0 {
		goto v
	}
h:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = bw + af
i:
	m.G0 = d + 48
	return y
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if A != 0 {
		goto w
	}
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C == 0 {
		goto y
	}
	D = C
	o = j + 1
	E = z
z:
	F = (E + D&223) * -1640531535
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if G != 0 {
		D = G
		o = o + 1
		E = F
		goto z
	}
	p = F
A:
	H = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if H != 0 {
		goto B
	}
	J = b + 392
	K = b + 396
C:
	L = 25702500
	N = *(*int32)(unsafe.Add(a, uint32(J)))
	if N == 0 {
		t = L
		goto d
	}
	O = K
	P = N
D:
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if p != ao {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	q = ap
	r = j
E:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == Q {
		goto F
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[50]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[50]))))
	if aq != ar {
		goto j
	}
G:
	R = 1
	q = q + R
	r = r + R
	goto E
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO - 1
	y = g
	goto i
w:
	n = A
H:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == ak {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if B != 0 {
		n = B
		goto H
	}
	goto x
I:
	g = 0
	goto b
y:
	p = z
	goto A
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+388))
	an = base.I32_rem_u_s(p, am)
	I = H + an<<3
	J = I
	K = I + 4
	goto C
d:
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	f = Fn20057(m, b, l1, u, au, d+44)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if f != 0 {
		goto K
	}
L:
	if c == 0 {
		g = f
		goto b
	}
	if b == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ax) <= uint32(c) {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ay) <= uint32(c) {
		goto M
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(aA) {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	g = f
	goto b
N:
	t = L
	goto d
j:
	S = P - 1
	if S != 0 {
		O = k
		P = S
		goto D
	}
	goto N
F:
	if s != 0 {
		goto G
	}
	t = k
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	Fn19917(m, l0, 8574297, d)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		g = 1
		goto b
	}
a:
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn19917(m, l0, 8580213, d+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto L
k:
	aE = *(*int32)(unsafe.Add(a, _consts[42]))
	if aE != 0 {
		goto O
	}
P:
	aM = *(*int32)(unsafe.Add(a, _consts[43]))
	m.T0[aM].(func(*base.Module, int32))(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	g = f
	goto b
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aC == 0 {
		goto k
	}
	Fn19856(m, b, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = f
	goto b
M:
	az = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	g = f
	goto b
O:
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 25702016
	aJ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = aJ - aG
	aK = 25702052
	aL = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = aL - 1
	goto P
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aQ
	Fn19917(m, l0, 8920662, d+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	y = 1
	goto i
o:
	af = 1
	goto u
p:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+34)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+36)) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bm == 0 {
		goto Q
	}
R:
	Fn19853(m, b, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	x = 0
	goto g
S:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bh
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(bi)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(aa)
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bj | bk&98
	goto c
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Z == 0 {
		goto S
	}
	Fn20676(m, l0, Z, w, l1+4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bc != 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	if be != bf {
		goto c
	}
	Fn20677(m, l0, l1, h, 64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ab = bn - 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	if ab != 0 {
		x = 0
		goto g
	}
	goto R
s:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	ae = br
	goto t
v:
	Fn20411(m, b, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn20523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, p, g, c, h, i, j, q, k, r, l, s, t, n int32
	var u, o, v, b int32
	d = 0
	if l0|l1 == d {
		b = d
		goto a
	}
	e = 1
	if l0 == 0 {
		b = e
		goto a
	}
	if l1 == 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != p {
		b = e
		goto a
	}
	g = 0
	if f <= g {
		b = g
		goto a
	}
	c = 0
	h = d
b:
	i = l0 + c
	j = 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	k = l1 + c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	if q != r {
		goto c
	}
	l = 8
	s = *(*int32)(unsafe.Add(a, uint32(i+l)))
	t = *(*int32)(unsafe.Add(a, uint32(k+l)))
	n = Fn20651(m, 0, s, t, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if n != 0 {
		b = n
		goto a
	}
	o = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o < v {
		c = c + 16
		h = o
		goto b
	}
	b = 0
a:
	return b
c:
	return 1
d:
	return 0
}
func Fn20564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, C, D, b, d, E, e, n, F, G, H, o, I, f, J, g int32
	var p, K, L, N, q, O, h, P, i, r, Q, R, S, s, T, U int32
	var V, W, X, Y, Z, t, u, l, c, v, aa, ab, ac, ad, w, j int32
	var ae, k, x, af, ag, ah, y, ai, z, A, aj, ak int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	ak = m.G0
	m.G0 = ak + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + 1
	b = l1
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E <= 0 {
		goto c
	}
	e = d + 8
	n = 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = Fn20702(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	o = n + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if o < I {
		e = e + 16
		n = o
		goto k
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J <= 0 {
		goto d
	}
	g = f + 8
	p = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = Fn20702(m, l0, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	q = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if q < O {
		g = g + 16
		p = q
		goto l
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P <= 0 {
		goto e
	}
	i = h + 8
	r = 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = Fn20702(m, l0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	s = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if s < T {
		i = i + 16
		r = s
		goto m
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = Fn20702(m, l0, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = Fn20702(m, l0, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < u {
		goto n
	}
o:
	if l2 != 0 {
		goto p
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj - 1
	goto i
a:
	return
n:
	l = u
	c = t + 8
q:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if v&4 != 0 {
		goto r
	}
	w = v
s:
	if w&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if ae <= 0 {
		goto b
	}
	k = j + 8
	x = 0
t:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = Fn20702(m, l0, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	y = x + 1
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if y < ai {
		k = k + 16
		x = y
		goto t
	}
b:
	z = 1
	if z < l {
		l = l - z
		c = c + 48
		goto q
	}
	goto o
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn20564(m, l0, ab, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	w = ad
	goto s
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != 0 {
		b = A
		goto j
	}
	goto f
	goto f
}
func Fn20651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ah, ai, G, H, aj, ak, g, al, am, an, I, J, ao, ap, aq int32
	var t, K, ar, L, u, N, v, i, w, as, O, P, at, au, c, av int32
	var x, aw, ax, y, j, ay, az, aA, aB, aC, e, Q, aD, aE, aF, R int32
	var aG, aH, S, k, l, aI, aJ, n, T, U, h, aK, aL, o, V, aM int32
	var aN, aO, aP, W, aQ, aR, aS, p, aT, aU, aV, aW, q, r, aX, z int32
	var A, B, X, aY, aZ, Y, a0, a1, Z, a2, a3, a4, a5, aa, ab, a6 int32
	var ac, ad, C, D, E, ae, a7, a8, af, d, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, s, bn, bo, bp, bq, ag, br, b int32
	var f, bs int32
	var bt, bu int64
	_, _, _ = ap, aA, aE
	F = 0
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < F {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	G = 0
o:
	if G == 0 {
		goto p
	}
	if l0 == 0 {
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 157 {
		goto j
	}
	ak = m.G0
	g = ak - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if al == 157 {
		goto q
	}
r:
	I = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J)+34)))
	if ao&128 != 0 {
		n = I
		goto g
	}
	ap = Fn20087(m, J, l2, 1, 65, g+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t == 0 {
		n = I
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(K)+220))
	L = 1
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if 31 < u {
		goto s
	}
	N = L << (uint(u-L) % 32)
t:
	*(*int32)(unsafe.Add(a, uint32(K)+220)) = ar | N
	v = 2
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if w == i {
		k = i
		l = v
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)+100))
	O = as + u*40
	P = O - 24
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at&1 != 0 {
		k = i
		l = v
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	c = Fn19932(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if c == 0 {
		k = i
		l = v
		goto h
	}
	x = O - 40
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aw&144 != 0 {
		goto u
	}
v:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	bt = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bu
	j = y & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(j)
	if y&18 == 0 {
		e = j
		goto k
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if ay&32 != 0 {
		e = j
		goto k
	}
	az = j | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(az)
	aA = Fn19993(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	e = aC
k:
	if int64(1)<<(uint(base.I64_extend_i32_u(e))%64)&1125899907104772 == 0 {
		goto f
	}
	Q = 514
	if e&Q == Q {
		goto w
	}
	if e&1 != 0 {
		goto f
	}
x:
	aE = Fn19870(m, c, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
f:
	R = 0
	aG = Fn20247(m, c, t, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto y
	}
	S = R
z:
	k = c
	l = S
h:
	Fn19980(m, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Fn19980(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	n = l
g:
	m.G0 = g + 16
	f = n
e:
	bs = m.G0
	m.G0 = bs + 32
	return f
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = l1
	goto o
p:
	if l1 != l2 {
		goto A
	}
	H = 0
B:
	f = H
	goto e
A:
	H = 2
	goto B
j:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = T | U
	if h&2048 != 0 {
		goto C
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(o != 72)&base.B2i32(o == V) == 0 {
		goto D
	}
	q = o
E:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto d
	}
	switch q - 114 {
	case 0:
		goto F
	case 1, 2, 3, 4, 5, 6, 7:
		goto G
	case 8:
		b = 0
		goto a
	default:
	}
	switch q - 169 {
	case 0, 3:
		goto H
	default:
	}
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto d
	}
	switch q - 168 {
	case 0, 2:
		goto d
	default:
	}
	a6 = Fn27948(m, r, ab)
	a = m.M
	if a6 == 0 {
		goto d
	}
i:
	b = 2
a:
	f = b
	goto e
q:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+32)))
	if am == an {
		n = F
		goto g
	}
	goto r
b:
	return 0
s:
	N = -2147483648
	goto t
u:
	Fn19922(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto v
w:
	if e&1 != 0 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aD != 1 {
		goto x
	}
	goto f
y:
	S = 2
	goto z
c:
	f = 0
	goto e
d:
	d = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (a9^ba)&1028 != 0 {
		b = d
		goto a
	}
	if h&65536 != 0 {
		goto c
	}
	if h&4096 != 0 {
		b = d
		goto a
	}
	if h&32 == 0 {
		goto I
	}
J:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bh = Fn20651(m, l0, bf, bg, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		b = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bl = Fn20523(m, bj, bk, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		b = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 118 {
		goto c
	}
	if s == 171 {
		goto c
	}
	if h&16384 != 0 {
		goto c
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+32)))
	if bn != bo {
		b = d
		goto a
	}
	if s == 175 {
		goto K
	}
l:
	if s == 50 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag == l3 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if ag != br {
		b = d
		goto a
	}
	goto c
F:
	ac = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		b = ac
		goto a
	}
	C = r
	D = ad
L:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == ae {
		goto M
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[50]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[50]))))
	if a7 != a8 {
		b = ac
		goto a
	}
N:
	af = 1
	C = C + af
	D = D + af
	goto L
C:
	if T&U&2048 == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == aL {
		goto c
	}
	goto i
D:
	if o == 114 {
		goto O
	}
	W = V
P:
	if W&255 != 114 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aR = Fn20651(m, l0, l1, aQ, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if !(2 <= uint32(aR)) {
		f = 1
		goto e
	}
Q:
	p = 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT != 170 {
		b = p
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aU != 168 {
		b = p
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if 0 <= aV {
		b = p
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aW != l3 {
		b = p
		goto a
	}
	q = 170
	goto E
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = Fn20651(m, l0, aM, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if !(uint32(aN) < 2) {
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		W = aP
		goto P
	}
	f = 1
	goto e
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = r
	A = aX
R:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == X {
		goto S
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[50]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[50]))))
	if aY != aZ {
		goto i
	}
T:
	aa = 1
	z = z + aa
	A = A + aa
	goto R
U:
	Y = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = a1 & 16777216
	if a0&1 != int32(uint32(Z)>>24) {
		b = Y
		goto a
	}
	if Z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	a4 = Fn20658(m, l0, a2, a3, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 == 0 {
		goto d
	}
	b = Y
	goto a
S:
	if B == 0 {
		goto U
	}
	goto T
M:
	if E != 0 {
		goto N
	}
	goto d
I:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bd = Fn20651(m, l0, bb, bc, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		b = d
		goto a
	}
	goto J
K:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if bp != bq {
		b = d
		goto a
	}
	goto l
	goto l
}
func Fn20658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, d, z, A, B, e, C, D, E, f, F, b int32
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if g != h {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if i != j {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if k != l {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if n != o {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	r = Fn20651(m, l0, p, q, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	v = Fn20651(m, l0, t, u, -1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = Fn20523(m, x, y, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e = Fn20523(m, A, B, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e != 0 {
		b = e
		goto a
	}
	if l3 != 0 {
		goto d
	}
c:
	b = 0
a:
	return b
b:
	return 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	f = Fn20651(m, l0, D, E, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if f != 0 {
		b = f
		goto a
	}
	goto c
	goto c
}
func Fn20702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, D, b, E, ag, ah, ai, aj, ak, al, am, F, d, t, an, G int32
	var H, ao, I, ap, aq, u, ar, as, at, au, av, aw, ax, ay, j, az int32
	var aA, J, aB, K, aC, aD, v, L, c, aE, aF, aG, aH, aI, aJ, N int32
	var h, O, aK, aL, P, w, Q, x, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, y, aW, R, aX, aY, S, aZ, a0, f, a1, a2, k, z, a3 int32
	var a4, e, T, A, a5, B, U, V, a6, W, X, a7, a8, Y, a9, ba int32
	var bb, bc, bd, Z, be, bf, bg, bh, bi, bj, bk, bl, i, bm, bn, bo int32
	var l, aa, bp, bq, br, ab, bs, bt, n, bu, bv, bw, o, bx, p, ac int32
	var by, bz, bA, ad, bB, q, bC, r, ae, bD, bE, bF, af, bG, C int32
	var g int64
	s = 0
	D = m.G0
	b = D + -64
	m.G0 = b
	if l1 == s {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E&3 == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag != ah {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ai
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aj - 168 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 11:
		goto p
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = Fn20702(m, l0, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bh
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = Fn20702(m, l0, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bk
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bm&16 != 0 {
		goto q
	}
	if i == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if bo <= 0 {
		goto d
	}
	l = i + 8
	aa = s
r:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = Fn20702(m, l0, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	ab = aa + 1
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if ab < bs {
		l = l + 16
		aa = ab
		goto r
	}
d:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bt&1 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+40))
	bv = Fn20702(m, l0, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bv
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if bx <= 0 {
		goto g
	}
	p = o + 8
	ac = 0
s:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = Fn20702(m, l0, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	ad = ac + 1
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad < bB {
		p = p + 16
		ac = ad
		goto s
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if q == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if bC <= 0 {
		goto b
	}
	r = q + 8
	ae = 0
t:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = Fn20702(m, l0, bD)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	af = ae + 1
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if af < bG {
		r = r + 16
		ae = af
		goto t
	}
b:
	C = l1
h:
	m.G0 = b - -64
	return C
m:
	C = s
	goto h
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z < be {
		goto c
	}
	bf = Z - 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(bf)
	goto c
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bb != bc {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bd
	goto c
n:
	if E&32 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak != al {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	d = *(*int32)(unsafe.Add(a, uint32(am+F<<4+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 176 {
		goto u
	}
	G = t
v:
	H = G & 255
	if H != 177 {
		goto w
	}
	I = d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq < 2 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ar&16 != 0 {
		goto y
	}
	Fn19917(m, u, 8913025, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if az == 0 {
		v = d
		goto j
	}
	if t != 168 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if J == aB {
		v = d
		goto j
	}
	K = J
A:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	aC = 65437
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aD = 179
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 262144
	v = D + -56
j:
	L = 0
	c = Fn20498(m, j, v, L, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if aF != 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aH != 0 {
		goto C
	}
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ == 171 {
		goto E
	}
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = Fn20086(m, aQ, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+F<<4+8)))
	y = Fn20086(m, aT, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aR == y {
		goto G
	}
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto I
	}
	S = 23765584
J:
	aZ = Fn20690(m, aX, c, S)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = aZ
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1 & -513
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = a2 & 3
	if k != 0 {
		goto K
	}
L:
	Fn19857(m, j, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	C = f
	goto h
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	G = an
	goto v
w:
	if H != 139 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = ao
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn19917(m, u, 8958400, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto b
	}
a:
	return 0
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = aA
	goto A
B:
	if c == 0 {
		goto b
	}
	Fn19857(m, j, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI | 2097152
	goto D
E:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N&532480 == 0 {
		x = c
		goto l
	}
	h = c
	O = N
M:
	if O&524288 != 0 {
		goto N
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aL != 114 {
		x = h
		goto l
	}
	P = h + 12
O:
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Q&532480 != 0 {
		h = w
		O = Q
		goto M
	}
	x = w
l:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	aO = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(aN == 0)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP | 2048
	goto F
N:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	P = aK + 8
	goto O
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R == 114 {
		f = c
		goto k
	}
	if R == 168 {
		f = c
		goto k
	}
	goto H
I:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	S = aY
	goto J
K:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a3 = m.G0
	m.G0 = a3 - 32
	a4 = m.G0
	if a4 < 0 {
		goto P
	}
	if f != 0 {
		goto Q
	}
R:
	a9 = m.G0
	m.G0 = a9 + 32
	goto L
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	e = f
S:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = z
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T | k
	if T&4096 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a5 <= 0 {
		goto e
	}
	B = 8
	U = A
	V = 0
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(B+U)))
	Fn20563(m, a6, z, k)
	a = m.M
	W = V + 1
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if W < a7 {
		B = B + 16
		U = X
		V = W
		goto T
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn20563(m, a8, z, k)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y != 0 {
		e = Y
		goto S
	}
	goto R
q:
	Fn20564(m, l0, i, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b3, a0, B, g, b4, j, b5, b, b6, a1, r, C, am, a2, an int32
	var b7, a3, a4, a5, D, a6, a7, E, b8, b9, ca, cb, s, cc, cd, a8 int32
	var a9, ce, cf, cg, ch, ci, ba, bb, c, k, F, cj, ck, t, bc, bd int32
	var be, bf, cl, cm, G, h, l, bg, bh, cn, co, cp, f, u, bi, bj int32
	var ao, v, bk, n, H, ap, aq, ar, bl, cq, cr, cs, bm, as, at, I int32
	var bn, J, K, L, ct, cu, cv, bo, N, bp, bq, au, cw, br, o, O int32
	var av, aw, ax, bs, cx, cy, cz, bt, ay, az, P, bu, Q, R, S, cA int32
	var cB, cC, bv, T, cD, cE, cF, cG, cH, cI, bw, cJ, bx, cK, by, cL int32
	var aA, aB, cM, w, bz, cN, cO, x, y, i, d, cP, bA, bB, aC, z int32
	var bC, p, U, aD, aE, aF, bD, cQ, cR, cS, bE, aG, aH, V, bF, W int32
	var X, Y, cT, cU, cV, bG, Z, bH, aI, cW, bI, q, aa, aJ, aK, aL int32
	var bJ, cX, cY, cZ, bK, aM, aN, ab, bL, ac, ad, ae, c0, c1, c2, bM int32
	var af, c3, c4, c5, c6, bN, c7, bO, c8, c9, aO, aP, da, db, bP, dc int32
	var bQ, aQ, ag, bR, aR, dd, bS, bT, bU, ah, bV, bW, ai, de, df, dg int32
	var dh, bX, di, dj, dk, dl, aj, dm, bY, bZ, dn, aS, b0, ak, aT, do int32
	var dp, al, aU, dq, aV, dr, ds, dt, du, dv, aW, dw, e, aX, b1, aY int32
	var b2, dx, dy, A int32
	aZ = 0
	b3 = m.G0
	a0 = 16
	B = b3 - a0
	m.G0 = B
	g = B + 12
	b4 = m.G0
	j = b4 - a0
	m.G0 = j
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if b5&1 == aZ {
		goto C
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if b6&4194304 == 0 {
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(a1 != 32)&base.B2i32(a1 != 9) == 0 {
		goto D
	}
	s = l0 + 1560
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = 0
	a9 = Fn21537(m, l0, cc, cd, a8, a8, j+12)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cf != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	if a9 != 0 {
		e = a9
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	ba = ci
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = ba & -4194305
t:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if l2 == bb {
		goto d
	}
	c = l0 + 1560
	k = l2
	F = l1
H:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if cj&1 == 0 {
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if ck&128 == 0 {
		goto I
	}
	t = 0
J:
	bc = t + F
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if base.B2i32(bd != 32)&base.B2i32(bd != 9) != 0 {
		goto K
	}
	be = t + 1
	if k != be {
		t = be
		goto J
	}
	G = k
	h = k + F
	l = 0
u:
	bg = Fn27941(m, h, 10, l)
	a = m.M
	if bg == 0 {
		goto L
	}
	w = bg - h + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	bz = Fn22102(m, c, h, w)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bz != 0 {
		e = bz
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cO + (G + w)
	x = w + h
	y = l - w
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if cP == 0 {
		goto M
	}
	if i == 0 {
		goto c
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dc - 10 {
	case 0, 3:
		goto c
	default:
	}
	if y == 0 {
		goto N
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(bQ != 32)&base.B2i32(bQ != 9) != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag == 0 {
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ag+aQ-1))))
	if bR == 10 {
		goto O
	}
	bS = ag
	bT = bR
P:
	bU = bS - base.B2i32(bT&255 == 13)
	if bU == 0 {
		goto h
	}
	ah = bU
Q:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(aQ-1)))))
	if base.B2i32(bV != 32)&base.B2i32(bV != 9) != 0 {
		ai = ah
		goto R
	}
	bW = ah - 1
	if bW != 0 {
		ah = bW
		goto Q
	}
h:
	ai = 0
R:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ai) <= uint32(de) {
		goto S
	}
T:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = dh | 8388608
	aS = y
	b0 = x
U:
	if aS != 0 {
		k = aS
		F = b0
		goto H
	}
d:
	ak = 0
i:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if ak != 0 {
		al = aT
		goto j
	}
	if aT&1 != 0 {
		al = aT
		goto j
	}
	Fn21905(m, l0+1560)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	al = dp
j:
	aU = 0
	if al&1 != 0 {
		e = aU
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if dq&1 != 0 {
		aW = aU
		goto v
	}
	aV = l0 + 1560
	dr = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if dr == 0 {
		aW = aU
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	dt = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	du = Fn21819(m, l0, 1, ds, dt)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aW = du
v:
	Fn21905(m, l0+1560)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e = aW
b:
	m.G0 = j + 16
	if e != 0 {
		A = e
		goto g
	}
	aX = 0
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if b1&2 != 0 {
		A = aX
		goto g
	}
	if b1&1 != 0 {
		A = aX
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if l3|base.B2i32(l2 != aY) == 0 {
		A = aX
		goto g
	}
	if l3 != 0 {
		goto V
	}
	b2 = 1
W:
	dx = Fn21819(m, l0, b2, l1+aY, l2-aY)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	A = dx
g:
	m.G0 = B + 16
	return A
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	e = aZ
	goto b
D:
	r = l0 + 1560
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if C == 0 {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C+am-1))))
	if a2 == 10 {
		goto X
	}
	a3 = C
	a4 = a2
Y:
	a5 = a3 - base.B2i32(a4&255 == 13)
	if a5 == 0 {
		goto k
	}
	D = a5
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+(am-1)))))
	if base.B2i32(a6 != 32)&base.B2i32(a6 != 9) != 0 {
		E = D
		goto aa
	}
	a7 = D - 1
	if a7 != 0 {
		D = a7
		goto Z
	}
k:
	E = 0
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(E) <= uint32(b8) {
		goto ab
	}
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	ba = cb | 8388608
	goto G
X:
	an = C - 1
	if an == 0 {
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(an+am-1))))
	a3 = an
	a4 = b7
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b9+E))) = uint8(ca)
	goto ac
a:
	return 0
E:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(ch)
	goto F
I:
	G = 0
	h = F
	l = k
	goto u
K:
	bf = Fn22102(m, c, 9298503, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if bf != 0 {
		e = bf
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = cm & -8388609
	G = t
	h = bc
	l = k - t
	goto u
L:
	bh = Fn22102(m, c, h, l)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if bh != 0 {
		e = bh
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = co + (G + l)
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if cp != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	if bj == 0 {
		au = bi
		goto w
	}
	ao = bj
ad:
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = Fn27955(m, v)
	a = m.M
	if uint32(bk) < uint32(u) {
		goto ae
	}
	n = u
af:
	if v == 0 {
		goto x
	}
	if f == 0 {
		goto x
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if n == 0 {
		goto ag
	}
	if H == 0 {
		goto ah
	}
	ap = v + 1
	aq = f
	ar = n
	bl = H
ai:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[51]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[51]))))
	if cq != cs {
		goto aj
	}
	bm = 1
	as = aq + bm
	at = ar - bm
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if I == 0 {
		J = as
		K = I
		L = at
		goto l
	}
	bn = 1
	if ar != bn {
		ap = ap + bn
		aq = as
		ar = at
		bl = I
		goto ai
	}
	J = as
	K = I
	L = at
l:
	if L == 0 {
		goto ak
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[51]))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[51]))))
	N = base.B2i32(ct == cv)
m:
	if N == 0 {
		goto al
	}
	bq = 0
	if 4 < uint32(u) {
		ak = bq
		goto i
	}
	au = bq
w:
	cw = 9212636
	br = 5
	if uint32(br) <= uint32(u) {
		goto am
	}
	o = u
an:
	if f == 0 {
		goto ao
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if o == 0 {
		goto ap
	}
	if O == 0 {
		goto aq
	}
	av = 9212637
	aw = f
	ax = o
	bs = O
ar:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[51]))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[51]))))
	if cx != cz {
		goto as
	}
	bt = 1
	ay = aw + bt
	az = ax - bt
	P = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if P == 0 {
		Q = ay
		R = P
		S = az
		goto n
	}
	bu = 1
	if ax != bu {
		av = av + bu
		aw = ay
		ax = az
		bs = P
		goto ar
	}
	Q = ay
	R = P
	S = az
n:
	if S == 0 {
		goto at
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[51]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[51]))))
	T = base.B2i32(cA == cC)
o:
	if au == 0 {
		goto d
	}
	if T != 0 {
		ak = 0
		goto i
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	cE = cD & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(cE)
	if b == 0 {
		goto e
	}
	switch int32(2) {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	default:
	}
e:
	bw = 8818274
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if 9 < uint32(cJ) {
		goto ax
	}
	bx = 8
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if cK&bx != 0 {
		aA = bw
		aB = bx
		goto y
	}
	by = 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if cL&4 != 0 {
		ak = by
		goto i
	}
	aA = 8895700
	aB = by
y:
	Fn21447(m, l0, aA, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	e = aB
	goto b
ae:
	n = bk
	goto af
x:
	bo = 0
	N = base.B2i32(v|f == bo) & base.B2i32(n != bo)
	goto m
ag:
	J = f
	K = H
	L = n
	goto l
ah:
	J = f
	K = H
	L = n
	goto l
aj:
	N = 0
	goto m
ak:
	N = 1
	goto m
al:
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bp != 0 {
		ao = bp
		goto ad
	}
	au = bi
	goto w
am:
	o = br
	goto an
ao:
	bv = 0
	T = base.B2i32(cw|f == bv) & base.B2i32(o != bv)
	goto o
ap:
	Q = f
	R = O
	S = o
	goto n
aq:
	Q = f
	R = O
	S = o
	goto n
as:
	T = 0
	goto o
at:
	T = 1
	goto o
aw:
	cH = Fn21317(m, b)
	a = m.M
	if cH != 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cI | 4
	goto e
av:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cG | 4
	goto e
au:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cF & -5
	goto e
ax:
	aA = bw
	aB = 8
	goto y
N:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = dn | 4194304
	goto d
c:
	bX = Fn21537(m, l0, d, i, x, y, j+8)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dj != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aj != 0 {
		goto aA
	}
	bY = y
	bZ = x
aB:
	if bX == 0 {
		aS = bY
		b0 = bZ
		goto U
	}
	e = bX
	goto b
M:
	bA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	if bB == 0 {
		aI = bA
		goto z
	}
	aC = bB
aC:
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	bC = Fn27955(m, z)
	a = m.M
	if uint32(bC) < uint32(i) {
		goto aD
	}
	p = i
aE:
	if z == 0 {
		goto A
	}
	if d == 0 {
		goto A
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if p == 0 {
		goto aF
	}
	if U == 0 {
		goto aG
	}
	aD = z + 1
	aE = d
	aF = p
	bD = U
aH:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[51]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[51]))))
	if cQ != cS {
		goto aI
	}
	bE = 1
	aG = aE + bE
	aH = aF - bE
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if V == 0 {
		W = aG
		X = V
		Y = aH
		goto p
	}
	bF = 1
	if aF != bF {
		aD = aD + bF
		aE = aG
		aF = aH
		bD = V
		goto aH
	}
	W = aG
	X = V
	Y = aH
p:
	if Y == 0 {
		goto aJ
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[51]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[51]))))
	Z = base.B2i32(cT == cV)
q:
	if Z == 0 {
		goto aK
	}
	if 4 < uint32(i) {
		goto c
	}
	aI = 0
z:
	cW = 9212636
	bI = 5
	if uint32(bI) <= uint32(i) {
		goto aL
	}
	q = i
aM:
	if d == 0 {
		goto aN
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if q == 0 {
		goto aO
	}
	if aa == 0 {
		goto aP
	}
	aJ = 9212637
	aK = d
	aL = q
	bJ = aa
aQ:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[51]))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[51]))))
	if cX != cZ {
		goto aR
	}
	bK = 1
	aM = aK + bK
	aN = aL - bK
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ab == 0 {
		ac = aM
		ad = ab
		ae = aN
		goto r
	}
	bL = 1
	if aL != bL {
		aJ = aJ + bL
		aK = aM
		aL = aN
		bJ = ab
		goto aQ
	}
	ac = aM
	ad = ab
	ae = aN
r:
	if ae == 0 {
		goto aS
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[51]))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[51]))))
	af = base.B2i32(c0 == c2)
s:
	if aI == 0 {
		goto c
	}
	if af != 0 {
		goto c
	}
	if b == 0 {
		goto f
	}
	switch int32(2) {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
f:
	bN = 8818274
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if 9 < uint32(c7) {
		aO = bN
		aP = 8
		goto B
	}
	bO = 8
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if c8&bO != 0 {
		aO = bN
		aP = bO
		goto B
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if c9&4 != 0 {
		goto aW
	}
	aO = 8895700
	aP = 1
B:
	Fn21447(m, l0, aO, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e = aP
	goto b
aD:
	p = bC
	goto aE
A:
	bG = 0
	Z = base.B2i32(z|d == bG) & base.B2i32(p != bG)
	goto q
aF:
	W = d
	X = U
	Y = p
	goto p
aG:
	W = d
	X = U
	Y = p
	goto p
aI:
	Z = 0
	goto q
aJ:
	Z = 1
	goto q
aK:
	bH = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bH != 0 {
		aC = bH
		goto aC
	}
	aI = bA
	goto z
aL:
	q = bI
	goto aM
aN:
	bM = 0
	af = base.B2i32(cW|d == bM) & base.B2i32(q != bM)
	goto s
aO:
	ac = d
	ad = aa
	ae = q
	goto r
aP:
	ac = d
	ad = aa
	ae = q
	goto r
aR:
	af = 0
	goto s
aS:
	af = 1
	goto s
aV:
	c5 = Fn21317(m, b)
	a = m.M
	if c5 != 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c6 | 4
	goto f
aU:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c4 | 4
	goto f
aT:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c3 & -5
	goto f
aW:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	bP = db & -2
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(bP)
	al = bP
	goto j
O:
	aR = ag - 1
	if aR == 0 {
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aQ-1))))
	bS = aR
	bT = dd
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(df+ai))) = uint8(dg)
	goto T
ay:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dl)
	goto az
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dm + aj
	bY = y - aj
	bZ = aj + x
	goto aB
V:
	b2 = 129
	goto W
}
func Fn22701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aX, w, aY, aZ, a0, a1, I, j, c, a2, h, x, d, k, J, a3 int32
	var D, a4, K, L, a5, E, a6, N, F, O, a7, y, a8, l, a9, ba int32
	var z, A, P, Q, bb, bc, o, bd, be, s, R, S, bf, bg, p, T int32
	var U, bh, bi, t, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, i, G, bj, f int32
	var q, as, u, at, r, au, v, av, aw, ax, ay, az, b, aA, H, aB int32
	var n, B, bk, C, aC, aD, g, bl, bm, aE, aF, aG, aH, aI, aJ, bn int32
	var bo, aK, aL, aM, bp, bq, aN, aO, aP, aQ, br, bs, aR, aS, aT, bt int32
	var bu, aU, aV, bv, bw, bx, aW int32
	aX = m.G0
	w = aX - 416
	m.G0 = w
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+124))
	if a0 == 8 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if a1 == 12 {
			I = 16
		} else {
			I = 1
		}
		j = I
	} else {
		j = 1
	}
	c = aY + 4096
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	x = 0
	for {
		d = x + w
		k = x + a2
		J = 192
		a3 = *(*int32)(unsafe.Add(a, uint32(k+J)))
		D = 96
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(h+D))))
		K = a3 * (j * a4)
		L = 128
		a5 = *(*int32)(unsafe.Add(a, uint32(k+L)))
		E = -64
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(h-E))))
		N = a5 * (j * a6)
		F = K + N
		O = F * 9465
		a7 = *(*int32)(unsafe.Add(a, uint32(k-E)))
		y = 32
		a8 = int32(*(*int16)(unsafe.Add(a, uint32(h+y))))
		l = a7 * (j * a8)
		a9 = *(*int32)(unsafe.Add(a, uint32(k)))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		z = a9*(j<<13*ba) | 2048
		A = N - K
		P = z + A*793
		Q = O + l*11249 + P
		bb = *(*int32)(unsafe.Add(a, uint32(k+D)))
		bc = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		o = bb * (j * bc)
		bd = *(*int32)(unsafe.Add(a, uint32(k+y)))
		be = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		s = bd * (j * be)
		R = (o + s) * 10832
		S = 160
		bf = *(*int32)(unsafe.Add(a, uint32(k+S)))
		bg = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		p = bf * (j * bg)
		T = (p + s) * 9534
		U = 224
		bh = *(*int32)(unsafe.Add(a, uint32(k+U)))
		bi = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		t = bh * (j * bi)
		V = t + s
		W = 7682
		X = V * W
		Y = R + s*-16549 + T + X
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+384))) = (Q - Y) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (Q + Y) >> (uint(e) % 32)
		Z = A*3989 + z
		aa = F * 2592
		ab = Z + (l*8672 - aa)
		ac = (t + o) * -9534
		ad = (o + p) * -2773
		ae = ac + (R + o*6859 + ad)
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (ab - ae) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+y))) = (ab + ae) >> (uint(e) % 32)
		af = (t + p) * -5384
		ag = ad + p*-12879 + T + af
		ah = l*4108 - O + P
		*(*int32)(unsafe.Add(a, uint32(d-E))) = (ag + ah) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (ah - ag) >> (uint(e) % 32)
		ai = ac + t*18068 + X + af
		aj = A*-7678 + z
		ak = F * 3570
		al = aj + (l*-1396 - ak)
		*(*int32)(unsafe.Add(a, uint32(d+D))) = (ai + al) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (al - ai) >> (uint(e) % 32)
		am = V*2773 + (p-o)*W
		an = am + s*2611 + o*-3818
		ao = ak + l*-6581 + aj
		*(*int32)(unsafe.Add(a, uint32(d+L))) = (an + ao) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (ao - an) >> (uint(e) % 32)
		ap = am + p*3150 + t*-14273
		aq = aa + l*-10258 + Z
		*(*int32)(unsafe.Add(a, uint32(d+S))) = (ap + aq) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+U))) = (aq - ap) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+J))) = ((A-l)*11585 + z) >> (uint(e) % 32)
		ar = x + 4
		if ar != y {
			h = h + 2
			x = ar
			continue
		}
		break
		break
	}
	i = w
	G = 0
	for {
		bj = *(*int32)(unsafe.Add(a, uint32(l3+G)))
		f = bj + l4<<1
		q = *(*int32)(unsafe.Add(a, uint32(i+12)))
		as = 4
		u = *(*int32)(unsafe.Add(a, uint32(i+as)))
		at = (q + u) * 10832
		r = *(*int32)(unsafe.Add(a, uint32(i+20)))
		au = (r + u) * 9534
		v = *(*int32)(unsafe.Add(a, uint32(i+28)))
		av = v + u
		aw = 7682
		ax = av * aw
		ay = at + u*-16549 + au + ax
		az = *(*int32)(unsafe.Add(a, uint32(i+24)))
		b = 16
		aA = *(*int32)(unsafe.Add(a, uint32(i+b)))
		H = az + aA
		aB = H * 9465
		n = *(*int32)(unsafe.Add(a, uint32(i+8)))
		B = aA - az
		bk = *(*int32)(unsafe.Add(a, uint32(i)))
		C = bk<<13 + 65536
		aC = B*793 + C
		aD = aB + n*11249 + aC
		g = 32766
		bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(ay+aD)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bl)
		bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aD-ay)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(bm)
		aE = (q + v) * -9534
		aF = (q + r) * -2773
		aG = aE + (at + q*6859 + aF)
		aH = B*3989 + C
		aI = H * 2592
		aJ = aH + (n*8672 - aI)
		bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aG+aJ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bn)
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aJ-aG)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(bo)
		aK = (r + v) * -5384
		aL = aF + r*-12879 + au + aK
		aM = n*4108 - aB + aC
		bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aL+aM)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bp)
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aM-aL)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bq)
		aN = aE + v*18068 + ax + aK
		aO = B*-7678 + C
		aP = H * 3570
		aQ = aO + (n*-1396 - aP)
		br = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aN+aQ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(br)
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aQ-aN)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bs)
		aR = av*2773 + (r-q)*aw
		aS = aR + u*2611 + q*-3818
		aT = aP + n*-6581 + aO
		bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bt)
		bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bu)
		aU = aR + r*3150 + v*-14273
		aV = aI + n*-10258 + aH
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aU+aV)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bv)
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aV-aU)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(bw)
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32((B-n)*11585+C)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bx)
		aW = G + as
		if aW != 52 {
			i = i + 32
			G = aW
			continue
		}
		break
		break
	}
	m.G0 = w + 416
	return
}
func Fn22745(m *base.Module, l0 int32) {
	a := m.M
	var bA, fF, fG, bB, fH, an, fI, fJ, c, fK, k, e, v, G, fL, H int32
	var ao, bC, Q, fM, aH, bD, c1, fN, c2, h, R, fO, aI, bE, c3, fP int32
	var c4, o, S, aJ, fQ, bF, c5, fR, c6, p, T, aK, fS, bG, c7, fT int32
	var c8, C, U, aL, fU, bH, c9, fV, da, w, V, aM, fW, bI, db, fX int32
	var dc, aN, fY, ap, bJ, fZ, f0, dd, f1, f2, de, df, dg, f3, f4, dh int32
	var bK, di, dj, dk, bL, aO, f5, bM, aP, dl, bN, dm, dn, do, dp, dq int32
	var dr, f6, ds, dt, du, dv, bO, W, dw, dx, f7, aQ, f8, dy, f9, ga int32
	var dz, dA, bP, bQ, bR, dB, x, aR, bS, dC, aS, u, dD, aq, dE, aT int32
	var aU, aV, aW, gb, ar, gc, as, gd, at, ge, bT, dF, dG, dH, aX, dI int32
	var dJ, dK, dL, dM, aY, dN, au, dO, aZ, gf, dP, bU, dQ, dR, D, bV int32
	var a0, dS, dT, bW, gg, dU, dV, bX, a1, dW, bY, gh, dX, dY, a2, bZ int32
	var dZ, d0, a3, b0, d1, gi, gj, d2, b, d, b1, b2, b3, b4, b5, b6 int32
	var d3, av, b7, gk, gl, d4, aw, gm, gn, I, gp, gq, a4, d5, gr, d6 int32
	var d7, d8, d9, ea, eb, l, f, y, J, gs, K, ax, b8, X, gt, a5 int32
	var b9, ec, gu, ed, i, Y, gv, a6, ca, ee, gw, ef, q, Z, a7, gx int32
	var cb, eg, gy, eh, r, aa, a8, gz, cc, ei, gA, ej, E, ab, a9, gB int32
	var cd, ek, gC, el, z, ac, ba, gD, ce, em, gE, en, bb, gF, ay, cf int32
	var gG, gH, eo, gI, gJ, ep, eq, er, gK, gL, es, cg, et, eu, ev, ch int32
	var bc, gM, ci, bd, ew, cj, ex, ey, ez, eA, eB, eC, gN, eD, eE, eF int32
	var eG, ck, ad, eH, eI, gO, be, gP, eJ, gQ, gR, eK, eL, cl, cm, cn int32
	var n, g, A, L, gS, N, az, co, ae, gT, bf, cp, eM, gU, eN, j int32
	var af, gV, bg, cq, eO, gW, eP, s, ag, bh, gX, cr, eQ, gY, eR, t int32
	var ah, bi, gZ, cs, eS, g0, eT, F, ai, bj, g1, ct, eU, g2, eV, B int32
	var aj, bk, g3, cu, eW, g4, eX, bl, g5, aA, cv, g6, g7, eY, g8, g9 int32
	var eZ, e0, e1, ha, hb, e2, cw, e3, e4, e5, cx, bm, hc, cy, bn, e6 int32
	var cz, e7, e8, e9, fa, fb, fc, hd, fd, fe, ff, fg, cA, ak, fh, fi int32
	var he, bo, hf, fj, hg, hh, fk, fl, cB, cC, cD, cE, fm, aB, al, am int32
	var fn, fo, O, bp, hi, hj, hk, hl, cF, bq, fp, fq, fr, fs, aC, hm int32
	var cG, br, bs, bt, bu, aD, ft, cH, cI, aE, fu, fv, fw, fx, fy, cJ int32
	var cK, cL, cM, cN, bv, bw, cO, cP, cQ, cR, fz, aF, cS, cT, cU, cV int32
	var aG, cW, cX, cY, cZ, fA, P, bx, by, bz, hn, ho, fB, c0, hp, hq int32
	var hr, hs, ht, hu, hv, fC, fD, hw, hx, hy, hz int32
	var fE int64
	_, _, _, _, _, _, _, _ = gb, gc, gd, ge, gf, gg, gh, gr
	bA = 0
	fF = m.G0
	m.G0 = fF - 32
	fG = m.G0
	if fG < bA {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	fH = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fH
	an = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	c = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, an<<5)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto t
	}
	fE = 133143986176
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fE
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 270582939648
	*(*int64)(unsafe.Add(a, uint32(c))) = fE
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	H = *(*int32)(unsafe.Add(a, uint32(fL)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao <= bC {
		goto b
	}
	if v < G {
		goto b
	}
	if k < e {
		goto b
	}
	Q = bC
E:
	fM = *(*int32)(unsafe.Add(a, uint32(H+Q<<2)))
	aH = G
F:
	bD = fM + e<<1 + aH<<6
	c1 = k - e + 1
G:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if fN != 0 {
		goto H
	}
	c2 = c1 - 1
	if c2 != 0 {
		bD = bD + 2
		c1 = c2
		goto G
	}
	if aH != v {
		aH = aH + 1
		goto F
	}
	if Q != ao {
		Q = Q + 1
		goto E
	}
b:
	h = bC
I:
	if ao <= h {
		goto c
	}
	if v < G {
		goto c
	}
	if k < e {
		goto c
	}
	R = ao
J:
	fO = *(*int32)(unsafe.Add(a, uint32(H+R<<2)))
	aI = G
K:
	bE = fO + e<<1 + aI<<6
	c3 = k - e + 1
L:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if fP != 0 {
		goto M
	}
	c4 = c3 - 1
	if c4 != 0 {
		bE = bE + 2
		c3 = c4
		goto L
	}
	if aI != v {
		aI = aI + 1
		goto K
	}
	if h < R {
		R = R - 1
		goto J
	}
c:
	o = ao
N:
	if v <= G {
		goto d
	}
	if o < h {
		goto d
	}
	if k < e {
		goto d
	}
	S = G
O:
	aJ = h
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(H+aJ<<2)))
	bF = fQ + S<<6 + e<<1
	c5 = k - e + 1
Q:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if fR != 0 {
		goto R
	}
	c6 = c5 - 1
	if c6 != 0 {
		bF = bF + 2
		c5 = c6
		goto Q
	}
	if o != aJ {
		aJ = aJ + 1
		goto P
	}
	if v != S {
		S = S + 1
		goto O
	}
d:
	p = G
S:
	if v <= p {
		goto e
	}
	if o < h {
		goto e
	}
	if k < e {
		goto e
	}
	T = v
T:
	aK = h
U:
	fS = *(*int32)(unsafe.Add(a, uint32(H+aK<<2)))
	bG = fS + T<<6 + e<<1
	c7 = k - e + 1
V:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if fT != 0 {
		goto W
	}
	c8 = c7 - 1
	if c8 != 0 {
		bG = bG + 2
		c7 = c8
		goto V
	}
	if aK != o {
		aK = aK + 1
		goto U
	}
	if p < T {
		T = T - 1
		goto T
	}
e:
	C = v
X:
	if k <= e {
		goto f
	}
	if o < h {
		goto f
	}
	if C < p {
		goto f
	}
	U = e
Y:
	aL = h
Z:
	fU = *(*int32)(unsafe.Add(a, uint32(H+aL<<2)))
	bH = fU + p<<6 + U<<1
	c9 = C - p + 1
aa:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if fV != 0 {
		goto ab
	}
	da = c9 - 1
	if da != 0 {
		bH = bH - -64
		c9 = da
		goto aa
	}
	if aL != o {
		aL = aL + 1
		goto Z
	}
	if U != k {
		U = U + 1
		goto Y
	}
f:
	w = e
ac:
	if k <= w {
		goto g
	}
	if o < h {
		goto g
	}
	if C < p {
		goto g
	}
	V = k
ad:
	aM = h
ae:
	fW = *(*int32)(unsafe.Add(a, uint32(H+aM<<2)))
	bI = fW + p<<6 + V<<1
	db = C - p + 1
af:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if fX != 0 {
		goto ag
	}
	dc = db - 1
	if dc != 0 {
		bI = bI - -64
		db = dc
		goto af
	}
	if aM != o {
		aM = aM + 1
		goto ae
	}
	if w < V {
		V = V - 1
		goto ad
	}
g:
	aN = k
ah:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ap = 2
	bJ = fY << (uint(ap) % 32)
	fZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[53])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ<<(uint(ap)%32))+uint32(_consts[54])))
	dd = f0 * (C - p) << (uint(ap) % 32)
	f1 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[55])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1<<(uint(ap)%32))+uint32(_consts[54])))
	de = 3
	df = f2 * (o - h) << (uint(de) % 32)
	dg = aN - w
	f3 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[56])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3<<(uint(ap)%32))+uint32(_consts[54])))
	dh = dg * f4 << (uint(de) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dd*dd + df*df + dh*dh
	bK = 0
	if o < h {
		bR = bK
		goto u
	}
	if C < p {
		bR = bK
		goto u
	}
	di = aN + 1
	dj = 3
	dk = (di - w) & dj
	bL = bK
	aO = h
ai:
	if w <= aN {
		goto aj
	}
	bQ = bL
ak:
	if aO != o {
		bL = bQ
		aO = aO + 1
		goto ai
	}
	bR = bQ
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	dB = 1
	if an < 2 {
		aB = dB
		goto v
	}
	x = dB
	aR = bA
	bS = 1
al:
	if x<<1 <= an {
		goto am
	}
	aS = 0
	if 3 <= uint32(aR) {
		goto an
	}
	dK = c
	dL = aS
	dM = aS
ao:
	aY = dK
	dN = dL
	au = dM
	dO = bS & 3
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+24)))
	gf = base.B2i32(au < aZ)
	if au < aZ {
		goto aq
	}
	dP = au
ar:
	if au < aZ {
		goto as
	}
	bU = dN
at:
	dQ = dO - 1
	if dQ != 0 {
		aY = aY + 32
		dN = bU
		au = dP
		dO = dQ
		goto ap
	}
	b = bU
a:
	if b == 0 {
		aB = x
		goto v
	}
	d = c + x<<5
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	av = 2
	b7 = d3 << (uint(av) % 32)
	gk = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
	gl = *(*int32)(unsafe.Add(a, uint32(gk<<(uint(av)%32))+uint32(_consts[54])))
	d4 = 3
	aw = gl * (b3 - b6) << (uint(d4) % 32)
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53])))
	gn = *(*int32)(unsafe.Add(a, uint32(gm<<(uint(av)%32))+uint32(_consts[54])))
	I = gn * (b2 - b5) << (uint(av) % 32)
	gp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[55])))
	gq = *(*int32)(unsafe.Add(a, uint32(gp<<(uint(av)%32))+uint32(_consts[54])))
	a4 = gq * (b1 - b4) << (uint(d4) % 32)
	if int32(1)<<(uint(d3)%32)&4292 != 0 {
		goto au
	}
	gr = base.B2i32(I < aw)
	if I < aw {
		goto av
	}
	d6 = I
aw:
	if d6 < a4 {
		goto ax
	}
	if I < aw {
		goto ay
	}
	d7 = 1
az:
	d8 = d7
aA:
	switch d8 - 1 {
	case 0:
		goto aB
	case 1:
		goto w
	default:
	}
ax:
	d9 = base.I32_div_s(b4+b1, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
x:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	K = *(*int32)(unsafe.Add(a, uint32(gs)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax <= b8 {
		goto h
	}
	if y < J {
		goto h
	}
	if l < f {
		goto h
	}
	X = b8
aC:
	gt = *(*int32)(unsafe.Add(a, uint32(K+X<<2)))
	a5 = J
aD:
	b9 = gt + f<<1 + a5<<6
	ec = l - f + 1
aE:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if gu != 0 {
		goto aF
	}
	ed = ec - 1
	if ed != 0 {
		b9 = b9 + 2
		ec = ed
		goto aE
	}
	if a5 != y {
		a5 = a5 + 1
		goto aD
	}
	if X != ax {
		X = X + 1
		goto aC
	}
h:
	i = b8
aG:
	if ax <= i {
		goto i
	}
	if y < J {
		goto i
	}
	if l < f {
		goto i
	}
	Y = ax
aH:
	gv = *(*int32)(unsafe.Add(a, uint32(K+Y<<2)))
	a6 = J
aI:
	ca = gv + f<<1 + a6<<6
	ee = l - f + 1
aJ:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if gw != 0 {
		goto aK
	}
	ef = ee - 1
	if ef != 0 {
		ca = ca + 2
		ee = ef
		goto aJ
	}
	if a6 != y {
		a6 = a6 + 1
		goto aI
	}
	if i < Y {
		Y = Y - 1
		goto aH
	}
i:
	q = ax
aL:
	if y <= J {
		goto j
	}
	if q < i {
		goto j
	}
	if l < f {
		goto j
	}
	Z = J
aM:
	a7 = i
aN:
	gx = *(*int32)(unsafe.Add(a, uint32(K+a7<<2)))
	cb = gx + Z<<6 + f<<1
	eg = l - f + 1
aO:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if gy != 0 {
		goto aP
	}
	eh = eg - 1
	if eh != 0 {
		cb = cb + 2
		eg = eh
		goto aO
	}
	if q != a7 {
		a7 = a7 + 1
		goto aN
	}
	if y != Z {
		Z = Z + 1
		goto aM
	}
j:
	r = J
aQ:
	if y <= r {
		goto k
	}
	if q < i {
		goto k
	}
	if l < f {
		goto k
	}
	aa = y
aR:
	a8 = i
aS:
	gz = *(*int32)(unsafe.Add(a, uint32(K+a8<<2)))
	cc = gz + aa<<6 + f<<1
	ei = l - f + 1
aT:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if gA != 0 {
		goto aU
	}
	ej = ei - 1
	if ej != 0 {
		cc = cc + 2
		ei = ej
		goto aT
	}
	if a8 != q {
		a8 = a8 + 1
		goto aS
	}
	if r < aa {
		aa = aa - 1
		goto aR
	}
k:
	E = y
aV:
	if l <= f {
		goto l
	}
	if q < i {
		goto l
	}
	if E < r {
		goto l
	}
	ab = f
aW:
	a9 = i
aX:
	gB = *(*int32)(unsafe.Add(a, uint32(K+a9<<2)))
	cd = gB + r<<6 + ab<<1
	ek = E - r + 1
aY:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if gC != 0 {
		goto aZ
	}
	el = ek - 1
	if el != 0 {
		cd = cd - -64
		ek = el
		goto aY
	}
	if a9 != q {
		a9 = a9 + 1
		goto aX
	}
	if ab != l {
		ab = ab + 1
		goto aW
	}
l:
	z = f
a0:
	if l <= z {
		goto m
	}
	if q < i {
		goto m
	}
	if E < r {
		goto m
	}
	ac = l
a1:
	ba = i
a2:
	gD = *(*int32)(unsafe.Add(a, uint32(K+ba<<2)))
	ce = gD + r<<6 + ac<<1
	em = E - r + 1
a3:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if gE != 0 {
		goto a4
	}
	en = em - 1
	if en != 0 {
		ce = ce - -64
		em = en
		goto a3
	}
	if ba != q {
		ba = ba + 1
		goto a2
	}
	if z < ac {
		ac = ac - 1
		goto a1
	}
m:
	bb = l
a5:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ay = 2
	cf = gF << (uint(ay) % 32)
	gG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[53])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG<<(uint(ay)%32))+uint32(_consts[54])))
	eo = gH * (E - r) << (uint(ay) % 32)
	gI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[55])))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI<<(uint(ay)%32))+uint32(_consts[54])))
	ep = 3
	eq = gJ * (q - i) << (uint(ep) % 32)
	er = bb - z
	gK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[56])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<(uint(ay)%32))+uint32(_consts[54])))
	es = er * gL << (uint(ep) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eo*eo + eq*eq + es*es
	cg = 0
	if q < i {
		cn = cg
		goto y
	}
	if E < r {
		cn = cg
		goto y
	}
	et = bb + 1
	eu = 3
	ev = (et - z) & eu
	ch = cg
	bc = i
a6:
	if z <= bb {
		goto a7
	}
	cm = ch
a8:
	if bc != q {
		ch = cm
		bc = bc + 1
		goto a6
	}
	cn = cm
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	N = *(*int32)(unsafe.Add(a, uint32(gS)+28))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if az <= co {
		goto n
	}
	if A < L {
		goto n
	}
	if n < g {
		goto n
	}
	ae = co
a9:
	gT = *(*int32)(unsafe.Add(a, uint32(N+ae<<2)))
	bf = L
ba:
	cp = gT + g<<1 + bf<<6
	eM = n - g + 1
bb:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if gU != 0 {
		goto bc
	}
	eN = eM - 1
	if eN != 0 {
		cp = cp + 2
		eM = eN
		goto bb
	}
	if bf != A {
		bf = bf + 1
		goto ba
	}
	if ae != az {
		ae = ae + 1
		goto a9
	}
n:
	j = co
bd:
	if az <= j {
		goto o
	}
	if A < L {
		goto o
	}
	if n < g {
		goto o
	}
	af = az
be:
	gV = *(*int32)(unsafe.Add(a, uint32(N+af<<2)))
	bg = L
bf:
	cq = gV + g<<1 + bg<<6
	eO = n - g + 1
bg:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if gW != 0 {
		goto bh
	}
	eP = eO - 1
	if eP != 0 {
		cq = cq + 2
		eO = eP
		goto bg
	}
	if bg != A {
		bg = bg + 1
		goto bf
	}
	if j < af {
		af = af - 1
		goto be
	}
o:
	s = az
bi:
	if A <= L {
		goto p
	}
	if s < j {
		goto p
	}
	if n < g {
		goto p
	}
	ag = L
bj:
	bh = j
bk:
	gX = *(*int32)(unsafe.Add(a, uint32(N+bh<<2)))
	cr = gX + ag<<6 + g<<1
	eQ = n - g + 1
bl:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if gY != 0 {
		goto bm
	}
	eR = eQ - 1
	if eR != 0 {
		cr = cr + 2
		eQ = eR
		goto bl
	}
	if s != bh {
		bh = bh + 1
		goto bk
	}
	if A != ag {
		ag = ag + 1
		goto bj
	}
p:
	t = L
bn:
	if A <= t {
		goto q
	}
	if s < j {
		goto q
	}
	if n < g {
		goto q
	}
	ah = A
bo:
	bi = j
bp:
	gZ = *(*int32)(unsafe.Add(a, uint32(N+bi<<2)))
	cs = gZ + ah<<6 + g<<1
	eS = n - g + 1
bq:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	if g0 != 0 {
		goto br
	}
	eT = eS - 1
	if eT != 0 {
		cs = cs + 2
		eS = eT
		goto bq
	}
	if bi != s {
		bi = bi + 1
		goto bp
	}
	if t < ah {
		ah = ah - 1
		goto bo
	}
q:
	F = A
bs:
	if n <= g {
		goto r
	}
	if s < j {
		goto r
	}
	if F < t {
		goto r
	}
	ai = g
bt:
	bj = j
bu:
	g1 = *(*int32)(unsafe.Add(a, uint32(N+bj<<2)))
	ct = g1 + t<<6 + ai<<1
	eU = F - t + 1
bv:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if g2 != 0 {
		goto bw
	}
	eV = eU - 1
	if eV != 0 {
		ct = ct - -64
		eU = eV
		goto bv
	}
	if bj != s {
		bj = bj + 1
		goto bu
	}
	if ai != n {
		ai = ai + 1
		goto bt
	}
r:
	B = g
bx:
	if n <= B {
		goto s
	}
	if s < j {
		goto s
	}
	if F < t {
		goto s
	}
	aj = n
by:
	bk = j
bz:
	g3 = *(*int32)(unsafe.Add(a, uint32(N+bk<<2)))
	cu = g3 + t<<6 + aj<<1
	eW = F - t + 1
bA:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if g4 != 0 {
		goto bB
	}
	eX = eW - 1
	if eX != 0 {
		cu = cu - -64
		eW = eX
		goto bA
	}
	if bk != s {
		bk = bk + 1
		goto bz
	}
	if B < aj {
		aj = aj - 1
		goto by
	}
s:
	bl = n
bC:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aA = 2
	cv = g5 << (uint(aA) % 32)
	g6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[53])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6<<(uint(aA)%32))+uint32(_consts[54])))
	eY = g7 * (F - t) << (uint(aA) % 32)
	g8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[55])))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8<<(uint(aA)%32))+uint32(_consts[54])))
	eZ = 3
	e0 = g9 * (s - j) << (uint(eZ) % 32)
	e1 = bl - B
	ha = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[56])))
	hb = *(*int32)(unsafe.Add(a, uint32(ha<<(uint(aA)%32))+uint32(_consts[54])))
	e2 = e1 * hb << (uint(eZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eY*eY + e0*e0 + e2*e2
	cw = 0
	if s < j {
		cD = cw
		goto z
	}
	if F < t {
		cD = cw
		goto z
	}
	e3 = bl + 1
	e4 = 3
	e5 = (e3 - B) & e4
	cx = cw
	bm = j
bD:
	if B <= bl {
		goto bE
	}
	cC = cx
bF:
	if bm != s {
		cx = cC
		bm = bm + 1
		goto bD
	}
	cD = cC
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cD
	cE = 1
	fm = x + cE
	if fm != an {
		x = fm
		aR = aR + cE
		bS = bS + cE
		goto al
	}
	aB = an
v:
	al = bA
bG:
	am = c + al<<5
	fn = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if fo < fn {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(am)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bp < O {
		goto B
	}
	hi = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(am)))
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+28))
	cF = 1
	bq = 0
	fp = bq
	fq = bq
	fr = bq
	fs = bq
	aC = hj
bH:
	hm = *(*int32)(unsafe.Add(a, uint32(hl+aC<<2)))
	cG = aC<<3 | 4
	br = fp
	bs = fq
	bt = fr
	bu = fs
	aD = fn
bI:
	ft = 2
	cH = aD<<(uint(ft)%32) | ft
	cI = hm + O<<1 + aD<<6
	if (O+bp)&cF != 0 {
		goto bJ
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if aE != 0 {
		goto bK
	}
	fu = br
	fv = bs
	fw = bt
	fx = bu
bL:
	fy = cI + 2
	cJ = fu
	cK = fv
	cL = fw
	cM = fx
	cN = O + cF
bM:
	if O != bp {
		goto bN
	}
	P = cJ
	bx = cK
	by = cL
	bz = cM
bO:
	if aD != fo {
		br = P
		bs = bx
		bt = by
		bu = bz
		aD = aD + 1
		goto bI
	}
	if aC != hi {
		fp = P
		fq = bx
		fr = by
		fs = bz
		aC = aC + 1
		goto bH
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	fB = 1
	c0 = P >> (uint(fB) % 32)
	hp = base.I32_div_s(bz+c0, P)
	*(*uint8)(unsafe.Add(a, uint32(ho+al))) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	hs = base.I32_div_s(c0+by, P)
	*(*uint8)(unsafe.Add(a, uint32(hr+al))) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+8))
	hv = base.I32_div_s(c0+bx, P)
	*(*uint8)(unsafe.Add(a, uint32(hu+al))) = uint8(hv)
	fC = al + fB
	if fC != aB {
		al = fC
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aB
	fD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fD)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(fD)+20)) = 96
	hw = *(*int32)(unsafe.Add(a, uint32(l0)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	m.T0[hx].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+32)) = 1
	hz = m.G0
	m.G0 = hz + 32
	return
D:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	return
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	h = Q
	goto I
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	o = R
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	p = S
	goto S
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	C = T
	goto X
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	w = U
	goto ac
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aN = V
	goto ah
aj:
	f5 = *(*int32)(unsafe.Add(a, uint32(H+aO<<2)))
	bM = bL
	aP = p
bP:
	dl = f5 + w<<1 + aP<<6
	if dk == 0 {
		goto bQ
	}
	bN = dl
	dm = w
	dn = bM
	do = dk
bR:
	dp = bN + 2
	dq = 1
	dr = dm + dq
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	ds = dn + base.B2i32(f6 != 0)
	dt = do - dq
	if dt != 0 {
		bN = dp
		dm = dr
		dn = ds
		do = dt
		goto bR
	}
	du = dp
	dv = dr
	bO = ds
bS:
	if base.B2i32(uint32(dg) < uint32(dj)) == 0 {
		goto bT
	}
	bP = bO
bU:
	if aP != C {
		bM = bP
		aP = aP + 1
		goto bP
	}
	bQ = bP
	goto ak
bQ:
	du = dl
	dv = w
	bO = bM
	goto bS
bT:
	W = du
	dw = di - dv
	dx = bO
bV:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aQ = 0
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(W+2))))
	dy = 4
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(W+dy))))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(W+6))))
	dz = dx + base.B2i32(f7 != aQ) + base.B2i32(f8 != aQ) + base.B2i32(f9 != aQ) + base.B2i32(ga != aQ)
	dA = dw - dy
	if dA != 0 {
		W = W + 8
		dw = dA
		dx = dz
		goto bV
	}
	bP = dz
	goto bU
C:
	gi = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	if gi <= d1 {
		b = b0
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if 0 < gj {
		goto bW
	}
	d2 = b0
bX:
	b = d2
	goto a
bY:
	dR = 0
	D = c
	bV = dR
	a0 = dR
	dS = x & -2
bZ:
	dT = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if a0 < dT {
		goto b0
	}
	bX = bV
	a1 = a0
b1:
	dW = *(*int32)(unsafe.Add(a, uint32(D+60)))
	if a1 < dW {
		goto b2
	}
	a2 = bX
	bZ = a1
b3:
	dZ = D - -64
	d0 = dS - 2
	if d0 != 0 {
		D = dZ
		bV = a2
		a0 = bZ
		dS = d0
		goto bZ
	}
	if x&1 == 0 {
		b = a2
		goto a
	}
	a3 = dZ
	b0 = a2
	d1 = bZ
	goto C
am:
	if aR != 0 {
		goto bY
	}
	dC = 0
	a3 = c
	b0 = dC
	d1 = dC
	goto C
an:
	u = c
	dD = aS
	aq = aS
	dE = x & -4
b4:
	aT = *(*int32)(unsafe.Add(a, uint32(u+120)))
	aU = *(*int32)(unsafe.Add(a, uint32(u+88)))
	aV = *(*int32)(unsafe.Add(a, uint32(u+56)))
	aW = *(*int32)(unsafe.Add(a, uint32(u+24)))
	gb = base.B2i32(aq < aW)
	if aq < aW {
		goto b5
	}
	ar = aq
b6:
	gc = base.B2i32(ar < aV)
	if ar < aV {
		goto b7
	}
	as = ar
b8:
	gd = base.B2i32(as < aU)
	if as < aU {
		goto b9
	}
	at = as
ca:
	ge = base.B2i32(at < aT)
	if at < aT {
		goto cb
	}
	bT = at
cc:
	if aq < aW {
		goto cd
	}
	dF = dD
ce:
	if ar < aV {
		goto cf
	}
	dG = dF
cg:
	if as < aU {
		goto ch
	}
	dH = dG
ci:
	if at < aT {
		goto cj
	}
	aX = dH
ck:
	dI = u + 128
	dJ = dE - 4
	if dJ != 0 {
		u = dI
		dD = aX
		aq = bT
		dE = dJ
		goto b4
	}
	if x&3 == 0 {
		b = aX
		goto a
	}
	dK = dI
	dL = aX
	dM = bT
	goto ao
b5:
	ar = aW
	goto b6
b7:
	as = aV
	goto b8
b9:
	at = aU
	goto ca
cb:
	bT = aT
	goto cc
cd:
	dF = u
	goto ce
cf:
	dG = u + 32
	goto cg
ch:
	dH = u - -64
	goto ci
cj:
	aX = u + 96
	goto ck
aq:
	dP = aZ
	goto ar
as:
	bU = aY
	goto at
b0:
	bW = *(*int32)(unsafe.Add(a, uint32(D+24)))
	gg = base.B2i32(0 < bW)
	if 0 < bW {
		goto cl
	}
	dU = bV
cm:
	if 0 < bW {
		goto cn
	}
	dV = a0
co:
	bX = dU
	a1 = dV
	goto b1
cl:
	dU = D
	goto cm
cn:
	dV = dT
	goto co
b2:
	bY = *(*int32)(unsafe.Add(a, uint32(D+56)))
	gh = base.B2i32(0 < bY)
	if 0 < bY {
		goto cp
	}
	dX = bX
cq:
	if 0 < bY {
		goto cr
	}
	dY = a1
cs:
	a2 = dX
	bZ = dY
	goto b3
cp:
	dX = D + 32
	goto cq
cr:
	dY = dW
	goto cs
bW:
	d2 = a3
	goto bX
w:
	eb = base.I32_div_s(b3+b6, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eb + 1
	goto x
aB:
	ea = base.I32_div_s(b5+b2, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ea + 1
	goto x
au:
	if I < a4 {
		goto ct
	}
	d5 = I
cu:
	if d5 < aw {
		goto w
	}
	d8 = base.B2i32(a4 <= I)
	goto aA
ct:
	d5 = a4
	goto cu
av:
	d6 = aw
	goto aw
ay:
	d7 = 2
	goto az
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	i = X
	goto aG
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	q = Y
	goto aL
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	r = Z
	goto aQ
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	E = aa
	goto aV
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	z = ab
	goto a0
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	bb = ac
	goto a5
a7:
	gM = *(*int32)(unsafe.Add(a, uint32(K+bc<<2)))
	ci = ch
	bd = r
cv:
	ew = gM + z<<1 + bd<<6
	if ev == 0 {
		goto cw
	}
	cj = ew
	ex = z
	ey = ci
	ez = ev
cx:
	eA = cj + 2
	eB = 1
	eC = ex + eB
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	eD = ey + base.B2i32(gN != 0)
	eE = ez - eB
	if eE != 0 {
		cj = eA
		ex = eC
		ey = eD
		ez = eE
		goto cx
	}
	eF = eA
	eG = eC
	ck = eD
cy:
	if base.B2i32(uint32(er) < uint32(eu)) == 0 {
		goto cz
	}
	cl = ck
cA:
	if bd != E {
		ci = cl
		bd = bd + 1
		goto cv
	}
	cm = cl
	goto a8
cw:
	eF = ew
	eG = z
	ck = ci
	goto cy
cz:
	ad = eF
	eH = et - eG
	eI = ck
cB:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	be = 0
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	eJ = 4
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ad+eJ))))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(ad+6))))
	eK = eI + base.B2i32(gO != be) + base.B2i32(gP != be) + base.B2i32(gQ != be) + base.B2i32(gR != be)
	eL = eH - eJ
	if eL != 0 {
		ad = ad + 8
		eH = eL
		eI = eK
		goto cB
	}
	cl = eK
	goto cA
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	j = ae
	goto bd
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	s = af
	goto bi
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	t = ag
	goto bn
br:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	F = ah
	goto bs
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	B = ai
	goto bx
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	bl = aj
	goto bC
bE:
	hc = *(*int32)(unsafe.Add(a, uint32(N+bm<<2)))
	cy = cx
	bn = t
cC:
	e6 = hc + B<<1 + bn<<6
	if e5 == 0 {
		goto cD
	}
	cz = e6
	e7 = B
	e8 = cy
	e9 = e5
cE:
	fa = cz + 2
	fb = 1
	fc = e7 + fb
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	fd = e8 + base.B2i32(hd != 0)
	fe = e9 - fb
	if fe != 0 {
		cz = fa
		e7 = fc
		e8 = fd
		e9 = fe
		goto cE
	}
	ff = fa
	fg = fc
	cA = fd
cF:
	if base.B2i32(uint32(e1) < uint32(e4)) == 0 {
		goto cG
	}
	cB = cA
cH:
	if bn != F {
		cy = cB
		bn = bn + 1
		goto cC
	}
	cC = cB
	goto bF
cD:
	ff = e6
	fg = B
	cA = cy
	goto cF
cG:
	ak = ff
	fh = e3 - fg
	fi = cA
cI:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bo = 0
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	fj = 4
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(ak+fj))))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(ak+6))))
	fk = fi + base.B2i32(he != bo) + base.B2i32(hf != bo) + base.B2i32(hg != bo) + base.B2i32(hh != bo)
	fl = fh - fj
	if fl != 0 {
		ak = ak + 8
		fh = fl
		fi = fk
		goto cI
	}
	cB = fk
	goto cH
B:
	goto B
A:
	goto A
bJ:
	fy = cI
	cJ = br
	cK = bs
	cL = bt
	cM = bu
	cN = O
	goto bM
bK:
	fu = aE + br
	fv = aE*(O<<3|4) + bs
	fw = aE*cH + bt
	fx = aE*cG + bu
	goto bL
bN:
	bv = fy
	bw = cN<<3 + 12
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	fz = bp + cF - cN
cJ:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if aF != 0 {
		goto cK
	}
	cS = cO
	cT = cP
	cU = cQ
	cV = cR
cL:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bv+2))))
	if aG != 0 {
		goto cM
	}
	cW = cS
	cX = cT
	cY = cU
	cZ = cV
cN:
	fA = fz - 2
	if fA != 0 {
		bv = bv + 4
		bw = bw + 16
		cO = cW
		cP = cX
		cQ = cY
		cR = cZ
		fz = fA
		goto cJ
	}
	P = cW
	bx = cX
	by = cY
	bz = cZ
	goto bO
cK:
	cS = aF + cO
	cT = (bw-8)*aF + cP
	cU = aF*cH + cQ
	cV = aF*cG + cR
	goto cL
cM:
	cW = aG + cS
	cX = aG*bw + cT
	cY = aG*cH + cU
	cZ = aG*cG + cV
	goto cN
}
func Fn22752(m *base.Module, l0 int32) {
	a := m.M
	var bA, fH, fI, bB, fJ, am, fK, fL, c, fM, k, e, v, G, fN, H int32
	var an, bC, Q, fO, aB, bD, c4, fP, c5, h, R, fQ, aC, bE, c6, fR int32
	var c7, o, S, aD, fS, bF, c8, fT, c9, p, T, aE, fU, bG, da, fV int32
	var db, C, U, aF, fW, bH, dc, fX, dd, w, V, aG, fY, bI, de, fZ int32
	var df, aH, f0, aI, bJ, f1, f2, dg, f3, f4, dh, di, dj, f5, f6, dk int32
	var bK, dl, dm, dn, bL, aJ, f7, bM, aK, do, bN, dp, dq, dr, ds, dt int32
	var du, f8, dv, dw, dx, dy, bO, W, dz, dA, f9, aL, ga, dB, gb, gc int32
	var dC, dD, bP, bQ, bR, dE, x, aM, bS, dF, aN, u, dG, ao, dH, aO int32
	var aP, aQ, aR, gd, ap, ge, aq, gf, ar, gg, bT, dI, dJ, dK, aS, dL int32
	var dM, dN, dO, dP, aT, dQ, as, dR, aU, gh, dS, bU, dT, dU, D, bV int32
	var aV, dV, dW, bW, gi, dX, dY, bX, aW, dZ, bY, gj, d0, d1, aX, bZ int32
	var d2, d3, aY, b0, d4, gk, gl, d5, b, d, b1, b2, b3, b4, b5, b6 int32
	var d6, aZ, b7, gm, gn, d7, at, gp, gq, I, gr, gs, a0, d8, gt, d9 int32
	var ea, eb, ec, ed, ee, l, f, y, J, gu, K, au, b8, X, gv, a1 int32
	var b9, ef, gw, eg, i, Y, gx, a2, ca, eh, gy, ei, q, Z, a3, gz int32
	var cb, ej, gA, ek, r, aa, a4, gB, cc, el, gC, em, E, ab, a5, gD int32
	var cd, en, gE, eo, z, ac, a6, gF, ce, ep, gG, eq, a7, gH, a8, cf int32
	var gI, gJ, er, gK, gL, es, et, eu, gM, gN, ev, cg, ew, ex, ey, ch int32
	var a9, gO, ci, ba, ez, cj, eA, eB, eC, eD, eE, eF, gP, eG, eH, eI int32
	var eJ, ck, ad, eK, eL, gQ, bb, gR, eM, gS, gT, eN, eO, cl, cm, cn int32
	var n, g, A, L, gU, N, av, co, ae, gV, bc, cp, eP, gW, eQ, j int32
	var af, gX, bd, cq, eR, gY, eS, s, ag, be, gZ, cr, eT, g0, eU, t int32
	var ah, bf, g1, cs, eV, g2, eW, F, ai, bg, g3, ct, eX, g4, eY, B int32
	var aj, bh, g5, cu, eZ, g6, e0, bi, g7, bj, cv, g8, g9, e1, ha, hb int32
	var e2, e3, e4, hc, hd, e5, cw, e6, e7, e8, cx, bk, he, cy, bl, e9 int32
	var cz, fa, fb, fc, fd, fe, ff, hf, fg, fh, fi, fj, cA, ak, fk, fl int32
	var hg, bm, hh, fm, hi, hj, fn, fo, cB, cC, cD, cE, fp, aw, hk, hl int32
	var bn, al, fq, fr, O, bo, hm, hn, cF, bp, fs, ft, fu, fv, ax, ho int32
	var cG, bq, br, bs, bt, bu, fw, cH, cI, ay, fx, fy, fz, fA, fB, cJ int32
	var cK, cL, cM, cN, bv, bw, cO, cP, cQ, cR, fC, az, cS, cT, cU, cV int32
	var aA, cW, cX, cY, cZ, fD, P, bx, by, bz, c0, c1, c2, hp, c3, hq int32
	var hr, hs, ht, hu, fE, fF, hv, hw, hx, hy int32
	var fG int64
	_, _, _, _, _, _, _, _ = gd, ge, gf, gg, gh, gi, gj, gt
	bA = 0
	fH = m.G0
	m.G0 = fH - 32
	fI = m.G0
	if fI < bA {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	fJ = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fJ
	am = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	c = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, am<<5)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto t
	}
	fG = 133143986176
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fG
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 270582939648
	*(*int64)(unsafe.Add(a, uint32(c))) = fG
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	H = *(*int32)(unsafe.Add(a, uint32(fN)+28))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= bC {
		goto b
	}
	if v < G {
		goto b
	}
	if k < e {
		goto b
	}
	Q = bC
E:
	fO = *(*int32)(unsafe.Add(a, uint32(H+Q<<2)))
	aB = G
F:
	bD = fO + e<<1 + aB<<6
	c4 = k - e + 1
G:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if fP != 0 {
		goto H
	}
	c5 = c4 - 1
	if c5 != 0 {
		bD = bD + 2
		c4 = c5
		goto G
	}
	if aB != v {
		aB = aB + 1
		goto F
	}
	if Q != an {
		Q = Q + 1
		goto E
	}
b:
	h = bC
I:
	if an <= h {
		goto c
	}
	if v < G {
		goto c
	}
	if k < e {
		goto c
	}
	R = an
J:
	fQ = *(*int32)(unsafe.Add(a, uint32(H+R<<2)))
	aC = G
K:
	bE = fQ + e<<1 + aC<<6
	c6 = k - e + 1
L:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if fR != 0 {
		goto M
	}
	c7 = c6 - 1
	if c7 != 0 {
		bE = bE + 2
		c6 = c7
		goto L
	}
	if aC != v {
		aC = aC + 1
		goto K
	}
	if h < R {
		R = R - 1
		goto J
	}
c:
	o = an
N:
	if v <= G {
		goto d
	}
	if o < h {
		goto d
	}
	if k < e {
		goto d
	}
	S = G
O:
	aD = h
P:
	fS = *(*int32)(unsafe.Add(a, uint32(H+aD<<2)))
	bF = fS + S<<6 + e<<1
	c8 = k - e + 1
Q:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if fT != 0 {
		goto R
	}
	c9 = c8 - 1
	if c9 != 0 {
		bF = bF + 2
		c8 = c9
		goto Q
	}
	if o != aD {
		aD = aD + 1
		goto P
	}
	if v != S {
		S = S + 1
		goto O
	}
d:
	p = G
S:
	if v <= p {
		goto e
	}
	if o < h {
		goto e
	}
	if k < e {
		goto e
	}
	T = v
T:
	aE = h
U:
	fU = *(*int32)(unsafe.Add(a, uint32(H+aE<<2)))
	bG = fU + T<<6 + e<<1
	da = k - e + 1
V:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if fV != 0 {
		goto W
	}
	db = da - 1
	if db != 0 {
		bG = bG + 2
		da = db
		goto V
	}
	if aE != o {
		aE = aE + 1
		goto U
	}
	if p < T {
		T = T - 1
		goto T
	}
e:
	C = v
X:
	if k <= e {
		goto f
	}
	if o < h {
		goto f
	}
	if C < p {
		goto f
	}
	U = e
Y:
	aF = h
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(H+aF<<2)))
	bH = fW + p<<6 + U<<1
	dc = C - p + 1
aa:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if fX != 0 {
		goto ab
	}
	dd = dc - 1
	if dd != 0 {
		bH = bH - -64
		dc = dd
		goto aa
	}
	if aF != o {
		aF = aF + 1
		goto Z
	}
	if U != k {
		U = U + 1
		goto Y
	}
f:
	w = e
ac:
	if k <= w {
		goto g
	}
	if o < h {
		goto g
	}
	if C < p {
		goto g
	}
	V = k
ad:
	aG = h
ae:
	fY = *(*int32)(unsafe.Add(a, uint32(H+aG<<2)))
	bI = fY + p<<6 + V<<1
	de = C - p + 1
af:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if fZ != 0 {
		goto ag
	}
	df = de - 1
	if df != 0 {
		bI = bI - -64
		de = df
		goto af
	}
	if aG != o {
		aG = aG + 1
		goto ae
	}
	if w < V {
		V = V - 1
		goto ad
	}
g:
	aH = k
ah:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aI = 2
	bJ = f0 << (uint(aI) % 32)
	f1 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[57])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1<<(uint(aI)%32))+uint32(_consts[58])))
	dg = f2 * (C - p) << 6
	f3 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[59])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3<<(uint(aI)%32))+uint32(_consts[58])))
	dh = 7
	di = f4 * (o - h) << (uint(dh) % 32)
	dj = aH - w
	f5 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[60])))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5<<(uint(aI)%32))+uint32(_consts[58])))
	dk = dj * f6 << (uint(dh) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dg*dg + di*di + dk*dk
	bK = 0
	if o < h {
		bR = bK
		goto u
	}
	if C < p {
		bR = bK
		goto u
	}
	dl = aH + 1
	dm = 3
	dn = (dl - w) & dm
	bL = bK
	aJ = h
ai:
	if w <= aH {
		goto aj
	}
	bQ = bL
ak:
	if aJ != o {
		bL = bQ
		aJ = aJ + 1
		goto ai
	}
	bR = bQ
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	dE = 1
	if am < 2 {
		aw = dE
		goto v
	}
	x = dE
	aM = bA
	bS = 1
al:
	if x<<1 <= am {
		goto am
	}
	aN = 0
	if 3 <= uint32(aM) {
		goto an
	}
	dN = c
	dO = aN
	dP = aN
ao:
	aT = dN
	dQ = dO
	as = dP
	dR = bS & 3
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	gh = base.B2i32(as < aU)
	if as < aU {
		goto aq
	}
	dS = as
ar:
	if as < aU {
		goto as
	}
	bU = dQ
at:
	dT = dR - 1
	if dT != 0 {
		aT = aT + 32
		dQ = bU
		as = dS
		dR = dT
		goto ap
	}
	b = bU
a:
	if b == 0 {
		aw = x
		goto v
	}
	d = c + x<<5
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aZ = 2
	b7 = d6 << (uint(aZ) % 32)
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[60])))
	gn = *(*int32)(unsafe.Add(a, uint32(gm<<(uint(aZ)%32))+uint32(_consts[58])))
	d7 = 7
	at = gn * (b3 - b6) << (uint(d7) % 32)
	gp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[57])))
	gq = *(*int32)(unsafe.Add(a, uint32(gp<<(uint(aZ)%32))+uint32(_consts[58])))
	I = gq * (b2 - b5) << 6
	gr = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[59])))
	gs = *(*int32)(unsafe.Add(a, uint32(gr<<(uint(aZ)%32))+uint32(_consts[58])))
	a0 = gs * (b1 - b4) << (uint(d7) % 32)
	if int32(1)<<(uint(d6)%32)&4292 != 0 {
		goto au
	}
	gt = base.B2i32(I < at)
	if I < at {
		goto av
	}
	d9 = I
aw:
	if d9 < a0 {
		goto ax
	}
	if I < at {
		goto ay
	}
	ea = 1
az:
	eb = ea
aA:
	switch eb - 1 {
	case 0:
		goto aB
	case 1:
		goto w
	default:
	}
ax:
	ec = base.I32_div_s(b4+b1, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
x:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	K = *(*int32)(unsafe.Add(a, uint32(gu)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if au <= b8 {
		goto h
	}
	if y < J {
		goto h
	}
	if l < f {
		goto h
	}
	X = b8
aC:
	gv = *(*int32)(unsafe.Add(a, uint32(K+X<<2)))
	a1 = J
aD:
	b9 = gv + f<<1 + a1<<6
	ef = l - f + 1
aE:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if gw != 0 {
		goto aF
	}
	eg = ef - 1
	if eg != 0 {
		b9 = b9 + 2
		ef = eg
		goto aE
	}
	if a1 != y {
		a1 = a1 + 1
		goto aD
	}
	if X != au {
		X = X + 1
		goto aC
	}
h:
	i = b8
aG:
	if au <= i {
		goto i
	}
	if y < J {
		goto i
	}
	if l < f {
		goto i
	}
	Y = au
aH:
	gx = *(*int32)(unsafe.Add(a, uint32(K+Y<<2)))
	a2 = J
aI:
	ca = gx + f<<1 + a2<<6
	eh = l - f + 1
aJ:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if gy != 0 {
		goto aK
	}
	ei = eh - 1
	if ei != 0 {
		ca = ca + 2
		eh = ei
		goto aJ
	}
	if a2 != y {
		a2 = a2 + 1
		goto aI
	}
	if i < Y {
		Y = Y - 1
		goto aH
	}
i:
	q = au
aL:
	if y <= J {
		goto j
	}
	if q < i {
		goto j
	}
	if l < f {
		goto j
	}
	Z = J
aM:
	a3 = i
aN:
	gz = *(*int32)(unsafe.Add(a, uint32(K+a3<<2)))
	cb = gz + Z<<6 + f<<1
	ej = l - f + 1
aO:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if gA != 0 {
		goto aP
	}
	ek = ej - 1
	if ek != 0 {
		cb = cb + 2
		ej = ek
		goto aO
	}
	if q != a3 {
		a3 = a3 + 1
		goto aN
	}
	if y != Z {
		Z = Z + 1
		goto aM
	}
j:
	r = J
aQ:
	if y <= r {
		goto k
	}
	if q < i {
		goto k
	}
	if l < f {
		goto k
	}
	aa = y
aR:
	a4 = i
aS:
	gB = *(*int32)(unsafe.Add(a, uint32(K+a4<<2)))
	cc = gB + aa<<6 + f<<1
	el = l - f + 1
aT:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if gC != 0 {
		goto aU
	}
	em = el - 1
	if em != 0 {
		cc = cc + 2
		el = em
		goto aT
	}
	if a4 != q {
		a4 = a4 + 1
		goto aS
	}
	if r < aa {
		aa = aa - 1
		goto aR
	}
k:
	E = y
aV:
	if l <= f {
		goto l
	}
	if q < i {
		goto l
	}
	if E < r {
		goto l
	}
	ab = f
aW:
	a5 = i
aX:
	gD = *(*int32)(unsafe.Add(a, uint32(K+a5<<2)))
	cd = gD + r<<6 + ab<<1
	en = E - r + 1
aY:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if gE != 0 {
		goto aZ
	}
	eo = en - 1
	if eo != 0 {
		cd = cd - -64
		en = eo
		goto aY
	}
	if a5 != q {
		a5 = a5 + 1
		goto aX
	}
	if ab != l {
		ab = ab + 1
		goto aW
	}
l:
	z = f
a0:
	if l <= z {
		goto m
	}
	if q < i {
		goto m
	}
	if E < r {
		goto m
	}
	ac = l
a1:
	a6 = i
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(K+a6<<2)))
	ce = gF + r<<6 + ac<<1
	ep = E - r + 1
a3:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if gG != 0 {
		goto a4
	}
	eq = ep - 1
	if eq != 0 {
		ce = ce - -64
		ep = eq
		goto a3
	}
	if a6 != q {
		a6 = a6 + 1
		goto a2
	}
	if z < ac {
		ac = ac - 1
		goto a1
	}
m:
	a7 = l
a5:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a8 = 2
	cf = gH << (uint(a8) % 32)
	gI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[57])))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI<<(uint(a8)%32))+uint32(_consts[58])))
	er = gJ * (E - r) << 6
	gK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[59])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<(uint(a8)%32))+uint32(_consts[58])))
	es = 7
	et = gL * (q - i) << (uint(es) % 32)
	eu = a7 - z
	gM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[60])))
	gN = *(*int32)(unsafe.Add(a, uint32(gM<<(uint(a8)%32))+uint32(_consts[58])))
	ev = eu * gN << (uint(es) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er*er + et*et + ev*ev
	cg = 0
	if q < i {
		cn = cg
		goto y
	}
	if E < r {
		cn = cg
		goto y
	}
	ew = a7 + 1
	ex = 3
	ey = (ew - z) & ex
	ch = cg
	a9 = i
a6:
	if z <= a7 {
		goto a7
	}
	cm = ch
a8:
	if a9 != q {
		ch = cm
		a9 = a9 + 1
		goto a6
	}
	cn = cm
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	N = *(*int32)(unsafe.Add(a, uint32(gU)+28))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= co {
		goto n
	}
	if A < L {
		goto n
	}
	if n < g {
		goto n
	}
	ae = co
a9:
	gV = *(*int32)(unsafe.Add(a, uint32(N+ae<<2)))
	bc = L
ba:
	cp = gV + g<<1 + bc<<6
	eP = n - g + 1
bb:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if gW != 0 {
		goto bc
	}
	eQ = eP - 1
	if eQ != 0 {
		cp = cp + 2
		eP = eQ
		goto bb
	}
	if bc != A {
		bc = bc + 1
		goto ba
	}
	if ae != av {
		ae = ae + 1
		goto a9
	}
n:
	j = co
bd:
	if av <= j {
		goto o
	}
	if A < L {
		goto o
	}
	if n < g {
		goto o
	}
	af = av
be:
	gX = *(*int32)(unsafe.Add(a, uint32(N+af<<2)))
	bd = L
bf:
	cq = gX + g<<1 + bd<<6
	eR = n - g + 1
bg:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if gY != 0 {
		goto bh
	}
	eS = eR - 1
	if eS != 0 {
		cq = cq + 2
		eR = eS
		goto bg
	}
	if bd != A {
		bd = bd + 1
		goto bf
	}
	if j < af {
		af = af - 1
		goto be
	}
o:
	s = av
bi:
	if A <= L {
		goto p
	}
	if s < j {
		goto p
	}
	if n < g {
		goto p
	}
	ag = L
bj:
	be = j
bk:
	gZ = *(*int32)(unsafe.Add(a, uint32(N+be<<2)))
	cr = gZ + ag<<6 + g<<1
	eT = n - g + 1
bl:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if g0 != 0 {
		goto bm
	}
	eU = eT - 1
	if eU != 0 {
		cr = cr + 2
		eT = eU
		goto bl
	}
	if s != be {
		be = be + 1
		goto bk
	}
	if A != ag {
		ag = ag + 1
		goto bj
	}
p:
	t = L
bn:
	if A <= t {
		goto q
	}
	if s < j {
		goto q
	}
	if n < g {
		goto q
	}
	ah = A
bo:
	bf = j
bp:
	g1 = *(*int32)(unsafe.Add(a, uint32(N+bf<<2)))
	cs = g1 + ah<<6 + g<<1
	eV = n - g + 1
bq:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	if g2 != 0 {
		goto br
	}
	eW = eV - 1
	if eW != 0 {
		cs = cs + 2
		eV = eW
		goto bq
	}
	if bf != s {
		bf = bf + 1
		goto bp
	}
	if t < ah {
		ah = ah - 1
		goto bo
	}
q:
	F = A
bs:
	if n <= g {
		goto r
	}
	if s < j {
		goto r
	}
	if F < t {
		goto r
	}
	ai = g
bt:
	bg = j
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(N+bg<<2)))
	ct = g3 + t<<6 + ai<<1
	eX = F - t + 1
bv:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if g4 != 0 {
		goto bw
	}
	eY = eX - 1
	if eY != 0 {
		ct = ct - -64
		eX = eY
		goto bv
	}
	if bg != s {
		bg = bg + 1
		goto bu
	}
	if ai != n {
		ai = ai + 1
		goto bt
	}
r:
	B = g
bx:
	if n <= B {
		goto s
	}
	if s < j {
		goto s
	}
	if F < t {
		goto s
	}
	aj = n
by:
	bh = j
bz:
	g5 = *(*int32)(unsafe.Add(a, uint32(N+bh<<2)))
	cu = g5 + t<<6 + aj<<1
	eZ = F - t + 1
bA:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if g6 != 0 {
		goto bB
	}
	e0 = eZ - 1
	if e0 != 0 {
		cu = cu - -64
		eZ = e0
		goto bA
	}
	if bh != s {
		bh = bh + 1
		goto bz
	}
	if B < aj {
		aj = aj - 1
		goto by
	}
s:
	bi = n
bC:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bj = 2
	cv = g7 << (uint(bj) % 32)
	g8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[57])))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8<<(uint(bj)%32))+uint32(_consts[58])))
	e1 = g9 * (F - t) << 6
	ha = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[59])))
	hb = *(*int32)(unsafe.Add(a, uint32(ha<<(uint(bj)%32))+uint32(_consts[58])))
	e2 = 7
	e3 = hb * (s - j) << (uint(e2) % 32)
	e4 = bi - B
	hc = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[60])))
	hd = *(*int32)(unsafe.Add(a, uint32(hc<<(uint(bj)%32))+uint32(_consts[58])))
	e5 = e4 * hd << (uint(e2) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e1*e1 + e3*e3 + e5*e5
	cw = 0
	if s < j {
		cD = cw
		goto z
	}
	if F < t {
		cD = cw
		goto z
	}
	e6 = bi + 1
	e7 = 3
	e8 = (e6 - B) & e7
	cx = cw
	bk = j
bD:
	if B <= bi {
		goto bE
	}
	cC = cx
bF:
	if bk != s {
		cx = cC
		bk = bk + 1
		goto bD
	}
	cD = cC
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cD
	cE = 1
	fp = x + cE
	if fp != am {
		x = fp
		aM = aM + cE
		bS = bS + cE
		goto al
	}
	aw = am
v:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+28))
	bn = bA
bG:
	al = c + bn<<5
	fq = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if fr < fq {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bo < O {
		goto B
	}
	hm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(al)))
	cF = 1
	bp = 0
	fs = bp
	ft = bp
	fu = bp
	fv = bp
	ax = hn
bH:
	ho = *(*int32)(unsafe.Add(a, uint32(hl+ax<<2)))
	cG = ax<<7 | 64
	bq = fs
	br = ft
	bs = fu
	bt = fv
	bu = fq
bI:
	fw = bu << 6
	cH = fw | 32
	cI = fw + (ho + O<<1)
	if (O+bo)&cF != 0 {
		goto bJ
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if ay != 0 {
		goto bK
	}
	fx = bq
	fy = br
	fz = bs
	fA = bt
bL:
	fB = cI + 2
	cJ = fx
	cK = fy
	cL = fz
	cM = fA
	cN = O + cF
bM:
	if O != bo {
		goto bN
	}
	P = cJ
	bx = cK
	by = cL
	bz = cM
bO:
	if bu != fr {
		bq = P
		br = bx
		bs = by
		bt = bz
		bu = bu + 1
		goto bI
	}
	if ax != hm {
		fs = P
		ft = bx
		fu = by
		fv = bz
		ax = ax + 1
		goto bH
	}
	c0 = 1
	c1 = bn << (uint(c0) % 32)
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hp = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = P >> (uint(c0) % 32)
	hq = base.I32_div_s(bz+c3, P)
	*(*uint16)(unsafe.Add(a, uint32(c1+hp))) = uint16(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	hs = base.I32_div_s(c3+by, P)
	*(*uint16)(unsafe.Add(a, uint32(hr+c1))) = uint16(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	hu = base.I32_div_s(c3+bx, P)
	*(*uint16)(unsafe.Add(a, uint32(ht+c1))) = uint16(hu)
	fE = bn + c0
	if fE != aw {
		bn = fE
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aw
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(fF)+20)) = 96
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	m.T0[hw].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+32)) = 1
	hy = m.G0
	m.G0 = hy + 32
	return
D:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	return
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	h = Q
	goto I
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	o = R
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	p = S
	goto S
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	C = T
	goto X
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	w = U
	goto ac
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aH = V
	goto ah
aj:
	f7 = *(*int32)(unsafe.Add(a, uint32(H+aJ<<2)))
	bM = bL
	aK = p
bP:
	do = f7 + w<<1 + aK<<6
	if dn == 0 {
		goto bQ
	}
	bN = do
	dp = w
	dq = bM
	dr = dn
bR:
	ds = bN + 2
	dt = 1
	du = dp + dt
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	dv = dq + base.B2i32(f8 != 0)
	dw = dr - dt
	if dw != 0 {
		bN = ds
		dp = du
		dq = dv
		dr = dw
		goto bR
	}
	dx = ds
	dy = du
	bO = dv
bS:
	if base.B2i32(uint32(dj) < uint32(dm)) == 0 {
		goto bT
	}
	bP = bO
bU:
	if aK != C {
		bM = bP
		aK = aK + 1
		goto bP
	}
	bQ = bP
	goto ak
bQ:
	dx = do
	dy = w
	bO = bM
	goto bS
bT:
	W = dx
	dz = dl - dy
	dA = bO
bV:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aL = 0
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(W+2))))
	dB = 4
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(W+dB))))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(W+6))))
	dC = dA + base.B2i32(f9 != aL) + base.B2i32(ga != aL) + base.B2i32(gb != aL) + base.B2i32(gc != aL)
	dD = dz - dB
	if dD != 0 {
		W = W + 8
		dz = dD
		dA = dC
		goto bV
	}
	bP = dC
	goto bU
C:
	gk = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	if gk <= d4 {
		b = b0
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	if 0 < gl {
		goto bW
	}
	d5 = b0
bX:
	b = d5
	goto a
bY:
	dU = 0
	D = c
	bV = dU
	aV = dU
	dV = x & -2
bZ:
	dW = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if aV < dW {
		goto b0
	}
	bX = bV
	aW = aV
b1:
	dZ = *(*int32)(unsafe.Add(a, uint32(D+60)))
	if aW < dZ {
		goto b2
	}
	aX = bX
	bZ = aW
b3:
	d2 = D - -64
	d3 = dV - 2
	if d3 != 0 {
		D = d2
		bV = aX
		aV = bZ
		dV = d3
		goto bZ
	}
	if x&1 == 0 {
		b = aX
		goto a
	}
	aY = d2
	b0 = aX
	d4 = bZ
	goto C
am:
	if aM != 0 {
		goto bY
	}
	dF = 0
	aY = c
	b0 = dF
	d4 = dF
	goto C
an:
	u = c
	dG = aN
	ao = aN
	dH = x & -4
b4:
	aO = *(*int32)(unsafe.Add(a, uint32(u+120)))
	aP = *(*int32)(unsafe.Add(a, uint32(u+88)))
	aQ = *(*int32)(unsafe.Add(a, uint32(u+56)))
	aR = *(*int32)(unsafe.Add(a, uint32(u+24)))
	gd = base.B2i32(ao < aR)
	if ao < aR {
		goto b5
	}
	ap = ao
b6:
	ge = base.B2i32(ap < aQ)
	if ap < aQ {
		goto b7
	}
	aq = ap
b8:
	gf = base.B2i32(aq < aP)
	if aq < aP {
		goto b9
	}
	ar = aq
ca:
	gg = base.B2i32(ar < aO)
	if ar < aO {
		goto cb
	}
	bT = ar
cc:
	if ao < aR {
		goto cd
	}
	dI = dG
ce:
	if ap < aQ {
		goto cf
	}
	dJ = dI
cg:
	if aq < aP {
		goto ch
	}
	dK = dJ
ci:
	if ar < aO {
		goto cj
	}
	aS = dK
ck:
	dL = u + 128
	dM = dH - 4
	if dM != 0 {
		u = dL
		dG = aS
		ao = bT
		dH = dM
		goto b4
	}
	if x&3 == 0 {
		b = aS
		goto a
	}
	dN = dL
	dO = aS
	dP = bT
	goto ao
b5:
	ap = aR
	goto b6
b7:
	aq = aQ
	goto b8
b9:
	ar = aP
	goto ca
cb:
	bT = aO
	goto cc
cd:
	dI = u
	goto ce
cf:
	dJ = u + 32
	goto cg
ch:
	dK = u - -64
	goto ci
cj:
	aS = u + 96
	goto ck
aq:
	dS = aU
	goto ar
as:
	bU = aT
	goto at
b0:
	bW = *(*int32)(unsafe.Add(a, uint32(D+24)))
	gi = base.B2i32(0 < bW)
	if 0 < bW {
		goto cl
	}
	dX = bV
cm:
	if 0 < bW {
		goto cn
	}
	dY = aV
co:
	bX = dX
	aW = dY
	goto b1
cl:
	dX = D
	goto cm
cn:
	dY = dW
	goto co
b2:
	bY = *(*int32)(unsafe.Add(a, uint32(D+56)))
	gj = base.B2i32(0 < bY)
	if 0 < bY {
		goto cp
	}
	d0 = bX
cq:
	if 0 < bY {
		goto cr
	}
	d1 = aW
cs:
	aX = d0
	bZ = d1
	goto b3
cp:
	d0 = D + 32
	goto cq
cr:
	d1 = dZ
	goto cs
bW:
	d5 = aY
	goto bX
w:
	ee = base.I32_div_s(b3+b6, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ee + 1
	goto x
aB:
	ed = base.I32_div_s(b5+b2, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ed + 1
	goto x
au:
	if I < a0 {
		goto ct
	}
	d8 = I
cu:
	if d8 < at {
		goto w
	}
	eb = base.B2i32(a0 <= I)
	goto aA
ct:
	d8 = a0
	goto cu
av:
	d9 = at
	goto aw
ay:
	ea = 2
	goto az
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	i = X
	goto aG
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	q = Y
	goto aL
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	r = Z
	goto aQ
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	E = aa
	goto aV
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	z = ab
	goto a0
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	a7 = ac
	goto a5
a7:
	gO = *(*int32)(unsafe.Add(a, uint32(K+a9<<2)))
	ci = ch
	ba = r
cv:
	ez = gO + z<<1 + ba<<6
	if ey == 0 {
		goto cw
	}
	cj = ez
	eA = z
	eB = ci
	eC = ey
cx:
	eD = cj + 2
	eE = 1
	eF = eA + eE
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	eG = eB + base.B2i32(gP != 0)
	eH = eC - eE
	if eH != 0 {
		cj = eD
		eA = eF
		eB = eG
		eC = eH
		goto cx
	}
	eI = eD
	eJ = eF
	ck = eG
cy:
	if base.B2i32(uint32(eu) < uint32(ex)) == 0 {
		goto cz
	}
	cl = ck
cA:
	if ba != E {
		ci = cl
		ba = ba + 1
		goto cv
	}
	cm = cl
	goto a8
cw:
	eI = ez
	eJ = z
	ck = ci
	goto cy
cz:
	ad = eI
	eK = ew - eJ
	eL = ck
cB:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bb = 0
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	eM = 4
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(ad+eM))))
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(ad+6))))
	eN = eL + base.B2i32(gQ != bb) + base.B2i32(gR != bb) + base.B2i32(gS != bb) + base.B2i32(gT != bb)
	eO = eK - eM
	if eO != 0 {
		ad = ad + 8
		eK = eO
		eL = eN
		goto cB
	}
	cl = eN
	goto cA
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	j = ae
	goto bd
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	s = af
	goto bi
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	t = ag
	goto bn
br:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	F = ah
	goto bs
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	B = ai
	goto bx
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	bi = aj
	goto bC
bE:
	he = *(*int32)(unsafe.Add(a, uint32(N+bk<<2)))
	cy = cx
	bl = t
cC:
	e9 = he + B<<1 + bl<<6
	if e8 == 0 {
		goto cD
	}
	cz = e9
	fa = B
	fb = cy
	fc = e8
cE:
	fd = cz + 2
	fe = 1
	ff = fa + fe
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	fg = fb + base.B2i32(hf != 0)
	fh = fc - fe
	if fh != 0 {
		cz = fd
		fa = ff
		fb = fg
		fc = fh
		goto cE
	}
	fi = fd
	fj = ff
	cA = fg
cF:
	if base.B2i32(uint32(e4) < uint32(e7)) == 0 {
		goto cG
	}
	cB = cA
cH:
	if bl != F {
		cy = cB
		bl = bl + 1
		goto cC
	}
	cC = cB
	goto bF
cD:
	fi = e9
	fj = B
	cA = cy
	goto cF
cG:
	ak = fi
	fk = e6 - fj
	fl = cA
cI:
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bm = 0
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	fm = 4
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(ak+fm))))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(ak+6))))
	fn = fl + base.B2i32(hg != bm) + base.B2i32(hh != bm) + base.B2i32(hi != bm) + base.B2i32(hj != bm)
	fo = fk - fm
	if fo != 0 {
		ak = ak + 8
		fk = fo
		fl = fn
		goto cI
	}
	cB = fn
	goto cH
B:
	goto B
A:
	goto A
bJ:
	fB = cI
	cJ = bq
	cK = br
	cL = bs
	cM = bt
	cN = O
	goto bM
bK:
	fx = ay + bq
	fy = ay*(O<<7|64) + br
	fz = ay*cH + bs
	fA = ay*cG + bt
	goto bL
bN:
	bv = fB
	bw = cN<<7 + 192
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	fC = bo + cF - cN
cJ:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if az != 0 {
		goto cK
	}
	cS = cO
	cT = cP
	cU = cQ
	cV = cR
cL:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(bv+2))))
	if aA != 0 {
		goto cM
	}
	cW = cS
	cX = cT
	cY = cU
	cZ = cV
cN:
	fD = fC - 2
	if fD != 0 {
		bv = bv + 4
		bw = bw + 256
		cO = cW
		cP = cX
		cQ = cY
		cR = cZ
		fC = fD
		goto cJ
	}
	P = cW
	bx = cX
	by = cY
	bz = cZ
	goto bO
cK:
	cS = az + cO
	cT = (bw-128)*az + cP
	cU = az*cH + cQ
	cV = az*cG + cR
	goto cL
cM:
	cW = aA + cS
	cX = aA*bw + cT
	cY = aA*cH + cU
	cZ = aA*cG + cV
	goto cN
}
func Fn23848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, a2, b, a3, j, C, aj, a4, D, ak, a5, a6, a7, a8, n, s int32
	var a9, al, E, F, ba, am, h, t, bb, G, c, bc, H, bd, be, bf int32
	var bg, o, I, an, bh, bi, bj, bk, bl, J, ao, K, u, bm, L, ap int32
	var aq, d, bn, ar, v, bo, N, bp, bq, br, bs, p, O, as, bt, bu int32
	var bv, bw, bx, P, Q, w, by, at, au, R, S, bz, e, av, bA, x int32
	var bB, T, U, q, aw, ax, r, V, bC, y, ay, W, bD, bE, X, Y int32
	var Z, az, aA, aB, aC, aD, aE, aF, aa, z, aG, aH, aI, aJ, ab, ac int32
	var ad, aK, bF, bG, k, A, B, f, bH, bI, aL, aM, ae, aN, aO, bJ int32
	var aP, bK, bL, af, aQ, bM, bN, bO, bP, aR, i, bQ, l, aS, bR, ag int32
	var aT, aU, aV, aW, aX, bS, ah, bT, ai, bU, aY, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, aZ, df, dg int32
	var dh, a0, di, dj, dk, dl, dm int32
	var a1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, bh, bj, bt, bv, bV, bX, bZ, b1, b3, b5, b7, b9, cb, cd, cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ch, cj, cl, cn, cp, cr, ct, cv, cx, cz, cB, cD, cF, cH, cJ, cL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cN, cP, cR, cT, cV, cX, cZ, c1, c3, c5, c7, c9, db, dd, dl
	g = 0
	a2 = m.G0
	b = a2 - 688
	m.G0 = b
	a3 = m.G0
	j = a3 - 16
	m.G0 = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if aj&17 != 0 {
		D = g
		goto d
	}
	if aj&2 != 0 {
		D = C + 6
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = a4
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D + ak<<1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = Fn26636(m, b+624, 0, j+12, a5-ak)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7
	m.G0 = j + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+628)))
	if n < 0 {
		goto s
	}
	s = n >> 5
t:
	if s <= 0 {
		h = g
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+640))
	if n&2 != 0 {
		goto u
	}
	al = a9
v:
	E = al
	F = g
w:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if ba == 45 {
		h = F
		goto e
	}
	am = F + 1
	if s != am {
		E = E + 2
		F = am
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
f:
	dl = Fn26647(m, b+624)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.G0 = b + 688
	return
y:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+576)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b + 577
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = t
	if n&17 != 0 {
		G = t
		goto g
	}
	if n&2 != 0 {
		G = b + 630
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+640))
	G = bb
g:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = G
	c = b + 16
	bc = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	H = *(*int32)(unsafe.Add(a, uint32(b+564)))
	if H == 0 {
		goto z
	}
	if h < -1 {
		goto h
	}
	if 1&base.B2i32(h == -1) != 0 {
		goto h
	}
	if h != -1 {
		o = h
		I = 8
		goto A
	}
	bf = Fn26892(m, H)
	a = m.M
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = bf
	I = bg
A:
	if o <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	an = I | -32
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 0
i:
	bh = Fn25403(m, b+568, c, b+508)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn26647(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	J = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if J == 26 {
		a0 = 65811
		goto j
	}
	ao = 0
	if ao < J {
		a0 = J
		goto j
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = b + 517
	*(*uint16)(unsafe.Add(a, uint32(b)+516)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = K
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+628)))
	if u&17 != 0 {
		L = ao
		goto k
	}
	if u&2 != 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+640))
	L = bm
k:
	ap = 1
	aq = h + ap
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = L + aq<<(uint(ap)%32)
	d = b + 16
	bn = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if u < 0 {
		goto E
	}
	ar = u >> 5
F:
	v = ar - aq
	bo = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	N = *(*int32)(unsafe.Add(a, uint32(b+500)))
	if N == 0 {
		goto G
	}
	if v < -1 {
		goto l
	}
	if 1&base.B2i32(v == -1) != 0 {
		goto l
	}
	if v != -1 {
		p = v
		O = 8
		goto H
	}
	br = Fn26892(m, N)
	a = m.M
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	p = br
	O = bs
H:
	if p <= 1023 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	as = O | -32
J:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + 0
m:
	bt = Fn25403(m, b+508, d, b+504)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn26647(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	P = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if P == 26 {
		aZ = 65811
		goto n
	}
	if 0 < P {
		aZ = P
		goto n
	}
	Q = 0
K:
	w = b + 16 + Q
	by = 17
	*(*uint8)(unsafe.Add(a, uint32(w)+10)) = uint8(by)
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(w))) = 23903124
	au = Q + 12
	if au != 480 {
		Q = au
		goto K
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+568))
	bz = m.G0
	e = bz - 32
	m.G0 = e
	av = b + 504
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if R < bA {
		i = g
		goto b
	}
	x = e + 8
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	if S == 0 {
		goto L
	}
	bB = Fn27955(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bB
M:
	a1 = *(*int64)(unsafe.Add(a, uint32(x)))
	T = 24
	U = R
N:
	q = e + 24
	aw = T + U
	ax = 2
	r = base.I32_div_s(aw, ax)
	V = *(*int32)(unsafe.Add(a, uint32(r<<(uint(ax)%32))+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V == 0 {
		goto O
	}
	bC = Fn27955(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bC
P:
	*(*int64)(unsafe.Add(a, uint32(e))) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a1
	y = 0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if y < W {
		goto Q
	}
	aH = y
R:
	if aH < ay {
		goto S
	}
	aI = y
T:
	aJ = aI
U:
	ab = aJ
V:
	if ab < 0 {
		goto W
	}
	if ab == 0 {
		goto X
	}
	ac = r
	ad = U
Y:
	if ad < ac {
		T = ac
		U = ad
		goto N
	}
	i = g
b:
	m.G0 = e + 32
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bQ <= 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
o:
	bX = Fn23435(m, b+484)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn23435(m, b+472)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn23435(m, b+460)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn23435(m, b+448)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn23435(m, b+436)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn23435(m, b+424)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn23435(m, b+412)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn23435(m, b+400)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn23435(m, b+388)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn23435(m, b+376)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn23435(m, b+364)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn23435(m, b+352)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn23435(m, b+340)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn23435(m, b+328)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn23435(m, b+316)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn23435(m, b+304)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn23435(m, b+292)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn23435(m, b+280)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn23435(m, b+268)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn23435(m, b+256)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn23435(m, b+244)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn23435(m, b+232)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn23435(m, b+220)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn23435(m, b+208)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn23435(m, b+196)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn23435(m, b+184)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn23435(m, b+172)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn23435(m, b+160)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn23435(m, b+148)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn23435(m, b+136)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn23435(m, b+124)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = Fn23435(m, b+112)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn23435(m, b+100)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = Fn23435(m, b+88)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = Fn23435(m, b+76)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn23435(m, b - -64)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn23435(m, b+52)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = Fn23435(m, b+40)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = Fn23435(m, b+16|12)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = Fn23435(m, b+16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
aa:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+516)))
	if df == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn25407(m, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
p:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if di == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+568))
	Fn25407(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto f
e:
	if h != s {
		goto y
	}
	goto x
s:
	s = a8
	goto t
u:
	al = b + 630
	goto v
z:
	bd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bd)
	goto i
h:
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
B:
	an = I&31 | o<<5
	goto C
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	goto p
D:
	L = b + 630
	goto k
E:
	ar = bn
	goto F
G:
	bp = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bp)
	goto m
l:
	bq = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto m
I:
	as = O&31 | p<<5
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aZ
	goto aa
L:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	goto M
X:
	if uint32(aw+3) < 2 {
		i = g
		goto b
	}
	aK = r << 2
	bF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	bG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	k = bF - bG
	if k <= 40 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 15
	i = k
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto P
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	X = ay
	Y = bD
	Z = bE
	az = y
	aA = W
ac:
	if X == 0 {
		goto ad
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aC = base.I32_extend8_s(aB)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aE = base.I32_extend8_s(aD)
	if aE < aC {
		goto ae
	}
	aF = az
af:
	if aC < aE {
		goto ag
	}
	aa = aF
ah:
	if aB != aD {
		aJ = aa
		goto U
	}
	z = 1
	aG = aA - z
	if aG != 0 {
		X = X - z
		Y = Y + z
		Z = Z + z
		az = aa
		aA = aG
		goto ac
	}
	aH = W
	goto R
ad:
	ab = 1
	goto V
ae:
	aF = 1
	goto af
ag:
	aa = -1
	goto ah
S:
	aI = -1
	goto T
W:
	ac = T
	ad = r + 1
	goto Y
ab:
	if k <= 0 {
		i = k
		goto b
	}
	A = g
ai:
	B = b + 16 + A*12
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(A)
	*(*uint8)(unsafe.Add(a, uint32(B)+10)) = uint8(r)
	f = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if f != 0 {
		goto aj
	}
ak:
	aR = A + 1
	if aR != k {
		A = aR
		goto ai
	}
	i = k
	goto b
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Fn24872(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < aL {
		goto al
	}
am:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bM != 0 {
		goto an
	}
ao:
	Fn24872(m, f)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 0
	goto ak
al:
	aM = 0
	ae = aM
	aN = aM
	aO = aL
ap:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(bJ+ae)))
	if aP != 0 {
		goto aq
	}
	af = aO
ar:
	aQ = aN + 1
	if aQ < af {
		ae = ae + 4
		aN = aQ
		aO = af
		goto ap
	}
	goto am
aq:
	Fn24872(m, aP)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = bL
	goto ar
an:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn25407(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ao
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
	goto o
as:
	l = b + 16
	aS = i
at:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l)+10)))
	if ag == -1 {
		goto au
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aT != 0 {
		goto av
	}
	aW = -1
	if ag < 0 {
		ah = aW
		goto q
	}
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l)+8)))
	if aX < 0 {
		ah = aW
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[63])))
	ah = bS + aX
q:
	bT = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[64])))
	ai = bT
r:
	bU = Fn27948(m, bR, ai)
	a = m.M
	if bU != 0 {
		goto aw
	}
	bV = Fn23427(m, l1+16, l)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto o
Z:
	if i <= 0 {
		goto c
	}
	goto as
au:
	ai = 9355702
	goto r
av:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	if aU != 0 {
		goto ax
	}
	aV = 9355702
ay:
	ai = aV
	goto r
ax:
	aV = aU
	goto ay
aw:
	aY = aS - 1
	if aY != 0 {
		l = l + 12
		aS = aY
		goto at
	}
	goto c
	goto c
}
func Fn24783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var aZ, k, a0, i, a1, V, a2, l, a3, G, a4, s, W, X, a5, a6 int32
	var a7, a8, a9, b, ba, Y, bb, c, bc, H, bd, t, Z, aa, be, ab int32
	var u, bf, bg, bh, bi, bj, f, ac, ad, bk, bl, ae, bm, bn, bo, bp int32
	var bq, af, br, bs, bt, bu, bv, bw, bx, d, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, o, bH, bI, bJ, bK, bL, bM, p, bN, bO, bP, bQ, bR int32
	var bS, I, bT, bU, ag, bV, bW, ah, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var ai, b5, b6, b7, b8, aj, b9, ca, cb, e, ak, al, cc, cd, am, an int32
	var ao, ce, cf, cg, ch, ci, cj, ck, j, ap, aq, cl, cm, ar, cn, co int32
	var cp, cq, J, as, at, K, cr, v, cs, L, w, ct, r, au, av, cu int32
	var x, aw, cv, N, y, O, ax, ay, az, z, A, cw, aA, aB, P, Q int32
	var B, aC, cx, R, C, aD, cy, cz, cA, cB, cC, cD, g, aE, aF, cE int32
	var cF, aG, cG, cH, cI, cJ, cK, h, aH, aI, cL, cM, aJ, aK, aL, cN int32
	var cO, cP, cQ, cR, aM, aN, cS, aO, cT, aP, S, cU, T, aQ, cV, aR int32
	var cW, D, E, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, q, dc, dd, de, df, dg, aS, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aT, dz, n, aU, U int32
	var dA, F, aV, aW, dB, dC, dD, dE int32
	var aX, aY int64
	var dF, dG float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, bh, bo, bT, bV, cg, cj, cp, cz, cB, cI, cP, dm, do, dq, ds
	_, _, _ = du, dw, dC
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = m.G0
	i = a0 - 80
	m.G0 = i
	Fn26629(m, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	switch l2 - 1 {
	case 0:
		goto o
	case 1, 3:
		goto p
	default:
	}
b:
	m.G0 = i + 80
	return
a:
	return
p:
	a9 = m.G0
	b = a9 - 880
	m.G0 = b
	Fn26629(m, l4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = Fn25324(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if Y != 0 {
		goto q
	}
r:
	m.G0 = b + 880
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(dy) {
		goto b
	}
	aT = Fn25324(m, l1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if aT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aT
	n = i + 16
	aU = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24307284
	U = *(*int32)(unsafe.Add(a, uint32(i+aU)))
	if U == 0 {
		goto s
	}
	F = Fn26892(m, U)
	a = m.M
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if F <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	aW = aV | -32
u:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F + 1
v:
	Fn24774(m, k, n, l4)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = Fn26647(m, n)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dE
	goto b
o:
	V = Fn25324(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	l = i + 16
	a3 = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	G = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if G == 0 {
		goto w
	}
	s = Fn26892(m, G)
	a = m.M
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if s <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	X = W | -32
y:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s + 1
z:
	Fn24774(m, k, l, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn26647(m, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	goto b
w:
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(a4)
	goto z
x:
	X = W&31 | s<<5
	goto y
q:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = Y
	c = b + 816
	bc = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	H = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if H == 0 {
		goto A
	}
	t = Fn26892(m, H)
	a = m.M
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if t <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	aa = Z | -32
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 1
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+812))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	ab = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if l2 == 2 {
		goto E
	}
	u = 8
F:
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, c, u, l4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if uint32(bj) <= 31 {
		goto G
	}
H:
	dw = Fn26647(m, c)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto r
A:
	bd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bd)
	goto D
B:
	aa = Z&31 | t<<5
	goto C
E:
	u = 1
	goto F
G:
	f = b + 672
	ac = b + 736
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	if ac == ad {
		goto I
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 32
J:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	bo = m.T0[bn].(func(*base.Module, int32, int32, float64, int32) int32)(m, ae, c, l3, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(bq) < 32 {
		goto c
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = af
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	m.T0[bs].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l1, l3, af, b+664, b+660, b+668)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if 0 < bu {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if bv != 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+48))
	d = m.T0[bx].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	bz = Fn12103(m, d, 23938628, 23919884, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto e
	}
	bB = Fn12103(m, d, 23938628, 23935408, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto e
	}
	bD = Fn12103(m, d, 23938628, 23933520, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto e
	}
	bF = Fn12103(m, d, 23938628, 23947904, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto j
	}
e:
	o = b + 400
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(o))) = 23941220
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+60))
	bJ = m.T0[bI].(func(*base.Module, int32, float64, int32, int32) int32)(m, d, l3, 1, o)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto k
	}
	dF = *(*float64)(unsafe.Add(a, uint32(o)+8))
	if base.F64_lt(base.F64_sub(l3, dF), float64(1.58976e+10)) == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if bM != 0 {
		ag = 0
		goto K
	}
k:
	p = b + 80
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(p))) = 23941220
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+56))
	bP = m.T0[bO].(func(*base.Module, int32, float64, int32, int32) int32)(m, d, l3, 0, p)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		I = 1
		goto l
	}
	dG = *(*float64)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(base.F64_sub(dG, l3), float64(1.58976e+10)) == 0 {
		I = 1
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	I = base.B2i32(bS == 0)
l:
	bT = Fn24915(m, p)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ag = I
K:
	bV = Fn24915(m, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aj = ag
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.T0[ca].(func(*base.Module, int32))(m, d)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aj == 0 {
		goto i
	}
	e = b + 336
	ak = b + 400
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	if ak == al {
		goto M
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 128
N:
	am = *(*int32)(unsafe.Add(a, uint32(k)+40))
	an = 2
	if l2 == an {
		goto O
	}
	ao = 16
P:
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+48))
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, am, c, ao, l3, e)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 32 <= uint32(ci) {
		goto Q
	}
R:
	cB = Fn26647(m, e)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
i:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(cD) {
		goto c
	}
	g = b + 80
	aE = b + 400
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	if aE == aF {
		goto S
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aE
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 128
T:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, f, u, g)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if 32 <= uint32(cK) {
		goto U
	}
V:
	ds = Fn26647(m, g)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
c:
	du = Fn26647(m, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto H
I:
	bk = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bk)
	goto J
j:
	ah = 0
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	m.T0[bY].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, base.F64_add(l3, float64(-1.58976e+10)), ah, b+664, b+660, b+668)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if b0 == 0 {
		goto W
	}
	ai = ah
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if b5 <= 0 {
		aj = ai
		goto L
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.T0[b7].(func(*base.Module, int32))(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto c
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+24))
	m.T0[b2].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, base.F64_add(l3, float64(1.58976e+10)), 0, b+664, b+660, b+668)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	ai = base.B2i32(b4 == 0)
	goto X
M:
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cc)
	goto N
O:
	ao = an
	goto P
Q:
	cj = Fn26641(m, l4, e, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	j = b + 16
	ap = b + 80
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	if ap == aq {
		goto Y
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 128
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	cp = m.T0[co].(func(*base.Module, int32, int32, int32, int32) int32)(m, ar, f, u, j)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	as = 1
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if at&as != 0 {
		aD = (J ^ -1) & as
		goto aa
	}
	K = 0
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J < K {
		goto ab
	}
	v = J >> 5
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	L = base.I32_extend16_s(at)
	if L&2 != 0 {
		goto ad
	}
	w = cs
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L < 0 {
		goto af
	}
	r = L >> 5
ag:
	au = 0
	if au < r {
		goto ah
	}
	av = au
ai:
	cu = m.G0
	x = cu - 16
	m.G0 = x
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aw&1 != 0 {
		C = 255
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = base.I32_extend16_s(aw)
	if N < 0 {
		goto aj
	}
	y = N >> 5
ak:
	if K < y {
		goto al
	}
	O = y
am:
	ax = y - O
	if v < ax {
		goto an
	}
	ay = ax
ao:
	az = 0
	if az <= v {
		goto ap
	}
	z = az
aq:
	if w != 0 {
		goto ar
	}
	A = 0
as:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if N&2 != 0 {
		goto at
	}
	aA = cw
au:
	aB = O<<1 + aA
	if w != 0 {
		goto av
	}
	P = 0
aw:
	Q = w + P<<1
	if aB != Q {
		goto ax
	}
	if A < 0 {
		goto ay
	}
	R = A
az:
	if z == R {
		goto m
	}
	C = int32(uint32(z-R)>>24) | 1
f:
	m.G0 = x + 16
	aD = base.I32_extend8_s(C)
aa:
	if aD == 0 {
		goto aA
	}
aB:
	cz = Fn26647(m, j)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto R
Y:
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cl)
	goto Z
ab:
	v = cr
	goto ac
ad:
	w = b + 22
	goto ae
af:
	r = ct
	goto ag
ah:
	av = r
	goto ai
aj:
	y = cv
	goto ak
al:
	O = K
	goto am
an:
	ay = v
	goto ao
ap:
	z = ay
	goto aq
ar:
	A = av
	goto as
m:
	C = 0
	goto f
at:
	aA = b + 342
	goto au
av:
	P = r & (r >> 31)
	goto aw
ax:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	aC = Fn26873(m, aB, z, Q, A, 65536, B, B, x+12)
	a = m.M
	if aC == B {
		goto m
	}
	C = int32(uint32(aC)>>24) | 1
	goto f
ay:
	cx = Fn26892(m, Q+P<<1)
	a = m.M
	R = cx
	goto az
aA:
	Fn26629(m, l4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aB
S:
	cE = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cE)
	goto T
U:
	h = b + 16
	aH = b + 336
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24307284
	if aH == aI {
		goto aC
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 32
aD:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+236))
	if aK != 0 {
		goto aE
	}
	aL = 9355702
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+32))
	cP = m.T0[cO].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, f, aL, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if uint32(cR) < 32 {
		goto n
	}
	aM = 0
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if aN&1 != 0 {
		goto aG
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aO&1 != 0 {
		D = aM
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = base.I32_extend16_s(aN)
	if aP < 0 {
		goto aH
	}
	S = aP >> 5
aI:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = base.I32_extend16_s(aO)
	if T < 0 {
		goto aJ
	}
	aQ = T >> 5
aK:
	if S != aQ {
		D = aM
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T&2 != 0 {
		goto aL
	}
	aR = cV
aM:
	cW = Fn26659(m, h, aR, S)
	a = m.M
	D = base.B2i32(cW != 0)
g:
	if (D^-1)&1 == 0 {
		goto n
	}
	E = Fn24697(m, h)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+664))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+660))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+24))
	m.T0[c1].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, E, base.F64_add(base.F64_add(l3, base.F64_convert_i32_s(cY)), base.F64_convert_i32_s(cZ)), 1, b+12, b+8, b+668)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	m.T0[c4].(func(*base.Module, int32))(m, E)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if 0 < c6 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c7 == c8 {
		goto aN
	}
aO:
	db = m.G0
	q = db - 16
	m.G0 = q
	Fn26629(m, l4)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(dd) < 32 {
		goto d
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(de) < 32 {
		goto d
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if uint32(df) < 32 {
		goto d
	}
	Fn26494(m, 25704980)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aS = Fn24773(m, k, c, f, base.B2i32(l2 == 2), g)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn27779(m, di)
	a = m.M
	if aS == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aS
	Fn26639(m, l4, 1, q+12, -1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dl
d:
	m.G0 = q + 16
h:
	dq = Fn26647(m, h)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto V
aC:
	cL = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cL)
	goto aD
aE:
	aL = aK
	goto aF
n:
	do = Fn26641(m, l4, g, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto h
aG:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = cS
	goto g
aH:
	S = cT
	goto aI
aJ:
	aQ = cU
	goto aK
aL:
	aR = b + 822
	goto aM
aQ:
	dm = Fn26641(m, l4, g, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto h
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	da = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c9 == da {
		goto aQ
	}
	goto aO
aP:
	Fn26629(m, l4)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto d
s:
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(dA)
	goto v
t:
	aW = aV&31 | F<<5
	goto u
}
func Fn25317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, a2, c, a3, d, O, a4, A, a5, a6, a7, a8, a9, n, B, ab int32
	var ba, ac, bb, bc, ad, bd, ae, f, P, be, C, bf, bg, bh, bi, bj int32
	var o, D, af, bk, bl, b, e, bm, bn, ag, bo, p, bp, ah, ai, bq int32
	var br, bs, aj, bt, u, E, ak, bu, bv, al, Q, am, bw, an, ao, bx int32
	var ap, aq, by, ar, as, at, bz, bA, bB, au, bC, bD, bE, v, bF, bG int32
	var bH, av, bI, bJ, bK, aw, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, ax, bW, bX, bY, ay, bZ, b0, g, F, b1, b2, az, b3, b4, b5 int32
	var w, G, R, b6, b7, b8, b9, x, ca, aA, aB, S, y, q, k, cb int32
	var T, cc, cd, ce, H, cf, j, cg, ch, ci, cj, ck, aC, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, I, aD, cw, cx, aE, U, aF, cy int32
	var aG, aH, cz, aI, aJ, cA, aK, aL, aM, aN, cB, cC, aO, cD, aP, V int32
	var aQ, cE, aR, cF, l, cG, cH, aS, aT, aU, cI, W, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, X, aV, aW, Y, cS, cT, r, cU, h, cV, cW int32
	var cX, cY, J, cZ, c0, aX, c1, c2, c3, z, K, Z, c4, c5, c6, c7 int32
	var c8, c9, aa, da, db, dc, dd, de, s, df, dg, dh, di, dj, dk, i int32
	var dl, dm, dn, do, aY, aZ, a0, a1, dp, dq, L, N int32
	var dr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bD, bO, bQ, bS, bU, b1, b3, cK, cM, cO, cW, cZ, c1, dd, dj, dn
	_ = dp
	t = 0
	a2 = m.G0
	c = a2 - 224
	m.G0 = c
	if l6 == t {
		L = t
		N = c
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < a3 {
		L = t
		N = c
		goto f
	}
	if l0 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0
	d = c + 88
	O = int32(uint32(l1) >> 31)
	a4 = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	A = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if A == 0 {
		goto u
	}
	if l1 < -1 {
		goto g
	}
	if base.B2i32(O == 0)&base.B2i32(l1 == -1) != 0 {
		goto g
	}
	if O == 0 {
		goto j
	}
	if l1 == -1 {
		goto j
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+l1<<1))))
	if a6 != 0 {
		goto g
	}
	n = l1
	B = 8
k:
	if n <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	ab = B | -32
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + base.B2i32(O != 0)
l:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	if l5 != 0 {
		goto x
	}
	ac = c + 152
y:
	if l3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	f = c + 20
	P = int32(uint32(l4) >> 31)
	be = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if C == 0 {
		goto A
	}
	if l4 < -1 {
		goto h
	}
	if base.B2i32(P == 0)&base.B2i32(l4 == -1) != 0 {
		goto h
	}
	if P == 0 {
		goto m
	}
	if l4 == -1 {
		goto m
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(C+l4<<1))))
	if bg != 0 {
		goto h
	}
	o = l4
	D = 8
n:
	if o <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	af = D | -32
C:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o + base.B2i32(P != 0)
o:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	bl = m.G0
	b = bl - 656
	m.G0 = b
	e = Fn25196(m, b+276, l6)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn25198(m, e, f, l2, ac, l6)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ag < bo {
		i = ag
		goto b
	}
	p = e + 28
	bp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	switch bp {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
p:
	x = Fn26996(m, b+20, l6)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aB < aA {
		goto F
	}
	S = aB
G:
	if S <= 0 {
		goto H
	}
	y = e + 4
	q = t
	k = 1
I:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cb <= q {
		goto d
	}
	T = 0
	if q < T {
		H = T
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cc <= q {
		H = T
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+q<<2)))
	H = ce
q:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if uint32(cf) < 32 {
		goto d
	}
	j = Fn25306(m, H, 0, l6)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ch {
		goto J
	}
	if j == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	cl = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cn = *(*int32)(unsafe.Add(a, _consts[66]))
	if cm != cn {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.T0[ct].(func(*base.Module, int32))(m, j)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
d:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv != 0 {
		goto L
	}
	X = k
M:
	aV = q + 1
	if aV != S {
		q = aV
		k = X
		goto I
	}
	aW = X - 1
N:
	Y = Fn25405(m, 88)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if Y == 0 {
		goto O
	}
	cT = m.G0
	r = cT + -64
	m.G0 = r
	cU = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(r))) = 24307284
	h = Fn25293(m, Y, r, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn26647(m, r)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 23943312
	Fn25100(m, h, x, l6)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.G0 = r - -64
	J = h + 4
	cZ = Fn26653(m, J, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(aX)
	c1 = Fn26628(m, J, b+212, aX, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	if z < 0 {
		goto P
	}
	K = z >> 5
Q:
	Z = K - 1
	if Z != 0 {
		goto r
	}
	if z&1 == 0 {
		goto r
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if c4&1 != 0 {
		goto R
	}
e:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aa != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = c9
O:
	dd = Fn27000(m, x)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	s = Y
i:
	if s != 0 {
		i = s
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < df {
		i = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
U:
	i = 0
b:
	Fn25197(m, e)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.G0 = b + 656
	dm = *(*int32)(unsafe.Add(a, uint32(l6)))
	dn = Fn26647(m, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aY = 0
	if dm <= aY {
		goto V
	}
	aZ = aY
W:
	a0 = c
	a1 = aZ
X:
	dp = Fn26647(m, d)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	L = a1
	N = a0
f:
	m.G0 = N + 224
	return L
t:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	L = t
	N = c
	goto f
u:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a5)
	goto l
j:
	if l1 != -1 {
		n = l1
		B = 8
		goto k
	}
	a8 = Fn26892(m, A)
	a = m.M
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = a8
	B = a9
	goto k
g:
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto l
v:
	ab = B&31 | n<<5
	goto w
x:
	ac = l5
	goto y
z:
	bb = Fn25306(m, d, l2, l6)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ad = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bd <= ad {
		goto Y
	}
	ae = ad
Z:
	a0 = c
	a1 = ae
	goto X
a:
	return 0
Y:
	ae = bb
	goto Z
A:
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bf)
	goto o
m:
	if l4 != -1 {
		o = l4
		D = 8
		goto n
	}
	bi = Fn26892(m, C)
	a = m.M
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	o = bi
	D = bj
	goto n
h:
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto o
B:
	af = D&31 | o<<5
	goto C
c:
	dj = Fn27000(m, x)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto U
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	m.T0[dh].(func(*base.Module, int32))(m, W)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto c
E:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bB != 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if au != 0 {
		goto ab
	}
	ax = 0
	bW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bW <= ax {
		ay = ax
		goto ac
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+0)))
	ay = bY
ac:
	bZ = Fn25306(m, ay, 0, l6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = bZ
ad:
	if g == 0 {
		goto ae
	}
	F = g + 4
	b1 = Fn26653(m, F, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(az)
	b3 = Fn26628(m, F, b+212, az, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if w < 0 {
		goto af
	}
	G = w >> 5
ag:
	R = G - 1
	if R != 0 {
		goto s
	}
	if w&1 == 0 {
		goto s
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if b6&1 != 0 {
		goto ah
	}
ai:
	i = g
	goto b
D:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto aj
	}
	if ah != 1 {
		goto p
	}
	aj = Fn25405(m, 84)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aj == 0 {
		goto ak
	}
	u = e + 4
	E = 0
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if E < ak {
		goto al
	}
	at = E
am:
	bz = Fn25202(m, aj, d, at, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	i = bz
	goto b
aj:
	ai = Fn25405(m, 76)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ai == 0 {
		goto an
	}
	br = Fn25224(m, ai)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	i = br
	goto b
an:
	s = 0
	goto i
ak:
	s = 0
	goto i
al:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(0+bu)))
	al = ak - 1
	if al != 0 {
		goto ao
	}
	as = al
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	at = bv
	goto am
ao:
	Q = E
	am = E
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	an = bw + Q
	ao = 4
	bx = *(*int32)(unsafe.Add(a, uint32(an+ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bx
	ap = 1
	aq = am + ap
	by = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ar = by - ap
	if aq < ar {
		Q = Q + ao
		am = aq
		goto aq
	}
	as = ar
	goto ap
ab:
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 24307284
	bD = Fn26579(m, au, b+212, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	v = b + 20
	bF = 59
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bF)
	bG = 34
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24307284
	Fn26627(m, b+84, b+212, v)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	av = 0
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bI <= av {
		aw = av
		goto ar
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+0)))
	aw = bK
ar:
	Fn26627(m, b+148, b+84, aw)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn25306(m, b+148, 0, l6)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn26647(m, b+148)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn26647(m, b+84)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn26647(m, v)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn26647(m, b+212)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	g = bM
	goto ad
ae:
	s = 0
	goto i
s:
	if G == 0 {
		i = g
		goto b
	}
	if G <= 1024 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	b9 = w | 65504
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(b9)
	i = g
	goto b
af:
	G = b5
	goto ag
ah:
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(b7)
	goto ai
as:
	b8 = w&31 | R<<5
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(b8)
	i = g
	goto b
r:
	if K == 0 {
		goto e
	}
	if K <= 1024 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	c8 = z | 65504
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(c8)
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < c6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto c
F:
	S = aA
	goto G
H:
	aW = 0
	goto N
J:
	if j == 0 {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	m.T0[cj].(func(*base.Module, int32))(m, j)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
K:
	Fn27004(m, x, j, l6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cp <= 0 {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	m.T0[cr].(func(*base.Module, int32))(m, j)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
L:
	I = 0
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if I < aD {
		goto av
	}
	aM = I
aw:
	aN = Fn25405(m, 84)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aN == 0 {
		goto au
	}
	cC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 24307284
	aO = 0
	cD = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	if cD != 0 {
		goto ax
	}
	aR = aO
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 23943290
	dr = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	Fn26687(m, b+148, b+8)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	l = b + 84
	cG = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	if uint32(k) <= 65535 {
		goto az
	}
	if 1114111 < uint32(k) {
		goto aA
	}
	cH = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(cH)
	aS = k&1023 | -9216
	aT = 8
	aU = 66
aB:
	*(*uint16)(unsafe.Add(a, uint32(l+aT))) = uint16(aS)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(aU)
aA:
	Fn26627(m, b+212, b+148, l)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	W = Fn25202(m, aN, b+212, aM, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn26647(m, b+212)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn26647(m, l)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn26647(m, b+148)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn27004(m, x, W, l6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cR {
		goto aa
	}
	X = k + 1
	goto M
av:
	cw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(0+cw)))
	aE = aD - 1
	if aE != 0 {
		goto aC
	}
	aL = aE
aD:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aL
	aM = cx
	goto aw
aC:
	U = I
	aF = I
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aG = cy + U
	aH = 4
	cz = *(*int32)(unsafe.Add(a, uint32(aG+aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cz
	aI = 1
	aJ = aF + aI
	cA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aK = cA - aI
	if aJ < aK {
		U = U + aH
		aF = aJ
		goto aE
	}
	aL = aK
	goto aD
ax:
	aP = aO
	V = 23943292
aF:
	aQ = aP + 1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if cE != 0 {
		aP = aQ
		V = V + 2
		goto aF
	}
	aR = aQ
	goto ay
az:
	aS = k
	aT = 6
	aU = 34
	goto aB
P:
	K = c3
	goto Q
R:
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(c5)
	goto e
at:
	c7 = z&31 | Z<<5
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(c7)
	goto e
S:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	m.T0[db].(func(*base.Module, int32))(m, aa)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto T
V:
	aZ = i
	goto W
}
func Fn26138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, c, az, aA, b, aB, aC, S, x, e, aD, d, y, T, z, U int32
	var A, V, B, W, C, X, q, D, E, Y, g, h, l, o, aE, F int32
	var r, s, G, Z, H, aa, ab, I, t, u, J, ac, ad, ae, K, v int32
	var L, af, N, ag, ah, O, i, n, aF, f, P, aG, ai, aj, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, ak, al, aR, aS, am, aT, aU, aV int32
	var an, aW, ao, aX, aY, aZ, a0, ap, aq, Q, a1, a2, a3, a4, R, a5 int32
	var a6, a7, j, a8, a9, ba, ar, bb, w, as, bc, bd, be, at, bf, bg int32
	var au, av, aw, bh, bi, bj, bk, bl, bm, bn, bo, ax, bp, bq, br, bs int32
	var k, p, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	_ = a1
	ay = m.G0
	c = ay - 272
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+267)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aA
	b = Fn25405(m, 104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.G0 = c + 272
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
j:
	by = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	aC = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	bz = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	x = 0
	base.MemoryFill(m, b, x, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == x {
		goto k
	}
	d = c + 264
	y = 6
	if (d^e)&3 != 0 {
		goto l
	}
	if e&3 == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(T)
	if T == 0 {
		goto n
	}
	z = c + 265
	U = 5
	A = e + 1
	if A&3 == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(V)
	if V == 0 {
		i = U
		n = z
		goto d
	}
	B = c + 266
	W = 4
	C = e + 2
	if C&3 == 0 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(X)
	if X == 0 {
		i = W
		n = B
		goto d
	}
	q = 3
	D = c + 267
	E = e + q
	if E&q == 0 {
		goto q
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Y)
	if Y == 0 {
		i = q
		n = D
		goto d
	}
	g = 2
	h = c + 268
	l = e + 4
	o = 1
e:
	if o == 0 {
		O = h
		goto g
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aE == 0 {
		goto r
	}
	if uint32(g) < 4 {
		t = g
		u = h
		J = l
		goto h
	}
	F = g
	r = h
	s = l
s:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = -2139062144
	if (16843008-G|G)&Z != Z {
		ac = F
		ad = r
		ae = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	H = 4
	aa = r + H
	ab = s + H
	I = F - H
	if 3 < uint32(I) {
		F = I
		r = aa
		s = ab
		goto s
	}
	t = I
	u = aa
	J = ab
h:
	if t == 0 {
		O = u
		goto g
	}
	ac = t
	ad = u
	ae = J
t:
	K = ac
	v = ad
	L = ae
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	if af == 0 {
		goto v
	}
	N = 1
	ag = v + N
	ah = K - N
	if ah != 0 {
		K = ah
		v = ag
		L = L + N
		goto u
	}
	O = ag
g:
	i = 0
	n = O
d:
	if i != 0 {
		goto w
	}
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = aF & 15
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch P - 106 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if base.B2i32(P == 122)&base.B2i32(au == 104) == 0 {
		goto A
	}
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if av != 0 {
		goto C
	}
	aw = 0
D:
	if aw != 0 {
		goto c
	}
	if 3 <= uint32(f) {
		goto E
	}
	bh = Fn26159(m, 9162024, c+40, c+8, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if f == 0 {
		goto F
	}
	bn = Fn26159(m, 9175268, c+40, c+8, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	ax = 24278936
	bp = Fn26159(m, 9190510, c+40, c+8, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24278936
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	br = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bs)
	k = b + 69
	if f == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	bU = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(k))) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(k)+21)) = bX
	p = ax
f:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+71)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv <= 0 {
		goto H
	}
i:
	Fn26139(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD & 15
	goto c
l:
	t = y
	u = d
	J = e
	goto h
m:
	g = y
	h = d
	l = e
	o = 1
	goto e
n:
	i = y
	n = d
	goto d
o:
	g = U
	h = z
	l = A
	o = 1
	goto e
p:
	g = W
	h = B
	l = C
	o = 1
	goto e
q:
	g = q
	h = D
	l = E
	o = 1
	goto e
r:
	i = g
	n = h
	goto d
v:
	i = K
	n = v
	goto d
w:
	base.MemoryFill(m, n, int32(0), i)
	goto x
z:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch a0 - 111 {
	case 0, 3:
		goto I
	default:
		goto c
	}
y:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aG - 97 {
	case 0, 15:
	default:
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ai != 0 {
		goto J
	}
	aj = 0
K:
	if aj != 0 {
		goto c
	}
	if 5 <= uint32(f) {
		goto L
	}
	if uint32(f) <= 1 {
		goto M
	}
	aJ = Fn26159(m, 9164721, c+40, c+8, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	aL = Fn26159(m, 9044489, c+40, c+8, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aN = Fn26159(m, 9193607, c+40, c+8, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aP = Fn26159(m, 9162024, c+40, c+8, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	ak = 9203876
	al = 28
N:
	aR = Fn26159(m, ak, c+40, c+8, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al+b))) = aR
O:
	am = 24278480
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	aT = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(aU)
	bB = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+77)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+85)) = bD
	aV = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = aV
	an = b + 69
	aW = Fn27955(m, an)
	a = m.M
	ao = aW + an
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+1))) = uint8(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	aZ = aY + 48
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aZ)
	p = am
	goto f
J:
	aj = base.B2i32(ai != 95)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
M:
	aH = Fn26159(m, 9044489, c+40, c+8, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	if f == 0 {
		goto O
	}
	ak = 9193607
	al = 20
	goto N
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ap != 0 {
		goto P
	}
	aq = 0
Q:
	if aq != 0 {
		goto c
	}
	if 2 <= uint32(f) {
		goto R
	}
	if f != 1 {
		goto S
	}
	Q = 9172140
T:
	if S&255 != 0 {
		goto U
	}
	R = Fn26126(m, Q, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a6 {
		goto V
	}
	j = b + 69
	if f == 1 {
		goto W
	}
	bI = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(j)+21)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(j))) = bL
	w = R
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 1 {
		goto Y
	}
Z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	if bd == 0 {
		goto aa
	}
ab:
	if as == 1 {
		goto ac
	}
ad:
	at = 24278708
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[90])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bg)
	p = at
	goto f
P:
	aq = base.B2i32(ap != 95)
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = 9158658
	goto T
U:
	a1 = Fn26162(m, Q, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
V:
	Fn26139(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
W:
	bE = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(j)+21)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(j))) = bH
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+61)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+61)) = uint8(bb)
	w = ar
	goto X
Y:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(w)+44)) = 0
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1126769691
	be = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(be)
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(w)+52)) = 1
	goto ad
A:
	if P != 99 {
		goto c
	}
	if au&255 != 110 {
		goto c
	}
	goto B
C:
	aw = base.B2i32(av != 95)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
F:
	bj = Fn26159(m, 9190510, c+40, c+8, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24278936
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bl = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bm)
	bM = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+77)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+85)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+90)) = bP
	p = 24278936
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	bQ = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(k))) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(k)+21)) = bT
	p = ax
	goto f
H:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bw == 0 {
		goto b
	}
	goto i
	goto i
}
func Fn27363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cE, b, bO, cF, c, cG, bP, u, bF, v, cH, bG, w, bQ, bH, cI int32
	var cJ, bR, cK, cL, bS, cM, bT, bU, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, bV, c3, d, c4, bW, bX, x, bI int32
	var y, c5, bJ, z, bY, bK, c6, c7, bZ, c8, c9, b0, da, b1, b2, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, b3, dt, du, b4, dv, dw, b5, dx, dy, b6, A, dz, f, dA, dB int32
	var dC, dD, dE, dF, dG, b7, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, b8, d5 int32
	var e, d6, b9, B, bL, C, d7, bM, D, ca, bN, d8, d9, cb, ea, eb int32
	var cc, ec, cd, ce, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, cf, cg, et, eu, ch, ev, ew, ci, ex, ey, ez, eA int32
	var cj, E, F, G, eB, H, I, g, eC, J, K, eD, L, N, eE, O int32
	var P, Q, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, R, S, T, eV, U, V, h, eW, W, X, eX, Y, Z, eY int32
	var aa, ab, ac, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ad, ae, af, ff, ag, ah, i, fg, ai, aj, fh, ak, al int32
	var fi, am, an, ao, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, ap, aq, ar, fz, as, at, j, fA, au, av, fB, aw int32
	var ax, fC, ay, az, aA, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, aB, aC, aD, fT, aE, aF, k, fU, aG, aH, fV int32
	var aI, aJ, fW, aK, aL, aM, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, aN, aO, aP, gd, aQ, aR, l, ge, aS, aT int32
	var gf, aU, aV, gg, aW, aX, aY, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aZ, a0, a1, gy, a2, a3, n, gz, a4 int32
	var a5, gA, a6, a7, gB, a8, a9, ba, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, bb, bc, bd, gS, be, bf, o, gT int32
	var bg, bh, gU, bi, bj, gV, bk, bl, bm, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, bn, bo, bp, hc, bq, br, p int32
	var hd, bs, bt, he, bu, bv, hf, bw, bx, by, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, bz, r int32
	var bA, hA, bB, s, q, hB, bC, hC, bD, hD, bE, t, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, ck, cl, iK, iL, cm, cn, iM, iN, co, cp, iO, iP, cq int64
	var cr, iQ, iR, cs, ct, iS, iT, cu, cv, iU, iV, cw, cx, iW, iX, cy int64
	var cz, iY, iZ, cA, cB, i0, i1, cC, cD int64
	cE = m.G0
	b = cE - 752
	m.G0 = b
	bO = b + 512
	cF = m.G0
	c = cF - 176
	m.G0 = c
	cG = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	hU = *(*int64)(unsafe.Add(a, uint32(l3+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = hU
	bP = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	u = c
	bF = bP
	v = 4
	for {
		if v&3 != 0 {
			bS = bF
		} else {
			cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>2))+uint32(_consts[104]))))
			bG = 24
			w = base.I32_rotl(bF, bG)
			bQ = 8
			bH = 255
			cI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(bQ)%32))&bH)+uint32(_consts[105]))))
			cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w&bH)+uint32(_consts[105]))))
			bR = 16
			cK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(bR)%32))&bH)+uint32(_consts[105]))))
			cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(bG)%32)))+uint32(_consts[105]))))
			bS = cH ^ (cI<<(uint(bQ)%32) | cJ | cK<<(uint(bR)%32) | cL<<(uint(bG)%32))
		}
		cM = *(*int32)(unsafe.Add(a, uint32(u)))
		bT = bS ^ cM
		*(*int32)(unsafe.Add(a, uint32(u+16))) = bT
		bU = v + 1
		if bU != 44 {
			u = u + 4
			bF = bT
			v = bU
			continue
		}
		break
		break
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = cN
	hV = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+516))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+524))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+532))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+540))) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+548))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+556))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+564))) = h1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+572))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bO - -64))) = cP
	h2 = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+580))) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+588))) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+596))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+604))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+612))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+620))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+628))) = h8
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+636))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+640))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+644))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+648))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+652))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+656))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+660))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+664))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+668))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+672))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+676))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+680))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+684))) = c2
	m.G0 = c + 176
	bV = b + 336
	c3 = m.G0
	d = c3 - 176
	m.G0 = d
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	bW = 4
	h9 = *(*int64)(unsafe.Add(a, uint32(l3+bW)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = h9
	bX = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bX
	x = d
	bI = bX
	y = bW
	for {
		if y&3 != 0 {
			b0 = bI
		} else {
			c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>2))+uint32(_consts[104]))))
			bJ = 24
			z = base.I32_rotl(bI, bJ)
			bY = 8
			bK = 255
			c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bY)%32))&bK)+uint32(_consts[105]))))
			c7 = int32(*(*uint8)(unsafe.Add(a, uint32(z&bK)+uint32(_consts[105]))))
			bZ = 16
			c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bZ)%32))&bK)+uint32(_consts[105]))))
			c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bJ)%32)))+uint32(_consts[105]))))
			b0 = c5 ^ (c6<<(uint(bY)%32) | c7 | c8<<(uint(bZ)%32) | c9<<(uint(bJ)%32))
		}
		da = *(*int32)(unsafe.Add(a, uint32(x)))
		b1 = b0 ^ da
		*(*int32)(unsafe.Add(a, uint32(x+16))) = b1
		b2 = y + 1
		if b2 != 44 {
			x = x + 4
			bI = b1
			y = b2
			continue
		}
		break
		break
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = db
	ia = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+340))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+348))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+356))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+364))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+372))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+380))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = ih
	dc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+396))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bV - -64))) = dd
	ii = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = il
	im = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = im
	in = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+444))) = in
	io = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = io
	de = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+460))) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+464))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+468))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+476))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+480))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+488))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+492))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+496))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+500))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+504))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = dq
	m.G0 = d + 176
	dr = *(*int32)(unsafe.Add(a, uint32(b)+592))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+416))
	b3 = dr ^ ds
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b3
	dt = *(*int32)(unsafe.Add(a, uint32(b)+596))
	du = *(*int32)(unsafe.Add(a, uint32(b)+420))
	b4 = dt ^ du
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b4
	dv = *(*int32)(unsafe.Add(a, uint32(b)+600))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	b5 = dv ^ dw
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b5
	dx = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+428))
	b6 = dx ^ dy
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b6
	A = b3 | b4 | b5 | b6
	if int32(uint32(A)>>24)|(A|(int32(uint32(A)>>16)|int32(uint32(A)>>8)))&255 == 0 {
		dz = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
		f = 90
		dA = dz ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(dA)
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1))))
		dC = dB ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(dC)
		dD = int32(*(*uint8)(unsafe.Add(a, uint32(l3+2))))
		dE = dD ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(dE)
		dF = int32(*(*uint8)(unsafe.Add(a, uint32(l3+3))))
		dG = dF ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(dG)
		b7 = 4
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b7))))
		dI = dH ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(dI)
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+5))))
		dK = dJ ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+325)) = uint8(dK)
		dL = int32(*(*uint8)(unsafe.Add(a, uint32(l3+6))))
		dM = dL ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+326)) = uint8(dM)
		dN = int32(*(*uint8)(unsafe.Add(a, uint32(l3+7))))
		dO = dN ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(dO)
		dP = int32(*(*uint8)(unsafe.Add(a, uint32(l3+8))))
		dQ = dP ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(dQ)
		dR = int32(*(*uint8)(unsafe.Add(a, uint32(l3+9))))
		dS = dR ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+329)) = uint8(dS)
		dT = int32(*(*uint8)(unsafe.Add(a, uint32(l3+10))))
		dU = dT ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+330)) = uint8(dU)
		dV = int32(*(*uint8)(unsafe.Add(a, uint32(l3+11))))
		dW = dV ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+331)) = uint8(dW)
		dX = int32(*(*uint8)(unsafe.Add(a, uint32(l3+12))))
		dY = dX ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(dY)
		dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+13))))
		d0 = dZ ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+333)) = uint8(d0)
		d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+14))))
		d2 = d1 ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+334)) = uint8(d2)
		d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+15))))
		d4 = d3 ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(d4)
		b8 = b + 336
		d5 = m.G0
		e = d5 - 176
		m.G0 = e
		d6 = *(*int32)(unsafe.Add(a, uint32(b+320)))
		*(*int32)(unsafe.Add(a, uint32(e))) = d6
		ip = *(*int64)(unsafe.Add(a, uint32(b+324)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = ip
		b9 = *(*int32)(unsafe.Add(a, uint32(b+332)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = b9
		B = e
		bL = b9
		C = b7
		for {
			if C&3 != 0 {
				cc = bL
			} else {
				d7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>2))+uint32(_consts[104]))))
				bM = 24
				D = base.I32_rotl(bL, bM)
				ca = 8
				bN = 255
				d8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(ca)%32))&bN)+uint32(_consts[105]))))
				d9 = int32(*(*uint8)(unsafe.Add(a, uint32(D&bN)+uint32(_consts[105]))))
				cb = 16
				ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(cb)%32))&bN)+uint32(_consts[105]))))
				eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(bM)%32)))+uint32(_consts[105]))))
				cc = d7 ^ (d8<<(uint(ca)%32) | d9 | ea<<(uint(cb)%32) | eb<<(uint(bM)%32))
			}
			ec = *(*int32)(unsafe.Add(a, uint32(B)))
			cd = cc ^ ec
			*(*int32)(unsafe.Add(a, uint32(B+16))) = cd
			ce = C + 1
			if ce != 44 {
				B = B + 4
				bL = cd
				C = ce
				continue
			}
			break
			break
		}
		ed = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(b8))) = ed
		iq = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+340))) = iq
		ir = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+348))) = ir
		is = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+356))) = is
		it = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+364))) = it
		iu = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+372))) = iu
		iv = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+380))) = iv
		iw = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+388))) = iw
		ee = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+396))) = ee
		ef = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(b8 - -64))) = ef
		ix = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+404))) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+412))) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+420))) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+428))) = iA
		iB = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+436))) = iB
		iC = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+444))) = iC
		iD = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+452))) = iD
		eg = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+460))) = eg
		eh = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+464))) = eh
		ei = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+468))) = ei
		ej = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+472))) = ej
		ek = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+476))) = ek
		el = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+480))) = el
		em = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+484))) = em
		en = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+488))) = en
		eo = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+492))) = eo
		ep = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+496))) = ep
		eq = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+500))) = eq
		er = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+504))) = er
		es = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+508))) = es
		m.G0 = e + 176
	} else {
	}
	cf = b + 416
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iF
	Fn27364(m, b+736, l2, b+512)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+740))
	et = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = cg ^ (et ^ eu)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+736))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = ch ^ (ev ^ ew)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+748))
	ex = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = ci ^ (ex ^ ey)
	ez = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+344))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+744))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = ez ^ eA ^ cj
	iG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iJ
	E = b + 704
	F = b + 304
	G = b + 288
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(F)+12))
	I = 22
	g = 1020
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&g)+uint32(_consts[106])))
	J = *(*int32)(unsafe.Add(a, uint32(F)+8))
	K = 14
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(K)%32))&g)+uint32(_consts[107])))
	L = *(*int32)(unsafe.Add(a, uint32(F)+4))
	N = 6
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&g)+uint32(_consts[108])))
	O = *(*int32)(unsafe.Add(a, uint32(F)))
	P = 255
	Q = 2
	eF = *(*int32)(unsafe.Add(a, uint32(O&P<<(uint(Q)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(E))) = eB ^ (eC ^ (eD ^ (eE ^ eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(I)%32))&g)+uint32(_consts[106])))
	eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&g)+uint32(_consts[107])))
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(N)%32))&g)+uint32(_consts[108])))
	eK = *(*int32)(unsafe.Add(a, uint32(L&P<<(uint(Q)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eG ^ (eH ^ (eI ^ (eJ ^ eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(I)%32))&g)+uint32(_consts[106])))
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&g)+uint32(_consts[107])))
	eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(N)%32))&g)+uint32(_consts[108])))
	eP = *(*int32)(unsafe.Add(a, uint32(J&P<<(uint(Q)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = eL ^ (eM ^ (eN ^ (eO ^ eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(I)%32))&g)+uint32(_consts[106])))
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&g)+uint32(_consts[107])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&g)+uint32(_consts[108])))
	eU = *(*int32)(unsafe.Add(a, uint32(H&P<<(uint(Q)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eQ ^ (eR ^ (eS ^ (eT ^ eU)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	iK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iL
	R = b + 704
	S = b + 272
	T = b + 256
	eV = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(S)+12))
	V = 22
	h = 1020
	eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&h)+uint32(_consts[106])))
	W = *(*int32)(unsafe.Add(a, uint32(S)+8))
	X = 14
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(X)%32))&h)+uint32(_consts[107])))
	Y = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Z = 6
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&h)+uint32(_consts[108])))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	ab = 255
	ac = 2
	eZ = *(*int32)(unsafe.Add(a, uint32(aa&ab<<(uint(ac)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(R))) = eV ^ (eW ^ (eX ^ (eY ^ eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&h)+uint32(_consts[106])))
	e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&h)+uint32(_consts[107])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Z)%32))&h)+uint32(_consts[108])))
	e4 = *(*int32)(unsafe.Add(a, uint32(Y&ab<<(uint(ac)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e0 ^ (e1 ^ (e2 ^ (e3 ^ e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&h)+uint32(_consts[106])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&h)+uint32(_consts[107])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(Z)%32))&h)+uint32(_consts[108])))
	e9 = *(*int32)(unsafe.Add(a, uint32(W&ab<<(uint(ac)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = e5 ^ (e6 ^ (e7 ^ (e8 ^ e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&h)+uint32(_consts[106])))
	fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&h)+uint32(_consts[107])))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&h)+uint32(_consts[108])))
	fe = *(*int32)(unsafe.Add(a, uint32(U&ab<<(uint(ac)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = fa ^ (fb ^ (fc ^ (fd ^ fe)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	iM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iN
	ad = b + 704
	ae = b + 240
	af = b + 224
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ah = 22
	i = 1020
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ah)%32))&i)+uint32(_consts[106])))
	ai = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = 14
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(aj)%32))&i)+uint32(_consts[107])))
	ak = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	al = 6
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&i)+uint32(_consts[108])))
	am = *(*int32)(unsafe.Add(a, uint32(ae)))
	an = 255
	ao = 2
	fj = *(*int32)(unsafe.Add(a, uint32(am&an<<(uint(ao)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff ^ (fg ^ (fh ^ (fi ^ fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ah)%32))&i)+uint32(_consts[106])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(aj)%32))&i)+uint32(_consts[107])))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(al)%32))&i)+uint32(_consts[108])))
	fo = *(*int32)(unsafe.Add(a, uint32(ak&an<<(uint(ao)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = fk ^ (fl ^ (fm ^ (fn ^ fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ah)%32))&i)+uint32(_consts[106])))
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(aj)%32))&i)+uint32(_consts[107])))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(al)%32))&i)+uint32(_consts[108])))
	ft = *(*int32)(unsafe.Add(a, uint32(ai&an<<(uint(ao)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = fp ^ (fq ^ (fr ^ (fs ^ ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ah)%32))&i)+uint32(_consts[106])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(aj)%32))&i)+uint32(_consts[107])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&i)+uint32(_consts[108])))
	fy = *(*int32)(unsafe.Add(a, uint32(ag&an<<(uint(ao)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = fu ^ (fv ^ (fw ^ (fx ^ fy)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	iO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iP
	ap = b + 704
	aq = b + 208
	ar = b + 192
	fz = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	at = 22
	j = 1020
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(at)%32))&j)+uint32(_consts[106])))
	au = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	av = 14
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(av)%32))&j)+uint32(_consts[107])))
	aw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ax = 6
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&j)+uint32(_consts[108])))
	ay = *(*int32)(unsafe.Add(a, uint32(aq)))
	az = 255
	aA = 2
	fD = *(*int32)(unsafe.Add(a, uint32(ay&az<<(uint(aA)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fz ^ (fA ^ (fB ^ (fC ^ fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(at)%32))&j)+uint32(_consts[106])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(av)%32))&j)+uint32(_consts[107])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ax)%32))&j)+uint32(_consts[108])))
	fI = *(*int32)(unsafe.Add(a, uint32(aw&az<<(uint(aA)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = fE ^ (fF ^ (fG ^ (fH ^ fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&j)+uint32(_consts[106])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&j)+uint32(_consts[107])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ax)%32))&j)+uint32(_consts[108])))
	fN = *(*int32)(unsafe.Add(a, uint32(au&az<<(uint(aA)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = fJ ^ (fK ^ (fL ^ (fM ^ fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&j)+uint32(_consts[106])))
	fQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&j)+uint32(_consts[107])))
	fR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&j)+uint32(_consts[108])))
	fS = *(*int32)(unsafe.Add(a, uint32(as&az<<(uint(aA)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = fO ^ (fP ^ (fQ ^ (fR ^ fS)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	iQ = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iR
	aB = b + 704
	aC = b + 176
	aD = b + 160
	fT = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aF = 22
	k = 1020
	fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&k)+uint32(_consts[106])))
	aG = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aH = 14
	fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&k)+uint32(_consts[107])))
	aI = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aJ = 6
	fW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&k)+uint32(_consts[108])))
	aK = *(*int32)(unsafe.Add(a, uint32(aC)))
	aL = 255
	aM = 2
	fX = *(*int32)(unsafe.Add(a, uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fT ^ (fU ^ (fV ^ (fW ^ fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aF)%32))&k)+uint32(_consts[106])))
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&k)+uint32(_consts[107])))
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&k)+uint32(_consts[108])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = fY ^ (fZ ^ (f0 ^ (f1 ^ f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&k)+uint32(_consts[106])))
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&k)+uint32(_consts[107])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aJ)%32))&k)+uint32(_consts[108])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = f3 ^ (f4 ^ (f5 ^ (f6 ^ f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&k)+uint32(_consts[106])))
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&k)+uint32(_consts[107])))
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&k)+uint32(_consts[108])))
	gc = *(*int32)(unsafe.Add(a, uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = f8 ^ (f9 ^ (ga ^ (gb ^ gc)))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	iS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iT
	aN = b + 704
	aO = b + 144
	aP = b + 128
	gd = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aR = 22
	l = 1020
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aR)%32))&l)+uint32(_consts[106])))
	aS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aT = 14
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aT)%32))&l)+uint32(_consts[107])))
	aU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aV = 6
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&l)+uint32(_consts[108])))
	aW = *(*int32)(unsafe.Add(a, uint32(aO)))
	aX = 255
	aY = 2
	gh = *(*int32)(unsafe.Add(a, uint32(aW&aX<<(uint(aY)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aN))) = gd ^ (ge ^ (gf ^ (gg ^ gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aR)%32))&l)+uint32(_consts[106])))
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aT)%32))&l)+uint32(_consts[107])))
	gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aV)%32))&l)+uint32(_consts[108])))
	gm = *(*int32)(unsafe.Add(a, uint32(aU&aX<<(uint(aY)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = gi ^ (gj ^ (gk ^ (gl ^ gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aR)%32))&l)+uint32(_consts[106])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aT)%32))&l)+uint32(_consts[107])))
	gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aV)%32))&l)+uint32(_consts[108])))
	gs = *(*int32)(unsafe.Add(a, uint32(aS&aX<<(uint(aY)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = gn ^ (gp ^ (gq ^ (gr ^ gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aR)%32))&l)+uint32(_consts[106])))
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aT)%32))&l)+uint32(_consts[107])))
	gw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&l)+uint32(_consts[108])))
	gx = *(*int32)(unsafe.Add(a, uint32(aQ&aX<<(uint(aY)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = gt ^ (gu ^ (gv ^ (gw ^ gx)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	iU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iV
	aZ = b + 704
	a0 = b + 112
	a1 = b + 96
	gy = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a3 = 22
	n = 1020
	gz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a3)%32))&n)+uint32(_consts[106])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a5 = 14
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a5)%32))&n)+uint32(_consts[107])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a7 = 6
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a7)%32))&n)+uint32(_consts[108])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a9 = 255
	ba = 2
	gC = *(*int32)(unsafe.Add(a, uint32(a8&a9<<(uint(ba)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gy ^ (gz ^ (gA ^ (gB ^ gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a3)%32))&n)+uint32(_consts[106])))
	gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a5)%32))&n)+uint32(_consts[107])))
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a7)%32))&n)+uint32(_consts[108])))
	gH = *(*int32)(unsafe.Add(a, uint32(a6&a9<<(uint(ba)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gD ^ (gE ^ (gF ^ (gG ^ gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a3)%32))&n)+uint32(_consts[106])))
	gK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a5)%32))&n)+uint32(_consts[107])))
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a7)%32))&n)+uint32(_consts[108])))
	gM = *(*int32)(unsafe.Add(a, uint32(a4&a9<<(uint(ba)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a3)%32))&n)+uint32(_consts[106])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a5)%32))&n)+uint32(_consts[107])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a7)%32))&n)+uint32(_consts[108])))
	gR = *(*int32)(unsafe.Add(a, uint32(a2&a9<<(uint(ba)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = gN ^ (gO ^ (gP ^ (gQ ^ gR)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	iW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iX
	bb = b + 704
	bc = b + 80
	bd = b - -64
	gS = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bf = 22
	o = 1020
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bf)%32))&o)+uint32(_consts[106])))
	bg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bh = 14
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bh)%32))&o)+uint32(_consts[107])))
	bi = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bj = 6
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bj)%32))&o)+uint32(_consts[108])))
	bk = *(*int32)(unsafe.Add(a, uint32(bc)))
	bl = 255
	bm = 2
	gW = *(*int32)(unsafe.Add(a, uint32(bk&bl<<(uint(bm)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bb))) = gS ^ (gT ^ (gU ^ (gV ^ gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bf)%32))&o)+uint32(_consts[106])))
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bh)%32))&o)+uint32(_consts[107])))
	g0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bj)%32))&o)+uint32(_consts[108])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bi&bl<<(uint(bm)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = gX ^ (gY ^ (gZ ^ (g0 ^ g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bf)%32))&o)+uint32(_consts[106])))
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bh)%32))&o)+uint32(_consts[107])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bj)%32))&o)+uint32(_consts[108])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bg&bl<<(uint(bm)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bf)%32))&o)+uint32(_consts[106])))
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bh)%32))&o)+uint32(_consts[107])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bj)%32))&o)+uint32(_consts[108])))
	hb = *(*int32)(unsafe.Add(a, uint32(be&bl<<(uint(bm)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = g7 ^ (g8 ^ (g9 ^ (ha ^ hb)))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	iY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iZ
	bn = b + 704
	bo = b + 48
	bp = b + 32
	hc = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	br = 22
	p = 1020
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(br)%32))&p)+uint32(_consts[106])))
	bs = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bt = 14
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bt)%32))&p)+uint32(_consts[107])))
	bu = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bv = 6
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bv)%32))&p)+uint32(_consts[108])))
	bw = *(*int32)(unsafe.Add(a, uint32(bo)))
	bx = 255
	by = 2
	hg = *(*int32)(unsafe.Add(a, uint32(bw&bx<<(uint(by)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bn))) = hc ^ (hd ^ (he ^ (hf ^ hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(br)%32))&p)+uint32(_consts[106])))
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bt)%32))&p)+uint32(_consts[107])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bv)%32))&p)+uint32(_consts[108])))
	hl = *(*int32)(unsafe.Add(a, uint32(bu&bx<<(uint(by)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = hh ^ (hi ^ (hj ^ (hk ^ hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(br)%32))&p)+uint32(_consts[106])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bt)%32))&p)+uint32(_consts[107])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bv)%32))&p)+uint32(_consts[108])))
	hq = *(*int32)(unsafe.Add(a, uint32(bs&bx<<(uint(by)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = hm ^ (hn ^ (ho ^ (hp ^ hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(br)%32))&p)+uint32(_consts[106])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bt)%32))&p)+uint32(_consts[107])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bv)%32))&p)+uint32(_consts[108])))
	hv = *(*int32)(unsafe.Add(a, uint32(bq&bx<<(uint(by)%32))+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = hr ^ (hs ^ (ht ^ (hu ^ hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ci ^ hw
	hx = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cj ^ hx
	hy = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cg ^ hy
	hz = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ch ^ hz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = i1
	bz = b + 704
	r = 16
	bA = b + r
	hA = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	s = 8
	q = 255
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(s)%32))&q)+uint32(_consts[105]))))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bC&q)+uint32(_consts[105]))))
	bD = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(r)%32))&q)+uint32(_consts[105]))))
	bE = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	t = 24
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(t)%32)))+uint32(_consts[105]))))
	*(*int32)(unsafe.Add(a, uint32(bz))) = hA ^ (hB<<(uint(s)%32) | hC | hD<<(uint(r)%32) | hE<<(uint(t)%32))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bB&q)+uint32(_consts[105]))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(s)%32))&q)+uint32(_consts[105]))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(r)%32))&q)+uint32(_consts[105]))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(t)%32)))+uint32(_consts[105]))))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = hF ^ (hG | hH<<(uint(s)%32) | hI<<(uint(r)%32) | hJ<<(uint(t)%32))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bD&q)+uint32(_consts[105]))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(s)%32))&q)+uint32(_consts[105]))))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(r)%32))&q)+uint32(_consts[105]))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(t)%32)))+uint32(_consts[105]))))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = hK ^ (hL | hM<<(uint(s)%32) | hN<<(uint(r)%32) | hO<<(uint(t)%32))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE&q)+uint32(_consts[105]))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(s)%32))&q)+uint32(_consts[105]))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(r)%32))&q)+uint32(_consts[105]))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(t)%32)))+uint32(_consts[105]))))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = hP ^ (hQ | hR<<(uint(s)%32) | hS<<(uint(r)%32) | hT<<(uint(t)%32))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = cC
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = cD
	m.G0 = b + 752
	return
}
func Fn27365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cu, b, by, cv, c, cw, bz, W, bo, X, cx, bp, Y, bA, bq, cy int32
	var cz, bB, cA, cB, bC, cC, bD, bE, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, bF, cT, d, cU, bG, bH, Z, br int32
	var aa, cV, bs, ab, bI, bt, cW, cX, bJ, cY, cZ, bK, c0, bL, bM, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, bN, dj, dk, bO, dl, dm, bP, dn, do, bQ, ac, dp, f, dq, dr int32
	var ds, dt, du, dv, dw, bR, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bS, dV int32
	var e, dW, bT, ad, bu, ae, dX, bv, af, bU, bw, dY, dZ, bV, d0, d1 int32
	var bW, d2, bX, bY, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, bZ, bx, ag, b0, b1, b2, ej, ek, b3, el, em, b4 int32
	var en, eo, ep, eq, b5, b6, er, es, b7, r, et, eu, b8, ev, ew, s int32
	var ex, ey, b9, ah, ai, aj, ez, ak, u, g, eA, al, eB, am, eC, an int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, ao, ap, aq, eX, ar, v, h, eY, as, eZ, at, w int32
	var e0, au, x, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, av, aw, ax, fl, ay, y, i, fm, az int32
	var fn, aA, z, fo, aB, A, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, aC, aD, aE, fJ, aF, B int32
	var j, fK, aG, fL, aH, C, fM, aI, D, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, aJ, aK, aL int32
	var f7, aM, E, k, f8, aN, f9, aO, F, ga, aP, G, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var aQ, aR, aS, gw, aT, H, l, gx, aU, gy, aV, I, gz, aW, J, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, aX, aY, aZ, gU, a0, K, n, gV, a1, gW, a2, L, gX int32
	var a3, N, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, a4, a5, a6, hi, a7, O, o, hj, a8, hk int32
	var a9, P, hl, ba, Q, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, bb, bc, bd, hG, be, R, p int32
	var hH, bf, hI, bg, S, hJ, bh, T, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var bi, t, bj, h8, bk, U, q, h9, bl, ia, bm, ib, bn, V, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, ca, cb, jg, jh, cc, cd, ji, jj, ce, cf, jk, jl, cg, ch, jm int64
	var jn, ci, cj, jo, jp, ck, cl, jq, jr, cm, cn, js, jt, co, cp, ju int64
	var jv, cq, cr, jw, jx, cs, ct int64
	cu = m.G0
	b = cu - 928
	m.G0 = b
	by = b + 512
	cv = m.G0
	c = cv - 176
	m.G0 = c
	cw = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	it = *(*int64)(unsafe.Add(a, uint32(l2+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = it
	bz = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	W = c
	bo = bz
	X = 4
	for {
		if X&3 != 0 {
			bC = bo
		} else {
			cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X)>>2))+uint32(_consts[104]))))
			bp = 24
			Y = base.I32_rotl(bo, bp)
			bA = 8
			bq = 255
			cy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(bA)%32))&bq)+uint32(_consts[105]))))
			cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y&bq)+uint32(_consts[105]))))
			bB = 16
			cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(bB)%32))&bq)+uint32(_consts[105]))))
			cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(bp)%32)))+uint32(_consts[105]))))
			bC = cx ^ (cy<<(uint(bA)%32) | cz | cA<<(uint(bB)%32) | cB<<(uint(bp)%32))
		}
		cC = *(*int32)(unsafe.Add(a, uint32(W)))
		bD = bC ^ cC
		*(*int32)(unsafe.Add(a, uint32(W+16))) = bD
		bE = X + 1
		if bE != 44 {
			W = W + 4
			bo = bD
			X = bE
			continue
		}
		break
		break
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cD
	iu = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+516))) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+524))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+532))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+540))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+548))) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+556))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+564))) = iA
	cE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+572))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(by - -64))) = cF
	iB = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+580))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+588))) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+596))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+604))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+612))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+620))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+628))) = iH
	cG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+636))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+640))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+644))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+648))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+652))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+656))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+660))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+664))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+668))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+672))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+676))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+680))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+684))) = cS
	m.G0 = c + 176
	bF = b + 336
	cT = m.G0
	d = cT - 176
	m.G0 = d
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	bG = 4
	iI = *(*int64)(unsafe.Add(a, uint32(l2+bG)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = iI
	bH = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bH
	Z = d
	br = bH
	aa = bG
	for {
		if aa&3 != 0 {
			bK = br
		} else {
			cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>2))+uint32(_consts[104]))))
			bs = 24
			ab = base.I32_rotl(br, bs)
			bI = 8
			bt = 255
			cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(bI)%32))&bt)+uint32(_consts[105]))))
			cX = int32(*(*uint8)(unsafe.Add(a, uint32(ab&bt)+uint32(_consts[105]))))
			bJ = 16
			cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(bJ)%32))&bt)+uint32(_consts[105]))))
			cZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(bs)%32)))+uint32(_consts[105]))))
			bK = cV ^ (cW<<(uint(bI)%32) | cX | cY<<(uint(bJ)%32) | cZ<<(uint(bs)%32))
		}
		c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
		bL = bK ^ c0
		*(*int32)(unsafe.Add(a, uint32(Z+16))) = bL
		bM = aa + 1
		if bM != 44 {
			Z = Z + 4
			br = bL
			aa = bM
			continue
		}
		break
		break
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c1
	iJ = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+340))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+348))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+356))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+364))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+372))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+380))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = iP
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+396))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bF - -64))) = c3
	iQ = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+444))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = iW
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+460))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+464))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+468))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+476))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+480))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+488))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+492))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+496))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+500))) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+504))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = dg
	m.G0 = d + 176
	dh = *(*int32)(unsafe.Add(a, uint32(b)+592))
	di = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bN = dh ^ di
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bN
	dj = *(*int32)(unsafe.Add(a, uint32(b)+596))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bO = dj ^ dk
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bO
	dl = *(*int32)(unsafe.Add(a, uint32(b)+600))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bP = dl ^ dm
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bP
	dn = *(*int32)(unsafe.Add(a, uint32(b)+604))
	do = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bQ = dn ^ do
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bQ
	ac = bN | bO | bP | bQ
	if int32(uint32(ac)>>24)|(ac|(int32(uint32(ac)>>16)|int32(uint32(ac)>>8)))&255 == 0 {
		dp = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		f = 90
		dq = dp ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(dq)
		dr = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
		ds = dr ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(ds)
		dt = int32(*(*uint8)(unsafe.Add(a, uint32(l2+2))))
		du = dt ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(du)
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
		dw = dv ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(dw)
		bR = 4
		dx = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bR))))
		dy = dx ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(dy)
		dz = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
		dA = dz ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+325)) = uint8(dA)
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
		dC = dB ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+326)) = uint8(dC)
		dD = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
		dE = dD ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(dE)
		dF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
		dG = dF ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(dG)
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
		dI = dH ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+329)) = uint8(dI)
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+10))))
		dK = dJ ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+330)) = uint8(dK)
		dL = int32(*(*uint8)(unsafe.Add(a, uint32(l2+11))))
		dM = dL ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+331)) = uint8(dM)
		dN = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
		dO = dN ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(dO)
		dP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
		dQ = dP ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+333)) = uint8(dQ)
		dR = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
		dS = dR ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+334)) = uint8(dS)
		dT = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
		dU = dT ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dU)
		bS = b + 336
		dV = m.G0
		e = dV - 176
		m.G0 = e
		dW = *(*int32)(unsafe.Add(a, uint32(b+320)))
		*(*int32)(unsafe.Add(a, uint32(e))) = dW
		iX = *(*int64)(unsafe.Add(a, uint32(b+324)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = iX
		bT = *(*int32)(unsafe.Add(a, uint32(b+332)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
		ad = e
		bu = bT
		ae = bR
		for {
			if ae&3 != 0 {
				bW = bu
			} else {
				dX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>2))+uint32(_consts[104]))))
				bv = 24
				af = base.I32_rotl(bu, bv)
				bU = 8
				bw = 255
				dY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bU)%32))&bw)+uint32(_consts[105]))))
				dZ = int32(*(*uint8)(unsafe.Add(a, uint32(af&bw)+uint32(_consts[105]))))
				bV = 16
				d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bV)%32))&bw)+uint32(_consts[105]))))
				d1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bv)%32)))+uint32(_consts[105]))))
				bW = dX ^ (dY<<(uint(bU)%32) | dZ | d0<<(uint(bV)%32) | d1<<(uint(bv)%32))
			}
			d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
			bX = bW ^ d2
			*(*int32)(unsafe.Add(a, uint32(ad+16))) = bX
			bY = ae + 1
			if bY != 44 {
				ad = ad + 4
				bu = bX
				ae = bY
				continue
			}
			break
			break
		}
		d3 = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(bS))) = d3
		iY = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+340))) = iY
		iZ = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+348))) = iZ
		i0 = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+356))) = i0
		i1 = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+364))) = i1
		i2 = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+372))) = i2
		i3 = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+380))) = i3
		i4 = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+388))) = i4
		d4 = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+396))) = d4
		d5 = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(bS - -64))) = d5
		i5 = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+404))) = i5
		i6 = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+412))) = i6
		i7 = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+420))) = i7
		i8 = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+428))) = i8
		i9 = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+436))) = i9
		ja = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+444))) = ja
		jb = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+452))) = jb
		d6 = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+460))) = d6
		d7 = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+464))) = d7
		d8 = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+468))) = d8
		d9 = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+472))) = d9
		ea = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+476))) = ea
		eb = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+480))) = eb
		ec = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+484))) = ec
		ed = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+488))) = ed
		ee = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+492))) = ee
		ef = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+496))) = ef
		eg = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+500))) = eg
		eh = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+504))) = eh
		ei = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+508))) = ei
		m.G0 = e + 176
	} else {
	}
	Fn27364(m, b+736, l1, b+512)
	a = m.M
	bZ = b + 752
	base.MemoryCopy(m, bZ, b+336, int32(176))
	bx = 0
	for {
		ag = bZ + bx
		b0 = ag + 28
		b1 = 16
		b2 = ag + b1
		ej = *(*int32)(unsafe.Add(a, uint32(b2)))
		ek = Fn27342(m, ej)
		a = m.M
		b3 = ag + 20
		el = *(*int32)(unsafe.Add(a, uint32(b3)))
		em = Fn27342(m, el)
		a = m.M
		b4 = ag + 24
		en = *(*int32)(unsafe.Add(a, uint32(b4)))
		eo = Fn27342(m, en)
		a = m.M
		ep = *(*int32)(unsafe.Add(a, uint32(b0)))
		eq = Fn27342(m, ep)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b0))) = eq
		*(*int32)(unsafe.Add(a, uint32(b4))) = eo
		*(*int32)(unsafe.Add(a, uint32(b3))) = em
		*(*int32)(unsafe.Add(a, uint32(b2))) = ek
		b5 = bx + b1
		if b5 != 144 {
			bx = b5
			continue
		}
		break
		break
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	er = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+916))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b6 ^ (er ^ es)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	r = 16
	et = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+912))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b7 ^ (et ^ eu)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	ev = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+924))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = b8 ^ (ev ^ ew)
	s = 24
	ex = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+920))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = ex ^ ey ^ b9
	jc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jf
	ah = b + 704
	ai = b + 304
	aj = b + 288
	ez = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	u = 8
	g = 255
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(u)%32))&g)+uint32(_consts[110]))))
	al = *(*int32)(unsafe.Add(a, uint32(ai)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(al&g)+uint32(_consts[110]))))
	am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(r)%32))&g)+uint32(_consts[110]))))
	an = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(s)%32)))+uint32(_consts[110]))))
	eE = Fn27342(m, eA<<(uint(u)%32)|eB|eC<<(uint(r)%32)|eD<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = ez ^ eE
	eF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(an&g)+uint32(_consts[110]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(u)%32))&g)+uint32(_consts[110]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(r)%32))&g)+uint32(_consts[110]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(s)%32)))+uint32(_consts[110]))))
	eK = Fn27342(m, eG|eH<<(uint(u)%32)|eI<<(uint(r)%32)|eJ<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = eF ^ eK
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(am&g)+uint32(_consts[110]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(u)%32))&g)+uint32(_consts[110]))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(r)%32))&g)+uint32(_consts[110]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32)))+uint32(_consts[110]))))
	eQ = Fn27342(m, eM|eN<<(uint(u)%32)|eO<<(uint(r)%32)|eP<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = eL ^ eQ
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ak&g)+uint32(_consts[110]))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(u)%32))&g)+uint32(_consts[110]))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(r)%32))&g)+uint32(_consts[110]))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(s)%32)))+uint32(_consts[110]))))
	eW = Fn27342(m, eS|eT<<(uint(u)%32)|eU<<(uint(r)%32)|eV<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = eR ^ eW
	ca = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	jg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jh
	ao = b + 704
	ap = b + 272
	aq = b + 256
	eX = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	v = 8
	h = 255
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(v)%32))&h)+uint32(_consts[110]))))
	as = *(*int32)(unsafe.Add(a, uint32(ap)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(as&h)+uint32(_consts[110]))))
	at = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = 16
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(w)%32))&h)+uint32(_consts[110]))))
	au = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = 24
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(x)%32)))+uint32(_consts[110]))))
	e2 = Fn27342(m, eY<<(uint(v)%32)|eZ|e0<<(uint(w)%32)|e1<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = eX ^ e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(au&h)+uint32(_consts[110]))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(v)%32))&h)+uint32(_consts[110]))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(w)%32))&h)+uint32(_consts[110]))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(x)%32)))+uint32(_consts[110]))))
	e8 = Fn27342(m, e4|e5<<(uint(v)%32)|e6<<(uint(w)%32)|e7<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e3 ^ e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(at&h)+uint32(_consts[110]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(v)%32))&h)+uint32(_consts[110]))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(w)%32))&h)+uint32(_consts[110]))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32)))+uint32(_consts[110]))))
	fe = Fn27342(m, fa|fb<<(uint(v)%32)|fc<<(uint(w)%32)|fd<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = e9 ^ fe
	ff = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ar&h)+uint32(_consts[110]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(v)%32))&h)+uint32(_consts[110]))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(w)%32))&h)+uint32(_consts[110]))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(x)%32)))+uint32(_consts[110]))))
	fk = Fn27342(m, fg|fh<<(uint(v)%32)|fi<<(uint(w)%32)|fj<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ff ^ fk
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cc
	ji = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jj
	av = b + 704
	aw = b + 240
	ax = b + 224
	fl = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	y = 8
	i = 255
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(y)%32))&i)+uint32(_consts[110]))))
	az = *(*int32)(unsafe.Add(a, uint32(aw)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(az&i)+uint32(_consts[110]))))
	aA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	z = 16
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(z)%32))&i)+uint32(_consts[110]))))
	aB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	A = 24
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(A)%32)))+uint32(_consts[110]))))
	fq = Fn27342(m, fm<<(uint(y)%32)|fn|fo<<(uint(z)%32)|fp<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = fl ^ fq
	fr = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aB&i)+uint32(_consts[110]))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(y)%32))&i)+uint32(_consts[110]))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(z)%32))&i)+uint32(_consts[110]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(A)%32)))+uint32(_consts[110]))))
	fw = Fn27342(m, fs|ft<<(uint(y)%32)|fu<<(uint(z)%32)|fv<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fr ^ fw
	fx = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aA&i)+uint32(_consts[110]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(y)%32))&i)+uint32(_consts[110]))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(z)%32))&i)+uint32(_consts[110]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(A)%32)))+uint32(_consts[110]))))
	fC = Fn27342(m, fy|fz<<(uint(y)%32)|fA<<(uint(z)%32)|fB<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = fx ^ fC
	fD = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ay&i)+uint32(_consts[110]))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(y)%32))&i)+uint32(_consts[110]))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(z)%32))&i)+uint32(_consts[110]))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(A)%32)))+uint32(_consts[110]))))
	fI = Fn27342(m, fE|fF<<(uint(y)%32)|fG<<(uint(z)%32)|fH<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = fD ^ fI
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ce
	jk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jl
	aC = b + 704
	aD = b + 208
	aE = b + 192
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	B = 8
	j = 255
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(B)%32))&j)+uint32(_consts[110]))))
	aG = *(*int32)(unsafe.Add(a, uint32(aD)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aG&j)+uint32(_consts[110]))))
	aH = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	C = 16
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(C)%32))&j)+uint32(_consts[110]))))
	aI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	D = 24
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(D)%32)))+uint32(_consts[110]))))
	fO = Fn27342(m, fK<<(uint(B)%32)|fL|fM<<(uint(C)%32)|fN<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC))) = fJ ^ fO
	fP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aI&j)+uint32(_consts[110]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(B)%32))&j)+uint32(_consts[110]))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(C)%32))&j)+uint32(_consts[110]))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(D)%32)))+uint32(_consts[110]))))
	fU = Fn27342(m, fQ|fR<<(uint(B)%32)|fS<<(uint(C)%32)|fT<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fP ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aH&j)+uint32(_consts[110]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(B)%32))&j)+uint32(_consts[110]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(C)%32))&j)+uint32(_consts[110]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(D)%32)))+uint32(_consts[110]))))
	f0 = Fn27342(m, fW|fX<<(uint(B)%32)|fY<<(uint(C)%32)|fZ<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = fV ^ f0
	f1 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF&j)+uint32(_consts[110]))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(B)%32))&j)+uint32(_consts[110]))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(C)%32))&j)+uint32(_consts[110]))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(D)%32)))+uint32(_consts[110]))))
	f6 = Fn27342(m, f2|f3<<(uint(B)%32)|f4<<(uint(C)%32)|f5<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = f1 ^ f6
	cg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	jm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jn
	aJ = b + 704
	aK = b + 176
	aL = b + 160
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	E = 8
	k = 255
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(E)%32))&k)+uint32(_consts[110]))))
	aN = *(*int32)(unsafe.Add(a, uint32(aK)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aN&k)+uint32(_consts[110]))))
	aO = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	F = 16
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(F)%32))&k)+uint32(_consts[110]))))
	aP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	G = 24
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(G)%32)))+uint32(_consts[110]))))
	gc = Fn27342(m, f8<<(uint(E)%32)|f9|ga<<(uint(F)%32)|gb<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7 ^ gc
	gd = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aP&k)+uint32(_consts[110]))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(E)%32))&k)+uint32(_consts[110]))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(F)%32))&k)+uint32(_consts[110]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(G)%32)))+uint32(_consts[110]))))
	gi = Fn27342(m, ge|gf<<(uint(E)%32)|gg<<(uint(F)%32)|gh<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = gd ^ gi
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aO&k)+uint32(_consts[110]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(E)%32))&k)+uint32(_consts[110]))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(F)%32))&k)+uint32(_consts[110]))))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(G)%32)))+uint32(_consts[110]))))
	gp = Fn27342(m, gk|gl<<(uint(E)%32)|gm<<(uint(F)%32)|gn<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gj ^ gp
	gq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(aM&k)+uint32(_consts[110]))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(E)%32))&k)+uint32(_consts[110]))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(F)%32))&k)+uint32(_consts[110]))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(G)%32)))+uint32(_consts[110]))))
	gv = Fn27342(m, gr|gs<<(uint(E)%32)|gt<<(uint(F)%32)|gu<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = gq ^ gv
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	jo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jp
	aQ = b + 704
	aR = b + 144
	aS = b + 128
	gw = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	H = 8
	l = 255
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(H)%32))&l)+uint32(_consts[110]))))
	aU = *(*int32)(unsafe.Add(a, uint32(aR)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aU&l)+uint32(_consts[110]))))
	aV = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	I = 16
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(I)%32))&l)+uint32(_consts[110]))))
	aW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	J = 24
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(J)%32)))+uint32(_consts[110]))))
	gB = Fn27342(m, gx<<(uint(H)%32)|gy|gz<<(uint(I)%32)|gA<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw ^ gB
	gC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aW&l)+uint32(_consts[110]))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(H)%32))&l)+uint32(_consts[110]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(I)%32))&l)+uint32(_consts[110]))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(J)%32)))+uint32(_consts[110]))))
	gH = Fn27342(m, gD|gE<<(uint(H)%32)|gF<<(uint(I)%32)|gG<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = gC ^ gH
	gI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV&l)+uint32(_consts[110]))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(H)%32))&l)+uint32(_consts[110]))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(I)%32))&l)+uint32(_consts[110]))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(J)%32)))+uint32(_consts[110]))))
	gN = Fn27342(m, gJ|gK<<(uint(H)%32)|gL<<(uint(I)%32)|gM<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gI ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aT&l)+uint32(_consts[110]))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(H)%32))&l)+uint32(_consts[110]))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(I)%32))&l)+uint32(_consts[110]))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(J)%32)))+uint32(_consts[110]))))
	gT = Fn27342(m, gP|gQ<<(uint(H)%32)|gR<<(uint(I)%32)|gS<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gO ^ gT
	ck = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	jq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jr
	aX = b + 704
	aY = b + 112
	aZ = b + 96
	gU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	K = 8
	n = 255
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(K)%32))&n)+uint32(_consts[110]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a1&n)+uint32(_consts[110]))))
	a2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	L = 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(L)%32))&n)+uint32(_consts[110]))))
	a3 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	N = 24
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(N)%32)))+uint32(_consts[110]))))
	gZ = Fn27342(m, gV<<(uint(K)%32)|gW|gX<<(uint(L)%32)|gY<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX))) = gU ^ gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(a3&n)+uint32(_consts[110]))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(K)%32))&n)+uint32(_consts[110]))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(L)%32))&n)+uint32(_consts[110]))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(N)%32)))+uint32(_consts[110]))))
	g5 = Fn27342(m, g1|g2<<(uint(K)%32)|g3<<(uint(L)%32)|g4<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = g0 ^ g5
	g6 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2&n)+uint32(_consts[110]))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(K)%32))&n)+uint32(_consts[110]))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(L)%32))&n)+uint32(_consts[110]))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(N)%32)))+uint32(_consts[110]))))
	hb = Fn27342(m, g7|g8<<(uint(K)%32)|g9<<(uint(L)%32)|ha<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = g6 ^ hb
	hc = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(a0&n)+uint32(_consts[110]))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(K)%32))&n)+uint32(_consts[110]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(L)%32))&n)+uint32(_consts[110]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(N)%32)))+uint32(_consts[110]))))
	hh = Fn27342(m, hd|he<<(uint(K)%32)|hf<<(uint(L)%32)|hg<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = hc ^ hh
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	js = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jt
	a4 = b + 704
	a5 = b + 80
	a6 = b - -64
	hi = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = 8
	o = 255
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(O)%32))&o)+uint32(_consts[110]))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a8&o)+uint32(_consts[110]))))
	a9 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	P = 16
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(P)%32))&o)+uint32(_consts[110]))))
	ba = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	Q = 24
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(Q)%32)))+uint32(_consts[110]))))
	hn = Fn27342(m, hj<<(uint(O)%32)|hk|hl<<(uint(P)%32)|hm<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4))) = hi ^ hn
	ho = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ba&o)+uint32(_consts[110]))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(O)%32))&o)+uint32(_consts[110]))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(P)%32))&o)+uint32(_consts[110]))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(Q)%32)))+uint32(_consts[110]))))
	ht = Fn27342(m, hp|hq<<(uint(O)%32)|hr<<(uint(P)%32)|hs<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ho ^ ht
	hu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(a9&o)+uint32(_consts[110]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(O)%32))&o)+uint32(_consts[110]))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(P)%32))&o)+uint32(_consts[110]))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(Q)%32)))+uint32(_consts[110]))))
	hz = Fn27342(m, hv|hw<<(uint(O)%32)|hx<<(uint(P)%32)|hy<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = hu ^ hz
	hA = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(a7&o)+uint32(_consts[110]))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(O)%32))&o)+uint32(_consts[110]))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(P)%32))&o)+uint32(_consts[110]))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(Q)%32)))+uint32(_consts[110]))))
	hF = Fn27342(m, hB|hC<<(uint(O)%32)|hD<<(uint(P)%32)|hE<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = hA ^ hF
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	ju = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jv
	bb = b + 704
	bc = b + 48
	bd = b + 32
	hG = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	R = 8
	p = 255
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(R)%32))&p)+uint32(_consts[110]))))
	bf = *(*int32)(unsafe.Add(a, uint32(bc)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bf&p)+uint32(_consts[110]))))
	bg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	S = 16
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(S)%32))&p)+uint32(_consts[110]))))
	bh = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	T = 24
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(T)%32)))+uint32(_consts[110]))))
	hL = Fn27342(m, hH<<(uint(R)%32)|hI|hJ<<(uint(S)%32)|hK<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb))) = hG ^ hL
	hM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bh&p)+uint32(_consts[110]))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(R)%32))&p)+uint32(_consts[110]))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(S)%32))&p)+uint32(_consts[110]))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(T)%32)))+uint32(_consts[110]))))
	hR = Fn27342(m, hN|hO<<(uint(R)%32)|hP<<(uint(S)%32)|hQ<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = hM ^ hR
	hS = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bg&p)+uint32(_consts[110]))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(R)%32))&p)+uint32(_consts[110]))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(S)%32))&p)+uint32(_consts[110]))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(T)%32)))+uint32(_consts[110]))))
	hX = Fn27342(m, hT|hU<<(uint(R)%32)|hV<<(uint(S)%32)|hW<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = hS ^ hX
	hY = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(be&p)+uint32(_consts[110]))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(R)%32))&p)+uint32(_consts[110]))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(S)%32))&p)+uint32(_consts[110]))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(T)%32)))+uint32(_consts[110]))))
	h3 = Fn27342(m, hZ|h0<<(uint(R)%32)|h1<<(uint(S)%32)|h2<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = hY ^ h3
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b8 ^ h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b9 ^ h5
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+756))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b6 ^ h6
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b7 ^ h7
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
	jw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = jx
	bi = b + 704
	t = 16
	bj = b + t
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	U = 8
	q = 255
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(U)%32))&q)+uint32(_consts[110]))))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bl&q)+uint32(_consts[110]))))
	bm = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(t)%32))&q)+uint32(_consts[110]))))
	bn = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	V = 24
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(V)%32)))+uint32(_consts[110]))))
	*(*int32)(unsafe.Add(a, uint32(bi))) = h8 ^ (h9<<(uint(U)%32) | ia | ib<<(uint(t)%32) | ic<<(uint(V)%32))
	id = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bn&q)+uint32(_consts[110]))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(U)%32))&q)+uint32(_consts[110]))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(t)%32))&q)+uint32(_consts[110]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(V)%32)))+uint32(_consts[110]))))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = id ^ (ie | ig<<(uint(U)%32) | ih<<(uint(t)%32) | ii<<(uint(V)%32))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bm&q)+uint32(_consts[110]))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(U)%32))&q)+uint32(_consts[110]))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(t)%32))&q)+uint32(_consts[110]))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(V)%32)))+uint32(_consts[110]))))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = ij ^ (ik | il<<(uint(U)%32) | im<<(uint(t)%32) | in<<(uint(V)%32))
	io = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bk&q)+uint32(_consts[110]))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(U)%32))&q)+uint32(_consts[110]))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(t)%32))&q)+uint32(_consts[110]))))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(V)%32)))+uint32(_consts[110]))))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = io ^ (ip | iq<<(uint(U)%32) | ir<<(uint(t)%32) | is<<(uint(V)%32))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = cs
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 928
	return
}
func Fn27366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, bZ, b, a9, b0, c, b1, ba, bb, x, aG, y, b2, aH, z, bc int32
	var aI, b3, b4, bd, b5, b6, be, b7, bf, bg, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, bh, co, d, cp, bi, A int32
	var aJ, B, cq, aK, C, bj, aL, cr, cs, bk, ct, cu, bl, cv, bm, bn int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, bo, cO, cP, bp, cQ, cR, bq, cS, cT, br, D, cU, g, cV int32
	var cW, cX, cY, cZ, c0, c1, bs, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bt int32
	var dq, e, dr, bu, E, aM, F, ds, aN, G, bv, aO, dt, du, bw, dv int32
	var dw, bx, dx, by, bz, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, bA, bB, bC, bD, bE, q, aP, H, aQ int32
	var I, aR, J, aS, K, aT, L, aU, N, aV, O, aW, P, aX, Q, aY int32
	var R, aZ, S, a0, a1, a2, a3, a4, dQ, dR, o, T, a5, a6, bF, dS int32
	var bG, dT, bH, dU, dV, dW, dX, U, bI, V, W, X, dY, Y, Z, i int32
	var dZ, aa, ab, d0, ac, ad, d1, ae, af, ag, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, bJ, ah, ai, aj, ei, ak int32
	var al, j, ej, am, an, ek, ao, ap, el, aq, ar, as, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, bK, at, au, av int32
	var eC, aw, r, k, eD, ax, eE, ay, s, eF, az, t, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aA, p, aB, eW int32
	var aC, u, l, eX, aD, eY, aE, eZ, aF, v, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, bL, bM, bN, bO, fg, h int32
	var bP, bQ, fh, fi, bR, f, bS, bT, fj, bU, bV, bW, bX, bY int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, w, a7, a8 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int64
	_ = dO
	n = 0
	bZ = m.G0
	b = bZ - 560
	m.G0 = b
	a9 = b + 384
	b0 = m.G0
	c = b0 - 176
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	ba = 4
	fk = *(*int64)(unsafe.Add(a, uint32(l2+ba)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fk
	bb = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	x = c
	aG = bb
	y = ba
	for {
		if y&3 != 0 {
			be = aG
		} else {
			b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>2))+uint32(_consts[104]))))
			aH = 24
			z = base.I32_rotl(aG, aH)
			bc = 8
			aI = 255
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bc)%32))&aI)+uint32(_consts[105]))))
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(z&aI)+uint32(_consts[105]))))
			bd = 16
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bd)%32))&aI)+uint32(_consts[105]))))
			b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(aH)%32)))+uint32(_consts[105]))))
			be = b2 ^ (b3<<(uint(bc)%32) | b4 | b5<<(uint(bd)%32) | b6<<(uint(aH)%32))
		}
		b7 = *(*int32)(unsafe.Add(a, uint32(x)))
		bf = be ^ b7
		*(*int32)(unsafe.Add(a, uint32(x+16))) = bf
		bg = y + 1
		if bg != 44 {
			x = x + 4
			aG = bf
			y = bg
			continue
		}
		break
		break
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8
	fl = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+396))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = fr
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(a9 - -64))) = ca
	fs = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+460))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+468))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+476))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+484))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+492))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+500))) = fy
	cb = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+512))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+516))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+520))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+524))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+528))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+532))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+536))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+540))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+544))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+548))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+552))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+556))) = cn
	m.G0 = c + 176
	bh = b + 208
	co = m.G0
	d = co - 176
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	fz = *(*int64)(unsafe.Add(a, uint32(l2+20)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = fz
	bi = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	A = d
	aJ = bi
	B = 4
	for {
		if B&3 != 0 {
			bl = aJ
		} else {
			cq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>2))+uint32(_consts[104]))))
			aK = 24
			C = base.I32_rotl(aJ, aK)
			bj = 8
			aL = 255
			cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bj)%32))&aL)+uint32(_consts[105]))))
			cs = int32(*(*uint8)(unsafe.Add(a, uint32(C&aL)+uint32(_consts[105]))))
			bk = 16
			ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bk)%32))&aL)+uint32(_consts[105]))))
			cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(aK)%32)))+uint32(_consts[105]))))
			bl = cq ^ (cr<<(uint(bj)%32) | cs | ct<<(uint(bk)%32) | cu<<(uint(aK)%32))
		}
		cv = *(*int32)(unsafe.Add(a, uint32(A)))
		bm = bl ^ cv
		*(*int32)(unsafe.Add(a, uint32(A+16))) = bm
		bn = B + 1
		if bn != 44 {
			A = A + 4
			aJ = bm
			B = bn
			continue
		}
		break
		break
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cw
	fA = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+212))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+220))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+228))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+236))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+244))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+252))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+260))) = fG
	cx = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+268))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bh - -64))) = cy
	fH = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+276))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+284))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+292))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+300))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+308))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+316))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+324))) = fN
	cz = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+332))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+336))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+340))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+344))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+352))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+356))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+360))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+364))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+368))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+376))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = cL
	m.G0 = d + 176
	cM = *(*int32)(unsafe.Add(a, uint32(b)+464))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bo = cM ^ cN
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bo
	cO = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bp = cO ^ cP
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bp
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bq = cQ ^ cR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bq
	cS = *(*int32)(unsafe.Add(a, uint32(b)+476))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	br = cS ^ cT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	D = bo | bp | bq | br
	if int32(uint32(D)>>24)|(D|(int32(uint32(D)>>16)|int32(uint32(D)>>8)))&255 == 0 {
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		g = 90
		cV = cU ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(cV)
		cW = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
		cX = cW ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(cX)
		cY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+2))))
		cZ = cY ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(cZ)
		c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
		c1 = c0 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(c1)
		bs = 4
		c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bs))))
		c3 = c2 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(c3)
		c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
		c5 = c4 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+197)) = uint8(c5)
		c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
		c7 = c6 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+198)) = uint8(c7)
		c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
		c9 = c8 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+199)) = uint8(c9)
		da = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
		db = da ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(db)
		dc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
		dd = dc ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(dd)
		de = int32(*(*uint8)(unsafe.Add(a, uint32(l2+10))))
		df = de ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+202)) = uint8(df)
		dg = int32(*(*uint8)(unsafe.Add(a, uint32(l2+11))))
		dh = dg ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(dh)
		di = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
		dj = di ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(dj)
		dk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
		dl = dk ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(dl)
		dm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
		dn = dm ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+206)) = uint8(dn)
		do = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
		dp = do ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+207)) = uint8(dp)
		bt = b + 208
		dq = m.G0
		e = dq - 176
		m.G0 = e
		dr = *(*int32)(unsafe.Add(a, uint32(b+192)))
		*(*int32)(unsafe.Add(a, uint32(e))) = dr
		fO = *(*int64)(unsafe.Add(a, uint32(b+196)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = fO
		bu = *(*int32)(unsafe.Add(a, uint32(b+204)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
		E = e
		aM = bu
		F = bs
		for {
			if F&3 != 0 {
				bx = aM
			} else {
				ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>2))+uint32(_consts[104]))))
				aN = 24
				G = base.I32_rotl(aM, aN)
				bv = 8
				aO = 255
				dt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bv)%32))&aO)+uint32(_consts[105]))))
				du = int32(*(*uint8)(unsafe.Add(a, uint32(G&aO)+uint32(_consts[105]))))
				bw = 16
				dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bw)%32))&aO)+uint32(_consts[105]))))
				dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(aN)%32)))+uint32(_consts[105]))))
				bx = ds ^ (dt<<(uint(bv)%32) | du | dv<<(uint(bw)%32) | dw<<(uint(aN)%32))
			}
			dx = *(*int32)(unsafe.Add(a, uint32(E)))
			by = bx ^ dx
			*(*int32)(unsafe.Add(a, uint32(E+16))) = by
			bz = F + 1
			if bz != 44 {
				E = E + 4
				aM = by
				F = bz
				continue
			}
			break
			break
		}
		dy = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(bt))) = dy
		fP = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+212))) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+220))) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+228))) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+236))) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+244))) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+252))) = fU
		fV = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+260))) = fV
		dz = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+268))) = dz
		dA = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(bt - -64))) = dA
		fW = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+276))) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+284))) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+292))) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+300))) = fZ
		f0 = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+308))) = f0
		f1 = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+316))) = f1
		f2 = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+324))) = f2
		dB = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+332))) = dB
		dC = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+336))) = dC
		dD = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+340))) = dD
		dE = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+344))) = dE
		dF = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+348))) = dF
		dG = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+352))) = dG
		dH = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+356))) = dH
		dI = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+360))) = dI
		dJ = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+364))) = dJ
		dK = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+368))) = dK
		dL = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+372))) = dL
		dM = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+376))) = dM
		dN = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+380))) = dN
		m.G0 = e + 176
	} else {
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	dO = base.B2i32(a7|(a8^4294901760) == w)
	if a7|(a8^4294901760) == w {
		dP = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+186)) = uint16(dP)
		bA = -65536
		bB = 1
	} else {
		bA = 16777216
		bB = 0
	}
	if a7|(a8^4294901760) == w {
		bC = 96
	} else {
		bC = 0
	}
	bD = b + 368
	bE = b + 544
	aP = bA
	aQ = bB
	aR = 0
	aS = n
	aT = n
	aU = n
	aV = n
	aW = n
	aX = n
	aY = n
	aZ = n
	a0 = n
	a2 = bC
	a4 = n
	q = aP
	H = aQ
	I = aR
	J = aS
	K = aT
	L = aU
	N = aV
	O = aW
	P = aX
	Q = aY
	R = aZ
	S = a0
	a1 = a2
	a3 = a4
	for {
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+396))
		*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ ^ q
		dR = *(*int32)(unsafe.Add(a, uint32(b)+220))
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = dR ^ q
		o = 255
		T = 16
		a5 = 24
		a6 = 8
		bF = P&o | (R&o<<(uint(T)%32) | S<<(uint(a5)%32) | Q&o<<(uint(a6)%32))
		dS = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF ^ dS
		bG = K&o | (N&o<<(uint(T)%32) | O<<(uint(a5)%32) | L&o<<(uint(a6)%32))
		dT = *(*int32)(unsafe.Add(a, uint32(b)+388))
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG ^ dT
		bH = a3&o | (J&o<<(uint(T)%32) | H<<(uint(a5)%32) | I&o<<(uint(a6)%32))
		dU = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH ^ dU
		dV = *(*int32)(unsafe.Add(a, uint32(b)+216))
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = dV ^ bF
		dW = *(*int32)(unsafe.Add(a, uint32(b)+212))
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW ^ bG
		dX = *(*int32)(unsafe.Add(a, uint32(b)+208))
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = dX ^ bH
		U = T
		for {
			f3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = f3
			f4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = f4
			bI = b + 384 + U
			f5 = *(*int64)(unsafe.Add(a, uint32(bI)))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = f5
			f6 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = f6
			V = b + 128
			W = b + 112
			X = b + 96
			dY = *(*int32)(unsafe.Add(a, uint32(X)))
			Y = *(*int32)(unsafe.Add(a, uint32(W)+12))
			Z = 22
			i = 1020
			dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			aa = *(*int32)(unsafe.Add(a, uint32(W)+8))
			ab = 14
			d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			ac = *(*int32)(unsafe.Add(a, uint32(W)+4))
			ad = 6
			d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			ae = *(*int32)(unsafe.Add(a, uint32(W)))
			af = 255
			ag = 2
			d2 = *(*int32)(unsafe.Add(a, uint32(ae&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V))) = dY ^ (dZ ^ (d0 ^ (d1 ^ d2)))
			d3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
			d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			d7 = *(*int32)(unsafe.Add(a, uint32(ac&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V)+4)) = d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))
			d8 = *(*int32)(unsafe.Add(a, uint32(X)+8))
			d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			ec = *(*int32)(unsafe.Add(a, uint32(aa&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V)+8)) = d8 ^ (d9 ^ (ea ^ (eb ^ ec)))
			ed = *(*int32)(unsafe.Add(a, uint32(X)+12))
			ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			eh = *(*int32)(unsafe.Add(a, uint32(Y&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V)+12)) = ed ^ (ee ^ (ef ^ (eg ^ eh)))
			f7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+168)) = f7
			f8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+160)) = f8
			f9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
			ga = *(*int64)(unsafe.Add(a, uint32(b)+152))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = ga
			bJ = b + 208 + U
			gb = *(*int64)(unsafe.Add(a, uint32(bJ)))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = gb
			gc = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = gc
			ah = b + 128
			ai = b + 80
			aj = b - -64
			ei = *(*int32)(unsafe.Add(a, uint32(aj)))
			ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
			al = 22
			j = 1020
			ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&j)+uint32(_consts[106])))
			am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
			an = 14
			ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&j)+uint32(_consts[107])))
			ao = *(*int32)(unsafe.Add(a, uint32(ai)+4))
			ap = 6
			el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			aq = *(*int32)(unsafe.Add(a, uint32(ai)))
			ar = 255
			as = 2
			em = *(*int32)(unsafe.Add(a, uint32(aq&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah))) = ei ^ (ej ^ (ek ^ (el ^ em)))
			en = *(*int32)(unsafe.Add(a, uint32(aj)+4))
			eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(al)%32))&j)+uint32(_consts[106])))
			ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&j)+uint32(_consts[107])))
			eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			er = *(*int32)(unsafe.Add(a, uint32(ao&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah)+4)) = en ^ (eo ^ (ep ^ (eq ^ er)))
			es = *(*int32)(unsafe.Add(a, uint32(aj)+8))
			et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&j)+uint32(_consts[106])))
			eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(an)%32))&j)+uint32(_consts[107])))
			ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			ew = *(*int32)(unsafe.Add(a, uint32(am&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah)+8)) = es ^ (et ^ (eu ^ (ev ^ ew)))
			ex = *(*int32)(unsafe.Add(a, uint32(aj)+12))
			ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&j)+uint32(_consts[106])))
			ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&j)+uint32(_consts[107])))
			eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			eB = *(*int32)(unsafe.Add(a, uint32(ak&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ex ^ (ey ^ (ez ^ (eA ^ eB)))
			gd = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = gd
			ge = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+144)) = ge
			bK = U + 16
			if bK != 160 {
				U = bK
				continue
			}
			break
			break
		}
		gf = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(bE)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = gh
		gi = *(*int64)(unsafe.Add(a, uint32(bE)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = gi
		at = b + 128
		au = b + 48
		av = b + 32
		eC = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = *(*int32)(unsafe.Add(a, uint32(au)+4))
		r = 8
		k = 255
		eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		ax = *(*int32)(unsafe.Add(a, uint32(au)))
		eE = int32(*(*uint8)(unsafe.Add(a, uint32(ax&k)+uint32(_consts[105]))))
		ay = *(*int32)(unsafe.Add(a, uint32(au)+8))
		s = 16
		eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		az = *(*int32)(unsafe.Add(a, uint32(au)+12))
		t = 24
		eG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at))) = eC ^ (eD<<(uint(r)%32) | eE | eF<<(uint(s)%32) | eG<<(uint(t)%32))
		eH = *(*int32)(unsafe.Add(a, uint32(av)+4))
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(aw&k)+uint32(_consts[105]))))
		eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		eK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at)+4)) = eH ^ (eI | eJ<<(uint(r)%32) | eK<<(uint(s)%32) | eL<<(uint(t)%32))
		eM = *(*int32)(unsafe.Add(a, uint32(av)+8))
		eN = int32(*(*uint8)(unsafe.Add(a, uint32(ay&k)+uint32(_consts[105]))))
		eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		eP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		eQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at)+8)) = eM ^ (eN | eO<<(uint(r)%32) | eP<<(uint(s)%32) | eQ<<(uint(t)%32))
		eR = *(*int32)(unsafe.Add(a, uint32(av)+12))
		eS = int32(*(*uint8)(unsafe.Add(a, uint32(az&k)+uint32(_consts[105]))))
		eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		eV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at)+12)) = eR ^ (eS | eT<<(uint(r)%32) | eU<<(uint(s)%32) | eV<<(uint(t)%32))
		gj = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = gj
		gk = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = gk
		gl = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(bD)))
		*(*int64)(unsafe.Add(a, uint32(b))) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(bD)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
		aA = b + 128
		p = 16
		aB = b + p
		eW = *(*int32)(unsafe.Add(a, uint32(b)))
		aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
		u = 8
		l = 255
		eX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		aD = *(*int32)(unsafe.Add(a, uint32(aB)))
		eY = int32(*(*uint8)(unsafe.Add(a, uint32(aD&l)+uint32(_consts[105]))))
		aE = *(*int32)(unsafe.Add(a, uint32(aB)+8))
		eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		aF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
		v = 24
		e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA))) = eW ^ (eX<<(uint(u)%32) | eY | eZ<<(uint(p)%32) | e0<<(uint(v)%32))
		e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC&l)+uint32(_consts[105]))))
		e3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		e4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		e5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e1 ^ (e2 | e3<<(uint(u)%32) | e4<<(uint(p)%32) | e5<<(uint(v)%32))
		e6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE&l)+uint32(_consts[105]))))
		e8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		e9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		fa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+8)) = e6 ^ (e7 | e8<<(uint(u)%32) | e9<<(uint(p)%32) | fa<<(uint(v)%32))
		fb = *(*int32)(unsafe.Add(a, uint32(b)+12))
		fc = int32(*(*uint8)(unsafe.Add(a, uint32(aF&l)+uint32(_consts[105]))))
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		fe = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		ff = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fb ^ (fc | fd<<(uint(u)%32) | fe<<(uint(p)%32) | ff<<(uint(v)%32))
		gq = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = gq
		gr = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = gr
		bL = 0
		bM = a1 ^ 127
		bN = 15
		bO = int32(uint32(bM)>>3) ^ bN
		fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bO))))
		h = 7
		bP = bM & h
		bQ = int32(uint32(fg) >> (uint(bP) % 32))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+172))
		fi = *(*int32)(unsafe.Add(a, uint32(b)+156))
		bR = 24
		f = 1
		bS = b + 176 | bO
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
		fj = (bL-(bQ^int32(uint32(fh^fi)>>(uint(bR)%32)))&f^bT)&(f<<(uint(bP)%32)) ^ bT
		*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(fj)
		bU = q << (uint(f) % 32)
		bV = int32(uint32(q) >> (uint(bN) % 32))
		bW = int32(uint32(q) >> (uint(h) % 32))
		bX = 254
		bY = a1 + f
		if bY != 128 {
			aP = bU&-33554432 | (bL-bQ&f)&f<<(uint(bR)%32) | ((bU|bV&f)&255 | (bW&bX|int32(uint32(q)>>23)&f)<<8 | (bV&bX|int32(uint32(q)>>31))<<16)
			aQ = int32(uint32(K)>>(uint(h)%32))&f | H<<(uint(f)%32)
			aR = int32(uint32(J)>>(uint(h)%32))&f | I<<(uint(f)%32)
			aS = int32(uint32(H)>>(uint(h)%32))&f | J<<(uint(f)%32)
			aT = int32(uint32(L)>>(uint(h)%32))&f | K<<(uint(f)%32)
			aU = int32(uint32(N)>>(uint(h)%32))&f | L<<(uint(f)%32)
			aV = int32(uint32(O)>>(uint(h)%32))&f | N<<(uint(f)%32)
			aW = int32(uint32(P)>>(uint(h)%32))&f | O<<(uint(f)%32)
			aX = int32(uint32(Q)>>(uint(h)%32))&f | P<<(uint(f)%32)
			aY = int32(uint32(R)>>(uint(h)%32))&f | Q<<(uint(f)%32)
			aZ = int32(uint32(S)>>(uint(h)%32))&f | R<<(uint(f)%32)
			a0 = bW&f | S<<(uint(f)%32)
			a2 = bY
			a4 = int32(uint32(I)>>(uint(h)%32))&f | a3<<(uint(f)%32)
			q = aP
			H = aQ
			I = aR
			J = aS
			K = aT
			L = aU
			N = aV
			O = aW
			P = aX
			Q = aY
			R = aZ
			S = a0
			a1 = a2
			a3 = a4
			continue
		}
		break
		break
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gt
	m.G0 = b + 560
	return
}
func Fn27367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, bY, b, a9, bZ, c, b0, ba, bb, x, aG, y, b1, aH, z, bc int32
	var aI, b2, b3, bd, b4, b5, be, b6, bf, bg, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, bh, cn, d, co, bi, A int32
	var aJ, B, cp, aK, C, bj, aL, cq, cr, bk, cs, ct, bl, cu, bm, bn int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, bo, cN, cO, bp, cP, cQ, bq, cR, cS, br, D, cT, g, cU int32
	var cV, cW, cX, cY, cZ, c0, bs, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, bt int32
	var dp, e, dq, bu, E, aM, F, dr, aN, G, bv, aO, ds, dt, bw, du int32
	var dv, bx, dw, by, bz, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, bA, bB, bC, bD, bE, q, aP, H, aQ int32
	var I, aR, J, aS, K, aT, L, aU, N, aV, O, aW, P, aX, Q, aY int32
	var R, aZ, S, a0, a1, a2, a3, a4, dP, dQ, o, T, a5, a6, bF, dR int32
	var bG, dS, bH, dT, dU, dV, dW, U, bI, V, W, X, dX, Y, Z, i int32
	var dY, aa, ab, dZ, ac, ad, d0, ae, af, ag, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bJ, ah, ai, aj, eh, ak int32
	var al, j, ei, am, an, ej, ao, ap, ek, aq, ar, as, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, bK, at, au, av int32
	var eB, aw, r, k, eC, ax, eD, ay, s, eE, az, t, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, aA, p, aB, eV int32
	var aC, u, l, eW, aD, eX, aE, eY, aF, v, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bL, bM, bN, ff, h, bO int32
	var fg, fh, bP, f, bQ, bR, bS, fi, bT, bU, bV, bW, bX int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, w, a7, a8 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	_ = dN
	n = 0
	bY = m.G0
	b = bY - 560
	m.G0 = b
	a9 = b + 384
	bZ = m.G0
	c = bZ - 176
	m.G0 = c
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	ba = 4
	fj = *(*int64)(unsafe.Add(a, uint32(l2+ba)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fj
	bb = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	x = c
	aG = bb
	y = ba
	for {
		if y&3 != 0 {
			be = aG
		} else {
			b1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>2))+uint32(_consts[104]))))
			aH = 24
			z = base.I32_rotl(aG, aH)
			bc = 8
			aI = 255
			b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bc)%32))&aI)+uint32(_consts[105]))))
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z&aI)+uint32(_consts[105]))))
			bd = 16
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bd)%32))&aI)+uint32(_consts[105]))))
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(aH)%32)))+uint32(_consts[105]))))
			be = b1 ^ (b2<<(uint(bc)%32) | b3 | b4<<(uint(bd)%32) | b5<<(uint(aH)%32))
		}
		b6 = *(*int32)(unsafe.Add(a, uint32(x)))
		bf = be ^ b6
		*(*int32)(unsafe.Add(a, uint32(x+16))) = bf
		bg = y + 1
		if bg != 44 {
			x = x + 4
			aG = bf
			y = bg
			continue
		}
		break
		break
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b7
	fk = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+396))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = fq
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(a9 - -64))) = b9
	fr = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+460))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+468))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+476))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+484))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+492))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+500))) = fx
	ca = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+512))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+516))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+520))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+524))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+528))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+532))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+536))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+540))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+544))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+548))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+552))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+556))) = cm
	m.G0 = c + 176
	bh = b + 208
	cn = m.G0
	d = cn - 176
	m.G0 = d
	co = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	fy = *(*int64)(unsafe.Add(a, uint32(l2+20)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = fy
	bi = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	A = d
	aJ = bi
	B = 4
	for {
		if B&3 != 0 {
			bl = aJ
		} else {
			cp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>2))+uint32(_consts[104]))))
			aK = 24
			C = base.I32_rotl(aJ, aK)
			bj = 8
			aL = 255
			cq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bj)%32))&aL)+uint32(_consts[105]))))
			cr = int32(*(*uint8)(unsafe.Add(a, uint32(C&aL)+uint32(_consts[105]))))
			bk = 16
			cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bk)%32))&aL)+uint32(_consts[105]))))
			ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(aK)%32)))+uint32(_consts[105]))))
			bl = cp ^ (cq<<(uint(bj)%32) | cr | cs<<(uint(bk)%32) | ct<<(uint(aK)%32))
		}
		cu = *(*int32)(unsafe.Add(a, uint32(A)))
		bm = bl ^ cu
		*(*int32)(unsafe.Add(a, uint32(A+16))) = bm
		bn = B + 1
		if bn != 44 {
			A = A + 4
			aJ = bm
			B = bn
			continue
		}
		break
		break
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv
	fz = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+212))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+220))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+228))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+236))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+244))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+252))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+260))) = fF
	cw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+268))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bh - -64))) = cx
	fG = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+276))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+284))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+292))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+300))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+308))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+316))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+324))) = fM
	cy = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+332))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+336))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+340))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+344))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+352))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+356))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+360))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+364))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+368))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+376))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = cK
	m.G0 = d + 176
	cL = *(*int32)(unsafe.Add(a, uint32(b)+464))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bo = cL ^ cM
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bo
	cN = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bp = cN ^ cO
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bp
	cP = *(*int32)(unsafe.Add(a, uint32(b)+472))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bq = cP ^ cQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bq
	cR = *(*int32)(unsafe.Add(a, uint32(b)+476))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	br = cR ^ cS
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	D = bo | bp | bq | br
	if int32(uint32(D)>>24)|(D|(int32(uint32(D)>>16)|int32(uint32(D)>>8)))&255 == 0 {
		cT = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		g = 90
		cU = cT ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(cU)
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
		cW = cV ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(cW)
		cX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+2))))
		cY = cX ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(cY)
		cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
		c0 = cZ ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(c0)
		bs = 4
		c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bs))))
		c2 = c1 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(c2)
		c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
		c4 = c3 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+197)) = uint8(c4)
		c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
		c6 = c5 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+198)) = uint8(c6)
		c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
		c8 = c7 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+199)) = uint8(c8)
		c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
		da = c9 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(da)
		db = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
		dc = db ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(dc)
		dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2+10))))
		de = dd ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+202)) = uint8(de)
		df = int32(*(*uint8)(unsafe.Add(a, uint32(l2+11))))
		dg = df ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(dg)
		dh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
		di = dh ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(di)
		dj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
		dk = dj ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(dk)
		dl = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
		dm = dl ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+206)) = uint8(dm)
		dn = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
		do = dn ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+207)) = uint8(do)
		bt = b + 208
		dp = m.G0
		e = dp - 176
		m.G0 = e
		dq = *(*int32)(unsafe.Add(a, uint32(b+192)))
		*(*int32)(unsafe.Add(a, uint32(e))) = dq
		fN = *(*int64)(unsafe.Add(a, uint32(b+196)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = fN
		bu = *(*int32)(unsafe.Add(a, uint32(b+204)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
		E = e
		aM = bu
		F = bs
		for {
			if F&3 != 0 {
				bx = aM
			} else {
				dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>2))+uint32(_consts[104]))))
				aN = 24
				G = base.I32_rotl(aM, aN)
				bv = 8
				aO = 255
				ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bv)%32))&aO)+uint32(_consts[105]))))
				dt = int32(*(*uint8)(unsafe.Add(a, uint32(G&aO)+uint32(_consts[105]))))
				bw = 16
				du = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bw)%32))&aO)+uint32(_consts[105]))))
				dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(aN)%32)))+uint32(_consts[105]))))
				bx = dr ^ (ds<<(uint(bv)%32) | dt | du<<(uint(bw)%32) | dv<<(uint(aN)%32))
			}
			dw = *(*int32)(unsafe.Add(a, uint32(E)))
			by = bx ^ dw
			*(*int32)(unsafe.Add(a, uint32(E+16))) = by
			bz = F + 1
			if bz != 44 {
				E = E + 4
				aM = by
				F = bz
				continue
			}
			break
			break
		}
		dx = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(bt))) = dx
		fO = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+212))) = fO
		fP = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+220))) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+228))) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+236))) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+244))) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+252))) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+260))) = fU
		dy = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+268))) = dy
		dz = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(bt - -64))) = dz
		fV = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+276))) = fV
		fW = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+284))) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+292))) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+300))) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+308))) = fZ
		f0 = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+316))) = f0
		f1 = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+324))) = f1
		dA = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+332))) = dA
		dB = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+336))) = dB
		dC = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+340))) = dC
		dD = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+344))) = dD
		dE = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+348))) = dE
		dF = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+352))) = dF
		dG = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+356))) = dG
		dH = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+360))) = dH
		dI = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+364))) = dI
		dJ = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+368))) = dJ
		dK = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+372))) = dK
		dL = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+376))) = dL
		dM = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+380))) = dM
		m.G0 = e + 176
	} else {
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	dN = base.B2i32(a7|(a8^4294901760) == w)
	if a7|(a8^4294901760) == w {
		dO = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+186)) = uint16(dO)
		bA = -65536
		bB = 1
	} else {
		bA = 16777216
		bB = 0
	}
	if a7|(a8^4294901760) == w {
		bC = 96
	} else {
		bC = 0
	}
	bD = b + 368
	bE = b + 544
	aP = bA
	aQ = bB
	aR = 0
	aS = n
	aT = n
	aU = n
	aV = n
	aW = n
	aX = n
	aY = n
	aZ = n
	a0 = n
	a2 = bC
	a4 = n
	q = aP
	H = aQ
	I = aR
	J = aS
	K = aT
	L = aU
	N = aV
	O = aW
	P = aX
	Q = aY
	R = aZ
	S = a0
	a1 = a2
	a3 = a4
	for {
		dP = *(*int32)(unsafe.Add(a, uint32(b)+396))
		*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP ^ q
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = dQ ^ q
		o = 255
		T = 16
		a5 = 24
		a6 = 8
		bF = P&o | (R&o<<(uint(T)%32) | S<<(uint(a5)%32) | Q&o<<(uint(a6)%32))
		dR = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF ^ dR
		bG = K&o | (N&o<<(uint(T)%32) | O<<(uint(a5)%32) | L&o<<(uint(a6)%32))
		dS = *(*int32)(unsafe.Add(a, uint32(b)+388))
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG ^ dS
		bH = a3&o | (J&o<<(uint(T)%32) | H<<(uint(a5)%32) | I&o<<(uint(a6)%32))
		dT = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH ^ dT
		dU = *(*int32)(unsafe.Add(a, uint32(b)+216))
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = dU ^ bF
		dV = *(*int32)(unsafe.Add(a, uint32(b)+212))
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV ^ bG
		dW = *(*int32)(unsafe.Add(a, uint32(b)+208))
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = dW ^ bH
		U = T
		for {
			f2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = f2
			f3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = f3
			bI = b + 384 + U
			f4 = *(*int64)(unsafe.Add(a, uint32(bI)))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = f4
			f5 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = f5
			V = b + 128
			W = b + 112
			X = b + 96
			dX = *(*int32)(unsafe.Add(a, uint32(X)))
			Y = *(*int32)(unsafe.Add(a, uint32(W)+12))
			Z = 22
			i = 1020
			dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			aa = *(*int32)(unsafe.Add(a, uint32(W)+8))
			ab = 14
			dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			ac = *(*int32)(unsafe.Add(a, uint32(W)+4))
			ad = 6
			d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			ae = *(*int32)(unsafe.Add(a, uint32(W)))
			af = 255
			ag = 2
			d1 = *(*int32)(unsafe.Add(a, uint32(ae&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V))) = dX ^ (dY ^ (dZ ^ (d0 ^ d1)))
			d2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
			d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			d6 = *(*int32)(unsafe.Add(a, uint32(ac&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V)+4)) = d2 ^ (d3 ^ (d4 ^ (d5 ^ d6)))
			d7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
			d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			eb = *(*int32)(unsafe.Add(a, uint32(aa&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V)+8)) = d7 ^ (d8 ^ (d9 ^ (ea ^ eb)))
			ec = *(*int32)(unsafe.Add(a, uint32(X)+12))
			ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&i)+uint32(_consts[106])))
			ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&i)+uint32(_consts[107])))
			ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&i)+uint32(_consts[108])))
			eg = *(*int32)(unsafe.Add(a, uint32(Y&af<<(uint(ag)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(V)+12)) = ec ^ (ed ^ (ee ^ (ef ^ eg)))
			f6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+168)) = f6
			f7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+160)) = f7
			f8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = f8
			f9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
			bJ = b + 208 + U
			ga = *(*int64)(unsafe.Add(a, uint32(bJ)))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = ga
			gb = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = gb
			ah = b + 128
			ai = b + 80
			aj = b - -64
			eh = *(*int32)(unsafe.Add(a, uint32(aj)))
			ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
			al = 22
			j = 1020
			ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&j)+uint32(_consts[106])))
			am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
			an = 14
			ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&j)+uint32(_consts[107])))
			ao = *(*int32)(unsafe.Add(a, uint32(ai)+4))
			ap = 6
			ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			aq = *(*int32)(unsafe.Add(a, uint32(ai)))
			ar = 255
			as = 2
			el = *(*int32)(unsafe.Add(a, uint32(aq&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah))) = eh ^ (ei ^ (ej ^ (ek ^ el)))
			em = *(*int32)(unsafe.Add(a, uint32(aj)+4))
			en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(al)%32))&j)+uint32(_consts[106])))
			eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&j)+uint32(_consts[107])))
			ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			eq = *(*int32)(unsafe.Add(a, uint32(ao&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah)+4)) = em ^ (en ^ (eo ^ (ep ^ eq)))
			er = *(*int32)(unsafe.Add(a, uint32(aj)+8))
			es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&j)+uint32(_consts[106])))
			et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(an)%32))&j)+uint32(_consts[107])))
			eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			ev = *(*int32)(unsafe.Add(a, uint32(am&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah)+8)) = er ^ (es ^ (et ^ (eu ^ ev)))
			ew = *(*int32)(unsafe.Add(a, uint32(aj)+12))
			ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&j)+uint32(_consts[106])))
			ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&j)+uint32(_consts[107])))
			ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&j)+uint32(_consts[108])))
			eA = *(*int32)(unsafe.Add(a, uint32(ak&ar<<(uint(as)%32))+uint32(_consts[109])))
			*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ew ^ (ex ^ (ey ^ (ez ^ eA)))
			gc = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = gc
			gd = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+144)) = gd
			bK = U + 16
			if bK != 160 {
				U = bK
				continue
			}
			break
			break
		}
		ge = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(bE)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(bE)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = gh
		at = b + 128
		au = b + 48
		av = b + 32
		eB = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = *(*int32)(unsafe.Add(a, uint32(au)+4))
		r = 8
		k = 255
		eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		ax = *(*int32)(unsafe.Add(a, uint32(au)))
		eD = int32(*(*uint8)(unsafe.Add(a, uint32(ax&k)+uint32(_consts[105]))))
		ay = *(*int32)(unsafe.Add(a, uint32(au)+8))
		s = 16
		eE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		az = *(*int32)(unsafe.Add(a, uint32(au)+12))
		t = 24
		eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at))) = eB ^ (eC<<(uint(r)%32) | eD | eE<<(uint(s)%32) | eF<<(uint(t)%32))
		eG = *(*int32)(unsafe.Add(a, uint32(av)+4))
		eH = int32(*(*uint8)(unsafe.Add(a, uint32(aw&k)+uint32(_consts[105]))))
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		eK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at)+4)) = eG ^ (eH | eI<<(uint(r)%32) | eJ<<(uint(s)%32) | eK<<(uint(t)%32))
		eL = *(*int32)(unsafe.Add(a, uint32(av)+8))
		eM = int32(*(*uint8)(unsafe.Add(a, uint32(ay&k)+uint32(_consts[105]))))
		eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		eP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at)+8)) = eL ^ (eM | eN<<(uint(r)%32) | eO<<(uint(s)%32) | eP<<(uint(t)%32))
		eQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
		eR = int32(*(*uint8)(unsafe.Add(a, uint32(az&k)+uint32(_consts[105]))))
		eS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(r)%32))&k)+uint32(_consts[105]))))
		eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(s)%32))&k)+uint32(_consts[105]))))
		eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(t)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(at)+12)) = eQ ^ (eR | eS<<(uint(r)%32) | eT<<(uint(s)%32) | eU<<(uint(t)%32))
		gi = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = gi
		gj = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = gj
		gk = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = gk
		gl = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(bD)))
		*(*int64)(unsafe.Add(a, uint32(b))) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(bD)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = gn
		aA = b + 128
		p = 16
		aB = b + p
		eV = *(*int32)(unsafe.Add(a, uint32(b)))
		aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
		u = 8
		l = 255
		eW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		aD = *(*int32)(unsafe.Add(a, uint32(aB)))
		eX = int32(*(*uint8)(unsafe.Add(a, uint32(aD&l)+uint32(_consts[105]))))
		aE = *(*int32)(unsafe.Add(a, uint32(aB)+8))
		eY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		aF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
		v = 24
		eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA))) = eV ^ (eW<<(uint(u)%32) | eX | eY<<(uint(p)%32) | eZ<<(uint(v)%32))
		e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC&l)+uint32(_consts[105]))))
		e2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		e3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		e4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e0 ^ (e1 | e2<<(uint(u)%32) | e3<<(uint(p)%32) | e4<<(uint(v)%32))
		e5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE&l)+uint32(_consts[105]))))
		e7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		e8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		e9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+8)) = e5 ^ (e6 | e7<<(uint(u)%32) | e8<<(uint(p)%32) | e9<<(uint(v)%32))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
		fb = int32(*(*uint8)(unsafe.Add(a, uint32(aF&l)+uint32(_consts[105]))))
		fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(u)%32))&l)+uint32(_consts[105]))))
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(p)%32))&l)+uint32(_consts[105]))))
		fe = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(v)%32)))+uint32(_consts[105]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fa ^ (fb | fc<<(uint(u)%32) | fd<<(uint(p)%32) | fe<<(uint(v)%32))
		gp = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = gp
		gq = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = gq
		bL = a1 ^ 127
		bM = 15
		bN = int32(uint32(bL)>>3) ^ bM
		ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bN))))
		h = 7
		bO = bL & h
		fg = *(*int32)(unsafe.Add(a, uint32(b)+172))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+156))
		bP = 24
		f = 1
		bQ = 0 - (int32(uint32(ff)>>(uint(bO)%32))^int32(uint32(fg^fh)>>(uint(bP)%32)))&f
		bR = b + 176 | bN
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
		fi = (bQ^bS)&(f<<(uint(bO)%32)) ^ bS
		*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(fi)
		bT = q << (uint(f) % 32)
		bU = int32(uint32(q) >> (uint(bM) % 32))
		bV = int32(uint32(q) >> (uint(h) % 32))
		bW = 254
		bX = a1 + f
		if bX != 128 {
			aP = bQ&f<<(uint(bP)%32) | bT&-33554432 | ((bT|bU&f)&255 | (bV&bW|int32(uint32(q)>>23)&f)<<8 | (bU&bW|int32(uint32(q)>>31))<<16)
			aQ = int32(uint32(K)>>(uint(h)%32))&f | H<<(uint(f)%32)
			aR = int32(uint32(J)>>(uint(h)%32))&f | I<<(uint(f)%32)
			aS = int32(uint32(H)>>(uint(h)%32))&f | J<<(uint(f)%32)
			aT = int32(uint32(L)>>(uint(h)%32))&f | K<<(uint(f)%32)
			aU = int32(uint32(N)>>(uint(h)%32))&f | L<<(uint(f)%32)
			aV = int32(uint32(O)>>(uint(h)%32))&f | N<<(uint(f)%32)
			aW = int32(uint32(P)>>(uint(h)%32))&f | O<<(uint(f)%32)
			aX = int32(uint32(Q)>>(uint(h)%32))&f | P<<(uint(f)%32)
			aY = int32(uint32(R)>>(uint(h)%32))&f | Q<<(uint(f)%32)
			aZ = int32(uint32(S)>>(uint(h)%32))&f | R<<(uint(f)%32)
			a0 = bV&f | S<<(uint(f)%32)
			a2 = bX
			a4 = int32(uint32(I)>>(uint(h)%32))&f | a3<<(uint(f)%32)
			q = aP
			H = aQ
			I = aR
			J = aS
			K = aT
			L = aU
			N = aV
			O = aW
			P = aX
			Q = aY
			R = aZ
			S = a0
			a1 = a2
			a3 = a4
			continue
		}
		break
		break
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gs
	m.G0 = b + 560
	return
}
func Fn27427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bi, d, e, f, bj, g, h, i, bk, j, k, l, bl, n, o int32
	var p, bm, q, r, s, bn, t, u, v, bo, w, x, y, bp, z, A int32
	var B, bq, C, D, b, E, br, F, G, H, bs, I, J, K, bt, L int32
	var N, O, bu, P, Q, R, bv, S, T, U, bw, V, W, X, bx, Y int32
	var Z, aa, by, ab, ac, ad, bz, ae, af, ag, bA, ah, ai, aj, bB, ak int32
	var al, am, bC, an, ao, ap, bD, aq, ar, as, bE, at, au, av, bF, aw int32
	var ax, ay, bG, az, aA, aB, bH, aC, aD, aE, bI, aF, aG, aH, bJ, aI int32
	var aJ, aK, bK, aL, aM, aN, bL, aO, aP, aQ, bM, aR, aS, aT, bN, aU int32
	var aV, aW, bO, aX, aY, aZ, bP, a0, a1, a2, bQ, a3, a4, a5, bR, a6 int32
	var a7, a8, bS, a9, ba, bb, bT, bc, bd, be, bU, bf, bg, bh, bV int32
	c = 4
	bi = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	d = l0 + c
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 8
	bj = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	g = l0 + f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 12
	bk = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	j = l0 + i
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = 16
	bl = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 20
	bm = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	q = l0 + p
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 24
	bn = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	t = l0 + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = 28
	bo = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = l0 + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = 32
	bp = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	z = l0 + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = 36
	bq = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	C = l0 + B
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	b = 0 - l2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b&(E^br) ^ E
	*(*int32)(unsafe.Add(a, uint32(C))) = D ^ (D^bq)&b
	*(*int32)(unsafe.Add(a, uint32(z))) = A ^ (A^bp)&b
	*(*int32)(unsafe.Add(a, uint32(w))) = x ^ (x^bo)&b
	*(*int32)(unsafe.Add(a, uint32(t))) = u ^ (u^bn)&b
	*(*int32)(unsafe.Add(a, uint32(q))) = r ^ (r^bm)&b
	*(*int32)(unsafe.Add(a, uint32(n))) = o ^ (o^bl)&b
	*(*int32)(unsafe.Add(a, uint32(j))) = k ^ (k^bk)&b
	*(*int32)(unsafe.Add(a, uint32(g))) = h ^ (h^bj)&b
	*(*int32)(unsafe.Add(a, uint32(d))) = e ^ (e^bi)&b
	F = 40
	G = l0 + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	I = 44
	J = l0 + I
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	L = 48
	N = l0 + L
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	P = 52
	Q = l0 + P
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	S = 56
	T = l0 + S
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	V = 60
	W = l0 + V
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	Y = -64
	Z = l0 - Y
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	by = *(*int32)(unsafe.Add(a, uint32(l1-Y)))
	ab = 68
	ac = l0 + ab
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	ae = 72
	af = l0 + ae
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	ah = 76
	ai = l0 + ah
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = (aj^bB)&b ^ aj
	*(*int32)(unsafe.Add(a, uint32(af))) = ag ^ (ag^bA)&b
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad ^ (ad^bz)&b
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa ^ (aa^by)&b
	*(*int32)(unsafe.Add(a, uint32(W))) = X ^ (X^bx)&b
	*(*int32)(unsafe.Add(a, uint32(T))) = U ^ (U^bw)&b
	*(*int32)(unsafe.Add(a, uint32(Q))) = R ^ (R^bv)&b
	*(*int32)(unsafe.Add(a, uint32(N))) = O ^ (O^bu)&b
	*(*int32)(unsafe.Add(a, uint32(J))) = K ^ (K^bt)&b
	*(*int32)(unsafe.Add(a, uint32(G))) = H ^ (H^bs)&b
	ak = 80
	al = l0 + ak
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1+ak)))
	an = 84
	ao = l0 + an
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	aq = 88
	ar = l0 + aq
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1+aq)))
	at = 92
	au = l0 + at
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	aw = 96
	ax = l0 + aw
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1+aw)))
	az = 100
	aA = l0 + az
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+az)))
	aC = 104
	aD = l0 + aC
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1+aC)))
	aF = 108
	aG = l0 + aF
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+aF)))
	aI = 112
	aJ = l0 + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(l1+aI)))
	aL = 116
	aM = l0 + aL
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1+aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = (aN^bL)&b ^ aN
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK ^ (aK^bK)&b
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH ^ (aH^bJ)&b
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE ^ (aE^bI)&b
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB ^ (aB^bH)&b
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay ^ (ay^bG)&b
	*(*int32)(unsafe.Add(a, uint32(au))) = av ^ (av^bF)&b
	*(*int32)(unsafe.Add(a, uint32(ar))) = as ^ (as^bE)&b
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap ^ (ap^bD)&b
	*(*int32)(unsafe.Add(a, uint32(al))) = am ^ (am^bC)&b
	aO = 120
	aP = l0 + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1+aO)))
	aR = 124
	aS = l0 + aR
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1+aR)))
	aU = 128
	aV = l0 + aU
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	bO = *(*int32)(unsafe.Add(a, uint32(l1+aU)))
	aX = 132
	aY = l0 + aX
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1+aX)))
	a0 = 136
	a1 = l0 + a0
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+a0)))
	a3 = 140
	a4 = l0 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1+a3)))
	a6 = 144
	a7 = l0 + a6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	bS = *(*int32)(unsafe.Add(a, uint32(l1+a6)))
	a9 = 148
	ba = l0 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1+a9)))
	bc = 152
	bd = l0 + bc
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1+bc)))
	bf = 156
	bg = l0 + bf
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1+bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = (bh^bV)&b ^ bh
	*(*int32)(unsafe.Add(a, uint32(bd))) = be ^ (be^bU)&b
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb ^ (bb^bT)&b
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8 ^ (a8^bS)&b
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5 ^ (a5^bR)&b
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 ^ (a2^bQ)&b
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ ^ (aZ^bP)&b
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW ^ (aW^bO)&b
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT ^ (aT^bN)&b
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ ^ (aQ^bM)&b
	return
}
